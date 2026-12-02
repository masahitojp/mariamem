package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_MakeAnyCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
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
	var v73 int32
	_ = v73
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
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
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
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v287 int32
	_ = v287
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v375 int32
	_ = v375
	var v380 int64
	_ = v380
	var v382 int32
	_ = v382
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v434 int32
	_ = v434
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int64
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v482 int64
	_ = v482
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v494 int64
	_ = v494
	var v497 int32
	_ = v497
	var v498 int64
	_ = v498
	var v500 int64
	_ = v500
	var v505 int64
	_ = v505
	var v512 int32
	_ = v512
	var v513 int64
	_ = v513
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v583 int32
	_ = v583
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v607 int32
	_ = v607
	var v618 int32
	_ = v618
	var v621, v621__h uint64
	_, _ = v621, v621__h
	var v624 int32
	_ = v624
	var v635 int32
	_ = v635
	var v643, v643__h uint64
	_, _ = v643, v643__h
	var v655 int32
	_ = v655
	var v656 int64
	_ = v656
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v734 int32
	_ = v734
	var v738 int32
	_ = v738
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v756 int32
	_ = v756
	var v766 int32
	_ = v766
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v784 int32
	_ = v784
	var v796 int32
	_ = v796
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v817 int32
	_ = v817
	var v822 int32
	_ = v822
	var v824 int32
	_ = v824
	var v832 int32
	_ = v832
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v842 int32
	_ = v842
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v884 int32
	_ = v884
	var v887 int32
	_ = v887
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v910 int32
	_ = v910
	v10 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(720)
	m.G0 = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v10
	base.MemoryFill(m, v26+int32(16), v10, int32(640))
	if l3 != 0 {
		v42 = int32(10)
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v26 + int32(720)
	return v910
L2:
	;
	v910 = int32(-173)
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2220, 4))) = v42
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v44 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	if l4 != 0 {
		v42 = int32(12)
		goto L3
	} else {
		goto L5
	}
L5:
	;
	if l6 != 0 {
		v42 = int32(15)
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if l7 != 0 {
		v42 = int32(13)
		goto L3
	} else {
		goto L7
	}
L7:
	;
	if l8 == int32(0) {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v42 = int32(14)
	goto L3
L9:
	;
	v139 = l0 + int32(3380)
	v140 = F_strlen(m, v139)
	mBase = m.M
	if v140 != 0 {
		goto L47
	} else {
		goto L48
	}
L10:
	;
	if v128 < int32(0) {
		v910 = v128
		goto L1
	} else {
		goto L45
	}
L11:
	;
	v102 = F_strlen(m, l0+int32(2296))
	mBase = m.M
	if v102 != 0 {
		goto L35
	} else {
		goto L36
	}
L12:
	;
	v45 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v45
	v49 = l0 + int32(4)
	v51 = F_wc_RNG_GenerateBlock(m, l5, v49, v45)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	if v51 != 0 {
		v128 = v51
		v129 = int32(0)
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	v57 = v55 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v57)
	if v57 != 0 {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
	if v61 != 0 {
		v90 = int32(1)
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v91 = int32(16) - v90
	if v91 == int32(0) {
		goto L11
	} else {
		goto L34
	}
L18:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v63 != 0 {
		v90 = int32(2)
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 1))))
	if v65 != 0 {
		v90 = int32(3)
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v67 != 0 {
		v90 = int32(4)
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))))
	if v69 != 0 {
		v90 = int32(5)
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
	if v71 != 0 {
		v90 = int32(6)
		goto L17
	} else {
		goto L23
	}
L23:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v73 != 0 {
		v90 = int32(7)
		goto L17
	} else {
		goto L24
	}
L24:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v75 != 0 {
		v90 = int32(8)
		goto L17
	} else {
		goto L25
	}
L25:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	if v77 != 0 {
		v90 = int32(9)
		goto L17
	} else {
		goto L26
	}
L26:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v79 != 0 {
		v90 = int32(10)
		goto L17
	} else {
		goto L27
	}
L27:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 15, 1))))
	if v81 != 0 {
		v90 = int32(11)
		goto L17
	} else {
		goto L28
	}
L28:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v83 != 0 {
		v90 = int32(12)
		goto L17
	} else {
		goto L29
	}
L29:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
	if v85 != 0 {
		v90 = int32(13)
		goto L17
	} else {
		goto L30
	}
L30:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))))
	if v88 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v89 = int32(14)
	goto L33
L32:
	;
	v89 = int32(15)
	goto L33
L33:
	;
	v90 = v89
	goto L17
L34:
	;
	base.MemoryCopy(m, v49, v90+v49, v91)
	goto L11
L35:
	;
	v103 = int32(0)
	if base.Ui32(v102) < base.Ui32(int32(1085)) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2204, 4)))
	if v122 != 0 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	v108 = int32(-1)
	goto L40
L39:
	;
	v108 = v103
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 664, 4))) = v108
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 664, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 664, 4)))
	v136 = v110&v102 | (v112^int32(-1))&int32(1084)
	v137 = v103
	goto L9
L41:
	;
	v123 = int32(1116)
	goto L43
L42:
	;
	v123 = int32(32)
	goto L43
L43:
	;
	v125 = F_SetNameEx(m, int32(0), int32(360), l0+v123, v26)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L13
	} else {
		goto L44
	}
L44:
	;
	v128 = v125
	v129 = v125
	goto L10
L45:
	;
	v136 = v129
	v137 = int32(1)
	goto L9
L46:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2220, 4)))
	v165 = int32(0)
	v169 = m.G0
	v171 = v169 - int32(208)
	m.G0 = v171
	switch v164 - int32(10) {
	case 0:
		goto L59
	default:
		v246 = int32(-134)
		goto L56
	case 2:
		goto L58
	case 3:
		goto L57
	}
L47:
	;
	if base.Ui32(v140) < base.Ui32(int32(1085)) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	v159 = F_SetNameEx(m, int32(0), int32(360), l0+int32(1116), v26)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L13
	} else {
		goto L53
	}
L50:
	;
	v145 = int32(-1)
	goto L52
L51:
	;
	v145 = int32(0)
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 664, 4))) = v145
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 664, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 664, 4)))
	v163 = v147&v140 | (v149^int32(-1))&int32(1084)
	goto L46
L53:
	;
	if v159 < int32(0) {
		v910 = v159
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v163 = v159
	goto L46
L55:
	;
	if v246 < int32(0) {
		goto L90
	} else {
		goto L91
	}
L56:
	;
	m.G0 = v171 + int32(208)
	goto L55
L57:
	;
	v241 = F_wc_Ed25519PublicKeyToDer(m, l7, v165, v165, int32(1))
	mBase = m.M
	if v241 <= int32(0) {
		goto L87
	} else {
		goto L88
	}
L58:
	;
	v234 = int32(0)
	v235 = F_SetEccPublicKey(m, v165, l4, v165, int32(1), v234)
	mBase = m.M
	if v235 <= v234 {
		goto L84
	} else {
		goto L85
	}
L59:
	;
	v176 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 12, 4))) = v176
	if l3 == v176 {
		v212 = int32(-173)
		v213 = v176
		goto L60
	} else {
		goto L61
	}
L60:
	;
	goto L66
L61:
	;
	goto L63
L63:
	;
	goto L64
L64:
	;
	v186 = v171 + int32(16)
	base.MemoryFill(m, v186, int32(0), int32(180))
	v190 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 172, 1))) = uint8(v190)
	v192 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 113, 1))) = uint8(v192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 64, 4))) = int32(15937980)
	v196 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 68, 4))) = v196
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 192, 1))) = uint8(v190)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 164, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 184, 4))) = l3 + int32(2060)
	v210 = F_SizeASN_Items(m, int32(15938528), v186, v196, v171+int32(12))
	mBase = m.M
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 12, 4)))
	v212 = v210
	v213 = v211
	goto L60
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
	goto L73
L73:
	;
	goto L74
L74:
	;
	goto L75
L75:
	;
	if v212 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v228 = v212
	goto L80
L79:
	;
	v228 = v213
	goto L80
L80:
	;
	if v228 <= int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v231 = int32(-134)
	goto L83
L82:
	;
	v231 = v228
	goto L83
L83:
	;
	v246 = v231
	goto L56
L84:
	;
	v238 = int32(-134)
	goto L86
L85:
	;
	v238 = v235
	goto L86
L86:
	;
	v246 = v238
	goto L56
L87:
	;
	v244 = int32(-134)
	goto L89
L88:
	;
	v244 = v241
	goto L89
L89:
	;
	v246 = v244
	goto L56
L90:
	;
	v910 = v246
	goto L1
L91:
	;
	goto L92
L92:
	;
	v252 = int32(0)
	v254 = F_EncodeExtensions(m, l0, v252, v252)
	mBase = m.M
	if v254 < v252 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v910 = v254
	goto L1
L94:
	;
	goto L95
L95:
	;
	v257 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 1))) = uint8(v257)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 33, 1))) = uint8(v257)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 148, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 104, 4))) = l0 + int32(4)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 1))) = uint8(v266)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 108, 4))) = v268
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v270 <= int32(1330348566) {
		goto L104
	} else {
		goto L105
	}
L96:
	;
	v330 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 193, 1))) = uint8(v330)
	if v137 != 0 {
		goto L123
	} else {
		goto L124
	}
L97:
	;
	v322 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 173, 1))) = uint8(v322)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 144, 4))) = v318
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 148, 4))) = v321
	goto L96
L98:
	;
	v318 = v316
	v321 = int32(8)
	goto L97
L99:
	;
	v316 = int32(15937953)
	goto L98
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 144, 4))) = int32(0)
	goto L96
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 144, 4))) = v307
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 148, 4))) = v308
	goto L96
L102:
	;
	v307 = int32(15937884)
	v308 = v287
	goto L101
L103:
	;
	v318 = int32(15937938)
	v321 = int32(7)
	goto L97
L104:
	;
	if v270 <= int32(1280016918) {
		goto L107
	} else {
		goto L108
	}
L105:
	;
	goto L106
L106:
	;
	v287 = int32(9)
	switch v270 - int32(2025223206) {
	case 0:
		v307 = int32(15937875)
		v308 = v287
		goto L101
	case 1:
		goto L102
	case 2:
		goto L115
	case 3:
		goto L118
	case 4, 5, 7:
		goto L100
	case 6:
		goto L119
	case 8:
		goto L117
	case 9:
		goto L116
	default:
		goto L120
	}
L107:
	;
	if v270 == int32(826901015) {
		goto L103
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	if v270 == int32(1280016919) {
		goto L99
	} else {
		goto L112
	}
L110:
	;
	if v270 != int32(1246462487) {
		goto L100
	} else {
		goto L111
	}
L111:
	;
	v316 = int32(15937969)
	goto L98
L112:
	;
	if v270 != int32(1296794135) {
		goto L100
	} else {
		goto L113
	}
L113:
	;
	v316 = int32(15937961)
	goto L98
L114:
	;
	v307 = int32(15937945)
	v308 = int32(8)
	goto L101
L115:
	;
	v307 = int32(15937929)
	v308 = v287
	goto L101
L116:
	;
	v307 = int32(15937920)
	v308 = v287
	goto L101
L117:
	;
	v307 = int32(15937911)
	v308 = v287
	goto L101
L118:
	;
	v307 = int32(15937902)
	v308 = v287
	goto L101
L119:
	;
	v307 = int32(15937893)
	v308 = v287
	goto L101
L120:
	;
	if v270 == int32(1330348567) {
		goto L114
	} else {
		goto L121
	}
L121:
	;
	if v270 != int32(2140104148) {
		goto L100
	} else {
		goto L122
	}
L122:
	;
	v318 = int32(15937977)
	v321 = int32(3)
	goto L97
L123:
	;
	v332 = int32(7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 212, 1))) = uint8(v332)
	v337 = int32(0)
	goto L125
L124:
	;
	v337 = l0 + int32(2296)
	goto L125
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 204, 4))) = v337
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2256, 4)))
	if v340 == int32(0) {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	if v140 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L127:
	;
	v380 = int64(64424509440)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 304, 8))) = v380
	v382 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 293, 1))) = uint8(v382)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 264, 8))) = v380
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 253, 1))) = uint8(v382)
	goto L126
L128:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2292, 4)))
	if v343 == int32(0) {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2224, 1))))
	if v346 == int32(23) {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2260, 1))))
	if v363 == int32(23) {
		goto L134
	} else {
		goto L135
	}
L131:
	;
	v349 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 273, 1))) = uint8(v349)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 248, 4))) = int32(13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 244, 4))) = l0 + int32(2226)
	goto L130
L132:
	;
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 268, 4))) = int32(15)
	v358 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 253, 1))) = uint8(v358)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 264, 4))) = l0 + int32(2226)
	goto L130
L134:
	;
	v366 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 313, 1))) = uint8(v366)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 288, 4))) = int32(13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 284, 4))) = l0 + int32(2262)
	goto L126
L135:
	;
	goto L136
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 308, 4))) = int32(15)
	v375 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 293, 1))) = uint8(v375)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 304, 4))) = l0 + int32(2262)
	goto L126
L137:
	;
	v390 = int32(7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 332, 1))) = uint8(v390)
	v393 = int32(0)
	goto L139
L138:
	;
	v393 = v139
	goto L139
L139:
	;
	v394 = int32(7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 352, 1))) = uint8(v394)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 328, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 324, 4))) = v393
	v398 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 513, 1))) = uint8(v398)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 493, 1))) = uint8(v398)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 473, 1))) = uint8(v398)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 453, 1))) = uint8(v398)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 433, 1))) = uint8(v398)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 413, 1))) = uint8(v398)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 393, 1))) = uint8(v398)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 373, 1))) = uint8(v398)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 348, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 4))) = int32(0)
	if v254 != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	v424 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 653, 1))) = uint8(v424)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 633, 1))) = uint8(v424)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 613, 1))) = uint8(v424)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 593, 1))) = uint8(v424)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 573, 1))) = uint8(v424)
	v434 = int32(0)
	v441 = F_SizeASN_Items(m, int32(15940576), v26+int32(16), int32(32), v26+int32(12))
	mBase = m.M
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	if base.Ui32(l2) < base.Ui32(v444) {
		goto L144
	} else {
		goto L145
	}
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 548, 4))) = v254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 544, 4))) = int32(0)
	goto L140
L142:
	;
	goto L143
L143:
	;
	v420 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 553, 1))) = uint8(v420)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 533, 1))) = uint8(v420)
	goto L140
L144:
	;
	v446 = int32(-132)
	goto L146
L145:
	;
	v446 = v434
	goto L146
L146:
	;
	if v441 != 0 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v447 = v441
	goto L149
L148:
	;
	v447 = v446
	goto L149
L149:
	;
	if v447 != 0 {
		v910 = v447
		goto L1
	} else {
		goto L150
	}
L150:
	;
	v452 = F_SetASN_Items(m, int32(15940576), v26+int32(16), int32(32), l1)
	mBase = m.M
	if v137 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 204, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2204, 4)))
	if v457 != 0 {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	v462 = v434
	goto L153
L153:
	;
	if v140 != 0 {
		goto L159
	} else {
		goto L160
	}
L154:
	;
	v458 = int32(1116)
	goto L156
L155:
	;
	v458 = int32(32)
	goto L156
L156:
	;
	v460 = F_SetNameEx(m, v453, v454, l0+v458, v26)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L13
	} else {
		goto L157
	}
L157:
	;
	v462 = v460
	goto L153
L158:
	;
	if v471 < int32(0) {
		v910 = v471
		goto L1
	} else {
		goto L164
	}
L159:
	;
	v471 = v462
	goto L158
L160:
	;
	goto L161
L161:
	;
	if v462 < int32(0) {
		v471 = v462
		goto L158
	} else {
		goto L162
	}
L162:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 324, 4)))
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 328, 4)))
	v469 = F_SetNameEx(m, v465, v466, l0+int32(1116), v26)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L13
	} else {
		goto L163
	}
L163:
	;
	v471 = v469
	goto L158
L164:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2256, 4)))
	if v474 != 0 {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2220, 4)))
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 4)))
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 348, 4)))
	v815 = m.G0
	v817 = v815 - int32(208)
	m.G0 = v817
	switch v810 - int32(10) {
	case 0:
		goto L216
	default:
		v892 = int32(-134)
		goto L213
	case 2:
		goto L215
	case 3:
		goto L214
	}
L166:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2292, 4)))
	if v475 != 0 {
		goto L165
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v476 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2200, 4))))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 304, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 264, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995900, 0, 4)))
	if v480 != 0 {
		goto L171
	} else {
		goto L172
	}
L169:
	;
	goto L168
L170:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 712, 8))) = v505 - int64(86400)
	v512 = v26 + int32(664)
	v513 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(712))), 0, 8)))
	v514 = F___secs_to_tm(m, v513, v512)
	mBase = m.M
	if v514 < int32(0) {
		goto L182
	} else {
		goto L183
	}
L171:
	;
	v482 = m.T0[v480].(func(*base.Module, int32) int64)(m, int32(0))
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L13
	} else {
		goto L174
	}
L172:
	;
	goto L173
L173:
	;
	v487 = m.G0
	v489 = v487 - int32(16)
	m.G0 = v489
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 8, 8))) = int64(0)
	v494 = int64(1000000000)
	v497 = F___wasi_clock_time_get(m, int32(0), v494, v489+int32(8))
	mBase = m.M
	v498 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 8, 8)))
	v500 = base.I64_div_u_s(v498, v494)
	goto L177
L174:
	;
	v505 = v482
	goto L170
L175:
	;
	v505 = v500
	goto L170
L177:
	;
	goto L178
L178:
	;
	m.G0 = v489 + int32(16)
	goto L175
L179:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 20, 4)))
	v706 = v704 + int32(1900)
	v707 = int32(100)
	v708 = base.I32_rem_s(v706, v707)
	v710 = int32(10)
	v711 = base.I32_div_s(base.I32_extend8_s(v708), v710)
	v712 = int32(48)
	v713 = v711 + v712
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 2, 1))) = uint8(v713)
	v715 = int32(1000)
	v716 = base.I32_rem_s(v706, v715)
	v719 = base.I32_div_s(base.I32_extend16_s(v716), v707)
	v721 = v719 + v712
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 1, 1))) = uint8(v721)
	v724 = base.I32_rem_s(v706, int32(10000))
	v727 = base.I32_div_s(base.I32_extend16_s(v724), v715)
	v729 = v727 + v712
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 1))) = uint8(v729)
	v731 = int32(255)
	v734 = base.I32_div_u_s(v674&v731, v710)
	v738 = int32(0)
	v743 = base.I32_div_u_s(v671&v731, v710)
	v744 = int32(1)
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(0x0, 0x0, v738, v674-v734*v710)
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, v744, v743)
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), v671-v743*v710)
	__sv1, __sv1__h = base.Simd_p_v128_or(__sv2, __sv2__h, v643, v643__h)
	base.Simd_p_v128_store32_lane(m, v477, int32(11), v738, __sv1, __sv1__h)
	v756 = base.I32_rem_s(v706, v710)
	if base.Ui32(v685) < base.Ui32(int32(9)) {
		goto L208
	} else {
		goto L209
	}
L180:
	;
	v910 = int32(-135)
	goto L1
L181:
	;
	if v525 == int32(0) {
		goto L180
	} else {
		goto L185
	}
L182:
	;
	v517 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4))) = int32(61)
	v525 = int32(0)
	goto L181
L183:
	;
	goto L184
L184:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 40, 4))) = int32(15919683)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 32, 8))) = int64(0)
	v525 = v512
	goto L181
L185:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 0, 4)))
	if base.Ui32(int32(61)) < base.Ui32(v528) {
		goto L180
	} else {
		goto L186
	}
L186:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 4, 4)))
	if base.Ui32(int32(59)) < base.Ui32(v531) {
		goto L180
	} else {
		goto L187
	}
L187:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 8, 4)))
	if base.Ui32(int32(23)) < base.Ui32(v534) {
		goto L180
	} else {
		goto L188
	}
L188:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 12, 4)))
	if base.Ui32(int32(30)) < base.Ui32(v537-int32(1)) {
		goto L180
	} else {
		goto L189
	}
L189:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 16, 4)))
	if base.Ui32(int32(11)) < base.Ui32(v542) {
		goto L180
	} else {
		goto L190
	}
L190:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 24, 4)))
	if base.Ui32(int32(6)) < base.Ui32(v545) {
		goto L180
	} else {
		goto L191
	}
L191:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 28, 4)))
	if base.Ui32(int32(365)) < base.Ui32(v548) {
		goto L180
	} else {
		goto L192
	}
L192:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 20, 4)))
	v553 = v551 + int32(1900)
	v554 = int32(100)
	v555 = base.I32_rem_s(v553, v554)
	v557 = int32(10)
	v558 = base.I32_div_s(base.I32_extend8_s(v555), v557)
	v559 = int32(48)
	v560 = v558 + v559
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 2, 1))) = uint8(v560)
	v562 = int32(1000)
	v563 = base.I32_rem_s(v553, v562)
	v566 = base.I32_div_s(base.I32_extend16_s(v563), v554)
	v568 = v566 + v559
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 1, 1))) = uint8(v568)
	v571 = base.I32_rem_s(v553, int32(10000))
	v574 = base.I32_div_s(base.I32_extend16_s(v571), v562)
	v576 = v574 + v559
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 1))) = uint8(v576)
	v579 = base.I32_rem_s(v553, v557)
	v583 = int32(1)
	if base.Ui32(v542) < base.Ui32(int32(9)) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v589 = v583
	goto L195
L194:
	;
	v589 = int32(247)
	goto L195
L195:
	;
	v591 = int32(2)
	v593 = int32(255)
	v595 = int32(10)
	v596 = base.I32_div_u_s(v537&v593, v595)
	v597 = int32(3)
	v607 = base.I32_div_u_s(v534&v593, v595)
	v618 = base.I32_div_u_s(v531&v593, v595)
	v621, v621__h = 0x3030303030303030, 0x3030303030303030
	v624 = int32(0)
	__sv13, __sv13__h = base.Simd_p_i8x16_splat(v579)
	__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, v583, base.B2i32(base.Ui32(int32(8)) < base.Ui32(v542)))
	__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, v591, v589+v542)
	__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, v597, v596)
	__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(4), v537-v596*v595)
	__sv8, __sv8__h = base.Simd_p_i8x16_replace_lane(__sv9, __sv9__h, int32(5), v607)
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(6), v534-v607*v595)
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(7), v618)
	__sv5, __sv5__h = base.Simd_p_i8x16_add(__sv6, __sv6__h, v621, v621__h)
	base.Simd_p_v128_store64_lane(m, v478, v597, v624, __sv5, __sv5__h)
	v635 = base.I32_div_u_s(v528&v593, v595)
	v643, v643__h = 0x5a303030, 0x0
	__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(0x0, 0x0, v624, v531-v618*v595)
	__sv16, __sv16__h = base.Simd_p_i8x16_replace_lane(__sv17, __sv17__h, int32(1), v635)
	__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, v591, v528-v635*v595)
	__sv14, __sv14__h = base.Simd_p_v128_or(__sv15, __sv15__h, v643, v643__h)
	base.Simd_p_v128_store32_lane(m, v478, int32(11), v624, __sv14, __sv14__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 712, 8))) = v505 + v476*int64(86400)
	v655 = v26 + int32(664)
	v656 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(712))), 0, 8)))
	v657 = F___secs_to_tm(m, v656, v655)
	mBase = m.M
	if v657 < v624 {
		goto L197
	} else {
		goto L198
	}
L196:
	;
	if v668 == int32(0) {
		goto L180
	} else {
		goto L200
	}
L197:
	;
	v660 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 0, 4))) = int32(61)
	v668 = int32(0)
	goto L196
L198:
	;
	goto L199
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 40, 4))) = int32(15919683)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 32, 8))) = int64(0)
	v668 = v655
	goto L196
L200:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 0, 4)))
	if base.Ui32(int32(61)) < base.Ui32(v671) {
		goto L180
	} else {
		goto L201
	}
L201:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 4, 4)))
	if base.Ui32(int32(59)) < base.Ui32(v674) {
		goto L180
	} else {
		goto L202
	}
L202:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 8, 4)))
	if base.Ui32(int32(23)) < base.Ui32(v677) {
		goto L180
	} else {
		goto L203
	}
L203:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 12, 4)))
	if base.Ui32(int32(30)) < base.Ui32(v680-int32(1)) {
		goto L180
	} else {
		goto L204
	}
L204:
	;
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 16, 4)))
	if base.Ui32(int32(11)) < base.Ui32(v685) {
		goto L180
	} else {
		goto L205
	}
L205:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 24, 4)))
	if base.Ui32(int32(6)) < base.Ui32(v688) {
		goto L180
	} else {
		goto L206
	}
L206:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 28, 4)))
	if base.Ui32(v691) < base.Ui32(int32(366)) {
		goto L179
	} else {
		goto L207
	}
L207:
	;
	goto L180
L208:
	;
	v766 = v744
	goto L210
L209:
	;
	v766 = int32(247)
	goto L210
L210:
	;
	v770 = int32(255)
	v772 = int32(10)
	v773 = base.I32_div_u_s(v680&v770, v772)
	v774 = int32(3)
	v784 = base.I32_div_u_s(v677&v770, v772)
	v796 = int32(0)
	__sv26, __sv26__h = base.Simd_p_i8x16_splat(v756)
	__sv25, __sv25__h = base.Simd_p_i8x16_replace_lane(__sv26, __sv26__h, v744, base.B2i32(base.Ui32(int32(8)) < base.Ui32(v685)))
	__sv24, __sv24__h = base.Simd_p_i8x16_replace_lane(__sv25, __sv25__h, int32(2), v766+v685)
	__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, v774, v773)
	__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(4), v680-v773*v772)
	__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(5), v784)
	__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(6), v677-v784*v772)
	__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(7), v734)
	__sv18, __sv18__h = base.Simd_p_i8x16_add(__sv19, __sv19__h, v621, v621__h)
	base.Simd_p_v128_store64_lane(m, v477, v774, v796, __sv18, __sv18__h)
	goto L165
L211:
	;
	if v902 < int32(0) {
		v910 = v902
		goto L1
	} else {
		goto L249
	}
L212:
	;
	if v892 < int32(0) {
		v902 = v892
		goto L211
	} else {
		goto L247
	}
L213:
	;
	m.G0 = v817 + int32(208)
	goto L212
L214:
	;
	v887 = F_wc_Ed25519PublicKeyToDer(m, l7, v811, v812, int32(1))
	mBase = m.M
	if v887 <= int32(0) {
		goto L244
	} else {
		goto L245
	}
L215:
	;
	v880 = int32(0)
	v881 = F_SetEccPublicKey(m, v811, l4, v812, int32(1), v880)
	mBase = m.M
	if v881 <= v880 {
		goto L241
	} else {
		goto L242
	}
L216:
	;
	v822 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 12, 4))) = v822
	v824 = int32(-173)
	if l3 == v822 {
		v858 = v824
		v859 = v822
		goto L217
	} else {
		goto L218
	}
L217:
	;
	if base.Ui32(v812) < base.Ui32(v859) {
		goto L223
	} else {
		goto L224
	}
L218:
	;
	if v811 != 0 {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	if v812 < int32(6) {
		v858 = v824
		v859 = int32(0)
		goto L217
	} else {
		goto L222
	}
L220:
	;
	goto L221
L221:
	;
	v832 = v817 + int32(16)
	base.MemoryFill(m, v832, int32(0), int32(180))
	v836 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 172, 1))) = uint8(v836)
	v838 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 113, 1))) = uint8(v838)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 64, 4))) = int32(15937980)
	v842 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 68, 4))) = v842
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 192, 1))) = uint8(v836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 164, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 184, 4))) = l3 + int32(2060)
	v856 = F_SizeASN_Items(m, int32(15938528), v832, v842, v817+int32(12))
	mBase = m.M
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 12, 4)))
	v858 = v856
	v859 = v857
	goto L217
L222:
	;
	goto L221
L223:
	;
	v863 = int32(-132)
	goto L225
L224:
	;
	v863 = int32(0)
	goto L225
L225:
	;
	if v858 != 0 {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v864 = v858
	goto L228
L227:
	;
	v864 = v863
	goto L228
L228:
	;
	if v811 != 0 {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v865 = v864
	goto L231
L230:
	;
	v865 = v858
	goto L231
L231:
	;
	if v811 == int32(0) {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	if v865 != 0 {
		goto L235
	} else {
		goto L236
	}
L233:
	;
	if v865 != 0 {
		goto L232
	} else {
		goto L234
	}
L234:
	;
	v872 = F_SetASN_Items(m, int32(15938528), v817+int32(16), int32(9), v811)
	mBase = m.M
	goto L232
L235:
	;
	v874 = v865
	goto L237
L236:
	;
	v874 = v859
	goto L237
L237:
	;
	if v874 <= int32(0) {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	v877 = int32(-134)
	goto L240
L239:
	;
	v877 = v874
	goto L240
L240:
	;
	v892 = v877
	goto L213
L241:
	;
	v884 = int32(-134)
	goto L243
L242:
	;
	v884 = v881
	goto L243
L243:
	;
	v892 = v884
	goto L213
L244:
	;
	v890 = int32(-134)
	goto L246
L245:
	;
	v890 = v887
	goto L246
L246:
	;
	v892 = v890
	goto L213
L247:
	;
	v898 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 553, 1))))
	if v898 != 0 {
		v902 = v892
		goto L211
	} else {
		goto L248
	}
L248:
	;
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 544, 4)))
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 548, 4)))
	v901 = F_EncodeExtensions(m, l0, v899, v900)
	mBase = m.M
	v902 = v901
	goto L211
L249:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2216, 4))) = v444
	v910 = v444
	goto L1
}
func F_MatchSuite_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v151 int32
	_ = v151
	v5 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v11 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 116, 4)))
	v16 = v15
	goto L3
L2:
	;
	v16 = v11
	goto L3
L3:
	;
	v17 = int32(-328)
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v18 == int32(0) {
		v151 = v17
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return v151
L5:
	;
	if v18&int32(1) != 0 {
		v151 = v17
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v16 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(-371)
L8:
	;
	goto L9
L9:
	;
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 810, 1))))
	if v28&int32(8) != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v95 = v18
	v98 = v5
	v99 = int32(1)
	goto L28
L11:
	;
	if v27 != 0 {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	if v27 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	return int32(-501)
L15:
	;
	return int32(-501)
L16:
	;
	goto L17
L17:
	;
	v45 = v5
	v46 = int32(1)
	v47 = v27
	goto L18
L18:
	;
	if v46 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v151 = int32(-501)
	goto L4
L20:
	;
	v54 = int32(0)
	goto L23
L21:
	;
	v82 = int32(0)
	v83 = v47
	goto L22
L22:
	;
	v86 = v45 + int32(2)
	if base.Ui32(v86&int32(65535)) < base.Ui32(v83) {
		v45 = v86
		v46 = v82
		v47 = v83
		goto L18
	} else {
		goto L27
	}
L23:
	;
	v60 = int32(65535)
	v64 = F_CompareSuites(m, l0, v16, l1, v45&v60, v54&v60, l2, l3)
	mBase = m.M
	if v64 != int32(-501) {
		v151 = v64
		goto L4
	} else {
		goto L25
	}
L24:
	;
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
	v82 = v67
	v83 = v73
	goto L22
L25:
	;
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v69 = v54 + int32(2)
	if base.Ui32(v69&int32(65535)) < base.Ui32(v67) {
		v54 = v69
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	goto L19
L28:
	;
	if v99 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v151 = int32(-501)
	goto L4
L30:
	;
	v107 = int32(0)
	goto L33
L31:
	;
	v131 = v95
	v135 = int32(0)
	goto L32
L32:
	;
	v139 = v98 + int32(2)
	v140 = int32(65535)
	if base.Ui32(v139&v140) < base.Ui32(v131&v140) {
		v95 = v131
		v98 = v139
		v99 = v135
		goto L28
	} else {
		goto L37
	}
L33:
	;
	v113 = int32(65535)
	v117 = F_CompareSuites(m, l0, v16, l1, v107&v113, v98&v113, l2, l3)
	mBase = m.M
	if v117 != int32(-501) {
		v151 = v117
		goto L4
	} else {
		goto L35
	}
L34:
	;
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v131 = v126
	v135 = v120
	goto L32
L35:
	;
	v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
	v122 = v107 + int32(2)
	if base.Ui32(v122&int32(65535)) < base.Ui32(v120) {
		v107 = v122
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	goto L29
}
func F_MsgCheckEncryption(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v66 int32
	_ = v66
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
		if v9 != int32(3) {
			switch l1 {
			case 0, 20:
				if l2 != 0 {
					v66 = int32(0)
					return v66
				} else {
					return int32(-373)
				}
			case 1:
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
				if v23 == int32(0) {
					if l2 != 0 {
						v66 = int32(0)
						return v66
					} else {
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
						if v35 == int32(0) {
							v66 = int32(0)
							return v66
						} else {
							return int32(-373)
						}
					}
				} else {
					v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
					if v26 == int32(0) {
						if l2 != 0 {
							v66 = int32(0)
							return v66
						} else {
							v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
							if v35 == int32(0) {
								v66 = int32(0)
								return v66
							} else {
								return int32(-373)
							}
						}
					} else {
						v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
						if v29 == int32(0) {
							if l2 != 0 {
								v66 = int32(0)
								return v66
							} else {
								v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
								if v35 == int32(0) {
									v66 = int32(0)
									return v66
								} else {
									return int32(-373)
								}
							}
						} else {
							v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
							if v32 != int32(16) {
								if l2 != 0 {
									v66 = int32(0)
									return v66
								} else {
									return int32(-373)
								}
							} else {
								if l2 != 0 {
									v66 = int32(0)
									return v66
								} else {
									v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
									if v35 == int32(0) {
										v66 = int32(0)
										return v66
									} else {
										return int32(-373)
									}
								}
							}
						}
					}
				}
			case 2, 3, 4, 6, 11, 12, 13, 14, 15, 16, 22, 55:
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
				if v42 == int32(0) {
					if l2 == int32(0) {
						v66 = int32(0)
						return v66
					} else {
						return int32(-373)
					}
				} else {
					v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
					if v45 == int32(0) {
						if l2 == int32(0) {
							v66 = int32(0)
							return v66
						} else {
							return int32(-373)
						}
					} else {
						v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
						if v48 == int32(0) {
							if l2 == int32(0) {
								v66 = int32(0)
								return v66
							} else {
								return int32(-373)
							}
						} else {
							v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
							if v51 == int32(16) {
								if l2 == int32(0) {
									v66 = int32(0)
									return v66
								} else {
									return int32(-373)
								}
							} else {
								if l2 != 0 {
									v66 = int32(0)
									return v66
								} else {
									return int32(-373)
								}
							}
						}
					}
				}
			default:
				v66 = int32(-394)
				return v66
			}
		} else {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			if base.Ui32(v12) < base.Ui32(int32(4)) {
				switch l1 {
				case 0, 20:
					if l2 != 0 {
						v66 = int32(0)
						return v66
					} else {
						return int32(-373)
					}
				case 1:
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
					if v23 == int32(0) {
						if l2 != 0 {
							v66 = int32(0)
							return v66
						} else {
							v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
							if v35 == int32(0) {
								v66 = int32(0)
								return v66
							} else {
								return int32(-373)
							}
						}
					} else {
						v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
						if v26 == int32(0) {
							if l2 != 0 {
								v66 = int32(0)
								return v66
							} else {
								v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
								if v35 == int32(0) {
									v66 = int32(0)
									return v66
								} else {
									return int32(-373)
								}
							}
						} else {
							v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
							if v29 == int32(0) {
								if l2 != 0 {
									v66 = int32(0)
									return v66
								} else {
									v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
									if v35 == int32(0) {
										v66 = int32(0)
										return v66
									} else {
										return int32(-373)
									}
								}
							} else {
								v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
								if v32 != int32(16) {
									if l2 != 0 {
										v66 = int32(0)
										return v66
									} else {
										return int32(-373)
									}
								} else {
									if l2 != 0 {
										v66 = int32(0)
										return v66
									} else {
										v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
										if v35 == int32(0) {
											v66 = int32(0)
											return v66
										} else {
											return int32(-373)
										}
									}
								}
							}
						}
					}
				case 2, 3, 4, 6, 11, 12, 13, 14, 15, 16, 22, 55:
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
					if v42 == int32(0) {
						if l2 == int32(0) {
							v66 = int32(0)
							return v66
						} else {
							return int32(-373)
						}
					} else {
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
						if v45 == int32(0) {
							if l2 == int32(0) {
								v66 = int32(0)
								return v66
							} else {
								return int32(-373)
							}
						} else {
							v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
							if v48 == int32(0) {
								if l2 == int32(0) {
									v66 = int32(0)
									return v66
								} else {
									return int32(-373)
								}
							} else {
								v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
								if v51 == int32(16) {
									if l2 == int32(0) {
										v66 = int32(0)
										return v66
									} else {
										return int32(-373)
									}
								} else {
									if l2 != 0 {
										v66 = int32(0)
										return v66
									} else {
										return int32(-373)
									}
								}
							}
						}
					}
				default:
					v66 = int32(-394)
					return v66
				}
			} else {
				switch l1 {
				case 0, 4, 5, 8, 11, 12, 13, 14, 15, 16, 20, 22, 24:
					if l2 != 0 {
						v66 = int32(0)
						return v66
					} else {
						return int32(-373)
					}
				case 1, 2, 3, 6, 55:
					if l2 == int32(0) {
						v66 = int32(0)
						return v66
					} else {
						return int32(-373)
					}
				default:
					v66 = int32(-394)
					return v66
				}
			}
		}
	}
}
func F_mariadb_dyncol_prepare_decimal(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(9)
	v4 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = l0 + int32(8)
	return
}
func F_md5_sum(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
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
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v199 int32
	_ = v199
	var v208 int32
	_ = v208
	var v217 int32
	_ = v217
	var v226 int32
	_ = v226
	var v239 int32
	_ = v239
	var v248 int32
	_ = v248
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v319 int32
	_ = v319
	var v328 int32
	_ = v328
	var v337 int32
	_ = v337
	var v346 int32
	_ = v346
	var v359 int32
	_ = v359
	var v368 int32
	_ = v368
	var v377 int32
	_ = v377
	var v386 int32
	_ = v386
	var v399 int32
	_ = v399
	var v408 int32
	_ = v408
	var v417 int32
	_ = v417
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v472 int32
	_ = v472
	var v479 int32
	_ = v479
	var v489 int32
	_ = v489
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v507 int32
	_ = v507
	var v514 int32
	_ = v514
	var v524 int32
	_ = v524
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v542 int32
	_ = v542
	var v549 int32
	_ = v549
	var v559 int32
	_ = v559
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v624 int32
	_ = v624
	var v634 int32
	_ = v634
	var v644 int32
	_ = v644
	var v654 int32
	_ = v654
	var v668 int32
	_ = v668
	var v678 int32
	_ = v678
	var v688 int32
	_ = v688
	var v698 int32
	_ = v698
	var v709 int32
	_ = v709
	var v722 int32
	_ = v722
	var v735 int32
	_ = v735
	var v751 int64
	_ = v751
	var v752 int64
	_ = v752
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v761 int64
	_ = v761
	var v764 int64
	_ = v764
	var v767 int64
	_ = v767
	var v770 int64
	_ = v770
	var v773 int64
	_ = v773
	var v776 int64
	_ = v776
	var v779 int64
	_ = v779
	var v782 int64
	_ = v782
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v818 int32
	_ = v818
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v867 int32
	_ = v867
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v917 int32
	_ = v917
	var v926 int32
	_ = v926
	var v935 int32
	_ = v935
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v958 int32
	_ = v958
	var v967 int32
	_ = v967
	var v976 int32
	_ = v976
	var v985 int32
	_ = v985
	var v998 int32
	_ = v998
	var v1007 int32
	_ = v1007
	var v1016 int32
	_ = v1016
	var v1025 int32
	_ = v1025
	var v1036 int32
	_ = v1036
	var v1038 int32
	_ = v1038
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1054 int32
	_ = v1054
	var v1056 int32
	_ = v1056
	var v1063 int32
	_ = v1063
	var v1065 int32
	_ = v1065
	var v1078 int32
	_ = v1078
	var v1087 int32
	_ = v1087
	var v1096 int32
	_ = v1096
	var v1105 int32
	_ = v1105
	var v1118 int32
	_ = v1118
	var v1127 int32
	_ = v1127
	var v1136 int32
	_ = v1136
	var v1145 int32
	_ = v1145
	var v1158 int32
	_ = v1158
	var v1167 int32
	_ = v1167
	var v1176 int32
	_ = v1176
	var v1185 int32
	_ = v1185
	var v1188 int32
	_ = v1188
	var v1194 int32
	_ = v1194
	var v1196 int32
	_ = v1196
	var v1201 int32
	_ = v1201
	var v1203 int32
	_ = v1203
	var v1211 int32
	_ = v1211
	var v1213 int32
	_ = v1213
	var v1218 int32
	_ = v1218
	var v1220 int32
	_ = v1220
	var v1223 int32
	_ = v1223
	var v1231 int32
	_ = v1231
	var v1238 int32
	_ = v1238
	var v1248 int32
	_ = v1248
	var v1255 int32
	_ = v1255
	var v1258 int32
	_ = v1258
	var v1266 int32
	_ = v1266
	var v1273 int32
	_ = v1273
	var v1283 int32
	_ = v1283
	var v1290 int32
	_ = v1290
	var v1293 int32
	_ = v1293
	var v1301 int32
	_ = v1301
	var v1308 int32
	_ = v1308
	var v1318 int32
	_ = v1318
	var v1325 int32
	_ = v1325
	var v1329 int32
	_ = v1329
	var v1337 int32
	_ = v1337
	var v1339 int32
	_ = v1339
	var v1347 int32
	_ = v1347
	var v1349 int32
	_ = v1349
	var v1357 int32
	_ = v1357
	var v1359 int32
	_ = v1359
	var v1367 int32
	_ = v1367
	var v1369 int32
	_ = v1369
	var v1383 int32
	_ = v1383
	var v1393 int32
	_ = v1393
	var v1403 int32
	_ = v1403
	var v1413 int32
	_ = v1413
	var v1427 int32
	_ = v1427
	var v1437 int32
	_ = v1437
	var v1447 int32
	_ = v1447
	var v1457 int32
	_ = v1457
	var v1468 int32
	_ = v1468
	var v1481 int32
	_ = v1481
	var v1494 int32
	_ = v1494
	var v1510 int32
	_ = v1510
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1516 int32
	_ = v1516
	var v1518 int32
	_ = v1518
	var v1520 int32
	_ = v1520
	var v1522 int32
	_ = v1522
	var v1524 int32
	_ = v1524
	var v1526 int32
	_ = v1526
	var v1528 int32
	_ = v1528
	var v1530 int32
	_ = v1530
	var v1532 int32
	_ = v1532
	var v1534 int32
	_ = v1534
	var v1536 int32
	_ = v1536
	var v1538 int32
	_ = v1538
	var v1540 int32
	_ = v1540
	var v1542 int32
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1546 int32
	_ = v1546
	var v1548 int32
	_ = v1548
	v9 = l0 + int32(24)
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v13 = base.I32_wrap_i64(v10) & int32(63)
	v15 = int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v13)), 0, 1))) = uint8(v15)
	v18 = v13 + int32(1)
	if base.Ui32(v13) < base.Ui32(int32(56)) {
		v752 = v10
		v754 = v18
	} else {
		v22 = v13 ^ int32(63)
		if v22 != 0 {
			base.MemoryFill(m, v9+v18, int32(0), v22)
		} else {
		}
		v50 = m.G0
		v52 = v50 + int32(-64)
		v59 = int32(0)
		for {
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v59)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v59)), 0, 4))) = v81
			v84 = v59 + int32(4)
			if v84 != int32(64) {
				v59 = v84
				continue
			} else {
				break
			}
			break
		}
		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 52, 4)))
		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4)))
		v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
		v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 4)))
		v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 40, 4)))
		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 56, 4)))
		v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 48, 4)))
		v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
		v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4)))
		v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 60, 4)))
		v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 44, 4)))
		v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 28, 4)))
		v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
		v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v116 = int32(7)
		v118 = base.I32_rotl(v97+(v108+((v104^v106)&v102^v106))-int32(680876936), v116) + v102
		v125 = int32(12)
		v127 = base.I32_rotl(v88+v106+(v118&(v102^v104)^v104)-int32(389564586), v125) + v118
		v134 = int32(17)
		v136 = base.I32_rotl(v90+v104+(v127&(v118^v102)^v102)+int32(606105819), v134) + v127
		v143 = int32(22)
		v145 = base.I32_rotl(v101+v102+(v136&(v118^v127)^v118)-int32(1044525330), v143) + v136
		v158 = base.I32_rotl(v96+((v127^v136)&v145^v127+v118)-int32(176418897), v116) + v145
		v167 = base.I32_rotl(v127+v89+(v158&(v136^v145)^v136)+int32(1200080426), v125) + v158
		v176 = base.I32_rotl(v136+v91+(v167&(v158^v145)^v145)-int32(1473231341), v134) + v167
		v185 = base.I32_rotl(v100+v145+(v176&(v158^v167)^v158)-int32(45705983), v143) + v176
		v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 36, 4)))
		v199 = base.I32_rotl(v95+((v167^v176)&v185^v167+v158)+int32(1770035416), v116) + v185
		v208 = base.I32_rotl(v188+v167+(v199&(v176^v185)^v176)-int32(1958414417), v125) + v199
		v217 = base.I32_rotl(v176+v92+(v208&(v199^v185)^v185)-int32(42063), v134) + v208
		v226 = base.I32_rotl(v99+v185+(v217&(v208^v199)^v199)-int32(1990404162), v143) + v217
		v239 = base.I32_rotl(v94+((v208^v217)&v226^v208+v199)+int32(1804603682), v116) + v226
		v248 = base.I32_rotl(v208+v87+(v239&(v217^v226)^v217)-int32(40341101), v125) + v239
		v257 = base.I32_rotl(v217+v93+(v248&(v239^v226)^v226)-int32(1502002290), v134) + v248
		v266 = base.I32_rotl(v98+v226+(v257&(v239^v248)^v239)+int32(1236535329), v143) + v257
		v277 = int32(5)
		v279 = base.I32_rotl(v88+(v248&(v257^v266)^v257+v239)-int32(165796510), v277) + v266
		v286 = int32(9)
		v288 = base.I32_rotl(v248+v91+((v279^v266)&v257^v266)-int32(1069501632), v286) + v279
		v295 = int32(14)
		v297 = base.I32_rotl(v257+v99+((v288^v279)&v266^v279)+int32(643717713), v295) + v288
		v304 = int32(20)
		v306 = base.I32_rotl(v97+v266+((v297^v288)&v279^v288)-int32(373897302), v304) + v297
		v319 = base.I32_rotl(v89+(v288&(v297^v306)^v297+v279)-int32(701558691), v277) + v306
		v328 = base.I32_rotl(v288+v92+((v319^v306)&v297^v306)+int32(38016083), v286) + v319
		v337 = base.I32_rotl(v297+v98+((v328^v319)&v306^v319)-int32(660478335), v295) + v328
		v346 = base.I32_rotl(v96+v306+((v337^v328)&v319^v328)-int32(405537848), v304) + v337
		v359 = base.I32_rotl(v328&(v337^v346)^v337+v319+v188+int32(568446438), v277) + v346
		v368 = base.I32_rotl(v328+v93+((v359^v346)&v337^v346)-int32(1019803690), v286) + v359
		v377 = base.I32_rotl(v337+v101+((v368^v359)&v346^v359)-int32(187363961), v295) + v368
		v386 = base.I32_rotl(v95+v346+((v377^v368)&v359^v368)+int32(1163531501), v304) + v377
		v399 = base.I32_rotl(v87+(v368&(v377^v386)^v377+v359)-int32(1444681467), v277) + v386
		v408 = base.I32_rotl(v368+v90+((v399^v386)&v377^v386)-int32(51403784), v286) + v399
		v417 = base.I32_rotl(v377+v100+((v408^v399)&v386^v399)+int32(1735328473), v295) + v408
		v426 = base.I32_rotl(v94+v386+((v417^v408)&v399^v408)-int32(1926607734), v304) + v417
		v429 = v417 ^ v426
		v435 = int32(4)
		v437 = base.I32_rotl(v89+(v408^v429+v399)-int32(378558), v435) + v426
		v442 = int32(11)
		v444 = base.I32_rotl(v408+v95+(v429^v437)-int32(2022574463), v442) + v437
		v452 = int32(16)
		v454 = base.I32_rotl(v417+v99+(v437^v426^v444)+int32(1839030562), v452) + v444
		v459 = int32(23)
		v461 = base.I32_rotl(v93+v426+(v444^v437^v454)-int32(35309556), v459) + v454
		v464 = v454 ^ v461
		v472 = base.I32_rotl(v88+(v444^v464+v437)-int32(1530992060), v435) + v461
		v479 = base.I32_rotl(v444+v96+(v464^v472)+int32(1272893353), v442) + v472
		v489 = base.I32_rotl(v454+v100+(v472^v461^v479)-int32(155497632), v452) + v479
		v496 = base.I32_rotl(v92+v461+(v479^v472^v489)-int32(1094730640), v459) + v489
		v499 = v489 ^ v496
		v507 = base.I32_rotl(v87+(v479^v499+v472)+int32(681279174), v435) + v496
		v514 = base.I32_rotl(v479+v97+(v499^v507)-int32(358537222), v442) + v507
		v524 = base.I32_rotl(v489+v101+(v507^v496^v514)-int32(722521979), v452) + v514
		v531 = base.I32_rotl(v91+v496+(v514^v507^v524)+int32(76029189), v459) + v524
		v534 = v524 ^ v531
		v542 = base.I32_rotl(v514^v534+v507+v188-int32(640364487), v435) + v531
		v549 = base.I32_rotl(v514+v94+(v534^v542)-int32(421815835), v442) + v542
		v559 = base.I32_rotl(v524+v98+(v542^v531^v549)+int32(530742520), v452) + v549
		v566 = base.I32_rotl(v90+v531+(v549^v542^v559)-int32(995338651), v459) + v559
		v570 = int32(-1)
		v578 = int32(6)
		v580 = base.I32_rotl(v566|(v549^v570)^v559+v542+v97-int32(198630844), v578) + v566
		v588 = int32(10)
		v590 = base.I32_rotl(v549+v100+(v580|(v559^v570)^v566)+int32(1126891415), v588) + v580
		v598 = int32(15)
		v600 = base.I32_rotl(v559+v93+(v590|(v566^v570)^v580)-int32(1416354905), v598) + v590
		v608 = int32(21)
		v610 = base.I32_rotl(v89+v566+(v600|(v580^v570)^v590)-int32(57434055), v608) + v600
		v624 = base.I32_rotl(v610|(v590^v570)^v600+v580+v94+int32(1700485571), v578) + v610
		v634 = base.I32_rotl(v590+v101+(v624|(v600^v570)^v610)-int32(1894986606), v588) + v624
		v644 = base.I32_rotl(v600+v92+(v634|(v610^v570)^v624)-int32(1051523), v598) + v634
		v654 = base.I32_rotl(v88+v610+(v644|(v624^v570)^v634)-int32(2054922799), v608) + v644
		v668 = base.I32_rotl(v654|(v634^v570)^v644+v624+v95+int32(1873313359), v578) + v654
		v678 = base.I32_rotl(v634+v98+(v668|(v644^v570)^v654)-int32(30611744), v588) + v668
		v688 = base.I32_rotl(v644+v91+(v678|(v654^v570)^v668)-int32(1560198380), v598) + v678
		v698 = base.I32_rotl(v87+v654+(v688|(v668^v570)^v678)+int32(1309151649), v608) + v688
		v709 = base.I32_rotl(v698|(v678^v570)^v688+v668+v96-int32(145523070), v578) + v698
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v709 + v108
		v722 = base.I32_rotl(v678+v99+(v709|(v688^v570)^v698)-int32(1120210379), v588) + v709
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v106 + v722
		v735 = base.I32_rotl(v688+v90+(v722|(v698^v570)^v709)+int32(718787259), v598) + v722
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v104 + v735
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v102 + (base.I32_rotl(v698+v188+(v735|(v709^v570)^v722)-int32(343485551), v608) + v735)
		v751 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v752 = v751
		v754 = int32(0)
	}
	v756 = int32(56) - v754
	if v756 != 0 {
		base.MemoryFill(m, v9+v754, int32(0), v756)
	} else {
	}
	v761 = int64(base.Ui64(v752) >> (uint(int64(53)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 87, 1))) = uint8(v761)
	v764 = int64(base.Ui64(v752) >> (uint(int64(45)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 86, 1))) = uint8(v764)
	v767 = int64(base.Ui64(v752) >> (uint(int64(37)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 85, 1))) = uint8(v767)
	v770 = int64(base.Ui64(v752) >> (uint(int64(29)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v770)
	v773 = int64(base.Ui64(v752) >> (uint(int64(21)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 83, 1))) = uint8(v773)
	v776 = int64(base.Ui64(v752) >> (uint(int64(13)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 82, 1))) = uint8(v776)
	v779 = int64(base.Ui64(v752) >> (uint(int64(5)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))) = uint8(v779)
	v782 = v752 << (uint(int64(3)) % 64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))) = uint8(v782)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v782
	v809 = m.G0
	v811 = v809 + int32(-64)
	v818 = int32(0)
	for {
		v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v818)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811+v818)), 0, 4))) = v840
		v843 = v818 + int32(4)
		if v843 != int32(64) {
			v818 = v843
			continue
		} else {
			break
		}
		break
	}
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 52, 4)))
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 4, 4)))
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 20, 4)))
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 8, 4)))
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 24, 4)))
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 40, 4)))
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 56, 4)))
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 48, 4)))
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 32, 4)))
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 16, 4)))
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 60, 4)))
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 44, 4)))
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 28, 4)))
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 12, 4)))
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v875 = int32(7)
	v877 = base.I32_rotl(v856+(v867+((v863^v865)&v861^v865))-int32(680876936), v875) + v861
	v884 = int32(12)
	v886 = base.I32_rotl(v847+v865+(v877&(v861^v863)^v863)-int32(389564586), v884) + v877
	v893 = int32(17)
	v895 = base.I32_rotl(v849+v863+(v886&(v877^v861)^v861)+int32(606105819), v893) + v886
	v902 = int32(22)
	v904 = base.I32_rotl(v860+v861+(v895&(v877^v886)^v877)-int32(1044525330), v902) + v895
	v917 = base.I32_rotl(v855+((v886^v895)&v904^v886+v877)-int32(176418897), v875) + v904
	v926 = base.I32_rotl(v886+v848+(v917&(v895^v904)^v895)+int32(1200080426), v884) + v917
	v935 = base.I32_rotl(v895+v850+(v926&(v917^v904)^v904)-int32(1473231341), v893) + v926
	v944 = base.I32_rotl(v859+v904+(v935&(v917^v926)^v917)-int32(45705983), v902) + v935
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 36, 4)))
	v958 = base.I32_rotl(v854+((v926^v935)&v944^v926+v917)+int32(1770035416), v875) + v944
	v967 = base.I32_rotl(v947+v926+(v958&(v935^v944)^v935)-int32(1958414417), v884) + v958
	v976 = base.I32_rotl(v935+v851+(v967&(v958^v944)^v944)-int32(42063), v893) + v967
	v985 = base.I32_rotl(v858+v944+(v976&(v967^v958)^v958)-int32(1990404162), v902) + v976
	v998 = base.I32_rotl(v853+((v967^v976)&v985^v967+v958)+int32(1804603682), v875) + v985
	v1007 = base.I32_rotl(v967+v846+(v998&(v976^v985)^v976)-int32(40341101), v884) + v998
	v1016 = base.I32_rotl(v976+v852+(v1007&(v998^v985)^v985)-int32(1502002290), v893) + v1007
	v1025 = base.I32_rotl(v857+v985+(v1016&(v998^v1007)^v998)+int32(1236535329), v902) + v1016
	v1036 = int32(5)
	v1038 = base.I32_rotl(v847+(v1007&(v1016^v1025)^v1016+v998)-int32(165796510), v1036) + v1025
	v1045 = int32(9)
	v1047 = base.I32_rotl(v1007+v850+((v1038^v1025)&v1016^v1025)-int32(1069501632), v1045) + v1038
	v1054 = int32(14)
	v1056 = base.I32_rotl(v1016+v858+((v1047^v1038)&v1025^v1038)+int32(643717713), v1054) + v1047
	v1063 = int32(20)
	v1065 = base.I32_rotl(v856+v1025+((v1056^v1047)&v1038^v1047)-int32(373897302), v1063) + v1056
	v1078 = base.I32_rotl(v848+(v1047&(v1056^v1065)^v1056+v1038)-int32(701558691), v1036) + v1065
	v1087 = base.I32_rotl(v1047+v851+((v1078^v1065)&v1056^v1065)+int32(38016083), v1045) + v1078
	v1096 = base.I32_rotl(v1056+v857+((v1087^v1078)&v1065^v1078)-int32(660478335), v1054) + v1087
	v1105 = base.I32_rotl(v855+v1065+((v1096^v1087)&v1078^v1087)-int32(405537848), v1063) + v1096
	v1118 = base.I32_rotl(v1087&(v1096^v1105)^v1096+v1078+v947+int32(568446438), v1036) + v1105
	v1127 = base.I32_rotl(v1087+v852+((v1118^v1105)&v1096^v1105)-int32(1019803690), v1045) + v1118
	v1136 = base.I32_rotl(v1096+v860+((v1127^v1118)&v1105^v1118)-int32(187363961), v1054) + v1127
	v1145 = base.I32_rotl(v854+v1105+((v1136^v1127)&v1118^v1127)+int32(1163531501), v1063) + v1136
	v1158 = base.I32_rotl(v846+(v1127&(v1136^v1145)^v1136+v1118)-int32(1444681467), v1036) + v1145
	v1167 = base.I32_rotl(v1127+v849+((v1158^v1145)&v1136^v1145)-int32(51403784), v1045) + v1158
	v1176 = base.I32_rotl(v1136+v859+((v1167^v1158)&v1145^v1158)+int32(1735328473), v1054) + v1167
	v1185 = base.I32_rotl(v853+v1145+((v1176^v1167)&v1158^v1167)-int32(1926607734), v1063) + v1176
	v1188 = v1176 ^ v1185
	v1194 = int32(4)
	v1196 = base.I32_rotl(v848+(v1167^v1188+v1158)-int32(378558), v1194) + v1185
	v1201 = int32(11)
	v1203 = base.I32_rotl(v1167+v854+(v1188^v1196)-int32(2022574463), v1201) + v1196
	v1211 = int32(16)
	v1213 = base.I32_rotl(v1176+v858+(v1196^v1185^v1203)+int32(1839030562), v1211) + v1203
	v1218 = int32(23)
	v1220 = base.I32_rotl(v852+v1185+(v1203^v1196^v1213)-int32(35309556), v1218) + v1213
	v1223 = v1213 ^ v1220
	v1231 = base.I32_rotl(v847+(v1203^v1223+v1196)-int32(1530992060), v1194) + v1220
	v1238 = base.I32_rotl(v1203+v855+(v1223^v1231)+int32(1272893353), v1201) + v1231
	v1248 = base.I32_rotl(v1213+v859+(v1231^v1220^v1238)-int32(155497632), v1211) + v1238
	v1255 = base.I32_rotl(v851+v1220+(v1238^v1231^v1248)-int32(1094730640), v1218) + v1248
	v1258 = v1248 ^ v1255
	v1266 = base.I32_rotl(v846+(v1238^v1258+v1231)+int32(681279174), v1194) + v1255
	v1273 = base.I32_rotl(v1238+v856+(v1258^v1266)-int32(358537222), v1201) + v1266
	v1283 = base.I32_rotl(v1248+v860+(v1266^v1255^v1273)-int32(722521979), v1211) + v1273
	v1290 = base.I32_rotl(v850+v1255+(v1273^v1266^v1283)+int32(76029189), v1218) + v1283
	v1293 = v1283 ^ v1290
	v1301 = base.I32_rotl(v1273^v1293+v1266+v947-int32(640364487), v1194) + v1290
	v1308 = base.I32_rotl(v1273+v853+(v1293^v1301)-int32(421815835), v1201) + v1301
	v1318 = base.I32_rotl(v1283+v857+(v1301^v1290^v1308)+int32(530742520), v1211) + v1308
	v1325 = base.I32_rotl(v849+v1290+(v1308^v1301^v1318)-int32(995338651), v1218) + v1318
	v1329 = int32(-1)
	v1337 = int32(6)
	v1339 = base.I32_rotl(v1325|(v1308^v1329)^v1318+v1301+v856-int32(198630844), v1337) + v1325
	v1347 = int32(10)
	v1349 = base.I32_rotl(v1308+v859+(v1339|(v1318^v1329)^v1325)+int32(1126891415), v1347) + v1339
	v1357 = int32(15)
	v1359 = base.I32_rotl(v1318+v852+(v1349|(v1325^v1329)^v1339)-int32(1416354905), v1357) + v1349
	v1367 = int32(21)
	v1369 = base.I32_rotl(v848+v1325+(v1359|(v1339^v1329)^v1349)-int32(57434055), v1367) + v1359
	v1383 = base.I32_rotl(v1369|(v1349^v1329)^v1359+v1339+v853+int32(1700485571), v1337) + v1369
	v1393 = base.I32_rotl(v1349+v860+(v1383|(v1359^v1329)^v1369)-int32(1894986606), v1347) + v1383
	v1403 = base.I32_rotl(v1359+v851+(v1393|(v1369^v1329)^v1383)-int32(1051523), v1357) + v1393
	v1413 = base.I32_rotl(v847+v1369+(v1403|(v1383^v1329)^v1393)-int32(2054922799), v1367) + v1403
	v1427 = base.I32_rotl(v1413|(v1393^v1329)^v1403+v1383+v854+int32(1873313359), v1337) + v1413
	v1437 = base.I32_rotl(v1393+v857+(v1427|(v1403^v1329)^v1413)-int32(30611744), v1347) + v1427
	v1447 = base.I32_rotl(v1403+v850+(v1437|(v1413^v1329)^v1427)-int32(1560198380), v1357) + v1437
	v1457 = base.I32_rotl(v846+v1413+(v1447|(v1427^v1329)^v1437)+int32(1309151649), v1367) + v1447
	v1468 = base.I32_rotl(v1457|(v1437^v1329)^v1447+v1427+v855-int32(145523070), v1337) + v1457
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v1468 + v867
	v1481 = base.I32_rotl(v1437+v858+(v1468|(v1447^v1329)^v1457)-int32(1120210379), v1347) + v1468
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v865 + v1481
	v1494 = base.I32_rotl(v1447+v849+(v1481|(v1457^v1329)^v1468)+int32(718787259), v1357) + v1481
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v863 + v1494
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v861 + (base.I32_rotl(v1457+v947+(v1494|(v1468^v1329)^v1481)-int32(343485551), v1367) + v1494)
	v1510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v1510)
	v1512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1513 = int32(8)
	v1514 = int32(base.Ui32(v1512) >> (uint(v1513) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v1514)
	v1516 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 2))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v1516)
	v1518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v1518)
	v1520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v1520)
	v1522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v1524 = int32(base.Ui32(v1522) >> (uint(v1513) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))) = uint8(v1524)
	v1526 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v1526)
	v1528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 15, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))) = uint8(v1528)
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v1530)
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v1534 = int32(base.Ui32(v1532) >> (uint(v1513) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))) = uint8(v1534)
	v1536 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 2))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v1536)
	v1538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))) = uint8(v1538)
	v1540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v1540)
	v1542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1544 = int32(base.Ui32(v1542) >> (uint(v1513) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 13, 1))) = uint8(v1544)
	v1546 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 2))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 1))) = uint8(v1546)
	v1548 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 15, 1))) = uint8(v1548)
	return
}
func F_memset(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v17 int32
	_ = v17
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int64
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	v2 = l1
	if base.Ui32(int32(33)) <= base.Ui32(l2) {
		if l2 == int32(0) {
			return l0
		} else {
			base.MemoryFill(m, l0, v2, l2)
			return l0
		}
	} else {
		if l2 == int32(0) {
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v2)
			v17 = l0 + l2
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(1))), 0, 1))) = uint8(v2)
			if base.Ui32(l2) < base.Ui32(int32(3)) {
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(3))), 0, 1))) = uint8(v2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(2))), 0, 1))) = uint8(v2)
				if base.Ui32(l2) < base.Ui32(int32(7)) {
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v2)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(4))), 0, 1))) = uint8(v2)
					if base.Ui32(l2) < base.Ui32(int32(9)) {
					} else {
						v42 = (int32(0) - l0) & int32(3)
						v43 = l0 + v42
						v47 = v2 & int32(255) * int32(16843009)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v47
						v51 = (l2 - v42) & int32(60)
						v52 = v43 + v51
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-int32(4))), 0, 4))) = v47
						if base.Ui32(v51) < base.Ui32(int32(9)) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4))) = v47
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v47
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-int32(8))), 0, 4))) = v47
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-int32(12))), 0, 4))) = v47
							if base.Ui32(v51) < base.Ui32(int32(25)) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4))) = v47
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4))) = v47
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4))) = v47
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4))) = v47
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-int32(16))), 0, 4))) = v47
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-int32(20))), 0, 4))) = v47
								v78 = int32(24)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-v78)), 0, 4))) = v47
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-int32(28))), 0, 4))) = v47
								v87 = v43&int32(4) | v78
								v88 = v51 - v87
								if base.Ui32(v88) < base.Ui32(int32(32)) {
								} else {
									v93 = base.I64_extend_i32_u(v47) * int64(4294967297)
									v96 = v88
									v97 = v87 + v43
									for {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 8))) = v93
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(24))), 0, 8))) = v93
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(16))), 0, 8))) = v93
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(8))), 0, 8))) = v93
										v112 = int32(32)
										v115 = v96 - v112
										if base.Ui32(int32(31)) < base.Ui32(v115) {
											v96 = v115
											v97 = v97 + v112
											continue
										} else {
											break
										}
										break
									}
								}
							}
						}
					}
				}
			}
		}
		return l0
	}
}
func F_merge_buffers_1(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int64
	_ = v12
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int64
	_ = v33
	var v34 int64
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int64
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int64
	_ = v77
	var v92 int64
	_ = v92
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v95 int32
	_ = v95
	var v98 int64
	_ = v98
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v122 int64
	_ = v122
	var v129 int32
	_ = v129
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v172 int64
	_ = v172
	var v174 int64
	_ = v174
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
	var v184 int64
	_ = v184
	var v185 int32
	_ = v185
	var v186 int64
	_ = v186
	var v187 int64
	_ = v187
	var v193 int32
	_ = v193
	var v194 int64
	_ = v194
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v216 int32
	_ = v216
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int64
	_ = v234
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v308 int32
	_ = v308
	var v309 int64
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int64
	_ = v315
	var v316 int32
	_ = v316
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v396 int32
	_ = v396
	var v397 int64
	_ = v397
	var v398 int32
	_ = v398
	var v455 int32
	_ = v455
	var v471 int32
	_ = v471
	var v480 int32
	_ = v480
	v12 = int64(0)
	v22 = m.G0
	v24 = v22 - int32(48)
	m.G0 = v24
	v26 = int32(1)
	v29 = base.I32_div_s(l7-l6, int32(40))
	v31 = v29 + v26
	v33 = base.I64_div_u_s(l1, base.I64_extend_i32_u(v31))
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	if v37 == int32(2) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v47 = v12
	goto L3
L3:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1188, 4)))
	v49 = int32(12)
	v52 = int32(0)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 4)))
	v56 = F_init_queue(m, v24+v49, v31, v49, v52, v53, l0, v52, v52)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v40 = int32(40)
	goto L6
L5:
	;
	v40 = int32(16)
	goto L6
L6:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v40)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	v47 = v34 + base.I64_extend_i32_s(v42-v43)
	goto L3
L7:
	;
	return int32(0)
L8:
	;
	if v56 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	if base.Ui32(l6) <= base.Ui32(l7) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v480 = v26
	goto L11
L11:
	;
	m.G0 = v24 + int32(48)
	return v480
L12:
	;
	F_delete_queue(m, v24+int32(12))
	mBase = m.M
	v471 = m.ExcPending
	if v471 != 0 {
		goto L7
	} else {
		goto L81
	}
L13:
	;
	v455 = int32(0)
	goto L12
L14:
	;
	v69 = l6
	v71 = l4
	v77 = v12
	goto L17
L15:
	;
	v122 = v12
	goto L16
L16:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v129) {
		goto L24
	} else {
		goto L25
	}
L17:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(32))), 0, 8))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(8))), 0, 4))) = v71
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(16))), 0, 8)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32, int32, int32) int64)(m, l2, v69, v48)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L7
	} else {
		goto L19
	}
L18:
	;
	v122 = v98
	goto L16
L19:
	;
	if v94 == int64(-1) {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v98 = v92 + v77
	F_queue_insert(m, v24+int32(12), v69)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L7
	} else {
		goto L21
	}
L21:
	;
	v106 = v69 + int32(40)
	if base.Ui32(v106) <= base.Ui32(l7) {
		v69 = v106
		v71 = v71 + base.I32_wrap_i64(v94)
		v77 = v98
		goto L17
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 32, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 8, 4))) = l4
	if l3 != 0 {
		goto L56
	} else {
		goto L57
	}
L24:
	;
	goto L27
L25:
	;
	goto L26
L26:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v278 = v262
	goto L23
L27:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 12, 4)))
	if l3 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 12, 4))) = v169 + v48
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 8)))
	v174 = v172 - int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 8))) = v174
	if v174 != int64(0) {
		goto L37
	} else {
		goto L38
	}
L30:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4)))
	v158 = m.T0[v157].(func(*base.Module, int32, int32, int32, int32, int64) int32)(m, l0, l3, v155, v48, int64(1))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L7
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1236, 4)))
	v164 = m.T0[v163].(func(*base.Module, int32, int32) int32)(m, l0, v155)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L7
	} else {
		goto L35
	}
L33:
	;
	if v158 == int32(0) {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v455 = int32(1)
	goto L12
L35:
	;
	if v164 == int32(0) {
		goto L29
	} else {
		goto L36
	}
L36:
	;
	v455 = int32(1)
	goto L12
L37:
	;
	F__downheap(m, v24+int32(12), int32(1))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L7
	} else {
		goto L54
	}
L38:
	;
	v178 = int32(0)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 84, 4)))
	v181 = F_killed_ptr(m, v180)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L7
	} else {
		goto L39
	}
L39:
	;
	if v181 != 0 {
		v455 = v178
		goto L12
	} else {
		goto L40
	}
L40:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4)))
	v184 = m.T0[v183].(func(*base.Module, int32, int32, int32) int64)(m, l2, v154, v48)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L7
	} else {
		goto L41
	}
L41:
	;
	v186 = int64(1)
	v187 = v184 + v186
	if base.Ui64(v186) < base.Ui64(v187) {
		goto L37
	} else {
		goto L42
	}
L42:
	;
	if base.I32_wrap_i64(v187)-int32(1) != 0 {
		v455 = v178
		goto L12
	} else {
		goto L43
	}
L43:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4)))
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 32, 8)))
	v198 = F_queue_remove(m, v24+int32(12), int32(1))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L7
	} else {
		goto L44
	}
L44:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	v216 = v200 + int32(4)
	goto L46
L45:
	;
	if base.Ui32(int32(1)) < base.Ui32(v252) {
		goto L27
	} else {
		goto L53
	}
L46:
	;
	if base.Ui32(v200+v206<<(uint(int32(2))%32)) < base.Ui32(v216) {
		v252 = v206
		goto L45
	} else {
		goto L48
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))) = v193
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 32, 8))) = v234 + v194
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	v252 = v247
	goto L45
L48:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4)))
	v234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 32, 8)))
	if v193 == v233+v48*base.I32_wrap_i64(v234) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 32, 8))) = v234 + v194
	v252 = v206
	goto L45
L50:
	;
	goto L51
L51:
	;
	if v233 != v193+v48*base.I32_wrap_i64(v194) {
		v216 = v216 + int32(4)
		goto L46
	} else {
		goto L52
	}
L52:
	;
	goto L47
L53:
	;
	v278 = v200
	goto L23
L54:
	;
	goto L27
L55:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 8))) = v122
	goto L13
L56:
	;
	goto L59
L57:
	;
	goto L58
L58:
	;
	goto L67
L59:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 12, 4)))
	v309 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 24, 8)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4)))
	v311 = m.T0[v310].(func(*base.Module, int32, int32, int32, int32, int64) int32)(m, l0, l3, v308, v48, v309)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L7
	} else {
		goto L61
	}
L60:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v47
	goto L55
L61:
	;
	if v311 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v455 = int32(1)
	goto L12
L63:
	;
	goto L64
L64:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4)))
	v315 = m.T0[v314].(func(*base.Module, int32, int32, int32) int64)(m, l2, v284, v48)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L7
	} else {
		goto L65
	}
L65:
	;
	if base.Ui64(v315-int64(1)) < base.Ui64(int64(-2)) {
		goto L59
	} else {
		goto L66
	}
L66:
	;
	goto L60
L67:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 24, 4)))
	v344 = v48 * v343
	if v344 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L55
L69:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 12, 4)))
	v350 = int32(0)
	goto L72
L70:
	;
	goto L71
L71:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4)))
	v397 = m.T0[v396].(func(*base.Module, int32, int32, int32) int64)(m, l2, v284, v48)
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L7
	} else {
		goto L79
	}
L72:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1236, 4)))
	v370 = m.T0[v369].(func(*base.Module, int32, int32) int32)(m, l0, v350+v345)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L7
	} else {
		goto L74
	}
L73:
	;
	goto L71
L74:
	;
	if v370 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v455 = int32(1)
	goto L12
L76:
	;
	goto L77
L77:
	;
	v373 = v350 + v48
	if v344 != v373 {
		v350 = v373
		goto L72
	} else {
		goto L78
	}
L78:
	;
	goto L73
L79:
	;
	if base.Ui64(v397-int64(1)) < base.Ui64(int64(-2)) {
		goto L67
	} else {
		goto L80
	}
L80:
	;
	goto L68
L81:
	;
	v480 = v455
	goto L11
}
func F_mult(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v126 int64
	_ = v126
	var v131 int32
	_ = v131
	var v132 int64
	_ = v132
	var v135 int64
	_ = v135
	var v137 int64
	_ = v137
	var v140 int64
	_ = v140
	var v142 int32
	_ = v142
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v211 int32
	_ = v211
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v16 = base.B2i32(v14 < v15)
	if v14 < v15 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 8))) = int64(0)
	v65 = v58 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v65
	if v22 <= int32(0) {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v46 = int32(4)<<(uint(v25)%32) + int32(20)
	v47 = v42 + v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v47) <= base.Ui32(v48) {
		goto L12
	} else {
		goto L13
	}
L3:
	;
	v17 = l1
	goto L5
L4:
	;
	v17 = l0
	goto L5
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v14 < v15 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v19 = l0
	goto L8
L7:
	;
	v19 = l1
	goto L8
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	v22 = v20 + v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v25 = v18 + base.B2i32(v23 < v22)
	if int32(15) < v25 {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v32 = l2 + v25<<(uint(int32(2))%32) + int32(12)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v33 == int32(0) {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v36
	v58 = v33
	goto L1
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = int32(1) << (uint(v25) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v25
	v58 = v55
	goto L1
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v47
	v55 = v42
	goto L11
L13:
	;
	goto L14
L14:
	;
	v51 = F___wrap_malloc(m, v46)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	v55 = v51
	goto L11
L17:
	;
	if int32(0) < v20 {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v73 = v22<<(uint(int32(2))%32) + v58 + int32(20)
	v75 = v58 + int32(24)
	if base.Ui32(v75) < base.Ui32(v73) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v77 = v73
	goto L21
L20:
	;
	v77 = v75
	goto L21
L21:
	;
	v84 = (v77-v58-int32(21))&int32(-4) + int32(4)
	if v84 == int32(0) {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	base.MemoryFill(m, v65, int32(0), v84)
	goto L17
L23:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v94 = int32(2)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v103 = v65
	v106 = v93
	goto L26
L24:
	;
	v168 = v65
	goto L25
L25:
	;
	if v22 <= int32(0) {
		v211 = v22
		goto L35
	} else {
		goto L36
	}
L26:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	if v114 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v168 = v165
	goto L25
L28:
	;
	v119 = int32(0)
	v126 = int64(0)
	goto L31
L29:
	;
	goto L30
L30:
	;
	v160 = int32(4)
	v163 = v106 + v160
	if base.Ui32(v163) < base.Ui32(v93+v20<<(uint(v94)%32)) {
		v103 = v103 + v160
		v106 = v163
		goto L26
	} else {
		goto L34
	}
L31:
	;
	v131 = v119 + v103
	v132 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))))
	v135 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v119)), 0, 4))))
	v137 = v126 + v132 + v135*base.I64_extend_i32_u(v114)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = uint32(v137)
	v140 = int64(base.Ui64(v137) >> (uint(int64(32)) % 64))
	v142 = v119 + int32(4)
	if base.Ui32(v97+v142) < base.Ui32(v97+v21<<(uint(v94)%32)) {
		v119 = v142
		v126 = v140
		goto L31
	} else {
		goto L33
	}
L32:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+v103)), 0, 4))) = uint32(v140)
	goto L30
L33:
	;
	goto L32
L34:
	;
	goto L27
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4))) = v211
	return v58
L36:
	;
	v187 = v22<<(uint(int32(2))%32) + v168 - int32(4)
	v190 = v22
	goto L37
L37:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	if v199 != 0 {
		v211 = v190
		goto L35
	} else {
		goto L39
	}
L38:
	;
	v211 = int32(0)
	goto L35
L39:
	;
	v202 = int32(1)
	if v202 < v190 {
		v187 = v187 - int32(4)
		v190 = v190 - v202
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
}
func F_multadd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v61 int64
	_ = v61
	var v64 int64
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int64
	_ = v75
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
	var v86 int32
	_ = v86
	var v91 int64
	_ = v91
	var v93 int64
	_ = v93
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v105 int64
	_ = v105
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int64
	_ = v184
	var v186 int32
	_ = v186
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	v11 = int32(1)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v12 <= v11 {
		v15 = v11
	} else {
		v15 = v12
	}
	v17 = v15 & int32(3)
	v18 = base.I64_extend_i32_s(l1)
	v19 = base.I64_extend_i32_s(l2)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if int32(4) <= v12 {
		v26 = v20
		v27 = v15 & int32(2147483644)
		v29 = v19
		for {
			v35 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))))
			v37 = v35*v18 + v29
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = uint32(v37)
			v39 = int32(4)
			v40 = v26 + v39
			v41 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))))
			v43 = int64(32)
			v45 = v41*v18 + int64(base.Ui64(v37)>>(uint(v43)%64))
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = uint32(v45)
			v48 = v26 + int32(8)
			v49 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))))
			v53 = v49*v18 + int64(base.Ui64(v45)>>(uint(v43)%64))
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = uint32(v53)
			v56 = v26 + int32(12)
			v57 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))))
			v61 = v57*v18 + int64(base.Ui64(v53)>>(uint(v43)%64))
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = uint32(v61)
			v64 = int64(base.Ui64(v61) >> (uint(v43) % 64))
			v66 = v26 + int32(16)
			v68 = v27 - v39
			if v68 != 0 {
				v26 = v66
				v27 = v68
				v29 = v64
				continue
			} else {
				break
			}
			break
		}
		if v17 == int32(0) {
			v105 = v64
		} else {
			v72 = v66
			v75 = v64
			v82 = v72
			v85 = v75
			v86 = v17
			for {
				v91 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))))
				v93 = v91*v18 + v85
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = uint32(v93)
				v98 = int64(base.Ui64(v93) >> (uint(int64(32)) % 64))
				v100 = v86 - int32(1)
				if v100 != 0 {
					v82 = v82 + int32(4)
					v85 = v98
					v86 = v100
					continue
				} else {
					break
				}
				break
			}
			v105 = v98
		}
	} else {
		v72 = v20
		v75 = v19
		v82 = v72
		v85 = v75
		v86 = v17
		for {
			v91 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))))
			v93 = v91*v18 + v85
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = uint32(v93)
			v98 = int64(base.Ui64(v93) >> (uint(int64(32)) % 64))
			v100 = v86 - int32(1)
			if v100 != 0 {
				v82 = v82 + int32(4)
				v85 = v98
				v86 = v100
				continue
			} else {
				break
			}
			break
		}
		v105 = v98
	}
	if v105 == int64(0) {
		return l0
	} else {
		v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v12 < v114 {
			v197 = l0
			v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v12<<(uint(int32(2))%32))), 0, 4))) = uint32(v105)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 4))) = v12 + int32(1)
			return v197
		} else {
			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v118 = v116 + int32(1)
			if int32(14) < v116 {
				v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
				v139 = int32(4)<<(uint(v118)%32) + int32(20)
				v140 = v135 + v139
				v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
				if base.Ui32(v140) <= base.Ui32(v141) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v140
					v148 = v135
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 8, 4))) = int32(1) << (uint(v118) % 32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4))) = v118
					v151 = v148
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4))) = v151 + int32(20)
					v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v164 = v160<<(uint(int32(2))%32) + int32(8)
					if v164 != 0 {
						v165 = int32(12)
						base.MemoryCopy(m, v151+v165, l0+v165, v164)
					} else {
					}
					v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					if base.Ui32(v170) <= base.Ui32(l0) {
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
						if base.Ui32(l0) < base.Ui32(v172) {
							v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if int32(15) < v186 {
								v197 = v151
							} else {
								v193 = l3 + v186<<(uint(int32(2))%32) + int32(12)
								v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v194
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = l0
								v197 = v151
							}
						} else {
							if l0 == int32(0) {
							} else {
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v177 == int32(0) {
								} else {
									v181 = F_malloc_usable_size(m, l0)
									mBase = m.M
									v184 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v181))
								}
							}
							F_dlfree(m, l0)
							mBase = m.M
							v197 = v151
						}
					} else {
						if l0 == int32(0) {
						} else {
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v177 == int32(0) {
							} else {
								v181 = F_malloc_usable_size(m, l0)
								mBase = m.M
								v184 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v181))
							}
						}
						F_dlfree(m, l0)
						mBase = m.M
						v197 = v151
					}
					v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v12<<(uint(int32(2))%32))), 0, 4))) = uint32(v105)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 4))) = v12 + int32(1)
					return v197
				} else {
					v144 = F___wrap_malloc(m, v139)
					mBase = m.M
					v147 = m.ExcPending
					if v147 != 0 {
						return int32(0)
					} else {
						v148 = v144
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 8, 4))) = int32(1) << (uint(v118) % 32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4))) = v118
						v151 = v148
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4))) = v151 + int32(20)
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v164 = v160<<(uint(int32(2))%32) + int32(8)
						if v164 != 0 {
							v165 = int32(12)
							base.MemoryCopy(m, v151+v165, l0+v165, v164)
						} else {
						}
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						if base.Ui32(v170) <= base.Ui32(l0) {
							v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
							if base.Ui32(l0) < base.Ui32(v172) {
								v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if int32(15) < v186 {
									v197 = v151
								} else {
									v193 = l3 + v186<<(uint(int32(2))%32) + int32(12)
									v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v194
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = l0
									v197 = v151
								}
							} else {
								if l0 == int32(0) {
								} else {
									v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v177 == int32(0) {
									} else {
										v181 = F_malloc_usable_size(m, l0)
										mBase = m.M
										v184 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v181))
									}
								}
								F_dlfree(m, l0)
								mBase = m.M
								v197 = v151
							}
						} else {
							if l0 == int32(0) {
							} else {
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v177 == int32(0) {
								} else {
									v181 = F_malloc_usable_size(m, l0)
									mBase = m.M
									v184 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v181))
								}
							}
							F_dlfree(m, l0)
							mBase = m.M
							v197 = v151
						}
						v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v12<<(uint(int32(2))%32))), 0, 4))) = uint32(v105)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 4))) = v12 + int32(1)
						return v197
					}
				}
			} else {
				v125 = l3 + v118<<(uint(int32(2))%32) + int32(12)
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
				if v126 == int32(0) {
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
					v139 = int32(4)<<(uint(v118)%32) + int32(20)
					v140 = v135 + v139
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
					if base.Ui32(v140) <= base.Ui32(v141) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v140
						v148 = v135
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 8, 4))) = int32(1) << (uint(v118) % 32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4))) = v118
						v151 = v148
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4))) = v151 + int32(20)
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v164 = v160<<(uint(int32(2))%32) + int32(8)
						if v164 != 0 {
							v165 = int32(12)
							base.MemoryCopy(m, v151+v165, l0+v165, v164)
						} else {
						}
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						if base.Ui32(v170) <= base.Ui32(l0) {
							v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
							if base.Ui32(l0) < base.Ui32(v172) {
								v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if int32(15) < v186 {
									v197 = v151
								} else {
									v193 = l3 + v186<<(uint(int32(2))%32) + int32(12)
									v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v194
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = l0
									v197 = v151
								}
							} else {
								if l0 == int32(0) {
								} else {
									v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v177 == int32(0) {
									} else {
										v181 = F_malloc_usable_size(m, l0)
										mBase = m.M
										v184 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v181))
									}
								}
								F_dlfree(m, l0)
								mBase = m.M
								v197 = v151
							}
						} else {
							if l0 == int32(0) {
							} else {
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v177 == int32(0) {
								} else {
									v181 = F_malloc_usable_size(m, l0)
									mBase = m.M
									v184 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v181))
								}
							}
							F_dlfree(m, l0)
							mBase = m.M
							v197 = v151
						}
						v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v12<<(uint(int32(2))%32))), 0, 4))) = uint32(v105)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 4))) = v12 + int32(1)
						return v197
					} else {
						v144 = F___wrap_malloc(m, v139)
						mBase = m.M
						v147 = m.ExcPending
						if v147 != 0 {
							return int32(0)
						} else {
							v148 = v144
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 8, 4))) = int32(1) << (uint(v118) % 32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4))) = v118
							v151 = v148
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4))) = v151 + int32(20)
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v164 = v160<<(uint(int32(2))%32) + int32(8)
							if v164 != 0 {
								v165 = int32(12)
								base.MemoryCopy(m, v151+v165, l0+v165, v164)
							} else {
							}
							v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							if base.Ui32(v170) <= base.Ui32(l0) {
								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
								if base.Ui32(l0) < base.Ui32(v172) {
									v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if int32(15) < v186 {
										v197 = v151
									} else {
										v193 = l3 + v186<<(uint(int32(2))%32) + int32(12)
										v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v194
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = l0
										v197 = v151
									}
								} else {
									if l0 == int32(0) {
									} else {
										v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v177 == int32(0) {
										} else {
											v181 = F_malloc_usable_size(m, l0)
											mBase = m.M
											v184 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v181))
										}
									}
									F_dlfree(m, l0)
									mBase = m.M
									v197 = v151
								}
							} else {
								if l0 == int32(0) {
								} else {
									v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v177 == int32(0) {
									} else {
										v181 = F_malloc_usable_size(m, l0)
										mBase = m.M
										v184 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v181))
									}
								}
								F_dlfree(m, l0)
								mBase = m.M
								v197 = v151
							}
							v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v12<<(uint(int32(2))%32))), 0, 4))) = uint32(v105)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 4))) = v12 + int32(1)
							return v197
						}
					}
				} else {
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v129
					v151 = v126
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4))) = v151 + int32(20)
					v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v164 = v160<<(uint(int32(2))%32) + int32(8)
					if v164 != 0 {
						v165 = int32(12)
						base.MemoryCopy(m, v151+v165, l0+v165, v164)
					} else {
					}
					v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					if base.Ui32(v170) <= base.Ui32(l0) {
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
						if base.Ui32(l0) < base.Ui32(v172) {
							v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if int32(15) < v186 {
								v197 = v151
							} else {
								v193 = l3 + v186<<(uint(int32(2))%32) + int32(12)
								v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v194
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = l0
								v197 = v151
							}
						} else {
							if l0 == int32(0) {
							} else {
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v177 == int32(0) {
								} else {
									v181 = F_malloc_usable_size(m, l0)
									mBase = m.M
									v184 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v181))
								}
							}
							F_dlfree(m, l0)
							mBase = m.M
							v197 = v151
						}
					} else {
						if l0 == int32(0) {
						} else {
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v177 == int32(0) {
							} else {
								v181 = F_malloc_usable_size(m, l0)
								mBase = m.M
								v184 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v181))
							}
						}
						F_dlfree(m, l0)
						mBase = m.M
						v197 = v151
					}
					v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v12<<(uint(int32(2))%32))), 0, 4))) = uint32(v105)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 4))) = v12 + int32(1)
					return v197
				}
			}
		}
	}
}
