package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_GetASN_BitString(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	v5 = int32(-140)
	if l2 == int32(0) {
		v26 = v5
	} else {
		v8 = l0 + l1
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
		if base.Ui32(int32(7)) < base.Ui32(v9) {
			v26 = v5
		} else {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+l2-int32(1))), 0, 1))))
			if v17<<(uint(int32(8)-v9)%32)&int32(254) != 0 {
				v23 = int32(-140)
			} else {
				v23 = int32(0)
			}
			v26 = v23
		}
	}
	return v26
}
func F_GetCAByAKID(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v92 int64
	_ = v92
	var v95 int64
	_ = v95
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v112 int64
	_ = v112
	var v113 int64
	_ = v113
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v148 int64
	_ = v148
	var v151 int64
	_ = v151
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v164 int64
	_ = v164
	var v165 int64
	_ = v165
	var v168 int64
	_ = v168
	var v169 int64
	_ = v169
	var v174 int32
	_ = v174
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v188 int32
	_ = v188
	var v189 int64
	_ = v189
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v204 int64
	_ = v204
	var v207 int64
	_ = v207
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v220 int64
	_ = v220
	var v221 int64
	_ = v221
	var v224 int64
	_ = v224
	var v225 int64
	_ = v225
	var v230 int32
	_ = v230
	var v240 int32
	_ = v240
	var v241 int64
	_ = v241
	var v244 int32
	_ = v244
	var v245 int64
	_ = v245
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v260 int64
	_ = v260
	var v263 int64
	_ = v263
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v276 int64
	_ = v276
	var v277 int64
	_ = v277
	var v280 int64
	_ = v280
	var v281 int64
	_ = v281
	var v286 int32
	_ = v286
	var v296 int32
	_ = v296
	var v297 int64
	_ = v297
	var v300 int32
	_ = v300
	var v301 int64
	_ = v301
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v316 int64
	_ = v316
	var v319 int64
	_ = v319
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int64
	_ = v332
	var v333 int64
	_ = v333
	var v336 int64
	_ = v336
	var v337 int64
	_ = v337
	var v342 int32
	_ = v342
	var v352 int32
	_ = v352
	var v353 int64
	_ = v353
	var v356 int32
	_ = v356
	var v357 int64
	_ = v357
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v372 int64
	_ = v372
	var v375 int64
	_ = v375
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v388 int64
	_ = v388
	var v389 int64
	_ = v389
	var v392 int64
	_ = v392
	var v393 int64
	_ = v393
	var v398 int32
	_ = v398
	var v408 int32
	_ = v408
	var v409 int64
	_ = v409
	var v412 int32
	_ = v412
	var v413 int64
	_ = v413
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v428 int64
	_ = v428
	var v431 int64
	_ = v431
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v444 int64
	_ = v444
	var v445 int64
	_ = v445
	var v448 int64
	_ = v448
	var v449 int64
	_ = v449
	var v454 int32
	_ = v454
	var v464 int32
	_ = v464
	var v465 int64
	_ = v465
	var v468 int32
	_ = v468
	var v469 int64
	_ = v469
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v484 int64
	_ = v484
	var v487 int64
	_ = v487
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v500 int64
	_ = v500
	var v501 int64
	_ = v501
	var v504 int64
	_ = v504
	var v505 int64
	_ = v505
	var v510 int32
	_ = v510
	var v520 int32
	_ = v520
	var v521 int64
	_ = v521
	var v524 int32
	_ = v524
	var v525 int64
	_ = v525
	var v531 int32
	_ = v531
	var v537 int32
	_ = v537
	var v540 int64
	_ = v540
	var v543 int64
	_ = v543
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v556 int64
	_ = v556
	var v557 int64
	_ = v557
	var v560 int64
	_ = v560
	var v561 int64
	_ = v561
	var v566 int32
	_ = v566
	var v576 int32
	_ = v576
	var v577 int64
	_ = v577
	var v580 int32
	_ = v580
	var v581 int64
	_ = v581
	var v587 int32
	_ = v587
	var v593 int32
	_ = v593
	var v596 int64
	_ = v596
	var v599 int64
	_ = v599
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v612 int64
	_ = v612
	var v613 int64
	_ = v613
	var v616 int64
	_ = v616
	var v617 int64
	_ = v617
	var v622 int32
	_ = v622
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v636 int64
	_ = v636
	var v639 int32
	_ = v639
	var v640 int64
	_ = v640
	var v642 int32
	_ = v642
	var v652 int32
	_ = v652
	var v655 int64
	_ = v655
	var v658 int64
	_ = v658
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v671 int64
	_ = v671
	var v672 int64
	_ = v672
	var v675 int64
	_ = v675
	var v676 int64
	_ = v676
	var v681 int32
	_ = v681
	var v687 int32
	_ = v687
	var v693 int32
	_ = v693
	var v700 int32
	_ = v700
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	if l0 == v6 {
		v700 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 - int32(-64)
	return v700
L2:
	;
	if l1 == int32(0) {
		v700 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v700 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(0) {
		v700 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l4 == int32(0) {
		v700 = v6
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v26 = int32(0)
	v28 = m.G0
	v30 = v28 - int32(112)
	m.G0 = v30
	v34 = F_wc_InitSha_ex(m, v30, v26, int32(-2))
	mBase = m.M
	if v34 == v26 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v42 != 0 {
		v700 = v6
		goto L1
	} else {
		goto L14
	}
L8:
	;
	v37 = F_wc_ShaUpdate(m, v30, l1, l2)
	mBase = m.M
	if v37 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v42 = v34
	goto L10
L10:
	;
	m.G0 = v30 + int32(112)
	goto L7
L11:
	;
	v40 = F_wc_ShaFinal(m, v30, v10+int32(-32))
	mBase = m.M
	v41 = v40
	goto L13
L12:
	;
	v41 = v37
	goto L13
L13:
	;
	v42 = v41
	goto L10
L14:
	;
	v46 = int32(0)
	v48 = m.G0
	v50 = v48 - int32(112)
	m.G0 = v50
	v54 = F_wc_InitSha_ex(m, v50, v46, int32(-2))
	mBase = m.M
	if v54 == v46 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v62 != 0 {
		v700 = v6
		goto L1
	} else {
		goto L22
	}
L16:
	;
	v57 = F_wc_ShaUpdate(m, v50, l3, l4)
	mBase = m.M
	if v57 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v62 = v54
	goto L18
L18:
	;
	m.G0 = v50 + int32(112)
	goto L15
L19:
	;
	v60 = F_wc_ShaFinal(m, v50, v12)
	mBase = m.M
	v61 = v60
	goto L21
L20:
	;
	v61 = v57
	goto L21
L21:
	;
	v62 = v61
	goto L18
L22:
	;
	v67 = l0 + int32(92)
	v70 = F___pthread_mutex_lock(m, v67)
	mBase = m.M
	goto L24
L23:
	;
	if v70 != 0 {
		v700 = v6
		goto L1
	} else {
		goto L27
	}
L24:
	;
	goto L26
L26:
	;
	goto L23
L27:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v72 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v693 = F___pthread_mutex_unlock(m, v67)
	mBase = m.M
	goto L137
L29:
	;
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-16))), 0, 4)))
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8)))
	v83 = v72
	goto L32
L30:
	;
	goto L31
L31:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v128 != 0 {
		goto L39
	} else {
		goto L40
	}
L32:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(72))), 0, 4)))
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 56, 8)))
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 64, 8)))
	if base.I64_extend_i32_u(v89^v76)|(v92^v73)|(v95^v77) == int64(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L31
L34:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(112))), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 4)))
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 96, 8)))
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 104, 8)))
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	if base.I64_extend_i32_u(v102^v105)|(v108^v109)|(v112^v113) == int64(0) {
		v687 = v83
		goto L28
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 120, 4)))
	if v118 != 0 {
		v83 = v118
		goto L32
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	goto L33
L39:
	;
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-16))), 0, 4)))
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8)))
	v139 = v128
	goto L42
L40:
	;
	goto L41
L41:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v184 != 0 {
		goto L49
	} else {
		goto L50
	}
L42:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(72))), 0, 4)))
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 56, 8)))
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 8)))
	if base.I64_extend_i32_u(v145^v132)|(v148^v129)|(v151^v133) == int64(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L41
L44:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(112))), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 4)))
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 96, 8)))
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 104, 8)))
	v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	if base.I64_extend_i32_u(v158^v161)|(v164^v165)|(v168^v169) == int64(0) {
		v687 = v139
		goto L28
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 120, 4)))
	if v174 != 0 {
		v139 = v174
		goto L42
	} else {
		goto L48
	}
L47:
	;
	goto L46
L48:
	;
	goto L43
L49:
	;
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-16))), 0, 4)))
	v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8)))
	v195 = v184
	goto L52
L50:
	;
	goto L51
L51:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v240 != 0 {
		goto L59
	} else {
		goto L60
	}
L52:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+int32(72))), 0, 4)))
	v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 56, 8)))
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 64, 8)))
	if base.I64_extend_i32_u(v201^v188)|(v204^v185)|(v207^v189) == int64(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L51
L54:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+int32(112))), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 4)))
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 96, 8)))
	v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 104, 8)))
	v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	if base.I64_extend_i32_u(v214^v217)|(v220^v221)|(v224^v225) == int64(0) {
		v687 = v195
		goto L28
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 120, 4)))
	if v230 != 0 {
		v195 = v230
		goto L52
	} else {
		goto L58
	}
L57:
	;
	goto L56
L58:
	;
	goto L53
L59:
	;
	v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-16))), 0, 4)))
	v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8)))
	v251 = v240
	goto L62
L60:
	;
	goto L61
L61:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v296 != 0 {
		goto L69
	} else {
		goto L70
	}
L62:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+int32(72))), 0, 4)))
	v260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 56, 8)))
	v263 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 64, 8)))
	if base.I64_extend_i32_u(v257^v244)|(v260^v241)|(v263^v245) == int64(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L61
L64:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+int32(112))), 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 4)))
	v276 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 96, 8)))
	v277 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v280 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 104, 8)))
	v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	if base.I64_extend_i32_u(v270^v273)|(v276^v277)|(v280^v281) == int64(0) {
		v687 = v251
		goto L28
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 120, 4)))
	if v286 != 0 {
		v251 = v286
		goto L62
	} else {
		goto L68
	}
L67:
	;
	goto L66
L68:
	;
	goto L63
L69:
	;
	v297 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-16))), 0, 4)))
	v301 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8)))
	v307 = v296
	goto L72
L70:
	;
	goto L71
L71:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v352 != 0 {
		goto L79
	} else {
		goto L80
	}
L72:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307+int32(72))), 0, 4)))
	v316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 56, 8)))
	v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 64, 8)))
	if base.I64_extend_i32_u(v313^v300)|(v316^v297)|(v319^v301) == int64(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L71
L74:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307+int32(112))), 0, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 4)))
	v332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 96, 8)))
	v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v336 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 104, 8)))
	v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	if base.I64_extend_i32_u(v326^v329)|(v332^v333)|(v336^v337) == int64(0) {
		v687 = v307
		goto L28
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 120, 4)))
	if v342 != 0 {
		v307 = v342
		goto L72
	} else {
		goto L78
	}
L77:
	;
	goto L76
L78:
	;
	goto L73
L79:
	;
	v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-16))), 0, 4)))
	v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8)))
	v363 = v352
	goto L82
L80:
	;
	goto L81
L81:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v408 != 0 {
		goto L89
	} else {
		goto L90
	}
L82:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+int32(72))), 0, 4)))
	v372 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 56, 8)))
	v375 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 64, 8)))
	if base.I64_extend_i32_u(v369^v356)|(v372^v353)|(v375^v357) == int64(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L81
L84:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+int32(112))), 0, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 4)))
	v388 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 96, 8)))
	v389 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 104, 8)))
	v393 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	if base.I64_extend_i32_u(v382^v385)|(v388^v389)|(v392^v393) == int64(0) {
		v687 = v363
		goto L28
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 120, 4)))
	if v398 != 0 {
		v363 = v398
		goto L82
	} else {
		goto L88
	}
L87:
	;
	goto L86
L88:
	;
	goto L83
L89:
	;
	v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-16))), 0, 4)))
	v413 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8)))
	v419 = v408
	goto L92
L90:
	;
	goto L91
L91:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v464 != 0 {
		goto L99
	} else {
		goto L100
	}
L92:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419+int32(72))), 0, 4)))
	v428 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 56, 8)))
	v431 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 64, 8)))
	if base.I64_extend_i32_u(v425^v412)|(v428^v409)|(v431^v413) == int64(0) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L91
L94:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419+int32(112))), 0, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 4)))
	v444 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 96, 8)))
	v445 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 104, 8)))
	v449 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	if base.I64_extend_i32_u(v438^v441)|(v444^v445)|(v448^v449) == int64(0) {
		v687 = v419
		goto L28
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 120, 4)))
	if v454 != 0 {
		v419 = v454
		goto L92
	} else {
		goto L98
	}
L97:
	;
	goto L96
L98:
	;
	goto L93
L99:
	;
	v465 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-16))), 0, 4)))
	v469 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8)))
	v475 = v464
	goto L102
L100:
	;
	goto L101
L101:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v520 != 0 {
		goto L109
	} else {
		goto L110
	}
L102:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+int32(72))), 0, 4)))
	v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 56, 8)))
	v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 64, 8)))
	if base.I64_extend_i32_u(v481^v468)|(v484^v465)|(v487^v469) == int64(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	goto L101
L104:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+int32(112))), 0, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 4)))
	v500 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 96, 8)))
	v501 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v504 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 104, 8)))
	v505 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	if base.I64_extend_i32_u(v494^v497)|(v500^v501)|(v504^v505) == int64(0) {
		v687 = v475
		goto L28
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 120, 4)))
	if v510 != 0 {
		v475 = v510
		goto L102
	} else {
		goto L108
	}
L107:
	;
	goto L106
L108:
	;
	goto L103
L109:
	;
	v521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-16))), 0, 4)))
	v525 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8)))
	v531 = v520
	goto L112
L110:
	;
	goto L111
L111:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v576 != 0 {
		goto L119
	} else {
		goto L120
	}
L112:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531+int32(72))), 0, 4)))
	v540 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 56, 8)))
	v543 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 64, 8)))
	if base.I64_extend_i32_u(v537^v524)|(v540^v521)|(v543^v525) == int64(0) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	goto L111
L114:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531+int32(112))), 0, 4)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 4)))
	v556 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 96, 8)))
	v557 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 104, 8)))
	v561 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	if base.I64_extend_i32_u(v550^v553)|(v556^v557)|(v560^v561) == int64(0) {
		v687 = v531
		goto L28
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 120, 4)))
	if v566 != 0 {
		v531 = v566
		goto L112
	} else {
		goto L118
	}
L117:
	;
	goto L116
L118:
	;
	goto L113
L119:
	;
	v577 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-16))), 0, 4)))
	v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8)))
	v587 = v576
	goto L122
L120:
	;
	goto L121
L121:
	;
	v632 = int32(0)
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v633 == v632 {
		v687 = v632
		goto L28
	} else {
		goto L129
	}
L122:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587+int32(72))), 0, 4)))
	v596 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 56, 8)))
	v599 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 64, 8)))
	if base.I64_extend_i32_u(v593^v580)|(v596^v577)|(v599^v581) == int64(0) {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	goto L121
L124:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587+int32(112))), 0, 4)))
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 4)))
	v612 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 96, 8)))
	v613 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v616 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 104, 8)))
	v617 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	if base.I64_extend_i32_u(v606^v609)|(v612^v613)|(v616^v617) == int64(0) {
		v687 = v587
		goto L28
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 120, 4)))
	if v622 != 0 {
		v587 = v622
		goto L122
	} else {
		goto L128
	}
L127:
	;
	goto L126
L128:
	;
	goto L123
L129:
	;
	v636 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-16))), 0, 4)))
	v640 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8)))
	v642 = v633
	goto L130
L130:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(72))), 0, 4)))
	v655 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 56, 8)))
	v658 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 64, 8)))
	if base.I64_extend_i32_u(v652^v639)|(v655^v636)|(v658^v640) != int64(0) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	v687 = v632
	goto L28
L132:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 120, 4)))
	if v681 != 0 {
		v642 = v681
		goto L130
	} else {
		goto L135
	}
L133:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(112))), 0, 4)))
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-48))), 0, 4)))
	v671 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 96, 8)))
	v672 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v675 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 104, 8)))
	v676 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	if base.I64_extend_i32_u(v665^v668)|(v671^v672)|(v675^v676) != int64(0) {
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v687 = v642
	goto L28
L135:
	;
	goto L131
L136:
	;
	v700 = v687
	goto L1
L137:
	;
	goto L139
L139:
	;
	goto L136
}
func F_GetSequence(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v192 int32
	_ = v192
	v5 = int32(0)
	v14 = int32(-140)
	if l0 == v5 {
		v192 = v14
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v19 = v17 + int32(1)
		if base.Ui32(l3) < base.Ui32(v19) {
			v192 = v14
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v17)), 0, 1))))
			if v22 != int32(48) {
				v192 = v14
			} else {
				v26 = v17 + int32(2)
				if base.Ui32(l3) < base.Ui32(v26) {
					v192 = v14
				} else {
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v19)), 0, 1))))
					v30 = base.I32_extend8_s(v29)
					if int32(0) <= v30 {
						v168 = v29
						v170 = v26
						if base.Ui32(l3) < base.Ui32(v168+v170) {
							v192 = v14
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v168
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
							v192 = v168
						}
					} else {
						v34 = v29 & int32(127)
						if v30 != int32(-128) {
							if v34 == int32(1) {
								v53 = v17 + int32(3)
								if base.Ui32(l3) < base.Ui32(v53) {
									v192 = v14
								} else {
									v55 = int32(128)
									v56 = v53
									v57 = int32(3)
									v58 = v29 & v57
									if base.Ui32(v57) <= base.Ui32(v34-int32(1)) {
										v65 = v29 & int32(124)
										v68 = v17 + v65 + int32(2)
										v73 = v65
										for {
											v83 = v73 - int32(4)
											if v83 != 0 {
												v73 = v83
												continue
											} else {
												break
											}
											break
										}
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68-int32(4))), 0, 4)))
										v93 = int32(8)
										v97 = int32(base.Ui32((v87^base.I32_rotr(v87, int32(16)))&int32(-16711936))>>(uint(v93)%32)) ^ base.I32_rotr(v87, v93)
										if v58 == int32(0) {
											v139 = v97
										} else {
											v104 = v97
											v106 = v68
											v114 = l0 + v106
											v118 = v104
											v124 = v58
											for {
												v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
												v130 = v127 | v118<<(uint(int32(8))%32)
												v131 = int32(1)
												v134 = v124 - v131
												if v134 != 0 {
													v114 = v114 + v131
													v118 = v130
													v124 = v134
													continue
												} else {
													break
												}
												break
											}
											v139 = v130
										}
									} else {
										v104 = int32(0)
										v106 = v26
										v114 = l0 + v106
										v118 = v104
										v124 = v58
										for {
											v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
											v130 = v127 | v118<<(uint(int32(8))%32)
											v131 = int32(1)
											v134 = v124 - v131
											if v134 != 0 {
												v114 = v114 + v131
												v118 = v130
												v124 = v134
												continue
											} else {
												break
											}
											break
										}
										v139 = v130
									}
									v152 = v139
									v154 = v56
									v157 = v55
									if v152 < int32(0) {
										v192 = v14
									} else {
										if base.Ui32(v152) < base.Ui32(v157) {
											v192 = v14
										} else {
											v168 = v152
											v170 = v154
											if base.Ui32(l3) < base.Ui32(v168+v170) {
												v192 = v14
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v168
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
												v192 = v168
											}
										}
									}
								}
							} else {
								if base.Ui32(int32(4)) < base.Ui32(v34) {
									v192 = v14
								} else {
									v47 = int32(1) << (uint(v34<<(uint(int32(3))%32)-int32(8)) % 32)
									v48 = v26 + v34
									if base.Ui32(l3) < base.Ui32(v48) {
										v192 = v14
									} else {
										if v34 != 0 {
											v55 = v47
											v56 = v48
											v57 = int32(3)
											v58 = v29 & v57
											if base.Ui32(v57) <= base.Ui32(v34-int32(1)) {
												v65 = v29 & int32(124)
												v68 = v17 + v65 + int32(2)
												v73 = v65
												for {
													v83 = v73 - int32(4)
													if v83 != 0 {
														v73 = v83
														continue
													} else {
														break
													}
													break
												}
												v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68-int32(4))), 0, 4)))
												v93 = int32(8)
												v97 = int32(base.Ui32((v87^base.I32_rotr(v87, int32(16)))&int32(-16711936))>>(uint(v93)%32)) ^ base.I32_rotr(v87, v93)
												if v58 == int32(0) {
													v139 = v97
												} else {
													v104 = v97
													v106 = v68
													v114 = l0 + v106
													v118 = v104
													v124 = v58
													for {
														v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
														v130 = v127 | v118<<(uint(int32(8))%32)
														v131 = int32(1)
														v134 = v124 - v131
														if v134 != 0 {
															v114 = v114 + v131
															v118 = v130
															v124 = v134
															continue
														} else {
															break
														}
														break
													}
													v139 = v130
												}
											} else {
												v104 = int32(0)
												v106 = v26
												v114 = l0 + v106
												v118 = v104
												v124 = v58
												for {
													v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
													v130 = v127 | v118<<(uint(int32(8))%32)
													v131 = int32(1)
													v134 = v124 - v131
													if v134 != 0 {
														v114 = v114 + v131
														v118 = v130
														v124 = v134
														continue
													} else {
														break
													}
													break
												}
												v139 = v130
											}
											v152 = v139
											v154 = v56
											v157 = v55
										} else {
											v152 = int32(0)
											v154 = v26
											v157 = v47
										}
										if v152 < int32(0) {
											v192 = v14
										} else {
											if base.Ui32(v152) < base.Ui32(v157) {
												v192 = v14
											} else {
												v168 = v152
												v170 = v154
												if base.Ui32(l3) < base.Ui32(v168+v170) {
													v192 = v14
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v168
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
													v192 = v168
												}
											}
										}
									}
								}
							}
						} else {
							v47 = v5
							v48 = v26 + v34
							if base.Ui32(l3) < base.Ui32(v48) {
								v192 = v14
							} else {
								if v34 != 0 {
									v55 = v47
									v56 = v48
									v57 = int32(3)
									v58 = v29 & v57
									if base.Ui32(v57) <= base.Ui32(v34-int32(1)) {
										v65 = v29 & int32(124)
										v68 = v17 + v65 + int32(2)
										v73 = v65
										for {
											v83 = v73 - int32(4)
											if v83 != 0 {
												v73 = v83
												continue
											} else {
												break
											}
											break
										}
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68-int32(4))), 0, 4)))
										v93 = int32(8)
										v97 = int32(base.Ui32((v87^base.I32_rotr(v87, int32(16)))&int32(-16711936))>>(uint(v93)%32)) ^ base.I32_rotr(v87, v93)
										if v58 == int32(0) {
											v139 = v97
										} else {
											v104 = v97
											v106 = v68
											v114 = l0 + v106
											v118 = v104
											v124 = v58
											for {
												v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
												v130 = v127 | v118<<(uint(int32(8))%32)
												v131 = int32(1)
												v134 = v124 - v131
												if v134 != 0 {
													v114 = v114 + v131
													v118 = v130
													v124 = v134
													continue
												} else {
													break
												}
												break
											}
											v139 = v130
										}
									} else {
										v104 = int32(0)
										v106 = v26
										v114 = l0 + v106
										v118 = v104
										v124 = v58
										for {
											v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
											v130 = v127 | v118<<(uint(int32(8))%32)
											v131 = int32(1)
											v134 = v124 - v131
											if v134 != 0 {
												v114 = v114 + v131
												v118 = v130
												v124 = v134
												continue
											} else {
												break
											}
											break
										}
										v139 = v130
									}
									v152 = v139
									v154 = v56
									v157 = v55
								} else {
									v152 = int32(0)
									v154 = v26
									v157 = v47
								}
								if v152 < int32(0) {
									v192 = v14
								} else {
									if base.Ui32(v152) < base.Ui32(v157) {
										v192 = v14
									} else {
										v168 = v152
										v170 = v154
										if base.Ui32(l3) < base.Ui32(v168+v170) {
											v192 = v14
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v168
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
											v192 = v168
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
	return v192
}
func F_GetSequence_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v187 int32
	_ = v187
	var v202 int32
	_ = v202
	v6 = int32(0)
	v15 = int32(-140)
	if l0 == v6 {
		v202 = v15
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v20 = v18 + int32(1)
		if base.Ui32(l3) < base.Ui32(v20) {
			v202 = v15
		} else {
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v18)), 0, 1))))
			if v23 != int32(48) {
				v202 = v15
			} else {
				v27 = v18 + int32(2)
				if base.Ui32(l3) < base.Ui32(v27) {
					v202 = v15
				} else {
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v20)), 0, 1))))
					v31 = base.I32_extend8_s(v30)
					if int32(0) <= v31 {
						v175 = v30
						v177 = v27
						if base.Ui32(l3) < base.Ui32(v175+v177) {
							v187 = l4
						} else {
							v187 = int32(0)
						}
						if v187 != 0 {
							v202 = v15
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v175
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v177
							v202 = v175
						}
					} else {
						v35 = v30 & int32(127)
						if v31 != int32(-128) {
							if v35 == int32(1) {
								v54 = v18 + int32(3)
								if base.Ui32(l3) < base.Ui32(v54) {
									v202 = v15
								} else {
									v56 = int32(128)
									v57 = v54
									v58 = int32(3)
									v59 = v30 & v58
									if base.Ui32(v58) <= base.Ui32(v35-int32(1)) {
										v66 = v30 & int32(124)
										v69 = v18 + v66 + int32(2)
										v75 = v66
										for {
											v85 = v75 - int32(4)
											if v85 != 0 {
												v75 = v85
												continue
											} else {
												break
											}
											break
										}
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v69-int32(4))), 0, 4)))
										v95 = int32(8)
										v99 = int32(base.Ui32((v89^base.I32_rotr(v89, int32(16)))&int32(-16711936))>>(uint(v95)%32)) ^ base.I32_rotr(v89, v95)
										if v59 == int32(0) {
											v144 = v99
										} else {
											v107 = v99
											v109 = v69
											v117 = l0 + v109
											v122 = v107
											v128 = v59
											for {
												v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
												v134 = v131 | v122<<(uint(int32(8))%32)
												v135 = int32(1)
												v138 = v128 - v135
												if v138 != 0 {
													v117 = v117 + v135
													v122 = v134
													v128 = v138
													continue
												} else {
													break
												}
												break
											}
											v144 = v134
										}
									} else {
										v107 = int32(0)
										v109 = v27
										v117 = l0 + v109
										v122 = v107
										v128 = v59
										for {
											v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
											v134 = v131 | v122<<(uint(int32(8))%32)
											v135 = int32(1)
											v138 = v128 - v135
											if v138 != 0 {
												v117 = v117 + v135
												v122 = v134
												v128 = v138
												continue
											} else {
												break
											}
											break
										}
										v144 = v134
									}
									v158 = v144
									v160 = v57
									v163 = v56
									if v158 < int32(0) {
										v202 = v15
									} else {
										if base.Ui32(v158) < base.Ui32(v163) {
											v202 = v15
										} else {
											v175 = v158
											v177 = v160
											if base.Ui32(l3) < base.Ui32(v175+v177) {
												v187 = l4
											} else {
												v187 = int32(0)
											}
											if v187 != 0 {
												v202 = v15
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v175
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v177
												v202 = v175
											}
										}
									}
								}
							} else {
								if base.Ui32(int32(4)) < base.Ui32(v35) {
									v202 = v15
								} else {
									v48 = int32(1) << (uint(v35<<(uint(int32(3))%32)-int32(8)) % 32)
									v49 = v27 + v35
									if base.Ui32(l3) < base.Ui32(v49) {
										v202 = v15
									} else {
										if v35 != 0 {
											v56 = v48
											v57 = v49
											v58 = int32(3)
											v59 = v30 & v58
											if base.Ui32(v58) <= base.Ui32(v35-int32(1)) {
												v66 = v30 & int32(124)
												v69 = v18 + v66 + int32(2)
												v75 = v66
												for {
													v85 = v75 - int32(4)
													if v85 != 0 {
														v75 = v85
														continue
													} else {
														break
													}
													break
												}
												v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v69-int32(4))), 0, 4)))
												v95 = int32(8)
												v99 = int32(base.Ui32((v89^base.I32_rotr(v89, int32(16)))&int32(-16711936))>>(uint(v95)%32)) ^ base.I32_rotr(v89, v95)
												if v59 == int32(0) {
													v144 = v99
												} else {
													v107 = v99
													v109 = v69
													v117 = l0 + v109
													v122 = v107
													v128 = v59
													for {
														v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
														v134 = v131 | v122<<(uint(int32(8))%32)
														v135 = int32(1)
														v138 = v128 - v135
														if v138 != 0 {
															v117 = v117 + v135
															v122 = v134
															v128 = v138
															continue
														} else {
															break
														}
														break
													}
													v144 = v134
												}
											} else {
												v107 = int32(0)
												v109 = v27
												v117 = l0 + v109
												v122 = v107
												v128 = v59
												for {
													v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
													v134 = v131 | v122<<(uint(int32(8))%32)
													v135 = int32(1)
													v138 = v128 - v135
													if v138 != 0 {
														v117 = v117 + v135
														v122 = v134
														v128 = v138
														continue
													} else {
														break
													}
													break
												}
												v144 = v134
											}
											v158 = v144
											v160 = v57
											v163 = v56
										} else {
											v158 = int32(0)
											v160 = v27
											v163 = v48
										}
										if v158 < int32(0) {
											v202 = v15
										} else {
											if base.Ui32(v158) < base.Ui32(v163) {
												v202 = v15
											} else {
												v175 = v158
												v177 = v160
												if base.Ui32(l3) < base.Ui32(v175+v177) {
													v187 = l4
												} else {
													v187 = int32(0)
												}
												if v187 != 0 {
													v202 = v15
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v175
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v177
													v202 = v175
												}
											}
										}
									}
								}
							}
						} else {
							v48 = v6
							v49 = v27 + v35
							if base.Ui32(l3) < base.Ui32(v49) {
								v202 = v15
							} else {
								if v35 != 0 {
									v56 = v48
									v57 = v49
									v58 = int32(3)
									v59 = v30 & v58
									if base.Ui32(v58) <= base.Ui32(v35-int32(1)) {
										v66 = v30 & int32(124)
										v69 = v18 + v66 + int32(2)
										v75 = v66
										for {
											v85 = v75 - int32(4)
											if v85 != 0 {
												v75 = v85
												continue
											} else {
												break
											}
											break
										}
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v69-int32(4))), 0, 4)))
										v95 = int32(8)
										v99 = int32(base.Ui32((v89^base.I32_rotr(v89, int32(16)))&int32(-16711936))>>(uint(v95)%32)) ^ base.I32_rotr(v89, v95)
										if v59 == int32(0) {
											v144 = v99
										} else {
											v107 = v99
											v109 = v69
											v117 = l0 + v109
											v122 = v107
											v128 = v59
											for {
												v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
												v134 = v131 | v122<<(uint(int32(8))%32)
												v135 = int32(1)
												v138 = v128 - v135
												if v138 != 0 {
													v117 = v117 + v135
													v122 = v134
													v128 = v138
													continue
												} else {
													break
												}
												break
											}
											v144 = v134
										}
									} else {
										v107 = int32(0)
										v109 = v27
										v117 = l0 + v109
										v122 = v107
										v128 = v59
										for {
											v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
											v134 = v131 | v122<<(uint(int32(8))%32)
											v135 = int32(1)
											v138 = v128 - v135
											if v138 != 0 {
												v117 = v117 + v135
												v122 = v134
												v128 = v138
												continue
											} else {
												break
											}
											break
										}
										v144 = v134
									}
									v158 = v144
									v160 = v57
									v163 = v56
								} else {
									v158 = int32(0)
									v160 = v27
									v163 = v48
								}
								if v158 < int32(0) {
									v202 = v15
								} else {
									if base.Ui32(v158) < base.Ui32(v163) {
										v202 = v15
									} else {
										v175 = v158
										v177 = v160
										if base.Ui32(l3) < base.Ui32(v175+v177) {
											v187 = l4
										} else {
											v187 = int32(0)
										}
										if v187 != 0 {
											v202 = v15
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v175
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v177
											v202 = v175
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
	return v202
}
func F___getf2(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	var v7 int32
	_ = v7
	var v11 int64
	_ = v11
	var v12 int64
	_ = v12
	var v16 int32
	_ = v16
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	v7 = int32(-1)
	v11 = l1 & int64(9223372036854775807)
	v12 = int64(9223090561878065152)
	if v11 == v12 {
		v16 = base.B2i32(l0 != int64(0))
	} else {
		v16 = base.B2i32(base.Ui64(v12) < base.Ui64(v11))
	}
	if v16 != 0 {
		v50 = v7
		return v50
	} else {
		v18 = l2 & int64(9223372036854775807)
		v19 = int64(9223090561878065152)
		if base.B2i32(base.Ui64(v19) < base.Ui64(v18))&base.B2i32(v18 != v19) != 0 {
			v50 = v7
			return v50
		} else {
			if l0|(v11|v18) == int64(0) {
				return int32(0)
			} else {
				if int64(0) <= l1&l2 {
					if base.B2i32(l1 != l2)&base.B2i32(l1 < l2) != 0 {
						v50 = v7
						return v50
					} else {
						return base.B2i32(l0|(l1^l2) != int64(0))
					}
				} else {
					if l1 == l2 {
						v45 = base.B2i32(l0 != int64(0))
					} else {
						v45 = base.B2i32(l2 < l1)
					}
					if v45 != 0 {
						v50 = v7
					} else {
						v50 = base.B2i32(l0|(l1^l2) != int64(0))
					}
					return v50
				}
			}
		}
	}
}
func F_get_charset_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	return v6
}
func F_get_charsets_dir(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18917104, 0, 4)))
	if v9 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v180 = F_strmake(m, l0, l0, l0+int32(510)-l0)
	mBase = m.M
	if v180 == l0 {
		v194 = v180
		goto L59
	} else {
		goto L60
	}
L2:
	;
	goto L7
L3:
	;
	goto L4
L4:
	;
	v36 = int32(8630479)
	v37 = int32(0)
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8630479, 0, 1))))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891752, 0, 4)))
	if v42 != 0 {
		goto L18
	} else {
		goto L19
	}
L5:
	;
	goto L1
L6:
	;
	goto L5
L7:
	;
	v12 = l0
	v13 = v9
	v14 = int32(511)
	goto L10
L9:
	;
	v30 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v30)
	goto L6
L10:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v16)
	if v16 == int32(0) {
		goto L6
	} else {
		goto L12
	}
L11:
	;
	goto L9
L12:
	;
	v20 = int32(1)
	v21 = v12 + v20
	v25 = v14 - v20
	if v25 != 0 {
		v12 = v21
		v13 = v13 + v20
		v14 = v25
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v135 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+v135)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(8824534)
	v141 = int32(8825485)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(8630479)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v141
	v150 = m.G0
	v152 = v150 - v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 4))) = v6
	goto L49
L15:
	;
	if v67 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L16:
	;
	goto L15
L17:
	;
	v67 = base.B2i32(v63 == int32(47))
	goto L16
L18:
	;
	if v40 != int32(126) {
		v63 = v40
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if v40 != int32(126) {
		v63 = v40
		goto L17
	} else {
		goto L26
	}
L21:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8630479, 1, 1))))
	if v46 != int32(47) {
		v63 = int32(126)
		goto L17
	} else {
		goto L22
	}
L22:
	;
	if v36 == v42 {
		v67 = v37
		goto L16
	} else {
		goto L23
	}
L23:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if v50 != int32(126) {
		v63 = v50
		goto L17
	} else {
		goto L24
	}
L24:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	if v54 != int32(47) {
		v63 = int32(126)
		goto L17
	} else {
		goto L25
	}
L25:
	;
	v67 = v37
	goto L16
L26:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8630479, 1, 1))))
	if v60 == int32(47) {
		v67 = v37
		goto L16
	} else {
		goto L27
	}
L27:
	;
	v63 = int32(126)
	goto L17
L28:
	;
	v76 = int32(8630479)
	v77 = int32(8573857)
	goto L33
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 40, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = int32(8824534)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(8825485)
	v108 = m.G0
	v110 = v108 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4))) = v6 + int32(32)
	goto L39
L31:
	;
	if v93 == int32(0) {
		goto L14
	} else {
		goto L37
	}
L32:
	;
	goto L31
L33:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if v81 == int32(0) {
		v93 = int32(1)
		goto L32
	} else {
		goto L35
	}
L34:
	;
	v93 = int32(0)
	goto L32
L35:
	;
	v84 = int32(1)
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	if v81 == v86 {
		v76 = v76 + v84
		v77 = v77 + v84
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	goto L30
L38:
	;
	goto L1
L39:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4)))
	v113 = l0
	v114 = int32(8630479)
	v115 = v112
	goto L42
L41:
	;
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v133)
	goto L38
L42:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v118)
	if v118 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L41
L44:
	;
	v120 = int32(1)
	v113 = v113 + v120
	v114 = v114 + v120
	goto L42
L45:
	;
	goto L46
L46:
	;
	v125 = v115 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4))) = v125
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	if v127 != 0 {
		v114 = v127
		v115 = v125
		goto L42
	} else {
		goto L47
	}
L47:
	;
	goto L43
L48:
	;
	goto L1
L49:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 4)))
	v155 = l0
	v156 = int32(8573857)
	v157 = v154
	goto L52
L51:
	;
	v175 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v175)
	goto L48
L52:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v160)
	if v160 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L51
L54:
	;
	v162 = int32(1)
	v155 = v155 + v162
	v156 = v156 + v162
	goto L52
L55:
	;
	goto L56
L56:
	;
	v167 = v157 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 4))) = v167
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	if v169 != 0 {
		v156 = v169
		v157 = v167
		goto L52
	} else {
		goto L57
	}
L57:
	;
	goto L53
L58:
	;
	m.G0 = v6 + int32(48)
	return v194
L59:
	;
	goto L58
L60:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180-int32(1))), 0, 1))))
	if v184 == int32(0) {
		v194 = v180
		goto L59
	} else {
		goto L61
	}
L61:
	;
	if v184 == int32(47) {
		v194 = v180
		goto L59
	} else {
		goto L62
	}
L62:
	;
	v189 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 2))) = uint16(v189)
	v194 = v180 + int32(1)
	goto L59
}
func F_get_collation_number(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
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
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	v5 = m.G0
	v7 = v5 - int32(80)
	m.G0 = v7
	F___pthread_once(m)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v14 = F_strlen(m, l0)
	mBase = m.M
	v15 = F_my_hash_search(m, int32(18933568), l0, v14)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	m.G0 = v7 + int32(80)
	return v101
L4:
	;
	if v15 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v17 != 0 {
		v101 = v17
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v19 = int32(0)
	v20 = int32(8714257)
	goto L11
L8:
	;
	goto L7
L9:
	;
	if v64-v66 != 0 {
		v101 = v19
		goto L3
	} else {
		goto L26
	}
L11:
	;
	goto L12
L12:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v27 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v64 = F_tolower(m, v62)
	mBase = m.M
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	v66 = F_tolower(m, v65)
	mBase = m.M
	goto L9
L14:
	;
	v32 = l0 + int32(1)
	v33 = v20
	v34 = int32(4)
	v35 = v27
	goto L17
L15:
	;
	v54 = v20
	goto L16
L16:
	;
	v60 = v54
	v62 = int32(0)
	goto L13
L17:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v37 == int32(0) {
		v60 = v33
		v62 = v35
		goto L13
	} else {
		goto L19
	}
L18:
	;
	v54 = v49
	goto L16
L19:
	;
	if v34 == int32(0) {
		v60 = v33
		v62 = v35
		goto L13
	} else {
		goto L20
	}
L20:
	;
	if v35 != v37 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v43 = F_tolower(m, v35)
	mBase = m.M
	v44 = F_tolower(m, v37)
	mBase = m.M
	if v43 != v44 {
		v60 = v33
		v62 = v35
		goto L13
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v46 = int32(1)
	v49 = v33 + v46
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v50 != 0 {
		v32 = v32 + v46
		v33 = v49
		v34 = v34 - v46
		v35 = v50
		goto L17
	} else {
		goto L25
	}
L24:
	;
	goto L23
L25:
	;
	goto L18
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = l0 + int32(5)
	if l1&int32(1024) != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v81 = int32(51)
	goto L29
L28:
	;
	v81 = int32(52)
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v81
	v87 = F_my_snprintf(m, v7+int32(16), int32(64), int32(8505752), v7)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v91 = v7 + int32(16)
	v94 = F_strlen(m, v91)
	mBase = m.M
	v95 = F_my_hash_search(m, int32(18933568), v91, v94)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L1
	} else {
		goto L31
	}
L31:
	;
	if v95 == int32(0) {
		v101 = v19
		goto L3
	} else {
		goto L32
	}
L32:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v101 = v99
	goto L3
}
func F_getcwd(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = l1
	v11 = F___wasi_getcwd(m, l0, v6+int32(12))
	mBase = m.M
	if l0 != 0 {
		v24 = l0
		v25 = v11
		if v25 == int32(0) {
			v33 = v24
		} else {
			v28 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v25
			v33 = int32(0)
		}
		m.G0 = v6 + int32(16)
		return v33
	} else {
		if v11 != int32(68) {
			v24 = l0
			v25 = v11
			if v25 == int32(0) {
				v33 = v24
			} else {
				v28 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v25
				v33 = int32(0)
			}
			m.G0 = v6 + int32(16)
			return v33
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
			v15 = F_dlmalloc(m, v14)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				if v15 == int32(0) {
					v33 = int32(0)
				} else {
					v23 = F___wasi_getcwd(m, v15, v6+int32(12))
					mBase = m.M
					v24 = v15
					v25 = v23
					if v25 == int32(0) {
						v33 = v24
					} else {
						v28 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v25
						v33 = int32(0)
					}
				}
				m.G0 = v6 + int32(16)
				return v33
			}
		}
	}
}
func F_getopt_ull(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int64
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v62 int64
	_ = v62
	var v64 int64
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v83 int32
	_ = v83
	var v88 int64
	_ = v88
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v14 == int32(45) {
		v36 = int32(8508320)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l0
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
		m.T0[v41].(func(*base.Module, int32, int32, int32))(m, int32(0), v36, v11)
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			return int64(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(13)
			v88 = int64(0)
			m.G0 = v11 + int32(32)
			return v88
		}
	} else {
		v18 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v18
		v20 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v18
		v26 = F_strtoull(m, l0, v11+int32(28), int32(10))
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int64(0)
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			if v30 != int32(68) {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
				v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
				switch v48 & int32(255) {
				case 0:
					v62 = int64(1)
					v64 = v62
				default:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(9)
					v62 = int64(0)
					v64 = v62
				case 69, 101:
					v64 = int64(1152921504606846976)
				case 71, 103:
					v64 = int64(1073741824)
				case 75, 107:
					v64 = int64(1024)
				case 77, 109:
					v64 = int64(1048576)
				case 80, 112:
					v64 = int64(1125899906842624)
				case 84, 116:
					v64 = int64(1099511627776)
				}
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if v65 != 0 {
					v66 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v66
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v13
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = l0
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
					m.T0[v75].(func(*base.Module, int32, int32, int32))(m, int32(0), int32(8784801), v11+int32(16))
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						return int64(0)
					} else {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						if v79 != 0 {
							v88 = int64(0)
							m.G0 = v11 + int32(32)
							return v88
						} else {
							v82 = F_getopt_ull_limit_value(m, v26*v64, l1, int32(0))
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int64(0)
							} else {
								v88 = v82
								m.G0 = v11 + int32(32)
								return v88
							}
						}
					}
				} else {
					v82 = F_getopt_ull_limit_value(m, v26*v64, l1, int32(0))
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return int64(0)
					} else {
						v88 = v82
						m.G0 = v11 + int32(32)
						return v88
					}
				}
			} else {
				v36 = int32(8508358)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
				m.T0[v41].(func(*base.Module, int32, int32, int32))(m, int32(0), v36, v11)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int64(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(13)
					v88 = int64(0)
					m.G0 = v11 + int32(32)
					return v88
				}
			}
		}
	}
}
func F_getsockname(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int64
	_ = v42
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v142 int64
	_ = v142
	var v145 int64
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	v7 = m.G0
	v9 = v7 - int32(240)
	m.G0 = v9
	v13 = F___wasi_sock_addr_local(m, l0, v9+int32(2))
	mBase = m.M
	if v13 != 0 {
		if v13 == int32(57) {
			v16 = int32(3)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
			v179 = int32(0)
		} else {
			v21 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v13
			v179 = int32(-1)
		}
	} else {
		v24 = int32(0)
		if l1 == v24 {
			if l1 == int32(0) {
				v179 = v24
			} else {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if v75 != 0 {
					base.MemoryFill(m, l1, int32(0), v75)
				} else {
				}
				v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 1))))
				switch v78 - int32(1) {
				case 0:
					v81 = int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 2))) = uint16(v81)
					v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 2))))
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548636, 0, 4)))
					if v85 != 0 {
						v86 = int32(65535)
						v87 = v83 & v86
						v88 = int32(8)
						v95 = (v87<<(uint(v88)%32) | int32(base.Ui32(v87)>>(uint(v88)%32))) & v86
					} else {
						v95 = v83
					}
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 114, 2))) = uint16(v95)
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 6, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 4))) = v97
					v99 = int32(16)
					if base.Ui32(v99) <= base.Ui32(v75) {
						v102 = v99
					} else {
						v102 = v75
					}
					if v102 != 0 {
						base.MemoryCopy(m, l1, v9+int32(112), v102)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(16)
					v179 = int32(0)
				case 1:
					v109 = int32(2)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 2))) = uint16(v109)
					v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 2))))
					v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 22, 2))))
					v113 = int32(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 4))) = v111 | v112<<(uint(v113)%32)
					v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))))
					v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 26, 2))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v117 | v118<<(uint(v113)%32)
					v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 2))))
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548636, 0, 4)))
					if v125 != 0 {
						v126 = int32(65535)
						v127 = v123 & v126
						v128 = int32(8)
						v135 = (v127<<(uint(v128)%32) | int32(base.Ui32(v127)>>(uint(v128)%32))) & v126
					} else {
						v135 = v123
					}
					v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(14))), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(128))), 0, 8))) = v142
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 114, 2))) = uint16(v135)
					v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(6))), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v145
					v147 = int32(32)
					if base.Ui32(v147) <= base.Ui32(v75) {
						v150 = v147
					} else {
						v150 = v75
					}
					if v150 != 0 {
						base.MemoryCopy(m, l1, v9+int32(112), v150)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(32)
					v179 = int32(0)
				case 2:
					v157 = int32(3)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 2))) = uint16(v157)
					v161 = int32(2)
					v162 = v9 + int32(112) | v161
					base.MemoryCopy(m, v162, v9+int32(4), int32(108))
					v167 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 221, 1))) = uint8(v167)
					v170 = F_strlen(m, v162)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v170 + v161
					v179 = v167
				default:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(16)
					v176 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v176)
					v179 = v176
				}
			}
		} else {
			v27 = int32(1)
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456932, 0, 1))))
			if v29&v27 != 0 {
				if l1 == int32(0) {
					v179 = v24
				} else {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					if v75 != 0 {
						base.MemoryFill(m, l1, int32(0), v75)
					} else {
					}
					v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 1))))
					switch v78 - int32(1) {
					case 0:
						v81 = int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 2))) = uint16(v81)
						v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 2))))
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548636, 0, 4)))
						if v85 != 0 {
							v86 = int32(65535)
							v87 = v83 & v86
							v88 = int32(8)
							v95 = (v87<<(uint(v88)%32) | int32(base.Ui32(v87)>>(uint(v88)%32))) & v86
						} else {
							v95 = v83
						}
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 114, 2))) = uint16(v95)
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 6, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 4))) = v97
						v99 = int32(16)
						if base.Ui32(v99) <= base.Ui32(v75) {
							v102 = v99
						} else {
							v102 = v75
						}
						if v102 != 0 {
							base.MemoryCopy(m, l1, v9+int32(112), v102)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(16)
						v179 = int32(0)
					case 1:
						v109 = int32(2)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 2))) = uint16(v109)
						v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 2))))
						v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 22, 2))))
						v113 = int32(16)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 4))) = v111 | v112<<(uint(v113)%32)
						v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))))
						v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 26, 2))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v117 | v118<<(uint(v113)%32)
						v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 2))))
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548636, 0, 4)))
						if v125 != 0 {
							v126 = int32(65535)
							v127 = v123 & v126
							v128 = int32(8)
							v135 = (v127<<(uint(v128)%32) | int32(base.Ui32(v127)>>(uint(v128)%32))) & v126
						} else {
							v135 = v123
						}
						v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(14))), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(128))), 0, 8))) = v142
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 114, 2))) = uint16(v135)
						v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(6))), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v145
						v147 = int32(32)
						if base.Ui32(v147) <= base.Ui32(v75) {
							v150 = v147
						} else {
							v150 = v75
						}
						if v150 != 0 {
							base.MemoryCopy(m, l1, v9+int32(112), v150)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(32)
						v179 = int32(0)
					case 2:
						v157 = int32(3)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 2))) = uint16(v157)
						v161 = int32(2)
						v162 = v9 + int32(112) | v161
						base.MemoryCopy(m, v162, v9+int32(4), int32(108))
						v167 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 221, 1))) = uint8(v167)
						v170 = F_strlen(m, v162)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v170 + v161
						v179 = v167
					default:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(16)
						v176 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v176)
						v179 = v176
					}
				}
			} else {
				v33 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456932, 0, 1))) = uint8(v33)
				v38 = int32(0)
				v39 = F_socket(m, v33, v33, v38)
				mBase = m.M
				if v38 <= v39 {
					v42 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 224, 8))) = v42
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 232, 8))) = v42
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 224, 4))) = int32(589824001)
					v50 = F_bind(m, v39, v9+int32(224))
					mBase = m.M
					if v50 < int32(0) {
						v53 = F___wrap_close(m, v39)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548636, 0, 4))) = int32(1)
					} else {
						v59 = F___wasi_sock_addr_local(m, v39, v9+int32(112))
						mBase = m.M
						v60 = F___wrap_close(m, v39)
						mBase = m.M
						v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 114, 2))))
						v68 = base.B2i32(v61 == int32(10275)) | base.B2i32(v59 != int32(0))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548636, 0, 4))) = v68
					}
				} else {
					v68 = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548636, 0, 4))) = v68
				}
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if v75 != 0 {
					base.MemoryFill(m, l1, int32(0), v75)
				} else {
				}
				v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 1))))
				switch v78 - int32(1) {
				case 0:
					v81 = int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 2))) = uint16(v81)
					v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 2))))
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548636, 0, 4)))
					if v85 != 0 {
						v86 = int32(65535)
						v87 = v83 & v86
						v88 = int32(8)
						v95 = (v87<<(uint(v88)%32) | int32(base.Ui32(v87)>>(uint(v88)%32))) & v86
					} else {
						v95 = v83
					}
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 114, 2))) = uint16(v95)
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 6, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 4))) = v97
					v99 = int32(16)
					if base.Ui32(v99) <= base.Ui32(v75) {
						v102 = v99
					} else {
						v102 = v75
					}
					if v102 != 0 {
						base.MemoryCopy(m, l1, v9+int32(112), v102)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(16)
					v179 = int32(0)
				case 1:
					v109 = int32(2)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 2))) = uint16(v109)
					v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 2))))
					v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 22, 2))))
					v113 = int32(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 4))) = v111 | v112<<(uint(v113)%32)
					v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))))
					v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 26, 2))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v117 | v118<<(uint(v113)%32)
					v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 2))))
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548636, 0, 4)))
					if v125 != 0 {
						v126 = int32(65535)
						v127 = v123 & v126
						v128 = int32(8)
						v135 = (v127<<(uint(v128)%32) | int32(base.Ui32(v127)>>(uint(v128)%32))) & v126
					} else {
						v135 = v123
					}
					v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(14))), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(128))), 0, 8))) = v142
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 114, 2))) = uint16(v135)
					v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(6))), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v145
					v147 = int32(32)
					if base.Ui32(v147) <= base.Ui32(v75) {
						v150 = v147
					} else {
						v150 = v75
					}
					if v150 != 0 {
						base.MemoryCopy(m, l1, v9+int32(112), v150)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(32)
					v179 = int32(0)
				case 2:
					v157 = int32(3)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 2))) = uint16(v157)
					v161 = int32(2)
					v162 = v9 + int32(112) | v161
					base.MemoryCopy(m, v162, v9+int32(4), int32(108))
					v167 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 221, 1))) = uint8(v167)
					v170 = F_strlen(m, v162)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v170 + v161
					v179 = v167
				default:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(16)
					v176 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v176)
					v179 = v176
				}
			}
		}
	}
	m.G0 = v9 + int32(240)
	return v179
}
