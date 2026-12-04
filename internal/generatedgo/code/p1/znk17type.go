package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK17Type_handler_bool16print_item_valueEP3THDP4ItemP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 172, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
		if v12 != 0 {
			v18 = int32(0)
			return v18
		} else {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			v16 = F__ZN6String7set_intExbPK15charset_info_st(m, l3, base.I64_extend_i32_u(v7), v14, v15)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				v18 = l3
				return v18
			}
		}
	}
}
func F__ZNK17Type_handler_long32Column_definition_fix_attributesEP17Column_definition(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v10 = F__ZN17Column_definition18fix_attributes_intEj(m, l1, v3<<(uint(int32(26))%32)>>(uint(int32(31))%32)+int32(11))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F__ZNK17Type_handler_null16make_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v49 int64
	_ = v49
	var v88 int32
	_ = v88
	var v90 int64
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = F_alloc_root(m, l1, int32(152))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v9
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
		if v12 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(2)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v24
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 13, 1))))
			if v30&int32(16) != 0 {
				v33 = int32(223)
			} else {
				v33 = int32(255)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v33
			v36 = int32(1)
			v37 = int32(0)
			v39 = v9 + int32(4)
			v40, v40__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v37
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(18551204)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16040584)
			v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = v49
			base.Simd_p_v128_store(m, v12, int32(40), v40, v40__h)
			base.Simd_p_v128_store(m, v12, int32(56), v40, v40__h)
			base.Simd_p_v128_store(m, v12, int32(72), v40, v40__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 103, 1))) = uint8(v37)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 102, 1))) = uint8(v36)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4))) = v26
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 89, 1))) = uint8(v37)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 1))) = uint8(v37)
			base.Simd_p_v128_store(m, v12, int32(116), v40, v40__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 132, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 4))) = v37
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 100, 2))) = uint16(v37)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(8953159)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 8))) = int64(1095216660481)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16041176)
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v88
			v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 8))) = v90
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
			v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 1))))
			if v93&int32(16) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = int32(128)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16946264)
		} else {
		}
		m.G0 = v9 + int32(16)
		return v12
	}
}
func F__ZNK17Type_handler_null25make_table_field_from_defEP11TABLE_SHAREP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK8Bit_addrPK28Column_definition_attributesj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v43 int32
	_ = v43
	var v51 int64
	_ = v51
	var v90 int32
	_ = v90
	var v92 int64
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = F_alloc_root(m, l2, int32(152))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		m.ExcPending = 0
		m.G0 = v11
		F__ZSt9terminatev(m)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v14 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(2)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v26
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 26, 1))))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 13, 1))))
			if v33&int32(16) != 0 {
				v36 = int32(223)
			} else {
				v36 = int32(255)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v36
			v39 = int32(1)
			v41 = v11 + int32(4)
			v42, v42__h = 0x0, 0x0
			v43 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v43
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(18551204)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(16040584)
			v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = v51
			base.Simd_p_v128_store(m, v14, int32(40), v42, v42__h)
			base.Simd_p_v128_store(m, v14, int32(56), v42, v42__h)
			base.Simd_p_v128_store(m, v14, int32(72), v42, v42__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 103, 1))) = uint8(v43)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 102, 1))) = uint8(v39)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4))) = v29
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 89, 1))) = uint8(v43)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 1))) = uint8(v28)
			base.Simd_p_v128_store(m, v14, int32(116), v42, v42__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 132, 4))) = v43
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 112, 4))) = v43
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 100, 2))) = uint16(v43)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v43
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(8953159)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 140, 8))) = int64(1095216660481)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 136, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(16041176)
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 144, 4))) = v90
			v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 136, 8))) = v92
			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
			v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 1))))
			if v95&int32(16) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4))) = int32(128)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(16946264)
		} else {
		}
		m.G0 = v11 + int32(16)
		return v14
	}
}
func F__ZNK17Type_handler_null27make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v52 int64
	_ = v52
	var v91 int32
	_ = v91
	var v93 int64
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = F_alloc_root(m, l1, int32(152))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 444, 4)))
			v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, l4)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v23
				v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 13, 1))))
				if v30&int32(16) != 0 {
					v33 = int32(223)
				} else {
					v33 = int32(255)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v33
				v35 = int32(0)
				v38 = int32(1)
				v42 = v8 + int32(4)
				v43, v43__h = 0x0, 0x0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v35
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(18551204)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16040584)
				v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = v52
				base.Simd_p_v128_store(m, v11, int32(40), v43, v43__h)
				base.Simd_p_v128_store(m, v11, int32(56), v43, v43__h)
				base.Simd_p_v128_store(m, v11, int32(72), v43, v43__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 103, 1))) = uint8(v35)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 102, 1))) = uint8(v38)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4))) = v35
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 89, 1))) = uint8(v35)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 1))) = uint8(v35)
				base.Simd_p_v128_store(m, v11, int32(116), v43, v43__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4))) = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4))) = v35
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 2))) = uint16(v35)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = int32(8953159)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 140, 8))) = int64(1095216660481)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 4))) = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16041176)
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 144, 4))) = v91
				v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 8))) = v93
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
				v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 1))))
				if v96&int32(16) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = int32(128)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16946264)
				m.G0 = v8 + int32(16)
				return v11
			}
		} else {
			m.G0 = v8 + int32(16)
			return v11
		}
	}
}
func F__ZNK17Type_handler_time16calc_pack_lengthEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	if base.Ui32(int32(11)) <= base.Ui32(l1) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1<<(uint(int32(2))%32)+int32(18770212))), 0, 4)))
		v11 = v10
	} else {
		v11 = int32(3)
	}
	return v11
}
func F__ZNK17Type_handler_tiny25Item_param_set_param_funcEP10Item_paramPPhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	if l3 == int32(0) {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
		if v12&int32(1) != 0 {
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v16 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
			if v19 != 0 {
				v20 = v16 & int64(255)
			} else {
				v20 = v16
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = int32(2)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 8))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
			v29 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(4)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v29)
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
			v36 = v34 & int32(65534)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v36)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v38 + int32(1)
		}
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v16 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
		if v19 != 0 {
			v20 = v16 & int64(255)
		} else {
			v20 = v16
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = int32(2)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 8))) = v20
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
		v29 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v29)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(4)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v29)
		v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
		v36 = v34 & int32(65534)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v36)
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v38 + int32(1)
	}
	return
}
func F__ZNK17Type_handler_year32Column_definition_prepare_stage2EP17Column_definitionP7handlery(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v10 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(base.Ui32(v5)>>(uint(int32(5))%32))&int32(1) | int32(base.Ui32(v5)>>(uint(v10)%32))&v10 ^ int32(3) | int32(104)
	return int32(0)
}
func F__ZNK17Type_handler_year36Item_func_hybrid_field_type_get_dateEP3THDP27Item_func_hybrid_field_typePN8Temporal4WarnEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 880, 4)))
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
						if v23 != int32(18769908) {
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
				if v23 != int32(18769908) {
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
										v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v202+v212*int64(4294967286)))), 9692512, 1))))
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
											v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v241*int32(246)+v233)&int32(255))), 9692512, 1))))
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
										v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v241*int32(246)+v233)&int32(255))), 9692512, 1))))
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
											v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v202+v212*int64(4294967286)))), 9692512, 1))))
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
												v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v241*int32(246)+v233)&int32(255))), 9692512, 1))))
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
											v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v241*int32(246)+v233)&int32(255))), 9692512, 1))))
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
										v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v202+v212*int64(4294967286)))), 9692512, 1))))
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
											v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v241*int32(246)+v233)&int32(255))), 9692512, 1))))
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
										v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v241*int32(246)+v233)&int32(255))), 9692512, 1))))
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
