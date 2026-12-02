package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z20check_mysql50_prefixPKc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v3 == int32(35) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = int32(8912097)
	goto L6
L2:
	;
	v59 = int32(0)
	goto L3
L3:
	;
	return v59
L4:
	;
	v59 = base.B2i32(v47-v49 == int32(0))
	goto L3
L6:
	;
	goto L7
L7:
	;
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v13 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	goto L4
L9:
	;
	v45 = v6
	v47 = int32(0)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v21 = l0 + int32(1)
	v22 = v6
	v23 = int32(8)
	v24 = v13
	goto L13
L12:
	;
	v45 = v41
	v47 = v43
	goto L8
L13:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v24 != v26 {
		v41 = v22
		v43 = v24
		goto L12
	} else {
		goto L15
	}
L14:
	;
	v41 = v35
	v43 = int32(0)
	goto L12
L15:
	;
	if v26 == int32(0) {
		v41 = v22
		v43 = v24
		goto L12
	} else {
		goto L16
	}
L16:
	;
	if v23 == int32(0) {
		v41 = v22
		v43 = v24
		goto L12
	} else {
		goto L17
	}
L17:
	;
	v32 = int32(1)
	v35 = v22 + v32
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	if v36 != 0 {
		v21 = v21 + v32
		v22 = v35
		v23 = v23 - v32
		v24 = v36
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L14
}
func F__Z20check_reserved_wordsPK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = v4 - int32(5)
	if base.Ui32(v6) <= base.Ui32(int32(2)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6<<(uint(int32(2))%32))), 16435980, 4)))
	v13 = int32(0)
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	if v16 == v13 {
		v39 = v12
		v41 = v13
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v49 = int32(0)
	goto L3
L3:
	;
	return v49
L4:
	;
	v49 = base.B2i32(v43-v45 == int32(0))
	goto L3
L5:
	;
	v43 = F_tolower(m, v41)
	mBase = m.M
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	v45 = F_tolower(m, v44)
	mBase = m.M
	goto L4
L6:
	;
	v21 = v9 + int32(1)
	v22 = v12
	v23 = v16
	goto L7
L7:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v26 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v39 = v34
	v41 = v13
	goto L5
L9:
	;
	v39 = v22
	v41 = v23
	goto L5
L10:
	;
	goto L11
L11:
	;
	if v23 == v26 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v33 = int32(1)
	v34 = v22 + v33
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	if v35 != 0 {
		v21 = v21 + v33
		v22 = v34
		v23 = v35
		goto L7
	} else {
		goto L15
	}
L13:
	;
	v30 = F_tolower(m, v23)
	mBase = m.M
	v31 = F_tolower(m, v26)
	mBase = m.M
	if v30 == v31 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v39 = v22
	v41 = v23
	goto L5
L15:
	;
	goto L8
}
func F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int64
	_ = v10
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
	var v71 int32
	_ = v71
	var v72 int64
	_ = v72
	var v73 int64
	_ = v73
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
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int64
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v102 int64
	_ = v102
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int64
	_ = v125
	var v157 int32
	_ = v157
	var v159 int64
	_ = v159
	var v190 int32
	_ = v190
	var v192 int64
	_ = v192
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int64
	_ = v204
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v237 int32
	_ = v237
	var v240 int64
	_ = v240
	var v244 int32
	_ = v244
	var v253 int64
	_ = v253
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
	var v265 int64
	_ = v265
	var v269 int32
	_ = v269
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v316 int32
	_ = v316
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v332 int32
	_ = v332
	var v341 int32
	_ = v341
	var v342 int64
	_ = v342
	var v353 int64
	_ = v353
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int64
	_ = v397
	var v398 int32
	_ = v398
	var v405 int64
	_ = v405
	var v406 int64
	_ = v406
	var v411 int64
	_ = v411
	var v441 int64
	_ = v441
	var v445 int64
	_ = v445
	var v456 int32
	_ = v456
	var v457 int64
	_ = v457
	var v468 int64
	_ = v468
	var v476 int64
	_ = v476
	var v477 int32
	_ = v477
	var v479 int64
	_ = v479
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v487 int64
	_ = v487
	var v490 int64
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v506 int32
	_ = v506
	var v522, v522__h uint64
	_, _ = v522, v522__h
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v535 int32
	_ = v535
	var v542 int64
	_ = v542
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v559 int64
	_ = v559
	var v560 int32
	_ = v560
	var v562 int64
	_ = v562
	var v569 int64
	_ = v569
	var v572 int64
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v580 int64
	_ = v580
	var v586 int32
	_ = v586
	var v589 int64
	_ = v589
	var v592 int64
	_ = v592
	var v593 int64
	_ = v593
	var v597 int32
	_ = v597
	var v599 int64
	_ = v599
	var v600 int64
	_ = v600
	var v602 int64
	_ = v602
	var v607 int64
	_ = v607
	var v614 int64
	_ = v614
	var v615 int64
	_ = v615
	var v620 int64
	_ = v620
	var v627 int64
	_ = v627
	var v628 int64
	_ = v628
	var v633 int64
	_ = v633
	var v640 int64
	_ = v640
	var v641 int64
	_ = v641
	var v643 int32
	_ = v643
	var v647 int32
	_ = v647
	var v648 int64
	_ = v648
	var v651 int32
	_ = v651
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v701 int32
	_ = v701
	var v706 int32
	_ = v706
	var v712 int32
	_ = v712
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v725 int32
	_ = v725
	var v730 int32
	_ = v730
	var v736 int32
	_ = v736
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v749 int32
	_ = v749
	var v754 int32
	_ = v754
	var v760 int32
	_ = v760
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v777 int32
	_ = v777
	var v778 int64
	_ = v778
	var v779 int32
	_ = v779
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v824 int32
	_ = v824
	var v829 int32
	_ = v829
	var v835 int32
	_ = v835
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v852 int32
	_ = v852
	var v853 int64
	_ = v853
	var v859 int32
	_ = v859
	var v862 int32
	_ = v862
	var v865 int64
	_ = v865
	var v866 int32
	_ = v866
	var v868 int64
	_ = v868
	var v875 int64
	_ = v875
	var v878 int64
	_ = v878
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v886 int64
	_ = v886
	var v892 int32
	_ = v892
	var v895 int64
	_ = v895
	var v898 int64
	_ = v898
	var v899 int64
	_ = v899
	var v903 int32
	_ = v903
	var v905 int64
	_ = v905
	var v906 int64
	_ = v906
	var v908 int64
	_ = v908
	var v913 int64
	_ = v913
	var v920 int64
	_ = v920
	var v921 int64
	_ = v921
	var v926 int64
	_ = v926
	var v933 int64
	_ = v933
	var v934 int64
	_ = v934
	var v939 int64
	_ = v939
	var v946 int64
	_ = v946
	var v947 int64
	_ = v947
	var v949 int32
	_ = v949
	var v954 int64
	_ = v954
	var v961 int32
	_ = v961
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v996 int64
	_ = v996
	var v1007 int64
	_ = v1007
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1020 int32
	_ = v1020
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1026 int32
	_ = v1026
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1043 int32
	_ = v1043
	var v1046 int32
	_ = v1046
	var v1048 int32
	_ = v1048
	var v1057 int32
	_ = v1057
	var v1061 int32
	_ = v1061
	var v1063 int32
	_ = v1063
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1089 int32
	_ = v1089
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1098 int32
	_ = v1098
	var v1099, v1099__h uint64
	_, _ = v1099, v1099__h
	var v1104 int32
	_ = v1104
	var v1107 int32
	_ = v1107
	var v1112 int32
	_ = v1112
	var v1122 int32
	_ = v1122
	var v1152 int64
	_ = v1152
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1171 int32
	_ = v1171
	var v1181 int64
	_ = v1181
	var v1192 int64
	_ = v1192
	var v1199 int32
	_ = v1199
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1204 int32
	_ = v1204
	var v1206 int32
	_ = v1206
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1220 int32
	_ = v1220
	var v1222 int64
	_ = v1222
	var v1233 int64
	_ = v1233
	var v1240 int32
	_ = v1240
	var v1243 int32
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1256 int64
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1267 int64
	_ = v1267
	var v1277 int64
	_ = v1277
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1282 int32
	_ = v1282
	var v1286 int32
	_ = v1286
	var v1288 int32
	_ = v1288
	var v1291 int32
	_ = v1291
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1312 int32
	_ = v1312
	var v1317 int32
	_ = v1317
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1335 int32
	_ = v1335
	var v1337 int32
	_ = v1337
	var v1338 int64
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1349 int64
	_ = v1349
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1360 int32
	_ = v1360
	var v1361 int32
	_ = v1361
	var v1362 int32
	_ = v1362
	var v1364 int32
	_ = v1364
	var v1365 int32
	_ = v1365
	var v1366 int32
	_ = v1366
	var v1369 int32
	_ = v1369
	var v1374 int32
	_ = v1374
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1383 int32
	_ = v1383
	var v1387 int32
	_ = v1387
	var v1390 int64
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1394 int32
	_ = v1394
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1413 int32
	_ = v1413
	var v1417 int32
	_ = v1417
	var v1418 int32
	_ = v1418
	var v1420 int32
	_ = v1420
	var v1423 int32
	_ = v1423
	var v1427 int32
	_ = v1427
	var v1429 int32
	_ = v1429
	var v1431 int32
	_ = v1431
	var v1432 int64
	_ = v1432
	var v1433 int64
	_ = v1433
	var v1435 int32
	_ = v1435
	var v1438 int32
	_ = v1438
	var v1440 int32
	_ = v1440
	var v1442 int32
	_ = v1442
	var v1445 int32
	_ = v1445
	var v1446 int32
	_ = v1446
	var v1448 int32
	_ = v1448
	var v1449 int32
	_ = v1449
	var v1454 int32
	_ = v1454
	var v1456 int32
	_ = v1456
	var v1458 int64
	_ = v1458
	var v1466 int64
	_ = v1466
	var v1467 int64
	_ = v1467
	var v1469 int64
	_ = v1469
	var v1470 int64
	_ = v1470
	var v1479 int32
	_ = v1479
	var v1481 int32
	_ = v1481
	var v1482 int32
	_ = v1482
	var v1487 int32
	_ = v1487
	var v1491 int64
	_ = v1491
	var v1499 int64
	_ = v1499
	var v1500 int64
	_ = v1500
	var v1502 int64
	_ = v1502
	var v1503 int64
	_ = v1503
	var v1510 int32
	_ = v1510
	var v1513 int32
	_ = v1513
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1523 int64
	_ = v1523
	var v1529 int32
	_ = v1529
	var v1531 int32
	_ = v1531
	var v1534 int32
	_ = v1534
	var v1540 int32
	_ = v1540
	var v1545 int32
	_ = v1545
	var v1547 int32
	_ = v1547
	var v1551 int32
	_ = v1551
	var v1552 int32
	_ = v1552
	var v1554 int32
	_ = v1554
	var v1557 int32
	_ = v1557
	var v1561 int32
	_ = v1561
	var v1572 int32
	_ = v1572
	var v1574 int32
	_ = v1574
	var v1584 int32
	_ = v1584
	v6 = int32(0)
	v10 = int64(0)
	v28 = m.G0
	v30 = v28 - int32(32)
	m.G0 = v30
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612240, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4))) = v37
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612244, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4))) = v6
	v49 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	v52 = l0
	v53 = l1
	v54 = l2
	v55 = l3
	v56 = l4
	v57 = v30
	v58 = v40
	v61 = v49
	v66 = v6
	v67 = v33
	v68 = v35 - int32(4)
	v69 = v10
	v70 = base.I64_extend_i32_u(v33)
	v71 = base.B2i32(l3 == int32(255))
	v72 = v10
	v73 = v10
	goto L4
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8519471), int32(8704347), int32(1616))
	mBase = m.M
	v1584 = m.ExcPending
	if v1584 != 0 {
		goto L46
	} else {
		goto L232
	}
L2:
	;
	v1510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1487)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612240, 0, 4))) = v1510
	v1513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1487)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612244, 0, 4))) = v1513
	v1515 = base.I32_wrap_i64(v1491)
	v1516 = int32(3)
	v1523 = base.I64_extend_i32_u(v1513) + base.I64_extend_i32_u(v1510)<<(uint(v1500)%64)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v1515&v1516<<(uint(v1516)%32), int32(27587392), 8))), uint64(v1523))
	if v1502 != int64(0) {
		goto L219
	} else {
		goto L220
	}
L3:
	;
	if v1456 == int32(0) {
		v1482 = v1449
		v1487 = v1454
		v1491 = v1458
		v1499 = v1466
		v1500 = v1467
		v1502 = v1469
		v1503 = v1470
		goto L2
	} else {
		goto L217
	}
L4:
	;
	v81 = v52
	v82 = v53
	v83 = v54
	v84 = v55
	v85 = v56
	v86 = v57
	v88 = base.B2i32(v58 == int32(0))
	v90 = v61
	v95 = v66
	v96 = v67
	v97 = v68
	v98 = v69
	v99 = v70
	v100 = v71
	v101 = v72
	v102 = v73
	goto L7
L5:
	;
	v1448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
	v1449 = v81
	v1454 = v86
	v1456 = v1448
	v1458 = v1338
	v1466 = v1433
	v1467 = v99
	v1469 = v1349
	v1470 = v1432
	goto L3
L6:
	;
	v1356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4)))
	v1357 = int32(3)
	v1360 = v1335 - v1357
	v1361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v1362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1361)), 0, 4)))
	m.T0[v1362].(func(*base.Module, int32, int32, int32, int32))(m, v86, v82, v1339+v1357, v1360)
	mBase = m.M
	v1364 = m.ExcPending
	if v1364 != 0 {
		goto L46
	} else {
		goto L191
	}
L7:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	if v88&int32(1) != 0 {
		goto L19
	} else {
		goto L20
	}
L8:
	;
	if v100 != 0 {
		v1449 = v81
		v1454 = v86
		v1456 = v1220
		v1458 = v1222
		v1466 = v98
		v1467 = v99
		v1469 = v1233
		v1470 = v102
		goto L3
	} else {
		goto L190
	}
L9:
	;
	goto L8
L10:
	;
	if v1255 != v97 {
		goto L176
	} else {
		goto L177
	}
L11:
	;
	v1240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 24, 4)))
	v1243 = v1220 + v1240 + int32(8)
	v1244 = v97 - v1240
	if base.Ui32(int32(4)) <= base.Ui32(v1244) {
		goto L9
	} else {
		goto L175
	}
L12:
	;
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
	if v1199 != 0 {
		v1220 = v1199
		v1222 = v1181
		v1233 = v1192
		goto L11
	} else {
		goto L171
	}
L13:
	;
	F__ZN21rpl_binlog_state_base12reset_nolockEv(m, int32(27612324))
	mBase = m.M
	v1016 = m.ExcPending
	if v1016 != 0 {
		goto L46
	} else {
		goto L131
	}
L14:
	;
	v476 = F__Z11log_get_lsnv(m)
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L46
	} else {
		goto L72
	}
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8))) = v342 - int64(1)
	goto L60
L16:
	;
	v324 = F__Z17binlog_gtid_stateP21rpl_binlog_state_baseP5mtr_tRP21fsp_binlog_page_entryRjS6_y(m, int32(27612324), v83, v86+int32(20), v86+int32(28), v86+int32(24), v90)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L46
	} else {
		goto L57
	}
L17:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8819506), int32(8704347), int32(256))
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L46
	} else {
		goto L56
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4))) = v306
	v1220 = v306
	v1222 = v90
	v1233 = v101
	goto L11
L19:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+base.I32_wrap_i64(v90)&int32(1)*int32(28))), 108, 4)))
	if base.Ui32(v119) <= base.Ui32(v112) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4)))
	v264 = F___pthread_mutex_lock(m, v109)
	mBase = m.M
	v265 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 80, 8)))
	if base.Ui64(v265+int64(1)) < base.Ui64(v90) {
		goto L17
	} else {
		goto L48
	}
L22:
	;
	v122 = F___pthread_mutex_lock(m, int32(27587176))
	mBase = m.M
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8)))
	if base.Ui64(v125) <= base.Ui64(v90) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	switch v112 {
	case 0:
		goto L43
	case 1:
		v996 = v90
		v1007 = v101
		goto L13
	default:
		goto L42
	}
L25:
	;
	goto L28
L26:
	;
	goto L27
L27:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	v192 = v90 + int64(1)
	v193 = base.I32_wrap_i64(v192)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+v193&int32(1)*int32(28))), 108, 4)))
	v200 = int32(3)
	v203 = v193 & v200 << (uint(v200) % 32)
	v204 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v203, int32(27587360), 8))), uint64(v204))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v203, int32(27587392), 8))), uint64(v204))
	v210 = int32(27587204)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587204, 0, 4)))
	if v212 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L28:
	;
	v157 = F___pthread_cond_timedwait(m, int32(27587204), int32(27587176), int32(0))
	mBase = m.M
	goto L30
L29:
	;
	goto L27
L30:
	;
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8)))
	if base.Ui64(v159) <= base.Ui64(v90) {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	v237 = F___pthread_mutex_unlock(m, int32(27587176))
	mBase = m.M
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612248, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587168, 0, 8))) = int64(base.Ui64(v240) >> (uint(v99) % 64))
	v244 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612240, 0, 4))) = v244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4))) = v244
	v341 = v199
	v342 = v192
	v353 = base.I64_extend_i32_u(v112 << (uint(v96) % 32))
	goto L15
L33:
	;
	v216 = F___private_cond_signal(m, v210, int32(1))
	mBase = m.M
	goto L32
L34:
	;
	goto L35
L35:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587204, 12, 4)))
	if v217 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v219 = int32(27587212)
	goto L39
L37:
	;
	goto L38
L38:
	;
	goto L32
L39:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587212, 0, 4)))
	v226 = base.AtomicRmwCmpxchg32(m, v219, int32(0), v222, v222+int32(1))
	if v222 != v226 {
		goto L39
	} else {
		goto L41
	}
L40:
	;
	F___wasilibc_futex_wake_wasix(m, v219, int32(1))
	mBase = m.M
	goto L38
L41:
	;
	goto L40
L42:
	;
	v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587168, 0, 8)))
	if base.I64_extend_i32_u(v112)&(v253-int64(1)) == int64(0) {
		goto L16
	} else {
		goto L45
	}
L43:
	;
	if v90 != int64(0) {
		v341 = v119
		v342 = v90
		v353 = v101
		goto L15
	} else {
		goto L44
	}
L44:
	;
	v456 = v119
	v457 = int64(0)
	v468 = v101
	goto L14
L45:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	v261 = F__ZN20fsp_binlog_page_fifo11create_pageEyj(m, v260, v90, v112)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	return
L47:
	;
	v306 = v261
	goto L18
L48:
	;
	v269 = int32(0)
	if base.Ui64(v90) < base.Ui64(v265) {
		v301 = v269
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v305 = F___pthread_mutex_unlock(m, v109)
	mBase = m.M
	v306 = v301
	goto L18
L50:
	;
	v276 = v109 + base.I32_wrap_i64(v90)&int32(1)*int32(28)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 104, 4)))
	if base.Ui32(v263) < base.Ui32(v277) {
		v301 = v269
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v280 = v276 + int32(88)
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 8, 4)))
	if base.Ui32(v281+v277) <= base.Ui32(v263) {
		v301 = v269
		goto L49
	} else {
		goto L52
	}
L52:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 12, 4)))
	v287 = v285 + (v263 - v277)
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 4)))
	if base.Ui32(v288) <= base.Ui32(v287) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v291 = v288
	goto L55
L54:
	;
	v291 = int32(0)
	goto L55
L55:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+(v287-v291)<<(uint(int32(2))%32))), 0, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v297 + int32(1)
	v301 = v296
	goto L49
L56:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L57:
	;
	if v324 == int32(0) {
		v1181 = v90
		v1192 = v101
		goto L12
	} else {
		goto L58
	}
L58:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8519471), int32(8704347), int32(1671))
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L46
	} else {
		goto L59
	}
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	v392 = F_lf_hash_search(m, int32(27587432), v85, v86, int32(8))
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L46
	} else {
		goto L62
	}
L62:
	;
	if v392 == int32(0) {
		v456 = v341
		v457 = v342
		v468 = v353
		goto L14
	} else {
		goto L63
	}
L63:
	;
	v396 = int32(8)
	v397 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v392, int32(8), 8)))))
	v398 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v85, int32(8), 4))), uint32(v398))
	if v397 != int64(0) {
		v456 = v341
		v457 = v342
		v468 = v353
		goto L14
	} else {
		goto L64
	}
L64:
	;
	v405 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	v406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8)))
	if base.Ui64(v405+int64(1)) <= base.Ui64(v406) {
		v456 = v341
		v457 = v342
		v468 = v353
		goto L14
	} else {
		goto L65
	}
L65:
	;
	v411 = v406 + int64(1)
	goto L66
L66:
	;
	v441 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587552), int32(0), 8)))))
	if v406 == v441 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8))) = v411
	goto L60
L68:
	;
	v445 = base.AtomicRmwCmpxchg64(m, int32(0), int32(27587552), v406, v411)
	if v445 != v406 {
		goto L66
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	goto L67
L71:
	;
	goto L70
L72:
	;
	v479 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587168, 0, 8)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	v483 = F__ZN20fsp_binlog_page_fifo11create_pageEyj(m, v481, v457, int32(0))
	mBase = m.M
	v484 = m.ExcPending
	if v484 != 0 {
		goto L46
	} else {
		goto L73
	}
L73:
	;
	if v483 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v486 = int32(0)
	v487 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587552), int32(0), 8)))))
	v490 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587560), int32(0), 8)))))
	v491 = m.G0
	v493 = v491 - int32(16)
	m.G0 = v493
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 8, 8))) = v457
	v497 = int32(8)
	v500 = F_lf_hash_search(m, int32(27587432), v85, v493+v497, v497)
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L46
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	if v483 == int32(0) {
		goto L1
	} else {
		goto L130
	}
L77:
	;
	if v500 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v500, int32(24), 8))), uint64(v487))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v500, int32(32), 8))), uint64(v490))
	v506 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v85, int32(8), 4))), uint32(v506))
	goto L80
L79:
	;
	goto L80
L80:
	;
	m.G0 = v493 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 64, 8))) = v490
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 56, 8))) = v487
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 48, 8))) = v479
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 40, 8))) = v476
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 32, 8))) = base.I64_extend_i32_u(v456)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 24, 8))) = v457
	base.Simd_p_fx461(m, v483, 0x10dfefe, 0x1)
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	v528 = v526 - int32(68)
	if v528 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	base.MemoryFill(m, v483+int32(72), int32(0), v528)
	goto L83
L82:
	;
	goto L83
L83:
	;
	v535 = v483 + int32(8)
	v542 = base.I64_extend_i32_u(int32(-1))
	v543 = v483 + int32(516)
	v547 = (v483 + int32(23)) & int32(-16)
	if base.Ui32(v543) < base.Ui32(v547) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 516, 4))) = base.I32_wrap_i64(v954) ^ int32(-1)
	v961 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 5, 1))) = uint8(v961)
	F__ZN5mtr_t12write_binlogE9page_id_ttPKvm(m, v83, v457<<(uint(int64(32))%64)&int64(4294967296)|int64(-68719476736), int32(0), v483+int32(8), int32(64))
	mBase = m.M
	v974 = m.ExcPending
	if v974 != 0 {
		goto L46
	} else {
		goto L128
	}
L85:
	;
	v651 = v543 - v647
	if int32(16) <= v651 {
		goto L103
	} else {
		goto L104
	}
L86:
	;
	v647 = v535
	v648 = v542
	goto L85
L87:
	;
	goto L88
L88:
	;
	if v535 == v547 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v647 = v535
	v648 = v542
	goto L85
L90:
	;
	goto L91
L91:
	;
	v550 = int32(0)
	v553 = (v550 - v535) & int32(3)
	if v553 == v550 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v535-v547) {
		v647 = v547
		v648 = v580
		goto L85
	} else {
		goto L99
	}
L93:
	;
	v577 = v535
	v580 = v542
	goto L92
L94:
	;
	goto L95
L95:
	;
	v556 = v535
	v559 = v542
	v560 = v553
	goto L96
L96:
	;
	v562 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 1))))
	v569 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v562^v559&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v572 = v569 ^ int64(base.Ui64(v559)>>(uint(int64(8))%64))
	v573 = int32(1)
	v574 = v556 + v573
	v576 = v560 - v573
	if v576 != 0 {
		v556 = v574
		v559 = v572
		v560 = v576
		goto L96
	} else {
		goto L98
	}
L97:
	;
	v577 = v574
	v580 = v572
	goto L92
L98:
	;
	goto L97
L99:
	;
	v586 = v577
	v589 = v580
	goto L100
L100:
	;
	v592 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 1))))
	v593 = int64(255)
	v597 = int32(2)
	v599 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v592^v589&v593)<<(uint(v597)%32))), 16320896, 4))))
	v600 = int64(8)
	v602 = v599 ^ int64(base.Ui64(v589)>>(uint(v600)%64))
	v607 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586+int32(1))), 0, 1))))
	v614 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v607^v602&v593)<<(uint(v597)%32))), 16320896, 4))))
	v615 = int64(base.Ui64(v602)>>(uint(v600)%64)) ^ v614
	v620 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586+v597)), 0, 1))))
	v627 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v620^v615&v593)<<(uint(v597)%32))), 16320896, 4))))
	v628 = int64(base.Ui64(v615)>>(uint(v600)%64)) ^ v627
	v633 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586+int32(3))), 0, 1))))
	v640 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v633^v628&v593)<<(uint(v597)%32))), 16320896, 4))))
	v641 = int64(base.Ui64(v628)>>(uint(v600)%64)) ^ v640
	v643 = v586 + int32(4)
	if v643 != v547 {
		v586 = v643
		v589 = v641
		goto L100
	} else {
		goto L102
	}
L101:
	;
	v647 = v547
	v648 = v641
	goto L85
L102:
	;
	goto L101
L103:
	;
	v656 = base.I32_wrap_i64(v648)
	v658 = v647
	v660 = v543 - v647
	goto L106
L104:
	;
	v777 = v647
	v778 = v648
	v779 = v651
	goto L105
L105:
	;
	if int32(8) <= v779 {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658+int32(12))), 0, 4)))
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658+int32(8))), 0, 4)))
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658+int32(4))), 0, 4)))
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 4)))
	v672 = v671 ^ v656
	v673 = int32(6)
	v675 = int32(1020)
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v672)>>(uint(v673)%32))&v675)), 16322944, 4)))
	v678 = int32(255)
	v680 = int32(2)
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672&v678<<(uint(v680)%32))), 16321920, 4)))
	v684 = int32(14)
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v672)>>(uint(v684)%32))&v675)), 16323968, 4)))
	v690 = int32(22)
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v672)>>(uint(v690)%32))&v675)), 16320896, 4)))
	v696 = v670 ^ (v677 ^ v682 ^ v688 ^ v694)
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v696)>>(uint(v673)%32))&v675)), 16322944, 4)))
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696&v678<<(uint(v680)%32))), 16321920, 4)))
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v696)>>(uint(v684)%32))&v675)), 16323968, 4)))
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v696)>>(uint(v690)%32))&v675)), 16320896, 4)))
	v720 = v667 ^ (v701 ^ v706 ^ v712 ^ v718)
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v720)>>(uint(v673)%32))&v675)), 16322944, 4)))
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720&v678<<(uint(v680)%32))), 16321920, 4)))
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v720)>>(uint(v684)%32))&v675)), 16323968, 4)))
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v720)>>(uint(v690)%32))&v675)), 16320896, 4)))
	v744 = v664 ^ (v725 ^ v730 ^ v736 ^ v742)
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v744)>>(uint(v673)%32))&v675)), 16322944, 4)))
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744&v678<<(uint(v680)%32))), 16321920, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v744)>>(uint(v684)%32))&v675)), 16323968, 4)))
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v744)>>(uint(v690)%32))&v675)), 16320896, 4)))
	v767 = v749 ^ v754 ^ v760 ^ v766
	v768 = int32(16)
	v769 = v658 + v768
	v771 = v660 - v768
	if int32(15) < v771 {
		v656 = v767
		v658 = v769
		v660 = v771
		goto L106
	} else {
		goto L108
	}
L107:
	;
	v777 = v769
	v778 = base.I64_extend_i32_u(v767)
	v779 = v771
	goto L105
L108:
	;
	goto L107
L109:
	;
	v785 = base.I32_wrap_i64(v778)
	v787 = v777
	v789 = v543 - v777
	goto L112
L110:
	;
	v852 = v777
	v853 = v778
	goto L111
L111:
	;
	if v852 == v543 {
		v954 = v853
		goto L115
	} else {
		goto L116
	}
L112:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787+int32(4))), 0, 4)))
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 0, 4)))
	v795 = v794 ^ v785
	v796 = int32(6)
	v798 = int32(1020)
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v795)>>(uint(v796)%32))&v798)), 16322944, 4)))
	v801 = int32(255)
	v803 = int32(2)
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795&v801<<(uint(v803)%32))), 16321920, 4)))
	v807 = int32(14)
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v795)>>(uint(v807)%32))&v798)), 16323968, 4)))
	v813 = int32(22)
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v795)>>(uint(v813)%32))&v798)), 16320896, 4)))
	v819 = v793 ^ (v800 ^ v805 ^ v811 ^ v817)
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v819)>>(uint(v796)%32))&v798)), 16322944, 4)))
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819&v801<<(uint(v803)%32))), 16321920, 4)))
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v819)>>(uint(v807)%32))&v798)), 16323968, 4)))
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v819)>>(uint(v813)%32))&v798)), 16320896, 4)))
	v842 = v824 ^ v829 ^ v835 ^ v841
	v843 = int32(8)
	v844 = v787 + v843
	v846 = v789 - v843
	if int32(7) < v846 {
		v785 = v842
		v787 = v844
		v789 = v846
		goto L112
	} else {
		goto L114
	}
L113:
	;
	v852 = v844
	v853 = base.I64_extend_i32_u(v842)
	goto L111
L114:
	;
	goto L113
L115:
	;
	goto L84
L116:
	;
	v859 = (v543 - v852) & int32(3)
	if v859 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v852-v543) {
		v954 = v886
		goto L115
	} else {
		goto L124
	}
L118:
	;
	v883 = v852
	v886 = v853
	goto L117
L119:
	;
	goto L120
L120:
	;
	v862 = v852
	v865 = v853
	v866 = v859
	goto L121
L121:
	;
	v868 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 0, 1))))
	v875 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v868^v865&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v878 = v875 ^ int64(base.Ui64(v865)>>(uint(int64(8))%64))
	v879 = int32(1)
	v880 = v862 + v879
	v882 = v866 - v879
	if v882 != 0 {
		v862 = v880
		v865 = v878
		v866 = v882
		goto L121
	} else {
		goto L123
	}
L122:
	;
	v883 = v880
	v886 = v878
	goto L117
L123:
	;
	goto L122
L124:
	;
	v892 = v883
	v895 = v886
	goto L125
L125:
	;
	v898 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 0, 1))))
	v899 = int64(255)
	v903 = int32(2)
	v905 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v898^v895&v899)<<(uint(v903)%32))), 16320896, 4))))
	v906 = int64(8)
	v908 = v905 ^ int64(base.Ui64(v895)>>(uint(v906)%64))
	v913 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892+int32(1))), 0, 1))))
	v920 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v913^v908&v899)<<(uint(v903)%32))), 16320896, 4))))
	v921 = int64(base.Ui64(v908)>>(uint(v906)%64)) ^ v920
	v926 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892+v903)), 0, 1))))
	v933 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v926^v921&v899)<<(uint(v903)%32))), 16320896, 4))))
	v934 = int64(base.Ui64(v921)>>(uint(v906)%64)) ^ v933
	v939 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892+int32(3))), 0, 1))))
	v946 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v939^v934&v899)<<(uint(v903)%32))), 16320896, 4))))
	v947 = int64(base.Ui64(v934)>>(uint(v906)%64)) ^ v946
	v949 = v892 + int32(4)
	if v949 != v543 {
		v892 = v949
		v895 = v947
		goto L125
	} else {
		goto L127
	}
L126:
	;
	v954 = v947
	goto L115
L127:
	;
	goto L126
L128:
	;
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t(m, v976, v483, v83)
	mBase = m.M
	v978 = m.ExcPending
	if v978 != 0 {
		goto L46
	} else {
		goto L129
	}
L129:
	;
	goto L76
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4))) = int32(1)
	v996 = v457
	v1007 = v468
	goto L13
L131:
	;
	v1017 = int32(27612256)
	if v996 != int64(0) {
		v1156 = v1017
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v1163 = F__Z17binlog_gtid_stateP21rpl_binlog_state_baseP5mtr_tRP21fsp_binlog_page_entryRjS6_y(m, v1156, v83, v86+int32(20), v86+int32(28), v86+int32(24), v996)
	mBase = m.M
	v1164 = m.ExcPending
	if v1164 != 0 {
		goto L46
	} else {
		goto L168
	}
L133:
	;
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4)))
	if v1020 != int32(1) {
		v1156 = v1017
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v1023 = int32(27612256)
	v1024 = int32(0)
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612256, 12, 4)))
	if v1026 == v1024 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	if v1043 != int32(1) {
		v1156 = v1017
		goto L132
	} else {
		goto L142
	}
L136:
	;
	v1043 = int32(0)
	goto L135
L137:
	;
	goto L138
L138:
	;
	v1031 = v1024
	v1032 = v1024
	goto L139
L139:
	;
	v1033 = F_my_hash_element(m, v1023, v1032)
	mBase = m.M
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 16, 4)))
	v1035 = v1034 + v1031
	v1037 = v1032 + int32(1)
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612256, 12, 4)))
	if base.Ui32(v1037) < base.Ui32(v1038) {
		v1031 = v1035
		v1032 = v1037
		goto L139
	} else {
		goto L141
	}
L140:
	;
	v1043 = v1035
	goto L135
L141:
	;
	goto L140
L142:
	;
	v1046 = int32(27612256)
	v1048 = int32(0)
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612256, 12, 4)))
	if v1057 != 0 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	v1152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8)))
	if v1152 == int64(1) {
		goto L165
	} else {
		goto L166
	}
L144:
	;
	v1061 = v1048
	v1063 = v1048
	goto L147
L145:
	;
	goto L146
L146:
	;
	goto L143
L147:
	;
	v1070 = F_my_hash_element(m, v1046, v1063)
	mBase = m.M
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 68, 4)))
	if v1071 != 0 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	goto L146
L149:
	;
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 16, 4)))
	v1079 = v1061
	v1080 = int32(0)
	goto L152
L150:
	;
	v1112 = v1061
	goto L151
L151:
	;
	v1122 = v1063 + int32(1)
	if v1122 != v1057 {
		v1061 = v1112
		v1063 = v1122
		goto L147
	} else {
		goto L164
	}
L152:
	;
	if base.Ui32(v1080) < base.Ui32(v1074) {
		goto L156
	} else {
		goto L157
	}
L153:
	;
	v1112 = v1104
	goto L151
L154:
	;
	v1107 = v1080 + int32(1)
	if base.Ui32(v1107) <= base.Ui32(v1074) {
		v1079 = v1104
		v1080 = v1107
		goto L152
	} else {
		goto L163
	}
L155:
	;
	if base.Ui32(int32(1)) <= base.Ui32(v1079) {
		goto L160
	} else {
		goto L161
	}
L156:
	;
	v1089 = F_my_hash_element(m, v1070+int32(4), v1080)
	mBase = m.M
	if v1089 != v1071 {
		v1092 = v1089
		goto L155
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 68, 4)))
	v1092 = v1091
	goto L155
L159:
	;
	v1104 = v1079
	goto L154
L160:
	;
	goto L143
L161:
	;
	goto L162
L162:
	;
	v1098 = int32(0)
	base.Simd_p_fx462(m, v1092, v86, v1079)
	v1104 = v1079 + int32(1)
	goto L154
L163:
	;
	goto L153
L164:
	;
	goto L148
L165:
	;
	v1155 = int32(27612324)
	goto L167
L166:
	;
	v1155 = int32(27612256)
	goto L167
L167:
	;
	v1156 = v1155
	goto L132
L168:
	;
	if v1163 == int32(0) {
		v1181 = v996
		v1192 = v1007
		goto L12
	} else {
		goto L169
	}
L169:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8519471), int32(8704347), int32(1667))
	mBase = m.M
	v1171 = m.ExcPending
	if v1171 != 0 {
		goto L46
	} else {
		goto L170
	}
L170:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L171:
	;
	if v100 != 0 {
		v1482 = v81
		v1487 = v86
		v1491 = v1181
		v1499 = v98
		v1500 = v99
		v1502 = v1192
		v1503 = v102
		goto L2
	} else {
		goto L172
	}
L172:
	;
	v1201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4)))
	v1203 = F__ZN20fsp_binlog_page_fifo11create_pageEyj(m, v1201, v1181, v1202)
	mBase = m.M
	v1204 = m.ExcPending
	if v1204 != 0 {
		goto L46
	} else {
		goto L173
	}
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4))) = v1203
	v1206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 24, 4)))
	v1209 = v1203 + v1206 + int32(8)
	v1210 = v97 - v1206
	if base.Ui32(v1210) <= base.Ui32(int32(3)) {
		v1253 = v1210
		v1254 = v1203
		v1255 = v1206
		v1256 = v1181
		v1257 = v1209
		v1267 = v1192
		goto L10
	} else {
		goto L174
	}
L174:
	;
	v1335 = v1210
	v1337 = v1206
	v1338 = v1181
	v1339 = v1209
	v1349 = v1192
	goto L6
L175:
	;
	v1253 = v1244
	v1254 = v1220
	v1255 = v1240
	v1256 = v1222
	v1257 = v1243
	v1267 = v1233
	goto L10
L176:
	;
	if v1253 != 0 {
		goto L179
	} else {
		goto L180
	}
L177:
	;
	v1312 = v1254
	goto L178
L178:
	;
	v1317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t(m, v1317, v1312, v83)
	mBase = m.M
	v1319 = m.ExcPending
	if v1319 != 0 {
		goto L46
	} else {
		goto L189
	}
L179:
	;
	base.MemoryFill(m, v1257, int32(255), v1253)
	goto L181
L180:
	;
	goto L181
L181:
	;
	v1277 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4))))
	v1278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 24, 4)))
	v1280 = v1279 + v1253
	v1282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if base.Ui32(v1282-int32(4)) <= base.Ui32(v1280) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v1286 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1278)), 5, 1))) = uint8(v1286)
	goto L184
L183:
	;
	goto L184
L184:
	;
	v1288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1278)), 6, 1))))
	if v1288 == int32(1) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v1291 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1278)), 6, 1))) = uint8(v1291)
	v1294 = v1280
	v1295 = v1291
	goto L187
L186:
	;
	v1294 = v1253
	v1295 = v1279
	goto L187
L187:
	;
	F__ZN5mtr_t12write_binlogE9page_id_ttPKvm(m, v83, v1256<<(uint(int64(32))%64)&int64(4294967296)|v1277|int64(-68719476736), v1295&int32(65535), v1278+v1295+int32(8), v1294)
	mBase = m.M
	v1309 = m.ExcPending
	if v1309 != 0 {
		goto L46
	} else {
		goto L188
	}
L188:
	;
	v1310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
	v1312 = v1310
	goto L178
L189:
	;
	v1320 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4))) = v1320
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 24, 4))) = v1320
	v1324 = int32(1)
	v1325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4))) = v1325 + v1324
	v88 = v1324
	v90 = v1256
	v101 = v1267
	goto L7
L190:
	;
	v1335 = v1244
	v1337 = v1240
	v1338 = v1222
	v1339 = v1243
	v1349 = v1233
	goto L6
L191:
	;
	v1365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 1))))
	v1366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1339)), 1, 1))) = uint8(v1366)
	v1369 = int32(base.Ui32(v1366) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1339)), 2, 1))) = uint8(v1369)
	v1374 = v1365<<(uint(int32(6))%32) | v95 | v84
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1339)), 0, 1))) = uint8(v1374)
	v1377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
	v1378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 24, 4)))
	v1380 = v1366 + int32(3)
	v1381 = v1378 + v1380
	v1383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if base.Ui32(v1383-int32(4)) <= base.Ui32(v1381) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v1387 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 5, 1))) = uint8(v1387)
	goto L194
L193:
	;
	goto L194
L194:
	;
	v1390 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4))))
	v1391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 6, 1))))
	if v1391 == int32(1) {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v1394 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 6, 1))) = uint8(v1394)
	v1397 = v1381
	v1398 = v1394
	goto L197
L196:
	;
	v1397 = v1380
	v1398 = v1378
	goto L197
L197:
	;
	F__ZN5mtr_t12write_binlogE9page_id_ttPKvm(m, v83, v1338<<(uint(int64(32))%64)&int64(4294967296)|v1390|int64(-68719476736), v1398&int32(65535), v1377+v1398+int32(8), v1397)
	mBase = m.M
	v1413 = m.ExcPending
	if v1413 != 0 {
		goto L46
	} else {
		goto L198
	}
L198:
	;
	if v1366 == v1360 {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	v1431 = base.B2i32(v98 == int64(0))
	if v98 == int64(0) {
		goto L204
	} else {
		goto L205
	}
L200:
	;
	v1417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	v1418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
	F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t(m, v1417, v1418, v83)
	mBase = m.M
	v1420 = m.ExcPending
	if v1420 != 0 {
		goto L46
	} else {
		goto L203
	}
L201:
	;
	goto L202
L202:
	;
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 24, 4)))
	v1429 = v1427 + v1380
	goto L199
L203:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4))) = int32(0)
	v1423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4))) = v1423 + int32(1)
	v1429 = int32(0)
	goto L199
L204:
	;
	v1432 = v1338
	goto L206
L205:
	;
	v1432 = v102
	goto L206
L206:
	;
	if v98 == int64(0) {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v1433 = base.I64_extend_i32_u(v1337 + v1356<<(uint(v96)%32))
	goto L209
L208:
	;
	v1433 = v98
	goto L209
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 24, 4))) = v1429
	v1435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 1))))
	if v1435 == int32(0) {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v1438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
	if v1438 != 0 {
		goto L213
	} else {
		goto L214
	}
L211:
	;
	goto L212
L212:
	;
	goto L5
L213:
	;
	v1440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t(m, v1440, v1438, v83)
	mBase = m.M
	v1442 = m.ExcPending
	if v1442 != 0 {
		goto L46
	} else {
		goto L216
	}
L214:
	;
	v1446 = v1429
	goto L215
L215:
	;
	v52 = v81
	v53 = v82
	v54 = v83
	v55 = v84
	v56 = v85
	v57 = v86
	v58 = v1446
	v61 = v1338
	v66 = int32(128)
	v67 = v96
	v68 = v97
	v69 = v1433
	v70 = v99
	v71 = v100
	v72 = v1349
	v73 = v1432
	goto L4
L216:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4))) = int32(0)
	v1445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 24, 4)))
	v1446 = v1445
	goto L215
L217:
	;
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t(m, v1479, v1456, v83)
	mBase = m.M
	v1481 = m.ExcPending
	if v1481 != 0 {
		goto L46
	} else {
		goto L218
	}
L218:
	;
	v1482 = v1449
	v1487 = v1454
	v1491 = v1458
	v1499 = v1466
	v1500 = v1467
	v1502 = v1469
	v1503 = v1470
	goto L2
L219:
	;
	v1529 = F___pthread_mutex_lock(m, int32(27587252))
	mBase = m.M
	v1531 = F___pthread_mutex_lock(m, int32(27587176))
	mBase = m.M
	v1534 = int32(3)
	v1540 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, (v1515-int32(1))&v1534<<(uint(v1534)%32)+int32(27587392), int32(0), 8))), uint64(v1502))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8))), uint64(v1491))
	v1545 = int32(27587204)
	v1547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587204, 0, 4)))
	if v1547 == v1540 {
		goto L223
	} else {
		goto L224
	}
L220:
	;
	goto L221
L221:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 8, 8))) = v1499
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 0, 8))) = v1503
	m.G0 = v1487 + int32(32)
	return
L222:
	;
	v1572 = F___pthread_mutex_unlock(m, int32(27587176))
	mBase = m.M
	v1574 = F___pthread_mutex_unlock(m, int32(27587252))
	mBase = m.M
	goto L221
L223:
	;
	v1551 = F___private_cond_signal(m, v1545, int32(1))
	mBase = m.M
	goto L222
L224:
	;
	goto L225
L225:
	;
	v1552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587204, 12, 4)))
	if v1552 != 0 {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v1554 = int32(27587212)
	goto L229
L227:
	;
	goto L228
L228:
	;
	goto L222
L229:
	;
	v1557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587212, 0, 4)))
	v1561 = base.AtomicRmwCmpxchg32(m, v1554, int32(0), v1557, v1557+int32(1))
	if v1557 != v1561 {
		goto L229
	} else {
		goto L231
	}
L230:
	;
	F___wasilibc_futex_wake_wasix(m, v1554, int32(1))
	mBase = m.M
	goto L228
L231:
	;
	goto L230
L232:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z20innodb_reset_binlogsv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v46 int64
	_ = v46
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v71 int64
	_ = v71
	var v74 int32
	_ = v74
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v170 int64
	_ = v170
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v209 int64
	_ = v209
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v231 int64
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v238 int64
	_ = v238
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int64
	_ = v254
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v305 int32
	_ = v305
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v399 int64
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v455 int32
	_ = v455
	var v460 int64
	_ = v460
	var v464 int32
	_ = v464
	var v508 int64
	_ = v508
	var v513 int64
	_ = v513
	var v515 int64
	_ = v515
	var v516 int64
	_ = v516
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v569 int64
	_ = v569
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v595 int32
	_ = v595
	var v609 int32
	_ = v609
	var v614 int32
	_ = v614
	var v619 int32
	_ = v619
	v1 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(4032)
	m.G0 = v14
	v17 = F_lf_pinbox_get_pins(m, int32(27587452))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8869031), int32(8704395), int32(1566))
	mBase = m.M
	v619 = m.ExcPending
	if v619 != 0 {
		goto L3
	} else {
		goto L132
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8816527), int32(8704395), int32(4694))
	mBase = m.M
	v614 = m.ExcPending
	if v614 != 0 {
		goto L3
	} else {
		goto L131
	}
L3:
	;
	return int32(0)
L4:
	;
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612432, 0, 4)))
	if v22 <= int32(1) {
		goto L2
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8477218), int32(8704395), int32(4693))
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		goto L3
	} else {
		goto L130
	}
L8:
	;
	v27 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612440, 0, 8)))
	v30 = m.G0
	v32 = v30 - int32(16)
	m.G0 = v32
	if v29 == int64(-1) {
		v74 = v1
		goto L9
	} else {
		goto L10
	}
L9:
	;
	m.G0 = v32 + int32(16)
	if v74 != 0 {
		goto L21
	} else {
		goto L22
	}
L10:
	;
	if v27 == int64(-1) {
		v74 = v1
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if base.Ui64(v27) < base.Ui64(v29) {
		v74 = v1
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v46 = v29
	goto L13
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 8))) = v46
	v54 = int32(8)
	v57 = F_lf_hash_search(m, int32(27587432), v17, v32+v54, v54)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L3
	} else {
		goto L16
	}
L14:
	;
	v74 = int32(0)
	goto L9
L15:
	;
	v71 = v46 + int64(1)
	if v27+int64(1) != v71 {
		v46 = v71
		goto L13
	} else {
		goto L19
	}
L16:
	;
	if v57 == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v61 = int32(8)
	v62 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v57, int32(8), 8)))))
	v63 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v17, int32(8), 4))), uint32(v63))
	if v62 == int64(0) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v74 = int32(1)
	goto L9
L19:
	;
	goto L14
L20:
	;
	m.G0 = v14 + int32(4032)
	return v595 & int32(1)
L21:
	;
	v89 = int32(0)
	F_my_error(m, int32(4244), v89, v89)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L3
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	F__Z19innodb_binlog_closeb(m, int32(0))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L3
	} else {
		goto L25
	}
L24:
	;
	v595 = int32(1)
	goto L20
L25:
	;
	F__Z24log_buffer_flush_to_diskb(m, int32(1))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	v102 = F___pthread_mutex_lock(m, v101)
	mBase = m.M
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 156, 1))))
	if v103 == int32(1) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	goto L30
L28:
	;
	goto L29
L29:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 80, 8)))
	if v135 != int64(-1) {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	v120 = F___pthread_cond_timedwait(m, v101+int32(28), v101, int32(0))
	mBase = m.M
	goto L32
L31:
	;
	goto L29
L32:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 156, 1))))
	if v121 != 0 {
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	F__ZN20fsp_binlog_page_fifo14free_page_listEy(m, v134, v135)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L3
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 80, 8))) = int64(-1)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 148, 4)))
	if v147 != 0 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 80, 8)))
	F__ZN20fsp_binlog_page_fifo14free_page_listEy(m, v134, v140+int64(1))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L3
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v148 = v147
	goto L42
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 144, 4))) = int32(0)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 152, 4)))
	if v186 != 0 {
		goto L49
	} else {
		goto L50
	}
L42:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	if v148 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L41
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 148, 4))) = v159
	if v159 != 0 {
		v148 = v159
		goto L42
	} else {
		goto L48
	}
L45:
	;
	F_dlfree(m, v148)
	mBase = m.M
	goto L44
L46:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v163 == int32(0) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v167 = F_malloc_usable_size(m, v148)
	mBase = m.M
	v170 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v167))
	goto L45
L48:
	;
	goto L43
L49:
	;
	v187 = v186
	goto L52
L50:
	;
	goto L51
L51:
	;
	v223 = int32(27587252)
	v224 = F___pthread_mutex_lock(m, v223)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612216, 0, 8))) = int64(-1)
	v229 = F___pthread_mutex_unlock(m, v223)
	mBase = m.M
	v231 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8)))
	v232 = m.G0
	v234 = v232 - int32(16)
	m.G0 = v234
	v238 = v231
	goto L59
L52:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	if v187 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L51
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 152, 4))) = v198
	if v198 != 0 {
		v187 = v198
		goto L52
	} else {
		goto L58
	}
L55:
	;
	F_dlfree(m, v187)
	mBase = m.M
	goto L54
L56:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v202 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v206 = F_malloc_usable_size(m, v187)
	mBase = m.M
	v209 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v206))
	goto L55
L58:
	;
	goto L53
L59:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 8, 8))) = v238
	v249 = int32(8)
	v252 = F_lf_hash_delete(m, int32(27587432), v17, v234+v249, v249)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L3
	} else {
		goto L62
	}
L60:
	;
	v261 = int32(16)
	m.G0 = v234 + v261
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612236, 0, 4)))
	v267 = F_my_dir(m, v265, v261)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L3
	} else {
		goto L66
	}
L61:
	;
	goto L60
L62:
	;
	if v252 != 0 {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 8, 8)))
	if v254 != int64(0) {
		v238 = v254 - int64(1)
		goto L59
	} else {
		goto L64
	}
L64:
	;
	goto L61
L65:
	;
	v460 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587344, 0, 8))) = v460
	v464 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587392), int32(0), 8))), uint64(v460))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587360), int32(0), 8))), uint64(v460))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587400), int32(0), 8))), uint64(v460))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587368), int32(0), 8))), uint64(v460))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587408), int32(0), 8))), uint64(v460))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587376), int32(0), 8))), uint64(v460))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587416), int32(0), 8))), uint64(v460))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587384), int32(0), 8))), uint64(v460))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612440, 0, 8))) = v460
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8))) = v460
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612424, 0, 4))) = v464
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8))), uint64(v460))
	v508 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587552), int32(0), 8))), uint64(v508))
	v513 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612248, 0, 8)))
	v515 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4))))
	v516 = int64(base.Ui64(v513) >> (uint(v515) % 64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587168, 0, 8))) = v516
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612244, 0, 4))) = v464
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612240, 0, 4))) = v464
	if v513 != v516<<(uint(v515)%64) {
		goto L1
	} else {
		goto L113
	}
L66:
	;
	if v267 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612236, 0, 4)))
	v273 = m.G1
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273+int32(368))), 0, 4)))
	goto L70
L68:
	;
	goto L69
L69:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 4)))
	if v284 != 0 {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v277
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v272
	F__Z15sql_print_errorPKcz(m, int32(8697049), v14)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L3
	} else {
		goto L71
	}
L71:
	;
	v455 = int32(1)
	goto L65
L72:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v287 = v285
	v293 = v1
	v296 = v284
	goto L75
L73:
	;
	v442 = v1
	goto L74
L74:
	;
	F_my_dirend(m, v267)
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L3
	} else {
		goto L112
	}
L75:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	v298 = int32(8861944)
	goto L80
L76:
	;
	v442 = v429
	goto L74
L77:
	;
	v434 = v296 - int32(1)
	if v434 != 0 {
		v287 = v287 + int32(8)
		v293 = v429
		v296 = v434
		goto L75
	} else {
		goto L111
	}
L78:
	;
	if v339-v341 != 0 {
		v429 = v293
		goto L77
	} else {
		goto L93
	}
L80:
	;
	goto L81
L81:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))))
	if v305 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
	goto L78
L83:
	;
	v337 = v298
	v339 = int32(0)
	goto L82
L84:
	;
	goto L85
L85:
	;
	v313 = v297 + int32(1)
	v314 = v298
	v315 = int32(6)
	v316 = v305
	goto L87
L86:
	;
	v337 = v333
	v339 = v335
	goto L82
L87:
	;
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 1))))
	if v316 != v318 {
		v333 = v314
		v335 = v316
		goto L86
	} else {
		goto L89
	}
L88:
	;
	v333 = v327
	v335 = int32(0)
	goto L86
L89:
	;
	if v318 == int32(0) {
		v333 = v314
		v335 = v316
		goto L86
	} else {
		goto L90
	}
L90:
	;
	if v315 == int32(0) {
		v333 = v314
		v335 = v316
		goto L86
	} else {
		goto L91
	}
L91:
	;
	v324 = int32(1)
	v327 = v314 + v324
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))))
	if v328 != 0 {
		v313 = v313 + v324
		v314 = v327
		v315 = v315 - v324
		v316 = v328
		goto L87
	} else {
		goto L92
	}
L92:
	;
	goto L88
L93:
	;
	v349 = F_strlen(m, v297)
	mBase = m.M
	if base.Ui32(v349) < base.Ui32(int32(12)) {
		v429 = v293
		goto L77
	} else {
		goto L94
	}
L94:
	;
	v354 = v297 + v349 - int32(4)
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8708586, 0, 1))))
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
	if v359 == int32(0) {
		v382 = v358
		v383 = v359
		goto L96
	} else {
		goto L97
	}
L95:
	;
	if v383-v382 != 0 {
		v429 = v293
		goto L77
	} else {
		goto L103
	}
L96:
	;
	goto L95
L97:
	;
	if v358 != v359 {
		v382 = v358
		v383 = v359
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v367 = v354 + int32(1)
	v368 = int32(8708587)
	goto L99
L99:
	;
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 1))))
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))))
	if v372 == int32(0) {
		v382 = v371
		v383 = v372
		goto L96
	} else {
		goto L101
	}
L100:
	;
	v382 = v371
	v383 = v372
	goto L96
L101:
	;
	v375 = int32(1)
	if v371 == v372 {
		v367 = v367 + v375
		v368 = v368 + v375
		goto L99
	} else {
		goto L102
	}
L102:
	;
	goto L100
L103:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 7, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v385-int32(48))&int32(255)) {
		v429 = v293
		goto L77
	} else {
		goto L104
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(0)
	v399 = F_strtoull(m, v297+int32(7), v14+int32(32), int32(10))
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L3
	} else {
		goto L105
	}
L105:
	;
	if v399 == int64(-1) {
		v429 = v293
		goto L77
	} else {
		goto L106
	}
L106:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	if v403 != v354 {
		v429 = v293
		goto L77
	} else {
		goto L107
	}
L107:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = v399
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612236, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v407
	v415 = F_snprintf(m, v14+int32(32), int32(4000), int32(8708570), v14+int32(16))
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L3
	} else {
		goto L108
	}
L108:
	;
	v420 = F_my_delete(m, v14+int32(32), int32(16))
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L3
	} else {
		goto L109
	}
L109:
	;
	F__ZN17ibb_file_oob_refs6removeEyP7LF_PINS(m, v399, v17)
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L3
	} else {
		goto L110
	}
L110:
	;
	v429 = base.B2i32(v420 != int32(0)) | v293
	goto L77
L111:
	;
	goto L76
L112:
	;
	v455 = v442
	goto L65
L113:
	;
	F__ZN21rpl_binlog_state_base12reset_nolockEv(m, int32(27612256))
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L3
	} else {
		goto L114
	}
L114:
	;
	F__ZN21rpl_binlog_state_base12reset_nolockEv(m, int32(27612324))
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L3
	} else {
		goto L115
	}
L115:
	;
	F__Z24load_global_binlog_stateP21rpl_binlog_state_base(m)
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L3
	} else {
		goto L116
	}
L116:
	;
	v534 = int32(27587252)
	v535 = F___pthread_mutex_lock(m, v534)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612216, 0, 8))) = int64(0)
	v540 = F___pthread_mutex_unlock(m, v534)
	mBase = m.M
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 152, 4))) = int32(0)
	v546 = F___pthread_mutex_unlock(m, v542)
	mBase = m.M
	if v543 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v548 = v543
	goto L120
L118:
	;
	goto L119
L119:
	;
	F__ZL28start_binlog_prealloc_threadv(m)
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L3
	} else {
		goto L127
	}
L120:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 4)))
	if v548 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	goto L119
L122:
	;
	if v558 != 0 {
		v548 = v558
		goto L120
	} else {
		goto L126
	}
L123:
	;
	F_dlfree(m, v548)
	mBase = m.M
	goto L122
L124:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v562 == int32(0) {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v566 = F_malloc_usable_size(m, v548)
	mBase = m.M
	v569 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v566))
	goto L123
L126:
	;
	goto L121
L127:
	;
	F__ZL19binlog_sync_initialv(m)
	mBase = m.M
	v585 = m.ExcPending
	if v585 != 0 {
		goto L3
	} else {
		goto L128
	}
L128:
	;
	F_lf_pinbox_put_pins(m, v17)
	mBase = m.M
	v587 = m.ExcPending
	if v587 != 0 {
		goto L3
	} else {
		goto L129
	}
L129:
	;
	v595 = v455
	goto L20
L130:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L131:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L132:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z20make_proc_old_formatP3THDP15st_schema_table(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v84 int64
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int64
	_ = v111
	var v113 int64
	_ = v113
	var v115 int64
	_ = v115
	var v118 int64
	_ = v118
	var v120 int64
	_ = v120
	var v122 int64
	_ = v122
	var v128 int64
	_ = v128
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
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
	var v180 int32
	_ = v180
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4)))
	v19 = int32(2)
	v21 = int32(16835108)
	goto L1
L1:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	goto L3
L2:
	;
	return v180
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v29 = F_alloc_root(m, v27, int32(176))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v39 = int32(1)
	if v29 == int32(0) {
		v180 = v39
		goto L9
	} else {
		goto L10
	}
L5:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L9:
	;
	goto L2
L10:
	;
	v42 = int32(16784344)
	v46 = v26 + v19*int32(40)
	v48 = v46 + int32(16)
	v50 = int32(0)
	v51, v51__h = 0x0, 0x0
	v52 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4))) = v52
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10, 1))) = uint8(v50)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 2))) = uint16(v50)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v50
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))) = v52
	base.Simd_p_v128_store(m, v29, int32(32), v51, v51__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 2))) = uint16(v50)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 68, 8))) = int64(-72057594037927932)
	v75 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 76, 1))) = uint8(v75)
	if v61&int32(4096) != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4)))
	F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v29, l0, v157, v158, int32(18483136))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L7
	} else {
		goto L21
	}
L12:
	;
	v81 = int32(223)
	goto L14
L13:
	;
	v81 = int32(255)
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4))) = v81
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 60, 8))) = v84
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 52, 8))) = v84
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v29
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 2320, 4)))
	if v91 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v103 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 80, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(16259232)
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 68, 2))))
	v109 = v107 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 68, 2))) = uint16(v109)
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 84, 8))) = v111
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 92, 8))) = v113
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 108, 4))) = v12 + int32(44)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 100, 8))) = v115
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 112, 8))) = v118
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 120, 8))) = v120
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 144, 4))) = int32(131071)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 136, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 128, 8))) = v122
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 172, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 148, 4))) = int32(16264684)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(16263796)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 52, 8))) = v128
	base.Simd_p_v128_store(m, v29, int32(152), v51, v51__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 1))) = uint8(v103)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = int32(2)
	if v141 == v103 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 560, 4)))
	v95 = int32(1)
	if base.Ui32(v95) < base.Ui32(v94-v95) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 512, 4))) = v99 + int32(1)
	goto L15
L18:
	;
	v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 70, 2))))
	v155 = v153 | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 70, 2))) = uint16(v155)
	goto L11
L19:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 560, 4)))
	if v146 == int32(1) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 528, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 528, 4))) = v149 + int32(1)
	goto L18
L21:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 2320, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 560, 4)))
	if v166 == int32(12) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v169 = v162 + int32(1608)
	goto L24
L23:
	;
	v169 = v165
	goto L24
L24:
	;
	v170 = F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m, v169, l0, v29)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L7
	} else {
		goto L25
	}
L25:
	;
	if v170 != 0 {
		v180 = v39
		goto L9
	} else {
		goto L26
	}
L26:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v173 = int32(0)
	if v173 <= v172 {
		v19 = v172
		v21 = v21 + int32(4)
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v180 = v173
	goto L9
}
func F__Z20merge_engine_optionsP19engine_option_valueS0_PS0_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int64
	_ = v67
	var v69 int64
	_ = v69
	var v72 int64
	_ = v72
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int64
	_ = v158
	var v160 int64
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v187 int64
	_ = v187
	var v189 int64
	_ = v189
	var v192 int64
	_ = v192
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v5
	if l0 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v250
L2:
	;
	if l1 == int32(0) {
		v250 = v5
		goto L1
	} else {
		goto L32
	}
L3:
	;
	v18 = l0
	goto L4
L4:
	;
	goto L6
L5:
	;
	v250 = int32(1)
	goto L1
L6:
	;
	v28 = F_alloc_root(m, l3, int32(24))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v28 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return int32(0)
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v38
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8)))
	v41 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 8))) = v40
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 1))) = uint8(v44)
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 21, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 21, 1))) = uint8(v46)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v48 == v41 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	goto L14
L14:
	;
	goto L5
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = v28
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	if v121 == int32(0) {
		goto L2
	} else {
		goto L31
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v28
	v119 = l2
	goto L15
L17:
	;
	v56 = v48
	goto L19
L18:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v93 == int32(0) {
		goto L16
	} else {
		goto L30
	}
L19:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 1))))
	if v60 == int32(1) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v87 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 1))) = uint8(v87)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 8))) = int64(0)
	goto L18
L21:
	;
	goto L20
L22:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
	if v86 != 0 {
		v56 = v86
		goto L19
	} else {
		goto L29
	}
L23:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
	if v63 == int32(0) {
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	v69 = int64(32)
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v67), base.I32_wrap_i64(int64(base.Ui64(v67)>>(uint(v69)%64))), base.I32_wrap_i64(v72), base.I32_wrap_i64(int64(base.Ui64(v72)>>(uint(v69)%64))), int32(0))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L10
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	if v81 == int32(0) {
		goto L21
	} else {
		goto L28
	}
L28:
	;
	goto L22
L29:
	;
	goto L18
L30:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = v28
	v119 = v12 + int32(12)
	goto L15
L31:
	;
	v18 = v121
	goto L4
L32:
	;
	v137 = l1
	goto L33
L33:
	;
	goto L35
L34:
	;
	v250 = v155
	goto L1
L35:
	;
	v146 = F_alloc_root(m, l3, int32(24))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v155 = base.B2i32(v146 == int32(0))
	if v146 == int32(0) {
		v250 = v155
		goto L1
	} else {
		goto L40
	}
L37:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L10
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
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 8))) = v158
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 8)))
	v161 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 16, 4))) = v161
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 8))) = v160
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 20, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 20, 1))) = uint8(v164)
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 21, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 21, 1))) = uint8(v166)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v168 == v161 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = v146
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 16, 4)))
	if v241 != 0 {
		v137 = v241
		goto L33
	} else {
		goto L57
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v146
	v239 = l2
	goto L41
L43:
	;
	v176 = v168
	goto L45
L44:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v213 == int32(0) {
		goto L42
	} else {
		goto L56
	}
L45:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 20, 1))))
	if v180 == int32(1) {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	v207 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 20, 1))) = uint8(v207)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 8))) = int64(0)
	goto L44
L47:
	;
	goto L46
L48:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4)))
	if v206 != 0 {
		v176 = v206
		goto L45
	} else {
		goto L55
	}
L49:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 4)))
	if v183 == int32(0) {
		goto L48
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 8)))
	v189 = int64(32)
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 8)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 4, 4)))
	v201 = m.T0[v200].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v187), base.I32_wrap_i64(int64(base.Ui64(v187)>>(uint(v189)%64))), base.I32_wrap_i64(v192), base.I32_wrap_i64(int64(base.Ui64(v192)>>(uint(v189)%64))), int32(0))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L10
	} else {
		goto L53
	}
L52:
	;
	goto L51
L53:
	;
	if v201 == int32(0) {
		goto L47
	} else {
		goto L54
	}
L54:
	;
	goto L48
L55:
	;
	goto L44
L56:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 16, 4))) = v146
	v239 = v12 + int32(12)
	goto L41
L57:
	;
	goto L34
}
func F__Z20prepare_schema_tableP3THDP3LEXP11Table_ident18enum_schema_tables(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	var v60 int32
	_ = v60
	var v207 int32
	_ = v207
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int64
	_ = v245
	var v248 int32
	_ = v248
	var v249 int64
	_ = v249
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v269, v269__h uint64
	_, _ = v269, v269__h
	var v270 int32
	_ = v270
	var v273 int64
	_ = v273
	var v294 int32
	_ = v294
	var v441 int32
	_ = v441
	var v464, v464__h uint64
	_, _ = v464, v464__h
	var v465 int32
	_ = v465
	var v468 int64
	_ = v468
	var v476 int32
	_ = v476
	var v492 int32
	_ = v492
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v544 int32
	_ = v544
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v625 int32
	_ = v625
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v645 int32
	_ = v645
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	switch l3 - int32(3) {
	case 0, 7, 38, 41, 43, 47:
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4)))
		if v15 != 0 {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v27 = F_alloc_root(m, v25, int32(712))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v35, v35__h = 0x0, 0x0
				v36 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = v36
				v39 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 8))) = v39
				base.Simd_p_v128_store(m, v27, v36, v35, v35__h)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 44, 8))) = v39
				base.Simd_p_v128_store(m, v27, int32(52), v35, v35__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 180, 4))) = v36
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 8))) = v39
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 1))) = uint8(v36)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 4))) = int32(4229)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 192, 4))) = v36
				v60 = int32(18584248)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 172, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 216, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 208, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 228, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 176, 4))) = v27 + int32(172)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = v27 + int32(184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 212, 4))) = v27 + int32(208)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 240, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 224, 4))) = v27 + int32(220)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 220, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 232, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 236, 4))) = v27 + int32(232)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 252, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 244, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 248, 4))) = v27 + int32(244)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 264, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 256, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 260, 4))) = v27 + int32(256)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 276, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 268, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 272, 4))) = v27 + int32(268)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 288, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 300, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 284, 4))) = v27 + int32(280)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 280, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 312, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 296, 4))) = v27 + int32(292)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 292, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 304, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 308, 4))) = v27 + int32(304)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 328, 4))) = v27 + int32(324)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 340, 4))) = v27 + int32(336)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 352, 4))) = v27 + int32(348)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 356, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 368, 4))) = v36
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 320, 8))) = v39
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 332, 8))) = v39
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 344, 8))) = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 380, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 364, 4))) = v27 + int32(360)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 360, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 372, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 376, 4))) = v27 + int32(372)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 392, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 452, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 428, 4))) = v27 + int32(424)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 420, 8))) = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 416, 4))) = v27 + int32(412)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 408, 8))) = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 404, 4))) = v27 + int32(400)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 396, 8))) = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 388, 4))) = v27 + int32(384)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 384, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 464, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 448, 4))) = v27 + int32(444)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 444, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 484, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 460, 4))) = v27 + int32(456)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 456, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 480, 4))) = v27 + int32(476)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 476, 4))) = v60
				v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4))) = v36
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 596, 8))) = v39
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 500, 8))) = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v207 & int32(-97)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 704, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 684, 4))) = v27 + int32(680)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 680, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 700, 4))) = v27 + int32(696)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 696, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 324, 4))) = int32(0)
				v231 = int32(1)
				v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
				if v233 == v231 {
					v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
					v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 88, 4)))
					v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 92, 4)))
					F_lex_string_casedn_root(m, v10+int32(8), v238, v240, v241)
					mBase = m.M
					v243 = m.ExcPending
					if v243 != 0 {
						return int32(0)
					} else {
						v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
						v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 88, 8))) = v245
						v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
						v249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 88, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 8))) = v249
						v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
						v254 = F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m, v251+int32(88))
						mBase = m.M
						v255 = m.ExcPending
						if v255 != 0 {
							return int32(0)
						} else {
							if v254 == int32(0) {
								v625 = v27
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 8, 4))) = l1 + int32(120)
								v631 = v625
								v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4)))
								v638 = F__Z18make_schema_selectP3THDP13st_select_lexP15st_schema_table(m, l0, v633, l3*int32(44)+int32(18623456))
								mBase = m.M
								v639 = m.ExcPending
								if v639 != 0 {
									return int32(0)
								} else {
									if v638 != 0 {
										v645 = int32(1)
									} else {
										v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 324, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 228, 4))) = v631
										v645 = int32(0)
									}
									m.G0 = v10 + int32(16)
									return v645
								}
							} else {
								v645 = v231
								m.G0 = v10 + int32(16)
								return v645
							}
						}
					}
				} else {
					v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
					v249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 88, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 8))) = v249
					v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
					v254 = F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m, v251+int32(88))
					mBase = m.M
					v255 = m.ExcPending
					if v255 != 0 {
						return int32(0)
					} else {
						if v254 == int32(0) {
							v625 = v27
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 8, 4))) = l1 + int32(120)
							v631 = v625
							v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4)))
							v638 = F__Z18make_schema_selectP3THDP13st_select_lexP15st_schema_table(m, l0, v633, l3*int32(44)+int32(18623456))
							mBase = m.M
							v639 = m.ExcPending
							if v639 != 0 {
								return int32(0)
							} else {
								if v638 != 0 {
									v645 = int32(1)
								} else {
									v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 324, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 228, 4))) = v631
									v645 = int32(0)
								}
								m.G0 = v10 + int32(16)
								return v645
							}
						} else {
							v645 = v231
							m.G0 = v10 + int32(16)
							return v645
						}
					}
				}
			}
		} else {
			v18 = F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string(m, l1, v14+int32(88))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				if v18 == int32(0) {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v27 = F_alloc_root(m, v25, int32(712))
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v35, v35__h = 0x0, 0x0
						v36 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = v36
						v39 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 8))) = v39
						base.Simd_p_v128_store(m, v27, v36, v35, v35__h)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 44, 8))) = v39
						base.Simd_p_v128_store(m, v27, int32(52), v35, v35__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 180, 4))) = v36
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 8))) = v39
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 1))) = uint8(v36)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 4))) = int32(4229)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 192, 4))) = v36
						v60 = int32(18584248)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 172, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 216, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 208, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 228, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 176, 4))) = v27 + int32(172)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = v27 + int32(184)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 212, 4))) = v27 + int32(208)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 240, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 224, 4))) = v27 + int32(220)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 220, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 232, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 236, 4))) = v27 + int32(232)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 252, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 244, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 248, 4))) = v27 + int32(244)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 264, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 256, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 260, 4))) = v27 + int32(256)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 276, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 268, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 272, 4))) = v27 + int32(268)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 288, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 300, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 284, 4))) = v27 + int32(280)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 280, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 312, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 296, 4))) = v27 + int32(292)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 292, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 304, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 308, 4))) = v27 + int32(304)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 328, 4))) = v27 + int32(324)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 340, 4))) = v27 + int32(336)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 352, 4))) = v27 + int32(348)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 356, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 368, 4))) = v36
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 320, 8))) = v39
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 332, 8))) = v39
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 344, 8))) = v39
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 380, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 364, 4))) = v27 + int32(360)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 360, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 372, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 376, 4))) = v27 + int32(372)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 392, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 452, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 428, 4))) = v27 + int32(424)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 420, 8))) = v39
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 416, 4))) = v27 + int32(412)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 408, 8))) = v39
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 404, 4))) = v27 + int32(400)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 396, 8))) = v39
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 388, 4))) = v27 + int32(384)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 384, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 464, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 448, 4))) = v27 + int32(444)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 444, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 484, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 460, 4))) = v27 + int32(456)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 456, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 480, 4))) = v27 + int32(476)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 476, 4))) = v60
						v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4))) = v36
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 596, 8))) = v39
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 500, 8))) = v39
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v207 & int32(-97)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 704, 4))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 684, 4))) = v27 + int32(680)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 680, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 700, 4))) = v27 + int32(696)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 696, 4))) = v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 324, 4))) = int32(0)
						v231 = int32(1)
						v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
						if v233 == v231 {
							v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
							v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 88, 4)))
							v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 92, 4)))
							F_lex_string_casedn_root(m, v10+int32(8), v238, v240, v241)
							mBase = m.M
							v243 = m.ExcPending
							if v243 != 0 {
								return int32(0)
							} else {
								v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
								v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 88, 8))) = v245
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
								v249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 88, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 8))) = v249
								v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
								v254 = F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m, v251+int32(88))
								mBase = m.M
								v255 = m.ExcPending
								if v255 != 0 {
									return int32(0)
								} else {
									if v254 == int32(0) {
										v625 = v27
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 8, 4))) = l1 + int32(120)
										v631 = v625
										v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4)))
										v638 = F__Z18make_schema_selectP3THDP13st_select_lexP15st_schema_table(m, l0, v633, l3*int32(44)+int32(18623456))
										mBase = m.M
										v639 = m.ExcPending
										if v639 != 0 {
											return int32(0)
										} else {
											if v638 != 0 {
												v645 = int32(1)
											} else {
												v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 324, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 228, 4))) = v631
												v645 = int32(0)
											}
											m.G0 = v10 + int32(16)
											return v645
										}
									} else {
										v645 = v231
										m.G0 = v10 + int32(16)
										return v645
									}
								}
							}
						} else {
							v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
							v249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 88, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 8))) = v249
							v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
							v254 = F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m, v251+int32(88))
							mBase = m.M
							v255 = m.ExcPending
							if v255 != 0 {
								return int32(0)
							} else {
								if v254 == int32(0) {
									v625 = v27
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 8, 4))) = l1 + int32(120)
									v631 = v625
									v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4)))
									v638 = F__Z18make_schema_selectP3THDP13st_select_lexP15st_schema_table(m, l0, v633, l3*int32(44)+int32(18623456))
									mBase = m.M
									v639 = m.ExcPending
									if v639 != 0 {
										return int32(0)
									} else {
										if v638 != 0 {
											v645 = int32(1)
										} else {
											v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 324, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 228, 4))) = v631
											v645 = int32(0)
										}
										m.G0 = v10 + int32(16)
										return v645
									}
								} else {
									v645 = v231
									m.G0 = v10 + int32(16)
									return v645
								}
							}
						}
					}
				} else {
					v645 = int32(1)
					m.G0 = v10 + int32(16)
					return v645
				}
			}
		}
	default:
		v631 = int32(0)
		v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4)))
		v638 = F__Z18make_schema_selectP3THDP13st_select_lexP15st_schema_table(m, l0, v633, l3*int32(44)+int32(18623456))
		mBase = m.M
		v639 = m.ExcPending
		if v639 != 0 {
			return int32(0)
		} else {
			if v638 != 0 {
				v645 = int32(1)
			} else {
				v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 324, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 228, 4))) = v631
				v645 = int32(0)
			}
			m.G0 = v10 + int32(16)
			return v645
		}
	case 3, 35:
		v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v261 = F_alloc_root(m, v259, int32(712))
		mBase = m.M
		v262 = m.ExcPending
		if v262 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v268 = m.ExcPending
			if v268 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v261 != 0 {
				v269, v269__h = 0x0, 0x0
				v270 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 24, 4))) = v270
				v273 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16, 8))) = v273
				base.Simd_p_v128_store(m, v261, v270, v269, v269__h)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 44, 8))) = v273
				base.Simd_p_v128_store(m, v261, int32(52), v269, v269__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 180, 4))) = v270
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 80, 8))) = v273
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 76, 1))) = uint8(v270)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 72, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 68, 4))) = int32(4229)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 192, 4))) = v270
				v294 = int32(18584248)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 172, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 216, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 184, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 208, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 228, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 176, 4))) = v261 + int32(172)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 188, 4))) = v261 + int32(184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 212, 4))) = v261 + int32(208)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 240, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 224, 4))) = v261 + int32(220)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 220, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 232, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 236, 4))) = v261 + int32(232)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 252, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 244, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 248, 4))) = v261 + int32(244)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 264, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 256, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 260, 4))) = v261 + int32(256)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 276, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 268, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 272, 4))) = v261 + int32(268)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 288, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 300, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 284, 4))) = v261 + int32(280)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 280, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 312, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 296, 4))) = v261 + int32(292)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 292, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 304, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 308, 4))) = v261 + int32(304)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 328, 4))) = v261 + int32(324)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 340, 4))) = v261 + int32(336)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 352, 4))) = v261 + int32(348)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 356, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 368, 4))) = v270
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 320, 8))) = v273
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 332, 8))) = v273
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 344, 8))) = v273
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 380, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 364, 4))) = v261 + int32(360)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 360, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 372, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 376, 4))) = v261 + int32(372)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 392, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 452, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 428, 4))) = v261 + int32(424)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 420, 8))) = v273
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 416, 4))) = v261 + int32(412)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 408, 8))) = v273
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 404, 4))) = v261 + int32(400)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 396, 8))) = v273
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 388, 4))) = v261 + int32(384)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 384, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 464, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 448, 4))) = v261 + int32(444)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 444, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 484, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 460, 4))) = v261 + int32(456)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 456, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 480, 4))) = v261 + int32(476)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 476, 4))) = v294
				v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 496, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 688, 4))) = v270
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 596, 8))) = v273
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 500, 8))) = v273
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 496, 4))) = v441 & int32(-97)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 704, 4))) = v270
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 684, 4))) = v261 + int32(680)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 680, 4))) = v294
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 700, 4))) = v261 + int32(696)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 696, 4))) = v294
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 96, 4))) = l1
			v464, v464__h = 0x0, 0x0
			v465 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 24, 4))) = v465
			v468 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 32, 8))) = v468
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 320, 8))) = v468
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 40, 1))) = uint8(v465)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 240, 4))) = v465
			v476 = int32(18584248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 232, 4))) = v476
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 312, 4))) = v465
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 304, 4))) = v476
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 288, 4))) = v465
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 368, 4))) = v465
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 280, 4))) = v476
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 328, 4))) = v261 + int32(324)
			v492 = v261 + int32(232)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 236, 4))) = v492
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 160, 4))) = v492
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 308, 4))) = v261 + int32(304)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 284, 4))) = v261 + int32(280)
			v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 41, 1))))
			v503 = v501 & int32(252)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 41, 1))) = uint8(v503)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 392, 4))) = v465
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 364, 4))) = v261 + int32(360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 360, 4))) = v476
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 384, 4))) = v476
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 388, 4))) = v261 + int32(384)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 228, 4))) = v465
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 220, 4))) = v476
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 224, 4))) = v261 + int32(220)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 612, 4))) = int32(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 436, 8))) = v468
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 432, 2))) = uint16(v465)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 192, 4))) = v465
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 120, 8))) = v468
			base.Simd_p_v128_store(m, v261, int32(104), v464, v464__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 184, 4))) = v476
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 188, 4))) = v261 + int32(184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 576, 4))) = v465
			v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 496, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 496, 4))) = v544&int32(-33554432) | int32(57344)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 76, 1))) = uint8(v465)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 68, 4))) = int32(4229)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 80, 4))) = v465
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 630, 1))) = uint8(v465)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 552, 4))) = v465
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 52, 8))) = v468
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 500, 8))) = v468
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 608, 4))) = v465
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 621, 8))) = v468
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16, 4))) = v465
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 616, 8))) = v468
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 648, 1))) = uint8(v465)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 688, 4))) = v465
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 632, 8))) = v468
			base.Simd_p_v128_store(m, v261, int32(528), v464, v464__h)
			base.Simd_p_v128_store(m, v261, int32(512), v464, v464__h)
			base.Simd_p_v128_store(m, v261, int32(560), v464, v464__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 64, 4))) = v261
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 704, 4))) = v465
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 684, 4))) = v261 + int32(680)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 680, 4))) = v476
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 700, 4))) = v261 + int32(696)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 696, 4))) = v476
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 692, 1))) = uint8(v465)
			base.Simd_p_v128_store(m, v261, int32(592), v464, v464__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 644, 4))) = v465
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 472, 4))) = v465
			base.Simd_p_v128_store(m, v261, int32(144), v464, v464__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 640, 4))) = v465
			v610 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 588, 4))) = v610
			v614 = int32(3)
			v618 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v261, l0, l2, v610, v610, v614, v614, v610, v610)
			mBase = m.M
			v619 = m.ExcPending
			if v619 != 0 {
				return int32(0)
			} else {
				if v618 == int32(0) {
					v645 = int32(1)
					m.G0 = v10 + int32(16)
					return v645
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v258
					v625 = v261
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 8, 4))) = l1 + int32(120)
					v631 = v625
					v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4)))
					v638 = F__Z18make_schema_selectP3THDP13st_select_lexP15st_schema_table(m, l0, v633, l3*int32(44)+int32(18623456))
					mBase = m.M
					v639 = m.ExcPending
					if v639 != 0 {
						return int32(0)
					} else {
						if v638 != 0 {
							v645 = int32(1)
						} else {
							v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 324, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 228, 4))) = v631
							v645 = int32(0)
						}
						m.G0 = v10 + int32(16)
						return v645
					}
				}
			}
		}
	}
}
func F__Z20throw_bounds_warningP3THDPKcbbx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	if l2 != 0 {
		if l3 != 0 {
			v16 = F_longlong10_to_str(m, l4, v9+int32(-32), int32(10))
			mBase = m.M
		} else {
			v20 = F_longlong10_to_str(m, l4, v9+int32(-32), int32(-10))
			mBase = m.M
		}
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
		v23 = v21 & int64(4194304)
		if v23 != int64(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v9 + int32(-32)
			F_my_error(m, int32(1231), int32(0), v11)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				v54 = base.I32_wrap_i64(int64(base.Ui64(v23) >> (uint(int64(22)) % 64)))
				m.G0 = v11 - int32(-64)
				return v54
			}
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1168, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v9 + int32(-32)
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1292), v40, v9+int32(-48))
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				v54 = base.I32_wrap_i64(int64(base.Ui64(v23) >> (uint(int64(22)) % 64)))
				m.G0 = v11 - int32(-64)
				return v54
			}
		}
	} else {
		v54 = int32(0)
		m.G0 = v11 - int32(-64)
		return v54
	}
}
