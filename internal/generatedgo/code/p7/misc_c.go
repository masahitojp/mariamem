package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__CheckProbablePrime(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v305 int32
	_ = v305
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v381 int32
	_ = v381
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v435 int32
	_ = v435
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v486 int32
	_ = v486
	var v490 int32
	_ = v490
	var v495 int32
	_ = v495
	var v501 int32
	_ = v501
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v541 int32
	_ = v541
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v570 int64
	_ = v570
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v603 int64
	_ = v603
	var v604 int64
	_ = v604
	var v606 int64
	_ = v606
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int64
	_ = v613
	var v619 int32
	_ = v619
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v637 int32
	_ = v637
	var v644 int32
	_ = v644
	var v651 int32
	_ = v651
	var v659 int32
	_ = v659
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v697 int32
	_ = v697
	var v702 int32
	_ = v702
	var v716 int32
	_ = v716
	var v724 int32
	_ = v724
	var v728 int32
	_ = v728
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v750 int32
	_ = v750
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v826 int32
	_ = v826
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v841 int32
	_ = v841
	var v844 int32
	_ = v844
	var v850 int32
	_ = v850
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v866 int32
	_ = v866
	var v868 int32
	_ = v868
	var v870 int32
	_ = v870
	var v874 int32
	_ = v874
	var v877 int32
	_ = v877
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v898 int32
	_ = v898
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v938 int32
	_ = v938
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v959 int32
	_ = v959
	var v963 int32
	_ = v963
	var v967 int32
	_ = v967
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v983 int32
	_ = v983
	var v1001 int32
	_ = v1001
	var v1013 int32
	_ = v1013
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1019 int32
	_ = v1019
	var v1022 int32
	_ = v1022
	var v1025 int32
	_ = v1025
	var v1035 int32
	_ = v1035
	var v1040 int32
	_ = v1040
	var v1042 int32
	_ = v1042
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1057 int32
	_ = v1057
	var v1060 int32
	_ = v1060
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1069 int32
	_ = v1069
	var v1076 int32
	_ = v1076
	var v1079 int32
	_ = v1079
	var v1086 int32
	_ = v1086
	var v1089 int32
	_ = v1089
	var v1096 int32
	_ = v1096
	var v1099 int32
	_ = v1099
	var v1106 int32
	_ = v1106
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1117 int32
	_ = v1117
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1132 int32
	_ = v1132
	var v1136 int32
	_ = v1136
	var v1146 int32
	_ = v1146
	var v1150 int32
	_ = v1150
	var v1158 int32
	_ = v1158
	var v1166 int32
	_ = v1166
	v7 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(10320)
	m.G0 = v12
	v14 = int32(-173)
	if l4 == v7 {
		v1166 = v14
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(10320)
	return v1166
L2:
	;
	if base.Ui32(l3-int32(8193)) < base.Ui32(int32(-6145)) {
		v1166 = v14
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	v24 = v12 + int32(4128)
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v1060 = v12 + int32(4128)
	if v1060 != 0 {
		goto L277
	} else {
		goto L278
	}
L5:
	;
	goto L24
L6:
	;
	v29 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v29
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 1))) = uint8(v29)
	v35 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v35)
	goto L8
L7:
	;
	goto L8
L8:
	;
	if v12 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v37 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v37
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))) = uint8(v37)
	v43 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 2))) = uint16(v43)
	goto L11
L10:
	;
	goto L11
L11:
	;
	goto L13
L13:
	;
	goto L14
L14:
	;
	goto L16
L16:
	;
	goto L17
L17:
	;
	goto L19
L19:
	;
	goto L20
L20:
	;
	goto L22
L22:
	;
	goto L23
L23:
	;
	goto L5
L24:
	;
	if l1 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v448 = v12 + int32(4128)
	v449 = int32(15989024)
	v451 = int32(base.Ui32(l3) >> (uint(int32(4)) % 32))
	v458 = m.G0
	v460 = v458 - int32(16)
	v461 = int32(-98)
	if v448 == int32(0) {
		v644 = v461
		goto L137
	} else {
		goto L138
	}
L26:
	;
	v444 = l0
	goto L25
L27:
	;
	goto L28
L28:
	;
	v81 = v12 + int32(8256)
	v83 = v12 + int32(6192)
	if v81 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v335 = v12 + int32(6192)
	if v335 != 0 {
		goto L102
	} else {
		goto L103
	}
L30:
	;
	goto L49
L31:
	;
	v88 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 2))) = uint16(v88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4))) = v88
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 1))) = uint8(v88)
	v94 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2, 2))) = uint16(v94)
	goto L33
L32:
	;
	goto L33
L33:
	;
	if v83 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v96 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 2))) = uint16(v96)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4))) = v96
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 1))) = uint8(v96)
	v102 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 2, 2))) = uint16(v102)
	goto L36
L35:
	;
	goto L36
L36:
	;
	goto L38
L38:
	;
	goto L39
L39:
	;
	goto L41
L41:
	;
	goto L42
L42:
	;
	goto L44
L44:
	;
	goto L45
L45:
	;
	goto L47
L47:
	;
	goto L48
L48:
	;
	goto L30
L49:
	;
	v138 = v12 + int32(8256)
	v142 = int32(base.Ui32(l3)>>(uint(int32(1))%32)) - int32(100)
	v148 = int32(-98)
	if v138 == int32(0) {
		v185 = v148
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v185 != 0 {
		v332 = v185
		v333 = v7
		goto L29
	} else {
		goto L58
	}
L51:
	;
	goto L50
L52:
	;
	if v142 < int32(0) {
		v185 = v148
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v153 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 2))) = uint16(v153)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4))) = v153
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 1))) = uint8(v153)
	v160 = int32(base.Ui32(v142) >> (uint(int32(5)) % 32))
	v162 = v160 & int32(65535)
	v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 2, 2))))
	if base.Ui32(v163) <= base.Ui32(v162) {
		v185 = v148
		goto L51
	} else {
		goto L54
	}
L54:
	;
	v166 = v12 + int32(8264)
	v169 = v162 << (uint(int32(2)) % 32)
	v171 = v169 + int32(4)
	if v171 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	base.MemoryFill(m, v166, int32(0), v171)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v174 = int32(1)
	v175 = v160 + v174
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 2))) = uint16(v175)
	v177 = v169 + v166
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v178 | v174<<(uint(v142)%32)
	v185 = int32(0)
	goto L51
L58:
	;
	v191 = F_sp_sub(m, l0, l1, v12+int32(6192))
	mBase = m.M
	if v191 != 0 {
		v332 = v191
		v333 = v7
		goto L29
	} else {
		goto L59
	}
L59:
	;
	v193 = v12 + int32(6192)
	v199 = base.B2i32(v193 == int32(0))
	v202 = v199 | v199
	if v193 == v193 {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	if v236 != 0 {
		v332 = v236
		v333 = v7
		goto L29
	} else {
		goto L74
	}
L61:
	;
	goto L60
L62:
	;
	v232 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 1))) = uint8(v232)
	v236 = v232
	goto L61
L63:
	;
	v224 = int32(-98)
	if v193 != v193 {
		v236 = v224
		goto L61
	} else {
		goto L72
	}
L64:
	;
	if v202 != 0 {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 2))))
	v206 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 2, 2))))
	if base.Ui32(v206) < base.Ui32(v205) {
		v236 = int32(-98)
		goto L61
	} else {
		goto L66
	}
L66:
	;
	if v205 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 2))) = uint16(v222)
	goto L62
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 8, 4))) = int32(0)
	goto L67
L69:
	;
	goto L70
L70:
	;
	v213 = v205 << (uint(int32(2)) % 32)
	if v213 == int32(0) {
		goto L67
	} else {
		goto L71
	}
L71:
	;
	v217 = v12 + int32(6200)
	base.MemoryCopy(m, v217, v217, v213)
	goto L67
L72:
	;
	if v202^int32(1) == int32(0) {
		v236 = v224
		goto L61
	} else {
		goto L73
	}
L73:
	;
	goto L62
L74:
	;
	v238 = v12 + int32(6192)
	v240 = v12 + int32(8256)
	if v238 == v240 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v332 = int32(0)
	v333 = base.B2i32(v328 == int32(1))
	goto L29
L76:
	;
	v328 = int32(0)
	goto L75
L77:
	;
	goto L78
L78:
	;
	v248 = int32(-1)
	if v238 == int32(0) {
		v317 = v248
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v328 = v317
	goto L75
L80:
	;
	if v240 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v328 = int32(1)
	goto L75
L82:
	;
	goto L83
L83:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 4, 1))))
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 4, 1))))
	if base.Ui32(v255) < base.Ui32(v254) {
		v317 = v248
		goto L79
	} else {
		goto L84
	}
L84:
	;
	v257 = int32(1)
	if base.Ui32(v254) < base.Ui32(v255) {
		v317 = v257
		goto L79
	} else {
		goto L85
	}
L85:
	;
	v259 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 2))))
	v260 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 2))))
	if base.Ui32(v260) < base.Ui32(v259) {
		v305 = v257
		goto L86
	} else {
		goto L87
	}
L86:
	;
	if v254 == int32(1) {
		goto L98
	} else {
		goto L99
	}
L87:
	;
	if base.Ui32(v259) < base.Ui32(v260) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v305 = int32(-1)
	goto L86
L89:
	;
	v263 = int32(0)
	if v259 == v263 {
		v305 = v263
		goto L86
	} else {
		goto L90
	}
L90:
	;
	v271 = v259<<(uint(int32(2))%32) + int32(4)
	v274 = v238 + v271
	v275 = v240 + v271
	v280 = v259 + int32(1)
	goto L91
L91:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	if base.Ui32(v282) < base.Ui32(v281) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v305 = v263
	goto L86
L93:
	;
	v305 = int32(1)
	goto L86
L94:
	;
	goto L95
L95:
	;
	if base.Ui32(v281) < base.Ui32(v282) {
		goto L88
	} else {
		goto L96
	}
L96:
	;
	v286 = int32(4)
	v291 = v280 - int32(1)
	if int32(2) <= v291 {
		v274 = v274 - v286
		v275 = v275 - v286
		v280 = v291
		goto L91
	} else {
		goto L97
	}
L97:
	;
	goto L92
L98:
	;
	v313 = int32(0) - v305
	goto L100
L99:
	;
	v313 = v305
	goto L100
L100:
	;
	v317 = v313
	goto L79
L101:
	;
	v421 = v12 + int32(8256)
	if v421 != 0 {
		goto L128
	} else {
		goto L129
	}
L102:
	;
	v339 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 2, 2))))
	v341 = v339 << (uint(int32(2)) % 32)
	v342 = base.AtomicFence(m)
	v344 = v12 + int32(6200)
	if v344&int32(3) == int32(0) {
		v387 = v341
		v388 = v344
		goto L106
	} else {
		goto L107
	}
L103:
	;
	goto L104
L104:
	;
	goto L101
L105:
	;
	v411 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))) = uint16(v411)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 8, 4))) = v411
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 1))) = uint8(v411)
	goto L104
L106:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v387) {
		goto L118
	} else {
		goto L119
	}
L107:
	;
	if v339 == int32(0) {
		goto L105
	} else {
		goto L108
	}
L108:
	;
	v351 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 8, 1))) = uint8(v351)
	v354 = v12 + int32(6201)
	if v354&int32(3) == v351 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v387 = v341 - int32(1)
	v388 = v354
	goto L106
L110:
	;
	goto L111
L111:
	;
	v361 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 9, 1))) = uint8(v361)
	v364 = v12 + int32(6202)
	if v364&int32(3) == v361 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v387 = v341 - int32(2)
	v388 = v364
	goto L106
L113:
	;
	goto L114
L114:
	;
	v371 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 10, 1))) = uint8(v371)
	v374 = v12 + int32(6203)
	if v374&int32(3) == v371 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v387 = v341 - int32(3)
	v388 = v374
	goto L106
L116:
	;
	goto L117
L117:
	;
	v381 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 11, 1))) = uint8(v381)
	v387 = v341 - int32(4)
	v388 = v12 + int32(6204)
	goto L106
L118:
	;
	v392 = v387 & int32(-4)
	if v392 != 0 {
		goto L121
	} else {
		goto L122
	}
L119:
	;
	v398 = v387
	v399 = v388
	goto L120
L120:
	;
	if v398 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L121:
	;
	base.MemoryFill(m, v388, int32(0), v392)
	goto L123
L122:
	;
	goto L123
L123:
	;
	v398 = v387 & int32(3)
	v399 = v388 + v392
	goto L120
L124:
	;
	v407 = base.AtomicFence(m)
	goto L105
L125:
	;
	if v398 == int32(0) {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	base.MemoryFill(m, v399, int32(0), v398)
	goto L124
L127:
	;
	if v332 != 0 {
		v1057 = v332
		goto L4
	} else {
		goto L134
	}
L128:
	;
	v423 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 2))))
	if v423 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	goto L130
L130:
	;
	goto L127
L131:
	;
	v435 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 2))) = uint16(v435)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 8, 4))) = v435
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 1))) = uint8(v435)
	goto L130
L132:
	;
	v427 = v423 << (uint(int32(2)) % 32)
	if v427 == int32(0) {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	base.MemoryFill(m, v12+int32(8264), int32(0), v427)
	goto L131
L134:
	;
	if v333 == int32(0) {
		v1057 = v332
		goto L4
	} else {
		goto L135
	}
L135:
	;
	v444 = l1
	goto L25
L136:
	;
	if v644 != 0 {
		v1057 = v644
		goto L4
	} else {
		goto L165
	}
L137:
	;
	goto L136
L138:
	;
	if v451 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v465 = v449
	goto L141
L140:
	;
	v465 = int32(1)
	goto L141
L141:
	;
	if v465 == int32(0) {
		v644 = v461
		goto L137
	} else {
		goto L142
	}
L142:
	;
	v468 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 2, 2))))
	if base.Ui32(v468<<(uint(int32(2))%32)) < base.Ui32(v451) {
		v644 = v461
		goto L137
	} else {
		goto L143
	}
L143:
	;
	v473 = v451 + int32(3)
	v475 = int32(base.Ui32(v473) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 2))) = uint16(v475)
	v478 = v451 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v451) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v486 = v473
	v490 = v12 + int32(4136)
	goto L147
L145:
	;
	v520 = v478
	goto L146
L146:
	;
	v524 = int32(0)
	if v524 <= v520 {
		goto L150
	} else {
		goto L151
	}
L147:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449+v486-int32(7))), 0, 4)))
	v501 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 4))) = int32(base.Ui32((v495^base.I32_rotr(v495, int32(16)))&int32(-16711936))>>(uint(v501)%32)) ^ base.I32_rotr(v495, v501)
	v507 = int32(4)
	v510 = v486 - v507
	if base.Ui32(int32(6)) < base.Ui32(v510) {
		v486 = v510
		v490 = v490 + v507
		goto L147
	} else {
		goto L149
	}
L148:
	;
	v520 = v510 - int32(4)
	goto L146
L149:
	;
	goto L148
L150:
	;
	v528 = v12 + int32(4136)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528+v475<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v520 - int32(1) {
	case 0:
		goto L154
	case 1:
		goto L155
	default:
		goto L153
	}
L151:
	;
	v553 = v475
	goto L152
L152:
	;
	v554 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 14, 2))) = uint16(v554)
	v557 = v553 & v554
	if v557 == int32(0) {
		v637 = v524
		goto L156
	} else {
		goto L157
	}
L153:
	;
	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15989024, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528+v478)), 0, 1))) = uint8(v549)
	v551 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 2))))
	v553 = v551
	goto L152
L154:
	;
	v546 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15989024, 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+v528-int32(2))), 0, 1))) = uint8(v546)
	goto L153
L155:
	;
	v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15989024, 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+v528-int32(3))), 0, 1))) = uint8(v541)
	goto L154
L156:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 2))) = uint16(v637)
	v644 = int32(0)
	goto L137
L157:
	;
	if v553&int32(1) != 0 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v562 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 14, 2))))
	v566 = v557 - int32(1)
	v570 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(4136)+v566<<(uint(int32(2))%32))), 0, 4))))
	v576 = v562 & base.I32_wrap_i64(int64(base.Ui64(v570-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 14, 2))) = uint16(v576)
	v578 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 14, 2))))
	v580 = v566
	v581 = v578 + v553
	goto L160
L159:
	;
	v580 = v557
	v581 = v553
	goto L160
L160:
	;
	if v553&int32(65535) == int32(1) {
		v637 = v581
		goto L156
	} else {
		goto L161
	}
L161:
	;
	v586 = int32(2)
	v594 = v448 + v580<<(uint(v586)%32)
	v596 = v580 + v586
	v598 = v581
	goto L162
L162:
	;
	v600 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 14, 2))))
	v603 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594+int32(4))), 0, 4))))
	v604 = int64(1)
	v606 = int64(32)
	v609 = v600 & base.I32_wrap_i64(int64(base.Ui64(v603-v604)>>(uint(v606)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 14, 2))) = uint16(v609)
	v611 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 14, 2))))
	v612 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 14, 2))))
	v613 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 4))))
	v619 = v612 & base.I32_wrap_i64(int64(base.Ui64(v613-v604)>>(uint(v606)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 14, 2))) = uint16(v619)
	v623 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 14, 2))))
	v625 = v623 + (v611 + v598)
	v626 = int32(2)
	v627 = v596 - v626
	if v626 < v627 {
		v594 = v594 - int32(8)
		v596 = v627
		v598 = v625
		goto L162
	} else {
		goto L164
	}
L163:
	;
	v637 = v625
	goto L156
L164:
	;
	goto L163
L165:
	;
	v651 = v12 + int32(4128)
	if v444 == v651 {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	v1057 = int32(0)
	goto L4
L167:
	;
	if v739 == int32(-1) {
		goto L166
	} else {
		goto L193
	}
L168:
	;
	v739 = int32(0)
	goto L167
L169:
	;
	goto L170
L170:
	;
	v659 = int32(-1)
	if v444 == int32(0) {
		v728 = v659
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v739 = v728
	goto L167
L172:
	;
	if v651 == int32(0) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v739 = int32(1)
	goto L167
L174:
	;
	goto L175
L175:
	;
	v665 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 4, 1))))
	v666 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 4, 1))))
	if base.Ui32(v666) < base.Ui32(v665) {
		v728 = v659
		goto L171
	} else {
		goto L176
	}
L176:
	;
	v668 = int32(1)
	if base.Ui32(v665) < base.Ui32(v666) {
		v728 = v668
		goto L171
	} else {
		goto L177
	}
L177:
	;
	v670 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 2))))
	v671 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 2))))
	if base.Ui32(v671) < base.Ui32(v670) {
		v716 = v668
		goto L178
	} else {
		goto L179
	}
L178:
	;
	if v665 == int32(1) {
		goto L190
	} else {
		goto L191
	}
L179:
	;
	if base.Ui32(v670) < base.Ui32(v671) {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v716 = int32(-1)
	goto L178
L181:
	;
	v674 = int32(0)
	if v670 == v674 {
		v716 = v674
		goto L178
	} else {
		goto L182
	}
L182:
	;
	v682 = v670<<(uint(int32(2))%32) + int32(4)
	v685 = v444 + v682
	v686 = v651 + v682
	v691 = v670 + int32(1)
	goto L183
L183:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 0, 4)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 0, 4)))
	if base.Ui32(v693) < base.Ui32(v692) {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	v716 = v674
	goto L178
L185:
	;
	v716 = int32(1)
	goto L178
L186:
	;
	goto L187
L187:
	;
	if base.Ui32(v692) < base.Ui32(v693) {
		goto L180
	} else {
		goto L188
	}
L188:
	;
	v697 = int32(4)
	v702 = v691 - int32(1)
	if int32(2) <= v702 {
		v685 = v685 - v697
		v686 = v686 - v697
		v691 = v702
		goto L183
	} else {
		goto L189
	}
L189:
	;
	goto L184
L190:
	;
	v724 = int32(0) - v716
	goto L192
L191:
	;
	v724 = v716
	goto L192
L192:
	;
	v728 = v724
	goto L171
L193:
	;
	v742 = int32(1)
	v744 = v12 + int32(4128)
	v750 = int32(-98)
	if v444 == int32(0) {
		v1001 = v750
		goto L195
	} else {
		goto L196
	}
L194:
	;
	if v1013 != 0 {
		v1057 = v1013
		goto L4
	} else {
		goto L249
	}
L195:
	;
	v1013 = v1001
	goto L194
L196:
	;
	if v744 == int32(0) {
		v1001 = v750
		goto L195
	} else {
		goto L197
	}
L197:
	;
	v755 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 2))))
	v756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 4, 1))))
	switch v756 {
	case 0:
		goto L200
	case 1:
		goto L201
	default:
		goto L199
	}
L198:
	;
	v1001 = int32(0)
	goto L195
L199:
	;
	if base.Ui32(v755&int32(65535)) <= base.Ui32(int32(1)) {
		goto L223
	} else {
		goto L224
	}
L200:
	;
	v858 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 2, 2))))
	if base.Ui32(v858) < base.Ui32(v755&int32(65535)) {
		v1001 = v750
		goto L195
	} else {
		goto L221
	}
L201:
	;
	v757 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 2, 2))))
	if base.Ui32(v757) <= base.Ui32(v755&int32(65535)) {
		v1001 = v750
		goto L195
	} else {
		goto L202
	}
L202:
	;
	v761 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 4, 1))) = uint8(v761)
	v763 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 2))))
	if v763 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 8, 4))) = v742
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 2))) = uint16(int32(1))
	v1013 = int32(0)
	goto L194
L204:
	;
	goto L205
L205:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 2))) = uint16(v763)
	v773 = v742 + v771
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 8, 4))) = v773
	if base.Ui32(v771) <= base.Ui32(v773) {
		v826 = int32(0)
		goto L206
	} else {
		goto L207
	}
L206:
	;
	if v444 == v744 {
		goto L198
	} else {
		goto L216
	}
L207:
	;
	v777 = int32(1)
	v778 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 2))))
	if base.Ui32(v778) < base.Ui32(int32(2)) {
		v805 = v777
		v807 = v778
		goto L208
	} else {
		goto L209
	}
L208:
	;
	if v805 != v807 {
		v826 = v805
		goto L206
	} else {
		goto L214
	}
L209:
	;
	v783 = int32(12)
	v785 = v777
	goto L210
L210:
	;
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444+v783)), 0, 4)))
	v794 = v792 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783+v744)), 0, 4))) = v794
	v796 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 2))))
	if v794 != 0 {
		v805 = v785
		v807 = v796
		goto L208
	} else {
		goto L212
	}
L211:
	;
	v805 = v800
	v807 = v796
	goto L208
L212:
	;
	v800 = v785 + int32(1)
	if base.Ui32(v800) < base.Ui32(v796) {
		v783 = v783 + int32(4)
		v785 = v800
		goto L210
	} else {
		goto L213
	}
L213:
	;
	goto L211
L214:
	;
	v811 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 2, 2))))
	if base.Ui32(v811) <= base.Ui32(v805) {
		v1001 = v750
		goto L195
	} else {
		goto L215
	}
L215:
	;
	v813 = int32(1)
	v814 = v763 + v813
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 2))) = uint16(v814)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(4136)+v805<<(uint(int32(2))%32))), 0, 4))) = v813
	v826 = v805
	goto L206
L216:
	;
	v833 = v826 + int32(1)
	v834 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 2))))
	if base.Ui32(v834) <= base.Ui32(v833) {
		goto L198
	} else {
		goto L217
	}
L217:
	;
	v841 = v833
	v844 = v826<<(uint(int32(2))%32) + int32(12)
	goto L218
L218:
	;
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444+v844)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744+v844)), 0, 4))) = v850
	v855 = v841 + int32(1)
	v856 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 2))))
	if base.Ui32(v855) < base.Ui32(v856) {
		v841 = v855
		v844 = v844 + int32(4)
		goto L218
	} else {
		goto L220
	}
L219:
	;
	goto L198
L220:
	;
	goto L219
L221:
	;
	goto L199
L222:
	;
	v981 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 4, 1))) = uint8(v981)
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 2))) = uint16(v981)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 8, 4))) = v742 - v983
	goto L198
L223:
	;
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 8, 4)))
	if base.Ui32(v866) < base.Ui32(v742) {
		goto L222
	} else {
		goto L226
	}
L224:
	;
	goto L225
L225:
	;
	v868 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 4, 1))) = uint8(v868)
	v870 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 2))) = uint16(v870)
	if v870 == v868 {
		goto L227
	} else {
		goto L228
	}
L226:
	;
	goto L225
L227:
	;
	v874 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 8, 4))) = v874
	v1013 = v874
	goto L194
L228:
	;
	goto L229
L229:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 8, 4))) = v877 - v742
	if base.Ui32(v742) <= base.Ui32(v877) {
		v920 = int32(1)
		goto L230
	} else {
		goto L231
	}
L230:
	;
	if v444 == v744 {
		goto L238
	} else {
		goto L239
	}
L231:
	;
	v882 = int32(2)
	v883 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 2))))
	if base.Ui32(v883) < base.Ui32(v882) {
		v920 = v882
		goto L230
	} else {
		goto L232
	}
L232:
	;
	v889 = int32(12)
	v891 = int32(1)
	goto L233
L233:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444+v889)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889+v744)), 0, 4))) = v898 - int32(1)
	if v898 != 0 {
		v909 = v891
		goto L235
	} else {
		goto L236
	}
L234:
	;
	v920 = v909 + int32(1)
	goto L230
L235:
	;
	goto L234
L236:
	;
	v905 = v891 + int32(1)
	v906 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 2))))
	if base.Ui32(v905) < base.Ui32(v906) {
		v889 = v889 + int32(4)
		v891 = v905
		goto L233
	} else {
		goto L237
	}
L237:
	;
	v909 = v905
	goto L235
L238:
	;
	v959 = v870<<(uint(int32(2))%32) + v744 + int32(4)
	v963 = v870
	goto L245
L239:
	;
	v922 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 2))))
	if base.Ui32(v922) <= base.Ui32(v920) {
		goto L238
	} else {
		goto L240
	}
L240:
	;
	v929 = v920<<(uint(int32(2))%32) + int32(8)
	v931 = v920
	goto L241
L241:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444+v929)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929+v744)), 0, 4))) = v938
	v943 = v931 + int32(1)
	v944 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 2))))
	if base.Ui32(v943) < base.Ui32(v944) {
		v929 = v929 + int32(4)
		v931 = v943
		goto L241
	} else {
		goto L243
	}
L242:
	;
	goto L238
L243:
	;
	goto L242
L244:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 2))) = uint16(v979)
	goto L198
L245:
	;
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 0, 4)))
	if v967 != 0 {
		v979 = v963
		goto L244
	} else {
		goto L247
	}
L246:
	;
	v979 = int32(0)
	goto L244
L247:
	;
	if base.B2i32(v963 < int32(2)) == int32(0) {
		v959 = v959 - int32(4)
		v963 = v963 - int32(1)
		goto L245
	} else {
		goto L248
	}
L248:
	;
	goto L246
L249:
	;
	v1016 = F_sp_gcd(m, v12+int32(4128), l2, v12)
	mBase = m.M
	if v1016 != 0 {
		v1057 = v1016
		goto L4
	} else {
		goto L250
	}
L250:
	;
	v1017 = int32(1)
	v1019 = int32(-1)
	if v12 == int32(0) {
		v1042 = v1019
		goto L252
	} else {
		goto L253
	}
L251:
	;
	if v1045 != 0 {
		goto L166
	} else {
		goto L268
	}
L252:
	;
	v1045 = v1042
	goto L251
L253:
	;
	v1022 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))))
	if v1022 == int32(1) {
		v1042 = v1019
		goto L252
	} else {
		goto L254
	}
L254:
	;
	v1025 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))))
	if base.Ui32(int32(1)) < base.Ui32(v1025) {
		goto L255
	} else {
		goto L256
	}
L255:
	;
	v1045 = int32(1)
	goto L251
L256:
	;
	goto L257
L257:
	;
	if v1025 == int32(0) {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	goto L261
L259:
	;
	goto L260
L260:
	;
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if base.Ui32(v1017) < base.Ui32(v1035) {
		v1042 = int32(1)
		goto L252
	} else {
		goto L264
	}
L261:
	;
	goto L263
L263:
	;
	v1045 = int32(-1)
	goto L251
L264:
	;
	if base.Ui32(v1035) < base.Ui32(v1017) {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v1040 = int32(-1)
	goto L267
L266:
	;
	v1040 = int32(0)
	goto L267
L267:
	;
	v1042 = v1040
	goto L252
L268:
	;
	if l5 != 0 {
		goto L270
	} else {
		goto L271
	}
L269:
	;
	if v1053 != 0 {
		v1057 = v1053
		goto L4
	} else {
		goto L275
	}
L270:
	;
	v1047 = F_sp_prime_is_prime_ex(m, v444, int32(8), l4, l5)
	mBase = m.M
	v1050 = m.ExcPending
	if v1050 != 0 {
		goto L273
	} else {
		goto L274
	}
L271:
	;
	goto L272
L272:
	;
	v1052 = F_sp_prime_is_prime(m, v444, int32(8), l4)
	mBase = m.M
	v1053 = v1052
	goto L269
L273:
	;
	return int32(0)
L274:
	;
	v1053 = v1047
	goto L269
L275:
	;
	goto L166
L276:
	;
	if v12 != 0 {
		goto L303
	} else {
		goto L304
	}
L277:
	;
	v1064 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 2, 2))))
	v1066 = v1064 << (uint(int32(2)) % 32)
	v1067 = base.AtomicFence(m)
	v1069 = v12 + int32(4136)
	if v1069&int32(3) == int32(0) {
		v1112 = v1066
		v1113 = v1069
		goto L281
	} else {
		goto L282
	}
L278:
	;
	goto L279
L279:
	;
	goto L276
L280:
	;
	v1136 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 0, 2))) = uint16(v1136)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 8, 4))) = v1136
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 4, 1))) = uint8(v1136)
	goto L279
L281:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v1112) {
		goto L293
	} else {
		goto L294
	}
L282:
	;
	if v1064 == int32(0) {
		goto L280
	} else {
		goto L283
	}
L283:
	;
	v1076 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 8, 1))) = uint8(v1076)
	v1079 = v12 + int32(4137)
	if v1079&int32(3) == v1076 {
		goto L284
	} else {
		goto L285
	}
L284:
	;
	v1112 = v1066 - int32(1)
	v1113 = v1079
	goto L281
L285:
	;
	goto L286
L286:
	;
	v1086 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 9, 1))) = uint8(v1086)
	v1089 = v12 + int32(4138)
	if v1089&int32(3) == v1086 {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v1112 = v1066 - int32(2)
	v1113 = v1089
	goto L281
L288:
	;
	goto L289
L289:
	;
	v1096 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 10, 1))) = uint8(v1096)
	v1099 = v12 + int32(4139)
	if v1099&int32(3) == v1096 {
		goto L290
	} else {
		goto L291
	}
L290:
	;
	v1112 = v1066 - int32(3)
	v1113 = v1099
	goto L281
L291:
	;
	goto L292
L292:
	;
	v1106 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 11, 1))) = uint8(v1106)
	v1112 = v1066 - int32(4)
	v1113 = v12 + int32(4140)
	goto L281
L293:
	;
	v1117 = v1112 & int32(-4)
	if v1117 != 0 {
		goto L296
	} else {
		goto L297
	}
L294:
	;
	v1123 = v1112
	v1124 = v1113
	goto L295
L295:
	;
	if v1123 == int32(0) {
		goto L299
	} else {
		goto L300
	}
L296:
	;
	base.MemoryFill(m, v1113, int32(0), v1117)
	goto L298
L297:
	;
	goto L298
L298:
	;
	v1123 = v1112 & int32(3)
	v1124 = v1113 + v1117
	goto L295
L299:
	;
	v1132 = base.AtomicFence(m)
	goto L280
L300:
	;
	if v1123 == int32(0) {
		goto L299
	} else {
		goto L301
	}
L301:
	;
	base.MemoryFill(m, v1124, int32(0), v1123)
	goto L299
L302:
	;
	v1166 = v1057
	goto L1
L303:
	;
	v1146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))))
	if v1146 == int32(0) {
		goto L306
	} else {
		goto L307
	}
L304:
	;
	goto L305
L305:
	;
	goto L302
L306:
	;
	v1158 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v1158)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v1158
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))) = uint8(v1158)
	goto L305
L307:
	;
	v1150 = v1146 << (uint(int32(2)) % 32)
	if v1150 == int32(0) {
		goto L306
	} else {
		goto L308
	}
L308:
	;
	base.MemoryFill(m, v12+int32(8), int32(0), v1150)
	goto L306
}
func F___cos(m *base.Module, l0 float64, l1 float64) float64 {
	var v6 float64
	_ = v6
	var v7 float64
	_ = v7
	var v9 float64
	_ = v9
	var v10 float64
	_ = v10
	var v22 float64
	_ = v22
	v6 = float64(1)
	v7 = base.F64_mul(l0, l0)
	v9 = base.F64_mul(v7, float64(0.5))
	v10 = base.F64_sub(v6, v9)
	v22 = base.F64_mul(v7, v7)
	return base.F64_add(v10, base.F64_add(base.F64_sub(base.F64_sub(v6, v10), v9), base.F64_sub(base.F64_mul(v7, base.F64_add(base.F64_mul(v7, base.F64_add(base.F64_mul(v7, base.F64_add(base.F64_mul(v7, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(v22, v22), base.F64_add(base.F64_mul(v7, base.F64_add(base.F64_mul(v7, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func F_change_simple_key_cache_param(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	v6 = l0 + int32(108)
	v7 = F___pthread_mutex_lock(m, v6)
	mBase = m.M
	if l1 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v11 = base.I32_div_u_s(v8*l1, int32(100))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v11 + int32(1)
	} else {
	}
	if l2 != 0 {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v18 = base.I32_div_u_s(v15*l2, int32(100))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v18
	} else {
	}
	v20 = F___pthread_mutex_unlock(m, v6)
	mBase = m.M
	return
}
func F_cmdfunc_cert(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(1040)
	m.G0 = v8
	if l0 == v3 {
		v78 = v3
		m.G0 = v8 + int32(1040)
		return v78
	} else {
		if l1 == int32(0) {
			v78 = int32(-3)
			m.G0 = v8 + int32(1040)
			return v78
		} else {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
			if v15&int32(32) == int32(0) {
				v78 = int32(-2)
				m.G0 = v8 + int32(1040)
				return v78
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v21 != 0 {
					v22 = F_wolfSSL_CTX_use_certificate_chain_file(m, v21, l1)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v26 == int32(0) {
							v78 = v22
							m.G0 = v8 + int32(1040)
							return v78
						} else {
							if v22 == int32(0) {
								v78 = v22
								m.G0 = v8 + int32(1040)
								return v78
							} else {
								v34 = int32(1)
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v35 == int32(0) {
									v78 = v34
									m.G0 = v8 + int32(1040)
									return v78
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 804, 4)))
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = int64(1024)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v8 + int32(16)
									v47 = F_wolfssl_read_file_static(m, l1, v8+int32(4), v8)
									mBase = m.M
									v48 = m.ExcPending
									if v48 != 0 {
										return int32(0)
									} else {
										if v47 != 0 {
											v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
											v67 = v49
											v68 = int32(0)
											v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
											if v69 == int32(0) {
												v78 = v68
												m.G0 = v8 + int32(1040)
												return v78
											} else {
												if v67 == int32(0) {
													v78 = v68
													m.G0 = v8 + int32(1040)
													return v78
												} else {
													F_wolfSSL_Free(m, v67)
													mBase = m.M
													v75 = m.ExcPending
													if v75 != 0 {
														return int32(0)
													} else {
														v78 = v68
														m.G0 = v8 + int32(1040)
														return v78
													}
												}
											}
										} else {
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
											v53 = int32(1)
											v54 = int32(0)
											v63 = F_ProcessBuffer(m, v39, v51, v52, v53, v54, v35, v54, v54, int32(base.Ui32(v38^int32(-1))>>(uint(int32(11))%32))&v53, v35)
											mBase = m.M
											v64 = m.ExcPending
											if v64 != 0 {
												return int32(0)
											} else {
												v67 = v51
												v68 = base.B2i32(v63 == int32(1))
												v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
												if v69 == int32(0) {
													v78 = v68
													m.G0 = v8 + int32(1040)
													return v78
												} else {
													if v67 == int32(0) {
														v78 = v68
														m.G0 = v8 + int32(1040)
														return v78
													} else {
														F_wolfSSL_Free(m, v67)
														mBase = m.M
														v75 = m.ExcPending
														if v75 != 0 {
															return int32(0)
														} else {
															v78 = v68
															m.G0 = v8 + int32(1040)
															return v78
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v34 = int32(-3)
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v35 == int32(0) {
						v78 = v34
						m.G0 = v8 + int32(1040)
						return v78
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 804, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = int64(1024)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v8 + int32(16)
						v47 = F_wolfssl_read_file_static(m, l1, v8+int32(4), v8)
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return int32(0)
						} else {
							if v47 != 0 {
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
								v67 = v49
								v68 = int32(0)
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								if v69 == int32(0) {
									v78 = v68
									m.G0 = v8 + int32(1040)
									return v78
								} else {
									if v67 == int32(0) {
										v78 = v68
										m.G0 = v8 + int32(1040)
										return v78
									} else {
										F_wolfSSL_Free(m, v67)
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											return int32(0)
										} else {
											v78 = v68
											m.G0 = v8 + int32(1040)
											return v78
										}
									}
								}
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
								v53 = int32(1)
								v54 = int32(0)
								v63 = F_ProcessBuffer(m, v39, v51, v52, v53, v54, v35, v54, v54, int32(base.Ui32(v38^int32(-1))>>(uint(int32(11))%32))&v53, v35)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return int32(0)
								} else {
									v67 = v51
									v68 = base.B2i32(v63 == int32(1))
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									if v69 == int32(0) {
										v78 = v68
										m.G0 = v8 + int32(1040)
										return v78
									} else {
										if v67 == int32(0) {
											v78 = v68
											m.G0 = v8 + int32(1040)
											return v78
										} else {
											F_wolfSSL_Free(m, v67)
											mBase = m.M
											v75 = m.ExcPending
											if v75 != 0 {
												return int32(0)
											} else {
												v78 = v68
												m.G0 = v8 + int32(1040)
												return v78
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
