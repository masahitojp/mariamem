package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Item_cache_bool11cache_valueEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v6 != 0 {
		v7 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v7)
		v9 = m.G1
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16248, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 224, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v15)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = base.I64_extend_i32_u(v18)
			if v14 == int32(5) {
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16248, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 556, 4)))
				if v27 != int32(5) {
				} else {
					v30 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v30)
				}
			}
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))) = uint8(v33)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v33)
			v36 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v36)
			return base.B2i32(v6 != int32(0))
		}
	} else {
		return base.B2i32(v6 != int32(0))
	}
}
func F__ZN15Item_cache_date7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v40 int32
	_ = v40
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(80)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v10 != 0 {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v17 != 0 {
			v102 = v3
			m.G0 = v8 + int32(80)
			return v102
		} else {
			v18 = m.G1
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(372))), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461164, 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1880, 4)))
			F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v8+int32(44), v21, l0, v25|v26&int32(58720256))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
				if v32 == int32(1) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4))) = int32(0)
					v37, v37__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v8, int32(56), v37, v37__h)
				} else {
				}
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v40
				v43, v43__h, v47, v47__h = base.Simd_p_fx120(m, v8)
				if v40 != 0 {
					v102 = v3
					m.G0 = v8 + int32(80)
					return v102
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					if base.Ui32(v52) <= base.Ui32(int32(29)) {
						v58 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							if v58 != 0 {
							} else {
								v61 = v8 + int32(8)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v63 = int32(0)
								v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))))
								v66 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 1))) = uint8(v66)
								v68 = int32(100)
								v69 = base.I32_div_u_s(v65, v68)
								v72 = int32(1)
								v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69&int32(255)<<(uint(v72)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))) = uint16(v74)
								v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v65-v69*v68)&int32(65535)<<(uint(v72)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2, 2))) = uint16(v83)
								v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 7, 1))) = uint8(v66)
								v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85<<(uint(v72)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 5, 2))) = uint16(v90)
								v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 10, 1))) = uint8(v63)
								v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92<<(uint(v72)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 2))) = uint16(v97)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(10)
							}
							v102 = l1
							m.G0 = v8 + int32(80)
							return v102
						}
					} else {
						v61 = v8 + int32(8)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v63 = int32(0)
						v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))))
						v66 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 1))) = uint8(v66)
						v68 = int32(100)
						v69 = base.I32_div_u_s(v65, v68)
						v72 = int32(1)
						v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69&int32(255)<<(uint(v72)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))) = uint16(v74)
						v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v65-v69*v68)&int32(65535)<<(uint(v72)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2, 2))) = uint16(v83)
						v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 7, 1))) = uint8(v66)
						v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85<<(uint(v72)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 5, 2))) = uint16(v90)
						v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 10, 1))) = uint8(v63)
						v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92<<(uint(v72)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 2))) = uint16(v97)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(10)
						v102 = l1
						m.G0 = v8 + int32(80)
						return v102
					}
				}
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 876, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 != 0 {
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v17 != 0 {
					v102 = v3
					m.G0 = v8 + int32(80)
					return v102
				} else {
					v18 = m.G1
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(372))), 0, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461164, 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1880, 4)))
					F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v8+int32(44), v21, l0, v25|v26&int32(58720256))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
						if v32 == int32(1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4))) = int32(0)
							v37, v37__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v8, int32(56), v37, v37__h)
						} else {
						}
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v40
						v43, v43__h, v47, v47__h = base.Simd_p_fx120(m, v8)
						if v40 != 0 {
							v102 = v3
							m.G0 = v8 + int32(80)
							return v102
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
							if base.Ui32(v52) <= base.Ui32(int32(29)) {
								v58 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									return int32(0)
								} else {
									if v58 != 0 {
									} else {
										v61 = v8 + int32(8)
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v63 = int32(0)
										v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))))
										v66 = int32(45)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 1))) = uint8(v66)
										v68 = int32(100)
										v69 = base.I32_div_u_s(v65, v68)
										v72 = int32(1)
										v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69&int32(255)<<(uint(v72)%32))), 16019760, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))) = uint16(v74)
										v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v65-v69*v68)&int32(65535)<<(uint(v72)%32))), 16019760, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2, 2))) = uint16(v83)
										v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 7, 1))) = uint8(v66)
										v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85<<(uint(v72)%32))), 16019760, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 5, 2))) = uint16(v90)
										v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 10, 1))) = uint8(v63)
										v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92<<(uint(v72)%32))), 16019760, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 2))) = uint16(v97)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(10)
									}
									v102 = l1
									m.G0 = v8 + int32(80)
									return v102
								}
							} else {
								v61 = v8 + int32(8)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v63 = int32(0)
								v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))))
								v66 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 1))) = uint8(v66)
								v68 = int32(100)
								v69 = base.I32_div_u_s(v65, v68)
								v72 = int32(1)
								v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69&int32(255)<<(uint(v72)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))) = uint16(v74)
								v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v65-v69*v68)&int32(65535)<<(uint(v72)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2, 2))) = uint16(v83)
								v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 7, 1))) = uint8(v66)
								v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85<<(uint(v72)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 5, 2))) = uint16(v90)
								v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 10, 1))) = uint8(v63)
								v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92<<(uint(v72)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 2))) = uint16(v97)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(10)
								v102 = l1
								m.G0 = v8 + int32(80)
								return v102
							}
						}
					}
				}
			} else {
				v102 = v3
				m.G0 = v8 + int32(80)
				return v102
			}
		}
	}
}
func F__ZN15Item_cache_real27convert_to_basic_const_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 float64
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v132, v132__h uint64
	_, _ = v132, v132__h
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v148 int64
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v171 int32
	_ = v171
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	v7 = m.G0
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v8 == int32(0) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 876, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
			if v18 == int32(1) {
				v22 = F_alloc_root(m, v17, int32(84))
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v22 == int32(0) {
						return int32(0)
					} else {
						v116 = int32(18521900)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v116
						v118 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 10, 1))) = uint8(v118)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 2))) = uint16(v118)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v118
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16260496)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = int32(6)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = v116
						v132, v132__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v22, int32(32), v132, v132__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 2))) = uint16(v118)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 8))) = int64(-72057594037927932)
						v139 = int32(61)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 76, 1))) = uint8(v139)
						if v125&int32(4096) != 0 {
							v145 = int32(223)
						} else {
							v145 = int32(255)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v145
						v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 8))) = v148
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 8))) = v148
						v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v151
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v22
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 2320, 4)))
						if v155 == int32(0) {
						} else {
							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 560, 4)))
							v159 = int32(1)
							if base.Ui32(v159) < base.Ui32(v158-v159) {
							} else {
								v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 512, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 512, 4))) = v163 + int32(1)
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4))) = int32(16281048)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16280172)
						v171 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 74, 1))) = uint8(v171)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4))) = int32(4)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 4))) = int32(8761110)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 8))) = int64(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = int32(18521900)
						v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 2))))
						v185 = v183 | v171
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 2))) = uint16(v185)
						return v22
					}
				}
			} else {
				v31 = F_alloc_root(m, v17, int32(96))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v31 == int32(0) {
						return int32(0)
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 128, 4)))
						v45 = m.T0[v44].(func(*base.Module, int32) float64)(m, l0)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
							v48 = int32(18521900)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4))) = v48
							v50 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10, 1))) = uint8(v50)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 2))) = uint16(v50)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v50
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(16260496)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))) = int32(6)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4))) = v48
							v64, v64__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v31, int32(32), v64, v64__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 2))) = uint16(v50)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 68, 8))) = int64(-72057594037927932)
							v71 = int32(61)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 1))) = uint8(v71)
							if v57&int32(4096) != 0 {
								v77 = int32(223)
							} else {
								v77 = int32(255)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = v77
							v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 60, 8))) = v80
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 52, 8))) = v80
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4))) = v83
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v31
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 2320, 4)))
							if v87 == int32(0) {
							} else {
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 560, 4)))
								v91 = int32(1)
								if base.Ui32(v91) < base.Ui32(v90-v91) {
								} else {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 512, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 512, 4))) = v95 + int32(1)
								}
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4))) = int32(18522012)
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 8))) = v45
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 84, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(16271500)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(16270624)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 2))) = uint16(v47)
							return v31
						}
					}
				}
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v18 == int32(1) {
			v22 = F_alloc_root(m, v17, int32(84))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v22 == int32(0) {
					return int32(0)
				} else {
					v116 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v116
					v118 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 10, 1))) = uint8(v118)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 2))) = uint16(v118)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v118
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16260496)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = int32(6)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = v116
					v132, v132__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v22, int32(32), v132, v132__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 2))) = uint16(v118)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 8))) = int64(-72057594037927932)
					v139 = int32(61)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 76, 1))) = uint8(v139)
					if v125&int32(4096) != 0 {
						v145 = int32(223)
					} else {
						v145 = int32(255)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v145
					v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 8))) = v148
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 8))) = v148
					v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v151
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v22
					v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
					v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 2320, 4)))
					if v155 == int32(0) {
					} else {
						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 560, 4)))
						v159 = int32(1)
						if base.Ui32(v159) < base.Ui32(v158-v159) {
						} else {
							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 512, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 512, 4))) = v163 + int32(1)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4))) = int32(16281048)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16280172)
					v171 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 74, 1))) = uint8(v171)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4))) = int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 4))) = int32(8761110)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 8))) = int64(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = int32(18521900)
					v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 2))))
					v185 = v183 | v171
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 2))) = uint16(v185)
					return v22
				}
			}
		} else {
			v31 = F_alloc_root(m, v17, int32(96))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v31 == int32(0) {
					return int32(0)
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 128, 4)))
					v45 = m.T0[v44].(func(*base.Module, int32) float64)(m, l0)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
						v48 = int32(18521900)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4))) = v48
						v50 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10, 1))) = uint8(v50)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 2))) = uint16(v50)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v50
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(16260496)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))) = int32(6)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4))) = v48
						v64, v64__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v31, int32(32), v64, v64__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 2))) = uint16(v50)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 68, 8))) = int64(-72057594037927932)
						v71 = int32(61)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 1))) = uint8(v71)
						if v57&int32(4096) != 0 {
							v77 = int32(223)
						} else {
							v77 = int32(255)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = v77
						v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 60, 8))) = v80
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 52, 8))) = v80
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4))) = v83
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v31
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 2320, 4)))
						if v87 == int32(0) {
						} else {
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 560, 4)))
							v91 = int32(1)
							if base.Ui32(v91) < base.Ui32(v90-v91) {
							} else {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 512, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 512, 4))) = v95 + int32(1)
							}
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4))) = int32(18522012)
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 8))) = v45
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 84, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(16271500)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(16270624)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 2))) = uint16(v47)
						return v31
					}
				}
			}
		}
	}
}
func F__ZN15Item_direct_ref10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 152, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32, int32) int32)(m, v5, l1, l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v8)
		return v8
	}
}
func F__ZN15Item_dyncol_get5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v10 == int32(0) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 296, 4)))
		m.T0[v16].(func(*base.Module, int32, int32, int32))(m, v14, l1, l2)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			m.G0 = v8 + int32(16)
			return
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v10 - int32(5)
		v24 = F__ZN6String6appendEPKcm(m, l1, int32(8897207), int32(11))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 296, 4)))
			m.T0[v29].(func(*base.Module, int32, int32, int32))(m, v27, l1, l2)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				v32 = int32(44)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v32)
				v37 = F__ZN6String6appendEPKcm(m, l1, v8+int32(15), int32(1))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 296, 4)))
					m.T0[v42].(func(*base.Module, int32, int32, int32))(m, v40, l1, l2)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return
					} else {
						m.G0 = v8 + int32(16)
						return
					}
				}
			}
		}
	}
}
func F__ZN15Item_func_field18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(3)
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v17 = v15 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v17)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v23)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v29
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v32) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v38 = int32(4)
	v40 = v29
	v42 = int32(1)
	goto L7
L5:
	;
	v90 = v32
	v91 = v29
	goto L6
L6:
	;
	if v91 != 0 {
		v122 = int32(0)
		goto L25
	} else {
		goto L26
	}
L7:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v38)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 92, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L1
	} else {
		goto L9
	}
L8:
	;
	v90 = v86
	v91 = v80
	goto L6
L9:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 52, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v50)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	if v40 == v54 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v80
	v85 = v42 + int32(1)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v85) < base.Ui32(v86) {
		v38 = v38 + int32(4)
		v40 = v80
		v42 = v85
		goto L7
	} else {
		goto L24
	}
L12:
	;
	v80 = v40
	goto L11
L13:
	;
	goto L14
L14:
	;
	v58 = int32(3)
	if v40 == v58 {
		v78 = v58
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v80 = v78
	goto L11
L16:
	;
	if v54 == int32(3) {
		v78 = v58
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v63 = int32(5)
	if v40 == v63 {
		v78 = v63
		goto L15
	} else {
		goto L18
	}
L18:
	;
	if v54 == int32(5) {
		v78 = v63
		goto L15
	} else {
		goto L19
	}
L19:
	;
	switch v40 - int32(2) {
	case 0, 2:
		goto L20
	default:
		v78 = int32(1)
		goto L15
	}
L20:
	;
	if (v54-int32(2))&int32(-3) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v77 = int32(1)
	goto L23
L22:
	;
	v77 = int32(4)
	goto L23
L23:
	;
	v78 = v77
	goto L15
L24:
	;
	goto L8
L25:
	;
	m.G0 = v11 + int32(16)
	return v122
L26:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 860, 4)))
	m.T0[v101].(func(*base.Module, int32, int32))(m, v11+int32(8), l0)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v104 = int32(1)
	v108 = l0 + int32(180)
	v113 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v108, v11+int32(8), v97, v90, int32(23), v104)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	if v113 != 0 {
		v122 = v104
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v119 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v108, v11+int32(8), v97, v90, int32(1), int32(0))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v122 = v119
	goto L25
}
func F__ZN15Item_func_fieldD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16402668)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v38 == int32(1) {
						v41 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v43)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return l0
						}
					} else {
						return l0
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		}
	} else {
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v38 == int32(1) {
				v41 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v43)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	}
}
func F__ZN15Item_func_floor7date_opEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v11 = v5&int32(58720256) | int32(32)
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, l2, l1, v9, v11)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
		if v16 == int32(0) {
			v19 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v19
			v22 = v19
		} else {
			v22 = v16
		}
		v23 = int32(96)
		if v11&v23 == v23 {
		} else {
			if v22 != int32(1) {
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550416, 0, 4)))
				v32 = base.I32_rem_s(v29, v31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v29 - v32
			}
		}
		v37 = base.B2i32(v22 != int32(1))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v37)
		return v37
	}
}
func F__ZN15Item_func_matchC2EP3THDR4ListI4ItemEj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25, v25__h uint64
	_, _ = v25, v25__h
	v5, v5__h = 0x0, 0x0
	v6 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, l0, l1, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = int64(957777707015)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(18522012)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 8))) = int64(1095216660481)
		v16 = int32(18521900)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 140, 4))) = v16
		v18 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 136, 1))) = uint8(v18)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 132, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 128, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16421324)
		v25, v25__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v6, int32(152), v25, v25__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 168, 4))) = v16
		base.Simd_p_v128_store(m, v6, int32(172), v5, v5__h)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 188, 2))) = uint16(v18)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 192, 4))) = v16
		base.Simd_p_v128_store(m, v6, int32(196), v5, v5__h)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 212, 2))) = uint16(v18)
		return v6
	}
}
func F__ZN15Item_func_minus18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = int32(128)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751408, 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 100, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 136, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v19)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 100, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v28)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 136, 4)))
				v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v31)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v37 = F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_(m, l0+v9, v12+v9, v25, v35)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						if v37 != 0 {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 860, 4)))
							m.T0[v44].(func(*base.Module, int32, int32))(m, v7+int32(24), l0)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v40
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v39
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v49
								F_my_error(m, int32(4078), int32(0), v7)
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return int32(0)
								} else {
									v84 = int32(1)
									m.G0 = v7 + int32(32)
									return v84
								}
							}
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 740, 4)))
							v60 = m.T0[v59].(func(*base.Module, int32, int32) int32)(m, v57, l0)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return int32(0)
							} else {
								if v60 != 0 {
									v84 = int32(1)
									m.G0 = v7 + int32(32)
									return v84
								} else {
									v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))) = uint8(v62)
									v64 = int32(0)
									if v62 != int32(1) {
										v84 = v64
										m.G0 = v7 + int32(32)
										return v84
									} else {
										v67 = m.G1
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
										v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 1880, 1))))
										if v71&int32(64) == int32(0) {
											v84 = v64
											m.G0 = v7 + int32(32)
											return v84
										} else {
											v76 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v76)
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
											v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 144, 4)))
											v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v78)
											mBase = m.M
											v82 = m.ExcPending
											if v82 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v81
												v84 = v64
												m.G0 = v7 + int32(32)
												return v84
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN15Item_func_month18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	v3 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v3)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4)))
	v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v8 = int32(1)
	v9 = v7 | v8
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v9)
	if v6 < v3 {
		v16 = int32(-1)
	} else {
		v16 = v6 << (uint(v8) % 32)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v16
	return int32(0)
}
func F__ZN15Item_func_monthC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v35 int64
	_ = v35
	var v40 int64
	_ = v40
	var v45 int32
	_ = v45
	v4 = int64(0)
	v5 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v6 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 1))) = uint8(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 104, 8))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 120, 8))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 4))) = v5 + int32(88)
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))))
	v24 = v22 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))) = uint16(v24)
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16363304)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))) = uint16(v26)
	v35 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16642036)
	v40 = v35 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v40)>>(uint(int64(32))%64))) != 0 {
		v45 = int32(-1)
	} else {
		v45 = base.I32_wrap_i64(v40)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v45
	return v5
}
func F__ZN15Item_func_rightD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16551000)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN15Item_func_round7date_opEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int64)(m, v20)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 74, 1))))
		v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10, 1))))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
		if v15 != 0 {
			v33 = int32(32)
		} else {
			v33 = int32(64)
		}
		v34 = v16&int32(58720256) | v33
		F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, l2, l1, v30, v34)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			v37 = int64(6)
			if base.Ui64(v37) <= base.Ui64(v23) {
				v40 = v37
			} else {
				v40 = v23
			}
			v41 = base.I32_wrap_i64(v40)
			if v28 != 0 {
				v43 = v41
			} else {
				v43 = int32(0)
			}
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
			if v44 == int32(0) {
				v47 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v47
				v50 = v47
			} else {
				v50 = v44
			}
			if int64(0) <= v23 {
				v53 = v41
			} else {
				v53 = v43
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
			switch int32(base.Ui32(v34)>>(uint(int32(5))%32))&int32(3) - int32(1) {
			case 0:
				if v50 != int32(1) {
					v93 = v50
				} else {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v53)<<(uint(int32(3))%32))), 18550368, 4)))
					v82 = base.I32_rem_s(v76, v81)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v76 - v82
					v93 = int32(1)
				}
				v94 = int32(1)
				v98 = (base.B2i32(v93 != v94) | v27) & v94
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v98)
				m.G0 = v13 + int32(16)
				return v98
			case 1:
				if v50 != int32(1) {
					v93 = v50
					v94 = int32(1)
					v98 = (base.B2i32(v93 != v94) | v27) & v94
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v98)
					m.G0 = v13 + int32(16)
					return v98
				} else {
					F__ZN8Datetime19round_or_invalidateEP3THDjPi(m, l2, l1, v53, v13+int32(12))
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						return int32(0)
					} else {
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
						v93 = v92
						v94 = int32(1)
						v98 = (base.B2i32(v93 != v94) | v27) & v94
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v98)
						m.G0 = v13 + int32(16)
						return v98
					}
				}
			case 2:
				v93 = v50
				v94 = int32(1)
				v98 = (base.B2i32(v93 != v94) | v27) & v94
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v98)
				m.G0 = v13 + int32(16)
				return v98
			default:
				if v50 != int32(1) {
					v93 = v50
				} else {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v53)<<(uint(int32(3))%32))), 18550368, 4)))
					v70 = base.I32_rem_s(v64, v69)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v64 - v70
					v93 = int32(1)
				}
				v94 = int32(1)
				v98 = (base.B2i32(v93 != v94) | v27) & v94
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v98)
				m.G0 = v13 + int32(16)
				return v98
			}
		}
	}
}
func F__ZN15Item_func_roundC2EP3THDP4ItemS3_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v46 int32
	_ = v46
	v7 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = int32(0)
	v12 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v12)
	v14 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 8))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 120, 8))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4))) = v7 + int32(88)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))))
	v27 = v25 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))) = uint16(v27)
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	v31 = v29 | v30
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))) = uint16(v31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(128))), 0, 4))) = int32(18769848)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(18522012)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 8))) = int64(0)
	v46 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 140, 1))) = uint8(v46)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16393376)
	return v7
}
func F__ZN15Item_func_space7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 132, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int64)(m, v13)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 74, 1))))
		if v22 != 0 {
			v88 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v88)
			v91 = int32(0)
			m.G0 = v10 + int32(16)
			return v91
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v24 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v24)
			if int64(0) < v16 {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 84, 4)))
				v37 = int64(2147483647)
				if base.Ui64(v37) <= base.Ui64(v16) {
					v40 = v37
				} else {
					v40 = v16
				}
				v42 = v36 * base.I32_wrap_i64(v40)
				v43 = m.G1
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(372))), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 2136, 4)))
				if base.Ui32(v47) < base.Ui32(v42) {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 2516, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1204, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 860, 4)))
					m.T0[v55].(func(*base.Module, int32, int32))(m, v10+int32(8), l0)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 2136, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v59
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v58
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v46, int32(1), int32(1301), v51, v10)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							v88 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v88)
							v91 = int32(0)
							m.G0 = v10 + int32(16)
							return v91
						}
					}
				} else {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					if v66 != 0 {
						v69 = base.B2i32(base.Ui32(v42) <= base.Ui32(v66))
					} else {
						v69 = int32(0)
					}
					if v69 == int32(0) {
						v74 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), v42)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							if v74 != 0 {
								v88 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v88)
								v91 = int32(0)
								m.G0 = v10 + int32(16)
								return v91
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v23
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v42
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 104, 4)))
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 52, 4)))
								m.T0[v81].(func(*base.Module, int32, int32, int32, int32))(m, v23, v78, v42, int32(32))
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return int32(0)
								} else {
									v91 = l1
									m.G0 = v10 + int32(16)
									return v91
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v23
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v42
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 104, 4)))
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 52, 4)))
						m.T0[v81].(func(*base.Module, int32, int32, int32, int32))(m, v23, v78, v42, int32(32))
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							v91 = l1
							m.G0 = v10 + int32(16)
							return v91
						}
					}
				}
			} else {
				if v16 != int64(0) {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 10, 1))))
					if v31 != 0 {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 84, 4)))
						v37 = int64(2147483647)
						if base.Ui64(v37) <= base.Ui64(v16) {
							v40 = v37
						} else {
							v40 = v16
						}
						v42 = v36 * base.I32_wrap_i64(v40)
						v43 = m.G1
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(372))), 0, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 2136, 4)))
						if base.Ui32(v47) < base.Ui32(v42) {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 2516, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1204, 4)))
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 860, 4)))
							m.T0[v55].(func(*base.Module, int32, int32))(m, v10+int32(8), l0)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 2136, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v59
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v58
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v46, int32(1), int32(1301), v51, v10)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return int32(0)
								} else {
									v88 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v88)
									v91 = int32(0)
									m.G0 = v10 + int32(16)
									return v91
								}
							}
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
							if v66 != 0 {
								v69 = base.B2i32(base.Ui32(v42) <= base.Ui32(v66))
							} else {
								v69 = int32(0)
							}
							if v69 == int32(0) {
								v74 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), v42)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									if v74 != 0 {
										v88 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v88)
										v91 = int32(0)
										m.G0 = v10 + int32(16)
										return v91
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v23
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v42
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 104, 4)))
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 52, 4)))
										m.T0[v81].(func(*base.Module, int32, int32, int32, int32))(m, v23, v78, v42, int32(32))
										mBase = m.M
										v83 = m.ExcPending
										if v83 != 0 {
											return int32(0)
										} else {
											v91 = l1
											m.G0 = v10 + int32(16)
											return v91
										}
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v23
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v42
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 104, 4)))
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 52, 4)))
								m.T0[v81].(func(*base.Module, int32, int32, int32, int32))(m, v23, v78, v42, int32(32))
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return int32(0)
								} else {
									v91 = l1
									m.G0 = v10 + int32(16)
									return v91
								}
							}
						}
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 880, 4)))
						v34 = m.T0[v33].(func(*base.Module, int32, int32) int32)(m, l0, l1)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							v91 = v34
							m.G0 = v10 + int32(16)
							return v91
						}
					}
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 880, 4)))
					v34 = m.T0[v33].(func(*base.Module, int32, int32) int32)(m, l0, l1)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						v91 = v34
						m.G0 = v10 + int32(16)
						return v91
					}
				}
			}
		}
	}
}
func F__ZN15Item_func_truth11get_mm_leafEP15RANGE_OPT_PARAMP5FieldP8KEY_PARTN9Item_func8FunctypeEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	v8 = m.G0
	if l5 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
		if v9 != 0 {
			return int32(0)
		} else {
			v14 = l4 - int32(2)
			if base.Ui32(v14) <= base.Ui32(int32(5)) {
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16764916, 1))))
				v18 = v17
			} else {
				v18 = int32(0)
			}
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 560, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l2, l1, l3, l0, v18, l5)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				return v21
			}
		}
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		if v26 == int32(0) {
			return int32(18561072)
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
			v33 = F_alloc_root(m, v31, int32(64))
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v33 == int32(0) {
					return int32(0)
				} else {
					v45 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2, 1))) = uint8(v45)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 2))) = uint16(v45)
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 8))) = int64(4294967299)
					v52 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 48, 8))) = v52
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 36, 8))) = v52
					v56 = int32(18561136)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 4))) = v56
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4))) = v56
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4))) = l2
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 8))) = int64(4294967297)
					v63 = int32(18561072)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4))) = v63
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 28, 4))) = v63
					v67 = int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 6, 2))) = uint16(v67)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 1))) = uint8(base.B2i32(v49 != v45))
					return v33
				}
			}
		}
	}
}
func F__ZN15Item_func_truth11get_mm_treeEP15RANGE_OPT_PARAMPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 520, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, v14, v18)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = v7
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 396, 4)))
			v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v26)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 4)))
				v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v29)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					if v33 != 0 {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
						v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							if v74 == int32(0) {
								v80 = int32(0)
								return v80
							} else {
								v78 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
								mBase = m.M
								v79 = m.ExcPending
								if v79 != 0 {
									return int32(0)
								} else {
									v80 = v78
									return v80
								}
							}
						}
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 284, 4)))
						v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, v29)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							if v37 != 0 {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
								v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									if v74 == int32(0) {
										v80 = int32(0)
										return v80
									} else {
										v78 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
										mBase = m.M
										v79 = m.ExcPending
										if v79 != 0 {
											return int32(0)
										} else {
											v80 = v78
											return v80
										}
									}
								}
							} else {
								if v21 != 0 {
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 800, 4)))
									v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v21)
									mBase = m.M
									v42 = m.ExcPending
									if v42 != 0 {
										return int32(0)
									} else {
										if v41 != 0 {
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
											v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
											mBase = m.M
											v75 = m.ExcPending
											if v75 != 0 {
												return int32(0)
											} else {
												if v74 == int32(0) {
													v80 = int32(0)
													return v80
												} else {
													v78 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
													mBase = m.M
													v79 = m.ExcPending
													if v79 != 0 {
														return int32(0)
													} else {
														v80 = v78
														return v80
													}
												}
											}
										} else {
											v43 = F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item(m, l0, l1, v29, v21)
											mBase = m.M
											v44 = m.ExcPending
											if v44 != 0 {
												return int32(0)
											} else {
												if v43 == int32(0) {
													v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
													v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
													mBase = m.M
													v75 = m.ExcPending
													if v75 != 0 {
														return int32(0)
													} else {
														if v74 == int32(0) {
															v80 = int32(0)
															return v80
														} else {
															v78 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
															mBase = m.M
															v79 = m.ExcPending
															if v79 != 0 {
																return int32(0)
															} else {
																v80 = v78
																return v80
															}
														}
													}
												} else {
													v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 133, 1))))
													if v47 != 0 {
														v80 = v43
														return v80
													} else {
														v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
														v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
														v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
														v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 396, 4)))
														v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v49)
														mBase = m.M
														v53 = m.ExcPending
														if v53 != 0 {
															return int32(0)
														} else {
															v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
															v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 112, 4)))
															v56 = m.T0[v55].(func(*base.Module, int32) int32)(m, v52)
															mBase = m.M
															v57 = m.ExcPending
															if v57 != 0 {
																return int32(0)
															} else {
																if v56 != 0 {
																	v80 = v43
																	return v80
																} else {
																	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
																	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 284, 4)))
																	v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v52)
																	mBase = m.M
																	v61 = m.ExcPending
																	if v61 != 0 {
																		return int32(0)
																	} else {
																		if v60 != 0 {
																			v80 = v43
																			return v80
																		} else {
																			v63 = F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item(m, l0, l1, v52, int32(0))
																			mBase = m.M
																			v64 = m.ExcPending
																			if v64 != 0 {
																				return int32(0)
																			} else {
																				if v63 == int32(0) {
																					v80 = v43
																					return v80
																				} else {
																					v67 = F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v43, v63)
																					mBase = m.M
																					v68 = m.ExcPending
																					if v68 != 0 {
																						return int32(0)
																					} else {
																						if v67 != 0 {
																							v80 = v67
																							return v80
																						} else {
																							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
																							v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
																							mBase = m.M
																							v75 = m.ExcPending
																							if v75 != 0 {
																								return int32(0)
																							} else {
																								if v74 == int32(0) {
																									v80 = int32(0)
																									return v80
																								} else {
																									v78 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
																									mBase = m.M
																									v79 = m.ExcPending
																									if v79 != 0 {
																										return int32(0)
																									} else {
																										v80 = v78
																										return v80
																									}
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								} else {
									v43 = F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item(m, l0, l1, v29, v21)
									mBase = m.M
									v44 = m.ExcPending
									if v44 != 0 {
										return int32(0)
									} else {
										if v43 == int32(0) {
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
											v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
											mBase = m.M
											v75 = m.ExcPending
											if v75 != 0 {
												return int32(0)
											} else {
												if v74 == int32(0) {
													v80 = int32(0)
													return v80
												} else {
													v78 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
													mBase = m.M
													v79 = m.ExcPending
													if v79 != 0 {
														return int32(0)
													} else {
														v80 = v78
														return v80
													}
												}
											}
										} else {
											v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 133, 1))))
											if v47 != 0 {
												v80 = v43
												return v80
											} else {
												v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
												v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
												v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
												v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 396, 4)))
												v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v49)
												mBase = m.M
												v53 = m.ExcPending
												if v53 != 0 {
													return int32(0)
												} else {
													v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
													v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 112, 4)))
													v56 = m.T0[v55].(func(*base.Module, int32) int32)(m, v52)
													mBase = m.M
													v57 = m.ExcPending
													if v57 != 0 {
														return int32(0)
													} else {
														if v56 != 0 {
															v80 = v43
															return v80
														} else {
															v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
															v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 284, 4)))
															v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v52)
															mBase = m.M
															v61 = m.ExcPending
															if v61 != 0 {
																return int32(0)
															} else {
																if v60 != 0 {
																	v80 = v43
																	return v80
																} else {
																	v63 = F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item(m, l0, l1, v52, int32(0))
																	mBase = m.M
																	v64 = m.ExcPending
																	if v64 != 0 {
																		return int32(0)
																	} else {
																		if v63 == int32(0) {
																			v80 = v43
																			return v80
																		} else {
																			v67 = F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v43, v63)
																			mBase = m.M
																			v68 = m.ExcPending
																			if v68 != 0 {
																				return int32(0)
																			} else {
																				if v67 != 0 {
																					v80 = v67
																					return v80
																				} else {
																					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
																					v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
																					mBase = m.M
																					v75 = m.ExcPending
																					if v75 != 0 {
																						return int32(0)
																					} else {
																						if v74 == int32(0) {
																							v80 = int32(0)
																							return v80
																						} else {
																							v78 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
																							mBase = m.M
																							v79 = m.ExcPending
																							if v79 != 0 {
																								return int32(0)
																							} else {
																								v80 = v78
																								return v80
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN15Item_func_truth14add_key_fieldsEP4JOINPP9KEY_FIELDPjyPP14SARGABLE_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v18)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return
		} else {
			if v22 != 0 {
				m.G0 = v12 + int32(16)
				return
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
				v26 = m.T0[v25].(func(*base.Module, int32) int64)(m, v15)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return
				} else {
					if v26&int64(4611686018427387904) != int64(0) {
						m.G0 = v12 + int32(16)
						return
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 396, 4)))
						v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v15)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 140, 4)))
							if v37 == int32(0) {
								v46 = int32(0)
							} else {
								v41 = v37
								for {
									v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 164, 4)))
									if v43 != 0 {
										v41 = v43
										continue
									} else {
										break
									}
									break
								}
								v46 = v41
							}
							if v46 != 0 {
								m.G0 = v12 + int32(16)
								return
							} else {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 92, 4)))
								v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v48)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return
								} else {
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 520, 4)))
									v56 = m.T0[v55].(func(*base.Module, int32, int32) int32)(m, v51, v53)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v56
										if v56 == int32(0) {
											m.G0 = v12 + int32(16)
											return
										} else {
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
											v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 396, 4)))
											v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, v63)
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												return
											} else {
												v68 = int32(0)
												F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v61, l0, v66, v68, v12+int32(12), int32(1), l4, l5, v68)
												mBase = m.M
												v74 = m.ExcPending
												if v74 != 0 {
													return
												} else {
													m.G0 = v12 + int32(16)
													return
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN15Item_func_units8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 float64
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 float64
	_ = v17
	var v19 float64
	_ = v19
	var v20 float64
	_ = v20
	var v28 int32
	_ = v28
	var v30 float64
	_ = v30
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) float64)(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return float64(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v15)
		if v15 != 0 {
			v30 = float64(0)
			return v30
		} else {
			v17 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8)))
			v19 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
			v20 = base.F64_add(base.F64_mul(v9, v17), v19)
			if base.Ui64(base.I64_reinterpret_f64(v20)<<(uint(int64(1))%64)) < base.Ui64(int64(-9007199254740992)) {
				v30 = v20
				return v30
			} else {
				F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8780385))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return float64(0)
				} else {
					v30 = float64(0)
					return v30
				}
			}
		}
	}
}
func F__ZN15Item_hex_hybrid11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v19 int64
	_ = v19
	var v22 int64
	_ = v22
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v31 int64
	_ = v31
	var v34 int64
	_ = v34
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
	var v43 int64
	_ = v43
	var v46 int64
	_ = v46
	var v49 int64
	_ = v49
	var v52 int64
	_ = v52
	var v55 int64
	_ = v55
	var v61 int64
	_ = v61
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v84 int64
	_ = v84
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int64
	_ = v115
	var v120 int32
	_ = v120
	var v124 int64
	_ = v124
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v147 int64
	_ = v147
	var v150 int64
	_ = v150
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v165 int64
	_ = v165
	var v166 int32
	_ = v166
	var v170 int64
	_ = v170
	var v172 int64
	_ = v172
	var v173 int64
	_ = v173
	var v175 int64
	_ = v175
	var v181 int64
	_ = v181
	var v186 int32
	_ = v186
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v6 == int32(0) {
		v61 = int64(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v11 = int32(8)
		if base.Ui32(v11) <= base.Ui32(v6) {
			v14 = v11
		} else {
			v14 = v6
		}
		v15 = v9 + v6 - v14
		v16 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
		if v6 == int32(1) {
			v61 = v16
		} else {
			v19 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
			v22 = v19 | v16<<(uint(int64(8))%64)
			if v6 == int32(2) {
				v61 = v22
			} else {
				v25 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 1))))
				v28 = v25 | v22<<(uint(int64(8))%64)
				if v6 == int32(3) {
					v61 = v28
				} else {
					v31 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3, 1))))
					v34 = v31 | v28<<(uint(int64(8))%64)
					if v6 == int32(4) {
						v61 = v34
					} else {
						v37 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 1))))
						v40 = v37 | v34<<(uint(int64(8))%64)
						if v6 == int32(5) {
							v61 = v40
						} else {
							v43 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 5, 1))))
							v46 = v43 | v40<<(uint(int64(8))%64)
							if v6 == int32(6) {
								v61 = v46
							} else {
								v49 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 6, 1))))
								v52 = v49 | v46<<(uint(int64(8))%64)
								if v6 == int32(7) {
									v61 = v52
								} else {
									v55 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 7, 1))))
									v61 = v55 | v52<<(uint(int64(8))%64)
								}
							}
						}
					}
				}
			}
		}
	}
	v62 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v62)
	if v61 != int64(0) {
		v72 = int32(1)
		if base.Ui64(int64(1000000000)) <= base.Ui64(v61) {
			v78 = v72
			v79 = v61
			for {
				v84 = base.I64_div_u_s(v79, int64(1000000000))
				v86 = v78 + int32(1)
				if base.Ui64(int64(999999999999999999)) < base.Ui64(v79) {
					v78 = v86
					v79 = v84
					continue
				} else {
					break
				}
				break
			}
			v92 = v86
			v93 = v84
		} else {
			v92 = v72
			v93 = v61
		}
		v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v97 < v92 {
			v100 = v97
			v101 = int32(2)
		} else {
			v100 = v92
			v101 = v62
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
		v104 = int32(9)
		v107 = v100*v104 - v104
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v107
		if v93 != int64(0) {
			v113 = v107
			v115 = v93
			for {
				v120 = v113 + int32(1)
				v124 = base.I64_div_u_s(v115, int64(10))
				if base.Ui64(int64(9)) < base.Ui64(v115) {
					v113 = v120
					v115 = v124
					continue
				} else {
					break
				}
				break
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v120
		} else {
		}
		if v100 == int32(0) {
		} else {
			v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v139 = v136 + v100<<(uint(int32(2))%32)
			if v100&int32(1) == int32(0) {
				v154 = v139
				v155 = v61
				v156 = v100
			} else {
				v145 = v139 - int32(4)
				v147 = base.I64_div_u_s(v61, int64(1000000000))
				v150 = v147*int64(3294967296) + v61
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = uint32(v150)
				v154 = v145
				v155 = v147
				v156 = v100 - int32(1)
			}
			if v100 == int32(1) {
			} else {
				v163 = v154 - int32(8)
				v165 = v155
				v166 = v156
				for {
					v170 = base.I64_div_u_s(v165, int64(1000000000))
					v172 = base.I64_div_u_s(v165, int64(1000000000000000000))
					v173 = int64(3294967296)
					v175 = v170 + v172*v173
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = uint32(v175)
					v181 = v170*v173 + v165
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(4))), 0, 4))) = uint32(v181)
					v186 = v166 - int32(2)
					if v186 != 0 {
						v163 = v163 - int32(8)
						v165 = v172
						v166 = v186
						continue
					} else {
						break
					}
					break
				}
			}
		}
		v211 = v101
	} else {
		v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v196 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v196
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v196)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
		v211 = v196
	}
	if v211&int32(30) != 0 {
		v216 = F__Z25decimal_operation_resultsiPKcS0_(m, v211, int32(8953159), int32(8763149))
		mBase = m.M
		v219 = m.ExcPending
		if v219 != 0 {
			return int32(0)
		} else {
			return l1
		}
	} else {
		return l1
	}
}
func F__ZN15Item_hex_hybrid13save_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v4 != 0 {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
		v9 = v5 & (v6 ^ int32(-1))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))) = uint8(v9)
	} else {
	}
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32, int32) int32)(m, l1, v11, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		return v15
	}
}
func F__ZN15Item_hex_hybrid5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v6 = F__ZN6String6appendEPKcm(m, l1, int32(8421840), int32(2))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v12 = F__ZN13Binary_string10append_hexEPKcj(m, l1+int32(4), v10, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN15Item_name_const7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 148, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32) int32)(m, v4, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v12)
		return v7
	}
}
