package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Explain_queryC2EP3THDP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v62 int64
	_ = v62
	var v65 int64
	_ = v65
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	v8 = m.G0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
	v13 = F_alloc_root(m, l2, int32(64))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
		v17 = l0 + int32(12)
		v19 = int32(16)
		v22 = F_init_dynamic_array2(m, v15, v17, int32(4), v13, v19, v19, int32(0))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return
		} else {
			v25 = F_alloc_root(m, l2, int32(64))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				v85 = int32(m.ExcTag)
				v86 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				F_delete_dynamic(m, v17)
				mBase = m.M
				v90 = m.ExcPending
				if v90 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v96 = m.ExcPending
					if v96 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v85)
						m.ExcVals[0] = uint64(v86)
						m.ExcPending = 1
					}
					return
				}
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
				v31 = int32(16)
				v34 = F_init_dynamic_array2(m, v27, l0+int32(40), int32(4), v25, v31, v31, int32(0))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					v85 = int32(m.ExcTag)
					v86 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					F_delete_dynamic(m, v17)
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v85)
							m.ExcVals[0] = uint64(v86)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v36 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v36
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v36)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = l1
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = int64(0)
					v43, v43__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, int32(88), v43, v43__h)
					v48 = m.G0
					v50 = v48 - int32(16)
					m.G0 = v50
					v53 = F_gettimeofday(m, v50)
					mBase = m.M
					if v53 == int32(0) {
						v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 8)))
						v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 8)))
						v65 = v56 + v57*int64(1000000)
					} else {
						v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
						v65 = v62 + int64(1)
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v65
					m.G0 = v50 + int32(16)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v65
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10640, 4)))
					if v72 != 0 {
						v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
						v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10648, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8))) = v73 + (v65 - v74)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10640, 4))) = int32(0)
					} else {
					}
					return
				}
			}
		}
	}
}
func F__ZN13Explain_union13get_select_idEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	return v3
}
