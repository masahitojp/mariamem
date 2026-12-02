package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212ctype_bynameIcED0Ev(m *base.Module, l0 int32) {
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
	v2 = F__ZNSt3__212ctype_bynameIcED1Ev(m, l0)
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		if l0 == int32(0) {
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v7 == int32(0) {
			} else {
				v11 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v14 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v11))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
func F__ZNSt3__212ctype_bynameIcED1Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16501160)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.B2i32(v6 != int32(0))&base.B2i32(v6 != int32(8960504))&base.B2i32(v6 != int32(8960528))&base.B2i32(v6 != int32(27462128))&base.B2i32(v6 != int32(27462152)) != 0 {
		F_dlfree(m, v6)
		mBase = m.M
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16500084)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v27 == int32(0) {
	} else {
		v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		if v30&int32(1) == int32(0) {
		} else {
			if v27 == int32(0) {
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v38 == int32(0) {
				} else {
					v42 = F_malloc_usable_size(m, v27)
					mBase = m.M
					v45 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v42))
				}
			}
			F_dlfree(m, v27)
			mBase = m.M
		}
	}
	return l0
}
func F__ZNSt3__212ctype_bynameIwEC2EPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16501212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2 - int32(1)
	v14 = F___newlocale(m, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		v80 = int32(m.ExcTag)
		v81 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		{
			m.ExcTag = uint32(v80)
			m.ExcVals[0] = uint64(v81)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v14
		if v14 != 0 {
			m.G0 = v7 + int32(32)
			return l0
		} else {
			v19 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v7+int32(8), l1)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				v80 = int32(m.ExcTag)
				v81 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				{
					m.ExcTag = uint32(v80)
					m.ExcVals[0] = uint64(v81)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m, v7+int32(20), int32(8918431), v19)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 11, 1))))
					if v61 < int32(0) {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
						if v65 == int32(0) {
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v69 == int32(0) {
							} else {
								v73 = F_malloc_usable_size(m, v65)
								mBase = m.M
								v76 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v73))
							}
						}
						F_dlfree(m, v65)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v57)
						m.ExcVals[0] = uint64(v58)
						m.ExcPending = 1
					}
					v80 = int32(m.ExcTag)
					v81 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					{
						m.ExcTag = uint32(v80)
						m.ExcVals[0] = uint64(v81)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
					v29 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))))
					if v29 < int32(0) {
						v32 = v26
					} else {
						v32 = v7 + int32(20)
					}
					F__ZNSt3__221__throw_runtime_errorEPKc(m, v32)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						v35 = int32(m.ExcTag)
						v36 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v39 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))))
						if v39 < int32(0) {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
							if v43 == int32(0) {
							} else {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v47 == int32(0) {
								} else {
									v51 = F_malloc_usable_size(m, v43)
									mBase = m.M
									v54 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v51))
								}
							}
							F_dlfree(m, v43)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v35)
							m.ExcVals[0] = uint64(v36)
							m.ExcPending = 1
						}
						v57 = int32(m.ExcTag)
						v58 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 11, 1))))
						if v61 < int32(0) {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
							if v65 == int32(0) {
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v69 == int32(0) {
								} else {
									v73 = F_malloc_usable_size(m, v65)
									mBase = m.M
									v76 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v73))
								}
							}
							F_dlfree(m, v65)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
						v80 = int32(m.ExcTag)
						v81 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						{
							m.ExcTag = uint32(v80)
							m.ExcVals[0] = uint64(v81)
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
