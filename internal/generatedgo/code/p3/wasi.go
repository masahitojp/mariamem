package p3

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F___wasi_sock_set_opt_time(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	v4 = m.Wasix_32v1.Sock_set_opt_time(m, l0, l1, l2)
	return v4 & int32(65535)
}
