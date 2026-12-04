package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212ctype_bynameIcEC2EPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int64
	_ = v80
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(16502304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16503336)
	v18 = F___newlocale(m, l1)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		v84 = int32(m.ExcTag)
		v85 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16502260)
		v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v91 == int32(0) {
		} else {
			v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
			if v94&int32(1) == int32(0) {
			} else {
				F___wrap_free(m, v91)
				mBase = m.M
			}
		}
		{
			m.ExcTag = uint32(v84)
			m.ExcVals[0] = uint64(v85)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v18
		if v18 != 0 {
			m.G0 = v7 + int32(32)
			return l0
		} else {
			v23 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v7+int32(8), l1)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				v84 = int32(m.ExcTag)
				v85 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16502260)
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v91 == int32(0) {
				} else {
					v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
					if v94&int32(1) == int32(0) {
					} else {
						F___wrap_free(m, v91)
						mBase = m.M
					}
				}
				{
					m.ExcTag = uint32(v84)
					m.ExcVals[0] = uint64(v85)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m, v7+int32(20), int32(8920128), v23)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v65 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 11, 1))))
					if v65 < int32(0) {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
						if v69 == int32(0) {
						} else {
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v73 == int32(0) {
							} else {
								v77 = F_malloc_usable_size(m, v69)
								mBase = m.M
								v80 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v77))
							}
						}
						F_dlfree(m, v69)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v61)
						m.ExcVals[0] = uint64(v62)
						m.ExcPending = 1
					}
					v84 = int32(m.ExcTag)
					v85 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16502260)
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v91 == int32(0) {
					} else {
						v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
						if v94&int32(1) == int32(0) {
						} else {
							F___wrap_free(m, v91)
							mBase = m.M
						}
					}
					{
						m.ExcTag = uint32(v84)
						m.ExcVals[0] = uint64(v85)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
					v33 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))))
					if v33 < int32(0) {
						v36 = v30
					} else {
						v36 = v7 + int32(20)
					}
					F__ZNSt3__221__throw_runtime_errorEPKc(m, v36)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						v39 = int32(m.ExcTag)
						v40 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v43 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))))
						if v43 < int32(0) {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
							if v47 == int32(0) {
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v51 == int32(0) {
								} else {
									v55 = F_malloc_usable_size(m, v47)
									mBase = m.M
									v58 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v55))
								}
							}
							F_dlfree(m, v47)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v39)
							m.ExcVals[0] = uint64(v40)
							m.ExcPending = 1
						}
						v61 = int32(m.ExcTag)
						v62 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v65 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 11, 1))))
						if v65 < int32(0) {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
							if v69 == int32(0) {
							} else {
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v73 == int32(0) {
								} else {
									v77 = F_malloc_usable_size(m, v69)
									mBase = m.M
									v80 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v77))
								}
							}
							F_dlfree(m, v69)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v61)
							m.ExcVals[0] = uint64(v62)
							m.ExcPending = 1
						}
						v84 = int32(m.ExcTag)
						v85 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16502260)
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v91 == int32(0) {
						} else {
							v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
							if v94&int32(1) == int32(0) {
							} else {
								F___wrap_free(m, v91)
								mBase = m.M
							}
						}
						{
							m.ExcTag = uint32(v84)
							m.ExcVals[0] = uint64(v85)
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
}
