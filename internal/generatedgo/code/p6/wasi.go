package p6

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F___wasi_getcwd(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	v3 = m.Wasix_32v1.Getcwd(m, l0, l1)
	return v3 & int32(65535)
}
