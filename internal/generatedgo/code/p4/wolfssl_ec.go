package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EC_GROUP_get_degree(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v57 int32
	_ = v57
	v2 = int32(0)
	if l0 == v2 {
		v57 = v2
		return v57
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		switch v7 - int32(704) {
		case 0, 1:
			return int32(112)
		case 2, 3:
			return int32(128)
		case 4, 5, 6:
			return int32(160)
		case 7:
			return int32(192)
		case 8, 9:
			return int32(224)
		case 10:
			return int32(256)
		case 11:
			return int32(384)
		case 12:
			v57 = int32(521)
			return v57
		default:
			v11 = v7 - int32(409)
			if base.Ui32(int32(9)) < base.Ui32(v11) {
				switch v7 - int32(921) {
				case 0:
					return int32(160)
				default:
					v57 = v2
					return v57
				case 2:
					return int32(192)
				case 4:
					return int32(224)
				case 6:
					return int32(256)
				case 8:
					return int32(320)
				case 10:
					return int32(384)
				case 12:
					return int32(512)
				}
			} else {
				v15 = int32(1) << (uint(v11) % 32)
				if v15&int32(7) != 0 {
					return int32(192)
				} else {
					if v15&int32(536) != 0 {
						return int32(239)
					} else {
						if v11 != int32(6) {
							switch v7 - int32(921) {
							case 0:
								return int32(160)
							default:
								v57 = v2
								return v57
							case 2:
								return int32(192)
							case 4:
								return int32(224)
							case 6:
								return int32(256)
							case 8:
								return int32(320)
							case 10:
								return int32(384)
							case 12:
								return int32(512)
							}
						} else {
							return int32(256)
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_EC_POINT_add(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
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
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v456 int32
	_ = v456
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v523 int32
	_ = v523
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v576 int32
	_ = v576
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v630 int32
	_ = v630
	var v635 int32
	_ = v635
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v655 int32
	_ = v655
	var v661 int32
	_ = v661
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v688 int32
	_ = v688
	var v693 int32
	_ = v693
	var v697 int32
	_ = v697
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v751 int32
	_ = v751
	var v761 int32
	_ = v761
	var v770 int32
	_ = v770
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v783 int32
	_ = v783
	var v793 int32
	_ = v793
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v825 int32
	_ = v825
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v847 int32
	_ = v847
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v944 int32
	_ = v944
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v950 int32
	_ = v950
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1017 int32
	_ = v1017
	var v1022 int32
	_ = v1022
	var v1025 int32
	_ = v1025
	var v1030 int32
	_ = v1030
	var v1035 int32
	_ = v1035
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1044 int32
	_ = v1044
	var v1046 int32
	_ = v1046
	var v1048 int32
	_ = v1048
	var v1052 int32
	_ = v1052
	var v1060 int32
	_ = v1060
	var v1068 int32
	_ = v1068
	var v1070 int32
	_ = v1070
	var v1074 int32
	_ = v1074
	var v1082 int32
	_ = v1082
	var v1090 int32
	_ = v1090
	var v1092 int32
	_ = v1092
	var v1096 int32
	_ = v1096
	var v1104 int32
	_ = v1104
	var v1113 int32
	_ = v1113
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1133 int32
	_ = v1133
	var v1141 int32
	_ = v1141
	var v1149 int32
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1155 int32
	_ = v1155
	var v1163 int32
	_ = v1163
	var v1171 int32
	_ = v1171
	var v1173 int32
	_ = v1173
	var v1177 int32
	_ = v1177
	var v1185 int32
	_ = v1185
	var v1194 int32
	_ = v1194
	var v1197 int32
	_ = v1197
	var v1204 int32
	_ = v1204
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(6208)
	m.G0 = v13
	if l0 == v6 {
		v1204 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(6208)
	return v1204
L2:
	;
	if l1 == int32(0) {
		v1204 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v1204 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(0) {
		v1204 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v23 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v26 == int32(0) {
		v1204 = v6
		goto L1
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 1))))
	if v176 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v29 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v172 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v172)
	goto L8
L11:
	;
	v169 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v169)
	v1204 = v6
	goto L1
L12:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v30 == int32(0) {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v73 != 0 {
		goto L33
	} else {
		goto L34
	}
L15:
	;
	v33 = int32(0)
	v42 = base.B2i32(v30 == v33) | base.B2i32(v26 == v33)
	if v42 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v70 != 0 {
		goto L11
	} else {
		goto L32
	}
L17:
	;
	v43 = int32(-98)
	goto L19
L18:
	;
	v43 = v33
	goto L19
L19:
	;
	v45 = base.B2i32(v30 == v26)
	if v30 == v26 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v46 = v43
	goto L22
L21:
	;
	v46 = int32(-98)
	goto L22
L22:
	;
	if v30 == v26 {
		v70 = v46
		goto L23
	} else {
		goto L24
	}
L23:
	;
	goto L16
L24:
	;
	if v42 != 0 {
		v70 = v46
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))))
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 2))))
	if base.Ui32(v49) < base.Ui32(v48) {
		v70 = int32(-98)
		goto L23
	} else {
		goto L26
	}
L26:
	;
	if v48 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))) = uint16(v65)
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 1))) = uint8(v67)
	v70 = int32(0)
	goto L23
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v56 = v48 << (uint(int32(2)) % 32)
	if v56 == int32(0) {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	v59 = int32(8)
	base.MemoryCopy(m, v26+v59, v30+v59, v56)
	goto L27
L32:
	;
	goto L14
L33:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	if v74 == int32(0) {
		goto L11
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v119 == int32(0) {
		goto L10
	} else {
		goto L54
	}
L36:
	;
	v78 = v26 + int32(2060)
	v79 = int32(0)
	v88 = base.B2i32(v74 == v79) | base.B2i32(v78 == v79)
	if v88 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v116 != 0 {
		goto L11
	} else {
		goto L53
	}
L38:
	;
	v89 = int32(-98)
	goto L40
L39:
	;
	v89 = v79
	goto L40
L40:
	;
	v91 = base.B2i32(v74 == v78)
	if v74 == v78 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v92 = v89
	goto L43
L42:
	;
	v92 = int32(-98)
	goto L43
L43:
	;
	if v74 == v78 {
		v116 = v92
		goto L44
	} else {
		goto L45
	}
L44:
	;
	goto L37
L45:
	;
	if v88 != 0 {
		v116 = v92
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 2, 2))))
	if base.Ui32(v95) < base.Ui32(v94) {
		v116 = int32(-98)
		goto L44
	} else {
		goto L47
	}
L47:
	;
	if v94 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))) = uint16(v111)
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 1))) = uint8(v113)
	v116 = int32(0)
	goto L44
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4))) = int32(0)
	goto L48
L50:
	;
	goto L51
L51:
	;
	v102 = v94 << (uint(int32(2)) % 32)
	if v102 == int32(0) {
		goto L48
	} else {
		goto L52
	}
L52:
	;
	base.MemoryCopy(m, v26+int32(2068), v74+int32(8), v102)
	goto L48
L53:
	;
	goto L35
L54:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	if v122 == int32(0) {
		goto L11
	} else {
		goto L55
	}
L55:
	;
	v126 = v26 + int32(4120)
	v127 = int32(0)
	v136 = base.B2i32(v122 == v127) | base.B2i32(v126 == v127)
	if v136 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v164 == int32(0) {
		goto L10
	} else {
		goto L72
	}
L57:
	;
	v137 = int32(-98)
	goto L59
L58:
	;
	v137 = v127
	goto L59
L59:
	;
	v139 = base.B2i32(v122 == v126)
	if v122 == v126 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v140 = v137
	goto L62
L61:
	;
	v140 = int32(-98)
	goto L62
L62:
	;
	if v122 == v126 {
		v164 = v140
		goto L63
	} else {
		goto L64
	}
L63:
	;
	goto L56
L64:
	;
	if v136 != 0 {
		v164 = v140
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 2))))
	v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 2, 2))))
	if base.Ui32(v143) < base.Ui32(v142) {
		v164 = int32(-98)
		goto L63
	} else {
		goto L66
	}
L66:
	;
	if v142 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 2))) = uint16(v159)
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 1))) = uint8(v161)
	v164 = int32(0)
	goto L63
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4))) = int32(0)
	goto L67
L69:
	;
	goto L70
L70:
	;
	v150 = v142 << (uint(int32(2)) % 32)
	if v150 == int32(0) {
		goto L67
	} else {
		goto L71
	}
L71:
	;
	base.MemoryCopy(m, v26+int32(4128), v122+int32(8), v150)
	goto L67
L72:
	;
	goto L11
L73:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v179 == int32(0) {
		v1204 = v6
		goto L1
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))))
	if v329 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L76:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v182 != 0 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	v325 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 1))) = uint8(v325)
	goto L75
L78:
	;
	v322 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 1))) = uint8(v322)
	v1204 = v6
	goto L1
L79:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
	if v183 == int32(0) {
		goto L78
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v226 != 0 {
		goto L100
	} else {
		goto L101
	}
L82:
	;
	v186 = int32(0)
	v195 = base.B2i32(v183 == v186) | base.B2i32(v179 == v186)
	if v195 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	if v223 != 0 {
		goto L78
	} else {
		goto L99
	}
L84:
	;
	v196 = int32(-98)
	goto L86
L85:
	;
	v196 = v186
	goto L86
L86:
	;
	v198 = base.B2i32(v183 == v179)
	if v183 == v179 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v199 = v196
	goto L89
L88:
	;
	v199 = int32(-98)
	goto L89
L89:
	;
	if v183 == v179 {
		v223 = v199
		goto L90
	} else {
		goto L91
	}
L90:
	;
	goto L83
L91:
	;
	if v195 != 0 {
		v223 = v199
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 2))))
	v202 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 2, 2))))
	if base.Ui32(v202) < base.Ui32(v201) {
		v223 = int32(-98)
		goto L90
	} else {
		goto L93
	}
L93:
	;
	if v201 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 2))) = uint16(v218)
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 1))) = uint8(v220)
	v223 = int32(0)
	goto L90
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4))) = int32(0)
	goto L94
L96:
	;
	goto L97
L97:
	;
	v209 = v201 << (uint(int32(2)) % 32)
	if v209 == int32(0) {
		goto L94
	} else {
		goto L98
	}
L98:
	;
	v212 = int32(8)
	base.MemoryCopy(m, v179+v212, v183+v212, v209)
	goto L94
L99:
	;
	goto L81
L100:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
	if v227 == int32(0) {
		goto L78
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v272 == int32(0) {
		goto L77
	} else {
		goto L121
	}
L103:
	;
	v231 = v179 + int32(2060)
	v232 = int32(0)
	v241 = base.B2i32(v227 == v232) | base.B2i32(v231 == v232)
	if v241 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	if v269 != 0 {
		goto L78
	} else {
		goto L120
	}
L105:
	;
	v242 = int32(-98)
	goto L107
L106:
	;
	v242 = v232
	goto L107
L107:
	;
	v244 = base.B2i32(v227 == v231)
	if v227 == v231 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v245 = v242
	goto L110
L109:
	;
	v245 = int32(-98)
	goto L110
L110:
	;
	if v227 == v231 {
		v269 = v245
		goto L111
	} else {
		goto L112
	}
L111:
	;
	goto L104
L112:
	;
	if v241 != 0 {
		v269 = v245
		goto L111
	} else {
		goto L113
	}
L113:
	;
	v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 2))))
	v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 2, 2))))
	if base.Ui32(v248) < base.Ui32(v247) {
		v269 = int32(-98)
		goto L111
	} else {
		goto L114
	}
L114:
	;
	if v247 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 2))) = uint16(v264)
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 1))) = uint8(v266)
	v269 = int32(0)
	goto L111
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4))) = int32(0)
	goto L115
L117:
	;
	goto L118
L118:
	;
	v255 = v247 << (uint(int32(2)) % 32)
	if v255 == int32(0) {
		goto L115
	} else {
		goto L119
	}
L119:
	;
	base.MemoryCopy(m, v179+int32(2068), v227+int32(8), v255)
	goto L115
L120:
	;
	goto L102
L121:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
	if v275 == int32(0) {
		goto L78
	} else {
		goto L122
	}
L122:
	;
	v279 = v179 + int32(4120)
	v280 = int32(0)
	v289 = base.B2i32(v275 == v280) | base.B2i32(v279 == v280)
	if v289 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	if v317 == int32(0) {
		goto L77
	} else {
		goto L139
	}
L124:
	;
	v290 = int32(-98)
	goto L126
L125:
	;
	v290 = v280
	goto L126
L126:
	;
	v292 = base.B2i32(v275 == v279)
	if v275 == v279 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v293 = v290
	goto L129
L128:
	;
	v293 = int32(-98)
	goto L129
L129:
	;
	if v275 == v279 {
		v317 = v293
		goto L130
	} else {
		goto L131
	}
L130:
	;
	goto L123
L131:
	;
	if v289 != 0 {
		v317 = v293
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v295 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 2))))
	v296 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 2, 2))))
	if base.Ui32(v296) < base.Ui32(v295) {
		v317 = int32(-98)
		goto L130
	} else {
		goto L133
	}
L133:
	;
	if v295 == int32(0) {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v312 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 2))) = uint16(v312)
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 1))) = uint8(v314)
	v317 = int32(0)
	goto L130
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 8, 4))) = int32(0)
	goto L134
L136:
	;
	goto L137
L137:
	;
	v303 = v295 << (uint(int32(2)) % 32)
	if v303 == int32(0) {
		goto L134
	} else {
		goto L138
	}
L138:
	;
	base.MemoryCopy(m, v179+int32(4128), v275+int32(8), v303)
	goto L134
L139:
	;
	goto L78
L140:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if v332 == int32(0) {
		v1204 = v6
		goto L1
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v487 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v487
	v493 = v13 + int32(2080)
	v495 = v13 + int32(4144)
	v497 = v13 + int32(16)
	if v493 != 0 {
		goto L209
	} else {
		goto L210
	}
L143:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v335 != 0 {
		goto L146
	} else {
		goto L147
	}
L144:
	;
	v479 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v479)
	goto L142
L145:
	;
	v475 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v475)
	v1204 = v475
	goto L1
L146:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 4)))
	if v336 == int32(0) {
		goto L145
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v379 != 0 {
		goto L167
	} else {
		goto L168
	}
L149:
	;
	v339 = int32(0)
	v348 = base.B2i32(v336 == v339) | base.B2i32(v332 == v339)
	if v348 != 0 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	if v376 != 0 {
		goto L145
	} else {
		goto L166
	}
L151:
	;
	v349 = int32(-98)
	goto L153
L152:
	;
	v349 = v339
	goto L153
L153:
	;
	v351 = base.B2i32(v336 == v332)
	if v336 == v332 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v352 = v349
	goto L156
L155:
	;
	v352 = int32(-98)
	goto L156
L156:
	;
	if v336 == v332 {
		v376 = v352
		goto L157
	} else {
		goto L158
	}
L157:
	;
	goto L150
L158:
	;
	if v348 != 0 {
		v376 = v352
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v354 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 2))))
	v355 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 2, 2))))
	if base.Ui32(v355) < base.Ui32(v354) {
		v376 = int32(-98)
		goto L157
	} else {
		goto L160
	}
L160:
	;
	if v354 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	v371 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 2))) = uint16(v371)
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 1))) = uint8(v373)
	v376 = int32(0)
	goto L157
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 8, 4))) = int32(0)
	goto L161
L163:
	;
	goto L164
L164:
	;
	v362 = v354 << (uint(int32(2)) % 32)
	if v362 == int32(0) {
		goto L161
	} else {
		goto L165
	}
L165:
	;
	v365 = int32(8)
	base.MemoryCopy(m, v332+v365, v336+v365, v362)
	goto L161
L166:
	;
	goto L148
L167:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 4, 4)))
	if v380 == int32(0) {
		goto L145
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v425 == int32(0) {
		goto L144
	} else {
		goto L188
	}
L170:
	;
	v384 = v332 + int32(2060)
	v385 = int32(0)
	v394 = base.B2i32(v380 == v385) | base.B2i32(v384 == v385)
	if v394 != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	if v422 != 0 {
		goto L145
	} else {
		goto L187
	}
L172:
	;
	v395 = int32(-98)
	goto L174
L173:
	;
	v395 = v385
	goto L174
L174:
	;
	v397 = base.B2i32(v380 == v384)
	if v380 == v384 {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v398 = v395
	goto L177
L176:
	;
	v398 = int32(-98)
	goto L177
L177:
	;
	if v380 == v384 {
		v422 = v398
		goto L178
	} else {
		goto L179
	}
L178:
	;
	goto L171
L179:
	;
	if v394 != 0 {
		v422 = v398
		goto L178
	} else {
		goto L180
	}
L180:
	;
	v400 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 2))))
	v401 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 2))))
	if base.Ui32(v401) < base.Ui32(v400) {
		v422 = int32(-98)
		goto L178
	} else {
		goto L181
	}
L181:
	;
	if v400 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L182:
	;
	v417 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 2))) = uint16(v417)
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 4, 1))) = uint8(v419)
	v422 = int32(0)
	goto L178
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 8, 4))) = int32(0)
	goto L182
L184:
	;
	goto L185
L185:
	;
	v408 = v400 << (uint(int32(2)) % 32)
	if v408 == int32(0) {
		goto L182
	} else {
		goto L186
	}
L186:
	;
	base.MemoryCopy(m, v332+int32(2068), v380+int32(8), v408)
	goto L182
L187:
	;
	goto L169
L188:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 4, 4)))
	if v428 == int32(0) {
		goto L145
	} else {
		goto L189
	}
L189:
	;
	v432 = v332 + int32(4120)
	v433 = int32(0)
	v442 = base.B2i32(v428 == v433) | base.B2i32(v432 == v433)
	if v442 != 0 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	if v470 == int32(0) {
		goto L144
	} else {
		goto L206
	}
L191:
	;
	v443 = int32(-98)
	goto L193
L192:
	;
	v443 = v433
	goto L193
L193:
	;
	v445 = base.B2i32(v428 == v432)
	if v428 == v432 {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v446 = v443
	goto L196
L195:
	;
	v446 = int32(-98)
	goto L196
L196:
	;
	if v428 == v432 {
		v470 = v446
		goto L197
	} else {
		goto L198
	}
L197:
	;
	goto L190
L198:
	;
	if v442 != 0 {
		v470 = v446
		goto L197
	} else {
		goto L199
	}
L199:
	;
	v448 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 2))))
	v449 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 2, 2))))
	if base.Ui32(v449) < base.Ui32(v448) {
		v470 = int32(-98)
		goto L197
	} else {
		goto L200
	}
L200:
	;
	if v448 == int32(0) {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	v465 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 2))) = uint16(v465)
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 4, 1))) = uint8(v467)
	v470 = int32(0)
	goto L197
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 8, 4))) = int32(0)
	goto L201
L203:
	;
	goto L204
L204:
	;
	v456 = v448 << (uint(int32(2)) % 32)
	if v456 == int32(0) {
		goto L201
	} else {
		goto L205
	}
L205:
	;
	base.MemoryCopy(m, v332+int32(4128), v428+int32(8), v456)
	goto L201
L206:
	;
	goto L145
L207:
	;
	v1127 = v13 + int32(4144)
	if v1127 != 0 {
		goto L428
	} else {
		goto L429
	}
L208:
	;
	goto L227
L209:
	;
	v501 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 2))) = uint16(v501)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 8, 4))) = v501
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 4, 1))) = uint8(v501)
	v507 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 2, 2))) = uint16(v507)
	goto L211
L210:
	;
	goto L211
L211:
	;
	if v495 != 0 {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v509 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 2))) = uint16(v509)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 8, 4))) = v509
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 1))) = uint8(v509)
	v515 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 2, 2))) = uint16(v515)
	goto L214
L213:
	;
	goto L214
L214:
	;
	if v497 != 0 {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v517 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 2))) = uint16(v517)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 8, 4))) = v517
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 4, 1))) = uint8(v517)
	v523 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 2, 2))) = uint16(v523)
	goto L217
L216:
	;
	goto L217
L217:
	;
	goto L219
L219:
	;
	goto L220
L220:
	;
	goto L222
L222:
	;
	goto L223
L223:
	;
	goto L225
L225:
	;
	goto L226
L226:
	;
	goto L208
L227:
	;
	v553 = v486 * int32(52)
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553+int32(18537440))), 16, 4)))
	v558 = F_sp_read_radix(m, v13+int32(4144), v556, int32(16))
	mBase = m.M
	if v558 != 0 {
		v1123 = v487
		v1124 = v487
		goto L207
	} else {
		goto L228
	}
L228:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553+int32(18537440))), 12, 4)))
	v565 = F_sp_read_radix(m, v13+int32(2080), v563, int32(16))
	mBase = m.M
	if v565 != 0 {
		v1123 = v487
		v1124 = v487
		goto L207
	} else {
		goto L229
	}
L229:
	;
	v567 = v13 + int32(2080)
	v569 = v13 + int32(12)
	v571 = int32(-98)
	if v567 == int32(0) {
		v607 = v571
		goto L231
	} else {
		goto L232
	}
L230:
	;
	if v607 != 0 {
		v1123 = v487
		v1124 = v487
		goto L207
	} else {
		goto L236
	}
L231:
	;
	goto L230
L232:
	;
	if v569 == int32(0) {
		v607 = v571
		goto L231
	} else {
		goto L233
	}
L233:
	;
	v576 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 0, 2))))
	if v576 == int32(0) {
		v607 = v571
		goto L231
	} else {
		goto L234
	}
L234:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(2088))), 0, 4)))
	if v581&int32(1) == int32(0) {
		v607 = v571
		goto L231
	} else {
		goto L235
	}
L235:
	;
	v586 = int32(2)
	v590 = v581*int32(3) ^ v586
	v591 = v590 * v581
	v594 = int32(1)
	v595 = v594 - v591
	v596 = v595 * v595
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 4))) = (v586 - v591) * v590 * (v596 | v594) * (v596*v596 ^ int32(-1))
	v607 = int32(0)
	goto L231
L236:
	;
	v609 = F_wc_ecc_new_point_h(m, int32(0))
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	return int32(0)
L238:
	;
	if v609 == int32(0) {
		v1123 = v487
		v1124 = v487
		goto L207
	} else {
		goto L239
	}
L239:
	;
	v616 = F_wc_ecc_new_point_h(m, int32(0))
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L237
	} else {
		goto L240
	}
L240:
	;
	if v616 == int32(0) {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	v1123 = v487
	v1124 = v609
	goto L207
L242:
	;
	goto L243
L243:
	;
	v621 = v13 + int32(16)
	v623 = v13 + int32(2080)
	v624 = int32(0)
	v630 = int32(-98)
	if v621 == v624 {
		v770 = v630
		goto L246
	} else {
		goto L247
	}
L244:
	;
	v1123 = v616
	v1124 = v609
	goto L207
L245:
	;
	if v770 != 0 {
		goto L244
	} else {
		goto L284
	}
L246:
	;
	goto L245
L247:
	;
	if v623 == int32(0) {
		v770 = v630
		goto L246
	} else {
		goto L248
	}
L248:
	;
	v635 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 2))))
	if v635 == int32(0) {
		goto L250
	} else {
		goto L251
	}
L249:
	;
	v693 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 2, 2))))
	if base.Ui32(v693<<(uint(int32(5))%32)) <= base.Ui32(v688) {
		v770 = v630
		goto L246
	} else {
		goto L265
	}
L250:
	;
	v688 = v624
	goto L249
L251:
	;
	goto L252
L252:
	;
	v649 = v635<<(uint(int32(2))%32) + v623 + int32(4)
	v650 = v635 << (uint(int32(5)) % 32)
	v651 = v635 + int32(1)
	goto L254
L253:
	;
	if base.Ui32(v655) <= base.Ui32(int32(65535)) {
		goto L258
	} else {
		goto L259
	}
L254:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 0, 4)))
	if v655 != 0 {
		goto L253
	} else {
		goto L256
	}
L255:
	;
	v688 = int32(0)
	goto L249
L256:
	;
	v661 = v651 - int32(1)
	if int32(2) <= v661 {
		v649 = v649 - int32(4)
		v650 = v650 - int32(32)
		v651 = v661
		goto L254
	} else {
		goto L257
	}
L257:
	;
	goto L255
L258:
	;
	v688 = v650 - base.I32_clz(v655)
	goto L249
L259:
	;
	goto L260
L260:
	;
	if v655 < int32(0) {
		v688 = v650
		goto L249
	} else {
		goto L261
	}
L261:
	;
	v674 = v650
	v677 = v655
	goto L262
L262:
	;
	v679 = int32(1)
	v680 = v674 - v679
	v682 = v677 << (uint(v679) % 32)
	if int32(0) <= v682 {
		v674 = v680
		v677 = v682
		goto L262
	} else {
		goto L264
	}
L263:
	;
	v688 = v680
	goto L249
L264:
	;
	goto L263
L265:
	;
	v697 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 2))) = uint16(v697)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 8, 4))) = v697
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 4, 1))) = uint8(v697)
	v703 = int32(32)
	if base.Ui32(v688) <= base.Ui32(v703) {
		goto L266
	} else {
		goto L267
	}
L266:
	;
	v706 = v703
	goto L268
L267:
	;
	v706 = v688
	goto L268
L268:
	;
	v708 = int32(base.Ui32(v706) >> (uint(int32(5)) % 32))
	if base.Ui32(v693) <= base.Ui32(v708) {
		v770 = v630
		goto L246
	} else {
		goto L269
	}
L269:
	;
	v711 = v13 + int32(24)
	v713 = v708 << (uint(int32(2)) % 32)
	v715 = v713 + int32(4)
	if v715 != 0 {
		goto L270
	} else {
		goto L271
	}
L270:
	;
	base.MemoryFill(m, v711, int32(0), v715)
	goto L272
L271:
	;
	goto L272
L272:
	;
	v718 = int32(1)
	v719 = v708 + v718
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 2))) = uint16(v719)
	v721 = v711 + v713
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 0, 4))) = v722 | v718<<(uint(v706)%32)
	v727 = F_sp_sub(m, v621, v623, v621)
	mBase = m.M
	if base.Ui32(int32(32)) < base.Ui32(v688) {
		goto L274
	} else {
		goto L275
	}
L273:
	;
	v734 = int32(0)
	v735 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 2))))
	if v735 == v734 {
		v770 = v734
		goto L246
	} else {
		goto L278
	}
L274:
	;
	if v727 != 0 {
		v770 = v727
		goto L246
	} else {
		goto L277
	}
L275:
	;
	if v727 != 0 {
		goto L274
	} else {
		goto L276
	}
L276:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4)))
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 8, 4)))
	v732 = base.I32_rem_u_s(v730, v731)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4))) = v732
	goto L273
L277:
	;
	goto L273
L278:
	;
	v745 = v735
	v746 = v735<<(uint(int32(2))%32) + v621 + int32(4)
	goto L280
L279:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 2))) = uint16(v761)
	v770 = v734
	goto L246
L280:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 4)))
	if v751 != 0 {
		v761 = v745
		goto L279
	} else {
		goto L282
	}
L281:
	;
	v761 = int32(0)
	goto L279
L282:
	;
	if base.B2i32(v745 < int32(2)) == int32(0) {
		v745 = v745 - int32(1)
		v746 = v746 - int32(4)
		goto L280
	} else {
		goto L283
	}
L283:
	;
	goto L281
L284:
	;
	v774 = v13 + int32(16)
	v775 = int32(1)
	v777 = int32(-1)
	if v774 == int32(0) {
		v800 = v777
		goto L287
	} else {
		goto L288
	}
L285:
	;
	v1000 = v13 + int32(2080)
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v1002 = int32(-170)
	if v609 == int32(0) {
		v1039 = v1002
		goto L389
	} else {
		goto L390
	}
L286:
	;
	if v803 == int32(0) {
		goto L303
	} else {
		goto L304
	}
L287:
	;
	v803 = v800
	goto L286
L288:
	;
	v780 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 4, 1))))
	if v780 == int32(1) {
		v800 = v777
		goto L287
	} else {
		goto L289
	}
L289:
	;
	v783 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 2))))
	if base.Ui32(int32(1)) < base.Ui32(v783) {
		goto L290
	} else {
		goto L291
	}
L290:
	;
	v803 = int32(1)
	goto L286
L291:
	;
	goto L292
L292:
	;
	if v783 == int32(0) {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	goto L296
L294:
	;
	goto L295
L295:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 8, 4)))
	if base.Ui32(v775) < base.Ui32(v793) {
		v800 = int32(1)
		goto L287
	} else {
		goto L299
	}
L296:
	;
	goto L298
L298:
	;
	v803 = int32(-1)
	goto L286
L299:
	;
	if base.Ui32(v793) < base.Ui32(v775) {
		goto L300
	} else {
		goto L301
	}
L300:
	;
	v798 = int32(-1)
	goto L302
L301:
	;
	v798 = int32(0)
	goto L302
L302:
	;
	v800 = v798
	goto L287
L303:
	;
	v807 = int32(-170)
	if v484 == int32(0) {
		v823 = v807
		goto L307
	} else {
		goto L308
	}
L304:
	;
	goto L305
L305:
	;
	v843 = v13 + int32(16)
	v845 = v13 + int32(2080)
	v847 = int32(-98)
	if v484 == int32(0) {
		v863 = v847
		goto L323
	} else {
		goto L324
	}
L306:
	;
	if v823 != 0 {
		goto L244
	} else {
		goto L312
	}
L307:
	;
	goto L306
L308:
	;
	if v609 == int32(0) {
		v823 = v807
		goto L307
	} else {
		goto L309
	}
L309:
	;
	v812 = F_sp_copy(m, v484, v609)
	mBase = m.M
	if v812 != 0 {
		v823 = v812
		goto L307
	} else {
		goto L310
	}
L310:
	;
	v813 = int32(2060)
	v817 = F_sp_copy(m, v484+v813, v609+v813)
	mBase = m.M
	if v817 != 0 {
		v823 = v817
		goto L307
	} else {
		goto L311
	}
L311:
	;
	v818 = int32(4120)
	v822 = F_sp_copy(m, v484+v818, v609+v818)
	mBase = m.M
	v823 = v822
	goto L307
L312:
	;
	v825 = int32(-170)
	if v483 == int32(0) {
		v841 = v825
		goto L314
	} else {
		goto L315
	}
L313:
	;
	if v841 != 0 {
		goto L244
	} else {
		goto L319
	}
L314:
	;
	goto L313
L315:
	;
	if v616 == int32(0) {
		v841 = v825
		goto L314
	} else {
		goto L316
	}
L316:
	;
	v830 = F_sp_copy(m, v483, v616)
	mBase = m.M
	if v830 != 0 {
		v841 = v830
		goto L314
	} else {
		goto L317
	}
L317:
	;
	v831 = int32(2060)
	v835 = F_sp_copy(m, v483+v831, v616+v831)
	mBase = m.M
	if v835 != 0 {
		v841 = v835
		goto L314
	} else {
		goto L318
	}
L318:
	;
	v836 = int32(4120)
	v840 = F_sp_copy(m, v483+v836, v616+v836)
	mBase = m.M
	v841 = v840
	goto L314
L319:
	;
	goto L285
L320:
	;
	v920 = v13 + int32(16)
	v922 = v13 + int32(2080)
	v924 = int32(-98)
	if v483 == int32(0) {
		v940 = v924
		goto L356
	} else {
		goto L357
	}
L321:
	;
	v918 = int32(0)
	goto L320
L322:
	;
	if v863 != 0 {
		goto L321
	} else {
		goto L332
	}
L323:
	;
	goto L322
L324:
	;
	if v843 == int32(0) {
		v863 = v847
		goto L323
	} else {
		goto L325
	}
L325:
	;
	if v845 == int32(0) {
		v863 = v847
		goto L323
	} else {
		goto L326
	}
L326:
	;
	if v609 == int32(0) {
		v863 = v847
		goto L323
	} else {
		goto L327
	}
L327:
	;
	if v845 != v609 {
		goto L328
	} else {
		goto L329
	}
L328:
	;
	v857 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 2, 2))))
	v858 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 0, 2))))
	v859 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 2))))
	if base.Ui32(v857) < base.Ui32(v858+v859) {
		v863 = v847
		goto L323
	} else {
		goto L331
	}
L329:
	;
	goto L330
L330:
	;
	v862 = F__sp_mulmod(m, v484, v843, v845, v609)
	mBase = m.M
	v863 = v862
	goto L323
L331:
	;
	goto L330
L332:
	;
	v864 = int32(2060)
	v865 = v484 + v864
	v867 = v13 + int32(16)
	v869 = v13 + int32(2080)
	v871 = v609 + v864
	v873 = int32(-98)
	if v865 == int32(0) {
		v889 = v873
		goto L334
	} else {
		goto L335
	}
L333:
	;
	if v889 != 0 {
		goto L321
	} else {
		goto L343
	}
L334:
	;
	goto L333
L335:
	;
	if v867 == int32(0) {
		v889 = v873
		goto L334
	} else {
		goto L336
	}
L336:
	;
	if v869 == int32(0) {
		v889 = v873
		goto L334
	} else {
		goto L337
	}
L337:
	;
	if v871 == int32(0) {
		v889 = v873
		goto L334
	} else {
		goto L338
	}
L338:
	;
	if v869 != v871 {
		goto L339
	} else {
		goto L340
	}
L339:
	;
	v883 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 2, 2))))
	v884 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 0, 2))))
	v885 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 0, 2))))
	if base.Ui32(v883) < base.Ui32(v884+v885) {
		v889 = v873
		goto L334
	} else {
		goto L342
	}
L340:
	;
	goto L341
L341:
	;
	v888 = F__sp_mulmod(m, v865, v867, v869, v871)
	mBase = m.M
	v889 = v888
	goto L334
L342:
	;
	goto L341
L343:
	;
	v890 = int32(4120)
	v891 = v484 + v890
	v893 = v13 + int32(16)
	v895 = v13 + int32(2080)
	v897 = v609 + v890
	v899 = int32(-98)
	if v891 == int32(0) {
		v915 = v899
		goto L345
	} else {
		goto L346
	}
L344:
	;
	if v915 != 0 {
		goto L321
	} else {
		goto L354
	}
L345:
	;
	goto L344
L346:
	;
	if v893 == int32(0) {
		v915 = v899
		goto L345
	} else {
		goto L347
	}
L347:
	;
	if v895 == int32(0) {
		v915 = v899
		goto L345
	} else {
		goto L348
	}
L348:
	;
	if v897 == int32(0) {
		v915 = v899
		goto L345
	} else {
		goto L349
	}
L349:
	;
	if v895 != v897 {
		goto L350
	} else {
		goto L351
	}
L350:
	;
	v909 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 2, 2))))
	v910 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 0, 2))))
	v911 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 0, 2))))
	if base.Ui32(v909) < base.Ui32(v910+v911) {
		v915 = v899
		goto L345
	} else {
		goto L353
	}
L351:
	;
	goto L352
L352:
	;
	v914 = F__sp_mulmod(m, v891, v893, v895, v897)
	mBase = m.M
	v915 = v914
	goto L345
L353:
	;
	goto L352
L354:
	;
	v918 = int32(1)
	goto L320
L355:
	;
	if v940 != 0 {
		goto L244
	} else {
		goto L365
	}
L356:
	;
	goto L355
L357:
	;
	if v920 == int32(0) {
		v940 = v924
		goto L356
	} else {
		goto L358
	}
L358:
	;
	if v922 == int32(0) {
		v940 = v924
		goto L356
	} else {
		goto L359
	}
L359:
	;
	if v616 == int32(0) {
		v940 = v924
		goto L356
	} else {
		goto L360
	}
L360:
	;
	if v922 != v616 {
		goto L361
	} else {
		goto L362
	}
L361:
	;
	v934 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 2, 2))))
	v935 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920)), 0, 2))))
	v936 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 2))))
	if base.Ui32(v934) < base.Ui32(v935+v936) {
		v940 = v924
		goto L356
	} else {
		goto L364
	}
L362:
	;
	goto L363
L363:
	;
	v939 = F__sp_mulmod(m, v483, v920, v922, v616)
	mBase = m.M
	v940 = v939
	goto L356
L364:
	;
	goto L363
L365:
	;
	v941 = int32(2060)
	v942 = v483 + v941
	v944 = v13 + int32(16)
	v946 = v13 + int32(2080)
	v948 = v616 + v941
	v950 = int32(-98)
	if v942 == int32(0) {
		v966 = v950
		goto L367
	} else {
		goto L368
	}
L366:
	;
	if v966 != 0 {
		goto L244
	} else {
		goto L376
	}
L367:
	;
	goto L366
L368:
	;
	if v944 == int32(0) {
		v966 = v950
		goto L367
	} else {
		goto L369
	}
L369:
	;
	if v946 == int32(0) {
		v966 = v950
		goto L367
	} else {
		goto L370
	}
L370:
	;
	if v948 == int32(0) {
		v966 = v950
		goto L367
	} else {
		goto L371
	}
L371:
	;
	if v946 != v948 {
		goto L372
	} else {
		goto L373
	}
L372:
	;
	v960 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v948)), 2, 2))))
	v961 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 0, 2))))
	v962 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 0, 2))))
	if base.Ui32(v960) < base.Ui32(v961+v962) {
		v966 = v950
		goto L367
	} else {
		goto L375
	}
L373:
	;
	goto L374
L374:
	;
	v965 = F__sp_mulmod(m, v942, v944, v946, v948)
	mBase = m.M
	v966 = v965
	goto L367
L375:
	;
	goto L374
L376:
	;
	v967 = int32(4120)
	v968 = v483 + v967
	v970 = v13 + int32(16)
	v972 = v13 + int32(2080)
	v974 = v616 + v967
	v976 = int32(-98)
	if v968 == int32(0) {
		v992 = v976
		goto L378
	} else {
		goto L379
	}
L377:
	;
	if v992|(v918^int32(1)) != 0 {
		goto L244
	} else {
		goto L387
	}
L378:
	;
	goto L377
L379:
	;
	if v970 == int32(0) {
		v992 = v976
		goto L378
	} else {
		goto L380
	}
L380:
	;
	if v972 == int32(0) {
		v992 = v976
		goto L378
	} else {
		goto L381
	}
L381:
	;
	if v974 == int32(0) {
		v992 = v976
		goto L378
	} else {
		goto L382
	}
L382:
	;
	if v972 != v974 {
		goto L383
	} else {
		goto L384
	}
L383:
	;
	v986 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974)), 2, 2))))
	v987 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 2))))
	v988 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 0, 2))))
	if base.Ui32(v986) < base.Ui32(v987+v988) {
		v992 = v976
		goto L378
	} else {
		goto L386
	}
L384:
	;
	goto L385
L385:
	;
	v991 = F__sp_mulmod(m, v968, v970, v972, v974)
	mBase = m.M
	v992 = v991
	goto L378
L386:
	;
	goto L385
L387:
	;
	goto L285
L388:
	;
	if v1039 != 0 {
		goto L244
	} else {
		goto L400
	}
L389:
	;
	goto L388
L390:
	;
	if v616 == int32(0) {
		v1039 = v1002
		goto L389
	} else {
		goto L391
	}
L391:
	;
	if v485 == int32(0) {
		v1039 = v1002
		goto L389
	} else {
		goto L392
	}
L392:
	;
	if v1000 == int32(0) {
		v1039 = v1002
		goto L389
	} else {
		goto L393
	}
L393:
	;
	v1011 = int32(-217)
	v1012 = F_sp_cmp(m, v609, v1000)
	mBase = m.M
	if v1012 != int32(-1) {
		v1039 = v1011
		goto L389
	} else {
		goto L394
	}
L394:
	;
	v1017 = F_sp_cmp(m, v609+int32(2060), v1000)
	mBase = m.M
	if v1017 != int32(-1) {
		v1039 = v1011
		goto L389
	} else {
		goto L395
	}
L395:
	;
	v1022 = F_sp_cmp(m, v609+int32(4120), v1000)
	mBase = m.M
	if v1022 != int32(-1) {
		v1039 = v1011
		goto L389
	} else {
		goto L396
	}
L396:
	;
	v1025 = F_sp_cmp(m, v616, v1000)
	mBase = m.M
	if v1025 != int32(-1) {
		v1039 = v1011
		goto L389
	} else {
		goto L397
	}
L397:
	;
	v1030 = F_sp_cmp(m, v616+int32(2060), v1000)
	mBase = m.M
	if v1030 != int32(-1) {
		v1039 = v1011
		goto L389
	} else {
		goto L398
	}
L398:
	;
	v1035 = F_sp_cmp(m, v616+int32(4120), v1000)
	mBase = m.M
	if v1035 != int32(-1) {
		v1039 = v1011
		goto L389
	} else {
		goto L399
	}
L399:
	;
	v1038 = F__ecc_projective_add_point(m, v609, v616, v485, v1000, v1001)
	mBase = m.M
	v1039 = v1038
	goto L389
L400:
	;
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v1043 = F_ecc_map(m, v485, v13+int32(2080), v1042)
	mBase = m.M
	v1044 = m.ExcPending
	if v1044 != 0 {
		goto L237
	} else {
		goto L401
	}
L401:
	;
	v1046 = v13 + int32(4144)
	if v1046 != 0 {
		goto L403
	} else {
		goto L404
	}
L402:
	;
	v1068 = v13 + int32(2080)
	if v1068 != 0 {
		goto L410
	} else {
		goto L411
	}
L403:
	;
	v1048 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 0, 2))))
	if v1048 == int32(0) {
		goto L406
	} else {
		goto L407
	}
L404:
	;
	goto L405
L405:
	;
	goto L402
L406:
	;
	v1060 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 0, 2))) = uint16(v1060)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 8, 4))) = v1060
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 4, 1))) = uint8(v1060)
	goto L405
L407:
	;
	v1052 = v1048 << (uint(int32(2)) % 32)
	if v1052 == int32(0) {
		goto L406
	} else {
		goto L408
	}
L408:
	;
	base.MemoryFill(m, v13+int32(4152), int32(0), v1052)
	goto L406
L409:
	;
	v1090 = v13 + int32(16)
	if v1090 != 0 {
		goto L417
	} else {
		goto L418
	}
L410:
	;
	v1070 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 0, 2))))
	if v1070 == int32(0) {
		goto L413
	} else {
		goto L414
	}
L411:
	;
	goto L412
L412:
	;
	goto L409
L413:
	;
	v1082 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 0, 2))) = uint16(v1082)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 8, 4))) = v1082
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 4, 1))) = uint8(v1082)
	goto L412
L414:
	;
	v1074 = v1070 << (uint(int32(2)) % 32)
	if v1074 == int32(0) {
		goto L413
	} else {
		goto L415
	}
L415:
	;
	base.MemoryFill(m, v13+int32(2088), int32(0), v1074)
	goto L413
L416:
	;
	F_wc_ecc_del_point_h(m, v609, int32(0))
	mBase = m.M
	v1113 = m.ExcPending
	if v1113 != 0 {
		goto L237
	} else {
		goto L423
	}
L417:
	;
	v1092 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 0, 2))))
	if v1092 == int32(0) {
		goto L420
	} else {
		goto L421
	}
L418:
	;
	goto L419
L419:
	;
	goto L416
L420:
	;
	v1104 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 0, 2))) = uint16(v1104)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 8, 4))) = v1104
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 4, 1))) = uint8(v1104)
	goto L419
L421:
	;
	v1096 = v1092 << (uint(int32(2)) % 32)
	if v1096 == int32(0) {
		goto L420
	} else {
		goto L422
	}
L422:
	;
	base.MemoryFill(m, v13+int32(24), int32(0), v1096)
	goto L420
L423:
	;
	F_wc_ecc_del_point_h(m, v616, int32(0))
	mBase = m.M
	v1116 = m.ExcPending
	if v1116 != 0 {
		goto L237
	} else {
		goto L424
	}
L424:
	;
	if v1043 != 0 {
		v1204 = v487
		goto L1
	} else {
		goto L425
	}
L425:
	;
	v1117 = F_ec_point_external_set(m, l1)
	mBase = m.M
	v1118 = m.ExcPending
	if v1118 != 0 {
		goto L237
	} else {
		goto L426
	}
L426:
	;
	v1204 = base.B2i32(v1117 == int32(1))
	goto L1
L427:
	;
	v1149 = v13 + int32(2080)
	if v1149 != 0 {
		goto L435
	} else {
		goto L436
	}
L428:
	;
	v1129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 0, 2))))
	if v1129 == int32(0) {
		goto L431
	} else {
		goto L432
	}
L429:
	;
	goto L430
L430:
	;
	goto L427
L431:
	;
	v1141 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 0, 2))) = uint16(v1141)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 8, 4))) = v1141
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 4, 1))) = uint8(v1141)
	goto L430
L432:
	;
	v1133 = v1129 << (uint(int32(2)) % 32)
	if v1133 == int32(0) {
		goto L431
	} else {
		goto L433
	}
L433:
	;
	base.MemoryFill(m, v13+int32(4152), int32(0), v1133)
	goto L431
L434:
	;
	v1171 = v13 + int32(16)
	if v1171 != 0 {
		goto L442
	} else {
		goto L443
	}
L435:
	;
	v1151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 0, 2))))
	if v1151 == int32(0) {
		goto L438
	} else {
		goto L439
	}
L436:
	;
	goto L437
L437:
	;
	goto L434
L438:
	;
	v1163 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 0, 2))) = uint16(v1163)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 8, 4))) = v1163
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 4, 1))) = uint8(v1163)
	goto L437
L439:
	;
	v1155 = v1151 << (uint(int32(2)) % 32)
	if v1155 == int32(0) {
		goto L438
	} else {
		goto L440
	}
L440:
	;
	base.MemoryFill(m, v13+int32(2088), int32(0), v1155)
	goto L438
L441:
	;
	F_wc_ecc_del_point_h(m, v1124, int32(0))
	mBase = m.M
	v1194 = m.ExcPending
	if v1194 != 0 {
		goto L237
	} else {
		goto L448
	}
L442:
	;
	v1173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171)), 0, 2))))
	if v1173 == int32(0) {
		goto L445
	} else {
		goto L446
	}
L443:
	;
	goto L444
L444:
	;
	goto L441
L445:
	;
	v1185 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171)), 0, 2))) = uint16(v1185)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171)), 8, 4))) = v1185
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171)), 4, 1))) = uint8(v1185)
	goto L444
L446:
	;
	v1177 = v1173 << (uint(int32(2)) % 32)
	if v1177 == int32(0) {
		goto L445
	} else {
		goto L447
	}
L447:
	;
	base.MemoryFill(m, v13+int32(24), int32(0), v1177)
	goto L445
L448:
	;
	F_wc_ecc_del_point_h(m, v1123, int32(0))
	mBase = m.M
	v1197 = m.ExcPending
	if v1197 != 0 {
		goto L237
	} else {
		goto L449
	}
L449:
	;
	v1204 = v487
	goto L1
}
func F_wolfSSL_EC_get_builtin_curves(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	v3 = int32(0)
	v7 = int32(5)
	if l0 == v3 {
		v89 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v89
L2:
	;
	if l1 == int32(0) {
		v89 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = int32(5)
	if base.Ui32(v12) < base.Ui32(l1) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v15 = v12
	goto L6
L5:
	;
	v15 = l1
	goto L6
L6:
	;
	v19 = v3
	goto L7
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19*int32(52)+int32(18537440))), 4, 4)))
	v29 = v27 - int32(1)
	if base.Ui32(v29) <= base.Ui32(int32(26)) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v89 = v15
	goto L1
L9:
	;
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29<<(uint(int32(1))%32)+int32(15930360))), 0, 2))))
	v37 = v36
	goto L11
L10:
	;
	v37 = int32(-1)
	goto L11
L11:
	;
	v40 = l0 + v19<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v37
	v45 = int32(-2160)
	goto L15
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = v82
	v85 = v19 + int32(1)
	if v85 != v15 {
		v19 = v85
		goto L7
	} else {
		goto L26
	}
L13:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(18531592))), 12, 4)))
	v82 = v81
	goto L12
L14:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(18531572))), 12, 4)))
	v82 = v78
	goto L12
L15:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(18531552))), 0, 4)))
	if v37 == v51 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(18531612))), 12, 4)))
	v82 = v75
	goto L12
L17:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(18531552))), 12, 4)))
	v82 = v55
	goto L12
L18:
	;
	goto L19
L19:
	;
	v56 = int32(0)
	if v45 == v56 {
		v82 = v56
		goto L12
	} else {
		goto L20
	}
L20:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(18531572))), 0, 4)))
	if v61 == v37 {
		goto L14
	} else {
		goto L21
	}
L21:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(18531592))), 0, 4)))
	if v65 == v37 {
		goto L13
	} else {
		goto L22
	}
L22:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(18531612))), 0, 4)))
	if v37 != v69 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v45 = v45 + int32(80)
	goto L15
L24:
	;
	goto L25
L25:
	;
	goto L16
L26:
	;
	goto L8
}
