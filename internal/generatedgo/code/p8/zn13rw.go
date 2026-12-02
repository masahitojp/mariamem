package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13rw_trx_hash_t5eraseEP5trx_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1768, 4)))
	v8 = F___pthread_mutex_lock(m, v5+int32(12))
	mBase = m.M
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1768, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1768, 4)))
	v18 = F___pthread_mutex_unlock(m, v15+int32(12))
	mBase = m.M
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1772, 4)))
	if v22 == int32(0) {
		v27 = F_lf_pinbox_get_pins(m, l0+int32(20))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1772, 4))) = v27
			if v27 == int32(0) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8477196), int32(8594895), int32(456))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v32 = v27
				v36 = F_lf_hash_delete(m, l0, v32, l1+int32(72), int32(8))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return
				} else {
					if v36 != 0 {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823308), int32(8594895), int32(686))
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				}
			}
		}
	} else {
		v32 = v22
		v36 = F_lf_hash_delete(m, l0, v32, l1+int32(72), int32(8))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return
		} else {
			if v36 != 0 {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823308), int32(8594895), int32(686))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		}
	}
}
