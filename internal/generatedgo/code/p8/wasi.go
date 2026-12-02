package p8

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F___wasi_sock_addr_local(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	v3 = m.Wasix_32v1.Sock_addr_local(m, l0, l1)
	return v3 & int32(65535)
}
