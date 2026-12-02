package p2

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F___wasi_fd_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	v5 = m.Wasi_snapshot_preview1.Fd_read(m, l0, l1, l2, l3)
	return v5 & int32(65535)
}
func F___wasi_fd_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	v5 = m.Wasi_snapshot_preview1.Fd_write(m, l0, l1, l2, l3)
	return v5 & int32(65535)
}
func F___wasi_poll_oneoff(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	v5 = m.Wasi_snapshot_preview1.Poll_oneoff(m, l0, l1, l2, l3)
	return v5 & int32(65535)
}
