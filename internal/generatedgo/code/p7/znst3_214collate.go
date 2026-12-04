package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__214collate_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16502144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2 - int32(1)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v15 < int32(0) {
		v18 = v14
	} else {
		v18 = l1
	}
	v19 = F___newlocale(m, v18)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		v59 = int32(m.ExcTag)
		v60 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		{
			m.ExcTag = uint32(v59)
			m.ExcVals[0] = uint64(v60)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v19
		if v19 != 0 {
			m.G0 = v7 + int32(16)
			return l0
		} else {
			F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_(m, v7+int32(4), int32(8920005), l1)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				v59 = int32(m.ExcTag)
				v60 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				{
					m.ExcTag = uint32(v59)
					m.ExcVals[0] = uint64(v60)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				v30 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))))
				if v30 < int32(0) {
					v33 = v27
				} else {
					v33 = v7 + int32(4)
				}
				F__ZNSt3__221__throw_runtime_errorEPKc(m, v33)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					v36 = int32(m.ExcTag)
					v37 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))))
					if v40 < int32(0) {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
						if v44 == int32(0) {
						} else {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v48 == int32(0) {
							} else {
								v52 = F_malloc_usable_size(m, v44)
								mBase = m.M
								v55 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v52))
							}
						}
						F_dlfree(m, v44)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v36)
						m.ExcVals[0] = uint64(v37)
						m.ExcPending = 1
					}
					v59 = int32(m.ExcTag)
					v60 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					{
						m.ExcTag = uint32(v59)
						m.ExcVals[0] = uint64(v60)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
func F__ZNSt3__214collate_bynameIcED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	v2 = F__ZNSt3__214collate_bynameIcED2Ev(m, l0)
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		if l0 == int32(0) {
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v7 == int32(0) {
			} else {
				v11 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v14 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v11))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
