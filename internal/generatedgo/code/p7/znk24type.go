package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK24Type_handler_blob_common26Key_part_spec_init_primaryEP13Key_part_specRK17Column_definitionPK7handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v5 * v7
	v11 = F__ZNK13Key_part_spec18check_key_for_blobEPK7handler(m, l1, l3)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			v17 = int32(1)
			return v17
		} else {
			v15 = F__ZNK13Key_part_spec25check_key_length_for_blobEv(m, l1)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				v17 = v15
				return v17
			}
		}
	}
}
func F__ZNK24Type_handler_blob_common27make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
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
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v61 int64
	_ = v61
	var v81 int32
	_ = v81
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int64
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = l3 & int32(255)
	if base.Ui32(v12-int32(5)) < base.Ui32(int32(-4)) {
		v147 = int32(0)
		m.G0 = v9 + int32(16)
		return v147
	} else {
		v18 = F_alloc_root(m, l1, int32(200))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v18 == int32(0) {
				v147 = v18
				m.G0 = v9 + int32(16)
				return v147
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 444, 4)))
				v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, l4)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v33
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 13, 1))))
					if v40&int32(16) != 0 {
						v43 = int32(223)
					} else {
						v43 = int32(255)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v43
					v45 = int32(0)
					v46 = int32(8953159)
					v47 = int32(1)
					v50 = int32(4)
					v51 = v9 + v50
					v52, v52__h = 0x0, 0x0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v45
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v46
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16040584)
					v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8))) = v61
					base.Simd_p_v128_store(m, v18, int32(40), v52, v52__h)
					base.Simd_p_v128_store(m, v18, int32(56), v52, v52__h)
					base.Simd_p_v128_store(m, v18, int32(72), v52, v52__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 103, 1))) = uint8(v45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 102, 1))) = uint8(v47)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 89, 1))) = uint8(v45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 1))) = uint8(v45)
					base.Simd_p_v128_store(m, v18, int32(116), v52, v52__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4))) = v45
					v81 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4))) = v45
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = int64(4607182418800017408)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 100, 2))) = uint16(v45)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v46
					if base.Ui32(v50) <= base.Ui32(v12) {
						v97 = v50
					} else {
						v97 = v12
					}
					v98 = int32(3)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4))) = base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v97<<(uint(v98)%32)))%64)) ^ int32(-1)
					v106 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 4))) = v106
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16041176)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 140, 8))) = int64(1095216660481)
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 144, 4))) = v112
					v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 8))) = v114
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
					v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 152, 4))) = v106
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 148, 4))) = v12
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16041772)
					base.Simd_p_v128_store(m, v18, int32(156), v52, v52__h)
					v125 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 172, 2))) = uint16(v125)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 176, 4))) = v106
					base.Simd_p_v128_store(m, v18, int32(180), v52, v52__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 196, 2))) = uint16(v125)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v117<<(uint(v98)%32)&int32(128) | v81 | int32(16)
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 608, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 608, 4))) = v141 + int32(1)
					v147 = v18
					m.G0 = v9 + int32(16)
					return v147
				}
			}
		}
	}
}
func F__ZNK24Type_handler_blob_common31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v9 = l4 + int32(4)
	v10 = F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj(m, v9, l2, l5, l6)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		if v10 == int32(0) {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			if base.Ui32(v17) < base.Ui32(int32(256)) {
				v28 = int32(18770100)
			} else {
				if base.Ui32(v17) < base.Ui32(int32(65536)) {
					v28 = int32(18770136)
				} else {
					if base.Ui32(v17) < base.Ui32(int32(16777216)) {
						v27 = int32(18770112)
					} else {
						v27 = int32(18770124)
					}
					v28 = v27
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v28
		} else {
		}
		return v10
	}
}
func F__ZNK24Type_handler_date_common11dyncol_typeEPK19Type_all_attributes(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(7)
}
func F__ZNK24Type_handler_medium_blob10field_typeEv(m *base.Module, l0 int32) int32 {
	return int32(250)
}
func F__ZNK24Type_handler_real_result13Item_val_boolEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 float64
	_ = v5
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 128, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) float64)(m, l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return base.F64_ne(v5, float64(0))
	}
}
func F__ZNK24Type_handler_real_result13make_cmp_itemEP3THDPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(24))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16255616)
		} else {
		}
		return v7
	}
}
func F__ZNK24Type_handler_real_result25Item_func_between_val_intEP17Item_func_between(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 float64
	_ = v12
	var v15 int32
	_ = v15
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
	var v23 float64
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
	var v29 float64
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
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v61 int64
	_ = v61
	var v69 int64
	_ = v69
	v5 = int64(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 128, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) float64)(m, v9)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int64(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v18)
		if v18 != 0 {
			v61 = v5
			v69 = v61
			return v69
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4)))
			v23 = m.T0[v22].(func(*base.Module, int32) float64)(m, v20)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int64(0)
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4)))
				v29 = m.T0[v28].(func(*base.Module, int32) float64)(m, v26)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int64(0)
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
					v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 74, 1))))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 74, 1))))
					if v35 == int32(0) {
						if v33&int32(1) != 0 {
							v55 = base.F64_ge(v12, v23)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v55)
							if v55 != 0 {
								v61 = v5
							} else {
								v58 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
								v61 = v58
							}
							v69 = v61
						} else {
							v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
							v69 = base.I64_extend_i32_u(base.B2i32(v40 != base.F64_le(v12, v29)&base.F64_ge(v12, v23)))
						}
					} else {
						if v33&int32(1) != 0 {
							v48 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v48)
							v69 = int64(0)
						} else {
							v51 = base.F64_le(v12, v29)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v51)
							if v51 == int32(0) {
								v58 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
								v61 = v58
							} else {
								v61 = v5
							}
							v69 = v61
						}
					}
					return v69
				}
			}
		}
	}
}
func F__ZNK24Type_handler_real_result31Item_sum_avg_fix_length_and_decEP12Item_sum_avg(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = int32(18769848)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 8))) = int64(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v10)
	v14 = int32(31)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 392, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 2))))
	v18 = v15 + v17
	if base.Ui32(v14) <= base.Ui32(v18) {
		v21 = v14
	} else {
		v21 = v18
	}
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v21)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v25 = v15 + v24
	if base.Ui32(int32(30)) < base.Ui32(v18) {
		v31 = int32(23)
	} else {
		v31 = v21 + int32(17)
	}
	if base.Ui32(v25) < base.Ui32(v31) {
		v33 = v25
	} else {
		v33 = v31
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v33
	return int32(0)
}
func F__ZNK24Type_handler_real_result36Item_func_hybrid_field_type_get_dateEP3THDP27Item_func_hybrid_field_typePN8Temporal4WarnEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 float64
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	if l4 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 884, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32) float64)(m, l2)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
			if v12 == int32(1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = int32(-2)
				return
			} else {
				F__ZN8Temporal16make_from_doubleEP3THDPNS_4WarnEd11date_mode_t(m, l4, l1, l3, v10, l5)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return
				} else {
					return
				}
			}
		}
	} else {
		return
	}
}
func F__ZNK24Type_handler_real_result36subquery_type_allows_materializationEPK4ItemS2_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 92, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v7)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v13 == int32(1))
		}
	}
}
func F__ZNK24Type_handler_real_result38Column_definition_reuse_fix_attributesEP3THDP17Column_definitionPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 2))))
	if base.Ui32(int32(31)) <= base.Ui32(v5) {
		v8 = int32(39)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 2))) = uint16(v8)
	} else {
	}
	return
}
func F__ZNK24Type_handler_time_common10cmp_nativeERK6NativeS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v72 int64
	_ = v72
	var v75 int64
	_ = v75
	var v79 int64
	_ = v79
	var v87 int32
	_ = v87
	var v92 int64
	_ = v92
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v113 int64
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int64
	_ = v132
	var v133 int64
	_ = v133
	var v134 int64
	_ = v134
	var v149 int32
	_ = v149
	var v154 int64
	_ = v154
	var v164 int64
	_ = v164
	var v175 int64
	_ = v175
	var v193 int64
	_ = v193
	var v198 int64
	_ = v198
	var v199 int64
	_ = v199
	var v202 int64
	_ = v202
	var v204 int64
	_ = v204
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v226, v226__h uint64
	_, _ = v226, v226__h
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v236 int64
	_ = v236
	var v237 int64
	_ = v237
	var v238 int64
	_ = v238
	var v239 int64
	_ = v239
	var v240 int64
	_ = v240
	var v241 int64
	_ = v241
	var v242 int64
	_ = v242
	var v252 int64
	_ = v252
	var v260 int64
	_ = v260
	var v262 int32
	_ = v262
	var v263 int64
	_ = v263
	var v264 int64
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v295 int64
	_ = v295
	var v298 int64
	_ = v298
	var v302 int64
	_ = v302
	var v310 int32
	_ = v310
	var v315 int64
	_ = v315
	var v318 int32
	_ = v318
	var v319 int64
	_ = v319
	var v320 int64
	_ = v320
	var v321 int64
	_ = v321
	var v336 int64
	_ = v336
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v355 int64
	_ = v355
	var v356 int64
	_ = v356
	var v357 int64
	_ = v357
	var v372 int32
	_ = v372
	var v377 int64
	_ = v377
	var v387 int64
	_ = v387
	var v398 int64
	_ = v398
	var v416 int64
	_ = v416
	var v421 int64
	_ = v421
	var v422 int64
	_ = v422
	var v425 int64
	_ = v425
	var v427 int64
	_ = v427
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v449, v449__h uint64
	_, _ = v449, v449__h
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v459 int64
	_ = v459
	var v460 int64
	_ = v460
	var v461 int64
	_ = v461
	var v462 int64
	_ = v462
	var v463 int64
	_ = v463
	var v464 int64
	_ = v464
	var v465 int64
	_ = v465
	var v475 int64
	_ = v475
	var v483 int64
	_ = v483
	var v485 int32
	_ = v485
	var v486 int64
	_ = v486
	var v487 int64
	_ = v487
	var v495 int32
	_ = v495
	v4 = int64(0)
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v11 == v12 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(48)
	return v495
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v16 = int32(0)
	if v11 == v16 {
		v40 = v16
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	v44 = v9 + int32(12)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v47 = v11 - int32(4)
	if base.Ui32(v47) < base.Ui32(int32(3)) {
		goto L14
	} else {
		goto L15
	}
L5:
	;
	v495 = v40
	goto L1
L6:
	;
	goto L5
L7:
	;
	v21 = v14
	v22 = v15
	v23 = v11
	goto L8
L8:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v27 == v28 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v40 = v27 - v28
	goto L6
L10:
	;
	v30 = int32(1)
	v35 = v23 - v30
	if v35 != 0 {
		v21 = v21 + v30
		v22 = v22 + v30
		v23 = v35
		goto L8
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	v40 = v16
	goto L6
L14:
	;
	v55 = v47<<(uint(int32(1))%32) + int32(2)
	goto L16
L15:
	;
	v55 = int32(0)
	goto L16
L16:
	;
	if base.Ui32(v55) <= base.Ui32(int32(6)) {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4))) = int32(2)
	v198 = int64(63)
	v199 = int64(base.Ui64(v193) >> (uint(v198) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 1))) = uint8(v199)
	v202 = v193 >> (uint(v198) % 64)
	v204 = v193 ^ v202 - v202
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4))) = base.I32_wrap_i64(v204) & int32(16777215)
	v211 = base.I32_wrap_i64(int64(base.Ui64(v204) >> (uint(int64(24)) % 64)))
	v212 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4))) = v211 & v212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4))) = int32(base.Ui32(v211)>>(uint(int32(6))%32)) & v212
	v226, v226__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(3), int32(base.Ui32(v211)>>(uint(int32(12))%32))&int32(1023))
	base.Simd_p_v128_store(m, v44, int32(0), v226, v226__h)
	goto L39
L18:
	;
	v154 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))))
	v164 = int64(8)
	v175 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(4))), 0, 2))))
	v193 = v154<<(uint(int64(40))%64)&int64(280375465082880) | v154<<(uint(int64(24))%64)&int64(1095216660480) | (v154<<(uint(v164)%64)&int64(4278190080) | int64(base.Ui64(v154)>>(uint(v164)%64))&int64(16711680) | (v175<<(uint(v164)%64)&int64(65280) | int64(base.Ui64(v175<<(uint(int64(48))%64))>>(uint(int64(56))%64)))) - int64(140737488355328)
	goto L17
L19:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 1))))
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 3, 1))))
	v123 = v119 | v120<<(uint(int32(8))%32)
	v124 = int32(0)
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	v131 = base.B2i32(v123 != v124) & base.B2i32(v124 <= v126<<(uint(int32(24))%32))
	if v131 != 0 {
		goto L33
	} else {
		goto L34
	}
L20:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	v92 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 3, 1))))
	v95 = base.B2i32(int32(0) <= v87<<(uint(int32(24))%32)) & base.B2i32(v92 != int64(0))
	if v95 != 0 {
		goto L27
	} else {
		goto L28
	}
L21:
	;
	v62 = int32(1) << (uint(v55) % 32)
	if v62&int32(6) != 0 {
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v72 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1, 1))))
	v75 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 2, 1))))
	v79 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	v193 = v72<<(uint(int64(32))%64) | v75<<(uint(int64(24))%64) | v79<<(uint(int64(40))%64) - int64(140737488355328)
	goto L17
L24:
	;
	if v62&int32(24) != 0 {
		goto L19
	} else {
		goto L25
	}
L25:
	;
	if int32(1)<<(uint(v55)%32)&int32(96) != 0 {
		goto L18
	} else {
		goto L26
	}
L26:
	;
	goto L23
L27:
	;
	v96 = int64(-8388607)
	goto L29
L28:
	;
	v96 = int64(-8388608)
	goto L29
L29:
	;
	v97 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 2, 1))))
	v98 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1, 1))))
	if v95 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v113 = v92 | int64(1152921504606846720)
	goto L32
L31:
	;
	v113 = v92
	goto L32
L32:
	;
	v193 = (v96+(v97|v98<<(uint(int64(8))%64)|base.I64_extend_i32_u(v87)&int64(255)<<(uint(int64(16))%64)))<<(uint(int64(24))%64) + v113*int64(10000)
	goto L17
L33:
	;
	v132 = int64(-8388607)
	goto L35
L34:
	;
	v132 = int64(-8388608)
	goto L35
L35:
	;
	v133 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 2, 1))))
	v134 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1, 1))))
	if v131 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v149 = v123 | int32(1073676288)
	goto L38
L37:
	;
	v149 = v123
	goto L38
L38:
	;
	v193 = (v132+(v133|v134<<(uint(int64(8))%64)|base.I64_extend_i32_u(v126)&int64(255)<<(uint(int64(16))%64)))<<(uint(int64(24))%64) + base.I64_extend_i32_s(v149*int32(100))
	goto L17
L39:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v229 == int32(2) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v233 = v9 + int32(12)
	v236 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 24, 4))))
	v237 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 20, 4))))
	v238 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 16, 4))))
	v239 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 12, 4))))
	v240 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 8, 4))))
	v241 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4))))
	v242 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))))
	v252 = int64(60)
	v260 = v236 + (v237+(v238+(v239+(v240+(v241+v242*int64(13))<<(uint(int64(5))%64))*int64(24))*v252)*v252)*int64(1000000)
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 28, 1))))
	if v262 != 0 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v264 = v4
	goto L42
L42:
	;
	v266 = v9 + int32(12)
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v270 = v268 - int32(4)
	if base.Ui32(v270) < base.Ui32(int32(3)) {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	v264 = v263
	goto L42
L44:
	;
	v263 = int64(0) - v260
	goto L46
L45:
	;
	v263 = v260
	goto L46
L46:
	;
	goto L43
L47:
	;
	v278 = v270<<(uint(int32(1))%32) + int32(2)
	goto L49
L48:
	;
	v278 = int32(0)
	goto L49
L49:
	;
	if base.Ui32(v278) <= base.Ui32(int32(6)) {
		goto L54
	} else {
		goto L55
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 32, 4))) = int32(2)
	v421 = int64(63)
	v422 = int64(base.Ui64(v416) >> (uint(v421) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 28, 1))) = uint8(v422)
	v425 = v416 >> (uint(v421) % 64)
	v427 = v416 ^ v425 - v425
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 24, 4))) = base.I32_wrap_i64(v427) & int32(16777215)
	v434 = base.I32_wrap_i64(int64(base.Ui64(v427) >> (uint(int64(24)) % 64)))
	v435 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 20, 4))) = v434 & v435
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = int32(base.Ui32(v434)>>(uint(int32(6))%32)) & v435
	v449, v449__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(3), int32(base.Ui32(v434)>>(uint(int32(12))%32))&int32(1023))
	base.Simd_p_v128_store(m, v266, int32(0), v449, v449__h)
	goto L72
L51:
	;
	v377 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4))))
	v387 = int64(8)
	v398 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267+int32(4))), 0, 2))))
	v416 = v377<<(uint(int64(40))%64)&int64(280375465082880) | v377<<(uint(int64(24))%64)&int64(1095216660480) | (v377<<(uint(v387)%64)&int64(4278190080) | int64(base.Ui64(v377)>>(uint(v387)%64))&int64(16711680) | (v398<<(uint(v387)%64)&int64(65280) | int64(base.Ui64(v398<<(uint(int64(48))%64))>>(uint(int64(56))%64)))) - int64(140737488355328)
	goto L50
L52:
	;
	v342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 1))))
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 3, 1))))
	v346 = v342 | v343<<(uint(int32(8))%32)
	v347 = int32(0)
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 1))))
	v354 = base.B2i32(v346 != v347) & base.B2i32(v347 <= v349<<(uint(int32(24))%32))
	if v354 != 0 {
		goto L66
	} else {
		goto L67
	}
L53:
	;
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 1))))
	v315 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 3, 1))))
	v318 = base.B2i32(int32(0) <= v310<<(uint(int32(24))%32)) & base.B2i32(v315 != int64(0))
	if v318 != 0 {
		goto L60
	} else {
		goto L61
	}
L54:
	;
	v285 = int32(1) << (uint(v278) % 32)
	if v285&int32(6) != 0 {
		goto L53
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v295 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 1, 1))))
	v298 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 2, 1))))
	v302 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 1))))
	v416 = v295<<(uint(int64(32))%64) | v298<<(uint(int64(24))%64) | v302<<(uint(int64(40))%64) - int64(140737488355328)
	goto L50
L57:
	;
	if v285&int32(24) != 0 {
		goto L52
	} else {
		goto L58
	}
L58:
	;
	if int32(1)<<(uint(v278)%32)&int32(96) != 0 {
		goto L51
	} else {
		goto L59
	}
L59:
	;
	goto L56
L60:
	;
	v319 = int64(-8388607)
	goto L62
L61:
	;
	v319 = int64(-8388608)
	goto L62
L62:
	;
	v320 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 2, 1))))
	v321 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 1, 1))))
	if v318 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v336 = v315 | int64(1152921504606846720)
	goto L65
L64:
	;
	v336 = v315
	goto L65
L65:
	;
	v416 = (v319+(v320|v321<<(uint(int64(8))%64)|base.I64_extend_i32_u(v310)&int64(255)<<(uint(int64(16))%64)))<<(uint(int64(24))%64) + v336*int64(10000)
	goto L50
L66:
	;
	v355 = int64(-8388607)
	goto L68
L67:
	;
	v355 = int64(-8388608)
	goto L68
L68:
	;
	v356 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 2, 1))))
	v357 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 1, 1))))
	if v354 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v372 = v346 | int32(1073676288)
	goto L71
L70:
	;
	v372 = v346
	goto L71
L71:
	;
	v416 = (v355+(v356|v357<<(uint(int64(8))%64)|base.I64_extend_i32_u(v349)&int64(255)<<(uint(int64(16))%64)))<<(uint(int64(24))%64) + base.I64_extend_i32_s(v372*int32(100))
	goto L50
L72:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v452 == int32(2) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v456 = v9 + int32(12)
	v459 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 24, 4))))
	v460 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 20, 4))))
	v461 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 16, 4))))
	v462 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 12, 4))))
	v463 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 8, 4))))
	v464 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 4, 4))))
	v465 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4))))
	v475 = int64(60)
	v483 = v459 + (v460+(v461+(v462+(v463+(v464+v465*int64(13))<<(uint(int64(5))%64))*int64(24))*v475)*v475)*int64(1000000)
	v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 28, 1))))
	if v485 != 0 {
		goto L77
	} else {
		goto L78
	}
L74:
	;
	v487 = v4
	goto L75
L75:
	;
	v495 = base.B2i32(v487 < v264) - base.B2i32(v264 < v487)
	goto L1
L76:
	;
	v487 = v486
	goto L75
L77:
	;
	v486 = int64(0) - v483
	goto L79
L78:
	;
	v486 = v483
	goto L79
L79:
	;
	goto L76
}
func F__ZNK24Type_handler_time_common18Item_save_in_valueEP3THDP4ItemP8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int64
	_ = v11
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(6)
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
	if v11&int64(17179869184) == int64(0) {
		v16 = int32(33554468)
	} else {
		v16 = int32(33554500)
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 332, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l1, l3+int32(8), v16)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return
	} else {
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
		if v21 == int32(1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
		} else {
		}
		return
	}
}
func F__ZNK24Type_handler_time_common20create_typecast_itemEP3THDP4ItemRK20Type_cast_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int64
	_ = v40
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	v6 = m.G0
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	if base.Ui64(int64(7)) <= base.Ui64(v7) {
		F__ZL21wrong_precision_errorjP4Itemj(m, int32(1426), l2, int32(6))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v20 = F_alloc_root(m, v18, int32(128))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v20 == int32(0) {
				return int32(0)
			} else {
				v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
				v33 = F__ZN4ItemC2EP3THD(m, v20, l1)
				mBase = m.M
				v34 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 96, 4))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4))) = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 112, 1))) = uint8(v34)
				v40 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 104, 8))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 120, 8))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 84, 4))) = v33 + int32(88)
				v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 2))))
				v52 = v50 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 2))) = uint16(v52)
				v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 2))) = uint16(v32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(16674652)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 70, 2))) = uint16(v54)
				return v33
			}
		}
	}
}
func F__ZNK24Type_handler_time_common29Item_func_min_max_val_decimalEP17Item_func_min_maxP10my_decimal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v69 int64
	_ = v69
	var v78 int64
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1880, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = int32(0)
	if v15&int64(17179869184) == int64(0) {
		v26 = int32(33554468)
	} else {
		v26 = int32(33554500)
	}
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 332, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v14, v7+int32(-48), v26)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		return int32(0)
	} else {
		if v29 != 0 {
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
			v110 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v110
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v110)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
			v118 = v110
			m.G0 = v9 - int32(-64)
			return v118
		} else {
			v35 = base.I64_extend_i32_u(v26) | int64(4294967296)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v35
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 8))) = v35
			F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m, v7+int32(-48), v14, v7+int32(-12), v7+int32(-56))
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
				if v46 != int32(2) {
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
					v110 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v110
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v110)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
					v118 = v110
				} else {
					v50 = v7 + int32(-48)
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
					v56 = int32(100)
					v62 = base.I64_extend_i32_u(v53 + (v54+v55*v56)*v56)
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4)))
					if int32(0) < v63 {
						v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4))))
						v67 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4))))
						v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4))))
						v69 = int64(100)
						v78 = v66 + (v67+(v68+v62*v69)*v69)*v69
					} else {
						v78 = v62
					}
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 4)))
					v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = l2 + int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(9)
					v86 = F_longlong2decimal(m, v78, l2)
					mBase = m.M
					if v79 != 0 {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v92 = base.I32_div_s(v88-int32(1), int32(9))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v92<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v79 * int32(1000)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(6)
					} else {
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(base.B2i32(v80&int32(255) != int32(0)))
					v118 = l2
				}
				m.G0 = v9 - int32(-64)
				return v118
			}
		}
	}
}
