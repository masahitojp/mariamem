package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ecc_point_to_mont(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v182 int32
	_ = v182
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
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
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v426 int32
	_ = v426
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	v8 = m.G0
	v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v11 = v9 << (uint(int32(3)) % 32)
	v16 = v8 - (v11+int32(27))&int32(1048560)
	m.G0 = v16
	v19 = v11 + int32(12)
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	base.MemoryFill(m, v16, int32(0), v19)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v22 = int32(1)
	v25 = v9<<(uint(v22)%32) | v22
	v27 = int32(-98)
	if v16 == int32(0) {
		v42 = v27
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v42 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L4
L6:
	;
	if base.Ui32(int32(512)) < base.Ui32(v25-int32(1)) {
		v42 = v27
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v34 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v34
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))) = uint8(v34)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 2))) = uint16(v25)
	v42 = v34
	goto L5
L8:
	;
	v45 = int32(0)
	v51 = int32(-98)
	if v16 == v45 {
		v191 = v51
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v433 = v42
	goto L10
L10:
	;
	m.G0 = v8
	return v433
L11:
	;
	if v16 != 0 {
		goto L155
	} else {
		goto L156
	}
L12:
	;
	if v191 != 0 {
		v412 = v191
		goto L11
	} else {
		goto L51
	}
L13:
	;
	goto L12
L14:
	;
	if l2 == int32(0) {
		v191 = v51
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v56 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 2))))
	if base.Ui32(v114<<(uint(int32(5))%32)) <= base.Ui32(v109) {
		v191 = v51
		goto L13
	} else {
		goto L32
	}
L17:
	;
	v109 = v45
	goto L16
L18:
	;
	goto L19
L19:
	;
	v70 = v56<<(uint(int32(2))%32) + l2 + int32(4)
	v71 = v56 << (uint(int32(5)) % 32)
	v72 = v56 + int32(1)
	goto L21
L20:
	;
	if base.Ui32(v76) <= base.Ui32(int32(65535)) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	if v76 != 0 {
		goto L20
	} else {
		goto L23
	}
L22:
	;
	v109 = int32(0)
	goto L16
L23:
	;
	v82 = v72 - int32(1)
	if int32(2) <= v82 {
		v70 = v70 - int32(4)
		v71 = v71 - int32(32)
		v72 = v82
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v109 = v71 - base.I32_clz(v76)
	goto L16
L26:
	;
	goto L27
L27:
	;
	if v76 < int32(0) {
		v109 = v71
		goto L16
	} else {
		goto L28
	}
L28:
	;
	v95 = v71
	v98 = v76
	goto L29
L29:
	;
	v100 = int32(1)
	v101 = v95 - v100
	v103 = v98 << (uint(v100) % 32)
	if int32(0) <= v103 {
		v95 = v101
		v98 = v103
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v109 = v101
	goto L16
L31:
	;
	goto L30
L32:
	;
	v118 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v118)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v118
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))) = uint8(v118)
	v124 = int32(32)
	if base.Ui32(v109) <= base.Ui32(v124) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v127 = v124
	goto L35
L34:
	;
	v127 = v109
	goto L35
L35:
	;
	v129 = int32(base.Ui32(v127) >> (uint(int32(5)) % 32))
	if base.Ui32(v114) <= base.Ui32(v129) {
		v191 = v51
		goto L13
	} else {
		goto L36
	}
L36:
	;
	v132 = v16 + int32(8)
	v134 = v129 << (uint(int32(2)) % 32)
	v136 = v134 + int32(4)
	if v136 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	base.MemoryFill(m, v132, int32(0), v136)
	goto L39
L38:
	;
	goto L39
L39:
	;
	v139 = int32(1)
	v140 = v129 + v139
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v140)
	v142 = v132 + v134
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v143 | v139<<(uint(v127)%32)
	v148 = F_sp_sub(m, v16, l2, v16)
	mBase = m.M
	if base.Ui32(int32(32)) < base.Ui32(v109) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v155 = int32(0)
	v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
	if v156 == v155 {
		v191 = v155
		goto L13
	} else {
		goto L45
	}
L41:
	;
	if v148 != 0 {
		v191 = v148
		goto L13
	} else {
		goto L44
	}
L42:
	;
	if v148 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v153 = base.I32_rem_u_s(v151, v152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v153
	goto L40
L44:
	;
	goto L40
L45:
	;
	v166 = v156
	v167 = v156<<(uint(int32(2))%32) + v16 + int32(4)
	goto L47
L46:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v182)
	v191 = v155
	goto L13
L47:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	if v172 != 0 {
		v182 = v166
		goto L46
	} else {
		goto L49
	}
L48:
	;
	v182 = int32(0)
	goto L46
L49:
	;
	if base.B2i32(v166 < int32(2)) == int32(0) {
		v166 = v166 - int32(1)
		v167 = v167 - int32(4)
		goto L47
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	v194 = int32(1)
	v196 = int32(-1)
	if v16 == int32(0) {
		v219 = v196
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v222 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L53:
	;
	v222 = v219
	goto L52
L54:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))))
	if v199 == int32(1) {
		v219 = v196
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v202 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
	if base.Ui32(int32(1)) < base.Ui32(v202) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v222 = int32(1)
	goto L52
L57:
	;
	goto L58
L58:
	;
	if v202 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	goto L62
L60:
	;
	goto L61
L61:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if base.Ui32(v194) < base.Ui32(v212) {
		v219 = int32(1)
		goto L53
	} else {
		goto L65
	}
L62:
	;
	goto L64
L64:
	;
	v222 = int32(-1)
	goto L52
L65:
	;
	if base.Ui32(v212) < base.Ui32(v194) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v217 = int32(-1)
	goto L68
L67:
	;
	v217 = int32(0)
	goto L68
L68:
	;
	v219 = v217
	goto L53
L69:
	;
	v225 = int32(0)
	v234 = base.B2i32(l0 == v225) | base.B2i32(l1 == v225)
	if v234 != 0 {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	goto L71
L71:
	;
	v351 = int32(-98)
	if l0 == int32(0) {
		v367 = v351
		goto L123
	} else {
		goto L124
	}
L72:
	;
	if v262 != 0 {
		v412 = v262
		goto L11
	} else {
		goto L88
	}
L73:
	;
	v235 = int32(-98)
	goto L75
L74:
	;
	v235 = v225
	goto L75
L75:
	;
	v237 = base.B2i32(l0 == l1)
	if l0 == l1 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v238 = v235
	goto L78
L77:
	;
	v238 = int32(-98)
	goto L78
L78:
	;
	if l0 == l1 {
		v262 = v238
		goto L79
	} else {
		goto L80
	}
L79:
	;
	goto L72
L80:
	;
	if v234 != 0 {
		v262 = v238
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	if base.Ui32(v241) < base.Ui32(v240) {
		v262 = int32(-98)
		goto L79
	} else {
		goto L82
	}
L82:
	;
	if v240 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v257)
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v259)
	v262 = int32(0)
	goto L79
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	goto L83
L85:
	;
	goto L86
L86:
	;
	v248 = v240 << (uint(int32(2)) % 32)
	if v248 == int32(0) {
		goto L83
	} else {
		goto L87
	}
L87:
	;
	v251 = int32(8)
	base.MemoryCopy(m, l1+v251, l0+v251, v248)
	goto L83
L88:
	;
	v264 = int32(2060)
	v265 = l0 + v264
	v267 = l1 + v264
	v268 = int32(0)
	v277 = base.B2i32(v265 == v268) | base.B2i32(v267 == v268)
	if v277 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	if v305 != 0 {
		v412 = v305
		goto L11
	} else {
		goto L105
	}
L90:
	;
	v278 = int32(-98)
	goto L92
L91:
	;
	v278 = v268
	goto L92
L92:
	;
	v280 = base.B2i32(v265 == v267)
	if v265 == v267 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v281 = v278
	goto L95
L94:
	;
	v281 = int32(-98)
	goto L95
L95:
	;
	if v265 == v267 {
		v305 = v281
		goto L96
	} else {
		goto L97
	}
L96:
	;
	goto L89
L97:
	;
	if v277 != 0 {
		v305 = v281
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v283 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 2))))
	v284 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 2, 2))))
	if base.Ui32(v284) < base.Ui32(v283) {
		v305 = int32(-98)
		goto L96
	} else {
		goto L99
	}
L99:
	;
	if v283 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v300 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 2))) = uint16(v300)
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 1))) = uint8(v302)
	v305 = int32(0)
	goto L96
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 8, 4))) = int32(0)
	goto L100
L102:
	;
	goto L103
L103:
	;
	v291 = v283 << (uint(int32(2)) % 32)
	if v291 == int32(0) {
		goto L100
	} else {
		goto L104
	}
L104:
	;
	v436 = int32(2068)
	base.MemoryCopy(m, l1+v436, l0+v436, v291)
	goto L100
L105:
	;
	v307 = int32(4120)
	v308 = l0 + v307
	v310 = l1 + v307
	v311 = int32(0)
	v320 = base.B2i32(v308 == v311) | base.B2i32(v310 == v311)
	if v320 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	v412 = v348
	goto L11
L107:
	;
	v321 = int32(-98)
	goto L109
L108:
	;
	v321 = v311
	goto L109
L109:
	;
	v323 = base.B2i32(v308 == v310)
	if v308 == v310 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v324 = v321
	goto L112
L111:
	;
	v324 = int32(-98)
	goto L112
L112:
	;
	if v308 == v310 {
		v348 = v324
		goto L113
	} else {
		goto L114
	}
L113:
	;
	goto L106
L114:
	;
	if v320 != 0 {
		v348 = v324
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 2))))
	v327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 2, 2))))
	if base.Ui32(v327) < base.Ui32(v326) {
		v348 = int32(-98)
		goto L113
	} else {
		goto L116
	}
L116:
	;
	if v326 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v343 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 2))) = uint16(v343)
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 4, 1))) = uint8(v345)
	v348 = int32(0)
	goto L113
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 8, 4))) = int32(0)
	goto L117
L119:
	;
	goto L120
L120:
	;
	v334 = v326 << (uint(int32(2)) % 32)
	if v334 == int32(0) {
		goto L117
	} else {
		goto L121
	}
L121:
	;
	v438 = int32(4128)
	base.MemoryCopy(m, l1+v438, l0+v438, v334)
	goto L117
L122:
	;
	if v367 != 0 {
		v412 = v367
		goto L11
	} else {
		goto L132
	}
L123:
	;
	goto L122
L124:
	;
	if v16 == int32(0) {
		v367 = v351
		goto L123
	} else {
		goto L125
	}
L125:
	;
	if l2 == int32(0) {
		v367 = v351
		goto L123
	} else {
		goto L126
	}
L126:
	;
	if l1 == int32(0) {
		v367 = v351
		goto L123
	} else {
		goto L127
	}
L127:
	;
	if l2 != l1 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v361 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v362 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
	v363 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v361) < base.Ui32(v362+v363) {
		v367 = v351
		goto L123
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v366 = F__sp_mulmod(m, l0, v16, l2, l1)
	mBase = m.M
	v367 = v366
	goto L123
L131:
	;
	goto L130
L132:
	;
	v368 = int32(2060)
	v369 = l0 + v368
	v371 = l1 + v368
	v373 = int32(-98)
	if v369 == int32(0) {
		v389 = v373
		goto L134
	} else {
		goto L135
	}
L133:
	;
	if v389 != 0 {
		v412 = v389
		goto L11
	} else {
		goto L143
	}
L134:
	;
	goto L133
L135:
	;
	if v16 == int32(0) {
		v389 = v373
		goto L134
	} else {
		goto L136
	}
L136:
	;
	if l2 == int32(0) {
		v389 = v373
		goto L134
	} else {
		goto L137
	}
L137:
	;
	if v371 == int32(0) {
		v389 = v373
		goto L134
	} else {
		goto L138
	}
L138:
	;
	if l2 != v371 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v383 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 2, 2))))
	v384 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 2))))
	if base.Ui32(v383) < base.Ui32(v384+v385) {
		v389 = v373
		goto L134
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	v388 = F__sp_mulmod(m, v369, v16, l2, v371)
	mBase = m.M
	v389 = v388
	goto L134
L142:
	;
	goto L141
L143:
	;
	v390 = int32(4120)
	v391 = l0 + v390
	v393 = l1 + v390
	v395 = int32(-98)
	if v391 == int32(0) {
		v411 = v395
		goto L145
	} else {
		goto L146
	}
L144:
	;
	v412 = v411
	goto L11
L145:
	;
	goto L144
L146:
	;
	if v16 == int32(0) {
		v411 = v395
		goto L145
	} else {
		goto L147
	}
L147:
	;
	if l2 == int32(0) {
		v411 = v395
		goto L145
	} else {
		goto L148
	}
L148:
	;
	if v393 == int32(0) {
		v411 = v395
		goto L145
	} else {
		goto L149
	}
L149:
	;
	if l2 != v393 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v405 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 2, 2))))
	v406 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
	v407 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 2))))
	if base.Ui32(v405) < base.Ui32(v406+v407) {
		v411 = v395
		goto L145
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v410 = F__sp_mulmod(m, v391, v16, l2, v393)
	mBase = m.M
	v411 = v410
	goto L145
L153:
	;
	goto L152
L154:
	;
	v433 = v412
	goto L10
L155:
	;
	v414 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
	if v414 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L156:
	;
	goto L157
L157:
	;
	goto L154
L158:
	;
	v426 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v426)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v426
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))) = uint8(v426)
	goto L157
L159:
	;
	v418 = v414 << (uint(int32(2)) % 32)
	if v418 == int32(0) {
		goto L158
	} else {
		goto L160
	}
L160:
	;
	base.MemoryFill(m, v16+int32(8), int32(0), v418)
	goto L158
}
func F_ecc_projective_add_point_safe(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v337 int32
	_ = v337
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v429 int32
	_ = v429
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v464 int32
	_ = v464
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v507 int32
	_ = v507
	var v521 int32
	_ = v521
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v581 int32
	_ = v581
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v657 int32
	_ = v657
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v684 int32
	_ = v684
	var v689 int32
	_ = v689
	var v693 int32
	_ = v693
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v747 int32
	_ = v747
	var v757 int32
	_ = v757
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v777 int32
	_ = v777
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v791 int32
	_ = v791
	var v798 int32
	_ = v798
	var v803 int32
	_ = v803
	var v810 int32
	_ = v810
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v819
L2:
	;
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v141 != 0 {
		goto L57
	} else {
		goto L58
	}
L3:
	;
	v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2060, 2))))
	if v9 != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v10 = int32(-170)
	if l1 == int32(0) {
		v819 = v10
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l2 == int32(0) {
		v819 = v10
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v15 = int32(0)
	v24 = base.B2i32(l1 == v15) | base.B2i32(l2 == v15)
	if v24 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v52 != 0 {
		v819 = v52
		goto L1
	} else {
		goto L23
	}
L8:
	;
	v25 = int32(-98)
	goto L10
L9:
	;
	v25 = v15
	goto L10
L10:
	;
	v27 = base.B2i32(l1 == l2)
	if l1 == l2 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v28 = v25
	goto L13
L12:
	;
	v28 = int32(-98)
	goto L13
L13:
	;
	if l1 == l2 {
		v52 = v28
		goto L14
	} else {
		goto L15
	}
L14:
	;
	goto L7
L15:
	;
	if v24 != 0 {
		v52 = v28
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v31) < base.Ui32(v30) {
		v52 = int32(-98)
		goto L14
	} else {
		goto L17
	}
L17:
	;
	if v30 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v47)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v49)
	v52 = int32(0)
	goto L14
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
	goto L18
L20:
	;
	goto L21
L21:
	;
	v38 = v30 << (uint(int32(2)) % 32)
	if v38 == int32(0) {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	v41 = int32(8)
	base.MemoryCopy(m, l2+v41, l1+v41, v38)
	goto L18
L23:
	;
	v54 = int32(2060)
	v55 = l1 + v54
	v57 = l2 + v54
	v58 = int32(0)
	v67 = base.B2i32(v55 == v58) | base.B2i32(v57 == v58)
	if v67 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v95 != 0 {
		v819 = v95
		goto L1
	} else {
		goto L40
	}
L25:
	;
	v68 = int32(-98)
	goto L27
L26:
	;
	v68 = v58
	goto L27
L27:
	;
	v70 = base.B2i32(v55 == v57)
	if v55 == v57 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v71 = v68
	goto L30
L29:
	;
	v71 = int32(-98)
	goto L30
L30:
	;
	if v55 == v57 {
		v95 = v71
		goto L31
	} else {
		goto L32
	}
L31:
	;
	goto L24
L32:
	;
	if v67 != 0 {
		v95 = v71
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 2))))
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 2, 2))))
	if base.Ui32(v74) < base.Ui32(v73) {
		v95 = int32(-98)
		goto L31
	} else {
		goto L34
	}
L34:
	;
	if v73 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))) = uint16(v90)
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 1))) = uint8(v92)
	v95 = int32(0)
	goto L31
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4))) = int32(0)
	goto L35
L37:
	;
	goto L38
L38:
	;
	v81 = v73 << (uint(int32(2)) % 32)
	if v81 == int32(0) {
		goto L35
	} else {
		goto L39
	}
L39:
	;
	v821 = int32(2068)
	base.MemoryCopy(m, l2+v821, l1+v821, v81)
	goto L35
L40:
	;
	v97 = int32(4120)
	v98 = l1 + v97
	v100 = l2 + v97
	v101 = int32(0)
	v110 = base.B2i32(v98 == v101) | base.B2i32(v100 == v101)
	if v110 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	return v138
L42:
	;
	v111 = int32(-98)
	goto L44
L43:
	;
	v111 = v101
	goto L44
L44:
	;
	v113 = base.B2i32(v98 == v100)
	if v98 == v100 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v114 = v111
	goto L47
L46:
	;
	v114 = int32(-98)
	goto L47
L47:
	;
	if v98 == v100 {
		v138 = v114
		goto L48
	} else {
		goto L49
	}
L48:
	;
	goto L41
L49:
	;
	if v110 != 0 {
		v138 = v114
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 2))))
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2, 2))))
	if base.Ui32(v117) < base.Ui32(v116) {
		v138 = int32(-98)
		goto L48
	} else {
		goto L51
	}
L51:
	;
	if v116 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 2))) = uint16(v133)
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 1))) = uint8(v135)
	v138 = int32(0)
	goto L48
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4))) = int32(0)
	goto L52
L54:
	;
	goto L55
L55:
	;
	v124 = v116 << (uint(int32(2)) % 32)
	if v124 == int32(0) {
		goto L52
	} else {
		goto L56
	}
L56:
	;
	v823 = int32(4128)
	base.MemoryCopy(m, l2+v823, l1+v823, v124)
	goto L52
L57:
	;
	if l0 == l1 {
		goto L116
	} else {
		goto L117
	}
L58:
	;
	v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2060, 2))))
	if v142 != 0 {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	if l2 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	return int32(-170)
L61:
	;
	goto L62
L62:
	;
	v147 = int32(0)
	v156 = base.B2i32(l0 == v147) | base.B2i32(l2 == v147)
	if v156 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if v184 != 0 {
		v819 = v184
		goto L1
	} else {
		goto L79
	}
L64:
	;
	v157 = int32(-98)
	goto L66
L65:
	;
	v157 = v147
	goto L66
L66:
	;
	v159 = base.B2i32(l0 == l2)
	if l0 == l2 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v160 = v157
	goto L69
L68:
	;
	v160 = int32(-98)
	goto L69
L69:
	;
	if l0 == l2 {
		v184 = v160
		goto L70
	} else {
		goto L71
	}
L70:
	;
	goto L63
L71:
	;
	if v156 != 0 {
		v184 = v160
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v163) < base.Ui32(v162) {
		v184 = int32(-98)
		goto L70
	} else {
		goto L73
	}
L73:
	;
	if v162 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v179)
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v181)
	v184 = int32(0)
	goto L70
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
	goto L74
L76:
	;
	goto L77
L77:
	;
	v170 = v162 << (uint(int32(2)) % 32)
	if v170 == int32(0) {
		goto L74
	} else {
		goto L78
	}
L78:
	;
	v173 = int32(8)
	base.MemoryCopy(m, l2+v173, l0+v173, v170)
	goto L74
L79:
	;
	v186 = int32(2060)
	v187 = l0 + v186
	v189 = l2 + v186
	v190 = int32(0)
	v199 = base.B2i32(v187 == v190) | base.B2i32(v189 == v190)
	if v199 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	if v227 != 0 {
		v819 = v227
		goto L1
	} else {
		goto L96
	}
L81:
	;
	v200 = int32(-98)
	goto L83
L82:
	;
	v200 = v190
	goto L83
L83:
	;
	v202 = base.B2i32(v187 == v189)
	if v187 == v189 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v203 = v200
	goto L86
L85:
	;
	v203 = int32(-98)
	goto L86
L86:
	;
	if v187 == v189 {
		v227 = v203
		goto L87
	} else {
		goto L88
	}
L87:
	;
	goto L80
L88:
	;
	if v199 != 0 {
		v227 = v203
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 2))))
	v206 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 2, 2))))
	if base.Ui32(v206) < base.Ui32(v205) {
		v227 = int32(-98)
		goto L87
	} else {
		goto L90
	}
L90:
	;
	if v205 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 2))) = uint16(v222)
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 1))) = uint8(v224)
	v227 = int32(0)
	goto L87
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 8, 4))) = int32(0)
	goto L91
L93:
	;
	goto L94
L94:
	;
	v213 = v205 << (uint(int32(2)) % 32)
	if v213 == int32(0) {
		goto L91
	} else {
		goto L95
	}
L95:
	;
	v825 = int32(2068)
	base.MemoryCopy(m, l2+v825, l0+v825, v213)
	goto L91
L96:
	;
	v229 = int32(4120)
	v230 = l0 + v229
	v232 = l2 + v229
	v233 = int32(0)
	v242 = base.B2i32(v230 == v233) | base.B2i32(v232 == v233)
	if v242 != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	return v270
L98:
	;
	v243 = int32(-98)
	goto L100
L99:
	;
	v243 = v233
	goto L100
L100:
	;
	v245 = base.B2i32(v230 == v232)
	if v230 == v232 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v246 = v243
	goto L103
L102:
	;
	v246 = int32(-98)
	goto L103
L103:
	;
	if v230 == v232 {
		v270 = v246
		goto L104
	} else {
		goto L105
	}
L104:
	;
	goto L97
L105:
	;
	if v242 != 0 {
		v270 = v246
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 2))))
	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 2, 2))))
	if base.Ui32(v249) < base.Ui32(v248) {
		v270 = int32(-98)
		goto L104
	} else {
		goto L107
	}
L107:
	;
	if v248 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 2))) = uint16(v265)
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))) = uint8(v267)
	v270 = int32(0)
	goto L104
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))) = int32(0)
	goto L108
L110:
	;
	goto L111
L111:
	;
	v256 = v248 << (uint(int32(2)) % 32)
	if v256 == int32(0) {
		goto L108
	} else {
		goto L112
	}
L112:
	;
	v827 = int32(4128)
	base.MemoryCopy(m, l2+v827, l0+v827, v256)
	goto L108
L113:
	;
	v819 = int32(0)
	goto L1
L114:
	;
	v593 = F__ecc_projective_add_point(m, l0, l1, l2, l4, l5)
	mBase = m.M
	if v593 != 0 {
		v819 = v593
		goto L1
	} else {
		goto L214
	}
L115:
	;
	if v360 != 0 {
		goto L114
	} else {
		goto L141
	}
L116:
	;
	v360 = int32(0)
	goto L115
L117:
	;
	goto L118
L118:
	;
	v280 = int32(-1)
	if l0 == int32(0) {
		v349 = v280
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v360 = v349
	goto L115
L120:
	;
	if l1 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v360 = int32(1)
	goto L115
L122:
	;
	goto L123
L123:
	;
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	if base.Ui32(v287) < base.Ui32(v286) {
		v349 = v280
		goto L119
	} else {
		goto L124
	}
L124:
	;
	v289 = int32(1)
	if base.Ui32(v286) < base.Ui32(v287) {
		v349 = v289
		goto L119
	} else {
		goto L125
	}
L125:
	;
	v291 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v292 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if base.Ui32(v292) < base.Ui32(v291) {
		v337 = v289
		goto L126
	} else {
		goto L127
	}
L126:
	;
	if v286 == int32(1) {
		goto L138
	} else {
		goto L139
	}
L127:
	;
	if base.Ui32(v291) < base.Ui32(v292) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v337 = int32(-1)
	goto L126
L129:
	;
	v295 = int32(0)
	if v291 == v295 {
		v337 = v295
		goto L126
	} else {
		goto L130
	}
L130:
	;
	v303 = v291<<(uint(int32(2))%32) + int32(4)
	v306 = l0 + v303
	v307 = l1 + v303
	v312 = v291 + int32(1)
	goto L131
L131:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4)))
	if base.Ui32(v314) < base.Ui32(v313) {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	v337 = v295
	goto L126
L133:
	;
	v337 = int32(1)
	goto L126
L134:
	;
	goto L135
L135:
	;
	if base.Ui32(v313) < base.Ui32(v314) {
		goto L128
	} else {
		goto L136
	}
L136:
	;
	v318 = int32(4)
	v323 = v312 - int32(1)
	if int32(2) <= v323 {
		v306 = v306 - v318
		v307 = v307 - v318
		v312 = v323
		goto L131
	} else {
		goto L137
	}
L137:
	;
	goto L132
L138:
	;
	v345 = int32(0) - v337
	goto L140
L139:
	;
	v345 = v337
	goto L140
L140:
	;
	v349 = v345
	goto L119
L141:
	;
	v361 = int32(4120)
	v362 = l0 + v361
	v364 = l1 + v361
	if v362 == v364 {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	if v452 != 0 {
		goto L114
	} else {
		goto L168
	}
L143:
	;
	v452 = int32(0)
	goto L142
L144:
	;
	goto L145
L145:
	;
	v372 = int32(-1)
	if v362 == int32(0) {
		v441 = v372
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v452 = v441
	goto L142
L147:
	;
	if v364 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v452 = int32(1)
	goto L142
L149:
	;
	goto L150
L150:
	;
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 1))))
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 4, 1))))
	if base.Ui32(v379) < base.Ui32(v378) {
		v441 = v372
		goto L146
	} else {
		goto L151
	}
L151:
	;
	v381 = int32(1)
	if base.Ui32(v378) < base.Ui32(v379) {
		v441 = v381
		goto L146
	} else {
		goto L152
	}
L152:
	;
	v383 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 2))))
	v384 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 2))))
	if base.Ui32(v384) < base.Ui32(v383) {
		v429 = v381
		goto L153
	} else {
		goto L154
	}
L153:
	;
	if v378 == int32(1) {
		goto L165
	} else {
		goto L166
	}
L154:
	;
	if base.Ui32(v383) < base.Ui32(v384) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v429 = int32(-1)
	goto L153
L156:
	;
	v387 = int32(0)
	if v383 == v387 {
		v429 = v387
		goto L153
	} else {
		goto L157
	}
L157:
	;
	v395 = v383<<(uint(int32(2))%32) + int32(4)
	v398 = v362 + v395
	v399 = v364 + v395
	v404 = v383 + int32(1)
	goto L158
L158:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	if base.Ui32(v406) < base.Ui32(v405) {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	v429 = v387
	goto L153
L160:
	;
	v429 = int32(1)
	goto L153
L161:
	;
	goto L162
L162:
	;
	if base.Ui32(v405) < base.Ui32(v406) {
		goto L155
	} else {
		goto L163
	}
L163:
	;
	v410 = int32(4)
	v415 = v404 - int32(1)
	if int32(2) <= v415 {
		v398 = v398 - v410
		v399 = v399 - v410
		v404 = v415
		goto L158
	} else {
		goto L164
	}
L164:
	;
	goto L159
L165:
	;
	v437 = int32(0) - v429
	goto L167
L166:
	;
	v437 = v429
	goto L167
L167:
	;
	v441 = v437
	goto L146
L168:
	;
	v453 = int32(2060)
	v454 = l0 + v453
	v456 = l1 + v453
	if v454 == v456 {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	if v544 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L170:
	;
	v544 = int32(0)
	goto L169
L171:
	;
	goto L172
L172:
	;
	v464 = int32(-1)
	if v454 == int32(0) {
		v533 = v464
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v544 = v533
	goto L169
L174:
	;
	if v456 == int32(0) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v544 = int32(1)
	goto L169
L176:
	;
	goto L177
L177:
	;
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 4, 1))))
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 4, 1))))
	if base.Ui32(v471) < base.Ui32(v470) {
		v533 = v464
		goto L173
	} else {
		goto L178
	}
L178:
	;
	v473 = int32(1)
	if base.Ui32(v470) < base.Ui32(v471) {
		v533 = v473
		goto L173
	} else {
		goto L179
	}
L179:
	;
	v475 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 2))))
	v476 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 2))))
	if base.Ui32(v476) < base.Ui32(v475) {
		v521 = v473
		goto L180
	} else {
		goto L181
	}
L180:
	;
	if v470 == int32(1) {
		goto L192
	} else {
		goto L193
	}
L181:
	;
	if base.Ui32(v475) < base.Ui32(v476) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v521 = int32(-1)
	goto L180
L183:
	;
	v479 = int32(0)
	if v475 == v479 {
		v521 = v479
		goto L180
	} else {
		goto L184
	}
L184:
	;
	v487 = v475<<(uint(int32(2))%32) + int32(4)
	v490 = v454 + v487
	v491 = v456 + v487
	v496 = v475 + int32(1)
	goto L185
L185:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 4)))
	if base.Ui32(v498) < base.Ui32(v497) {
		goto L187
	} else {
		goto L188
	}
L186:
	;
	v521 = v479
	goto L180
L187:
	;
	v521 = int32(1)
	goto L180
L188:
	;
	goto L189
L189:
	;
	if base.Ui32(v497) < base.Ui32(v498) {
		goto L182
	} else {
		goto L190
	}
L190:
	;
	v502 = int32(4)
	v507 = v496 - int32(1)
	if int32(2) <= v507 {
		v490 = v490 - v502
		v491 = v491 - v502
		v496 = v507
		goto L185
	} else {
		goto L191
	}
L191:
	;
	goto L186
L192:
	;
	v529 = int32(0) - v521
	goto L194
L193:
	;
	v529 = v521
	goto L194
L194:
	;
	v533 = v529
	goto L173
L195:
	;
	v547 = F__ecc_projective_dbl_point(m, l1, l2, l4, l5)
	mBase = m.M
	return v547
L196:
	;
	goto L197
L197:
	;
	v549 = int32(0)
	if l2 == v549 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	if v560 != 0 {
		v819 = v560
		goto L1
	} else {
		goto L202
	}
L199:
	;
	v560 = int32(-98)
	goto L198
L200:
	;
	goto L201
L201:
	;
	v553 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v553)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v549
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(int32(0))
	v560 = v553
	goto L198
L202:
	;
	v562 = l2 + int32(2060)
	v563 = int32(0)
	if v562 == v563 {
		goto L204
	} else {
		goto L205
	}
L203:
	;
	if v574 != 0 {
		v819 = v574
		goto L1
	} else {
		goto L207
	}
L204:
	;
	v574 = int32(-98)
	goto L203
L205:
	;
	goto L206
L206:
	;
	v567 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 4, 1))) = uint8(v567)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 8, 4))) = v563
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 2))) = uint16(int32(0))
	v574 = v567
	goto L203
L207:
	;
	v576 = l2 + int32(4120)
	if v576 == int32(0) {
		goto L209
	} else {
		goto L210
	}
L208:
	;
	if l6 == int32(0) {
		v819 = v588
		goto L1
	} else {
		goto L212
	}
L209:
	;
	v588 = int32(-98)
	goto L208
L210:
	;
	goto L211
L211:
	;
	v581 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 4, 1))) = uint8(v581)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 8, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 2))) = uint16(int32(1))
	v588 = v581
	goto L208
L212:
	;
	if v588 != 0 {
		v819 = v588
		goto L1
	} else {
		goto L213
	}
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(1)
	goto L113
L214:
	;
	v594 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4120, 2))))
	if v594 != 0 {
		goto L113
	} else {
		goto L215
	}
L215:
	;
	v596 = l2 + int32(4120)
	v597 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v597 != 0 {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v773 = int32(0)
	if l2 == v773 {
		goto L270
	} else {
		goto L271
	}
L217:
	;
	v598 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2060, 2))))
	if v598 != 0 {
		goto L216
	} else {
		goto L218
	}
L218:
	;
	v599 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4120, 2))))
	if v599 == int32(0) {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	v603 = int32(-170)
	if l1 == int32(0) {
		v619 = v603
		goto L223
	} else {
		goto L224
	}
L220:
	;
	goto L221
L221:
	;
	v771 = F__ecc_projective_dbl_point(m, l1, l2, l4, l5)
	mBase = m.M
	return v771
L222:
	;
	if v619 != 0 {
		v819 = v619
		goto L1
	} else {
		goto L228
	}
L223:
	;
	goto L222
L224:
	;
	if l2 == int32(0) {
		v619 = v603
		goto L223
	} else {
		goto L225
	}
L225:
	;
	v608 = F_sp_copy(m, l1, l2)
	mBase = m.M
	if v608 != 0 {
		v619 = v608
		goto L223
	} else {
		goto L226
	}
L226:
	;
	v609 = int32(2060)
	v613 = F_sp_copy(m, l1+v609, l2+v609)
	mBase = m.M
	if v613 != 0 {
		v619 = v613
		goto L223
	} else {
		goto L227
	}
L227:
	;
	v614 = int32(4120)
	v618 = F_sp_copy(m, l1+v614, l2+v614)
	mBase = m.M
	v619 = v618
	goto L223
L228:
	;
	v620 = int32(0)
	v626 = int32(-98)
	if v596 == v620 {
		v766 = v626
		goto L230
	} else {
		goto L231
	}
L229:
	;
	if v766 != 0 {
		v819 = v766
		goto L1
	} else {
		goto L268
	}
L230:
	;
	goto L229
L231:
	;
	if l4 == int32(0) {
		v766 = v626
		goto L230
	} else {
		goto L232
	}
L232:
	;
	v631 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if v631 == int32(0) {
		goto L234
	} else {
		goto L235
	}
L233:
	;
	v689 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 2, 2))))
	if base.Ui32(v689<<(uint(int32(5))%32)) <= base.Ui32(v684) {
		v766 = v626
		goto L230
	} else {
		goto L249
	}
L234:
	;
	v684 = v620
	goto L233
L235:
	;
	goto L236
L236:
	;
	v645 = v631<<(uint(int32(2))%32) + l4 + int32(4)
	v646 = v631 << (uint(int32(5)) % 32)
	v647 = v631 + int32(1)
	goto L238
L237:
	;
	if base.Ui32(v651) <= base.Ui32(int32(65535)) {
		goto L242
	} else {
		goto L243
	}
L238:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 4)))
	if v651 != 0 {
		goto L237
	} else {
		goto L240
	}
L239:
	;
	v684 = int32(0)
	goto L233
L240:
	;
	v657 = v647 - int32(1)
	if int32(2) <= v657 {
		v645 = v645 - int32(4)
		v646 = v646 - int32(32)
		v647 = v657
		goto L238
	} else {
		goto L241
	}
L241:
	;
	goto L239
L242:
	;
	v684 = v646 - base.I32_clz(v651)
	goto L233
L243:
	;
	goto L244
L244:
	;
	if v651 < int32(0) {
		v684 = v646
		goto L233
	} else {
		goto L245
	}
L245:
	;
	v670 = v646
	v673 = v651
	goto L246
L246:
	;
	v675 = int32(1)
	v676 = v670 - v675
	v678 = v673 << (uint(v675) % 32)
	if int32(0) <= v678 {
		v670 = v676
		v673 = v678
		goto L246
	} else {
		goto L248
	}
L247:
	;
	v684 = v676
	goto L233
L248:
	;
	goto L247
L249:
	;
	v693 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 2))) = uint16(v693)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 8, 4))) = v693
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 4, 1))) = uint8(v693)
	v699 = int32(32)
	if base.Ui32(v684) <= base.Ui32(v699) {
		goto L250
	} else {
		goto L251
	}
L250:
	;
	v702 = v699
	goto L252
L251:
	;
	v702 = v684
	goto L252
L252:
	;
	v704 = int32(base.Ui32(v702) >> (uint(int32(5)) % 32))
	if base.Ui32(v689) <= base.Ui32(v704) {
		v766 = v626
		goto L230
	} else {
		goto L253
	}
L253:
	;
	v707 = l2 + int32(4128)
	v709 = v704 << (uint(int32(2)) % 32)
	v711 = v709 + int32(4)
	if v711 != 0 {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	base.MemoryFill(m, v707, int32(0), v711)
	goto L256
L255:
	;
	goto L256
L256:
	;
	v714 = int32(1)
	v715 = v704 + v714
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 2))) = uint16(v715)
	v717 = v707 + v709
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 0, 4))) = v718 | v714<<(uint(v702)%32)
	v723 = F_sp_sub(m, v596, l4, v596)
	mBase = m.M
	if base.Ui32(int32(32)) < base.Ui32(v684) {
		goto L258
	} else {
		goto L259
	}
L257:
	;
	v730 = int32(0)
	v731 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 2))))
	if v731 == v730 {
		v766 = v730
		goto L230
	} else {
		goto L262
	}
L258:
	;
	if v723 != 0 {
		v766 = v723
		goto L230
	} else {
		goto L261
	}
L259:
	;
	if v723 != 0 {
		goto L258
	} else {
		goto L260
	}
L260:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 0, 4)))
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v728 = base.I32_rem_u_s(v726, v727)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 0, 4))) = v728
	goto L257
L261:
	;
	goto L257
L262:
	;
	v741 = v731
	v742 = v731<<(uint(int32(2))%32) + v596 + int32(4)
	goto L264
L263:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 2))) = uint16(v757)
	v766 = v730
	goto L230
L264:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 0, 4)))
	if v747 != 0 {
		v757 = v741
		goto L263
	} else {
		goto L266
	}
L265:
	;
	v757 = int32(0)
	goto L263
L266:
	;
	if base.B2i32(v741 < int32(2)) == int32(0) {
		v741 = v741 - int32(1)
		v742 = v742 - int32(4)
		goto L264
	} else {
		goto L267
	}
L267:
	;
	goto L265
L268:
	;
	v769 = F__ecc_projective_dbl_point(m, l2, l2, l4, l5)
	mBase = m.M
	return v769
L269:
	;
	if v784 != 0 {
		v819 = v784
		goto L1
	} else {
		goto L273
	}
L270:
	;
	v784 = int32(-98)
	goto L269
L271:
	;
	goto L272
L272:
	;
	v777 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v777)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v773
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(int32(0))
	v784 = v777
	goto L269
L273:
	;
	v786 = l2 + int32(2060)
	v787 = int32(0)
	if v786 == v787 {
		goto L275
	} else {
		goto L276
	}
L274:
	;
	if v798 != 0 {
		v819 = v798
		goto L1
	} else {
		goto L278
	}
L275:
	;
	v798 = int32(-98)
	goto L274
L276:
	;
	goto L277
L277:
	;
	v791 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 4, 1))) = uint8(v791)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 8, 4))) = v787
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 0, 2))) = uint16(int32(0))
	v798 = v791
	goto L274
L278:
	;
	if v596 == int32(0) {
		goto L280
	} else {
		goto L281
	}
L279:
	;
	if l6 == int32(0) {
		v819 = v810
		goto L1
	} else {
		goto L283
	}
L280:
	;
	v810 = int32(-98)
	goto L279
L281:
	;
	goto L282
L282:
	;
	v803 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 4, 1))) = uint8(v803)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 8, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 2))) = uint16(int32(1))
	v810 = v803
	goto L279
L283:
	;
	if v810 != 0 {
		v819 = v810
		goto L1
	} else {
		goto L284
	}
L284:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(1)
	goto L113
}
