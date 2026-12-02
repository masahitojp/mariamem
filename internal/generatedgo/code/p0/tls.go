package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_BuildTlsFinished(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	v4 = int32(0)
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4))) = int32(48)
	base.Simd_p_v128_store(m, v9, int32(32), v6, v6__h)
	base.Simd_p_v128_store(m, v9, int32(16), v6, v6__h)
	base.Simd_p_v128_store(m, v9, v4, v6, v6__h)
	v21 = v7 + int32(-4)
	v25 = int32(-173)
	if l0 == v4 {
		v81 = v25
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v9 - int32(-64)
	return v265
L2:
	;
	if v81 != 0 {
		v265 = v81
		goto L1
	} else {
		goto L21
	}
L3:
	;
	goto L2
L4:
	;
	if v9 == int32(0) {
		v81 = v25
		goto L3
	} else {
		goto L5
	}
L5:
	;
	if v21 == int32(0) {
		v81 = v25
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if base.Ui32(v32) < base.Ui32(int32(48)) {
		v81 = v25
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v38 = F_wc_Md5GetHash(m, v35+int32(460), v9)
	mBase = m.M
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v44 = F_wc_ShaGetHash(m, v39+int32(360), v7+int32(-48))
	mBase = m.M
	v45 = v38 | v44
	v46 = F_IsAtLeastTLSv1_2(m, l0)
	mBase = m.M
	if v46 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v75
	if v74 != 0 {
		goto L18
	} else {
		goto L19
	}
L9:
	;
	v74 = v45
	v75 = int32(36)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	if base.Ui32(int32(5)) <= base.Ui32(v50) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v64 != int32(5) {
		v74 = v63
		v75 = v65
		goto L8
	} else {
		goto L17
	}
L13:
	;
	if v50 != int32(8) {
		v63 = v45
		v64 = v50
		v65 = int32(36)
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v59 = F_wc_Sha256GetHash(m, v56+int32(556), v9)
	mBase = m.M
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	v63 = v59 | v45
	v64 = v61
	v65 = int32(32)
	goto L12
L16:
	;
	goto L15
L17:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v71 = F_wc_Sha384GetHash(m, v68+int32(672), v9)
	mBase = m.M
	v74 = v71 | v63
	v75 = int32(48)
	goto L8
L18:
	;
	v80 = int32(-320)
	goto L20
L19:
	;
	v80 = int32(0)
	goto L20
L20:
	;
	v81 = v80
	goto L3
L21:
	;
	v87 = int32(15919504)
	goto L25
L22:
	;
	v198 = int32(12)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v201 = v199 + int32(165)
	v202 = int32(48)
	v203 = int32(15)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v205 == int32(3) {
		goto L57
	} else {
		goto L58
	}
L23:
	;
	if v128-v130 == int32(0) {
		v197 = int32(15919520)
		goto L22
	} else {
		goto L38
	}
L25:
	;
	goto L26
L26:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v94 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	goto L23
L28:
	;
	v126 = v87
	v128 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v102 = l2 + int32(1)
	v103 = v87
	v104 = int32(3)
	v105 = v94
	goto L32
L31:
	;
	v126 = v122
	v128 = v124
	goto L27
L32:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
	if v105 != v107 {
		v122 = v103
		v124 = v105
		goto L31
	} else {
		goto L34
	}
L33:
	;
	v122 = v116
	v124 = int32(0)
	goto L31
L34:
	;
	if v107 == int32(0) {
		v122 = v103
		v124 = v105
		goto L31
	} else {
		goto L35
	}
L35:
	;
	if v104 == int32(0) {
		v122 = v103
		v124 = v105
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v113 = int32(1)
	v116 = v103 + v113
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	if v117 != 0 {
		v102 = v102 + v113
		v103 = v116
		v104 = v104 - v113
		v105 = v117
		goto L32
	} else {
		goto L37
	}
L37:
	;
	goto L33
L38:
	;
	v142 = int32(15919536)
	goto L41
L39:
	;
	if v183-v185 != 0 {
		v265 = int32(-173)
		goto L1
	} else {
		goto L54
	}
L41:
	;
	goto L42
L42:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v149 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	goto L39
L44:
	;
	v181 = v142
	v183 = int32(0)
	goto L43
L45:
	;
	goto L46
L46:
	;
	v157 = l2 + int32(1)
	v158 = v142
	v159 = int32(3)
	v160 = v149
	goto L48
L47:
	;
	v181 = v177
	v183 = v179
	goto L43
L48:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	if v160 != v162 {
		v177 = v158
		v179 = v160
		goto L47
	} else {
		goto L50
	}
L49:
	;
	v177 = v171
	v179 = int32(0)
	goto L47
L50:
	;
	if v162 == int32(0) {
		v177 = v158
		v179 = v160
		goto L47
	} else {
		goto L51
	}
L51:
	;
	if v159 == int32(0) {
		v177 = v158
		v179 = v160
		goto L47
	} else {
		goto L52
	}
L52:
	;
	v168 = int32(1)
	v171 = v158 + v168
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
	if v172 != 0 {
		v157 = v157 + v168
		v158 = v171
		v159 = v159 - v168
		v160 = v172
		goto L48
	} else {
		goto L53
	}
L53:
	;
	goto L49
L54:
	;
	v197 = int32(15919552)
	goto L22
L55:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	v218 = m.G0
	v220 = v218 - int32(128)
	m.G0 = v220
	if v213 != 0 {
		goto L64
	} else {
		goto L65
	}
L56:
	;
	goto L55
L57:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(int32(2)) < base.Ui32(v209) {
		v213 = int32(1)
		goto L56
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v213 = int32(0)
	goto L56
L60:
	;
	goto L59
L61:
	;
	v244 = base.AtomicFence(m)
	if base.Ui32(int32(4)) <= base.Ui32(v204) {
		goto L80
	} else {
		goto L81
	}
L62:
	;
	m.G0 = v220 + int32(128)
	goto L61
L63:
	;
	v240 = int32(-132)
	goto L62
L64:
	;
	v222 = v203 + v204
	if base.Ui32(int32(128)) < base.Ui32(v222) {
		goto L63
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v237 = F_wc_PRF_TLSv1(m, l1, v198, v201, v202, v197, v203, v9, v204, v215, v216)
	mBase = m.M
	v240 = v237
	goto L62
L67:
	;
	goto L68
L68:
	;
	base.MemoryCopy(m, v220, v197, v203)
	goto L70
L70:
	;
	if v204 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	base.MemoryCopy(m, v203+v220, v9, v204)
	goto L73
L72:
	;
	goto L73
L73:
	;
	v228 = int32(4)
	if v214 <= v228 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v232 = v228
	goto L76
L75:
	;
	v232 = v214
	goto L76
L76:
	;
	if v214 == int32(8) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v235 = v228
	goto L79
L78:
	;
	v235 = v232
	goto L79
L79:
	;
	v236 = F_wc_PRF(m, l1, v198, v201, v202, v220, v222, v235, v215, v216)
	mBase = m.M
	v240 = v236
	goto L62
L80:
	;
	v248 = v204 & int32(-4)
	if v248 != 0 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	v254 = v9
	v255 = v204
	goto L82
L82:
	;
	if v255 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	base.MemoryFill(m, v9, int32(0), v248)
	goto L85
L84:
	;
	goto L85
L85:
	;
	v254 = v248 + v9
	v255 = v204 & int32(3)
	goto L82
L86:
	;
	v262 = base.AtomicFence(m)
	v265 = v240
	goto L1
L87:
	;
	if v255 == int32(0) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	base.MemoryFill(m, v254, int32(0), v255)
	goto L86
}
func F_MakeTlsMasterSecret(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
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
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176, v176__h uint64
	_, _ = v176, v176__h
	var v178, v178__h uint64
	_, _ = v178, v178__h
	var v180, v180__h uint64
	_, _ = v180, v180__h
	var v184, v184__h uint64
	_, _ = v184, v184__h
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255, v255__h uint64
	_, _ = v255, v255__h
	var v259, v259__h uint64
	_, _ = v259, v259__h
	var v260 int32
	_ = v260
	var v263, v263__h uint64
	_, _ = v263, v263__h
	var v267, v267__h uint64
	_, _ = v267, v267__h
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	v6, v6__h = 0x0, 0x0
	v13 = m.G0
	v15 = v13 - int32(288)
	m.G0 = v15
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
	if v17&int32(64) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4))) = int32(48)
		v22, v22__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v15, int32(32), v22, v22__h)
		base.Simd_p_v128_store(m, v15, int32(16), v6, v6__h)
		v27 = int32(0)
		base.Simd_p_v128_store(m, v15, v27, v6, v6__h)
		v30 = v15 + int32(224)
		v34 = int32(-173)
		if l0 == v27 {
			v90 = v34
		} else {
			if v15 == int32(0) {
				v90 = v34
			} else {
				if v30 == int32(0) {
					v90 = v34
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
					if base.Ui32(v41) < base.Ui32(int32(48)) {
						v90 = v34
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
						v47 = F_wc_Md5GetHash(m, v44+int32(460), v15)
						mBase = m.M
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
						v53 = F_wc_ShaGetHash(m, v48+int32(360), v15+int32(16))
						mBase = m.M
						v54 = v47 | v53
						v55 = F_IsAtLeastTLSv1_2(m, l0)
						mBase = m.M
						if v55 == int32(0) {
							v83 = v54
							v84 = int32(36)
						} else {
							v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
							if base.Ui32(int32(5)) <= base.Ui32(v59) {
								if v59 != int32(8) {
									v72 = v54
									v73 = v59
									v74 = int32(36)
								} else {
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
									v68 = F_wc_Sha256GetHash(m, v65+int32(556), v15)
									mBase = m.M
									v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
									v72 = v68 | v54
									v73 = v70
									v74 = int32(32)
								}
							} else {
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
								v68 = F_wc_Sha256GetHash(m, v65+int32(556), v15)
								mBase = m.M
								v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
								v72 = v68 | v54
								v73 = v70
								v74 = int32(32)
							}
							if v73 != int32(5) {
								v83 = v72
								v84 = v74
							} else {
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
								v80 = F_wc_Sha384GetHash(m, v77+int32(672), v15)
								mBase = m.M
								v83 = v80 | v72
								v84 = int32(48)
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v84
						if v83 != 0 {
							v89 = int32(-320)
						} else {
							v89 = int32(0)
						}
						v90 = v89
					}
				}
			}
		}
		if v90 != 0 {
			v224 = v90
		} else {
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v95 = v93 + int32(165)
			v96 = int32(48)
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
			v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4)))
			v99 = int32(15919600)
			v100 = int32(22)
			v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
			v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			if v102 == int32(3) {
				v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
				if base.Ui32(int32(2)) < base.Ui32(v106) {
					v110 = int32(1)
				} else {
					v110 = int32(0)
				}
			} else {
				v110 = int32(0)
			}
			v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
			v115 = m.G0
			v117 = v115 - int32(128)
			m.G0 = v117
			if v110 != 0 {
				v119 = v100 + v101
				if base.Ui32(int32(128)) < base.Ui32(v119) {
					v137 = int32(-132)
				} else {
					base.MemoryCopy(m, v117, v99, v100)
					if v101 != 0 {
						base.MemoryCopy(m, v100+v117, v15, v101)
					} else {
					}
					v125 = int32(4)
					if v111 <= v125 {
						v129 = v125
					} else {
						v129 = v111
					}
					if v111 == int32(8) {
						v132 = v125
					} else {
						v132 = v129
					}
					v133 = F_wc_PRF(m, v95, v96, v97, v98, v117, v119, v132, v112, v113)
					mBase = m.M
					v137 = v133
				}
			} else {
				v134 = F_wc_PRF_TLSv1(m, v95, v96, v97, v98, v99, v100, v15, v101, v112, v113)
				mBase = m.M
				v137 = v134
			}
			m.G0 = v117 + int32(128)
			v141 = base.AtomicFence(m)
			if base.Ui32(int32(4)) <= base.Ui32(v101) {
				v145 = v101 & int32(-4)
				if v145 != 0 {
					base.MemoryFill(m, v15, int32(0), v145)
				} else {
				}
				v151 = v101 & int32(3)
				v152 = v15 + v145
			} else {
				v151 = v101
				v152 = v15
			}
			if v151 == int32(0) {
			} else {
				if v151 == int32(0) {
				} else {
					base.MemoryFill(m, v152, int32(0), v151)
				}
			}
			v159 = base.AtomicFence(m)
			v224 = v137
		}
	} else {
		v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 8, 4)))
		v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
		v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
		if v163 == int32(3) {
			v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			if base.Ui32(int32(2)) < base.Ui32(v167) {
				v171 = int32(1)
			} else {
				v171 = int32(0)
			}
		} else {
			v171 = int32(0)
		}
		v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
		v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
		v185 = int32(48)
		base.Simd_p_fx30(m, v160, v15)
		v192 = v160 + int32(165)
		v194 = int32(15919582)
		v195 = int32(13)
		v196 = int32(64)
		v198 = m.G0
		v200 = v198 - int32(128)
		m.G0 = v200
		if v171 != 0 {
			base.MemoryCopy(m, v200, v194, v195)
			base.MemoryCopy(m, v195+v200, v15, v196)
			v208 = int32(4)
			if v174 <= v208 {
				v212 = v208
			} else {
				v212 = v174
			}
			if v174 == int32(8) {
				v215 = v208
			} else {
				v215 = v212
			}
			v216 = F_wc_PRF(m, v192, v185, v162, v161, v200, int32(77), v215, v173, v172)
			mBase = m.M
			v220 = v216
		} else {
			v217 = F_wc_PRF_TLSv1(m, v192, v185, v162, v161, v194, v195, v15, v196, v173, v172)
			mBase = m.M
			v220 = v217
		}
		m.G0 = v200 + int32(128)
		v224 = v220
	}
	if v224 == int32(0) {
		v235 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
		v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
		v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
		base.MemoryFill(m, v15, int32(0), int32(224))
		v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
		if v242 == int32(3) {
			v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			if base.Ui32(int32(2)) < base.Ui32(v246) {
				v250 = int32(1)
			} else {
				v250 = int32(0)
			}
		} else {
			v250 = int32(0)
		}
		v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
		v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
		v260 = int32(224)
		base.Simd_p_fx28(m, v241, v15)
		v273 = (v235 + (v236 + v237)) << (uint(int32(1)) % 32)
		v275 = v241 + int32(165)
		v276 = int32(48)
		v277 = int32(15919568)
		v278 = int32(13)
		v280 = v15 + v260
		v281 = int32(64)
		v283 = m.G0
		v285 = v283 - int32(128)
		m.G0 = v285
		if v250 != 0 {
			base.MemoryCopy(m, v285, v277, v278)
			base.MemoryCopy(m, v278+v285, v280, v281)
			v293 = int32(4)
			if v253 <= v293 {
				v297 = v293
			} else {
				v297 = v253
			}
			if v253 == int32(8) {
				v300 = v293
			} else {
				v300 = v297
			}
			v301 = F_wc_PRF(m, v15, v273, v275, v276, v285, int32(77), v300, v252, v251)
			mBase = m.M
			v305 = v301
		} else {
			v302 = F_wc_PRF_TLSv1(m, v15, v273, v275, v276, v277, v278, v280, v281, v252, v251)
			mBase = m.M
			v305 = v302
		}
		m.G0 = v285 + int32(128)
		if v305 == int32(0) {
			v317 = l0 + int32(516)
			v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
			if v318 == int32(0) {
				v328 = v317
			} else {
				v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
				if v321 != int32(1) {
					v328 = v317
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4))) = int32(2)
					v328 = v318 + int32(56)
				}
			}
			v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
			if v329 == int32(2) {
				v352 = int32(1)
				v353 = int32(0)
			} else {
				v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
				if v335 != 0 {
					base.MemoryCopy(m, v328, v15, v335)
				} else {
				}
				if v335 != 0 {
					base.MemoryCopy(m, v328-int32(-64), v15+v335, v335)
				} else {
				}
				v352 = int32(1)
				v353 = v335 + v335
			}
			v354 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
			if v352 != 0 {
				if v354 != 0 {
					base.MemoryCopy(m, v328+int32(128), v15+v353, v354)
				} else {
				}
				v360 = v353 + v354
			} else {
				v360 = v353
			}
			if v354 != 0 {
				base.MemoryCopy(m, v328+int32(160), v15+v360, v354)
			} else {
			}
			v367 = v360 + v354
			v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
			if v352 != 0 {
				if v369 != 0 {
					base.MemoryCopy(m, v328+int32(192), v15+v367, v369)
				} else {
				}
				v375 = v367 + v369
			} else {
				v375 = v367
			}
			if v369 == int32(0) {
			} else {
				base.MemoryCopy(m, v328+int32(208), v15+v375, v369)
			}
			v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
			if v384 == int32(2) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 224, 8))) = int64(0)
			} else {
			}
			v390 = int32(0)
		} else {
			v390 = v305
		}
		v391 = base.AtomicFence(m)
		base.MemoryFill(m, v15, int32(0), int32(224))
		v395 = base.AtomicFence(m)
		v396 = v390
	} else {
		v396 = v224
	}
	m.G0 = v15 + int32(288)
	return v396
}
func F_TlsSessionCacheGetAndRdLock(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v177 int32
	_ = v177
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v20 = F_wc_Md5Hash(m, l0, int32(32), v15)
	mBase = m.M
	if v20 != 0 {
		v177 = v20
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v177
L2:
	;
	m.G0 = v15 - int32(-64)
	goto L1
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v27 = int32(8)
	v33 = base.I32_rem_u_s(int32(base.Ui32((v21^base.I32_rotr(v21, int32(16)))&int32(-16711936))>>(uint(v27)%32))^base.I32_rotr(v21, v27), int32(11))
	goto L5
L4:
	;
	if v35 != 0 {
		v177 = int32(-313)
		goto L2
	} else {
		goto L8
	}
L5:
	;
	v35 = F_wc_LockMutex(m, int32(18970800))
	mBase = m.M
	goto L4
L8:
	;
	v45 = v33 * int32(656)
	v46 = int32(18970832) + v45
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v47) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v50 = int32(-1)
	goto L11
L10:
	;
	v50 = int32(0)
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v50
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v59 = v52&int32(3) | v47&(v55^int32(-1))
	if int32(0) < v59 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v177 = int32(0)
	goto L2
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v33
	goto L12
L14:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if base.Ui32(v63-int32(4)) < base.Ui32(int32(-3)) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v143 != 0 {
		goto L13
	} else {
		goto L30
	}
L17:
	;
	v70 = int32(2)
	goto L19
L18:
	;
	v70 = v63 - int32(1)
	goto L19
L19:
	;
	v84 = v70
	v86 = v59 + int32(1)
	goto L20
L20:
	;
	v93 = v45 + int32(18970840) + v84*int32(216)
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 100, 1))))
	if v94 != int32(32) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L16
L22:
	;
	if v84 <= int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 56, 1))))
	if v97 != l3 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 68, 8)))
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(84))), 0, 8)))
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 8)))
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 76, 8)))
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(92))), 0, 8)))
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 8)))
	if v99^v100|(v104^v105)|(v108^v109|(v113^v114)) != int64(0) {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v93
	goto L13
L26:
	;
	v126 = int32(2)
	goto L28
L27:
	;
	v126 = v84 - int32(1)
	goto L28
L28:
	;
	v127 = int32(1)
	v128 = v86 - v127
	if v127 < v128 {
		v84 = v126
		v86 = v128
		goto L20
	} else {
		goto L29
	}
L29:
	;
	goto L21
L30:
	;
	v145 = F_wc_UnLockMutex(m, int32(18970800))
	mBase = m.M
	goto L12
}
func F_TlsSessionCacheUnlockRow(m *base.Module, l0 int32) {
	var v5 int32
	_ = v5
	v5 = F___pthread_mutex_unlock(m, int32(18970800))
	return
}
