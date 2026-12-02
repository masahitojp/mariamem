package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK21Type_handler_datetime16make_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
	if v8 != 0 {
		v13 = int32(1) << (uint(v10) % 32)
	} else {
		v13 = int32(0)
	}
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 2))))
	v18 = F__ZL18new_Field_datetimeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt(m, l1, v7, v8, v13&int32(255), int32(0), l2, v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		return v18
	}
}
func F__ZNK21Type_handler_geometry25make_table_field_from_defEP11TABLE_SHAREP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK8Bit_addrPK28Column_definition_attributesj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v74 int32
	_ = v74
	var v82 int64
	_ = v82
	var v102 int32
	_ = v102
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v135 int64
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v162 int32
	_ = v162
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = m.G1
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(372))), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3688, 4))) = v21 + int32(1)
	v26 = F_alloc_root(m, l2, int32(216))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		m.ExcPending = 0
		m.G0 = v15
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
		if v26 != 0 {
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 26, 1))))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
			v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4)))
			v47 = int32(base.Ui32(v41)>>(uint(int32(3))%32))&int32(15) - int32(1)
			if base.Ui32(v47) <= base.Ui32(int32(8)) {
				v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16060900, 1))))
				v51 = v50
			} else {
				v51 = int32(0)
			}
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(2)
			v55 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v55
			v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18519724, 13, 1))))
			if v60&int32(16) != 0 {
				v63 = int32(223)
			} else {
				v63 = int32(255)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v63
			if v38 != 0 {
				v68 = int32(1) << (uint(v39) % 32)
			} else {
				v68 = int32(0)
			}
			v70 = v68 & int32(255)
			v71 = int32(4)
			v72 = v15 + v71
			v73, v73__h = 0x0, 0x0
			v74 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = v74
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16038456)
			v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 8))) = v82
			base.Simd_p_v128_store(m, v26, int32(40), v73, v73__h)
			base.Simd_p_v128_store(m, v26, int32(56), v73, v73__h)
			base.Simd_p_v128_store(m, v26, int32(72), v73, v73__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 103, 1))) = uint8(v74)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 102, 1))) = uint8(v70)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 89, 1))) = uint8(v74)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 1))) = uint8(v36)
			base.Simd_p_v128_store(m, v26, int32(116), v73, v73__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4))) = v74
			v102 = base.B2i32(v38 == v74)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4))) = v102
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 112, 4))) = v74
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 100, 2))) = uint16(v74)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4))) = v74
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4))) = int32(8951523)
			if base.Ui32(v71) <= base.Ui32(v51) {
				v118 = v71
			} else {
				v118 = v51
			}
			v119 = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4))) = base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v118<<(uint(v119)%32)))%64)) ^ int32(-1)
			v127 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 136, 4))) = v127
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16039048)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 140, 8))) = int64(1095216660481)
			v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 144, 4))) = v133
			v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 136, 8))) = v135
			v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
			v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 152, 4))) = v127
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 148, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16039644)
			base.Simd_p_v128_store(m, v26, int32(156), v73, v73__h)
			v146 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 172, 2))) = uint16(v146)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 176, 4))) = v127
			base.Simd_p_v128_store(m, v26, int32(180), v73, v73__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 196, 2))) = uint16(v146)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4))) = v138<<(uint(v119)%32)&int32(128) | v102 | int32(16)
			v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 608, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 608, 4))) = v162 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 204, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(17000236)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 200, 4))) = v52
		} else {
		}
		m.G0 = v15 + int32(16)
		return v26
	}
}
func F__ZNK21Type_handler_geometry26Key_part_spec_init_spatialEP13Key_part_specRK17Column_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v4 != 0 {
		v6 = int32(0)
		F_my_error(m, int32(1089), v6, v6)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v4 != int32(0))
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(32)
		return base.B2i32(v4 != int32(0))
	}
}
func F__ZNK21Type_handler_geometry31Item_sum_avg_fix_length_and_decEP12Item_sum_avg(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 17000184, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8))) = v8
	v12 = F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string(m, l0, v5+int32(8))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		m.G0 = v5 + int32(16)
		return v12
	}
}
func F__ZNK21Type_handler_geometry37Item_char_typecast_fix_length_and_decEP18Item_char_typecast(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
	if v3 != int32(18519724) {
		v6 = F__ZNK12Type_handler30Item_func_or_sum_illegal_paramEPK16Item_func_or_sum(m, l0, l1)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			return v6
		}
	} else {
		F__ZN18Item_char_typecast22fix_length_and_dec_strEv(m, l1)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	}
}
func F__ZNK21Type_handler_long_ge034Item_sum_hybrid_fix_length_and_decEP15Item_sum_hybrid(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = int32(18767576)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 8))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = base.I32_wrap_i64(v8) + int32(1)
	return int32(0)
}
