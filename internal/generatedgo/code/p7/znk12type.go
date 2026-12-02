package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK12Type_handler15calc_key_lengthERK17Column_definition(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	return v3
}
func F__ZNK12Type_handler17make_outvar_fieldEP3THDRK16Lex_ident_sys_stRK16sp_rcontext_addrS4_P7sp_headb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v12
	F_my_printf_error(m, int32(1105), int32(8648362), int32(0), v10)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		m.G0 = v10 + int32(16)
		return int32(0)
	}
}
func F__ZNK12Type_handler25Key_part_spec_init_uniqueEP13Key_part_specRK17Column_definitionPK7handlerPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v6 * v8
	return int32(0)
}
func F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 380, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		if v10 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = l5
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l5
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = l5 + int32(168)
		} else {
		}
		return v10
	}
}
func F__ZNK12Type_handler28partition_field_append_valueEP6StringP4ItemPK15charset_info_st28partition_value_print_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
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
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int64
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	v6 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(3296)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 2))) = uint16(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 108, 8))) = int64(13606456393728)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4))) = v9 + int32(122)
	goto L3
L1:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 1))))
	if v265 == int32(1) {
		goto L90
	} else {
		goto L91
	}
L2:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
	if v247 != int32(1) {
		v263 = v246
		goto L1
	} else {
		goto L84
	}
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 148, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32) int32)(m, l2, v9+int32(100))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
	if v229 == int32(1) {
		goto L76
	} else {
		goto L77
	}
L5:
	;
	v208 = int32(m.ExcTag)
	v209 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 1))))
	if v212 == int32(1) {
		goto L67
	} else {
		goto L68
	}
L6:
	;
	if v26 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784376, 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784380, 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v36 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v31, v33, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	if v38 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v263 = v36
	goto L1
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v45 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(8909918), int32(2), v44)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L5
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	if l4 == int32(1) {
		v65 = v38
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v263 = v45
	goto L1
L15:
	;
	v158 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v158
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 2))) = uint16(v158)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v9 + int32(34)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v158
	goto L54
L16:
	;
	v66 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 2))) = uint16(v66)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v9 + int32(34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v66
	goto L25
L17:
	;
	v49 = m.G1
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(372))), 0, 4)))
	goto L18
L18:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2484, 4)))
	v54 = F__ZNK6String26can_be_safely_converted_toEPK15charset_info_st(m, v26, v53)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	if v54 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v65 = v58
	goto L16
L21:
	;
	goto L22
L22:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v61 = F__ZNK6String26can_be_safely_converted_toEPK15charset_info_st(m, v26, v60)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L5
	} else {
		goto L23
	}
L23:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	if v61 != 0 {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v65 = v63
	goto L16
L25:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v85 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v9+int32(12), v81, v65, v82, l3, v9+int32(8))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v139 = int32(m.ExcTag)
	v140 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
	if v143 == int32(1) {
		goto L46
	} else {
		goto L47
	}
L28:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	if v87 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v90 = int32(95)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 3295, 1))) = uint8(v90)
	v92 = int32(1)
	v96 = F__ZN6String6appendEPKcm(m, l1, v9+int32(3295), v92)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L27
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v113 = int32(95)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 3295, 1))) = uint8(v113)
	v115 = int32(1)
	v119 = F__ZN6String6appendEPKcm(m, l1, v9+int32(3295), v115)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L27
	} else {
		goto L39
	}
L32:
	;
	if v96 != 0 {
		v246 = v92
		goto L2
	} else {
		goto L33
	}
L33:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 20, 4)))
	v101 = F__ZN6String6appendEPKcm(m, l1, v99, v100)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L27
	} else {
		goto L34
	}
L34:
	;
	if v101 != 0 {
		v246 = v92
		goto L2
	} else {
		goto L35
	}
L35:
	;
	v105 = F__ZN6String6appendEPKcm(m, l1, int32(8421839), int32(3))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L27
	} else {
		goto L36
	}
L36:
	;
	if v105 != 0 {
		v246 = v92
		goto L2
	} else {
		goto L37
	}
L37:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	v111 = F__ZN13Binary_string10append_hexEPKcj(m, l1+int32(4), v109, v110)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L27
	} else {
		goto L38
	}
L38:
	;
	v246 = v111
	goto L2
L39:
	;
	if v119 != 0 {
		v246 = v115
		goto L2
	} else {
		goto L40
	}
L40:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 16, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 20, 4)))
	v124 = F__ZN6String6appendEPKcm(m, l1, v122, v123)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L27
	} else {
		goto L41
	}
L41:
	;
	if v124 != 0 {
		v246 = v115
		goto L2
	} else {
		goto L42
	}
L42:
	;
	v128 = F__ZN6String6appendEPKcm(m, l1, int32(8421839), int32(3))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L27
	} else {
		goto L43
	}
L43:
	;
	if v128 != 0 {
		v246 = v115
		goto L2
	} else {
		goto L44
	}
L44:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v134 = F__ZN13Binary_string10append_hexEPKcj(m, l1+int32(4), v132, v133)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L27
	} else {
		goto L45
	}
L45:
	;
	v246 = v134
	goto L2
L46:
	;
	v146 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v146)
	goto L49
L47:
	;
	goto L48
L48:
	;
	{
		m.ExcTag = uint32(v139)
		m.ExcVals[0] = uint64(v140)
		m.ExcPending = 1
	}
	goto L5
L49:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	F_my_free(m, v148)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L48
L51:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L5
	} else {
		goto L53
	}
L52:
	;
	goto L50
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v178 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v9+int32(12), v174, v63, v175, v168, v9+int32(8))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L4
L56:
	;
	v185 = int32(m.ExcTag)
	v186 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
	if v189 == int32(1) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	F__Z16append_unescapedP6StringPKcmb(m, l1, v180, v181, int32(0))
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	goto L55
L59:
	;
	v192 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v192)
	goto L62
L60:
	;
	goto L61
L61:
	;
	{
		m.ExcTag = uint32(v185)
		m.ExcVals[0] = uint64(v186)
		m.ExcPending = 1
	}
	goto L5
L62:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	F_my_free(m, v194)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L61
L64:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L5
	} else {
		goto L66
	}
L65:
	;
	goto L63
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L67:
	;
	v215 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 1))) = uint8(v215)
	goto L70
L68:
	;
	goto L69
L69:
	;
	{
		m.ExcTag = uint32(v208)
		m.ExcVals[0] = uint64(v209)
		m.ExcPending = 1
	}
	goto L74
L70:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4)))
	F_my_free(m, v217)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	goto L69
L72:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L71
L74:
	;
	return int32(0)
L75:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L76:
	;
	v232 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v232)
	goto L79
L77:
	;
	goto L78
L78:
	;
	v263 = int32(0)
	goto L1
L79:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	F_my_free(m, v234)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	goto L78
L81:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L74
	} else {
		goto L83
	}
L82:
	;
	goto L80
L83:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L84:
	;
	v250 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v250)
	goto L85
L85:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	F_my_free(m, v252)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v263 = v246
	goto L1
L87:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L74
	} else {
		goto L89
	}
L88:
	;
	goto L86
L89:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L90:
	;
	v268 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 1))) = uint8(v268)
	goto L93
L91:
	;
	goto L92
L92:
	;
	m.G0 = v9 + int32(3296)
	return v263
L93:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4)))
	F_my_free(m, v270)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	goto L92
L95:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L74
	} else {
		goto L97
	}
L96:
	;
	goto L94
L97:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
