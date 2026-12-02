package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13sp_instr_jump17opt_shortcut_jumpEP7sp_headP8sp_instr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = l1 + int32(2348)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v18 = v14
	goto L1
L1:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2352, 4)))
	if base.Ui32(v22) <= base.Ui32(v18) {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	m.G0 = v10 + int32(16)
	return v18
L3:
	;
	goto L2
L4:
	;
	v25 = v10 + int32(12)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if base.Ui32(v27) <= base.Ui32(v18) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if v45 == int32(0) {
		goto L3
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	if v29 == int32(0) {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	if v34 == int32(0) {
		goto L6
	} else {
		goto L11
	}
L10:
	;
	base.MemoryFill(m, v25, int32(0), v29)
	goto L5
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	base.MemoryCopy(m, v25, v37+v18*v34, v34)
	goto L6
L12:
	;
	if l2 == v45 {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	if l0 == v45 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32) int32)(m, v45, l1, l2)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	if v52 != v18 {
		v18 = v52
		goto L1
	} else {
		goto L17
	}
L17:
	;
	goto L3
}
func F__ZN13sp_lex_keeper23reset_lex_and_exec_coreEP3THDPjbP8sp_instrb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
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
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v303 int64
	_ = v303
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v318 int32
	_ = v318
	var v319 int64
	_ = v319
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v334 int32
	_ = v334
	var v335 int64
	_ = v335
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	v7 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(48)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 1))) = uint8(v7)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = v7
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v26
	if l5 == v7 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v33 = base.AtomicRmwAdd64(m, int32(0), int32(27395968), int64(1))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8))) = v33
	goto L3
L2:
	;
	goto L3
L3:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if int32(1) < v35 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z22reinit_stmt_before_useP3THDP3LEX(m, l1, v47)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v38 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4))) = v44
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	v52 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 1))) = uint8(v52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = l1 + int32(10272)
	goto L9
L9:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1872, 1))))
	if v57&int32(1) != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	if v234 != 0 {
		goto L106
	} else {
		goto L107
	}
L11:
	;
	v334 = int32(m.ExcTag)
	v335 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN15Opt_trace_startD2Ev(m, v16+int32(36))
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L7
	} else {
		goto L105
	}
L12:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
	v64 = int32(0)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	F__ZN15Opt_trace_start14init_traceableEP3THDP10TABLE_LIST16enum_sql_commandP4ListI12set_var_baseEPKcmPK15charset_info_st(m, v16+int32(36), l1, v63, v64, v62+int32(2704), v64, v64, v69)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L16
L15:
	;
	goto L14
L16:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10300, 4)))
	if v73 != 0 {
		goto L25
	} else {
		goto L26
	}
L17:
	;
	goto L10
L18:
	;
	v318 = int32(m.ExcTag)
	v319 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v324 = F__ZN18Json_writer_objectD2Ev(m, v16+int32(20))
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L11
	} else {
		goto L104
	}
L19:
	;
	goto L41
L20:
	;
	v117 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 1))) = uint8(v117)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(16762568)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v121
	if v121 == v117 {
		goto L36
	} else {
		goto L37
	}
L21:
	;
	v110 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 1))) = uint8(v110)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(16762568)
	v132 = v110
	v134 = v109
	goto L19
L22:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 36, 4)))
	if v104 == int32(0) {
		goto L20
	} else {
		goto L35
	}
L23:
	;
	if v97 == int32(0) {
		v109 = v98
		goto L21
	} else {
		goto L34
	}
L24:
	;
	v84 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 1))) = uint8(v84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(16257352)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v88
	if v88 == v84 {
		v102 = v73
		v103 = v7
		goto L22
	} else {
		goto L29
	}
L25:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 4)))
	if v74 == int32(0) {
		goto L24
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 1))) = uint8(v77)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(16257352)
	v97 = v73
	v98 = v77
	goto L23
L28:
	;
	goto L27
L29:
	;
	goto L30
L30:
	;
	F__ZN11Json_writer12start_objectEv(m, v88)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10300, 4)))
	v97 = v95
	v98 = v88
	goto L23
L32:
	;
	goto L11
L33:
	;
	goto L31
L34:
	;
	v102 = v97
	v103 = v98
	goto L22
L35:
	;
	v109 = v103
	goto L21
L36:
	;
	v132 = int32(0)
	v134 = v103
	goto L19
L37:
	;
	goto L38
L38:
	;
	v128 = F__ZN11Json_writer10add_memberEPKc(m, v121, int32(8469046))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L18
	} else {
		goto L39
	}
L39:
	;
	F__ZN11Json_writer11start_arrayEv(m, v121)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L18
	} else {
		goto L40
	}
L40:
	;
	v132 = v121
	v134 = v103
	goto L19
L41:
	;
	if l3 != 0 {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	goto L17
L43:
	;
	v302 = int32(m.ExcTag)
	v303 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v308 = F__ZN17Json_writer_arrayD2Ev(m, v16+int32(4))
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L18
	} else {
		goto L103
	}
L44:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z20delete_explain_queryP3LEX(m, v237)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L43
	} else {
		goto L85
	}
L45:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v172 = F__ZN18st_select_lex_unit7cleanupEv(m, v169+int32(120))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L43
	} else {
		goto L57
	}
L46:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
	v137 = F__ZN3THD21open_temporary_tablesEP10TABLE_LIST(m, l1, v136)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L43
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 24, 4)))
	v160 = m.T0[v159].(func(*base.Module, int32, int32, int32) int32)(m, l4, l1, l2)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L43
	} else {
		goto L55
	}
L49:
	;
	v139 = int32(0)
	if v137 != 0 {
		v166 = v139
		goto L45
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = int32(16768944)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v149 = F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m, l1, v142+int32(3528), v136, int32(1), int32(0), v16+int32(44))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	if v149 != 0 {
		v166 = v139
		goto L45
	} else {
		goto L52
	}
L52:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v153 = F__Z20mysql_handle_derivedP3LEXj(m, v151, int32(2))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L43
	} else {
		goto L53
	}
L53:
	;
	if v153 != 0 {
		v166 = v139
		goto L45
	} else {
		goto L54
	}
L54:
	;
	goto L48
L55:
	;
	v162 = int32(0)
	v163 = base.B2i32(v160 == v162)
	if l3 == v162 {
		v234 = v163
		goto L44
	} else {
		goto L56
	}
L56:
	;
	v166 = v163
	goto L45
L57:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v174 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v178 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 17, 1))) = uint8(v178)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 556, 4)))
	if v181 == int32(5) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	goto L60
L60:
	;
	v191 = F__Z19close_thread_tablesP3THD(m, l1)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L43
	} else {
		goto L67
	}
L61:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v189 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 17, 1))) = uint8(v189)
	goto L60
L62:
	;
	v184 = F__Z19trans_rollback_stmtP3THD(m, l1)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L43
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v186 = F__Z17trans_commit_stmtP3THD(m, l1)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L43
	} else {
		goto L66
	}
L65:
	;
	goto L61
L66:
	;
	goto L61
L67:
	;
	v193 = int32(0)
	if l1 == v193 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v205 != 0 {
		v234 = v166
		goto L44
	} else {
		goto L72
	}
L69:
	;
	v199 = F__current_thd(m)
	mBase = m.M
	v200 = v199
	goto L71
L70:
	;
	v200 = l1
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7168, 4))) = int32(0)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 7164, 4))) = v193
	goto L68
L72:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10449, 1))))
	if v206 == int32(1) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v209 = F__Z23trans_rollback_implicitP3THD(m, l1)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L43
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1906, 1))))
	if v218&int32(24) == int32(0) {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
	if v211&int32(1) != 0 {
		v234 = v166
		goto L44
	} else {
		goto L77
	}
L77:
	;
	F__ZN11MDL_context27release_transactional_locksEP3THD(m, l1+int32(296))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L43
	} else {
		goto L78
	}
L78:
	;
	v234 = v166
	goto L44
L79:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
	if v223&int32(1) != 0 {
		v234 = v166
		goto L44
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	F__ZN11MDL_context23release_statement_locksEv(m, l1+int32(296))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L43
	} else {
		goto L84
	}
L82:
	;
	F__ZN11MDL_context27release_transactional_locksEP3THD(m, l1+int32(296))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L43
	} else {
		goto L83
	}
L83:
	;
	v234 = v166
	goto L44
L84:
	;
	v234 = v166
	goto L44
L85:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4)))
	if v241 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v241
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v243
	v245 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4))) = v245
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 12, 4))) = v248
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 16, 4))) = v245
	goto L88
L87:
	;
	goto L88
L88:
	;
	v255 = l1 + int32(184)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
	v260 = l1 + int32(188)
	if v258 == v260 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	if v234 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v260
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 8, 4))) = v255
	goto L89
L91:
	;
	if v258 == int32(0) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v265 = v258
	goto L93
L93:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4))) = v268
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 8, 4)))
	if v270 == v260 {
		goto L90
	} else {
		goto L95
	}
L94:
	;
	goto L90
L95:
	;
	if v270 != 0 {
		v265 = v270
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 28, 1))))
	v288 = v287 | v19
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 28, 1))) = uint8(v288)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 32, 4))) = v291 | v22
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v295 = F__ZN3LEX25restore_set_statement_varEv(m, v294)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L43
	} else {
		goto L102
	}
L98:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 556, 4)))
	if v280 == int32(5) {
		goto L97
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 4))) = int32(4)
	goto L97
L101:
	;
	goto L100
L102:
	;
	goto L42
L103:
	;
	{
		m.ExcTag = uint32(v302)
		m.ExcVals[0] = uint64(v303)
		m.ExcPending = 1
	}
	goto L18
L104:
	;
	{
		m.ExcTag = uint32(v318)
		m.ExcVals[0] = uint64(v319)
		m.ExcPending = 1
	}
	goto L11
L105:
	;
	{
		m.ExcTag = uint32(v334)
		m.ExcVals[0] = uint64(v335)
		m.ExcPending = 1
	}
	goto L7
L106:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 556, 4)))
	v348 = base.B2i32(v345 == int32(5))
	goto L108
L107:
	;
	v348 = int32(1)
	goto L108
L108:
	;
	if v132 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	goto L112
L110:
	;
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(16257352)
	if v134 != 0 {
		goto L117
	} else {
		goto L118
	}
L112:
	;
	F__ZN11Json_writer9end_arrayEv(m, v132)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	goto L111
L114:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L7
	} else {
		goto L116
	}
L115:
	;
	goto L113
L116:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L117:
	;
	goto L120
L118:
	;
	goto L119
L119:
	;
	F__ZN15Opt_trace_startD2Ev(m, v16+int32(36))
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L7
	} else {
		goto L125
	}
L120:
	;
	F__ZN11Json_writer10end_objectEv(m, v134)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	goto L119
L122:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L7
	} else {
		goto L124
	}
L123:
	;
	goto L121
L124:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L125:
	;
	m.G0 = v16 + int32(48)
	return v348
}
