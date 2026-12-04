package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnxfrm_nopad_utf16le_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v193, v193__h uint64
	_, _ = v193, v193__h
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v270, v270__h uint64
	_, _ = v270, v270__h
	var v272, v272__h uint64
	_, _ = v272, v272__h
	var v273, v273__h uint64
	_, _ = v273, v273__h
	var v274, v274__h uint64
	_, _ = v274, v274__h
	var v278, v278__h uint64
	_, _ = v278, v278__h
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	v9 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	v21 = l5 + l6
	v22 = l2 + l3
	if l3 == v9 {
		v97 = l4
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v107 - l5
	if base.Ui32(v107) < base.Ui32(v21) {
		goto L26
	} else {
		goto L27
	}
L2:
	;
	v102 = v97
	v106 = l2
	v107 = l5
	v109 = v9
	goto L1
L3:
	;
	if l4 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v97 = int32(0)
	goto L2
L5:
	;
	goto L6
L6:
	;
	v32 = l4
	v34 = l2
	v37 = l5
	v39 = v9
	goto L8
L7:
	;
	v102 = v32 - int32(1)
	v106 = v90
	v107 = v75
	v109 = v82
	goto L1
L8:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v19+int32(12), v37, v21)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v102 = int32(0)
	v106 = v90
	v107 = v75
	v109 = v82
	goto L1
L10:
	;
	return
L11:
	;
	if v48 <= int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v102 = v32
	v106 = v34
	v107 = v37
	v109 = v39
	goto L1
L13:
	;
	goto L14
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if base.Ui32(int32(65535)) < base.Ui32(v53) {
		v70 = int32(65533)
		goto L15
	} else {
		goto L16
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v70
	v73 = int32(base.Ui32(v70) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v73)
	v75 = v37 + v48
	v76 = int32(2)
	if v22-v34 < v76 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v53)>>(uint(int32(6))%32))&int32(67108860))), 18129440, 4)))
	if v60 == int32(0) {
		v70 = v53
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v53&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v70 = v68
	goto L15
L18:
	;
	v81 = v76
	goto L20
L19:
	;
	v81 = int32(0)
	goto L20
L20:
	;
	v82 = v81 | v39
	v84 = v34 + int32(1)
	if base.Ui32(v84) < base.Ui32(v22) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1, 1))) = uint8(v86)
	v90 = v34 + int32(2)
	goto L23
L22:
	;
	v90 = v84
	goto L23
L23:
	;
	if base.Ui32(v22) <= base.Ui32(v90) {
		goto L7
	} else {
		goto L24
	}
L24:
	;
	v93 = v32 - int32(1)
	if v93 != 0 {
		v32 = v93
		v34 = v90
		v37 = v75
		v39 = v82
		goto L8
	} else {
		goto L25
	}
L25:
	;
	goto L9
L26:
	;
	v119 = int32(2)
	goto L28
L27:
	;
	v119 = int32(0)
	goto L28
L28:
	;
	v120 = v119 | v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v120
	if l7&int32(64) == int32(0) {
		v142 = v106
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v150 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L43
	} else {
		goto L44
	}
L30:
	;
	if v102 == int32(0) {
		v142 = v106
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v129 = l3 - (v106 - l2)
	v131 = v102 << (uint(int32(1)) % 32)
	if base.Ui32(v129) < base.Ui32(v131) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v120 | int32(1)
	goto L34
L33:
	;
	goto L34
L34:
	;
	if base.Ui32(v129) < base.Ui32(v131) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v137 = v129
	goto L37
L36:
	;
	v137 = v131
	goto L37
L37:
	;
	if v137 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	base.MemoryFill(m, v106, int32(0), v137)
	goto L40
L39:
	;
	goto L40
L40:
	;
	v142 = v137 + v106
	goto L29
L41:
	;
	if l7&int32(128) == int32(0) {
		v330 = v142
		goto L84
	} else {
		goto L85
	}
L42:
	;
	goto L41
L43:
	;
	if v150 != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	if v150 == int32(0) {
		goto L42
	} else {
		goto L65
	}
L46:
	;
	v154 = v142 - int32(1)
	if base.Ui32(v154) < base.Ui32(l2) {
		goto L42
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	if base.Ui32(v142) <= base.Ui32(l2) {
		goto L42
	} else {
		goto L53
	}
L49:
	;
	v156 = l2
	v160 = v154
	goto L50
L50:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	v166 = int32(-1)
	v167 = v165 ^ v166
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))) = uint8(v167)
	v170 = v164 ^ v166
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v170)
	v172 = int32(1)
	v173 = v156 + v172
	v175 = v160 - v172
	if base.Ui32(v173) <= base.Ui32(v175) {
		v156 = v173
		v160 = v175
		goto L50
	} else {
		goto L52
	}
L51:
	;
	goto L42
L52:
	;
	goto L51
L53:
	;
	v178 = v142 - l2
	if base.Ui32(v178) < base.Ui32(int32(16)) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v214 = v206
	goto L62
L55:
	;
	v206 = l2
	goto L54
L56:
	;
	goto L57
L57:
	;
	v182 = v178 & int32(-16)
	v184 = l2
	v186 = v182
	goto L58
L58:
	;
	v192 = int32(0)
	base.Simd_p_fx3(m, v184)
	v197 = int32(16)
	v200 = v186 - v197
	if v200 != 0 {
		v184 = v184 + v197
		v186 = v200
		goto L58
	} else {
		goto L60
	}
L59:
	;
	if v178 == v182 {
		goto L42
	} else {
		goto L61
	}
L60:
	;
	goto L59
L61:
	;
	v206 = l2 + v182
	goto L54
L62:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	v220 = v218 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))) = uint8(v220)
	v223 = v214 + int32(1)
	if v223 != v142 {
		v214 = v223
		goto L62
	} else {
		goto L64
	}
L63:
	;
	goto L42
L64:
	;
	goto L63
L65:
	;
	v228 = v142 - int32(1)
	if base.Ui32(v228) <= base.Ui32(l2) {
		goto L42
	} else {
		goto L66
	}
L66:
	;
	v233 = v142 - int32(2)
	v235 = l2 + int32(1)
	if base.Ui32(v235) < base.Ui32(v233) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v297 = v289
	v300 = v292
	goto L81
L68:
	;
	v237 = v233
	goto L70
L69:
	;
	v237 = v235
	goto L70
L70:
	;
	v238 = l2 ^ int32(-1) + v237
	v240 = base.B2i32(v238 != int32(0))
	v242 = int32(1)
	v244 = int32(base.Ui32(v238-v240)>>(uint(v242)%32)) + v240
	v246 = v244 + v242
	if base.Ui32(v246) < base.Ui32(int32(32)) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v289 = l2
	v292 = v228
	goto L67
L72:
	;
	goto L73
L73:
	;
	if base.Ui32(v142) <= base.Ui32(l2) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v258 = v246 & int32(-16)
	v261 = l2
	v263 = v142 - int32(16)
	v264 = v258
	goto L77
L75:
	;
	if base.Ui32(v235+v244) <= base.Ui32(v142+(v244^int32(-1))) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v289 = l2
	v292 = v228
	goto L67
L77:
	;
	v269 = int32(0)
	v273, v273__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v263, v261, v273, v273__h)
	v281 = int32(16)
	v286 = v264 - v281
	if v286 != 0 {
		v261 = v261 + v281
		v263 = v263 - v281
		v264 = v286
		goto L77
	} else {
		goto L79
	}
L78:
	;
	if v246 == v258 {
		goto L42
	} else {
		goto L80
	}
L79:
	;
	goto L78
L80:
	;
	v289 = l2 + v258
	v292 = v228 - v258
	goto L67
L81:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))))
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))) = uint8(v305)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))) = uint8(v304)
	v308 = int32(1)
	v309 = v297 + v308
	v311 = v300 - v308
	if base.Ui32(v309) < base.Ui32(v311) {
		v297 = v309
		v300 = v311
		goto L81
	} else {
		goto L83
	}
L82:
	;
	goto L42
L83:
	;
	goto L82
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v330 - l2
	m.G0 = v19 + int32(16)
	return
L85:
	;
	if base.Ui32(v22) <= base.Ui32(v142) {
		v330 = v142
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v326 = v22 - v142
	if v326 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	base.MemoryFill(m, v142, int32(0), v326)
	goto L89
L88:
	;
	goto L89
L89:
	;
	v330 = v22
	goto L84
}
func F_my_strnxfrm_nopad_utf8mb3_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v264, v264__h uint64
	_, _ = v264, v264__h
	var v265, v265__h uint64
	_, _ = v265, v265__h
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v341, v341__h uint64
	_, _ = v341, v341__h
	var v343, v343__h uint64
	_, _ = v343, v343__h
	var v344, v344__h uint64
	_, _ = v344, v344__h
	var v345, v345__h uint64
	_, _ = v345, v345__h
	var v349, v349__h uint64
	_, _ = v349, v349__h
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	v9 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l4
	v15 = l2 + l3
	v17 = v12 + int32(12)
	v18 = l5 + l6
	if base.Ui32(v15) <= base.Ui32(l2) {
		v173 = l5
		v174 = l2
		v177 = v9
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v190 = l2 + v189
	if l7&int32(64) == int32(0) {
		v212 = v190
		goto L44
	} else {
		goto L45
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v173 - l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v174 - l2
	if base.Ui32(v173) < base.Ui32(v18) {
		goto L41
	} else {
		goto L42
	}
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v34 = v27
	v35 = l5
	v36 = l2
	v39 = v9
	goto L4
L4:
	;
	if v34 == int32(0) {
		v173 = v35
		v174 = v36
		v177 = v39
		goto L2
	} else {
		goto L6
	}
L5:
	;
	v173 = v155
	v174 = v159
	v177 = v164
	goto L2
L6:
	;
	if base.Ui32(v18) <= base.Ui32(v35) {
		v173 = v35
		v174 = v36
		v177 = v39
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v44 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v46 = v44 & int32(255)
	if int32(0) <= v44 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v162 = v160 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v162
	v164 = v156 | v39
	if base.Ui32(v159) < base.Ui32(v15) {
		v34 = v162
		v35 = v155
		v36 = v159
		v39 = v164
		goto L4
	} else {
		goto L40
	}
L9:
	;
	v155 = v148
	v156 = v149
	v159 = v36 + int32(2)
	goto L8
L10:
	;
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46<<(uint(int32(1))%32))), 8966560, 2))))
	v53 = int32(base.Ui32(v51) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v53)
	v55 = int32(2)
	if v15-v36 < v55 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	if base.Ui32(v44) < base.Ui32(int32(-62)) {
		v173 = v35
		v174 = v36
		v177 = v39
		goto L2
	} else {
		goto L19
	}
L13:
	;
	v60 = v55
	goto L15
L14:
	;
	v60 = int32(0)
	goto L15
L15:
	;
	v61 = int32(1)
	v62 = v35 + v61
	v64 = v36 + v61
	if base.Ui32(v15) <= base.Ui32(v64) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v155 = v62
	v156 = v60
	v159 = v64
	goto L8
L17:
	;
	goto L18
L18:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))) = uint8(v51)
	v148 = v62
	v149 = v60
	goto L9
L19:
	;
	if base.Ui32(v44) <= base.Ui32(int32(-33)) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v120 = v119 + v35
	v122 = int32(base.Ui32(v116) >> (uint(int32(8)) % 32))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122<<(uint(int32(2))%32))), 18129440, 4)))
	if v125 != 0 {
		goto L31
	} else {
		goto L32
	}
L21:
	;
	if base.Ui32(v18) < base.Ui32(v35+int32(2)) {
		v173 = v35
		v174 = v36
		v177 = v39
		goto L2
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v44) {
		v173 = v35
		v174 = v36
		v177 = v39
		goto L2
	} else {
		goto L26
	}
L24:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1, 1))))
	v78 = (v74 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v78) {
		v173 = v35
		v174 = v36
		v177 = v39
		goto L2
	} else {
		goto L25
	}
L25:
	;
	v116 = v46<<(uint(int32(6))%32)&int32(1984) | v78
	v119 = int32(2)
	goto L20
L26:
	;
	if base.Ui32(v18) < base.Ui32(v35+int32(3)) {
		v173 = v35
		v174 = v36
		v177 = v39
		goto L2
	} else {
		goto L27
	}
L27:
	;
	v92 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1, 1))))
	if int32(-65) < v92 {
		v173 = v35
		v174 = v36
		v177 = v39
		goto L2
	} else {
		goto L28
	}
L28:
	;
	v95 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2, 1))))
	if int32(-65) < v95 {
		v173 = v35
		v174 = v36
		v177 = v39
		goto L2
	} else {
		goto L29
	}
L29:
	;
	if base.B2i32(v44 == int32(-32))&base.B2i32(base.Ui32(v92) < base.Ui32(int32(-96))) != 0 {
		v173 = v35
		v174 = v36
		v177 = v39
		goto L2
	} else {
		goto L30
	}
L30:
	;
	v103 = int32(63)
	v116 = v95&v103 | (v46<<(uint(int32(12))%32)&int32(61440) | v92&v103<<(uint(int32(6))%32))
	v119 = int32(3)
	goto L20
L31:
	;
	v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v116&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v134 = v131
	v135 = int32(base.Ui32(v131) >> (uint(int32(8)) % 32))
	goto L33
L32:
	;
	v134 = v116
	v135 = v122
	goto L33
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v135)
	v137 = int32(2)
	if v15-v36 < v137 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v142 = v137
	goto L36
L35:
	;
	v142 = int32(0)
	goto L36
L36:
	;
	v144 = v36 + int32(1)
	if base.Ui32(v15) <= base.Ui32(v144) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v155 = v120
	v156 = v142
	v159 = v144
	goto L8
L38:
	;
	goto L39
L39:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))) = uint8(v134)
	v148 = v120
	v149 = v142
	goto L9
L40:
	;
	goto L5
L41:
	;
	v186 = int32(2)
	goto L43
L42:
	;
	v186 = int32(0)
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v186 | v177
	goto L1
L44:
	;
	v221 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L58
	} else {
		goto L59
	}
L45:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v195 == int32(0) {
		v212 = v190
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v198 = l3 - v189
	v200 = v195 << (uint(int32(1)) % 32)
	if base.Ui32(v198) < base.Ui32(v200) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v202 | int32(1)
	goto L49
L48:
	;
	goto L49
L49:
	;
	if base.Ui32(v198) < base.Ui32(v200) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v207 = v198
	goto L52
L51:
	;
	v207 = v200
	goto L52
L52:
	;
	if v207 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	base.MemoryFill(m, v190, int32(0), v207)
	goto L55
L54:
	;
	goto L55
L55:
	;
	v212 = v207 + v190
	goto L44
L56:
	;
	if l7&int32(128) == int32(0) {
		v400 = v212
		goto L99
	} else {
		goto L100
	}
L57:
	;
	goto L56
L58:
	;
	if v221 != 0 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	if v221 == int32(0) {
		goto L57
	} else {
		goto L80
	}
L61:
	;
	v225 = v212 - int32(1)
	if base.Ui32(v225) < base.Ui32(l2) {
		goto L57
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	if base.Ui32(v212) <= base.Ui32(l2) {
		goto L57
	} else {
		goto L68
	}
L64:
	;
	v227 = l2
	v231 = v225
	goto L65
L65:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 1))))
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))))
	v237 = int32(-1)
	v238 = v236 ^ v237
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 1))) = uint8(v238)
	v241 = v235 ^ v237
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v241)
	v243 = int32(1)
	v244 = v227 + v243
	v246 = v231 - v243
	if base.Ui32(v244) <= base.Ui32(v246) {
		v227 = v244
		v231 = v246
		goto L65
	} else {
		goto L67
	}
L66:
	;
	goto L57
L67:
	;
	goto L66
L68:
	;
	v249 = v212 - l2
	if base.Ui32(v249) < base.Ui32(int32(16)) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v285 = v277
	goto L77
L70:
	;
	v277 = l2
	goto L69
L71:
	;
	goto L72
L72:
	;
	v253 = v249 & int32(-16)
	v255 = l2
	v257 = v253
	goto L73
L73:
	;
	v263 = int32(0)
	base.Simd_p_fx3(m, v255)
	v268 = int32(16)
	v271 = v257 - v268
	if v271 != 0 {
		v255 = v255 + v268
		v257 = v271
		goto L73
	} else {
		goto L75
	}
L74:
	;
	if v249 == v253 {
		goto L57
	} else {
		goto L76
	}
L75:
	;
	goto L74
L76:
	;
	v277 = l2 + v253
	goto L69
L77:
	;
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))))
	v291 = v289 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))) = uint8(v291)
	v294 = v285 + int32(1)
	if v294 != v212 {
		v285 = v294
		goto L77
	} else {
		goto L79
	}
L78:
	;
	goto L57
L79:
	;
	goto L78
L80:
	;
	v299 = v212 - int32(1)
	if base.Ui32(v299) <= base.Ui32(l2) {
		goto L57
	} else {
		goto L81
	}
L81:
	;
	v304 = v212 - int32(2)
	v306 = l2 + int32(1)
	if base.Ui32(v306) < base.Ui32(v304) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v368 = v360
	v371 = v363
	goto L96
L83:
	;
	v308 = v304
	goto L85
L84:
	;
	v308 = v306
	goto L85
L85:
	;
	v309 = l2 ^ int32(-1) + v308
	v311 = base.B2i32(v309 != int32(0))
	v313 = int32(1)
	v315 = int32(base.Ui32(v309-v311)>>(uint(v313)%32)) + v311
	v317 = v315 + v313
	if base.Ui32(v317) < base.Ui32(int32(32)) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v360 = l2
	v363 = v299
	goto L82
L87:
	;
	goto L88
L88:
	;
	if base.Ui32(v212) <= base.Ui32(l2) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v329 = v317 & int32(-16)
	v332 = l2
	v334 = v212 - int32(16)
	v335 = v329
	goto L92
L90:
	;
	if base.Ui32(v306+v315) <= base.Ui32(v212+(v315^int32(-1))) {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v360 = l2
	v363 = v299
	goto L82
L92:
	;
	v340 = int32(0)
	v344, v344__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v334, v332, v344, v344__h)
	v352 = int32(16)
	v357 = v335 - v352
	if v357 != 0 {
		v332 = v332 + v352
		v334 = v334 - v352
		v335 = v357
		goto L92
	} else {
		goto L94
	}
L93:
	;
	if v317 == v329 {
		goto L57
	} else {
		goto L95
	}
L94:
	;
	goto L93
L95:
	;
	v360 = l2 + v329
	v363 = v299 - v329
	goto L82
L96:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 1))))
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 1))) = uint8(v376)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))) = uint8(v375)
	v379 = int32(1)
	v380 = v368 + v379
	v382 = v371 - v379
	if base.Ui32(v380) < base.Ui32(v382) {
		v368 = v380
		v371 = v382
		goto L96
	} else {
		goto L98
	}
L97:
	;
	goto L57
L98:
	;
	goto L97
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v400 - l2
	m.G0 = v12 + int32(16)
	return
L100:
	;
	if base.Ui32(v15) <= base.Ui32(v212) {
		v400 = v212
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v397 = v15 - v212
	if v397 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	base.MemoryFill(m, v212, int32(0), v397)
	goto L104
L103:
	;
	goto L104
L104:
	;
	v400 = v15
	goto L99
}
func F_my_strnxfrm_simple_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190, v190__h uint64
	_, _ = v190, v190__h
	var v191, v191__h uint64
	_, _ = v191, v191__h
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v219 int32
	_ = v219
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	if base.Ui32(l3) < base.Ui32(l4) {
		v16 = l3
	} else {
		v16 = l4
	}
	v17 = base.B2i32(base.Ui32(v16) < base.Ui32(l6))
	if base.Ui32(v16) < base.Ui32(l6) {
		v18 = v16
	} else {
		v18 = l6
	}
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if l2 != l5 {
		if v18 != 0 {
			v28 = l5
			v30 = l2
			for {
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v36)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v38)
				v40 = int32(1)
				v41 = v30 + v40
				v43 = v28 + v40
				if base.Ui32(v43) < base.Ui32(l5+v18) {
					v28 = v43
					v30 = v41
					continue
				} else {
					break
				}
				break
			}
			v51 = v43
			v53 = v41
		} else {
			v51 = l5
			v53 = l2
		}
		v104 = v53 - l2
		v110 = v51 - l5
	} else {
		if v18 != 0 {
			v68 = l2
			for {
				v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
				v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v76)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v78)
				v81 = v68 + int32(1)
				if base.Ui32(v81) < base.Ui32(l2+v18) {
					v68 = v81
					continue
				} else {
					break
				}
				break
			}
			v89 = v81
		} else {
			v89 = l2
		}
		v97 = v89 - l2
		v104 = v97
		v110 = v97
	}
	v112 = l2 + v104
	v113 = int32(0)
	if l4 == v18 {
		v130 = v113
		v133 = v112
	} else {
		if l7&int32(64) == int32(0) {
			v130 = v113
			v133 = v112
		} else {
			v119 = l3 - v104
			v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
			v122 = v120 * (l4 - v18)
			v123 = base.B2i32(base.Ui32(v119) < base.Ui32(v122))
			if base.Ui32(v119) < base.Ui32(v122) {
				v124 = v119
			} else {
				v124 = v122
			}
			if v124 == int32(0) {
				v130 = v123
				v133 = v112
			} else {
				if v124 != 0 {
					base.MemoryFill(m, v112, int32(0), v124)
				} else {
				}
				v130 = v123
				v133 = v124 + v112
			}
		}
	}
	v135 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		if v135 != 0 {
			v139 = v133 - int32(1)
			if base.Ui32(v139) < base.Ui32(l2) {
			} else {
				v147 = v139
				v149 = l2
				for {
					v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
					v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
					v157 = int32(-1)
					v158 = v156 ^ v157
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))) = uint8(v158)
					v161 = v155 ^ v157
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v161)
					v163 = int32(1)
					v164 = v149 + v163
					v166 = v147 - v163
					if base.Ui32(v164) <= base.Ui32(v166) {
						v147 = v166
						v149 = v164
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			if base.Ui32(v133) <= base.Ui32(l2) {
			} else {
				v169 = v133 - l2
				if base.Ui32(int32(16)) <= base.Ui32(v169) {
					v173 = v169 & int32(-16)
					v183 = l2
					v186 = v173
					for {
						v189 = int32(0)
						base.Simd_p_fx3(m, v183)
						v194 = int32(16)
						v197 = v186 - v194
						if v197 != 0 {
							v183 = v183 + v194
							v186 = v197
							continue
						} else {
							break
						}
						break
					}
					if v169 == v173 {
					} else {
						v205 = l2 + v173
						v219 = v205
						for {
							v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
							v229 = v227 ^ int32(-1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))) = uint8(v229)
							v232 = v219 + int32(1)
							if v232 != v133 {
								v219 = v232
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					v205 = l2
					v219 = v205
					for {
						v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
						v229 = v227 ^ int32(-1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))) = uint8(v229)
						v232 = v219 + int32(1)
						if v232 != v133 {
							v219 = v232
							continue
						} else {
							break
						}
						break
					}
				}
			}
		}
	} else {
		if v135 == int32(0) {
		} else {
			v237 = v133 - int32(1)
			if base.Ui32(v237) <= base.Ui32(l2) {
			} else {
				v245 = v237
				v247 = l2
				for {
					v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))))
					v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))) = uint8(v254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v253)
					v257 = int32(1)
					v258 = v247 + v257
					v260 = v245 - v257
					if base.Ui32(v258) < base.Ui32(v260) {
						v245 = v260
						v247 = v258
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	if l7&int32(128) == int32(0) {
		v287 = v133
	} else {
		v280 = l2 + l3
		if base.Ui32(v280) <= base.Ui32(v133) {
			v287 = v133
		} else {
			v282 = v280 - v133
			if v282 != 0 {
				base.MemoryFill(m, v133, int32(0), v282)
			} else {
			}
			v287 = v280
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v287 - l2
	if base.Ui32(v16) < base.Ui32(l6) {
		v293 = int32(2)
	} else {
		v293 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v130 | v293
	return
}
func F_my_strnxfrm_unicode_full_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v167 int32
	_ = v167
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v224, v224__h uint64
	_, _ = v224, v224__h
	var v225, v225__h uint64
	_, _ = v225, v225__h
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v301, v301__h uint64
	_, _ = v301, v301__h
	var v303, v303__h uint64
	_, _ = v303, v303__h
	var v304, v304__h uint64
	_, _ = v304, v304__h
	var v305, v305__h uint64
	_, _ = v305, v305__h
	var v309, v309__h uint64
	_, _ = v309, v309__h
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v363 int32
	_ = v363
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v393 int32
	_ = v393
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = l5 + l6
	v20 = l2 + l3
	if l3 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v106
	v110 = l2 + v106
	if l7&int32(64) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L2:
	;
	if base.Ui32(v81) < base.Ui32(v19) {
		goto L18
	} else {
		goto L19
	}
L3:
	;
	v76 = l4
	v80 = l2
	v81 = l5
	goto L2
L4:
	;
	goto L5
L5:
	;
	v27 = l4
	v31 = l2
	v32 = l5
	goto L6
L6:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v17+int32(12), v32, v19)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v76 = v70
	v80 = v67
	v81 = v68
	goto L2
L8:
	;
	return
L9:
	;
	if v41 <= int32(0) {
		v76 = v27
		v80 = v31
		v81 = v32
		goto L2
	} else {
		goto L10
	}
L10:
	;
	if v27 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v93 = int32(2)
	v96 = int32(0)
	v101 = v32 - l5
	v106 = v31 - l2
	goto L1
L12:
	;
	goto L13
L13:
	;
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 14, 2))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v51)
	v54 = v31 + int32(1)
	if base.Ui32(v20) <= base.Ui32(v54) {
		v67 = v54
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v68 = v32 + v41
	v70 = v27 - int32(1)
	if base.Ui32(v67) < base.Ui32(v20) {
		v27 = v70
		v31 = v67
		v32 = v68
		goto L6
	} else {
		goto L17
	}
L15:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v58 = int32(base.Ui32(v56) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))) = uint8(v58)
	v61 = v31 + int32(2)
	if base.Ui32(v20) <= base.Ui32(v61) {
		v67 = v61
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 2, 1))) = uint8(v63)
	v67 = v31 + int32(3)
	goto L14
L17:
	;
	goto L7
L18:
	;
	v89 = int32(2)
	goto L20
L19:
	;
	v89 = int32(0)
	goto L20
L20:
	;
	v93 = v89
	v96 = v76
	v101 = v81 - l5
	v106 = v80 - l2
	goto L1
L21:
	;
	v181 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L43
	} else {
		goto L44
	}
L22:
	;
	v167 = v110
	goto L21
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(l3-v106) < base.Ui32(v96*int32(3)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v93 | int32(1)
	goto L27
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(l3) <= base.Ui32(v106) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v167 = v110
	goto L21
L29:
	;
	goto L30
L30:
	;
	if v96 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v167 = v110
	goto L21
L32:
	;
	goto L33
L33:
	;
	v135 = v110
	v136 = v96 - int32(1)
	goto L34
L34:
	;
	v141 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v141)
	v144 = v135 + int32(1)
	if base.Ui32(v20) <= base.Ui32(v144) {
		v155 = v144
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v167 = v155
	goto L21
L36:
	;
	if base.Ui32(v20) <= base.Ui32(v155) {
		v167 = v155
		goto L21
	} else {
		goto L39
	}
L37:
	;
	v146 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1, 1))) = uint8(v146)
	v149 = v135 + int32(2)
	if base.Ui32(v20) <= base.Ui32(v149) {
		v155 = v149
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v151 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 2, 1))) = uint8(v151)
	v155 = v135 + int32(3)
	goto L36
L39:
	;
	if v136 != int32(0) {
		v135 = v155
		v136 = v136 - int32(1)
		goto L34
	} else {
		goto L40
	}
L40:
	;
	goto L35
L41:
	;
	if l7&int32(128) == int32(0) {
		v393 = v167
		goto L84
	} else {
		goto L85
	}
L42:
	;
	goto L41
L43:
	;
	if v181 != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	if v181 == int32(0) {
		goto L42
	} else {
		goto L65
	}
L46:
	;
	v185 = v167 - int32(1)
	if base.Ui32(v185) < base.Ui32(l2) {
		goto L42
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	if base.Ui32(v167) <= base.Ui32(l2) {
		goto L42
	} else {
		goto L53
	}
L49:
	;
	v187 = l2
	v191 = v185
	goto L50
L50:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v197 = int32(-1)
	v198 = v196 ^ v197
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))) = uint8(v198)
	v201 = v195 ^ v197
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))) = uint8(v201)
	v203 = int32(1)
	v204 = v187 + v203
	v206 = v191 - v203
	if base.Ui32(v204) <= base.Ui32(v206) {
		v187 = v204
		v191 = v206
		goto L50
	} else {
		goto L52
	}
L51:
	;
	goto L42
L52:
	;
	goto L51
L53:
	;
	v209 = v167 - l2
	if base.Ui32(v209) < base.Ui32(int32(16)) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v245 = v237
	goto L62
L55:
	;
	v237 = l2
	goto L54
L56:
	;
	goto L57
L57:
	;
	v213 = v209 & int32(-16)
	v215 = l2
	v217 = v213
	goto L58
L58:
	;
	v223 = int32(0)
	base.Simd_p_fx3(m, v215)
	v228 = int32(16)
	v231 = v217 - v228
	if v231 != 0 {
		v215 = v215 + v228
		v217 = v231
		goto L58
	} else {
		goto L60
	}
L59:
	;
	if v209 == v213 {
		goto L42
	} else {
		goto L61
	}
L60:
	;
	goto L59
L61:
	;
	v237 = l2 + v213
	goto L54
L62:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
	v251 = v249 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v251)
	v254 = v245 + int32(1)
	if v254 != v167 {
		v245 = v254
		goto L62
	} else {
		goto L64
	}
L63:
	;
	goto L42
L64:
	;
	goto L63
L65:
	;
	v259 = v167 - int32(1)
	if base.Ui32(v259) <= base.Ui32(l2) {
		goto L42
	} else {
		goto L66
	}
L66:
	;
	v264 = v167 - int32(2)
	v266 = l2 + int32(1)
	if base.Ui32(v266) < base.Ui32(v264) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v328 = v320
	v331 = v323
	goto L81
L68:
	;
	v268 = v264
	goto L70
L69:
	;
	v268 = v266
	goto L70
L70:
	;
	v269 = l2 ^ int32(-1) + v268
	v271 = base.B2i32(v269 != int32(0))
	v273 = int32(1)
	v275 = int32(base.Ui32(v269-v271)>>(uint(v273)%32)) + v271
	v277 = v275 + v273
	if base.Ui32(v277) < base.Ui32(int32(32)) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v320 = l2
	v323 = v259
	goto L67
L72:
	;
	goto L73
L73:
	;
	if base.Ui32(v167) <= base.Ui32(l2) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v289 = v277 & int32(-16)
	v292 = l2
	v294 = v167 - int32(16)
	v295 = v289
	goto L77
L75:
	;
	if base.Ui32(v266+v275) <= base.Ui32(v167+(v275^int32(-1))) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v320 = l2
	v323 = v259
	goto L67
L77:
	;
	v300 = int32(0)
	v304, v304__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v294, v292, v304, v304__h)
	v312 = int32(16)
	v317 = v295 - v312
	if v317 != 0 {
		v292 = v292 + v312
		v294 = v294 - v312
		v295 = v317
		goto L77
	} else {
		goto L79
	}
L78:
	;
	if v277 == v289 {
		goto L42
	} else {
		goto L80
	}
L79:
	;
	goto L78
L80:
	;
	v320 = l2 + v289
	v323 = v259 - v289
	goto L67
L81:
	;
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))))
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))) = uint8(v336)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))) = uint8(v335)
	v339 = int32(1)
	v340 = v328 + v339
	v342 = v331 - v339
	if base.Ui32(v340) < base.Ui32(v342) {
		v328 = v340
		v331 = v342
		goto L81
	} else {
		goto L83
	}
L82:
	;
	goto L42
L83:
	;
	goto L82
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v393 - l2
	m.G0 = v17 + int32(16)
	return
L85:
	;
	if base.Ui32(v20) <= base.Ui32(v167) {
		v393 = v167
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v363 = v167
	goto L87
L87:
	;
	v371 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))) = uint8(v371)
	v374 = v363 + int32(1)
	if base.Ui32(v20) <= base.Ui32(v374) {
		v385 = v374
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v393 = v385
	goto L84
L89:
	;
	if base.Ui32(v385) < base.Ui32(v20) {
		v363 = v385
		goto L87
	} else {
		goto L92
	}
L90:
	;
	v376 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 1, 1))) = uint8(v376)
	v379 = v363 + int32(2)
	if base.Ui32(v20) <= base.Ui32(v379) {
		v385 = v379
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v381 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 2, 1))) = uint8(v381)
	v385 = v363 + int32(3)
	goto L89
L92:
	;
	goto L88
}
func F_my_strnxfrm_utf8mb3_general_mysql500_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v189 int32
	_ = v189
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v220 int32
	_ = v220
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v247 int32
	_ = v247
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v307, v307__h uint64
	_, _ = v307, v307__h
	var v308, v308__h uint64
	_, _ = v308, v308__h
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v384, v384__h uint64
	_, _ = v384, v384__h
	var v386, v386__h uint64
	_, _ = v386, v386__h
	var v387, v387__h uint64
	_, _ = v387, v387__h
	var v388, v388__h uint64
	_, _ = v388, v388__h
	var v392, v392__h uint64
	_, _ = v392, v392__h
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v443 int32
	_ = v443
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	v9 = int32(0)
	v15 = l5 + l6
	v16 = l2 + l3
	if l3 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v158 - l5
	if base.Ui32(v158) < base.Ui32(v15) {
		goto L42
	} else {
		goto L43
	}
L2:
	;
	v158 = l5
	v160 = l2
	v161 = l4
	v167 = v9
	goto L1
L3:
	;
	goto L4
L4:
	;
	v20 = l5
	v22 = l2
	v23 = l4
	v29 = v9
	goto L5
L5:
	;
	if v23 == int32(0) {
		v158 = v20
		v160 = v22
		v161 = v23
		v167 = v29
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v158 = v147
	v160 = v152
	v161 = v154
	v167 = v155
	goto L1
L7:
	;
	if base.Ui32(v15) <= base.Ui32(v20) {
		v158 = v20
		v160 = v22
		v161 = v23
		v167 = v29
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v36 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v38 = v36 & int32(255)
	if int32(0) <= v36 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v154 = v23 - int32(1)
	v155 = v148 | v29
	if base.Ui32(v152) < base.Ui32(v16) {
		v20 = v147
		v22 = v152
		v23 = v154
		v29 = v155
		goto L5
	} else {
		goto L41
	}
L10:
	;
	v147 = v140
	v148 = v141
	v152 = v22 + int32(2)
	goto L9
L11:
	;
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38<<(uint(int32(1))%32))), 8973216, 2))))
	v45 = int32(base.Ui32(v43) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v45)
	v47 = int32(2)
	if v16-v22 < v47 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	if base.Ui32(v36) < base.Ui32(int32(-62)) {
		v158 = v20
		v160 = v22
		v161 = v23
		v167 = v29
		goto L1
	} else {
		goto L20
	}
L14:
	;
	v52 = v47
	goto L16
L15:
	;
	v52 = int32(0)
	goto L16
L16:
	;
	v53 = int32(1)
	v54 = v20 + v53
	v56 = v22 + v53
	if base.Ui32(v16) <= base.Ui32(v56) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v147 = v54
	v148 = v52
	v152 = v56
	goto L9
L18:
	;
	goto L19
L19:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))) = uint8(v43)
	v140 = v54
	v141 = v52
	goto L10
L20:
	;
	if base.Ui32(v36) <= base.Ui32(int32(-33)) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v113 = v112 + v20
	v115 = int32(base.Ui32(v109) >> (uint(int32(8)) % 32))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115<<(uint(int32(2))%32))), 18130464, 4)))
	if v118 != 0 {
		goto L32
	} else {
		goto L33
	}
L22:
	;
	if base.Ui32(v15) < base.Ui32(v20+int32(2)) {
		v158 = v20
		v160 = v22
		v161 = v23
		v167 = v29
		goto L1
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v36) {
		v158 = v20
		v160 = v22
		v161 = v23
		v167 = v29
		goto L1
	} else {
		goto L27
	}
L25:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	v70 = (v66 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v70) {
		v158 = v20
		v160 = v22
		v161 = v23
		v167 = v29
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v109 = v38<<(uint(int32(6))%32)&int32(1984) | v70
	v112 = int32(2)
	goto L21
L27:
	;
	if base.Ui32(v15) < base.Ui32(v20+int32(3)) {
		v158 = v20
		v160 = v22
		v161 = v23
		v167 = v29
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v84 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if int32(-65) < v84 {
		v158 = v20
		v160 = v22
		v161 = v23
		v167 = v29
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))))
	if int32(-65) < v87 {
		v158 = v20
		v160 = v22
		v161 = v23
		v167 = v29
		goto L1
	} else {
		goto L30
	}
L30:
	;
	if base.B2i32(v36 == int32(-32))&base.B2i32(base.Ui32(v84) < base.Ui32(int32(-96))) != 0 {
		v158 = v20
		v160 = v22
		v161 = v23
		v167 = v29
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v95 = int32(63)
	v109 = v87&v95 | (v38<<(uint(int32(12))%32)&int32(61440) | v84&v95<<(uint(int32(6))%32))
	v112 = int32(3)
	goto L21
L32:
	;
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v109&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v127 = v124
	v128 = int32(base.Ui32(v124) >> (uint(int32(8)) % 32))
	goto L34
L33:
	;
	v127 = v109
	v128 = v115
	goto L34
L34:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v128)
	v130 = int32(2)
	if v16-v22 < v130 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v135 = v130
	goto L37
L36:
	;
	v135 = int32(0)
	goto L37
L37:
	;
	v137 = v22 + int32(1)
	if base.Ui32(v16) <= base.Ui32(v137) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v147 = v113
	v148 = v135
	v152 = v137
	goto L9
L39:
	;
	goto L40
L40:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))) = uint8(v127)
	v140 = v113
	v141 = v135
	goto L10
L41:
	;
	goto L6
L42:
	;
	v176 = int32(2)
	goto L44
L43:
	;
	v176 = int32(0)
	goto L44
L44:
	;
	v177 = v176 | v167
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v177
	if l7&int32(64) == int32(0) {
		v247 = v160
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v264 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L62
	} else {
		goto L63
	}
L46:
	;
	if v161 == int32(0) {
		v247 = v160
		goto L45
	} else {
		goto L47
	}
L47:
	;
	if base.Ui32(v160) < base.Ui32(v16) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v189 = v160
	v198 = v161 - int32(1)
	goto L51
L49:
	;
	v229 = v160
	v235 = v177
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v235 | base.B2i32(base.Ui32(v16-v160) < base.Ui32(v161<<(uint(int32(1))%32)))
	v247 = v160 + (v229 - v160)
	goto L45
L51:
	;
	v202 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))) = uint8(v202)
	v205 = v189 + int32(1)
	if base.Ui32(v205) < base.Ui32(v16) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v229 = v211
	v235 = v220
	goto L50
L53:
	;
	v207 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 1, 1))) = uint8(v207)
	v211 = v189 + int32(2)
	goto L55
L54:
	;
	v211 = v205
	goto L55
L55:
	;
	if base.Ui32(v211) < base.Ui32(v16) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	if v198 != int32(0) {
		v189 = v211
		v198 = v198 - int32(1)
		goto L51
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	goto L52
L59:
	;
	goto L58
L60:
	;
	if l7&int32(128) == int32(0) {
		goto L104
	} else {
		goto L105
	}
L61:
	;
	goto L60
L62:
	;
	if v264 != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	if v264 == int32(0) {
		goto L61
	} else {
		goto L84
	}
L65:
	;
	v268 = v247 - int32(1)
	if base.Ui32(v268) < base.Ui32(l2) {
		goto L61
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	if base.Ui32(v247) <= base.Ui32(l2) {
		goto L61
	} else {
		goto L72
	}
L68:
	;
	v270 = l2
	v274 = v268
	goto L69
L69:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
	v280 = int32(-1)
	v281 = v279 ^ v280
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))) = uint8(v281)
	v284 = v278 ^ v280
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))) = uint8(v284)
	v286 = int32(1)
	v287 = v270 + v286
	v289 = v274 - v286
	if base.Ui32(v287) <= base.Ui32(v289) {
		v270 = v287
		v274 = v289
		goto L69
	} else {
		goto L71
	}
L70:
	;
	goto L61
L71:
	;
	goto L70
L72:
	;
	v292 = v247 - l2
	if base.Ui32(v292) < base.Ui32(int32(16)) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v328 = v320
	goto L81
L74:
	;
	v320 = l2
	goto L73
L75:
	;
	goto L76
L76:
	;
	v296 = v292 & int32(-16)
	v298 = l2
	v300 = v296
	goto L77
L77:
	;
	v306 = int32(0)
	base.Simd_p_fx3(m, v298)
	v311 = int32(16)
	v314 = v300 - v311
	if v314 != 0 {
		v298 = v298 + v311
		v300 = v314
		goto L77
	} else {
		goto L79
	}
L78:
	;
	if v292 == v296 {
		goto L61
	} else {
		goto L80
	}
L79:
	;
	goto L78
L80:
	;
	v320 = l2 + v296
	goto L73
L81:
	;
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))))
	v334 = v332 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))) = uint8(v334)
	v337 = v328 + int32(1)
	if v337 != v247 {
		v328 = v337
		goto L81
	} else {
		goto L83
	}
L82:
	;
	goto L61
L83:
	;
	goto L82
L84:
	;
	v342 = v247 - int32(1)
	if base.Ui32(v342) <= base.Ui32(l2) {
		goto L61
	} else {
		goto L85
	}
L85:
	;
	v347 = v247 - int32(2)
	v349 = l2 + int32(1)
	if base.Ui32(v349) < base.Ui32(v347) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v411 = v403
	v414 = v406
	goto L100
L87:
	;
	v351 = v347
	goto L89
L88:
	;
	v351 = v349
	goto L89
L89:
	;
	v352 = l2 ^ int32(-1) + v351
	v354 = base.B2i32(v352 != int32(0))
	v356 = int32(1)
	v358 = int32(base.Ui32(v352-v354)>>(uint(v356)%32)) + v354
	v360 = v358 + v356
	if base.Ui32(v360) < base.Ui32(int32(32)) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v403 = l2
	v406 = v342
	goto L86
L91:
	;
	goto L92
L92:
	;
	if base.Ui32(v247) <= base.Ui32(l2) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v372 = v360 & int32(-16)
	v375 = l2
	v377 = v247 - int32(16)
	v378 = v372
	goto L96
L94:
	;
	if base.Ui32(v349+v358) <= base.Ui32(v247+(v358^int32(-1))) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v403 = l2
	v406 = v342
	goto L86
L96:
	;
	v383 = int32(0)
	v387, v387__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v377, v375, v387, v387__h)
	v395 = int32(16)
	v400 = v378 - v395
	if v400 != 0 {
		v375 = v375 + v395
		v377 = v377 - v395
		v378 = v400
		goto L96
	} else {
		goto L98
	}
L97:
	;
	if v360 == v372 {
		goto L61
	} else {
		goto L99
	}
L98:
	;
	goto L97
L99:
	;
	v403 = l2 + v372
	v406 = v342 - v372
	goto L86
L100:
	;
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 1))))
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 1))) = uint8(v419)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 1))) = uint8(v418)
	v422 = int32(1)
	v423 = v411 + v422
	v425 = v414 - v422
	if base.Ui32(v423) < base.Ui32(v425) {
		v411 = v423
		v414 = v425
		goto L100
	} else {
		goto L102
	}
L101:
	;
	goto L61
L102:
	;
	goto L101
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v466 - l2
	return
L104:
	;
	v466 = v247
	goto L103
L105:
	;
	goto L106
L106:
	;
	if base.Ui32(v16) <= base.Ui32(v247) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v466 = v247
	goto L103
L108:
	;
	goto L109
L109:
	;
	v443 = v247
	goto L110
L110:
	;
	v454 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 1))) = uint8(v454)
	v457 = v443 + int32(1)
	if base.Ui32(v457) < base.Ui32(v16) {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	v466 = v463
	goto L103
L112:
	;
	v459 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 1, 1))) = uint8(v459)
	v463 = v443 + int32(2)
	goto L114
L113:
	;
	v463 = v457
	goto L114
L114:
	;
	if base.Ui32(v463) < base.Ui32(v16) {
		v443 = v463
		goto L110
	} else {
		goto L115
	}
L115:
	;
	goto L111
}
