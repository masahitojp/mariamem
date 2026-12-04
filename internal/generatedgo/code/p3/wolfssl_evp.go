package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EVP_CIPHER_CTX_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	v3 = F_wolfSSL_Malloc(m, int32(524))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			v9 = int32(0)
			base.MemoryFill(m, v3+int32(4), v9, int32(520))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = v9
			v14 = int32(65281)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 12, 2))) = uint16(v14)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_EVP_CIPHER_CTX_reset(m *base.Module, l0 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = F_wolfSSL_EVP_CIPHER_CTX_cleanup(m, l0)
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			return int32(1)
		}
	}
}
func F_wolfSSL_EVP_CIPHER_iv_length(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	v3 = int32(16)
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15929441, 0, 1))))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v8 == int32(0) {
		v31 = v7
		v32 = v8
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v429
L2:
	;
	if v32-v31 == int32(0) {
		v429 = v3
		goto L1
	} else {
		goto L10
	}
L3:
	;
	goto L2
L4:
	;
	if v7 != v8 {
		v31 = v7
		v32 = v8
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v16 = l0 + int32(1)
	v17 = int32(15929442)
	goto L6
L6:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if v21 == int32(0) {
		v31 = v20
		v32 = v21
		goto L3
	} else {
		goto L8
	}
L7:
	;
	v31 = v20
	v32 = v21
	goto L3
L8:
	;
	v24 = int32(1)
	if v20 == v21 {
		v16 = v16 + v24
		v17 = v17 + v24
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15929453, 0, 1))))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v40 == int32(0) {
		v63 = v39
		v64 = v40
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v64-v63 == int32(0) {
		v429 = v3
		goto L1
	} else {
		goto L19
	}
L12:
	;
	goto L11
L13:
	;
	if v39 != v40 {
		v63 = v39
		v64 = v40
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v48 = l0 + int32(1)
	v49 = int32(15929454)
	goto L15
L15:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	if v53 == int32(0) {
		v63 = v52
		v64 = v53
		goto L12
	} else {
		goto L17
	}
L16:
	;
	v63 = v52
	v64 = v53
	goto L12
L17:
	;
	v56 = int32(1)
	if v52 == v53 {
		v48 = v48 + v56
		v49 = v49 + v56
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15929465, 0, 1))))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v72 == int32(0) {
		v95 = v71
		v96 = v72
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v96-v95 == int32(0) {
		v429 = v3
		goto L1
	} else {
		goto L28
	}
L21:
	;
	goto L20
L22:
	;
	if v71 != v72 {
		v95 = v71
		v96 = v72
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v80 = l0 + int32(1)
	v81 = int32(15929466)
	goto L24
L24:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v85 == int32(0) {
		v95 = v84
		v96 = v85
		goto L21
	} else {
		goto L26
	}
L25:
	;
	v95 = v84
	v96 = v85
	goto L21
L26:
	;
	v88 = int32(1)
	if v84 == v85 {
		v80 = v80 + v88
		v81 = v81 + v88
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15921893, 0, 1))))
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v104 == int32(0) {
		v127 = v103
		v128 = v104
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v128-v127 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L30:
	;
	goto L29
L31:
	;
	if v103 != v104 {
		v127 = v103
		v128 = v104
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v112 = l0 + int32(1)
	v113 = int32(15921894)
	goto L33
L33:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	if v117 == int32(0) {
		v127 = v116
		v128 = v117
		goto L30
	} else {
		goto L35
	}
L34:
	;
	v127 = v116
	v128 = v117
	goto L30
L35:
	;
	v120 = int32(1)
	if v116 == v117 {
		v112 = v112 + v120
		v113 = v113 + v120
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	return int32(12)
L38:
	;
	goto L39
L39:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15921905, 0, 1))))
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v138 == int32(0) {
		v161 = v137
		v162 = v138
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v162-v161 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L41:
	;
	goto L40
L42:
	;
	if v137 != v138 {
		v161 = v137
		v162 = v138
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v146 = l0 + int32(1)
	v147 = int32(15921906)
	goto L44
L44:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	if v151 == int32(0) {
		v161 = v150
		v162 = v151
		goto L41
	} else {
		goto L46
	}
L45:
	;
	v161 = v150
	v162 = v151
	goto L41
L46:
	;
	v154 = int32(1)
	if v150 == v151 {
		v146 = v146 + v154
		v147 = v147 + v154
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	return int32(12)
L49:
	;
	goto L50
L50:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15921917, 0, 1))))
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v172 == int32(0) {
		v195 = v171
		v196 = v172
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if v196-v195 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L52:
	;
	goto L51
L53:
	;
	if v171 != v172 {
		v195 = v171
		v196 = v172
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v180 = l0 + int32(1)
	v181 = int32(15921918)
	goto L55
L55:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	if v185 == int32(0) {
		v195 = v184
		v196 = v185
		goto L52
	} else {
		goto L57
	}
L56:
	;
	v195 = v184
	v196 = v185
	goto L52
L57:
	;
	v188 = int32(1)
	if v184 == v185 {
		v180 = v180 + v188
		v181 = v181 + v188
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	return int32(12)
L60:
	;
	goto L61
L61:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15921929, 0, 1))))
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v206 == int32(0) {
		v229 = v205
		v230 = v206
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v230-v229 == int32(0) {
		v429 = v3
		goto L1
	} else {
		goto L70
	}
L63:
	;
	goto L62
L64:
	;
	if v205 != v206 {
		v229 = v205
		v230 = v206
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v214 = l0 + int32(1)
	v215 = int32(15921930)
	goto L66
L66:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	if v219 == int32(0) {
		v229 = v218
		v230 = v219
		goto L63
	} else {
		goto L68
	}
L67:
	;
	v229 = v218
	v230 = v219
	goto L63
L68:
	;
	v222 = int32(1)
	if v218 == v219 {
		v214 = v214 + v222
		v215 = v215 + v222
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15921941, 0, 1))))
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v238 == int32(0) {
		v261 = v237
		v262 = v238
		goto L72
	} else {
		goto L73
	}
L71:
	;
	if v262-v261 == int32(0) {
		v429 = v3
		goto L1
	} else {
		goto L79
	}
L72:
	;
	goto L71
L73:
	;
	if v237 != v238 {
		v261 = v237
		v262 = v238
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v246 = l0 + int32(1)
	v247 = int32(15921942)
	goto L75
L75:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))))
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))))
	if v251 == int32(0) {
		v261 = v250
		v262 = v251
		goto L72
	} else {
		goto L77
	}
L76:
	;
	v261 = v250
	v262 = v251
	goto L72
L77:
	;
	v254 = int32(1)
	if v250 == v251 {
		v246 = v246 + v254
		v247 = v247 + v254
		goto L75
	} else {
		goto L78
	}
L78:
	;
	goto L76
L79:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15921953, 0, 1))))
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v270 == int32(0) {
		v293 = v269
		v294 = v270
		goto L81
	} else {
		goto L82
	}
L80:
	;
	if v294-v293 == int32(0) {
		v429 = v3
		goto L1
	} else {
		goto L88
	}
L81:
	;
	goto L80
L82:
	;
	if v269 != v270 {
		v293 = v269
		v294 = v270
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v278 = l0 + int32(1)
	v279 = int32(15921954)
	goto L84
L84:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 1))))
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	if v283 == int32(0) {
		v293 = v282
		v294 = v283
		goto L81
	} else {
		goto L86
	}
L85:
	;
	v293 = v282
	v294 = v283
	goto L81
L86:
	;
	v286 = int32(1)
	if v282 == v283 {
		v278 = v278 + v286
		v279 = v279 + v286
		goto L84
	} else {
		goto L87
	}
L87:
	;
	goto L85
L88:
	;
	v298 = int32(8)
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15929477, 0, 1))))
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v303 == int32(0) {
		v326 = v302
		v327 = v303
		goto L90
	} else {
		goto L91
	}
L89:
	;
	if v327-v326 == int32(0) {
		v429 = v298
		goto L1
	} else {
		goto L97
	}
L90:
	;
	goto L89
L91:
	;
	if v302 != v303 {
		v326 = v302
		v327 = v303
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v311 = l0 + int32(1)
	v312 = int32(15929478)
	goto L93
L93:
	;
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 1))))
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))))
	if v316 == int32(0) {
		v326 = v315
		v327 = v316
		goto L90
	} else {
		goto L95
	}
L94:
	;
	v326 = v315
	v327 = v316
	goto L90
L95:
	;
	v319 = int32(1)
	if v315 == v316 {
		v311 = v311 + v319
		v312 = v312 + v319
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15929485, 0, 1))))
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v335 == int32(0) {
		v358 = v334
		v359 = v335
		goto L99
	} else {
		goto L100
	}
L98:
	;
	if v359-v358 == int32(0) {
		v429 = v298
		goto L1
	} else {
		goto L106
	}
L99:
	;
	goto L98
L100:
	;
	if v334 != v335 {
		v358 = v334
		v359 = v335
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v343 = l0 + int32(1)
	v344 = int32(15929486)
	goto L102
L102:
	;
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))))
	if v348 == int32(0) {
		v358 = v347
		v359 = v348
		goto L99
	} else {
		goto L104
	}
L103:
	;
	v358 = v347
	v359 = v348
	goto L99
L104:
	;
	v351 = int32(1)
	if v347 == v348 {
		v343 = v343 + v351
		v344 = v344 + v351
		goto L102
	} else {
		goto L105
	}
L105:
	;
	goto L103
L106:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15922016, 0, 1))))
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v368 == int32(0) {
		v391 = v367
		v392 = v368
		goto L108
	} else {
		goto L109
	}
L107:
	;
	if v392-v391 == int32(0) {
		v429 = int32(12)
		goto L1
	} else {
		goto L115
	}
L108:
	;
	goto L107
L109:
	;
	if v367 != v368 {
		v391 = v367
		v392 = v368
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v376 = l0 + int32(1)
	v377 = int32(15922017)
	goto L111
L111:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 1))))
	if v381 == int32(0) {
		v391 = v380
		v392 = v381
		goto L108
	} else {
		goto L113
	}
L112:
	;
	v391 = v380
	v392 = v381
	goto L108
L113:
	;
	v384 = int32(1)
	if v380 == v381 {
		v376 = v376 + v384
		v377 = v377 + v384
		goto L111
	} else {
		goto L114
	}
L114:
	;
	goto L112
L115:
	;
	v396 = int32(0)
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15922034, 0, 1))))
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v402 == v396 {
		v425 = v401
		v426 = v402
		goto L117
	} else {
		goto L118
	}
L116:
	;
	if v426-v425 != 0 {
		goto L124
	} else {
		goto L125
	}
L117:
	;
	goto L116
L118:
	;
	if v401 != v402 {
		v425 = v401
		v426 = v402
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v410 = l0 + int32(1)
	v411 = int32(15922035)
	goto L120
L120:
	;
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 1))))
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 1))))
	if v415 == int32(0) {
		v425 = v414
		v426 = v415
		goto L117
	} else {
		goto L122
	}
L121:
	;
	v425 = v414
	v426 = v415
	goto L117
L122:
	;
	v418 = int32(1)
	if v414 == v415 {
		v410 = v410 + v418
		v411 = v411 + v418
		goto L120
	} else {
		goto L123
	}
L123:
	;
	goto L121
L124:
	;
	v428 = v396
	goto L126
L125:
	;
	v428 = int32(16)
	goto L126
L126:
	;
	v429 = v428
	goto L1
}
func F_wolfSSL_EVP_CIPHER_type_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v4 = l0 - int32(1)
	if base.Ui32(v4) <= base.Ui32(int32(38)) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4<<(uint(int32(2))%32)+int32(18535744))), 0, 4)))
		v12 = v11
	} else {
		v12 = int32(0)
	}
	return v12
}
func F_wolfSSL_EVP_CipherInit_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F_wolfSSL_EVP_CipherInit(m, l0, l1, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_wolfSSL_EVP_DecryptInit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F_wolfSSL_EVP_CipherInit(m, l0, l1, l2, l3, int32(0))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wolfSSL_EVP_DigestFinal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	v4 = int32(0)
	if l0 == v4 {
		v24 = v4
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
		if v11 != 0 {
			v24 = int32(8796631)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
			v15 = v13 - int32(3)
			if base.Ui32(int32(14)) < base.Ui32(v15) {
				v24 = int32(0)
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15<<(uint(int32(2))%32)+int32(18536424))), 0, 4)))
				v24 = v22
			}
		}
	}
	v25 = int32(0)
	if v24 == v25 {
		v107 = v25
	} else {
		v32 = F_strcmp(m, v24, int32(8813334))
		mBase = m.M
		if v32 == int32(0) {
			v105 = int32(18526736)
			v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
			v107 = v106
		} else {
			v38 = F_strcmp(m, v24, int32(8819077))
			mBase = m.M
			if v38 == int32(0) {
				v105 = int32(18526748)
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
				v107 = v106
			} else {
				v44 = F_strcmp(m, v24, int32(8800273))
				mBase = m.M
				if v44 == int32(0) {
					v105 = int32(18526760)
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
					v107 = v106
				} else {
					v50 = F_strcmp(m, v24, int32(8814951))
					mBase = m.M
					if v50 == int32(0) {
						v105 = int32(18526772)
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
						v107 = v106
					} else {
						v56 = F_strcmp(m, v24, int32(8812339))
						mBase = m.M
						if v56 == int32(0) {
							v105 = int32(18526784)
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
							v107 = v106
						} else {
							v62 = F_strcmp(m, v24, int32(8814540))
							mBase = m.M
							if v62 == int32(0) {
								v105 = int32(18526796)
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
								v107 = v106
							} else {
								v68 = F_strcmp(m, v24, int32(8817854))
								mBase = m.M
								if v68 == int32(0) {
									v105 = int32(18526808)
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
									v107 = v106
								} else {
									v74 = F_strcmp(m, v24, int32(8814979))
									mBase = m.M
									if v74 == int32(0) {
										v105 = int32(18526820)
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
										v107 = v106
									} else {
										v80 = F_strcmp(m, v24, int32(8812438))
										mBase = m.M
										if v80 == int32(0) {
											v105 = int32(18526832)
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
											v107 = v106
										} else {
											v86 = F_strcmp(m, v24, int32(8814970))
											mBase = m.M
											if v86 == int32(0) {
												v105 = int32(18526844)
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
												v107 = v106
											} else {
												v92 = F_strcmp(m, v24, int32(8812429))
												mBase = m.M
												if v92 == int32(0) {
													v105 = int32(18526856)
													v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
													v107 = v106
												} else {
													v98 = F_strcmp(m, v24, int32(8814559))
													mBase = m.M
													if v98 == int32(0) {
														v105 = int32(18526868)
														v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
														v107 = v106
													} else {
														v102 = F_strcmp(m, v24, int32(8817875))
														mBase = m.M
														if v102 != 0 {
															v107 = v25
														} else {
															v105 = int32(18526880)
															v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
															v107 = v106
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	if base.B2i32(base.Ui32(int32(18)) <= base.Ui32(v107))&base.B2i32(v107 != int32(20)) != 0 {
		v182 = v4
	} else {
		switch v107 - int32(3) {
		case 0:
			v116 = F_wc_Md5Final(m, l0, l1)
			mBase = m.M
			v117 = int32(0)
			v118 = base.B2i32(v116 == v117)
			if l2 == v117 {
				v179 = v118
				v181 = v179
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(16)
				v181 = v118
			}
		case 1:
			v123 = F_wc_ShaFinal(m, l0, l1)
			mBase = m.M
			v124 = int32(0)
			v125 = base.B2i32(v123 == v124)
			if l2 == v124 {
				v179 = v125
				v181 = v179
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(20)
				v181 = v125
			}
		case 2:
			v130 = F_wc_Sha224Final(m, l0, l1)
			mBase = m.M
			F_wc_Sha224Free(m, l0)
			mBase = m.M
			v132 = int32(0)
			v133 = base.B2i32(v130 == v132)
			if l2 == v132 {
				v179 = v133
				v181 = v179
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(28)
				v181 = v133
			}
		case 3:
			v138 = F_wc_Sha256Final(m, l0, l1)
			mBase = m.M
			F_wc_Sha224Free(m, l0)
			mBase = m.M
			v140 = int32(0)
			v141 = base.B2i32(v138 == v140)
			if l2 == v140 {
				v179 = v141
				v181 = v179
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(32)
				v181 = v141
			}
		case 4:
			v146 = F_wc_Sha384Final(m, l0, l1)
			mBase = m.M
			F_wc_Sha512Free(m, l0)
			mBase = m.M
			v148 = int32(0)
			v149 = base.B2i32(v146 == v148)
			if l2 == v148 {
				v179 = v149
				v181 = v179
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(48)
				v181 = v149
			}
		case 5:
			v154 = F_wc_Sha512Final(m, l0, l1)
			mBase = m.M
			F_wc_Sha512Free(m, l0)
			mBase = m.M
			v156 = int32(0)
			v157 = base.B2i32(v154 == v156)
			if l2 == v156 {
				v179 = v157
				v181 = v179
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(64)
				v181 = v157
			}
		default:
			v179 = int32(0)
			v181 = v179
		case 11, 12, 15, 16, 17:
			v179 = int32(-174)
			v181 = v179
		case 13:
			v162 = F_wc_Sha512_224Final(m, l0, l1)
			mBase = m.M
			F_wc_Sha512_224Free(m, l0)
			mBase = m.M
			v164 = int32(0)
			v165 = base.B2i32(v162 == v164)
			if l2 == v164 {
				v179 = v165
				v181 = v179
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(28)
				v181 = v165
			}
		case 14:
			v170 = F_wc_Sha512_256Final(m, l0, l1)
			mBase = m.M
			F_wc_Sha512_224Free(m, l0)
			mBase = m.M
			v172 = int32(0)
			v173 = base.B2i32(v170 == v172)
			if l2 == v172 {
				v179 = v173
				v181 = v179
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(32)
				v181 = v173
			}
		}
		v182 = v181
	}
	return v182
}
func F_wolfSSL_EVP_DigestSignFinal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v550 int32
	_ = v550
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v622 int32
	_ = v622
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v661, v661__h uint64
	_, _ = v661, v661__h
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(368)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4))) = l1
	if l0 == v4 {
		v676 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(368)
	return v676
L2:
	;
	if l2 == int32(0) {
		v676 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v188 = F_wolfssl_evp_digest_pk_final(m, l0, v10+int32(16), v10+int32(12))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L81
	} else {
		goto L82
	}
L5:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
	v22 = (v18 - int32(3)) & int32(255)
	if base.Ui32(v22) <= base.Ui32(int32(5)) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if v34 == int32(16) {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(15930312))), 0, 1))))
	v28 = v27
	goto L10
L9:
	;
	v28 = v4
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v28
	if l1 != 0 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v28
	v676 = int32(1)
	goto L1
L12:
	;
	if l1 != 0 {
		goto L4
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	if l1 != 0 {
		goto L4
	} else {
		goto L79
	}
L15:
	;
	v37 = int32(0)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 4)))
	if v38 == v37 {
		v161 = v37
		goto L16
	} else {
		goto L17
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v161
	v676 = int32(1)
	goto L1
L17:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 1))))
	if v41&int32(1) == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	if v38 != 0 {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	goto L20
L20:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
	if v155 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L21:
	;
	if v152 != int32(1) {
		v161 = v37
		goto L16
	} else {
		goto L74
	}
L22:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v51 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L23:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
	if v48 != 0 {
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v152 = int32(-1)
	goto L21
L26:
	;
	goto L25
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16488, 4))) = int32(0)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	if v79 != 0 {
		goto L36
	} else {
		goto L37
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16488, 4))) = int32(0)
	v152 = int32(-1)
	goto L21
L29:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	if v61 == int32(0) {
		goto L27
	} else {
		goto L33
	}
L30:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	if v54 == int32(0) {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v57 = F_sp_copy(m, v54, v48)
	mBase = m.M
	if v57 == int32(0) {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L28
L33:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	if v64 == int32(0) {
		goto L28
	} else {
		goto L34
	}
L34:
	;
	v69 = F_sp_copy(m, v64, v48+int32(2060))
	mBase = m.M
	if v69 == int32(0) {
		goto L27
	} else {
		goto L35
	}
L35:
	;
	goto L28
L36:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if v80 != 0 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	goto L38
L38:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	if v90 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16488, 4))) = int32(1)
	goto L38
L40:
	;
	v83 = F_sp_copy(m, v80, v48+int32(4120))
	mBase = m.M
	if v83 == int32(0) {
		goto L39
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v152 = int32(-1)
	goto L21
L43:
	;
	goto L42
L44:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
	if v101 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L45:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	if v93 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v96 = F_sp_copy(m, v93, v48+int32(6180))
	mBase = m.M
	if v96 == int32(0) {
		goto L44
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v152 = int32(-1)
	goto L21
L49:
	;
	goto L48
L50:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	if v112 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L51:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	if v104 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v107 = F_sp_copy(m, v104, v48+int32(8240))
	mBase = m.M
	if v107 == int32(0) {
		goto L50
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v152 = int32(-1)
	goto L21
L55:
	;
	goto L54
L56:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4)))
	if v123 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L57:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4)))
	if v115 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v118 = F_sp_copy(m, v115, v48+int32(10300))
	mBase = m.M
	if v118 == int32(0) {
		goto L56
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v152 = int32(-1)
	goto L21
L61:
	;
	goto L60
L62:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4)))
	if v134 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L63:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4)))
	if v126 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v129 = F_sp_copy(m, v126, v48+int32(12360))
	mBase = m.M
	if v129 == int32(0) {
		goto L62
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v152 = int32(-1)
	goto L21
L67:
	;
	goto L66
L68:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 1))))
	v146 = int32(1)
	v147 = v145 | v146
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 1))) = uint8(v147)
	v152 = v146
	goto L21
L69:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	if v137 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v140 = F_sp_copy(m, v137, v48+int32(14420))
	mBase = m.M
	if v140 == int32(0) {
		goto L68
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v152 = int32(-1)
	goto L21
L73:
	;
	goto L72
L74:
	;
	goto L20
L75:
	;
	v161 = v160
	goto L16
L76:
	;
	v160 = int32(-173)
	goto L75
L77:
	;
	goto L78
L78:
	;
	v159 = F_sp_unsigned_bin_size(m, v155)
	mBase = m.M
	v160 = v159
	goto L75
L79:
	;
	if v34 != int32(18) {
		goto L4
	} else {
		goto L80
	}
L80:
	;
	v166 = int32(1)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 28, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171*int32(52)+int32(18537440))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176<<(uint(v166)%32) + int32(8)
	v676 = v166
	goto L1
L81:
	;
	return int32(0)
L82:
	;
	if v188 <= int32(0) {
		v676 = v4
		goto L1
	} else {
		goto L83
	}
L83:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	if v194 != 0 {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	v660 = base.AtomicFence(m)
	v661, v661__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v10, int32(64), v661, v661__h)
	base.Simd_p_v128_store(m, v10, int32(48), v661, v661__h)
	base.Simd_p_v128_store(m, v10, int32(32), v661, v661__h)
	base.Simd_p_v128_store(m, v10, int32(16), v661, v661__h)
	v673 = base.AtomicFence(m)
	v676 = v657
	goto L1
L85:
	;
	v657 = int32(1)
	goto L84
L86:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if base.Ui32(v196) < base.Ui32(v195) {
		goto L89
	} else {
		goto L90
	}
L87:
	;
	goto L88
L88:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	switch v207 - int32(16) {
	case 0:
		goto L94
	default:
		v657 = v4
		goto L84
	case 2:
		goto L93
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v196
	v199 = v196
	goto L91
L90:
	;
	v199 = v195
	goto L91
L91:
	;
	if v199 == int32(0) {
		goto L85
	} else {
		goto L92
	}
L92:
	;
	base.MemoryCopy(m, l1, v10+int32(16), v199)
	goto L85
L93:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 28, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4))) = int32(257)
	if v326 == int32(0) {
		v657 = v4
		goto L84
	} else {
		goto L116
	}
L94:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = v210
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	v214 = v212 - int32(3)
	if base.Ui32(int32(14)) < base.Ui32(v214) {
		v657 = v4
		goto L84
	} else {
		goto L95
	}
L95:
	;
	if int32(base.Ui32(int32(26559))>>(uint(v214)%32))&int32(1) == int32(0) {
		v657 = v4
		goto L84
	} else {
		goto L96
	}
L96:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214<<(uint(int32(2))%32)+int32(18535900))), 0, 4)))
	v228 = int32(0)
	if v227 == v228 {
		v310 = v228
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v310 < int32(0) {
		v657 = v4
		goto L84
	} else {
		goto L114
	}
L98:
	;
	goto L97
L99:
	;
	v235 = F_strcmp(m, v227, int32(8813334))
	mBase = m.M
	if v235 == int32(0) {
		v308 = int32(18526736)
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 4, 4)))
	v310 = v309
	goto L98
L101:
	;
	v241 = F_strcmp(m, v227, int32(8819077))
	mBase = m.M
	if v241 == int32(0) {
		v308 = int32(18526748)
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v247 = F_strcmp(m, v227, int32(8800273))
	mBase = m.M
	if v247 == int32(0) {
		v308 = int32(18526760)
		goto L100
	} else {
		goto L103
	}
L103:
	;
	v253 = F_strcmp(m, v227, int32(8814951))
	mBase = m.M
	if v253 == int32(0) {
		v308 = int32(18526772)
		goto L100
	} else {
		goto L104
	}
L104:
	;
	v259 = F_strcmp(m, v227, int32(8812339))
	mBase = m.M
	if v259 == int32(0) {
		v308 = int32(18526784)
		goto L100
	} else {
		goto L105
	}
L105:
	;
	v265 = F_strcmp(m, v227, int32(8814540))
	mBase = m.M
	if v265 == int32(0) {
		v308 = int32(18526796)
		goto L100
	} else {
		goto L106
	}
L106:
	;
	v271 = F_strcmp(m, v227, int32(8817854))
	mBase = m.M
	if v271 == int32(0) {
		v308 = int32(18526808)
		goto L100
	} else {
		goto L107
	}
L107:
	;
	v277 = F_strcmp(m, v227, int32(8814979))
	mBase = m.M
	if v277 == int32(0) {
		v308 = int32(18526820)
		goto L100
	} else {
		goto L108
	}
L108:
	;
	v283 = F_strcmp(m, v227, int32(8812438))
	mBase = m.M
	if v283 == int32(0) {
		v308 = int32(18526832)
		goto L100
	} else {
		goto L109
	}
L109:
	;
	v289 = F_strcmp(m, v227, int32(8814970))
	mBase = m.M
	if v289 == int32(0) {
		v308 = int32(18526844)
		goto L100
	} else {
		goto L110
	}
L110:
	;
	v295 = F_strcmp(m, v227, int32(8812429))
	mBase = m.M
	if v295 == int32(0) {
		v308 = int32(18526856)
		goto L100
	} else {
		goto L111
	}
L111:
	;
	v301 = F_strcmp(m, v227, int32(8814559))
	mBase = m.M
	if v301 == int32(0) {
		v308 = int32(18526868)
		goto L100
	} else {
		goto L112
	}
L112:
	;
	v305 = F_strcmp(m, v227, int32(8817875))
	mBase = m.M
	if v305 != 0 {
		v310 = v228
		goto L98
	} else {
		goto L113
	}
L113:
	;
	v308 = int32(18526880)
	goto L100
L114:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 24, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 12, 4)))
	v322 = F_wolfSSL_RSA_sign_mgf(m, v310, v10+int32(16), v315, l1, v10+int32(96), v318, int32(1), v320, v310, int32(-1))
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L81
	} else {
		goto L115
	}
L115:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v324
	v657 = v322
	goto L84
L116:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 12, 4)))
	if v332 == int32(0) {
		v657 = v4
		goto L84
	} else {
		goto L117
	}
L117:
	;
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 24, 1))))
	if v335&int32(1) == int32(0) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v340 = int32(0)
	v346 = int32(-1)
	if v326 == v340 {
		v450 = v346
		goto L122
	} else {
		goto L123
	}
L119:
	;
	goto L120
L120:
	;
	v460 = F_wolfSSL_ECDSA_sign(m, v10, v10+int32(16), v327, v10+int32(96), v10+int32(92), v326)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L81
	} else {
		goto L158
	}
L121:
	;
	if v450 != int32(1) {
		v657 = v4
		goto L84
	} else {
		goto L157
	}
L122:
	;
	goto L121
L123:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 12, 4)))
	if v349 == int32(0) {
		v450 = v346
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
	if v352 == int32(0) {
		v450 = v346
		goto L122
	} else {
		goto L125
	}
L125:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4)))
	if v355 < int32(0) {
		v439 = v346
		v440 = v340
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 24, 1))))
	v444 = v441&int32(254) | v440
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 24, 1))) = uint8(v444)
	v450 = v439
	goto L122
L127:
	;
	v358 = F_wc_ecc_is_valid_idx(m, v355)
	mBase = m.M
	if v358 == int32(0) {
		v439 = v346
		v440 = v340
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 4, 4))) = v362
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 16, 4))) = v364*int32(52) + int32(18537440)
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 4, 4)))
	if v370 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 12, 4)))
	if v371 == int32(0) {
		v439 = v346
		v440 = v340
		goto L126
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 8, 4)))
	if v414 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L132:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4)))
	if v374 != 0 {
		goto L135
	} else {
		goto L136
	}
L133:
	;
	v403 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 16, 1))) = uint8(v403)
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 4, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 12, 4)))
	v409 = F_wc_ecc_copy_point(m, v406, v349+int32(24))
	mBase = m.M
	if v409 != 0 {
		v439 = v346
		v440 = v340
		goto L126
	} else {
		goto L148
	}
L134:
	;
	v400 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 16, 1))) = uint8(v400)
	v439 = v346
	v440 = v340
	goto L126
L135:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 4, 4)))
	if v375 == int32(0) {
		goto L134
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 4, 4)))
	if v380 != 0 {
		goto L140
	} else {
		goto L141
	}
L138:
	;
	v378 = F_sp_copy(m, v375, v371)
	mBase = m.M
	if v378 != 0 {
		goto L134
	} else {
		goto L139
	}
L139:
	;
	goto L137
L140:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 4, 4)))
	if v381 == int32(0) {
		goto L134
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 8, 4)))
	if v388 == int32(0) {
		goto L133
	} else {
		goto L145
	}
L143:
	;
	v386 = F_sp_copy(m, v381, v371+int32(2060))
	mBase = m.M
	if v386 != 0 {
		goto L134
	} else {
		goto L144
	}
L144:
	;
	goto L142
L145:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 4, 4)))
	if v391 == int32(0) {
		goto L134
	} else {
		goto L146
	}
L146:
	;
	v396 = F_sp_copy(m, v391, v371+int32(4120))
	mBase = m.M
	if v396 == int32(0) {
		goto L133
	} else {
		goto L147
	}
L147:
	;
	goto L134
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4))) = int32(1)
	goto L131
L149:
	;
	v434 = int32(1)
	v439 = v434
	v440 = v434
	goto L126
L150:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 4, 4)))
	if v417 == int32(0) {
		v439 = v346
		v440 = v340
		goto L126
	} else {
		goto L151
	}
L151:
	;
	v421 = v349 + int32(6208)
	v422 = F_sp_copy(m, v417, v421)
	mBase = m.M
	if v422 != 0 {
		v439 = v346
		v440 = v340
		goto L126
	} else {
		goto L152
	}
L152:
	;
	v423 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 2))))
	if v423 == int32(0) {
		goto L149
	} else {
		goto L153
	}
L153:
	;
	if v370 != 0 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4))) = int32(2)
	goto L149
L155:
	;
	goto L156
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4))) = int32(3)
	v430 = int32(1)
	v439 = v430
	v440 = v430
	goto L126
L157:
	;
	goto L120
L158:
	;
	if v460 == int32(0) {
		v657 = v4
		goto L84
	} else {
		goto L159
	}
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4))) = v10 + int32(96)
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4)))
	v471 = F_wolfSSL_d2i_ECDSA_SIG(m, int32(0), v10+int32(88), v470)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L81
	} else {
		goto L160
	}
L160:
	;
	if v471 == int32(0) {
		v657 = v4
		goto L84
	} else {
		goto L161
	}
L161:
	;
	v475 = int32(0)
	v479 = m.G0
	v481 = v479 - int32(16)
	m.G0 = v481
	if v471 == v475 {
		v550 = v475
		goto L164
	} else {
		goto L165
	}
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v647
	goto L85
L163:
	;
	if int32(0) < v550 {
		goto L187
	} else {
		goto L188
	}
L164:
	;
	m.G0 = v481 + int32(16)
	goto L163
L165:
	;
	v485 = int32(2)
	v486 = int32(3)
	v487 = int32(4)
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 4, 4)))
	v490 = F_sp_leading_bit(m, v489)
	mBase = m.M
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 4, 4)))
	v493 = F_sp_unsigned_bin_size(m, v492)
	mBase = m.M
	v494 = v490 + v493
	if base.Ui32(v494) < base.Ui32(int32(256)) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v500 = v486
	goto L168
L167:
	;
	v500 = v487
	goto L168
L168:
	;
	if base.Ui32(v494) < base.Ui32(int32(128)) {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v503 = v485
	goto L171
L170:
	;
	v503 = v500
	goto L171
L171:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 4, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4, 4)))
	v507 = F_sp_leading_bit(m, v506)
	mBase = m.M
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 4, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 4, 4)))
	v510 = F_sp_unsigned_bin_size(m, v509)
	mBase = m.M
	v511 = v507 + v510
	if base.Ui32(v511) < base.Ui32(int32(256)) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v518 = int32(2)
	goto L174
L173:
	;
	v518 = int32(3)
	goto L174
L174:
	;
	if base.Ui32(v511) < base.Ui32(int32(128)) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v521 = int32(1)
	goto L177
L176:
	;
	v521 = v518
	goto L177
L177:
	;
	v524 = v494 + v503 + v511 + v521 + int32(1)
	if base.Ui32(v524) < base.Ui32(int32(256)) {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v527 = v486
	goto L180
L179:
	;
	v527 = v487
	goto L180
L180:
	;
	if base.Ui32(v524) < base.Ui32(int32(128)) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v530 = v485
	goto L183
L182:
	;
	v530 = v527
	goto L183
L183:
	;
	v531 = v530 + v524
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 12, 4))) = v531
	v550 = v531
	goto L164
L187:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(v557) < base.Ui32(v550) {
		goto L190
	} else {
		goto L191
	}
L188:
	;
	v642 = v550
	goto L189
L189:
	;
	F_wolfSSL_ECDSA_SIG_free(m, v471)
	mBase = m.M
	v644 = m.ExcPending
	if v644 != 0 {
		goto L81
	} else {
		goto L218
	}
L190:
	;
	F_wolfSSL_ECDSA_SIG_free(m, v471)
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L81
	} else {
		goto L193
	}
L191:
	;
	goto L192
L192:
	;
	v562 = v10 + int32(84)
	v563 = int32(0)
	v566 = m.G0
	v568 = v566 - int32(16)
	m.G0 = v568
	if v471 == v563 {
		v637 = v563
		goto L195
	} else {
		goto L196
	}
L193:
	;
	v647 = v550
	goto L162
L194:
	;
	v642 = v637
	goto L189
L195:
	;
	m.G0 = v568 + int32(16)
	goto L194
L196:
	;
	v572 = int32(2)
	v573 = int32(3)
	v574 = int32(4)
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 4, 4)))
	v577 = F_sp_leading_bit(m, v576)
	mBase = m.M
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 4, 4)))
	v580 = F_sp_unsigned_bin_size(m, v579)
	mBase = m.M
	v581 = v577 + v580
	if base.Ui32(v581) < base.Ui32(int32(256)) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v587 = v573
	goto L199
L198:
	;
	v587 = v574
	goto L199
L199:
	;
	if base.Ui32(v581) < base.Ui32(int32(128)) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v590 = v572
	goto L202
L201:
	;
	v590 = v587
	goto L202
L202:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 4, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 4, 4)))
	v594 = F_sp_leading_bit(m, v593)
	mBase = m.M
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 4, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 4, 4)))
	v597 = F_sp_unsigned_bin_size(m, v596)
	mBase = m.M
	v598 = v594 + v597
	if base.Ui32(v598) < base.Ui32(int32(256)) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v605 = int32(2)
	goto L205
L204:
	;
	v605 = int32(3)
	goto L205
L205:
	;
	if base.Ui32(v598) < base.Ui32(int32(128)) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v608 = int32(1)
	goto L208
L207:
	;
	v608 = v605
	goto L208
L208:
	;
	v611 = v581 + v590 + v598 + v608 + int32(1)
	if base.Ui32(v611) < base.Ui32(int32(256)) {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v614 = v573
	goto L211
L210:
	;
	v614 = v574
	goto L211
L211:
	;
	if base.Ui32(v611) < base.Ui32(int32(128)) {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v617 = v572
	goto L214
L213:
	;
	v617 = v614
	goto L214
L214:
	;
	v618 = v617 + v611
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 12, 4))) = v618
	if v562 == int32(0) {
		v637 = v618
		goto L195
	} else {
		goto L215
	}
L215:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
	if v622 == int32(0) {
		v637 = v618
		goto L195
	} else {
		goto L216
	}
L216:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 4, 4)))
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 4, 4)))
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 4, 4)))
	v632 = F_StoreECC_DSA_Sig(m, v622, v568+int32(12), v629, v631)
	mBase = m.M
	if v632 != 0 {
		v637 = int32(0)
		goto L195
	} else {
		goto L217
	}
L217:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 12, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4))) = v633 + v634
	v637 = v633
	goto L195
L218:
	;
	if v642 == int32(0) {
		v657 = v4
		goto L84
	} else {
		goto L219
	}
L219:
	;
	v647 = v642
	goto L162
}
func F_wolfSSL_EVP_DigestSignUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	v4 = int32(0)
	if l0 == v4 {
		v99 = v4
		return v99
	} else {
		if l1 == int32(0) {
			v99 = v4
			return v99
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
			if v9 != 0 {
				v11 = int32(-173)
				if l0 == int32(0) {
					v41 = v11
					v43 = v41
				} else {
					if l2 != 0 {
						v15 = l1
					} else {
						v15 = int32(1)
					}
					if v15 == int32(0) {
						v41 = v11
						v43 = v41
					} else {
						v18 = int32(0)
						if l2 == v18 {
							v41 = v18
							v43 = v41
						} else {
							v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
							if v21 == int32(0) {
								v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
								v27 = F_HmacKeyHashUpdate(m, v24, l0, l0+int32(224))
								mBase = m.M
								if v27 != 0 {
									v41 = v27
									v43 = v41
								} else {
									v28 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v28)
									v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
									switch v32 - int32(3) {
									case 0:
										v35 = F_wc_Md5Update(m, l0, l1, l2)
										mBase = m.M
										v43 = v35
									case 1:
										v36 = F_wc_ShaUpdate(m, l0, l1, l2)
										mBase = m.M
										v43 = v36
									case 2:
										v37 = F_wc_Sha256Update(m, l0, l1, l2)
										mBase = m.M
										v43 = v37
									case 3:
										v38 = F_wc_Sha256Update(m, l0, l1, l2)
										mBase = m.M
										v43 = v38
									case 4:
										v39 = F_wc_Sha512Update(m, l0, l1, l2)
										mBase = m.M
										v43 = v39
									case 5:
										v40 = F_wc_Sha512Update(m, l0, l1, l2)
										mBase = m.M
										v41 = v40
										v43 = v41
									default:
										v41 = int32(0)
										v43 = v41
									}
								}
							} else {
								v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
								switch v32 - int32(3) {
								case 0:
									v35 = F_wc_Md5Update(m, l0, l1, l2)
									mBase = m.M
									v43 = v35
								case 1:
									v36 = F_wc_ShaUpdate(m, l0, l1, l2)
									mBase = m.M
									v43 = v36
								case 2:
									v37 = F_wc_Sha256Update(m, l0, l1, l2)
									mBase = m.M
									v43 = v37
								case 3:
									v38 = F_wc_Sha256Update(m, l0, l1, l2)
									mBase = m.M
									v43 = v38
								case 4:
									v39 = F_wc_Sha512Update(m, l0, l1, l2)
									mBase = m.M
									v43 = v39
								case 5:
									v40 = F_wc_Sha512Update(m, l0, l1, l2)
									mBase = m.M
									v41 = v40
									v43 = v41
								default:
									v41 = int32(0)
									v43 = v41
								}
							}
						}
					}
				}
				return base.B2i32(v43 == int32(0))
			} else {
				v47 = int32(0)
				if l0 == v47 {
					v67 = v47
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
					if v54 != 0 {
						v67 = int32(8796631)
					} else {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
						v58 = v56 - int32(3)
						if base.Ui32(int32(14)) < base.Ui32(v58) {
							v67 = int32(0)
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58<<(uint(int32(2))%32)+int32(18536424))), 0, 4)))
							v67 = v65
						}
					}
				}
				v68 = F_EvpMd2MacType(m, v67)
				mBase = m.M
				switch v68 - int32(3) {
				case 0:
					v71 = F_wc_Md5Update(m, l0, l1, l2)
					mBase = m.M
					v98 = base.B2i32(v71 == int32(0))
				case 1:
					v74 = F_wc_ShaUpdate(m, l0, l1, l2)
					mBase = m.M
					v98 = base.B2i32(v74 == int32(0))
				case 2:
					v77 = F_wc_Sha256Update(m, l0, l1, l2)
					mBase = m.M
					v98 = base.B2i32(v77 == int32(0))
				case 3:
					v80 = F_wc_Sha256Update(m, l0, l1, l2)
					mBase = m.M
					v98 = base.B2i32(v80 == int32(0))
				case 4:
					v83 = F_wc_Sha512Update(m, l0, l1, l2)
					mBase = m.M
					v98 = base.B2i32(v83 == int32(0))
				case 5:
					v86 = F_wc_Sha512Update(m, l0, l1, l2)
					mBase = m.M
					v98 = base.B2i32(v86 == int32(0))
				default:
					v96 = v47
					v98 = v96
				case 13:
					v89 = F_wc_Sha512Update(m, l0, l1, l2)
					mBase = m.M
					v98 = base.B2i32(v89 == int32(0))
				case 14:
					v92 = F_wc_Sha512Update(m, l0, l1, l2)
					mBase = m.M
					v98 = base.B2i32(v92 == int32(0))
				case 15, 16, 17:
					v96 = int32(-174)
					v98 = v96
				}
				v99 = v98
				return v99
			}
		}
	}
}
func F_wolfSSL_EVP_ENCODE_CTX_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10, v10__h uint64
	_, _ = v10, v10__h
	v2, v2__h = 0x0, 0x0
	v4 = F_wolfSSL_Malloc(m, int32(56))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 48, 8))) = int64(0)
			v10, v10__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v4, int32(32), v10, v10__h)
			base.Simd_p_v128_store(m, v4, int32(16), v2, v2__h)
			base.Simd_p_v128_store(m, v4, int32(0), v2, v2__h)
		} else {
		}
		return v4
	}
}
func F_wolfSSL_EVP_EncodeUpdate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116, v116__h uint64
	_, _ = v116, v116__h
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	v6 = int32(0)
	v10, v10__h = 0x0, 0x0
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v6
	if l2 == v6 {
		v138 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v138
L2:
	;
	if l0 == int32(0) {
		v138 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l1 == int32(0) {
		v138 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(0) {
		v138 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v25 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v25
	if l4 <= v25 {
		v68 = l3
		v69 = l4
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v130 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v130
	v138 = v130
	goto L1
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v138 = int32(1)
	goto L1
L8:
	;
	if v69 < int32(48) {
		goto L21
	} else {
		goto L22
	}
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v29 <= int32(0) {
		v68 = l3
		v69 = l4
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v35 = int32(48) - v29
	if base.Ui32(l4) <= base.Ui32(v35) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v37 = int32(-1)
	goto L13
L12:
	;
	v37 = int32(0)
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v37
	v40 = l0 + int32(8)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v47 = v41&l4 | v35&(v43^int32(-1))
	if v47 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	base.MemoryCopy(m, v29+v40, l3, v47)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v50 = v29 + v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v50
	if v50 < int32(48) {
		goto L7
	} else {
		goto L17
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(65)
	v56 = int32(0)
	v61 = F_DoBase64_Encode(m, v40, int32(48), l1, v13+int32(8), v56)
	mBase = m.M
	goto L18
L18:
	;
	if v61 != 0 {
		v138 = v56
		goto L1
	} else {
		goto L19
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v66
	v68 = l3 + v47
	v69 = l4 - v47
	goto L8
L20:
	;
	v113 = int32(1)
	if v109 <= int32(0) {
		v138 = v113
		goto L1
	} else {
		goto L29
	}
L21:
	;
	v106 = v68
	v109 = v69
	goto L20
L22:
	;
	goto L23
L23:
	;
	v76 = l1
	v78 = v68
	v79 = v69
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(65)
	v91 = F_DoBase64_Encode(m, v78, int32(48), v76, v13+int32(8), int32(0))
	mBase = m.M
	goto L26
L25:
	;
	v106 = v98
	v109 = v102
	goto L20
L26:
	;
	if v91 != 0 {
		goto L6
	} else {
		goto L27
	}
L27:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v92 + v93
	v97 = int32(48)
	v98 = v78 + v97
	v102 = v79 - v97
	if int32(95) < v79 {
		v76 = v76 + v92
		v78 = v98
		v79 = v102
		goto L24
	} else {
		goto L28
	}
L28:
	;
	goto L25
L29:
	;
	v116, v116__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(40), v116, v116__h)
	base.Simd_p_v128_store(m, l0, int32(24), v10, v10__h)
	base.Simd_p_v128_store(m, l0, int32(8), v10, v10__h)
	if v109 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	base.MemoryCopy(m, l0+int32(8), v106, v109)
	goto L32
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v109
	v138 = v113
	goto L1
}
func F_wolfSSL_EVP_MD_CTX_new(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_Malloc(m, int32(568))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			base.MemoryFill(m, v3, int32(0), int32(568))
		} else {
		}
		return v3
	}
}
func F_wolfSSL_EVP_MD_CTX_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	v2 = int32(0)
	if l0 == v2 {
		v69 = v2
		if v69 == int32(0) {
			v119 = int32(0)
		} else {
			v74 = int32(20)
			v76 = F_strcmp(m, v69, int32(8800273))
			mBase = m.M
			if v76 == int32(0) {
				v117 = v74
				v119 = v117
			} else {
				v80 = F_strcmp(m, v69, int32(8819077))
				mBase = m.M
				if v80 == int32(0) {
					v117 = v74
					v119 = v117
				} else {
					v84 = F_strcmp(m, v69, int32(8812339))
					mBase = m.M
					if v84 == int32(0) {
						v119 = int32(32)
					} else {
						v89 = F_strcmp(m, v69, int32(8813334))
						mBase = m.M
						if v89 == int32(0) {
							v119 = int32(16)
						} else {
							v93 = int32(28)
							v95 = F_strcmp(m, v69, int32(8814951))
							mBase = m.M
							if v95 == int32(0) {
								v117 = v93
								v119 = v117
							} else {
								v99 = F_strcmp(m, v69, int32(8814540))
								mBase = m.M
								if v99 == int32(0) {
									v119 = int32(48)
								} else {
									v104 = F_strcmp(m, v69, int32(8817854))
									mBase = m.M
									if v104 == int32(0) {
										v119 = int32(64)
									} else {
										v109 = F_strcmp(m, v69, int32(8814979))
										mBase = m.M
										if v109 == int32(0) {
											v117 = v93
										} else {
											v115 = F_strcmp(m, v69, int32(8812438))
											mBase = m.M
											if v115 != 0 {
												v116 = int32(0)
											} else {
												v116 = int32(32)
											}
											v117 = v116
										}
										v119 = v117
									}
								}
							}
						}
					}
				}
			}
		}
		return v119
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
		if v5 != 0 {
			v6 = int32(8796631)
			v11 = int32(20)
			v13 = F_strcmp(m, v6, int32(8800273))
			mBase = m.M
			if v13 == int32(0) {
				v54 = v11
				v56 = v54
			} else {
				v17 = F_strcmp(m, v6, int32(8819077))
				mBase = m.M
				if v17 == int32(0) {
					v54 = v11
					v56 = v54
				} else {
					v21 = F_strcmp(m, v6, int32(8812339))
					mBase = m.M
					if v21 == int32(0) {
						v56 = int32(32)
					} else {
						v26 = F_strcmp(m, v6, int32(8813334))
						mBase = m.M
						if v26 == int32(0) {
							v56 = int32(16)
						} else {
							v30 = int32(28)
							v32 = F_strcmp(m, v6, int32(8814951))
							mBase = m.M
							if v32 == int32(0) {
								v54 = v30
								v56 = v54
							} else {
								v36 = F_strcmp(m, v6, int32(8814540))
								mBase = m.M
								if v36 == int32(0) {
									v56 = int32(48)
								} else {
									v41 = F_strcmp(m, v6, int32(8817854))
									mBase = m.M
									if v41 == int32(0) {
										v56 = int32(64)
									} else {
										v46 = F_strcmp(m, v6, int32(8814979))
										mBase = m.M
										if v46 == int32(0) {
											v54 = v30
										} else {
											v52 = F_strcmp(m, v6, int32(8812438))
											mBase = m.M
											if v52 != 0 {
												v53 = int32(0)
											} else {
												v53 = int32(32)
											}
											v54 = v53
										}
										v56 = v54
									}
								}
							}
						}
					}
				}
			}
			return v56
		} else {
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
			v60 = v58 - int32(3)
			if base.Ui32(int32(14)) < base.Ui32(v60) {
				v69 = v2
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60<<(uint(int32(2))%32)+int32(18536424))), 0, 4)))
				v69 = v67
			}
			if v69 == int32(0) {
				v119 = int32(0)
			} else {
				v74 = int32(20)
				v76 = F_strcmp(m, v69, int32(8800273))
				mBase = m.M
				if v76 == int32(0) {
					v117 = v74
					v119 = v117
				} else {
					v80 = F_strcmp(m, v69, int32(8819077))
					mBase = m.M
					if v80 == int32(0) {
						v117 = v74
						v119 = v117
					} else {
						v84 = F_strcmp(m, v69, int32(8812339))
						mBase = m.M
						if v84 == int32(0) {
							v119 = int32(32)
						} else {
							v89 = F_strcmp(m, v69, int32(8813334))
							mBase = m.M
							if v89 == int32(0) {
								v119 = int32(16)
							} else {
								v93 = int32(28)
								v95 = F_strcmp(m, v69, int32(8814951))
								mBase = m.M
								if v95 == int32(0) {
									v117 = v93
									v119 = v117
								} else {
									v99 = F_strcmp(m, v69, int32(8814540))
									mBase = m.M
									if v99 == int32(0) {
										v119 = int32(48)
									} else {
										v104 = F_strcmp(m, v69, int32(8817854))
										mBase = m.M
										if v104 == int32(0) {
											v119 = int32(64)
										} else {
											v109 = F_strcmp(m, v69, int32(8814979))
											mBase = m.M
											if v109 == int32(0) {
												v117 = v93
											} else {
												v115 = F_strcmp(m, v69, int32(8812438))
												mBase = m.M
												if v115 != 0 {
													v116 = int32(0)
												} else {
													v116 = int32(32)
												}
												v117 = v116
											}
											v119 = v117
										}
									}
								}
							}
						}
					}
				}
			}
			return v119
		}
	}
}
func F_wolfSSL_EVP_MD_CTX_type(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
		if v7 != 0 {
			return int32(855)
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
			v12 = v10 - int32(3)
			if base.Ui32(int32(14)) < base.Ui32(v12) {
				v27 = v10
			} else {
				if int32(base.Ui32(int32(26559))>>(uint(v12)%32))&int32(1) == int32(0) {
					v27 = v10
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12<<(uint(int32(2))%32)+int32(18536180))), 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
					v27 = v26
				}
			}
			return v27
		}
	}
}
func F_wolfSSL_EVP_MD_block_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v7 = int32(64)
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8800273, 0, 1))))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v12 == int32(0) {
		v35 = v11
		v36 = v12
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return v235
L5:
	;
	if v36-v35 == int32(0) {
		v235 = v7
		goto L4
	} else {
		goto L13
	}
L6:
	;
	goto L5
L7:
	;
	if v11 != v12 {
		v35 = v11
		v36 = v12
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v20 = l0 + int32(1)
	v21 = int32(8800274)
	goto L9
L9:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v25 == int32(0) {
		v35 = v24
		v36 = v25
		goto L6
	} else {
		goto L11
	}
L10:
	;
	v35 = v24
	v36 = v25
	goto L6
L11:
	;
	v28 = int32(1)
	if v24 == v25 {
		v20 = v20 + v28
		v21 = v21 + v28
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8819077, 0, 1))))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v44 == int32(0) {
		v67 = v43
		v68 = v44
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v68-v67 == int32(0) {
		v235 = v7
		goto L4
	} else {
		goto L22
	}
L15:
	;
	goto L14
L16:
	;
	if v43 != v44 {
		v67 = v43
		v68 = v44
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v52 = l0 + int32(1)
	v53 = int32(8819078)
	goto L18
L18:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if v57 == int32(0) {
		v67 = v56
		v68 = v57
		goto L15
	} else {
		goto L20
	}
L19:
	;
	v67 = v56
	v68 = v57
	goto L15
L20:
	;
	v60 = int32(1)
	if v56 == v57 {
		v52 = v52 + v60
		v53 = v53 + v60
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812339, 0, 1))))
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v76 == int32(0) {
		v99 = v75
		v100 = v76
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v100-v99 == int32(0) {
		v235 = v7
		goto L4
	} else {
		goto L31
	}
L24:
	;
	goto L23
L25:
	;
	if v75 != v76 {
		v99 = v75
		v100 = v76
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v84 = l0 + int32(1)
	v85 = int32(8812340)
	goto L27
L27:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v89 == int32(0) {
		v99 = v88
		v100 = v89
		goto L24
	} else {
		goto L29
	}
L28:
	;
	v99 = v88
	v100 = v89
	goto L24
L29:
	;
	v92 = int32(1)
	if v88 == v89 {
		v84 = v84 + v92
		v85 = v85 + v92
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813334, 0, 1))))
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v108 == int32(0) {
		v131 = v107
		v132 = v108
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v132-v131 == int32(0) {
		v235 = v7
		goto L4
	} else {
		goto L40
	}
L33:
	;
	goto L32
L34:
	;
	if v107 != v108 {
		v131 = v107
		v132 = v108
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v116 = l0 + int32(1)
	v117 = int32(8813335)
	goto L36
L36:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	if v121 == int32(0) {
		v131 = v120
		v132 = v121
		goto L33
	} else {
		goto L38
	}
L37:
	;
	v131 = v120
	v132 = v121
	goto L33
L38:
	;
	v124 = int32(1)
	if v120 == v121 {
		v116 = v116 + v124
		v117 = v117 + v124
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814951, 0, 1))))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v140 == int32(0) {
		v163 = v139
		v164 = v140
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v164-v163 == int32(0) {
		v235 = v7
		goto L4
	} else {
		goto L49
	}
L42:
	;
	goto L41
L43:
	;
	if v139 != v140 {
		v163 = v139
		v164 = v140
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v148 = l0 + int32(1)
	v149 = int32(8814952)
	goto L45
L45:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v153 == int32(0) {
		v163 = v152
		v164 = v153
		goto L42
	} else {
		goto L47
	}
L46:
	;
	v163 = v152
	v164 = v153
	goto L42
L47:
	;
	v156 = int32(1)
	if v152 == v153 {
		v148 = v148 + v156
		v149 = v149 + v156
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814540, 0, 1))))
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v172 == int32(0) {
		v195 = v171
		v196 = v172
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v196-v195 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L51:
	;
	goto L50
L52:
	;
	if v171 != v172 {
		v195 = v171
		v196 = v172
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v180 = l0 + int32(1)
	v181 = int32(8814541)
	goto L54
L54:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	if v185 == int32(0) {
		v195 = v184
		v196 = v185
		goto L51
	} else {
		goto L56
	}
L55:
	;
	v195 = v184
	v196 = v185
	goto L51
L56:
	;
	v188 = int32(1)
	if v184 == v185 {
		v180 = v180 + v188
		v181 = v181 + v188
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	return int32(128)
L59:
	;
	goto L60
L60:
	;
	v202 = int32(0)
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817854, 0, 1))))
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v208 == v202 {
		v231 = v207
		v232 = v208
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v232-v231 != 0 {
		goto L69
	} else {
		goto L70
	}
L62:
	;
	goto L61
L63:
	;
	if v207 != v208 {
		v231 = v207
		v232 = v208
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v216 = l0 + int32(1)
	v217 = int32(8817855)
	goto L65
L65:
	;
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))))
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))))
	if v221 == int32(0) {
		v231 = v220
		v232 = v221
		goto L62
	} else {
		goto L67
	}
L66:
	;
	v231 = v220
	v232 = v221
	goto L62
L67:
	;
	v224 = int32(1)
	if v220 == v221 {
		v216 = v216 + v224
		v217 = v217 + v224
		goto L65
	} else {
		goto L68
	}
L68:
	;
	goto L66
L69:
	;
	v234 = v202
	goto L71
L70:
	;
	v234 = int32(128)
	goto L71
L71:
	;
	v235 = v234
	goto L4
}
func F_wolfSSL_EVP_MD_do_all(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = l0
	F_wolfSSL_OBJ_NAME_do_all(m, int32(1), int32(723), v6+int32(8))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		m.G0 = v6 + int32(16)
		return
	}
}
func F_wolfSSL_EVP_PKEY_CTX_set1_hkdf_salt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	v4 = int32(0)
	if l0 == v4 {
		return int32(0)
	} else {
		if l2 < int32(0) {
			v43 = v4
			return v43
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v13 == int32(0) {
				v43 = v4
				return v43
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
				v18 = base.B2i32(v16 == int32(1036))
				if l1 == int32(0) {
					v43 = v18
					return v43
				} else {
					if l2 == int32(0) {
						v43 = v18
						return v43
					} else {
						if v16 != int32(1036) {
							v43 = v18
							return v43
						} else {
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
							if v25 != 0 {
								F_wolfSSL_Free(m, v25)
								mBase = m.M
								v29 = m.ExcPending
								if v29 != 0 {
									return int32(0)
								} else {
									v30 = F_wolfSSL_Malloc(m, l2)
									mBase = m.M
									v31 = m.ExcPending
									if v31 != 0 {
										return int32(0)
									} else {
										v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 4))) = v30
										v34 = int32(0)
										v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 56, 4)))
										if v36 == v34 {
											v43 = v34
										} else {
											if l2 != 0 {
												base.MemoryCopy(m, v36, l1, l2)
											} else {
											}
											v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 60, 4))) = l2
											v43 = int32(1)
										}
										return v43
									}
								}
							} else {
								v30 = F_wolfSSL_Malloc(m, l2)
								mBase = m.M
								v31 = m.ExcPending
								if v31 != 0 {
									return int32(0)
								} else {
									v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 4))) = v30
									v34 = int32(0)
									v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 56, 4)))
									if v36 == v34 {
										v43 = v34
									} else {
										if l2 != 0 {
											base.MemoryCopy(m, v36, l1, l2)
										} else {
										}
										v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 60, 4))) = l2
										v43 = int32(1)
									}
									return v43
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_EVP_PKEY_CTX_set_ec_param_enc(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(1)
}
func F_wolfSSL_EVP_PKEY_derive(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v383 int32
	_ = v383
	var v389 int32
	_ = v389
	var v395 int32
	_ = v395
	var v401 int32
	_ = v401
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v431 int32
	_ = v431
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v493 int32
	_ = v493
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v553 int32
	_ = v553
	var v558 int32
	_ = v558
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v591 int32
	_ = v591
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	if l0 == v4 {
		v591 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(32)
	return v591
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v15 != int32(256) {
		v591 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v18 == int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v21 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v591 = int32(1)
	goto L1
L6:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4)))
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4)))
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 72, 4)))
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 76, 4)))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v582 = F_wc_HKDF_Expand_ex(m, v458, v576, v577, v578, v579, l1, v580, int32(0), v580)
	mBase = m.M
	goto L194
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v572
	goto L5
L8:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4)))
	v376 = int32(0)
	if v375 == v376 {
		v458 = v376
		goto L134
	} else {
		goto L135
	}
L9:
	;
	if l2 == int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if l2 == int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L14
	}
L12:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v26 != int32(1036) {
		v591 = v4
		goto L1
	} else {
		goto L13
	}
L13:
	;
	goto L8
L14:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v31 == int32(1036) {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v31 != v34 {
		v591 = v4
		goto L1
	} else {
		goto L16
	}
L16:
	;
	switch v31 - int32(18) {
	case 0:
		goto L17
	default:
		v591 = v4
		goto L1
	case 10:
		goto L18
	}
L17:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
	if v180 == int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L68
	}
L18:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	if v38 == int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4)))
	if v41 == int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 1))))
	if v44 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v90 = v41
	goto L23
L22:
	;
	if v41 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4)))
	if v91 == int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L40
	}
L24:
	;
	if v85 != int32(1) {
		v591 = v4
		goto L1
	} else {
		goto L39
	}
L25:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
	v56 = F_wc_FreeDhKey(m, v55)
	mBase = m.M
	v57 = int32(-1)
	v58 = F_wc_InitDhKey(m, v55)
	mBase = m.M
	if v58 != 0 {
		v81 = v57
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v85 = int32(-1)
	goto L24
L27:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v50 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v53 != 0 {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	goto L26
L30:
	;
	v85 = v81
	goto L24
L31:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v59 == int32(0) {
		v81 = v57
		goto L30
	} else {
		goto L32
	}
L32:
	;
	if v55 == int32(0) {
		v81 = v57
		goto L30
	} else {
		goto L33
	}
L33:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	if v64 == int32(0) {
		v81 = v57
		goto L30
	} else {
		goto L34
	}
L34:
	;
	v67 = F_sp_copy(m, v64, v55)
	mBase = m.M
	if v67 != 0 {
		v81 = v57
		goto L30
	} else {
		goto L35
	}
L35:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v68 == int32(0) {
		v81 = v57
		goto L30
	} else {
		goto L36
	}
L36:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	if v71 == int32(0) {
		v81 = v57
		goto L30
	} else {
		goto L37
	}
L37:
	;
	v76 = F_sp_copy(m, v71, v55+int32(2060))
	mBase = m.M
	if v76 != 0 {
		v81 = v57
		goto L30
	} else {
		goto L38
	}
L38:
	;
	v77 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 1))) = uint8(v77)
	v81 = v77
	goto L30
L39:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4)))
	v90 = v89
	goto L23
L40:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 32, 4)))
	if v95 == int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L41
	}
L41:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	if v98 == int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	if v101 == int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v104 = int32(0)
	if v101 == v104 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v164 <= int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L64
	}
L45:
	;
	v164 = int32(0)
	goto L44
L46:
	;
	goto L47
L47:
	;
	v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))))
	if v110 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v164 = (v154 + int32(7)) >> (uint(int32(3)) % 32)
	goto L44
L49:
	;
	v154 = v104
	goto L48
L50:
	;
	goto L51
L51:
	;
	v122 = v110<<(uint(int32(2))%32) + v101 + int32(4)
	v124 = v110 << (uint(int32(5)) % 32)
	v125 = v110 + int32(1)
	goto L53
L52:
	;
	if base.Ui32(v126) <= base.Ui32(int32(65535)) {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	if v126 != 0 {
		goto L52
	} else {
		goto L55
	}
L54:
	;
	v154 = int32(0)
	goto L48
L55:
	;
	v132 = v125 - int32(1)
	if int32(2) <= v132 {
		v122 = v122 - int32(4)
		v124 = v124 - int32(32)
		v125 = v132
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	v154 = v124 - base.I32_clz(v126)
	goto L48
L58:
	;
	goto L59
L59:
	;
	if v126 < int32(0) {
		v154 = v124
		goto L48
	} else {
		goto L60
	}
L60:
	;
	v143 = v126
	v144 = v124
	goto L61
L61:
	;
	v146 = int32(1)
	v147 = v144 - v146
	v149 = v143 << (uint(v146) % 32)
	if int32(0) <= v149 {
		v143 = v149
		v144 = v147
		goto L61
	} else {
		goto L63
	}
L62:
	;
	v154 = v147
	goto L48
L63:
	;
	goto L62
L64:
	;
	if l1 == int32(0) {
		v572 = v164
		goto L7
	} else {
		goto L65
	}
L65:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(v169) < base.Ui32(v164) {
		v591 = v4
		goto L1
	} else {
		goto L66
	}
L66:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 32, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 12, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 32, 4)))
	v176 = int32(0)
	v177 = F__DH_compute_key(m, l1, v173, v175, v176)
	mBase = m.M
	if v176 < v177 {
		v572 = v164
		goto L7
	} else {
		goto L67
	}
L67:
	;
	v591 = v4
	goto L1
L68:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	if v183 == int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L69
	}
L69:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 24, 1))))
	if v186&int32(1) == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v191 = int32(0)
	v197 = int32(-1)
	if v180 == v191 {
		v301 = v197
		goto L74
	} else {
		goto L75
	}
L71:
	;
	v307 = v183
	goto L72
L72:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 24, 1))))
	if v308&int32(2) != 0 {
		goto L111
	} else {
		goto L112
	}
L73:
	;
	if v301 != int32(1) {
		v591 = v4
		goto L1
	} else {
		goto L109
	}
L74:
	;
	goto L73
L75:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 12, 4)))
	if v200 == int32(0) {
		v301 = v197
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	if v203 == int32(0) {
		v301 = v197
		goto L74
	} else {
		goto L77
	}
L77:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	if v206 < int32(0) {
		v290 = v197
		v291 = v191
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 24, 1))))
	v295 = v292&int32(254) | v291
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 24, 1))) = uint8(v295)
	v301 = v290
	goto L74
L79:
	;
	v209 = F_wc_ecc_is_valid_idx(m, v206)
	mBase = m.M
	if v209 == int32(0) {
		v290 = v197
		v291 = v191
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4))) = v213
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 16, 4))) = v215*int32(52) + int32(18537440)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4)))
	if v221 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 12, 4)))
	if v222 == int32(0) {
		v290 = v197
		v291 = v191
		goto L78
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 4)))
	if v265 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L84:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	if v225 != 0 {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	v254 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 16, 1))) = uint8(v254)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 12, 4)))
	v260 = F_wc_ecc_copy_point(m, v257, v200+int32(24))
	mBase = m.M
	if v260 != 0 {
		v290 = v197
		v291 = v191
		goto L78
	} else {
		goto L100
	}
L86:
	;
	v251 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 16, 1))) = uint8(v251)
	v290 = v197
	v291 = v191
	goto L78
L87:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4)))
	if v226 == int32(0) {
		goto L86
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 4, 4)))
	if v231 != 0 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	v229 = F_sp_copy(m, v226, v222)
	mBase = m.M
	if v229 != 0 {
		goto L86
	} else {
		goto L91
	}
L91:
	;
	goto L89
L92:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	if v232 == int32(0) {
		goto L86
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 8, 4)))
	if v239 == int32(0) {
		goto L85
	} else {
		goto L97
	}
L95:
	;
	v237 = F_sp_copy(m, v232, v222+int32(2060))
	mBase = m.M
	if v237 != 0 {
		goto L86
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 4)))
	if v242 == int32(0) {
		goto L86
	} else {
		goto L98
	}
L98:
	;
	v247 = F_sp_copy(m, v242, v222+int32(4120))
	mBase = m.M
	if v247 == int32(0) {
		goto L85
	} else {
		goto L99
	}
L99:
	;
	goto L86
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4))) = int32(1)
	goto L83
L101:
	;
	v285 = int32(1)
	v290 = v285
	v291 = v285
	goto L78
L102:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 4, 4)))
	if v268 == int32(0) {
		v290 = v197
		v291 = v191
		goto L78
	} else {
		goto L103
	}
L103:
	;
	v272 = v200 + int32(6208)
	v273 = F_sp_copy(m, v268, v272)
	mBase = m.M
	if v273 != 0 {
		v290 = v197
		v291 = v191
		goto L78
	} else {
		goto L104
	}
L104:
	;
	v274 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 2))))
	if v274 == int32(0) {
		goto L101
	} else {
		goto L105
	}
L105:
	;
	if v221 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4))) = int32(2)
	goto L101
L107:
	;
	goto L108
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4))) = int32(3)
	v281 = int32(1)
	v290 = v281
	v291 = v281
	goto L78
L109:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 28, 4)))
	v307 = v306
	goto L72
L110:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 28, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 12, 4)))
	v322 = int32(0)
	if v321 == v322 {
		v330 = v322
		goto L119
	} else {
		goto L120
	}
L111:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 4, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 12, 4)))
	if v312 != 0 {
		goto L110
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	v313 = F_SetECKeyExternal(m, v307)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	goto L113
L115:
	;
	return int32(0)
L116:
	;
	if v313 != int32(1) {
		v591 = v4
		goto L1
	} else {
		goto L117
	}
L117:
	;
	goto L110
L118:
	;
	if v330 == int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L122
	}
L119:
	;
	goto L118
L120:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 16, 4)))
	if v325 == int32(0) {
		v330 = v322
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	v330 = v328
	goto L119
L122:
	;
	if l1 == int32(0) {
		v572 = v330
		goto L7
	} else {
		goto L123
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v330
	v338 = F_wc_InitRng(m, v11+int32(12))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L115
	} else {
		goto L124
	}
L124:
	;
	if v338 != 0 {
		v591 = v4
		goto L1
	} else {
		goto L125
	}
L125:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 28, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 8268, 4))) = v11 + int32(12)
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 28, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 12, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(v349) < base.Ui32(v330) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 8268, 4))) = int32(0)
	v355 = F_wc_FreeRng(m, v11+int32(12))
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L115
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 28, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 12, 4)))
	v362 = F_wc_ecc_shared_secret(m, v348, v359, l1, v11+int32(28))
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L115
	} else {
		goto L130
	}
L129:
	;
	v591 = v4
	goto L1
L130:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 28, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8268, 4))) = int32(0)
	v371 = F_wc_FreeRng(m, v11+int32(12))
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L115
	} else {
		goto L131
	}
L131:
	;
	if v362 != 0 {
		v591 = v4
		goto L1
	} else {
		goto L132
	}
L132:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	v572 = v373
	goto L7
L133:
	;
	if v458 == int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L150
	}
L134:
	;
	goto L133
L135:
	;
	v383 = F_strcmp(m, v375, int32(8813334))
	mBase = m.M
	if v383 == int32(0) {
		v456 = int32(18526736)
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4)))
	v458 = v457
	goto L134
L137:
	;
	v389 = F_strcmp(m, v375, int32(8819077))
	mBase = m.M
	if v389 == int32(0) {
		v456 = int32(18526748)
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v395 = F_strcmp(m, v375, int32(8800273))
	mBase = m.M
	if v395 == int32(0) {
		v456 = int32(18526760)
		goto L136
	} else {
		goto L139
	}
L139:
	;
	v401 = F_strcmp(m, v375, int32(8814951))
	mBase = m.M
	if v401 == int32(0) {
		v456 = int32(18526772)
		goto L136
	} else {
		goto L140
	}
L140:
	;
	v407 = F_strcmp(m, v375, int32(8812339))
	mBase = m.M
	if v407 == int32(0) {
		v456 = int32(18526784)
		goto L136
	} else {
		goto L141
	}
L141:
	;
	v413 = F_strcmp(m, v375, int32(8814540))
	mBase = m.M
	if v413 == int32(0) {
		v456 = int32(18526796)
		goto L136
	} else {
		goto L142
	}
L142:
	;
	v419 = F_strcmp(m, v375, int32(8817854))
	mBase = m.M
	if v419 == int32(0) {
		v456 = int32(18526808)
		goto L136
	} else {
		goto L143
	}
L143:
	;
	v425 = F_strcmp(m, v375, int32(8814979))
	mBase = m.M
	if v425 == int32(0) {
		v456 = int32(18526820)
		goto L136
	} else {
		goto L144
	}
L144:
	;
	v431 = F_strcmp(m, v375, int32(8812438))
	mBase = m.M
	if v431 == int32(0) {
		v456 = int32(18526832)
		goto L136
	} else {
		goto L145
	}
L145:
	;
	v437 = F_strcmp(m, v375, int32(8814970))
	mBase = m.M
	if v437 == int32(0) {
		v456 = int32(18526844)
		goto L136
	} else {
		goto L146
	}
L146:
	;
	v443 = F_strcmp(m, v375, int32(8812429))
	mBase = m.M
	if v443 == int32(0) {
		v456 = int32(18526856)
		goto L136
	} else {
		goto L147
	}
L147:
	;
	v449 = F_strcmp(m, v375, int32(8814559))
	mBase = m.M
	if v449 == int32(0) {
		v456 = int32(18526868)
		goto L136
	} else {
		goto L148
	}
L148:
	;
	v453 = F_strcmp(m, v375, int32(8817875))
	mBase = m.M
	if v453 != 0 {
		v458 = v376
		goto L134
	} else {
		goto L149
	}
L149:
	;
	v456 = int32(18526880)
	goto L136
L150:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4)))
	switch v461 {
	case 0:
		goto L152
	case 1:
		goto L151
	case 2:
		goto L6
	default:
		v591 = v4
		goto L1
	}
L151:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4)))
	v480 = m.G0
	v482 = v480 - int32(624)
	m.G0 = v482
	v486 = v458 - int32(3)
	if base.Ui32(v486) <= base.Ui32(int32(5)) {
		goto L156
	} else {
		goto L157
	}
L152:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4)))
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4)))
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4)))
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 72, 4)))
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 76, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v470 = F_wc_HKDF_ex(m, v458, v462, v463, v464, v465, v466, v467, l1, v468, int32(0), v468)
	mBase = m.M
	goto L153
L153:
	;
	if v470 == int32(0) {
		goto L5
	} else {
		goto L154
	}
L154:
	;
	v591 = v4
	goto L1
L155:
	;
	if v513 != 0 {
		v591 = v4
		goto L1
	} else {
		goto L168
	}
L156:
	;
	if v473 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L157:
	;
	v513 = int32(-173)
	goto L158
L158:
	;
	m.G0 = v482 + int32(624)
	goto L155
L159:
	;
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486+int32(15988472))), 0, 1))))
	if v493 != 0 {
		goto L162
	} else {
		goto L163
	}
L160:
	;
	v500 = v473
	v501 = v474
	goto L161
L161:
	;
	base.MemoryFill(m, v482, int32(0), int32(552))
	v506 = F_wc_HmacSetKey_ex(m, v482, v458, v500, v501, int32(1))
	mBase = m.M
	if v506 != 0 {
		v509 = v506
		goto L165
	} else {
		goto L166
	}
L162:
	;
	base.MemoryFill(m, v482+int32(560), int32(0), v493)
	goto L164
L163:
	;
	goto L164
L164:
	;
	v500 = v482 + int32(560)
	v501 = v493
	goto L161
L165:
	;
	F_wc_HmacFree(m, v482)
	mBase = m.M
	v513 = v509
	goto L158
L166:
	;
	v507 = F_wc_HmacUpdate(m, v482, v475, v476)
	mBase = m.M
	if v507 != 0 {
		v509 = v507
		goto L165
	} else {
		goto L167
	}
L167:
	;
	v508 = F_wc_HmacFinal(m, v482, l1)
	mBase = m.M
	v509 = v508
	goto L165
L168:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 52, 4)))
	if v518 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	if v568 == int32(0) {
		v591 = v4
		goto L1
	} else {
		goto L193
	}
L170:
	;
	v568 = int32(0)
	goto L169
L171:
	;
	goto L172
L172:
	;
	v523 = int32(20)
	v525 = F_strcmp(m, v518, int32(8800273))
	mBase = m.M
	if v525 == int32(0) {
		v566 = v523
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v568 = v566
	goto L169
L174:
	;
	v529 = F_strcmp(m, v518, int32(8819077))
	mBase = m.M
	if v529 == int32(0) {
		v566 = v523
		goto L173
	} else {
		goto L175
	}
L175:
	;
	v533 = F_strcmp(m, v518, int32(8812339))
	mBase = m.M
	if v533 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v568 = int32(32)
	goto L169
L177:
	;
	goto L178
L178:
	;
	v538 = F_strcmp(m, v518, int32(8813334))
	mBase = m.M
	if v538 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v568 = int32(16)
	goto L169
L180:
	;
	goto L181
L181:
	;
	v542 = int32(28)
	v544 = F_strcmp(m, v518, int32(8814951))
	mBase = m.M
	if v544 == int32(0) {
		v566 = v542
		goto L173
	} else {
		goto L182
	}
L182:
	;
	v548 = F_strcmp(m, v518, int32(8814540))
	mBase = m.M
	if v548 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v568 = int32(48)
	goto L169
L184:
	;
	goto L185
L185:
	;
	v553 = F_strcmp(m, v518, int32(8817854))
	mBase = m.M
	if v553 == int32(0) {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v568 = int32(64)
	goto L169
L187:
	;
	goto L188
L188:
	;
	v558 = F_strcmp(m, v518, int32(8814979))
	mBase = m.M
	if v558 == int32(0) {
		v566 = v542
		goto L173
	} else {
		goto L189
	}
L189:
	;
	v564 = F_strcmp(m, v518, int32(8812438))
	mBase = m.M
	if v564 != 0 {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v565 = int32(0)
	goto L192
L191:
	;
	v565 = int32(32)
	goto L192
L192:
	;
	v566 = v565
	goto L173
L193:
	;
	v572 = v568
	goto L7
L194:
	;
	if v582 != 0 {
		v591 = v4
		goto L1
	} else {
		goto L195
	}
L195:
	;
	goto L5
}
func F_wolfSSL_EVP_PKEY_keygen(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v150 int32
	_ = v150
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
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
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v222 int32
	_ = v222
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l0 == v3 {
		v315 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v315
L2:
	;
	if l1 == int32(0) {
		v315 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v64 = int32(0)
	switch v63 - int32(16) {
	case 0:
		goto L23
	default:
		v299 = v64
		goto L20
	case 2:
		goto L22
	case 12:
		goto L21
	}
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v61 = v17
	v63 = v18
	goto L4
L6:
	;
	goto L7
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v19 == int32(0) {
		v315 = v3
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if base.Ui32(int32(28)) < base.Ui32(v22) {
		v315 = v3
		goto L1
	} else {
		goto L9
	}
L9:
	;
	if int32(1)<<(uint(v22)%32)&int32(268763136) == int32(0) {
		v315 = v3
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v31 = int32(-125)
	v33 = F_wolfSSL_Malloc(m, int32(92))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v33 == int32(0) {
		v315 = v31
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v41 = int32(0)
	base.MemoryFill(m, v33+int32(8), v41, int32(84))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8))) = int64(68719476736)
	v50 = F_wc_InitRng_ex(m, v33+int32(36), v41, int32(-2))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	if v50 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	F_wolfSSL_Free(m, v33)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L11
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(16))), 0, 4))) = int32(1)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v59
	v61 = v33
	v63 = v59
	goto L4
L18:
	;
	v315 = v31
	goto L1
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v308
	v315 = v309
	goto L1
L20:
	;
	if v17 != 0 {
		v308 = v61
		v309 = v299
		goto L19
	} else {
		goto L92
	}
L21:
	;
	v183 = F_wolfSSL_DH_new(m)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L11
	} else {
		goto L57
	}
L22:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
	if v91 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L23:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v69 = int32(0)
	v71 = F_wolfSSL_RSA_generate_key(m, v67, int32(65537), v69, v69)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L11
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4))) = v71
	if v71 == int32(0) {
		v299 = v64
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 90, 1))))
	v78 = v76 | int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 90, 1))) = uint8(v78)
	v83 = F_wolfSSL_RSA_To_Der_ex(m, v71, v61+int32(20), int32(0))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L11
	} else {
		goto L26
	}
L26:
	;
	if v83 < int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v88 = int32(0)
	goto L29
L28:
	;
	v88 = v83
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4))) = v88
	v308 = v61
	v309 = int32(1)
	goto L19
L30:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v97 = F_wolfSSL_EC_KEY_new_ex(m, int32(0), int32(-2))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L11
	} else {
		goto L34
	}
L31:
	;
	v171 = v91
	goto L32
L32:
	;
	v172 = F_wolfSSL_EC_KEY_generate_key(m, v171)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L11
	} else {
		goto L54
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4))) = v97
	v171 = v97
	goto L32
L34:
	;
	if v97 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v104 = v94 - int32(1)
	if base.Ui32(v104) <= base.Ui32(int32(26)) {
		goto L41
	} else {
		goto L42
	}
L36:
	;
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4))) = int32(0)
	v299 = v64
	goto L20
L38:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	if v162 != int32(-1) {
		goto L33
	} else {
		goto L52
	}
L39:
	;
	goto L38
L40:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18537440, 0, 4)))
	if v123 == int32(0) {
		goto L39
	} else {
		goto L45
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = int32(-1)
	v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104<<(uint(int32(1))%32)+int32(15930360))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v113
	v121 = v94
	goto L40
L42:
	;
	goto L43
L43:
	;
	v115 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v94
	v118 = F_NIDToEccEnum(m, v94)
	mBase = m.M
	if v118 == v115 {
		goto L39
	} else {
		goto L44
	}
L44:
	;
	v121 = v118
	goto L40
L45:
	;
	v129 = int32(44)
	v130 = int32(0)
	goto L46
L46:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(18537400))), 0, 4)))
	if v121 == v135 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L39
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v130
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(18537440))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4))) = v140
	goto L38
L49:
	;
	goto L50
L50:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(18537448))), 0, 4)))
	if v150 != 0 {
		v129 = v129 + int32(52)
		v130 = v130 + int32(1)
		goto L46
	} else {
		goto L51
	}
L51:
	;
	goto L47
L52:
	;
	F_wolfSSL_EC_KEY_free(m, v97)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L11
	} else {
		goto L53
	}
L53:
	;
	goto L37
L54:
	;
	if v172 == int32(0) {
		v299 = v64
		goto L20
	} else {
		goto L55
	}
L55:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 90, 1))))
	v178 = v176 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 90, 1))) = uint8(v178)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
	v181 = F_ECC_populate_EVP_PKEY(m, v61, v180)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L11
	} else {
		goto L56
	}
L56:
	;
	v299 = v181
	goto L20
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4))) = v183
	if v183 == int32(0) {
		v299 = v64
		goto L20
	} else {
		goto L58
	}
L58:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 90, 1))))
	v190 = v188 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 90, 1))) = uint8(v190)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 20, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 12, 4)))
	v195 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v195
	if v194 <= v195 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v205 = v11 + int32(12)
	v208 = m.G0
	v210 = v208 - int32(112)
	m.G0 = v210
	v212 = int32(-173)
	if v193 == int32(0) {
		v234 = v212
		goto L66
	} else {
		goto L67
	}
L60:
	;
	v299 = int32(-1)
	goto L20
L61:
	;
	if v193 == int32(0) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 20, 4)))
	if v201 != 0 {
		goto L59
	} else {
		goto L63
	}
L63:
	;
	goto L60
L64:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
	v252 = F_wolfSSL_DH_generate_key(m, v251)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L11
	} else {
		goto L75
	}
L65:
	;
	if v234 != 0 {
		goto L70
	} else {
		goto L71
	}
L66:
	;
	m.G0 = v210 + int32(112)
	goto L65
L67:
	;
	if v205 == int32(0) {
		v234 = v212
		goto L66
	} else {
		goto L68
	}
L68:
	;
	if v201 == int32(0) {
		v234 = v212
		goto L66
	} else {
		goto L69
	}
L69:
	;
	base.MemoryFill(m, v210, int32(0), int32(112))
	v222 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 80, 1))) = uint8(v222)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 52, 1))) = uint8(v222)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 36, 4))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 64, 4))) = v201 + int32(2060)
	v233 = F_GetASN_Items(m, int32(15940704), v210, int32(4), int32(1), v193, v205, v194)
	mBase = m.M
	v234 = v233
	goto L66
L70:
	;
	goto L72
L71:
	;
	v239 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 24, 1))) = uint8(v239)
	v243 = F_SetDhExternal_ex(m, v183, int32(29))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L11
	} else {
		goto L73
	}
L72:
	;
	v299 = int32(-1)
	goto L20
L73:
	;
	if v243 == int32(1) {
		goto L64
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	if v252 == int32(0) {
		v299 = int32(0)
		goto L20
	} else {
		goto L76
	}
L76:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
	if v256 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	v299 = v297
	goto L20
L78:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 20, 4)))
	v268 = F_wc_FreeDhKey(m, v267)
	mBase = m.M
	v269 = int32(-1)
	v270 = F_wc_InitDhKey(m, v267)
	mBase = m.M
	if v270 != 0 {
		v293 = v269
		goto L83
	} else {
		goto L84
	}
L79:
	;
	v297 = int32(-1)
	goto L77
L80:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	if v262 == int32(0) {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 4, 4)))
	if v265 != 0 {
		goto L78
	} else {
		goto L82
	}
L82:
	;
	goto L79
L83:
	;
	v297 = v293
	goto L77
L84:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	if v271 == int32(0) {
		v293 = v269
		goto L83
	} else {
		goto L85
	}
L85:
	;
	if v267 == int32(0) {
		v293 = v269
		goto L83
	} else {
		goto L86
	}
L86:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 4, 4)))
	if v276 == int32(0) {
		v293 = v269
		goto L83
	} else {
		goto L87
	}
L87:
	;
	v279 = F_sp_copy(m, v276, v267)
	mBase = m.M
	if v279 != 0 {
		v293 = v269
		goto L83
	} else {
		goto L88
	}
L88:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 4, 4)))
	if v280 == int32(0) {
		v293 = v269
		goto L83
	} else {
		goto L89
	}
L89:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 4)))
	if v283 == int32(0) {
		v293 = v269
		goto L83
	} else {
		goto L90
	}
L90:
	;
	v288 = F_sp_copy(m, v283, v267+int32(2060))
	mBase = m.M
	if v288 != 0 {
		v293 = v269
		goto L83
	} else {
		goto L91
	}
L91:
	;
	v289 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 24, 1))) = uint8(v289)
	v293 = v289
	goto L83
L92:
	;
	if v299 == int32(1) {
		v308 = v61
		v309 = v299
		goto L19
	} else {
		goto L93
	}
L93:
	;
	F_wolfSSL_EVP_PKEY_free(m, v61)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L11
	} else {
		goto L94
	}
L94:
	;
	v308 = int32(0)
	v309 = v299
	goto L19
}
func F_wolfSSL_EVP_des_ede3_cbc(m *base.Module) int32 {
	return int32(15929485)
}
