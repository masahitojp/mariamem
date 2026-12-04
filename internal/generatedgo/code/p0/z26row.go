package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z26row_merge_file_destroy_lowRK13pfs_os_file_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v2 == int32(-1) {
		return
	} else {
		v6 = F_my_close(m, v2, int32(16))
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			if v6 != int32(-1) {
				return
			} else {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820208), int32(8705381), int32(4467))
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
