package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_cli_read_rows(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int64
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v162 int64
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v307 int64
	_ = v307
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v552 int32
	_ = v552
	v4 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v4
	v26 = F_cli_safe_read_reallen(m, l0, v20+int32(8))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v20 + int32(16)
	return v552
L2:
	;
	return int32(0)
L3:
	;
	if v26 == int32(-1) {
		v552 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459652, 0, 4)))
	v36 = F_my_malloc(m, int32(64), int32(48))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v36 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if l0 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459652, 0, 4)))
	v62 = v36 + int32(8)
	v64 = int32(0)
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 855, 1))))
	if v67 != 0 {
		goto L15
	} else {
		goto L16
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2008)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550592, 0, 4)))
	v48 = F___stpcpy(m, l0+int32(95), v47)
	mBase = m.M
	goto L12
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459120, 0, 4))) = int32(2008)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550592, 0, 4)))
	v58 = F___stpcpy(m, int32(27459136), v57)
	mBase = m.M
	goto L14
L12:
	;
	v51 = F___stpcpy(m, l0+int32(607), v43)
	mBase = m.M
	goto L13
L13:
	;
	v552 = v4
	goto L1
L14:
	;
	v552 = v4
	goto L1
L15:
	;
	v68 = int32(65536)
	goto L17
L16:
	;
	v68 = v64
	goto L17
L17:
	;
	F_init_alloc_root(m, v60, v62, int32(8192), v64, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 56, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4))) = int32(12)
	v79 = l2<<(uint(int32(2))%32) + int32(4)
	if l2 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v530 = int32(0)
	F_free_root(m, v62, v530)
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L2
	} else {
		goto L119
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 4))) = int32(0)
	if base.Ui32(int32(2)) <= base.Ui32(v489) {
		goto L116
	} else {
		goto L117
	}
L21:
	;
	v480 = int32(0)
	F_free_root(m, v62, v480)
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L2
	} else {
		goto L114
	}
L22:
	;
	v85 = v26
	v86 = v36
	goto L25
L23:
	;
	goto L24
L24:
	;
	if l1 != 0 {
		goto L38
	} else {
		goto L39
	}
L25:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v99
	if base.Ui32(v85) <= base.Ui32(int32(7)) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L21
L27:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	if v103 == int32(254) {
		v489 = v85
		v490 = v86
		goto L20
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 8))) = v106 + int64(1)
	v111 = F_alloc_root(m, v62, int32(12))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L2
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	if v111 == int32(0) {
		goto L19
	} else {
		goto L32
	}
L32:
	;
	v116 = F_alloc_root(m, v62, v85+v79)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L2
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4))) = v116
	if v116 == int32(0) {
		goto L19
	} else {
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = v111
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = v122 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(0)
	v130 = F_cli_safe_read_reallen(m, l0, v20+int32(12))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L2
	} else {
		goto L35
	}
L35:
	;
	if v130 != int32(-1) {
		v85 = v130
		v86 = v111
		goto L25
	} else {
		goto L36
	}
L36:
	;
	goto L26
L37:
	;
	v438 = int32(0)
	F_free_root(m, v62, v438)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L2
	} else {
		goto L106
	}
L38:
	;
	v137 = l2 << (uint(int32(2)) % 32)
	v141 = v26
	v142 = v36
	goto L41
L39:
	;
	goto L40
L40:
	;
	v282 = l2 << (uint(int32(2)) % 32)
	v286 = v26
	v287 = v36
	goto L74
L41:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v155
	if base.Ui32(v141) <= base.Ui32(int32(7)) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L21
L43:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	if v159 == int32(254) {
		v489 = v141
		v490 = v142
		goto L20
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 8))) = v162 + int64(1)
	v167 = F_alloc_root(m, v62, int32(12))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L2
	} else {
		goto L47
	}
L46:
	;
	goto L45
L47:
	;
	if v167 == int32(0) {
		goto L19
	} else {
		goto L48
	}
L48:
	;
	v172 = F_alloc_root(m, v62, v141+v79)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L2
	} else {
		goto L49
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4))) = v172
	if v172 == int32(0) {
		goto L19
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v167
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	v181 = v178 + v137 + int32(4)
	v184 = v181 + v141 - int32(1)
	v187 = int32(0)
	v190 = v181
	v196 = l1 + int32(32)
	v197 = l2
	goto L51
L51:
	;
	v204 = v20 + int32(4)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
	if base.Ui32(v208) <= base.Ui32(int32(250)) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v137)), 0, 4))) = v263
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(0)
	v277 = F_cli_safe_read_reallen(m, l0, v20+int32(12))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L2
	} else {
		goto L72
	}
L53:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	v241 = v240 + v187
	if v239 != int32(-1) {
		goto L62
	} else {
		goto L63
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = v207 + int32(1)
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
	v239 = v214
	goto L53
L55:
	;
	goto L56
L56:
	;
	switch v208 - int32(251) {
	case 0:
		goto L60
	case 1:
		goto L59
	case 2:
		goto L58
	default:
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = v207 + int32(9)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 1, 4)))
	v239 = v238
	goto L53
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = v207 + int32(4)
	v228 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 1, 2))))
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(3))), 0, 1))))
	v239 = v228 | v231<<(uint(int32(16))%32)
	goto L53
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = v207 + int32(3)
	v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 1, 2))))
	v239 = v224
	goto L53
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = v207 + int32(1)
	v239 = int32(-1)
	goto L53
L61:
	;
	v269 = v197 - int32(1)
	if v269 != 0 {
		v187 = v187 + int32(4)
		v190 = v263
		v196 = v196 + int32(84)
		v197 = v269
		goto L51
	} else {
		goto L71
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4))) = v190
	if base.Ui32(v184-v190) < base.Ui32(v239) {
		goto L37
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4))) = int32(0)
	v263 = v190
	goto L61
L65:
	;
	if base.Ui32(v184) < base.Ui32(v190) {
		goto L37
	} else {
		goto L66
	}
L66:
	;
	if v239 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	base.MemoryCopy(m, v190, v248, v239)
	goto L69
L68:
	;
	goto L69
L69:
	;
	v250 = v239 + v190
	v251 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v251)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v253 + v239
	v257 = v250 + int32(1)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	if base.Ui32(v239) <= base.Ui32(v258) {
		v263 = v257
		goto L61
	} else {
		goto L70
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = v239
	v263 = v257
	goto L61
L71:
	;
	goto L52
L72:
	;
	if v277 != int32(-1) {
		v141 = v277
		v142 = v167
		goto L41
	} else {
		goto L73
	}
L73:
	;
	goto L42
L74:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v300
	if base.Ui32(v286) <= base.Ui32(int32(7)) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	goto L21
L76:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	if v304 == int32(254) {
		v489 = v286
		v490 = v287
		goto L20
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 8))) = v307 + int64(1)
	v312 = F_alloc_root(m, v62, int32(12))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L2
	} else {
		goto L80
	}
L79:
	;
	goto L78
L80:
	;
	if v312 == int32(0) {
		goto L19
	} else {
		goto L81
	}
L81:
	;
	v317 = F_alloc_root(m, v62, v286+v79)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L2
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 4, 4))) = v317
	if v317 == int32(0) {
		goto L19
	} else {
		goto L83
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = v312
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 4, 4)))
	v326 = v323 + v282 + int32(4)
	v329 = v326 + v286 - int32(1)
	v332 = int32(0)
	v335 = v326
	v341 = l2
	goto L84
L84:
	;
	v349 = v20 + int32(4)
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 1))))
	if base.Ui32(v353) <= base.Ui32(int32(250)) {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410+v282)), 0, 4))) = v405
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(0)
	v417 = F_cli_safe_read_reallen(m, l0, v20+int32(12))
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L2
	} else {
		goto L104
	}
L86:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 4, 4)))
	v386 = v385 + v332
	if v384 != int32(-1) {
		goto L95
	} else {
		goto L96
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4))) = v352 + int32(1)
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 1))))
	v384 = v359
	goto L86
L88:
	;
	goto L89
L89:
	;
	switch v353 - int32(251) {
	case 0:
		goto L93
	case 1:
		goto L92
	case 2:
		goto L91
	default:
		goto L90
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4))) = v352 + int32(9)
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 1, 4)))
	v384 = v383
	goto L86
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4))) = v352 + int32(4)
	v373 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 1, 2))))
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+int32(3))), 0, 1))))
	v384 = v373 | v376<<(uint(int32(16))%32)
	goto L86
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4))) = v352 + int32(3)
	v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 1, 2))))
	v384 = v369
	goto L86
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4))) = v352 + int32(1)
	v384 = int32(-1)
	goto L86
L94:
	;
	v409 = v341 - int32(1)
	if v409 != 0 {
		v332 = v332 + int32(4)
		v335 = v405
		v341 = v409
		goto L84
	} else {
		goto L103
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = v335
	if base.Ui32(v329-v335) < base.Ui32(v384) {
		goto L37
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = int32(0)
	v405 = v335
	goto L94
L98:
	;
	if base.Ui32(v329) < base.Ui32(v335) {
		goto L37
	} else {
		goto L99
	}
L99:
	;
	if v384 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	base.MemoryCopy(m, v335, v393, v384)
	goto L102
L101:
	;
	goto L102
L102:
	;
	v395 = v384 + v335
	v396 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 1))) = uint8(v396)
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v398 + v384
	v405 = v395 + int32(1)
	goto L94
L103:
	;
	goto L85
L104:
	;
	if v417 != int32(-1) {
		v286 = v417
		v287 = v312
		goto L74
	} else {
		goto L105
	}
L105:
	;
	goto L75
L106:
	;
	F_my_free(m, v36)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L2
	} else {
		goto L107
	}
L107:
	;
	if l0 != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2027)
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550668, 0, 4)))
	v452 = F___stpcpy(m, l0+int32(95), v451)
	mBase = m.M
	goto L111
L109:
	;
	goto L110
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459120, 0, 4))) = int32(2027)
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550668, 0, 4)))
	v462 = F___stpcpy(m, int32(27459136), v461)
	mBase = m.M
	goto L113
L111:
	;
	v455 = F___stpcpy(m, l0+int32(607), v447)
	mBase = m.M
	goto L112
L112:
	;
	v552 = v438
	goto L1
L113:
	;
	v552 = v438
	goto L1
L114:
	;
	F_my_free(m, v36)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L2
	} else {
		goto L115
	}
L115:
	;
	v552 = v480
	goto L1
L116:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v508 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 1, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v508
	v510 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 3, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v510
	goto L118
L117:
	;
	goto L118
L118:
	;
	v552 = v36
	goto L1
L119:
	;
	F_my_free(m, v36)
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L2
	} else {
		goto L120
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2008)
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550592, 0, 4)))
	v544 = F___stpcpy(m, l0+int32(95), v543)
	mBase = m.M
	goto L121
L121:
	;
	v547 = F___stpcpy(m, l0+int32(607), v539)
	mBase = m.M
	goto L122
L122:
	;
	v552 = v530
	goto L1
}
