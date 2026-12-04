package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v27 int64
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	v4 = m.G0
	v5 = int32(16)
	v6 = v4 - v5
	m.G0 = v6
	v9 = F___cxa_allocate_exception(m, v5)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		v13 = base.AtomicLoad32_8u(m, int32(18892880), int32(0))
		if v13&int32(1) != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(18128880)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l0
			v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v27
			v29 = F__ZNSt3__212future_errorC2ENS_10error_codeE(m, v9, v6)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				v31 = int32(m.ExcTag)
				v32 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v6
				F___cxa_free_exception(m, v9)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
				} else {
					{
						m.ExcTag = uint32(v31)
						m.ExcVals[0] = uint64(v32)
						m.ExcPending = 1
					}
				}
				return
			} else {
				F___cxa_throw(m, v9, int32(8965456), int32(104))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		} else {
			v17 = F___cxa_guard_acquire(m, int32(18892880))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				if v17 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(18128880)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l0
					v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v27
					v29 = F__ZNSt3__212future_errorC2ENS_10error_codeE(m, v9, v6)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						v31 = int32(m.ExcTag)
						v32 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v6
						F___cxa_free_exception(m, v9)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
						} else {
							{
								m.ExcTag = uint32(v31)
								m.ExcVals[0] = uint64(v32)
								m.ExcPending = 1
							}
						}
						return
					} else {
						F___cxa_throw(m, v9, int32(8965456), int32(104))
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				} else {
					F___cxa_guard_release(m, int32(18892880))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(18128880)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l0
						v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v27
						v29 = F__ZNSt3__212future_errorC2ENS_10error_codeE(m, v9, v6)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							v31 = int32(m.ExcTag)
							v32 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v6
							F___cxa_free_exception(m, v9)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
							} else {
								{
									m.ExcTag = uint32(v31)
									m.ExcVals[0] = uint64(v32)
									m.ExcPending = 1
								}
							}
							return
						} else {
							F___cxa_throw(m, v9, int32(8965456), int32(104))
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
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
		}
	}
}
