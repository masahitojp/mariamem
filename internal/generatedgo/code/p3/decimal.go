package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_decimal_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v77 int32
	_ = v77
	var v93 int32
	_ = v93
	var v106 int32
	_ = v106
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v150 int32
	_ = v150
	var v164 int32
	_ = v164
	var v178 int32
	_ = v178
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v209 int32
	_ = v209
	var v221 int32
	_ = v221
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v250 int32
	_ = v250
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v370 int32
	_ = v370
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v400 int32
	_ = v400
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
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v664 int32
	_ = v664
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v674 int32
	_ = v674
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v729 int32
	_ = v729
	var v744 int32
	_ = v744
	var v749 int32
	_ = v749
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v806 int32
	_ = v806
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
	v7 = int32(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v7 < v24 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	v808 = F_do_add(m, l0, l1, l2)
	mBase = m.M
	return v808
L4:
	;
	return v806
L5:
	;
	v27 = int32(8)
	goto L7
L6:
	;
	v27 = v7
	goto L7
L7:
	;
	v30 = base.I32_div_s(v27+v24, int32(9))
	v32 = int32(0)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v32 < v33 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v36 = int32(8)
	goto L10
L9:
	;
	v36 = v32
	goto L10
L10:
	;
	v39 = base.I32_div_s(v36+v33, int32(9))
	v41 = int32(0)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v41 < v42 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v45 = int32(8)
	goto L13
L12:
	;
	v45 = v41
	goto L13
L13:
	;
	v46 = v45 + v42
	v48 = base.I32_div_s(v46, int32(9))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v54 = int32(0)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v54 < v55 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v58 = int32(8)
	goto L16
L15:
	;
	v58 = v54
	goto L16
L16:
	;
	v59 = v58 + v55
	v61 = base.I32_div_s(v59, int32(9))
	v64 = v52 + v61<<(uint(int32(2))%32)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	if v65 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if v59 < int32(9) {
		v106 = v52
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v127 = v52
	v130 = v61
	goto L19
L19:
	;
	v135 = v48<<(uint(int32(2))%32) + v51
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if v136 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L20:
	;
	v127 = v106
	v130 = (v64 - v106) >> (uint(int32(2)) % 32)
	goto L19
L21:
	;
	v77 = v52 + int32(4)
	goto L22
L22:
	;
	if base.Ui32(v64) <= base.Ui32(v77) {
		v106 = v77
		goto L20
	} else {
		goto L24
	}
L23:
	;
	v106 = v77
	goto L20
L24:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if v93 == int32(0) {
		v77 = v77 + int32(4)
		goto L22
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	if v46 < int32(9) {
		v178 = v51
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v194 = v48
	v199 = v51
	goto L28
L28:
	;
	if v130 < v194 {
		goto L38
	} else {
		goto L39
	}
L29:
	;
	v194 = (v135 - v178) >> (uint(int32(2)) % 32)
	v199 = v178
	goto L28
L30:
	;
	v150 = v51 + int32(4)
	goto L31
L31:
	;
	if base.Ui32(v135) <= base.Ui32(v150) {
		v178 = v150
		goto L29
	} else {
		goto L33
	}
L32:
	;
	v178 = v150
	goto L29
L33:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	if v164 == int32(0) {
		v150 = v150 + int32(4)
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if l2 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L36:
	;
	v221 = v39<<(uint(int32(2))%32) - int32(4)
	goto L42
L37:
	;
	v370 = v39
	v379 = v209
	v380 = v30
	goto L35
L38:
	;
	v209 = int32(1)
	goto L37
L39:
	;
	goto L40
L40:
	;
	if v194 == v130 {
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v209 = v7
	goto L37
L42:
	;
	v232 = v64 + v221
	v233 = base.B2i32(base.Ui32(v232) < base.Ui32(v127))
	if v233 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v250 = v30<<(uint(int32(2))%32) - int32(4)
	goto L48
L44:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	if v238 == int32(0) {
		v221 = v221 - int32(4)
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
	v264 = v135 + v250
	v265 = base.B2i32(base.Ui32(v264) < base.Ui32(v199))
	if v265 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v274 = int32(2)
	v276 = int32(1)
	v277 = v250>>(uint(v274)%32) + v276
	v281 = v221>>(uint(v274)%32) + v276
	if base.Ui32(v232) < base.Ui32(v127) {
		goto L57
	} else {
		goto L58
	}
L50:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	if v270 == int32(0) {
		v250 = v250 - int32(4)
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
	if v329 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L55:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	v370 = v281
	v379 = base.B2i32(v349 < v348)
	v380 = v277
	goto L35
L56:
	;
	if v328 != 0 {
		goto L54
	} else {
		goto L66
	}
L57:
	;
	v315 = v199
	v316 = v127
	v328 = v233
	v329 = v265
	goto L56
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(v264) < base.Ui32(v199) {
		v315 = v199
		v316 = v127
		v328 = v233
		v329 = v265
		goto L56
	} else {
		goto L60
	}
L60:
	;
	v287 = v199
	v288 = v127
	goto L61
L61:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	if v302 != v303 {
		v333 = v287
		v334 = v288
		goto L55
	} else {
		goto L63
	}
L62:
	;
	v315 = v306
	v316 = v309
	v328 = v310
	v329 = v307
	goto L56
L63:
	;
	v305 = int32(4)
	v306 = v287 + v305
	v307 = base.B2i32(base.Ui32(v264) < base.Ui32(v306))
	v309 = v288 + v305
	v310 = base.B2i32(base.Ui32(v232) < base.Ui32(v309))
	if base.Ui32(v232) < base.Ui32(v309) {
		v315 = v306
		v316 = v309
		v328 = v310
		v329 = v307
		goto L56
	} else {
		goto L64
	}
L64:
	;
	if base.Ui32(v306) <= base.Ui32(v264) {
		v287 = v306
		v288 = v309
		goto L61
	} else {
		goto L65
	}
L65:
	;
	goto L62
L66:
	;
	if v329 != 0 {
		v370 = v281
		v379 = v7
		v380 = v277
		goto L35
	} else {
		goto L67
	}
L67:
	;
	v333 = v315
	v334 = v316
	goto L55
L68:
	;
	v370 = v281
	v379 = int32(1)
	v380 = v277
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
	v806 = int32(0)
	goto L4
L72:
	;
	goto L73
L73:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v358 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))) = v358
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v358)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
	v806 = v358
	goto L4
L74:
	;
	if v379 == v383&int32(255) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L76
L76:
	;
	if v30 < v39 {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	v391 = int32(1)
	goto L79
L78:
	;
	v391 = int32(-1)
	goto L79
L79:
	;
	v806 = v391
	goto L4
L80:
	;
	v393 = v39
	goto L82
L81:
	;
	v393 = v30
	goto L82
L82:
	;
	if v379 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v401)
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v413 = base.B2i32(v404+v393 <= v411)
	if v404+v393 <= v411 {
		v419 = v404
		v420 = v393
		v421 = int32(0)
		goto L87
	} else {
		goto L88
	}
L84:
	;
	v400 = l0
	v401 = v383
	v402 = l1
	v403 = v380
	v404 = v130
	v405 = v127
	v406 = v370
	v407 = v199
	v408 = v194
	goto L83
L85:
	;
	goto L86
L86:
	;
	v400 = l1
	v401 = base.B2i32(v383&int32(255) == int32(0))
	v402 = l0
	v403 = v370
	v404 = v194
	v405 = v199
	v406 = v380
	v407 = v127
	v408 = v130
	goto L83
L87:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 4, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v419 * int32(9)
	if v422 < v423 {
		goto L92
	} else {
		goto L93
	}
L88:
	;
	if v411 < v404 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v419 = v411
	v420 = int32(0)
	v421 = int32(2)
	goto L87
L90:
	;
	goto L91
L91:
	;
	v419 = v404
	v420 = v411 - v404
	v421 = int32(1)
	goto L87
L92:
	;
	v428 = v423
	goto L94
L93:
	;
	v428 = v422
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v428
	v430 = int32(2)
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v434 = v419 << (uint(v430) % 32)
	if v413 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v439 = v420 * int32(9)
	if v439 < v428 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	v449 = v403
	v450 = v406
	v451 = v408
	goto L97
L97:
	;
	v452 = v432 + v434 + v420<<(uint(v430)%32)
	v453 = v434 + v405
	v456 = v453 + v450<<(uint(int32(2))%32)
	if v449 < v450 {
		goto L111
	} else {
		goto L112
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v439
	goto L100
L99:
	;
	goto L100
L100:
	;
	if v408 < v419 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v443 = v408
	goto L103
L102:
	;
	v443 = v419
	goto L103
L103:
	;
	if v406 < v420 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v445 = v406
	goto L106
L105:
	;
	v445 = v420
	goto L106
L106:
	;
	if v403 < v420 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v447 = v403
	goto L109
L108:
	;
	v447 = v420
	goto L109
L109:
	;
	v449 = v447
	v450 = v445
	v451 = v443
	goto L97
L110:
	;
	if base.Ui32(v407) < base.Ui32(v566) {
		goto L132
	} else {
		goto L133
	}
L111:
	;
	v458 = int32(2)
	v459 = v449 << (uint(v458) % 32)
	if v420 <= v450 {
		v475 = v452
		goto L114
	} else {
		goto L115
	}
L112:
	;
	goto L113
L113:
	;
	v505 = int32(2)
	v507 = v407 + v451<<(uint(v505)%32)
	if v420 <= v449 {
		v522 = v452
		goto L120
	} else {
		goto L121
	}
L114:
	;
	v482 = v475
	v483 = v456
	goto L117
L115:
	;
	v465 = int32(2)
	v467 = v432 + (v419+v450)<<(uint(v465)%32)
	v470 = (v420 - v450) << (uint(v465) % 32)
	if v470 == int32(0) {
		v475 = v467
		goto L114
	} else {
		goto L116
	}
L116:
	;
	base.MemoryFill(m, v467, int32(0), v470)
	v475 = v467
	goto L114
L117:
	;
	v497 = int32(4)
	v498 = v482 - v497
	v500 = v483 - v497
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 4))) = v501
	if base.Ui32(v453+v459) < base.Ui32(v500) {
		v482 = v498
		v483 = v500
		goto L117
	} else {
		goto L119
	}
L118:
	;
	v566 = v407 + v451<<(uint(v458)%32) + v459
	v567 = int32(0)
	v569 = v498
	v570 = v500
	goto L110
L119:
	;
	goto L118
L120:
	;
	v524 = v449<<(uint(v505)%32) + v507
	if v449 <= v450 {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	v512 = int32(2)
	v514 = v432 + (v449+v419)<<(uint(v512)%32)
	v517 = (v420 - v449) << (uint(v512) % 32)
	if v517 == int32(0) {
		v522 = v514
		goto L120
	} else {
		goto L122
	}
L122:
	;
	base.MemoryFill(m, v514, int32(0), v517)
	v522 = v514
	goto L120
L123:
	;
	v566 = v524
	v567 = int32(0)
	v569 = v522
	v570 = v456
	goto L110
L124:
	;
	goto L125
L125:
	;
	v531 = v524
	v532 = int32(0)
	v534 = v522
	goto L126
L126:
	;
	v549 = int32(4)
	v550 = v534 - v549
	v553 = v531 - v549
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 4)))
	v555 = v554 + v532
	v557 = int32(0)
	v558 = v557 - v555
	if v558 < v557 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	v566 = v553
	v567 = v564
	v569 = v550
	v570 = v456
	goto L110
L128:
	;
	v561 = int32(1000000000) - v555
	goto L130
L129:
	;
	v561 = v558
	goto L130
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4))) = v561
	v564 = int32(base.Ui32(v558) >> (uint(int32(31)) % 32))
	if base.Ui32(v507+v450<<(uint(int32(2))%32)) < base.Ui32(v553) {
		v531 = v553
		v532 = v564
		v534 = v550
		goto L126
	} else {
		goto L131
	}
L131:
	;
	goto L127
L132:
	;
	v585 = v566
	v586 = v567
	v588 = v569
	v589 = v570
	goto L135
L133:
	;
	v623 = v567
	v625 = v569
	v626 = v570
	goto L134
L134:
	;
	if v623 == int32(0) {
		v685 = v625
		v686 = v626
		goto L141
	} else {
		goto L142
	}
L135:
	;
	v603 = int32(4)
	v604 = v588 - v603
	v606 = v589 - v603
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4)))
	v609 = v585 - v603
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 4)))
	v612 = v607 - (v610 + v586)
	if v612 < int32(0) {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v623 = v620
	v625 = v604
	v626 = v606
	goto L134
L137:
	;
	v617 = v612 + int32(1000000000)
	goto L139
L138:
	;
	v617 = v612
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4))) = v617
	v620 = int32(base.Ui32(v612) >> (uint(int32(31)) % 32))
	if base.Ui32(v407) < base.Ui32(v609) {
		v585 = v609
		v586 = v620
		v588 = v604
		v589 = v606
		goto L135
	} else {
		goto L140
	}
L140:
	;
	goto L136
L141:
	;
	if base.Ui32(v405) < base.Ui32(v686) {
		goto L152
	} else {
		goto L153
	}
L142:
	;
	if base.Ui32(v626) <= base.Ui32(v405) {
		v685 = v625
		v686 = v626
		goto L141
	} else {
		goto L143
	}
L143:
	;
	v648 = v625
	v649 = v626 - int32(4)
	goto L144
L144:
	;
	v664 = v648 - int32(4)
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 0, 4)))
	if v667 <= int32(0) {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	v685 = v664
	v686 = v674 + int32(4)
	goto L141
L146:
	;
	goto L145
L147:
	;
	v670 = int32(999999999)
	goto L149
L148:
	;
	v670 = int32(-1)
	goto L149
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 4))) = v670 + v667
	v674 = v649 - int32(4)
	if int32(0) < v667 {
		goto L146
	} else {
		goto L150
	}
L150:
	;
	if base.Ui32(v405) < base.Ui32(v649) {
		v648 = v664
		v649 = v674
		goto L144
	} else {
		goto L151
	}
L151:
	;
	goto L146
L152:
	;
	v704 = v685
	v705 = v686
	goto L155
L153:
	;
	v729 = v685
	goto L154
L154:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v744) < base.Ui32(v729) {
		goto L158
	} else {
		goto L159
	}
L155:
	;
	v719 = int32(4)
	v720 = v704 - v719
	v722 = v705 - v719
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 0, 4))) = v723
	if base.Ui32(v405) < base.Ui32(v722) {
		v704 = v720
		v705 = v722
		goto L155
	} else {
		goto L157
	}
L156:
	;
	v729 = v720
	goto L154
L157:
	;
	goto L156
L158:
	;
	v749 = v729
	goto L161
L159:
	;
	goto L160
L160:
	;
	v806 = v421
	goto L4
L161:
	;
	v765 = v749 - int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 0, 4))) = int32(0)
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v768) < base.Ui32(v765) {
		v749 = v765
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
