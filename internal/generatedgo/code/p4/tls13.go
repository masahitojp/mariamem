package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_DoTls13Finished(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v139 int32
	_ = v139
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162, v162__h uint64
	_, _ = v162, v162__h
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v205 int32
	_ = v205
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v245 int32
	_ = v245
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v271 int32
	_ = v271
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v304 int32
	_ = v304
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v344 int32
	_ = v344
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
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
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v440, v440__h uint64
	_, _ = v440, v440__h
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v451, v451__h uint64
	_, _ = v451, v451__h
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v460, v460__h uint64
	_, _ = v460, v460__h
	var v465 int32
	_ = v465
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v506 int32
	_ = v506
	var v516 int32
	_ = v516
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v543 int32
	_ = v543
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v587 int32
	_ = v587
	var v588, v588__h uint64
	_, _ = v588, v588__h
	var v597 int32
	_ = v597
	v7 = int32(0)
	v8, v8__h = 0x0, 0x0
	v13 = m.G0
	v15 = v13 - int32(80)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v7
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v19&int32(33536) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v587 = base.AtomicFence(m)
	v588, v588__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(64), v588, v588__h)
	base.Simd_p_v128_store(m, v15, int32(48), v588, v588__h)
	base.Simd_p_v128_store(m, v15, int32(32), v588, v588__h)
	base.Simd_p_v128_store(m, v15, int32(16), v588, v588__h)
	v597 = base.AtomicFence(m)
	m.G0 = v15 + int32(80)
	return v579
L2:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(l4) < base.Ui32(v41+l3) {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v23 = int32(24)
	if v22&v23 == v23 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if v22&int32(1048576)|v19&int32(4096) == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v34 = int32(-345)
	F_DoCertFatalAlert(m, l0, v34)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	v579 = v34
	goto L1
L8:
	;
	v579 = int32(-132)
	goto L1
L9:
	;
	goto L10
L10:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v45 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if l5 != 0 {
		goto L124
	} else {
		goto L125
	}
L12:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v48 - int32(4) {
	case 0:
		v54 = int32(32)
		v55 = int32(6)
		goto L15
	case 1:
		goto L16
	default:
		goto L17
	}
L13:
	;
	goto L14
L14:
	;
	if v19&int32(768) == int32(256) {
		goto L50
	} else {
		goto L51
	}
L15:
	;
	v56, v56__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(64), v56, v56__h)
	base.Simd_p_v128_store(m, v15, int32(48), v8, v8__h)
	base.Simd_p_v128_store(m, v15, int32(32), v8, v8__h)
	base.Simd_p_v128_store(m, v15, int32(16), v8, v8__h)
	v66 = l0 + int32(516)
	v75 = int32(0)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v85 = m.G0
	v87 = v85 - int32(112)
	m.G0 = v87
	v90 = int32(14)
	goto L19
L16:
	;
	v54 = int32(48)
	v55 = int32(7)
	goto L15
L17:
	;
	v579 = int32(-232)
	goto L1
L18:
	;
	if v120 == int32(0) {
		v357 = v66
		goto L11
	} else {
		goto L49
	}
L19:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 2, 1))) = uint8(v90)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 1, 1))) = uint8(v54)
	v99 = int32(base.Ui32(v54) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))) = uint8(v99)
	goto L22
L21:
	;
	m.G0 = v87 + int32(112)
	goto L18
L22:
	;
	goto L25
L24:
	;
	goto L28
L25:
	;
	base.MemoryCopy(m, v87|int32(3), int32(15930920), int32(6))
	goto L27
L27:
	;
	goto L24
L28:
	;
	goto L31
L30:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(17)+v87)), 0, 1))) = uint8(v75)
	goto L35
L31:
	;
	base.MemoryCopy(m, int32(9)+v87, int32(15931090), int32(8))
	goto L33
L33:
	;
	goto L30
L35:
	;
	goto L36
L36:
	;
	v120 = F_wc_HKDF_Expand_ex(m, v55, l0+int32(24), v54, v87, int32(18), v66, v54, v78, v81)
	mBase = m.M
	v121 = base.AtomicFence(m)
	goto L40
L40:
	;
	v125 = int32(16)
	goto L43
L42:
	;
	goto L47
L43:
	;
	base.MemoryFill(m, v87, int32(0), v125)
	goto L45
L45:
	;
	goto L42
L46:
	;
	v139 = base.AtomicFence(m)
	goto L21
L47:
	;
	goto L48
L48:
	;
	base.MemoryFill(m, v125+v87, int32(0), int32(2))
	goto L46
L49:
	;
	v579 = v120
	goto L1
L50:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v154 - int32(4) {
	case 0:
		v160 = int32(32)
		v161 = int32(6)
		goto L53
	case 1:
		goto L54
	default:
		goto L55
	}
L51:
	;
	goto L52
L52:
	;
	v357 = l0 + int32(516)
	goto L11
L53:
	;
	v162, v162__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(64), v162, v162__h)
	base.Simd_p_v128_store(m, v15, int32(48), v8, v8__h)
	base.Simd_p_v128_store(m, v15, int32(32), v8, v8__h)
	base.Simd_p_v128_store(m, v15, int32(16), v8, v8__h)
	v181 = int32(0)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v191 = m.G0
	v193 = v191 - int32(112)
	m.G0 = v193
	v196 = int32(14)
	goto L57
L54:
	;
	v160 = int32(48)
	v161 = int32(7)
	goto L53
L55:
	;
	v579 = int32(-232)
	goto L1
L56:
	;
	if v226 != 0 {
		v579 = v226
		goto L1
	} else {
		goto L87
	}
L57:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 2, 1))) = uint8(v196)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 1, 1))) = uint8(v160)
	v205 = int32(base.Ui32(v160) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))) = uint8(v205)
	goto L60
L59:
	;
	m.G0 = v193 + int32(112)
	goto L56
L60:
	;
	goto L63
L62:
	;
	goto L66
L63:
	;
	base.MemoryCopy(m, v193|int32(3), int32(15930920), int32(6))
	goto L65
L65:
	;
	goto L62
L66:
	;
	goto L69
L68:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(17)+v193)), 0, 1))) = uint8(v181)
	goto L73
L69:
	;
	base.MemoryCopy(m, int32(9)+v193, int32(15931090), int32(8))
	goto L71
L71:
	;
	goto L68
L73:
	;
	goto L74
L74:
	;
	v226 = F_wc_HKDF_Expand_ex(m, v161, l0+int32(24), v160, v193, int32(18), l0+int32(516), v160, v184, v187)
	mBase = m.M
	v227 = base.AtomicFence(m)
	goto L78
L78:
	;
	v231 = int32(16)
	goto L81
L80:
	;
	goto L85
L81:
	;
	base.MemoryFill(m, v193, int32(0), v231)
	goto L83
L83:
	;
	goto L80
L84:
	;
	v245 = base.AtomicFence(m)
	goto L59
L85:
	;
	goto L86
L86:
	;
	base.MemoryFill(m, v231+v193, int32(0), int32(2))
	goto L84
L87:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v254 - int32(4) {
	case 0:
		v260 = int32(32)
		v261 = int32(6)
		goto L88
	case 1:
		goto L89
	default:
		goto L90
	}
L88:
	;
	base.Simd_p_v128_store(m, v15, int32(64), v8, v8__h)
	base.Simd_p_v128_store(m, v15, int32(48), v8, v8__h)
	base.Simd_p_v128_store(m, v15, int32(32), v8, v8__h)
	base.Simd_p_v128_store(m, v15, int32(16), v8, v8__h)
	v271 = l0 + int32(580)
	v280 = int32(0)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v290 = m.G0
	v292 = v290 - int32(112)
	m.G0 = v292
	v295 = int32(14)
	goto L92
L89:
	;
	v260 = int32(48)
	v261 = int32(7)
	goto L88
L90:
	;
	v579 = int32(-232)
	goto L1
L91:
	;
	if v325 == int32(0) {
		v357 = v271
		goto L11
	} else {
		goto L122
	}
L92:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 2, 1))) = uint8(v295)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 1, 1))) = uint8(v260)
	v304 = int32(base.Ui32(v260) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))) = uint8(v304)
	goto L95
L94:
	;
	m.G0 = v292 + int32(112)
	goto L91
L95:
	;
	goto L98
L97:
	;
	goto L101
L98:
	;
	base.MemoryCopy(m, v292|int32(3), int32(15930920), int32(6))
	goto L100
L100:
	;
	goto L97
L101:
	;
	goto L104
L103:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(17)+v292)), 0, 1))) = uint8(v280)
	goto L108
L104:
	;
	base.MemoryCopy(m, int32(9)+v292, int32(15931090), int32(8))
	goto L106
L106:
	;
	goto L103
L108:
	;
	goto L109
L109:
	;
	v325 = F_wc_HKDF_Expand_ex(m, v261, l0+int32(72), v260, v292, int32(18), v271, v260, v283, v286)
	mBase = m.M
	v326 = base.AtomicFence(m)
	goto L113
L113:
	;
	v330 = int32(16)
	goto L116
L115:
	;
	goto L120
L116:
	;
	base.MemoryFill(m, v292, int32(0), v330)
	goto L118
L118:
	;
	goto L115
L119:
	;
	v344 = base.AtomicFence(m)
	goto L94
L120:
	;
	goto L121
L121:
	;
	base.MemoryFill(m, v330+v292, int32(0), int32(2))
	goto L119
L122:
	;
	v579 = v325
	goto L1
L123:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v550 + l3 + v543
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v554&int32(768) != 0 {
		v562 = v554
		goto L164
	} else {
		goto L165
	}
L124:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v543 = v358
	goto L123
L125:
	;
	goto L126
L126:
	;
	v360 = v15 + int32(16)
	v362 = v15 + int32(12)
	v367 = m.G0
	v369 = v367 - int32(560)
	m.G0 = v369
	v371 = int32(-173)
	if l0 == int32(0) {
		v411 = v371
		goto L128
	} else {
		goto L129
	}
L127:
	;
	if v411 != 0 {
		v579 = v411
		goto L1
	} else {
		goto L143
	}
L128:
	;
	m.G0 = v369 + int32(560)
	goto L127
L129:
	;
	if v357 == int32(0) {
		v411 = v371
		goto L128
	} else {
		goto L130
	}
L130:
	;
	if v360 == int32(0) {
		v411 = v371
		goto L128
	} else {
		goto L131
	}
L131:
	;
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v378 - int32(4) {
	case 0:
		goto L134
	case 1:
		goto L133
	default:
		v411 = v371
		goto L128
	}
L132:
	;
	if v395 != 0 {
		v411 = v395
		goto L128
	} else {
		goto L135
	}
L133:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v392 = F_wc_Sha384GetHash(m, v389+int32(672), v360)
	mBase = m.M
	v393 = int32(48)
	v394 = int32(7)
	v395 = v392
	goto L132
L134:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v386 = F_wc_Sha256GetHash(m, v383+int32(556), v360)
	mBase = m.M
	v393 = int32(32)
	v394 = int32(6)
	v395 = v386
	goto L132
L135:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	v398 = F_wc_HmacInit(m, v369, v396, v397)
	mBase = m.M
	if v398 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v402 = F_wc_HmacSetKey(m, v369, v394, v357, v401)
	mBase = m.M
	if v402 != 0 {
		v405 = v402
		goto L139
	} else {
		goto L140
	}
L137:
	;
	v407 = v398
	goto L138
L138:
	;
	if v362 == int32(0) {
		v411 = v407
		goto L128
	} else {
		goto L142
	}
L139:
	;
	F_wc_HmacFree(m, v369)
	mBase = m.M
	v407 = v405
	goto L138
L140:
	;
	v403 = F_wc_HmacUpdate(m, v369, v360, v393)
	mBase = m.M
	if v403 != 0 {
		v405 = v403
		goto L139
	} else {
		goto L141
	}
L141:
	;
	v404 = F_wc_HmacFinal(m, v369, v360)
	mBase = m.M
	v405 = v404
	goto L139
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4))) = v393
	v411 = v407
	goto L128
L143:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v417 != l3 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v579 = int32(-328)
	goto L1
L145:
	;
	goto L146
L146:
	;
	if base.Ui32(l3) <= base.Ui32(int32(64)) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if l3 == int32(0) {
		v543 = v422
		goto L123
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v535 = F_SendAlert(m, l0, int32(2), int32(51))
	mBase = m.M
	v536 = m.ExcPending
	if v536 != 0 {
		goto L6
	} else {
		goto L163
	}
L150:
	;
	if base.Ui32(int32(4)) <= base.Ui32(l3) {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	if v516 == int32(0) {
		v543 = v422
		goto L123
	} else {
		goto L162
	}
L152:
	;
	v432 = l3 & int32(124)
	v437 = l1 + v422
	v440, v440__h = v8, v8__h
	v441 = v15 + int32(16)
	v442 = v432
	goto L155
L153:
	;
	v476 = int32(0)
	v478 = v7
	goto L154
L154:
	;
	v489 = l1 + (v422 + v478)
	v493 = v15 + int32(16) + v478
	v494 = v476
	v495 = l3 - v478
	goto L159
L155:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	v451, v451__h = base.Simd_p_fx235(m, v445^v446, v440, v440__h)
	v452 = int32(4)
	v457 = v442 - v452
	if v457 != 0 {
		v437 = v437 + v452
		v440, v440__h = v451, v451__h
		v441 = v441 + v452
		v442 = v457
		goto L155
	} else {
		goto L157
	}
L156:
	;
	v460, v460__h = base.Simd_p_fx236(m, v451, v451__h)
	__sv1, __sv1__h = base.Simd_p_fx222(m, v460, v460__h)
	v465 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if l3 == v432 {
		v516 = v465
		goto L151
	} else {
		goto L158
	}
L157:
	;
	goto L156
L158:
	;
	v476 = v465
	v478 = v432
	goto L154
L159:
	;
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))))
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 1))))
	v500 = v494 | (v497 ^ v498)
	v501 = int32(1)
	v506 = v495 - v501
	if v506 != 0 {
		v489 = v489 + v501
		v493 = v493 + v501
		v494 = v500
		v495 = v506
		goto L159
	} else {
		goto L161
	}
L160:
	;
	v516 = v500
	goto L151
L161:
	;
	goto L160
L162:
	;
	goto L149
L163:
	;
	v579 = int32(-304)
	goto L1
L164:
	;
	v564 = int32(0)
	v566 = v562 & int32(768)
	if v566 != 0 {
		goto L169
	} else {
		goto L170
	}
L165:
	;
	v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v557 != 0 {
		v562 = v554
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v559 = F_SetKeysSide(m, l0, int32(2))
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L6
	} else {
		goto L167
	}
L167:
	;
	if v559 != 0 {
		v579 = v559
		goto L1
	} else {
		goto L168
	}
L168:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v562 = v561
	goto L164
L169:
	;
	if v566 != int32(256) {
		v579 = v564
		goto L1
	} else {
		goto L172
	}
L170:
	;
	goto L171
L171:
	;
	v571 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))) = uint8(v571)
	v573 = int32(4111)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 2))) = uint16(v573)
	v579 = v564
	goto L1
L172:
	;
	v569 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v569)
	v579 = v564
	goto L1
}
