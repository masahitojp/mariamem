package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_decimal_round(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v199 int32
	_ = v199
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v221 int32
	_ = v221
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v360 int32
	_ = v360
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v432 int32
	_ = v432
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v479 int32
	_ = v479
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v500 int32
	_ = v500
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v535 int32
	_ = v535
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v561 int32
	_ = v561
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v603 int32
	_ = v603
	var v619 int32
	_ = v619
	v5 = int32(0)
	if v5 < l2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = base.I32_div_u_s(l2+int32(8), int32(9))
	v28 = v21
	goto L3
L2:
	;
	v22 = int32(0)
	v26 = base.I32_div_u_s(v22-l2, int32(9))
	v28 = v22 - v26
	goto L3
L3:
	;
	v30 = int32(0)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v30 < v31 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v34 = int32(8)
	goto L6
L5:
	;
	v34 = v30
	goto L6
L6:
	;
	v37 = base.I32_div_s(v34+v31, int32(9))
	v39 = int32(0)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v39 < v40 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v43 = int32(8)
	goto L9
L8:
	;
	v43 = v39
	goto L9
L9:
	;
	v46 = base.I32_div_s(v43+v40, int32(9))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	switch l3 {
	case 0:
		goto L11
	default:
		v58 = int32(5)
		goto L10
	case 3:
		goto L13
	case 4:
		goto L12
	}
L10:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v60 = v28 + v37
	if v47 < v60 {
		goto L20
	} else {
		goto L21
	}
L11:
	;
	v58 = int32(10)
	goto L10
L12:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v55 != 0 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v51 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v52 = int32(10)
	goto L16
L15:
	;
	v52 = int32(0)
	goto L16
L16:
	;
	v58 = v52
	goto L10
L17:
	;
	v56 = int32(0)
	goto L19
L18:
	;
	v56 = int32(10)
	goto L19
L19:
	;
	v58 = v56
	goto L10
L20:
	;
	v63 = v47 - v37
	v66 = v63 * int32(9)
	v67 = v63
	v68 = int32(1)
	goto L22
L21:
	;
	v66 = l2
	v67 = v28
	v68 = v5
	goto L22
L22:
	;
	if v66+v31 < int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v72 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v72
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v72)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	return v72
L24:
	;
	goto L25
L25:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if l0 != l1 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	if v67 < v46 {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v148 = v59
	v149 = v80
	goto L28
L28:
	;
	if v46 < v67 {
		goto L44
	} else {
		goto L45
	}
L29:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v136)
	if v37 < v47 {
		goto L39
	} else {
		goto L40
	}
L30:
	;
	v83 = v46
	goto L32
L31:
	;
	v83 = v67
	goto L32
L32:
	;
	v86 = (v37 + v83) << (uint(int32(2)) % 32)
	if v86 <= int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v126 = v59
	v127 = v59
	goto L29
L34:
	;
	goto L35
L35:
	;
	v89 = int32(2)
	v102 = v37<<(uint(v89)%32) + v83<<(uint(v89)%32) + v59 - int32(4)
	v103 = v80 + v86
	goto L36
L36:
	;
	v113 = int32(4)
	v114 = v103 - v113
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = v115
	if base.Ui32(v80) < base.Ui32(v114) {
		v102 = v102 - v113
		v103 = v114
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v126 = v120
	v127 = v120
	goto L29
L38:
	;
	goto L37
L39:
	;
	v139 = v37
	goto L41
L40:
	;
	v139 = v47
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v139 * int32(9)
	v148 = v126
	v149 = v127
	goto L28
L42:
	;
	return v619
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v592
	v619 = v603
	goto L42
L44:
	;
	if v47 < v60 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L46
L46:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v175 <= v66 {
		v592 = v66
		v603 = v68
		goto L43
	} else {
		goto L51
	}
L47:
	;
	v160 = v47
	goto L49
L48:
	;
	v160 = v60
	goto L49
L49:
	;
	v164 = (v160 - (v37 + v46)) << (uint(int32(2)) % 32)
	if v164 == int32(0) {
		v592 = v66
		v603 = v68
		goto L43
	} else {
		goto L50
	}
L50:
	;
	v167 = int32(2)
	base.MemoryFill(m, v148+v37<<(uint(v167)%32)+v46<<(uint(v167)%32), int32(0), v164)
	v592 = v66
	v603 = v68
	goto L43
L51:
	;
	v177 = v67 + v37
	v181 = v177<<(uint(int32(2))%32) - int32(4)
	v182 = v148 + v181
	v184 = v67 * int32(9)
	if v184 == v66 {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	if v348 <= int32(999999999) {
		goto L83
	} else {
		goto L84
	}
L53:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v338 + int32(1)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	v347 = v182
	v348 = v342
	goto L52
L54:
	;
	if int32(0) < v177 {
		goto L53
	} else {
		goto L81
	}
L55:
	;
	v186 = v181 + v149
	switch v58 {
	case 0:
		goto L62
	default:
		goto L60
	case 5:
		goto L61
	}
L56:
	;
	goto L57
L57:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	v268 = int32(2)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184<<(uint(v268)%32)+(v66^int32(-1))<<(uint(v268)%32)+int32(16037152))), 0, 4)))
	v278 = base.I32_div_s(v267, v277)
	v279 = int32(10)
	v280 = base.I32_div_s(v278, v279)
	v283 = v278 - v280*v279
	if v58 < v283 {
		goto L75
	} else {
		goto L76
	}
L58:
	;
	v259 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = v259
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v259)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	return v259
L59:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	v347 = v182
	v348 = v258
	goto L52
L60:
	;
	if v177 == int32(0) {
		goto L58
	} else {
		goto L73
	}
L61:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4)))
	if int32(599999999) < v212 {
		goto L54
	} else {
		goto L68
	}
L62:
	;
	v187 = v46 - v67
	if v187 <= int32(0) {
		goto L60
	} else {
		goto L63
	}
L63:
	;
	v199 = v186 + v187<<(uint(int32(2))%32)
	goto L64
L64:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	if v208 != 0 {
		goto L54
	} else {
		goto L66
	}
L65:
	;
	goto L60
L66:
	;
	v210 = v199 - int32(4)
	if base.Ui32(v186) < base.Ui32(v210) {
		v199 = v210
		goto L64
	} else {
		goto L67
	}
L67:
	;
	goto L65
L68:
	;
	if v212 < int32(500000000) {
		goto L60
	} else {
		goto L69
	}
L69:
	;
	if l3 == int32(2) {
		goto L54
	} else {
		goto L70
	}
L70:
	;
	if v177 <= int32(0) {
		goto L60
	} else {
		goto L71
	}
L71:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	if v221&int32(1) == int32(0) {
		goto L59
	} else {
		goto L72
	}
L72:
	;
	goto L53
L73:
	;
	goto L59
L74:
	;
	v299 = (v297 - v283) * v277
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v299
	v347 = v182
	v348 = v299
	goto L52
L75:
	;
	v297 = v278 + int32(10)
	goto L74
L76:
	;
	if v58 != int32(5) {
		v297 = v278
		goto L74
	} else {
		goto L77
	}
L77:
	;
	if v283 != int32(5) {
		v297 = v278
		goto L74
	} else {
		goto L78
	}
L78:
	;
	if l3 == int32(2) {
		goto L75
	} else {
		goto L79
	}
L79:
	;
	if v280&int32(1) == int32(0) {
		v297 = v278
		goto L74
	} else {
		goto L80
	}
L80:
	;
	goto L75
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4))) = int32(1000000000)
	v321 = v182 + int32(4)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	v347 = v321
	v348 = v322
	goto L52
L82:
	;
	if v46 <= v529 {
		goto L124
	} else {
		goto L125
	}
L83:
	;
	v360 = int32(2)
	v366 = int32(8)
	v372 = int32(-5) - v347
	v376 = v347
	v377 = v347 + v177<<(uint(v360)%32) - v37<<(uint(v360)%32) + v366
	v378 = v347 + v366
	goto L86
L84:
	;
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4))) = v348 - int32(1000000000)
	v432 = v347 - int32(4)
	goto L99
L86:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4)))
	if v387 != 0 {
		v524 = v66
		v526 = v376
		v529 = v67
		v530 = v37
		v535 = v68
		goto L82
	} else {
		goto L88
	}
L87:
	;
	v398 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v398)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
	if v398 < v66 {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	v388 = int32(4)
	v389 = v372 + v388
	v391 = v378 - v388
	v393 = v377 - v388
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v376 != v394 {
		v372 = v389
		v376 = v376 - v388
		v377 = v393
		v378 = v391
		goto L86
	} else {
		goto L89
	}
L89:
	;
	goto L87
L90:
	;
	v406 = v66
	goto L92
L91:
	;
	v406 = v398
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v406
	if v67 < int32(0) {
		v619 = v398
		goto L42
	} else {
		goto L93
	}
L93:
	;
	if base.Ui32(v391) < base.Ui32(v393) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v411 = v393
	goto L96
L95:
	;
	v411 = v391
	goto L96
L96:
	;
	v416 = (v411+v389)&int32(-4) + int32(4)
	if v416 == int32(0) {
		v619 = v398
		goto L42
	} else {
		goto L97
	}
L97:
	;
	v419 = int32(0)
	base.MemoryFill(m, v394, v419, v416)
	return v419
L98:
	;
	v460 = v67 - int32(1)
	v461 = base.B2i32(v177 < v47)
	if v177 < v47 {
		goto L106
	} else {
		goto L107
	}
L99:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v432) < base.Ui32(v443) {
		goto L98
	} else {
		goto L101
	}
L100:
	;
	v524 = v66
	v526 = v454 + int32(4)
	v529 = v67
	v530 = v37
	v535 = v68
	goto L82
L101:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	v449 = base.B2i32(v447 < int32(999999999))
	if v447 < int32(999999999) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v450 = int32(1)
	goto L104
L103:
	;
	v450 = int32(-999999999)
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4))) = v450 + v447
	v454 = v432 - int32(4)
	if v449 == int32(0) {
		v432 = v454
		goto L99
	} else {
		goto L105
	}
L105:
	;
	goto L100
L106:
	;
	v462 = v67
	goto L108
L107:
	;
	v462 = v460
	goto L108
L108:
	;
	v463 = int32(0)
	if v463 < v462 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v466 = v462
	goto L111
L110:
	;
	v466 = v463
	goto L111
L111:
	;
	v467 = v37 + v466
	v470 = v443 + v467<<(uint(int32(2))%32)
	if int32(0) < v467 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v479 = v470
	goto L115
L113:
	;
	v500 = v470
	goto L114
L114:
	;
	if v177 < v47 {
		goto L118
	} else {
		goto L119
	}
L115:
	;
	v491 = v479 - int32(4)
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4))) = v492
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v494) < base.Ui32(v491) {
		v479 = v491
		goto L115
	} else {
		goto L117
	}
L116:
	;
	v500 = v491
	goto L114
L117:
	;
	goto L116
L118:
	;
	v511 = v66
	goto L120
L119:
	;
	v511 = v460 * int32(9)
	goto L120
L120:
	;
	if v177 < v47 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v513 = v68
	goto L123
L122:
	;
	v513 = int32(1)
	goto L123
L123:
	;
	v514 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 4))) = v514
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v516 + v514
	v524 = v511
	v526 = v500
	v529 = v462
	v530 = v37 + v514
	v535 = v513
	goto L82
L124:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v573 = base.I32_rem_s(v571, int32(9))
	if v573 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L125:
	;
	if v524|v530 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v541 = v529 + v530
	goto L128
L127:
	;
	v541 = int32(1)
	goto L128
L128:
	;
	if v47 <= v541 {
		goto L124
	} else {
		goto L129
	}
L129:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v544 = int32(2)
	v545 = v541 << (uint(v544) % 32)
	v546 = v543 + v545
	v548 = v546 + int32(4)
	v551 = v47<<(uint(v544)%32) + v543
	if base.Ui32(v551) < base.Ui32(v548) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v553 = v548
	goto L132
L131:
	;
	v553 = v551
	goto L132
L132:
	;
	v561 = (v553+(v543^int32(-1))-v545)&int32(-4) + int32(4)
	if v561 == int32(0) {
		goto L124
	} else {
		goto L133
	}
L133:
	;
	base.MemoryFill(m, v546, int32(0), v561)
	goto L124
L134:
	;
	v586 = int32(0)
	if v586 < v524 {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 4)))
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573<<(uint(int32(2))%32)+int32(16037152))), 0, 4)))
	if v576 < v581 {
		goto L134
	} else {
		goto L136
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v571 + int32(1)
	goto L134
L137:
	;
	v589 = v524
	goto L139
L138:
	;
	v589 = v586
	goto L139
L139:
	;
	v592 = v589
	v603 = v535
	goto L43
}
