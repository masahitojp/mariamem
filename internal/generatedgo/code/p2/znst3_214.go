package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__214__num_put_base14__format_floatEPcPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	if l2&int32(2048) != 0 {
		v8 = int32(43)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v8)
		v12 = l0 + int32(1)
	} else {
		v12 = l0
	}
	if l2&int32(1024) != 0 {
		v15 = int32(35)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v15)
		v19 = v12 + int32(1)
	} else {
		v19 = v12
	}
	v20 = int32(260)
	v21 = l2 & v20
	if v21 != v20 {
		v24 = int32(10798)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))) = uint16(v24)
		v28 = v19 + int32(2)
	} else {
		v28 = v19
	}
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v29 != 0 {
		v32 = v28
		v33 = l1 + int32(1)
		v35 = v29
		for {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v35)
			v38 = int32(1)
			v39 = v32 + v38
			v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
			if v40 != 0 {
				v32 = v39
				v33 = v33 + v38
				v35 = v40
				continue
			} else {
				break
			}
			break
		}
		v43 = v39
	} else {
		v43 = v28
	}
	v49 = l2 & int32(16384)
	if v21 != int32(256) {
		if v21 != int32(4) {
			if v49 != 0 {
				v62 = int32(65)
			} else {
				v62 = int32(97)
			}
			if v21 == int32(260) {
				v68 = v62
			} else {
				if v49 != 0 {
					v67 = int32(71)
				} else {
					v67 = int32(103)
				}
				v68 = v67
			}
		} else {
			if v49 != 0 {
				v56 = int32(70)
			} else {
				v56 = int32(102)
			}
			v68 = v56
		}
	} else {
		if v49 != 0 {
			v59 = int32(69)
		} else {
			v59 = int32(101)
		}
		v68 = v59
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v68)
	return base.B2i32(v21 != int32(260))
}
func F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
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
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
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
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v358 int32
	_ = v358
	var v365 int32
	_ = v365
	var v366 int64
	_ = v366
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v379 int64
	_ = v379
	var v388 int32
	_ = v388
	var v397 int32
	_ = v397
	var v406 int32
	_ = v406
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v443 int32
	_ = v443
	var v449 int32
	_ = v449
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v477 int64
	_ = v477
	v8 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(112)
	m.G0 = v23
	goto L3
L1:
	;
	if v37 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L2:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v388 | int32(2)
	goto L1
L3:
	;
	v27 = base.I32_div_s(l3-l2, int32(12))
	if base.Ui32(v27) < base.Ui32(int32(101)) {
		v35 = v23
		v36 = v8
		goto L6
	} else {
		goto L7
	}
L4:
	;
	if v186^base.B2i32(v343 == int32(-1)) != 0 {
		goto L1
	} else {
		goto L119
	}
L5:
	;
	v365 = int32(m.ExcTag)
	v366 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	if v358 != 0 {
		goto L111
	} else {
		goto L112
	}
L6:
	;
	v37 = base.B2i32(l2 == l3)
	if v37 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v30 = F___wrap_malloc(m, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		v358 = v8
		goto L5
	} else {
		goto L8
	}
L8:
	;
	if v30 != 0 {
		v35 = v30
		v36 = v30
		goto L6
	} else {
		goto L9
	}
L9:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		v358 = int32(0)
		goto L5
	} else {
		goto L10
	}
L10:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L11:
	;
	v47 = l2
	v48 = v35
	v50 = v8
	v52 = v27
	goto L14
L12:
	;
	v92 = v8
	v94 = v8
	goto L13
L13:
	;
	v103 = l1
	v112 = v92
	v114 = v94
	v116 = v8
	goto L23
L14:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(4))), 0, 4)))
	v67 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(11))), 0, 1))))
	if v67 < int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v92 = v75
	v94 = v76
	goto L13
L16:
	;
	v70 = v64
	goto L18
L17:
	;
	v70 = v67
	goto L18
L18:
	;
	if v70 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v71 = int32(1)
	goto L21
L20:
	;
	v71 = int32(2)
	goto L21
L21:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))) = uint8(v71)
	v74 = base.B2i32(v70 == int32(0))
	v75 = v50 + v74
	v76 = v52 - v74
	v80 = v47 + int32(12)
	if v80 != l3 {
		v47 = v80
		v48 = v48 + int32(1)
		v50 = v75
		v52 = v76
		goto L14
	} else {
		goto L22
	}
L22:
	;
	goto L15
L23:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v123 == int32(0) {
		v142 = int32(1)
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 36, 4)))
	v343 = m.T0[v342].(func(*base.Module, int32) int32)(m, v159)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		v358 = v36
		goto L5
	} else {
		goto L110
	}
L25:
	;
	if v103 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L26:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 12, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16, 4)))
	if v127 != v128 {
		v142 = int32(0)
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 36, 4)))
	v132 = m.T0[v131].(func(*base.Module, int32) int32)(m, v123)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		v358 = v36
		goto L5
	} else {
		goto L28
	}
L28:
	;
	if v132 != int32(-1) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v142 = base.B2i32(v136 == int32(0))
	goto L25
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v142 = int32(1)
	goto L25
L32:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v114 != 0 {
		goto L44
	} else {
		goto L45
	}
L33:
	;
	v159 = int32(0)
	v160 = int32(1)
	goto L32
L34:
	;
	goto L35
L35:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 16, 4)))
	if v147 != v148 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v159 = v103
	v160 = int32(0)
	goto L32
L37:
	;
	goto L38
L38:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 36, 4)))
	v154 = m.T0[v153].(func(*base.Module, int32) int32)(m, v103)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		v358 = v36
		goto L5
	} else {
		goto L39
	}
L39:
	;
	v157 = base.B2i32(v154 == int32(-1))
	if v154 == int32(-1) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v158 = int32(0)
	goto L42
L41:
	;
	v158 = v103
	goto L42
L42:
	;
	v159 = v158
	v160 = v157
	goto L32
L43:
	;
	goto L24
L44:
	;
	v164 = base.B2i32(v142 != v160)
	goto L46
L45:
	;
	v164 = int32(0)
	goto L46
L46:
	;
	if v164 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	if v161 == int32(0) {
		v186 = int32(1)
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 12, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 16, 4)))
	if v194 == v195 {
		goto L64
	} else {
		goto L65
	}
L50:
	;
	if v159 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L51:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 12, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 16, 4)))
	if v171 != v172 {
		v186 = int32(0)
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 36, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32) int32)(m, v161)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		v358 = v36
		goto L5
	} else {
		goto L53
	}
L53:
	;
	if v176 != int32(-1) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v186 = base.B2i32(v180 == int32(0))
	goto L50
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v186 = int32(1)
	goto L50
L57:
	;
	if v186 != 0 {
		goto L2
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4)))
	if v189 == v190 {
		goto L43
	} else {
		goto L61
	}
L60:
	;
	goto L1
L61:
	;
	if v186 == int32(0) {
		goto L2
	} else {
		goto L62
	}
L62:
	;
	goto L1
L63:
	;
	if l6 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L64:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 36, 4)))
	v199 = m.T0[v198].(func(*base.Module, int32) int32)(m, v161)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		v358 = v36
		goto L5
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 1))))
	v202 = v201
	goto L63
L67:
	;
	v202 = v199
	goto L63
L68:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 12, 4)))
	v208 = m.T0[v207].(func(*base.Module, int32, int32) int32)(m, l4, base.I32_extend8_s(v202))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		v358 = v36
		goto L5
	} else {
		goto L71
	}
L69:
	;
	v210 = v202
	goto L70
L70:
	;
	v212 = v116 + int32(1)
	v223 = l2
	v224 = v35
	v226 = v112
	v228 = v114
	v233 = int32(0)
	goto L73
L71:
	;
	v210 = v208
	goto L70
L72:
	;
	if base.Ui32(v226+v228) < base.Ui32(int32(2)) {
		v103 = v159
		v112 = v226
		v114 = v228
		v116 = v212
		goto L23
	} else {
		goto L99
	}
L73:
	;
	if l3 == v223 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 12, 4))) = v240 + int32(1)
	goto L72
L75:
	;
	goto L74
L76:
	;
	if v233 == int32(0) {
		v103 = v159
		v112 = v226
		v114 = v228
		v116 = v212
		goto L23
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
	if v247 != int32(1) {
		v284 = v226
		v285 = v228
		v286 = v233
		goto L82
	} else {
		goto L83
	}
L79:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 12, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 16, 4)))
	if v240 != v241 {
		goto L75
	} else {
		goto L80
	}
L80:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 40, 4)))
	v245 = m.T0[v244].(func(*base.Module, int32) int32)(m, v239)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		v358 = v36
		goto L5
	} else {
		goto L81
	}
L81:
	;
	goto L72
L82:
	;
	v223 = v223 + int32(12)
	v224 = v224 + int32(1)
	v226 = v284
	v228 = v285
	v233 = v286
	goto L73
L83:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v251 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 11, 1))))
	if v251 < int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v254 = v250
	goto L86
L85:
	;
	v254 = v223
	goto L86
L86:
	;
	v256 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254+v116)), 0, 1))))
	if l6 != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v284 = v279
	v285 = v228 - int32(1)
	v286 = v280
	goto L82
L88:
	;
	v261 = v256
	goto L90
L89:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 12, 4)))
	v259 = m.T0[v258].(func(*base.Module, int32, int32) int32)(m, l4, v256)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		v358 = v36
		goto L5
	} else {
		goto L91
	}
L90:
	;
	if v261&int32(255) == v210&int32(255) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v261 = v259
	goto L90
L92:
	;
	v265 = int32(1)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 4)))
	v267 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 11, 1))))
	if v267 < int32(0) {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	goto L94
L94:
	;
	v276 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))) = uint8(v276)
	v279 = v226
	v280 = v233
	goto L87
L95:
	;
	v270 = v266
	goto L97
L96:
	;
	v270 = v267
	goto L97
L97:
	;
	if v270 != v212 {
		v284 = v226
		v285 = v228
		v286 = v265
		goto L82
	} else {
		goto L98
	}
L98:
	;
	v272 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))) = uint8(v272)
	v279 = v226 + int32(1)
	v280 = v265
	goto L87
L99:
	;
	if l2 == l3 {
		v103 = v159
		v112 = v226
		v114 = v228
		v116 = v212
		goto L23
	} else {
		goto L100
	}
L100:
	;
	v304 = v35
	v305 = l2
	v307 = v226
	goto L101
L101:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 1))))
	if v317 != int32(2) {
		v335 = v307
		goto L103
	} else {
		goto L104
	}
L102:
	;
	v103 = v159
	v112 = v335
	v114 = v228
	v116 = v212
	goto L23
L103:
	;
	v339 = v305 + int32(12)
	if v339 != l3 {
		v304 = v304 + int32(1)
		v305 = v339
		v307 = v335
		goto L101
	} else {
		goto L109
	}
L104:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305+int32(4))), 0, 4)))
	v325 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305+int32(11))), 0, 1))))
	if v325 < int32(0) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v328 = v322
	goto L107
L106:
	;
	v328 = v325
	goto L107
L107:
	;
	if v328 == v212 {
		v335 = v307
		goto L103
	} else {
		goto L108
	}
L108:
	;
	v330 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 1))) = uint8(v330)
	v335 = v307 - int32(1)
	goto L103
L109:
	;
	goto L102
L110:
	;
	goto L4
L111:
	;
	if v358 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L112:
	;
	goto L113
L113:
	;
	{
		m.ExcTag = uint32(v365)
		m.ExcVals[0] = uint64(v366)
		m.ExcPending = 1
	}
	goto L118
L114:
	;
	goto L113
L115:
	;
	F_dlfree(m, v358)
	mBase = m.M
	goto L114
L116:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v372 == int32(0) {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v376 = F_malloc_usable_size(m, v358)
	mBase = m.M
	v379 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v376))
	goto L115
L118:
	;
	return int32(0)
L119:
	;
	goto L2
L120:
	;
	if v36 != 0 {
		goto L128
	} else {
		goto L129
	}
L121:
	;
	v397 = l2
	v406 = v35
	goto L124
L122:
	;
	v425 = l2
	goto L123
L123:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v443 | int32(4)
	v449 = v425
	goto L120
L124:
	;
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
	if v415 == int32(2) {
		v449 = v397
		goto L120
	} else {
		goto L126
	}
L125:
	;
	v425 = v421
	goto L123
L126:
	;
	v421 = v397 + int32(12)
	if v421 != l3 {
		v397 = v421
		v406 = v406 + int32(1)
		goto L124
	} else {
		goto L127
	}
L127:
	;
	goto L125
L128:
	;
	if v36 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L129:
	;
	goto L130
L130:
	;
	m.G0 = v23 + int32(112)
	return v449
L131:
	;
	goto L130
L132:
	;
	F_dlfree(m, v36)
	mBase = m.M
	goto L131
L133:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v470 == int32(0) {
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v474 = F_malloc_usable_size(m, v36)
	mBase = m.M
	v477 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v474))
	goto L132
}
func F__ZNSt3__214__thread_proxyB8ne200100INS_5tupleIJNS_10unique_ptrINS_15__thread_structENS_14default_deleteIS3_EEEEZN7Manager5startEvEUlvE_EEEEEPvSA_(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v95 int32
	_ = v95
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v97 int32
	_ = v97
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v132 int32
	_ = v132
	var v133, v133__h uint64
	_, _ = v133, v133__h
	var v136 int32
	_ = v136
	var v137, v137__h uint64
	_, _ = v137, v137__h
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int64
	_ = v153
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v187 int64
	_ = v187
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v199 int64
	_ = v199
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v218 int64
	_ = v218
	var v220 int32
	_ = v220
	var v221, v221__h uint64
	_, _ = v221, v221__h
	var v224 int32
	_ = v224
	var v225, v225__h uint64
	_, _ = v225, v225__h
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v241 int64
	_ = v241
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v284 int64
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v309 int64
	_ = v309
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int64
	_ = v373
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v409 int64
	_ = v409
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int64
	_ = v436
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v469 int64
	_ = v469
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v483 int32
	_ = v483
	var v484 int64
	_ = v484
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int64
	_ = v498
	var v499 int64
	_ = v499
	var v500 int64
	_ = v500
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v522 int64
	_ = v522
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int64
	_ = v547
	var v548 int64
	_ = v548
	var v549 int32
	_ = v549
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v571 int64
	_ = v571
	var v582 int32
	_ = v582
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v593 int64
	_ = v593
	var v608 int32
	_ = v608
	var v616 int32
	_ = v616
	var v641 int32
	_ = v641
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v657 int32
	_ = v657
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v697 int64
	_ = v697
	var v698 int64
	_ = v698
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int64
	_ = v705
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v743 int32
	_ = v743
	var v744 int64
	_ = v744
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v757 int32
	_ = v757
	var v760 int64
	_ = v760
	var v763 int32
	_ = v763
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v769 int64
	_ = v769
	var v772 int32
	_ = v772
	var v773 int64
	_ = v773
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v804 int32
	_ = v804
	var v805 int64
	_ = v805
	var v815 int32
	_ = v815
	var v830 int32
	_ = v830
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v855 int32
	_ = v855
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v885 int32
	_ = v885
	var v889 int32
	_ = v889
	var v892 int64
	_ = v892
	var v922 int32
	_ = v922
	var v923 int64
	_ = v923
	var v931 int32
	_ = v931
	var v933 int32
	_ = v933
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v941 int32
	_ = v941
	var v945 int32
	_ = v945
	var v948 int64
	_ = v948
	var v953 int32
	_ = v953
	var v957 int32
	_ = v957
	var v960 int64
	_ = v960
	v24 = m.G0
	v26 = v24 - int32(16)
	m.G0 = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = l0
	goto L1
L1:
	;
	v29 = F__ZNSt3__219__thread_local_dataEv(m)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	if v933 != 0 {
		goto L227
	} else {
		goto L228
	}
L3:
	;
	v922 = int32(m.ExcTag)
	v923 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v26+int32(12))
	mBase = m.M
	v931 = m.ExcPending
	if v931 != 0 {
		goto L225
	} else {
		goto L226
	}
L4:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v36 = m.G1
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(4))), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 68, 4)))
	v43 = v40 + v34<<(uint(int32(2))%32)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v31 != v44 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v53 = int32(0)
	v54 = m.G0
	v56 = v54 - int32(80)
	m.G0 = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 76, 4))) = v53
	v65 = v52 + int32(24)
	v67 = v56 + int32(32)
	v70 = v53
	goto L9
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v31
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 38, 1))))
	v49 = v47 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 38, 1))) = uint8(v49)
	goto L8
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	F__ZNSt3__25mutex4lockEv(m, v65)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L3
	} else {
		goto L11
	}
L10:
	;
	m.G0 = v56 + int32(80)
	goto L2
L11:
	;
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 624, 8)))
	F__ZNSt3__25mutex6unlockEv(m, v65)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v96, v96__h = 0x0, 0x0
	v97 = int32(0)
	base.Simd_p_v128_store(m, v67, v97, v96, v96__h)
	base.Simd_p_v128_store(m, v67, int32(16), v96, v96__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 32, 4))) = v97
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 8))) = int64(0)
	goto L16
L13:
	;
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 56, 4)))
	if v879 != 0 {
		goto L217
	} else {
		goto L218
	}
L14:
	;
	if v690 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L15:
	;
	v838 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 221, 1))) = uint8(v838)
	F__ZNSt3__25mutex6unlockEv(m, v701)
	mBase = m.M
	v841 = m.ExcPending
	if v841 != 0 {
		goto L3
	} else {
		goto L210
	}
L16:
	;
	if base.Ui32(int32(8)) <= base.Ui32(v70) {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	v763 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 535, 1))))
	if v763 != int32(1) {
		goto L190
	} else {
		goto L191
	}
L18:
	;
	v743 = int32(m.ExcTag)
	v744 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v56
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 56, 4)))
	if v747 != 0 {
		goto L182
	} else {
		goto L183
	}
L19:
	;
	v715 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 1))) = uint8(v715)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = v65
	F__ZNSt3__25mutex4lockEv(m, v65)
	mBase = m.M
	v719 = m.ExcPending
	if v719 != 0 {
		goto L18
	} else {
		goto L181
	}
L20:
	;
	F__ZL10send_frameRK5Frame(m, v56+int32(16))
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L18
	} else {
		goto L167
	}
L21:
	;
	v112 = F__ZN7Manager8pickDataER5FrameRm(m, v52, v56+int32(16), v56+int32(76))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L18
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v118 = v56 + int32(16)
	v121 = m.G0
	v123 = v121 - int32(32)
	m.G0 = v123
	v126 = v52 + int32(24)
	F__ZNSt3__25mutex4lockEv(m, v126)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L18
	} else {
		goto L26
	}
L24:
	;
	if v112 != 0 {
		v657 = int32(0)
		goto L20
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 500, 4)))
	if v129 != 0 {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	m.G0 = v123 + int32(32)
	v641 = v70 + v616
	if v616 != 0 {
		v657 = v641
		goto L20
	} else {
		goto L164
	}
L28:
	;
	F__ZNSt3__25mutex6unlockEv(m, v126)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L18
	} else {
		goto L75
	}
L29:
	;
	F__ZNSt3__25mutex6unlockEv(m, v126)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L18
	} else {
		goto L74
	}
L30:
	;
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 32, 8))) = v130
	v132 = int32(16)
	v136 = int32(0)
	base.Simd_p_fx42(m, v129, v118)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 4)))
	if v140 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 492, 4)))
	if v201 == int32(0) {
		goto L28
	} else {
		goto L52
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 44, 4))) = v140
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4)))
	if v140 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 4))) = v159
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 44, 4))) = v161
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4))) = v163
	v165 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 48, 4))) = v165
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 40, 8))) = int64(0)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 500, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 500, 4))) = v165
	if v169 == v165 {
		goto L29
	} else {
		goto L40
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 8))) = int64(0)
	goto L35
L37:
	;
	F_dlfree(m, v140)
	mBase = m.M
	goto L36
L38:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v146 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v150 = F_malloc_usable_size(m, v140)
	mBase = m.M
	v153 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v150))
	goto L37
L40:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 40, 4)))
	if v174 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 44, 4))) = v174
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 48, 4)))
	if v174 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	goto L43
L43:
	;
	if v169 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L44:
	;
	goto L43
L45:
	;
	F_dlfree(m, v174)
	mBase = m.M
	goto L44
L46:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v180 == int32(0) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v184 = F_malloc_usable_size(m, v174)
	mBase = m.M
	v187 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v184))
	goto L45
L48:
	;
	goto L29
L49:
	;
	F_dlfree(m, v169)
	mBase = m.M
	goto L48
L50:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v192 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v196 = F_malloc_usable_size(m, v169)
	mBase = m.M
	v199 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v196))
	goto L49
L52:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 476, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 488, 4)))
	v206 = int32(73)
	v207 = base.I32_div_u_s(v205, v206)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+v207<<(uint(int32(2))%32))), 0, 4)))
	v217 = v211 + (v205-v207*v206)*int32(56)
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 32, 8))) = v218
	v220 = int32(16)
	v224 = int32(0)
	base.Simd_p_fx42(m, v217, v118)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 4)))
	if v228 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 44, 4))) = v228
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4)))
	if v228 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	goto L55
L55:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 4))) = v247
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 44, 4))) = v249
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4))) = v251
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 48, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 40, 8))) = int64(0)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 476, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 488, 4)))
	v259 = int32(73)
	v260 = base.I32_div_u_s(v258, v259)
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+v260<<(uint(int32(2))%32))), 0, 4)))
	v270 = v264 + (v258-v260*v259)*int32(56)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 40, 4)))
	if v271 != 0 {
		goto L60
	} else {
		goto L61
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 8))) = int64(0)
	goto L55
L57:
	;
	F_dlfree(m, v228)
	mBase = m.M
	goto L56
L58:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v234 == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v238 = F_malloc_usable_size(m, v228)
	mBase = m.M
	v241 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v238))
	goto L57
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 44, 4))) = v271
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 48, 4)))
	if v271 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L61:
	;
	v287 = v258
	goto L62
L62:
	;
	v288 = int32(1)
	v289 = v287 + v288
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 488, 4))) = v289
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 492, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 492, 4))) = v291 - v288
	if base.Ui32(int32(146)) <= base.Ui32(v289) {
		goto L67
	} else {
		goto L68
	}
L63:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 488, 4)))
	v287 = v286
	goto L62
L64:
	;
	F_dlfree(m, v271)
	mBase = m.M
	goto L63
L65:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v277 == int32(0) {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v281 = F_malloc_usable_size(m, v271)
	mBase = m.M
	v284 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v281))
	goto L64
L67:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 476, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4)))
	if v298 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	goto L69
L69:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 496, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 496, 4))) = v319 + (v320 - v321) - int32(33)
	goto L29
L70:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 476, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 476, 4))) = v311 + int32(4)
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 488, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 488, 4))) = v315 - int32(73)
	goto L69
L71:
	;
	F_dlfree(m, v298)
	mBase = m.M
	goto L70
L72:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v302 == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v306 = F_malloc_usable_size(m, v298)
	mBase = m.M
	v309 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v306))
	goto L71
L74:
	;
	v616 = int32(1)
	goto L27
L75:
	;
	F__ZNSt3__25mutex4lockEv(m, v52)
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L18
	} else {
		goto L76
	}
L76:
	;
	v343 = int32(216)
	goto L80
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	F__ZNSt3__25mutex6unlockEv(m, v52)
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L18
	} else {
		goto L163
	}
L79:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	if v545 != 0 {
		goto L148
	} else {
		goto L149
	}
L80:
	;
	if v343 == int32(344) {
		goto L78
	} else {
		goto L82
	}
L81:
	;
	if v426 != 0 {
		goto L142
	} else {
		goto L143
	}
L82:
	;
	v365 = v52 + v343
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	if v366 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L81
L84:
	;
	goto L87
L85:
	;
	goto L86
L86:
	;
	v343 = v343 + int32(8)
	goto L80
L87:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 288, 1))))
	if v367 == int32(1) {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 220, 1))))
	if v491 == int32(1) {
		goto L130
	} else {
		goto L131
	}
L89:
	;
	v483 = int32(m.ExcTag)
	v484 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v123
	F__ZNSt3__25mutex6unlockEv(m, v52)
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L18
	} else {
		goto L129
	}
L90:
	;
	v370 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 288, 1))) = uint8(v370)
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	v373 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 248, 8)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 232, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374<<(uint(int32(2))%32))), 8963488, 4)))
	v378 = F_strlen(m, v377)
	mBase = m.M
	if base.Ui32(int32(2147483640)) <= base.Ui32(v378) {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	goto L92
L92:
	;
	v473 = v366 + int32(16)
	F__ZNSt3__25mutex4lockEv(m, v473)
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L89
	} else {
		goto L128
	}
L93:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L89
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	if base.Ui32(int32(11)) <= base.Ui32(v378) {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	goto L77
L97:
	;
	v407 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378+v404)), 0, 1))) = uint8(v407)
	v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 552, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 20, 4))) = v407
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 12, 8))) = int64(0)
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4)))
	v416 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 11, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 28, 1))) = uint8(v407)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 24, 4))) = v123 + int32(12)
	v425 = base.B2i32(v416 < v407)
	if v416 < v407 {
		goto L105
	} else {
		goto L106
	}
L98:
	;
	if v378 == int32(0) {
		v404 = v399
		goto L97
	} else {
		goto L104
	}
L99:
	;
	v388 = v378 | int32(7) + int32(1)
	v389 = F__Znwm(m, v388)
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L89
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 11, 1))) = uint8(v378)
	if v378 == int32(0) {
		v404 = v123
		goto L97
	} else {
		goto L103
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = v389
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4))) = v378
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 4))) = v388 | int32(-2147483648)
	v399 = v389
	goto L98
L103:
	;
	v399 = v123
	goto L98
L104:
	;
	base.MemoryCopy(m, v399, v377, v378)
	v404 = v399
	goto L97
L105:
	;
	v426 = v415
	goto L107
L106:
	;
	v426 = v416
	goto L107
L107:
	;
	if v426 == int32(0) {
		v543 = v407
		v544 = v407
		goto L79
	} else {
		goto L108
	}
L108:
	;
	goto L109
L109:
	;
	if v426 < int32(0) {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	v435 = int32(m.ExcTag)
	v436 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v123
	v440 = v123 + int32(24)
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 4, 1))))
	if v443 != 0 {
		goto L118
	} else {
		goto L119
	}
L112:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L111
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	v433 = F__Znwm(m, v426)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L111
	} else {
		goto L116
	}
L115:
	;
	goto L77
L116:
	;
	goto L83
L117:
	;
	if v416 < int32(0) {
		goto L121
	} else {
		goto L122
	}
L118:
	;
	goto L117
L119:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	if v445 == int32(0) {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 4, 4))) = v445
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 8, 4)))
	F___wrap_free(m, v450)
	mBase = m.M
	goto L118
L121:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 4)))
	if v414 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L122:
	;
	goto L123
L123:
	;
	{
		m.ExcTag = uint32(v435)
		m.ExcVals[0] = uint64(v436)
		m.ExcPending = 1
	}
	goto L89
L124:
	;
	goto L123
L125:
	;
	F_dlfree(m, v414)
	mBase = m.M
	goto L124
L126:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v462 == int32(0) {
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v466 = F_malloc_usable_size(m, v414)
	mBase = m.M
	v469 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v466))
	goto L125
L128:
	;
	goto L88
L129:
	;
	{
		m.ExcTag = uint32(v483)
		m.ExcVals[0] = uint64(v484)
		m.ExcPending = 1
	}
	goto L18
L130:
	;
	v494 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 220, 1))) = uint8(v494)
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 4, 4)))
	v498 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 552, 8)))
	v499 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 8, 8)))
	v500 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 32, 8))) = v500
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 24, 8))) = v499
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 8))) = v498
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4))) = v497
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v494
	v507 = int32(106)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v507)
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 4)))
	if v509 != 0 {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	goto L132
L132:
	;
	F__ZNSt3__25mutex6unlockEv(m, v473)
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L18
	} else {
		goto L141
	}
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 44, 4))) = v509
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4)))
	if v509 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L134:
	;
	goto L135
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 8))) = int64(0)
	F__ZNSt3__25mutex6unlockEv(m, v473)
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L18
	} else {
		goto L140
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 8))) = int64(0)
	goto L135
L137:
	;
	F_dlfree(m, v509)
	mBase = m.M
	goto L136
L138:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v515 == int32(0) {
		goto L137
	} else {
		goto L139
	}
L139:
	;
	v519 = F_malloc_usable_size(m, v509)
	mBase = m.M
	v522 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v519))
	goto L137
L140:
	;
	goto L78
L141:
	;
	goto L86
L142:
	;
	if v416 < v407 {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	goto L144
L144:
	;
	v543 = v433
	v544 = v426 + v433
	goto L79
L145:
	;
	v540 = v414
	goto L147
L146:
	;
	v540 = v123
	goto L147
L147:
	;
	base.MemoryCopy(m, v433, v540, v426)
	goto L144
L148:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 4, 4)))
	v547 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 8, 8)))
	v548 = v547
	v549 = v546
	goto L150
L149:
	;
	v548 = int64(0)
	v549 = int32(0)
	goto L150
L150:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 32, 8))) = v373
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 24, 8))) = v548
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 8))) = v409
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4))) = v549
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = int32(0)
	v556 = int32(107)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v556)
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 4)))
	if v558 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 44, 4))) = v558
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4)))
	if v558 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L152:
	;
	goto L153
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4))) = v544
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 44, 4))) = v544
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 4))) = v543
	if int32(0) <= v416 {
		goto L78
	} else {
		goto L158
	}
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 8))) = int64(0)
	goto L153
L155:
	;
	F_dlfree(m, v558)
	mBase = m.M
	goto L154
L156:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v564 == int32(0) {
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v568 = F_malloc_usable_size(m, v558)
	mBase = m.M
	v571 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v568))
	goto L155
L158:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 4)))
	if v414 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	goto L78
L160:
	;
	F_dlfree(m, v414)
	mBase = m.M
	goto L159
L161:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v586 == int32(0) {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v590 = F_malloc_usable_size(m, v414)
	mBase = m.M
	v593 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v590))
	goto L160
L163:
	;
	v616 = base.B2i32(v343 != int32(344))
	goto L27
L164:
	;
	v646 = F__ZN7Manager8pickDataER5FrameRm(m, v52, v56+int32(16), v56+int32(76))
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L18
	} else {
		goto L165
	}
L165:
	;
	if v646 == int32(0) {
		goto L19
	} else {
		goto L166
	}
L166:
	;
	v657 = int32(0)
	goto L20
L167:
	;
	v678 = int32(0)
	v679 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 1))))
	if v679 != int32(101) {
		v862 = v657
		v864 = v678
		goto L13
	} else {
		goto L168
	}
L168:
	;
	F__ZNSt3__25mutex4lockEv(m, v52)
	mBase = m.M
	v683 = m.ExcPending
	if v683 != 0 {
		goto L18
	} else {
		goto L169
	}
L169:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 24, 4)))
	v687 = v52 + int32(216) + v684<<(uint(int32(3))%32)
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = v688
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4))) = v690
	if v690 != 0 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v694 = base.AtomicRmwAdd32(m, v690, int32(4), int32(1))
	goto L172
L171:
	;
	goto L172
L172:
	;
	if v688 == int32(0) {
		goto L14
	} else {
		goto L173
	}
L173:
	;
	v697 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 8, 8)))
	v698 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 40, 8)))
	if v697 != v698 {
		goto L14
	} else {
		goto L174
	}
L174:
	;
	goto L175
L175:
	;
	v701 = v688 + int32(16)
	F__ZNSt3__25mutex4lockEv(m, v701)
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v704 = int32(m.ExcTag)
	v705 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v56
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v56+int32(8))
	mBase = m.M
	v711 = m.ExcPending
	if v711 != 0 {
		goto L18
	} else {
		goto L179
	}
L178:
	;
	goto L15
L179:
	;
	F__ZNSt3__25mutex6unlockEv(m, v52)
	mBase = m.M
	v713 = m.ExcPending
	if v713 != 0 {
		goto L18
	} else {
		goto L180
	}
L180:
	;
	{
		m.ExcTag = uint32(v704)
		m.ExcVals[0] = uint64(v705)
		m.ExcPending = 1
	}
	goto L18
L181:
	;
	goto L17
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 60, 4))) = v747
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 64, 4)))
	if v747 == int32(0) {
		goto L186
	} else {
		goto L187
	}
L183:
	;
	goto L184
L184:
	;
	{
		m.ExcTag = uint32(v743)
		m.ExcVals[0] = uint64(v744)
		m.ExcPending = 1
	}
	goto L3
L185:
	;
	goto L184
L186:
	;
	F_dlfree(m, v747)
	mBase = m.M
	goto L185
L187:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v753 == int32(0) {
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v757 = F_malloc_usable_size(m, v747)
	mBase = m.M
	v760 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v757))
	goto L186
L189:
	;
	v830 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 1))))
	if v830 == int32(1) {
		goto L203
	} else {
		goto L204
	}
L190:
	;
	v772 = int32(0)
	v773 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 624, 8)))
	if v773 != v93 {
		v815 = v772
		goto L189
	} else {
		goto L195
	}
L191:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 492, 4)))
	if v766 != 0 {
		goto L190
	} else {
		goto L192
	}
L192:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 500, 4)))
	if v767 != 0 {
		goto L190
	} else {
		goto L193
	}
L193:
	;
	v769 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 624, 8)))
	if v769 == v93 {
		v815 = int32(1)
		goto L189
	} else {
		goto L194
	}
L194:
	;
	goto L190
L195:
	;
	goto L196
L196:
	;
	v798 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 535, 1))))
	if v798 != 0 {
		v815 = v772
		goto L189
	} else {
		goto L198
	}
L197:
	;
	v815 = v772
	goto L189
L198:
	;
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 492, 4)))
	if v799 != 0 {
		v815 = v772
		goto L189
	} else {
		goto L199
	}
L199:
	;
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 500, 4)))
	if v800 != 0 {
		v815 = v772
		goto L189
	} else {
		goto L200
	}
L200:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, v52+int32(120), v56+int32(8))
	mBase = m.M
	v804 = m.ExcPending
	if v804 != 0 {
		goto L3
	} else {
		goto L201
	}
L201:
	;
	v805 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 624, 8)))
	if v805 == v93 {
		goto L196
	} else {
		goto L202
	}
L202:
	;
	goto L197
L203:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v833)
	mBase = m.M
	v835 = m.ExcPending
	if v835 != 0 {
		goto L3
	} else {
		goto L206
	}
L204:
	;
	goto L205
L205:
	;
	if v646 != 0 {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	goto L205
L207:
	;
	v837 = int32(0)
	goto L209
L208:
	;
	v837 = v641
	goto L209
L209:
	;
	v862 = v837
	v864 = v815
	goto L13
L210:
	;
	goto L14
L211:
	;
	F__ZNSt3__25mutex6unlockEv(m, v52)
	mBase = m.M
	v855 = m.ExcPending
	if v855 != 0 {
		goto L3
	} else {
		goto L216
	}
L212:
	;
	v847 = base.AtomicRmwAdd32(m, v690, int32(4), int32(-1))
	if v847 != 0 {
		goto L211
	} else {
		goto L213
	}
L213:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4)))
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 8, 4)))
	m.T0[v849].(func(*base.Module, int32))(m, v690)
	mBase = m.M
	v851 = m.ExcPending
	if v851 != 0 {
		goto L3
	} else {
		goto L214
	}
L214:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v690)
	mBase = m.M
	v853 = m.ExcPending
	if v853 != 0 {
		goto L3
	} else {
		goto L215
	}
L215:
	;
	goto L211
L216:
	;
	v862 = v657
	v864 = v678
	goto L13
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 60, 4))) = v879
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 64, 4)))
	if v879 == int32(0) {
		goto L221
	} else {
		goto L222
	}
L218:
	;
	goto L219
L219:
	;
	if v864 == int32(0) {
		v70 = v862
		goto L9
	} else {
		goto L224
	}
L220:
	;
	goto L219
L221:
	;
	F_dlfree(m, v879)
	mBase = m.M
	goto L220
L222:
	;
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v885 == int32(0) {
		goto L221
	} else {
		goto L223
	}
L223:
	;
	v889 = F_malloc_usable_size(m, v879)
	mBase = m.M
	v892 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v889))
	goto L221
L224:
	;
	goto L10
L225:
	;
	return int32(0)
L226:
	;
	{
		m.ExcTag = uint32(v922)
		m.ExcVals[0] = uint64(v923)
		m.ExcPending = 1
	}
	goto L225
L227:
	;
	v936 = F__ZNSt3__215__thread_structD2Ev(m, v933)
	mBase = m.M
	v937 = m.ExcPending
	if v937 != 0 {
		goto L225
	} else {
		goto L230
	}
L228:
	;
	goto L229
L229:
	;
	if l0 == int32(0) {
		goto L236
	} else {
		goto L237
	}
L230:
	;
	if v936 == int32(0) {
		goto L232
	} else {
		goto L233
	}
L231:
	;
	goto L229
L232:
	;
	F_dlfree(m, v936)
	mBase = m.M
	goto L231
L233:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v941 == int32(0) {
		goto L232
	} else {
		goto L234
	}
L234:
	;
	v945 = F_malloc_usable_size(m, v936)
	mBase = m.M
	v948 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v945))
	goto L232
L235:
	;
	m.G0 = v26 + int32(16)
	return int32(0)
L236:
	;
	F_dlfree(m, l0)
	mBase = m.M
	goto L235
L237:
	;
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v953 == int32(0) {
		goto L236
	} else {
		goto L238
	}
L238:
	;
	v957 = F_malloc_usable_size(m, l0)
	mBase = m.M
	v960 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v957))
	goto L236
}
