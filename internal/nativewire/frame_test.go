package nativewire

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

type stubFrameWriter struct {
	n   int
	err error
}

func (w stubFrameWriter) Write(p []byte) (int, error) {
	if w.n < 0 {
		return len(p) + 1, w.err
	}
	return w.n, w.err
}

func TestReadFrameSizeBoundaries(t *testing.T) {
	// frame.go:50 — n < 33 rejected, n == 33 accepted (empty body).
	var hdr [4]byte
	binary.LittleEndian.PutUint32(hdr[:], 32)
	if _, err := readFrame(bytes.NewReader(hdr[:])); err == nil {
		t.Fatal("expected error for frame size 32")
	}

	var buf bytes.Buffer
	empty := frame{kind: kindReady, request: 7, slot: 2, epoch: 3, generation: 4, value: 5}
	if err := writeFrame(&buf, empty); err != nil {
		t.Fatal(err)
	}
	if buf.Len() != 37 {
		t.Fatalf("expected 37 wire bytes for empty body (n=33), got %d", buf.Len())
	}
	got, err := readFrame(&buf)
	if err != nil {
		t.Fatalf("n==33 should succeed: %v", err)
	}
	if got.kind != empty.kind || got.request != empty.request || got.slot != empty.slot ||
		got.epoch != empty.epoch || got.generation != empty.generation || got.value != empty.value || len(got.body) != 0 {
		t.Fatalf("round-trip mismatch: got %+v want %+v", got, empty)
	}

	// frame.go:50 — n == 65569 accepted (65536-byte body), n == 65570 rejected.
	maxBody := bytes.Repeat([]byte("a"), 65536)
	buf.Reset()
	if err := writeFrame(&buf, frame{kind: kindData, body: maxBody}); err != nil {
		t.Fatal(err)
	}
	gotMax, err := readFrame(&buf)
	if err != nil {
		t.Fatalf("n==65569 should succeed: %v", err)
	}
	if len(gotMax.body) != 65536 {
		t.Fatalf("expected 65536 body bytes, got %d", len(gotMax.body))
	}

	binary.LittleEndian.PutUint32(hdr[:], 65570)
	if _, err := readFrame(bytes.NewReader(hdr[:])); err == nil {
		t.Fatal("expected error for frame size 65570")
	}
}

func TestWriteFrameErrorsAndNoProgress(t *testing.T) {
	f := frame{kind: kindAck, value: 42}
	sentinel := errors.New("write boom")
	if err := writeFrame(stubFrameWriter{n: 0, err: sentinel}, f); !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel write error, got %v", err)
	}
	if err := writeFrame(stubFrameWriter{n: 0, err: nil}, f); !errors.Is(err, io.ErrNoProgress) {
		t.Fatalf("expected io.ErrNoProgress on zero write, got %v", err)
	}
	if err := writeFrame(stubFrameWriter{n: -1, err: nil}, f); !errors.Is(err, io.ErrNoProgress) {
		t.Fatalf("expected io.ErrNoProgress on over-write, got %v", err)
	}
}
