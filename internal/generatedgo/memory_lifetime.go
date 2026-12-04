package generatedgo

import (
	"context"
	"errors"
	"runtime"

	"github.com/masahitojp/mariamem/internal/disposal"

	"github.com/masahitojp/mariamem/internal/generatedgo/code/base"
)

// Register immediately after constructor ownership transfers. WaitThreads
// returns a retained panic; using SpikeWait here would skip unmap on a trap.
// A non-cooperative agent keeps ownership alive instead of being forcibly freed.
func releaseMemoryModule(m *base.Module, release func() error, err *error) {
	if p := m.Threads.WaitThreads(); p != nil && *err == nil {
		*err = guestFailure(p)
	}
	*err = errors.Join(*err, retainRelease(release))
	runtime.KeepAlive(m)
}

// releaseWASIInstance reports quiescence before cleanup. Callers run it after
// final output, capture, and export. CloseAll can detach shared memory, so the
// WASI close attempt must precede releasing guest memory.
func releaseWASIInstance(m *base.Module, release, closeWASI func() error, stopped func(), err *error) {
	if m != nil {
		if p := m.Threads.WaitThreads(); p != nil && *err == nil {
			*err = guestFailure(p)
		}
		defer releaseMemoryModule(m, release, err)
	}
	defer func() { *err = errors.Join(*err, closeWASI()) }()
	stopped()
}

// Retain retryable resources separately from the original execution result.
// The owner serializes retries and is complete only after actual release.
func retainRelease(release func() error) error {
	if err := release(); err != nil {
		owner := disposal.New(func(context.Context) error { return release() })
		return disposal.Retain(nil, err, owner)
	}
	return nil
}

// A generic descriptor Close error does not prove that retrying is safe.
// Retain the owner and its resources without repeating Close on a possibly
// already-reused native descriptor. Explicit recovery needs a typed contract.
func closeWASIWithRetention(w *base.WasiStubs) error {
	if err := w.CloseAll(); err != nil {
		owner := disposal.New(func(context.Context) error { runtime.KeepAlive(w); return err })
		return disposal.Retain(nil, err, owner)
	}
	return nil
}
