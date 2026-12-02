package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SetKeys(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int64
	_ = v112
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int64
	_ = v191
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int64
	_ = v269
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int64
	_ = v348
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v401 int32
	_ = v401
	var v407 int32
	_ = v407
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v428 int32
	_ = v428
	var v456 int64
	_ = v456
	var v458 int64
	_ = v458
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v479 int32
	_ = v479
	var v507 int64
	_ = v507
	var v509 int64
	_ = v509
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v529 int32
	_ = v529
	var v557 int64
	_ = v557
	var v559 int64
	_ = v559
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v580 int32
	_ = v580
	var v608 int64
	_ = v608
	var v610 int64
	_ = v610
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v721 int32
	_ = v721
	var v725 int32
	_ = v725
	var v730 int32
	_ = v730
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v746 int32
	_ = v746
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v771 int32
	_ = v771
	var v774 int32
	_ = v774
	var v779 int32
	_ = v779
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v788 int32
	_ = v788
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v796 int32
	_ = v796
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v806 int32
	_ = v806
	var v809 int32
	_ = v809
	var v814 int32
	_ = v814
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v822 int32
	_ = v822
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v833 int32
	_ = v833
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v870 int32
	_ = v870
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v880 int32
	_ = v880
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v900 int32
	_ = v900
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v917 int32
	_ = v917
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v929 int32
	_ = v929
	var v933 int32
	_ = v933
	var v938 int32
	_ = v938
	var v945 int32
	_ = v945
	var v949 int32
	_ = v949
	var v954 int32
	_ = v954
	var v963 int32
	_ = v963
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v970, v970__h uint64
	_, _ = v970, v970__h
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v990 int32
	_ = v990
	var v992, v992__h uint64
	_, _ = v992, v992__h
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1004 int32
	_ = v1004
	var v1013 int32
	_ = v1013
	var v1017 int32
	_ = v1017
	var v1019 int64
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1038, v1038__h uint64
	_, _ = v1038, v1038__h
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1043 int32
	_ = v1043
	var v1045 int32
	_ = v1045
	var v1058 int32
	_ = v1058
	var v1060, v1060__h uint64
	_, _ = v1060, v1060__h
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1072 int32
	_ = v1072
	var v1081 int32
	_ = v1081
	var v1088 int32
	_ = v1088
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1095, v1095__h uint64
	_, _ = v1095, v1095__h
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1115 int32
	_ = v1115
	var v1117, v1117__h uint64
	_, _ = v1117, v1117__h
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1129 int32
	_ = v1129
	var v1138 int32
	_ = v1138
	var v1142 int32
	_ = v1142
	var v1144 int64
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1156 int32
	_ = v1156
	var v1158 int32
	_ = v1158
	var v1159 int32
	_ = v1159
	var v1163, v1163__h uint64
	_, _ = v1163, v1163__h
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1168 int32
	_ = v1168
	var v1170 int32
	_ = v1170
	var v1183 int32
	_ = v1183
	var v1185, v1185__h uint64
	_, _ = v1185, v1185__h
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1197 int32
	_ = v1197
	var v1206 int32
	_ = v1206
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1216 int64
	_ = v1216
	var v1220 int32
	_ = v1220
	var v1224 int32
	_ = v1224
	var v1230 int32
	_ = v1230
	var v1236 int32
	_ = v1236
	var v1242 int32
	_ = v1242
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
	if v11 == int32(9) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v1236
L2:
	;
	v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
	if v622 == int32(6) {
		goto L261
	} else {
		goto L262
	}
L3:
	;
	if l0 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v357 = v11
	goto L5
L5:
	;
	if v357&int32(255) != int32(4) {
		goto L2
	} else {
		goto L155
	}
L6:
	;
	if l1 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v16 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v18 = F_wolfSSL_Malloc(m, int32(68))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v18
	if v18 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	return int32(-125)
L12:
	;
	if l4 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v28 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v30 = F_wolfSSL_Malloc(m, int32(68))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v30
	if v30 != 0 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	return int32(-125)
L17:
	;
	if l0 != 0 {
		goto L149
	} else {
		goto L150
	}
L18:
	;
	if l0 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	if l0 != 0 {
		goto L85
	} else {
		goto L86
	}
L21:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v40 = l2 + int32(128)
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v44 = m.G0
	v46 = v44 - int32(32)
	v47 = int32(-173)
	if v38 == int32(0) {
		v109 = v47
		goto L25
	} else {
		goto L26
	}
L22:
	;
	goto L23
L23:
	;
	if l1 == int32(0) {
		goto L17
	} else {
		goto L54
	}
L24:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4))) = v110
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 232, 8))) = v112
	if v109 != 0 {
		v1236 = v109
		goto L1
	} else {
		goto L53
	}
L25:
	;
	goto L24
L26:
	;
	if v40 == int32(0) {
		v109 = v47
		goto L25
	} else {
		goto L27
	}
L27:
	;
	switch v41 - int32(16) {
	case 0, 16:
		goto L28
	default:
		v109 = v47
		goto L25
	}
L28:
	;
	if v40&int32(3) != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	if v41 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v57 = v40
	goto L31
L31:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v60
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4))) = v64
	v66 = int32(0)
	v70 = base.B2i32(v41 == int32(32))
	if v41 == int32(32) {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	base.MemoryCopy(m, v46, v40, v41)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v57 = v46
	goto L31
L35:
	;
	v71 = int32(16)
	goto L37
L36:
	;
	v71 = v66
	goto L37
L37:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v71)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4))) = v73
	if v41 == int32(32) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v77 = int32(20)
	goto L40
L39:
	;
	v77 = int32(4)
	goto L40
L40:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v77)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4))) = v79
	if v41 == int32(32) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v83 = int32(24)
	goto L43
L42:
	;
	v83 = int32(8)
	goto L43
L43:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v83)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 4))) = v85
	if v41 == int32(32) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v89 = int32(28)
	goto L46
L45:
	;
	v89 = int32(12)
	goto L46
L46:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v89)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 64, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = int32(1797285236)
	if v41 == int32(32) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v98 = int32(2036477234)
	goto L49
L48:
	;
	v98 = int32(2036477238)
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v98
	if v41 == int32(32) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v102 = int32(857760878)
	goto L52
L51:
	;
	v102 = int32(824206446)
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(1634760805)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 44, 4))) = v91
	v109 = v66
	goto L25
L53:
	;
	goto L23
L54:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v119 = l2 + int32(160)
	v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v123 = m.G0
	v125 = v123 - int32(32)
	v126 = int32(-173)
	if v117 == int32(0) {
		v188 = v126
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 252, 4))) = v189
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 208, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 8))) = v191
	if v188 == int32(0) {
		goto L17
	} else {
		goto L84
	}
L56:
	;
	goto L55
L57:
	;
	if v119 == int32(0) {
		v188 = v126
		goto L56
	} else {
		goto L58
	}
L58:
	;
	switch v120 - int32(16) {
	case 0, 16:
		goto L59
	default:
		v188 = v126
		goto L56
	}
L59:
	;
	if v119&int32(3) != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	if v120 != 0 {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	v136 = v119
	goto L62
L62:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 4))) = v137
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4))) = v139
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 24, 4))) = v141
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 28, 4))) = v143
	v145 = int32(0)
	v149 = base.B2i32(v120 == int32(32))
	if v120 == int32(32) {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	base.MemoryCopy(m, v125, v119, v120)
	goto L65
L64:
	;
	goto L65
L65:
	;
	v136 = v125
	goto L62
L66:
	;
	v150 = int32(16)
	goto L68
L67:
	;
	v150 = v145
	goto L68
L68:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v150)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 32, 4))) = v152
	if v120 == int32(32) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v156 = int32(20)
	goto L71
L70:
	;
	v156 = int32(4)
	goto L71
L71:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v156)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 36, 4))) = v158
	if v120 == int32(32) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v162 = int32(24)
	goto L74
L73:
	;
	v162 = int32(8)
	goto L74
L74:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v162)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 40, 4))) = v164
	if v120 == int32(32) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v168 = int32(28)
	goto L77
L76:
	;
	v168 = int32(12)
	goto L77
L77:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v168)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 64, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 4))) = int32(1797285236)
	if v120 == int32(32) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v177 = int32(2036477234)
	goto L80
L79:
	;
	v177 = int32(2036477238)
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = v177
	if v120 == int32(32) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v181 = int32(857760878)
	goto L83
L82:
	;
	v181 = int32(824206446)
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = int32(1634760805)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 44, 4))) = v170
	v188 = v145
	goto L56
L84:
	;
	v1236 = v188
	goto L1
L85:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v197 = l2 + int32(160)
	v198 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v201 = m.G0
	v203 = v201 - int32(32)
	v204 = int32(-173)
	if v195 == int32(0) {
		v266 = v204
		goto L89
	} else {
		goto L90
	}
L86:
	;
	goto L87
L87:
	;
	if l1 == int32(0) {
		goto L17
	} else {
		goto L118
	}
L88:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4))) = v267
	v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 208, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 232, 8))) = v269
	if v266 != 0 {
		v1236 = v266
		goto L1
	} else {
		goto L117
	}
L89:
	;
	goto L88
L90:
	;
	if v197 == int32(0) {
		v266 = v204
		goto L89
	} else {
		goto L91
	}
L91:
	;
	switch v198 - int32(16) {
	case 0, 16:
		goto L92
	default:
		v266 = v204
		goto L89
	}
L92:
	;
	if v197&int32(3) != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	if v198 != 0 {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	v214 = v197
	goto L95
L95:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 16, 4))) = v215
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 20, 4))) = v217
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 24, 4))) = v219
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 28, 4))) = v221
	v223 = int32(0)
	v227 = base.B2i32(v198 == int32(32))
	if v198 == int32(32) {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	base.MemoryCopy(m, v203, v197, v198)
	goto L98
L97:
	;
	goto L98
L98:
	;
	v214 = v203
	goto L95
L99:
	;
	v228 = int32(16)
	goto L101
L100:
	;
	v228 = v223
	goto L101
L101:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+v228)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 32, 4))) = v230
	if v198 == int32(32) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v234 = int32(20)
	goto L104
L103:
	;
	v234 = int32(4)
	goto L104
L104:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+v234)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 36, 4))) = v236
	if v198 == int32(32) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v240 = int32(24)
	goto L107
L106:
	;
	v240 = int32(8)
	goto L107
L107:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+v240)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 40, 4))) = v242
	if v198 == int32(32) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v246 = int32(28)
	goto L110
L109:
	;
	v246 = int32(12)
	goto L110
L110:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+v246)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 64, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 12, 4))) = int32(1797285236)
	if v198 == int32(32) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v255 = int32(2036477234)
	goto L113
L112:
	;
	v255 = int32(2036477238)
	goto L113
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))) = v255
	if v198 == int32(32) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v259 = int32(857760878)
	goto L116
L115:
	;
	v259 = int32(824206446)
	goto L116
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4))) = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = int32(1634760805)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 44, 4))) = v248
	v266 = v223
	goto L89
L117:
	;
	goto L87
L118:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v276 = l2 + int32(128)
	v277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v280 = m.G0
	v282 = v280 - int32(32)
	v283 = int32(-173)
	if v274 == int32(0) {
		v345 = v283
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 252, 4))) = v346
	v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 8))) = v348
	if v345 != 0 {
		v1236 = v345
		goto L1
	} else {
		goto L148
	}
L120:
	;
	goto L119
L121:
	;
	if v276 == int32(0) {
		v345 = v283
		goto L120
	} else {
		goto L122
	}
L122:
	;
	switch v277 - int32(16) {
	case 0, 16:
		goto L123
	default:
		v345 = v283
		goto L120
	}
L123:
	;
	if v276&int32(3) != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	if v277 != 0 {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	v293 = v276
	goto L126
L126:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 16, 4))) = v294
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 20, 4))) = v296
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 24, 4))) = v298
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 28, 4))) = v300
	v302 = int32(0)
	v306 = base.B2i32(v277 == int32(32))
	if v277 == int32(32) {
		goto L130
	} else {
		goto L131
	}
L127:
	;
	base.MemoryCopy(m, v282, v276, v277)
	goto L129
L128:
	;
	goto L129
L129:
	;
	v293 = v282
	goto L126
L130:
	;
	v307 = int32(16)
	goto L132
L131:
	;
	v307 = v302
	goto L132
L132:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293+v307)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 32, 4))) = v309
	if v277 == int32(32) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v313 = int32(20)
	goto L135
L134:
	;
	v313 = int32(4)
	goto L135
L135:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293+v313)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 36, 4))) = v315
	if v277 == int32(32) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v319 = int32(24)
	goto L138
L137:
	;
	v319 = int32(8)
	goto L138
L138:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293+v319)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 40, 4))) = v321
	if v277 == int32(32) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v325 = int32(28)
	goto L141
L140:
	;
	v325 = int32(12)
	goto L141
L141:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293+v325)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 64, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 12, 4))) = int32(1797285236)
	if v277 == int32(32) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v334 = int32(2036477234)
	goto L144
L143:
	;
	v334 = int32(2036477238)
	goto L144
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 8, 4))) = v334
	if v277 == int32(32) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v338 = int32(857760878)
	goto L147
L146:
	;
	v338 = int32(824206446)
	goto L147
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 4, 4))) = v338
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4))) = int32(1634760805)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 44, 4))) = v327
	v345 = v302
	goto L120
L148:
	;
	goto L17
L149:
	;
	v351 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))) = uint8(v351)
	goto L151
L150:
	;
	goto L151
L151:
	;
	if l1 != 0 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v353 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))) = uint8(v353)
	goto L154
L153:
	;
	goto L154
L154:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
	v357 = v355
	goto L5
L155:
	;
	if l0 != 0 {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v362 != 0 {
		v369 = v362
		goto L159
	} else {
		goto L160
	}
L157:
	;
	goto L158
L158:
	;
	if l1 != 0 {
		goto L163
	} else {
		goto L164
	}
L159:
	;
	base.MemoryFill(m, v369, int32(0), int32(404))
	goto L158
L160:
	;
	v364 = F_wolfSSL_Malloc(m, int32(404))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L9
	} else {
		goto L161
	}
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v364
	if v364 != 0 {
		v369 = v364
		goto L159
	} else {
		goto L162
	}
L162:
	;
	return int32(-125)
L163:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v374 != 0 {
		v381 = v374
		goto L166
	} else {
		goto L167
	}
L164:
	;
	goto L165
L165:
	;
	if l0 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L166:
	;
	base.MemoryFill(m, v381, int32(0), int32(404))
	goto L165
L167:
	;
	v376 = F_wolfSSL_Malloc(m, int32(404))
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L9
	} else {
		goto L168
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v376
	if v376 != 0 {
		v381 = v376
		goto L166
	} else {
		goto L169
	}
L169:
	;
	return int32(-125)
L170:
	;
	if l1 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L171:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v388 == int32(0) {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	if v394 == int32(0) {
		goto L170
	} else {
		goto L176
	}
L173:
	;
	v394 = int32(-173)
	goto L172
L174:
	;
	goto L175
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 400, 4))) = l5
	v394 = int32(0)
	goto L172
L176:
	;
	return int32(-182)
L177:
	;
	if l4 == int32(1) {
		goto L185
	} else {
		goto L186
	}
L178:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v401 == int32(0) {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	if v407 == int32(0) {
		goto L177
	} else {
		goto L183
	}
L180:
	;
	v407 = int32(-173)
	goto L179
L181:
	;
	goto L182
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 400, 4))) = l5
	v407 = int32(0)
	goto L179
L183:
	;
	return int32(-182)
L184:
	;
	if l0 != 0 {
		goto L256
	} else {
		goto L257
	}
L185:
	;
	if l0 != 0 {
		goto L188
	} else {
		goto L189
	}
L186:
	;
	goto L187
L187:
	;
	if l0 != 0 {
		goto L222
	} else {
		goto L223
	}
L188:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v418 = l2 + int32(192)
	v419 = int32(0)
	v421 = int32(-173)
	if v414 == v419 {
		v461 = v421
		goto L192
	} else {
		goto L193
	}
L189:
	;
	goto L190
L190:
	;
	if l1 == int32(0) {
		goto L184
	} else {
		goto L206
	}
L191:
	;
	if v461 != 0 {
		v1236 = v461
		goto L1
	} else {
		goto L205
	}
L192:
	;
	goto L191
L193:
	;
	if l2+int32(128) == int32(0) {
		v461 = v421
		goto L192
	} else {
		goto L194
	}
L194:
	;
	goto L195
L195:
	;
	v428 = int32(0)
	base.MemoryFill(m, v414, v428, int32(128))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 392, 4))) = v428
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 384, 4))) = v428
	goto L197
L197:
	;
	goto L198
L198:
	;
	v1242 = int32(128)
	F_DesSetKey(m, l2+v1242, v419, v414)
	mBase = m.M
	F_DesSetKey(m, l2+int32(136), int32(1), v414+v1242)
	mBase = m.M
	goto L199
L199:
	;
	goto L201
L201:
	;
	F_DesSetKey(m, l2+int32(144), v419, v414+int32(256))
	mBase = m.M
	if v418 != 0 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v456 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 8)))
	v458 = v456
	goto L204
L203:
	;
	v458 = int64(0)
	goto L204
L204:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 384, 8))) = v458
	v461 = int32(0)
	goto L192
L205:
	;
	goto L190
L206:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v469 = l2 + int32(208)
	v470 = int32(1)
	v472 = int32(-173)
	if v465 == int32(0) {
		v512 = v472
		goto L208
	} else {
		goto L209
	}
L207:
	;
	if v512 == int32(0) {
		goto L184
	} else {
		goto L221
	}
L208:
	;
	goto L207
L209:
	;
	if l2+int32(160) == int32(0) {
		v512 = v472
		goto L208
	} else {
		goto L210
	}
L210:
	;
	goto L211
L211:
	;
	v479 = int32(0)
	base.MemoryFill(m, v465, v479, int32(128))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 392, 4))) = v479
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 384, 4))) = v479
	goto L212
L212:
	;
	goto L214
L214:
	;
	F_DesSetKey(m, l2+int32(176), v470, v465)
	mBase = m.M
	F_DesSetKey(m, l2+int32(168), int32(0), v465+int32(128))
	mBase = m.M
	goto L216
L216:
	;
	goto L217
L217:
	;
	F_DesSetKey(m, l2+int32(160), v470, v465+int32(256))
	mBase = m.M
	if v469 != 0 {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v507 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 8)))
	v509 = v507
	goto L220
L219:
	;
	v509 = int64(0)
	goto L220
L220:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 384, 8))) = v509
	v512 = int32(0)
	goto L208
L221:
	;
	v1236 = v512
	goto L1
L222:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v519 = l2 + int32(208)
	v520 = int32(0)
	v522 = int32(-173)
	if v515 == v520 {
		v562 = v522
		goto L226
	} else {
		goto L227
	}
L223:
	;
	goto L224
L224:
	;
	if l1 == int32(0) {
		goto L184
	} else {
		goto L240
	}
L225:
	;
	if v562 != 0 {
		v1236 = v562
		goto L1
	} else {
		goto L239
	}
L226:
	;
	goto L225
L227:
	;
	if l2+int32(160) == int32(0) {
		v562 = v522
		goto L226
	} else {
		goto L228
	}
L228:
	;
	goto L229
L229:
	;
	v529 = int32(0)
	base.MemoryFill(m, v515, v529, int32(128))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 392, 4))) = v529
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 384, 4))) = v529
	goto L231
L231:
	;
	goto L232
L232:
	;
	F_DesSetKey(m, l2+int32(160), v520, v515)
	mBase = m.M
	F_DesSetKey(m, l2+int32(168), int32(1), v515+int32(128))
	mBase = m.M
	goto L233
L233:
	;
	goto L235
L235:
	;
	F_DesSetKey(m, l2+int32(176), v520, v515+int32(256))
	mBase = m.M
	if v519 != 0 {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	v557 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 8)))
	v559 = v557
	goto L238
L237:
	;
	v559 = int64(0)
	goto L238
L238:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 384, 8))) = v559
	v562 = int32(0)
	goto L226
L239:
	;
	goto L224
L240:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v570 = l2 + int32(192)
	v571 = int32(1)
	v573 = int32(-173)
	if v566 == int32(0) {
		v613 = v573
		goto L242
	} else {
		goto L243
	}
L241:
	;
	if v613 != 0 {
		v1236 = v613
		goto L1
	} else {
		goto L255
	}
L242:
	;
	goto L241
L243:
	;
	if l2+int32(128) == int32(0) {
		v613 = v573
		goto L242
	} else {
		goto L244
	}
L244:
	;
	goto L245
L245:
	;
	v580 = int32(0)
	base.MemoryFill(m, v566, v580, int32(128))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 392, 4))) = v580
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 384, 4))) = v580
	goto L246
L246:
	;
	goto L248
L248:
	;
	F_DesSetKey(m, l2+int32(144), v571, v566)
	mBase = m.M
	F_DesSetKey(m, l2+int32(136), int32(0), v566+int32(128))
	mBase = m.M
	goto L250
L250:
	;
	goto L251
L251:
	;
	F_DesSetKey(m, l2+int32(128), v571, v566+int32(256))
	mBase = m.M
	if v570 != 0 {
		goto L252
	} else {
		goto L253
	}
L252:
	;
	v608 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 8)))
	v610 = v608
	goto L254
L253:
	;
	v610 = int64(0)
	goto L254
L254:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 384, 8))) = v610
	v613 = int32(0)
	goto L242
L255:
	;
	goto L184
L256:
	;
	v615 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))) = uint8(v615)
	goto L258
L257:
	;
	goto L258
L258:
	;
	if l1 == int32(0) {
		goto L2
	} else {
		goto L259
	}
L259:
	;
	v619 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))) = uint8(v619)
	goto L2
L260:
	;
	if l0 != 0 {
		goto L480
	} else {
		goto L481
	}
L261:
	;
	if l0 != 0 {
		goto L264
	} else {
		goto L265
	}
L262:
	;
	v828 = v622
	goto L263
L263:
	;
	if v828&int32(255) != int32(7) {
		goto L260
	} else {
		goto L360
	}
L264:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v625 == int32(0) {
		goto L268
	} else {
		goto L269
	}
L265:
	;
	goto L266
L266:
	;
	if l1 != 0 {
		goto L286
	} else {
		goto L287
	}
L267:
	;
	base.MemoryFill(m, v667, int32(0), int32(336))
	goto L266
L268:
	;
	v629 = F_wolfSSL_Malloc(m, int32(336))
	mBase = m.M
	v630 = m.ExcPending
	if v630 != 0 {
		goto L9
	} else {
		goto L271
	}
L269:
	;
	goto L270
L270:
	;
	if v625 != 0 {
		goto L274
	} else {
		goto L275
	}
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v629
	if v629 != 0 {
		v667 = v629
		goto L267
	} else {
		goto L272
	}
L272:
	;
	return int32(-125)
L273:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v667 = v666
	goto L267
L274:
	;
	v636 = base.AtomicFence(m)
	v638 = v625 & int32(3)
	if v638 == int32(0) {
		goto L278
	} else {
		goto L279
	}
L275:
	;
	goto L276
L276:
	;
	goto L273
L277:
	;
	v662 = base.AtomicFence(m)
	goto L276
L278:
	;
	base.MemoryFill(m, v625, int32(0), int32(336))
	goto L277
L279:
	;
	goto L280
L280:
	;
	v645 = int32(4) - v638
	if v645 != 0 {
		goto L281
	} else {
		goto L282
	}
L281:
	;
	base.MemoryFill(m, v625, int32(0), v645)
	goto L283
L282:
	;
	goto L283
L283:
	;
	v648 = v625 + v645
	v649 = int32(0)
	base.MemoryFill(m, v648, v649, int32(332))
	if v638 == v649 {
		goto L277
	} else {
		goto L284
	}
L284:
	;
	if v638 == int32(0) {
		goto L277
	} else {
		goto L285
	}
L285:
	;
	base.MemoryFill(m, v648+int32(332), int32(0), v638)
	goto L277
L286:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v672 == int32(0) {
		goto L290
	} else {
		goto L291
	}
L287:
	;
	goto L288
L288:
	;
	if l0 == int32(0) {
		goto L308
	} else {
		goto L309
	}
L289:
	;
	base.MemoryFill(m, v714, int32(0), int32(336))
	goto L288
L290:
	;
	v676 = F_wolfSSL_Malloc(m, int32(336))
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L9
	} else {
		goto L293
	}
L291:
	;
	goto L292
L292:
	;
	if v672 != 0 {
		goto L296
	} else {
		goto L297
	}
L293:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v676
	if v676 != 0 {
		v714 = v676
		goto L289
	} else {
		goto L294
	}
L294:
	;
	return int32(-125)
L295:
	;
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v714 = v713
	goto L289
L296:
	;
	v683 = base.AtomicFence(m)
	v685 = v672 & int32(3)
	if v685 == int32(0) {
		goto L300
	} else {
		goto L301
	}
L297:
	;
	goto L298
L298:
	;
	goto L295
L299:
	;
	v709 = base.AtomicFence(m)
	goto L298
L300:
	;
	base.MemoryFill(m, v672, int32(0), int32(336))
	goto L299
L301:
	;
	goto L302
L302:
	;
	v692 = int32(4) - v685
	if v692 != 0 {
		goto L303
	} else {
		goto L304
	}
L303:
	;
	base.MemoryFill(m, v672, int32(0), v692)
	goto L305
L304:
	;
	goto L305
L305:
	;
	v695 = v672 + v692
	v696 = int32(0)
	base.MemoryFill(m, v695, v696, int32(332))
	if v685 == v696 {
		goto L299
	} else {
		goto L306
	}
L306:
	;
	if v685 == int32(0) {
		goto L299
	} else {
		goto L307
	}
L307:
	;
	base.MemoryFill(m, v695+int32(332), int32(0), v685)
	goto L299
L308:
	;
	if l1 == int32(0) {
		goto L315
	} else {
		goto L316
	}
L309:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v721 == int32(0) {
		goto L311
	} else {
		goto L312
	}
L310:
	;
	if v730 == int32(0) {
		goto L308
	} else {
		goto L314
	}
L311:
	;
	v730 = int32(-173)
	goto L310
L312:
	;
	goto L313
L313:
	;
	v725 = int32(0)
	base.MemoryFill(m, v721, v725, int32(332))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 332, 4))) = l5
	v730 = v725
	goto L310
L314:
	;
	return int32(-182)
L315:
	;
	if l4 == int32(1) {
		goto L323
	} else {
		goto L324
	}
L316:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v737 == int32(0) {
		goto L318
	} else {
		goto L319
	}
L317:
	;
	if v746 == int32(0) {
		goto L315
	} else {
		goto L321
	}
L318:
	;
	v746 = int32(-173)
	goto L317
L319:
	;
	goto L320
L320:
	;
	v741 = int32(0)
	base.MemoryFill(m, v737, v741, int32(332))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 332, 4))) = l5
	v746 = v741
	goto L317
L321:
	;
	return int32(-182)
L322:
	;
	if l0 != 0 {
		goto L354
	} else {
		goto L355
	}
L323:
	;
	if l0 != 0 {
		goto L326
	} else {
		goto L327
	}
L324:
	;
	goto L325
L325:
	;
	if l0 != 0 {
		goto L340
	} else {
		goto L341
	}
L326:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v756 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v759 = int32(0)
	v761 = int32(-173)
	if v753 == v759 {
		v767 = v761
		goto L330
	} else {
		goto L331
	}
L327:
	;
	goto L328
L328:
	;
	if l1 == int32(0) {
		goto L322
	} else {
		goto L334
	}
L329:
	;
	if v767 != 0 {
		v1236 = v767
		goto L1
	} else {
		goto L333
	}
L330:
	;
	goto L329
L331:
	;
	if base.Ui32(int32(240)) < base.Ui32(v756) {
		v767 = v761
		goto L330
	} else {
		goto L332
	}
L332:
	;
	v766 = F_wc_AesSetKeyLocal(m, v753, l2+int32(128), v756, l2+int32(192), v759)
	mBase = m.M
	v767 = v766
	goto L330
L333:
	;
	goto L328
L334:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v774 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v779 = int32(-173)
	if v771 == int32(0) {
		v785 = v779
		goto L336
	} else {
		goto L337
	}
L335:
	;
	if v785 == int32(0) {
		goto L322
	} else {
		goto L339
	}
L336:
	;
	goto L335
L337:
	;
	if base.Ui32(int32(240)) < base.Ui32(v774) {
		v785 = v779
		goto L336
	} else {
		goto L338
	}
L338:
	;
	v784 = F_wc_AesSetKeyLocal(m, v771, l2+int32(160), v774, l2+int32(208), int32(1))
	mBase = m.M
	v785 = v784
	goto L336
L339:
	;
	v1236 = v785
	goto L1
L340:
	;
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v791 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v794 = int32(0)
	v796 = int32(-173)
	if v788 == v794 {
		v802 = v796
		goto L344
	} else {
		goto L345
	}
L341:
	;
	goto L342
L342:
	;
	if l1 == int32(0) {
		goto L322
	} else {
		goto L348
	}
L343:
	;
	if v802 != 0 {
		v1236 = v802
		goto L1
	} else {
		goto L347
	}
L344:
	;
	goto L343
L345:
	;
	if base.Ui32(int32(240)) < base.Ui32(v791) {
		v802 = v796
		goto L344
	} else {
		goto L346
	}
L346:
	;
	v801 = F_wc_AesSetKeyLocal(m, v788, l2+int32(160), v791, l2+int32(208), v794)
	mBase = m.M
	v802 = v801
	goto L344
L347:
	;
	goto L342
L348:
	;
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v809 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v814 = int32(-173)
	if v806 == int32(0) {
		v820 = v814
		goto L350
	} else {
		goto L351
	}
L349:
	;
	if v820 != 0 {
		v1236 = v820
		goto L1
	} else {
		goto L353
	}
L350:
	;
	goto L349
L351:
	;
	if base.Ui32(int32(240)) < base.Ui32(v809) {
		v820 = v814
		goto L350
	} else {
		goto L352
	}
L352:
	;
	v819 = F_wc_AesSetKeyLocal(m, v806, l2+int32(128), v809, l2+int32(192), int32(1))
	mBase = m.M
	v820 = v819
	goto L350
L353:
	;
	goto L322
L354:
	;
	v822 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))) = uint8(v822)
	goto L356
L355:
	;
	goto L356
L356:
	;
	if l1 != 0 {
		goto L357
	} else {
		goto L358
	}
L357:
	;
	v824 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))) = uint8(v824)
	goto L359
L358:
	;
	goto L359
L359:
	;
	v826 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
	v828 = v826
	goto L263
L360:
	;
	if l0 != 0 {
		goto L361
	} else {
		goto L362
	}
L361:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v833 == int32(0) {
		goto L365
	} else {
		goto L366
	}
L362:
	;
	goto L363
L363:
	;
	if l1 != 0 {
		goto L383
	} else {
		goto L384
	}
L364:
	;
	base.MemoryFill(m, v875, int32(0), int32(336))
	goto L363
L365:
	;
	v837 = F_wolfSSL_Malloc(m, int32(336))
	mBase = m.M
	v838 = m.ExcPending
	if v838 != 0 {
		goto L9
	} else {
		goto L368
	}
L366:
	;
	goto L367
L367:
	;
	if v833 != 0 {
		goto L371
	} else {
		goto L372
	}
L368:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v837
	if v837 != 0 {
		v875 = v837
		goto L364
	} else {
		goto L369
	}
L369:
	;
	return int32(-125)
L370:
	;
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v875 = v874
	goto L364
L371:
	;
	v844 = base.AtomicFence(m)
	v846 = v833 & int32(3)
	if v846 == int32(0) {
		goto L375
	} else {
		goto L376
	}
L372:
	;
	goto L373
L373:
	;
	goto L370
L374:
	;
	v870 = base.AtomicFence(m)
	goto L373
L375:
	;
	base.MemoryFill(m, v833, int32(0), int32(336))
	goto L374
L376:
	;
	goto L377
L377:
	;
	v853 = int32(4) - v846
	if v853 != 0 {
		goto L378
	} else {
		goto L379
	}
L378:
	;
	base.MemoryFill(m, v833, int32(0), v853)
	goto L380
L379:
	;
	goto L380
L380:
	;
	v856 = v833 + v853
	v857 = int32(0)
	base.MemoryFill(m, v856, v857, int32(332))
	if v846 == v857 {
		goto L374
	} else {
		goto L381
	}
L381:
	;
	if v846 == int32(0) {
		goto L374
	} else {
		goto L382
	}
L382:
	;
	base.MemoryFill(m, v856+int32(332), int32(0), v846)
	goto L374
L383:
	;
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v880 == int32(0) {
		goto L387
	} else {
		goto L388
	}
L384:
	;
	goto L385
L385:
	;
	if l0 == int32(0) {
		goto L405
	} else {
		goto L406
	}
L386:
	;
	base.MemoryFill(m, v922, int32(0), int32(336))
	goto L385
L387:
	;
	v884 = F_wolfSSL_Malloc(m, int32(336))
	mBase = m.M
	v885 = m.ExcPending
	if v885 != 0 {
		goto L9
	} else {
		goto L390
	}
L388:
	;
	goto L389
L389:
	;
	if v880 != 0 {
		goto L393
	} else {
		goto L394
	}
L390:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v884
	if v884 != 0 {
		v922 = v884
		goto L386
	} else {
		goto L391
	}
L391:
	;
	return int32(-125)
L392:
	;
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v922 = v921
	goto L386
L393:
	;
	v891 = base.AtomicFence(m)
	v893 = v880 & int32(3)
	if v893 == int32(0) {
		goto L397
	} else {
		goto L398
	}
L394:
	;
	goto L395
L395:
	;
	goto L392
L396:
	;
	v917 = base.AtomicFence(m)
	goto L395
L397:
	;
	base.MemoryFill(m, v880, int32(0), int32(336))
	goto L396
L398:
	;
	goto L399
L399:
	;
	v900 = int32(4) - v893
	if v900 != 0 {
		goto L400
	} else {
		goto L401
	}
L400:
	;
	base.MemoryFill(m, v880, int32(0), v900)
	goto L402
L401:
	;
	goto L402
L402:
	;
	v903 = v880 + v900
	v904 = int32(0)
	base.MemoryFill(m, v903, v904, int32(332))
	if v893 == v904 {
		goto L396
	} else {
		goto L403
	}
L403:
	;
	if v893 == int32(0) {
		goto L396
	} else {
		goto L404
	}
L404:
	;
	base.MemoryFill(m, v903+int32(332), int32(0), v893)
	goto L396
L405:
	;
	if l1 == int32(0) {
		goto L412
	} else {
		goto L413
	}
L406:
	;
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v929 == int32(0) {
		goto L408
	} else {
		goto L409
	}
L407:
	;
	if v938 == int32(0) {
		goto L405
	} else {
		goto L411
	}
L408:
	;
	v938 = int32(-173)
	goto L407
L409:
	;
	goto L410
L410:
	;
	v933 = int32(0)
	base.MemoryFill(m, v929, v933, int32(332))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929)), 332, 4))) = l5
	v938 = v933
	goto L407
L411:
	;
	return int32(-182)
L412:
	;
	if l4 == int32(1) {
		goto L421
	} else {
		goto L422
	}
L413:
	;
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v945 == int32(0) {
		goto L415
	} else {
		goto L416
	}
L414:
	;
	if v954 == int32(0) {
		goto L412
	} else {
		goto L418
	}
L415:
	;
	v954 = int32(-173)
	goto L414
L416:
	;
	goto L417
L417:
	;
	v949 = int32(0)
	base.MemoryFill(m, v945, v949, int32(332))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 332, 4))) = l5
	v954 = v949
	goto L414
L418:
	;
	return int32(-182)
L419:
	;
	if l0 != 0 {
		goto L476
	} else {
		goto L477
	}
L420:
	;
	v1213 = v1212 + l2
	v1214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 252, 4))) = v1214
	v1216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 8))) = v1216
	goto L419
L421:
	;
	if l0 == int32(0) {
		goto L424
	} else {
		goto L425
	}
L422:
	;
	goto L423
L423:
	;
	if l0 == int32(0) {
		goto L450
	} else {
		goto L451
	}
L424:
	;
	if l1 == int32(0) {
		goto L419
	} else {
		goto L439
	}
L425:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v965 = l2 + int32(128)
	v966 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v970, v970__h = 0x0, 0x0
	v971 = m.G0
	v972 = int32(16)
	v973 = v971 - v972
	m.G0 = v973
	v975 = int32(-173)
	v977 = v966 - v972
	if base.Ui32(v972) < base.Ui32(v977) {
		v1013 = v975
		goto L427
	} else {
		goto L428
	}
L426:
	;
	if v1013 != 0 {
		v1236 = v1013
		goto L1
	} else {
		goto L435
	}
L427:
	;
	m.G0 = v973 + int32(16)
	goto L426
L428:
	;
	if int32(1)<<(uint(v977)%32)&int32(65793) == int32(0) {
		v1013 = v975
		goto L427
	} else {
		goto L429
	}
L429:
	;
	if v963 == int32(0) {
		v1013 = v975
		goto L427
	} else {
		goto L430
	}
L430:
	;
	if v965 == int32(0) {
		v1013 = v975
		goto L427
	} else {
		goto L431
	}
L431:
	;
	v990 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 324, 4))) = v990
	v992, v992__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v963, int32(308), v992, v992__h)
	base.Simd_p_v128_store(m, v973, v990, v970, v970__h)
	v998 = F_wc_AesSetKeyLocal(m, v963, v965, v966, v973, v990)
	mBase = m.M
	if v998 != 0 {
		v1013 = v998
		goto L427
	} else {
		goto L432
	}
L432:
	;
	v999 = int32(-226)
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 240, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v1000) {
		v1013 = v999
		goto L427
	} else {
		goto L433
	}
L433:
	;
	v1004 = int32(base.Ui32(v1000) >> (uint(int32(1)) % 32))
	if v1004 == int32(0) {
		v1013 = v999
		goto L427
	} else {
		goto L434
	}
L434:
	;
	F_AesEncrypt_C(m, v963, v973, v963+int32(292), v1004, int32(18995896))
	mBase = m.M
	v1013 = int32(0)
	goto L427
L435:
	;
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4))) = v1017
	v1019 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 232, 8))) = v1019
	if l8 != 0 {
		goto L424
	} else {
		goto L436
	}
L436:
	;
	v1021 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1026 = F_wc_AesGcmSetIV(m, v1021, int32(12), l2+int32(192), int32(4), l7)
	mBase = m.M
	v1027 = m.ExcPending
	if v1027 != 0 {
		goto L9
	} else {
		goto L437
	}
L437:
	;
	if v1026 != 0 {
		v1236 = v1026
		goto L1
	} else {
		goto L438
	}
L438:
	;
	goto L424
L439:
	;
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1033 = l2 + int32(160)
	v1034 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v1038, v1038__h = 0x0, 0x0
	v1039 = m.G0
	v1040 = int32(16)
	v1041 = v1039 - v1040
	m.G0 = v1041
	v1043 = int32(-173)
	v1045 = v1034 - v1040
	if base.Ui32(v1040) < base.Ui32(v1045) {
		v1081 = v1043
		goto L441
	} else {
		goto L442
	}
L440:
	;
	if v1081 != 0 {
		v1236 = v1081
		goto L1
	} else {
		goto L449
	}
L441:
	;
	m.G0 = v1041 + int32(16)
	goto L440
L442:
	;
	if int32(1)<<(uint(v1045)%32)&int32(65793) == int32(0) {
		v1081 = v1043
		goto L441
	} else {
		goto L443
	}
L443:
	;
	if v1031 == int32(0) {
		v1081 = v1043
		goto L441
	} else {
		goto L444
	}
L444:
	;
	if v1033 == int32(0) {
		v1081 = v1043
		goto L441
	} else {
		goto L445
	}
L445:
	;
	v1058 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1031)), 324, 4))) = v1058
	v1060, v1060__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1031, int32(308), v1060, v1060__h)
	base.Simd_p_v128_store(m, v1041, v1058, v1038, v1038__h)
	v1066 = F_wc_AesSetKeyLocal(m, v1031, v1033, v1034, v1041, v1058)
	mBase = m.M
	if v1066 != 0 {
		v1081 = v1066
		goto L441
	} else {
		goto L446
	}
L446:
	;
	v1067 = int32(-226)
	v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1031)), 240, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v1068) {
		v1081 = v1067
		goto L441
	} else {
		goto L447
	}
L447:
	;
	v1072 = int32(base.Ui32(v1068) >> (uint(int32(1)) % 32))
	if v1072 == int32(0) {
		v1081 = v1067
		goto L441
	} else {
		goto L448
	}
L448:
	;
	F_AesEncrypt_C(m, v1031, v1041, v1031+int32(292), v1072, int32(18995896))
	mBase = m.M
	v1081 = int32(0)
	goto L441
L449:
	;
	v1212 = int32(208)
	goto L420
L450:
	;
	if l1 == int32(0) {
		goto L419
	} else {
		goto L465
	}
L451:
	;
	v1088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1090 = l2 + int32(160)
	v1091 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v1095, v1095__h = 0x0, 0x0
	v1096 = m.G0
	v1097 = int32(16)
	v1098 = v1096 - v1097
	m.G0 = v1098
	v1100 = int32(-173)
	v1102 = v1091 - v1097
	if base.Ui32(v1097) < base.Ui32(v1102) {
		v1138 = v1100
		goto L453
	} else {
		goto L454
	}
L452:
	;
	if v1138 != 0 {
		v1236 = v1138
		goto L1
	} else {
		goto L461
	}
L453:
	;
	m.G0 = v1098 + int32(16)
	goto L452
L454:
	;
	if int32(1)<<(uint(v1102)%32)&int32(65793) == int32(0) {
		v1138 = v1100
		goto L453
	} else {
		goto L455
	}
L455:
	;
	if v1088 == int32(0) {
		v1138 = v1100
		goto L453
	} else {
		goto L456
	}
L456:
	;
	if v1090 == int32(0) {
		v1138 = v1100
		goto L453
	} else {
		goto L457
	}
L457:
	;
	v1115 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 324, 4))) = v1115
	v1117, v1117__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1088, int32(308), v1117, v1117__h)
	base.Simd_p_v128_store(m, v1098, v1115, v1095, v1095__h)
	v1123 = F_wc_AesSetKeyLocal(m, v1088, v1090, v1091, v1098, v1115)
	mBase = m.M
	if v1123 != 0 {
		v1138 = v1123
		goto L453
	} else {
		goto L458
	}
L458:
	;
	v1124 = int32(-226)
	v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 240, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v1125) {
		v1138 = v1124
		goto L453
	} else {
		goto L459
	}
L459:
	;
	v1129 = int32(base.Ui32(v1125) >> (uint(int32(1)) % 32))
	if v1129 == int32(0) {
		v1138 = v1124
		goto L453
	} else {
		goto L460
	}
L460:
	;
	F_AesEncrypt_C(m, v1088, v1098, v1088+int32(292), v1129, int32(18995896))
	mBase = m.M
	v1138 = int32(0)
	goto L453
L461:
	;
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4))) = v1142
	v1144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 208, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 232, 8))) = v1144
	if l8 != 0 {
		goto L450
	} else {
		goto L462
	}
L462:
	;
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1151 = F_wc_AesGcmSetIV(m, v1146, int32(12), l2+int32(208), int32(4), l7)
	mBase = m.M
	v1152 = m.ExcPending
	if v1152 != 0 {
		goto L9
	} else {
		goto L463
	}
L463:
	;
	if v1151 != 0 {
		v1236 = v1151
		goto L1
	} else {
		goto L464
	}
L464:
	;
	goto L450
L465:
	;
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1158 = l2 + int32(128)
	v1159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v1163, v1163__h = 0x0, 0x0
	v1164 = m.G0
	v1165 = int32(16)
	v1166 = v1164 - v1165
	m.G0 = v1166
	v1168 = int32(-173)
	v1170 = v1159 - v1165
	if base.Ui32(v1165) < base.Ui32(v1170) {
		v1206 = v1168
		goto L467
	} else {
		goto L468
	}
L466:
	;
	if v1206 != 0 {
		v1236 = v1206
		goto L1
	} else {
		goto L475
	}
L467:
	;
	m.G0 = v1166 + int32(16)
	goto L466
L468:
	;
	if int32(1)<<(uint(v1170)%32)&int32(65793) == int32(0) {
		v1206 = v1168
		goto L467
	} else {
		goto L469
	}
L469:
	;
	if v1156 == int32(0) {
		v1206 = v1168
		goto L467
	} else {
		goto L470
	}
L470:
	;
	if v1158 == int32(0) {
		v1206 = v1168
		goto L467
	} else {
		goto L471
	}
L471:
	;
	v1183 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1156)), 324, 4))) = v1183
	v1185, v1185__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1156, int32(308), v1185, v1185__h)
	base.Simd_p_v128_store(m, v1166, v1183, v1163, v1163__h)
	v1191 = F_wc_AesSetKeyLocal(m, v1156, v1158, v1159, v1166, v1183)
	mBase = m.M
	if v1191 != 0 {
		v1206 = v1191
		goto L467
	} else {
		goto L472
	}
L472:
	;
	v1192 = int32(-226)
	v1193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1156)), 240, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v1193) {
		v1206 = v1192
		goto L467
	} else {
		goto L473
	}
L473:
	;
	v1197 = int32(base.Ui32(v1193) >> (uint(int32(1)) % 32))
	if v1197 == int32(0) {
		v1206 = v1192
		goto L467
	} else {
		goto L474
	}
L474:
	;
	F_AesEncrypt_C(m, v1156, v1166, v1156+int32(292), v1197, int32(18995896))
	mBase = m.M
	v1206 = int32(0)
	goto L467
L475:
	;
	v1212 = int32(192)
	goto L420
L476:
	;
	v1220 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))) = uint8(v1220)
	goto L478
L477:
	;
	goto L478
L478:
	;
	if l1 == int32(0) {
		goto L260
	} else {
		goto L479
	}
L479:
	;
	v1224 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))) = uint8(v1224)
	goto L260
L480:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 264, 8))) = int64(0)
	goto L482
L481:
	;
	goto L482
L482:
	;
	v1230 = int32(0)
	if l1 == v1230 {
		v1236 = v1230
		goto L1
	} else {
		goto L483
	}
L483:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 256, 8))) = int64(0)
	v1236 = v1230
	goto L1
}
func F_keys_free_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	v5 = m.G0
	v7 = v5 - int32(1216)
	m.G0 = v7
	switch l1 {
	case 0:
		goto L4
	case 1:
		goto L3
	case 2:
		goto L2
	default:
		goto L1
	}
L1:
	;
	m.G0 = v7 + int32(1216)
	return int32(0)
L2:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 644, 1))))
	if v197 == int32(0) {
		goto L1
	} else {
		goto L59
	}
L3:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 420, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v104 = v100 + v101*int32(68)
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 6, 1))))
	if v109&int32(40) == int32(0) {
		goto L32
	} else {
		goto L33
	}
L4:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 644, 1))))
	if v11 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 792, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v18 = v14 + v15*int32(36)
	v21 = F___pthread_rwlock_trywrlock(m, v18)
	mBase = m.M
	if v21 != int32(10) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 420, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v93 = v89 + v90*int32(68)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 24, 4))) = v94 + int32(1)
	goto L1
L7:
	;
	goto L6
L8:
	;
	v26 = int32(-100)
	goto L9
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v28 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v41 = F___pthread_rwlock_trywrlock(m, v18)
	mBase = m.M
	if v41 != int32(10) {
		goto L7
	} else {
		goto L17
	}
L11:
	;
	goto L10
L12:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v31 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v32 = base.AtomicFence(m)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v33 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v36 != 0 {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v37 = base.AtomicFence(m)
	v39 = v26 + int32(2)
	if v39 != 0 {
		v26 = v39
		goto L9
	} else {
		goto L16
	}
L16:
	;
	goto L11
L17:
	;
	goto L18
L18:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v47 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L7
L20:
	;
	v81 = F___pthread_rwlock_trywrlock(m, v18)
	mBase = m.M
	if v81 == int32(10) {
		goto L18
	} else {
		goto L30
	}
L21:
	;
	goto L22
L22:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v57 = base.AtomicRmwCmpxchg32(m, v18, int32(4), v53, v53+int32(1))
	if v53 != v57 {
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v60 = v47 | int32(-2147483648)
	v62 = base.AtomicRmwCmpxchg32(m, v18, int32(0), v47, v60)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v64 = F___timedwait(m, v18, v60)
	mBase = m.M
	goto L25
L24:
	;
	goto L23
L25:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v72 = base.AtomicRmwCmpxchg32(m, v18, int32(4), v68, v68-int32(1))
	if v68 != v72 {
		goto L25
	} else {
		goto L27
	}
L26:
	;
	if v64 == int32(0) {
		goto L20
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	if v64 != int32(27) {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	goto L20
L30:
	;
	goto L19
L31:
	;
	if v184 != 0 {
		goto L54
	} else {
		goto L55
	}
L32:
	;
	v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 14, 2))))
	v184 = v114
	goto L31
L33:
	;
	goto L34
L34:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 32, 4)))
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 20, 1))))
	if v116 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 2))))
	v184 = v175 + (v172 - l0)
	goto L31
L36:
	;
	v171 = v115
	v172 = l0
	goto L35
L37:
	;
	goto L38
L38:
	;
	v121 = v115
	v122 = l0
	goto L39
L39:
	;
	v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(14))), 0, 2))))
	if v127&int32(16) == int32(0) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v171 = v165
	v172 = v163
	goto L35
L41:
	;
	v165 = v121 + int32(24)
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(44))), 0, 1))))
	if v168 != 0 {
		v121 = v165
		v122 = v163
		goto L39
	} else {
		goto L53
	}
L42:
	;
	if v127&int32(41) != 0 {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	v137 = v122
	goto L42
L44:
	;
	goto L45
L45:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	v134 = v122 + int32(1)
	if v132 == int32(0) {
		v163 = v134
		goto L41
	} else {
		goto L46
	}
L46:
	;
	v137 = v134
	goto L42
L47:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	if v141 != int32(255) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(16))), 0, 2))))
	v163 = v137 + v157
	goto L41
L50:
	;
	v151 = v141
	v152 = int32(1)
	goto L52
L51:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 2, 1))))
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1, 1))))
	v151 = v145 | v146<<(uint(int32(8))%32)
	v152 = int32(3)
	goto L52
L52:
	;
	v163 = v137 + v152 + v151
	goto L41
L53:
	;
	goto L40
L54:
	;
	base.MemoryCopy(m, v7, l0, v184)
	goto L56
L55:
	;
	goto L56
L56:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 576, 4)))
	v191 = F__mi_ck_write_btree(m, v186, v187, v7, v184-v189)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	return int32(0)
L58:
	;
	goto L1
L59:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 792, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v204 = v200 + v201*int32(36)
	goto L61
L60:
	;
	goto L1
L61:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	v216 = int32(1)
	v220 = v215 & int32(2147483647)
	if v220 != v216 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v227 != 0 {
		goto L70
	} else {
		goto L71
	}
L63:
	;
	v223 = v215 - v216
	goto L65
L64:
	;
	v223 = int32(0)
	goto L65
L65:
	;
	if v220 != int32(2147483647) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v227 = v223
	goto L68
L67:
	;
	v227 = int32(0)
	goto L68
L68:
	;
	v229 = base.AtomicRmwCmpxchg32(m, v204, int32(0), v215, v227)
	if v229 != v215 {
		goto L61
	} else {
		goto L69
	}
L69:
	;
	goto L62
L70:
	;
	goto L60
L71:
	;
	v231 = int32(0)
	if base.B2i32(v214 == v231)&base.B2i32(v231 <= v215) != 0 {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	F___wasilibc_futex_wake_wasix(m, v204, v220)
	mBase = m.M
	goto L70
}
