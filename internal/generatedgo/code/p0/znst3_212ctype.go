package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212ctype_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int64
	_ = v59
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(16502304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16503336)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v19 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v19 < int32(0) {
		v22 = v18
	} else {
		v22 = l1
	}
	v23 = F___newlocale(m, v22)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		v63 = int32(m.ExcTag)
		v64 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16502260)
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v70 == int32(0) {
		} else {
			v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
			if v73&int32(1) == int32(0) {
			} else {
				F___wrap_free(m, v70)
				mBase = m.M
			}
		}
		{
			m.ExcTag = uint32(v63)
			m.ExcVals[0] = uint64(v64)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v23
		if v23 != 0 {
			m.G0 = v7 + int32(16)
			return l0
		} else {
			F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_(m, v7+int32(4), int32(8920128), l1)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				v63 = int32(m.ExcTag)
				v64 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16502260)
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v70 == int32(0) {
				} else {
					v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
					if v73&int32(1) == int32(0) {
					} else {
						F___wrap_free(m, v70)
						mBase = m.M
					}
				}
				{
					m.ExcTag = uint32(v63)
					m.ExcVals[0] = uint64(v64)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				v34 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))))
				if v34 < int32(0) {
					v37 = v31
				} else {
					v37 = v7 + int32(4)
				}
				F__ZNSt3__221__throw_runtime_errorEPKc(m, v37)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					v40 = int32(m.ExcTag)
					v41 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v44 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))))
					if v44 < int32(0) {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
						if v48 == int32(0) {
						} else {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v52 == int32(0) {
							} else {
								v56 = F_malloc_usable_size(m, v48)
								mBase = m.M
								v59 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v56))
							}
						}
						F_dlfree(m, v48)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v40)
						m.ExcVals[0] = uint64(v41)
						m.ExcPending = 1
					}
					v63 = int32(m.ExcTag)
					v64 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16502260)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v70 == int32(0) {
					} else {
						v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
						if v73&int32(1) == int32(0) {
						} else {
							F___wrap_free(m, v70)
							mBase = m.M
						}
					}
					{
						m.ExcTag = uint32(v63)
						m.ExcVals[0] = uint64(v64)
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
