package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN45Lex_exact_charset_extended_collation_attrs_st15merge_collationEP8Sql_usedRK24Charset_collation_map_stRK25Lex_extended_collation_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	switch v11 {
	case 0:
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v12
		v16 = F__ZN45Lex_exact_charset_extended_collation_attrs_st21merge_exact_collationERK19Lex_exact_collation(m, l0, v9+int32(12))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v26 = v16
			m.G0 = v9 + int32(16)
			return v26
		}
	case 1:
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v20
		v24 = F__ZN45Lex_exact_charset_extended_collation_attrs_st23merge_context_collationEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m, l0, l1, l2, v9+int32(8))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v26 = v24
			m.G0 = v9 + int32(16)
			return v26
		}
	default:
		v26 = int32(0)
		m.G0 = v9 + int32(16)
		return v26
	}
}
func F__ZN4Item17print_item_w_nameEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v9 int32
	_ = v9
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
	var v20 int32
	_ = v20
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 296, 4)))
	m.T0[v5].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		if v8 != 0 {
			v9 = m.G1
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
			v15 = F__ZN6String6appendEPKcm(m, l1, int32(8927209), int32(4))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
				v19 = F__Z17append_identifierP3THDP6StringPKcm(m, v12, l1, v17, v18)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			return
		}
	}
}
func F__ZN4Item17update_null_valueEv(m *base.Module, l0 int32) {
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
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 92, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 448, 4)))
		m.T0[v8].(func(*base.Module, int32, int32))(m, v5, l0)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN4Item19check_pushable_condEMS_FbPhES0_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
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
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int64
	_ = v53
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
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int64
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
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
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 248, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if v18 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))))
	v24 = v22 & int32(64575)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v24)
	goto L5
L4:
	;
	goto L5
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 112, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L7
	}
L6:
	;
	m.G0 = v12 + int32(32)
	return
L7:
	;
	if v28 == int32(11) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 872, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L1
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v169 = int32(1)
	v171 = l0 + v14>>(uint(v169)%32)
	if v14&v169 != 0 {
		goto L56
	} else {
		goto L57
	}
L11:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if v37 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 248, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L1
	} else {
		goto L41
	}
L13:
	;
	if v34 != int32(12) {
		goto L6
	} else {
		goto L39
	}
L14:
	;
	v111 = v36
	v112 = v4
	goto L13
L15:
	;
	goto L16
L16:
	;
	if v34 != int32(12) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v43 = v37
	v46 = v36
	v47 = v4
	goto L20
L18:
	;
	goto L19
L19:
	;
	v75 = v37
	v78 = v36
	v79 = v4
	goto L29
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v15
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v53
	F__ZN4Item19check_pushable_condEMS_FbPhES0_(m, v43, v12+int32(16), l2)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L22
	}
L21:
	;
	v111 = v72
	v112 = v71
	goto L13
L22:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 248, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v43)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	if v61 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 72, 2))))
	if v65&int32(960) == int32(64) {
		v122 = v46
		goto L12
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v71 = v47 + int32(1)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	if v73 != 0 {
		v43 = v73
		v46 = v72
		v47 = v71
		goto L20
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	goto L21
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v15
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v85
	F__ZN4Item19check_pushable_condEMS_FbPhES0_(m, v75, v12+int32(8), l2)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L1
	} else {
		goto L31
	}
L30:
	;
	v111 = v105
	v112 = v104
	goto L13
L31:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 248, 4)))
	v93 = m.T0[v92].(func(*base.Module, int32) int32)(m, v75)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L1
	} else {
		goto L33
	}
L32:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	if v106 != 0 {
		v75 = v106
		v78 = v105
		v79 = v104
		goto L29
	} else {
		goto L38
	}
L33:
	;
	if v93 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 72, 2))))
	if v97&int32(960) == int32(64) {
		v104 = v79
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v104 = v79 + int32(1)
	goto L32
L37:
	;
	goto L36
L38:
	;
	goto L30
L39:
	;
	if v112 != 0 {
		goto L6
	} else {
		goto L40
	}
L40:
	;
	v122 = v111
	goto L12
L41:
	;
	if v131 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))))
	v139 = v135&int32(64575) | int32(64)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v139)
	goto L44
L43:
	;
	goto L44
L44:
	;
	if v34 == int32(12) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v143 = l0 + int32(132)
	goto L47
L46:
	;
	v143 = v122
	goto L47
L47:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	if v145 == int32(0) {
		goto L6
	} else {
		goto L48
	}
L48:
	;
	v149 = v145
	v152 = v144
	goto L49
L49:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 248, 4)))
	v159 = m.T0[v158].(func(*base.Module, int32) int32)(m, v149)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L1
	} else {
		goto L51
	}
L50:
	;
	goto L6
L51:
	;
	if v159 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 72, 2))))
	v165 = v163 & int32(64575)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 72, 2))) = uint16(v165)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	if v168 != 0 {
		v149 = v168
		v152 = v167
		goto L49
	} else {
		goto L55
	}
L55:
	;
	goto L50
L56:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v15)), 0, 4)))
	v177 = v176
	goto L58
L57:
	;
	v177 = v15
	goto L58
L58:
	;
	v178 = m.T0[v177].(func(*base.Module, int32, int32) int32)(m, v171, l2)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L1
	} else {
		goto L59
	}
L59:
	;
	if v178 != 0 {
		goto L6
	} else {
		goto L60
	}
L60:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 248, 4)))
	v182 = m.T0[v181].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L1
	} else {
		goto L61
	}
L61:
	;
	if v182 != 0 {
		goto L6
	} else {
		goto L62
	}
L62:
	;
	v184 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))))
	v188 = v184&int32(64575) | int32(64)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v188)
	goto L6
}
func F__ZN4Item19field_table_or_nullEv(m *base.Module, l0 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 396, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				v17 = int32(0)
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
				v17 = v16
			}
			return v17
		}
	}
}
func F__ZN4Item19find_item_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 == l1)
}
func F__ZN4Item19vcol_subst_analyzerEPPh(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v29 int32
	_ = v29
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 112, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		switch v6 - int32(1) {
		case 0:
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 872, 4)))
			v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if int32(63) <= v16 {
					v20 = int32(63)
				} else {
					v20 = v16
				}
				return base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(v20))%64)&int64(101622) != int64(0))
			}
		default:
			v29 = int32(0)
			return v29
		case 10:
			v29 = int32(1)
			return v29
		}
	}
}
func F__ZN4Item25remove_ora_join_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v3 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
	v5 = v3 & int32(65279)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v5)
	return int32(0)
}
func F__ZN4Item31remove_immutable_flag_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v20 int32
	_ = v20
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 248, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			return int32(0)
		} else {
			v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))))
			if v9&int32(960) != int32(512) {
				return int32(0)
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 248, 4)))
				v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					if v16 != 0 {
					} else {
						v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))))
						v20 = v18 & int32(64575)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v20)
					}
					return int32(0)
				}
			}
		}
	}
}
func F__ZN4Item7compileEP3THDMS_FbPPhES3_MS_FPS_S1_S2_ES2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v11 = int32(1)
	v13 = l0 + v10>>(uint(v11)%32)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v10&v11 != 0 {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v14)), 0, 4)))
		v20 = v19
	} else {
		v20 = v14
	}
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v24 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, v13, l3)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		if v24 != 0 {
			v28 = int32(1)
			v30 = l0 + v21>>(uint(v28)%32)
			if v21&v28 != 0 {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v22)), 0, 4)))
				v36 = v35
			} else {
				v36 = v22
			}
			v37 = m.T0[v36].(func(*base.Module, int32, int32, int32) int32)(m, v30, l1, l5)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				v40 = v37
				return v40
			}
		} else {
			v40 = int32(0)
			return v40
		}
	}
}
func F__ZN4Item8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 92, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 600, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32, int32) int32)(m, v5, l0)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v11
		}
	}
}
func F__ZN4JOIN10reoptimizeEP4ItemyPNS_15Join_plan_stateE(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v54 int64
	_ = v54
	var v55 int64
	_ = v55
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v297 int32
	_ = v297
	var v298 int64
	_ = v298
	var v302 int64
	_ = v302
	var v303 int64
	_ = v303
	var v306 int64
	_ = v306
	var v308 int64
	_ = v308
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v329 int64
	_ = v329
	var v330 int32
	_ = v330
	var v331 int64
	_ = v331
	var v334 int64
	_ = v334
	var v343 int32
	_ = v343
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	v5 = int32(0)
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v5
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v28 = F__ZL19update_ref_and_keysP3THDP16st_dynamic_arrayP13st_join_tablejP4ItemyP13st_select_lexPP14SARGABLE_PARAM(m, v19, v13+int32(-60), v22, v23, l1, v24^int64(-1), v27, v15)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int32(0)
	} else {
		if v28 != 0 {
			F_delete_dynamic(m, v13+int32(-60))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v368 = int32(2)
				m.G0 = v15 - int32(-64)
				return v368
			}
		} else {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
			if v37 == int32(0) {
				F_delete_dynamic(m, v13+int32(-60))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					v368 = int32(1)
					m.G0 = v15 - int32(-64)
					return v368
				}
			} else {
				if l3 != 0 {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4))) = v46
					v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8)))
					v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
					base.Simd_p_fx319(m, l3, l0)
					v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8)))
					v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8))) = v55
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v54
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8))) = v49
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v48
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4))) = v45
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 8))) = v48
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 8))) = v49
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 8))) = v54
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					if v66 == int32(0) {
						v164 = int32(296)
					} else {
						v71 = int32(216)
						v75 = v5
						v76 = v5
						v80 = v5
						for {
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v86 = int32(208)
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v71-v86)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v75)), 0, 4))) = v88
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v71-v86)), 0, 4))) = int32(0)
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v71)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v76)), 0, 8))) = v100
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v71)), 0, 8))) = int64(0)
							v113 = v80 + int32(1)
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							if base.Ui32(v113) < base.Ui32(v114) {
								v71 = v71 + int32(824)
								v75 = v75 + int32(4)
								v76 = v76 + int32(8)
								v80 = v113
								continue
							} else {
								break
							}
							break
						}
						v148 = int32(296)
						v164 = v114*v148 + v148
					}
					if v164 != 0 {
						v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
						v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
						base.MemoryCopy(m, v165, v166, v164)
					} else {
					}
					v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v169 = int32(296)
					v172 = v168*v169 + v169
					if v172 != 0 {
						v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
						base.MemoryFill(m, v173, int32(0), v172)
					} else {
					}
					v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
					v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 244, 4)))
					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4)))
					if v178 == int32(0) {
					} else {
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
						v183 = v181
						v187 = v177
						v188 = v178
						for {
							v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 108, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4))) = v194
							v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 4)))
							if v199 != 0 {
								v183 = v183 + int32(4)
								v187 = v198
								v188 = v199
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					if v116 == int32(0) {
					} else {
						v121 = int32(216)
						v125 = v5
						for {
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v121-int32(208))), 0, 4))) = int32(0)
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v121)), 0, 8))) = int64(0)
							v145 = v125 + int32(1)
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							if base.Ui32(v145) < base.Ui32(v146) {
								v121 = v121 + int32(824)
								v125 = v145
								continue
							} else {
								break
							}
							break
						}
					}
				}
				v213 = l0 + int32(616)
				v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
				if v214 != 0 {
					v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
					v234 = l3 + int32(4)
					v236 = l0 + int32(620)
					if l3 != 0 {
						v237 = v234
					} else {
						v237 = v236
					}
					v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
					v240 = F_allocate_dynamic(m, v213, v232+v238)
					mBase = m.M
					v241 = m.ExcPending
					if v241 != 0 {
						return int32(0)
					} else {
						if l3 == int32(0) {
						} else {
							v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = v244
							if v244 == int32(0) {
							} else {
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
								v249 = v248 * v244
								if v249 == int32(0) {
								} else {
									v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
									v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									base.MemoryCopy(m, v252, v253, v249)
								}
							}
						}
						v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
						v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
						v258 = v256 * v257
						if v258 != 0 {
							v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
							v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
							v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4)))
							v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
							base.MemoryCopy(m, v259+v260*v261, v264, v258)
						} else {
						}
						v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4)))
						v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4))) = v266 + v267
						F_delete_dynamic(m, v13+int32(-60))
						mBase = m.M
						v273 = m.ExcPending
						if v273 != 0 {
							return int32(0)
						} else {
							v274 = int32(2)
							v277 = F__Z22sort_and_filter_keyuseP4JOINP16st_dynamic_arraybb(m, l0, v213, int32(1), int32(0))
							mBase = m.M
							v278 = m.ExcPending
							if v278 != 0 {
								return int32(0)
							} else {
								if v277 != 0 {
									v368 = v274
									m.G0 = v15 - int32(-64)
									return v368
								} else {
									v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
									if v279 != 0 {
										v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
										v285 = v280
										for {
											v297 = v285 + int32(32)
											v298 = int64(-1)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 8))) = v298
											v302 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+int32(8))), 0, 8)))
											v303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
											v306 = v302 & (v303 ^ v298)
											v308 = v306 & int64(-4611686018427387905)
											if v308 == int64(0) {
											} else {
												if base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v308)>>(uint(int64(32))%64))))+base.I32_popcnt(base.I32_wrap_i64(v306)) != int32(1) {
												} else {
													v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
													v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+base.I32_wrap_i64(base.I64_ctz(v308))<<(uint(int32(2))%32))), 0, 4)))
													if v326 == int32(0) {
													} else {
														v329 = int64(100)
														v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 4, 4)))
														v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 192, 8)))
														if base.Ui64(v331) <= base.Ui64(v329) {
															v334 = v329
														} else {
															v334 = v331
														}
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 8))) = v334
													}
												}
											}
											if v302 == int64(4611686018427387904) {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 8))) = int64(1)
											} else {
											}
											v343 = v285 + int32(56)
											if base.Ui32(v343) < base.Ui32(v280+v279*int32(56)) {
												v285 = v343
												continue
											} else {
												break
											}
											break
										}
									} else {
									}
									v357 = F__Z23optimize_semijoin_nestsP4JOINy(m, l0, l2)
									mBase = m.M
									v358 = m.ExcPending
									if v358 != 0 {
										return int32(0)
									} else {
										if v357 != 0 {
											v368 = v274
											m.G0 = v15 - int32(-64)
											return v368
										} else {
											v360 = int32(0)
											v362 = F__Z11choose_planP4JOINyP10TABLE_LIST(m, l0, l2, v360)
											mBase = m.M
											v363 = m.ExcPending
											if v363 != 0 {
												return int32(0)
											} else {
												if v362 != 0 {
													v364 = int32(2)
												} else {
													v364 = v360
												}
												v368 = v364
												m.G0 = v15 - int32(-64)
												return v368
											}
										}
									}
								}
							}
						}
					}
				} else {
					v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
					v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 20, 4)))
					v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 32, 4)))
					v223 = F_init_dynamic_array2(m, v217, v213, int32(56), int32(0), int32(20), int32(64), int32(65536))
					mBase = m.M
					v224 = m.ExcPending
					if v224 != 0 {
						return int32(0)
					} else {
						if v223 == int32(0) {
							v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
							v234 = l3 + int32(4)
							v236 = l0 + int32(620)
							if l3 != 0 {
								v237 = v234
							} else {
								v237 = v236
							}
							v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
							v240 = F_allocate_dynamic(m, v213, v232+v238)
							mBase = m.M
							v241 = m.ExcPending
							if v241 != 0 {
								return int32(0)
							} else {
								if l3 == int32(0) {
								} else {
									v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = v244
									if v244 == int32(0) {
									} else {
										v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
										v249 = v248 * v244
										if v249 == int32(0) {
										} else {
											v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
											v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											base.MemoryCopy(m, v252, v253, v249)
										}
									}
								}
								v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
								v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
								v258 = v256 * v257
								if v258 != 0 {
									v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
									v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
									v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4)))
									v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
									base.MemoryCopy(m, v259+v260*v261, v264, v258)
								} else {
								}
								v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4)))
								v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4))) = v266 + v267
								F_delete_dynamic(m, v13+int32(-60))
								mBase = m.M
								v273 = m.ExcPending
								if v273 != 0 {
									return int32(0)
								} else {
									v274 = int32(2)
									v277 = F__Z22sort_and_filter_keyuseP4JOINP16st_dynamic_arraybb(m, l0, v213, int32(1), int32(0))
									mBase = m.M
									v278 = m.ExcPending
									if v278 != 0 {
										return int32(0)
									} else {
										if v277 != 0 {
											v368 = v274
											m.G0 = v15 - int32(-64)
											return v368
										} else {
											v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
											if v279 != 0 {
												v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
												v285 = v280
												for {
													v297 = v285 + int32(32)
													v298 = int64(-1)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 8))) = v298
													v302 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+int32(8))), 0, 8)))
													v303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
													v306 = v302 & (v303 ^ v298)
													v308 = v306 & int64(-4611686018427387905)
													if v308 == int64(0) {
													} else {
														if base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v308)>>(uint(int64(32))%64))))+base.I32_popcnt(base.I32_wrap_i64(v306)) != int32(1) {
														} else {
															v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
															v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+base.I32_wrap_i64(base.I64_ctz(v308))<<(uint(int32(2))%32))), 0, 4)))
															if v326 == int32(0) {
															} else {
																v329 = int64(100)
																v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 4, 4)))
																v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 192, 8)))
																if base.Ui64(v331) <= base.Ui64(v329) {
																	v334 = v329
																} else {
																	v334 = v331
																}
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 8))) = v334
															}
														}
													}
													if v302 == int64(4611686018427387904) {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 8))) = int64(1)
													} else {
													}
													v343 = v285 + int32(56)
													if base.Ui32(v343) < base.Ui32(v280+v279*int32(56)) {
														v285 = v343
														continue
													} else {
														break
													}
													break
												}
											} else {
											}
											v357 = F__Z23optimize_semijoin_nestsP4JOINy(m, l0, l2)
											mBase = m.M
											v358 = m.ExcPending
											if v358 != 0 {
												return int32(0)
											} else {
												if v357 != 0 {
													v368 = v274
													m.G0 = v15 - int32(-64)
													return v368
												} else {
													v360 = int32(0)
													v362 = F__Z11choose_planP4JOINyP10TABLE_LIST(m, l0, l2, v360)
													mBase = m.M
													v363 = m.ExcPending
													if v363 != 0 {
														return int32(0)
													} else {
														if v362 != 0 {
															v364 = int32(2)
														} else {
															v364 = v360
														}
														v368 = v364
														m.G0 = v15 - int32(-64)
														return v368
													}
												}
											}
										}
									}
								}
							}
						} else {
							F_delete_dynamic(m, v13+int32(-60))
							mBase = m.M
							v230 = m.ExcPending
							if v230 != 0 {
								return int32(0)
							} else {
								v368 = int32(2)
								m.G0 = v15 - int32(-64)
								return v368
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN4JOIN13change_resultEP13select_resultS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v22 int32
	_ = v22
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
	if l2 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4)))
		if l2 != v4 {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
			v28 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, v4, l1)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				v30 = v28
				return v30
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4))) = l1
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
			v14 = m.T0[v13].(func(*base.Module, int32, int32, int32) int32)(m, l1, v9, v11)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if v14 != 0 {
					v30 = int32(1)
					return v30
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4)))
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
					v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, v18, l0)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						return base.B2i32(v21 != int32(0))
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4))) = l1
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32, int32, int32) int32)(m, l1, v9, v11)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v14 != 0 {
				v30 = int32(1)
				return v30
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
				v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, v18, l0)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					return base.B2i32(v21 != int32(0))
				}
			}
		}
	}
}
func F__ZN4JOIN19shrink_join_buffersEP13st_join_tableyy(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v74 int64
	_ = v74
	var v75 int64
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v114 int64
	_ = v114
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v135 int32
	_ = v135
	v5 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v11 == v5 {
		v25 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l1 != v25 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(v15) <= base.Ui32(v14) {
		v25 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = v11 + v14*int32(824)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 4)))
	if v20 == int32(0) {
		v25 = v19
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v25 = v23
	goto L1
L5:
	;
	return v135
L6:
	;
	v30 = l2
	v31 = l3
	v33 = v25
	goto L9
L7:
	;
	v114 = l3
	goto L8
L8:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 648, 4)))
	v123 = F__ZN10JOIN_CACHE24get_min_join_buffer_sizeEv(m, v122)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L14
	} else {
		goto L41
	}
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 648, 4)))
	if v38 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v114 = v75
	goto L8
L11:
	;
	v39 = int32(1)
	v40 = F__ZN10JOIN_CACHE24get_min_join_buffer_sizeEv(m, v38)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v74 = v30
	v75 = v31
	goto L13
L13:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 4)))
	if v80 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L14:
	;
	return int32(0)
L15:
	;
	if base.Ui64(v31) < base.Ui64(base.I64_extend_i32_u(v40)) {
		v135 = v39
		goto L5
	} else {
		goto L16
	}
L16:
	;
	if base.Ui64(v31) <= base.Ui64(v30) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 96, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 92, 4)))
	v54 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v48), base.F64_convert_i64_u(v30)), base.F64_convert_i64_u(v31)))
	if base.Ui32(v54) < base.Ui32(v47) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v65 = int32(0)
	goto L19
L19:
	;
	if v65 != 0 {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	v56 = v47
	goto L22
L21:
	;
	v56 = v54
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 92, 4))) = v56
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v38)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L14
	} else {
		goto L23
	}
L23:
	;
	v65 = v60
	goto L19
L24:
	;
	F__ZL18revise_cache_usageP13st_join_table(m, v33)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L14
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v70 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 92, 4))))
	if base.Ui64(v31) < base.Ui64(v70) {
		v135 = v39
		goto L5
	} else {
		goto L28
	}
L27:
	;
	return int32(1)
L28:
	;
	v74 = v30 - v70
	v75 = v31 - v70
	goto L13
L29:
	;
	if v109 != l1 {
		v30 = v74
		v31 = v75
		v33 = v109
		goto L9
	} else {
		goto L40
	}
L30:
	;
	v87 = int32(0)
	v89 = v86 + int32(824)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
	if v93 != 0 {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	v86 = v33
	goto L30
L32:
	;
	goto L33
L33:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 1))))
	if v83 != 0 {
		v86 = v80
		goto L30
	} else {
		goto L34
	}
L34:
	;
	v109 = v33 + int32(824)
	goto L29
L35:
	;
	v94 = v91
	goto L37
L36:
	;
	v94 = v87
	goto L37
L37:
	;
	v95 = int32(824)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(v90+v94*v95+v98*v95) <= base.Ui32(v89) {
		v109 = v87
		goto L29
	} else {
		goto L38
	}
L38:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 896, 4)))
	if v103 == int32(0) {
		v109 = v89
		goto L29
	} else {
		goto L39
	}
L39:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v109 = v106
	goto L29
L40:
	;
	goto L10
L41:
	;
	if base.Ui64(v114) < base.Ui64(base.I64_extend_i32_u(v123)) {
		v135 = int32(1)
		goto L5
	} else {
		goto L42
	}
L42:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 92, 4))) = uint32(v114)
	v135 = int32(0)
	goto L5
}
func F__ZN4JOIN27get_partial_cost_and_fanoutEiyPdS0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 float64
	_ = v6
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v144 float64
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 float64
	_ = v152
	var v153 int32
	_ = v153
	var v156 float64
	_ = v156
	var v158 float64
	_ = v158
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 float64
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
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
	var v183 int32
	_ = v183
	var v185 float64
	_ = v185
	var v187 float64
	_ = v187
	var v188 float64
	_ = v188
	var v191 int64
	_ = v191
	var v195 float64
	_ = v195
	var v197 float64
	_ = v197
	var v199 float64
	_ = v199
	var v200 float64
	_ = v200
	var v202 float64
	_ = v202
	var v206 float64
	_ = v206
	var v207 int32
	_ = v207
	var v213 float64
	_ = v213
	var v214 float64
	_ = v214
	var v215 float64
	_ = v215
	var v216 float64
	_ = v216
	var v220 int32
	_ = v220
	var v221 float64
	_ = v221
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 float64
	_ = v240
	var v248 float64
	_ = v248
	var v254 float64
	_ = v254
	v6 = float64(0)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v18 == v19 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v254
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v248
	return
L2:
	;
	v248 = float64(1)
	v254 = v6
	goto L1
L3:
	;
	goto L4
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v26 = v23 + v18*int32(824)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4)))
	if v27 == int32(0) {
		v32 = v26
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 64, 4)))
	v144 = float64(1)
	v147 = int32(61)
	v148 = v121
	v152 = v144
	v153 = v18
	v156 = v144
	v158 = v6
	goto L27
L6:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v109 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L7:
	;
	if l1 == v18 {
		v80 = v32
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v30 != 0 {
		v32 = v30
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v99 = int32(0)
	goto L6
L10:
	;
	if v18 != v22 {
		v99 = v80
		goto L6
	} else {
		goto L22
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v43 = l1 - v18
	v46 = v32
	goto L12
L12:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 68, 1))))
	if v56 == int32(1) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v80 = v67
	goto L10
L14:
	;
	if v67 == int32(0) {
		v80 = v46
		goto L10
	} else {
		goto L20
	}
L15:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 64, 4)))
	v67 = v59
	goto L14
L16:
	;
	goto L17
L17:
	;
	v61 = v46 + int32(824)
	if v61 == v35+v22*int32(824) {
		v80 = v46
		goto L10
	} else {
		goto L18
	}
L18:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 896, 4)))
	if v63 == int32(0) {
		v67 = v61
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v67 = v66
	goto L14
L20:
	;
	v72 = v43 - int32(1)
	if v72 != 0 {
		v43 = v72
		v46 = v67
		goto L12
	} else {
		goto L21
	}
L21:
	;
	goto L13
L22:
	;
	v121 = int32(0)
	v127 = v80
	goto L5
L23:
	;
	v121 = int32(0)
	v127 = v99
	goto L5
L24:
	;
	goto L25
L25:
	;
	v115 = v109 + v18*int32(824)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 72, 4)))
	if v116 == int32(0) {
		v121 = v115
		v127 = v99
		goto L5
	} else {
		goto L26
	}
L26:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v121 = v119
	v127 = v99
	goto L5
L27:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 788, 4)))
	if v164 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 792, 4)))
	v168 = v153 + v166
	v169 = float64(1)
	goto L31
L30:
	;
	v168 = v147
	v169 = v156
	goto L31
L31:
	;
	v171 = base.B2i32(v141 != int32(0)) & base.B2i32(v148 == v141)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	if v172 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v171 != 0 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v183 = v172 + int32(440)
	goto L32
L34:
	;
	goto L35
L35:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 72, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 144, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 604, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 600, 4)))
	v183 = v180 + int32(16)
	goto L32
L36:
	;
	v185 = float64(1)
	goto L38
L37:
	;
	v185 = v152
	goto L38
L38:
	;
	if v171 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v187 = float64(0)
	goto L41
L40:
	;
	v187 = v158
	goto L41
L41:
	;
	v188 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 272, 8)))
	if base.F64_eq(v188, float64(0)) != 0 {
		v214 = v185
		v215 = v169
		v216 = v187
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v220 = base.B2i32(v168 == v153)
	if v168 == v153 {
		goto L55
	} else {
		goto L56
	}
L43:
	;
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 8)))
	if v191 == int64(0) {
		v214 = v185
		v215 = v169
		v216 = v187
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v195 = float64(1.7976931348623153e+308)
	v197 = base.F64_div(v195, v188)
	if base.F64_gt(v197, v185) != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v199 = base.F64_mul(v185, v188)
	goto L47
L46:
	;
	v199 = v195
	goto L47
L47:
	;
	v200 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 256, 8)))
	v202 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v202, v200), v187) != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v206 = base.F64_add(v187, v200)
	goto L50
L49:
	;
	v206 = v202
	goto L50
L50:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 668, 4)))
	if v207 == int32(0) {
		v214 = v199
		v215 = v169
		v216 = v206
		goto L42
	} else {
		goto L51
	}
L51:
	;
	if base.F64_lt(v169, v197) != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v213 = base.F64_mul(v169, v188)
	goto L54
L53:
	;
	v213 = float64(1.7976931348623153e+308)
	goto L54
L54:
	;
	v214 = v199
	v215 = v213
	v216 = v206
	goto L42
L55:
	;
	v221 = base.F64_div(v214, v215)
	goto L57
L56:
	;
	v221 = v214
	goto L57
L57:
	;
	if v148 == v127 {
		v248 = v221
		v254 = v216
		goto L1
	} else {
		goto L58
	}
L58:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 68, 1))))
	if v223 == int32(1) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	if v168 == v153 {
		goto L65
	} else {
		goto L66
	}
L60:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 64, 4)))
	v236 = v226
	goto L59
L61:
	;
	goto L62
L62:
	;
	v229 = v148 + int32(824)
	if v137+v22*int32(824) == v229 {
		v236 = int32(0)
		goto L59
	} else {
		goto L63
	}
L63:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 896, 4)))
	if v231 == int32(0) {
		v236 = v229
		goto L59
	} else {
		goto L64
	}
L64:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	v236 = v234
	goto L59
L65:
	;
	v238 = int32(61)
	goto L67
L66:
	;
	v238 = v168
	goto L67
L67:
	;
	if v168 == v153 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v240 = float64(1)
	goto L70
L69:
	;
	v240 = v215
	goto L70
L70:
	;
	v147 = v238
	v148 = v236
	v152 = v221
	v153 = v153 + int32(1)
	v156 = v240
	v158 = v216
	goto L27
}
func F__ZN4Sec617make_from_decimalEPK10my_decimalPm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v27 int32
	_ = v27
	var v31 int64
	_ = v31
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v99 int32
	_ = v99
	var v103 int64
	_ = v103
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v10 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(base.B2i32(v99 != int32(0)))
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(base.B2i32(base.Ui64(int64(9223372036854775806)) < base.Ui64(v103)))
	return
L2:
	;
	v43 = int32(0)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v45 != 0 {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v38
	v40 = v35
	goto L2
L4:
	;
	v35 = int32(-1)
	v38 = int64(0)
	goto L3
L5:
	;
	goto L6
L6:
	;
	v18 = base.I32_div_s(v10-int32(1), int32(9))
	v20 = v18 << (uint(int32(2)) % 32)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v23 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v21)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v23
	if v10 < int32(10) {
		v40 = v18
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v31 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v20-int32(4))), 0, 4))))
	v35 = v18
	v38 = v31*int64(1000000000) + v23
	goto L3
L8:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v40<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	v54 = base.I32_div_s(v52, int32(1000))
	v55 = v54
	goto L10
L9:
	;
	v55 = v43
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4))) = v55
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v57 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v40<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	v66 = base.I32_rem_s(v64, int32(1000))
	v67 = v66
	goto L13
L12:
	;
	v67 = v43
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v67
	if v40 < int32(2) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	goto L1
L15:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v78 = v73
	v79 = v40 - int32(1)
	goto L16
L16:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	if v82 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(9223372036854775807)
	goto L14
L18:
	;
	v88 = v79 - int32(1)
	if v88 != 0 {
		v78 = v78 + int32(4)
		v79 = v88
		goto L16
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	goto L17
L21:
	;
	goto L14
}
func F__ZN4TimeC2EPiPK13st_mysql_timel(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v156, v156__h uint64
	_, _ = v156, v156__h
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v188 int64
	_ = v188
	var v189 int64
	_ = v189
	var v190 int64
	_ = v190
	var v191 int64
	_ = v191
	var v196 int64
	_ = v196
	var v202 int64
	_ = v202
	var v204 int64
	_ = v204
	var v205 int32
	_ = v205
	var v211 int64
	_ = v211
	var v212 int64
	_ = v212
	var v215 int64
	_ = v215
	var v217 int64
	_ = v217
	var v219 int64
	_ = v219
	var v222 int64
	_ = v222
	var v224 int64
	_ = v224
	var v227 int64
	_ = v227
	var v229 int64
	_ = v229
	var v233 int64
	_ = v233
	var v236 int64
	_ = v236
	var v239 int32
	_ = v239
	var v242 int64
	_ = v242
	var v245 int32
	_ = v245
	var v248 int64
	_ = v248
	var v251 int32
	_ = v251
	var v264, v264__h uint64
	_, _ = v264, v264__h
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334, v334__h uint64
	_, _ = v334, v334__h
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366, v366__h uint64
	_, _ = v366, v366__h
	var v370, v370__h uint64
	_, _ = v370, v370__h
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414, v414__h uint64
	_, _ = v414, v414__h
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	switch v6 + int32(2) {
	case 0, 1:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(2)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
		return l0
	case 2, 3:
		if l3 == int32(0) {
			v16 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v16
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v16
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v26
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v28
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v30
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v32
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			if v34|v35 != 0 {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v37 | int32(16)
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v41*int32(24) + v26
			}
			v47 = int32(0)
			v51 = int32(1)
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if base.Ui32(int32(59)) < base.Ui32(v53) {
				v93 = v51
				v95 = v51
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v96 | v93
				v101 = v95
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if base.Ui32(int32(59)) < base.Ui32(v57) {
					v93 = v51
					v95 = int32(1)
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v96 | v93
					v101 = v95
				} else {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v68 = v64 + v65*int32(24)
					if base.Ui32(int32(839)) <= base.Ui32(v68) {
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 24, 16019728, 4)))
						v85 = v73
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v85
						v87, v87__h = 0x34600000000, 0x3b0000003b
						base.Simd_p_v128_store(m, l0, int32(8), v87, v87__h)
						v93 = int32(2)
						v95 = int32(0)
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v96 | v93
						v101 = v95
					} else {
						if v57 != int32(59) {
							v101 = v47
						} else {
							if v53 != int32(59) {
								v101 = v47
							} else {
								if v68 != int32(838) {
									v101 = v47
								} else {
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 24, 16019728, 4)))
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									if base.Ui32(v83) <= base.Ui32(v82) {
										v101 = v47
									} else {
										v85 = v82
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v85
										v87, v87__h = 0x34600000000, 0x3b0000003b
										base.Simd_p_v128_store(m, l0, int32(8), v87, v87__h)
										v93 = int32(2)
										v95 = int32(0)
										v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v96 | v93
										v101 = v95
									}
								}
							}
						}
					}
				}
			}
			if v101 == int32(0) {
				return l0
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
				return l0
			}
		} else {
			v108 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v108
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			if v110|v111 == v108 {
				v152 = int32(0)
			} else {
				v119 = int32(31)
				v124 = v110*int32(365) + v111*v119 + v112 - v119
				if base.Ui32(v111) <= base.Ui32(int32(2)) {
					v136 = v110 - int32(1)
					v137 = v124
				} else {
					v134 = base.I32_div_s(v111<<(uint(int32(2))%32)+int32(23), int32(-10))
					v136 = v110
					v137 = v124 + v134
				}
				v139 = base.I32_div_s(v136, int32(4))
				v142 = base.I32_div_s(v136, int32(100))
				v143 = int32(3)
				v148 = base.I32_div_s(v142*v143+v143, int32(-4))
				v152 = v139 + v137 + v148
			}
			if v152 == int32(0) {
				v156, v156__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(16), v156, v156__h)
				base.Simd_p_v128_store(m, l0, int32(0), v156, v156__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(2)
				v163 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v163)
				v285 = int32(12)
				v287 = int32(839)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v285)), 0, 4))) = v287
			} else {
				v165 = v152 - l3
				if int32(0) <= v165 {
					v168 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v168
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v168)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v174
					v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v176
					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
					v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v174 + v165*int32(24)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v180
					v285 = int32(32)
					v287 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v285)), 0, 4))) = v287
				} else {
					v188 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))))
					v189 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))))
					v190 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))))
					v191 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))))
					v196 = int64(60)
					v202 = int64(1000000)
					v204 = v188 + (v189+(v190+(v191+base.I64_extend_i32_s(v165)*int64(24))*v196)*v196)*v202
					v205 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v205
					v211 = int64(63)
					v212 = int64(base.Ui64(v204) >> (uint(v211) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v212)
					v215 = v204 >> (uint(v211) % 64)
					v217 = v204 ^ v215 - v215
					v219 = base.I64_div_u_s(v217, int64(35942400000000))
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = uint32(v219)
					v222 = base.I64_div_u_s(v217, v202)
					v224 = base.I64_rem_u_s(v222, v196)
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = uint32(v224)
					v227 = base.I64_div_u_s(v217, int64(60000000))
					v229 = base.I64_rem_u_s(v227, v196)
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = uint32(v229)
					v233 = v217 - v222*v202
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = uint32(v233)
					v236 = base.I64_div_u_s(v217, int64(3600000000))
					v239 = base.I32_rem_u_s(base.I32_wrap_i64(v236), int32(24))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v239
					v242 = base.I64_div_u_s(v217, int64(86400000000))
					v245 = base.I32_wrap_i64(v242) & int32(31)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v245
					v248 = base.I64_div_u_s(v217, int64(2764800000000))
					v251 = base.I32_rem_u_s(base.I32_wrap_i64(v248), int32(13))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
					switch v205 {
					case 0:
						v264, v264__h = 0x0, 0x0
						base.Simd_p_v128_store(m, l0+int32(12), int32(0), v264, v264__h)
					default:
					case 2:
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = (v251<<(uint(int32(5))%32)|v245)*int32(24) + v239
					}
					v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v267 == int32(0) {
						v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v270 == int32(0) {
						} else {
							v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v273 | int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
							v285 = int32(12)
							v287 = int32(839)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v285)), 0, 4))) = v287
						}
					} else {
						v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v273 | int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
						v285 = int32(12)
						v287 = int32(839)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v285)), 0, 4))) = v287
					}
				}
			}
			v294 = int32(0)
			v298 = int32(1)
			v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if base.Ui32(int32(59)) < base.Ui32(v300) {
				v340 = v298
				v342 = v298
				v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v343 | v340
				v348 = v342
			} else {
				v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if base.Ui32(int32(59)) < base.Ui32(v304) {
					v340 = v298
					v342 = int32(1)
					v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v343 | v340
					v348 = v342
				} else {
					v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v315 = v311 + v312*int32(24)
					if base.Ui32(int32(839)) <= base.Ui32(v315) {
						v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 24, 16019728, 4)))
						v332 = v320
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v332
						v334, v334__h = 0x34600000000, 0x3b0000003b
						base.Simd_p_v128_store(m, l0, int32(8), v334, v334__h)
						v340 = int32(2)
						v342 = int32(0)
						v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v343 | v340
						v348 = v342
					} else {
						if v304 != int32(59) {
							v348 = v294
						} else {
							if v300 != int32(59) {
								v348 = v294
							} else {
								if v315 != int32(838) {
									v348 = v294
								} else {
									v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 24, 16019728, 4)))
									v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									if base.Ui32(v330) <= base.Ui32(v329) {
										v348 = v294
									} else {
										v332 = v329
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v332
										v334, v334__h = 0x34600000000, 0x3b0000003b
										base.Simd_p_v128_store(m, l0, int32(8), v334, v334__h)
										v340 = int32(2)
										v342 = int32(0)
										v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v343 | v340
										v348 = v342
									}
								}
							}
						}
					}
				}
			}
			if v348 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
			} else {
			}
			return l0
		}
	case 4:
		v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		if v353 == int32(0) {
			v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			if v356 == int32(0) {
				v361 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v361
				v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v363
				v365 = int32(16)
				base.Simd_p_fx42(m, l2, l0)
				v378 = int32(1)
				v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if base.Ui32(int32(59)) < base.Ui32(v380) {
					v420 = v378
					v422 = v378
					v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v423 | v420
					v428 = v422
				} else {
					v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if base.Ui32(int32(59)) < base.Ui32(v384) {
						v420 = v378
						v422 = int32(1)
						v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v423 | v420
						v428 = v422
					} else {
						v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v395 = v391 + v392*int32(24)
						if base.Ui32(int32(839)) <= base.Ui32(v395) {
							v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 24, 16019728, 4)))
							v412 = v400
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v412
							v414, v414__h = 0x34600000000, 0x3b0000003b
							base.Simd_p_v128_store(m, l0, int32(8), v414, v414__h)
							v420 = int32(2)
							v422 = int32(0)
							v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v423 | v420
							v428 = v422
						} else {
							if v384 != int32(59) {
								v428 = v361
							} else {
								if v380 != int32(59) {
									v428 = v361
								} else {
									if v395 != int32(838) {
										v428 = v361
									} else {
										v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 24, 16019728, 4)))
										v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										if base.Ui32(v410) <= base.Ui32(v409) {
											v428 = v361
										} else {
											v412 = v409
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v412
											v414, v414__h = 0x34600000000, 0x3b0000003b
											base.Simd_p_v128_store(m, l0, int32(8), v414, v414__h)
											v420 = int32(2)
											v422 = int32(0)
											v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v423 | v420
											v428 = v422
										}
									}
								}
							}
						}
					}
				}
				if v428 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
		}
		return l0
	default:
		return l0
	}
}
func F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int64
	_ = v311
	var v312 int64
	_ = v312
	var v314 int64
	_ = v314
	var v316 int64
	_ = v316
	var v319 int64
	_ = v319
	var v321 int64
	_ = v321
	var v323 int64
	_ = v323
	var v325 int64
	_ = v325
	var v346 int64
	_ = v346
	var v347 int64
	_ = v347
	var v382 int64
	_ = v382
	var v384 int64
	_ = v384
	var v419 int64
	_ = v419
	var v420 int64
	_ = v420
	var v455 int64
	_ = v455
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	v4 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 1))))
	if base.Ui32((v12-int32(1))&int32(255)) <= base.Ui32(int32(94)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 1))))
	v22 = base.B2i32(v19 < int32(0))
	goto L3
L2:
	;
	v22 = v4
	goto L3
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 6, 1))))
	if base.Ui32(int32(94)) < base.Ui32((v24-int32(1))&int32(255)) {
		v205 = v4
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v464
L5:
	;
	v207 = v22 ^ int32(1)
	if v205 != 0 {
		goto L57
	} else {
		goto L58
	}
L6:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 1))))
	v34 = int32(0)
	v35 = base.B2i32(v31<<(uint(int32(24))%32) < v34)
	if v22&v35 == v34 {
		v205 = v35
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765728, 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765736, 0, 4)))
	v45 = int32(0)
	if v44 == v45 {
		v69 = v45
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v69 != 0 {
		v464 = v69
		goto L4
	} else {
		goto L17
	}
L9:
	;
	goto L8
L10:
	;
	v50 = v11 + v40
	v51 = v40 + v23
	v52 = v44
	goto L11
L11:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if v56 == v57 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v69 = v56 - v57
	goto L9
L13:
	;
	v59 = int32(1)
	v64 = v52 - v59
	if v64 != 0 {
		v50 = v50 + v59
		v51 = v51 + v59
		v52 = v64
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	goto L12
L16:
	;
	v69 = v45
	goto L9
L17:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765716, 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765724, 0, 4)))
	v78 = int32(0)
	if v77 == v78 {
		v102 = v78
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v102 != 0 {
		v464 = v102
		goto L4
	} else {
		goto L27
	}
L19:
	;
	goto L18
L20:
	;
	v83 = v11 + v73
	v84 = v73 + v23
	v85 = v77
	goto L21
L21:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v89 == v90 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v102 = v89 - v90
	goto L19
L23:
	;
	v92 = int32(1)
	v97 = v85 - v92
	if v97 != 0 {
		v83 = v83 + v92
		v84 = v84 + v92
		v85 = v97
		goto L21
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	goto L22
L26:
	;
	v102 = v78
	goto L19
L27:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765704, 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765712, 0, 4)))
	v111 = int32(0)
	if v110 == v111 {
		v135 = v111
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v135 != 0 {
		v464 = v135
		goto L4
	} else {
		goto L37
	}
L29:
	;
	goto L28
L30:
	;
	v116 = v11 + v106
	v117 = v106 + v23
	v118 = v110
	goto L31
L31:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	if v122 == v123 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v135 = v122 - v123
	goto L29
L33:
	;
	v125 = int32(1)
	v130 = v118 - v125
	if v130 != 0 {
		v116 = v116 + v125
		v117 = v117 + v125
		v118 = v130
		goto L31
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	goto L32
L36:
	;
	v135 = v111
	goto L29
L37:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765692, 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765700, 0, 4)))
	v144 = int32(0)
	if v143 == v144 {
		v168 = v144
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if v168 != 0 {
		v464 = v168
		goto L4
	} else {
		goto L47
	}
L39:
	;
	goto L38
L40:
	;
	v149 = v11 + v139
	v150 = v139 + v23
	v151 = v143
	goto L41
L41:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	if v155 == v156 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v168 = v155 - v156
	goto L39
L43:
	;
	v158 = int32(1)
	v163 = v151 - v158
	if v163 != 0 {
		v149 = v149 + v158
		v150 = v150 + v158
		v151 = v163
		goto L41
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	v168 = v144
	goto L39
L47:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765680, 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765688, 0, 4)))
	v177 = int32(0)
	if v176 == v177 {
		v201 = v177
		goto L49
	} else {
		goto L50
	}
L48:
	;
	return v201
L49:
	;
	goto L48
L50:
	;
	v182 = v11 + v172
	v183 = v172 + v23
	v184 = v176
	goto L51
L51:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	if v188 == v189 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v201 = v188 - v189
	goto L49
L53:
	;
	v191 = int32(1)
	v196 = v184 - v191
	if v196 != 0 {
		v182 = v182 + v191
		v183 = v183 + v191
		v184 = v196
		goto L51
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	goto L52
L56:
	;
	v201 = v177
	goto L49
L57:
	;
	if v207&v205 != 0 {
		goto L66
	} else {
		goto L67
	}
L58:
	;
	if v207 != 0 {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765728, 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765732, 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765736, 0, 4)))
	v219 = F_memcmp(m, v209+v211, v213+v215, v218)
	mBase = m.M
	if v219 != 0 {
		v256 = v219
		goto L61
	} else {
		goto L62
	}
L60:
	;
	return v256
L61:
	;
	goto L60
L62:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765716, 0, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765720, 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765724, 0, 4)))
	v228 = F_memcmp(m, v209+v221, v213+v224, v227)
	mBase = m.M
	if v228 != 0 {
		v256 = v228
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765704, 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765708, 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765712, 0, 4)))
	v237 = F_memcmp(m, v209+v230, v213+v233, v236)
	mBase = m.M
	if v237 != 0 {
		v256 = v237
		goto L61
	} else {
		goto L64
	}
L64:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765692, 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765696, 0, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765700, 0, 4)))
	v246 = F_memcmp(m, v209+v239, v213+v242, v245)
	mBase = m.M
	if v246 != 0 {
		v256 = v246
		goto L61
	} else {
		goto L65
	}
L65:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765680, 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765684, 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765688, 0, 4)))
	v255 = F_memcmp(m, v209+v248, v213+v251, v254)
	mBase = m.M
	v256 = v255
	goto L61
L66:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765728, 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765732, 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765736, 0, 4)))
	v271 = F_memcmp(m, v261+v263, v265+v267, v270)
	mBase = m.M
	if v271 != 0 {
		v308 = v271
		goto L70
	} else {
		goto L71
	}
L67:
	;
	goto L68
L68:
	;
	v311 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
	v312 = int64(56)
	v314 = int64(65280)
	v316 = int64(40)
	v319 = int64(16711680)
	v321 = int64(24)
	v323 = int64(4278190080)
	v325 = int64(8)
	v346 = v311<<(uint(v312)%64) | v311&v314<<(uint(v316)%64) | (v311&v319<<(uint(v321)%64) | v311&v323<<(uint(v325)%64)) | (int64(base.Ui64(v311)>>(uint(v325)%64))&v323 | int64(base.Ui64(v311)>>(uint(v321)%64))&v319 | (int64(base.Ui64(v311)>>(uint(v316)%64))&v314 | int64(base.Ui64(v311)>>(uint(v312)%64))))
	v347 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8)))
	v382 = v347<<(uint(v312)%64) | v347&v314<<(uint(v316)%64) | (v347&v319<<(uint(v321)%64) | v347&v323<<(uint(v325)%64)) | (int64(base.Ui64(v347)>>(uint(v325)%64))&v323 | int64(base.Ui64(v347)>>(uint(v321)%64))&v319 | (int64(base.Ui64(v347)>>(uint(v316)%64))&v314 | int64(base.Ui64(v347)>>(uint(v312)%64))))
	v384 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
	v419 = v384<<(uint(v312)%64) | v384&v314<<(uint(v316)%64) | (v384&v319<<(uint(v321)%64) | v384&v323<<(uint(v325)%64)) | (int64(base.Ui64(v384)>>(uint(v325)%64))&v323 | int64(base.Ui64(v384)>>(uint(v321)%64))&v319 | (int64(base.Ui64(v384)>>(uint(v316)%64))&v314 | int64(base.Ui64(v384)>>(uint(v312)%64))))
	v420 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
	v455 = v420<<(uint(v312)%64) | v420&v314<<(uint(v316)%64) | (v420&v319<<(uint(v321)%64) | v420&v323<<(uint(v325)%64)) | (int64(base.Ui64(v420)>>(uint(v325)%64))&v323 | int64(base.Ui64(v420)>>(uint(v321)%64))&v319 | (int64(base.Ui64(v420)>>(uint(v316)%64))&v314 | int64(base.Ui64(v420)>>(uint(v312)%64))))
	v457 = base.B2i32(v455 == v419)
	if v455 == v419 {
		goto L75
	} else {
		goto L76
	}
L69:
	;
	return int32(0) - v308
L70:
	;
	goto L69
L71:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765716, 0, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765720, 0, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765724, 0, 4)))
	v280 = F_memcmp(m, v261+v273, v265+v276, v279)
	mBase = m.M
	if v280 != 0 {
		v308 = v280
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765704, 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765708, 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765712, 0, 4)))
	v289 = F_memcmp(m, v261+v282, v265+v285, v288)
	mBase = m.M
	if v289 != 0 {
		v308 = v289
		goto L70
	} else {
		goto L73
	}
L73:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765692, 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765696, 0, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765700, 0, 4)))
	v298 = F_memcmp(m, v261+v291, v265+v294, v297)
	mBase = m.M
	if v298 != 0 {
		v308 = v298
		goto L70
	} else {
		goto L74
	}
L74:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765680, 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765684, 0, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765688, 0, 4)))
	v307 = F_memcmp(m, v261+v300, v265+v303, v306)
	mBase = m.M
	v308 = v307
	goto L70
L75:
	;
	v458 = base.B2i32(base.Ui64(v382) < base.Ui64(v346))
	goto L77
L76:
	;
	v458 = base.B2i32(base.Ui64(v455) < base.Ui64(v419))
	goto L77
L77:
	;
	if v455 == v419 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v461 = base.B2i32(base.Ui64(v346) < base.Ui64(v382))
	goto L80
L79:
	;
	v461 = base.B2i32(base.Ui64(v419) < base.Ui64(v455))
	goto L80
L80:
	;
	v464 = v458 - v461
	goto L4
}
