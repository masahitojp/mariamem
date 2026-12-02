package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK19Type_handler_double14Item_get_cacheEP3THDPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(120))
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
			v17 = F__ZN4ItemC2EP3THD(m, v7, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = int32(18767672)
			v20 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 8))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16300968)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 8))) = v20
			v26 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 1))) = uint8(v26)
			v28 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 1))) = uint8(v28)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 74, 1))) = uint8(v28)
			v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))))
			v36 = v32&int32(65530) | v28
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))) = uint16(v36)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16301028, 0, 4)))
			m.T0[v39].(func(*base.Module, int32))(m, v17)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				v42 = int32(m.ExcTag)
				v43 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v4
				v46 = F__ZN16Item_basic_valueD2Ev(m, v17)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
				} else {
					{
						m.ExcTag = uint32(v42)
						m.ExcVals[0] = uint64(v43)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16308496)
				return v7
			}
		} else {
			return v7
		}
	}
}
func F__ZNK19Type_handler_double27make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 92, 4))) = int32(22)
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16045920)
			v85 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 1))) = uint8(v85)
		} else {
		}
		return v8
	}
}
func F__ZNK19Type_handler_double35Item_func_hybrid_field_type_val_strEP27Item_func_hybrid_field_typeP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 float64
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 884, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) float64)(m, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		if v11 != 0 {
			v18 = int32(0)
			return v18
		} else {
			v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v16 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l2, v7, v13, v14, int32(1))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				v18 = l2
				return v18
			}
		}
	}
}
func F__ZNK19Type_handler_string32Column_definition_set_attributesEP3THDP17Column_definitionRK17Lex_field_type_st24column_definition_type_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int64
	_ = v111
	var v114 int64
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 5, 1))))
	v17 = v15 & int32(7)
	if v17 != int32(1) {
		v85 = v14
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v85
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	if v17 == int32(4) {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2640, 4)))
	if int32(0) < v20 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v75 | int32(16)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	v85 = v79
	goto L1
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v28 = v20 - int32(1)
	v34 = int32(0)
	goto L7
L5:
	;
	goto L6
L6:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v71 | int32(16)
	v85 = v14
	goto L1
L7:
	;
	v43 = int32(base.Ui32(v28+v34) >> (uint(int32(1)) % 32))
	v46 = l1 + int32(2576) + v43<<(uint(int32(3))%32)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v48 == v25 {
		goto L3
	} else {
		goto L9
	}
L8:
	;
	goto L6
L9:
	;
	v52 = base.B2i32(base.Ui32(v48) < base.Ui32(v25))
	if base.Ui32(v48) < base.Ui32(v25) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v53 = v43 + int32(1)
	goto L12
L11:
	;
	v53 = v34
	goto L12
L12:
	;
	if base.Ui32(v48) < base.Ui32(v25) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v56 = v28
	goto L15
L14:
	;
	v56 = v43 - int32(1)
	goto L15
L15:
	;
	if v53 <= v56 {
		v28 = v56
		v34 = v53
		goto L7
	} else {
		goto L16
	}
L16:
	;
	goto L8
L17:
	;
	v101 = int32(131072)
	goto L19
L18:
	;
	v101 = int32(0)
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4))) = v94&int32(-131073) | v101
	v104 = int32(8)
	v105 = l2 + v104
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 5, 1))))
	if v107&v104 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 5, 1))))
	if v122&int32(8) == int32(0) {
		goto L30
	} else {
		goto L31
	}
L21:
	;
	v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))))
	if v107&int32(32) != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v117 = v107
	goto L23
L23:
	;
	if v117&int32(16) != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v114 = int64(4294967296)
	goto L26
L25:
	;
	v114 = v111
	goto L26
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 8))) = v114
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 5, 1))))
	v117 = v116
	goto L23
L27:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 24, 2))) = uint16(v120)
	goto L29
L28:
	;
	goto L29
L29:
	;
	goto L20
L30:
	;
	switch l4 - int32(1) {
	case 0, 2:
		goto L34
	default:
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	return int32(0)
L33:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(1)
	goto L32
L34:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1881, 1))))
	if v129&int32(2) == int32(0) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(2000)
	v136 = int32(2000)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 2))) = uint16(v136)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18767888)
	return int32(0)
}
