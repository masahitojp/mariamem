package p0

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F___wasi_fd_fdflags_set(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	v3 = m.Wasix_32v1.Fd_fdflags_set(m, l0, int32(1))
	return v3 & int32(65535)
}
