package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK24Type_handler_assoc_array15type_collectionEv(m *base.Module, l0 int32) int32 {
	return int32(18761148)
}
func F__ZNK24Type_handler_assoc_array18get_or_create_itemEP3THDP10Item_fieldRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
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
	var v37 int32
	_ = v37
	var v39 int64
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	if l2 == v5 {
		v46 = v5
		m.G0 = v8 + int32(32)
		return v46
	} else {
		v15 = F___dynamic_cast(m, l2, int32(16277932), int32(16886632), int32(0))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v15 == int32(0) {
				v46 = v5
				m.G0 = v8 + int32(32)
				return v46
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 4)))
				if v21 == int32(0) {
					v46 = v5
					m.G0 = v8 + int32(32)
					return v46
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					if v24 != int32(16883924) {
						v46 = v5
						m.G0 = v8 + int32(32)
						return v46
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 488, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 444, 4)))
						v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, v29)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return int32(0)
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v32
							v37 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 2))) = uint16(v37)
							v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 8))) = v39
							v43 = F__ZN17Field_assoc_array14element_by_keyEP3THDP6String(m, v21, l1, v8+int32(8))
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								v46 = v43
								m.G0 = v8 + int32(32)
								return v46
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK24Type_handler_assoc_array26make_outvar_lvalue_functorEP3THDRK16Lex_ident_sys_stP4ItemRK13Lex_ident_sysP7sp_headRK16sp_rcontext_addrb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v55 int32
	_ = v55
	var v57 int64
	_ = v57
	var v66 int64
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v88 int64
	_ = v88
	var v90 int64
	_ = v90
	var v93 int64
	_ = v93
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v145 int64
	_ = v145
	var v149 int64
	_ = v149
	var v157 int64
	_ = v157
	var v163 int64
	_ = v163
	var v167 int64
	_ = v167
	var v184 int32
	_ = v184
	v14 = m.G0
	v16 = v14 + int32(-64)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4444, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32, int32) int32)(m, v18, v20, v21)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 156, 4)))
	v29 = int32(0)
	v30 = F__ZN24Type_handler_assoc_array25check_key_expression_typeEP4Item(m, l3)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	m.G0 = v16 - int32(-64)
	return v184
L4:
	;
	if v30 != 0 {
		v184 = v29
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v32 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v37 == int32(0) {
		v184 = v29
		goto L3
	} else {
		goto L38
	}
L7:
	;
	if l7 != 0 {
		v184 = v29
		goto L3
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 132, 4)))
	if v48 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	goto L11
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v37 = F_alloc_root(m, v35, int32(36))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L15
	}
L14:
	;
	goto L6
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v52 = int32(20)
	v53 = v14 + int32(-44)
	v54, v54__h = 0x0, 0x0
	v55 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 2))) = uint16(v55)
	v57 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8))) = v57
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 8))) = v57
	base.Simd_p_v128_store(m, v53, v52, v54, v54__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 36, 8))) = int64(4294967296)
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 8))) = v66
	base.Simd_p_v128_store(m, v53, v52, v54, v54__h)
	goto L19
L17:
	;
	goto L18
L18:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	if v73 != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	F__ZNK12Type_handler31raise_bad_data_type_for_functorERK15Qualified_identRK13Lex_ident_sys(m, v51, v53, l4)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v184 = v29
	goto L3
L21:
	;
	v130 = int32(0)
	if l7 != 0 {
		v184 = v130
		goto L3
	} else {
		goto L31
	}
L22:
	;
	v74 = v72
	v83 = v73
	goto L25
L23:
	;
	v120 = v32
	goto L24
L24:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v120
	v125 = int32(0)
	F_my_error(m, int32(1054), v125, v16)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L1
	} else {
		goto L30
	}
L25:
	;
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 40, 8)))
	v90 = int64(32)
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v88), base.I32_wrap_i64(int64(base.Ui64(v88)>>(uint(v90)%64))), base.I32_wrap_i64(v93), base.I32_wrap_i64(int64(base.Ui64(v93)>>(uint(v90)%64))), int32(0))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L1
	} else {
		goto L27
	}
L26:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v120 = v108
	goto L24
L27:
	;
	if v102 == int32(0) {
		goto L21
	} else {
		goto L28
	}
L28:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	if v107 != 0 {
		v74 = v106
		v83 = v107
		goto L25
	} else {
		goto L29
	}
L29:
	;
	goto L26
L30:
	;
	v184 = v125
	goto L3
L31:
	;
	goto L32
L32:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v133 = F_alloc_root(m, v131, int32(44))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v133 == int32(0) {
		v184 = v130
		goto L3
	} else {
		goto L37
	}
L34:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L1
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16900372)
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4))) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 8))) = v145
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 32, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 28, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 24, 4))) = int32(18761152)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 16, 8))) = v149
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16900396)
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 36, 8))) = v157
	v184 = v133
	goto L3
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16900372)
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4))) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 8))) = v163
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4))) = int32(18761152)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 8))) = v167
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16900296)
	v184 = v37
	goto L3
}
func F__ZNK24Type_handler_blob_common17make_schema_fieldEP11st_mem_rootP5TABLERK11Record_addrRK13ST_FIELD_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v65 int64
	_ = v65
	var v85 int32
	_ = v85
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v118 int64
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v145 int32
	_ = v145
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = v12
	v15 = F_alloc_root(m, l1, int32(200))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		m.ExcPending = 0
		m.G0 = v10
		F__ZSt9terminatev(m)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v15 != 0 {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 768, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(2)
				v35 = int32(18519724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v35
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18519724, 13, 1))))
				if v40&int32(16) != 0 {
					v43 = int32(223)
				} else {
					v43 = int32(255)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v43
				if v27 != 0 {
					v48 = int32(1) << (uint(v28) % 32)
				} else {
					v48 = int32(0)
				}
				v50 = v48 & int32(255)
				v51 = int32(0)
				v55 = v10 + int32(12)
				v56, v56__h = 0x0, 0x0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v51
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16038456)
				v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(24))), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8))) = v65
				base.Simd_p_v128_store(m, v15, int32(40), v56, v56__h)
				base.Simd_p_v128_store(m, v15, int32(56), v56, v56__h)
				base.Simd_p_v128_store(m, v15, int32(72), v56, v56__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 103, 1))) = uint8(v51)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 102, 1))) = uint8(v50)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 89, 1))) = uint8(v51)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 1))) = uint8(v51)
				base.Simd_p_v128_store(m, v15, int32(116), v56, v56__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = v51
				v85 = base.B2i32(v27 == v51)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4))) = v85
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 4))) = v51
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 100, 2))) = uint16(v51)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v51
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = int32(8951523)
				v98 = int32(4)
				if base.Ui32(v98) <= base.Ui32(v31) {
					v101 = v98
				} else {
					v101 = v31
				}
				v102 = int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 4))) = base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v101<<(uint(v102)%32)))%64)) ^ int32(-1)
				v110 = int32(18519724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4))) = v110
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16039048)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 140, 8))) = int64(1095216660481)
				v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 4))) = v116
				v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 8))) = v118
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 4))) = v110
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 4))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16039644)
				base.Simd_p_v128_store(m, v15, int32(156), v56, v56__h)
				v129 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 172, 2))) = uint16(v129)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4))) = v110
				base.Simd_p_v128_store(m, v15, int32(180), v56, v56__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 196, 2))) = uint16(v129)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4))) = v121<<(uint(v102)%32)&int32(128) | v85 | int32(16)
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 608, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 608, 4))) = v145 + int32(1)
				m.G0 = v10 + int32(32)
				return v15
			}
		} else {
			m.G0 = v10 + int32(32)
			return v15
		}
	}
}
func F__ZNK24Type_handler_date_common21partition_field_checkERK25st_mysql_const_lex_stringP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 92, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				v15 = int32(0)
				F_my_error(m, int32(1654), v15, v15)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					return base.B2i32(v12 != int32(0))
				}
			} else {
				return base.B2i32(v12 != int32(0))
			}
		}
	}
}
func F__ZNK24Type_handler_real_result13Item_eq_valueEP3THDPK19Type_cmp_attributesP4ItemS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 float64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 float64
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) float64)(m, l3)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32) float64)(m, l4)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 74, 1))))
			if v19 != 0 {
				v25 = int32(0)
			} else {
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 74, 1))))
				v25 = (v20 ^ int32(1)) & base.F64_eq(v10, v16)
			}
			return v25
		}
	}
}
func F__ZNK24Type_handler_real_result13Item_get_dateEP3THDP4ItemPN8Temporal4WarnEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4)))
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
func F__ZNK24Type_handler_real_result18Item_save_in_fieldEP4ItemP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 float64
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 128, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) float64)(m, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		if v12 == int32(1) {
			v15 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l2, l3)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				v29 = v15
				return v29
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			if v17 != 0 {
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 102, 1))))
				v22 = v18 & (v19 ^ int32(-1))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))) = uint8(v22)
			} else {
			}
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4)))
			v26 = m.T0[v25].(func(*base.Module, int32, float64) int32)(m, l2, v8)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v29 = v26
				return v29
			}
		}
	}
}
func F__ZNK24Type_handler_real_result18make_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 float64
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v48 int64
	_ = v48
	var v50 int64
	_ = v50
	var v52 int64
	_ = v52
	var v54 int64
	_ = v54
	var v68 int64
	_ = v68
	var v75 int64
	_ = v75
	var v78 int64
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 208, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) float64)(m, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
		if v14&int32(1) != 0 {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
			if v17 == int32(1) {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v22 = v20 + int32(1)
				if v22 == int32(0) {
					return
				} else {
					base.MemoryFill(m, l1, int32(0), v22)
					return
				}
			} else {
				v27 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v27)
				v31 = l1 + v27
				if base.F64_eq(v12, float64(0)) != 0 {
					v34 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 4))) = v34
					v36 = int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v36)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v34
					return
				} else {
					v40 = base.I64_reinterpret_f64(v12)
					v41 = int64(56)
					v43 = int64(65280)
					v45 = int64(40)
					v48 = int64(16711680)
					v50 = int64(24)
					v52 = int64(4278190080)
					v54 = int64(8)
					v68 = int64(base.Ui64(v40) >> (uint(v41) % 64))
					v75 = v40<<(uint(v41)%64) | v40&v43<<(uint(v45)%64) | (v40&v48<<(uint(v50)%64) | v40&v52<<(uint(v54)%64)) | (int64(base.Ui64(v40)>>(uint(v54)%64))&v52 | int64(base.Ui64(v40)>>(uint(v50)%64))&v48 | (v68 | int64(base.Ui64(v40)>>(uint(v45)%64))&v43))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8))) = v75
					v78 = int64(base.Ui64(v75) >> (uint(v54) % 64))
					v80 = base.I32_extend8_s(base.I32_wrap_i64(v68))
					if v80 < int32(0) {
						v83 = int32(-1)
						v84 = v80 ^ v83
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v84)
						v90 = base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(int64(56))%64))) ^ v83
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 7, 1))) = uint8(v90)
						v96 = base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(int64(48))%64))) ^ v83
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6, 1))) = uint8(v96)
						v102 = base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(int64(40))%64))) ^ v83
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 5, 1))) = uint8(v102)
						v106 = base.I32_wrap_i64(v75)
						v109 = int32(1)
						v122 = int32(0)
						__sv5, __sv5__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(v78))
						__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, v109, int32(base.Ui32(v106)>>(uint(int32(16))%32)))
						__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(2), int32(base.Ui32(v106)>>(uint(int32(24))%32)))
						__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(int64(32))%64))))
						__sv1, __sv1__h = base.Simd_p_v128_not(__sv2, __sv2__h)
						base.Simd_p_v128_store32_lane(m, v31, v109, v122, __sv1, __sv1__h)
						return
					} else {
						v128 = int32(8)
						v132 = base.I32_wrap_i64(v78)&int32(255) | base.I32_wrap_i64(v75)<<(uint(v128)%32) - int32(32752)
						v139 = v132<<(uint(v128)%32) | int32(base.Ui32(v132&int32(65280))>>(uint(v128)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 2))) = uint16(v139)
						return
					}
				}
			}
		} else {
			v31 = l1
			if base.F64_eq(v12, float64(0)) != 0 {
				v34 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 4))) = v34
				v36 = int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v36)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v34
				return
			} else {
				v40 = base.I64_reinterpret_f64(v12)
				v41 = int64(56)
				v43 = int64(65280)
				v45 = int64(40)
				v48 = int64(16711680)
				v50 = int64(24)
				v52 = int64(4278190080)
				v54 = int64(8)
				v68 = int64(base.Ui64(v40) >> (uint(v41) % 64))
				v75 = v40<<(uint(v41)%64) | v40&v43<<(uint(v45)%64) | (v40&v48<<(uint(v50)%64) | v40&v52<<(uint(v54)%64)) | (int64(base.Ui64(v40)>>(uint(v54)%64))&v52 | int64(base.Ui64(v40)>>(uint(v50)%64))&v48 | (v68 | int64(base.Ui64(v40)>>(uint(v45)%64))&v43))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8))) = v75
				v78 = int64(base.Ui64(v75) >> (uint(v54) % 64))
				v80 = base.I32_extend8_s(base.I32_wrap_i64(v68))
				if v80 < int32(0) {
					v83 = int32(-1)
					v84 = v80 ^ v83
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v84)
					v90 = base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(int64(56))%64))) ^ v83
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 7, 1))) = uint8(v90)
					v96 = base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(int64(48))%64))) ^ v83
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6, 1))) = uint8(v96)
					v102 = base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(int64(40))%64))) ^ v83
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 5, 1))) = uint8(v102)
					v106 = base.I32_wrap_i64(v75)
					v109 = int32(1)
					v122 = int32(0)
					__sv10, __sv10__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(v78))
					__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, v109, int32(base.Ui32(v106)>>(uint(int32(16))%32)))
					__sv8, __sv8__h = base.Simd_p_i8x16_replace_lane(__sv9, __sv9__h, int32(2), int32(base.Ui32(v106)>>(uint(int32(24))%32)))
					__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(int64(32))%64))))
					__sv6, __sv6__h = base.Simd_p_v128_not(__sv7, __sv7__h)
					base.Simd_p_v128_store32_lane(m, v31, v109, v122, __sv6, __sv6__h)
					return
				} else {
					v128 = int32(8)
					v132 = base.I32_wrap_i64(v78)&int32(255) | base.I32_wrap_i64(v75)<<(uint(v128)%32) - int32(32752)
					v139 = v132<<(uint(v128)%32) | int32(base.Ui32(v132&int32(65280))>>(uint(v128)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 2))) = uint16(v139)
					return
				}
			}
		}
	}
}
func F__ZNK24Type_handler_real_result19set_comparator_funcEP3THDP14Arg_comparator(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v128 float64
	_ = v128
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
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
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v238 int32
	_ = v238
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v9)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	return v238
L2:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 112, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32) int32)(m, v89)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L5
	} else {
		goto L27
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(18767708)
	v84 = F__ZN14Arg_comparator20set_cmp_func_decimalEP3THD(m, l2, l1)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L5
	} else {
		goto L26
	}
L4:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v46)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L5
	} else {
		goto L16
	}
L5:
	;
	return int32(0)
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v12)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if v18 != int32(4) {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 284, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	if v26 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 92, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, v29)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 52, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v32)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	if v36 != 0 {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 284, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v39)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	if v42 != 0 {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	goto L4
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 52, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v49)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	if v53 != int32(4) {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 284, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v58)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	if v61 != 0 {
		goto L2
	} else {
		goto L20
	}
L20:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 92, 4)))
	v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, v64)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L5
	} else {
		goto L21
	}
L21:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 52, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v67)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	if v71 != 0 {
		goto L2
	} else {
		goto L23
	}
L23:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 284, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v74)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L5
	} else {
		goto L24
	}
L24:
	;
	if v77 == int32(0) {
		goto L2
	} else {
		goto L25
	}
L25:
	;
	goto L3
L26:
	;
	v238 = int32(0)
	goto L1
L27:
	;
	if v92 == int32(1) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 872, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32) int32)(m, v98)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L5
	} else {
		goto L31
	}
L29:
	;
	v106 = int32(3363)
	v107 = int32(0)
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v106
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 2))))
	if base.Ui32(int32(38)) < base.Ui32(v113) {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	v104 = base.B2i32(v101 == int32(2))
	if v101 == int32(2) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v105 = int32(3364)
	goto L34
L33:
	;
	v105 = int32(3363)
	goto L34
L34:
	;
	v106 = v105
	v107 = v104
	goto L30
L35:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4162, 1))))
	if v146&int32(11) != 0 {
		goto L46
	} else {
		goto L47
	}
L36:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 2))))
	if base.Ui32(int32(38)) < base.Ui32(v118) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	if base.Ui32(v118) < base.Ui32(v113) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v123 = v113
	goto L40
L39:
	;
	v123 = v118
	goto L40
L40:
	;
	v128 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123<<(uint(int32(3))%32)+int32(16005168))), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 8))) = base.F64_div(float64(5), v128)
	if (v107^int32(1))&base.B2i32(v106 != int32(3363)) != 0 {
		goto L35
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = int32(0)
	if v106 == int32(3363) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v142 = int32(3365)
	goto L44
L43:
	;
	v142 = int32(3366)
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v142
	goto L35
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v184
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4162, 1))))
	if v189&int32(11) != 0 {
		goto L62
	} else {
		goto L63
	}
L46:
	;
	v184 = v111
	goto L45
L47:
	;
	goto L48
L48:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 284, 4)))
	v153 = m.T0[v152].(func(*base.Module, int32) int32)(m, v150)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L5
	} else {
		goto L49
	}
L49:
	;
	if v153 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v184 = v111
	goto L45
L51:
	;
	goto L52
L52:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 116, 4)))
	v159 = m.T0[v158].(func(*base.Module, int32) int32)(m, v149)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L5
	} else {
		goto L53
	}
L53:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 92, 4)))
	v164 = m.T0[v163].(func(*base.Module, int32) int32)(m, v161)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L5
	} else {
		goto L54
	}
L54:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 116, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32) int32)(m, v164)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L5
	} else {
		goto L55
	}
L55:
	;
	if v159 == v168 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v184 = v111
	goto L45
L57:
	;
	goto L58
L58:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 508, 4)))
	v174 = m.T0[v173].(func(*base.Module, int32, int32, int32) int32)(m, v149, l1, v171)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L5
	} else {
		goto L59
	}
L59:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 860, 4)))
	v179 = m.T0[v178].(func(*base.Module, int32, int32, int32) int32)(m, v174, l1, v176)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L5
	} else {
		goto L60
	}
L60:
	;
	v182 = l2 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v174
	v184 = v182
	goto L45
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v227
	v238 = int32(0)
	goto L1
L62:
	;
	v227 = v187
	goto L61
L63:
	;
	goto L64
L64:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 284, 4)))
	v196 = m.T0[v195].(func(*base.Module, int32) int32)(m, v193)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L5
	} else {
		goto L65
	}
L65:
	;
	if v196 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v227 = v187
	goto L61
L67:
	;
	goto L68
L68:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 116, 4)))
	v202 = m.T0[v201].(func(*base.Module, int32) int32)(m, v192)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L5
	} else {
		goto L69
	}
L69:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 92, 4)))
	v207 = m.T0[v206].(func(*base.Module, int32) int32)(m, v204)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L5
	} else {
		goto L70
	}
L70:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 116, 4)))
	v211 = m.T0[v210].(func(*base.Module, int32) int32)(m, v207)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L5
	} else {
		goto L71
	}
L71:
	;
	if v202 == v211 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v227 = v187
	goto L61
L73:
	;
	goto L74
L74:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 508, 4)))
	v217 = m.T0[v216].(func(*base.Module, int32, int32, int32) int32)(m, v192, l1, v214)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L5
	} else {
		goto L75
	}
L75:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 860, 4)))
	v222 = m.T0[v221].(func(*base.Module, int32, int32, int32) int32)(m, v217, l1, v219)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L5
	} else {
		goto L76
	}
L76:
	;
	v225 = l2 + int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = v217
	v227 = v225
	goto L61
}
func F__ZNK24Type_handler_real_result25Item_param_set_from_valueEP3THDP10Item_paramPK19Type_all_attributesPK8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 float64
	_ = v8
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 10, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))) = uint8(v6)
	v8 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 4))) = int32(2)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 128, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(18519836)
	v16 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))) = uint16(v16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(23)
	v20 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v20)
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	v24 = v22 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))) = uint16(v24)
	return int32(0)
}
func F__ZNK24Type_handler_real_result27Item_func_hex_val_str_asciiEP13Item_func_hexP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 float64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v32 int64
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v48 int32
	_ = v48
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) float64)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v16)
		if v16 != 0 {
			v46 = int32(0)
			v48 = v46
			return v48
		} else {
			v19 = int64(-1)
			if base.F64_le(v10, float64(-9.223372036854776e+18)) != 0 {
				v32 = v19
			} else {
				if base.F64_ge(v10, float64(1.8446744073709552e+19)) != 0 {
					v32 = v19
				} else {
					if base.F64_lt(v10, float64(0)) != 0 {
						v32 = base.I64_trunc_sat_f64_s(base.F64_add(v10, float64(-0.5)))
					} else {
						v32 = base.I64_trunc_sat_f64_u(base.F64_add(v10, float64(0.5)))
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519836)
			v37 = F__ZN13Binary_string7set_hexEy(m, l2+int32(4), v32)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				if v37 == int32(0) {
					v48 = l2
					return v48
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 880, 4)))
					v43 = m.T0[v42].(func(*base.Module, int32, int32) int32)(m, l1, l2)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						v46 = v43
						v48 = v46
						return v48
					}
				}
			}
		}
	}
}
func F__ZNK24Type_handler_real_result31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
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
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	v8 = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(18519836)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 2))) = uint16(v8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 10, 1))) = uint8(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v8
	if l6 != 0 {
		v23 = v8
		v26 = l5
		v27 = l6
		v28 = v8
		v29 = v8
		for {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			v32 = v29 & int32(65535)
			if base.Ui32(int32(31)) <= base.Ui32(v32) {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
				v51 = v35
				v53 = v28
				v54 = v29
			} else {
				v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 2))))
				if base.Ui32(v36) <= base.Ui32(v32) {
					v41 = v30
					v42 = v29
					v43 = v36
				} else {
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 2))) = uint16(v36)
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
					v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 2))))
					v41 = v39
					v42 = v36
					v43 = v40
				}
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
				v47 = v44 - v43&int32(65535)
				if base.Ui32(v47) < base.Ui32(v28) {
					v49 = v28
				} else {
					v49 = v47
				}
				v51 = v44
				v53 = v49
				v54 = v42
			}
			if base.Ui32(v23) < base.Ui32(v51) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v51
				v57 = v51
			} else {
				v57 = v23
			}
			v61 = v27 - int32(1)
			if v61 != 0 {
				v23 = v57
				v26 = v26 + int32(4)
				v27 = v61
				v28 = v53
				v29 = v54
				continue
			} else {
				break
			}
			break
		}
		v63 = v54 & int32(65535)
		if base.Ui32(int32(31)) <= base.Ui32(v63) {
			v80 = v57
			if base.Ui32(v80) < base.Ui32(int32(256)) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(255)
			}
		} else {
			v66 = v63 + v53
			if base.Ui32(v66) < base.Ui32(v53) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(255)
			} else {
				v70 = v66
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v70
				v80 = v70
				if base.Ui32(v80) < base.Ui32(int32(256)) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(255)
				}
			}
		}
	} else {
		v70 = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v70
		v80 = v70
		if base.Ui32(v80) < base.Ui32(int32(256)) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(255)
		}
	}
	return int32(0)
}
func F__ZNK24Type_handler_time_common31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v55 int32
	_ = v55
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v118 int64
	_ = v118
	var v127 int64
	_ = v127
	var v129 int64
	_ = v129
	if l6 == int32(0) {
		v127 = int64(0)
		v129 = int64(10)
	} else {
		v14 = int32(0)
		if base.Ui32(int32(4)) <= base.Ui32(l6) {
			v19 = l6 & int32(-4)
			v20 = l5
			v21 = v19
			v27, v27__h = 0x0, 0x0
			for {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 2))))
				v33 = int32(4)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v33)), 0, 4)))
				v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 2))))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(8))), 0, 4)))
				v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 2))))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(12))), 0, 4)))
				v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 2))))
				__sv4, __sv4__h = base.Simd_p_i16x8_splat(v31)
				__sv3, __sv3__h = base.Simd_p_i16x8_replace_lane(__sv4, __sv4__h, int32(1), v36)
				__sv2, __sv2__h = base.Simd_p_i16x8_replace_lane(__sv3, __sv3__h, int32(2), v42)
				__sv1, __sv1__h = base.Simd_p_i16x8_replace_lane(__sv2, __sv2__h, int32(3), v48)
				v51, v51__h = base.Simd_p_i16x8_max_u(v27, v27__h, __sv1, __sv1__h)
				v55 = v21 - v33
				if v55 != 0 {
					v20 = v20 + int32(16)
					v21 = v55
					v27, v27__h = v51, v51__h
					continue
				} else {
					break
				}
				break
			}
			v58, v58__h = base.Simd_p_fx606(m, v51, v51__h)
			__sv5, __sv5__h = base.Simd_p_fx607(m, v58, v58__h)
			v63 = base.Simd_p_i16x8_extract_lane_u(__sv5, __sv5__h, int32(0))
			if v19 == l6 {
				v100 = v63
			} else {
				v66 = v63
				v67 = v19
				v79 = l5 + v67<<(uint(int32(2))%32)
				v80 = v66
				v85 = l6 - v67
				for {
					v90 = v80 & int32(65535)
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
					v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 2))))
					if base.Ui32(v92) < base.Ui32(v90) {
						v94 = v90
					} else {
						v94 = v92
					}
					v98 = v85 - int32(1)
					if v98 != 0 {
						v79 = v79 + int32(4)
						v80 = v94
						v85 = v98
						continue
					} else {
						break
					}
					break
				}
				v100 = v94
			}
		} else {
			v66 = v14
			v67 = v14
			v79 = l5 + v67<<(uint(int32(2))%32)
			v80 = v66
			v85 = l6 - v67
			for {
				v90 = v80 & int32(65535)
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
				v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 2))))
				if base.Ui32(v92) < base.Ui32(v90) {
					v94 = v90
				} else {
					v94 = v92
				}
				v98 = v85 - int32(1)
				if v98 != 0 {
					v79 = v79 + int32(4)
					v80 = v94
					v85 = v98
					continue
				} else {
					break
				}
				break
			}
			v100 = v94
		}
		v109 = int32(6)
		v111 = v100 & int32(65535)
		if base.Ui32(v109) <= base.Ui32(v111) {
			v114 = v109
		} else {
			v114 = v111
		}
		if v111 != 0 {
			v118 = int64(11)
		} else {
			v118 = int64(10)
		}
		v127 = base.I64_extend_i32_u(v114)
		v129 = v118
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 8))) = v127 + v129 | v127<<(uint(int64(32))%64)
	return int32(0)
}
func F__ZNK24Type_handler_time_common42Column_definition_implicit_upgrade_to_thisEP17Column_definition(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395715, 0, 1))))
	if v6 != 0 {
		v7 = int32(18767804)
	} else {
		v7 = int32(18767744)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v7
	return
}
