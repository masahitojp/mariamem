package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN7BtrBulk6finishE7dberr_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int64
	_ = v108
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168, v168__h uint64
	_, _ = v168, v168__h
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v483 int32
	_ = v483
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v629 int32
	_ = v629
	var v635 int32
	_ = v635
	var v642 int32
	_ = v642
	var v643 int64
	_ = v643
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v650 int64
	_ = v650
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v688 int32
	_ = v688
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(1504)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v17 == v18 {
		v706 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(1504)
	return v706
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L4
L3:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 8, 4)))
	if v667 != 0 {
		goto L145
	} else {
		goto L146
	}
L4:
	;
	goto L7
L5:
	;
	v658 = v621
	goto L3
L6:
	;
	v649 = int32(m.ExcTag)
	v650 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN5mtr_tD2Ev(m, v635)
	mBase = m.M
	v656 = m.ExcPending
	if v656 != 0 {
		goto L143
	} else {
		goto L144
	}
L7:
	;
	v22 = l1
	v25 = v20
	v26 = v3
	goto L12
L8:
	;
	goto L5
L9:
	;
	v642 = int32(m.ExcTag)
	v643 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN8PageBulkD2Ev(m, v15)
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L6
	} else {
		goto L142
	}
L10:
	;
	F__ZN5mtr_t6commitEv(m, v115)
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		v635 = v115
		goto L9
	} else {
		goto L141
	}
L11:
	;
	goto L137
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32((v33-v34)>>(uint(int32(2))%32)) <= base.Ui32(v26) {
		goto L11
	} else {
		goto L14
	}
L13:
	;
	if v57 != 0 {
		v706 = v57
		goto L1
	} else {
		goto L45
	}
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v26<<(uint(int32(2))%32))), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 744, 4)))
	if v22 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	if v60 != 0 {
		goto L28
	} else {
		goto L29
	}
L16:
	;
	goto L19
L17:
	;
	v54 = v22
	goto L18
L18:
	;
	goto L24
L19:
	;
	v49 = F__ZN7BtrBulk10pageCommitEP8PageBulkS1_b(m, l0, v42, int32(0), base.B2i32(v25 != v26))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v49 == int32(0) {
		v57 = int32(0)
		goto L15
	} else {
		goto L23
	}
L21:
	;
	v635 = v26
	goto L9
L22:
	;
	goto L20
L23:
	;
	v54 = v49
	goto L18
L24:
	;
	F__ZN8PageBulk6commitEb(m, v42)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v57 = v54
	goto L15
L26:
	;
	v635 = v26
	goto L9
L27:
	;
	goto L25
L28:
	;
	v63 = v60
	goto L31
L29:
	;
	goto L30
L30:
	;
	F__ZN5mtr_tD2Ev(m, v42+int32(8))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		v635 = v26
		goto L9
	} else {
		goto L39
	}
L31:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4)))
	goto L33
L32:
	;
	goto L30
L33:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v59, v63)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v73 != 0 {
		v63 = v73
		goto L31
	} else {
		goto L38
	}
L35:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		v635 = v26
		goto L9
	} else {
		goto L37
	}
L36:
	;
	goto L34
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L38:
	;
	goto L32
L39:
	;
	if v42 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v26) < base.Ui32(v110) {
		v22 = v57
		v25 = v110
		v26 = v26 + int32(1)
		goto L12
	} else {
		goto L44
	}
L41:
	;
	F_dlfree(m, v42)
	mBase = m.M
	goto L40
L42:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v101 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v105 = F_malloc_usable_size(m, v42)
	mBase = m.M
	v108 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v105))
	goto L41
L44:
	;
	goto L13
L45:
	;
	goto L46
L46:
	;
	v115 = v15 + int32(784)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v117 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 688, 4))) = v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 160, 4))) = v117
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4))) = v116
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 20, 4))) = v15 + int32(816)
	v131 = v15 + int32(948)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 176, 4))) = v131
	v134 = v15 + int32(956)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 168, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 164, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 172, 4))) = v131
	goto L49
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(0)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v140
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 20, 4)))
	goto L50
L49:
	;
	goto L47
L50:
	;
	v145 = v15 + int32(8)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v147 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 688, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 160, 4))) = v147
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 12, 4))) = v146
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 20, 4))) = v15 + int32(40)
	v161 = v15 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 176, 4))) = v161
	v164 = v15 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 168, 4))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 164, 4))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 172, 4))) = v161
	goto L53
L51:
	;
	v168, v168__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(728), v168, v168__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 748, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4))) = v143
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 4)))
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 36, 1))))
	v175 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 776, 4))) = v175
	base.Simd_p_v128_store(m, v15, int32(756), v168, v168__h)
	v181 = v174 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 752, 1))) = uint8(v181)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 688, 4))) = v175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 160, 4))) = v175
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 2))) = uint16(v175)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4))) = v175
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4))) = v175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 712, 4))) = v175
	v200 = v15 + int32(948)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 176, 4))) = v200
	v203 = v15 + int32(956)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 168, 4))) = v203
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 164, 4))) = v203
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 172, 4))) = v200
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 6, 1))))
	v209 = v207 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 6, 1))) = uint8(v209)
	goto L54
L53:
	;
	goto L51
L54:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 16, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 28, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 32, 4)))
	if v214 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4))) = v213
	goto L57
L56:
	;
	goto L57
L57:
	;
	v217 = v211 + int32(160)
	v218 = m.G1
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(4))), 0, 4)))
	goto L59
L58:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 28, 4)))
	if base.Ui32(v246) <= base.Ui32(v245) {
		goto L71
	} else {
		goto L72
	}
L59:
	;
	v223 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v211, int32(292), 4)))))
	if v221 == v223 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 288, 4))) = v225 + int32(1)
	goto L58
L61:
	;
	goto L62
L62:
	;
	v229 = int32(0)
	v232 = base.AtomicRmwCmpxchg32(m, v217, v229, v229, int32(3))
	if v232 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v217)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		v635 = v115
		goto L9
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v237 = base.AtomicRmwOr32(m, v211, int32(284), int32(-2147483648))
	if v237 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	goto L65
L67:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v217, v237)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		v635 = v115
		goto L9
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v211, int32(292), 4))), uint32(v221))
	goto L58
L70:
	;
	goto L69
L71:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v15+int32(804), v15+int32(816), int32(8))
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		v635 = v115
		goto L9
	} else {
		goto L74
	}
L72:
	;
	v256 = v245
	goto L73
L73:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 20, 4)))
	v260 = v257 + v256<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4))) = int32(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4))) = v217
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4))) = v264 + int32(1)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v270 = int32(0)
	v272 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v268, v43, int32(2), v115, v270, v270)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		v635 = v115
		goto L9
	} else {
		goto L75
	}
L74:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	v256 = v255
	goto L73
L75:
	;
	if v272 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v621 = int32(37)
	goto L10
L77:
	;
	goto L78
L78:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 168, 4)))
	v280 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 42, 1))))
	if int32(0) <= v280 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v283 = int32(101)
	goto L81
L80:
	;
	v283 = int32(99)
	goto L81
L81:
	;
	v284 = v277 + v283
	v287 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284-int32(2))), 0, 2))))
	v288 = int32(8)
	v294 = (v287<<(uint(v288)%32) | int32(base.Ui32(v287)>>(uint(v288)%32))) & int32(65535)
	v296 = int32(0)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v300 = v284 & (v296 - v298)
	v301 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 42, 1))))
	if v301 < v296 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v333 = F__ZN8PageBulk4initEj(m, v15, int32(0))
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		v635 = v115
		goto L9
	} else {
		goto L91
	}
L83:
	;
	if v287 == int32(0) {
		v331 = v3
		goto L82
	} else {
		goto L86
	}
L84:
	;
	v311 = v294
	v312 = int32(116)
	goto L85
L85:
	;
	if base.Ui32(v311) < base.Ui32(v312) {
		v331 = v3
		goto L82
	} else {
		goto L87
	}
L86:
	;
	v311 = (v298 - int32(1)) & (v294 + v284)
	v312 = int32(112)
	goto L85
L87:
	;
	v318 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(40))), 0, 2))))
	v319 = int32(8)
	if base.Ui32(v311) <= base.Ui32((v318<<(uint(v319)%32)|int32(base.Ui32(v318)>>(uint(v319)%32)))&int32(65535)) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v327 = v311 + v300
	goto L90
L89:
	;
	v327 = int32(0)
	goto L90
L90:
	;
	v331 = v327
	goto L82
L91:
	;
	if v333 != 0 {
		v621 = v333
		goto L10
	} else {
		goto L92
	}
L92:
	;
	F__ZN8PageBulk6copyInEPh(m, v15, v331)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		v635 = v115
		goto L9
	} else {
		goto L93
	}
L93:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 732, 4)))
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 51, 1))))
	if v338 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 732, 4)))
	v605 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 51, 1))) = uint8(v605)
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v608 = int32(0)
	v610 = F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb(m, v607, v272, v115, v608, v608)
	mBase = m.M
	v611 = m.ExcPending
	if v611 != 0 {
		v635 = v115
		goto L9
	} else {
		goto L131
	}
L95:
	;
	v341 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337+int32(42))), 0, 2))))
	v342 = int32(8)
	v346 = v341<<(uint(v342)%32) | int32(base.Ui32(v341)>>(uint(v342)%32))
	v348 = v346 & int32(65535)
	if base.I32_extend16_s(v346) < int32(0) {
		goto L100
	} else {
		goto L101
	}
L96:
	;
	goto L97
L97:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 736, 4)))
	if v400 != 0 {
		goto L108
	} else {
		goto L109
	}
L98:
	;
	if v394-int32(1) == v393 {
		goto L94
	} else {
		goto L107
	}
L99:
	;
	v393 = int32(0)
	v394 = v391
	goto L98
L100:
	;
	v353 = v348 & int32(32767)
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 740, 4)))
	v357 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354-int32(4))), 0, 2))))
	v358 = int32(8)
	v366 = int32(base.Ui32((v357<<(uint(v358)%32)|int32(base.Ui32(v357)>>(uint(v358)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v366 != 0 {
		v393 = v366
		v394 = v353
		goto L98
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 740, 4)))
	v375 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372-int32(5))), 0, 2))))
	v376 = int32(8)
	v384 = int32(base.Ui32((v375<<(uint(v376)%32)|int32(base.Ui32(v375)>>(uint(v376)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v384 != 0 {
		v393 = v384
		v394 = v348
		goto L98
	} else {
		goto L105
	}
L103:
	;
	v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337+int32(40))), 0, 2))))
	if v369 != int32(30720) {
		v391 = v353
		goto L99
	} else {
		goto L104
	}
L104:
	;
	goto L94
L105:
	;
	v387 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337+int32(40))), 0, 2))))
	if v387 == int32(32000) {
		goto L94
	} else {
		goto L106
	}
L106:
	;
	v391 = v348
	goto L99
L107:
	;
	goto L97
L108:
	;
	v401 = int32(0)
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 732, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v411 = v408 + v410
	v412 = int32(-10)
	v413 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 97, 2))))
	v414 = int32(8)
	v420 = v413<<(uint(v414)%32) | int32(base.Ui32(v413)>>(uint(v414)%32)) + int32(99)
	if v420&int32(65535) == int32(112) {
		v518 = v401
		v519 = v412
		goto L113
	} else {
		goto L114
	}
L109:
	;
	goto L110
L110:
	;
	v595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 752, 1))))
	if v595 == int32(1) {
		goto L126
	} else {
		goto L127
	}
L111:
	;
	goto L94
L112:
	;
	v534 = int32(28672)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 2))) = uint16(v534)
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 732, 4)))
	v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 107, 1))))
	v542 = v529 + int32(1) | v539&int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 107, 1))) = uint8(v542)
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 760, 4)))
	if v544 != 0 {
		goto L123
	} else {
		goto L124
	}
L113:
	;
	v527 = v519 + v411 - int32(2)
	v529 = v518
	goto L112
L114:
	;
	v427 = v420
	v428 = v401
	v429 = v412
	v431 = v408
	v432 = v410
	goto L115
L115:
	;
	v434 = v427 & int32(65535)
	v436 = v428 + int32(1)
	if v436 == int32(4) {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	if v466 == int32(-10) {
		v518 = v465
		v519 = v466
		goto L113
	} else {
		goto L121
	}
L117:
	;
	v440 = v429 - int32(2)
	v442 = int32(8)
	v448 = v427<<(uint(v442)%32) | int32(base.Ui32(v427&int32(65280))>>(uint(v442)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411+v440)), 0, 2))) = uint16(v448)
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 732, 4)))
	v453 = v450 + v434 - int32(5)
	v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))))
	v458 = v454&int32(240) | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))) = uint8(v458)
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 732, 4)))
	v465 = int32(0)
	v466 = v440
	v467 = v462
	v468 = v461
	goto L119
L118:
	;
	v465 = v436
	v466 = v429
	v467 = v431
	v468 = v432
	goto L119
L119:
	;
	v472 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434+v467-int32(2))), 0, 2))))
	v473 = int32(8)
	v478 = int32(65535)
	v483 = ((v472<<(uint(v473)%32)|int32(base.Ui32(v472)>>(uint(v473)%32)))&v478 + v434) & (v468 + v478)
	if v483&v478 != int32(112) {
		v427 = v483
		v428 = v465
		v429 = v466
		v431 = v467
		v432 = v468
		goto L115
	} else {
		goto L120
	}
L120:
	;
	goto L116
L121:
	;
	if base.Ui32(int32(8)) < base.Ui32(v465+int32(5)) {
		v518 = v465
		v519 = v466
		goto L113
	} else {
		goto L122
	}
L122:
	;
	v494 = v466 + v411
	v498 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 2))))
	v499 = int32(8)
	v508 = v494&(int32(0)-v468) + (v498<<(uint(v499)%32)|int32(base.Ui32(v498)>>(uint(v499)%32)))&int32(65535) - int32(5)
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 1))))
	v511 = v509 & int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 1))) = uint8(v511)
	v527 = v494
	v529 = v465 + int32(4)
	goto L112
L123:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 732, 4)))
	v549 = int32(2)
	v550 = base.I32_div_s(v411-int32(10)-v527, v549)
	v552 = v550 + int32(1)
	v553 = int32(8)
	v555 = int32(65280)
	v559 = v552<<(uint(v553)%32) | int32(base.Ui32(v552&v555)>>(uint(v553)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 38, 2))) = uint16(v559)
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 732, 4)))
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 756, 4)))
	v563 = v562 - v561
	v570 = v563<<(uint(v553)%32) | int32(base.Ui32(v563&v555)>>(uint(v553)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 40, 2))) = uint16(v570)
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 732, 4)))
	v573 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 760, 2))))
	v575 = v573 + v549
	v584 = v575<<(uint(v553)%32) | int32(base.Ui32((v575|int32(32768))&v555)>>(uint(v553)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 42, 2))) = uint16(v584)
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 732, 4)))
	v587 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 760, 2))))
	v592 = v587<<(uint(v553)%32) | int32(base.Ui32(v587)>>(uint(v553)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 54, 2))) = uint16(v592)
	goto L125
L124:
	;
	goto L125
L125:
	;
	goto L111
L126:
	;
	F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv(m, v15)
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		v635 = v115
		goto L9
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv(m, v15)
	mBase = m.M
	v601 = m.ExcPending
	if v601 != 0 {
		v635 = v115
		goto L9
	} else {
		goto L130
	}
L129:
	;
	goto L94
L130:
	;
	goto L94
L131:
	;
	F__ZN5mtr_t6commitEv(m, v115)
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		v635 = v115
		goto L9
	} else {
		goto L132
	}
L132:
	;
	v614 = int32(0)
	v616 = F__ZN7BtrBulk10pageCommitEP8PageBulkS1_b(m, l0, v15, v614, v614)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		v635 = v115
		goto L9
	} else {
		goto L133
	}
L133:
	;
	if v616 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v618 = v616
	goto L136
L135:
	;
	v618 = v610
	goto L136
L136:
	;
	v658 = v618
	goto L3
L137:
	;
	F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L139:
	;
	v635 = v26
	goto L9
L140:
	;
	goto L138
L141:
	;
	goto L8
L142:
	;
	{
		m.ExcTag = uint32(v642)
		m.ExcVals[0] = uint64(v643)
		m.ExcPending = 1
	}
	goto L6
L143:
	;
	return int32(0)
L144:
	;
	{
		m.ExcTag = uint32(v649)
		m.ExcVals[0] = uint64(v650)
		m.ExcPending = 1
	}
	goto L143
L145:
	;
	v670 = v667
	goto L148
L146:
	;
	goto L147
L147:
	;
	F__ZN5mtr_tD2Ev(m, v145)
	mBase = m.M
	v702 = m.ExcPending
	if v702 != 0 {
		goto L143
	} else {
		goto L156
	}
L148:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 16, 4)))
	goto L150
L149:
	;
	goto L147
L150:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v666, v670)
	mBase = m.M
	v682 = m.ExcPending
	if v682 != 0 {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	if v680 != 0 {
		v670 = v680
		goto L148
	} else {
		goto L155
	}
L152:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v688 = m.ExcPending
	if v688 != 0 {
		goto L143
	} else {
		goto L154
	}
L153:
	;
	goto L151
L154:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L155:
	;
	goto L149
L156:
	;
	F__ZN5mtr_tD2Ev(m, v115)
	mBase = m.M
	v704 = m.ExcPending
	if v704 != 0 {
		goto L143
	} else {
		goto L157
	}
L157:
	;
	v706 = v658
	goto L1
}
func F__ZN7BtrBulk6insertEP8dtuple_tm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v132 int64
	_ = v132
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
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
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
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
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v400 int32
	_ = v400
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v560 int32
	_ = v560
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v581 int32
	_ = v581
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v638 int32
	_ = v638
	var v639, v639__h uint64
	_, _ = v639, v639__h
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v667 int32
	_ = v667
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v698 int32
	_ = v698
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v749 int32
	_ = v749
	var v766 int32
	_ = v766
	var v770 int32
	_ = v770
	var v774 int32
	_ = v774
	var v777 int64
	_ = v777
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v793 int32
	_ = v793
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v807 int32
	_ = v807
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v873 int32
	_ = v873
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v894 int32
	_ = v894
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v924 int32
	_ = v924
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v935 int32
	_ = v935
	var v942 int32
	_ = v942
	var v945 int32
	_ = v945
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v952 int32
	_ = v952
	var v969 int32
	_ = v969
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v982 int32
	_ = v982
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v1000 int32
	_ = v1000
	var v1006 int32
	_ = v1006
	var v1009 int32
	_ = v1009
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1065 int32
	_ = v1065
	var v1073 int32
	_ = v1073
	var v1076 int32
	_ = v1076
	var v1079 int32
	_ = v1079
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1097 int32
	_ = v1097
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1109 int32
	_ = v1109
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1123 int32
	_ = v1123
	var v1125 int32
	_ = v1125
	var v1129 int32
	_ = v1129
	var v1131 int32
	_ = v1131
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1147 int32
	_ = v1147
	var v1150 int32
	_ = v1150
	var v1151 int32
	_ = v1151
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1167 int32
	_ = v1167
	var v1172 int32
	_ = v1172
	var v1183 int32
	_ = v1183
	var v1187 int32
	_ = v1187
	var v1188 int32
	_ = v1188
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1200 int32
	_ = v1200
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1216 int32
	_ = v1216
	var v1218 int32
	_ = v1218
	var v1223 int32
	_ = v1223
	var v1225 int32
	_ = v1225
	var v1228 int32
	_ = v1228
	var v1231 int32
	_ = v1231
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1238 int32
	_ = v1238
	var v1239 int32
	_ = v1239
	var v1241 int32
	_ = v1241
	var v1242 int32
	_ = v1242
	var v1244 int32
	_ = v1244
	var v1248 int32
	_ = v1248
	var v1250 int32
	_ = v1250
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1259 int32
	_ = v1259
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1264 int32
	_ = v1264
	var v1273 int32
	_ = v1273
	var v1275 int32
	_ = v1275
	var v1276 int32
	_ = v1276
	var v1281 int32
	_ = v1281
	var v1284 int32
	_ = v1284
	var v1288 int32
	_ = v1288
	var v1290 int32
	_ = v1290
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1296 int32
	_ = v1296
	var v1299 int32
	_ = v1299
	var v1303 int32
	_ = v1303
	var v1306 int32
	_ = v1306
	var v1321 int32
	_ = v1321
	var v1323 int32
	_ = v1323
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1329 int32
	_ = v1329
	var v1330 int32
	_ = v1330
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1345 int32
	_ = v1345
	var v1346 int32
	_ = v1346
	var v1354 int32
	_ = v1354
	var v1357 int32
	_ = v1357
	var v1360 int32
	_ = v1360
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1372 int32
	_ = v1372
	var v1375 int32
	_ = v1375
	var v1379 int32
	_ = v1379
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1396 int32
	_ = v1396
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1400 int32
	_ = v1400
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1408 int32
	_ = v1408
	var v1415 int32
	_ = v1415
	var v1416 int32
	_ = v1416
	var v1417 int32
	_ = v1417
	var v1419 int32
	_ = v1419
	var v1420 int32
	_ = v1420
	var v1422 int32
	_ = v1422
	var v1424 int32
	_ = v1424
	var v1428 int32
	_ = v1428
	var v1430 int32
	_ = v1430
	var v1436 int32
	_ = v1436
	var v1438 int32
	_ = v1438
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1446 int32
	_ = v1446
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1453 int32
	_ = v1453
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1456 int32
	_ = v1456
	var v1460 int32
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1466 int32
	_ = v1466
	var v1471 int32
	_ = v1471
	var v1482 int32
	_ = v1482
	var v1486 int32
	_ = v1486
	var v1487 int32
	_ = v1487
	var v1496 int32
	_ = v1496
	var v1497 int32
	_ = v1497
	var v1499 int32
	_ = v1499
	var v1506 int32
	_ = v1506
	var v1507 int32
	_ = v1507
	var v1515 int32
	_ = v1515
	var v1517 int32
	_ = v1517
	var v1522 int32
	_ = v1522
	var v1524 int32
	_ = v1524
	var v1527 int32
	_ = v1527
	var v1530 int32
	_ = v1530
	var v1532 int32
	_ = v1532
	var v1533 int32
	_ = v1533
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1540 int32
	_ = v1540
	var v1541 int32
	_ = v1541
	var v1543 int32
	_ = v1543
	var v1547 int32
	_ = v1547
	var v1549 int32
	_ = v1549
	var v1550 int32
	_ = v1550
	var v1551 int32
	_ = v1551
	var v1558 int32
	_ = v1558
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1563 int32
	_ = v1563
	var v1572 int32
	_ = v1572
	var v1574 int32
	_ = v1574
	var v1575 int32
	_ = v1575
	var v1580 int32
	_ = v1580
	var v1583 int32
	_ = v1583
	var v1587 int32
	_ = v1587
	var v1589 int32
	_ = v1589
	var v1592 int32
	_ = v1592
	var v1593 int32
	_ = v1593
	var v1595, v1595__h uint64
	_, _ = v1595, v1595__h
	var v1600 int64
	_ = v1600
	var v1607 int32
	_ = v1607
	var v1615 int32
	_ = v1615
	var v1617 int32
	_ = v1617
	var v1619 int32
	_ = v1619
	var v1621 int32
	_ = v1621
	var v1623 int32
	_ = v1623
	var v1628 int32
	_ = v1628
	var v1629 int32
	_ = v1629
	var v1633 int32
	_ = v1633
	var v1643 int32
	_ = v1643
	var v1644 int32
	_ = v1644
	var v1652 int32
	_ = v1652
	var v1653 int32
	_ = v1653
	var v1654 int32
	_ = v1654
	var v1660 int32
	_ = v1660
	var v1662 int32
	_ = v1662
	var v1663 int32
	_ = v1663
	var v1680 int32
	_ = v1680
	var v1683 int32
	_ = v1683
	var v1687 int32
	_ = v1687
	var v1689 int32
	_ = v1689
	var v1691 int32
	_ = v1691
	var v1692 int32
	_ = v1692
	var v1693 int32
	_ = v1693
	var v1694 int32
	_ = v1694
	var v1696 int32
	_ = v1696
	var v1699 int32
	_ = v1699
	var v1700 int32
	_ = v1700
	var v1702 int32
	_ = v1702
	var v1704 int32
	_ = v1704
	var v1709 int32
	_ = v1709
	var v1710 int32
	_ = v1710
	var v1713 int32
	_ = v1713
	var v1715 int32
	_ = v1715
	var v1718 int32
	_ = v1718
	var v1720 int32
	_ = v1720
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1737 int32
	_ = v1737
	var v1738 int32
	_ = v1738
	var v1739 int32
	_ = v1739
	var v1740 int32
	_ = v1740
	var v1743 int32
	_ = v1743
	var v1747 int32
	_ = v1747
	var v1753 int32
	_ = v1753
	var v1769 int32
	_ = v1769
	var v1778 int32
	_ = v1778
	var v1786 int32
	_ = v1786
	var v1790 int32
	_ = v1790
	var v1794 int32
	_ = v1794
	var v1797 int64
	_ = v1797
	var v1807 int32
	_ = v1807
	var v1822 int32
	_ = v1822
	var v1827 int32
	_ = v1827
	var v1829 int32
	_ = v1829
	var v1838 int32
	_ = v1838
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v22 = (v18 - v19) >> (uint(int32(2)) % 32)
	v25 = base.B2i32(base.Ui32(l2+int32(1)) <= base.Ui32(v22))
	if base.Ui32(l2+int32(1)) <= base.Ui32(v22) {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return v1838
L2:
	;
	v1827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z27dtuple_convert_back_big_recP12dict_index_tP8dtuple_tP9big_rec_t(m, l1, v407)
	mBase = m.M
	v1829 = m.ExcPending
	if v1829 != 0 {
		goto L9
	} else {
		goto L361
	}
L3:
	;
	if v407 == int32(0) {
		v1838 = v1807
		goto L1
	} else {
		goto L360
	}
L4:
	;
	F__ZN5mtr_tD2Ev(m, v598+int32(8))
	mBase = m.M
	v1786 = m.ExcPending
	if v1786 != 0 {
		goto L9
	} else {
		goto L355
	}
L5:
	;
	F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m)
	mBase = m.M
	v1769 = m.ExcPending
	if v1769 != 0 {
		goto L9
	} else {
		goto L354
	}
L6:
	;
	v146 = v19
	v151 = v22
	goto L8
L7:
	;
	v28 = F__ZnwmRKSt9nothrow_t(m, int32(784), int32(16486836))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if base.Ui32(v151) <= base.Ui32(l2) {
		goto L5
	} else {
		goto L36
	}
L9:
	;
	return int32(0)
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = int32(0)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v34
	goto L11
L11:
	;
	v37 = v28 + int32(8)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 688, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 160, 4))) = v39
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4))) = v38
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4))) = v28 + int32(40)
	v53 = v28 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 176, 4))) = v53
	v56 = v28 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 168, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 164, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 172, 4))) = v53
	goto L14
L12:
	;
	v63, v63__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v28, int32(728), v63, v63__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 748, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 744, 4))) = int32(-1)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 1))))
	v71 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 776, 4))) = v71
	base.Simd_p_v128_store(m, v28, int32(756), v63, v63__h)
	v77 = v70 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 752, 1))) = uint8(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v28
	v81 = F__ZN8PageBulk4initEj(m, v28, v71)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L9
	} else {
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	if v81 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4)))
	if v84 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m, l0+int32(12), v16+int32(4))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L9
	} else {
		goto L35
	}
L19:
	;
	v89 = v84
	goto L22
L20:
	;
	goto L21
L21:
	;
	F__ZN5mtr_tD2Ev(m, v37)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L9
	} else {
		goto L30
	}
L22:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4)))
	goto L24
L23:
	;
	goto L21
L24:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v83, v89)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v98 != 0 {
		v89 = v98
		goto L22
	} else {
		goto L29
	}
L26:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L9
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	goto L23
L30:
	;
	if v28 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v1838 = v81
	goto L1
L32:
	;
	F_dlfree(m, v28)
	mBase = m.M
	goto L31
L33:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v125 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v129 = F_malloc_usable_size(m, v28)
	mBase = m.M
	v132 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v129))
	goto L32
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v146 = v142
	v151 = (v141 - v142) >> (uint(int32(2)) % 32)
	goto L8
L36:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+l2<<(uint(int32(2))%32))), 0, 4)))
	if l2 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v164 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v164
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 36, 4)))
	if v169&int32(1) != 0 {
		goto L50
	} else {
		goto L51
	}
L38:
	;
	if base.Ui32(l2+int32(1)) <= base.Ui32(v22) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 760, 4)))
	if v159 != 0 {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v162 = v160 | int32(16)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v162)
	goto L37
L41:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 0, 4)))
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 8, 4)))
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816+int32(24))), 0, 4)))
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816+int32(36))), 0, 4)))
	v826 = (v400 + int32(7)) & int32(-8)
	v827 = v822 + v826
	if base.Ui32(v819) < base.Ui32(v827) {
		goto L219
	} else {
		goto L220
	}
L42:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 744, 4)))
	v657 = F__ZN8PageBulk4initEj(m, v598, v656)
	mBase = m.M
	v658 = m.ExcPending
	if v658 != 0 {
		goto L9
	} else {
		goto L163
	}
L43:
	;
	v639, v639__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v598, int32(728), v639, v639__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 748, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 744, 4))) = int32(-1)
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 16, 4)))
	v646 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 36, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 776, 4))) = int32(0)
	base.Simd_p_v128_store(m, v598, int32(756), v639, v639__h)
	v653 = v646 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 752, 1))) = uint8(v653)
	goto L42
L44:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v638 = m.ExcPending
	if v638 != 0 {
		goto L9
	} else {
		goto L162
	}
L45:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 736, 4)))
	if v409 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L46:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v312 = F__Z22dtuple_convert_big_recP12dict_index_tP5upd_tP8dtuple_tPm(m, v310, int32(0), l1, v16)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L9
	} else {
		goto L85
	}
L47:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v255 != 0 {
		goto L81
	} else {
		goto L82
	}
L48:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L9
	} else {
		goto L80
	}
L49:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 752, 1))))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 728, 4)))
	v258 = base.AtomicLoad32_16u(m, v256, int32(178))
	if v255 != 0 {
		goto L68
	} else {
		goto L69
	}
L50:
	;
	v173 = F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m, v167, l1, int32(0))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L9
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	if v176 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v246 = v173
	v253 = v175
	goto L49
L54:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v184 = v177 + int32(16)
	v185 = v164
	v186 = v176
	goto L57
L55:
	;
	v228 = v164
	goto L56
L56:
	;
	v246 = v228 + v176<<(uint(base.B2i32(base.Ui32(int32(127)) < base.Ui32(v228)))%32) + int32(6)
	v253 = v176
	goto L49
L57:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184-int32(8))), 0, 4)))
	if v195 != int32(-1) {
		v216 = v195
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v228 = v220
	goto L56
L59:
	;
	v220 = v216 + v185
	v222 = v186 - int32(1)
	if v222 != 0 {
		v184 = v184 + int32(20)
		v185 = v220
		v186 = v222
		goto L57
	} else {
		goto L66
	}
L60:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v200 = v198 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v200) {
		goto L48
	} else {
		goto L61
	}
L61:
	;
	v204 = int32(1) << (uint(v200) % 32)
	if v204&int32(10060) != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v216 = int32(base.Ui32(v198)>>(uint(int32(8))%32)) & int32(65535)
	goto L59
L63:
	;
	goto L64
L64:
	;
	if v204&int32(22578) == int32(0) {
		goto L48
	} else {
		goto L65
	}
L65:
	;
	v216 = int32(0)
	goto L59
L66:
	;
	goto L58
L67:
	;
	v264 = v258 & int32(7)
	if v264 == int32(0) {
		goto L47
	} else {
		goto L73
	}
L68:
	;
	if base.Ui32(v246) <= base.Ui32(int32(16383)) {
		goto L67
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	if base.Ui32(int32(16382)) < base.Ui32(v246) {
		goto L46
	} else {
		goto L72
	}
L71:
	;
	goto L46
L72:
	;
	goto L67
L73:
	;
	v273 = F_compressBound(m, v253<<(uint(int32(1))%32)+int32(2))
	mBase = m.M
	v276 = int32(512)<<(uint(v264)%32) - v273 - int32(106)
	v277 = int32(0)
	if v277 < v276 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if base.Ui32(v280) <= base.Ui32(v246-int32(2)) {
		goto L46
	} else {
		goto L78
	}
L75:
	;
	v280 = v276
	goto L77
L76:
	;
	v280 = v277
	goto L77
L77:
	;
	goto L74
L78:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v246) < base.Ui32(int32(base.Ui32(v286-int32(132))>>(uint(int32(1))%32))) {
		v400 = v246
		v407 = int32(0)
		goto L45
	} else {
		goto L79
	}
L79:
	;
	goto L46
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L81:
	;
	v303 = int32(-132)
	goto L83
L82:
	;
	v303 = int32(-137)
	goto L83
L83:
	;
	if base.Ui32(v246) < base.Ui32(int32(base.Ui32(v300+v303)>>(uint(int32(1))%32))) {
		v400 = v246
		v407 = int32(0)
		goto L45
	} else {
		goto L84
	}
L84:
	;
	goto L46
L85:
	;
	if v312 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v1838 = int32(32)
	goto L1
L87:
	;
	goto L88
L88:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 36, 4)))
	if v319&int32(1) != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v323 = F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m, v317, l1, int32(0))
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L9
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v326 = int32(0)
	v327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	if v327 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v400 = v323
	v407 = v312
	goto L45
L93:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v335 = v328 + int32(16)
	v336 = v326
	v337 = v327
	goto L96
L94:
	;
	v379 = v326
	goto L95
L95:
	;
	v400 = v379 + v327<<(uint(base.B2i32(v325 != int32(0))|base.B2i32(base.Ui32(int32(127)) < base.Ui32(v379)))%32) + int32(6)
	v407 = v312
	goto L45
L96:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335-int32(8))), 0, 4)))
	if v346 != int32(-1) {
		v367 = v346
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v379 = v371
	goto L95
L98:
	;
	v371 = v367 + v336
	v373 = v337 - int32(1)
	if v373 != 0 {
		v335 = v335 + int32(20)
		v336 = v371
		v337 = v373
		goto L96
	} else {
		goto L105
	}
L99:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v351 = v349 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v351) {
		goto L44
	} else {
		goto L100
	}
L100:
	;
	v355 = int32(1) << (uint(v351) % 32)
	if v355&int32(10060) != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v367 = int32(base.Ui32(v349)>>(uint(int32(8))%32)) & int32(65535)
	goto L98
L102:
	;
	goto L103
L103:
	;
	if v355&int32(22578) == int32(0) {
		goto L44
	} else {
		goto L104
	}
L104:
	;
	v367 = int32(0)
	goto L98
L105:
	;
	goto L97
L106:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 760, 4)))
	if base.Ui32(int32(8189)) < base.Ui32(v566) {
		goto L145
	} else {
		goto L146
	}
L107:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v413 = int32(0)
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 16, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 28, 4)))
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 192, 4)))
	if v422&int32(16) != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	if v560 == int32(0) {
		goto L106
	} else {
		goto L144
	}
L109:
	;
	v437 = int32(-106)
	goto L111
L110:
	;
	v430 = int32(base.Ui32(v422)>>(uint(int32(1))%32)) & int32(7)
	if v430 != 0 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 32, 4)))
	v445 = F_compressBound(m, v438<<(uint(int32(1))%32)&int32(2046)+int32(2))
	mBase = m.M
	v446 = v437 - v445
	v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 24, 1))))
	if v447&int32(64) != 0 {
		goto L116
	} else {
		goto L117
	}
L112:
	;
	v435 = int32(512)<<(uint(v430)%32) - int32(106)
	goto L114
L113:
	;
	v435 = int32(-106)
	goto L114
L114:
	;
	v437 = v435
	goto L111
L115:
	;
	v457 = int32(1)
	if v446 <= int32(0) {
		v560 = v457
		goto L119
	} else {
		goto L120
	}
L116:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412+int32(28))), 0, 4)))
	v456 = int32(base.Ui32(v452) >> (uint(int32(10)) % 32))
	goto L115
L117:
	;
	goto L118
L118:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 32, 4)))
	v456 = v455
	goto L115
L119:
	;
	goto L108
L120:
	;
	v461 = v456 & int32(1023)
	v462 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	if base.Ui32(v461) <= base.Ui32(v462) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 36, 1))))
	v467 = v465 + int32(5)
	if v461 != 0 {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	goto L123
L123:
	;
	v560 = int32(0)
	goto L119
L124:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 40, 4)))
	v472 = v471
	v476 = v464
	v477 = v467
	v479 = v413
	goto L127
L125:
	;
	v528 = v467
	v530 = v413
	goto L126
L126:
	;
	v535 = int32(0)
	if v535 < v446 {
		goto L140
	} else {
		goto L141
	}
L127:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476+int32(8))), 0, 4)))
	if v483 != int32(-1) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v528 = v516
	v530 = v517
	goto L126
L129:
	;
	v488 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+int32(9))), 0, 2))))
	if v488&int32(16368) != 0 {
		v513 = v477
		goto L132
	} else {
		goto L133
	}
L130:
	;
	v516 = v477
	v517 = v479
	goto L131
L131:
	;
	v521 = v476 + int32(20)
	if base.Ui32(v521) < base.Ui32(v464+v461*int32(20)) {
		v472 = v472 + int32(12)
		v476 = v521
		v477 = v516
		v479 = v517
		goto L127
	} else {
		goto L139
	}
L132:
	;
	v516 = v513
	v517 = v483 + v479
	goto L131
L133:
	;
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476+int32(4))), 0, 1))))
	if v493&int32(1) != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v513 = v477 + int32(2)
	goto L132
L135:
	;
	if base.Ui32(v483) < base.Ui32(int32(128)) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v513 = v477 + int32(1)
	goto L132
L137:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 4, 4)))
	if v499&int32(16711680) != 0 {
		goto L134
	} else {
		goto L138
	}
L138:
	;
	switch v499&int32(255) - int32(5) {
	case 0, 9:
		goto L134
	default:
		goto L136
	}
L139:
	;
	goto L128
L140:
	;
	v538 = v446
	goto L142
L141:
	;
	v538 = v535
	goto L142
L142:
	;
	v539 = int32(1)
	if base.Ui32(int32(base.Ui32(v538-v539)>>(uint(v539)%32))) < base.Ui32(v528+v530+int32(1)) {
		v560 = v457
		goto L119
	} else {
		goto L143
	}
L143:
	;
	goto L123
L144:
	;
	v1807 = int32(32)
	goto L3
L145:
	;
	v598 = F__ZnwmRKSt9nothrow_t(m, int32(784), int32(16486836))
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		goto L9
	} else {
		goto L156
	}
L146:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 764, 4)))
	v571 = v566 << (uint(int32(1)) % 32)
	v574 = int32(2)
	v581 = int32(base.Ui32(v571+int32(4))>>(uint(v574)%32)) - int32(base.Ui32(v571+v574)>>(uint(v574)%32)) + v400
	if base.Ui32(v569) < base.Ui32(v581) {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	if base.Ui32(v566) < base.Ui32(int32(2)) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v807 = v156
	goto L41
L149:
	;
	goto L150
L150:
	;
	v585 = v569 - v581
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 736, 4)))
	if v586 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 768, 4)))
	if base.Ui32(v585) < base.Ui32(v589) {
		goto L145
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 772, 4)))
	if base.Ui32(v585) < base.Ui32(v591) {
		goto L145
	} else {
		goto L155
	}
L154:
	;
	v807 = v156
	goto L41
L155:
	;
	v807 = v156
	goto L41
L156:
	;
	if v598 == int32(0) {
		goto L42
	} else {
		goto L157
	}
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 0, 4))) = int32(0)
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 4, 4))) = v604
	goto L158
L158:
	;
	v607 = v598 + int32(8)
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v609 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 688, 4))) = v609
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 160, 4))) = v609
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 12, 4))) = v608
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 20, 4))) = v598 + int32(40)
	v623 = v598 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 176, 4))) = v623
	v626 = v598 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 168, 4))) = v626
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 164, 4))) = v626
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 172, 4))) = v623
	goto L161
L161:
	;
	goto L43
L162:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L163:
	;
	if v657 != 0 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 0, 4)))
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 8, 4)))
	if v660 == int32(0) {
		v1778 = v657
		goto L4
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	v686 = F__ZN7BtrBulk10pageCommitEP8PageBulkS1_b(m, l0, v156, v598, int32(1))
	mBase = m.M
	v687 = m.ExcPending
	if v687 != 0 {
		goto L9
	} else {
		goto L176
	}
L167:
	;
	v667 = v660
	goto L168
L168:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 16, 4)))
	goto L170
L169:
	;
	v1778 = v657
	goto L4
L170:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v659, v667)
	mBase = m.M
	v678 = m.ExcPending
	if v678 != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	if v676 != 0 {
		v667 = v676
		goto L168
	} else {
		goto L175
	}
L172:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L9
	} else {
		goto L174
	}
L173:
	;
	goto L171
L174:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L175:
	;
	goto L169
L176:
	;
	if v686 != 0 {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	F__ZN8PageBulk6commitEb(m, v598)
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L9
	} else {
		goto L180
	}
L178:
	;
	goto L179
L179:
	;
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32((v716-v717)>>(uint(int32(2))%32)) <= base.Ui32(l2) {
		goto L5
	} else {
		goto L190
	}
L180:
	;
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 0, 4)))
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 8, 4)))
	if v691 == int32(0) {
		v1778 = v686
		goto L4
	} else {
		goto L181
	}
L181:
	;
	v698 = v691
	goto L182
L182:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 16, 4)))
	goto L184
L183:
	;
	v1778 = v686
	goto L4
L184:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v690, v698)
	mBase = m.M
	v709 = m.ExcPending
	if v709 != 0 {
		goto L186
	} else {
		goto L187
	}
L185:
	;
	if v707 != 0 {
		v698 = v707
		goto L182
	} else {
		goto L189
	}
L186:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v715 = m.ExcPending
	if v715 != 0 {
		goto L9
	} else {
		goto L188
	}
L187:
	;
	goto L185
L188:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L189:
	;
	goto L183
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717+l2<<(uint(int32(2))%32))), 0, 4))) = v598
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 8, 4)))
	if v727 != 0 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v731 = v727
	goto L194
L192:
	;
	goto L193
L193:
	;
	F__ZN5mtr_tD2Ev(m, v156+int32(8))
	mBase = m.M
	v766 = m.ExcPending
	if v766 != 0 {
		goto L9
	} else {
		goto L202
	}
L194:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 16, 4)))
	goto L196
L195:
	;
	goto L193
L196:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v726, v731)
	mBase = m.M
	v743 = m.ExcPending
	if v743 != 0 {
		goto L198
	} else {
		goto L199
	}
L197:
	;
	if v741 != 0 {
		v731 = v741
		goto L194
	} else {
		goto L201
	}
L198:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v749 = m.ExcPending
	if v749 != 0 {
		goto L9
	} else {
		goto L200
	}
L199:
	;
	goto L197
L200:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L201:
	;
	goto L195
L202:
	;
	if v156 == int32(0) {
		goto L204
	} else {
		goto L205
	}
L203:
	;
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 732, 4)))
	v780 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 64, 2))))
	if v780 != 0 {
		v807 = v598
		goto L41
	} else {
		goto L207
	}
L204:
	;
	F_dlfree(m, v156)
	mBase = m.M
	goto L203
L205:
	;
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v770 == int32(0) {
		goto L204
	} else {
		goto L206
	}
L206:
	;
	v774 = F_malloc_usable_size(m, v156)
	mBase = m.M
	v777 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v774))
	goto L204
L207:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v782 = F__Z18trx_is_interruptedPK5trx_t(m, v781)
	mBase = m.M
	v783 = m.ExcPending
	if v783 != 0 {
		goto L9
	} else {
		goto L208
	}
L208:
	;
	if v782 != 0 {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v1807 = int32(12)
	goto L3
L210:
	;
	goto L211
L211:
	;
	v785 = int32(18741056)
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741056, 0, 4)))
	v788 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741056, 0, 4))) = v787 + v788
	v793 = base.AtomicLoad32_8u(m, int32(27744028), int32(0))
	if v793 == v788 {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	F__ZN7BtrBulk7releaseEv(m, l0)
	mBase = m.M
	v797 = m.ExcPending
	if v797 != 0 {
		goto L9
	} else {
		goto L215
	}
L213:
	;
	goto L214
L214:
	;
	v807 = v598
	goto L41
L215:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L9
	} else {
		goto L216
	}
L216:
	;
	F__ZN7BtrBulk5latchEv(m, l0)
	mBase = m.M
	v801 = m.ExcPending
	if v801 != 0 {
		goto L9
	} else {
		goto L217
	}
L217:
	;
	goto L214
L218:
	;
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v851 = F__Z25rec_convert_dtuple_to_recPhPK12dict_index_tPK8dtuple_tm(m, v848, v849, l1, v850)
	mBase = m.M
	v852 = m.ExcPending
	if v852 != 0 {
		goto L9
	} else {
		goto L224
	}
L219:
	;
	v830 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v815, v400)
	mBase = m.M
	v831 = m.ExcPending
	if v831 != 0 {
		goto L9
	} else {
		goto L222
	}
L220:
	;
	v838 = v816
	v839 = v822
	v840 = v827
	goto L221
L221:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+int32(36))), 0, 4))) = v840
	v848 = v838 + v839
	goto L218
L222:
	;
	if v830 == int32(0) {
		v848 = int32(0)
		goto L218
	} else {
		goto L223
	}
L223:
	;
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830+int32(36))), 0, 4)))
	v838 = v830
	v839 = v836
	v840 = v836 + v826
	goto L221
L224:
	;
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l2 != 0 {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v861 = int32(0)
	goto L227
L226:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 32, 4)))
	v861 = int32(base.Ui32(v856)>>(uint(int32(20))%32)) & int32(1023)
	goto L227
L227:
	;
	v863 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v851, v853, int32(0), v861, int32(-1), v807)
	mBase = m.M
	v864 = m.ExcPending
	if v864 != 0 {
		goto L9
	} else {
		goto L228
	}
L228:
	;
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 736, 4)))
	if v865 != 0 {
		goto L230
	} else {
		goto L231
	}
L229:
	;
	if v407 == int32(0) {
		goto L242
	} else {
		goto L243
	}
L230:
	;
	v873 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 2, 2))))
	v877 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863+int32(4)+v873<<(uint(int32(1))%32))), 0, 2))))
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 740, 4)))
	v880 = v878 - int32(2)
	v881 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 0, 2))))
	v882 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 4, 2))))
	v884 = v882 & int32(8191)
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 756, 4)))
	v886 = v884 + v885
	v887 = v886 - v878
	v888 = int32(8)
	v894 = v887<<(uint(v888)%32) | int32(base.Ui32(v887&int32(65280))>>(uint(v888)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 0, 2))) = uint16(v894)
	v898 = v884 + v877&int32(16383)
	if v898 != 0 {
		goto L234
	} else {
		goto L235
	}
L231:
	;
	goto L232
L232:
	;
	v969 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 752, 1))))
	if v969 == int32(1) {
		goto L237
	} else {
		goto L238
	}
L233:
	;
	goto L229
L234:
	;
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 756, 4)))
	base.MemoryCopy(m, v899, v851-v884, v898)
	goto L236
L235:
	;
	goto L236
L236:
	;
	v903 = v886 - int32(5)
	v904 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 0, 1))))
	v906 = v904 & int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 0, 1))) = uint8(v906)
	v908 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 760, 2))))
	v909 = int32(2)
	v911 = int32(8)
	v917 = v878 + (v881<<(uint(v911)%32) | int32(base.Ui32(v881)>>(uint(v911)%32))) - v886
	v920 = int32(65280)
	v924 = v917<<(uint(v911)%32) | int32(base.Ui32(v917&v920)>>(uint(v911)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886-v909)), 0, 2))) = uint16(v924)
	v927 = v886 - int32(4)
	v928 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 1, 1))))
	v935 = v928&int32(7) | v908<<(uint(int32(3))%32) + int32(16)
	v942 = v935<<(uint(v911)%32) | int32(base.Ui32(v935&v920)>>(uint(v911)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 0, 2))) = uint16(v942)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 740, 4))) = v886
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 756, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 756, 4))) = v945 + v898
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 760, 4)))
	v949 = int32(1)
	v950 = v948 + v949
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 760, 4))) = v950
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 764, 4))) = v952 + int32(base.Ui32(v948<<(uint(v949)%32)+v909)>>(uint(v909)%32)) - (int32(base.Ui32(v950<<(uint(v949)%32)+v909)>>(uint(v909)%32)) + v898)
	goto L233
L237:
	;
	v973 = v851 - int32(5)
	v974 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))) = uint8(v974)
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v976
	F__ZN8PageBulk10insertPageILNS_6formatE1EEEvPhPt(m, v807, v851, v863)
	mBase = m.M
	v979 = m.ExcPending
	if v979 != 0 {
		goto L9
	} else {
		goto L240
	}
L238:
	;
	goto L239
L239:
	;
	v985 = v851 - int32(6)
	v986 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985)), 4, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 2))) = uint16(v986)
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v988
	F__ZN8PageBulk10insertPageILNS_6formatE0EEEvPhPt(m, v807, v851, v863)
	mBase = m.M
	v991 = m.ExcPending
	if v991 != 0 {
		goto L9
	} else {
		goto L241
	}
L240:
	;
	v980 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 4, 1))) = uint8(v980)
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 0, 4))) = v982
	goto L229
L241:
	;
	v992 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985)), 4, 2))) = uint16(v992)
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985)), 0, 4))) = v994
	goto L229
L242:
	;
	v1838 = int32(0)
	goto L1
L243:
	;
	goto L244
L244:
	;
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v1000 != 0 {
		goto L245
	} else {
		goto L246
	}
L245:
	;
	v1006 = int32(0)
	v1009 = int32(4)
	goto L248
L246:
	;
	goto L247
L247:
	;
	v1321 = m.G0
	v1323 = v1321 - int32(112)
	m.G0 = v1323
	v1325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 732, 4)))
	v1326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 51, 1))))
	if v1326 != 0 {
		goto L291
	} else {
		goto L292
	}
L248:
	;
	v1017 = v1006 + int32(1)
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32((v1018-v1019)>>(uint(int32(2))%32)) <= base.Ui32(v1017) {
		goto L5
	} else {
		goto L250
	}
L249:
	;
	goto L247
L250:
	;
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019+v1009)), 0, 4)))
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 732, 4)))
	v1027 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026)), 51, 1))))
	if v1027 != 0 {
		goto L252
	} else {
		goto L253
	}
L251:
	;
	v1293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 732, 4)))
	v1294 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 51, 1))) = uint8(v1294)
	v1296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 728, 4)))
	v1299 = base.AtomicRmwAdd32(m, v1296, int32(180), int32(1))
	F__ZN5mtr_t6commitEv(m, v1025+int32(8))
	mBase = m.M
	v1303 = m.ExcPending
	if v1303 != 0 {
		goto L9
	} else {
		goto L288
	}
L252:
	;
	v1030 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026+int32(42))), 0, 2))))
	v1031 = int32(8)
	v1035 = v1030<<(uint(v1031)%32) | int32(base.Ui32(v1030)>>(uint(v1031)%32))
	v1037 = v1035 & int32(65535)
	if base.I32_extend16_s(v1035) < int32(0) {
		goto L257
	} else {
		goto L258
	}
L253:
	;
	goto L254
L254:
	;
	v1089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 736, 4)))
	if v1089 != 0 {
		goto L265
	} else {
		goto L266
	}
L255:
	;
	if v1082-int32(1) == v1083 {
		goto L251
	} else {
		goto L264
	}
L256:
	;
	v1082 = v1079
	v1083 = int32(0)
	goto L255
L257:
	;
	v1042 = v1037 & int32(32767)
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 740, 4)))
	v1046 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043-int32(4))), 0, 2))))
	v1047 = int32(8)
	v1055 = int32(base.Ui32((v1046<<(uint(v1047)%32)|int32(base.Ui32(v1046)>>(uint(v1047)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v1055 != 0 {
		v1082 = v1042
		v1083 = v1055
		goto L255
	} else {
		goto L260
	}
L258:
	;
	goto L259
L259:
	;
	v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 740, 4)))
	v1064 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061-int32(5))), 0, 2))))
	v1065 = int32(8)
	v1073 = int32(base.Ui32((v1064<<(uint(v1065)%32)|int32(base.Ui32(v1064)>>(uint(v1065)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v1073 != 0 {
		v1082 = v1037
		v1083 = v1073
		goto L255
	} else {
		goto L262
	}
L260:
	;
	v1058 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026+int32(40))), 0, 2))))
	if v1058 != int32(30720) {
		v1079 = v1042
		goto L256
	} else {
		goto L261
	}
L261:
	;
	goto L251
L262:
	;
	v1076 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026+int32(40))), 0, 2))))
	if v1076 == int32(32000) {
		goto L251
	} else {
		goto L263
	}
L263:
	;
	v1079 = v1037
	goto L256
L264:
	;
	goto L254
L265:
	;
	v1090 = int32(0)
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 732, 4)))
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1100 = v1097 + v1099
	v1101 = int32(-10)
	v1102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097)), 97, 2))))
	v1103 = int32(8)
	v1109 = v1102<<(uint(v1103)%32) | int32(base.Ui32(v1102)>>(uint(v1103)%32)) + int32(99)
	if v1109&int32(65535) == int32(112) {
		v1207 = v1090
		v1208 = v1101
		goto L270
	} else {
		goto L271
	}
L266:
	;
	goto L267
L267:
	;
	v1284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 752, 1))))
	if v1284 == int32(1) {
		goto L283
	} else {
		goto L284
	}
L268:
	;
	goto L251
L269:
	;
	v1223 = int32(28672)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 0, 2))) = uint16(v1223)
	v1225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 732, 4)))
	v1228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1225)), 107, 1))))
	v1231 = v1218 + int32(1) | v1228&int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1225)), 107, 1))) = uint8(v1231)
	v1233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 760, 4)))
	if v1233 != 0 {
		goto L280
	} else {
		goto L281
	}
L270:
	;
	v1216 = v1208 + v1100 - int32(2)
	v1218 = v1207
	goto L269
L271:
	;
	v1116 = v1109
	v1117 = v1090
	v1118 = v1101
	v1120 = v1097
	v1121 = v1099
	goto L272
L272:
	;
	v1123 = v1116 & int32(65535)
	v1125 = v1117 + int32(1)
	if v1125 == int32(4) {
		goto L274
	} else {
		goto L275
	}
L273:
	;
	if v1155 == int32(-10) {
		v1207 = v1154
		v1208 = v1155
		goto L270
	} else {
		goto L278
	}
L274:
	;
	v1129 = v1118 - int32(2)
	v1131 = int32(8)
	v1137 = v1116<<(uint(v1131)%32) | int32(base.Ui32(v1116&int32(65280))>>(uint(v1131)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100+v1129)), 0, 2))) = uint16(v1137)
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 732, 4)))
	v1142 = v1139 + v1123 - int32(5)
	v1143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1142)), 0, 1))))
	v1147 = v1143&int32(240) | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1142)), 0, 1))) = uint8(v1147)
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 732, 4)))
	v1154 = int32(0)
	v1155 = v1129
	v1156 = v1151
	v1157 = v1150
	goto L276
L275:
	;
	v1154 = v1125
	v1155 = v1118
	v1156 = v1120
	v1157 = v1121
	goto L276
L276:
	;
	v1161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1123+v1156-int32(2))), 0, 2))))
	v1162 = int32(8)
	v1167 = int32(65535)
	v1172 = ((v1161<<(uint(v1162)%32)|int32(base.Ui32(v1161)>>(uint(v1162)%32)))&v1167 + v1123) & (v1157 + v1167)
	if v1172&v1167 != int32(112) {
		v1116 = v1172
		v1117 = v1154
		v1118 = v1155
		v1120 = v1156
		v1121 = v1157
		goto L272
	} else {
		goto L277
	}
L277:
	;
	goto L273
L278:
	;
	if base.Ui32(int32(8)) < base.Ui32(v1154+int32(5)) {
		v1207 = v1154
		v1208 = v1155
		goto L270
	} else {
		goto L279
	}
L279:
	;
	v1183 = v1155 + v1100
	v1187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 0, 2))))
	v1188 = int32(8)
	v1197 = v1183&(int32(0)-v1157) + (v1187<<(uint(v1188)%32)|int32(base.Ui32(v1187)>>(uint(v1188)%32)))&int32(65535) - int32(5)
	v1198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 0, 1))))
	v1200 = v1198 & int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 0, 1))) = uint8(v1200)
	v1216 = v1183
	v1218 = v1154 + int32(4)
	goto L269
L280:
	;
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 732, 4)))
	v1238 = int32(2)
	v1239 = base.I32_div_s(v1100-int32(10)-v1216, v1238)
	v1241 = v1239 + int32(1)
	v1242 = int32(8)
	v1244 = int32(65280)
	v1248 = v1241<<(uint(v1242)%32) | int32(base.Ui32(v1241&v1244)>>(uint(v1242)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1234)), 38, 2))) = uint16(v1248)
	v1250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 732, 4)))
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 756, 4)))
	v1252 = v1251 - v1250
	v1259 = v1252<<(uint(v1242)%32) | int32(base.Ui32(v1252&v1244)>>(uint(v1242)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1250)), 40, 2))) = uint16(v1259)
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 732, 4)))
	v1262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 760, 2))))
	v1264 = v1262 + v1238
	v1273 = v1264<<(uint(v1242)%32) | int32(base.Ui32((v1264|int32(32768))&v1244)>>(uint(v1242)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1261)), 42, 2))) = uint16(v1273)
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 732, 4)))
	v1276 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 760, 2))))
	v1281 = v1276<<(uint(v1242)%32) | int32(base.Ui32(v1276)>>(uint(v1242)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 54, 2))) = uint16(v1281)
	goto L282
L281:
	;
	goto L282
L282:
	;
	goto L268
L283:
	;
	F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv(m, v1025)
	mBase = m.M
	v1288 = m.ExcPending
	if v1288 != 0 {
		goto L9
	} else {
		goto L286
	}
L284:
	;
	goto L285
L285:
	;
	F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv(m, v1025)
	mBase = m.M
	v1290 = m.ExcPending
	if v1290 != 0 {
		goto L9
	} else {
		goto L287
	}
L286:
	;
	goto L251
L287:
	;
	goto L251
L288:
	;
	v1306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v1017) < base.Ui32(v1306) {
		v1006 = v1017
		v1009 = v1009 + int32(4)
		goto L248
	} else {
		goto L289
	}
L289:
	;
	goto L249
L290:
	;
	v1592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 732, 4)))
	v1593 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 51, 1))) = uint8(v1593)
	v1595, v1595__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1323, int32(88), v1595, v1595__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 48, 8))) = int64(8589934592)
	v1600 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 40, 8))) = v1600
	base.Simd_p_v128_store(m, v1323, int32(24), v1595, v1595__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 56, 8))) = v1600
	v1607 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 64, 4))) = v1607
	base.Simd_p_v128_store(m, v1323, int32(72), v1595, v1595__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 104, 4))) = v1607
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 16, 4))) = v863
	v1615 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 88, 4))) = v1615
	v1617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 8, 4))) = v1617
	v1619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 740, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 12, 4))) = v1619
	v1621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 728, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 20, 4))) = v1621
	v1623 = int32(8)
	v1628 = F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op(m, v1323+v1623, v863, v407, v807+v1623, v1615)
	mBase = m.M
	v1629 = m.ExcPending
	if v1629 != 0 {
		goto L9
	} else {
		goto L327
	}
L291:
	;
	v1329 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325+int32(42))), 0, 2))))
	v1330 = int32(8)
	v1334 = v1329<<(uint(v1330)%32) | int32(base.Ui32(v1329)>>(uint(v1330)%32))
	v1336 = v1334 & int32(65535)
	if base.I32_extend16_s(v1334) < int32(0) {
		goto L296
	} else {
		goto L297
	}
L292:
	;
	goto L293
L293:
	;
	v1388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 736, 4)))
	if v1388 != 0 {
		goto L304
	} else {
		goto L305
	}
L294:
	;
	if v1382-int32(1) == v1381 {
		goto L290
	} else {
		goto L303
	}
L295:
	;
	v1381 = int32(0)
	v1382 = v1379
	goto L294
L296:
	;
	v1341 = v1336 & int32(32767)
	v1342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 740, 4)))
	v1345 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342-int32(4))), 0, 2))))
	v1346 = int32(8)
	v1354 = int32(base.Ui32((v1345<<(uint(v1346)%32)|int32(base.Ui32(v1345)>>(uint(v1346)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v1354 != 0 {
		v1381 = v1354
		v1382 = v1341
		goto L294
	} else {
		goto L299
	}
L297:
	;
	goto L298
L298:
	;
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 740, 4)))
	v1363 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360-int32(5))), 0, 2))))
	v1364 = int32(8)
	v1372 = int32(base.Ui32((v1363<<(uint(v1364)%32)|int32(base.Ui32(v1363)>>(uint(v1364)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v1372 != 0 {
		v1381 = v1372
		v1382 = v1336
		goto L294
	} else {
		goto L301
	}
L299:
	;
	v1357 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325+int32(40))), 0, 2))))
	if v1357 != int32(30720) {
		v1379 = v1341
		goto L295
	} else {
		goto L300
	}
L300:
	;
	goto L290
L301:
	;
	v1375 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325+int32(40))), 0, 2))))
	if v1375 == int32(32000) {
		goto L290
	} else {
		goto L302
	}
L302:
	;
	v1379 = v1336
	goto L295
L303:
	;
	goto L293
L304:
	;
	v1389 = int32(0)
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 732, 4)))
	v1398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1399 = v1396 + v1398
	v1400 = int32(-10)
	v1401 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 97, 2))))
	v1402 = int32(8)
	v1408 = v1401<<(uint(v1402)%32) | int32(base.Ui32(v1401)>>(uint(v1402)%32)) + int32(99)
	if v1408&int32(65535) == int32(112) {
		v1506 = v1389
		v1507 = v1400
		goto L309
	} else {
		goto L310
	}
L305:
	;
	goto L306
L306:
	;
	v1583 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 752, 1))))
	if v1583 == int32(1) {
		goto L322
	} else {
		goto L323
	}
L307:
	;
	goto L290
L308:
	;
	v1522 = int32(28672)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1515)), 0, 2))) = uint16(v1522)
	v1524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 732, 4)))
	v1527 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1524)), 107, 1))))
	v1530 = v1517 + int32(1) | v1527&int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1524)), 107, 1))) = uint8(v1530)
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 760, 4)))
	if v1532 != 0 {
		goto L319
	} else {
		goto L320
	}
L309:
	;
	v1515 = v1507 + v1399 - int32(2)
	v1517 = v1506
	goto L308
L310:
	;
	v1415 = v1408
	v1416 = v1389
	v1417 = v1400
	v1419 = v1396
	v1420 = v1398
	goto L311
L311:
	;
	v1422 = v1415 & int32(65535)
	v1424 = v1416 + int32(1)
	if v1424 == int32(4) {
		goto L313
	} else {
		goto L314
	}
L312:
	;
	if v1454 == int32(-10) {
		v1506 = v1453
		v1507 = v1454
		goto L309
	} else {
		goto L317
	}
L313:
	;
	v1428 = v1417 - int32(2)
	v1430 = int32(8)
	v1436 = v1415<<(uint(v1430)%32) | int32(base.Ui32(v1415&int32(65280))>>(uint(v1430)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1399+v1428)), 0, 2))) = uint16(v1436)
	v1438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 732, 4)))
	v1441 = v1438 + v1422 - int32(5)
	v1442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1441)), 0, 1))))
	v1446 = v1442&int32(240) | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1441)), 0, 1))) = uint8(v1446)
	v1449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 732, 4)))
	v1453 = int32(0)
	v1454 = v1428
	v1455 = v1450
	v1456 = v1449
	goto L315
L314:
	;
	v1453 = v1424
	v1454 = v1417
	v1455 = v1419
	v1456 = v1420
	goto L315
L315:
	;
	v1460 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422+v1455-int32(2))), 0, 2))))
	v1461 = int32(8)
	v1466 = int32(65535)
	v1471 = ((v1460<<(uint(v1461)%32)|int32(base.Ui32(v1460)>>(uint(v1461)%32)))&v1466 + v1422) & (v1456 + v1466)
	if v1471&v1466 != int32(112) {
		v1415 = v1471
		v1416 = v1453
		v1417 = v1454
		v1419 = v1455
		v1420 = v1456
		goto L311
	} else {
		goto L316
	}
L316:
	;
	goto L312
L317:
	;
	if base.Ui32(int32(8)) < base.Ui32(v1453+int32(5)) {
		v1506 = v1453
		v1507 = v1454
		goto L309
	} else {
		goto L318
	}
L318:
	;
	v1482 = v1454 + v1399
	v1486 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 0, 2))))
	v1487 = int32(8)
	v1496 = v1482&(int32(0)-v1456) + (v1486<<(uint(v1487)%32)|int32(base.Ui32(v1486)>>(uint(v1487)%32)))&int32(65535) - int32(5)
	v1497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1496)), 0, 1))))
	v1499 = v1497 & int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1496)), 0, 1))) = uint8(v1499)
	v1515 = v1482
	v1517 = v1453 + int32(4)
	goto L308
L319:
	;
	v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 732, 4)))
	v1537 = int32(2)
	v1538 = base.I32_div_s(v1399-int32(10)-v1515, v1537)
	v1540 = v1538 + int32(1)
	v1541 = int32(8)
	v1543 = int32(65280)
	v1547 = v1540<<(uint(v1541)%32) | int32(base.Ui32(v1540&v1543)>>(uint(v1541)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1533)), 38, 2))) = uint16(v1547)
	v1549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 732, 4)))
	v1550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 756, 4)))
	v1551 = v1550 - v1549
	v1558 = v1551<<(uint(v1541)%32) | int32(base.Ui32(v1551&v1543)>>(uint(v1541)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 40, 2))) = uint16(v1558)
	v1560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 732, 4)))
	v1561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 760, 2))))
	v1563 = v1561 + v1537
	v1572 = v1563<<(uint(v1541)%32) | int32(base.Ui32((v1563|int32(32768))&v1543)>>(uint(v1541)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1560)), 42, 2))) = uint16(v1572)
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 732, 4)))
	v1575 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 760, 2))))
	v1580 = v1575<<(uint(v1541)%32) | int32(base.Ui32(v1575)>>(uint(v1541)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574)), 54, 2))) = uint16(v1580)
	goto L321
L320:
	;
	goto L321
L321:
	;
	goto L307
L322:
	;
	F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv(m, v807)
	mBase = m.M
	v1587 = m.ExcPending
	if v1587 != 0 {
		goto L9
	} else {
		goto L325
	}
L323:
	;
	goto L324
L324:
	;
	F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv(m, v807)
	mBase = m.M
	v1589 = m.ExcPending
	if v1589 != 0 {
		goto L9
	} else {
		goto L326
	}
L325:
	;
	goto L290
L326:
	;
	goto L290
L327:
	;
	m.G0 = v1323 + int32(112)
	v1633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v1633 == int32(0) {
		v1822 = v1628
		goto L2
	} else {
		goto L328
	}
L328:
	;
	v1643 = int32(0)
	v1644 = int32(4)
	goto L329
L329:
	;
	v1652 = v1643 + int32(1)
	v1653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v1654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32((v1653-v1654)>>(uint(int32(2))%32)) <= base.Ui32(v1652) {
		goto L5
	} else {
		goto L331
	}
L330:
	;
	v1807 = v1628
	goto L3
L331:
	;
	v1660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1654+v1644)), 0, 4)))
	v1662 = v1660 + int32(8)
	v1663 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 688, 4))) = v1663
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 160, 4))) = v1663
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 4, 2))) = uint16(v1663)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 0, 4))) = v1663
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 16, 4))) = v1663
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 712, 4))) = v1663
	v1680 = v1660 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 176, 4))) = v1680
	v1683 = v1660 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 168, 4))) = v1683
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 164, 4))) = v1683
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 172, 4))) = v1680
	v1687 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 6, 1))))
	v1689 = v1687 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 6, 1))) = uint8(v1689)
	goto L332
L332:
	;
	v1691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 4, 4)))
	v1692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1691)), 16, 4)))
	v1693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1692)), 28, 4)))
	v1694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1693)), 32, 4)))
	if v1694 != 0 {
		goto L333
	} else {
		goto L334
	}
L333:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 24, 4))) = v1693
	goto L335
L334:
	;
	goto L335
L335:
	;
	v1696 = m.G1
	v1699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1696+int32(4))), 0, 4)))
	goto L337
L336:
	;
	v1727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 728, 4)))
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 32, 4)))
	v1729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 36, 4)))
	if base.Ui32(v1729) <= base.Ui32(v1728) {
		goto L349
	} else {
		goto L350
	}
L337:
	;
	v1700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 728, 4)))
	v1702 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1700, int32(164), 4)))))
	if v1699 == v1702 {
		goto L338
	} else {
		goto L339
	}
L338:
	;
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1700)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1700)), 160, 4))) = v1704 + int32(1)
	goto L336
L339:
	;
	goto L340
L340:
	;
	v1709 = v1700 + int32(32)
	v1710 = int32(0)
	v1713 = base.AtomicRmwCmpxchg32(m, v1709, v1710, v1710, int32(3))
	if v1713 != 0 {
		goto L341
	} else {
		goto L342
	}
L341:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v1709)
	mBase = m.M
	v1715 = m.ExcPending
	if v1715 != 0 {
		goto L9
	} else {
		goto L344
	}
L342:
	;
	goto L343
L343:
	;
	v1718 = base.AtomicRmwOr32(m, v1700, int32(156), int32(-2147483648))
	if v1718 != 0 {
		goto L345
	} else {
		goto L346
	}
L344:
	;
	goto L343
L345:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v1709, v1718)
	mBase = m.M
	v1720 = m.ExcPending
	if v1720 != 0 {
		goto L9
	} else {
		goto L348
	}
L346:
	;
	goto L347
L347:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1700)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1700, int32(164), 4))), uint32(v1699))
	goto L336
L348:
	;
	goto L347
L349:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v1660+int32(28), v1660+int32(40), int32(8))
	mBase = m.M
	v1737 = m.ExcPending
	if v1737 != 0 {
		goto L9
	} else {
		goto L352
	}
L350:
	;
	v1739 = v1728
	goto L351
L351:
	;
	v1740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 28, 4)))
	v1743 = v1740 + v1739<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1743)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1743)), 0, 4))) = v1727
	v1747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 32, 4))) = v1747 + int32(1)
	v1753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v1652) < base.Ui32(v1753) {
		v1643 = v1652
		v1644 = v1644 + int32(4)
		goto L329
	} else {
		goto L353
	}
L352:
	;
	v1738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 32, 4)))
	v1739 = v1738
	goto L351
L353:
	;
	goto L330
L354:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L355:
	;
	if v598 == int32(0) {
		goto L357
	} else {
		goto L358
	}
L356:
	;
	v1807 = v1778
	goto L3
L357:
	;
	F_dlfree(m, v598)
	mBase = m.M
	goto L356
L358:
	;
	v1790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1790 == int32(0) {
		goto L357
	} else {
		goto L359
	}
L359:
	;
	v1794 = F_malloc_usable_size(m, v598)
	mBase = m.M
	v1797 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1794))
	goto L357
L360:
	;
	v1822 = v1807
	goto L2
L361:
	;
	v1838 = v1822
	goto L1
}
func F__ZN7Manager7eventCbEPviS0_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int64
	_ = v66
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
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
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int64
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int64
	_ = v217
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v235 int64
	_ = v235
	var v240 int64
	_ = v240
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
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
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v279 int64
	_ = v279
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int64
	_ = v294
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int64
	_ = v304
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v327 int64
	_ = v327
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	switch l1 - int32(1) {
	case 0:
		goto L10
	case 1:
		goto L8
	default:
		goto L7
	case 6:
		goto L9
	case 7:
		goto L11
	}
L1:
	;
	m.G0 = v10 + int32(32)
	return v386
L2:
	;
	F__ZNSt3__25mutex6unlockEv(m, v7)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L12
	} else {
		goto L141
	}
L3:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 222, 1))))
	if v330 != int32(1) {
		goto L2
	} else {
		goto L123
	}
L4:
	;
	v312 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 31, 1))))
	if int32(0) <= v312 {
		goto L3
	} else {
		goto L118
	}
L5:
	;
	v294 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 624, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 624, 8))) = v294 + int64(1)
	F__ZNSt3__218condition_variable10notify_oneEv(m, v7+int32(120))
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L12
	} else {
		goto L115
	}
L6:
	;
	F__ZNSt3__25mutex6unlockEv(m, v7)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L12
	} else {
		goto L114
	}
L7:
	;
	if base.Ui32(l1-int32(5)) <= base.Ui32(int32(1)) {
		goto L50
	} else {
		goto L51
	}
L8:
	;
	v126 = F__ZN7Manager6finishEP7Sessionjb(m, v7, l0, l3, int32(0))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L12
	} else {
		goto L49
	}
L9:
	;
	v90 = l0 + int32(40)
	F__ZNSt3__25mutex4lockEv(m, v90)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L12
	} else {
		goto L38
	}
L10:
	;
	v78 = l0 + int32(40)
	F__ZNSt3__25mutex4lockEv(m, v78)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L12
	} else {
		goto L34
	}
L11:
	;
	F__ZNSt3__25mutex4lockEv(m, v7)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 576, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 576, 8))) = v18 + int64(1)
	if l3 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 572, 4)))
	if v24 != int32(1) {
		goto L3
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v27 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 568, 1))) = uint8(v27)
	goto L18
L17:
	;
	goto L16
L18:
	;
	v30 = F__Znwm(m, int32(16))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v70 = int32(m.ExcTag)
	v71 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZNSt3__25mutex6unlockEv(m, v7)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L12
	} else {
		goto L33
	}
L21:
	;
	v32 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 14, 1))) = uint8(v32)
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8682964, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8))) = v35
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8682970, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 6, 8))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v30
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = int64(-9223371968135299058)
	goto L22
L22:
	;
	F__ZN7Manager12poisonLockedERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, v7, v10+int32(20))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v47 = int32(m.ExcTag)
	v48 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 31, 1))))
	if v51 < int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L4
L26:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	if v55 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L28
L28:
	;
	{
		m.ExcTag = uint32(v47)
		m.ExcVals[0] = uint64(v48)
		m.ExcPending = 1
	}
	goto L20
L29:
	;
	goto L28
L30:
	;
	F_dlfree(m, v55)
	mBase = m.M
	goto L29
L31:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v59 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v63 = F_malloc_usable_size(m, v55)
	mBase = m.M
	v66 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v63))
	goto L30
L33:
	;
	{
		m.ExcTag = uint32(v70)
		m.ExcVals[0] = uint64(v71)
		m.ExcPending = 1
	}
	goto L12
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = l2
	F__ZNSt3__25mutex6unlockEv(m, v78)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L12
	} else {
		goto L35
	}
L35:
	;
	F__ZNSt3__25mutex4lockEv(m, v7)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L12
	} else {
		goto L36
	}
L36:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 531, 1))))
	if v87 != 0 {
		v291 = int32(1)
		goto L6
	} else {
		goto L37
	}
L37:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 530, 1))))
	v291 = v88
	goto L6
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = int32(0)
	F__ZNSt3__25mutex6unlockEv(m, v90)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L12
	} else {
		goto L39
	}
L39:
	;
	F__ZNSt3__25mutex4lockEv(m, v7)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L12
	} else {
		goto L40
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = l3
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 222, 1))))
	if v102 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v105 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 1))) = uint8(v105)
	goto L43
L42:
	;
	goto L43
L43:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v107<<(uint(int32(3))%32))), 216, 4)))
	v112 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 288, 1))) = uint8(v112)
	goto L44
L44:
	;
	v115 = v7 + int32(24)
	F__ZNSt3__25mutex4lockEv(m, v115)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v118 = int32(m.ExcTag)
	v119 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZNSt3__25mutex6unlockEv(m, v7)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L12
	} else {
		goto L48
	}
L47:
	;
	goto L5
L48:
	;
	{
		m.ExcTag = uint32(v118)
		m.ExcVals[0] = uint64(v119)
		m.ExcPending = 1
	}
	goto L12
L49:
	;
	v386 = v126
	goto L1
L50:
	;
	v134 = F__ZN7Manager6finishEP7Sessionjb(m, v7, l0, l3, base.B2i32(l1 == int32(6)))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L12
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	switch l1 - int32(3) {
	case 0:
		goto L55
	case 1:
		goto L54
	default:
		v386 = int32(0)
		goto L1
	}
L53:
	;
	v386 = v134
	goto L1
L54:
	;
	v164 = F__ZN7Manager5admitEP7Session(m, v7, l0)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L12
	} else {
		goto L67
	}
L55:
	;
	F__ZNSt3__25mutex4lockEv(m, v7)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L12
	} else {
		goto L56
	}
L56:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 529, 1))))
	if v141 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 222, 1))))
	F__ZNSt3__25mutex6unlockEv(m, v7)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L12
	} else {
		goto L63
	}
L58:
	;
	F__ZNSt3__25mutex6unlockEv(m, v7)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L12
	} else {
		goto L62
	}
L59:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 531, 1))))
	if v142 != 0 {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v143 = int32(1)
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 530, 1))))
	if v144 != v143 {
		goto L57
	} else {
		goto L61
	}
L61:
	;
	goto L58
L62:
	;
	v386 = int32(1)
	goto L1
L63:
	;
	if v151 != 0 {
		v386 = v143
		goto L1
	} else {
		goto L64
	}
L64:
	;
	v155 = l0 + int32(16)
	F__ZNSt3__25mutex4lockEv(m, v155)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L12
	} else {
		goto L65
	}
L65:
	;
	v158 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 218, 1))) = uint8(v158)
	F__ZNSt3__25mutex6unlockEv(m, v155)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L12
	} else {
		goto L66
	}
L66:
	;
	v386 = int32(0)
	goto L1
L67:
	;
	if v164 == int32(0) {
		v386 = int32(1)
		goto L1
	} else {
		goto L68
	}
L68:
	;
	F__ZNSt3__25mutex4lockEv(m, v7)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L12
	} else {
		goto L69
	}
L69:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v173 = v7 + v170<<(uint(int32(3))%32)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v174
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v176
	if v176 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v180 = base.AtomicRmwAdd32(m, v176, int32(4), int32(1))
	goto L72
L71:
	;
	goto L72
L72:
	;
	v181 = int32(1)
	if v174 == int32(0) {
		v284 = v181
		goto L73
	} else {
		goto L74
	}
L73:
	;
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v10+int32(12))
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L12
	} else {
		goto L113
	}
L74:
	;
	if l0 != v174 {
		v284 = v181
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 529, 1))))
	if v185 != 0 {
		v284 = v181
		goto L73
	} else {
		goto L76
	}
L76:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 531, 1))))
	if v186 != 0 {
		v284 = v181
		goto L73
	} else {
		goto L77
	}
L77:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 530, 1))))
	if v187 != 0 {
		v284 = v181
		goto L73
	} else {
		goto L78
	}
L78:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 222, 1))))
	if v188 != 0 {
		v284 = v181
		goto L73
	} else {
		goto L79
	}
L79:
	;
	v189 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 291, 1))) = uint8(v189)
	goto L81
L80:
	;
	v264 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 11, 1))))
	if v264 < int32(0) {
		goto L106
	} else {
		goto L107
	}
L81:
	;
	v192 = l0 + int32(16)
	F__ZNSt3__25mutex4lockEv(m, v192)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 531, 1))))
	if v262 != 0 {
		v284 = int32(1)
		goto L73
	} else {
		goto L105
	}
L83:
	;
	v250 = int32(m.ExcTag)
	v251 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v10+int32(12))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L12
	} else {
		goto L103
	}
L84:
	;
	v195 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 223, 1))) = uint8(v195)
	v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = v197
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 1))))
	F__ZNSt3__25mutex6unlockEv(m, v192)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = l3
	if v199 != int32(1) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = int32(3)
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8))) = v240 + int64(1)
	F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE(m, v7, v10+int32(12))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L83
	} else {
		goto L102
	}
L87:
	;
	if l3 == int32(1) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	if l3 == int32(25) {
		goto L86
	} else {
		goto L89
	}
L89:
	;
	v212 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v10+int32(20), int32(8609112))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L83
	} else {
		goto L90
	}
L90:
	;
	goto L91
L91:
	;
	F__ZN7Manager12poisonLockedERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, v7, v212)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v216 = int32(m.ExcTag)
	v217 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v220 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 11, 1))))
	if v220 < int32(0) {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	goto L80
L95:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	if v224 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	goto L97
L97:
	;
	{
		m.ExcTag = uint32(v216)
		m.ExcVals[0] = uint64(v217)
		m.ExcPending = 1
	}
	goto L83
L98:
	;
	goto L97
L99:
	;
	F_dlfree(m, v224)
	mBase = m.M
	goto L98
L100:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v228 == int32(0) {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v232 = F_malloc_usable_size(m, v224)
	mBase = m.M
	v235 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v232))
	goto L99
L102:
	;
	goto L82
L103:
	;
	F__ZNSt3__25mutex6unlockEv(m, v7)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L12
	} else {
		goto L104
	}
L104:
	;
	{
		m.ExcTag = uint32(v250)
		m.ExcVals[0] = uint64(v251)
		m.ExcPending = 1
	}
	goto L12
L105:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 530, 1))))
	v284 = v263
	goto L73
L106:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	if v268 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L107:
	;
	goto L108
L108:
	;
	v284 = int32(1)
	goto L73
L109:
	;
	goto L108
L110:
	;
	F_dlfree(m, v268)
	mBase = m.M
	goto L109
L111:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v272 == int32(0) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v276 = F_malloc_usable_size(m, v268)
	mBase = m.M
	v279 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v276))
	goto L110
L113:
	;
	v291 = v284
	goto L6
L114:
	;
	v386 = v291
	goto L1
L115:
	;
	F__ZNSt3__25mutex6unlockEv(m, v115)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L12
	} else {
		goto L116
	}
L116:
	;
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 632, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 632, 8))) = v304 + int64(1)
	F__ZNSt3__218condition_variable10notify_allEv(m, v7+int32(72))
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L12
	} else {
		goto L117
	}
L117:
	;
	goto L2
L118:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	if v316 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	goto L3
L120:
	;
	F_dlfree(m, v316)
	mBase = m.M
	goto L119
L121:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v320 == int32(0) {
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v324 = F_malloc_usable_size(m, v316)
	mBase = m.M
	v327 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v324))
	goto L120
L123:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 572, 4)))
	if v333 != int32(4) {
		goto L2
	} else {
		goto L124
	}
L124:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 531, 1))))
	if v336 != 0 {
		goto L2
	} else {
		goto L125
	}
L125:
	;
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 530, 1))))
	F__ZNSt3__25mutex6unlockEv(m, v7)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L12
	} else {
		goto L126
	}
L126:
	;
	v340 = int32(0)
	if v337 != 0 {
		v386 = v340
		goto L1
	} else {
		goto L127
	}
L127:
	;
	v341 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v341)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v7
	F__ZNSt3__25mutex4lockEv(m, v7)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L12
	} else {
		goto L128
	}
L128:
	;
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 531, 1))))
	if v346 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	goto L132
L130:
	;
	goto L131
L131:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v376)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L12
	} else {
		goto L140
	}
L132:
	;
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 530, 1))))
	if v357 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
	if v367 != int32(1) {
		v386 = v340
		goto L1
	} else {
		goto L139
	}
L134:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, v7+int32(72), v10+int32(20))
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L12
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	goto L133
L137:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 531, 1))))
	if v364 != int32(1) {
		goto L132
	} else {
		goto L138
	}
L138:
	;
	goto L136
L139:
	;
	goto L131
L140:
	;
	v386 = v340
	goto L1
L141:
	;
	v386 = int32(0)
	goto L1
}
func F__ZN7analyseD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16827392)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v7 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l0 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v7 == v10 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = v7
	v14 = v10
	goto L4
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v16 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	m.T0[v18].(func(*base.Module, int32))(m, v16)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v22 = v14
	goto L8
L8:
	;
	v24 = v13 + int32(4)
	if v24 != v22 {
		v13 = v24
		v14 = v22
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return
L10:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v22 = v21
	goto L8
L11:
	;
	goto L5
L12:
	;
	return
L13:
	;
	F_dlfree(m, l0)
	mBase = m.M
	goto L12
L14:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v33 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v37 = F_malloc_usable_size(m, l0)
	mBase = m.M
	v40 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v37))
	goto L13
}
func F__ZN7handler10rebind_psiEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4))) = int32(0)
	return
}
func F__ZN7handler11ha_rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v33 int64
	_ = v33
	var v38 int64
	_ = v38
	var v41 int64
	_ = v41
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v50 int64
	_ = v50
	var v56 int32
	_ = v56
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
	var v64 int64
	_ = v64
	var v68 int64
	_ = v68
	var v69 int64
	_ = v69
	var v71 int64
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v111 int64
	_ = v111
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	goto L1
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
	if v11 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v77 != int32(134) {
		goto L23
	} else {
		goto L24
	}
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 288, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4)))
	v24 = m.G0
	v26 = v24 - int32(16)
	m.G0 = v26
	v29 = F_gettimeofday(m, v26)
	mBase = m.M
	if v29 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	return int32(0)
L8:
	;
	v77 = v16
	goto L3
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v41
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 10640, 4)))
	if v48 != 0 {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v41
	m.G0 = v26 + int32(16)
	goto L9
L11:
	;
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 8)))
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
	v41 = v32 + v33*int64(1000000)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v41 = v38 + int64(1)
	goto L10
L14:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 288, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L7
	} else {
		goto L18
	}
L15:
	;
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8))) = v49 + (v41 - v50)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 10640, 4))) = int32(0)
	goto L17
L16:
	;
	goto L17
L17:
	;
	goto L14
L18:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8))) = v64 + int64(1)
	v68 = F_my_timer_microseconds(m)
	mBase = m.M
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 8)))
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 8))) = v68 - v69 + v71
	F__Z24process_gap_time_trackerP3THDy(m, v62, v68)
	mBase = m.M
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
	if v75 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v77 = v58
	goto L3
L20:
	;
	F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v62, v75, v68)
	mBase = m.M
	goto L22
L21:
	;
	goto L22
L22:
	;
	goto L19
L23:
	;
	if v77 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 32, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 3536, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 3536, 4))) = v126 + int32(1)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 32, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 10404, 4)))
	if v132 != 0 {
		goto L41
	} else {
		goto L42
	}
L26:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 3532, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 3532, 4))) = v103 + int32(1)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 32, 4)))
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 10112, 8)))
	v111 = v109 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 10112, 8))) = v111
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 48, 4)))
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4544, 8)))
	if base.Ui64(v114) < base.Ui64(v111) {
		goto L34
	} else {
		goto L35
	}
L27:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
	if v84 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v85 = int32(456)
	goto L30
L29:
	;
	v85 = int32(448)
	goto L30
L30:
	;
	v86 = l0 + v85
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8))) = v87 + int64(1)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 120, 4)))
	if v92 == int32(0) {
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 36, 4)))
	if l1 != v95 {
		goto L26
	} else {
		goto L32
	}
L32:
	;
	v98 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v91, l0, int32(0))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L7
	} else {
		goto L33
	}
L33:
	;
	goto L26
L34:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v108)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L7
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v77 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L36
L38:
	;
	v121 = int32(2)
	goto L40
L39:
	;
	v121 = int32(0)
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 472, 4))) = v121
	return v77
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 472, 4))) = int32(2)
	return int32(188)
L42:
	;
	goto L43
L43:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 10632, 4)))
	if v137 == int32(0) {
		goto L1
	} else {
		goto L44
	}
L44:
	;
	F__ZN10Apc_target20process_apc_requestsEb(m, v131+int32(10624), int32(0))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L7
	} else {
		goto L45
	}
L45:
	;
	goto L1
}
func F__ZN7handler12keyread_timeEjmyy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v15 int64
	_ = v15
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int64
	_ = v44
	var v48 int64
	_ = v48
	var v54 int64
	_ = v54
	var v55 int64
	_ = v55
	var v63 int64
	_ = v63
	var v66 int64
	_ = v66
	var v69 int32
	_ = v69
	var v70 float64
	_ = v70
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4)))
	if v10 == int32(0) {
		v63 = l5
		v66 = int64(0)
	} else {
		if l5 == int64(0) {
			v15 = int64(1)
			if base.Ui64(l4) <= base.Ui64(v15) {
				v63 = v15
				v66 = base.I64_extend_i32_u(int32(base.Ui32(v10+int32(4095)) >> (uint(int32(12)) % 32)))
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 4)))
				v28 = v25 + l2*int32(120)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 84, 4)))
				if v29 != 0 {
					v39 = v29
					v40 = v39
				} else {
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 9, 1))))
					if v30&int32(2) != 0 {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 428, 4)))
						v40 = v34
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 396, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
						v39 = v36 + v37
						v40 = v39
					}
				}
				v44 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4))))
				v48 = base.I64_div_u_s(l4*base.I64_extend_i32_u(v40), int64(3))
				v54 = base.I64_div_u_s(v44+v48<<(uint(int64(2))%64)-int64(1), v44)
				v55 = base.I64_extend_i32_u(l3-int32(1)) + v54
				v63 = v55
				v66 = int64(base.Ui64(v55*v44) >> (uint(int64(12)) % 64))
			}
		} else {
			v63 = l5
			v66 = int64(base.Ui64(l5*base.I64_extend_i32_u(v10)) >> (uint(int64(12)) % 64))
		}
	}
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.F64_convert_i64_u(v66)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	v70 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_mul(v70, base.F64_convert_i64_u(v63))
	return
}
func F__ZN7handler16change_table_ptrEP5TABLEP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = l2 + int32(440)
	base.MemoryFill(m, l0+int32(432), int32(0), int32(632))
	return
}
func F__ZN7handler16ha_external_lockEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v25 int32
	_ = v25
	if l2 == int32(2) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		F__ZN5TABLE16unlock_hlindexesEv(m, v6)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 704, 4)))
			v16 = m.T0[v15].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if v16 != 0 {
					v18 = base.B2i32(l2 != int32(2))
				} else {
					v18 = int32(0)
				}
				if v18 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4))) = l2
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 700, 4)))
					v24 = m.T0[v23].(func(*base.Module, int32) int64)(m, l0)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v24
						return v16
					}
				} else {
					return v16
				}
			}
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 704, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v16 != 0 {
				v18 = base.B2i32(l2 != int32(2))
			} else {
				v18 = int32(0)
			}
			if v18 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4))) = l2
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 700, 4)))
				v24 = m.T0[v23].(func(*base.Module, int32) int64)(m, l0)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v24
					return v16
				}
			} else {
				return v16
			}
		}
	}
}
func F__ZN7handler16read_range_firstEPK12st_key_rangeS2_bb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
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
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	v4 = l3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 366, 1))) = uint8(v4)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 260, 4)))
	m.T0[v9].(func(*base.Module, int32, int32, int32))(m, l0, l2, int32(0))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 112, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v16*int32(120))), 72, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v20
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
		if l1 == int32(0) {
			v25 = F__ZN7handler14ha_index_firstEPh(m, l0, v22)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v32 = v25
				if v32 != 0 {
					if v32 == int32(120) {
						v36 = int32(137)
					} else {
						v36 = v32
					}
					return v36
				} else {
					v38 = int32(0)
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
					if v39 == v38 {
						v59 = v38
						return v59
					} else {
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 1))))
						if v42&int32(1) != 0 {
							v59 = v38
							return v59
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
							v48 = F__Z7key_cmpP16st_key_part_infoPKhj(m, v45, v46, v47)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								if v48 != 0 {
									v51 = v48
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
									v51 = v50
								}
								if v51 <= int32(0) {
									v59 = v38
									return v59
								} else {
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 360, 4)))
									m.T0[v55].(func(*base.Module, int32))(m, l0)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										v59 = int32(137)
										return v59
									}
								}
							}
						}
					}
				}
			}
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v30 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, l0, v22, v27, v28, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v32 = v30
				if v32 != 0 {
					if v32 == int32(120) {
						v36 = int32(137)
					} else {
						v36 = v32
					}
					return v36
				} else {
					v38 = int32(0)
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
					if v39 == v38 {
						v59 = v38
						return v59
					} else {
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 1))))
						if v42&int32(1) != 0 {
							v59 = v38
							return v59
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
							v48 = F__Z7key_cmpP16st_key_part_infoPKhj(m, v45, v46, v47)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								if v48 != 0 {
									v51 = v48
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
									v51 = v50
								}
								if v51 <= int32(0) {
									v59 = v38
									return v59
								} else {
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 360, 4)))
									m.T0[v55].(func(*base.Module, int32))(m, l0)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										v59 = int32(137)
										return v59
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN7handler17start_bulk_insertEyj(m *base.Module, l0 int32, l1 int64, l2 int32) {
	return
}
func F__ZN7handler18ha_bulk_update_rowEPKhS1_Py(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))))
	if v5 == int32(0) {
		v8 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))) = uint8(v8)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v13 != 0 {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
			if v14 != 0 {
				v17 = v14
			} else {
				v16 = F__current_thd(m)
				mBase = m.M
				v17 = v16
			}
		} else {
			v16 = F__current_thd(m)
			mBase = m.M
			v17 = v16
		}
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v22 = v17 + v19<<(uint(int32(5))%32)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 7560, 4)))
		if v23 == int32(0) {
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v26 != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 552, 4)))
				if v27 != 0 {
					v33 = v18
				} else {
					v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 7564, 1))))
					v30 = v28 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 7564, 1))) = uint8(v30)
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
					v33 = v32
				}
			} else {
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 7564, 1))))
				v30 = v28 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 7564, 1))) = uint8(v30)
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
				v33 = v32
			}
			v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 10, 1))))
			if v34&int32(1) == int32(0) {
			} else {
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 7564, 1))))
				v41 = v39 | int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 7564, 1))) = uint8(v41)
			}
		}
	} else {
	}
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 740, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		return int32(0)
	} else {
		return v47
	}
}
func F__ZN7handler18prepare_for_modifyEbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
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
	var v23 int32
	_ = v23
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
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
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = F__ZN5TABLE24open_hlindexes_for_writeEv(m, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = int32(0)
		v12 = base.B2i32(v7 != v11)
		if l1 == v11 {
			v69 = v12
			return v69
		} else {
			if v7 != 0 {
				v69 = v12
				return v69
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 733, 1))))
				if v17 != 0 {
					if l2 == int32(0) {
						v54 = int32(0)
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
						if v55 != 0 {
							v69 = v54
							return v69
						} else {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 604, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 664, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 424, 4)))
							v65 = F_alloc_root(m, v56+int32(560), v60+v61+v63)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v65
								v69 = v54
								return v69
							}
						}
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
						if v23 != l0 {
							v54 = int32(0)
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							if v55 != 0 {
								v69 = v54
								return v69
							} else {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 604, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 664, 4)))
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 424, 4)))
								v65 = F_alloc_root(m, v56+int32(560), v60+v61+v63)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v65
									v69 = v54
									return v69
								}
							}
						} else {
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 368, 4)))
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
							v30 = m.T0[v29].(func(*base.Module, int32, int32, int32) int32)(m, l0, v25, v27)
							mBase = m.M
							v31 = m.ExcPending
							if v31 != 0 {
								return int32(0)
							} else {
								if v30 == int32(0) {
									return int32(1)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v30
									v37 = int32(1)
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 704, 4)))
									v43 = m.T0[v42].(func(*base.Module, int32, int32, int32) int32)(m, v30, v39, v37)
									mBase = m.M
									v44 = m.ExcPending
									if v44 != 0 {
										return int32(0)
									} else {
										if v43 != 0 {
											v69 = v37
											return v69
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1212, 4))) = int32(1)
											v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
											v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 700, 4)))
											v49 = m.T0[v48].(func(*base.Module, int32) int64)(m, v30)
											mBase = m.M
											v50 = m.ExcPending
											if v50 != 0 {
												return int32(0)
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 8))) = v49
												v54 = int32(0)
												v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
												if v55 != 0 {
													v69 = v54
													return v69
												} else {
													v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 604, 4)))
													v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 664, 4)))
													v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 424, 4)))
													v65 = F_alloc_root(m, v56+int32(560), v60+v61+v63)
													mBase = m.M
													v66 = m.ExcPending
													if v66 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v65
														v69 = v54
														return v69
													}
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 824, 4)))
					if v18 != 0 {
						if l2 == int32(0) {
							v54 = int32(0)
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							if v55 != 0 {
								v69 = v54
								return v69
							} else {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 604, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 664, 4)))
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 424, 4)))
								v65 = F_alloc_root(m, v56+int32(560), v60+v61+v63)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v65
									v69 = v54
									return v69
								}
							}
						} else {
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
							if v23 != l0 {
								v54 = int32(0)
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								if v55 != 0 {
									v69 = v54
									return v69
								} else {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 604, 4)))
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 664, 4)))
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 424, 4)))
									v65 = F_alloc_root(m, v56+int32(560), v60+v61+v63)
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v65
										v69 = v54
										return v69
									}
								}
							} else {
								v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 368, 4)))
								v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
								v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
								v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
								v30 = m.T0[v29].(func(*base.Module, int32, int32, int32) int32)(m, l0, v25, v27)
								mBase = m.M
								v31 = m.ExcPending
								if v31 != 0 {
									return int32(0)
								} else {
									if v30 == int32(0) {
										return int32(1)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v30
										v37 = int32(1)
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
										v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
										v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 704, 4)))
										v43 = m.T0[v42].(func(*base.Module, int32, int32, int32) int32)(m, v30, v39, v37)
										mBase = m.M
										v44 = m.ExcPending
										if v44 != 0 {
											return int32(0)
										} else {
											if v43 != 0 {
												v69 = v37
												return v69
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1212, 4))) = int32(1)
												v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
												v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 700, 4)))
												v49 = m.T0[v48].(func(*base.Module, int32) int64)(m, v30)
												mBase = m.M
												v50 = m.ExcPending
												if v50 != 0 {
													return int32(0)
												} else {
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 8))) = v49
													v54 = int32(0)
													v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
													if v55 != 0 {
														v69 = v54
														return v69
													} else {
														v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 604, 4)))
														v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 664, 4)))
														v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 424, 4)))
														v65 = F_alloc_root(m, v56+int32(560), v60+v61+v63)
														mBase = m.M
														v66 = m.ExcPending
														if v66 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v65
															v69 = v54
															return v69
														}
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						return int32(0)
					}
				}
			}
		}
	}
}
func F__ZN7handler24keys_to_use_for_scanningEv(m *base.Module, l0 int32) int32 {
	return int32(27400480)
}
func F__ZN7handler28discard_or_import_tablespaceEc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v3 = m.G1
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(368))), 0, 4)))
	v7 = int32(131)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v7
	return v7
}
func F__ZN7handler28mark_trx_read_write_internalEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4)))
		if v6 != 0 {
			v12 = v6
		} else {
			v8 = m.G1
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
			v12 = v11
		}
	} else {
		v8 = m.G1
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
		v12 = v11
	}
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v17 = v12 + v14<<(uint(int32(5))%32)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7560, 4)))
	if v18 == int32(0) {
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v21 != 0 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4)))
			if v22 != 0 {
				v28 = v13
			} else {
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7564, 1))))
				v25 = v23 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7564, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
				v28 = v27
			}
		} else {
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7564, 1))))
			v25 = v23 | int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7564, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			v28 = v27
		}
		v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 10, 1))))
		if v29&int32(1) == int32(0) {
		} else {
			v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7564, 1))))
			v36 = v34 | int32(2)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7564, 1))) = uint8(v36)
		}
	}
	return
}
func F__ZN7handler9ha_repairEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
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
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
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
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	v6 = m.G0
	v8 = v6 - int32(544)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))))
	if v10 == int32(0) {
		v13 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))) = uint8(v13)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v18 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
			if v19 != 0 {
				v22 = v19
			} else {
				v21 = F__current_thd(m)
				mBase = m.M
				v22 = v21
			}
		} else {
			v21 = F__current_thd(m)
			mBase = m.M
			v22 = v21
		}
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
		v27 = v22 + v24<<(uint(int32(5))%32)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 7560, 4)))
		if v28 == int32(0) {
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v31 != 0 {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 552, 4)))
				if v32 != 0 {
					v38 = v23
				} else {
					v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 7564, 1))))
					v35 = v33 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 7564, 1))) = uint8(v35)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
					v38 = v37
				}
			} else {
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 7564, 1))))
				v35 = v33 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 7564, 1))) = uint8(v35)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
				v38 = v37
			}
			v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 10, 1))))
			if v39&int32(1) == int32(0) {
			} else {
				v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 7564, 1))))
				v46 = v44 | int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 7564, 1))) = uint8(v46)
			}
		}
	} else {
	}
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 720, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		return int32(0)
	} else {
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
		if v52|v57 != 0 {
			v134 = v52
			v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 644, 4)))
			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 648, 4)))
			m.G0 = v8 + int32(544)
			if v140 != v139 {
				v146 = int32(-7)
			} else {
				v146 = v134
			}
			return v146
		} else {
			v59 = int32(0)
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
			v62 = F__ZN7handler20ha_check_for_upgradeEP15st_ha_check_opt(m, v61, l2)
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				if v62 != 0 {
					v134 = v59
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 644, 4)))
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 648, 4)))
					m.G0 = v8 + int32(544)
					if v140 != v139 {
						v146 = int32(-7)
					} else {
						v146 = v134
					}
					return v146
				} else {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 420, 4)))
					if v66 == int32(120304) {
						v134 = v59
						v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 644, 4)))
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 648, 4)))
						m.G0 = v8 + int32(544)
						if v140 != v139 {
							v146 = int32(-7)
						} else {
							v146 = v134
						}
						return v146
					} else {
						v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 734, 1))))
						if v69 != 0 {
							v134 = v59
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 644, 4)))
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 648, 4)))
							m.G0 = v8 + int32(544)
							if v140 != v139 {
								v146 = int32(-7)
							} else {
								v146 = v134
							}
							return v146
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 368, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(27399392)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(0)
							v75 = int32(16)
							v76 = v8 + v75
							v79 = m.G0
							v81 = v79 - v75
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4))) = v8
							if v70 != 0 {
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4)))
								v84 = v76
								v85 = v70
								v86 = v83
								for {
									v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))) = uint8(v89)
									if v89 != 0 {
										v91 = int32(1)
										v84 = v84 + v91
										v85 = v85 + v91
										continue
									} else {
									}
									v96 = v86 + int32(4)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4))) = v96
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
									if v98 != 0 {
										v85 = v98
										v86 = v96
										continue
									} else {
										break
									}
									break
								}
								v99 = v84
							} else {
								v99 = v76
							}
							v104 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))) = uint8(v104)
							v106 = int32(16)
							v110 = F_my_open(m, v8+v106, int32(335544320), v106)
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								return int32(0)
							} else {
								if v110 < int32(0) {
									v134 = int32(1)
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 644, 4)))
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 648, 4)))
									m.G0 = v8 + int32(544)
									if v140 != v139 {
										v146 = int32(-7)
									} else {
										v146 = v134
									}
									return v146
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(120304)
									v122 = F_my_pwrite(m, v110, v8+int32(12), int32(4), int64(51), int32(20))
									mBase = m.M
									v123 = m.ExcPending
									if v123 != 0 {
										return int32(0)
									} else {
										if v122 == int32(0) {
											v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 420, 4))) = int32(120304)
										} else {
										}
										v130 = F_my_close(m, v110, int32(16))
										mBase = m.M
										v131 = m.ExcPending
										if v131 != 0 {
											return int32(0)
										} else {
											v134 = base.B2i32(v122 != int32(0))
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 644, 4)))
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 648, 4)))
											m.G0 = v8 + int32(544)
											if v140 != v139 {
												v146 = int32(-7)
											} else {
												v146 = v134
											}
											return v146
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
