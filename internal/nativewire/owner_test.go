package nativewire

import (
	"errors"
	"math"
	"sync"
	"sync/atomic"
	"testing"
)

func lease(t *testing.T, o *Owner) *Lease {
	t.Helper()
	l, e := o.ReserveLocked()
	if e != nil {
		t.Fatal(e)
	}
	return l
}
func opened(t *testing.T, o *Owner, l *Lease) {
	t.Helper()
	if e := o.BeginOpenLocked(l); e != nil {
		t.Fatal(e)
	}
	if e := o.OpenedLocked(l, l.Token()); e != nil {
		t.Fatal(e)
	}
}
func TestCapacityRequiresNativeAndBothRelays(t *testing.T) {
	for _, nativeFirst := range []bool{false, true} {
		for _, firstPart := range []uint8{Reader, Writer} {
			secondPart := uint8(Reader|Writer) ^ firstPart
			o := New(7)

			var first *Lease
			for i := 0; i < Capacity; i++ {
				l := lease(t, o)
				opened(t, o, l)
				if i == 0 {
					first = l
				}
			}
			if _, e := o.ReserveLocked(); !errors.Is(e, ErrCapacity) {
				t.Fatal(e)
			}
			if nativeFirst {
				if done, e := o.NativeRetiredLocked(first); done || e != nil {
					t.Fatal(done, e)
				}
			}
			if done, e := o.RelayDoneLocked(first, firstPart); done || e != nil {
				t.Fatal(done, e)
			}
			if !nativeFirst {
				if done, e := o.RelayDoneLocked(first, secondPart); done || e != nil {
					t.Fatal(done, e)
				}
			}
			if _, e := o.ReserveLocked(); !errors.Is(e, ErrCapacity) {
				t.Fatal("early reuse", e)
			}
			var done bool
			var e error
			if nativeFirst {
				done, e = o.RelayDoneLocked(first, secondPart)
			} else {
				done, e = o.NativeRetiredLocked(first)
			}
			if !done || e != nil {
				t.Fatal(done, e)
			}
			replacement := lease(t, o)
			if replacement.token.Slot != first.token.Slot || replacement.token.Generation <= first.token.Generation {
				t.Fatal("identity reuse")
			}
			if !o.StaleLocked(first.token) {
				t.Fatal("old token accepted")
			}
			if _, e = o.NativeRetiredLocked(first); e == nil {
				t.Fatal("old retirement accepted")
			}
			if o.CountLocked() != Capacity {
				t.Fatal("capacity changed")
			}

		}

	}
}

func TestUncertainOpenRetainsLeaseUntilDisposal(t *testing.T) {
	o := New(1)
	l := lease(t, o)
	o.BeginOpenLocked(l)
	o.UncertainLocked(l)
	if _, e := o.ReserveLocked(); !errors.Is(e, ErrClosed) {
		t.Fatal(e)
	}
	o.RelayDoneLocked(l, Reader)
	o.RelayDoneLocked(l, Writer)
	o.NativeRetiredLocked(l)
	if o.CountLocked() != 1 {
		t.Fatal("uncertainty forgiven")
	}
	o.DisposeLocked()
	if o.CountLocked() != 0 {
		t.Fatal("not disposed")
	}
	if _, e := o.ReserveLocked(); !errors.Is(e, ErrClosed) {
		t.Fatal(e)
	}
}
func TestCaptureCannotOvertakeOpen(t *testing.T) {
	o := New(1)
	l := lease(t, o)
	if !errors.Is(o.BeginCaptureLocked(), ErrBusy) {
		t.Fatal("reserved capture")
	}
	o.BeginOpenLocked(l)
	if !errors.Is(o.BeginCaptureLocked(), ErrBusy) {
		t.Fatal("opening capture")
	}
	o.OpenedLocked(l, l.token)
	if e := o.BeginCaptureLocked(); e != nil {
		t.Fatal(e)
	}
	if _, e := o.ReserveLocked(); !errors.Is(e, ErrClosed) {
		t.Fatal(e)
	}
	o.EndCaptureLocked()
	if _, e := o.ReserveLocked(); e != nil {
		t.Fatal(e)
	}
}
func TestDefinitiveCancellationAndRejection(t *testing.T) {
	o := New(1)
	for _, sent := range []bool{false, true} {
		l := lease(t, o)
		if sent {
			o.BeginOpenLocked(l)
			if e := o.RejectLocked(l, l.token); e != nil {
				t.Fatal(e)
			}
		} else {
			if e := o.CancelReservedLocked(l); e != nil {
				t.Fatal(e)
			}
		}
		o.RelayDoneLocked(l, Reader)
		if o.CountLocked() != 1 {
			t.Fatal("reader is not writer join")
		}
		done, e := o.RelayDoneLocked(l, Writer)
		if !done || e != nil {
			t.Fatal(done, e)
		}
	}
}
func TestWrongIdentityCannotInstallAndCountersDoNotWrap(t *testing.T) {
	o := New(1)
	l := lease(t, o)
	o.BeginOpenLocked(l)
	bad := l.token
	bad.Generation++
	if !errors.Is(o.OpenedLocked(l, bad), ErrIdentity) {
		t.Fatal("wrong identity")
	}
	o.OpenedLocked(l, l.token)
	var a atomic.Uint32
	var b atomic.Uint64
	a.Store(math.MaxUint32 - 1)
	b.Store(math.MaxUint64 - 1)
	if n, e := Next32(&a); n != math.MaxUint32 || e != nil {
		t.Fatal(n, e)
	}
	if n, e := Next64(&b); n != math.MaxUint64 || e != nil {
		t.Fatal(n, e)
	}
	for i := 0; i < 3; i++ {
		if _, e := Next32(&a); !errors.Is(e, ErrExhausted) {
			t.Fatal(e)
		}
		if _, e := Next64(&b); !errors.Is(e, ErrExhausted) {
			t.Fatal(e)
		}
	}
	other := New(2)
	other.generations[0] = math.MaxUint64
	for i := 0; i < 3; i++ {
		if _, e := other.ReserveLocked(); e == nil {
			t.Fatal("generation wrapped")
		}
	}
}
func TestConcurrentIdentityAllocation(t *testing.T) {
	var c atomic.Uint64
	var wg sync.WaitGroup
	out := make(chan uint64, 128)
	for i := 0; i < 128; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, e := Next64(&c)
			if e != nil {
				t.Error(e)
			}
			out <- n
		}()
	}
	wg.Wait()
	close(out)
	seen := map[uint64]bool{}
	for n := range out {
		if n == 0 || seen[n] {
			t.Fatal("duplicate", n)
		}
		seen[n] = true
	}
}

func TestOwnerBoundariesAndRetirementStates(t *testing.T) {
	o := New(1)

	// owner.go:66 — forged lease with Slot == Capacity must fail identity check without panic.
	outOfRange := &Lease{token: Token{Epoch: 1, Slot: Capacity, Generation: 1}}
	if _, err := o.NativeRetiredLocked(outOfRange); !errors.Is(err, ErrIdentity) {
		t.Fatalf("expected ErrIdentity for Slot==Capacity, got %v", err)
	}
	if _, err := o.RelayDoneLocked(outOfRange, Reader); !errors.Is(err, ErrState) {
		t.Fatalf("expected ErrState for Slot==Capacity relay done, got %v", err)
	}

	// owner.go:150 — NativeRetiredLocked rejects reserved/opening, accepts active/retiring/uncertain.
	reservedLease := lease(t, o)
	if _, err := o.NativeRetiredLocked(reservedLease); !errors.Is(err, ErrState) {
		t.Fatalf("expected ErrState for reserved lease, got %v", err)
	}
	if err := o.BeginOpenLocked(reservedLease); err != nil {
		t.Fatal(err)
	}
	if _, err := o.NativeRetiredLocked(reservedLease); !errors.Is(err, ErrState) {
		t.Fatalf("expected ErrState for opening lease, got %v", err)
	}
	if err := o.OpenedLocked(reservedLease, reservedLease.token); err != nil {
		t.Fatal(err)
	}
	if released, err := o.NativeRetiredLocked(reservedLease); released || err != nil {
		t.Fatalf("active->retiring: released=%v err=%v", released, err)
	}
	// Idempotent call while already retiring must succeed.
	if released, err := o.NativeRetiredLocked(reservedLease); released || err != nil {
		t.Fatalf("retiring->retiring: released=%v err=%v", released, err)
	}

	// Uncertain lease accepts NativeRetiredLocked without releasing the slot (use separate owner since uncertain stops acceptance).
	oUncertain := New(2)
	uncertainLease := lease(t, oUncertain)
	if err := oUncertain.BeginOpenLocked(uncertainLease); err != nil {
		t.Fatal(err)
	}
	oUncertain.UncertainLocked(uncertainLease)
	if released, err := oUncertain.NativeRetiredLocked(uncertainLease); released || err != nil {
		t.Fatalf("uncertain NativeRetiredLocked: released=%v err=%v", released, err)
	}
	if _, err := oUncertain.RelayDoneLocked(uncertainLease, Reader); err != nil {
		t.Fatal(err)
	}
	if released, err := oUncertain.RelayDoneLocked(uncertainLease, Writer); released || err != nil {
		t.Fatalf("uncertain lease must not release before disposal: released=%v err=%v", released, err)
	}

	// owner.go:167, :171 — StaleLocked boundary checks.
	tok := reservedLease.token
	if o.StaleLocked(Token{Epoch: 1, Slot: Capacity, Generation: 1}) {
		t.Fatal("Slot==Capacity must not be stale")
	}
	if o.StaleLocked(Token{Epoch: 1, Slot: tok.Slot, Generation: 0}) {
		t.Fatal("Generation==0 must not be stale")
	}
	if o.StaleLocked(tok) {
		t.Fatal("live current token must not be stale")
	}
	if o.StaleLocked(Token{Epoch: 1, Slot: tok.Slot, Generation: tok.Generation + 1}) {
		t.Fatal("future generation must not be stale")
	}
	// Release reservedLease so slots[tok.Slot] == nil -> token becomes stale.
	if _, err := o.RelayDoneLocked(reservedLease, Reader); err != nil {
		t.Fatal(err)
	}
	if released, err := o.RelayDoneLocked(reservedLease, Writer); !released || err != nil {
		t.Fatalf("expected release on Writer done: released=%v err=%v", released, err)
	}
	if !o.StaleLocked(tok) {
		t.Fatal("released token must be reported stale")
	}
	// Re-occupy the same slot with a newer generation: old token stays stale, new token is not.
	reused := lease(t, o)
	if reused.token.Slot != tok.Slot || reused.token.Generation != tok.Generation+1 {
		t.Fatalf("expected slot reuse with next generation, got %+v vs %+v", reused.token, tok)
	}
	if !o.StaleLocked(tok) {
		t.Fatal("superseded token on occupied slot must be stale")
	}
	if o.StaleLocked(reused.token) {
		t.Fatal("current reused token must not be stale")
	}
}
