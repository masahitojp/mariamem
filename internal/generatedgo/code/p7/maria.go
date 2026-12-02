package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_maria_chk_key(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int64
	_ = v4
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v59 int64
	_ = v59
	var v66 int64
	_ = v66
	var v75 int64
	_ = v75
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int64
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int64
	_ = v184
	var v185 int64
	_ = v185
	var v188 int64
	_ = v188
	var v190 int64
	_ = v190
	var v192 int64
	_ = v192
	var v195 int64
	_ = v195
	var v197 int64
	_ = v197
	var v199 int64
	_ = v199
	var v201 int64
	_ = v201
	var v222 int64
	_ = v222
	var v226 int64
	_ = v226
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int64
	_ = v284
	var v285 int64
	_ = v285
	var v286 int64
	_ = v286
	var v290 int64
	_ = v290
	var v291 int64
	_ = v291
	var v293 int64
	_ = v293
	var v294 int64
	_ = v294
	var v303 int64
	_ = v303
	var v306 int64
	_ = v306
	var v307 int64
	_ = v307
	var v331 int64
	_ = v331
	var v332 int64
	_ = v332
	var v336 int64
	_ = v336
	var v340 int64
	_ = v340
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v397 int32
	_ = v397
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v434 int64
	_ = v434
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int64
	_ = v448
	var v451 int64
	_ = v451
	var v452 int64
	_ = v452
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v465 int64
	_ = v465
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v481 int64
	_ = v481
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v511 int64
	_ = v511
	var v514 int64
	_ = v514
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int64
	_ = v536
	var v537 int32
	_ = v537
	var v539 int64
	_ = v539
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int64
	_ = v545
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v574 int64
	_ = v574
	var v577 int64
	_ = v577
	var v579, v579__h uint64
	_, _ = v579, v579__h
	var v582 int64
	_ = v582
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v600 int32
	_ = v600
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v611 int64
	_ = v611
	var v612 int64
	_ = v612
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v618 int64
	_ = v618
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v690 int64
	_ = v690
	var v691 int64
	_ = v691
	var v692 int64
	_ = v692
	var v693 int64
	_ = v693
	var v694 int64
	_ = v694
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v707 int64
	_ = v707
	var v710 int64
	_ = v710
	var v714 float32
	_ = v714
	var v715 float32
	_ = v715
	var v718 float32
	_ = v718
	var v720 float64
	_ = v720
	var v721 float64
	_ = v721
	var v724 float64
	_ = v724
	var v726 int64
	_ = v726
	var v727 int64
	_ = v727
	var v728 int64
	_ = v728
	var v729 int64
	_ = v729
	var v730 int64
	_ = v730
	var v733 int64
	_ = v733
	var v734 int64
	_ = v734
	var v738 int64
	_ = v738
	var v739 int64
	_ = v739
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v762 int64
	_ = v762
	var v765 int64
	_ = v765
	var v766 int64
	_ = v766
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v788 int32
	_ = v788
	var v792 int32
	_ = v792
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v802 int32
	_ = v802
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v816 int32
	_ = v816
	var v821 int32
	_ = v821
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v859 int32
	_ = v859
	var v881 int64
	_ = v881
	var v884 int64
	_ = v884
	var v887 int64
	_ = v887
	var v888 int64
	_ = v888
	var v889 int32
	_ = v889
	var v898 int64
	_ = v898
	var v899 int32
	_ = v899
	var v904 float64
	_ = v904
	var v905 float64
	_ = v905
	var v911 float64
	_ = v911
	var v922 int32
	_ = v922
	var v923 int64
	_ = v923
	var v924 int64
	_ = v924
	var v930 int64
	_ = v930
	var v951 int32
	_ = v951
	var v952 int64
	_ = v952
	var v955 int64
	_ = v955
	var v956 int64
	_ = v956
	var v963 int32
	_ = v963
	var v968 int32
	_ = v968
	var v971 int64
	_ = v971
	var v972 int32
	_ = v972
	var v982 int64
	_ = v982
	var v983 int32
	_ = v983
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v1010 float64
	_ = v1010
	var v1012 int64
	_ = v1012
	var v1015 int64
	_ = v1015
	var v1016 int64
	_ = v1016
	var v1018 int64
	_ = v1018
	var v1021 float64
	_ = v1021
	var v1027 float64
	_ = v1027
	var v1030 float64
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1040 float64
	_ = v1040
	var v1046 int64
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1074 float64
	_ = v1074
	var v1076 int64
	_ = v1076
	var v1077 int64
	_ = v1077
	var v1079 int64
	_ = v1079
	var v1087 float64
	_ = v1087
	var v1090 float64
	_ = v1090
	var v1092 int32
	_ = v1092
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1113 int32
	_ = v1113
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1119 int32
	_ = v1119
	var v1120 int64
	_ = v1120
	var v1123 int64
	_ = v1123
	var v1124 int64
	_ = v1124
	var v1133 int32
	_ = v1133
	var v1138 int64
	_ = v1138
	var v1139 int64
	_ = v1139
	var v1156 int32
	_ = v1156
	var v1157 float64
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1162 int32
	_ = v1162
	var v1163 int64
	_ = v1163
	var v1174 float64
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1181 int32
	_ = v1181
	var v1184 float64
	_ = v1184
	var v1198 int32
	_ = v1198
	var v1199 int64
	_ = v1199
	var v1203 int32
	_ = v1203
	var v1205 int64
	_ = v1205
	var v1206 int64
	_ = v1206
	var v1208 int64
	_ = v1208
	var v1209 int64
	_ = v1209
	var v1211 int64
	_ = v1211
	var v1217 int64
	_ = v1217
	var v1222 int32
	_ = v1222
	var v1227 int32
	_ = v1227
	var v1232 int64
	_ = v1232
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1269 int32
	_ = v1269
	var v1301 int32
	_ = v1301
	var v1305 int32
	_ = v1305
	var v1309 int32
	_ = v1309
	var v1324 int32
	_ = v1324
	v3 = int32(0)
	v4 = int64(0)
	v32 = m.G0
	v34 = v32 - int32(368)
	m.G0 = v34
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
	if v37&int32(64) == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F_puts(m, int32(8565330))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 8))) = v47
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 264, 8)))
	if v49 == int64(-1) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L3
L6:
	;
	m.G0 = v34 + int32(368)
	return v1324
L7:
	;
	v1301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v1301&int32(16) != 0 {
		goto L247
	} else {
		goto L248
	}
L8:
	;
	v1261 = v34 + int32(240)
	v1263 = F_longlong10_to_str(m, v1232, v1261, int32(-10))
	mBase = m.M
	goto L245
L9:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
	if v273&int32(64) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L10:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 56, 8)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1464, 4)))
	v55 = base.I64_extend_i32_u(v54)
	if base.Ui64(v55) <= base.Ui64(v53) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	F_putchar(m)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L4
	} else {
		goto L56
	}
L12:
	;
	v59 = base.I64_div_u_s(v53, v55)
	v66 = v49
	v75 = v59
	goto L15
L13:
	;
	goto L14
L14:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v237&int32(16) != 0 {
		v1232 = v49
		goto L8
	} else {
		goto L55
	}
L15:
	;
	v94 = F__ma_killed_ptr(m, l0)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L4
	} else {
		goto L17
	}
L16:
	;
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v230&int32(16) != 0 {
		goto L50
	} else {
		goto L51
	}
L17:
	;
	if v94 != 0 {
		goto L7
	} else {
		goto L18
	}
L18:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v96&int32(16) != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v100 = v34 + int32(240)
	v102 = F_longlong10_to_str(m, v66, v100, int32(-10))
	mBase = m.M
	goto L22
L20:
	;
	goto L21
L21:
	;
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 56, 8)))
	if base.Ui64(v109) < base.Ui64(v66+v55) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 224, 4))) = v100
	F_printf(m, int32(8503333), v34+int32(224))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v113 = v34 + int32(240)
	v115 = F_longlong10_to_str(m, v66, v113, int32(-10))
	mBase = m.M
	goto L27
L25:
	;
	goto L26
L26:
	;
	if v66&base.I64_extend_i32_u(v54-int32(1)) != int64(0) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 56, 8)))
	v118 = v34 + int32(320)
	v120 = F_longlong10_to_str(m, v116, v118, int32(-10))
	mBase = m.M
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 168, 4))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 164, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 160, 4))) = v113
	F__ma_check_print_error(m, l0, int32(8514583), v34+int32(160))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L4
	} else {
		goto L29
	}
L29:
	;
	goto L7
L30:
	;
	v133 = v34 + int32(240)
	v135 = F_longlong10_to_str(m, v66, v133, int32(-10))
	mBase = m.M
	goto L33
L31:
	;
	goto L32
L32:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1196, 4)))
	v144 = base.I64_div_u_s(v66, v55)
	v145 = int32(3)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 596, 4)))
	v148 = int32(0)
	v150 = F_pagecache_read(m, v143, v52+int32(1388), v144, v145, v146, v145, v148, v148)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L4
	} else {
		goto L35
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 212, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 208, 4))) = v133
	F__ma_check_print_error(m, l0, int32(8431614), v34+int32(208))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L4
	} else {
		goto L34
	}
L34:
	;
	goto L7
L35:
	;
	if v150 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v155 = v34 + int32(240)
	v157 = F_longlong10_to_str(m, v66, v155, int32(-10))
	mBase = m.M
	goto L39
L37:
	;
	goto L38
L38:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 1380, 4)))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v165-int32(4))), 0, 1))))
	if v169 != int32(255) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 176, 4))) = v155
	F__ma_check_print_error(m, l0, int32(8514548), v34+int32(176))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L4
	} else {
		goto L40
	}
L40:
	;
	goto L7
L41:
	;
	v173 = v34 + int32(240)
	v175 = F_longlong10_to_str(m, v66, v173, int32(-10))
	mBase = m.M
	goto L44
L42:
	;
	goto L43
L43:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1380, 4)))
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v182)), 0, 8)))
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 8))) = v185 + v55
	v188 = int64(56)
	v190 = int64(65280)
	v192 = int64(40)
	v195 = int64(16711680)
	v197 = int64(24)
	v199 = int64(4278190080)
	v201 = int64(8)
	v222 = v184<<(uint(v188)%64) | v184&v190<<(uint(v192)%64) | (v184&v195<<(uint(v197)%64) | v184&v199<<(uint(v201)%64)) | (int64(base.Ui64(v184)>>(uint(v201)%64))&v199 | int64(base.Ui64(v184)>>(uint(v197)%64))&v195 | (int64(base.Ui64(v184)>>(uint(v192)%64))&v190 | int64(base.Ui64(v184)>>(uint(v188)%64))))
	if v184 != int64(-1) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 192, 4))) = v173
	F__ma_check_print_error(m, l0, int32(8687991), v34+int32(192))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L4
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v226 = v75 - int64(1)
	if v226 != int64(0) {
		v66 = v222
		v75 = v226
		goto L15
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	goto L16
L49:
	;
	goto L48
L50:
	;
	if v184 == int64(-1) {
		goto L11
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	if v184 != int64(-1) {
		goto L7
	} else {
		goto L54
	}
L53:
	;
	v1232 = v222
	goto L8
L54:
	;
	goto L9
L55:
	;
	goto L7
L56:
	;
	goto L9
L57:
	;
	F_puts(m, int32(8657550))
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L4
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1480, 4)))
	if v281 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L59
L61:
	;
	v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 8)))
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 8)))
	v286 = v284 + v285
	if v286 == int64(0) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	v397 = v3
	goto L63
L63:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 892, 4)))
	if v410 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L64:
	;
	v375 = int32(0)
	goto L66
L65:
	;
	v290 = int64(1)
	v291 = v286 - v290
	v293 = v291 & v290
	v294 = int64(0)
	v303 = int64(base.Ui64(v286) >> (uint(v293) % 64))
	v306 = int64(base.Ui64(v291) >> (uint(base.I64_extend_i32_u(base.B2i32(v293 == v294))) % 64))
	v307 = v294
	goto L67
L66:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 840, 4)))
	v397 = v375 * v376
	goto L63
L67:
	;
	v331 = int64(0)
	v332 = int64(1)
	v336 = (v331-v303&v332)&v306 + v307
	v340 = int64(base.Ui64(v303) >> (uint(v332) % 64))
	if v340 != v331 {
		v303 = v340
		v306 = v306 << (uint(v332) % 64)
		v307 = v336
		goto L67
	} else {
		goto L69
	}
L68:
	;
	v375 = base.I32_wrap_i64(v336)
	goto L66
L69:
	;
	goto L68
L70:
	;
	v1175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2809, 1))))
	if v1175&int32(32) == int32(0) {
		goto L225
	} else {
		goto L226
	}
L71:
	;
	v1156 = v3
	v1157 = float64(0)
	v1159 = v3
	v1160 = v3
	v1162 = v397
	v1163 = v4
	v1174 = float64(0)
	goto L70
L72:
	;
	goto L73
L73:
	;
	v415 = l0 + int32(616)
	v419 = l0 + int32(56)
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8963616, 0, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1120, 4)))
	v427 = l0 + int32(35528)
	v432 = v424
	v434 = int64(0)
	v441 = v3
	v444 = v3
	v445 = v3
	v446 = v427
	v447 = v397
	v448 = v4
	v451 = v4
	v452 = v4
	goto L74
L74:
	;
	v459 = base.I32_wrap_i64(v434)
	v462 = l0 + int32(752) + v459<<(uint(int32(2))%32)
	v463 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = v463
	v465 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 288, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v465)>>(uint(v434)%64)))&int32(1) == v463 {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	v1156 = v1113
	v1157 = base.F64_convert_i64_u(v1123)
	v1159 = v1116
	v1160 = v1117
	v1162 = v1119
	v1163 = v1120
	v1174 = base.F64_convert_i64_u(v1124)
	goto L70
L76:
	;
	v1133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 40, 2))))
	v1138 = v434 + int64(1)
	v1139 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 892, 4))))
	if base.Ui64(v1138) < base.Ui64(v1139) {
		v432 = v432 + int32(116)
		v434 = v1138
		v441 = v1113
		v444 = v1116
		v445 = v1117
		v446 = v446 + v1133<<(uint(int32(3))%32)
		v447 = v1119
		v448 = v1120
		v451 = v1123
		v452 = v1124
		goto L74
	} else {
		goto L224
	}
L77:
	;
	v472 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 40, 2))))
	v474 = v472 << (uint(int32(3)) % 32)
	if v474 == int32(0) {
		v1113 = v441
		v1116 = v444
		v1117 = v445
		v1119 = v447
		v1120 = v448
		v1123 = v451
		v1124 = v452
		goto L76
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v481 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 892, 4))))
	F__ma_report_progress(m, l0, v434, v481)
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L4
	} else {
		goto L81
	}
L80:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
	base.MemoryCopy(m, v446, v477+(v446-v427), v474)
	v1113 = v441
	v1116 = v444
	v1117 = v445
	v1119 = v447
	v1120 = v448
	v1123 = v451
	v1124 = v452
	goto L76
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v409
	v485 = int32(0)
	base.MemoryFill(m, v419, v485, int32(528))
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
	if v488&int32(64) == v485 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 128, 4))) = v459 + int32(1)
	F_printf(m, int32(8937932), v34+int32(128))
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L4
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v501 = int32(1)
	v502 = v445 + v501
	v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 44, 1))))
	v506 = v444 + base.B2i32(base.Ui32(v501) < base.Ui32(v503))
	v508 = v459 << (uint(int32(3)) % 32)
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 260, 4)))
	v511 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508+v509)), 0, 8)))
	if v511 == int64(-1) {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	goto L84
L86:
	;
	v963 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v963&int32(2) == int32(0) {
		v1113 = v441
		v1116 = v506
		v1117 = v502
		v1119 = v951
		v1120 = v952
		v1123 = v955
		v1124 = v956
		goto L76
	} else {
		goto L201
	}
L87:
	;
	v514 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 8)))
	if v514 == int64(0) {
		v951 = v447
		v952 = v448
		v955 = v451
		v956 = v452
		goto L86
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 596, 4)))
	v531 = F__ma_fetch_keypage(m, v34+int32(240), l1, v432, v511, int32(0), v530)
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L4
	} else {
		goto L93
	}
L90:
	;
	if v503 == int32(4) {
		v951 = v447
		v952 = v448
		v955 = v451
		v956 = v452
		goto L86
	} else {
		goto L91
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = v459 + int32(1)
	F__ma_check_print_error(m, l0, int32(8407828), v34+int32(16))
	mBase = m.M
	v526 = m.ExcPending
	if v526 != 0 {
		goto L4
	} else {
		goto L92
	}
L92:
	;
	v951 = v447
	v952 = v448
	v955 = v451
	v956 = v452
	goto L86
L93:
	;
	if v531 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v536 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533+int32(1464))), 0, 4))))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 260, 4)))
	v539 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537+v508)), 0, 8)))
	v540 = m.G1
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540+int32(368))), 0, 4)))
	goto L97
L95:
	;
	goto L96
L96:
	;
	v574 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 46, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100828, 4))) = int32(0)
	v577 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 8))) = v577
	v579, v579__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v415, int32(8), v579, v579__h)
	v582 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 8))) = v574 + v582
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 344, 8))) = v577
	v592 = F_chk_index_2(m, l0, l1, v432, v34+int32(240), v34+int32(344), v462, int32(1))
	mBase = m.M
	v593 = m.ExcPending
	if v593 != 0 {
		goto L4
	} else {
		goto L107
	}
L97:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4)))
	v545 = base.I64_div_u_s(v539, v536)
	v547 = v34 + int32(357)
	v549 = F_longlong10_to_str(m, v545, v547, int32(-10))
	mBase = m.M
	goto L98
L98:
	;
	if v544 == int32(126) {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v570 = int32(-1)
	v571 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2809, 1))))
	if v571&int32(32) != 0 {
		v1113 = v570
		v1116 = v506
		v1117 = v502
		v1119 = v447
		v1120 = v448
		v1123 = v451
		v1124 = v452
		goto L76
	} else {
		goto L106
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 96, 4))) = v547
	F__ma_check_print_error(m, l0, int32(8515598), v34+int32(96))
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L4
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v558 = m.G1
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558+int32(368))), 0, 4)))
	goto L104
L103:
	;
	goto L99
L104:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 116, 4))) = v562
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 112, 4))) = v547
	F__ma_check_print_error(m, l0, int32(8697262), v34+int32(112))
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L4
	} else {
		goto L105
	}
L105:
	;
	goto L99
L106:
	;
	v1324 = v570
	goto L6
L107:
	;
	if v592 != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v1324 = int32(-1)
	goto L6
L109:
	;
	goto L110
L110:
	;
	v595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v595&int32(128) == int32(0) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v608 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 44, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v608) {
		v665 = v447
		goto L116
	} else {
		goto L117
	}
L112:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100816, 4)))
	if v600 == int32(0) {
		goto L111
	} else {
		goto L113
	}
L113:
	;
	F_puts(m, int32(8929474))
	mBase = m.M
	v605 = m.ExcPending
	if v605 != 0 {
		goto L4
	} else {
		goto L114
	}
L114:
	;
	v606 = F_fflush(m, v423)
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L4
	} else {
		goto L115
	}
L115:
	;
	goto L111
L116:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 896, 4)))
	v668 = v666 - int32(1)
	if base.I64_extend_i32_u(v668) == v434 {
		goto L140
	} else {
		goto L141
	}
L117:
	;
	v611 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 344, 8)))
	v612 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 8)))
	if v611 != v612 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v615 = v34 + int32(320)
	v617 = F_longlong10_to_str(m, v611, v615, int32(-10))
	mBase = m.M
	goto L121
L119:
	;
	goto L120
L120:
	;
	if v502-v506 == int32(1) {
		goto L127
	} else {
		goto L128
	}
L121:
	;
	v618 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 8)))
	v620 = v34 + int32(288)
	v622 = F_longlong10_to_str(m, v618, v620, int32(-10))
	mBase = m.M
	goto L122
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 4))) = v620
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v615
	F__ma_check_print_error(m, l0, int32(8510248), v34+int32(80))
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L4
	} else {
		goto L123
	}
L123:
	;
	v630 = int32(-1)
	v631 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2809, 1))))
	if v631&int32(34) != 0 {
		v1113 = v630
		v1116 = v506
		v1117 = v502
		v1119 = v447
		v1120 = v448
		v1123 = v451
		v1124 = v452
		goto L76
	} else {
		goto L124
	}
L124:
	;
	v1324 = v630
	goto L6
L125:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
	if v447 == v644 {
		v665 = v447
		goto L116
	} else {
		goto L132
	}
L126:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
	v665 = v643
	goto L116
L127:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1480, 4)))
	if v637 != 0 {
		goto L126
	} else {
		goto L130
	}
L128:
	;
	goto L129
L129:
	;
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2809, 1))))
	if v638&int32(1) == int32(0) {
		goto L125
	} else {
		goto L131
	}
L130:
	;
	goto L129
L131:
	;
	goto L126
L132:
	;
	if v434 != int64(0) {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	v660 = int32(-1)
	v661 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2809, 1))))
	if v661&int32(32) != 0 {
		v1113 = v660
		v1116 = v506
		v1117 = v502
		v1119 = v447
		v1120 = v448
		v1123 = v451
		v1124 = v452
		goto L76
	} else {
		goto L139
	}
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 4))) = v459 + int32(1)
	F__ma_check_print_error(m, l0, int32(8818595), v34-int32(-64))
	mBase = m.M
	v655 = m.ExcPending
	if v655 != 0 {
		goto L4
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	F__ma_check_print_error(m, l0, int32(8499314), int32(0))
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L4
	} else {
		goto L138
	}
L137:
	;
	goto L133
L138:
	;
	goto L133
L139:
	;
	v1324 = v660
	goto L6
L140:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1120, 4)))
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671+v668*int32(116))), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1040, 4))) = v459
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 616, 4)))
	v679 = F__ma_read_key_record(m, l1, v677, int64(0))
	mBase = m.M
	v680 = m.ExcPending
	if v680 != 0 {
		goto L4
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802+int32(1372))), 0, 4)))
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432+int32(72))), 0, 4)))
	v809 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 20, 1))))
	if v809 != 0 {
		goto L190
	} else {
		goto L191
	}
L143:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 616, 4)))
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 4, 4)))
	v683 = v681 + v682
	v684 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 20, 1))))
	switch v684 - int32(2) {
	case 0:
		goto L158
	case 1:
		goto L157
	case 2:
		goto L155
	case 3:
		goto L151
	case 4:
		goto L150
	default:
		v734 = int64(0)
		goto L145
	case 6:
		goto L156
	case 7:
		goto L154
	case 8:
		goto L149
	case 9:
		goto L148
	case 10:
		goto L153
	case 11:
		goto L152
	case 12:
		goto L147
	}
L144:
	;
	v739 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 216, 8)))
	if base.Ui64(v739) < base.Ui64(v738) {
		goto L168
	} else {
		goto L169
	}
L145:
	;
	v738 = v734
	goto L144
L146:
	;
	v730 = int64(0)
	if v730 < v729 {
		goto L165
	} else {
		goto L166
	}
L147:
	;
	v728 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 1))))
	v729 = v728
	goto L146
L148:
	;
	v727 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 8)))
	v738 = v727
	goto L144
L149:
	;
	v726 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 8)))
	v729 = v726
	goto L146
L150:
	;
	v720 = float64(0)
	v721 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 8)))
	if base.F64_le(v721, v720) != 0 {
		goto L162
	} else {
		goto L163
	}
L151:
	;
	v714 = float32(0)
	v715 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4)))
	if base.F32_le(v715, v714) != 0 {
		goto L159
	} else {
		goto L160
	}
L152:
	;
	v707 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 2))))
	v710 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683+int32(2))), 0, 1))))
	v738 = v707 | v710<<(uint(int64(16))%64)
	goto L144
L153:
	;
	v697 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683+int32(2))), 0, 1))))
	v700 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 2))))
	v701 = int32(8)
	v729 = base.I64_extend_i32_s((v697<<(uint(int32(24))%32) | v700<<(uint(v701)%32)) >> (uint(v701) % 32))
	goto L146
L154:
	;
	v694 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4))))
	v738 = v694
	goto L144
L155:
	;
	v693 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4))))
	v729 = v693
	goto L146
L156:
	;
	v692 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 2))))
	v738 = v692
	goto L144
L157:
	;
	v691 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 2))))
	v729 = v691
	goto L146
L158:
	;
	v690 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 1))))
	v738 = v690
	goto L144
L159:
	;
	v718 = v714
	goto L161
L160:
	;
	v718 = v715
	goto L161
L161:
	;
	v738 = base.I64_trunc_sat_f32_u(v718)
	goto L144
L162:
	;
	v724 = v720
	goto L164
L163:
	;
	v724 = v721
	goto L164
L164:
	;
	v738 = base.I64_trunc_sat_f64_u(v724)
	goto L144
L165:
	;
	v733 = v729
	goto L167
L166:
	;
	v733 = v730
	goto L167
L167:
	;
	v734 = v733
	goto L145
L168:
	;
	v742 = v34 + int32(288)
	v744 = F_longlong10_to_str(m, v739, v742, int32(-10))
	mBase = m.M
	goto L171
L169:
	;
	goto L170
L170:
	;
	v757 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 1))))
	if v757&int32(1) == int32(0) {
		goto L174
	} else {
		goto L175
	}
L171:
	;
	v746 = v34 + int32(320)
	v748 = F_longlong10_to_str(m, v738, v746, int32(-10))
	mBase = m.M
	goto L172
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 52, 4))) = v746
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 48, 4))) = v742
	F__ma_check_print_warning(m, l0, int32(8515124), v34+int32(48))
	mBase = m.M
	v755 = m.ExcPending
	if v755 != 0 {
		goto L4
	} else {
		goto L173
	}
L173:
	;
	goto L170
L174:
	;
	v773 = F_maria_extra(m, l1, int32(7), int32(0))
	mBase = m.M
	v774 = m.ExcPending
	if v774 != 0 {
		goto L4
	} else {
		goto L180
	}
L175:
	;
	v762 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 216, 8)))
	if base.Ui64(v762) < base.Ui64(v738) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 216, 8))) = v738
	v765 = v738
	goto L178
L177:
	;
	v765 = v762
	goto L178
L178:
	;
	v766 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	if base.Ui64(v766) <= base.Ui64(v765) {
		goto L174
	} else {
		goto L179
	}
L179:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 216, 8))) = v766
	goto L174
L180:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 72, 4)))
	v776 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 16, 2))))
	if v776 != 0 {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 604, 4)))
	base.MemoryFill(m, v777, int32(0), v776)
	goto L183
L182:
	;
	goto L183
L183:
	;
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 616, 4)))
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 604, 4)))
	v784 = F_maria_rkey(m, l1, v780, v459, v781, int32(1), int32(0))
	mBase = m.M
	v785 = m.ExcPending
	if v785 != 0 {
		goto L4
	} else {
		goto L184
	}
L184:
	;
	if v784 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v788 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100858, 1))))
	F__ma_check_print_warning(m, l0, int32(8822160), int32(0))
	mBase = m.M
	v792 = m.ExcPending
	if v792 != 0 {
		goto L4
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	v797 = F_maria_extra(m, l1, int32(8), int32(0))
	mBase = m.M
	v798 = m.ExcPending
	if v798 != 0 {
		goto L4
	} else {
		goto L189
	}
L188:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100858, 1))) = uint8(v788)
	goto L187
L189:
	;
	goto L142
L190:
	;
	v816 = v808 + int32(44)
	v821 = v805
	goto L193
L191:
	;
	v859 = v805
	goto L192
L192:
	;
	v881 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 344, 8)))
	v884 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8)))
	v887 = v881*base.I64_extend_i32_u(v859) + v884<<(uint(int64(1))%64)
	v888 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
	v889 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2809, 1))))
	if v889&int32(32) == int32(0) {
		v924 = v888
		goto L196
	} else {
		goto L197
	}
L193:
	;
	v845 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816-int32(28))), 0, 2))))
	v846 = v821 + v845
	v847 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 1))))
	if v847 != 0 {
		v816 = v816 + int32(24)
		v821 = v846
		goto L193
	} else {
		goto L195
	}
L194:
	;
	v859 = v846
	goto L192
L195:
	;
	goto L194
L196:
	;
	v930 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 8)))
	v951 = v665
	v952 = v924 + v448
	v955 = v887 + v451
	v956 = v930 + v452
	goto L86
L197:
	;
	if v888 == int64(0) {
		v924 = v888
		goto L196
	} else {
		goto L198
	}
L198:
	;
	if v881 == int64(0) {
		v924 = v888
		goto L196
	} else {
		goto L199
	}
L199:
	;
	v898 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8)))
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100828, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 44, 4))) = v899
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4))) = v459 + int32(1)
	v904 = base.F64_convert_i64_u(v898)
	v905 = float64(100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 4))) = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(v904, v905), base.F64_convert_i64_u(v888)))
	v911 = base.F64_convert_i64_u(v887)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 40, 4))) = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(base.F64_sub(v911, v904), v905), v911))
	F_printf(m, int32(8937425), v34+int32(32))
	mBase = m.M
	v922 = m.ExcPending
	if v922 != 0 {
		goto L4
	} else {
		goto L200
	}
L200:
	;
	v923 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
	v924 = v923
	goto L196
L201:
	;
	v968 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 40, 2))))
	if v968 == int32(0) {
		v1113 = v441
		v1116 = v506
		v1117 = v502
		v1119 = v951
		v1120 = v952
		v1123 = v955
		v1124 = v956
		goto L76
	} else {
		goto L202
	}
L202:
	;
	v971 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 8)))
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101548, 4)))
	if v972 == int32(2) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v982 = int64(0)
	v983 = l0 + int32(320)
	v988 = v446
	v989 = int32(0)
	goto L206
L204:
	;
	goto L205
L205:
	;
	v1040 = base.F64_convert_i64_u(v971)
	v1046 = int64(0)
	v1047 = v419
	v1052 = v446
	v1053 = int32(0)
	goto L215
L206:
	;
	v1010 = float64(1)
	v1012 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 0, 8)))
	v1015 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983-int32(264))), 0, 8)))
	v1016 = v1015 + v982
	v1018 = v1012 + (v1016 + (int64(1) - v971))
	if v1018 == int64(0) {
		v1027 = v1010
		goto L208
	} else {
		goto L209
	}
L207:
	;
	v1113 = v441
	v1116 = v506
	v1117 = v502
	v1119 = v951
	v1120 = v952
	v1123 = v955
	v1124 = v956
	goto L76
L208:
	;
	if base.F64_lt(v1027, float64(1)) != 0 {
		goto L211
	} else {
		goto L212
	}
L209:
	;
	v1021 = base.F64_convert_i64_u(v1012)
	if v1016 == int64(0) {
		v1027 = v1021
		goto L208
	} else {
		goto L210
	}
L210:
	;
	v1027 = base.F64_div(v1021, base.F64_convert_i64_u(v1018))
	goto L208
L211:
	;
	v1030 = v1010
	goto L213
L212:
	;
	v1030 = v1027
	goto L213
L213:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 8))) = v1030
	v1032 = int32(8)
	v1037 = v989 + int32(1)
	v1038 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 40, 2))))
	if base.Ui32(v1037) < base.Ui32(v1038) {
		v982 = v1016
		v983 = v983 + v1032
		v988 = v988 + v1032
		v989 = v1037
		goto L206
	} else {
		goto L214
	}
L214:
	;
	goto L207
L215:
	;
	v1074 = float64(1)
	v1076 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 8)))
	v1077 = v1076 + v1046
	v1079 = v1077 + int64(1)
	if v1079 == int64(0) {
		v1087 = v1074
		goto L217
	} else {
		goto L218
	}
L216:
	;
	v1113 = v441
	v1116 = v506
	v1117 = v502
	v1119 = v951
	v1120 = v952
	v1123 = v955
	v1124 = v956
	goto L76
L217:
	;
	if base.F64_lt(v1087, float64(1)) != 0 {
		goto L220
	} else {
		goto L221
	}
L218:
	;
	if v1077 == int64(0) {
		v1087 = v1040
		goto L217
	} else {
		goto L219
	}
L219:
	;
	v1087 = base.F64_div(v1040, base.F64_convert_i64_u(v1079))
	goto L217
L220:
	;
	v1090 = v1074
	goto L222
L221:
	;
	v1090 = v1087
	goto L222
L222:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 0, 8))) = v1090
	v1092 = int32(8)
	v1097 = v1053 + int32(1)
	v1098 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 40, 2))))
	if base.Ui32(v1097) < base.Ui32(v1098) {
		v1046 = v1077
		v1047 = v1047 + v1092
		v1052 = v1052 + v1092
		v1053 = v1097
		goto L215
	} else {
		goto L223
	}
L223:
	;
	goto L216
L224:
	;
	goto L75
L225:
	;
	v1205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 8)))
	v1206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 56, 8)))
	if v1205 == v1206 {
		goto L234
	} else {
		goto L235
	}
L226:
	;
	v1181 = base.B2i32(v1163 == int64(0))
	if v1163 == int64(0) {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	if v1163 == int64(0) {
		goto L225
	} else {
		goto L231
	}
L228:
	;
	if v1160 == int32(0) {
		goto L227
	} else {
		goto L229
	}
L229:
	;
	v1184 = float64(100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(v1174, v1184), base.F64_convert_i64_u(v1163)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(base.F64_sub(v1157, v1174), v1184), v1157))
	F_printf(m, int32(8951425), v34)
	mBase = m.M
	v1198 = m.ExcPending
	if v1198 != 0 {
		goto L4
	} else {
		goto L230
	}
L230:
	;
	goto L225
L231:
	;
	v1199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 288, 8)))
	if v1199 == int64(0) {
		goto L225
	} else {
		goto L232
	}
L232:
	;
	F_putchar(m)
	mBase = m.M
	v1203 = m.ExcPending
	if v1203 != 0 {
		goto L4
	} else {
		goto L233
	}
L233:
	;
	goto L225
L234:
	;
	if v1159 != v1160 {
		goto L242
	} else {
		goto L243
	}
L235:
	;
	v1208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 288, 8)))
	v1209 = int64(-1)
	v1211 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 892, 4))))
	if base.Ui64(int64(64)) <= base.Ui64(v1211) {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	v1217 = v1209
	goto L238
L237:
	;
	v1217 = v1209<<(uint(v1211)%64) ^ v1209
	goto L238
L238:
	;
	if v1208 != v1217 {
		goto L234
	} else {
		goto L239
	}
L239:
	;
	if v1159 != 0 {
		goto L234
	} else {
		goto L240
	}
L240:
	;
	F__ma_check_print_warning(m, l0, int32(8638566), int32(0))
	mBase = m.M
	v1222 = m.ExcPending
	if v1222 != 0 {
		goto L4
	} else {
		goto L241
	}
L241:
	;
	goto L234
L242:
	;
	v1227 = v1162 - v409
	goto L244
L243:
	;
	v1227 = int32(0)
	goto L244
L244:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v1227
	v1324 = v1156
	goto L6
L245:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 4))) = v1261
	F_printf(m, int32(8932880), v34+int32(144))
	mBase = m.M
	v1269 = m.ExcPending
	if v1269 != 0 {
		goto L4
	} else {
		goto L246
	}
L246:
	;
	goto L7
L247:
	;
	F_putchar(m)
	mBase = m.M
	v1305 = m.ExcPending
	if v1305 != 0 {
		goto L4
	} else {
		goto L250
	}
L248:
	;
	goto L249
L249:
	;
	F__ma_check_print_error(m, l0, int32(8672670), int32(0))
	mBase = m.M
	v1309 = m.ExcPending
	if v1309 != 0 {
		goto L4
	} else {
		goto L251
	}
L250:
	;
	goto L249
L251:
	;
	v1324 = int32(-1)
	goto L6
}
func F_maria_delete_all_rows(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int64
	_ = v59
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int64
	_ = v84
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v93 int64
	_ = v93
	var v100 int32
	_ = v100
	var v102 int64
	_ = v102
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int64
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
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
	var v189 int64
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int64
	_ = v195
	var v196 int32
	_ = v196
	var v197 int64
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	v2 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1358, 1))))
	if v14&int32(1) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(48)
	return v249
L2:
	;
	v18 = m.G1
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(368))), 0, 4)))
	goto L5
L3:
	;
	goto L4
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1188, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1543, 1))))
	if v25 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(2)
	v249 = int32(2)
	goto L1
L6:
	;
	v231 = m.G1
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(368))), 0, 4)))
	goto L68
L7:
	;
	F__ma_reset_state(m, l0)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L11
	} else {
		goto L33
	}
L8:
	;
	v79 = F__ma_mark_file_changed(m, v13)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L11
	} else {
		goto L27
	}
L9:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1529, 1))))
	if v28 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = int32(2)
	v32 = v11 + int32(14)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v32
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v38 = int32(0)
	v45 = F_translog_write_record(m, v11+int32(40), int32(33), v37, l0, v38, int32(3), v11+int32(16), v32, v38)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v45 != 0 {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8)))
	v50 = F_translog_flush(m, v49)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	if v50 != 0 {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	v52 = F__ma_mark_file_changed(m, v13)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	if v52 != 0 {
		goto L6
	} else {
		goto L17
	}
L17:
	;
	v55 = F__ma_state_info_write(m, v13, int32(5))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L11
	} else {
		goto L19
	}
L18:
	;
	v73 = F__ma_sync_table_files(m, l0)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L11
	} else {
		goto L25
	}
L19:
	;
	if v55 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 56, 8)))
	v64 = int32(0)
	v66 = F__ma_update_state_lsns(m, v13, v59-int64(1), v63, v64, v64)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L11
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 80, 8))) = int64(0)
	goto L6
L23:
	;
	if v66 == int32(0) {
		goto L18
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 80, 8))) = int64(0)
	if v73 != 0 {
		goto L6
	} else {
		goto L26
	}
L26:
	;
	v147 = int32(1)
	goto L7
L27:
	;
	if v79 != 0 {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v82 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 336, 4))) = v82
	v84 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 192, 8))) = v84
	v86, v86__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v81, int32(24), v86, v86__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 64, 8))) = v84
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 328, 8))) = int64(65535)
	v93 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 200, 8))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 72, 4))) = v82
	base.Simd_p_v128_store(m, v81, int32(40), v86, v86__h)
	v100 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 1534, 2))) = uint16(v100)
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 8))) = v102
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 48, 8))) = v105
	base.Simd_p_fx647(m, v104, v81, v86, v86__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 264, 8))) = v93
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 892, 4)))
	if v119 == v82 {
		v147 = v2
		goto L7
	} else {
		goto L29
	}
L29:
	;
	v124 = int32(0)
	v130 = v2
	goto L30
L30:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 260, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v124)), 0, 8))) = int64(-1)
	v138 = v130 + int32(1)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 892, 4)))
	if base.Ui32(v138) < base.Ui32(v139) {
		v124 = v124 + int32(8)
		v130 = v138
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v147 = v2
	goto L7
L32:
	;
	goto L31
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 336, 4))) = int32(0)
	if v24 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	F__ma_unmap_file(m, l0)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L11
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1538, 1))))
	if v155 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L36
L38:
	;
	v159 = int32(2)
	v161 = F__ma_flush_table_files(m, l0, int32(3), v159, v159)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L11
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 1488, 1))))
	if v180 != 0 {
		goto L47
	} else {
		goto L48
	}
L41:
	;
	if v161 != 0 {
		goto L6
	} else {
		goto L42
	}
L42:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v167 = F_my_chsize(m, v163, int64(0), int32(0), int32(16))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L11
	} else {
		goto L43
	}
L43:
	;
	if int32(0) < v167 {
		goto L6
	} else {
		goto L44
	}
L44:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1396, 4)))
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 784, 8)))
	v175 = F_my_chsize(m, v171, v172, int32(0), int32(16))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L11
	} else {
		goto L45
	}
L45:
	;
	if int32(0) < v175 {
		goto L6
	} else {
		goto L46
	}
L46:
	;
	goto L40
L47:
	;
	v184 = F__ma_update_tmp_file_size(m, v179+int32(1496), int64(0))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L11
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v193 = F__ma_initialize_data_file(m, v13, v192)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L11
	} else {
		goto L52
	}
L50:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 784, 8)))
	v190 = F__ma_update_tmp_file_size(m, v186+int32(1512), v189)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L11
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	if v193 != 0 {
		goto L6
	} else {
		goto L53
	}
L53:
	;
	if v147 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 56, 8)))
	v198 = int32(0)
	v200 = F__ma_update_state_lsns(m, v13, v195, v197, v198, v198)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L11
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v204&int32(16) != 0 {
		goto L61
	} else {
		goto L62
	}
L57:
	;
	if v200 != 0 {
		goto L6
	} else {
		goto L58
	}
L58:
	;
	v202 = F__ma_sync_table_files(m, l0)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L11
	} else {
		goto L59
	}
L59:
	;
	if v202 != 0 {
		goto L6
	} else {
		goto L60
	}
L60:
	;
	goto L56
L61:
	;
	v212 = F_reinit_io_cache(m, l0+int32(808), int32(2), int64(0), int32(1))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L11
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v215 = F__ma_writeinfo(m, l0, int32(1))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L11
	} else {
		goto L65
	}
L64:
	;
	goto L63
L65:
	;
	v217 = int32(0)
	if v24 == v217 {
		v249 = v217
		goto L1
	} else {
		goto L66
	}
L66:
	;
	v221 = F__ma_dynmap_file(m, l0, int64(0))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L11
	} else {
		goto L67
	}
L67:
	;
	v249 = v217
	goto L1
L68:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	v237 = F__ma_writeinfo(m, l0, int32(1))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L11
	} else {
		goto L69
	}
L69:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v239 | int32(4)
	v243 = m.G1
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+int32(368))), 0, 4)))
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = v235
	v249 = v235
	goto L1
}
func F_maria_ft_boolean_reinit_search(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v265 int32
	_ = v265
	var v279 int32
	_ = v279
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4)))
	if v10 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	if v13 == int32(-1) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4))) = int32(2)
	v19 = l0 + int32(60)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if int32(0) < v20 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v24 = l0 + int32(96)
	v26 = v20
	goto L7
L5:
	;
	goto L6
L6:
	;
	F_queue_fix(m, v19)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L31
	} else {
		goto L81
	}
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v26<<(uint(int32(2))%32))), 0, 4)))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))))
	if v39&int32(1) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L6
L9:
	;
	v265 = int32(1)
	if v265 < v26 {
		v26 = v26 - v265
		goto L7
	} else {
		goto L80
	}
L10:
	;
	v131 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 1))) = uint8(v131)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 1539, 1))))
	if v135 != 0 {
		goto L34
	} else {
		goto L35
	}
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v44 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if v108 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L13:
	;
	v48 = v44
	v50 = v38
	goto L14
L14:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	if v56&int32(1) != 0 {
		goto L12
	} else {
		goto L16
	}
L15:
	;
	goto L12
L16:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	if v59&int32(4) == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v56 | int32(1)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	if v98 != 0 {
		v48 = v98
		v50 = v97
		goto L14
	} else {
		goto L27
	}
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 56, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 60, 4)))
	v67 = int32(1)
	if base.Ui32(v64-v65) <= base.Ui32(int32(base.Ui32(v59)>>(uint(v67)%32))&v67) {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 8))) = int64(-1)
	if v48 == v38 {
		goto L9
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	v77 = v38
	goto L23
L23:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))))
	if v84&int32(4) != 0 {
		goto L9
	} else {
		goto L25
	}
L24:
	;
	goto L9
L25:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 60, 4))) = v88 + int32(1)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if v92 != v48 {
		v77 = v92
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	goto L15
L28:
	;
	v111 = int32(0)
	F_init_tree(m, v24, v111, v111, int32(8), int32(1416), v111, v111, v111)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	F_reset_tree(m, v24)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L31
	} else {
		goto L33
	}
L31:
	;
	return
L32:
	;
	goto L10
L33:
	;
	goto L10
L34:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 1120, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v142 = v136 + v137*int32(116) + int32(4)
	v145 = F___pthread_rwlock_tryrdlock(m, v142)
	mBase = m.M
	if v145 != int32(10) {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	goto L36
L36:
	;
	v214 = F__ft2_search_no_lock_2(m, l0, v38, int32(1))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L31
	} else {
		goto L62
	}
L37:
	;
	goto L36
L38:
	;
	goto L37
L39:
	;
	v150 = int32(-100)
	goto L40
L40:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	if v152 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v165 = F___pthread_rwlock_tryrdlock(m, v142)
	mBase = m.M
	if v165 != int32(10) {
		goto L38
	} else {
		goto L48
	}
L42:
	;
	goto L41
L43:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	if v155 != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v156 = base.AtomicFence(m)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	if v157 == int32(0) {
		goto L42
	} else {
		goto L45
	}
L45:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	if v160 != 0 {
		goto L42
	} else {
		goto L46
	}
L46:
	;
	v161 = base.AtomicFence(m)
	v163 = v150 + int32(2)
	if v163 != 0 {
		v150 = v163
		goto L40
	} else {
		goto L47
	}
L47:
	;
	goto L42
L48:
	;
	goto L49
L49:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v172 = int32(2147483647)
	if v171&v172 != v172 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L38
L51:
	;
	v207 = F___pthread_rwlock_tryrdlock(m, v142)
	mBase = m.M
	if v207 == int32(10) {
		goto L49
	} else {
		goto L61
	}
L52:
	;
	goto L53
L53:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	v183 = base.AtomicRmwCmpxchg32(m, v142, int32(4), v179, v179+int32(1))
	if v179 != v183 {
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v185 = int32(-1)
	v187 = base.AtomicRmwCmpxchg32(m, v142, int32(0), v171, v185)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 4)))
	v190 = F___timedwait(m, v142, v185)
	mBase = m.M
	goto L56
L55:
	;
	goto L54
L56:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	v198 = base.AtomicRmwCmpxchg32(m, v142, int32(4), v194, v194-int32(1))
	if v194 != v198 {
		goto L56
	} else {
		goto L58
	}
L57:
	;
	if v190 == int32(0) {
		goto L51
	} else {
		goto L59
	}
L58:
	;
	goto L57
L59:
	;
	if v190 != int32(27) {
		goto L38
	} else {
		goto L60
	}
L60:
	;
	goto L51
L61:
	;
	goto L50
L62:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 1539, 1))))
	if v216 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 1120, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v223 = v217 + v218*int32(116) + int32(4)
	goto L67
L64:
	;
	goto L65
L65:
	;
	if v214 != 0 {
		goto L1
	} else {
		goto L79
	}
L66:
	;
	goto L65
L67:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v235 = int32(1)
	v239 = v234 & int32(2147483647)
	if v239 != v235 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v246 != 0 {
		goto L76
	} else {
		goto L77
	}
L69:
	;
	v242 = v234 - v235
	goto L71
L70:
	;
	v242 = int32(0)
	goto L71
L71:
	;
	if v239 != int32(2147483647) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v246 = v242
	goto L74
L73:
	;
	v246 = int32(0)
	goto L74
L74:
	;
	v248 = base.AtomicRmwCmpxchg32(m, v223, int32(0), v234, v246)
	if v248 != v234 {
		goto L67
	} else {
		goto L75
	}
L75:
	;
	goto L68
L76:
	;
	goto L66
L77:
	;
	v250 = int32(0)
	if base.B2i32(v233 == v250)&base.B2i32(v250 <= v234) != 0 {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	F___wasilibc_futex_wake_wasix(m, v223, v239)
	mBase = m.M
	goto L76
L79:
	;
	goto L9
L80:
	;
	goto L8
L81:
	;
	goto L1
}
func F_maria_ft_get_word(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v40 int32
	_ = v40
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539908, 0, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v19 != int32(32) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	v25 = base.B2i32(v22 != int32(0))
	goto L3
L2:
	;
	v25 = int32(1)
	goto L3
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v27 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(v27)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v27
	v40 = v26
	goto L5
L4:
	;
	m.G0 = v14 + int32(16)
	return v294 & int32(255)
L5:
	;
	if base.Ui32(v40) < base.Ui32(l2) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v244
	v286 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v286
	v294 = v286
	goto L4
L7:
	;
	if v245 == int32(0) {
		v40 = v244
		goto L5
	} else {
		goto L94
	}
L8:
	;
	v52 = v40
	goto L11
L9:
	;
	goto L10
L10:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	if v274 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L11:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 28, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v14+int32(12), v52, l2)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v164
	if base.Ui32(l2) <= base.Ui32(v164) {
		goto L64
	} else {
		goto L65
	}
L13:
	;
	goto L12
L14:
	;
	return int32(0)
L15:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))))
	if v65&int32(7) != 0 {
		v164 = v52
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if v68 == int32(95) {
		v164 = v52
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539908, 0, 4)))
	v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 11, 1))))
	if v74 == v68 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	if v61 != 0 {
		goto L54
	} else {
		goto L55
	}
L19:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 14, 1))) = uint8(v68)
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	v143 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(v143)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = base.B2i32(v142 == int32(32)) | base.B2i32(v71 != v143)
	goto L18
L20:
	;
	v85 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 5, 1))))
	if v68 == v85 {
		goto L27
	} else {
		goto L28
	}
L21:
	;
	if v71 == int32(0) {
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if v71 != 0 {
		goto L19
	} else {
		goto L25
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v52 + int32(1)
	v82 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v82
	v294 = v82
	goto L4
L25:
	;
	goto L20
L26:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 14, 1))))
	if v108 != int32(32) {
		goto L19
	} else {
		goto L37
	}
L27:
	;
	v92 = v52 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v92
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539908, 0, 4)))
	v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 10, 1))))
	if v94 == v97 {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 6, 1))))
	if v68 == v87 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v89 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10, 1))))
	if v68 != v89 {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	goto L27
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v92
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	v101 = v100
	goto L33
L32:
	;
	v101 = v94
	goto L33
L33:
	;
	v104 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 6, 1))))
	if v101 == v104 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v106 = int32(3)
	goto L36
L35:
	;
	v106 = int32(2)
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v106
	v294 = v106
	goto L4
L37:
	;
	v111 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	if v111 == v68 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(1)
	goto L18
L39:
	;
	goto L40
L40:
	;
	v115 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1, 1))))
	if v115 == v68 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
	goto L18
L42:
	;
	goto L43
L43:
	;
	v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 2, 1))))
	if v119 == v68 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(-1)
	goto L18
L45:
	;
	goto L46
L46:
	;
	v123 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 3, 1))))
	if v123 == v68 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v125 + int32(1)
	goto L18
L48:
	;
	goto L49
L49:
	;
	v129 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 1))))
	if v129 == v68 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v131 - int32(1)
	goto L18
L51:
	;
	goto L52
L52:
	;
	v135 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7, 1))))
	if v68 != v135 {
		goto L19
	} else {
		goto L53
	}
L53:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(base.B2i32(v137 == int32(0)))
	goto L18
L54:
	;
	v157 = int32(0) - v61
	goto L56
L55:
	;
	v157 = int32(1)
	goto L56
L56:
	;
	if int32(0) < v61 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v160 = v61
	goto L59
L58:
	;
	v160 = v157
	goto L59
L59:
	;
	v161 = v52 + v160
	if base.Ui32(v161) < base.Ui32(l2) {
		v52 = v161
		goto L11
	} else {
		goto L60
	}
L60:
	;
	v164 = v161
	goto L13
L61:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539896, 0, 4)))
	if base.Ui32(v250) <= base.Ui32(v245) {
		goto L83
	} else {
		goto L84
	}
L62:
	;
	v226 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 14, 1))) = uint8(v226)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v178 - v228
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539908, 0, 4)))
	v234 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 8, 1))))
	v235 = base.B2i32(v231 == v234)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 13, 1))) = uint8(v235)
	v244 = v178 + v235
	v245 = v179
	v246 = v235
	goto L61
L63:
	;
	v219 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 14, 1))) = uint8(v219)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v214 - v221
	v224 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 13, 1))) = uint8(v224)
	v244 = v214
	v245 = v215
	v246 = int32(0)
	goto L61
L64:
	;
	v214 = v164
	v215 = int32(0)
	goto L63
L65:
	;
	goto L66
L66:
	;
	v178 = v164
	v179 = int32(0)
	goto L67
L67:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 28, 4)))
	v187 = m.T0[v186].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v14+int32(12), v178, l2)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L14
	} else {
		goto L69
	}
L68:
	;
	v214 = v206
	v215 = v198
	goto L63
L69:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))))
	if v189&int32(7) == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
	if v194 != int32(95) {
		goto L62
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v197 = int32(1)
	v198 = v179 + v197
	if v187 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L72
L74:
	;
	v202 = int32(0) - v187
	goto L76
L75:
	;
	v202 = v197
	goto L76
L76:
	;
	if int32(0) < v187 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v205 = v187
	goto L79
L78:
	;
	v205 = v202
	goto L79
L79:
	;
	v206 = v178 + v205
	if base.Ui32(v206) < base.Ui32(l2) {
		v178 = v206
		v179 = v198
		goto L67
	} else {
		goto L80
	}
L80:
	;
	goto L68
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v244
	v271 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v271
	v294 = v271
	goto L4
L82:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539900, 0, 4)))
	if base.Ui32(v268) <= base.Ui32(v245) {
		goto L7
	} else {
		goto L90
	}
L83:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v254 = F_is_stopword(m, v252, v253)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L14
	} else {
		goto L86
	}
L84:
	;
	v259 = v246
	goto L85
L85:
	;
	if v259&int32(255) == int32(0) {
		goto L7
	} else {
		goto L88
	}
L86:
	;
	if v254 == int32(0) {
		goto L82
	} else {
		goto L87
	}
L87:
	;
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 13, 1))))
	v259 = v258
	goto L85
L88:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539900, 0, 4)))
	if base.Ui32(v245) < base.Ui32(v265) {
		goto L81
	} else {
		goto L89
	}
L89:
	;
	goto L7
L90:
	;
	goto L81
L91:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v294 = v277
	goto L4
L92:
	;
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v40
	v279 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v40
	v294 = v279
	goto L4
L94:
	;
	goto L6
}
func F_maria_ft_simple_get_word(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v151 int32
	_ = v151
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v22 = v16
	goto L2
L1:
	;
	m.G0 = v14 + int32(16)
	return v151
L2:
	;
	if base.Ui32(v22) < base.Ui32(l2) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v151 = int32(0)
	goto L1
L4:
	;
	v34 = v22
	goto L7
L5:
	;
	goto L6
L6:
	;
	goto L3
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4)))
	v44 = m.T0[v43].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v14+int32(12), v34, l2)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v34
	v65 = int32(0)
	if base.Ui32(l2) <= base.Ui32(v34) {
		goto L22
	} else {
		goto L23
	}
L9:
	;
	goto L8
L10:
	;
	return int32(0)
L11:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))))
	if v48&int32(7) != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v51 == int32(95) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v54 = int32(0)
	if v44 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v58 = v54 - v44
	goto L16
L15:
	;
	v58 = int32(1)
	goto L16
L16:
	;
	if int32(0) < v44 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v61 = v44
	goto L19
L18:
	;
	v61 = v58
	goto L19
L19:
	;
	v62 = v34 + v61
	if base.Ui32(v62) < base.Ui32(l2) {
		v34 = v62
		goto L7
	} else {
		goto L20
	}
L20:
	;
	v151 = v54
	goto L1
L21:
	;
	v120 = v113 - v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v120
	if l4 != 0 {
		goto L40
	} else {
		goto L41
	}
L22:
	;
	v113 = v34
	v115 = v65
	v117 = int32(0)
	v119 = v34
	goto L21
L23:
	;
	goto L24
L24:
	;
	v73 = v34
	v75 = v65
	goto L25
L25:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 28, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v14+int32(12), v73, l2)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L10
	} else {
		goto L28
	}
L26:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v113 = v104
	v115 = v105
	v117 = v106
	v119 = v107
	goto L21
L27:
	;
	goto L26
L28:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))))
	if v85&int32(7) != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v92 = int32(0)
	v93 = int32(1)
	v94 = v75 + v93
	if v83 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	if v88 == int32(95) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v104 = v73
	v105 = v75
	v106 = int32(1)
	goto L27
L32:
	;
	v98 = v92 - v83
	goto L34
L33:
	;
	v98 = v93
	goto L34
L34:
	;
	if int32(0) < v83 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v101 = v83
	goto L37
L36:
	;
	v101 = v98
	goto L37
L37:
	;
	v102 = v73 + v101
	if base.Ui32(v102) < base.Ui32(l2) {
		v73 = v102
		v75 = v94
		goto L25
	} else {
		goto L38
	}
L38:
	;
	v104 = v102
	v105 = v94
	v106 = v92
	goto L27
L39:
	;
	if v117 != 0 {
		v22 = v113
		goto L2
	} else {
		goto L47
	}
L40:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539896, 0, 4)))
	if base.Ui32(v115) < base.Ui32(v123) {
		goto L39
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v113
	v151 = int32(1)
	goto L1
L43:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539900, 0, 4)))
	if base.Ui32(v126) <= base.Ui32(v115) {
		goto L39
	} else {
		goto L44
	}
L44:
	;
	v128 = F_is_stopword(m, v119, v120)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L10
	} else {
		goto L45
	}
L45:
	;
	if v128 != 0 {
		goto L39
	} else {
		goto L46
	}
L46:
	;
	goto L42
L47:
	;
	goto L6
}
func F_maria_lock_database(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v134 int64
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v204 int32
	_ = v204
	var v210 int64
	_ = v210
	var v211 int64
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338, v338__h uint64
	_, _ = v338, v338__h
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345, v345__h uint64
	_, _ = v345, v345__h
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	v3 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1358, 1))))
	if v9&int32(1) != 0 {
		v387 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v387
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	if v12 == l1 {
		v387 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l1 == int32(-1) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1452, 4)))
	v17 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1452, 4))) = v16 + v17
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1460, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1460, 4))) = v20 + v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4))) = int32(-1)
	return int32(0)
L5:
	;
	goto L6
L6:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 1))))
	if v28 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v33 = F___pthread_mutex_lock(m, v8+int32(1672))
	mBase = m.M
	goto L9
L8:
	;
	goto L9
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1396, 4)))
	if v34 < int32(0) {
		v378 = v3
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 1))))
	if v382 != 0 {
		v387 = v378
		goto L1
	} else {
		goto L132
	}
L11:
	;
	switch l1 {
	case 0:
		goto L14
	case 1:
		goto L13
	case 2:
		goto L15
	default:
		v378 = v3
		goto L10
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4))) = int32(0)
	v378 = v3
	goto L10
L13:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	if v351 != 0 {
		goto L129
	} else {
		goto L130
	}
L14:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	if v334 == int32(1) {
		goto L126
	} else {
		goto L127
	}
L15:
	;
	F_maria_ftparser_call_deinitializer(m, l0)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return int32(0)
L17:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	if v41 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1460, 4)))
	v84 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1460, 4))) = v83 - v84
	v87 = int32(0)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	if v88 != v84 {
		v109 = v87
		goto L31
	} else {
		goto L32
	}
L19:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1456, 4)))
	v46 = v44 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1456, 4))) = v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1668, 4)))
	if v48 == int32(0) {
		v81 = v46
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1452, 4)))
	v55 = v53 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1452, 4))) = v55
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1640, 4)))
	if v57 == int32(0) {
		v81 = v55
		goto L18
	} else {
		goto L24
	}
L22:
	;
	m.T0[v48].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L16
	} else {
		goto L23
	}
L23:
	;
	v81 = v46
	goto L18
L24:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v61 == l0+int32(24) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v81 = v55
	goto L18
L26:
	;
	v67 = F___pthread_mutex_lock(m, v60+int32(1564))
	mBase = m.M
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1144, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 1640, 4)))
	m.T0[v70].(func(*base.Module, int32))(m, v68)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L16
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1144, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1640, 4)))
	m.T0[v78].(func(*base.Module, int32))(m, v77)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L16
	} else {
		goto L30
	}
L29:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v76 = F___pthread_mutex_unlock(m, v73+int32(1564))
	mBase = m.M
	goto L25
L30:
	;
	goto L25
L31:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v110&int32(18) == int32(0) {
		v128 = v109
		goto L42
	} else {
		goto L43
	}
L32:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1452, 4)))
	if v91 != 0 {
		v109 = v87
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 992, 1))))
	if v92 != 0 {
		v109 = v87
		goto L31
	} else {
		goto L34
	}
L34:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1529, 1))))
	if v93 != 0 {
		v109 = v87
		goto L31
	} else {
		goto L35
	}
L35:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1541, 1))))
	if v96 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v97 = int32(1)
	goto L38
L37:
	;
	v97 = int32(3)
	goto L38
L38:
	;
	v98 = int32(0)
	v100 = F__ma_flush_table_files(m, l0, v97, v98, v98)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L16
	} else {
		goto L39
	}
L39:
	;
	if v100 == int32(0) {
		v109 = v87
		goto L31
	} else {
		goto L40
	}
L40:
	;
	v104 = m.G1
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(368))), 0, 4)))
	goto L41
L41:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v109 = v108
	goto L31
L42:
	;
	if v81 != 0 {
		v324 = v128
		goto L48
	} else {
		goto L49
	}
L43:
	;
	v117 = F_end_io_cache(m, l0+int32(808))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L16
	} else {
		goto L44
	}
L44:
	;
	if v117 == int32(0) {
		v128 = v109
		goto L42
	} else {
		goto L45
	}
L45:
	;
	v121 = m.G1
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(368))), 0, 4)))
	goto L46
L46:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	F__ma_set_fatal_error(m, l0, v125)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L16
	} else {
		goto L47
	}
L47:
	;
	v128 = v125
	goto L42
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4))) = int32(2)
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4))) = v330 & int32(-19)
	v378 = v324
	goto L10
L49:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1534, 1))))
	if v129 == int32(0) {
		v324 = v128
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1452, 4)))
	if v132 != 0 {
		v324 = v128
		goto L48
	} else {
		goto L51
	}
L51:
	;
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 8)))
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1808, 8)))
	if v133 == v134 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 992, 1))))
	if v291 != 0 {
		v303 = v128
		goto L108
	} else {
		goto L109
	}
L53:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1816, 4)))
	if base.Ui32(v136) < base.Ui32(int32(1001)) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1539, 1))))
	if v139 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v141 = v8 + int32(2080)
	v144 = F___pthread_rwlock_trywrlock(m, v141)
	mBase = m.M
	if v144 != int32(10) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	v211 = v133
	goto L57
L57:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 1188, 4)))
	if v213 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L58:
	;
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 8)))
	v211 = v210
	goto L57
L59:
	;
	goto L58
L60:
	;
	v149 = int32(-100)
	goto L61
L61:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	if v151 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v164 = F___pthread_rwlock_trywrlock(m, v141)
	mBase = m.M
	if v164 != int32(10) {
		goto L59
	} else {
		goto L69
	}
L63:
	;
	goto L62
L64:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	if v154 != 0 {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v155 = base.AtomicFence(m)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	if v156 == int32(0) {
		goto L63
	} else {
		goto L66
	}
L66:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	if v159 != 0 {
		goto L63
	} else {
		goto L67
	}
L67:
	;
	v160 = base.AtomicFence(m)
	v162 = v149 + int32(2)
	if v162 != 0 {
		v149 = v162
		goto L61
	} else {
		goto L68
	}
L68:
	;
	goto L63
L69:
	;
	goto L70
L70:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	if v170 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	goto L59
L72:
	;
	v204 = F___pthread_rwlock_trywrlock(m, v141)
	mBase = m.M
	if v204 == int32(10) {
		goto L70
	} else {
		goto L82
	}
L73:
	;
	goto L74
L74:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	v180 = base.AtomicRmwCmpxchg32(m, v141, int32(4), v176, v176+int32(1))
	if v176 != v180 {
		goto L74
	} else {
		goto L76
	}
L75:
	;
	v183 = v170 | int32(-2147483648)
	v185 = base.AtomicRmwCmpxchg32(m, v141, int32(0), v170, v183)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4)))
	v187 = F___timedwait(m, v141, v183)
	mBase = m.M
	goto L77
L76:
	;
	goto L75
L77:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	v195 = base.AtomicRmwCmpxchg32(m, v141, int32(4), v191, v191-int32(1))
	if v191 != v195 {
		goto L77
	} else {
		goto L79
	}
L78:
	;
	if v187 == int32(0) {
		goto L72
	} else {
		goto L80
	}
L79:
	;
	goto L78
L80:
	;
	if v187 != int32(27) {
		goto L59
	} else {
		goto L81
	}
L81:
	;
	goto L72
L82:
	;
	goto L71
L83:
	;
	v248 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1816, 4))) = v248
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1539, 1))))
	if v250 == v248 {
		goto L52
	} else {
		goto L94
	}
L84:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 1808, 4)))
	v219 = F___wrap_munmap(m, v213, v216+int32(7))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L16
	} else {
		goto L85
	}
L85:
	;
	if base.Ui64(int64(4294967288)) < base.Ui64(v211) {
		goto L83
	} else {
		goto L86
	}
L86:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 1436, 4)))
	if v229 == int32(67108864) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v232 = int32(1)
	goto L89
L88:
	;
	v232 = int32(3)
	goto L89
L89:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v235 = F___wrap_mmap(m, base.I32_wrap_i64(v211)+int32(7), v232, int32(16385), v234)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L16
	} else {
		goto L90
	}
L90:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 1188, 4))) = v235
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 1188, 4)))
	if v240 == int32(-1) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 1188, 4))) = int32(0)
	goto L83
L92:
	;
	goto L93
L93:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 1808, 8))) = v211
	goto L83
L94:
	;
	v254 = v8 + int32(2080)
	goto L96
L95:
	;
	goto L52
L96:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 4, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v266 = int32(1)
	v270 = v265 & int32(2147483647)
	if v270 != v266 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v277 != 0 {
		goto L105
	} else {
		goto L106
	}
L98:
	;
	v273 = v265 - v266
	goto L100
L99:
	;
	v273 = int32(0)
	goto L100
L100:
	;
	if v270 != int32(2147483647) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v277 = v273
	goto L103
L102:
	;
	v277 = int32(0)
	goto L103
L103:
	;
	v279 = base.AtomicRmwCmpxchg32(m, v254, int32(0), v265, v277)
	if v279 != v265 {
		goto L96
	} else {
		goto L104
	}
L104:
	;
	goto L97
L105:
	;
	goto L95
L106:
	;
	v281 = int32(0)
	if base.B2i32(v264 == v281)&base.B2i32(v281 <= v265) != 0 {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	F___wasilibc_futex_wake_wasix(m, v254, v270)
	mBase = m.M
	goto L105
L108:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393528, 0, 1))))
	if v305 != 0 {
		goto L116
	} else {
		goto L117
	}
L109:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1396, 4)))
	v294 = F__ma_state_info_write_sub(m, v292, v8, int32(1))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L16
	} else {
		goto L110
	}
L110:
	;
	if v294 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v296 = m.G1
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+int32(368))), 0, 4)))
	goto L114
L112:
	;
	goto L113
L113:
	;
	v301 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1534, 1))) = uint8(v301)
	v303 = v128
	goto L108
L114:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	v303 = v300
	goto L108
L115:
	;
	if v317 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L116:
	;
	v306 = F__ma_sync_table_files(m, l0)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L16
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v315 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1536, 1))) = uint8(v315)
	v317 = v303
	goto L115
L119:
	;
	if v306 == int32(0) {
		v317 = v303
		goto L115
	} else {
		goto L120
	}
L120:
	;
	v310 = m.G1
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(368))), 0, 4)))
	goto L121
L121:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
	v317 = v314
	goto L115
L122:
	;
	v324 = int32(0)
	goto L48
L123:
	;
	goto L124
L124:
	;
	F__ma_set_fatal_error(m, l0, v317)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L16
	} else {
		goto L125
	}
L125:
	;
	v324 = v317
	goto L48
L126:
	;
	v337 = int32(1452)
	v338, v338__h = base.Simd_p_v128_load64_zero(m, v8, v337)
	v342 = int32(0)
	__sv1, __sv1__h = base.Simd_p_i32x4_add(v338, v338__h, 0x1ffffffff, 0x0)
	base.Simd_p_v128_store64_lane(m, v8, v337, v342, __sv1, __sv1__h)
	goto L12
L127:
	;
	goto L128
L128:
	;
	v344 = int32(1456)
	v345, v345__h = base.Simd_p_v128_load64_zero(m, v8, v344)
	v349 = int32(0)
	__sv2, __sv2__h = base.Simd_p_i32x4_add(v345, v345__h, 0x100000001, 0x100000001)
	base.Simd_p_v128_store64_lane(m, v8, v344, v349, __sv2, __sv2__h)
	goto L12
L129:
	;
	v363 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4))) = v363
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = v365
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1452, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1452, 4))) = v367 + v363
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1460, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1460, 4))) = v371 + v363
	v378 = v3
	goto L10
L130:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1456, 4)))
	if v352 != int32(1) {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1456, 4))) = int32(0)
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1452, 4)))
	v358 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1452, 4))) = v357 + v358
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4))) = v358
	v378 = v3
	goto L10
L132:
	;
	v385 = F___pthread_mutex_unlock(m, v8+int32(1672))
	mBase = m.M
	v387 = v378
	goto L1
}
func F_maria_rprev(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int64
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v136 int64
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v149 int64
	_ = v149
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v180 int64
	_ = v180
	var v181 int64
	_ = v181
	var v190 int64
	_ = v190
	var v198 int64
	_ = v198
	var v204 int64
	_ = v204
	var v212 int64
	_ = v212
	var v213 int64
	_ = v213
	var v223 int64
	_ = v223
	var v234 int64
	_ = v234
	var v248 int64
	_ = v248
	var v249 int64
	_ = v249
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v269 int64
	_ = v269
	var v270 int64
	_ = v270
	var v271 int64
	_ = v271
	var v275 int64
	_ = v275
	var v279 int64
	_ = v279
	var v285 int64
	_ = v285
	var v286 int64
	_ = v286
	var v287 int64
	_ = v287
	var v291 int64
	_ = v291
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
	var v310 int64
	_ = v310
	var v313 int64
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v357 int32
	_ = v357
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v400 int32
	_ = v400
	var v414 int64
	_ = v414
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v431 int32
	_ = v431
	var v435 int64
	_ = v435
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int64
	_ = v446
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int64
	_ = v455
	var v458 int64
	_ = v458
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v463 int64
	_ = v463
	var v464 int32
	_ = v464
	var v475 int32
	_ = v475
	var v476 int64
	_ = v476
	var v477 int32
	_ = v477
	var v483 int64
	_ = v483
	var v486 int64
	_ = v486
	var v487 int64
	_ = v487
	var v489 int64
	_ = v489
	var v490 int64
	_ = v490
	var v498 int64
	_ = v498
	var v502 int64
	_ = v502
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v509 int64
	_ = v509
	var v514 int64
	_ = v514
	var v520 int64
	_ = v520
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v528 int64
	_ = v528
	var v530 int32
	_ = v530
	var v551 int32
	_ = v551
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v563 int64
	_ = v563
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v588 int32
	_ = v588
	var v594 int64
	_ = v594
	var v604 int64
	_ = v604
	var v605 int32
	_ = v605
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v628 int64
	_ = v628
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int64
	_ = v632
	var v634 int32
	_ = v634
	var v636 int64
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v643 int32
	_ = v643
	var v647 int32
	_ = v647
	var v654 int32
	_ = v654
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v740 int64
	_ = v740
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v749 int64
	_ = v749
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	v4 = int32(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = F__ma_check_index(m, l0, l2)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v20 < int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v26 = m.G1
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(368))), 0, 4)))
	goto L6
L4:
	;
	goto L5
L5:
	;
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	if v32 != int64(-1) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	return v30
L7:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	goto L11
L8:
	;
	v45 = int32(16)
	v46 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	v38 = int32(16)
	v39 = v37 & v38
	v45 = v39 ^ v38
	v46 = int32(base.Ui32(v39) >> (uint(int32(4)) % 32))
	goto L7
L11:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1120, 4)))
	v53 = v50 + v20*int32(116)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	goto L13
L13:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1539, 1))))
	if v59 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v61 = v53 + int32(4)
	v64 = F___pthread_rwlock_tryrdlock(m, v61)
	mBase = m.M
	if v64 != int32(10) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	goto L16
L16:
	;
	if v46 != 0 {
		goto L43
	} else {
		goto L44
	}
L17:
	;
	goto L16
L18:
	;
	goto L17
L19:
	;
	v69 = int32(-100)
	goto L20
L20:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v71 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v84 = F___pthread_rwlock_tryrdlock(m, v61)
	mBase = m.M
	if v84 != int32(10) {
		goto L18
	} else {
		goto L28
	}
L22:
	;
	goto L21
L23:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	if v74 != 0 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v75 = base.AtomicFence(m)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v76 == int32(0) {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	if v79 != 0 {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v80 = base.AtomicFence(m)
	v82 = v69 + int32(2)
	if v82 != 0 {
		v69 = v82
		goto L20
	} else {
		goto L27
	}
L27:
	;
	goto L22
L28:
	;
	goto L29
L29:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v91 = int32(2147483647)
	if v90&v91 != v91 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L18
L31:
	;
	v126 = F___pthread_rwlock_tryrdlock(m, v61)
	mBase = m.M
	if v126 == int32(10) {
		goto L29
	} else {
		goto L41
	}
L32:
	;
	goto L33
L33:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v102 = base.AtomicRmwCmpxchg32(m, v61, int32(4), v98, v98+int32(1))
	if v98 != v102 {
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v104 = int32(-1)
	v106 = base.AtomicRmwCmpxchg32(m, v61, int32(0), v90, v104)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
	v109 = F___timedwait(m, v61, v104)
	mBase = m.M
	goto L36
L35:
	;
	goto L34
L36:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v117 = base.AtomicRmwCmpxchg32(m, v61, int32(4), v113, v113-int32(1))
	if v113 != v117 {
		goto L36
	} else {
		goto L38
	}
L37:
	;
	if v109 == int32(0) {
		goto L31
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	if v109 != int32(27) {
		goto L18
	} else {
		goto L40
	}
L40:
	;
	goto L31
L41:
	;
	goto L30
L42:
	;
	if v588 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L43:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 260, 4)))
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v20<<(uint(int32(3))%32))), 0, 8)))
	v137 = m.G0
	v139 = v137 + int32(-64)
	m.G0 = v139
	if v136 != int64(-1) {
		goto L48
	} else {
		goto L49
	}
L44:
	;
	goto L45
L45:
	;
	v556 = l0 + int32(352)
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v558 = v557 | v45
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 260, 4)))
	v563 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559+v20<<(uint(int32(3))%32))), 0, 8)))
	if base.B2i32(v54&int32(142) != int32(2)) == int32(0) {
		goto L103
	} else {
		goto L104
	}
L46:
	;
	m.G0 = v139 - int32(-64)
	v588 = v551
	goto L42
L47:
	;
	if v400 == int32(0) {
		v551 = int32(-1)
		goto L46
	} else {
		goto L83
	}
L48:
	;
	v149 = v136
	goto L51
L49:
	;
	goto L50
L50:
	;
	v384 = m.G1
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+int32(368))), 0, 4)))
	goto L82
L51:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	v165 = F__ma_fetch_keypage(m, v137+int32(-56), l0, v53, v149, int32(0), v164)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L1
	} else {
		goto L53
	}
L52:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 1380, 4)))
	v319 = v318 + v170
	v320 = v171 + v319
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 60, 4))) = v320
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 44, 4)))
	v324 = l0 + int32(352)
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 42, 1))))
	if v325&int32(40) != 0 {
		goto L67
	} else {
		goto L68
	}
L53:
	;
	if v165 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = int64(-1)
	v551 = int32(-1)
	goto L46
L55:
	;
	goto L56
L56:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 40, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 16, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 32, 4)))
	v173 = v171 + v172
	v175 = v173 - v170
	switch v170 - int32(1) {
	case 0:
		goto L59
	case 1:
		goto L60
	case 2:
		goto L61
	case 3:
		goto L62
	case 4:
		goto L63
	case 5:
		goto L64
	case 6:
		goto L65
	default:
		v310 = int64(-1)
		goto L58
	}
L57:
	;
	if v313 != int64(-1) {
		v149 = v313
		goto L51
	} else {
		goto L66
	}
L58:
	;
	v313 = v310
	goto L57
L59:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4)))
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	v310 = base.I64_extend_i32_u(v306 * v307)
	goto L58
L60:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4)))
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 1, 1))))
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	v313 = base.I64_extend_i32_u(v297 * (v298 | v299<<(uint(int32(8))%32)))
	goto L57
L61:
	;
	v285 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v286 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2, 1))))
	v287 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 1, 1))))
	v291 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	v313 = v285 * (v286 | v287<<(uint(int64(8))%64) | v291<<(uint(int64(16))%64))
	goto L57
L62:
	;
	v269 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v270 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 3, 1))))
	v271 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2, 1))))
	v275 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 1, 1))))
	v279 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	v313 = v269 * (v270 | v271<<(uint(int64(8))%64) | v275<<(uint(int64(16))%64) | v279<<(uint(int64(24))%64))
	goto L57
L63:
	;
	v248 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v249 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+int32(1))), 0, 4)))
	v260 = int32(8)
	v313 = v248 * (v249<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v254^base.I32_rotr(v254, int32(16)))&int32(-16711936))>>(uint(v260)%32))^base.I32_rotr(v254, v260)))
	goto L57
L64:
	;
	v212 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v213 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))))
	v223 = int64(8)
	v234 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+int32(4))), 0, 2))))
	v313 = v212 * (v213<<(uint(int64(40))%64)&int64(280375465082880) | v213<<(uint(int64(24))%64)&int64(1095216660480) | (v213<<(uint(v223)%64)&int64(4278190080) | int64(base.Ui64(v213)>>(uint(v223)%64))&int64(16711680) | (v234<<(uint(v223)%64)&int64(65280) | int64(base.Ui64(v234<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	goto L57
L65:
	;
	v180 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v181 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))))
	v190 = int64(16)
	v198 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 2))))
	v204 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 6, 1))))
	v313 = v180 * (v181<<(uint(int64(48))%64)&int64(71776119061217280) | (v181<<(uint(int64(32))%64)&int64(280375465082880) | v181<<(uint(v190)%64)&int64(1095216660480)) | (v181&int64(4278190080) | v198<<(uint(v190)%64)&int64(16711680) | (v204 | v198&int64(65280))))
	goto L57
L66:
	;
	goto L52
L67:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	v349 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))) = uint8(v349)
	if base.Ui32(v172) <= base.Ui32(v319) {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	if v322&int32(2) != 0 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v330 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 50, 2))))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v331
	v333 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 50, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v333 - v331
	v338 = v170 + v330
	v339 = v173 - v338
	if v172-v338 < v319 {
		v400 = v339
		goto L47
	} else {
		goto L70
	}
L70:
	;
	v342 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 50, 2))))
	v343 = v170 + v342
	if v343 == int32(0) {
		v400 = v339
		goto L47
	} else {
		goto L71
	}
L71:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	base.MemoryCopy(m, v346, v339, v343)
	v400 = v339
	goto L47
L72:
	;
	v400 = v320
	goto L47
L73:
	;
	goto L74
L74:
	;
	v357 = v320
	goto L75
L75:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 88, 4)))
	v373 = m.T0[v372].(func(*base.Module, int32, int32, int32, int32) int32)(m, v324, v322, v170, v137+int32(-4))
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L1
	} else {
		goto L78
	}
L76:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4)))
	F__ma_set_fatal_error_with_share(m, v379, int32(126))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L1
	} else {
		goto L81
	}
L77:
	;
	goto L76
L78:
	;
	if v373 == int32(0) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 60, 4)))
	if base.Ui32(v377) < base.Ui32(v173) {
		v357 = v377
		goto L75
	} else {
		goto L80
	}
L80:
	;
	v400 = v357
	goto L47
L81:
	;
	v551 = int32(-1)
	goto L46
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4))) = int32(120)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = int64(-1)
	v551 = int32(-1)
	goto L46
L83:
	;
	v414 = F__ma_row_pos_from_key(m, v324)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v414
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 370, 1))))
	if v416&int32(24) != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 1372, 4)))
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	v425 = v421 + (v422 + v423)
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 1))))
	if base.Ui32(v431) <= base.Ui32(int32(242)) {
		goto L89
	} else {
		goto L90
	}
L85:
	;
	v520 = int64(0)
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4))) = v173
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v520
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4))) = v173
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v524
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v526
	v528 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 8))) = v528
	v530 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 2))) = uint16(v530)
	v551 = v530
	goto L46
L87:
	;
	v520 = v514 + int64(base.Ui64(v509)>>(uint(int64(1))%64))
	goto L86
L88:
	;
	v514 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 224, 8)))
	goto L87
L89:
	;
	v509 = base.I64_extend_i32_u(v431)
	goto L88
L90:
	;
	goto L91
L91:
	;
	v435 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 1, 1))))
	v437 = v431 - int32(250)
	if v437 == int32(0) {
		v509 = v435
		goto L88
	} else {
		goto L92
	}
L92:
	;
	v441 = v425 + int32(2)
	v443 = v437 & int32(3)
	if v443 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v445 = v441
	v446 = v435
	v447 = v437
	v449 = v443
	goto L96
L94:
	;
	v462 = v441
	v463 = v435
	v464 = v437
	goto L95
L95:
	;
	if base.Ui32((v431+int32(5))&int32(255)) < base.Ui32(int32(3)) {
		v509 = v463
		goto L88
	} else {
		goto L99
	}
L96:
	;
	v451 = int32(1)
	v452 = v447 - v451
	v454 = v445 + v451
	v455 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
	v458 = v455 | v446<<(uint(int64(8))%64)
	v460 = v449 - v451
	if v460 != 0 {
		v445 = v454
		v446 = v458
		v447 = v452
		v449 = v460
		goto L96
	} else {
		goto L98
	}
L97:
	;
	v462 = v454
	v463 = v458
	v464 = v452
	goto L95
L98:
	;
	goto L97
L99:
	;
	v475 = v462
	v476 = v463
	v477 = v464
	goto L100
L100:
	;
	v483 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+int32(3))), 0, 1))))
	v486 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+int32(1))), 0, 1))))
	v487 = int64(16)
	v489 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 1))))
	v490 = int64(8)
	v498 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+int32(2))), 0, 1))))
	v502 = v483 | ((v486|(v476<<(uint(v487)%64)|v489<<(uint(v490)%64)))<<(uint(v487)%64) | v498<<(uint(v490)%64))
	v503 = int32(4)
	v506 = v477 - v503
	if v506 != 0 {
		v475 = v475 + v503
		v476 = v502
		v477 = v506
		goto L100
	} else {
		goto L102
	}
L101:
	;
	v509 = v502
	goto L88
L102:
	;
	goto L101
L103:
	;
	v566 = F__ma_search_next(m, l0, v556, v558, v563)
	mBase = m.M
	v567 = m.ExcPending
	if v567 != 0 {
		goto L1
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v568 = F__ma_search(m, l0, v556, v558, v563)
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L1
	} else {
		goto L107
	}
L106:
	;
	v588 = v566
	goto L42
L107:
	;
	v588 = v568
	goto L42
L108:
	;
	v594 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 8)))
	v604 = v594
	v605 = int32(1)
	goto L112
L109:
	;
	v654 = int32(1)
	goto L110
L110:
	;
	v669 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1539, 1))))
	if v669 != 0 {
		goto L131
	} else {
		goto L132
	}
L111:
	;
	v654 = v647 | base.B2i32(v643 != int32(1))
	goto L110
L112:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1312, 4)))
	v617 = m.T0[v616].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L1
	} else {
		goto L114
	}
L113:
	;
	v643 = v627
	v647 = int32(1)
	goto L111
L114:
	;
	if v617 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1121, 1))))
	if v619 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	v627 = v605
	goto L117
L117:
	;
	v628 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 8)))
	if v604 != v628 {
		goto L124
	} else {
		goto L125
	}
L118:
	;
	v643 = int32(1)
	v647 = v4
	goto L111
L119:
	;
	goto L120
L120:
	;
	v624 = F_ma_check_index_cond_real(m, l0, v20, l1)
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		goto L1
	} else {
		goto L121
	}
L121:
	;
	if v624 != 0 {
		v643 = v624
		v647 = v4
		goto L111
	} else {
		goto L122
	}
L122:
	;
	v627 = int32(0)
	goto L117
L123:
	;
	goto L113
L124:
	;
	v630 = F_ma_yield_and_check_if_killed(m, l0, v20)
	mBase = m.M
	v631 = m.ExcPending
	if v631 != 0 {
		goto L1
	} else {
		goto L127
	}
L125:
	;
	v632 = v604
	goto L126
L126:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 260, 4)))
	v636 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634+v20<<(uint(int32(3))%32))), 0, 8)))
	v637 = F__ma_search_next(m, l0, l0+int32(352), int32(16), v636)
	mBase = m.M
	v638 = m.ExcPending
	if v638 != 0 {
		goto L1
	} else {
		goto L129
	}
L127:
	;
	if v630 != 0 {
		goto L123
	} else {
		goto L128
	}
L128:
	;
	v632 = v628
	goto L126
L129:
	;
	if v637 == int32(0) {
		v604 = v632
		v605 = v627
		goto L112
	} else {
		goto L130
	}
L130:
	;
	goto L123
L131:
	;
	v671 = v53 + int32(4)
	goto L135
L132:
	;
	goto L133
L133:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v704&int32(1025) | int32(32)
	if v654 != 0 {
		goto L148
	} else {
		goto L149
	}
L134:
	;
	goto L133
L135:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 4, 4)))
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 0, 4)))
	v683 = int32(1)
	v687 = v682 & int32(2147483647)
	if v687 != v683 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	if v694 != 0 {
		goto L144
	} else {
		goto L145
	}
L137:
	;
	v690 = v682 - v683
	goto L139
L138:
	;
	v690 = int32(0)
	goto L139
L139:
	;
	if v687 != int32(2147483647) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v694 = v690
	goto L142
L141:
	;
	v694 = int32(0)
	goto L142
L142:
	;
	v696 = base.AtomicRmwCmpxchg32(m, v671, int32(0), v682, v694)
	if v696 != v682 {
		goto L135
	} else {
		goto L143
	}
L143:
	;
	goto L136
L144:
	;
	goto L134
L145:
	;
	v698 = int32(0)
	if base.B2i32(v681 == v698)&base.B2i32(v698 <= v682) != 0 {
		goto L144
	} else {
		goto L146
	}
L146:
	;
	F___wasilibc_futex_wake_wasix(m, v671, v687)
	mBase = m.M
	goto L144
L147:
	;
	v760 = m.G1
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760+int32(368))), 0, 4)))
	goto L170
L148:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 1460, 4)))
	if v711 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	goto L150
L150:
	;
	if l1 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L151:
	;
	v715 = F__ma_writeinfo(m, l0, int32(0))
	mBase = m.M
	v716 = m.ExcPending
	if v716 != 0 {
		goto L1
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	v717 = m.G1
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717+int32(368))), 0, 4)))
	goto L155
L154:
	;
	goto L153
L155:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 0, 4)))
	if v721 != int32(120) {
		goto L147
	} else {
		goto L156
	}
L156:
	;
	v724 = m.G1
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724+int32(368))), 0, 4)))
	goto L157
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 0, 4))) = int32(137)
	goto L147
L158:
	;
	return v758
L159:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 1460, 4)))
	if v733 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L160:
	;
	goto L161
L161:
	;
	v749 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4)))
	v751 = m.T0[v750].(func(*base.Module, int32, int32, int64) int32)(m, l0, l1, v749)
	mBase = m.M
	v752 = m.ExcPending
	if v752 != 0 {
		goto L1
	} else {
		goto L168
	}
L162:
	;
	v737 = F__ma_writeinfo(m, l0, int32(0))
	mBase = m.M
	v738 = m.ExcPending
	if v738 != 0 {
		goto L1
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	v740 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	if v740 != int64(-1) {
		v758 = int32(0)
		goto L158
	} else {
		goto L166
	}
L165:
	;
	goto L164
L166:
	;
	v743 = m.G1
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743+int32(368))), 0, 4)))
	goto L167
L167:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 4)))
	return v747
L168:
	;
	if v751 != 0 {
		goto L147
	} else {
		goto L169
	}
L169:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v753 | int32(2)
	v758 = int32(0)
	goto L158
L170:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 0, 4)))
	return v764
}
func F_maria_rtree_insert(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int64
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = int64(0)
	if l1 == int32(0) {
		v113 = int32(1)
		m.G0 = v9 + int32(16)
		return v113
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 260, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 45, 1))))
		v22 = v17 + v19<<(uint(int32(3))%32)
		v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v23
		v28 = F_maria_rtree_insert_level(m, l0, l1, int32(-1), v9+int32(8))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			if v28 == int32(-1) {
				v113 = int32(1)
				m.G0 = v9 + int32(16)
				return v113
			} else {
				v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1543, 1))))
				if v36 != 0 {
					v37 = F__ma_write_undo_key_insert(m, l0, l1, v22, v35, v9)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
						v69 = base.B2i32(v37 != int32(0))
						v70 = v41
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
						if v74 != 0 {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
							v80 = v74 << (uint(int32(4)) % 32)
							for {
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1196, 4)))
								v85 = v80 + v75
								v86 = int32(16)
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85-v86)), 0, 4)))
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85-int32(12))), 0, 4)))
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 8)))
								v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85-int32(4))), 0, 1))))
								F_pagecache_unlock_by_link(m, v84, v88, v91, int32(3), v94, v70, v97)
								mBase = m.M
								v100 = v80 - v86
								if v100 != 0 {
									v80 = v100
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 80, 8))) = int64(0)
						v113 = v69
						m.G0 = v9 + int32(16)
						return v113
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v35
					v43 = int32(0)
					v44 = int64(0)
					v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
					if v45 == v43 {
						v69 = v43
						v70 = v44
					} else {
						v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
						if v50 == int32(1) {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v55 = v53 + int32(1700)
							v56 = F___pthread_mutex_lock(m, v55)
							mBase = m.M
							v57 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1545, 1))) = uint8(v57)
							v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1336, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 264, 8))) = v59
							v61 = F___pthread_mutex_unlock(m, v55)
							mBase = m.M
							v64 = F_pthread_cond_signal(m, v53+int32(1728))
							mBase = m.M
						} else {
						}
						v67 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))) = uint8(v67)
						v69 = v43
						v70 = v44
					}
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
					if v74 != 0 {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
						v80 = v74 << (uint(int32(4)) % 32)
						for {
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1196, 4)))
							v85 = v80 + v75
							v86 = int32(16)
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85-v86)), 0, 4)))
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85-int32(12))), 0, 4)))
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 8)))
							v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85-int32(4))), 0, 1))))
							F_pagecache_unlock_by_link(m, v84, v88, v91, int32(3), v94, v70, v97)
							mBase = m.M
							v100 = v80 - v86
							if v100 != 0 {
								v80 = v100
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 80, 8))) = int64(0)
					v113 = v69
					m.G0 = v9 + int32(16)
					return v113
				}
			}
		}
	}
}
func F_maria_too_big_key_for_sort(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int64
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 54, 2))))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))))
	switch v7 - int32(2) {
	case 0:
		v36 = int32(1)
		return v36
	default:
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
		if v24&int32(40) == int32(0) {
			return int32(0)
		} else {
			v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18543088, 0, 8)))
			v36 = base.B2i32(base.Ui64(v32) < base.Ui64(l1*base.I64_extend_i32_u(v5)))
			return v36
		}
	case 2:
		v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18543088, 0, 8)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 4)))
		return base.B2i32(base.Ui64(v11) < base.Ui64(l1*base.I64_extend_i32_u(v5+v14*int32(31)-int32(254))))
	}
}
func F_sort_maria_ft_key_read(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v123 int32
	_ = v123
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
	if v18 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v14 + int32(32)
	return v123
L2:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1192, 8)))
	F__ma_ft_make_key(m, v17, v14+int32(12), v96, l1, v85, v97)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L8
	} else {
		goto L22
	}
L3:
	;
	v22 = l0 + int32(572)
	goto L6
L4:
	;
	goto L5
L5:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v85 = v82
	goto L2
L6:
	;
	F_free_root(m, v22, int32(2))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4))) = v71
	v85 = v71
	goto L2
L8:
	;
	return int32(0)
L9:
	;
	v39 = F_sort_get_next_record_2(m, l0)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	if v39 != 0 {
		v123 = v39
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v41 = int32(1)
	v42 = F__ma_sort_write_record(m, l0)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	if v42 != 0 {
		v123 = v41
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v46 = int32(0)
	v47 = m.G0
	v49 = v47 - int32(352)
	m.G0 = v49
	v52 = F_maria_ftparser_call_initializer(m, v17, v44, v46)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L8
	} else {
		goto L15
	}
L14:
	;
	m.G0 = v49 + int32(352)
	if v71 == int32(0) {
		v123 = v41
		goto L1
	} else {
		goto L20
	}
L15:
	;
	if v52 == int32(0) {
		v71 = v46
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v57 = v49 + int32(12)
	v58 = int32(0)
	base.MemoryFill(m, v57, v58, int32(340))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 28, 4))) = v58
	v65 = F__ma_ft_parse(m, v57, v17, v44, v45, v52, v22)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	if v65 != 0 {
		v71 = v46
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v69 = F_maria_ft_linearize(m, v49+int32(12), v22)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L8
	} else {
		goto L19
	}
L19:
	;
	v71 = v69
	goto L14
L20:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	if v77 == int32(0) {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	goto L7
L22:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 4))) = v100 + v101
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
	if v104 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	F_free_root(m, l0+int32(572), int32(2))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L8
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v85 + int32(16)
	v123 = int32(0)
	goto L1
L26:
	;
	v112 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4))) = v112
	v123 = v112
	goto L1
}
