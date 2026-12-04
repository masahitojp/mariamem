package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SendTls13Finished(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152, v152__h uint64
	_, _ = v152, v152__h
	var v162 int32
	_ = v162
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v196 int32
	_ = v196
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v236 int32
	_ = v236
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253, v253__h uint64
	_, _ = v253, v253__h
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v297 int32
	_ = v297
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v337 int32
	_ = v337
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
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
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v440, v440__h uint64
	_, _ = v440, v440__h
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481, v481__h uint64
	_, _ = v481, v481__h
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
	var v501 int32
	_ = v501
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v557 int32
	_ = v557
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v572 int32
	_ = v572
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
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
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v12)
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v16 = F_CheckAvailableSize(m, l0, int32(178))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 - int32(-64)
	return v608
L2:
	;
	return int32(0)
L3:
	;
	if v16 != 0 {
		v608 = v16
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v24 = v20 + (v21 + v22)
	goto L5
L5:
	;
	v29 = int32(0)
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(0x14, 0x0, int32(3), v14)
	base.Simd_p_v128_store32_lane(m, v24, int32(5), v29, __sv1, __sv1__h)
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v31 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v348 = v24 + int32(9)
	v354 = m.G0
	v356 = v354 - int32(560)
	m.G0 = v356
	v358 = int32(-173)
	if l0 == int32(0) {
		v398 = v358
		goto L119
	} else {
		goto L120
	}
L7:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v34 - int32(4) {
	case 0:
		v40 = int32(32)
		v41 = int32(6)
		goto L10
	case 1:
		goto L11
	default:
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v135&int32(768) == int32(256) {
		goto L45
	} else {
		goto L46
	}
L10:
	;
	v42, v42__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v10, int32(48), v42, v42__h)
	base.Simd_p_v128_store(m, v10, int32(32), v42, v42__h)
	base.Simd_p_v128_store(m, v10, int32(16), v42, v42__h)
	v52 = int32(0)
	base.Simd_p_v128_store(m, v10, v52, v42, v42__h)
	v55 = l0 + int32(516)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v72 = m.G0
	v74 = v72 - int32(112)
	m.G0 = v74
	v77 = int32(14)
	goto L14
L11:
	;
	v40 = int32(48)
	v41 = int32(7)
	goto L10
L12:
	;
	v608 = int32(-232)
	goto L1
L13:
	;
	if v107 == int32(0) {
		v346 = v55
		goto L6
	} else {
		goto L44
	}
L14:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 1))) = uint8(v77)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1, 1))) = uint8(v40)
	v86 = int32(base.Ui32(v40) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v86)
	goto L17
L16:
	;
	m.G0 = v74 + int32(112)
	goto L13
L17:
	;
	goto L20
L19:
	;
	goto L23
L20:
	;
	base.MemoryCopy(m, v74|int32(3), int32(15930920), int32(6))
	goto L22
L22:
	;
	goto L19
L23:
	;
	goto L26
L25:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(17)+v74)), 0, 1))) = uint8(v52)
	goto L30
L26:
	;
	base.MemoryCopy(m, int32(9)+v74, int32(15931090), int32(8))
	goto L28
L28:
	;
	goto L25
L30:
	;
	goto L31
L31:
	;
	v107 = F_wc_HKDF_Expand_ex(m, v41, l0+int32(24), v40, v74, int32(18), v55, v40, v65, v68)
	mBase = m.M
	v108 = base.AtomicFence(m)
	goto L35
L35:
	;
	v112 = int32(16)
	goto L38
L37:
	;
	goto L42
L38:
	;
	base.MemoryFill(m, v74, int32(0), v112)
	goto L40
L40:
	;
	goto L37
L41:
	;
	v126 = base.AtomicFence(m)
	goto L16
L42:
	;
	goto L43
L43:
	;
	base.MemoryFill(m, v112+v74, int32(0), int32(2))
	goto L41
L44:
	;
	v608 = v107
	goto L1
L45:
	;
	v346 = l0 + int32(516)
	goto L6
L46:
	;
	goto L47
L47:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v144 - int32(4) {
	case 0:
		v150 = int32(32)
		v151 = int32(6)
		goto L48
	case 1:
		goto L49
	default:
		goto L50
	}
L48:
	;
	v152, v152__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v10, int32(48), v152, v152__h)
	base.Simd_p_v128_store(m, v10, int32(32), v152, v152__h)
	base.Simd_p_v128_store(m, v10, int32(16), v152, v152__h)
	v162 = int32(0)
	base.Simd_p_v128_store(m, v10, v162, v152, v152__h)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v182 = m.G0
	v184 = v182 - int32(112)
	m.G0 = v184
	v187 = int32(14)
	goto L52
L49:
	;
	v150 = int32(48)
	v151 = int32(7)
	goto L48
L50:
	;
	v608 = int32(-232)
	goto L1
L51:
	;
	if v217 != 0 {
		v608 = v217
		goto L1
	} else {
		goto L82
	}
L52:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 2, 1))) = uint8(v187)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 1, 1))) = uint8(v150)
	v196 = int32(base.Ui32(v150) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))) = uint8(v196)
	goto L55
L54:
	;
	m.G0 = v184 + int32(112)
	goto L51
L55:
	;
	goto L58
L57:
	;
	goto L61
L58:
	;
	base.MemoryCopy(m, v184|int32(3), int32(15930920), int32(6))
	goto L60
L60:
	;
	goto L57
L61:
	;
	goto L64
L63:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(17)+v184)), 0, 1))) = uint8(v162)
	goto L68
L64:
	;
	base.MemoryCopy(m, int32(9)+v184, int32(15931090), int32(8))
	goto L66
L66:
	;
	goto L63
L68:
	;
	goto L69
L69:
	;
	v217 = F_wc_HKDF_Expand_ex(m, v151, l0+int32(24), v150, v184, int32(18), l0+int32(516), v150, v175, v178)
	mBase = m.M
	v218 = base.AtomicFence(m)
	goto L73
L73:
	;
	v222 = int32(16)
	goto L76
L75:
	;
	goto L80
L76:
	;
	base.MemoryFill(m, v184, int32(0), v222)
	goto L78
L78:
	;
	goto L75
L79:
	;
	v236 = base.AtomicFence(m)
	goto L54
L80:
	;
	goto L81
L81:
	;
	base.MemoryFill(m, v222+v184, int32(0), int32(2))
	goto L79
L82:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v245 - int32(4) {
	case 0:
		v251 = int32(32)
		v252 = int32(6)
		goto L83
	case 1:
		goto L84
	default:
		goto L85
	}
L83:
	;
	v253, v253__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v10, int32(48), v253, v253__h)
	base.Simd_p_v128_store(m, v10, int32(32), v253, v253__h)
	base.Simd_p_v128_store(m, v10, int32(16), v253, v253__h)
	v263 = int32(0)
	base.Simd_p_v128_store(m, v10, v263, v253, v253__h)
	v266 = l0 + int32(580)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v283 = m.G0
	v285 = v283 - int32(112)
	m.G0 = v285
	v288 = int32(14)
	goto L87
L84:
	;
	v251 = int32(48)
	v252 = int32(7)
	goto L83
L85:
	;
	v608 = int32(-232)
	goto L1
L86:
	;
	if v318 != 0 {
		v608 = v318
		goto L1
	} else {
		goto L117
	}
L87:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 2, 1))) = uint8(v288)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 1, 1))) = uint8(v251)
	v297 = int32(base.Ui32(v251) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))) = uint8(v297)
	goto L90
L89:
	;
	m.G0 = v285 + int32(112)
	goto L86
L90:
	;
	goto L93
L92:
	;
	goto L96
L93:
	;
	base.MemoryCopy(m, v285|int32(3), int32(15930920), int32(6))
	goto L95
L95:
	;
	goto L92
L96:
	;
	goto L99
L98:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(17)+v285)), 0, 1))) = uint8(v263)
	goto L103
L99:
	;
	base.MemoryCopy(m, int32(9)+v285, int32(15931090), int32(8))
	goto L101
L101:
	;
	goto L98
L103:
	;
	goto L104
L104:
	;
	v318 = F_wc_HKDF_Expand_ex(m, v252, l0+int32(72), v251, v285, int32(18), v266, v251, v276, v279)
	mBase = m.M
	v319 = base.AtomicFence(m)
	goto L108
L108:
	;
	v323 = int32(16)
	goto L111
L110:
	;
	goto L115
L111:
	;
	base.MemoryFill(m, v285, int32(0), v323)
	goto L113
L113:
	;
	goto L110
L114:
	;
	v337 = base.AtomicFence(m)
	goto L89
L115:
	;
	goto L116
L116:
	;
	base.MemoryFill(m, v323+v285, int32(0), int32(2))
	goto L114
L117:
	;
	v346 = v266
	goto L6
L118:
	;
	if v398 != 0 {
		v608 = v398
		goto L1
	} else {
		goto L134
	}
L119:
	;
	m.G0 = v356 + int32(560)
	goto L118
L120:
	;
	if v346 == int32(0) {
		v398 = v358
		goto L119
	} else {
		goto L121
	}
L121:
	;
	if v348 == int32(0) {
		v398 = v358
		goto L119
	} else {
		goto L122
	}
L122:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v365 - int32(4) {
	case 0:
		goto L125
	case 1:
		goto L124
	default:
		v398 = v358
		goto L119
	}
L123:
	;
	if v382 != 0 {
		v398 = v382
		goto L119
	} else {
		goto L126
	}
L124:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v379 = F_wc_Sha384GetHash(m, v376+int32(672), v348)
	mBase = m.M
	v380 = int32(48)
	v381 = int32(7)
	v382 = v379
	goto L123
L125:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v373 = F_wc_Sha256GetHash(m, v370+int32(556), v348)
	mBase = m.M
	v380 = int32(32)
	v381 = int32(6)
	v382 = v373
	goto L123
L126:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	v385 = F_wc_HmacInit(m, v356, v383, v384)
	mBase = m.M
	if v385 == int32(0) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v389 = F_wc_HmacSetKey(m, v356, v381, v346, v388)
	mBase = m.M
	if v389 != 0 {
		v392 = v389
		goto L130
	} else {
		goto L131
	}
L128:
	;
	v394 = v385
	goto L129
L129:
	;
	v398 = v394
	goto L119
L130:
	;
	F_wc_HmacFree(m, v356)
	mBase = m.M
	v394 = v392
	goto L129
L131:
	;
	v390 = F_wc_HmacUpdate(m, v356, v348, v380)
	mBase = m.M
	if v390 != 0 {
		v392 = v390
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v391 = F_wc_HmacFinal(m, v356, v348)
	mBase = m.M
	v392 = v391
	goto L130
L134:
	;
	v412 = F_BuildTls13Message(m, l0, v24, int32(178), v24+int32(5), v14+int32(4), int32(22), int32(1), int32(0), l0)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L2
	} else {
		goto L135
	}
L135:
	;
	if v412 < int32(0) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v608 = int32(-320)
	goto L1
L137:
	;
	goto L138
L138:
	;
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 1))))
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
	if v418 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v424 = F_AddPacketInfo(m, l0, int32(8689925), int32(22), v24, v412, int32(1), int32(0), v423)
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L2
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	v427 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v427)
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v429 + v412
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v432&int32(768) == v427 {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	if v424 != 0 {
		v608 = v424
		goto L1
	} else {
		goto L143
	}
L143:
	;
	goto L141
L144:
	;
	v440, v440__h = 0x0, 0x0
	v441 = m.G0
	v443 = v441 + int32(-64)
	m.G0 = v443
	v445 = int32(-173)
	if l0 == int32(0) {
		v491 = v445
		goto L148
	} else {
		goto L149
	}
L145:
	;
	v585 = v432
	goto L146
L146:
	;
	if v585&int32(768) != int32(256) {
		v595 = v585
		goto L190
	} else {
		goto L191
	}
L147:
	;
	if v491 != 0 {
		v608 = v491
		goto L1
	} else {
		goto L160
	}
L148:
	;
	m.G0 = v443 - int32(-64)
	goto L147
L149:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v448 == int32(0) {
		v491 = v445
		goto L148
	} else {
		goto L150
	}
L150:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 4, 4)))
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	v453 = F_DeriveKeyMsg(m, l0, v443, v451, v452)
	mBase = m.M
	if v453 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v458 = v456 + int32(165)
	v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v460 = int32(0)
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	if v464 == int32(5) {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	v478 = v453
	goto L153
L153:
	;
	v480 = base.AtomicFence(m)
	v481, v481__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v443, int32(48), v481, v481__h)
	base.Simd_p_v128_store(m, v443, int32(32), v440, v440__h)
	base.Simd_p_v128_store(m, v443, int32(16), v440, v440__h)
	base.Simd_p_v128_store(m, v443, int32(0), v440, v440__h)
	v490 = base.AtomicFence(m)
	v491 = v478
	goto L148
L154:
	;
	v467 = int32(7)
	goto L156
L155:
	;
	v467 = v460
	goto L156
L156:
	;
	if v464 == int32(4) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v470 = int32(6)
	goto L159
L158:
	;
	v470 = v467
	goto L159
L159:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v477 = F_wc_Tls13_HKDF_Extract_ex(m, v458, v443, v459, v458, v460, v470, v473, v476)
	mBase = m.M
	v478 = v477
	goto L153
L160:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 4, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 8, 4)))
	v501 = base.AtomicFence(m)
	if v497&int32(3) == int32(0) {
		v550 = v497
		v551 = v498
		goto L163
	} else {
		goto L164
	}
L161:
	;
	v577 = int32(3)
	v580 = F_DeriveTls13Keys(m, l0, v577, v577, int32(1))
	mBase = m.M
	if v580 != 0 {
		v608 = v580
		goto L1
	} else {
		goto L187
	}
L162:
	;
	goto L161
L163:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v551) {
		goto L178
	} else {
		goto L179
	}
L164:
	;
	if v498 == int32(0) {
		goto L162
	} else {
		goto L165
	}
L165:
	;
	v508 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 1))) = uint8(v508)
	v510 = int32(1)
	v511 = v498 - v510
	v513 = v497 + v510
	if v513&int32(3) == v508 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v550 = v513
	v551 = v511
	goto L163
L167:
	;
	goto L168
L168:
	;
	if v511 == int32(0) {
		goto L162
	} else {
		goto L169
	}
L169:
	;
	v520 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 1, 1))) = uint8(v520)
	v522 = int32(2)
	v523 = v498 - v522
	v525 = v497 + v522
	if v525&int32(3) == v520 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v550 = v525
	v551 = v523
	goto L163
L171:
	;
	goto L172
L172:
	;
	if v523 == int32(0) {
		goto L162
	} else {
		goto L173
	}
L173:
	;
	v532 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 2, 1))) = uint8(v532)
	v534 = int32(3)
	v535 = v498 - v534
	v537 = v497 + v534
	if v537&v534 == v532 {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v550 = v537
	v551 = v535
	goto L163
L175:
	;
	goto L176
L176:
	;
	if v535 == int32(0) {
		goto L162
	} else {
		goto L177
	}
L177:
	;
	v544 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 3, 1))) = uint8(v544)
	v546 = int32(4)
	v550 = v497 + v546
	v551 = v498 - v546
	goto L163
L178:
	;
	v557 = v551 & int32(-4)
	if v557 != 0 {
		goto L181
	} else {
		goto L182
	}
L179:
	;
	v563 = v550
	v564 = v551
	goto L180
L180:
	;
	if v564 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L181:
	;
	base.MemoryFill(m, v550, int32(0), v557)
	goto L183
L182:
	;
	goto L183
L183:
	;
	v563 = v550 + v557
	v564 = v551 & int32(3)
	goto L180
L184:
	;
	v572 = base.AtomicFence(m)
	goto L162
L185:
	;
	if v564 == int32(0) {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	base.MemoryFill(m, v563, int32(0), v564)
	goto L184
L187:
	;
	v582 = F_SetKeysSide(m, l0, int32(1))
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L2
	} else {
		goto L188
	}
L188:
	;
	if v582 != 0 {
		v608 = v582
		goto L1
	} else {
		goto L189
	}
L189:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v585 = v584
	goto L146
L190:
	;
	v597 = v595 & int32(768)
	if v597 != 0 {
		goto L196
	} else {
		goto L197
	}
L191:
	;
	v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v590 != 0 {
		v595 = v585
		goto L190
	} else {
		goto L192
	}
L192:
	;
	v592 = F_SetKeysSide(m, l0, int32(1))
	mBase = m.M
	v593 = m.ExcPending
	if v593 != 0 {
		goto L2
	} else {
		goto L193
	}
L193:
	;
	if v592 != 0 {
		v608 = v592
		goto L1
	} else {
		goto L194
	}
L194:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v595 = v594
	goto L190
L195:
	;
	v606 = F_SendBuffered(m, l0)
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L2
	} else {
		goto L200
	}
L196:
	;
	if v597 != int32(256) {
		goto L195
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	v604 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v604)
	goto L195
L199:
	;
	v600 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))) = uint8(v600)
	v602 = int32(4111)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 2))) = uint16(v602)
	goto L195
L200:
	;
	v608 = v606
	goto L1
}
func F_Tls13DeriveKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v69 int64
	_ = v69
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v95 int64
	_ = v95
	var v97 int32
	_ = v97
	var v109 int32
	_ = v109
	var v121 int32
	_ = v121
	var v133 int32
	_ = v133
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183, v183__h uint64
	_, _ = v183, v183__h
	var v186 int32
	_ = v186
	var v187, v187__h uint64
	_, _ = v187, v187__h
	var v190 int32
	_ = v190
	var v191, v191__h uint64
	_, _ = v191, v191__h
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207, v207__h uint64
	_, _ = v207, v207__h
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	v11, v11__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 + int32(-64)
	m.G0 = v14
	switch l6 - int32(4) {
	case 0:
		if l7 == int32(0) {
			v205 = int32(32)
			v206 = int32(6)
			v207, v207__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v14, int32(48), v207, v207__h)
			base.Simd_p_v128_store(m, v14, int32(32), v11, v11__h)
			base.Simd_p_v128_store(m, v14, int32(16), v11, v11__h)
			base.Simd_p_v128_store(m, v14, int32(0), v11, v11__h)
			if l2 == int32(-1) {
				v218 = v205
			} else {
				v218 = l2
			}
			v220 = v205
			v221 = v206
			v222 = v218
			v223 = int32(0)
			v225 = int32(6)
			v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
			v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
			v235 = m.G0
			v237 = v235 - int32(112)
			m.G0 = v237
			v240 = v225 + l5
			if base.Ui32(v240+v223+int32(4)) <= base.Ui32(int32(111)) {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 2, 1))) = uint8(v240)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 1, 1))) = uint8(v222)
				v249 = int32(base.Ui32(v222) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))) = uint8(v249)
				base.MemoryCopy(m, v237|int32(3), int32(15930920), v225)
				v255 = int32(9)
				if l5 != 0 {
					if l5 != 0 {
						base.MemoryCopy(m, v255+v237, l4, l5)
					} else {
					}
					v261 = v255 + l5
				} else {
					v261 = v255
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+v237)), 0, 1))) = uint8(v223)
				v265 = v261 + int32(1)
				if v223 != 0 {
					if v223 != 0 {
						base.MemoryCopy(m, v265+v237, v14, v223)
					} else {
					}
					v269 = v265 + v223
				} else {
					v269 = v265
				}
				v270 = F_wc_HKDF_Expand_ex(m, v221, l3, v220, v237, v269, l1, v222, v228, v231)
				mBase = m.M
				v271 = base.AtomicFence(m)
				if base.Ui32(int32(4)) <= base.Ui32(v269) {
					v275 = v269 & int32(-4)
					if v275 != 0 {
						base.MemoryFill(m, v237, int32(0), v275)
					} else {
					}
					v281 = v269 & int32(3)
					v282 = v275 + v237
				} else {
					v281 = v269
					v282 = v237
				}
				if v281 == int32(0) {
				} else {
					if v281 == int32(0) {
					} else {
						base.MemoryFill(m, v282, int32(0), v281)
					}
				}
				v289 = base.AtomicFence(m)
				v292 = v270
			} else {
				v292 = int32(-132)
			}
			m.G0 = v237 + int32(112)
			v299 = v292
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
			v27 = v25 + int32(556)
			v30 = m.G0
			v32 = v30 - int32(112)
			m.G0 = v32
			v34 = int32(-173)
			if v27 == int32(0) {
				v152 = v34
			} else {
				if v14 == int32(0) {
					v152 = v34
				} else {
					v39 = base.AtomicFence(m)
					base.MemoryCopy(m, v32, v27, int32(112))
					v42 = F_Sha256Final(m, v32)
					mBase = m.M
					if v42 == int32(0) {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v46 = int32(16)
						v49 = int32(-16711936)
						v51 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(base.Ui32((v45^base.I32_rotr(v45, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v45, v51)
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = int32(base.Ui32((v57^base.I32_rotr(v57, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v57, v51)
						v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = v69
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = int32(base.Ui32((v71^base.I32_rotr(v71, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v71, v51)
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4))) = int32(base.Ui32((v83^base.I32_rotr(v83, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v83, v51)
						v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v95
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4))) = int32(base.Ui32((v97^base.I32_rotr(v97, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v97, v51)
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4))) = int32(base.Ui32((v109^base.I32_rotr(v109, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v109, v51)
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4))) = int32(base.Ui32((v121^base.I32_rotr(v121, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v121, v51)
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4))) = int32(base.Ui32((v133^base.I32_rotr(v133, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v133, v51)
						base.Simd_p_fx145(m, v32, v14)
					} else {
					}
					v150 = base.AtomicFence(m)
					v152 = v42
				}
			}
			m.G0 = v32 + int32(112)
			v199 = int32(32)
			v200 = int32(6)
			v201 = v152
			if v201 != 0 {
				v299 = v201
			} else {
				if l2 == int32(-1) {
					v204 = v199
				} else {
					v204 = l2
				}
				v220 = v199
				v221 = v200
				v222 = v204
				v223 = v199
				v225 = int32(6)
				v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
				v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
				v235 = m.G0
				v237 = v235 - int32(112)
				m.G0 = v237
				v240 = v225 + l5
				if base.Ui32(v240+v223+int32(4)) <= base.Ui32(int32(111)) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 2, 1))) = uint8(v240)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 1, 1))) = uint8(v222)
					v249 = int32(base.Ui32(v222) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))) = uint8(v249)
					base.MemoryCopy(m, v237|int32(3), int32(15930920), v225)
					v255 = int32(9)
					if l5 != 0 {
						if l5 != 0 {
							base.MemoryCopy(m, v255+v237, l4, l5)
						} else {
						}
						v261 = v255 + l5
					} else {
						v261 = v255
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+v237)), 0, 1))) = uint8(v223)
					v265 = v261 + int32(1)
					if v223 != 0 {
						if v223 != 0 {
							base.MemoryCopy(m, v265+v237, v14, v223)
						} else {
						}
						v269 = v265 + v223
					} else {
						v269 = v265
					}
					v270 = F_wc_HKDF_Expand_ex(m, v221, l3, v220, v237, v269, l1, v222, v228, v231)
					mBase = m.M
					v271 = base.AtomicFence(m)
					if base.Ui32(int32(4)) <= base.Ui32(v269) {
						v275 = v269 & int32(-4)
						if v275 != 0 {
							base.MemoryFill(m, v237, int32(0), v275)
						} else {
						}
						v281 = v269 & int32(3)
						v282 = v275 + v237
					} else {
						v281 = v269
						v282 = v237
					}
					if v281 == int32(0) {
					} else {
						if v281 == int32(0) {
						} else {
							base.MemoryFill(m, v282, int32(0), v281)
						}
					}
					v289 = base.AtomicFence(m)
					v292 = v270
				} else {
					v292 = int32(-132)
				}
				m.G0 = v237 + int32(112)
				v299 = v292
			}
		}
	case 1:
		if l7 == int32(0) {
			v205 = int32(48)
			v206 = int32(7)
			v207, v207__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v14, int32(48), v207, v207__h)
			base.Simd_p_v128_store(m, v14, int32(32), v11, v11__h)
			base.Simd_p_v128_store(m, v14, int32(16), v11, v11__h)
			base.Simd_p_v128_store(m, v14, int32(0), v11, v11__h)
			if l2 == int32(-1) {
				v218 = v205
			} else {
				v218 = l2
			}
			v220 = v205
			v221 = v206
			v222 = v218
			v223 = int32(0)
			v225 = int32(6)
			v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
			v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
			v235 = m.G0
			v237 = v235 - int32(112)
			m.G0 = v237
			v240 = v225 + l5
			if base.Ui32(v240+v223+int32(4)) <= base.Ui32(int32(111)) {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 2, 1))) = uint8(v240)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 1, 1))) = uint8(v222)
				v249 = int32(base.Ui32(v222) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))) = uint8(v249)
				base.MemoryCopy(m, v237|int32(3), int32(15930920), v225)
				v255 = int32(9)
				if l5 != 0 {
					if l5 != 0 {
						base.MemoryCopy(m, v255+v237, l4, l5)
					} else {
					}
					v261 = v255 + l5
				} else {
					v261 = v255
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+v237)), 0, 1))) = uint8(v223)
				v265 = v261 + int32(1)
				if v223 != 0 {
					if v223 != 0 {
						base.MemoryCopy(m, v265+v237, v14, v223)
					} else {
					}
					v269 = v265 + v223
				} else {
					v269 = v265
				}
				v270 = F_wc_HKDF_Expand_ex(m, v221, l3, v220, v237, v269, l1, v222, v228, v231)
				mBase = m.M
				v271 = base.AtomicFence(m)
				if base.Ui32(int32(4)) <= base.Ui32(v269) {
					v275 = v269 & int32(-4)
					if v275 != 0 {
						base.MemoryFill(m, v237, int32(0), v275)
					} else {
					}
					v281 = v269 & int32(3)
					v282 = v275 + v237
				} else {
					v281 = v269
					v282 = v237
				}
				if v281 == int32(0) {
				} else {
					if v281 == int32(0) {
					} else {
						base.MemoryFill(m, v282, int32(0), v281)
					}
				}
				v289 = base.AtomicFence(m)
				v292 = v270
			} else {
				v292 = int32(-132)
			}
			m.G0 = v237 + int32(112)
			v299 = v292
		} else {
			v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
			v164 = v162 + int32(672)
			v167 = m.G0
			v169 = v167 - int32(224)
			m.G0 = v169
			v171 = int32(-173)
			if v164 == int32(0) {
				v195 = v171
			} else {
				if v14 == int32(0) {
					v195 = v171
				} else {
					v176 = base.AtomicFence(m)
					base.MemoryCopy(m, v169, v164, int32(224))
					v179 = F_Sha512Final(m, v169)
					mBase = m.M
					if v179 == int32(0) {
						v182 = int32(32)
						v186 = int32(16)
						v190 = int32(0)
						base.Simd_p_fx38(m, v169, v14)
					} else {
					}
					v194 = base.AtomicFence(m)
					v195 = v179
				}
			}
			m.G0 = v169 + int32(224)
			v199 = int32(48)
			v200 = int32(7)
			v201 = v195
			if v201 != 0 {
				v299 = v201
			} else {
				if l2 == int32(-1) {
					v204 = v199
				} else {
					v204 = l2
				}
				v220 = v199
				v221 = v200
				v222 = v204
				v223 = v199
				v225 = int32(6)
				v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
				v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
				v235 = m.G0
				v237 = v235 - int32(112)
				m.G0 = v237
				v240 = v225 + l5
				if base.Ui32(v240+v223+int32(4)) <= base.Ui32(int32(111)) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 2, 1))) = uint8(v240)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 1, 1))) = uint8(v222)
					v249 = int32(base.Ui32(v222) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))) = uint8(v249)
					base.MemoryCopy(m, v237|int32(3), int32(15930920), v225)
					v255 = int32(9)
					if l5 != 0 {
						if l5 != 0 {
							base.MemoryCopy(m, v255+v237, l4, l5)
						} else {
						}
						v261 = v255 + l5
					} else {
						v261 = v255
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+v237)), 0, 1))) = uint8(v223)
					v265 = v261 + int32(1)
					if v223 != 0 {
						if v223 != 0 {
							base.MemoryCopy(m, v265+v237, v14, v223)
						} else {
						}
						v269 = v265 + v223
					} else {
						v269 = v265
					}
					v270 = F_wc_HKDF_Expand_ex(m, v221, l3, v220, v237, v269, l1, v222, v228, v231)
					mBase = m.M
					v271 = base.AtomicFence(m)
					if base.Ui32(int32(4)) <= base.Ui32(v269) {
						v275 = v269 & int32(-4)
						if v275 != 0 {
							base.MemoryFill(m, v237, int32(0), v275)
						} else {
						}
						v281 = v269 & int32(3)
						v282 = v275 + v237
					} else {
						v281 = v269
						v282 = v237
					}
					if v281 == int32(0) {
					} else {
						if v281 == int32(0) {
						} else {
							base.MemoryFill(m, v282, int32(0), v281)
						}
					}
					v289 = base.AtomicFence(m)
					v292 = v270
				} else {
					v292 = int32(-132)
				}
				m.G0 = v237 + int32(112)
				v299 = v292
			}
		}
	default:
		v299 = int32(-232)
	}
	m.G0 = v14 - int32(-64)
	return v299
}
func F_Tls13UpdateKeys(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(-173)
	if l0 == int32(0) {
		v28 = v8
		m.G0 = v6 + int32(16)
		return v28
	} else {
		v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 14, 2))) = uint16(v11)
		v14 = v6 + int32(14)
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
		v16 = int32(3)
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
		if base.B2i32(v15 == v16)&base.B2i32(base.Ui32(v16) < base.Ui32(v18)) == int32(0) {
			v28 = v8
			m.G0 = v6 + int32(16)
			return v28
		} else {
			v24 = F_SendTls13KeyUpdate(m, l0)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v28 = v24
				m.G0 = v6 + int32(16)
				return v28
			}
		}
	}
}
