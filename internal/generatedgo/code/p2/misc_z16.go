package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z16acl_authenticateP3THDj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int64
	_ = v57
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int64
	_ = v84
	var v96 int64
	_ = v96
	var v102 int64
	_ = v102
	var v105 int64
	_ = v105
	var v116 int64
	_ = v116
	var v124 int64
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int64
	_ = v267
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int64
	_ = v324
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v392 int32
	_ = v392
	var v403 int32
	_ = v403
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v445 int32
	_ = v445
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v463 int32
	_ = v463
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v504 int32
	_ = v504
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v569 int32
	_ = v569
	var v575 int32
	_ = v575
	var v576 int64
	_ = v576
	var v580 int32
	_ = v580
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v628 int32
	_ = v628
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v644 int32
	_ = v644
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v673 int64
	_ = v673
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v682 int64
	_ = v682
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v707 int32
	_ = v707
	var v722 int32
	_ = v722
	v12 = m.G0
	v14 = v12 - int32(1824)
	m.G0 = v14
	base.MemoryFill(m, v14+int32(92), int32(0), int32(1116))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1168, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4))) = int32(10281)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4))) = int32(10282)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1208, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = int32(10283)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1148, 4))) = l0
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1140, 4))) = v33
	v35 = F_strlen(m, v33)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1144, 4))) = v35
	if l1 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v14 + int32(1824)
	return v722
L2:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1152, 4)))
	if v291 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1196, 8))) = int64(4294967297)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v40 = F_strlen(m, v39)
	mBase = m.M
	v41 = v40 + v39
	goto L6
L4:
	;
	goto L5
L5:
	;
	v274 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10432, 1))) = uint8(v274)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559340, 0, 4)))
	v280 = F__ZL12do_auth_onceP3THDPK25st_mysql_const_lex_stringP9MPVIO_EXT(m, l0, v277, v14+int32(80))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L10
	} else {
		goto L79
	}
L6:
	;
	v43 = v41 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1820, 4))) = v43
	v45 = l1 + v39
	if base.Ui32(v45) <= base.Ui32(v43) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 188, 4)))
	F_my_message(m, int32(1047), v50, int32(0))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7192, 8)))
	if v57&int64(32768) == int64(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	return int32(0)
L11:
	;
	v722 = int32(1)
	goto L1
L12:
	;
	if base.Ui32(v45) <= base.Ui32(v162) {
		goto L44
	} else {
		goto L45
	}
L13:
	;
	v62 = F_strlen(m, v43)
	mBase = m.M
	v162 = v62 + v43 + int32(1)
	goto L12
L14:
	;
	goto L15
L15:
	;
	if v57&int64(2097152) != int64(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if base.Ui32(v144) < base.Ui32(v147) {
		goto L40
	} else {
		goto L41
	}
L17:
	;
	v71 = v14 + int32(1820)
	v72 = v45 - v43
	if v72 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	goto L19
L19:
	;
	v140 = v41 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1820, 4))) = v140
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
	v144 = v45 - v140
	v145 = v140
	v147 = v143
	goto L16
L20:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1820, 4)))
	if v125 != 0 {
		goto L35
	} else {
		goto L36
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(0)
	v124 = int64(0)
	goto L20
L22:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if base.Ui32(v78) <= base.Ui32(int32(250)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v77 + int32(1)
	v84 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	v124 = v84
	goto L20
L24:
	;
	goto L25
L25:
	;
	switch v78 - int32(251) {
	case 0:
		goto L29
	case 1:
		goto L28
	case 2:
		goto L27
	default:
		goto L26
	}
L26:
	;
	if base.Ui32(v72) < base.Ui32(int32(9)) {
		goto L21
	} else {
		goto L32
	}
L27:
	;
	if base.Ui32(v72) < base.Ui32(int32(4)) {
		goto L21
	} else {
		goto L31
	}
L28:
	;
	if base.Ui32(v72) < base.Ui32(int32(3)) {
		goto L21
	} else {
		goto L30
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v77 + int32(1)
	v124 = int64(4294967295)
	goto L20
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v77 + int32(3)
	v96 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 2))))
	v124 = v96
	goto L20
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v77 + int32(4)
	v102 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 2))))
	v105 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+int32(3))), 0, 1))))
	v124 = v102 | v105<<(uint(int64(16))%64)
	goto L20
L32:
	;
	if v78 != int32(254) {
		goto L21
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v77 + int32(9)
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 8)))
	v124 = v116
	goto L20
L34:
	;
	v144 = v126
	v145 = v125
	v147 = base.I32_wrap_i64(v124)
	goto L16
L35:
	;
	v126 = v45 - v125
	if base.Ui64(v124) <= base.Ui64(base.I64_extend_i32_s(v126)) {
		goto L34
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 188, 4)))
	F_my_message(m, int32(1047), v133, int32(0))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L10
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	v722 = int32(1)
	goto L1
L40:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 188, 4)))
	F_my_message(m, int32(1047), v152, int32(0))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L10
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v162 = v147 + v145
	goto L12
L43:
	;
	v722 = int32(1)
	goto L1
L44:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 188, 4)))
	F_my_message(m, int32(1047), v167, int32(0))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L10
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v172 = F_strlen(m, v162)
	mBase = m.M
	v173 = v162 + v172
	if base.Ui32(v173+int32(2)) < base.Ui32(v45) {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	v722 = int32(1)
	goto L1
L48:
	;
	v256 = int32(16784344)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v258 == v259 {
		goto L75
	} else {
		goto L76
	}
L49:
	;
	v722 = int32(1)
	goto L1
L50:
	;
	v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 1, 2))))
	v178 = F__Z23thd_init_client_charsetP3THDj(m, l0, v177)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L10
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v188 = F_my_convert(m, v14+int32(1616), int32(201), v184, v162, v172, v185, v14+int32(1212))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L10
	} else {
		goto L55
	}
L53:
	;
	if v178 != 0 {
		goto L49
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v201 = F_my_convert(m, v14+int32(1216), int32(384), v194, v39, v43+(v39^int32(-1)), v198, v14+int32(1212))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L10
	} else {
		goto L56
	}
L56:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412520, 0, 4)))
	v208 = F_my_strndup(m, v14+int32(1216), v201, int32(16))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L10
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = v208
	if v208 == int32(0) {
		goto L49
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10120, 4))) = int32(0)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	goto L61
L59:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v247 = F_strmake_root(m, v244, v14+int32(1616), v188)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L10
	} else {
		goto L68
	}
L60:
	;
	goto L59
L61:
	;
	v220 = v32 + int32(12)
	v221 = v217
	v222 = int32(383)
	goto L64
L63:
	;
	v238 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))) = uint8(v238)
	goto L60
L64:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))) = uint8(v224)
	if v224 == int32(0) {
		goto L60
	} else {
		goto L66
	}
L65:
	;
	goto L63
L66:
	;
	v228 = int32(1)
	v229 = v220 + v228
	v233 = v222 - v228
	if v233 != 0 {
		v220 = v229
		v221 = v221 + v228
		v222 = v233
		goto L64
	} else {
		goto L67
	}
L67:
	;
	goto L65
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1160, 4))) = v247
	if v247 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v251 = v188
	goto L71
L70:
	;
	v251 = int32(0)
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1164, 4))) = v251
	if v247 != 0 {
		goto L48
	} else {
		goto L72
	}
L72:
	;
	goto L49
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1208, 4))) = int32(0)
	v289 = int32(-1)
	goto L2
L74:
	;
	goto L73
L75:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 4, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v261 == v262 {
		goto L74
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v265 = l0 + int32(5216)
	v266 = F___pthread_mutex_lock(m, v265)
	mBase = m.M
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v267
	v269 = F___pthread_mutex_unlock(m, v265)
	mBase = m.M
	goto L74
L78:
	;
	goto L77
L79:
	;
	v289 = v280
	goto L2
L80:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1136, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10444, 1))) = uint8(v411)
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 4, 4)))
	if v413 != 0 {
		goto L111
	} else {
		goto L112
	}
L81:
	;
	if v383 != int32(-1) {
		goto L107
	} else {
		goto L108
	}
L82:
	;
	v294 = int32(27395984)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395984, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395984, 0, 4))) = v296 + int32(1)
	v383 = v289
	goto L81
L83:
	;
	goto L84
L84:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1208, 4)))
	v302 = base.B2i32(v300 != int32(2))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1192, 4))) = v302
	v304 = int32(-1)
	if v289 == v304 {
		v383 = v304
		goto L81
	} else {
		goto L85
	}
L85:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 136, 4)))
	if base.Ui32(v307) <= base.Ui32(v302) {
		v403 = v289
		goto L80
	} else {
		goto L86
	}
L86:
	;
	goto L87
L87:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 556, 4)))
	if v321 == int32(5) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v403 = v369
	goto L80
L89:
	;
	v324 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 544, 8))) = v324
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 8, 8))) = v324
	v328 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 17, 2))) = uint16(v328)
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 564, 1))))
	if v330 == v328 {
		goto L93
	} else {
		goto L94
	}
L90:
	;
	goto L91
L91:
	;
	v347 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v347)
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v349 == int32(2) {
		goto L99
	} else {
		goto L100
	}
L92:
	;
	goto L91
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 536, 8))) = int64(0)
	goto L95
L94:
	;
	goto L95
L95:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 688, 4)))
	v338 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 80, 4))) = v338
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 16, 1))) = uint8(v338)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 560, 4)))
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 564, 1))))
	if v344 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v345 = v342
	goto L98
L97:
	;
	v345 = v338
	goto L98
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 556, 4))) = v345
	goto L92
L99:
	;
	F__ZN3THD12reset_killedEv(m, l0)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L10
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v354 = m.G1
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+int32(368))), 0, 4)))
	goto L103
L102:
	;
	goto L101
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1208, 4))) = int32(2)
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 132, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1192, 4)))
	v369 = F__ZL12do_auth_onceP3THDPK25st_mysql_const_lex_stringP9MPVIO_EXT(m, l0, v362+v363*int32(24), v14+int32(80))
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L10
	} else {
		goto L104
	}
L104:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1192, 4)))
	v373 = v371 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1192, 4))) = v373
	if v369 == int32(-1) {
		v383 = v304
		goto L81
	} else {
		goto L105
	}
L105:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 136, 4)))
	if base.Ui32(v373) < base.Ui32(v377) {
		goto L87
	} else {
		goto L106
	}
L106:
	;
	goto L88
L107:
	;
	v403 = v383
	goto L80
L108:
	;
	goto L109
L109:
	;
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1204, 1))))
	if v392&int32(1) == int32(0) {
		v403 = v383
		goto L80
	} else {
		goto L110
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1208, 4))) = int32(1)
	v403 = int32(0)
	goto L80
L111:
	;
	if l1 != 0 {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	goto L113
L113:
	;
	if v403 < int32(0) {
		goto L128
	} else {
		goto L129
	}
L114:
	;
	v416 = int32(17)
	goto L116
L115:
	;
	v416 = int32(11)
	goto L116
L116:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1160, 4)))
	if v417 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v419 = v417
	goto L119
L118:
	;
	v419 = int32(8951523)
	goto L119
L119:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 1688, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	if v421 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 128, 4)))
	if base.Ui32(v424) < base.Ui32(int32(6)) {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	v436 = int32(8578553)
	goto L122
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v413
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4))) = v420
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4))) = v419
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4))) = v436
	F__Z17general_log_printP3THD19enum_server_commandPKcz(m, l0, v416, int32(8510142), v14-int32(-64))
	mBase = m.M
	v445 = m.ExcPending
	if v445 != 0 {
		goto L10
	} else {
		goto L126
	}
L123:
	;
	v428 = v424
	goto L125
L124:
	;
	v428 = int32(0)
	goto L125
L125:
	;
	v430 = v428 << (uint(int32(3)) % 32)
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 16017524, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(1216))), 0, 4))) = v431
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 16017520, 4)))
	v436 = v433
	goto L122
L126:
	;
	goto L113
L127:
	;
	v722 = int32(1)
	goto L1
L128:
	;
	v580 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 396, 1))) = uint8(v580)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 1696, 8))) = int64(1099511627775)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 1688, 4))) = int32(8951523)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 1041, 1))) = uint8(v580)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 1712, 1))) = uint8(v580)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 12, 1))) = uint8(v580)
	goto L168
L129:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1208, 4)))
	if v452 == int32(0) {
		goto L128
	} else {
		goto L130
	}
L130:
	;
	v457 = v14 + int32(1216)
	base.MemoryFill(m, v457, int32(0), int32(84))
	goto L131
L131:
	;
	switch v403 - int32(1) {
	case 0:
		v473 = int32(56)
		goto L132
	case 1:
		goto L134
	default:
		goto L133
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473+v457)), 0, 4))) = int32(1)
	goto L141
L133:
	;
	v473 = int32(40)
	goto L132
L134:
	;
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 658, 1))))
	if v463&int32(8) != 0 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v473 = int32(4)
	goto L132
L136:
	;
	goto L137
L137:
	;
	if v463&int32(4) != 0 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v471 = int32(32)
	goto L140
L139:
	;
	v471 = int32(44)
	goto L140
L140:
	;
	v473 = v471
	goto L132
L141:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1148, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 7160, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 8, 4)))
	F__Z15inc_host_errorsPKcP11Host_errors(m, v480, v457)
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v575 = int32(m.ExcTag)
	v576 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	{
		m.ExcTag = uint32(v575)
		m.ExcVals[0] = uint64(v576)
		m.ExcPending = 1
	}
	goto L10
L144:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 556, 4)))
	if v484 == int32(5) {
		goto L127
	} else {
		goto L145
	}
L145:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5444, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7128, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4)))
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10444, 1))))
	if v493 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v494 = int32(12)
	goto L148
L147:
	;
	v494 = int32(8)
	goto L148
L148:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490+v494)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v496
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v488
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v487
	if v493 == int32(2) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v504 = int32(1698)
	goto L151
L150:
	;
	v504 = int32(1045)
	goto L151
L151:
	;
	F_my_error(m, v504, int32(0), v14+int32(32))
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L143
	} else {
		goto L152
	}
L152:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4)))
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10444, 1))))
	if v514 == int32(2) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v517 = int32(2792)
	goto L155
L154:
	;
	v517 = int32(180)
	goto L155
L155:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511+v517)), 0, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5444, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7128, 4)))
	if v514 != 0 {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v524 = int32(12)
	goto L158
L157:
	;
	v524 = int32(8)
	goto L158
L158:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511+v524)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v526
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v521
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v520
	F__Z17general_log_printP3THD19enum_server_commandPKcz(m, l0, int32(11), v519, v14+int32(16))
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L143
	} else {
		goto L159
	}
L159:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3764, 4))) = v535 + int32(1)
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401184, 0, 4)))
	if base.Ui32(v540) < base.Ui32(int32(2)) {
		goto L127
	} else {
		goto L160
	}
L160:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403956, 0, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 60, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 4, 4)))
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 4)))
	v550 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10444, 1))))
	if v550 == int32(2) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v553 = int32(2792)
	goto L163
L162:
	;
	v553 = int32(180)
	goto L163
L163:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547+v553)), 0, 4)))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5444, 4)))
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7128, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 4)))
	if v550 != 0 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v562 = int32(12)
	goto L166
L165:
	;
	v562 = int32(8)
	goto L166
L166:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559+v562)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v564
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v557
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v556
	F__Z17sql_print_warningPKcz(m, v555, v14)
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L143
	} else {
		goto L167
	}
L167:
	;
	goto L127
L168:
	;
	if l1 != 0 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1164, 4)))
	if v609 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L170:
	;
	v592 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7140, 1))))
	if v592&int32(1) != 0 {
		goto L169
	} else {
		goto L171
	}
L171:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 4, 4)))
	v598 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v596, int32(0), 4)))))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 8, 4)))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 0, 4)))
	if base.Ui32(v598) <= base.Ui32(v600) {
		goto L169
	} else {
		goto L172
	}
L172:
	;
	v603 = int32(0)
	F_my_error(m, int32(1040), v603, v603)
	mBase = m.M
	v606 = m.ExcPending
	if v606 != 0 {
		goto L10
	} else {
		goto L173
	}
L173:
	;
	v722 = int32(1)
	goto L1
L174:
	;
	v651 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 654, 1))) = uint8(v651)
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 621, 1))))
	if v653 != 0 {
		goto L183
	} else {
		goto L184
	}
L175:
	;
	v615 = F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb(m, l0, v14+int32(1160), int32(0))
	mBase = m.M
	v616 = m.ExcPending
	if v616 != 0 {
		goto L10
	} else {
		goto L176
	}
L176:
	;
	if v615 == int32(0) {
		goto L174
	} else {
		goto L177
	}
L177:
	;
	if v615 != int32(1044) {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v722 = int32(1)
	goto L1
L179:
	;
	goto L180
L180:
	;
	v622 = int32(1)
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3764, 4))) = v623 + v622
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401184, 0, 4)))
	if base.Ui32(v628) < base.Ui32(int32(2)) {
		v722 = v622
		goto L1
	} else {
		goto L181
	}
L181:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403956, 0, 4)))
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 60, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 4, 4)))
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 0, 4)))
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 176, 4)))
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = v637 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4))) = v637 + int32(1041)
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4))) = v644
	F__Z17sql_print_warningPKcz(m, v636, v14+int32(48))
	mBase = m.M
	v649 = m.ExcPending
	if v649 != 0 {
		goto L10
	} else {
		goto L182
	}
L182:
	;
	v722 = v622
	goto L1
L183:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412520, 0, 4)))
	v659 = F_my_strdup(m, v14+int32(621), int32(0))
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L10
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10064, 8))) = int64(0)
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v665 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 1684, 4))) = v659
	goto L185
L187:
	;
	v673 = int64(0)
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 556, 4)))
	switch v677 - int32(3) {
	case 0:
		goto L194
	default:
		goto L193
	case 2, 3:
		goto L191
	}
L188:
	;
	v668 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 564, 1))))
	if v668 == int32(0) {
		goto L187
	} else {
		goto L189
	}
L189:
	;
	v722 = int32(0)
	goto L1
L190:
	;
	v722 = int32(0)
	goto L1
L191:
	;
	goto L190
L192:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 544, 8))) = v673
	goto L200
L193:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 688, 4)))
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 552, 4))) = v689
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 536, 8))) = v673
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 564, 1))))
	if v694 != 0 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 688, 4)))
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 60, 4)))
	v682 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 536, 8))) = v682 + v673
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 552, 4))) = v681 + v685
	goto L192
L195:
	;
	v695 = int32(3)
	goto L197
L196:
	;
	v695 = int32(1)
	goto L197
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 556, 4))) = v695
	if v694 == int32(0) {
		goto L192
	} else {
		goto L198
	}
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 560, 4))) = int32(3)
	goto L192
L200:
	;
	goto L201
L201:
	;
	v707 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+int32(18))), 0, 1))) = uint8(v707)
	goto L191
}
func F__Z16fil_space_extendP11fil_space_tj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v3)
	v14 = v3
	goto L1
L1:
	;
	v20 = base.AtomicRmwCmpxchg32(m, l0, int32(92), v14, v14+int32(1))
	if v14 != v20 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v27 = v24 & int32(-536870912)
	if v27 == int32(0) {
		v37 = int32(1)
		goto L7
	} else {
		goto L8
	}
L3:
	;
	if base.Ui32(v20) < base.Ui32(int32(536870912)) {
		v14 = v20
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v24 = v14
	goto L5
L5:
	;
	goto L2
L6:
	;
	v24 = v20
	goto L5
L7:
	;
	goto L14
L8:
	;
	if v27 == int32(536870912) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v32 = F__ZN11fil_space_t19acquire_and_prepareEv(m, l0)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v37 = int32(0)
	goto L7
L12:
	;
	return int32(0)
L13:
	;
	v37 = v32
	goto L7
L14:
	;
	v39 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	if v37 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	if v37 != 0 {
		goto L24
	} else {
		goto L25
	}
L16:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L12
	} else {
		goto L23
	}
L17:
	;
	v62 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	goto L15
L18:
	;
	goto L19
L19:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v50 = F__ZL27fil_space_extend_must_retryP11fil_space_tP10fil_node_tjPb(m, l0, v47, l1, v8+int32(15))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	if v50 == int32(0) {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v55 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	goto L19
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	v71 = base.AtomicRmwSub32(m, l0, int32(92), int32(1))
	goto L26
L25:
	;
	goto L26
L26:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))))
	m.G0 = v8 + int32(16)
	return v72
}
func F__Z16fill_all_pluginsP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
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
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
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
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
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
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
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
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v339 int32
	_ = v339
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(48)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = int32(16835432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v4
	v24 = F__Z23get_lookup_field_valuesP3THDP4ItembP10TABLE_LISTP22st_lookup_field_values(m, l0, l2, int32(1), l1, v14+int32(28))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(48)
	return v339
L2:
	;
	return int32(0)
L3:
	;
	if v24 != 0 {
		v339 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if v29 == int32(0) {
		v339 = v4
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v34 = F_my_dir(m, int32(27475520), int32(65536))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L2
	} else {
		goto L9
	}
L8:
	;
	goto L7
L9:
	;
	if v34 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v38 = m.G1
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(368))), 0, 4)))
	goto L13
L11:
	;
	goto L12
L12:
	;
	v52 = v14 + int32(20)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v54 != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(27475520)
	F_my_error(m, int32(1018), int32(0), v14)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	v339 = int32(1)
	goto L1
L15:
	;
	if v28 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v54
	goto L18
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v52
	goto L15
L19:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v327
	goto L97
L20:
	;
	v60 = F__Z17plugin_dl_foreachP3THDPK25st_mysql_const_lex_stringPFcS0_P13st_plugin_intPvES6_(m, l0, int32(0), v16)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L2
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if v140 == int32(0) {
		goto L19
	} else {
		goto L49
	}
L23:
	;
	if v60 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 556, 4)))
	if v63 == int32(5) {
		goto L19
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if v66 == int32(0) {
		goto L19
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	v73 = v4
	v74 = v4
	goto L29
L29:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v73)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v82
	v84 = F_strlen(m, v82)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v84
	v88 = v82 + v84 - int32(3)
	v89 = int32(8542264)
	v90 = int32(0)
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	if v93 == v90 {
		v116 = v89
		v118 = v90
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L19
L31:
	;
	v137 = v74 + int32(1)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if base.Ui32(v137) < base.Ui32(v138) {
		v73 = v73 + int32(8)
		v74 = v137
		goto L29
	} else {
		goto L48
	}
L32:
	;
	if v120-v122 != 0 {
		goto L31
	} else {
		goto L44
	}
L33:
	;
	v120 = F_tolower(m, v118)
	mBase = m.M
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	v122 = F_tolower(m, v121)
	mBase = m.M
	goto L32
L34:
	;
	v98 = v88 + int32(1)
	v99 = v89
	v100 = v93
	goto L35
L35:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	if v103 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v116 = v111
	v118 = v90
	goto L33
L37:
	;
	v116 = v99
	v118 = v100
	goto L33
L38:
	;
	goto L39
L39:
	;
	if v100 == v103 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v110 = int32(1)
	v111 = v99 + v110
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	if v112 != 0 {
		v98 = v98 + v110
		v99 = v111
		v100 = v112
		goto L35
	} else {
		goto L43
	}
L41:
	;
	v107 = F_tolower(m, v100)
	mBase = m.M
	v108 = F_tolower(m, v103)
	mBase = m.M
	if v107 == v108 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v116 = v99
	v118 = v100
	goto L33
L43:
	;
	goto L36
L44:
	;
	v126 = F__Z17plugin_dl_foreachP3THDPK25st_mysql_const_lex_stringPFcS0_P13st_plugin_intPvES6_(m, l0, v14+int32(12), v16)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L2
	} else {
		goto L45
	}
L45:
	;
	if v126 == int32(0) {
		goto L31
	} else {
		goto L46
	}
L46:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 556, 4)))
	if v131 == int32(5) {
		goto L19
	} else {
		goto L47
	}
L47:
	;
	goto L31
L48:
	;
	goto L30
L49:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
	if v144&int32(1) == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v152 = int32(0)
	v156 = v4
	goto L53
L51:
	;
	goto L52
L52:
	;
	v233 = int32(0)
	v236 = v4
	goto L75
L53:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v152)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v163
	v165 = F_strlen(m, v163)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v165
	v169 = v163 + v165 - int32(3)
	v170 = int32(8542264)
	v171 = int32(0)
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))))
	if v174 == v171 {
		v197 = v170
		v199 = v171
		goto L57
	} else {
		goto L58
	}
L54:
	;
	goto L19
L55:
	;
	v226 = v156 + int32(1)
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if base.Ui32(v226) < base.Ui32(v227) {
		v152 = v152 + int32(8)
		v156 = v226
		goto L53
	} else {
		goto L74
	}
L56:
	;
	if v201-v203 != 0 {
		goto L55
	} else {
		goto L68
	}
L57:
	;
	v201 = F_tolower(m, v199)
	mBase = m.M
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	v203 = F_tolower(m, v202)
	mBase = m.M
	goto L56
L58:
	;
	v179 = v169 + int32(1)
	v180 = v170
	v181 = v174
	goto L59
L59:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	if v184 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v197 = v192
	v199 = v171
	goto L57
L61:
	;
	v197 = v180
	v199 = v181
	goto L57
L62:
	;
	goto L63
L63:
	;
	if v181 == v184 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v191 = int32(1)
	v192 = v180 + v191
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
	if v193 != 0 {
		v179 = v179 + v191
		v180 = v192
		v181 = v193
		goto L59
	} else {
		goto L67
	}
L65:
	;
	v188 = F_tolower(m, v181)
	mBase = m.M
	v189 = F_tolower(m, v184)
	mBase = m.M
	if v188 == v189 {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v197 = v180
	v199 = v181
	goto L57
L67:
	;
	goto L60
L68:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403948, 0, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 108, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4)))
	v210 = m.T0[v209].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v206, v163, v165, v28, v143, int32(0))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L2
	} else {
		goto L69
	}
L69:
	;
	if v210 != 0 {
		goto L55
	} else {
		goto L70
	}
L70:
	;
	v214 = F__Z17plugin_dl_foreachP3THDPK25st_mysql_const_lex_stringPFcS0_P13st_plugin_intPvES6_(m, l0, v14+int32(12), v16)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L2
	} else {
		goto L71
	}
L71:
	;
	if v214 == int32(0) {
		goto L55
	} else {
		goto L72
	}
L72:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 556, 4)))
	if v219 == int32(5) {
		goto L19
	} else {
		goto L73
	}
L73:
	;
	goto L55
L74:
	;
	goto L54
L75:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v233)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v244
	v246 = F_strlen(m, v244)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v246
	v248 = v244 + v246
	v250 = v248 - int32(3)
	v251 = int32(8542264)
	v252 = int32(0)
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))))
	if v255 == v252 {
		v278 = v251
		v280 = v252
		goto L79
	} else {
		goto L80
	}
L76:
	;
	goto L19
L77:
	;
	v312 = v236 + int32(1)
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if base.Ui32(v312) < base.Ui32(v313) {
		v233 = v233 + int32(8)
		v236 = v312
		goto L75
	} else {
		goto L96
	}
L78:
	;
	if v282-v284 != 0 {
		goto L77
	} else {
		goto L90
	}
L79:
	;
	v282 = F_tolower(m, v280)
	mBase = m.M
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	v284 = F_tolower(m, v283)
	mBase = m.M
	goto L78
L80:
	;
	v260 = v250 + int32(1)
	v261 = v251
	v262 = v255
	goto L81
L81:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))))
	if v265 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v278 = v273
	v280 = v252
	goto L79
L83:
	;
	v278 = v261
	v280 = v262
	goto L79
L84:
	;
	goto L85
L85:
	;
	if v262 == v265 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v272 = int32(1)
	v273 = v261 + v272
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 1))))
	if v274 != 0 {
		v260 = v260 + v272
		v261 = v273
		v262 = v274
		goto L81
	} else {
		goto L89
	}
L87:
	;
	v269 = F_tolower(m, v262)
	mBase = m.M
	v270 = F_tolower(m, v265)
	mBase = m.M
	if v269 == v270 {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v278 = v261
	v280 = v262
	goto L79
L89:
	;
	goto L82
L90:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403948, 0, 4)))
	v289 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27458064, 0, 1))))
	v291 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18549393, 0, 1))))
	v293 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18549392, 0, 1))))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 108, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 28, 4)))
	v296 = m.T0[v295].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v287, v244, v248, v28, v28+v143, v289, v291, v293)
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L2
	} else {
		goto L91
	}
L91:
	;
	if v296 != 0 {
		goto L77
	} else {
		goto L92
	}
L92:
	;
	v300 = F__Z17plugin_dl_foreachP3THDPK25st_mysql_const_lex_stringPFcS0_P13st_plugin_intPvES6_(m, l0, v14+int32(12), v16)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L2
	} else {
		goto L93
	}
L93:
	;
	if v300 == int32(0) {
		goto L77
	} else {
		goto L94
	}
L94:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 556, 4)))
	if v305 == int32(5) {
		goto L19
	} else {
		goto L95
	}
L95:
	;
	goto L77
L96:
	;
	goto L76
L97:
	;
	F_my_dirend(m, v34)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L2
	} else {
		goto L98
	}
L98:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 556, 4)))
	v339 = base.B2i32(v332 == int32(5))
	goto L1
}
func F__Z16fts_get_table_idPK11fts_table_tPc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int64
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		switch v10 {
		case 0:
			v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 8))) = v11
			v17 = F_snprintf(m, l1, int32(48), int32(8418975), v7+int32(32))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v22 = int32(95)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v17)), 0, 1))) = uint8(v22)
				v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = v24
				v27 = v17 + int32(1)
				v34 = F_snprintf(m, l1+v27, int32(47)-v17, int32(8418975), v7+int32(16))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v50 = v34 + v27
					if v50 <= int32(15) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8810970), int32(8703975), int32(84))
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if base.Ui32(int32(48)) <= base.Ui32(v50) {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8764931), int32(8703975), int32(85))
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v7 + int32(48)
							return v50
						}
					}
				}
			}
		case 1:
			v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = v42
			v46 = F_snprintf(m, l1, int32(48), int32(8418975), v7)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				v50 = v46
				if v50 <= int32(15) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8810970), int32(8703975), int32(84))
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if base.Ui32(int32(48)) <= base.Ui32(v50) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8764931), int32(8703975), int32(85))
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v7 + int32(48)
						return v50
					}
				}
			}
		default:
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8703975), int32(81))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760537), int32(8703975), int32(59))
		mBase = m.M
		v63 = m.ExcPending
		if v63 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__Z16ibb_group_commitP3THDP31handler_binlog_event_group_info(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v65 int64
	_ = v65
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v113 int32
	_ = v113
	var v117 int64
	_ = v117
	var v120 int64
	_ = v120
	var v121 int64
	_ = v121
	var v123 int64
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int64
	_ = v131
	var v135 int64
	_ = v135
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int64
	_ = v144
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v4 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619096, 0, 4)))
	if v8 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8)))
	if v20 == int64(-1) {
		goto L1
	} else {
		goto L8
	}
L4:
	;
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 8)))
	if v11 == int64(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	F__Z15log_write_up_toybPK19completion_callback(m, v11, v8&int32(1), int32(0))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return
L7:
	;
	goto L3
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8))) = int64(-1)
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 8)))
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 8)))
	v32 = F___pthread_mutex_lock(m, int32(27587252))
	mBase = m.M
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612208, 0, 8)))
	if base.Ui64(v25) <= base.Ui64(v34) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L1
L10:
	;
	v155 = F___pthread_mutex_unlock(m, int32(27587252))
	mBase = m.M
	goto L9
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612224, 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612228, 0, 4)))
	if v37 != v39+int32(1024) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v45 = v37 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612224, 0, 4))) = v45
	v47 = v45
	goto L14
L13:
	;
	v47 = v37
	goto L14
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612208, 0, 8))) = v25
	v55 = (v47 - int32(1)) & int32(1023) * int32(24)
	v57 = v55 + int32(27587624)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 8))) = v20
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v25
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(27587640))), 0, 8))) = v26
	v65 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8)))))
	if v47 == v39 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612200, 0, 8)))
	if v144 != int64(0) {
		goto L10
	} else {
		goto L32
	}
L16:
	;
	v72 = v39&int32(1023)*int32(24) + int32(27587624)
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	if base.Ui64(v65) < base.Ui64(v73) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v76 = v39 + int32(1)
	if v47 == v76 {
		v99 = v47
		v102 = v72
		goto L18
	} else {
		goto L19
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612228, 0, 4))) = v99
	v107 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 8)))
	if base.Ui64(v107) <= base.Ui64(v108+int64(1)) {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	v82 = v76
	v84 = v72
	goto L20
L20:
	;
	v90 = v82&int32(1023)*int32(24) + int32(27587624)
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8)))
	if base.Ui64(v65) < base.Ui64(v91) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v99 = v47
	v102 = v90
	goto L18
L22:
	;
	v99 = v82
	v102 = v84
	goto L18
L23:
	;
	goto L24
L24:
	;
	v94 = v82 + int32(1)
	if v47 != v94 {
		v82 = v94
		v84 = v90
		goto L20
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	v113 = int32(3)
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 16, 8)))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v108)&v113<<(uint(v113)%32), int32(27587360), 8))), uint64(v117))
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 8)))
	v121 = v120
	goto L28
L27:
	;
	v121 = v108
	goto L28
L28:
	;
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612216, 0, 8)))
	if v121 != v123 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v126 = int32(3)
	v129 = base.I32_wrap_i64(v123) & v126 << (uint(v126) % 32)
	v131 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v129, int32(27587392), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v129, int32(27587360), 8))), uint64(v131))
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612216, 0, 8))) = v135
	goto L31
L30:
	;
	goto L31
L31:
	;
	v139 = F_pthread_cond_broadcast(m, int32(27587280))
	mBase = m.M
	v141 = F___pthread_mutex_unlock(m, int32(27587252))
	mBase = m.M
	goto L9
L32:
	;
	v148 = F_pthread_cond_signal(m, int32(27587280))
	mBase = m.M
	goto L10
}
func F__Z16lock_object_nameP3THDN7MDL_key18enum_mdl_namespaceERK25st_mysql_const_lex_stringS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(1280)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 864, 4))) = v5
	v12 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 848, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 440, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 424, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v12
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v22 != 0 {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 768, 4)))
		F_my_message(m, int32(1192), v26, int32(0))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			v101 = int32(1)
			m.G0 = v8 + int32(1280)
			return v101
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10352, 4)))
		if v33 != int32(5) {
			F__ZN3THD21give_protection_errorEv(m, l0)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				v101 = int32(1)
				m.G0 = v8 + int32(1280)
				return v101
			}
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9940, 4)))
			if v36 != 0 {
				F__ZN3THD21give_protection_errorEv(m, l0)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					v101 = int32(1)
					m.G0 = v8 + int32(1280)
					return v101
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4)))
				if v37 == int32(0) {
					v45 = int32(0)
					v46 = int32(8951523)
					F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v8+int32(848), v45, v46, v46, int32(10), v45, int32(8704322), int32(1007))
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						v56 = int32(1)
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v8+int32(424), v56, v57, int32(8951523), int32(0), v56, int32(8704322), int32(1009))
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v8, l1, v65, v66, int32(9), int32(1), int32(8704322), int32(1011))
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v8 + int32(432)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 436, 4))) = v8 + int32(856)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 860, 4))) = v8 + int32(1276)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1272, 4))) = int32(3)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 432, 4))) = v8
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 856, 4))) = v8 + int32(424)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1276, 4))) = v8 + int32(848)
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
								v99 = F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd(m, l0+int32(296), v8+int32(1272), base.F64_convert_i32_u(v97))
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									return int32(0)
								} else {
									v101 = v99
									m.G0 = v8 + int32(1280)
									return v101
								}
							}
						}
					}
				} else {
					F__ZN3THD21give_protection_errorEv(m, l0)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						v101 = int32(1)
						m.G0 = v8 + int32(1280)
						return v101
					}
				}
			}
		}
	}
}
func F__Z16page_set_autoincP11buf_block_tyP5mtr_tb(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v9 int64
	_ = v9
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v43 int64
	_ = v43
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 56, 8)))
	v9 = int64(56)
	v11 = int64(65280)
	v13 = int64(40)
	v16 = int64(16711680)
	v18 = int64(24)
	v20 = int64(4278190080)
	v22 = int64(8)
	v43 = v8<<(uint(v9)%64) | v8&v11<<(uint(v13)%64) | (v8&v16<<(uint(v18)%64) | v8&v20<<(uint(v22)%64)) | (int64(base.Ui64(v8)>>(uint(v22)%64))&v20 | int64(base.Ui64(v8)>>(uint(v18)%64))&v16 | (int64(base.Ui64(v8)>>(uint(v13)%64))&v11 | int64(base.Ui64(v8)>>(uint(v9)%64))))
	if v43 == l1 {
		return
	} else {
		if l3|base.B2i32(base.Ui64(v43) <= base.Ui64(l1)) == int32(0) {
			return
		} else {
			v50 = v7 + int32(56)
			F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m, l2, l0, v50, l1)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return
			} else {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
				if v53 == int32(0) {
				} else {
					v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 56, 8))) = v56
				}
				return
			}
		}
	}
}
