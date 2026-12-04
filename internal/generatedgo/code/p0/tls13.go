package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_DoTls13ServerHello(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v82 int64
	_ = v82
	var v85 int64
	_ = v85
	var v90 int64
	_ = v90
	var v91 int64
	_ = v91
	var v95 int64
	_ = v95
	var v98 int64
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119, v119__h uint64
	_, _ = v119, v119__h
	var v123, v123__h uint64
	_, _ = v123, v123__h
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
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
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v23 = int32(-173)
	if l0 == int32(0) {
		v538 = v23
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v21 + int32(16)
	return v538
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v26 == int32(0) {
		v538 = v23
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v29 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v29)
	v31 = int32(-328)
	if base.Ui32(l3) < base.Ui32(int32(2)) {
		v538 = v31
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v35 = l1 + v34
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))))
	v38 = int32(base.Ui32(v36) >> (uint(int32(8)) % 32))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v39 != v36&int32(255) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	if base.Ui32(l3) < base.Ui32(int32(35)) {
		v538 = v31
		goto L1
	} else {
		goto L16
	}
L6:
	;
	v69 = F_SendAlert(m, l0, int32(2), int32(70))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L11
	} else {
		goto L15
	}
L7:
	;
	if v38 != int32(3) {
		goto L6
	} else {
		goto L13
	}
L8:
	;
	if base.Ui32(int32(2)) < base.Ui32(v38) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v45&int32(16384) == int32(0) {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v50 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v50)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 497, 1))) = uint8(v50)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v45 & int32(-2097153)
	v57 = F_DoServerHello(m, l0, l1, l2, l3)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	v538 = v57
	goto L1
L13:
	;
	if v39 == v36&int32(255) {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	goto L6
L15:
	;
	v538 = int32(-326)
	goto L1
L16:
	;
	v75 = v35 + int32(2)
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
	v77 = int32(18536576)
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18536576, 0, 8)))
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(18))), 0, 8)))
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18536592, 0, 8)))
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(10))), 0, 8)))
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18536576, 8, 8)))
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(26))), 0, 8)))
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18536600, 0, 8)))
	if v76^v78|(v82^v85)|(v90^v91|(v95^v98)) != int64(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	base.Simd_p_fx39(m, v75, v116)
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(34))), 0, 1))))
	if base.Ui32(l3) < base.Ui32(v128+int32(35)) {
		v538 = v31
		goto L1
	} else {
		goto L27
	}
L18:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	v116 = v26
	v117 = v104
	goto L17
L19:
	;
	goto L20
L20:
	;
	v105 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v105)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4)))
	if v107&int32(16) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v538 = int32(-326)
	goto L1
L22:
	;
	goto L23
L23:
	;
	if v107&int32(128) != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v538 = int32(-395)
	goto L1
L25:
	;
	goto L26
L26:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v116 = v114
	v117 = int32(6)
	goto L17
L27:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v134 = v132 | int32(262144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v134
	if base.Ui32(l3) < base.Ui32(v128+int32(38)) {
		v538 = v31
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v140 = v34 + int32(35)
	v141 = v140 + v128
	v142 = l1 + v141
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))) = uint8(v143)
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(1))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))) = uint8(v147)
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	if v149 == int32(6) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(2))), 0, 1))))
	if v169 != 0 {
		goto L36
	} else {
		goto L37
	}
L30:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 1))) = uint8(v147)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 819, 1))) = uint8(v143)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 1))))
	if v154&int32(128) == int32(0) {
		goto L29
	} else {
		goto L33
	}
L33:
	;
	v159 = int32(-425)
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 819, 1))))
	if v160 != v143&int32(255) {
		v538 = v159
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 1))))
	if v164 != v147 {
		v538 = v159
		goto L1
	} else {
		goto L35
	}
L35:
	;
	goto L29
L36:
	;
	v538 = int32(-425)
	goto L1
L37:
	;
	goto L38
L38:
	;
	v172 = v141 + int32(3)
	v173 = v172 - v34
	if base.Ui32(l3) < base.Ui32(v173+int32(2)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	if v132&int32(16384) == int32(0) {
		v538 = int32(-328)
		goto L1
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v203 = l0 + int32(494)
	if base.Ui32(l3) <= base.Ui32(v173) {
		goto L51
	} else {
		goto L52
	}
L42:
	;
	v182 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v182)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 497, 1))) = uint8(v182)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v186 & int32(-16385)
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))))
	if base.Ui32(v38) < base.Ui32(v190) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v194 = F_SendAlert(m, l0, int32(2), int32(70))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L11
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v134 & int32(-2097153)
	v200 = F_DoServerHello(m, l0, l1, l2, l3)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L11
	} else {
		goto L47
	}
L46:
	;
	v538 = int32(-326)
	goto L1
L47:
	;
	v538 = v200
	goto L1
L48:
	;
	v538 = int32(-326)
	goto L1
L49:
	;
	v532 = F_SendAlert(m, l0, int32(2), int32(70))
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L11
	} else {
		goto L149
	}
L50:
	;
	v296 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 2))) = uint16(v296)
	v299 = v21 + int32(4)
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))))
	v301 = int32(3)
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 1, 1))))
	goto L77
L51:
	;
	v205 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v205)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v117)
	v291 = v172
	goto L50
L52:
	;
	goto L53
L53:
	;
	v210 = v141 + int32(5)
	v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v172)), 0, 2))))
	v213 = int32(8)
	v217 = v212<<(uint(v213)%32) | int32(base.Ui32(v212)>>(uint(v213)%32))
	v219 = v217 & int32(65535)
	if base.Ui32(l3) < base.Ui32(v210-v34+v219) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v538 = int32(-328)
	goto L1
L55:
	;
	goto L56
L56:
	;
	v223 = l1 + v210
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	v227 = F_TLSX_ParseVersion(m, l0, v223, v219, v224, v21+int32(8))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L11
	} else {
		goto L57
	}
L57:
	;
	if v227 != 0 {
		v538 = v227
		goto L1
	} else {
		goto L58
	}
L58:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v229 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v232&int32(16384) == int32(0) {
		goto L49
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v253 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v117)
	if v217&int32(65535) == int32(0) {
		v291 = v210
		goto L50
	} else {
		goto L70
	}
L62:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 803, 1))))
	if v237&int32(8) != 0 {
		goto L48
	} else {
		goto L63
	}
L63:
	;
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))))
	if v232&int32(4194304) == int32(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v38)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v232 & int32(-2097153)
	goto L61
L65:
	;
	if base.Ui32(v240) <= base.Ui32(v38) {
		goto L64
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	if base.Ui32(v240) < base.Ui32(v38) {
		goto L49
	} else {
		goto L69
	}
L68:
	;
	goto L49
L69:
	;
	goto L64
L70:
	;
	v260 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 6, 2))) = uint16(v260)
	v263 = v21 + int32(6)
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
	v265 = int32(3)
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 1, 1))))
	goto L72
L71:
	;
	v291 = v210 + v219
	goto L50
L72:
	;
	if base.B2i32(v264 == v265)&base.B2i32(base.Ui32(v265) < base.Ui32(v267)) == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	v277 = F_TLSX_Parse(m, l0, v223, v217&int32(65535), v275, int32(0))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L11
	} else {
		goto L74
	}
L74:
	;
	if v277 != 0 {
		v538 = v277
		goto L1
	} else {
		goto L75
	}
L75:
	;
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	if v279 != int32(6) {
		goto L71
	} else {
		goto L76
	}
L76:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4))) = v282&int32(-137) | int32(128)
	goto L71
L77:
	;
	if base.B2i32(v300 == v301)&base.B2i32(base.Ui32(v301) < base.Ui32(v303)) != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v291
	goto L80
L79:
	;
	goto L80
L80:
	;
	v308 = l1 + v140
	v309 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v309)
	v311 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2, 2))) = uint16(v311)
	v314 = v21 + int32(2)
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 1))))
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 1, 1))))
	goto L81
L81:
	;
	if base.B2i32(v315 == v309)&base.B2i32(base.Ui32(v309) < base.Ui32(v318)) == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 116, 1))) = uint8(v128)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 116, 1))))
	if base.Ui32(int32(33)) <= base.Ui32(v327) {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	goto L84
L84:
	;
	v352 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v352)
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 100, 1))))
	if v355 != v128 {
		goto L99
	} else {
		goto L100
	}
L85:
	;
	v330 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 116, 1))) = uint8(v330)
	v538 = int32(-328)
	goto L1
L86:
	;
	goto L87
L87:
	;
	if v327 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	if v343&int32(4194304) != 0 {
		goto L95
	} else {
		goto L96
	}
L89:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v343 = v335
	goto L88
L90:
	;
	goto L91
L91:
	;
	if v327 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	base.MemoryCopy(m, v326+int32(84), v308, v327)
	goto L94
L93:
	;
	goto L94
L94:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v341 = v339 | int32(262144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v341
	v343 = v341
	goto L88
L95:
	;
	v348 = int32(-3)
	goto L97
L96:
	;
	v348 = int32(3)
	goto L97
L97:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 497, 1))) = uint8(v348)
	v350 = F_DoServerHello(m, l0, l1, l2, l3)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L11
	} else {
		goto L98
	}
L98:
	;
	v538 = v350
	goto L1
L99:
	;
	v538 = int32(-425)
	goto L1
L100:
	;
	goto L101
L101:
	;
	if v128 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
	v404 = F_GetCipherSpec(m, v395&int32(3), v398, v399, l0+int32(498), l0+int32(800))
	mBase = m.M
	if v404 != 0 {
		goto L115
	} else {
		goto L116
	}
L103:
	;
	v362 = int32(0)
	if v128 == v362 {
		v386 = v362
		goto L105
	} else {
		goto L106
	}
L104:
	;
	if v386 == int32(0) {
		goto L102
	} else {
		goto L113
	}
L105:
	;
	goto L104
L106:
	;
	v367 = v354 + int32(68)
	v368 = v308
	v369 = v128
	goto L107
L107:
	;
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))))
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 1))))
	if v373 == v374 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v386 = v373 - v374
	goto L105
L109:
	;
	v376 = int32(1)
	v381 = v369 - v376
	if v381 != 0 {
		v367 = v367 + v376
		v368 = v368 + v376
		v369 = v381
		goto L107
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	goto L108
L112:
	;
	v386 = v362
	goto L105
L113:
	;
	v538 = int32(-425)
	goto L1
L114:
	;
	if v404 != 0 {
		v538 = v404
		goto L1
	} else {
		goto L121
	}
L115:
	;
	goto L114
L116:
	;
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v405 != int32(3) {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if v408 == int32(0) {
		goto L115
	} else {
		goto L118
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v413 | int32(524288)
	if v408 == int32(1) {
		goto L115
	} else {
		goto L119
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v413 | int32(1572864)
	if base.Ui32(v408) < base.Ui32(int32(4)) {
		goto L115
	} else {
		goto L120
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v413 | int32(3670016)
	goto L115
L121:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
	if v429 != int32(19) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v538 = int32(-425)
	goto L1
L123:
	;
	goto L124
L124:
	;
	v433 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 14, 1))) = uint8(v433)
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 15, 1))) = uint8(v435)
	v439 = v21 + int32(14)
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v444 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	if v486 == int32(0) {
		v538 = int32(-425)
		goto L1
	} else {
		goto L138
	}
L126:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 116, 4)))
	v449 = v448
	goto L128
L127:
	;
	v449 = v444
	goto L128
L128:
	;
	v450 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 2))))
	if v450 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))))
	v457 = int32(0)
	goto L132
L130:
	;
	goto L131
L131:
	;
	v486 = int32(0)
	goto L125
L132:
	;
	v461 = v457 + (v449 + int32(4))
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
	if v462 != v454 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	goto L131
L134:
	;
	v471 = (v457 + int32(2)) & int32(65535)
	if base.Ui32(v471) < base.Ui32(v450) {
		v457 = v471
		goto L132
	} else {
		goto L137
	}
L135:
	;
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 1, 1))))
	v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 1, 1))))
	if v464 != v465 {
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v486 = int32(1)
	goto L125
L137:
	;
	goto L133
L138:
	;
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	if v489 == int32(2) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v492 & int32(-32769)
	v496 = int32(-428)
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v498 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 212, 2))))
	if v498 == int32(0) {
		v538 = v496
		goto L1
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 811, 1))))
	if v511&int32(8) == int32(0) {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 811, 1))))
	if v501&int32(16) == int32(0) {
		v538 = v496
		goto L1
	} else {
		goto L143
	}
L143:
	;
	v506 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v506)
	v508 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v508)
	v538 = int32(0)
	goto L1
L144:
	;
	v518 = F_SendAlert(m, l0, int32(2), int32(47))
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L11
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	v521 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v521)
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v523 | int32(2097152)
	v527 = F_RestartHandshakeHash(m, l0)
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L11
	} else {
		goto L148
	}
L147:
	;
	v538 = int32(-428)
	goto L1
L148:
	;
	v538 = v527
	goto L1
L149:
	;
	goto L48
}
