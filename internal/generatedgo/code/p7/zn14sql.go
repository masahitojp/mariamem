package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Sql_cmd_delete13prepare_innerEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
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
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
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
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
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
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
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
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v285 int64
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int64
	_ = v292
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
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v469 int32
	_ = v469
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v527 int64
	_ = v527
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v544 int32
	_ = v544
	v15 = m.G0
	v17 = v15 - int32(128)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 132, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 324, 4)))
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 8)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4644, 1))))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3084, 4)))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1200, 1))))
	F__Z36read_statistics_for_tables_if_neededP3THDP10TABLE_LIST(m, l1, v21)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547476, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7164, 8))) = base.I64_rotl(v32, int64(32))
	v36 = int32(1)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v39 = F__Z20mysql_handle_derivedP3LEXj(m, v37, v36)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	m.G0 = v17 + int32(128)
	return v544
L4:
	;
	if v39 != 0 {
		v544 = v36
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v43 = F__Z20mysql_handle_derivedP3LEXj(m, v41, int32(16))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	if v43 != 0 {
		v544 = v36
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v47 = F__Z20mysql_handle_derivedP3LEXj(m, v45, int32(2))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if v47 != 0 {
		v544 = v36
		goto L3
	} else {
		goto L9
	}
L9:
	;
	goto L10
L10:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v51 = F_alloc_root(m, v49, int32(80))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v51 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v544 = v36
	goto L3
L16:
	;
	goto L17
L17:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4156, 4)))
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 1))) = uint8(v65)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 28, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(16783284)
	v73, v73__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v51, int32(48), v73, v73__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 2))) = uint16(v65)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 64, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 68, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 71, 4))) = v65
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v85 = v64 << (uint(int32(2)) % 32)
	v86 = F_alloc_root(m, v83, v85)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L1
	} else {
		goto L19
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 40, 4))) = v86
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 20, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 64, 4)))
	v99 = v97 * int32(120)
	v100 = F_alloc_root(m, v96, v99)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L1
	} else {
		goto L23
	}
L19:
	;
	if v86 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	if v85 == int32(0) {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	base.MemoryFill(m, v86, int32(0), v85)
	goto L18
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 36, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v51
	v110 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 1))) = uint8(v110)
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
	if v113 != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	if v100 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	if v99 == int32(0) {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	base.MemoryFill(m, v100, int32(0), v99)
	goto L22
L26:
	;
	v162 = v20 + int32(44)
	v164 = v20 + int32(232)
	v166 = v20 + int32(280)
	v169 = F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb(m, l1, v162, v164, v21, v166, int32(0), int32(1))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L1
	} else {
		goto L50
	}
L27:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 576, 1))))
	if v114 == int32(1) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	if v134 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L29:
	;
	v134 = v132
	goto L28
L30:
	;
	v117 = v21
	goto L33
L31:
	;
	goto L32
L32:
	;
	v132 = int32(0)
	goto L29
L33:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 244, 4)))
	if v118 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L32
L35:
	;
	v134 = int32(1)
	goto L28
L36:
	;
	goto L37
L37:
	;
	v122 = int32(1)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 132, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 320, 4)))
	if v124 != v122 {
		v132 = v122
		goto L29
	} else {
		goto L38
	}
L38:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 324, 4)))
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 576, 1))))
	if v128 != 0 {
		v117 = v127
		goto L33
	} else {
		goto L39
	}
L39:
	;
	goto L34
L40:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 116, 4))) = int32(8773444)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 4))) = v137
	F_my_error(m, int32(1288), int32(0), v17+int32(112))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L1
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
	if v147 != 0 {
		goto L26
	} else {
		goto L44
	}
L43:
	;
	v544 = v110
	goto L3
L44:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4)))
	if v148 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 528, 1))))
	if v149 != 0 {
		goto L26
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 380, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 388, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 100, 4))) = v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4))) = v150
	F_my_error(m, int32(1395), int32(0), v17+int32(96))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L1
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	v544 = v110
	goto L3
L50:
	;
	if v169 != 0 {
		v544 = v110
		goto L3
	} else {
		goto L51
	}
L51:
	;
	v171 = int32(0)
	v173 = F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb(m, l1, v162, v164, v21, v166, v171, v171)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L1
	} else {
		goto L52
	}
L52:
	;
	if v173 != 0 {
		v544 = v110
		goto L3
	} else {
		goto L53
	}
L53:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
	if v175 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4160, 1))))
	goto L94
L55:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 468, 4)))
	if v176 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1192, 4)))
	if v199 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L57:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4)))
	if v179 == int32(0) {
		goto L56
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4644, 1))))
	if v183 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L59
L61:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 12, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 828, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = v189
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(4207), int32(8519065), v17+int32(80))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L1
	} else {
		goto L64
	}
L62:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4732, 4)))
	if v184 != 0 {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v185 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))) = uint8(v185)
	goto L56
L64:
	;
	goto L56
L65:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
	if v213 != 0 {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 481, 1))))
	if v202 == int32(0) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 64, 4))) = v205
	F_my_error(m, int32(1965), int32(0), v17-int32(-64))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L1
	} else {
		goto L68
	}
L68:
	;
	v544 = v110
	goto L3
L69:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1240, 4)))
	if v241 != 0 {
		goto L78
	} else {
		goto L79
	}
L70:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v216 = F__Z12unique_tableP3THDP10TABLE_LISTS2_j(m, l1, v21, v214, int32(0))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L1
	} else {
		goto L71
	}
L71:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 481, 1))))
	v220 = v218 & int32(16)
	if v216|v220 == int32(0) {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	if v220 != 0 {
		goto L69
	} else {
		goto L73
	}
L73:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4644, 1))))
	if v225 != 0 {
		goto L69
	} else {
		goto L74
	}
L74:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4732, 4)))
	if v226 != 0 {
		goto L69
	} else {
		goto L75
	}
L75:
	;
	v227 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))) = uint8(v227)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 132, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 396, 4)))
	if v231 == int32(0) {
		goto L69
	} else {
		goto L76
	}
L76:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 436, 4)))
	if v234 != 0 {
		goto L69
	} else {
		goto L77
	}
L77:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 396, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 404, 4))) = v230 + int32(400)
	goto L69
L78:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 481, 1))))
	if v242 != 0 {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L80
L80:
	;
	v253 = F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST(m, v20, l1, v21)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L1
	} else {
		goto L87
	}
L81:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4))) = v243
	F_my_error(m, int32(1965), int32(0), v17+int32(48))
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L1
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v251 = F__ZN13st_select_lex18period_setup_condsEP3THDP10TABLE_LIST(m, v20, l1, v21)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L1
	} else {
		goto L85
	}
L84:
	;
	v544 = v110
	goto L3
L85:
	;
	if v251 != 0 {
		v544 = v110
		goto L3
	} else {
		goto L86
	}
L86:
	;
	goto L80
L87:
	;
	if v253 != 0 {
		v544 = v110
		goto L3
	} else {
		goto L88
	}
L88:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1240, 4)))
	if v255 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v260 = F__Z12unique_tableP3THDP10TABLE_LISTS2_j(m, l1, v21, v258, int32(0))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L1
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v264 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 1))) = uint8(v264)
	goto L54
L92:
	;
	if v260 == int32(0) {
		goto L54
	} else {
		goto L93
	}
L93:
	;
	goto L91
L94:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v271 = F_alloc_root(m, v269, int32(960))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	if v271 == int32(0) {
		v544 = v110
		goto L3
	} else {
		goto L99
	}
L96:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L1
	} else {
		goto L98
	}
L97:
	;
	goto L95
L98:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L99:
	;
	if v268 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v285 = v22 | int64(4)
	goto L102
L101:
	;
	v285 = v22
	goto L102
L102:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v289 = F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result(m, v271, l1, l0+int32(60), v285|int64(37383395344512), v288)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L1
	} else {
		goto L103
	}
L103:
	;
	v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547464, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7164, 8))) = base.I64_rotl(v292, int64(32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 144, 4))) = v289
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 4528, 8))) = int64(0)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 396, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 400, 4)))
	v303 = int32(0)
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v310 = F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit(m, v289, v21, v300, v301, v302, v303, v303, v303, v303, v20, v307+int32(120))
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L1
	} else {
		goto L105
	}
L104:
	;
	if v285&int64(4) != int64(0) {
		goto L174
	} else {
		goto L175
	}
L105:
	;
	if v310 != 0 {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
	if v312 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	if v26&int32(2) != 0 {
		goto L165
	} else {
		goto L166
	}
L108:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1240, 4)))
	if v450 == int32(0) {
		goto L107
	} else {
		goto L157
	}
L109:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 264, 4)))
	if v315 == int32(0) {
		goto L108
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 132, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 496, 4))) = v323 | int32(262144)
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 12, 4)))
	if v327 != 0 {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	v318 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))) = uint8(v318)
	goto L111
L113:
	;
	if v25 != 0 {
		goto L127
	} else {
		goto L128
	}
L114:
	;
	v329 = v327
	goto L117
L115:
	;
	goto L116
L116:
	;
	goto L113
L117:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 1412, 4)))
	if v330 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	goto L116
L119:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4)))
	if v345 != 0 {
		v329 = v345
		goto L117
	} else {
		goto L126
	}
L120:
	;
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 481, 1))))
	if v333 == int32(0) {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 12, 4)))
	if v336 == int32(0) {
		goto L119
	} else {
		goto L122
	}
L122:
	;
	v339 = v336
	goto L123
L123:
	;
	F__ZN13st_select_lex18set_unique_excludeEv(m, v339)
	mBase = m.M
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	if v342 != 0 {
		v339 = v342
		goto L123
	} else {
		goto L125
	}
L124:
	;
	goto L119
L125:
	;
	goto L124
L126:
	;
	goto L118
L127:
	;
	v356 = v25
	goto L130
L128:
	;
	goto L129
L129:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 132, 4)))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 496, 4))) = v431 & int32(-262145)
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
	if v435 != 0 {
		goto L107
	} else {
		goto L156
	}
L130:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 176, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 148, 4))) = v363
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 481, 1))))
	if v365&int32(16) != 0 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	goto L129
L132:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 380, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 388, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = v369
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v368
	F_my_error(m, int32(1395), int32(0), v17+int32(32))
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L1
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 576, 1))))
	if v378 == int32(1) {
		goto L139
	} else {
		goto L140
	}
L135:
	;
	v544 = v110
	goto L3
L136:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	if v414 != 0 {
		v356 = v414
		goto L130
	} else {
		goto L155
	}
L137:
	;
	if v398 != 0 {
		goto L149
	} else {
		goto L150
	}
L138:
	;
	v398 = v396
	goto L137
L139:
	;
	v381 = v362
	goto L142
L140:
	;
	goto L141
L141:
	;
	v396 = int32(0)
	goto L138
L142:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 244, 4)))
	if v382 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	goto L141
L144:
	;
	v398 = int32(1)
	goto L137
L145:
	;
	goto L146
L146:
	;
	v386 = int32(1)
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 132, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 320, 4)))
	if v388 != v386 {
		v396 = v386
		goto L138
	} else {
		goto L147
	}
L147:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 324, 4)))
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 576, 1))))
	if v392 != 0 {
		v381 = v391
		goto L142
	} else {
		goto L148
	}
L148:
	;
	goto L143
L149:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 176, 4)))
	v400 = F__Z17check_key_in_viewP3THDP10TABLE_LIST(m, l1, v399)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L1
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = int32(8773444)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v404
	F_my_error(m, int32(1288), int32(0), v17+int32(16))
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L1
	} else {
		goto L154
	}
L152:
	;
	if v400 == int32(0) {
		goto L136
	} else {
		goto L153
	}
L153:
	;
	goto L151
L154:
	;
	v544 = v110
	goto L3
L155:
	;
	goto L131
L156:
	;
	goto L108
L157:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1256, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 284, 4)))
	v456 = m.T0[v455].(func(*base.Module, int32) int32)(m, v453)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L1
	} else {
		goto L158
	}
L158:
	;
	if v456 != 0 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1264, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 284, 4)))
	v461 = m.T0[v460].(func(*base.Module, int32) int32)(m, v458)
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L1
	} else {
		goto L162
	}
L160:
	;
	goto L161
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(8768617)
	F_my_error(m, int32(1487), int32(0), v17)
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L1
	} else {
		goto L164
	}
L162:
	;
	if v461 != 0 {
		goto L107
	} else {
		goto L163
	}
L163:
	;
	goto L161
L164:
	;
	v544 = v110
	goto L3
L165:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4)))
	v487 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 533, 1))) = uint8(v487)
	goto L167
L166:
	;
	goto L167
L167:
	;
	v489 = F__Z22setup_returning_fieldsP3THDP10TABLE_LIST(m, l1, v21)
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L1
	} else {
		goto L168
	}
L168:
	;
	if v489 != 0 {
		goto L104
	} else {
		goto L169
	}
L169:
	;
	v491 = F__Z13setup_ftfuncsP13st_select_lex(m, v20)
	mBase = m.M
	v492 = m.ExcPending
	if v492 != 0 {
		goto L1
	} else {
		goto L170
	}
L170:
	;
	if v491 != 0 {
		goto L104
	} else {
		goto L171
	}
L171:
	;
	v493 = int32(0)
	if v24&int32(1) == v493 {
		v544 = v493
		goto L3
	} else {
		goto L172
	}
L172:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 16, 4)))
	v504 = m.T0[v503].(func(*base.Module, int32, int32, int32) int32)(m, v498, v23+int32(1968), int32(0))
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L1
	} else {
		goto L173
	}
L173:
	;
	v544 = v493
	goto L3
L174:
	;
	v544 = base.B2i32(v310 != int32(0))
	goto L3
L175:
	;
	goto L176
L176:
	;
	v527 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547404, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7164, 8))) = base.I64_rotl(v527, int64(32))
	v531 = F__ZN13st_select_lex7cleanupEv(m, v20)
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L1
	} else {
		goto L177
	}
L177:
	;
	if v531|v310 != 0 {
		v544 = v110
		goto L3
	} else {
		goto L178
	}
L178:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 556, 4)))
	v544 = base.B2i32(v535 == int32(5))
	goto L3
}
func F__ZN14Sql_cmd_update42processing_as_multitable_update_prohibitedEP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 396, 4)))
	if v5 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 436, 4)))
		if v7 != 0 {
			v11 = int32(1)
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4732, 4)))
			v11 = base.B2i32(v8 != int32(0))
		}
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4732, 4)))
		v11 = base.B2i32(v8 != int32(0))
	}
	return v11
}
