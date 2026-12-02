package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK23Type_handler_hex_hybrid34make_num_distinct_aggregator_fieldEP11st_mem_rootPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v39 int64
	_ = v39
	var v60 int32
	_ = v60
	v4 = m.G0
	v6 = F_alloc_root(m, l1, int32(144))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16 = int32(0)
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
			v22 = v20 & int32(1)
			if v22 != 0 {
				v23 = int32(8951523)
			} else {
				v23 = v16
			}
			v24 = int32(0)
			v29 = int32(1)
			v30, v30__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v24
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16038456)
			v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(52))), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 8))) = v39
			base.Simd_p_v128_store(m, v6, int32(40), v30, v30__h)
			base.Simd_p_v128_store(m, v6, int32(56), v30, v30__h)
			base.Simd_p_v128_store(m, v6, int32(72), v30, v30__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 103, 1))) = uint8(v24)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 102, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 92, 4))) = v17
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 89, 1))) = uint8(v24)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 1))) = uint8(v24)
			base.Simd_p_v128_store(m, v6, int32(116), v30, v30__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 132, 4))) = v24
			v60 = base.B2i32(v23 == v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = v60
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 4))) = v24
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 100, 2))) = uint16(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(8951523)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 139, 1))) = uint8(v29)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 138, 1))) = uint8(v24)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 136, 2))) = uint16(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16037864)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = v60 | int32(32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16044044)
		} else {
		}
		return v6
	}
}
func F__ZNK23Type_handler_hex_hybrid35Item_func_hybrid_field_type_val_intEP27Item_func_hybrid_field_type(m *base.Module, l0 int32, l1 int32) int64 {
	var v3 int64
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZN27Item_func_hybrid_field_type30val_int_from_hex_hybrid_str_opEv(m, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int64(0)
	} else {
		return v3
	}
}
func F__ZNK23Type_handler_hex_hybrid36Item_func_hybrid_field_type_val_realEP27Item_func_hybrid_field_type(m *base.Module, l0 int32, l1 int32) float64 {
	var v3 int64
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZN27Item_func_hybrid_field_type30val_int_from_hex_hybrid_str_opEv(m, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return float64(0)
	} else {
		return base.F64_convert_i64_u(v3)
	}
}
func F__ZNK23Type_handler_int_result13Item_const_eqEPK10Item_constS2_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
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
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l2)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8)))
			v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
			if v16 != v17 {
				return int32(0)
			} else {
				if int64(0) <= v16 {
					return int32(1)
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
					v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 10, 1))))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
						v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, l2)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return int32(0)
						} else {
							v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 1))))
							return base.B2i32(v29 == v34)
						}
					}
				}
			}
		}
	}
}
func F__ZNK23Type_handler_int_result18Item_save_in_fieldEP4ItemP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN4Item17save_int_in_fieldEP5Fieldb(m, l1, l2, l3)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK23Type_handler_int_result18Item_save_in_valueEP3THDP4ItemP8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
	if v7 != 0 {
		v8 = int32(2)
	} else {
		v8 = int32(1)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int64)(m, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8))) = v12
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
		if v15 == int32(1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
		} else {
		}
		return
	}
}
func F__ZNK23Type_handler_int_result25Item_func_min_max_val_strEP17Item_func_min_maxP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN4Item19val_string_from_intEP6String(m, l1, l2)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZNK23Type_handler_int_result25Item_param_set_from_valueEP3THDP10Item_paramPK19Type_all_attributesPK8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int64
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 10, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))) = uint8(v6)
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 128, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(18519836)
	v17 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))) = uint16(v17)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v17)
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	v24 = v22 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))) = uint16(v24)
	return int32(0)
}
func F__ZNK23Type_handler_int_result34Item_sum_hybrid_fix_length_and_decEP15Item_sum_hybrid(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7&int32(32) != 0 {
			v13 = int32(18767636)
		} else {
			v13 = int32(18767576)
		}
		v14 = F__ZN15Item_sum_hybrid26fix_length_and_dec_numericEPK12Type_handler(m, l1, v13)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return v14
		}
	}
}
func F__ZNK23Type_handler_int_result34make_num_distinct_aggregator_fieldEP11st_mem_rootPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v39 int64
	_ = v39
	var v60 int32
	_ = v60
	var v83 int32
	_ = v83
	v4 = m.G0
	v6 = F_alloc_root(m, l1, int32(144))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16 = int32(0)
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
			v22 = v20 & int32(1)
			if v22 != 0 {
				v23 = int32(8951523)
			} else {
				v23 = v16
			}
			v24 = int32(0)
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
			v30, v30__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v24
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16038456)
			v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(52))), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 8))) = v39
			base.Simd_p_v128_store(m, v6, int32(40), v30, v30__h)
			base.Simd_p_v128_store(m, v6, int32(56), v30, v30__h)
			base.Simd_p_v128_store(m, v6, int32(72), v30, v30__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 103, 1))) = uint8(v24)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 102, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 92, 4))) = v17
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 89, 1))) = uint8(v24)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 1))) = uint8(v24)
			base.Simd_p_v128_store(m, v6, int32(116), v30, v30__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 132, 4))) = v24
			v60 = base.B2i32(v23 == v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = v60
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 4))) = v24
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 100, 2))) = uint16(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(8951523)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 139, 1))) = uint8(v29)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 138, 1))) = uint8(v24)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 136, 2))) = uint16(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16037864)
			if v24|v29 != 0 {
				if v29 != 0 {
					v83 = v60 | int32(32)
				} else {
					v83 = v60
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = v83
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16044044)
		} else {
		}
		return v6
	}
}
func F__ZNK23Type_handler_newdecimal16make_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v89 int64
	_ = v89
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	v10 = m.G0
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 2))))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 4)))
		v21 = base.I32_div_u_s(v18, v20)
		v23 = v11 & int32(255)
		if v23 != 0 {
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 10, 1))))
			v33 = int32(38)
			if base.Ui32(v33) <= base.Ui32(v23) {
				v36 = v33
			} else {
				v36 = v23
			}
			v37 = (v14-v11)&int32(255) + v36
			if base.Ui32(int32(65)) <= base.Ui32(v37) {
				v40 = int32(65)
			} else {
				v40 = v37
			}
			v43 = (v24^int32(-1))&int32(1) + v40 + int32(1)
			v44 = v43 - v21
			v46 = base.B2i32(int32(0) < v44)
			if int32(0) < v44 {
				v47 = v21
			} else {
				v47 = v43
			}
			v48 = v36 - v44
			v49 = int32(0)
			if v49 < v48 {
				v52 = v48
			} else {
				v52 = v49
			}
			if int32(0) < v44 {
				v53 = v52
			} else {
				v53 = v36
			}
			v55 = v53
			v56 = v47
		} else {
			v55 = v11
			v56 = v21
		}
		v59 = F_alloc_root(m, l1, int32(152))
		mBase = m.M
		v60 = m.ExcPending
		if v60 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v66 = m.ExcPending
			if v66 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v59 != 0 {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
				v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
				if v68 != 0 {
					v73 = int32(1) << (uint(v70) % 32)
				} else {
					v73 = int32(0)
				}
				v74 = int32(255)
				v75 = v73 & v74
				v76 = int32(0)
				v78 = v55 & v74
				v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 10, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4))) = v76
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4))) = v68
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v67
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(16038456)
				v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 24, 8))) = v89
				v91, v91__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v59, int32(40), v91, v91__h)
				base.Simd_p_v128_store(m, v59, int32(56), v91, v91__h)
				base.Simd_p_v128_store(m, v59, int32(72), v91, v91__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 103, 1))) = uint8(v76)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 102, 1))) = uint8(v75)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 92, 4))) = v56
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 89, 1))) = uint8(v76)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 88, 1))) = uint8(v76)
				base.Simd_p_v128_store(m, v59, int32(116), v91, v91__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 132, 4))) = v76
				v113 = base.B2i32(v68 == v76)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 96, 4))) = v113
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 139, 1))) = uint8(v80)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 138, 1))) = uint8(v76)
				v117 = int32(38)
				if base.Ui32(v117) <= base.Ui32(v78) {
					v120 = v117
				} else {
					v120 = v78
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 136, 2))) = uint16(v120)
				v122 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 112, 4))) = v122
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 100, 2))) = uint16(v122)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 36, 4))) = v122
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 32, 4))) = int32(8951523)
				if v76|v80 != 0 {
					if v80 != 0 {
						v138 = v113 | int32(32)
					} else {
						v138 = v113
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 96, 4))) = v138
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(16947256)
				v144 = int32(1)
				v152 = v56&int32(65535) - base.B2i32(v78 != int32(0)) - (v80 ^ v144)
				if v152 <= v144 {
					v155 = v144
				} else {
					v155 = v152
				}
				v157 = v155 & int32(65535)
				if base.Ui32(int32(65)) <= base.Ui32(v157) {
					v160 = int32(65)
				} else {
					v160 = v157
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 140, 2))) = uint16(v160)
				v162 = F_decimal_bin_size(m, v160, v120)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 144, 4))) = v162
			} else {
			}
			return v59
		}
	}
}
func F__ZNK23Type_handler_newdecimal28max_display_length_for_fieldERK11Conv_source(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
	return v3
}
func F__ZNK23Type_handler_olddecimal16show_binlog_typeERK11Conv_sourceRK5FieldP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v17
	v20 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v14, v13, v12, int32(8825296), v10)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v20
		m.G0 = v10 + int32(16)
		return
	}
}
func F__ZNK23Type_handler_timestamp232Column_definition_prepare_stage2EP17Column_definitionP7handlery(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	v6 = F__ZNK17Column_definition17pack_flag_numericEv(m, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v6 | int32(136)
	return int32(0)
}
func F__ZNK23Type_handler_var_string26type_handler_for_tmp_tableEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v23 int32
	_ = v23
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v3 == int32(0) {
		return int32(18767864)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 4)))
		v10 = base.I32_div_u_s(v3, v9)
		if base.Ui32(v10) < base.Ui32(int32(513)) {
			return int32(18767888)
		} else {
			if base.Ui32(v3) < base.Ui32(int32(65536)) {
				return int32(18767960)
			} else {
				if base.Ui32(v3) < base.Ui32(int32(16777216)) {
					v23 = int32(18767936)
				} else {
					v23 = int32(18767948)
				}
				return v23
			}
		}
	}
}
