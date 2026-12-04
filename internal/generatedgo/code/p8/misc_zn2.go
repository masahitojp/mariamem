package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20Backward_lifo_buffer9used_sizeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	return v2 - v3
}
func F__ZN20Explain_quick_select21print_extra_recursiveEP6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v10 {
	case 0, 3, 7:
		goto L7
	case 1:
		goto L4
	case 2:
		v19 = int32(8561390)
		goto L2
	default:
		goto L3
	case 5:
		goto L5
	case 6:
		goto L6
	}
L1:
	;
	m.G0 = v7 + int32(16)
	return
L2:
	;
	v20 = F_strlen(m, v19)
	mBase = m.M
	v21 = F__ZN6String6appendEPKcm(m, l1, v19, v20)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L8
	} else {
		goto L10
	}
L3:
	;
	v19 = int32(8631303)
	goto L2
L4:
	;
	v19 = int32(8455658)
	goto L2
L5:
	;
	v19 = int32(8455831)
	goto L2
L6:
	;
	v19 = int32(8561498)
	goto L2
L7:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = F_strlen(m, v11)
	mBase = m.M
	v13 = F__ZN6String6appendEPKcm(m, l1, v11, v12)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return
L9:
	;
	goto L1
L10:
	;
	v23 = int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 13, 1))) = uint8(v23)
	v28 = F__ZN6String6appendEPKcm(m, l1, v7+int32(13), int32(1))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	if v31 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v59 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v59)
	v64 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L8
	} else {
		goto L21
	}
L13:
	;
	F__ZN20Explain_quick_select21print_extra_recursiveEP6String(m, v31, l1)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if v37 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v40 = v36
	v42 = v37
	goto L16
L16:
	;
	v44 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 14, 1))) = uint8(v44)
	v49 = F__ZN6String6appendEPKcm(m, l1, v7+int32(14), int32(1))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L8
	} else {
		goto L18
	}
L17:
	;
	goto L12
L18:
	;
	F__ZN20Explain_quick_select21print_extra_recursiveEP6String(m, v42, l1)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L8
	} else {
		goto L19
	}
L19:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	if v54 != 0 {
		v40 = v53
		v42 = v54
		goto L16
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	goto L1
}
func F__ZN20Explain_table_access13print_explainEP18select_result_sinkhbjPKcbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v364 int64
	_ = v364
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v492 int32
	_ = v492
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v658 int64
	_ = v658
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 float64
	_ = v669
	var v671 float64
	_ = v671
	var v675 int64
	_ = v675
	var v680 int32
	_ = v680
	var v687 float64
	_ = v687
	var v692 float64
	_ = v692
	var v698 float64
	_ = v698
	var v706 float64
	_ = v706
	var v710 float64
	_ = v710
	var v713 float64
	_ = v713
	var v716 float64
	_ = v716
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v790 int32
	_ = v790
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v802 int32
	_ = v802
	var v813 int64
	_ = v813
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v824 int32
	_ = v824
	var v829 int64
	_ = v829
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v850 int32
	_ = v850
	var v859, v859__h uint64
	_, _ = v859, v859__h
	var v862 int32
	_ = v862
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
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
	var v898 int32
	_ = v898
	var v901 int32
	_ = v901
	var v907 int32
	_ = v907
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v925 int64
	_ = v925
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v958 int32
	_ = v958
	var v959 int64
	_ = v959
	var v962 int32
	_ = v962
	var v965 int32
	_ = v965
	var v967 int32
	_ = v967
	var v969 int32
	_ = v969
	var v975 int32
	_ = v975
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1008 int32
	_ = v1008
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1021 int32
	_ = v1021
	var v1024 int32
	_ = v1024
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1046 int32
	_ = v1046
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1057 int32
	_ = v1057
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1075 int32
	_ = v1075
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1080 int32
	_ = v1080
	var v1084 float64
	_ = v1084
	var v1085 int32
	_ = v1085
	var v1093 int32
	_ = v1093
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1109 int32
	_ = v1109
	var v1112 int32
	_ = v1112
	var v1118 int32
	_ = v1118
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1123 int32
	_ = v1123
	var v1132 int64
	_ = v1132
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1143 int32
	_ = v1143
	var v1144 int64
	_ = v1144
	var v1148 int64
	_ = v1148
	var v1152 float64
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1156 int64
	_ = v1156
	var v1159 int64
	_ = v1159
	var v1164 float64
	_ = v1164
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1182 int32
	_ = v1182
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1200 int32
	_ = v1200
	var v1203 int32
	_ = v1203
	var v1209 int32
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1214 int32
	_ = v1214
	var v1220 int32
	_ = v1220
	var v1226 int32
	_ = v1226
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1231 int32
	_ = v1231
	var v1244 int32
	_ = v1244
	var v1266 int32
	_ = v1266
	var v1268 int32
	_ = v1268
	var v1275 int32
	_ = v1275
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1292 int32
	_ = v1292
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1297 int32
	_ = v1297
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1314 int32
	_ = v1314
	var v1315 int32
	_ = v1315
	var v1316 int32
	_ = v1316
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1328 int32
	_ = v1328
	var v1329 int32
	_ = v1329
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1344 int32
	_ = v1344
	var v1345 int32
	_ = v1345
	var v1353 int32
	_ = v1353
	var v1355 int32
	_ = v1355
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1360 int32
	_ = v1360
	var v1361 int64
	_ = v1361
	var v1362 int32
	_ = v1362
	var v1370 int32
	_ = v1370
	var v1372 int32
	_ = v1372
	var v1402 int32
	_ = v1402
	var v1407 int32
	_ = v1407
	var v1415 int32
	_ = v1415
	var v1418 int32
	_ = v1418
	var v1421 int64
	_ = v1421
	var v1422 int64
	_ = v1422
	var v1424 int32
	_ = v1424
	var v1433 int32
	_ = v1433
	var v1434 int64
	_ = v1434
	var v1439 int32
	_ = v1439
	var v1443 int64
	_ = v1443
	var v1445 int32
	_ = v1445
	var v1458 int32
	_ = v1458
	var v1460 int32
	_ = v1460
	var v1468 int32
	_ = v1468
	var v1474 int32
	_ = v1474
	var v1477 int32
	_ = v1477
	var v1483 int32
	_ = v1483
	var v1492 int32
	_ = v1492
	var v1495 int32
	_ = v1495
	var v1522 int32
	_ = v1522
	var v1523 int32
	_ = v1523
	var v1524 int32
	_ = v1524
	var v1525 int32
	_ = v1525
	var v1530 int32
	_ = v1530
	var v1531 int32
	_ = v1531
	var v1532 int32
	_ = v1532
	var v1535 int32
	_ = v1535
	var v1536 int32
	_ = v1536
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1542 int32
	_ = v1542
	var v1548 int32
	_ = v1548
	var v1550 int32
	_ = v1550
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1556 int32
	_ = v1556
	var v1558 int32
	_ = v1558
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1564 int32
	_ = v1564
	var v1569 int32
	_ = v1569
	var v1570 int32
	_ = v1570
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1581 int32
	_ = v1581
	var v1582 int32
	_ = v1582
	var v1583 int32
	_ = v1583
	var v1586 int32
	_ = v1586
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1589 int32
	_ = v1589
	var v1590 int32
	_ = v1590
	var v1591 int32
	_ = v1591
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1596 int32
	_ = v1596
	var v1599 int32
	_ = v1599
	var v1600 int32
	_ = v1600
	var v1601 int32
	_ = v1601
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1608 int32
	_ = v1608
	var v1611 int32
	_ = v1611
	var v1612 int32
	_ = v1612
	var v1613 int32
	_ = v1613
	var v1614 int32
	_ = v1614
	var v1618 int32
	_ = v1618
	var v1624 int32
	_ = v1624
	var v1626 int32
	_ = v1626
	var v1628 int32
	_ = v1628
	var v1629 int32
	_ = v1629
	var v1632 int32
	_ = v1632
	var v1634 int32
	_ = v1634
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1640 int32
	_ = v1640
	var v1643 int32
	_ = v1643
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1648 int32
	_ = v1648
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1653 int32
	_ = v1653
	var v1654 int32
	_ = v1654
	var v1658 int32
	_ = v1658
	var v1664 int32
	_ = v1664
	var v1666 int32
	_ = v1666
	var v1668 int32
	_ = v1668
	var v1669 int32
	_ = v1669
	var v1672 int32
	_ = v1672
	var v1674 int32
	_ = v1674
	var v1676 int32
	_ = v1676
	var v1677 int32
	_ = v1677
	var v1680 int32
	_ = v1680
	var v1687 int32
	_ = v1687
	var v1690 int32
	_ = v1690
	var v1691 int32
	_ = v1691
	var v1694 int32
	_ = v1694
	var v1695 int32
	_ = v1695
	var v1698 int32
	_ = v1698
	var v1699 int32
	_ = v1699
	var v1700 int32
	_ = v1700
	var v1705 int32
	_ = v1705
	var v1706 int32
	_ = v1706
	var v1709 int32
	_ = v1709
	var v1710 int32
	_ = v1710
	var v1712 int32
	_ = v1712
	var v1713 int32
	_ = v1713
	var v1714 int32
	_ = v1714
	var v1715 int32
	_ = v1715
	var v1716 int32
	_ = v1716
	var v1728 int32
	_ = v1728
	var v1737 int32
	_ = v1737
	var v1738 int32
	_ = v1738
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1746 int32
	_ = v1746
	var v1747 int32
	_ = v1747
	var v1753 int32
	_ = v1753
	var v1754 int32
	_ = v1754
	var v1755 int32
	_ = v1755
	var v1757 int32
	_ = v1757
	var v1758 int32
	_ = v1758
	var v1759 int32
	_ = v1759
	var v1766 int32
	_ = v1766
	var v1767 int32
	_ = v1767
	var v1773 int32
	_ = v1773
	var v1776 int32
	_ = v1776
	var v1782 int32
	_ = v1782
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1787 int32
	_ = v1787
	var v1793 int32
	_ = v1793
	var v1794 int32
	_ = v1794
	var v1795 int32
	_ = v1795
	var v1796 int32
	_ = v1796
	var v1806 int32
	_ = v1806
	var v1807 int64
	_ = v1807
	var v1810 int32
	_ = v1810
	var v1813 int32
	_ = v1813
	var v1815 int32
	_ = v1815
	var v1817 int32
	_ = v1817
	var v1823 int32
	_ = v1823
	var v1843 int32
	_ = v1843
	var v1844 int64
	_ = v1844
	var v1847 int32
	_ = v1847
	var v1850 int32
	_ = v1850
	var v1852 int32
	_ = v1852
	var v1854 int32
	_ = v1854
	var v1860 int32
	_ = v1860
	var v1880 int32
	_ = v1880
	var v1881 int64
	_ = v1881
	var v1884 int32
	_ = v1884
	var v1887 int32
	_ = v1887
	var v1889 int32
	_ = v1889
	var v1891 int32
	_ = v1891
	var v1897 int32
	_ = v1897
	var v1917 int32
	_ = v1917
	var v1918 int64
	_ = v1918
	var v1921 int32
	_ = v1921
	var v1924 int32
	_ = v1924
	var v1926 int32
	_ = v1926
	var v1928 int32
	_ = v1928
	var v1934 int32
	_ = v1934
	var v1954 int32
	_ = v1954
	var v1955 int64
	_ = v1955
	var v1958 int32
	_ = v1958
	var v1961 int32
	_ = v1961
	var v1963 int32
	_ = v1963
	var v1965 int32
	_ = v1965
	var v1971 int32
	_ = v1971
	var v1991 int32
	_ = v1991
	var v1992 int64
	_ = v1992
	var v1995 int32
	_ = v1995
	var v1998 int32
	_ = v1998
	var v2000 int32
	_ = v2000
	var v2002 int32
	_ = v2002
	var v2008 int32
	_ = v2008
	var v2028 int32
	_ = v2028
	var v2029 int64
	_ = v2029
	var v2032 int32
	_ = v2032
	var v2035 int32
	_ = v2035
	var v2037 int32
	_ = v2037
	var v2039 int32
	_ = v2039
	var v2045 int32
	_ = v2045
	var v2065 int32
	_ = v2065
	var v2066 int64
	_ = v2066
	var v2069 int32
	_ = v2069
	var v2072 int32
	_ = v2072
	var v2074 int32
	_ = v2074
	var v2076 int32
	_ = v2076
	var v2082 int32
	_ = v2082
	var v2084 int32
	_ = v2084
	var v2087 int32
	_ = v2087
	var v2089 int32
	_ = v2089
	var v2091 int32
	_ = v2091
	var v2097 int32
	_ = v2097
	var v2098 int32
	_ = v2098
	var v2101 int32
	_ = v2101
	var v2103 int32
	_ = v2103
	var v2105 int32
	_ = v2105
	var v2111 int32
	_ = v2111
	var v2112 int32
	_ = v2112
	var v2115 int32
	_ = v2115
	var v2117 int32
	_ = v2117
	var v2119 int32
	_ = v2119
	var v2125 int32
	_ = v2125
	var v2126 int32
	_ = v2126
	var v2129 int32
	_ = v2129
	var v2131 int32
	_ = v2131
	var v2133 int32
	_ = v2133
	var v2139 int32
	_ = v2139
	var v2140 int32
	_ = v2140
	var v2143 int32
	_ = v2143
	var v2145 int32
	_ = v2145
	var v2147 int32
	_ = v2147
	var v2153 int32
	_ = v2153
	var v2154 int32
	_ = v2154
	var v2157 int32
	_ = v2157
	var v2159 int32
	_ = v2159
	var v2161 int32
	_ = v2161
	var v2167 int32
	_ = v2167
	var v2168 int32
	_ = v2168
	var v2171 int32
	_ = v2171
	var v2173 int32
	_ = v2173
	var v2175 int32
	_ = v2175
	var v2181 int32
	_ = v2181
	var v2182 int32
	_ = v2182
	var v2185 int32
	_ = v2185
	var v2187 int32
	_ = v2187
	var v2189 int32
	_ = v2189
	var v2195 int32
	_ = v2195
	v19 = m.G0
	v21 = v19 - int32(912)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 900, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v21 + int32(900)
	goto L1
L1:
	;
	v33 = F_alloc_root(m, v24, int32(84))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v33 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	v43 = F__ZN4ItemC2EP3THD(m, v33, v23)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 80, 4))) = int32(16281048)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(16280172)
	v48 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 74, 1))) = uint8(v48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 56, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 52, 4))) = int32(8761110)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 8))) = int64(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4))) = int32(18521900)
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 68, 2))))
	v62 = v60 | v48
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 68, 2))) = uint16(v62)
	goto L9
L8:
	;
	goto L9
L9:
	;
	goto L10
L10:
	;
	v66 = F_alloc_root(m, v24, int32(96))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v66 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L5
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	v74 = F__ZN4ItemC2EP3THD(m, v66, v23)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4))) = int32(18522012)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 88, 8))) = base.I64_extend_i32_s(l4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = int32(16267728)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(16266852)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = int32(11)
	goto L17
L16:
	;
	goto L17
L17:
	;
	goto L18
L18:
	;
	v89 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if v89 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L5
	} else {
		goto L22
	}
L21:
	;
	goto L19
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L23:
	;
	F__ZL8push_strP3THDP4ListI4ItemEPKc(m, v23, v21+int32(900), l5)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L5
	} else {
		goto L27
	}
L24:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = int32(0)
	goto L23
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = int32(18586424)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = v89
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v108
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v110 + int32(1)
	goto L23
L27:
	;
	F__ZL11push_stringP3THDP4ListI4ItemEP6String(m, v23, v21+int32(900), l0)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L5
	} else {
		goto L28
	}
L28:
	;
	if l2&int32(4) == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v162 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 828, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 812, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 832, 2))) = uint16(v162)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 820, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 816, 4))) = v21 + int32(834)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173<<(uint(int32(2))%32))), 18623664, 4)))
	goto L43
L30:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 1))))
	if v126 == int32(1) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	F__ZL11push_stringP3THDP4ListI4ItemEP6String(m, v23, v21+int32(900), l0+int32(56))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L5
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	goto L35
L34:
	;
	goto L29
L35:
	;
	v136 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v136 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L5
	} else {
		goto L39
	}
L38:
	;
	goto L36
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = int32(0)
	goto L29
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4))) = int32(18586424)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = v136
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v155
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v157 + int32(1)
	goto L29
L43:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4)))
	if v177 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	v2084 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))))
	if v2084 == int32(1) {
		goto L653
	} else {
		goto L654
	}
L45:
	;
	v2065 = int32(m.ExcTag)
	v2066 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v2069 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 832, 1))))
	if v2069 == int32(1) {
		goto L645
	} else {
		goto L646
	}
L46:
	;
	v243 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 740, 4))) = v243
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 724, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 744, 2))) = uint16(v243)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 732, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 728, 4))) = v21 + int32(746)
	goto L70
L47:
	;
	F__ZL8push_strP3THDP4ListI4ItemEPKc(m, v23, v21+int32(900), v176)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L45
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v186 = F_strlen(m, v176)
	mBase = m.M
	v187 = F__ZN6String6appendEPKcm(m, v21+int32(812), v176, v186)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L45
	} else {
		goto L51
	}
L50:
	;
	goto L46
L51:
	;
	v193 = F__ZN6String6appendEPKcm(m, v21+int32(812), int32(8529704), int32(7))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L45
	} else {
		goto L52
	}
L52:
	;
	goto L53
L53:
	;
	v196 = F_alloc_root(m, v24, int32(84))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v196 != 0 {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L45
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 816, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 820, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406108, 0, 4)))
	v208 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v196, v23, v204, v205, v207)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L45
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	goto L62
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 80, 4))) = int32(16355080)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = int32(16354200)
	goto L60
L62:
	;
	v216 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if v216 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L45
	} else {
		goto L66
	}
L65:
	;
	goto L63
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L67:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4))) = int32(0)
	goto L46
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4))) = v196
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4))) = int32(18586424)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v216
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v235
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v237 + int32(1)
	goto L46
L70:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	if v254 == int32(18586424) {
		goto L75
	} else {
		goto L76
	}
L71:
	;
	goto L44
L72:
	;
	v2028 = int32(m.ExcTag)
	v2029 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v2032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 744, 1))))
	if v2032 == int32(1) {
		goto L637
	} else {
		goto L638
	}
L73:
	;
	v292 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 652, 4))) = v292
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 636, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 656, 2))) = uint16(v292)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 644, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 640, 4))) = v21 + int32(658)
	goto L87
L74:
	;
	if v258 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L75:
	;
	goto L78
L76:
	;
	goto L77
L77:
	;
	F__ZL16push_string_listP3THDP4ListI4ItemER11String_listP6String(m, v23, v21+int32(900), l0+int32(252), v21+int32(724))
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L72
	} else {
		goto L83
	}
L78:
	;
	v258 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L72
	} else {
		goto L82
	}
L81:
	;
	goto L74
L82:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L83:
	;
	goto L73
L84:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4))) = int32(0)
	goto L73
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = int32(18586424)
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v258
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v285
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v287 + int32(1)
	goto L73
L87:
	;
	F__ZNK20Explain_table_access12fill_key_strEP6Stringb(m, l0, v21+int32(636), int32(0))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	goto L71
L89:
	;
	v1991 = int32(m.ExcTag)
	v1992 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v1995 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 656, 1))))
	if v1995 == int32(1) {
		goto L629
	} else {
		goto L630
	}
L90:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4)))
	if v308 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 644, 4)))
	if v415 != 0 {
		goto L126
	} else {
		goto L127
	}
L92:
	;
	v311 = int32(124)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 1))) = uint8(v311)
	v318 = F__ZN6String6appendEPKcm(m, v21+int32(636), v21+int32(4), int32(1))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L89
	} else {
		goto L93
	}
L93:
	;
	v320 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = v320
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v21 + int32(26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 2))) = uint16(v320)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 8))) = int64(274877906944)
	goto L96
L94:
	;
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))))
	if v397 != int32(1) {
		goto L91
	} else {
		goto L118
	}
L95:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 640, 4)))
	v385 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383+v342)), 0, 1))) = uint8(v385)
	if v337 != 0 {
		goto L115
	} else {
		goto L116
	}
L96:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	F__ZN20Explain_quick_select9print_keyEP6String(m, v332, v21+int32(4))
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v357 != 0 {
		goto L94
	} else {
		goto L114
	}
L98:
	;
	v363 = int32(m.ExcTag)
	v364 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))))
	if v367 == int32(1) {
		goto L106
	} else {
		goto L107
	}
L99:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	if v337 == int32(0) {
		goto L94
	} else {
		goto L100
	}
L100:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 644, 4)))
	v342 = v341 + v337
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 648, 4)))
	if base.Ui32(v342) < base.Ui32(v343) {
		goto L95
	} else {
		goto L101
	}
L101:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 652, 4)))
	if base.Ui32(v345) <= base.Ui32(int32(4095)) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v351 = v345<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 652, 4))) = v351
	v353 = v351
	goto L104
L103:
	;
	v353 = v345
	goto L104
L104:
	;
	v357 = F__ZN13Binary_string11realloc_rawEm(m, v21+int32(640), v353+v342)
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L98
	} else {
		goto L105
	}
L105:
	;
	goto L97
L106:
	;
	v370 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))) = uint8(v370)
	goto L109
L107:
	;
	goto L108
L108:
	;
	{
		m.ExcTag = uint32(v363)
		m.ExcVals[0] = uint64(v364)
		m.ExcPending = 1
	}
	goto L89
L109:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	F_my_free(m, v372)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	goto L108
L111:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L89
	} else {
		goto L113
	}
L112:
	;
	goto L110
L113:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L114:
	;
	goto L95
L115:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 640, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 644, 4)))
	base.MemoryCopy(m, v387+v388, v340, v337)
	goto L117
L116:
	;
	goto L117
L117:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 644, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 644, 4))) = v391 + v337
	goto L94
L118:
	;
	v400 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))) = uint8(v400)
	goto L119
L119:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	F_my_free(m, v402)
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	goto L91
L121:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		goto L89
	} else {
		goto L123
	}
L122:
	;
	goto L120
L123:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L124:
	;
	v492 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 564, 4))) = v492
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 548, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 568, 2))) = uint16(v492)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 556, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v21 + int32(570)
	goto L154
L125:
	;
	if v418 != 0 {
		goto L142
	} else {
		goto L143
	}
L126:
	;
	goto L129
L127:
	;
	goto L128
L128:
	;
	goto L134
L129:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v418 = F_alloc_root(m, v416, int32(84))
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L89
	} else {
		goto L133
	}
L132:
	;
	goto L125
L133:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L134:
	;
	v427 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	if v427 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L136:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L89
	} else {
		goto L138
	}
L137:
	;
	goto L135
L138:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L139:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4))) = int32(0)
	goto L124
L140:
	;
	goto L141
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 4, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4))) = int32(18586424)
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 4))) = v427
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v446
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v448 + int32(1)
	goto L124
L142:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 640, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 644, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406108, 0, 4)))
	v456 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v418, v23, v452, v453, v455)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L89
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	goto L146
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 80, 4))) = int32(16355080)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4))) = int32(16354200)
	goto L144
L146:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v465 = F_alloc_root(m, v463, int32(8))
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	if v465 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L148:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L89
	} else {
		goto L150
	}
L149:
	;
	goto L147
L150:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L151:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 4))) = int32(0)
	goto L124
L152:
	;
	goto L153
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 4, 4))) = v418
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 4))) = int32(18586424)
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 4))) = v465
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v484
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v486 + int32(1)
	goto L124
L154:
	;
	F__ZNK20Explain_table_access16fill_key_len_strEP6Stringb(m, l0, v21+int32(548), int32(0))
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	goto L88
L156:
	;
	v1954 = int32(m.ExcTag)
	v1955 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v1958 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 568, 1))))
	if v1958 == int32(1) {
		goto L621
	} else {
		goto L622
	}
L157:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 556, 4)))
	if v508 != 0 {
		goto L160
	} else {
		goto L161
	}
L158:
	;
	v585 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 476, 4))) = v585
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 460, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 480, 2))) = uint16(v585)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 468, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 464, 4))) = v21 + int32(482)
	goto L188
L159:
	;
	if v511 != 0 {
		goto L176
	} else {
		goto L177
	}
L160:
	;
	goto L163
L161:
	;
	goto L162
L162:
	;
	goto L168
L163:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v511 = F_alloc_root(m, v509, int32(84))
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L156
	} else {
		goto L167
	}
L166:
	;
	goto L159
L167:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L168:
	;
	v520 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	if v520 == int32(0) {
		goto L173
	} else {
		goto L174
	}
L170:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L156
	} else {
		goto L172
	}
L171:
	;
	goto L169
L172:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L173:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 4))) = int32(0)
	goto L158
L174:
	;
	goto L175
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 4, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4))) = int32(18586424)
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 4))) = v520
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v539
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v541 + int32(1)
	goto L158
L176:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 556, 4)))
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406108, 0, 4)))
	v549 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v511, v23, v545, v546, v548)
	mBase = m.M
	v550 = m.ExcPending
	if v550 != 0 {
		goto L156
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	goto L180
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 80, 4))) = int32(16355080)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 4))) = int32(16354200)
	goto L178
L180:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v558 = F_alloc_root(m, v556, int32(8))
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	if v558 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L182:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L156
	} else {
		goto L184
	}
L183:
	;
	goto L181
L184:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L185:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 4))) = int32(0)
	goto L158
L186:
	;
	goto L187
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 4, 4))) = v511
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 4))) = int32(18586424)
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 4))) = v558
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v577
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v579 + int32(1)
	goto L158
L188:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	if v596 == int32(18586424) {
		goto L192
	} else {
		goto L193
	}
L189:
	;
	goto L155
L190:
	;
	v1917 = int32(m.ExcTag)
	v1918 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v1921 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 480, 1))))
	if v1921 == int32(1) {
		goto L613
	} else {
		goto L614
	}
L191:
	;
	v642 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 388, 4))) = v642
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 372, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 2))) = uint16(v642)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 380, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 376, 4))) = v21 + int32(394)
	goto L208
L192:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	if v599 == int32(9) {
		goto L195
	} else {
		goto L196
	}
L193:
	;
	goto L194
L194:
	;
	F__ZL16push_string_listP3THDP4ListI4ItemER11String_listP6String(m, v23, v21+int32(900), l0+int32(324), v21+int32(460))
	mBase = m.M
	v640 = m.ExcPending
	if v640 != 0 {
		goto L190
	} else {
		goto L207
	}
L195:
	;
	F__ZL8push_strP3THDP4ListI4ItemEPKc(m, v23, v21+int32(900), int32(8953159))
	mBase = m.M
	v606 = m.ExcPending
	if v606 != 0 {
		goto L190
	} else {
		goto L198
	}
L196:
	;
	goto L197
L197:
	;
	goto L199
L198:
	;
	goto L191
L199:
	;
	v608 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		goto L201
	} else {
		goto L202
	}
L200:
	;
	if v608 == int32(0) {
		goto L204
	} else {
		goto L205
	}
L201:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L190
	} else {
		goto L203
	}
L202:
	;
	goto L200
L203:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L204:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4))) = int32(0)
	goto L191
L205:
	;
	goto L206
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 4, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 4))) = int32(18586424)
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 0, 4))) = v608
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v627
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v629 + int32(1)
	goto L191
L207:
	;
	goto L191
L208:
	;
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 1))))
	if v653 == int32(1) {
		goto L213
	} else {
		goto L214
	}
L209:
	;
	goto L189
L210:
	;
	v1880 = int32(m.ExcTag)
	v1881 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v1884 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 1))))
	if v1884 == int32(1) {
		goto L605
	} else {
		goto L606
	}
L211:
	;
	v802 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 300, 4))) = v802
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 284, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 304, 2))) = uint16(v802)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 288, 4))) = v21 + int32(306)
	goto L266
L212:
	;
	if v728 != 0 {
		goto L254
	} else {
		goto L255
	}
L213:
	;
	v657 = v21 + int32(376)
	v658 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 8)))
	v659 = F__ZN13Binary_string16append_ulonglongEy(m, v657, v658)
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L210
	} else {
		goto L216
	}
L214:
	;
	goto L215
L215:
	;
	goto L246
L216:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4)))
	if v661 != 0 {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v666 = F__ZN6String6appendEPKcm(m, v21+int32(372), int32(8897846), int32(2))
	mBase = m.M
	v667 = m.ExcPending
	if v667 != 0 {
		goto L210
	} else {
		goto L220
	}
L218:
	;
	goto L219
L219:
	;
	goto L241
L220:
	;
	goto L221
L221:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4)))
	v669 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 16, 8)))
	v671 = base.F64_mul(v669, float64(100))
	v675 = base.I64_reinterpret_f64(v671)
	v680 = base.I32_wrap_i64(int64(base.Ui64(v675)>>(uint(int64(52))%64))) & int32(2047)
	if base.Ui32(v680) <= base.Ui32(int32(1074)) {
		goto L225
	} else {
		goto L226
	}
L222:
	;
	v718 = F__ZN13Binary_string16append_ulonglongEy(m, v657, base.I64_trunc_sat_f64_u(v716))
	mBase = m.M
	v719 = m.ExcPending
	if v719 != 0 {
		goto L210
	} else {
		goto L239
	}
L224:
	;
	goto L222
L225:
	;
	if base.Ui32(v680) <= base.Ui32(int32(1021)) {
		goto L228
	} else {
		goto L229
	}
L226:
	;
	v713 = v671
	goto L227
L227:
	;
	v716 = v713
	goto L224
L228:
	;
	v716 = base.F64_mul(v671, float64(0))
	goto L224
L229:
	;
	goto L230
L230:
	;
	v687 = base.F64_abs(v671)
	v692 = base.F64_sub(base.F64_add(base.F64_add(v687, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), v687)
	if base.F64_gt(v692, float64(0.5)) != 0 {
		goto L232
	} else {
		goto L233
	}
L231:
	;
	if v675 < int64(0) {
		goto L236
	} else {
		goto L237
	}
L232:
	;
	v706 = base.F64_add(base.F64_add(v687, v692), float64(-1))
	goto L231
L233:
	;
	goto L234
L234:
	;
	v698 = base.F64_add(v687, v692)
	if base.F64_le(v692, float64(-0.5)) == int32(0) {
		v706 = v698
		goto L231
	} else {
		goto L235
	}
L235:
	;
	v706 = base.F64_add(v698, float64(1))
	goto L231
L236:
	;
	v710 = base.F64_neg(v706)
	goto L238
L237:
	;
	v710 = v706
	goto L238
L238:
	;
	v713 = v710
	goto L227
L239:
	;
	v724 = F__ZN6String6appendEPKcm(m, v21+int32(372), int32(8897155), int32(2))
	mBase = m.M
	v725 = m.ExcPending
	if v725 != 0 {
		goto L210
	} else {
		goto L240
	}
L240:
	;
	goto L219
L241:
	;
	v728 = F_alloc_root(m, v24, int32(84))
	mBase = m.M
	v729 = m.ExcPending
	if v729 != 0 {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L210
	} else {
		goto L245
	}
L244:
	;
	goto L212
L245:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L246:
	;
	v737 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v738 = m.ExcPending
	if v738 != 0 {
		goto L248
	} else {
		goto L249
	}
L247:
	;
	if v737 == int32(0) {
		goto L251
	} else {
		goto L252
	}
L248:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v744 = m.ExcPending
	if v744 != 0 {
		goto L210
	} else {
		goto L250
	}
L249:
	;
	goto L247
L250:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L251:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v747)), 0, 4))) = int32(0)
	goto L211
L252:
	;
	goto L253
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 4, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 0, 4))) = int32(18586424)
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 0, 4))) = v737
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v756
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v758 + int32(1)
	goto L211
L254:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 376, 4)))
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 380, 4)))
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406108, 0, 4)))
	v766 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v728, v23, v762, v763, v765)
	mBase = m.M
	v767 = m.ExcPending
	if v767 != 0 {
		goto L210
	} else {
		goto L257
	}
L255:
	;
	goto L256
L256:
	;
	goto L258
L257:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 80, 4))) = int32(16355080)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 0, 4))) = int32(16354200)
	goto L256
L258:
	;
	v774 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v775 = m.ExcPending
	if v775 != 0 {
		goto L260
	} else {
		goto L261
	}
L259:
	;
	if v774 == int32(0) {
		goto L263
	} else {
		goto L264
	}
L260:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v781 = m.ExcPending
	if v781 != 0 {
		goto L210
	} else {
		goto L262
	}
L261:
	;
	goto L259
L262:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L263:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 0, 4))) = int32(0)
	goto L211
L264:
	;
	goto L265
L265:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 4, 4))) = v728
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 4))) = int32(18586424)
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 0, 4))) = v774
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v793
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v795 + int32(1)
	goto L211
L266:
	;
	if l3 != 0 {
		goto L273
	} else {
		goto L274
	}
L267:
	;
	goto L209
L268:
	;
	v1843 = int32(m.ExcTag)
	v1844 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v1847 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 304, 1))))
	if v1847 == int32(1) {
		goto L597
	} else {
		goto L598
	}
L269:
	;
	v1244 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = v1244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 2))) = uint16(v1244)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 8))) = int64(1099511627776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v21 + int32(26)
	goto L415
L270:
	;
	v1046 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 265, 1))))
	if v1046 == int32(1) {
		goto L353
	} else {
		goto L354
	}
L271:
	;
	if v817 == int32(0) {
		goto L348
	} else {
		goto L349
	}
L272:
	;
	v829 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 8)))
	goto L283
L273:
	;
	v813 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 8)))
	if v813 != int64(0) {
		goto L272
	} else {
		goto L276
	}
L274:
	;
	goto L275
L275:
	;
	if l2&int32(2) == int32(0) {
		goto L269
	} else {
		goto L282
	}
L276:
	;
	goto L277
L277:
	;
	v817 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v818 = m.ExcPending
	if v818 != 0 {
		goto L279
	} else {
		goto L280
	}
L279:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v824 = m.ExcPending
	if v824 != 0 {
		goto L268
	} else {
		goto L281
	}
L280:
	;
	goto L271
L281:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L282:
	;
	goto L270
L283:
	;
	v831 = F_alloc_root(m, v24, int32(96))
	mBase = m.M
	v832 = m.ExcPending
	if v832 != 0 {
		goto L285
	} else {
		goto L286
	}
L284:
	;
	if v831 != 0 {
		goto L288
	} else {
		goto L289
	}
L285:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v838 = m.ExcPending
	if v838 != 0 {
		goto L268
	} else {
		goto L287
	}
L286:
	;
	goto L284
L287:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L288:
	;
	v839 = F__ZN4ItemC2EP3THD(m, v831, v23)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 12, 4))) = int32(18522012)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 88, 8))) = base.F64_div(base.F64_convert_i64_u(v829), base.F64_convert_i64_u(v813))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 84, 4))) = int32(0)
	v850 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 8, 2))) = uint16(v850)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 80, 4))) = int32(16271500)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 0, 4))) = int32(16270624)
	goto L290
L289:
	;
	goto L290
L290:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = int32(18521900)
	v859, v859__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v21, int32(8), v859, v859__h)
	v862 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 2))) = uint16(v862)
	goto L292
L291:
	;
	goto L333
L292:
	;
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 0, 4)))
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 148, 4)))
	v868 = m.T0[v867].(func(*base.Module, int32, int32) int32)(m, v831, v21+int32(4))
	mBase = m.M
	v869 = m.ExcPending
	if v869 != 0 {
		goto L294
	} else {
		goto L295
	}
L293:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 80, 4))) = int32(16355080)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 0, 4))) = int32(16354200)
	goto L291
L294:
	;
	v958 = int32(m.ExcTag)
	v959 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v962 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))))
	if v962 == int32(1) {
		goto L325
	} else {
		goto L326
	}
L295:
	;
	v871 = v21 + int32(288)
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 8, 4)))
	if v872 == int32(0) {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4)))
	if v907 != 0 {
		goto L309
	} else {
		goto L310
	}
L297:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 4, 4)))
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4)))
	v877 = v876 + v872
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 296, 4)))
	if base.Ui32(v878) <= base.Ui32(v877) {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 300, 4)))
	if base.Ui32(v880) <= base.Ui32(int32(4095)) {
		goto L301
	} else {
		goto L302
	}
L299:
	;
	goto L300
L300:
	;
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 288, 4)))
	v895 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+v877)), 0, 1))) = uint8(v895)
	if v872 != 0 {
		goto L306
	} else {
		goto L307
	}
L301:
	;
	v886 = v880<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 300, 4))) = v886
	v888 = v886
	goto L303
L302:
	;
	v888 = v880
	goto L303
L303:
	;
	v890 = F__ZN13Binary_string11realloc_rawEm(m, v871, v888+v877)
	mBase = m.M
	v891 = m.ExcPending
	if v891 != 0 {
		goto L294
	} else {
		goto L304
	}
L304:
	;
	if v890 != 0 {
		goto L296
	} else {
		goto L305
	}
L305:
	;
	goto L300
L306:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 288, 4)))
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4)))
	base.MemoryCopy(m, v897+v898, v875, v872)
	goto L308
L307:
	;
	goto L308
L308:
	;
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4))) = v901 + v872
	goto L296
L309:
	;
	v912 = F__ZN6String6appendEPKcm(m, v21+int32(284), int32(8897846), int32(2))
	mBase = m.M
	v913 = m.ExcPending
	if v913 != 0 {
		goto L294
	} else {
		goto L312
	}
L310:
	;
	goto L311
L311:
	;
	goto L318
L312:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4)))
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 24, 4)))
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 40, 4)))
	if v916 != 0 {
		goto L313
	} else {
		goto L314
	}
L313:
	;
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 44, 4)))
	v925 = base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v917), base.F64_convert_i32_u(v916)), float64(100)))
	goto L315
L314:
	;
	v925 = int64(0)
	goto L315
L315:
	;
	v926 = F__ZN13Binary_string16append_ulonglongEy(m, v871, v925)
	mBase = m.M
	v927 = m.ExcPending
	if v927 != 0 {
		goto L294
	} else {
		goto L316
	}
L316:
	;
	v932 = F__ZN6String6appendEPKcm(m, v21+int32(284), int32(8897155), int32(2))
	mBase = m.M
	v933 = m.ExcPending
	if v933 != 0 {
		goto L294
	} else {
		goto L317
	}
L317:
	;
	goto L311
L318:
	;
	v937 = F_alloc_root(m, v24, int32(84))
	mBase = m.M
	v938 = m.ExcPending
	if v938 != 0 {
		goto L320
	} else {
		goto L321
	}
L319:
	;
	if v937 == int32(0) {
		goto L291
	} else {
		goto L323
	}
L320:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v944 = m.ExcPending
	if v944 != 0 {
		goto L294
	} else {
		goto L322
	}
L321:
	;
	goto L319
L322:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L323:
	;
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 288, 4)))
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4)))
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406108, 0, 4)))
	v951 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v937, v23, v947, v948, v950)
	mBase = m.M
	v952 = m.ExcPending
	if v952 != 0 {
		goto L294
	} else {
		goto L324
	}
L324:
	;
	goto L293
L325:
	;
	v965 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))) = uint8(v965)
	goto L328
L326:
	;
	goto L327
L327:
	;
	{
		m.ExcTag = uint32(v958)
		m.ExcVals[0] = uint64(v959)
		m.ExcPending = 1
	}
	goto L268
L328:
	;
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	F_my_free(m, v967)
	mBase = m.M
	v969 = m.ExcPending
	if v969 != 0 {
		goto L330
	} else {
		goto L331
	}
L329:
	;
	goto L327
L330:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v975 = m.ExcPending
	if v975 != 0 {
		goto L268
	} else {
		goto L332
	}
L331:
	;
	goto L329
L332:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L333:
	;
	v983 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v984 = m.ExcPending
	if v984 != 0 {
		goto L335
	} else {
		goto L336
	}
L334:
	;
	if v983 == int32(0) {
		goto L339
	} else {
		goto L340
	}
L335:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v990 = m.ExcPending
	if v990 != 0 {
		goto L268
	} else {
		goto L337
	}
L336:
	;
	goto L334
L337:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L338:
	;
	v1008 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))))
	if v1008 != int32(1) {
		goto L270
	} else {
		goto L342
	}
L339:
	;
	v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 0, 4))) = int32(0)
	goto L338
L340:
	;
	goto L341
L341:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 4, 4))) = v937
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 0, 4))) = int32(18586424)
	v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v999)), 0, 4))) = v983
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v1002
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v1004 + int32(1)
	goto L338
L342:
	;
	v1011 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))) = uint8(v1011)
	goto L343
L343:
	;
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	F_my_free(m, v1013)
	mBase = m.M
	v1015 = m.ExcPending
	if v1015 != 0 {
		goto L345
	} else {
		goto L346
	}
L345:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1021 = m.ExcPending
	if v1021 != 0 {
		goto L268
	} else {
		goto L347
	}
L346:
	;
	goto L270
L347:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L348:
	;
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 0, 4))) = int32(0)
	goto L270
L349:
	;
	goto L350
L350:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 4, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 0, 4))) = int32(18586424)
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 4))) = v817
	v1032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1032)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v1033
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v1035 + int32(1)
	goto L270
L351:
	;
	if l3 == int32(0) {
		goto L269
	} else {
		goto L380
	}
L352:
	;
	if v1050 != 0 {
		goto L369
	} else {
		goto L370
	}
L353:
	;
	goto L356
L354:
	;
	goto L355
L355:
	;
	goto L361
L356:
	;
	v1050 = F_alloc_root(m, v24, int32(96))
	mBase = m.M
	v1051 = m.ExcPending
	if v1051 != 0 {
		goto L358
	} else {
		goto L359
	}
L358:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1057 = m.ExcPending
	if v1057 != 0 {
		goto L268
	} else {
		goto L360
	}
L359:
	;
	goto L352
L360:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L361:
	;
	v1059 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v1060 = m.ExcPending
	if v1060 != 0 {
		goto L363
	} else {
		goto L364
	}
L362:
	;
	if v1059 == int32(0) {
		goto L366
	} else {
		goto L367
	}
L363:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1066 = m.ExcPending
	if v1066 != 0 {
		goto L268
	} else {
		goto L365
	}
L364:
	;
	goto L362
L365:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L366:
	;
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1069)), 0, 4))) = int32(0)
	goto L351
L367:
	;
	goto L368
L368:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 4, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 4))) = int32(18586424)
	v1075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075)), 0, 4))) = v1059
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v1078
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v1080 + int32(1)
	goto L351
L369:
	;
	v1084 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8)))
	v1085 = F__ZN4ItemC2EP3THD(m, v1050, v23)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 12, 4))) = int32(18522012)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 88, 8))) = v1084
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 84, 4))) = int32(0)
	v1093 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 8, 2))) = uint16(v1093)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 80, 4))) = int32(16271500)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 0, 4))) = int32(16270624)
	goto L371
L370:
	;
	goto L371
L371:
	;
	goto L372
L372:
	;
	v1102 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v1103 = m.ExcPending
	if v1103 != 0 {
		goto L374
	} else {
		goto L375
	}
L373:
	;
	if v1102 == int32(0) {
		goto L377
	} else {
		goto L378
	}
L374:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1109 = m.ExcPending
	if v1109 != 0 {
		goto L268
	} else {
		goto L376
	}
L375:
	;
	goto L373
L376:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L377:
	;
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 0, 4))) = int32(0)
	goto L351
L378:
	;
	goto L379
L379:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102)), 4, 4))) = v1050
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102)), 0, 4))) = int32(18586424)
	v1118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 0, 4))) = v1102
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v1121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v1121
	v1123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v1123 + int32(1)
	goto L351
L380:
	;
	v1132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 8)))
	if v1132 == int64(0) {
		goto L382
	} else {
		goto L383
	}
L381:
	;
	if v1136 == int32(0) {
		goto L412
	} else {
		goto L413
	}
L382:
	;
	goto L385
L383:
	;
	goto L384
L384:
	;
	v1144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 8)))
	if v1144 == int64(0) {
		goto L390
	} else {
		goto L391
	}
L385:
	;
	v1136 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v1137 = m.ExcPending
	if v1137 != 0 {
		goto L387
	} else {
		goto L388
	}
L387:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1143 = m.ExcPending
	if v1143 != 0 {
		goto L268
	} else {
		goto L389
	}
L388:
	;
	goto L381
L389:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L390:
	;
	v1152 = float64(1)
	goto L392
L391:
	;
	v1148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 8)))
	v1152 = base.F64_div(base.F64_convert_i64_u(v1148), base.F64_convert_i64_u(v1144))
	goto L392
L392:
	;
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	if v1153 == int32(0) {
		v1164 = v1152
		goto L393
	} else {
		goto L394
	}
L393:
	;
	goto L396
L394:
	;
	v1156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8)))
	if v1156 == int64(0) {
		v1164 = v1152
		goto L393
	} else {
		goto L395
	}
L395:
	;
	v1159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
	v1164 = base.F64_mul(v1152, base.F64_div(base.F64_convert_i64_u(v1159), base.F64_convert_i64_u(v1156)))
	goto L393
L396:
	;
	v1167 = F_alloc_root(m, v24, int32(96))
	mBase = m.M
	v1168 = m.ExcPending
	if v1168 != 0 {
		goto L398
	} else {
		goto L399
	}
L397:
	;
	if v1167 != 0 {
		goto L401
	} else {
		goto L402
	}
L398:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1174 = m.ExcPending
	if v1174 != 0 {
		goto L268
	} else {
		goto L400
	}
L399:
	;
	goto L397
L400:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L401:
	;
	v1175 = F__ZN4ItemC2EP3THD(m, v1167, v23)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 84, 4))) = int32(0)
	v1182 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 8, 2))) = uint16(v1182)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 88, 8))) = base.F64_mul(v1164, float64(100))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 80, 4))) = int32(16271500)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 0, 4))) = int32(16270624)
	goto L403
L402:
	;
	goto L403
L403:
	;
	goto L404
L404:
	;
	v1193 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v1194 = m.ExcPending
	if v1194 != 0 {
		goto L406
	} else {
		goto L407
	}
L405:
	;
	if v1193 == int32(0) {
		goto L409
	} else {
		goto L410
	}
L406:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1200 = m.ExcPending
	if v1200 != 0 {
		goto L268
	} else {
		goto L408
	}
L407:
	;
	goto L405
L408:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L409:
	;
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203)), 0, 4))) = int32(0)
	goto L269
L410:
	;
	goto L411
L411:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1193)), 4, 4))) = v1167
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1193)), 0, 4))) = int32(18586424)
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 0, 4))) = v1193
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v1212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1211)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v1212
	v1214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v1214 + int32(1)
	goto L269
L412:
	;
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1220)), 0, 4))) = int32(0)
	goto L269
L413:
	;
	goto L414
L414:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136)), 4, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136)), 0, 4))) = int32(18586424)
	v1226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 0, 4))) = v1136
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v1229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1228)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v1229
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v1231 + int32(1)
	goto L269
L415:
	;
	v1266 = v1244
	v1268 = int32(1)
	goto L421
L416:
	;
	goto L267
L417:
	;
	v1806 = int32(m.ExcTag)
	v1807 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v1810 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))))
	if v1810 == int32(1) {
		goto L589
	} else {
		goto L590
	}
L418:
	;
	goto L570
L419:
	;
	v1743 = F__ZN6String6appendEPKcm(m, v21+int32(4), int32(8529932), int32(18))
	mBase = m.M
	v1744 = m.ExcPending
	if v1744 != 0 {
		goto L417
	} else {
		goto L569
	}
L420:
	;
	v1737 = F__ZN6String6appendEPKcm(m, v21+int32(4), int32(8928275), int32(2))
	mBase = m.M
	v1738 = m.ExcPending
	if v1738 != 0 {
		goto L417
	} else {
		goto L568
	}
L421:
	;
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	if v1275 <= v1266 {
		goto L424
	} else {
		goto L425
	}
L422:
	;
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4)))
	if v1728 == int32(0) {
		goto L418
	} else {
		goto L566
	}
L423:
	;
	goto L422
L424:
	;
	if l6 != 0 {
		goto L427
	} else {
		goto L428
	}
L425:
	;
	goto L426
L426:
	;
	if v1268&int32(1) == int32(0) {
		goto L445
	} else {
		goto L446
	}
L427:
	;
	if v1268&int32(1) == int32(0) {
		goto L430
	} else {
		goto L431
	}
L428:
	;
	v1294 = v1268
	goto L429
L429:
	;
	if l7 == int32(0) {
		goto L435
	} else {
		goto L436
	}
L430:
	;
	v1285 = F__ZN6String6appendEPKcm(m, v21+int32(4), int32(8928275), int32(2))
	mBase = m.M
	v1286 = m.ExcPending
	if v1286 != 0 {
		goto L417
	} else {
		goto L433
	}
L431:
	;
	goto L432
L432:
	;
	v1292 = F__ZN6String6appendEPKcm(m, v21+int32(4), int32(8412134), int32(15))
	mBase = m.M
	v1293 = m.ExcPending
	if v1293 != 0 {
		goto L417
	} else {
		goto L434
	}
L433:
	;
	goto L432
L434:
	;
	v1294 = int32(0)
	goto L429
L435:
	;
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4)))
	if v1297 == int32(0) {
		goto L423
	} else {
		goto L438
	}
L436:
	;
	goto L437
L437:
	;
	if v1294&int32(1) == int32(0) {
		goto L439
	} else {
		goto L440
	}
L438:
	;
	goto L437
L439:
	;
	v1308 = F__ZN6String6appendEPKcm(m, v21+int32(4), int32(8928275), int32(2))
	mBase = m.M
	v1309 = m.ExcPending
	if v1309 != 0 {
		goto L417
	} else {
		goto L442
	}
L440:
	;
	goto L441
L441:
	;
	v1314 = F__ZN6String6appendEPKcm(m, v21+int32(4), int32(8441100), int32(14))
	mBase = m.M
	v1315 = m.ExcPending
	if v1315 != 0 {
		goto L417
	} else {
		goto L443
	}
L442:
	;
	goto L441
L443:
	;
	v1316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4)))
	if v1316 != 0 {
		goto L420
	} else {
		goto L444
	}
L444:
	;
	goto L418
L445:
	;
	v1325 = F__ZN6String6appendEPKcm(m, v21+int32(4), int32(8928275), int32(2))
	mBase = m.M
	v1326 = m.ExcPending
	if v1326 != 0 {
		goto L417
	} else {
		goto L448
	}
L446:
	;
	goto L447
L447:
	;
	v1328 = v21 + int32(4)
	v1329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1329+v1266<<(uint(int32(2))%32))), 0, 4)))
	v1334 = m.G0
	v1336 = v1334 - int32(32)
	m.G0 = v1336
	switch v1333 - int32(3) {
	case 0:
		goto L457
	case 1:
		goto L456
	default:
		goto L450
	case 13:
		goto L452
	case 14:
		goto L455
	case 19:
		goto L453
	case 20:
		goto L454
	case 24:
		goto L451
	}
L448:
	;
	goto L447
L449:
	;
	m.G0 = v1336 + int32(32)
	v1266 = v1266 + int32(1)
	v1268 = int32(0)
	goto L421
L450:
	;
	v1712 = v1333 << (uint(int32(3)) % 32)
	v1713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1712)), 16951008, 4)))
	v1714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1712)), 16951012, 4)))
	v1715 = F__ZN6String6appendEPKcm(m, v1328, v1713, v1714)
	mBase = m.M
	v1716 = m.ExcPending
	if v1716 != 0 {
		goto L417
	} else {
		goto L565
	}
L451:
	;
	v1709 = F__ZN6String6appendEPKcm(m, v1328, int32(8643067), int32(26))
	mBase = m.M
	v1710 = m.ExcPending
	if v1710 != 0 {
		goto L417
	} else {
		goto L564
	}
L452:
	;
	v1698 = F__ZN6String6appendEPKcm(m, v1328, int32(8417945), int32(24))
	mBase = m.M
	v1699 = m.ExcPending
	if v1699 != 0 {
		goto L417
	} else {
		goto L561
	}
L453:
	;
	v1643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if v1643 != 0 {
		goto L542
	} else {
		goto L543
	}
L454:
	;
	v1569 = F__ZN6String6appendEPKcm(m, v1328, int32(8533890), int32(17))
	mBase = m.M
	v1570 = m.ExcPending
	if v1570 != 0 {
		goto L417
	} else {
		goto L515
	}
L455:
	;
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v1532 == int32(0) {
		goto L449
	} else {
		goto L503
	}
L456:
	;
	v1358 = F__ZN6String6appendEPKcm(m, v1328, int32(8421798), int32(44))
	mBase = m.M
	v1359 = m.ExcPending
	if v1359 != 0 {
		goto L417
	} else {
		goto L464
	}
L457:
	;
	v1342 = F__ZN6String6appendEPKcm(m, v1328, int32(8922406), int32(6))
	mBase = m.M
	v1343 = m.ExcPending
	if v1343 != 0 {
		goto L417
	} else {
		goto L458
	}
L458:
	;
	v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1344)), 0, 4)))
	if int32(1)<<(uint(v1345)%32)&int32(137) != 0 {
		goto L459
	} else {
		goto L460
	}
L459:
	;
	v1353 = base.B2i32(base.Ui32(v1345) <= base.Ui32(int32(7)))
	goto L461
L460:
	;
	v1353 = int32(0)
	goto L461
L461:
	;
	if v1353 != 0 {
		goto L449
	} else {
		goto L462
	}
L462:
	;
	F__ZN20Explain_quick_select21print_extra_recursiveEP6String(m, v1344, v1328)
	mBase = m.M
	v1355 = m.ExcPending
	if v1355 != 0 {
		goto L417
	} else {
		goto L463
	}
L463:
	;
	goto L449
L464:
	;
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
	v1361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 16, 8)))
	v1362 = int32(16)
	v1370 = m.G0
	v1372 = v1370 - int32(80)
	goto L468
L465:
	;
	v1522 = F_strlen(m, v1336)
	mBase = m.M
	v1523 = F__ZN6String6appendEPKcm(m, v1328, v1336, v1522)
	mBase = m.M
	v1524 = m.ExcPending
	if v1524 != 0 {
		goto L417
	} else {
		goto L501
	}
L466:
	;
	if v1361 == int64(0) {
		goto L477
	} else {
		goto L478
	}
L468:
	;
	goto L469
L469:
	;
	goto L466
L477:
	;
	v1402 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1336)), 0, 2))) = uint16(v1402)
	goto L465
L478:
	;
	goto L479
L479:
	;
	v1407 = int32(9692512)
	goto L480
L480:
	;
	goto L482
L482:
	;
	goto L484
L484:
	;
	goto L485
L485:
	;
	v1415 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 64, 1))) = uint8(v1415)
	v1418 = v1372 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v1361) {
		goto L486
	} else {
		goto L487
	}
L486:
	;
	v1421 = base.I64_extend_i32_u(v1362)
	v1422 = v1361
	v1424 = v1418
	goto L489
L487:
	;
	v1443 = v1361
	v1445 = v1418
	goto L488
L488:
	;
	v1458 = base.I32_wrap_i64(v1443)
	v1460 = v1445 + int32(1)
	goto L492
L489:
	;
	v1433 = v1424 - int32(1)
	v1434 = base.I64_div_u_s(v1422, v1421)
	v1439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407+base.I32_wrap_i64(v1422-v1434*v1421))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1433)), 0, 1))) = uint8(v1439)
	if base.Ui64(int64(2147483647)) < base.Ui64(v1434) {
		v1422 = v1434
		v1424 = v1433
		goto L489
	} else {
		goto L491
	}
L490:
	;
	v1443 = v1434
	v1445 = v1433
	goto L488
L491:
	;
	goto L490
L492:
	;
	v1468 = base.I32_div_u_s(v1458, v1362)
	v1474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407+(v1458-v1468*v1362)&int32(255))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1460-int32(2))), 0, 1))) = uint8(v1474)
	v1477 = v1460 - int32(1)
	if base.Ui32(v1362) <= base.Ui32(v1458) {
		v1458 = v1468
		v1460 = v1477
		goto L492
	} else {
		goto L494
	}
L493:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1336)), 0, 1))) = uint8(v1474)
	if v1474 != 0 {
		goto L495
	} else {
		goto L496
	}
L494:
	;
	goto L493
L495:
	;
	v1483 = int32(0)
	goto L498
L496:
	;
	goto L497
L497:
	;
	goto L465
L498:
	;
	v1492 = int32(1)
	v1495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1483+v1477)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1336+v1483+v1492)), 0, 1))) = uint8(v1495)
	if v1495 != 0 {
		v1483 = v1483 + v1492
		goto L498
	} else {
		goto L500
	}
L499:
	;
	goto L497
L500:
	;
	goto L499
L501:
	;
	v1525 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1336)), 31, 1))) = uint8(v1525)
	v1530 = F__ZN6String6appendEPKcm(m, v1328, v1336+int32(31), int32(1))
	mBase = m.M
	v1531 = m.ExcPending
	if v1531 != 0 {
		goto L417
	} else {
		goto L502
	}
L502:
	;
	goto L449
L503:
	;
	v1535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v1536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 8, 4)))
	v1537 = v1536 + v1532
	v1538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 12, 4)))
	if base.Ui32(v1538) <= base.Ui32(v1537) {
		goto L504
	} else {
		goto L505
	}
L504:
	;
	v1542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 16, 4)))
	if base.Ui32(v1542) <= base.Ui32(int32(4095)) {
		goto L507
	} else {
		goto L508
	}
L505:
	;
	goto L506
L506:
	;
	v1556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 4, 4)))
	v1558 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1556+v1537)), 0, 1))) = uint8(v1558)
	if v1532 != 0 {
		goto L512
	} else {
		goto L513
	}
L507:
	;
	v1548 = v1542<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 16, 4))) = v1548
	v1550 = v1548
	goto L509
L508:
	;
	v1550 = v1542
	goto L509
L509:
	;
	v1552 = F__ZN13Binary_string11realloc_rawEm(m, v21+int32(8), v1537+v1550)
	mBase = m.M
	v1553 = m.ExcPending
	if v1553 != 0 {
		goto L417
	} else {
		goto L510
	}
L510:
	;
	if v1552 != 0 {
		goto L449
	} else {
		goto L511
	}
L511:
	;
	goto L506
L512:
	;
	v1560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 4, 4)))
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 8, 4)))
	base.MemoryCopy(m, v1560+v1561, v1535, v1532)
	goto L514
L513:
	;
	goto L514
L514:
	;
	v1564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 8, 4))) = v1564 + v1532
	goto L449
L515:
	;
	v1573 = F__ZN6String6appendEPKcm(m, v1328, int32(8897846), int32(2))
	mBase = m.M
	v1574 = m.ExcPending
	if v1574 != 0 {
		goto L417
	} else {
		goto L516
	}
L516:
	;
	v1577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 412, 1))))
	if v1577 != 0 {
		goto L517
	} else {
		goto L518
	}
L517:
	;
	v1578 = int32(8578417)
	goto L519
L518:
	;
	v1578 = int32(8456889)
	goto L519
L519:
	;
	if v1577 != 0 {
		goto L520
	} else {
		goto L521
	}
L520:
	;
	v1581 = int32(11)
	goto L522
L521:
	;
	v1581 = int32(4)
	goto L522
L522:
	;
	v1582 = F__ZN6String6appendEPKcm(m, v1328, v1578, v1581)
	mBase = m.M
	v1583 = m.ExcPending
	if v1583 != 0 {
		goto L417
	} else {
		goto L523
	}
L523:
	;
	v1586 = F__ZN6String6appendEPKcm(m, v1328, int32(8930938), int32(2))
	mBase = m.M
	v1587 = m.ExcPending
	if v1587 != 0 {
		goto L417
	} else {
		goto L524
	}
L524:
	;
	v1588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v1589 = F_strlen(m, v1588)
	mBase = m.M
	v1590 = F__ZN6String6appendEPKcm(m, v1328, v1588, v1589)
	mBase = m.M
	v1591 = m.ExcPending
	if v1591 != 0 {
		goto L417
	} else {
		goto L525
	}
L525:
	;
	v1594 = F__ZN6String6appendEPKcm(m, v1328, int32(8562943), int32(5))
	mBase = m.M
	v1595 = m.ExcPending
	if v1595 != 0 {
		goto L417
	} else {
		goto L526
	}
L526:
	;
	v1596 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1336)), 0, 1))) = uint8(v1596)
	v1599 = F__ZN6String6appendEPKcm(m, v1328, v1336, int32(1))
	mBase = m.M
	v1600 = m.ExcPending
	if v1600 != 0 {
		goto L417
	} else {
		goto L527
	}
L527:
	;
	v1601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 4)))
	if v1601 == int32(0) {
		goto L449
	} else {
		goto L528
	}
L528:
	;
	v1606 = F__ZN6String6appendEPKcm(m, v1328, int32(8928275), int32(2))
	mBase = m.M
	v1607 = m.ExcPending
	if v1607 != 0 {
		goto L417
	} else {
		goto L529
	}
L529:
	;
	v1608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 4)))
	if v1608 == int32(0) {
		goto L449
	} else {
		goto L530
	}
L530:
	;
	v1611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 428, 4)))
	v1612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 8, 4)))
	v1613 = v1612 + v1608
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 12, 4)))
	if base.Ui32(v1614) <= base.Ui32(v1613) {
		goto L531
	} else {
		goto L532
	}
L531:
	;
	v1618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 16, 4)))
	if base.Ui32(v1618) <= base.Ui32(int32(4095)) {
		goto L534
	} else {
		goto L535
	}
L532:
	;
	goto L533
L533:
	;
	v1632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 4, 4)))
	v1634 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1632+v1613)), 0, 1))) = uint8(v1634)
	if v1608 != 0 {
		goto L539
	} else {
		goto L540
	}
L534:
	;
	v1624 = v1618<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 16, 4))) = v1624
	v1626 = v1624
	goto L536
L535:
	;
	v1626 = v1618
	goto L536
L536:
	;
	v1628 = F__ZN13Binary_string11realloc_rawEm(m, v21+int32(8), v1613+v1626)
	mBase = m.M
	v1629 = m.ExcPending
	if v1629 != 0 {
		goto L417
	} else {
		goto L537
	}
L537:
	;
	if v1628 != 0 {
		goto L449
	} else {
		goto L538
	}
L538:
	;
	goto L533
L539:
	;
	v1636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 4, 4)))
	v1637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 8, 4)))
	base.MemoryCopy(m, v1636+v1637, v1611, v1608)
	goto L541
L540:
	;
	goto L541
L541:
	;
	v1640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 8, 4))) = v1640 + v1608
	goto L449
L542:
	;
	v1646 = F__ZN6String6appendEPKcm(m, v1328, int32(8897367), int32(11))
	mBase = m.M
	v1647 = m.ExcPending
	if v1647 != 0 {
		goto L417
	} else {
		goto L545
	}
L543:
	;
	goto L544
L544:
	;
	v1694 = F__ZN6String6appendEPKcm(m, v1328, int32(8594166), int32(10))
	mBase = m.M
	v1695 = m.ExcPending
	if v1695 != 0 {
		goto L417
	} else {
		goto L560
	}
L545:
	;
	v1648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if v1648 == int32(0) {
		goto L546
	} else {
		goto L547
	}
L546:
	;
	v1687 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1336)), 0, 1))) = uint8(v1687)
	v1690 = F__ZN6String6appendEPKcm(m, v1328, v1336, int32(1))
	mBase = m.M
	v1691 = m.ExcPending
	if v1691 != 0 {
		goto L417
	} else {
		goto L559
	}
L547:
	;
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v1652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 8, 4)))
	v1653 = v1652 + v1648
	v1654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 12, 4)))
	if base.Ui32(v1654) <= base.Ui32(v1653) {
		goto L548
	} else {
		goto L549
	}
L548:
	;
	v1658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 16, 4)))
	if base.Ui32(v1658) <= base.Ui32(int32(4095)) {
		goto L551
	} else {
		goto L552
	}
L549:
	;
	goto L550
L550:
	;
	v1672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 4, 4)))
	v1674 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1672+v1653)), 0, 1))) = uint8(v1674)
	if v1648 != 0 {
		goto L556
	} else {
		goto L557
	}
L551:
	;
	v1664 = v1658<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 16, 4))) = v1664
	v1666 = v1664
	goto L553
L552:
	;
	v1666 = v1658
	goto L553
L553:
	;
	v1668 = F__ZN13Binary_string11realloc_rawEm(m, v21+int32(8), v1653+v1666)
	mBase = m.M
	v1669 = m.ExcPending
	if v1669 != 0 {
		goto L417
	} else {
		goto L554
	}
L554:
	;
	if v1668 != 0 {
		goto L546
	} else {
		goto L555
	}
L555:
	;
	goto L550
L556:
	;
	v1676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 4, 4)))
	v1677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 8, 4)))
	base.MemoryCopy(m, v1676+v1677, v1651, v1648)
	goto L558
L557:
	;
	goto L558
L558:
	;
	v1680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 8, 4))) = v1680 + v1648
	goto L546
L559:
	;
	goto L449
L560:
	;
	goto L449
L561:
	;
	v1700 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 266, 1))))
	if v1700 != int32(1) {
		goto L449
	} else {
		goto L562
	}
L562:
	;
	v1705 = F__ZN6String6appendEPKcm(m, v1328, int32(8878197), int32(11))
	mBase = m.M
	v1706 = m.ExcPending
	if v1706 != 0 {
		goto L417
	} else {
		goto L563
	}
L563:
	;
	goto L449
L564:
	;
	goto L449
L565:
	;
	goto L449
L566:
	;
	if v1294&int32(1) != 0 {
		goto L419
	} else {
		goto L567
	}
L567:
	;
	goto L420
L568:
	;
	goto L419
L569:
	;
	goto L418
L570:
	;
	v1746 = F_alloc_root(m, v24, int32(84))
	mBase = m.M
	v1747 = m.ExcPending
	if v1747 != 0 {
		goto L572
	} else {
		goto L573
	}
L571:
	;
	if v1746 != 0 {
		goto L575
	} else {
		goto L576
	}
L572:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1753 = m.ExcPending
	if v1753 != 0 {
		goto L417
	} else {
		goto L574
	}
L573:
	;
	goto L571
L574:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L575:
	;
	v1754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v1755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v1757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406108, 0, 4)))
	v1758 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v1746, v23, v1754, v1755, v1757)
	mBase = m.M
	v1759 = m.ExcPending
	if v1759 != 0 {
		goto L417
	} else {
		goto L578
	}
L576:
	;
	goto L577
L577:
	;
	goto L579
L578:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 80, 4))) = int32(16355080)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 0, 4))) = int32(16354200)
	goto L577
L579:
	;
	v1766 = F_alloc_root(m, v24, int32(8))
	mBase = m.M
	v1767 = m.ExcPending
	if v1767 != 0 {
		goto L581
	} else {
		goto L582
	}
L580:
	;
	if v1766 == int32(0) {
		goto L585
	} else {
		goto L586
	}
L581:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1773 = m.ExcPending
	if v1773 != 0 {
		goto L417
	} else {
		goto L583
	}
L582:
	;
	goto L580
L583:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L584:
	;
	v1793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1793)), 0, 4)))
	v1795 = m.T0[v1794].(func(*base.Module, int32, int32) int32)(m, l1, v21+int32(900))
	mBase = m.M
	v1796 = m.ExcPending
	if v1796 != 0 {
		goto L417
	} else {
		goto L588
	}
L585:
	;
	v1776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1776)), 0, 4))) = int32(0)
	goto L584
L586:
	;
	goto L587
L587:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1766)), 4, 4))) = v1746
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1766)), 0, 4))) = int32(18586424)
	v1782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1782)), 0, 4))) = v1766
	v1784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4)))
	v1785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1784)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v1785
	v1787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 908, 4))) = v1787 + int32(1)
	goto L584
L588:
	;
	goto L416
L589:
	;
	v1813 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))) = uint8(v1813)
	goto L592
L590:
	;
	goto L591
L591:
	;
	{
		m.ExcTag = uint32(v1806)
		m.ExcVals[0] = uint64(v1807)
		m.ExcPending = 1
	}
	goto L268
L592:
	;
	v1815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	F_my_free(m, v1815)
	mBase = m.M
	v1817 = m.ExcPending
	if v1817 != 0 {
		goto L594
	} else {
		goto L595
	}
L593:
	;
	goto L591
L594:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1823 = m.ExcPending
	if v1823 != 0 {
		goto L268
	} else {
		goto L596
	}
L595:
	;
	goto L593
L596:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L597:
	;
	v1850 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 304, 1))) = uint8(v1850)
	goto L600
L598:
	;
	goto L599
L599:
	;
	{
		m.ExcTag = uint32(v1843)
		m.ExcVals[0] = uint64(v1844)
		m.ExcPending = 1
	}
	goto L210
L600:
	;
	v1852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 288, 4)))
	F_my_free(m, v1852)
	mBase = m.M
	v1854 = m.ExcPending
	if v1854 != 0 {
		goto L602
	} else {
		goto L603
	}
L601:
	;
	goto L599
L602:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1860 = m.ExcPending
	if v1860 != 0 {
		goto L210
	} else {
		goto L604
	}
L603:
	;
	goto L601
L604:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L605:
	;
	v1887 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 1))) = uint8(v1887)
	goto L608
L606:
	;
	goto L607
L607:
	;
	{
		m.ExcTag = uint32(v1880)
		m.ExcVals[0] = uint64(v1881)
		m.ExcPending = 1
	}
	goto L190
L608:
	;
	v1889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 376, 4)))
	F_my_free(m, v1889)
	mBase = m.M
	v1891 = m.ExcPending
	if v1891 != 0 {
		goto L610
	} else {
		goto L611
	}
L609:
	;
	goto L607
L610:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1897 = m.ExcPending
	if v1897 != 0 {
		goto L190
	} else {
		goto L612
	}
L611:
	;
	goto L609
L612:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L613:
	;
	v1924 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 480, 1))) = uint8(v1924)
	goto L616
L614:
	;
	goto L615
L615:
	;
	{
		m.ExcTag = uint32(v1917)
		m.ExcVals[0] = uint64(v1918)
		m.ExcPending = 1
	}
	goto L156
L616:
	;
	v1926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 464, 4)))
	F_my_free(m, v1926)
	mBase = m.M
	v1928 = m.ExcPending
	if v1928 != 0 {
		goto L618
	} else {
		goto L619
	}
L617:
	;
	goto L615
L618:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1934 = m.ExcPending
	if v1934 != 0 {
		goto L156
	} else {
		goto L620
	}
L619:
	;
	goto L617
L620:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L621:
	;
	v1961 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 568, 1))) = uint8(v1961)
	goto L624
L622:
	;
	goto L623
L623:
	;
	{
		m.ExcTag = uint32(v1954)
		m.ExcVals[0] = uint64(v1955)
		m.ExcPending = 1
	}
	goto L89
L624:
	;
	v1963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4)))
	F_my_free(m, v1963)
	mBase = m.M
	v1965 = m.ExcPending
	if v1965 != 0 {
		goto L626
	} else {
		goto L627
	}
L625:
	;
	goto L623
L626:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1971 = m.ExcPending
	if v1971 != 0 {
		goto L89
	} else {
		goto L628
	}
L627:
	;
	goto L625
L628:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L629:
	;
	v1998 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 656, 1))) = uint8(v1998)
	goto L632
L630:
	;
	goto L631
L631:
	;
	{
		m.ExcTag = uint32(v1991)
		m.ExcVals[0] = uint64(v1992)
		m.ExcPending = 1
	}
	goto L72
L632:
	;
	v2000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 640, 4)))
	F_my_free(m, v2000)
	mBase = m.M
	v2002 = m.ExcPending
	if v2002 != 0 {
		goto L634
	} else {
		goto L635
	}
L633:
	;
	goto L631
L634:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v2008 = m.ExcPending
	if v2008 != 0 {
		goto L72
	} else {
		goto L636
	}
L635:
	;
	goto L633
L636:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L637:
	;
	v2035 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 744, 1))) = uint8(v2035)
	goto L640
L638:
	;
	goto L639
L639:
	;
	{
		m.ExcTag = uint32(v2028)
		m.ExcVals[0] = uint64(v2029)
		m.ExcPending = 1
	}
	goto L45
L640:
	;
	v2037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 728, 4)))
	F_my_free(m, v2037)
	mBase = m.M
	v2039 = m.ExcPending
	if v2039 != 0 {
		goto L642
	} else {
		goto L643
	}
L641:
	;
	goto L639
L642:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v2045 = m.ExcPending
	if v2045 != 0 {
		goto L45
	} else {
		goto L644
	}
L643:
	;
	goto L641
L644:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L645:
	;
	v2072 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 832, 1))) = uint8(v2072)
	goto L648
L646:
	;
	goto L647
L647:
	;
	{
		m.ExcTag = uint32(v2065)
		m.ExcVals[0] = uint64(v2066)
		m.ExcPending = 1
	}
	goto L5
L648:
	;
	v2074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 816, 4)))
	F_my_free(m, v2074)
	mBase = m.M
	v2076 = m.ExcPending
	if v2076 != 0 {
		goto L650
	} else {
		goto L651
	}
L649:
	;
	goto L647
L650:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v2082 = m.ExcPending
	if v2082 != 0 {
		goto L5
	} else {
		goto L652
	}
L651:
	;
	goto L649
L652:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L653:
	;
	v2087 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))) = uint8(v2087)
	goto L656
L654:
	;
	goto L655
L655:
	;
	v2098 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 304, 1))))
	if v2098 == int32(1) {
		goto L661
	} else {
		goto L662
	}
L656:
	;
	v2089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	F_my_free(m, v2089)
	mBase = m.M
	v2091 = m.ExcPending
	if v2091 != 0 {
		goto L658
	} else {
		goto L659
	}
L657:
	;
	goto L655
L658:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v2097 = m.ExcPending
	if v2097 != 0 {
		goto L5
	} else {
		goto L660
	}
L659:
	;
	goto L657
L660:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L661:
	;
	v2101 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 304, 1))) = uint8(v2101)
	goto L664
L662:
	;
	goto L663
L663:
	;
	v2112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 1))))
	if v2112 == int32(1) {
		goto L669
	} else {
		goto L670
	}
L664:
	;
	v2103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 288, 4)))
	F_my_free(m, v2103)
	mBase = m.M
	v2105 = m.ExcPending
	if v2105 != 0 {
		goto L666
	} else {
		goto L667
	}
L665:
	;
	goto L663
L666:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v2111 = m.ExcPending
	if v2111 != 0 {
		goto L5
	} else {
		goto L668
	}
L667:
	;
	goto L665
L668:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L669:
	;
	v2115 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 1))) = uint8(v2115)
	goto L672
L670:
	;
	goto L671
L671:
	;
	v2126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 480, 1))))
	if v2126 == int32(1) {
		goto L677
	} else {
		goto L678
	}
L672:
	;
	v2117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 376, 4)))
	F_my_free(m, v2117)
	mBase = m.M
	v2119 = m.ExcPending
	if v2119 != 0 {
		goto L674
	} else {
		goto L675
	}
L673:
	;
	goto L671
L674:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v2125 = m.ExcPending
	if v2125 != 0 {
		goto L5
	} else {
		goto L676
	}
L675:
	;
	goto L673
L676:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L677:
	;
	v2129 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 480, 1))) = uint8(v2129)
	goto L680
L678:
	;
	goto L679
L679:
	;
	v2140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 568, 1))))
	if v2140 == int32(1) {
		goto L685
	} else {
		goto L686
	}
L680:
	;
	v2131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 464, 4)))
	F_my_free(m, v2131)
	mBase = m.M
	v2133 = m.ExcPending
	if v2133 != 0 {
		goto L682
	} else {
		goto L683
	}
L681:
	;
	goto L679
L682:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v2139 = m.ExcPending
	if v2139 != 0 {
		goto L5
	} else {
		goto L684
	}
L683:
	;
	goto L681
L684:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L685:
	;
	v2143 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 568, 1))) = uint8(v2143)
	goto L688
L686:
	;
	goto L687
L687:
	;
	v2154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 656, 1))))
	if v2154 == int32(1) {
		goto L693
	} else {
		goto L694
	}
L688:
	;
	v2145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4)))
	F_my_free(m, v2145)
	mBase = m.M
	v2147 = m.ExcPending
	if v2147 != 0 {
		goto L690
	} else {
		goto L691
	}
L689:
	;
	goto L687
L690:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v2153 = m.ExcPending
	if v2153 != 0 {
		goto L5
	} else {
		goto L692
	}
L691:
	;
	goto L689
L692:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L693:
	;
	v2157 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 656, 1))) = uint8(v2157)
	goto L696
L694:
	;
	goto L695
L695:
	;
	v2168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 744, 1))))
	if v2168 == int32(1) {
		goto L701
	} else {
		goto L702
	}
L696:
	;
	v2159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 640, 4)))
	F_my_free(m, v2159)
	mBase = m.M
	v2161 = m.ExcPending
	if v2161 != 0 {
		goto L698
	} else {
		goto L699
	}
L697:
	;
	goto L695
L698:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v2167 = m.ExcPending
	if v2167 != 0 {
		goto L5
	} else {
		goto L700
	}
L699:
	;
	goto L697
L700:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L701:
	;
	v2171 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 744, 1))) = uint8(v2171)
	goto L704
L702:
	;
	goto L703
L703:
	;
	v2182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 832, 1))))
	if v2182 == int32(1) {
		goto L709
	} else {
		goto L710
	}
L704:
	;
	v2173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 728, 4)))
	F_my_free(m, v2173)
	mBase = m.M
	v2175 = m.ExcPending
	if v2175 != 0 {
		goto L706
	} else {
		goto L707
	}
L705:
	;
	goto L703
L706:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v2181 = m.ExcPending
	if v2181 != 0 {
		goto L5
	} else {
		goto L708
	}
L707:
	;
	goto L705
L708:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L709:
	;
	v2185 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 832, 1))) = uint8(v2185)
	goto L712
L710:
	;
	goto L711
L711:
	;
	m.G0 = v21 + int32(912)
	return base.B2i32(v1795 != int32(0))
L712:
	;
	v2187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 816, 4)))
	F_my_free(m, v2187)
	mBase = m.M
	v2189 = m.ExcPending
	if v2189 != 0 {
		goto L714
	} else {
		goto L715
	}
L713:
	;
	goto L711
L714:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v2195 = m.ExcPending
	if v2195 != 0 {
		goto L5
	} else {
		goto L716
	}
L715:
	;
	goto L713
L716:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN20Frame_range_n_bottomD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(17025392)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17025896)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v10 != int32(18586424) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = v10
	goto L4
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(17025544)
	goto L13
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	m.T0[v20].(func(*base.Module, int32))(m, v17)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	if v18 != int32(18586424) {
		v14 = v18
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return
L10:
	;
	goto L8
L11:
	;
	goto L5
L12:
	;
	return
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v35 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L12
L15:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L9
	} else {
		goto L23
	}
L16:
	;
	F_my_free(m, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v38 == int32(0) {
		goto L12
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	F_end_slave_io_cache(m, v38)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	F_my_free(m, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L15
	} else {
		goto L22
	}
L22:
	;
	goto L14
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN20Sys_var_tx_read_only14session_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int64
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v5 == int32(1) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v8+int32(1800))), 0, 1))) = uint8(base.B2i32(v12 != int64(0)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
		v17 = v16
	} else {
		v17 = v5
	}
	if v17 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
		if v18&int32(1) != 0 {
		} else {
			v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10360, 1))) = uint8(base.B2i32(v21 != int64(0)))
		}
	} else {
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10360, 1))) = uint8(base.B2i32(v21 != int64(0)))
	}
	return int32(0)
}
func F__ZN20cmp_item_sort_string9make_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26 int32
	_ = v26
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(40))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16259392)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v17
			v23, v23__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(20), v23, v23__h)
			v26 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 2))) = uint16(v26)
		} else {
		}
		return v7
	}
}
func F__ZN21Gcalc_result_receiver9add_pointEdd(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 float64
	_ = v8
	var v9 float64
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v27 float64
	_ = v27
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 float64
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 float64
	_ = v49
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	v4 = int32(0)
	v8 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	v9 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v10 == v4 {
		v15 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v10 + v15
		if v10 == int32(0) {
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l1
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = l1
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l2
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = l2
			v59 = int32(0)
			return v59
		} else {
			v27 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = base.F64_add(base.F64_sub(base.F64_mul(v9, l2), base.F64_mul(v8, l1)), v27)
			v34 = F__ZN13Binary_string7reserveEmm(m, l0+int32(4), int32(16), int32(512))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				if v34 != 0 {
					v59 = v15
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v41 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v39)), 0, 8))) = v41
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v44 = int32(8)
					v45 = v43 + v44
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v45
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v49 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v45)), 0, 8))) = v49
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l1
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v52 + v44
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = l2
					v59 = int32(0)
				}
				return v59
			}
		}
	} else {
		if base.F64_ne(l1, v9) != 0 {
			v15 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v10 + v15
			if v10 == int32(0) {
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l1
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = l1
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l2
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = l2
				v59 = int32(0)
				return v59
			} else {
				v27 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = base.F64_add(base.F64_sub(base.F64_mul(v9, l2), base.F64_mul(v8, l1)), v27)
				v34 = F__ZN13Binary_string7reserveEmm(m, l0+int32(4), int32(16), int32(512))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					if v34 != 0 {
						v59 = v15
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v41 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v39)), 0, 8))) = v41
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v44 = int32(8)
						v45 = v43 + v44
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v45
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v49 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v45)), 0, 8))) = v49
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l1
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v52 + v44
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = l2
						v59 = int32(0)
					}
					return v59
				}
			}
		} else {
			if base.F64_eq(l2, v8) != 0 {
				v59 = v4
				return v59
			} else {
				v15 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v10 + v15
				if v10 == int32(0) {
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l1
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = l1
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l2
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = l2
					v59 = int32(0)
					return v59
				} else {
					v27 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = base.F64_add(base.F64_sub(base.F64_mul(v9, l2), base.F64_mul(v8, l1)), v27)
					v34 = F__ZN13Binary_string7reserveEmm(m, l0+int32(4), int32(16), int32(512))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						if v34 != 0 {
							v59 = v15
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v41 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v39)), 0, 8))) = v41
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v44 = int32(8)
							v45 = v43 + v44
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v45
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v49 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v45)), 0, 8))) = v49
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l1
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v52 + v44
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = l2
							v59 = int32(0)
						}
						return v59
					}
				}
			}
		}
	}
}
func F__ZN21Optimizer_hint_parser25Table_name_list_container3addEPS_ONS_10Table_nameE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int64
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	v7 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(12))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v16
			v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v18
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
			v23 = F_alloc_root(m, v21, int32(8))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v23 == int32(0) {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(0)
					return int32(1)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v12
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(18586424)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v23
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v44
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v46 + int32(1)
					v52 = int32(0)
					return v52
				}
			}
		} else {
			v52 = int32(1)
			return v52
		}
	}
}
func F__ZN21Sql_cmd_common_signal24eval_signal_informationsEP3THDP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v47 int32
	_ = v47
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int64
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int64
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int64
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int64
	_ = v344
	var v345 int32
	_ = v345
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int64
	_ = v399
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v452 int32
	_ = v452
	var v464 int32
	_ = v464
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v505 int32
	_ = v505
	var v519 int32
	_ = v519
	var v520 int64
	_ = v520
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v538 int32
	_ = v538
	v4 = int32(0)
	v11, v11__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 - int32(480)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 160, 4))) = int32(18521900)
	base.Simd_p_v128_store(m, v16, int32(164), v11, v11__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 180, 2))) = uint16(v4)
	v26 = l0 + int32(16)
	goto L2
L1:
	;
	m.G0 = v16 + int32(480)
	return v452
L2:
	;
	v31 = v4
	goto L5
L3:
	;
	goto L1
L4:
	;
	v519 = int32(m.ExcTag)
	v520 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 180, 1))))
	if v523 == int32(1) {
		goto L173
	} else {
		goto L174
	}
L5:
	;
	if base.Ui32(int32(13)) <= base.Ui32(v31) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v464 = int32(0)
	goto L158
L7:
	;
	goto L6
L8:
	;
	v47 = int32(-80)
	goto L11
L9:
	;
	goto L10
L10:
	;
	v430 = v26 + v31<<(uint(int32(2))%32)
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 4)))
	if v431 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L11:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(16847056))), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v58<<(uint(int32(2))%32))), 0, 4)))
	if v62 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v169 != 0 {
		goto L50
	} else {
		goto L51
	}
L13:
	;
	v168 = v47 + int32(8)
	if v168 != 0 {
		v47 = v168
		goto L11
	} else {
		goto L49
	}
L14:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 184, 4))) = int32(18485424)
	v68 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 200, 4))) = v68
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 192, 8))) = int64(1116691497220)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 204, 2))) = uint16(v68)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(16847060))), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58<<(uint(int32(3))%32))), 16846736, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 188, 4))) = v16 + int32(208)
	goto L16
L15:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 204, 1))))
	if v147 == int32(1) {
		goto L40
	} else {
		goto L41
	}
L16:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 348, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32) int32)(m, v62)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v145 = v106
	goto L15
L18:
	;
	v126 = int32(m.ExcTag)
	v127 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 204, 1))))
	if v130 == int32(1) {
		goto L32
	} else {
		goto L33
	}
L19:
	;
	if v85 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4))) = int32(8761110)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4))) = v79
	F__ZN3THD18raise_error_printfEjz(m, l1, int32(1231), v16+int32(112))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L18
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 148, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32, int32) int32)(m, v62, v16+int32(184))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L18
	} else {
		goto L24
	}
L23:
	;
	v145 = int32(0)
	goto L15
L24:
	;
	v104 = F__ZL19assign_fixed_stringP11st_mem_rootPK15charset_info_stmP6StringPKS4_(m, v65, int32(64), l2+v76, v102)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L18
	} else {
		goto L25
	}
L25:
	;
	v106 = int32(1)
	if v104 == int32(0) {
		v145 = v106
		goto L15
	} else {
		goto L26
	}
L26:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1882, 1))))
	if v109&int32(96) != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 144, 4))) = v79
	F__ZN3THD18raise_error_printfEjz(m, l1, int32(1648), v16+int32(144))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L18
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4))) = v79
	F__ZN3THD20raise_warning_printfEjz(m, l1, v16+int32(128))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L18
	} else {
		goto L31
	}
L30:
	;
	v145 = int32(0)
	goto L15
L31:
	;
	goto L17
L32:
	;
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 204, 1))) = uint8(v133)
	goto L35
L33:
	;
	goto L34
L34:
	;
	{
		m.ExcTag = uint32(v126)
		m.ExcVals[0] = uint64(v127)
		m.ExcPending = 1
	}
	goto L4
L35:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 188, 4)))
	F_my_free(m, v135)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L34
L37:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L4
	} else {
		goto L39
	}
L38:
	;
	goto L36
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	v150 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 204, 1))) = uint8(v150)
	goto L43
L41:
	;
	goto L42
L42:
	;
	if v145 != 0 {
		goto L13
	} else {
		goto L48
	}
L43:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 188, 4)))
	F_my_free(m, v152)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L42
L45:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L4
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	v452 = int32(1)
	goto L7
L49:
	;
	goto L12
L50:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 348, 4)))
	v172 = m.T0[v171].(func(*base.Module, int32) int32)(m, v169)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L4
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v327 != 0 {
		goto L116
	} else {
		goto L117
	}
L53:
	;
	if v172 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4))) = int32(8761110)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = int32(8722493)
	F__ZN3THD18raise_error_printfEjz(m, l1, int32(1231), v16-int32(-64))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L4
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 208, 4))) = int32(18521900)
	base.Simd_p_v128_store(m, v16, int32(212), v11, v11__h)
	v188 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 228, 2))) = uint16(v188)
	goto L59
L57:
	;
	v452 = int32(1)
	goto L7
L58:
	;
	v309 = int32(1)
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 228, 1))))
	if v310 == v309 {
		goto L107
	} else {
		goto L108
	}
L59:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 148, 4)))
	v194 = m.T0[v193].(func(*base.Module, int32, int32) int32)(m, v169, v16+int32(160))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v292 = int32(1)
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 204, 1))))
	if v293 != v292 {
		v307 = v292
		goto L58
	} else {
		goto L101
	}
L61:
	;
	v275 = int32(m.ExcTag)
	v276 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 228, 1))))
	if v279 == int32(1) {
		goto L93
	} else {
		goto L94
	}
L62:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v200 = F__ZL19assign_fixed_stringP11st_mem_rootPK15charset_info_stmP6StringPKS4_(m, v196, int32(512), v16+int32(208), v194)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	if v200 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1882, 1))))
	if v202&int32(96) != 0 {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L66
L66:
	;
	base.Simd_p_v128_store(m, v16, int32(188), v11, v11__h)
	v221 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 204, 2))) = uint16(v221)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406128, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 184, 4))) = v224
	goto L72
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 4))) = int32(8722493)
	F__ZN3THD18raise_error_printfEjz(m, l1, int32(1648), v16+int32(96))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L61
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = int32(8722493)
	F__ZN3THD20raise_warning_printfEjz(m, l1, v16+int32(80))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L61
	} else {
		goto L71
	}
L70:
	;
	v307 = int32(0)
	goto L58
L71:
	;
	goto L66
L72:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 212, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 216, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 208, 4)))
	v231 = F__ZN6String6appendEPKcmPK15charset_info_st(m, v16+int32(184), v228, v229, v230)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L60
L74:
	;
	v254 = int32(m.ExcTag)
	v255 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 204, 1))))
	if v258 == int32(1) {
		goto L85
	} else {
		goto L86
	}
L75:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 192, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 188, 4)))
	if v234 != 0 {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 188, 4)))
	F__ZN13Sql_condition24set_builtin_message_textEPKc(m, l2, v249)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L74
	} else {
		goto L84
	}
L77:
	;
	v246 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v244)), 0, 1))) = uint8(v246)
	goto L76
L78:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 196, 4)))
	if base.Ui32(v233) < base.Ui32(v235) {
		v244 = v234
		goto L77
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v241 = F__ZN13Binary_string11realloc_rawEm(m, v16+int32(188), v233+int32(1))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L74
	} else {
		goto L82
	}
L81:
	;
	goto L80
L82:
	;
	if v241 != 0 {
		goto L76
	} else {
		goto L83
	}
L83:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 188, 4)))
	v244 = v243
	goto L77
L84:
	;
	goto L73
L85:
	;
	v261 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 204, 1))) = uint8(v261)
	goto L88
L86:
	;
	goto L87
L87:
	;
	{
		m.ExcTag = uint32(v254)
		m.ExcVals[0] = uint64(v255)
		m.ExcPending = 1
	}
	goto L61
L88:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 188, 4)))
	F_my_free(m, v263)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	goto L87
L90:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L61
	} else {
		goto L92
	}
L91:
	;
	goto L89
L92:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L93:
	;
	goto L96
L94:
	;
	goto L95
L95:
	;
	{
		m.ExcTag = uint32(v275)
		m.ExcVals[0] = uint64(v276)
		m.ExcPending = 1
	}
	goto L4
L96:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 212, 4)))
	F_my_free(m, v282)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	goto L95
L98:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L4
	} else {
		goto L100
	}
L99:
	;
	goto L97
L100:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L101:
	;
	v296 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 204, 1))) = uint8(v296)
	goto L102
L102:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 188, 4)))
	F_my_free(m, v298)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v307 = v292
	goto L58
L104:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L4
	} else {
		goto L106
	}
L105:
	;
	goto L103
L106:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L107:
	;
	goto L110
L108:
	;
	goto L109
L109:
	;
	if v307 == int32(0) {
		v452 = v309
		goto L7
	} else {
		goto L115
	}
L110:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 212, 4)))
	F_my_free(m, v313)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	goto L109
L112:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L4
	} else {
		goto L114
	}
L113:
	;
	goto L111
L114:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L115:
	;
	goto L52
L116:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 348, 4)))
	v330 = m.T0[v329].(func(*base.Module, int32) int32)(m, v327)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L4
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v384 != 0 {
		goto L138
	} else {
		goto L139
	}
L119:
	;
	if v330 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = int32(8761110)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = int32(8748525)
	F__ZN3THD18raise_error_printfEjz(m, l1, int32(1231), v16+int32(32))
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L4
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 132, 4)))
	v344 = m.T0[v343].(func(*base.Module, int32) int64)(m, v327)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L4
	} else {
		goto L124
	}
L123:
	;
	v452 = int32(1)
	goto L7
L124:
	;
	if base.Ui64(v344-int64(65535)) <= base.Ui64(int64(-65535)) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 148, 4)))
	v354 = m.T0[v353].(func(*base.Module, int32, int32) int32)(m, v327, v16+int32(160))
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L4
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = uint32(v344)
	goto L118
L128:
	;
	v357 = v354 + int32(4)
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 8, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 4, 4)))
	if v359 != 0 {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = v372
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = int32(8748525)
	F__ZN3THD18raise_error_printfEjz(m, l1, int32(1231), v16+int32(48))
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L4
	} else {
		goto L137
	}
L130:
	;
	v369 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+v367)), 0, 1))) = uint8(v369)
	goto L129
L131:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 12, 4)))
	if base.Ui32(v358) < base.Ui32(v360) {
		v367 = v359
		goto L130
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	v364 = F__ZN13Binary_string11realloc_rawEm(m, v357, v358+int32(1))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L4
	} else {
		goto L135
	}
L134:
	;
	goto L133
L135:
	;
	if v364 != 0 {
		goto L129
	} else {
		goto L136
	}
L136:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	v367 = v366
	goto L130
L137:
	;
	v452 = int32(1)
	goto L7
L138:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 348, 4)))
	v387 = m.T0[v386].(func(*base.Module, int32) int32)(m, v384)
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L4
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 556, 4)))
	v452 = base.B2i32(v425 == int32(5))
	goto L7
L141:
	;
	if v387 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(8761110)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(8744784)
	F__ZN3THD18raise_error_printfEjz(m, l1, int32(1231), v16)
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L4
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 132, 4)))
	v399 = m.T0[v398].(func(*base.Module, int32) int64)(m, v384)
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L4
	} else {
		goto L146
	}
L145:
	;
	v452 = int32(1)
	goto L7
L146:
	;
	if v399 < int64(0) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 148, 4)))
	v407 = m.T0[v406].(func(*base.Module, int32, int32) int32)(m, v384, v16+int32(160))
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L4
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 260, 4))) = uint32(v399)
	goto L140
L150:
	;
	v411 = F__ZN13Binary_string10c_ptr_safeEv(m, v407+int32(4))
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L4
	} else {
		goto L151
	}
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v411
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = int32(8744784)
	F__ZN3THD18raise_error_printfEjz(m, l1, int32(1231), v16+int32(16))
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L4
	} else {
		goto L152
	}
L152:
	;
	v452 = int32(1)
	goto L7
L153:
	;
	v31 = v31 + int32(1)
	goto L5
L154:
	;
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 68, 1))))
	if v434&int32(4) != 0 {
		goto L153
	} else {
		goto L155
	}
L155:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 44, 4)))
	v439 = m.T0[v438].(func(*base.Module, int32, int32, int32) int32)(m, v431, l1, v430)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L4
	} else {
		goto L156
	}
L156:
	;
	if v439 == int32(0) {
		goto L153
	} else {
		goto L157
	}
L157:
	;
	v452 = int32(1)
	goto L7
L158:
	;
	if base.Ui32(v464) <= base.Ui32(int32(12)) {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 180, 1))))
	if v492 != int32(1) {
		goto L1
	} else {
		goto L167
	}
L160:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v464<<(uint(int32(2))%32))), 0, 4)))
	if v478 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L161:
	;
	goto L162
L162:
	;
	goto L159
L163:
	;
	v464 = v464 + int32(1)
	goto L158
L164:
	;
	v481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 68, 1))))
	if v481&int32(4) == int32(0) {
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 36, 4)))
	m.T0[v487].(func(*base.Module, int32))(m, v478)
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L4
	} else {
		goto L166
	}
L166:
	;
	goto L163
L167:
	;
	v495 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 180, 1))) = uint8(v495)
	goto L168
L168:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 164, 4)))
	F_my_free(m, v497)
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	goto L3
L170:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L4
	} else {
		goto L172
	}
L171:
	;
	goto L169
L172:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L173:
	;
	v526 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 180, 1))) = uint8(v526)
	goto L176
L174:
	;
	goto L175
L175:
	;
	{
		m.ExcTag = uint32(v519)
		m.ExcVals[0] = uint64(v520)
		m.ExcPending = 1
	}
	goto L180
L176:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 164, 4)))
	F_my_free(m, v528)
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	goto L175
L178:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	goto L177
L180:
	;
	return int32(0)
L181:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN21Statement_information9aggregateEP3THDPK16Diagnostics_area(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v75 int64
	_ = v75
	var v76 int32
	_ = v76
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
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
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v22 = v14
	goto L1
L1:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v26 = int32(0)
	v27 = base.B2i32(v25 != v26)
	if v25 == v26 {
		v117 = v27
		goto L3
	} else {
		goto L4
	}
L2:
	;
	m.G0 = v12 + int32(16)
	return v117
L3:
	;
	goto L2
L4:
	;
	v30 = int32(0)
	v31 = m.G0
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	switch v32 {
	case 0:
		goto L8
	case 1:
		goto L7
	default:
		v88 = v30
		goto L6
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v94
	if v94 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L6:
	;
	v94 = v88
	goto L5
L7:
	;
	goto L16
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 688, 4)))
	v34 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 36, 4))))
	goto L9
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v37 = F_alloc_root(m, v35, int32(96))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v37 == int32(0) {
		v88 = v30
		goto L6
	} else {
		goto L15
	}
L11:
	;
	m.ExcPending = 0
	m.G0 = v31
	F__ZSt9terminatev(m)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	v49 = F__ZN4ItemC2EP3THD(m, v37, l1)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 88, 8))) = v34
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = int32(18522012)
	v55 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10, 1))) = uint8(v55)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = int32(10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 80, 4))) = int32(16268648)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = int32(16267772)
	v94 = v49
	goto L5
L16:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v65 = F_alloc_root(m, v63, int32(96))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v65 == int32(0) {
		v88 = v30
		goto L6
	} else {
		goto L21
	}
L18:
	;
	m.ExcPending = 0
	m.G0 = v31
	F__ZSt9terminatev(m)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L13
	} else {
		goto L20
	}
L19:
	;
	goto L17
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10064, 8)))
	v76 = F__ZN4ItemC2EP3THD(m, v65, l1)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4))) = int32(18522012)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 88, 8))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 80, 4))) = int32(16267728)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(16266852)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(21)
	v88 = v76
	goto L6
L22:
	;
	v117 = int32(1)
	goto L3
L23:
	;
	goto L24
L24:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 792, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v99)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L13
	} else {
		goto L25
	}
L25:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int32) int32)(m, v102, l1, v104, v12+int32(12))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L13
	} else {
		goto L26
	}
L26:
	;
	if v109 == int32(0) {
		v22 = v24
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v117 = v27
	goto L3
}
func F__ZN21Update_rows_log_eventD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16753060)
	F_my_bitmap_free(m, l0+int32(104))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752888)
		F_my_bitmap_free(m, l0+int32(72))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			F_my_free(m, v25)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
				F_my_free(m, v28)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v39 == int32(0) {
						return l0
					} else {
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
						if v42&int32(1) == int32(0) {
							return l0
						} else {
							F_my_free(m, v39)
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								m.ExcPending = 0
								m.G0 = v4
								F__ZSt9terminatev(m)
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return l0
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN21sp_instr_copen_by_ref21on_after_expr_parsingEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v3)
	return v3
}
func F__ZN22Gcalc_poly_transporter10start_polyEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
	return int32(0)
}
func F__ZN22Set_signal_informationC2ERKS_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v9 int32
	_ = v9
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v13 int32
	_ = v13
	var v14, v14__h uint64
	_, _ = v14, v14__h
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v3
	v5 = int32(32)
	v9 = int32(16)
	v13 = int32(0)
	base.Simd_p_fx38(m, l1, l0)
	return
}
func F__ZN22Sys_var_optimizer_cost20session_save_defaultEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 float64
	_ = v7
	var v8 float64
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v7 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(27402856))), 0, 8)))
	v8 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = base.F64_mul(v7, v8)
	return
}
func F__ZN22Table_specification_st32add_table_option_default_charsetEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v10 | int32(512)
	v15 = l0 + int32(332)
	if l3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l3
		v19 = F__ZN48Lex_extended_charset_extended_collation_attrs_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset(m, v15, l1, l2, v8+int32(12))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v31 = v19
			m.G0 = v8 + int32(16)
			return v31
		}
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
		if v23 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(1)
		} else {
		}
		v28 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v28)
		v31 = int32(0)
		m.G0 = v8 + int32(16)
		return v31
	}
}
func F__ZN23DML_prelocking_strategy11handle_viewEP3THDP17Query_tables_listP10TABLE_LISTPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 244, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4)))
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v9)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 268, 4)))
	if v11 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 732, 1))))
	if v50 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L4:
	;
	v12 = v11
	goto L6
L5:
	;
	v12 = l3
	goto L6
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 244, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(84))), 4, 4)))
	if v16 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v19 = v16
	goto L10
L8:
	;
	goto L9
L9:
	;
	goto L3
L10:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v26 == int32(5) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	v29 = l1 + int32(12)
	goto L14
L13:
	;
	v29 = v25
	goto L14
L14:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 436, 4)))
	v33 = F__Z19sp_add_used_routineP17Query_tables_listP11Query_arenaPK7MDL_keyPK10Sp_handlerP10TABLE_LIST(m, l2, v29, v19+int32(20), v32, v12)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 424, 4)))
	if v37 != 0 {
		v19 = v37
		goto L10
	} else {
		goto L17
	}
L17:
	;
	goto L11
L18:
	;
	return int32(0)
L19:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v53 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 732, 1))) = uint8(v50)
	goto L18
}
func F__ZN23DML_prelocking_strategy12handle_tableEP3THDP17Query_tables_listP10TABLE_LISTPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 732, 1))))
	if v8 == int32(0) {
		v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 733, 1))))
		if v34 == int32(0) {
			v47 = int32(0)
			return v47
		} else {
			v37 = F__Z26prepare_fk_prelocking_listP3THDP17Query_tables_listP10TABLE_LISTPbh(m, l1, l2, l3, l4, v34)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				if v37 == int32(0) {
					v47 = int32(0)
					return v47
				} else {
					return int32(1)
				}
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 556, 4)))
		if v11 < int32(7) {
			v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 733, 1))))
			if v34 == int32(0) {
				v47 = int32(0)
				return v47
			} else {
				v37 = F__Z26prepare_fk_prelocking_listP3THDP17Query_tables_listP10TABLE_LISTPbh(m, l1, l2, l3, l4, v34)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					if v37 == int32(0) {
						v47 = int32(0)
						return v47
					} else {
						return int32(1)
					}
				}
			}
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 148, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 140, 4)))
			if v15 != 0 {
				v16 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v16)
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 140, 4)))
				v20 = F__ZN19Table_triggers_list36add_tables_and_routines_for_triggersEP3THDP17Query_tables_listP10TABLE_LIST(m, l1, l2, l3)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					if v20 != 0 {
						v47 = v16
						return v47
					} else {
						v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 732, 1))))
						v27 = v24
						v28 = F__Z26prepare_fk_prelocking_listP3THDP17Query_tables_listP10TABLE_LISTPbh(m, l1, l2, l3, l4, v27)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							if v28 == int32(0) {
								v47 = int32(0)
								return v47
							} else {
								return int32(1)
							}
						}
					}
				}
			} else {
				v27 = v8
				v28 = F__Z26prepare_fk_prelocking_listP3THDP17Query_tables_listP10TABLE_LISTPbh(m, l1, l2, l3, l4, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					if v28 == int32(0) {
						v47 = int32(0)
						return v47
					} else {
						return int32(1)
					}
				}
			}
		}
	}
}
func F__ZN23Postponed_error_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	v8 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v9 != int32(2) {
		v56 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v56
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v14 = F_alloc_root(m, v12, int32(520))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v14 == int32(0) {
		v56 = v8
		goto L1
	} else {
		goto L5
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l2
	goto L8
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 516, 4))) = int32(0)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v51 != 0 {
		goto L16
	} else {
		goto L17
	}
L7:
	;
	goto L6
L8:
	;
	v25 = v14 + int32(4)
	v26 = l5
	v27 = int32(511)
	goto L11
L10:
	;
	v43 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v43)
	goto L7
L11:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v29)
	if v29 == int32(0) {
		goto L7
	} else {
		goto L13
	}
L12:
	;
	goto L10
L13:
	;
	v33 = int32(1)
	v34 = v25 + v33
	v38 = v27 - v33
	if v38 != 0 {
		v25 = v34
		v26 = v26 + v33
		v27 = v38
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v14
	v56 = int32(1)
	goto L1
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 516, 4))) = v14
	goto L15
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v14
	goto L15
}
func F__ZN23select_exists_subselect9send_dataER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v4 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 97, 1))) = uint8(v4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 220, 1))) = uint8(v4)
	return int32(0)
}
func F__ZN24Charset_collation_map_st17cmp_by_charset_idEPKvS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	return base.B2i32(base.Ui32(v6) < base.Ui32(v4)) - base.B2i32(base.Ui32(v4) < base.Ui32(v6))
}
func F__ZN24Drop_table_error_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
	if l2 == int32(6) {
		v13 = m.G1
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(368))), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		if v17 == int32(44) {
			v23 = int32(1)
		} else {
			v23 = base.B2i32(l2 == int32(1454))
		}
	} else {
		v23 = base.B2i32(l2 == int32(1454))
	}
	return v23
}
func F__ZN24Log_to_csv_event_handler7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27466676, 0, 1))) = uint8(v3)
	return
}
func F__ZN24QUICK_INDEX_MERGE_SELECTD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	v2 = F__ZN23QUICK_INDEX_SORT_SELECTD2Ev(m, l0)
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		if v2 == int32(0) {
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v7 == int32(0) {
			} else {
				v11 = F_malloc_usable_size(m, v2)
				mBase = m.M
				v14 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v11))
			}
		}
		F_dlfree(m, v2)
		mBase = m.M
		return
	}
}
func F__ZN24Type_handler_json_common15type_collectionEv(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	v3 = base.AtomicLoad32_8u(m, int32(27751892), int32(0))
	if v3&int32(1) != 0 {
		return int32(18770444)
	} else {
		v7 = F___cxa_guard_acquire(m, int32(27751892))
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				return int32(18770444)
			} else {
				F___cxa_guard_release(m, int32(27751892))
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					return int32(18770444)
				}
			}
		}
	}
}
func F__ZN25Log_to_file_event_handler11log_generalEP3THD11my_hrtime_tPKcmyS4_mS4_mPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v53 int32
	_ = v53
	var v55 int64
	_ = v55
	var v64 int32
	_ = v64
	var v68 int64
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v78 int64
	_ = v78
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int64
	_ = v90
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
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
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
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
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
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
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	v12 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(528)
	m.G0 = v18
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 1))) = uint8(v12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = int32(16751936)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v12
	v27 = v18 + int32(8)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	if v29 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v32 = m.G0
	v34 = v32 - int32(192)
	m.G0 = v34
	v37 = base.I64_div_u_s(l2, int64(1000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 184, 8))) = v37
	v40 = l0 + int32(8)
	v42 = l0 + int32(12)
	v43 = F___pthread_mutex_lock(m, v42)
	mBase = m.M
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 932, 4)))
	if v44 == int32(1) {
		v248 = v12
		goto L5
	} else {
		goto L6
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v29
	goto L4
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v27
	goto L1
L5:
	;
	v249 = F___pthread_mutex_unlock(m, v42)
	mBase = m.M
	m.G0 = v34 + int32(192)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v254
	goto L73
L6:
	;
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 944, 8)))
	if v47 != v37 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v227 = int32(1)
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 761, 1))))
	if v228 != 0 {
		v248 = v227
		goto L5
	} else {
		goto L71
	}
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8))) = l5
	v147 = l0 + int32(776)
	v154 = F_my_snprintf(m, v34+int32(144), int32(32), int32(8917785), v34+int32(16))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L18
	} else {
		goto L35
	}
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 944, 8))) = v37
	v53 = v34 - int32(-64)
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(184))), 0, 8)))
	if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v55-int64(67908586878892801)) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	goto L11
L11:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 812, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4)))
	if base.Ui32(v125+int32(2)) <= base.Ui32(v124) {
		goto L29
	} else {
		goto L30
	}
L12:
	;
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 8)))
	v79 = int64(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(48))), 0, 8))) = base.I64_rotl(v78, v79)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 4)))
	v84 = base.I32_rem_s(v82, int32(100))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4))) = v84
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 4))) = v86 + int32(1)
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 40, 8))) = base.I64_rotl(v90, v79)
	v96 = int32(32)
	v100 = F_my_snprintf(m, v34+int32(112), v96, int32(8953110), v34+v96)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	goto L12
L14:
	;
	v64 = int32(0)
	F___secs_to_zone(m, v53+int32(32), v53+int32(36), v64, v53+int32(40))
	mBase = m.M
	v68 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 36, 4))))
	v70 = F___secs_to_tm(m, v55+v68, v53)
	mBase = m.M
	if v64 <= v70 {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v73 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = int32(61)
	goto L13
L17:
	;
	goto L16
L18:
	;
	return int32(0)
L19:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 812, 4)))
	if base.Ui32(v100+v104) <= base.Ui32(v106) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if v100 == int32(0) {
		goto L8
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v120 = F__my_b_write(m, l0+int32(776), v34+int32(112), v100)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L18
	} else {
		goto L27
	}
L23:
	;
	if v100 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	base.MemoryCopy(m, v104, v34+int32(112), v100)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4))) = v113 + v100
	goto L8
L27:
	;
	if v120 == int32(0) {
		goto L8
	} else {
		goto L28
	}
L28:
	;
	goto L7
L29:
	;
	v129 = int32(2313)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 2))) = uint16(v129)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4))) = v131 + int32(2)
	goto L8
L30:
	;
	goto L31
L31:
	;
	v139 = F__my_b_write(m, l0+int32(776), int32(8953138), int32(2))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L18
	} else {
		goto L32
	}
L32:
	;
	if v139 < int32(0) {
		goto L7
	} else {
		goto L33
	}
L33:
	;
	goto L8
L34:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 812, 4)))
	if base.Ui32(l7+v173) <= base.Ui32(v174) {
		goto L46
	} else {
		goto L47
	}
L35:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 812, 4)))
	if base.Ui32(v154+v156) <= base.Ui32(v158) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	if v154 == int32(0) {
		v173 = v156
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v170 = F__my_b_write(m, v147, v34+int32(144), v154)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L18
	} else {
		goto L43
	}
L39:
	;
	if v154 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	base.MemoryCopy(m, v156, v34+int32(144), v154)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4)))
	v166 = v165 + v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4))) = v166
	v173 = v166
	goto L34
L43:
	;
	if v170 != 0 {
		goto L7
	} else {
		goto L44
	}
L44:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4)))
	v173 = v172
	goto L34
L45:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 812, 4)))
	if base.Ui32(v186+int32(1)) <= base.Ui32(v187) {
		goto L56
	} else {
		goto L57
	}
L46:
	;
	if l7 == int32(0) {
		v186 = v173
		goto L45
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v183 = F__my_b_write(m, v147, l6, l7)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L18
	} else {
		goto L53
	}
L49:
	;
	if l7 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	base.MemoryCopy(m, v173, l6, l7)
	goto L52
L51:
	;
	goto L52
L52:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4)))
	v181 = v180 + l7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4))) = v181
	v186 = v181
	goto L45
L53:
	;
	if v183 != 0 {
		goto L7
	} else {
		goto L54
	}
L54:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4)))
	v186 = v185
	goto L45
L55:
	;
	v201 = F__ZL10my_b_writeP11st_io_cachePKhm(m, v147, l8, l9)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L18
	} else {
		goto L61
	}
L56:
	;
	v191 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))) = uint8(v191)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4))) = v193 + int32(1)
	goto L55
L57:
	;
	goto L58
L58:
	;
	v199 = F__my_b_write(m, v147, int32(8953139), int32(1))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L18
	} else {
		goto L59
	}
L59:
	;
	if v199 != 0 {
		goto L7
	} else {
		goto L60
	}
L60:
	;
	goto L55
L61:
	;
	if v201 != 0 {
		goto L7
	} else {
		goto L62
	}
L62:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 812, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4)))
	if base.Ui32(v204+int32(1)) <= base.Ui32(v203) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v219 = F_my_b_flush_io_cache(m, v147, int32(1))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L18
	} else {
		goto L69
	}
L64:
	;
	v208 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))) = uint8(v208)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 808, 4))) = v210 + int32(1)
	goto L63
L65:
	;
	goto L66
L66:
	;
	v216 = F__my_b_write(m, v147, int32(8953108), int32(1))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L18
	} else {
		goto L67
	}
L67:
	;
	if v216 != 0 {
		goto L7
	} else {
		goto L68
	}
L68:
	;
	goto L63
L69:
	;
	if v219 == int32(0) {
		v248 = v12
		goto L5
	} else {
		goto L70
	}
L70:
	;
	goto L7
L71:
	;
	v229 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 761, 1))) = uint8(v229)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406132, 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 60, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 104, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v237
	v239 = m.G1
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = v240
	F__Z15sql_print_errorPKcz(m, v236, v34)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L18
	} else {
		goto L72
	}
L72:
	;
	v248 = v227
	goto L5
L73:
	;
	m.G0 = v18 + int32(528)
	return v248
}
func F__ZN25Rowid_filter_sorted_array4sortEPFiPvPKvS2_ES0_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F_my_qsort2(m, v4, v5, v6, l1, l2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		return
	}
}
func F__ZN25Rows_log_event_fragmenter25Fragmented_rows_log_eventD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16755880)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	F_my_free(m, v7)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v18 == int32(0) {
			F_my_free(m, l0)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
			if v21&int32(1) == int32(0) {
				F_my_free(m, l0)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				F_my_free(m, v18)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					F_my_free(m, l0)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				}
			}
		}
	}
}
func F__ZN25Rows_log_event_fragmenter25Fragmented_rows_log_eventD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16755880)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	F_my_free(m, v7)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v20 == int32(0) {
			return l0
		} else {
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
			if v23&int32(1) == int32(0) {
				return l0
			} else {
				F_my_free(m, v20)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			}
		}
	}
}
func F__ZN25Table_function_json_tableC2EP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
	v5 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	v9 = l0 + int32(8)
	F__ZN22Json_table_nested_path16init_json_engineEv(m, v9)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = l0 + int32(96)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = v9
		v18 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 1))) = uint8(v18)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4))) = l0 + int32(288)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = int32(18586424)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4))) = v18
		return l0
	}
}
func F__ZN26flush_tables_error_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
	v10 = int32(8)
	if l2 == int32(1036) {
		v19 = v10
		v20 = l0 + v19
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v21 + int32(1)
	} else {
		if l2 == int32(1205) {
			v19 = v10
			v20 = l0 + v19
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v21 + int32(1)
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			if v16 != int32(2) {
			} else {
				v19 = int32(12)
				v20 = l0 + v19
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v21 + int32(1)
			}
		}
	}
	return base.B2i32(l2 == int32(1036)) | base.B2i32(l2 == int32(1205))
}
func F__ZN27Binlog_checkpoint_log_event13get_type_codeEv(m *base.Module, l0 int32) int32 {
	return int32(161)
}
func F__ZN27Create_func_distance_sphere13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l3 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if int32(1) < v9 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v23 = F_alloc_root(m, v21, int32(128))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v23 == int32(0) {
					v43 = int32(0)
					m.G0 = v7 + int32(16)
					return v43
				} else {
					v34 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, v23, l1, l3)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = int32(18522012)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(16476384)
						v43 = v34
						m.G0 = v7 + int32(16)
						return v43
					}
				}
			}
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v12
			v14 = int32(0)
			F_my_error(m, int32(1582), v14, v7)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v43 = v14
				m.G0 = v7 + int32(16)
				return v43
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v12
		v14 = int32(0)
		F_my_error(m, int32(1582), v14, v7)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v43 = v14
			m.G0 = v7 + int32(16)
			return v43
		}
	}
}
func F__ZN27Default_object_creation_ctxC2EP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16844116)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2500, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v7
	return l0
}
func F__ZN27Stored_routine_creation_ctx12load_from_dbEP3THDPK23Database_qualified_nameP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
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
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	v12 = m.G0
	v14 = v12 + int32(-64)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v19 = F_strmake_root(m, v16, v17, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v26 = F_strmake_root(m, v23, v24, v25)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 8)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v35 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v31, v32, v12+int32(-8))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v65 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v61, v62, v12+int32(-8))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L1
	} else {
		goto L13
	}
L5:
	;
	if v35 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
	v46 = F_get_charset_by_csname(m, v39, int32(32), base.I32_wrap_i64(v29)<<(uint(int32(7))%32)&int32(1024))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L1
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = v19
	F__Z17sql_print_warningPKcz(m, int32(8832015), v12+int32(-16))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L1
	} else {
		goto L11
	}
L9:
	;
	if v46 != 0 {
		v57 = int32(0)
		v58 = v46
		goto L4
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v57 = int32(1)
	v58 = v28
	goto L4
L12:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 72, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v93 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v89, v90, v12+int32(-8))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L1
	} else {
		goto L23
	}
L13:
	;
	if v65 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4)))
	v75 = F_get_charset_by_name(m, v69, v70<<(uint(int32(7))%32)&int32(1024))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L1
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v19
	F__Z17sql_print_warningPKcz(m, int32(8841102), v12+int32(-32))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L1
	} else {
		goto L19
	}
L17:
	;
	if v75 != 0 {
		v86 = v57
		v87 = v75
		goto L12
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v86 = int32(1)
	v87 = v59
	goto L12
L20:
	;
	goto L37
L21:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2404, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v19
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1601), v119, v14)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L1
	} else {
		goto L31
	}
L22:
	;
	if v86 == int32(0) {
		v133 = v103
		goto L20
	} else {
		goto L30
	}
L23:
	;
	if v93 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4)))
	v103 = F_get_charset_by_name(m, v97, v98<<(uint(int32(7))%32)&int32(1024))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L1
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v19
	F__Z17sql_print_warningPKcz(m, int32(8841883), v12+int32(-48))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L1
	} else {
		goto L29
	}
L27:
	;
	if v103 != 0 {
		goto L22
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v116 = int32(0)
	goto L21
L30:
	;
	v116 = v103
	goto L21
L31:
	;
	if v116 != 0 {
		v133 = v116
		goto L20
	} else {
		goto L32
	}
L32:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v126 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v133 = int32(0)
	goto L20
L34:
	;
	goto L35
L35:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v131 = F__Z24get_default_db_collationP3THDPKc(m, l0, v130)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v133 = v131
	goto L20
L37:
	;
	v135 = m.G1
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(372))), 0, 4)))
	goto L40
L38:
	;
	if v140 != 0 {
		goto L43
	} else {
		goto L44
	}
L39:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L1
	} else {
		goto L42
	}
L40:
	;
	v140 = F_thd_alloc(m, v138, int32(16))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	goto L38
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 4))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = int32(16844116)
	goto L46
L44:
	;
	goto L45
L45:
	;
	m.G0 = v14 - int32(-64)
	return v140
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = int32(16769076)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 12, 4))) = v133
	goto L45
}
func F__ZN28subselect_rowid_merge_engine13partial_matchEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int64
	_ = v5
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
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
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int64
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int64
	_ = v160
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v178 int64
	_ = v178
	var v186 int64
	_ = v186
	var v190 int64
	_ = v190
	var v191 int64
	_ = v191
	var v192 int32
	_ = v192
	var v200 int64
	_ = v200
	var v201 int32
	_ = v201
	var v203 int64
	_ = v203
	var v206 int64
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int64
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v275 int64
	_ = v275
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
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
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v358, v358__h uint64
	_, _ = v358, v358__h
	var v360, v360__h uint64
	_, _ = v360, v360__h
	var v361, v361__h uint64
	_, _ = v361, v361__h
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v393 int64
	_ = v393
	var v394 int64
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v412 int64
	_ = v412
	var v413 int64
	_ = v413
	var v416 int32
	_ = v416
	var v419 int64
	_ = v419
	var v424 int64
	_ = v424
	var v428 int64
	_ = v428
	var v429 int64
	_ = v429
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v438 int64
	_ = v438
	var v441 int64
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int64
	_ = v444
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v456 int64
	_ = v456
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v476 int64
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v485 int64
	_ = v485
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v527 int64
	_ = v527
	var v533 int64
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int64
	_ = v536
	var v538 int64
	_ = v538
	var v540 int64
	_ = v540
	var v542 int32
	_ = v542
	var v544 int64
	_ = v544
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v570 int32
	_ = v570
	var v571 int64
	_ = v571
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v623 int32
	_ = v623
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v649 int32
	_ = v649
	var v650, v650__h uint64
	_, _ = v650, v650__h
	var v652, v652__h uint64
	_, _ = v652, v652__h
	var v653, v653__h uint64
	_, _ = v653, v653__h
	var v656 int32
	_ = v656
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v685 int64
	_ = v685
	var v686 int64
	_ = v686
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v704 int64
	_ = v704
	var v705 int64
	_ = v705
	var v708 int32
	_ = v708
	var v711 int64
	_ = v711
	var v716 int64
	_ = v716
	var v724 int64
	_ = v724
	var v736 int64
	_ = v736
	var v737 int64
	_ = v737
	var v741 int32
	_ = v741
	var v745 int32
	_ = v745
	var v746 int64
	_ = v746
	var v749 int64
	_ = v749
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int64
	_ = v752
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v774 int32
	_ = v774
	var v778 int32
	_ = v778
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v796 int64
	_ = v796
	var v802 int64
	_ = v802
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int64
	_ = v805
	var v807 int32
	_ = v807
	var v808 int64
	_ = v808
	var v810 int64
	_ = v810
	var v812 int32
	_ = v812
	var v814 int64
	_ = v814
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v841 int32
	_ = v841
	var v845 int32
	_ = v845
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v863 int64
	_ = v863
	var v869 int64
	_ = v869
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v872 int64
	_ = v872
	var v874 int32
	_ = v874
	var v875 int64
	_ = v875
	var v877 int64
	_ = v877
	var v879 int32
	_ = v879
	var v881 int64
	_ = v881
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v898 int64
	_ = v898
	var v900 int32
	_ = v900
	var v902 int64
	_ = v902
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v914 int64
	_ = v914
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v928 int64
	_ = v928
	var v937 int32
	_ = v937
	var v945 int32
	_ = v945
	var v947 int64
	_ = v947
	var v952 int32
	_ = v952
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v962 int64
	_ = v962
	var v963 int64
	_ = v963
	var v979 int32
	_ = v979
	var v997 int64
	_ = v997
	var v999 int32
	_ = v999
	var v1007 int64
	_ = v1007
	var v1010 int64
	_ = v1010
	var v1011 int64
	_ = v1011
	var v1012 int64
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1025 int64
	_ = v1025
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1040 int64
	_ = v1040
	var v1041 int64
	_ = v1041
	var v1042 int64
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1054 int32
	_ = v1054
	var v1083 int32
	_ = v1083
	var v1089 int32
	_ = v1089
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1109 int32
	_ = v1109
	var v1112 int32
	_ = v1112
	var v1116 int32
	_ = v1116
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	v2 = int32(0)
	v5 = int64(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 184, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v22 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v20, v2)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v1102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))))
	if v1102 != 0 {
		goto L216
	} else {
		goto L217
	}
L2:
	;
	return int32(0)
L3:
	;
	if v22 != 0 {
		v1089 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v26 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v27 = F__ZN11Ordered_key6lookupEv(m, v26)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L2
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v31 = int32(1)
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))))
	if v32 != 0 {
		v1089 = v31
		goto L1
	} else {
		goto L10
	}
L8:
	;
	if v27 == int32(0) {
		v1089 = v2
		goto L1
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v33 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	F_queue_insert(m, l0+int32(112), v33)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L2
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v44 = int32(base.Ui32(v38+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v44 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L13
L15:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	base.MemoryFill(m, v45, int32(0), v44)
	goto L17
L16:
	;
	goto L17
L17:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v51 = base.B2i32(v49 != int32(0))
	if base.Ui32(v51) < base.Ui32(v48) {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v912 = base.I32_wrap_i64(v898)
	v914 = int64(-1) << (uint(base.I64_extend_i32_u(v912)) % 64)
	v915 = int32(6)
	v916 = int32(base.Ui32(v912) >> (uint(v915) % 32))
	v917 = base.I32_wrap_i64(v902)
	v919 = int32(base.Ui32(v917) >> (uint(v915) % 32))
	if base.Ui32(v916) < base.Ui32(v919) {
		goto L189
	} else {
		goto L190
	}
L19:
	;
	v258 = l0 + int32(112)
	v260 = F_queue_remove(m, v258, int32(1))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L2
	} else {
		goto L66
	}
L20:
	;
	v235 = int32(0)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	switch v236 {
	case 0:
		v1089 = v235
		goto L1
	case 1:
		goto L64
	default:
		goto L19
	}
L21:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v132 = base.B2i32(v130 != int32(0))
	if v125-v132 == v120 {
		goto L37
	} else {
		goto L38
	}
L22:
	;
	v58 = v51 << (uint(int32(2)) % 32)
	v59 = v51
	v67 = v2
	goto L25
L23:
	;
	goto L24
L24:
	;
	v128 = base.B2i32(v49 != int32(0))
	if v48 == v128 {
		v1089 = v31
		goto L1
	} else {
		goto L36
	}
L25:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v58)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 152, 4)))
	v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 100, 2))))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 688, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32, int32) int32)(m, v76, v80)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L2
	} else {
		goto L28
	}
L26:
	;
	goto L21
L27:
	;
	v124 = v59 + int32(1)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if base.Ui32(v124) < base.Ui32(v125) {
		v58 = v58 + int32(4)
		v59 = v124
		v67 = v120
		goto L25
	} else {
		goto L35
	}
L28:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 74, 1))))
	if v85 == int32(1) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v58)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v97 = v88 + int32(base.Ui32(v92)>>(uint(int32(3))%32))&int32(536870904)
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 8))) = v98 | int64(1)<<(uint(base.I64_extend_i32_u(v92))%64)
	v120 = v67 + int32(1)
	goto L27
L30:
	;
	goto L31
L31:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v58)), 0, 4)))
	v109 = F__ZN11Ordered_key6lookupEv(m, v108)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L2
	} else {
		goto L32
	}
L32:
	;
	if v109 == int32(0) {
		v120 = v67
		goto L27
	} else {
		goto L33
	}
L33:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v58)), 0, 4)))
	F_queue_insert(m, l0+int32(112), v115)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L2
	} else {
		goto L34
	}
L34:
	;
	v120 = v67
	goto L27
L35:
	;
	goto L26
L36:
	;
	v220 = v128
	v224 = v48
	goto L20
L37:
	;
	v1089 = int32(1)
	goto L1
L38:
	;
	goto L39
L39:
	;
	if v120 == int32(0) {
		v220 = v132
		v224 = v125
		goto L20
	} else {
		goto L40
	}
L40:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v138 != 0 {
		goto L19
	} else {
		goto L41
	}
L41:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v139 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v1089 = int32(0)
	goto L1
L43:
	;
	goto L44
L44:
	;
	v144 = base.B2i32(v130 != int32(0))
	if base.Ui32(v125) <= base.Ui32(v144) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v898 = v5
	v900 = int32(0)
	v902 = int64(4294967295)
	goto L18
L46:
	;
	goto L47
L47:
	;
	v153 = v144 << (uint(int32(2)) % 32)
	v155 = v144
	v156 = v5
	v157 = v125
	v158 = int32(0)
	v160 = int64(4294967295)
	goto L48
L48:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v153)), 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(base.Ui32(v172)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v178)>>(uint(base.I64_extend_i32_u(v172))%64)))&int32(1) == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if base.Ui64(v206) <= base.Ui64(v209) {
		v898 = v206
		v900 = v208
		v902 = v209
		goto L18
	} else {
		goto L63
	}
L50:
	;
	v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 8)))
	if v186 == int64(0) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	v206 = v156
	v207 = v157
	v208 = v158
	v209 = v160
	goto L52
L52:
	;
	v215 = v155 + int32(1)
	if base.Ui32(v215) < base.Ui32(v207) {
		v153 = v153 + int32(4)
		v155 = v215
		v156 = v206
		v157 = v207
		v158 = v208
		v160 = v209
		goto L48
	} else {
		goto L62
	}
L53:
	;
	v1089 = int32(0)
	goto L1
L54:
	;
	goto L55
L55:
	;
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 80, 8)))
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 88, 8)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v158<<(uint(int32(2))%32))), 0, 4))) = v171 + int32(48)
	if base.Ui64(v191) < base.Ui64(v160) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v200 = v191
	goto L58
L57:
	;
	v200 = v160
	goto L58
L58:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if base.Ui64(v156) < base.Ui64(v190) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v203 = v190
	goto L61
L60:
	;
	v203 = v156
	goto L61
L61:
	;
	v206 = v203
	v207 = v201
	v208 = v158 + int32(1)
	v209 = v200
	goto L52
L62:
	;
	goto L49
L63:
	;
	v1089 = int32(0)
	goto L1
L64:
	;
	if v220&base.B2i32(base.Ui32(v18) < base.Ui32(v224-int32(1))) != 0 {
		v1089 = v235
		goto L1
	} else {
		goto L65
	}
L65:
	;
	goto L19
L66:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 20, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 32, 4)))
	v264 = int32(3)
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+v263<<(uint(v264)%32))), 0, 8)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	v274 = v268 + int32(base.Ui32(v269)>>(uint(v264)%32))&int32(536870904)
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 8))) = v275 | int64(1)<<(uint(base.I64_extend_i32_u(v269))%64)
	v282 = l0 + int32(48)
	v284 = l0 + int32(72)
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 16, 4)))
	v296 = int32(63)
	v298 = int32(6)
	v299 = int32(base.Ui32(v295+v296) >> (uint(v298) % 32))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 16, 4)))
	v304 = int32(base.Ui32(v300+v296) >> (uint(v298) % 32))
	if base.Ui32(v299) < base.Ui32(v304) {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	v428 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 32, 8)))
	v429 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 24, 8)))
	if base.Ui64(v429-int64(1)) <= base.Ui64(v428) {
		goto L98
	} else {
		goto L99
	}
L68:
	;
	v412 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 8)))
	v413 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 8)))
	if base.Ui32(v295) < base.Ui32(v300) {
		goto L92
	} else {
		goto L93
	}
L69:
	;
	v306 = v299
	goto L71
L70:
	;
	v306 = v304
	goto L71
L71:
	;
	if base.Ui32(v306) < base.Ui32(int32(2)) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v402 = v294
	v403 = v293
	goto L68
L73:
	;
	goto L74
L74:
	;
	v310 = v293 ^ int32(-1)
	v313 = v293 + v306<<(uint(int32(3))%32)
	v314 = int32(8)
	v315 = v313 - v314
	v317 = v293 + v314
	if base.Ui32(v317) < base.Ui32(v315) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	v383 = v373
	v384 = v374
	goto L89
L76:
	;
	v373 = v294
	v374 = v293
	goto L75
L77:
	;
	v319 = v315
	goto L79
L78:
	;
	v319 = v317
	goto L79
L79:
	;
	v320 = v310 + v319
	if base.Ui32(v320) < base.Ui32(int32(152)) {
		goto L76
	} else {
		goto L80
	}
L80:
	;
	v324 = v313 - int32(8)
	if base.Ui32(v317) < base.Ui32(v324) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v326 = v324
	goto L83
L82:
	;
	v326 = v317
	goto L83
L83:
	;
	v331 = (v326+v310)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v293) < base.Ui32(v294+v331))&base.B2i32(base.Ui32(v294) < base.Ui32(v331+v293)) != 0 {
		goto L76
	} else {
		goto L84
	}
L84:
	;
	v337 = int32(3)
	v340 = int32(base.Ui32(v320)>>(uint(v337)%32)) + int32(1)
	v342 = v340 & int32(1073741822)
	v344 = v342 << (uint(v337) % 32)
	v345 = v294 + v344
	v346 = v344 + v293
	v349 = v293
	v350 = v294
	v351 = v342
	goto L85
L85:
	;
	v357 = int32(0)
	base.Simd_p_fx108(m, v349, v350)
	v364 = int32(16)
	v369 = v351 - int32(2)
	if v369 != 0 {
		v349 = v349 + v364
		v350 = v350 + v364
		v351 = v369
		goto L85
	} else {
		goto L87
	}
L86:
	;
	if v342 == v340 {
		v402 = v345
		v403 = v346
		goto L68
	} else {
		goto L88
	}
L87:
	;
	goto L86
L88:
	;
	v373 = v345
	v374 = v346
	goto L75
L89:
	;
	v393 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 8)))
	v394 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 8))) = v393 | v394
	v397 = int32(8)
	v398 = v383 + v397
	v400 = v384 + v397
	if base.Ui32(v400) < base.Ui32(v315) {
		v383 = v398
		v384 = v400
		goto L89
	} else {
		goto L91
	}
L90:
	;
	v402 = v398
	v403 = v400
	goto L68
L91:
	;
	goto L90
L92:
	;
	v416 = v295
	goto L94
L93:
	;
	v416 = v300
	goto L94
L94:
	;
	v419 = int64(-1)
	if v416&int32(63) != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v424 = int64(-1)<<(uint(base.I64_extend_i32_u(v416))%64) ^ v419
	goto L97
L96:
	;
	v424 = v419
	goto L97
L97:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 8))) = v412 | v413&v424
	goto L67
L98:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v451 != 0 {
		goto L103
	} else {
		goto L104
	}
L99:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 20, 4)))
	v437 = v433 + base.I32_wrap_i64(v428)<<(uint(int32(3))%32)
	v438 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 8)))
	v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437+int32(8))), 0, 8)))
	v442 = F__ZNK11Ordered_key20cmp_keys_by_row_dataEyy(m, v260, v438, v441)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L2
	} else {
		goto L100
	}
L100:
	;
	if v442 != 0 {
		goto L98
	} else {
		goto L101
	}
L101:
	;
	v444 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 32, 8))) = v444 + int64(1)
	F_queue_insert(m, v258, v260)
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L2
	} else {
		goto L102
	}
L102:
	;
	goto L98
L103:
	;
	v456 = v267
	goto L106
L104:
	;
	goto L105
L105:
	;
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v827 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L106:
	;
	v469 = F_queue_remove(m, v258, int32(1))
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L2
	} else {
		goto L109
	}
L107:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v760 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L108:
	;
	v736 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 32, 8)))
	v737 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 24, 8)))
	if base.Ui64(v737-int64(1)) <= base.Ui64(v736) {
		goto L158
	} else {
		goto L159
	}
L109:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 20, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 32, 4)))
	v476 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471+v472<<(uint(int32(3))%32))), 0, 8)))
	if v456 == v476 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
	v484 = v478 + int32(base.Ui32(v479)>>(uint(int32(3))%32))&int32(536870904)
	v485 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 8))) = v485 | int64(1)<<(uint(base.I64_extend_i32_u(v479))%64)
	v724 = v456
	goto L108
L111:
	;
	goto L112
L112:
	;
	v491 = int32(1)
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v492 == int32(0) {
		v1089 = v491
		goto L1
	} else {
		goto L113
	}
L113:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v505 = v498
	v509 = v492
	goto L114
L114:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
	v527 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497+int32(base.Ui32(v521)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v527)>>(uint(base.I64_extend_i32_u(v521))%64)))&int32(1) != 0 {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v561 = int32(base.Ui32(v555+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v561 != 0 {
		goto L124
	} else {
		goto L125
	}
L116:
	;
	goto L115
L117:
	;
	v554 = v509 - int32(1)
	if v554 != 0 {
		v505 = v505 + int32(4)
		v509 = v554
		goto L114
	} else {
		goto L123
	}
L118:
	;
	v533 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 72, 8)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 4, 4)))
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 4, 4)))
	v536 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 192, 8)))
	if v533 == v536 {
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v538 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 88, 8)))
	if base.Ui64(v538) < base.Ui64(v456) {
		goto L116
	} else {
		goto L120
	}
L120:
	;
	v540 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 80, 8)))
	if base.Ui64(v456) < base.Ui64(v540) {
		goto L116
	} else {
		goto L121
	}
L121:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 48, 4)))
	v544 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542+int32(base.Ui32(base.I32_wrap_i64(v456))>>(uint(int32(6))%32))<<(uint(int32(3))%32))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v544)>>(uint(v456&int64(63))%64)))&int32(1) == int32(0) {
		goto L116
	} else {
		goto L122
	}
L122:
	;
	goto L117
L123:
	;
	v1089 = v491
	goto L1
L124:
	;
	base.MemoryFill(m, v497, int32(0), v561)
	goto L126
L125:
	;
	goto L126
L126:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
	v570 = v564 + int32(base.Ui32(v565)>>(uint(int32(3))%32))&int32(536870904)
	v571 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 8))) = v571 | int64(1)<<(uint(base.I64_extend_i32_u(v565))%64)
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 16, 4)))
	v588 = int32(63)
	v590 = int32(6)
	v591 = int32(base.Ui32(v587+v588) >> (uint(v590) % 32))
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 16, 4)))
	v596 = int32(base.Ui32(v592+v588) >> (uint(v590) % 32))
	if base.Ui32(v591) < base.Ui32(v596) {
		goto L129
	} else {
		goto L130
	}
L127:
	;
	v724 = v476
	goto L108
L128:
	;
	v704 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 0, 8)))
	v705 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 8)))
	if base.Ui32(v587) < base.Ui32(v592) {
		goto L152
	} else {
		goto L153
	}
L129:
	;
	v598 = v591
	goto L131
L130:
	;
	v598 = v596
	goto L131
L131:
	;
	if base.Ui32(v598) < base.Ui32(int32(2)) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v694 = v586
	v695 = v585
	goto L128
L133:
	;
	goto L134
L134:
	;
	v602 = v585 ^ int32(-1)
	v605 = v585 + v598<<(uint(int32(3))%32)
	v606 = int32(8)
	v607 = v605 - v606
	v609 = v585 + v606
	if base.Ui32(v609) < base.Ui32(v607) {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	v675 = v665
	v676 = v666
	goto L149
L136:
	;
	v665 = v586
	v666 = v585
	goto L135
L137:
	;
	v611 = v607
	goto L139
L138:
	;
	v611 = v609
	goto L139
L139:
	;
	v612 = v602 + v611
	if base.Ui32(v612) < base.Ui32(int32(152)) {
		goto L136
	} else {
		goto L140
	}
L140:
	;
	v616 = v605 - int32(8)
	if base.Ui32(v609) < base.Ui32(v616) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v618 = v616
	goto L143
L142:
	;
	v618 = v609
	goto L143
L143:
	;
	v623 = (v618+v602)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v585) < base.Ui32(v586+v623))&base.B2i32(base.Ui32(v586) < base.Ui32(v623+v585)) != 0 {
		goto L136
	} else {
		goto L144
	}
L144:
	;
	v629 = int32(3)
	v632 = int32(base.Ui32(v612)>>(uint(v629)%32)) + int32(1)
	v634 = v632 & int32(1073741822)
	v636 = v634 << (uint(v629) % 32)
	v637 = v586 + v636
	v638 = v636 + v585
	v641 = v585
	v642 = v586
	v643 = v634
	goto L145
L145:
	;
	v649 = int32(0)
	base.Simd_p_fx108(m, v641, v642)
	v656 = int32(16)
	v661 = v643 - int32(2)
	if v661 != 0 {
		v641 = v641 + v656
		v642 = v642 + v656
		v643 = v661
		goto L145
	} else {
		goto L147
	}
L146:
	;
	if v634 == v632 {
		v694 = v637
		v695 = v638
		goto L128
	} else {
		goto L148
	}
L147:
	;
	goto L146
L148:
	;
	v665 = v637
	v666 = v638
	goto L135
L149:
	;
	v685 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 8)))
	v686 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 8))) = v685 | v686
	v689 = int32(8)
	v690 = v675 + v689
	v692 = v676 + v689
	if base.Ui32(v692) < base.Ui32(v607) {
		v675 = v690
		v676 = v692
		goto L149
	} else {
		goto L151
	}
L150:
	;
	v694 = v690
	v695 = v692
	goto L128
L151:
	;
	goto L150
L152:
	;
	v708 = v587
	goto L154
L153:
	;
	v708 = v592
	goto L154
L154:
	;
	v711 = int64(-1)
	if v708&int32(63) != 0 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v716 = int64(-1)<<(uint(base.I64_extend_i32_u(v708))%64) ^ v711
	goto L157
L156:
	;
	v716 = v711
	goto L157
L157:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 0, 8))) = v704 | v705&v716
	goto L127
L158:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v759 != 0 {
		v456 = v724
		goto L106
	} else {
		goto L163
	}
L159:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 20, 4)))
	v745 = v741 + base.I32_wrap_i64(v736)<<(uint(int32(3))%32)
	v746 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 0, 8)))
	v749 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745+int32(8))), 0, 8)))
	v750 = F__ZNK11Ordered_key20cmp_keys_by_row_dataEyy(m, v469, v746, v749)
	mBase = m.M
	v751 = m.ExcPending
	if v751 != 0 {
		goto L2
	} else {
		goto L160
	}
L160:
	;
	if v750 != 0 {
		goto L158
	} else {
		goto L161
	}
L161:
	;
	v752 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 32, 8))) = v752 + int64(1)
	F_queue_insert(m, v258, v469)
	mBase = m.M
	v757 = m.ExcPending
	if v757 != 0 {
		goto L2
	} else {
		goto L162
	}
L162:
	;
	goto L158
L163:
	;
	goto L107
L164:
	;
	v1089 = int32(1)
	goto L1
L165:
	;
	goto L166
L166:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v774 = v767
	v778 = v760
	goto L167
L167:
	;
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 4)))
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 0, 4)))
	v796 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766+int32(base.Ui32(v790)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v796)>>(uint(base.I64_extend_i32_u(v790))%64)))&int32(1) != 0 {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	v1089 = v824
	goto L1
L169:
	;
	v824 = int32(1)
	v826 = v778 - v824
	if v826 != 0 {
		v774 = v774 + int32(4)
		v778 = v826
		goto L167
	} else {
		goto L175
	}
L170:
	;
	v802 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 72, 8)))
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 4, 4)))
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 4, 4)))
	v805 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 192, 8)))
	if v802 == v805 {
		goto L169
	} else {
		goto L171
	}
L171:
	;
	v807 = int32(0)
	v808 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 88, 8)))
	if base.Ui64(v808) < base.Ui64(v724) {
		v1089 = v807
		goto L1
	} else {
		goto L172
	}
L172:
	;
	v810 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 80, 8)))
	if base.Ui64(v724) < base.Ui64(v810) {
		v1089 = v807
		goto L1
	} else {
		goto L173
	}
L173:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 48, 4)))
	v814 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812+int32(base.Ui32(base.I32_wrap_i64(v724))>>(uint(int32(6))%32))<<(uint(int32(3))%32))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v814)>>(uint(v724&int64(63))%64)))&int32(1) == int32(0) {
		v1089 = v807
		goto L1
	} else {
		goto L174
	}
L174:
	;
	goto L169
L175:
	;
	goto L168
L176:
	;
	v1089 = int32(1)
	goto L1
L177:
	;
	goto L178
L178:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v841 = v834
	v845 = v827
	goto L179
L179:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 0, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 0, 4)))
	v863 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833+int32(base.Ui32(v857)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v863)>>(uint(base.I64_extend_i32_u(v857))%64)))&int32(1) != 0 {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	v1089 = v891
	goto L1
L181:
	;
	v891 = int32(1)
	v893 = v845 - v891
	if v893 != 0 {
		v841 = v841 + int32(4)
		v845 = v893
		goto L179
	} else {
		goto L187
	}
L182:
	;
	v869 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 72, 8)))
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 4, 4)))
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 4, 4)))
	v872 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 192, 8)))
	if v869 == v872 {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v874 = int32(0)
	v875 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 88, 8)))
	if base.Ui64(v875) < base.Ui64(v267) {
		v1089 = v874
		goto L1
	} else {
		goto L184
	}
L184:
	;
	v877 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 80, 8)))
	if base.Ui64(v267) < base.Ui64(v877) {
		v1089 = v874
		goto L1
	} else {
		goto L185
	}
L185:
	;
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 48, 4)))
	v881 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v879+int32(base.Ui32(base.I32_wrap_i64(v267))>>(uint(int32(6))%32))<<(uint(int32(3))%32))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v881)>>(uint(v267&int64(63))%64)))&int32(1) == int32(0) {
		v1089 = v874
		goto L1
	} else {
		goto L186
	}
L186:
	;
	goto L181
L187:
	;
	goto L180
L188:
	;
	v1089 = base.B2i32(v1083 != int32(0))
	goto L1
L189:
	;
	if v900 == int32(0) {
		v1083 = int32(1)
		goto L188
	} else {
		goto L192
	}
L190:
	;
	goto L191
L191:
	;
	v997 = int64(-1)
	v999 = v917 + int32(1)
	if v999&int32(63) != 0 {
		goto L203
	} else {
		goto L204
	}
L192:
	;
	v928 = v914
	v937 = v916
	goto L193
L193:
	;
	v945 = int32(1)
	v947 = v928
	v952 = v910
	goto L195
L194:
	;
	goto L191
L195:
	;
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 0, 4)))
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 0, 4)))
	v962 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960+v937<<(uint(int32(3))%32))), 0, 8)))
	v963 = v962 & v947
	if v963 != int64(0) {
		goto L197
	} else {
		goto L198
	}
L196:
	;
	if v963 != int64(0) {
		v1083 = int32(1)
		goto L188
	} else {
		goto L201
	}
L197:
	;
	if base.Ui32(v945) < base.Ui32(v900) {
		v945 = v945 + int32(1)
		v947 = v963
		v952 = v952 + int32(4)
		goto L195
	} else {
		goto L200
	}
L198:
	;
	goto L199
L199:
	;
	goto L196
L200:
	;
	goto L199
L201:
	;
	v979 = v937 + int32(1)
	if v979 != v919 {
		v928 = int64(-1)
		v937 = v979
		goto L193
	} else {
		goto L202
	}
L202:
	;
	goto L194
L203:
	;
	v1007 = v997<<(uint(base.I64_extend_i32_u(v999))%64) ^ v997
	goto L205
L204:
	;
	v1007 = v997
	goto L205
L205:
	;
	if v919 != v916 {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v1010 = int64(-1)
	goto L208
L207:
	;
	v1010 = v914
	goto L208
L208:
	;
	v1011 = v1007 & v1010
	v1012 = int64(0)
	v1013 = base.B2i32(v1011 != v1012)
	if v1011 == v1012 {
		v1054 = v1013
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v1083 = v1054
	goto L188
L210:
	;
	if v900 == int32(0) {
		v1054 = v1013
		goto L209
	} else {
		goto L211
	}
L211:
	;
	v1025 = v1011
	v1030 = int32(1)
	v1033 = v910
	goto L212
L212:
	;
	v1037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 0, 4)))
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037)), 0, 4)))
	v1040 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038+v919<<(uint(int32(3))%32))), 0, 8)))
	v1041 = v1040 & v1025
	v1042 = int64(0)
	v1043 = base.B2i32(v1041 != v1042)
	if v1041 == v1042 {
		v1054 = v1043
		goto L209
	} else {
		goto L214
	}
L213:
	;
	v1054 = v1043
	goto L209
L214:
	;
	if base.Ui32(v1030) < base.Ui32(v900) {
		v1025 = v1041
		v1030 = v1030 + int32(1)
		v1033 = v1033 + int32(4)
		goto L212
	} else {
		goto L215
	}
L215:
	;
	goto L213
L216:
	;
	v1116 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v1116
	v1118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 352, 4))) = v1116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 404, 4))) = v1116
	v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 0, 4)))
	v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 644, 4)))
	v1126 = m.T0[v1125].(func(*base.Module, int32) int32)(m, v1119)
	mBase = m.M
	v1127 = m.ExcPending
	if v1127 != 0 {
		goto L2
	} else {
		goto L219
	}
L217:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v1109 = int32(base.Ui32(v1103+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v1109 == int32(0) {
		goto L216
	} else {
		goto L218
	}
L218:
	;
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	base.MemoryFill(m, v1112, int32(0), v1109)
	goto L216
L219:
	;
	return v1089
}
func F__ZN28subselect_rowid_merge_engine28cmp_keys_by_null_selectivityEPKvS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 float64
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v17 float64
	_ = v17
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v27 float64
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v8 = float64(1)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 8)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 192, 8)))
	v17 = base.F64_sub(v8, base.F64_div(base.F64_convert_i64_u(v10), base.F64_convert_i64_u(v14)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 8)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 8)))
	v27 = base.F64_sub(v8, base.F64_div(base.F64_convert_i64_u(v20), base.F64_convert_i64_u(v24)))
	if base.F64_gt(v17, v27) != 0 {
		v29 = int32(-1)
	} else {
		v29 = int32(0)
	}
	if base.F64_lt(v17, v27) != 0 {
		v31 = int32(1)
	} else {
		v31 = v29
	}
	return v31
}
func F__ZN29Create_func_geometry_from_wkb13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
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
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v88 int64
	_ = v88
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int64
	_ = v118
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l3 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v201
L2:
	;
	if v30 != 0 {
		goto L30
	} else {
		goto L31
	}
L3:
	;
	v47 = int32(0)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v48 == int32(18586424) {
		goto L18
	} else {
		goto L19
	}
L4:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v40
	v42 = int32(0)
	F_my_error(m, int32(1582), v42, v9)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L14
	} else {
		goto L16
	}
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	switch v13 - int32(1) {
	case 0:
		goto L6
	case 1:
		goto L3
	default:
		goto L4
	}
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v16 == int32(18586424) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v27 = int32(0)
	goto L9
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v27 = v25
	goto L9
L9:
	;
	goto L10
L10:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v30 = F_alloc_root(m, v28, int32(128))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L2
L14:
	;
	return int32(0)
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	v201 = v42
	goto L1
L17:
	;
	goto L22
L18:
	;
	v65 = v47
	v67 = int32(0)
	goto L17
L19:
	;
	goto L20
L20:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	if v52 == int32(18586424) {
		v65 = v47
		v67 = v56
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	v65 = v64
	v67 = v56
	goto L17
L22:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v70 = F_alloc_root(m, v68, int32(128))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v70 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L14
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	v201 = int32(0)
	goto L1
L28:
	;
	goto L29
L29:
	;
	v81 = F__ZN4ItemC2EP3THD(m, v70, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 80, 4))) = int32(0)
	v86 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 112, 1))) = uint8(v86)
	v88 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 104, 8))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 92, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 88, 4))) = v67
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 120, 8))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 84, 4))) = v81 + int32(88)
	v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 2))))
	v101 = v99 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 2))) = uint16(v101)
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 70, 2))))
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
	v105 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 2))) = uint16(v105)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(16441300)
	v109 = v104 | v103
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 70, 2))) = uint16(v109)
	v201 = v81
	goto L1
L30:
	;
	v111 = F__ZN4ItemC2EP3THD(m, v30, l1)
	mBase = m.M
	v112 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 96, 4))) = v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 112, 1))) = uint8(v112)
	v118 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 104, 8))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 88, 4))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 120, 8))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 84, 4))) = v111 + int32(88)
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 68, 2))))
	v130 = v128 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 68, 2))) = uint16(v130)
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))))
	v133 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))) = uint16(v133)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 70, 2))) = uint16(v132)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = int32(16441300)
	goto L32
L31:
	;
	goto L32
L32:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4058, 4))) = v141 & int32(-2049)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 2320, 4)))
	if v145 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 132, 4)))
	if v192 == int32(0) {
		v201 = v30
		goto L1
	} else {
		goto L44
	}
L34:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4)))
	if v148 == int32(0) {
		v179 = v145
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 40, 1))))
	v184 = v182 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 40, 1))) = uint8(v184)
	goto L33
L36:
	;
	v152 = v140 + int32(120)
	if v148 == v152 {
		v179 = v145
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v155 = v148
	v157 = v145
	goto L38
L38:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 40, 1))))
	v161 = int32(2)
	v162 = v160 | v161
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 40, 1))) = uint8(v162)
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 40, 1))))
	v166 = v164 | v161
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 40, 1))) = uint8(v166)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 4)))
	goto L40
L39:
	;
	v179 = v169
	goto L35
L40:
	;
	if v169 == int32(0) {
		goto L33
	} else {
		goto L41
	}
L41:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4)))
	if v172 == int32(0) {
		v179 = v169
		goto L35
	} else {
		goto L42
	}
L42:
	;
	if v152 != v172 {
		v155 = v172
		v157 = v169
		goto L38
	} else {
		goto L43
	}
L43:
	;
	goto L39
L44:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 40, 1))))
	v197 = v195 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 40, 1))) = uint8(v197)
	v201 = v30
	goto L1
}
func F__ZN29Json_schema_dependent_schemas14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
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
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v338 int32
	_ = v338
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = int32(1)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v18 != v17 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v338
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(8493647)
	F_my_error(m, int32(4193), int32(0), v15)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v29 = int32(0)
	v31 = l0 + int32(32)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v40 = F_my_hash_init2(m, v29, v31, v29, v33, int32(1024), v29, v29, int32(9188), v29, v29)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return int32(0)
L6:
	;
	v338 = v17
	goto L1
L7:
	;
	if v40 != 0 {
		v338 = v17
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v42 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))) = uint8(v42)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
	v46 = F_json_scan_next(m, l3)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	if v46 != 0 {
		v338 = int32(0)
		goto L1
	} else {
		goto L10
	}
L10:
	;
	goto L11
L11:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
	if v44 <= v60 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v338 = int32(0)
	goto L1
L13:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	if v62 != int32(1) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	goto L12
L16:
	;
	v314 = F_json_scan_next(m, l3)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L5
	} else {
		goto L89
	}
L17:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L18
L18:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v79 = F_json_read_keyname_chr(m, l3)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L5
	} else {
		goto L20
	}
L19:
	;
	v83 = int32(1)
	v84 = F_json_read_value(m, l3)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L5
	} else {
		goto L22
	}
L20:
	;
	if v79 == int32(0) {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	if v84 != 0 {
		v338 = v83
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v88 = F_alloc_root(m, v86, int32(8))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L5
	} else {
		goto L24
	}
L24:
	;
	if v88 == int32(0) {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v93 = v78 - v65
	v96 = F_alloc_root(m, v92, v93+int32(1))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L5
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v96
	goto L27
L27:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v101 = F_alloc_root(m, v99, int32(12))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v101 != 0 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L5
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4))) = v101
	goto L34
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v101
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	if v115 == int32(0) {
		goto L16
	} else {
		goto L35
	}
L35:
	;
	v119 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v93)), 0, 1))) = uint8(v119)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	if (v121^v65)&int32(3) != 0 {
		goto L41
	} else {
		goto L42
	}
L36:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v298 = F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m, l1, l2, l3, v297, l6)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L5
	} else {
		goto L85
	}
L37:
	;
	if v288 != 0 {
		goto L82
	} else {
		goto L83
	}
L38:
	;
	v288 = int32(0)
	v290 = v281
	goto L37
L39:
	;
	v262 = v254
	v263 = v255
	v264 = v256
	goto L76
L40:
	;
	if v244 == int32(0) {
		v281 = v245
		goto L38
	} else {
		goto L75
	}
L41:
	;
	v244 = v93
	v245 = v121
	v246 = v65
	goto L40
L42:
	;
	goto L43
L43:
	;
	v130 = int32(0)
	v131 = base.B2i32(v93 != v130)
	if v65&int32(3) == v130 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v208 == int32(0) {
		v281 = v206
		goto L38
	} else {
		goto L66
	}
L45:
	;
	v205 = v93
	v206 = v121
	v207 = v65
	v208 = v131
	goto L44
L46:
	;
	goto L47
L47:
	;
	if v93 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v205 = v93
	v206 = v121
	v207 = v65
	v208 = v131
	goto L44
L49:
	;
	goto L50
L50:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v138)
	if v138 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v288 = v93
	v290 = v121
	goto L37
L52:
	;
	goto L53
L53:
	;
	v142 = int32(1)
	v143 = v121 + v142
	v145 = v93 - v142
	v146 = int32(0)
	v149 = v65 + v142
	if v149&int32(3) == v146 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v205 = v145
	v206 = v143
	v207 = v149
	v208 = base.B2i32(v145 != v146)
	goto L44
L55:
	;
	if v145 == int32(0) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))) = uint8(v156)
	if v156 == int32(0) {
		v288 = v145
		v290 = v143
		goto L37
	} else {
		goto L57
	}
L57:
	;
	v160 = int32(2)
	v161 = v121 + v160
	v163 = v93 - v160
	v164 = int32(0)
	v167 = v65 + v160
	if v167&int32(3) == v164 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v205 = v163
	v206 = v161
	v207 = v167
	v208 = base.B2i32(v163 != v164)
	goto L44
L59:
	;
	if v163 == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v174)
	if v174 == int32(0) {
		v288 = v163
		v290 = v161
		goto L37
	} else {
		goto L61
	}
L61:
	;
	v178 = int32(3)
	v179 = v121 + v178
	v181 = v93 - v178
	v182 = int32(0)
	v185 = v65 + v178
	if v185&v178 == v182 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v205 = v181
	v206 = v179
	v207 = v185
	v208 = base.B2i32(v181 != v182)
	goto L44
L63:
	;
	if v181 == int32(0) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v192)
	if v192 == int32(0) {
		v288 = v181
		v290 = v179
		goto L37
	} else {
		goto L65
	}
L65:
	;
	v196 = int32(4)
	v201 = v93 - v196
	v205 = v201
	v206 = v121 + v196
	v207 = v65 + v196
	v208 = base.B2i32(v201 != int32(0))
	goto L44
L66:
	;
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
	if v212 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v288 = v205
	v290 = v206
	goto L37
L68:
	;
	goto L69
L69:
	;
	if base.Ui32(v205) < base.Ui32(int32(4)) {
		v244 = v205
		v245 = v206
		v246 = v207
		goto L40
	} else {
		goto L70
	}
L70:
	;
	v219 = v205
	v220 = v206
	v221 = v207
	goto L71
L71:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	v229 = int32(-2139062144)
	if (int32(16843008)-v226|v226)&v229 != v229 {
		v254 = v219
		v255 = v220
		v256 = v221
		goto L39
	} else {
		goto L73
	}
L72:
	;
	v244 = v239
	v245 = v235
	v246 = v237
	goto L40
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))) = v226
	v234 = int32(4)
	v235 = v220 + v234
	v237 = v221 + v234
	v239 = v219 - v234
	if base.Ui32(int32(3)) < base.Ui32(v239) {
		v219 = v239
		v220 = v235
		v221 = v237
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	v254 = v244
	v255 = v245
	v256 = v246
	goto L39
L76:
	;
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))) = uint8(v268)
	if v268 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v281 = v273
	goto L38
L78:
	;
	v288 = v262
	v290 = v263
	goto L37
L79:
	;
	goto L80
L80:
	;
	v272 = int32(1)
	v273 = v263 + v272
	v277 = v262 - v272
	if v277 != 0 {
		v262 = v277
		v263 = v273
		v264 = v264 + v272
		goto L76
	} else {
		goto L81
	}
L81:
	;
	goto L77
L82:
	;
	base.MemoryFill(m, v290, int32(0), v288)
	goto L84
L83:
	;
	goto L84
L84:
	;
	goto L36
L85:
	;
	if v298 != 0 {
		v338 = v83
		goto L1
	} else {
		goto L86
	}
L86:
	;
	v300 = F_my_hash_insert(m, v31, v88)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L5
	} else {
		goto L87
	}
L87:
	;
	if v300 != 0 {
		v338 = v83
		goto L1
	} else {
		goto L88
	}
L88:
	;
	goto L16
L89:
	;
	if v314 == int32(0) {
		goto L11
	} else {
		goto L90
	}
L90:
	;
	goto L15
}
func F__ZN29Sys_var_engine_optimizer_cost13global_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 float64
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 float64
	_ = v21
	var v25 int32
	_ = v25
	v5 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v8 = F___pthread_mutex_lock(m, int32(27406752))
	mBase = m.M
	if v6 != 0 {
		v12 = l2 + int32(24)
	} else {
		v12 = int32(18586312)
	}
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v15 = F__Z29get_or_create_optimizer_costsPKcm(m, v13, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
			v21 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v19)), 0, 8))) = base.F64_div(v5, v21)
		} else {
		}
		v25 = F___pthread_mutex_unlock(m, int32(27406752))
		mBase = m.M
		return base.B2i32(v15 == int32(0))
	}
}
func F__ZN29select_materialize_with_stats9send_dataER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int64
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v9 = F__ZN11select_unit9send_dataER4ListI4ItemE(m, l0, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v82
L2:
	;
	return int32(0)
L3:
	;
	if v9 != 0 {
		v82 = v9
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 508, 1))))
	if v14&int32(2) != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v18 = v14 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 508, 1))) = uint8(v18)
	return int32(0)
L6:
	;
	goto L7
L7:
	;
	v22 = int32(0)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v23 == int32(121) {
		v82 = v22
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if v23 == int32(141) {
		v82 = v22
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v28 + int64(1)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10340, 4))) = v33 | int32(65536)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	if v38 == int32(0) {
		v82 = v22
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v42 = v38
	v43 = v37
	v44 = v8
	v46 = int32(0)
	goto L11
L11:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 228, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v42)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L2
	} else {
		goto L13
	}
L12:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if base.Ui32(v69) <= base.Ui32(v75) {
		v82 = v22
		goto L1
	} else {
		goto L21
	}
L13:
	;
	if v50 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 8))) = v52 + int64(1)
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(16))), 0, 8))) = v58
	v61 = v44 + int32(8)
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8)))
	if v62 == int64(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v69 = v46
	goto L16
L16:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	if v74 != 0 {
		v42 = v74
		v43 = v73
		v44 = v44 + int32(24)
		v46 = v69
		goto L11
	} else {
		goto L20
	}
L17:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8))) = v58
	goto L19
L18:
	;
	goto L19
L19:
	;
	v69 = v46 + int32(1)
	goto L16
L20:
	;
	goto L12
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v69
	v82 = v22
	goto L1
}
func F__ZN2ib13error_or_warnD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int64
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int64
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int64
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	v9 = l0 + int32(4)
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v10 == int32(1) {
		F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m, v6+int32(20), v9)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v67 = m.ExcPending
			if v67 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
			v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 31, 1))))
			if v20 < int32(0) {
				v23 = v17
			} else {
				v23 = v6 + int32(20)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v23
			F__Z15sql_print_errorPKcz(m, int32(8517140), v6)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v67 = m.ExcPending
				if v67 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 31, 1))))
				if int32(0) <= v28 {
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
					if v32 == int32(0) {
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v36 == int32(0) {
						} else {
							v40 = F_malloc_usable_size(m, v32)
							mBase = m.M
							v43 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v40))
						}
					}
					F_dlfree(m, v32)
					mBase = m.M
				}
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857416, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v86
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86-int32(12))), 0, 4)))
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857428, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v90)), 0, 4))) = v93
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16856140)
				v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
				if v97 < int32(0) {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					if v101 == int32(0) {
					} else {
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v105 == int32(0) {
						} else {
							v109 = F_malloc_usable_size(m, v101)
							mBase = m.M
							v112 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v109))
						}
					}
					F_dlfree(m, v101)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16855732)
				v118 = F__ZNSt3__26localeD1Ev(m, l0+int32(8))
				mBase = m.M
				v119 = m.ExcPending
				if v119 != 0 {
					return
				} else {
					v122 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(56))
					mBase = m.M
					v123 = m.ExcPending
					if v123 != 0 {
						return
					} else {
						m.G0 = v6 + int32(32)
						return
					}
				}
			}
		}
	} else {
		F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m, v6+int32(20), v9)
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v67 = m.ExcPending
			if v67 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
			v52 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 31, 1))))
			if v52 < int32(0) {
				v55 = v49
			} else {
				v55 = v6 + int32(20)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v55
			F__Z17sql_print_warningPKcz(m, int32(8517140), v6+int32(16))
			mBase = m.M
			v61 = m.ExcPending
			if v61 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v67 = m.ExcPending
				if v67 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v68 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 31, 1))))
				if int32(0) <= v68 {
				} else {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
					if v72 == int32(0) {
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v76 == int32(0) {
						} else {
							v80 = F_malloc_usable_size(m, v72)
							mBase = m.M
							v83 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v80))
						}
					}
					F_dlfree(m, v72)
					mBase = m.M
				}
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857416, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v86
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86-int32(12))), 0, 4)))
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857428, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v90)), 0, 4))) = v93
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16856140)
				v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
				if v97 < int32(0) {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					if v101 == int32(0) {
					} else {
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v105 == int32(0) {
						} else {
							v109 = F_malloc_usable_size(m, v101)
							mBase = m.M
							v112 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v109))
						}
					}
					F_dlfree(m, v101)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16855732)
				v118 = F__ZNSt3__26localeD1Ev(m, l0+int32(8))
				mBase = m.M
				v119 = m.ExcPending
				if v119 != 0 {
					return
				} else {
					v122 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(56))
					mBase = m.M
					v123 = m.ExcPending
					if v123 != 0 {
						return
					} else {
						m.G0 = v6 + int32(32)
						return
					}
				}
			}
		}
	}
}
func F__ZN2ib14fatal_or_errorD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int64
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	v9 = int32(4)
	F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m, v6+v9, l0+v9)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
		v18 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))))
		if v18 < int32(0) {
			v21 = v15
		} else {
			v21 = v6 + int32(4)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v21
		if v8&int32(1) != 0 {
			v27 = int32(8517132)
		} else {
			v27 = int32(8517140)
		}
		F__Z15sql_print_errorPKcz(m, v27, v6)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v36 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))))
			if v36 < int32(0) {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
				if v40 == int32(0) {
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v44 == int32(0) {
					} else {
						v48 = F_malloc_usable_size(m, v40)
						mBase = m.M
						v51 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v48))
					}
				}
				F_dlfree(m, v40)
				mBase = m.M
			} else {
			}
			v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
			if v53 != int32(1) {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857416, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v57
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57-int32(12))), 0, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857428, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v61)), 0, 4))) = v64
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16856140)
				v68 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
				if v68 < int32(0) {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					if v72 == int32(0) {
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v76 == int32(0) {
						} else {
							v80 = F_malloc_usable_size(m, v72)
							mBase = m.M
							v83 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v80))
						}
					}
					F_dlfree(m, v72)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16855732)
				v89 = F__ZNSt3__26localeD1Ev(m, l0+int32(8))
				mBase = m.M
				v90 = m.ExcPending
				if v90 != 0 {
					return
				} else {
					v93 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(56))
					mBase = m.M
					v94 = m.ExcPending
					if v94 != 0 {
						return
					} else {
						m.G0 = v6 + int32(16)
						return
					}
				}
			} else {
				F_abort(m)
				mBase = m.M
				v99 = m.ExcPending
				if v99 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
func F__ZN2ib6logger5writeEPKcl(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE5writeEPKcl(m, l0, l1, l2)
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		return
	}
}
func F__ZN2ib6loggerlsI17rec_offsets_printEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v8 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 2))))
	if int32(0) <= v8 {
		v11 = int32(-6)
	} else {
		v11 = int32(-5)
	}
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v11)), 0, 1))))
	F__Z9rec_printRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKhmPKt(m, l0, v4, v13&int32(240), v7)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
func F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100IiEERS3_T_(m, l0, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
