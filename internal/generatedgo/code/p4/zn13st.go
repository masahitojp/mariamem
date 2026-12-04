package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13st_select_lex10find_tableEP3THDPK25st_mysql_const_lex_stringS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	v10 = m.G0
	v12 = v10 - int32(352)
	m.G0 = v12
	v15 = F__Z19check_stack_overrunP3THDlPh(m, l1, int32(16000))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(352)
	return v145
L2:
	;
	return int32(0)
L3:
	;
	if v15 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v145 = int32(0)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v26 = v20
	v28 = v19
	goto L10
L8:
	;
	goto L9
L9:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v110 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	if v31 != v21 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	if v100 != 0 {
		v26 = v100
		v28 = v99
		goto L10
	} else {
		goto L39
	}
L13:
	;
	if v21 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v35 = int32(0)
	if v21 == v35 {
		v59 = v35
		goto L18
	} else {
		goto L19
	}
L15:
	;
	goto L16
L16:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v62 != v63 {
		goto L12
	} else {
		goto L27
	}
L17:
	;
	if v59 != 0 {
		goto L12
	} else {
		goto L26
	}
L18:
	;
	goto L17
L19:
	;
	v40 = v33
	v41 = v34
	v42 = v21
	goto L20
L20:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if v46 == v47 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v59 = v46 - v47
	goto L18
L22:
	;
	v49 = int32(1)
	v54 = v42 - v49
	if v54 != 0 {
		v40 = v40 + v49
		v41 = v41 + v49
		v42 = v54
		goto L20
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	goto L21
L25:
	;
	v59 = v35
	goto L18
L26:
	;
	goto L16
L27:
	;
	if v62 == int32(0) {
		v145 = v26
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v69 = int32(0)
	if v62 == v69 {
		v93 = v69
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v93 == int32(0) {
		v145 = v26
		goto L1
	} else {
		goto L38
	}
L30:
	;
	goto L29
L31:
	;
	v74 = v67
	v75 = v68
	v76 = v62
	goto L32
L32:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	if v80 == v81 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v93 = v80 - v81
	goto L30
L34:
	;
	v83 = int32(1)
	v88 = v76 - v83
	if v88 != 0 {
		v74 = v74 + v83
		v75 = v75 + v83
		v76 = v88
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	v93 = v69
	goto L30
L38:
	;
	goto L12
L39:
	;
	goto L11
L40:
	;
	v145 = int32(0)
	goto L1
L41:
	;
	goto L42
L42:
	;
	v119 = v110
	goto L43
L43:
	;
	v131 = v119 + int32(12)
	goto L45
L44:
	;
	v145 = int32(0)
	goto L1
L45:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	if v134 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v139 != 0 {
		v119 = v139
		goto L43
	} else {
		goto L52
	}
L47:
	;
	v135 = F__ZN13st_select_lex10find_tableEP3THDPK25st_mysql_const_lex_stringS4_(m, v134, l1, l2, l3)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L2
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	goto L46
L50:
	;
	if v135 == int32(0) {
		v131 = v134
		goto L45
	} else {
		goto L51
	}
L51:
	;
	v145 = v135
	goto L1
L52:
	;
	goto L44
}
func F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int64
	_ = v82
	var v84 int64
	_ = v84
	var v87 int64
	_ = v87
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
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int64
	_ = v162
	var v165 int64
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v183 int64
	_ = v183
	var v187 int64
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int64
	_ = v200
	var v201 int64
	_ = v201
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int64
	_ = v222
	var v223 int64
	_ = v223
	var v232 int64
	_ = v232
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int64
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v317 int32
	_ = v317
	var v318 int64
	_ = v318
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v443 int32
	_ = v443
	var v457 int32
	_ = v457
	v10 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(96)
	m.G0 = v23
	if l2 == v10 {
		v457 = v10
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v23 + int32(96)
	return v457
L2:
	;
	if l4&int32(8) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v45 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v30 = l2 + int32(8)
	v32 = F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb(m, v30, int32(0))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v32 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v38
	F_my_error(m, int32(1103), int32(0), v23)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v457 = v10
	goto L1
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 88, 8))) = int64(0)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v57 != 0 {
		goto L21
	} else {
		goto L22
	}
L10:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if l4&int32(32) != 0 {
		v57 = v48
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v57 = v56
	goto L9
L13:
	;
	if v48 == int32(0) {
		v57 = v48
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v53 = F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m, l2)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	if v53 != 0 {
		v457 = v10
		goto L1
	} else {
		goto L16
	}
L16:
	;
	goto L12
L17:
	;
	if l3 != 0 {
		goto L36
	} else {
		goto L37
	}
L18:
	;
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632616, 0, 8)))
	v84 = int64(32)
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 88, 8)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
	v96 = m.T0[v95].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v82), base.I32_wrap_i64(int64(base.Ui64(v82)>>(uint(v84)%64))), base.I32_wrap_i64(v87), base.I32_wrap_i64(int64(base.Ui64(v87)>>(uint(v84)%64))), int32(0))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L5
	} else {
		goto L28
	}
L19:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v131 = base.B2i32(v77 == int32(0))
	v133 = v10
	goto L17
L20:
	;
	if v75 != 0 {
		goto L18
	} else {
		goto L27
	}
L21:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 88, 8))) = v61
	v75 = base.I32_wrap_i64(int64(base.Ui64(v61) >> (uint(int64(32)) % 64)))
	goto L20
L22:
	;
	goto L23
L23:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4058, 1))))
	if v66&int32(32) != 0 {
		goto L19
	} else {
		goto L24
	}
L24:
	;
	v71 = F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string(m, v60, v23+int32(88))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	if v71 != 0 {
		v457 = v10
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4)))
	v75 = v73
	goto L20
L27:
	;
	goto L19
L28:
	;
	v98 = int32(0)
	v99 = base.B2i32(v96 == v98)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v102 = base.B2i32(v100 == v98)
	if v96 != 0 {
		v131 = v102
		v133 = v99
		goto L17
	} else {
		goto L29
	}
L29:
	;
	if l4&int32(1) == int32(0) {
		v131 = v102
		v133 = v99
		goto L17
	} else {
		goto L30
	}
L30:
	;
	if v100 != 0 {
		v131 = v102
		v133 = v99
		goto L17
	} else {
		goto L31
	}
L31:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	if v107 == int32(46) {
		v131 = v102
		v133 = v99
		goto L17
	} else {
		goto L32
	}
L32:
	;
	if v107 == int32(85) {
		v131 = v102
		v133 = v99
		goto L17
	} else {
		goto L33
	}
L33:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4)))
	v113 = int32(0)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18632616, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4))) = v112 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4))) = v112 + int32(1041)
	F_my_error(m, int32(1044), v113, v23+int32(48))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L5
	} else {
		goto L34
	}
L34:
	;
	v457 = v113
	goto L1
L35:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v158 = F_alloc_root(m, v156, int32(1304))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L5
	} else {
		goto L45
	}
L36:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v154 = v134
	v155 = v135
	goto L35
L37:
	;
	goto L38
L38:
	;
	if v131 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v138 = int32(0)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 992, 4)))
	F_my_message(m, int32(1248), v142, v138)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L5
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v151 = F_memdup_root(m, v146, v147, v148+int32(1))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L5
	} else {
		goto L43
	}
L42:
	;
	v457 = v138
	goto L1
L43:
	;
	if v151 != 0 {
		v154 = v151
		v155 = v148
		goto L35
	} else {
		goto L44
	}
L44:
	;
	v457 = int32(0)
	goto L1
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 76, 4))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 4))) = v154
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 80, 8))) = v162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 8))) = v162
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 8))) = v165
	v167 = int32(0)
	v168 = m.G0
	v170 = v168 - int32(16)
	m.G0 = v170
	base.MemoryFill(m, v158, v167, int32(1304))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 661, 1))) = uint8(base.B2i32(v57 != v167))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 660, 1))) = uint8(base.B2i32(l3 != v167))
	v183 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(40))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 8))) = v183
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(32))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 44, 8))) = v187
	v190 = v158 + int32(28)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v192 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	m.G0 = v170 + int32(16)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 28, 4)))
	if v280 == int32(0) {
		v457 = v167
		goto L1
	} else {
		goto L63
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 564, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 560, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 556, 4))) = l5
	v240 = int32(1)
	v241 = l4 & v240
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 578, 1))) = uint8(v241)
	v246 = int32(base.Ui32(l4)>>(uint(int32(4))%32)) & v240
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 665, 1))) = uint8(v246)
	v251 = int32(base.Ui32(l4)>>(uint(int32(2))%32)) & v240
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 579, 1))) = uint8(v251)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 180, 4))) = v253
	if v133 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L48:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	F_lex_string_casedn_root(m, v170+int32(8), v195, v196, v197)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L5
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 8))) = v232
	goto L47
L51:
	;
	v200 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 8, 4))))
	v201 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 12, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 8))) = v200 | v201<<(uint(int64(32))%64)
	if v200 == int64(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = int32(0)
	goto L46
L53:
	;
	goto L54
L54:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 24, 4)))
	if v210 == int32(0) {
		goto L47
	} else {
		goto L55
	}
L55:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16825564, 0, 4)))
	if v213 == v215 {
		goto L47
	} else {
		goto L56
	}
L56:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	F_lex_string_casedn_root(m, v170+int32(8), v219, v213, v210)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L5
	} else {
		goto L57
	}
L57:
	;
	v222 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 8, 4))))
	v223 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 12, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 8))) = v222 | v223<<(uint(int64(32))%64)
	if v222 != int64(0) {
		goto L47
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = int32(0)
	goto L46
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 240, 4))) = l0
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 144, 4))) = l7
	v267 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 613, 1))) = uint8(base.B2i32(v265 == v267))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 52, 4))) = v267
	goto L46
L60:
	;
	if v253 != 0 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v259 = F__Z17find_schema_tableP3THDPK25st_mysql_const_lex_stringPb(m, l1, v190, v170+int32(8))
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L5
	} else {
		goto L62
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 224, 4))) = v259
	v262 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 28, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 36, 8))) = v262
	goto L59
L63:
	;
	if l5 == int32(-1) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	if v401 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L65:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 665, 1))))
	if v285 != 0 {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	if v287 == int32(99) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	if v286 == int32(0) {
		goto L64
	} else {
		goto L70
	}
L68:
	;
	v293 = v286
	goto L69
L69:
	;
	if v293 == int32(0) {
		goto L64
	} else {
		goto L71
	}
L70:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
	v293 = v292
	goto L69
L71:
	;
	v298 = v293
	goto L72
L72:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v318 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 44, 8)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 108, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 4, 4)))
	v326 = m.T0[v325].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v317, v154, v155, base.I32_wrap_i64(v318), base.I32_wrap_i64(int64(base.Ui64(v318)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L5
	} else {
		goto L75
	}
L73:
	;
	goto L64
L74:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4)))
	if v380 != 0 {
		v298 = v380
		goto L72
	} else {
		goto L94
	}
L75:
	;
	if v326 != 0 {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 20, 4)))
	if v328 == int32(8865215) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 665, 1))))
	if v368 != 0 {
		goto L74
	} else {
		goto L92
	}
L78:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
	if v331 == int32(8865215) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 24, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 24, 4)))
	if v334 != v335 {
		goto L74
	} else {
		goto L80
	}
L80:
	;
	if v334 == int32(0) {
		goto L77
	} else {
		goto L81
	}
L81:
	;
	v339 = int32(0)
	if v334 == v339 {
		v363 = v339
		goto L83
	} else {
		goto L84
	}
L82:
	;
	if v363 != 0 {
		goto L74
	} else {
		goto L91
	}
L83:
	;
	goto L82
L84:
	;
	v344 = v331
	v345 = v328
	v346 = v334
	goto L85
L85:
	;
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	if v350 == v351 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v363 = v350 - v351
	goto L83
L87:
	;
	v353 = int32(1)
	v358 = v346 - v353
	if v358 != 0 {
		v344 = v344 + v353
		v345 = v345 + v353
		v346 = v358
		goto L85
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	goto L86
L90:
	;
	v363 = v339
	goto L83
L91:
	;
	goto L77
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v154
	v370 = int32(0)
	F_my_error(m, int32(1066), v370, v23+int32(16))
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L5
	} else {
		goto L93
	}
L93:
	;
	v457 = v370
	goto L1
L94:
	;
	goto L73
L95:
	;
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 665, 1))))
	if v407 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 665, 1))))
	if v404 != 0 {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 140, 4))) = v158
	goto L95
L98:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = v410 + int32(1)
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4))) = v158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = int32(0)
	goto L100
L99:
	;
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 1180, 4))) = l8
	v420 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 140, 4))) = v420
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 8, 4))) = v422
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4))) = v158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = v158 + int32(4)
	v429 = v158 + int32(756)
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 24, 4)))
	if v430 == v420 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v457 = v158
	goto L1
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4))) = int32(-1)
	goto L101
L103:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 564, 4)))
	if v433&int32(8) != 0 {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 28, 4)))
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v429, int32(2), v437, v438, l6, int32(1), int32(8705004), int32(8259))
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L5
	} else {
		goto L105
	}
L105:
	;
	goto L101
}
func F__ZN13st_select_lex17alloc_index_hintsEP3THD(m *base.Module, l0 int32, l1 int32) {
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
	var v14 int32
	_ = v14
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(12))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(18586424)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v7
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 468, 4))) = v7
		return
	}
}
func F__ZN13st_select_lex20save_item_list_namesEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
	if v14 != 0 {
		v169 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(32)
	return v169
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = int32(16782440)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v17 == int32(5) {
		v43 = v3
		goto L3
	} else {
		goto L4
	}
L3:
	;
	goto L8
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	if v21 == int32(3) {
		v43 = v3
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v24 == v25 {
		v43 = v3
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v28 = v12 + int32(12)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v33
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v35
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v37
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v39
	goto L7
L7:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v43 = v41
	goto L3
L8:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v46 = F_alloc_root(m, v44, int32(12))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v46 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	return int32(0)
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = int32(0)
	v169 = int32(1)
	goto L1
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = v46
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	if v68 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v71 = v68
	v77 = v67
	goto L20
L18:
	;
	goto L19
L19:
	;
	if v43 == int32(0) {
		v169 = v3
		goto L1
	} else {
		goto L42
	}
L20:
	;
	goto L22
L21:
	;
	goto L19
L22:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v80 = F_alloc_root(m, v78, int32(8))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v80 != 0 {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L12
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(18586424)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v95
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = v131
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = v133 + int32(1)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	if v138 != 0 {
		v71 = v138
		v77 = v137
		goto L20
	} else {
		goto L41
	}
L28:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v88
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4))) = v90
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
	goto L31
L29:
	;
	goto L30
L30:
	;
	if v43 != 0 {
		goto L37
	} else {
		goto L38
	}
L31:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v95 = F_alloc_root(m, v93, int32(8))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v95 != 0 {
		goto L27
	} else {
		goto L36
	}
L33:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L12
	} else {
		goto L35
	}
L34:
	;
	goto L32
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(0)
	goto L30
L37:
	;
	v109 = v12 + int32(12)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4))) = v110
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v112
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4))) = v114
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v116
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v118
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v120
	goto L40
L38:
	;
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = int32(0)
	v169 = int32(1)
	goto L1
L40:
	;
	goto L39
L41:
	;
	goto L21
L42:
	;
	v151 = v12 + int32(12)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4))) = v152
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v154
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4))) = v156
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v158
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v162
	goto L43
L43:
	;
	v169 = v3
	goto L1
}
func F__ZN13st_select_lex7cleanupEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v156 int64
	_ = v156
	var v160 int32
	_ = v160
	var v161 int64
	_ = v161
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
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v273 int32
	_ = v273
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v487 int64
	_ = v487
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v508 int64
	_ = v508
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v530 int32
	_ = v530
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v572 int32
	_ = v572
	var v582 int32
	_ = v582
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v599 int32
	_ = v599
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v630 int32
	_ = v630
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = v12
	goto L4
L2:
	;
	goto L3
L3:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	if v38 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v24 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 29, 1))) = uint8(v24)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v26 != 0 {
		v14 = v26
		goto L4
	} else {
		goto L6
	}
L5:
	;
	goto L3
L6:
	;
	goto L5
L7:
	;
	v40 = v38
	goto L10
L8:
	;
	goto L9
L9:
	;
	v64 = m.G0
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v68 = v66
	goto L13
L10:
	;
	v50 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 29, 1))) = uint8(v50)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v52 != 0 {
		v40 = v52
		goto L10
	} else {
		goto L12
	}
L11:
	;
	goto L9
L12:
	;
	goto L11
L13:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	if v78 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if v87 != 0 {
		goto L20
	} else {
		goto L21
	}
L15:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 36, 4)))
	m.T0[v80].(func(*base.Module, int32))(m, v78)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	goto L14
L18:
	;
	return int32(0)
L19:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v68 = v85
	goto L13
L20:
	;
	v89 = v87
	v93 = v86
	goto L23
L21:
	;
	goto L22
L22:
	;
	v127 = l0 + int32(280)
	v128 = int32(0)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	if v129 == v128 {
		v179 = v128
		goto L32
	} else {
		goto L33
	}
L23:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 120, 4)))
	if v99 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L22
L25:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	if v114 != 0 {
		v89 = v114
		v93 = v113
		goto L23
	} else {
		goto L31
	}
L26:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
	if v102 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 12, 4))) = v102
	goto L29
L28:
	;
	goto L29
L29:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 24, 4)))
	if v106 == int32(0) {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4))) = v106
	goto L25
L31:
	;
	goto L24
L32:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v185 != 0 {
		goto L50
	} else {
		goto L51
	}
L33:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4)))
	if v133 == int32(0) {
		v179 = v128
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v137 = v133
	v140 = v132
	v141 = v128
	goto L35
L35:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 184, 4)))
	if v147 != 0 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	v179 = v171
	goto L32
L37:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4)))
	if v173 != 0 {
		v137 = v173
		v140 = v172
		v141 = v171
		goto L35
	} else {
		goto L49
	}
L38:
	;
	if v150&int32(1) == int32(0) {
		v171 = v141
		goto L37
	} else {
		goto L42
	}
L39:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 128, 1))))
	v150 = v148
	goto L41
L40:
	;
	v150 = int32(0)
	goto L41
L41:
	;
	goto L38
L42:
	;
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 200, 8)))
	if v156 == int64(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if v165 != 0 {
		v171 = v141
		goto L37
	} else {
		goto L47
	}
L44:
	;
	v165 = int32(0)
	goto L43
L45:
	;
	goto L46
L46:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 184, 4)))
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 56, 8)))
	v165 = base.B2i32(v161&v156 != int64(0))
	goto L43
L47:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 184, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 124, 4)))
	v168 = F__ZN18st_select_lex_unit7cleanupEv(m, v167)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L18
	} else {
		goto L48
	}
L48:
	;
	v171 = v168 | v141
	goto L37
L49:
	;
	goto L36
L50:
	;
	v186 = m.G0
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 144, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 792, 8))) = int64(0)
	F__ZN4JOIN7cleanupEb(m, v185, int32(1))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L18
	} else {
		goto L53
	}
L51:
	;
	v582 = v179
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = int32(0)
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v593 != 0 {
		goto L161
	} else {
		goto L162
	}
L53:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	if v195 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 668, 4)))
	if v327 == int32(18586424) {
		goto L92
	} else {
		goto L93
	}
L55:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 60, 4)))
	if v198 == int32(0) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v204 = v195
	goto L57
L57:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 660, 4)))
	if v212 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L54
L59:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 368, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	F__Z14free_tmp_tableP3THDP5TABLE(m, v213, v214)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L18
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = int32(0)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 72, 4)))
	if v290 != 0 {
		goto L79
	} else {
		goto L80
	}
L62:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 736, 4)))
	if v217 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v273 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 660, 4))) = v273
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 736, 4))) = v273
	goto L61
L64:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 16, 4)))
	if v220 == int32(0) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220-int32(4))), 0, 4)))
	if v225 == int32(0) {
		goto L63
	} else {
		goto L66
	}
L66:
	;
	v232 = v225 * int32(76)
	goto L67
L67:
	;
	v241 = v232 + v220
	v243 = v241 - int32(12)
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	if v244 == int32(1) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L63
L69:
	;
	v247 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v247)
	goto L72
L70:
	;
	goto L71
L71:
	;
	v261 = v232 - int32(76)
	if v261 != 0 {
		v232 = v261
		goto L67
	} else {
		goto L77
	}
L72:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241-int32(28))), 0, 4)))
	F_my_free(m, v251)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L71
L74:
	;
	m.ExcPending = 0
	m.G0 = v186
	F__ZSt9terminatev(m)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L18
	} else {
		goto L76
	}
L75:
	;
	goto L73
L76:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L77:
	;
	goto L68
L78:
	;
	if v315 != 0 {
		v204 = v315
		goto L57
	} else {
		goto L91
	}
L79:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	v315 = v291
	goto L78
L80:
	;
	goto L81
L81:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 64, 4)))
	if v292 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v300 = v298 + int32(824)
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 60, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 784, 4)))
	if v304 != 0 {
		goto L87
	} else {
		goto L88
	}
L83:
	;
	v298 = v204
	goto L82
L84:
	;
	goto L85
L85:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 68, 1))))
	if v295 != 0 {
		v298 = v292
		goto L82
	} else {
		goto L86
	}
L86:
	;
	v315 = v204 + int32(824)
	goto L78
L87:
	;
	v305 = v302
	goto L89
L88:
	;
	v305 = int32(0)
	goto L89
L89:
	;
	v306 = int32(824)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 64, 4)))
	if base.Ui32(v301+v305*v306+v309*v306) <= base.Ui32(v300) {
		goto L54
	} else {
		goto L90
	}
L90:
	;
	v315 = v300
	goto L78
L91:
	;
	goto L58
L92:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 692, 4)))
	if v360 == int32(18586424) {
		goto L98
	} else {
		goto L99
	}
L93:
	;
	v332 = v327
	goto L94
L94:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 4)))
	if v341 == int32(0) {
		goto L92
	} else {
		goto L96
	}
L96:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 36, 4)))
	m.T0[v345].(func(*base.Module, int32))(m, v341)
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L18
	} else {
		goto L97
	}
L97:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4)))
	v332 = v348
	goto L94
L98:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 908, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 4, 4)))
	if v394 != 0 {
		goto L104
	} else {
		goto L105
	}
L99:
	;
	v365 = v360
	goto L100
L100:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 4, 4)))
	if v374 == int32(0) {
		goto L98
	} else {
		goto L102
	}
L102:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 36, 4)))
	m.T0[v378].(func(*base.Module, int32))(m, v374)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L18
	} else {
		goto L103
	}
L103:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	v365 = v381
	goto L100
L104:
	;
	v398 = v393
	v403 = v394
	goto L107
L105:
	;
	goto L106
L106:
	;
	v447 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 928, 4))) = v447
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 912, 4))) = v185 + int32(908)
	v452 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 908, 4))) = v452
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 916, 4))) = v447
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 920, 4))) = v452
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 924, 4))) = v185 + int32(920)
	F_delete_dynamic(m, v185+int32(616))
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L18
	} else {
		goto L116
	}
L107:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 4, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 404, 4)))
	switch v407 - int32(1) {
	case 0:
		goto L112
	case 1:
		goto L111
	default:
		goto L109
	}
L108:
	;
	goto L106
L109:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 368, 4)))
	F__Z14free_tmp_tableP3THDP5TABLE(m, v431, v403)
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L18
	} else {
		goto L114
	}
L110:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425+v424)), 0, 4)))
	v428 = m.T0[v427].(func(*base.Module, int32) int32)(m, v406)
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L18
	} else {
		goto L113
	}
L111:
	;
	v419 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 352, 4))) = v419
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 404, 4))) = v419
	v424 = int32(644)
	goto L110
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 388, 4))) = int32(64)
	v412 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 404, 4))) = v412
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 352, 4))) = v412
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 332, 4))) = v412
	v424 = int32(636)
	goto L110
L113:
	;
	goto L109
L114:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 4, 4)))
	if v435 != 0 {
		v398 = v434
		v403 = v435
		goto L107
	} else {
		goto L115
	}
L115:
	;
	goto L108
L116:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 936, 4)))
	if v465 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	goto L120
L118:
	;
	goto L119
L119:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 944, 4)))
	if v489 != 0 {
		goto L130
	} else {
		goto L131
	}
L120:
	;
	F_delete_dynamic(m, v465)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	if v465 == int32(0) {
		goto L127
	} else {
		goto L128
	}
L122:
	;
	m.ExcPending = 0
	m.G0 = v186
	F__ZSt9terminatev(m)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L18
	} else {
		goto L125
	}
L123:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 28, 4)))
	F_my_free(m, v468)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	goto L121
L125:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L126:
	;
	goto L119
L127:
	;
	F_dlfree(m, v465)
	mBase = m.M
	goto L126
L128:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v480 == int32(0) {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	v484 = F_malloc_usable_size(m, v465)
	mBase = m.M
	v487 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v484))
	goto L127
L130:
	;
	goto L133
L131:
	;
	goto L132
L132:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 388, 4)))
	if v510 != 0 {
		goto L142
	} else {
		goto L143
	}
L133:
	;
	F_delete_dynamic(m, v489)
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	if v489 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L135:
	;
	m.ExcPending = 0
	m.G0 = v186
	F__ZSt9terminatev(m)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L18
	} else {
		goto L137
	}
L136:
	;
	goto L134
L137:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L138:
	;
	goto L132
L139:
	;
	F_dlfree(m, v489)
	mBase = m.M
	goto L138
L140:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v501 == int32(0) {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	v505 = F_malloc_usable_size(m, v489)
	mBase = m.M
	v508 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v505))
	goto L139
L142:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 4, 4)))
	m.T0[v512].(func(*base.Module, int32))(m, v510)
	mBase = m.M
	v514 = m.ExcPending
	if v514 != 0 {
		goto L18
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 756, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v516 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	goto L144
L146:
	;
	v572 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v572
	v582 = v179 | base.B2i32(v515 != v572)
	goto L52
L147:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 456, 4)))
	if v519 == int32(0) {
		goto L146
	} else {
		goto L148
	}
L148:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519-int32(4))), 0, 4)))
	if v524 == int32(0) {
		goto L146
	} else {
		goto L149
	}
L149:
	;
	v530 = v524 * int32(76)
	goto L150
L150:
	;
	v540 = v530 + v519
	v542 = v540 - int32(12)
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))))
	if v543 == int32(1) {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	goto L146
L152:
	;
	v546 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))) = uint8(v546)
	goto L155
L153:
	;
	goto L154
L154:
	;
	v560 = v530 - int32(76)
	if v560 != 0 {
		v530 = v560
		goto L150
	} else {
		goto L160
	}
L155:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540-int32(28))), 0, 4)))
	F_my_free(m, v550)
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	goto L154
L157:
	;
	m.ExcPending = 0
	m.G0 = v64
	F__ZSt9terminatev(m)
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		goto L18
	} else {
		goto L159
	}
L158:
	;
	goto L156
L159:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L160:
	;
	goto L151
L161:
	;
	v595 = v593
	v599 = v582
	goto L164
L162:
	;
	v622 = v582
	goto L163
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = int32(18586424)
	v630 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v630
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4))) = v630
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = l0 + int32(172)
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v637 & int32(-262145)
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v641 != 0 {
		goto L173
	} else {
		goto L174
	}
L164:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 1420, 4)))
	if v605 == int32(0) {
		goto L167
	} else {
		goto L168
	}
L165:
	;
	v622 = v615
	goto L163
L166:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4)))
	if v616 != 0 {
		v595 = v616
		v599 = v615
		goto L164
	} else {
		goto L172
	}
L167:
	;
	v612 = F__ZN18st_select_lex_unit7cleanupEv(m, v595)
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		goto L18
	} else {
		goto L171
	}
L168:
	;
	v608 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 128, 1))))
	if v608 != int32(1) {
		goto L167
	} else {
		goto L169
	}
L169:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 132, 4)))
	if v611 != 0 {
		v615 = v599
		goto L166
	} else {
		goto L170
	}
L170:
	;
	goto L167
L171:
	;
	v615 = v612 | v599
	goto L166
L172:
	;
	goto L165
L173:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 4)))
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 4, 4)))
	m.T0[v643].(func(*base.Module, int32))(m, v641)
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L18
	} else {
		goto L176
	}
L174:
	;
	goto L175
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = int32(0)
	return v622 & int32(1)
L176:
	;
	goto L175
}
