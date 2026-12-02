package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK17Type_handler_bool22Item_update_null_valueEP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 172, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		return
	}
}
func F__ZNK17Type_handler_long21type_handler_unsignedEv(m *base.Module, l0 int32) int32 {
	return int32(18767612)
}
func F__ZNK17Type_handler_null33Column_definition_redefine_stage1EP17Column_definitionPKS0_PK7handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int64
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v5
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v11
	v13 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v15
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 2))) = uint16(v17)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 34, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 34, 1))) = uint8(v19)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v23
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 1))) = uint8(v25)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4))) = v27
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = v33
	v35 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v35
	return v35
}
func F__ZNK17Type_handler_time32Column_definition_prepare_stage2EP17Column_definitionP7handlery(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(88)
	return int32(0)
}
func F__ZNK17Type_handler_tiny27make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v38 int64
	_ = v38
	var v59 int32
	_ = v59
	var v82 int32
	_ = v82
	v6 = m.G0
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 139, 1))))
	v9 = F_alloc_root(m, l1, int32(144))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = int32(0)
			v21 = int32(8951523)
			v22 = int32(1)
			v28 = v7 & v22
			v29, v29__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16038456)
			v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = v38
			base.Simd_p_v128_store(m, v9, int32(40), v29, v29__h)
			base.Simd_p_v128_store(m, v9, int32(56), v29, v29__h)
			base.Simd_p_v128_store(m, v9, int32(72), v29, v29__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 103, 1))) = uint8(v19)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 102, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = int32(4)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 89, 1))) = uint8(v19)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 1))) = uint8(v19)
			base.Simd_p_v128_store(m, v9, int32(116), v29, v29__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v19
			v59 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = v59
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4))) = v19
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 2))) = uint16(v19)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v21
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 139, 1))) = uint8(v28)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 138, 1))) = uint8(v19)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 2))) = uint16(v19)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16037864)
			if v19|v28 != 0 {
				if v28 != 0 {
					v82 = int32(32)
				} else {
					v82 = v59
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = v82
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16041548)
		} else {
		}
		return v9
	}
}
func F__ZNK17Type_handler_tiny9Item_sendEP4ItemP8ProtocolP8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 132, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int64)(m, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		if v13 == int32(0) {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4)))
			v17 = m.T0[v16].(func(*base.Module, int32, int64) int32)(m, l2, v8)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				return v17
			}
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				return v21
			}
		}
	}
}
func F__ZNK17Type_handler_year13Item_get_dateEP3THDP4ItemPN8Temporal4WarnEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	var v17 int64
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
	var v31 int64
	_ = v31
	var v34 int64
	_ = v34
	var v37 int64
	_ = v37
	var v46 int64
	_ = v46
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int64
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v80 int32
	_ = v80
	var v82 int64
	_ = v82
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int64
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v110 int64
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int64
	_ = v120
	var v121 int32
	_ = v121
	var v125 int64
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156, v156__h uint64
	_, _ = v156, v156__h
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v190 int32
	_ = v190
	var v194 int64
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v202 int64
	_ = v202
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v212 int64
	_ = v212
	var v217 int32
	_ = v217
	var v223 int64
	_ = v223
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int64)(m, l2)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
		v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, l2)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return
		} else {
			if v20 == int32(0) {
				if v19&int32(1) != 0 {
					v31 = int64(9999)
				} else {
					v31 = int64(0)
				}
				if v17 < int64(0) {
					v51 = v31
				} else {
					v34 = int64(9999)
					if base.Ui64(v34) < base.Ui64(v17) {
						v51 = v34
					} else {
						v37 = v17
						if v23 != int32(18767732) {
							v51 = v37
						} else {
							if base.Ui64(v37) < base.Ui64(int64(1901)) {
								v46 = v37 + int64(1900)
							} else {
								v46 = v37
							}
							if base.Ui64(v37) < base.Ui64(int64(70)) {
								v49 = v37 + int64(2000)
							} else {
								v49 = v46
							}
							v51 = v49
						}
					}
				}
			} else {
				v37 = int64(0)
				if v23 != int32(18767732) {
					v51 = v37
				} else {
					if base.Ui64(v37) < base.Ui64(int64(1901)) {
						v46 = v37 + int64(1900)
					} else {
						v46 = v37
					}
					if base.Ui64(v37) < base.Ui64(int64(70)) {
						v49 = v37 + int64(2000)
					} else {
						v49 = v46
					}
					v51 = v49
				}
			}
			if l4 == int32(0) {
			} else {
				if v20 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = int32(-2)
				} else {
					v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
					v57 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v57
					v62 = v51 * int64(10000) & int64(4294967280)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v62
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 2))) = uint16(v57)
					v67 = l3 + int32(512)
					if l3 != 0 {
						v69 = v67
					} else {
						v69 = v57
					}
					if l5&int32(24) != 0 {
						v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))))
						v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
						if base.Ui64(int64(98991231239999)) < base.Ui64(v75-int64(999999995960)) {
							if base.Ui64(int64(876494160000)) <= base.Ui64(v75) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(2)
								v138 = int32(1)
							} else {
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v92 = F_number_to_time_only(m, v74, v75, v90, int32(87649415), l4, v69)
								mBase = m.M
								v138 = base.B2i32(v92 != int32(0))
							}
						} else {
							if v74 != 0 {
								if base.Ui64(int64(876494160000)) <= base.Ui64(v75) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(2)
									v138 = int32(1)
								} else {
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
									v92 = F_number_to_time_only(m, v74, v75, v90, int32(87649415), l4, v69)
									mBase = m.M
									v138 = base.B2i32(v92 != int32(0))
								}
							} else {
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v82 = F_number_to_datetime_or_date(m, v75, v80, l4, int64(33554432), v69)
								mBase = m.M
								v138 = base.B2i32(v82 == int64(-1))
							}
						}
					} else {
						if l5&int32(4) != 0 {
							v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
							if base.Ui64(v97) <= base.Ui64(int64(9999999)) {
								v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))))
								v128 = v100
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v132 = F_number_to_time_only(m, base.I32_extend8_s(v128), v97, v130, int32(838), l4, v69)
								mBase = m.M
								v134 = v132
							} else {
								v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))))
								if base.Ui64(int64(99991231235959)) < base.Ui64(v97) {
									v128 = v101
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
									v132 = F_number_to_time_only(m, base.I32_extend8_s(v128), v97, v130, int32(838), l4, v69)
									mBase = m.M
									v134 = v132
								} else {
									if v101&int32(1) != 0 {
										v128 = v101
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
										v132 = F_number_to_time_only(m, base.I32_extend8_s(v128), v97, v130, int32(838), l4, v69)
										mBase = m.M
										v134 = v132
									} else {
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
										v110 = F_number_to_datetime_or_date(m, v97, v106, l4, base.I64_extend_i32_u(l5&int32(58720256)), v69)
										mBase = m.M
										v134 = base.I32_wrap_i64(int64(base.Ui64(v110) >> (uint(int64(63)) % 64)))
									}
								}
							}
							v138 = base.B2i32(v134 != int32(0))
						} else {
							v114 = int32(1)
							v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))))
							if v115 == v114 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(2)
								v138 = v114
							} else {
								v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v125 = F_number_to_datetime_or_date(m, v120, v121, l4, base.I64_extend_i32_u(l5&int32(58720256)), v69)
								mBase = m.M
								v138 = base.B2i32(v125 == int64(-1))
							}
						}
					}
					v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 13, 1))))
					if v140 == int32(1) {
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v143 | int32(1)
					} else {
					}
					if v138 != 0 {
						if l5&int32(4) != 0 {
							v151 = int32(2)
						} else {
							v151 = int32(1)
						}
						if l5&int32(1) != 0 {
							v155 = v151
						} else {
							v155 = int32(-2)
						}
						v156, v156__h = 0x0, 0x0
						base.Simd_p_v128_store(m, l4, int32(16), v156, v156__h)
						base.Simd_p_v128_store(m, l4, int32(0), v156, v156__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = v155
					} else {
					}
					v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
					if v163 == int32(0) {
					} else {
						if v56&int32(1) != 0 {
							v170 = int32(10)
						} else {
							v170 = int32(-10)
						}
						v175 = m.G0
						v177 = v175 - int32(80)
						if int64(0) <= v62 {
							if v62 != int64(0) {
								v194 = v62
								v195 = l3
								v196 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 64, 1))) = uint8(v196)
								v199 = v177 - int32(-64)
								if base.Ui64(int64(2147483648)) <= base.Ui64(v194) {
									v202 = v194
									v205 = v199
									for {
										v210 = v205 - int32(1)
										v212 = base.I64_div_u_s(v202, int64(10))
										v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v202+v212*int64(4294967286)))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v217)
										if base.Ui64(int64(21474836479)) < base.Ui64(v202) {
											v202 = v212
											v205 = v210
											continue
										} else {
											break
										}
										break
									}
									if base.Ui64(v202) < base.Ui64(int64(10)) {
										v254 = v210
									} else {
										v223 = v212
										v226 = v210
										v233 = base.I32_wrap_i64(v223)
										v234 = v226
										for {
											v239 = v234 - int32(1)
											v241 = base.I32_div_u_s(v233, int32(10))
											v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v241*int32(246)+v233)&int32(255))), 9690384, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))) = uint8(v247)
											if base.Ui32(int32(9)) < base.Ui32(v233) {
												v233 = v241
												v234 = v239
												continue
											} else {
												break
											}
											break
										}
										v254 = v239
									}
								} else {
									v223 = v194
									v226 = v199
									v233 = base.I32_wrap_i64(v223)
									v234 = v226
									for {
										v239 = v234 - int32(1)
										v241 = base.I32_div_u_s(v233, int32(10))
										v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v241*int32(246)+v233)&int32(255))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))) = uint8(v247)
										if base.Ui32(int32(9)) < base.Ui32(v233) {
											v233 = v241
											v234 = v239
											continue
										} else {
											break
										}
										break
									}
									v254 = v239
								}
								v262 = v195 - int32(1)
								v263 = v254
								for {
									v267 = int32(1)
									v268 = v262 + v267
									v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v269)
									if v269 != 0 {
										v262 = v268
										v263 = v263 + v267
										continue
									} else {
										break
									}
									break
								}
							} else {
								v190 = int32(48)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v190)
							}
						} else {
							if int32(0) <= v170 {
								if v62 != int64(0) {
									v194 = v62
									v195 = l3
									v196 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 64, 1))) = uint8(v196)
									v199 = v177 - int32(-64)
									if base.Ui64(int64(2147483648)) <= base.Ui64(v194) {
										v202 = v194
										v205 = v199
										for {
											v210 = v205 - int32(1)
											v212 = base.I64_div_u_s(v202, int64(10))
											v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v202+v212*int64(4294967286)))), 9690384, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v217)
											if base.Ui64(int64(21474836479)) < base.Ui64(v202) {
												v202 = v212
												v205 = v210
												continue
											} else {
												break
											}
											break
										}
										if base.Ui64(v202) < base.Ui64(int64(10)) {
											v254 = v210
										} else {
											v223 = v212
											v226 = v210
											v233 = base.I32_wrap_i64(v223)
											v234 = v226
											for {
												v239 = v234 - int32(1)
												v241 = base.I32_div_u_s(v233, int32(10))
												v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v241*int32(246)+v233)&int32(255))), 9690384, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))) = uint8(v247)
												if base.Ui32(int32(9)) < base.Ui32(v233) {
													v233 = v241
													v234 = v239
													continue
												} else {
													break
												}
												break
											}
											v254 = v239
										}
									} else {
										v223 = v194
										v226 = v199
										v233 = base.I32_wrap_i64(v223)
										v234 = v226
										for {
											v239 = v234 - int32(1)
											v241 = base.I32_div_u_s(v233, int32(10))
											v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v241*int32(246)+v233)&int32(255))), 9690384, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))) = uint8(v247)
											if base.Ui32(int32(9)) < base.Ui32(v233) {
												v233 = v241
												v234 = v239
												continue
											} else {
												break
											}
											break
										}
										v254 = v239
									}
									v262 = v195 - int32(1)
									v263 = v254
									for {
										v267 = int32(1)
										v268 = v262 + v267
										v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v269)
										if v269 != 0 {
											v262 = v268
											v263 = v263 + v267
											continue
										} else {
											break
										}
										break
									}
								} else {
									v190 = int32(48)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v190)
								}
							} else {
								v182 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v182)
								v194 = int64(0) - v62
								v195 = l3 + int32(1)
								v196 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 64, 1))) = uint8(v196)
								v199 = v177 - int32(-64)
								if base.Ui64(int64(2147483648)) <= base.Ui64(v194) {
									v202 = v194
									v205 = v199
									for {
										v210 = v205 - int32(1)
										v212 = base.I64_div_u_s(v202, int64(10))
										v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v202+v212*int64(4294967286)))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v217)
										if base.Ui64(int64(21474836479)) < base.Ui64(v202) {
											v202 = v212
											v205 = v210
											continue
										} else {
											break
										}
										break
									}
									if base.Ui64(v202) < base.Ui64(int64(10)) {
										v254 = v210
									} else {
										v223 = v212
										v226 = v210
										v233 = base.I32_wrap_i64(v223)
										v234 = v226
										for {
											v239 = v234 - int32(1)
											v241 = base.I32_div_u_s(v233, int32(10))
											v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v241*int32(246)+v233)&int32(255))), 9690384, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))) = uint8(v247)
											if base.Ui32(int32(9)) < base.Ui32(v233) {
												v233 = v241
												v234 = v239
												continue
											} else {
												break
											}
											break
										}
										v254 = v239
									}
								} else {
									v223 = v194
									v226 = v199
									v233 = base.I32_wrap_i64(v223)
									v234 = v226
									for {
										v239 = v234 - int32(1)
										v241 = base.I32_div_u_s(v233, int32(10))
										v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v241*int32(246)+v233)&int32(255))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))) = uint8(v247)
										if base.Ui32(int32(9)) < base.Ui32(v233) {
											v233 = v241
											v234 = v239
											continue
										} else {
											break
										}
										break
									}
									v254 = v239
								}
								v262 = v195 - int32(1)
								v263 = v254
								for {
									v267 = int32(1)
									v268 = v262 + v267
									v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v269)
									if v269 != 0 {
										v262 = v268
										v263 = v263 + v267
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
				}
			}
			m.G0 = v13 + int32(16)
			return
		}
	}
}
func F__ZNK17Type_handler_year38Column_definition_reuse_fix_attributesEP3THDP17Column_definitionPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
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
	var v33 int32
	_ = v33
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	if v10 != int64(4) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v10
		v20 = F_my_snprintf(m, v6+int32(-32), int32(29), int32(8865564), v6+int32(-48))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1148, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(8889321)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v6 + int32(-32)
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1287), v24, v8)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return
			} else {
				m.G0 = v8 - int32(-64)
				return
			}
		}
	} else {
		m.G0 = v8 - int32(-64)
		return
	}
}
