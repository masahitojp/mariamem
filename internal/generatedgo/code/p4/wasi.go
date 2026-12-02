package p4

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F___wasi_clock_time_get(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	var v4 int32
	_ = v4
	v4 = m.Wasi_snapshot_preview1.Clock_time_get(m, l0, l1, l2)
	return v4 & int32(65535)
}
func F___wasi_thread_exit(m *base.Module) {
	m.Wasix_32v1.Thread_exit(m, int32(0))
	base.Wasm_trap_unreachable()
	for {
	}
}
func F___wasi_thread_signal(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	v3 = m.Wasix_32v1.Thread_signal(m, l0, int32(6))
	return
}
