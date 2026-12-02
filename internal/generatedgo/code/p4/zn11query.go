package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Query_arena10free_itemsEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
	m.T0[v10].(func(*base.Module, int32))(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	m.T0[v14].(func(*base.Module, int32))(m, v6)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v8
	if v8 != 0 {
		v6 = v8
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}
func F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m *base.Module, l0 int32, l1 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253, v253__h uint64
	_, _ = v253, v253__h
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v391, v391__h uint64
	_, _ = v391, v391__h
	var v395 int32
	_ = v395
	var v408 int32
	_ = v408
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v441 int32
	_ = v441
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v11 - int32(1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v18 = l1 + v15<<(uint(int32(4))%32)
	v20 = v18 + int32(80)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v22
	goto L3
L2:
	;
	goto L3
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if l1 == v26 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v40 != 0 {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v36
	goto L4
L6:
	;
	v36 = int32(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if l1 != v33 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v36 = v31
	goto L5
L10:
	;
	v48 = l1 + int32(36)
	v50 = int32(0)
	goto L13
L11:
	;
	goto L12
L12:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(76))), 0, 4)))
	if v248 != 0 {
		goto L52
	} else {
		goto L53
	}
L13:
	;
	v56 = v48 + int32(4)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4))) = v60
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(8))), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4))) = v66 - int32(1)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v70 == v62 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v75 = v62 - v72<<(uint(int32(4))%32)
	v77 = v75 - int32(16)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v80 = v75 - int32(32)
	if v78 == v80 {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	goto L17
L17:
	;
	v233 = v50 + int32(1)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if base.Ui32(v233) < base.Ui32(v234) {
		v48 = v48 + int32(16)
		v50 = v233
		goto L13
	} else {
		goto L50
	}
L18:
	;
	v96 = int32(4)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75-v96)), 0, 4)))
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v98<<(uint(v96)%32)+int32(60))), 0, 1))))
	if v104 != 0 {
		goto L24
	} else {
		goto L25
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v91
	goto L18
L20:
	;
	v91 = int32(0)
	goto L19
L21:
	;
	goto L22
L22:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75-int32(12))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 20, 4))) = v85
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4))) = v87
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v80 != v89 {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v91 = v87
	goto L19
L24:
	;
	v105 = F_my_hash_delete(m, l0+int32(224), v80)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v107 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 24, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4))) = v107
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v114 == v115 {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	return
L28:
	;
	goto L26
L29:
	;
	goto L17
L30:
	;
	if v80 == v167 {
		v221 = v80
		goto L41
	} else {
		goto L42
	}
L31:
	;
	v167 = v114
	goto L30
L32:
	;
	goto L33
L33:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 24, 4)))
	if v117 != 0 {
		v167 = v115
		goto L30
	} else {
		goto L34
	}
L34:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 28, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v118<<(uint(int32(4))%32)+int32(32))), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
	if v114 == v125 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v138 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = v137 - v138
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v141 - v142
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v145 - v138
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 24, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4))) = int32(0)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v154 - v138
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v158 + v159
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 12, 4))) = v80
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v167 = v165
	goto L30
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v134
	goto L35
L37:
	;
	v134 = int32(0)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4))) = v128
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4))) = v130
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	if v114 != v132 {
		goto L35
	} else {
		goto L40
	}
L40:
	;
	v134 = v130
	goto L36
L41:
	;
	F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block(m, l0, v221)
	mBase = m.M
	goto L29
L42:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 24, 4)))
	if v171 != 0 {
		v221 = v80
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 28, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v172<<(uint(int32(4))%32)+int32(32))), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 16, 4)))
	if v170 == v179 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v194 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v193 - v194
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v197 - v198
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v201 - v194
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 24, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4))) = int32(0)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v210 - v194
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4))) = v214 + v215
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 8, 4))) = v218
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 12, 4))) = v170
	v221 = v170
	goto L41
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v188
	goto L44
L46:
	;
	v188 = int32(0)
	goto L45
L47:
	;
	goto L48
L48:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 20, 4))) = v182
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 16, 4))) = v184
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4)))
	if v170 != v186 {
		goto L44
	} else {
		goto L49
	}
L49:
	;
	v188 = v184
	goto L45
L50:
	;
	goto L14
L51:
	;
	v408 = v18 + int32(40)
	goto L83
L52:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 24, 4)))
	if v249 != int32(2) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	v390 = int32(20)
	v391, v391__h = base.Simd_p_v128_load64_zero(m, l0, v390)
	v395 = int32(0)
	__sv1, __sv1__h = base.Simd_p_i32x4_add(v391, v391__h, 0x1ffffffff, 0x0)
	base.Simd_p_v128_store64_lane(m, l0, v390, v395, __sv1, __sv1__h)
	goto L51
L55:
	;
	v252 = int32(20)
	v253, v253__h = base.Simd_p_v128_load64_zero(m, l0, v252)
	v257 = int32(0)
	__sv2, __sv2__h = base.Simd_p_i32x4_add(v253, v253__h, 0x1ffffffff, 0x0)
	base.Simd_p_v128_store64_lane(m, l0, v252, v257, __sv2, __sv2__h)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v262 = v248
	goto L58
L58:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 16, 4)))
	v270 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 24, 4))) = v270
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 4, 4))) = v270
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 8, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v277 == v278 {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	goto L51
L60:
	;
	if v269 != v248 {
		v262 = v269
		goto L58
	} else {
		goto L81
	}
L61:
	;
	if v262 == v330 {
		v384 = v262
		goto L72
	} else {
		goto L73
	}
L62:
	;
	v330 = v277
	goto L61
L63:
	;
	goto L64
L64:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 24, 4)))
	if v280 != 0 {
		v330 = v278
		goto L61
	} else {
		goto L65
	}
L65:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 28, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+v281<<(uint(int32(4))%32)+int32(32))), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 16, 4)))
	if v277 == v288 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	v301 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = v300 - v301
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v304 - v305
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v308 - v301
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 24, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 4, 4))) = int32(0)
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v317 - v301
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = v321 + v322
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 8, 4))) = v325
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 12, 4))) = v262
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v330 = v328
	goto L61
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 4, 4))) = v297
	goto L66
L68:
	;
	v297 = int32(0)
	goto L67
L69:
	;
	goto L70
L70:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 20, 4))) = v291
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 16, 4))) = v293
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 4, 4)))
	if v277 != v295 {
		goto L66
	} else {
		goto L71
	}
L71:
	;
	v297 = v293
	goto L67
L72:
	;
	F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block(m, l0, v384)
	mBase = m.M
	goto L60
L73:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 12, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 24, 4)))
	if v334 != 0 {
		v384 = v262
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 28, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333+v335<<(uint(int32(4))%32)+int32(32))), 0, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 16, 4)))
	if v333 == v342 {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
	v357 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4))) = v356 - v357
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v360 - v361
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v364 - v357
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 24, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 4, 4))) = int32(0)
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v373 - v357
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4))) = v377 + v378
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 8, 4))) = v381
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 12, 4))) = v333
	v384 = v333
	goto L72
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 4, 4))) = v351
	goto L75
L77:
	;
	v351 = int32(0)
	goto L76
L78:
	;
	goto L79
L79:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 20, 4))) = v345
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 16, 4))) = v347
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 4, 4)))
	if v333 != v349 {
		goto L75
	} else {
		goto L80
	}
L80:
	;
	v351 = v347
	goto L76
L81:
	;
	goto L59
L82:
	;
	v441 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v441
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v441
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v448 == v449 {
		goto L97
	} else {
		goto L98
	}
L83:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 4, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 4)))
	v420 = int32(1)
	v424 = v419 & int32(2147483647)
	if v424 != v420 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	if v431 != 0 {
		goto L92
	} else {
		goto L93
	}
L85:
	;
	v427 = v419 - v420
	goto L87
L86:
	;
	v427 = int32(0)
	goto L87
L87:
	;
	if v424 != int32(2147483647) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v431 = v427
	goto L90
L89:
	;
	v431 = int32(0)
	goto L90
L90:
	;
	v433 = base.AtomicRmwCmpxchg32(m, v408, int32(0), v419, v431)
	if v433 != v419 {
		goto L83
	} else {
		goto L91
	}
L91:
	;
	goto L84
L92:
	;
	goto L82
L93:
	;
	v435 = int32(0)
	if base.B2i32(v418 == v435)&base.B2i32(v435 <= v419) != 0 {
		goto L92
	} else {
		goto L94
	}
L94:
	;
	F___wasilibc_futex_wake_wasix(m, v408, v424)
	mBase = m.M
	goto L92
L95:
	;
	return
L96:
	;
	if l1 == v501 {
		v555 = l1
		goto L107
	} else {
		goto L108
	}
L97:
	;
	v501 = v448
	goto L96
L98:
	;
	goto L99
L99:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 24, 4)))
	if v451 != 0 {
		v501 = v449
		goto L96
	} else {
		goto L100
	}
L100:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 28, 4)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+v452<<(uint(int32(4))%32)+int32(32))), 0, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 16, 4)))
	if v448 == v459 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4)))
	v472 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4))) = v471 - v472
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v475 - v476
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v479 - v472
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 24, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 4, 4))) = int32(0)
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v488 - v472
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v492 + v493
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v496
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 12, 4))) = l1
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v501 = v499
	goto L96
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 4, 4))) = v468
	goto L101
L103:
	;
	v468 = int32(0)
	goto L102
L104:
	;
	goto L105
L105:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 20, 4))) = v462
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 16, 4))) = v464
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 4, 4)))
	if v448 != v466 {
		goto L101
	} else {
		goto L106
	}
L106:
	;
	v468 = v464
	goto L102
L107:
	;
	F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block(m, l0, v555)
	mBase = m.M
	goto L95
L108:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 24, 4)))
	if v505 != 0 {
		v555 = l1
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 28, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504+v506<<(uint(int32(4))%32)+int32(32))), 0, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 16, 4)))
	if v504 == v513 {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4)))
	v528 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4))) = v527 - v528
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v531 - v532
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v535 - v528
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 24, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 4, 4))) = int32(0)
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v544 - v528
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4))) = v548 + v549
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 8, 4))) = v552
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 12, 4))) = v504
	v555 = v504
	goto L107
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 4, 4))) = v522
	goto L110
L112:
	;
	v522 = int32(0)
	goto L111
L113:
	;
	goto L114
L114:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 20, 4))) = v516
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 16, 4))) = v518
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 4, 4)))
	if v504 != v520 {
		goto L110
	} else {
		goto L115
	}
L115:
	;
	v522 = v518
	goto L111
}
func F__ZN11Query_cache4lockEP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4))) = int32(721)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = int32(8705102)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(8800430)
	v20 = v6 + int32(8)
	if l0 != 0 {
		v21 = int32(18547980)
		if l0 == int32(0) {
			v27 = F__current_thd(m)
			mBase = m.M
			v28 = v27
		} else {
			v28 = l0
		}
		if v20 != 0 {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 7168, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 7164, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v31
		} else {
		}
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18547980, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 7168, 4))) = v33
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18547980, 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 7164, 4))) = v35
	} else {
	}
	v38 = F___pthread_mutex_lock(m, int32(27405332))
	mBase = m.M
	v39 = int32(27405320)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405320, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405320, 0, 4))) = v41 + int32(1)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401216, 0, 4)))
	if v46 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2336, 4))) = int32(0)
	} else {
	}
	for {
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405324, 0, 4)))
		if v55 != 0 {
			v59 = F___pthread_cond_timedwait(m, int32(27405268), int32(27405332), int32(0))
			mBase = m.M
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405324, 0, 4))) = int32(2)
	v64 = F___pthread_mutex_unlock(m, int32(27405332))
	mBase = m.M
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	if v68 != 0 {
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4)))
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
		if v68 == int32(0) {
			v75 = F__current_thd(m)
			mBase = m.M
			v76 = v75
		} else {
			v76 = v68
		}
		if v20 != 0 {
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 7168, 4))) = v81
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 7164, 4))) = v83
		} else {
		}
	} else {
	}
	m.G0 = v6 + int32(32)
	return
}
func F__ZN11Query_cache6unlockEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	v1 = int32(0)
	v3 = F___pthread_mutex_lock(m, int32(27405332))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405324, 0, 4))) = v1
	v7 = int32(27405268)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405268, 0, 4)))
	if v9 == v1 {
		v13 = F___private_cond_signal(m, v7, int32(1))
		mBase = m.M
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405268, 12, 4)))
		if v14 != 0 {
			v16 = int32(27405276)
			for {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405276, 0, 4)))
				v23 = base.AtomicRmwCmpxchg32(m, v16, int32(0), v19, v19+int32(1))
				if v19 != v23 {
					continue
				} else {
					break
				}
				break
			}
			F___wasilibc_futex_wake_wasix(m, v16, int32(1))
			mBase = m.M
		} else {
		}
	}
	v33 = int32(27405320)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405320, 0, 4)))
	v37 = v35 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405320, 0, 4))) = v37
	if v37 != 0 {
		v49 = F___pthread_mutex_unlock(m, int32(27405332))
		mBase = m.M
		return
	} else {
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405328, 0, 4)))
		if v40 != int32(1) {
			v49 = F___pthread_mutex_unlock(m, int32(27405332))
			mBase = m.M
			return
		} else {
			F__ZN11Query_cache10free_cacheEv(m)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405328, 0, 4))) = int32(2)
				v49 = F___pthread_mutex_unlock(m, int32(27405332))
				mBase = m.M
				return
			}
		}
	}
}
