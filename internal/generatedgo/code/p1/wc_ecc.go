package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ecc_cmp_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v248 int64
	_ = v248
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v281 int64
	_ = v281
	var v282 int64
	_ = v282
	var v284 int64
	_ = v284
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int64
	_ = v291
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v315 int32
	_ = v315
	var v322 int32
	_ = v322
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v398 int32
	_ = v398
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v439 int32
	_ = v439
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v459 int32
	_ = v459
	var v466 int32
	_ = v466
	v7 = m.G0
	v9 = v7 - int32(4128)
	m.G0 = v9
	v11 = int32(-173)
	if l0 == int32(0) {
		v466 = v11
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(4128)
	return v466
L2:
	;
	if l1 == int32(0) {
		v466 = v11
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l3 == int32(1) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v19 = F_strlen(m, l0)
	mBase = m.M
	if v19 != l2 {
		v466 = int32(-1)
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v74 = v9 + int32(2064)
	if v74 != 0 {
		goto L27
	} else {
		goto L28
	}
L7:
	;
	v22 = int32(0)
	if l2 == v22 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v71 != 0 {
		goto L23
	} else {
		goto L24
	}
L9:
	;
	v71 = int32(0)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v28 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	v71 = v62 - v64
	goto L8
L13:
	;
	v60 = l1
	v62 = int32(0)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v32 = int32(1)
	v36 = l0 + v32
	v37 = l1
	v38 = l2 - v32
	v39 = v28
	goto L17
L16:
	;
	v60 = v56
	v62 = v58
	goto L12
L17:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v39 != v41 {
		v56 = v37
		v58 = v39
		goto L16
	} else {
		goto L19
	}
L18:
	;
	v56 = v50
	v58 = int32(0)
	goto L16
L19:
	;
	if v41 == int32(0) {
		v56 = v37
		v58 = v39
		goto L16
	} else {
		goto L20
	}
L20:
	;
	if v38 == int32(0) {
		v56 = v37
		v58 = v39
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v47 = int32(1)
	v50 = v37 + v47
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if v51 != 0 {
		v36 = v36 + v47
		v37 = v50
		v38 = v38 - v47
		v39 = v51
		goto L17
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	v72 = int32(-1)
	goto L25
L24:
	;
	v72 = v22
	goto L25
L25:
	;
	v466 = v72
	goto L1
L26:
	;
	goto L45
L27:
	;
	v79 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))) = uint16(v79)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v79
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 1))) = uint8(v79)
	v85 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))) = uint16(v85)
	goto L29
L28:
	;
	goto L29
L29:
	;
	if v9 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v87 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v87)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v87
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 1))) = uint8(v87)
	v93 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 2))) = uint16(v93)
	goto L32
L31:
	;
	goto L32
L32:
	;
	goto L34
L34:
	;
	goto L35
L35:
	;
	goto L37
L37:
	;
	goto L38
L38:
	;
	goto L40
L40:
	;
	goto L41
L41:
	;
	goto L43
L43:
	;
	goto L44
L44:
	;
	goto L26
L45:
	;
	v129 = v9 + int32(2064)
	v136 = m.G0
	v138 = v136 - int32(16)
	v139 = int32(-98)
	if v129 == int32(0) {
		v322 = v139
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v425 = v9 + int32(2064)
	if v425 != 0 {
		goto L108
	} else {
		goto L109
	}
L47:
	;
	if v322 != 0 {
		v423 = v322
		goto L46
	} else {
		goto L76
	}
L48:
	;
	goto L47
L49:
	;
	if l2 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v143 = l1
	goto L52
L51:
	;
	v143 = int32(1)
	goto L52
L52:
	;
	if v143 == int32(0) {
		v322 = v139
		goto L48
	} else {
		goto L53
	}
L53:
	;
	v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 2))))
	if base.Ui32(v146<<(uint(int32(2))%32)) < base.Ui32(l2) {
		v322 = v139
		goto L48
	} else {
		goto L54
	}
L54:
	;
	v151 = l2 + int32(3)
	v153 = int32(base.Ui32(v151) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 2))) = uint16(v153)
	v156 = l2 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l2) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v164 = v151
	v168 = v9 + int32(2072)
	goto L58
L56:
	;
	v198 = v156
	goto L57
L57:
	;
	v202 = int32(0)
	if v202 <= v198 {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v164-int32(7))), 0, 4)))
	v179 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = int32(base.Ui32((v173^base.I32_rotr(v173, int32(16)))&int32(-16711936))>>(uint(v179)%32)) ^ base.I32_rotr(v173, v179)
	v185 = int32(4)
	v188 = v164 - v185
	if base.Ui32(int32(6)) < base.Ui32(v188) {
		v164 = v188
		v168 = v168 + v185
		goto L58
	} else {
		goto L60
	}
L59:
	;
	v198 = v188 - int32(4)
	goto L57
L60:
	;
	goto L59
L61:
	;
	v206 = v9 + int32(2072)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v153<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v198 - int32(1) {
	case 0:
		goto L65
	case 1:
		goto L66
	default:
		goto L64
	}
L62:
	;
	v231 = v153
	goto L63
L63:
	;
	v232 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 14, 2))) = uint16(v232)
	v235 = v231 & v232
	if v235 == int32(0) {
		v315 = v202
		goto L67
	} else {
		goto L68
	}
L64:
	;
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v156)), 0, 1))) = uint8(v227)
	v229 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 2))))
	v231 = v229
	goto L63
L65:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v206-int32(2))), 0, 1))) = uint8(v224)
	goto L64
L66:
	;
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v206-int32(3))), 0, 1))) = uint8(v219)
	goto L65
L67:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 2))) = uint16(v315)
	v322 = int32(0)
	goto L48
L68:
	;
	if v231&int32(1) != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 14, 2))))
	v244 = v235 - int32(1)
	v248 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(2072)+v244<<(uint(int32(2))%32))), 0, 4))))
	v254 = v240 & base.I32_wrap_i64(int64(base.Ui64(v248-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 14, 2))) = uint16(v254)
	v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 14, 2))))
	v258 = v244
	v259 = v256 + v231
	goto L71
L70:
	;
	v258 = v235
	v259 = v231
	goto L71
L71:
	;
	if v231&int32(65535) == int32(1) {
		v315 = v259
		goto L67
	} else {
		goto L72
	}
L72:
	;
	v264 = int32(2)
	v272 = v129 + v258<<(uint(v264)%32)
	v274 = v258 + v264
	v276 = v259
	goto L73
L73:
	;
	v278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 14, 2))))
	v281 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(4))), 0, 4))))
	v282 = int64(1)
	v284 = int64(32)
	v287 = v278 & base.I32_wrap_i64(int64(base.Ui64(v281-v282)>>(uint(v284)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 14, 2))) = uint16(v287)
	v289 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 14, 2))))
	v290 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 14, 2))))
	v291 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))))
	v297 = v290 & base.I32_wrap_i64(int64(base.Ui64(v291-v282)>>(uint(v284)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 14, 2))) = uint16(v297)
	v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 14, 2))))
	v303 = v301 + (v289 + v276)
	v304 = int32(2)
	v305 = v274 - v304
	if v304 < v305 {
		v272 = v272 - int32(8)
		v274 = v305
		v276 = v303
		goto L73
	} else {
		goto L75
	}
L74:
	;
	v315 = v303
	goto L67
L75:
	;
	goto L74
L76:
	;
	v329 = F_sp_read_radix(m, v9, l0, int32(16))
	mBase = m.M
	if v329 != 0 {
		v423 = v329
		goto L46
	} else {
		goto L77
	}
L77:
	;
	v333 = v9 + int32(2064)
	if v333 == v9 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if v421 != 0 {
		goto L104
	} else {
		goto L105
	}
L79:
	;
	v421 = int32(0)
	goto L78
L80:
	;
	goto L81
L81:
	;
	v341 = int32(-1)
	if v333 == int32(0) {
		v410 = v341
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v421 = v410
	goto L78
L83:
	;
	if v9 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v421 = int32(1)
	goto L78
L85:
	;
	goto L86
L86:
	;
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 4, 1))))
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 1))))
	if base.Ui32(v348) < base.Ui32(v347) {
		v410 = v341
		goto L82
	} else {
		goto L87
	}
L87:
	;
	v350 = int32(1)
	if base.Ui32(v347) < base.Ui32(v348) {
		v410 = v350
		goto L82
	} else {
		goto L88
	}
L88:
	;
	v352 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 2))))
	v353 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	if base.Ui32(v353) < base.Ui32(v352) {
		v398 = v350
		goto L89
	} else {
		goto L90
	}
L89:
	;
	if v347 == int32(1) {
		goto L101
	} else {
		goto L102
	}
L90:
	;
	if base.Ui32(v352) < base.Ui32(v353) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v398 = int32(-1)
	goto L89
L92:
	;
	v356 = int32(0)
	if v352 == v356 {
		v398 = v356
		goto L89
	} else {
		goto L93
	}
L93:
	;
	v364 = v352<<(uint(int32(2))%32) + int32(4)
	v367 = v333 + v364
	v368 = v9 + v364
	v373 = v352 + int32(1)
	goto L94
L94:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4)))
	if base.Ui32(v375) < base.Ui32(v374) {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	v398 = v356
	goto L89
L96:
	;
	v398 = int32(1)
	goto L89
L97:
	;
	goto L98
L98:
	;
	if base.Ui32(v374) < base.Ui32(v375) {
		goto L91
	} else {
		goto L99
	}
L99:
	;
	v379 = int32(4)
	v384 = v373 - int32(1)
	if int32(2) <= v384 {
		v367 = v367 - v379
		v368 = v368 - v379
		v373 = v384
		goto L94
	} else {
		goto L100
	}
L100:
	;
	goto L95
L101:
	;
	v406 = int32(0) - v398
	goto L103
L102:
	;
	v406 = v398
	goto L103
L103:
	;
	v410 = v406
	goto L82
L104:
	;
	v422 = int32(-1)
	goto L106
L105:
	;
	v422 = int32(0)
	goto L106
L106:
	;
	v423 = v422
	goto L46
L107:
	;
	if v9 != 0 {
		goto L115
	} else {
		goto L116
	}
L108:
	;
	v427 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 2))))
	if v427 == int32(0) {
		goto L111
	} else {
		goto L112
	}
L109:
	;
	goto L110
L110:
	;
	goto L107
L111:
	;
	v439 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 2))) = uint16(v439)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 8, 4))) = v439
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 4, 1))) = uint8(v439)
	goto L110
L112:
	;
	v431 = v427 << (uint(int32(2)) % 32)
	if v431 == int32(0) {
		goto L111
	} else {
		goto L113
	}
L113:
	;
	base.MemoryFill(m, v9+int32(2072), int32(0), v431)
	goto L111
L114:
	;
	v466 = v423
	goto L1
L115:
	;
	v447 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	if v447 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	goto L117
L117:
	;
	goto L114
L118:
	;
	v459 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v459)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v459
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 1))) = uint8(v459)
	goto L117
L119:
	;
	v451 = v447 << (uint(int32(2)) % 32)
	if v451 == int32(0) {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	base.MemoryFill(m, v9+int32(8), int32(0), v451)
	goto L118
}
func F_wc_ecc_export_point_der(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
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
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v329 int32
	_ = v329
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v463 int32
	_ = v463
	var v474 int32
	_ = v474
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v513 int32
	_ = v513
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v535 int32
	_ = v535
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v557 int32
	_ = v557
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v611 int32
	_ = v611
	var v617 int32
	_ = v617
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v649 int32
	_ = v649
	var v666 int32
	_ = v666
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v693 int32
	_ = v693
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v709 int32
	_ = v709
	var v714 int32
	_ = v714
	var v720 int32
	_ = v720
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v746 int32
	_ = v746
	var v752 int32
	_ = v752
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v776 int32
	_ = v776
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v784 int32
	_ = v784
	var v789 int32
	_ = v789
	var v800 int32
	_ = v800
	var v811 int32
	_ = v811
	var v833 int32
	_ = v833
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v851 int32
	_ = v851
	v9 = m.G0
	v11 = v9 - int32(272)
	m.G0 = v11
	v13 = int32(-170)
	if base.Ui32(int32(4)) < base.Ui32(l0) {
		v851 = v13
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(272)
	return v851
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0*int32(52)+int32(18535264))), 0, 4)))
	if l2 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v842 | int32(1)
	v851 = v844
	goto L1
L4:
	;
	if l2 == int32(0) {
		v851 = v13
		goto L1
	} else {
		goto L8
	}
L5:
	;
	if l1 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if l3 == int32(0) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v842 = v20 << (uint(int32(1)) % 32)
	v844 = int32(-202)
	goto L3
L8:
	;
	if l1 == int32(0) {
		v851 = v13
		goto L1
	} else {
		goto L9
	}
L9:
	;
	if l3 == int32(0) {
		v851 = v13
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v36 = v20 << (uint(int32(1)) % 32)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v37) <= base.Ui32(v36) {
		v842 = v36
		v844 = int32(-132)
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v39 = int32(0)
	if l1 == v39 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if base.Ui32(v20) < base.Ui32(v99) {
		v851 = v13
		goto L1
	} else {
		goto L32
	}
L13:
	;
	v99 = int32(0)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v45 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v99 = (v89 + int32(7)) >> (uint(int32(3)) % 32)
	goto L12
L17:
	;
	v89 = v39
	goto L16
L18:
	;
	goto L19
L19:
	;
	v57 = v45<<(uint(int32(2))%32) + l1 + int32(4)
	v59 = v45 << (uint(int32(5)) % 32)
	v60 = v45 + int32(1)
	goto L21
L20:
	;
	if base.Ui32(v61) <= base.Ui32(int32(65535)) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v61 != 0 {
		goto L20
	} else {
		goto L23
	}
L22:
	;
	v89 = int32(0)
	goto L16
L23:
	;
	v67 = v60 - int32(1)
	if int32(2) <= v67 {
		v57 = v57 - int32(4)
		v59 = v59 - int32(32)
		v60 = v67
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v89 = v59 - base.I32_clz(v61)
	goto L16
L26:
	;
	goto L27
L27:
	;
	if v61 < int32(0) {
		v89 = v59
		goto L16
	} else {
		goto L28
	}
L28:
	;
	v78 = v61
	v79 = v59
	goto L29
L29:
	;
	v81 = int32(1)
	v82 = v79 - v81
	v84 = v78 << (uint(v81) % 32)
	if int32(0) <= v84 {
		v78 = v84
		v79 = v82
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v89 = v82
	goto L16
L31:
	;
	goto L30
L32:
	;
	v102 = l1 + int32(2060)
	v103 = int32(0)
	if v102 == v103 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if base.Ui32(v20) < base.Ui32(v163) {
		v851 = v13
		goto L1
	} else {
		goto L53
	}
L34:
	;
	v163 = int32(0)
	goto L33
L35:
	;
	goto L36
L36:
	;
	v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))))
	if v109 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v163 = (v153 + int32(7)) >> (uint(int32(3)) % 32)
	goto L33
L38:
	;
	v153 = v103
	goto L37
L39:
	;
	goto L40
L40:
	;
	v121 = v109<<(uint(int32(2))%32) + v102 + int32(4)
	v123 = v109 << (uint(int32(5)) % 32)
	v124 = v109 + int32(1)
	goto L42
L41:
	;
	if base.Ui32(v125) <= base.Ui32(int32(65535)) {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	if v125 != 0 {
		goto L41
	} else {
		goto L44
	}
L43:
	;
	v153 = int32(0)
	goto L37
L44:
	;
	v131 = v124 - int32(1)
	if int32(2) <= v131 {
		v121 = v121 - int32(4)
		v123 = v123 - int32(32)
		v124 = v131
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v153 = v123 - base.I32_clz(v125)
	goto L37
L47:
	;
	goto L48
L48:
	;
	if v125 < int32(0) {
		v153 = v123
		goto L37
	} else {
		goto L49
	}
L49:
	;
	v142 = v125
	v143 = v123
	goto L50
L50:
	;
	v145 = int32(1)
	v146 = v143 - v145
	v148 = v142 << (uint(v145) % 32)
	if int32(0) <= v148 {
		v142 = v148
		v143 = v146
		goto L50
	} else {
		goto L52
	}
L51:
	;
	v153 = v146
	goto L37
L52:
	;
	goto L51
L53:
	;
	v165 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v165)
	v167 = int32(0)
	base.MemoryFill(m, v11, v167, int32(257))
	if l1 == v167 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v232 = v11 + (v20 - v230)
	v233 = int32(0)
	v245 = int32(-98)
	if l1 == v233 {
		v474 = v245
		goto L75
	} else {
		goto L76
	}
L55:
	;
	v230 = int32(0)
	goto L54
L56:
	;
	goto L57
L57:
	;
	v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v176 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v230 = (v220 + int32(7)) >> (uint(int32(3)) % 32)
	goto L54
L59:
	;
	v220 = v167
	goto L58
L60:
	;
	goto L61
L61:
	;
	v188 = v176<<(uint(int32(2))%32) + l1 + int32(4)
	v190 = v176 << (uint(int32(5)) % 32)
	v191 = v176 + int32(1)
	goto L63
L62:
	;
	if base.Ui32(v192) <= base.Ui32(int32(65535)) {
		goto L67
	} else {
		goto L68
	}
L63:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	if v192 != 0 {
		goto L62
	} else {
		goto L65
	}
L64:
	;
	v220 = int32(0)
	goto L58
L65:
	;
	v198 = v191 - int32(1)
	if int32(2) <= v198 {
		v188 = v188 - int32(4)
		v190 = v190 - int32(32)
		v191 = v198
		goto L63
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	v220 = v190 - base.I32_clz(v192)
	goto L58
L68:
	;
	goto L69
L69:
	;
	if v192 < int32(0) {
		v220 = v190
		goto L58
	} else {
		goto L70
	}
L70:
	;
	v209 = v192
	v210 = v190
	goto L71
L71:
	;
	v212 = int32(1)
	v213 = v210 - v212
	v215 = v209 << (uint(v212) % 32)
	if int32(0) <= v215 {
		v209 = v215
		v210 = v213
		goto L71
	} else {
		goto L73
	}
L72:
	;
	v220 = v213
	goto L58
L73:
	;
	goto L72
L74:
	;
	if v496 != 0 {
		v851 = v496
		goto L1
	} else {
		goto L122
	}
L75:
	;
	v496 = v474
	goto L74
L76:
	;
	v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v248 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	if v232 == int32(0) {
		v474 = v245
		goto L75
	} else {
		goto L93
	}
L78:
	;
	v312 = v233
	goto L77
L79:
	;
	goto L80
L80:
	;
	v262 = v248 << (uint(int32(5)) % 32)
	v263 = v248 + int32(1)
	v264 = v248<<(uint(int32(2))%32) + l1 + int32(4)
	goto L82
L81:
	;
	if base.Ui32(v274) <= base.Ui32(int32(65535)) {
		goto L86
	} else {
		goto L87
	}
L82:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	if v274 != 0 {
		goto L81
	} else {
		goto L84
	}
L83:
	;
	v312 = int32(0)
	goto L77
L84:
	;
	v280 = v263 - int32(1)
	if int32(2) <= v280 {
		v262 = v262 - int32(32)
		v263 = v280
		v264 = v264 - int32(4)
		goto L82
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	v312 = v262 - base.I32_clz(v274)
	goto L77
L87:
	;
	goto L88
L88:
	;
	if v274 < int32(0) {
		v312 = v262
		goto L77
	} else {
		goto L89
	}
L89:
	;
	v292 = v262
	v295 = v274
	goto L90
L90:
	;
	v304 = int32(1)
	v305 = v292 - v304
	v307 = v295 << (uint(v304) % 32)
	if int32(0) <= v307 {
		v292 = v305
		v295 = v307
		goto L90
	} else {
		goto L92
	}
L91:
	;
	v312 = v305
	goto L77
L92:
	;
	goto L91
L93:
	;
	v329 = (v312 + int32(7)) >> (uint(int32(3)) % 32)
	if v329 < int32(0) {
		v474 = v245
		goto L75
	} else {
		goto L94
	}
L94:
	;
	if v329 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	v463 = int32(0)
	if v452 == v463 {
		v474 = v463
		goto L75
	} else {
		goto L121
	}
L96:
	;
	if v329 != 0 {
		v452 = v329
		goto L95
	} else {
		goto L120
	}
L97:
	;
	if v248 == int32(0) {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+v329-int32(1))), 0, 1))) = uint8(v340)
	v343 = int32(base.Ui32(v340) >> (uint(int32(8)) % 32))
	v344 = int32(2)
	v347 = int32(base.Ui32(v329+v344) >> (uint(v344) % 32))
	if v347 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v439 = int32(-98)
	if v429 != 0 {
		goto L114
	} else {
		goto L115
	}
L100:
	;
	v356 = int32(0)
	v360 = v356
	v362 = v343
	v363 = v340
	v364 = v356
	v366 = int32(-1)
	v367 = v232 - int32(5)
	goto L103
L101:
	;
	v415 = v343
	goto L102
L102:
	;
	v429 = v415
	v431 = v347
	goto L99
L103:
	;
	v372 = v329 + v367
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+int32(3))), 0, 1))) = uint8(v362)
	v377 = int32(base.Ui32(v363) >> (uint(int32(16)) % 32))
	if v360 == v329-int32(2) {
		v429 = v377
		v431 = v364
		goto L99
	} else {
		goto L105
	}
L104:
	;
	v415 = v409
	goto L102
L105:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+int32(2))), 0, 1))) = uint8(v377)
	v383 = int32(base.Ui32(v363) >> (uint(int32(24)) % 32))
	if base.Ui32(v329+v366) < base.Ui32(int32(3)) {
		v429 = v383
		v431 = v364
		goto L99
	} else {
		goto L106
	}
L106:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+int32(1))), 0, 1))) = uint8(v383)
	if v360 == v329-int32(4) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v429 = int32(0)
	v431 = v364
	goto L99
L108:
	;
	goto L109
L109:
	;
	v393 = v364 + int32(1)
	v394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if base.Ui32(v394) <= base.Ui32(v393) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v452 = v329 - v360 - int32(4)
	goto L95
L111:
	;
	goto L112
L112:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360+(l1+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))) = uint8(v400)
	v402 = int32(4)
	v409 = int32(base.Ui32(v400) >> (uint(int32(8)) % 32))
	if v393 != v347 {
		v360 = v360 + v402
		v362 = v409
		v363 = v400
		v364 = v393
		v366 = v366 - v402
		v367 = v367 - v402
		goto L103
	} else {
		goto L113
	}
L113:
	;
	goto L104
L114:
	;
	v442 = v439
	goto L116
L115:
	;
	v442 = int32(0)
	goto L116
L116:
	;
	v443 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if base.Ui32(v431) < base.Ui32(v443-int32(1)) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v447 = v439
	goto L119
L118:
	;
	v447 = v442
	goto L119
L119:
	;
	v496 = v447
	goto L74
L120:
	;
	v496 = int32(0)
	goto L74
L121:
	;
	base.MemoryFill(m, v232, int32(0), v452)
	v474 = v463
	goto L75
L122:
	;
	v498 = l2 + int32(1)
	v499 = int32(0)
	v500 = base.B2i32(v20 == v499)
	if v500 == v499 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	base.MemoryCopy(m, v498, v11, v20)
	goto L125
L124:
	;
	goto L125
L125:
	;
	v504 = int32(0)
	base.MemoryFill(m, v11, v504, int32(257))
	if v102 == v504 {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	v569 = v11 + (v20 - v567)
	v570 = int32(0)
	v582 = int32(-98)
	if v102 == v570 {
		v811 = v582
		goto L147
	} else {
		goto L148
	}
L127:
	;
	v567 = int32(0)
	goto L126
L128:
	;
	goto L129
L129:
	;
	v513 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))))
	if v513 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v567 = (v557 + int32(7)) >> (uint(int32(3)) % 32)
	goto L126
L131:
	;
	v557 = v504
	goto L130
L132:
	;
	goto L133
L133:
	;
	v525 = v513<<(uint(int32(2))%32) + v102 + int32(4)
	v527 = v513 << (uint(int32(5)) % 32)
	v528 = v513 + int32(1)
	goto L135
L134:
	;
	if base.Ui32(v529) <= base.Ui32(int32(65535)) {
		goto L139
	} else {
		goto L140
	}
L135:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 0, 4)))
	if v529 != 0 {
		goto L134
	} else {
		goto L137
	}
L136:
	;
	v557 = int32(0)
	goto L130
L137:
	;
	v535 = v528 - int32(1)
	if int32(2) <= v535 {
		v525 = v525 - int32(4)
		v527 = v527 - int32(32)
		v528 = v535
		goto L135
	} else {
		goto L138
	}
L138:
	;
	goto L136
L139:
	;
	v557 = v527 - base.I32_clz(v529)
	goto L130
L140:
	;
	goto L141
L141:
	;
	if v529 < int32(0) {
		v557 = v527
		goto L130
	} else {
		goto L142
	}
L142:
	;
	v546 = v529
	v547 = v527
	goto L143
L143:
	;
	v549 = int32(1)
	v550 = v547 - v549
	v552 = v546 << (uint(v549) % 32)
	if int32(0) <= v552 {
		v546 = v552
		v547 = v550
		goto L143
	} else {
		goto L145
	}
L144:
	;
	v557 = v550
	goto L130
L145:
	;
	goto L144
L146:
	;
	if v833 != 0 {
		v851 = v833
		goto L1
	} else {
		goto L194
	}
L147:
	;
	v833 = v811
	goto L146
L148:
	;
	v585 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))))
	if v585 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	if v569 == int32(0) {
		v811 = v582
		goto L147
	} else {
		goto L165
	}
L150:
	;
	v649 = v570
	goto L149
L151:
	;
	goto L152
L152:
	;
	v599 = v585 << (uint(int32(5)) % 32)
	v600 = v585 + int32(1)
	v601 = v585<<(uint(int32(2))%32) + v102 + int32(4)
	goto L154
L153:
	;
	if base.Ui32(v611) <= base.Ui32(int32(65535)) {
		goto L158
	} else {
		goto L159
	}
L154:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 4)))
	if v611 != 0 {
		goto L153
	} else {
		goto L156
	}
L155:
	;
	v649 = int32(0)
	goto L149
L156:
	;
	v617 = v600 - int32(1)
	if int32(2) <= v617 {
		v599 = v599 - int32(32)
		v600 = v617
		v601 = v601 - int32(4)
		goto L154
	} else {
		goto L157
	}
L157:
	;
	goto L155
L158:
	;
	v649 = v599 - base.I32_clz(v611)
	goto L149
L159:
	;
	goto L160
L160:
	;
	if v611 < int32(0) {
		v649 = v599
		goto L149
	} else {
		goto L161
	}
L161:
	;
	v629 = v599
	v632 = v611
	goto L162
L162:
	;
	v641 = int32(1)
	v642 = v629 - v641
	v644 = v632 << (uint(v641) % 32)
	if int32(0) <= v644 {
		v629 = v642
		v632 = v644
		goto L162
	} else {
		goto L164
	}
L163:
	;
	v649 = v642
	goto L149
L164:
	;
	goto L163
L165:
	;
	v666 = (v649 + int32(7)) >> (uint(int32(3)) % 32)
	if v666 < int32(0) {
		v811 = v582
		goto L147
	} else {
		goto L166
	}
L166:
	;
	if v666 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	v800 = int32(0)
	if v789 == v800 {
		v811 = v800
		goto L147
	} else {
		goto L193
	}
L168:
	;
	if v666 != 0 {
		v789 = v666
		goto L167
	} else {
		goto L192
	}
L169:
	;
	if v585 == int32(0) {
		goto L168
	} else {
		goto L170
	}
L170:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569+v666-int32(1))), 0, 1))) = uint8(v677)
	v680 = int32(base.Ui32(v677) >> (uint(int32(8)) % 32))
	v681 = int32(2)
	v684 = int32(base.Ui32(v666+v681) >> (uint(v681) % 32))
	if v684 != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	v776 = int32(-98)
	if v766 != 0 {
		goto L186
	} else {
		goto L187
	}
L172:
	;
	v693 = int32(0)
	v697 = v693
	v699 = v680
	v700 = v677
	v701 = v693
	v703 = int32(-1)
	v704 = v569 - int32(5)
	goto L175
L173:
	;
	v752 = v680
	goto L174
L174:
	;
	v766 = v752
	v768 = v684
	goto L171
L175:
	;
	v709 = v666 + v704
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709+int32(3))), 0, 1))) = uint8(v699)
	v714 = int32(base.Ui32(v700) >> (uint(int32(16)) % 32))
	if v697 == v666-int32(2) {
		v766 = v714
		v768 = v701
		goto L171
	} else {
		goto L177
	}
L176:
	;
	v752 = v746
	goto L174
L177:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709+int32(2))), 0, 1))) = uint8(v714)
	v720 = int32(base.Ui32(v700) >> (uint(int32(24)) % 32))
	if base.Ui32(v666+v703) < base.Ui32(int32(3)) {
		v766 = v720
		v768 = v701
		goto L171
	} else {
		goto L178
	}
L178:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709+int32(1))), 0, 1))) = uint8(v720)
	if v697 == v666-int32(4) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v766 = int32(0)
	v768 = v701
	goto L171
L180:
	;
	goto L181
L181:
	;
	v730 = v701 + int32(1)
	v731 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))))
	if base.Ui32(v731) <= base.Ui32(v730) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v789 = v666 - v697 - int32(4)
	goto L167
L183:
	;
	goto L184
L184:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697+(l1+int32(2072)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 0, 1))) = uint8(v737)
	v739 = int32(4)
	v746 = int32(base.Ui32(v737) >> (uint(int32(8)) % 32))
	if v730 != v684 {
		v697 = v697 + v739
		v699 = v746
		v700 = v737
		v701 = v730
		v703 = v703 - v739
		v704 = v704 - v739
		goto L175
	} else {
		goto L185
	}
L185:
	;
	goto L176
L186:
	;
	v779 = v776
	goto L188
L187:
	;
	v779 = int32(0)
	goto L188
L188:
	;
	v780 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))))
	if base.Ui32(v768) < base.Ui32(v780-int32(1)) {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v784 = v776
	goto L191
L190:
	;
	v784 = v779
	goto L191
L191:
	;
	v833 = v784
	goto L146
L192:
	;
	v833 = int32(0)
	goto L146
L193:
	;
	base.MemoryFill(m, v569, int32(0), v789)
	v811 = v800
	goto L147
L194:
	;
	if v500 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	base.MemoryCopy(m, v20+v498, v11, v20)
	goto L197
L196:
	;
	goto L197
L197:
	;
	v842 = v36
	v844 = int32(0)
	goto L3
}
func F_wc_ecc_export_x963_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	if l3 != 0 {
		v105 = int32(-174)
	} else {
		v14 = m.G0
		v16 = v14 - int32(272)
		m.G0 = v16
		if l1 != 0 {
			v32 = int32(-170)
			if l1 == int32(0) {
				v96 = v32
			} else {
				if l0 == int32(0) {
					v96 = v32
				} else {
					if l2 == int32(0) {
						v96 = v32
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						switch v40 {
						case 0:
							v96 = int32(-170)
						default:
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if base.Ui32(v41-int32(5)) < base.Ui32(int32(-6)) {
								v96 = int32(-170)
							} else {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								if v46 != 0 {
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
									v50 = int32(1)
									v51 = v49 << (uint(v50) % 32)
									v53 = v51 | v50
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									if base.Ui32(v54) <= base.Ui32(v51) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v53
										v96 = int32(-132)
									} else {
										v59 = l0 + int32(24)
										v60 = F_sp_unsigned_bin_size(m, v59)
										mBase = m.M
										v61 = int32(-132)
										v63 = l0 + int32(2084)
										v64 = F_sp_unsigned_bin_size(m, v63)
										mBase = m.M
										if base.Ui32(v49) < base.Ui32(v60) {
											v96 = v61
										} else {
											if base.Ui32(v49) < base.Ui32(v64) {
												v96 = v61
											} else {
												v67 = int32(4)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v67)
												base.MemoryFill(m, v16, int32(0), int32(257))
												v74 = F_sp_to_unsigned_bin(m, v59, v16+(v49-v60))
												mBase = m.M
												if v74 != 0 {
													v96 = v74
												} else {
													v76 = l1 + int32(1)
													v77 = int32(0)
													v78 = base.B2i32(v49 == v77)
													if v78 == v77 {
														base.MemoryCopy(m, v76, v16, v49)
													} else {
													}
													base.MemoryFill(m, v16, int32(0), int32(257))
													v87 = F_sp_to_unsigned_bin(m, v63, v16+(v49-v64))
													mBase = m.M
													if v87 != 0 {
														v96 = v87
													} else {
														if v78 == int32(0) {
															base.MemoryCopy(m, v76+v49, v16, v49)
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v53
														v96 = int32(0)
													}
												}
											}
										}
									}
								} else {
									v96 = int32(-170)
								}
							}
						case 3:
							v96 = int32(-246)
						}
					}
				}
			}
		} else {
			if l0 == int32(0) {
				v32 = int32(-170)
				if l1 == int32(0) {
					v96 = v32
				} else {
					if l0 == int32(0) {
						v96 = v32
					} else {
						if l2 == int32(0) {
							v96 = v32
						} else {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							switch v40 {
							case 0:
								v96 = int32(-170)
							default:
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if base.Ui32(v41-int32(5)) < base.Ui32(int32(-6)) {
									v96 = int32(-170)
								} else {
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									if v46 != 0 {
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
										v50 = int32(1)
										v51 = v49 << (uint(v50) % 32)
										v53 = v51 | v50
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										if base.Ui32(v54) <= base.Ui32(v51) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v53
											v96 = int32(-132)
										} else {
											v59 = l0 + int32(24)
											v60 = F_sp_unsigned_bin_size(m, v59)
											mBase = m.M
											v61 = int32(-132)
											v63 = l0 + int32(2084)
											v64 = F_sp_unsigned_bin_size(m, v63)
											mBase = m.M
											if base.Ui32(v49) < base.Ui32(v60) {
												v96 = v61
											} else {
												if base.Ui32(v49) < base.Ui32(v64) {
													v96 = v61
												} else {
													v67 = int32(4)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v67)
													base.MemoryFill(m, v16, int32(0), int32(257))
													v74 = F_sp_to_unsigned_bin(m, v59, v16+(v49-v60))
													mBase = m.M
													if v74 != 0 {
														v96 = v74
													} else {
														v76 = l1 + int32(1)
														v77 = int32(0)
														v78 = base.B2i32(v49 == v77)
														if v78 == v77 {
															base.MemoryCopy(m, v76, v16, v49)
														} else {
														}
														base.MemoryFill(m, v16, int32(0), int32(257))
														v87 = F_sp_to_unsigned_bin(m, v63, v16+(v49-v64))
														mBase = m.M
														if v87 != 0 {
															v96 = v87
														} else {
															if v78 == int32(0) {
																base.MemoryCopy(m, v76+v49, v16, v49)
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v53
															v96 = int32(0)
														}
													}
												}
											}
										}
									} else {
										v96 = int32(-170)
									}
								}
							case 3:
								v96 = int32(-246)
							}
						}
					}
				}
			} else {
				if l2 == int32(0) {
					v32 = int32(-170)
					if l1 == int32(0) {
						v96 = v32
					} else {
						if l0 == int32(0) {
							v96 = v32
						} else {
							if l2 == int32(0) {
								v96 = v32
							} else {
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								switch v40 {
								case 0:
									v96 = int32(-170)
								default:
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if base.Ui32(v41-int32(5)) < base.Ui32(int32(-6)) {
										v96 = int32(-170)
									} else {
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										if v46 != 0 {
											v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
											v50 = int32(1)
											v51 = v49 << (uint(v50) % 32)
											v53 = v51 | v50
											v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											if base.Ui32(v54) <= base.Ui32(v51) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v53
												v96 = int32(-132)
											} else {
												v59 = l0 + int32(24)
												v60 = F_sp_unsigned_bin_size(m, v59)
												mBase = m.M
												v61 = int32(-132)
												v63 = l0 + int32(2084)
												v64 = F_sp_unsigned_bin_size(m, v63)
												mBase = m.M
												if base.Ui32(v49) < base.Ui32(v60) {
													v96 = v61
												} else {
													if base.Ui32(v49) < base.Ui32(v64) {
														v96 = v61
													} else {
														v67 = int32(4)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v67)
														base.MemoryFill(m, v16, int32(0), int32(257))
														v74 = F_sp_to_unsigned_bin(m, v59, v16+(v49-v60))
														mBase = m.M
														if v74 != 0 {
															v96 = v74
														} else {
															v76 = l1 + int32(1)
															v77 = int32(0)
															v78 = base.B2i32(v49 == v77)
															if v78 == v77 {
																base.MemoryCopy(m, v76, v16, v49)
															} else {
															}
															base.MemoryFill(m, v16, int32(0), int32(257))
															v87 = F_sp_to_unsigned_bin(m, v63, v16+(v49-v64))
															mBase = m.M
															if v87 != 0 {
																v96 = v87
															} else {
																if v78 == int32(0) {
																	base.MemoryCopy(m, v76+v49, v16, v49)
																} else {
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v53
																v96 = int32(0)
															}
														}
													}
												}
											}
										} else {
											v96 = int32(-170)
										}
									}
								case 3:
									v96 = int32(-246)
								}
							}
						}
					}
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v22 != 0 {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						v24 = int32(1)
						v29 = v23<<(uint(v24)%32) | v24
					} else {
						v29 = int32(133)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v29
					v96 = int32(-202)
				}
			}
		}
		m.G0 = v16 + int32(272)
		v105 = v96
	}
	return v105
}
func F_wc_ecc_key_new(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	v4 = F_wolfSSL_Malloc(m, int32(8272))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			base.MemoryFill(m, v4, int32(0), int32(8272))
			v12 = v4 + int32(6208)
			v14 = v4 + int32(24)
			v16 = v4 + int32(2084)
			v18 = v4 + int32(4144)
			if v12 != 0 {
				v21 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v21)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v21
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))) = uint8(v21)
				v27 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 2))) = uint16(v27)
			} else {
			}
			if v14 != 0 {
				v29 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))) = uint16(v29)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v29
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))) = uint8(v29)
				v35 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2, 2))) = uint16(v35)
			} else {
			}
			if v16 != 0 {
				v37 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v37)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v37
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))) = uint8(v37)
				v43 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 2))) = uint16(v43)
			} else {
			}
			if v18 != 0 {
				v45 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))) = uint16(v45)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v45
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 1))) = uint8(v45)
				v51 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 2))) = uint16(v51)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 20, 4))) = l0
			return v4
		} else {
			return int32(0)
		}
	}
}
func F_wc_ecc_make_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = int32(0)
	v6 = F__ecc_make_key_ex(m, l0, l1, l2, v4, v4)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wc_ecc_make_key_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F__ecc_make_key_ex(m, l0, l1, l2, l3, l4)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wc_ecc_make_pub(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	v3 = int32(0)
	v5, v5__h = 0x0, 0x0
	v6 = m.G0
	v8 = v6 - int32(944)
	m.G0 = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v8, int32(16), v5, v5__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v3
	base.Simd_p_v128_store(m, v8, v3, v5, v5__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v8 + int32(48)
	if l0 == v3 {
		v109 = int32(-173)
		m.G0 = v8 + int32(944)
		return v109
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v29 = F_wc_ecc_curve_load(m, v27, v8, int32(63))
		mBase = m.M
		if v29 == int32(0) {
			v33 = F_ecc_make_pub_ex(m, l0, v8, l1, int32(0))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				v37 = v33
				if v8 != 0 {
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
					if v40&int32(1) != 0 {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						if v43 != 0 {
							F_sp_clear(m, v43)
							mBase = m.M
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
							v46 = v45
						} else {
							v46 = v40
						}
						v48 = v46 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v48)
						v50 = v48
					} else {
						v50 = v40
					}
					if v50&int32(2) != 0 {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						if v54 != 0 {
							F_sp_clear(m, v54)
							mBase = m.M
							v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
							v57 = v56
						} else {
							v57 = v50
						}
						v59 = v57 & int32(253)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v59)
						v61 = v59
					} else {
						v61 = v50
					}
					if v61&int32(4) != 0 {
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						if v65 != 0 {
							F_sp_clear(m, v65)
							mBase = m.M
							v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
							v68 = v67
						} else {
							v68 = v61
						}
						v70 = v68 & int32(251)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v70)
						v72 = v70
					} else {
						v72 = v61
					}
					if v72&int32(8) != 0 {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
						if v76 != 0 {
							F_sp_clear(m, v76)
							mBase = m.M
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
							v79 = v78
						} else {
							v79 = v72
						}
						v81 = v79 & int32(247)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v81)
						v83 = v81
					} else {
						v83 = v72
					}
					if v83&int32(16) != 0 {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
						if v87 != 0 {
							F_sp_clear(m, v87)
							mBase = m.M
							v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
							v90 = v89
						} else {
							v90 = v83
						}
						v92 = v90 & int32(239)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v92)
						v94 = v92
					} else {
						v94 = v83
					}
					if v94&int32(32) == int32(0) {
					} else {
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
						if v100 == int32(0) {
						} else {
							F_sp_clear(m, v100)
							mBase = m.M
						}
					}
					v105 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v105)
				} else {
				}
				v109 = v37
				m.G0 = v8 + int32(944)
				return v109
			}
		} else {
			v37 = v29
			if v8 != 0 {
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
				if v40&int32(1) != 0 {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					if v43 != 0 {
						F_sp_clear(m, v43)
						mBase = m.M
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
						v46 = v45
					} else {
						v46 = v40
					}
					v48 = v46 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v48)
					v50 = v48
				} else {
					v50 = v40
				}
				if v50&int32(2) != 0 {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
					if v54 != 0 {
						F_sp_clear(m, v54)
						mBase = m.M
						v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
						v57 = v56
					} else {
						v57 = v50
					}
					v59 = v57 & int32(253)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v59)
					v61 = v59
				} else {
					v61 = v50
				}
				if v61&int32(4) != 0 {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					if v65 != 0 {
						F_sp_clear(m, v65)
						mBase = m.M
						v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
						v68 = v67
					} else {
						v68 = v61
					}
					v70 = v68 & int32(251)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v70)
					v72 = v70
				} else {
					v72 = v61
				}
				if v72&int32(8) != 0 {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
					if v76 != 0 {
						F_sp_clear(m, v76)
						mBase = m.M
						v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
						v79 = v78
					} else {
						v79 = v72
					}
					v81 = v79 & int32(247)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v81)
					v83 = v81
				} else {
					v83 = v72
				}
				if v83&int32(16) != 0 {
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
					if v87 != 0 {
						F_sp_clear(m, v87)
						mBase = m.M
						v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
						v90 = v89
					} else {
						v90 = v83
					}
					v92 = v90 & int32(239)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v92)
					v94 = v92
				} else {
					v94 = v83
				}
				if v94&int32(32) == int32(0) {
				} else {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
					if v100 == int32(0) {
					} else {
						F_sp_clear(m, v100)
						mBase = m.M
					}
				}
				v105 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v105)
			} else {
			}
			v109 = v37
			m.G0 = v8 + int32(944)
			return v109
		}
	}
}
func F_wc_ecc_mulmod_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v35 int32
	_ = v35
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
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
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v564 int32
	_ = v564
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v657 int32
	_ = v657
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v681 int32
	_ = v681
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v729 int32
	_ = v729
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v769 int32
	_ = v769
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v790 int32
	_ = v790
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v832 int32
	_ = v832
	var v844 int32
	_ = v844
	var v852 int32
	_ = v852
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	var v875 int32
	_ = v875
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v890 int32
	_ = v890
	var v895 int32
	_ = v895
	var v909 int32
	_ = v909
	var v917 int32
	_ = v917
	var v921 int32
	_ = v921
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v943 int32
	_ = v943
	var v948 int32
	_ = v948
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v963 int32
	_ = v963
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v976 int32
	_ = v976
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v998 int32
	_ = v998
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1026 int32
	_ = v1026
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1043 int32
	_ = v1043
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1061 int32
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1079 int32
	_ = v1079
	var v1092 int32
	_ = v1092
	var v1096 int32
	_ = v1096
	var v1106 int32
	_ = v1106
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1112 int32
	_ = v1112
	var v1123 int32
	_ = v1123
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1138 int32
	_ = v1138
	var v1143 int32
	_ = v1143
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1152 int32
	_ = v1152
	var v1155 int32
	_ = v1155
	var v1158 int32
	_ = v1158
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1168 int32
	_ = v1168
	var v1171 int32
	_ = v1171
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1193 int32
	_ = v1193
	var v1203 int32
	_ = v1203
	var v1204 int32
	_ = v1204
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1221 int32
	_ = v1221
	var v1228 int32
	_ = v1228
	var v1230 int32
	_ = v1230
	var v1238 int32
	_ = v1238
	var v1240 int32
	_ = v1240
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1256 int32
	_ = v1256
	var v1259 int32
	_ = v1259
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1266 int32
	_ = v1266
	var v1274 int32
	_ = v1274
	var v1287 int32
	_ = v1287
	var v1291 int32
	_ = v1291
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1307 int32
	_ = v1307
	var v1318 int32
	_ = v1318
	var v1320 int32
	_ = v1320
	var v1321 int32
	_ = v1321
	var v1323 int32
	_ = v1323
	var v1324 int32
	_ = v1324
	var v1332 int32
	_ = v1332
	var v1337 int32
	_ = v1337
	var v1340 int32
	_ = v1340
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1346 int32
	_ = v1346
	var v1349 int32
	_ = v1349
	var v1352 int32
	_ = v1352
	var v1359 int32
	_ = v1359
	var v1360 int32
	_ = v1360
	var v1362 int32
	_ = v1362
	var v1365 int32
	_ = v1365
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1379 int32
	_ = v1379
	var v1380 int32
	_ = v1380
	var v1387 int32
	_ = v1387
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1405 int32
	_ = v1405
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1415 int32
	_ = v1415
	var v1422 int32
	_ = v1422
	var v1424 int32
	_ = v1424
	var v1432 int32
	_ = v1432
	var v1434 int32
	_ = v1434
	var v1436 int32
	_ = v1436
	var v1437 int32
	_ = v1437
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1444 int32
	_ = v1444
	var v1450 int32
	_ = v1450
	var v1453 int32
	_ = v1453
	var v1458 int32
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1468 int32
	_ = v1468
	var v1481 int32
	_ = v1481
	var v1485 int32
	_ = v1485
	var v1495 int32
	_ = v1495
	var v1497 int32
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1501 int32
	_ = v1501
	var v1512 int32
	_ = v1512
	var v1515 int32
	_ = v1515
	var v1517 int32
	_ = v1517
	var v1521 int32
	_ = v1521
	var v1523 int32
	_ = v1523
	var v1524 int32
	_ = v1524
	var v1528 int32
	_ = v1528
	var v1531 int32
	_ = v1531
	var v1535 int32
	_ = v1535
	var v1543 int32
	_ = v1543
	var v1551 int32
	_ = v1551
	var v1555 int32
	_ = v1555
	var v1563 int32
	_ = v1563
	var v1571 int32
	_ = v1571
	var v1575 int32
	_ = v1575
	var v1583 int32
	_ = v1583
	var v1590 int32
	_ = v1590
	var v1601 int32
	_ = v1601
	var v1620 int32
	_ = v1620
	var v1625 int32
	_ = v1625
	var v1629 int32
	_ = v1629
	var v1637 int32
	_ = v1637
	var v1645 int32
	_ = v1645
	var v1647 int32
	_ = v1647
	var v1651 int32
	_ = v1651
	var v1659 int32
	_ = v1659
	var v1667 int32
	_ = v1667
	var v1669 int32
	_ = v1669
	var v1673 int32
	_ = v1673
	var v1681 int32
	_ = v1681
	var v1688 int32
	_ = v1688
	var v1694 int32
	_ = v1694
	var v1700 int32
	_ = v1700
	var v1704 int32
	_ = v1704
	var v1708 int32
	_ = v1708
	var v1712 int32
	_ = v1712
	var v1720 int32
	_ = v1720
	var v1728 int32
	_ = v1728
	var v1730 int32
	_ = v1730
	var v1734 int32
	_ = v1734
	var v1742 int32
	_ = v1742
	var v1750 int32
	_ = v1750
	var v1752 int32
	_ = v1752
	var v1756 int32
	_ = v1756
	var v1764 int32
	_ = v1764
	var v1771 int32
	_ = v1771
	var v1777 int32
	_ = v1777
	var v1778 int32
	_ = v1778
	var v1782 int32
	_ = v1782
	var v1786 int32
	_ = v1786
	var v1794 int32
	_ = v1794
	var v1802 int32
	_ = v1802
	var v1804 int32
	_ = v1804
	var v1808 int32
	_ = v1808
	var v1816 int32
	_ = v1816
	var v1824 int32
	_ = v1824
	var v1826 int32
	_ = v1826
	var v1830 int32
	_ = v1830
	var v1838 int32
	_ = v1838
	var v1845 int32
	_ = v1845
	var v1851 int32
	_ = v1851
	var v1858 int32
	_ = v1858
	v15 = m.G0
	v17 = v15 - int32(32)
	m.G0 = v17
	v19 = int32(-170)
	if l0 == int32(0) {
		v1858 = v19
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(32)
	return v1858
L2:
	;
	if l1 == int32(0) {
		v1858 = v19
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v1858 = v19
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l4 == int32(0) {
		v1858 = v19
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l0 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if l5 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L7:
	;
	v86 = int32(0)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v35 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v86 = int32(0)
	goto L6
L11:
	;
	goto L12
L12:
	;
	v48 = v35<<(uint(int32(2))%32) + l0 + int32(4)
	v50 = v35 << (uint(int32(5)) % 32)
	v51 = v35 + int32(1)
	goto L14
L13:
	;
	if base.Ui32(v52) <= base.Ui32(int32(65535)) {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v52 != 0 {
		goto L13
	} else {
		goto L16
	}
L15:
	;
	v86 = int32(0)
	goto L6
L16:
	;
	v58 = v51 - int32(1)
	if int32(2) <= v58 {
		v48 = v48 - int32(4)
		v50 = v50 - int32(32)
		v51 = v58
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v86 = v50 - base.I32_clz(v52)
	goto L6
L19:
	;
	goto L20
L20:
	;
	if int32(0) <= v52 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v69 = v52
	v70 = v50
	goto L24
L22:
	;
	v80 = v50
	goto L23
L23:
	;
	v86 = v80
	goto L6
L24:
	;
	v72 = int32(1)
	v73 = v70 - v72
	v75 = v69 << (uint(v72) % 32)
	if int32(0) <= v75 {
		v69 = v75
		v70 = v73
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v80 = v73
	goto L23
L26:
	;
	goto L25
L27:
	;
	if v144 < v86 {
		v1858 = int32(-217)
		goto L1
	} else {
		goto L48
	}
L28:
	;
	v144 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if v93 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v144 = int32(0)
	goto L27
L32:
	;
	goto L33
L33:
	;
	v106 = v93<<(uint(int32(2))%32) + l5 + int32(4)
	v108 = v93 << (uint(int32(5)) % 32)
	v109 = v93 + int32(1)
	goto L35
L34:
	;
	if base.Ui32(v110) <= base.Ui32(int32(65535)) {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	if v110 != 0 {
		goto L34
	} else {
		goto L37
	}
L36:
	;
	v144 = int32(0)
	goto L27
L37:
	;
	v116 = v109 - int32(1)
	if int32(2) <= v116 {
		v106 = v106 - int32(4)
		v108 = v108 - int32(32)
		v109 = v116
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v144 = v108 - base.I32_clz(v110)
	goto L27
L40:
	;
	goto L41
L41:
	;
	if int32(0) <= v110 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v127 = v110
	v128 = v108
	goto L45
L43:
	;
	v138 = v108
	goto L44
L44:
	;
	v144 = v138
	goto L27
L45:
	;
	v130 = int32(1)
	v131 = v128 - v130
	v133 = v127 << (uint(v130) % 32)
	if int32(0) <= v133 {
		v127 = v133
		v128 = v131
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v138 = v131
	goto L44
L47:
	;
	goto L46
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = int64(0)
	v151 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if v1704 == int32(0) {
		goto L444
	} else {
		goto L445
	}
L50:
	;
	return int32(0)
L51:
	;
	if v151 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v1700 = int32(-125)
	goto L49
L53:
	;
	goto L54
L54:
	;
	base.MemoryFill(m, v151, int32(0), int32(6184))
	v161 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 6180, 1))) = uint8(v161)
	v166 = v151 + int32(2060)
	v168 = v151 + int32(4120)
	if v151 != 0 {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	if v151 != 0 {
		goto L422
	} else {
		goto L423
	}
L57:
	;
	goto L77
L58:
	;
	v172 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))) = uint16(v172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 4))) = v172
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 1))) = uint8(v172)
	v178 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 2, 2))) = uint16(v178)
	goto L60
L59:
	;
	goto L60
L60:
	;
	if v166 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v180 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 2))) = uint16(v180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 8, 4))) = v180
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 1))) = uint8(v180)
	v186 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 2, 2))) = uint16(v186)
	goto L63
L62:
	;
	goto L63
L63:
	;
	if v168 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v188 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 2))) = uint16(v188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 4))) = v188
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 1))) = uint8(v188)
	v194 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 2, 2))) = uint16(v194)
	goto L66
L65:
	;
	goto L66
L66:
	;
	goto L68
L68:
	;
	goto L69
L69:
	;
	goto L71
L71:
	;
	goto L72
L72:
	;
	goto L74
L74:
	;
	goto L75
L75:
	;
	goto L57
L77:
	;
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v151
	v223 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L50
	} else {
		goto L79
	}
L79:
	;
	if v223 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v1620 = int32(-125)
	goto L55
L81:
	;
	goto L82
L82:
	;
	base.MemoryFill(m, v223, int32(0), int32(6184))
	v231 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 6180, 1))) = uint8(v231)
	v234 = v223 + int32(2060)
	v236 = v223 + int32(4120)
	if v223 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L103
L84:
	;
	v240 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 2))) = uint16(v240)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 4))) = v240
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 1))) = uint8(v240)
	v246 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 2, 2))) = uint16(v246)
	goto L86
L85:
	;
	goto L86
L86:
	;
	if v234 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v248 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 2))) = uint16(v248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 8, 4))) = v248
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 1))) = uint8(v248)
	v254 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 2, 2))) = uint16(v254)
	goto L89
L88:
	;
	goto L89
L89:
	;
	if v236 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v256 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 2))) = uint16(v256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 8, 4))) = v256
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 1))) = uint8(v256)
	v262 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 2, 2))) = uint16(v262)
	goto L92
L91:
	;
	goto L92
L92:
	;
	goto L94
L94:
	;
	goto L95
L95:
	;
	goto L97
L97:
	;
	goto L98
L98:
	;
	goto L100
L100:
	;
	goto L101
L101:
	;
	goto L83
L103:
	;
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v223
	v295 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L50
	} else {
		goto L105
	}
L105:
	;
	if v295 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v1620 = int32(-125)
	goto L55
L107:
	;
	goto L108
L108:
	;
	base.MemoryFill(m, v295, int32(0), int32(6184))
	v303 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 6180, 1))) = uint8(v303)
	v306 = v295 + int32(2060)
	v308 = v295 + int32(4120)
	if v295 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	goto L129
L110:
	;
	v312 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 2))) = uint16(v312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 8, 4))) = v312
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 4, 1))) = uint8(v312)
	v318 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 2, 2))) = uint16(v318)
	goto L112
L111:
	;
	goto L112
L112:
	;
	if v306 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v320 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 2))) = uint16(v320)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 8, 4))) = v320
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 4, 1))) = uint8(v320)
	v326 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 2, 2))) = uint16(v326)
	goto L115
L114:
	;
	goto L115
L115:
	;
	if v308 != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v328 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 2))) = uint16(v328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 8, 4))) = v328
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 4, 1))) = uint8(v328)
	v334 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 2, 2))) = uint16(v334)
	goto L118
L117:
	;
	goto L118
L118:
	;
	goto L120
L120:
	;
	goto L121
L121:
	;
	goto L123
L123:
	;
	goto L124
L124:
	;
	goto L126
L126:
	;
	goto L127
L127:
	;
	goto L109
L129:
	;
	goto L130
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = v295
	v365 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L50
	} else {
		goto L131
	}
L131:
	;
	if v365 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v1620 = int32(-125)
	goto L55
L133:
	;
	goto L134
L134:
	;
	base.MemoryFill(m, v365, int32(0), int32(6184))
	v373 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 6180, 1))) = uint8(v373)
	v376 = v365 + int32(2060)
	v378 = v365 + int32(4120)
	if v365 != 0 {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	F_wolfSSL_Free(m, v365)
	mBase = m.M
	v1601 = m.ExcPending
	if v1601 != 0 {
		goto L50
	} else {
		goto L415
	}
L136:
	;
	goto L156
L137:
	;
	v382 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 2))) = uint16(v382)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 8, 4))) = v382
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 4, 1))) = uint8(v382)
	v388 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 2, 2))) = uint16(v388)
	goto L139
L138:
	;
	goto L139
L139:
	;
	if v376 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v390 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 2))) = uint16(v390)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 8, 4))) = v390
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 4, 1))) = uint8(v390)
	v396 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 2, 2))) = uint16(v396)
	goto L142
L141:
	;
	goto L142
L142:
	;
	if v378 != 0 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v398 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))) = uint16(v398)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4))) = v398
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 1))) = uint8(v398)
	v404 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 2, 2))) = uint16(v404)
	goto L145
L144:
	;
	goto L145
L145:
	;
	goto L147
L147:
	;
	goto L148
L148:
	;
	goto L150
L150:
	;
	goto L151
L151:
	;
	goto L153
L153:
	;
	goto L154
L154:
	;
	goto L136
L156:
	;
	goto L157
L157:
	;
	v438 = m.G0
	v439 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	v441 = v439 << (uint(int32(3)) % 32)
	v446 = v438 - (v441+int32(27))&int32(1048560)
	m.G0 = v446
	v449 = v441 + int32(12)
	if v449 != 0 {
		goto L161
	} else {
		goto L162
	}
L159:
	;
	if v365 != 0 {
		goto L394
	} else {
		goto L395
	}
L160:
	;
	if v488 != 0 {
		v1528 = v488
		goto L159
	} else {
		goto L176
	}
L161:
	;
	base.MemoryFill(m, v446, int32(0), v449)
	goto L163
L162:
	;
	goto L163
L163:
	;
	v452 = int32(1)
	v456 = F_sp_init_size(m, v446, v439<<(uint(v452)%32)|v452)
	mBase = m.M
	if v456 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v459 = F_sp_mont_norm(m, v446, l4)
	mBase = m.M
	if v459 != 0 {
		v486 = v459
		goto L167
	} else {
		goto L168
	}
L165:
	;
	v488 = v456
	goto L166
L166:
	;
	m.G0 = v438
	goto L160
L167:
	;
	F_sp_clear(m, v446)
	mBase = m.M
	v488 = v486
	goto L166
L168:
	;
	v461 = F_sp_cmp_d(m, v446, int32(1))
	mBase = m.M
	if v461 == int32(0) {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v464 = F_sp_copy(m, l1, v365)
	mBase = m.M
	if v464 != 0 {
		v486 = v464
		goto L167
	} else {
		goto L172
	}
L170:
	;
	goto L171
L171:
	;
	v475 = F_sp_mulmod(m, l1, v446, l4, v365)
	mBase = m.M
	if v475 != 0 {
		v486 = v475
		goto L167
	} else {
		goto L174
	}
L172:
	;
	v465 = int32(2060)
	v469 = F_sp_copy(m, l1+v465, v365+v465)
	mBase = m.M
	if v469 != 0 {
		v486 = v469
		goto L167
	} else {
		goto L173
	}
L173:
	;
	v470 = int32(4120)
	v474 = F_sp_copy(m, l1+v470, v365+v470)
	mBase = m.M
	v486 = v474
	goto L167
L174:
	;
	v476 = int32(2060)
	v480 = F_sp_mulmod(m, l1+v476, v446, l4, v365+v476)
	mBase = m.M
	if v480 != 0 {
		v486 = v480
		goto L167
	} else {
		goto L175
	}
L175:
	;
	v481 = int32(4120)
	v485 = F_sp_mulmod(m, l1+v481, v446, l4, v365+v481)
	mBase = m.M
	v486 = v485
	goto L167
L176:
	;
	v491 = v17 + int32(12)
	v493 = int32(-98)
	if l4 == int32(0) {
		v529 = v493
		goto L178
	} else {
		goto L179
	}
L177:
	;
	if v529 != 0 {
		v1528 = v529
		goto L159
	} else {
		goto L183
	}
L178:
	;
	goto L177
L179:
	;
	if v491 == int32(0) {
		v529 = v493
		goto L178
	} else {
		goto L180
	}
L180:
	;
	v498 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if v498 == int32(0) {
		v529 = v493
		goto L178
	} else {
		goto L181
	}
L181:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(8))), 0, 4)))
	if v503&int32(1) == int32(0) {
		v529 = v493
		goto L178
	} else {
		goto L182
	}
L182:
	;
	v508 = int32(2)
	v512 = v503*int32(3) ^ v508
	v513 = v512 * v503
	v516 = int32(1)
	v517 = v516 - v513
	v518 = v517 * v517
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 4))) = (v508 - v513) * v512 * (v518 | v516) * (v518*v518 ^ int32(-1))
	v529 = int32(0)
	goto L178
L183:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v533 = F_ecc_mulmod(m, l0, v365, l2, v17+int32(16), l4, v532, l6)
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L50
	} else {
		goto L184
	}
L184:
	;
	if v533 != 0 {
		v1528 = v533
		goto L159
	} else {
		goto L185
	}
L185:
	;
	v535 = m.G0
	v536 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	v537 = int32(3)
	v543 = v535 - (v536<<(uint(v537)%32)+int32(27))&int32(1048560)
	m.G0 = v543
	v545 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	v549 = v545<<(uint(v537)%32) + int32(12)
	if v549 != 0 {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	base.MemoryFill(m, v543, int32(0), v549)
	goto L188
L187:
	;
	goto L188
L188:
	;
	v552 = int32(1)
	v555 = v545<<(uint(v552)%32) | v552
	v557 = int32(-98)
	if v543 == int32(0) {
		v572 = v557
		goto L190
	} else {
		goto L191
	}
L189:
	;
	if v572 == int32(0) {
		goto L193
	} else {
		goto L194
	}
L190:
	;
	goto L189
L191:
	;
	if base.Ui32(int32(512)) < base.Ui32(v555-int32(1)) {
		v572 = v557
		goto L190
	} else {
		goto L192
	}
L192:
	;
	v564 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))) = uint16(v564)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 8, 4))) = v564
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 4, 1))) = uint8(v564)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 2, 2))) = uint16(v555)
	v572 = v564
	goto L190
L193:
	;
	v575 = int32(1)
	v581 = int32(-98)
	if l5 == int32(0) {
		v832 = v581
		goto L198
	} else {
		goto L199
	}
L194:
	;
	v1517 = v572
	goto L195
L195:
	;
	m.G0 = v535
	if l7 == int32(0) {
		v1528 = v1517
		goto L159
	} else {
		goto L390
	}
L196:
	;
	v1517 = v1515
	goto L195
L197:
	;
	if v844 != 0 {
		v1515 = v844
		goto L196
	} else {
		goto L252
	}
L198:
	;
	v844 = v832
	goto L197
L199:
	;
	if v543 == int32(0) {
		v832 = v581
		goto L198
	} else {
		goto L200
	}
L200:
	;
	v586 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 1))))
	switch v587 {
	case 0:
		goto L203
	case 1:
		goto L204
	default:
		goto L202
	}
L201:
	;
	v832 = int32(0)
	goto L198
L202:
	;
	if base.Ui32(v586&int32(65535)) <= base.Ui32(int32(1)) {
		goto L226
	} else {
		goto L227
	}
L203:
	;
	v689 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 2, 2))))
	if base.Ui32(v689) < base.Ui32(v586&int32(65535)) {
		v832 = v581
		goto L198
	} else {
		goto L224
	}
L204:
	;
	v588 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 2, 2))))
	if base.Ui32(v588) <= base.Ui32(v586&int32(65535)) {
		v832 = v581
		goto L198
	} else {
		goto L205
	}
L205:
	;
	v592 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 4, 1))) = uint8(v592)
	v594 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if v594 == int32(0) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 8, 4))) = v575
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))) = uint16(int32(1))
	v844 = int32(0)
	goto L197
L207:
	;
	goto L208
L208:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))) = uint16(v594)
	v604 = v575 + v602
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 8, 4))) = v604
	if base.Ui32(v602) <= base.Ui32(v604) {
		v657 = int32(0)
		goto L209
	} else {
		goto L210
	}
L209:
	;
	if l5 == v543 {
		goto L201
	} else {
		goto L219
	}
L210:
	;
	v608 = int32(1)
	v609 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if base.Ui32(v609) < base.Ui32(int32(2)) {
		v636 = v608
		v638 = v609
		goto L211
	} else {
		goto L212
	}
L211:
	;
	if v636 != v638 {
		v657 = v636
		goto L209
	} else {
		goto L217
	}
L212:
	;
	v614 = int32(12)
	v616 = v608
	goto L213
L213:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v614)), 0, 4)))
	v625 = v623 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614+v543)), 0, 4))) = v625
	v627 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if v625 != 0 {
		v636 = v616
		v638 = v627
		goto L211
	} else {
		goto L215
	}
L214:
	;
	v636 = v631
	v638 = v627
	goto L211
L215:
	;
	v631 = v616 + int32(1)
	if base.Ui32(v631) < base.Ui32(v627) {
		v614 = v614 + int32(4)
		v616 = v631
		goto L213
	} else {
		goto L216
	}
L216:
	;
	goto L214
L217:
	;
	v642 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 2, 2))))
	if base.Ui32(v642) <= base.Ui32(v636) {
		v832 = v581
		goto L198
	} else {
		goto L218
	}
L218:
	;
	v644 = int32(1)
	v645 = v594 + v644
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))) = uint16(v645)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+int32(8)+v636<<(uint(int32(2))%32))), 0, 4))) = v644
	v657 = v636
	goto L209
L219:
	;
	v664 = v657 + int32(1)
	v665 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if base.Ui32(v665) <= base.Ui32(v664) {
		goto L201
	} else {
		goto L220
	}
L220:
	;
	v672 = v664
	v675 = v657<<(uint(int32(2))%32) + int32(12)
	goto L221
L221:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v675)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+v675)), 0, 4))) = v681
	v686 = v672 + int32(1)
	v687 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if base.Ui32(v686) < base.Ui32(v687) {
		v672 = v686
		v675 = v675 + int32(4)
		goto L221
	} else {
		goto L223
	}
L222:
	;
	goto L201
L223:
	;
	goto L222
L224:
	;
	goto L202
L225:
	;
	v812 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 4, 1))) = uint8(v812)
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))) = uint16(v812)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 8, 4))) = v575 - v814
	goto L201
L226:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	if base.Ui32(v697) < base.Ui32(v575) {
		goto L225
	} else {
		goto L229
	}
L227:
	;
	goto L228
L228:
	;
	v699 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 4, 1))) = uint8(v699)
	v701 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))) = uint16(v701)
	if v701 == v699 {
		goto L230
	} else {
		goto L231
	}
L229:
	;
	goto L228
L230:
	;
	v705 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 8, 4))) = v705
	v844 = v705
	goto L197
L231:
	;
	goto L232
L232:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 8, 4))) = v708 - v575
	if base.Ui32(v575) <= base.Ui32(v708) {
		v751 = int32(1)
		goto L233
	} else {
		goto L234
	}
L233:
	;
	if l5 == v543 {
		goto L241
	} else {
		goto L242
	}
L234:
	;
	v713 = int32(2)
	v714 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if base.Ui32(v714) < base.Ui32(v713) {
		v751 = v713
		goto L233
	} else {
		goto L235
	}
L235:
	;
	v720 = int32(12)
	v722 = int32(1)
	goto L236
L236:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v720)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720+v543)), 0, 4))) = v729 - int32(1)
	if v729 != 0 {
		v740 = v722
		goto L238
	} else {
		goto L239
	}
L237:
	;
	v751 = v740 + int32(1)
	goto L233
L238:
	;
	goto L237
L239:
	;
	v736 = v722 + int32(1)
	v737 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if base.Ui32(v736) < base.Ui32(v737) {
		v720 = v720 + int32(4)
		v722 = v736
		goto L236
	} else {
		goto L240
	}
L240:
	;
	v740 = v736
	goto L238
L241:
	;
	v790 = v701<<(uint(int32(2))%32) + v543 + int32(4)
	v794 = v701
	goto L248
L242:
	;
	v753 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if base.Ui32(v753) <= base.Ui32(v751) {
		goto L241
	} else {
		goto L243
	}
L243:
	;
	v760 = v751<<(uint(int32(2))%32) + int32(8)
	v762 = v751
	goto L244
L244:
	;
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v760)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760+v543)), 0, 4))) = v769
	v774 = v762 + int32(1)
	v775 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if base.Ui32(v774) < base.Ui32(v775) {
		v760 = v760 + int32(4)
		v762 = v774
		goto L244
	} else {
		goto L246
	}
L245:
	;
	goto L241
L246:
	;
	goto L245
L247:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))) = uint16(v810)
	goto L201
L248:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 0, 4)))
	if v798 != 0 {
		v810 = v794
		goto L247
	} else {
		goto L250
	}
L249:
	;
	v810 = int32(0)
	goto L247
L250:
	;
	if base.B2i32(v794 < int32(2)) == int32(0) {
		v790 = v790 - int32(4)
		v794 = v794 - int32(1)
		goto L248
	} else {
		goto L251
	}
L251:
	;
	goto L249
L252:
	;
	if l0 == v543 {
		goto L254
	} else {
		goto L255
	}
L253:
	;
	v933 = int32(0)
	v934 = base.B2i32(v932 == v933)
	v943 = int32(-173)
	if v365 == v933 {
		v1123 = v943
		goto L280
	} else {
		goto L281
	}
L254:
	;
	v932 = int32(0)
	goto L253
L255:
	;
	goto L256
L256:
	;
	v852 = int32(-1)
	if l0 == int32(0) {
		v921 = v852
		goto L257
	} else {
		goto L258
	}
L257:
	;
	v932 = v921
	goto L253
L258:
	;
	if v543 == int32(0) {
		goto L259
	} else {
		goto L260
	}
L259:
	;
	v932 = int32(1)
	goto L253
L260:
	;
	goto L261
L261:
	;
	v858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v859 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 4, 1))))
	if base.Ui32(v859) < base.Ui32(v858) {
		v921 = v852
		goto L257
	} else {
		goto L262
	}
L262:
	;
	v861 = int32(1)
	if base.Ui32(v858) < base.Ui32(v859) {
		v921 = v861
		goto L257
	} else {
		goto L263
	}
L263:
	;
	v863 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v864 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))))
	if base.Ui32(v864) < base.Ui32(v863) {
		v909 = v861
		goto L264
	} else {
		goto L265
	}
L264:
	;
	if v858 == int32(1) {
		goto L276
	} else {
		goto L277
	}
L265:
	;
	if base.Ui32(v863) < base.Ui32(v864) {
		goto L266
	} else {
		goto L267
	}
L266:
	;
	v909 = int32(-1)
	goto L264
L267:
	;
	v867 = int32(0)
	if v863 == v867 {
		v909 = v867
		goto L264
	} else {
		goto L268
	}
L268:
	;
	v875 = v863<<(uint(int32(2))%32) + int32(4)
	v878 = l0 + v875
	v879 = v543 + v875
	v884 = v863 + int32(1)
	goto L269
L269:
	;
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 0, 4)))
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v879)), 0, 4)))
	if base.Ui32(v886) < base.Ui32(v885) {
		goto L271
	} else {
		goto L272
	}
L270:
	;
	v909 = v867
	goto L264
L271:
	;
	v909 = int32(1)
	goto L264
L272:
	;
	goto L273
L273:
	;
	if base.Ui32(v885) < base.Ui32(v886) {
		goto L266
	} else {
		goto L274
	}
L274:
	;
	v890 = int32(4)
	v895 = v884 - int32(1)
	if int32(2) <= v895 {
		v878 = v878 - v890
		v879 = v879 - v890
		v884 = v895
		goto L269
	} else {
		goto L275
	}
L275:
	;
	goto L270
L276:
	;
	v917 = int32(0) - v909
	goto L278
L277:
	;
	v917 = v909
	goto L278
L278:
	;
	v921 = v917
	goto L257
L279:
	;
	if v1123 != 0 {
		v1515 = v1123
		goto L196
	} else {
		goto L315
	}
L280:
	;
	goto L279
L281:
	;
	if l2 == int32(0) {
		v1123 = v943
		goto L280
	} else {
		goto L282
	}
L282:
	;
	v948 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 2))))
	v951 = F_sp_grow(m, l2, v948+int32(1))
	mBase = m.M
	if v951 != 0 {
		v1123 = v951
		goto L280
	} else {
		goto L283
	}
L283:
	;
	v952 = int32(0)
	v953 = v952 - v934
	v954 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 2))))
	if v954 == v952 {
		goto L285
	} else {
		goto L286
	}
L284:
	;
	v998 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(v991) < base.Ui32(v998) {
		goto L294
	} else {
		goto L295
	}
L285:
	;
	v990 = v933
	v991 = v933
	goto L284
L286:
	;
	goto L287
L287:
	;
	v957 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v960 = int32(8)
	v963 = v933
	goto L288
L288:
	;
	v970 = v960 + l2
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 4)))
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+v960)), 0, 4)))
	if base.Ui32(v963) < base.Ui32(v957) {
		goto L290
	} else {
		goto L291
	}
L289:
	;
	v990 = v985
	v991 = v984
	goto L284
L290:
	;
	v976 = v971
	goto L292
L291:
	;
	v976 = int32(0)
	goto L292
L292:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 4))) = v971 ^ (v973^v976)&v953
	v984 = v963 + int32(1)
	v985 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 2))))
	if base.Ui32(v984) < base.Ui32(v985) {
		v960 = v960 + int32(4)
		v963 = v984
		goto L288
	} else {
		goto L293
	}
L293:
	;
	goto L289
L294:
	;
	if (v998-v991)&int32(1) != 0 {
		goto L297
	} else {
		goto L298
	}
L295:
	;
	v1096 = v990
	goto L296
L296:
	;
	v1106 = (v1096^v998)&v953 ^ v998
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v1106)
	v1108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	v1109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 4, 1))))
	v1112 = (v1108^v1109)&v953 ^ v1108
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v1112)
	v1123 = v951
	goto L280
L297:
	;
	v1008 = l2 + int32(8) + v991<<(uint(int32(2))%32)
	v1009 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 2))))
	if base.Ui32(v991) < base.Ui32(v1009) {
		goto L300
	} else {
		goto L301
	}
L298:
	;
	v1026 = v991
	goto L299
L299:
	;
	if v998-int32(1) != v991 {
		goto L303
	} else {
		goto L304
	}
L300:
	;
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+int32(8)+v991<<(uint(int32(2))%32))), 0, 4)))
	v1017 = v1016
	goto L302
L301:
	;
	v1017 = int32(0)
	goto L302
L302:
	;
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1008)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1008)), 0, 4))) = (v1017^v1018)&v953 ^ v1018
	v1026 = v991 + int32(1)
	goto L299
L303:
	;
	v1033 = v1026 << (uint(int32(2)) % 32)
	v1035 = v1026
	goto L306
L304:
	;
	goto L305
L305:
	;
	v1092 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 2))))
	v1096 = v1092
	goto L296
L306:
	;
	v1043 = int32(0)
	v1045 = v1033 + l2
	v1047 = v1045 + int32(8)
	v1048 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 2))))
	if base.Ui32(v1035) < base.Ui32(v1048) {
		goto L308
	} else {
		goto L309
	}
L307:
	;
	goto L305
L308:
	;
	v1053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+v1033+int32(8))), 0, 4)))
	v1054 = v1053
	goto L310
L309:
	;
	v1054 = v1043
	goto L310
L310:
	;
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 4))) = (v1054^v1055)&v953 ^ v1055
	v1061 = v1045 + int32(12)
	v1064 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 2))))
	if base.Ui32(v1035+int32(1)) < base.Ui32(v1064) {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+v1033+int32(12))), 0, 4)))
	v1070 = v1069
	goto L313
L312:
	;
	v1070 = v1043
	goto L313
L313:
	;
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 0, 4))) = (v1070^v1071)&v953 ^ v1071
	v1079 = v1035 + int32(2)
	if v1079 != v998 {
		v1033 = v1033 + int32(8)
		v1035 = v1079
		goto L306
	} else {
		goto L314
	}
L314:
	;
	goto L307
L315:
	;
	v1127 = F_sp_sub(m, l4, v365+int32(2060), v543)
	mBase = m.M
	if v1127 != 0 {
		v1515 = v1127
		goto L196
	} else {
		goto L316
	}
L316:
	;
	v1129 = l2 + int32(2060)
	v1130 = int32(0)
	v1138 = int32(-173)
	if v543 == v1130 {
		v1318 = v1138
		goto L318
	} else {
		goto L319
	}
L317:
	;
	if v1318 != 0 {
		v1515 = v1318
		goto L196
	} else {
		goto L353
	}
L318:
	;
	goto L317
L319:
	;
	if v1129 == int32(0) {
		v1318 = v1138
		goto L318
	} else {
		goto L320
	}
L320:
	;
	v1143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))))
	v1146 = F_sp_grow(m, v1129, v1143+int32(1))
	mBase = m.M
	if v1146 != 0 {
		v1318 = v1146
		goto L318
	} else {
		goto L321
	}
L321:
	;
	v1147 = int32(0)
	v1148 = v1147 - v934
	v1149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))))
	if v1149 == v1147 {
		goto L323
	} else {
		goto L324
	}
L322:
	;
	v1193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 0, 2))))
	if base.Ui32(v1186) < base.Ui32(v1193) {
		goto L332
	} else {
		goto L333
	}
L323:
	;
	v1185 = v1130
	v1186 = v1130
	goto L322
L324:
	;
	goto L325
L325:
	;
	v1152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 0, 2))))
	v1155 = int32(8)
	v1158 = v1130
	goto L326
L326:
	;
	v1165 = v1155 + v1129
	v1166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1165)), 0, 4)))
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+v1155)), 0, 4)))
	if base.Ui32(v1158) < base.Ui32(v1152) {
		goto L328
	} else {
		goto L329
	}
L327:
	;
	v1185 = v1180
	v1186 = v1179
	goto L322
L328:
	;
	v1171 = v1166
	goto L330
L329:
	;
	v1171 = int32(0)
	goto L330
L330:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1165)), 0, 4))) = v1166 ^ (v1168^v1171)&v1148
	v1179 = v1158 + int32(1)
	v1180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))))
	if base.Ui32(v1179) < base.Ui32(v1180) {
		v1155 = v1155 + int32(4)
		v1158 = v1179
		goto L326
	} else {
		goto L331
	}
L331:
	;
	goto L327
L332:
	;
	if (v1193-v1186)&int32(1) != 0 {
		goto L335
	} else {
		goto L336
	}
L333:
	;
	v1291 = v1185
	goto L334
L334:
	;
	v1301 = (v1291^v1193)&v1148 ^ v1193
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 0, 2))) = uint16(v1301)
	v1303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 4, 1))))
	v1304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 4, 1))))
	v1307 = (v1303^v1304)&v1148 ^ v1303
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 4, 1))) = uint8(v1307)
	v1318 = v1146
	goto L318
L335:
	;
	v1203 = l2 + int32(2068) + v1186<<(uint(int32(2))%32)
	v1204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))))
	if base.Ui32(v1186) < base.Ui32(v1204) {
		goto L338
	} else {
		goto L339
	}
L336:
	;
	v1221 = v1186
	goto L337
L337:
	;
	if v1193-int32(1) != v1186 {
		goto L341
	} else {
		goto L342
	}
L338:
	;
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+int32(8)+v1186<<(uint(int32(2))%32))), 0, 4)))
	v1212 = v1211
	goto L340
L339:
	;
	v1212 = int32(0)
	goto L340
L340:
	;
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203)), 0, 4))) = (v1212^v1213)&v1148 ^ v1213
	v1221 = v1186 + int32(1)
	goto L337
L341:
	;
	v1228 = v1221 << (uint(int32(2)) % 32)
	v1230 = v1221
	goto L344
L342:
	;
	goto L343
L343:
	;
	v1287 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))))
	v1291 = v1287
	goto L334
L344:
	;
	v1238 = int32(0)
	v1240 = v1228 + v1129
	v1242 = v1240 + int32(8)
	v1243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))))
	if base.Ui32(v1230) < base.Ui32(v1243) {
		goto L346
	} else {
		goto L347
	}
L345:
	;
	goto L343
L346:
	;
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+v1228+int32(8))), 0, 4)))
	v1249 = v1248
	goto L348
L347:
	;
	v1249 = v1238
	goto L348
L348:
	;
	v1250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242)), 0, 4))) = (v1249^v1250)&v1148 ^ v1250
	v1256 = v1240 + int32(12)
	v1259 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 2))))
	if base.Ui32(v1230+int32(1)) < base.Ui32(v1259) {
		goto L349
	} else {
		goto L350
	}
L349:
	;
	v1264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+v1228+int32(12))), 0, 4)))
	v1265 = v1264
	goto L351
L350:
	;
	v1265 = v1238
	goto L351
L351:
	;
	v1266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 0, 4))) = (v1265^v1266)&v1148 ^ v1266
	v1274 = v1230 + int32(2)
	if v1274 != v1193 {
		v1228 = v1228 + int32(8)
		v1230 = v1274
		goto L344
	} else {
		goto L352
	}
L352:
	;
	goto L345
L353:
	;
	v1320 = int32(4120)
	v1321 = v365 + v1320
	v1323 = l2 + v1320
	v1324 = int32(0)
	v1332 = int32(-173)
	if v1321 == v1324 {
		v1512 = v1332
		goto L355
	} else {
		goto L356
	}
L354:
	;
	v1515 = v1512
	goto L196
L355:
	;
	goto L354
L356:
	;
	if v1323 == int32(0) {
		v1512 = v1332
		goto L355
	} else {
		goto L357
	}
L357:
	;
	v1337 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321)), 0, 2))))
	v1340 = F_sp_grow(m, v1323, v1337+int32(1))
	mBase = m.M
	if v1340 != 0 {
		v1512 = v1340
		goto L355
	} else {
		goto L358
	}
L358:
	;
	v1341 = int32(0)
	v1342 = v1341 - v934
	v1343 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321)), 0, 2))))
	if v1343 == v1341 {
		goto L360
	} else {
		goto L361
	}
L359:
	;
	v1387 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 0, 2))))
	if base.Ui32(v1380) < base.Ui32(v1387) {
		goto L369
	} else {
		goto L370
	}
L360:
	;
	v1379 = v1324
	v1380 = v1324
	goto L359
L361:
	;
	goto L362
L362:
	;
	v1346 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 0, 2))))
	v1349 = int32(8)
	v1352 = v1324
	goto L363
L363:
	;
	v1359 = v1349 + v1323
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1359)), 0, 4)))
	v1362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321+v1349)), 0, 4)))
	if base.Ui32(v1352) < base.Ui32(v1346) {
		goto L365
	} else {
		goto L366
	}
L364:
	;
	v1379 = v1374
	v1380 = v1373
	goto L359
L365:
	;
	v1365 = v1360
	goto L367
L366:
	;
	v1365 = int32(0)
	goto L367
L367:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1359)), 0, 4))) = v1360 ^ (v1362^v1365)&v1342
	v1373 = v1352 + int32(1)
	v1374 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321)), 0, 2))))
	if base.Ui32(v1373) < base.Ui32(v1374) {
		v1349 = v1349 + int32(4)
		v1352 = v1373
		goto L363
	} else {
		goto L368
	}
L368:
	;
	goto L364
L369:
	;
	if (v1387-v1380)&int32(1) != 0 {
		goto L372
	} else {
		goto L373
	}
L370:
	;
	v1485 = v1379
	goto L371
L371:
	;
	v1495 = (v1485^v1387)&v1342 ^ v1387
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 0, 2))) = uint16(v1495)
	v1497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 4, 1))))
	v1498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321)), 4, 1))))
	v1501 = (v1497^v1498)&v1342 ^ v1497
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 4, 1))) = uint8(v1501)
	v1512 = v1340
	goto L355
L372:
	;
	v1397 = l2 + int32(4128) + v1380<<(uint(int32(2))%32)
	v1398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321)), 0, 2))))
	if base.Ui32(v1380) < base.Ui32(v1398) {
		goto L375
	} else {
		goto L376
	}
L373:
	;
	v1415 = v1380
	goto L374
L374:
	;
	if v1387-int32(1) != v1380 {
		goto L378
	} else {
		goto L379
	}
L375:
	;
	v1405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+int32(4128)+v1380<<(uint(int32(2))%32))), 0, 4)))
	v1406 = v1405
	goto L377
L376:
	;
	v1406 = int32(0)
	goto L377
L377:
	;
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 0, 4))) = (v1406^v1407)&v1342 ^ v1407
	v1415 = v1380 + int32(1)
	goto L374
L378:
	;
	v1422 = v1415 << (uint(int32(2)) % 32)
	v1424 = v1415
	goto L381
L379:
	;
	goto L380
L380:
	;
	v1481 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321)), 0, 2))))
	v1485 = v1481
	goto L371
L381:
	;
	v1432 = int32(0)
	v1434 = v1422 + v1323
	v1436 = v1434 + int32(8)
	v1437 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321)), 0, 2))))
	if base.Ui32(v1424) < base.Ui32(v1437) {
		goto L383
	} else {
		goto L384
	}
L382:
	;
	goto L380
L383:
	;
	v1442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321+v1422+int32(8))), 0, 4)))
	v1443 = v1442
	goto L385
L384:
	;
	v1443 = v1432
	goto L385
L385:
	;
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1436)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1436)), 0, 4))) = (v1443^v1444)&v1342 ^ v1444
	v1450 = v1434 + int32(12)
	v1453 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321)), 0, 2))))
	if base.Ui32(v1424+int32(1)) < base.Ui32(v1453) {
		goto L386
	} else {
		goto L387
	}
L386:
	;
	v1458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321+v1422+int32(12))), 0, 4)))
	v1459 = v1458
	goto L388
L387:
	;
	v1459 = v1432
	goto L388
L388:
	;
	v1460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 0, 4))) = (v1459^v1460)&v1342 ^ v1460
	v1468 = v1424 + int32(2)
	if v1468 != v1387 {
		v1422 = v1422 + int32(8)
		v1424 = v1468
		goto L381
	} else {
		goto L389
	}
L389:
	;
	goto L382
L390:
	;
	if v1517 != 0 {
		v1528 = v1517
		goto L159
	} else {
		goto L391
	}
L391:
	;
	v1521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v1523 = F_ecc_map_ex(m, l2, l4, v1521, int32(0))
	mBase = m.M
	v1524 = m.ExcPending
	if v1524 != 0 {
		goto L50
	} else {
		goto L392
	}
L392:
	;
	v1528 = v1523
	goto L159
L393:
	;
	if v376 != 0 {
		goto L401
	} else {
		goto L402
	}
L394:
	;
	v1531 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 2))))
	if v1531 == int32(0) {
		goto L397
	} else {
		goto L398
	}
L395:
	;
	goto L396
L396:
	;
	goto L393
L397:
	;
	v1543 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 2))) = uint16(v1543)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 8, 4))) = v1543
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 4, 1))) = uint8(v1543)
	goto L396
L398:
	;
	v1535 = v1531 << (uint(int32(2)) % 32)
	if v1535 == int32(0) {
		goto L397
	} else {
		goto L399
	}
L399:
	;
	base.MemoryFill(m, v365+int32(8), int32(0), v1535)
	goto L397
L400:
	;
	if v378 != 0 {
		goto L408
	} else {
		goto L409
	}
L401:
	;
	v1551 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 2))))
	if v1551 == int32(0) {
		goto L404
	} else {
		goto L405
	}
L402:
	;
	goto L403
L403:
	;
	goto L400
L404:
	;
	v1563 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 2))) = uint16(v1563)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 8, 4))) = v1563
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 4, 1))) = uint8(v1563)
	goto L403
L405:
	;
	v1555 = v1551 << (uint(int32(2)) % 32)
	if v1555 == int32(0) {
		goto L404
	} else {
		goto L406
	}
L406:
	;
	base.MemoryFill(m, v365+int32(2068), int32(0), v1555)
	goto L404
L407:
	;
	v1590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 6180, 1))))
	if v1590&int32(1) == int32(0) {
		v1620 = v1528
		goto L55
	} else {
		goto L414
	}
L408:
	;
	v1571 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
	if v1571 == int32(0) {
		goto L411
	} else {
		goto L412
	}
L409:
	;
	goto L410
L410:
	;
	goto L407
L411:
	;
	v1583 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))) = uint16(v1583)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4))) = v1583
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 1))) = uint8(v1583)
	goto L410
L412:
	;
	v1575 = v1571 << (uint(int32(2)) % 32)
	if v1575 == int32(0) {
		goto L411
	} else {
		goto L413
	}
L413:
	;
	base.MemoryFill(m, v365+int32(4128), int32(0), v1575)
	goto L411
L414:
	;
	goto L135
L415:
	;
	v1620 = v1528
	goto L55
L421:
	;
	v1645 = v151 + int32(2060)
	if v1645 != 0 {
		goto L429
	} else {
		goto L430
	}
L422:
	;
	v1625 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))))
	if v1625 == int32(0) {
		goto L425
	} else {
		goto L426
	}
L423:
	;
	goto L424
L424:
	;
	goto L421
L425:
	;
	v1637 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))) = uint16(v1637)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 4))) = v1637
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 1))) = uint8(v1637)
	goto L424
L426:
	;
	v1629 = v1625 << (uint(int32(2)) % 32)
	if v1629 == int32(0) {
		goto L425
	} else {
		goto L427
	}
L427:
	;
	base.MemoryFill(m, v151+int32(8), int32(0), v1629)
	goto L425
L428:
	;
	v1667 = v151 + int32(4120)
	if v1667 != 0 {
		goto L436
	} else {
		goto L437
	}
L429:
	;
	v1647 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1645)), 0, 2))))
	if v1647 == int32(0) {
		goto L432
	} else {
		goto L433
	}
L430:
	;
	goto L431
L431:
	;
	goto L428
L432:
	;
	v1659 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1645)), 0, 2))) = uint16(v1659)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1645)), 8, 4))) = v1659
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1645)), 4, 1))) = uint8(v1659)
	goto L431
L433:
	;
	v1651 = v1647 << (uint(int32(2)) % 32)
	if v1651 == int32(0) {
		goto L432
	} else {
		goto L434
	}
L434:
	;
	base.MemoryFill(m, v151+int32(2068), int32(0), v1651)
	goto L432
L435:
	;
	v1688 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 6180, 1))))
	if v1688&int32(1) == int32(0) {
		v1700 = v1620
		goto L49
	} else {
		goto L442
	}
L436:
	;
	v1669 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 0, 2))))
	if v1669 == int32(0) {
		goto L439
	} else {
		goto L440
	}
L437:
	;
	goto L438
L438:
	;
	goto L435
L439:
	;
	v1681 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 0, 2))) = uint16(v1681)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 8, 4))) = v1681
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 4, 1))) = uint8(v1681)
	goto L438
L440:
	;
	v1673 = v1669 << (uint(int32(2)) % 32)
	if v1673 == int32(0) {
		goto L439
	} else {
		goto L441
	}
L441:
	;
	base.MemoryFill(m, v151+int32(4128), int32(0), v1673)
	goto L439
L442:
	;
	F_wolfSSL_Free(m, v151)
	mBase = m.M
	v1694 = m.ExcPending
	if v1694 != 0 {
		goto L50
	} else {
		goto L443
	}
L443:
	;
	v1700 = v1620
	goto L49
L444:
	;
	v1778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
	if v1778 == int32(0) {
		v1858 = v1700
		goto L1
	} else {
		goto L469
	}
L445:
	;
	if v1704 != 0 {
		goto L447
	} else {
		goto L448
	}
L446:
	;
	v1728 = v1704 + int32(2060)
	if v1728 != 0 {
		goto L454
	} else {
		goto L455
	}
L447:
	;
	v1708 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 0, 2))))
	if v1708 == int32(0) {
		goto L450
	} else {
		goto L451
	}
L448:
	;
	goto L449
L449:
	;
	goto L446
L450:
	;
	v1720 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 0, 2))) = uint16(v1720)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 8, 4))) = v1720
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 4, 1))) = uint8(v1720)
	goto L449
L451:
	;
	v1712 = v1708 << (uint(int32(2)) % 32)
	if v1712 == int32(0) {
		goto L450
	} else {
		goto L452
	}
L452:
	;
	base.MemoryFill(m, v1704+int32(8), int32(0), v1712)
	goto L450
L453:
	;
	v1750 = v1704 + int32(4120)
	if v1750 != 0 {
		goto L461
	} else {
		goto L462
	}
L454:
	;
	v1730 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1728)), 0, 2))))
	if v1730 == int32(0) {
		goto L457
	} else {
		goto L458
	}
L455:
	;
	goto L456
L456:
	;
	goto L453
L457:
	;
	v1742 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1728)), 0, 2))) = uint16(v1742)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1728)), 8, 4))) = v1742
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1728)), 4, 1))) = uint8(v1742)
	goto L456
L458:
	;
	v1734 = v1730 << (uint(int32(2)) % 32)
	if v1734 == int32(0) {
		goto L457
	} else {
		goto L459
	}
L459:
	;
	base.MemoryFill(m, v1704+int32(2068), int32(0), v1734)
	goto L457
L460:
	;
	v1771 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 6180, 1))))
	if v1771&int32(1) == int32(0) {
		goto L444
	} else {
		goto L467
	}
L461:
	;
	v1752 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 2))))
	if v1752 == int32(0) {
		goto L464
	} else {
		goto L465
	}
L462:
	;
	goto L463
L463:
	;
	goto L460
L464:
	;
	v1764 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 2))) = uint16(v1764)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 8, 4))) = v1764
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 4, 1))) = uint8(v1764)
	goto L463
L465:
	;
	v1756 = v1752 << (uint(int32(2)) % 32)
	if v1756 == int32(0) {
		goto L464
	} else {
		goto L466
	}
L466:
	;
	base.MemoryFill(m, v1704+int32(4128), int32(0), v1756)
	goto L464
L467:
	;
	F_wolfSSL_Free(m, v1704)
	mBase = m.M
	v1777 = m.ExcPending
	if v1777 != 0 {
		goto L50
	} else {
		goto L468
	}
L468:
	;
	goto L444
L469:
	;
	if v1778 != 0 {
		goto L471
	} else {
		goto L472
	}
L470:
	;
	v1802 = v1778 + int32(2060)
	if v1802 != 0 {
		goto L478
	} else {
		goto L479
	}
L471:
	;
	v1782 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1778)), 0, 2))))
	if v1782 == int32(0) {
		goto L474
	} else {
		goto L475
	}
L472:
	;
	goto L473
L473:
	;
	goto L470
L474:
	;
	v1794 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1778)), 0, 2))) = uint16(v1794)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1778)), 8, 4))) = v1794
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1778)), 4, 1))) = uint8(v1794)
	goto L473
L475:
	;
	v1786 = v1782 << (uint(int32(2)) % 32)
	if v1786 == int32(0) {
		goto L474
	} else {
		goto L476
	}
L476:
	;
	base.MemoryFill(m, v1778+int32(8), int32(0), v1786)
	goto L474
L477:
	;
	v1824 = v1778 + int32(4120)
	if v1824 != 0 {
		goto L485
	} else {
		goto L486
	}
L478:
	;
	v1804 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1802)), 0, 2))))
	if v1804 == int32(0) {
		goto L481
	} else {
		goto L482
	}
L479:
	;
	goto L480
L480:
	;
	goto L477
L481:
	;
	v1816 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1802)), 0, 2))) = uint16(v1816)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1802)), 8, 4))) = v1816
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1802)), 4, 1))) = uint8(v1816)
	goto L480
L482:
	;
	v1808 = v1804 << (uint(int32(2)) % 32)
	if v1808 == int32(0) {
		goto L481
	} else {
		goto L483
	}
L483:
	;
	base.MemoryFill(m, v1778+int32(2068), int32(0), v1808)
	goto L481
L484:
	;
	v1845 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1778)), 6180, 1))))
	if v1845&int32(1) == int32(0) {
		v1858 = v1700
		goto L1
	} else {
		goto L491
	}
L485:
	;
	v1826 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1824)), 0, 2))))
	if v1826 == int32(0) {
		goto L488
	} else {
		goto L489
	}
L486:
	;
	goto L487
L487:
	;
	goto L484
L488:
	;
	v1838 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1824)), 0, 2))) = uint16(v1838)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1824)), 8, 4))) = v1838
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1824)), 4, 1))) = uint8(v1838)
	goto L487
L489:
	;
	v1830 = v1826 << (uint(int32(2)) % 32)
	if v1830 == int32(0) {
		goto L488
	} else {
		goto L490
	}
L490:
	;
	base.MemoryFill(m, v1778+int32(4128), int32(0), v1830)
	goto L488
L491:
	;
	F_wolfSSL_Free(m, v1778)
	mBase = m.M
	v1851 = m.ExcPending
	if v1851 != 0 {
		goto L50
	} else {
		goto L492
	}
L492:
	;
	v1858 = v1700
	goto L1
}
func F_wc_ecc_new_point(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	v3 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 == int32(0) {
			return int32(0)
		} else {
			base.MemoryFill(m, v3, int32(0), int32(6184))
			v14 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 6180, 1))) = uint8(v14)
			v17 = v3 + int32(2060)
			v19 = v3 + int32(4120)
			if v3 != 0 {
				v23 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 2))) = uint16(v23)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 8, 4))) = v23
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))) = uint8(v23)
				v29 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 2, 2))) = uint16(v29)
			} else {
			}
			if v17 != 0 {
				v31 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v31
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))) = uint8(v31)
				v37 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 2))) = uint16(v37)
			} else {
			}
			if v19 != 0 {
				v39 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))) = uint16(v39)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v39
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 1))) = uint8(v39)
				v45 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2, 2))) = uint16(v45)
			} else {
			}
			return v3
		}
	}
}
func F_wc_ecc_set_rng(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8268, 4))) = l1
		return int32(0)
	}
}
func F_wc_ecc_shared_secret_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	v7 = int32(-173)
	if l0 == int32(0) {
		v49 = v7
		return v49
	} else {
		if l1 == int32(0) {
			v49 = v7
			return v49
		} else {
			if l2 == int32(0) {
				v49 = v7
				return v49
			} else {
				if l3 == int32(0) {
					v49 = v7
					return v49
				} else {
					v16 = int32(-170)
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v17&int32(-2) != int32(2) {
						v49 = v16
						return v49
					} else {
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if base.Ui32(v22-int32(5)) < base.Ui32(int32(-6)) {
							v49 = v16
							return v49
						} else {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if v27 == int32(0) {
								v49 = v16
								return v49
							} else {
								v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								switch v31 {
								case 0, 1:
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(1)
									v34 = F_wc_ecc_shared_secret_gen_sync(m, l0, l1, l2, l3)
									mBase = m.M
									v37 = m.ExcPending
									if v37 != 0 {
										return int32(0)
									} else {
										if v34 < int32(0) {
											v42 = int32(-108)
											if v34 == v42 {
												v49 = v42
											} else {
												v46 = v34
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
												v49 = v46
											}
										} else {
											v46 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
											v49 = v46
										}
										return v49
									}
								case 2:
									v46 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
									v49 = v46
									return v49
								default:
									v46 = int32(-192)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
									v49 = v46
									return v49
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wc_ecc_sig_to_rs(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	v8 = int32(-170)
	if l0 == int32(0) {
		v50 = v8
	} else {
		if l2 == int32(0) {
			v50 = v8
		} else {
			if l3 == int32(0) {
				v50 = v8
			} else {
				if l4 == int32(0) {
					v50 = v8
				} else {
					if l5 == int32(0) {
						v50 = v8
					} else {
						v19 = int32(0)
						v20 = m.G0
						v21 = int32(112)
						v22 = v20 - v21
						m.G0 = v22
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v19
						v27 = v22 + int32(16)
						base.MemoryFill(m, v27, v19, int32(84))
						v31 = int32(5)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 1))) = uint8(v31)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 4))) = l2
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 1))) = uint8(v31)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4))) = l5
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4))) = l4
						v46 = F_GetASN_Items(m, int32(15940024), v27, int32(3), int32(1), l0, v22+int32(12), l1)
						mBase = m.M
						m.G0 = v22 + v21
						v50 = v46
					}
				}
			}
		}
	}
	return v50
}
