package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10Field_blob12value_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v11 int64
	_ = v11
	var v14 int64
	_ = v14
	var v17 int64
	_ = v17
	var v23 int64
	_ = v23
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	switch v5 - int32(1) {
	case 0:
		v8 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		return base.I32_wrap_i64(v8)
	case 1:
		v11 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 2))))
		return base.I32_wrap_i64(v11)
	case 2:
		v14 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 2))))
		v17 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(2))), 0, 1))))
		return base.I32_wrap_i64(v14 | v17<<(uint(int64(16))%64))
	case 3:
		v23 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))))
		return base.I32_wrap_i64(v23)
	default:
		v27 = int64(0)
		return base.I32_wrap_i64(v27)
	case 7:
		v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8)))
		v27 = v26
		return base.I32_wrap_i64(v27)
	}
}
func F__ZN10Field_blob15print_key_valueEP6Stringj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v24 int64
	_ = v24
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 444, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		if v9 == int32(18519724) {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v14)), 0, 4)))
			switch v14 - int32(1) {
			case 0:
				v19 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
				v30 = v19
			case 1:
				v20 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
				v30 = v20
			case 2:
				v21 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
				v24 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(2))), 0, 1))))
				v30 = v21 | v24<<(uint(int64(16))%64)
			case 3:
				v28 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))))
				v30 = v28
			default:
				v30 = int64(0)
			case 7:
				v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
				v30 = v29
			}
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 444, 4)))
			v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				F__ZN6String15append_semi_hexEPKcjPK15charset_info_st(m, l1, v16, base.I32_wrap_i64(v30), v34)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 132, 4)))
			v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l1)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F__ZN10Field_geom21load_data_set_no_dataEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v55 int32
	_ = v55
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v11 = v9 + int32(4)
	if v11 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		base.MemoryFill(m, v12, int32(0), v11)
	} else {
	}
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v15 == int32(0) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 484, 4)))
		if v19 != 0 {
			v38 = v18
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 352, 4)))
			v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
			v45 = v39 + int32(base.Ui32(v40)>>(uint(int32(3))%32))&int32(8184)
			v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8))) = v46 | int64(1)<<(uint(base.I64_extend_i32_u(v40))%64)
			v55 = int32(0)
			m.G0 = v7 + int32(16)
			return v55
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 688, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v20
			F_my_error(m, int32(1263), int32(0), v7)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v55 = int32(1)
				m.G0 = v7 + int32(16)
				return v55
			}
		}
	} else {
		v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
		v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
		v35 = v33 | v34
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v35)
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v38 = v37
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 352, 4)))
		v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
		v45 = v39 + int32(base.Ui32(v40)>>(uint(int32(3))%32))&int32(8184)
		v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8))) = v46 | int64(1)<<(uint(base.I64_extend_i32_u(v40))%64)
		v55 = int32(0)
		m.G0 = v7 + int32(16)
		return v55
	}
}
func F__ZN10Field_null5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	v6 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18549028, 0, 1))) = uint8(v6)
	return int32(0)
}
func F__ZN10Field_null5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18549028, 0, 1))) = uint8(v4)
	return int32(0)
}
func F__ZN10Field_time13store_decimalEPK10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 int64
	_ = v58
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v167, v167__h uint64
	_, _ = v167, v167__h
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	v6 = m.G0
	v8 = v6 - int32(592)
	m.G0 = v8
	base.MemoryFill(m, v8+int32(52), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 564, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = int32(16058544)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v18 != 0 {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
		v31 = v19
		v32 = v19
	} else {
		v20 = m.G1
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v24 != 0 {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
			v31 = v23
			v32 = v25
		} else {
			v26 = m.G1
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(372))), 0, 4)))
			v31 = v23
			v32 = v29
		}
	}
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1884, 1))))
	if v35&int32(4) != 0 {
		v38 = int32(64)
	} else {
		v38 = int32(32)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v38 | int32(33554436)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 304, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		return int32(0)
	} else {
		v51 = v8 + int32(568)
		v56 = F__Z18my_decimal2secondsPK10my_decimalPyPmS3_(m, l1, v51, v8+int32(576), v8+int32(584))
		mBase = m.M
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 1))) = uint8(v56)
		v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 13, 1))) = uint8(base.B2i32(base.Ui64(int64(9223372036854775806)) < base.Ui64(v58)))
		v68 = F__ZN4TimeC2EP3THDPiRK4Sec9RKNS_7OptionsE(m, v8+int32(8), v31, v8+int32(44), v8+int32(568), v8)
		mBase = m.M
		v69 = m.ExcPending
		if v69 != 0 {
			return int32(0)
		} else {
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			v72 = v70 & int32(96)
			v74 = v8 + int32(44)
			if v72 != int32(64) {
				if v72 != int32(32) {
					if v72 != 0 {
					} else {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 4)))
						if v79 != int32(2) {
						} else {
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4)))
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v46)<<(uint(int32(3))%32))), 18548192, 4)))
							v88 = base.I32_rem_s(v82, v87)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4))) = v82 - v88
							if v88 != v82 {
							} else {
								v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 1))))
								if v92 == int32(0) {
								} else {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
									if v95 != 0 {
									} else {
										v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
										if v96 != 0 {
										} else {
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4)))
											if v97 != 0 {
											} else {
												v98 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 1))) = uint8(v98)
											}
										}
									}
								}
							}
						}
					}
				} else {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 4)))
					if v100 != int32(2) {
					} else {
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4)))
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v46)<<(uint(int32(3))%32))), 18548192, 4)))
						v109 = base.I32_rem_s(v103, v108)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4))) = v103 - v109
						if v109 != v103 {
						} else {
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 1))))
							if v113 == int32(0) {
							} else {
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
								if v116 != 0 {
								} else {
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
									if v117 != 0 {
									} else {
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4)))
										if v118 != 0 {
										} else {
											v119 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 1))) = uint8(v119)
										}
									}
								}
							}
						}
					}
				}
			} else {
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 4)))
				if v121 != int32(2) {
				} else {
					if v46 == int32(6) {
					} else {
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4)))
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46<<(uint(int32(2))%32))), 16949776, 4)))
						v133 = base.I32_div_u_s(v129+int32(500), int32(1000))
						v134 = v126 + v133
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4))) = v134
						if base.Ui32(v134) < base.Ui32(int32(1000000)) {
						} else {
							v139 = base.I32_rem_u_s(v134, int32(1000000))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4))) = v139
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4)))
							if base.Ui32(v141) <= base.Ui32(int32(58)) {
								v147 = v141 + int32(1)
							} else {
								v147 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4))) = v147
							if base.Ui32(v141) < base.Ui32(int32(59)) {
							} else {
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
								if base.Ui32(v151) <= base.Ui32(int32(58)) {
									v157 = v151 + int32(1)
								} else {
									v157 = int32(0)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4))) = v157
								if base.Ui32(v151) < base.Ui32(int32(59)) {
								} else {
									v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
									v163 = v161 + int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4))) = v163
									if base.Ui32(v163) < base.Ui32(int32(839)) {
									} else {
										v167, v167__h = 0x3b00000346, 0xf423f0000003b
										base.Simd_p_v128_store(m, v68, int32(12), v167, v167__h)
										v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v170 | int32(2)
									}
								}
							}
						}
					}
					v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4)))
					v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v46)<<(uint(int32(3))%32))), 18548192, 4)))
					v181 = base.I32_rem_s(v175, v180)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4))) = v175 - v181
					if v181 != v175 {
					} else {
						v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 1))))
						if v185 == int32(0) {
						} else {
							v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
							if v188 != 0 {
							} else {
								v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
								if v189 != 0 {
								} else {
									v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4)))
									if v190 != 0 {
									} else {
										v191 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 1))) = uint8(v191)
									}
								}
							}
						}
					}
				}
			}
			v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
			v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 4)))
			if v199 != int32(2) {
				v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 192, 4)))
				v203 = m.T0[v202].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v204 = m.ExcPending
				if v204 != 0 {
					return int32(0)
				} else {
					v208 = v198 & int32(8)
					if v208 != 0 {
						v209 = int32(1264)
					} else {
						v209 = int32(1265)
					}
					F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, v209, v8+int32(48), int32(8635950))
					mBase = m.M
					v214 = m.ExcPending
					if v214 != 0 {
						return int32(0)
					} else {
						if v208 != 0 {
							v217 = int32(2)
						} else {
							v217 = int32(1)
						}
						v227 = v217
						m.G0 = v8 + int32(592)
						return v227
					}
				}
			} else {
				v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 584, 4)))
				m.T0[v218].(func(*base.Module, int32, int32))(m, l0, v68)
				mBase = m.M
				v220 = m.ExcPending
				if v220 != 0 {
					return int32(0)
				} else {
					v224 = F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m, l0, v198, v8+int32(48), int32(8635950))
					mBase = m.M
					v225 = m.ExcPending
					if v225 != 0 {
						return int32(0)
					} else {
						v227 = v224
						m.G0 = v8 + int32(592)
						return v227
					}
				}
			}
		}
	}
}
func F__ZN10Field_time14store_time_decEPK13st_mysql_timej(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	v7 = m.G0
	v9 = v7 - int32(560)
	m.G0 = v9
	base.MemoryFill(m, v9+int32(44), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(16058372)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v20 != 0 {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4)))
		v26 = v21
	} else {
		v22 = m.G1
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(372))), 0, 4)))
		v26 = v25
	}
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1884, 1))))
	if v29&int32(4) != 0 {
		v32 = int32(64)
	} else {
		v32 = int32(32)
	}
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 304, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		return int32(0)
	} else {
		v40 = v9 + int32(36)
		v41 = F__ZN4TimeC2EPiPK13st_mysql_timel(m, v9, v40, l1, v19)
		mBase = m.M
		v43 = v32 & int32(96)
		if v43 != int32(64) {
			if v43 != int32(32) {
				if v43 != 0 {
				} else {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4)))
					if v50 != int32(2) {
					} else {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v35)<<(uint(int32(3))%32))), 18548192, 4)))
						v59 = base.I32_rem_s(v53, v58)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4))) = v53 - v59
						if v59 != v53 {
						} else {
							v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 1))))
							if v63 == int32(0) {
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
								if v66 != 0 {
								} else {
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
									if v67 != 0 {
									} else {
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
										if v68 != 0 {
										} else {
											v69 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 1))) = uint8(v69)
										}
									}
								}
							}
						}
					}
				}
			} else {
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4)))
				if v71 != int32(2) {
				} else {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v35)<<(uint(int32(3))%32))), 18548192, 4)))
					v80 = base.I32_rem_s(v74, v79)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4))) = v74 - v80
					if v80 != v74 {
					} else {
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 1))))
						if v84 == int32(0) {
						} else {
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
							if v87 != 0 {
							} else {
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
								if v88 != 0 {
								} else {
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
									if v89 != 0 {
									} else {
										v90 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 1))) = uint8(v90)
									}
								}
							}
						}
					}
				}
			}
		} else {
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4)))
			if v92 != int32(2) {
			} else {
				if v35 == int32(6) {
				} else {
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35<<(uint(int32(2))%32))), 16949776, 4)))
					v104 = base.I32_div_u_s(v100+int32(500), int32(1000))
					v105 = v97 + v104
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4))) = v105
					if base.Ui32(v105) < base.Ui32(int32(1000000)) {
					} else {
						v110 = base.I32_rem_u_s(v105, int32(1000000))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4))) = v110
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
						if base.Ui32(v112) <= base.Ui32(int32(58)) {
							v118 = v112 + int32(1)
						} else {
							v118 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4))) = v118
						if base.Ui32(v112) < base.Ui32(int32(59)) {
						} else {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
							if base.Ui32(v122) <= base.Ui32(int32(58)) {
								v128 = v122 + int32(1)
							} else {
								v128 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4))) = v128
							if base.Ui32(v122) < base.Ui32(int32(59)) {
							} else {
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
								v134 = v132 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = v134
								if base.Ui32(v134) < base.Ui32(int32(839)) {
								} else {
									v138, v138__h = 0x3b00000346, 0xf423f0000003b
									base.Simd_p_v128_store(m, v41, int32(12), v138, v138__h)
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v141 | int32(2)
								}
							}
						}
					}
				}
				v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
				v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v35)<<(uint(int32(3))%32))), 18548192, 4)))
				v152 = base.I32_rem_s(v146, v151)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4))) = v146 - v152
				if v152 != v146 {
				} else {
					v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 1))))
					if v156 == int32(0) {
					} else {
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
						if v159 != 0 {
						} else {
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
							if v160 != 0 {
							} else {
								v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
								if v161 != 0 {
								} else {
									v162 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 1))) = uint8(v162)
								}
							}
						}
					}
				}
			}
		}
		v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
		v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4)))
		if v170 != int32(2) {
			v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 192, 4)))
			v174 = m.T0[v173].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v175 = m.ExcPending
			if v175 != 0 {
				return int32(0)
			} else {
				v179 = v169 & int32(8)
				if v179 != 0 {
					v180 = int32(1264)
				} else {
					v180 = int32(1265)
				}
				F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, v180, v9+int32(40), int32(8635950))
				mBase = m.M
				v185 = m.ExcPending
				if v185 != 0 {
					return int32(0)
				} else {
					if v179 != 0 {
						v188 = int32(2)
					} else {
						v188 = int32(1)
					}
					v198 = v188
					m.G0 = v9 + int32(560)
					return v198
				}
			}
		} else {
			v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 584, 4)))
			m.T0[v189].(func(*base.Module, int32, int32))(m, l0, v41)
			mBase = m.M
			v191 = m.ExcPending
			if v191 != 0 {
				return int32(0)
			} else {
				v195 = F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m, l0, v169, v9+int32(40), int32(8635950))
				mBase = m.M
				v196 = m.ExcPending
				if v196 != 0 {
					return int32(0)
				} else {
					v198 = v195
					m.G0 = v9 + int32(560)
					return v198
				}
			}
		}
	}
}
func F__ZN10Field_year5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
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
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v62 int64
	_ = v62
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	v6 = int64(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l1 < v6 {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v21 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v21)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v23 != 0 {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
			v29 = v24
		} else {
			v25 = m.G1
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(372))), 0, 4)))
			v29 = v28
		}
		v30 = int32(1)
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10364, 4)))
		if v31 < int32(2) {
			v72 = v30
			m.G0 = v10 + int32(16)
			return v72
		} else {
			v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10072, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10072, 8))) = v34 + int64(1)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 2516, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1056, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16248, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 688, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v41
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v29, int32(1), int32(1264), v40, v10)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				v72 = v30
				m.G0 = v10 + int32(16)
				return v72
			}
		}
	} else {
		if base.Ui64(int64(2155)) < base.Ui64(l1) {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v21 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v21)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v23 != 0 {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
				v29 = v24
			} else {
				v25 = m.G1
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(372))), 0, 4)))
				v29 = v28
			}
			v30 = int32(1)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10364, 4)))
			if v31 < int32(2) {
				v72 = v30
				m.G0 = v10 + int32(16)
				return v72
			} else {
				v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10072, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10072, 8))) = v34 + int64(1)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 2516, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1056, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16248, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 688, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 64, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v41
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v29, int32(1), int32(1264), v40, v10)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int32(0)
				} else {
					v72 = v30
					m.G0 = v10 + int32(16)
					return v72
				}
			}
		} else {
			if base.Ui64(int64(1800)) < base.Ui64(l1-int64(100)) {
				if l1 == int64(0) {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
					if v55 == int32(4) {
						v67 = v6
					} else {
						if base.Ui64(l1) <= base.Ui64(int64(69)) {
							v67 = l1 + int64(100)
						} else {
							v62 = int64(1900)
							if base.Ui64(v62) < base.Ui64(l1) {
								v66 = l1 - v62
							} else {
								v66 = l1
							}
							v67 = v66
						}
					}
				} else {
					if base.Ui64(l1) <= base.Ui64(int64(69)) {
						v67 = l1 + int64(100)
					} else {
						v62 = int64(1900)
						if base.Ui64(v62) < base.Ui64(l1) {
							v66 = l1 - v62
						} else {
							v66 = l1
						}
						v67 = v66
					}
				}
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v67)
				v72 = int32(0)
				m.G0 = v10 + int32(16)
				return v72
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v21 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v21)
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v23 != 0 {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
					v29 = v24
				} else {
					v25 = m.G1
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(372))), 0, 4)))
					v29 = v28
				}
				v30 = int32(1)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10364, 4)))
				if v31 < int32(2) {
					v72 = v30
					m.G0 = v10 + int32(16)
					return v72
				} else {
					v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10072, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10072, 8))) = v34 + int64(1)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 2516, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1056, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16248, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 688, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v44
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v41
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v29, int32(1), int32(1264), v40, v10)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v72 = v30
						m.G0 = v10 + int32(16)
						return v72
					}
				}
			}
		}
	}
}
func F__ZN10field_real11get_min_argEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 float64
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v3 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 2))))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519684, 0, 4)))
	v9 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l1, v3, v5, v7, int32(1))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return l1
	}
}
func F__ZN10field_real12get_opt_typeEP6Stringy(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v29 float64
	_ = v29
	var v34 float64
	_ = v34
	var v39 float64
	_ = v39
	var v48 float64
	_ = v48
	var v53 float64
	_ = v53
	var v62 float64
	_ = v62
	var v67 float64
	_ = v67
	var v76 float64
	_ = v76
	var v81 float64
	_ = v81
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 float64
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 float64
	_ = v110
	var v113 int32
	_ = v113
	var v115 float64
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	v10 = m.G0
	v12 = v10 - int32(800)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	if v14 == int32(0) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
		v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 2))))
		if base.Ui32(v19) <= base.Ui32(int32(30)) {
			v25 = v19 + int32(1)
		} else {
			v25 = int32(0)
		}
		v29 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
		if base.F64_ge(v29, float64(-128)) == int32(0) {
			if base.F64_ge(v29, float64(-32768)) == int32(0) {
				if base.F64_ge(v29, float64(-8.388608e+06)) == int32(0) {
					if base.F64_ge(v29, float64(-2.147483648e+09)) == int32(0) {
						v87 = int32(8881403)
					} else {
						v76 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
						if base.F64_ge(v29, float64(0)) != 0 {
							v81 = float64(4.294967295e+09)
						} else {
							v81 = float64(2.147483647e+09)
						}
						if base.F64_le(v76, v81) == int32(0) {
							v87 = int32(8881403)
						} else {
							v87 = int32(8881406)
						}
					}
				} else {
					v62 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
					if base.F64_ge(v29, float64(0)) != 0 {
						v67 = float64(1.6777215e+07)
					} else {
						v67 = float64(8.388607e+06)
					}
					if base.F64_le(v62, v67) == int32(0) {
						if base.F64_ge(v29, float64(-2.147483648e+09)) == int32(0) {
							v87 = int32(8881403)
						} else {
							v76 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
							if base.F64_ge(v29, float64(0)) != 0 {
								v81 = float64(4.294967295e+09)
							} else {
								v81 = float64(2.147483647e+09)
							}
							if base.F64_le(v76, v81) == int32(0) {
								v87 = int32(8881403)
							} else {
								v87 = int32(8881406)
							}
						}
					} else {
						v87 = int32(8881376)
					}
				}
			} else {
				v48 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
				if base.F64_ge(v29, float64(0)) != 0 {
					v53 = float64(65535)
				} else {
					v53 = float64(32767)
				}
				if base.F64_le(v48, v53) == int32(0) {
					if base.F64_ge(v29, float64(-8.388608e+06)) == int32(0) {
						if base.F64_ge(v29, float64(-2.147483648e+09)) == int32(0) {
							v87 = int32(8881403)
						} else {
							v76 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
							if base.F64_ge(v29, float64(0)) != 0 {
								v81 = float64(4.294967295e+09)
							} else {
								v81 = float64(2.147483647e+09)
							}
							if base.F64_le(v76, v81) == int32(0) {
								v87 = int32(8881403)
							} else {
								v87 = int32(8881406)
							}
						}
					} else {
						v62 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
						if base.F64_ge(v29, float64(0)) != 0 {
							v67 = float64(1.6777215e+07)
						} else {
							v67 = float64(8.388607e+06)
						}
						if base.F64_le(v62, v67) == int32(0) {
							if base.F64_ge(v29, float64(-2.147483648e+09)) == int32(0) {
								v87 = int32(8881403)
							} else {
								v76 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
								if base.F64_ge(v29, float64(0)) != 0 {
									v81 = float64(4.294967295e+09)
								} else {
									v81 = float64(2.147483647e+09)
								}
								if base.F64_le(v76, v81) == int32(0) {
									v87 = int32(8881403)
								} else {
									v87 = int32(8881406)
								}
							}
						} else {
							v87 = int32(8881376)
						}
					}
				} else {
					v87 = int32(8881390)
				}
			}
		} else {
			v34 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
			if base.F64_ge(v29, float64(0)) != 0 {
				v39 = float64(255)
			} else {
				v39 = float64(127)
			}
			if base.F64_le(v34, v39) == int32(0) {
				if base.F64_ge(v29, float64(-32768)) == int32(0) {
					if base.F64_ge(v29, float64(-8.388608e+06)) == int32(0) {
						if base.F64_ge(v29, float64(-2.147483648e+09)) == int32(0) {
							v87 = int32(8881403)
						} else {
							v76 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
							if base.F64_ge(v29, float64(0)) != 0 {
								v81 = float64(4.294967295e+09)
							} else {
								v81 = float64(2.147483647e+09)
							}
							if base.F64_le(v76, v81) == int32(0) {
								v87 = int32(8881403)
							} else {
								v87 = int32(8881406)
							}
						}
					} else {
						v62 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
						if base.F64_ge(v29, float64(0)) != 0 {
							v67 = float64(1.6777215e+07)
						} else {
							v67 = float64(8.388607e+06)
						}
						if base.F64_le(v62, v67) == int32(0) {
							if base.F64_ge(v29, float64(-2.147483648e+09)) == int32(0) {
								v87 = int32(8881403)
							} else {
								v76 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
								if base.F64_ge(v29, float64(0)) != 0 {
									v81 = float64(4.294967295e+09)
								} else {
									v81 = float64(2.147483647e+09)
								}
								if base.F64_le(v76, v81) == int32(0) {
									v87 = int32(8881403)
								} else {
									v87 = int32(8881406)
								}
							}
						} else {
							v87 = int32(8881376)
						}
					}
				} else {
					v48 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
					if base.F64_ge(v29, float64(0)) != 0 {
						v53 = float64(65535)
					} else {
						v53 = float64(32767)
					}
					if base.F64_le(v48, v53) == int32(0) {
						if base.F64_ge(v29, float64(-8.388608e+06)) == int32(0) {
							if base.F64_ge(v29, float64(-2.147483648e+09)) == int32(0) {
								v87 = int32(8881403)
							} else {
								v76 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
								if base.F64_ge(v29, float64(0)) != 0 {
									v81 = float64(4.294967295e+09)
								} else {
									v81 = float64(2.147483647e+09)
								}
								if base.F64_le(v76, v81) == int32(0) {
									v87 = int32(8881403)
								} else {
									v87 = int32(8881406)
								}
							}
						} else {
							v62 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
							if base.F64_ge(v29, float64(0)) != 0 {
								v67 = float64(1.6777215e+07)
							} else {
								v67 = float64(8.388607e+06)
							}
							if base.F64_le(v62, v67) == int32(0) {
								if base.F64_ge(v29, float64(-2.147483648e+09)) == int32(0) {
									v87 = int32(8881403)
								} else {
									v76 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
									if base.F64_ge(v29, float64(0)) != 0 {
										v81 = float64(4.294967295e+09)
									} else {
										v81 = float64(2.147483647e+09)
									}
									if base.F64_le(v76, v81) == int32(0) {
										v87 = int32(8881403)
									} else {
										v87 = int32(8881406)
									}
								}
							} else {
								v87 = int32(8881376)
							}
						}
					} else {
						v87 = int32(8881390)
					}
				}
			} else {
				v87 = int32(8881364)
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v17 - v25&int32(65535)
		v92 = F_snprintf(m, v12+int32(32), int32(766), v87, v12)
		mBase = m.M
		v93 = m.ExcPending
		if v93 != 0 {
			return
		} else {
			v95 = v12 + int32(32)
			v98 = F_strlen(m, v95)
			mBase = m.M
			v99 = F__ZN6String6appendEPKcm(m, l1, v95, v98)
			mBase = m.M
			v100 = m.ExcPending
			if v100 != 0 {
				return
			} else {
				v101 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
				if base.F64_ge(v101, float64(0)) == int32(0) {
					v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
					v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 112, 4)))
					v176 = m.T0[v175].(func(*base.Module, int32) int32)(m, v173)
					mBase = m.M
					v177 = m.ExcPending
					if v177 != 0 {
						return
					} else {
						if v176 != 0 {
							m.G0 = v12 + int32(800)
							return
						} else {
							v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
							v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 2))))
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							if v179-v180 == int32(-2) {
								m.G0 = v12 + int32(800)
								return
							} else {
								v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 152, 4)))
								v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 138, 1))))
								if v185 != int32(1) {
									m.G0 = v12 + int32(800)
									return
								} else {
									v190 = F__ZN6String6appendEPKcm(m, l1, int32(8760993), int32(9))
									mBase = m.M
									v191 = m.ExcPending
									if v191 != 0 {
										return
									} else {
										m.G0 = v12 + int32(800)
										return
									}
								}
							}
						}
					}
				} else {
					v108 = F__ZN6String6appendEPKcm(m, l1, int32(8792923), int32(9))
					mBase = m.M
					v109 = m.ExcPending
					if v109 != 0 {
						return
					} else {
						v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
						v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 112, 4)))
						v176 = m.T0[v175].(func(*base.Module, int32) int32)(m, v173)
						mBase = m.M
						v177 = m.ExcPending
						if v177 != 0 {
							return
						} else {
							if v176 != 0 {
								m.G0 = v12 + int32(800)
								return
							} else {
								v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
								v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 2))))
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								if v179-v180 == int32(-2) {
									m.G0 = v12 + int32(800)
									return
								} else {
									v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 152, 4)))
									v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 138, 1))))
									if v185 != int32(1) {
										m.G0 = v12 + int32(800)
										return
									} else {
										v190 = F__ZN6String6appendEPKcm(m, l1, int32(8760993), int32(9))
										mBase = m.M
										v191 = m.ExcPending
										if v191 != 0 {
											return
										} else {
											m.G0 = v12 + int32(800)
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
	} else {
		v110 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
		v113 = int32(0)
		v115 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
		v120 = base.B2i32(base.F64_ge(v110, float64(-3.4028234663852886e+38)) == v113) | base.B2i32(base.F64_le(v115, float64(3.4028234663852886e+38)) == v113)
		v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
		v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 2))))
		if base.Ui32(int32(31)) <= base.Ui32(v122) {
			if v120 == int32(0) {
				v129 = F__ZN6String6appendEPKcm(m, l1, int32(8730591), int32(5))
				mBase = m.M
				v130 = m.ExcPending
				if v130 != 0 {
					return
				} else {
					v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
					v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 112, 4)))
					v176 = m.T0[v175].(func(*base.Module, int32) int32)(m, v173)
					mBase = m.M
					v177 = m.ExcPending
					if v177 != 0 {
						return
					} else {
						if v176 != 0 {
							m.G0 = v12 + int32(800)
							return
						} else {
							v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
							v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 2))))
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							if v179-v180 == int32(-2) {
								m.G0 = v12 + int32(800)
								return
							} else {
								v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 152, 4)))
								v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 138, 1))))
								if v185 != int32(1) {
									m.G0 = v12 + int32(800)
									return
								} else {
									v190 = F__ZN6String6appendEPKcm(m, l1, int32(8760993), int32(9))
									mBase = m.M
									v191 = m.ExcPending
									if v191 != 0 {
										return
									} else {
										m.G0 = v12 + int32(800)
										return
									}
								}
							}
						}
					}
				}
			} else {
				v133 = F__ZN6String6appendEPKcm(m, l1, int32(8779917), int32(6))
				mBase = m.M
				v134 = m.ExcPending
				if v134 != 0 {
					return
				} else {
					v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
					v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 112, 4)))
					v176 = m.T0[v175].(func(*base.Module, int32) int32)(m, v173)
					mBase = m.M
					v177 = m.ExcPending
					if v177 != 0 {
						return
					} else {
						if v176 != 0 {
							m.G0 = v12 + int32(800)
							return
						} else {
							v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
							v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 2))))
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							if v179-v180 == int32(-2) {
								m.G0 = v12 + int32(800)
								return
							} else {
								v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 152, 4)))
								v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 138, 1))))
								if v185 != int32(1) {
									m.G0 = v12 + int32(800)
									return
								} else {
									v190 = F__ZN6String6appendEPKcm(m, l1, int32(8760993), int32(9))
									mBase = m.M
									v191 = m.ExcPending
									if v191 != 0 {
										return
									} else {
										m.G0 = v12 + int32(800)
										return
									}
								}
							}
						}
					}
				}
			}
		} else {
			v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if v120 == int32(0) {
				v149 = v14 - (v122+int32(1))&int32(65535)
				v150 = int32(8881311)
			} else {
				v149 = v14 + base.I32_extend16_s(v122^int32(-1))
				v150 = int32(8881324)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v14
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v149 + v135
			v159 = F_snprintf(m, v12+int32(32), int32(766), v150, v12+int32(16))
			mBase = m.M
			v160 = m.ExcPending
			if v160 != 0 {
				return
			} else {
				v162 = v12 + int32(32)
				v165 = F_strlen(m, v162)
				mBase = m.M
				v166 = F__ZN6String6appendEPKcm(m, l1, v162, v165)
				mBase = m.M
				v167 = m.ExcPending
				if v167 != 0 {
					return
				} else {
					v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
					v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 112, 4)))
					v176 = m.T0[v175].(func(*base.Module, int32) int32)(m, v173)
					mBase = m.M
					v177 = m.ExcPending
					if v177 != 0 {
						return
					} else {
						if v176 != 0 {
							m.G0 = v12 + int32(800)
							return
						} else {
							v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
							v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 2))))
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							if v179-v180 == int32(-2) {
								m.G0 = v12 + int32(800)
								return
							} else {
								v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 152, 4)))
								v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 138, 1))))
								if v185 != int32(1) {
									m.G0 = v12 + int32(800)
									return
								} else {
									v190 = F__ZN6String6appendEPKcm(m, l1, int32(8760993), int32(9))
									mBase = m.M
									v191 = m.ExcPending
									if v191 != 0 {
										return
									} else {
										m.G0 = v12 + int32(800)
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
