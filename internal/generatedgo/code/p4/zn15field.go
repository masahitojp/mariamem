package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Field_timestamp21load_data_set_no_dataEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v4 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 192, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if l2 == int32(0) {
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v19 != 0 {
					v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
					v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
					v24 = v20 & (v21 ^ int32(-1))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v24)
				} else {
				}
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 4)))
				if l0 != v27 {
				} else {
					v29 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 524, 1))) = uint8(v29)
				}
			}
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 352, 4)))
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
			v39 = v33 + int32(base.Ui32(v34)>>(uint(int32(3))%32))&int32(8184)
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8))) = v40 | int64(1)<<(uint(base.I64_extend_i32_u(v34))%64)
			return int32(0)
		}
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 484, 4)))
		if v6 != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 192, 4)))
			v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if l2 == int32(0) {
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v19 != 0 {
						v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
						v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
						v24 = v20 & (v21 ^ int32(-1))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v24)
					} else {
					}
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 4)))
					if l0 != v27 {
					} else {
						v29 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 524, 1))) = uint8(v29)
					}
				}
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 352, 4)))
				v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
				v39 = v33 + int32(base.Ui32(v34)>>(uint(int32(3))%32))&int32(8184)
				v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8))) = v40 | int64(1)<<(uint(base.I64_extend_i32_u(v34))%64)
				return int32(0)
			}
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 468, 4)))
			v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return int32(0)
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 352, 4)))
				v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
				v39 = v33 + int32(base.Ui32(v34)>>(uint(int32(3))%32))&int32(8184)
				v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8))) = v40 | int64(1)<<(uint(base.I64_extend_i32_u(v34))%64)
				return int32(0)
			}
		}
	}
}
func F__ZN15Field_timestampC2EPhjS0_hN5Field5utypeEPK25st_mysql_const_lex_stringP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int64
	_ = v16
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v50 int32
	_ = v50
	v5 = l4
	v6 = l5
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16038456)
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v16
	v18, v18__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(40), v18, v18__h)
	base.Simd_p_v128_store(m, l0, int32(56), v18, v18__h)
	base.Simd_p_v128_store(m, l0, int32(72), v18, v18__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 103, 1))) = uint8(v8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = l2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 89, 1))) = uint8(v8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 1))) = uint8(v6)
	base.Simd_p_v128_store(m, l0, int32(116), v18, v18__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(4607182418800017408)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))) = uint16(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(8951523)
	v50 = base.B2i32(l3 == v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v50 | int32(160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16944712)
	if v6 == v8 {
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v50 | int32(1184)
		if v6 == int32(21) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v50 | int32(9376)
		}
	}
	return l0
}
func F__ZN15Field_varstring8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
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
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 float64
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v67 float64
	_ = v67
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
		v19 = v14
	} else {
		v15 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
		v19 = v18
	}
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10447, 1))))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v23 == int32(1) {
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
		v28 = v26
	} else {
		v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))))
		v28 = v27
	}
	v29 = v20 + v23
	v31 = v11 + int32(8)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v21, v29, v28, v31, v31|int32(4))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		return float64(0)
	} else {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = v38
		v43 = int32(8779917)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v43
		v50 = (v22 ^ int32(1)) & int32(255) * int32(257)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 46, 2))) = uint16(v50)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))) = uint16(v50)
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
		v58 = base.B2i32(v29 == v53) | base.B2i32(v55 != int32(0))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 1))) = uint8(v58)
		F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v11+int32(8), v19, v11+int32(6), v43, v21, v29, v28)
		mBase = m.M
		v66 = m.ExcPending
		if v66 != 0 {
			return float64(0)
		} else {
			v67 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
			m.G0 = v11 + int32(48)
			return v67
		}
	}
}
func F__ZN15field_ulonglong12collect_enumEv(m *base.Module, l0 int32) int32 {
	return int32(11279)
}
func F__ZN15field_ulonglong3addEv(m *base.Module, l0 int32) {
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
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int64
	_ = v62
	var v67 int32
	_ = v67
	var v73 int64
	_ = v73
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 float64
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int64
	_ = v184
	var v194 float64
	_ = v194
	var v198 float64
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v207 int64
	_ = v207
	var v208 int64
	_ = v208
	var v211 int64
	_ = v211
	v8 = m.G0
	v10 = v8 - int32(784)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int64)(m, v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v15
		v19 = v10 + int32(16)
		v25 = m.G0
		v27 = v25 - int32(80)
		if int64(0) <= v15 {
		} else {
		}
		if v15 != int64(0) {
			v46 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 1))) = uint8(v46)
			v49 = v27 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(v15) {
				v52 = v15
				v55 = v49
				for {
					v60 = v55 - int32(1)
					v62 = base.I64_div_u_s(v52, int64(10))
					v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v52+v62*int64(4294967286)))), 9690384, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v67)
					if base.Ui64(int64(21474836479)) < base.Ui64(v52) {
						v52 = v62
						v55 = v60
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v52) < base.Ui64(int64(10)) {
					v104 = v60
				} else {
					v73 = v62
					v76 = v60
					v83 = base.I32_wrap_i64(v73)
					v84 = v76
					for {
						v89 = v84 - int32(1)
						v91 = base.I32_div_u_s(v83, int32(10))
						v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v91*int32(246)+v83)&int32(255))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v97)
						if base.Ui32(int32(9)) < base.Ui32(v83) {
							v83 = v91
							v84 = v89
							continue
						} else {
							break
						}
						break
					}
					v104 = v89
				}
			} else {
				v73 = v15
				v76 = v49
				v83 = base.I32_wrap_i64(v73)
				v84 = v76
				for {
					v89 = v84 - int32(1)
					v91 = base.I32_div_u_s(v83, int32(10))
					v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v91*int32(246)+v83)&int32(255))), 9690384, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v97)
					if base.Ui32(int32(9)) < base.Ui32(v83) {
						v83 = v91
						v84 = v89
						continue
					} else {
						break
					}
					break
				}
				v104 = v89
			}
			v112 = v19 - int32(1)
			v113 = v104
			for {
				v117 = int32(1)
				v118 = v112 + v117
				v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v119)
				if v119 != 0 {
					v112 = v118
					v113 = v113 + v117
					continue
				} else {
					break
				}
				break
			}
			v125 = v118
		} else {
			v40 = int32(48)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))) = uint16(v40)
			v125 = v10 + int32(17)
		}
		v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
		v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 74, 1))))
		if v131 == int32(1) {
			v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v134 + int32(1)
			m.G0 = v10 + int32(784)
			return
		} else {
			if v15 == int64(0) {
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v140 + int32(1)
			} else {
			}
			v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			if v144 == int32(0) {
				v175 = base.F64_convert_i64_u(v15)
				v178 = v125 - (v10 + int32(16))
				v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
				if v179 == int32(0) {
					v182 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v182)
					v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v184
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v175
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v184
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_mul(v175, v175)
				} else {
					if v15 == int64(0) {
					} else {
						v194 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = base.F64_add(v194, v175)
						v198 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_add(base.F64_mul(v175, v175), v198)
						v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						if base.Ui32(v178) < base.Ui32(v201) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
						} else {
						}
						v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						if base.Ui32(v204) < base.Ui32(v178) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
						} else {
						}
						v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
						v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
						if base.Ui64(v207) < base.Ui64(v208) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v207
						} else {
						}
						v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
						if base.Ui64(v207) <= base.Ui64(v211) {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v207
						}
					}
				}
				m.G0 = v10 + int32(784)
				return
			} else {
				v148 = l0 + int32(36)
				v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
				v153 = F_tree_insert(m, v148, v10+int32(8), int32(0), v152)
				mBase = m.M
				v154 = m.ExcPending
				if v154 != 0 {
					return
				} else {
					if v153 != 0 {
						v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4)))
						if v155&int32(2147483647) != int32(1) {
							v175 = base.F64_convert_i64_u(v15)
							v178 = v125 - (v10 + int32(16))
							v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
							if v179 == int32(0) {
								v182 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v182)
								v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v184
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v175
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v184
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_mul(v175, v175)
							} else {
								if v15 == int64(0) {
								} else {
									v194 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = base.F64_add(v194, v175)
									v198 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_add(base.F64_mul(v175, v175), v198)
									v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									if base.Ui32(v178) < base.Ui32(v201) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
									} else {
									}
									v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									if base.Ui32(v204) < base.Ui32(v178) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
									} else {
									}
									v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
									v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
									if base.Ui64(v207) < base.Ui64(v208) {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v207
									} else {
									}
									v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
									if base.Ui64(v207) <= base.Ui64(v211) {
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v207
									}
								}
							}
							m.G0 = v10 + int32(784)
							return
						} else {
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v160 + int32(1)
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
							v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 108, 4)))
							if base.Ui32(v160) < base.Ui32(v165) {
								v175 = base.F64_convert_i64_u(v15)
								v178 = v125 - (v10 + int32(16))
								v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
								if v179 == int32(0) {
									v182 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v182)
									v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v184
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v175
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v184
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_mul(v175, v175)
								} else {
									if v15 == int64(0) {
									} else {
										v194 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = base.F64_add(v194, v175)
										v198 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_add(base.F64_mul(v175, v175), v198)
										v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										if base.Ui32(v178) < base.Ui32(v201) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
										} else {
										}
										v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										if base.Ui32(v204) < base.Ui32(v178) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
										} else {
										}
										v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
										v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
										if base.Ui64(v207) < base.Ui64(v208) {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v207
										} else {
										}
										v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
										if base.Ui64(v207) <= base.Ui64(v211) {
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v207
										}
									}
								}
								m.G0 = v10 + int32(784)
								return
							} else {
								v168 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v168
								v171 = F_delete_tree(m, v148, v168)
								mBase = m.M
								v172 = m.ExcPending
								if v172 != 0 {
									return
								} else {
									v175 = base.F64_convert_i64_u(v15)
									v178 = v125 - (v10 + int32(16))
									v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
									if v179 == int32(0) {
										v182 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v182)
										v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v184
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v175
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v184
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_mul(v175, v175)
									} else {
										if v15 == int64(0) {
										} else {
											v194 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
											*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = base.F64_add(v194, v175)
											v198 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
											*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_add(base.F64_mul(v175, v175), v198)
											v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											if base.Ui32(v178) < base.Ui32(v201) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
											} else {
											}
											v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											if base.Ui32(v204) < base.Ui32(v178) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
											} else {
											}
											v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
											v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
											if base.Ui64(v207) < base.Ui64(v208) {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v207
											} else {
											}
											v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
											if base.Ui64(v207) <= base.Ui64(v211) {
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v207
											}
										}
									}
									m.G0 = v10 + int32(784)
									return
								}
							}
						}
					} else {
						v168 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v168
						v171 = F_delete_tree(m, v148, v168)
						mBase = m.M
						v172 = m.ExcPending
						if v172 != 0 {
							return
						} else {
							v175 = base.F64_convert_i64_u(v15)
							v178 = v125 - (v10 + int32(16))
							v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
							if v179 == int32(0) {
								v182 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v182)
								v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v184
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v175
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v184
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_mul(v175, v175)
							} else {
								if v15 == int64(0) {
								} else {
									v194 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = base.F64_add(v194, v175)
									v198 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_add(base.F64_mul(v175, v175), v198)
									v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									if base.Ui32(v178) < base.Ui32(v201) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
									} else {
									}
									v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									if base.Ui32(v204) < base.Ui32(v178) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
									} else {
									}
									v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
									v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
									if base.Ui64(v207) < base.Ui64(v208) {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v207
									} else {
									}
									v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
									if base.Ui64(v207) <= base.Ui64(v211) {
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v207
									}
								}
							}
							m.G0 = v10 + int32(784)
							return
						}
					}
				}
			}
		}
	}
}
