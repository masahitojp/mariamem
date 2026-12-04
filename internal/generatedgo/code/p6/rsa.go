package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_RsaFunctionCheckIn(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v163 int64
	_ = v163
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int64
	_ = v196
	var v197 int64
	_ = v197
	var v199 int64
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int64
	_ = v206
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v506 int32
	_ = v506
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v533 int32
	_ = v533
	var v545 int32
	_ = v545
	var v555 int32
	_ = v555
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v593 int32
	_ = v593
	var v598 int32
	_ = v598
	var v612 int32
	_ = v612
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v646 int32
	_ = v646
	var v654 int32
	_ = v654
	v9 = m.G0
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v12 = v10 << (uint(int32(3)) % 32)
	v17 = v9 - (v12+int32(27))&int32(1048560)
	m.G0 = v17
	v20 = v12 + int32(12)
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	base.MemoryFill(m, v17, int32(0), v20)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v24 = int32(1)
	v27 = v10<<(uint(v24)%32) | v24
	v29 = int32(-98)
	if v17 == int32(0) {
		v44 = v29
		goto L6
	} else {
		goto L7
	}
L4:
	;
	if v17 != 0 {
		goto L150
	} else {
		goto L151
	}
L5:
	;
	if v44 != 0 {
		v640 = int32(-110)
		goto L4
	} else {
		goto L9
	}
L6:
	;
	goto L5
L7:
	;
	if base.Ui32(int32(512)) < base.Ui32(v27-int32(1)) {
		v44 = v29
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v36 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v36
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))) = uint8(v36)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 2))) = uint16(v27)
	v44 = v36
	goto L6
L9:
	;
	v51 = m.G0
	v53 = v51 - int32(16)
	v54 = int32(-98)
	if v17 == int32(0) {
		v237 = v54
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if l3 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L11:
	;
	goto L10
L12:
	;
	if l1 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v58 = l0
	goto L15
L14:
	;
	v58 = int32(1)
	goto L15
L15:
	;
	if v58 == int32(0) {
		v237 = v54
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 2))))
	if base.Ui32(v61<<(uint(int32(2))%32)) < base.Ui32(l1) {
		v237 = v54
		goto L11
	} else {
		goto L17
	}
L17:
	;
	v66 = l1 + int32(3)
	v68 = int32(base.Ui32(v66) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v68)
	v71 = l1 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l1) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v79 = v66
	v83 = v17 + int32(8)
	goto L21
L19:
	;
	v113 = v71
	goto L20
L20:
	;
	v117 = int32(0)
	if v117 <= v113 {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v79-int32(7))), 0, 4)))
	v94 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(base.Ui32((v88^base.I32_rotr(v88, int32(16)))&int32(-16711936))>>(uint(v94)%32)) ^ base.I32_rotr(v88, v94)
	v100 = int32(4)
	v103 = v79 - v100
	if base.Ui32(int32(6)) < base.Ui32(v103) {
		v79 = v103
		v83 = v83 + v100
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v113 = v103 - int32(4)
	goto L20
L23:
	;
	goto L22
L24:
	;
	v121 = v17 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v68<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v113 - int32(1) {
	case 0:
		goto L28
	case 1:
		goto L29
	default:
		goto L27
	}
L25:
	;
	v146 = v68
	goto L26
L26:
	;
	v147 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))) = uint16(v147)
	v150 = v146 & v147
	if v150 == int32(0) {
		v230 = v117
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v71)), 0, 1))) = uint8(v142)
	v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	v146 = v144
	goto L26
L28:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v121-int32(2))), 0, 1))) = uint8(v139)
	goto L27
L29:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v121-int32(3))), 0, 1))) = uint8(v134)
	goto L28
L30:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v230)
	v237 = int32(0)
	goto L11
L31:
	;
	if v146&int32(1) != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
	v159 = v150 - int32(1)
	v163 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(8)+v159<<(uint(int32(2))%32))), 0, 4))))
	v169 = v155 & base.I32_wrap_i64(int64(base.Ui64(v163-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))) = uint16(v169)
	v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
	v173 = v159
	v174 = v171 + v146
	goto L34
L33:
	;
	v173 = v150
	v174 = v146
	goto L34
L34:
	;
	if v146&int32(65535) == int32(1) {
		v230 = v174
		goto L30
	} else {
		goto L35
	}
L35:
	;
	v179 = int32(2)
	v187 = v17 + v173<<(uint(v179)%32)
	v189 = v173 + v179
	v191 = v174
	goto L36
L36:
	;
	v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
	v196 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(4))), 0, 4))))
	v197 = int64(1)
	v199 = int64(32)
	v202 = v193 & base.I32_wrap_i64(int64(base.Ui64(v196-v197)>>(uint(v199)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))) = uint16(v202)
	v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
	v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
	v206 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))))
	v212 = v205 & base.I32_wrap_i64(int64(base.Ui64(v206-v197)>>(uint(v199)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))) = uint16(v212)
	v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
	v218 = v216 + (v204 + v191)
	v219 = int32(2)
	v220 = v189 - v219
	if v219 < v220 {
		v187 = v187 - int32(8)
		v189 = v220
		v191 = v218
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v230 = v218
	goto L30
L38:
	;
	goto L37
L39:
	;
	v283 = int32(1)
	v284 = int32(0)
	v289 = int32(-98)
	if v17 == v284 {
		v533 = v289
		goto L66
	} else {
		goto L67
	}
L40:
	;
	if v237 == int32(0) {
		goto L39
	} else {
		goto L61
	}
L41:
	;
	if v237 != 0 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v245 = int32(1)
	v247 = int32(-1)
	if v17 == int32(0) {
		v270 = v247
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if v273 == int32(1) {
		goto L39
	} else {
		goto L60
	}
L44:
	;
	v273 = v270
	goto L43
L45:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))))
	if v250 == int32(1) {
		v270 = v247
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v253 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if base.Ui32(int32(1)) < base.Ui32(v253) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v273 = int32(1)
	goto L43
L48:
	;
	goto L49
L49:
	;
	if v253 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	goto L53
L51:
	;
	goto L52
L52:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if base.Ui32(v245) < base.Ui32(v263) {
		v270 = int32(1)
		goto L44
	} else {
		goto L56
	}
L53:
	;
	goto L55
L55:
	;
	v273 = int32(-1)
	goto L43
L56:
	;
	if base.Ui32(v263) < base.Ui32(v245) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v268 = int32(-1)
	goto L59
L58:
	;
	v268 = int32(0)
	goto L59
L59:
	;
	v270 = v268
	goto L44
L60:
	;
	v640 = int32(-253)
	goto L4
L61:
	;
	if v237 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v281 = int32(-111)
	goto L64
L63:
	;
	v281 = int32(0)
	goto L64
L64:
	;
	v640 = v281
	goto L4
L65:
	;
	if v545 != 0 {
		v640 = int32(-115)
		goto L4
	} else {
		goto L119
	}
L66:
	;
	v545 = v533
	goto L65
L67:
	;
	if v17 == int32(0) {
		v533 = v289
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v294 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))))
	switch v295 {
	case 0:
		goto L71
	case 1:
		goto L70
	default:
		goto L69
	}
L69:
	;
	if base.Ui32(v294&int32(65535)) <= base.Ui32(int32(1)) {
		goto L93
	} else {
		goto L94
	}
L70:
	;
	v397 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 2))))
	if base.Ui32(v397) < base.Ui32(v294&int32(65535)) {
		v533 = v289
		goto L66
	} else {
		goto L91
	}
L71:
	;
	v296 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 2))))
	if base.Ui32(v296) <= base.Ui32(v294&int32(65535)) {
		v533 = v289
		goto L66
	} else {
		goto L72
	}
L72:
	;
	v300 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))) = uint8(v300)
	v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if v302 == v300 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v283
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(int32(1))
	v545 = int32(0)
	goto L65
L74:
	;
	goto L75
L75:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v302)
	v312 = v283 + v310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v312
	if base.Ui32(v310) <= base.Ui32(v312) {
		v367 = v284
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v369 = int32(0)
	if v17 == v17 {
		v533 = v369
		goto L66
	} else {
		goto L86
	}
L77:
	;
	v315 = int32(1)
	v316 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if base.Ui32(v316) < base.Ui32(int32(2)) {
		v345 = v316
		v346 = v315
		goto L78
	} else {
		goto L79
	}
L78:
	;
	if v345 != v346 {
		v367 = v346
		goto L76
	} else {
		goto L84
	}
L79:
	;
	v323 = int32(12)
	v326 = v315
	goto L80
L80:
	;
	v328 = v17 + v323
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	v332 = v330 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4))) = v332
	v334 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if v332 != 0 {
		v345 = v334
		v346 = v326
		goto L78
	} else {
		goto L82
	}
L81:
	;
	v345 = v334
	v346 = v338
	goto L78
L82:
	;
	v338 = v326 + int32(1)
	if base.Ui32(v338) < base.Ui32(v334) {
		v323 = v323 + int32(4)
		v326 = v338
		goto L80
	} else {
		goto L83
	}
L83:
	;
	goto L81
L84:
	;
	v349 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 2))))
	if base.Ui32(v349) <= base.Ui32(v346) {
		v533 = v289
		goto L66
	} else {
		goto L85
	}
L85:
	;
	v351 = int32(1)
	v352 = v302 + v351
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v352)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(8)+v346<<(uint(int32(2))%32))), 0, 4))) = v351
	v367 = v346
	goto L76
L86:
	;
	v372 = v367 + int32(1)
	v373 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if base.Ui32(v373) <= base.Ui32(v372) {
		v533 = v369
		goto L66
	} else {
		goto L87
	}
L87:
	;
	v382 = v367<<(uint(int32(2))%32) + int32(12)
	v384 = v372
	goto L88
L88:
	;
	v387 = v17 + v382
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4))) = v389
	v394 = v384 + int32(1)
	v395 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if base.Ui32(v394) < base.Ui32(v395) {
		v382 = v382 + int32(4)
		v384 = v394
		goto L88
	} else {
		goto L90
	}
L89:
	;
	v533 = v369
	goto L66
L90:
	;
	goto L89
L91:
	;
	goto L69
L92:
	;
	v521 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))) = uint8(v521)
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(base.B2i32(v283 != v524))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v283 - v524
	v533 = v521
	goto L66
L93:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if base.Ui32(v405) <= base.Ui32(v283) {
		goto L92
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v407 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))) = uint8(v407)
	v409 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v409)
	if v409 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	goto L95
L97:
	;
	v413 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v413
	v545 = v413
	goto L65
L98:
	;
	goto L99
L99:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v416 - v283
	if base.Ui32(v283) <= base.Ui32(v416) {
		v459 = int32(1)
		goto L100
	} else {
		goto L101
	}
L100:
	;
	if v17 == v17 {
		goto L108
	} else {
		goto L109
	}
L101:
	;
	v421 = int32(2)
	v422 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if base.Ui32(v422) < base.Ui32(v421) {
		v459 = v421
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v431 = int32(12)
	v432 = int32(1)
	goto L103
L103:
	;
	v435 = v17 + v431
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4))) = v437 - int32(1)
	if v437 != 0 {
		v448 = v432
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v459 = v448 + int32(1)
	goto L100
L105:
	;
	goto L104
L106:
	;
	v444 = v432 + int32(1)
	v445 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if base.Ui32(v444) < base.Ui32(v445) {
		v431 = v431 + int32(4)
		v432 = v444
		goto L103
	} else {
		goto L107
	}
L107:
	;
	v448 = v444
	goto L105
L108:
	;
	v498 = v409<<(uint(int32(2))%32) + v17 + int32(4)
	v501 = v409
	goto L115
L109:
	;
	v461 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if base.Ui32(v461) <= base.Ui32(v459) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v471 = v459<<(uint(int32(2))%32) + int32(8)
	v472 = v459
	goto L111
L111:
	;
	v475 = v17 + v471
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 4))) = v477
	v482 = v472 + int32(1)
	v483 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if base.Ui32(v482) < base.Ui32(v483) {
		v471 = v471 + int32(4)
		v472 = v482
		goto L111
	} else {
		goto L113
	}
L112:
	;
	goto L108
L113:
	;
	goto L112
L114:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v517)
	v545 = int32(0)
	goto L65
L115:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 4)))
	if v506 != 0 {
		v517 = v501
		goto L114
	} else {
		goto L117
	}
L116:
	;
	v517 = int32(0)
	goto L114
L117:
	;
	if base.B2i32(v501 < int32(2)) == int32(0) {
		v498 = v498 - int32(4)
		v501 = v501 - int32(1)
		goto L115
	} else {
		goto L118
	}
L118:
	;
	goto L116
L119:
	;
	if v17 == l2 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	if v635 != int32(-1) {
		goto L146
	} else {
		goto L147
	}
L121:
	;
	v635 = int32(0)
	goto L120
L122:
	;
	goto L123
L123:
	;
	v555 = int32(-1)
	if v17 == int32(0) {
		v624 = v555
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v635 = v624
	goto L120
L125:
	;
	if l2 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v635 = int32(1)
	goto L120
L127:
	;
	goto L128
L128:
	;
	v561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))))
	v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if base.Ui32(v562) < base.Ui32(v561) {
		v624 = v555
		goto L124
	} else {
		goto L129
	}
L129:
	;
	v564 = int32(1)
	if base.Ui32(v561) < base.Ui32(v562) {
		v624 = v564
		goto L124
	} else {
		goto L130
	}
L130:
	;
	v566 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	v567 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(v567) < base.Ui32(v566) {
		v612 = v564
		goto L131
	} else {
		goto L132
	}
L131:
	;
	if v561 == int32(1) {
		goto L143
	} else {
		goto L144
	}
L132:
	;
	if base.Ui32(v566) < base.Ui32(v567) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v612 = int32(-1)
	goto L131
L134:
	;
	v570 = int32(0)
	if v566 == v570 {
		v612 = v570
		goto L131
	} else {
		goto L135
	}
L135:
	;
	v578 = v566<<(uint(int32(2))%32) + int32(4)
	v581 = v17 + v578
	v582 = l2 + v578
	v587 = v566 + int32(1)
	goto L136
L136:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 4)))
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 0, 4)))
	if base.Ui32(v589) < base.Ui32(v588) {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	v612 = v570
	goto L131
L138:
	;
	v612 = int32(1)
	goto L131
L139:
	;
	goto L140
L140:
	;
	if base.Ui32(v588) < base.Ui32(v589) {
		goto L133
	} else {
		goto L141
	}
L141:
	;
	v593 = int32(4)
	v598 = v587 - int32(1)
	if int32(2) <= v598 {
		v581 = v581 - v593
		v582 = v582 - v593
		v587 = v598
		goto L136
	} else {
		goto L142
	}
L142:
	;
	goto L137
L143:
	;
	v620 = int32(0) - v612
	goto L145
L144:
	;
	v620 = v612
	goto L145
L145:
	;
	v624 = v620
	goto L124
L146:
	;
	v638 = int32(-253)
	goto L148
L147:
	;
	v638 = int32(0)
	goto L148
L148:
	;
	v640 = v638
	goto L4
L149:
	;
	m.G0 = v9
	return v640
L150:
	;
	v642 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if v642 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L151:
	;
	goto L152
L152:
	;
	goto L149
L153:
	;
	v654 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v654)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v654
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))) = uint8(v654)
	goto L152
L154:
	;
	v646 = v642 << (uint(int32(2)) % 32)
	if v646 == int32(0) {
		goto L153
	} else {
		goto L155
	}
L155:
	;
	base.MemoryFill(m, v17+int32(8), int32(0), v646)
	goto L153
}
func F_VerifyRsaSign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v14
	v16 = int32(-173)
	if l1 == v14 {
		v148 = v16
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v148
L2:
	;
	if l3 == int32(0) {
		v148 = v16
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(int32(1024)) < base.Ui32(l2) {
		v148 = int32(-132)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l5 == int32(8) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	if base.Ui32(int32(2)) < base.Ui32(l6-int32(4)) {
		v148 = int32(-173)
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v109 = F_wc_RsaSSL_VerifyInline(m, l1, l2, v12+int32(12), l7)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L9
	} else {
		goto L37
	}
L8:
	;
	v34 = l6 + int32(2)
	v37 = F_wc_RsaPSS_VerifyInline(m, l1, l2, v12+int32(12), v34, l6-int32(3), l7)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v37 <= int32(0) {
		v148 = v37
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v44 = int32(0)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if l7 == v44 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v105 = F_wc_RsaPSS_CheckPadding_ex2(m, l3, l4, v45, v37, v34, int32(-1), v104, v104)
	mBase = m.M
	goto L33
L13:
	;
	v104 = int32(0)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 2))))
	if v53 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v104 = int32(0)
	goto L12
L17:
	;
	goto L18
L18:
	;
	v66 = v53<<(uint(int32(2))%32) + l7 + int32(4)
	v68 = v53 << (uint(int32(5)) % 32)
	v69 = v53 + int32(1)
	goto L20
L19:
	;
	if base.Ui32(v70) <= base.Ui32(int32(65535)) {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if v70 != 0 {
		goto L19
	} else {
		goto L22
	}
L21:
	;
	v104 = int32(0)
	goto L12
L22:
	;
	v76 = v69 - int32(1)
	if int32(2) <= v76 {
		v66 = v66 - int32(4)
		v68 = v68 - int32(32)
		v69 = v76
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v104 = v68 - base.I32_clz(v70)
	goto L12
L25:
	;
	goto L26
L26:
	;
	if int32(0) <= v70 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v87 = v70
	v88 = v68
	goto L30
L28:
	;
	v98 = v68
	goto L29
L29:
	;
	v104 = v98
	goto L12
L30:
	;
	v90 = int32(1)
	v91 = v88 - v90
	v93 = v87 << (uint(v90) % 32)
	if int32(0) <= v93 {
		v87 = v93
		v88 = v91
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v98 = v91
	goto L29
L32:
	;
	goto L31
L33:
	;
	if v105 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v106 = int32(-329)
	goto L36
L35:
	;
	v106 = v44
	goto L36
L36:
	;
	v148 = v106
	goto L1
L37:
	;
	if v109 <= int32(0) {
		v148 = v109
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v114 = int32(-403)
	if v109 != l4 {
		v148 = v114
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v115 == int32(0) {
		v148 = v114
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v119 = int32(0)
	if l4 == v119 {
		v144 = v119
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v144 != 0 {
		goto L50
	} else {
		goto L51
	}
L42:
	;
	goto L41
L43:
	;
	v125 = l3
	v126 = v115
	v127 = l4
	goto L44
L44:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	if v131 == v132 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v144 = v131 - v132
	goto L42
L46:
	;
	v134 = int32(1)
	v139 = v127 - v134
	if v139 != 0 {
		v125 = v125 + v134
		v126 = v126 + v134
		v127 = v139
		goto L44
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	goto L45
L49:
	;
	v144 = v119
	goto L42
L50:
	;
	v147 = int32(-403)
	goto L52
L51:
	;
	v147 = v119
	goto L52
L52:
	;
	v148 = v147
	goto L1
}
func F__RsaPrivateKeyDecode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	v7 = m.G0
	v9 = v7 - int32(304)
	m.G0 = v9
	v11 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v11)
	if l0 == int32(0) {
		v212 = int32(0)
		base.MemoryFill(m, v9+int32(16), v212, int32(280))
		v219 = int32(-173)
		v220 = base.B2i32(l2 != v212)
		v221 = int32(1)
	} else {
		if l1 == int32(0) {
			v212 = int32(0)
			base.MemoryFill(m, v9+int32(16), v212, int32(280))
			v219 = int32(-173)
			v220 = base.B2i32(l2 != v212)
			v221 = int32(1)
		} else {
			if l2 == int32(0) {
				v212 = int32(0)
				base.MemoryFill(m, v9+int32(16), v212, int32(280))
				v219 = int32(-173)
				v220 = base.B2i32(l2 != v212)
				v221 = int32(1)
			} else {
				v21 = int32(0)
				v24 = m.G0
				v26 = v24 - int32(288)
				m.G0 = v26
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 31, 1))) = uint8(v21)
				if l0 == v21 {
				} else {
					if l1 == int32(0) {
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4))) = v35
						v38 = v26 + int32(32)
						v39 = int32(0)
						base.MemoryFill(m, v38, v39, int32(252))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4))) = int32(3)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4))) = int32(2)
						v46 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 1))) = uint8(v46)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 4))) = v26 + int32(31)
						v58 = F_GetASN_Items(m, int32(15940496), v38, int32(9), v46, l0, v26+int32(24), l3)
						mBase = m.M
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 31, 1))))
						if base.Ui32(v46) < base.Ui32(v61) {
							v64 = int32(-140)
						} else {
							v64 = v39
						}
						if v58 != 0 {
							v65 = v58
						} else {
							v65 = v64
						}
						if v65 != 0 {
						} else {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 136, 4)))
							if v58 != 0 {
								v68 = int32(9)
							} else {
								v68 = v67
							}
							if v68 <= int32(2058777634) {
								switch v68 - int32(2025223203) {
								case 0:
									v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 197, 1))))
									if v83 == int32(0) {
									} else {
										v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 169, 1))))
										if v86 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4))) = v68
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v131 - l0
											v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 4)))
										} else {
										}
									}
								case 1, 2, 3, 4:
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4))) = v68
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 236, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v131 - l0
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 4)))
								case 5:
									v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 225, 1))))
									if v90 == int32(0) {
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 197, 1))))
										if v95 != 0 {
											v96 = int32(-140)
										} else {
											v96 = int32(0)
										}
										if v96 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4))) = v68
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v131 - l0
											v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 4)))
										} else {
										}
									} else {
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 200, 4)))
										v100 = l0 + v99
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 204, 4)))
										v111 = F_DecodeRsaPssParams(m, v100, v101+(v102-v100), v26+int32(20), v26+int32(16), v26+int32(12))
										mBase = m.M
										if v111 != 0 {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4))) = v68
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v131 - l0
											v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 4)))
										}
									}
								default:
									if v68 != int32(826901527) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4))) = v68
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 236, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v131 - l0
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 4)))
									} else {
										v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 197, 1))))
										if v116 != 0 {
											v117 = int32(-140)
										} else {
											v117 = int32(0)
										}
										if v117 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4))) = v68
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v131 - l0
											v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 4)))
										} else {
										}
									}
								}
							} else {
								if v68 == int32(2058777635) {
									v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 197, 1))))
									v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 169, 1))))
									if v122|v123 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4))) = v68
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 236, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v131 - l0
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 4)))
									} else {
									}
								} else {
									if v68 != int32(2140104148) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4))) = v68
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 236, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v131 - l0
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 4)))
									} else {
										v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 197, 1))))
										v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 169, 1))))
										if v77|v78 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4))) = v68
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v131 - l0
											v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 4)))
										} else {
										}
									}
								}
							}
						}
					}
				}
				m.G0 = v26 + int32(288)
				base.MemoryFill(m, v9+int32(16), int32(0), int32(280))
				v146 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 1))) = uint8(v146)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = v9 + int32(15)
				if l2 != 0 {
					v151 = int32(8)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 1))) = uint8(v151)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 1))) = uint8(v151)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 1))) = uint8(v151)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 180, 1))) = uint8(v151)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 208, 1))) = uint8(v151)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 236, 1))) = uint8(v151)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 264, 1))) = uint8(v151)
					v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = l2 + v166
					v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536612, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 108, 4))) = l2 + v170
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536616, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = l2 + v174
					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536620, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 164, 4))) = l2 + v178
					v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536624, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 4))) = l2 + v182
					v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536628, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 220, 4))) = l2 + v186
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 292, 1))) = uint8(v151)
					v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536632, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 248, 4))) = l2 + v192
					v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536636, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 276, 4))) = l2 + v196
				} else {
				}
				v205 = int32(1)
				v206 = F_GetASN_Items(m, int32(15942032), v9+int32(16), int32(10), v205, l0, l1, l3)
				mBase = m.M
				v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))))
				v219 = v206
				v220 = base.B2i32(l2 != int32(0))
				v221 = base.B2i32(base.Ui32(v205) < base.Ui32(v207))
			}
		}
	}
	if v221&int32(1) != 0 {
		v225 = int32(-140)
	} else {
		v225 = v219
	}
	if v219 != 0 {
		v226 = v219
	} else {
		v226 = v225
	}
	if v220 == int32(0) {
		if v226 != 0 {
		} else {
			v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v232
			v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 4)))
			v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v234-v232))), 0, 1))))
			if v237 != 0 {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v232 - int32(1)
			}
		}
	} else {
		if v226 != 0 {
			if v226 != 0 {
			} else {
				v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v232
				v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 4)))
				v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v234-v232))), 0, 1))))
				if v237 != 0 {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v232 - int32(1)
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16488, 4))) = int32(1)
		}
	}
	m.G0 = v9 + int32(304)
	return v226
}
