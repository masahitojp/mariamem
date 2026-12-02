package p7

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F___wasi_callback_signal(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	v2 = F_strlen(m, l0)
	m.Wasix_32v1.Callback_signal(m, l0, v2)
	return
}
func F___wasi_fd_fdstat_get(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	v3 = m.Wasi_snapshot_preview1.Fd_fdstat_get(m, l0, l1)
	return v3 & int32(65535)
}
func F___wasi_sock_send(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	v6 = m.Wasi_snapshot_preview1.Sock_send(m, l0, l1, l2, int32(0), l3)
	return v6 & int32(65535)
}
