package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL16add_keyword_pathP6StringPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	v7 = m.G0
	v9 = v7 - int32(528)
	m.G0 = v9
	v11 = int32(512)
	if (v9^l2)&int32(3) != 0 {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	v187 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 511, 1))) = uint8(v187)
	v192 = F_strlen(m, v9)
	mBase = m.M
	v199 = v192 + int32(1)
	goto L53
L2:
	;
	if v178 != 0 {
		goto L47
	} else {
		goto L48
	}
L3:
	;
	v178 = int32(0)
	v180 = v171
	goto L2
L4:
	;
	v152 = v144
	v153 = v145
	v154 = v146
	goto L41
L5:
	;
	if v134 == int32(0) {
		v171 = v135
		goto L3
	} else {
		goto L40
	}
L6:
	;
	v134 = v11
	v135 = v9
	v136 = l2
	goto L5
L7:
	;
	goto L8
L8:
	;
	if l2&int32(3) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v98 == int32(0) {
		v171 = v96
		goto L3
	} else {
		goto L31
	}
L10:
	;
	v95 = v11
	v96 = v9
	v97 = l2
	v98 = int32(1)
	goto L9
L11:
	;
	goto L12
L12:
	;
	goto L14
L14:
	;
	goto L15
L15:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v28)
	if v28 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v178 = v11
	v180 = v9
	goto L2
L17:
	;
	goto L18
L18:
	;
	v32 = int32(1)
	v33 = v9 + v32
	v35 = int32(511)
	v39 = l2 + v32
	if v39&int32(3) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v95 = v35
	v96 = v33
	v97 = v39
	v98 = int32(1)
	goto L9
L20:
	;
	goto L21
L21:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v46)
	if v46 == int32(0) {
		v178 = v35
		v180 = v33
		goto L2
	} else {
		goto L22
	}
L22:
	;
	v50 = int32(2)
	v51 = v9 + v50
	v53 = int32(510)
	v57 = l2 + v50
	if v57&int32(3) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v95 = v53
	v96 = v51
	v97 = v57
	v98 = int32(1)
	goto L9
L24:
	;
	goto L25
L25:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v64)
	if v64 == int32(0) {
		v178 = v53
		v180 = v51
		goto L2
	} else {
		goto L26
	}
L26:
	;
	v68 = int32(3)
	v69 = v9 + v68
	v71 = int32(509)
	v75 = l2 + v68
	if v75&v68 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v95 = v71
	v96 = v69
	v97 = v75
	v98 = int32(1)
	goto L9
L28:
	;
	goto L29
L29:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v82)
	if v82 == int32(0) {
		v178 = v71
		v180 = v69
		goto L2
	} else {
		goto L30
	}
L30:
	;
	v86 = int32(4)
	v95 = int32(508)
	v96 = v9 + v86
	v97 = l2 + v86
	v98 = int32(1)
	goto L9
L31:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	if v102 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v178 = v95
	v180 = v96
	goto L2
L33:
	;
	goto L34
L34:
	;
	if base.Ui32(v95) < base.Ui32(int32(4)) {
		v134 = v95
		v135 = v96
		v136 = v97
		goto L5
	} else {
		goto L35
	}
L35:
	;
	v109 = v95
	v110 = v96
	v111 = v97
	goto L36
L36:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v119 = int32(-2139062144)
	if (int32(16843008)-v116|v116)&v119 != v119 {
		v144 = v109
		v145 = v110
		v146 = v111
		goto L4
	} else {
		goto L38
	}
L37:
	;
	v134 = v129
	v135 = v125
	v136 = v127
	goto L5
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v116
	v124 = int32(4)
	v125 = v110 + v124
	v127 = v111 + v124
	v129 = v109 - v124
	if base.Ui32(int32(3)) < base.Ui32(v129) {
		v109 = v129
		v110 = v125
		v111 = v127
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v144 = v134
	v145 = v135
	v146 = v136
	goto L4
L41:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))) = uint8(v158)
	if v158 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v171 = v163
	goto L3
L43:
	;
	v178 = v152
	v180 = v153
	goto L2
L44:
	;
	goto L45
L45:
	;
	v162 = int32(1)
	v163 = v153 + v162
	v167 = v152 - v162
	if v167 != 0 {
		v152 = v167
		v153 = v163
		v154 = v154 + v162
		goto L41
	} else {
		goto L46
	}
L46:
	;
	goto L42
L47:
	;
	base.MemoryFill(m, v180, int32(0), v178)
	goto L49
L48:
	;
	goto L49
L49:
	;
	goto L1
L50:
	;
	v256 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 527, 1))) = uint8(v256)
	v261 = F__ZN6String6appendEPKcm(m, l0, v9+int32(527), int32(1))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L73
	} else {
		goto L74
	}
L51:
	;
	if v211 == int32(0) {
		goto L50
	} else {
		goto L57
	}
L52:
	;
	goto L51
L53:
	;
	v201 = int32(0)
	if v199 == v201 {
		v211 = v201
		goto L52
	} else {
		goto L55
	}
L54:
	;
	v211 = v206
	goto L52
L55:
	;
	v205 = v199 - int32(1)
	v206 = v205 + v9
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))))
	if v207 != int32(47) {
		v199 = v205
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	v214 = int32(35)
	v215 = F___strchrnul(m, v211, v214)
	mBase = m.M
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
	if v217 == v214 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if v221 == int32(0) {
		goto L50
	} else {
		goto L62
	}
L59:
	;
	v221 = v215
	goto L61
L60:
	;
	v221 = int32(0)
	goto L61
L61:
	;
	goto L58
L62:
	;
	v226 = v221
	goto L63
L63:
	;
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 1, 1))))
	if v230|int32(32) != int32(112) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L50
L65:
	;
	v242 = int32(35)
	v243 = F___strchrnul(m, v226+int32(1), v242)
	mBase = m.M
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	if v245 == v242 {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 2, 1))))
	if v235 != int32(35) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v238 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))) = uint8(v238)
	goto L50
L68:
	;
	if v249 != 0 {
		v226 = v249
		goto L63
	} else {
		goto L72
	}
L69:
	;
	v249 = v243
	goto L71
L70:
	;
	v249 = int32(0)
	goto L71
L71:
	;
	goto L68
L72:
	;
	goto L64
L73:
	;
	return int32(0)
L74:
	;
	v265 = F_strlen(m, l1)
	mBase = m.M
	v266 = F__ZN6String6appendEPKcm(m, l0, l1, v265)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v270 = F__ZN6String6appendEPKcm(m, l0, int32(8926616), int32(3))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L73
	} else {
		goto L76
	}
L76:
	;
	v272 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 527, 1))) = uint8(v272)
	v277 = F__ZN6String6appendEPKcm(m, l0, v9+int32(527), int32(1))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L73
	} else {
		goto L77
	}
L77:
	;
	v279 = F_strlen(m, v9)
	mBase = m.M
	v280 = F__ZN6String23append_for_single_quoteEPKcm(m, l0, v9, v279)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L73
	} else {
		goto L78
	}
L78:
	;
	v282 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 527, 1))) = uint8(v282)
	v287 = F__ZN6String6appendEPKcm(m, l0, v9+int32(527), int32(1))
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L73
	} else {
		goto L79
	}
L79:
	;
	m.G0 = v9 + int32(528)
	return v287 + (v280 + (v277 + (v266 + v261)))
}
func F__ZL16check_charset_dbP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v5 = int32(1)
	v6 = F__ZL13check_charsetP7sys_varP3THDP7set_var(m, l2, l1, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v21 = v5
			return v21
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			if v10 != 0 {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 348, 4)))
				v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v10)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int32(0)
				} else {
					if v13 != 0 {
						v21 = v5
					} else {
						v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						if v16 != 0 {
							v21 = int32(0)
						} else {
							v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10124, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v18
							v21 = int32(0)
						}
					}
					return v21
				}
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10124, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v18
				v21 = int32(0)
				return v21
			}
		}
	}
}
func F__ZL16create_key_infosP3THDPKhS2_jP6st_keyjPjP11TABLE_SHAREjS4_P19st_mysql_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v435 int32
	_ = v435
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v543 int32
	_ = v543
	var v585 int32
	_ = v585
	v12 = int32(0)
	if l3 == v12 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v585
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = v435
	v450 = l2 - v425
	if base.Ui32(l8) < base.Ui32(v450) {
		goto L81
	} else {
		goto L82
	}
L3:
	;
	v30 = F_alloc_root(m, l7+int32(68), l8)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	base.MemoryFill(m, l9, int32(0), int32(120))
	if l5 != 0 {
		goto L14
	} else {
		goto L15
	}
L6:
	;
	return int32(0)
L7:
	;
	if v30 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(1)
L9:
	;
	goto L10
L10:
	;
	if l8 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	base.MemoryFill(m, v30, int32(0), l8)
	goto L13
L12:
	;
	goto L13
L13:
	;
	base.MemoryFill(m, l9, int32(0), int32(120))
	v425 = l1
	v435 = v30
	goto L2
L14:
	;
	v48 = int32(9)
	goto L16
L15:
	;
	v48 = int32(7)
	goto L16
L16:
	;
	v50 = l7 + int32(68)
	v52 = l3 * int32(120)
	v58 = l1
	v61 = l4
	v68 = v12
	v70 = v12
	v72 = v12
	v75 = v12
	v76 = v12
	goto L17
L17:
	;
	if base.B2i32(base.Ui32(l5) < base.Ui32(int32(3))) == int32(0) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	if base.Ui32(v410) <= base.Ui32(v174) {
		v425 = v340
		v435 = v410
		goto L2
	} else {
		goto L80
	}
L19:
	;
	if v76 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L20:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v104 ^ int32(1)
	v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 2, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4))) = v108
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4))) = v110
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 5, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 64, 4))) = v112
	v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 6, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4))) = v114
	if v112 != int32(7) {
		v124 = v85
		goto L19
	} else {
		goto L28
	}
L21:
	;
	v85 = v58 + int32(8)
	if base.Ui32(v85) < base.Ui32(l2) {
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v90 = v58 + int32(4)
	if base.Ui32(l2) <= base.Ui32(v90) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	return int32(1)
L25:
	;
	return int32(1)
L26:
	;
	goto L27
L27:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v94 ^ int32(1)
	v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4))) = v98
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 3, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 64, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4))) = v100
	v124 = v90
	goto L19
L28:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3732, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3732, 4))) = v118 + int32(1)
	v124 = v85
	goto L19
L29:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 16, 4)))
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 720, 1))))
	if v131 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v170 = v61
	v171 = v68
	v172 = v70
	v174 = v72
	v175 = v75
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 80, 4))) = v172
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 72, 4))) = v171
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 16, 4)))
	if v178 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L32:
	;
	v132 = v128 * (l3 - int32(1))
	goto L34
L33:
	;
	v132 = int32(0)
	goto L34
L34:
	;
	v133 = v127 + v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v133
	v135 = int32(1)
	v138 = v133*int32(28) + v52
	v140 = F_alloc_root(m, v50, v138+l8)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L6
	} else {
		goto L35
	}
L35:
	;
	if v140 == int32(0) {
		v585 = v135
		goto L1
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 260, 4))) = v140
	v145 = int32(120)
	base.MemoryCopy(m, v140, l9, v145)
	v148 = v138 - v145
	if v148 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	base.MemoryFill(m, v140+int32(120), int32(0), v148)
	goto L39
L38:
	;
	goto L39
L39:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v156 = F_alloc_root(m, v50, v153<<(uint(int32(2))%32))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L6
	} else {
		goto L40
	}
L40:
	;
	if v156 == int32(0) {
		v585 = v135
		goto L1
	} else {
		goto L41
	}
L41:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v162 = v160 << (uint(int32(2)) % 32)
	if v162 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	base.MemoryFill(m, v156, int32(0), v162)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v165 = v140 + v52
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v170 = v140
	v171 = v165
	v172 = v156
	v174 = v165 + v166*int32(28)
	v175 = v128
	goto L31
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 36, 4))) = int32(0)
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 24, 4))) = v366
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4))) = v368
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 64, 4)))
	if v370 == int32(5) {
		goto L69
	} else {
		goto L70
	}
L46:
	;
	v340 = v124
	v350 = v171
	v352 = v172
	goto L45
L47:
	;
	goto L48
L48:
	;
	if l5 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v182 = v124
	v192 = v171
	v193 = v178
	v194 = v172
	goto L52
L50:
	;
	goto L51
L51:
	;
	v258 = v124
	v268 = v171
	v269 = v178
	v270 = v172
	goto L59
L52:
	;
	v206 = int32(1)
	if base.Ui32(v174) <= base.Ui32(v192) {
		v585 = v206
		goto L1
	} else {
		goto L54
	}
L53:
	;
	v340 = v254
	v350 = v252
	v352 = v215
	goto L45
L54:
	;
	if base.Ui32(l2) <= base.Ui32(v182+v48) {
		v585 = v206
		goto L1
	} else {
		goto L55
	}
L55:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 64, 4)))
	switch v210 - int32(5) {
	case 0, 2:
		v215 = v194
		goto L56
	default:
		goto L57
	}
L56:
	;
	v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 2))))
	v220 = v218 & int32(16383)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(22))), 0, 2))) = uint16(v220)
	v222 = int32(4)
	v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+int32(2))), 0, 2))))
	v227 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v222)), 0, 4))) = v226 - v227
	v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+int32(5))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(20))), 0, 2))) = uint16(v234)
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v222)), 0, 1))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(24))), 0, 2))) = uint16(v240)
	v246 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+int32(7))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(16))), 0, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(12))), 0, 4))) = v246
	v252 = v192 + int32(28)
	v254 = v182 + int32(9)
	v256 = v193 - v227
	if v256 != 0 {
		v182 = v254
		v192 = v252
		v193 = v256
		v194 = v215
		goto L52
	} else {
		goto L58
	}
L57:
	;
	v215 = v194 + int32(4)
	goto L56
L58:
	;
	goto L53
L59:
	;
	v282 = int32(1)
	if base.Ui32(v174) <= base.Ui32(v268) {
		v585 = v282
		goto L1
	} else {
		goto L61
	}
L60:
	;
	v340 = v336
	v350 = v334
	v352 = v291
	goto L45
L61:
	;
	if base.Ui32(l2) <= base.Ui32(v258+v48) {
		v585 = v282
		goto L1
	} else {
		goto L62
	}
L62:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 64, 4)))
	switch v286 - int32(5) {
	case 0, 2:
		v291 = v270
		goto L63
	default:
		goto L64
	}
L63:
	;
	v294 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 2))))
	v296 = v294 & int32(16383)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+int32(22))), 0, 2))) = uint16(v296)
	v298 = int32(4)
	v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+int32(2))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+v298)), 0, 4))) = v302 - int32(1)
	v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+int32(5))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+int32(20))), 0, 2))) = uint16(v310)
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v298)), 0, 1))))
	v316 = v268 + int32(24)
	v317 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 2))) = uint16(v317)
	v320 = v268 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4))) = v314
	if base.Ui32(int32(129)) <= base.Ui32(v314) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v291 = v270 + int32(4)
	goto L63
L65:
	;
	v324 = int32(128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 2))) = uint16(v324)
	v327 = v314 & int32(127)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4))) = v327
	v329 = v327
	goto L67
L66:
	;
	v329 = v314
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+int32(16))), 0, 4))) = v329
	v334 = v268 + int32(28)
	v336 = v258 + int32(7)
	v338 = v269 - int32(1)
	if v338 != 0 {
		v258 = v336
		v268 = v334
		v269 = v338
		v270 = v291
		goto L59
	} else {
		goto L68
	}
L68:
	;
	goto L60
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 12, 4))) = int32(8)
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 656, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 656, 4))) = v375 + int32(1)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 64, 4)))
	v384 = v350 + int32(28)
	v385 = v381
	v386 = v352 + int32(4)
	goto L71
L70:
	;
	v384 = v350
	v385 = v370
	v386 = v352
	goto L71
L71:
	;
	if v385 != int32(7) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 644, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 644, 4))) = v389 + int32(1)
	goto L74
L73:
	;
	goto L74
L74:
	;
	if v76 == int32(0) {
		v410 = v384
		v411 = v386
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 656, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 656, 4))) = v412 + v413
	v419 = v76 + int32(1)
	if v419 != l3 {
		v58 = v340
		v61 = v170 + int32(120)
		v68 = v410
		v70 = v411
		v72 = v174
		v75 = v175
		v76 = v419
		goto L17
	} else {
		goto L79
	}
L76:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 720, 1))))
	if v395 != int32(1) {
		v410 = v384
		v411 = v386
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))))
	if v398&int32(1) != 0 {
		v410 = v384
		v411 = v386
		goto L75
	} else {
		goto L78
	}
L78:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 656, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 656, 4))) = v401 + v175
	v410 = v384 + v175*int32(28)
	v411 = v386 + v175<<(uint(int32(2))%32)
	goto L75
L79:
	;
	goto L18
L80:
	;
	return int32(1)
L81:
	;
	v452 = l8
	goto L83
L82:
	;
	v452 = v450
	goto L83
L83:
	;
	if v452 == int32(0) {
		v470 = v435
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4)))
	v475 = v470 - v474
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 4, 4))) = v475
	if base.Ui32(v452) <= base.Ui32(v475) {
		goto L91
	} else {
		goto L92
	}
L85:
	;
	goto L84
L86:
	;
	v456 = v435
	v457 = v425
	v458 = v452
	goto L87
L87:
	;
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 1))) = uint8(v460)
	if v460 == int32(0) {
		v470 = v456
		goto L85
	} else {
		goto L89
	}
L88:
	;
	v470 = v465
	goto L85
L89:
	;
	v464 = int32(1)
	v465 = v456 + v464
	v469 = v458 - v464
	if v469 != 0 {
		v456 = v465
		v457 = v457 + v464
		v458 = v469
		goto L87
	} else {
		goto L90
	}
L90:
	;
	goto L88
L91:
	;
	return int32(1)
L92:
	;
	goto L93
L93:
	;
	v481 = v475 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 4, 4))) = v481
	if l3 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 260, 4)))
	v489 = l3
	v499 = v487
	v500 = v425 + v481
	v503 = l8 - v481
	goto L97
L95:
	;
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 648, 4))) = l3
	v585 = int32(0)
	goto L1
L97:
	;
	v513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 1, 1))))
	if v513&int32(16) != 0 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L96
L99:
	;
	v516 = int32(1)
	v518 = v500 + int32(2)
	if base.Ui32(l2) <= base.Ui32(v518) {
		v585 = v516
		goto L1
	} else {
		goto L102
	}
L100:
	;
	v536 = v500
	v538 = v503
	goto L101
L101:
	;
	v543 = v489 - int32(1)
	if v543 != 0 {
		v489 = v543
		v499 = v499 + int32(120)
		v500 = v536
		v503 = v538
		goto L97
	} else {
		goto L106
	}
L102:
	;
	v521 = v499 + int32(104)
	v522 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 4))) = v522
	if base.Ui32(l2) <= base.Ui32(v518+v522) {
		v585 = v516
		goto L1
	} else {
		goto L103
	}
L103:
	;
	if base.Ui32(v503) < base.Ui32(v522) {
		v585 = v516
		goto L1
	} else {
		goto L104
	}
L104:
	;
	v529 = F_strmake_root(m, l7+int32(68), v518, v522)
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L6
	} else {
		goto L105
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499+int32(100))), 0, 4))) = v529
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 4)))
	v536 = v518 + v532
	v538 = v503 - v532
	goto L101
L106:
	;
	goto L98
}
func F__ZL16delete_log_filesv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int64
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v90 int64
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v121 int64
	_ = v121
	var v126 int32
	_ = v126
	var v127 int64
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v145 int64
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int64
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v180 int64
	_ = v180
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v12 = int32(1)
	goto L1
L1:
	;
	goto L3
L3:
	;
	if base.Ui32(v12) < base.Ui32(int32(102)) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v148 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 43, 1))))
	if v148 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L5:
	;
	v126 = int32(m.ExcTag)
	v127 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	v130 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 19, 1))))
	if v130 < int32(0) {
		goto L54
	} else {
		goto L55
	}
L6:
	;
	v75 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))))
	if v75 < int32(0) {
		goto L33
	} else {
		goto L34
	}
L7:
	;
	goto L10
L8:
	;
	goto L9
L9:
	;
	m.G0 = v7 + int32(48)
	return
L10:
	;
	F__ZNSt3__29to_stringEj(m, v7+int32(8), v12)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	v21 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 19, 1))))
	F__Z17get_log_file_pathPKc(m, v7+int32(20), int32(16875136))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L5
	} else {
		goto L14
	}
L12:
	;
	goto L5
L13:
	;
	goto L11
L14:
	;
	goto L15
L15:
	;
	if v21 < int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v50 = int32(m.ExcTag)
	v51 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	v54 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))))
	if v54 < int32(0) {
		goto L26
	} else {
		goto L27
	}
L18:
	;
	v33 = v20
	goto L20
L19:
	;
	v33 = v7 + int32(8)
	goto L20
L20:
	;
	v34 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, v7+int32(20), v33)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v36 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 11, 1))))
	if int32(0) <= v36 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v39
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 8))) = v41
	goto L6
L23:
	;
	goto L24
L24:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v7+int32(32), v45, v46)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L17
	} else {
		goto L25
	}
L25:
	;
	goto L6
L26:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
	if v58 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L28
L28:
	;
	{
		m.ExcTag = uint32(v50)
		m.ExcVals[0] = uint64(v51)
		m.ExcPending = 1
	}
	goto L5
L29:
	;
	goto L28
L30:
	;
	F_dlfree(m, v58)
	mBase = m.M
	goto L29
L31:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v62 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v66 = F_malloc_usable_size(m, v58)
	mBase = m.M
	v69 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v66))
	goto L30
L33:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
	if v79 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	goto L40
L36:
	;
	goto L35
L37:
	;
	F_dlfree(m, v79)
	mBase = m.M
	goto L36
L38:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v83 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v87 = F_malloc_usable_size(m, v79)
	mBase = m.M
	v90 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v87))
	goto L37
L40:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
	v95 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 43, 1))))
	if v95 < int32(0) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L4
L42:
	;
	v102 = int32(m.ExcTag)
	v103 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	v106 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 43, 1))))
	if v106 < int32(0) {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	v98 = v92
	goto L45
L44:
	;
	v98 = v7 + int32(32)
	goto L45
L45:
	;
	v100 = F__Z29os_file_delete_if_exists_funcPKcPb(m, v98, int32(0))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L42
	} else {
		goto L46
	}
L46:
	;
	goto L41
L47:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
	if v110 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	goto L49
L49:
	;
	{
		m.ExcTag = uint32(v102)
		m.ExcVals[0] = uint64(v103)
		m.ExcPending = 1
	}
	goto L5
L50:
	;
	goto L49
L51:
	;
	F_dlfree(m, v110)
	mBase = m.M
	goto L50
L52:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v114 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v118 = F_malloc_usable_size(m, v110)
	mBase = m.M
	v121 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v118))
	goto L51
L54:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	if v134 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	goto L56
L56:
	;
	{
		m.ExcTag = uint32(v126)
		m.ExcVals[0] = uint64(v127)
		m.ExcPending = 1
	}
	goto L61
L57:
	;
	goto L56
L58:
	;
	F_dlfree(m, v134)
	mBase = m.M
	goto L57
L59:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v138 == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v142 = F_malloc_usable_size(m, v134)
	mBase = m.M
	v145 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v142))
	goto L58
L61:
	;
	return
L62:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
	if v152 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	goto L64
L64:
	;
	v165 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 19, 1))))
	if v165 < int32(0) {
		goto L69
	} else {
		goto L70
	}
L65:
	;
	goto L64
L66:
	;
	F_dlfree(m, v152)
	mBase = m.M
	goto L65
L67:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v156 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v160 = F_malloc_usable_size(m, v152)
	mBase = m.M
	v163 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v160))
	goto L66
L69:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	if v169 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	goto L71
L71:
	;
	v12 = v12 + int32(1)
	goto L1
L72:
	;
	goto L71
L73:
	;
	F_dlfree(m, v169)
	mBase = m.M
	goto L72
L74:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v173 == int32(0) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v177 = F_malloc_usable_size(m, v169)
	mBase = m.M
	v180 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v177))
	goto L73
}
func F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749912, 0, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32) int32)(m, int32(1), l7)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v27 = v14 - (v19+int32(15))&int32(-16)
		m.G0 = v27
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v30 = int32(16)
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749916, 0, 4)))
		v35 = m.T0[v34].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v27, l4, v30, l5, v30, l6, int32(1), l7)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			if v35 == int32(0) {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749920, 0, 4)))
				v43 = m.T0[v42].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v27, l0, l1, l2, v14+int32(12))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v29 - v45
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749924, 0, 4)))
					v53 = m.T0[v52].(func(*base.Module, int32, int32, int32) int32)(m, v27, l2+v45, v14+int32(8))
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v55 + v56
						if v43 != 0 {
							v59 = v43
						} else {
							v59 = v53
						}
						v61 = v59
						m.G0 = v14 + int32(16)
						return v61
					}
				}
			} else {
				v61 = v35
				m.G0 = v14 + int32(16)
				return v61
			}
		}
	}
}
func F__ZL16fill_half_circleP23Gcalc_shape_transporterdddd(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) int32 {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v33 float64
	_ = v33
	var v34 float64
	_ = v34
	var v36 float64
	_ = v36
	var v37 int32
	_ = v37
	var v41 float64
	_ = v41
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	v23 = int32(63)
	v24 = int32(1)
	v25 = int32(16435832)
	v26 = int32(16436328)
	goto L1
L1:
	;
	if base.Ui32(v24) <= base.Ui32(int32(32)) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return base.B2i32(v51 != int32(0))
L3:
	;
	v41 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37<<(uint(int32(3))%32))), 16436080, 8)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 28, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32, float64, float64) int32)(m, l0, base.F64_add(l1, base.F64_sub(base.F64_mul(l3, v36), base.F64_mul(l4, v41))), base.F64_add(l2, base.F64_add(base.F64_mul(l3, v41), base.F64_mul(l4, v36))))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v33 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
	v36 = v33
	v37 = v24
	goto L3
L5:
	;
	goto L6
L6:
	;
	v34 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
	v36 = base.F64_neg(v34)
	v37 = v23
	goto L3
L7:
	;
	return int32(0)
L8:
	;
	if v51 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v57 = int32(8)
	v61 = int32(1)
	if v23 != int32(2) {
		v23 = v23 - v61
		v24 = v24 + v61
		v25 = v25 + v57
		v26 = v26 - v57
		goto L1
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L2
L12:
	;
	goto L11
}
func F__ZL16join_read_systemP13st_join_table(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 472, 4)))
	if v6&int32(1) != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 684, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 300, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32, int32, int32) int32)(m, v9, v10, v12)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v15 == int32(0) {
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 367, 1))))
				if v23 != 0 {
					v24 = int32(456)
				} else {
					v24 = int32(448)
				}
				v25 = v9 + v24
				v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8))) = v26 + int64(1)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
				v31 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 472, 4))) = v31
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 424, 4)))
				if v34 == v31 {
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 40, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 4)))
					base.MemoryCopy(m, v37, v38, v34)
				}
				v93 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 506, 1))) = uint8(v93)
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 472, 4)))
				if v97 != 0 {
					v98 = int32(-1)
				} else {
					v98 = v93
				}
				v99 = v98
				return v99
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 472, 4))) = int32(2)
				if v15 != int32(137) {
					v45 = F__Z12report_errorP5TABLEi(m, v5, v15)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						return v45
					}
				} else {
					v48 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 514, 1))) = uint8(v48)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 506, 1))) = uint8(v48)
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 472, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 472, 4))) = v53 | int32(32)
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 576, 4)))
					if v58 == int32(0) {
					} else {
						if v58 == int32(0) {
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 188, 4)))
							base.MemoryFill(m, v63, int32(255), v58)
						}
					}
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 424, 4)))
					if v67 != 0 {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 288, 4)))
						base.MemoryCopy(m, v68, v69, v67)
					} else {
					}
					v71 = int32(-1)
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 576, 4)))
					if v73 == int32(0) {
						v99 = v71
						return v99
					} else {
						if v73 == int32(0) {
							v99 = v71
							return v99
						} else {
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 188, 4)))
							base.MemoryFill(m, v78, int32(255), v73)
							return int32(-1)
						}
					}
				}
			}
		}
	} else {
		if v6 != 0 {
		} else {
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 424, 4)))
			if v84 == int32(0) {
			} else {
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 4)))
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 40, 4)))
				base.MemoryCopy(m, v87, v88, v84)
			}
		}
		v93 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 506, 1))) = uint8(v93)
		v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 472, 4)))
		if v97 != 0 {
			v98 = int32(-1)
		} else {
			v98 = v93
		}
		v99 = v98
		return v99
	}
}
func F__ZL16rbt_balance_treePK8ib_rbt_tP13ib_rbt_node_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if l1 == v11 {
		v133 = v11
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(1)
	return
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v14 != 0 {
		v133 = v11
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = l1
	v19 = v13
	goto L4
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v22 == v19 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v133 = v124
	goto L1
L6:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4)))
	if v122 == v124 {
		v133 = v124
		goto L1
	} else {
		goto L54
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
	v122 = v21
	goto L6
L8:
	;
	v122 = v112
	goto L6
L9:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if v25 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v67 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(1)
	goto L7
L13:
	;
	goto L14
L14:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	if v30 != v16 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(0)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v55
	if v55 != v7 {
		goto L26
	} else {
		goto L27
	}
L16:
	;
	v47 = v19
	v48 = v21
	v49 = v16
	goto L15
L17:
	;
	goto L18
L18:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v32
	if v32 != v7 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4))) = v19
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v37 = v36
	goto L21
L20:
	;
	v37 = v21
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = v37
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	if v39 == v19 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v30
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	v47 = v30
	v48 = v45
	v49 = v19
	goto L15
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4))) = v30
	goto L22
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4))) = v30
	goto L22
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4))) = v48
	goto L28
L27:
	;
	goto L28
L28:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))) = v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	if v61 == v48 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4))) = v54
	v112 = v49
	goto L8
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4))) = v54
	goto L29
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v54
	goto L29
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(1)
	goto L7
L34:
	;
	goto L35
L35:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v72 != v16 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(0)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))) = v97
	if v97 != v7 {
		goto L47
	} else {
		goto L48
	}
L37:
	;
	v89 = v19
	v90 = v21
	v91 = v16
	goto L36
L38:
	;
	goto L39
L39:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v74
	if v74 != v7 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4))) = v19
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v79 = v78
	goto L42
L41:
	;
	v79 = v21
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4))) = v79
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
	if v81 == v19 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v72
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4)))
	v89 = v72
	v90 = v87
	v91 = v19
	goto L36
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4))) = v72
	goto L43
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = v72
	goto L43
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 4))) = v90
	goto L49
L48:
	;
	goto L49
L49:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4))) = v101
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	if v103 == v90 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4))) = v96
	v112 = v91
	goto L8
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4))) = v96
	goto L50
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4))) = v96
	goto L50
L54:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	if v127 == int32(0) {
		v16 = v122
		v19 = v126
		goto L4
	} else {
		goto L55
	}
L55:
	;
	goto L5
}
func F__ZL16rec_validate_oldPKh(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v114 int32
	_ = v114
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v229 int32
	_ = v229
	var v241 int32
	_ = v241
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v332 int64
	_ = v332
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int64
	_ = v386
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v421 int32
	_ = v421
	v14 = m.G0
	v16 = v14 - int32(160)
	m.G0 = v16
	v19 = l0 - int32(4)
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))))
	v21 = int32(8)
	v24 = int32(base.Ui32(v20) >> (uint(v21) % 32))
	v29 = int32(base.Ui32((v20<<(uint(v21)%32)|v24)&int32(2046)) >> (uint(int32(1)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4))) = v29
	v32 = v20 & int32(65031)
	if v32 != 0 {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	m.G0 = v16 + int32(160)
	return v421
L2:
	;
	v421 = int32(0)
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 4))) = v343
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 144, 4))) = v341
	v356 = v16 + int32(4)
	base.MemoryFill(m, v356, int32(0), int32(140))
	v362 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v356)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L16
	} else {
		goto L69
	}
L4:
	;
	if v32 != int32(512) {
		goto L27
	} else {
		goto L28
	}
L5:
	;
	if v24&int32(1) != 0 {
		v114 = v97 & int32(127)
		goto L4
	} else {
		goto L26
	}
L6:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v36 = v20 & int32(256)
	if v36 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	v60 = v16 + int32(4)
	base.MemoryFill(m, v60, int32(0), int32(140))
	v66 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v60)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	if base.Ui32(v56) < base.Ui32(v34) {
		v114 = v56
		goto L4
	} else {
		goto L15
	}
L10:
	;
	v39 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(7))), 0, 1))))
	if int32(0) <= v39 {
		v56 = v39
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v42 = int32(8)
	v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v42)), 0, 2))))
	v48 = int32(base.Ui32(v44) >> (uint(v42) % 32))
	v50 = base.I32_extend16_s(v44<<(uint(v42)%32) | v48)
	if v50 < int32(0) {
		v97 = v48
		goto L5
	} else {
		goto L14
	}
L13:
	;
	v97 = v39
	goto L5
L14:
	;
	v56 = v50 & int32(16383)
	goto L9
L15:
	;
	v341 = int32(0)
	v343 = v56
	goto L3
L16:
	;
	return int32(0)
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 156, 4))) = int32(8917613)
	goto L18
L18:
	;
	v74 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v66, v16+int32(156))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	F__ZN2ib5errorD2Ev(m, v66)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L16
	} else {
		goto L25
	}
L20:
	;
	v87 = int32(m.ExcTag)
	v88 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN2ib5errorD2Ev(m, v66)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L16
	} else {
		goto L24
	}
L21:
	;
	v78 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v74, v16+int32(148))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 156, 4))) = int32(8500884)
	v84 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v78, v16+int32(156))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L19
L24:
	;
	{
		m.ExcTag = uint32(v87)
		m.ExcVals[0] = uint64(v88)
		m.ExcPending = 1
	}
	goto L16
L25:
	;
	goto L2
L26:
	;
	v102 = int32(8)
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v102)), 0, 2))))
	v114 = (v104<<(uint(v102)%32) | int32(base.Ui32(v104)>>(uint(v102)%32))) & int32(16383)
	goto L4
L27:
	;
	v125 = l0 - int32(10)
	v128 = int32(-1)
	v130 = v114
	goto L30
L28:
	;
	v229 = v114
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 4))) = v229
	if v36 != 0 {
		goto L50
	} else {
		goto L51
	}
L30:
	;
	if v36 != 0 {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	v229 = v217
	goto L29
L32:
	;
	v221 = v128 - int32(1)
	if int32(0)-v29 != v221 {
		v125 = v125 - int32(2)
		v128 = v221
		v130 = v217
		goto L30
	} else {
		goto L48
	}
L33:
	;
	if v24&int32(1) != 0 {
		goto L45
	} else {
		goto L46
	}
L34:
	;
	v172 = v169 - v171
	v174 = base.B2i32(v172 == int32(-1))
	if v172 == int32(-1) {
		goto L40
	} else {
		goto L41
	}
L35:
	;
	v137 = l0 + v128
	v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137-int32(7))), 0, 1))))
	if v140 < int32(0) {
		goto L33
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v148 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 2))))
	v149 = int32(8)
	v154 = base.I32_extend16_s(v148<<(uint(v149)%32) | int32(base.Ui32(v148)>>(uint(v149)%32)))
	if v154 < int32(0) {
		goto L33
	} else {
		goto L39
	}
L38:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137-int32(6))), 0, 1))))
	v169 = v140
	v171 = v145 & int32(127)
	goto L34
L39:
	;
	v157 = int32(16383)
	v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(2))), 0, 2))))
	v162 = int32(8)
	v169 = v154 & v157
	v171 = (v161<<(uint(v162)%32) | int32(base.Ui32(v161)>>(uint(v162)%32))) & v157
	goto L34
L40:
	;
	if v172 == int32(-1) {
		goto L33
	} else {
		goto L43
	}
L41:
	;
	if base.Ui32(v172) < base.Ui32(v34) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v341 = int32(0) - v128
	v343 = v172
	goto L3
L43:
	;
	v217 = v172 + v130
	goto L32
L44:
	;
	v217 = v210 - v212 + v130
	goto L32
L45:
	;
	v181 = l0 + v128
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181-int32(7))), 0, 1))))
	v185 = int32(127)
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181-int32(6))), 0, 1))))
	v210 = v184 & v185
	v212 = v189 & v185
	goto L44
L46:
	;
	goto L47
L47:
	;
	v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 2))))
	v193 = int32(8)
	v198 = int32(16383)
	v202 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(2))), 0, 2))))
	v210 = (v192<<(uint(v193)%32) | int32(base.Ui32(v192)>>(uint(v193)%32))) & v198
	v212 = (v202<<(uint(v193)%32) | int32(base.Ui32(v202)>>(uint(v193)%32))) & v198
	goto L44
L48:
	;
	goto L31
L49:
	;
	if v258 == v229 {
		v421 = int32(1)
		goto L1
	} else {
		goto L53
	}
L50:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v29-int32(6))), 0, 1))))
	v258 = v241 & int32(127)
	goto L49
L51:
	;
	goto L52
L52:
	;
	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v29<<(uint(int32(1))%32)-int32(6))), 0, 2))))
	v250 = int32(8)
	v258 = (v249<<(uint(v250)%32) | int32(base.Ui32(v249)>>(uint(v250)%32))) & int32(16383)
	goto L49
L53:
	;
	v261 = v16 + int32(4)
	base.MemoryFill(m, v261, int32(0), int32(140))
	v267 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v261)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L16
	} else {
		goto L54
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 156, 4))) = int32(8924343)
	goto L55
L55:
	;
	v273 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v267, v16+int32(156))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	F__ZN2ib5errorD2Ev(m, v267)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L16
	} else {
		goto L68
	}
L57:
	;
	v331 = int32(m.ExcTag)
	v332 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN2ib5errorD2Ev(m, v267)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L16
	} else {
		goto L67
	}
L58:
	;
	v277 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v273, v16+int32(152))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 156, 4))) = int32(8920248)
	v283 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v277, v16+int32(156))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v285 = int32(0)
	v286 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))))
	if v286&int32(65031) == v285 {
		v322 = v285
		goto L61
	} else {
		goto L62
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 156, 4))) = v322
	v326 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v283, v16+int32(156))
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L57
	} else {
		goto L66
	}
L62:
	;
	v291 = int32(8)
	v299 = int32(base.Ui32((v286<<(uint(v291)%32)|int32(base.Ui32(v286)>>(uint(v291)%32)))&int32(2046)) >> (uint(int32(1)) % 32))
	if v286&int32(256) != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v299-int32(6))), 0, 1))))
	v322 = v305 & int32(127)
	goto L61
L64:
	;
	goto L65
L65:
	;
	v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v299<<(uint(int32(1))%32)-int32(6))), 0, 2))))
	v314 = int32(8)
	v322 = (v313<<(uint(v314)%32) | int32(base.Ui32(v313)>>(uint(v314)%32))) & int32(16383)
	goto L61
L66:
	;
	goto L56
L67:
	;
	{
		m.ExcTag = uint32(v331)
		m.ExcVals[0] = uint64(v332)
		m.ExcPending = 1
	}
	goto L16
L68:
	;
	goto L2
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 156, 4))) = int32(8924598)
	goto L70
L70:
	;
	v368 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v362, v16+int32(156))
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	F__ZN2ib5errorD2Ev(m, v362)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L16
	} else {
		goto L78
	}
L72:
	;
	v385 = int32(m.ExcTag)
	v386 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN2ib5errorD2Ev(m, v362)
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L16
	} else {
		goto L77
	}
L73:
	;
	v372 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v368, v16+int32(144))
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 156, 4))) = int32(8920249)
	v378 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v372, v16+int32(156))
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L72
	} else {
		goto L75
	}
L75:
	;
	v382 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v378, v16+int32(152))
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L72
	} else {
		goto L76
	}
L76:
	;
	goto L71
L77:
	;
	{
		m.ExcTag = uint32(v385)
		m.ExcVals[0] = uint64(v386)
		m.ExcPending = 1
	}
	goto L16
L78:
	;
	goto L2
}
func F__ZL16show_binlog_varsP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v94 int64
	_ = v94
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v146 int64
	_ = v146
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v161 int64
	_ = v161
	var v165 int64
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int64
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v233 int64
	_ = v233
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v285 int64
	_ = v285
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v293 int64
	_ = v293
	var v297 int64
	_ = v297
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int64
	_ = v310
	var v314 int64
	_ = v314
	var v318 int64
	_ = v318
	var v321 int32
	_ = v321
	v8 = m.G0
	v10 = v8 - int32(528)
	m.G0 = v10
	if l0 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v305 = F___pthread_mutex_unlock(m, int32(27468704))
	mBase = m.M
	v306 = int32(27468596)
	v307 = F___pthread_mutex_lock(m, v306)
	mBase = m.M
	v310 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467320, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469904, 0, 8))) = v310
	v314 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467328, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469912, 0, 8))) = v314
	v318 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467336, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469920, 0, 8))) = v318
	v321 = F___pthread_mutex_unlock(m, v306)
	mBase = m.M
	m.G0 = v10 + int32(528)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(18558448)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(7)
	return int32(0)
L2:
	;
	v288 = F___pthread_mutex_unlock(m, v19)
	mBase = m.M
	v290 = F___pthread_mutex_lock(m, int32(27468704))
	mBase = m.M
	v293 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467304, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469888, 0, 8))) = v293
	v297 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467312, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469896, 0, 8))) = v297
	goto L1
L3:
	;
	v158 = F___pthread_mutex_lock(m, int32(27468704))
	mBase = m.M
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467304, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469888, 0, 8))) = v161
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467312, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469896, 0, 8))) = v165
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v168 != 0 {
		goto L50
	} else {
		goto L51
	}
L4:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395614, 0, 1))))
	if v15 == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v19 = l0 + int32(5216)
	v20 = F___pthread_mutex_lock(m, v19)
	mBase = m.M
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v22<<(uint(int32(5))%32))), 7552, 4)))
	goto L7
L6:
	;
	v151 = F___pthread_mutex_unlock(m, v19)
	mBase = m.M
	goto L3
L7:
	;
	if v26 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v30 = v26 + int32(680)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v32 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if v33 == int64(-1) {
		goto L6
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	if v96 == int32(0) {
		goto L6
	} else {
		goto L32
	}
L12:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 236, 4)))
	m.T0[v38].(func(*base.Module, int32, int64))(m, v10+int32(16), v33)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	v45 = v10 + int32(16)
	v52 = v45
	v53 = v45 - int32(1)
	goto L16
L15:
	;
	goto L25
L16:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if v55 != int32(47) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v52 = v52 + int32(1)
	v53 = v61
	goto L16
L19:
	;
	if v55 != 0 {
		v61 = v53
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v61 = v52
	goto L18
L22:
	;
	goto L15
L23:
	;
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469880, 0, 8))) = v94
	goto L2
L24:
	;
	goto L23
L25:
	;
	v69 = int32(27469936)
	v70 = v53 - v45 + int32(1) + (v10 + int32(16))
	v71 = int32(511)
	goto L28
L27:
	;
	v87 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v87)
	goto L24
L28:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v73)
	if v73 == int32(0) {
		goto L24
	} else {
		goto L30
	}
L29:
	;
	goto L27
L30:
	;
	v77 = int32(1)
	v78 = v69 + v77
	v82 = v71 - v77
	if v82 != 0 {
		v69 = v78
		v70 = v70 + v77
		v71 = v82
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	v106 = v30
	v107 = v30 - int32(1)
	goto L34
L33:
	;
	goto L43
L34:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
	if v109 != int32(47) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v106 = v106 + int32(1)
	v107 = v115
	goto L34
L37:
	;
	if v109 != 0 {
		v115 = v107
		goto L36
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v115 = v106
	goto L36
L40:
	;
	goto L33
L41:
	;
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469880, 0, 8))) = v146
	goto L2
L42:
	;
	goto L41
L43:
	;
	v121 = int32(27469936)
	v122 = v107 - v30 + int32(1) + v30
	v123 = int32(511)
	goto L46
L45:
	;
	v139 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))) = uint8(v139)
	goto L42
L46:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v125)
	if v125 == int32(0) {
		goto L42
	} else {
		goto L48
	}
L47:
	;
	goto L45
L48:
	;
	v129 = int32(1)
	v130 = v121 + v129
	v134 = v123 - v129
	if v134 != 0 {
		v121 = v130
		v122 = v122 + v129
		v123 = v134
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L47
L50:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 232, 4)))
	m.T0[v171].(func(*base.Module, int32, int32))(m, v10+int32(8), v10)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L13
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v236 = int32(27467532)
	v243 = v236
	v244 = int32(27467531)
	goto L73
L53:
	;
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 236, 4)))
	m.T0[v179].(func(*base.Module, int32, int64))(m, v10+int32(16), v176)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L13
	} else {
		goto L54
	}
L54:
	;
	v184 = v10 + int32(16)
	v191 = v184
	v192 = v184 - int32(1)
	goto L56
L55:
	;
	goto L65
L56:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	if v194 != int32(47) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v191 = v191 + int32(1)
	v192 = v200
	goto L56
L59:
	;
	if v194 != 0 {
		v200 = v192
		goto L58
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v200 = v191
	goto L58
L62:
	;
	goto L55
L63:
	;
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469880, 0, 8))) = v233
	goto L1
L64:
	;
	goto L63
L65:
	;
	v208 = int32(27469936)
	v209 = v192 - v184 + int32(1) + (v10 + int32(16))
	v210 = int32(511)
	goto L68
L67:
	;
	v226 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))) = uint8(v226)
	goto L64
L68:
	;
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v212)
	if v212 == int32(0) {
		goto L64
	} else {
		goto L70
	}
L69:
	;
	goto L67
L70:
	;
	v216 = int32(1)
	v217 = v208 + v216
	v221 = v210 - v216
	if v221 != 0 {
		v208 = v217
		v209 = v209 + v216
		v210 = v221
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	goto L82
L73:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	if v246 != int32(47) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v243 = v243 + int32(1)
	v244 = v252
	goto L73
L76:
	;
	if v246 != 0 {
		v252 = v244
		goto L75
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v252 = v243
	goto L75
L79:
	;
	goto L72
L80:
	;
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468048, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469880, 0, 8))) = v285
	goto L1
L81:
	;
	goto L80
L82:
	;
	v259 = int32(27469936)
	v260 = v244 - v236 + int32(27467533)
	v261 = int32(511)
	goto L85
L84:
	;
	v277 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v277)
	goto L81
L85:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))) = uint8(v263)
	if v263 == int32(0) {
		goto L81
	} else {
		goto L87
	}
L86:
	;
	goto L84
L87:
	;
	v267 = int32(1)
	v268 = v259 + v267
	v272 = v261 - v267
	if v272 != 0 {
		v259 = v268
		v260 = v260 + v267
		v261 = v272
		goto L85
	} else {
		goto L88
	}
L88:
	;
	goto L86
}
func F__ZL16user_stats_resetv(m *base.Module) int32 {
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	v2 = F___pthread_mutex_lock(m, int32(27404380))
	F_my_hash_free(m, int32(27499152))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		F__Z22init_global_user_statsv(m)
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			v11 = F___pthread_mutex_unlock(m, int32(27404380))
			return int32(0)
		}
	}
}
