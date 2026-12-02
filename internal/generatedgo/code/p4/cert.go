package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_GetCertName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v222 int32
	_ = v222
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v280 int32
	_ = v280
	var v287 int32
	_ = v287
	var v298 int32
	_ = v298
	var v308 int32
	_ = v308
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v356 int64
	_ = v356
	var v359 int64
	_ = v359
	var v374 int64
	_ = v374
	var v378 int32
	_ = v378
	var v379 int64
	_ = v379
	var v390 int64
	_ = v390
	var v393 int64
	_ = v393
	var v404 int64
	_ = v404
	var v407 int64
	_ = v407
	var v418 int64
	_ = v418
	var v421 int64
	_ = v421
	var v432 int64
	_ = v432
	var v435 int64
	_ = v435
	var v443 int32
	_ = v443
	var v444 int64
	_ = v444
	var v449 int64
	_ = v449
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v581 int32
	_ = v581
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v602 int32
	_ = v602
	var v612 int32
	_ = v612
	v8 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(128)
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v25 = l4 + v24
	v29 = m.G0
	v31 = v29 - int32(112)
	m.G0 = v31
	v35 = F_wc_InitSha_ex(m, v31, v8, int32(-2))
	mBase = m.M
	if v35 == v8 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v49 = int32(0)
	base.MemoryFill(m, v22+int32(16), v49, int32(112))
	v52 = int32(-140)
	if v43 == v49 {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v38 = F_wc_ShaUpdate(m, v31, v25, l6-v24)
	mBase = m.M
	if v38 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v43 = v35
	goto L4
L4:
	;
	m.G0 = v31 + int32(112)
	goto L1
L5:
	;
	v41 = F_wc_ShaFinal(m, v31, l2)
	mBase = m.M
	v42 = v41
	goto L7
L6:
	;
	v42 = v38
	goto L7
L7:
	;
	v43 = v42
	goto L4
L8:
	;
	m.G0 = v22 + int32(128)
	return v612
L9:
	;
	v67 = v24 + int32(1)
	if base.Ui32(l6) < base.Ui32(v67) {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 856, 4)))
	v56 = F_wolfSSL_X509_NAME_new_ex(m, v55)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v61 = v52
	goto L12
L12:
	;
	F_wolfSSL_X509_NAME_free(m, int32(0))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L13
	} else {
		goto L16
	}
L13:
	;
	return int32(0)
L14:
	;
	if v56 != 0 {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v61 = int32(-125)
	goto L12
L16:
	;
	v612 = v61
	goto L8
L17:
	;
	F_wolfSSL_X509_NAME_free(m, v56)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L13
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v72 != int32(48) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v612 = int32(-132)
	goto L8
L21:
	;
	F_wolfSSL_X509_NAME_free(m, v56)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L13
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v78 = v24 + int32(2)
	if base.Ui32(l6) < base.Ui32(v78) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v612 = v52
	goto L8
L25:
	;
	F_wolfSSL_X509_NAME_free(m, v56)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L13
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v67)), 0, 1))))
	v84 = base.I32_extend8_s(v83)
	if int32(0) <= v84 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v612 = v52
	goto L8
L29:
	;
	if l6 != v266+v267 {
		goto L67
	} else {
		goto L68
	}
L30:
	;
	v266 = v78
	v267 = v83
	goto L29
L31:
	;
	goto L32
L32:
	;
	v88 = v83 & int32(127)
	if v84 != int32(-128) {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	if v241 < int32(0) {
		goto L61
	} else {
		goto L62
	}
L34:
	;
	v117 = int32(3)
	v118 = v83 & v117
	if base.Ui32(v117) <= base.Ui32(v88-int32(1)) {
		goto L51
	} else {
		goto L52
	}
L35:
	;
	if v88 != 0 {
		v115 = v103
		v116 = v104
		goto L34
	} else {
		goto L49
	}
L36:
	;
	v110 = v24 + int32(3)
	if base.Ui32(v110) <= base.Ui32(l6) {
		v115 = int32(128)
		v116 = v110
		goto L34
	} else {
		goto L47
	}
L37:
	;
	if v88 == int32(1) {
		goto L36
	} else {
		goto L40
	}
L38:
	;
	v103 = v8
	goto L39
L39:
	;
	v104 = v78 + v88
	if base.Ui32(v104) <= base.Ui32(l6) {
		goto L35
	} else {
		goto L45
	}
L40:
	;
	if base.Ui32(int32(4)) < base.Ui32(v88) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	F_wolfSSL_X509_NAME_free(m, v56)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L13
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v103 = int32(1) << (uint(v88<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L39
L44:
	;
	v612 = v52
	goto L8
L45:
	;
	F_wolfSSL_X509_NAME_free(m, v56)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L13
	} else {
		goto L46
	}
L46:
	;
	v612 = v52
	goto L8
L47:
	;
	F_wolfSSL_X509_NAME_free(m, v56)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L13
	} else {
		goto L48
	}
L48:
	;
	v612 = v52
	goto L8
L49:
	;
	v240 = v78
	v241 = int32(0)
	v247 = v103
	goto L33
L50:
	;
	v240 = v116
	v241 = v222
	v247 = v115
	goto L33
L51:
	;
	v125 = v83 & int32(124)
	v128 = v24 + v125 + int32(2)
	v138 = v125
	goto L54
L52:
	;
	v174 = v78
	v175 = int32(0)
	goto L53
L53:
	;
	v193 = l4 + v174
	v195 = v175
	v197 = v118
	goto L58
L54:
	;
	v149 = v138 - int32(4)
	if v149 != 0 {
		v138 = v149
		goto L54
	} else {
		goto L56
	}
L55:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v128-int32(4))), 0, 4)))
	v159 = int32(8)
	v163 = int32(base.Ui32((v153^base.I32_rotr(v153, int32(16)))&int32(-16711936))>>(uint(v159)%32)) ^ base.I32_rotr(v153, v159)
	if v118 == int32(0) {
		v222 = v163
		goto L50
	} else {
		goto L57
	}
L56:
	;
	goto L55
L57:
	;
	v174 = v128
	v175 = v163
	goto L53
L58:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))))
	v208 = v205 | v195<<(uint(int32(8))%32)
	v209 = int32(1)
	v212 = v197 - v209
	if v212 != 0 {
		v193 = v193 + v209
		v195 = v208
		v197 = v212
		goto L58
	} else {
		goto L60
	}
L59:
	;
	v222 = v208
	goto L50
L60:
	;
	goto L59
L61:
	;
	F_wolfSSL_X509_NAME_free(m, v56)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L13
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	if base.Ui32(v247) <= base.Ui32(v241) {
		v266 = v240
		v267 = v241
		goto L29
	} else {
		goto L65
	}
L64:
	;
	v612 = v52
	goto L8
L65:
	;
	F_wolfSSL_X509_NAME_free(m, v56)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L13
	} else {
		goto L66
	}
L66:
	;
	v612 = v52
	goto L8
L67:
	;
	F_wolfSSL_X509_NAME_free(m, v56)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L13
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v266
	if l3 == int32(1) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v612 = v52
	goto L8
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4))) = v267
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4))) = l4 + v266
	goto L73
L72:
	;
	goto L73
L73:
	;
	v287 = int32(0)
	if base.Ui32(l6) <= base.Ui32(v266) {
		v590 = v266
		v591 = v287
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v602 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v591)), 0, 1))) = uint8(v602)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v590
	if l3 == v602 {
		goto L146
	} else {
		goto L147
	}
L75:
	;
	v298 = v287
	goto L76
L76:
	;
	v308 = int32(11)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 124, 1))) = uint8(v308)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 4))) = int32(21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 108, 4))) = int32(15940404)
	v321 = F_GetASN_Items(m, int32(15940416), v22+int32(16), int32(4), int32(1), l4, v22+int32(12), l6)
	mBase = m.M
	if v321 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	if v572 == int32(0) {
		v590 = v575
		v591 = v565
		goto L74
	} else {
		goto L143
	}
L78:
	;
	F_wolfSSL_X509_NAME_free(m, v56)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L13
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
	switch v325 - int32(3) {
	case 0:
		goto L89
	default:
		goto L83
	case 6:
		goto L88
	case 7:
		goto L87
	case 8:
		goto L86
	}
L81:
	;
	v612 = v321
	goto L8
L82:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if base.B2i32(v572 == int32(0))&base.B2i32(base.Ui32(v575) < base.Ui32(l6)) != 0 {
		v298 = v565
		goto L76
	} else {
		goto L142
	}
L83:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 4)))
	if v560 != 0 {
		goto L139
	} else {
		goto L140
	}
L84:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 4)))
	if v532 != 0 {
		goto L128
	} else {
		goto L129
	}
L85:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 108, 4)))
	if l3 != int32(1) {
		goto L112
	} else {
		goto L113
	}
L86:
	;
	v444 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
	v449 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324+int32(8))), 0, 2))))
	if v444^int64(4339079706868516395)|(v449^int64(258)) != int64(0) {
		goto L83
	} else {
		goto L110
	}
L87:
	;
	v374 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
	v378 = v324 + int32(8)
	v379 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
	if v374^int64(7218411018243183113)|(v379^int64(257)) == int64(0) {
		goto L96
	} else {
		goto L97
	}
L88:
	;
	v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
	v359 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324+int32(8))), 0, 1))))
	if v356^int64(648815178079045162)|(v359^int64(1)) != int64(0) {
		goto L83
	} else {
		goto L95
	}
L89:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))))
	if v328 != int32(85) {
		goto L83
	} else {
		goto L90
	}
L90:
	;
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 1, 1))))
	if v331 != int32(4) {
		goto L83
	} else {
		goto L91
	}
L91:
	;
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 2, 1))))
	if base.Ui32(int32(15)) < base.Ui32((v334-int32(3))&int32(255)) {
		goto L83
	} else {
		goto L92
	}
L92:
	;
	v344 = v334*int32(24) + int32(18534464)
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344-int32(68))), 0, 1))))
	if v347 == int32(0) {
		goto L83
	} else {
		goto L93
	}
L93:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344-int32(52))), 0, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344-int32(72))), 0, 4)))
	if v355 != 0 {
		v467 = v347
		v468 = v352
		v469 = v334
		v470 = v355
		goto L85
	} else {
		goto L94
	}
L94:
	;
	v522 = v352
	v523 = v298
	goto L84
L95:
	;
	v467 = int32(14)
	v468 = int32(48)
	v469 = int32(256)
	v470 = int32(8801277)
	goto L85
L96:
	;
	v467 = int32(5)
	v468 = int32(458)
	v469 = int32(18)
	v470 = int32(8802165)
	goto L85
L97:
	;
	goto L98
L98:
	;
	v390 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
	v393 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
	if v390^int64(7218411018243183113)|(v393^int64(6401)) == int64(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v467 = int32(4)
	v468 = int32(25)
	v469 = int32(258)
	v470 = int32(8802198)
	goto L85
L100:
	;
	goto L101
L101:
	;
	v404 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
	v407 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
	if v404^int64(7218411018243183113)|(v407^int64(769)) == int64(0) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v467 = int32(15)
	v468 = int32(460)
	v469 = int32(20)
	v470 = int32(8801132)
	goto L85
L103:
	;
	goto L104
L104:
	;
	v418 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
	v421 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
	if v418^int64(7218411018243183113)|(v421^int64(1281)) == int64(0) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v467 = int32(16)
	v468 = int32(462)
	v469 = int32(19)
	v470 = int32(8801520)
	goto L85
L106:
	;
	goto L107
L107:
	;
	v432 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
	v435 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
	if v432^int64(7218411018243183113)|(v435^int64(1)) != int64(0) {
		goto L83
	} else {
		goto L108
	}
L108:
	;
	F_wolfSSL_X509_NAME_free(m, v56)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L13
	} else {
		goto L109
	}
L109:
	;
	v612 = int32(-140)
	goto L8
L110:
	;
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 10, 1))))
	v458 = v456 | int32(512)
	switch v456 - int32(2) {
	case 0:
		goto L111
	case 1:
		v467 = int32(15)
		v468 = int32(12)
		v469 = v458
		v470 = int32(8802182)
		goto L85
	default:
		goto L83
	}
L111:
	;
	v467 = int32(16)
	v468 = int32(13)
	v469 = v458
	v470 = int32(8801780)
	goto L85
L112:
	;
	if base.Ui32(int32(360)-v298) <= base.Ui32(v473+v467) {
		v522 = v468
		v523 = v298
		goto L84
	} else {
		goto L121
	}
L113:
	;
	v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 125, 1))))
	if v469 == int32(3) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v477)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v473
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v474
	goto L112
L115:
	;
	goto L116
L116:
	;
	if base.Ui32(v469) <= base.Ui32(int32(18)) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v486 = v469 * int32(24)
	v488 = v486 + int32(18534464)
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486+int32(18534400))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v491)), 0, 4))) = v474
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488-int32(60))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v496)), 0, 4))) = v473
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488-int32(56))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v501)), 0, 1))) = uint8(v477)
	goto L112
L118:
	;
	goto L119
L119:
	;
	if v469 != int32(256) {
		goto L112
	} else {
		goto L120
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4))) = v473
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 4))) = v474
	goto L112
L121:
	;
	if v467 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	base.MemoryCopy(m, l1+v298, v470, v467)
	goto L124
L123:
	;
	goto L124
L124:
	;
	v516 = v467 + v298
	if v473 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	base.MemoryCopy(m, l1+v516, v474, v473)
	goto L127
L126:
	;
	goto L127
L127:
	;
	v522 = v468
	v523 = v473 + v516
	goto L84
L128:
	;
	v533 = int32(0)
	goto L130
L129:
	;
	v533 = int32(-140)
	goto L130
L130:
	;
	if v522 == int32(0) {
		v565 = v523
		v572 = v533
		goto L82
	} else {
		goto L131
	}
L131:
	;
	v537 = int32(19)
	v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 125, 1))))
	if v539 == v537 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v542 = v537
	goto L134
L133:
	;
	v542 = int32(4096)
	goto L134
L134:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 108, 4)))
	v544 = int32(-1)
	v546 = F_wolfSSL_X509_NAME_add_entry_by_NID(m, v56, v522, v542, v543, v532, v544, v544)
	mBase = m.M
	v547 = m.ExcPending
	if v547 != 0 {
		goto L13
	} else {
		goto L135
	}
L135:
	;
	if v546 != int32(1) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v550 = int32(-140)
	goto L138
L137:
	;
	v550 = v533
	goto L138
L138:
	;
	v565 = v523
	v572 = v550
	goto L82
L139:
	;
	v561 = int32(0)
	goto L141
L140:
	;
	v561 = int32(-140)
	goto L141
L141:
	;
	v565 = v298
	v572 = v561
	goto L82
L142:
	;
	goto L77
L143:
	;
	F_wolfSSL_X509_NAME_free(m, v56)
	mBase = m.M
	v581 = m.ExcPending
	if v581 != 0 {
		goto L13
	} else {
		goto L144
	}
L144:
	;
	v612 = v572
	goto L8
L145:
	;
	v612 = int32(0)
	goto L8
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1236, 4))) = v56
	goto L145
L147:
	;
	goto L148
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = v56
	goto L145
}
func F_ParseCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	v5 = F_ParseCertRelative(m, l0, l1, l2, l3, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 < int32(0) {
			return v5
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			if int32(0) < v11 {
				v16 = F_wolfSSL_Malloc(m, v11+int32(1))
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					if v16 == int32(0) {
						return int32(-125)
					} else {
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
						if v22 != 0 {
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
							base.MemoryCopy(m, v16, v23, v22)
						} else {
						}
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
						v27 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v25)), 0, 1))) = uint8(v27)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v16
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4))) = v30 | int32(1)
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						switch v36 - int32(2025223203) {
						case 0, 5:
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v39 == int32(0) {
								return v5
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v42 == int32(0) {
									return v5
								} else {
									v45 = F_wolfSSL_Malloc(m, v42)
									mBase = m.M
									v46 = m.ExcPending
									if v46 != 0 {
										return int32(0)
									} else {
										if v45 == int32(0) {
											return int32(-125)
										} else {
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if v51 != 0 {
												v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												base.MemoryCopy(m, v45, v52, v51)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v45
											return v5
										}
									}
								}
							}
						default:
							return v5
						}
					}
				}
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				switch v36 - int32(2025223203) {
				case 0, 5:
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v39 == int32(0) {
						return v5
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v42 == int32(0) {
							return v5
						} else {
							v45 = F_wolfSSL_Malloc(m, v42)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return int32(0)
							} else {
								if v45 == int32(0) {
									return int32(-125)
								} else {
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v51 != 0 {
										v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										base.MemoryCopy(m, v45, v52, v51)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v45
									return v5
								}
							}
						}
					}
				default:
					return v5
				}
			}
		}
	}
}
