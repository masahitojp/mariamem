package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SendCertificateVerify(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250, v250__h uint64
	_, _ = v250, v250__h
	var v254, v254__h uint64
	_, _ = v254, v254__h
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v340 int32
	_ = v340
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v472 int32
	_ = v472
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v491 int32
	_ = v491
	var v499 int32
	_ = v499
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v694 int32
	_ = v694
	var v702 int32
	_ = v702
	v2 = int32(0)
	v9, v9__h = 0x0, 0x0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v10 == v2 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v702
L2:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if v665 == int32(0) {
		goto L180
	} else {
		goto L181
	}
L3:
	;
	v14 = F_wolfSSL_Malloc(m, int32(76))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v26 = v10
	goto L5
L5:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))))
	if v27 != 0 {
		goto L13
	} else {
		goto L14
	}
L6:
	;
	return int32(0)
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v14
	if v14 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v658 = int32(-125)
	goto L2
L9:
	;
	goto L10
L10:
	;
	base.MemoryFill(m, v14, int32(0), int32(76))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v26 = v25
	goto L5
L11:
	;
	v655 = int32(-327)
	if v649 == v655 {
		v702 = v655
		goto L1
	} else {
		goto L179
	}
L12:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4)))
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	v647 = F_SendHandshakeMsg(m, l0, v641, v642+v643+int32(2))
	mBase = m.M
	v648 = m.ExcPending
	if v648 != 0 {
		goto L6
	} else {
		goto L178
	}
L13:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))))
	if v28 == int32(5) {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v32 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v32)
	v35 = v26 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4))) = v32
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 8))) = int64(0)
	v40, v40__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v35, int32(16), v40, v40__h)
	base.Simd_p_v128_store(m, v35, v32, v9, v9__h)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = int32(720)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))))
	switch v49 {
	case 0:
		goto L21
	case 1:
		goto L20
	case 2:
		goto L19
	case 3:
		goto L18
	case 4:
		goto L17
	case 5:
		goto L12
	default:
		v658 = int32(-301)
		goto L2
	}
L16:
	;
	v658 = int32(-192)
	goto L2
L17:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if v586 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L18:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
	v508 = v506 + v507
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v508
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v510 != int32(10) {
		goto L144
	} else {
		goto L145
	}
L19:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v416 == int32(37) {
		goto L121
	} else {
		goto L122
	}
L20:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v82 = F_BuildCertHashes(m, l0, v79+int32(180))
	mBase = m.M
	if v82 != 0 {
		v649 = v82
		goto L11
	} else {
		goto L30
	}
L21:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v51&int32(12) == int32(8) {
		v702 = int32(0)
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v56 = int32(1126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4))) = v56
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v59 == int32(0) {
		v68 = v56
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v69 = F_wolfSSL_Malloc(m, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L6
	} else {
		goto L26
	}
L24:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
	if v62 == int32(0) {
		v68 = v56
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v65 = int32(1228)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4))) = v65
	v68 = v65
	goto L23
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = v69
	if v69 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v658 = int32(-125)
	goto L2
L28:
	;
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v69
	v76 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v76)
	goto L20
L30:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v84 == int32(0) {
		v658 = int32(-317)
		goto L2
	} else {
		goto L31
	}
L31:
	;
	v88 = v26 + int32(40)
	v89 = F_DecodePrivateKey(m, l0, v88)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L6
	} else {
		goto L32
	}
L32:
	;
	if v89 != 0 {
		v649 = v89
		goto L11
	} else {
		goto L33
	}
L33:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	if v92 == int32(0) {
		v658 = int32(-317)
		goto L2
	} else {
		goto L34
	}
L34:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 8))) = int64(9)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v97 + int32(9)
	v101 = int32(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v101
	v104 = F_wolfSSL_Malloc(m, v101)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L6
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = v104
	if v104 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v658 = int32(-125)
	goto L2
L37:
	;
	goto L38
L38:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v110 == int32(3) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v159 <= int32(69) {
		goto L53
	} else {
		goto L54
	}
L40:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v129 = v126 - int32(2)
	v131 = v129 & int32(255)
	if base.Ui32(int32(4)) < base.Ui32(v131) {
		goto L46
	} else {
		goto L47
	}
L41:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(int32(2)) < base.Ui32(v113) {
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = int32(20)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v118 | int32(8192)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v122 + int32(196)
	goto L39
L44:
	;
	goto L43
L45:
	;
	goto L39
L46:
	;
	goto L45
L47:
	;
	if int32(base.Ui32(int32(29))>>(uint(v131)%32))&int32(1) == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v140 | int32(8192)
	v145 = v129 & int32(255)
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+int32(15919476))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v148
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145<<(uint(int32(1))%32)+int32(15919464))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v150 + v155
	goto L46
L49:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v190 != int32(3) {
		goto L65
	} else {
		goto L66
	}
L50:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 1))) = uint8(v188)
	goto L49
L51:
	;
	v188 = int32(9)
	goto L50
L52:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v172 != int32(3) {
		goto L60
	} else {
		goto L61
	}
L53:
	;
	if v159 == int32(10) {
		goto L52
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	if v159 == int32(70) {
		goto L51
	} else {
		goto L58
	}
L56:
	;
	if v159 != int32(37) {
		goto L49
	} else {
		goto L57
	}
L57:
	;
	v188 = int32(3)
	goto L50
L58:
	;
	if v159 != int32(92) {
		goto L49
	} else {
		goto L59
	}
L59:
	;
	v188 = int32(11)
	goto L50
L60:
	;
	v188 = int32(1)
	goto L50
L61:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v175) < base.Ui32(int32(3)) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v178 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 950, 2))))
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	if int32(base.Ui32(v178)>>(uint(v179)%32))&int32(1) == int32(0) {
		goto L60
	} else {
		goto L63
	}
L63:
	;
	v188 = int32(8)
	goto L50
L64:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 1))))
	switch v261 - int32(1) {
	case 0:
		goto L79
	default:
		v375 = v261
		goto L76
	case 7:
		goto L78
	}
L65:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 212, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 32, 4))) = v247
	base.Simd_p_fx725(m, v246, v245)
	goto L64
L66:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v193) < base.Ui32(int32(3)) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 1))))
	switch v198 - int32(1) {
	case 0, 2:
		v204 = v197
		v205 = v198
		goto L69
	default:
		goto L68
	case 7:
		goto L70
	case 8:
		goto L71
	}
L68:
	;
	v210 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4))) = v210
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v215 = v212 - v210
	v217 = v215 & int32(255)
	if base.Ui32(int32(4)) < base.Ui32(v217) {
		goto L73
	} else {
		goto L74
	}
L69:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 1, 1))) = uint8(v205)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))) = uint8(v204)
	goto L68
L70:
	;
	v204 = int32(8)
	v205 = v197
	goto L69
L71:
	;
	v204 = int32(8)
	v205 = int32(7)
	goto L69
L72:
	;
	goto L64
L73:
	;
	goto L72
L74:
	;
	if int32(base.Ui32(int32(29))>>(uint(v217)%32))&int32(1) == int32(0) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v226 | int32(8192)
	v231 = v215 & int32(255)
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(15919476))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v234
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231<<(uint(int32(1))%32)+int32(15919464))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v236 + v241
	goto L73
L76:
	;
	if v375&int32(255) == int32(9) {
		goto L112
	} else {
		goto L113
	}
L77:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	v367 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 2))))
	v368 = int32(8)
	v372 = v367<<(uint(v368)%32) | int32(base.Ui32(v367)>>(uint(v368)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+v365)), 0, 2))) = uint16(v372)
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 1))))
	v375 = v374
	goto L76
L78:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	if v354 != 0 {
		goto L109
	} else {
		goto L110
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4))) = int32(1024)
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v268 != int32(3) {
		goto L77
	} else {
		goto L80
	}
L80:
	;
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v271) < base.Ui32(int32(3)) {
		goto L77
	} else {
		goto L81
	}
L81:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v282 = (v278 - int32(2)) & int32(255)
	if base.Ui32(v282) <= base.Ui32(int32(4)) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282<<(uint(int32(2))%32)+int32(15919484))), 0, 4)))
	v290 = v289
	goto L84
L83:
	;
	v290 = int32(0)
	goto L84
L84:
	;
	v291 = int32(0)
	v293 = m.G0
	v295 = v293 - int32(192)
	m.G0 = v295
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 76, 4))) = v291
	base.MemoryFill(m, v295+int32(80), v291, int32(100))
	switch v290 - int32(2092137208) {
	case 0:
		goto L92
	case 1:
		goto L89
	case 2, 5:
		v326 = v291
		goto L86
	case 3:
		goto L93
	case 4:
		goto L90
	case 6:
		goto L94
	case 7:
		goto L91
	default:
		goto L95
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v349
	goto L77
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 128, 4))) = v326
	if v275 == v276 {
		goto L100
	} else {
		goto L101
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 132, 4))) = v324
	v326 = v323
	goto L86
L88:
	;
	v323 = v321
	v324 = int32(9)
	goto L87
L89:
	;
	v321 = int32(15937866)
	goto L88
L90:
	;
	v321 = int32(15937857)
	goto L88
L91:
	;
	v321 = int32(15937848)
	goto L88
L92:
	;
	v321 = int32(15937839)
	goto L88
L93:
	;
	v321 = int32(15937830)
	goto L88
L94:
	;
	v321 = int32(15937821)
	goto L88
L95:
	;
	if v290 == int32(55217117) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v323 = int32(15937808)
	v324 = int32(8)
	goto L87
L97:
	;
	goto L98
L98:
	;
	if v290 != int32(2097410353) {
		v326 = v291
		goto L86
	} else {
		goto L99
	}
L99:
	;
	v323 = int32(15937816)
	v324 = int32(5)
	goto L87
L100:
	;
	if v277 != 0 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	v330 = v276
	goto L102
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 172, 4))) = v277
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 168, 4))) = v330
	v333 = int32(0)
	v340 = F_SizeASN_Items(m, int32(15938624), v295+int32(80), int32(5), v295+int32(76))
	mBase = m.M
	if v340 == v333 {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	base.MemoryCopy(m, v295, v276, v277)
	goto L105
L104:
	;
	goto L105
L105:
	;
	v330 = v295
	goto L102
L106:
	;
	v347 = F_SetASN_Items(m, int32(15938624), v295+int32(80), int32(5), v275)
	mBase = m.M
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 76, 4)))
	v349 = v348
	goto L108
L107:
	;
	v349 = v333
	goto L108
L108:
	;
	m.G0 = v295 + int32(192)
	goto L85
L109:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	base.MemoryCopy(m, v355, v356, v354)
	goto L111
L110:
	;
	goto L111
L111:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v358
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4))) = int32(1024)
	goto L77
L112:
	;
	v381 = int32(0)
	v384 = m.G0
	v386 = v384 - int32(16)
	m.G0 = v386
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v388 == v381 {
		v405 = v381
		goto L116
	} else {
		goto L117
	}
L113:
	;
	goto L114
L114:
	;
	v410 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v410)
	goto L19
L115:
	;
	if v405 != 0 {
		v649 = v405
		goto L11
	} else {
		goto L120
	}
L116:
	;
	m.G0 = v386 + int32(16)
	goto L115
L117:
	;
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 96, 1))))
	if v391&int32(2) != 0 {
		v405 = v381
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4)))
	v401 = F_wc_CertGetPubKey(m, v395, v396, v386+int32(12), v386+int32(8))
	mBase = m.M
	if v401 != 0 {
		v405 = v401
		goto L116
	} else {
		goto L119
	}
L119:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 12, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 8, 4)))
	v404 = F_wc_ed25519_import_public(m, v402, v403, v388)
	mBase = m.M
	v405 = v404
	goto L116
L120:
	;
	goto L114
L121:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v426 = F_wc_ecc_sign_hash(m, v419, v420, v421, l0+int32(324), v424, v425)
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L6
	} else {
		goto L124
	}
L122:
	;
	v429 = v416
	v430 = v2
	goto L123
L123:
	;
	if v429 == int32(70) {
		goto L127
	} else {
		goto L128
	}
L124:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v429 = v428
	v430 = v426
	goto L123
L125:
	;
	v499 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v499)
	goto L18
L126:
	;
	if v491 != 0 {
		v649 = v491
		goto L11
	} else {
		goto L142
	}
L127:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 1120, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 1124, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v441 = int32(0)
	v443 = F_wc_ed25519_sign_msg_ex(m, v434, v435, v436, l0+int32(324), v439, int32(255), v441, v441)
	mBase = m.M
	goto L130
L128:
	;
	v446 = v430
	v447 = v429
	goto L129
L129:
	;
	if v447 != int32(10) {
		v491 = v446
		goto L126
	} else {
		goto L131
	}
L130:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v446 = v443
	v447 = v444
	goto L129
L131:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
	v453 = v451 + v452
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v453
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	v458 = v453 + v455 + int32(2)
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 1))))
	if v461 == int32(8) {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	if v485 <= int32(0) {
		v491 = v485
		goto L126
	} else {
		goto L141
	}
L133:
	;
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	if base.Ui32(int32(2)) < base.Ui32((v464-int32(4))&int32(255)) {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	goto L135
L135:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v482 = F_wc_RsaSSL_Sign(m, v460, v459, v458, v480, v450, v481)
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L6
	} else {
		goto L140
	}
L136:
	;
	v658 = int32(-173)
	goto L2
L137:
	;
	goto L138
L138:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v478 = F_wc_RsaPSS_Sign(m, v460, v459, v458, v472, v464+int32(2), v464-int32(3), v450, v477)
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L6
	} else {
		goto L139
	}
L139:
	;
	v485 = v478
	goto L132
L140:
	;
	v485 = v482
	goto L132
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4))) = v485
	goto L125
L142:
	;
	goto L125
L143:
	;
	v579 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v579)
	goto L17
L144:
	;
	if base.B2i32(v510 != int32(70))&base.B2i32(v510 != int32(37)) != 0 {
		goto L143
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	if v541 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L147:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v520 = v518 & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4))) = v520
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	v524 = int32(8)
	v528 = v518<<(uint(v524)%32) | int32(base.Ui32(v520)>>(uint(v524)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508+v522)), 0, 2))) = uint16(v528)
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	if v530 == int32(0) {
		goto L143
	} else {
		goto L148
	}
L148:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	base.MemoryCopy(m, v533+v534+int32(2), v538, v530)
	goto L143
L149:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4)))
	v545 = F_wolfSSL_Malloc(m, v544)
	mBase = m.M
	v546 = m.ExcPending
	if v546 != 0 {
		goto L6
	} else {
		goto L152
	}
L150:
	;
	v560 = v541
	goto L151
L151:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4)))
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 1))))
	v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v567 = F_VerifyRsaSign(m, l0, v560, v562, v563, v564, v565, v566, v540, l0)
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L6
	} else {
		goto L159
	}
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v545
	if v545 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v658 = int32(-125)
	goto L2
L154:
	;
	goto L155
L155:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4)))
	if v551 != 0 {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	base.MemoryCopy(m, v545, v552+v553+int32(2), v551)
	goto L158
L157:
	;
	goto L158
L158:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v560 = v558
	goto L151
L159:
	;
	if v567 == int32(-108) {
		v658 = int32(-108)
		goto L2
	} else {
		goto L160
	}
L160:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	if v571 != 0 {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	F_wolfSSL_Free(m, v571)
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L6
	} else {
		goto L164
	}
L162:
	;
	goto L163
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = int32(0)
	if v567 != 0 {
		v649 = v567
		goto L11
	} else {
		goto L165
	}
L164:
	;
	goto L163
L165:
	;
	goto L143
L166:
	;
	v658 = int32(-328)
	goto L2
L167:
	;
	goto L168
L168:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4)))
	v592 = int32(22)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 1))) = uint8(v592)
	v594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 1, 1))) = uint8(v594)
	v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(int32(4)) <= base.Ui32(v596) {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v600 = int32(3)
	goto L171
L170:
	;
	v600 = v596
	goto L171
L171:
	;
	if v594 != int32(3) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v603 = v596
	goto L174
L173:
	;
	v603 = v600
	goto L174
L174:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 2, 1))) = uint8(v603)
	v605 = v591 + v590
	v607 = v605 + int32(2)
	v608 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v608&int32(64) == int32(0) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v614 = v605 + int32(6)
	v615 = int32(8)
	v621 = v614<<(uint(v615)%32) | int32(base.Ui32(v614&int32(65280))>>(uint(v615)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 3, 2))) = uint16(v621)
	goto L177
L176:
	;
	goto L177
L177:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 8, 1))) = uint8(v607)
	v625 = int32(15)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 5, 1))) = uint8(v625)
	v628 = int32(base.Ui32(v607) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 7, 1))) = uint8(v628)
	v631 = int32(base.Ui32(v607) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 6, 1))) = uint8(v631)
	v633 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v633)
	goto L12
L178:
	;
	v649 = v647
	goto L11
L179:
	;
	v658 = v649
	goto L2
L180:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8))) = int64(0)
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v675 & int32(-8193)
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v679 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L181:
	;
	v668 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
	if v668&int32(32) != 0 {
		goto L180
	} else {
		goto L182
	}
L182:
	;
	F_wolfSSL_Free(m, v665)
	mBase = m.M
	v672 = m.ExcPending
	if v672 != 0 {
		goto L6
	} else {
		goto L183
	}
L183:
	;
	goto L180
L184:
	;
	F_FreeKeyExchange(m, l0)
	mBase = m.M
	v694 = m.ExcPending
	if v694 != 0 {
		goto L6
	} else {
		goto L188
	}
L185:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 4)))
	if v682 == int32(0) {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	m.T0[v682].(func(*base.Module, int32, int32))(m, l0, v679+int32(4))
	mBase = m.M
	v688 = m.ExcPending
	if v688 != 0 {
		goto L6
	} else {
		goto L187
	}
L187:
	;
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 4))) = int32(0)
	goto L184
L188:
	;
	v702 = v658
	goto L1
}
func F_SendChangeCipher(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(2)
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v13&int32(3) == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v39 = int32(6)
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v40 == int32(0) {
		v50 = v39
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v18 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v18)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
	if v20 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v29 = int32(14)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))) = uint8(v29)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
	if v31 == int32(0) {
		goto L1
	} else {
		goto L8
	}
L5:
	;
	m.T0[v20].(func(*base.Module, int32, int32, int32))(m, l0, int32(8193), int32(1))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	goto L1
L8:
	;
	m.T0[v31].(func(*base.Module, int32, int32, int32))(m, l0, int32(4097), int32(1))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L1
L10:
	;
	v51 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v51)
	v53 = F_CheckAvailableSize(m, l0, v50)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L6
	} else {
		goto L17
	}
L11:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
	if v43 == int32(0) {
		v50 = v39
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v48 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v49 = int32(108)
	goto L15
L14:
	;
	v49 = int32(6)
	goto L15
L15:
	;
	v50 = v49
	goto L10
L16:
	;
	m.G0 = v9 + int32(16)
	return v164
L17:
	;
	if v53 != 0 {
		v164 = v53
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	if v55 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v164 = int32(-132)
	goto L16
L20:
	;
	goto L21
L21:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v62 = v59 + (v55 + v60)
	v63 = int32(20)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v63)
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))) = uint8(v65)
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(int32(4)) <= base.Ui32(v67) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v71 = int32(3)
	goto L24
L23:
	;
	v71 = v67
	goto L24
L24:
	;
	if v65 != int32(3) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v74 = v67
	goto L27
L26:
	;
	v74 = v71
	goto L27
L27:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2, 1))) = uint8(v74)
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v76&int32(64) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v81 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 3, 2))) = uint16(v81)
	goto L30
L29:
	;
	goto L30
L30:
	;
	v83 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 5, 1))) = uint8(v83)
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v85 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
	if v109 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L32:
	;
	v108 = v50
	goto L31
L33:
	;
	goto L34
L34:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
	if v88 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v108 = v50
	goto L31
L36:
	;
	goto L37
L37:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v91 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v108 = v50
	goto L31
L39:
	;
	goto L40
L40:
	;
	v94 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v94)
	v100 = int32(0)
	v104 = F_BuildMessage(m, l0, v62, v50, v9+int32(15), v94, int32(20), v100, v100, v100, v100)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L6
	} else {
		goto L41
	}
L41:
	;
	if v104 < int32(0) {
		v164 = v104
		goto L16
	} else {
		goto L42
	}
L42:
	;
	v108 = v104
	goto L31
L43:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v144 + v108
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v147&int32(32) == int32(0) {
		goto L49
	} else {
		goto L50
	}
L44:
	;
	if v108 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
	if v114 == int32(0) {
		goto L43
	} else {
		goto L46
	}
L46:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v117 == int32(1) {
		goto L43
	} else {
		goto L47
	}
L47:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
	m.T0[v114].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v121<<(uint(int32(4))%32)|v121)&int32(3855)+v127<<(uint(int32(8))%32)&int32(3840)|v127<<(uint(int32(12))%32)&int32(983040), int32(20), v62, v108, l0, v139)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L6
	} else {
		goto L48
	}
L48:
	;
	goto L43
L49:
	;
	v153 = F_SetKeysSide(m, l0, int32(1))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L6
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v156 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v156)
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
	if v159&int32(4) != 0 {
		v164 = v156
		goto L16
	} else {
		goto L54
	}
L52:
	;
	if v153 != 0 {
		v164 = v153
		goto L16
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v162 = F_SendBuffered(m, l0)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L6
	} else {
		goto L55
	}
L55:
	;
	v164 = v162
	goto L16
}
func F_SetASNLength(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	v1 = l0
	if base.Ui32(v1) <= base.Ui32(int32(127)) {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v1)
		return int32(1)
	} else {
		if base.Ui32(v1) <= base.Ui32(int32(16777215)) {
			if base.Ui32(int32(65536)) <= base.Ui32(v1) {
				v16 = int32(131)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v16)
				v32 = int32(3)
			} else {
				v22 = base.B2i32(base.Ui32(v1) < base.Ui32(int32(256)))
				if base.Ui32(v1) < base.Ui32(int32(256)) {
					v23 = int32(-127)
				} else {
					v23 = int32(-126)
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v23)
				if base.Ui32(v1) < base.Ui32(int32(256)) {
					v27 = int32(1)
				} else {
					v27 = int32(2)
				}
				v32 = v27
			}
		} else {
			v28 = int32(132)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v28)
			v32 = int32(4)
		}
		if base.Ui32(v32) < base.Ui32(int32(4)) {
			v72 = v32
			v73 = int32(1)
			v82 = v72
			v83 = v73
			v84 = v72<<(uint(int32(3))%32) - int32(8)
			for {
				v87 = int32(base.Ui32(v1) >> (uint(v84) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v83)), 0, 1))) = uint8(v87)
				v91 = int32(1)
				v92 = v83 + v91
				v94 = v82 - v91
				if v94 != 0 {
					v82 = v94
					v83 = v92
					v84 = v84 - int32(8)
					continue
				} else {
					break
				}
				break
			}
			v98 = v92
		} else {
			v36 = int32(3)
			v40, v40__h = base.Simd_p_fx730(m, v32<<(uint(v36)%32), 0xfffffff0fffffff8, 0xffffffe0ffffffe8)
			v41 = int32(0)
			v45 = int32(1)
			v50 = int32(2)
			__sv5, __sv5__h = base.Simd_p_i32x4_splat(int32(base.Ui32(v1) >> (uint(base.Simd_p_i32x4_extract_lane(v40, v40__h, v41)) % 32)))
			__sv4, __sv4__h = base.Simd_p_i32x4_replace_lane(__sv5, __sv5__h, v45, int32(base.Ui32(v1)>>(uint(base.Simd_p_i32x4_extract_lane(v40, v40__h, v45))%32)))
			__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v50, int32(base.Ui32(v1)>>(uint(base.Simd_p_i32x4_extract_lane(v40, v40__h, v50))%32)))
			__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v36, int32(base.Ui32(v1)>>(uint(base.Simd_p_i32x4_extract_lane(v40, v40__h, v36))%32)))
			__sv1, __sv1__h = base.Simd_p_i8x16_shuffle(__sv2, __sv2__h, v40, v40__h, 0xc080400, 0x0)
			base.Simd_p_v128_store32_lane(m, l1, v45, v41, __sv1, __sv1__h)
			v66 = v32 & int32(4)
			v68 = v66 | v45
			if v32 == v66 {
				v98 = v68
			} else {
				v72 = v32 & int32(3)
				v73 = v68
				v82 = v72
				v83 = v73
				v84 = v72<<(uint(int32(3))%32) - int32(8)
				for {
					v87 = int32(base.Ui32(v1) >> (uint(v84) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v83)), 0, 1))) = uint8(v87)
					v91 = int32(1)
					v92 = v83 + v91
					v94 = v82 - v91
					if v94 != 0 {
						v82 = v94
						v83 = v92
						v84 = v84 - int32(8)
						continue
					} else {
						break
					}
					break
				}
				v98 = v92
			}
		}
		return v98
	}
}
func F_SetAlgoIDEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	v6 = int32(0)
	v8, v8__h = 0x0, 0x0
	v9 = m.G0
	v11 = v9 - int32(80)
	m.G0 = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(0)
	base.Simd_p_v128_store(m, v11, int32(24), v8, v8__h)
	base.Simd_p_v128_store(m, v11, int32(40), v8, v8__h)
	base.Simd_p_v128_store(m, v11, int32(56), v8, v8__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v6
	v28 = F_OidFromId(m, l0, l2, v11+int32(12))
	mBase = m.M
	if v28 != 0 {
		v31 = F_OidFromId(m, l0, l2, v11+int32(48))
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v31
		switch l2 {
		case 0:
		case 1:
			if l0 <= int32(1280016918) {
				if l0 == int32(826901015) {
					v49 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
				} else {
					if l0 == int32(1246462487) {
						v49 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
					} else {
					}
				}
			} else {
				if l0 == int32(1280016919) {
					v49 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
				} else {
					if l0 == int32(1296794135) {
						v49 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
					} else {
						if l0 == int32(2140104148) {
							v49 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
						} else {
						}
					}
				}
			}
		default:
			if l0 != int32(2025223203) {
				v49 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
			} else {
				if l2 == int32(2) {
				} else {
					v49 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
				}
			}
		}
		v51 = int32(1)
		if l4 == v51 {
			v54 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v54)
		} else {
		}
		if l0 == int32(826901010) {
			v72 = v11 + int32(36)
			v73 = v51
		} else {
			v61 = v11 + int32(16)
			v62 = int32(0)
			if l3 <= v62 {
				v72 = v61
				v73 = v62
			} else {
				v65 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = v65
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v65)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = l3 - int32(2)
				v72 = v61
				v73 = v62
			}
		}
		v77 = v73<<(uint(int32(2))%32) + int32(15940256)
		v79 = v73 ^ int32(3)
		v82 = F_SizeASN_Items(m, v77, v72, v79, v11+int32(8))
		mBase = m.M
		if l1 == int32(0) {
		} else {
			if v82 != 0 {
			} else {
				v85 = F_SetASN_Items(m, v77, v72, v79, l1)
				mBase = m.M
				if l3 <= int32(0) {
				} else {
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v88 - v89
				}
			}
		}
		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
		if v82 != 0 {
			v94 = int32(0)
		} else {
			v94 = v93
		}
		v98 = v94
	} else {
		v98 = v6
	}
	m.G0 = v11 + int32(80)
	return v98
}
func F_SetAsymKeyDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	v8 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(256)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v8
	if l0 == v8 {
		v112 = int32(-173)
	} else {
		if l4 == int32(0) {
			v26 = int32(0)
			base.MemoryFill(m, v14+int32(16), v26, int32(240))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v26
			v31 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 1))) = uint8(v31)
			v33 = int32(9)
			if l6 <= int32(2058777634) {
				switch l6 - int32(2025223203) {
				case 0:
					v52 = int32(15937980)
					v53 = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v53
					v56 = v52
				case 1, 2, 3, 4:
					v56 = v8
				case 5:
					v52 = int32(15937989)
					v53 = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v53
					v56 = v52
				default:
					if l6 != int32(826901527) {
						v56 = v8
					} else {
						v52 = int32(15937998)
						v53 = int32(7)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v53
						v56 = v52
					}
				}
			} else {
				if l6 == int32(2058777635) {
					v52 = int32(15938008)
					v53 = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v53
					v56 = v52
				} else {
					if l6 != int32(2140104148) {
						v56 = v8
					} else {
						v52 = int32(15938005)
						v53 = int32(3)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v53
						v56 = v52
					}
				}
			}
			v58 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 233, 1))) = uint8(v58)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 213, 1))) = uint8(v58)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 193, 1))) = uint8(v58)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 173, 1))) = uint8(v58)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 153, 1))) = uint8(v58)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 124, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4))) = v56
			if l2 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 248, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 244, 4))) = int32(0)
			} else {
				v75 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 253, 1))) = uint8(v75)
			}
			v80 = int32(12)
			v83 = F_SizeASN_Items(m, int32(15940112), v14+int32(16), v80, v14+v80)
			mBase = m.M
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
			if base.Ui32(l5) < base.Ui32(v86) {
				v88 = int32(-173)
			} else {
				v88 = int32(0)
			}
			if v83 != 0 {
				v89 = v83
			} else {
				v89 = v88
			}
			if l4 != 0 {
				v90 = v89
			} else {
				v90 = v83
			}
			if l4 == int32(0) {
			} else {
				if v90 != 0 {
				} else {
					v97 = F_SetASN_Items(m, int32(15940112), v14+int32(16), int32(12), l4)
					mBase = m.M
					if l1 != 0 {
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 124, 4)))
						base.MemoryCopy(m, v98, l0, l1)
					} else {
					}
					if l2 == int32(0) {
					} else {
						if l3 == int32(0) {
						} else {
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 244, 4)))
							base.MemoryCopy(m, v104, l2, l3)
						}
					}
				}
			}
			if v90 != 0 {
				v106 = v90
			} else {
				v106 = v86
			}
			v112 = v106
		} else {
			if l5 != 0 {
				v26 = int32(0)
				base.MemoryFill(m, v14+int32(16), v26, int32(240))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v26
				v31 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 1))) = uint8(v31)
				v33 = int32(9)
				if l6 <= int32(2058777634) {
					switch l6 - int32(2025223203) {
					case 0:
						v52 = int32(15937980)
						v53 = v33
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v53
						v56 = v52
					case 1, 2, 3, 4:
						v56 = v8
					case 5:
						v52 = int32(15937989)
						v53 = v33
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v53
						v56 = v52
					default:
						if l6 != int32(826901527) {
							v56 = v8
						} else {
							v52 = int32(15937998)
							v53 = int32(7)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v53
							v56 = v52
						}
					}
				} else {
					if l6 == int32(2058777635) {
						v52 = int32(15938008)
						v53 = v33
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v53
						v56 = v52
					} else {
						if l6 != int32(2140104148) {
							v56 = v8
						} else {
							v52 = int32(15938005)
							v53 = int32(3)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v53
							v56 = v52
						}
					}
				}
				v58 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 233, 1))) = uint8(v58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 213, 1))) = uint8(v58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 193, 1))) = uint8(v58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 173, 1))) = uint8(v58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 153, 1))) = uint8(v58)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 124, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4))) = v56
				if l2 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 248, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 244, 4))) = int32(0)
				} else {
					v75 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 253, 1))) = uint8(v75)
				}
				v80 = int32(12)
				v83 = F_SizeASN_Items(m, int32(15940112), v14+int32(16), v80, v14+v80)
				mBase = m.M
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				if base.Ui32(l5) < base.Ui32(v86) {
					v88 = int32(-173)
				} else {
					v88 = int32(0)
				}
				if v83 != 0 {
					v89 = v83
				} else {
					v89 = v88
				}
				if l4 != 0 {
					v90 = v89
				} else {
					v90 = v83
				}
				if l4 == int32(0) {
				} else {
					if v90 != 0 {
					} else {
						v97 = F_SetASN_Items(m, int32(15940112), v14+int32(16), int32(12), l4)
						mBase = m.M
						if l1 != 0 {
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 124, 4)))
							base.MemoryCopy(m, v98, l0, l1)
						} else {
						}
						if l2 == int32(0) {
						} else {
							if l3 == int32(0) {
							} else {
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 244, 4)))
								base.MemoryCopy(m, v104, l2, l3)
							}
						}
					}
				}
				if v90 != 0 {
					v106 = v90
				} else {
					v106 = v86
				}
				v112 = v106
			} else {
				v112 = int32(-132)
			}
		}
	}
	m.G0 = v14 + int32(256)
	return v112
}
func F_SetCipherList_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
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
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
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
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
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
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v532 int32
	_ = v532
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v567 int64
	_ = v567
	var v568 int32
	_ = v568
	var v576 int32
	_ = v576
	var v585 int32
	_ = v585
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v598 int32
	_ = v598
	var v603 int32
	_ = v603
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v680 int32
	_ = v680
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v746 int32
	_ = v746
	var v756 int32
	_ = v756
	var v767 int32
	_ = v767
	var v774 int32
	_ = v774
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v793 int32
	_ = v793
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v820 int32
	_ = v820
	var v827 int32
	_ = v827
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v877 int32
	_ = v877
	var v881 int32
	_ = v881
	var v901 int32
	_ = v901
	var v904 int32
	_ = v904
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v912 int32
	_ = v912
	var v915 int32
	_ = v915
	var v942 int32
	_ = v942
	var v945 int32
	_ = v945
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v959 int32
	_ = v959
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1023 int32
	_ = v1023
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1040 int32
	_ = v1040
	var v1043 int32
	_ = v1043
	var v1044 int32
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1046 int32
	_ = v1046
	var v1049 int32
	_ = v1049
	var v1053 int32
	_ = v1053
	var v1060 int32
	_ = v1060
	var v1065 int32
	_ = v1065
	var v1073 int32
	_ = v1073
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1085 int32
	_ = v1085
	var v1089 int32
	_ = v1089
	var v1091 int32
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1099 int32
	_ = v1099
	var v1104 int32
	_ = v1104
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1110 int32
	_ = v1110
	var v1114 int32
	_ = v1114
	var v1118 int32
	_ = v1118
	var v1121 int32
	_ = v1121
	var v1125 int32
	_ = v1125
	var v1130 int32
	_ = v1130
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1139 int32
	_ = v1139
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1148 int32
	_ = v1148
	var v1153 int32
	_ = v1153
	var v1158 int32
	_ = v1158
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1164 int32
	_ = v1164
	var v1168 int32
	_ = v1168
	var v1170 int32
	_ = v1170
	var v1173 int32
	_ = v1173
	var v1177 int32
	_ = v1177
	var v1182 int32
	_ = v1182
	var v1184 int32
	_ = v1184
	var v1187 int32
	_ = v1187
	var v1191 int32
	_ = v1191
	var v1193 int32
	_ = v1193
	var v1197 int32
	_ = v1197
	var v1199 int32
	_ = v1199
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1209 int32
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1215 int32
	_ = v1215
	var v1219 int32
	_ = v1219
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1226 int32
	_ = v1226
	var v1230 int32
	_ = v1230
	var v1233 int32
	_ = v1233
	var v1236 int32
	_ = v1236
	var v1238 int32
	_ = v1238
	var v1242 int32
	_ = v1242
	var v1249 int32
	_ = v1249
	var v1253 int32
	_ = v1253
	var v1257 int32
	_ = v1257
	var v1261 int32
	_ = v1261
	var v1265 int32
	_ = v1265
	var v1268 int32
	_ = v1268
	var v1272 int32
	_ = v1272
	var v1276 int32
	_ = v1276
	var v1285 int32
	_ = v1285
	var v1289 int32
	_ = v1289
	var v1293 int32
	_ = v1293
	var v1297 int32
	_ = v1297
	var v1301 int32
	_ = v1301
	var v1305 int32
	_ = v1305
	var v1309 int32
	_ = v1309
	var v1313 int32
	_ = v1313
	var v1317 int32
	_ = v1317
	var v1320 int32
	_ = v1320
	var v1324 int32
	_ = v1324
	var v1328 int32
	_ = v1328
	var v1337 int32
	_ = v1337
	var v1341 int32
	_ = v1341
	var v1345 int32
	_ = v1345
	var v1349 int32
	_ = v1349
	var v1353 int32
	_ = v1353
	var v1357 int32
	_ = v1357
	var v1362 int32
	_ = v1362
	var v1366 int32
	_ = v1366
	var v1369 int32
	_ = v1369
	var v1377 int32
	_ = v1377
	var v1381 int32
	_ = v1381
	var v1390 int32
	_ = v1390
	var v1394 int32
	_ = v1394
	var v1398 int32
	_ = v1398
	var v1402 int32
	_ = v1402
	var v1410 int32
	_ = v1410
	var v1413 int32
	_ = v1413
	var v1421 int32
	_ = v1421
	var v1425 int32
	_ = v1425
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1440 int32
	_ = v1440
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1447 int32
	_ = v1447
	var v1472 int32
	_ = v1472
	var v1473 int32
	_ = v1473
	var v1475 int32
	_ = v1475
	var v1477 int32
	_ = v1477
	var v1479 int32
	_ = v1479
	var v1483 int32
	_ = v1483
	var v1486 int32
	_ = v1486
	var v1487 int32
	_ = v1487
	var v1491 int32
	_ = v1491
	var v1495 int32
	_ = v1495
	var v1500 int32
	_ = v1500
	var v1503 int32
	_ = v1503
	var v1507 int32
	_ = v1507
	var v1510 int32
	_ = v1510
	var v1528 int32
	_ = v1528
	var v1530 int32
	_ = v1530
	var v1532 int32
	_ = v1532
	var v1537 int32
	_ = v1537
	var v1541 int32
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1546 int32
	_ = v1546
	var v1549 int32
	_ = v1549
	var v1568 int32
	_ = v1568
	var v1571 int32
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1577 int32
	_ = v1577
	var v1581 int32
	_ = v1581
	var v1588 int32
	_ = v1588
	var v1593 int32
	_ = v1593
	var v1601 int32
	_ = v1601
	var v1603 int32
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1606 int32
	_ = v1606
	var v1613 int32
	_ = v1613
	var v1617 int32
	_ = v1617
	var v1619 int32
	_ = v1619
	var v1622 int32
	_ = v1622
	var v1627 int32
	_ = v1627
	var v1632 int32
	_ = v1632
	var v1635 int32
	_ = v1635
	var v1638 int32
	_ = v1638
	var v1642 int32
	_ = v1642
	var v1646 int32
	_ = v1646
	var v1649 int32
	_ = v1649
	var v1653 int32
	_ = v1653
	var v1658 int32
	_ = v1658
	var v1660 int32
	_ = v1660
	var v1661 int32
	_ = v1661
	var v1662 int32
	_ = v1662
	var v1667 int32
	_ = v1667
	var v1671 int32
	_ = v1671
	var v1673 int32
	_ = v1673
	var v1676 int32
	_ = v1676
	var v1681 int32
	_ = v1681
	var v1686 int32
	_ = v1686
	var v1689 int32
	_ = v1689
	var v1692 int32
	_ = v1692
	var v1696 int32
	_ = v1696
	var v1698 int32
	_ = v1698
	var v1701 int32
	_ = v1701
	var v1705 int32
	_ = v1705
	var v1710 int32
	_ = v1710
	var v1712 int32
	_ = v1712
	var v1715 int32
	_ = v1715
	var v1719 int32
	_ = v1719
	var v1721 int32
	_ = v1721
	var v1725 int32
	_ = v1725
	var v1727 int32
	_ = v1727
	var v1731 int32
	_ = v1731
	var v1733 int32
	_ = v1733
	var v1737 int32
	_ = v1737
	var v1739 int32
	_ = v1739
	var v1743 int32
	_ = v1743
	var v1747 int32
	_ = v1747
	var v1751 int32
	_ = v1751
	var v1752 int32
	_ = v1752
	var v1754 int32
	_ = v1754
	var v1758 int32
	_ = v1758
	var v1760 int32
	_ = v1760
	var v1761 int32
	_ = v1761
	var v1764 int32
	_ = v1764
	var v1766 int32
	_ = v1766
	var v1770 int32
	_ = v1770
	var v1777 int32
	_ = v1777
	var v1781 int32
	_ = v1781
	var v1785 int32
	_ = v1785
	var v1789 int32
	_ = v1789
	var v1793 int32
	_ = v1793
	var v1796 int32
	_ = v1796
	var v1800 int32
	_ = v1800
	var v1804 int32
	_ = v1804
	var v1813 int32
	_ = v1813
	var v1817 int32
	_ = v1817
	var v1821 int32
	_ = v1821
	var v1825 int32
	_ = v1825
	var v1829 int32
	_ = v1829
	var v1833 int32
	_ = v1833
	var v1837 int32
	_ = v1837
	var v1841 int32
	_ = v1841
	var v1843 int32
	_ = v1843
	var v1845 int32
	_ = v1845
	var v1848 int32
	_ = v1848
	var v1852 int32
	_ = v1852
	var v1856 int32
	_ = v1856
	var v1865 int32
	_ = v1865
	var v1869 int32
	_ = v1869
	var v1873 int32
	_ = v1873
	var v1877 int32
	_ = v1877
	var v1881 int32
	_ = v1881
	var v1885 int32
	_ = v1885
	var v1890 int32
	_ = v1890
	var v1894 int32
	_ = v1894
	var v1897 int32
	_ = v1897
	var v1905 int32
	_ = v1905
	var v1909 int32
	_ = v1909
	var v1918 int32
	_ = v1918
	var v1922 int32
	_ = v1922
	var v1926 int32
	_ = v1926
	var v1930 int32
	_ = v1930
	var v1938 int32
	_ = v1938
	var v1949 int32
	_ = v1949
	var v1953 int32
	_ = v1953
	var v1955 int32
	_ = v1955
	var v1956 int32
	_ = v1956
	var v1968 int32
	_ = v1968
	var v1969 int32
	_ = v1969
	var v1970 int32
	_ = v1970
	var v1975 int32
	_ = v1975
	var v1997 int32
	_ = v1997
	v5 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(80)
	m.G0 = v24
	if l0 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v24 + int32(80)
	return v1997
L2:
	;
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 2))) = uint16(v40)
	v42 = int32(0)
	if l2 == v42 {
		v1997 = v42
		goto L1
	} else {
		goto L9
	}
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))))
	v38 = v26
	v39 = v27
	goto L2
L4:
	;
	goto L5
L5:
	;
	if l1 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v1997 = int32(0)
	goto L1
L7:
	;
	goto L8
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 804, 4)))
	v38 = l1 + int32(494)
	v39 = int32(base.Ui32(v33)>>(uint(int32(8))%32)) & int32(3)
	goto L2
L9:
	;
	if l3 == int32(0) {
		v1997 = v42
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v47 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v1546 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v1546)
	v1549 = v24 + int32(4)
	if l2 == int32(0) {
		goto L434
	} else {
		goto L435
	}
L12:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8761672, 0, 1))))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v54 == int32(0) {
		v77 = v53
		v78 = v54
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v78-v77 == int32(0) {
		goto L11
	} else {
		goto L21
	}
L14:
	;
	goto L13
L15:
	;
	if v53 != v54 {
		v77 = v53
		v78 = v54
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v62 = l3 + int32(1)
	v63 = int32(8761673)
	goto L17
L17:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	if v67 == int32(0) {
		v77 = v66
		v78 = v67
		goto L14
	} else {
		goto L19
	}
L18:
	;
	v77 = v66
	v78 = v67
	goto L14
L19:
	;
	v70 = int32(1)
	if v66 == v67 {
		v62 = v62 + v70
		v63 = v63 + v70
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8728343, 0, 1))))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v86 == int32(0) {
		v109 = v85
		v110 = v86
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v110-v109 == int32(0) {
		goto L11
	} else {
		goto L30
	}
L23:
	;
	goto L22
L24:
	;
	if v85 != v86 {
		v109 = v85
		v110 = v86
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v94 = l3 + int32(1)
	v95 = int32(8728344)
	goto L26
L26:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	if v99 == int32(0) {
		v109 = v98
		v110 = v99
		goto L23
	} else {
		goto L28
	}
L27:
	;
	v109 = v98
	v110 = v99
	goto L23
L28:
	;
	v102 = int32(1)
	if v98 == v99 {
		v94 = v94 + v102
		v95 = v95 + v102
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8765493, 0, 1))))
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v118 == int32(0) {
		v141 = v117
		v142 = v118
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v142-v141 == int32(0) {
		goto L11
	} else {
		goto L39
	}
L32:
	;
	goto L31
L33:
	;
	if v117 != v118 {
		v141 = v117
		v142 = v118
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v126 = l3 + int32(1)
	v127 = int32(8765494)
	goto L35
L35:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	if v131 == int32(0) {
		v141 = v130
		v142 = v131
		goto L32
	} else {
		goto L37
	}
L36:
	;
	v141 = v130
	v142 = v131
	goto L32
L37:
	;
	v134 = int32(1)
	if v130 == v131 {
		v126 = v126 + v134
		v127 = v127 + v134
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v147 = l2 + int32(4)
	v152 = l3
	v153 = v5
	v156 = v5
	v157 = v5
	v160 = v5
	v161 = v5
	v162 = v5
	v164 = v5
	v165 = int32(1)
	goto L40
L40:
	;
	v171 = int32(0)
	v172 = int32(58)
	v173 = F___strchrnul(m, v152, v172)
	mBase = m.M
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	if v175 == v172 {
		goto L46
	} else {
		goto L47
	}
L41:
	;
	if v994 == int32(0) {
		goto L293
	} else {
		goto L294
	}
L42:
	;
	goto L41
L43:
	;
	v216 = v24 + int32(16)
	if (v216^v209)&int32(3) != 0 {
		goto L63
	} else {
		goto L64
	}
L44:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))))
	if v198 != int32(33) {
		goto L55
	} else {
		goto L56
	}
L45:
	;
	if v179 == int32(0) {
		v194 = int32(48)
		v195 = v171
		goto L44
	} else {
		goto L49
	}
L46:
	;
	v179 = v173
	goto L48
L47:
	;
	v179 = v171
	goto L48
L48:
	;
	goto L45
L49:
	;
	if v152 == v179 {
		v990 = v153
		v993 = v156
		v994 = v157
		v997 = v160
		v998 = v161
		v999 = v162
		v1001 = v164
		v1002 = v165
		goto L42
	} else {
		goto L50
	}
L50:
	;
	v183 = int32(48)
	v184 = v179 - v152
	if base.Ui32(v183) <= base.Ui32(v184) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v187 = v183
	goto L53
L52:
	;
	v187 = v184
	goto L53
L53:
	;
	v188 = int32(1)
	v190 = v179 + v188
	if base.Ui32(int32(2)) <= base.Ui32(v184) {
		v194 = v187
		v195 = v190
		goto L44
	} else {
		goto L54
	}
L54:
	;
	v209 = v152
	v210 = v187
	v211 = v190
	v213 = v188
	v214 = int32(0)
	goto L43
L55:
	;
	v209 = v152
	v210 = v194
	v211 = v195
	v213 = int32(1)
	v214 = int32(0)
	goto L43
L56:
	;
	goto L57
L57:
	;
	v203 = int32(1)
	v209 = v152 + v203
	v210 = v194 - v203
	v211 = v195
	v213 = int32(0)
	v214 = v203
	goto L43
L58:
	;
	v393 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v210)), 0, 1))) = uint8(v393)
	if base.Ui32(v210) < base.Ui32(int32(2)) {
		goto L107
	} else {
		goto L108
	}
L59:
	;
	if v383 != 0 {
		goto L104
	} else {
		goto L105
	}
L60:
	;
	v383 = int32(0)
	v385 = v376
	goto L59
L61:
	;
	v357 = v349
	v358 = v350
	v359 = v351
	goto L98
L62:
	;
	if v339 == int32(0) {
		v376 = v340
		goto L60
	} else {
		goto L97
	}
L63:
	;
	v339 = v210
	v340 = v216
	v341 = v209
	goto L62
L64:
	;
	goto L65
L65:
	;
	v225 = int32(0)
	v226 = base.B2i32(v210 != v225)
	if v209&int32(3) == v225 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v303 == int32(0) {
		v376 = v301
		goto L60
	} else {
		goto L88
	}
L67:
	;
	v300 = v210
	v301 = v216
	v302 = v209
	v303 = v226
	goto L66
L68:
	;
	goto L69
L69:
	;
	if v210 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v300 = v210
	v301 = v216
	v302 = v209
	v303 = v226
	goto L66
L71:
	;
	goto L72
L72:
	;
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))) = uint8(v233)
	if v233 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v383 = v210
	v385 = v216
	goto L59
L74:
	;
	goto L75
L75:
	;
	v237 = int32(1)
	v238 = v24 + int32(17)
	v240 = v210 - v237
	v241 = int32(0)
	v244 = v209 + v237
	if v244&int32(3) == v241 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v300 = v240
	v301 = v238
	v302 = v244
	v303 = base.B2i32(v240 != v241)
	goto L66
L77:
	;
	if v240 == int32(0) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))) = uint8(v251)
	if v251 == int32(0) {
		v383 = v240
		v385 = v238
		goto L59
	} else {
		goto L79
	}
L79:
	;
	v255 = int32(2)
	v256 = v24 + int32(18)
	v258 = v210 - v255
	v259 = int32(0)
	v262 = v209 + v255
	if v262&int32(3) == v259 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v300 = v258
	v301 = v256
	v302 = v262
	v303 = base.B2i32(v258 != v259)
	goto L66
L81:
	;
	if v258 == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))) = uint8(v269)
	if v269 == int32(0) {
		v383 = v258
		v385 = v256
		goto L59
	} else {
		goto L83
	}
L83:
	;
	v273 = int32(3)
	v274 = v24 + int32(19)
	v276 = v210 - v273
	v277 = int32(0)
	v280 = v209 + v273
	if v280&v273 == v277 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v300 = v276
	v301 = v274
	v302 = v280
	v303 = base.B2i32(v276 != v277)
	goto L66
L85:
	;
	if v276 == int32(0) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))) = uint8(v287)
	if v287 == int32(0) {
		v383 = v276
		v385 = v274
		goto L59
	} else {
		goto L87
	}
L87:
	;
	v291 = int32(4)
	v296 = v210 - v291
	v300 = v296
	v301 = v24 + int32(20)
	v302 = v209 + v291
	v303 = base.B2i32(v296 != int32(0))
	goto L66
L88:
	;
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 1))))
	if v307 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v383 = v300
	v385 = v301
	goto L59
L90:
	;
	goto L91
L91:
	;
	if base.Ui32(v300) < base.Ui32(int32(4)) {
		v339 = v300
		v340 = v301
		v341 = v302
		goto L62
	} else {
		goto L92
	}
L92:
	;
	v314 = v300
	v315 = v301
	v316 = v302
	goto L93
L93:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4)))
	v324 = int32(-2139062144)
	if (int32(16843008)-v321|v321)&v324 != v324 {
		v349 = v314
		v350 = v315
		v351 = v316
		goto L61
	} else {
		goto L95
	}
L94:
	;
	v339 = v334
	v340 = v330
	v341 = v332
	goto L62
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4))) = v321
	v329 = int32(4)
	v330 = v315 + v329
	v332 = v316 + v329
	v334 = v314 - v329
	if base.Ui32(int32(3)) < base.Ui32(v334) {
		v314 = v334
		v315 = v330
		v316 = v332
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v349 = v339
	v350 = v340
	v351 = v341
	goto L61
L98:
	;
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 1))) = uint8(v363)
	if v363 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v376 = v368
	goto L60
L100:
	;
	v383 = v357
	v385 = v358
	goto L59
L101:
	;
	goto L102
L102:
	;
	v367 = int32(1)
	v368 = v358 + v367
	v372 = v357 - v367
	if v372 != 0 {
		v357 = v372
		v358 = v368
		v359 = v359 + v367
		goto L98
	} else {
		goto L103
	}
L103:
	;
	goto L99
L104:
	;
	base.MemoryFill(m, v385, int32(0), v383)
	goto L106
L105:
	;
	goto L106
L106:
	;
	goto L58
L107:
	;
	v567 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
	v568 = base.I32_wrap_i64(v567)
	if base.B2i32(v568 != int32(5000257))&base.B2i32(v567 != int64(23727827094750532)) == int32(0) {
		goto L161
	} else {
		goto L162
	}
L108:
	;
	v397 = int32(43)
	v398 = F___strchrnul(m, v216, v397)
	mBase = m.M
	v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 1))))
	if v400 == v397 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	if v404 == int32(0) {
		goto L107
	} else {
		goto L113
	}
L110:
	;
	v404 = v398
	goto L112
L111:
	;
	v404 = int32(0)
	goto L112
L112:
	;
	goto L109
L113:
	;
	v407 = v404
	v408 = v216
	goto L114
L114:
	;
	if v407 != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8782264, 0, 1))))
	v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
	if v437 == int32(0) {
		v460 = v436
		v461 = v437
		goto L123
	} else {
		goto L124
	}
L117:
	;
	v428 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))) = uint8(v428)
	v432 = v407 - v408
	goto L116
L118:
	;
	goto L119
L119:
	;
	v431 = F_strlen(m, v408)
	mBase = m.M
	v432 = v431
	goto L116
L120:
	;
	if v407 == int32(0) {
		goto L107
	} else {
		goto L152
	}
L121:
	;
	if v408 == v216 {
		goto L149
	} else {
		goto L150
	}
L122:
	;
	if v461-v460 == int32(0) {
		goto L121
	} else {
		goto L130
	}
L123:
	;
	goto L122
L124:
	;
	if v436 != v437 {
		v460 = v436
		v461 = v437
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v445 = v408 + int32(1)
	v446 = int32(8782265)
	goto L126
L126:
	;
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 1))))
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
	if v450 == int32(0) {
		v460 = v449
		v461 = v450
		goto L123
	} else {
		goto L128
	}
L127:
	;
	v460 = v449
	v461 = v450
	goto L123
L128:
	;
	v453 = int32(1)
	if v449 == v450 {
		v445 = v445 + v453
		v446 = v446 + v453
		goto L126
	} else {
		goto L129
	}
L129:
	;
	goto L127
L130:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8798652, 0, 1))))
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
	if v469 == int32(0) {
		v492 = v468
		v493 = v469
		goto L132
	} else {
		goto L133
	}
L131:
	;
	if v493-v492 == int32(0) {
		goto L121
	} else {
		goto L139
	}
L132:
	;
	goto L131
L133:
	;
	if v468 != v469 {
		v492 = v468
		v493 = v469
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v477 = v408 + int32(1)
	v478 = int32(8798653)
	goto L135
L135:
	;
	v481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 1))))
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 1))))
	if v482 == int32(0) {
		v492 = v481
		v493 = v482
		goto L132
	} else {
		goto L137
	}
L136:
	;
	v492 = v481
	v493 = v482
	goto L132
L137:
	;
	v485 = int32(1)
	if v481 == v482 {
		v477 = v477 + v485
		v478 = v478 + v485
		goto L135
	} else {
		goto L138
	}
L138:
	;
	goto L136
L139:
	;
	v500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8782266, 0, 1))))
	v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
	if v501 == int32(0) {
		v524 = v500
		v525 = v501
		goto L141
	} else {
		goto L142
	}
L140:
	;
	if v525-v524 != 0 {
		goto L120
	} else {
		goto L148
	}
L141:
	;
	goto L140
L142:
	;
	if v500 != v501 {
		v524 = v500
		v525 = v501
		goto L141
	} else {
		goto L143
	}
L143:
	;
	v509 = v408 + int32(1)
	v510 = int32(8782267)
	goto L144
L144:
	;
	v513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))))
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 1))))
	if v514 == int32(0) {
		v524 = v513
		v525 = v514
		goto L141
	} else {
		goto L146
	}
L145:
	;
	v524 = v513
	v525 = v514
	goto L141
L146:
	;
	v517 = int32(1)
	if v513 == v514 {
		v509 = v509 + v517
		v510 = v510 + v517
		goto L144
	} else {
		goto L147
	}
L147:
	;
	goto L145
L148:
	;
	goto L121
L149:
	;
	v532 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v432)), 0, 1))) = uint8(v532)
	goto L107
L150:
	;
	if v432 == int32(0) {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	base.MemoryCopy(m, v216, v408, v432)
	goto L149
L152:
	;
	v537 = v407 + int32(1)
	v538 = int32(43)
	v539 = F___strchrnul(m, v537, v538)
	mBase = m.M
	v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 1))))
	if v541 == v538 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	v407 = v545
	v408 = v537
	goto L114
L154:
	;
	v545 = v539
	goto L156
L155:
	;
	v545 = int32(0)
	goto L156
L156:
	;
	goto L153
L157:
	;
	if v211 != 0 {
		v152 = v211
		v153 = v969
		v156 = v972
		v157 = v973
		v160 = v976
		v161 = v977
		v162 = v978
		v164 = v980
		v165 = v981
		goto L40
	} else {
		goto L292
	}
L158:
	;
	if v568 == int32(5265477) {
		v969 = v153
		v972 = v156
		v973 = v157
		v976 = v160
		v977 = v161
		v978 = v162
		v980 = v164
		v981 = v165
		goto L157
	} else {
		goto L231
	}
L159:
	;
	v729 = int32(1)
	v969 = v724
	v972 = v156
	v973 = v729
	v976 = v728
	v977 = v729
	v978 = v725
	v980 = v726
	v981 = v727
	goto L157
L160:
	;
	v724 = v721
	v725 = v718
	v726 = v719
	v727 = v720
	v728 = int32(1)
	goto L159
L161:
	;
	v576 = int32(1)
	if v568 == int32(5000257) {
		goto L164
	} else {
		goto L165
	}
L162:
	;
	goto L163
L163:
	;
	v592 = v24 + int32(20)
	v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 1))))
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v598 = int32(0)
	if v213^int32(1)|base.B2i32(v593|(v594^int32(1212631368)) != v598) == v598 {
		goto L167
	} else {
		goto L168
	}
L164:
	;
	v585 = int32(32)
	goto L166
L165:
	;
	v585 = int32(0)
	goto L166
L166:
	;
	v718 = v576
	v719 = v576
	v720 = v576
	v721 = v153&int32(-35) | v585 | int32(2)
	goto L160
L167:
	;
	v603 = int32(1)
	v718 = v603
	v719 = v603
	v720 = int32(0)
	v721 = v153&int32(-35) | int32(2)
	goto L160
L168:
	;
	goto L169
L169:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v613 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 2))))
	if v610^int32(1280659041)|(v613^int32(76)) == int32(0) {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	if v214 != 0 {
		goto L173
	} else {
		goto L174
	}
L171:
	;
	goto L172
L172:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v634 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 2))))
	if v631^int32(1280659045)|(v634^int32(76)) != 0 {
		goto L183
	} else {
		goto L184
	}
L173:
	;
	v969 = v153 & int32(-33)
	v972 = v156
	v973 = v157
	v976 = v160
	v977 = v161
	v978 = v162
	v980 = v164
	v981 = v165
	goto L157
L174:
	;
	goto L175
L175:
	;
	v621 = int32(1)
	if v162 != 0 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v623 = v161
	goto L178
L177:
	;
	v623 = v621
	goto L178
L178:
	;
	if v153&int32(1) != 0 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v628 = int32(32)
	goto L181
L180:
	;
	v628 = int32(34)
	goto L181
L181:
	;
	v969 = v628 | v153
	v972 = v156
	v973 = int32(1)
	v976 = v621
	v977 = v623
	v978 = v162
	v980 = v164
	v981 = v165
	goto L157
L182:
	;
	if v568 == int32(4540484) {
		goto L192
	} else {
		goto L193
	}
L183:
	;
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 1))))
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	if v638|(v639^int32(1280070990)) != 0 {
		goto L182
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	if v214 != 0 {
		v969 = v153
		v972 = v156
		v973 = v157
		v976 = v160
		v977 = v161
		v978 = v162
		v980 = v164
		v981 = v165
		goto L157
	} else {
		goto L187
	}
L186:
	;
	goto L185
L187:
	;
	v643 = int32(1)
	if v162 != 0 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v645 = v161
	goto L190
L189:
	;
	v645 = v643
	goto L190
L190:
	;
	v648 = int32(1)
	v969 = (v153^int32(-1))<<(uint(v648)%32)&int32(2) | v153
	v972 = v156
	v973 = v648
	v976 = v643
	v977 = v645
	v978 = v162
	v980 = v164
	v981 = v165
	goto L157
L191:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v669 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 2))))
	if v666^int32(1212433221)|(v669^int32(69)) != 0 {
		goto L206
	} else {
		goto L207
	}
L192:
	;
	if v214 != 0 {
		goto L196
	} else {
		goto L197
	}
L193:
	;
	if v568 == int32(4736069) {
		goto L192
	} else {
		goto L194
	}
L194:
	;
	if v568 != int32(4736107) {
		goto L191
	} else {
		goto L195
	}
L195:
	;
	goto L192
L196:
	;
	v661 = v157
	goto L198
L197:
	;
	v661 = int32(1)
	goto L198
L198:
	;
	if v214 != 0 {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v663 = v160
	goto L201
L200:
	;
	v663 = int32(1)
	goto L201
L201:
	;
	if v214 != 0 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v665 = v164
	goto L204
L203:
	;
	v665 = int32(1)
	goto L204
L204:
	;
	v969 = v153
	v972 = v156
	v973 = v661
	v976 = v663
	v977 = v161
	v978 = v162
	v980 = v665
	v981 = v165
	goto L157
L205:
	;
	if v568 != int32(4281170) {
		goto L212
	} else {
		goto L213
	}
L206:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v676 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 2))))
	if v673^int32(1145259333)|(v676^int32(72)) != 0 {
		goto L205
	} else {
		goto L209
	}
L207:
	;
	goto L208
L208:
	;
	if v214 != 0 {
		v969 = v153
		v972 = v156
		v973 = v157
		v976 = v160
		v977 = v161
		v978 = v162
		v980 = v164
		v981 = v165
		goto L157
	} else {
		goto L210
	}
L209:
	;
	goto L208
L210:
	;
	v680 = int32(1)
	v969 = v153 | v680
	v972 = v156
	v973 = v680
	v976 = v680
	v977 = v161
	v978 = v680
	v980 = v164
	v981 = v165
	goto L157
L211:
	;
	if v568 != int32(5721932) {
		goto L219
	} else {
		goto L220
	}
L212:
	;
	v687 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 1))))
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	if v687|(v688^int32(1095979627)) != 0 {
		goto L211
	} else {
		goto L215
	}
L213:
	;
	goto L214
L214:
	;
	if v214 != 0 {
		goto L216
	} else {
		goto L217
	}
L215:
	;
	goto L214
L216:
	;
	v969 = v153
	v972 = v156
	v973 = v157
	v976 = v160
	v977 = v161
	v978 = v162
	v980 = v164
	v981 = v213
	goto L157
L217:
	;
	goto L218
L218:
	;
	v724 = v153 | int32(2)
	v725 = v162
	v726 = v164
	v727 = v213
	v728 = int32(1)
	goto L159
L219:
	;
	if v568 == int32(4936528) {
		goto L222
	} else {
		goto L223
	}
L220:
	;
	goto L221
L221:
	;
	if v214 != 0 {
		v969 = v153
		v972 = v156
		v973 = v157
		v976 = v160
		v977 = v161
		v978 = v162
		v980 = v164
		v981 = v165
		goto L157
	} else {
		goto L230
	}
L222:
	;
	v700 = v153 | int32(2)
	if v214 != 0 {
		v969 = v700
		v972 = v156
		v973 = v157
		v976 = v160
		v977 = v161
		v978 = v162
		v980 = v164
		v981 = v165
		goto L157
	} else {
		goto L225
	}
L223:
	;
	goto L224
L224:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v709 = v24 + int32(19)
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 0, 4)))
	if v705^int32(1229210957)|(v710^int32(5068105)) != 0 {
		goto L158
	} else {
		goto L229
	}
L225:
	;
	v701 = int32(1)
	if v162 != 0 {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v703 = v161
	goto L228
L227:
	;
	v703 = v701
	goto L228
L228:
	;
	v969 = v700
	v972 = v156
	v973 = int32(1)
	v976 = v701
	v977 = v703
	v978 = v162
	v980 = v164
	v981 = v165
	goto L157
L229:
	;
	goto L221
L230:
	;
	v718 = v162
	v719 = v164
	v720 = v165
	v721 = v153 | int32(2)
	goto L160
L231:
	;
	if v568 == int32(5460804) {
		v969 = v153
		v972 = v156
		v973 = v157
		v976 = v160
		v977 = v161
		v978 = v162
		v980 = v164
		v981 = v165
		goto L157
	} else {
		goto L232
	}
L232:
	;
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 0, 4)))
	if v735^int32(1330665541)|(v738^int32(5526095)) == int32(0) {
		v969 = v153
		v972 = v156
		v973 = v157
		v976 = v160
		v977 = v161
		v978 = v162
		v980 = v164
		v981 = v165
		goto L157
	} else {
		goto L233
	}
L233:
	;
	v746 = int32(18520832)
	v756 = int32(0)
	goto L234
L234:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 4)))
	goto L240
L235:
	;
	v969 = v153 | int32(3)
	v972 = v945
	v973 = int32(1)
	v976 = v160
	v977 = v161
	v978 = v162
	v980 = v164
	v981 = v165
	goto L157
L236:
	;
	goto L235
L237:
	;
	v959 = v756 + int32(1)
	if v959 != int32(37) {
		v746 = v746 + int32(16)
		v756 = v959
		goto L234
	} else {
		goto L291
	}
L238:
	;
	if v808-v810 != 0 {
		goto L253
	} else {
		goto L254
	}
L240:
	;
	goto L241
L241:
	;
	v774 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))))
	if v774 == int32(0) {
		goto L243
	} else {
		goto L244
	}
L242:
	;
	v810 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 1))))
	goto L238
L243:
	;
	v806 = v767
	v808 = int32(0)
	goto L242
L244:
	;
	goto L245
L245:
	;
	v782 = v24 + int32(17)
	v783 = v767
	v784 = int32(48)
	v785 = v774
	goto L247
L246:
	;
	v806 = v802
	v808 = v804
	goto L242
L247:
	;
	v787 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 0, 1))))
	if v785 != v787 {
		v802 = v783
		v804 = v785
		goto L246
	} else {
		goto L249
	}
L248:
	;
	v802 = v796
	v804 = int32(0)
	goto L246
L249:
	;
	if v787 == int32(0) {
		v802 = v783
		v804 = v785
		goto L246
	} else {
		goto L250
	}
L250:
	;
	if v784 == int32(0) {
		v802 = v783
		v804 = v785
		goto L246
	} else {
		goto L251
	}
L251:
	;
	v793 = int32(1)
	v796 = v783 + v793
	v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 0, 1))))
	if v797 != 0 {
		v782 = v782 + v793
		v783 = v796
		v784 = v784 - v793
		v785 = v797
		goto L247
	} else {
		goto L252
	}
L252:
	;
	goto L248
L253:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746+int32(4))), 0, 4)))
	goto L258
L254:
	;
	goto L255
L255:
	;
	if v156 <= int32(0) {
		goto L273
	} else {
		goto L274
	}
L256:
	;
	if v861-v863 != 0 {
		goto L237
	} else {
		goto L271
	}
L258:
	;
	goto L259
L259:
	;
	v827 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))))
	if v827 == int32(0) {
		goto L261
	} else {
		goto L262
	}
L260:
	;
	v863 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 0, 1))))
	goto L256
L261:
	;
	v859 = v820
	v861 = int32(0)
	goto L260
L262:
	;
	goto L263
L263:
	;
	v835 = v24 + int32(17)
	v836 = v820
	v837 = int32(48)
	v838 = v827
	goto L265
L264:
	;
	v859 = v855
	v861 = v857
	goto L260
L265:
	;
	v840 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 0, 1))))
	if v838 != v840 {
		v855 = v836
		v857 = v838
		goto L264
	} else {
		goto L267
	}
L266:
	;
	v855 = v849
	v857 = int32(0)
	goto L264
L267:
	;
	if v840 == int32(0) {
		v855 = v836
		v857 = v838
		goto L264
	} else {
		goto L268
	}
L268:
	;
	if v837 == int32(0) {
		v855 = v836
		v857 = v838
		goto L264
	} else {
		goto L269
	}
L269:
	;
	v846 = int32(1)
	v849 = v836 + v846
	v850 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 0, 1))))
	if v850 != 0 {
		v835 = v835 + v846
		v836 = v849
		v837 = v837 - v846
		v838 = v850
		goto L265
	} else {
		goto L270
	}
L270:
	;
	goto L266
L271:
	;
	goto L255
L272:
	;
	if v915 != v156 {
		v969 = v153
		v972 = v156
		v973 = v157
		v976 = v160
		v977 = v161
		v978 = v162
		v980 = v164
		v981 = v165
		goto L157
	} else {
		goto L283
	}
L273:
	;
	v915 = int32(0)
	goto L272
L274:
	;
	goto L275
L275:
	;
	v877 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746+int32(8))), 0, 1))))
	v881 = int32(0)
	goto L276
L276:
	;
	v901 = v881 + l2
	v904 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901+int32(4))), 0, 1))))
	if v877 == v904 {
		goto L278
	} else {
		goto L279
	}
L277:
	;
	v915 = v912
	goto L272
L278:
	;
	v908 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901+int32(5))), 0, 1))))
	v909 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746+int32(9))), 0, 1))))
	if v908 == v909 {
		v915 = v881
		goto L272
	} else {
		goto L281
	}
L279:
	;
	goto L280
L280:
	;
	v912 = v881 + int32(2)
	if v912 < v156 {
		v881 = v912
		goto L276
	} else {
		goto L282
	}
L281:
	;
	goto L280
L282:
	;
	goto L277
L283:
	;
	if int32(299) <= v156 {
		goto L284
	} else {
		goto L285
	}
L284:
	;
	v1997 = int32(0)
	goto L1
L285:
	;
	goto L286
L286:
	;
	v942 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746+int32(8))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v147)), 0, 2))) = uint16(v942)
	v945 = v156 + int32(2)
	if base.Ui32(v756) < base.Ui32(int32(3)) {
		goto L236
	} else {
		goto L287
	}
L287:
	;
	v949 = F_strstr(m, v216, int32(8798727))
	mBase = m.M
	if v949 != 0 {
		goto L288
	} else {
		goto L289
	}
L288:
	;
	v950 = int32(1)
	v969 = v153 | v950
	v972 = v945
	v973 = v950
	v976 = v160
	v977 = v161
	v978 = v162
	v980 = v164
	v981 = v165
	goto L157
L289:
	;
	goto L290
L290:
	;
	v969 = v153 | int32(2)
	v972 = v945
	v973 = int32(1)
	v976 = v160
	v977 = v161
	v978 = v162
	v980 = v164
	v981 = v165
	goto L157
L291:
	;
	v969 = v153
	v972 = v156
	v973 = v157
	v976 = v160
	v977 = v161
	v978 = v162
	v980 = v164
	v981 = v165
	goto L157
L292:
	;
	v990 = v969
	v993 = v972
	v994 = v973
	v997 = v976
	v998 = v977
	v999 = v978
	v1001 = v980
	v1002 = v981
	goto L42
L293:
	;
	v1997 = int32(0)
	goto L1
L294:
	;
	goto L295
L295:
	;
	if v997 != 0 {
		goto L297
	} else {
		goto L298
	}
L296:
	;
	v1541 = int32(1)
	v1542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 348, 1))))
	v1544 = v1542 | v1541
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 348, 1))) = uint8(v1544)
	v1997 = v1541
	goto L1
L297:
	;
	v1010 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))) = uint16(v1010)
	v1012 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 348, 1))))
	v1014 = v1012 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 348, 1))) = uint8(v1014)
	v1016 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v1016)
	v1019 = v24 + int32(6)
	v1020 = int32(65535)
	v1023 = v1001 & v1020
	v1025 = v990 & int32(1)
	v1027 = v1002 & v1020
	if l2 == v1010 {
		goto L301
	} else {
		goto L302
	}
L298:
	;
	goto L299
L299:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v993)
	v1491 = l2 + int32(304)
	v1495 = int32(0)
	if v990&int32(1) == v1495 {
		v1507 = v1495
		goto L417
	} else {
		goto L418
	}
L300:
	;
	v1472 = int32(300) - v993
	v1473 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(v1472) <= base.Ui32(v1473) {
		goto L410
	} else {
		goto L411
	}
L301:
	;
	goto L300
L302:
	;
	v1040 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 348, 1))))
	if v1040&int32(1) != 0 {
		goto L301
	} else {
		goto L303
	}
L303:
	;
	v1043 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 0, 1))))
	v1044 = int32(3)
	v1045 = base.B2i32(v1043 == v1044)
	v1046 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 1, 1))))
	v1049 = v1045 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v1046))
	if base.B2i32(base.Ui32(v1044) < base.Ui32(v1046))&v1045 != 0 {
		goto L305
	} else {
		goto L306
	}
L304:
	;
	v1076 = int32(0)
	v1085 = base.B2i32(v999 != v1076) & v1049
	if v1085 == v1076 {
		v1104 = v1075
		v1107 = v1076
		goto L311
	} else {
		goto L312
	}
L305:
	;
	v1053 = int32(531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v1053)
	goto L308
L306:
	;
	goto L307
L307:
	;
	v1073 = int32(1)
	v1075 = int32(0)
	goto L304
L308:
	;
	v1060 = int32(275)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 2))) = uint16(v1060)
	goto L310
L310:
	;
	v1065 = int32(787)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(8))), 0, 2))) = uint16(v1065)
	v1073 = int32(1)
	v1075 = int32(6)
	goto L304
L311:
	;
	v1108 = int32(0)
	v1110 = base.B2i32(v998&v1020 != v1108) & (int32(1) | base.B2i32(v39 != v1076))
	v1114 = (v1110 | base.B2i32(v1025 != v1108)) & v1049
	if v1114 == v1108 {
		v1130 = v1104
		v1132 = v1076
		goto L316
	} else {
		goto L317
	}
L312:
	;
	v1089 = l2 + int32(4)
	v1091 = int32(11456)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1089+v1075)), 0, 2))) = uint16(v1091)
	v1094 = v1075 + int32(2)
	if v1073 == int32(0) {
		goto L313
	} else {
		goto L314
	}
L313:
	;
	v1104 = v1094
	v1107 = int32(0)
	goto L311
L314:
	;
	goto L315
L315:
	;
	v1099 = int32(11200)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094+v1089)), 0, 2))) = uint16(v1099)
	v1104 = v1075 + int32(4)
	v1107 = int32(1)
	goto L311
L316:
	;
	v1133 = v1049 & v1110
	v1134 = int32(0)
	v1139 = v1110 & (base.B2i32(v1023 != v1134) & v1049)
	if v1139 == v1134 {
		v1158 = v1130
		v1161 = v1134
		goto L321
	} else {
		goto L322
	}
L317:
	;
	v1118 = int32(12480)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1104)), 4, 2))) = uint16(v1118)
	v1121 = v1104 + int32(2)
	if v1073 == int32(0) {
		goto L318
	} else {
		goto L319
	}
L318:
	;
	v1130 = v1121
	v1132 = v1076
	goto L316
L319:
	;
	goto L320
L320:
	;
	v1125 = int32(12224)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1121)), 4, 2))) = uint16(v1125)
	v1130 = v1104 + int32(4)
	v1132 = int32(1)
	goto L316
L321:
	;
	v1162 = int32(0)
	v1164 = base.B2i32(v1027 != v1162) & v1133
	if v1164 == v1162 {
		v1182 = v1158
		v1184 = v1134
		goto L326
	} else {
		goto L327
	}
L322:
	;
	v1143 = l2 + int32(4)
	v1145 = int32(40704)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143+v1130)), 0, 2))) = uint16(v1145)
	v1148 = v1130 + int32(2)
	if v1073 == int32(0) {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	v1158 = v1148
	v1161 = int32(0)
	goto L321
L324:
	;
	goto L325
L325:
	;
	v1153 = int32(40448)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1148+v1143)), 0, 2))) = uint16(v1153)
	v1158 = v1130 + int32(4)
	v1161 = int32(1)
	goto L321
L326:
	;
	if v1085 != 0 {
		goto L331
	} else {
		goto L332
	}
L327:
	;
	v1168 = l2 + int32(4)
	v1170 = int32(40192)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1168+v1158)), 0, 2))) = uint16(v1170)
	v1173 = v1158 + int32(2)
	if v1073 == int32(0) {
		goto L328
	} else {
		goto L329
	}
L328:
	;
	v1182 = v1173
	v1184 = v1134
	goto L326
L329:
	;
	goto L330
L330:
	;
	v1177 = int32(39936)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173+v1168)), 0, 2))) = uint16(v1177)
	v1182 = v1158 + int32(4)
	v1184 = int32(1)
	goto L326
L331:
	;
	v1187 = int32(43468)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1182)), 4, 2))) = uint16(v1187)
	v1191 = v1182 + int32(2)
	goto L333
L332:
	;
	v1191 = v1182
	goto L333
L333:
	;
	if v1114 != 0 {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	v1193 = int32(43212)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1191)), 4, 2))) = uint16(v1193)
	v1197 = v1191 + int32(2)
	goto L336
L335:
	;
	v1197 = v1191
	goto L336
L336:
	;
	if v1133 != 0 {
		goto L337
	} else {
		goto L338
	}
L337:
	;
	v1199 = int32(43724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1197)), 4, 2))) = uint16(v1199)
	v1203 = v1197 + int32(2)
	goto L339
L338:
	;
	v1203 = v1197
	goto L339
L339:
	;
	if v1132 != 0 {
		goto L340
	} else {
		goto L341
	}
L340:
	;
	v1205 = int32(10176)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1203)), 4, 2))) = uint16(v1205)
	v1209 = v1203 + int32(2)
	goto L342
L341:
	;
	v1209 = v1203
	goto L342
L342:
	;
	if v1107 != 0 {
		goto L343
	} else {
		goto L344
	}
L343:
	;
	v1211 = int32(9152)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1209)), 4, 2))) = uint16(v1211)
	v1215 = v1209 + int32(2)
	goto L345
L344:
	;
	v1215 = v1209
	goto L345
L345:
	;
	if v1114 != 0 {
		goto L346
	} else {
		goto L347
	}
L346:
	;
	v1219 = int32(10432)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1215)), 4, 2))) = uint16(v1219)
	v1223 = v1215 + int32(2)
	goto L348
L347:
	;
	v1223 = v1215
	goto L348
L348:
	;
	v1224 = base.B2i32(v1046 != int32(0)) & v1045
	if v1085 != 0 {
		goto L349
	} else {
		goto L350
	}
L349:
	;
	v1226 = int32(9408)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1223)), 4, 2))) = uint16(v1226)
	v1230 = v1223 + int32(2)
	goto L351
L350:
	;
	v1230 = v1223
	goto L351
L351:
	;
	v1233 = base.B2i32(v999 != int32(0)) & v1224
	v1236 = v1233 & int32(1)
	if v1236 != 0 {
		goto L352
	} else {
		goto L353
	}
L352:
	;
	v1238 = int32(2752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1230)), 4, 2))) = uint16(v1238)
	v1242 = v1230 + int32(2)
	goto L354
L353:
	;
	v1242 = v1230
	goto L354
L354:
	;
	goto L356
L355:
	;
	if v1236 != 0 {
		goto L358
	} else {
		goto L359
	}
L356:
	;
	if v1073&v1233 == int32(0) {
		v1253 = v1242
		goto L355
	} else {
		goto L357
	}
L357:
	;
	v1249 = int32(2496)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1242)), 4, 2))) = uint16(v1249)
	v1253 = v1242 + int32(2)
	goto L355
L358:
	;
	v1257 = int32(2240)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1253&int32(65535))), 4, 2))) = uint16(v1257)
	v1261 = v1253 + int32(2)
	goto L360
L359:
	;
	v1261 = v1253
	goto L360
L360:
	;
	v1265 = (v1110 | base.B2i32(v1025 != int32(0))) & v1224
	v1268 = v1265 & int32(1)
	if v1268 != 0 {
		goto L361
	} else {
		goto L362
	}
L361:
	;
	v1272 = int32(5312)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1261&int32(65535))), 4, 2))) = uint16(v1272)
	v1276 = v1261 + int32(2)
	goto L363
L362:
	;
	v1276 = v1261
	goto L363
L363:
	;
	goto L365
L364:
	;
	if v1268 != 0 {
		goto L367
	} else {
		goto L368
	}
L365:
	;
	if v1265&v1073 == int32(0) {
		v1289 = v1276
		goto L364
	} else {
		goto L366
	}
L366:
	;
	v1285 = int32(5056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1276&int32(65535))), 4, 2))) = uint16(v1285)
	v1289 = v1276 + int32(2)
	goto L364
L367:
	;
	v1293 = int32(4800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1289&int32(65535))), 4, 2))) = uint16(v1293)
	v1297 = v1289 + int32(2)
	goto L369
L368:
	;
	v1297 = v1289
	goto L369
L369:
	;
	if v1139 != 0 {
		goto L370
	} else {
		goto L371
	}
L370:
	;
	v1301 = int32(27392)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1297&int32(65535))), 4, 2))) = uint16(v1301)
	v1305 = v1297 + int32(2)
	goto L372
L371:
	;
	v1305 = v1297
	goto L372
L372:
	;
	if v1161 != 0 {
		goto L373
	} else {
		goto L374
	}
L373:
	;
	v1309 = int32(26368)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1305&int32(65535))), 4, 2))) = uint16(v1309)
	v1313 = v1305 + int32(2)
	goto L375
L374:
	;
	v1313 = v1305
	goto L375
L375:
	;
	v1317 = v1110 & (base.B2i32(v1023 != int32(0)) & v1224)
	v1320 = v1317 & int32(1)
	if v1320 != 0 {
		goto L376
	} else {
		goto L377
	}
L376:
	;
	v1324 = int32(14592)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1313&int32(65535))), 4, 2))) = uint16(v1324)
	v1328 = v1313 + int32(2)
	goto L378
L377:
	;
	v1328 = v1313
	goto L378
L378:
	;
	goto L380
L379:
	;
	if v1320 != 0 {
		goto L382
	} else {
		goto L383
	}
L380:
	;
	if v1317&v1073 == int32(0) {
		v1341 = v1328
		goto L379
	} else {
		goto L381
	}
L381:
	;
	v1337 = int32(13056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1328&int32(65535))), 4, 2))) = uint16(v1337)
	v1341 = v1328 + int32(2)
	goto L379
L382:
	;
	v1345 = int32(5632)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1341&int32(65535))), 4, 2))) = uint16(v1345)
	v1349 = v1341 + int32(2)
	goto L384
L383:
	;
	v1349 = v1341
	goto L384
L384:
	;
	if v1164 != 0 {
		goto L385
	} else {
		goto L386
	}
L385:
	;
	v1353 = int32(15616)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1349&int32(65535))), 4, 2))) = uint16(v1353)
	v1357 = v1349 + int32(2)
	goto L387
L386:
	;
	v1357 = v1349
	goto L387
L387:
	;
	if v1184 != 0 {
		goto L388
	} else {
		goto L389
	}
L388:
	;
	v1362 = int32(15360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1357&int32(65535))), 4, 2))) = uint16(v1362)
	v1366 = v1357 + int32(2)
	goto L390
L389:
	;
	v1366 = v1357
	goto L390
L390:
	;
	v1369 = base.B2i32(v1027 != int32(0)) & (v1110 & v1224)
	goto L392
L391:
	;
	goto L395
L392:
	;
	if v1369 == int32(0) {
		v1381 = v1366
		goto L391
	} else {
		goto L393
	}
L393:
	;
	v1377 = int32(13568)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1366&int32(65535))), 4, 2))) = uint16(v1377)
	v1381 = v1366 + int32(2)
	goto L391
L394:
	;
	if v1085 != 0 {
		goto L397
	} else {
		goto L398
	}
L395:
	;
	if v1369&v1073 == int32(0) {
		v1394 = v1381
		goto L394
	} else {
		goto L396
	}
L396:
	;
	v1390 = int32(12032)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1381&int32(65535))), 4, 2))) = uint16(v1390)
	v1394 = v1381 + int32(2)
	goto L394
L397:
	;
	v1398 = int32(5324)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1394&int32(65535))), 4, 2))) = uint16(v1398)
	v1402 = v1394 + int32(2)
	goto L399
L398:
	;
	v1402 = v1394
	goto L399
L399:
	;
	if v1114 != 0 {
		goto L400
	} else {
		goto L401
	}
L400:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1402&int32(65535))), 4, 4))) = int32(365695948)
	v1410 = v1402 + int32(4)
	goto L402
L401:
	;
	v1410 = v1402
	goto L402
L402:
	;
	goto L404
L403:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v1425)
	v1427 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if v1427 != 0 {
		goto L301
	} else {
		goto L406
	}
L404:
	;
	v1413 = int32(0)
	if base.B2i32(v1027 != v1413)&v1110 == v1413 {
		v1425 = v1410
		goto L403
	} else {
		goto L405
	}
L405:
	;
	v1421 = int32(2560)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1410&int32(65535))), 4, 2))) = uint16(v1421)
	v1425 = v1410 + int32(2)
	goto L403
L406:
	;
	v1428 = int32(1800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 312, 2))) = uint16(v1428)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 304, 8))) = int64(216739047832617734)
	if v1049 != 0 {
		goto L407
	} else {
		goto L408
	}
L407:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 322, 4))) = int32(151520264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 314, 8))) = int64(722833272295917064)
	v1440 = int32(22)
	goto L409
L408:
	;
	v1440 = int32(10)
	goto L409
L409:
	;
	v1441 = v1440 + (l2 + int32(304))
	v1442 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1441)), 8, 2))) = uint16(v1442)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1441)), 0, 8))) = int64(72903135676662022)
	v1447 = v1440 + int32(10)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))) = uint16(v1447)
	goto L301
L410:
	;
	v1475 = int32(-1)
	goto L412
L411:
	;
	v1475 = int32(0)
	goto L412
L412:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v1475
	v1477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	v1483 = v1477&v1472 | v1473&(v1479^int32(-1))
	if v1483 != 0 {
		goto L413
	} else {
		goto L414
	}
L413:
	;
	base.MemoryCopy(m, v993+v147, v147, v1483)
	goto L415
L414:
	;
	goto L415
L415:
	;
	v1486 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v1487 = v1486 + v993
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v1487)
	goto L296
L416:
	;
	goto L296
L417:
	;
	if v990&int32(2) != 0 {
		goto L420
	} else {
		goto L421
	}
L418:
	;
	v1500 = int32(10)
	if v1491 == int32(0) {
		v1507 = v1500
		goto L417
	} else {
		goto L419
	}
L419:
	;
	v1503 = int32(1800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491)), 8, 2))) = uint16(v1503)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491)), 0, 8))) = int64(216739047832617734)
	v1507 = v1500
	goto L417
L420:
	;
	goto L423
L421:
	;
	v1537 = v1507
	goto L422
L422:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(2))), 0, 2))) = uint16(v1537)
	goto L416
L423:
	;
	if v1491 != 0 {
		goto L426
	} else {
		goto L427
	}
L425:
	;
	if v1491 == int32(0) {
		goto L430
	} else {
		goto L431
	}
L426:
	;
	v1510 = v1491 + v1507
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1510)), 8, 4))) = int32(151520264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1510)), 0, 8))) = int64(722833272295917064)
	goto L428
L427:
	;
	goto L428
L428:
	;
	goto L425
L429:
	;
	v1537 = v1532 + int32(2)
	goto L422
L430:
	;
	v1532 = v1507 + int32(20)
	goto L429
L431:
	;
	goto L432
L432:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491+(v1507+int32(12)))), 0, 8))) = int64(72903135676662022)
	v1528 = v1507 + int32(20)
	v1530 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491+v1528)), 0, 2))) = uint16(v1530)
	v1532 = v1528
	goto L429
L433:
	;
	v1997 = int32(1)
	goto L1
L434:
	;
	goto L433
L435:
	;
	v1568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 348, 1))))
	if v1568&int32(1) != 0 {
		goto L434
	} else {
		goto L436
	}
L436:
	;
	v1571 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 0, 1))))
	v1572 = int32(3)
	v1573 = base.B2i32(v1571 == v1572)
	v1574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 1, 1))))
	v1577 = v1573 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v1574))
	if base.B2i32(base.Ui32(v1572) < base.Ui32(v1574))&v1573 != 0 {
		goto L438
	} else {
		goto L439
	}
L437:
	;
	v1604 = int32(0)
	v1606 = int32(1)
	v1613 = v1606 & v1577
	if v1613 == v1604 {
		v1632 = v1603
		v1635 = v1604
		goto L444
	} else {
		goto L445
	}
L438:
	;
	v1581 = int32(531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v1581)
	goto L441
L439:
	;
	goto L440
L440:
	;
	v1601 = int32(1)
	v1603 = int32(0)
	goto L437
L441:
	;
	v1588 = int32(275)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 2))) = uint16(v1588)
	goto L443
L443:
	;
	v1593 = int32(787)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(8))), 0, 2))) = uint16(v1593)
	v1601 = int32(1)
	v1603 = int32(6)
	goto L437
L444:
	;
	v1638 = int32(1) & (v1606 | base.B2i32(v39 != v1604))
	v1642 = (v1638 | int32(0)) & v1577
	if v1642 == int32(0) {
		v1658 = v1632
		v1660 = v1604
		goto L449
	} else {
		goto L450
	}
L445:
	;
	v1617 = l2 + int32(4)
	v1619 = int32(11456)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617+v1603)), 0, 2))) = uint16(v1619)
	v1622 = v1603 + int32(2)
	if v1601 == int32(0) {
		goto L446
	} else {
		goto L447
	}
L446:
	;
	v1632 = v1622
	v1635 = int32(0)
	goto L444
L447:
	;
	goto L448
L448:
	;
	v1627 = int32(11200)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622+v1617)), 0, 2))) = uint16(v1627)
	v1632 = v1603 + int32(4)
	v1635 = int32(1)
	goto L444
L449:
	;
	v1661 = v1577 & v1638
	v1662 = int32(0)
	v1667 = v1638 & (int32(1) & v1577)
	if v1667 == v1662 {
		v1686 = v1658
		v1689 = v1662
		goto L454
	} else {
		goto L455
	}
L450:
	;
	v1646 = int32(12480)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1632)), 4, 2))) = uint16(v1646)
	v1649 = v1632 + int32(2)
	if v1601 == int32(0) {
		goto L451
	} else {
		goto L452
	}
L451:
	;
	v1658 = v1649
	v1660 = v1604
	goto L449
L452:
	;
	goto L453
L453:
	;
	v1653 = int32(12224)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1649)), 4, 2))) = uint16(v1653)
	v1658 = v1632 + int32(4)
	v1660 = int32(1)
	goto L449
L454:
	;
	v1692 = int32(1) & v1661
	if v1692 == int32(0) {
		v1710 = v1686
		v1712 = v1662
		goto L459
	} else {
		goto L460
	}
L455:
	;
	v1671 = l2 + int32(4)
	v1673 = int32(40704)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671+v1658)), 0, 2))) = uint16(v1673)
	v1676 = v1658 + int32(2)
	if v1601 == int32(0) {
		goto L456
	} else {
		goto L457
	}
L456:
	;
	v1686 = v1676
	v1689 = int32(0)
	goto L454
L457:
	;
	goto L458
L458:
	;
	v1681 = int32(40448)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1676+v1671)), 0, 2))) = uint16(v1681)
	v1686 = v1658 + int32(4)
	v1689 = int32(1)
	goto L454
L459:
	;
	if v1613 != 0 {
		goto L464
	} else {
		goto L465
	}
L460:
	;
	v1696 = l2 + int32(4)
	v1698 = int32(40192)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1696+v1686)), 0, 2))) = uint16(v1698)
	v1701 = v1686 + int32(2)
	if v1601 == int32(0) {
		goto L461
	} else {
		goto L462
	}
L461:
	;
	v1710 = v1701
	v1712 = v1662
	goto L459
L462:
	;
	goto L463
L463:
	;
	v1705 = int32(39936)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701+v1696)), 0, 2))) = uint16(v1705)
	v1710 = v1686 + int32(4)
	v1712 = int32(1)
	goto L459
L464:
	;
	v1715 = int32(43468)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1710)), 4, 2))) = uint16(v1715)
	v1719 = v1710 + int32(2)
	goto L466
L465:
	;
	v1719 = v1710
	goto L466
L466:
	;
	if v1642 != 0 {
		goto L467
	} else {
		goto L468
	}
L467:
	;
	v1721 = int32(43212)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1719)), 4, 2))) = uint16(v1721)
	v1725 = v1719 + int32(2)
	goto L469
L468:
	;
	v1725 = v1719
	goto L469
L469:
	;
	if v1661 != 0 {
		goto L470
	} else {
		goto L471
	}
L470:
	;
	v1727 = int32(43724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1725)), 4, 2))) = uint16(v1727)
	v1731 = v1725 + int32(2)
	goto L472
L471:
	;
	v1731 = v1725
	goto L472
L472:
	;
	if v1660 != 0 {
		goto L473
	} else {
		goto L474
	}
L473:
	;
	v1733 = int32(10176)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1731)), 4, 2))) = uint16(v1733)
	v1737 = v1731 + int32(2)
	goto L475
L474:
	;
	v1737 = v1731
	goto L475
L475:
	;
	if v1635 != 0 {
		goto L476
	} else {
		goto L477
	}
L476:
	;
	v1739 = int32(9152)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1737)), 4, 2))) = uint16(v1739)
	v1743 = v1737 + int32(2)
	goto L478
L477:
	;
	v1743 = v1737
	goto L478
L478:
	;
	if v1642 != 0 {
		goto L479
	} else {
		goto L480
	}
L479:
	;
	v1747 = int32(10432)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1743)), 4, 2))) = uint16(v1747)
	v1751 = v1743 + int32(2)
	goto L481
L480:
	;
	v1751 = v1743
	goto L481
L481:
	;
	v1752 = base.B2i32(v1574 != int32(0)) & v1573
	if v1613 != 0 {
		goto L482
	} else {
		goto L483
	}
L482:
	;
	v1754 = int32(9408)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1751)), 4, 2))) = uint16(v1754)
	v1758 = v1751 + int32(2)
	goto L484
L483:
	;
	v1758 = v1751
	goto L484
L484:
	;
	v1760 = int32(1)
	v1761 = v1760 & v1752
	v1764 = v1761 & v1760
	if v1764 != 0 {
		goto L485
	} else {
		goto L486
	}
L485:
	;
	v1766 = int32(2752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1758)), 4, 2))) = uint16(v1766)
	v1770 = v1758 + int32(2)
	goto L487
L486:
	;
	v1770 = v1758
	goto L487
L487:
	;
	goto L489
L488:
	;
	if v1764 != 0 {
		goto L491
	} else {
		goto L492
	}
L489:
	;
	if v1601&v1761 == int32(0) {
		v1781 = v1770
		goto L488
	} else {
		goto L490
	}
L490:
	;
	v1777 = int32(2496)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1770)), 4, 2))) = uint16(v1777)
	v1781 = v1770 + int32(2)
	goto L488
L491:
	;
	v1785 = int32(2240)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1781&int32(65535))), 4, 2))) = uint16(v1785)
	v1789 = v1781 + int32(2)
	goto L493
L492:
	;
	v1789 = v1781
	goto L493
L493:
	;
	v1793 = (v1638 | int32(0)) & v1752
	v1796 = v1793 & int32(1)
	if v1796 != 0 {
		goto L494
	} else {
		goto L495
	}
L494:
	;
	v1800 = int32(5312)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1789&int32(65535))), 4, 2))) = uint16(v1800)
	v1804 = v1789 + int32(2)
	goto L496
L495:
	;
	v1804 = v1789
	goto L496
L496:
	;
	goto L498
L497:
	;
	if v1796 != 0 {
		goto L500
	} else {
		goto L501
	}
L498:
	;
	if v1793&v1601 == int32(0) {
		v1817 = v1804
		goto L497
	} else {
		goto L499
	}
L499:
	;
	v1813 = int32(5056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1804&int32(65535))), 4, 2))) = uint16(v1813)
	v1817 = v1804 + int32(2)
	goto L497
L500:
	;
	v1821 = int32(4800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1817&int32(65535))), 4, 2))) = uint16(v1821)
	v1825 = v1817 + int32(2)
	goto L502
L501:
	;
	v1825 = v1817
	goto L502
L502:
	;
	if v1667 != 0 {
		goto L503
	} else {
		goto L504
	}
L503:
	;
	v1829 = int32(27392)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1825&int32(65535))), 4, 2))) = uint16(v1829)
	v1833 = v1825 + int32(2)
	goto L505
L504:
	;
	v1833 = v1825
	goto L505
L505:
	;
	if v1689 != 0 {
		goto L506
	} else {
		goto L507
	}
L506:
	;
	v1837 = int32(26368)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1833&int32(65535))), 4, 2))) = uint16(v1837)
	v1841 = v1833 + int32(2)
	goto L508
L507:
	;
	v1841 = v1833
	goto L508
L508:
	;
	v1843 = int32(1)
	v1845 = v1638 & (v1843 & v1752)
	v1848 = v1845 & v1843
	if v1848 != 0 {
		goto L509
	} else {
		goto L510
	}
L509:
	;
	v1852 = int32(14592)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1841&int32(65535))), 4, 2))) = uint16(v1852)
	v1856 = v1841 + int32(2)
	goto L511
L510:
	;
	v1856 = v1841
	goto L511
L511:
	;
	goto L513
L512:
	;
	if v1848 != 0 {
		goto L515
	} else {
		goto L516
	}
L513:
	;
	if v1845&v1601 == int32(0) {
		v1869 = v1856
		goto L512
	} else {
		goto L514
	}
L514:
	;
	v1865 = int32(13056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1856&int32(65535))), 4, 2))) = uint16(v1865)
	v1869 = v1856 + int32(2)
	goto L512
L515:
	;
	v1873 = int32(5632)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1869&int32(65535))), 4, 2))) = uint16(v1873)
	v1877 = v1869 + int32(2)
	goto L517
L516:
	;
	v1877 = v1869
	goto L517
L517:
	;
	if v1692 != 0 {
		goto L518
	} else {
		goto L519
	}
L518:
	;
	v1881 = int32(15616)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1877&int32(65535))), 4, 2))) = uint16(v1881)
	v1885 = v1877 + int32(2)
	goto L520
L519:
	;
	v1885 = v1877
	goto L520
L520:
	;
	if v1712 != 0 {
		goto L521
	} else {
		goto L522
	}
L521:
	;
	v1890 = int32(15360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1885&int32(65535))), 4, 2))) = uint16(v1890)
	v1894 = v1885 + int32(2)
	goto L523
L522:
	;
	v1894 = v1885
	goto L523
L523:
	;
	v1897 = int32(1) & (v1638 & v1752)
	goto L525
L524:
	;
	goto L528
L525:
	;
	if v1897 == int32(0) {
		v1909 = v1894
		goto L524
	} else {
		goto L526
	}
L526:
	;
	v1905 = int32(13568)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1894&int32(65535))), 4, 2))) = uint16(v1905)
	v1909 = v1894 + int32(2)
	goto L524
L527:
	;
	if v1613 != 0 {
		goto L530
	} else {
		goto L531
	}
L528:
	;
	if v1897&v1601 == int32(0) {
		v1922 = v1909
		goto L527
	} else {
		goto L529
	}
L529:
	;
	v1918 = int32(12032)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1909&int32(65535))), 4, 2))) = uint16(v1918)
	v1922 = v1909 + int32(2)
	goto L527
L530:
	;
	v1926 = int32(5324)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1922&int32(65535))), 4, 2))) = uint16(v1926)
	v1930 = v1922 + int32(2)
	goto L532
L531:
	;
	v1930 = v1922
	goto L532
L532:
	;
	if v1642 != 0 {
		goto L533
	} else {
		goto L534
	}
L533:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1930&int32(65535))), 4, 4))) = int32(365695948)
	v1938 = v1930 + int32(4)
	goto L535
L534:
	;
	v1938 = v1930
	goto L535
L535:
	;
	goto L537
L536:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v1953)
	v1955 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if v1955 != 0 {
		goto L434
	} else {
		goto L539
	}
L537:
	;
	if int32(1)&v1638 == int32(0) {
		v1953 = v1938
		goto L536
	} else {
		goto L538
	}
L538:
	;
	v1949 = int32(2560)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1938&int32(65535))), 4, 2))) = uint16(v1949)
	v1953 = v1938 + int32(2)
	goto L536
L539:
	;
	v1956 = int32(1800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 312, 2))) = uint16(v1956)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 304, 8))) = int64(216739047832617734)
	if v1577 != 0 {
		goto L540
	} else {
		goto L541
	}
L540:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 322, 4))) = int32(151520264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 314, 8))) = int64(722833272295917064)
	v1968 = int32(22)
	goto L542
L541:
	;
	v1968 = int32(10)
	goto L542
L542:
	;
	v1969 = v1968 + (l2 + int32(304))
	v1970 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1969)), 8, 2))) = uint16(v1970)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1969)), 0, 8))) = int64(72903135676662022)
	v1975 = v1968 + int32(10)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))) = uint16(v1975)
	goto L434
}
func F_SetDhExternal(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_SetDhExternal_ex(m, l0, int32(29))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F_SetObjectId(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	v1 = l0
	v3 = int32(0)
	if l1 == v3 {
		v8 = int32(1)
		if base.Ui32(v1) < base.Ui32(int32(128)) {
			v60 = v8
		} else {
			v19 = v8
			v20 = v3
			if base.Ui32(int32(16777215)) < base.Ui32(v1) {
				v32 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v1) {
					v32 = int32(3)
				} else {
					if base.Ui32(v1) < base.Ui32(int32(256)) {
						v31 = int32(1)
					} else {
						v31 = int32(2)
					}
					v32 = v31
				}
			}
			if l1 != 0 {
				v34 = v32 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v34)
				v38 = v19
				v39 = v32
				for {
					v42 = int32(255)
					v48 = int32(base.Ui32(v1) >> (uint(v39&v42<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v20)), 0, 1))) = uint8(v48)
					v50 = int32(1)
					v51 = v38 + v50
					v53 = v39 - v50
					if v53&v42 != 0 {
						v38 = v51
						v39 = v53
						continue
					} else {
						break
					}
					break
				}
				v60 = v51
			} else {
				v60 = v32 + int32(1)
			}
		}
	} else {
		v11 = int32(6)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v11)
		v13 = int32(1)
		v15 = l1 + v13
		if base.Ui32(int32(127)) < base.Ui32(v1) {
			v19 = v13
			v20 = v15
			if base.Ui32(int32(16777215)) < base.Ui32(v1) {
				v32 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v1) {
					v32 = int32(3)
				} else {
					if base.Ui32(v1) < base.Ui32(int32(256)) {
						v31 = int32(1)
					} else {
						v31 = int32(2)
					}
					v32 = v31
				}
			}
			if l1 != 0 {
				v34 = v32 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v34)
				v38 = v19
				v39 = v32
				for {
					v42 = int32(255)
					v48 = int32(base.Ui32(v1) >> (uint(v39&v42<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v20)), 0, 1))) = uint8(v48)
					v50 = int32(1)
					v51 = v38 + v50
					v53 = v39 - v50
					if v53&v42 != 0 {
						v38 = v51
						v39 = v53
						continue
					} else {
						break
					}
					break
				}
				v60 = v51
			} else {
				v60 = v32 + int32(1)
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v1)
			v60 = v13
		}
	}
	return v60 + int32(1)
}
func F_ShrinkOutputBuffer(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	if v3 != 0 {
		v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 293, 1))))
		F_wolfSSL_Free(m, v3-v4)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			v8 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 2))) = uint16(v8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = int32(5)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = l0 + int32(268)
			return
		}
	} else {
		v8 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 2))) = uint16(v8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = int32(5)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = l0 + int32(268)
		return
	}
}
func F___stdio_close(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v3 = F___wrap_close(m, v2)
	mBase = m.M
	return v3
}
func F___subtf3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	v7 = m.G0
	v8 = int32(16)
	v9 = v7 - v8
	m.G0 = v9
	F___addtf3(m, v9, l1, l2, l3, l4^int64(-9223372036854775807-1))
	mBase = m.M
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v14
	m.G0 = v9 + v8
	return
}
func F_skip_colon(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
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
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v92 int32
	_ = v92
	v6 = l0 + int32(8)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = v7
	goto L4
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v92
	return int32(1)
L2:
	;
	v92 = int32(-1)
	goto L1
L3:
	;
	v92 = int32(-4)
	goto L1
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32, int32, int32) int32)(m, v12, v6, v9, v13)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	switch v37 {
	case 0:
		goto L16
	default:
		goto L3
	case 5:
		goto L17
	case 14:
		goto L2
	}
L6:
	;
	return int32(0)
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v15
	if v15 <= int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v24) <= base.Ui32(v23) {
		v92 = int32(-3)
		goto L1
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v26) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L2
L12:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v29 + v15
	goto L3
L13:
	;
	goto L14
L14:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v33 = v32 + v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v33
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26<<(uint(int32(2))%32))), 15989504, 4)))
	if v37 == int32(16) {
		v9 = v33
		goto L4
	} else {
		goto L15
	}
L15:
	;
	goto L5
L16:
	;
	v92 = int32(-3)
	goto L1
L17:
	;
	v41 = v33
	goto L18
L18:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32, int32, int32, int32) int32)(m, v44, v6, v41, v45)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L6
	} else {
		goto L21
	}
L19:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74<<(uint(int32(2))%32)+int32(15990016))), 0, 4)))
	v80 = m.T0[v79].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L6
	} else {
		goto L32
	}
L20:
	;
	goto L19
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v47
	if v47 <= int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v54) < base.Ui32(v55) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v58) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v57 = int32(14)
	goto L27
L26:
	;
	v57 = int32(0)
	goto L27
L27:
	;
	v74 = v57
	goto L20
L28:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v61 + v47
	v74 = int32(12)
	goto L20
L29:
	;
	goto L30
L30:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v66 = v65 + v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v66
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58<<(uint(int32(2))%32))), 15989504, 4)))
	if v70 == int32(16) {
		v41 = v66
		goto L18
	} else {
		goto L31
	}
L31:
	;
	v74 = v70
	goto L20
L32:
	;
	return v80
}
func F_sleep(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int64
	_ = v7
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v61 int64
	_ = v61
	var v64 int64
	_ = v64
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v75 int64
	_ = v75
	var v78 int64
	_ = v78
	var v81 int64
	_ = v81
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	v2 = int32(0)
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v7 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8))) = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 8))) = base.I64_extend_i32_u(l0)
	v17 = m.G0
	v19 = v17 - int32(112)
	m.G0 = v19
	v22 = v19 + int32(104)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v7
	v26 = v19 + int32(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(96))), 0, 8))) = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(88))), 0, 8))) = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(72))), 0, 8))) = v7
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 8))) = v7
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	if base.Ui32(int32(999999999)) < base.Ui32(v48) {
	} else {
		v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 8)))
		if v51 < int64(0) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = int32(0)
			F___muloti4(m, v19, v51, v19+int32(20))
			mBase = m.M
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
			v60 = int64(0)
			v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8)))
			v64 = v60 - v61&int64(1)
			if v59|base.B2i32(v64^v61 != v60) != 0 {
			} else {
				if v64 < int64(0) {
				} else {
					v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
					v73 = v71 + base.I64_extend_i32_u(v48)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 8))) = v73
					v75 = int64(0)
					v78 = base.I64_extend_i32_u(base.B2i32(base.Ui64(v73) < base.Ui64(v71))) + v64
					v81 = v75 - v78&int64(1)
					if v81^v78 != v75 {
					} else {
						if v81 < int64(0) {
						} else {
							if v73 == int64(0) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 8))) = int64(1)
							} else {
							}
							v100 = F___wasi_poll_oneoff(m, v19-int32(-64), v19+int32(24), int32(1), v19+int32(60))
							mBase = m.M
							v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 2))))
						}
					}
				}
			}
		}
	}
	m.G0 = v19 + int32(112)
	m.G0 = v5 + int32(16)
	return
}
func F_sql_alloc_error_handler(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v68 int32
	_ = v68
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v7 = m.G1
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(372))), 0, 4)))
	if v10 == int32(0) {
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16248, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4)))
		if v14 == int32(5) {
		} else {
			v17 = int32(1041)
			v20 = F__current_thd(m)
			mBase = m.M
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2516, 4)))
			v22 = int32(1000)
			v25 = base.I32_div_u_s(int32(41), v22)
			v26 = int32(2)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v25<<(uint(v26)%32))), 0, 4)))
			v31 = base.I32_rem_u_s(v17, v22)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v31<<(uint(v26)%32))), 0, 4)))
			v36 = F_mysql_errno_to_sqlstate(m, v17)
			mBase = m.M
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4)))
			if v37 != int32(6) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v17
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v41
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))) = uint8(v43)
				v45 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v45
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 5, 1))) = uint8(v45)
				v52 = F_strmake(m, v13+int32(18), v35, int32(511))
				mBase = m.M
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 688, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 80, 4))) = v45
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4))) = int32(5)
			} else {
			}
		}
	}
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403956, 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 60, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v64
	F__Z15sql_print_errorPKcz(m, int32(8519065), v5)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		return
	} else {
		m.G0 = v5 + int32(16)
		return
	}
}
func F_str_to_datetime_or_date_or_time_body(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v148 int32
	_ = v148
	var v180 int32
	_ = v180
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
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
	var v460 int32
	_ = v460
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v552 int32
	_ = v552
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567, v567__h uint64
	_, _ = v567, v567__h
	var v573, v573__h uint64
	_, _ = v573, v573__h
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602, v602__h uint64
	_, _ = v602, v602__h
	var v603, v603__h uint64
	_, _ = v603, v603__h
	var v605, v605__h uint64
	_, _ = v605, v605__h
	var v608, v608__h uint64
	_, _ = v608, v608__h
	var v609, v609__h uint64
	_, _ = v609, v609__h
	var v610, v610__h uint64
	_, _ = v610, v610__h
	var v614, v614__h uint64
	_, _ = v614, v614__h
	var v615, v615__h uint64
	_, _ = v615, v615__h
	var v617, v617__h uint64
	_, _ = v617, v617__h
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v637, v637__h uint64
	_, _ = v637, v637__h
	var v643, v643__h uint64
	_, _ = v643, v643__h
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v678 int32
	_ = v678
	var v687, v687__h uint64
	_, _ = v687, v687__h
	var v696 int32
	_ = v696
	var v699, v699__h uint64
	_, _ = v699, v699__h
	var v769 int32
	_ = v769
	var v773 int32
	_ = v773
	var v776, v776__h uint64
	_, _ = v776, v776__h
	var v791 int32
	_ = v791
	v10 = int32(0)
	v14, v14__h = 0x0, 0x0
	v29 = m.G0
	v31 = v29 - int32(16)
	m.G0 = v31
	if base.Ui32(int32(11)) < base.Ui32(l1) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v31 + int32(16)
	return v791
L2:
	;
	v769 = int32(0)
	v773 = F_str_to_DDhhmmssff_internal(m, v769, l0, l1, l2, l5, l6, l4, v31+int32(12))
	mBase = m.M
	if v773 == v769 {
		v791 = v769
		goto L1
	} else {
		goto L151
	}
L3:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v229 = int32(0)
	v235 = F_str_to_datetime_or_date_body(m, l0, l1, l2, l3, v229, l4, v31+int32(8), v31+int32(12))
	mBase = m.M
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	switch v236 + int32(2) {
	case 0:
		goto L35
	case 1:
		goto L36
	case 2:
		goto L37
	case 3:
		v791 = v229
		goto L1
	default:
		goto L34
	}
L4:
	;
	if l8 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	if base.Ui32(l1) < base.Ui32((int32(6)-l7)&int32(255)) {
		goto L2
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	if l1 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L7
L9:
	;
	if v180 == int32(0) {
		goto L2
	} else {
		goto L33
	}
L10:
	;
	if l8 == int32(0) {
		goto L2
	} else {
		goto L31
	}
L11:
	;
	v148 = v10
	goto L10
L12:
	;
	goto L13
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v47 = v45 + int32(1)
	if l7 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v57 = l0
	v58 = v10
	v59 = l1
	goto L17
L15:
	;
	goto L16
L16:
	;
	v101 = l0
	v104 = v10
	v105 = l1
	goto L26
L17:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v76 == int32(32) {
		v180 = v58
		goto L9
	} else {
		goto L19
	}
L18:
	;
	v148 = v89
	goto L10
L19:
	;
	if v76 == int32(84) {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v47)), 0, 1))))
	if v82&int32(16) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if v76 != int32(58) {
		goto L3
	} else {
		goto L24
	}
L22:
	;
	v89 = v58
	goto L23
L23:
	;
	v90 = int32(1)
	v93 = v59 - v90
	if v93 != 0 {
		v57 = v57 + v90
		v58 = v89
		v59 = v93
		goto L17
	} else {
		goto L25
	}
L24:
	;
	v89 = v58 + int32(1)
	goto L23
L25:
	;
	goto L18
L26:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	if v122 == int32(32) {
		v180 = v104
		goto L9
	} else {
		goto L28
	}
L27:
	;
	v148 = v135
	goto L10
L28:
	;
	if v122 == int32(84) {
		goto L3
	} else {
		goto L29
	}
L29:
	;
	v127 = int32(1)
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v47)), 0, 1))))
	v135 = v104 + int32(base.Ui32(v130)>>(uint(int32(4))%32))&v127
	v137 = v105 - v127
	if v137 != 0 {
		v101 = v101 + v127
		v104 = v135
		v105 = v137
		goto L26
	} else {
		goto L30
	}
L30:
	;
	goto L27
L31:
	;
	if v148 == int32(0) {
		goto L3
	} else {
		goto L32
	}
L32:
	;
	goto L2
L33:
	;
	goto L3
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v228
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 8))) = int64(0)
	goto L2
L35:
	;
	if l8 == int32(0) {
		goto L34
	} else {
		goto L121
	}
L36:
	;
	v383 = int32(1)
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	if base.Ui32(int32(3)) < base.Ui32(v384) {
		v791 = v383
		goto L1
	} else {
		goto L79
	}
L37:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	if base.Ui32(v239) <= base.Ui32(l0) {
		v791 = v229
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v241 = int32(0)
	if l0 != v239-int32(1) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v382 = int32(0)
	if v365 != 0 {
		v791 = v382
		goto L1
	} else {
		goto L77
	}
L40:
	;
	v248 = v239 - l0
	v260 = l0
	v261 = v241
	v262 = v241
	v263 = v241
	v264 = v241
	v265 = v248 & int32(-2)
	goto L43
L41:
	;
	v322 = l0
	v323 = v241
	v324 = v241
	v325 = v241
	v326 = v241
	goto L42
L42:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))))
	if v345 == int32(84) {
		goto L71
	} else {
		goto L72
	}
L43:
	;
	v282 = v262 + int32(1)
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 1))))
	v285 = base.B2i32(v283 == int32(84))
	if v283 == int32(84) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v248&int32(1) == int32(0) {
		v362 = v308
		v365 = v296
		goto L39
	} else {
		goto L70
	}
L45:
	;
	v286 = v282
	goto L47
L46:
	;
	v286 = v262
	goto L47
L47:
	;
	v287 = int32(1)
	v288 = v286 + v287
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+v287)), 0, 1))))
	v293 = base.B2i32(v291 == int32(84))
	if v291 == int32(84) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v294 = v288
	goto L50
L49:
	;
	v294 = v286
	goto L50
L50:
	;
	if v283 == int32(84) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v295 = v282
	goto L53
L52:
	;
	v295 = v264
	goto L53
L53:
	;
	if v291 == int32(84) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v296 = v288
	goto L56
L55:
	;
	v296 = v295
	goto L56
L56:
	;
	v298 = v263 + int32(1)
	v300 = base.B2i32(v283 == int32(58))
	if v283 == int32(58) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v301 = v298
	goto L59
L58:
	;
	v301 = v263
	goto L59
L59:
	;
	v303 = v301 + int32(1)
	v305 = base.B2i32(v291 == int32(58))
	if v291 == int32(58) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v306 = v303
	goto L62
L61:
	;
	v306 = v301
	goto L62
L62:
	;
	if v283 == int32(58) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v307 = v298
	goto L65
L64:
	;
	v307 = v261
	goto L65
L65:
	;
	if v291 == int32(58) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v308 = v303
	goto L68
L67:
	;
	v308 = v307
	goto L68
L68:
	;
	v309 = int32(2)
	v310 = v260 + v309
	v312 = v265 - v309
	if v312 != 0 {
		v260 = v310
		v261 = v308
		v262 = v294
		v263 = v306
		v264 = v296
		v265 = v312
		goto L43
	} else {
		goto L69
	}
L69:
	;
	goto L44
L70:
	;
	v322 = v310
	v323 = v308
	v324 = v294
	v325 = v306
	v326 = v296
	goto L42
L71:
	;
	v348 = v324 + int32(1)
	goto L73
L72:
	;
	v348 = v326
	goto L73
L73:
	;
	if v345 == int32(58) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v353 = v325 + int32(1)
	goto L76
L75:
	;
	v353 = v323
	goto L76
L76:
	;
	v362 = v353
	v365 = v348
	goto L39
L77:
	;
	if v362 != 0 {
		goto L34
	} else {
		goto L78
	}
L78:
	;
	v791 = v382
	goto L1
L79:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	if base.Ui32(v387) <= base.Ui32(l0) {
		v791 = v383
		goto L1
	} else {
		goto L80
	}
L80:
	;
	v389 = int32(0)
	if l0 != v387-int32(1) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v530 = int32(1)
	if v513 != 0 {
		v791 = v530
		goto L1
	} else {
		goto L119
	}
L82:
	;
	v396 = v387 - l0
	v408 = l0
	v409 = v389
	v410 = v389
	v411 = v389
	v412 = v389
	v413 = v396 & int32(-2)
	goto L85
L83:
	;
	v470 = l0
	v471 = v389
	v472 = v389
	v473 = v389
	v474 = v389
	goto L84
L84:
	;
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 1))))
	if v493 == int32(84) {
		goto L113
	} else {
		goto L114
	}
L85:
	;
	v430 = v410 + int32(1)
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
	v433 = base.B2i32(v431 == int32(84))
	if v431 == int32(84) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if v396&int32(1) == int32(0) {
		v510 = v456
		v513 = v444
		goto L81
	} else {
		goto L112
	}
L87:
	;
	v434 = v430
	goto L89
L88:
	;
	v434 = v410
	goto L89
L89:
	;
	v435 = int32(1)
	v436 = v434 + v435
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+v435)), 0, 1))))
	v441 = base.B2i32(v439 == int32(84))
	if v439 == int32(84) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v442 = v436
	goto L92
L91:
	;
	v442 = v434
	goto L92
L92:
	;
	if v431 == int32(84) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v443 = v430
	goto L95
L94:
	;
	v443 = v412
	goto L95
L95:
	;
	if v439 == int32(84) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v444 = v436
	goto L98
L97:
	;
	v444 = v443
	goto L98
L98:
	;
	v446 = v411 + int32(1)
	v448 = base.B2i32(v431 == int32(58))
	if v431 == int32(58) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v449 = v446
	goto L101
L100:
	;
	v449 = v411
	goto L101
L101:
	;
	v451 = v449 + int32(1)
	v453 = base.B2i32(v439 == int32(58))
	if v439 == int32(58) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v454 = v451
	goto L104
L103:
	;
	v454 = v449
	goto L104
L104:
	;
	if v431 == int32(58) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v455 = v446
	goto L107
L106:
	;
	v455 = v409
	goto L107
L107:
	;
	if v439 == int32(58) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v456 = v451
	goto L110
L109:
	;
	v456 = v455
	goto L110
L110:
	;
	v457 = int32(2)
	v458 = v408 + v457
	v460 = v413 - v457
	if v460 != 0 {
		v408 = v458
		v409 = v456
		v410 = v442
		v411 = v454
		v412 = v444
		v413 = v460
		goto L85
	} else {
		goto L111
	}
L111:
	;
	goto L86
L112:
	;
	v470 = v458
	v471 = v456
	v472 = v442
	v473 = v454
	v474 = v444
	goto L84
L113:
	;
	v496 = v472 + int32(1)
	goto L115
L114:
	;
	v496 = v474
	goto L115
L115:
	;
	if v493 == int32(58) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v501 = v473 + int32(1)
	goto L118
L117:
	;
	v501 = v471
	goto L118
L118:
	;
	v510 = v501
	v513 = v496
	goto L81
L119:
	;
	if v510 != 0 {
		goto L34
	} else {
		goto L120
	}
L120:
	;
	v791 = v530
	goto L1
L121:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	if base.Ui32(v533) < base.Ui32(l0+l1) {
		goto L34
	} else {
		goto L122
	}
L122:
	;
	if base.Ui32(v533) <= base.Ui32(l0) {
		v791 = int32(1)
		goto L1
	} else {
		goto L123
	}
L123:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v540 = int32(1)
	v541 = v539 + v540
	if l0 == v533-v540 {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	v696 = int32(1)
	v699, v699__h = base.Simd_p_fx747(m, v687, v687__h, 0x0, 0x0)
	if base.Simd_p_i32x4_extract_lane(v699, v699__h, int32(2))&v696 != 0 {
		goto L34
	} else {
		goto L148
	}
L125:
	;
	v654 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 0, 1))))
	v656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541+v654)), 0, 1))))
	if v656&int32(16) != 0 {
		goto L145
	} else {
		goto L146
	}
L126:
	;
	v545 = int32(0)
	v631 = l0
	v633 = v545
	v634 = v545
	v637, v637__h = v14, v14__h
	v643, v643__h = v14, v14__h
	goto L125
L127:
	;
	goto L128
L128:
	;
	v547 = v533 - l0
	v552 = int32(0)
	v561 = l0
	v562 = v547 & int32(-2)
	v563 = v552
	v564 = v552
	v567, v567__h = v14, v14__h
	v573, v573__h = v14, v14__h
	goto L129
L129:
	;
	v583 = v563 + int32(1)
	v584 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 1))))
	v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541+v584)), 0, 1))))
	v588 = v586 & int32(16)
	if v588 != 0 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	if v547&int32(1) == int32(0) {
		v678 = v601
		v687, v687__h = v617, v617__h
		goto L124
	} else {
		goto L144
	}
L131:
	;
	v589 = v583
	goto L133
L132:
	;
	v589 = v563
	goto L133
L133:
	;
	v590 = int32(1)
	v591 = v589 + v590
	v594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561+v590)), 0, 1))))
	v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541+v594)), 0, 1))))
	v598 = v596 & int32(16)
	if v598 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v599 = v591
	goto L136
L135:
	;
	v599 = v589
	goto L136
L136:
	;
	if v588 != 0 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v600 = v583
	goto L139
L138:
	;
	v600 = v564
	goto L139
L139:
	;
	if v598 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v601 = v591
	goto L142
L141:
	;
	v601 = v600
	goto L142
L142:
	;
	v602, v602__h = 0x100000001, 0x100000001
	v605, v605__h = 0x543a, 0x0
	v615, v615__h, v617, v617__h = base.Simd_p_fx748(m, v584, v594, v567, v567__h, v602, v602__h, v605, v605__h, v573, v573__h)
	v618 = int32(2)
	v619 = v561 + v618
	v621 = v562 - v618
	if v621 != 0 {
		v561 = v619
		v562 = v621
		v563 = v599
		v564 = v601
		v567, v567__h = v615, v615__h
		v573, v573__h = v617, v617__h
		goto L129
	} else {
		goto L143
	}
L143:
	;
	goto L130
L144:
	;
	v631 = v619
	v633 = v599
	v634 = v601
	v637, v637__h = v615, v615__h
	v643, v643__h = v617, v617__h
	goto L125
L145:
	;
	v659 = v633 + int32(1)
	goto L147
L146:
	;
	v659 = v634
	goto L147
L147:
	;
	v678 = v659
	v687, v687__h = base.Simd_p_fx749(m, v654, v637, v637__h, 0x100000001, 0x100000001, v643, v643__h, 0x543a, 0x0)
	goto L124
L148:
	;
	if base.Simd_p_i32x4_extract_lane(v699, v699__h, int32(0))&int32(1) != 0 {
		goto L34
	} else {
		goto L149
	}
L149:
	;
	if v678 == int32(0) {
		v791 = v696
		goto L1
	} else {
		goto L150
	}
L150:
	;
	goto L34
L151:
	;
	v776, v776__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l2, int32(16), v776, v776__h)
	base.Simd_p_v128_store(m, l2, int32(0), v776, v776__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(-1)
	v791 = int32(1)
	goto L1
}
func F_strchr(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	v7 = l1 & int32(255)
	if v7 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	if v126 == l1&int32(255) {
		goto L38
	} else {
		goto L39
	}
L2:
	;
	v124 = v116
	goto L1
L3:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v65 = int32(-2139062144)
	if (int32(16843008)-v62|v62)&v65 != v65 {
		v94 = v58
		goto L28
	} else {
		goto L29
	}
L4:
	;
	v21 = l0 + int32(1)
	if v21&int32(3) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	if l0&int32(3) == int32(0) {
		v58 = l0
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v18 = F_strlen(m, l0)
	mBase = m.M
	v124 = v18 + l0
	goto L1
L8:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v12 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v124 = l0
	goto L1
L10:
	;
	goto L11
L11:
	;
	if v12 != l1&int32(255) {
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v124 = l0
	goto L1
L13:
	;
	v58 = v21
	goto L3
L14:
	;
	goto L15
L15:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	if v26 == int32(0) {
		v116 = v21
		goto L2
	} else {
		goto L16
	}
L16:
	;
	if v26 == l1&int32(255) {
		v116 = v21
		goto L2
	} else {
		goto L17
	}
L17:
	;
	v33 = l0 + int32(2)
	if v33&int32(3) == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v58 = v33
	goto L3
L19:
	;
	goto L20
L20:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v38 == int32(0) {
		v116 = v33
		goto L2
	} else {
		goto L21
	}
L21:
	;
	if v38 == l1&int32(255) {
		v116 = v33
		goto L2
	} else {
		goto L22
	}
L22:
	;
	v44 = int32(3)
	v45 = l0 + v44
	if v45&v44 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v58 = v45
	goto L3
L24:
	;
	goto L25
L25:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	if v50 == int32(0) {
		v116 = v45
		goto L2
	} else {
		goto L26
	}
L26:
	;
	if v50 == l1&int32(255) {
		v116 = v45
		goto L2
	} else {
		goto L27
	}
L27:
	;
	v58 = l0 + int32(4)
	goto L3
L28:
	;
	v103 = v94 - int32(1)
	goto L34
L29:
	;
	v71 = v58
	v73 = v62
	goto L30
L30:
	;
	v77 = v73 ^ v7*int32(16843009)
	v80 = int32(-2139062144)
	if (int32(16843008)-v77|v77)&v80 != v80 {
		v94 = v71
		goto L28
	} else {
		goto L32
	}
L31:
	;
	v94 = v86
	goto L28
L32:
	;
	v86 = v71 + int32(4)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v90 = int32(-2139062144)
	if (int32(16843008)-v87|v87)&v90 == v90 {
		v71 = v86
		v73 = v87
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v107 = v103 + int32(1)
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))))
	if v108 == int32(0) {
		v116 = v107
		goto L2
	} else {
		goto L36
	}
L35:
	;
	v116 = v107
	goto L2
L36:
	;
	if v108 != l1&int32(255) {
		v103 = v107
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v130 = v124
	goto L40
L39:
	;
	v130 = int32(0)
	goto L40
L40:
	;
	return v130
}
func F_strend(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	v2 = F_strlen(m, l0)
	return v2 + l0
}
func F_strmov_overlapp(m *base.Module, l0 int32, l1 int32) {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = F_strlen(m, l1)
	v6 = v4 + int32(1)
	if v6 != 0 {
		base.MemoryCopy(m, l0, l1, v6)
	} else {
	}
	return
}
func F_strstr(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v245 int64
	_ = v245
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v277 int32
	_ = v277
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v311 int32
	_ = v311
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v499 int32
	_ = v499
	var v507 int32
	_ = v507
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v677 int32
	_ = v677
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v716 int32
	_ = v716
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v744 int32
	_ = v744
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v777 int32
	_ = v777
	var v796 int32
	_ = v796
	v3 = int32(0)
	v18 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v20 = v18 & int32(255)
	if v20 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return l0
L2:
	;
	goto L3
L3:
	;
	v24 = F___strchrnul(m, l0, v18)
	mBase = m.M
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v26 == v18&int32(255) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return v796
L5:
	;
	if v30 == int32(0) {
		v796 = v3
		goto L4
	} else {
		goto L9
	}
L6:
	;
	v30 = v24
	goto L8
L7:
	;
	v30 = int32(0)
	goto L8
L8:
	;
	goto L5
L9:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v33 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return v30
L11:
	;
	goto L12
L12:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1, 1))))
	if v37 == int32(0) {
		v796 = v3
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	if v40 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v44 = int32(8)
	v46 = v43<<(uint(v44)%32) | v37
	v49 = v20<<(uint(v44)%32) | v33
	if v46 == v49 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 1))))
	if v88 == int32(0) {
		v796 = v3
		goto L4
	} else {
		goto L28
	}
L17:
	;
	return v30
L18:
	;
	goto L19
L19:
	;
	v52 = v30
	v53 = v46
	goto L20
L20:
	;
	v72 = v52 + int32(1)
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(2))), 0, 1))))
	if v73 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v73&int32(255) != 0 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	goto L21
L23:
	;
	v80 = v53<<(uint(int32(8))%32)&int32(65280) | v73
	if v80 != v49 {
		v52 = v72
		v53 = v80
		goto L20
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v86 = v72
	goto L27
L26:
	;
	v86 = int32(0)
	goto L27
L27:
	;
	return v86
L28:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	if v91 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v94 = int32(8)
	v96 = int32(16)
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v100 = int32(24)
	v102 = v88<<(uint(v94)%32) | v37<<(uint(v96)%32) | v99<<(uint(v100)%32)
	v110 = v33<<(uint(v96)%32) | v20<<(uint(v100)%32) | v40<<(uint(v94)%32)
	if v102 == v110 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 3, 1))))
	if v146 == int32(0) {
		v796 = v3
		goto L4
	} else {
		goto L43
	}
L32:
	;
	return v30
L33:
	;
	goto L34
L34:
	;
	v113 = v30
	v114 = v102
	goto L35
L35:
	;
	v131 = v113 + int32(1)
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(3))), 0, 1))))
	if v134 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v134 != 0 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	goto L36
L38:
	;
	v139 = (v114 | v134) << (uint(int32(8)) % 32)
	if v139 != v110 {
		v113 = v131
		v114 = v139
		goto L35
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v144 = v131
	goto L42
L41:
	;
	v144 = int32(0)
	goto L42
L42:
	;
	return v144
L43:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	if v149 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v153 = v30 + int32(3)
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 3, 1))))
	v155 = int32(0)
	v156 = base.B2i32(v154 != v155)
	if v154 == v155 {
		v219 = v153
		v220 = v156
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L46
L46:
	;
	v239 = m.G0
	v241 = v239 - int32(1056)
	m.G0 = v241
	v245 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(1048))), 0, 8))) = v245
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(1040))), 0, 8))) = v245
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 1032, 8))) = v245
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 1024, 8))) = v245
	v255 = int32(-1)
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v256 != 0 {
		goto L60
	} else {
		goto L61
	}
L47:
	;
	if v220 != 0 {
		goto L54
	} else {
		goto L55
	}
L48:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1, 1))))
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v163 = int32(24)
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 1))))
	v167 = int32(8)
	v170 = v159<<(uint(int32(16))%32) | v162<<(uint(v163)%32) | v166<<(uint(v167)%32) | v154
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v174 = int32(65280)
	v186 = v171<<(uint(v163)%32) | v171&v174<<(uint(v167)%32) | (int32(base.Ui32(v171)>>(uint(v167)%32))&v174 | int32(base.Ui32(v171)>>(uint(v163)%32)))
	if v170 == v186 {
		v219 = v153
		v220 = v156
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v190 = v170
	v191 = v153
	goto L50
L50:
	;
	v206 = v191 + int32(1)
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))))
	v208 = int32(0)
	v209 = base.B2i32(v207 != v208)
	if v207 == v208 {
		v219 = v206
		v220 = v209
		goto L47
	} else {
		goto L52
	}
L51:
	;
	v219 = v206
	v220 = v209
	goto L47
L52:
	;
	v214 = v190<<(uint(int32(8))%32) | v207
	if v214 != v186 {
		v190 = v214
		v191 = v206
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v236 = v219 - int32(3)
	goto L56
L55:
	;
	v236 = int32(0)
	goto L56
L56:
	;
	return v236
L57:
	;
	m.G0 = v241 + int32(1056)
	v796 = v777
	goto L4
L58:
	;
	v432 = int32(1)
	v436 = base.B2i32(base.Ui32(v419+v432) < base.Ui32(v416+v432))
	if base.Ui32(v419+v432) < base.Ui32(v416+v432) {
		goto L95
	} else {
		goto L96
	}
L59:
	;
	v325 = int32(1)
	v328 = int32(0)
	v330 = v325
	v331 = v325
	v332 = v255
	v338 = v325
	goto L68
L60:
	;
	v259 = int32(0)
	v261 = v256
	goto L63
L61:
	;
	v311 = v3
	goto L62
L62:
	;
	v321 = int32(1)
	v416 = int32(-1)
	v419 = v255
	v420 = v321
	v422 = v311
	v425 = v321
	goto L58
L63:
	;
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+v30)), 0, 1))))
	if v277 == int32(0) {
		v777 = v3
		goto L57
	} else {
		goto L65
	}
L64:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v286) {
		goto L59
	} else {
		goto L67
	}
L65:
	;
	v285 = int32(1)
	v286 = v259 + v285
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v261&int32(255)<<(uint(int32(2))%32))), 0, 4))) = v286
	v294 = v241 + int32(1024) + int32(base.Ui32(v261)>>(uint(int32(3))%32))&int32(28)
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4))) = v295 | v285<<(uint(v261)%32)
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+(l1+int32(1)))), 0, 1))))
	if v301 != 0 {
		v259 = v286
		v261 = v301
		goto L63
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	v311 = v286
	goto L62
L68:
	;
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+l1+v330)), 0, 1))))
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331+l1)), 0, 1))))
	if v347 == v349 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	v371 = int32(1)
	v374 = int32(0)
	v375 = int32(-1)
	v376 = v371
	v377 = v371
	v379 = v371
	goto L81
L70:
	;
	v367 = v366 + v363
	if base.Ui32(v367) < base.Ui32(v286) {
		v328 = v363
		v330 = v366
		v331 = v367
		v332 = v364
		v338 = v365
		goto L68
	} else {
		goto L80
	}
L71:
	;
	if v330 == v338 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	goto L73
L73:
	;
	if base.Ui32(v349) < base.Ui32(v347) {
		goto L77
	} else {
		goto L78
	}
L74:
	;
	v363 = v328 + v338
	v364 = v332
	v365 = v338
	v366 = int32(1)
	goto L70
L75:
	;
	goto L76
L76:
	;
	v363 = v328
	v364 = v332
	v365 = v338
	v366 = v330 + int32(1)
	goto L70
L77:
	;
	v363 = v331
	v364 = v332
	v365 = v331 - v332
	v366 = int32(1)
	goto L70
L78:
	;
	goto L79
L79:
	;
	v359 = int32(1)
	v363 = v328 + v359
	v364 = v328
	v365 = v359
	v366 = v359
	goto L70
L80:
	;
	goto L69
L81:
	;
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375+l1+v376)), 0, 1))))
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377+l1)), 0, 1))))
	if v393 == v395 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	v416 = v410
	v419 = v364
	v420 = v411
	v422 = v286
	v425 = v365
	goto L58
L83:
	;
	v413 = v412 + v409
	if base.Ui32(v413) < base.Ui32(v286) {
		v374 = v409
		v375 = v410
		v376 = v412
		v377 = v413
		v379 = v411
		goto L81
	} else {
		goto L93
	}
L84:
	;
	if v376 == v379 {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	goto L86
L86:
	;
	if base.Ui32(v393) < base.Ui32(v395) {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	v409 = v374 + v379
	v410 = v375
	v411 = v379
	v412 = int32(1)
	goto L83
L88:
	;
	goto L89
L89:
	;
	v409 = v374
	v410 = v375
	v411 = v379
	v412 = v376 + int32(1)
	goto L83
L90:
	;
	v409 = v377
	v410 = v375
	v411 = v377 - v375
	v412 = int32(1)
	goto L83
L91:
	;
	goto L92
L92:
	;
	v405 = int32(1)
	v409 = v374 + v405
	v410 = v374
	v411 = v405
	v412 = v405
	goto L83
L93:
	;
	goto L82
L94:
	;
	v481 = int32(1)
	v486 = v422 | int32(63)
	v488 = v30
	v490 = int32(0)
	v499 = v30
	goto L116
L95:
	;
	v437 = v420
	goto L97
L96:
	;
	v437 = v425
	goto L97
L97:
	;
	if base.Ui32(v419+v432) < base.Ui32(v416+v432) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v439 = v416
	goto L100
L99:
	;
	v439 = v419
	goto L100
L100:
	;
	v441 = v439 + int32(1)
	v442 = int32(0)
	if v441 == v442 {
		v466 = v442
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v466 != 0 {
		goto L110
	} else {
		goto L111
	}
L102:
	;
	goto L101
L103:
	;
	v447 = l1
	v448 = l1 + v437
	v449 = v441
	goto L104
L104:
	;
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))))
	v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 1))))
	if v453 == v454 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v466 = v453 - v454
	goto L102
L106:
	;
	v456 = int32(1)
	v461 = v449 - v456
	if v461 != 0 {
		v447 = v447 + v456
		v448 = v448 + v456
		v449 = v461
		goto L104
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	goto L105
L109:
	;
	v466 = v442
	goto L102
L110:
	;
	v471 = v422 + (v439 ^ int32(-1))
	if base.Ui32(v471) < base.Ui32(v439) {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	goto L112
L112:
	;
	v479 = v437
	v480 = v422 - v437
	goto L94
L113:
	;
	v473 = v439
	goto L115
L114:
	;
	v473 = v471
	goto L115
L115:
	;
	v479 = v473 + int32(1)
	v480 = int32(0)
	goto L94
L116:
	;
	if base.Ui32(v422) <= base.Ui32(v499-v488) {
		v664 = v499
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v665 = int32(0)
	v668 = v488 + v422
	v669 = int32(1)
	v671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668-v669)), 0, 1))))
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(1024)+int32(base.Ui32(v671)>>(uint(int32(3))%32))&int32(28))), 0, 4)))
	if int32(base.Ui32(v677)>>(uint(v671)%32))&v669 == v665 {
		v488 = v668
		v490 = v665
		v499 = v664
		goto L116
	} else {
		goto L159
	}
L119:
	;
	v507 = int32(0)
	if v499&int32(3) == v507 {
		goto L124
	} else {
		goto L125
	}
L120:
	;
	if v655 != 0 {
		goto L154
	} else {
		goto L155
	}
L121:
	;
	v655 = int32(0)
	goto L120
L122:
	;
	v633 = v625
	v634 = v626
	goto L148
L123:
	;
	if v580 == int32(0) {
		goto L121
	} else {
		goto L139
	}
L124:
	;
	v578 = v499
	v579 = v486
	v580 = base.B2i32(v486 != v507)
	goto L123
L125:
	;
	if v486 == int32(0) {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v520 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 1))))
	if v520 == int32(0) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v625 = v499
	v626 = v486
	goto L122
L128:
	;
	goto L129
L129:
	;
	v524 = int32(1)
	v525 = v486 - v524
	v526 = int32(0)
	v527 = base.B2i32(v525 != v526)
	v529 = v499 + v524
	if v529&int32(3) == v526 {
		v578 = v529
		v579 = v525
		v580 = v527
		goto L123
	} else {
		goto L130
	}
L130:
	;
	if v525 == int32(0) {
		v578 = v529
		v579 = v525
		v580 = v527
		goto L123
	} else {
		goto L131
	}
L131:
	;
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 1))))
	if v536 == int32(0) {
		v625 = v529
		v626 = v525
		goto L122
	} else {
		goto L132
	}
L132:
	;
	v540 = int32(2)
	v541 = v486 - v540
	v542 = int32(0)
	v543 = base.B2i32(v541 != v542)
	v545 = v499 + v540
	if v545&int32(3) == v542 {
		v578 = v545
		v579 = v541
		v580 = v543
		goto L123
	} else {
		goto L133
	}
L133:
	;
	if v541 == int32(0) {
		v578 = v545
		v579 = v541
		v580 = v543
		goto L123
	} else {
		goto L134
	}
L134:
	;
	v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 1))))
	if v552 == int32(0) {
		v625 = v545
		v626 = v541
		goto L122
	} else {
		goto L135
	}
L135:
	;
	v556 = int32(3)
	v557 = v486 - v556
	v558 = int32(0)
	v559 = base.B2i32(v557 != v558)
	v561 = v499 + v556
	if v561&v556 == v558 {
		v578 = v561
		v579 = v557
		v580 = v559
		goto L123
	} else {
		goto L136
	}
L136:
	;
	if v557 == int32(0) {
		v578 = v561
		v579 = v557
		v580 = v559
		goto L123
	} else {
		goto L137
	}
L137:
	;
	v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 1))))
	if v568 == int32(0) {
		v625 = v561
		v626 = v557
		goto L122
	} else {
		goto L138
	}
L138:
	;
	v572 = int32(4)
	v575 = v486 - v572
	v578 = v499 + v572
	v579 = v575
	v580 = base.B2i32(v575 != int32(0))
	goto L123
L139:
	;
	v583 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 1))))
	if v583 == int32(0) {
		v617 = v578
		v618 = v579
		goto L140
	} else {
		goto L141
	}
L140:
	;
	if v618 == int32(0) {
		goto L121
	} else {
		goto L147
	}
L141:
	;
	if base.Ui32(v579) < base.Ui32(int32(4)) {
		v617 = v578
		v618 = v579
		goto L140
	} else {
		goto L142
	}
L142:
	;
	v596 = v578
	v597 = v579
	goto L143
L143:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 4)))
	v601 = v600 ^ int32(0)
	v604 = int32(-2139062144)
	if (int32(16843008)-v601|v601)&v604 != v604 {
		v625 = v596
		v626 = v597
		goto L122
	} else {
		goto L145
	}
L144:
	;
	v617 = v609
	v618 = v611
	goto L140
L145:
	;
	v608 = int32(4)
	v609 = v596 + v608
	v611 = v597 - v608
	if base.Ui32(int32(3)) < base.Ui32(v611) {
		v596 = v609
		v597 = v611
		goto L143
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	v625 = v617
	v626 = v618
	goto L122
L148:
	;
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 1))))
	if int32(0) == v636 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	goto L121
L150:
	;
	v655 = v633
	goto L120
L151:
	;
	goto L152
L152:
	;
	v638 = int32(1)
	v641 = v634 - v638
	if v641 != 0 {
		v633 = v633 + v638
		v634 = v641
		goto L148
	} else {
		goto L153
	}
L153:
	;
	goto L149
L154:
	;
	v657 = v655
	goto L156
L155:
	;
	v657 = v486 + v499
	goto L156
L156:
	;
	if v655 == int32(0) {
		v664 = v657
		goto L118
	} else {
		goto L157
	}
L157:
	;
	if base.Ui32(v655-v488) < base.Ui32(v422) {
		v777 = v507
		goto L57
	} else {
		goto L158
	}
L158:
	;
	v664 = v657
	goto L118
L159:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v671<<(uint(int32(2))%32))), 0, 4)))
	if v686 != v422 {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v688 = v422 - v686
	if base.Ui32(v490) < base.Ui32(v688) {
		goto L163
	} else {
		goto L164
	}
L161:
	;
	goto L162
L162:
	;
	if base.Ui32(v490) < base.Ui32(v441) {
		goto L167
	} else {
		goto L168
	}
L163:
	;
	v690 = v688
	goto L165
L164:
	;
	v690 = v490
	goto L165
L165:
	;
	v488 = v488 + v690
	v490 = int32(0)
	v499 = v664
	goto L116
L166:
	;
	v488 = v701 + (v481 - v441)
	v490 = int32(0)
	v499 = v664
	goto L116
L167:
	;
	v694 = v441
	goto L169
L168:
	;
	v694 = v490
	goto L169
L169:
	;
	v696 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v694)), 0, 1))))
	if v696 != 0 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v699 = v696
	v701 = v488 + v694
	v702 = v694 + (l1 + v481)
	goto L173
L171:
	;
	goto L172
L172:
	;
	v744 = v439
	goto L177
L173:
	;
	v716 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 0, 1))))
	if v716 != v699&int32(255) {
		goto L166
	} else {
		goto L175
	}
L174:
	;
	goto L172
L175:
	;
	v720 = int32(1)
	v722 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 1))))
	if v722 != 0 {
		v699 = v722
		v701 = v701 + v720
		v702 = v702 + v720
		goto L173
	} else {
		goto L176
	}
L176:
	;
	goto L174
L177:
	;
	if base.Ui32(v744+int32(1)) <= base.Ui32(v490) {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	v488 = v488 + v479
	v490 = v480
	v499 = v664
	goto L116
L179:
	;
	v777 = v488
	goto L57
L180:
	;
	goto L181
L181:
	;
	v766 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744+l1)), 0, 1))))
	v767 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488+v744)), 0, 1))))
	if v766 == v767 {
		v744 = v744 - int32(1)
		goto L177
	} else {
		goto L182
	}
L182:
	;
	goto L178
}
