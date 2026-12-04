package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_HandleTlsResumption(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v197 int32
	_ = v197
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v418 int32
	_ = v418
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v446 int32
	_ = v446
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v489 int32
	_ = v489
	var v509 int32
	_ = v509
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v584, v584__h uint64
	_, _ = v584, v584__h
	var v588, v588__h uint64
	_, _ = v588, v588__h
	var v592, v592__h uint64
	_, _ = v592, v592__h
	var v596, v596__h uint64
	_, _ = v596, v596__h
	var v611 int32
	_ = v611
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v641 int32
	_ = v641
	var v648 int32
	_ = v648
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v13 = F_wolfSSL_GetSession(m, l0, v9+int32(165), int32(1))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v13 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v19 & int32(-32769)
	return int32(0)
L4:
	;
	goto L5
L5:
	;
	v26 = F_wc_Time(m, int32(0))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 468, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	if base.Ui32(v29+v30) < base.Ui32(base.I32_wrap_i64(v26)) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v33 & int32(-32769)
	return int32(0)
L8:
	;
	goto L9
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v43 = int32(base.Ui32(v39)>>(uint(int32(14))%32)) & int32(1)
	v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 150, 2))))
	if v43 == v44 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	return v648
L11:
	;
	if v117 == v46 {
		goto L35
	} else {
		goto L36
	}
L12:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 154, 1))))
	v96 = int32(0)
	goto L28
L13:
	;
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v46 != 0 {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if v44 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v117 = int32(0)
	goto L11
L17:
	;
	v56 = int32(0)
	if v44 == v56 {
		v648 = v56
		goto L10
	} else {
		goto L20
	}
L18:
	;
	if v43 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v50 & int32(-32769)
	return int32(0)
L20:
	;
	if v39&int32(16384) != 0 {
		v648 = v56
		goto L10
	} else {
		goto L21
	}
L21:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
	if v61 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v82 = F_SendAlert_ex(m, l0, int32(2), int32(40))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L1
	} else {
		goto L27
	}
L23:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
	v67 = F_SendAlert_ex(m, l0, v61, v64)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	if v67 == int32(0) {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
	if v72 == int32(2) {
		v648 = int32(-414)
		goto L10
	} else {
		goto L26
	}
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934632)
	return int32(-414)
L27:
	;
	return int32(-414)
L28:
	;
	v102 = l1 + v96
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(4))), 0, 1))))
	if v93 == v105 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v117 = (v46-int32(1))&int32(-2) + int32(2)
	goto L11
L30:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(5))), 0, 1))))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 155, 1))))
	if v109 == v110 {
		v117 = v96
		goto L11
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v113 = v96 + int32(2)
	if base.Ui32(v113) < base.Ui32(v46) {
		v96 = v113
		goto L28
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	goto L29
L35:
	;
	v124 = int32(-500)
	if l0 == int32(0) {
		v648 = v124
		goto L10
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v151&int32(128) != 0 {
		goto L46
	} else {
		goto L47
	}
L38:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
	if v127 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v147 = F_SendAlert_ex(m, l0, int32(2), int32(47))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L1
	} else {
		goto L44
	}
L40:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
	v133 = F_SendAlert_ex(m, l0, v127, v130)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L1
	} else {
		goto L41
	}
L41:
	;
	if v133 == int32(0) {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
	if v137 == int32(2) {
		v648 = v124
		goto L10
	} else {
		goto L43
	}
L43:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934639)
	return int32(-500)
L44:
	;
	return int32(-500)
L45:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v553 = F_wc_RNG_GenerateBlock(m, v548, v549+int32(52), int32(32))
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L1
	} else {
		goto L134
	}
L46:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 154, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))) = uint8(v154)
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 155, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))) = uint8(v156)
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
	v170 = F_GetCipherSpec(m, v161&int32(3), v164, v165, l0+int32(498), l0+int32(800))
	mBase = m.M
	if v170 != 0 {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L48
L48:
	;
	v542 = F_MatchSuite(m, l0, l1)
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L1
	} else {
		goto L132
	}
L49:
	;
	if v170 != 0 {
		v648 = v170
		goto L10
	} else {
		goto L56
	}
L50:
	;
	goto L49
L51:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v171 != int32(3) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if v174 == int32(0) {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v179 | int32(524288)
	if v174 == int32(1) {
		goto L50
	} else {
		goto L54
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v179 | int32(1572864)
	if base.Ui32(v174) < base.Ui32(int32(4)) {
		goto L50
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v179 | int32(3670016)
	goto L50
L56:
	;
	v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	v219 = base.B2i32(v217 != int32(3))
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v223 = v219 | base.B2i32(base.Ui32(v220) < base.Ui32(int32(4)))
	if v223 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v541 != 0 {
		v648 = v541
		goto L10
	} else {
		goto L131
	}
L58:
	;
	v224 = int32(510)
	goto L60
L59:
	;
	v224 = int32(392)
	goto L60
L60:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v224)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v226)
	if v226 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v230)
	v541 = int32(0)
	goto L57
L62:
	;
	goto L63
L63:
	;
	v236 = v220 & int32(255)
	if v219|base.B2i32(base.Ui32(v236) < base.Ui32(int32(3))) != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v240 = int32(2)
	goto L66
L65:
	;
	v240 = int32(4)
	goto L66
L66:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v240)
	switch v197 {
	case 0:
		v509 = v197
		goto L67
	case 1:
		goto L68
	default:
		goto L69
	}
L67:
	;
	v541 = v509
	goto L57
L68:
	;
	v509 = int32(-501)
	goto L67
L69:
	;
	v242 = int32(3)
	v243 = base.B2i32(v217 == v242)
	v251 = v243 & base.B2i32(base.Ui32(v242) < base.Ui32(v236))
	v256 = int32(0)
	v260 = int32(-501)
	v261 = v226
	v266 = v240
	goto L70
L70:
	;
	v272 = l1 + int32(304) + v256
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 1, 1))))
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))))
	if v274 == int32(8) {
		goto L76
	} else {
		goto L77
	}
L71:
	;
	v509 = v483
	goto L67
L72:
	;
	if base.Ui32(v256+int32(3)) < base.Ui32(v197) {
		v256 = v256 + int32(2)
		v260 = v483
		v261 = v484
		v266 = v489
		goto L70
	} else {
		goto L130
	}
L73:
	;
	goto L98
L74:
	;
	v318 = v261 & int32(255)
	if v318 == int32(1) {
		goto L92
	} else {
		goto L93
	}
L75:
	;
	v308 = int32(9)
	v309 = int32(6)
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1028, 4)))
	if v310 != int32(2140104148) {
		v315 = v308
		v316 = v309
		goto L74
	} else {
		goto L89
	}
L76:
	;
	if v273&int32(255) == int32(7) {
		goto L75
	} else {
		goto L79
	}
L77:
	;
	v294 = v273
	v295 = v274
	goto L78
L78:
	;
	if base.Ui32(v295&int32(255)) < base.Ui32(v240) {
		v483 = v260
		v484 = v261
		v489 = v266
		goto L72
	} else {
		goto L86
	}
L79:
	;
	v288 = base.B2i32(base.Ui32((v273-int32(9))&int32(255)) < base.Ui32(int32(3)))
	if base.Ui32((v273-int32(9))&int32(255)) < base.Ui32(int32(3)) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v289 = v273 - int32(5)
	goto L82
L81:
	;
	v289 = v273
	goto L82
L82:
	;
	if base.Ui32((v273-int32(9))&int32(255)) < base.Ui32(int32(3)) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v292 = int32(10)
	goto L85
L84:
	;
	v292 = int32(8)
	goto L85
L85:
	;
	v294 = v292
	v295 = v289
	goto L78
L86:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1028, 4)))
	if v299 != int32(2140104148) {
		v315 = v294
		v316 = v295
		goto L74
	} else {
		goto L87
	}
L87:
	;
	v304 = int32(9)
	if v294&int32(255) != v304 {
		v483 = v260
		v484 = v261
		v489 = v266
		goto L72
	} else {
		goto L88
	}
L88:
	;
	v336 = v304
	v337 = v295
	v339 = int32(1)
	goto L73
L89:
	;
	v336 = v308
	v337 = v309
	v339 = int32(1)
	goto L73
L90:
	;
	v336 = v315
	v337 = v316
	v339 = int32(0)
	goto L73
L91:
	;
	if base.B2i32(v322 != int32(8))&v251 != 0 {
		v483 = v260
		v484 = v261
		v489 = v266
		goto L72
	} else {
		goto L97
	}
L92:
	;
	v322 = v315 & int32(255)
	if v251|base.B2i32(v322 == int32(8)) != 0 {
		goto L91
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	if v315&int32(255) == v318 {
		goto L90
	} else {
		goto L96
	}
L95:
	;
	goto L94
L96:
	;
	v483 = v260
	v484 = v261
	v489 = v266
	goto L72
L97:
	;
	goto L90
L98:
	;
	if v339 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v337)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v336)
	v541 = int32(0)
	goto L57
L111:
	;
	goto L112
L112:
	;
	if v223|base.B2i32(v336&int32(255) != int32(3)) == int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v418 = (v337 - int32(2)) & int32(255)
	if base.Ui32(int32(4)) < base.Ui32(v418) {
		v483 = v260
		v484 = v261
		v489 = v266
		goto L72
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	if base.Ui32(int32(4)) < base.Ui32((v337-int32(2))&int32(255)) {
		v483 = v260
		v484 = v261
		v489 = v266
		goto L72
	} else {
		goto L119
	}
L116:
	;
	if int32(base.Ui32(int32(29))>>(uint(v418)%32))&int32(1) == int32(0) {
		v483 = v260
		v484 = v261
		v489 = v266
		goto L72
	} else {
		goto L117
	}
L117:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418+int32(15921604))), 0, 1))))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	if v429 != v430&int32(-4) {
		v483 = v260
		v484 = v261
		v489 = v266
		goto L72
	} else {
		goto L118
	}
L118:
	;
	v434 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v434)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v337)
	v541 = int32(0)
	goto L57
L119:
	;
	if v260 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	v483 = int32(0)
	v484 = v472
	v489 = v473
	goto L72
L121:
	;
	v446 = int32(255)
	if base.Ui32(v266&v446) < base.Ui32(v337&v446) {
		v472 = v261
		v473 = v266
		goto L120
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	if v243&base.B2i32(v236 == v242) == int32(0) {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	goto L123
L125:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v336)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v337)
	v472 = v336
	v473 = v337
	goto L120
L126:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v453&int32(768) != int32(256) {
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v459 = v337 & int32(255)
	if base.Ui32(int32(6)) < base.Ui32(v459) {
		v483 = v260
		v484 = v261
		v489 = v266
		goto L72
	} else {
		goto L128
	}
L128:
	;
	if int32(1)<<(uint(v459)%32)&int32(116) == int32(0) {
		v483 = v260
		v484 = v261
		v489 = v266
		goto L72
	} else {
		goto L129
	}
L129:
	;
	goto L125
L130:
	;
	goto L71
L131:
	;
	goto L45
L132:
	;
	if int32(0) <= v542 {
		goto L45
	} else {
		goto L133
	}
L133:
	;
	v648 = int32(-500)
	goto L10
L134:
	;
	if v553 != 0 {
		v648 = v553
		goto L10
	} else {
		goto L135
	}
L135:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v556&int32(524288) != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v559 = int32(0)
	v568 = m.G0
	v570 = v568 - int32(288)
	m.G0 = v570
	v572 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
	v573 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
	v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v576 = int32(224)
	base.MemoryFill(m, v570, v559, v576)
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v579 = F_IsAtLeastTLSv1_2(m, l0)
	mBase = m.M
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	base.Simd_p_fx28(m, v578, v570)
	v611 = F_wc_PRF_TLS(m, v570, (v572+(v573+v574))<<(uint(int32(1))%32), v578+int32(165), int32(48), int32(15921696), int32(13), v570+v576, int32(64), v579, v582, v581, v580)
	mBase = m.M
	if v611 == v559 {
		goto L140
	} else {
		goto L141
	}
L137:
	;
	v626 = int32(0)
	v627 = v556
	goto L138
L138:
	;
	if v627&int32(524288) == int32(0) {
		goto L143
	} else {
		goto L144
	}
L139:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v626 = v616
	v627 = v625
	goto L138
L140:
	;
	v615 = F_StoreKeys(m, l0, v570, int32(3))
	mBase = m.M
	v616 = v615
	goto L142
L141:
	;
	v616 = v611
	goto L142
L142:
	;
	v617 = base.AtomicFence(m)
	base.MemoryFill(m, v570, int32(0), int32(224))
	v621 = base.AtomicFence(m)
	m.G0 = v570 + int32(288)
	goto L139
L143:
	;
	v632 = F_DeriveKeys(m, l0)
	mBase = m.M
	v633 = v632
	goto L145
L144:
	;
	v633 = v626
	goto L145
L145:
	;
	v634 = int32(13)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))) = uint8(v634)
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	if v633 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v641 = int32(0)
	goto L148
L147:
	;
	v641 = int32(2097152)
	goto L148
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v636&int32(-2097153) | v641
	return v633
}
