package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__219__double_or_nothingB8ne200100IcEEvRNS_10unique_ptrIT_PFvPvEEERPS2_S9_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	v10 = m.G0
	v12 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = v13 - v14
	v17 = v15 << (uint(v12) % 32)
	if base.Ui32(v17) <= base.Ui32(v12) {
		v20 = v12
	} else {
		v20 = v17
	}
	if base.Ui32(int32(2147483647)) <= base.Ui32(v15) {
		v23 = int32(-1)
	} else {
		v23 = v20
	}
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v25 == int32(6968) {
		v28 = F___wrap_malloc(m, v23)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return
		} else {
			if v28 == int32(0) {
				F__ZSt17__throw_bad_allocv(m)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v28
				if v14 == int32(0) {
					v52 = v28
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v52 + (v24 - v14)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(6969)
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v58 + v23
					return
				} else {
					m.T0[v25].(func(*base.Module, int32))(m, v14)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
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
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v52 = v51
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v52 + (v24 - v14)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(6969)
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v58 + v23
						return
					}
				}
			}
		}
	} else {
		v43 = F___wrap_realloc(m, v14, v23)
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			return
		} else {
			if v43 == int32(0) {
				F__ZSt17__throw_bad_allocv(m)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v43
				v52 = v43
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v52 + (v24 - v14)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(6969)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v58 + v23
				return
			}
		}
	}
}
func F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l3
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if l1 != 0 {
		if l1 == int32(-1) {
			v18 = int32(18769992)
		} else {
			v18 = l1
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v18
	} else {
	}
	v20 = int32(-1)
	if v13 != 0 {
		v22 = v13
	} else {
		v22 = v20
	}
	if v22 == int32(18769992) {
		v25 = v20
	} else {
		v25 = v22
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v28 = F_vasprintf(m, l0, l2, v27)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		v30 = int32(m.ExcTag)
		v31 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		F__ZNSt3__214__locale_guardD2B8ne200100Ev(m, v8+int32(8))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
		} else {
			{
				m.ExcTag = uint32(v30)
				m.ExcVals[0] = uint64(v31)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		if v25 != 0 {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
			if v25 != 0 {
				if v25 == int32(-1) {
					v48 = int32(18769992)
				} else {
					v48 = v25
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v48
			} else {
			}
		} else {
		}
		m.G0 = v8 + int32(16)
		return v28
	}
}
