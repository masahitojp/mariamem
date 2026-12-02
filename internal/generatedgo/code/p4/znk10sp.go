package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10Sp_handler15db_find_routineEP3THDPK23Database_qualified_namePP7sp_head(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v60 int64
	_ = v60
	var v63 int64
	_ = v63
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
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
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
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
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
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
	var v205 int64
	_ = v205
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v221 int64
	_ = v221
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int64
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int64
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int64
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int64
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v378 int32
	_ = v378
	var v389 int32
	_ = v389
	var v390 int64
	_ = v390
	var v395 int32
	_ = v395
	var v409 int32
	_ = v409
	var v410 int64
	_ = v410
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v455 int32
	_ = v455
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v483 int32
	_ = v483
	v19 = m.G0
	v21 = v19 - int32(4720)
	m.G0 = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3392, 8))) = int64(0)
	v25, v25__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v21, int32(3376), v25, v25__h)
	v29 = v21 + int32(3244)
	base.MemoryFill(m, v29, int32(0), int32(132))
	goto L1
L1:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	v34 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2472, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2460, 4))) = v21 + int32(2478)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2456, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2476, 2))) = uint16(v34)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2464, 8))) = int64(3289944948736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v34
	goto L3
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v49
	goto L110
L3:
	;
	v47 = F__ZN15start_new_transC2EP3THD(m, v21, l1)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v438 = v371
	goto L2
L5:
	;
	v409 = int32(m.ExcTag)
	v410 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2476, 1))))
	if v413 == int32(1) {
		goto L96
	} else {
		goto L97
	}
L6:
	;
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = int64(0)
	base.MemoryFill(m, v21+int32(3416), int32(0), int32(1304))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3972, 4))) = int32(3)
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630456, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3436, 8))) = v60
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630488, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3460, 8))) = v63
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3444, 8))) = v63
	goto L7
L7:
	;
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v21+int32(4172), int32(2), base.I32_wrap_i64(v60), base.I32_wrap_i64(v63), int32(3), int32(1), int32(8595233), int32(2687))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L4
L9:
	;
	v389 = int32(m.ExcTag)
	v390 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v49
	F__ZN15start_new_transD2Ev(m, v47)
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L5
	} else {
		goto L95
	}
L10:
	;
	v79 = F__Z27open_system_tables_for_readP3THDP10TABLE_LIST(m, l1, v21+int32(3416))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v82 = v33 & int32(2)
	if v79 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v47)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L9
	} else {
		goto L94
	}
L13:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v365&int32(-3) | v82
	v371 = int32(-2)
	goto L12
L14:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3564, 4)))
	v86 = F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def(m, int32(18559256), v84, int32(16766348))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	if v86 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v88 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, l1)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L9
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3564, 4)))
	if v90 == int32(0) {
		goto L13
	} else {
		goto L20
	}
L19:
	;
	goto L13
L20:
	;
	v93 = F__ZNK10Sp_handler19db_find_routine_auxEP3THDPK23Database_qualified_nameP5TABLE(m, l0, l2, v90)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L9
	} else {
		goto L21
	}
L21:
	;
	if v93 != 0 {
		v352 = int32(-1)
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v357&int32(-3) | v82
	v362 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, l1)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L9
	} else {
		goto L93
	}
L23:
	;
	v96 = int32(-5)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 588, 4)))
	if base.Ui32(v98) < base.Ui32(int32(22)) {
		v352 = v96
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v102 = v21 + int32(3376)
	v103 = m.G0
	v105 = v103 - int32(16)
	m.G0 = v105
	v107 = int32(1)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 116, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 20, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v113 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v109, v110, v105+int32(8))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L9
	} else {
		goto L26
	}
L25:
	;
	m.G0 = v105 + int32(16)
	if v178 != 0 {
		v352 = v96
		goto L22
	} else {
		goto L47
	}
L26:
	;
	if v113 != 0 {
		v178 = v107
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	v120 = (v116 - int32(77)) & int32(255)
	if base.Ui32(v120) <= base.Ui32(int32(5)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16767708, 1))))
	v125 = v123
	goto L30
L29:
	;
	v125 = int32(1)
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 16, 4))) = v125
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 116, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 24, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v132 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v128, v129, v105+int32(8))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L9
	} else {
		goto L31
	}
L31:
	;
	if v132 != 0 {
		v178 = v107
		goto L25
	} else {
		goto L32
	}
L32:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 12, 1))) = uint8(base.B2i32(v135 != int32(78)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 116, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 28, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v144 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v140, v141, v105+int32(8))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L9
	} else {
		goto L33
	}
L33:
	;
	if v144 != 0 {
		v178 = v107
		goto L25
	} else {
		goto L34
	}
L34:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v149 == int32(73) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v152 = int32(1)
	goto L37
L36:
	;
	v152 = int32(2)
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4))) = v152
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 116, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 80, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v159 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v155, v156, v105+int32(8))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L9
	} else {
		goto L38
	}
L38:
	;
	if v159 != 0 {
		v178 = v107
		goto L25
	} else {
		goto L39
	}
L39:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
	if v165 == int32(71) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v168 = int32(2)
	goto L42
L41:
	;
	v168 = int32(0)
	goto L42
L42:
	;
	if v165 == int32(78) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v171 = int32(1)
	goto L45
L44:
	;
	v171 = v168
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 20, 4))) = v171
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 116, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 60, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v176 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v174, v175, v102)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L9
	} else {
		goto L46
	}
L46:
	;
	v178 = v176
	goto L25
L47:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 116, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 44, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v188 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v184, v185, v21+int32(3416))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L9
	} else {
		goto L48
	}
L48:
	;
	if v188 != 0 {
		v352 = v96
		goto L22
	} else {
		goto L49
	}
L49:
	;
	v191 = v21 + int32(2440)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3416, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3420, 4)))
	v199 = F_strrchr(m, v192, int32(64))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = v192
	if v199 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2440, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2444, 4)))
	v242 = v240 + v241
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))))
	if v243 != 0 {
		goto L64
	} else {
		goto L65
	}
L51:
	;
	if base.Ui32(int32(385)) <= base.Ui32(v228) {
		goto L58
	} else {
		goto L59
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v193
	v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 8, 8))) = v205
	v228 = v193
	v229 = base.I32_wrap_i64(int64(base.Ui64(v205) >> (uint(int64(32)) % 64)))
	goto L51
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 8, 4))) = v199 + int32(1)
	v213 = v199 - v192
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v213
	v217 = v193 + (v213 ^ int32(-1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 12, 4))) = v217
	if v192 == v199 {
		v226 = v217
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v228 = v213
	v229 = v226
	goto L51
L56:
	;
	if v217 != 0 {
		v226 = v217
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18559344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 8, 8))) = v221
	v226 = base.I32_wrap_i64(int64(base.Ui64(v221) >> (uint(int64(32)) % 64)))
	goto L55
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = int32(384)
	goto L60
L59:
	;
	goto L60
L60:
	;
	if base.Ui32(int32(256)) <= base.Ui32(v229) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 12, 4))) = int32(255)
	goto L63
L62:
	;
	goto L63
L63:
	;
	goto L50
L64:
	;
	v244 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v244)
	goto L66
L65:
	;
	goto L66
L66:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 116, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 32, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v251 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v247, v248, v21+int32(3416))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L9
	} else {
		goto L67
	}
L67:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 24, 4)))
	v255 = m.T0[v254].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L9
	} else {
		goto L69
	}
L68:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 116, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 40, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v274 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v270, v271, v21+int32(3400))
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L9
	} else {
		goto L75
	}
L69:
	;
	if v255 != int32(1) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3408, 8))) = v260
	goto L68
L71:
	;
	goto L72
L72:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 116, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 36, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v267 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v263, v264, v21+int32(3408))
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L9
	} else {
		goto L73
	}
L73:
	;
	if v267 != 0 {
		v352 = v96
		goto L22
	} else {
		goto L74
	}
L74:
	;
	goto L68
L75:
	;
	if v274 != 0 {
		v352 = v96
		goto L22
	} else {
		goto L76
	}
L76:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 116, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 52, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 116, 4)))
	v280 = m.T0[v279].(func(*base.Module, int32) int64)(m, v277)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L9
	} else {
		goto L77
	}
L77:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 116, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 48, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 116, 4)))
	v286 = m.T0[v285].(func(*base.Module, int32) int64)(m, v283)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L9
	} else {
		goto L78
	}
L78:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 116, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 56, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 116, 4)))
	v292 = m.T0[v291].(func(*base.Module, int32) int64)(m, v289)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L9
	} else {
		goto L79
	}
L79:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 116, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 84, 4)))
	v297 = v21 + int32(2456)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 132, 4)))
	v302 = m.T0[v301].(func(*base.Module, int32, int32, int32) int32)(m, v295, v297, v297)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L9
	} else {
		goto L80
	}
L80:
	;
	if v302 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2476, 1))))
	if v308 == int32(1) {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	goto L83
L83:
	;
	v326 = F__ZN8Sql_path9from_textERK16system_variablesP6String(m, v29, l1+int32(1800), v21+int32(2456))
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L9
	} else {
		goto L88
	}
L84:
	;
	v311 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2476, 1))) = uint8(v311)
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2460, 4)))
	F_my_free(m, v313)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L9
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2464, 8))) = int64(14)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2460, 4))) = int32(8798808)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2456, 4))) = v307
	goto L83
L87:
	;
	goto L86
L88:
	;
	v328 = F__ZN27Stored_routine_creation_ctx12load_from_dbEP3THDPK23Database_qualified_nameP5TABLE(m, l1, l2, v90)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L9
	} else {
		goto L89
	}
L89:
	;
	v330 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, l1)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L9
	} else {
		goto L90
	}
L90:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v47)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L9
	} else {
		goto L91
	}
L91:
	;
	v345 = F__ZNK10Sp_handler15db_load_routineEP3THDPK23Database_qualified_namePP7sp_headyRK8Sql_pathRK25st_mysql_const_lex_stringSD_SD_RK14st_sp_chisticsRK6AUTHIDxxP10sp_packageP27Stored_program_creation_ctx(m, l0, l1, l2, l3, v292, v29, v21+int32(3416), v21+int32(3408), v21+int32(3400), v21+int32(3376), v21+int32(2440), v286, v280, int32(0), v328)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L9
	} else {
		goto L92
	}
L92:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v347&int32(-3) | v82
	v438 = v345
	goto L2
L93:
	;
	v371 = v352
	goto L12
L94:
	;
	goto L8
L95:
	;
	{
		m.ExcTag = uint32(v389)
		m.ExcVals[0] = uint64(v390)
		m.ExcPending = 1
	}
	goto L5
L96:
	;
	v416 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2476, 1))) = uint8(v416)
	goto L99
L97:
	;
	goto L98
L98:
	;
	goto L105
L99:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2460, 4)))
	F_my_free(m, v418)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	goto L98
L101:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	goto L100
L103:
	;
	return int32(0)
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L105:
	;
	F__ZN8Sql_path4freeEv(m, v29)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	{
		m.ExcTag = uint32(v409)
		m.ExcVals[0] = uint64(v410)
		m.ExcPending = 1
	}
	goto L103
L107:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L103
	} else {
		goto L109
	}
L108:
	;
	goto L106
L109:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L110:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2420, 4)))
	if v448 != 0 {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2476, 1))))
	if v462 == int32(1) {
		goto L119
	} else {
		goto L120
	}
L112:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L103
	} else {
		goto L118
	}
L113:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v47)
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L112
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	F_free_root(m, v47+int32(2324), int32(0))
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L112
	} else {
		goto L117
	}
L116:
	;
	goto L115
L117:
	;
	goto L111
L118:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L119:
	;
	v465 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2476, 1))) = uint8(v465)
	goto L122
L120:
	;
	goto L121
L121:
	;
	goto L127
L122:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2460, 4)))
	F_my_free(m, v467)
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	goto L121
L124:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L103
	} else {
		goto L126
	}
L125:
	;
	goto L123
L126:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L127:
	;
	F__ZN8Sql_path4freeEv(m, v29)
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	m.G0 = v21 + int32(4720)
	return v438
L129:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L103
	} else {
		goto L131
	}
L130:
	;
	goto L128
L131:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK10Sp_handler19db_find_routine_auxEP3THDPK23Database_qualified_nameP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	v7 = m.G0
	v9 = v7 - int32(3168)
	m.G0 = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
	if base.Ui32(v12) <= base.Ui32(v15) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4)))
		v23 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, v17, v18, v19, int32(18519724))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 4)))
			v34 = m.T0[v33].(func(*base.Module, int32, int32, int32, int32) int32)(m, v28, v29, v30, int32(18519724))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4)))
				v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 72, 4)))
					v46 = m.T0[v45].(func(*base.Module, int32, int64, int32) int32)(m, v37, base.I64_extend_i32_u(v40), int32(1))
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
						F__Z8key_copyPhPKhPK6st_keyjb(m, v9, v48, v49, v50, int32(0))
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return int32(0)
						} else {
							v54 = int32(-1)
							v55 = int32(0)
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
							v60 = F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m, v56, v57, v55, v9, v54)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return int32(0)
							} else {
								if v60 != 0 {
									v62 = v54
								} else {
									v62 = v55
								}
								v64 = v62
								m.G0 = v9 + int32(3168)
								return v64
							}
						}
					}
				}
			}
		}
	} else {
		v64 = int32(-1)
		m.G0 = v9 + int32(3168)
		return v64
	}
}
func F__ZNK10Sp_handler25sp_clone_and_link_routineEP3THDPK23Database_qualified_nameP7sp_head(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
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
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v97 int64
	_ = v97
	var v110 int64
	_ = v110
	var v111 int64
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 8))) = v14
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = v16
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(18519724)
	v22, v22__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v11, int32(12), v22, v22__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 2))) = uint16(v5)
	v30 = F__ZN13Binary_string10real_allocEm(m, v9+int32(-52), int32(64))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		return int32(0)
	} else {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 456, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v35
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 500, 4)))
		if v37 != 0 {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 488, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 56, 4)))
			v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, l0, l1)
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				v118 = int32(m.ExcTag)
				v119 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
				if v122 == int32(1) {
					v125 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v125)
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
					F_my_free(m, v127)
					mBase = m.M
					v129 = m.ExcPending
					if v129 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v135 = m.ExcPending
						if v135 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v118)
							m.ExcVals[0] = uint64(v119)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v118)
						m.ExcVals[0] = uint64(v119)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if base.Ui32(v41) < base.Ui32(v38) {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 60, 4)))
					m.T0[v45].(func(*base.Module, int32, int32, int32))(m, l0, l1, l3)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						v118 = int32(m.ExcTag)
						v119 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
						if v122 == int32(1) {
							v125 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v125)
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							F_my_free(m, v127)
							mBase = m.M
							v129 = m.ExcPending
							if v129 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v135 = m.ExcPending
								if v135 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v118)
									m.ExcVals[0] = uint64(v119)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v118)
								m.ExcVals[0] = uint64(v119)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v148 = int32(0)
						v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
						if v153 == int32(1) {
							v156 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v156)
							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							F_my_free(m, v158)
							mBase = m.M
							v160 = m.ExcPending
							if v160 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v166 = m.ExcPending
								if v166 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v11 - int32(-64)
								return v148
							}
						} else {
							m.G0 = v11 - int32(-64)
							return v148
						}
					}
				} else {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 500, 4)))
					v148 = v49
					v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
					if v153 == int32(1) {
						v156 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v156)
						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
						F_my_free(m, v158)
						mBase = m.M
						v160 = m.ExcPending
						if v160 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v166 = m.ExcPending
							if v166 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v11 - int32(-64)
							return v148
						}
					} else {
						m.G0 = v11 - int32(-64)
						return v148
					}
				}
			}
		} else {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 504, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 488, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 56, 4)))
			v54 = m.T0[v53].(func(*base.Module, int32, int32) int32)(m, l0, l1)
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				v118 = int32(m.ExcTag)
				v119 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
				if v122 == int32(1) {
					v125 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v125)
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
					F_my_free(m, v127)
					mBase = m.M
					v129 = m.ExcPending
					if v129 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v135 = m.ExcPending
						if v135 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v118)
							m.ExcVals[0] = uint64(v119)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v118)
						m.ExcVals[0] = uint64(v119)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v58 = v51 + int32(1)
				if base.Ui32(v54) < base.Ui32(v58) {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 60, 4)))
					m.T0[v60].(func(*base.Module, int32, int32, int32))(m, l0, l1, l3)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						v118 = int32(m.ExcTag)
						v119 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
						if v122 == int32(1) {
							v125 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v125)
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							F_my_free(m, v127)
							mBase = m.M
							v129 = m.ExcPending
							if v129 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v135 = m.ExcPending
								if v135 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v118)
									m.ExcVals[0] = uint64(v119)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v118)
								m.ExcVals[0] = uint64(v119)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v148 = int32(0)
						v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
						if v153 == int32(1) {
							v156 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v156)
							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							F_my_free(m, v158)
							mBase = m.M
							v160 = m.ExcPending
							if v160 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v166 = m.ExcPending
								if v166 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v11 - int32(-64)
								return v148
							}
						} else {
							m.G0 = v11 - int32(-64)
							return v148
						}
					}
				} else {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 24, 4)))
					v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						v118 = int32(m.ExcTag)
						v119 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
						if v122 == int32(1) {
							v125 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v125)
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							F_my_free(m, v127)
							mBase = m.M
							v129 = m.ExcPending
							if v129 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v135 = m.ExcPending
								if v135 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v118)
									m.ExcVals[0] = uint64(v119)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v118)
								m.ExcVals[0] = uint64(v119)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v65 == int32(1) {
							F__ZNK7sp_head15sp_returns_typeEP3THDR6String(m, l3, l1, v9+int32(-56))
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								v118 = int32(m.ExcTag)
								v119 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
								if v122 == int32(1) {
									v125 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v125)
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									F_my_free(m, v127)
									mBase = m.M
									v129 = m.ExcPending
									if v129 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v135 = m.ExcPending
										if v135 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v118)
											m.ExcVals[0] = uint64(v119)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v118)
										m.ExcVals[0] = uint64(v119)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 8))) = v73
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 4)))
								if v75 != 0 {
									v76 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 2557, 1))) = uint8(v76)
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 32, 4)))
									v83 = v81 + v76
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = base.I32_wrap_i64(int64(base.Ui64(v18)>>(uint(int64(32))%64))) - v83
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = base.I32_wrap_i64(v18) + v83
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 4)))
									v92 = v89
								} else {
									v92 = int32(0)
								}
								v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 384, 8)))
								v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 472, 8)))
								v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 480, 8)))
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 456, 4)))
								v113 = F__ZNK10Sp_handler15db_load_routineEP3THDPK23Database_qualified_namePP7sp_headyRK8Sql_pathRK25st_mysql_const_lex_stringSD_SD_RK14st_sp_chisticsRK6AUTHIDxxP10sp_packageP27Stored_program_creation_ctx(m, l0, l1, v9+int32(-32), v9+int32(-4), v97, l3+int32(252), l3+int32(404), v9+int32(-16), l3+int32(412), l3+int32(228), l3+int32(436), v110, v111, v92, v112)
								mBase = m.M
								v114 = m.ExcPending
								if v114 != 0 {
									v118 = int32(m.ExcTag)
									v119 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
									if v122 == int32(1) {
										v125 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v125)
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
										F_my_free(m, v127)
										mBase = m.M
										v129 = m.ExcPending
										if v129 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v135 = m.ExcPending
											if v135 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v118)
												m.ExcVals[0] = uint64(v119)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v118)
											m.ExcVals[0] = uint64(v119)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 4)))
									if v137 != 0 {
										v138 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 2557, 1))) = uint8(v138)
									} else {
									}
									if v113 != 0 {
										v148 = int32(0)
									} else {
										v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 504, 4)))
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 492, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 496, 4))) = l3
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 488, 4))) = v58
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 500, 4))) = v142
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 504, 4))) = v142
										v148 = v142
									}
									v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
									if v153 == int32(1) {
										v156 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v156)
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
										F_my_free(m, v158)
										mBase = m.M
										v160 = m.ExcPending
										if v160 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v166 = m.ExcPending
											if v166 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v11 - int32(-64)
											return v148
										}
									} else {
										m.G0 = v11 - int32(-64)
										return v148
									}
								}
							}
						} else {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 4)))
							if v75 != 0 {
								v76 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 2557, 1))) = uint8(v76)
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 32, 4)))
								v83 = v81 + v76
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = base.I32_wrap_i64(int64(base.Ui64(v18)>>(uint(int64(32))%64))) - v83
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = base.I32_wrap_i64(v18) + v83
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 4)))
								v92 = v89
							} else {
								v92 = int32(0)
							}
							v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 384, 8)))
							v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 472, 8)))
							v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 480, 8)))
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 456, 4)))
							v113 = F__ZNK10Sp_handler15db_load_routineEP3THDPK23Database_qualified_namePP7sp_headyRK8Sql_pathRK25st_mysql_const_lex_stringSD_SD_RK14st_sp_chisticsRK6AUTHIDxxP10sp_packageP27Stored_program_creation_ctx(m, l0, l1, v9+int32(-32), v9+int32(-4), v97, l3+int32(252), l3+int32(404), v9+int32(-16), l3+int32(412), l3+int32(228), l3+int32(436), v110, v111, v92, v112)
							mBase = m.M
							v114 = m.ExcPending
							if v114 != 0 {
								v118 = int32(m.ExcTag)
								v119 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
								if v122 == int32(1) {
									v125 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v125)
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									F_my_free(m, v127)
									mBase = m.M
									v129 = m.ExcPending
									if v129 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v135 = m.ExcPending
										if v135 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v118)
											m.ExcVals[0] = uint64(v119)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v118)
										m.ExcVals[0] = uint64(v119)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 4)))
								if v137 != 0 {
									v138 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 2557, 1))) = uint8(v138)
								} else {
								}
								if v113 != 0 {
									v148 = int32(0)
								} else {
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 504, 4)))
									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 492, 4))) = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 496, 4))) = l3
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 488, 4))) = v58
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 500, 4))) = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 504, 4))) = v142
									v148 = v142
								}
								v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
								if v153 == int32(1) {
									v156 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v156)
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									F_my_free(m, v158)
									mBase = m.M
									v160 = m.ExcPending
									if v160 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v166 = m.ExcPending
										if v166 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v11 - int32(-64)
										return v148
									}
								} else {
									m.G0 = v11 - int32(-64)
									return v148
								}
							}
						}
					}
				}
			}
		}
	}
}
