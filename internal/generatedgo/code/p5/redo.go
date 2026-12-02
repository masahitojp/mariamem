package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_exec_REDO_LOGREC_COMMIT(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int64
	_ = v16
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53, v53__h uint64
	_, _ = v53, v53__h
	v3, v3__h = 0x0, 0x0
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))))
	v12 = v10 << (uint(int32(5)) % 32)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394304, 0, 4)))
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v14)), 24, 8)))
	if v16 == int64(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v10
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
		F_tprint(m, v21, int32(8931760), v8)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394304, 0, 4)))
			v29 = v28 + v12
			v30, v30__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v29, int32(0), v30, v30__h)
			base.Simd_p_v128_store(m, v29, int32(16), v3, v3__h)
			m.G0 = v8 - int32(-64)
			return int32(0)
		}
	} else {
		v38 = F_longlong10_to_str(m, v16, v6+int32(-32), int32(-10))
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v6 + int32(-32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v10
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
		F_tprint(m, v44, int32(8937038), v6+int32(-48))
		mBase = m.M
		v49 = m.ExcPending
		if v49 != 0 {
			return int32(0)
		} else {
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394304, 0, 4)))
			v52 = v51 + v12
			v53, v53__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v52, int32(0), v53, v53__h)
			base.Simd_p_v128_store(m, v52, int32(16), v3, v3__h)
			m.G0 = v8 - int32(-64)
			return int32(0)
		}
	}
}
func F_exec_REDO_LOGREC_REDO_BITMAP_NEW_PAGE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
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
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v70 int64
	_ = v70
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v77 int64
	_ = v77
	var v80 int64
	_ = v80
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v84 int64
	_ = v84
	var v87 int64
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v106 int64
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v122 int64
	_ = v122
	var v124 int64
	_ = v124
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	var v166 int32
	_ = v166
	v2 = int32(0)
	v9 = F_get_MARIA_HA_from_REDO_record(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v166
L2:
	;
	return int32(0)
L3:
	;
	if v9 == int32(0) {
		v166 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 336, 1))))
	if v16&int32(2) != 0 {
		v166 = v2
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4)))
	if base.Ui32(v23) < base.Ui32(v21) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v36 != 0 {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4))) = v21
	v27 = int32(27394352)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v31 = F_my_realloc(m, v29, v21, int32(80))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L2
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v36 = v35
	goto L6
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4))) = v31
	v36 = v31
	goto L6
L11:
	;
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999208, 0, 8)))
	if v57 <= v55 {
		goto L18
	} else {
		goto L19
	}
L12:
	;
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v40 = l0 + int32(16)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v42 = F_translog_read_record(m, v37, int32(0), v41, v36)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L2
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v48, int32(8661284), int32(0))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L2
	} else {
		goto L17
	}
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v42 == v44 {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	return int32(1)
L18:
	;
	v59 = int32(1)
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394424, 0, 8)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v66 = v64 + int32(2)
	v67 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))))
	v70 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(6))), 0, 1))))
	v71 = int64(32)
	v73 = v67 | v70<<(uint(v71)%64)
	v74 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 5, 4))))
	v77 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(11))), 0, 1))))
	v80 = v74 | v77<<(uint(v71)%64)
	if base.Ui64(v80) < base.Ui64(v73) {
		v133 = v59
		goto L23
	} else {
		goto L24
	}
L19:
	;
	goto L20
L20:
	;
	v166 = int32(0)
	goto L1
L21:
	;
	if v154 != 0 {
		v166 = v59
		goto L1
	} else {
		goto L37
	}
L22:
	;
	v138 = m.G1
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(368))), 0, 4)))
	goto L35
L23:
	;
	v154 = v133
	goto L21
L24:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v83 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 2048, 4))))
	v84 = base.I64_rem_u_s(v73, v83)
	if v84 != int64(0) {
		v133 = v59
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v87 = base.I64_rem_u_s(v80, v83)
	if v87 != int64(0) {
		v133 = v59
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 336, 4))) = v90 | int32(1)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 2044, 4)))
	if v94 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 596, 4)))
	base.MemoryFill(m, v95, int32(0), v94)
	goto L29
L28:
	;
	goto L29
L29:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 596, 4)))
	v106 = v73
	goto L30
L30:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 1916, 4)))
	v110 = int32(0)
	v111 = int32(1)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 72, 4)))
	v119 = F_pagecache_write_part(m, v109, v82+int32(1880), v106, v110, v100, v111, v110, v111, v110, v110, int64(0), v110, v118)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L2
	} else {
		goto L32
	}
L31:
	;
	v124 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 2044, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 64, 8))) = v124 * (v80 + int64(1))
	v133 = int32(0)
	goto L23
L32:
	;
	if v119 != 0 {
		goto L22
	} else {
		goto L33
	}
L33:
	;
	v121 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 2048, 4))))
	v122 = v106 + v121
	if base.Ui64(v122) <= base.Ui64(v80) {
		v106 = v122
		goto L30
	} else {
		goto L34
	}
L34:
	;
	goto L31
L35:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	F__ma_set_fatal_error_with_share(m, v82, v142)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L2
	} else {
		goto L36
	}
L36:
	;
	v154 = int32(1)
	goto L21
L37:
	;
	goto L20
}
func F_exec_REDO_LOGREC_REDO_CREATE_TABLE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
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
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v170 int64
	_ = v170
	var v171 int64
	_ = v171
	var v176 int64
	_ = v176
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v226 int64
	_ = v226
	var v227 int64
	_ = v227
	var v228 int64
	_ = v228
	var v230 int64
	_ = v230
	var v231 int64
	_ = v231
	var v233 int64
	_ = v233
	var v235 int64
	_ = v235
	var v237 int64
	_ = v237
	var v240 int64
	_ = v240
	var v242 int64
	_ = v242
	var v244 int64
	_ = v244
	var v246 int64
	_ = v246
	var v249 int64
	_ = v249
	var v251 int64
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int64
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	v2 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(640)
	m.G0 = v12
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27394324, 0, 1))))
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(640)
	return v514
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v17, int32(8932852), int32(0))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4)))
	if base.Ui32(v28) < base.Ui32(v26) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	return int32(0)
L6:
	;
	v514 = v2
	goto L1
L7:
	;
	if v41 != 0 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4))) = v26
	v32 = int32(27394352)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v36 = F_my_realloc(m, v34, v26, int32(80))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v41 = v40
	goto L7
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4))) = v36
	v41 = v36
	goto L7
L12:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394308, 0, 4)))
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v67 = int32(0)
	v73 = v2
	goto L19
L13:
	;
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v45 = l0 + int32(16)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v47 = F_translog_read_record(m, v42, int32(0), v46, v41)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v53, int32(8661284), int32(0))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L5
	} else {
		goto L18
	}
L16:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v47 == v49 {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v514 = int32(1)
	goto L1
L19:
	;
	v74 = v60 + v67
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v75 == int32(0) {
		v118 = v73
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v118&int32(255) != 0 {
		goto L38
	} else {
		goto L39
	}
L21:
	;
	if base.Ui32(v67) < base.Ui32(int32(262140)) {
		v67 = v67 + int32(4)
		v73 = v118
		goto L19
	} else {
		goto L37
	}
L22:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1180, 4)))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	if v83 == int32(0) {
		v106 = v82
		v107 = v83
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v107-v106 != 0 {
		v118 = v73
		goto L21
	} else {
		goto L31
	}
L24:
	;
	goto L23
L25:
	;
	if v82 != v83 {
		v106 = v82
		v107 = v83
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v87 = int32(1)
	v91 = v79 + v87
	v92 = v63 + v87
	goto L27
L27:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
	if v96 == int32(0) {
		v106 = v95
		v107 = v96
		goto L24
	} else {
		goto L29
	}
L28:
	;
	v106 = v95
	v107 = v96
	goto L24
L29:
	;
	v99 = int32(1)
	if v95 == v96 {
		v91 = v91 + v99
		v92 = v92 + v99
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	F_prepare_table_for_close(m, v75, v61)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L5
	} else {
		goto L32
	}
L32:
	;
	v111 = F_maria_close(m, v75)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L5
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(0)
	if v111 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v116 = int32(1)
	goto L36
L35:
	;
	v116 = v73
	goto L36
L36:
	;
	v118 = v116
	goto L21
L37:
	;
	goto L20
L38:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	v127 = m.G1
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(368))), 0, 4)))
	goto L41
L39:
	;
	goto L40
L40:
	;
	v142 = F_maria_open(m, v63, int32(67108864), int32(32))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L5
	} else {
		goto L45
	}
L41:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 4))) = v63
	F_eprint(m, v126, int32(8625433), v12+int32(112))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L5
	} else {
		goto L42
	}
L42:
	;
	v514 = int32(1)
	goto L1
L43:
	;
	v510 = F_maria_close(m, v505)
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L5
	} else {
		goto L149
	}
L44:
	;
	v217 = F_strlen(m, v63)
	mBase = m.M
	v218 = v217 + v63
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 1, 1))))
	if v219 != 0 {
		goto L68
	} else {
		goto L69
	}
L45:
	;
	if v142 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v144 = int32(1)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1444, 4)))
	if v146 != v144 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	v201 = m.G1
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+int32(368))), 0, 4)))
	goto L66
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 100, 4))) = v146
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v152, int32(8866925), v12+int32(96))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L5
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 992, 1))))
	if v158 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v504 = v144
	v505 = v142
	goto L43
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = v63
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v164, int32(8934904), v12+int32(48))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L5
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 344, 8)))
	v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v171 <= v170 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v504 = int32(0)
	v505 = v142
	goto L43
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = v63
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = uint32(v170)
	v176 = int64(base.Ui64(v170) >> (uint(int64(32)) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = uint32(v176)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v180, int32(8934956), v12+int32(80))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L5
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 336, 1))))
	if v186&int32(2) != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v504 = int32(0)
	v505 = v142
	goto L43
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = v63
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v191, int32(8452434), v12-int32(-64))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L5
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v197 = F_maria_close(m, v142)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L5
	} else {
		goto L65
	}
L64:
	;
	v504 = v144
	v505 = v142
	goto L43
L65:
	;
	goto L44
L66:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v205
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v63
	F_tprint(m, v200, int32(8950032), v12+int32(32))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L5
	} else {
		goto L67
	}
L67:
	;
	goto L44
L68:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v221, int32(8639339), int32(0))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L5
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v227 = int64(48)
	v228 = int64(base.Ui64(v226) >> (uint(v227) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 36, 1))) = uint8(v228)
	v230 = int64(32)
	v231 = int64(base.Ui64(v226) >> (uint(v230) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 34, 2))) = uint16(v231)
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 37, 4))) = uint32(v233)
	v235 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v237 = int64(base.Ui64(v235) >> (uint(v227) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 43, 1))) = uint8(v237)
	v240 = int64(base.Ui64(v235) >> (uint(v230) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 41, 2))) = uint16(v240)
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 44, 4))) = uint32(v242)
	v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v246 = int64(base.Ui64(v244) >> (uint(v227) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 50, 1))) = uint8(v246)
	v249 = int64(base.Ui64(v244) >> (uint(v230) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 48, 2))) = uint16(v249)
	v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 51, 4))) = uint32(v251)
	v254 = v218 + int32(6)
	v255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 2, 2))))
	v256 = v254 + v255
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
	if v257 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L70
L72:
	;
	v280 = m.G0
	v282 = v280 - int32(688)
	m.G0 = v282
	v285 = v282 + int32(176)
	v296 = v63 - int32(1)
	v298 = v63
	goto L80
L73:
	;
	v260 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 2))))
	v261 = int32(1)
	v262 = F_strlen(m, v256)
	mBase = m.M
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+v256+v261)), 0, 1))))
	if v266 == int32(0) {
		goto L72
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v63
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v273, int32(8685781), v12+int32(16))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L5
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	v514 = int32(1)
	goto L1
L78:
	;
	v326 = int32(0)
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 172, 4)))
	if v327 == v326 {
		v396 = v326
		goto L96
	} else {
		goto L97
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(172))), 0, 4))) = v323 - v285
	goto L78
L80:
	;
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))))
	if v299 != int32(47) {
		goto L84
	} else {
		goto L85
	}
L81:
	;
	if v313 == int32(47) {
		goto L93
	} else {
		goto L94
	}
L82:
	;
	goto L81
L83:
	;
	v296 = v314
	v298 = v298 + int32(1)
	goto L80
L84:
	;
	if v299 != 0 {
		v314 = v296
		goto L83
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v314 = v298
	goto L83
L87:
	;
	v302 = int32(510)
	v305 = v296 - v63 + int32(1)
	if v302 <= v305 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v308 = v302
	goto L90
L89:
	;
	v308 = v305
	goto L90
L90:
	;
	v309 = F_strmake(m, v285, v63, v308)
	mBase = m.M
	if v309 == v285 {
		v323 = v285
		goto L79
	} else {
		goto L91
	}
L91:
	;
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309-int32(1))), 0, 1))))
	if v313 != 0 {
		goto L82
	} else {
		goto L92
	}
L92:
	;
	v323 = v309
	goto L79
L93:
	;
	v323 = v309
	goto L79
L94:
	;
	goto L95
L95:
	;
	v319 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 2))) = uint16(v319)
	v323 = v309 + int32(1)
	goto L79
L96:
	;
	m.G0 = v282 + int32(688)
	if v396 != 0 {
		v514 = v261
		goto L1
	} else {
		goto L118
	}
L97:
	;
	v331 = v282 + int32(176)
	v332 = int32(0)
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891752, 0, 4)))
	if v337 != 0 {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	if v362 != 0 {
		v396 = v326
		goto L96
	} else {
		goto L111
	}
L99:
	;
	goto L98
L100:
	;
	v362 = base.B2i32(v358 == int32(47))
	goto L99
L101:
	;
	if v335 != int32(126) {
		v358 = v335
		goto L100
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	if v335 != int32(126) {
		v358 = v335
		goto L100
	} else {
		goto L109
	}
L104:
	;
	v341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 1, 1))))
	if v341 != int32(47) {
		v358 = int32(126)
		goto L100
	} else {
		goto L105
	}
L105:
	;
	if v331 == v337 {
		v362 = v332
		goto L99
	} else {
		goto L106
	}
L106:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
	if v345 != int32(126) {
		v358 = v345
		goto L100
	} else {
		goto L107
	}
L107:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 1, 1))))
	if v349 != int32(47) {
		v358 = int32(126)
		goto L100
	} else {
		goto L108
	}
L108:
	;
	v362 = v332
	goto L99
L109:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 1, 1))))
	if v355 == int32(47) {
		v362 = v332
		goto L99
	} else {
		goto L110
	}
L110:
	;
	v358 = int32(126)
	goto L100
L111:
	;
	v368 = F_my_stat(m, v282+int32(176), v282+int32(24), int32(0))
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L5
	} else {
		goto L112
	}
L112:
	;
	if v368 != 0 {
		v396 = v326
		goto L96
	} else {
		goto L113
	}
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 16, 4))) = v282 + int32(176)
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v374, int32(8950169), v282+int32(16))
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L5
	} else {
		goto L114
	}
L114:
	;
	v383 = F_my_mkdir(m, v282+int32(176), int32(16))
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L5
	} else {
		goto L115
	}
L115:
	;
	if v383 == int32(0) {
		v396 = v326
		goto L96
	} else {
		goto L116
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v282 + int32(176)
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v391, int32(8905990), v282)
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L5
	} else {
		goto L117
	}
L117:
	;
	v396 = int32(1)
	goto L96
L118:
	;
	v405 = F_fn_format(m, v12+int32(128), v63, int32(8951523), int32(8764480), int32(292))
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L5
	} else {
		goto L119
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v12 + int32(128)
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v412, int32(8950076), v12)
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L5
	} else {
		goto L120
	}
L120:
	;
	v421 = F_my_create_with_symlink(m, int32(0), v12+int32(128), int32(335577088), int32(272))
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L5
	} else {
		goto L121
	}
L121:
	;
	if v421 < int32(0) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v426, int32(8639451), int32(0))
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L5
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	v431 = int32(8639282)
	v434 = F_my_pwrite(m, v421, v254, v255, int64(0), int32(20))
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L5
	} else {
		goto L129
	}
L125:
	;
	v514 = v261
	goto L1
L126:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v491, int32(8641438), int32(0))
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L5
	} else {
		goto L146
	}
L127:
	;
	v487 = F_my_close(m, v421, int32(16))
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L5
	} else {
		goto L145
	}
L128:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v479, v477, int32(0))
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L5
	} else {
		goto L144
	}
L129:
	;
	if v434 != 0 {
		v477 = v431
		goto L128
	} else {
		goto L130
	}
L130:
	;
	v436 = int32(0)
	v439 = F_my_chsize(m, v421, v260, v436, int32(16))
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L5
	} else {
		goto L131
	}
L131:
	;
	if int32(0) < v439 {
		v477 = v431
		goto L128
	} else {
		goto L132
	}
L132:
	;
	if v219 != 0 {
		v484 = v436
		goto L127
	} else {
		goto L133
	}
L133:
	;
	v448 = F_fn_format(m, v12+int32(128), v63, int32(8951523), int32(8794460), int32(260))
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L5
	} else {
		goto L134
	}
L134:
	;
	v450 = int32(8641566)
	v456 = F_my_create_with_symlink(m, int32(0), v12+int32(128), int32(335577088), int32(272))
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L5
	} else {
		goto L135
	}
L135:
	;
	if v456 < int32(0) {
		v477 = v450
		goto L128
	} else {
		goto L136
	}
L136:
	;
	v461 = F_my_close(m, v456, int32(16))
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L5
	} else {
		goto L137
	}
L137:
	;
	if v461 != 0 {
		v477 = v450
		goto L128
	} else {
		goto L138
	}
L138:
	;
	v465 = F_maria_open(m, v63, int32(67108864), int32(0))
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L5
	} else {
		goto L139
	}
L139:
	;
	if v465 == int32(0) {
		goto L126
	} else {
		goto L140
	}
L140:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 776, 4)))
	v471 = F__ma_initialize_data_file(m, v469, v470)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L5
	} else {
		goto L141
	}
L141:
	;
	if v471 != 0 {
		goto L126
	} else {
		goto L142
	}
L142:
	;
	v474 = F_my_close(m, v421, int32(16))
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L5
	} else {
		goto L143
	}
L143:
	;
	v504 = v474
	v505 = v465
	goto L43
L144:
	;
	v484 = int32(1)
	goto L127
L145:
	;
	v514 = v487 | v484
	goto L1
L146:
	;
	v497 = F_my_close(m, v421, int32(16))
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L5
	} else {
		goto L147
	}
L147:
	;
	v500 = v497 | int32(1)
	if v465 == int32(0) {
		v514 = v500
		goto L1
	} else {
		goto L148
	}
L148:
	;
	v504 = v500
	v505 = v465
	goto L43
L149:
	;
	v514 = v510 | v504
	goto L1
}
func F_exec_REDO_LOGREC_UNDO_ROW_UPDATE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int64
	_ = v54
	var v55 int64
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = F_get_MARIA_HA_from_UNDO_record(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394304, 0, 4)))
		v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))))
		v20 = v16 + v17<<(uint(int32(5))%32)
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 8)))
		if v21 == int64(0) {
		} else {
			v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = v24
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8)))
			if v26 != int64(0) {
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v24
			}
		}
		if v11 == int32(0) {
			v102 = v2
			m.G0 = v9 + int32(16)
			return v102
		} else {
			v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 352, 8)))
			if v35 <= v33 {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1288, 4)))
				if v37 != 0 {
					v42 = F_translog_read_record(m, v33, int32(15), int32(4), v9+int32(12))
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return int32(0)
					} else {
						if v42 != int32(4) {
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
							F_eprint(m, v94, int32(8661284), int32(0))
							mBase = m.M
							v98 = m.ExcPending
							if v98 != 0 {
								return int32(0)
							} else {
								v102 = int32(1)
								m.G0 = v9 + int32(16)
								return v102
							}
						} else {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v46 + v47
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 336, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 336, 4))) = v50 | int32(393)
							v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v55 = v54
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4)))
							if v59 != 0 {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 512, 4)))
								v65 = v59 << (uint(int32(4)) % 32)
								for {
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1196, 4)))
									v70 = v65 + v60
									v71 = int32(16)
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70-v71)), 0, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70-int32(12))), 0, 4)))
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
									v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 80, 8)))
									v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70-int32(4))), 0, 1))))
									F_pagecache_unlock_by_link(m, v69, v73, v76, int32(3), v79, v55, v82)
									mBase = m.M
									v85 = v65 - v71
									if v85 != 0 {
										v65 = v85
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4))) = int32(0)
							v102 = v2
							m.G0 = v9 + int32(16)
							return v102
						}
					}
				} else {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 336, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 336, 4))) = v50 | int32(393)
					v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					v55 = v54
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4)))
					if v59 != 0 {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 512, 4)))
						v65 = v59 << (uint(int32(4)) % 32)
						for {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1196, 4)))
							v70 = v65 + v60
							v71 = int32(16)
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70-v71)), 0, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70-int32(12))), 0, 4)))
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
							v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 80, 8)))
							v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70-int32(4))), 0, 1))))
							F_pagecache_unlock_by_link(m, v69, v73, v76, int32(3), v79, v55, v82)
							mBase = m.M
							v85 = v65 - v71
							if v85 != 0 {
								v65 = v85
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4))) = int32(0)
					v102 = v2
					m.G0 = v9 + int32(16)
					return v102
				}
			} else {
				v55 = v33
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4)))
				if v59 != 0 {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 512, 4)))
					v65 = v59 << (uint(int32(4)) % 32)
					for {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1196, 4)))
						v70 = v65 + v60
						v71 = int32(16)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70-v71)), 0, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70-int32(12))), 0, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
						v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 80, 8)))
						v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70-int32(4))), 0, 1))))
						F_pagecache_unlock_by_link(m, v69, v73, v76, int32(3), v79, v55, v82)
						mBase = m.M
						v85 = v65 - v71
						if v85 != 0 {
							v65 = v85
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 516, 4))) = int32(0)
				v102 = v2
				m.G0 = v9 + int32(16)
				return v102
			}
		}
	}
}
