package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_GeneratePublicDh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v252 int64
	_ = v252
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int64
	_ = v285
	var v286 int64
	_ = v286
	var v288 int64
	_ = v288
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int64
	_ = v295
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v392 int32
	_ = v392
	var v398 int32
	_ = v398
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v447 int32
	_ = v447
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v490 int32
	_ = v490
	var v495 int32
	_ = v495
	var v501 int32
	_ = v501
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v527 int32
	_ = v527
	var v533 int32
	_ = v533
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v570 int32
	_ = v570
	var v581 int32
	_ = v581
	var v592 int32
	_ = v592
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v621 int32
	_ = v621
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v643 int32
	_ = v643
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v665 int32
	_ = v665
	var v675 int32
	_ = v675
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v684 int32
	_ = v684
	var v692 int32
	_ = v692
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v746 int32
	_ = v746
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v757 int32
	_ = v757
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v772 int32
	_ = v772
	var v776 int32
	_ = v776
	var v785 int32
	_ = v785
	v6 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(4128)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if l0 == v6 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v9 + int32(4128)
	return v785
L2:
	;
	if base.Ui32(v11) < base.Ui32(v72) {
		goto L22
	} else {
		goto L23
	}
L3:
	;
	v72 = int32(0)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v18 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v72 = (v62 + int32(7)) >> (uint(int32(3)) % 32)
	goto L2
L7:
	;
	v62 = v6
	goto L6
L8:
	;
	goto L9
L9:
	;
	v30 = v18<<(uint(int32(2))%32) + l0 + int32(4)
	v32 = v18 << (uint(int32(5)) % 32)
	v33 = v18 + int32(1)
	goto L11
L10:
	;
	if base.Ui32(v34) <= base.Ui32(int32(65535)) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v34 != 0 {
		goto L10
	} else {
		goto L13
	}
L12:
	;
	v62 = int32(0)
	goto L6
L13:
	;
	v40 = v33 - int32(1)
	if int32(2) <= v40 {
		v30 = v30 - int32(4)
		v32 = v32 - int32(32)
		v33 = v40
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	v62 = v32 - base.I32_clz(v34)
	goto L6
L16:
	;
	goto L17
L17:
	;
	if v34 < int32(0) {
		v62 = v32
		goto L6
	} else {
		goto L18
	}
L18:
	;
	v51 = v34
	v52 = v32
	goto L19
L19:
	;
	v54 = int32(1)
	v55 = v52 - v54
	v57 = v51 << (uint(v54) % 32)
	if int32(0) <= v57 {
		v51 = v57
		v52 = v55
		goto L19
	} else {
		goto L21
	}
L20:
	;
	v62 = v55
	goto L6
L21:
	;
	goto L20
L22:
	;
	v785 = int32(-234)
	goto L1
L23:
	;
	goto L24
L24:
	;
	v76 = v9 + int32(2064)
	if v76 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L45
L26:
	;
	v81 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 2))) = uint16(v81)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))) = v81
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 1))) = uint8(v81)
	v87 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 2, 2))) = uint16(v87)
	goto L28
L27:
	;
	goto L28
L28:
	;
	if v9 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v89 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v89)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v89
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 1))) = uint8(v89)
	v95 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 2))) = uint16(v95)
	goto L31
L30:
	;
	goto L31
L31:
	;
	goto L33
L33:
	;
	goto L34
L34:
	;
	goto L36
L36:
	;
	goto L37
L37:
	;
	goto L39
L39:
	;
	goto L40
L40:
	;
	goto L42
L42:
	;
	goto L43
L43:
	;
	goto L25
L45:
	;
	goto L46
L46:
	;
	v133 = v9 + int32(2064)
	v140 = m.G0
	v142 = v140 - int32(16)
	v143 = int32(-98)
	if v133 == int32(0) {
		v326 = v143
		goto L49
	} else {
		goto L50
	}
L47:
	;
	if v9 != 0 {
		goto L155
	} else {
		goto L156
	}
L48:
	;
	if v326 != 0 {
		v678 = int32(-111)
		goto L47
	} else {
		goto L77
	}
L49:
	;
	goto L48
L50:
	;
	if l2 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v147 = l1
	goto L53
L52:
	;
	v147 = int32(1)
	goto L53
L53:
	;
	if v147 == int32(0) {
		v326 = v143
		goto L49
	} else {
		goto L54
	}
L54:
	;
	v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 2, 2))))
	if base.Ui32(v150<<(uint(int32(2))%32)) < base.Ui32(l2) {
		v326 = v143
		goto L49
	} else {
		goto L55
	}
L55:
	;
	v155 = l2 + int32(3)
	v157 = int32(base.Ui32(v155) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 2))) = uint16(v157)
	v160 = l2 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l2) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v168 = v155
	v172 = v9 + int32(2072)
	goto L59
L57:
	;
	v202 = v160
	goto L58
L58:
	;
	v206 = int32(0)
	if v206 <= v202 {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v168-int32(7))), 0, 4)))
	v183 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = int32(base.Ui32((v177^base.I32_rotr(v177, int32(16)))&int32(-16711936))>>(uint(v183)%32)) ^ base.I32_rotr(v177, v183)
	v189 = int32(4)
	v192 = v168 - v189
	if base.Ui32(int32(6)) < base.Ui32(v192) {
		v168 = v192
		v172 = v172 + v189
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v202 = v192 - int32(4)
	goto L58
L61:
	;
	goto L60
L62:
	;
	v210 = v9 + int32(2072)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+v157<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v202 - int32(1) {
	case 0:
		goto L66
	case 1:
		goto L67
	default:
		goto L65
	}
L63:
	;
	v235 = v157
	goto L64
L64:
	;
	v236 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 14, 2))) = uint16(v236)
	v239 = v235 & v236
	if v239 == int32(0) {
		v319 = v206
		goto L68
	} else {
		goto L69
	}
L65:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+v160)), 0, 1))) = uint8(v231)
	v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 2))))
	v235 = v233
	goto L64
L66:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v210-int32(2))), 0, 1))) = uint8(v228)
	goto L65
L67:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v210-int32(3))), 0, 1))) = uint8(v223)
	goto L66
L68:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 2))) = uint16(v319)
	v326 = int32(0)
	goto L49
L69:
	;
	if v235&int32(1) != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 14, 2))))
	v248 = v239 - int32(1)
	v252 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(2072)+v248<<(uint(int32(2))%32))), 0, 4))))
	v258 = v244 & base.I32_wrap_i64(int64(base.Ui64(v252-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 14, 2))) = uint16(v258)
	v260 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 14, 2))))
	v262 = v248
	v263 = v260 + v235
	goto L72
L71:
	;
	v262 = v239
	v263 = v235
	goto L72
L72:
	;
	if v235&int32(65535) == int32(1) {
		v319 = v263
		goto L68
	} else {
		goto L73
	}
L73:
	;
	v268 = int32(2)
	v276 = v133 + v262<<(uint(v268)%32)
	v278 = v262 + v268
	v280 = v263
	goto L74
L74:
	;
	v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 14, 2))))
	v285 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+int32(4))), 0, 4))))
	v286 = int64(1)
	v288 = int64(32)
	v291 = v282 & base.I32_wrap_i64(int64(base.Ui64(v285-v286)>>(uint(v288)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 14, 2))) = uint16(v291)
	v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 14, 2))))
	v294 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 14, 2))))
	v295 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4))))
	v301 = v294 & base.I32_wrap_i64(int64(base.Ui64(v295-v286)>>(uint(v288)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 14, 2))) = uint16(v301)
	v305 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 14, 2))))
	v307 = v305 + (v293 + v280)
	v308 = int32(2)
	v309 = v278 - v308
	if v308 < v309 {
		v276 = v276 - int32(8)
		v278 = v309
		v280 = v307
		goto L74
	} else {
		goto L76
	}
L75:
	;
	v319 = v307
	goto L68
L76:
	;
	goto L75
L77:
	;
	v334 = l0 + int32(2060)
	v336 = v9 + int32(2064)
	v338 = int32(-98)
	if v334 == int32(0) {
		v349 = v338
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if v349 != 0 {
		v678 = int32(-112)
		goto L47
	} else {
		goto L84
	}
L79:
	;
	goto L78
L80:
	;
	if v336 == int32(0) {
		v349 = v338
		goto L79
	} else {
		goto L81
	}
L81:
	;
	if l0 == int32(0) {
		v349 = v338
		goto L79
	} else {
		goto L82
	}
L82:
	;
	if v9 == int32(0) {
		v349 = v338
		goto L79
	} else {
		goto L83
	}
L83:
	;
	v347 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 2))))
	v348 = F_sp_exptmod_ex(m, v334, v336, v347, l0, v9)
	mBase = m.M
	v349 = v348
	goto L79
L84:
	;
	v351 = int32(0)
	v363 = int32(-98)
	if v9 == v351 {
		v592 = v363
		goto L86
	} else {
		goto L87
	}
L85:
	;
	if v614 != 0 {
		v678 = int32(-113)
		goto L47
	} else {
		goto L133
	}
L86:
	;
	v614 = v592
	goto L85
L87:
	;
	v366 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	if v366 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	if l3 == int32(0) {
		v592 = v363
		goto L86
	} else {
		goto L104
	}
L89:
	;
	v430 = v351
	goto L88
L90:
	;
	goto L91
L91:
	;
	v380 = v366 << (uint(int32(5)) % 32)
	v381 = v366 + int32(1)
	v382 = v366<<(uint(int32(2))%32) + v9 + int32(4)
	goto L93
L92:
	;
	if base.Ui32(v392) <= base.Ui32(int32(65535)) {
		goto L97
	} else {
		goto L98
	}
L93:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4)))
	if v392 != 0 {
		goto L92
	} else {
		goto L95
	}
L94:
	;
	v430 = int32(0)
	goto L88
L95:
	;
	v398 = v381 - int32(1)
	if int32(2) <= v398 {
		v380 = v380 - int32(32)
		v381 = v398
		v382 = v382 - int32(4)
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v430 = v380 - base.I32_clz(v392)
	goto L88
L98:
	;
	goto L99
L99:
	;
	if v392 < int32(0) {
		v430 = v380
		goto L88
	} else {
		goto L100
	}
L100:
	;
	v410 = v380
	v413 = v392
	goto L101
L101:
	;
	v422 = int32(1)
	v423 = v410 - v422
	v425 = v413 << (uint(v422) % 32)
	if int32(0) <= v425 {
		v410 = v423
		v413 = v425
		goto L101
	} else {
		goto L103
	}
L102:
	;
	v430 = v423
	goto L88
L103:
	;
	goto L102
L104:
	;
	v447 = (v430 + int32(7)) >> (uint(int32(3)) % 32)
	if v447 < int32(0) {
		v592 = v363
		goto L86
	} else {
		goto L105
	}
L105:
	;
	if v447 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	v581 = int32(0)
	if v570 == v581 {
		v592 = v581
		goto L86
	} else {
		goto L132
	}
L107:
	;
	if v447 != 0 {
		v570 = v447
		goto L106
	} else {
		goto L131
	}
L108:
	;
	if v366 == int32(0) {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v447-int32(1))), 0, 1))) = uint8(v458)
	v461 = int32(base.Ui32(v458) >> (uint(int32(8)) % 32))
	v462 = int32(2)
	v465 = int32(base.Ui32(v447+v462) >> (uint(v462) % 32))
	if v465 != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v557 = int32(-98)
	if v547 != 0 {
		goto L125
	} else {
		goto L126
	}
L111:
	;
	v474 = int32(0)
	v478 = v474
	v480 = v461
	v481 = v458
	v482 = v474
	v484 = int32(-1)
	v485 = l3 - int32(5)
	goto L114
L112:
	;
	v533 = v461
	goto L113
L113:
	;
	v547 = v533
	v549 = v465
	goto L110
L114:
	;
	v490 = v447 + v485
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490+int32(3))), 0, 1))) = uint8(v480)
	v495 = int32(base.Ui32(v481) >> (uint(int32(16)) % 32))
	if v478 == v447-int32(2) {
		v547 = v495
		v549 = v482
		goto L110
	} else {
		goto L116
	}
L115:
	;
	v533 = v527
	goto L113
L116:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490+int32(2))), 0, 1))) = uint8(v495)
	v501 = int32(base.Ui32(v481) >> (uint(int32(24)) % 32))
	if base.Ui32(v447+v484) < base.Ui32(int32(3)) {
		v547 = v501
		v549 = v482
		goto L110
	} else {
		goto L117
	}
L117:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490+int32(1))), 0, 1))) = uint8(v501)
	if v478 == v447-int32(4) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v547 = int32(0)
	v549 = v482
	goto L110
L119:
	;
	goto L120
L120:
	;
	v511 = v482 + int32(1)
	v512 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	if base.Ui32(v512) <= base.Ui32(v511) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v570 = v447 - v478 - int32(4)
	goto L106
L122:
	;
	goto L123
L123:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478+(v9+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 1))) = uint8(v518)
	v520 = int32(4)
	v527 = int32(base.Ui32(v518) >> (uint(int32(8)) % 32))
	if v511 != v465 {
		v478 = v478 + v520
		v480 = v527
		v481 = v518
		v482 = v511
		v484 = v484 - v520
		v485 = v485 - v520
		goto L114
	} else {
		goto L124
	}
L124:
	;
	goto L115
L125:
	;
	v560 = v557
	goto L127
L126:
	;
	v560 = int32(0)
	goto L127
L127:
	;
	v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	if base.Ui32(v549) < base.Ui32(v561-int32(1)) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v565 = v557
	goto L130
L129:
	;
	v565 = v560
	goto L130
L130:
	;
	v614 = v565
	goto L85
L131:
	;
	v614 = int32(0)
	goto L85
L132:
	;
	base.MemoryFill(m, l3, int32(0), v570)
	v592 = v581
	goto L86
L133:
	;
	v615 = int32(0)
	if v9 == v615 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v675
	v678 = int32(0)
	goto L47
L135:
	;
	v675 = int32(0)
	goto L134
L136:
	;
	goto L137
L137:
	;
	v621 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	if v621 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	v675 = (v665 + int32(7)) >> (uint(int32(3)) % 32)
	goto L134
L139:
	;
	v665 = v615
	goto L138
L140:
	;
	goto L141
L141:
	;
	v633 = v621<<(uint(int32(2))%32) + v9 + int32(4)
	v635 = v621 << (uint(int32(5)) % 32)
	v636 = v621 + int32(1)
	goto L143
L142:
	;
	if base.Ui32(v637) <= base.Ui32(int32(65535)) {
		goto L147
	} else {
		goto L148
	}
L143:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 4)))
	if v637 != 0 {
		goto L142
	} else {
		goto L145
	}
L144:
	;
	v665 = int32(0)
	goto L138
L145:
	;
	v643 = v636 - int32(1)
	if int32(2) <= v643 {
		v633 = v633 - int32(4)
		v635 = v635 - int32(32)
		v636 = v643
		goto L143
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	v665 = v635 - base.I32_clz(v637)
	goto L138
L148:
	;
	goto L149
L149:
	;
	if v637 < int32(0) {
		v665 = v635
		goto L138
	} else {
		goto L150
	}
L150:
	;
	v654 = v637
	v655 = v635
	goto L151
L151:
	;
	v657 = int32(1)
	v658 = v655 - v657
	v660 = v654 << (uint(v657) % 32)
	if int32(0) <= v660 {
		v654 = v660
		v655 = v658
		goto L151
	} else {
		goto L153
	}
L152:
	;
	v665 = v658
	goto L138
L153:
	;
	goto L152
L154:
	;
	v700 = v9 + int32(2064)
	if v700 != 0 {
		goto L162
	} else {
		goto L163
	}
L155:
	;
	v680 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	if v680 == int32(0) {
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
	v692 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v692)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v692
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 1))) = uint8(v692)
	goto L157
L159:
	;
	v684 = v680 << (uint(int32(2)) % 32)
	if v684 == int32(0) {
		goto L158
	} else {
		goto L160
	}
L160:
	;
	base.MemoryFill(m, v9+int32(8), int32(0), v684)
	goto L158
L161:
	;
	v785 = v678
	goto L1
L162:
	;
	v704 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 2, 2))))
	v706 = v704 << (uint(int32(2)) % 32)
	v707 = base.AtomicFence(m)
	v709 = v9 + int32(2072)
	if v709&int32(3) == int32(0) {
		v752 = v706
		v753 = v709
		goto L166
	} else {
		goto L167
	}
L163:
	;
	goto L164
L164:
	;
	goto L161
L165:
	;
	v776 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 2))) = uint16(v776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 8, 4))) = v776
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 4, 1))) = uint8(v776)
	goto L164
L166:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v752) {
		goto L178
	} else {
		goto L179
	}
L167:
	;
	if v704 == int32(0) {
		goto L165
	} else {
		goto L168
	}
L168:
	;
	v716 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 8, 1))) = uint8(v716)
	v719 = v9 + int32(2073)
	if v719&int32(3) == v716 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v752 = v706 - int32(1)
	v753 = v719
	goto L166
L170:
	;
	goto L171
L171:
	;
	v726 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 9, 1))) = uint8(v726)
	v729 = v9 + int32(2074)
	if v729&int32(3) == v726 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v752 = v706 - int32(2)
	v753 = v729
	goto L166
L173:
	;
	goto L174
L174:
	;
	v736 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 10, 1))) = uint8(v736)
	v739 = v9 + int32(2075)
	if v739&int32(3) == v736 {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v752 = v706 - int32(3)
	v753 = v739
	goto L166
L176:
	;
	goto L177
L177:
	;
	v746 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 11, 1))) = uint8(v746)
	v752 = v706 - int32(4)
	v753 = v9 + int32(2076)
	goto L166
L178:
	;
	v757 = v752 & int32(-4)
	if v757 != 0 {
		goto L181
	} else {
		goto L182
	}
L179:
	;
	v763 = v752
	v764 = v753
	goto L180
L180:
	;
	if v763 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L181:
	;
	base.MemoryFill(m, v753, int32(0), v757)
	goto L183
L182:
	;
	goto L183
L183:
	;
	v763 = v752 & int32(3)
	v764 = v753 + v757
	goto L180
L184:
	;
	v772 = base.AtomicFence(m)
	goto L165
L185:
	;
	if v763 == int32(0) {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	base.MemoryFill(m, v764, int32(0), v763)
	goto L184
}
func F_GetCurveByOID(m *base.Module, l0 int32) int32 {
	var v15 int32
	_ = v15
	switch l0 - int32(2131000840) {
	case 0:
		return int32(25)
	case 1:
		return int32(24)
	case 2:
		v15 = int32(21)
		return v15
	default:
		if l0 != int32(1229554967) {
			v15 = int32(0)
			return v15
		} else {
			return int32(23)
		}
	}
}
func F_GetInputData(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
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
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v369 int32
	_ = v369
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 811, 1))))
	if v8&int32(64) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-323)
L2:
	;
	goto L3
L3:
	;
	v13 = int32(-328)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v16 = v14 - v15
	if v16 < int32(0) {
		v369 = v13
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return v369
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v20 = v19 - v16
	if v20 < int32(0) {
		v369 = v13
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if base.Ui32(l1) <= base.Ui32(v16) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	goto L9
L9:
	;
	v26 = l1 - v16
	if base.Ui32(v26) <= base.Ui32(v20) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	if v14 == v15 {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v28 = F_GrowInputBuffer(m, l0, l1, v16)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	if int32(0) <= v28 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	return int32(-125)
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = int32(0)
	v50 = int32(8388608)
	v54 = v16
	v55 = v26
	goto L19
L16:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v37 == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if v16 == int32(0) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	base.MemoryCopy(m, v42, v37+v42, v16)
	goto L15
L19:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v58 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v369 = int32(0)
	goto L4
L21:
	;
	if base.Ui32(v55) < base.Ui32(v354) {
		goto L172
	} else {
		goto L173
	}
L22:
	;
	return int32(-308)
L23:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	v62 = v61 + v54
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v64 = m.T0[v58].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v62, v55, v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L12
	} else {
		goto L24
	}
L24:
	;
	if int32(0) <= v64 {
		v354 = v64
		goto L21
	} else {
		goto L25
	}
L25:
	;
	if v64 != int32(-2) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v345 | v344
	goto L22
L27:
	;
	v344 = int32(16777216)
	goto L26
L28:
	;
	v333 = int32(-323)
	if v331 == v333 {
		goto L169
	} else {
		goto L170
	}
L29:
	;
	switch v64 + int32(6) {
	case 0, 2, 5:
		goto L22
	case 1:
		goto L27
	case 3:
		v344 = v50
		goto L26
	default:
		v331 = v64
		goto L28
	}
L30:
	;
	goto L31
L31:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 127, 1))))
	if v73&int32(4) == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	return int32(-323)
L33:
	;
	goto L34
L34:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v80 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	return int32(-323)
L36:
	;
	goto L37
L37:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v83&int32(64) != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	return int32(-323)
L39:
	;
	goto L40
L40:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v90 = m.T0[v89].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v62, v55, v88)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L12
	} else {
		goto L41
	}
L41:
	;
	if int32(0) <= v90 {
		v354 = v90
		goto L21
	} else {
		goto L42
	}
L42:
	;
	if v90 != int32(-2) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	switch v90 + int32(6) {
	case 0, 2, 5:
		goto L22
	case 1:
		goto L27
	case 3:
		v344 = v50
		goto L26
	default:
		v331 = v90
		goto L28
	}
L44:
	;
	goto L45
L45:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 127, 1))))
	if v99&int32(4) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	return int32(-323)
L47:
	;
	goto L48
L48:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v106 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	return int32(-323)
L50:
	;
	goto L51
L51:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v109&int32(64) != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	return int32(-323)
L53:
	;
	goto L54
L54:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v62, v55, v114)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L12
	} else {
		goto L55
	}
L55:
	;
	if int32(0) <= v116 {
		v354 = v116
		goto L21
	} else {
		goto L56
	}
L56:
	;
	if v116 != int32(-2) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	switch v116 + int32(6) {
	case 0, 2, 5:
		goto L22
	case 1:
		goto L27
	case 3:
		v344 = v50
		goto L26
	default:
		v331 = v116
		goto L28
	}
L58:
	;
	goto L59
L59:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 127, 1))))
	if v125&int32(4) == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	return int32(-323)
L61:
	;
	goto L62
L62:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v132 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	return int32(-323)
L64:
	;
	goto L65
L65:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v135&int32(64) != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	return int32(-323)
L67:
	;
	goto L68
L68:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v142 = m.T0[v141].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v62, v55, v140)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L12
	} else {
		goto L69
	}
L69:
	;
	if int32(0) <= v142 {
		v354 = v142
		goto L21
	} else {
		goto L70
	}
L70:
	;
	if v142 != int32(-2) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	switch v142 + int32(6) {
	case 0, 2, 5:
		goto L22
	case 1:
		goto L27
	case 3:
		v344 = v50
		goto L26
	default:
		v331 = v142
		goto L28
	}
L72:
	;
	goto L73
L73:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 127, 1))))
	if v151&int32(4) == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	return int32(-323)
L75:
	;
	goto L76
L76:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v158 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	return int32(-323)
L78:
	;
	goto L79
L79:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v161&int32(64) != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	return int32(-323)
L81:
	;
	goto L82
L82:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v62, v55, v166)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L12
	} else {
		goto L83
	}
L83:
	;
	if int32(0) <= v168 {
		v354 = v168
		goto L21
	} else {
		goto L84
	}
L84:
	;
	if v168 != int32(-2) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	switch v168 + int32(6) {
	case 0, 2, 5:
		goto L22
	case 1:
		goto L27
	case 3:
		v344 = v50
		goto L26
	default:
		v331 = v168
		goto L28
	}
L86:
	;
	goto L87
L87:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 127, 1))))
	if v177&int32(4) == int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	return int32(-323)
L89:
	;
	goto L90
L90:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v184 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	return int32(-323)
L92:
	;
	goto L93
L93:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v187&int32(64) != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	return int32(-323)
L95:
	;
	goto L96
L96:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v194 = m.T0[v193].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v62, v55, v192)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L12
	} else {
		goto L97
	}
L97:
	;
	if int32(0) <= v194 {
		v354 = v194
		goto L21
	} else {
		goto L98
	}
L98:
	;
	if v194 != int32(-2) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	switch v194 + int32(6) {
	case 0, 2, 5:
		goto L22
	case 1:
		goto L27
	case 3:
		v344 = v50
		goto L26
	default:
		v331 = v194
		goto L28
	}
L100:
	;
	goto L101
L101:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 127, 1))))
	if v203&int32(4) == int32(0) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	return int32(-323)
L103:
	;
	goto L104
L104:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v210 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	return int32(-323)
L106:
	;
	goto L107
L107:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v213&int32(64) != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	return int32(-323)
L109:
	;
	goto L110
L110:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v220 = m.T0[v219].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v62, v55, v218)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L12
	} else {
		goto L111
	}
L111:
	;
	if int32(0) <= v220 {
		v354 = v220
		goto L21
	} else {
		goto L112
	}
L112:
	;
	if v220 != int32(-2) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	switch v220 + int32(6) {
	case 0, 2, 5:
		goto L22
	case 1:
		goto L27
	case 3:
		v344 = v50
		goto L26
	default:
		v331 = v220
		goto L28
	}
L114:
	;
	goto L115
L115:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 127, 1))))
	if v229&int32(4) == int32(0) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	return int32(-323)
L117:
	;
	goto L118
L118:
	;
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v236 != 0 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	return int32(-323)
L120:
	;
	goto L121
L121:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v239&int32(64) != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	return int32(-323)
L123:
	;
	goto L124
L124:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v246 = m.T0[v245].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v62, v55, v244)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L12
	} else {
		goto L125
	}
L125:
	;
	if int32(0) <= v246 {
		v354 = v246
		goto L21
	} else {
		goto L126
	}
L126:
	;
	if v246 != int32(-2) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	switch v246 + int32(6) {
	case 0, 2, 5:
		goto L22
	case 1:
		goto L27
	case 3:
		v344 = v50
		goto L26
	default:
		v331 = v246
		goto L28
	}
L128:
	;
	goto L129
L129:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 127, 1))))
	if v255&int32(4) == int32(0) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	return int32(-323)
L131:
	;
	goto L132
L132:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v262 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	return int32(-323)
L134:
	;
	goto L135
L135:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v265&int32(64) != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	return int32(-323)
L137:
	;
	goto L138
L138:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v272 = m.T0[v271].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v62, v55, v270)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L12
	} else {
		goto L139
	}
L139:
	;
	if int32(0) <= v272 {
		v354 = v272
		goto L21
	} else {
		goto L140
	}
L140:
	;
	if v272 != int32(-2) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	switch v272 + int32(6) {
	case 0, 2, 5:
		goto L22
	case 1:
		goto L27
	case 3:
		v344 = v50
		goto L26
	default:
		v331 = v272
		goto L28
	}
L142:
	;
	goto L143
L143:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 127, 1))))
	if v281&int32(4) == int32(0) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	return int32(-323)
L145:
	;
	goto L146
L146:
	;
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v288 != 0 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	return int32(-323)
L148:
	;
	goto L149
L149:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v291&int32(64) != 0 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	return int32(-323)
L151:
	;
	goto L152
L152:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v298 = m.T0[v297].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v62, v55, v296)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L12
	} else {
		goto L153
	}
L153:
	;
	if int32(0) <= v298 {
		v354 = v298
		goto L21
	} else {
		goto L154
	}
L154:
	;
	if v298 != int32(-2) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	switch v298 + int32(6) {
	case 0, 2, 5:
		goto L22
	case 1:
		goto L27
	case 3:
		v344 = v50
		goto L26
	default:
		v331 = v298
		goto L28
	}
L156:
	;
	goto L157
L157:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 127, 1))))
	if v307&int32(4) == int32(0) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	return int32(-323)
L159:
	;
	goto L160
L160:
	;
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v314 != 0 {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	return int32(-323)
L162:
	;
	goto L163
L163:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v317&int32(64) != 0 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	return int32(-323)
L165:
	;
	goto L166
L166:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v324 = m.T0[v323].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v62, v55, v322)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L12
	} else {
		goto L167
	}
L167:
	;
	if int32(0) <= v324 {
		v354 = v324
		goto L21
	} else {
		goto L168
	}
L168:
	;
	switch v324 + int32(6) {
	case 0, 2, 5:
		goto L22
	case 1:
		goto L27
	case 3:
		v344 = v50
		goto L26
	case 4:
		v369 = int32(-323)
		goto L4
	default:
		v331 = v324
		goto L28
	}
L169:
	;
	v337 = v333
	goto L171
L170:
	;
	v337 = int32(-308)
	goto L171
L171:
	;
	return v337
L172:
	;
	return int32(-376)
L173:
	;
	goto L174
L174:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v359 = v358 + v354
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v359
	if base.Ui32(v359) < base.Ui32(l1) {
		v54 = v359
		v55 = v55 - v354
		goto L19
	} else {
		goto L175
	}
L175:
	;
	goto L20
}
func F_GetLength(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v181 int32
	_ = v181
	v5 = int32(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v5
	v16 = int32(-132)
	v18 = v13 + int32(1)
	if base.Ui32(l3) < base.Ui32(v18) {
		v181 = v16
		return v181
	} else {
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v13)), 0, 1))))
		v22 = base.I32_extend8_s(v21)
		if int32(0) <= v22 {
			v158 = v21
			v161 = v18
			if base.Ui32(l3) < base.Ui32(v158+v161) {
				v181 = int32(-132)
				return v181
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v161
				if v158 == int32(0) {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v158
					v181 = v158
					return v181
				}
			}
		} else {
			v26 = v21 & int32(127)
			if v22 != int32(-128) {
				if v26 == int32(1) {
					v47 = v13 + int32(2)
					if base.Ui32(l3) < base.Ui32(v47) {
						v181 = v16
						return v181
					} else {
						v49 = int32(128)
						v50 = v47
						v51 = int32(3)
						v52 = v21 & v51
						if base.Ui32(v51) <= base.Ui32(v26-int32(1)) {
							v59 = v21 & int32(124)
							v62 = v13 + v59 + int32(1)
							v67 = v59
							for {
								v76 = v67 - int32(4)
								if v76 != 0 {
									v67 = v76
									continue
								} else {
									break
								}
								break
							}
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v62-int32(4))), 0, 4)))
							v86 = int32(8)
							v90 = int32(base.Ui32((v80^base.I32_rotr(v80, int32(16)))&int32(-16711936))>>(uint(v86)%32)) ^ base.I32_rotr(v80, v86)
							if v52 == int32(0) {
								v130 = v90
							} else {
								v97 = v90
								v100 = v62
								v110 = v97
								v111 = l0 + v100
								v112 = v52
								for {
									v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
									v121 = v118 | v110<<(uint(int32(8))%32)
									v122 = int32(1)
									v125 = v112 - v122
									if v125 != 0 {
										v110 = v121
										v111 = v111 + v122
										v112 = v125
										continue
									} else {
										break
									}
									break
								}
								v130 = v121
							}
						} else {
							v97 = int32(0)
							v100 = v18
							v110 = v97
							v111 = l0 + v100
							v112 = v52
							for {
								v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
								v121 = v118 | v110<<(uint(int32(8))%32)
								v122 = int32(1)
								v125 = v112 - v122
								if v125 != 0 {
									v110 = v121
									v111 = v111 + v122
									v112 = v125
									continue
								} else {
									break
								}
								break
							}
							v130 = v121
						}
						v142 = v130
						v145 = v50
						v148 = v49
						v150 = int32(-140)
						if v142 < int32(0) {
							v181 = v150
							return v181
						} else {
							if base.Ui32(v142) < base.Ui32(v148) {
								v181 = v150
								return v181
							} else {
								v158 = v142
								v161 = v145
								if base.Ui32(l3) < base.Ui32(v158+v161) {
									v181 = int32(-132)
									return v181
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v161
									if v158 == int32(0) {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v158
										v181 = v158
										return v181
									}
								}
							}
						}
					}
				} else {
					if base.Ui32(int32(4)) < base.Ui32(v26) {
						return int32(-140)
					} else {
						v41 = int32(1) << (uint(v26<<(uint(int32(3))%32)-int32(8)) % 32)
						v42 = v18 + v26
						if base.Ui32(l3) < base.Ui32(v42) {
							v181 = v16
							return v181
						} else {
							if v26 != 0 {
								v49 = v41
								v50 = v42
								v51 = int32(3)
								v52 = v21 & v51
								if base.Ui32(v51) <= base.Ui32(v26-int32(1)) {
									v59 = v21 & int32(124)
									v62 = v13 + v59 + int32(1)
									v67 = v59
									for {
										v76 = v67 - int32(4)
										if v76 != 0 {
											v67 = v76
											continue
										} else {
											break
										}
										break
									}
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v62-int32(4))), 0, 4)))
									v86 = int32(8)
									v90 = int32(base.Ui32((v80^base.I32_rotr(v80, int32(16)))&int32(-16711936))>>(uint(v86)%32)) ^ base.I32_rotr(v80, v86)
									if v52 == int32(0) {
										v130 = v90
									} else {
										v97 = v90
										v100 = v62
										v110 = v97
										v111 = l0 + v100
										v112 = v52
										for {
											v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
											v121 = v118 | v110<<(uint(int32(8))%32)
											v122 = int32(1)
											v125 = v112 - v122
											if v125 != 0 {
												v110 = v121
												v111 = v111 + v122
												v112 = v125
												continue
											} else {
												break
											}
											break
										}
										v130 = v121
									}
								} else {
									v97 = int32(0)
									v100 = v18
									v110 = v97
									v111 = l0 + v100
									v112 = v52
									for {
										v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
										v121 = v118 | v110<<(uint(int32(8))%32)
										v122 = int32(1)
										v125 = v112 - v122
										if v125 != 0 {
											v110 = v121
											v111 = v111 + v122
											v112 = v125
											continue
										} else {
											break
										}
										break
									}
									v130 = v121
								}
								v142 = v130
								v145 = v50
								v148 = v49
							} else {
								v142 = int32(0)
								v145 = v18
								v148 = v41
							}
							v150 = int32(-140)
							if v142 < int32(0) {
								v181 = v150
								return v181
							} else {
								if base.Ui32(v142) < base.Ui32(v148) {
									v181 = v150
									return v181
								} else {
									v158 = v142
									v161 = v145
									if base.Ui32(l3) < base.Ui32(v158+v161) {
										v181 = int32(-132)
										return v181
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v161
										if v158 == int32(0) {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v158
											v181 = v158
											return v181
										}
									}
								}
							}
						}
					}
				}
			} else {
				v41 = v5
				v42 = v18 + v26
				if base.Ui32(l3) < base.Ui32(v42) {
					v181 = v16
					return v181
				} else {
					if v26 != 0 {
						v49 = v41
						v50 = v42
						v51 = int32(3)
						v52 = v21 & v51
						if base.Ui32(v51) <= base.Ui32(v26-int32(1)) {
							v59 = v21 & int32(124)
							v62 = v13 + v59 + int32(1)
							v67 = v59
							for {
								v76 = v67 - int32(4)
								if v76 != 0 {
									v67 = v76
									continue
								} else {
									break
								}
								break
							}
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v62-int32(4))), 0, 4)))
							v86 = int32(8)
							v90 = int32(base.Ui32((v80^base.I32_rotr(v80, int32(16)))&int32(-16711936))>>(uint(v86)%32)) ^ base.I32_rotr(v80, v86)
							if v52 == int32(0) {
								v130 = v90
							} else {
								v97 = v90
								v100 = v62
								v110 = v97
								v111 = l0 + v100
								v112 = v52
								for {
									v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
									v121 = v118 | v110<<(uint(int32(8))%32)
									v122 = int32(1)
									v125 = v112 - v122
									if v125 != 0 {
										v110 = v121
										v111 = v111 + v122
										v112 = v125
										continue
									} else {
										break
									}
									break
								}
								v130 = v121
							}
						} else {
							v97 = int32(0)
							v100 = v18
							v110 = v97
							v111 = l0 + v100
							v112 = v52
							for {
								v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
								v121 = v118 | v110<<(uint(int32(8))%32)
								v122 = int32(1)
								v125 = v112 - v122
								if v125 != 0 {
									v110 = v121
									v111 = v111 + v122
									v112 = v125
									continue
								} else {
									break
								}
								break
							}
							v130 = v121
						}
						v142 = v130
						v145 = v50
						v148 = v49
					} else {
						v142 = int32(0)
						v145 = v18
						v148 = v41
					}
					v150 = int32(-140)
					if v142 < int32(0) {
						v181 = v150
						return v181
					} else {
						if base.Ui32(v142) < base.Ui32(v148) {
							v181 = v150
							return v181
						} else {
							v158 = v142
							v161 = v145
							if base.Ui32(l3) < base.Ui32(v158+v161) {
								v181 = int32(-132)
								return v181
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v161
								if v158 == int32(0) {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v158
									v181 = v158
									return v181
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_get_digits(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v78 int32
	_ = v78
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v11 = v9 + int32(2)
	if base.Ui32(l3) < base.Ui32(v11) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v78
L2:
	;
	v13 = l3
	goto L4
L3:
	;
	v13 = v11
	goto L4
L4:
	;
	if base.Ui32(v13) <= base.Ui32(v9) {
		v78 = int32(0)
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v18)), 1, 1))))
	if v20&int32(4) == int32(0) {
		v78 = int32(1)
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v27 = base.I32_extend8_s(v16) - int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v27
	v30 = v9 + int32(1)
	if base.Ui32(v13) <= base.Ui32(v30) {
		v61 = v30
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v61
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v66 + int32(1)
	v78 = int32(0)
	goto L1
L8:
	;
	v35 = v30
	v38 = v27
	goto L9
L9:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v41)), 1, 1))))
	if v43&int32(4) == int32(0) {
		v61 = v35
		goto L7
	} else {
		goto L11
	}
L10:
	;
	v61 = v13
	goto L7
L11:
	;
	v53 = base.I32_extend8_s(v39) + v38*int32(10) - int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v53
	v56 = v35 + int32(1)
	if v56 != v13 {
		v35 = v56
		v38 = v53
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
}
func F_get_microseconds(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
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
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	v6 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v14 = v12 + int32(6)
	if base.Ui32(l4) < base.Ui32(v14) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v92 = v91 - v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v92
	if base.Ui32(v92) <= base.Ui32(int32(5)) {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v16 = l4
	goto L4
L3:
	;
	v16 = v14
	goto L4
L4:
	;
	if base.Ui32(v16) <= base.Ui32(v12) {
		v85 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v21 = v19 + int32(1)
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v22)), 0, 1))))
	if v24&int32(4) != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v29 = base.I32_extend8_s(v22) - int32(48)
	v31 = v12 + int32(1)
	if base.Ui32(v16) <= base.Ui32(v31) {
		v65 = v29
		v66 = v31
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v76 | int32(1)
	v85 = v6
	goto L1
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v66
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v72 + int32(1)
	v85 = v65
	goto L1
L10:
	;
	v38 = v29
	v39 = v31
	goto L11
L11:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v44)), 0, 1))))
	if v46&int32(4) == int32(0) {
		v65 = v38
		v66 = v39
		goto L9
	} else {
		goto L13
	}
L12:
	;
	v65 = v56
	v66 = v16
	goto L9
L13:
	;
	v56 = base.I32_extend8_s(v44) + v38*int32(10) - int32(48)
	v58 = v39 + int32(1)
	if v58 != v16 {
		v38 = v56
		v39 = v58
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v12-v96)<<(uint(int32(3))%32)+int32(18548240))), 0, 4)))
	v104 = v85 * v102
	goto L17
L16:
	;
	v104 = v85
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v104
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(l4) <= base.Ui32(v106) {
		v125 = v106
		goto L18
	} else {
		goto L19
	}
L18:
	;
	if base.Ui32(v125) < base.Ui32(l4) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v110)), 1, 1))))
	if v112&int32(4) == int32(0) {
		v125 = v106
		goto L18
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = base.I32_extend8_s(v108)*int32(100) - int32(4800)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v125 = v123
	goto L18
L21:
	;
	return
L22:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v136 = v125
	goto L26
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v125
	goto L21
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v152
	if v152 == v125 {
		goto L21
	} else {
		goto L30
	}
L26:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(1)+v142)), 0, 1))))
	if v144&int32(4) == int32(0) {
		v152 = v136
		goto L25
	} else {
		goto L28
	}
L27:
	;
	v152 = l4
	goto L25
L28:
	;
	v150 = v136 + int32(1)
	if v150 != l4 {
		v136 = v150
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v155 | int32(16)
	return
}
func F_getline(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v116 int32
	_ = v116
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
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v401 int32
	_ = v401
	v2 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v12 < v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v401
L2:
	;
	v75 = int32(0)
	goto L4
L3:
	;
	v20 = m.G1
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(4))), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v24 == v25&int32(-1073741825) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v77 = base.B2i32(v75 == int32(0))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916884, 0, 4)))
	if v79 != 0 {
		goto L22
	} else {
		goto L23
	}
L5:
	;
	v75 = v74
	goto L4
L6:
	;
	v74 = int32(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v32 = l0 + int32(72)
	v33 = int32(0)
	v35 = base.AtomicRmwCmpxchg32(m, v32, v33, v33, v24)
	if v35 == v33 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v74 = int32(1)
	goto L5
L10:
	;
	v38 = int32(0)
	v40 = v24 | int32(1073741824)
	v42 = base.AtomicRmwCmpxchg32(m, v32, v38, v38, v40)
	if v42 == v38 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v45 = v42
	goto L12
L12:
	;
	if v45&int32(1073741824) != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	goto L9
L14:
	;
	v61 = int32(0)
	v63 = base.AtomicRmwCmpxchg32(m, v32, v61, v61, v40)
	if v63 != 0 {
		v45 = v63
		goto L12
	} else {
		goto L20
	}
L15:
	;
	F___wait(m, v32, int32(0), v57)
	mBase = m.M
	goto L14
L16:
	;
	v57 = v45
	goto L15
L17:
	;
	goto L18
L18:
	;
	v53 = v45 | int32(1073741824)
	v55 = base.AtomicRmwCmpxchg32(m, v32, int32(0), v45, v53)
	if v55 != v45 {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v57 = v53
	goto L15
L20:
	;
	goto L13
L21:
	;
	v92 = v2
	v94 = v79
	v95 = v86
	goto L27
L22:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916888, 0, 4)))
	v86 = v81
	goto L21
L23:
	;
	goto L24
L24:
	;
	v83 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916888, 0, 4))) = v83
	v86 = v83
	goto L21
L25:
	;
	v401 = v391
	goto L1
L26:
	;
	v378 = l0 + int32(72)
	goto L122
L27:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v100 != v101 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v370 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324+v366)), 0, 1))) = uint8(v370)
	if v75 == int32(0) {
		v391 = v366
		goto L25
	} else {
		goto L120
	}
L29:
	;
	v104 = v101 - v100
	v105 = int32(0)
	if v100&int32(3) == v105 {
		goto L36
	} else {
		goto L37
	}
L30:
	;
	v258 = int32(0)
	v260 = int32(1)
	goto L31
L31:
	;
	v261 = v258 + v92
	if base.Ui32(v261) < base.Ui32(v95) {
		goto L70
	} else {
		goto L71
	}
L32:
	;
	if v251 != 0 {
		goto L66
	} else {
		goto L67
	}
L33:
	;
	v251 = int32(0)
	goto L32
L34:
	;
	v229 = v221
	v230 = v222
	goto L60
L35:
	;
	if v176 == int32(0) {
		goto L33
	} else {
		goto L51
	}
L36:
	;
	v174 = v100
	v175 = v104
	v176 = base.B2i32(v104 != v105)
	goto L35
L37:
	;
	if v104 == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	if v116 == int32(10) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v221 = v100
	v222 = v104
	goto L34
L40:
	;
	goto L41
L41:
	;
	v120 = int32(1)
	v121 = v104 - v120
	v122 = int32(0)
	v123 = base.B2i32(v121 != v122)
	v125 = v100 + v120
	if v125&int32(3) == v122 {
		v174 = v125
		v175 = v121
		v176 = v123
		goto L35
	} else {
		goto L42
	}
L42:
	;
	if v121 == int32(0) {
		v174 = v125
		v175 = v121
		v176 = v123
		goto L35
	} else {
		goto L43
	}
L43:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	if v132 == int32(10) {
		v221 = v125
		v222 = v121
		goto L34
	} else {
		goto L44
	}
L44:
	;
	v136 = int32(2)
	v137 = v104 - v136
	v138 = int32(0)
	v139 = base.B2i32(v137 != v138)
	v141 = v100 + v136
	if v141&int32(3) == v138 {
		v174 = v141
		v175 = v137
		v176 = v139
		goto L35
	} else {
		goto L45
	}
L45:
	;
	if v137 == int32(0) {
		v174 = v141
		v175 = v137
		v176 = v139
		goto L35
	} else {
		goto L46
	}
L46:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
	if v148 == int32(10) {
		v221 = v141
		v222 = v137
		goto L34
	} else {
		goto L47
	}
L47:
	;
	v152 = int32(3)
	v153 = v104 - v152
	v154 = int32(0)
	v155 = base.B2i32(v153 != v154)
	v157 = v100 + v152
	if v157&v152 == v154 {
		v174 = v157
		v175 = v153
		v176 = v155
		goto L35
	} else {
		goto L48
	}
L48:
	;
	if v153 == int32(0) {
		v174 = v157
		v175 = v153
		v176 = v155
		goto L35
	} else {
		goto L49
	}
L49:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
	if v164 == int32(10) {
		v221 = v157
		v222 = v153
		goto L34
	} else {
		goto L50
	}
L50:
	;
	v168 = int32(4)
	v171 = v104 - v168
	v174 = v100 + v168
	v175 = v171
	v176 = base.B2i32(v171 != int32(0))
	goto L35
L51:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	if v179 == int32(10) {
		v213 = v174
		v214 = v175
		goto L52
	} else {
		goto L53
	}
L52:
	;
	if v214 == int32(0) {
		goto L33
	} else {
		goto L59
	}
L53:
	;
	if base.Ui32(v175) < base.Ui32(int32(4)) {
		v213 = v174
		v214 = v175
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v192 = v174
	v193 = v175
	goto L55
L55:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	v197 = v196 ^ int32(168430090)
	v200 = int32(-2139062144)
	if (int32(16843008)-v197|v197)&v200 != v200 {
		v221 = v192
		v222 = v193
		goto L34
	} else {
		goto L57
	}
L56:
	;
	v213 = v205
	v214 = v207
	goto L52
L57:
	;
	v204 = int32(4)
	v205 = v192 + v204
	v207 = v193 - v204
	if base.Ui32(int32(3)) < base.Ui32(v207) {
		v192 = v205
		v193 = v207
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	v221 = v213
	v222 = v214
	goto L34
L60:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))))
	if int32(10) == v232 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L33
L62:
	;
	v251 = v229
	goto L32
L63:
	;
	goto L64
L64:
	;
	v234 = int32(1)
	v237 = v230 - v234
	if v237 != 0 {
		v229 = v229 + v234
		v230 = v237
		goto L60
	} else {
		goto L65
	}
L65:
	;
	goto L61
L66:
	;
	v255 = v251 - v100 + int32(1)
	goto L68
L67:
	;
	v255 = v104
	goto L68
L68:
	;
	v258 = v255
	v260 = base.B2i32(v251 == int32(0))
	goto L31
L69:
	;
	if v258 != 0 {
		goto L98
	} else {
		goto L99
	}
L70:
	;
	v323 = v95
	v324 = v94
	v325 = v100
	goto L69
L71:
	;
	goto L72
L72:
	;
	v264 = v261 + int32(2)
	if base.Ui32(v264) < base.Ui32(int32(1073741823)) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916888, 0, 4))) = v316
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916884, 0, 4))) = v317
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v323 = v316
	v324 = v317
	v325 = v322
	goto L69
L74:
	;
	v270 = int32(base.Ui32(v264) >> (uint(int32(1)) % 32))
	goto L76
L75:
	;
	v270 = int32(0)
	goto L76
L76:
	;
	if v260 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v272 = v270
	goto L79
L78:
	;
	v272 = int32(0)
	goto L79
L79:
	;
	v273 = v272 + v264
	v274 = F___wrap_realloc(m, v94, v273)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	return int32(0)
L81:
	;
	if v274 != 0 {
		v316 = v273
		v317 = v274
		goto L73
	} else {
		goto L82
	}
L82:
	;
	v278 = F___wrap_realloc(m, v94, v264)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L80
	} else {
		goto L83
	}
L83:
	;
	if v278 != 0 {
		v316 = v264
		v317 = v278
		goto L73
	} else {
		goto L84
	}
L84:
	;
	v280 = v95 - v92
	if v280 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	base.MemoryCopy(m, v92+v94, v282, v280)
	goto L87
L86:
	;
	goto L87
L87:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v284 + v280
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v287 | int32(32)
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v291 - int32(1) | v291
	if v77 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v300 = l0 + int32(72)
	goto L92
L89:
	;
	goto L90
L90:
	;
	v312 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4))) = int32(48)
	v401 = int32(-1)
	goto L1
L91:
	;
	goto L90
L92:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4)))
	v304 = int32(0)
	v306 = base.AtomicRmwCmpxchg32(m, v300, v304, v303, v304)
	if v303 != v306 {
		goto L92
	} else {
		goto L94
	}
L93:
	;
	if v303&int32(1073741824) != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	goto L93
L95:
	;
	F___wasilibc_futex_wake_wasix(m, v300, int32(1))
	mBase = m.M
	goto L97
L96:
	;
	goto L97
L97:
	;
	goto L91
L98:
	;
	base.MemoryCopy(m, v324+v92, v325, v258)
	goto L100
L99:
	;
	goto L100
L100:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v329 = v328 + v258
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v329
	if v260 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	goto L28
L102:
	;
	v366 = v261
	goto L101
L103:
	;
	goto L104
L104:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v333 != v329 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v352 = v261 + int32(1)
	if base.Ui32(v323) <= base.Ui32(v352) {
		goto L116
	} else {
		goto L117
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v329 + int32(1)
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 1))))
	v350 = v338
	goto L105
L107:
	;
	goto L108
L108:
	;
	v339 = F___uflow(m, l0)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L80
	} else {
		goto L109
	}
L109:
	;
	if v339 != int32(-1) {
		v350 = v339
		goto L105
	} else {
		goto L110
	}
L110:
	;
	if v261 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v343&int32(16) != 0 {
		v366 = v261
		goto L101
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	v347 = int32(-1)
	if v77 == int32(0) {
		v373 = v347
		goto L26
	} else {
		goto L115
	}
L114:
	;
	goto L113
L115:
	;
	v391 = v347
	goto L25
L116:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v356 = v354 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v356
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))) = uint8(v350)
	v92 = v261
	v94 = v324
	v95 = v323
	goto L27
L117:
	;
	goto L118
L118:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324+v261)), 0, 1))) = uint8(v350)
	if v350&int32(255) != int32(10) {
		v92 = v352
		v94 = v324
		v95 = v323
		goto L27
	} else {
		goto L119
	}
L119:
	;
	v366 = v352
	goto L101
L120:
	;
	v373 = v366
	goto L26
L121:
	;
	v391 = v373
	goto L25
L122:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4)))
	v382 = int32(0)
	v384 = base.AtomicRmwCmpxchg32(m, v378, v382, v381, v382)
	if v381 != v384 {
		goto L122
	} else {
		goto L124
	}
L123:
	;
	if v381&int32(1073741824) != 0 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	goto L123
L125:
	;
	F___wasilibc_futex_wake_wasix(m, v378, int32(1))
	mBase = m.M
	goto L127
L126:
	;
	goto L127
L127:
	;
	goto L121
}
func F_getopt_ull_limit_value(m *base.Module, l0 int64, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v50 int64
	_ = v50
	var v52 int64
	_ = v52
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	v10 = m.G0
	v12 = v10 - int32(528)
	m.G0 = v12
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
	v18 = base.B2i32(v14 != int64(0)) & base.B2i32(base.Ui64(v14) < base.Ui64(l0))
	if v18 != 0 {
		v19 = v14
	} else {
		v19 = l0
	}
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	switch v20&int32(63) - int32(4) {
	case 0:
		if base.Ui64(int64(4294967295)) < base.Ui64(v19) {
			v28 = int32(1)
		} else {
			v28 = v18
		}
		v29 = int64(4294967295)
		if base.Ui64(v29) <= base.Ui64(v19) {
			v32 = v29
		} else {
			v32 = v19
		}
		v41 = v32
		v42 = v28
	default:
		v41 = v19
		v42 = v18
	case 2:
		if base.Ui64(int64(4294967295)) < base.Ui64(v19) {
			v36 = int32(1)
		} else {
			v36 = v18
		}
		v37 = int64(4294967295)
		if base.Ui64(v37) <= base.Ui64(v19) {
			v40 = v37
		} else {
			v40 = v19
		}
		v41 = v40
		v42 = v36
	}
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if int32(2) <= v43 {
		v47 = base.I64_rem_u_s(v41, base.I64_extend_i32_u(v43))
		v49 = v41 - v47
	} else {
		v49 = v41
	}
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
	if base.Ui64(v50) < base.Ui64(v49) {
		v52 = v49
	} else {
		v52 = v50
	}
	if l2 != 0 {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(base.B2i32(l0 != v52))
		m.G0 = v12 + int32(528)
		return v52
	} else {
		if base.B2i32(base.Ui64(v49) < base.Ui64(v50))&base.B2i32(base.Ui64(l0) < base.Ui64(v50))|v42 == int32(0) {
			m.G0 = v12 + int32(528)
			return v52
		} else {
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v65 = v12 + int32(272)
			v67 = F_longlong10_to_str(m, l0, v65, int32(10))
			mBase = m.M
			v69 = v12 + int32(16)
			v71 = F_longlong10_to_str(m, v52, v69, int32(10))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v69
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v63
			m.T0[v62].(func(*base.Module, int32, int32, int32))(m, int32(1), int32(8509141), v12)
			mBase = m.M
			v80 = m.ExcPending
			if v80 != 0 {
				return int64(0)
			} else {
				m.G0 = v12 + int32(528)
				return v52
			}
		}
	}
}
func F_group_concat_key_cmp_with_order(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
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
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
	v15 = v8
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(1)
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 284, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v63 = v15 + int32(4)
	if base.Ui32(v63) < base.Ui32(v8+v7<<(uint(int32(2))%32)) {
		v15 = v63
		goto L4
	} else {
		goto L19
	}
L7:
	;
	return int32(0)
L8:
	;
	if v23 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 284, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v29 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 196, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	if v33 == int32(0) {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 576, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
	v43 = v37 - (v40 + v41)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 268, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32, int32, int32) int32)(m, v33, l1+v43, l2+v43)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L7
	} else {
		goto L14
	}
L14:
	;
	if v48 == int32(0) {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
	if v55 == int32(1) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v58 = v48
	goto L18
L17:
	;
	v58 = int32(0) - v48
	goto L18
L18:
	;
	return v58
L19:
	;
	goto L5
}
