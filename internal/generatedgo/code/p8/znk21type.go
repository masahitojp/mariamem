package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK21Type_handler_geometry12is_supertypeERK19Type_std_attributesRK21Type_extra_attributesPK12Type_handlerS2_S5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	if l0 == l3 {
		return int32(1)
	} else {
		v10 = int32(0)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 764, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if l3 == int32(0) {
				v26 = v10
				return v26
			} else {
				if v13 != 0 {
					v26 = v10
					return v26
				} else {
					v22 = F___dynamic_cast(m, l3, int32(16950100), int32(17000192), int32(0))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						v26 = base.B2i32(v22 != int32(0))
						return v26
					}
				}
			}
		}
	}
}
func F__ZNK21Type_handler_geometry32Column_definition_prepare_stage1EP3THDP11st_mem_rootP17Column_definition24column_definition_type_tPK25Column_derived_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int64
	_ = v10
	var v12 int64
	_ = v12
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
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v32 int64
	_ = v32
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = int32(18519724)
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v12 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519812, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v10 * v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 != int32(15) {
			v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
			v32 = v31
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
			if v24 == int32(0) {
				v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
				v32 = v31
			} else {
				v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
				v29 = v27 + int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v29
				v32 = v29
			}
		}
		if base.Ui64(int64(4294967296)) <= base.Ui64(v32) {
			v35 = int64(4294967295)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v35
			v38 = v35
		} else {
			v38 = v32
		}
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 440, 4)))
		v43 = m.T0[v42].(func(*base.Module, int32, int32) int32)(m, v39, base.I32_wrap_i64(v38))
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 4))) = v43
			v46 = F__ZN17Column_definition18prepare_blob_fieldEP3THD(m, l3, l1)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				return v46
			}
		}
	}
}
func F__ZNK21Type_handler_geometry35Column_definition_gis_options_imageEPhRK17Column_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int64
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	if l1 != 0 {
		v5 = int32(2)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v5)
		v7 = int32(1)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v7)
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
		v10 = int32(3)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v10)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v9)
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 1))))
		v14 = int32(81)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v14)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))) = uint8(v13)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
		v18 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))) = uint8(v18)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 4))) = v17
	} else {
	}
	return int32(12)
}
func F__ZNK21Type_handler_long_ge025make_table_field_from_defEP11TABLE_SHAREP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK8Bit_addrPK28Column_definition_attributesj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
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
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v53 int64
	_ = v53
	var v74 int32
	_ = v74
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	v9 = m.G0
	v11 = F_alloc_root(m, l2, int32(144))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v9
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
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
			v23 = int32(1)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
			if v25 != 0 {
				v30 = v23 << (uint(v27) % 32)
			} else {
				v30 = int32(0)
			}
			v32 = v30 & int32(255)
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 26, 1))))
			v34 = int32(0)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4)))
			v39 = int32(base.Ui32(v35&int32(4)) >> (uint(int32(2)) % 32))
			v43 = base.B2i32(v35&int32(1) == v34)
			v44, v44__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v34
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16038456)
			v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = v53
			base.Simd_p_v128_store(m, v11, int32(40), v44, v44__h)
			base.Simd_p_v128_store(m, v11, int32(56), v44, v44__h)
			base.Simd_p_v128_store(m, v11, int32(72), v44, v44__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 103, 1))) = uint8(v34)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 102, 1))) = uint8(v32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4))) = v22 + v23
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 89, 1))) = uint8(v34)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 1))) = uint8(v33)
			base.Simd_p_v128_store(m, v11, int32(116), v44, v44__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4))) = v34
			v74 = base.B2i32(v25 == v34)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = v74
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4))) = v34
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 2))) = uint16(v34)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v34
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = int32(8951523)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 139, 1))) = uint8(v43)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 138, 1))) = uint8(v39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 2))) = uint16(v34)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16037864)
			if v39|v43 != 0 {
				if v39 != 0 {
					v94 = v74 | int32(64)
				} else {
					v94 = v74
				}
				if v35&int32(1) == v34 {
					v97 = v94 | int32(32)
				} else {
					v97 = v94
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = v97
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16043420)
		} else {
		}
		return v11
	}
}
func F__ZNK21Type_handler_longlong25make_table_field_from_defEP11TABLE_SHAREP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK8Bit_addrPK28Column_definition_attributesj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v66 int64
	_ = v66
	var v87 int32
	_ = v87
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v150 int64
	_ = v150
	var v171 int32
	_ = v171
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	v9 = m.G0
	if l7&int32(402653184) != 0 {
		v13 = F_alloc_root(m, l2, int32(184))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v13 == int32(0) {
				return int32(0)
			} else {
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
				v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
				v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
				if v122 != 0 {
					v127 = int32(1) << (uint(v124) % 32)
				} else {
					v127 = int32(0)
				}
				v129 = v127 & int32(255)
				v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 26, 1))))
				v131 = int32(0)
				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4)))
				v136 = int32(base.Ui32(v132&int32(4)) >> (uint(int32(2)) % 32))
				v140 = base.B2i32(v132&int32(1) == v131)
				v141, v141__h = 0x0, 0x0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v131
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v122
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v120
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16038456)
				v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = v150
				base.Simd_p_v128_store(m, v13, int32(40), v141, v141__h)
				base.Simd_p_v128_store(m, v13, int32(56), v141, v141__h)
				base.Simd_p_v128_store(m, v13, int32(72), v141, v141__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 103, 1))) = uint8(v131)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 102, 1))) = uint8(v129)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4))) = v121
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 89, 1))) = uint8(v131)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 1))) = uint8(v130)
				base.Simd_p_v128_store(m, v13, int32(116), v141, v141__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v131
				v171 = base.B2i32(v122 == v131)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = v171
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4))) = v131
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 2))) = uint16(v131)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v131
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = int32(8951523)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 139, 1))) = uint8(v140)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 138, 1))) = uint8(v136)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 136, 2))) = uint16(v131)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16037864)
				if v136|v140 != 0 {
					if v136 != 0 {
						v191 = v171 | int32(64)
					} else {
						v191 = v171
					}
					if v132&int32(1) == v131 {
						v194 = v191 | int32(32)
					} else {
						v194 = v191
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = v194
				} else {
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 176, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16044672)
				return v13
			}
		}
	} else {
		v24 = F_alloc_root(m, l2, int32(144))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v24 == int32(0) {
				return int32(0)
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
				if v38 != 0 {
					v43 = int32(1) << (uint(v40) % 32)
				} else {
					v43 = int32(0)
				}
				v45 = v43 & int32(255)
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 26, 1))))
				v47 = int32(0)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4)))
				v52 = int32(base.Ui32(v48&int32(4)) >> (uint(int32(2)) % 32))
				v56 = base.B2i32(v48&int32(1) == v47)
				v57, v57__h = 0x0, 0x0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4))) = v47
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16038456)
				v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 8))) = v66
				base.Simd_p_v128_store(m, v24, int32(40), v57, v57__h)
				base.Simd_p_v128_store(m, v24, int32(56), v57, v57__h)
				base.Simd_p_v128_store(m, v24, int32(72), v57, v57__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 103, 1))) = uint8(v47)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 102, 1))) = uint8(v45)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4))) = v37
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 89, 1))) = uint8(v47)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 1))) = uint8(v46)
				base.Simd_p_v128_store(m, v24, int32(116), v57, v57__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4))) = v47
				v87 = base.B2i32(v38 == v47)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 4))) = v87
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 4))) = v47
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 100, 2))) = uint16(v47)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4))) = v47
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4))) = int32(8951523)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 139, 1))) = uint8(v56)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 138, 1))) = uint8(v52)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 136, 2))) = uint16(v47)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16037864)
				if v52|v56 != 0 {
					if v52 != 0 {
						v107 = v87 | int32(64)
					} else {
						v107 = v87
					}
					if v48&int32(1) == v47 {
						v110 = v107 | int32(32)
					} else {
						v110 = v107
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 4))) = v110
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16044044)
				return v24
			}
		}
	}
}
