package p5

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F___wasi_fd_fdstat_set_flags(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	v3 = m.Wasi_snapshot_preview1.Fd_fdstat_set_flags(m, l0, l1)
	return v3 & int32(65535)
}
func F___wasi_path_filestat_get(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v5 = F_strlen(m, l2)
	v6 = m.Wasi_snapshot_preview1.Path_filestat_get(m, l0, l1, l2, v5, l3)
	return v6 & int32(65535)
}
