// Package binding connects the selected generated guest to the shared native wire host.
package binding

import (
	"context"
	"github.com/masahitojp/mariamem/internal/generatedgo"
	"github.com/masahitojp/mariamem/internal/host"
	"github.com/masahitojp/mariamem/internal/nativewire"
	"github.com/masahitojp/mariamem/internal/snapshot"
	"io"
	"time"
)

const GuestSHA256 = generatedgo.GuestSHA256

// StartGenerated starts the compiled generated-Go guest over the B1 native wire contract.
func StartGenerated(ctx context.Context, restore *snapshot.Owned, timeout time.Duration, stderr io.Writer) (host.Service, error) {
	return StartGeneratedWithOptions(ctx, restore, timeout, stderr, host.StartOptions{})
}

// StartGeneratedWithOptions starts the compiled generated-Go guest with explicit startup options.
func StartGeneratedWithOptions(ctx context.Context, restore *snapshot.Owned, timeout time.Duration, stderr io.Writer, opts host.StartOptions) (host.Service, error) {
	return startWithOptions(ctx, restore, timeout, stderr, opts)
}

func startWithOptions(ctx context.Context, restore *snapshot.Owned, timeout time.Duration, stderr io.Writer, opts host.StartOptions) (host.Service, error) {
	return host.StartNativeWithOptions(ctx, restore, timeout, stderr, GuestSHA256, func(x nativewire.Execution) <-chan error {
		return generatedgo.StartWireInstance(x.Input, x.Output, x.Stderr, "", x.Restore, x.GuestTiming, x.Failure, x.Epoch, &generatedgo.WireLifecycle{
			Capture:         x.Capture,
			Approval:        x.Approval,
			OnStopped:       x.Stopped,
			BindGuestTiming: x.BindGuestTiming,
			ServerOptions:   x.ServerOptions,
		})
	}, opts)
}
