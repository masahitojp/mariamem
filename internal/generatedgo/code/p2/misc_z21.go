package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z21btr_pcur_move_to_prevP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
	v9 = l0 + int32(4)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v13 = int32(65535)
	v15 = v10 & (v12 + v13)
	switch v15&v13 - int32(99) {
	case 0, 2:
		goto L3
	default:
		goto L2
	}
L1:
	;
	return v265
L2:
	;
	v113 = int32(0)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v122 = F__Z24page_dir_find_owner_slotPKh(m, v10)
	mBase = m.M
	if v122 <= v113 {
		v259 = v113
		goto L23
	} else {
		goto L24
	}
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 168, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v22 != int32(-1) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, l0)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	switch v15&int32(65535) - int32(99) {
	case 0, 2:
		v265 = int32(0)
		goto L1
	default:
		goto L4
	}
L6:
	;
	return int32(0)
L7:
	;
	F__ZN5mtr_t6commitEv(m, l1)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v37 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 688, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = v37
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))) = uint16(v37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v37
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 712, 4))) = v37
	v54 = l1 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4))) = v54
	v57 = l1 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = v54
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	v63 = v61 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v63)
	goto L9
L9:
	;
	v66 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, l0, int32(5), l1)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	if v66 == int32(3) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	goto L13
L13:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 168, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	if v75 == int32(-1) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l1, int32(1), v106)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L6
	} else {
		goto L21
	}
L15:
	;
	v79 = l0 + int32(4)
	v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 2))))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	switch v80&(v82-int32(1)) - int32(99) {
	case 0, 2:
		goto L16
	default:
		goto L14
	}
L16:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v88
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 168, 4)))
	v93 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 42, 1))))
	if int32(0) <= v93 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v96 = int32(116)
	goto L19
L18:
	;
	v96 = int32(112)
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v90 + v96
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l1, int32(0), int32(1))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L6
	} else {
		goto L20
	}
L20:
	;
	goto L14
L21:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = int64(1)
	return int32(1)
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v259
	v265 = base.B2i32(v259 != int32(0))
	goto L1
L23:
	;
	goto L22
L24:
	;
	v126 = int32(0) - v121
	v127 = v126 & v10
	v132 = int32(8)
	v133 = v127 + v121 - v122<<(uint(int32(1))%32) - v132
	v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 2))))
	v139 = v134<<(uint(v132)%32) | int32(base.Ui32(v134)>>(uint(v132)%32))
	v141 = v139 & int32(65535)
	if base.Ui32(v141) < base.Ui32(int32(99)) {
		v259 = v113
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v144 = v126 & v133
	v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(40))), 0, 2))))
	v148 = int32(8)
	if base.Ui32((v147<<(uint(v148)%32)|int32(base.Ui32(v147)>>(uint(v148)%32)))&int32(65535)) < base.Ui32(v141) {
		v259 = v113
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v158 = v144 + v139&int32(65535)
	v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 42, 1))))
	if v159 < int32(0) {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	v259 = v247
	goto L23
L28:
	;
	v215 = v158
	goto L43
L29:
	;
	v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 64, 2))))
	if v211 != 0 {
		v247 = v167
		goto L27
	} else {
		goto L42
	}
L30:
	;
	v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 64, 2))))
	if v208 == int32(0) {
		v247 = v167
		goto L27
	} else {
		goto L41
	}
L31:
	;
	v167 = v158
	goto L34
L32:
	;
	goto L33
L33:
	;
	if v10 != v158 {
		goto L28
	} else {
		goto L40
	}
L34:
	;
	v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167-int32(2))), 0, 2))))
	if v176 == int32(0) {
		v259 = v113
		goto L23
	} else {
		goto L36
	}
L35:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167-int32(3))), 0, 1))))
	switch v203 & int32(7) {
	case 0, 4:
		goto L30
	case 1:
		goto L29
	case 2:
		v247 = v167
		goto L27
	default:
		v259 = v113
		goto L23
	}
L36:
	;
	v179 = int32(8)
	v187 = (v121 - int32(1)) & (v167 + (v176<<(uint(v179)%32)|int32(base.Ui32(v176)>>(uint(v179)%32)))&int32(65535))
	if base.Ui32(v187) < base.Ui32(int32(99)) {
		v259 = v113
		goto L23
	} else {
		goto L37
	}
L37:
	;
	v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(40))), 0, 2))))
	v191 = int32(8)
	if base.Ui32((v190<<(uint(v191)%32)|int32(base.Ui32(v190)>>(uint(v191)%32)))&int32(65535)) < base.Ui32(v187) {
		v259 = v113
		goto L23
	} else {
		goto L38
	}
L38:
	;
	v199 = v187 + v127
	if v10 != v199 {
		v167 = v199
		goto L34
	} else {
		goto L39
	}
L39:
	;
	goto L35
L40:
	;
	v247 = int32(0)
	goto L27
L41:
	;
	v259 = v113
	goto L23
L42:
	;
	v259 = v113
	goto L23
L43:
	;
	v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215-int32(2))), 0, 2))))
	v225 = int32(8)
	v231 = (v224<<(uint(v225)%32) | int32(base.Ui32(v224)>>(uint(v225)%32))) & int32(65535)
	if base.Ui32(v231) < base.Ui32(int32(101)) {
		v259 = v113
		goto L23
	} else {
		goto L45
	}
L44:
	;
	v247 = v215
	goto L27
L45:
	;
	v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(40))), 0, 2))))
	v235 = int32(8)
	if base.Ui32((v234<<(uint(v235)%32)|int32(base.Ui32(v234)>>(uint(v235)%32)))&int32(65535)) < base.Ui32(v231) {
		v259 = v113
		goto L23
	} else {
		goto L46
	}
L46:
	;
	v243 = v231 + v127
	if v10 != v243 {
		v215 = v243
		goto L43
	} else {
		goto L47
	}
L47:
	;
	goto L44
}
func F__Z21check_simple_equalityP3THDRKN12Value_source7ContextEP4ItemS6_P10COND_EQUAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v98 int32
	_ = v98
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
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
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
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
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
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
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
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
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
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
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
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v471 int32
	_ = v471
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v537 int32
	_ = v537
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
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
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v607 int32
	_ = v607
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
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
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v659 int32
	_ = v659
	var v662 int32
	_ = v662
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v697 int32
	_ = v697
	v6 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v18 + int32(16)
	return v697
L2:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 112, 4)))
	v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L3
	} else {
		goto L24
	}
L3:
	;
	return int32(0)
L4:
	;
	if v22 != int32(12) {
		v63 = l2
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 856, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L3
	} else {
		goto L7
	}
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4)))
	if v33 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	switch v30 {
	case 0, 2:
		goto L6
	default:
		v63 = l2
		goto L2
	}
L8:
	;
	if v42 != 0 {
		v697 = v6
		goto L1
	} else {
		goto L15
	}
L9:
	;
	v42 = int32(0)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v37 = v33
	goto L12
L12:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 164, 4)))
	if v39 != 0 {
		v37 = v39
		goto L12
	} else {
		goto L14
	}
L13:
	;
	v42 = v37
	goto L8
L14:
	;
	goto L13
L15:
	;
	if v30 != int32(2) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 396, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L3
	} else {
		goto L22
	}
L17:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	if v45 == int32(1) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 396, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L3
	} else {
		goto L19
	}
L19:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 236, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int64)(m, v50)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	if v54 == int64(0) {
		v697 = v6
		goto L1
	} else {
		goto L21
	}
L21:
	;
	goto L16
L22:
	;
	v63 = v61
	goto L2
L23:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 112, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32) int32)(m, v63)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L3
	} else {
		goto L46
	}
L24:
	;
	if v67 != int32(12) {
		v106 = l3
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 856, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L3
	} else {
		goto L27
	}
L26:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 140, 4)))
	if v76 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	switch v73 {
	case 0, 2:
		goto L26
	default:
		v106 = l3
		goto L23
	}
L28:
	;
	if v85 != 0 {
		v697 = v6
		goto L1
	} else {
		goto L35
	}
L29:
	;
	v85 = int32(0)
	goto L28
L30:
	;
	goto L31
L31:
	;
	v80 = v76
	goto L32
L32:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 164, 4)))
	if v82 != 0 {
		v80 = v82
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v85 = v80
	goto L28
L34:
	;
	goto L33
L35:
	;
	if v73 != int32(2) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 396, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L3
	} else {
		goto L42
	}
L37:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	if v88 == int32(1) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 396, 4)))
	v93 = m.T0[v92].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L3
	} else {
		goto L39
	}
L39:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 236, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32) int64)(m, v93)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L3
	} else {
		goto L40
	}
L40:
	;
	if v97 == int64(0) {
		v697 = v6
		goto L1
	} else {
		goto L41
	}
L41:
	;
	goto L36
L42:
	;
	v106 = v104
	goto L23
L43:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v682 = F__ZN10Item_equalC2EP3THDPK12Type_handlerP4ItemS6_b(m, v377, l0, v680, l2, l3, int32(0))
	mBase = m.M
	v683 = m.ExcPending
	if v683 != 0 {
		goto L3
	} else {
		goto L279
	}
L44:
	;
	v697 = int32(0)
	goto L1
L45:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 112, 4)))
	v387 = m.T0[v386].(func(*base.Module, int32) int32)(m, v63)
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L3
	} else {
		goto L167
	}
L46:
	;
	if v110 != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 112, 4)))
	v114 = m.T0[v113].(func(*base.Module, int32) int32)(m, v106)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L3
	} else {
		goto L48
	}
L48:
	;
	if v114 != 0 {
		goto L45
	} else {
		goto L49
	}
L49:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 140, 4)))
	if v117 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v126 != 0 {
		goto L45
	} else {
		goto L57
	}
L51:
	;
	v126 = int32(0)
	goto L50
L52:
	;
	goto L53
L53:
	;
	v121 = v117
	goto L54
L54:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 164, 4)))
	if v123 != 0 {
		v121 = v123
		goto L54
	} else {
		goto L56
	}
L55:
	;
	v126 = v121
	goto L50
L56:
	;
	goto L55
L57:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 140, 4)))
	if v128 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if v137 != 0 {
		goto L45
	} else {
		goto L65
	}
L59:
	;
	v137 = int32(0)
	goto L58
L60:
	;
	goto L61
L61:
	;
	v132 = v128
	goto L62
L62:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 164, 4)))
	if v134 != 0 {
		v132 = v134
		goto L62
	} else {
		goto L64
	}
L63:
	;
	v137 = v132
	goto L58
L64:
	;
	goto L63
L65:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 152, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 152, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 148, 4)))
	v142 = m.T0[v141].(func(*base.Module, int32, int32) int32)(m, v138, v139)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L3
	} else {
		goto L67
	}
L66:
	;
	v242 = F__Z15find_item_equalP10COND_EQUALP5FieldPb(m, l4, v138, v18+int32(15))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L3
	} else {
		goto L93
	}
L67:
	;
	if v142 != 0 {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v144 = int32(0)
	if v138 == v144 {
		v235 = v144
		goto L69
	} else {
		goto L70
	}
L69:
	;
	if v235 != 0 {
		goto L66
	} else {
		goto L92
	}
L70:
	;
	v150 = F___dynamic_cast(m, v138, int32(16042980), int32(16946176), int32(0))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L3
	} else {
		goto L71
	}
L71:
	;
	if v139 == int32(0) {
		v231 = v6
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v235 = v231
	goto L69
L73:
	;
	if v150 == int32(0) {
		v231 = v6
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v159 = F___dynamic_cast(m, v139, int32(16042980), int32(16946176), int32(0))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L3
	} else {
		goto L75
	}
L75:
	;
	if v159 == int32(0) {
		v231 = v6
		goto L72
	} else {
		goto L76
	}
L76:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 244, 4)))
	v165 = m.T0[v164].(func(*base.Module, int32) int32)(m, v138)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L3
	} else {
		goto L77
	}
L77:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 244, 4)))
	v169 = m.T0[v168].(func(*base.Module, int32) int32)(m, v139)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L3
	} else {
		goto L78
	}
L78:
	;
	if v165 != v169 {
		v231 = v6
		goto L72
	} else {
		goto L79
	}
L79:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 444, 4)))
	v174 = m.T0[v173].(func(*base.Module, int32) int32)(m, v139)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L3
	} else {
		goto L80
	}
L80:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 444, 4)))
	v178 = m.T0[v177].(func(*base.Module, int32) int32)(m, v138)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L3
	} else {
		goto L81
	}
L81:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 32, 4)))
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 1868, 1))))
	goto L82
L82:
	;
	if base.B2i32(v178 == int32(18485088))&base.B2i32(v174 == int32(18486656))&int32(base.Ui32(v187&int32(32))>>(uint(int32(5))%32)) == int32(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 444, 4)))
	v197 = m.T0[v196].(func(*base.Module, int32) int32)(m, v138)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L3
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 492, 4)))
	v222 = m.T0[v221].(func(*base.Module, int32) int32)(m, v138)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L3
	} else {
		goto L90
	}
L86:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 444, 4)))
	v201 = m.T0[v200].(func(*base.Module, int32) int32)(m, v139)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L3
	} else {
		goto L87
	}
L87:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 32, 4)))
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 1868, 1))))
	goto L88
L88:
	;
	if base.B2i32(v201 == int32(18485088))&base.B2i32(v197 == int32(18486656))&int32(base.Ui32(v210&int32(32))>>(uint(int32(5))%32)) == int32(0) {
		v231 = v6
		goto L72
	} else {
		goto L89
	}
L89:
	;
	goto L85
L90:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 492, 4)))
	v226 = m.T0[v225].(func(*base.Module, int32) int32)(m, v139)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L3
	} else {
		goto L91
	}
L91:
	;
	v231 = base.B2i32(v222 == v226)
	goto L72
L92:
	;
	v697 = int32(0)
	goto L1
L93:
	;
	v246 = F__Z15find_item_equalP10COND_EQUALP5FieldPb(m, l4, v139, v18+int32(14))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L3
	} else {
		goto L94
	}
L94:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 144, 4)))
	v250 = m.T0[v249].(func(*base.Module, int32, int32) int32)(m, v138, v139)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L3
	} else {
		goto L95
	}
L95:
	;
	if v250 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4)))
	if v252 != 0 {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	goto L98
L98:
	;
	if v242 != 0 {
		goto L102
	} else {
		goto L103
	}
L99:
	;
	v697 = base.B2i32(v242 != int32(0))
	goto L1
L100:
	;
	goto L101
L101:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 484, 4)))
	v257 = int32(0)
	v697 = base.B2i32(v256 == v257) | base.B2i32(v242 != v257)
	goto L1
L102:
	;
	if v242 == v246 {
		v697 = int32(1)
		goto L1
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 15, 1))))
	if v265 != int32(1) {
		goto L107
	} else {
		goto L108
	}
L105:
	;
	goto L104
L106:
	;
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 14, 1))))
	if v287 != int32(1) {
		goto L121
	} else {
		goto L122
	}
L107:
	;
	v286 = v242
	goto L106
L108:
	;
	goto L109
L109:
	;
	goto L110
L110:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v270 = F_alloc_root(m, v268, int32(176))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	if v270 != 0 {
		goto L115
	} else {
		goto L116
	}
L112:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L3
	} else {
		goto L114
	}
L113:
	;
	goto L111
L114:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L115:
	;
	F__ZN10Item_equalC2EP3THDPS_(m, v270, l0, v242)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L3
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 156, 4))) = v63
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v284 = F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root(m, l4+int32(8), v270, v283)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L3
	} else {
		goto L119
	}
L118:
	;
	goto L117
L119:
	;
	v286 = v270
	goto L106
L120:
	;
	if v286 != 0 {
		goto L134
	} else {
		goto L135
	}
L121:
	;
	v308 = v246
	goto L120
L122:
	;
	goto L123
L123:
	;
	goto L124
L124:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v292 = F_alloc_root(m, v290, int32(176))
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	if v292 != 0 {
		goto L129
	} else {
		goto L130
	}
L126:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L3
	} else {
		goto L128
	}
L127:
	;
	goto L125
L128:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L129:
	;
	F__ZN10Item_equalC2EP3THDPS_(m, v292, l0, v246)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L3
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 156, 4))) = v106
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v306 = F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root(m, l4+int32(8), v292, v305)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L3
	} else {
		goto L133
	}
L132:
	;
	goto L131
L133:
	;
	v308 = v292
	goto L120
L134:
	;
	if v308 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	goto L136
L136:
	;
	if v308 != 0 {
		goto L150
	} else {
		goto L151
	}
L137:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__ZN10Item_equal3addEP4ItemP11st_mem_root(m, v286, l3, v311)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L3
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	F__ZN10Item_equal5mergeEP3THDPS_(m, v286, l0, v308)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L3
	} else {
		goto L141
	}
L140:
	;
	v697 = int32(1)
	goto L1
L141:
	;
	v318 = l4 + int32(8)
	v321 = v318
	goto L142
L142:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 4, 4)))
	if v335 != v308 {
		v321 = v334
		goto L142
	} else {
		goto L144
	}
L143:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	v340 = v338 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v340
	if v340 != 0 {
		goto L146
	} else {
		goto L147
	}
L144:
	;
	goto L143
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = v337
	v697 = int32(1)
	goto L1
L146:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	if v342 != v343 {
		goto L145
	} else {
		goto L149
	}
L147:
	;
	v345 = v318
	goto L148
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v345
	goto L145
L149:
	;
	v345 = v321
	goto L148
L150:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__ZN10Item_equal3addEP4ItemP11st_mem_root(m, v308, l2, v350)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L3
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 92, 4)))
	v356 = m.T0[v355].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L3
	} else {
		goto L154
	}
L153:
	;
	v697 = int32(1)
	goto L1
L154:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 116, 4)))
	v360 = m.T0[v359].(func(*base.Module, int32) int32)(m, v356)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L3
	} else {
		goto L155
	}
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v360
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 92, 4)))
	v367 = m.T0[v366].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L3
	} else {
		goto L156
	}
L156:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 116, 4)))
	v371 = m.T0[v370].(func(*base.Module, int32) int32)(m, v367)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L3
	} else {
		goto L157
	}
L157:
	;
	v373 = F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler(m, v18+int32(8), v371)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L3
	} else {
		goto L158
	}
L158:
	;
	if v373 != 0 {
		goto L44
	} else {
		goto L159
	}
L159:
	;
	goto L160
L160:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v377 = F_alloc_root(m, v375, int32(176))
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L3
	} else {
		goto L164
	}
L163:
	;
	goto L43
L164:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L165:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 152, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 528, 4)))
	v441 = m.T0[v440].(func(*base.Module, int32, int32) int32)(m, v438, v436)
	mBase = m.M
	v442 = m.ExcPending
	if v442 != 0 {
		goto L3
	} else {
		goto L195
	}
L166:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 112, 4)))
	v412 = m.T0[v411].(func(*base.Module, int32) int32)(m, v106)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L3
	} else {
		goto L181
	}
L167:
	;
	if v387 != 0 {
		goto L166
	} else {
		goto L168
	}
L168:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 140, 4)))
	if v390 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	if v399 != 0 {
		goto L166
	} else {
		goto L176
	}
L170:
	;
	v399 = int32(0)
	goto L169
L171:
	;
	goto L172
L172:
	;
	v394 = v390
	goto L173
L173:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 164, 4)))
	if v396 != 0 {
		v394 = v396
		goto L173
	} else {
		goto L175
	}
L174:
	;
	v399 = v394
	goto L169
L175:
	;
	goto L174
L176:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 284, 4)))
	v402 = m.T0[v401].(func(*base.Module, int32) int32)(m, v106)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L3
	} else {
		goto L177
	}
L177:
	;
	if v402 == int32(0) {
		goto L166
	} else {
		goto L178
	}
L178:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 800, 4)))
	v408 = m.T0[v407].(func(*base.Module, int32) int32)(m, v106)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L3
	} else {
		goto L179
	}
L179:
	;
	if v408 != 0 {
		goto L166
	} else {
		goto L180
	}
L180:
	;
	v435 = v63
	v436 = v106
	v437 = l2
	goto L165
L181:
	;
	if v412 != 0 {
		v697 = v6
		goto L1
	} else {
		goto L182
	}
L182:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 140, 4)))
	if v415 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	if v424 != 0 {
		v697 = v6
		goto L1
	} else {
		goto L190
	}
L184:
	;
	v424 = int32(0)
	goto L183
L185:
	;
	goto L186
L186:
	;
	v419 = v415
	goto L187
L187:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 164, 4)))
	if v421 != 0 {
		v419 = v421
		goto L187
	} else {
		goto L189
	}
L188:
	;
	v424 = v419
	goto L183
L189:
	;
	goto L188
L190:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 284, 4)))
	v427 = m.T0[v426].(func(*base.Module, int32) int32)(m, v63)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L3
	} else {
		goto L191
	}
L191:
	;
	if v427 == int32(0) {
		v697 = v6
		goto L1
	} else {
		goto L192
	}
L192:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 800, 4)))
	v433 = m.T0[v432].(func(*base.Module, int32) int32)(m, v63)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L3
	} else {
		goto L193
	}
L193:
	;
	if v433 != 0 {
		v697 = v6
		goto L1
	} else {
		goto L194
	}
L194:
	;
	v435 = v106
	v436 = v63
	v437 = l3
	goto L165
L195:
	;
	if v441 == int32(0) {
		v697 = v6
		goto L1
	} else {
		goto L196
	}
L196:
	;
	v445 = int32(0)
	if l4 == v445 {
		v537 = v445
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 152, 4)))
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 536, 4)))
	v550 = m.T0[v549].(func(*base.Module, int32, int32, int32, int32) int32)(m, v547, l0, l1, v436)
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L3
	} else {
		goto L228
	}
L198:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 152, 4)))
	v462 = l4
	v463 = v6
	goto L200
L199:
	;
	goto L210
L200:
	;
	v471 = v462 + int32(8)
	goto L203
L201:
	;
	v537 = int32(0)
	goto L197
L202:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 4, 4)))
	if v490 != 0 {
		v462 = v490
		v463 = int32(1)
		goto L200
	} else {
		goto L209
	}
L203:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 4, 4)))
	if v482 == int32(0) {
		goto L202
	} else {
		goto L205
	}
L204:
	;
	if v463 != 0 {
		goto L199
	} else {
		goto L208
	}
L205:
	;
	v485 = F__ZN10Item_equal8containsEP5Field(m, v482, v448)
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L3
	} else {
		goto L206
	}
L206:
	;
	if v485 == int32(0) {
		v471 = v481
		goto L203
	} else {
		goto L207
	}
L207:
	;
	goto L204
L208:
	;
	v537 = v482
	goto L197
L209:
	;
	goto L201
L210:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v494 = F_alloc_root(m, v492, int32(176))
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L212
	} else {
		goto L213
	}
L211:
	;
	if v494 != 0 {
		goto L215
	} else {
		goto L216
	}
L212:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L3
	} else {
		goto L214
	}
L213:
	;
	goto L211
L214:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L215:
	;
	F__ZN10Item_equalC2EP3THDPS_(m, v494, l0, v482)
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L3
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	goto L219
L218:
	;
	goto L217
L219:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v506 = F_alloc_root(m, v504, int32(8))
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	if v506 == int32(0) {
		goto L225
	} else {
		goto L226
	}
L221:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L3
	} else {
		goto L223
	}
L222:
	;
	goto L220
L223:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 156, 4))) = v435
	v537 = v494
	goto L197
L225:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4))) = int32(0)
	goto L224
L226:
	;
	goto L227
L227:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4))) = v494
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4))) = int32(18586424)
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 4))) = v506
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v525
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v527 + int32(1)
	goto L224
L228:
	;
	if v550 == int32(0) {
		v697 = v6
		goto L1
	} else {
		goto L229
	}
L229:
	;
	if v537 != 0 {
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v554 = m.G0
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 152, 1))))
	if v555 != 0 {
		goto L233
	} else {
		goto L234
	}
L231:
	;
	goto L232
L232:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 92, 4)))
	v616 = m.T0[v615].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L3
	} else {
		goto L256
	}
L233:
	;
	v697 = int32(1)
	goto L1
L234:
	;
	v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 144, 1))))
	if v556 == int32(0) {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	if v563 == int32(0) {
		goto L233
	} else {
		goto L252
	}
L236:
	;
	v559 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 144, 1))) = uint8(v559)
	goto L239
L237:
	;
	goto L238
L238:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 164, 4)))
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 132, 4)))
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 4, 4)))
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 0, 4)))
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 560, 4)))
	v578 = m.T0[v577].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v571, l0, v537+int32(128), v550, v575)
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L3
	} else {
		goto L244
	}
L239:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v563 = F_alloc_root(m, v561, int32(8))
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	m.ExcPending = 0
	m.G0 = v554
	F__ZSt9terminatev(m)
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L3
	} else {
		goto L243
	}
L242:
	;
	goto L235
L243:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L244:
	;
	v580 = int32(1)
	v581 = v578 ^ v580
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 152, 1))) = uint8(v581)
	v583 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 144, 1))))
	if v583 != v580 {
		goto L245
	} else {
		goto L246
	}
L245:
	;
	if v578 != 0 {
		goto L248
	} else {
		goto L249
	}
L246:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 140, 4)))
	if v586 != int32(1) {
		goto L245
	} else {
		goto L247
	}
L247:
	;
	v589 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 153, 1))) = uint8(v589)
	goto L245
L248:
	;
	v591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 153, 1))))
	if v591 != int32(1) {
		goto L233
	} else {
		goto L251
	}
L249:
	;
	goto L250
L250:
	;
	v594 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 112, 1))) = uint8(v594)
	goto L233
L251:
	;
	goto L250
L252:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 4, 4))) = v550
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 4))) = v598
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 136, 4)))
	if v601 == v537+int32(132) {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 136, 4))) = v563
	goto L255
L254:
	;
	goto L255
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 132, 4))) = v563
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 140, 4))) = v607 + int32(1)
	goto L233
L256:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 4)))
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 116, 4)))
	v620 = m.T0[v619].(func(*base.Module, int32) int32)(m, v616)
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L3
	} else {
		goto L257
	}
L257:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v620
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 92, 4)))
	v627 = m.T0[v626].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v628 = m.ExcPending
	if v628 != 0 {
		goto L3
	} else {
		goto L258
	}
L258:
	;
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627)), 0, 4)))
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 116, 4)))
	v631 = m.T0[v630].(func(*base.Module, int32) int32)(m, v627)
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L3
	} else {
		goto L259
	}
L259:
	;
	v633 = F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler(m, v18+int32(4), v631)
	mBase = m.M
	v634 = m.ExcPending
	if v634 != 0 {
		goto L3
	} else {
		goto L260
	}
L260:
	;
	if v633 != 0 {
		v697 = v6
		goto L1
	} else {
		goto L261
	}
L261:
	;
	goto L262
L262:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v637 = F_alloc_root(m, v635, int32(176))
	mBase = m.M
	v638 = m.ExcPending
	if v638 != 0 {
		goto L264
	} else {
		goto L265
	}
L263:
	;
	if v637 != 0 {
		goto L267
	} else {
		goto L268
	}
L264:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v644 = m.ExcPending
	if v644 != 0 {
		goto L3
	} else {
		goto L266
	}
L265:
	;
	goto L263
L266:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L267:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v647 = F__ZN10Item_equalC2EP3THDPK12Type_handlerP4ItemS6_b(m, v637, l0, v645, v550, v437, int32(1))
	mBase = m.M
	v648 = m.ExcPending
	if v648 != 0 {
		goto L3
	} else {
		goto L270
	}
L268:
	;
	goto L269
L269:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 156, 4))) = v435
	goto L271
L270:
	;
	goto L269
L271:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v652 = F_alloc_root(m, v650, int32(8))
	mBase = m.M
	v653 = m.ExcPending
	if v653 != 0 {
		goto L273
	} else {
		goto L274
	}
L272:
	;
	if v652 == int32(0) {
		goto L276
	} else {
		goto L277
	}
L273:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L3
	} else {
		goto L275
	}
L274:
	;
	goto L272
L275:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L276:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 4))) = int32(0)
	v697 = int32(1)
	goto L1
L277:
	;
	goto L278
L278:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 4, 4))) = v637
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4))) = int32(18586424)
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4))) = v652
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v672
	v674 = int32(1)
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v675 + v674
	v697 = v674
	goto L1
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682)), 156, 4))) = v63
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v688 = F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root(m, l4+int32(8), v682, v687)
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L3
	} else {
		goto L280
	}
L280:
	;
	v697 = int32(1)
	goto L1
}
func F__Z21ddl_log_execute_entryP3THDj(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v4 = F___pthread_mutex_lock(m, int32(27500920))
	F__ZL29ddl_log_execute_entry_no_lockP3THDj(m, l0, l1)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v10 = F___pthread_mutex_unlock(m, int32(27500920))
		return int32(0)
	}
}
func F__Z21fill_schema_collationP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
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
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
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
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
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
	var v310 int32
	_ = v310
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
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int64
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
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
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int64
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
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
	var v410 int32
	_ = v410
	var v417 int32
	_ = v417
	var v447 int32
	_ = v447
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2384, 4)))
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v24 = v23
	goto L3
L2:
	;
	v24 = int32(0)
	goto L3
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v32 = int32(0)
	goto L5
L4:
	;
	m.G0 = v19 + int32(16)
	return v447
L5:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 18919296, 4)))
	if v47 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v447 = int32(0)
	goto L4
L7:
	;
	if base.Ui32(v32) < base.Ui32(int32(16380)) {
		v32 = v32 + int32(4)
		goto L5
	} else {
		goto L102
	}
L8:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4)))
	if v50&int32(2592) != int32(544) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2640, 4)))
	if int32(0) < v55 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v139 = int32(-4)
	goto L25
L11:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v115 | int32(16)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
	v136 = v119
	goto L10
L12:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v63 = v55 - int32(1)
	v67 = int32(0)
	goto L15
L13:
	;
	goto L14
L14:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v111 | int32(16)
	v136 = v47
	goto L10
L15:
	;
	v80 = int32(base.Ui32(v63+v67) >> (uint(int32(1)) % 32))
	v83 = l0 + int32(2576) + v80<<(uint(int32(3))%32)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if v85 == v58 {
		goto L11
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	v89 = base.B2i32(base.Ui32(v85) < base.Ui32(v58))
	if base.Ui32(v85) < base.Ui32(v58) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v90 = v80 + int32(1)
	goto L20
L19:
	;
	v90 = v67
	goto L20
L20:
	;
	if base.Ui32(v85) < base.Ui32(v58) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v93 = v63
	goto L23
L22:
	;
	v93 = v80 - int32(1)
	goto L23
L23:
	;
	if v90 <= v93 {
		v63 = v93
		v67 = v90
		goto L15
	} else {
		goto L24
	}
L24:
	;
	goto L16
L25:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(18919300))), 0, 4)))
	if v156 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L7
L27:
	;
	v417 = v139 + int32(4)
	if base.Ui32(v417) < base.Ui32(int32(16380)) {
		v139 = v417
		goto L25
	} else {
		goto L101
	}
L28:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 13, 1))))
	if v159&int32(2) == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v164 = int32(16)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v164)), 0, 4)))
	v168 = v156 + v164
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	if v166 != v169 {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	if v24 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 108, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 56, 4)))
	m.T0[v182].(func(*base.Module, int32, int32, int32))(m, v19+int32(8), v156, int32(1))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v173 == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 24, 4)))
	v177 = F__Z17wild_case_comparePK15charset_info_stPKcS3_(m, v28, v176, v24)
	mBase = m.M
	if v177 != 0 {
		goto L27
	} else {
		goto L34
	}
L34:
	;
	goto L31
L35:
	;
	return int32(0)
L36:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 108, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 56, 4)))
	m.T0[v189].(func(*base.Module, int32, int32, int32))(m, v19, v156, int32(0))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v192 == v193 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 424, 4)))
	if v253 != 0 {
		goto L58
	} else {
		goto L59
	}
L39:
	;
	v195 = int32(0)
	if v192 == v195 {
		v251 = v195
		goto L38
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 1))))
	if v230&int32(64) != 0 {
		goto L53
	} else {
		goto L54
	}
L42:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v200 = int32(0)
	if v192 == v200 {
		v224 = v200
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if v224 == int32(0) {
		v251 = v195
		goto L38
	} else {
		goto L52
	}
L44:
	;
	goto L43
L45:
	;
	v205 = v198
	v206 = v199
	v207 = v192
	goto L46
L46:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))))
	if v211 == v212 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v224 = v211 - v212
	goto L44
L48:
	;
	v214 = int32(1)
	v219 = v207 - v214
	if v219 != 0 {
		v205 = v205 + v214
		v206 = v206 + v214
		v207 = v219
		goto L46
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	goto L47
L51:
	;
	v224 = v200
	goto L44
L52:
	;
	goto L41
L53:
	;
	v251 = int32(0)
	goto L38
L54:
	;
	goto L55
L55:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(20))), 0, 4)))
	if v236 != int32(7) {
		goto L27
	} else {
		goto L56
	}
L56:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(3))), 0, 4)))
	if v240^int32(946238581)|(v245^int32(878865720)) != 0 {
		goto L27
	} else {
		goto L57
	}
L57:
	;
	v251 = int32(1)
	goto L38
L58:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 288, 4)))
	base.MemoryCopy(m, v254, v255, v253)
	goto L60
L59:
	;
	goto L60
L60:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 48, 4)))
	v263 = m.T0[v262].(func(*base.Module, int32, int32, int32, int32) int32)(m, v258, v259, v260, v28)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L35
	} else {
		goto L61
	}
L61:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 4, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 8, 4)))
	if v251 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v370 = int32(1)
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 16, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 12, 4)))
	v377 = int32(0) - v374&v370
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 48, 4)))
	v384 = m.T0[v383].(func(*base.Module, int32, int32, int32, int32) int32)(m, v372, v377&int32(8498966), v377&int32(3), v28)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L35
	} else {
		goto L96
	}
L63:
	;
	if v267 != 0 {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	goto L65
L65:
	;
	if v267 != 0 {
		goto L76
	} else {
		goto L77
	}
L66:
	;
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 1))))
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 102, 1))))
	v270 = v268 | v269
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 1))) = uint8(v270)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v273 = v272
	goto L68
L67:
	;
	v273 = v265
	goto L68
L68:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 8, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 8, 4)))
	if v275 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))))
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 102, 1))))
	v278 = v276 | v277
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))) = uint8(v278)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v281 = v280
	goto L71
L70:
	;
	v281 = v273
	goto L71
L71:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 12, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 8, 4)))
	if v283 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 1))))
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 102, 1))))
	v286 = v284 | v285
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 1))) = uint8(v286)
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v289 = v288
	goto L74
L73:
	;
	v289 = v281
	goto L74
L74:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 28, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 8, 4)))
	if v291 == int32(0) {
		goto L62
	} else {
		goto L75
	}
L75:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 1))))
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 102, 1))))
	v296 = v294 | v295
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 1))) = uint8(v296)
	goto L62
L76:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 1))))
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 102, 1))))
	v302 = v298 & (v299 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 1))) = uint8(v302)
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4)))
	v306 = v305
	goto L78
L77:
	;
	v306 = v266
	goto L78
L78:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(20))), 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 48, 4)))
	v313 = m.T0[v312].(func(*base.Module, int32, int32, int32, int32) int32)(m, v306, v307, v310, v28)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L35
	} else {
		goto L79
	}
L79:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 8, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 8, 4)))
	if v317 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))))
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 102, 1))))
	v322 = v318 & (v319 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))) = uint8(v322)
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 8, 4)))
	v326 = v325
	goto L82
L81:
	;
	v326 = v316
	goto L82
L82:
	;
	v327 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 72, 4)))
	v331 = m.T0[v330].(func(*base.Module, int32, int64, int32) int32)(m, v326, v327, int32(1))
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L35
	} else {
		goto L83
	}
L83:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 12, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 8, 4)))
	if v335 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 1))))
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 102, 1))))
	v340 = v336 & (v337 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 1))) = uint8(v340)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 12, 4)))
	v344 = v343
	goto L86
L85:
	;
	v344 = v334
	goto L86
L86:
	;
	v347 = base.B2i32(v156 == v136)
	if v156 == v136 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v348 = int32(8498966)
	goto L89
L88:
	;
	v348 = int32(0)
	goto L89
L89:
	;
	if v156 == v136 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v351 = int32(3)
	goto L92
L91:
	;
	v351 = int32(0)
	goto L92
L92:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 48, 4)))
	v354 = m.T0[v353].(func(*base.Module, int32, int32, int32, int32) int32)(m, v344, v348, v351, v28)
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L35
	} else {
		goto L93
	}
L93:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 32, 4)))
	if v356 == int32(0) {
		goto L62
	} else {
		goto L94
	}
L94:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 28, 4)))
	v361 = F_strlen(m, v356)
	mBase = m.M
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 48, 4)))
	v364 = m.T0[v363].(func(*base.Module, int32, int32, int32, int32) int32)(m, v360, v356, v361, v28)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L35
	} else {
		goto L95
	}
L95:
	;
	goto L62
L96:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 20, 4)))
	v388 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 80, 4))))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 72, 4)))
	v392 = m.T0[v391].(func(*base.Module, int32, int64, int32) int32)(m, v387, v388, int32(1))
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L35
	} else {
		goto L97
	}
L97:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 24, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 12, 4)))
	v399 = int32(1)
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 72, 4)))
	v407 = m.T0[v406].(func(*base.Module, int32, int64, int32) int32)(m, v395, base.I64_extend_i32_u(int32(base.Ui32(v396)>>(uint(int32(17))%32))&v399+v399), v399)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L35
	} else {
		goto L98
	}
L98:
	;
	v409 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v29)
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		goto L35
	} else {
		goto L99
	}
L99:
	;
	if v409 != 0 {
		v447 = v370
		goto L4
	} else {
		goto L100
	}
L100:
	;
	goto L27
L101:
	;
	goto L26
L102:
	;
	goto L6
}
func F__Z21fts_ast_string_createPKhm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	v6 = F___wrap_malloc(m, int32(8))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v12 = F___wrap_malloc(m, l1+int32(1))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v12
			if l1 != 0 {
				base.MemoryCopy(m, v12, l0, l1)
			} else {
			}
			v18 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v12)), 0, 1))) = uint8(v18)
			return v6
		}
	}
}
func F__Z21fts_index_fetch_nodesP5trx_tPP10que_fork_tP11fts_table_tPK12fts_string_tP11fts_fetch_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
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
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v161 int32
	_ = v161
	v8 = m.G0
	v10 = v8 - int32(816)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8498098)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8780511), int32(8702357), int32(522))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L6
	} else {
		goto L49
	}
L2:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m, v42, int32(8699204), v44, l4)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L6
	} else {
		goto L12
	}
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4)))
	v42 = v15
	goto L2
L4:
	;
	goto L5
L5:
	;
	v16 = F__Z16pars_info_createv(m)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v20 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v24 = F__ZL16fts_select_indexPK15charset_info_stPKhm(m, v21, v22, v23)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24<<(uint(int32(3))%32)+int32(16859664))), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v30
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, l2, v10+int32(144), int32(0))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v16, int32(8637301), v10+int32(144))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v42 = v16
	goto L2
L12:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m, v42, int32(8660584), v48, v49)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v52 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v56 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, l2, v42, int32(8804603))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L6
	} else {
		goto L17
	}
L15:
	;
	v59 = v52
	goto L16
L16:
	;
	v60 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, l0, v59)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L6
	} else {
		goto L19
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v56
	v59 = v56
	goto L16
L18:
	;
	m.G0 = v10 + int32(816)
	return v151
L19:
	;
	if v60 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v67 = v60
	goto L23
L21:
	;
	goto L22
L22:
	;
	F__Z20trx_commit_for_mysqlP5trx_t(m, l0)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L6
	} else {
		goto L48
	}
L23:
	;
	v70 = F__ZN5trx_t8rollbackEPKy(m, l0, int32(0))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L6
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	if v67 == int32(33) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v129 = F__ZN2ib4warnD2Ev(m, v81)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L6
	} else {
		goto L45
	}
L27:
	;
	v75 = v10 + int32(4)
	base.MemoryFill(m, v75, int32(0), int32(140))
	v81 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v75)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L6
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v97 = v10 + int32(4)
	base.MemoryFill(m, v97, int32(0), int32(140))
	v103 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v97)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L6
	} else {
		goto L36
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 812, 4))) = int32(8915096)
	goto L31
L31:
	;
	v87 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v81, v10+int32(812))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v89 = int32(m.ExcTag)
	v90 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v93 = F__ZN2ib4warnD2Ev(m, v81)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L6
	} else {
		goto L35
	}
L34:
	;
	goto L26
L35:
	;
	{
		m.ExcTag = uint32(v89)
		m.ExcVals[0] = uint64(v90)
		m.ExcPending = 1
	}
	goto L6
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 812, 4))) = int32(8897850)
	goto L37
L37:
	;
	v109 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v103, v10+int32(812))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	F__ZN2ib5errorD2Ev(m, v103)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L6
	} else {
		goto L44
	}
L39:
	;
	v120 = int32(m.ExcTag)
	v121 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZN2ib5errorD2Ev(m, v103)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L6
	} else {
		goto L43
	}
L40:
	;
	v111 = F__ZN2ib6loggerlsE7dberr_t(m, v109, v67)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 812, 4))) = int32(8829784)
	v117 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v111, v10+int32(812))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L38
L43:
	;
	{
		m.ExcTag = uint32(v120)
		m.ExcVals[0] = uint64(v121)
		m.ExcPending = 1
	}
	goto L6
L44:
	;
	v151 = v67
	goto L18
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = int32(0)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v134 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, l0, v133)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L6
	} else {
		goto L46
	}
L46:
	;
	if v134 != 0 {
		v67 = v134
		goto L23
	} else {
		goto L47
	}
L47:
	;
	goto L24
L48:
	;
	v151 = int32(0)
	goto L18
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z21innobase_convert_namePcmPKcmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v162 int32
	_ = v162
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(672)
	m.G0 = v13
	if l2&int32(3) == v6 {
		goto L9
	} else {
		goto L10
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8756707), int32(8706166), int32(3365))
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L46
	} else {
		goto L79
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8756707), int32(8706166), int32(3365))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L46
	} else {
		goto L78
	}
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8756707), int32(8706166), int32(3365))
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L46
	} else {
		goto L77
	}
L4:
	;
	m.G0 = v13 + int32(672)
	return v241
L5:
	;
	if v162 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L6:
	;
	v162 = int32(0)
	goto L5
L7:
	;
	v140 = v132
	v141 = v133
	goto L33
L8:
	;
	if v87 == int32(0) {
		goto L6
	} else {
		goto L24
	}
L9:
	;
	v85 = l2
	v86 = l3
	v87 = base.B2i32(l3 != v6)
	goto L8
L10:
	;
	if l3 == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v27 == int32(47) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v132 = l2
	v133 = l3
	goto L7
L13:
	;
	goto L14
L14:
	;
	v31 = int32(1)
	v32 = l3 - v31
	v33 = int32(0)
	v34 = base.B2i32(v32 != v33)
	v36 = l2 + v31
	if v36&int32(3) == v33 {
		v85 = v36
		v86 = v32
		v87 = v34
		goto L8
	} else {
		goto L15
	}
L15:
	;
	if v32 == int32(0) {
		v85 = v36
		v86 = v32
		v87 = v34
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if v43 == int32(47) {
		v132 = v36
		v133 = v32
		goto L7
	} else {
		goto L17
	}
L17:
	;
	v47 = int32(2)
	v48 = l3 - v47
	v49 = int32(0)
	v50 = base.B2i32(v48 != v49)
	v52 = l2 + v47
	if v52&int32(3) == v49 {
		v85 = v52
		v86 = v48
		v87 = v50
		goto L8
	} else {
		goto L18
	}
L18:
	;
	if v48 == int32(0) {
		v85 = v52
		v86 = v48
		v87 = v50
		goto L8
	} else {
		goto L19
	}
L19:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if v59 == int32(47) {
		v132 = v52
		v133 = v48
		goto L7
	} else {
		goto L20
	}
L20:
	;
	v63 = int32(3)
	v64 = l3 - v63
	v65 = int32(0)
	v66 = base.B2i32(v64 != v65)
	v68 = l2 + v63
	if v68&v63 == v65 {
		v85 = v68
		v86 = v64
		v87 = v66
		goto L8
	} else {
		goto L21
	}
L21:
	;
	if v64 == int32(0) {
		v85 = v68
		v86 = v64
		v87 = v66
		goto L8
	} else {
		goto L22
	}
L22:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	if v75 == int32(47) {
		v132 = v68
		v133 = v64
		goto L7
	} else {
		goto L23
	}
L23:
	;
	v79 = int32(4)
	v82 = l3 - v79
	v85 = l2 + v79
	v86 = v82
	v87 = base.B2i32(v82 != int32(0))
	goto L8
L24:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if v90 == int32(47) {
		v124 = v85
		v125 = v86
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if v125 == int32(0) {
		goto L6
	} else {
		goto L32
	}
L26:
	;
	if base.Ui32(v86) < base.Ui32(int32(4)) {
		v124 = v85
		v125 = v86
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v103 = v85
	v104 = v86
	goto L28
L28:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v108 = v107 ^ int32(791621423)
	v111 = int32(-2139062144)
	if (int32(16843008)-v108|v108)&v111 != v111 {
		v132 = v103
		v133 = v104
		goto L7
	} else {
		goto L30
	}
L29:
	;
	v124 = v116
	v125 = v118
	goto L25
L30:
	;
	v115 = int32(4)
	v116 = v103 + v115
	v118 = v104 - v115
	if base.Ui32(int32(3)) < base.Ui32(v118) {
		v103 = v116
		v104 = v118
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	v132 = v124
	v133 = v125
	goto L7
L33:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
	if int32(47) == v143 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L6
L35:
	;
	v162 = v140
	goto L5
L36:
	;
	goto L37
L37:
	;
	v145 = int32(1)
	v148 = v141 - v145
	if v148 != 0 {
		v140 = v140 + v145
		v141 = v148
		goto L33
	} else {
		goto L38
	}
L38:
	;
	goto L34
L39:
	;
	if base.Ui32(int32(321)) <= base.Ui32(l3) {
		goto L3
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v185 = v162 - l2
	if base.Ui32(int32(321)) <= base.Ui32(v185) {
		goto L2
	} else {
		goto L54
	}
L42:
	;
	if l3 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	base.MemoryCopy(m, v13+int32(336), l2, l3)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v171 = v13 + int32(336)
	v173 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+l3)), 0, 1))) = uint8(v173)
	v177 = F__Z16explain_filenameP3THDPKcPcj26enum_explain_filename_mode(m, l4, v171, v13)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	return int32(0)
L47:
	;
	if base.Ui32(v177) < base.Ui32(l1) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v182 = v177
	goto L50
L49:
	;
	v182 = l1
	goto L50
L50:
	;
	if v182 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	base.MemoryCopy(m, l0, v13, v182)
	goto L53
L52:
	;
	goto L53
L53:
	;
	v241 = l0 + v182
	goto L4
L54:
	;
	if v185 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	base.MemoryCopy(m, v13+int32(336), l2, v185)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v192 = v13 + int32(336)
	v194 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v185)), 0, 1))) = uint8(v194)
	v198 = F__Z16explain_filenameP3THDPKcPcj26enum_explain_filename_mode(m, l4, v192, v13)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L46
	} else {
		goto L58
	}
L58:
	;
	if base.Ui32(v198) < base.Ui32(l1) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v201 = v198
	goto L61
L60:
	;
	v201 = l1
	goto L61
L61:
	;
	if v201 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	base.MemoryCopy(m, l0, v13, v201)
	goto L64
L63:
	;
	goto L64
L64:
	;
	v203 = l0 + v201
	if base.Ui32(l1) <= base.Ui32(v198) {
		v241 = v203
		goto L4
	} else {
		goto L65
	}
L65:
	;
	v205 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))) = uint8(v205)
	v209 = l3 + (v185 ^ int32(-1))
	if base.Ui32(int32(321)) <= base.Ui32(v209) {
		goto L1
	} else {
		goto L66
	}
L66:
	;
	if v209 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	base.MemoryCopy(m, v13+int32(336), v162+int32(1), v209)
	goto L69
L68:
	;
	goto L69
L69:
	;
	v218 = v13 + int32(336)
	v220 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v209)), 0, 1))) = uint8(v220)
	v223 = v203 + int32(1)
	v226 = F__Z16explain_filenameP3THDPKcPcj26enum_explain_filename_mode(m, l4, v218, v13)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L46
	} else {
		goto L70
	}
L70:
	;
	v230 = l1 + (v201 ^ int32(-1))
	if base.Ui32(v226) < base.Ui32(v230) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v232 = v226
	goto L73
L72:
	;
	v232 = v230
	goto L73
L73:
	;
	if v232 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	base.MemoryCopy(m, v223, v13, v232)
	goto L76
L75:
	;
	goto L76
L76:
	;
	v241 = v232 + v223
	goto L4
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L79:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z21re_setup_keyinfo_hashP6st_key(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v32 int32
	_ = v32
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 99, 1))))
	if v6&int32(64) == int32(0) {
		v14 = v4 + int32(28)
		for {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v14
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 99, 1))))
			if v20&int32(64) == int32(0) {
				v14 = v14 + int32(28)
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(4294967297)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v32 & int32(-2)
	return
}
func F__Z21row_quiesce_set_stateP12dict_table_t12ib_quiesce_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v249 int32
	_ = v249
	var v258 int32
	_ = v258
	v9 = m.G0
	v11 = v9 - int32(688)
	m.G0 = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621364, 0, 4)))
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8773493), int32(8705523), int32(722))
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L10
	} else {
		goto L79
	}
L2:
	;
	m.G0 = v11 + int32(688)
	return v249
L3:
	;
	v166 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v113, int32(292), 4)))))
	if v112 == v166 {
		goto L52
	} else {
		goto L53
	}
L4:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v16 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824295), int32(8705523), int32(657))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L10
	} else {
		goto L50
	}
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1464, 4)))
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v17, int32(1), int32(1836), int32(0))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v26&int32(16384) != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	v249 = int32(45)
	goto L2
L12:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1464, 4)))
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v29, int32(1), int32(3007), int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v36 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v249 = int32(45)
	goto L2
L16:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	F__Z20innobase_format_namePcmPKc(m, v11+int32(32), v41)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L10
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v53 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1464, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v11 + int32(32)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v44, int32(1), int32(1809), v11)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	v249 = int32(45)
	goto L2
L21:
	;
	v109 = m.G1
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(4))), 0, 4)))
	goto L33
L22:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1464, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v92
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v93, int32(1), int32(1235), v11+int32(16))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L10
	} else {
		goto L32
	}
L23:
	;
	if v26&int32(32768) == int32(0) {
		goto L21
	} else {
		goto L31
	}
L24:
	;
	v59 = v53
	goto L25
L25:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 25, 1))))
	if v64&int32(8) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v92 = int32(8855725)
	goto L22
L27:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 60, 4)))
	if v69 != 0 {
		v59 = v69
		goto L25
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	goto L26
L30:
	;
	goto L23
L31:
	;
	v92 = int32(8855814)
	goto L22
L32:
	;
	goto L21
L33:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 60, 4)))
	if v114 == int32(0) {
		goto L3
	} else {
		goto L34
	}
L34:
	;
	v120 = v114
	goto L35
L35:
	;
	v126 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v120, int32(292), 4)))))
	if v112 == v126 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L3
L37:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 60, 4)))
	if v151 != 0 {
		v120 = v151
		goto L35
	} else {
		goto L49
	}
L38:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 288, 4))) = v128 + int32(1)
	goto L37
L39:
	;
	goto L40
L40:
	;
	v133 = v120 + int32(160)
	v134 = int32(0)
	v137 = base.AtomicRmwCmpxchg32(m, v133, v134, v134, int32(3))
	if v137 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v133)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L10
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v142 = base.AtomicRmwOr32(m, v120, int32(284), int32(-2147483648))
	if v142 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L43
L45:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v133, v142)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L10
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v120, int32(292), 4))), uint32(v112))
	goto L37
L48:
	;
	goto L47
L49:
	;
	goto L36
L50:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L51:
	;
	switch l1 {
	case 0:
		goto L64
	default:
		goto L63
	case 2:
		goto L65
	}
L52:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 288, 4))) = v168 + int32(1)
	goto L51
L53:
	;
	goto L54
L54:
	;
	v173 = v113 + int32(160)
	v174 = int32(0)
	v177 = base.AtomicRmwCmpxchg32(m, v173, v174, v174, int32(3))
	if v177 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v173)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L10
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v182 = base.AtomicRmwOr32(m, v113, int32(284), int32(-2147483648))
	if v182 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L57
L59:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v173, v182)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L10
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v113, int32(292), 4))), uint32(v112))
	goto L51
L62:
	;
	goto L61
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = l1
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v203 != 0 {
		goto L69
	} else {
		goto L70
	}
L64:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v199 != int32(2) {
		goto L1
	} else {
		goto L68
	}
L65:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v191 == int32(1) {
		goto L63
	} else {
		goto L66
	}
L66:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8725040), int32(8705523), int32(718))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L10
	} else {
		goto L67
	}
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L68:
	;
	goto L63
L69:
	;
	v207 = v203
	goto L72
L70:
	;
	goto L71
L71:
	;
	v249 = int32(0)
	goto L2
L72:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 288, 4)))
	v214 = v212 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 288, 4))) = v214
	if v214 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L71
L74:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 60, 4)))
	if v231 != 0 {
		v207 = v231
		goto L72
	} else {
		goto L78
	}
L75:
	;
	v216 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v207, int32(292), 4))), uint32(v216))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v207, int32(284), 4))), uint32(v216))
	v222 = int32(3)
	v224 = base.AtomicRmwSub32(m, v207, int32(160), v222)
	if v224 == v222 {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v207+int32(160))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L10
	} else {
		goto L77
	}
L77:
	;
	goto L74
L78:
	;
	goto L73
L79:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z21test_if_group_changedR4ListI11Cached_itemE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v29 int32
	_ = v29
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-1)
L2:
	;
	goto L3
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v15 = v11 - int32(1)
	v16 = v6
	v17 = int32(-1)
	v18 = v5
	goto L4
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v25
L6:
	;
	return int32(0)
L7:
	;
	if v21 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v25 = v15
	goto L10
L9:
	;
	v25 = v17
	goto L10
L10:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v29 != 0 {
		v15 = v15 - int32(1)
		v16 = v29
		v17 = v25
		v18 = v28
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L5
}
