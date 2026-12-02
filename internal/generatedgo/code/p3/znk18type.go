package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK18Type_handler_float27make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v36 int64
	_ = v36
	var v85 int32
	_ = v85
	v6 = m.G0
	v8 = F_alloc_root(m, l1, int32(144))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = int32(0)
			v20 = int32(8951523)
			v21 = int32(1)
			v27, v27__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16038456)
			v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v36
			base.Simd_p_v128_store(m, v8, int32(40), v27, v27__h)
			base.Simd_p_v128_store(m, v8, int32(56), v27, v27__h)
			base.Simd_p_v128_store(m, v8, int32(72), v27, v27__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 103, 1))) = uint8(v18)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 102, 1))) = uint8(v21)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 92, 4))) = int32(12)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 89, 1))) = uint8(v18)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 1))) = uint8(v18)
			base.Simd_p_v128_store(m, v8, int32(116), v27, v27__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 100, 2))) = uint16(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v20
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 139, 1))) = uint8(v18)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 138, 1))) = uint8(v18)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 136, 2))) = uint16(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16037864)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16045300)
			v85 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 1))) = uint8(v85)
		} else {
		}
		return v8
	}
}
func F__ZNK18Type_handler_int2419type_handler_signedEv(m *base.Module, l0 int32) int32 {
	return int32(18767564)
}
func F__ZNK18Type_handler_int2427make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = int32(9)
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16042796)
		} else {
		}
		return v9
	}
}
func F__ZNK18Type_handler_int2432Column_definition_prepare_stage2EP17Column_definitionP7handlery(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v10 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(base.Ui32(v5)>>(uint(int32(5))%32))&int32(1) | int32(base.Ui32(v5)>>(uint(v10)%32))&v10 ^ int32(3) | int32(72)
	return int32(0)
}
func F__ZNK18Type_handler_point25Key_part_spec_init_uniqueEP13Key_part_specRK17Column_definitionPK7handlerPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(25)
	v8 = F__ZNK13Key_part_spec18check_key_for_blobEPK7handler(m, l1, l3)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZNK18Type_handler_point26Key_part_spec_init_primaryEP13Key_part_specRK17Column_definitionPK7handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(25)
	v7 = F__ZNK13Key_part_spec18check_key_for_blobEPK7handler(m, l1, l3)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNK18Type_handler_short25make_table_field_from_defEP11TABLE_SHAREP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK8Bit_addrPK28Column_definition_attributesj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v51 int64
	_ = v51
	var v72 int32
	_ = v72
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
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
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
			if v23 != 0 {
				v28 = int32(1) << (uint(v25) % 32)
			} else {
				v28 = int32(0)
			}
			v30 = v28 & int32(255)
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 26, 1))))
			v32 = int32(0)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4)))
			v37 = int32(base.Ui32(v33&int32(4)) >> (uint(int32(2)) % 32))
			v41 = base.B2i32(v33&int32(1) == v32)
			v42, v42__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v32
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16038456)
			v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = v51
			base.Simd_p_v128_store(m, v11, int32(40), v42, v42__h)
			base.Simd_p_v128_store(m, v11, int32(56), v42, v42__h)
			base.Simd_p_v128_store(m, v11, int32(72), v42, v42__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 103, 1))) = uint8(v32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 102, 1))) = uint8(v30)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4))) = v22
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 89, 1))) = uint8(v32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 1))) = uint8(v31)
			base.Simd_p_v128_store(m, v11, int32(116), v42, v42__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4))) = v32
			v72 = base.B2i32(v23 == v32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = v72
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4))) = v32
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 2))) = uint16(v32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = int32(8951523)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 139, 1))) = uint8(v41)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 138, 1))) = uint8(v37)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 2))) = uint16(v32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16037864)
			if v37|v41 != 0 {
				if v37 != 0 {
					v92 = v72 | int32(64)
				} else {
					v92 = v72
				}
				if v33&int32(1) == v32 {
					v95 = v92 | int32(32)
				} else {
					v95 = v92
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = v95
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16042172)
		} else {
		}
		return v11
	}
}
