package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_OBJ_NAME_do_all(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	var v626 int32
	_ = v626
	var v632 int32
	_ = v632
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l0 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return
L2:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = v10 + int32(4)
	v20 = int32(8811604)
	v23 = int32(18524580)
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v20
	v34 = F_wolfSSL_EVP_get_digestbyname(m, v20)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v34
	m.T0[l1].(func(*base.Module, int32, int32))(m, v10, l2)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	return
L7:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812255, 0, 1))))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v45 == int32(0) {
		v68 = v44
		v69 = v45
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v632 != 0 {
		v20 = v632
		v23 = v23 + int32(12)
		goto L4
	} else {
		goto L166
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(0)
	goto L8
L10:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v616
	if v616 == int32(0) {
		goto L8
	} else {
		goto L164
	}
L11:
	;
	if v69-v68 == int32(0) {
		v615 = int32(18524400)
		goto L10
	} else {
		goto L19
	}
L12:
	;
	goto L11
L13:
	;
	if v44 != v45 {
		v68 = v44
		v69 = v45
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v53 = v20 + int32(1)
	v54 = int32(8812256)
	goto L15
L15:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	if v58 == int32(0) {
		v68 = v57
		v69 = v58
		goto L12
	} else {
		goto L17
	}
L16:
	;
	v68 = v57
	v69 = v58
	goto L12
L17:
	;
	v61 = int32(1)
	if v57 == v58 {
		v53 = v53 + v61
		v54 = v54 + v61
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8811604, 0, 1))))
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v79 == int32(0) {
		v102 = v78
		v103 = v79
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v103-v102 == int32(0) {
		v615 = int32(18524408)
		goto L10
	} else {
		goto L28
	}
L21:
	;
	goto L20
L22:
	;
	if v78 != v79 {
		v102 = v78
		v103 = v79
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v87 = v20 + int32(1)
	v88 = int32(8811605)
	goto L24
L24:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	if v92 == int32(0) {
		v102 = v91
		v103 = v92
		goto L21
	} else {
		goto L26
	}
L25:
	;
	v102 = v91
	v103 = v92
	goto L21
L26:
	;
	v95 = int32(1)
	if v91 == v92 {
		v87 = v87 + v95
		v88 = v88 + v95
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817347, 0, 1))))
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v113 == int32(0) {
		v136 = v112
		v137 = v113
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v137-v136 == int32(0) {
		v615 = int32(18524416)
		goto L10
	} else {
		goto L37
	}
L30:
	;
	goto L29
L31:
	;
	if v112 != v113 {
		v136 = v112
		v137 = v113
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v121 = v20 + int32(1)
	v122 = int32(8817348)
	goto L33
L33:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	if v126 == int32(0) {
		v136 = v125
		v137 = v126
		goto L30
	} else {
		goto L35
	}
L34:
	;
	v136 = v125
	v137 = v126
	goto L30
L35:
	;
	v129 = int32(1)
	if v125 == v126 {
		v121 = v121 + v129
		v122 = v122 + v129
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813221, 0, 1))))
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v147 == int32(0) {
		v170 = v146
		v171 = v147
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if v171-v170 == int32(0) {
		v615 = int32(18524432)
		goto L10
	} else {
		goto L46
	}
L39:
	;
	goto L38
L40:
	;
	if v146 != v147 {
		v170 = v146
		v171 = v147
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v155 = v20 + int32(1)
	v156 = int32(8813222)
	goto L42
L42:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	if v160 == int32(0) {
		v170 = v159
		v171 = v160
		goto L39
	} else {
		goto L44
	}
L43:
	;
	v170 = v159
	v171 = v160
	goto L39
L44:
	;
	v163 = int32(1)
	if v159 == v160 {
		v155 = v155 + v163
		v156 = v156 + v163
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8810609, 0, 1))))
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v181 == int32(0) {
		v204 = v180
		v205 = v181
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v205-v204 == int32(0) {
		v615 = int32(18524440)
		goto L10
	} else {
		goto L55
	}
L48:
	;
	goto L47
L49:
	;
	if v180 != v181 {
		v204 = v180
		v205 = v181
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v189 = v20 + int32(1)
	v190 = int32(8810610)
	goto L51
L51:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
	if v194 == int32(0) {
		v204 = v193
		v205 = v194
		goto L48
	} else {
		goto L53
	}
L52:
	;
	v204 = v193
	v205 = v194
	goto L48
L53:
	;
	v197 = int32(1)
	if v193 == v194 {
		v189 = v189 + v197
		v190 = v190 + v197
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812810, 0, 1))))
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v215 == int32(0) {
		v238 = v214
		v239 = v215
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v239-v238 == int32(0) {
		v615 = int32(18524448)
		goto L10
	} else {
		goto L64
	}
L57:
	;
	goto L56
L58:
	;
	if v214 != v215 {
		v238 = v214
		v239 = v215
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v223 = v20 + int32(1)
	v224 = int32(8812811)
	goto L60
L60:
	;
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))))
	if v228 == int32(0) {
		v238 = v227
		v239 = v228
		goto L57
	} else {
		goto L62
	}
L61:
	;
	v238 = v227
	v239 = v228
	goto L57
L62:
	;
	v231 = int32(1)
	if v227 == v228 {
		v223 = v223 + v231
		v224 = v224 + v231
		goto L60
	} else {
		goto L63
	}
L63:
	;
	goto L61
L64:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8816124, 0, 1))))
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v249 == int32(0) {
		v272 = v248
		v273 = v249
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v273-v272 == int32(0) {
		v615 = int32(18524456)
		goto L10
	} else {
		goto L73
	}
L66:
	;
	goto L65
L67:
	;
	if v248 != v249 {
		v272 = v248
		v273 = v249
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v257 = v20 + int32(1)
	v258 = int32(8816125)
	goto L69
L69:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 1))))
	if v262 == int32(0) {
		v272 = v261
		v273 = v262
		goto L66
	} else {
		goto L71
	}
L70:
	;
	v272 = v261
	v273 = v262
	goto L66
L71:
	;
	v265 = int32(1)
	if v261 == v262 {
		v257 = v257 + v265
		v258 = v258 + v265
		goto L69
	} else {
		goto L72
	}
L72:
	;
	goto L70
L73:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813249, 0, 1))))
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v283 == int32(0) {
		v306 = v282
		v307 = v283
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if v307-v306 == int32(0) {
		v615 = int32(18524464)
		goto L10
	} else {
		goto L82
	}
L75:
	;
	goto L74
L76:
	;
	if v282 != v283 {
		v306 = v282
		v307 = v283
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v291 = v20 + int32(1)
	v292 = int32(8813250)
	goto L78
L78:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 1))))
	if v296 == int32(0) {
		v306 = v295
		v307 = v296
		goto L75
	} else {
		goto L80
	}
L79:
	;
	v306 = v295
	v307 = v296
	goto L75
L80:
	;
	v299 = int32(1)
	if v295 == v296 {
		v291 = v291 + v299
		v292 = v292 + v299
		goto L78
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813240, 0, 1))))
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v317 == int32(0) {
		v340 = v316
		v341 = v317
		goto L84
	} else {
		goto L85
	}
L83:
	;
	if v341-v340 == int32(0) {
		v615 = int32(18524472)
		goto L10
	} else {
		goto L91
	}
L84:
	;
	goto L83
L85:
	;
	if v316 != v317 {
		v340 = v316
		v341 = v317
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v325 = v20 + int32(1)
	v326 = int32(8813241)
	goto L87
L87:
	;
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 1))))
	if v330 == int32(0) {
		v340 = v329
		v341 = v330
		goto L84
	} else {
		goto L89
	}
L88:
	;
	v340 = v329
	v341 = v330
	goto L84
L89:
	;
	v333 = int32(1)
	if v329 == v330 {
		v325 = v325 + v333
		v326 = v326 + v333
		goto L87
	} else {
		goto L90
	}
L90:
	;
	goto L88
L91:
	;
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8810699, 0, 1))))
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v351 == int32(0) {
		v374 = v350
		v375 = v351
		goto L93
	} else {
		goto L94
	}
L92:
	;
	if v375-v374 == int32(0) {
		v615 = int32(18524480)
		goto L10
	} else {
		goto L100
	}
L93:
	;
	goto L92
L94:
	;
	if v350 != v351 {
		v374 = v350
		v375 = v351
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v359 = v20 + int32(1)
	v360 = int32(8810700)
	goto L96
L96:
	;
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))))
	if v364 == int32(0) {
		v374 = v363
		v375 = v364
		goto L93
	} else {
		goto L98
	}
L97:
	;
	v374 = v363
	v375 = v364
	goto L93
L98:
	;
	v367 = int32(1)
	if v363 == v364 {
		v359 = v359 + v367
		v360 = v360 + v367
		goto L96
	} else {
		goto L99
	}
L99:
	;
	goto L97
L100:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812829, 0, 1))))
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v385 == int32(0) {
		v408 = v384
		v409 = v385
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v409-v408 == int32(0) {
		v615 = int32(18524488)
		goto L10
	} else {
		goto L109
	}
L102:
	;
	goto L101
L103:
	;
	if v384 != v385 {
		v408 = v384
		v409 = v385
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v393 = v20 + int32(1)
	v394 = int32(8812830)
	goto L105
L105:
	;
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 1))))
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))))
	if v398 == int32(0) {
		v408 = v397
		v409 = v398
		goto L102
	} else {
		goto L107
	}
L106:
	;
	v408 = v397
	v409 = v398
	goto L102
L107:
	;
	v401 = int32(1)
	if v397 == v398 {
		v393 = v393 + v401
		v394 = v394 + v401
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8816145, 0, 1))))
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v419 == int32(0) {
		v442 = v418
		v443 = v419
		goto L111
	} else {
		goto L112
	}
L110:
	;
	if v443-v442 == int32(0) {
		v615 = int32(18524496)
		goto L10
	} else {
		goto L118
	}
L111:
	;
	goto L110
L112:
	;
	if v418 != v419 {
		v442 = v418
		v443 = v419
		goto L111
	} else {
		goto L113
	}
L113:
	;
	v427 = v20 + int32(1)
	v428 = int32(8816146)
	goto L114
L114:
	;
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 1))))
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 1))))
	if v432 == int32(0) {
		v442 = v431
		v443 = v432
		goto L111
	} else {
		goto L116
	}
L115:
	;
	v442 = v431
	v443 = v432
	goto L111
L116:
	;
	v435 = int32(1)
	if v431 == v432 {
		v427 = v427 + v435
		v428 = v428 + v435
		goto L114
	} else {
		goto L117
	}
L117:
	;
	goto L115
L118:
	;
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813628, 0, 1))))
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v453 == int32(0) {
		v476 = v452
		v477 = v453
		goto L120
	} else {
		goto L121
	}
L119:
	;
	if v477-v476 == int32(0) {
		v615 = int32(18524504)
		goto L10
	} else {
		goto L127
	}
L120:
	;
	goto L119
L121:
	;
	if v452 != v453 {
		v476 = v452
		v477 = v453
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v461 = v20 + int32(1)
	v462 = int32(8813629)
	goto L123
L123:
	;
	v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 1))))
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
	if v466 == int32(0) {
		v476 = v465
		v477 = v466
		goto L120
	} else {
		goto L125
	}
L124:
	;
	v476 = v465
	v477 = v466
	goto L120
L125:
	;
	v469 = int32(1)
	if v465 == v466 {
		v461 = v461 + v469
		v462 = v462 + v469
		goto L123
	} else {
		goto L126
	}
L126:
	;
	goto L124
L127:
	;
	v486 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8816075, 0, 1))))
	v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v487 == int32(0) {
		v510 = v486
		v511 = v487
		goto L129
	} else {
		goto L130
	}
L128:
	;
	if v511-v510 == int32(0) {
		v615 = int32(18524512)
		goto L10
	} else {
		goto L136
	}
L129:
	;
	goto L128
L130:
	;
	if v486 != v487 {
		v510 = v486
		v511 = v487
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v495 = v20 + int32(1)
	v496 = int32(8816076)
	goto L132
L132:
	;
	v499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 1))))
	v500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))))
	if v500 == int32(0) {
		v510 = v499
		v511 = v500
		goto L129
	} else {
		goto L134
	}
L133:
	;
	v510 = v499
	v511 = v500
	goto L129
L134:
	;
	v503 = int32(1)
	if v499 == v500 {
		v495 = v495 + v503
		v496 = v496 + v503
		goto L132
	} else {
		goto L135
	}
L135:
	;
	goto L133
L136:
	;
	v520 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8809669, 0, 1))))
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v521 == int32(0) {
		v544 = v520
		v545 = v521
		goto L138
	} else {
		goto L139
	}
L137:
	;
	if v545-v544 == int32(0) {
		v615 = int32(18524520)
		goto L10
	} else {
		goto L145
	}
L138:
	;
	goto L137
L139:
	;
	if v520 != v521 {
		v544 = v520
		v545 = v521
		goto L138
	} else {
		goto L140
	}
L140:
	;
	v529 = v20 + int32(1)
	v530 = int32(8809670)
	goto L141
L141:
	;
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 1))))
	v534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 1))))
	if v534 == int32(0) {
		v544 = v533
		v545 = v534
		goto L138
	} else {
		goto L143
	}
L142:
	;
	v544 = v533
	v545 = v534
	goto L138
L143:
	;
	v537 = int32(1)
	if v533 == v534 {
		v529 = v529 + v537
		v530 = v530 + v537
		goto L141
	} else {
		goto L144
	}
L144:
	;
	goto L142
L145:
	;
	v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8808528, 0, 1))))
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v555 == int32(0) {
		v578 = v554
		v579 = v555
		goto L147
	} else {
		goto L148
	}
L146:
	;
	if v579-v578 == int32(0) {
		v615 = int32(18524528)
		goto L10
	} else {
		goto L154
	}
L147:
	;
	goto L146
L148:
	;
	if v554 != v555 {
		v578 = v554
		v579 = v555
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v563 = v20 + int32(1)
	v564 = int32(8808529)
	goto L150
L150:
	;
	v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 1))))
	v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 1))))
	if v568 == int32(0) {
		v578 = v567
		v579 = v568
		goto L147
	} else {
		goto L152
	}
L151:
	;
	v578 = v567
	v579 = v568
	goto L147
L152:
	;
	v571 = int32(1)
	if v567 == v568 {
		v563 = v563 + v571
		v564 = v564 + v571
		goto L150
	} else {
		goto L153
	}
L153:
	;
	goto L151
L154:
	;
	v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8809705, 0, 1))))
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v587 == int32(0) {
		v610 = v586
		v611 = v587
		goto L156
	} else {
		goto L157
	}
L155:
	;
	if v611-v610 != 0 {
		goto L9
	} else {
		goto L163
	}
L156:
	;
	goto L155
L157:
	;
	if v586 != v587 {
		v610 = v586
		v611 = v587
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v595 = v20 + int32(1)
	v596 = int32(8809706)
	goto L159
L159:
	;
	v599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 1))))
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 1))))
	if v600 == int32(0) {
		v610 = v599
		v611 = v600
		goto L156
	} else {
		goto L161
	}
L160:
	;
	v610 = v599
	v611 = v600
	goto L156
L161:
	;
	v603 = int32(1)
	if v599 == v600 {
		v595 = v595 + v603
		v596 = v596 + v603
		goto L159
	} else {
		goto L162
	}
L162:
	;
	goto L160
L163:
	;
	v615 = int32(18524536)
	goto L10
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v20
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v621 | int32(32768)
	m.T0[l1].(func(*base.Module, int32, int32))(m, v10, l2)
	mBase = m.M
	v626 = m.ExcPending
	if v626 != 0 {
		goto L6
	} else {
		goto L165
	}
L165:
	;
	goto L8
L166:
	;
	goto L5
}
func F_wolfSSL_OBJ_nid2obj_ex(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v3
	v18 = int32(-2160)
	v19 = int32(3)
	v21 = v3
	goto L6
L1:
	;
	m.G0 = v10 + int32(48)
	return v293
L2:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	if base.Ui32(int32(5)) < base.Ui32(v75-int32(41)) {
		goto L18
	} else {
		goto L19
	}
L3:
	;
	v75 = v19
	v76 = v18 + int32(18529436)
	goto L2
L4:
	;
	v75 = v19 - int32(1)
	v76 = v23 + (v21|int32(2))*int32(20)
	goto L2
L5:
	;
	v75 = v19 - int32(2)
	v76 = v23 + (v21|int32(1))*int32(20)
	goto L2
L6:
	;
	v23 = int32(18527216)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(18529376))), 0, 4)))
	if l0 != v27 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v75 = v19 - int32(3)
	v76 = v23 + v21*int32(20)
	goto L2
L8:
	;
	if v18 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	v293 = int32(0)
	goto L1
L12:
	;
	goto L13
L13:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(18529396))), 0, 4)))
	if v36 == l0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(18529416))), 0, 4)))
	if v42 == l0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(18529436))), 0, 4)))
	if v46 == l0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v50 = int32(4)
	v18 = v18 + int32(80)
	v19 = v19 + v50
	v21 = v21 + v50
	goto L6
L17:
	;
	v122 = int32(0)
	v123 = F_strlen(m, v77)
	mBase = m.M
	if base.Ui32(int32(39)) < base.Ui32(v123) {
		v293 = v122
		goto L1
	} else {
		goto L45
	}
L18:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
	v121 = v83
	goto L17
L19:
	;
	goto L20
L20:
	;
	v87 = v10 + int32(40)
	v89 = v10 + int32(44)
	if v78 <= int32(2131000839) {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	if int32(0) < v117 {
		goto L42
	} else {
		goto L43
	}
L22:
	;
	if v89 != 0 {
		goto L36
	} else {
		goto L37
	}
L23:
	;
	v110 = int32(18535420)
	goto L22
L24:
	;
	v110 = int32(18535472)
	goto L22
L25:
	;
	v117 = int32(-174)
	goto L21
L26:
	;
	if v78 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	switch v78 - int32(2131000840) {
	case 0:
		goto L24
	case 1:
		goto L23
	case 2:
		v110 = int32(18535264)
		goto L22
	default:
		goto L25
	}
L29:
	;
	v117 = int32(-173)
	goto L21
L30:
	;
	goto L31
L31:
	;
	if v78 != int32(1229554967) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	if v78 != int32(1246332183) {
		goto L25
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v110 = int32(18535368)
	goto L22
L35:
	;
	v110 = int32(18535316)
	goto L22
L36:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v111
	goto L38
L37:
	;
	goto L38
L38:
	;
	if v87 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v113
	goto L41
L40:
	;
	goto L41
L41:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	v117 = v115
	goto L21
L42:
	;
	v120 = int32(3)
	goto L44
L43:
	;
	v120 = int32(0)
	goto L44
L44:
	;
	v121 = v120
	goto L17
L45:
	;
	v128 = F_OidFromId(m, v78, v121, v10+int32(44))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v128
	if l1 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v133 = F_wolfSSL_Malloc(m, int32(176))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v147 = l1
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 52, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 48, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 56, 4))) = l0
	v151 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 1))) = uint8(v151)
	v153 = F_strlen(m, v77)
	mBase = m.M
	if v153 != 0 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	return int32(0)
L50:
	;
	if v133 == int32(0) {
		v293 = v122
		goto L1
	} else {
		goto L51
	}
L51:
	;
	base.MemoryFill(m, v133, int32(0), int32(176))
	v142 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 72, 1))) = uint8(v142)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 168, 4))) = v133 + int32(80)
	v147 = v133
	goto L48
L52:
	;
	base.MemoryCopy(m, v147+int32(8), v77, v153)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v157 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))) = uint8(v157)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v161 = v10 | int32(1)
	if base.Ui32(v159) <= base.Ui32(int32(127)) {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	v220 = v218 + int32(1)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	if v221 != 0 {
		goto L72
	} else {
		goto L73
	}
L56:
	;
	v218 = v182 + int32(1)
	goto L55
L57:
	;
	v218 = v210
	goto L55
L58:
	;
	if v161 == int32(0) {
		v210 = int32(1)
		goto L57
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v159) {
		v182 = int32(4)
		goto L62
	} else {
		goto L63
	}
L61:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v159)
	v218 = int32(1)
	goto L55
L62:
	;
	if v161 == int32(0) {
		goto L56
	} else {
		goto L68
	}
L63:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v159) {
		v182 = int32(3)
		goto L62
	} else {
		goto L64
	}
L64:
	;
	if base.Ui32(v159) < base.Ui32(int32(256)) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v181 = int32(1)
	goto L67
L66:
	;
	v181 = int32(2)
	goto L67
L67:
	;
	v182 = v181
	goto L62
L68:
	;
	v186 = v182 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v186)
	v191 = int32(1)
	v192 = v182
	goto L69
L69:
	;
	v194 = int32(255)
	v200 = int32(base.Ui32(v159) >> (uint(v192&v194<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v191)), 0, 1))) = uint8(v200)
	v202 = int32(1)
	v203 = v191 + v202
	v205 = v192 - v202
	if v205&v194 != 0 {
		v191 = v203
		v192 = v205
		goto L69
	} else {
		goto L71
	}
L70:
	;
	v210 = v203
	goto L57
L71:
	;
	goto L70
L72:
	;
	if v221 != 0 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	v226 = v220
	goto L74
L74:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 60, 4)))
	if v227 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L75:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
	base.MemoryCopy(m, v220+v10, v223, v221)
	goto L77
L76:
	;
	goto L77
L77:
	;
	v226 = v221 + v220
	goto L74
L78:
	;
	if v288 != 0 {
		goto L106
	} else {
		goto L107
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 60, 4))) = v226
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4)))
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 72, 1))))
	if v234&int32(2) == int32(0) {
		goto L83
	} else {
		goto L84
	}
L80:
	;
	if v227 != v226 {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4)))
	v287 = v231
	v288 = v226
	goto L78
L82:
	;
	v247 = F_wolfSSL_Malloc(m, v246)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L49
	} else {
		goto L89
	}
L83:
	;
	if v233 == int32(0) {
		v246 = v226
		goto L82
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	if v233 == int32(0) {
		v246 = v226
		goto L82
	} else {
		goto L87
	}
L86:
	;
	v287 = v233
	v288 = v226
	goto L78
L87:
	;
	F_wolfSSL_Free(m, v233)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L49
	} else {
		goto L88
	}
L88:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 60, 4)))
	v246 = v245
	goto L82
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4))) = v247
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 72, 1))))
	if v247 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	if v250&int32(2) != 0 {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	goto L92
L92:
	;
	v284 = v250 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 72, 1))) = uint8(v284)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 60, 4)))
	v287 = v247
	v288 = v286
	goto L78
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4))) = int32(0)
	goto L95
L94:
	;
	goto L95
L95:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 68, 4)))
	if v257 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 32, 1))))
	if v258&int32(1) == int32(0) {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	v275 = v250
	goto L98
L98:
	;
	v276 = int32(0)
	if v275&int32(1) == v276 {
		v293 = v276
		goto L1
	} else {
		goto L104
	}
L99:
	;
	F_wolfSSL_Free(m, v257)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L49
	} else {
		goto L103
	}
L100:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 24, 4)))
	if v263 == int32(0) {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	F_wolfSSL_Free(m, v263)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L49
	} else {
		goto L102
	}
L102:
	;
	goto L99
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 68, 4))) = int32(0)
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 72, 1))))
	v275 = v273
	goto L98
L104:
	;
	F_wolfSSL_Free(m, v147)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L49
	} else {
		goto L105
	}
L105:
	;
	v293 = v276
	goto L1
L106:
	;
	base.MemoryCopy(m, v287, v10, v288)
	goto L108
L107:
	;
	goto L108
L108:
	;
	v293 = v147
	goto L1
}
