package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK21Type_handler_datetime32Column_definition_prepare_stage2EP17Column_definitionP7handlery(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(96)
	return int32(0)
}
func F__ZNK21Type_handler_geometry31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int64
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	v8 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(192)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(18519724)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 10, 1))) = uint8(v8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 2))) = uint16(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(-1)
	if v16&int32(4096) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v28 = int32(223)
	goto L3
L2:
	;
	v28 = int32(255)
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4))) = v28
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	m.T0[v32].(func(*base.Module, int32, int32))(m, l4, int32(1))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if l6 == int32(0) {
		v193 = v8
		goto L7
	} else {
		goto L8
	}
L7:
	;
	m.G0 = v11 + int32(192)
	return v193
L8:
	;
	if v39 == int32(0) {
		v193 = v8
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 24, 4)))
	m.T0[v49].(func(*base.Module, int32, int32))(m, v11+int32(100), v47)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 188, 4))) = v52
	if base.Ui32(int32(2)) <= base.Ui32(l6) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 1))))
	if v164 == int32(1) {
		goto L49
	} else {
		goto L50
	}
L12:
	;
	v63 = l5
	v64 = l6 - int32(1)
	goto L15
L13:
	;
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))) = v52
	v193 = int32(0)
	goto L7
L15:
	;
	v69 = v63 + int32(4)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 24, 4)))
	m.T0[v72].(func(*base.Module, int32, int32))(m, v11+int32(100), v70)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L4
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 184, 4))) = v75
	if v52 != v75 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 92, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32) int32)(m, v80)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L4
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v153 = v64 - int32(1)
	if v153 != 0 {
		v63 = v69
		v64 = v153
		goto L15
	} else {
		goto L48
	}
L21:
	;
	v87 = F__ZN11GeomTypeStrC2ERK12Type_handlerRK20Type_geom_attributes(m, v11+int32(100), v83, v11+int32(188))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L4
	} else {
		goto L22
	}
L22:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	goto L23
L23:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(4))), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 92, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v133 = int32(m.ExcTag)
	v134 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 1))))
	if v137 == int32(1) {
		goto L40
	} else {
		goto L41
	}
L26:
	;
	v101 = F__ZN11GeomTypeStrC2ERK12Type_handlerRK20Type_geom_attributes(m, v11+int32(16), v97, v11+int32(184))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v89
	goto L28
L28:
	;
	F_my_error(m, int32(4078), int32(0), v11)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v112 = int32(m.ExcTag)
	v113 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 1))))
	if v116 == int32(1) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L11
L32:
	;
	v119 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 1))) = uint8(v119)
	goto L35
L33:
	;
	goto L34
L34:
	;
	{
		m.ExcTag = uint32(v112)
		m.ExcVals[0] = uint64(v113)
		m.ExcPending = 1
	}
	goto L25
L35:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	F_my_free(m, v121)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L34
L37:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L25
	} else {
		goto L39
	}
L38:
	;
	goto L36
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	v140 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 1))) = uint8(v140)
	goto L43
L41:
	;
	goto L42
L42:
	;
	{
		m.ExcTag = uint32(v133)
		m.ExcVals[0] = uint64(v134)
		m.ExcPending = 1
	}
	goto L4
L43:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	F_my_free(m, v142)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L42
L45:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L4
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	goto L16
L49:
	;
	v167 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 1))) = uint8(v167)
	goto L52
L50:
	;
	goto L51
L51:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 1))))
	if v178 == int32(1) {
		goto L57
	} else {
		goto L58
	}
L52:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	F_my_free(m, v169)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L51
L54:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L4
	} else {
		goto L56
	}
L55:
	;
	goto L53
L56:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L57:
	;
	v181 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 1))) = uint8(v181)
	goto L60
L58:
	;
	goto L59
L59:
	;
	v193 = int32(1)
	goto L7
L60:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	F_my_free(m, v183)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L59
L62:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L4
	} else {
		goto L64
	}
L63:
	;
	goto L61
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK21Type_handler_geometry32Column_definition_prepare_stage2EP17Column_definitionP7handlery(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l3&int64(16) == int64(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8717702)
		F_my_error(m, int32(1178), int32(0), v7)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v25 = int32(1)
			m.G0 = v7 + int32(16)
			return v25
		}
	} else {
		v23 = F__ZN17Column_definition19prepare_stage2_blobEP7handleryj(m, l1, l2, l3, int32(2048))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = v23
			m.G0 = v7 + int32(16)
			return v25
		}
	}
}
func F__ZNK21Type_handler_geometry39Column_definition_attributes_frm_unpackEP28Column_definition_attributesP11TABLE_SHAREPKhP34st_mysql_const_unsigned_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 3, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v15
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v17
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 10, 1))))
	v21 = v19 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 26, 1))) = uint8(v21)
	goto L1
L1:
	;
	v23 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v23
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v29 == v23 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v117
	v120 = v109 - v29
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v120 + v121
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v124 - v120
	m.G0 = v13 + int32(16)
	return int32(0)
L3:
	;
	v109 = int32(0)
	v117 = v6
	goto L2
L4:
	;
	goto L5
L5:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if v33 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v109 = v29
	v117 = v6
	goto L2
L7:
	;
	goto L8
L8:
	;
	v40 = v29
	v45 = v6
	goto L9
L9:
	;
	v48 = v40 + int32(1)
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	switch v51 {
	case 0:
		v109 = v48
		v117 = v45
		goto L2
	case 1:
		v72 = v13 + int32(4)
		goto L15
	case 2:
		goto L16
	case 3:
		goto L18
	default:
		goto L17
	}
L10:
	;
	v109 = v107
	v117 = v106
	goto L2
L11:
	;
	if base.Ui32(v107) < base.Ui32(v29+v33) {
		v40 = v107
		v45 = v106
		goto L9
	} else {
		goto L28
	}
L12:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v106 = v102
	v107 = v40 + int32(5)
	goto L11
L13:
	;
	if base.Ui32((v51-int32(81))&int32(255)) <= base.Ui32(int32(39)) {
		v106 = v45
		v107 = v40 + int32(5)
		goto L11
	} else {
		goto L22
	}
L14:
	;
	v106 = v45
	v107 = v40 + int32(2)
	goto L11
L15:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v73
	goto L14
L16:
	;
	v72 = v13 + int32(12)
	goto L15
L17:
	;
	if v51 == int32(81) {
		goto L12
	} else {
		goto L19
	}
L18:
	;
	v72 = v13 + int32(8)
	goto L15
L19:
	;
	if base.Ui32((v51-int32(1))&int32(255)) < base.Ui32(int32(40)) {
		goto L14
	} else {
		goto L20
	}
L20:
	;
	if base.Ui32(int32(39)) < base.Ui32((v51-int32(41))&int32(255)) {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v106 = v45
	v107 = v40 + int32(3)
	goto L11
L22:
	;
	if base.Ui32((v51-int32(121))&int32(255)) <= base.Ui32(int32(39)) {
		v106 = v45
		v107 = v40 + int32(9)
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	if v94 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v106 = v45
	v107 = v100 + v48
	goto L11
L25:
	;
	v100 = v94 + int32(1)
	goto L24
L26:
	;
	goto L27
L27:
	;
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2, 2))))
	v100 = v97 + int32(3)
	goto L24
L28:
	;
	goto L10
}
func F__ZNK21Type_handler_long_ge035Item_func_signed_fix_length_and_decEP16Item_func_signed(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v25 int32
	_ = v25
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v19 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))))
		v20 = base.I64_extend_i32_u(v9+(v13^int32(1))) * v19
		if base.I32_wrap_i64(int64(base.Ui64(v20)>>(uint(int64(32))%64))) != 0 {
			v25 = int32(-1)
		} else {
			v25 = base.I32_wrap_i64(v20)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v25
		return int32(0)
	}
}
