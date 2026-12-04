package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL40row_upd_clust_rec_by_insert_inherit_funcPKhP8dtuple_tPK5upd_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int64
	_ = v89
	var v90 int64
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int64
	_ = v188
	var v190 int32
	_ = v190
	var v191 int64
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v202 int64
	_ = v202
	var v203 int64
	_ = v203
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v238 int32
	_ = v238
	var v255 int32
	_ = v255
	var v269 int32
	_ = v269
	var v283 int32
	_ = v283
	v4 = int32(0)
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	if v10 == v4 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759360), int32(8705655), int32(2107))
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L31
	} else {
		goto L53
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8889753), int32(8705655), int32(2114))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L31
	} else {
		goto L52
	}
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8771205), int32(8705655), int32(2108))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L31
	} else {
		goto L51
	}
L4:
	;
	return v238
L5:
	;
	v238 = v4
	goto L4
L6:
	;
	goto L7
L7:
	;
	if l0 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v19 = v4
	v20 = v10
	v21 = v4
	goto L11
L9:
	;
	goto L10
L10:
	;
	v132 = v4
	v133 = v10
	v134 = v4
	goto L33
L11:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v27 = v24 + v19*int32(20)
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 1))))
	if v28&int32(1) == int32(0) {
		v110 = v20
		v111 = v21
		goto L14
	} else {
		goto L15
	}
L12:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8887110), int32(8705655), int32(2119))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L31
	} else {
		goto L32
	}
L13:
	;
	goto L12
L14:
	;
	v115 = v19 + int32(1)
	if base.Ui32(v115) < base.Ui32(v110&int32(65535)) {
		v19 = v115
		v20 = v110
		v21 = v111
		goto L11
	} else {
		goto L30
	}
L15:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(12))), 0, 4)))
	if v33 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v35 = v34
	v38 = v33
	goto L19
L17:
	;
	goto L18
L18:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if v66 == int32(-1) {
		goto L1
	} else {
		goto L26
	}
L19:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(21))), 0, 1))))
	if v46&int32(32) == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L18
L21:
	;
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))))
	if v19 == v51 {
		v110 = v20
		v111 = v21
		goto L14
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v56 = v38 - int32(1)
	if v56 != 0 {
		v35 = v35 + int32(32)
		v38 = v56
		goto L19
	} else {
		goto L25
	}
L24:
	;
	goto L23
L25:
	;
	goto L20
L26:
	;
	if base.Ui32(v66) <= base.Ui32(int32(19)) {
		goto L3
	} else {
		goto L27
	}
L27:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v72 = v71 + v66
	v74 = v72 - int32(20)
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619568, 0, 4)))
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 8)))
	v80 = int32(16)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v80)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v80)), 0, 4)))
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 8)))
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 8)))
	if v75^v78|base.I64_extend_i32_u(v82^v85)|(v89^v90) == int64(0) {
		goto L2
	} else {
		goto L28
	}
L28:
	;
	v96 = v72 - int32(8)
	v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	if v97 < int32(0) {
		goto L13
	} else {
		goto L29
	}
L29:
	;
	v101 = v97 | int32(64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v101)
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v110 = v103
	v111 = int32(1)
	goto L14
L30:
	;
	v238 = v111
	goto L4
L31:
	;
	return int32(0)
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v140 = v137 + v132*int32(20)
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 1))))
	if v141&int32(1) == int32(0) {
		v223 = v133
		v224 = v134
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v238 = v224
	goto L4
L35:
	;
	v228 = v132 + int32(1)
	if base.Ui32(v228) < base.Ui32(v223&int32(65535)) {
		v132 = v228
		v133 = v223
		v134 = v224
		goto L33
	} else {
		goto L50
	}
L36:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(12))), 0, 4)))
	if v146 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v148 = v147
	v151 = v146
	goto L40
L38:
	;
	goto L39
L39:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 4)))
	if v179 == int32(-1) {
		goto L1
	} else {
		goto L47
	}
L40:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(21))), 0, 1))))
	if v159&int32(32) == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L39
L42:
	;
	v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 2))))
	if v132 == v164 {
		v223 = v133
		v224 = v134
		goto L35
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v169 = v151 - int32(1)
	if v169 != 0 {
		v148 = v148 + int32(32)
		v151 = v169
		goto L40
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	goto L41
L47:
	;
	if base.Ui32(v179) < base.Ui32(int32(20)) {
		goto L3
	} else {
		goto L48
	}
L48:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	v185 = v184 + v179
	v187 = v185 - int32(20)
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 8)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619568, 0, 4)))
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 8)))
	v193 = int32(16)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v193)), 0, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+v193)), 0, 4)))
	v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 8)))
	v203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 8, 8)))
	if v188^v191|base.I64_extend_i32_u(v195^v198)|(v202^v203) == int64(0) {
		goto L2
	} else {
		goto L49
	}
L49:
	;
	v209 = v185 - int32(8)
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))))
	v214 = v210&int32(63) | int32(64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))) = uint8(v214)
	v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v223 = v216
	v224 = int32(1)
	goto L35
L50:
	;
	goto L34
L51:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL42get_schema_triggered_update_columns_recordP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	var v87 int64
	_ = v87
	var v90 int64
	_ = v90
	var v92 int64
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int64
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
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
	var v125 int32
	_ = v125
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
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
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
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
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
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
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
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
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int64
	_ = v259
	var v261 int64
	_ = v261
	var v263 int32
	_ = v263
	var v264 int64
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v287 int64
	_ = v287
	var v288 int64
	_ = v288
	var v293 int64
	_ = v293
	var v296 int64
	_ = v296
	var v303 int32
	_ = v303
	var v304 int64
	_ = v304
	var v305 int64
	_ = v305
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int64
	_ = v318
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int64
	_ = v332
	var v333 int64
	_ = v333
	var v338 int64
	_ = v338
	var v341 int64
	_ = v341
	var v346 int64
	_ = v346
	var v348 int64
	_ = v348
	var v352 int32
	_ = v352
	var v353 int64
	_ = v353
	var v354 int64
	_ = v354
	var v360 int32
	_ = v360
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v396 int32
	_ = v396
	var v413 int32
	_ = v413
	var v432 int32
	_ = v432
	v7 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(688)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v20 != 0 {
		v432 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v18 + int32(688)
	return v432
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4)))
	if v22 == int32(0) {
		v432 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v30 = int32(0)
	v39 = int32(1)
	goto L4
L4:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(8)+v30<<(uint(int32(2))%32))), 0, 4)))
	if v47 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v432 = int32(1)
	goto L1
L6:
	;
	goto L5
L7:
	;
	v55 = v47
	goto L10
L8:
	;
	goto L9
L9:
	;
	v413 = int32(0)
	if v39 != 0 {
		v30 = int32(1)
		v39 = v413
		goto L4
	} else {
		goto L97
	}
L10:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 180, 4)))
	if v63 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4)))
	if v396 != 0 {
		v55 = v396
		goto L10
	} else {
		goto L96
	}
L13:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v18 + int32(32)
	v71 = int32(16)
	v74 = v18 + int32(8)
	v76 = v18 + int32(24)
	v78 = m.G0
	v80 = v78 - v71
	m.G0 = v80
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 36, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v71)), 0, 8))) = v82
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	if v84 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 180, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 424, 4)))
	if v121 != 0 {
		goto L22
	} else {
		goto L23
	}
L15:
	;
	m.G0 = v80 + int32(16)
	goto L14
L16:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 36, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = v87
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786512, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 8))) = v90
	goto L15
L17:
	;
	goto L18
L18:
	;
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 420, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = v92
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 236, 4)))
	if v95 == int32(1) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786512, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 8))) = v99
	goto L15
L20:
	;
	goto L21
L21:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 436, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = int32(8800462)
	v109 = F_strxmov(m, v102, v101, v80)
	mBase = m.M
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = v109 - v110
	goto L15
L22:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 288, 4)))
	base.MemoryCopy(m, v122, v123, v121)
	goto L24
L23:
	;
	goto L24
L24:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v137 = v125
	goto L25
L25:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	if v141 == int32(0) {
		goto L12
	} else {
		goto L27
	}
L27:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 48, 4)))
	v150 = m.T0[v149].(func(*base.Module, int32, int32, int32, int32) int32)(m, v145, int32(8609852), int32(3), v67)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(0)
L29:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 48, 4)))
	v160 = m.T0[v159].(func(*base.Module, int32, int32, int32, int32) int32)(m, v155, v156, v157, v67)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 8, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 24, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 48, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32, int32, int32, int32) int32)(m, v163, v164, v165, v67)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 12, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 48, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32, int32, int32, int32) int32)(m, v171, int32(8609852), int32(3), v67)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 16, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 48, 4)))
	v184 = m.T0[v183].(func(*base.Module, int32, int32, int32, int32) int32)(m, v179, v180, v181, v67)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L28
	} else {
		goto L33
	}
L33:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 20, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 48, 4)))
	v192 = m.T0[v191].(func(*base.Module, int32, int32, int32, int32) int32)(m, v187, v188, v189, v67)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L28
	} else {
		goto L34
	}
L34:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 24, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 48, 4)))
	v200 = m.T0[v199].(func(*base.Module, int32, int32, int32, int32) int32)(m, v195, v196, v197, v67)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L28
	} else {
		goto L35
	}
L35:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v202 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v204 = l0 + int32(5244)
	v205 = F___pthread_mutex_lock(m, v204)
	mBase = m.M
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v207 != 0 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	goto L38
L38:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 32, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 3568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 3568, 4))) = v253 + int32(1)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 32, 4)))
	v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 10112, 8)))
	v261 = v259 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 10112, 8))) = v261
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 48, 4)))
	v264 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4544, 8)))
	if base.Ui64(v264) < base.Ui64(v261) {
		goto L61
	} else {
		goto L62
	}
L39:
	;
	if v224 != 0 {
		goto L53
	} else {
		goto L54
	}
L40:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	v224 = v208
	goto L39
L41:
	;
	goto L42
L42:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	switch v210 - int32(4) {
	case 0, 1:
		goto L49
	default:
		goto L44
	case 4, 5:
		goto L48
	case 6:
		goto L46
	case 8, 9, 10, 11:
		v222 = int32(1927)
		goto L43
	case 12, 13:
		goto L47
	case 14, 15:
		goto L45
	}
L43:
	;
	v224 = v222
	goto L39
L44:
	;
	v222 = int32(0)
	goto L43
L45:
	;
	v224 = int32(1159)
	goto L39
L46:
	;
	v224 = int32(4052)
	goto L39
L47:
	;
	v224 = int32(1053)
	goto L39
L48:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v216 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v224 = int32(1317)
	goto L39
L50:
	;
	v217 = int32(4192)
	goto L52
L51:
	;
	v217 = int32(1969)
	goto L52
L52:
	;
	v224 = v217
	goto L39
L53:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v225 != 0 {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	goto L55
L55:
	;
	v248 = F___pthread_mutex_unlock(m, v204)
	mBase = m.M
	goto L6
L56:
	;
	F_my_message(m, v224, v243, int32(0))
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L28
	} else {
		goto L60
	}
L57:
	;
	v243 = v225 + int32(4)
	goto L56
L58:
	;
	goto L59
L59:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v229 = int32(1000)
	v232 = base.I32_div_s(v224-v229, v229)
	v233 = int32(2)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v232<<(uint(v233)%32))), 0, 4)))
	v238 = base.I32_rem_s(v224, v229)
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v238<<(uint(v233)%32))), 0, 4)))
	v243 = v242
	goto L56
L60:
	;
	goto L55
L61:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v258)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L28
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1064, 4)))
	if v268 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	goto L63
L65:
	;
	if v366 != 0 {
		goto L91
	} else {
		goto L92
	}
L66:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 648, 4)))
	v273 = m.T0[v272].(func(*base.Module, int32, int32) int32)(m, v250, v249)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L28
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 32, 4)))
	v279 = m.G0
	v281 = v279 - int32(16)
	m.G0 = v281
	v284 = F_gettimeofday(m, v281)
	mBase = m.M
	if v284 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	v366 = v273
	goto L65
L70:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 16, 8))) = v296
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 10640, 4)))
	if v303 != 0 {
		goto L76
	} else {
		goto L77
	}
L71:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v296
	m.G0 = v281 + int32(16)
	goto L70
L72:
	;
	v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 8)))
	v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 8)))
	v296 = v287 + v288*int64(1000000)
	goto L71
L73:
	;
	goto L74
L74:
	;
	v293 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
	v296 = v293 + int64(1)
	goto L71
L75:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 648, 4)))
	v313 = m.T0[v312].(func(*base.Module, int32, int32) int32)(m, v250, v249)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L28
	} else {
		goto L79
	}
L76:
	;
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 8)))
	v305 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 8))) = v304 + (v296 - v305)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 10640, 4))) = int32(0)
	goto L78
L77:
	;
	goto L78
L78:
	;
	goto L75
L79:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 32, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1064, 4)))
	v318 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 8))) = v318 + int64(1)
	v324 = m.G0
	v326 = v324 - int32(16)
	m.G0 = v326
	v329 = F_gettimeofday(m, v326)
	mBase = m.M
	if v329 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	v346 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 8)))
	v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 8, 8))) = v341 - v346 + v348
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 10640, 4)))
	if v352 != 0 {
		goto L86
	} else {
		goto L87
	}
L81:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v341
	m.G0 = v326 + int32(16)
	goto L80
L82:
	;
	v332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 8, 8)))
	v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 8)))
	v341 = v332 + v333*int64(1000000)
	goto L81
L83:
	;
	goto L84
L84:
	;
	v338 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
	v341 = v338 + int64(1)
	goto L81
L85:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 24, 4)))
	if v360 == int32(0) {
		v366 = v313
		goto L65
	} else {
		goto L89
	}
L86:
	;
	v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 8)))
	v354 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 8))) = v353 + (v341 - v354)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 10640, 4))) = int32(0)
	goto L88
L87:
	;
	goto L88
L88:
	;
	goto L85
L89:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 10648, 8))) = v341
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 10640, 4))) = v360
	goto L90
L90:
	;
	v366 = v313
	goto L65
L91:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 236, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 40, 4)))
	v375 = int32(0)
	v377 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, l0, l2, v372, v371+int32(36), v366, v375, v375)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L28
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	v137 = v380
	goto L25
L94:
	;
	if v377 != 0 {
		goto L6
	} else {
		goto L95
	}
L95:
	;
	goto L93
L96:
	;
	goto L11
L97:
	;
	v432 = v413
	goto L1
}
func F__ZL43btr_copy_externally_stored_field_prefix_lowPhjm9page_id_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int64
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v104 int64
	_ = v104
	var v107 int64
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v168 int64
	_ = v168
	var v171 int64
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int64
	_ = v216
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v278 int64
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int64
	_ = v336
	var v341 int32
	_ = v341
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v397 int32
	_ = v397
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v437 int64
	_ = v437
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v451 int32
	_ = v451
	var v465 int32
	_ = v465
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v485 int32
	_ = v485
	var v490 int32
	_ = v490
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v536 int64
	_ = v536
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v551 int32
	_ = v551
	var v556 int32
	_ = v556
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v595 int64
	_ = v595
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v610 int32
	_ = v610
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v646 int32
	_ = v646
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v664 int32
	_ = v664
	var v671 int32
	_ = v671
	v6 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(816)
	m.G0 = v14
	if l1 == v6 {
		v671 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(816)
	return v671
L2:
	;
	if l2 != 0 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	v636 = F_inflateEnd(m, v14+int32(20))
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L12
	} else {
		goto L144
	}
L4:
	;
	v616 = base.AtomicRmwSub32(m, v610, int32(156), int32(1))
	if v616 != int32(-2147483647) {
		goto L3
	} else {
		goto L142
	}
L5:
	;
	v556 = v14 + int32(96)
	base.MemoryFill(m, v556, int32(0), int32(140))
	v562 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v556)
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L12
	} else {
		goto L132
	}
L6:
	;
	v490 = v14 + int32(96)
	base.MemoryFill(m, v490, int32(0), int32(140))
	v496 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v490)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L12
	} else {
		goto L119
	}
L7:
	;
	F__ZN2ib5errorD2Ev(m, v196)
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L12
	} else {
		goto L118
	}
L8:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8763562), int32(8703158), int32(6542))
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L12
	} else {
		goto L117
	}
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 8))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 8))) = int64(0)
	v23 = int32(0)
	v26 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v23, int32(40000), v23)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v244 = v14 + int32(96)
	v245 = m.G1
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+int32(372))), 0, 4)))
	goto L66
L12:
	;
	return int32(0)
L13:
	;
	if v26 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v26
	goto L16
L15:
	;
	goto L16
L16:
	;
	v39 = v14 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 40, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 36, 4))) = int32(12525)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 4))) = int32(12526)
	goto L17
L17:
	;
	v47 = F_inflateInit_(m, v14+int32(20))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L12
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4))) = v47
	if v47 != 0 {
		goto L8
	} else {
		goto L19
	}
L19:
	;
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 8)))
	v51 = F__Z16buf_page_get_zip9page_id_t(m, v50)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	if v51 == int32(0) {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 172, 4)))
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 24, 2))))
	if v56 != int32(2816) {
		v551 = v51
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v55)), 0, 4)))
	if l4 == int32(12) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v66 = int32(38)
	goto L25
L24:
	;
	v66 = l4 + int32(4)
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = l2 - v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v55 + v66
	v74 = F_inflate(m, v14+int32(20), int32(0))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L12
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4))) = v74
	switch v74 + int32(5) {
	case 0:
		v610 = v51
		goto L4
	default:
		v485 = v51
		goto L6
	case 5:
		goto L28
	case 6:
		v236 = v60
		v237 = v51
		goto L27
	}
L27:
	;
	if v236 != int32(-1) {
		v485 = v237
		goto L6
	} else {
		goto L65
	}
L28:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	if v79 == int32(0) {
		v610 = v51
		goto L4
	} else {
		goto L29
	}
L29:
	;
	if v60 == int32(-1) {
		v182 = v51
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	if v186 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L31:
	;
	v89 = int32(8)
	v96 = base.AtomicRmwSub32(m, v51, int32(156), int32(1))
	if v96 == int32(-2147483647) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v51+int32(32))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L12
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4))))
	v107 = base.I64_extend_i32_u(int32(base.Ui32((v60^base.I32_rotr(v60, int32(16)))&int32(-16711936))>>(uint(v89)%32))^base.I32_rotr(v60, v89)) | v104<<(uint(int64(32))%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 8))) = v107
	v109 = F__Z16buf_page_get_zip9page_id_t(m, v107)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L12
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	if v109 == int32(0) {
		goto L3
	} else {
		goto L37
	}
L37:
	;
	v122 = v109
	goto L38
L38:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 172, 4)))
	v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 24, 2))))
	if v127 != int32(3072) {
		v551 = v122
		goto L5
	} else {
		goto L40
	}
L39:
	;
	goto L3
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = l2 - int32(38)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v126 + int32(38)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 12, 4)))
	v138 = F_inflate(m, v14+int32(20), int32(0))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L12
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4))) = v138
	if v138 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	switch v138 + int32(5) {
	case 0:
		v610 = v122
		goto L4
	default:
		v485 = v122
		goto L6
	case 6:
		v236 = v134
		v237 = v122
		goto L27
	}
L43:
	;
	goto L44
L44:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	if v143 == int32(0) {
		v610 = v122
		goto L4
	} else {
		goto L45
	}
L45:
	;
	if v134 == int32(-1) {
		v182 = v122
		goto L30
	} else {
		goto L46
	}
L46:
	;
	v153 = int32(8)
	v160 = base.AtomicRmwSub32(m, v122, int32(156), int32(1))
	if v160 == int32(-2147483647) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v122+int32(32))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L12
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4))))
	v171 = base.I64_extend_i32_u(int32(base.Ui32((v134^base.I32_rotr(v134, int32(16)))&int32(-16711936))>>(uint(v153)%32))^base.I32_rotr(v134, v153)) | v168<<(uint(int64(32))%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 8))) = v171
	v173 = F__Z16buf_page_get_zip9page_id_t(m, v171)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L12
	} else {
		goto L51
	}
L50:
	;
	goto L49
L51:
	;
	if v173 != 0 {
		v122 = v173
		goto L38
	} else {
		goto L52
	}
L52:
	;
	goto L39
L53:
	;
	v190 = v14 + int32(96)
	base.MemoryFill(m, v190, int32(0), int32(140))
	v196 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v190)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L12
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v225 = F_inflate(m, v14+int32(20), int32(4))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L12
	} else {
		goto L64
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4))) = int32(8926472)
	goto L57
L57:
	;
	v202 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v196, v14+int32(92))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v215 = int32(m.ExcTag)
	v216 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN2ib5errorD2Ev(m, v196)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L12
	} else {
		goto L63
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4))) = int32(8925741)
	v208 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v202, v14+int32(92))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v212 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v208, v14+int32(80))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L59
	} else {
		goto L62
	}
L62:
	;
	goto L7
L63:
	;
	{
		m.ExcTag = uint32(v215)
		m.ExcVals[0] = uint64(v216)
		m.ExcPending = 1
	}
	goto L12
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4))) = v225
	switch v225 + int32(5) {
	case 0, 6:
		v610 = v182
		goto L4
	default:
		v485 = v182
		goto L6
	}
L65:
	;
	v610 = v237
	goto L4
L66:
	;
	if v248 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v249 = F__Z10thd_to_trxPK3THD(m, v248)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L12
	} else {
		goto L70
	}
L68:
	;
	v252 = int32(0)
	goto L69
L69:
	;
	v253 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 688, 4))) = v253
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 160, 4))) = v253
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 12, 4))) = v252
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 20, 4))) = v14 + int32(128)
	v267 = v14 + int32(260)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 176, 4))) = v267
	v270 = v14 + int32(268)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 168, 4))) = v270
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 164, 4))) = v270
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 172, 4))) = v267
	goto L71
L70:
	;
	v252 = v249
	goto L69
L71:
	;
	v278 = l3
	v279 = l4
	v281 = int32(0)
	goto L72
L72:
	;
	goto L75
L73:
	;
	F__ZN5mtr_tD2Ev(m, v244)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L12
	} else {
		goto L116
	}
L74:
	;
	goto L73
L75:
	;
	v286 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 688, 4))) = v286
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 160, 4))) = v286
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 2))) = uint16(v286)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = v286
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 4))) = v286
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 712, 4))) = v286
	v303 = v14 + int32(260)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 176, 4))) = v303
	v306 = v14 + int32(268)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 168, 4))) = v306
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 164, 4))) = v306
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 172, 4))) = v303
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 6, 1))))
	v312 = v310 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 6, 1))) = uint8(v312)
	goto L78
L76:
	;
	v443 = v281 + v421
	if v428 == int32(-1) {
		v465 = v443
		goto L74
	} else {
		goto L114
	}
L77:
	;
	v436 = int32(m.ExcTag)
	v437 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN5mtr_tD2Ev(m, v244)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L12
	} else {
		goto L113
	}
L78:
	;
	v315 = int32(0)
	v318 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v278, int32(1), v315, int32(10), v244, v315)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L77
	} else {
		goto L81
	}
L79:
	;
	v368 = base.AtomicLoad32_16u(m, v318, int32(30))
	if v368 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L80:
	;
	v362 = base.AtomicRmwSub32(m, v325, int32(92), int32(1))
	goto L79
L81:
	;
	if v318 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 168, 4)))
	v321 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 24, 2))))
	if v321 == int32(2560) {
		goto L79
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	F__ZN5mtr_t6commitEv(m, v244)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L77
	} else {
		goto L90
	}
L85:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
	v325 = F__ZN11fil_space_t3getEj(m, v324)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L77
	} else {
		goto L86
	}
L86:
	;
	if v325 == int32(0) {
		goto L79
	} else {
		goto L87
	}
L87:
	;
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 192, 1))))
	if v329&int32(48) == int32(0) {
		goto L80
	} else {
		goto L88
	}
L88:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 52, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 4, 4)))
	v336 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = uint32(v336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v335
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = int32(8695448)
	v341 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = (v321<<(uint(v341)%32) | int32(base.Ui32(v321)>>(uint(v341)%32))) & int32(65535)
	F__Z15sql_print_errorPKcz(m, int32(8430669), v14)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L77
	} else {
		goto L89
	}
L89:
	;
	v354 = base.AtomicRmwSub32(m, v325, int32(92), int32(1))
	goto L84
L90:
	;
	v465 = v281
	goto L74
L91:
	;
	if base.B2i32(v368 != int32(0)) == int32(0) {
		goto L102
	} else {
		goto L103
	}
L92:
	;
	v373 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
	base.AtomicStore32_16(m, v318, int32(30), v373)
	goto L94
L93:
	;
	goto L94
L94:
	;
	v377 = base.AtomicLoad32_16u(m, v318, int32(178))
	if v377&int32(16) != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	goto L91
L96:
	;
	v382 = base.AtomicLoad32_16u(m, int32(18742210), int32(0))
	if v382 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v384 = base.AtomicLoad32_16u(m, v318, int32(30))
	if v384 == int32(0) {
		goto L95
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v397 = base.AtomicRmwOr32_16u(m, v318, int32(178), int32(16))
	goto L95
L100:
	;
	v389 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
	if base.Ui32((v389-v384)&int32(65535)) <= base.Ui32(v382) {
		goto L95
	} else {
		goto L101
	}
L101:
	;
	goto L99
L102:
	;
	F__Z21buf_read_ahead_linear9page_id_t(m, v278)
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L77
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v406 = l1 - v281
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 168, 4)))
	v408 = v407 + v279
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 4)))
	v415 = int32(8)
	v419 = int32(base.Ui32((v409^base.I32_rotr(v409, int32(16)))&int32(-16711936))>>(uint(v415)%32)) ^ base.I32_rotr(v409, v415)
	if base.Ui32(v406) < base.Ui32(v419) {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	goto L104
L106:
	;
	v421 = v406
	goto L108
L107:
	;
	v421 = v419
	goto L108
L108:
	;
	if v421 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	base.MemoryCopy(m, l0+v281, v408+int32(8), v421)
	goto L111
L110:
	;
	goto L111
L111:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+int32(4))), 0, 4)))
	F__ZN5mtr_t6commitEv(m, v244)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L77
	} else {
		goto L112
	}
L112:
	;
	goto L76
L113:
	;
	{
		m.ExcTag = uint32(v436)
		m.ExcVals[0] = uint64(v437)
		m.ExcPending = 1
	}
	goto L12
L114:
	;
	v451 = int32(8)
	if base.Ui32(v419) <= base.Ui32(v406) {
		v278 = base.I64_extend_i32_u(int32(base.Ui32((v428^base.I32_rotr(v428, int32(16)))&int32(-16711936))>>(uint(v451)%32))^base.I32_rotr(v428, v451)) | v278&int64(-4294967296)
		v279 = int32(38)
		v281 = v443
		goto L72
	} else {
		goto L115
	}
L115:
	;
	v465 = v443
	goto L74
L116:
	;
	v671 = v465
	goto L1
L117:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L118:
	;
	v610 = v182
	goto L4
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4))) = int32(8925717)
	goto L120
L120:
	;
	v502 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v496, v14+int32(92))
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	F__ZN2ib5errorD2Ev(m, v496)
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L12
	} else {
		goto L131
	}
L122:
	;
	v535 = int32(m.ExcTag)
	v536 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN2ib5errorD2Ev(m, v496)
	mBase = m.M
	v540 = m.ExcPending
	if v540 != 0 {
		goto L12
	} else {
		goto L130
	}
L123:
	;
	v506 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v502, v14+int32(80))
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4))) = int32(8926533)
	v512 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v506, v14+int32(92))
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L122
	} else {
		goto L125
	}
L125:
	;
	v516 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v512, v14+int32(76))
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L122
	} else {
		goto L126
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4))) = int32(8897846)
	v522 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v516, v14+int32(92))
	mBase = m.M
	v523 = m.ExcPending
	if v523 != 0 {
		goto L122
	} else {
		goto L127
	}
L127:
	;
	v526 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v522, v14+int32(44))
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L122
	} else {
		goto L128
	}
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4))) = int32(8897159)
	v532 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v526, v14+int32(92))
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L122
	} else {
		goto L129
	}
L129:
	;
	goto L121
L130:
	;
	{
		m.ExcTag = uint32(v535)
		m.ExcVals[0] = uint64(v536)
		m.ExcPending = 1
	}
	goto L12
L131:
	;
	v610 = v485
	goto L4
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4))) = int32(8923343)
	goto L133
L133:
	;
	v568 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v562, v14+int32(92))
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	F__ZN2ib5errorD2Ev(m, v562)
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L12
	} else {
		goto L141
	}
L135:
	;
	v594 = int32(m.ExcTag)
	v595 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN2ib5errorD2Ev(m, v562)
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		goto L12
	} else {
		goto L140
	}
L136:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 172, 4)))
	v571 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 24, 2))))
	v572 = int32(8)
	v576 = v571<<(uint(v572)%32) | int32(base.Ui32(v571)>>(uint(v572)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 18, 2))) = uint16(v576)
	v580 = F__ZN2ib6loggerlsItEERS0_RKT_(m, v568, v14+int32(18))
	mBase = m.M
	v581 = m.ExcPending
	if v581 != 0 {
		goto L135
	} else {
		goto L137
	}
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4))) = int32(8925726)
	v586 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v580, v14+int32(92))
	mBase = m.M
	v587 = m.ExcPending
	if v587 != 0 {
		goto L135
	} else {
		goto L138
	}
L138:
	;
	v590 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v586, v14+int32(80))
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		goto L135
	} else {
		goto L139
	}
L139:
	;
	goto L134
L140:
	;
	{
		m.ExcTag = uint32(v594)
		m.ExcVals[0] = uint64(v595)
		m.ExcPending = 1
	}
	goto L12
L141:
	;
	v610 = v551
	goto L4
L142:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v610+int32(32))
	mBase = m.M
	v622 = m.ExcPending
	if v622 != 0 {
		goto L12
	} else {
		goto L143
	}
L143:
	;
	goto L3
L144:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	if v638 != 0 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v646 = v638
	goto L148
L146:
	;
	goto L147
L147:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	v671 = v664
	goto L1
L148:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v26, v646)
	mBase = m.M
	v652 = m.ExcPending
	if v652 != 0 {
		goto L12
	} else {
		goto L150
	}
L149:
	;
	goto L147
L150:
	;
	if v650 != 0 {
		v646 = v650
		goto L148
	} else {
		goto L151
	}
L151:
	;
	goto L149
}
