package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_MatchSuite(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v156 int32
	_ = v156
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v214 int32
	_ = v214
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v377 int32
	_ = v377
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v435 int32
	_ = v435
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v463 int32
	_ = v463
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v506 int32
	_ = v506
	var v526 int32
	_ = v526
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9, v9__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v7, v3, v9, v9__h)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v19 == v3 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v7 + int32(16)
	return v586
L2:
	;
	if v170 != 0 {
		v586 = v170
		goto L1
	} else {
		goto L40
	}
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v24 = v23
	goto L5
L4:
	;
	v24 = v19
	goto L5
L5:
	;
	v25 = int32(-328)
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v26 == int32(0) {
		v156 = v25
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v170 = v156
	goto L2
L7:
	;
	if v26&int32(1) != 0 {
		v156 = v25
		goto L6
	} else {
		goto L8
	}
L8:
	;
	if v24 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v170 = int32(-371)
	goto L2
L10:
	;
	goto L11
L11:
	;
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 810, 1))))
	if v35&int32(8) != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v100 = v26
	v103 = v3
	v104 = int32(1)
	goto L30
L13:
	;
	if v34 != 0 {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if v34 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v170 = int32(-501)
	goto L2
L17:
	;
	v170 = int32(-501)
	goto L2
L18:
	;
	goto L19
L19:
	;
	v50 = v3
	v51 = int32(1)
	v52 = v34
	goto L20
L20:
	;
	if v51 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v156 = int32(-501)
	goto L6
L22:
	;
	v59 = int32(0)
	goto L25
L23:
	;
	v87 = int32(0)
	v88 = v52
	goto L24
L24:
	;
	v91 = v50 + int32(2)
	if base.Ui32(v91&int32(65535)) < base.Ui32(v88) {
		v50 = v91
		v51 = v87
		v52 = v88
		goto L20
	} else {
		goto L29
	}
L25:
	;
	v65 = int32(65535)
	v69 = F_CompareSuites(m, l0, v24, l1, v50&v65, v59&v65, v7, v12)
	mBase = m.M
	if v69 != int32(-501) {
		v156 = v69
		goto L6
	} else {
		goto L27
	}
L26:
	;
	v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))))
	v87 = v72
	v88 = v78
	goto L24
L27:
	;
	v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v74 = v59 + int32(2)
	if base.Ui32(v74&int32(65535)) < base.Ui32(v72) {
		v59 = v74
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	goto L21
L30:
	;
	if v104 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v156 = int32(-501)
	goto L6
L32:
	;
	v112 = int32(0)
	goto L35
L33:
	;
	v136 = v100
	v140 = int32(0)
	goto L34
L34:
	;
	v144 = v103 + int32(2)
	v145 = int32(65535)
	if base.Ui32(v144&v145) < base.Ui32(v136&v145) {
		v100 = v136
		v103 = v144
		v104 = v140
		goto L30
	} else {
		goto L39
	}
L35:
	;
	v118 = int32(65535)
	v122 = F_CompareSuites(m, l0, v24, l1, v112&v118, v103&v118, v7, v12)
	mBase = m.M
	if v122 != int32(-501) {
		v156 = v122
		goto L6
	} else {
		goto L37
	}
L36:
	;
	v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v136 = v131
	v140 = v125
	goto L34
L37:
	;
	v125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))))
	v127 = v112 + int32(2)
	if base.Ui32(v127&int32(65535)) < base.Ui32(v125) {
		v112 = v127
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	goto L31
L40:
	;
	v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 2))) = uint16(v171)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4))) = v173
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
	v187 = F_GetCipherSpec(m, v178&int32(3), v181, v182, l0+int32(498), l0+int32(800))
	mBase = m.M
	if v187 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v187 != 0 {
		v586 = v187
		goto L1
	} else {
		goto L48
	}
L42:
	;
	goto L41
L43:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v188 != int32(3) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if v191 == int32(0) {
		goto L42
	} else {
		goto L45
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v196 | int32(524288)
	if v191 == int32(1) {
		goto L42
	} else {
		goto L46
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v196 | int32(1572864)
	if base.Ui32(v191) < base.Ui32(int32(4)) {
		goto L42
	} else {
		goto L47
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v196 | int32(3670016)
	goto L42
L48:
	;
	v214 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	v236 = base.B2i32(v234 != int32(3))
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v240 = v236 | base.B2i32(base.Ui32(v237) < base.Ui32(int32(4)))
	if v240 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v558 != 0 {
		v586 = v558
		goto L1
	} else {
		goto L123
	}
L50:
	;
	v241 = int32(510)
	goto L52
L51:
	;
	v241 = int32(392)
	goto L52
L52:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v241)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v243)
	if v243 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v247)
	v558 = int32(0)
	goto L49
L54:
	;
	goto L55
L55:
	;
	v253 = v237 & int32(255)
	if v236|base.B2i32(base.Ui32(v253) < base.Ui32(int32(3))) != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v257 = int32(2)
	goto L58
L57:
	;
	v257 = int32(4)
	goto L58
L58:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v257)
	switch v214 {
	case 0:
		v526 = v214
		goto L59
	case 1:
		goto L60
	default:
		goto L61
	}
L59:
	;
	v558 = v526
	goto L49
L60:
	;
	v526 = int32(-501)
	goto L59
L61:
	;
	v259 = int32(3)
	v260 = base.B2i32(v234 == v259)
	v268 = v260 & base.B2i32(base.Ui32(v259) < base.Ui32(v253))
	v273 = int32(0)
	v277 = int32(-501)
	v278 = v243
	v283 = v257
	goto L62
L62:
	;
	v289 = l1 + int32(304) + v273
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 1, 1))))
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
	if v291 == int32(8) {
		goto L68
	} else {
		goto L69
	}
L63:
	;
	v526 = v500
	goto L59
L64:
	;
	if base.Ui32(v273+int32(3)) < base.Ui32(v214) {
		v273 = v273 + int32(2)
		v277 = v500
		v278 = v501
		v283 = v506
		goto L62
	} else {
		goto L122
	}
L65:
	;
	goto L91
L66:
	;
	v335 = v278 & int32(255)
	if v335 == int32(1) {
		goto L84
	} else {
		goto L85
	}
L67:
	;
	v325 = int32(9)
	v326 = int32(6)
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1028, 4)))
	if v327 != int32(2140104148) {
		v332 = v325
		v333 = v326
		goto L66
	} else {
		goto L81
	}
L68:
	;
	if v290&int32(255) == int32(7) {
		goto L67
	} else {
		goto L71
	}
L69:
	;
	v311 = v290
	v312 = v291
	goto L70
L70:
	;
	if base.Ui32(v312&int32(255)) < base.Ui32(v257) {
		v500 = v277
		v501 = v278
		v506 = v283
		goto L64
	} else {
		goto L78
	}
L71:
	;
	v305 = base.B2i32(base.Ui32((v290-int32(9))&int32(255)) < base.Ui32(int32(3)))
	if base.Ui32((v290-int32(9))&int32(255)) < base.Ui32(int32(3)) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v306 = v290 - int32(5)
	goto L74
L73:
	;
	v306 = v290
	goto L74
L74:
	;
	if base.Ui32((v290-int32(9))&int32(255)) < base.Ui32(int32(3)) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v309 = int32(10)
	goto L77
L76:
	;
	v309 = int32(8)
	goto L77
L77:
	;
	v311 = v309
	v312 = v306
	goto L70
L78:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1028, 4)))
	if v316 != int32(2140104148) {
		v332 = v311
		v333 = v312
		goto L66
	} else {
		goto L79
	}
L79:
	;
	v321 = int32(9)
	if v311&int32(255) != v321 {
		v500 = v277
		v501 = v278
		v506 = v283
		goto L64
	} else {
		goto L80
	}
L80:
	;
	v353 = v321
	v354 = v312
	v356 = int32(1)
	goto L65
L81:
	;
	v353 = v325
	v354 = v326
	v356 = int32(1)
	goto L65
L82:
	;
	v353 = v332
	v354 = v333
	v356 = int32(0)
	goto L65
L83:
	;
	if base.B2i32(v339 != int32(8))&v268 != 0 {
		v500 = v277
		v501 = v278
		v506 = v283
		goto L64
	} else {
		goto L89
	}
L84:
	;
	v339 = v332 & int32(255)
	if v268|base.B2i32(v339 == int32(8)) != 0 {
		goto L83
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	if v332&int32(255) == v335 {
		goto L82
	} else {
		goto L88
	}
L87:
	;
	goto L86
L88:
	;
	v500 = v277
	v501 = v278
	v506 = v283
	goto L64
L89:
	;
	goto L82
L90:
	;
	if v356 != 0 {
		goto L102
	} else {
		goto L103
	}
L91:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v359 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 116, 4)))
	if v363 == int32(0) {
		v500 = v277
		v501 = v278
		v506 = v283
		goto L64
	} else {
		goto L95
	}
L93:
	;
	v366 = v359
	goto L94
L94:
	;
	v367 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 2, 2))))
	if v367 == int32(0) {
		v500 = v277
		v501 = v278
		v506 = v283
		goto L64
	} else {
		goto L96
	}
L95:
	;
	v366 = v363
	goto L94
L96:
	;
	if v367 == int32(1) {
		v500 = v277
		v501 = v278
		v506 = v283
		goto L64
	} else {
		goto L97
	}
L97:
	;
	v377 = int32(304)
	goto L98
L98:
	;
	v394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377+v366)), 0, 2))))
	v395 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 2))))
	if v394 == v395 {
		goto L90
	} else {
		goto L100
	}
L99:
	;
	v500 = v277
	v501 = v278
	v506 = v283
	goto L64
L100:
	;
	if base.Ui32(v377-int32(301)) < base.Ui32(v367) {
		v377 = v377 + int32(2)
		goto L98
	} else {
		goto L101
	}
L101:
	;
	goto L99
L102:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v354)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v353)
	v558 = int32(0)
	goto L49
L103:
	;
	goto L104
L104:
	;
	if v240|base.B2i32(v353&int32(255) != int32(3)) == int32(0) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v435 = (v354 - int32(2)) & int32(255)
	if base.Ui32(int32(4)) < base.Ui32(v435) {
		v500 = v277
		v501 = v278
		v506 = v283
		goto L64
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	if base.Ui32(int32(4)) < base.Ui32((v354-int32(2))&int32(255)) {
		v500 = v277
		v501 = v278
		v506 = v283
		goto L64
	} else {
		goto L111
	}
L108:
	;
	if int32(base.Ui32(int32(29))>>(uint(v435)%32))&int32(1) == int32(0) {
		v500 = v277
		v501 = v278
		v506 = v283
		goto L64
	} else {
		goto L109
	}
L109:
	;
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435+int32(15919476))), 0, 1))))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	if v446 != v447&int32(-4) {
		v500 = v277
		v501 = v278
		v506 = v283
		goto L64
	} else {
		goto L110
	}
L110:
	;
	v451 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v451)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v354)
	v558 = int32(0)
	goto L49
L111:
	;
	if v277 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v500 = int32(0)
	v501 = v489
	v506 = v490
	goto L64
L113:
	;
	v463 = int32(255)
	if base.Ui32(v283&v463) < base.Ui32(v354&v463) {
		v489 = v278
		v490 = v283
		goto L112
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	if v260&base.B2i32(v253 == v259) == int32(0) {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	goto L115
L117:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v353)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v354)
	v489 = v353
	v490 = v354
	goto L112
L118:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v470&int32(768) != int32(256) {
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v476 = v354 & int32(255)
	if base.Ui32(int32(6)) < base.Ui32(v476) {
		v500 = v277
		v501 = v278
		v506 = v283
		goto L64
	} else {
		goto L120
	}
L120:
	;
	if int32(1)<<(uint(v476)%32)&int32(116) == int32(0) {
		v500 = v277
		v501 = v278
		v506 = v283
		goto L64
	} else {
		goto L121
	}
L121:
	;
	goto L117
L122:
	;
	goto L63
L123:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	if v559 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if v561 == int32(2) {
		v586 = int32(-425)
		goto L1
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v572 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v572 != int32(3) {
		goto L130
	} else {
		goto L131
	}
L127:
	;
	v564 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v564)
	v568 = F_TLSX_KeyShare_SetSupported(m, l0, l0+int32(4496))
	mBase = m.M
	v571 = m.ExcPending
	if v571 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	return int32(0)
L129:
	;
	v586 = v568
	goto L1
L130:
	;
	v586 = int32(0)
	goto L1
L131:
	;
	v575 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v575) < base.Ui32(int32(4)) {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v578 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v578&int32(3) != 0 {
		goto L130
	} else {
		goto L133
	}
L133:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	v582 = F_TLSX_KeyShare_Setup(m, l0, v581)
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L128
	} else {
		goto L134
	}
L134:
	;
	if v582 != 0 {
		v586 = v582
		goto L1
	} else {
		goto L135
	}
L135:
	;
	goto L130
}
func F__myisam_log_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int64
	_ = v29
	var v30 int64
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v144 int32
	_ = v144
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	v1 = l0
	v5 = l4
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997444, 0, 4)))
	if v16 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v33 = m.G1
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(368))), 0, 4)))
	goto L9
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997440, 0, 4)))
	v32 = v20
	goto L1
L3:
	;
	goto L4
L4:
	;
	v22 = m.G1
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(368))), 0, 4)))
	if v25 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v32 = base.I32_wrap_i64(v30)
	goto L1
L6:
	;
	v30 = int64(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 128, 8)))
	v30 = v29
	goto L5
L9:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 268, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 312, 4)))
	if v40 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v41 = int32(0)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 312, 4)))
	if v46 == v41 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v94 = v39
	goto L12
L12:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v1)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 292, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2, 1))) = uint8(v96)
	v98 = int32(8)
	v99 = int32(base.Ui32(v96) >> (uint(v98) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))) = uint8(v99)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 6, 1))) = uint8(v32)
	v103 = int32(base.Ui32(v32) >> (uint(v98) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 5, 1))) = uint8(v103)
	v105 = int32(16)
	v106 = int32(base.Ui32(v32) >> (uint(v105) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))) = uint8(v106)
	v108 = int32(24)
	v109 = int32(base.Ui32(v32) >> (uint(v108) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 1))) = uint8(v5)
	v113 = int32(base.Ui32(v5) >> (uint(v98) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 7, 1))) = uint8(v113)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))) = uint8(v94)
	v117 = int32(base.Ui32(v94) >> (uint(v98) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 19, 1))) = uint8(v117)
	v120 = int32(base.Ui32(v94) >> (uint(v105) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 18, 1))) = uint8(v120)
	v123 = int32(base.Ui32(v94) >> (uint(v108) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 17, 1))) = uint8(v123)
	v144 = base.I32_wrap_i64(l3)
	v160 = int32(0)
	__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(l3) >> (uint(int64(56)) % 64))))
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(l3)>>(uint(int64(48))%64))))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(l3)>>(uint(int64(40))%64))))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(l3)>>(uint(int64(32))%64))))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(4), int32(base.Ui32(v144)>>(uint(v108)%32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v144)>>(uint(v105)%32)))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v144)>>(uint(v98)%32)))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v144)
	base.Simd_p_v128_store64_lane(m, v13, int32(9), v160, __sv1, __sv1__h)
	v163 = F___pthread_mutex_lock(m, int32(18966484))
	mBase = m.M
	v164 = int32(18542124)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542124, 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542124, 0, 4)))
	v170 = F_my_write(m, v167, v13, int32(21), v160)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L25
	} else {
		goto L26
	}
L13:
	;
	v94 = v92 + v39
	goto L12
L14:
	;
	v92 = int32(0)
	goto L13
L15:
	;
	goto L16
L16:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v53 = v52
	v57 = v41
	v58 = v46 * int32(12)
	goto L17
L17:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v60 = l2 + v59
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(4))), 0, 4)))
	switch v64 - int32(1) {
	case 0:
		goto L23
	case 1:
		goto L22
	case 2:
		goto L21
	case 3:
		goto L20
	default:
		v77 = int32(0)
		goto L19
	}
L18:
	;
	v92 = v83
	goto L13
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(8))), 0, 4))) = v77
	v81 = int32(12)
	v83 = v77 + v57
	v85 = v58 - v81
	if v85 != 0 {
		v53 = v53 + v81
		v57 = v83
		v58 = v85
		goto L17
	} else {
		goto L24
	}
L20:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v77 = v76
	goto L19
L21:
	;
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 2))))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(2))), 0, 1))))
	v77 = v69 | v72<<(uint(int32(16))%32)
	goto L19
L22:
	;
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 2))))
	v77 = v68
	goto L19
L23:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	v77 = v67
	goto L19
L24:
	;
	goto L18
L25:
	;
	return
L26:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542124, 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 268, 4)))
	v177 = F_my_write(m, v173, l2, v175, int32(0))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 312, 4)))
	if v180 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v186 = v181
	goto L31
L29:
	;
	goto L30
L30:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542124, 0, 4)))
	v226 = F___pthread_mutex_unlock(m, int32(18966484))
	mBase = m.M
	v227 = m.G1
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+int32(368))), 0, 4)))
	goto L35
L31:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542124, 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(4))), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+(l2+v200))), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(8))), 0, 4)))
	v208 = F_my_write(m, v196, v203, v206, int32(0))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L25
	} else {
		goto L33
	}
L32:
	;
	goto L30
L33:
	;
	v211 = v186 + int32(12)
	if v211 != v181+v180*int32(12) {
		v186 = v211
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = v37
	m.G0 = v13 + int32(32)
	return
}
func F_make_salt(m *base.Module, l0 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h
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
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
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
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	v4 = F_my_random_bytes(m, l0, int32(20))
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
		v7 = int32(90)
		v8 = base.I32_rem_u_s(v6, v7)
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
		v12 = base.I32_rem_u_s(v10, v7)
		v13 = int32(1)
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
		v17 = base.I32_rem_u_s(v15, v7)
		v18 = int32(2)
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
		v22 = base.I32_rem_u_s(v20, v7)
		v23 = int32(3)
		v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
		v27 = base.I32_rem_u_s(v25, v7)
		v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
		v32 = base.I32_rem_u_s(v30, v7)
		v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
		v37 = base.I32_rem_u_s(v35, v7)
		v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 1))))
		v42 = base.I32_rem_u_s(v40, v7)
		v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
		v47 = base.I32_rem_u_s(v45, v7)
		v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))))
		v52 = base.I32_rem_u_s(v50, v7)
		v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
		v57 = base.I32_rem_u_s(v55, v7)
		v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		v62 = base.I32_rem_u_s(v60, v7)
		v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		v67 = base.I32_rem_u_s(v65, v7)
		v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
		v72 = base.I32_rem_u_s(v70, v7)
		v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
		v77 = base.I32_rem_u_s(v75, v7)
		v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 15, 1))))
		v82 = base.I32_rem_u_s(v80, v7)
		v85, v85__h = 0x2525252525252525, 0x2525252525252525
		v87 = int32(0)
		__sv16, __sv16__h = base.Simd_p_i8x16_splat(v8)
		__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, v13, v12)
		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, v18, v17)
		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, v23, v22)
		__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, int32(4), v27)
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(5), v32)
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(6), v37)
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(7), v42)
		__sv8, __sv8__h = base.Simd_p_i8x16_replace_lane(__sv9, __sv9__h, int32(8), v47)
		__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(9), v52)
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(10), v57)
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(11), v62)
		__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(12), v67)
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(13), v72)
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(14), v77)
		__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(15), v82)
		base.Simd_p_fx502(m, l0, __sv1, __sv1__h, v85, v85__h)
		v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
		v91 = base.I32_rem_u_s(v89, v7)
		v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
		v95 = base.I32_rem_u_s(v93, v7)
		v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))))
		v100 = base.I32_rem_u_s(v98, v7)
		v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))))
		v105 = base.I32_rem_u_s(v103, v7)
		__sv21, __sv21__h = base.Simd_p_i8x16_splat(v91)
		__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, v13, v95)
		__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, v18, v100)
		__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, v23, v105)
		__sv17, __sv17__h = base.Simd_p_i8x16_add(__sv18, __sv18__h, v85, v85__h)
		base.Simd_p_v128_store32_lane(m, l0, int32(16), v87, __sv17, __sv17__h)
		return
	}
}
func F_mariadb_dyncol_json_internal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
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
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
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
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v250 int64
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int64
	_ = v268
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int64
	_ = v283
	var v286 int32
	_ = v286
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 float64
	_ = v300
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v493 int32
	_ = v493
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v583 int32
	_ = v583
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v658 int32
	_ = v658
	var v666 int32
	_ = v666
	var v680 int32
	_ = v680
	var v685 int32
	_ = v685
	var v691 int32
	_ = v691
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v707 int32
	_ = v707
	var v713 int32
	_ = v713
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v744 int32
	_ = v744
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v771 int32
	_ = v771
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v788 int32
	_ = v788
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v870 int32
	_ = v870
	var v877 int32
	_ = v877
	var v887 int32
	_ = v887
	var v897 int32
	_ = v897
	var v906 int32
	_ = v906
	var v927 int32
	_ = v927
	var v930 int32
	_ = v930
	var v937 int32
	_ = v937
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v949 int32
	_ = v949
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v961 int32
	_ = v961
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v969 int32
	_ = v969
	var v974 int32
	_ = v974
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v995 int32
	_ = v995
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1015 int32
	_ = v1015
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1020 int32
	_ = v1020
	var v1023 int32
	_ = v1023
	var v1037 int32
	_ = v1037
	var v1041 int32
	_ = v1041
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1066 int32
	_ = v1066
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1093 int32
	_ = v1093
	var v1095 int32
	_ = v1095
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1107 int32
	_ = v1107
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1116 int32
	_ = v1116
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1122 int32
	_ = v1122
	var v1126 int32
	_ = v1126
	var v1128 int32
	_ = v1128
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1138 int32
	_ = v1138
	var v1140 int32
	_ = v1140
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1173 int32
	_ = v1173
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1227 int32
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1273 int32
	_ = v1273
	v16 = m.G0
	v18 = v16 - int32(160)
	m.G0 = v18
	if base.Ui32(int32(9)) < base.Ui32(l2) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v1258 + int32(160)
	return v1257
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
	v1257 = v1240
	v1258 = v1241
	goto L1
L3:
	;
	v1240 = int32(-3)
	v1241 = v18
	goto L2
L4:
	;
	goto L5
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v23 == int32(0) {
		v1257 = int32(0)
		v1258 = v18
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v26 = int32(-1)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if base.Ui32(int32(7)) < base.Ui32(v28) {
		v1240 = v26
		v1241 = v18
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v32 = base.B2i32(base.Ui32(int32(3)) < base.Ui32(v28))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 124, 4))) = v32
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32*int32(48))), 16213472, 4)))
	if base.Ui32(v23) < base.Ui32(v36) {
		v1240 = v26
		v1241 = v18
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v40 = v28&int32(3) + v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 4))) = v40 + int32(1)
	v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4))) = v44
	if base.Ui32(int32(4)) <= base.Ui32(v28) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 3, 2))))
	v50 = v49
	goto L11
L10:
	;
	v50 = int32(0)
	goto L11
L11:
	;
	v52 = v40 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 108, 4))) = v52
	v54 = v27 + v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = v54
	v56 = v52 * v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4))) = v56
	v58 = v56 + v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 116, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v50 + v58
	v64 = v56 + v36 + v50
	if base.Ui32(v23) < base.Ui32(v64) {
		v1240 = v26
		v1241 = v18
		goto L2
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 100, 4))) = v23 + v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 4))) = v23 - v64
	if base.Ui32(v23) < base.Ui32(v56+int32(3)) {
		v1240 = v26
		v1241 = v18
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v75 = F_dynstr_append_mem(m, l1, int32(8407458), int32(1))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	if v75 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v1240 = int32(-3)
	v1241 = v18
	goto L2
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4))) = v54
	if v44 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v1240 = int32(-1)
	v1241 = v18
	goto L2
L20:
	;
	v91 = int32(0)
	v93 = int32(-3)
	v95 = v54
	v97 = v52
	goto L23
L21:
	;
	goto L22
L22:
	;
	v1227 = F_dynstr_append_mem(m, l1, int32(8407428), int32(1))
	mBase = m.M
	v1228 = m.ExcPending
	if v1228 != 0 {
		goto L14
	} else {
		goto L280
	}
L23:
	;
	if v91 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L22
L25:
	;
	v106 = F_dynstr_append_mem(m, l1, int32(8863027), int32(1))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L14
	} else {
		goto L28
	}
L26:
	;
	v110 = v95
	v111 = v97
	goto L27
L27:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 124, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115*int32(48))), 16213516, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32, int32, int32, int32) int32)(m, v18+int32(152), v18+int32(144), v110+int32(2), v114)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L14
	} else {
		goto L30
	}
L28:
	;
	if v106 != 0 {
		v1240 = v93
		v1241 = v18
		goto L2
	} else {
		goto L29
	}
L29:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 108, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4)))
	v110 = v109
	v111 = v108
	goto L27
L30:
	;
	if v119 != 0 {
		goto L19
	} else {
		goto L31
	}
L31:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 144, 4)))
	if base.Ui32(v121) < base.Ui32(v122) {
		goto L19
	} else {
		goto L32
	}
L32:
	;
	v124 = v110 + v111
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4)))
	if v124 == v125+v126 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v144 = v121
	v146 = v122
	v147 = v121 - v122
	goto L35
L34:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 4)))
	v137 = m.T0[v118].(func(*base.Module, int32, int32, int32, int32) int32)(m, v18+int32(156), v18+int32(8), v124+int32(2), v136)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L14
	} else {
		goto L36
	}
L35:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 4))) = v148 + v146
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 148, 4))) = v147
	if v147 < int32(0) {
		goto L19
	} else {
		goto L39
	}
L36:
	;
	if v137 != 0 {
		goto L19
	} else {
		goto L37
	}
L37:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if base.Ui32(v139) < base.Ui32(v140) {
		goto L19
	} else {
		goto L38
	}
L38:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 144, 4)))
	v144 = v139
	v146 = v142
	v147 = v140 - v142
	goto L35
L39:
	;
	if base.Ui32(v144) < base.Ui32(v146) {
		goto L19
	} else {
		goto L40
	}
L40:
	;
	v159 = F_dynamic_column_get_value(m, v18+int32(88), v18+int32(24))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L14
	} else {
		goto L41
	}
L41:
	;
	if v159 < int32(0) {
		v1240 = v159
		v1241 = v18
		goto L2
	} else {
		goto L42
	}
L42:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4)))
	v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 2))))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 124, 4)))
	if v165 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v229 = v228 + v225
	v230 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v229 + v230
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v235 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v229)), 0, 1))) = uint8(v235)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v237 + v230
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v243 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+v241)), 0, 1))) = uint8(v243)
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	if v245 == int32(9) {
		goto L65
	} else {
		goto L66
	}
L44:
	;
	v169 = F_dynstr_realloc(m, l1, int32(9))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L14
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 116, 4)))
	if base.Ui32(v188) < base.Ui32(v164) {
		goto L19
	} else {
		goto L52
	}
L47:
	;
	if v169 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v1240 = int32(0)
	v1241 = v18
	goto L2
L49:
	;
	goto L50
L50:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v172 + int32(1)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v178 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v176)), 0, 1))) = uint8(v178)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v164
	v186 = F_snprintf(m, v181+v180, int32(6), int32(8432008), v18)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L14
	} else {
		goto L51
	}
L51:
	;
	v225 = v186
	goto L43
L52:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 108, 4)))
	v192 = v163 + v191
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4)))
	if v192 == v193+v194 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v203 = v201 - v164
	v206 = F_dynstr_realloc(m, l1, v203+int32(3))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L14
	} else {
		goto L59
	}
L54:
	;
	v201 = v188
	goto L53
L55:
	;
	goto L56
L56:
	;
	v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 2))))
	if base.Ui32(v197) < base.Ui32(v164) {
		goto L19
	} else {
		goto L57
	}
L57:
	;
	if base.Ui32(v188) < base.Ui32(v197) {
		v1240 = int32(-1)
		v1241 = v18
		goto L2
	} else {
		goto L58
	}
L58:
	;
	v201 = v197
	goto L53
L59:
	;
	if v206 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v1240 = int32(0)
	v1241 = v18
	goto L2
L61:
	;
	goto L62
L62:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v209 + int32(1)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v215 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+v213)), 0, 1))) = uint8(v215)
	if v203 == int32(0) {
		v225 = v203
		goto L43
	} else {
		goto L63
	}
L63:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	base.MemoryCopy(m, v219+v220, v164+v190, v203)
	v225 = v203
	goto L43
L64:
	;
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 108, 4)))
	v1201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4)))
	v1202 = v1200 + v1201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4))) = v1202
	v1206 = v91 + int32(1)
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4)))
	if base.Ui32(v1206) < base.Ui32(v1207) {
		v91 = v1206
		v93 = int32(0)
		v95 = v1202
		v97 = v1200
		goto L23
	} else {
		goto L279
	}
L65:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = int64(0)
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8))) = v250
	v254 = F_mariadb_dyncol_json_internal(m, v18+int32(8), l1, l2+int32(1))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L14
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v260 = m.G0
	v262 = v260 - int32(80)
	m.G0 = v262
	v266 = v18 + int32(24)
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	switch v267 {
	case 0:
		goto L72
	case 1:
		goto L78
	case 2:
		goto L77
	case 3:
		goto L76
	case 4, 9:
		goto L75
	case 5:
		goto L74
	case 6, 7, 8:
		goto L73
	default:
		v1173 = int32(-1)
		goto L70
	}
L68:
	;
	if int32(0) <= v254 {
		goto L64
	} else {
		goto L69
	}
L69:
	;
	v1240 = int32(0)
	v1241 = v18
	goto L2
L70:
	;
	m.G0 = v262 + int32(80)
	if v1173 < int32(0) {
		v1240 = v1173
		v1241 = v18
		goto L2
	} else {
		goto L278
	}
L71:
	;
	v1173 = int32(0)
	goto L70
L72:
	;
	v1144 = F_dynstr_append_mem(m, l1, int32(8575170), int32(4))
	mBase = m.M
	v1145 = m.ExcPending
	if v1145 != 0 {
		goto L14
	} else {
		goto L276
	}
L73:
	;
	v1273 = int32(32)
	v1066 = v18 + v1273
	v1068 = v262 + v1273
	v1069 = int32(39)
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 32, 4)))
	switch v1071 + int32(2) {
	case 0, 1:
		goto L267
	case 2:
		goto L269
	case 3:
		goto L270
	case 4:
		goto L268
	default:
		goto L266
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 28, 4))) = int32(40)
	v541 = v18 + int32(68)
	v543 = v262 + int32(32)
	v545 = v262 + int32(28)
	v547 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 48, 2))))
	v548 = int32(48)
	v557 = m.G0
	v559 = v557 - int32(16)
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 4, 4)))
	v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 2))))
	v565 = base.I32_rem_s(v561-int32(1), int32(9))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(84))), 0, 4)))
	if v561 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L75:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 12, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 8, 4)))
	v319 = int32(-3)
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(16))), 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484496, 0, 4)))
	if v323 != v325 {
		goto L91
	} else {
		goto L92
	}
L76:
	;
	v300 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 8, 8)))
	v306 = F_my_gcvt(m, v300, int32(1), int32(39), v262+int32(32), int32(0))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L14
	} else {
		goto L85
	}
L77:
	;
	v283 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 16, 8))) = v283
	v286 = v262 + int32(32)
	v293 = F_snprintf(m, v286, int32(40), int32(8427357), v262+int32(16))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L14
	} else {
		goto L82
	}
L78:
	;
	v268 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 8))) = v268
	v271 = v262 + int32(32)
	v276 = F_snprintf(m, v271, int32(40), int32(8664894), v262)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L14
	} else {
		goto L79
	}
L79:
	;
	v278 = F_dynstr_append_mem(m, l1, v271, v276)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L14
	} else {
		goto L80
	}
L80:
	;
	if v278 == int32(0) {
		goto L71
	} else {
		goto L81
	}
L81:
	;
	v1173 = int32(-3)
	goto L70
L82:
	;
	v295 = F_dynstr_append_mem(m, l1, v286, v293)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L14
	} else {
		goto L83
	}
L83:
	;
	if v295 == int32(0) {
		goto L71
	} else {
		goto L84
	}
L84:
	;
	v1173 = int32(-3)
	goto L70
L85:
	;
	v310 = F_dynstr_realloc(m, l1, v306+int32(2))
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L14
	} else {
		goto L86
	}
L86:
	;
	if v310 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v1173 = int32(-3)
	goto L70
L88:
	;
	goto L89
L89:
	;
	v315 = F_dynstr_append_mem(m, l1, v262+int32(32), v306)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L14
	} else {
		goto L90
	}
L90:
	;
	goto L71
L91:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484568, 0, 4)))
	v330 = v328 * v317
	goto L93
L92:
	;
	v330 = v317
	goto L93
L93:
	;
	v331 = F_dynstr_realloc(m, l1, v330)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L14
	} else {
		goto L94
	}
L94:
	;
	if v331 != 0 {
		v1173 = v319
		goto L70
	} else {
		goto L95
	}
L95:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333+int32(16))), 0, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484496, 0, 4)))
	if v336 != v338 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	if v352 != 0 {
		goto L137
	} else {
		goto L138
	}
L97:
	;
	v341 = F_my_malloc(m, v330, int32(0))
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L14
	} else {
		goto L100
	}
L98:
	;
	v351 = v317
	v352 = int32(0)
	v353 = v318
	goto L99
L99:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v356) <= base.Ui32(int32(6)) {
		goto L103
	} else {
		goto L104
	}
L100:
	;
	if v341 == int32(0) {
		v1173 = v319
		goto L70
	} else {
		goto L101
	}
L101:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4)))
	v349 = F_my_convert(m, v341, v330, int32(18484480), v318, v317, v346, v262+int32(32))
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L14
	} else {
		goto L102
	}
L102:
	;
	v351 = v349
	v352 = v341
	v353 = v341
	goto L99
L103:
	;
	v359 = int32(10)
	goto L105
L104:
	;
	v359 = v356
	goto L105
L105:
	;
	v363 = F_dynstr_realloc(m, l1, v351+v359+int32(2))
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L14
	} else {
		goto L106
	}
L106:
	;
	if v363 != 0 {
		v533 = int32(1)
		goto L96
	} else {
		goto L107
	}
L107:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v365 + int32(1)
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v371 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+v369)), 0, 1))) = uint8(v371)
	if v351 != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v376 = v359
	v380 = v353
	v384 = v351
	goto L111
L109:
	;
	goto L110
L110:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v509 + int32(1)
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v515 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509+v513)), 0, 1))) = uint8(v515)
	v533 = int32(0)
	goto L96
L111:
	;
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
	if base.Ui32(v388) <= base.Ui32(int32(31)) {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	goto L110
L113:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v484 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v483 + v484
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483+v487)), 0, 1))) = uint8(v481)
	v493 = v384 - v484
	if v493 != 0 {
		v376 = v482
		v380 = v380 + v484
		v384 = v493
		goto L111
	} else {
		goto L136
	}
L114:
	;
	if base.Ui32(v376) <= base.Ui32(int32(5)) {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	goto L116
L116:
	;
	if base.Ui32(v376) <= base.Ui32(int32(1)) {
		goto L128
	} else {
		goto L129
	}
L117:
	;
	v394 = F_dynstr_realloc(m, l1, v359)
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L14
	} else {
		goto L120
	}
L118:
	;
	v397 = v376
	goto L119
L119:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v399 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v398 + v399
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v404 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398+v402)), 0, 1))) = uint8(v404)
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v406 + v399
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v412 = int32(117)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406+v410)), 0, 1))) = uint8(v412)
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v414 + v399
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v420 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414+v418)), 0, 1))) = uint8(v420)
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v422 + v399
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v426)), 0, 1))) = uint8(v420)
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v430 + v399
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(v388) < base.Ui32(int32(16)) {
		goto L122
	} else {
		goto L123
	}
L120:
	;
	if v394 != 0 {
		v533 = int32(1)
		goto L96
	} else {
		goto L121
	}
L121:
	;
	v397 = v359 + v376
	goto L119
L122:
	;
	v440 = v420
	goto L124
L123:
	;
	v440 = int32(49)
	goto L124
L124:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430+v434)), 0, 1))) = uint8(v440)
	v445 = v388 & int32(15)
	if base.Ui32(v445) < base.Ui32(int32(10)) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v450 = v388 | int32(48)
	goto L127
L126:
	;
	v450 = v445 + int32(55)
	goto L127
L127:
	;
	v481 = v450
	v482 = v397 - int32(6)
	goto L113
L128:
	;
	v456 = F_dynstr_realloc(m, l1, v359)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L14
	} else {
		goto L131
	}
L129:
	;
	v459 = v376
	goto L130
L130:
	;
	if base.B2i32(v388 != int32(92))&base.B2i32(v388 != int32(34)) != 0 {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	if v456 != 0 {
		v533 = int32(1)
		goto L96
	} else {
		goto L132
	}
L132:
	;
	v459 = v359 + v376
	goto L130
L133:
	;
	v476 = v459
	goto L135
L134:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v466 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v465 + v466
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v471 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465+v469)), 0, 1))) = uint8(v471)
	v476 = v459 - v466
	goto L135
L135:
	;
	v481 = v388
	v482 = v476 - int32(1)
	goto L113
L136:
	;
	goto L112
L137:
	;
	F_my_free(m, v352)
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L14
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	if v533 == int32(0) {
		goto L71
	} else {
		goto L141
	}
L140:
	;
	goto L139
L141:
	;
	v1173 = v319
	goto L70
L142:
	;
	v1059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 28, 4)))
	v1060 = F_dynstr_append_mem(m, l1, v262+int32(32), v1059)
	mBase = m.M
	v1061 = m.ExcPending
	if v1061 != 0 {
		goto L14
	} else {
		goto L263
	}
L143:
	;
	v691 = v680 & int32(65535)
	if int32(0)-v691 == v560 {
		goto L168
	} else {
		goto L169
	}
L144:
	;
	v680 = int32(0)
	v685 = v568
	goto L143
L145:
	;
	goto L146
L146:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 4)))
	if v572 != 0 {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v631 = base.I32_rem_u_s((v618-int32(1))&int32(65535), int32(9))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631<<(uint(int32(2))%32))), 16035024, 4)))
	if v622 < v634 {
		goto L162
	} else {
		goto L163
	}
L148:
	;
	v618 = v561
	v620 = v568
	v622 = v572
	goto L147
L149:
	;
	goto L150
L150:
	;
	v574 = v568 + int32(4)
	v577 = v561 + (v565 ^ int32(-1))
	v579 = v577 & int32(65535)
	if v579 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v680 = int32(0)
	v685 = v574
	goto L143
L152:
	;
	goto L153
L153:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 4)))
	if v583 != 0 {
		v618 = v577
		v620 = v574
		v622 = v583
		goto L147
	} else {
		goto L154
	}
L154:
	;
	v593 = v579
	v597 = v568 + int32(8)
	goto L156
L155:
	;
	v618 = v601
	v620 = v606 - int32(4)
	v622 = v604
	goto L147
L156:
	;
	v601 = v593 - int32(9)
	v603 = v601 & int32(65535)
	if v603 != 0 {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	v680 = int32(0)
	v685 = v597
	goto L143
L158:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 4)))
	v606 = v597 + int32(4)
	if v604 == int32(0) {
		v593 = v603
		v597 = v606
		goto L156
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	goto L157
L161:
	;
	goto L155
L162:
	;
	v642 = v618
	v643 = v631
	goto L165
L163:
	;
	v666 = v618
	goto L164
L164:
	;
	v680 = v666
	v685 = v620
	goto L143
L165:
	;
	v650 = int32(1)
	v651 = v642 - v650
	v653 = v643 - v650
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
	if v622 < v658 {
		v642 = v651
		v643 = v653
		goto L165
	} else {
		goto L167
	}
L166:
	;
	v666 = v651
	goto L164
L167:
	;
	goto L166
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 12, 4))) = int32(0)
	v699 = int32(1)
	v700 = v559 + int32(12)
	goto L170
L169:
	;
	v699 = v691
	v700 = v685
	goto L170
L170:
	;
	v702 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 12, 1))))
	goto L172
L172:
	;
	goto L173
L173:
	;
	if base.Ui32(v699) <= base.Ui32(int32(1)) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v707 = int32(1)
	goto L176
L175:
	;
	v707 = v699
	goto L176
L176:
	;
	goto L178
L178:
	;
	goto L179
L179:
	;
	v713 = v702 + (v707 + (base.B2i32(v560 != int32(0)) + v560))
	goto L182
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4))) = v756
	v764 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+v756)), 0, 1))) = uint8(v764)
	v766 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 12, 1))))
	if v766 != 0 {
		goto L208
	} else {
		goto L209
	}
L182:
	;
	goto L183
L183:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4)))
	v724 = v722 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4))) = v724
	if v713 < v722 {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v755 = v560
	v756 = v713
	v758 = v699
	v759 = v560
	goto L180
L194:
	;
	goto L195
L195:
	;
	v727 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 12, 1))))
	v728 = int32(0)
	v729 = v713 - v724
	v734 = v729 - base.B2i32(v560 != v728)&base.B2i32(v560 < v729)
	v735 = v560 - v734
	v736 = base.B2i32(v560 < v734)
	if v560 < v734 {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v737 = v728
	goto L198
L197:
	;
	v737 = v735
	goto L198
L198:
	;
	v739 = int32(0)
	if v560 < v734 {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v744 = v735
	goto L201
L200:
	;
	v744 = v739
	goto L201
L201:
	;
	goto L202
L202:
	;
	goto L204
L204:
	;
	goto L205
L205:
	;
	goto L207
L207:
	;
	v755 = v737
	v756 = v727 + (v737 + v707 + base.B2i32(v737 != v739))
	v758 = v744 + v699
	v759 = v737
	goto L180
L208:
	;
	v767 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 1))) = uint8(v767)
	v771 = v262 + int32(33)
	goto L210
L209:
	;
	v771 = v543
	goto L210
L210:
	;
	if v759 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v927 = v707 - v758 - base.B2i32(v758 == int32(0))
	if v927 != 0 {
		goto L236
	} else {
		goto L237
	}
L212:
	;
	v774 = v771 + v707
	v775 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 1))) = uint8(v775)
	v778 = v774 + int32(1)
	if int32(0) < v759 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v782 = int32(0)
	if v782 < v758 {
		goto L216
	} else {
		goto L217
	}
L214:
	;
	v897 = v778
	goto L215
L215:
	;
	if v755 == v759 {
		goto L211
	} else {
		goto L234
	}
L216:
	;
	v785 = int32(8)
	goto L218
L217:
	;
	v785 = v782
	goto L218
L218:
	;
	v788 = base.I32_div_s(v785+v758, int32(9))
	v794 = v700 + v788<<(uint(int32(2))%32)
	v795 = v759
	v798 = v778
	goto L219
L219:
	;
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 4)))
	v807 = int32(9)
	if base.Ui32(v807) <= base.Ui32(v795) {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	v897 = v877
	goto L215
L221:
	;
	v810 = v807
	goto L223
L222:
	;
	v810 = v795
	goto L223
L223:
	;
	if v810&int32(1) != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v814 = base.I32_div_s(v806, int32(100000000))
	v816 = v814 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 1))) = uint8(v816)
	v818 = int32(1)
	v828 = v798 + v818
	v829 = (v814*int32(-100000000) + v806) * int32(10)
	v830 = v810 - v818
	goto L226
L225:
	;
	v828 = v798
	v829 = v806
	v830 = v810
	goto L226
L226:
	;
	if v795 != int32(1) {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v839 = v828
	v840 = v829
	v843 = v830
	goto L230
L228:
	;
	v877 = v828
	goto L229
L229:
	;
	v887 = int32(9)
	if v887 < v795 {
		v794 = v794 + int32(4)
		v795 = v795 - v887
		v798 = v877
		goto L219
	} else {
		goto L233
	}
L230:
	;
	v848 = base.I32_div_s(v840, int32(100000000))
	v849 = int32(48)
	v850 = v848 + v849
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 0, 1))) = uint8(v850)
	v856 = v848*int32(-100000000) + v840
	v858 = base.I32_div_s(v856, int32(10000000))
	v860 = v858 + v849
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(1))), 0, 1))) = uint8(v860)
	v867 = int32(2)
	v868 = v839 + v867
	v870 = v843 - v867
	if v870 != 0 {
		v839 = v868
		v840 = v858*int32(-1000000000) + v856*int32(100)
		v843 = v870
		goto L230
	} else {
		goto L232
	}
L231:
	;
	v877 = v868
	goto L229
L232:
	;
	goto L231
L233:
	;
	goto L220
L234:
	;
	v906 = v755 - v759
	if v906 == int32(0) {
		goto L211
	} else {
		goto L235
	}
L235:
	;
	base.MemoryFill(m, v897, v548, v906)
	goto L211
L236:
	;
	if v927 != 0 {
		goto L239
	} else {
		goto L240
	}
L237:
	;
	v930 = v771
	goto L238
L238:
	;
	if v758 != 0 {
		goto L243
	} else {
		goto L244
	}
L239:
	;
	base.MemoryFill(m, v771, v548, v927)
	goto L241
L240:
	;
	goto L241
L241:
	;
	v930 = v771 + v927
	goto L238
L242:
	;
	goto L142
L243:
	;
	if v758 <= int32(0) {
		goto L242
	} else {
		goto L246
	}
L244:
	;
	goto L245
L245:
	;
	v1041 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v930)), 0, 1))) = uint8(v1041)
	goto L242
L246:
	;
	v937 = base.I32_div_u_s(v758+int32(8), int32(9))
	v941 = v930 + v758
	v943 = v700 + v937<<(uint(int32(2))%32)
	v949 = v758
	goto L247
L247:
	;
	v956 = v943 - int32(4)
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956)), 0, 4)))
	v958 = int32(9)
	if base.Ui32(v958) <= base.Ui32(v949) {
		goto L250
	} else {
		goto L251
	}
L248:
	;
	goto L242
L249:
	;
	if v949 != int32(1) {
		goto L256
	} else {
		goto L257
	}
L250:
	;
	v961 = v958
	goto L252
L251:
	;
	v961 = v949
	goto L252
L252:
	;
	if v961&int32(1) == int32(0) {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v978 = v941
	v979 = v957
	v980 = v961
	goto L249
L254:
	;
	goto L255
L255:
	;
	v966 = int32(1)
	v967 = v941 - v966
	v969 = base.I32_div_s(v957, int32(10))
	v974 = v969*int32(246) + v957 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 1))) = uint8(v974)
	v978 = v967
	v979 = v969
	v980 = v961 - v966
	goto L249
L256:
	;
	v991 = v979
	v992 = v978 - int32(2)
	v995 = v980
	goto L259
L257:
	;
	v1023 = v978
	goto L258
L258:
	;
	v1037 = int32(9)
	if v1037 < v949 {
		v941 = v1023
		v943 = v956
		v949 = v949 - v1037
		goto L247
	} else {
		goto L262
	}
L259:
	;
	v1000 = base.I32_div_s(v991, int32(10))
	v1002 = base.I32_div_s(v991, int32(100))
	v1003 = int32(246)
	v1006 = int32(48)
	v1007 = v1000 + v1002*v1003 + v1006
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 1))) = uint8(v1007)
	v1015 = v1000*v1003 + v991 + v1006
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992+int32(1))), 0, 1))) = uint8(v1015)
	v1017 = int32(2)
	v1018 = v992 - v1017
	v1020 = v995 - v1017
	if v1020 != 0 {
		v991 = v1002
		v992 = v1018
		v995 = v1020
		goto L259
	} else {
		goto L261
	}
L260:
	;
	v1023 = v1018 + int32(2)
	goto L258
L261:
	;
	goto L260
L262:
	;
	goto L248
L263:
	;
	if v1060 == int32(0) {
		goto L71
	} else {
		goto L264
	}
L264:
	;
	v1173 = int32(-3)
	goto L70
L265:
	;
	v1119 = F_dynstr_realloc(m, l1, v1116+int32(2))
	mBase = m.M
	v1120 = m.ExcPending
	if v1120 != 0 {
		goto L14
	} else {
		goto L271
	}
L266:
	;
	v1116 = int32(0)
	goto L265
L267:
	;
	v1111 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 0, 1))) = uint8(v1111)
	goto L266
L268:
	;
	v1110 = F_my_time_to_str(m, v1066, v1068, v1069)
	mBase = m.M
	v1116 = v1110
	goto L265
L269:
	;
	v1075 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 0, 2))))
	v1076 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 4, 1))) = uint8(v1076)
	v1078 = int32(100)
	v1079 = base.I32_div_u_s(v1075, v1078)
	v1082 = int32(1)
	v1084 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079&int32(255)<<(uint(v1082)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 0, 2))) = uint16(v1084)
	v1093 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v1075-v1079*v1078)&int32(65535)<<(uint(v1082)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 2, 2))) = uint16(v1093)
	v1095 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 7, 1))) = uint8(v1076)
	v1100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1095<<(uint(v1082)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 5, 2))) = uint16(v1100)
	v1102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 8, 1))))
	v1103 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 10, 1))) = uint8(v1103)
	v1107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102<<(uint(v1082)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 8, 2))) = uint16(v1107)
	v1116 = int32(10)
	goto L265
L270:
	;
	v1074 = F_my_datetime_to_str(m, v1066, v1068, v1069)
	mBase = m.M
	v1116 = v1074
	goto L265
L271:
	;
	if v1119 != 0 {
		goto L272
	} else {
		goto L273
	}
L272:
	;
	v1173 = int32(-3)
	goto L70
L273:
	;
	goto L274
L274:
	;
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v1122 + int32(1)
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1128 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122+v1126)), 0, 1))) = uint8(v1128)
	v1132 = F_dynstr_append_mem(m, l1, v262+int32(32), v1116)
	mBase = m.M
	v1133 = m.ExcPending
	if v1133 != 0 {
		goto L14
	} else {
		goto L275
	}
L275:
	;
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v1134 + int32(1)
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1140 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134+v1138)), 0, 1))) = uint8(v1140)
	goto L71
L276:
	;
	if v1144 == int32(0) {
		goto L71
	} else {
		goto L277
	}
L277:
	;
	v1173 = int32(-3)
	goto L70
L278:
	;
	goto L64
L279:
	;
	goto L24
L280:
	;
	if v1227 != 0 {
		v1240 = int32(-3)
		v1241 = v18
		goto L2
	} else {
		goto L281
	}
L281:
	;
	v1257 = int32(0)
	v1258 = v18
	goto L1
}
func F_mbrtowc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v112 int32
	_ = v112
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = l3
	goto L3
L2:
	;
	v10 = int32(18966972)
	goto L3
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if l1 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v129
	return int32(-2)
L5:
	;
	return v124
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(0)
	v112 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = int32(25)
	v124 = int32(-1)
	goto L5
L7:
	;
	if v11 != 0 {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	if l2 == int32(0) {
		v124 = int32(-2)
		goto L5
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v11 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	v58 = int32(base.Ui32(v56) >> (uint(int32(3)) % 32))
	if base.Ui32(int32(7)) < base.Ui32(v58-int32(16)|(v53>>(uint(int32(26))%32)+v58)) {
		goto L6
	} else {
		goto L28
	}
L13:
	;
	v52 = l1
	v53 = v11
	v55 = l2
	goto L12
L14:
	;
	goto L15
L15:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v20 = base.I32_extend8_s(v19)
	if int32(0) <= v20 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if l0 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v28 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v19
	goto L21
L20:
	;
	goto L21
L21:
	;
	return base.B2i32(v20 != int32(0))
L22:
	;
	if l0 == int32(0) {
		v124 = int32(1)
		goto L5
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v40 = v19 - int32(194)
	if base.Ui32(int32(50)) < base.Ui32(v40) {
		goto L6
	} else {
		goto L26
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v20 & int32(57343)
	return int32(1)
L26:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40<<(uint(int32(2))%32))), 8960560, 4)))
	v47 = l2 - int32(1)
	if v47 == int32(0) {
		v129 = v45
		goto L4
	} else {
		goto L27
	}
L27:
	;
	v52 = l1 + int32(1)
	v53 = v45
	v55 = v47
	goto L12
L28:
	;
	v67 = int32(1)
	v72 = v55 - v67
	v74 = v53
	v75 = v56
	v76 = v52 + v67
	goto L29
L29:
	;
	v85 = v75&int32(255) - int32(128) | v74<<(uint(int32(6))%32)
	if int32(0) <= v85 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L6
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(0)
	if l0 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	if v72 == int32(0) {
		v129 = v85
		goto L4
	} else {
		goto L37
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v85
	goto L36
L35:
	;
	goto L36
L36:
	;
	return l2 - v72
L37:
	;
	v95 = int32(1)
	v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	if v97 < int32(-64) {
		v72 = v72 - v95
		v74 = v85
		v75 = v97
		v76 = v76 + v95
		goto L29
	} else {
		goto L38
	}
L38:
	;
	goto L30
}
func F_mbtowc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v63 int32
	_ = v63
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	if l1 == int32(0) {
		return int32(0)
	} else {
		if l2 == int32(0) {
			v105 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(25)
			v112 = int32(-1)
			return v112
		} else {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
			v13 = base.I32_extend8_s(v12)
			if int32(0) <= v13 {
				if l0 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v12
				} else {
				}
				return base.B2i32(v13 != int32(0))
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
				if v21 == int32(0) {
					if l0 == int32(0) {
						v112 = int32(1)
						return v112
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13 & int32(57343)
						return int32(1)
					}
				} else {
					v33 = v12 - int32(194)
					if base.Ui32(int32(50)) < base.Ui32(v33) {
						v105 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(25)
						v112 = int32(-1)
						return v112
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33<<(uint(int32(2))%32))), 8960560, 4)))
						if base.Ui32(l2) <= base.Ui32(int32(3)) {
							v41 = int32(6)
							if v38<<(uint(l2*v41-v41)%32) < int32(0) {
								v105 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(25)
								v112 = int32(-1)
								return v112
							} else {
								v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
								v50 = int32(base.Ui32(v48) >> (uint(int32(3)) % 32))
								if base.Ui32(int32(7)) < base.Ui32(v50-int32(16)|(v50+v38>>(uint(int32(26))%32))) {
									v105 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(25)
									v112 = int32(-1)
									return v112
								} else {
									v63 = v48 - int32(128) | v38<<(uint(int32(6))%32)
									if int32(0) <= v63 {
										if l0 == int32(0) {
											v112 = int32(2)
											return v112
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v63
											return int32(2)
										}
									} else {
										v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
										v74 = v72 - int32(128)
										if base.Ui32(int32(63)) < base.Ui32(v74) {
											v105 = m.G1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(25)
											v112 = int32(-1)
											return v112
										} else {
											v78 = v63 << (uint(int32(6)) % 32)
											v79 = v74 | v78
											if int32(0) <= v78 {
												if l0 == int32(0) {
													v112 = int32(3)
													return v112
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v79
													return int32(3)
												}
											} else {
												v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
												v90 = v88 - int32(128)
												if base.Ui32(int32(63)) < base.Ui32(v90) {
													v105 = m.G1
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(25)
													v112 = int32(-1)
													return v112
												} else {
													if l0 == int32(0) {
														v112 = int32(4)
														return v112
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v90 | v79<<(uint(int32(6))%32)
														return int32(4)
													}
												}
											}
										}
									}
								}
							}
						} else {
							v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
							v50 = int32(base.Ui32(v48) >> (uint(int32(3)) % 32))
							if base.Ui32(int32(7)) < base.Ui32(v50-int32(16)|(v50+v38>>(uint(int32(26))%32))) {
								v105 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(25)
								v112 = int32(-1)
								return v112
							} else {
								v63 = v48 - int32(128) | v38<<(uint(int32(6))%32)
								if int32(0) <= v63 {
									if l0 == int32(0) {
										v112 = int32(2)
										return v112
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v63
										return int32(2)
									}
								} else {
									v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
									v74 = v72 - int32(128)
									if base.Ui32(int32(63)) < base.Ui32(v74) {
										v105 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(25)
										v112 = int32(-1)
										return v112
									} else {
										v78 = v63 << (uint(int32(6)) % 32)
										v79 = v74 | v78
										if int32(0) <= v78 {
											if l0 == int32(0) {
												v112 = int32(3)
												return v112
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v79
												return int32(3)
											}
										} else {
											v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
											v90 = v88 - int32(128)
											if base.Ui32(int32(63)) < base.Ui32(v90) {
												v105 = m.G1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(25)
												v112 = int32(-1)
												return v112
											} else {
												if l0 == int32(0) {
													v112 = int32(4)
													return v112
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v90 | v79<<(uint(int32(6))%32)
													return int32(4)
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
func F_md_do_all_func(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	if l0 == int32(0) {
		return
	} else {
		if l1 == int32(0) {
			return
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if v8 == int32(0) {
				return
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v11 != int32(1) {
					return
				} else {
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v15 != 0 {
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						m.T0[v8].(func(*base.Module, int32, int32, int32, int32))(m, int32(0), v17, v18, v14)
						mBase = m.M
						v20 = m.ExcPending
						if v20 != 0 {
							return
						} else {
							return
						}
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						m.T0[v8].(func(*base.Module, int32, int32, int32, int32))(m, v21, v22, int32(0), v14)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		}
	}
}
func F_mem_root_allocate_dynamic(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v4 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(l2) < base.Ui32(v7) {
		v28 = v4
		return v28
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v11 = v10 + l2
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v14 = F_alloc_root(m, l0, v11*v12)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v9&int32(256) != 0 {
				if v14 == int32(0) {
					v28 = v4
					return v28
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v22 & int32(-257)
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					v34 = v32 * v33
					if v34 != 0 {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						base.MemoryCopy(m, v14, v35, v34)
					} else {
					}
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v39 = v37 * v38
					if v39 != 0 {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						base.MemoryFill(m, v14+v37*v40, int32(0), v39)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v11
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v14
					return int32(0)
				}
			} else {
				if v14 != 0 {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					v34 = v32 * v33
					if v34 != 0 {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						base.MemoryCopy(m, v14, v35, v34)
					} else {
					}
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v39 = v37 * v38
					if v39 != 0 {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						base.MemoryFill(m, v14+v37*v40, int32(0), v39)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v11
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v14
					return int32(0)
				} else {
					v28 = int32(1)
					return v28
				}
			}
		}
	}
}
func F_memchr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	v4 = int32(0)
	if l0&int32(3) == v4 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return int32(0)
L2:
	;
	v128 = v120
	v129 = v121
	goto L28
L3:
	;
	if v75 == int32(0) {
		goto L1
	} else {
		goto L19
	}
L4:
	;
	v73 = l0
	v74 = l2
	v75 = base.B2i32(l2 != v4)
	goto L3
L5:
	;
	if l2 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v15 == l1&int32(255) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v120 = l0
	v121 = l2
	goto L2
L8:
	;
	goto L9
L9:
	;
	v19 = int32(1)
	v20 = l2 - v19
	v21 = int32(0)
	v22 = base.B2i32(v20 != v21)
	v24 = l0 + v19
	if v24&int32(3) == v21 {
		v73 = v24
		v74 = v20
		v75 = v22
		goto L3
	} else {
		goto L10
	}
L10:
	;
	if v20 == int32(0) {
		v73 = v24
		v74 = v20
		v75 = v22
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v31 == l1&int32(255) {
		v120 = v24
		v121 = v20
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v35 = int32(2)
	v36 = l2 - v35
	v37 = int32(0)
	v38 = base.B2i32(v36 != v37)
	v40 = l0 + v35
	if v40&int32(3) == v37 {
		v73 = v40
		v74 = v36
		v75 = v38
		goto L3
	} else {
		goto L13
	}
L13:
	;
	if v36 == int32(0) {
		v73 = v40
		v74 = v36
		v75 = v38
		goto L3
	} else {
		goto L14
	}
L14:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if v47 == l1&int32(255) {
		v120 = v40
		v121 = v36
		goto L2
	} else {
		goto L15
	}
L15:
	;
	v51 = int32(3)
	v52 = l2 - v51
	v53 = int32(0)
	v54 = base.B2i32(v52 != v53)
	v56 = l0 + v51
	if v56&v51 == v53 {
		v73 = v56
		v74 = v52
		v75 = v54
		goto L3
	} else {
		goto L16
	}
L16:
	;
	if v52 == int32(0) {
		v73 = v56
		v74 = v52
		v75 = v54
		goto L3
	} else {
		goto L17
	}
L17:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	if v63 == l1&int32(255) {
		v120 = v56
		v121 = v52
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v67 = int32(4)
	v70 = l2 - v67
	v73 = l0 + v67
	v74 = v70
	v75 = base.B2i32(v70 != int32(0))
	goto L3
L19:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	if v78 == l1&int32(255) {
		v112 = v73
		v113 = v74
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if v113 == int32(0) {
		goto L1
	} else {
		goto L27
	}
L21:
	;
	if base.Ui32(v74) < base.Ui32(int32(4)) {
		v112 = v73
		v113 = v74
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v91 = v73
	v92 = v74
	goto L23
L23:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v96 = v95 ^ l1&int32(255)*int32(16843009)
	v99 = int32(-2139062144)
	if (int32(16843008)-v96|v96)&v99 != v99 {
		v120 = v91
		v121 = v92
		goto L2
	} else {
		goto L25
	}
L24:
	;
	v112 = v104
	v113 = v106
	goto L20
L25:
	;
	v103 = int32(4)
	v104 = v91 + v103
	v106 = v92 - v103
	if base.Ui32(int32(3)) < base.Ui32(v106) {
		v91 = v104
		v92 = v106
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v120 = v112
	v121 = v113
	goto L2
L28:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))))
	if l1&int32(255) == v131 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L1
L30:
	;
	return v128
L31:
	;
	goto L32
L32:
	;
	v134 = int32(1)
	v137 = v129 - v134
	if v137 != 0 {
		v128 = v128 + v134
		v129 = v137
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L29
}
func F_mkdir(m *base.Module, l0 int32) int32 {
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v12 = m.G1
	v14 = v12 + int32(328)
	v17 = F___wasilibc_find_relpath_alloc(m, l0, v7+int32(12), v14, v12+int32(332))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 == int32(-1) {
			v23 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(44)
			v37 = int32(-1)
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v27 = F_strlen(m, v26)
			mBase = m.M
			v28 = m.Wasi_snapshot_preview1.Path_create_directory(m, v17, v26, v27)
			mBase = m.M
			v30 = v28 & int32(65535)
			if v30 != 0 {
				v31 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v30
				v35 = int32(-1)
			} else {
				v35 = int32(0)
			}
			v37 = v35
		}
		m.G0 = v7 + int32(16)
		return v37
	}
}
func F_mp_get_digit_count(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
		return v6
	}
}
func F_myisammrg_parent_open_callback(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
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
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v292 int32
	_ = v292
	v10 = m.G0
	v12 = v10 - int32(720)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v16 = F_strchr(m, l1, int32(47))
	mBase = m.M
	if base.B2i32(v16 != int32(0)) == int32(0) {
		v22 = l0 + int32(1248)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 344, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 348, 4)))
		v26 = F_strmake_root(m, v22, v24, v25)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 420, 4)))
			if base.Ui32(int32(50146)) <= base.Ui32(v31) {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
				v40 = F__Z21filename_to_tablenamePKcPcmb(m, l1, v12+int32(16), int32(192), int32(0))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					if v35 != 0 {
						F_lex_string_casedn_root(m, v12+int32(528), v22, v12+int32(16), v40)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4)))
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 528, 4)))
							if v26 != 0 {
								v76 = v25
							} else {
								v76 = int32(0)
							}
							v230 = v26
							v232 = v74
							v234 = v73
							v235 = v76
							v236 = int32(1)
							if v230 == int32(0) {
								v292 = v236
								m.G0 = v12 + int32(720)
								return v292
							} else {
								if v232 == int32(0) {
									v292 = v236
									m.G0 = v12 + int32(720)
									return v292
								} else {
									v242 = l0 + int32(1248)
									v244 = F_alloc_root(m, v242, int32(32))
									mBase = m.M
									v245 = m.ExcPending
									if v245 != 0 {
										m.ExcPending = 0
										m.G0 = v12
										F__ZSt9terminatev(m)
										mBase = m.M
										v251 = m.ExcPending
										if v251 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v244 == int32(0) {
											v292 = v236
											m.G0 = v12 + int32(720)
											return v292
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 28, 4))) = v234
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 24, 4))) = v232
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 20, 4))) = v235
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 4))) = v230
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 8, 8))) = int64(4294967295)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = int32(0)
											v263 = F_alloc_root(m, v242, int32(8))
											mBase = m.M
											v264 = m.ExcPending
											if v264 != 0 {
												m.ExcPending = 0
												m.G0 = v12
												F__ZSt9terminatev(m)
												mBase = m.M
												v270 = m.ExcPending
												if v270 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v263 == int32(0) {
													v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4))) = v244
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4))) = int32(18584248)
													v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v263
													v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
													v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v282
													v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v284 + int32(1)
												}
												v292 = base.B2i32(v263 == int32(0))
												m.G0 = v12 + int32(720)
												return v292
											}
										}
									}
								}
							}
						}
					} else {
						v50 = F_strmake_root(m, v22, v12+int32(16), v40)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 528, 4))) = v50
							if v50 != 0 {
								v54 = v40
							} else {
								v54 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = v54
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4)))
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 528, 4)))
							if v26 != 0 {
								v76 = v25
							} else {
								v76 = int32(0)
							}
							v230 = v26
							v232 = v74
							v234 = v73
							v235 = v76
							v236 = int32(1)
							if v230 == int32(0) {
								v292 = v236
								m.G0 = v12 + int32(720)
								return v292
							} else {
								if v232 == int32(0) {
									v292 = v236
									m.G0 = v12 + int32(720)
									return v292
								} else {
									v242 = l0 + int32(1248)
									v244 = F_alloc_root(m, v242, int32(32))
									mBase = m.M
									v245 = m.ExcPending
									if v245 != 0 {
										m.ExcPending = 0
										m.G0 = v12
										F__ZSt9terminatev(m)
										mBase = m.M
										v251 = m.ExcPending
										if v251 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v244 == int32(0) {
											v292 = v236
											m.G0 = v12 + int32(720)
											return v292
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 28, 4))) = v234
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 24, 4))) = v232
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 20, 4))) = v235
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 4))) = v230
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 8, 8))) = int64(4294967295)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = int32(0)
											v263 = F_alloc_root(m, v242, int32(8))
											mBase = m.M
											v264 = m.ExcPending
											if v264 != 0 {
												m.ExcPending = 0
												m.G0 = v12
												F__ZSt9terminatev(m)
												mBase = m.M
												v270 = m.ExcPending
												if v270 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v263 == int32(0) {
													v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4))) = v244
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4))) = int32(18584248)
													v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v263
													v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
													v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v282
													v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v284 + int32(1)
												}
												v292 = base.B2i32(v263 == int32(0))
												m.G0 = v12 + int32(720)
												return v292
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				if l1 != 0 {
					v57 = F_strlen(m, l1)
					mBase = m.M
					v58 = v57
				} else {
					v58 = int32(0)
				}
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
				if v60 != 0 {
					F_lex_string_casedn_root(m, v12+int32(528), v22, l1, v58)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4)))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 528, 4)))
						if v26 != 0 {
							v76 = v25
						} else {
							v76 = int32(0)
						}
						v230 = v26
						v232 = v74
						v234 = v73
						v235 = v76
						v236 = int32(1)
						if v230 == int32(0) {
							v292 = v236
							m.G0 = v12 + int32(720)
							return v292
						} else {
							if v232 == int32(0) {
								v292 = v236
								m.G0 = v12 + int32(720)
								return v292
							} else {
								v242 = l0 + int32(1248)
								v244 = F_alloc_root(m, v242, int32(32))
								mBase = m.M
								v245 = m.ExcPending
								if v245 != 0 {
									m.ExcPending = 0
									m.G0 = v12
									F__ZSt9terminatev(m)
									mBase = m.M
									v251 = m.ExcPending
									if v251 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v244 == int32(0) {
										v292 = v236
										m.G0 = v12 + int32(720)
										return v292
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 28, 4))) = v234
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 24, 4))) = v232
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 20, 4))) = v235
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 4))) = v230
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 8, 8))) = int64(4294967295)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = int32(0)
										v263 = F_alloc_root(m, v242, int32(8))
										mBase = m.M
										v264 = m.ExcPending
										if v264 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v270 = m.ExcPending
											if v270 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v263 == int32(0) {
												v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4))) = v244
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4))) = int32(18584248)
												v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v263
												v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
												v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v282
												v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v284 + int32(1)
											}
											v292 = base.B2i32(v263 == int32(0))
											m.G0 = v12 + int32(720)
											return v292
										}
									}
								}
							}
						}
					}
				} else {
					v65 = F_strmake_root(m, v22, l1, v58)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 528, 4))) = v65
						if v65 != 0 {
							v69 = v58
						} else {
							v69 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = v69
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4)))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 528, 4)))
						if v26 != 0 {
							v76 = v25
						} else {
							v76 = int32(0)
						}
						v230 = v26
						v232 = v74
						v234 = v73
						v235 = v76
						v236 = int32(1)
						if v230 == int32(0) {
							v292 = v236
							m.G0 = v12 + int32(720)
							return v292
						} else {
							if v232 == int32(0) {
								v292 = v236
								m.G0 = v12 + int32(720)
								return v292
							} else {
								v242 = l0 + int32(1248)
								v244 = F_alloc_root(m, v242, int32(32))
								mBase = m.M
								v245 = m.ExcPending
								if v245 != 0 {
									m.ExcPending = 0
									m.G0 = v12
									F__ZSt9terminatev(m)
									mBase = m.M
									v251 = m.ExcPending
									if v251 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v244 == int32(0) {
										v292 = v236
										m.G0 = v12 + int32(720)
										return v292
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 28, 4))) = v234
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 24, 4))) = v232
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 20, 4))) = v235
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 4))) = v230
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 8, 8))) = int64(4294967295)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = int32(0)
										v263 = F_alloc_root(m, v242, int32(8))
										mBase = m.M
										v264 = m.ExcPending
										if v264 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v270 = m.ExcPending
											if v270 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v263 == int32(0) {
												v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4))) = v244
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4))) = int32(18584248)
												v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v263
												v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
												v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v282
												v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v284 + int32(1)
											}
											v292 = base.B2i32(v263 == int32(0))
											m.G0 = v12 + int32(720)
											return v292
										}
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v79 = int32(8951523)
		v82 = F_fn_format(m, v12+int32(16), l1, v79, v79, int32(0))
		mBase = m.M
		v83 = m.ExcPending
		if v83 != 0 {
			return int32(0)
		} else {
			v85 = v12 + int32(16)
			v92 = v85
			v93 = v85 - int32(1)
			for {
				v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
				if v95 != int32(47) {
				} else {
					v101 = v92
					v92 = v92 + int32(1)
					v93 = v101
					continue
				}
				if v95 != 0 {
					v101 = v93
					v92 = v92 + int32(1)
					v93 = v101
					continue
				} else {
					break
				}
				break
			}
			v106 = v93 - v85 + int32(1) + (v12 + int32(16))
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 420, 4)))
			if base.Ui32(int32(50106)) <= base.Ui32(v108) {
				v112 = l0 + int32(1248)
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
				v119 = F__Z21filename_to_tablenamePKcPcmb(m, v106, v12+int32(528), int32(192), int32(0))
				mBase = m.M
				v120 = m.ExcPending
				if v120 != 0 {
					return int32(0)
				} else {
					if v114 != 0 {
						F_lex_string_casedn_root(m, v12+int32(8), v112, v12+int32(528), v119)
						mBase = m.M
						v126 = m.ExcPending
						if v126 != 0 {
							return int32(0)
						} else {
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v135 = v127
							v136 = v128
							v137 = int32(1)
							v139 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-v137)), 0, 1))) = uint8(v139)
							v142 = v12 + int32(16)
							v149 = v142
							v150 = v142 - v137
							for {
								v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
								if v152 != int32(47) {
								} else {
									v158 = v149
									v149 = v149 + int32(1)
									v150 = v158
									continue
								}
								if v152 != 0 {
									v158 = v150
									v149 = v149 + int32(1)
									v150 = v158
									continue
								} else {
									break
								}
								break
							}
							v168 = F__Z21filename_to_tablenamePKcPcmb(m, v150-v142+int32(1)+(v12+int32(16)), v12+int32(528), int32(192), int32(0))
							mBase = m.M
							v169 = m.ExcPending
							if v169 != 0 {
								return int32(0)
							} else {
								v175 = F_strmake_root(m, l0+int32(1248), v12+int32(528), v168)
								mBase = m.M
								v176 = m.ExcPending
								if v176 != 0 {
									return int32(0)
								} else {
									if v175 != 0 {
										v177 = v168
									} else {
										v177 = int32(0)
									}
									v230 = v175
									v232 = v135
									v234 = v136
									v235 = v177
									v236 = int32(1)
									if v230 == int32(0) {
										v292 = v236
										m.G0 = v12 + int32(720)
										return v292
									} else {
										if v232 == int32(0) {
											v292 = v236
											m.G0 = v12 + int32(720)
											return v292
										} else {
											v242 = l0 + int32(1248)
											v244 = F_alloc_root(m, v242, int32(32))
											mBase = m.M
											v245 = m.ExcPending
											if v245 != 0 {
												m.ExcPending = 0
												m.G0 = v12
												F__ZSt9terminatev(m)
												mBase = m.M
												v251 = m.ExcPending
												if v251 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v244 == int32(0) {
													v292 = v236
													m.G0 = v12 + int32(720)
													return v292
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 28, 4))) = v234
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 24, 4))) = v232
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 20, 4))) = v235
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 4))) = v230
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 8, 8))) = int64(4294967295)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = int32(0)
													v263 = F_alloc_root(m, v242, int32(8))
													mBase = m.M
													v264 = m.ExcPending
													if v264 != 0 {
														m.ExcPending = 0
														m.G0 = v12
														F__ZSt9terminatev(m)
														mBase = m.M
														v270 = m.ExcPending
														if v270 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v263 == int32(0) {
															v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4))) = v244
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4))) = int32(18584248)
															v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v263
															v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
															v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v282
															v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v284 + int32(1)
														}
														v292 = base.B2i32(v263 == int32(0))
														m.G0 = v12 + int32(720)
														return v292
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v132 = F_strmake_root(m, v112, v12+int32(528), v119)
						mBase = m.M
						v133 = m.ExcPending
						if v133 != 0 {
							return int32(0)
						} else {
							if v132 != 0 {
								v134 = v119
							} else {
								v134 = int32(0)
							}
							v135 = v132
							v136 = v134
							v137 = int32(1)
							v139 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-v137)), 0, 1))) = uint8(v139)
							v142 = v12 + int32(16)
							v149 = v142
							v150 = v142 - v137
							for {
								v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
								if v152 != int32(47) {
								} else {
									v158 = v149
									v149 = v149 + int32(1)
									v150 = v158
									continue
								}
								if v152 != 0 {
									v158 = v150
									v149 = v149 + int32(1)
									v150 = v158
									continue
								} else {
									break
								}
								break
							}
							v168 = F__Z21filename_to_tablenamePKcPcmb(m, v150-v142+int32(1)+(v12+int32(16)), v12+int32(528), int32(192), int32(0))
							mBase = m.M
							v169 = m.ExcPending
							if v169 != 0 {
								return int32(0)
							} else {
								v175 = F_strmake_root(m, l0+int32(1248), v12+int32(528), v168)
								mBase = m.M
								v176 = m.ExcPending
								if v176 != 0 {
									return int32(0)
								} else {
									if v175 != 0 {
										v177 = v168
									} else {
										v177 = int32(0)
									}
									v230 = v175
									v232 = v135
									v234 = v136
									v235 = v177
									v236 = int32(1)
									if v230 == int32(0) {
										v292 = v236
										m.G0 = v12 + int32(720)
										return v292
									} else {
										if v232 == int32(0) {
											v292 = v236
											m.G0 = v12 + int32(720)
											return v292
										} else {
											v242 = l0 + int32(1248)
											v244 = F_alloc_root(m, v242, int32(32))
											mBase = m.M
											v245 = m.ExcPending
											if v245 != 0 {
												m.ExcPending = 0
												m.G0 = v12
												F__ZSt9terminatev(m)
												mBase = m.M
												v251 = m.ExcPending
												if v251 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v244 == int32(0) {
													v292 = v236
													m.G0 = v12 + int32(720)
													return v292
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 28, 4))) = v234
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 24, 4))) = v232
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 20, 4))) = v235
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 4))) = v230
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 8, 8))) = int64(4294967295)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = int32(0)
													v263 = F_alloc_root(m, v242, int32(8))
													mBase = m.M
													v264 = m.ExcPending
													if v264 != 0 {
														m.ExcPending = 0
														m.G0 = v12
														F__ZSt9terminatev(m)
														mBase = m.M
														v270 = m.ExcPending
														if v270 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v263 == int32(0) {
															v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4))) = v244
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4))) = int32(18584248)
															v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v263
															v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
															v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v282
															v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v284 + int32(1)
														}
														v292 = base.B2i32(v263 == int32(0))
														m.G0 = v12 + int32(720)
														return v292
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
			} else {
				v179 = l0 + int32(1248)
				v180 = F_strlen(m, v106)
				mBase = m.M
				v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
				if v182 != 0 {
					F_lex_string_casedn_root(m, v12+int32(528), v179, v106, v180)
					mBase = m.M
					v186 = m.ExcPending
					if v186 != 0 {
						return int32(0)
					} else {
						v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 528, 4)))
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4)))
						v193 = v187
						v194 = v188
						v195 = int32(1)
						v197 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-v195)), 0, 1))) = uint8(v197)
						v200 = v12 + int32(16)
						v207 = v200
						v208 = v200 - v195
						for {
							v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
							if v210 != int32(47) {
							} else {
								v216 = v207
								v207 = v207 + int32(1)
								v208 = v216
								continue
							}
							if v210 != 0 {
								v216 = v208
								v207 = v207 + int32(1)
								v208 = v216
								continue
							} else {
								break
							}
							break
						}
						v221 = v208 - v200 + int32(1) + (v12 + int32(16))
						v222 = F_strlen(m, v221)
						mBase = m.M
						v226 = F_strmake_root(m, l0+int32(1248), v221, v222)
						mBase = m.M
						v227 = m.ExcPending
						if v227 != 0 {
							return int32(0)
						} else {
							if v226 != 0 {
								v228 = v222
							} else {
								v228 = int32(0)
							}
							v230 = v226
							v232 = v193
							v234 = v194
							v235 = v228
							v236 = int32(1)
							if v230 == int32(0) {
								v292 = v236
								m.G0 = v12 + int32(720)
								return v292
							} else {
								if v232 == int32(0) {
									v292 = v236
									m.G0 = v12 + int32(720)
									return v292
								} else {
									v242 = l0 + int32(1248)
									v244 = F_alloc_root(m, v242, int32(32))
									mBase = m.M
									v245 = m.ExcPending
									if v245 != 0 {
										m.ExcPending = 0
										m.G0 = v12
										F__ZSt9terminatev(m)
										mBase = m.M
										v251 = m.ExcPending
										if v251 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v244 == int32(0) {
											v292 = v236
											m.G0 = v12 + int32(720)
											return v292
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 28, 4))) = v234
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 24, 4))) = v232
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 20, 4))) = v235
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 4))) = v230
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 8, 8))) = int64(4294967295)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = int32(0)
											v263 = F_alloc_root(m, v242, int32(8))
											mBase = m.M
											v264 = m.ExcPending
											if v264 != 0 {
												m.ExcPending = 0
												m.G0 = v12
												F__ZSt9terminatev(m)
												mBase = m.M
												v270 = m.ExcPending
												if v270 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v263 == int32(0) {
													v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4))) = v244
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4))) = int32(18584248)
													v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v263
													v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
													v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v282
													v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v284 + int32(1)
												}
												v292 = base.B2i32(v263 == int32(0))
												m.G0 = v12 + int32(720)
												return v292
											}
										}
									}
								}
							}
						}
					}
				} else {
					v190 = F_strmake_root(m, v179, v106, v180)
					mBase = m.M
					v191 = m.ExcPending
					if v191 != 0 {
						return int32(0)
					} else {
						if v190 != 0 {
							v192 = v180
						} else {
							v192 = int32(0)
						}
						v193 = v190
						v194 = v192
						v195 = int32(1)
						v197 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-v195)), 0, 1))) = uint8(v197)
						v200 = v12 + int32(16)
						v207 = v200
						v208 = v200 - v195
						for {
							v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
							if v210 != int32(47) {
							} else {
								v216 = v207
								v207 = v207 + int32(1)
								v208 = v216
								continue
							}
							if v210 != 0 {
								v216 = v208
								v207 = v207 + int32(1)
								v208 = v216
								continue
							} else {
								break
							}
							break
						}
						v221 = v208 - v200 + int32(1) + (v12 + int32(16))
						v222 = F_strlen(m, v221)
						mBase = m.M
						v226 = F_strmake_root(m, l0+int32(1248), v221, v222)
						mBase = m.M
						v227 = m.ExcPending
						if v227 != 0 {
							return int32(0)
						} else {
							if v226 != 0 {
								v228 = v222
							} else {
								v228 = int32(0)
							}
							v230 = v226
							v232 = v193
							v234 = v194
							v235 = v228
							v236 = int32(1)
							if v230 == int32(0) {
								v292 = v236
								m.G0 = v12 + int32(720)
								return v292
							} else {
								if v232 == int32(0) {
									v292 = v236
									m.G0 = v12 + int32(720)
									return v292
								} else {
									v242 = l0 + int32(1248)
									v244 = F_alloc_root(m, v242, int32(32))
									mBase = m.M
									v245 = m.ExcPending
									if v245 != 0 {
										m.ExcPending = 0
										m.G0 = v12
										F__ZSt9terminatev(m)
										mBase = m.M
										v251 = m.ExcPending
										if v251 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v244 == int32(0) {
											v292 = v236
											m.G0 = v12 + int32(720)
											return v292
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 28, 4))) = v234
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 24, 4))) = v232
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 20, 4))) = v235
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 4))) = v230
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 8, 8))) = int64(4294967295)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = int32(0)
											v263 = F_alloc_root(m, v242, int32(8))
											mBase = m.M
											v264 = m.ExcPending
											if v264 != 0 {
												m.ExcPending = 0
												m.G0 = v12
												F__ZSt9terminatev(m)
												mBase = m.M
												v270 = m.ExcPending
												if v270 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v263 == int32(0) {
													v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4))) = v244
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4))) = int32(18584248)
													v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v263
													v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
													v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v282
													v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v284 + int32(1)
												}
												v292 = base.B2i32(v263 == int32(0))
												m.G0 = v12 + int32(720)
												return v292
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
