package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v15 int32
	_ = v15
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v275 int64
	_ = v275
	var v280 int32
	_ = v280
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v327 int64
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v348 int64
	_ = v348
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v362 int64
	_ = v362
	var v363 int64
	_ = v363
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int64
	_ = v378
	var v379 int64
	_ = v379
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v389 int64
	_ = v389
	var v390 int64
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v423 int64
	_ = v423
	var v424 int64
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v443 int32
	_ = v443
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v467 int32
	_ = v467
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v480 int32
	_ = v480
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v491 int64
	_ = v491
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v505 int64
	_ = v505
	var v506 int64
	_ = v506
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v521 int64
	_ = v521
	var v522 int64
	_ = v522
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v532 int64
	_ = v532
	var v533 int64
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v540 int32
	_ = v540
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v566 int64
	_ = v566
	var v567 int64
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int64
	_ = v615
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v637 int32
	_ = v637
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v690 int32
	_ = v690
	var v699 int32
	_ = v699
	v4 = l3
	v5 = l4
	v6 = l5
	v7 = l6
	v8 = int32(0)
	if v5 == v8 {
		v30 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v6 == int32(0) {
		v48 = v8
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v15 != 0 {
		v30 = int32(1)
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4))))
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	if v17 == v18+base.I64_extend_i32_s(v19-v20) {
		v30 = int32(0)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 1))))
	v30 = base.B2i32(v25&int32(10) != int32(0))
	goto L1
L5:
	;
	return v699
L6:
	;
	if v5 != 0 {
		goto L210
	} else {
		goto L211
	}
L7:
	;
	v637 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1224, 1))) = uint8(v637)
	v650 = v637
	goto L6
L8:
	;
	if v5 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L9:
	;
	if v48|v30 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4)))
	if v34 != 0 {
		v56 = int32(1)
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v35 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 528, 4))))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 272, 8)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 304, 4)))
	if v35 == v36+base.I64_extend_i32_s(v37-v38) {
		v48 = v8
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 500, 1))))
	v48 = base.B2i32(v43&int32(10) != int32(0))
	goto L9
L13:
	;
	v56 = v48
	goto L8
L14:
	;
	goto L15
L15:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 40, 4)))
	if v52 == int32(0) {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	v56 = v48
	goto L8
L17:
	;
	if v6 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L18:
	;
	v61 = F__ZN3THD31binlog_flush_pending_rows_eventEbb(m, l0, int32(1), int32(0))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return int32(0)
L20:
	;
	if v61 != 0 {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	if v65 == int64(0) {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v68 = int32(1)
	v72 = F_my_b_flush_io_cache(m, l1+int32(8), v68)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	if v72 != 0 {
		v699 = v68
		goto L5
	} else {
		goto L24
	}
L24:
	;
	goto L17
L25:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v92 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L26:
	;
	v77 = int32(1)
	v79 = F__ZN3THD31binlog_flush_pending_rows_eventEbb(m, l0, v77, v77)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L19
	} else {
		goto L27
	}
L27:
	;
	if v79 != 0 {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 272, 8)))
	if v81 == int64(0) {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v84 = int32(1)
	v88 = F_my_b_flush_io_cache(m, l1+int32(272), v84)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L19
	} else {
		goto L30
	}
L30:
	;
	if v88 != 0 {
		v699 = v84
		goto L5
	} else {
		goto L31
	}
L31:
	;
	goto L25
L32:
	;
	v126 = m.G0
	v128 = v126 - int32(128)
	m.G0 = v128
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	if v130&int32(4) == int32(0) {
		goto L50
	} else {
		goto L51
	}
L33:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	if v96 == int32(106) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4092, 4)))
	if v99 != int32(3) {
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v102 = int32(1)
	v107 = v30 & (v56 ^ v102)
	if v107 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L36
L38:
	;
	v108 = v102
	goto L40
L39:
	;
	v108 = int32(2)
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4))) = v108
	if v107 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v113 = int32(8)
	goto L43
L42:
	;
	v113 = int32(272)
	goto L43
L43:
	;
	v114 = l1 + v113
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 232, 4)))
	v116 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, int32(27464520), l2, v115, v114, v114)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L19
	} else {
		goto L44
	}
L44:
	;
	if v116 != 0 {
		v699 = v102
		goto L5
	} else {
		goto L45
	}
L45:
	;
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 192, 8)))
	if v118 == int64(0) {
		goto L32
	} else {
		goto L46
	}
L46:
	;
	v122 = F_my_b_flush_io_cache(m, v114, int32(0))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L19
	} else {
		goto L47
	}
L47:
	;
	if v122 != 0 {
		v699 = v102
		goto L5
	} else {
		goto L48
	}
L48:
	;
	goto L32
L49:
	;
	m.G0 = v128 + int32(128)
	v650 = v624
	goto L6
L50:
	;
	v135 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1227, 1))) = uint8(v135)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1224, 1))) = uint8(v135)
	v624 = v135
	goto L49
L51:
	;
	goto L52
L52:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 120, 1))) = uint8(v4)
	v141 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 104, 4))) = v141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 92, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 88, 4))) = l0
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 40, 4)))
	if v147 == v141 {
		v159 = v141
		goto L53
	} else {
		goto L54
	}
L53:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 121, 1))) = uint8(v159)
	if v4 != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
	if v152 != int32(105) {
		v159 = int32(0)
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v159 = base.B2i32(v156 == int32(0))
	goto L53
L56:
	;
	v163 = int32(8)
	goto L58
L57:
	;
	v163 = int32(24)
	goto L58
L58:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+v163)), 0, 4)))
	v166 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1227, 1))) = uint8(v166)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1213, 1))) = uint8(v6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1212, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 125, 1))) = uint8(v166)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 124, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 96, 4))) = l2
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 16, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L19
	} else {
		goto L60
	}
L59:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 245, 1))))
	if v244 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L60:
	;
	if v176 != int32(16) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	if v165 == int32(0) {
		goto L59
	} else {
		goto L62
	}
L62:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v183 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v187 = v165
	goto L66
L64:
	;
	goto L65
L65:
	;
	v213 = v165
	goto L74
L66:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
	if v194 == int32(0) {
		goto L59
	} else {
		goto L68
	}
L68:
	;
	if v194 == int32(27468872) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	if v209 != 0 {
		v187 = v209
		goto L66
	} else {
		goto L73
	}
L70:
	;
	if v194 == v183 {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 1))))
	if v200&int32(1) == int32(0) {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	v205 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 480, 1))) = uint8(v205)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1227, 1))) = uint8(v205)
	goto L69
L73:
	;
	goto L59
L74:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 4)))
	if v220 == int32(0) {
		goto L59
	} else {
		goto L76
	}
L75:
	;
	goto L59
L76:
	;
	if v220 == int32(27468872) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	if v233 != 0 {
		v213 = v233
		goto L74
	} else {
		goto L81
	}
L78:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 1))))
	if v225&int32(1) == int32(0) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 76, 4)))
	if v230 != 0 {
		goto L77
	} else {
		goto L80
	}
L80:
	;
	v231 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 121, 1))) = uint8(v231)
	goto L77
L81:
	;
	goto L75
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 100, 4))) = v251
	goto L158
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 44, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 64, 4))) = int32(31)
	v473 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 40, 2))))
	v475 = v473 & int32(32767)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 40, 2))) = uint16(v475)
	goto L82
L84:
	;
	v333 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 100, 4))) = v333
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(84))), 8, 4)))
	v346 = v344 + int32(8)
	v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18558288, 0, 8)))
	v350 = v344 + int32(272)
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 376, 4)))
	if v353 == int32(2) {
		goto L114
	} else {
		goto L115
	}
L85:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 509, 1))))
	if v247 != int32(1) {
		goto L84
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v251 = v128 + int32(8)
	v252 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 52, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 48, 4))) = v252
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 28, 4))) = v252
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 16, 4))) = v252
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = int32(16749940)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 36, 4))) = v265
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 20, 4))) = v267
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7420, 4)))
	goto L91
L88:
	;
	goto L87
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 64, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 56, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = int32(16753616)
	goto L93
L91:
	;
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 44, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 24, 4))) = v269
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v280 = base.I32_wrap_i64(int64(base.Ui64(v275)>>(uint(int64(22))%64))) & int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 40, 2))) = uint16(v280)
	goto L89
L93:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470964, 0, 4)))
	v292 = F_my_malloc(m, int32(32), int32(16))
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v326 = int32(m.ExcTag)
	v327 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v128
	v330 = F__ZN9Log_eventD2Ev(m, v251)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L19
	} else {
		goto L109
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 60, 4))) = v292
	if v292 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 56, 4))) = int32(0)
	goto L82
L98:
	;
	goto L99
L99:
	;
	goto L102
L100:
	;
	goto L83
L101:
	;
	goto L100
L102:
	;
	v302 = v292
	v303 = int32(8597180)
	v304 = int32(31)
	goto L105
L104:
	;
	v320 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))) = uint8(v320)
	goto L101
L105:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 1))) = uint8(v306)
	if v306 == int32(0) {
		goto L101
	} else {
		goto L107
	}
L106:
	;
	goto L104
L107:
	;
	v310 = int32(1)
	v311 = v302 + v310
	v315 = v304 - v310
	if v315 != 0 {
		v302 = v311
		v303 = v303 + v310
		v304 = v315
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	{
		m.ExcTag = uint32(v326)
		m.ExcVals[0] = uint64(v327)
		m.ExcPending = 1
	}
	goto L19
L110:
	;
	v624 = int32(1)
	goto L49
L111:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 104, 4)))
	if v460 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L112:
	;
	if v449 != 0 {
		goto L146
	} else {
		goto L147
	}
L113:
	;
	goto L112
L114:
	;
	v356 = int32(40)
	goto L116
L115:
	;
	v356 = int32(16)
	goto L116
L116:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+v356)), 0, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 300, 4)))
	v362 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 272, 8)))
	v363 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 528, 4))))
	if base.Ui64(base.I64_extend_i32_s(v358-v359)+(v362-v363)) <= base.Ui64(v348) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 112, 4)))
	if v369 == int32(2) {
		goto L120
	} else {
		goto L121
	}
L118:
	;
	goto L119
L119:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 1212, 1))))
	if v383 != int32(1) {
		v402 = v350
		goto L124
	} else {
		goto L125
	}
L120:
	;
	v372 = int32(40)
	goto L122
L121:
	;
	v372 = int32(16)
	goto L122
L122:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+v372)), 0, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 36, 4)))
	v378 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 8, 8)))
	v379 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 264, 4))))
	if base.Ui64(base.I64_extend_i32_s(v374-v375)+(v378-v379)) <= base.Ui64(v348) {
		v449 = v333
		goto L113
	} else {
		goto L123
	}
L123:
	;
	goto L119
L124:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 256, 4)))
	if v403 == int32(0) {
		v449 = v333
		goto L113
	} else {
		goto L131
	}
L125:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 232, 4)))
	if v386 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v389 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 264, 4))))
	v390 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 8, 8)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 48, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 40, 4)))
	if v389 == v390+base.I64_extend_i32_s(v391-v392) {
		v402 = v350
		goto L124
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v402 = v346
	goto L124
L129:
	;
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 236, 1))))
	if v397&int32(10) == int32(0) {
		v402 = v350
		goto L124
	} else {
		goto L130
	}
L130:
	;
	goto L128
L131:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 108, 4)))
	if v406 == int32(0) {
		v449 = v333
		goto L113
	} else {
		goto L132
	}
L132:
	;
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27400588, 0, 1))))
	if v410 != 0 {
		v449 = v333
		goto L113
	} else {
		goto L133
	}
L133:
	;
	v412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18558296, 0, 1))))
	if v412 == int32(0) {
		v449 = v333
		goto L113
	} else {
		goto L134
	}
L134:
	;
	if v383 == int32(0) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v449 = int32(1)
	goto L113
L136:
	;
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 1213, 1))))
	if v417 != int32(1) {
		goto L135
	} else {
		goto L137
	}
L137:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 232, 4)))
	if v420 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v423 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 264, 4))))
	v424 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 8, 8)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 48, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 40, 4)))
	if v423 == v424+base.I64_extend_i32_s(v425-v426) {
		goto L135
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 496, 4)))
	if v436 != 0 {
		v449 = v333
		goto L113
	} else {
		goto L143
	}
L141:
	;
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 236, 1))))
	if v431&int32(10) == int32(0) {
		goto L135
	} else {
		goto L142
	}
L142:
	;
	goto L140
L143:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 312, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 304, 4)))
	if v362+base.I64_extend_i32_s(v437-v438) == v363 {
		goto L135
	} else {
		goto L144
	}
L144:
	;
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 500, 1))))
	if v443&int32(10) != 0 {
		v449 = v333
		goto L113
	} else {
		goto L145
	}
L145:
	;
	goto L135
L146:
	;
	v452 = F__ZN23Binlog_commit_by_rotate6commitEPN13MYSQL_BIN_LOG18group_commit_entryE(m, v128+int32(84))
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L19
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	v458 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, v128+int32(84))
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L19
	} else {
		goto L151
	}
L149:
	;
	if v452 == int32(0) {
		goto L111
	} else {
		goto L150
	}
L150:
	;
	goto L110
L151:
	;
	if v458 != 0 {
		goto L110
	} else {
		goto L152
	}
L152:
	;
	goto L111
L153:
	;
	v624 = int32(0)
	goto L49
L154:
	;
	goto L155
L155:
	;
	F__ZN13MYSQL_BIN_LOG30write_transaction_handle_errorEPNS_18group_commit_entryE(m, v128+int32(84))
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L19
	} else {
		goto L156
	}
L156:
	;
	goto L110
L157:
	;
	v622 = F__ZN18Incident_log_eventD2Ev(m, v251)
	mBase = m.M
	v623 = m.ExcPending
	if v623 != 0 {
		goto L19
	} else {
		goto L209
	}
L158:
	;
	v480 = int32(0)
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(84))), 8, 4)))
	v489 = v487 + int32(8)
	v491 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18558288, 0, 8)))
	v493 = v487 + int32(272)
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 376, 4)))
	if v496 == int32(2) {
		goto L164
	} else {
		goto L165
	}
L159:
	;
	goto L157
L160:
	;
	v614 = int32(m.ExcTag)
	v615 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v128
	v618 = F__ZN18Incident_log_eventD2Ev(m, v251)
	mBase = m.M
	v619 = m.ExcPending
	if v619 != 0 {
		goto L19
	} else {
		goto L208
	}
L161:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 104, 4)))
	if v603 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L162:
	;
	if v592 != 0 {
		goto L196
	} else {
		goto L197
	}
L163:
	;
	goto L162
L164:
	;
	v499 = int32(40)
	goto L166
L165:
	;
	v499 = int32(16)
	goto L166
L166:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493+v499)), 0, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 300, 4)))
	v505 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 272, 8)))
	v506 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 528, 4))))
	if base.Ui64(base.I64_extend_i32_s(v501-v502)+(v505-v506)) <= base.Ui64(v491) {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 112, 4)))
	if v512 == int32(2) {
		goto L170
	} else {
		goto L171
	}
L168:
	;
	goto L169
L169:
	;
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 1212, 1))))
	if v526 != int32(1) {
		v545 = v493
		goto L174
	} else {
		goto L175
	}
L170:
	;
	v515 = int32(40)
	goto L172
L171:
	;
	v515 = int32(16)
	goto L172
L172:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489+v515)), 0, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 36, 4)))
	v521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 8, 8)))
	v522 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 264, 4))))
	if base.Ui64(base.I64_extend_i32_s(v517-v518)+(v521-v522)) <= base.Ui64(v491) {
		v592 = v480
		goto L163
	} else {
		goto L173
	}
L173:
	;
	goto L169
L174:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 256, 4)))
	if v546 == int32(0) {
		v592 = v480
		goto L163
	} else {
		goto L181
	}
L175:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 232, 4)))
	if v529 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v532 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 264, 4))))
	v533 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 8, 8)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 48, 4)))
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 40, 4)))
	if v532 == v533+base.I64_extend_i32_s(v534-v535) {
		v545 = v493
		goto L174
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	v545 = v489
	goto L174
L179:
	;
	v540 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 236, 1))))
	if v540&int32(10) == int32(0) {
		v545 = v493
		goto L174
	} else {
		goto L180
	}
L180:
	;
	goto L178
L181:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 108, 4)))
	if v549 == int32(0) {
		v592 = v480
		goto L163
	} else {
		goto L182
	}
L182:
	;
	v553 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27400588, 0, 1))))
	if v553 != 0 {
		v592 = v480
		goto L163
	} else {
		goto L183
	}
L183:
	;
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18558296, 0, 1))))
	if v555 == int32(0) {
		v592 = v480
		goto L163
	} else {
		goto L184
	}
L184:
	;
	if v526 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v592 = int32(1)
	goto L163
L186:
	;
	v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 1213, 1))))
	if v560 != int32(1) {
		goto L185
	} else {
		goto L187
	}
L187:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 232, 4)))
	if v563 == int32(0) {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v566 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 264, 4))))
	v567 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 8, 8)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 48, 4)))
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 40, 4)))
	if v566 == v567+base.I64_extend_i32_s(v568-v569) {
		goto L185
	} else {
		goto L191
	}
L189:
	;
	goto L190
L190:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 496, 4)))
	if v579 != 0 {
		v592 = v480
		goto L163
	} else {
		goto L193
	}
L191:
	;
	v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 236, 1))))
	if v574&int32(10) == int32(0) {
		goto L185
	} else {
		goto L192
	}
L192:
	;
	goto L190
L193:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 312, 4)))
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 304, 4)))
	if v505+base.I64_extend_i32_s(v580-v581) == v506 {
		goto L185
	} else {
		goto L194
	}
L194:
	;
	v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 500, 1))))
	if v586&int32(10) != 0 {
		v592 = v480
		goto L163
	} else {
		goto L195
	}
L195:
	;
	goto L185
L196:
	;
	v595 = F__ZN23Binlog_commit_by_rotate6commitEPN13MYSQL_BIN_LOG18group_commit_entryE(m, v128+int32(84))
	mBase = m.M
	v596 = m.ExcPending
	if v596 != 0 {
		goto L160
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	v601 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, v128+int32(84))
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L160
	} else {
		goto L201
	}
L199:
	;
	if v595 == int32(0) {
		goto L161
	} else {
		goto L200
	}
L200:
	;
	goto L157
L201:
	;
	if v601 != 0 {
		goto L157
	} else {
		goto L202
	}
L202:
	;
	goto L161
L203:
	;
	v607 = F__ZN18Incident_log_eventD2Ev(m, v251)
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L160
	} else {
		goto L206
	}
L204:
	;
	goto L205
L205:
	;
	F__ZN13MYSQL_BIN_LOG30write_transaction_handle_errorEPNS_18group_commit_entryE(m, v128+int32(84))
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		goto L160
	} else {
		goto L207
	}
L206:
	;
	v624 = int32(0)
	goto L49
L207:
	;
	goto L159
L208:
	;
	{
		m.ExcTag = uint32(v614)
		m.ExcVals[0] = uint64(v615)
		m.ExcPending = 1
	}
	goto L19
L209:
	;
	v624 = int32(1)
	goto L49
L210:
	;
	v652 = l1 + int32(8)
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v654 != 0 {
		goto L214
	} else {
		goto L215
	}
L211:
	;
	goto L212
L212:
	;
	if v6 != 0 {
		goto L219
	} else {
		goto L220
	}
L213:
	;
	v662 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1212, 1))) = uint8(v662)
	goto L212
L214:
	;
	F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v652)
	mBase = m.M
	v656 = m.ExcPending
	if v656 != 0 {
		goto L19
	} else {
		goto L217
	}
L215:
	;
	goto L216
L216:
	;
	F__ZN17binlog_cache_data5resetEv(m, v652)
	mBase = m.M
	v661 = m.ExcPending
	if v661 != 0 {
		goto L19
	} else {
		goto L218
	}
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = int32(9368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = l1
	goto L213
L218:
	;
	goto L213
L219:
	;
	v666 = l1 + int32(272)
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v668 != 0 {
		goto L223
	} else {
		goto L224
	}
L220:
	;
	goto L221
L221:
	;
	v690 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1225, 2))) = uint16(v690)
	v699 = v650
	goto L5
L222:
	;
	v685 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1213, 2))) = uint16(v685)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1192, 8))) = int64(0)
	goto L221
L223:
	;
	F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v666)
	mBase = m.M
	v670 = m.ExcPending
	if v670 != 0 {
		goto L19
	} else {
		goto L226
	}
L224:
	;
	goto L225
L225:
	;
	F__ZN17binlog_cache_data5resetEv(m, v666)
	mBase = m.M
	v682 = m.ExcPending
	if v682 != 0 {
		goto L19
	} else {
		goto L227
	}
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1208, 4))) = l1 + int32(1204)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1200, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 680, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 372, 4))) = int32(9368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 308, 4))) = l1
	goto L222
L227:
	;
	v683 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 680, 1))) = uint8(v683)
	goto L222
}
func F__ZL18bka_range_seq_nextPvP18st_key_multi_range(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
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
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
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
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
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
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v333 int32
	_ = v333
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v447 int32
	_ = v447
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v488 int32
	_ = v488
	var v495 int64
	_ = v495
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	v3 = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v20 = v18 + v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if base.Ui32(v21) < base.Ui32(v20) {
		v447 = v3
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v473
	if v473 != 0 {
		goto L102
	} else {
		goto L103
	}
L2:
	;
	v473 = v447
	goto L1
L3:
	;
	v25 = v18
	v26 = v19
	v33 = v20
	goto L5
L4:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
	if v136 == int32(1) {
		goto L31
	} else {
		goto L32
	}
L5:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v39 == int32(0) {
		v447 = v3
		goto L2
	} else {
		goto L7
	}
L6:
	;
	v473 = int32(0)
	goto L1
L7:
	;
	switch v26 - int32(1) {
	case 0:
		goto L11
	case 1:
		goto L10
	default:
		v48 = int32(0)
		goto L8
	case 3:
		goto L9
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v33
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v50 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v48 = v47
	goto L8
L10:
	;
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
	v48 = v46
	goto L8
L11:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v48 = v45
	goto L8
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	v52 = v33 + v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v52
	v54 = v52
	goto L14
L13:
	;
	v54 = v33
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v54
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v60 = v56 + v57*int32(28)
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v61 == int32(1) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))) = uint8(base.B2i32(v65 == int32(1)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	v71 = v69 + v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v71
	v75 = v56 + int32(28)
	v76 = v71
	goto L17
L16:
	;
	v75 = v56
	v76 = v54
	goto L17
L17:
	;
	if base.Ui32(v75) < base.Ui32(v60) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v80 = v75
	v82 = v76
	goto L21
L19:
	;
	v110 = v76
	goto L20
L20:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v122 != int32(1) {
		goto L4
	} else {
		goto L27
	}
L21:
	;
	v95 = v80 + int32(4)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	if v96 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v110 = v101
	goto L20
L23:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	base.MemoryCopy(m, v97, v82, v96)
	goto L25
L24:
	;
	goto L25
L25:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v101 = v99 + v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v101
	v104 = v80 + int32(28)
	if base.Ui32(v104) < base.Ui32(v60) {
		v80 = v104
		v82 = v101
		goto L21
	} else {
		goto L26
	}
L26:
	;
	goto L22
L27:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	if v126 != int32(2) {
		goto L4
	} else {
		goto L28
	}
L28:
	;
	v129 = v33 + v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v129
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v132 = v129 + v131
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if base.Ui32(v132) <= base.Ui32(v133) {
		v25 = v129
		v26 = v131
		v33 = v132
		goto L5
	} else {
		goto L29
	}
L29:
	;
	goto L6
L30:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v33 + v48
	v447 = v438
	goto L2
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v110
	v437 = l0 + int32(156)
	goto L30
L32:
	;
	goto L33
L33:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v143 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v150 = l0
	v151 = v142
	v156 = v144 - v143<<(uint(int32(2))%32)
	v160 = v143
	goto L37
L35:
	;
	v346 = v142
	goto L36
L36:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v359 != 0 {
		goto L94
	} else {
		goto L95
	}
L37:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 172, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4)))
	v166 = v151 - v165
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 88, 4)))
	switch v165 - int32(1) {
	case 0:
		goto L42
	case 1:
		goto L41
	default:
		v174 = int32(0)
		goto L39
	case 3:
		goto L40
	}
L38:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v346 = v342
	goto L36
L39:
	;
	v175 = v174 + v167
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 44, 4)))
	if v176 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v174 = v173
	goto L39
L41:
	;
	v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 2))))
	v174 = v172
	goto L39
L42:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
	v174 = v171
	goto L39
L43:
	;
	v181 = v164
	v182 = v175
	goto L46
L44:
	;
	v212 = v164
	v213 = v175
	goto L45
L45:
	;
	v233 = int32(0)
	v235 = v156
	v239 = v160
	goto L54
L46:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 172, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4)))
	v197 = v182 - v196
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 88, 4)))
	switch v196 - int32(1) {
	case 0:
		goto L51
	case 1:
		goto L50
	default:
		v205 = int32(0)
		goto L48
	case 3:
		goto L49
	}
L47:
	;
	v212 = v195
	v213 = v206
	goto L45
L48:
	;
	v206 = v205 + v198
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 44, 4)))
	if v207 == int32(0) {
		v181 = v195
		v182 = v206
		goto L46
	} else {
		goto L52
	}
L49:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	v205 = v204
	goto L48
L50:
	;
	v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 2))))
	v205 = v203
	goto L48
L51:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	v205 = v202
	goto L48
L52:
	;
	goto L47
L53:
	;
	goto L38
L54:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 56, 4)))
	if base.Ui32(v243) < base.Ui32(v244) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v239 != 0 {
		v150 = v212
		v151 = v213
		v156 = v235
		v160 = v239
		goto L37
	} else {
		goto L93
	}
L56:
	;
	goto L55
L57:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 32, 4)))
	if base.Ui32(v244+v246*int32(28)) <= base.Ui32(v243) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 172, 4)))
	if v233 != 0 {
		v263 = v233
		goto L59
	} else {
		goto L60
	}
L59:
	;
	if v251 != 0 {
		goto L67
	} else {
		goto L68
	}
L60:
	;
	if v251 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 4)))
	v254 = v213 - v252
	goto L63
L62:
	;
	v254 = v213
	goto L63
L63:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4)))
	v256 = v254 - v255
	switch v255 - int32(1) {
	case 0:
		goto L66
	case 1:
		goto L65
	default:
		v263 = int32(0)
		goto L59
	case 3:
		goto L64
	}
L64:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	v263 = v262
	goto L59
L65:
	;
	v261 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 2))))
	v263 = v261
	goto L59
L66:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
	v263 = v260
	goto L59
L67:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 4)))
	v268 = v266
	goto L69
L68:
	;
	v268 = int32(0)
	goto L69
L69:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 12, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 16, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 44, 4)))
	v278 = v213 - v268 + v263 + v271*(v272+(v273^int32(-1)))
	switch v271 - int32(1) {
	case 0:
		goto L77
	case 1:
		goto L76
	default:
		goto L78
	case 3:
		goto L75
	}
L70:
	;
	v333 = v239 - int32(1)
	if v333 != 0 {
		v233 = v263
		v235 = v235 + int32(4)
		v239 = v333
		goto L54
	} else {
		goto L92
	}
L71:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 8, 4)))
	if v316 != 0 {
		goto L88
	} else {
		goto L89
	}
L72:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 116, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 8, 4)))
	if v294 != 0 {
		goto L82
	} else {
		goto L83
	}
L73:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 36, 4)))
	if v289 != 0 {
		goto L71
	} else {
		goto L80
	}
L74:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 8, 4)))
	if v285 != 0 {
		v291 = v286
		v292 = v285
		goto L72
	} else {
		goto L79
	}
L75:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	v285 = v284
	goto L74
L76:
	;
	v283 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 2))))
	v285 = v283
	goto L74
L77:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	v285 = v282
	goto L74
L78:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 8, 4)))
	v287 = v281
	goto L73
L79:
	;
	v287 = v286
	goto L73
L80:
	;
	v291 = v287
	v292 = int32(0)
	goto L72
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 116, 4))) = v213 + v292
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 132, 1))))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 128, 4)))
	F__ZN10JOIN_CACHE17read_record_fieldEP14st_cache_fieldb(m, v212, v243, v307&base.B2i32(v213 == v308))
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L86
	} else {
		goto L87
	}
L82:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 1))))
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 102, 1))))
	v299 = v295 & (v296 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 1))) = uint8(v299)
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 8, 4)))
	if v301 != 0 {
		goto L81
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 12, 4)))
	v303 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 506, 1))) = uint8(v303)
	goto L81
L85:
	;
	goto L84
L86:
	;
	return int32(0)
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 116, 4))) = v293
	goto L70
L88:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))))
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 102, 1))))
	v319 = v317 | v318
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))) = uint8(v319)
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 8, 4)))
	if v321 != 0 {
		goto L70
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 12, 4)))
	v323 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 506, 1))) = uint8(v323)
	goto L70
L91:
	;
	goto L90
L92:
	;
	goto L53
L93:
	;
	goto L53
L94:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v362 = int32(28)
	v364 = v360 + v361*v362
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v374 = v364
	goto L97
L95:
	;
	goto L96
L96:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 368, 4)))
	v415 = F__Z18cp_buffer_from_refP3THDP5TABLEP12st_table_ref(m, v412, v409+int32(560))
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L86
	} else {
		goto L101
	}
L97:
	;
	F__ZN10JOIN_CACHE17read_record_fieldEP14st_cache_fieldb(m, l0, v374, v368&base.B2i32(v346 == v369))
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L86
	} else {
		goto L99
	}
L98:
	;
	goto L96
L99:
	;
	v391 = v374 + int32(28)
	if base.Ui32(v391) < base.Ui32(v364+v359*v362) {
		v374 = v391
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 576, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v417
	v437 = v409 + int32(568)
	goto L30
L102:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 564, 4)))
	if v475 != 0 {
		goto L105
	} else {
		goto L106
	}
L103:
	;
	goto L104
L104:
	;
	return base.B2i32(v473 == int32(0))
L105:
	;
	v477 = int32(1)
	v488 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v475-v477))%64))^int32(-1))<<(uint(v477)%32) | v477
	goto L107
L106:
	;
	v488 = v3
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v488
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v488
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(3)
	v495 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v495
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 112, 4)))
	v499 = m.T0[v498].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L86
	} else {
		goto L108
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v499
	goto L104
}
func F__ZL18create_func_substrP11my_xpath_stPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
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
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int64
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int64
	_ = v98
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v127, v127__h uint64
	_, _ = v127, v127__h
	var v130 int32
	_ = v130
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	if l2 == int32(2) {
		v14 = F_alloc_root(m, v10, int32(152))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v14 == int32(0) {
				return int32(0)
			} else {
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v91 = F__ZN4ItemC2EP3THD(m, v14, v9)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 96, 4))) = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 80, 4))) = int32(0)
				v96 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 112, 1))) = uint8(v96)
				v98 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 104, 8))) = v98
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 92, 4))) = v90
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 88, 4))) = v89
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 120, 8))) = v98
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = int32(16360184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 84, 4))) = v91 + int32(88)
				v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 68, 2))))
				v111 = v109 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 68, 2))) = uint16(v111)
				v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 70, 2))))
				v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 70, 2))))
				v115 = v113 | v114
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 70, 2))) = uint16(v115)
				v118 = v91
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 128, 4))) = int32(18519724)
				v125 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 2))) = uint16(v125)
				v127, v127__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v118, int32(132), v127, v127__h)
				v130 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 148, 2))) = uint16(v130)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(16549748)
				return v118
			}
		}
	} else {
		v25 = F_alloc_root(m, v10, int32(152))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v25 == int32(0) {
				return int32(0)
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v40 = F__ZN4ItemC2EP3THD(m, v25, v9)
				mBase = m.M
				v41 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 96, 4))) = v41
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 4))) = v41
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(16277044)
				v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 2))))
				v49 = v47 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 2))) = uint16(v49)
				v52 = F_thd_alloc(m, v9, int32(12))
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					v54 = int32(m.ExcTag)
					v55 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZN16Item_basic_valueD2Ev(m, v40)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v54)
							m.ExcVals[0] = uint64(v55)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 84, 4))) = v52
					if v52 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 96, 4))) = int32(3)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v39
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 84, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v38
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 84, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4))) = v37
					} else {
					}
					v69 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 112, 1))) = uint8(v69)
					v71 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 104, 8))) = v71
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 120, 8))) = v71
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(16360184)
					v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 70, 2))))
					v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 70, 2))))
					v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
					v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 70, 2))))
					v83 = v77 | (v78 | (v79 | v80))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 70, 2))) = uint16(v83)
					v118 = v40
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 128, 4))) = int32(18519724)
					v125 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 2))) = uint16(v125)
					v127, v127__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v118, int32(132), v127, v127__h)
					v130 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 148, 2))) = uint16(v130)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(16549748)
					return v118
				}
			}
		}
	}
}
func F__ZL18execute_drop_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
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
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	v8 = m.G0
	v10 = v8 - int32(544)
	m.G0 = v10
	v16 = F__Z24get_hlindex_keys_by_openP3THDPK25st_mysql_const_lex_stringS3_PKcPjS6_(m, l0, l2, l3, l4, v10+int32(540), v10+int32(536))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v10 + int32(544)
	return v221
L2:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v193 = m.T0[v192].(func(*base.Module, int32, int32) int32)(m, l1, l4)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L3
	} else {
		goto L65
	}
L3:
	;
	return int32(0)
L4:
	;
	if v16 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v21 = v10 + int32(16)
	if (v21^l4)&int32(3) != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 540, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 536, 4)))
	if base.Ui32(v136) <= base.Ui32(v135) {
		goto L2
	} else {
		goto L39
	}
L7:
	;
	v134 = v129
	goto L6
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v107)
	if v107&int32(255) == int32(0) {
		goto L33
	} else {
		goto L34
	}
L9:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	v105 = v21
	v106 = l4
	v107 = v27
	goto L8
L10:
	;
	goto L11
L11:
	;
	if l4&int32(3) == int32(0) {
		v76 = v21
		v77 = l4
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v84 = int32(-2139062144)
	if (int32(16843008)-v81|v81)&v84 != v84 {
		v105 = v76
		v106 = v77
		v107 = v81
		goto L8
	} else {
		goto L29
	}
L13:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v32)
	if v32 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v134 = v21
	goto L6
L15:
	;
	goto L16
L16:
	;
	v37 = v10 + int32(17)
	v39 = l4 + int32(1)
	if v39&int32(3) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v76 = v37
	v77 = v39
	goto L12
L18:
	;
	goto L19
L19:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v44)
	if v44 == int32(0) {
		v129 = v37
		goto L7
	} else {
		goto L20
	}
L20:
	;
	v49 = v10 + int32(18)
	v51 = l4 + int32(2)
	if v51&int32(3) == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v76 = v49
	v77 = v51
	goto L12
L22:
	;
	goto L23
L23:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v56)
	if v56 == int32(0) {
		v129 = v49
		goto L7
	} else {
		goto L24
	}
L24:
	;
	v60 = int32(3)
	v61 = v10 + int32(19)
	v63 = l4 + v60
	if v63&v60 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v76 = v61
	v77 = v63
	goto L12
L26:
	;
	goto L27
L27:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))) = uint8(v68)
	if v68 == int32(0) {
		v129 = v61
		goto L7
	} else {
		goto L28
	}
L28:
	;
	v76 = v10 + int32(20)
	v77 = l4 + int32(4)
	goto L12
L29:
	;
	v88 = v76
	v89 = v77
	v90 = v81
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v90
	v93 = int32(4)
	v94 = v88 + v93
	v97 = v89 + v93
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v101 = int32(-2139062144)
	if (int32(16843008)-v98|v98)&v101 == v101 {
		v88 = v94
		v89 = v97
		v90 = v98
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v105 = v94
	v106 = v97
	v107 = v98
	goto L8
L32:
	;
	goto L31
L33:
	;
	v134 = v105
	goto L6
L34:
	;
	goto L35
L35:
	;
	v118 = v106 + int32(1)
	v119 = v105
	goto L36
L36:
	;
	v120 = int32(1)
	v121 = v119 + v120
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v122)
	if v122 != 0 {
		v118 = v118 + v120
		v119 = v121
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v129 = v121
	goto L7
L38:
	;
	goto L37
L39:
	;
	v141 = v135
	v142 = int32(0)
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v141
	v149 = F_my_snprintf(m, v134, int32(16), int32(8428829), v10)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L3
	} else {
		goto L42
	}
L41:
	;
	if v179 != 0 {
		v221 = v179
		goto L1
	} else {
		goto L64
	}
L42:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v154 = m.T0[v153].(func(*base.Module, int32, int32) int32)(m, l1, v10+int32(16))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L3
	} else {
		goto L43
	}
L43:
	;
	if v142 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v156 = v142
	goto L46
L45:
	;
	v156 = v154
	goto L46
L46:
	;
	v158 = int32(1)
	if v154 <= int32(1145) {
		goto L51
	} else {
		goto L52
	}
L47:
	;
	if v178 != 0 {
		goto L60
	} else {
		goto L61
	}
L48:
	;
	goto L47
L49:
	;
	v178 = int32(0)
	goto L48
L50:
	;
	if v154 != int32(6) {
		goto L49
	} else {
		goto L58
	}
L51:
	;
	switch v154 - int32(29) {
	case 0, 15:
		v178 = v158
		goto L48
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto L49
	default:
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	if v154 == int32(1146) {
		v178 = v158
		goto L48
	} else {
		goto L55
	}
L54:
	;
	switch v154 - int32(138) {
	case 0, 17:
		v178 = v158
		goto L48
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto L49
	default:
		goto L50
	}
L55:
	;
	if v154 == int32(1347) {
		v178 = v158
		goto L48
	} else {
		goto L56
	}
L56:
	;
	if v154 != int32(1932) {
		goto L49
	} else {
		goto L57
	}
L57:
	;
	v178 = v158
	goto L48
L58:
	;
	v173 = F__my_thread_var(m)
	mBase = m.M
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	if v174 == int32(44) {
		v178 = v158
		goto L48
	} else {
		goto L59
	}
L59:
	;
	goto L49
L60:
	;
	v179 = v142
	goto L62
L61:
	;
	v179 = v156
	goto L62
L62:
	;
	v181 = v141 + int32(1)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 536, 4)))
	if base.Ui32(v181) < base.Ui32(v182) {
		v141 = v181
		v142 = v179
		goto L40
	} else {
		goto L63
	}
L63:
	;
	goto L41
L64:
	;
	goto L2
L65:
	;
	v196 = int32(1)
	if v193 <= int32(1145) {
		goto L70
	} else {
		goto L71
	}
L66:
	;
	if v216 != 0 {
		goto L79
	} else {
		goto L80
	}
L67:
	;
	goto L66
L68:
	;
	v216 = int32(0)
	goto L67
L69:
	;
	if v193 != int32(6) {
		goto L68
	} else {
		goto L77
	}
L70:
	;
	switch v193 - int32(29) {
	case 0, 15:
		v216 = v196
		goto L67
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto L68
	default:
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	if v193 == int32(1146) {
		v216 = v196
		goto L67
	} else {
		goto L74
	}
L73:
	;
	switch v193 - int32(138) {
	case 0, 17:
		v216 = v196
		goto L67
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto L68
	default:
		goto L69
	}
L74:
	;
	if v193 == int32(1347) {
		v216 = v196
		goto L67
	} else {
		goto L75
	}
L75:
	;
	if v193 != int32(1932) {
		goto L68
	} else {
		goto L76
	}
L76:
	;
	v216 = v196
	goto L67
L77:
	;
	v211 = F__my_thread_var(m)
	mBase = m.M
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4)))
	if v212 == int32(44) {
		v216 = v196
		goto L67
	} else {
		goto L78
	}
L78:
	;
	goto L68
L79:
	;
	v217 = int32(0)
	goto L81
L80:
	;
	v217 = v193
	goto L81
L81:
	;
	v221 = v217
	goto L1
}
func F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v212 int64
	_ = v212
	var v213 int64
	_ = v213
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v259 int64
	_ = v259
	var v263 int32
	_ = v263
	var v273 int64
	_ = v273
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v287 int64
	_ = v287
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v329 int32
	_ = v329
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v472 int32
	_ = v472
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v510 int32
	_ = v510
	var v521 int32
	_ = v521
	var v529 int32
	_ = v529
	var v535 int32
	_ = v535
	var v555 int32
	_ = v555
	var v562 int32
	_ = v562
	var v569, v569__h uint64
	_, _ = v569, v569__h
	var v571, v571__h uint64
	_, _ = v571, v571__h
	var v579 int32
	_ = v579
	var v582, v582__h uint64
	_, _ = v582, v582__h
	var v583 int32
	_ = v583
	var v584, v584__h uint64
	_, _ = v584, v584__h
	var v588 int32
	_ = v588
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v598, v598__h uint64
	_, _ = v598, v598__h
	var v601, v601__h uint64
	_, _ = v601, v601__h
	var v604, v604__h uint64
	_, _ = v604, v604__h
	var v607, v607__h uint64
	_, _ = v607, v607__h
	var v609, v609__h uint64
	_, _ = v609, v609__h
	var v613, v613__h uint64
	_, _ = v613, v613__h
	var v640, v640__h uint64
	_, _ = v640, v640__h
	var v644 int32
	_ = v644
	var v647, v647__h uint64
	_, _ = v647, v647__h
	var v652 int32
	_ = v652
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v705 int32
	_ = v705
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v717 int32
	_ = v717
	var v725 int32
	_ = v725
	var v751 int32
	_ = v751
	var v758 int32
	_ = v758
	var v765, v765__h uint64
	_, _ = v765, v765__h
	var v767, v767__h uint64
	_, _ = v767, v767__h
	var v775 int32
	_ = v775
	var v778, v778__h uint64
	_, _ = v778, v778__h
	var v779 int32
	_ = v779
	var v780, v780__h uint64
	_, _ = v780, v780__h
	var v784 int32
	_ = v784
	var v790 int32
	_ = v790
	var v793 int32
	_ = v793
	var v794, v794__h uint64
	_, _ = v794, v794__h
	var v797, v797__h uint64
	_, _ = v797, v797__h
	var v800, v800__h uint64
	_, _ = v800, v800__h
	var v803, v803__h uint64
	_, _ = v803, v803__h
	var v805, v805__h uint64
	_, _ = v805, v805__h
	var v809, v809__h uint64
	_, _ = v809, v809__h
	var v836, v836__h uint64
	_, _ = v836, v836__h
	var v840 int32
	_ = v840
	var v843, v843__h uint64
	_, _ = v843, v843__h
	var v848 int32
	_ = v848
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v901 int32
	_ = v901
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v913 int32
	_ = v913
	var v921 int32
	_ = v921
	var v941 int32
	_ = v941
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v955 int32
	_ = v955
	var v959 int32
	_ = v959
	var v963 int32
	_ = v963
	var v967 int32
	_ = v967
	var v977 int32
	_ = v977
	var v984 int32
	_ = v984
	var v991, v991__h uint64
	_, _ = v991, v991__h
	var v993, v993__h uint64
	_, _ = v993, v993__h
	var v1001 int32
	_ = v1001
	var v1004, v1004__h uint64
	_, _ = v1004, v1004__h
	var v1005 int32
	_ = v1005
	var v1006, v1006__h uint64
	_, _ = v1006, v1006__h
	var v1010 int32
	_ = v1010
	var v1016 int32
	_ = v1016
	var v1019 int32
	_ = v1019
	var v1020, v1020__h uint64
	_, _ = v1020, v1020__h
	var v1023, v1023__h uint64
	_, _ = v1023, v1023__h
	var v1026, v1026__h uint64
	_, _ = v1026, v1026__h
	var v1029, v1029__h uint64
	_, _ = v1029, v1029__h
	var v1031, v1031__h uint64
	_, _ = v1031, v1031__h
	var v1035, v1035__h uint64
	_, _ = v1035, v1035__h
	var v1062, v1062__h uint64
	_, _ = v1062, v1062__h
	var v1066 int32
	_ = v1066
	var v1069, v1069__h uint64
	_, _ = v1069, v1069__h
	var v1074 int32
	_ = v1074
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1127 int32
	_ = v1127
	var v1133 int32
	_ = v1133
	var v1135 int32
	_ = v1135
	var v1139 int32
	_ = v1139
	var v1148 int32
	_ = v1148
	var v1172 int32
	_ = v1172
	var v1189 int32
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1196 int32
	_ = v1196
	var v1219 int32
	_ = v1219
	var v1236 int32
	_ = v1236
	var v1238 int32
	_ = v1238
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1267 int32
	_ = v1267
	var v1277 int32
	_ = v1277
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1282 int32
	_ = v1282
	var v1296 int32
	_ = v1296
	var v1300 int32
	_ = v1300
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1310 int32
	_ = v1310
	var v1328 int32
	_ = v1328
	var v1329 int32
	_ = v1329
	var v1331 int32
	_ = v1331
	var v1333 int32
	_ = v1333
	var v1339 int32
	_ = v1339
	var v1340 int32
	_ = v1340
	var v1349 int32
	_ = v1349
	var v1353 int32
	_ = v1353
	var v1355 int32
	_ = v1355
	var v1359 int32
	_ = v1359
	var v1361 int32
	_ = v1361
	var v1363 int32
	_ = v1363
	var v1365 int32
	_ = v1365
	var v1368 int32
	_ = v1368
	var v1372 int32
	_ = v1372
	var v1373 int32
	_ = v1373
	var v1396 int32
	_ = v1396
	var v1397 int64
	_ = v1397
	var v1403 int32
	_ = v1403
	var v1407 int32
	_ = v1407
	var v1410 int64
	_ = v1410
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1423 int32
	_ = v1423
	var v1427 int32
	_ = v1427
	var v1430 int64
	_ = v1430
	var v1436 int32
	_ = v1436
	var v1437 int32
	_ = v1437
	var v1438 int32
	_ = v1438
	var v1447 int32
	_ = v1447
	var v1468 int32
	_ = v1468
	var v1472 int32
	_ = v1472
	var v1475 int64
	_ = v1475
	var v1483 int32
	_ = v1483
	var v1500 int32
	_ = v1500
	var v1508 int32
	_ = v1508
	v7 = int32(0)
	v23 = m.G0
	v24 = int32(16)
	v25 = v23 - v24
	m.G0 = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v7
	v29 = int32(37)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v7-v33)&l1)), 34, 4)))
	v42 = int32(8)
	if v30 != int32(base.Ui32((v36^base.I32_rotr(v36, v24))&int32(-16711936))>>(uint(v42)%32))^base.I32_rotr(v36, v42) {
		v1508 = v29
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v25 + int32(16)
	return v1508
L2:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if v48 != int32(-764815867) {
		v1508 = v29
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if v51 != 0 {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	if v1483 != 0 {
		goto L223
	} else {
		goto L224
	}
L5:
	;
	v1267 = int32(0)
	v1277 = v1267
	v1278 = v1267
	v1279 = v1267
	v1282 = v1267
	goto L160
L6:
	;
	v1238 = int32(65535)
	v1242 = F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m, l2, (v230+v1236)&v1238, v231, v235&v1238, v1219, l3)
	mBase = m.M
	v1243 = m.ExcPending
	if v1243 != 0 {
		goto L39
	} else {
		goto L158
	}
L7:
	;
	v1219 = v1196
	v1236 = int32(44)
	goto L6
L8:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v535) {
		goto L112
	} else {
		goto L113
	}
L9:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if v510 == int32(0) {
		v1196 = v521
		goto L7
	} else {
		goto L110
	}
L10:
	;
	v308 = int32(0)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v312) {
		goto L76
	} else {
		goto L77
	}
L11:
	;
	v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+l1)), 0, 2))))
	v66 = int32(8)
	v70 = v65<<(uint(v66)%32) | int32(base.Ui32(v65)>>(uint(v66)%32))
	if base.Ui32(v70&int32(65535)) < base.Ui32(int32(150)) {
		v1508 = v29
		goto L1
	} else {
		goto L19
	}
L12:
	;
	v62 = int32(48)
	v63 = int32(52)
	goto L11
L13:
	;
	goto L14
L14:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v54 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v62 = int32(32)
	v63 = int32(36)
	goto L11
L16:
	;
	goto L17
L17:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v57 == int32(0) {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	v62 = int32(16)
	v63 = int32(20)
	goto L11
L19:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v62)), 0, 4)))
	v82 = int32(8)
	v86 = int32(base.Ui32((v76^base.I32_rotr(v76, int32(16)))&int32(-16711936))>>(uint(v82)%32)) ^ base.I32_rotr(v76, v82)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if base.Ui32(v87) <= base.Ui32(v86) {
		v1508 = v29
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v90 = v70 & int32(65535)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v93 = v91 & int32(16)
	if v93 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v117) {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	v98 = v91&int32(15) - int32(3)
	if base.Ui32(int32(5)) <= base.Ui32(v98) {
		v113 = int32(0)
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v108 = int32(base.Ui32(v91)>>(uint(int32(1))%32)) & int32(7)
	if v108 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98<<(uint(int32(2))%32))), 16873256, 4)))
	v113 = v103
	goto L21
L26:
	;
	v110 = int32(512) << (uint(v108) % 32)
	goto L28
L27:
	;
	v110 = v33
	goto L28
L28:
	;
	v113 = v110
	goto L21
L29:
	;
	v127 = int32(48)
	goto L31
L30:
	;
	v127 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v117)%32))+int32(6))>>(uint(int32(3))%32)) + int32(32)
	goto L31
L31:
	;
	if base.Ui32(v113-v127) <= base.Ui32(v90) {
		v1508 = v29
		goto L1
	} else {
		goto L32
	}
L32:
	;
	if v93 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	goto L35
L34:
	;
	goto L36
L35:
	;
	v146 = int32(4)
	v151 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v86)|base.I64_extend_i32_u(v30)<<(uint(int64(32))%64), v146, int32(0), int32(16), l3, v25+v146)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	goto L38
L38:
	;
	goto L35
L39:
	;
	return int32(0)
L40:
	;
	if v151 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v158) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	v298 = F__ZNK11fil_space_t13set_corruptedEv(m, l0)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L39
	} else {
		goto L71
	}
L44:
	;
	v162 = int32(64)
	goto L46
L45:
	;
	v162 = int32(base.Ui32(int32(1048576)) >> (uint(v158) % 32))
	goto L46
L46:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 168, 4)))
	v165 = int32(8)
	v166 = v163 + v90 - v165
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v171 = v166 & (int32(0) - v169)
	v183 = base.I32_div_u_s(v166-v171-int32(150), int32(base.Ui32(v162<<(uint(int32(1))%32)+int32(6))>>(uint(int32(3))%32))+int32(24))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	v196 = v162*v183 + (int32(base.Ui32((v185^base.I32_rotr(v185, int32(16)))&int32(-16711936))>>(uint(v165)%32)) ^ base.I32_rotr(v185, v165))
	v201 = F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t(m, l0, v196, l3, v25+v165, v25+int32(12))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L39
	} else {
		goto L47
	}
L47:
	;
	if v201 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v1483 = v205
	goto L4
L49:
	;
	goto L50
L50:
	;
	v206 = int32(37)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+int32(20))), 0, 4)))
	if v209 != int32(67108864) {
		v1508 = v206
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 8)))
	v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if v212 != v213 {
		v1508 = v206
		goto L1
	} else {
		goto L52
	}
L52:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if v215 != int32(-764815867) {
		v1508 = v206
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v222 = int32(base.Ui32(int32(1048576)) >> (uint(v221) % 32))
	v226 = base.B2i32(base.Ui32(v221) < base.Ui32(int32(14)))
	if base.Ui32(v221) < base.Ui32(int32(14)) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v227 = int32(0) - v222
	goto L56
L55:
	;
	v227 = int32(-64)
	goto L56
L56:
	;
	v228 = v227 & v196
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v230 = l1 - v229
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 168, 4)))
	v235 = v201 - v232 + int32(8)
	if l5 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v236 = int32(0)
	v244 = v236
	v245 = v236
	v246 = v221
	v259 = int64(0)
	goto L60
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(v221) < base.Ui32(int32(14)) {
		v510 = v222
		goto L9
	} else {
		goto L70
	}
L60:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+int32(base.Ui32(v244)>>(uint(int32(2))%32)))), 24, 1))))
	if int32(base.Ui32(v263)>>(uint(v245&int32(6))%32))&int32(1) == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v510 = v293
	goto L9
L62:
	;
	v273 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	F__Z36btr_search_drop_page_hash_when_freedP5mtr_t9page_id_t(m, l3, base.I64_extend_i32_u(v244+v228)|v273<<(uint(int64(32))%64))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L39
	} else {
		goto L65
	}
L63:
	;
	v281 = v246
	goto L64
L64:
	;
	v287 = v259 + int64(1)
	if base.Ui32(int32(14)) <= base.Ui32(v281) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v281 = v280
	goto L64
L66:
	;
	v293 = int32(64)
	goto L68
L67:
	;
	v293 = int32(base.Ui32(int32(1048576)) >> (uint(v281) % 32))
	goto L68
L68:
	;
	if base.Ui64(v287) < base.Ui64(base.I64_extend_i32_u(v293)) {
		v244 = v244 + int32(1)
		v245 = v245 + int32(2)
		v246 = v281
		v259 = v287
		goto L60
	} else {
		goto L69
	}
L69:
	;
	goto L61
L70:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v529 = v296
	v535 = int32(64)
	goto L8
L71:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v300 != 0 {
		v1508 = v300
		goto L1
	} else {
		goto L72
	}
L72:
	;
	goto L10
L73:
	;
	v497 = F__ZL18fsp_free_seg_inodeP11fil_space_tPhP11buf_block_tP5mtr_t(m, l0, l1, l2, l3)
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L39
	} else {
		goto L109
	}
L74:
	;
	if l4 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L75:
	;
	if l4 == int32(0) {
		goto L73
	} else {
		goto L87
	}
L76:
	;
	v316 = int32(32)
	goto L78
L77:
	;
	v316 = int32(base.Ui32(int32(524288)) >> (uint(v312) % 32))
	goto L78
L78:
	;
	if v316 == int32(0) {
		goto L75
	} else {
		goto L79
	}
L79:
	;
	v329 = v316 << (uint(int32(2)) % 32)
	goto L80
L80:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329+(l1+int32(60)))), 0, 4)))
	if v346 == int32(-1) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	if v329 != 0 {
		goto L74
	} else {
		goto L86
	}
L82:
	;
	v350 = v329 - int32(4)
	if v350 != 0 {
		v329 = v350
		goto L80
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	goto L81
L85:
	;
	goto L75
L86:
	;
	goto L75
L87:
	;
	v1508 = v308
	goto L1
L88:
	;
	v388 = int32(8)
	v392 = int32(base.Ui32((v346^base.I32_rotr(v346, int32(16)))&int32(-16711936))>>(uint(v388)%32)) ^ base.I32_rotr(v346, v388)
	v393 = F__ZL18fseg_free_page_lowP11fil_space_tPhP11buf_block_tP5mtr_tjb(m, l0, l1, l2, l3, v392, l5)
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L39
	} else {
		goto L91
	}
L89:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v329+int32(60))), 0, 4)))
	if v377 != v381 {
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v1508 = v308
	goto L1
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v393
	if v393 != 0 {
		v1508 = v393
		goto L1
	} else {
		goto L92
	}
L92:
	;
	F__Z13buf_page_freeP11fil_space_tjP5mtr_t(m, l0, v392, l3)
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L39
	} else {
		goto L93
	}
L93:
	;
	v398 = int32(9)
	if l4 != 0 {
		v1508 = v398
		goto L1
	} else {
		goto L94
	}
L94:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v402) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v406 = int32(32)
	goto L97
L96:
	;
	v406 = int32(base.Ui32(int32(524288)) >> (uint(v402) % 32))
	goto L97
L97:
	;
	if v406 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v419 = v406 - int32(1)
	v422 = v406<<(uint(int32(2))%32) + l1 + int32(60)
	goto L102
L99:
	;
	v472 = int32(-1)
	goto L100
L100:
	;
	if v472 != int32(-1) {
		v1508 = v398
		goto L1
	} else {
		goto L108
	}
L101:
	;
	v472 = v446
	goto L100
L102:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4)))
	if v436 == int32(-1) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v446 = v419
	goto L101
L104:
	;
	v441 = int32(-1)
	v443 = v419 - int32(1)
	if v443 != v441 {
		v419 = v443
		v422 = v422 - int32(4)
		goto L102
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	goto L103
L107:
	;
	v446 = v441
	goto L101
L108:
	;
	goto L73
L109:
	;
	v1508 = v497
	goto L1
L110:
	;
	v529 = v521
	v535 = v510
	goto L8
L111:
	;
	if v725 == v535 {
		v1196 = v529
		goto L7
	} else {
		goto L122
	}
L112:
	;
	v555 = v535 & int32(2097148)
	v562 = v555
	v569, v569__h = 0x0, 0x0
	v571, v571__h = base.Simd_p_fx182(m, v535, 0xffffffff00000000, 0xfffffffdfffffffe)
	goto L115
L113:
	;
	v661 = int32(0)
	v662 = v535
	goto L114
L114:
	;
	v686 = v662<<(uint(int32(1))%32) - int32(2)
	v687 = v661
	v688 = v662
	goto L119
L115:
	;
	v579 = int32(1)
	v583 = int32(3)
	v582, v582__h, v584, v584__h = base.Simd_p_fx183(m, v571, v571__h, 0xfffffffefffffffe, 0xfffffffefffffffe)
	v588 = int32(2)
	v594 = int32(0)
	v597 = int32(24)
	v598, v598__h = base.Simd_p_v128_load8_splat(m, v201+base.Simd_p_i32x4_extract_lane(v584, v584__h, v594), v597)
	v601, v601__h = base.Simd_p_v128_load8_lane(m, v201+base.Simd_p_i32x4_extract_lane(v584, v584__h, v579), v597, v579, v598, v598__h)
	v604, v604__h = base.Simd_p_v128_load8_lane(m, v201+base.Simd_p_i32x4_extract_lane(v584, v584__h, v588), v597, v588, v601, v601__h)
	v607, v607__h = base.Simd_p_v128_load8_lane(m, v201+base.Simd_p_i32x4_extract_lane(v584, v584__h, v583), v597, v583, v604, v604__h)
	v609, v609__h = base.Simd_p_fx184(m, v607, v607__h)
	v613, v613__h = base.Simd_p_v128_and(v582, v582__h, 0x600000006, 0x600000006)
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v609, v609__h, v594)) >> (uint(base.Simd_p_i32x4_extract_lane(v613, v613__h, v594)) % 32)))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v579, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v609, v609__h, v579))>>(uint(base.Simd_p_i32x4_extract_lane(v613, v613__h, v579))%32)))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v588, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v609, v609__h, v588))>>(uint(base.Simd_p_i32x4_extract_lane(v613, v613__h, v588))%32)))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v583, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v609, v609__h, v583))>>(uint(base.Simd_p_i32x4_extract_lane(v613, v613__h, v583))%32)))
	v640, v640__h = base.Simd_p_fx185(m, 0x100000001, 0x100000001, __sv1, __sv1__h, v569, v569__h)
	v644 = v562 - int32(4)
	if v644 != 0 {
		v562 = v644
		v569, v569__h = v640, v640__h
		v571, v571__h = base.Simd_p_i32x4_add(v571, v571__h, 0xfffffffcfffffffc, 0xfffffffcfffffffc)
		goto L115
	} else {
		goto L117
	}
L116:
	;
	v647, v647__h = base.Simd_p_fx104(m, v640, v640__h, v609, v609__h)
	__sv5, __sv5__h = base.Simd_p_fx97(m, v647, v647__h)
	v652 = base.Simd_p_i32x4_extract_lane(__sv5, __sv5__h, int32(0))
	if v535 == v555 {
		v725 = v652
		goto L111
	} else {
		goto L118
	}
L117:
	;
	goto L116
L118:
	;
	v661 = v652
	v662 = v535 & int32(3)
	goto L114
L119:
	;
	v705 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+int32(base.Ui32(v686)>>(uint(int32(3))%32)))), 24, 1))))
	v711 = int32(1)
	v713 = (int32(base.Ui32(v705)>>(uint(v686&int32(6))%32))^int32(-1))&v711 + v687
	v717 = v688 - v711
	if v717 != 0 {
		v686 = v686 - int32(2)
		v687 = v713
		v688 = v717
		goto L119
	} else {
		goto L121
	}
L120:
	;
	v725 = v713
	goto L111
L121:
	;
	goto L120
L122:
	;
	if base.Ui32(v535) < base.Ui32(int32(4)) {
		goto L125
	} else {
		goto L126
	}
L123:
	;
	if v921 == int32(0) {
		v1219 = v529
		v1236 = int32(12)
		goto L6
	} else {
		goto L135
	}
L124:
	;
	v882 = v858<<(uint(int32(1))%32) - int32(2)
	v883 = v857
	v884 = v858
	goto L132
L125:
	;
	v857 = int32(0)
	v858 = v535
	goto L124
L126:
	;
	goto L127
L127:
	;
	v751 = v535 & int32(2097148)
	v758 = v751
	v765, v765__h = 0x0, 0x0
	v767, v767__h = base.Simd_p_fx182(m, v535, 0xffffffff00000000, 0xfffffffdfffffffe)
	goto L128
L128:
	;
	v775 = int32(1)
	v779 = int32(3)
	v778, v778__h, v780, v780__h = base.Simd_p_fx183(m, v767, v767__h, 0xfffffffefffffffe, 0xfffffffefffffffe)
	v784 = int32(2)
	v790 = int32(0)
	v793 = int32(24)
	v794, v794__h = base.Simd_p_v128_load8_splat(m, v201+base.Simd_p_i32x4_extract_lane(v780, v780__h, v790), v793)
	v797, v797__h = base.Simd_p_v128_load8_lane(m, v201+base.Simd_p_i32x4_extract_lane(v780, v780__h, v775), v793, v775, v794, v794__h)
	v800, v800__h = base.Simd_p_v128_load8_lane(m, v201+base.Simd_p_i32x4_extract_lane(v780, v780__h, v784), v793, v784, v797, v797__h)
	v803, v803__h = base.Simd_p_v128_load8_lane(m, v201+base.Simd_p_i32x4_extract_lane(v780, v780__h, v779), v793, v779, v800, v800__h)
	v805, v805__h = base.Simd_p_fx184(m, v803, v803__h)
	v809, v809__h = base.Simd_p_v128_and(v778, v778__h, 0x600000006, 0x600000006)
	__sv9, __sv9__h = base.Simd_p_i32x4_splat(int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v805, v805__h, v790)) >> (uint(base.Simd_p_i32x4_extract_lane(v809, v809__h, v790)) % 32)))
	__sv8, __sv8__h = base.Simd_p_i32x4_replace_lane(__sv9, __sv9__h, v775, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v805, v805__h, v775))>>(uint(base.Simd_p_i32x4_extract_lane(v809, v809__h, v775))%32)))
	__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v784, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v805, v805__h, v784))>>(uint(base.Simd_p_i32x4_extract_lane(v809, v809__h, v784))%32)))
	__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v779, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v805, v805__h, v779))>>(uint(base.Simd_p_i32x4_extract_lane(v809, v809__h, v779))%32)))
	v836, v836__h = base.Simd_p_fx185(m, 0x100000001, 0x100000001, __sv6, __sv6__h, v765, v765__h)
	v840 = v758 - int32(4)
	if v840 != 0 {
		v758 = v840
		v765, v765__h = v836, v836__h
		v767, v767__h = base.Simd_p_i32x4_add(v767, v767__h, 0xfffffffcfffffffc, 0xfffffffcfffffffc)
		goto L128
	} else {
		goto L130
	}
L129:
	;
	v843, v843__h = base.Simd_p_fx104(m, v836, v836__h, v805, v805__h)
	__sv10, __sv10__h = base.Simd_p_fx97(m, v843, v843__h)
	v848 = base.Simd_p_i32x4_extract_lane(__sv10, __sv10__h, int32(0))
	if v535 == v751 {
		v921 = v848
		goto L123
	} else {
		goto L131
	}
L130:
	;
	goto L129
L131:
	;
	v857 = v848
	v858 = v535 & int32(3)
	goto L124
L132:
	;
	v901 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+int32(base.Ui32(v882)>>(uint(int32(3))%32)))), 24, 1))))
	v907 = int32(1)
	v909 = (int32(base.Ui32(v901)>>(uint(v882&int32(6))%32))^int32(-1))&v907 + v883
	v913 = v884 - v907
	if v913 != 0 {
		v882 = v882 - int32(2)
		v883 = v909
		v884 = v913
		goto L132
	} else {
		goto L134
	}
L133:
	;
	v921 = v909
	goto L123
L134:
	;
	goto L133
L135:
	;
	v941 = int32(65535)
	v945 = F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m, l2, (v230+int32(28))&v941, v231, v235&v941, v529, l3)
	mBase = m.M
	v946 = m.ExcPending
	if v946 != 0 {
		goto L39
	} else {
		goto L136
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v945
	if v945 != 0 {
		v1508 = v945
		goto L1
	} else {
		goto L137
	}
L137:
	;
	v948 = int32(0)
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v955 = int32(8)
	v959 = int32(base.Ui32((v949^base.I32_rotr(v949, int32(16)))&int32(-16711936))>>(uint(v955)%32)) ^ base.I32_rotr(v949, v955)
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v963) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v967 = int32(64)
	goto L140
L139:
	;
	v967 = int32(base.Ui32(int32(1048576)) >> (uint(v963) % 32))
	goto L140
L140:
	;
	if v967 != 0 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	if base.Ui32(v967) < base.Ui32(int32(4)) {
		goto L146
	} else {
		goto L147
	}
L142:
	;
	v1172 = v948
	goto L143
L143:
	;
	v1189 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l3, l2, l1+int32(8), v959-v1172)
	mBase = m.M
	v1190 = m.ExcPending
	if v1190 != 0 {
		goto L39
	} else {
		goto L157
	}
L144:
	;
	if base.Ui32(v959) < base.Ui32(v1148) {
		v1508 = int32(37)
		goto L1
	} else {
		goto L156
	}
L145:
	;
	v1108 = v1083<<(uint(int32(1))%32) - int32(2)
	v1109 = v1083
	v1110 = v1084
	goto L153
L146:
	;
	v1083 = v967
	v1084 = v948
	goto L145
L147:
	;
	goto L148
L148:
	;
	v977 = v967 & int32(2097148)
	v984 = v977
	v991, v991__h = 0x0, 0x0
	v993, v993__h = base.Simd_p_fx182(m, v967, 0xffffffff00000000, 0xfffffffdfffffffe)
	goto L149
L149:
	;
	v1001 = int32(1)
	v1005 = int32(3)
	v1004, v1004__h, v1006, v1006__h = base.Simd_p_fx183(m, v993, v993__h, 0xfffffffefffffffe, 0xfffffffefffffffe)
	v1010 = int32(2)
	v1016 = int32(0)
	v1019 = int32(24)
	v1020, v1020__h = base.Simd_p_v128_load8_splat(m, v201+base.Simd_p_i32x4_extract_lane(v1006, v1006__h, v1016), v1019)
	v1023, v1023__h = base.Simd_p_v128_load8_lane(m, v201+base.Simd_p_i32x4_extract_lane(v1006, v1006__h, v1001), v1019, v1001, v1020, v1020__h)
	v1026, v1026__h = base.Simd_p_v128_load8_lane(m, v201+base.Simd_p_i32x4_extract_lane(v1006, v1006__h, v1010), v1019, v1010, v1023, v1023__h)
	v1029, v1029__h = base.Simd_p_v128_load8_lane(m, v201+base.Simd_p_i32x4_extract_lane(v1006, v1006__h, v1005), v1019, v1005, v1026, v1026__h)
	v1031, v1031__h = base.Simd_p_fx184(m, v1029, v1029__h)
	v1035, v1035__h = base.Simd_p_v128_and(v1004, v1004__h, 0x600000006, 0x600000006)
	__sv14, __sv14__h = base.Simd_p_i32x4_splat(int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v1031, v1031__h, v1016)) >> (uint(base.Simd_p_i32x4_extract_lane(v1035, v1035__h, v1016)) % 32)))
	__sv13, __sv13__h = base.Simd_p_i32x4_replace_lane(__sv14, __sv14__h, v1001, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v1031, v1031__h, v1001))>>(uint(base.Simd_p_i32x4_extract_lane(v1035, v1035__h, v1001))%32)))
	__sv12, __sv12__h = base.Simd_p_i32x4_replace_lane(__sv13, __sv13__h, v1010, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v1031, v1031__h, v1010))>>(uint(base.Simd_p_i32x4_extract_lane(v1035, v1035__h, v1010))%32)))
	__sv11, __sv11__h = base.Simd_p_i32x4_replace_lane(__sv12, __sv12__h, v1005, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v1031, v1031__h, v1005))>>(uint(base.Simd_p_i32x4_extract_lane(v1035, v1035__h, v1005))%32)))
	v1062, v1062__h = base.Simd_p_fx185(m, 0x100000001, 0x100000001, __sv11, __sv11__h, v991, v991__h)
	v1066 = v984 - int32(4)
	if v1066 != 0 {
		v984 = v1066
		v991, v991__h = v1062, v1062__h
		v993, v993__h = base.Simd_p_i32x4_add(v993, v993__h, 0xfffffffcfffffffc, 0xfffffffcfffffffc)
		goto L149
	} else {
		goto L151
	}
L150:
	;
	v1069, v1069__h = base.Simd_p_fx104(m, v1062, v1062__h, v1031, v1031__h)
	__sv15, __sv15__h = base.Simd_p_fx97(m, v1069, v1069__h)
	v1074 = base.Simd_p_i32x4_extract_lane(__sv15, __sv15__h, int32(0))
	if v977 == v967 {
		v1148 = v1074
		goto L144
	} else {
		goto L152
	}
L151:
	;
	goto L150
L152:
	;
	v1083 = v967 & int32(3)
	v1084 = v1074
	goto L145
L153:
	;
	v1127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+int32(base.Ui32(v1108)>>(uint(int32(3))%32)))), 24, 1))))
	v1133 = int32(1)
	v1135 = (int32(base.Ui32(v1127)>>(uint(v1108&int32(6))%32))^int32(-1))&v1133 + v1110
	v1139 = v1109 - v1133
	if v1139 != 0 {
		v1108 = v1108 - int32(2)
		v1109 = v1139
		v1110 = v1135
		goto L153
	} else {
		goto L155
	}
L154:
	;
	v1148 = v1135
	goto L144
L155:
	;
	goto L154
L156:
	;
	v1172 = v1148
	goto L143
L157:
	;
	goto L5
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v1242
	if v1242 != 0 {
		v1508 = v1242
		goto L1
	} else {
		goto L159
	}
L159:
	;
	goto L5
L160:
	;
	goto L165
L161:
	;
	if v1279 == int32(0) {
		v1483 = v1447
		goto L4
	} else {
		goto L218
	}
L162:
	;
	goto L161
L163:
	;
	v1277 = v1277 + int32(1)
	v1278 = v1436
	v1279 = v1437
	v1282 = v1438
	goto L160
L164:
	;
	v1414 = v1413 + v1353
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1414)), 0, 1))) = uint8(v1277)
	if v1353 != 0 {
		goto L208
	} else {
		goto L209
	}
L165:
	;
	v1296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v1296) {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	v1413 = v1372
	goto L164
L167:
	;
	v1396 = int32(m.ExcTag)
	v1397 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v25
	if v1279 != 0 {
		goto L201
	} else {
		goto L202
	}
L168:
	;
	v1300 = int32(64)
	goto L170
L169:
	;
	v1300 = int32(base.Ui32(int32(1048576)) >> (uint(v1296) % 32))
	goto L170
L170:
	;
	if base.Ui32(v1300) <= base.Ui32(v1277) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v1302 = F__ZL15fsp_free_extentP11fil_space_tjP5mtr_t(m, l0, v196, l3)
	mBase = m.M
	v1303 = m.ExcPending
	if v1303 != 0 {
		goto L167
	} else {
		goto L174
	}
L172:
	;
	goto L173
L173:
	;
	v1339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+int32(base.Ui32(v1277)>>(uint(int32(2))%32)))), 24, 1))))
	v1340 = int32(1)
	if int32(base.Ui32(v1339)>>(uint(v1277<<(uint(v1340)%32)&int32(6))%32))&v1340 != 0 {
		v1436 = v1278
		v1437 = v1279
		v1438 = v1282
		goto L163
	} else {
		goto L183
	}
L174:
	;
	if v1302 != 0 {
		v1447 = v1302
		goto L162
	} else {
		goto L175
	}
L175:
	;
	v1310 = v1279
	goto L176
L176:
	;
	if v1310 == v1278 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v1447 = int32(0)
	goto L162
L179:
	;
	goto L180
L180:
	;
	v1328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1310)), 0, 1))))
	v1329 = v228 + v1328
	F__ZN5mtr_t4freeERK11fil_space_tj(m, l3, l0, v1329)
	mBase = m.M
	v1331 = m.ExcPending
	if v1331 != 0 {
		goto L167
	} else {
		goto L181
	}
L181:
	;
	F__Z13buf_page_freeP11fil_space_tjP5mtr_t(m, l0, v1329, l3)
	mBase = m.M
	v1333 = m.ExcPending
	if v1333 != 0 {
		goto L167
	} else {
		goto L182
	}
L182:
	;
	v1310 = v1310 + int32(1)
	goto L176
L183:
	;
	if base.Ui32(v1278) < base.Ui32(v1282) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1278)), 0, 1))) = uint8(v1277)
	v1349 = int32(1)
	v1277 = v1277 + v1349
	v1278 = v1278 + v1349
	goto L160
L185:
	;
	goto L186
L186:
	;
	v1353 = v1278 - v1279
	v1355 = v1353 + int32(1)
	if v1355 < int32(0) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v1359 = m.ExcPending
	if v1359 != 0 {
		goto L167
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	v1361 = v1282 - v1279
	v1363 = v1361 << (uint(int32(1)) % 32)
	if base.Ui32(v1355) < base.Ui32(v1363) {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L191:
	;
	v1365 = v1363
	goto L193
L192:
	;
	v1365 = v1355
	goto L193
L193:
	;
	if base.Ui32(int32(1073741823)) <= base.Ui32(v1361) {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v1368 = int32(2147483647)
	goto L196
L195:
	;
	v1368 = v1365
	goto L196
L196:
	;
	if v1368 == int32(0) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v1413 = int32(0)
	goto L164
L198:
	;
	goto L199
L199:
	;
	v1372 = F__Znwm(m, v1368)
	mBase = m.M
	v1373 = m.ExcPending
	if v1373 != 0 {
		goto L167
	} else {
		goto L200
	}
L200:
	;
	goto L166
L201:
	;
	if v1279 == int32(0) {
		goto L205
	} else {
		goto L206
	}
L202:
	;
	goto L203
L203:
	;
	{
		m.ExcTag = uint32(v1396)
		m.ExcVals[0] = uint64(v1397)
		m.ExcPending = 1
	}
	goto L39
L204:
	;
	goto L203
L205:
	;
	F_dlfree(m, v1279)
	mBase = m.M
	goto L204
L206:
	;
	v1403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1403 == int32(0) {
		goto L205
	} else {
		goto L207
	}
L207:
	;
	v1407 = F_malloc_usable_size(m, v1279)
	mBase = m.M
	v1410 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1407))
	goto L205
L208:
	;
	base.MemoryCopy(m, v1413, v1279, v1353)
	goto L210
L209:
	;
	goto L210
L210:
	;
	if v1279 != 0 {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	if v1279 == int32(0) {
		goto L215
	} else {
		goto L216
	}
L212:
	;
	goto L213
L213:
	;
	v1436 = v1414 + int32(1)
	v1437 = v1413
	v1438 = v1413 + v1368
	goto L163
L214:
	;
	goto L213
L215:
	;
	F_dlfree(m, v1279)
	mBase = m.M
	goto L214
L216:
	;
	v1423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1423 == int32(0) {
		goto L215
	} else {
		goto L217
	}
L217:
	;
	v1427 = F_malloc_usable_size(m, v1279)
	mBase = m.M
	v1430 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1427))
	goto L215
L218:
	;
	if v1279 == int32(0) {
		goto L220
	} else {
		goto L221
	}
L219:
	;
	v1483 = v1447
	goto L4
L220:
	;
	F_dlfree(m, v1279)
	mBase = m.M
	goto L219
L221:
	;
	v1468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1468 == int32(0) {
		goto L220
	} else {
		goto L222
	}
L222:
	;
	v1472 = F_malloc_usable_size(m, v1279)
	mBase = m.M
	v1475 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1472))
	goto L220
L223:
	;
	v1500 = v1483
	goto L225
L224:
	;
	v1500 = int32(9)
	goto L225
L225:
	;
	v1508 = v1500
	goto L1
}
func F__ZL18i_s_cmp_reset_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZL16i_s_cmp_fill_lowP3THDP10TABLE_LISTP4Itemm(m, l0, l1, int32(1))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZL18innobase_fts_flagsv(m *base.Module) int64 {
	return int64(6)
}
func F__ZL18mi_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v59 int32
	_ = v59
	var v71 int32
	_ = v71
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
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
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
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
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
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
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int64
	_ = v188
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v211 int32
	_ = v211
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	v9 = m.G0
	v11 = v9 - int32(1040)
	m.G0 = v11
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2812, 1))))
	if v13&int32(32) != 0 {
		m.G0 = v11 + int32(1040)
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1212, 4)))
		v21 = F_my_vsnprintf(m, v11+int32(528), int32(512), l2, l3)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1039, 1))) = uint8(v23)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 4)))
			if v25&int32(2097218) != 0 {
				if l1 == int32(15999968) {
					v36 = int32(2048)
				} else {
					v36 = int32(0)
				}
				if l1 == int32(15999960) {
					v39 = int32(1024)
				} else {
					v39 = v36
				}
				F_my_message(m, int32(1034), v11+int32(528), v39)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2304, 4)))
					if base.Ui32(v42) < base.Ui32(int32(3)) {
						m.G0 = v11 + int32(1040)
						return
					} else {
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 7541, 1))))
						if v45 != 0 {
							m.G0 = v11 + int32(1040)
							return
						} else {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if l1 == int32(15999960) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v46
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v47
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 4))) = v11 + int32(528)
								F__Z21sql_print_informationPKcz(m, int32(8513565), v11+int32(80))
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									return
								} else {
									m.G0 = v11 + int32(1040)
									return
								}
							} else {
								if l1 == int32(15999968) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 4))) = v46
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = v47
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4))) = v11 + int32(528)
									F__Z17sql_print_warningPKcz(m, int32(8513565), v11+int32(96))
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										return
									} else {
										m.G0 = v11 + int32(1040)
										return
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 116, 4))) = v46
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4))) = v47
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 120, 4))) = v11 + int32(528)
									F__Z15sql_print_errorPKcz(m, int32(8513565), v11+int32(112))
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
										return
									} else {
										m.G0 = v11 + int32(1040)
										return
									}
								}
							}
						}
					}
				}
			} else {
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = v83
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = int32(8861934)
				v90 = v11 + int32(128)
				v95 = m.G0
				v97 = v95 - int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 4))) = v11 - int32(-64)
				if v82 != 0 {
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 4)))
					v100 = v90
					v101 = v82
					v102 = v99
					for {
						v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))) = uint8(v105)
						if v105 != 0 {
							v107 = int32(1)
							v100 = v100 + v107
							v101 = v101 + v107
							continue
						} else {
						}
						v112 = v102 + int32(4)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 4))) = v112
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
						if v114 != 0 {
							v101 = v114
							v102 = v112
							continue
						} else {
							break
						}
						break
					}
					v115 = v100
				} else {
					v115 = v90
				}
				v120 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v120)
				v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101624, 1))))
				if v125 != 0 {
					v128 = F___pthread_mutex_lock(m, l0+int32(101596))
					mBase = m.M
				} else {
				}
				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 56, 4)))
				m.T0[v130].(func(*base.Module, int32))(m, v17)
				mBase = m.M
				v132 = m.ExcPending
				if v132 != 0 {
					return
				} else {
					v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 2488, 4)))
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 84, 4)))
					v141 = m.T0[v140].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v17, v11+int32(128), v115-(v11+int32(128)), v136, v138)
					mBase = m.M
					v142 = m.ExcPending
					if v142 != 0 {
						return
					} else {
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v144 = F_strlen(m, v143)
						mBase = m.M
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
						v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 2488, 4)))
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 84, 4)))
						v151 = m.T0[v150].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v17, v143, v144, v146, v148)
						mBase = m.M
						v152 = m.ExcPending
						if v152 != 0 {
							return
						} else {
							v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
							v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 2488, 4)))
							v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 84, 4)))
							v161 = m.T0[v160].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v17, v153, v154, v156, v158)
							mBase = m.M
							v162 = m.ExcPending
							if v162 != 0 {
								return
							} else {
								v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
								v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 2488, 4)))
								v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
								v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 84, 4)))
								v171 = m.T0[v170].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v17, v11+int32(528), v21, v166, v168)
								mBase = m.M
								v172 = m.ExcPending
								if v172 != 0 {
									return
								} else {
									v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 40, 4)))
									v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v17)
									mBase = m.M
									v176 = m.ExcPending
									if v176 != 0 {
										return
									} else {
										if v175 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v11 + int32(528)
											F__Z15sql_print_errorPKcz(m, int32(8934573), v11)
											mBase = m.M
											v182 = m.ExcPending
											if v182 != 0 {
												return
											} else {
												v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101624, 1))))
												if v224 == int32(0) {
												} else {
													v229 = F___pthread_mutex_unlock(m, l0+int32(101596))
													mBase = m.M
												}
												m.G0 = v11 + int32(1040)
												return
											}
										} else {
											v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2304, 4)))
											if base.Ui32(v183) < base.Ui32(int32(3)) {
												v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101624, 1))))
												if v224 == int32(0) {
												} else {
													v229 = F___pthread_mutex_unlock(m, l0+int32(101596))
													mBase = m.M
												}
												m.G0 = v11 + int32(1040)
												return
											} else {
												if l1 == int32(15999960) {
													v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v188
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v11 + int32(528)
													F__Z21sql_print_informationPKcz(m, int32(8513565), v11+int32(16))
													mBase = m.M
													v197 = m.ExcPending
													if v197 != 0 {
														return
													} else {
														v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101624, 1))))
														if v224 == int32(0) {
														} else {
															v229 = F___pthread_mutex_unlock(m, l0+int32(101596))
															mBase = m.M
														}
														m.G0 = v11 + int32(1040)
														return
													}
												} else {
													v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
													if l1 == int32(15999968) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v198
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v199
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v11 + int32(528)
														F__Z17sql_print_warningPKcz(m, int32(8513565), v11+int32(32))
														mBase = m.M
														v211 = m.ExcPending
														if v211 != 0 {
															return
														} else {
															v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101624, 1))))
															if v224 == int32(0) {
															} else {
																v229 = F___pthread_mutex_unlock(m, l0+int32(101596))
																mBase = m.M
															}
															m.G0 = v11 + int32(1040)
															return
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = v198
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = v199
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))) = v11 + int32(528)
														F__Z15sql_print_errorPKcz(m, int32(8513565), v11+int32(48))
														mBase = m.M
														v221 = m.ExcPending
														if v221 != 0 {
															return
														} else {
															v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101624, 1))))
															if v224 == int32(0) {
															} else {
																v229 = F___pthread_mutex_unlock(m, l0+int32(101596))
																mBase = m.M
															}
															m.G0 = v11 + int32(1040)
															return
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
			}
		}
	}
}
func F__ZL18mysql_derived_initP3THDP3LEXP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	v4 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
	if v6 != 0 {
		v10 = v6 + int32(120)
	} else {
		v10 = v9
	}
	if v10 == int32(0) {
		v31 = v4
		return v31
	} else {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1472, 1))))
		if v13&int32(1) != 0 {
			v31 = v4
			return v31
		} else {
			v17 = F__ZN10TABLE_LIST12init_derivedEP3THDb(m, l2, l0, int32(1))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 576, 1))))
				if v22 == int32(1) {
					v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 481, 1))))
					v26 = v25
				} else {
					v26 = int32(0)
				}
				v28 = v26 & int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 576, 1))) = uint8(v28)
				v31 = v17
				return v31
			}
		}
	}
}
func F__ZL18row_get_rec_trx_idPKhPK12dict_index_tPKt(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v42 int32
	_ = v42
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v9 = int32(base.Ui32(v5)>>(uint(int32(14))%32)) & int32(4095)
	if v9 != 0 {
		v27 = v9
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
		v16 = int32(base.Ui32(v12)>>(uint(int32(10))%32)) & int32(1023)
		if v16 == int32(0) {
			v27 = int32(0)
		} else {
			v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v16<<(uint(int32(1))%32))), 4, 2))))
			v27 = v23 & int32(16383)
		}
	}
	v28 = l0 + v27
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))))
	v30 = int32(8)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(2))), 0, 4)))
	return base.I64_extend_i32_u(v29<<(uint(v30)%32)|int32(base.Ui32(v29)>>(uint(v30)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v42^base.I32_rotr(v42, int32(16)))&int32(-16711936))>>(uint(v30)%32))^base.I32_rotr(v42, v30))
}
func F__ZL18update_tcp_nodelayP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 576, 4)))
	if v5 == int32(0) {
		return int32(0)
	} else {
		v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2463, 1))))
		v11 = int32(0)
		v12 = m.G0
		v14 = v12 - int32(16)
		m.G0 = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = base.B2i32(v10 != v11)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4)))
		if v19&int32(-2) != int32(2) {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v32 = F_setsockopt(m, v26, int32(6), int32(1), v14+int32(12), int32(4))
			mBase = m.M
			if v32 != 0 {
				v33 = int32(-1)
			} else {
				v33 = int32(0)
			}
			v34 = v33
		} else {
			v34 = v11
		}
		m.G0 = v14 + int32(16)
		return base.B2i32(v34 != int32(0))
	}
}
