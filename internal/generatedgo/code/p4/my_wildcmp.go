package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_wildcmp_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_my_wildcmp_8bit_impl(m, l0, l1, l2, l3, l4, l5, l6, l7, int32(1))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_my_wildcmp_mb_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v412 int32
	_ = v412
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v487 int32
	_ = v487
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968920, 0, 4)))
	if v16 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v29 = l1
	v31 = l3
	v38 = int32(-1)
	goto L9
L2:
	;
	v19 = m.T0[v16].(func(*base.Module, int32) int32)(m, l8)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v19 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	return int32(1)
L6:
	;
	return v487
L7:
	;
	v226 = v188
	v228 = v205
	goto L68
L8:
	;
	return base.B2i32(v210 != l2)
L9:
	;
	if v31 == l4 {
		v210 = v29
		goto L8
	} else {
		goto L11
	}
L10:
	;
	v205 = v190 + int32(1)
	if v205 != l4 {
		goto L7
	} else {
		goto L66
	}
L11:
	;
	v43 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	v44 = base.B2i32(l6 == v43)
	if l7 == v43 {
		v131 = v29
		v133 = v31
		v139 = v43
		v140 = v38
		v141 = v44
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if v141 != 0 {
		goto L46
	} else {
		goto L47
	}
L13:
	;
	if l6 == v43 {
		v131 = v29
		v133 = v31
		v139 = v43
		v140 = v38
		v141 = v44
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v48 = v29
	v50 = v31
	v56 = v43
	goto L15
L15:
	;
	v62 = v50 + int32(1)
	if l4 != v62 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v131 = v124
	v133 = v120
	v139 = v126
	v140 = v122
	v141 = v127
	goto L12
L17:
	;
	if v120 == l4 {
		v210 = v124
		goto L8
	} else {
		goto L43
	}
L18:
	;
	v64 = v62
	goto L20
L19:
	;
	v64 = v50
	goto L20
L20:
	;
	if l5 == v56 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v66 = v64
	goto L23
L22:
	;
	v66 = v50
	goto L23
L23:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 88, 4)))
	v69 = m.T0[v68].(func(*base.Module, int32, int32, int32) int32)(m, l0, v66, l4)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L3
	} else {
		goto L24
	}
L24:
	;
	if int32(2) <= v69 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v73 = int32(1)
	v74 = v48 + v69
	if base.Ui32(l2) < base.Ui32(v74) {
		v487 = v73
		goto L6
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if v48 == l2 {
		goto L39
	} else {
		goto L40
	}
L28:
	;
	v76 = int32(0)
	if v69 == v76 {
		v100 = v76
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v100 != 0 {
		v487 = v73
		goto L6
	} else {
		goto L38
	}
L30:
	;
	goto L29
L31:
	;
	v81 = v48
	v82 = v66
	v83 = v69
	goto L32
L32:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	if v87 == v88 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v100 = v87 - v88
	goto L30
L34:
	;
	v90 = int32(1)
	v95 = v83 - v90
	if v95 != 0 {
		v81 = v81 + v90
		v82 = v82 + v90
		v83 = v95
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	v100 = v76
	goto L30
L38:
	;
	v120 = v66 + v69
	v122 = v73
	v124 = v74
	goto L17
L39:
	;
	return int32(1)
L40:
	;
	goto L41
L41:
	;
	v107 = int32(1)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v109)), 0, 1))))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v112)), 0, 1))))
	if v111 != v114 {
		v487 = v107
		goto L6
	} else {
		goto L42
	}
L42:
	;
	v116 = int32(1)
	v120 = v66 + v116
	v122 = v107
	v124 = v48 + v116
	goto L17
L43:
	;
	v126 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	v127 = base.B2i32(l6 == v126)
	if l7 == v126 {
		v131 = v124
		v133 = v120
		v139 = v126
		v140 = v122
		v141 = v127
		goto L12
	} else {
		goto L44
	}
L44:
	;
	if l6 != v126 {
		v48 = v124
		v50 = v120
		v56 = v126
		goto L15
	} else {
		goto L45
	}
L45:
	;
	goto L16
L46:
	;
	v147 = v131
	v155 = v133 + int32(1)
	goto L49
L47:
	;
	v188 = v131
	v190 = v133
	v201 = v139
	goto L48
L48:
	;
	if l7 != base.I32_extend8_s(v201) {
		v29 = v188
		v31 = v190
		v38 = v140
		goto L9
	} else {
		goto L65
	}
L49:
	;
	if v147 == l2 {
		v487 = v140
		goto L6
	} else {
		goto L51
	}
L50:
	;
	if v155 == l4 {
		v210 = v178
		goto L8
	} else {
		goto L64
	}
L51:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 88, 4)))
	v164 = m.T0[v163].(func(*base.Module, int32, int32, int32) int32)(m, l0, v147, l2)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L3
	} else {
		goto L52
	}
L52:
	;
	if int32(2) <= v164 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 88, 4)))
	v170 = m.T0[v169].(func(*base.Module, int32, int32, int32) int32)(m, l0, v147, l2)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L3
	} else {
		goto L56
	}
L54:
	;
	v177 = int32(1)
	goto L55
L55:
	;
	v178 = v177 + v147
	if base.Ui32(v155) < base.Ui32(l4) {
		goto L60
	} else {
		goto L61
	}
L56:
	;
	if int32(1) < v170 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v175 = v170
	goto L59
L58:
	;
	v175 = int32(0)
	goto L59
L59:
	;
	v177 = v175
	goto L55
L60:
	;
	v182 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	if l6 == v182 {
		v147 = v178
		v155 = v155 + int32(1)
		goto L49
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	goto L50
L63:
	;
	goto L62
L64:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	v188 = v178
	v190 = v155
	v201 = v186
	goto L48
L65:
	;
	goto L10
L66:
	;
	return int32(0)
L67:
	;
	v487 = int32(-1)
	goto L6
L68:
	;
	v239 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	if v239 != l7 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	if v226 == l2 {
		goto L67
	} else {
		goto L85
	}
L70:
	;
	goto L69
L71:
	;
	if l6 != v239 {
		goto L70
	} else {
		goto L74
	}
L72:
	;
	v261 = v226
	goto L73
L73:
	;
	v265 = v228 + int32(1)
	if v265 != l4 {
		v226 = v261
		v228 = v265
		goto L68
	} else {
		goto L84
	}
L74:
	;
	if v226 == l2 {
		goto L67
	} else {
		goto L75
	}
L75:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 88, 4)))
	v246 = m.T0[v245].(func(*base.Module, int32, int32, int32) int32)(m, l0, v226, l2)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L3
	} else {
		goto L76
	}
L76:
	;
	if int32(2) <= v246 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 88, 4)))
	v252 = m.T0[v251].(func(*base.Module, int32, int32, int32) int32)(m, l0, v226, l2)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L3
	} else {
		goto L80
	}
L78:
	;
	v259 = int32(1)
	goto L79
L79:
	;
	v261 = v259 + v226
	goto L73
L80:
	;
	if int32(1) < v252 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v257 = v252
	goto L83
L82:
	;
	v257 = int32(0)
	goto L83
L83:
	;
	v259 = v257
	goto L79
L84:
	;
	v487 = int32(0)
	goto L6
L85:
	;
	if l5 != v239&int32(255) {
		v275 = v228
		v276 = v239
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 88, 4)))
	v280 = m.T0[v279].(func(*base.Module, int32, int32, int32) int32)(m, l0, v275, l4)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L3
	} else {
		goto L89
	}
L87:
	;
	v272 = v228 + int32(1)
	if v272 == l4 {
		v275 = v228
		v276 = v239
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))))
	v275 = v272
	v276 = v274
	goto L86
L89:
	;
	v283 = base.B2i32(v280 < int32(2))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 88, 4)))
	v287 = m.T0[v286].(func(*base.Module, int32, int32, int32) int32)(m, l0, v275, l4)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L3
	} else {
		goto L90
	}
L90:
	;
	if int32(2) <= v287 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 88, 4)))
	v293 = m.T0[v292].(func(*base.Module, int32, int32, int32) int32)(m, l0, v275, l4)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L3
	} else {
		goto L94
	}
L92:
	;
	v299 = int32(1)
	goto L93
L93:
	;
	v301 = l8 + int32(1)
	v302 = v275 + v299
	if v283 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L94:
	;
	if int32(1) < v293 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v298 = v293
	goto L97
L96:
	;
	v298 = int32(0)
	goto L97
L97:
	;
	v299 = v298
	goto L93
L98:
	;
	if v280 < int32(2) {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	goto L100
L100:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391+v276&int32(255))), 0, 1))))
	v397 = v226
	goto L135
L101:
	;
	v306 = int32(0)
	goto L103
L102:
	;
	v306 = v280
	goto L103
L103:
	;
	v308 = v226
	goto L104
L104:
	;
	if base.Ui32(l2) <= base.Ui32(v308) {
		goto L67
	} else {
		goto L106
	}
L105:
	;
	goto L67
L106:
	;
	v331 = v308
	goto L107
L107:
	;
	v336 = v331 + v306
	if base.Ui32(v336) <= base.Ui32(l2) {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	v386 = F_my_wildcmp_mb_impl(m, l0, v336, l2, v302, l4, l5, l6, l7, v301)
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L3
	} else {
		goto L132
	}
L109:
	;
	goto L108
L110:
	;
	v338 = int32(0)
	if v306 == v338 {
		v362 = v338
		goto L114
	} else {
		goto L115
	}
L111:
	;
	goto L112
L112:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 88, 4)))
	v370 = m.T0[v369].(func(*base.Module, int32, int32, int32) int32)(m, l0, v331, l2)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L3
	} else {
		goto L123
	}
L113:
	;
	if v362 == int32(0) {
		goto L109
	} else {
		goto L122
	}
L114:
	;
	goto L113
L115:
	;
	v343 = v331
	v344 = v275
	v345 = v306
	goto L116
L116:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))))
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	if v349 == v350 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v362 = v349 - v350
	goto L114
L118:
	;
	v352 = int32(1)
	v357 = v345 - v352
	if v357 != 0 {
		v343 = v343 + v352
		v344 = v344 + v352
		v345 = v357
		goto L116
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	goto L117
L121:
	;
	v362 = v338
	goto L114
L122:
	;
	goto L112
L123:
	;
	if int32(2) <= v370 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 88, 4)))
	v376 = m.T0[v375].(func(*base.Module, int32, int32, int32) int32)(m, l0, v331, l2)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L3
	} else {
		goto L127
	}
L125:
	;
	v383 = int32(1)
	goto L126
L126:
	;
	v384 = v383 + v331
	if base.Ui32(v384) < base.Ui32(l2) {
		v331 = v384
		goto L107
	} else {
		goto L131
	}
L127:
	;
	if int32(1) < v376 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v381 = v376
	goto L130
L129:
	;
	v381 = int32(0)
	goto L130
L130:
	;
	v383 = v381
	goto L126
L131:
	;
	goto L67
L132:
	;
	if v386 <= int32(0) {
		v487 = v386
		goto L6
	} else {
		goto L133
	}
L133:
	;
	if v336 != l2 {
		v308 = v336
		goto L104
	} else {
		goto L134
	}
L134:
	;
	goto L105
L135:
	;
	if base.Ui32(l2) <= base.Ui32(v397) {
		goto L67
	} else {
		goto L137
	}
L136:
	;
	goto L67
L137:
	;
	v412 = v397
	goto L138
L138:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 88, 4)))
	v427 = m.T0[v426].(func(*base.Module, int32, int32, int32) int32)(m, l0, v412, l2)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L3
	} else {
		goto L141
	}
L139:
	;
	goto L136
L140:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 88, 4)))
	v446 = m.T0[v445].(func(*base.Module, int32, int32, int32) int32)(m, l0, v412, l2)
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L3
	} else {
		goto L147
	}
L141:
	;
	if int32(1) < v427 {
		goto L140
	} else {
		goto L142
	}
L142:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))))
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431+v432)), 0, 1))))
	if v434 != v395 {
		goto L140
	} else {
		goto L143
	}
L143:
	;
	v437 = v412 + int32(1)
	v438 = F_my_wildcmp_mb_impl(m, l0, v437, l2, v302, l4, l5, l6, l7, v301)
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L3
	} else {
		goto L144
	}
L144:
	;
	if v438 <= int32(0) {
		v487 = v438
		goto L6
	} else {
		goto L145
	}
L145:
	;
	if v437 != l2 {
		v397 = v437
		goto L135
	} else {
		goto L146
	}
L146:
	;
	goto L67
L147:
	;
	if int32(2) <= v446 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 88, 4)))
	v452 = m.T0[v451].(func(*base.Module, int32, int32, int32) int32)(m, l0, v412, l2)
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L3
	} else {
		goto L151
	}
L149:
	;
	v459 = int32(1)
	goto L150
L150:
	;
	v460 = v459 + v412
	if base.Ui32(v460) < base.Ui32(l2) {
		v412 = v460
		goto L138
	} else {
		goto L155
	}
L151:
	;
	if int32(1) < v452 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v457 = v452
	goto L154
L153:
	;
	v457 = int32(0)
	goto L154
L154:
	;
	v459 = v457
	goto L150
L155:
	;
	goto L139
}
func F_my_wildcmp_utf8mb4_general_ci_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v146 int32
	_ = v146
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v246 int32
	_ = v246
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v284 int32
	_ = v284
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v379 int32
	_ = v379
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v417 int32
	_ = v417
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v490 int32
	_ = v490
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v554 int32
	_ = v554
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v574 int32
	_ = v574
	var v578 int32
	_ = v578
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v604 int32
	_ = v604
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v642 int32
	_ = v642
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v669 int32
	_ = v669
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v689 int32
	_ = v689
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v739 int32
	_ = v739
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v764 int32
	_ = v764
	var v777 int32
	_ = v777
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v804 int32
	_ = v804
	var v812 int32
	_ = v812
	var v816 int32
	_ = v816
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v844 int32
	_ = v844
	var v848 int32
	_ = v848
	var v863 int32
	_ = v863
	var v866 int32
	_ = v866
	var v874 int32
	_ = v874
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v899 int32
	_ = v899
	var v912 int32
	_ = v912
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v939 int32
	_ = v939
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v956 int32
	_ = v956
	var v962 int32
	_ = v962
	var v964 int32
	_ = v964
	var v976 int32
	_ = v976
	var v980 int32
	_ = v980
	var v995 int32
	_ = v995
	var v998 int32
	_ = v998
	var v1006 int32
	_ = v1006
	var v1025 int32
	_ = v1025
	var v1028 int32
	_ = v1028
	var v1031 int32
	_ = v1031
	var v1044 int32
	_ = v1044
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1071 int32
	_ = v1071
	var v1079 int32
	_ = v1079
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1100 int32
	_ = v1100
	var v1122 int32
	_ = v1122
	var v1144 int32
	_ = v1144
	var v1150 int32
	_ = v1150
	var v1152 int32
	_ = v1152
	var v1164 int32
	_ = v1164
	var v1168 int32
	_ = v1168
	var v1183 int32
	_ = v1183
	var v1186 int32
	_ = v1186
	var v1194 int32
	_ = v1194
	var v1213 int32
	_ = v1213
	var v1216 int32
	_ = v1216
	var v1219 int32
	_ = v1219
	var v1232 int32
	_ = v1232
	var v1252 int32
	_ = v1252
	var v1254 int32
	_ = v1254
	var v1259 int32
	_ = v1259
	var v1267 int32
	_ = v1267
	var v1270 int32
	_ = v1270
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1276 int32
	_ = v1276
	var v1282 int32
	_ = v1282
	var v1290 int32
	_ = v1290
	var v1292 int32
	_ = v1292
	var v1294 int32
	_ = v1294
	var v1296 int32
	_ = v1296
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1320 int32
	_ = v1320
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968920, 0, 4)))
	if v26 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v23 + int32(16)
	return v1320
L2:
	;
	v28 = m.T0[v26].(func(*base.Module, int32) int32)(m, l8)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if l3 != l4 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	return int32(0)
L6:
	;
	if v28 != 0 {
		v1320 = int32(1)
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L4
L8:
	;
	if v39 == l4 {
		goto L135
	} else {
		goto L136
	}
L9:
	;
	v37 = l1
	v39 = l3
	goto L12
L10:
	;
	v509 = l1
	goto L11
L11:
	;
	v1320 = base.B2i32(v509 != l2)
	goto L1
L12:
	;
	v58 = int32(0)
	if base.Ui32(l4) <= base.Ui32(v39) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v509 = v506
	goto L11
L14:
	;
	if v181 <= int32(0) {
		goto L47
	} else {
		goto L48
	}
L15:
	;
	v181 = int32(-101)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	v66 = v64 & int32(255)
	if int32(0) <= v64 {
		v166 = v66
		v168 = int32(1)
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v181 = v173
	goto L14
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(8))), 0, 4))) = v166
	v173 = v168
	goto L18
L20:
	;
	if base.Ui32(v64) < base.Ui32(int32(-62)) {
		v173 = v58
		goto L18
	} else {
		goto L21
	}
L21:
	;
	if base.Ui32(v64) <= base.Ui32(int32(-33)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if base.Ui32(l4) < base.Ui32(v39+int32(2)) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v64) <= base.Ui32(int32(-17)) {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v181 = int32(-102)
	goto L14
L26:
	;
	goto L27
L27:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
	v82 = (v78 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v82) {
		v173 = v58
		goto L18
	} else {
		goto L28
	}
L28:
	;
	v166 = v66<<(uint(int32(6))%32)&int32(1984) | v82
	v168 = int32(2)
	goto L19
L29:
	;
	if base.Ui32(l4) < base.Ui32(v39+int32(3)) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v64) {
		v173 = v58
		goto L18
	} else {
		goto L38
	}
L32:
	;
	v181 = int32(-103)
	goto L14
L33:
	;
	goto L34
L34:
	;
	v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
	if int32(-65) < v97 {
		v173 = v58
		goto L18
	} else {
		goto L35
	}
L35:
	;
	v100 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))))
	if int32(-65) < v100 {
		v173 = v58
		goto L18
	} else {
		goto L36
	}
L36:
	;
	if base.B2i32(v64 == int32(-32))&base.B2i32(base.Ui32(v97) < base.Ui32(int32(-96))) != 0 {
		v173 = v58
		goto L18
	} else {
		goto L37
	}
L37:
	;
	v108 = int32(63)
	v166 = v100&v108 | (v66<<(uint(int32(12))%32)&int32(61440) | v97&v108<<(uint(int32(6))%32))
	v168 = int32(3)
	goto L19
L38:
	;
	if base.Ui32(l4) < base.Ui32(v39+int32(4)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v181 = int32(-104)
	goto L14
L40:
	;
	goto L41
L41:
	;
	v127 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
	if int32(-65) < v127 {
		v173 = v58
		goto L18
	} else {
		goto L42
	}
L42:
	;
	v130 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))))
	if int32(-65) < v130 {
		v173 = v58
		goto L18
	} else {
		goto L43
	}
L43:
	;
	v133 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 3, 1))))
	if int32(-65) < v133 {
		v173 = v58
		goto L18
	} else {
		goto L44
	}
L44:
	;
	if base.B2i32(v64 == int32(-16))&base.B2i32(base.Ui32(v127) < base.Ui32(int32(-112))) != 0 {
		v173 = v58
		goto L18
	} else {
		goto L45
	}
L45:
	;
	if base.B2i32(v64 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v127)) != 0 {
		v173 = v58
		goto L18
	} else {
		goto L46
	}
L46:
	;
	v146 = int32(63)
	v166 = v133&v146 | (v66<<(uint(int32(18))%32)&int32(1835008) | v127&v146<<(uint(int32(12))%32) | v130&v146<<(uint(int32(6))%32))
	v168 = int32(4)
	goto L19
L47:
	;
	v1320 = int32(1)
	goto L1
L48:
	;
	goto L49
L49:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	if v185 == l7 {
		goto L8
	} else {
		goto L50
	}
L50:
	;
	v188 = v39 + v181
	v190 = base.B2i32(l5 != v185) | base.B2i32(base.Ui32(l4) <= base.Ui32(v188))
	if v190 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v196 = int32(0)
	if base.Ui32(l4) <= base.Ui32(v188) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v323 = v188
	goto L53
L53:
	;
	v326 = int32(1)
	v329 = int32(0)
	if base.Ui32(l2) <= base.Ui32(v37) {
		goto L89
	} else {
		goto L90
	}
L54:
	;
	if v319 <= int32(0) {
		v1320 = int32(1)
		goto L1
	} else {
		goto L87
	}
L55:
	;
	v319 = int32(-101)
	goto L54
L56:
	;
	goto L57
L57:
	;
	v202 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 1))))
	v204 = v202 & int32(255)
	if int32(0) <= v202 {
		v304 = v204
		v306 = int32(1)
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v319 = v311
	goto L54
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(8))), 0, 4))) = v304
	v311 = v306
	goto L58
L60:
	;
	if base.Ui32(v202) < base.Ui32(int32(-62)) {
		v311 = v196
		goto L58
	} else {
		goto L61
	}
L61:
	;
	if base.Ui32(v202) <= base.Ui32(int32(-33)) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	if base.Ui32(l4) < base.Ui32(v188+int32(2)) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	if base.Ui32(v202) <= base.Ui32(int32(-17)) {
		goto L69
	} else {
		goto L70
	}
L65:
	;
	v319 = int32(-102)
	goto L54
L66:
	;
	goto L67
L67:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1, 1))))
	v220 = (v216 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v220) {
		v311 = v196
		goto L58
	} else {
		goto L68
	}
L68:
	;
	v304 = v204<<(uint(int32(6))%32)&int32(1984) | v220
	v306 = int32(2)
	goto L59
L69:
	;
	if base.Ui32(l4) < base.Ui32(v188+int32(3)) {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	goto L71
L71:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v202) {
		v311 = v196
		goto L58
	} else {
		goto L78
	}
L72:
	;
	v319 = int32(-103)
	goto L54
L73:
	;
	goto L74
L74:
	;
	v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1, 1))))
	if int32(-65) < v235 {
		v311 = v196
		goto L58
	} else {
		goto L75
	}
L75:
	;
	v238 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2, 1))))
	if int32(-65) < v238 {
		v311 = v196
		goto L58
	} else {
		goto L76
	}
L76:
	;
	if base.B2i32(v202 == int32(-32))&base.B2i32(base.Ui32(v235) < base.Ui32(int32(-96))) != 0 {
		v311 = v196
		goto L58
	} else {
		goto L77
	}
L77:
	;
	v246 = int32(63)
	v304 = v238&v246 | (v204<<(uint(int32(12))%32)&int32(61440) | v235&v246<<(uint(int32(6))%32))
	v306 = int32(3)
	goto L59
L78:
	;
	if base.Ui32(l4) < base.Ui32(v188+int32(4)) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v319 = int32(-104)
	goto L54
L80:
	;
	goto L81
L81:
	;
	v265 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1, 1))))
	if int32(-65) < v265 {
		v311 = v196
		goto L58
	} else {
		goto L82
	}
L82:
	;
	v268 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2, 1))))
	if int32(-65) < v268 {
		v311 = v196
		goto L58
	} else {
		goto L83
	}
L83:
	;
	v271 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 3, 1))))
	if int32(-65) < v271 {
		v311 = v196
		goto L58
	} else {
		goto L84
	}
L84:
	;
	if base.B2i32(v202 == int32(-16))&base.B2i32(base.Ui32(v265) < base.Ui32(int32(-112))) != 0 {
		v311 = v196
		goto L58
	} else {
		goto L85
	}
L85:
	;
	if base.B2i32(v202 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v265)) != 0 {
		v311 = v196
		goto L58
	} else {
		goto L86
	}
L86:
	;
	v284 = int32(63)
	v304 = v271&v284 | (v204<<(uint(int32(18))%32)&int32(1835008) | v265&v284<<(uint(int32(12))%32) | v268&v284<<(uint(int32(6))%32))
	v306 = int32(4)
	goto L59
L87:
	;
	v323 = v188 + v319
	goto L53
L88:
	;
	if v452 <= int32(0) {
		v1320 = v326
		goto L1
	} else {
		goto L121
	}
L89:
	;
	v452 = int32(-101)
	goto L88
L90:
	;
	goto L91
L91:
	;
	v335 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	v337 = v335 & int32(255)
	if int32(0) <= v335 {
		v437 = v337
		v439 = int32(1)
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v452 = v444
	goto L88
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(12))), 0, 4))) = v437
	v444 = v439
	goto L92
L94:
	;
	if base.Ui32(v335) < base.Ui32(int32(-62)) {
		v444 = v329
		goto L92
	} else {
		goto L95
	}
L95:
	;
	if base.Ui32(v335) <= base.Ui32(int32(-33)) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	if base.Ui32(l2) < base.Ui32(v37+int32(2)) {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	goto L98
L98:
	;
	if base.Ui32(v335) <= base.Ui32(int32(-17)) {
		goto L103
	} else {
		goto L104
	}
L99:
	;
	v452 = int32(-102)
	goto L88
L100:
	;
	goto L101
L101:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1, 1))))
	v353 = (v349 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v353) {
		v444 = v329
		goto L92
	} else {
		goto L102
	}
L102:
	;
	v437 = v337<<(uint(int32(6))%32)&int32(1984) | v353
	v439 = int32(2)
	goto L93
L103:
	;
	if base.Ui32(l2) < base.Ui32(v37+int32(3)) {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	goto L105
L105:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v335) {
		v444 = v329
		goto L92
	} else {
		goto L112
	}
L106:
	;
	v452 = int32(-103)
	goto L88
L107:
	;
	goto L108
L108:
	;
	v368 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1, 1))))
	if int32(-65) < v368 {
		v444 = v329
		goto L92
	} else {
		goto L109
	}
L109:
	;
	v371 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2, 1))))
	if int32(-65) < v371 {
		v444 = v329
		goto L92
	} else {
		goto L110
	}
L110:
	;
	if base.B2i32(v335 == int32(-32))&base.B2i32(base.Ui32(v368) < base.Ui32(int32(-96))) != 0 {
		v444 = v329
		goto L92
	} else {
		goto L111
	}
L111:
	;
	v379 = int32(63)
	v437 = v371&v379 | (v337<<(uint(int32(12))%32)&int32(61440) | v368&v379<<(uint(int32(6))%32))
	v439 = int32(3)
	goto L93
L112:
	;
	if base.Ui32(l2) < base.Ui32(v37+int32(4)) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v452 = int32(-104)
	goto L88
L114:
	;
	goto L115
L115:
	;
	v398 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1, 1))))
	if int32(-65) < v398 {
		v444 = v329
		goto L92
	} else {
		goto L116
	}
L116:
	;
	v401 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2, 1))))
	if int32(-65) < v401 {
		v444 = v329
		goto L92
	} else {
		goto L117
	}
L117:
	;
	v404 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 3, 1))))
	if int32(-65) < v404 {
		v444 = v329
		goto L92
	} else {
		goto L118
	}
L118:
	;
	if base.B2i32(v335 == int32(-16))&base.B2i32(base.Ui32(v398) < base.Ui32(int32(-112))) != 0 {
		v444 = v329
		goto L92
	} else {
		goto L119
	}
L119:
	;
	if base.B2i32(v335 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v398)) != 0 {
		v444 = v329
		goto L92
	} else {
		goto L120
	}
L120:
	;
	v417 = int32(63)
	v437 = v404&v417 | (v337<<(uint(int32(18))%32)&int32(1835008) | v398&v417<<(uint(int32(12))%32) | v401&v417<<(uint(int32(6))%32))
	v439 = int32(4)
	goto L93
L121:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	if v190&base.B2i32(v455 == l6) == int32(0) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v460 = int32(65533)
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 4)))
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 4)))
	if base.Ui32(v464) < base.Ui32(v462) {
		v482 = v460
		goto L125
	} else {
		goto L126
	}
L123:
	;
	goto L124
L124:
	;
	v506 = v37 + v452
	if v323 != l4 {
		v37 = v506
		v39 = v323
		goto L12
	} else {
		goto L134
	}
L125:
	;
	if base.Ui32(v464) < base.Ui32(v455) {
		v499 = v460
		goto L128
	} else {
		goto L129
	}
L126:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 8, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466+int32(base.Ui32(v462)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v472 == int32(0) {
		v482 = v462
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v480 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v462&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v482 = v480
	goto L125
L128:
	;
	if v499 != v482 {
		v1320 = v326
		goto L1
	} else {
		goto L133
	}
L129:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 8, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+int32(base.Ui32(v455)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v490 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v499 = v455
	goto L128
L131:
	;
	goto L132
L132:
	;
	v498 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490+v455&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v499 = v498
	goto L128
L133:
	;
	goto L124
L134:
	;
	goto L13
L135:
	;
	v1320 = int32(0)
	goto L1
L136:
	;
	goto L137
L137:
	;
	v532 = v37
	v534 = v39
	goto L139
L138:
	;
	if v532 == l2 {
		goto L215
	} else {
		goto L216
	}
L139:
	;
	v554 = int32(0)
	if base.Ui32(l4) <= base.Ui32(v534) {
		goto L142
	} else {
		goto L143
	}
L140:
	;
	v1320 = int32(0)
	goto L1
L141:
	;
	if v677 <= int32(0) {
		v1320 = int32(1)
		goto L1
	} else {
		goto L174
	}
L142:
	;
	v677 = int32(-101)
	goto L141
L143:
	;
	goto L144
L144:
	;
	v560 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))))
	v562 = v560 & int32(255)
	if int32(0) <= v560 {
		v662 = v562
		v664 = int32(1)
		goto L146
	} else {
		goto L147
	}
L145:
	;
	v677 = v669
	goto L141
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(8))), 0, 4))) = v662
	v669 = v664
	goto L145
L147:
	;
	if base.Ui32(v560) < base.Ui32(int32(-62)) {
		v669 = v554
		goto L145
	} else {
		goto L148
	}
L148:
	;
	if base.Ui32(v560) <= base.Ui32(int32(-33)) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	if base.Ui32(l4) < base.Ui32(v534+int32(2)) {
		goto L152
	} else {
		goto L153
	}
L150:
	;
	goto L151
L151:
	;
	if base.Ui32(v560) <= base.Ui32(int32(-17)) {
		goto L156
	} else {
		goto L157
	}
L152:
	;
	v677 = int32(-102)
	goto L141
L153:
	;
	goto L154
L154:
	;
	v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 1, 1))))
	v578 = (v574 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v578) {
		v669 = v554
		goto L145
	} else {
		goto L155
	}
L155:
	;
	v662 = v562<<(uint(int32(6))%32)&int32(1984) | v578
	v664 = int32(2)
	goto L146
L156:
	;
	if base.Ui32(l4) < base.Ui32(v534+int32(3)) {
		goto L159
	} else {
		goto L160
	}
L157:
	;
	goto L158
L158:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v560) {
		v669 = v554
		goto L145
	} else {
		goto L165
	}
L159:
	;
	v677 = int32(-103)
	goto L141
L160:
	;
	goto L161
L161:
	;
	v593 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 1, 1))))
	if int32(-65) < v593 {
		v669 = v554
		goto L145
	} else {
		goto L162
	}
L162:
	;
	v596 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 2, 1))))
	if int32(-65) < v596 {
		v669 = v554
		goto L145
	} else {
		goto L163
	}
L163:
	;
	if base.B2i32(v560 == int32(-32))&base.B2i32(base.Ui32(v593) < base.Ui32(int32(-96))) != 0 {
		v669 = v554
		goto L145
	} else {
		goto L164
	}
L164:
	;
	v604 = int32(63)
	v662 = v596&v604 | (v562<<(uint(int32(12))%32)&int32(61440) | v593&v604<<(uint(int32(6))%32))
	v664 = int32(3)
	goto L146
L165:
	;
	if base.Ui32(l4) < base.Ui32(v534+int32(4)) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v677 = int32(-104)
	goto L141
L167:
	;
	goto L168
L168:
	;
	v623 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 1, 1))))
	if int32(-65) < v623 {
		v669 = v554
		goto L145
	} else {
		goto L169
	}
L169:
	;
	v626 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 2, 1))))
	if int32(-65) < v626 {
		v669 = v554
		goto L145
	} else {
		goto L170
	}
L170:
	;
	v629 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 3, 1))))
	if int32(-65) < v629 {
		v669 = v554
		goto L145
	} else {
		goto L171
	}
L171:
	;
	if base.B2i32(v560 == int32(-16))&base.B2i32(base.Ui32(v623) < base.Ui32(int32(-112))) != 0 {
		v669 = v554
		goto L145
	} else {
		goto L172
	}
L172:
	;
	if base.B2i32(v560 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v623)) != 0 {
		v669 = v554
		goto L145
	} else {
		goto L173
	}
L173:
	;
	v642 = int32(63)
	v662 = v629&v642 | (v562<<(uint(int32(18))%32)&int32(1835008) | v623&v642<<(uint(int32(12))%32) | v626&v642<<(uint(int32(6))%32))
	v664 = int32(4)
	goto L146
L174:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	if l7 == v680 {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v682 = v534 + v677
	if v682 != l4 {
		v534 = v682
		goto L139
	} else {
		goto L178
	}
L176:
	;
	goto L177
L177:
	;
	if l6 != v680 {
		goto L138
	} else {
		goto L179
	}
L178:
	;
	v1320 = int32(0)
	goto L1
L179:
	;
	v689 = int32(0)
	if base.Ui32(l2) <= base.Ui32(v532) {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	if v812 <= int32(0) {
		v1320 = int32(1)
		goto L1
	} else {
		goto L213
	}
L181:
	;
	v812 = int32(-101)
	goto L180
L182:
	;
	goto L183
L183:
	;
	v695 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 1))))
	v697 = v695 & int32(255)
	if int32(0) <= v695 {
		v797 = v697
		v799 = int32(1)
		goto L185
	} else {
		goto L186
	}
L184:
	;
	v812 = v804
	goto L180
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(12))), 0, 4))) = v797
	v804 = v799
	goto L184
L186:
	;
	if base.Ui32(v695) < base.Ui32(int32(-62)) {
		v804 = v689
		goto L184
	} else {
		goto L187
	}
L187:
	;
	if base.Ui32(v695) <= base.Ui32(int32(-33)) {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	if base.Ui32(l2) < base.Ui32(v532+int32(2)) {
		goto L191
	} else {
		goto L192
	}
L189:
	;
	goto L190
L190:
	;
	if base.Ui32(v695) <= base.Ui32(int32(-17)) {
		goto L195
	} else {
		goto L196
	}
L191:
	;
	v812 = int32(-102)
	goto L180
L192:
	;
	goto L193
L193:
	;
	v709 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 1, 1))))
	v713 = (v709 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v713) {
		v804 = v689
		goto L184
	} else {
		goto L194
	}
L194:
	;
	v797 = v697<<(uint(int32(6))%32)&int32(1984) | v713
	v799 = int32(2)
	goto L185
L195:
	;
	if base.Ui32(l2) < base.Ui32(v532+int32(3)) {
		goto L198
	} else {
		goto L199
	}
L196:
	;
	goto L197
L197:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v695) {
		v804 = v689
		goto L184
	} else {
		goto L204
	}
L198:
	;
	v812 = int32(-103)
	goto L180
L199:
	;
	goto L200
L200:
	;
	v728 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 1, 1))))
	if int32(-65) < v728 {
		v804 = v689
		goto L184
	} else {
		goto L201
	}
L201:
	;
	v731 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 2, 1))))
	if int32(-65) < v731 {
		v804 = v689
		goto L184
	} else {
		goto L202
	}
L202:
	;
	if base.B2i32(v695 == int32(-32))&base.B2i32(base.Ui32(v728) < base.Ui32(int32(-96))) != 0 {
		v804 = v689
		goto L184
	} else {
		goto L203
	}
L203:
	;
	v739 = int32(63)
	v797 = v731&v739 | (v697<<(uint(int32(12))%32)&int32(61440) | v728&v739<<(uint(int32(6))%32))
	v799 = int32(3)
	goto L185
L204:
	;
	if base.Ui32(l2) < base.Ui32(v532+int32(4)) {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v812 = int32(-104)
	goto L180
L206:
	;
	goto L207
L207:
	;
	v758 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 1, 1))))
	if int32(-65) < v758 {
		v804 = v689
		goto L184
	} else {
		goto L208
	}
L208:
	;
	v761 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 2, 1))))
	if int32(-65) < v761 {
		v804 = v689
		goto L184
	} else {
		goto L209
	}
L209:
	;
	v764 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 3, 1))))
	if int32(-65) < v764 {
		v804 = v689
		goto L184
	} else {
		goto L210
	}
L210:
	;
	if base.B2i32(v695 == int32(-16))&base.B2i32(base.Ui32(v758) < base.Ui32(int32(-112))) != 0 {
		v804 = v689
		goto L184
	} else {
		goto L211
	}
L211:
	;
	if base.B2i32(v695 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v758)) != 0 {
		v804 = v689
		goto L184
	} else {
		goto L212
	}
L212:
	;
	v777 = int32(63)
	v797 = v764&v777 | (v697<<(uint(int32(18))%32)&int32(1835008) | v758&v777<<(uint(int32(12))%32) | v761&v777<<(uint(int32(6))%32))
	v799 = int32(4)
	goto L185
L213:
	;
	v816 = v534 + v677
	if v816 != l4 {
		v532 = v532 + v812
		v534 = v816
		goto L139
	} else {
		goto L214
	}
L214:
	;
	goto L140
L215:
	;
	v1320 = int32(-1)
	goto L1
L216:
	;
	goto L217
L217:
	;
	v821 = int32(1)
	v824 = int32(0)
	if base.Ui32(l4) <= base.Ui32(v534) {
		goto L219
	} else {
		goto L220
	}
L218:
	;
	if v947 <= int32(0) {
		v1320 = v821
		goto L1
	} else {
		goto L251
	}
L219:
	;
	v947 = int32(-101)
	goto L218
L220:
	;
	goto L221
L221:
	;
	v830 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))))
	v832 = v830 & int32(255)
	if int32(0) <= v830 {
		v932 = v832
		v934 = int32(1)
		goto L223
	} else {
		goto L224
	}
L222:
	;
	v947 = v939
	goto L218
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(8))), 0, 4))) = v932
	v939 = v934
	goto L222
L224:
	;
	if base.Ui32(v830) < base.Ui32(int32(-62)) {
		v939 = v824
		goto L222
	} else {
		goto L225
	}
L225:
	;
	if base.Ui32(v830) <= base.Ui32(int32(-33)) {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	if base.Ui32(l4) < base.Ui32(v534+int32(2)) {
		goto L229
	} else {
		goto L230
	}
L227:
	;
	goto L228
L228:
	;
	if base.Ui32(v830) <= base.Ui32(int32(-17)) {
		goto L233
	} else {
		goto L234
	}
L229:
	;
	v947 = int32(-102)
	goto L218
L230:
	;
	goto L231
L231:
	;
	v844 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 1, 1))))
	v848 = (v844 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v848) {
		v939 = v824
		goto L222
	} else {
		goto L232
	}
L232:
	;
	v932 = v832<<(uint(int32(6))%32)&int32(1984) | v848
	v934 = int32(2)
	goto L223
L233:
	;
	if base.Ui32(l4) < base.Ui32(v534+int32(3)) {
		goto L236
	} else {
		goto L237
	}
L234:
	;
	goto L235
L235:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v830) {
		v939 = v824
		goto L222
	} else {
		goto L242
	}
L236:
	;
	v947 = int32(-103)
	goto L218
L237:
	;
	goto L238
L238:
	;
	v863 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 1, 1))))
	if int32(-65) < v863 {
		v939 = v824
		goto L222
	} else {
		goto L239
	}
L239:
	;
	v866 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 2, 1))))
	if int32(-65) < v866 {
		v939 = v824
		goto L222
	} else {
		goto L240
	}
L240:
	;
	if base.B2i32(v830 == int32(-32))&base.B2i32(base.Ui32(v863) < base.Ui32(int32(-96))) != 0 {
		v939 = v824
		goto L222
	} else {
		goto L241
	}
L241:
	;
	v874 = int32(63)
	v932 = v866&v874 | (v832<<(uint(int32(12))%32)&int32(61440) | v863&v874<<(uint(int32(6))%32))
	v934 = int32(3)
	goto L223
L242:
	;
	if base.Ui32(l4) < base.Ui32(v534+int32(4)) {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	v947 = int32(-104)
	goto L218
L244:
	;
	goto L245
L245:
	;
	v893 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 1, 1))))
	if int32(-65) < v893 {
		v939 = v824
		goto L222
	} else {
		goto L246
	}
L246:
	;
	v896 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 2, 1))))
	if int32(-65) < v896 {
		v939 = v824
		goto L222
	} else {
		goto L247
	}
L247:
	;
	v899 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 3, 1))))
	if int32(-65) < v899 {
		v939 = v824
		goto L222
	} else {
		goto L248
	}
L248:
	;
	if base.B2i32(v830 == int32(-16))&base.B2i32(base.Ui32(v893) < base.Ui32(int32(-112))) != 0 {
		v939 = v824
		goto L222
	} else {
		goto L249
	}
L249:
	;
	if base.B2i32(v830 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v893)) != 0 {
		v939 = v824
		goto L222
	} else {
		goto L250
	}
L250:
	;
	v912 = int32(63)
	v932 = v899&v912 | (v832<<(uint(int32(18))%32)&int32(1835008) | v893&v912<<(uint(int32(12))%32) | v896&v912<<(uint(int32(6))%32))
	v934 = int32(4)
	goto L223
L251:
	;
	v950 = v534 + v947
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	if v951 != l5 {
		v1085 = v951
		v1086 = v950
		goto L252
	} else {
		goto L253
	}
L252:
	;
	v1087 = int32(1)
	v1100 = v532
	goto L289
L253:
	;
	if base.Ui32(l4) <= base.Ui32(v950) {
		v1085 = v951
		v1086 = v950
		goto L252
	} else {
		goto L254
	}
L254:
	;
	v956 = int32(0)
	if base.Ui32(l4) <= base.Ui32(v950) {
		goto L256
	} else {
		goto L257
	}
L255:
	;
	if v1079 <= int32(0) {
		v1320 = v821
		goto L1
	} else {
		goto L288
	}
L256:
	;
	v1079 = int32(-101)
	goto L255
L257:
	;
	goto L258
L258:
	;
	v962 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 0, 1))))
	v964 = v962 & int32(255)
	if int32(0) <= v962 {
		v1064 = v964
		v1066 = int32(1)
		goto L260
	} else {
		goto L261
	}
L259:
	;
	v1079 = v1071
	goto L255
L260:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(8))), 0, 4))) = v1064
	v1071 = v1066
	goto L259
L261:
	;
	if base.Ui32(v962) < base.Ui32(int32(-62)) {
		v1071 = v956
		goto L259
	} else {
		goto L262
	}
L262:
	;
	if base.Ui32(v962) <= base.Ui32(int32(-33)) {
		goto L263
	} else {
		goto L264
	}
L263:
	;
	if base.Ui32(l4) < base.Ui32(v950+int32(2)) {
		goto L266
	} else {
		goto L267
	}
L264:
	;
	goto L265
L265:
	;
	if base.Ui32(v962) <= base.Ui32(int32(-17)) {
		goto L270
	} else {
		goto L271
	}
L266:
	;
	v1079 = int32(-102)
	goto L255
L267:
	;
	goto L268
L268:
	;
	v976 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 1, 1))))
	v980 = (v976 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v980) {
		v1071 = v956
		goto L259
	} else {
		goto L269
	}
L269:
	;
	v1064 = v964<<(uint(int32(6))%32)&int32(1984) | v980
	v1066 = int32(2)
	goto L260
L270:
	;
	if base.Ui32(l4) < base.Ui32(v950+int32(3)) {
		goto L273
	} else {
		goto L274
	}
L271:
	;
	goto L272
L272:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v962) {
		v1071 = v956
		goto L259
	} else {
		goto L279
	}
L273:
	;
	v1079 = int32(-103)
	goto L255
L274:
	;
	goto L275
L275:
	;
	v995 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 1, 1))))
	if int32(-65) < v995 {
		v1071 = v956
		goto L259
	} else {
		goto L276
	}
L276:
	;
	v998 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 2, 1))))
	if int32(-65) < v998 {
		v1071 = v956
		goto L259
	} else {
		goto L277
	}
L277:
	;
	if base.B2i32(v962 == int32(-32))&base.B2i32(base.Ui32(v995) < base.Ui32(int32(-96))) != 0 {
		v1071 = v956
		goto L259
	} else {
		goto L278
	}
L278:
	;
	v1006 = int32(63)
	v1064 = v998&v1006 | (v964<<(uint(int32(12))%32)&int32(61440) | v995&v1006<<(uint(int32(6))%32))
	v1066 = int32(3)
	goto L260
L279:
	;
	if base.Ui32(l4) < base.Ui32(v950+int32(4)) {
		goto L280
	} else {
		goto L281
	}
L280:
	;
	v1079 = int32(-104)
	goto L255
L281:
	;
	goto L282
L282:
	;
	v1025 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 1, 1))))
	if int32(-65) < v1025 {
		v1071 = v956
		goto L259
	} else {
		goto L283
	}
L283:
	;
	v1028 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 2, 1))))
	if int32(-65) < v1028 {
		v1071 = v956
		goto L259
	} else {
		goto L284
	}
L284:
	;
	v1031 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 3, 1))))
	if int32(-65) < v1031 {
		v1071 = v956
		goto L259
	} else {
		goto L285
	}
L285:
	;
	if base.B2i32(v962 == int32(-16))&base.B2i32(base.Ui32(v1025) < base.Ui32(int32(-112))) != 0 {
		v1071 = v956
		goto L259
	} else {
		goto L286
	}
L286:
	;
	if base.B2i32(v962 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v1025)) != 0 {
		v1071 = v956
		goto L259
	} else {
		goto L287
	}
L287:
	;
	v1044 = int32(63)
	v1064 = v1031&v1044 | (v964<<(uint(int32(18))%32)&int32(1835008) | v1025&v1044<<(uint(int32(12))%32) | v1028&v1044<<(uint(int32(6))%32))
	v1066 = int32(4)
	goto L260
L288:
	;
	v1083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v1085 = v1083
	v1086 = v1079 + v950
	goto L252
L289:
	;
	if v1100 == l2 {
		goto L291
	} else {
		goto L292
	}
L290:
	;
	v1320 = v1307
	goto L1
L291:
	;
	v1320 = int32(-1)
	goto L1
L292:
	;
	goto L293
L293:
	;
	v1122 = v1100
	goto L295
L294:
	;
	v1307 = F_my_wildcmp_utf8mb4_general_ci_impl(m, l0, v1303, l2, v1086, l4, l5, l6, l7, l8+v1087)
	mBase = m.M
	v1308 = m.ExcPending
	if v1308 != 0 {
		goto L5
	} else {
		goto L339
	}
L295:
	;
	v1144 = int32(0)
	if base.Ui32(l2) <= base.Ui32(v1122) {
		goto L298
	} else {
		goto L299
	}
L296:
	;
	v1320 = int32(-1)
	goto L1
L297:
	;
	if v1267 <= int32(0) {
		v1320 = int32(1)
		goto L1
	} else {
		goto L330
	}
L298:
	;
	v1267 = int32(-101)
	goto L297
L299:
	;
	goto L300
L300:
	;
	v1150 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 0, 1))))
	v1152 = v1150 & int32(255)
	if int32(0) <= v1150 {
		v1252 = v1152
		v1254 = int32(1)
		goto L302
	} else {
		goto L303
	}
L301:
	;
	v1267 = v1259
	goto L297
L302:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(12))), 0, 4))) = v1252
	v1259 = v1254
	goto L301
L303:
	;
	if base.Ui32(v1150) < base.Ui32(int32(-62)) {
		v1259 = v1144
		goto L301
	} else {
		goto L304
	}
L304:
	;
	if base.Ui32(v1150) <= base.Ui32(int32(-33)) {
		goto L305
	} else {
		goto L306
	}
L305:
	;
	if base.Ui32(l2) < base.Ui32(v1122+int32(2)) {
		goto L308
	} else {
		goto L309
	}
L306:
	;
	goto L307
L307:
	;
	if base.Ui32(v1150) <= base.Ui32(int32(-17)) {
		goto L312
	} else {
		goto L313
	}
L308:
	;
	v1267 = int32(-102)
	goto L297
L309:
	;
	goto L310
L310:
	;
	v1164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 1, 1))))
	v1168 = (v1164 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v1168) {
		v1259 = v1144
		goto L301
	} else {
		goto L311
	}
L311:
	;
	v1252 = v1152<<(uint(int32(6))%32)&int32(1984) | v1168
	v1254 = int32(2)
	goto L302
L312:
	;
	if base.Ui32(l2) < base.Ui32(v1122+int32(3)) {
		goto L315
	} else {
		goto L316
	}
L313:
	;
	goto L314
L314:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v1150) {
		v1259 = v1144
		goto L301
	} else {
		goto L321
	}
L315:
	;
	v1267 = int32(-103)
	goto L297
L316:
	;
	goto L317
L317:
	;
	v1183 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 1, 1))))
	if int32(-65) < v1183 {
		v1259 = v1144
		goto L301
	} else {
		goto L318
	}
L318:
	;
	v1186 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 2, 1))))
	if int32(-65) < v1186 {
		v1259 = v1144
		goto L301
	} else {
		goto L319
	}
L319:
	;
	if base.B2i32(v1150 == int32(-32))&base.B2i32(base.Ui32(v1183) < base.Ui32(int32(-96))) != 0 {
		v1259 = v1144
		goto L301
	} else {
		goto L320
	}
L320:
	;
	v1194 = int32(63)
	v1252 = v1186&v1194 | (v1152<<(uint(int32(12))%32)&int32(61440) | v1183&v1194<<(uint(int32(6))%32))
	v1254 = int32(3)
	goto L302
L321:
	;
	if base.Ui32(l2) < base.Ui32(v1122+int32(4)) {
		goto L322
	} else {
		goto L323
	}
L322:
	;
	v1267 = int32(-104)
	goto L297
L323:
	;
	goto L324
L324:
	;
	v1213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 1, 1))))
	if int32(-65) < v1213 {
		v1259 = v1144
		goto L301
	} else {
		goto L325
	}
L325:
	;
	v1216 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 2, 1))))
	if int32(-65) < v1216 {
		v1259 = v1144
		goto L301
	} else {
		goto L326
	}
L326:
	;
	v1219 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 3, 1))))
	if int32(-65) < v1219 {
		v1259 = v1144
		goto L301
	} else {
		goto L327
	}
L327:
	;
	if base.B2i32(v1150 == int32(-16))&base.B2i32(base.Ui32(v1213) < base.Ui32(int32(-112))) != 0 {
		v1259 = v1144
		goto L301
	} else {
		goto L328
	}
L328:
	;
	if base.B2i32(v1150 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v1213)) != 0 {
		v1259 = v1144
		goto L301
	} else {
		goto L329
	}
L329:
	;
	v1232 = int32(63)
	v1252 = v1219&v1232 | (v1152<<(uint(int32(18))%32)&int32(1835008) | v1213&v1232<<(uint(int32(12))%32) | v1216&v1232<<(uint(int32(6))%32))
	v1254 = int32(4)
	goto L302
L330:
	;
	v1270 = int32(65533)
	v1272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 4)))
	v1274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 0, 4)))
	if base.Ui32(v1274) < base.Ui32(v1272) {
		v1292 = v1270
		goto L331
	} else {
		goto L332
	}
L331:
	;
	if base.Ui32(v1274) < base.Ui32(v1085) {
		v1301 = v1270
		goto L334
	} else {
		goto L335
	}
L332:
	;
	v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 8, 4)))
	v1282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1276+int32(base.Ui32(v1272)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v1282 == int32(0) {
		v1292 = v1272
		goto L331
	} else {
		goto L333
	}
L333:
	;
	v1290 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282+v1272&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v1292 = v1290
	goto L331
L334:
	;
	v1303 = v1122 + v1267
	if v1301 == v1292 {
		goto L294
	} else {
		goto L337
	}
L335:
	;
	v1294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 8, 4)))
	v1296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294+int32(base.Ui32(v1085)>>(uint(int32(8))%32))<<(uint(int32(2))%32))), 0, 4)))
	if v1296 == int32(0) {
		v1301 = v1085
		goto L334
	} else {
		goto L336
	}
L336:
	;
	v1300 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085&int32(255)<<(uint(v1087)%32)+v1296)), 0, 2))))
	v1301 = v1300
	goto L334
L337:
	;
	if v1303 != l2 {
		v1122 = v1303
		goto L295
	} else {
		goto L338
	}
L338:
	;
	goto L296
L339:
	;
	if int32(0) < v1307 {
		v1100 = v1303
		goto L289
	} else {
		goto L340
	}
L340:
	;
	goto L290
}
