package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_addAllButSelfSigned(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int64
	_ = v133
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148, v148__h uint64
	_, _ = v148, v148__h
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int64
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	v4 = int32(0)
	if l0 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l2 != 0 {
		goto L123
	} else {
		goto L124
	}
L2:
	;
	v18 = v4
	v20 = v4
	goto L5
L3:
	;
	goto L4
L4:
	;
	if l1 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L5:
	;
	if l1 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v23 = v22
	goto L9
L8:
	;
	v23 = int32(-1)
	goto L9
L9:
	;
	if v23 <= v18 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v356 = int32(1)
	v357 = v20
	goto L1
L11:
	;
	goto L12
L12:
	;
	if l1 == int32(0) {
		v51 = l1
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 760, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 2052, 4)))
	if v58 == v59 {
		goto L21
	} else {
		goto L22
	}
L14:
	;
	if v18 == int32(0) {
		v51 = l1
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v33 = v18
	v34 = l1
	goto L16
L16:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	if v40 == int32(0) {
		v51 = v40
		goto L13
	} else {
		goto L18
	}
L17:
	;
	v51 = v40
	goto L13
L18:
	;
	v43 = int32(1)
	if base.Ui32(v43) < base.Ui32(v33) {
		v33 = v33 - v43
		v34 = v40
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v18 = v18 + int32(1)
	v20 = v221
	goto L5
L21:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 752, 4)))
	if v61 != 0 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	goto L23
L23:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v127 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L24:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 2044, 4)))
	if v66 != 0 {
		goto L30
	} else {
		goto L31
	}
L25:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	if v62 != 0 {
		v65 = v61
		goto L24
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v65 = v57 + int32(764)
	goto L24
L28:
	;
	goto L27
L29:
	;
	if v58 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if v67 != 0 {
		v70 = v66
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v70 = v57 + int32(2056)
	goto L29
L33:
	;
	goto L32
L34:
	;
	if v122 == int32(0) {
		v221 = v20
		goto L20
	} else {
		goto L51
	}
L35:
	;
	v122 = int32(0)
	goto L34
L36:
	;
	goto L37
L37:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v76 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v113 = F_tolower(m, v111)
	mBase = m.M
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	v115 = F_tolower(m, v114)
	mBase = m.M
	v122 = v113 - v115
	goto L34
L39:
	;
	v77 = int32(1)
	v81 = v65 + v77
	v82 = v70
	v83 = v58 - v77
	v84 = v76
	goto L42
L40:
	;
	v103 = v70
	goto L41
L41:
	;
	v109 = v103
	v111 = int32(0)
	goto L38
L42:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	if v86 == int32(0) {
		v109 = v82
		v111 = v84
		goto L38
	} else {
		goto L44
	}
L43:
	;
	v103 = v98
	goto L41
L44:
	;
	if v83 == int32(0) {
		v109 = v82
		v111 = v84
		goto L38
	} else {
		goto L45
	}
L45:
	;
	if v84 != v86 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v92 = F_tolower(m, v84)
	mBase = m.M
	v93 = F_tolower(m, v86)
	mBase = m.M
	if v92 != v93 {
		v109 = v82
		v111 = v84
		goto L38
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v95 = int32(1)
	v98 = v82 + v95
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	if v99 != 0 {
		v81 = v81 + v95
		v82 = v98
		v83 = v83 - v95
		v84 = v99
		goto L42
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	goto L43
L51:
	;
	goto L23
L52:
	;
	v221 = v20 + int32(1)
	goto L20
L53:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v130 == int32(5) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	goto L55
L55:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v142 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
	goto L52
L57:
	;
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
	goto L52
L59:
	;
	return int32(0)
L60:
	;
	if v142 == int32(0) {
		v356 = v4
		v357 = v20
		goto L1
	} else {
		goto L61
	}
L61:
	;
	v148, v148__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v142, int32(0), v148, v148__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 12, 4))) = v140
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 20, 4))) = v155
	if v155 == int32(5) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162 + int32(1)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v166 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L63:
	;
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 8))) = v159
	goto L62
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v57
	goto L62
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v186
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 4))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 16, 4))) = v142
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v197 <= int32(0) {
		v356 = v4
		v357 = v20
		goto L1
	} else {
		goto L73
	}
L67:
	;
	v186 = v154
	v187 = l0
	goto L66
L68:
	;
	goto L69
L69:
	;
	v172 = v154
	v174 = v166
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v172
	v181 = v172 - int32(1)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 16, 4)))
	if v182 != 0 {
		v172 = v181
		v174 = v182
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v186 = v181
	v187 = v174
	goto L66
L72:
	;
	goto L71
L73:
	;
	goto L52
L74:
	;
	v356 = int32(1)
	v357 = v4
	goto L1
L75:
	;
	goto L76
L76:
	;
	v227 = int32(1)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v228 <= int32(0) {
		v356 = v227
		v357 = v4
		goto L1
	} else {
		goto L77
	}
L77:
	;
	v231 = int32(0)
	if v231 < v228 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v234 = v228
	goto L80
L79:
	;
	v234 = v231
	goto L80
L80:
	;
	v236 = int32(0)
	goto L81
L81:
	;
	if v236 == int32(0) {
		v269 = l1
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v356 = int32(0)
	v357 = v4
	goto L1
L83:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 4, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 760, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 2052, 4)))
	if v276 != v277 {
		goto L89
	} else {
		goto L90
	}
L84:
	;
	v251 = v236
	v252 = l1
	goto L85
L85:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 16, 4)))
	if v258 == int32(0) {
		v269 = v258
		goto L83
	} else {
		goto L87
	}
L86:
	;
	v269 = v258
	goto L83
L87:
	;
	v261 = int32(1)
	if base.Ui32(v261) < base.Ui32(v251) {
		v251 = v251 - v261
		v252 = v258
		goto L85
	} else {
		goto L88
	}
L88:
	;
	goto L86
L89:
	;
	v356 = int32(0)
	v357 = v4
	goto L1
L90:
	;
	goto L91
L91:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 752, 4)))
	if v280 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 2044, 4)))
	if v285 != 0 {
		goto L98
	} else {
		goto L99
	}
L93:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 1))))
	if v281 != 0 {
		v284 = v280
		goto L92
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v284 = v275 + int32(764)
	goto L92
L96:
	;
	goto L95
L97:
	;
	if v276 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L98:
	;
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))))
	if v286 != 0 {
		v289 = v285
		goto L97
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v289 = v275 + int32(2056)
	goto L97
L101:
	;
	goto L100
L102:
	;
	if v341 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L103:
	;
	v341 = int32(0)
	goto L102
L104:
	;
	goto L105
L105:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	if v295 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	v332 = F_tolower(m, v330)
	mBase = m.M
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))))
	v334 = F_tolower(m, v333)
	mBase = m.M
	v341 = v332 - v334
	goto L102
L107:
	;
	v296 = int32(1)
	v300 = v284 + v296
	v301 = v289
	v302 = v276 - v296
	v303 = v295
	goto L110
L108:
	;
	v322 = v289
	goto L109
L109:
	;
	v328 = v322
	v330 = int32(0)
	goto L106
L110:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	if v305 == int32(0) {
		v328 = v301
		v330 = v303
		goto L106
	} else {
		goto L112
	}
L111:
	;
	v322 = v317
	goto L109
L112:
	;
	if v302 == int32(0) {
		v328 = v301
		v330 = v303
		goto L106
	} else {
		goto L113
	}
L113:
	;
	if v303 != v305 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v311 = F_tolower(m, v303)
	mBase = m.M
	v312 = F_tolower(m, v305)
	mBase = m.M
	if v311 != v312 {
		v328 = v301
		v330 = v303
		goto L106
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	v314 = int32(1)
	v317 = v301 + v314
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	if v318 != 0 {
		v300 = v300 + v314
		v301 = v317
		v302 = v302 - v314
		v303 = v318
		goto L110
	} else {
		goto L118
	}
L117:
	;
	goto L116
L118:
	;
	goto L111
L119:
	;
	v345 = v236 + int32(1)
	if v345 == v234 {
		v356 = v227
		v357 = v4
		goto L1
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	goto L82
L122:
	;
	v236 = v345
	goto L81
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v357
	goto L125
L124:
	;
	goto L125
L125:
	;
	return v356
}
