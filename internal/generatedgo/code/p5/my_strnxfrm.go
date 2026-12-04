package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnxfrm_ucs2_general_mysql500_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v146 int32
	_ = v146
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v212, v212__h uint64
	_, _ = v212, v212__h
	var v213, v213__h uint64
	_, _ = v213, v213__h
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v289, v289__h uint64
	_, _ = v289, v289__h
	var v291, v291__h uint64
	_, _ = v291, v291__h
	var v292, v292__h uint64
	_, _ = v292, v292__h
	var v293, v293__h uint64
	_, _ = v293, v293__h
	var v297, v297__h uint64
	_, _ = v297, v297__h
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	v9 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = l5 + l6
	v20 = l2 + l3
	if l3 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v89 - l5
	if base.Ui32(v89) < base.Ui32(v19) {
		goto L21
	} else {
		goto L22
	}
L2:
	;
	v84 = l4
	v86 = l2
	v89 = l5
	v91 = v9
	goto L1
L3:
	;
	goto L4
L4:
	;
	v24 = l5
	v26 = l2
	v27 = l4
	v34 = v9
	goto L5
L5:
	;
	if v27 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v84 = v27
	v86 = v26
	v89 = v24
	v91 = v34
	goto L1
L7:
	;
	goto L6
L8:
	;
	v40 = v24 + int32(2)
	if base.Ui32(v19) < base.Ui32(v40) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(1))), 0, 1))))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45<<(uint(int32(2))%32))), 18130464, 4)))
	if v48 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v60 = int32(base.Ui32(v58) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v60)
	v62 = int32(2)
	if v20-v26 < v62 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v58 = v45<<(uint(int32(8))%32) | v44
	goto L10
L12:
	;
	goto L13
L13:
	;
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v44<<(uint(int32(1))%32))), 0, 2))))
	v58 = v57
	goto L10
L14:
	;
	v67 = v62
	goto L16
L15:
	;
	v67 = int32(0)
	goto L16
L16:
	;
	v68 = v67 | v34
	v69 = int32(1)
	v70 = v27 - v69
	v72 = v26 + v69
	if base.Ui32(v72) < base.Ui32(v20) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v58)
	v77 = v26 + int32(2)
	goto L19
L18:
	;
	v77 = v72
	goto L19
L19:
	;
	if base.Ui32(v77) < base.Ui32(v20) {
		v24 = v40
		v26 = v77
		v27 = v70
		v34 = v68
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v84 = v70
	v86 = v77
	v89 = v40
	v91 = v68
	goto L1
L21:
	;
	v99 = int32(2)
	goto L23
L22:
	;
	v99 = int32(0)
	goto L23
L23:
	;
	v100 = v99 | v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v100
	if l7&int32(64) == int32(0) {
		v162 = v86
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v169 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L40
	} else {
		goto L41
	}
L25:
	;
	if v84 == int32(0) {
		v162 = v86
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v109 = v17 + int32(8)
	if base.Ui32(v20) <= base.Ui32(v86) {
		v146 = v86
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v157 | v100
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v162 = v86 + v160
	goto L24
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v146 - v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4))) = base.B2i32(base.Ui32(v20-v86) < base.Ui32(v84<<(uint(int32(1))%32)))
	goto L27
L29:
	;
	if v84 == int32(0) {
		v146 = v86
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v124 = v86
	v125 = v84 - int32(1)
	goto L31
L31:
	;
	v127 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v127)
	v130 = v124 + int32(1)
	if base.Ui32(v130) < base.Ui32(v20) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v146 = v136
	goto L28
L33:
	;
	v132 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1, 1))) = uint8(v132)
	v136 = v124 + int32(2)
	goto L35
L34:
	;
	v136 = v130
	goto L35
L35:
	;
	if base.Ui32(v20) <= base.Ui32(v136) {
		v146 = v136
		goto L28
	} else {
		goto L36
	}
L36:
	;
	if v125 != int32(0) {
		v124 = v136
		v125 = v125 - int32(1)
		goto L31
	} else {
		goto L37
	}
L37:
	;
	goto L32
L38:
	;
	if l7&int32(128) == int32(0) {
		v369 = v162
		goto L81
	} else {
		goto L82
	}
L39:
	;
	goto L38
L40:
	;
	if v169 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	if v169 == int32(0) {
		goto L39
	} else {
		goto L62
	}
L43:
	;
	v173 = v162 - int32(1)
	if base.Ui32(v173) < base.Ui32(l2) {
		goto L39
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	if base.Ui32(v162) <= base.Ui32(l2) {
		goto L39
	} else {
		goto L50
	}
L46:
	;
	v175 = l2
	v179 = v173
	goto L47
L47:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
	v185 = int32(-1)
	v186 = v184 ^ v185
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))) = uint8(v186)
	v189 = v183 ^ v185
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v189)
	v191 = int32(1)
	v192 = v175 + v191
	v194 = v179 - v191
	if base.Ui32(v192) <= base.Ui32(v194) {
		v175 = v192
		v179 = v194
		goto L47
	} else {
		goto L49
	}
L48:
	;
	goto L39
L49:
	;
	goto L48
L50:
	;
	v197 = v162 - l2
	if base.Ui32(v197) < base.Ui32(int32(16)) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v233 = v225
	goto L59
L52:
	;
	v225 = l2
	goto L51
L53:
	;
	goto L54
L54:
	;
	v201 = v197 & int32(-16)
	v203 = l2
	v205 = v201
	goto L55
L55:
	;
	v211 = int32(0)
	base.Simd_p_fx3(m, v203)
	v216 = int32(16)
	v219 = v205 - v216
	if v219 != 0 {
		v203 = v203 + v216
		v205 = v219
		goto L55
	} else {
		goto L57
	}
L56:
	;
	if v197 == v201 {
		goto L39
	} else {
		goto L58
	}
L57:
	;
	goto L56
L58:
	;
	v225 = l2 + v201
	goto L51
L59:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
	v239 = v237 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v239)
	v242 = v233 + int32(1)
	if v242 != v162 {
		v233 = v242
		goto L59
	} else {
		goto L61
	}
L60:
	;
	goto L39
L61:
	;
	goto L60
L62:
	;
	v247 = v162 - int32(1)
	if base.Ui32(v247) <= base.Ui32(l2) {
		goto L39
	} else {
		goto L63
	}
L63:
	;
	v252 = v162 - int32(2)
	v254 = l2 + int32(1)
	if base.Ui32(v254) < base.Ui32(v252) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v316 = v308
	v319 = v311
	goto L78
L65:
	;
	v256 = v252
	goto L67
L66:
	;
	v256 = v254
	goto L67
L67:
	;
	v257 = l2 ^ int32(-1) + v256
	v259 = base.B2i32(v257 != int32(0))
	v261 = int32(1)
	v263 = int32(base.Ui32(v257-v259)>>(uint(v261)%32)) + v259
	v265 = v263 + v261
	if base.Ui32(v265) < base.Ui32(int32(32)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v308 = l2
	v311 = v247
	goto L64
L69:
	;
	goto L70
L70:
	;
	if base.Ui32(v162) <= base.Ui32(l2) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v277 = v265 & int32(-16)
	v280 = l2
	v282 = v162 - int32(16)
	v283 = v277
	goto L74
L72:
	;
	if base.Ui32(v254+v263) <= base.Ui32(v162+(v263^int32(-1))) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v308 = l2
	v311 = v247
	goto L64
L74:
	;
	v288 = int32(0)
	v292, v292__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v282, v280, v292, v292__h)
	v300 = int32(16)
	v305 = v283 - v300
	if v305 != 0 {
		v280 = v280 + v300
		v282 = v282 - v300
		v283 = v305
		goto L74
	} else {
		goto L76
	}
L75:
	;
	if v265 == v277 {
		goto L39
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	v308 = l2 + v277
	v311 = v247 - v277
	goto L64
L78:
	;
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))))
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))) = uint8(v324)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))) = uint8(v323)
	v327 = int32(1)
	v328 = v316 + v327
	v330 = v319 - v327
	if base.Ui32(v328) < base.Ui32(v330) {
		v316 = v328
		v319 = v330
		goto L78
	} else {
		goto L80
	}
L79:
	;
	goto L39
L80:
	;
	goto L79
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369 - l2
	m.G0 = v17 + int32(16)
	return
L82:
	;
	if base.Ui32(v20) <= base.Ui32(v162) {
		v369 = v162
		goto L81
	} else {
		goto L83
	}
L83:
	;
	if base.Ui32(v162) < base.Ui32(v20) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v369 = v366 - v162 + v162
	goto L81
L85:
	;
	v350 = v162
	goto L88
L86:
	;
	v366 = v162
	goto L87
L87:
	;
	goto L84
L88:
	;
	v352 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))) = uint8(v352)
	v355 = v350 + int32(1)
	if base.Ui32(v355) < base.Ui32(v20) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v366 = v361
	goto L87
L90:
	;
	v357 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 1, 1))) = uint8(v357)
	v361 = v350 + int32(2)
	goto L92
L91:
	;
	v361 = v355
	goto L92
L92:
	;
	if base.Ui32(v361) < base.Ui32(v20) {
		v350 = v361
		goto L88
	} else {
		goto L93
	}
L93:
	;
	goto L89
}
func F_my_strnxfrm_unicode_full_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v180, v180__h uint64
	_, _ = v180, v180__h
	var v181, v181__h uint64
	_, _ = v181, v181__h
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v257, v257__h uint64
	_, _ = v257, v257__h
	var v259, v259__h uint64
	_, _ = v259, v259__h
	var v260, v260__h uint64
	_, _ = v260, v260__h
	var v261, v261__h uint64
	_, _ = v261, v261__h
	var v265, v265__h uint64
	_, _ = v265, v265__h
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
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
	v109 = l2 + v106
	if l7&int32(64) == int32(0) {
		v128 = v109
		goto L21
	} else {
		goto L22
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
	v137 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L35
	} else {
		goto L36
	}
L22:
	;
	if v96 == int32(0) {
		v128 = v109
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v116 = l3 - v106
	v118 = v96 * int32(3)
	if base.Ui32(v116) < base.Ui32(v118) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v93 | int32(1)
	goto L26
L25:
	;
	goto L26
L26:
	;
	if base.Ui32(v116) < base.Ui32(v118) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v124 = v116
	goto L29
L28:
	;
	v124 = v118
	goto L29
L29:
	;
	if v124 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	base.MemoryFill(m, v109, int32(0), v124)
	goto L32
L31:
	;
	goto L32
L32:
	;
	v128 = v109 + v124
	goto L21
L33:
	;
	if l7&int32(128) == int32(0) {
		v316 = v128
		goto L76
	} else {
		goto L77
	}
L34:
	;
	goto L33
L35:
	;
	if v137 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	if v137 == int32(0) {
		goto L34
	} else {
		goto L57
	}
L38:
	;
	v141 = v128 - int32(1)
	if base.Ui32(v141) < base.Ui32(l2) {
		goto L34
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	if base.Ui32(v128) <= base.Ui32(l2) {
		goto L34
	} else {
		goto L45
	}
L41:
	;
	v143 = l2
	v147 = v141
	goto L42
L42:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	v153 = int32(-1)
	v154 = v152 ^ v153
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))) = uint8(v154)
	v157 = v151 ^ v153
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v157)
	v159 = int32(1)
	v160 = v143 + v159
	v162 = v147 - v159
	if base.Ui32(v160) <= base.Ui32(v162) {
		v143 = v160
		v147 = v162
		goto L42
	} else {
		goto L44
	}
L43:
	;
	goto L34
L44:
	;
	goto L43
L45:
	;
	v165 = v128 - l2
	if base.Ui32(v165) < base.Ui32(int32(16)) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v201 = v193
	goto L54
L47:
	;
	v193 = l2
	goto L46
L48:
	;
	goto L49
L49:
	;
	v169 = v165 & int32(-16)
	v171 = l2
	v173 = v169
	goto L50
L50:
	;
	v179 = int32(0)
	base.Simd_p_fx3(m, v171)
	v184 = int32(16)
	v187 = v173 - v184
	if v187 != 0 {
		v171 = v171 + v184
		v173 = v187
		goto L50
	} else {
		goto L52
	}
L51:
	;
	if v165 == v169 {
		goto L34
	} else {
		goto L53
	}
L52:
	;
	goto L51
L53:
	;
	v193 = l2 + v169
	goto L46
L54:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))))
	v207 = v205 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))) = uint8(v207)
	v210 = v201 + int32(1)
	if v210 != v128 {
		v201 = v210
		goto L54
	} else {
		goto L56
	}
L55:
	;
	goto L34
L56:
	;
	goto L55
L57:
	;
	v215 = v128 - int32(1)
	if base.Ui32(v215) <= base.Ui32(l2) {
		goto L34
	} else {
		goto L58
	}
L58:
	;
	v220 = v128 - int32(2)
	v222 = l2 + int32(1)
	if base.Ui32(v222) < base.Ui32(v220) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v284 = v276
	v287 = v279
	goto L73
L60:
	;
	v224 = v220
	goto L62
L61:
	;
	v224 = v222
	goto L62
L62:
	;
	v225 = l2 ^ int32(-1) + v224
	v227 = base.B2i32(v225 != int32(0))
	v229 = int32(1)
	v231 = int32(base.Ui32(v225-v227)>>(uint(v229)%32)) + v227
	v233 = v231 + v229
	if base.Ui32(v233) < base.Ui32(int32(32)) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v276 = l2
	v279 = v215
	goto L59
L64:
	;
	goto L65
L65:
	;
	if base.Ui32(v128) <= base.Ui32(l2) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v245 = v233 & int32(-16)
	v248 = l2
	v250 = v128 - int32(16)
	v251 = v245
	goto L69
L67:
	;
	if base.Ui32(v222+v231) <= base.Ui32(v128+(v231^int32(-1))) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v276 = l2
	v279 = v215
	goto L59
L69:
	;
	v256 = int32(0)
	v260, v260__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v250, v248, v260, v260__h)
	v268 = int32(16)
	v273 = v251 - v268
	if v273 != 0 {
		v248 = v248 + v268
		v250 = v250 - v268
		v251 = v273
		goto L69
	} else {
		goto L71
	}
L70:
	;
	if v233 == v245 {
		goto L34
	} else {
		goto L72
	}
L71:
	;
	goto L70
L72:
	;
	v276 = l2 + v245
	v279 = v215 - v245
	goto L59
L73:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))) = uint8(v292)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 1))) = uint8(v291)
	v295 = int32(1)
	v296 = v284 + v295
	v298 = v287 - v295
	if base.Ui32(v296) < base.Ui32(v298) {
		v284 = v296
		v287 = v298
		goto L73
	} else {
		goto L75
	}
L74:
	;
	goto L34
L75:
	;
	goto L74
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v316 - l2
	m.G0 = v17 + int32(16)
	return
L77:
	;
	if base.Ui32(v20) <= base.Ui32(v128) {
		v316 = v128
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v313 = v20 - v128
	if v313 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	base.MemoryFill(m, v128, int32(0), v313)
	goto L81
L80:
	;
	goto L81
L81:
	;
	v316 = v20
	goto L76
}
func F_my_strnxfrm_utf8mb3_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v238 int32
	_ = v238
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v294, v294__h uint64
	_, _ = v294, v294__h
	var v295, v295__h uint64
	_, _ = v295, v295__h
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v371, v371__h uint64
	_, _ = v371, v371__h
	var v373, v373__h uint64
	_, _ = v373, v373__h
	var v374, v374__h uint64
	_, _ = v374, v374__h
	var v375, v375__h uint64
	_, _ = v375, v375__h
	var v379, v379__h uint64
	_, _ = v379, v379__h
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v432 int32
	_ = v432
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v454 int32
	_ = v454
	v9 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = l4
	v18 = l2 + l3
	v20 = v15 + int32(12)
	v21 = l5 + l6
	if base.Ui32(v18) <= base.Ui32(l2) {
		v159 = l5
		v160 = l2
		v163 = v9
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v176 = l2 + v175
	if l7&int32(64) == int32(0) {
		goto L42
	} else {
		goto L43
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v159 - l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v160 - l2
	if v21 != v159 {
		goto L38
	} else {
		goto L39
	}
L3:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v37 = v30
	v38 = l5
	v39 = l2
	v42 = v9
	goto L4
L4:
	;
	if v37 == int32(0) {
		v159 = v38
		v160 = v39
		v163 = v42
		goto L2
	} else {
		goto L6
	}
L5:
	;
	v159 = v141
	v160 = v145
	v163 = v150
	goto L2
L6:
	;
	if base.Ui32(v21) <= base.Ui32(v38) {
		v159 = v38
		v160 = v39
		v163 = v42
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v47 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if int32(0) <= v47 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v148 = v146 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v148
	v150 = v143 | v42
	if base.Ui32(v145) < base.Ui32(v18) {
		v37 = v148
		v38 = v141
		v39 = v145
		v42 = v150
		goto L4
	} else {
		goto L37
	}
L9:
	;
	v141 = v134
	v143 = v136
	v145 = v39 + int32(2)
	goto L8
L10:
	;
	v50 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v50)
	v52 = int32(2)
	if v18-v39 < v52 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	if base.Ui32(v47) < base.Ui32(int32(-62)) {
		v159 = v38
		v160 = v39
		v163 = v42
		goto L2
	} else {
		goto L19
	}
L13:
	;
	v57 = v52
	goto L15
L14:
	;
	v57 = v50
	goto L15
L15:
	;
	v58 = int32(1)
	v59 = v38 + v58
	v61 = v39 + v58
	if base.Ui32(v18) <= base.Ui32(v61) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v141 = v59
	v143 = v57
	v145 = v61
	goto L8
L17:
	;
	goto L18
L18:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))) = uint8(v47)
	v134 = v59
	v136 = v57
	goto L9
L19:
	;
	v67 = v47 & int32(255)
	if base.Ui32(v47) <= base.Ui32(int32(-33)) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v120 = int32(base.Ui32(v115) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v120)
	v122 = int32(2)
	if v18-v39 < v122 {
		goto L31
	} else {
		goto L32
	}
L21:
	;
	if base.Ui32(v21) < base.Ui32(v38+int32(2)) {
		v159 = v38
		v160 = v39
		v163 = v42
		goto L2
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v47) {
		v159 = v38
		v160 = v39
		v163 = v42
		goto L2
	} else {
		goto L26
	}
L24:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	v77 = (v73 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v77) {
		v159 = v38
		v160 = v39
		v163 = v42
		goto L2
	} else {
		goto L25
	}
L25:
	;
	v115 = v67<<(uint(int32(6))%32)&int32(1984) | v77
	v118 = int32(2)
	goto L20
L26:
	;
	if base.Ui32(v21) < base.Ui32(v38+int32(3)) {
		v159 = v38
		v160 = v39
		v163 = v42
		goto L2
	} else {
		goto L27
	}
L27:
	;
	v91 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	if int32(-65) < v91 {
		v159 = v38
		v160 = v39
		v163 = v42
		goto L2
	} else {
		goto L28
	}
L28:
	;
	v94 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
	if int32(-65) < v94 {
		v159 = v38
		v160 = v39
		v163 = v42
		goto L2
	} else {
		goto L29
	}
L29:
	;
	if base.B2i32(v47 == int32(-32))&base.B2i32(base.Ui32(v91) < base.Ui32(int32(-96))) != 0 {
		v159 = v38
		v160 = v39
		v163 = v42
		goto L2
	} else {
		goto L30
	}
L30:
	;
	v102 = int32(63)
	v115 = v94&v102 | (v67<<(uint(int32(12))%32)&int32(61440) | v91&v102<<(uint(int32(6))%32))
	v118 = int32(3)
	goto L20
L31:
	;
	v127 = v122
	goto L33
L32:
	;
	v127 = int32(0)
	goto L33
L33:
	;
	v128 = v38 + v118
	v130 = v39 + int32(1)
	if base.Ui32(v18) <= base.Ui32(v130) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v141 = v128
	v143 = v127
	v145 = v130
	goto L8
L35:
	;
	goto L36
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))) = uint8(v115)
	v134 = v128
	v136 = v127
	goto L9
L37:
	;
	goto L5
L38:
	;
	v172 = int32(2)
	goto L40
L39:
	;
	v172 = int32(0)
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v172 | v163
	goto L1
L41:
	;
	v251 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L61
	} else {
		goto L62
	}
L42:
	;
	v238 = v176
	goto L41
L43:
	;
	goto L44
L44:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v181 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v238 = v176
	goto L41
L46:
	;
	goto L47
L47:
	;
	if base.Ui32(l3) <= base.Ui32(v175) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v226 | base.B2i32(base.Ui32(l3-v175) < base.Ui32(v181<<(uint(int32(1))%32)))
	v238 = v219
	goto L41
L49:
	;
	v219 = v176
	goto L48
L50:
	;
	goto L51
L51:
	;
	v191 = v176
	v193 = v181 - int32(1)
	goto L52
L52:
	;
	v199 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))) = uint8(v199)
	v202 = v191 + int32(1)
	if base.Ui32(v202) < base.Ui32(v18) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v219 = v208
	goto L48
L54:
	;
	v204 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 1, 1))) = uint8(v204)
	v208 = v191 + int32(2)
	goto L56
L55:
	;
	v208 = v202
	goto L56
L56:
	;
	if base.Ui32(v18) <= base.Ui32(v208) {
		v219 = v208
		goto L48
	} else {
		goto L57
	}
L57:
	;
	if v193 != int32(0) {
		v191 = v208
		v193 = v193 - int32(1)
		goto L52
	} else {
		goto L58
	}
L58:
	;
	goto L53
L59:
	;
	if l7&int32(128) == int32(0) {
		goto L103
	} else {
		goto L104
	}
L60:
	;
	goto L59
L61:
	;
	if v251 != 0 {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	if v251 == int32(0) {
		goto L60
	} else {
		goto L83
	}
L64:
	;
	v255 = v238 - int32(1)
	if base.Ui32(v255) < base.Ui32(l2) {
		goto L60
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	if base.Ui32(v238) <= base.Ui32(l2) {
		goto L60
	} else {
		goto L71
	}
L67:
	;
	v257 = l2
	v261 = v255
	goto L68
L68:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 1))))
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))))
	v267 = int32(-1)
	v268 = v266 ^ v267
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 1))) = uint8(v268)
	v271 = v265 ^ v267
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))) = uint8(v271)
	v273 = int32(1)
	v274 = v257 + v273
	v276 = v261 - v273
	if base.Ui32(v274) <= base.Ui32(v276) {
		v257 = v274
		v261 = v276
		goto L68
	} else {
		goto L70
	}
L69:
	;
	goto L60
L70:
	;
	goto L69
L71:
	;
	v279 = v238 - l2
	if base.Ui32(v279) < base.Ui32(int32(16)) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v315 = v307
	goto L80
L73:
	;
	v307 = l2
	goto L72
L74:
	;
	goto L75
L75:
	;
	v283 = v279 & int32(-16)
	v285 = l2
	v287 = v283
	goto L76
L76:
	;
	v293 = int32(0)
	base.Simd_p_fx3(m, v285)
	v298 = int32(16)
	v301 = v287 - v298
	if v301 != 0 {
		v285 = v285 + v298
		v287 = v301
		goto L76
	} else {
		goto L78
	}
L77:
	;
	if v279 == v283 {
		goto L60
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	v307 = l2 + v283
	goto L72
L80:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))))
	v321 = v319 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))) = uint8(v321)
	v324 = v315 + int32(1)
	if v324 != v238 {
		v315 = v324
		goto L80
	} else {
		goto L82
	}
L81:
	;
	goto L60
L82:
	;
	goto L81
L83:
	;
	v329 = v238 - int32(1)
	if base.Ui32(v329) <= base.Ui32(l2) {
		goto L60
	} else {
		goto L84
	}
L84:
	;
	v334 = v238 - int32(2)
	v336 = l2 + int32(1)
	if base.Ui32(v336) < base.Ui32(v334) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v398 = v390
	v401 = v393
	goto L99
L86:
	;
	v338 = v334
	goto L88
L87:
	;
	v338 = v336
	goto L88
L88:
	;
	v339 = l2 ^ int32(-1) + v338
	v341 = base.B2i32(v339 != int32(0))
	v343 = int32(1)
	v345 = int32(base.Ui32(v339-v341)>>(uint(v343)%32)) + v341
	v347 = v345 + v343
	if base.Ui32(v347) < base.Ui32(int32(32)) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v390 = l2
	v393 = v329
	goto L85
L90:
	;
	goto L91
L91:
	;
	if base.Ui32(v238) <= base.Ui32(l2) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v359 = v347 & int32(-16)
	v362 = l2
	v364 = v238 - int32(16)
	v365 = v359
	goto L95
L93:
	;
	if base.Ui32(v336+v345) <= base.Ui32(v238+(v345^int32(-1))) {
		goto L92
	} else {
		goto L94
	}
L94:
	;
	v390 = l2
	v393 = v329
	goto L85
L95:
	;
	v370 = int32(0)
	v374, v374__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v364, v362, v374, v374__h)
	v382 = int32(16)
	v387 = v365 - v382
	if v387 != 0 {
		v362 = v362 + v382
		v364 = v364 - v382
		v365 = v387
		goto L95
	} else {
		goto L97
	}
L96:
	;
	if v347 == v359 {
		goto L60
	} else {
		goto L98
	}
L97:
	;
	goto L96
L98:
	;
	v390 = l2 + v359
	v393 = v329 - v359
	goto L85
L99:
	;
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 1))))
	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 1))) = uint8(v406)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))) = uint8(v405)
	v409 = int32(1)
	v410 = v398 + v409
	v412 = v401 - v409
	if base.Ui32(v410) < base.Ui32(v412) {
		v398 = v410
		v401 = v412
		goto L99
	} else {
		goto L101
	}
L100:
	;
	goto L60
L101:
	;
	goto L100
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v454 - l2
	m.G0 = v15 + int32(16)
	return
L103:
	;
	v454 = v238
	goto L102
L104:
	;
	goto L105
L105:
	;
	if base.Ui32(v18) <= base.Ui32(v238) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v454 = v238
	goto L102
L107:
	;
	goto L108
L108:
	;
	v432 = v238
	goto L109
L109:
	;
	v439 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 1))) = uint8(v439)
	v442 = v432 + int32(1)
	if base.Ui32(v442) < base.Ui32(v18) {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v454 = v448
	goto L102
L111:
	;
	v444 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 1, 1))) = uint8(v444)
	v448 = v432 + int32(2)
	goto L113
L112:
	;
	v448 = v442
	goto L113
L113:
	;
	if base.Ui32(v448) < base.Ui32(v18) {
		v432 = v448
		goto L109
	} else {
		goto L114
	}
L114:
	;
	goto L110
}
func F_my_strnxfrm_utf8mb4_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v215 int32
	_ = v215
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v271, v271__h uint64
	_, _ = v271, v271__h
	var v272, v272__h uint64
	_, _ = v272, v272__h
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v348, v348__h uint64
	_, _ = v348, v348__h
	var v350, v350__h uint64
	_, _ = v350, v350__h
	var v351, v351__h uint64
	_, _ = v351, v351__h
	var v352, v352__h uint64
	_, _ = v352, v352__h
	var v356, v356__h uint64
	_, _ = v356, v356__h
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v409 int32
	_ = v409
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v431 int32
	_ = v431
	v9 = int32(0)
	v13 = m.G0
	v14 = int32(16)
	v15 = v13 - v14
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = l4
	v18 = l2 + l3
	v20 = v15 + int32(12)
	v21 = l5 + l6
	v28 = m.G0
	v30 = v28 - v14
	m.G0 = v30
	if base.Ui32(v18) <= base.Ui32(l2) {
		v134 = l2
		v135 = l5
		v138 = v9
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v153 = l2 + v152
	if l7&int32(64) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v135 - l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v134 - l2
	if base.Ui32(v135) < base.Ui32(v21) {
		goto L30
	} else {
		goto L31
	}
L3:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v40 = v33
	v41 = l2
	v42 = l5
	v45 = v9
	goto L4
L4:
	;
	if v40 == int32(0) {
		v134 = v41
		v135 = v42
		v138 = v45
		goto L2
	} else {
		goto L6
	}
L5:
	;
	v134 = v120
	v135 = v118
	v138 = v125
	goto L2
L6:
	;
	if base.Ui32(v21) <= base.Ui32(v42) {
		v134 = v41
		v135 = v42
		v138 = v45
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if int32(0) <= v49 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v123 = v121 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v123
	v125 = v119 | v45
	if base.Ui32(v120) < base.Ui32(v18) {
		v40 = v123
		v41 = v120
		v42 = v118
		v45 = v125
		goto L4
	} else {
		goto L29
	}
L9:
	;
	v118 = v113
	v119 = v114
	v120 = v41 + int32(2)
	goto L8
L10:
	;
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49<<(uint(int32(1))%32))), 8966560, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = v54
	v57 = int32(base.Ui32(v54) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v57)
	v59 = int32(2)
	if v18-v41 < v59 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v74 = F_my_mb_wc_utf8mb4_quick(m, v30+int32(12), v42, v21)
	mBase = m.M
	if v74 <= int32(0) {
		v134 = v41
		v135 = v42
		v138 = v45
		goto L2
	} else {
		goto L19
	}
L13:
	;
	v64 = v59
	goto L15
L14:
	;
	v64 = int32(0)
	goto L15
L15:
	;
	v65 = int32(1)
	v66 = v42 + v65
	v68 = v41 + v65
	if base.Ui32(v18) <= base.Ui32(v68) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v118 = v66
	v119 = v64
	v120 = v68
	goto L8
L17:
	;
	goto L18
L18:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))) = uint8(v70)
	v113 = v66
	v114 = v64
	goto L9
L19:
	;
	v77 = v42 + v74
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	if base.Ui32(int32(65535)) < base.Ui32(v79) {
		v96 = int32(65533)
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = v96
	v99 = int32(base.Ui32(v96) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v99)
	v101 = int32(2)
	if v18-v41 < v101 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v79)>>(uint(int32(6))%32))&int32(67108860))), 18129440, 4)))
	if v86 == int32(0) {
		v96 = v79
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v79&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v96 = v94
	goto L20
L23:
	;
	v106 = v101
	goto L25
L24:
	;
	v106 = int32(0)
	goto L25
L25:
	;
	v108 = v41 + int32(1)
	if base.Ui32(v18) <= base.Ui32(v108) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v118 = v77
	v119 = v106
	v120 = v108
	goto L8
L27:
	;
	goto L28
L28:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))) = uint8(v110)
	v113 = v77
	v114 = v106
	goto L9
L29:
	;
	goto L5
L30:
	;
	v146 = int32(2)
	goto L32
L31:
	;
	v146 = int32(0)
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v146 | v138
	m.G0 = v30 + int32(16)
	goto L1
L33:
	;
	v228 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L53
	} else {
		goto L54
	}
L34:
	;
	v215 = v153
	goto L33
L35:
	;
	goto L36
L36:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v158 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v215 = v153
	goto L33
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(l3) <= base.Ui32(v152) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v203 | base.B2i32(base.Ui32(l3-v152) < base.Ui32(v158<<(uint(int32(1))%32)))
	v215 = v196
	goto L33
L41:
	;
	v196 = v153
	goto L40
L42:
	;
	goto L43
L43:
	;
	v168 = v153
	v170 = v158 - int32(1)
	goto L44
L44:
	;
	v176 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))) = uint8(v176)
	v179 = v168 + int32(1)
	if base.Ui32(v179) < base.Ui32(v18) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v196 = v185
	goto L40
L46:
	;
	v181 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 1, 1))) = uint8(v181)
	v185 = v168 + int32(2)
	goto L48
L47:
	;
	v185 = v179
	goto L48
L48:
	;
	if base.Ui32(v18) <= base.Ui32(v185) {
		v196 = v185
		goto L40
	} else {
		goto L49
	}
L49:
	;
	if v170 != int32(0) {
		v168 = v185
		v170 = v170 - int32(1)
		goto L44
	} else {
		goto L50
	}
L50:
	;
	goto L45
L51:
	;
	if l7&int32(128) == int32(0) {
		goto L95
	} else {
		goto L96
	}
L52:
	;
	goto L51
L53:
	;
	if v228 != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	goto L55
L55:
	;
	if v228 == int32(0) {
		goto L52
	} else {
		goto L75
	}
L56:
	;
	v232 = v215 - int32(1)
	if base.Ui32(v232) < base.Ui32(l2) {
		goto L52
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	if base.Ui32(v215) <= base.Ui32(l2) {
		goto L52
	} else {
		goto L63
	}
L59:
	;
	v234 = l2
	v238 = v232
	goto L60
L60:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))))
	v244 = int32(-1)
	v245 = v243 ^ v244
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))) = uint8(v245)
	v248 = v242 ^ v244
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))) = uint8(v248)
	v250 = int32(1)
	v251 = v234 + v250
	v253 = v238 - v250
	if base.Ui32(v251) <= base.Ui32(v253) {
		v234 = v251
		v238 = v253
		goto L60
	} else {
		goto L62
	}
L61:
	;
	goto L52
L62:
	;
	goto L61
L63:
	;
	v256 = v215 - l2
	if base.Ui32(v256) < base.Ui32(int32(16)) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v292 = v284
	goto L72
L65:
	;
	v284 = l2
	goto L64
L66:
	;
	goto L67
L67:
	;
	v260 = v256 & int32(-16)
	v262 = l2
	v264 = v260
	goto L68
L68:
	;
	v270 = int32(0)
	base.Simd_p_fx3(m, v262)
	v275 = int32(16)
	v278 = v264 - v275
	if v278 != 0 {
		v262 = v262 + v275
		v264 = v278
		goto L68
	} else {
		goto L70
	}
L69:
	;
	if v256 == v260 {
		goto L52
	} else {
		goto L71
	}
L70:
	;
	goto L69
L71:
	;
	v284 = l2 + v260
	goto L64
L72:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
	v298 = v296 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))) = uint8(v298)
	v301 = v292 + int32(1)
	if v301 != v215 {
		v292 = v301
		goto L72
	} else {
		goto L74
	}
L73:
	;
	goto L52
L74:
	;
	goto L73
L75:
	;
	v306 = v215 - int32(1)
	if base.Ui32(v306) <= base.Ui32(l2) {
		goto L52
	} else {
		goto L76
	}
L76:
	;
	v311 = v215 - int32(2)
	v313 = l2 + int32(1)
	if base.Ui32(v313) < base.Ui32(v311) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v375 = v367
	v378 = v370
	goto L91
L78:
	;
	v315 = v311
	goto L80
L79:
	;
	v315 = v313
	goto L80
L80:
	;
	v316 = l2 ^ int32(-1) + v315
	v318 = base.B2i32(v316 != int32(0))
	v320 = int32(1)
	v322 = int32(base.Ui32(v316-v318)>>(uint(v320)%32)) + v318
	v324 = v322 + v320
	if base.Ui32(v324) < base.Ui32(int32(32)) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v367 = l2
	v370 = v306
	goto L77
L82:
	;
	goto L83
L83:
	;
	if base.Ui32(v215) <= base.Ui32(l2) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v336 = v324 & int32(-16)
	v339 = l2
	v341 = v215 - int32(16)
	v342 = v336
	goto L87
L85:
	;
	if base.Ui32(v313+v322) <= base.Ui32(v215+(v322^int32(-1))) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v367 = l2
	v370 = v306
	goto L77
L87:
	;
	v347 = int32(0)
	v351, v351__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v341, v339, v351, v351__h)
	v359 = int32(16)
	v364 = v342 - v359
	if v364 != 0 {
		v339 = v339 + v359
		v341 = v341 - v359
		v342 = v364
		goto L87
	} else {
		goto L89
	}
L88:
	;
	if v324 == v336 {
		goto L52
	} else {
		goto L90
	}
L89:
	;
	goto L88
L90:
	;
	v367 = l2 + v336
	v370 = v306 - v336
	goto L77
L91:
	;
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))))
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))) = uint8(v383)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))) = uint8(v382)
	v386 = int32(1)
	v387 = v375 + v386
	v389 = v378 - v386
	if base.Ui32(v387) < base.Ui32(v389) {
		v375 = v387
		v378 = v389
		goto L91
	} else {
		goto L93
	}
L92:
	;
	goto L52
L93:
	;
	goto L92
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v431 - l2
	m.G0 = v15 + int32(16)
	return
L95:
	;
	v431 = v215
	goto L94
L96:
	;
	goto L97
L97:
	;
	if base.Ui32(v18) <= base.Ui32(v215) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v431 = v215
	goto L94
L99:
	;
	goto L100
L100:
	;
	v409 = v215
	goto L101
L101:
	;
	v416 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 1))) = uint8(v416)
	v419 = v409 + int32(1)
	if base.Ui32(v419) < base.Ui32(v18) {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	v431 = v425
	goto L94
L103:
	;
	v421 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 1, 1))) = uint8(v421)
	v425 = v409 + int32(2)
	goto L105
L104:
	;
	v425 = v419
	goto L105
L105:
	;
	if base.Ui32(v425) < base.Ui32(v18) {
		v409 = v425
		goto L101
	} else {
		goto L106
	}
L106:
	;
	goto L102
}
