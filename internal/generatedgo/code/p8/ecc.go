package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_EccSharedSecret(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if l1 == int32(0) {
		v15 = int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8268, 4))) = v9
		v15 = int32(0)
	}
	if v15 != 0 {
		v20 = v15
		return v20
	} else {
		v16 = F_wc_ecc_shared_secret(m, l1, l2, l5, l6)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v20 = v16
			return v20
		}
	}
}
func F_ecc_projective_add_point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v288 int32
	_ = v288
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v355 int32
	_ = v355
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v447 int32
	_ = v447
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v525 int32
	_ = v525
	var v539 int32
	_ = v539
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	v7 = int32(-170)
	if l0 == int32(0) {
		v566 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v566
L2:
	;
	if l1 == int32(0) {
		v566 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v566 = v7
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l4 == int32(0) {
		v566 = v7
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v16 = int32(-217)
	if l0 == l4 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v104 != int32(-1) {
		v566 = v16
		goto L1
	} else {
		goto L32
	}
L7:
	;
	v104 = int32(0)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v24 = int32(-1)
	if l0 == int32(0) {
		v93 = v24
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v104 = v93
	goto L6
L11:
	;
	if l4 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v104 = int32(1)
	goto L6
L13:
	;
	goto L14
L14:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))))
	if base.Ui32(v31) < base.Ui32(v30) {
		v93 = v24
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v33 = int32(1)
	if base.Ui32(v30) < base.Ui32(v31) {
		v93 = v33
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if base.Ui32(v36) < base.Ui32(v35) {
		v81 = v33
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if v30 == int32(1) {
		goto L29
	} else {
		goto L30
	}
L18:
	;
	if base.Ui32(v35) < base.Ui32(v36) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v81 = int32(-1)
	goto L17
L20:
	;
	v39 = int32(0)
	if v35 == v39 {
		v81 = v39
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v47 = v35<<(uint(int32(2))%32) + int32(4)
	v50 = l0 + v47
	v51 = l4 + v47
	v56 = v35 + int32(1)
	goto L22
L22:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if base.Ui32(v58) < base.Ui32(v57) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v81 = v39
	goto L17
L24:
	;
	v81 = int32(1)
	goto L17
L25:
	;
	goto L26
L26:
	;
	if base.Ui32(v57) < base.Ui32(v58) {
		goto L19
	} else {
		goto L27
	}
L27:
	;
	v62 = int32(4)
	v67 = v56 - int32(1)
	if int32(2) <= v67 {
		v50 = v50 - v62
		v51 = v51 - v62
		v56 = v67
		goto L22
	} else {
		goto L28
	}
L28:
	;
	goto L23
L29:
	;
	v89 = int32(0) - v81
	goto L31
L30:
	;
	v89 = v81
	goto L31
L31:
	;
	v93 = v89
	goto L10
L32:
	;
	v108 = l0 + int32(2060)
	if v108 == l4 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v196 != int32(-1) {
		v566 = v16
		goto L1
	} else {
		goto L59
	}
L34:
	;
	v196 = int32(0)
	goto L33
L35:
	;
	goto L36
L36:
	;
	v116 = int32(-1)
	if v108 == int32(0) {
		v185 = v116
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v196 = v185
	goto L33
L38:
	;
	if l4 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v196 = int32(1)
	goto L33
L40:
	;
	goto L41
L41:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 1))))
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))))
	if base.Ui32(v123) < base.Ui32(v122) {
		v185 = v116
		goto L37
	} else {
		goto L42
	}
L42:
	;
	v125 = int32(1)
	if base.Ui32(v122) < base.Ui32(v123) {
		v185 = v125
		goto L37
	} else {
		goto L43
	}
L43:
	;
	v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 2))))
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if base.Ui32(v128) < base.Ui32(v127) {
		v173 = v125
		goto L44
	} else {
		goto L45
	}
L44:
	;
	if v122 == int32(1) {
		goto L56
	} else {
		goto L57
	}
L45:
	;
	if base.Ui32(v127) < base.Ui32(v128) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v173 = int32(-1)
	goto L44
L47:
	;
	v131 = int32(0)
	if v127 == v131 {
		v173 = v131
		goto L44
	} else {
		goto L48
	}
L48:
	;
	v139 = v127<<(uint(int32(2))%32) + int32(4)
	v142 = v108 + v139
	v143 = l4 + v139
	v148 = v127 + int32(1)
	goto L49
L49:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	if base.Ui32(v150) < base.Ui32(v149) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v173 = v131
	goto L44
L51:
	;
	v173 = int32(1)
	goto L44
L52:
	;
	goto L53
L53:
	;
	if base.Ui32(v149) < base.Ui32(v150) {
		goto L46
	} else {
		goto L54
	}
L54:
	;
	v154 = int32(4)
	v159 = v148 - int32(1)
	if int32(2) <= v159 {
		v142 = v142 - v154
		v143 = v143 - v154
		v148 = v159
		goto L49
	} else {
		goto L55
	}
L55:
	;
	goto L50
L56:
	;
	v181 = int32(0) - v173
	goto L58
L57:
	;
	v181 = v173
	goto L58
L58:
	;
	v185 = v181
	goto L37
L59:
	;
	v200 = l0 + int32(4120)
	if v200 == l4 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	if v288 != int32(-1) {
		v566 = v16
		goto L1
	} else {
		goto L86
	}
L61:
	;
	v288 = int32(0)
	goto L60
L62:
	;
	goto L63
L63:
	;
	v208 = int32(-1)
	if v200 == int32(0) {
		v277 = v208
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v288 = v277
	goto L60
L65:
	;
	if l4 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v288 = int32(1)
	goto L60
L67:
	;
	goto L68
L68:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 1))))
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))))
	if base.Ui32(v215) < base.Ui32(v214) {
		v277 = v208
		goto L64
	} else {
		goto L69
	}
L69:
	;
	v217 = int32(1)
	if base.Ui32(v214) < base.Ui32(v215) {
		v277 = v217
		goto L64
	} else {
		goto L70
	}
L70:
	;
	v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 2))))
	v220 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if base.Ui32(v220) < base.Ui32(v219) {
		v265 = v217
		goto L71
	} else {
		goto L72
	}
L71:
	;
	if v214 == int32(1) {
		goto L83
	} else {
		goto L84
	}
L72:
	;
	if base.Ui32(v219) < base.Ui32(v220) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v265 = int32(-1)
	goto L71
L74:
	;
	v223 = int32(0)
	if v219 == v223 {
		v265 = v223
		goto L71
	} else {
		goto L75
	}
L75:
	;
	v231 = v219<<(uint(int32(2))%32) + int32(4)
	v234 = v200 + v231
	v235 = l4 + v231
	v240 = v219 + int32(1)
	goto L76
L76:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	if base.Ui32(v242) < base.Ui32(v241) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v265 = v223
	goto L71
L78:
	;
	v265 = int32(1)
	goto L71
L79:
	;
	goto L80
L80:
	;
	if base.Ui32(v241) < base.Ui32(v242) {
		goto L73
	} else {
		goto L81
	}
L81:
	;
	v246 = int32(4)
	v251 = v240 - int32(1)
	if int32(2) <= v251 {
		v234 = v234 - v246
		v235 = v235 - v246
		v240 = v251
		goto L76
	} else {
		goto L82
	}
L82:
	;
	goto L77
L83:
	;
	v273 = int32(0) - v265
	goto L85
L84:
	;
	v273 = v265
	goto L85
L85:
	;
	v277 = v273
	goto L64
L86:
	;
	if l1 == l4 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	if v378 != int32(-1) {
		v566 = v16
		goto L1
	} else {
		goto L113
	}
L88:
	;
	v378 = int32(0)
	goto L87
L89:
	;
	goto L90
L90:
	;
	v298 = int32(-1)
	if l1 == int32(0) {
		v367 = v298
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v378 = v367
	goto L87
L92:
	;
	if l4 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v378 = int32(1)
	goto L87
L94:
	;
	goto L95
L95:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))))
	if base.Ui32(v305) < base.Ui32(v304) {
		v367 = v298
		goto L91
	} else {
		goto L96
	}
L96:
	;
	v307 = int32(1)
	if base.Ui32(v304) < base.Ui32(v305) {
		v367 = v307
		goto L91
	} else {
		goto L97
	}
L97:
	;
	v309 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if base.Ui32(v310) < base.Ui32(v309) {
		v355 = v307
		goto L98
	} else {
		goto L99
	}
L98:
	;
	if v304 == int32(1) {
		goto L110
	} else {
		goto L111
	}
L99:
	;
	if base.Ui32(v309) < base.Ui32(v310) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v355 = int32(-1)
	goto L98
L101:
	;
	v313 = int32(0)
	if v309 == v313 {
		v355 = v313
		goto L98
	} else {
		goto L102
	}
L102:
	;
	v321 = v309<<(uint(int32(2))%32) + int32(4)
	v324 = l1 + v321
	v325 = l4 + v321
	v330 = v309 + int32(1)
	goto L103
L103:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	if base.Ui32(v332) < base.Ui32(v331) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v355 = v313
	goto L98
L105:
	;
	v355 = int32(1)
	goto L98
L106:
	;
	goto L107
L107:
	;
	if base.Ui32(v331) < base.Ui32(v332) {
		goto L100
	} else {
		goto L108
	}
L108:
	;
	v336 = int32(4)
	v341 = v330 - int32(1)
	if int32(2) <= v341 {
		v324 = v324 - v336
		v325 = v325 - v336
		v330 = v341
		goto L103
	} else {
		goto L109
	}
L109:
	;
	goto L104
L110:
	;
	v363 = int32(0) - v355
	goto L112
L111:
	;
	v363 = v355
	goto L112
L112:
	;
	v367 = v363
	goto L91
L113:
	;
	v382 = l1 + int32(2060)
	if v382 == l4 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	if v470 != int32(-1) {
		v566 = v16
		goto L1
	} else {
		goto L140
	}
L115:
	;
	v470 = int32(0)
	goto L114
L116:
	;
	goto L117
L117:
	;
	v390 = int32(-1)
	if v382 == int32(0) {
		v459 = v390
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v470 = v459
	goto L114
L119:
	;
	if l4 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v470 = int32(1)
	goto L114
L121:
	;
	goto L122
L122:
	;
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 4, 1))))
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))))
	if base.Ui32(v397) < base.Ui32(v396) {
		v459 = v390
		goto L118
	} else {
		goto L123
	}
L123:
	;
	v399 = int32(1)
	if base.Ui32(v396) < base.Ui32(v397) {
		v459 = v399
		goto L118
	} else {
		goto L124
	}
L124:
	;
	v401 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 2))))
	v402 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if base.Ui32(v402) < base.Ui32(v401) {
		v447 = v399
		goto L125
	} else {
		goto L126
	}
L125:
	;
	if v396 == int32(1) {
		goto L137
	} else {
		goto L138
	}
L126:
	;
	if base.Ui32(v401) < base.Ui32(v402) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v447 = int32(-1)
	goto L125
L128:
	;
	v405 = int32(0)
	if v401 == v405 {
		v447 = v405
		goto L125
	} else {
		goto L129
	}
L129:
	;
	v413 = v401<<(uint(int32(2))%32) + int32(4)
	v416 = v382 + v413
	v417 = l4 + v413
	v422 = v401 + int32(1)
	goto L130
L130:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
	if base.Ui32(v424) < base.Ui32(v423) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	v447 = v405
	goto L125
L132:
	;
	v447 = int32(1)
	goto L125
L133:
	;
	goto L134
L134:
	;
	if base.Ui32(v423) < base.Ui32(v424) {
		goto L127
	} else {
		goto L135
	}
L135:
	;
	v428 = int32(4)
	v433 = v422 - int32(1)
	if int32(2) <= v433 {
		v416 = v416 - v428
		v417 = v417 - v428
		v422 = v433
		goto L130
	} else {
		goto L136
	}
L136:
	;
	goto L131
L137:
	;
	v455 = int32(0) - v447
	goto L139
L138:
	;
	v455 = v447
	goto L139
L139:
	;
	v459 = v455
	goto L118
L140:
	;
	v474 = l1 + int32(4120)
	if v474 == l4 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	if v562 != int32(-1) {
		v566 = v16
		goto L1
	} else {
		goto L167
	}
L142:
	;
	v562 = int32(0)
	goto L141
L143:
	;
	goto L144
L144:
	;
	v482 = int32(-1)
	if v474 == int32(0) {
		v551 = v482
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v562 = v551
	goto L141
L146:
	;
	if l4 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v562 = int32(1)
	goto L141
L148:
	;
	goto L149
L149:
	;
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 4, 1))))
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))))
	if base.Ui32(v489) < base.Ui32(v488) {
		v551 = v482
		goto L145
	} else {
		goto L150
	}
L150:
	;
	v491 = int32(1)
	if base.Ui32(v488) < base.Ui32(v489) {
		v551 = v491
		goto L145
	} else {
		goto L151
	}
L151:
	;
	v493 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 2))))
	v494 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if base.Ui32(v494) < base.Ui32(v493) {
		v539 = v491
		goto L152
	} else {
		goto L153
	}
L152:
	;
	if v488 == int32(1) {
		goto L164
	} else {
		goto L165
	}
L153:
	;
	if base.Ui32(v493) < base.Ui32(v494) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v539 = int32(-1)
	goto L152
L155:
	;
	v497 = int32(0)
	if v493 == v497 {
		v539 = v497
		goto L152
	} else {
		goto L156
	}
L156:
	;
	v505 = v493<<(uint(int32(2))%32) + int32(4)
	v508 = v474 + v505
	v509 = l4 + v505
	v514 = v493 + int32(1)
	goto L157
L157:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 4)))
	if base.Ui32(v516) < base.Ui32(v515) {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	v539 = v497
	goto L152
L159:
	;
	v539 = int32(1)
	goto L152
L160:
	;
	goto L161
L161:
	;
	if base.Ui32(v515) < base.Ui32(v516) {
		goto L154
	} else {
		goto L162
	}
L162:
	;
	v520 = int32(4)
	v525 = v514 - int32(1)
	if int32(2) <= v525 {
		v508 = v508 - v520
		v509 = v509 - v520
		v514 = v525
		goto L157
	} else {
		goto L163
	}
L163:
	;
	goto L158
L164:
	;
	v547 = int32(0) - v539
	goto L166
L165:
	;
	v547 = v539
	goto L166
L166:
	;
	v551 = v547
	goto L145
L167:
	;
	v565 = F__ecc_projective_add_point(m, l0, l1, l2, l4, l5)
	mBase = m.M
	v566 = v565
	goto L1
}
