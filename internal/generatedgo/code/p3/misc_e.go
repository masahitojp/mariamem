package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_Ed25519Verify(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v10 = l0 + int32(1000)
	v12 = int32(0)
	v14 = F_wc_ed25519_verify_msg_ex(m, l1, l2, l3, l4, v10, l5, int32(255), v12, v12)
	mBase = m.M
	if v14 != 0 {
		v19 = int32(-330)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		if v17 != 0 {
			v18 = int32(0)
		} else {
			v18 = int32(-330)
		}
		v19 = v18
	}
	return v19
}
func F_EvpMd2MacType(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	v2 = int32(0)
	if l0 == v2 {
		v448 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v448
L2:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8811604, 0, 1))))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v12 == int32(0) {
		v35 = v11
		v36 = v12
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	v448 = v447
	goto L1
L4:
	;
	if v36-v35 == int32(0) {
		v446 = int32(18524560)
		goto L3
	} else {
		goto L12
	}
L5:
	;
	goto L4
L6:
	;
	if v11 != v12 {
		v35 = v11
		v36 = v12
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v20 = l0 + int32(1)
	v21 = int32(8811605)
	goto L8
L8:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v25 == int32(0) {
		v35 = v24
		v36 = v25
		goto L5
	} else {
		goto L10
	}
L9:
	;
	v35 = v24
	v36 = v25
	goto L5
L10:
	;
	v28 = int32(1)
	if v24 == v25 {
		v20 = v20 + v28
		v21 = v21 + v28
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817347, 0, 1))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v46 == int32(0) {
		v69 = v45
		v70 = v46
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v70-v69 == int32(0) {
		v446 = int32(18524572)
		goto L3
	} else {
		goto L21
	}
L14:
	;
	goto L13
L15:
	;
	if v45 != v46 {
		v69 = v45
		v70 = v46
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v54 = l0 + int32(1)
	v55 = int32(8817348)
	goto L17
L17:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	if v59 == int32(0) {
		v69 = v58
		v70 = v59
		goto L14
	} else {
		goto L19
	}
L18:
	;
	v69 = v58
	v70 = v59
	goto L14
L19:
	;
	v62 = int32(1)
	if v58 == v59 {
		v54 = v54 + v62
		v55 = v55 + v62
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8799805, 0, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v80 == int32(0) {
		v103 = v79
		v104 = v80
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v104-v103 == int32(0) {
		v446 = int32(18524584)
		goto L3
	} else {
		goto L30
	}
L23:
	;
	goto L22
L24:
	;
	if v79 != v80 {
		v103 = v79
		v104 = v80
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v88 = l0 + int32(1)
	v89 = int32(8799806)
	goto L26
L26:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	if v93 == int32(0) {
		v103 = v92
		v104 = v93
		goto L23
	} else {
		goto L28
	}
L27:
	;
	v103 = v92
	v104 = v93
	goto L23
L28:
	;
	v96 = int32(1)
	if v92 == v93 {
		v88 = v88 + v96
		v89 = v89 + v96
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813221, 0, 1))))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v114 == int32(0) {
		v137 = v113
		v138 = v114
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v138-v137 == int32(0) {
		v446 = int32(18524596)
		goto L3
	} else {
		goto L39
	}
L32:
	;
	goto L31
L33:
	;
	if v113 != v114 {
		v137 = v113
		v138 = v114
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v122 = l0 + int32(1)
	v123 = int32(8813222)
	goto L35
L35:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	if v127 == int32(0) {
		v137 = v126
		v138 = v127
		goto L32
	} else {
		goto L37
	}
L36:
	;
	v137 = v126
	v138 = v127
	goto L32
L37:
	;
	v130 = int32(1)
	if v126 == v127 {
		v122 = v122 + v130
		v123 = v123 + v130
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8810609, 0, 1))))
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v148 == int32(0) {
		v171 = v147
		v172 = v148
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v172-v171 == int32(0) {
		v446 = int32(18524608)
		goto L3
	} else {
		goto L48
	}
L41:
	;
	goto L40
L42:
	;
	if v147 != v148 {
		v171 = v147
		v172 = v148
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v156 = l0 + int32(1)
	v157 = int32(8810610)
	goto L44
L44:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	if v161 == int32(0) {
		v171 = v160
		v172 = v161
		goto L41
	} else {
		goto L46
	}
L45:
	;
	v171 = v160
	v172 = v161
	goto L41
L46:
	;
	v164 = int32(1)
	if v160 == v161 {
		v156 = v156 + v164
		v157 = v157 + v164
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812810, 0, 1))))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v182 == int32(0) {
		v205 = v181
		v206 = v182
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v206-v205 == int32(0) {
		v446 = int32(18524620)
		goto L3
	} else {
		goto L57
	}
L50:
	;
	goto L49
L51:
	;
	if v181 != v182 {
		v205 = v181
		v206 = v182
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v190 = l0 + int32(1)
	v191 = int32(8812811)
	goto L53
L53:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	if v195 == int32(0) {
		v205 = v194
		v206 = v195
		goto L50
	} else {
		goto L55
	}
L54:
	;
	v205 = v194
	v206 = v195
	goto L50
L55:
	;
	v198 = int32(1)
	if v194 == v195 {
		v190 = v190 + v198
		v191 = v191 + v198
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8816124, 0, 1))))
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v216 == int32(0) {
		v239 = v215
		v240 = v216
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if v240-v239 == int32(0) {
		v446 = int32(18524632)
		goto L3
	} else {
		goto L66
	}
L59:
	;
	goto L58
L60:
	;
	if v215 != v216 {
		v239 = v215
		v240 = v216
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v224 = l0 + int32(1)
	v225 = int32(8816125)
	goto L62
L62:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
	if v229 == int32(0) {
		v239 = v228
		v240 = v229
		goto L59
	} else {
		goto L64
	}
L63:
	;
	v239 = v228
	v240 = v229
	goto L59
L64:
	;
	v232 = int32(1)
	if v228 == v229 {
		v224 = v224 + v232
		v225 = v225 + v232
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813249, 0, 1))))
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v250 == int32(0) {
		v273 = v249
		v274 = v250
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v274-v273 == int32(0) {
		v446 = int32(18524644)
		goto L3
	} else {
		goto L75
	}
L68:
	;
	goto L67
L69:
	;
	if v249 != v250 {
		v273 = v249
		v274 = v250
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v258 = l0 + int32(1)
	v259 = int32(8813250)
	goto L71
L71:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))))
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	if v263 == int32(0) {
		v273 = v262
		v274 = v263
		goto L68
	} else {
		goto L73
	}
L72:
	;
	v273 = v262
	v274 = v263
	goto L68
L73:
	;
	v266 = int32(1)
	if v262 == v263 {
		v258 = v258 + v266
		v259 = v259 + v266
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8810708, 0, 1))))
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v284 == int32(0) {
		v307 = v283
		v308 = v284
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v308-v307 == int32(0) {
		v446 = int32(18524656)
		goto L3
	} else {
		goto L84
	}
L77:
	;
	goto L76
L78:
	;
	if v283 != v284 {
		v307 = v283
		v308 = v284
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v292 = l0 + int32(1)
	v293 = int32(8810709)
	goto L80
L80:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 1))))
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
	if v297 == int32(0) {
		v307 = v296
		v308 = v297
		goto L77
	} else {
		goto L82
	}
L81:
	;
	v307 = v296
	v308 = v297
	goto L77
L82:
	;
	v300 = int32(1)
	if v296 == v297 {
		v292 = v292 + v300
		v293 = v293 + v300
		goto L80
	} else {
		goto L83
	}
L83:
	;
	goto L81
L84:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813240, 0, 1))))
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v318 == int32(0) {
		v341 = v317
		v342 = v318
		goto L86
	} else {
		goto L87
	}
L85:
	;
	if v342-v341 == int32(0) {
		v446 = int32(18524668)
		goto L3
	} else {
		goto L93
	}
L86:
	;
	goto L85
L87:
	;
	if v317 != v318 {
		v341 = v317
		v342 = v318
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v326 = l0 + int32(1)
	v327 = int32(8813241)
	goto L89
L89:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))))
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	if v331 == int32(0) {
		v341 = v330
		v342 = v331
		goto L86
	} else {
		goto L91
	}
L90:
	;
	v341 = v330
	v342 = v331
	goto L86
L91:
	;
	v334 = int32(1)
	if v330 == v331 {
		v326 = v326 + v334
		v327 = v327 + v334
		goto L89
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8810699, 0, 1))))
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v352 == int32(0) {
		v375 = v351
		v376 = v352
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v376-v375 == int32(0) {
		v446 = int32(18524680)
		goto L3
	} else {
		goto L102
	}
L95:
	;
	goto L94
L96:
	;
	if v351 != v352 {
		v375 = v351
		v376 = v352
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v360 = l0 + int32(1)
	v361 = int32(8810700)
	goto L98
L98:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 1))))
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
	if v365 == int32(0) {
		v375 = v364
		v376 = v365
		goto L95
	} else {
		goto L100
	}
L99:
	;
	v375 = v364
	v376 = v365
	goto L95
L100:
	;
	v368 = int32(1)
	if v364 == v365 {
		v360 = v360 + v368
		v361 = v361 + v368
		goto L98
	} else {
		goto L101
	}
L101:
	;
	goto L99
L102:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812829, 0, 1))))
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v386 == int32(0) {
		v409 = v385
		v410 = v386
		goto L104
	} else {
		goto L105
	}
L103:
	;
	if v410-v409 == int32(0) {
		v446 = int32(18524692)
		goto L3
	} else {
		goto L111
	}
L104:
	;
	goto L103
L105:
	;
	if v385 != v386 {
		v409 = v385
		v410 = v386
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v394 = l0 + int32(1)
	v395 = int32(8812830)
	goto L107
L107:
	;
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 1))))
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 1))))
	if v399 == int32(0) {
		v409 = v398
		v410 = v399
		goto L104
	} else {
		goto L109
	}
L108:
	;
	v409 = v398
	v410 = v399
	goto L104
L109:
	;
	v402 = int32(1)
	if v398 == v399 {
		v394 = v394 + v402
		v395 = v395 + v402
		goto L107
	} else {
		goto L110
	}
L110:
	;
	goto L108
L111:
	;
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8816145, 0, 1))))
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v418 == int32(0) {
		v441 = v417
		v442 = v418
		goto L113
	} else {
		goto L114
	}
L112:
	;
	if v442-v441 != 0 {
		v448 = v2
		goto L1
	} else {
		goto L120
	}
L113:
	;
	goto L112
L114:
	;
	if v417 != v418 {
		v441 = v417
		v442 = v418
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v426 = l0 + int32(1)
	v427 = int32(8816146)
	goto L116
L116:
	;
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 1))))
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 1))))
	if v431 == int32(0) {
		v441 = v430
		v442 = v431
		goto L113
	} else {
		goto L118
	}
L117:
	;
	v441 = v430
	v442 = v431
	goto L113
L118:
	;
	v434 = int32(1)
	if v430 == v431 {
		v426 = v426 + v434
		v427 = v427 + v434
		goto L116
	} else {
		goto L119
	}
L119:
	;
	goto L117
L120:
	;
	v446 = int32(18524704)
	goto L3
}
func F_emb_read_binary_rows(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	v2 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 948, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4))) = v2
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 4)))
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F_my_free(m, v9)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L14
	} else {
		goto L16
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4))) = v13
	goto L7
L3:
	;
	goto L4
L4:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v53 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v53
	F_free_root(m, l0+int32(72), v53)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L14
	} else {
		goto L15
	}
L5:
	;
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 611, 2))) = uint16(v45)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 607, 4))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 748, 4))) = v49
	v78 = int32(1)
	goto L1
L6:
	;
	goto L5
L7:
	;
	v21 = v7 + int32(95)
	v22 = v12 + int32(32)
	v23 = int32(511)
	goto L10
L9:
	;
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v39)
	goto L6
L10:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v25)
	if v25 == int32(0) {
		goto L6
	} else {
		goto L12
	}
L11:
	;
	goto L9
L12:
	;
	v29 = int32(1)
	v30 = v21 + v29
	v34 = v23 - v29
	if v34 != 0 {
		v21 = v30
		v22 = v22 + v29
		v23 = v34
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	return int32(0)
L15:
	;
	base.Simd_p_fx541(m, v9, l0)
	v78 = v2
	goto L1
L16:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v82
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 95, 1))))
	if v84 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	return v78
L18:
	;
	v89 = F_strcpy(m, l0+int32(184), v81+int32(95))
	mBase = m.M
	goto L20
L19:
	;
	goto L20
L20:
	;
	v94 = F_strcpy(m, l0+int32(696), v81+int32(607))
	mBase = m.M
	goto L17
}
