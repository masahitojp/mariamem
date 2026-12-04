package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_cli_read_query_result(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v198 int32
	_ = v198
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
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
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
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v415 int32
	_ = v415
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v489 int64
	_ = v489
	var v499 int64
	_ = v499
	var v503 int64
	_ = v503
	var v506 int64
	_ = v506
	var v513 int64
	_ = v513
	var v514 int64
	_ = v514
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v527 int64
	_ = v527
	var v537 int64
	_ = v537
	var v541 int64
	_ = v541
	var v544 int64
	_ = v544
	var v551 int64
	_ = v551
	var v552 int64
	_ = v552
	var v554 int64
	_ = v554
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v598 int32
	_ = v598
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v640 int32
	_ = v640
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 923, 1))))
	if v13 == int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 923, 1))) = uint8(v16)
	goto L3
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(0)
	v22 = F_cli_safe_read_reallen(m, l0, v11+int32(12))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v11 + int32(16)
	return v640
L5:
	;
	return int32(0)
L6:
	;
	if v22 == int32(-1) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v640 = int32(1)
	goto L4
L8:
	;
	goto L9
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	F_free_root(m, l0+int32(660), int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v35 = int32(0)
	v37 = l0 + int32(660)
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 855, 1))))
	if v42 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L12
L14:
	;
	v43 = int32(65536)
	goto L16
L15:
	;
	v43 = v35
	goto L16
L16:
	;
	F_init_alloc_root(m, v35, v37, int32(8192), v35, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	v46 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v46
	if v13&int32(255) != int32(1) {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	v640 = int32(0)
	goto L4
L19:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v474 + int32(1)
	v479 = v11 + int32(12)
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4)))
	v483 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 1))))
	if base.Ui32(v483) <= base.Ui32(int32(250)) {
		goto L133
	} else {
		goto L134
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2027)
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550668, 0, 4)))
	v461 = F___stpcpy(m, l0+int32(95), v460)
	mBase = m.M
	goto L130
L21:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	if v415&int32(2) == int32(0) {
		goto L120
	} else {
		goto L121
	}
L22:
	;
	v62 = v22
	goto L25
L23:
	;
	goto L24
L24:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v366
	v369 = v11 + int32(8)
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4)))
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
	if base.Ui32(v373) <= base.Ui32(int32(250)) {
		goto L113
	} else {
		goto L114
	}
L25:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v66
	v69 = v11 + int32(8)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if base.Ui32(v73) <= base.Ui32(int32(250)) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v104 != int32(-1) {
		goto L35
	} else {
		goto L36
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72 + int32(1)
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	v104 = v79
	goto L27
L29:
	;
	goto L30
L30:
	;
	switch v73 - int32(251) {
	case 0:
		goto L34
	case 1:
		goto L33
	case 2:
		goto L32
	default:
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72 + int32(9)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 1, 4)))
	v104 = v103
	goto L27
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72 + int32(4)
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 1, 2))))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(3))), 0, 1))))
	v104 = v93 | v96<<(uint(int32(16))%32)
	goto L27
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72 + int32(3)
	v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 1, 2))))
	v104 = v89
	goto L27
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72 + int32(1)
	v104 = int32(-1)
	goto L27
L35:
	;
	if v104 != 0 {
		v408 = v104
		goto L21
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 1))))
	if v107&int32(128) == int32(0) {
		goto L20
	} else {
		goto L39
	}
L38:
	;
	v470 = v62
	goto L19
L39:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v113 = m.G0
	v115 = v113 - int32(16)
	m.G0 = v115
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v121 = (v117 + int32(4079)) & int32(-4096)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 872, 4)))
	if v122 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v141 = F_my_malloc(m, v121, int32(0))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L5
	} else {
		goto L47
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4))) = int32(1926)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4))) = int32(1927)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 876, 4))) = int32(1928)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 872, 4))) = int32(1929)
	goto L40
L42:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 876, 4)))
	if v125 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4)))
	if v128 == int32(0) {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
	if v131 != 0 {
		goto L40
	} else {
		goto L45
	}
L45:
	;
	goto L41
L46:
	;
	m.G0 = v115 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(0)
	v357 = int32(1)
	v360 = F_cli_safe_read_reallen(m, l0, v11+int32(12))
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L5
	} else {
		goto L109
	}
L47:
	;
	if v141 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v145 = int32(2008)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	if l0 != 0 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	goto L50
L50:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 872, 4)))
	v186 = m.T0[v185].(func(*base.Module, int32, int32, int32) int32)(m, v115+int32(12), v112, v184)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L5
	} else {
		goto L63
	}
L51:
	;
	v347 = int32(1)
	goto L46
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v145
	goto L56
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459120, 0, 4))) = v145
	goto L59
L56:
	;
	goto L57
L57:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550592, 0, 4)))
	v162 = F_strcpy(m, l0+int32(95), v161)
	mBase = m.M
	v165 = F_strcpy(m, l0+int32(607), v147)
	mBase = m.M
	goto L51
L59:
	;
	goto L60
L60:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550592, 0, 4)))
	v180 = F_strcpy(m, int32(27459136), v179)
	mBase = m.M
	goto L51
L61:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4)))
	m.T0[v339].(func(*base.Module, int32))(m, v338)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L5
	} else {
		goto L107
	}
L62:
	;
	v337 = int32(1)
	goto L61
L63:
	;
	if v186 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	goto L68
L65:
	;
	goto L66
L66:
	;
	v303 = F_my_net_write(m, l0, int32(8953159), int32(0))
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L5
	} else {
		goto L103
	}
L67:
	;
	v246 = F_my_net_write(m, l0, int32(8953159), int32(0))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L5
	} else {
		goto L85
	}
L68:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 876, 4)))
	v200 = m.T0[v199].(func(*base.Module, int32, int32, int32) int32)(m, v198, v141, v121)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L5
	} else {
		goto L70
	}
L69:
	;
	v208 = int32(2013)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	if l0 != 0 {
		goto L75
	} else {
		goto L76
	}
L70:
	;
	if v200 <= int32(0) {
		goto L67
	} else {
		goto L71
	}
L71:
	;
	v204 = F_my_net_write(m, l0, v141, v200)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L5
	} else {
		goto L72
	}
L72:
	;
	if v204 == int32(0) {
		goto L68
	} else {
		goto L73
	}
L73:
	;
	goto L69
L74:
	;
	goto L62
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v208
	goto L79
L76:
	;
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459120, 0, 4))) = v208
	goto L82
L79:
	;
	goto L80
L80:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550612, 0, 4)))
	v225 = F_strcpy(m, l0+int32(95), v224)
	mBase = m.M
	v228 = F_strcpy(m, l0+int32(607), v210)
	mBase = m.M
	goto L74
L82:
	;
	goto L83
L83:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550612, 0, 4)))
	v243 = F_strcpy(m, int32(27459136), v242)
	mBase = m.M
	goto L74
L84:
	;
	v290 = int32(0)
	if v290 <= v200 {
		v337 = v290
		goto L61
	} else {
		goto L101
	}
L85:
	;
	if v246 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v250 = F_net_flush(m, l0)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L5
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v254 = int32(2013)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	if l0 != 0 {
		goto L92
	} else {
		goto L93
	}
L89:
	;
	if v250 == int32(0) {
		goto L84
	} else {
		goto L90
	}
L90:
	;
	goto L88
L91:
	;
	goto L62
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v254
	goto L96
L93:
	;
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459120, 0, 4))) = v254
	goto L99
L96:
	;
	goto L97
L97:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550612, 0, 4)))
	v271 = F_strcpy(m, l0+int32(95), v270)
	mBase = m.M
	v274 = F_strcpy(m, l0+int32(607), v256)
	mBase = m.M
	goto L91
L99:
	;
	goto L100
L100:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550612, 0, 4)))
	v289 = F_strcpy(m, int32(27459136), v288)
	mBase = m.M
	goto L91
L101:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
	v298 = m.T0[v297].(func(*base.Module, int32, int32, int32) int32)(m, v293, l0+int32(95), int32(511))
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L5
	} else {
		goto L102
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v298
	goto L62
L103:
	;
	v305 = F_net_flush(m, l0)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L5
	} else {
		goto L104
	}
L104:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	v311 = F___stpcpy(m, l0+int32(607), v310)
	mBase = m.M
	goto L105
L105:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
	v317 = m.T0[v316].(func(*base.Module, int32, int32, int32) int32)(m, v312, l0+int32(95), int32(511))
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L5
	} else {
		goto L106
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v317
	goto L62
L107:
	;
	F_my_free(m, v141)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L5
	} else {
		goto L108
	}
L108:
	;
	v347 = v337
	goto L46
L109:
	;
	if v360 == int32(-1) {
		v640 = v357
		goto L4
	} else {
		goto L110
	}
L110:
	;
	if v347 == int32(0) {
		v62 = v360
		goto L25
	} else {
		goto L111
	}
L111:
	;
	v640 = v357
	goto L4
L112:
	;
	switch v404 + int32(1) {
	case 0:
		goto L20
	case 1:
		v470 = v22
		goto L19
	default:
		v408 = v404
		goto L21
	}
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4))) = v372 + int32(1)
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
	v404 = v379
	goto L112
L114:
	;
	goto L115
L115:
	;
	switch v373 - int32(251) {
	case 0:
		goto L119
	case 1:
		goto L118
	case 2:
		goto L117
	default:
		goto L116
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4))) = v372 + int32(9)
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 1, 4)))
	v404 = v403
	goto L112
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4))) = v372 + int32(4)
	v393 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 1, 2))))
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+int32(3))), 0, 1))))
	v404 = v393 | v396<<(uint(int32(16))%32)
	goto L112
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4))) = v372 + int32(3)
	v389 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 1, 2))))
	v404 = v389
	goto L112
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4))) = v372 + int32(1)
	v404 = int32(-1)
	goto L112
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v415 | int32(1)
	goto L122
L121:
	;
	goto L122
L122:
	;
	v423 = int32(1)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
	if v427&int32(512) != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v430 = int32(7)
	goto L125
L124:
	;
	v430 = int32(5)
	goto L125
L125:
	;
	v431 = F_cli_read_rows(m, l0, int32(0), v430)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L5
	} else {
		goto L126
	}
L126:
	;
	if v431 == int32(0) {
		v640 = v423
		goto L4
	} else {
		goto L127
	}
L127:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
	v437 = F_unpack_fields(m, l0, v431, v37, v408, int32(0), v436)
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L5
	} else {
		goto L128
	}
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v437
	if v437 == int32(0) {
		v640 = v423
		goto L4
	} else {
		goto L129
	}
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v408
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = int32(1)
	goto L18
L130:
	;
	v464 = F___stpcpy(m, l0+int32(607), v456)
	mBase = m.M
	goto L131
L131:
	;
	v640 = int32(1)
	goto L4
L132:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = v514
	v517 = v11 + int32(12)
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4)))
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 1))))
	if base.Ui32(v521) <= base.Ui32(int32(250)) {
		goto L141
	} else {
		goto L142
	}
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4))) = v482 + int32(1)
	v489 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 1))))
	v514 = v489
	goto L132
L134:
	;
	goto L135
L135:
	;
	switch v483 - int32(251) {
	case 0:
		goto L139
	case 1:
		goto L138
	case 2:
		goto L137
	default:
		goto L136
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4))) = v482 + int32(9)
	v513 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 1, 8)))
	v514 = v513
	goto L132
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4))) = v482 + int32(4)
	v503 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 1, 2))))
	v506 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+int32(3))), 0, 1))))
	v514 = v503 | v506<<(uint(int64(16))%64)
	goto L132
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4))) = v482 + int32(3)
	v499 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 1, 2))))
	v514 = v499
	goto L132
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4))) = v482 + int32(1)
	v514 = int64(4294967295)
	goto L132
L140:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 8))) = v552
	v554 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4))))
	if v554&int64(512) != int64(0) {
		goto L150
	} else {
		goto L151
	}
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4))) = v520 + int32(1)
	v527 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 1))))
	v552 = v527
	goto L140
L142:
	;
	goto L143
L143:
	;
	switch v521 - int32(251) {
	case 0:
		goto L147
	case 1:
		goto L146
	case 2:
		goto L145
	default:
		goto L144
	}
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4))) = v520 + int32(9)
	v551 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 1, 8)))
	v552 = v551
	goto L140
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4))) = v520 + int32(4)
	v541 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 1, 2))))
	v544 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520+int32(3))), 0, 1))))
	v552 = v541 | v544<<(uint(int64(16))%64)
	goto L140
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4))) = v520 + int32(3)
	v537 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 1, 2))))
	v552 = v537
	goto L140
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4))) = v520 + int32(1)
	v552 = int64(4294967295)
	goto L140
L148:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v584+v470) <= base.Ui32(v583) {
		goto L18
	} else {
		goto L154
	}
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v581
	v583 = v581
	goto L148
L150:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v560 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v560
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v559 + int32(2)
	v565 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 2, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v565
	v581 = v559 + int32(4)
	goto L149
L151:
	;
	goto L152
L152:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v554&int64(8192) == int64(0) {
		v583 = v569
		goto L148
	} else {
		goto L153
	}
L153:
	;
	v574 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v574
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = int32(0)
	v581 = v569 + int32(2)
	goto L149
L154:
	;
	v588 = v11 + int32(12)
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 4)))
	v592 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 1))))
	if base.Ui32(v592) <= base.Ui32(int32(250)) {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	if v623 == int32(0) {
		goto L18
	} else {
		goto L163
	}
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 4))) = v591 + int32(1)
	v598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 1))))
	v623 = v598
	goto L155
L157:
	;
	goto L158
L158:
	;
	switch v592 - int32(251) {
	case 0:
		goto L162
	case 1:
		goto L161
	case 2:
		goto L160
	default:
		goto L159
	}
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 4))) = v591 + int32(9)
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 1, 4)))
	v623 = v622
	goto L155
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 4))) = v591 + int32(4)
	v612 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 1, 2))))
	v615 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591+int32(3))), 0, 1))))
	v623 = v612 | v615<<(uint(int32(16))%32)
	goto L155
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 4))) = v591 + int32(3)
	v608 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 1, 2))))
	v623 = v608
	goto L155
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 4))) = v591 + int32(1)
	v623 = int32(-1)
	goto L155
L163:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v626
	goto L18
}
