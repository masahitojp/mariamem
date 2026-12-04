package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_MakeSigner(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_Malloc(m, int32(124))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			base.MemoryFill(m, v3, int32(0), int32(124))
		} else {
		}
		return v3
	}
}
func F_MakeTLSv1_4(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(1027)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v2)
	return
}
func F___math_xflow(m *base.Module, l0 int32, l1 float64) float64 {
	var v4 float64
	_ = v4
	if l0 != 0 {
		v4 = base.F64_neg(l1)
	} else {
		v4 = l1
	}
	return base.F64_mul(l1, v4)
}
func F_match_ref(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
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
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v221 int32
	_ = v221
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v259 int32
	_ = v259
	var v275 int32
	_ = v275
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v340 int32
	_ = v340
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v378 int32
	_ = v378
	var v394 int32
	_ = v394
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v440 int32
	_ = v440
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v476 int32
	_ = v476
	var v484 int32
	_ = v484
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v537 int32
	_ = v537
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v571 int32
	_ = v571
	var v581 int32
	_ = v581
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v610 int32
	_ = v610
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 4)))
	if base.Ui32(l0) < base.Ui32(v15) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v640
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v636
	v640 = int32(0)
	goto L1
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
	v32 = v31 + v20
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(80))), 0, 4)))
	v36 = v35 - v20
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4)))
	if l1 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	v19 = l3 + l0<<(uint(int32(2))%32)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 4)))
	if v20 != int32(-1) {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 137, 1))))
	if v26&int32(2) != 0 {
		v636 = int32(0)
		goto L2
	} else {
		goto L8
	}
L7:
	;
	goto L6
L8:
	;
	return int32(-1)
L9:
	;
	v636 = v610 - v37
	goto L2
L10:
	;
	if base.Ui32(v35) <= base.Ui32(v20) {
		v610 = v37
		goto L9
	} else {
		goto L45
	}
L11:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 136, 4)))
	if v38&int32(655360) != 0 {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 68, 2))))
	if v78 != 0 {
		goto L23
	} else {
		goto L24
	}
L14:
	;
	if v36 == int32(0) {
		v610 = v37
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 92, 4)))
	v47 = v32
	v49 = v20 - v35
	v53 = v37
	goto L16
L16:
	;
	if base.Ui32(v45) <= base.Ui32(v53) {
		v640 = int32(1)
		goto L1
	} else {
		goto L18
	}
L17:
	;
	v610 = v37 + v36
	goto L9
L18:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 48, 4)))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v63)), 0, 1))))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v66)), 0, 1))))
	if v65 != v68 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return int32(-1)
L20:
	;
	goto L21
L21:
	;
	v72 = int32(1)
	v77 = v49 + v72
	if v77 != 0 {
		v47 = v47 + v72
		v49 = v77
		v53 = v53 + v72
		goto L16
	} else {
		goto L22
	}
L22:
	;
	goto L17
L23:
	;
	if v36 == int32(0) {
		v610 = v37
		goto L9
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v111 = int32(-1)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 92, 4)))
	if base.Ui32(v112-v37) < base.Ui32(v36) {
		v640 = v111
		goto L1
	} else {
		goto L34
	}
L26:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 92, 4)))
	v85 = v32
	v89 = v37
	v91 = v20 - v35
	goto L27
L27:
	;
	if base.Ui32(v83) <= base.Ui32(v89) {
		v640 = int32(1)
		goto L1
	} else {
		goto L29
	}
L28:
	;
	v610 = v37 + v36
	goto L9
L29:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	if v100 != v101 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	return int32(-1)
L31:
	;
	goto L32
L32:
	;
	v105 = int32(1)
	v110 = v91 + v105
	if v110 != 0 {
		v85 = v85 + v105
		v89 = v89 + v105
		v91 = v110
		goto L27
	} else {
		goto L33
	}
L33:
	;
	goto L28
L34:
	;
	v115 = int32(0)
	if v36 == v115 {
		v139 = v115
		goto L36
	} else {
		goto L37
	}
L35:
	;
	if v139 != 0 {
		v640 = v111
		goto L1
	} else {
		goto L44
	}
L36:
	;
	goto L35
L37:
	;
	v120 = v32
	v121 = v37
	v122 = v36
	goto L38
L38:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	if v126 == v127 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v139 = v126 - v127
	goto L36
L40:
	;
	v129 = int32(1)
	v134 = v122 - v129
	if v134 != 0 {
		v120 = v120 + v129
		v121 = v121 + v129
		v122 = v134
		goto L38
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	v139 = v115
	goto L36
L44:
	;
	v610 = v37 + v36
	goto L9
L45:
	;
	v145 = l2 & int32(3)
	v146 = int32(1)
	v147 = l2 & v146
	v148 = v31 + v35
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 92, 4)))
	if v38&int32(524288) != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v153 = v32
	v156 = v37
	goto L49
L47:
	;
	goto L48
L48:
	;
	v508 = v32
	v511 = v37
	goto L112
L49:
	;
	if base.Ui32(v149) <= base.Ui32(v156) {
		v640 = v146
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v169 = v156 + int32(1)
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	if base.Ui32(v170) < base.Ui32(int32(192)) {
		v282 = v170
		v286 = v169
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v288 = v153 + int32(1)
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	if base.Ui32(v289) < base.Ui32(int32(192)) {
		v401 = v289
		v405 = v288
		goto L66
	} else {
		goto L67
	}
L53:
	;
	if v170&int32(32) == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 1, 1))))
	v282 = v170<<(uint(int32(6))%32)&int32(1984) | v181&int32(63)
	v286 = v156 + int32(2)
	goto L52
L55:
	;
	goto L56
L56:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))))
	v189 = v187 & int32(63)
	if v170&int32(16) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 2, 1))))
	v282 = v194&int32(63) | (v170<<(uint(int32(12))%32)&int32(61440) | v189<<(uint(int32(6))%32))
	v286 = v156 + int32(3)
	goto L52
L58:
	;
	goto L59
L59:
	;
	if v170&int32(8) == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 3, 1))))
	v212 = int32(63)
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 2, 1))))
	v282 = v211&v212 | (v170<<(uint(int32(18))%32)&int32(1835008) | v189<<(uint(int32(12))%32) | v221&v212<<(uint(int32(6))%32))
	v286 = v156 + int32(4)
	goto L52
L61:
	;
	goto L62
L62:
	;
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 1))))
	v231 = int32(63)
	v232 = v230 & v231
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 3, 1))))
	v235 = v233 & v231
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 2, 1))))
	v238 = v236 & v231
	if v170&int32(4) == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v282 = v170<<(uint(int32(24))%32)&int32(50331648) | v189<<(uint(int32(18))%32) | v238<<(uint(int32(12))%32) | v235<<(uint(int32(6))%32) | v232
	v286 = v156 + int32(5)
	goto L52
L64:
	;
	goto L65
L65:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 5, 1))))
	v275 = int32(6)
	v282 = v259&int32(63) | (v170<<(uint(int32(30))%32)&int32(1073741824) | v189<<(uint(int32(24))%32) | v238<<(uint(int32(18))%32) | v235<<(uint(int32(12))%32) | v232<<(uint(v275)%32))
	v286 = v156 + v275
	goto L52
L66:
	;
	if v145 != int32(2) {
		goto L81
	} else {
		goto L82
	}
L67:
	;
	if v289&int32(32) == int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 1, 1))))
	v401 = v289<<(uint(int32(6))%32)&int32(1984) | v300&int32(63)
	v405 = v153 + int32(2)
	goto L66
L69:
	;
	goto L70
L70:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
	v308 = v306 & int32(63)
	if v289&int32(16) == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 2, 1))))
	v401 = v313&int32(63) | (v289<<(uint(int32(12))%32)&int32(61440) | v308<<(uint(int32(6))%32))
	v405 = v153 + int32(3)
	goto L66
L72:
	;
	goto L73
L73:
	;
	if v289&int32(8) == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 3, 1))))
	v331 = int32(63)
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 2, 1))))
	v401 = v330&v331 | (v289<<(uint(int32(18))%32)&int32(1835008) | v308<<(uint(int32(12))%32) | v340&v331<<(uint(int32(6))%32))
	v405 = v153 + int32(4)
	goto L66
L75:
	;
	goto L76
L76:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 1))))
	v350 = int32(63)
	v351 = v349 & v350
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 3, 1))))
	v354 = v352 & v350
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 2, 1))))
	v357 = v355 & v350
	if v289&int32(4) == int32(0) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v401 = v289<<(uint(int32(24))%32)&int32(50331648) | v308<<(uint(int32(18))%32) | v357<<(uint(int32(12))%32) | v354<<(uint(int32(6))%32) | v351
	v405 = v153 + int32(5)
	goto L66
L78:
	;
	goto L79
L79:
	;
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 5, 1))))
	v394 = int32(6)
	v401 = v378&int32(63) | (v289<<(uint(int32(30))%32)&int32(1073741824) | v308<<(uint(int32(24))%32) | v357<<(uint(int32(18))%32) | v354<<(uint(int32(12))%32) | v351<<(uint(v394)%32))
	v405 = v153 + v394
	goto L66
L80:
	;
	if base.Ui32(v405) < base.Ui32(v148) {
		v153 = v405
		v156 = v286
		goto L49
	} else {
		goto L111
	}
L81:
	;
	if v282 == v401 {
		goto L80
	} else {
		goto L100
	}
L82:
	;
	if base.Ui32(v401-int32(304)) < base.Ui32(int32(2)) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	if v282 == int32(73) {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	if v401 == int32(105) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	if v401 != int32(73) {
		goto L81
	} else {
		goto L86
	}
L86:
	;
	goto L83
L87:
	;
	v420 = int32(305)
	goto L89
L88:
	;
	v420 = v282
	goto L89
L89:
	;
	if v282 == int32(304) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v423 = int32(105)
	goto L92
L91:
	;
	v423 = v420
	goto L92
L92:
	;
	if v401 == int32(73) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v428 = int32(305)
	goto L95
L94:
	;
	v428 = v401
	goto L95
L95:
	;
	if v401 == int32(304) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v431 = int32(105)
	goto L98
L97:
	;
	v431 = v428
	goto L98
L98:
	;
	if v423 == v431 {
		goto L80
	} else {
		goto L99
	}
L99:
	;
	return int32(-1)
L100:
	;
	v440 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v401)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
	v450 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440<<(uint(int32(8))%32)+int32(16123664)+v401&int32(127)<<(uint(int32(1))%32))), 0, 2))))
	v454 = v450*int32(12) + int32(16087488)
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 4, 4)))
	if v282 == v455+v401 {
		goto L80
	} else {
		goto L101
	}
L101:
	;
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 3, 1))))
	v462 = v458<<(uint(int32(2))%32) + int32(16082896)
	if v147 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v476 = v462
	goto L105
L103:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v465) {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	return int32(-1)
L105:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4)))
	if base.Ui32(v282) < base.Ui32(v484) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	goto L80
L107:
	;
	return int32(-1)
L108:
	;
	goto L109
L109:
	;
	if v484 != v282 {
		v476 = v476 + int32(4)
		goto L105
	} else {
		goto L110
	}
L110:
	;
	goto L106
L111:
	;
	v610 = v286
	goto L9
L112:
	;
	if base.Ui32(v149) <= base.Ui32(v511) {
		v640 = v146
		goto L1
	} else {
		goto L114
	}
L113:
	;
	v610 = v603
	goto L9
L114:
	;
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 1))))
	v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 1))))
	if v145 != int32(2) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v602 = int32(1)
	v603 = v511 + v602
	v605 = v508 + v602
	if base.Ui32(v605) < base.Ui32(v148) {
		v508 = v605
		v511 = v603
		goto L112
	} else {
		goto L131
	}
L116:
	;
	if v523 == v524 {
		goto L115
	} else {
		goto L120
	}
L117:
	;
	if v523|int32(32) != int32(105) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	if v523 == v524 {
		goto L115
	} else {
		goto L119
	}
L119:
	;
	return int32(-1)
L120:
	;
	v537 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v523)>>(uint(int32(6))%32))&int32(2))), 16106256, 2))))
	v547 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537<<(uint(int32(8))%32)+int32(16123664)+v523&int32(127)<<(uint(int32(1))%32))), 0, 2))))
	v551 = v547*int32(12) + int32(16087488)
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 4, 4)))
	if v552+v523 == v524 {
		goto L115
	} else {
		goto L121
	}
L121:
	;
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 3, 1))))
	v559 = v555<<(uint(int32(2))%32) + int32(16082896)
	if v147 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v571 = v559
	goto L125
L123:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v562) {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	return int32(-1)
L125:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 0, 4)))
	if base.Ui32(v524) < base.Ui32(v581) {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	goto L115
L127:
	;
	return int32(-1)
L128:
	;
	goto L129
L129:
	;
	if v581 != v524 {
		v571 = v571 + int32(4)
		goto L125
	} else {
		goto L130
	}
L130:
	;
	goto L126
L131:
	;
	goto L113
}
func F_max_decimal(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v182 int32
	_ = v182
	v4 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v4)
	v11 = l0 - l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v15 = v11 & int32(65535)
	if v15 == v4 {
		v94 = v13
	} else {
		v18 = int32(9)
		v19 = base.I32_div_u_s(v15, v18)
		v22 = v11 - v19*v18
		if v22&int32(65535) != 0 {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v29 - int32(1)
			v35 = v13 + int32(4)
		} else {
			v35 = v13
		}
		if base.Ui32(v11&int32(65535)) < base.Ui32(int32(9)) {
			v94 = v35
		} else {
			v41 = v19 - int32(1)
			if base.Ui32(v41) < base.Ui32(int32(3)) {
				v70 = v35
				v74 = v19
				v78 = v70
				v82 = v74
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = int32(999999999)
					v89 = v78 + int32(4)
					v91 = v82 - int32(1)
					if v91&int32(65535) != 0 {
						v78 = v89
						v82 = v91
						continue
					} else {
						break
					}
					break
				}
				v94 = v89
			} else {
				v47 = v41&int32(65535) + int32(1)
				v49 = v47 & int32(131068)
				v53 = v35 + v49<<(uint(int32(2))%32)
				v57 = v35
				v59 = v49
				for {
					v62, v62__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
					base.Simd_p_v128_store(m, v57, int32(0), v62, v62__h)
					v68 = v59 - int32(4)
					if v68 != 0 {
						v57 = v57 + int32(16)
						v59 = v68
						continue
					} else {
						break
					}
					break
				}
				if v49 == v47 {
					v94 = v53
				} else {
					v70 = v53
					v74 = v19 - v49
					v78 = v70
					v82 = v74
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = int32(999999999)
						v89 = v78 + int32(4)
						v91 = v82 - int32(1)
						if v91&int32(65535) != 0 {
							v78 = v89
							v82 = v91
							continue
						} else {
							break
						}
						break
					}
					v94 = v89
				}
			}
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = l1
	if l1 == int32(0) {
	} else {
		v105 = int32(9)
		v106 = base.I32_div_u_s(l1, v105)
		v111 = (l1 - v106*v105) & int32(65535)
		if base.Ui32(l1) < base.Ui32(v105) {
			v171 = v94
		} else {
			v115 = v106 - int32(1)
			if base.Ui32(v115) < base.Ui32(int32(3)) {
				v147 = v94
				v148 = v106
				v155 = v147
				v156 = v148
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(999999999)
					v163 = v155 + int32(4)
					v165 = v156 - int32(1)
					if v165&int32(65535) != 0 {
						v155 = v163
						v156 = v165
						continue
					} else {
						break
					}
					break
				}
				v171 = v163
			} else {
				v121 = v115&int32(65535) + int32(1)
				v123 = v121 & int32(131068)
				v127 = v94 + v123<<(uint(int32(2))%32)
				v128 = v94
				v133 = v123
				for {
					v136, v136__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
					base.Simd_p_v128_store(m, v128, int32(0), v136, v136__h)
					v142 = v133 - int32(4)
					if v142 != 0 {
						v128 = v128 + int32(16)
						v133 = v142
						continue
					} else {
						break
					}
					break
				}
				if v123 == v121 {
					v171 = v127
				} else {
					v147 = v127
					v148 = v106 - v123
					v155 = v147
					v156 = v148
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(999999999)
						v163 = v155 + int32(4)
						v165 = v156 - int32(1)
						if v165&int32(65535) != 0 {
							v155 = v163
							v156 = v165
							continue
						} else {
							break
						}
						break
					}
					v171 = v163
				}
			}
		}
		if v111 == int32(0) {
		} else {
			v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111<<(uint(int32(2))%32)+int32(16037196))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v182
		}
	}
	return
}
func F_mem_root_dynamic_array_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v6 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = int32(3200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0
	if l4 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4))) = int32(256)
		v22 = l3 << (uint(int32(5)) % 32)
		if v22 == int32(0) {
			return
		} else {
			base.MemoryFill(m, l4, int32(0), v22)
			return
		}
	} else {
		v29 = F_alloc_root(m, l0, l3<<(uint(int32(5))%32))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v29
			if v29 != 0 {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
				v36 = v32
				v37 = v29
			} else {
				v33 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v33
				v36 = v6
				v37 = v33
			}
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
			v39 = v36 * v38
			if v39 == int32(0) {
			} else {
				base.MemoryFill(m, v37, int32(0), v39)
			}
			return
		}
	}
}
func F_memdup_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_alloc_root(m, l0, l2)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if l2 == int32(0) {
		} else {
			if v4 == int32(0) {
			} else {
				if l2 == int32(0) {
				} else {
					base.MemoryCopy(m, v4, l1, l2)
				}
			}
		}
		return v4
	}
}
