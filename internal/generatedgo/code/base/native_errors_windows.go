//go:build windows

package base

import (
	"errors"
	"io"
	"syscall"
)

type windowsPipeErrorWriter struct{ dst io.Writer }

func (w windowsPipeErrorWriter) Write(p []byte) (int, error) {
	n, err := w.dst.Write(p)
	if err != nil && (errors.Is(err, syscall.ERROR_BROKEN_PIPE) || errors.Is(err, syscall.Errno(232))) {
		return n, errors.Join(syscall.EPIPE, err)
	}
	return n, err
}

// WrapNativeErrorWriter normalizes Windows broken-pipe errors (ERROR_BROKEN_PIPE
// and ERROR_NO_DATA) to syscall.EPIPE so wasm2go v0.6.6 maps them to WASI EPIPE
// without patching generated base.go.
func WrapNativeErrorWriter(w io.Writer) io.Writer {
	if w == nil {
		return nil
	}
	return windowsPipeErrorWriter{dst: w}
}
