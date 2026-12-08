package nativewire

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"
)

func TestSessionOutputLimitAndReleaseUnderflow(t *testing.T) {
	s := &session{outWake: make(chan struct{}, 1)}

	// Empty frame must be rejected (relay.go:47 n == 0).
	if s.pushOutput(frame{kind: kindRaw, value: 0, body: nil}) {
		t.Fatal("empty output frame must be rejected")
	}

	// Exact outputLimit must be accepted; +1 byte must be rejected (relay.go:47).
	exact := bytes.Repeat([]byte("x"), int(outputLimit))
	if !s.pushOutput(frame{kind: kindRaw, value: 0, body: exact}) {
		t.Fatal("exact outputLimit frame must be accepted")
	}
	if s.outBytes != outputLimit {
		t.Fatalf("expected outBytes=%d, got %d", outputLimit, s.outBytes)
	}
	if s.pushOutput(frame{kind: kindRaw, value: outputLimit, body: []byte("!")}) {
		t.Fatal("frame exceeding outputLimit by 1 byte must be rejected")
	}

	// releaseOutputBytes: n < outBytes, n == outBytes, and n > outBytes (no underflow) (relay.go:92).
	s.releaseOutputBytes(100)
	if s.outBytes != outputLimit-100 {
		t.Fatalf("expected outBytes=%d after partial release, got %d", outputLimit-100, s.outBytes)
	}
	s.releaseOutputBytes(outputLimit - 100)
	if s.outBytes != 0 {
		t.Fatalf("expected outBytes=0 after exact release, got %d", s.outBytes)
	}
	if !s.pushOutput(frame{kind: kindRaw, value: 0, body: []byte("abc")}) {
		t.Fatal("push after full release must succeed")
	}
	s.releaseOutputBytes(10) // n > outBytes
	if s.outBytes != 0 {
		t.Fatalf("expected outBytes=0 on over-release, got %d", s.outBytes)
	}

	// Incremental fill up to exact outputLimit, then +1 rejected.
	if !s.pushOutput(frame{kind: kindRaw, value: 0, body: bytes.Repeat([]byte("a"), int(outputLimit-1))}) {
		t.Fatal("outputLimit-1 push must succeed")
	}
	if !s.pushOutput(frame{kind: kindRaw, value: outputLimit - 1, body: []byte("b")}) {
		t.Fatal("final 1 byte to reach outputLimit must succeed")
	}
	if s.pushOutput(frame{kind: kindRaw, value: outputLimit, body: []byte("c")}) {
		t.Fatal("push past exact outputLimit must fail")
	}
}

func TestRelayAckTrackingNonZeroOffsetAndMonotonic(t *testing.T) {
	ackCh := make(chan frame, 16)
	runner := func(x Execution) <-chan error {
		done := make(chan error, 1)
		go func() {
			send := func(v frame) {
				v.epoch = x.Epoch
				_ = writeFrame(x.Output, v)
			}
			send(frame{kind: kindReady, body: []byte(`{"lifecycle_profile":3}`)})
			for {
				v, err := readFrame(x.Input)
				if err != nil {
					done <- nil
					return
				}
				switch v.kind {
				case kindOpen:
					send(frame{kind: kindOpened, request: v.request, slot: v.slot, generation: v.generation})
					// Send a frame with non-zero offset (value=10, len=5 -> end=15),
					// followed by a lower offset frame (value=2, len=3 -> end=5).
					send(frame{kind: kindRaw, slot: v.slot, generation: v.generation, value: 10, body: []byte("hello")})
					send(frame{kind: kindRaw, slot: v.slot, generation: v.generation, value: 2, body: []byte("xyz")})
				case kindAck:
					ackCh <- v
				case kindPeerEOF:
					send(frame{kind: kindRetired, slot: v.slot, generation: v.generation})
				case kindStop:
					done <- nil
					return
				}
			}
		}()
		return done
	}

	b, err := Start(context.Background(), Config{Runner: runner, Build: "fake-guest"})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close(context.Background())

	c, err := b.DialContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	got := make([]byte, 8)
	if _, err := io.ReadFull(c, got); err != nil {
		t.Fatal(err)
	}
	if string(got) != "helloxyz" {
		t.Fatalf("unexpected relay bytes: %q", string(got))
	}

	// Expect first ack with end = 10 + 5 = 15 (kills relay.go:255 ARITHMETIC_BASE).
	var firstAck, secondAck frame
	select {
	case firstAck = <-ackCh:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for first ack")
	}
	if firstAck.value != 15 {
		t.Fatalf("expected first ack value=15 (10+5), got %d", firstAck.value)
	}
	select {
	case secondAck = <-ackCh:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for second ack")
	}
	if secondAck.value != 5 {
		t.Fatalf("expected second ack value=5 (2+3), got %d", secondAck.value)
	}

	// Verify ackTarget and ackSent remained monotonic at 15 (kills relay.go:266, :283).
	b.mu.Lock()
	s := b.sessions[key{firstAck.slot, firstAck.generation}]
	target, sent := s.ackTarget, s.ackSent
	b.mu.Unlock()
	if target != 15 || sent != 15 {
		t.Fatalf("expected monotonic ackTarget=15 ackSent=15, got target=%d sent=%d", target, sent)
	}
}

type badWriteConn struct {
	net.Conn
	writeN int // 0 => return (0, nil); <0 => return (len(p)+1, nil)
}

func (c *badWriteConn) Write(p []byte) (int, error) {
	if c.writeN < 0 {
		return len(p) + 1, nil
	}
	return c.writeN, nil
}

func TestRelayWriterNoProgressFailsBackend(t *testing.T) {
	for _, tc := range []struct {
		name   string
		writeN int
	}{
		{"zero_write", 0},
		{"over_write", -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake()
			b, _ := startFake(t, f)
			defer b.Close(context.Background())

			client, peer := net.Pipe()
			defer client.Close()
			defer peer.Close()

			b.mu.Lock()
			l, err := b.owner.ReserveLocked()
			if err != nil {
				b.mu.Unlock()
				t.Fatal(err)
			}
			s := &session{
				lease:   l,
				root:    b,
				id:      key{l.token.Slot, l.token.Generation},
				conn:    &badWriteConn{Conn: peer, writeN: tc.writeN},
				outWake: make(chan struct{}, 1),
				ended:   make(chan struct{}),
			}
			s.cv = sync.NewCond(&s.mu)
			b.sessions[s.id] = s
			b.wg.Add(1)
			b.mu.Unlock()

			go func() {
				defer b.wg.Done()
				b.attach(s)
			}()
			openFrame := nextOpen(t, f)
			if _, err := b.rpc(frame{kind: 7}); err != nil {
				t.Fatal(err)
			}
			b.receiveFrame(frame{kind: kindRaw, epoch: b.epoch, slot: openFrame.slot, generation: openFrame.generation, value: 0, body: []byte("boom")})

			waitFor(t, b.Done())
			if !errors.Is(b.Failure(), io.ErrNoProgress) {
				t.Fatalf("expected io.ErrNoProgress, got %v", b.Failure())
			}
		})
	}
}

func TestRelayInputCreditWindowAndObservationByte(t *testing.T) {
	dataCh := make(chan frame, 512)
	creditRelease := make(chan uint64, 4)

	runner := func(x Execution) <-chan error {
		done := make(chan error, 1)
		go func() {
			send := func(v frame) {
				v.epoch = x.Epoch
				_ = writeFrame(x.Output, v)
			}
			send(frame{kind: kindReady, body: []byte(`{"lifecycle_profile":3}`)})
			var activeSlot uint32
			var activeGen uint64
			frames := make(chan frame, 16)
			go func() {
				defer close(frames)
				for {
					v, err := readFrame(x.Input)
					if err != nil {
						return
					}
					frames <- v
				}
			}()
			for {
				select {
				case credit := <-creditRelease:
					send(frame{kind: kindCredit, slot: activeSlot, generation: activeGen, value: credit})
				case v, ok := <-frames:
					if !ok {
						done <- nil
						return
					}
					switch v.kind {
					case kindOpen:
						activeSlot = v.slot
						activeGen = v.generation
						send(frame{kind: kindOpened, request: v.request, slot: v.slot, generation: v.generation})
					case kindData:
						dataCh <- v
					case kindPeerEOF:
						send(frame{kind: kindRetired, slot: v.slot, generation: v.generation})
					case kindStop:
						done <- nil
						return
					}
				}
			}
		}()
		return done
	}

	b, err := Start(context.Background(), Config{Runner: runner, Build: "fake-guest"})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close(context.Background())

	c, err := b.DialContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Write inputLimit + 1 (credit window + 1 observation byte) + 4096 extra bytes.
	const extra = 4096
	totalPayload := make([]byte, int(inputLimit)+1+extra)
	writeDone := make(chan error, 1)
	go func() {
		_, err := c.Write(totalPayload)
		writeDone <- err
	}()

	// Receive frames until exactly inputLimit+1 bytes have been sent by host.
	var received uint64
	deadline := time.After(3 * time.Second)
	for received < uint64(inputLimit)+1 {
		select {
		case f := <-dataCh:
			if f.value != received {
				t.Fatalf("out-of-order offset: got %d want %d", f.value, received)
			}
			received += uint64(len(f.body))
		case <-deadline:
			t.Fatalf("timed out waiting for credit window fill: received=%d want=%d", received, uint64(inputLimit)+1)
		}
	}
	if received != uint64(inputLimit)+1 {
		t.Fatalf("host exceeded credit window + 1 observation byte: received=%d want=%d", received, uint64(inputLimit)+1)
	}

	// Confirm host is now blocked on s.cv.Wait() and sends no extra bytes before credit.
	select {
	case f := <-dataCh:
		t.Fatalf("unexpected data frame while credit window full: offset=%d len=%d", f.value, len(f.body))
	case <-time.After(30 * time.Millisecond):
	}

	// Grant 4096 bytes of credit -> host must unblock and deliver the remaining 4096 bytes.
	creditRelease <- extra
	deadline = time.After(3 * time.Second)
	for received < uint64(len(totalPayload)) {
		select {
		case f := <-dataCh:
			received += uint64(len(f.body))
		case <-deadline:
			t.Fatalf("timed out after credit grant: received=%d want=%d", received, len(totalPayload))
		}
	}
	select {
	case err := <-writeDone:
		if err != nil {
			t.Fatalf("client write failed: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("client write did not finish after credit grant")
	}
}
