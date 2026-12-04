package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__214__num_get_base10__get_baseERNS_8ios_baseE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = v2 & int32(74)
	switch v4 {
	case 0:
		return int32(0)
	case 1, 2, 3, 4, 5, 6, 7:
		v13 = int32(10)
		return v13
	case 8:
		return int32(16)
	default:
		if v4 == int32(64) {
			v13 = int32(8)
		} else {
			v13 = int32(10)
		}
		return v13
	}
}
func F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v126 int32
	_ = v126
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
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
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
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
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
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v360 int32
	_ = v360
	var v369 int32
	_ = v369
	var v378 int32
	_ = v378
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v440 int64
	_ = v440
	var v459 int32
	_ = v459
	var v466 int32
	_ = v466
	var v467 int64
	_ = v467
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v480 int64
	_ = v480
	v8 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(112)
	m.G0 = v23
	goto L1
L1:
	;
	v27 = base.I32_div_s(l3-l2, int32(12))
	if base.Ui32(v27) < base.Ui32(int32(101)) {
		v35 = v23
		v36 = v8
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v466 = int32(m.ExcTag)
	v467 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	if v459 != 0 {
		goto L134
	} else {
		goto L135
	}
L4:
	;
	v37 = base.B2i32(l2 == l3)
	if v37 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v30 = F___wrap_malloc(m, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		v459 = v8
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v30 != 0 {
		v35 = v30
		v36 = v30
		goto L4
	} else {
		goto L7
	}
L7:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		v459 = int32(0)
		goto L3
	} else {
		goto L8
	}
L8:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L9:
	;
	v47 = l2
	v48 = v35
	v50 = v8
	v52 = v27
	goto L12
L10:
	;
	v92 = v8
	v94 = v8
	goto L11
L11:
	;
	v103 = l1
	v112 = v92
	v114 = v94
	v116 = v8
	goto L24
L12:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(4))), 0, 4)))
	v67 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(11))), 0, 1))))
	if v67 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v92 = v75
	v94 = v76
	goto L11
L14:
	;
	v70 = v64
	goto L16
L15:
	;
	v70 = v67
	goto L16
L16:
	;
	if v70 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v71 = int32(1)
	goto L19
L18:
	;
	v71 = int32(2)
	goto L19
L19:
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
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L13
L21:
	;
	if v37 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L22:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v351 | int32(2)
	goto L21
L23:
	;
	if base.B2i32(v346 == int32(-1))^v190 != 0 {
		goto L21
	} else {
		goto L118
	}
L24:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v123 == int32(0) {
		v144 = int32(1)
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v346 = v345
	goto L23
L26:
	;
	if v103 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L27:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 12, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16, 4)))
	if v126 == v127 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v134 != int32(-1) {
		goto L33
	} else {
		goto L34
	}
L29:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 36, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32) int32)(m, v123)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		v459 = v36
		goto L3
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v134 = v133
	goto L28
L32:
	;
	v134 = v131
	goto L28
L33:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v144 = base.B2i32(v137 == int32(0))
	goto L26
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v144 = int32(1)
	goto L26
L36:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v114 != 0 {
		goto L49
	} else {
		goto L50
	}
L37:
	;
	v163 = int32(1)
	v164 = int32(0)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 16, 4)))
	if v150 == v151 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v160 = base.B2i32(v158 == int32(-1))
	if v158 == int32(-1) {
		goto L45
	} else {
		goto L46
	}
L41:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 36, 4)))
	v155 = m.T0[v154].(func(*base.Module, int32) int32)(m, v103)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		v459 = v36
		goto L3
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v158 = v157
	goto L40
L44:
	;
	v158 = v155
	goto L40
L45:
	;
	v161 = int32(0)
	goto L47
L46:
	;
	v161 = v103
	goto L47
L47:
	;
	v163 = v160
	v164 = v161
	goto L36
L48:
	;
	goto L25
L49:
	;
	v168 = base.B2i32(v144 != v163)
	goto L51
L50:
	;
	v168 = int32(0)
	goto L51
L51:
	;
	if v168 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v171 = int32(1)
	if v165 == int32(0) {
		v190 = v171
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 16, 4)))
	if v201 == v202 {
		goto L72
	} else {
		goto L73
	}
L55:
	;
	if v164 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L56:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 16, 4)))
	if v174 == v175 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v182 != int32(-1) {
		goto L62
	} else {
		goto L63
	}
L58:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 36, 4)))
	v179 = m.T0[v178].(func(*base.Module, int32) int32)(m, v165)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		v459 = v36
		goto L3
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v182 = v181
	goto L57
L61:
	;
	v182 = v179
	goto L57
L62:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v190 = base.B2i32(v185 == int32(0))
	goto L55
L63:
	;
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v190 = v171
	goto L55
L65:
	;
	if v190 != 0 {
		goto L22
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 12, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 16, 4)))
	if v194 != v195 {
		goto L48
	} else {
		goto L69
	}
L68:
	;
	goto L21
L69:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 36, 4)))
	v199 = m.T0[v198].(func(*base.Module, int32) int32)(m, v164)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		v459 = v36
		goto L3
	} else {
		goto L70
	}
L70:
	;
	v346 = v199
	goto L23
L71:
	;
	if l6 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L72:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 36, 4)))
	v206 = m.T0[v205].(func(*base.Module, int32) int32)(m, v165)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		v459 = v36
		goto L3
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	v209 = v208
	goto L71
L75:
	;
	v209 = v206
	goto L71
L76:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 28, 4)))
	v214 = m.T0[v213].(func(*base.Module, int32, int32) int32)(m, l4, v209)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		v459 = v36
		goto L3
	} else {
		goto L79
	}
L77:
	;
	v216 = v209
	goto L78
L78:
	;
	v218 = v116 + int32(1)
	v227 = l2
	v228 = v35
	v230 = v112
	v232 = v114
	v238 = int32(0)
	goto L81
L79:
	;
	v216 = v214
	goto L78
L80:
	;
	if base.Ui32(v230+v232) < base.Ui32(int32(2)) {
		v103 = v164
		v112 = v230
		v114 = v232
		v116 = v218
		goto L24
	} else {
		goto L107
	}
L81:
	;
	if l3 == v227 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4))) = v244 + int32(4)
	goto L80
L83:
	;
	goto L82
L84:
	;
	if v238 == int32(0) {
		v103 = v164
		v112 = v230
		v114 = v232
		v116 = v218
		goto L24
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	if v251 != int32(1) {
		v288 = v230
		v289 = v232
		v290 = v238
		goto L90
	} else {
		goto L91
	}
L87:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 16, 4)))
	if v244 != v245 {
		goto L83
	} else {
		goto L88
	}
L88:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 40, 4)))
	v249 = m.T0[v248].(func(*base.Module, int32) int32)(m, v243)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		v459 = v36
		goto L3
	} else {
		goto L89
	}
L89:
	;
	goto L80
L90:
	;
	v227 = v227 + int32(12)
	v228 = v228 + int32(1)
	v230 = v288
	v232 = v289
	v238 = v290
	goto L81
L91:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	v257 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 11, 1))))
	if v257 < int32(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v260 = v256
	goto L94
L93:
	;
	v260 = v227
	goto L94
L94:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116<<(uint(int32(2))%32)+v260)), 0, 4)))
	if l6 != 0 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	v288 = v283
	v289 = v232 - int32(1)
	v290 = v284
	goto L90
L96:
	;
	v267 = v262
	goto L98
L97:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 28, 4)))
	v265 = m.T0[v264].(func(*base.Module, int32, int32) int32)(m, l4, v262)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		v459 = v36
		goto L3
	} else {
		goto L99
	}
L98:
	;
	if v267 == v216 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v267 = v265
	goto L98
L100:
	;
	v269 = int32(1)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4)))
	v271 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 11, 1))))
	if v271 < int32(0) {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	goto L102
L102:
	;
	v280 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v280)
	v283 = v230
	v284 = v238
	goto L95
L103:
	;
	v274 = v270
	goto L105
L104:
	;
	v274 = v271
	goto L105
L105:
	;
	if v274 != v218 {
		v288 = v230
		v289 = v232
		v290 = v269
		goto L90
	} else {
		goto L106
	}
L106:
	;
	v276 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v276)
	v283 = v230 + int32(1)
	v284 = v269
	goto L95
L107:
	;
	if l2 == l3 {
		v103 = v164
		v112 = v230
		v114 = v232
		v116 = v218
		goto L24
	} else {
		goto L108
	}
L108:
	;
	v308 = v35
	v309 = l2
	v311 = v230
	goto L109
L109:
	;
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 1))))
	if v321 != int32(2) {
		v339 = v311
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v103 = v164
	v112 = v339
	v114 = v232
	v116 = v218
	goto L24
L111:
	;
	v343 = v309 + int32(12)
	if v343 != l3 {
		v308 = v308 + int32(1)
		v309 = v343
		v311 = v339
		goto L109
	} else {
		goto L117
	}
L112:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(4))), 0, 4)))
	v329 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(11))), 0, 1))))
	if v329 < int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v332 = v326
	goto L115
L114:
	;
	v332 = v329
	goto L115
L115:
	;
	if v332 == v218 {
		v339 = v311
		goto L111
	} else {
		goto L116
	}
L116:
	;
	v334 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 1))) = uint8(v334)
	v339 = v311 - int32(1)
	goto L111
L117:
	;
	goto L110
L118:
	;
	goto L22
L119:
	;
	if v36 != 0 {
		goto L127
	} else {
		goto L128
	}
L120:
	;
	v360 = l2
	v369 = v35
	goto L123
L121:
	;
	v388 = l2
	goto L122
L122:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v406 | int32(4)
	v412 = v388
	goto L119
L123:
	;
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))))
	if v378 == int32(2) {
		v412 = v360
		goto L119
	} else {
		goto L125
	}
L124:
	;
	v388 = v384
	goto L122
L125:
	;
	v384 = v360 + int32(12)
	if v384 != l3 {
		v360 = v384
		v369 = v369 + int32(1)
		goto L123
	} else {
		goto L126
	}
L126:
	;
	goto L124
L127:
	;
	if v36 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L128:
	;
	goto L129
L129:
	;
	m.G0 = v23 + int32(112)
	return v412
L130:
	;
	goto L129
L131:
	;
	F_dlfree(m, v36)
	mBase = m.M
	goto L130
L132:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v433 == int32(0) {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v437 = F_malloc_usable_size(m, v36)
	mBase = m.M
	v440 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v437))
	goto L131
L134:
	;
	if v459 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L135:
	;
	goto L136
L136:
	;
	{
		m.ExcTag = uint32(v466)
		m.ExcVals[0] = uint64(v467)
		m.ExcPending = 1
	}
	goto L141
L137:
	;
	goto L136
L138:
	;
	F_dlfree(m, v459)
	mBase = m.M
	goto L137
L139:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v473 == int32(0) {
		goto L138
	} else {
		goto L140
	}
L140:
	;
	v477 = F_malloc_usable_size(m, v459)
	mBase = m.M
	v480 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v477))
	goto L138
L141:
	;
	return int32(0)
}
func F__ZNSt3__214__scan_keywordB8ne200100IPwPNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SC_SB_SB_RKT1_Rjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v207 int64
	_ = v207
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v346 int32
	_ = v346
	var v355 int32
	_ = v355
	var v356 int64
	_ = v356
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v369 int64
	_ = v369
	v7 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(112)
	m.G0 = v22
	goto L1
L1:
	;
	v26 = base.I32_div_s(l3-l2, int32(12))
	if base.Ui32(v26) < base.Ui32(int32(101)) {
		v34 = v22
		v35 = v7
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v355 = int32(m.ExcTag)
	v356 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	if v346 != 0 {
		goto L79
	} else {
		goto L80
	}
L4:
	;
	v36 = base.B2i32(l2 == l3)
	if v36 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v29 = F___wrap_malloc(m, v26)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		v346 = v7
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v29 != 0 {
		v34 = v29
		v35 = v29
		goto L4
	} else {
		goto L7
	}
L7:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		v346 = int32(0)
		goto L3
	} else {
		goto L8
	}
L8:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L9:
	;
	v45 = l2
	v46 = v34
	v50 = v26
	v51 = v7
	goto L12
L10:
	;
	v91 = v7
	v92 = v7
	goto L11
L11:
	;
	v110 = v91
	v111 = v92
	v115 = v7
	goto L21
L12:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(4))), 0, 4)))
	v65 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(11))), 0, 1))))
	if v65 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v91 = v74
	v92 = v73
	goto L11
L14:
	;
	v68 = v62
	goto L16
L15:
	;
	v68 = v65
	goto L16
L16:
	;
	if v68 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v69 = int32(1)
	goto L19
L18:
	;
	v69 = int32(2)
	goto L19
L19:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v69)
	v72 = base.B2i32(v68 == int32(0))
	v73 = v51 + v72
	v74 = v50 - v72
	v78 = v45 + int32(12)
	if v78 != l3 {
		v45 = v78
		v46 = v46 + int32(1)
		v50 = v74
		v51 = v73
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L13
L21:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v119 = base.B2i32(v118 == l1)
	if v110 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v121 = v119
	goto L25
L24:
	;
	v121 = int32(1)
	goto L25
L25:
	;
	if v121 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	if v118 == l1 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 28, 4)))
	v216 = m.T0[v215].(func(*base.Module, int32, int32) int32)(m, l4, v213)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		v346 = v35
		goto L3
	} else {
		goto L47
	}
L29:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v122 | int32(2)
	goto L31
L30:
	;
	goto L31
L31:
	;
	if v36 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v35 != 0 {
		goto L40
	} else {
		goto L41
	}
L33:
	;
	v130 = l2
	v137 = v34
	goto L36
L34:
	;
	v157 = l2
	goto L35
L35:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v174 | int32(4)
	v180 = v157
	goto L32
L36:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	if v147 == int32(2) {
		v180 = v130
		goto L32
	} else {
		goto L38
	}
L37:
	;
	v157 = v153
	goto L35
L38:
	;
	v153 = v130 + int32(12)
	if v153 != l3 {
		v130 = v153
		v137 = v137 + int32(1)
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	if v35 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	goto L42
L42:
	;
	m.G0 = v22 + int32(112)
	return v180
L43:
	;
	goto L42
L44:
	;
	F_dlfree(m, v35)
	mBase = m.M
	goto L43
L45:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v200 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v204 = F_malloc_usable_size(m, v35)
	mBase = m.M
	v207 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v204))
	goto L44
L47:
	;
	v219 = v115 + int32(1)
	v227 = l2
	v228 = v34
	v232 = v110
	v233 = v111
	v238 = int32(0)
	goto L48
L48:
	;
	if l3 == v227 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	if v238 == int32(0) {
		v110 = v232
		v111 = v233
		v115 = v219
		goto L21
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	if v293 != int32(1) {
		v329 = v232
		v330 = v233
		v331 = v238
		goto L65
	} else {
		goto L66
	}
L53:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v243 + int32(4)
	if base.Ui32(v232+v233) < base.Ui32(int32(2)) {
		v110 = v232
		v111 = v233
		v115 = v219
		goto L21
	} else {
		goto L54
	}
L54:
	;
	if l2 == l3 {
		v110 = v232
		v111 = v233
		v115 = v219
		goto L21
	} else {
		goto L55
	}
L55:
	;
	v256 = v34
	v257 = l2
	v262 = v233
	goto L56
L56:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
	if v269 != int32(2) {
		v287 = v262
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v110 = v232
	v111 = v287
	v115 = v219
	goto L21
L58:
	;
	v291 = v257 + int32(12)
	if v291 != l3 {
		v256 = v256 + int32(1)
		v257 = v291
		v262 = v287
		goto L56
	} else {
		goto L64
	}
L59:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(4))), 0, 4)))
	v277 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(11))), 0, 1))))
	if v277 < int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v280 = v274
	goto L62
L61:
	;
	v280 = v277
	goto L62
L62:
	;
	if v280 == v219 {
		v287 = v262
		goto L58
	} else {
		goto L63
	}
L63:
	;
	v282 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))) = uint8(v282)
	v287 = v262 - int32(1)
	goto L58
L64:
	;
	goto L57
L65:
	;
	v227 = v227 + int32(12)
	v228 = v228 + int32(1)
	v232 = v329
	v233 = v330
	v238 = v331
	goto L48
L66:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	v299 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 11, 1))))
	if v299 < int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v329 = v232 - int32(1)
	v330 = v324
	v331 = v325
	goto L65
L68:
	;
	v302 = v298
	goto L70
L69:
	;
	v302 = v227
	goto L70
L70:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115<<(uint(int32(2))%32)+v302)), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 28, 4)))
	v307 = m.T0[v306].(func(*base.Module, int32, int32) int32)(m, l4, v304)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		v346 = v35
		goto L3
	} else {
		goto L71
	}
L71:
	;
	if v307 == v216 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v310 = int32(1)
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4)))
	v312 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 11, 1))))
	if v312 < int32(0) {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	goto L74
L74:
	;
	v321 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v321)
	v324 = v233
	v325 = v238
	goto L67
L75:
	;
	v315 = v311
	goto L77
L76:
	;
	v315 = v312
	goto L77
L77:
	;
	if v315 != v219 {
		v329 = v232
		v330 = v233
		v331 = v310
		goto L65
	} else {
		goto L78
	}
L78:
	;
	v317 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v317)
	v324 = v233 + int32(1)
	v325 = v310
	goto L67
L79:
	;
	if v346 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L80:
	;
	goto L81
L81:
	;
	{
		m.ExcTag = uint32(v355)
		m.ExcVals[0] = uint64(v356)
		m.ExcPending = 1
	}
	goto L86
L82:
	;
	goto L81
L83:
	;
	F_dlfree(m, v346)
	mBase = m.M
	goto L82
L84:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v362 == int32(0) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v366 = F_malloc_usable_size(m, v346)
	mBase = m.M
	v369 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v366))
	goto L83
L86:
	;
	return int32(0)
}
func F__ZNSt3__214__split_bufferIPPh12ut_allocatorIS2_Lb1EEE12emplace_backIJS2_EEEvDpOT_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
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
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int64
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v14 != v15 {
		v172 = v14
		v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = v181
		v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v183 + int32(4)
		return
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if base.Ui32(v18) < base.Ui32(v17) {
			v20 = v14 - v17
			v22 = int32(2)
			v27 = base.I32_div_s((v17-v18)>>(uint(v22)%32)+int32(1), int32(-2))
			v29 = v27 << (uint(v22) % 32)
			v30 = v17 + v29
			if v17 != v14 {
				if v20 != 0 {
					base.MemoryCopy(m, v30, v17, v20)
				} else {
				}
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v34 = v33
			} else {
				v34 = v17
			}
			v35 = v30 + v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v34 + v29
			v172 = v35
			v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = v181
			v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v183 + int32(4)
			return
		} else {
			v39 = int32(1)
			if v18 == v14 {
				v44 = v39
			} else {
				v44 = (v14 - v18) >> (uint(v39) % 32)
			}
			v45 = F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb(m, v44)
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return
			} else {
				v52 = v45 + v44&int32(-4)
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v53 == v54 {
					v139 = v52
				} else {
					v56 = v53 - v54
					v57 = v52 + v56
					v59 = v56 - int32(4)
					if base.Ui32(v59) < base.Ui32(int32(44)) {
						v104 = v52
						v105 = v54
						v117 = v104
						v118 = v105
						for {
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v128
							v130 = int32(4)
							v133 = v117 + v130
							if v133 != v57 {
								v117 = v133
								v118 = v118 + v130
								continue
							} else {
								break
							}
							break
						}
						v139 = v57
					} else {
						if base.Ui32(int32(-16)) < base.Ui32(v54-(v44&int32(-4)+v45)) {
							v104 = v52
							v105 = v54
							v117 = v104
							v118 = v105
							for {
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v128
								v130 = int32(4)
								v133 = v117 + v130
								if v133 != v57 {
									v117 = v133
									v118 = v118 + v130
									continue
								} else {
									break
								}
								break
							}
							v139 = v57
						} else {
							v68 = int32(2)
							v71 = int32(base.Ui32(v59)>>(uint(v68)%32)) + int32(1)
							v73 = v71 & int32(2147483644)
							v75 = v73 << (uint(v68) % 32)
							v83 = v54
							v84 = v52
							v88 = v73
							for {
								v91 = int32(0)
								base.Simd_p_fx0(m, v83, v84)
								v95 = int32(16)
								v100 = v88 - int32(4)
								if v100 != 0 {
									v83 = v83 + v95
									v84 = v84 + v95
									v88 = v100
									continue
								} else {
									break
								}
								break
							}
							if v73 == v71 {
								v139 = v57
							} else {
								v104 = v75 + v52
								v105 = v54 + v75
								v117 = v104
								v118 = v105
								for {
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v128
									v130 = int32(4)
									v133 = v117 + v130
									if v133 != v57 {
										v117 = v133
										v118 = v118 + v130
										continue
									} else {
										break
									}
									break
								}
								v139 = v57
							}
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v45 + v44<<(uint(int32(2))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v139
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v52
				v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v45
				if v151 == int32(0) {
					v172 = v139
				} else {
					if v151 == int32(0) {
					} else {
						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v158 == int32(0) {
						} else {
							v162 = F_malloc_usable_size(m, v151)
							mBase = m.M
							v165 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v162))
						}
					}
					F_dlfree(m, v151)
					mBase = m.M
					v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v172 = v167
				}
				v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = v181
				v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v183 + int32(4)
				return
			}
		}
	}
}
