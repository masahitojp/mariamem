package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_decimal_add(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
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
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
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
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v95 int32
	_ = v95
	var v108 int32
	_ = v108
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v152 int32
	_ = v152
	var v166 int32
	_ = v166
	var v180 int32
	_ = v180
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v211 int32
	_ = v211
	var v223 int32
	_ = v223
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v252 int32
	_ = v252
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v372 int32
	_ = v372
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v477 int32
	_ = v477
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v731 int32
	_ = v731
	var v746 int32
	_ = v746
	var v751 int32
	_ = v751
	var v767 int32
	_ = v767
	var v770 int32
	_ = v770
	var v808 int32
	_ = v808
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v4 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = F_do_add(m, l0, l1, l2)
	mBase = m.M
	return v7
L2:
	;
	goto L3
L3:
	;
	v9 = int32(0)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v9 < v26 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v808
L5:
	;
	v29 = int32(8)
	goto L7
L6:
	;
	v29 = v9
	goto L7
L7:
	;
	v32 = base.I32_div_s(v29+v26, int32(9))
	v34 = int32(0)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v34 < v35 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v38 = int32(8)
	goto L10
L9:
	;
	v38 = v34
	goto L10
L10:
	;
	v41 = base.I32_div_s(v38+v35, int32(9))
	v43 = int32(0)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v43 < v44 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v47 = int32(8)
	goto L13
L12:
	;
	v47 = v43
	goto L13
L13:
	;
	v48 = v47 + v44
	v50 = base.I32_div_s(v48, int32(9))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v56 = int32(0)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v56 < v57 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v60 = int32(8)
	goto L16
L15:
	;
	v60 = v56
	goto L16
L16:
	;
	v61 = v60 + v57
	v63 = base.I32_div_s(v61, int32(9))
	v66 = v54 + v63<<(uint(int32(2))%32)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v67 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if v61 < int32(9) {
		v108 = v54
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v129 = v54
	v132 = v63
	goto L19
L19:
	;
	v137 = v50<<(uint(int32(2))%32) + v53
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v138 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L20:
	;
	v129 = v108
	v132 = (v66 - v108) >> (uint(int32(2)) % 32)
	goto L19
L21:
	;
	v79 = v54 + int32(4)
	goto L22
L22:
	;
	if base.Ui32(v66) <= base.Ui32(v79) {
		v108 = v79
		goto L20
	} else {
		goto L24
	}
L23:
	;
	v108 = v79
	goto L20
L24:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	if v95 == int32(0) {
		v79 = v79 + int32(4)
		goto L22
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	if v48 < int32(9) {
		v180 = v53
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v196 = v50
	v201 = v53
	goto L28
L28:
	;
	if v132 < v196 {
		goto L38
	} else {
		goto L39
	}
L29:
	;
	v196 = (v137 - v180) >> (uint(int32(2)) % 32)
	v201 = v180
	goto L28
L30:
	;
	v152 = v53 + int32(4)
	goto L31
L31:
	;
	if base.Ui32(v137) <= base.Ui32(v152) {
		v180 = v152
		goto L29
	} else {
		goto L33
	}
L32:
	;
	v180 = v152
	goto L29
L33:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	if v166 == int32(0) {
		v152 = v152 + int32(4)
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if l2 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L36:
	;
	v223 = v41<<(uint(int32(2))%32) - int32(4)
	goto L42
L37:
	;
	v372 = v41
	v381 = v211
	v382 = v32
	goto L35
L38:
	;
	v211 = int32(1)
	goto L37
L39:
	;
	goto L40
L40:
	;
	if v196 == v132 {
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v211 = v9
	goto L37
L42:
	;
	v234 = v66 + v223
	v235 = base.B2i32(base.Ui32(v234) < base.Ui32(v129))
	if v235 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v252 = v32<<(uint(int32(2))%32) - int32(4)
	goto L48
L44:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	if v240 == int32(0) {
		v223 = v223 - int32(4)
		goto L42
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	goto L43
L47:
	;
	goto L46
L48:
	;
	v266 = v137 + v252
	v267 = base.B2i32(base.Ui32(v266) < base.Ui32(v201))
	if v267 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v276 = int32(2)
	v278 = int32(1)
	v279 = v252>>(uint(v276)%32) + v278
	v283 = v223>>(uint(v276)%32) + v278
	if base.Ui32(v234) < base.Ui32(v129) {
		goto L57
	} else {
		goto L58
	}
L50:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	if v272 == int32(0) {
		v252 = v252 - int32(4)
		goto L48
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	goto L49
L53:
	;
	goto L52
L54:
	;
	if v331 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L55:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	v372 = v283
	v381 = base.B2i32(v351 < v350)
	v382 = v279
	goto L35
L56:
	;
	if v330 != 0 {
		goto L54
	} else {
		goto L66
	}
L57:
	;
	v317 = v201
	v318 = v129
	v330 = v235
	v331 = v267
	goto L56
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(v266) < base.Ui32(v201) {
		v317 = v201
		v318 = v129
		v330 = v235
		v331 = v267
		goto L56
	} else {
		goto L60
	}
L60:
	;
	v289 = v201
	v290 = v129
	goto L61
L61:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	if v304 != v305 {
		v335 = v289
		v336 = v290
		goto L55
	} else {
		goto L63
	}
L62:
	;
	v317 = v308
	v318 = v311
	v330 = v312
	v331 = v309
	goto L56
L63:
	;
	v307 = int32(4)
	v308 = v289 + v307
	v309 = base.B2i32(base.Ui32(v266) < base.Ui32(v308))
	v311 = v290 + v307
	v312 = base.B2i32(base.Ui32(v234) < base.Ui32(v311))
	if base.Ui32(v234) < base.Ui32(v311) {
		v317 = v308
		v318 = v311
		v330 = v312
		v331 = v309
		goto L56
	} else {
		goto L64
	}
L64:
	;
	if base.Ui32(v308) <= base.Ui32(v266) {
		v289 = v308
		v290 = v311
		goto L61
	} else {
		goto L65
	}
L65:
	;
	goto L62
L66:
	;
	if v331 != 0 {
		v372 = v283
		v381 = v9
		v382 = v279
		goto L35
	} else {
		goto L67
	}
L67:
	;
	v335 = v317
	v336 = v318
	goto L55
L68:
	;
	v372 = v283
	v381 = int32(1)
	v382 = v279
	goto L35
L69:
	;
	goto L70
L70:
	;
	if l2 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v808 = int32(0)
	goto L4
L72:
	;
	goto L73
L73:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v360 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4))) = v360
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v360)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
	v808 = v360
	goto L4
L74:
	;
	if v381 == v385&int32(255) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L76
L76:
	;
	if v32 < v41 {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	v393 = int32(1)
	goto L79
L78:
	;
	v393 = int32(-1)
	goto L79
L79:
	;
	v808 = v393
	goto L4
L80:
	;
	v395 = v41
	goto L82
L81:
	;
	v395 = v32
	goto L82
L82:
	;
	if v381 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v403)
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v415 = base.B2i32(v406+v395 <= v413)
	if v406+v395 <= v413 {
		v421 = v406
		v422 = v395
		v423 = int32(0)
		goto L87
	} else {
		goto L88
	}
L84:
	;
	v402 = l0
	v403 = v385
	v404 = l1
	v405 = v382
	v406 = v132
	v407 = v129
	v408 = v372
	v409 = v201
	v410 = v196
	goto L83
L85:
	;
	goto L86
L86:
	;
	v402 = l1
	v403 = base.B2i32(v385&int32(255) == int32(0))
	v404 = l0
	v405 = v372
	v406 = v196
	v407 = v201
	v408 = v382
	v409 = v129
	v410 = v132
	goto L83
L87:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 4, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v421 * int32(9)
	if v424 < v425 {
		goto L92
	} else {
		goto L93
	}
L88:
	;
	if v413 < v406 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v421 = v413
	v422 = int32(0)
	v423 = int32(2)
	goto L87
L90:
	;
	goto L91
L91:
	;
	v421 = v406
	v422 = v413 - v406
	v423 = int32(1)
	goto L87
L92:
	;
	v430 = v425
	goto L94
L93:
	;
	v430 = v424
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v430
	v432 = int32(2)
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v436 = v421 << (uint(v432) % 32)
	if v415 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v441 = v422 * int32(9)
	if v441 < v430 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	v451 = v405
	v452 = v408
	v453 = v410
	goto L97
L97:
	;
	v454 = v434 + v436 + v422<<(uint(v432)%32)
	v455 = v436 + v407
	v458 = v455 + v452<<(uint(int32(2))%32)
	if v451 < v452 {
		goto L111
	} else {
		goto L112
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v441
	goto L100
L99:
	;
	goto L100
L100:
	;
	if v410 < v421 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v445 = v410
	goto L103
L102:
	;
	v445 = v421
	goto L103
L103:
	;
	if v408 < v422 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v447 = v408
	goto L106
L105:
	;
	v447 = v422
	goto L106
L106:
	;
	if v405 < v422 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v449 = v405
	goto L109
L108:
	;
	v449 = v422
	goto L109
L109:
	;
	v451 = v449
	v452 = v447
	v453 = v445
	goto L97
L110:
	;
	if base.Ui32(v409) < base.Ui32(v568) {
		goto L132
	} else {
		goto L133
	}
L111:
	;
	v460 = int32(2)
	v461 = v451 << (uint(v460) % 32)
	if v422 <= v452 {
		v477 = v454
		goto L114
	} else {
		goto L115
	}
L112:
	;
	goto L113
L113:
	;
	v507 = int32(2)
	v509 = v409 + v453<<(uint(v507)%32)
	if v422 <= v451 {
		v524 = v454
		goto L120
	} else {
		goto L121
	}
L114:
	;
	v484 = v477
	v485 = v458
	goto L117
L115:
	;
	v467 = int32(2)
	v469 = v434 + (v421+v452)<<(uint(v467)%32)
	v472 = (v422 - v452) << (uint(v467) % 32)
	if v472 == int32(0) {
		v477 = v469
		goto L114
	} else {
		goto L116
	}
L116:
	;
	base.MemoryFill(m, v469, int32(0), v472)
	v477 = v469
	goto L114
L117:
	;
	v499 = int32(4)
	v500 = v484 - v499
	v502 = v485 - v499
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 4))) = v503
	if base.Ui32(v455+v461) < base.Ui32(v502) {
		v484 = v500
		v485 = v502
		goto L117
	} else {
		goto L119
	}
L118:
	;
	v568 = v409 + v453<<(uint(v460)%32) + v461
	v569 = int32(0)
	v571 = v500
	v572 = v502
	goto L110
L119:
	;
	goto L118
L120:
	;
	v526 = v451<<(uint(v507)%32) + v509
	if v451 <= v452 {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	v514 = int32(2)
	v516 = v434 + (v451+v421)<<(uint(v514)%32)
	v519 = (v422 - v451) << (uint(v514) % 32)
	if v519 == int32(0) {
		v524 = v516
		goto L120
	} else {
		goto L122
	}
L122:
	;
	base.MemoryFill(m, v516, int32(0), v519)
	v524 = v516
	goto L120
L123:
	;
	v568 = v526
	v569 = int32(0)
	v571 = v524
	v572 = v458
	goto L110
L124:
	;
	goto L125
L125:
	;
	v533 = v526
	v534 = int32(0)
	v536 = v524
	goto L126
L126:
	;
	v551 = int32(4)
	v552 = v536 - v551
	v555 = v533 - v551
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4)))
	v557 = v556 + v534
	v559 = int32(0)
	v560 = v559 - v557
	if v560 < v559 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	v568 = v555
	v569 = v566
	v571 = v552
	v572 = v458
	goto L110
L128:
	;
	v563 = int32(1000000000) - v557
	goto L130
L129:
	;
	v563 = v560
	goto L130
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4))) = v563
	v566 = int32(base.Ui32(v560) >> (uint(int32(31)) % 32))
	if base.Ui32(v509+v452<<(uint(int32(2))%32)) < base.Ui32(v555) {
		v533 = v555
		v534 = v566
		v536 = v552
		goto L126
	} else {
		goto L131
	}
L131:
	;
	goto L127
L132:
	;
	v587 = v568
	v588 = v569
	v590 = v571
	v591 = v572
	goto L135
L133:
	;
	v625 = v569
	v627 = v571
	v628 = v572
	goto L134
L134:
	;
	if v625 == int32(0) {
		v687 = v627
		v688 = v628
		goto L141
	} else {
		goto L142
	}
L135:
	;
	v605 = int32(4)
	v606 = v590 - v605
	v608 = v591 - v605
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 4)))
	v611 = v587 - v605
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 0, 4)))
	v614 = v609 - (v612 + v588)
	if v614 < int32(0) {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v625 = v622
	v627 = v606
	v628 = v608
	goto L134
L137:
	;
	v619 = v614 + int32(1000000000)
	goto L139
L138:
	;
	v619 = v614
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4))) = v619
	v622 = int32(base.Ui32(v614) >> (uint(int32(31)) % 32))
	if base.Ui32(v409) < base.Ui32(v611) {
		v587 = v611
		v588 = v622
		v590 = v606
		v591 = v608
		goto L135
	} else {
		goto L140
	}
L140:
	;
	goto L136
L141:
	;
	if base.Ui32(v407) < base.Ui32(v688) {
		goto L152
	} else {
		goto L153
	}
L142:
	;
	if base.Ui32(v628) <= base.Ui32(v407) {
		v687 = v627
		v688 = v628
		goto L141
	} else {
		goto L143
	}
L143:
	;
	v650 = v627
	v651 = v628 - int32(4)
	goto L144
L144:
	;
	v666 = v650 - int32(4)
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 4)))
	if v669 <= int32(0) {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	v687 = v666
	v688 = v676 + int32(4)
	goto L141
L146:
	;
	goto L145
L147:
	;
	v672 = int32(999999999)
	goto L149
L148:
	;
	v672 = int32(-1)
	goto L149
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 4))) = v672 + v669
	v676 = v651 - int32(4)
	if int32(0) < v669 {
		goto L146
	} else {
		goto L150
	}
L150:
	;
	if base.Ui32(v407) < base.Ui32(v651) {
		v650 = v666
		v651 = v676
		goto L144
	} else {
		goto L151
	}
L151:
	;
	goto L146
L152:
	;
	v706 = v687
	v707 = v688
	goto L155
L153:
	;
	v731 = v687
	goto L154
L154:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v746) < base.Ui32(v731) {
		goto L158
	} else {
		goto L159
	}
L155:
	;
	v721 = int32(4)
	v722 = v706 - v721
	v724 = v707 - v721
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4))) = v725
	if base.Ui32(v407) < base.Ui32(v724) {
		v706 = v722
		v707 = v724
		goto L155
	} else {
		goto L157
	}
L156:
	;
	v731 = v722
	goto L154
L157:
	;
	goto L156
L158:
	;
	v751 = v731
	goto L161
L159:
	;
	goto L160
L160:
	;
	v808 = v423
	goto L4
L161:
	;
	v767 = v751 - int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 0, 4))) = int32(0)
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v770) < base.Ui32(v767) {
		v751 = v767
		goto L161
	} else {
		goto L163
	}
L162:
	;
	goto L160
L163:
	;
	goto L162
}
func F_decimal_div(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v108 int32
	_ = v108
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
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v210 int32
	_ = v210
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v424 int32
	_ = v424
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v546 int32
	_ = v546
	var v554 int32
	_ = v554
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v596 int32
	_ = v596
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v653 int32
	_ = v653
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v679 int32
	_ = v679
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v710 int64
	_ = v710
	var v713 int64
	_ = v713
	var v716 int64
	_ = v716
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v737 int32
	_ = v737
	var v746 int32
	_ = v746
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v773 int64
	_ = v773
	var v775 int64
	_ = v775
	var v777 int64
	_ = v777
	var v780 int64
	_ = v780
	var v782 int64
	_ = v782
	var v786 int64
	_ = v786
	var v787 int64
	_ = v787
	var v790 int64
	_ = v790
	var v793 int64
	_ = v793
	var v797 int64
	_ = v797
	var v807 int64
	_ = v807
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v844 int64
	_ = v844
	var v845 int64
	_ = v845
	var v846 int64
	_ = v846
	var v847 int64
	_ = v847
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v863 int32
	_ = v863
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v883 int32
	_ = v883
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v920 int32
	_ = v920
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v948 int64
	_ = v948
	var v967 int32
	_ = v967
	var v969 int32
	_ = v969
	var v973 int32
	_ = v973
	var v1250 int32
	_ = v1250
	var v1294 int32
	_ = v1294
	v5 = int32(0)
	v31 = m.G0
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v5 < v34 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v1294
L2:
	;
	v37 = int32(8)
	goto L4
L3:
	;
	v37 = v5
	goto L4
L4:
	;
	v38 = v37 + v34
	v40 = base.I32_rem_s(v38, int32(9))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v43 = int32(0)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v43 < v44 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v47 = int32(8)
	goto L7
L6:
	;
	v47 = v43
	goto L7
L7:
	;
	v49 = int32(9)
	v50 = base.I32_div_s(v47+v44, v49)
	v52 = v50 * v49
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v54 = v52 + v53
	v56 = v54 - int32(1)
	v58 = base.I32_rem_s(v56, v49)
	v59 = int32(4)
	if v54 <= int32(0) {
		v1250 = v59
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v1294 = v1250
	goto L1
L9:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	if v64 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	if v54+(v58^int32(-1)) <= int32(0) {
		v1250 = v59
		goto L8
	} else {
		goto L13
	}
L11:
	;
	v127 = v54
	v128 = v56
	v129 = v63
	v132 = v64
	goto L12
L12:
	;
	v151 = v38 - v40
	v152 = v151 + v41
	v154 = base.I32_rem_u_s(v128, int32(9))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154<<(uint(int32(2))%32))), 16037152, 4)))
	if v132 < v157 {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v83 = v53 + v52 - v58 + int32(8)
	v86 = v63 + int32(4)
	goto L14
L14:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	if v108 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v127 = v83 - int32(9)
	v128 = v83 - int32(10)
	v129 = v86
	v132 = v108
	goto L12
L16:
	;
	v113 = int32(9)
	v114 = v83 - v113
	if v113 < v114 {
		v83 = v114
		v86 = v86 + int32(4)
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	v1250 = v59
	goto L8
L20:
	;
	v162 = base.I32_div_u_s(v128, int32(9))
	v173 = v128<<(uint(int32(2))%32) - v162*int32(36) + int32(16037148)
	v174 = v127
	goto L23
L21:
	;
	v210 = v127
	goto L22
L22:
	;
	v235 = v152 - int32(1)
	v237 = base.I32_rem_s(v235, int32(9))
	if v152 <= int32(0) {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	v199 = v174 - int32(1)
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	if v132 < v200 {
		v173 = v173 - int32(4)
		v174 = v199
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v210 = v199
	goto L22
L25:
	;
	goto L24
L26:
	;
	v364 = base.I32_rem_u_s(v338, int32(9))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364<<(uint(int32(2))%32))), 16037152, 4)))
	if v342 < v367 {
		goto L39
	} else {
		goto L40
	}
L27:
	;
	v338 = v258
	v342 = v283
	v343 = v258 + int32(1)
	v345 = v265
	goto L26
L28:
	;
	goto L37
L29:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v240 != 0 {
		v338 = v235
		v342 = v240
		v343 = v152
		v345 = v62
		goto L26
	} else {
		goto L30
	}
L30:
	;
	if v152+(v237^int32(-1)) <= int32(0) {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v258 = v41 + v38 - v40 - v237 - int32(2)
	v265 = v62 + int32(4)
	goto L32
L32:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	if v283 != 0 {
		goto L27
	} else {
		goto L34
	}
L33:
	;
	goto L28
L34:
	;
	v288 = int32(9)
	if v288 < v258+int32(1) {
		v258 = v258 - v288
		v265 = v265 + int32(4)
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L37:
	;
	goto L38
L38:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v324 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = v324
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v324)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
	v1294 = v324
	goto L1
L39:
	;
	v372 = base.I32_div_u_s(v338, int32(9))
	v383 = v338<<(uint(int32(2))%32) - v372*int32(36) + int32(16037148)
	v388 = v343
	goto L42
L40:
	;
	v424 = v343
	goto L41
L41:
	;
	v446 = v151 + v52
	v447 = l3 + v34 + v44 - v446
	v448 = int32(0)
	v454 = v424 - v151 + (v52 - v210) + base.B2i32(v132 <= v342)
	if v454 < v448 {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	v409 = v388 - int32(1)
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	if v342 < v410 {
		v383 = v383 - int32(4)
		v388 = v409
		goto L42
	} else {
		goto L44
	}
L43:
	;
	v424 = v409
	goto L41
L44:
	;
	goto L43
L45:
	;
	if v448 < v447 {
		goto L52
	} else {
		goto L53
	}
L46:
	;
	v457 = int32(0)
	v461 = base.I32_div_u_s(v457-v454, int32(9))
	v470 = v457 - v461
	v471 = v457
	goto L45
L47:
	;
	goto L48
L48:
	;
	if v454 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v466 = int32(8)
	goto L51
L50:
	;
	v466 = int32(0)
	goto L51
L51:
	;
	v469 = base.I32_div_u_s(v466+v454, int32(9))
	v470 = v454
	v471 = v469
	goto L45
L52:
	;
	v473 = v447
	goto L54
L53:
	;
	v473 = int32(0)
	goto L54
L54:
	;
	goto L57
L55:
	;
	v615 = int32(0)
	if v615 < v424 {
		goto L80
	} else {
		goto L81
	}
L57:
	;
	goto L58
L58:
	;
	v487 = int32(0)
	v490 = v473 + v446
	if v487 < v490 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v510 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v512 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v508 * v512
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v507 * v512
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(base.B2i32(v511 != v510))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v507|v508 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L63:
	;
	v493 = int32(8)
	goto L65
L64:
	;
	v493 = v487
	goto L65
L65:
	;
	v496 = base.I32_div_s(v493+v490, int32(9))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v498 < v471+v496 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	if v498 < v471 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	v505 = v496
	v506 = v487
	goto L68
L68:
	;
	v507 = v471
	v508 = v505
	v509 = v506
	goto L62
L69:
	;
	v507 = v498
	v508 = int32(0)
	v509 = int32(2)
	goto L62
L70:
	;
	goto L71
L71:
	;
	v505 = v498 - v471
	v506 = int32(1)
	goto L68
L72:
	;
	v524 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4))) = v524
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v524)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
	v1294 = v524
	goto L1
L73:
	;
	goto L74
L74:
	;
	v533 = int32(2)
	v538 = v520 + v507<<(uint(v533)%32) + v508<<(uint(v533)%32)
	if int32(0) <= v470 {
		v596 = v520
		goto L55
	} else {
		goto L75
	}
L75:
	;
	v546 = v470
	v554 = v520
	goto L76
L76:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v571+v572<<(uint(int32(2))%32)) <= base.Ui32(v554) {
		v596 = v554
		goto L55
	} else {
		goto L78
	}
L77:
	;
	v596 = v580
	goto L55
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 4))) = int32(0)
	v580 = v554 + int32(4)
	v582 = v546 + int32(1)
	if v582 != 0 {
		v546 = v582
		v554 = v580
		goto L76
	} else {
		goto L79
	}
L79:
	;
	goto L77
L80:
	;
	v618 = int32(8)
	goto L82
L81:
	;
	v618 = v615
	goto L82
L82:
	;
	v621 = base.I32_div_s(v618+v424, int32(9))
	v624 = v473 + v50*int32(18)
	v626 = int32(0)
	if v626 <= v624 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v629 = int32(8)
	goto L85
L84:
	;
	v629 = v626
	goto L85
L85:
	;
	v634 = base.I32_div_s(v624+v629+int32(1), int32(9))
	v635 = v621 + v634
	if v635 <= int32(2) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v638 = int32(2)
	goto L88
L87:
	;
	v638 = v635
	goto L88
L88:
	;
	v640 = v638 + int32(1)
	v641 = int32(2)
	v647 = v31 - (v640<<(uint(v641)%32)+int32(15))&int32(-16)
	v649 = v621 << (uint(v641) % 32)
	if v649 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	base.MemoryCopy(m, v647, v345, v649)
	goto L91
L90:
	;
	goto L91
L91:
	;
	v653 = (v640 - v621) << (uint(int32(2)) % 32)
	if v653 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	base.MemoryFill(m, v649+v647, int32(0), v653)
	goto L94
L93:
	;
	goto L94
L94:
	;
	v658 = int32(0)
	if v658 < v210 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v661 = int32(8)
	goto L97
L96:
	;
	v661 = v658
	goto L97
L97:
	;
	v664 = base.I32_div_s(v661+v210, int32(9))
	v679 = v664 << (uint(int32(2)) % 32)
	goto L98
L98:
	;
	v698 = v679 - int32(4)
	v699 = v698 + v129
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 4)))
	if v700 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v708 = base.I32_div_s(int32(1000000000), v705+int32(1))
	v709 = v708 * v705
	v710 = base.I64_extend_i32_s(v708)
	if int32(0) < v698 {
		goto L104
	} else {
		goto L105
	}
L100:
	;
	if base.Ui32(v129) <= base.Ui32(v699) {
		v679 = v698
		goto L98
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	goto L99
L103:
	;
	goto L102
L104:
	;
	v713 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4))))
	v716 = base.I64_div_s(v713*v710, int64(1000000000))
	v719 = v709 + base.I32_wrap_i64(v716)
	goto L106
L105:
	;
	v719 = v709
	goto L106
L106:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 0, 4)))
	v722 = base.B2i32(v720 < v705)
	if v720 < v705 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v723 = v720
	goto L109
L108:
	;
	v723 = int32(0)
	goto L109
L109:
	;
	if v720 < v705 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v726 = int32(4)
	goto L112
L111:
	;
	v726 = int32(0)
	goto L112
L112:
	;
	if base.Ui32(v538) <= base.Ui32(v596) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	v1250 = v509
	goto L8
L114:
	;
	goto L113
L115:
	;
	goto L116
L116:
	;
	v737 = v723
	v746 = v647 + v726
	v750 = v596
	v752 = v726 + v647 + v698
	goto L117
L117:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 4)))
	if v737 != 0 {
		goto L120
	} else {
		goto L121
	}
L118:
	;
	goto L113
L119:
	;
	goto L149
L120:
	;
	v773 = int64(1000000000)
	v775 = base.I64_extend_i32_s(v767) + base.I64_extend_i32_s(v737)*v773
	v777 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 4, 4))))
	v780 = base.I64_div_s(v777*v710, v773)
	v782 = base.I64_div_s(v775*v710+v780, base.I64_extend_i32_s(v719))
	if v773 <= v782 {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	if v768 <= v767 {
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v948 = int64(0)
	goto L119
L123:
	;
	v786 = int64(999999999)
	goto L125
L124:
	;
	v786 = v782
	goto L125
L125:
	;
	if v698 <= int32(0) {
		v807 = v786
		goto L126
	} else {
		goto L127
	}
L126:
	;
	if base.B2i32(base.Ui32(v699+int32(4)) <= base.Ui32(v129)) == int32(0) {
		goto L129
	} else {
		goto L130
	}
L127:
	;
	v787 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))))
	v790 = int64(1000000000)
	v793 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4))))
	v797 = v786 - base.I64_extend_i32_u(base.B2i32((v775-v786*v787)*v790+v777 < v786*v793))
	if v797*v793 <= (v775-v797*v787)*v790+v777 {
		v807 = v797
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v807 = v797 - int64(1)
	goto L126
L129:
	;
	v818 = v698
	v819 = int32(0)
	goto L132
L130:
	;
	goto L131
L131:
	;
	if int32(0) <= v737 {
		v948 = v807
		goto L119
	} else {
		goto L148
	}
L132:
	;
	v844 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v129)), 0, 4))))
	v845 = v807 * v844
	v846 = int64(1000000000)
	v847 = base.I64_div_s(v845, v846)
	v852 = v818 + v746
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 0, 4)))
	v855 = base.I32_wrap_i64(v847*v846-v845) + (v853 - v819)
	v857 = int32(base.Ui32(v855) >> (uint(int32(31)) % 32))
	if v855 < int32(0) {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	if v873 <= v737 {
		v948 = v807
		goto L119
	} else {
		goto L141
	}
L134:
	;
	v863 = v855 + int32(1000000000)
	goto L136
L135:
	;
	v863 = v855
	goto L136
L136:
	;
	if v863 < int32(0) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v870 = v857 + int32(1)
	v871 = v863 + int32(1000000000)
	goto L139
L138:
	;
	v870 = v857
	v871 = v863
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 0, 4))) = v871
	v873 = v870 + base.I32_wrap_i64(v847)
	v874 = int32(4)
	v875 = v818 - v874
	if base.Ui32(v129) < base.Ui32(v129+v875+v874) {
		v818 = v875
		v819 = v873
		goto L132
	} else {
		goto L140
	}
L140:
	;
	goto L133
L141:
	;
	v883 = int32(0)
	v890 = v883
	v892 = v883
	goto L142
L142:
	;
	v915 = v890 + v752
	v916 = v699 + v890
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v916)), 0, 4)))
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 0, 4)))
	v920 = v917 + (v918 + v892)
	v924 = base.B2i32(int32(999999999) < v920)
	if int32(999999999) < v920 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	v948 = v807 - int64(1)
	goto L119
L144:
	;
	v925 = v920 - int32(1000000000)
	goto L146
L145:
	;
	v925 = v920
	goto L146
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 0, 4))) = v925
	if base.Ui32(v129) < base.Ui32(v916) {
		v890 = v890 - int32(4)
		v892 = v924
		goto L142
	} else {
		goto L147
	}
L147:
	;
	goto L143
L148:
	;
	v948 = v807 - int64(1)
	goto L119
L149:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 0, 4))) = uint32(v948)
	goto L151
L151:
	;
	v967 = int32(4)
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 4)))
	v973 = v750 + v967
	if base.Ui32(v973) < base.Ui32(v538) {
		v737 = v969
		v746 = v746 + v967
		v750 = v973
		v752 = v752 + v967
		goto L117
	} else {
		goto L152
	}
L152:
	;
	goto L118
}
