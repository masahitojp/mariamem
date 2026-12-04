package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12multi_delete8send_eofEv(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int64
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int64
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int64
	_ = v188
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int64
	_ = v259
	var v260 int64
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int64
	_ = v307
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int64
	_ = v331
	var v332 int64
	_ = v332
	var v336 int64
	_ = v336
	var v340 int64
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int64
	_ = v353
	var v355 int64
	_ = v355
	var v356 int64
	_ = v356
	var v359 int64
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int64
	_ = v373
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v398 int32
	_ = v398
	v2 = int32(0)
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549544, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7164, 8))) = base.I64_rotl(v13, int64(32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v2)
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	if v19 == int64(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549580, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 7164, 8))) = base.I64_rotl(v108, int64(32))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 9936, 4)))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 28, 1))))
	if v114 == int32(1) {
		goto L22
	} else {
		goto L23
	}
L2:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 10404, 4)))
	v93 = int32(0)
	v99 = v85
	v101 = int32(1)
	v102 = base.B2i32(v92 == v93)
	v106 = v93
	goto L1
L3:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v80 != 0 {
		v85 = v79
		goto L2
	} else {
		goto L21
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 75, 1))))
	if v25 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v26 = v22
	goto L7
L6:
	;
	v26 = l0 + int32(28)
	goto L7
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v27
	if v27 == int32(0) {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v32 = v27
	goto L9
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 148, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 112, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 84, 4)))
	if v43 == int32(44) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L3
L11:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v68
	if v68 != 0 {
		v32 = v68
		goto L9
	} else {
		goto L20
	}
L12:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4058, 4)))
	v53 = F__ZN12multi_delete19rowid_table_deletesEP5TABLEb(m, l0, v40, int32(base.Ui32(v48&int32(4096))>>(uint(int32(12))%32)))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 10404, 4)))
	if v58 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if v53 == int32(-1) {
		goto L11
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if base.Ui32(v53-int32(1)) < base.Ui32(int32(-2)) {
		v85 = v57
		goto L2
	} else {
		goto L19
	}
L18:
	;
	v85 = v57
	goto L2
L19:
	;
	goto L11
L20:
	;
	goto L10
L21:
	;
	v81 = int32(1)
	v99 = v79
	v101 = v2
	v102 = v81
	v106 = v81
	goto L1
L22:
	;
	v117 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 12, 1))) = uint8(v117)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 9936, 4)))
	v121 = v120
	goto L24
L23:
	;
	v121 = v113
	goto L24
L24:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 16, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 16, 4))) = v122 | v123&int32(8)
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	if v128 != int64(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m, v131, v132, int32(1))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L13
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if v106 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	goto L27
L29:
	;
	if v322 != 0 {
		goto L103
	} else {
		goto L104
	}
L30:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 180, 4))) = v229 | int32(8)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 1908, 1))))
	if v234&int32(16) == int32(0) {
		goto L68
	} else {
		goto L69
	}
L31:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 9936, 4)))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 28, 1))))
	if v140 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v180 == int32(1) {
		v322 = v101
		goto L29
	} else {
		goto L51
	}
L34:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 1908, 1))))
	if v143&int32(16) == int32(0) {
		v322 = v101
		goto L29
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v149 == int32(1) {
		v322 = v101
		goto L29
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	if v102 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	v227 = v178
	goto L30
L40:
	;
	v178 = v175
	goto L39
L41:
	;
	v173 = F__ZN3THD12killed_errnoEv(m, v138)
	mBase = m.M
	v175 = v173
	goto L40
L42:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 10404, 4)))
	if v154&int32(-2) != int32(2) {
		goto L41
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v159 = int32(0)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16248, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 556, 4)))
	if v161 != int32(5) {
		v175 = v159
		goto L40
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 8, 4)))
	if v164 == int32(0) {
		v175 = v159
		goto L40
	} else {
		goto L47
	}
L47:
	;
	__sv1, __sv1__h = base.Simd_p_fx133(m, v164, 0x5250000041d, 0x787000004a0)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v172 = int32(0)
	goto L50
L49:
	;
	v172 = v164
	goto L50
L50:
	;
	v178 = v172
	goto L39
L51:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 16248, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 556, 4)))
	if v185 == int32(5) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v188 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 544, 8))) = v188
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 8, 8))) = v188
	v192 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 17, 2))) = uint16(v192)
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 564, 1))))
	if v194 == v192 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	goto L54
L54:
	;
	v211 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 10464, 1))) = uint8(v211)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 10404, 4)))
	if v214 == int32(2) {
		goto L62
	} else {
		goto L63
	}
L55:
	;
	goto L54
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 536, 8))) = int64(0)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 688, 4)))
	v202 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 80, 4))) = v202
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 16, 1))) = uint8(v202)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 560, 4)))
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 564, 1))))
	if v208 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v209 = v206
	goto L61
L60:
	;
	v209 = v202
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 556, 4))) = v209
	goto L55
L62:
	;
	F__ZN3THD12reset_killedEv(m, v183)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L13
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v219 = m.G1
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(368))), 0, 4)))
	goto L66
L65:
	;
	goto L64
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = int32(0)
	v227 = v211
	goto L30
L67:
	;
	goto L92
L68:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 9620, 4)))
	v295 = v241
	v296 = v233 + int32(9620)
	goto L67
L69:
	;
	goto L70
L70:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 73, 1))))
	v244 = F_thd_get_ha_data(m, v233, int32(27471048))
	mBase = m.M
	goto L71
L71:
	;
	if v244 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v245 = int32(1)
	if v242&v245 != 0 {
		v273 = v245
		goto L76
	} else {
		goto L77
	}
L73:
	;
	v285 = int32(1)
	goto L74
L74:
	;
	v287 = v233 + int32(9620)
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 9620, 4)))
	if v285 == int32(0) {
		v295 = v288
		v296 = v287
		goto L67
	} else {
		goto L90
	}
L75:
	;
	if v276 != 0 {
		goto L87
	} else {
		goto L88
	}
L76:
	;
	v276 = v273
	goto L75
L77:
	;
	v250 = F_thd_get_ha_data(m, v233, int32(27471048))
	mBase = m.M
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 9620, 4)))
	if v251 == int32(2) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v276 = int32(0)
	goto L75
L79:
	;
	goto L80
L80:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 2455, 1))))
	if v255 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v276 = int32(0)
	goto L75
L82:
	;
	goto L83
L83:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 496, 4)))
	if v257 != 0 {
		v273 = v245
		goto L76
	} else {
		goto L84
	}
L84:
	;
	v259 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 528, 4))))
	v260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 272, 8)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 312, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 304, 4)))
	if v259 == v260+base.I64_extend_i32_s(v261-v262) {
		v273 = int32(0)
		goto L76
	} else {
		goto L85
	}
L85:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 500, 1))))
	v273 = base.B2i32(v267&int32(10) != int32(0))
	goto L76
L86:
	;
	v285 = base.B2i32(v281 == int32(0))
	goto L74
L87:
	;
	v279 = int32(496)
	goto L89
L88:
	;
	v279 = int32(232)
	goto L89
L89:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+v279)), 0, 4)))
	goto L86
L90:
	;
	if v288 == int32(1) {
		v295 = v288
		v296 = v287
		goto L67
	} else {
		goto L91
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = int32(1)
	v295 = v288
	v296 = v287
	goto L67
L92:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v299 = int32(0)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 64, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 68, 4)))
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 73, 1))))
	v304 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, v298, v299, v300, v301, v302, v299, v227)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if int32(0) < v304 {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	v306 = int32(m.ExcTag)
	v307 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v295
	{
		m.ExcTag = uint32(v306)
		m.ExcVals[0] = uint64(v307)
		m.ExcPending = 1
	}
	goto L13
L95:
	;
	goto L93
L96:
	;
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v315 != 0 {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	v317 = v101
	goto L98
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v295
	v322 = v317
	goto L29
L99:
	;
	v316 = v101
	goto L101
L100:
	;
	v316 = int32(1)
	goto L101
L101:
	;
	v317 = v316
	goto L98
L102:
	;
	return v322
L103:
	;
	v325 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 77, 1))) = uint8(v325)
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 10404, 4)))
	if v328 != 0 {
		goto L102
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 48, 4)))
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 4058, 1))))
	if v350&int32(8) != 0 {
		goto L102
	} else {
		goto L117
	}
L106:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 16248, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 556, 4)))
	if v330 != 0 {
		goto L102
	} else {
		goto L107
	}
L107:
	;
	v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v332 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 10064, 8))) = v331
	v336 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 10256, 8)))
	if v332 < v331 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	return v322
L109:
	;
	v340 = v331
	goto L111
L110:
	;
	v340 = v332
	goto L111
L111:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 10256, 8))) = v336 + v340
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 16248, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 7536, 4)))
	if v344 != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	goto L108
L113:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 564, 1))))
	if v345 != 0 {
		goto L112
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m, v343, v331, v332, int32(0))
	mBase = m.M
	goto L112
L116:
	;
	goto L115
L117:
	;
	v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 10064, 8))) = v353
	v355 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 10256, 8)))
	v356 = int64(0)
	if v356 < v353 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v359 = v353
	goto L120
L119:
	;
	v359 = v356
	goto L120
L120:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 10256, 8))) = v355 + v359
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 16248, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 7536, 4)))
	if v363 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 564, 1))))
	if v364 != 0 {
		goto L102
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 556, 4)))
	switch v368 - int32(3) {
	case 0:
		goto L129
	default:
		goto L128
	case 2, 3:
		goto L126
	}
L124:
	;
	goto L123
L125:
	;
	goto L102
L126:
	;
	goto L125
L127:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 544, 8))) = int64(0)
	goto L135
L128:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 688, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 552, 4))) = v380
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 536, 8))) = v353
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 564, 1))))
	if v385 != 0 {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 688, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 60, 4)))
	v373 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 536, 8))) = v373 + v353
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 552, 4))) = v372 + v376
	goto L127
L130:
	;
	v386 = int32(3)
	goto L132
L131:
	;
	v386 = int32(1)
	goto L132
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 556, 4))) = v386
	if v385 == int32(0) {
		goto L127
	} else {
		goto L133
	}
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 560, 4))) = int32(3)
	goto L127
L135:
	;
	goto L136
L136:
	;
	v398 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+int32(18))), 0, 1))) = uint8(v398)
	goto L126
}
