package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10__cxxabiv119__getExceptionClassEPK17_Unwind_Exception(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	return v2
}
func F__ZN10__cxxabiv1L27dependent_exception_cleanupE19_Unwind_Reason_CodeP17_Unwind_Exception(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	v5 = m.G0
	if l0 == int32(1) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(4))), 0, 4)))
		if v10 == int32(0) {
			F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, l1-int32(48))
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return
			} else {
				return
			}
		} else {
			v17 = base.AtomicRmwAdd32(m, v10-int32(36), int32(0), int32(-1))
			if v17 != int32(1) {
				F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, l1-int32(48))
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return
				} else {
					return
				}
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10-int32(76))), 0, 4)))
				if v22 == int32(0) {
					F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, v10-int32(80))
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						m.ExcPending = 0
						m.G0 = v5
						F__ZSt9terminatev(m)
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
						F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, l1-int32(48))
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return
						} else {
							return
						}
					}
				} else {
					v25 = m.T0[v22].(func(*base.Module, int32) int32)(m, v10)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						m.ExcPending = 0
						m.G0 = v5
						F__ZSt9terminatev(m)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, v10-int32(80))
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							m.ExcPending = 0
							m.G0 = v5
							F__ZSt9terminatev(m)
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
							F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, l1-int32(48))
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			}
		}
	} else {
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(36))), 0, 4)))
		F__ZSt11__terminatePFvvE(m, v35)
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
