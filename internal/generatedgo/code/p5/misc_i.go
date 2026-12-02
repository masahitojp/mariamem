package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_InitSuitesHashSigAlgo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	v7 = int32(0)
	if l1&int32(1) == v7 {
		v19 = v7
	} else {
		v12 = int32(10)
		if l0 == int32(0) {
			v19 = v12
		} else {
			v15 = int32(1800)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v15)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(216739047832617734)
			v19 = v12
		}
	}
	if l1&int32(2) != 0 {
		if l2 != 0 {
			if l0 != 0 {
				v22 = l0 + v19
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = int32(151520264)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = int64(722833272295917064)
			} else {
			}
			v31 = v19 + int32(12)
		} else {
			v31 = v19
		}
		if l0 == int32(0) {
			v44 = v31 + int32(8)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v31)), 0, 8))) = int64(72903135676662022)
			v40 = v31 + int32(8)
			v42 = int32(258)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v40)), 0, 2))) = uint16(v42)
			v44 = v40
		}
		v49 = v44 + int32(2)
	} else {
		v49 = v19
	}
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))) = uint16(v49)
	return
}
func F___iswalpha_l(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	if base.Ui32(l0) <= base.Ui32(int32(131071)) {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l0)>>(uint(int32(8))%32)))), 16491696, 1))))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l0)>>(uint(int32(3))%32))&int32(31)|v10<<(uint(int32(5))%32))), 16491696, 1))))
		return int32(base.Ui32(v14)>>(uint(l0&int32(7))%32)) & int32(1)
	} else {
		return base.B2i32(base.Ui32(l0) < base.Ui32(int32(196606)))
	}
}
func F___iswpunct_l(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	if base.Ui32(l0) <= base.Ui32(int32(131071)) {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l0)>>(uint(int32(8))%32)))), 16495600, 1))))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l0)>>(uint(int32(3))%32))&int32(31)|v10<<(uint(int32(5))%32))), 16495600, 1))))
		v21 = int32(base.Ui32(v14)>>(uint(l0&int32(7))%32)) & int32(1)
	} else {
		v21 = int32(0)
	}
	return v21
}
func F_inflateInit_(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_inflateInit2_(m, l0, int32(15))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F_init_io_cache_ext(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v91 int64
	_ = v91
	var v92 int32
	_ = v92
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v441 int64
	_ = v441
	var v471 int32
	_ = v471
	var v477 int32
	_ = v477
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v493 int64
	_ = v493
	var v496 int32
	_ = v496
	var v501 int64
	_ = v501
	var v505 int64
	_ = v505
	var v509 int64
	_ = v509
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v544 int32
	_ = v544
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v582 int32
	_ = v582
	var v597 int32
	_ = v597
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = int64(0)
	v43, v43__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(80), v43, v43__h)
	if v8 <= l1 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v74 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v74
	if l2 != 0 {
		v82 = l2
		goto L18
	} else {
		goto L19
	}
L2:
	;
	v49 = F_my_tell(m, l1, int32(0))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997300, 0, 4)))
	if v67 != 0 {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	return int32(0)
L6:
	;
	if v49 == int64(-1) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v55 = m.G1
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(368))), 0, 4)))
	goto L10
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = base.B2i32(l4 != v49)
	v72 = l6
	goto L1
L10:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v59 == int32(70) {
		v72 = l6
		goto L1
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v68 = l6 | int32(64)
	goto L14
L13:
	;
	v68 = l6
	goto L14
L14:
	;
	if l3 == int32(2) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v71 = v68
	goto L17
L16:
	;
	v71 = l6
	goto L17
L17:
	;
	v72 = v71
	goto L1
L18:
	;
	v83 = int64(-1)
	switch l3 - int32(1) {
	case 0, 2:
		goto L28
	default:
		v105 = v82
		v106 = v83
		goto L27
	case 4:
		goto L26
	}
L19:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126872, 0, 4)))
	if v79 != 0 {
		v82 = v79
		goto L18
	} else {
		goto L20
	}
L20:
	;
	return int32(1)
L21:
	;
	return v597
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v435
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v435
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v438
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v438
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v438
	v471 = v72 & int32(-135)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v471
	if l3 == int32(3) {
		goto L109
	} else {
		goto L110
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v405
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v430
	v435 = v400
	v438 = v403
	v441 = v106
	goto L22
L24:
	;
	v400 = v367
	v403 = v370
	v405 = v372
	v430 = v367 + v370
	goto L23
L25:
	;
	if l3 != int32(3) {
		v400 = v333
		v403 = v336
		v405 = v338
		v430 = v336
		goto L23
	} else {
		goto L105
	}
L26:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v435 = v82
	v438 = v330
	v441 = v83
	goto L22
L27:
	;
	if l5 != 0 {
		goto L35
	} else {
		goto L36
	}
L28:
	;
	if v72&int32(128) != 0 {
		v105 = v82
		v106 = v83
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v91 = F_my_seek(m, l1, int64(0), int32(2), int32(0))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L5
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = base.B2i32(v91 != l4)
	if base.Ui64(l4) < base.Ui64(v91) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v97 = v91
	goto L33
L32:
	;
	v97 = l4
	goto L33
L33:
	;
	v98 = v97 - l4
	if base.Ui64(base.I64_extend_i32_u(v82)) <= base.Ui64(v98+int64(8191)) {
		v105 = v82
		v106 = v97
		goto L27
	} else {
		goto L34
	}
L34:
	;
	v105 = base.I32_wrap_i64(v98) + int32(8191)
	v106 = v97
	goto L27
L35:
	;
	v110 = int32(-16384)
	goto L37
L36:
	;
	v110 = int32(-8192)
	goto L37
L37:
	;
	v112 = v72 & int32(-177)
	v114 = v112 | int32(16)
	if l5 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v117 = int32(16384)
	goto L40
L39:
	;
	v117 = int32(8192)
	goto L40
L40:
	;
	v120 = v117 + v105 - int32(1)
	if l3 == int32(3) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893368, 0, 4)))
	v125 = v120 & v110
	if base.Ui32(v117) < base.Ui32(v125) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	v188 = v120 & v110
	if base.Ui32(v117) < base.Ui32(v188) {
		goto L63
	} else {
		goto L64
	}
L44:
	;
	v127 = v125
	goto L46
L45:
	;
	v127 = v117
	goto L46
L46:
	;
	v129 = v127 << (uint(int32(1)) % 32)
	v130 = base.B2i32(base.Ui32(v117) < base.Ui32(v125))
	if base.Ui32(v117) < base.Ui32(v125) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v131 = v112
	goto L49
L48:
	;
	v131 = v114
	goto L49
L49:
	;
	v132 = F_my_malloc(m, v129, v131)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L5
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v132
	if v132 != 0 {
		v367 = v127
		v370 = v132
		v372 = v129
		goto L24
	} else {
		goto L51
	}
L51:
	;
	v138 = v127
	v145 = v130
	goto L52
L52:
	;
	if v145 == int32(0) {
		v597 = int32(2)
		goto L21
	} else {
		goto L54
	}
L53:
	;
	v333 = v178
	v336 = v183
	v338 = v180
	goto L25
L54:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893368, 0, 4)))
	v176 = int32(base.Ui32(v138*int32(3))>>(uint(int32(2))%32)) & v110
	if base.Ui32(v117) < base.Ui32(v176) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v178 = v176
	goto L57
L56:
	;
	v178 = v117
	goto L57
L57:
	;
	v180 = v178 << (uint(int32(1)) % 32)
	v181 = base.B2i32(base.Ui32(v117) < base.Ui32(v176))
	if base.Ui32(v117) < base.Ui32(v176) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v182 = v112
	goto L60
L59:
	;
	v182 = v114
	goto L60
L60:
	;
	v183 = F_my_malloc(m, v180, v182)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L5
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v183
	if v183 == int32(0) {
		v138 = v178
		v145 = v181
		goto L52
	} else {
		goto L62
	}
L62:
	;
	goto L53
L63:
	;
	v190 = v188
	goto L65
L64:
	;
	v190 = v117
	goto L65
L65:
	;
	if v72&int32(64) == int32(0) {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	v278 = v190
	v285 = v259
	goto L94
L67:
	;
	v400 = v190
	v403 = v266
	v405 = v267
	v430 = v266
	goto L23
L68:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893368, 0, 4)))
	v197 = base.B2i32(base.Ui32(v117) < base.Ui32(v188))
	if base.Ui32(v117) < base.Ui32(v188) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893368, 0, 4)))
	v258 = v190<<(uint(int32(1))%32) | int32(72)
	v259 = base.B2i32(base.Ui32(v117) < base.Ui32(v188))
	if base.Ui32(v117) < base.Ui32(v188) {
		goto L89
	} else {
		goto L90
	}
L71:
	;
	v198 = v112
	goto L73
L72:
	;
	v198 = v114
	goto L73
L73:
	;
	v199 = F_my_malloc(m, v190, v198)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L5
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v199
	if v199 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v266 = v199
	v267 = v190
	goto L67
L76:
	;
	goto L77
L77:
	;
	v210 = v190
	v212 = v197
	goto L78
L78:
	;
	if v212 == int32(0) {
		v597 = int32(2)
		goto L21
	} else {
		goto L80
	}
L79:
	;
	v333 = v245
	v336 = v248
	v338 = v245
	goto L25
L80:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893368, 0, 4)))
	v243 = int32(base.Ui32(v210*int32(3))>>(uint(int32(2))%32)) & v110
	if base.Ui32(v117) < base.Ui32(v243) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v245 = v243
	goto L83
L82:
	;
	v245 = v117
	goto L83
L83:
	;
	v246 = base.B2i32(base.Ui32(v117) < base.Ui32(v243))
	if base.Ui32(v117) < base.Ui32(v243) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v247 = v112
	goto L86
L85:
	;
	v247 = v114
	goto L86
L86:
	;
	v248 = F_my_malloc(m, v245, v247)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L5
	} else {
		goto L87
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v248
	if v248 == int32(0) {
		v210 = v245
		v212 = v246
		goto L78
	} else {
		goto L88
	}
L88:
	;
	goto L79
L89:
	;
	v260 = v112
	goto L91
L90:
	;
	v260 = v114
	goto L91
L91:
	;
	v261 = F_my_malloc(m, v258, v260)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L5
	} else {
		goto L92
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v261
	if v261 == int32(0) {
		goto L66
	} else {
		goto L93
	}
L93:
	;
	v266 = v261
	v267 = v258
	goto L67
L94:
	;
	if v285 == int32(0) {
		v597 = int32(2)
		goto L21
	} else {
		goto L96
	}
L95:
	;
	v333 = v318
	v336 = v325
	v338 = v322
	goto L25
L96:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893368, 0, 4)))
	v316 = int32(base.Ui32(v278*int32(3))>>(uint(int32(2))%32)) & v110
	if base.Ui32(v117) < base.Ui32(v316) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v318 = v316
	goto L99
L98:
	;
	v318 = v117
	goto L99
L99:
	;
	v322 = v318<<(uint(int32(1))%32) | int32(72)
	v323 = base.B2i32(base.Ui32(v117) < base.Ui32(v316))
	if base.Ui32(v117) < base.Ui32(v316) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v324 = v112
	goto L102
L101:
	;
	v324 = v114
	goto L102
L102:
	;
	v325 = F_my_malloc(m, v322, v324)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L5
	} else {
		goto L103
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v325
	if v325 == int32(0) {
		v278 = v318
		v285 = v323
		goto L94
	} else {
		goto L104
	}
L104:
	;
	goto L95
L105:
	;
	v367 = v333
	v370 = v336
	v372 = v338
	goto L24
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v582
	v597 = int32(0)
	goto L21
L107:
	;
	v582 = v72 & int32(-647)
	goto L106
L108:
	;
	v582 = v573 | int32(512)
	goto L106
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(0)
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v477
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v477
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v477 + v435
	v488 = m.G0
	v490 = v488 - int32(32)
	v492 = v490 + int32(16)
	v493 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 8))) = v493
	v496 = v490 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 8))) = v493
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 8, 8))) = v493
	v501 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(48))), 0, 8))) = v501
	v505 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(56))), 0, 8))) = v505
	v509 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(64))), 0, 8))) = v509
	goto L114
L110:
	;
	goto L111
L111:
	;
	if l3 == int32(2) {
		goto L117
	} else {
		goto L118
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v441
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(12884901888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(780)
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v521
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v573 = v523
	goto L108
L114:
	;
	goto L115
L115:
	;
	goto L112
L116:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if v564 != 0 {
		goto L123
	} else {
		goto L124
	}
L117:
	;
	v526 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v526
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v441
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v526
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v435 + v438 - base.I32_wrap_i64(l4)&int32(4095)
	if v72&int32(64) == v526 {
		goto L116
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v441
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v438
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = l3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
	switch l3 - int32(1) {
	case 0:
		goto L121
	default:
		goto L107
	case 3:
		goto L116
	}
L120:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997304, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v544
	v573 = v471
	goto L108
L121:
	;
	if v72&int32(64) == int32(0) {
		goto L116
	} else {
		goto L122
	}
L122:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997300, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v560
	v573 = v471
	goto L108
L123:
	;
	v565 = int32(781)
	goto L125
L124:
	;
	v565 = int32(782)
	goto L125
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v565
	if v564 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v569 = int32(783)
	goto L128
L127:
	;
	v569 = int32(784)
	goto L128
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v569
	if int32(3) < l3 {
		goto L107
	} else {
		goto L129
	}
L129:
	;
	v573 = v471
	goto L108
}
func F_internal_str2dec(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v227 int32
	_ = v227
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v255 int32
	_ = v255
	var v276 int32
	_ = v276
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v601 int32
	_ = v601
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v681 int32
	_ = v681
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v700 int32
	_ = v700
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v720 int32
	_ = v720
	var v725 int32
	_ = v725
	var v738 int32
	_ = v738
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v758 int32
	_ = v758
	var v766 int32
	_ = v766
	var v773 int32
	_ = v773
	var v780 int32
	_ = v780
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v800 int32
	_ = v800
	var v806 int32
	_ = v806
	var v823 int32
	_ = v823
	var v834 int32
	_ = v834
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v879 int32
	_ = v879
	var v883 int32
	_ = v883
	var v888 int32
	_ = v888
	var v890 int32
	_ = v890
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v917 int32
	_ = v917
	var v921 int32
	_ = v921
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v934 int32
	_ = v934
	var v939 int32
	_ = v939
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v947 int32
	_ = v947
	var v949 int32
	_ = v949
	var v956 int64
	_ = v956
	var v959 int64
	_ = v959
	var v965 int64
	_ = v965
	var v966 int32
	_ = v966
	var v968 int32
	_ = v968
	var v973 int32
	_ = v973
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v985 int32
	_ = v985
	var v988 int32
	_ = v988
	var v999 int32
	_ = v999
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1041 int64
	_ = v1041
	var v1049 int64
	_ = v1049
	var v1055 int64
	_ = v1055
	var v1068 int64
	_ = v1068
	var v1077 int64
	_ = v1077
	var v1089 int64
	_ = v1089
	var v1091 int32
	_ = v1091
	var v1124 int64
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1128 int32
	_ = v1128
	var v1136 int32
	_ = v1136
	var v1139 int32
	_ = v1139
	var v1157 int32
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1165 int32
	_ = v1165
	var v1168 int32
	_ = v1168
	var v1200 int32
	_ = v1200
	var v1203 int32
	_ = v1203
	var v1206 int32
	_ = v1206
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1213 int32
	_ = v1213
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1219 int32
	_ = v1219
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1227 int32
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1231 int32
	_ = v1231
	var v1236 int32
	_ = v1236
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1256 int32
	_ = v1256
	var v1265 int32
	_ = v1265
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1275 int32
	_ = v1275
	var v1278 int32
	_ = v1278
	var v1285 int32
	_ = v1285
	var v1287 int32
	_ = v1287
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1311 int32
	_ = v1311
	var v1325 int32
	_ = v1325
	var v1331 int32
	_ = v1331
	var v1346 int32
	_ = v1346
	var v1347 int32
	_ = v1347
	var v1351 int32
	_ = v1351
	var v1352 int32
	_ = v1352
	var v1354 int32
	_ = v1354
	var v1374 int32
	_ = v1374
	var v1376 int32
	_ = v1376
	var v1377 int32
	_ = v1377
	var v1388 int32
	_ = v1388
	var v1409 int32
	_ = v1409
	var v1414 int32
	_ = v1414
	var v1420 int32
	_ = v1420
	var v1432 int32
	_ = v1432
	var v1433 int32
	_ = v1433
	var v1435 int32
	_ = v1435
	var v1436 int32
	_ = v1436
	var v1437 int32
	_ = v1437
	var v1445 int32
	_ = v1445
	var v1448 int32
	_ = v1448
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1465 int32
	_ = v1465
	var v1474 int32
	_ = v1474
	var v1505 int32
	_ = v1505
	var v1512 int32
	_ = v1512
	var v1515 int32
	_ = v1515
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1520 int32
	_ = v1520
	var v1523 int32
	_ = v1523
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1531 int32
	_ = v1531
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
	var v1536 int32
	_ = v1536
	var v1539 int32
	_ = v1539
	var v1543 int32
	_ = v1543
	var v1544 int32
	_ = v1544
	var v1546 int32
	_ = v1546
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1569 int32
	_ = v1569
	var v1571 int32
	_ = v1571
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1577 int32
	_ = v1577
	var v1580 int32
	_ = v1580
	var v1582 int32
	_ = v1582
	var v1583 int32
	_ = v1583
	var v1586 int32
	_ = v1586
	var v1589 int32
	_ = v1589
	var v1590 int32
	_ = v1590
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1598 int32
	_ = v1598
	var v1599 int32
	_ = v1599
	var v1601 int32
	_ = v1601
	var v1602 int32
	_ = v1602
	var v1603 int32
	_ = v1603
	var v1606 int32
	_ = v1606
	var v1609 int32
	_ = v1609
	var v1610 int32
	_ = v1610
	var v1615 int32
	_ = v1615
	var v1622 int32
	_ = v1622
	var v1625 int32
	_ = v1625
	var v1628 int32
	_ = v1628
	var v1631 int32
	_ = v1631
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1655 int32
	_ = v1655
	var v1656 int32
	_ = v1656
	var v1657 int32
	_ = v1657
	var v1662 int32
	_ = v1662
	var v1668 int32
	_ = v1668
	var v1669 int32
	_ = v1669
	var v1678 int32
	_ = v1678
	var v1681 int32
	_ = v1681
	var v1690 int32
	_ = v1690
	var v1691 int32
	_ = v1691
	var v1702 int32
	_ = v1702
	var v1706 int32
	_ = v1706
	var v1709 int32
	_ = v1709
	var v1717 int32
	_ = v1717
	var v1719 int32
	_ = v1719
	var v1723 int32
	_ = v1723
	var v1724 int32
	_ = v1724
	var v1726 int32
	_ = v1726
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1741 int32
	_ = v1741
	var v1750 int32
	_ = v1750
	var v1752 int32
	_ = v1752
	var v1754 int32
	_ = v1754
	var v1800 int32
	_ = v1800
	var v1801 int32
	_ = v1801
	var v1808 int32
	_ = v1808
	var v1809 int32
	_ = v1809
	var v1818 int32
	_ = v1818
	var v1819 int32
	_ = v1819
	var v1820 int32
	_ = v1820
	var v1821 int32
	_ = v1821
	var v1824 int32
	_ = v1824
	var v1838 int32
	_ = v1838
	var v1840 int32
	_ = v1840
	var v1862 int32
	_ = v1862
	var v1863 int32
	_ = v1863
	var v1879 int32
	_ = v1879
	var v1883 int32
	_ = v1883
	var v1888 int32
	_ = v1888
	var v1889 int32
	_ = v1889
	var v1901 int32
	_ = v1901
	var v1907 int32
	_ = v1907
	var v1913 int32
	_ = v1913
	var v1917 int32
	_ = v1917
	var v1918 int32
	_ = v1918
	var v1919 int32
	_ = v1919
	var v1928 int32
	_ = v1928
	var v1929 int32
	_ = v1929
	var v1930 int32
	_ = v1930
	var v1932 int32
	_ = v1932
	var v1934 int32
	_ = v1934
	var v1935 int32
	_ = v1935
	var v1939 int32
	_ = v1939
	var v1947 int32
	_ = v1947
	var v1952 int32
	_ = v1952
	var v1957 int32
	_ = v1957
	var v1972 int32
	_ = v1972
	var v1983 int32
	_ = v1983
	var v1987 int32
	_ = v1987
	var v1989 int32
	_ = v1989
	var v1990 int32
	_ = v1990
	var v1994 int32
	_ = v1994
	var v2000 int32
	_ = v2000
	var v2001 int32
	_ = v2001
	var v2002 int32
	_ = v2002
	var v2003 int32
	_ = v2003
	var v2006 int32
	_ = v2006
	var v2007 int32
	_ = v2007
	var v2010 int32
	_ = v2010
	var v2019 int32
	_ = v2019
	var v2031 int32
	_ = v2031
	var v2032 int32
	_ = v2032
	var v2034 int32
	_ = v2034
	var v2040 int32
	_ = v2040
	var v2051 int32
	_ = v2051
	var v2054 int32
	_ = v2054
	var v2056 int32
	_ = v2056
	var v2064 int32
	_ = v2064
	var v2066 int32
	_ = v2066
	var v2069 int32
	_ = v2069
	var v2070 int32
	_ = v2070
	var v2081 int32
	_ = v2081
	var v2083 int32
	_ = v2083
	var v2084 int32
	_ = v2084
	var v2085 int32
	_ = v2085
	var v2086 int32
	_ = v2086
	var v2088 int32
	_ = v2088
	var v2091 int32
	_ = v2091
	var v2093 int32
	_ = v2093
	var v2101 int32
	_ = v2101
	var v2111 int32
	_ = v2111
	var v2113 int32
	_ = v2113
	var v2116 int32
	_ = v2116
	var v2121 int32
	_ = v2121
	var v2126 int32
	_ = v2126
	var v2129 int32
	_ = v2129
	var v2132 int32
	_ = v2132
	var v2178 int32
	_ = v2178
	var v2180 int32
	_ = v2180
	var v2181 int32
	_ = v2181
	var v2189 int32
	_ = v2189
	var v2190 int32
	_ = v2190
	var v2191 int32
	_ = v2191
	var v2193 int32
	_ = v2193
	var v2197 int32
	_ = v2197
	var v2201 int32
	_ = v2201
	var v2203 int32
	_ = v2203
	var v2207 int32
	_ = v2207
	var v2208 int32
	_ = v2208
	var v2209 int32
	_ = v2209
	var v2214 int32
	_ = v2214
	var v2215 int32
	_ = v2215
	var v2217 int32
	_ = v2217
	var v2220 int32
	_ = v2220
	var v2223 int32
	_ = v2223
	var v2224 int32
	_ = v2224
	var v2226 int32
	_ = v2226
	var v2229 int32
	_ = v2229
	var v2233 int32
	_ = v2233
	var v2234 int32
	_ = v2234
	var v2237 int32
	_ = v2237
	var v2239 int32
	_ = v2239
	var v2241 int32
	_ = v2241
	var v2245 int32
	_ = v2245
	var v2248 int32
	_ = v2248
	var v2249 int32
	_ = v2249
	var v2252 int32
	_ = v2252
	var v2254 int32
	_ = v2254
	var v2259 int32
	_ = v2259
	var v2260 int32
	_ = v2260
	var v2261 int32
	_ = v2261
	var v2268 int32
	_ = v2268
	var v2273 int32
	_ = v2273
	var v2274 int32
	_ = v2274
	var v2275 int32
	_ = v2275
	var v2278 int32
	_ = v2278
	var v2293 int32
	_ = v2293
	var v2296 int32
	_ = v2296
	var v2297 int32
	_ = v2297
	var v2298 int32
	_ = v2298
	var v2302 int32
	_ = v2302
	var v2305 int32
	_ = v2305
	var v2306 int32
	_ = v2306
	var v2309 int32
	_ = v2309
	var v2320 int32
	_ = v2320
	var v2325 int32
	_ = v2325
	var v2326 int32
	_ = v2326
	var v2328 int32
	_ = v2328
	var v2331 int32
	_ = v2331
	var v2336 int32
	_ = v2336
	var v2337 int32
	_ = v2337
	var v2339 int32
	_ = v2339
	var v2342 int32
	_ = v2342
	var v2344 int32
	_ = v2344
	var v2345 int32
	_ = v2345
	var v2348 int32
	_ = v2348
	var v2350 int32
	_ = v2350
	var v2355 int32
	_ = v2355
	var v2358 int32
	_ = v2358
	var v2360 int32
	_ = v2360
	var v2361 int32
	_ = v2361
	var v2364 int32
	_ = v2364
	var v2365 int32
	_ = v2365
	var v2371 int32
	_ = v2371
	var v2372 int32
	_ = v2372
	var v2373 int32
	_ = v2373
	var v2378 int32
	_ = v2378
	var v2381 int32
	_ = v2381
	var v2382 int32
	_ = v2382
	var v2385 int32
	_ = v2385
	var v2387 int32
	_ = v2387
	var v2401 int32
	_ = v2401
	var v2403 int32
	_ = v2403
	var v2404 int32
	_ = v2404
	var v2405 int32
	_ = v2405
	var v2410 int32
	_ = v2410
	var v2412 int32
	_ = v2412
	var v2414 int32
	_ = v2414
	var v2428 int32
	_ = v2428
	var v2439 int32
	_ = v2439
	var v2451 int32
	_ = v2451
	var v2452 int32
	_ = v2452
	var v2461 int32
	_ = v2461
	var v2463 int32
	_ = v2463
	var v2464 int32
	_ = v2464
	var v2469 int32
	_ = v2469
	var v2480 int32
	_ = v2480
	var v2482 int32
	_ = v2482
	var v2485 int32
	_ = v2485
	var v2489 int32
	_ = v2489
	var v2490 int32
	_ = v2490
	var v2491 int32
	_ = v2491
	var v2493 int32
	_ = v2493
	var v2495 int32
	_ = v2495
	var v2499 int32
	_ = v2499
	var v2500 int32
	_ = v2500
	var v2502 int32
	_ = v2502
	var v2505 int32
	_ = v2505
	var v2508 int32
	_ = v2508
	var v2511 int32
	_ = v2511
	var v2512 int32
	_ = v2512
	var v2517 int32
	_ = v2517
	var v2523 int32
	_ = v2523
	var v2539 int32
	_ = v2539
	var v2542 int32
	_ = v2542
	var v2551 int32
	_ = v2551
	var v2567 int32
	_ = v2567
	var v2572 int32
	_ = v2572
	var v2590 int32
	_ = v2590
	var v2615 int32
	_ = v2615
	var v2617 int32
	_ = v2617
	var v2618 int32
	_ = v2618
	var v2620 int32
	_ = v2620
	var v2623 int32
	_ = v2623
	var v2626 int32
	_ = v2626
	var v2631 int32
	_ = v2631
	var v2633 int32
	_ = v2633
	var v2636 int32
	_ = v2636
	var v2641 int32
	_ = v2641
	var v2644 int32
	_ = v2644
	var v2646 int32
	_ = v2646
	var v2653 int32
	_ = v2653
	var v2669 int32
	_ = v2669
	var v2672 int32
	_ = v2672
	var v2696 int32
	_ = v2696
	var v2701 int32
	_ = v2701
	var v2731 int32
	_ = v2731
	var v2740 int32
	_ = v2740
	var v2749 int32
	_ = v2749
	var v2750 int32
	_ = v2750
	var v2755 int32
	_ = v2755
	var v2762 int32
	_ = v2762
	var v2767 int32
	_ = v2767
	var v2770 int32
	_ = v2770
	var v2772 int32
	_ = v2772
	var v2775 int32
	_ = v2775
	var v2780 int32
	_ = v2780
	var v2782 int32
	_ = v2782
	var v2785 int32
	_ = v2785
	var v2788 int32
	_ = v2788
	var v2791 int32
	_ = v2791
	var v2793 int32
	_ = v2793
	var v2797 int32
	_ = v2797
	var v2804 int32
	_ = v2804
	var v2807 int32
	_ = v2807
	var v2819 int32
	_ = v2819
	var v2826 int32
	_ = v2826
	var v2827 int32
	_ = v2827
	var v2854 int32
	_ = v2854
	var v2857 int32
	_ = v2857
	var v2869 int32
	_ = v2869
	var v2871 int32
	_ = v2871
	var v2873 int32
	_ = v2873
	var v2875 int32
	_ = v2875
	var v2879 int32
	_ = v2879
	var v2885 int32
	_ = v2885
	var v2894 int32
	_ = v2894
	var v2906 int32
	_ = v2906
	var v2913 int32
	_ = v2913
	var v2916 int32
	_ = v2916
	var v2928 int32
	_ = v2928
	var v2935 int32
	_ = v2935
	var v2936 int32
	_ = v2936
	var v2964 int32
	_ = v2964
	var v2967 int32
	_ = v2967
	var v2979 int32
	_ = v2979
	var v2981 int32
	_ = v2981
	var v2983 int32
	_ = v2983
	var v2985 int32
	_ = v2985
	var v2989 int32
	_ = v2989
	var v2995 int32
	_ = v2995
	var v3004 int32
	_ = v3004
	var v3033 int32
	_ = v3033
	var v3061 int32
	_ = v3061
	var v3081 int32
	_ = v3081
	var v3083 int32
	_ = v3083
	var v3086 int32
	_ = v3086
	var v3089 int32
	_ = v3089
	var v3092 int32
	_ = v3092
	var v3097 int32
	_ = v3097
	var v3098 int32
	_ = v3098
	var v3101 int32
	_ = v3101
	var v3104 int32
	_ = v3104
	var v3109 int32
	_ = v3109
	var v3113 int32
	_ = v3113
	var v3121 int32
	_ = v3121
	var v3122 int32
	_ = v3122
	var v3123 int32
	_ = v3123
	var v3132 int32
	_ = v3132
	var v3147 int32
	_ = v3147
	var v3148 int32
	_ = v3148
	var v3159 int32
	_ = v3159
	var v3174 int32
	_ = v3174
	var v3177 int32
	_ = v3177
	var v3179 int32
	_ = v3179
	var v3180 int32
	_ = v3180
	var v3183 int32
	_ = v3183
	var v3186 int32
	_ = v3186
	var v3191 int32
	_ = v3191
	var v3192 int32
	_ = v3192
	var v3195 int32
	_ = v3195
	var v3198 int32
	_ = v3198
	var v3202 int32
	_ = v3202
	var v3221 int32
	_ = v3221
	var v3226 int32
	_ = v3226
	var v3231 int32
	_ = v3231
	v4 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(v23) <= base.Ui32(l0) {
		v57 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v75 = int32(8)
	if v57 == v23 {
		v3132 = v75
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v29 = l0
	goto L3
L3:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(1)+v47)), 0, 1))))
	if v49&int32(8) == int32(0) {
		v57 = v29
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v57 = v23
	goto L1
L5:
	;
	v55 = v29 + int32(1)
	if v55 != v23 {
		v29 = v55
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	m.G0 = v21 + int32(16)
	return v3231
L8:
	;
	v3174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v3174 == int32(0) {
		v3231 = v3159
		goto L7
	} else {
		goto L558
	}
L9:
	;
	v3159 = v321
	goto L8
L10:
	;
	v3147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v3148 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3147)), 0, 4))) = v3148
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v3148)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	v3231 = v3132
	goto L7
L11:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v79 = base.B2i32(v77 == int32(45))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v79)
	if v77 == int32(45) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v85 = int32(1)
	goto L14
L13:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v85 = base.B2i32(v82 == int32(43))
	goto L14
L14:
	;
	v86 = v85 + v57
	if base.Ui32(v86) < base.Ui32(v23) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v92 = v86
	goto L19
L16:
	;
	v123 = v86
	v131 = v4
	goto L17
L17:
	;
	v141 = v123 - v86
	if v141 < int32(10) {
		v193 = v141
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v123 = v120
	v131 = base.B2i32(v114 == int32(0))
	goto L17
L19:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(1)+v110)), 0, 1))))
	v114 = v112 & int32(4)
	if v114 == int32(0) {
		v120 = v92
		goto L18
	} else {
		goto L21
	}
L20:
	;
	v120 = v23
	goto L18
L21:
	;
	v118 = v92 + int32(1)
	if v118 != v23 {
		v92 = v118
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v206 = int32(0)
	if v131 == v206 {
		v276 = v123
		v287 = v206
		goto L33
	} else {
		goto L34
	}
L24:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v144 != int32(48) {
		v193 = v141
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1, 1))))
	if v147 != int32(48) {
		v193 = v141
		goto L23
	} else {
		goto L26
	}
L26:
	;
	if base.Ui32(v123-int32(1)) <= base.Ui32(v86) {
		v193 = v141
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v164 = v86
	v167 = v86 - v123 + int32(1)
	goto L29
L28:
	;
	v193 = v123 - v185
	goto L23
L29:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
	if v178 != int32(48) {
		v185 = v164
		goto L28
	} else {
		goto L31
	}
L30:
	;
	v185 = v123 + v86 + (v86 ^ int32(-1))
	goto L28
L31:
	;
	v181 = int32(1)
	v184 = v167 + v181
	if v184 != 0 {
		v164 = v164 + v181
		v167 = v184
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v276
	if v287 == int32(0)-v193 {
		v3132 = v75
		goto L10
	} else {
		goto L42
	}
L34:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	if v210 != int32(46) {
		v276 = v123
		v287 = int32(0)
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v214 = v123 + int32(1)
	if base.Ui32(v23) <= base.Ui32(v214) {
		v255 = v214
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v276 = v255
	v287 = v255 + (v123 ^ int32(-1))
	goto L33
L37:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v227 = v214
	goto L38
L38:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 1))))
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+int32(1)+v238)), 0, 1))))
	if v240&int32(4) == int32(0) {
		v255 = v227
		goto L36
	} else {
		goto L40
	}
L39:
	;
	v255 = v246
	goto L36
L40:
	;
	v246 = v227 + int32(1)
	if base.Ui32(v246) < base.Ui32(v23) {
		v227 = v246
		goto L38
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v294 = int32(0)
	if v294 < v193 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v319
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v322
	if v322 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L44:
	;
	v297 = int32(8)
	goto L46
L45:
	;
	v297 = v294
	goto L46
L46:
	;
	v300 = base.I32_div_s(v297+v193, int32(9))
	v302 = int32(0)
	if v302 < v287 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v305 = int32(8)
	goto L49
L48:
	;
	v305 = v302
	goto L49
L49:
	;
	v308 = base.I32_div_s(v305+v287, int32(9))
	if v300+v308 <= v292 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v319 = v287
	v320 = v300
	v321 = v4
	v322 = v193
	goto L43
L51:
	;
	goto L52
L52:
	;
	if v300 <= v292 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v319 = (v292 - v300) * int32(9)
	v320 = v300
	v321 = int32(1)
	v322 = v193
	goto L43
L54:
	;
	goto L55
L55:
	;
	v319 = v4
	v320 = v292
	v321 = int32(2)
	v322 = v292 * int32(9)
	goto L43
L56:
	;
	if v319 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L57:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v342 = int32(-9)
	v346 = v327 + v320<<(uint(int32(2))%32) - int32(4)
	goto L58
L58:
	;
	v352 = v123 + v342
	v355 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+int32(8))), 0, 1))))
	v357 = v355 - int32(48)
	v358 = v342 + v322
	if v358 == int32(-8) {
		v445 = v357
		goto L60
	} else {
		goto L61
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = v445
	goto L56
L60:
	;
	goto L59
L61:
	;
	v363 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+int32(7))), 0, 1))))
	v368 = v363*int32(10) + v357 - int32(480)
	if v358 == int32(-7) {
		v445 = v368
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v373 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+int32(6))), 0, 1))))
	v378 = v373*int32(100) + v368 - int32(4800)
	if v358 == int32(-6) {
		v445 = v378
		goto L60
	} else {
		goto L63
	}
L63:
	;
	v383 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+int32(5))), 0, 1))))
	v388 = v383*int32(1000) + v378 - int32(48000)
	if v358 == int32(-5) {
		v445 = v388
		goto L60
	} else {
		goto L64
	}
L64:
	;
	v393 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+int32(4))), 0, 1))))
	v398 = v393*int32(10000) + v388 - int32(480000)
	if v358 == int32(-4) {
		v445 = v398
		goto L60
	} else {
		goto L65
	}
L65:
	;
	v403 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+int32(3))), 0, 1))))
	v408 = v403*int32(100000) + v398 - int32(4800000)
	if v358 == int32(-3) {
		v445 = v408
		goto L60
	} else {
		goto L66
	}
L66:
	;
	v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+int32(2))), 0, 1))))
	v418 = v413*int32(1000000) + v408 - int32(48000000)
	if v358 == int32(-2) {
		v445 = v418
		goto L60
	} else {
		goto L67
	}
L67:
	;
	v423 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+int32(1))), 0, 1))))
	v428 = v423*int32(10000000) + v418 - int32(480000000)
	if v358 == int32(-1) {
		v445 = v428
		goto L60
	} else {
		goto L68
	}
L68:
	;
	v431 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = v431*int32(100000000) + v428 - int32(505032704)
	v441 = v342 - int32(9)
	if v322+v441 != int32(-9) {
		v342 = v441
		v346 = v346 - int32(4)
		goto L58
	} else {
		goto L69
	}
L69:
	;
	goto L56
L70:
	;
	v623 = v276 + int32(1)
	if base.Ui32(v23) <= base.Ui32(v623) {
		goto L9
	} else {
		goto L89
	}
L71:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v470 = v467 + v320<<(uint(int32(2))%32)
	v471 = int32(0)
	if v319 == int32(1) {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	if v579 == int32(0) {
		goto L70
	} else {
		goto L88
	}
L73:
	;
	v560 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 1, 1))))
	v565 = v560 + v547*int32(10) - int32(48)
	v567 = v546 + int32(1)
	if v567 != int32(9) {
		v579 = v567
		v580 = v565
		v583 = v550
		goto L72
	} else {
		goto L87
	}
L74:
	;
	v542 = v123
	v546 = int32(0)
	v547 = v471
	v550 = v470
	goto L73
L75:
	;
	goto L76
L76:
	;
	v480 = v123
	v483 = v319 & int32(-2)
	v484 = int32(0)
	v485 = v471
	v488 = v470
	goto L77
L77:
	;
	v498 = int32(1)
	v500 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480+v498)), 0, 1))))
	v505 = v500 + v485*int32(10) - int32(48)
	v507 = v484 + v498
	if v507 == int32(9) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if v319&int32(1) == int32(0) {
		v579 = v535
		v580 = v536
		v583 = v537
		goto L72
	} else {
		goto L86
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4))) = v505
	v513 = int32(0)
	v515 = v513
	v516 = v513
	v517 = v488 + int32(4)
	goto L81
L80:
	;
	v515 = v507
	v516 = v505
	v517 = v488
	goto L81
L81:
	;
	v519 = v480 + int32(2)
	v520 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))))
	v525 = v520 + v516*int32(10) - int32(48)
	v527 = v515 + int32(1)
	if v527 == int32(9) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4))) = v525
	v533 = int32(0)
	v535 = v533
	v536 = v533
	v537 = v517 + int32(4)
	goto L84
L83:
	;
	v535 = v527
	v536 = v525
	v537 = v517
	goto L84
L84:
	;
	v539 = v483 - int32(2)
	if v539 != 0 {
		v480 = v519
		v483 = v539
		v484 = v535
		v485 = v536
		v488 = v537
		goto L77
	} else {
		goto L85
	}
L85:
	;
	goto L78
L86:
	;
	v542 = v519
	v546 = v535
	v547 = v536
	v550 = v537
	goto L73
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4))) = v565
	v573 = int32(0)
	v579 = v573
	v580 = v573
	v583 = v550 + int32(4)
	goto L72
L88:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(0)-v579)<<(uint(int32(2))%32)+int32(16035060))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4))) = v601 * v580
	goto L70
L89:
	;
	v625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))))
	if v625|int32(32) != int32(101) {
		goto L9
	} else {
		goto L90
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v23
	v632 = v21 + int32(8)
	v634 = v21 + int32(12)
	v647 = m.G0
	v649 = v647 - int32(16)
	if v632 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L91:
	;
	v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v1125 == v623 {
		goto L9
	} else {
		goto L189
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091)), 0, 4))) = v623
	v1124 = int64(0)
	goto L91
L93:
	;
	if v751&int32(255) == int32(45) {
		goto L112
	} else {
		goto L113
	}
L94:
	;
	v744 = v649 + int32(12)
	v746 = v666
	v748 = v668
	v751 = v671
	v758 = v666 + int32(65535)
	goto L93
L95:
	;
	v653 = v649 + int32(12)
	v654 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 1))))
	if v654 == int32(0) {
		v1091 = v653
		goto L92
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 4)))
	if base.Ui32(v691) <= base.Ui32(v623) {
		v725 = v623
		goto L103
	} else {
		goto L104
	}
L98:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v666 = v623
	v668 = v276 + int32(65536)
	v671 = v654
	goto L99
L99:
	;
	v681 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660+int32(1)+v671&int32(255))), 0, 1))))
	if v681&int32(8) == int32(0) {
		goto L94
	} else {
		goto L101
	}
L100:
	;
	v1091 = v653
	goto L92
L101:
	;
	v686 = int32(1)
	v689 = v666 + v686
	v690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 1))))
	if v690 != 0 {
		v666 = v689
		v668 = v668 + v686
		v671 = v690
		goto L99
	} else {
		goto L102
	}
L102:
	;
	goto L100
L103:
	;
	if v725 == v691 {
		v1091 = v632
		goto L92
	} else {
		goto L109
	}
L104:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v700 = v623
	goto L105
L105:
	;
	v712 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 1))))
	v714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694+int32(1)+v712)), 0, 1))))
	if v714&int32(8) == int32(0) {
		v725 = v700
		goto L103
	} else {
		goto L107
	}
L106:
	;
	v725 = v691
	goto L103
L107:
	;
	v720 = v700 + int32(1)
	if v720 != v691 {
		v700 = v720
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	v738 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 0, 1))))
	v744 = v632
	v746 = v725
	v748 = v691
	v751 = v738
	v758 = v691
	goto L93
L110:
	;
	if v792&int32(255) == int32(48) {
		goto L125
	} else {
		goto L126
	}
L111:
	;
	v790 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 1))))
	v791 = v785
	v792 = v790
	v793 = v787
	v794 = v789
	v795 = v788
	goto L110
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 0, 4))) = int32(-1)
	v766 = v746 + int32(1)
	if v766 == v758 {
		v1091 = v744
		goto L92
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 0, 4))) = int32(0)
	v773 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))))
	if v773 != int32(43) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v785 = v766
	v787 = int32(368547758)
	v788 = int32(8)
	v789 = int32(92233720)
	goto L111
L116:
	;
	v791 = v746
	v792 = v773
	v793 = int32(737095516)
	v794 = int32(184467440)
	v795 = int32(15)
	goto L110
L117:
	;
	goto L118
L118:
	;
	v780 = v746 + int32(1)
	if v780 == v758 {
		v1091 = v744
		goto L92
	} else {
		goto L119
	}
L119:
	;
	v785 = v780
	v787 = int32(737095516)
	v788 = int32(15)
	v789 = int32(184467440)
	goto L111
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 0, 4))) = int32(34)
	if v751&int32(255) == int32(45) {
		goto L186
	} else {
		goto L187
	}
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4))) = v975
	v1068 = base.I64_extend_i32_u(v939)*int64(10) + base.I64_extend_i32_u(v896)*int64(10000000000) + base.I64_extend_i32_u(v968)&int64(255)
	if v751&int32(255) == int32(45) {
		goto L182
	} else {
		goto L183
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4))) = v942
	v1049 = base.I64_extend_i32_u(v939) + base.I64_extend_i32_u(v896)*int64(1000000000)
	if v751&int32(255) == int32(45) {
		goto L179
	} else {
		goto L180
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4))) = v1022
	if v751&int32(255) == int32(45) {
		goto L176
	} else {
		goto L177
	}
L124:
	;
	if base.Ui32(v758) < base.Ui32(v845) {
		goto L136
	} else {
		goto L137
	}
L125:
	;
	v800 = int32(0)
	if v791+int32(1) == v758 {
		v1021 = v800
		v1022 = v748
		goto L123
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v834 = v792 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v834&int32(255)) {
		v1091 = v744
		goto L92
	} else {
		goto L135
	}
L128:
	;
	v806 = v791 + int32(10)
	goto L129
L129:
	;
	v823 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806-int32(9))), 0, 1))))
	if v823 == int32(48) {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v845 = v806
	v849 = v800
	v860 = v806 - int32(9)
	goto L124
L131:
	;
	if v806-int32(8) != v758 {
		v806 = v806 + int32(1)
		goto L129
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	goto L130
L134:
	;
	v1021 = v800
	v1022 = v748
	goto L123
L135:
	;
	v845 = v791 + int32(9)
	v849 = v834 & int32(255)
	v860 = v791 + int32(1)
	goto L124
L136:
	;
	v862 = v758
	goto L138
L137:
	;
	v862 = v845
	goto L138
L138:
	;
	if v860 != v862 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v868 = v849
	v869 = v860
	goto L142
L140:
	;
	v896 = v849
	v897 = v860
	goto L141
L141:
	;
	if v897 == v758 {
		v1021 = v896
		v1022 = v897
		goto L123
	} else {
		goto L146
	}
L142:
	;
	v879 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 0, 1))))
	v883 = (v879 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v883) {
		v1021 = v868
		v1022 = v869
		goto L123
	} else {
		goto L144
	}
L143:
	;
	v896 = v888
	v897 = v890
	goto L141
L144:
	;
	v888 = v868*int32(10) + v883
	v890 = v869 + int32(1)
	if v890 != v862 {
		v868 = v888
		v869 = v890
		goto L142
	} else {
		goto L145
	}
L145:
	;
	goto L143
L146:
	;
	v909 = v897 + int32(9)
	if base.Ui32(v758) < base.Ui32(v909) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v911 = v758
	goto L149
L148:
	;
	v911 = v909
	goto L149
L149:
	;
	v912 = int32(0)
	v917 = v912
	v921 = v912
	goto L152
L150:
	;
	v966 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 0, 1))))
	v968 = v966 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v968&int32(255)) {
		goto L122
	} else {
		goto L161
	}
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4))) = v947
	v956 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v947-v897)<<(uint(int32(2))%32))), 8963936, 4))))
	v959 = base.I64_extend_i32_u(v949) + v956*base.I64_extend_i32_u(v896)
	if v751&int32(255) == int32(45) {
		goto L158
	} else {
		goto L159
	}
L152:
	;
	v929 = v917 + v897
	v930 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929)), 0, 1))))
	v934 = (v930 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v934) {
		v947 = v929
		v949 = v921
		goto L151
	} else {
		goto L154
	}
L153:
	;
	if v758 != v911 {
		goto L150
	} else {
		goto L156
	}
L154:
	;
	v939 = v921*int32(10) + v934
	v941 = v917 + int32(1)
	v942 = v897 + v941
	if v942 != v911 {
		v917 = v941
		v921 = v939
		goto L152
	} else {
		goto L155
	}
L155:
	;
	goto L153
L156:
	;
	if v941 == int32(9) {
		goto L122
	} else {
		goto L157
	}
L157:
	;
	v947 = v942
	v949 = v939
	goto L151
L158:
	;
	v965 = int64(0) - v959
	goto L160
L159:
	;
	v965 = v959
	goto L160
L160:
	;
	v1124 = v965
	goto L91
L161:
	;
	v973 = v941 + v897
	v975 = v973 + int32(1)
	if v975 == v758 {
		goto L121
	} else {
		goto L162
	}
L162:
	;
	v977 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 0, 1))))
	v979 = v977 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v979&int32(255)) {
		goto L121
	} else {
		goto L163
	}
L163:
	;
	v985 = v973 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4))) = v985
	if v985 != v758 {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	v999 = v979 + v968*int32(10)
	if v896 != v794 {
		goto L171
	} else {
		goto L172
	}
L165:
	;
	v988 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985)), 0, 1))))
	if base.Ui32((v988-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L120
	} else {
		goto L168
	}
L166:
	;
	goto L167
L167:
	;
	if base.Ui32(v794) < base.Ui32(v896) {
		goto L120
	} else {
		goto L170
	}
L168:
	;
	if base.Ui32(v896) <= base.Ui32(v794) {
		goto L164
	} else {
		goto L169
	}
L169:
	;
	goto L120
L170:
	;
	goto L164
L171:
	;
	v1124 = base.I64_extend_i32_u(v939)*int64(100) + base.I64_extend_i32_u(v896)*int64(100000000000) + base.I64_extend_i32_u(v999)&int64(255)
	goto L91
L172:
	;
	if base.Ui32(v793) < base.Ui32(v939) {
		goto L120
	} else {
		goto L173
	}
L173:
	;
	if v939 != v793 {
		goto L171
	} else {
		goto L174
	}
L174:
	;
	if base.Ui32(v795) < base.Ui32(v999&int32(255)) {
		goto L120
	} else {
		goto L175
	}
L175:
	;
	goto L171
L176:
	;
	v1041 = base.I64_extend_i32_s(int32(0) - v1021)
	goto L178
L177:
	;
	v1041 = base.I64_extend_i32_u(v1021)
	goto L178
L178:
	;
	v1124 = v1041
	goto L91
L179:
	;
	v1055 = int64(0) - v1049
	goto L181
L180:
	;
	v1055 = v1049
	goto L181
L181:
	;
	v1124 = v1055
	goto L91
L182:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v1068) {
		goto L120
	} else {
		goto L185
	}
L183:
	;
	v1077 = v1068
	goto L184
L184:
	;
	v1124 = v1077
	goto L91
L185:
	;
	v1077 = int64(0) - v1068
	goto L184
L186:
	;
	v1089 = int64(-9223372036854775807 - 1)
	goto L188
L187:
	;
	v1089 = int64(-1)
	goto L188
L188:
	;
	v1124 = v1089
	goto L91
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1125
	v1128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	if int32(0) < v1128 {
		goto L192
	} else {
		goto L193
	}
L190:
	;
	v3123 = int32(2)
	if v321 == v3123 {
		v3159 = v3123
		goto L8
	} else {
		goto L556
	}
L191:
	;
	v3081 = int32(0)
	v3083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v3086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v3081 < v3086 {
		goto L541
	} else {
		goto L542
	}
L192:
	;
	if v1128 != int32(34) {
		v3132 = int32(8)
		goto L10
	} else {
		goto L195
	}
L193:
	;
	goto L194
L194:
	;
	if int64(1073741823) < v1124 {
		goto L191
	} else {
		goto L203
	}
L195:
	;
	if base.Ui32(v23) <= base.Ui32(v1125) {
		v1168 = v1125
		goto L196
	} else {
		goto L197
	}
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1168
	if v1124 == int64(-1) {
		goto L191
	} else {
		goto L202
	}
L197:
	;
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v1139 = v1125
	goto L198
L198:
	;
	v1157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 1))))
	v1159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136+int32(1)+v1157)), 0, 1))))
	if v1159&int32(4) == int32(0) {
		v1168 = v1139
		goto L196
	} else {
		goto L200
	}
L199:
	;
	v1168 = v23
	goto L196
L200:
	;
	v1165 = v1139 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v1165
	if v1165 != v23 {
		v1139 = v1165
		goto L198
	} else {
		goto L201
	}
L201:
	;
	goto L199
L202:
	;
	v3132 = v321
	goto L10
L203:
	;
	if base.B2i32(v1128 == int32(0))&base.B2i32(v1124 < int64(0)) != 0 {
		goto L191
	} else {
		goto L204
	}
L204:
	;
	if v1124 < int64(-1073741824) {
		goto L190
	} else {
		goto L205
	}
L205:
	;
	if v321 == int32(2) {
		goto L190
	} else {
		goto L206
	}
L206:
	;
	v1200 = int32(0)
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v1200 < v1203 {
		goto L208
	} else {
		goto L209
	}
L207:
	;
	v3159 = v3061
	goto L8
L208:
	;
	v1206 = int32(8)
	goto L210
L209:
	;
	v1206 = v1200
	goto L210
L210:
	;
	v1209 = base.I32_div_s(v1206+v1203, int32(9))
	v1210 = base.I32_wrap_i64(v1124)
	if v1210 == int32(0) {
		v3033 = v1200
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v3061 = v3033
	goto L207
L212:
	;
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1215 = int32(0)
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v1215 < v1216 {
		goto L215
	} else {
		goto L216
	}
L213:
	;
	v1512 = int32(0)
	v1515 = v1474 - v1228
	v1517 = base.B2i32(v1512 < v1515)
	if v1512 < v1515 {
		goto L257
	} else {
		goto L258
	}
L214:
	;
	v1505 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 0, 4))) = v1505
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v1505)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	v3061 = v1505
	goto L207
L215:
	;
	v1219 = int32(8)
	goto L217
L216:
	;
	v1219 = v1215
	goto L217
L217:
	;
	v1222 = base.I32_div_s(v1219+v1216, int32(9))
	v1223 = v1222 + v1209
	if v1223 <= int32(0) {
		goto L214
	} else {
		goto L218
	}
L218:
	;
	v1227 = v1209 * int32(9)
	v1228 = v1227 + v1210
	v1231 = v1213 + v1223<<(uint(int32(2))%32)
	v1236 = int32(0)
	goto L219
L219:
	;
	v1251 = v1236 + v1213
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251)), 0, 4)))
	if v1252 == int32(0) {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	if v1203 == int32(0) {
		goto L226
	} else {
		goto L227
	}
L221:
	;
	v1256 = v1236 + int32(4)
	if base.Ui32(v1213+v1256) < base.Ui32(v1231) {
		v1236 = v1256
		goto L219
	} else {
		goto L224
	}
L222:
	;
	goto L223
L223:
	;
	goto L220
L224:
	;
	goto L214
L225:
	;
	v1275 = v1272 << (uint(int32(2)) % 32)
	v1278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275+int32(16035024))), 0, 4)))
	if v1252 < v1278 {
		goto L229
	} else {
		goto L230
	}
L226:
	;
	v1272 = int32(8)
	v1273 = v1236 >> (uint(int32(2)) % 32) * int32(9)
	goto L225
L227:
	;
	if v1236 != 0 {
		goto L226
	} else {
		goto L228
	}
L228:
	;
	v1265 = base.I32_rem_s(v1203-int32(1), int32(9))
	v1272 = v1265
	v1273 = int32(8) - v1265
	goto L225
L229:
	;
	v1285 = v1275 + int32(16035020)
	v1287 = v1273
	goto L232
L230:
	;
	v1311 = v1273
	goto L231
L231:
	;
	v1325 = v1231 - int32(4)
	if base.Ui32(v1325) <= base.Ui32(v1251) {
		goto L238
	} else {
		goto L239
	}
L232:
	;
	v1301 = v1287 + int32(1)
	v1302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 0, 4)))
	if v1252 < v1302 {
		v1285 = v1285 - int32(4)
		v1287 = v1301
		goto L232
	} else {
		goto L234
	}
L233:
	;
	v1311 = v1301
	goto L231
L234:
	;
	goto L233
L235:
	;
	v1433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1414)), 0, 4)))
	v1435 = v1432 << (uint(int32(2)) % 32)
	v1436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1435)), 16035024, 4)))
	v1437 = base.I32_rem_s(v1433, v1436)
	if v1437 == int32(0) {
		goto L249
	} else {
		goto L250
	}
L236:
	;
	v1409 = int32(9)
	v1414 = v1388
	v1420 = (v1388-v1213)>>(uint(int32(2))%32)*v1409 + v1409
	v1432 = int32(1)
	goto L235
L237:
	;
	if v1216 == int32(0) {
		v1388 = v1354
		goto L236
	} else {
		goto L248
	}
L238:
	;
	v1354 = v1325
	goto L237
L239:
	;
	goto L240
L240:
	;
	v1331 = int32(0)
	goto L241
L241:
	;
	v1346 = v1331 + v1325
	v1347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 0, 4)))
	if v1347 == int32(0) {
		goto L243
	} else {
		goto L244
	}
L242:
	;
	if v1331 != 0 {
		v1388 = v1346
		goto L236
	} else {
		goto L247
	}
L243:
	;
	v1351 = v1331 - int32(4)
	v1352 = v1325 + v1351
	if base.Ui32(v1251) < base.Ui32(v1352) {
		v1331 = v1351
		goto L241
	} else {
		goto L246
	}
L244:
	;
	goto L245
L245:
	;
	goto L242
L246:
	;
	v1388 = v1352
	goto L236
L247:
	;
	v1354 = v1346
	goto L237
L248:
	;
	v1374 = int32(1)
	v1376 = int32(9)
	v1377 = base.I32_rem_s(v1216-v1374, v1376)
	v1414 = v1354
	v1420 = v1377 + (v1354-v1213)>>(uint(int32(2))%32)*v1376 + v1374
	v1432 = v1376 - v1377
	goto L235
L249:
	;
	v1445 = v1435 + int32(16035028)
	v1448 = v1420
	goto L252
L250:
	;
	v1474 = v1420
	goto L251
L251:
	;
	if v1311 != v1474 {
		goto L213
	} else {
		goto L255
	}
L252:
	;
	v1461 = v1448 - int32(1)
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1445)), 0, 4)))
	v1465 = base.I32_rem_s(v1433, v1462)
	if v1465 == int32(0) {
		v1445 = v1445 + int32(4)
		v1448 = v1461
		goto L252
	} else {
		goto L254
	}
L253:
	;
	v1474 = v1461
	goto L251
L254:
	;
	goto L253
L255:
	;
	goto L214
L256:
	;
	v2193 = base.I32_rem_s(v1210, int32(9))
	if v2193 == int32(0) {
		goto L416
	} else {
		goto L417
	}
L257:
	;
	v1518 = int32(8)
	goto L259
L258:
	;
	v1518 = v1512
	goto L259
L259:
	;
	if v1512 < v1515 {
		goto L260
	} else {
		goto L261
	}
L260:
	;
	v1520 = v1515
	goto L262
L261:
	;
	v1520 = int32(0)
	goto L262
L262:
	;
	v1523 = base.I32_div_u_s(v1518+v1520, int32(9))
	v1525 = int32(0)
	v1526 = v1228 - v1311
	v1528 = base.B2i32(v1525 < v1526)
	if v1525 < v1526 {
		goto L263
	} else {
		goto L264
	}
L263:
	;
	v1529 = int32(8)
	goto L265
L264:
	;
	v1529 = v1525
	goto L265
L265:
	;
	if v1525 < v1526 {
		goto L266
	} else {
		goto L267
	}
L266:
	;
	v1531 = v1526
	goto L268
L267:
	;
	v1531 = int32(0)
	goto L268
L268:
	;
	v1534 = base.I32_div_u_s(v1529+v1531, int32(9))
	v1535 = v1523 + v1534
	v1536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v1535 <= v1536 {
		goto L269
	} else {
		goto L270
	}
L269:
	;
	v2189 = v1474
	v2190 = v1512
	v2191 = v1520
	goto L256
L270:
	;
	goto L271
L271:
	;
	v1539 = v1535 - v1536
	if v1523 < v1539 {
		v3033 = int32(2)
		goto L211
	} else {
		goto L272
	}
L272:
	;
	v1543 = (v1523 - v1539) * int32(9)
	v1544 = v1520 - v1543
	v1546 = v1474 - (v1227 + v1544)
	if int32(0) < v1546 {
		goto L274
	} else {
		goto L275
	}
L273:
	;
	v2178 = v1474 - v1544
	if v1311 < v2178 {
		v2189 = v2178
		v2190 = int32(1)
		v2191 = v1543
		goto L256
	} else {
		goto L413
	}
L274:
	;
	v1564 = base.I32_div_u_s(v1546+int32(8), int32(9))
	v1571 = v1564
	goto L276
L275:
	;
	v1565 = int32(0)
	v1569 = base.I32_div_u_s(v1565-v1546, int32(9))
	v1571 = v1565 - v1569
	goto L276
L276:
	;
	v1573 = int32(0)
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v1573 < v1574 {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v1577 = int32(8)
	goto L279
L278:
	;
	v1577 = v1573
	goto L279
L279:
	;
	v1580 = base.I32_div_s(v1577+v1574, int32(9))
	v1582 = int32(0)
	v1583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v1582 < v1583 {
		goto L280
	} else {
		goto L281
	}
L280:
	;
	v1586 = int32(8)
	goto L282
L281:
	;
	v1586 = v1582
	goto L282
L282:
	;
	v1589 = base.I32_div_s(v1586+v1583, int32(9))
	v1590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	switch int32(2) {
	case 0:
		goto L284
	default:
		v1601 = int32(5)
		goto L283
	case 3:
		goto L286
	case 4:
		goto L285
	}
L283:
	;
	v1602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1603 = v1571 + v1580
	if v1590 < v1603 {
		goto L293
	} else {
		goto L294
	}
L284:
	;
	v1601 = int32(10)
	goto L283
L285:
	;
	v1598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v1598 != 0 {
		goto L290
	} else {
		goto L291
	}
L286:
	;
	v1594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v1594 != 0 {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v1595 = int32(10)
	goto L289
L288:
	;
	v1595 = int32(0)
	goto L289
L289:
	;
	v1601 = v1595
	goto L283
L290:
	;
	v1599 = int32(0)
	goto L292
L291:
	;
	v1599 = int32(10)
	goto L292
L292:
	;
	v1601 = v1599
	goto L283
L293:
	;
	v1606 = v1590 - v1580
	v1609 = v1606 * int32(9)
	v1610 = v1606
	goto L295
L294:
	;
	v1609 = v1546
	v1610 = v1571
	goto L295
L295:
	;
	if v1609+v1574 < int32(0) {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	v1615 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1602)), 0, 4))) = v1615
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v1615)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	goto L273
L297:
	;
	goto L298
L298:
	;
	v1622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if l1 != l1 {
		goto L299
	} else {
		goto L300
	}
L299:
	;
	if v1610 < v1589 {
		goto L303
	} else {
		goto L304
	}
L300:
	;
	v1690 = v1602
	v1691 = v1622
	goto L301
L301:
	;
	if v1589 < v1610 {
		goto L317
	} else {
		goto L318
	}
L302:
	;
	v1678 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v1678)
	if v1580 < v1590 {
		goto L312
	} else {
		goto L313
	}
L303:
	;
	v1625 = v1589
	goto L305
L304:
	;
	v1625 = v1610
	goto L305
L305:
	;
	v1628 = (v1580 + v1625) << (uint(int32(2)) % 32)
	if v1628 <= int32(0) {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v1668 = v1602
	v1669 = v1602
	goto L302
L307:
	;
	goto L308
L308:
	;
	v1631 = int32(2)
	v1644 = v1580<<(uint(v1631)%32) + v1625<<(uint(v1631)%32) + v1602 - int32(4)
	v1645 = v1622 + v1628
	goto L309
L309:
	;
	v1655 = int32(4)
	v1656 = v1645 - v1655
	v1657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1656)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1644)), 0, 4))) = v1657
	if base.Ui32(v1622) < base.Ui32(v1656) {
		v1644 = v1644 - v1655
		v1645 = v1656
		goto L309
	} else {
		goto L311
	}
L310:
	;
	v1662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1668 = v1662
	v1669 = v1662
	goto L302
L311:
	;
	goto L310
L312:
	;
	v1681 = v1580
	goto L314
L313:
	;
	v1681 = v1590
	goto L314
L314:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1681 * int32(9)
	v1690 = v1668
	v1691 = v1669
	goto L301
L315:
	;
	goto L273
L316:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v2132
	goto L315
L317:
	;
	if v1590 < v1603 {
		goto L320
	} else {
		goto L321
	}
L318:
	;
	goto L319
L319:
	;
	v1717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v1717 <= v1609 {
		v2132 = v1609
		goto L316
	} else {
		goto L324
	}
L320:
	;
	v1702 = v1590
	goto L322
L321:
	;
	v1702 = v1603
	goto L322
L322:
	;
	v1706 = (v1702 - (v1580 + v1589)) << (uint(int32(2)) % 32)
	if v1706 == int32(0) {
		v2132 = v1609
		goto L316
	} else {
		goto L323
	}
L323:
	;
	v1709 = int32(2)
	base.MemoryFill(m, v1690+v1580<<(uint(v1709)%32)+v1589<<(uint(v1709)%32), int32(0), v1706)
	v2132 = v1609
	goto L316
L324:
	;
	v1719 = v1610 + v1580
	v1723 = v1719<<(uint(int32(2))%32) - int32(4)
	v1724 = v1690 + v1723
	v1726 = v1610 * int32(9)
	if v1726 == v1609 {
		goto L328
	} else {
		goto L329
	}
L325:
	;
	if v1889 <= int32(999999999) {
		goto L356
	} else {
		goto L357
	}
L326:
	;
	v1879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1724)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1724)), 0, 4))) = v1879 + int32(1)
	v1883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1724)), 0, 4)))
	v1888 = v1724
	v1889 = v1883
	goto L325
L327:
	;
	if int32(0) < v1719 {
		goto L326
	} else {
		goto L354
	}
L328:
	;
	v1728 = v1723 + v1691
	switch v1601 {
	case 0:
		goto L335
	default:
		goto L333
	case 5:
		goto L334
	}
L329:
	;
	goto L330
L330:
	;
	v1808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1724)), 0, 4)))
	v1809 = int32(2)
	v1818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1726<<(uint(v1809)%32)+(v1609^int32(-1))<<(uint(v1809)%32)+int32(16035024))), 0, 4)))
	v1819 = base.I32_div_s(v1808, v1818)
	v1820 = int32(10)
	v1821 = base.I32_div_s(v1819, v1820)
	v1824 = v1819 - v1821*v1820
	if v1601 < v1824 {
		goto L348
	} else {
		goto L349
	}
L331:
	;
	v1801 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1690)), 0, 4))) = v1801
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v1801)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	goto L273
L332:
	;
	v1800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1724)), 0, 4)))
	v1888 = v1724
	v1889 = v1800
	goto L325
L333:
	;
	if v1719 == int32(0) {
		goto L331
	} else {
		goto L346
	}
L334:
	;
	v1754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1728)), 4, 4)))
	if int32(599999999) < v1754 {
		goto L327
	} else {
		goto L341
	}
L335:
	;
	v1729 = v1589 - v1610
	if v1729 <= int32(0) {
		goto L333
	} else {
		goto L336
	}
L336:
	;
	v1741 = v1728 + v1729<<(uint(int32(2))%32)
	goto L337
L337:
	;
	v1750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741)), 0, 4)))
	if v1750 != 0 {
		goto L327
	} else {
		goto L339
	}
L338:
	;
	goto L333
L339:
	;
	v1752 = v1741 - int32(4)
	if base.Ui32(v1728) < base.Ui32(v1752) {
		v1741 = v1752
		goto L337
	} else {
		goto L340
	}
L340:
	;
	goto L338
L341:
	;
	if v1754 < int32(500000000) {
		goto L333
	} else {
		goto L342
	}
L342:
	;
	goto L327
L346:
	;
	goto L332
L347:
	;
	v1840 = (v1838 - v1824) * v1818
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1724)), 0, 4))) = v1840
	v1888 = v1724
	v1889 = v1840
	goto L325
L348:
	;
	v1838 = v1819 + int32(10)
	goto L347
L349:
	;
	if v1601 != int32(5) {
		v1838 = v1819
		goto L347
	} else {
		goto L350
	}
L350:
	;
	if v1824 != int32(5) {
		v1838 = v1819
		goto L347
	} else {
		goto L351
	}
L351:
	;
	goto L348
L354:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1724)), 4, 4))) = int32(1000000000)
	v1862 = v1724 + int32(4)
	v1863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1862)), 0, 4)))
	v1888 = v1862
	v1889 = v1863
	goto L325
L355:
	;
	if v1589 <= v2069 {
		goto L397
	} else {
		goto L398
	}
L356:
	;
	v1901 = int32(2)
	v1907 = int32(8)
	v1913 = int32(-5) - v1888
	v1917 = v1888
	v1918 = v1888 + v1719<<(uint(v1901)%32) - v1580<<(uint(v1901)%32) + v1907
	v1919 = v1888 + v1907
	goto L359
L357:
	;
	goto L358
L358:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 0, 4))) = v1889 - int32(1000000000)
	v1972 = v1888 - int32(4)
	goto L372
L359:
	;
	v1928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1917)), 0, 4)))
	if v1928 != 0 {
		v2064 = v1609
		v2066 = v1917
		v2069 = v1610
		v2070 = v1580
		goto L355
	} else {
		goto L361
	}
L360:
	;
	v1939 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v1939)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
	if v1939 < v1609 {
		goto L363
	} else {
		goto L364
	}
L361:
	;
	v1929 = int32(4)
	v1930 = v1913 + v1929
	v1932 = v1919 - v1929
	v1934 = v1918 - v1929
	v1935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v1917 != v1935 {
		v1913 = v1930
		v1917 = v1917 - v1929
		v1918 = v1934
		v1919 = v1932
		goto L359
	} else {
		goto L362
	}
L362:
	;
	goto L360
L363:
	;
	v1947 = v1609
	goto L365
L364:
	;
	v1947 = v1939
	goto L365
L365:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v1947
	if v1610 < int32(0) {
		goto L315
	} else {
		goto L366
	}
L366:
	;
	if base.Ui32(v1932) < base.Ui32(v1934) {
		goto L367
	} else {
		goto L368
	}
L367:
	;
	v1952 = v1934
	goto L369
L368:
	;
	v1952 = v1932
	goto L369
L369:
	;
	v1957 = (v1952+v1930)&int32(-4) + int32(4)
	if v1957 == int32(0) {
		goto L315
	} else {
		goto L370
	}
L370:
	;
	base.MemoryFill(m, v1935, int32(0), v1957)
	goto L273
L371:
	;
	v2000 = v1610 - int32(1)
	v2001 = base.B2i32(v1719 < v1590)
	if v1719 < v1590 {
		goto L379
	} else {
		goto L380
	}
L372:
	;
	v1983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v1972) < base.Ui32(v1983) {
		goto L371
	} else {
		goto L374
	}
L373:
	;
	v2064 = v1609
	v2066 = v1994 + int32(4)
	v2069 = v1610
	v2070 = v1580
	goto L355
L374:
	;
	v1987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1972)), 0, 4)))
	v1989 = base.B2i32(v1987 < int32(999999999))
	if v1987 < int32(999999999) {
		goto L375
	} else {
		goto L376
	}
L375:
	;
	v1990 = int32(1)
	goto L377
L376:
	;
	v1990 = int32(-999999999)
	goto L377
L377:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1972)), 0, 4))) = v1990 + v1987
	v1994 = v1972 - int32(4)
	if v1989 == int32(0) {
		v1972 = v1994
		goto L372
	} else {
		goto L378
	}
L378:
	;
	goto L373
L379:
	;
	v2002 = v1610
	goto L381
L380:
	;
	v2002 = v2000
	goto L381
L381:
	;
	v2003 = int32(0)
	if v2003 < v2002 {
		goto L382
	} else {
		goto L383
	}
L382:
	;
	v2006 = v2002
	goto L384
L383:
	;
	v2006 = v2003
	goto L384
L384:
	;
	v2007 = v1580 + v2006
	v2010 = v1983 + v2007<<(uint(int32(2))%32)
	if int32(0) < v2007 {
		goto L385
	} else {
		goto L386
	}
L385:
	;
	v2019 = v2010
	goto L388
L386:
	;
	v2040 = v2010
	goto L387
L387:
	;
	if v1719 < v1590 {
		goto L391
	} else {
		goto L392
	}
L388:
	;
	v2031 = v2019 - int32(4)
	v2032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2031)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2019)), 0, 4))) = v2032
	v2034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v2034) < base.Ui32(v2031) {
		v2019 = v2031
		goto L388
	} else {
		goto L390
	}
L389:
	;
	v2040 = v2031
	goto L387
L390:
	;
	goto L389
L391:
	;
	v2051 = v1609
	goto L393
L392:
	;
	v2051 = v2000 * int32(9)
	goto L393
L393:
	;
	goto L394
L394:
	;
	goto L396
L396:
	;
	v2054 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2040)), 0, 4))) = v2054
	v2056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v2056 + v2054
	v2064 = v2051
	v2066 = v2040
	v2069 = v2002
	v2070 = v1580 + v2054
	goto L355
L397:
	;
	v2111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v2113 = base.I32_rem_s(v2111, int32(9))
	if v2113 == int32(0) {
		goto L407
	} else {
		goto L408
	}
L398:
	;
	if v2064|v2070 != 0 {
		goto L399
	} else {
		goto L400
	}
L399:
	;
	v2081 = v2069 + v2070
	goto L401
L400:
	;
	v2081 = int32(1)
	goto L401
L401:
	;
	if v1590 <= v2081 {
		goto L397
	} else {
		goto L402
	}
L402:
	;
	v2083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v2084 = int32(2)
	v2085 = v2081 << (uint(v2084) % 32)
	v2086 = v2083 + v2085
	v2088 = v2086 + int32(4)
	v2091 = v1590<<(uint(v2084)%32) + v2083
	if base.Ui32(v2091) < base.Ui32(v2088) {
		goto L403
	} else {
		goto L404
	}
L403:
	;
	v2093 = v2088
	goto L405
L404:
	;
	v2093 = v2091
	goto L405
L405:
	;
	v2101 = (v2093+(v2083^int32(-1))-v2085)&int32(-4) + int32(4)
	if v2101 == int32(0) {
		goto L397
	} else {
		goto L406
	}
L406:
	;
	base.MemoryFill(m, v2086, int32(0), v2101)
	goto L397
L407:
	;
	v2126 = int32(0)
	if v2126 < v2064 {
		goto L410
	} else {
		goto L411
	}
L408:
	;
	v2116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2066)), 0, 4)))
	v2121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2113<<(uint(int32(2))%32)+int32(16035024))), 0, 4)))
	if v2116 < v2121 {
		goto L407
	} else {
		goto L409
	}
L409:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v2111 + int32(1)
	goto L407
L410:
	;
	v2129 = v2064
	goto L412
L411:
	;
	v2129 = v2126
	goto L412
L412:
	;
	v2132 = v2129
	goto L316
L413:
	;
	v2180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v2181 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2180)), 0, 4))) = v2181
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v2181)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	v3061 = int32(1)
	goto L207
L414:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v2191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1531
	v3033 = v2190
	goto L211
L415:
	;
	if base.Ui32(int32(9)) <= base.Ui32(v2461) {
		goto L463
	} else {
		goto L464
	}
L416:
	;
	if v1228 < v1311 {
		goto L419
	} else {
		goto L420
	}
L417:
	;
	goto L418
L418:
	;
	if int32(0) < v1210 {
		goto L425
	} else {
		goto L426
	}
L419:
	;
	v2197 = v1228
	goto L421
L420:
	;
	v2197 = v1311
	goto L421
L421:
	;
	v2461 = v2197
	v2463 = v1311
	v2464 = v2189
	v2469 = v1228
	goto L415
L422:
	;
	v2451 = v2439 + v1228
	v2452 = v2451 - v1531
	if base.B2i32(int32(0)-v2439 == v1210)&base.B2i32(v2452 < int32(9)) != 0 {
		goto L414
	} else {
		goto L462
	}
L423:
	;
	v2328 = int32(0)
	if v2328 <= v1311 {
		goto L446
	} else {
		goto L447
	}
L424:
	;
	v2217 = int32(0)
	if v2217 < v2189 {
		goto L430
	} else {
		goto L431
	}
L425:
	;
	v2201 = int32(9) - v2193
	if v2193 <= v1311 {
		v2214 = v2201
		v2215 = v2193
		goto L424
	} else {
		goto L428
	}
L426:
	;
	goto L427
L427:
	;
	v2203 = int32(9)
	v2207 = base.I32_rem_u_s(int32(0)-v1210, v2203)
	v2208 = v2203 - v2207
	v2209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v2207 <= v2209*v2203-v2189 {
		v2325 = v2207
		v2326 = v2208
		goto L423
	} else {
		goto L429
	}
L428:
	;
	v2325 = v2201
	v2326 = v2193
	goto L423
L429:
	;
	v2214 = v2207
	v2215 = v2208
	goto L424
L430:
	;
	v2220 = int32(8)
	goto L432
L431:
	;
	v2220 = v2217
	goto L432
L432:
	;
	v2223 = base.I32_div_s(v2220+v2189, int32(9))
	v2224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v2226 = int32(0)
	if v2226 <= v1311 {
		goto L433
	} else {
		goto L434
	}
L433:
	;
	v2229 = int32(8)
	goto L435
L434:
	;
	v2229 = v2226
	goto L435
L435:
	;
	v2233 = int32(9)
	v2234 = base.I32_div_s(v1311+v2229+int32(1), v2233)
	v2237 = v2224 + v2234<<(uint(int32(2))%32)
	v2239 = v2237 - int32(4)
	v2241 = base.I32_rem_s(v1311, v2233)
	if v2241 < v2215 {
		goto L436
	} else {
		goto L437
	}
L436:
	;
	v2245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2239)), 0, 4)))
	v2248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2214<<(uint(int32(2))%32))), 16035024, 4)))
	v2249 = base.I32_div_s(v2245, v2248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2237-int32(8))), 0, 4))) = v2249
	goto L438
L437:
	;
	goto L438
L438:
	;
	if v2223 <= v2234 {
		goto L440
	} else {
		goto L441
	}
L439:
	;
	v2320 = base.I32_rem_s(v2302, v2306)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2305)), 0, 4))) = v2320 * v2309
	v2439 = int32(0) - v2215
	goto L422
L440:
	;
	v2252 = int32(2)
	v2254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2214<<(uint(v2252)%32))), 16035024, 4)))
	v2259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2215<<(uint(v2252)%32)+int32(16035024))), 0, 4)))
	v2260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2239)), 0, 4)))
	v2302 = v2260
	v2305 = v2239
	v2306 = v2254
	v2309 = v2259
	goto L439
L441:
	;
	goto L442
L442:
	;
	v2261 = int32(2)
	v2268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2214<<(uint(v2261)%32))), 16035024, 4)))
	v2273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2215<<(uint(v2261)%32)+int32(16035024))), 0, 4)))
	v2274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2239)), 0, 4)))
	v2275 = v2274
	v2278 = v2239
	goto L443
L443:
	;
	v2293 = base.I32_rem_s(v2275, v2268)
	v2296 = v2278 + int32(4)
	v2297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2296)), 0, 4)))
	v2298 = base.I32_div_s(v2297, v2268)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2278)), 0, 4))) = v2293*v2273 + v2298
	if base.Ui32(v2296) < base.Ui32(v2224+v2223<<(uint(v2261)%32)-int32(4)) {
		v2275 = v2297
		v2278 = v2296
		goto L443
	} else {
		goto L445
	}
L444:
	;
	v2302 = v2297
	v2305 = v2296
	v2306 = v2268
	v2309 = v2273
	goto L439
L445:
	;
	goto L444
L446:
	;
	v2331 = int32(8)
	goto L448
L447:
	;
	v2331 = v2328
	goto L448
L448:
	;
	v2336 = base.I32_div_s(v1311+v2331+int32(1), int32(9))
	v2337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v2339 = int32(0)
	if v2339 < v2189 {
		goto L449
	} else {
		goto L450
	}
L449:
	;
	v2342 = int32(8)
	goto L451
L450:
	;
	v2342 = v2339
	goto L451
L451:
	;
	v2344 = int32(9)
	v2345 = base.I32_div_s(v2342+v2189, v2344)
	v2348 = v2337 + v2345<<(uint(int32(2))%32)
	v2350 = v2348 - int32(4)
	v2355 = base.I32_rem_s(v2189-int32(1), v2344)
	if base.Ui32(int32(8)-v2355) < base.Ui32(v2325) {
		goto L452
	} else {
		goto L453
	}
L452:
	;
	v2358 = int32(2)
	v2360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2326<<(uint(v2358)%32))), 16035024, 4)))
	v2361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2350)), 0, 4)))
	v2364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2325<<(uint(v2358)%32))), 16035024, 4)))
	v2365 = base.I32_rem_s(v2361, v2364)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2348)), 0, 4))) = v2360 * v2365
	goto L454
L453:
	;
	goto L454
L454:
	;
	if v2345 <= v2336 {
		goto L456
	} else {
		goto L457
	}
L455:
	;
	v2428 = base.I32_div_s(v2412, v2410)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2414)), 0, 4))) = v2428
	v2439 = v2325
	goto L422
L456:
	;
	v2371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2325<<(uint(int32(2))%32))), 16035024, 4)))
	v2372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2350)), 0, 4)))
	v2410 = v2371
	v2412 = v2372
	v2414 = v2350
	goto L455
L457:
	;
	goto L458
L458:
	;
	v2373 = int32(2)
	v2378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2326<<(uint(v2373)%32))), 16035024, 4)))
	v2381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2325<<(uint(v2373)%32))), 16035024, 4)))
	v2382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2350)), 0, 4)))
	v2385 = v2382
	v2387 = v2350
	goto L459
L459:
	;
	v2401 = base.I32_div_s(v2385, v2381)
	v2403 = v2387 - int32(4)
	v2404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2403)), 0, 4)))
	v2405 = base.I32_rem_s(v2404, v2381)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2387)), 0, 4))) = v2401 + v2405*v2378
	if base.Ui32(v2337+v2336<<(uint(v2373)%32)) < base.Ui32(v2387) {
		v2385 = v2404
		v2387 = v2403
		goto L459
	} else {
		goto L461
	}
L460:
	;
	v2410 = v2381
	v2412 = v2404
	v2414 = v2403
	goto L455
L461:
	;
	goto L460
L462:
	;
	v2461 = v2452
	v2463 = v1311 + v2439
	v2464 = v2189 + v2439
	v2469 = v2451
	goto L415
L463:
	;
	if int32(0) < v2461 {
		goto L467
	} else {
		goto L468
	}
L464:
	;
	v2749 = v2463
	v2750 = v2464
	v2755 = v2469
	goto L465
L465:
	;
	v2762 = int32(0)
	if v2762 < v2750 {
		goto L504
	} else {
		goto L505
	}
L466:
	;
	v2740 = v2731 * int32(9)
	v2749 = v2740 + v2463
	v2750 = v2740 + v2464
	v2755 = v2740 + v2469
	goto L465
L467:
	;
	v2480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v2482 = int32(0)
	if v2482 <= v2463 {
		goto L470
	} else {
		goto L471
	}
L468:
	;
	goto L469
L469:
	;
	v2615 = base.I32_div_u_s(int32(1)-v2461, int32(9))
	v2617 = v2615 << (uint(int32(2)) % 32)
	v2618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v2620 = int32(0)
	if v2620 < v2464 {
		goto L488
	} else {
		goto L489
	}
L470:
	;
	v2485 = int32(8)
	goto L472
L471:
	;
	v2485 = v2482
	goto L472
L472:
	;
	v2489 = int32(9)
	v2490 = base.I32_div_s(v2463+v2485+int32(1), v2489)
	v2491 = int32(2)
	v2493 = v2480 + v2490<<(uint(v2491)%32)
	v2495 = base.I32_div_u_s(v2461, v2489)
	v2499 = (v2495 ^ int32(-1)) << (uint(v2491) % 32)
	v2500 = v2493 + v2499
	v2502 = int32(0)
	if v2502 < v2464 {
		goto L473
	} else {
		goto L474
	}
L473:
	;
	v2505 = int32(8)
	goto L475
L474:
	;
	v2505 = v2502
	goto L475
L475:
	;
	v2508 = base.I32_div_s(v2505+v2464, int32(9))
	v2511 = v2480 + v2508<<(uint(int32(2))%32)
	v2512 = v2511 + v2499
	if base.Ui32(v2500) <= base.Ui32(v2512) {
		goto L476
	} else {
		goto L477
	}
L476:
	;
	v2517 = int32(0) - v2495<<(uint(int32(2))%32)
	v2523 = v2493 - int32(4)
	goto L479
L477:
	;
	v2551 = v2500
	goto L478
L478:
	;
	v2567 = v2511 - int32(4)
	if base.Ui32(v2551) <= base.Ui32(v2567) {
		goto L482
	} else {
		goto L483
	}
L479:
	;
	v2539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2523)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2523+v2517)), 0, 4))) = v2539
	v2542 = v2523 + int32(4)
	if base.Ui32(v2542+v2517) <= base.Ui32(v2512) {
		v2523 = v2542
		goto L479
	} else {
		goto L481
	}
L480:
	;
	v2551 = v2542 - v2495<<(uint(int32(2))%32)
	goto L478
L481:
	;
	goto L480
L482:
	;
	v2572 = v2551
	goto L485
L483:
	;
	goto L484
L484:
	;
	v2731 = int32(0) - v2495
	goto L466
L485:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2572)), 0, 4))) = int32(0)
	v2590 = v2572 + int32(4)
	if base.Ui32(v2590) <= base.Ui32(v2567) {
		v2572 = v2590
		goto L485
	} else {
		goto L487
	}
L486:
	;
	goto L484
L487:
	;
	goto L486
L488:
	;
	v2623 = int32(8)
	goto L490
L489:
	;
	v2623 = v2620
	goto L490
L490:
	;
	v2626 = base.I32_div_s(v2623+v2464, int32(9))
	v2631 = v2618 + v2626<<(uint(int32(2))%32) - int32(4)
	v2633 = int32(0)
	if v2633 <= v2463 {
		goto L491
	} else {
		goto L492
	}
L491:
	;
	v2636 = int32(8)
	goto L493
L492:
	;
	v2636 = v2633
	goto L493
L493:
	;
	v2641 = base.I32_div_s(v2463+v2636+int32(1), int32(9))
	v2644 = v2618 + v2641<<(uint(int32(2))%32)
	v2646 = v2644 - int32(4)
	if v2626 < v2641 {
		goto L494
	} else {
		goto L495
	}
L494:
	;
	v2696 = v2631 + v2617
	goto L496
L495:
	;
	v2653 = v2631
	goto L497
L496:
	;
	if base.Ui32(v2696) < base.Ui32(v2646) {
		v2731 = v2615
		goto L466
	} else {
		goto L500
	}
L497:
	;
	v2669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2653)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2653+v2617)), 0, 4))) = v2669
	v2672 = v2653 - int32(4)
	if base.Ui32(v2617+v2646) <= base.Ui32(v2672+v2617) {
		v2653 = v2672
		goto L497
	} else {
		goto L499
	}
L498:
	;
	v2696 = v2672 + v2615<<(uint(int32(2))%32)
	goto L496
L499:
	;
	goto L498
L500:
	;
	v2701 = v2696
	goto L501
L501:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2701)), 0, 4))) = int32(0)
	if base.Ui32(v2644) <= base.Ui32(v2701) {
		v2701 = v2701 - int32(4)
		goto L501
	} else {
		goto L503
	}
L502:
	;
	v2731 = v2615
	goto L466
L503:
	;
	goto L502
L504:
	;
	v2767 = int32(8)
	goto L506
L505:
	;
	v2767 = v2762
	goto L506
L506:
	;
	v2770 = base.I32_div_s(v2767+v2750, int32(9))
	v2772 = int32(0)
	if v2772 <= v2749 {
		goto L507
	} else {
		goto L508
	}
L507:
	;
	v2775 = int32(8)
	goto L509
L508:
	;
	v2775 = v2772
	goto L509
L509:
	;
	v2780 = base.I32_div_s(v2749+v2775+int32(1), int32(9))
	if v2755 != 0 {
		goto L510
	} else {
		goto L511
	}
L510:
	;
	v2782 = int32(0)
	if v2782 < v2755 {
		goto L513
	} else {
		goto L514
	}
L511:
	;
	v2791 = v2762
	goto L512
L512:
	;
	if v2770 <= v2791 {
		goto L516
	} else {
		goto L517
	}
L513:
	;
	v2785 = int32(8)
	goto L515
L514:
	;
	v2785 = v2782
	goto L515
L515:
	;
	v2788 = base.I32_div_s(v2785+v2755, int32(9))
	v2791 = v2788 - int32(1)
	goto L512
L516:
	;
	v2793 = v2791 - v2770
	v2797 = (v2793 + int32(1)) & int32(3)
	if v2797 != 0 {
		goto L519
	} else {
		goto L520
	}
L517:
	;
	goto L518
L518:
	;
	if v2780-int32(1) <= v2791 {
		goto L414
	} else {
		goto L529
	}
L519:
	;
	v2804 = v2791 << (uint(int32(2)) % 32)
	v2807 = v2797
	goto L522
L520:
	;
	v2827 = v2791
	goto L521
L521:
	;
	if base.Ui32(v2793) < base.Ui32(int32(3)) {
		goto L414
	} else {
		goto L525
	}
L522:
	;
	v2819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2819+v2804)), 0, 4))) = int32(0)
	v2826 = v2807 - int32(1)
	if v2826 != 0 {
		v2804 = v2804 - int32(4)
		v2807 = v2826
		goto L522
	} else {
		goto L524
	}
L523:
	;
	v2827 = v2791 - v2797
	goto L521
L524:
	;
	goto L523
L525:
	;
	v2854 = v2827 << (uint(int32(2)) % 32)
	v2857 = v2827 + int32(1)
	goto L526
L526:
	;
	v2869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v2871 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2869+v2854)), 0, 4))) = v2871
	v2873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v2875 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2873+v2854-v2875)), 0, 4))) = v2871
	v2879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2879+v2854-int32(8))), 0, 4))) = v2871
	v2885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2885+v2854-int32(12))), 0, 4))) = v2871
	v2894 = v2857 - v2875
	if v2770 < v2894 {
		v2854 = v2854 - int32(16)
		v2857 = v2894
		goto L526
	} else {
		goto L528
	}
L527:
	;
	goto L414
L528:
	;
	goto L527
L529:
	;
	v2906 = (v2780 + (v2791 ^ int32(-1))) & int32(3)
	if v2906 != 0 {
		goto L530
	} else {
		goto L531
	}
L530:
	;
	v2913 = v2791 << (uint(int32(2)) % 32)
	v2916 = v2906
	goto L533
L531:
	;
	v2936 = v2791
	goto L532
L532:
	;
	if base.Ui32(v2780-v2791-int32(2)) < base.Ui32(int32(3)) {
		goto L414
	} else {
		goto L536
	}
L533:
	;
	v2928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2928+v2913)), 0, 4))) = int32(0)
	v2935 = v2916 - int32(1)
	if v2935 != 0 {
		v2913 = v2913 + int32(4)
		v2916 = v2935
		goto L533
	} else {
		goto L535
	}
L534:
	;
	v2936 = v2791 + v2906
	goto L532
L535:
	;
	goto L534
L536:
	;
	v2964 = v2936 << (uint(int32(2)) % 32)
	v2967 = v2936 ^ int32(-1) + v2780
	goto L537
L537:
	;
	v2979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v2981 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2979+v2964)), 0, 4))) = v2981
	v2983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v2985 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2983+v2964+v2985)), 0, 4))) = v2981
	v2989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2989+v2964+int32(8))), 0, 4))) = v2981
	v2995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2995+v2964+int32(12))), 0, 4))) = v2981
	v3004 = v2967 - v2985
	if v3004 != 0 {
		v2964 = v2964 + int32(16)
		v2967 = v3004
		goto L537
	} else {
		goto L539
	}
L538:
	;
	goto L414
L539:
	;
	goto L538
L540:
	;
	if v3121 != 0 {
		goto L553
	} else {
		goto L554
	}
L541:
	;
	v3089 = int32(8)
	goto L543
L542:
	;
	v3089 = v3081
	goto L543
L543:
	;
	v3092 = base.I32_div_s(v3089+v3086, int32(9))
	v3097 = int32(0)
	v3098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v3097 < v3098 {
		goto L544
	} else {
		goto L545
	}
L544:
	;
	v3101 = int32(8)
	goto L546
L545:
	;
	v3101 = v3097
	goto L546
L546:
	;
	v3104 = base.I32_div_s(v3101+v3098, int32(9))
	v3109 = v3083
	goto L547
L547:
	;
	if base.Ui32(v3083+v3092<<(uint(int32(2))%32)+v3104<<(uint(int32(2))%32)) <= base.Ui32(v3109) {
		goto L549
	} else {
		goto L550
	}
L548:
	;
	v3121 = int32(0)
	goto L540
L549:
	;
	v3121 = int32(1)
	goto L540
L550:
	;
	goto L551
L551:
	;
	v3113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3109)), 0, 4)))
	if v3113 == int32(0) {
		v3109 = v3109 + int32(4)
		goto L547
	} else {
		goto L552
	}
L552:
	;
	goto L548
L553:
	;
	v3122 = v321
	goto L555
L554:
	;
	v3122 = int32(2)
	goto L555
L555:
	;
	v3132 = v3122
	goto L10
L556:
	;
	if int64(-1073741824) <= v1124 {
		v3159 = v3123
		goto L8
	} else {
		goto L557
	}
L557:
	;
	v3132 = int32(1)
	goto L10
L558:
	;
	v3177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v3179 = int32(0)
	v3180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v3179 < v3180 {
		goto L559
	} else {
		goto L560
	}
L559:
	;
	v3183 = int32(8)
	goto L561
L560:
	;
	v3183 = v3179
	goto L561
L561:
	;
	v3186 = base.I32_div_s(v3183+v3180, int32(9))
	v3191 = int32(0)
	v3192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v3191 < v3192 {
		goto L562
	} else {
		goto L563
	}
L562:
	;
	v3195 = int32(8)
	goto L564
L563:
	;
	v3195 = v3191
	goto L564
L564:
	;
	v3198 = base.I32_div_s(v3195+v3192, int32(9))
	v3202 = v3177
	goto L565
L565:
	;
	if base.Ui32(v3202) < base.Ui32(v3177+v3186<<(uint(int32(2))%32)+v3198<<(uint(int32(2))%32)) {
		goto L567
	} else {
		goto L568
	}
L566:
	;
	v3226 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v3226)
	v3231 = v3159
	goto L7
L567:
	;
	v3221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3202)), 0, 4)))
	if v3221 == int32(0) {
		v3202 = v3202 + int32(4)
		goto L565
	} else {
		goto L570
	}
L568:
	;
	goto L569
L569:
	;
	goto L566
L570:
	;
	v3231 = v3159
	goto L7
}
func F_isValidCurveGroup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v6 = (l0 - int32(15)) & int32(65535)
	if base.Ui32(v6) <= base.Ui32(int32(245)) {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(15928288))), 0, 1))))
		v12 = v11
	} else {
		v12 = int32(0)
	}
	return v12
}
func F_isalnum(m *base.Module, l0 int32) int32 {
	return base.B2i32(base.Ui32(l0-int32(48)) < base.Ui32(int32(10))) | base.B2i32(base.Ui32(l0|int32(32)-int32(97)) < base.Ui32(int32(26)))
}
func F_isprint(m *base.Module, l0 int32) int32 {
	return base.B2i32(base.Ui32(l0-int32(32)) < base.Ui32(int32(95)))
}
