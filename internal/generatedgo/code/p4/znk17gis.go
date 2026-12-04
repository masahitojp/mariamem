package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK17Gis_multi_polygon12store_shapesEP23Gcalc_shape_transporter(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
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
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v137 int32
	_ = v137
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = int32(16766824)
	v19 = int32(1)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v22 = v20 + int32(4)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v23) < base.Ui32(v22) {
		v137 = v19
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v137
L2:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, l1, v25)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v28 != 0 {
		v137 = v19
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if v25 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v34 = v22
	v40 = v25
	goto L9
L7:
	;
	goto L8
L8:
	;
	v137 = int32(0)
	goto L1
L9:
	;
	v45 = v34 + int32(5)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v46) < base.Ui32(v45) {
		v137 = v19
		goto L1
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v45
	v52 = F__ZNK11Gis_polygon12store_shapesEP23Gcalc_shape_transporter(m, v15+int32(4), l1)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	if v52 != 0 {
		v137 = v19
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v54 = int32(-1)
	v56 = v34 + int32(9)
	if base.Ui32(v46) < base.Ui32(v56) {
		v106 = v54
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v114 = v40 - int32(1)
	if v114 != 0 {
		v34 = v45 + v106
		v40 = v114
		goto L9
	} else {
		goto L29
	}
L15:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v58 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v61 = v56
	v66 = v45
	v69 = v58
	goto L19
L17:
	;
	v88 = v56
	goto L18
L18:
	;
	if base.Ui32(v46) < base.Ui32(v88) {
		v106 = v54
		goto L14
	} else {
		goto L28
	}
L19:
	;
	v72 = v66 + int32(8)
	if base.Ui32(v46) < base.Ui32(v72) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v88 = v83
	goto L18
L21:
	;
	v106 = v54
	goto L14
L22:
	;
	goto L23
L23:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if base.Ui32(int32(base.Ui32(v46-v72)>>(uint(int32(4))%32))) < base.Ui32(v74) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v106 = v54
	goto L14
L25:
	;
	goto L26
L26:
	;
	v79 = int32(4)
	v81 = v61 + v74<<(uint(v79)%32)
	v83 = v81 + v79
	v85 = v69 - int32(1)
	if v85 != 0 {
		v61 = v83
		v66 = v81
		v69 = v85
		goto L19
	} else {
		goto L27
	}
L27:
	;
	goto L20
L28:
	;
	v106 = v88 - v45
	goto L14
L29:
	;
	goto L10
}
func F__ZNK17Gis_multi_polygon8is_validEPi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v74, v74__h uint64
	_, _ = v74, v74__h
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
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 float64
	_ = v215
	var v216 float64
	_ = v216
	var v217 float64
	_ = v217
	var v218 float64
	_ = v218
	var v220 float64
	_ = v220
	var v221 float64
	_ = v221
	var v222 float64
	_ = v222
	var v224 float64
	_ = v224
	var v225 float64
	_ = v225
	var v226 float64
	_ = v226
	var v228 float64
	_ = v228
	var v230 float64
	_ = v230
	var v238 float64
	_ = v238
	var v240 float64
	_ = v240
	var v247 float64
	_ = v247
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v483 int32
	_ = v483
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var __phi566 int32
	_ = __phi566
	var v567 int32
	_ = v567
	var __phi567 int32
	_ = __phi567
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v607 int32
	_ = v607
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var __phi617 int32
	_ = __phi617
	var v618 int32
	_ = v618
	var __phi618 int32
	_ = __phi618
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v658 int32
	_ = v658
	var v665 int32
	_ = v665
	var v669 int32
	_ = v669
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v701 int32
	_ = v701
	var v715 int32
	_ = v715
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v739 int32
	_ = v739
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v767 int32
	_ = v767
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v816 int32
	_ = v816
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v857 int32
	_ = v857
	var v860 int32
	_ = v860
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v872 int32
	_ = v872
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v893 int32
	_ = v893
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v908 int32
	_ = v908
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v933 int32
	_ = v933
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v954 int32
	_ = v954
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v966 int32
	_ = v966
	var v969 int32
	_ = v969
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v979, v979__h uint64
	_, _ = v979, v979__h
	var v984 int64
	_ = v984
	var v985 int64
	_ = v985
	var v986 int64
	_ = v986
	var v987 int64
	_ = v987
	var v988 int64
	_ = v988
	var v991 int64
	_ = v991
	var v994 int32
	_ = v994
	var v995 int64
	_ = v995
	var v1001 int64
	_ = v1001
	var v1003 int64
	_ = v1003
	var v1006 int64
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1024 int32
	_ = v1024
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1045 int64
	_ = v1045
	var v1046 int64
	_ = v1046
	var v1047 int64
	_ = v1047
	var v1048 int64
	_ = v1048
	var v1049 int64
	_ = v1049
	var v1051 int64
	_ = v1051
	var v1052 int64
	_ = v1052
	var v1053 int64
	_ = v1053
	var v1056 int64
	_ = v1056
	var v1059 int32
	_ = v1059
	var v1060 int64
	_ = v1060
	var v1061 int64
	_ = v1061
	var v1068 int64
	_ = v1068
	var v1070 int64
	_ = v1070
	var v1073 int64
	_ = v1073
	var v1075 int32
	_ = v1075
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1088 int32
	_ = v1088
	var v1090 int32
	_ = v1090
	var v1093 int32
	_ = v1093
	var v1098 int32
	_ = v1098
	var v1100 int32
	_ = v1100
	var v1114 int32
	_ = v1114
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1132 int32
	_ = v1132
	var v1137, v1137__h uint64
	_, _ = v1137, v1137__h
	var v1142 int64
	_ = v1142
	var v1143 int64
	_ = v1143
	var v1144 int64
	_ = v1144
	var v1145 int64
	_ = v1145
	var v1146 int64
	_ = v1146
	var v1149 int64
	_ = v1149
	var v1152 int32
	_ = v1152
	var v1153 int64
	_ = v1153
	var v1159 int64
	_ = v1159
	var v1161 int64
	_ = v1161
	var v1164 int64
	_ = v1164
	var v1166 int32
	_ = v1166
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1203 int64
	_ = v1203
	var v1204 int64
	_ = v1204
	var v1205 int64
	_ = v1205
	var v1206 int64
	_ = v1206
	var v1207 int64
	_ = v1207
	var v1209 int64
	_ = v1209
	var v1210 int64
	_ = v1210
	var v1211 int64
	_ = v1211
	var v1214 int64
	_ = v1214
	var v1217 int32
	_ = v1217
	var v1218 int64
	_ = v1218
	var v1219 int64
	_ = v1219
	var v1226 int64
	_ = v1226
	var v1228 int64
	_ = v1228
	var v1231 int64
	_ = v1231
	var v1233 int32
	_ = v1233
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1246 int32
	_ = v1246
	var v1248 int32
	_ = v1248
	var v1251 int32
	_ = v1251
	var v1256 int32
	_ = v1256
	var v1258 int32
	_ = v1258
	var v1272 int32
	_ = v1272
	var v1275 int32
	_ = v1275
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1296 int32
	_ = v1296
	var v1297 int32
	_ = v1297
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1314 int32
	_ = v1314
	var v1317 int32
	_ = v1317
	var v1323 int32
	_ = v1323
	var v1359 int32
	_ = v1359
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1366 int32
	_ = v1366
	var v1367 int32
	_ = v1367
	var v1370 int32
	_ = v1370
	var v1377 int32
	_ = v1377
	var v1380 int32
	_ = v1380
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1387 int32
	_ = v1387
	var v1399 int32
	_ = v1399
	var v1400 int32
	_ = v1400
	var v1404 int32
	_ = v1404
	var v1417 int32
	_ = v1417
	var v1421 int32
	_ = v1421
	var v1422 int64
	_ = v1422
	var v1426 int32
	_ = v1426
	var v1428 int32
	_ = v1428
	var v1429 int64
	_ = v1429
	var v1435 int32
	_ = v1435
	var v1448 int32
	_ = v1448
	var v1454 int32
	_ = v1454
	var v1456 int32
	_ = v1456
	v3 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(208)
	m.G0 = v19
	v22 = v19 + int32(132)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = int32(104)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(8192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = v19 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v19 + int32(144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = int32(78)
	goto L1
L1:
	;
	goto L3
L2:
	;
	F__ZN14Gcalc_dyn_listD2Ev(m, v42)
	mBase = m.M
	v1454 = m.ExcPending
	if v1454 != 0 {
		goto L353
	} else {
		goto L355
	}
L3:
	;
	v42 = v19 + int32(72)
	v43 = int32(64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(8192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v19 + int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v43
	v57 = base.I32_div_u_s(int32(8184), v43)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v57
	goto L6
L4:
	;
	v1448 = v1359
	goto L2
L5:
	;
	v1428 = int32(m.ExcTag)
	v1429 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1417
	F__ZN14Gcalc_dyn_listD2Ev(m, v22)
	mBase = m.M
	v1435 = m.ExcPending
	if v1435 != 0 {
		goto L353
	} else {
		goto L354
	}
L6:
	;
	v59 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4))) = v19 + int32(112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = int32(16767788)
	v71, v71__h = 0xffefffffffffffff, 0xffefffffffffffff
	base.Simd_p_v128_store(m, v19, int32(24), v71, v71__h)
	v74, v74__h = 0x7fefffffffffffff, 0x7fefffffffffffff
	base.Simd_p_v128_store(m, v19, int32(8), v74, v74__h)
	goto L7
L7:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 84, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32, int32) int32)(m, l0, v19+int32(4))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		v1417 = v19
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L4
L9:
	;
	v1421 = int32(m.ExcTag)
	v1422 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1417
	F__ZN14Gcalc_dyn_listD2Ev(m, v42)
	mBase = m.M
	v1426 = m.ExcPending
	if v1426 != 0 {
		goto L5
	} else {
		goto L352
	}
L10:
	;
	v83 = int32(1)
	if v81 != 0 {
		v1448 = v83
		goto L2
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 196, 4))) = int32(16766824)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v88 = v86 + int32(4)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v89) < base.Ui32(v88) {
		v1448 = v83
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v92 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v92
	if v91 == v92 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v1448 = int32(0)
	goto L2
L14:
	;
	goto L15
L15:
	;
	v99 = v88
	v110 = v91
	goto L16
L16:
	;
	v114 = v99 + int32(5)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v115) < base.Ui32(v114) {
		v1448 = v83
		goto L2
	} else {
		goto L18
	}
L17:
	;
	v202 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v202
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v205 == v202 {
		v1448 = v202
		goto L2
	} else {
		goto L36
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 204, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 200, 4))) = v114
	v121 = F__ZNK11Gis_polygon8is_validEPi(m, v19+int32(196), l1)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		v1417 = v19
		goto L9
	} else {
		goto L19
	}
L19:
	;
	if v121 != 0 {
		v1448 = v83
		goto L2
	} else {
		goto L20
	}
L20:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v123 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v1448 = int32(0)
	goto L2
L22:
	;
	goto L23
L23:
	;
	v127 = int32(-1)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 200, 4)))
	v130 = v128 + int32(4)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 204, 4)))
	if base.Ui32(v131) < base.Ui32(v130) {
		v198 = v127
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v201 = v110 - int32(1)
	if v201 != 0 {
		v99 = v114 + v198
		v110 = v201
		goto L16
	} else {
		goto L35
	}
L25:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	if v133 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v136 = v130
	v139 = v128
	v142 = v133
	goto L29
L27:
	;
	v167 = v130
	goto L28
L28:
	;
	if base.Ui32(v131) < base.Ui32(v167) {
		v198 = v127
		goto L24
	} else {
		goto L34
	}
L29:
	;
	v151 = v139 + int32(8)
	if base.Ui32(v131) < base.Ui32(v151) {
		v198 = v127
		goto L24
	} else {
		goto L31
	}
L30:
	;
	v167 = v162
	goto L28
L31:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	if base.Ui32(int32(base.Ui32(v131-v151)>>(uint(int32(4))%32))) < base.Ui32(v153) {
		v198 = v127
		goto L24
	} else {
		goto L32
	}
L32:
	;
	v158 = int32(4)
	v160 = v136 + v153<<(uint(v158)%32)
	v162 = v160 + v158
	v164 = v142 - int32(1)
	if v164 != 0 {
		v136 = v162
		v139 = v160
		v142 = v164
		goto L29
	} else {
		goto L33
	}
L33:
	;
	goto L30
L34:
	;
	v198 = v167 - v128
	goto L24
L35:
	;
	goto L17
L36:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 40, 4)))
	v212 = m.T0[v211].(func(*base.Module, int32, int32, int32) int32)(m, l0, v19+int32(8), v19)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		v1417 = v19
		goto L9
	} else {
		goto L37
	}
L37:
	;
	v214 = int32(1)
	if v212 != 0 {
		v1448 = v214
		goto L2
	} else {
		goto L38
	}
L38:
	;
	v215 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8)))
	v216 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8)))
	v217 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 8)))
	v218 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 8)))
	v220 = float64(0.01)
	v221 = base.F64_abs(v215)
	v222 = base.F64_abs(v216)
	if base.F64_gt(v221, v222) != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 116, 4)))
	v257 = m.T0[v256].(func(*base.Module, int32, int32) int32)(m, l0, v19+int32(44))
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		v1417 = v19
		goto L9
	} else {
		goto L55
	}
L40:
	;
	v224 = v221
	goto L42
L41:
	;
	v224 = v222
	goto L42
L42:
	;
	v225 = base.F64_abs(v217)
	v226 = base.F64_abs(v218)
	if base.F64_gt(v225, v226) != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v228 = v225
	goto L45
L44:
	;
	v228 = v226
	goto L45
L45:
	;
	if base.F64_gt(v224, v228) != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v230 = v224
	goto L48
L47:
	;
	v230 = v228
	goto L48
L48:
	;
	if base.F64_gt(v230, float64(0.01)) != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v238 = v220
	goto L52
L50:
	;
	v247 = v220
	goto L51
L51:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 8))) = base.F64_div(base.F64_div(float64(1e+18), v247), float64(10))
	goto L39
L52:
	;
	v240 = base.F64_mul(v238, float64(10))
	if base.F64_lt(v240, v230) != 0 {
		v238 = v240
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v247 = v240
	goto L51
L54:
	;
	goto L53
L55:
	;
	if v257 != 0 {
		v1448 = v214
		goto L2
	} else {
		goto L56
	}
L56:
	;
	v259 = int32(0)
	v271 = m.G0
	v273 = v271 - int32(768)
	m.G0 = v273
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4))) = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4))) = v259
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	if v281 < int32(2) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4))) = v757
	if v757 != 0 {
		goto L230
	} else {
		goto L231
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4))) = v701
	if v701 != 0 {
		goto L211
	} else {
		goto L212
	}
L59:
	;
	v701 = v280
	goto L58
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 8, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 4))) = v281
	v288 = v273
	v289 = v280
	v292 = v281
	goto L62
L62:
	;
	if int32(4) <= v292 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v303 = v288
	v307 = v292
	goto L67
L65:
	;
	v333 = v288
	v337 = v292
	goto L66
L66:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 48, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 48, 4)))
	if v347 != v348 {
		v364 = v348
		v365 = v347
		goto L74
	} else {
		goto L75
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303+int32(20))), 0, 4))) = int32(0)
	v322 = int32(base.Ui32(v307) >> (uint(int32(1)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303+int32(16))), 0, 4))) = v322
	v324 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303+v324)), 0, 4))) = v307 - v322
	v329 = v303 + int32(12)
	if v324 <= v322 {
		v303 = v329
		v307 = v322
		goto L67
	} else {
		goto L69
	}
L68:
	;
	v333 = v329
	v337 = v322
	goto L66
L69:
	;
	goto L68
L70:
	;
	if v337 == int32(2) {
		goto L90
	} else {
		goto L91
	}
L71:
	;
	v381 = v345
	v382 = v289
	goto L70
L72:
	;
	v381 = v289
	v382 = v345
	goto L70
L73:
	;
	if int32(0) <= v354 {
		goto L71
	} else {
		goto L88
	}
L74:
	;
	if base.Ui32(v364) < base.Ui32(v365) {
		goto L83
	} else {
		goto L84
	}
L75:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 52, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 52, 4)))
	if v350 != v351 {
		v364 = v351
		v365 = v350
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 40, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 40, 4)))
	if v353 == v354 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 44, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 44, 4)))
	if v356 == v357 {
		goto L71
	} else {
		goto L80
	}
L78:
	;
	v359 = v354
	v360 = v353
	goto L79
L79:
	;
	if base.Ui32(v360) <= base.Ui32(v359) {
		goto L73
	} else {
		goto L81
	}
L80:
	;
	v359 = v357
	v360 = v356
	goto L79
L81:
	;
	if v353 < int32(0) {
		goto L71
	} else {
		goto L82
	}
L82:
	;
	goto L72
L83:
	;
	if v347 < int32(0) {
		goto L71
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	if v348 < int32(0) {
		goto L72
	} else {
		goto L87
	}
L86:
	;
	goto L72
L87:
	;
	goto L71
L88:
	;
	goto L72
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4))) = int32(0)
	v477 = v333
	v483 = v471
	goto L130
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4))) = v381
	v466 = v381
	v471 = v382
	v473 = v346
	goto L89
L91:
	;
	goto L92
L92:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 48, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 48, 4)))
	if v389 != v390 {
		v406 = v389
		v407 = v390
		goto L97
	} else {
		goto L98
	}
L93:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4))) = v457
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4))) = v456
	v466 = v456
	v471 = v461
	v473 = v463
	goto L89
L94:
	;
	v456 = v346
	v457 = v381
	v461 = v382
	goto L93
L95:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 48, 4)))
	if v419 != v390 {
		v435 = v419
		v436 = v390
		goto L115
	} else {
		goto L116
	}
L96:
	;
	if int32(0) <= v396 {
		goto L94
	} else {
		goto L111
	}
L97:
	;
	if base.Ui32(v407) < base.Ui32(v406) {
		goto L106
	} else {
		goto L107
	}
L98:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 52, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 52, 4)))
	if v392 != v393 {
		v406 = v392
		v407 = v393
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 40, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 40, 4)))
	if v395 == v396 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 44, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 44, 4)))
	if v398 == v399 {
		goto L94
	} else {
		goto L103
	}
L101:
	;
	v401 = v396
	v402 = v395
	goto L102
L102:
	;
	if base.Ui32(v402) <= base.Ui32(v401) {
		goto L96
	} else {
		goto L104
	}
L103:
	;
	v401 = v399
	v402 = v398
	goto L102
L104:
	;
	if v395 < int32(0) {
		goto L94
	} else {
		goto L105
	}
L105:
	;
	goto L95
L106:
	;
	if v389 < int32(0) {
		goto L94
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	if v390 < int32(0) {
		goto L95
	} else {
		goto L110
	}
L109:
	;
	goto L95
L110:
	;
	goto L94
L111:
	;
	goto L95
L112:
	;
	v456 = v381
	v457 = v346
	v461 = v382
	goto L93
L113:
	;
	v456 = v381
	v457 = v382
	v461 = v346
	goto L93
L114:
	;
	if int32(0) <= v425 {
		goto L112
	} else {
		goto L129
	}
L115:
	;
	if base.Ui32(v436) < base.Ui32(v435) {
		goto L124
	} else {
		goto L125
	}
L116:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 52, 4)))
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 52, 4)))
	if v421 != v422 {
		v435 = v421
		v436 = v422
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 40, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 40, 4)))
	if v425 == v424 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 44, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 44, 4)))
	if v427 == v428 {
		goto L112
	} else {
		goto L121
	}
L119:
	;
	v430 = v424
	v431 = v425
	goto L120
L120:
	;
	if base.Ui32(v430) <= base.Ui32(v431) {
		goto L114
	} else {
		goto L122
	}
L121:
	;
	v430 = v427
	v431 = v428
	goto L120
L122:
	;
	if v424 < int32(0) {
		goto L112
	} else {
		goto L123
	}
L123:
	;
	goto L113
L124:
	;
	if v419 < int32(0) {
		goto L112
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	if v390 < int32(0) {
		goto L113
	} else {
		goto L128
	}
L127:
	;
	goto L113
L128:
	;
	goto L112
L129:
	;
	goto L113
L130:
	;
	v490 = v477 - int32(12)
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
	if v491 != int32(1) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	if v491 != 0 {
		v701 = v483
		goto L58
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 48, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 48, 4)))
	if v502 != v503 {
		v522 = v502
		v523 = v503
		goto L138
	} else {
		goto L139
	}
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 4))) = v483
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4))) = int32(1)
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477-int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 4, 4))) = v499
	v288 = v477
	v289 = v473
	v292 = v499
	goto L62
L136:
	;
	v545 = base.B2i32(v543 <= int32(0))
	if v543 <= int32(0) {
		goto L153
	} else {
		goto L154
	}
L137:
	;
	if int32(0) <= v509 {
		goto L150
	} else {
		goto L151
	}
L138:
	;
	if base.Ui32(v523) < base.Ui32(v522) {
		v543 = v502>>(uint(int32(31))%32) | int32(1)
		goto L136
	} else {
		goto L146
	}
L139:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 52, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 52, 4)))
	if v505 != v506 {
		v522 = v505
		v523 = v506
		goto L138
	} else {
		goto L140
	}
L140:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 40, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 40, 4)))
	if v509 == v508 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 44, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 44, 4)))
	if v512 == v513 {
		v543 = int32(0)
		goto L136
	} else {
		goto L144
	}
L142:
	;
	v515 = v508
	v516 = v509
	goto L143
L143:
	;
	if base.Ui32(v515) <= base.Ui32(v516) {
		goto L137
	} else {
		goto L145
	}
L144:
	;
	v515 = v512
	v516 = v513
	goto L143
L145:
	;
	v543 = v508>>(uint(int32(31))%32) | int32(1)
	goto L136
L146:
	;
	if int32(0) <= v503 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v533 = int32(-1)
	goto L149
L148:
	;
	v533 = int32(1)
	goto L149
L149:
	;
	v543 = v533
	goto L136
L150:
	;
	v538 = int32(-1)
	goto L152
L151:
	;
	v538 = int32(1)
	goto L152
L152:
	;
	v543 = v538
	goto L136
L153:
	;
	v546 = v483
	goto L155
L154:
	;
	v546 = v501
	goto L155
L155:
	;
	if v543 <= int32(0) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v547 = v501
	goto L158
L157:
	;
	v547 = v483
	goto L158
L158:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 4)))
	if v548 == int32(0) {
		v681 = v547
		v683 = v546
		goto L159
	} else {
		goto L160
	}
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4))) = v683
	v477 = v490
	v483 = v547
	goto L130
L160:
	;
	v552 = v547
	v553 = v548
	v554 = v546
	goto L161
L161:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 48, 4)))
	__phi566 = v552
	__phi567 = v553
	v566 = __phi566
	v567 = __phi567
	goto L163
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4))) = v567
	v477 = v490
	v483 = v547
	goto L130
L163:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 48, 4)))
	if v578 == v564 {
		goto L168
	} else {
		goto L169
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 4))) = v554
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 4)))
	if v613 != 0 {
		goto L187
	} else {
		goto L188
	}
L165:
	;
	goto L164
L166:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 0, 4)))
	if v607 != 0 {
		__phi566 = v567
		__phi567 = v607
		v566 = __phi566
		v567 = __phi567
		goto L163
	} else {
		goto L186
	}
L167:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 40, 4)))
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 40, 4)))
	if v590 == v591 {
		goto L177
	} else {
		goto L178
	}
L168:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 52, 4)))
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 52, 4)))
	if v580 == v581 {
		goto L167
	} else {
		goto L171
	}
L169:
	;
	v583 = v564
	v584 = v578
	goto L170
L170:
	;
	if base.Ui32(v584) < base.Ui32(v583) {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	v583 = v580
	v584 = v581
	goto L170
L172:
	;
	if int32(0) <= v564 {
		goto L166
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	if v578 < int32(0) {
		goto L166
	} else {
		goto L176
	}
L175:
	;
	goto L165
L176:
	;
	goto L165
L177:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 44, 4)))
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 44, 4)))
	if v593 == v594 {
		goto L165
	} else {
		goto L180
	}
L178:
	;
	v596 = v590
	v597 = v591
	goto L179
L179:
	;
	if base.Ui32(v597) < base.Ui32(v596) {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	v596 = v593
	v597 = v594
	goto L179
L181:
	;
	if int32(0) <= v590 {
		goto L166
	} else {
		goto L184
	}
L182:
	;
	goto L183
L183:
	;
	if int32(0) <= v591 {
		goto L165
	} else {
		goto L185
	}
L184:
	;
	goto L165
L185:
	;
	goto L166
L186:
	;
	v681 = v567
	v683 = v554
	goto L159
L187:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 48, 4)))
	__phi617 = v613
	__phi618 = v554
	v617 = __phi617
	v618 = __phi618
	goto L190
L188:
	;
	v669 = v554
	goto L189
L189:
	;
	goto L162
L190:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 48, 4)))
	if v628 != v614 {
		v644 = v614
		v645 = v628
		goto L196
	} else {
		goto L197
	}
L191:
	;
	v669 = v617
	goto L189
L192:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 4)))
	if v665 != 0 {
		__phi617 = v665
		__phi618 = v617
		v617 = __phi617
		v618 = __phi618
		goto L190
	} else {
		goto L210
	}
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4))) = v567
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 0, 4)))
	if v658 == int32(0) {
		v681 = v567
		v683 = v617
		goto L159
	} else {
		goto L209
	}
L194:
	;
	if v628 < int32(0) {
		goto L192
	} else {
		goto L208
	}
L195:
	;
	if int32(0) <= v634 {
		goto L193
	} else {
		goto L207
	}
L196:
	;
	if base.Ui32(v644) <= base.Ui32(v645) {
		goto L194
	} else {
		goto L205
	}
L197:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 52, 4)))
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 52, 4)))
	if v630 != v631 {
		v644 = v630
		v645 = v631
		goto L196
	} else {
		goto L198
	}
L198:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 40, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 40, 4)))
	if v633 == v634 {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 44, 4)))
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 44, 4)))
	if v636 == v637 {
		goto L193
	} else {
		goto L202
	}
L200:
	;
	v639 = v633
	v640 = v634
	goto L201
L201:
	;
	if base.Ui32(v639) <= base.Ui32(v640) {
		goto L195
	} else {
		goto L203
	}
L202:
	;
	v639 = v636
	v640 = v637
	goto L201
L203:
	;
	if int32(0) <= v633 {
		goto L192
	} else {
		goto L204
	}
L204:
	;
	goto L193
L205:
	;
	if int32(0) <= v614 {
		goto L192
	} else {
		goto L206
	}
L206:
	;
	goto L193
L207:
	;
	goto L192
L208:
	;
	goto L193
L209:
	;
	v552 = v567
	v553 = v658
	v554 = v617
	goto L161
L210:
	;
	goto L191
L211:
	;
	v715 = v701
	goto L214
L212:
	;
	goto L213
L213:
	;
	m.G0 = v273 + int32(768)
	goto L57
L214:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 12, 4)))
	if v721 != 0 {
		goto L216
	} else {
		goto L217
	}
L215:
	;
	goto L213
L216:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 56, 4))) = int32(0)
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 12, 4)))
	if v715 == v724 {
		goto L219
	} else {
		goto L220
	}
L217:
	;
	goto L218
L218:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 16, 4)))
	if v730 != 0 {
		goto L222
	} else {
		goto L223
	}
L219:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 12, 4))) = v726
	goto L221
L220:
	;
	goto L221
L221:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 16, 4))) = int32(0)
	goto L218
L222:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 56, 4))) = int32(0)
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 12, 4)))
	if v715 == v733 {
		goto L225
	} else {
		goto L226
	}
L223:
	;
	goto L224
L224:
	;
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 4)))
	if v739 != 0 {
		v715 = v739
		goto L214
	} else {
		goto L228
	}
L225:
	;
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 12, 4))) = v735
	goto L227
L226:
	;
	goto L227
L227:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 16, 4))) = int32(0)
	goto L224
L228:
	;
	goto L215
L229:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if base.Ui32(v767) <= base.Ui32(int32(4096)) {
		goto L234
	} else {
		goto L235
	}
L230:
	;
	v759 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4))) = v759
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = v759
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4))) = v19 + int32(172)
	goto L232
L231:
	;
	goto L232
L232:
	;
	goto L229
L233:
	;
	goto L240
L234:
	;
	v774 = v19 - (v767+int32(15))&int32(-16)
	m.G0 = v774
	v779 = v774
	v780 = v774
	goto L233
L235:
	;
	goto L236
L236:
	;
	v777 = F_my_malloc(m, v767, int32(65552))
	mBase = m.M
	v778 = m.ExcPending
	if v778 != 0 {
		v1417 = v19
		goto L9
	} else {
		goto L237
	}
L237:
	;
	v779 = v777
	v780 = v19
	goto L233
L238:
	;
	v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	if v1363 != 0 {
		goto L336
	} else {
		goto L337
	}
L239:
	;
	v1359 = int32(0)
	goto L238
L240:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4)))
	if v797 != 0 {
		goto L242
	} else {
		goto L243
	}
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
	goto L239
L242:
	;
	v799 = F__ZN19Gcalc_scan_iterator4stepEv(m, v22)
	mBase = m.M
	v800 = m.ExcPending
	if v800 != 0 {
		v1417 = v780
		goto L9
	} else {
		goto L245
	}
L243:
	;
	goto L244
L244:
	;
	goto L241
L245:
	;
	if v799 != 0 {
		v1359 = int32(1)
		goto L238
	} else {
		goto L246
	}
L246:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4)))
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4)))
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4)))
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4)))
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 0, 4)))
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v806 != 0 {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	base.MemoryFill(m, v779, int32(0), v806)
	goto L249
L248:
	;
	goto L249
L249:
	;
	if v805 == v803 {
		goto L250
	} else {
		goto L251
	}
L250:
	;
	v810 = v802
	goto L252
L251:
	;
	v810 = v805
	goto L252
L252:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4)))
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 4)))
	if v812 != v801 {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v816 = v801
	goto L256
L254:
	;
	goto L255
L255:
	;
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 40, 4)))
	if v857 == int32(0) {
		goto L260
	} else {
		goto L261
	}
L256:
	;
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 20, 4)))
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 8, 4)))
	v832 = v779 + v831
	v833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 0, 1))))
	v835 = v833 ^ int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 0, 1))) = uint8(v835)
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4)))
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4)))
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 0, 4)))
	if v837 != v839 {
		v816 = v837
		goto L256
	} else {
		goto L258
	}
L257:
	;
	goto L255
L258:
	;
	goto L257
L259:
	;
	v872 = v810
	goto L266
L260:
	;
	v860 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 44, 1))))
	if v860&int32(17) != 0 {
		goto L240
	} else {
		goto L263
	}
L261:
	;
	goto L262
L262:
	;
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 40, 4)))
	if v863 != 0 {
		goto L259
	} else {
		goto L264
	}
L263:
	;
	goto L259
L264:
	;
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 44, 4)))
	if v864 == int32(32) {
		goto L240
	} else {
		goto L265
	}
L265:
	;
	goto L259
L266:
	;
	if v872 == int32(0) {
		goto L240
	} else {
		goto L268
	}
L268:
	;
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 20, 4)))
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 8, 4)))
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 44, 4)))
	if base.I32_popcnt(v887) != int32(1) {
		goto L269
	} else {
		goto L270
	}
L269:
	;
	v901 = v886 + v779
	v902 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 0, 1))))
	v903 = int32(1)
	v904 = v902 ^ v903
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 0, 1))) = uint8(v904)
	if v902 == v903 {
		goto L273
	} else {
		goto L274
	}
L270:
	;
	v893 = base.I32_ctz(v887) - int32(1)
	if base.Ui32(int32(5)) < base.Ui32(v893) {
		goto L269
	} else {
		goto L271
	}
L271:
	;
	if int32(base.Ui32(int32(45))>>(uint(v893)%32))&int32(1) != 0 {
		goto L239
	} else {
		goto L272
	}
L272:
	;
	goto L269
L273:
	;
	v950 = int32(0)
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 40, 4)))
	if v951 == v950 {
		v872 = v950
		goto L266
	} else {
		goto L283
	}
L274:
	;
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v908 == int32(0) {
		goto L273
	} else {
		goto L275
	}
L275:
	;
	v913 = v886
	v915 = v779
	v916 = v908
	goto L276
L276:
	;
	if v913 != 0 {
		goto L278
	} else {
		goto L279
	}
L277:
	;
	goto L273
L278:
	;
	v927 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 0, 1))))
	if v927 != 0 {
		goto L239
	} else {
		goto L281
	}
L279:
	;
	goto L280
L280:
	;
	v928 = int32(1)
	v933 = v916 - v928
	if v933 != 0 {
		v913 = v913 - v928
		v915 = v915 + v928
		v916 = v933
		goto L276
	} else {
		goto L282
	}
L281:
	;
	goto L280
L282:
	;
	goto L277
L283:
	;
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 44, 4)))
	if v954 == int32(32) {
		v872 = v951
		goto L266
	} else {
		goto L284
	}
L284:
	;
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 44, 4)))
	if v957 == int32(32) {
		v872 = v951
		goto L266
	} else {
		goto L285
	}
L285:
	;
	v960 = int32(12)
	v961 = v872 + v960
	v962 = int32(4)
	v963 = v951 + v962
	v964 = m.G0
	v966 = v964 - int32(32)
	m.G0 = v966
	v969 = v966 + int32(16)
	v971 = v872 + v962
	v973 = v951 + v960
	v974 = int32(0)
	v979, v979__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v969, v974, v979, v979__h)
	v984 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971)), 4, 4))))
	v985 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 4, 4))))
	v986 = v984 * v985
	v987 = int64(1000000000)
	v988 = base.I64_div_u_s(v986, v987)
	v991 = v986 - v988*v987
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966+int32(28))), 0, 4))) = uint32(v991)
	v994 = v966 + int32(24)
	v995 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 0, 4))))
	v1001 = v984*(v995&int64(2147483647)) + v988&int64(4294967295)
	v1003 = base.I64_div_u_s(v1001, v987)
	v1006 = v1001 - v1003*v987
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 0, 4))) = uint32(v1006)
	v1008 = base.I32_wrap_i64(v1003)
	if v1008 == v974 {
		goto L287
	} else {
		goto L288
	}
L286:
	;
	v1132 = int32(0)
	v1137, v1137__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v966, v1132, v1137, v1137__h)
	v1142 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 4, 4))))
	v1143 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 4, 4))))
	v1144 = v1142 * v1143
	v1145 = int64(1000000000)
	v1146 = base.I64_div_u_s(v1144, v1145)
	v1149 = v1144 - v1146*v1145
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966+int32(12))), 0, 4))) = uint32(v1149)
	v1152 = v966 + int32(8)
	v1153 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 0, 4))))
	v1159 = v1142*(v1153&int64(2147483647)) + v1146&int64(4294967295)
	v1161 = base.I64_div_u_s(v1159, v1145)
	v1164 = v1159 - v1161*v1145
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 0, 4))) = uint32(v1164)
	v1166 = base.I32_wrap_i64(v1161)
	if v1166 == v1132 {
		goto L306
	} else {
		goto L307
	}
L287:
	;
	v1045 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 0, 4))))
	v1046 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971)), 0, 4))))
	v1047 = int64(2147483647)
	v1048 = v1046 & v1047
	v1049 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 4, 4))))
	v1051 = v1045 + v1048*v1049
	v1052 = int64(1000000000)
	v1053 = base.I64_div_u_s(v1051, v1052)
	v1056 = v1051 - v1053*v1052
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 0, 4))) = uint32(v1056)
	v1059 = v966 + int32(20)
	v1060 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 4))))
	v1061 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 0, 4))))
	v1068 = v1060 + (v1061&v1047*v1048 + v1053&int64(4294967295))
	v1070 = base.I64_div_u_s(v1068, v1052)
	v1073 = v1068 - v1070*v1052
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 4))) = uint32(v1073)
	v1075 = base.I32_wrap_i64(v1070)
	if v1075 == int32(0) {
		goto L293
	} else {
		goto L294
	}
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966+int32(20))), 0, 4))) = v1008
	if base.Ui32(v1008) < base.Ui32(int32(1000000000)) {
		goto L287
	} else {
		goto L289
	}
L289:
	;
	v1019 = v969
	v1021 = v1008
	goto L290
L290:
	;
	v1024 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019+v1024)), 0, 4))) = v1021 - int32(1000000000)
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 0, 4)))
	v1031 = v1029 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 0, 4))) = v1031
	if base.Ui32(int32(999999999)) < base.Ui32(v1031) {
		v1019 = v1019 - v1024
		v1021 = v1031
		goto L290
	} else {
		goto L292
	}
L291:
	;
	goto L287
L292:
	;
	goto L291
L293:
	;
	v1114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 12, 4)))
	if v1114 != 0 {
		goto L300
	} else {
		goto L301
	}
L294:
	;
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 4)))
	v1079 = v1078 + v1075
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 4))) = v1079
	if base.Ui32(v1079) < base.Ui32(int32(1000000000)) {
		goto L293
	} else {
		goto L295
	}
L295:
	;
	v1088 = v969 - int32(4)
	v1090 = v1079
	goto L296
L296:
	;
	v1093 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088+v1093)), 0, 4))) = v1090 - int32(1000000000)
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 0, 4)))
	v1100 = v1098 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 0, 4))) = v1100
	if base.Ui32(int32(999999999)) < base.Ui32(v1100) {
		v1088 = v1088 - v1093
		v1090 = v1100
		goto L296
	} else {
		goto L298
	}
L297:
	;
	goto L293
L298:
	;
	goto L297
L299:
	;
	goto L286
L300:
	;
	v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 4)))
	v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 0, 4)))
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 4))) = v1124 | (v1125^v1126)&int32(-2147483648)
	goto L299
L301:
	;
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966+int32(24))), 0, 4)))
	if v1117 != 0 {
		goto L300
	} else {
		goto L302
	}
L302:
	;
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966+int32(20))), 0, 4)))
	if v1120 != 0 {
		goto L300
	} else {
		goto L303
	}
L303:
	;
	v1121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 4)))
	if v1121 == int32(0) {
		goto L299
	} else {
		goto L304
	}
L304:
	;
	goto L300
L305:
	;
	v1290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 16, 4)))
	v1291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 0, 4)))
	if v1291 != v1290 {
		v1303 = v1290
		v1304 = v1291
		goto L325
	} else {
		goto L326
	}
L306:
	;
	v1203 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 0, 4))))
	v1204 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 0, 4))))
	v1205 = int64(2147483647)
	v1206 = v1204 & v1205
	v1207 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 4, 4))))
	v1209 = v1203 + v1206*v1207
	v1210 = int64(1000000000)
	v1211 = base.I64_div_u_s(v1209, v1210)
	v1214 = v1209 - v1211*v1210
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 0, 4))) = uint32(v1214)
	v1217 = v966 + int32(4)
	v1218 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1217)), 0, 4))))
	v1219 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 0, 4))))
	v1226 = v1218 + (v1219&v1205*v1206 + v1211&int64(4294967295))
	v1228 = base.I64_div_u_s(v1226, v1210)
	v1231 = v1226 - v1228*v1210
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1217)), 0, 4))) = uint32(v1231)
	v1233 = base.I32_wrap_i64(v1228)
	if v1233 == int32(0) {
		goto L312
	} else {
		goto L313
	}
L307:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966+int32(4))), 0, 4))) = v1166
	if base.Ui32(v1166) < base.Ui32(int32(1000000000)) {
		goto L306
	} else {
		goto L308
	}
L308:
	;
	v1177 = v966
	v1179 = v1166
	goto L309
L309:
	;
	v1182 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177+v1182)), 0, 4))) = v1179 - int32(1000000000)
	v1187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177)), 0, 4)))
	v1189 = v1187 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177)), 0, 4))) = v1189
	if base.Ui32(int32(999999999)) < base.Ui32(v1189) {
		v1177 = v1177 - v1182
		v1179 = v1189
		goto L309
	} else {
		goto L311
	}
L310:
	;
	goto L306
L311:
	;
	goto L310
L312:
	;
	v1272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 12, 4)))
	if v1272 != 0 {
		goto L319
	} else {
		goto L320
	}
L313:
	;
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 0, 4)))
	v1237 = v1236 + v1233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 0, 4))) = v1237
	if base.Ui32(v1237) < base.Ui32(int32(1000000000)) {
		goto L312
	} else {
		goto L314
	}
L314:
	;
	v1246 = v966 - int32(4)
	v1248 = v1237
	goto L315
L315:
	;
	v1251 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246+v1251)), 0, 4))) = v1248 - int32(1000000000)
	v1256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246)), 0, 4)))
	v1258 = v1256 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246)), 0, 4))) = v1258
	if base.Ui32(int32(999999999)) < base.Ui32(v1258) {
		v1246 = v1246 - v1251
		v1248 = v1258
		goto L315
	} else {
		goto L317
	}
L316:
	;
	goto L312
L317:
	;
	goto L316
L318:
	;
	goto L305
L319:
	;
	v1282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 0, 4)))
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 0, 4)))
	v1284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 0, 4))) = v1282 | (v1283^v1284)&int32(-2147483648)
	goto L318
L320:
	;
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966+int32(8))), 0, 4)))
	if v1275 != 0 {
		goto L319
	} else {
		goto L321
	}
L321:
	;
	v1278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966+int32(4))), 0, 4)))
	if v1278 != 0 {
		goto L319
	} else {
		goto L322
	}
L322:
	;
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 0, 4)))
	if v1279 == int32(0) {
		goto L318
	} else {
		goto L323
	}
L323:
	;
	goto L319
L324:
	;
	m.G0 = v966 + int32(32)
	if v1317 == int32(0) {
		goto L239
	} else {
		goto L334
	}
L325:
	;
	if base.Ui32(v1304) < base.Ui32(v1303) {
		v1317 = v1290>>(uint(int32(31))%32) | int32(1)
		goto L324
	} else {
		goto L330
	}
L326:
	;
	v1293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 20, 4)))
	v1294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 4, 4)))
	if v1293 != v1294 {
		v1303 = v1293
		v1304 = v1294
		goto L325
	} else {
		goto L327
	}
L327:
	;
	v1296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 24, 4)))
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 8, 4)))
	if v1296 != v1297 {
		v1303 = v1296
		v1304 = v1297
		goto L325
	} else {
		goto L328
	}
L328:
	;
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 28, 4)))
	v1301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 12, 4)))
	if v1300 == v1301 {
		v1317 = int32(0)
		goto L324
	} else {
		goto L329
	}
L329:
	;
	v1303 = v1300
	v1304 = v1301
	goto L325
L330:
	;
	if int32(0) <= v1291 {
		goto L331
	} else {
		goto L332
	}
L331:
	;
	v1314 = int32(-1)
	goto L333
L332:
	;
	v1314 = int32(1)
	goto L333
L333:
	;
	v1317 = v1314
	goto L324
L334:
	;
	v1323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 40, 4)))
	v872 = v1323
	goto L266
L335:
	;
	F__ZN19Gcalc_scan_iterator5resetEv(m, v22)
	mBase = m.M
	v1399 = m.ExcPending
	if v1399 != 0 {
		v1417 = v780
		goto L9
	} else {
		goto L349
	}
L336:
	;
	v1364 = m.G0
	v1366 = v1364 - int32(16)
	v1367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4)))
	if v1367 != 0 {
		goto L339
	} else {
		goto L340
	}
L337:
	;
	goto L338
L338:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4))) = v19 + int32(112)
	goto L335
L339:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 0, 4))) = int32(0)
	goto L341
L340:
	;
	goto L341
L341:
	;
	v1370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 12, 4))) = v1370
	if v1370 == int32(0) {
		goto L343
	} else {
		goto L344
	}
L342:
	;
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1384)), 0, 4))) = v1385
	v1387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v1387
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4))) = int32(0)
	goto L338
L343:
	;
	v1384 = v1366 + int32(12)
	goto L342
L344:
	;
	goto L345
L345:
	;
	v1377 = v1370
	goto L346
L346:
	;
	v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 0, 4)))
	if v1380 != 0 {
		v1377 = v1380
		goto L346
	} else {
		goto L348
	}
L347:
	;
	v1384 = v1377
	goto L342
L348:
	;
	goto L347
L349:
	;
	v1400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if base.Ui32(v1400) < base.Ui32(int32(4097)) {
		v1448 = v1359
		goto L2
	} else {
		goto L350
	}
L350:
	;
	F_my_free(m, v779)
	mBase = m.M
	v1404 = m.ExcPending
	if v1404 != 0 {
		v1417 = v780
		goto L9
	} else {
		goto L351
	}
L351:
	;
	goto L8
L352:
	;
	{
		m.ExcTag = uint32(v1421)
		m.ExcVals[0] = uint64(v1422)
		m.ExcPending = 1
	}
	goto L5
L353:
	;
	return int32(0)
L354:
	;
	{
		m.ExcTag = uint32(v1428)
		m.ExcVals[0] = uint64(v1429)
		m.ExcPending = 1
	}
	goto L353
L355:
	;
	F__ZN14Gcalc_dyn_listD2Ev(m, v22)
	mBase = m.M
	v1456 = m.ExcPending
	if v1456 != 0 {
		goto L353
	} else {
		goto L356
	}
L356:
	;
	m.G0 = v19 + int32(208)
	return v1448
}
func F__ZNK17Gis_multi_polygon8simplifyEP6Stringd(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int64
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v191 int64
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v267 int32
	_ = v267
	var v274 int32
	_ = v274
	v4 = int32(0)
	v12, v12__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 + int32(-64)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4))) = v4
	v20 = int32(1)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 84, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, l0, v14+int32(-4))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 - int32(-64)
	return v274
L2:
	;
	return int32(0)
L3:
	;
	if v25 != 0 {
		v274 = v20
		goto L1
	} else {
		goto L4
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	v32 = l1 + int32(4)
	v34 = F__ZN13Binary_string11realloc_rawEm(m, v32, int32(14))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v34 != 0 {
		v274 = v20
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v37 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 13, 1))) = uint8(v37)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v40)), 0, 4))) = v37
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v44 + int32(5)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v50 = int32(4)
	v52 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v48+v50)), 0, 1))) = uint8(v52)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v55)), 0, 4))) = int32(6)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v61 = v59 + v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v61
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v61)), 0, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v67 + v50
	v72 = v14 + int32(-60)
	v74 = v14 + int32(-36)
	v82 = v4
	v83 = v52
	goto L7
L7:
	;
	goto L10
L9:
	;
	v82 = v231
	v83 = v83 + int32(1)
	goto L7
L10:
	;
	goto L14
L11:
	;
	goto L9
L12:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L2
	} else {
		goto L81
	}
L13:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
	if v250 == int32(0) {
		goto L9
	} else {
		goto L79
	}
L14:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
	if base.Ui32(v83) <= base.Ui32(v89) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	goto L13
L16:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L12
	} else {
		goto L78
	}
L17:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))))
	if v232 == int32(0) {
		goto L13
	} else {
		goto L76
	}
L18:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))))
	if v218 != 0 {
		goto L65
	} else {
		goto L66
	}
L19:
	;
	v91, v91__h = 0x0, 0x0
	v92 = int32(0)
	base.Simd_p_v128_store(m, v74, v92, v91, v91__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 2))) = uint16(v92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(18521900)
	goto L22
L20:
	;
	goto L21
L21:
	;
	if v89 == v82 {
		v274 = int32(1)
		goto L1
	} else {
		goto L64
	}
L22:
	;
	v99 = F__ZN13Binary_string10real_allocEm(m, v74, int32(0))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v101 = int32(0)
	base.Simd_p_v128_store(m, v72, v101, v12, v12__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 2))) = uint16(v101)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(18521900)
	goto L26
L24:
	;
	goto L16
L25:
	;
	goto L23
L26:
	;
	v108 = F__ZN13Binary_string10real_allocEm(m, v72, int32(0))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v190 = int32(m.ExcTag)
	v191 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
	if v194 == int32(1) {
		goto L53
	} else {
		goto L54
	}
L29:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v111)), 0, 4))) = int32(0)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v115 + int32(4)
	goto L30
L30:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 112, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32, int32, int32) int32)(m, l0, v83, v14+int32(-40))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v168 = int32(m.ExcTag)
	v169 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))))
	if v172 == int32(1) {
		goto L45
	} else {
		goto L46
	}
L33:
	;
	if v123 != 0 {
		goto L18
	} else {
		goto L34
	}
L34:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	if base.Ui32(v125) < base.Ui32(int32(9)) {
		goto L18
	} else {
		goto L35
	}
L35:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 5, 4)))
	if base.Ui32(v129-int32(8)) < base.Ui32(int32(-7)) {
		goto L18
	} else {
		goto L36
	}
L36:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129<<(uint(int32(2))%32))), 18561200, 4)))
	if v136 == int32(0) {
		goto L18
	} else {
		goto L37
	}
L37:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4)))
	v142 = m.T0[v141].(func(*base.Module, int32) int32)(m, v14+int32(-16))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L32
	} else {
		goto L38
	}
L38:
	;
	if v142 == int32(0) {
		goto L18
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 4))) = v128 + v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v128 + int32(9)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 72, 4)))
	v153 = m.T0[v152].(func(*base.Module, int32, int32, float64) int32)(m, v142, v16, l2)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L32
	} else {
		goto L40
	}
L40:
	;
	if v153 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v231 = v82 + int32(1)
	goto L17
L42:
	;
	goto L43
L43:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v158 = int32(4)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v163 = F__ZN6String6appendEPKcm(m, l1, v157+v158, v160-v158)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L32
	} else {
		goto L44
	}
L44:
	;
	v231 = v82
	goto L17
L45:
	;
	v175 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))) = uint8(v175)
	goto L48
L46:
	;
	goto L47
L47:
	;
	{
		m.ExcTag = uint32(v168)
		m.ExcVals[0] = uint64(v169)
		m.ExcPending = 1
	}
	goto L28
L48:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	F_my_free(m, v177)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L47
L50:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L28
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L53:
	;
	v197 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v197)
	goto L56
L54:
	;
	goto L55
L55:
	;
	goto L61
L56:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	F_my_free(m, v199)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L55
L58:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L16
	} else {
		goto L60
	}
L59:
	;
	goto L57
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L61:
	;
	{
		m.ExcTag = uint32(v190)
		m.ExcVals[0] = uint64(v191)
		m.ExcPending = 1
	}
	goto L63
L63:
	;
	goto L16
L64:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 9, 4))) = v89 - v82
	v274 = int32(0)
	goto L1
L65:
	;
	v219 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))) = uint8(v219)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	F_my_free(m, v221)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L16
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
	if v224 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L67
L69:
	;
	v225 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v225)
	goto L72
L70:
	;
	goto L71
L71:
	;
	v274 = int32(1)
	goto L1
L72:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	F_my_free(m, v227)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L71
L74:
	;
	goto L12
L75:
	;
	goto L73
L76:
	;
	v235 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))) = uint8(v235)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	F_my_free(m, v237)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L16
	} else {
		goto L77
	}
L77:
	;
	goto L15
L78:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L79:
	;
	v253 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v253)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	F_my_free(m, v255)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L12
	} else {
		goto L80
	}
L80:
	;
	goto L11
L81:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
