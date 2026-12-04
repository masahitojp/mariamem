package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___cxa_deleted_virtual(m *base.Module) {
	var v4 int32
	_ = v4
	F___abort_message(m, int32(8916169), int32(0))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F___cxa_guard_abort(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v9 = F___pthread_mutex_lock(m, int32(18890900))
	mBase = m.M
	if v9 == int32(0) {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
		v13 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v13)
		v16 = F___pthread_mutex_unlock(m, int32(18890900))
		mBase = m.M
		if v16 == int32(0) {
			if v12&int32(4) != 0 {
				v34 = int32(18890924)
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890924, 0, 4)))
				if v36 == int32(0) {
					v40 = F___private_cond_signal(m, v34, int32(-1))
					mBase = m.M
					v59 = v40
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890924, 12, 4)))
					if v41 != 0 {
						v43 = int32(18890932)
						for {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890932, 0, 4)))
							v50 = base.AtomicRmwCmpxchg32(m, v43, int32(0), v46, v46+int32(1))
							if v46 != v50 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v43, int32(2147483647))
						mBase = m.M
					} else {
					}
					v59 = int32(0)
				}
				if v59 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(8442150)
					F___abort_message(m, int32(8441033), v6)
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v6 + int32(48)
					return
				}
			} else {
				m.G0 = v6 + int32(48)
				return
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = int32(8442150)
			F___abort_message(m, int32(8419289), v6+int32(16))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(8442150)
		F___abort_message(m, int32(8419316), v6+int32(32))
		mBase = m.M
		v69 = m.ExcPending
		if v69 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
