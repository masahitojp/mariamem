package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_PermittedListOk(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v358 int32
	_ = v358
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	v4 = int32(0)
	if l1 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v391 | base.B2i32(v390 == int32(0))
L2:
	;
	v390 = v4
	v391 = v4
	goto L1
L3:
	;
	goto L4
L4:
	;
	switch l2 - int32(6) {
	case 0:
		goto L7
	case 1:
		goto L8
	default:
		goto L6
	}
L5:
	;
	v390 = v379
	v391 = int32(0)
	goto L1
L6:
	;
	v170 = l1
	v172 = v4
	goto L42
L7:
	;
	v147 = l1
	v149 = v4
	goto L35
L8:
	;
	v16 = l1
	v18 = v4
	goto L9
L9:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))))
	if v25 != int32(7) {
		v138 = v18
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v379 = v138
	goto L5
L11:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v145 != 0 {
		v16 = v145
		v18 = v138
		goto L9
	} else {
		goto L34
	}
L12:
	;
	v28 = int32(1)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v29 <= int32(0) {
		v138 = v28
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v32 <= int32(0) {
		v138 = v28
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v35 == int32(0) {
		v138 = v28
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v38 == int32(0) {
		v138 = v28
		goto L11
	} else {
		goto L16
	}
L16:
	;
	if v29 != v32<<(uint(int32(1))%32) {
		v138 = v28
		goto L11
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v32) < base.Ui32(int32(4)) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v133 = int32(1)
	if v125 != 0 {
		v390 = v133
		v391 = v133
		goto L1
	} else {
		goto L33
	}
L19:
	;
	v102 = v91
	v103 = v92
	goto L27
L20:
	;
	v91 = int32(1)
	v92 = int32(0)
	goto L19
L21:
	;
	goto L22
L22:
	;
	v50 = v32 & int32(2147483644)
	v53 = v38
	v55 = v35
	v57 = v50
	v59, v59__h = 0x0, 0x0
	goto L23
L23:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v32)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v72, v72__h = base.Simd_p_fx43(m, v62&(v63^v64), v59, v59__h, 0x0, 0x0)
	v73 = int32(4)
	v78 = v57 - v73
	if v78 != 0 {
		v53 = v53 + v73
		v55 = v55 + v73
		v57 = v78
		v59, v59__h = v72, v72__h
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v79 = int32(31)
	__sv1, __sv1__h = base.Simd_p_fx44(m, v72, v72__h)
	v87 = (base.Simd_p_v128_any_true(__sv1, __sv1__h) ^ int32(-1)) & int32(1)
	if v50 == v32 {
		v125 = v87
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	v91 = v87
	v92 = v50
	goto L19
L27:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+(v32+v38))), 0, 1))))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v38)), 0, 1))))
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v35)), 0, 1))))
	if v112&(v114^v116) != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v125 = v119
	goto L18
L29:
	;
	v119 = int32(0)
	goto L31
L30:
	;
	v119 = v102
	goto L31
L31:
	;
	v121 = v103 + int32(1)
	if v32 != v121 {
		v102 = v119
		v103 = v121
		goto L27
	} else {
		goto L32
	}
L32:
	;
	goto L28
L33:
	;
	v138 = v133
	goto L11
L34:
	;
	goto L10
L35:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 12, 1))))
	if v156 == int32(6) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v379 = v166
	goto L5
L37:
	;
	v159 = int32(1)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4)))
	v165 = F_MatchUriNameConstraint(m, v161, v162, v163, v164)
	mBase = m.M
	if v165 != 0 {
		v390 = v159
		v391 = v159
		goto L1
	} else {
		goto L40
	}
L38:
	;
	v166 = v149
	goto L39
L39:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	if v168 != 0 {
		v147 = v168
		v149 = v166
		goto L35
	} else {
		goto L41
	}
L40:
	;
	v166 = v159
	goto L39
L41:
	;
	goto L36
L42:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 12, 1))))
	if v179 != l2 {
		v371 = v172
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v379 = v371
	goto L5
L44:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	if v375 != 0 {
		v170 = v375
		v172 = v371
		goto L42
	} else {
		goto L111
	}
L45:
	;
	v181 = int32(1)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 8, 4)))
	if v182 < v183 {
		v371 = v181
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
	v188 = int32(0)
	if v182 <= v188 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v370 != 0 {
		v390 = v181
		v391 = int32(1)
		goto L1
	} else {
		goto L110
	}
L48:
	;
	v370 = int32(0)
	goto L47
L49:
	;
	goto L50
L50:
	;
	if v186 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v370 = int32(0)
	goto L47
L52:
	;
	goto L53
L53:
	;
	if v187 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v370 = int32(0)
	goto L47
L55:
	;
	goto L56
L56:
	;
	if v183 <= int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v370 = int32(0)
	goto L47
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(v182) < base.Ui32(v183) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v370 = int32(0)
	goto L47
L61:
	;
	goto L62
L62:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	if v206 == int32(46) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v370 = int32(0)
	goto L47
L64:
	;
	goto L65
L65:
	;
	switch l2 - int32(1) {
	case 0:
		goto L70
	case 1:
		v294 = v186
		v295 = v182
		goto L69
	default:
		v358 = v188
		goto L66
	case 3:
		goto L71
	}
L66:
	;
	v370 = v358
	goto L47
L67:
	;
	v328 = v183 + int32(1)
	v329 = v318
	v331 = v187
	goto L104
L68:
	;
	if v290 != v183 {
		v358 = v276
		goto L66
	} else {
		goto L103
	}
L69:
	;
	v302 = v295 - v183
	if v302 <= int32(0) {
		goto L99
	} else {
		goto L100
	}
L70:
	;
	v215 = int32(1)
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	if v216 == int32(46) {
		v249 = v215
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v212 = F_memcmp(m, v186, v187, v183)
	mBase = m.M
	v370 = base.B2i32(v212 == int32(0))
	goto L47
L72:
	;
	v253 = int32(0)
	v258 = int32(-1)
	goto L84
L73:
	;
	if v216 == int32(64) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v370 = int32(0)
	goto L47
L75:
	;
	goto L76
L76:
	;
	v228 = int32(1)
	goto L77
L77:
	;
	v233 = v228 + int32(1)
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v187)), 0, 1))))
	if v235 == int32(64) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if v183 <= v228 {
		v249 = v215
		goto L72
	} else {
		goto L82
	}
L79:
	;
	goto L78
L80:
	;
	if v228 < v183 {
		v228 = v233
		goto L77
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	if v183 == v233 {
		v358 = v188
		goto L66
	} else {
		goto L83
	}
L83:
	;
	v249 = int32(0)
	goto L72
L84:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+v186)), 0, 1))))
	if v263 != int32(64) {
		v271 = v258
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v276 = int32(0)
	if v271 <= v276 {
		v358 = v276
		goto L66
	} else {
		goto L90
	}
L86:
	;
	v274 = v253 + int32(1)
	if v182 != v274 {
		v253 = v274
		v258 = v271
		goto L84
	} else {
		goto L89
	}
L87:
	;
	v266 = int32(0)
	if base.B2i32(v266 <= v258) == v266 {
		v271 = v253
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v370 = int32(0)
	goto L47
L89:
	;
	goto L85
L90:
	;
	if v271 == v182-int32(1) {
		v358 = v276
		goto L66
	} else {
		goto L91
	}
L91:
	;
	if v249 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v285 = v186 + v271 + int32(1)
	goto L94
L93:
	;
	v285 = v186
	goto L94
L94:
	;
	if v249 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v289 = v271 ^ int32(-1)
	goto L97
L96:
	;
	v289 = int32(0)
	goto L97
L97:
	;
	v290 = v289 + v182
	if v216 != int32(46) {
		goto L68
	} else {
		goto L98
	}
L98:
	;
	v294 = v285
	v295 = v290
	goto L69
L99:
	;
	v318 = v302 + v294
	goto L67
L100:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	if v305 == int32(46) {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302+v294-int32(1))), 0, 1))))
	if v311 == int32(46) {
		goto L99
	} else {
		goto L102
	}
L102:
	;
	v370 = int32(0)
	goto L47
L103:
	;
	v318 = v285
	goto L67
L104:
	;
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 1))))
	v338 = F_tolower(m, v337)
	mBase = m.M
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))))
	v340 = F_tolower(m, v339)
	mBase = m.M
	if v338 != v340 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v358 = v343
	goto L66
L106:
	;
	v370 = int32(0)
	goto L47
L107:
	;
	goto L108
L108:
	;
	v343 = int32(1)
	v349 = v328 - v343
	if v343 < v349 {
		v328 = v349
		v329 = v329 + v343
		v331 = v331 + v343
		goto L104
	} else {
		goto L109
	}
L109:
	;
	goto L105
L110:
	;
	v371 = v181
	goto L44
L111:
	;
	goto L43
}
func F_ProcessFile(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v348 int32
	_ = v348
	var v355 int32
	_ = v355
	var v362 int32
	_ = v362
	var v369 int32
	_ = v369
	var v376 int32
	_ = v376
	var v383 int32
	_ = v383
	var v390 int32
	_ = v390
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v471 int32
	_ = v471
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v498 int32
	_ = v498
	var v507 int32
	_ = v507
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v575 int32
	_ = v575
	v12 = m.G0
	v14 = v12 - int32(1072)
	m.G0 = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = int64(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v14 + int32(32)
	v25 = F_wolfssl_read_file_static(m, l1, v14+int32(20), v14+int32(16))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v25 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v30 = v25
	goto L5
L4:
	;
	v30 = int32(-459)
	goto L5
L5:
	;
	if l2 != int32(1) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v33 = v30
	goto L8
L7:
	;
	v33 = v25
	goto L8
L8:
	;
	if l3 == int32(24) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v36 = v33
	goto L11
L10:
	;
	v36 = v25
	goto L11
L11:
	;
	if l3 != int32(24) {
		v479 = v36
		v480 = l3
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if v479 != 0 {
		goto L274
	} else {
		goto L275
	}
L13:
	;
	if v36 != 0 {
		v479 = v36
		v480 = l3
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1068, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v39
	v44 = int32(6)
	v47 = v14 + int32(1068)
	v49 = v14 + int32(12)
	switch v44 {
	case 0, 6, 17, 42:
		goto L31
	case 1, 13:
		goto L25
	default:
		v147 = int32(-173)
		goto L16
	case 3:
		goto L29
	case 5:
		goto L30
	case 7, 12:
		goto L27
	case 14, 16:
		goto L23
	case 15:
		goto L22
	case 18, 19:
		goto L24
	case 22, 25:
		goto L21
	case 23:
		goto L20
	case 26:
		goto L28
	case 41:
		goto L26
	case 44:
		goto L19
	}
L15:
	;
	if v147 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L16:
	;
	goto L15
L17:
	;
	v147 = v146
	goto L16
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v144
	v146 = v143
	goto L17
L19:
	;
	if v47 != 0 {
		goto L80
	} else {
		goto L81
	}
L20:
	;
	if v47 != 0 {
		goto L76
	} else {
		goto L77
	}
L21:
	;
	if v47 != 0 {
		goto L72
	} else {
		goto L73
	}
L22:
	;
	if v47 != 0 {
		goto L68
	} else {
		goto L69
	}
L23:
	;
	if v47 != 0 {
		goto L64
	} else {
		goto L65
	}
L24:
	;
	if v47 != 0 {
		goto L60
	} else {
		goto L61
	}
L25:
	;
	if v47 != 0 {
		goto L56
	} else {
		goto L57
	}
L26:
	;
	if v47 != 0 {
		goto L52
	} else {
		goto L53
	}
L27:
	;
	if v47 != 0 {
		goto L48
	} else {
		goto L49
	}
L28:
	;
	if v47 != 0 {
		goto L44
	} else {
		goto L45
	}
L29:
	;
	if v47 != 0 {
		goto L40
	} else {
		goto L41
	}
L30:
	;
	if v47 != 0 {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	if v47 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(15938736)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v54 = int32(0)
	if v49 == v54 {
		v146 = v54
		goto L17
	} else {
		goto L35
	}
L35:
	;
	v143 = v54
	v144 = int32(15938768)
	goto L18
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(15938800)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v61 = int32(0)
	if v49 == v61 {
		v146 = v61
		goto L17
	} else {
		goto L39
	}
L39:
	;
	v143 = v61
	v144 = int32(15938832)
	goto L18
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(15938864)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v68 = int32(0)
	if v49 == v68 {
		v146 = v68
		goto L17
	} else {
		goto L43
	}
L43:
	;
	v143 = v68
	v144 = int32(15938896)
	goto L18
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(15938928)
	goto L46
L45:
	;
	goto L46
L46:
	;
	v75 = int32(0)
	if v49 == v75 {
		v146 = v75
		goto L17
	} else {
		goto L47
	}
L47:
	;
	v143 = v75
	v144 = int32(15938976)
	goto L18
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(15939024)
	goto L50
L49:
	;
	goto L50
L50:
	;
	v82 = int32(0)
	if v49 == v82 {
		v146 = v82
		goto L17
	} else {
		goto L51
	}
L51:
	;
	v143 = v82
	v144 = int32(15939056)
	goto L18
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(15939088)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v89 = int32(0)
	if v49 == v89 {
		v146 = v89
		goto L17
	} else {
		goto L55
	}
L55:
	;
	v143 = v89
	v144 = int32(15939120)
	goto L18
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(15939152)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v96 = int32(0)
	if v49 == v96 {
		v146 = v96
		goto L17
	} else {
		goto L59
	}
L59:
	;
	v143 = v96
	v144 = int32(15939184)
	goto L18
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(15939216)
	goto L62
L61:
	;
	goto L62
L62:
	;
	v103 = int32(0)
	if v49 == v103 {
		v146 = v103
		goto L17
	} else {
		goto L63
	}
L63:
	;
	v143 = v103
	v144 = int32(15939264)
	goto L18
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(15939296)
	goto L66
L65:
	;
	goto L66
L66:
	;
	v110 = int32(0)
	if v49 == v110 {
		v146 = v110
		goto L17
	} else {
		goto L67
	}
L67:
	;
	v143 = v110
	v144 = int32(15939328)
	goto L18
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(15939360)
	goto L70
L69:
	;
	goto L70
L70:
	;
	v117 = int32(0)
	if v49 == v117 {
		v146 = v117
		goto L17
	} else {
		goto L71
	}
L71:
	;
	v143 = v117
	v144 = int32(15939392)
	goto L18
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(15939424)
	goto L74
L73:
	;
	goto L74
L74:
	;
	v124 = int32(0)
	if v49 == v124 {
		v146 = v124
		goto L17
	} else {
		goto L75
	}
L75:
	;
	v143 = v124
	v144 = int32(15939456)
	goto L18
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(15939488)
	goto L78
L77:
	;
	goto L78
L78:
	;
	v131 = int32(0)
	if v49 == v131 {
		v146 = v131
		goto L17
	} else {
		goto L79
	}
L79:
	;
	v143 = v131
	v144 = int32(15939536)
	goto L18
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(15939584)
	goto L82
L81:
	;
	goto L82
L82:
	;
	v138 = int32(0)
	if v49 == v138 {
		v146 = v138
		goto L17
	} else {
		goto L83
	}
L83:
	;
	v143 = v138
	v144 = int32(15939632)
	goto L18
L84:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1068, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v155 = F_strlen(m, v151)
	mBase = m.M
	if v155 == int32(0) {
		v183 = v150
		goto L88
	} else {
		goto L89
	}
L85:
	;
	goto L86
L86:
	;
	v188 = int32(5)
	v191 = v14 + int32(1068)
	v193 = v14 + int32(12)
	switch v188 {
	case 0, 6, 17, 42:
		goto L117
	case 1, 13:
		goto L111
	default:
		v291 = int32(-173)
		goto L102
	case 3:
		goto L115
	case 5:
		goto L116
	case 7, 12:
		goto L113
	case 14, 16:
		goto L109
	case 15:
		goto L108
	case 18, 19:
		goto L110
	case 22, 25:
		goto L107
	case 23:
		goto L106
	case 26:
		goto L114
	case 41:
		goto L112
	case 44:
		goto L105
	}
L87:
	;
	if v183 != 0 {
		v479 = v39
		v480 = v44
		goto L12
	} else {
		goto L100
	}
L88:
	;
	goto L87
L89:
	;
	if base.Ui32(v152) < base.Ui32(v155) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v183 = int32(0)
	goto L88
L91:
	;
	v159 = v150
	v161 = v152
	goto L92
L92:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	if v164 == int32(0) {
		goto L90
	} else {
		goto L94
	}
L93:
	;
	goto L90
L94:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v167 == v164 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v169 = F_memcmp(m, v159, v151, v155)
	mBase = m.M
	if v169 == int32(0) {
		v183 = v159
		goto L88
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v172 = int32(1)
	v175 = v161 - v172
	if base.Ui32(v155) <= base.Ui32(v175) {
		v159 = v159 + v172
		v161 = v175
		goto L92
	} else {
		goto L99
	}
L98:
	;
	goto L97
L99:
	;
	goto L93
L100:
	;
	goto L86
L101:
	;
	if v291 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L102:
	;
	goto L101
L103:
	;
	v291 = v290
	goto L102
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = v288
	v290 = v287
	goto L103
L105:
	;
	if v191 != 0 {
		goto L166
	} else {
		goto L167
	}
L106:
	;
	if v191 != 0 {
		goto L162
	} else {
		goto L163
	}
L107:
	;
	if v191 != 0 {
		goto L158
	} else {
		goto L159
	}
L108:
	;
	if v191 != 0 {
		goto L154
	} else {
		goto L155
	}
L109:
	;
	if v191 != 0 {
		goto L150
	} else {
		goto L151
	}
L110:
	;
	if v191 != 0 {
		goto L146
	} else {
		goto L147
	}
L111:
	;
	if v191 != 0 {
		goto L142
	} else {
		goto L143
	}
L112:
	;
	if v191 != 0 {
		goto L138
	} else {
		goto L139
	}
L113:
	;
	if v191 != 0 {
		goto L134
	} else {
		goto L135
	}
L114:
	;
	if v191 != 0 {
		goto L130
	} else {
		goto L131
	}
L115:
	;
	if v191 != 0 {
		goto L126
	} else {
		goto L127
	}
L116:
	;
	if v191 != 0 {
		goto L122
	} else {
		goto L123
	}
L117:
	;
	if v191 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(15938736)
	goto L120
L119:
	;
	goto L120
L120:
	;
	v198 = int32(0)
	if v193 == v198 {
		v290 = v198
		goto L103
	} else {
		goto L121
	}
L121:
	;
	v287 = v198
	v288 = int32(15938768)
	goto L104
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(15938800)
	goto L124
L123:
	;
	goto L124
L124:
	;
	v205 = int32(0)
	if v193 == v205 {
		v290 = v205
		goto L103
	} else {
		goto L125
	}
L125:
	;
	v287 = v205
	v288 = int32(15938832)
	goto L104
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(15938864)
	goto L128
L127:
	;
	goto L128
L128:
	;
	v212 = int32(0)
	if v193 == v212 {
		v290 = v212
		goto L103
	} else {
		goto L129
	}
L129:
	;
	v287 = v212
	v288 = int32(15938896)
	goto L104
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(15938928)
	goto L132
L131:
	;
	goto L132
L132:
	;
	v219 = int32(0)
	if v193 == v219 {
		v290 = v219
		goto L103
	} else {
		goto L133
	}
L133:
	;
	v287 = v219
	v288 = int32(15938976)
	goto L104
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(15939024)
	goto L136
L135:
	;
	goto L136
L136:
	;
	v226 = int32(0)
	if v193 == v226 {
		v290 = v226
		goto L103
	} else {
		goto L137
	}
L137:
	;
	v287 = v226
	v288 = int32(15939056)
	goto L104
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(15939088)
	goto L140
L139:
	;
	goto L140
L140:
	;
	v233 = int32(0)
	if v193 == v233 {
		v290 = v233
		goto L103
	} else {
		goto L141
	}
L141:
	;
	v287 = v233
	v288 = int32(15939120)
	goto L104
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(15939152)
	goto L144
L143:
	;
	goto L144
L144:
	;
	v240 = int32(0)
	if v193 == v240 {
		v290 = v240
		goto L103
	} else {
		goto L145
	}
L145:
	;
	v287 = v240
	v288 = int32(15939184)
	goto L104
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(15939216)
	goto L148
L147:
	;
	goto L148
L148:
	;
	v247 = int32(0)
	if v193 == v247 {
		v290 = v247
		goto L103
	} else {
		goto L149
	}
L149:
	;
	v287 = v247
	v288 = int32(15939264)
	goto L104
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(15939296)
	goto L152
L151:
	;
	goto L152
L152:
	;
	v254 = int32(0)
	if v193 == v254 {
		v290 = v254
		goto L103
	} else {
		goto L153
	}
L153:
	;
	v287 = v254
	v288 = int32(15939328)
	goto L104
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(15939360)
	goto L156
L155:
	;
	goto L156
L156:
	;
	v261 = int32(0)
	if v193 == v261 {
		v290 = v261
		goto L103
	} else {
		goto L157
	}
L157:
	;
	v287 = v261
	v288 = int32(15939392)
	goto L104
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(15939424)
	goto L160
L159:
	;
	goto L160
L160:
	;
	v268 = int32(0)
	if v193 == v268 {
		v290 = v268
		goto L103
	} else {
		goto L161
	}
L161:
	;
	v287 = v268
	v288 = int32(15939456)
	goto L104
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(15939488)
	goto L164
L163:
	;
	goto L164
L164:
	;
	v275 = int32(0)
	if v193 == v275 {
		v290 = v275
		goto L103
	} else {
		goto L165
	}
L165:
	;
	v287 = v275
	v288 = int32(15939536)
	goto L104
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(15939584)
	goto L168
L167:
	;
	goto L168
L168:
	;
	v282 = int32(0)
	if v193 == v282 {
		v290 = v282
		goto L103
	} else {
		goto L169
	}
L169:
	;
	v287 = v282
	v288 = int32(15939632)
	goto L104
L170:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1068, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v299 = F_strlen(m, v295)
	mBase = m.M
	if v299 == int32(0) {
		v327 = v294
		goto L174
	} else {
		goto L175
	}
L171:
	;
	goto L172
L172:
	;
	v334 = v14 + int32(1068)
	v336 = v14 + int32(12)
	switch int32(0) {
	case 0, 6, 17, 42:
		goto L203
	case 1, 13:
		goto L197
	default:
		v434 = int32(-173)
		goto L188
	case 3:
		goto L201
	case 5:
		goto L202
	case 7, 12:
		goto L199
	case 14, 16:
		goto L195
	case 15:
		goto L194
	case 18, 19:
		goto L196
	case 22, 25:
		goto L193
	case 23:
		goto L192
	case 26:
		goto L200
	case 41:
		goto L198
	case 44:
		goto L191
	}
L173:
	;
	if v327 != 0 {
		v479 = v39
		v480 = v188
		goto L12
	} else {
		goto L186
	}
L174:
	;
	goto L173
L175:
	;
	if base.Ui32(v296) < base.Ui32(v299) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v327 = int32(0)
	goto L174
L177:
	;
	v303 = v294
	v305 = v296
	goto L178
L178:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))))
	if v308 == int32(0) {
		goto L176
	} else {
		goto L180
	}
L179:
	;
	goto L176
L180:
	;
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))))
	if v311 == v308 {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v313 = F_memcmp(m, v303, v295, v299)
	mBase = m.M
	if v313 == int32(0) {
		v327 = v303
		goto L174
	} else {
		goto L184
	}
L182:
	;
	goto L183
L183:
	;
	v316 = int32(1)
	v319 = v305 - v316
	if base.Ui32(v299) <= base.Ui32(v319) {
		v303 = v303 + v316
		v305 = v319
		goto L178
	} else {
		goto L185
	}
L184:
	;
	goto L183
L185:
	;
	goto L179
L186:
	;
	goto L172
L187:
	;
	if v434 == int32(0) {
		goto L256
	} else {
		goto L257
	}
L188:
	;
	goto L187
L189:
	;
	v434 = v433
	goto L188
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4))) = v431
	v433 = v430
	goto L189
L191:
	;
	if v334 != 0 {
		goto L252
	} else {
		goto L253
	}
L192:
	;
	if v334 != 0 {
		goto L248
	} else {
		goto L249
	}
L193:
	;
	if v334 != 0 {
		goto L244
	} else {
		goto L245
	}
L194:
	;
	if v334 != 0 {
		goto L240
	} else {
		goto L241
	}
L195:
	;
	if v334 != 0 {
		goto L236
	} else {
		goto L237
	}
L196:
	;
	if v334 != 0 {
		goto L232
	} else {
		goto L233
	}
L197:
	;
	if v334 != 0 {
		goto L228
	} else {
		goto L229
	}
L198:
	;
	if v334 != 0 {
		goto L224
	} else {
		goto L225
	}
L199:
	;
	if v334 != 0 {
		goto L220
	} else {
		goto L221
	}
L200:
	;
	if v334 != 0 {
		goto L216
	} else {
		goto L217
	}
L201:
	;
	if v334 != 0 {
		goto L212
	} else {
		goto L213
	}
L202:
	;
	if v334 != 0 {
		goto L208
	} else {
		goto L209
	}
L203:
	;
	if v334 != 0 {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(15938736)
	goto L206
L205:
	;
	goto L206
L206:
	;
	v341 = int32(0)
	if v336 == v341 {
		v433 = v341
		goto L189
	} else {
		goto L207
	}
L207:
	;
	v430 = v341
	v431 = int32(15938768)
	goto L190
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(15938800)
	goto L210
L209:
	;
	goto L210
L210:
	;
	v348 = int32(0)
	if v336 == v348 {
		v433 = v348
		goto L189
	} else {
		goto L211
	}
L211:
	;
	v430 = v348
	v431 = int32(15938832)
	goto L190
L212:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(15938864)
	goto L214
L213:
	;
	goto L214
L214:
	;
	v355 = int32(0)
	if v336 == v355 {
		v433 = v355
		goto L189
	} else {
		goto L215
	}
L215:
	;
	v430 = v355
	v431 = int32(15938896)
	goto L190
L216:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(15938928)
	goto L218
L217:
	;
	goto L218
L218:
	;
	v362 = int32(0)
	if v336 == v362 {
		v433 = v362
		goto L189
	} else {
		goto L219
	}
L219:
	;
	v430 = v362
	v431 = int32(15938976)
	goto L190
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(15939024)
	goto L222
L221:
	;
	goto L222
L222:
	;
	v369 = int32(0)
	if v336 == v369 {
		v433 = v369
		goto L189
	} else {
		goto L223
	}
L223:
	;
	v430 = v369
	v431 = int32(15939056)
	goto L190
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(15939088)
	goto L226
L225:
	;
	goto L226
L226:
	;
	v376 = int32(0)
	if v336 == v376 {
		v433 = v376
		goto L189
	} else {
		goto L227
	}
L227:
	;
	v430 = v376
	v431 = int32(15939120)
	goto L190
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(15939152)
	goto L230
L229:
	;
	goto L230
L230:
	;
	v383 = int32(0)
	if v336 == v383 {
		v433 = v383
		goto L189
	} else {
		goto L231
	}
L231:
	;
	v430 = v383
	v431 = int32(15939184)
	goto L190
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(15939216)
	goto L234
L233:
	;
	goto L234
L234:
	;
	v390 = int32(0)
	if v336 == v390 {
		v433 = v390
		goto L189
	} else {
		goto L235
	}
L235:
	;
	v430 = v390
	v431 = int32(15939264)
	goto L190
L236:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(15939296)
	goto L238
L237:
	;
	goto L238
L238:
	;
	v397 = int32(0)
	if v336 == v397 {
		v433 = v397
		goto L189
	} else {
		goto L239
	}
L239:
	;
	v430 = v397
	v431 = int32(15939328)
	goto L190
L240:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(15939360)
	goto L242
L241:
	;
	goto L242
L242:
	;
	v404 = int32(0)
	if v336 == v404 {
		v433 = v404
		goto L189
	} else {
		goto L243
	}
L243:
	;
	v430 = v404
	v431 = int32(15939392)
	goto L190
L244:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(15939424)
	goto L246
L245:
	;
	goto L246
L246:
	;
	v411 = int32(0)
	if v336 == v411 {
		v433 = v411
		goto L189
	} else {
		goto L247
	}
L247:
	;
	v430 = v411
	v431 = int32(15939456)
	goto L190
L248:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(15939488)
	goto L250
L249:
	;
	goto L250
L250:
	;
	v418 = int32(0)
	if v336 == v418 {
		v433 = v418
		goto L189
	} else {
		goto L251
	}
L251:
	;
	v430 = v418
	v431 = int32(15939536)
	goto L190
L252:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(15939584)
	goto L254
L253:
	;
	goto L254
L254:
	;
	v425 = int32(0)
	if v336 == v425 {
		v433 = v425
		goto L189
	} else {
		goto L255
	}
L255:
	;
	v430 = v425
	v431 = int32(15939632)
	goto L190
L256:
	;
	v437 = int32(0)
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1068, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v443 = F_strlen(m, v439)
	mBase = m.M
	if v443 == v437 {
		v471 = v438
		goto L260
	} else {
		goto L261
	}
L257:
	;
	goto L258
L258:
	;
	v479 = int32(-459)
	v480 = int32(24)
	goto L12
L259:
	;
	if v471 != 0 {
		v479 = v39
		v480 = v437
		goto L12
	} else {
		goto L272
	}
L260:
	;
	goto L259
L261:
	;
	if base.Ui32(v440) < base.Ui32(v443) {
		goto L262
	} else {
		goto L263
	}
L262:
	;
	v471 = int32(0)
	goto L260
L263:
	;
	v447 = v438
	v449 = v440
	goto L264
L264:
	;
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))))
	if v452 == int32(0) {
		goto L262
	} else {
		goto L266
	}
L265:
	;
	goto L262
L266:
	;
	v455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))))
	if v455 == v452 {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v457 = F_memcmp(m, v447, v439, v443)
	mBase = m.M
	if v457 == int32(0) {
		v471 = v447
		goto L260
	} else {
		goto L270
	}
L268:
	;
	goto L269
L269:
	;
	v460 = int32(1)
	v463 = v449 - v460
	if base.Ui32(v443) <= base.Ui32(v463) {
		v447 = v447 + v460
		v449 = v463
		goto L264
	} else {
		goto L271
	}
L270:
	;
	goto L269
L271:
	;
	goto L265
L272:
	;
	goto L258
L273:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	if v569 == int32(0) {
		goto L309
	} else {
		goto L310
	}
L274:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v559 = v479
	v567 = v481
	goto L273
L275:
	;
	goto L276
L276:
	;
	if l2 != int32(1) {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	if v480 == int32(5) {
		goto L304
	} else {
		goto L305
	}
L278:
	;
	if base.B2i32(v480 == int32(6))|base.B2i32(v480 == int32(17)) == int32(0) {
		goto L277
	} else {
		goto L279
	}
L279:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v492 <= int32(0) {
		goto L280
	} else {
		goto L281
	}
L280:
	;
	v559 = int32(0)
	v567 = v491
	goto L273
L281:
	;
	goto L282
L282:
	;
	v498 = int32(0)
	v507 = int32(0)
	goto L283
L283:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1068, 4))) = v498
	v515 = F_ProcessBuffer(m, l0, v498+v491, v492-v498, int32(1), v480, l4, v14+int32(1068), int32(0), l7, v14)
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		goto L1
	} else {
		goto L286
	}
L284:
	;
	if v546 != 0 {
		goto L301
	} else {
		goto L302
	}
L285:
	;
	goto L284
L286:
	;
	if v515 == int32(-125) {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v544 = v515
	v546 = int32(0)
	goto L285
L288:
	;
	goto L289
L289:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1068, 4)))
	if int32(0) <= v515 {
		goto L291
	} else {
		goto L292
	}
L290:
	;
	if v538 < int32(0) {
		v544 = v538
		v546 = v539
		goto L285
	} else {
		goto L299
	}
L291:
	;
	v537 = v498 + v520
	v538 = v515
	v539 = int32(1)
	goto L290
L292:
	;
	goto L293
L293:
	;
	if v520 <= int32(0) {
		v544 = v515
		v546 = v507
		goto L285
	} else {
		goto L294
	}
L294:
	;
	F_WOLFSSL_ERROR_LINE(m, v515, int32(8534327), int32(2581), int32(8707100), int32(0))
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L1
	} else {
		goto L295
	}
L295:
	;
	v534 = v498 + v520
	if v492 <= v534 {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	v536 = v515
	goto L298
L297:
	;
	v536 = int32(0)
	goto L298
L298:
	;
	v537 = v534
	v538 = v536
	v539 = v507
	goto L290
L299:
	;
	if v537 < v492 {
		v498 = v537
		v507 = v539
		goto L283
	} else {
		goto L300
	}
L300:
	;
	v544 = v538
	v546 = v539
	goto L285
L301:
	;
	v548 = int32(1)
	goto L303
L302:
	;
	v548 = v544
	goto L303
L303:
	;
	v559 = v548
	v567 = v491
	goto L273
L304:
	;
	v553 = F_BufferLoadCRL(m, l6, v550, v549, l2, l7)
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L1
	} else {
		goto L307
	}
L305:
	;
	goto L306
L306:
	;
	v556 = F_ProcessBuffer(m, l0, v550, v549, l2, v480, l4, int32(0), l5, l7, v14)
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L1
	} else {
		goto L308
	}
L307:
	;
	v559 = v553
	v567 = v550
	goto L273
L308:
	;
	v559 = v556
	v567 = v550
	goto L273
L309:
	;
	m.G0 = v14 + int32(1072)
	return v559
L310:
	;
	if v567 == int32(0) {
		goto L309
	} else {
		goto L311
	}
L311:
	;
	F_wolfSSL_Free(m, v567)
	mBase = m.M
	v575 = m.ExcPending
	if v575 != 0 {
		goto L1
	} else {
		goto L312
	}
L312:
	;
	goto L309
}
func F_plan_sort_num(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	return v4 - v6
}
func F_posix_fadvise(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	var v10 int32
	_ = v10
	if l1|l2 < int64(0) {
		return
	} else {
		v10 = m.Wasi_snapshot_preview1.Fd_advise(m, l0, l1, l2, l3&int32(255))
		return
	}
}
func F_print_check_msg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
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
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v131 int32
	_ = v131
	v8 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(448)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(8861934)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v8
	v21 = v12 + int32(48)
	v26 = m.G0
	v28 = v26 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v12 + int32(32)
	if l1 == v8 {
		v58 = v21
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 56, 4)))
	m.T0[v66].(func(*base.Module, int32))(m, v14)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v63 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v63)
	goto L1
L3:
	;
	v32 = v12 + int32(433)
	v33 = v21
	v35 = l1
	goto L4
L4:
	;
	if v33 == v32 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v58 = v39
	goto L2
L6:
	;
	v58 = v32
	goto L2
L7:
	;
	goto L8
L8:
	;
	v39 = v33
	v41 = v35
	goto L10
L9:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v53 + int32(4)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v57 != 0 {
		v33 = v39
		v35 = v57
		goto L4
	} else {
		goto L14
	}
L10:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v44)
	if v44 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L11:
	;
	v58 = v32
	goto L2
L12:
	;
	v48 = int32(1)
	v51 = v39 + v48
	if v51 != v32 {
		v39 = v51
		v41 = v41 + v48
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	goto L5
L15:
	;
	return
L16:
	;
	v70 = v12 + int32(48)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 2488, 4)))
	goto L17
L17:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 84, 4)))
	v80 = m.T0[v79].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v14, v70, v58-v70, v75, v77)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v82 = F_strlen(m, l3)
	mBase = m.M
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 2488, 4)))
	goto L19
L19:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 84, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v14, l3, v82, v84, v86)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v91 = F_strlen(m, l4)
	mBase = m.M
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 2488, 4)))
	goto L21
L21:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 84, 4)))
	v98 = m.T0[v97].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v14, l4, v91, v93, v95)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L15
	} else {
		goto L22
	}
L22:
	;
	v100 = F_strlen(m, l5)
	mBase = m.M
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 2488, 4)))
	goto L23
L23:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 84, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v14, l5, v100, v102, v104)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32) int32)(m, v14)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L15
	} else {
		goto L26
	}
L25:
	;
	m.G0 = v12 + int32(448)
	return
L26:
	;
	if v111 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l2
	F__Z15sql_print_errorPKcz(m, int32(8933756), v12)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L15
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	if l6 == int32(0) {
		goto L25
	} else {
		goto L31
	}
L30:
	;
	goto L25
L31:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2304, 4)))
	if base.Ui32(v120) < base.Ui32(int32(3)) {
		goto L25
	} else {
		goto L32
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l4
	F__Z15sql_print_errorPKcz(m, int32(8510214), v12+int32(16))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L15
	} else {
		goto L33
	}
L33:
	;
	goto L25
}
func F_proc_info_dummy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	return
}
func F_put_header_entry_named(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = v8 - v9
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v10)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		base.MemoryCopy(m, v13, v14, v12)
	} else {
	}
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v17 = int32(1)
	v21 = v16 - v17 | l3<<(uint(int32(4))%32)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	switch v24 - int32(2) {
	case 0:
		if base.Ui32(int32(4094)) < base.Ui32(l3) {
			v50 = v17
		} else {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))) = uint16(v21)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v41 + v42
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v45 + v46
			v50 = int32(0)
		}
	case 1:
		if base.Ui32(int32(1048574)) < base.Ui32(l3) {
			v50 = v17
		} else {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))) = uint16(v21)
			v34 = int32(base.Ui32(v21) >> (uint(int32(16)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v34)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v41 + v42
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v45 + v46
			v50 = int32(0)
		}
	case 2:
		if base.Ui32(l3) <= base.Ui32(int32(268435454)) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 4))) = v21
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v41 + v42
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v45 + v46
			v50 = int32(0)
		} else {
			v50 = v17
		}
	case 3:
		v38 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 6, 1))) = uint8(v38)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 4))) = v21
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v41 + v42
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v45 + v46
		v50 = int32(0)
	default:
		v50 = v17
	}
	return v50
}
func F_put_header_entry_num(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v7)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v10 = int32(1)
	v14 = v9 - v10 | l3<<(uint(int32(3))%32)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	switch v17 - v10 {
	case 0:
		if base.Ui32(int32(30)) < base.Ui32(l3) {
			v40 = v10
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 1))) = uint8(v14)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v35 + v36
			v40 = int32(0)
		}
	case 1:
		if base.Ui32(int32(8190)) < base.Ui32(l3) {
			v40 = v10
		} else {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 2))) = uint16(v14)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v35 + v36
			v40 = int32(0)
		}
	case 2:
		if base.Ui32(int32(2097150)) < base.Ui32(l3) {
			v40 = v10
		} else {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 2))) = uint16(v14)
			v30 = int32(base.Ui32(v14) >> (uint(int32(16)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 1))) = uint8(v30)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v35 + v36
			v40 = int32(0)
		}
	case 3:
		if base.Ui32(int32(536870910)) < base.Ui32(l3) {
			v40 = v10
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 4))) = v14
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v35 + v36
			v40 = int32(0)
		}
	default:
		v40 = v10
	}
	return v40
}
