//go:build !windows

package base

import "io"

// WrapNativeErrorWriter passes w through on Unix, where broken-pipe writes
// already surface syscall.EPIPE directly.
func WrapNativeErrorWriter(w io.Writer) io.Writer { return w }
