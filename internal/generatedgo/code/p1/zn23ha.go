package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN23ha_innodb_binlog_reader16read_binlog_dataEPhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int64
	_ = v144
	var v147 int32
	_ = v147
	var v165 int32
	_ = v165
	var v175 int64
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int64
	_ = v182
	var v183 int64
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int64
	_ = v187
	var v188 int64
	_ = v188
	var v201 int32
	_ = v201
	var v202 int64
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int64
	_ = v220
	var v223 int32
	_ = v223
	var v241 int32
	_ = v241
	var v251 int64
	_ = v251
	var v255 int32
	_ = v255
	var v257 int64
	_ = v257
	var v258 int64
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v270 int32
	_ = v270
	var v271 int64
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int64
	_ = v289
	var v292 int32
	_ = v292
	var v310 int32
	_ = v310
	var v320 int64
	_ = v320
	var v324 int32
	_ = v324
	var v326 int64
	_ = v326
	var v327 int64
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v339 int32
	_ = v339
	var v340 int64
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int64
	_ = v358
	var v361 int32
	_ = v361
	var v379 int32
	_ = v379
	var v389 int64
	_ = v389
	var v393 int32
	_ = v393
	var v395 int64
	_ = v395
	var v396 int64
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int64
	_ = v400
	var v410 int32
	_ = v410
	var v411 int64
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int64
	_ = v429
	var v432 int32
	_ = v432
	var v450 int32
	_ = v450
	var v460 int64
	_ = v460
	var v464 int32
	_ = v464
	var v466 int64
	_ = v466
	var v467 int64
	_ = v467
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int64
	_ = v471
	var v481 int32
	_ = v481
	var v482 int64
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v500 int64
	_ = v500
	var v503 int32
	_ = v503
	var v521 int32
	_ = v521
	var v531 int64
	_ = v531
	var v535 int32
	_ = v535
	var v537 int64
	_ = v537
	var v538 int64
	_ = v538
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int64
	_ = v542
	var v554 int32
	_ = v554
	var v555 int64
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v573 int64
	_ = v573
	var v576 int32
	_ = v576
	var v594 int32
	_ = v594
	var v604 int64
	_ = v604
	var v608 int32
	_ = v608
	var v610 int64
	_ = v610
	var v611 int64
	_ = v611
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v623 int32
	_ = v623
	var v624 int64
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v642 int64
	_ = v642
	var v645 int32
	_ = v645
	var v663 int32
	_ = v663
	var v673 int64
	_ = v673
	var v677 int32
	_ = v677
	var v679 int64
	_ = v679
	var v680 int64
	_ = v680
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v692 int32
	_ = v692
	var v693 int64
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v711 int64
	_ = v711
	var v714 int32
	_ = v714
	var v732 int32
	_ = v732
	var v742 int64
	_ = v742
	var v746 int32
	_ = v746
	var v748 int64
	_ = v748
	var v749 int64
	_ = v749
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v753 int64
	_ = v753
	var v763 int32
	_ = v763
	var v764 int64
	_ = v764
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v773 int32
	_ = v773
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v782 int64
	_ = v782
	var v785 int32
	_ = v785
	var v803 int32
	_ = v803
	var v813 int64
	_ = v813
	var v817 int32
	_ = v817
	var v819 int64
	_ = v819
	var v820 int64
	_ = v820
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v824 int64
	_ = v824
	var v826 int32
	_ = v826
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v854 int32
	_ = v854
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v872 int32
	_ = v872
	var v873 int64
	_ = v873
	var v876 int32
	_ = v876
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v888 int32
	_ = v888
	var v891 int64
	_ = v891
	var v892 int64
	_ = v892
	var v893 int32
	_ = v893
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v913 int64
	_ = v913
	var v915 int32
	_ = v915
	var v916, v916__h uint64
	_, _ = v916, v916__h
	var v919 int32
	_ = v919
	var v920, v920__h uint64
	_, _ = v920, v920__h
	var v923 int32
	_ = v923
	var v930 int32
	_ = v930
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v938 int32
	_ = v938
	var v942 int32
	_ = v942
	var v947 int32
	_ = v947
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v980 int64
	_ = v980
	var v983 int64
	_ = v983
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v994 int32
	_ = v994
	var v999 int64
	_ = v999
	var v1000 int64
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1006 int64
	_ = v1006
	var v1007 int64
	_ = v1007
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1022 int32
	_ = v1022
	var v1023 int64
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1032 int32
	_ = v1032
	var v1034 int32
	_ = v1034
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1041 int64
	_ = v1041
	var v1044 int32
	_ = v1044
	var v1062 int32
	_ = v1062
	var v1072 int64
	_ = v1072
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1079 int64
	_ = v1079
	var v1080 int64
	_ = v1080
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1092 int32
	_ = v1092
	var v1093 int64
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1102 int32
	_ = v1102
	var v1104 int32
	_ = v1104
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1111 int64
	_ = v1111
	var v1114 int32
	_ = v1114
	var v1132 int32
	_ = v1132
	var v1142 int64
	_ = v1142
	var v1146 int32
	_ = v1146
	var v1148 int64
	_ = v1148
	var v1149 int64
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1153 int64
	_ = v1153
	var v1162 int32
	_ = v1162
	var v1163 int64
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1172 int32
	_ = v1172
	var v1174 int32
	_ = v1174
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1181 int64
	_ = v1181
	var v1184 int32
	_ = v1184
	var v1202 int32
	_ = v1202
	var v1212 int64
	_ = v1212
	var v1216 int32
	_ = v1216
	var v1218 int64
	_ = v1218
	var v1219 int64
	_ = v1219
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1223 int64
	_ = v1223
	var v1232 int32
	_ = v1232
	var v1233 int64
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1242 int32
	_ = v1242
	var v1244 int32
	_ = v1244
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1251 int64
	_ = v1251
	var v1254 int32
	_ = v1254
	var v1272 int32
	_ = v1272
	var v1282 int64
	_ = v1282
	var v1286 int32
	_ = v1286
	var v1288 int64
	_ = v1288
	var v1289 int64
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1294 int32
	_ = v1294
	var v1295 int64
	_ = v1295
	var v1305 int32
	_ = v1305
	var v1306 int64
	_ = v1306
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1315 int32
	_ = v1315
	var v1317 int32
	_ = v1317
	var v1320 int32
	_ = v1320
	var v1321 int32
	_ = v1321
	var v1324 int64
	_ = v1324
	var v1327 int32
	_ = v1327
	var v1345 int32
	_ = v1345
	var v1355 int64
	_ = v1355
	var v1359 int32
	_ = v1359
	var v1361 int64
	_ = v1361
	var v1362 int64
	_ = v1362
	var v1364 int32
	_ = v1364
	var v1365 int32
	_ = v1365
	var v1366 int64
	_ = v1366
	var v1379 int32
	_ = v1379
	var v1382 int64
	_ = v1382
	var v1388 int32
	_ = v1388
	var v1389, v1389__h uint64
	_, _ = v1389, v1389__h
	var v1392 int32
	_ = v1392
	var v1393, v1393__h uint64
	_, _ = v1393, v1393__h
	var v1396 int64
	_ = v1396
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1403 int32
	_ = v1403
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1406 int32
	_ = v1406
	var v1409 int32
	_ = v1409
	var v1410 int32
	_ = v1410
	var v1416 int32
	_ = v1416
	var v1420 int32
	_ = v1420
	var v1423 int32
	_ = v1423
	var v1424, v1424__h uint64
	_, _ = v1424, v1424__h
	var v1427 int32
	_ = v1427
	var v1428, v1428__h uint64
	_, _ = v1428, v1428__h
	var v1431 int64
	_ = v1431
	var v1435 int32
	_ = v1435
	var v1436 int32
	_ = v1436
	var v1437 int32
	_ = v1437
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1444 int32
	_ = v1444
	var v1447 int32
	_ = v1447
	var v1453 int32
	_ = v1453
	var v1457 int32
	_ = v1457
	var v1459 int32
	_ = v1459
	var v1469 int32
	_ = v1469
	var v1474 int64
	_ = v1474
	var v1477 int64
	_ = v1477
	var v1478 int32
	_ = v1478
	var v1479 int32
	_ = v1479
	var v1483 int32
	_ = v1483
	var v1484 int32
	_ = v1484
	var v1485 int32
	_ = v1485
	var v1486 int32
	_ = v1486
	var v1489 int32
	_ = v1489
	var v1490 int32
	_ = v1490
	var v1496 int32
	_ = v1496
	var v1500 int32
	_ = v1500
	var v1504 int32
	_ = v1504
	var v1506 int32
	_ = v1506
	var v1507 int32
	_ = v1507
	var v1509 int32
	_ = v1509
	var v1511 int32
	_ = v1511
	var v1516 int32
	_ = v1516
	var v1521 int32
	_ = v1521
	var v1522 int32
	_ = v1522
	var v1523 int32
	_ = v1523
	var v1526 int32
	_ = v1526
	var v1530 int32
	_ = v1530
	var v1531 int32
	_ = v1531
	var v1536 int32
	_ = v1536
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1553 int32
	_ = v1553
	var v1572 int32
	_ = v1572
	var v1575 int64
	_ = v1575
	var v1581 int64
	_ = v1581
	var v1583 int64
	_ = v1583
	var v1585 int32
	_ = v1585
	var v1588 int32
	_ = v1588
	var v1595 int32
	_ = v1595
	var v1596 int32
	_ = v1596
	var v1597 int32
	_ = v1597
	var v1598 int32
	_ = v1598
	var v1601 int32
	_ = v1601
	var v1602 int32
	_ = v1602
	var v1608 int32
	_ = v1608
	var v1614 int32
	_ = v1614
	var v1619 int32
	_ = v1619
	var v1626 int32
	_ = v1626
	var v1632 int32
	_ = v1632
	var v1664 int32
	_ = v1664
	var v1665 int64
	_ = v1665
	var v1667 int32
	_ = v1667
	var v1668 int32
	_ = v1668
	var v1670 int32
	_ = v1670
	v26 = m.G0
	v28 = v26 - int32(16)
	m.G0 = v28
	v31 = l0 + int32(1240)
	v33 = l0 + int32(128)
	v35 = l0 + int32(1352)
	v37 = l0 + int32(40)
	v43 = int32(0)
	v54 = l2
	v56 = l1
	goto L2
L1:
	;
	m.G0 = v28 + int32(16)
	F__ZN19binlog_chunk_reader7releaseEb(m, l0+int32(40), base.B2i32(v1632 == int32(0)))
	mBase = m.M
	v1664 = m.ExcPending
	if v1664 != 0 {
		goto L11
	} else {
		goto L261
	}
L2:
	;
	goto L5
L3:
	;
	v1632 = v43 + v1553
	goto L1
L4:
	;
	v933 = int32(0)
	v934 = m.G0
	v936 = v934 - int32(16)
	m.G0 = v936
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if v938 == v933 {
		v1553 = v933
		goto L146
	} else {
		goto L147
	}
L5:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4)))
	if v90 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1340, 4)))
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1344, 4)))
	if base.Ui32(v833) < base.Ui32(v832) {
		goto L114
	} else {
		goto L115
	}
L7:
	;
	goto L6
L8:
	;
	v91 = int32(-1)
	switch v90 - int32(1) {
	case 0:
		goto L4
	case 1:
		goto L7
	default:
		v1632 = v91
		goto L1
	}
L9:
	;
	goto L10
L10:
	;
	v96 = F__ZN19binlog_chunk_reader9read_dataEPhib(m, v37, v35, int32(45), int32(1))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v96 < int32(0) {
		v1632 = v96
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if v96 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v1632 = v43
	goto L1
L15:
	;
	goto L16
L16:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
	if v104&int32(63) != int32(1) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v109 != int32(1) {
		goto L5
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1340, 4))) = v96
	v115 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v115)
	v125 = v35 & int32(-8)
	v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 8)))
	v127 = int32(7)
	v128 = v35 & v127
	v129 = int32(3)
	v130 = v128 << (uint(v129) % 32)
	v135 = base.I32_wrap_i64(int64(base.Ui64(v126)>>(uint(base.I64_extend_i32_u(v130))%64))) & v127
	v137 = v135 + int32(1)
	v140 = int32(base.Ui32(v137)>>(uint(v129)%32)) + v137
	v141 = v140 + v128
	if base.Ui32(int32(9)) <= base.Ui32(v141) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v112 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 73, 1))) = uint8(v112)
	goto L5
L21:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	v180 = v96 + v35
	if base.Ui32(v180) < base.Ui32(v179) {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v35 + v140
	goto L21
L23:
	;
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 8)))
	v147 = int32(3)
	v175 = v144&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v141<<(uint(v147)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v130))%64) | int64(base.Ui64(v126)>>(uint(base.I64_extend_i32_u(v130|v147))%64))
	goto L22
L24:
	;
	goto L25
L25:
	;
	v165 = int32(3)
	v175 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v128+v135)<<(uint(v165)%32)))%64))&v126) >> (uint(base.I64_extend_i32_u(v130|v165)) % 64))
	goto L22
L26:
	;
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v183 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))))
	v185 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v182, v183, int32(8579755))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L11
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	v188 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 8))) = v188
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 8))) = v187
	if v187 == v188 {
		v826 = v179
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v1632 = v185
	goto L1
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1344, 4))) = v826 - v35
	goto L5
L31:
	;
	v201 = v179 & int32(-8)
	v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 8)))
	v203 = int32(7)
	v204 = v179 & v203
	v205 = int32(3)
	v206 = v204 << (uint(v205) % 32)
	v211 = base.I32_wrap_i64(int64(base.Ui64(v202)>>(uint(base.I64_extend_i32_u(v206))%64))) & v203
	v213 = v211 + int32(1)
	v216 = int32(base.Ui32(v213)>>(uint(v205)%32)) + v213
	v217 = v216 + v204
	if base.Ui32(int32(9)) <= base.Ui32(v217) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if base.Ui32(v180) < base.Ui32(v255) {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v251
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v179 + v216
	goto L32
L34:
	;
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 8)))
	v223 = int32(3)
	v251 = v220&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v217<<(uint(v223)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v206))%64) | int64(base.Ui64(v202)>>(uint(base.I64_extend_i32_u(v206|v223))%64))
	goto L33
L35:
	;
	goto L36
L36:
	;
	v241 = int32(3)
	v251 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v204+v211)<<(uint(v241)%32)))%64))&v202) >> (uint(base.I64_extend_i32_u(v206|v241)) % 64))
	goto L33
L37:
	;
	v257 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v258 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))))
	v260 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v257, v258, int32(8579755))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L11
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v270 = v255 & int32(-8)
	v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 8)))
	v272 = int32(7)
	v273 = v255 & v272
	v274 = int32(3)
	v275 = v273 << (uint(v274) % 32)
	v280 = base.I32_wrap_i64(int64(base.Ui64(v271)>>(uint(base.I64_extend_i32_u(v275))%64))) & v272
	v282 = v280 + int32(1)
	v285 = int32(base.Ui32(v282)>>(uint(v274)%32)) + v282
	v286 = v285 + v273
	if base.Ui32(int32(9)) <= base.Ui32(v286) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v1632 = v260
	goto L1
L41:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if base.Ui32(v180) < base.Ui32(v324) {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v320
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v255 + v285
	goto L41
L43:
	;
	v289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 8, 8)))
	v292 = int32(3)
	v320 = v289&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v286<<(uint(v292)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v275))%64) | int64(base.Ui64(v271)>>(uint(base.I64_extend_i32_u(v275|v292))%64))
	goto L42
L44:
	;
	goto L45
L45:
	;
	v310 = int32(3)
	v320 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v273+v280)<<(uint(v310)%32)))%64))&v271) >> (uint(base.I64_extend_i32_u(v275|v310)) % 64))
	goto L42
L46:
	;
	v326 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v327 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))))
	v329 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v326, v327, int32(8579755))
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L11
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v339 = v324 & int32(-8)
	v340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 8)))
	v341 = int32(7)
	v342 = v324 & v341
	v343 = int32(3)
	v344 = v342 << (uint(v343) % 32)
	v349 = base.I32_wrap_i64(int64(base.Ui64(v340)>>(uint(base.I64_extend_i32_u(v344))%64))) & v341
	v351 = v349 + int32(1)
	v354 = int32(base.Ui32(v351)>>(uint(v343)%32)) + v351
	v355 = v354 + v342
	if base.Ui32(int32(9)) <= base.Ui32(v355) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	v1632 = v329
	goto L1
L50:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if base.Ui32(v180) < base.Ui32(v393) {
		goto L55
	} else {
		goto L56
	}
L51:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v389
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v324 + v354
	goto L50
L52:
	;
	v358 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 8, 8)))
	v361 = int32(3)
	v389 = v358&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v355<<(uint(v361)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v344))%64) | int64(base.Ui64(v340)>>(uint(base.I64_extend_i32_u(v344|v361))%64))
	goto L51
L53:
	;
	goto L54
L54:
	;
	v379 = int32(3)
	v389 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v342+v349)<<(uint(v379)%32)))%64))&v340) >> (uint(base.I64_extend_i32_u(v344|v379)) % 64))
	goto L51
L55:
	;
	v395 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v396 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))))
	v398 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v395, v396, int32(8579755))
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L11
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v400 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 8))) = v400
	v410 = v393 & int32(-8)
	v411 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 8)))
	v412 = int32(7)
	v413 = v393 & v412
	v414 = int32(3)
	v415 = v413 << (uint(v414) % 32)
	v420 = base.I32_wrap_i64(int64(base.Ui64(v411)>>(uint(base.I64_extend_i32_u(v415))%64))) & v412
	v422 = v420 + int32(1)
	v425 = int32(base.Ui32(v422)>>(uint(v414)%32)) + v422
	v426 = v425 + v413
	if base.Ui32(int32(9)) <= base.Ui32(v426) {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	v1632 = v398
	goto L1
L59:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if base.Ui32(v180) < base.Ui32(v464) {
		goto L64
	} else {
		goto L65
	}
L60:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v460
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v393 + v425
	goto L59
L61:
	;
	v429 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 8)))
	v432 = int32(3)
	v460 = v429&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v426<<(uint(v432)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v415))%64) | int64(base.Ui64(v411)>>(uint(base.I64_extend_i32_u(v415|v432))%64))
	goto L60
L62:
	;
	goto L63
L63:
	;
	v450 = int32(3)
	v460 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v413+v420)<<(uint(v450)%32)))%64))&v411) >> (uint(base.I64_extend_i32_u(v415|v450)) % 64))
	goto L60
L64:
	;
	v466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v467 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))))
	v469 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v466, v467, int32(8579755))
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L11
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v471 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 8))) = v471
	v481 = v464 & int32(-8)
	v482 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 8)))
	v483 = int32(7)
	v484 = v464 & v483
	v485 = int32(3)
	v486 = v484 << (uint(v485) % 32)
	v491 = base.I32_wrap_i64(int64(base.Ui64(v482)>>(uint(base.I64_extend_i32_u(v486))%64))) & v483
	v493 = v491 + int32(1)
	v496 = int32(base.Ui32(v493)>>(uint(v485)%32)) + v493
	v497 = v496 + v484
	if base.Ui32(int32(9)) <= base.Ui32(v497) {
		goto L70
	} else {
		goto L71
	}
L67:
	;
	v1632 = v469
	goto L1
L68:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if base.Ui32(v180) < base.Ui32(v535) {
		goto L73
	} else {
		goto L74
	}
L69:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v531
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v464 + v496
	goto L68
L70:
	;
	v500 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 8, 8)))
	v503 = int32(3)
	v531 = v500&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v497<<(uint(v503)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v486))%64) | int64(base.Ui64(v482)>>(uint(base.I64_extend_i32_u(v486|v503))%64))
	goto L69
L71:
	;
	goto L72
L72:
	;
	v521 = int32(3)
	v531 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v484+v491)<<(uint(v521)%32)))%64))&v482) >> (uint(base.I64_extend_i32_u(v486|v521)) % 64))
	goto L69
L73:
	;
	v537 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v538 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))))
	v540 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v537, v538, int32(8579755))
	mBase = m.M
	v541 = m.ExcPending
	if v541 != 0 {
		goto L11
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v542 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 8))) = v542
	if v542 == int64(0) {
		v826 = v535
		goto L30
	} else {
		goto L77
	}
L76:
	;
	v1632 = v540
	goto L1
L77:
	;
	v554 = v535 & int32(-8)
	v555 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 8)))
	v556 = int32(7)
	v557 = v535 & v556
	v558 = int32(3)
	v559 = v557 << (uint(v558) % 32)
	v564 = base.I32_wrap_i64(int64(base.Ui64(v555)>>(uint(base.I64_extend_i32_u(v559))%64))) & v556
	v566 = v564 + int32(1)
	v569 = int32(base.Ui32(v566)>>(uint(v558)%32)) + v566
	v570 = v569 + v557
	if base.Ui32(int32(9)) <= base.Ui32(v570) {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if base.Ui32(v180) < base.Ui32(v608) {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v604
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v535 + v569
	goto L78
L80:
	;
	v573 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 8, 8)))
	v576 = int32(3)
	v604 = v573&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v570<<(uint(v576)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v559))%64) | int64(base.Ui64(v555)>>(uint(base.I64_extend_i32_u(v559|v576))%64))
	goto L79
L81:
	;
	goto L82
L82:
	;
	v594 = int32(3)
	v604 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v557+v564)<<(uint(v594)%32)))%64))&v555) >> (uint(base.I64_extend_i32_u(v559|v594)) % 64))
	goto L79
L83:
	;
	v610 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v611 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))))
	v613 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v610, v611, int32(8579755))
	mBase = m.M
	v614 = m.ExcPending
	if v614 != 0 {
		goto L11
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v623 = v608 & int32(-8)
	v624 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 8)))
	v625 = int32(7)
	v626 = v608 & v625
	v627 = int32(3)
	v628 = v626 << (uint(v627) % 32)
	v633 = base.I32_wrap_i64(int64(base.Ui64(v624)>>(uint(base.I64_extend_i32_u(v628))%64))) & v625
	v635 = v633 + int32(1)
	v638 = int32(base.Ui32(v635)>>(uint(v627)%32)) + v635
	v639 = v638 + v626
	if base.Ui32(int32(9)) <= base.Ui32(v639) {
		goto L89
	} else {
		goto L90
	}
L86:
	;
	v1632 = v613
	goto L1
L87:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if base.Ui32(v180) < base.Ui32(v677) {
		goto L92
	} else {
		goto L93
	}
L88:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v673
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v608 + v638
	goto L87
L89:
	;
	v642 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 8, 8)))
	v645 = int32(3)
	v673 = v642&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v639<<(uint(v645)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v628))%64) | int64(base.Ui64(v624)>>(uint(base.I64_extend_i32_u(v628|v645))%64))
	goto L88
L90:
	;
	goto L91
L91:
	;
	v663 = int32(3)
	v673 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v626+v633)<<(uint(v663)%32)))%64))&v624) >> (uint(base.I64_extend_i32_u(v628|v663)) % 64))
	goto L88
L92:
	;
	v679 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v680 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))))
	v682 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v679, v680, int32(8579755))
	mBase = m.M
	v683 = m.ExcPending
	if v683 != 0 {
		goto L11
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v692 = v677 & int32(-8)
	v693 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 8)))
	v694 = int32(7)
	v695 = v677 & v694
	v696 = int32(3)
	v697 = v695 << (uint(v696) % 32)
	v702 = base.I32_wrap_i64(int64(base.Ui64(v693)>>(uint(base.I64_extend_i32_u(v697))%64))) & v694
	v704 = v702 + int32(1)
	v707 = int32(base.Ui32(v704)>>(uint(v696)%32)) + v704
	v708 = v707 + v695
	if base.Ui32(int32(9)) <= base.Ui32(v708) {
		goto L98
	} else {
		goto L99
	}
L95:
	;
	v1632 = v682
	goto L1
L96:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if base.Ui32(v180) < base.Ui32(v746) {
		goto L101
	} else {
		goto L102
	}
L97:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v742
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v677 + v707
	goto L96
L98:
	;
	v711 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 8, 8)))
	v714 = int32(3)
	v742 = v711&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v708<<(uint(v714)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v697))%64) | int64(base.Ui64(v693)>>(uint(base.I64_extend_i32_u(v697|v714))%64))
	goto L97
L99:
	;
	goto L100
L100:
	;
	v732 = int32(3)
	v742 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v695+v702)<<(uint(v732)%32)))%64))&v693) >> (uint(base.I64_extend_i32_u(v697|v732)) % 64))
	goto L97
L101:
	;
	v748 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v749 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))))
	v751 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v748, v749, int32(8579755))
	mBase = m.M
	v752 = m.ExcPending
	if v752 != 0 {
		goto L11
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v753 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 8))) = v753
	v763 = v746 & int32(-8)
	v764 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 0, 8)))
	v765 = int32(7)
	v766 = v746 & v765
	v767 = int32(3)
	v768 = v766 << (uint(v767) % 32)
	v773 = base.I32_wrap_i64(int64(base.Ui64(v764)>>(uint(base.I64_extend_i32_u(v768))%64))) & v765
	v775 = v773 + int32(1)
	v778 = int32(base.Ui32(v775)>>(uint(v767)%32)) + v775
	v779 = v778 + v766
	if base.Ui32(int32(9)) <= base.Ui32(v779) {
		goto L107
	} else {
		goto L108
	}
L104:
	;
	v1632 = v751
	goto L1
L105:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if base.Ui32(v180) < base.Ui32(v817) {
		goto L110
	} else {
		goto L111
	}
L106:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v813
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v746 + v778
	goto L105
L107:
	;
	v782 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 8, 8)))
	v785 = int32(3)
	v813 = v782&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v779<<(uint(v785)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v768))%64) | int64(base.Ui64(v764)>>(uint(base.I64_extend_i32_u(v768|v785))%64))
	goto L106
L108:
	;
	goto L109
L109:
	;
	v803 = int32(3)
	v813 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v766+v773)<<(uint(v803)%32)))%64))&v764) >> (uint(base.I64_extend_i32_u(v768|v803)) % 64))
	goto L106
L110:
	;
	v819 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v820 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))))
	v822 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v819, v820, int32(8579755))
	mBase = m.M
	v823 = m.ExcPending
	if v823 != 0 {
		goto L11
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v824 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1320, 8))) = v824
	v826 = v817
	goto L30
L113:
	;
	v1632 = v822
	goto L1
L114:
	;
	v835 = v832 - v833
	if v54 < v835 {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	v846 = v43
	v847 = v833
	v849 = v54
	v850 = v56
	goto L116
L116:
	;
	if v849 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L117:
	;
	v837 = v54
	goto L119
L118:
	;
	v837 = v835
	goto L119
L119:
	;
	if v837 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	base.MemoryCopy(m, v56, v833+v35, v837)
	goto L122
L121:
	;
	goto L122
L122:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1344, 4)))
	v841 = v840 + v837
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1344, 4))) = v841
	v846 = v43 + v837
	v847 = v841
	v849 = v54 - v837
	v850 = v837 + v56
	goto L116
L123:
	;
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1340, 4)))
	if v867 != v870 {
		v1632 = v866
		goto L1
	} else {
		goto L132
	}
L124:
	;
	v866 = v846
	v867 = v847
	v868 = int32(0)
	v869 = v850
	goto L123
L125:
	;
	goto L126
L126:
	;
	v854 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v854 != int32(1) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v866 = v846
	v867 = v847
	v868 = v849
	v869 = v850
	goto L123
L128:
	;
	goto L129
L129:
	;
	v858 = F__ZN19binlog_chunk_reader9read_dataEPhib(m, v37, v850, v849, int32(0))
	mBase = m.M
	v859 = m.ExcPending
	if v859 != 0 {
		goto L11
	} else {
		goto L130
	}
L130:
	;
	if v858 < int32(0) {
		v1632 = v91
		goto L1
	} else {
		goto L131
	}
L131:
	;
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1344, 4)))
	v866 = v846 + v858
	v867 = v865
	v868 = v849 - v858
	v869 = v858 + v850
	goto L123
L132:
	;
	v872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v872 != 0 {
		v1632 = v866
		goto L1
	} else {
		goto L133
	}
L133:
	;
	v873 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 8)))
	if v873 == int64(0) {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v930 = int32(0)
	if v866 == v930 {
		v43 = v930
		v54 = v868
		v56 = v869
		goto L2
	} else {
		goto L145
	}
L135:
	;
	v876 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4))) = v876
	if v868 == v876 {
		goto L134
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	v888 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v888
	v891 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 8)))
	v892 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 8)))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v893 == v888 {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if base.Ui32(v880) < base.Ui32(v882-int32(7)) {
		v43 = v866
		v54 = v868
		v56 = v869
		goto L2
	} else {
		goto L139
	}
L139:
	;
	if v866 == int32(0) {
		v43 = v866
		v54 = v868
		v56 = v869
		goto L2
	} else {
		goto L140
	}
L140:
	;
	v1632 = v866
	goto L1
L141:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v33, l0+int32(144), int32(136))
	mBase = m.M
	v898 = m.ExcPending
	if v898 != 0 {
		goto L11
	} else {
		goto L144
	}
L142:
	;
	v900 = v888
	goto L143
L143:
	;
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v904 = v901 + v900*int32(136)
	v905 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 133, 1))) = uint8(v905)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 84, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 48, 8))) = v891
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 40, 8))) = v892
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4))) = v905
	v913 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8))) = v913
	v915 = int32(8)
	v919 = int32(24)
	base.Simd_p_fx332(m, v37, v31)
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v923 + v905
	goto L134
L144:
	;
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v900 = v899
	goto L143
L145:
	;
	v1632 = v866
	goto L1
L146:
	;
	m.G0 = v936 + int32(16)
	if v1553 < int32(0) {
		v1632 = v91
		goto L1
	} else {
		goto L244
	}
L147:
	;
	v942 = l0 + int32(144)
	v947 = v938
	goto L148
L148:
	;
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v969 = int32(136)
	v971 = v968 + v947*v969
	v973 = v971 - v969
	v974 = int32(-1)
	v976 = v971 - int32(52)
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 0, 4)))
	switch v977 {
	case 0:
		goto L154
	case 1, 3:
		goto L153
	case 2:
		goto L151
	case 4:
		goto L150
	default:
		v1553 = v974
		goto L146
	}
L149:
	;
	v1504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971-int32(60))), 0, 4)))
	v1506 = v971 - int32(56)
	v1507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1506)), 0, 4)))
	if base.Ui32(v1507) < base.Ui32(v1504) {
		goto L229
	} else {
		goto L230
	}
L150:
	;
	goto L149
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 0, 4))) = int32(3)
	v1474 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971-int32(72))), 0, 8)))
	v1477 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971-int32(80))), 0, 8)))
	v1478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if base.Ui32(v1479) <= base.Ui32(v1478) {
		goto L225
	} else {
		goto L226
	}
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 0, 4))) = int32(4)
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v947 = v1469
	goto L148
L153:
	;
	F__ZN19binlog_chunk_reader11restore_posEPNS_14saved_positionE(m, v37, v973)
	mBase = m.M
	v1459 = m.ExcPending
	if v1459 != 0 {
		goto L11
	} else {
		goto L224
	}
L154:
	;
	v980 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971-int32(96))), 0, 8)))
	v983 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971-int32(88))), 0, 8)))
	F__ZN19binlog_chunk_reader4seekEyy(m, v37, v980, v983)
	mBase = m.M
	v985 = m.ExcPending
	if v985 != 0 {
		goto L11
	} else {
		goto L155
	}
L155:
	;
	v987 = v971 - int32(48)
	v990 = F__ZN19binlog_chunk_reader9read_dataEPhib(m, v37, v987, int32(45), int32(1))
	mBase = m.M
	v991 = m.ExcPending
	if v991 != 0 {
		goto L11
	} else {
		goto L156
	}
L156:
	;
	if v990 < int32(0) {
		v1553 = v974
		goto L146
	} else {
		goto L157
	}
L157:
	;
	v994 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 1))))
	if v994&int32(63) != int32(3) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v999 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	v1000 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))))
	v1002 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v999, v1000, int32(8631463))
	mBase = m.M
	v1003 = m.ExcPending
	if v1003 != 0 {
		goto L11
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	if v990 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	v1553 = v1002
	goto L146
L162:
	;
	v1006 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	v1007 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))))
	v1009 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v1006, v1007, int32(8579844))
	mBase = m.M
	v1010 = m.ExcPending
	if v1010 != 0 {
		goto L11
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971-int32(60))), 0, 4))) = v990
	v1022 = v987 & int32(-8)
	v1023 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 0, 8)))
	v1024 = int32(7)
	v1025 = v987 & v1024
	v1026 = int32(3)
	v1027 = v1025 << (uint(v1026) % 32)
	v1032 = base.I32_wrap_i64(int64(base.Ui64(v1023)>>(uint(base.I64_extend_i32_u(v1027))%64))) & v1024
	v1034 = v1032 + int32(1)
	v1037 = int32(base.Ui32(v1034)>>(uint(v1026)%32)) + v1034
	v1038 = v1037 + v1025
	if base.Ui32(int32(9)) <= base.Ui32(v1038) {
		goto L168
	} else {
		goto L169
	}
L165:
	;
	v1553 = v1009
	goto L146
L166:
	;
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 8, 4)))
	v1077 = v990 + v987
	if base.Ui32(v1077) < base.Ui32(v1076) {
		goto L171
	} else {
		goto L172
	}
L167:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 0, 8))) = v1072
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 8, 4))) = v987 + v1037
	goto L166
L168:
	;
	v1041 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 8, 8)))
	v1044 = int32(3)
	v1072 = v1041&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v1038<<(uint(v1044)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v1027))%64) | int64(base.Ui64(v1023)>>(uint(base.I64_extend_i32_u(v1027|v1044))%64))
	goto L167
L169:
	;
	goto L170
L170:
	;
	v1062 = int32(3)
	v1072 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v1025+v1032)<<(uint(v1062)%32)))%64))&v1023) >> (uint(base.I64_extend_i32_u(v1027|v1062)) % 64))
	goto L167
L171:
	;
	v1079 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	v1080 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))))
	v1082 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v1079, v1080, int32(8579755))
	mBase = m.M
	v1083 = m.ExcPending
	if v1083 != 0 {
		goto L11
	} else {
		goto L174
	}
L172:
	;
	goto L173
L173:
	;
	v1092 = v1076 & int32(-8)
	v1093 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 0, 8)))
	v1094 = int32(7)
	v1095 = v1076 & v1094
	v1096 = int32(3)
	v1097 = v1095 << (uint(v1096) % 32)
	v1102 = base.I32_wrap_i64(int64(base.Ui64(v1093)>>(uint(base.I64_extend_i32_u(v1097))%64))) & v1094
	v1104 = v1102 + int32(1)
	v1107 = int32(base.Ui32(v1104)>>(uint(v1096)%32)) + v1104
	v1108 = v1107 + v1095
	if base.Ui32(int32(9)) <= base.Ui32(v1108) {
		goto L177
	} else {
		goto L178
	}
L174:
	;
	v1553 = v1082
	goto L146
L175:
	;
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 8, 4)))
	if base.Ui32(v1077) < base.Ui32(v1146) {
		goto L180
	} else {
		goto L181
	}
L176:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 0, 8))) = v1142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 8, 4))) = v1076 + v1107
	goto L175
L177:
	;
	v1111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 8, 8)))
	v1114 = int32(3)
	v1142 = v1111&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v1108<<(uint(v1114)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v1097))%64) | int64(base.Ui64(v1093)>>(uint(base.I64_extend_i32_u(v1097|v1114))%64))
	goto L176
L178:
	;
	goto L179
L179:
	;
	v1132 = int32(3)
	v1142 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v1095+v1102)<<(uint(v1132)%32)))%64))&v1093) >> (uint(base.I64_extend_i32_u(v1097|v1132)) % 64))
	goto L176
L180:
	;
	v1148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	v1149 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))))
	v1151 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v1148, v1149, int32(8579755))
	mBase = m.M
	v1152 = m.ExcPending
	if v1152 != 0 {
		goto L11
	} else {
		goto L183
	}
L181:
	;
	goto L182
L182:
	;
	v1153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 0, 8)))
	v1162 = v1146 & int32(-8)
	v1163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 0, 8)))
	v1164 = int32(7)
	v1165 = v1146 & v1164
	v1166 = int32(3)
	v1167 = v1165 << (uint(v1166) % 32)
	v1172 = base.I32_wrap_i64(int64(base.Ui64(v1163)>>(uint(base.I64_extend_i32_u(v1167))%64))) & v1164
	v1174 = v1172 + int32(1)
	v1177 = int32(base.Ui32(v1174)>>(uint(v1166)%32)) + v1174
	v1178 = v1177 + v1165
	if base.Ui32(int32(9)) <= base.Ui32(v1178) {
		goto L186
	} else {
		goto L187
	}
L183:
	;
	v1553 = v1151
	goto L146
L184:
	;
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 8, 4)))
	if base.Ui32(v1077) < base.Ui32(v1216) {
		goto L189
	} else {
		goto L190
	}
L185:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 0, 8))) = v1212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 8, 4))) = v1146 + v1177
	goto L184
L186:
	;
	v1181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 8, 8)))
	v1184 = int32(3)
	v1212 = v1181&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v1178<<(uint(v1184)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v1167))%64) | int64(base.Ui64(v1163)>>(uint(base.I64_extend_i32_u(v1167|v1184))%64))
	goto L185
L187:
	;
	goto L188
L188:
	;
	v1202 = int32(3)
	v1212 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v1165+v1172)<<(uint(v1202)%32)))%64))&v1163) >> (uint(base.I64_extend_i32_u(v1167|v1202)) % 64))
	goto L185
L189:
	;
	v1218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	v1219 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))))
	v1221 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v1218, v1219, int32(8579755))
	mBase = m.M
	v1222 = m.ExcPending
	if v1222 != 0 {
		goto L11
	} else {
		goto L192
	}
L190:
	;
	goto L191
L191:
	;
	v1223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 0, 8)))
	v1232 = v1216 & int32(-8)
	v1233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1232)), 0, 8)))
	v1234 = int32(7)
	v1235 = v1216 & v1234
	v1236 = int32(3)
	v1237 = v1235 << (uint(v1236) % 32)
	v1242 = base.I32_wrap_i64(int64(base.Ui64(v1233)>>(uint(base.I64_extend_i32_u(v1237))%64))) & v1234
	v1244 = v1242 + int32(1)
	v1247 = int32(base.Ui32(v1244)>>(uint(v1236)%32)) + v1244
	v1248 = v1247 + v1235
	if base.Ui32(int32(9)) <= base.Ui32(v1248) {
		goto L195
	} else {
		goto L196
	}
L192:
	;
	v1553 = v1221
	goto L146
L193:
	;
	v1286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 8, 4)))
	if base.Ui32(v1077) < base.Ui32(v1286) {
		goto L198
	} else {
		goto L199
	}
L194:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 0, 8))) = v1282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 8, 4))) = v1216 + v1247
	goto L193
L195:
	;
	v1251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1232)), 8, 8)))
	v1254 = int32(3)
	v1282 = v1251&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v1248<<(uint(v1254)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v1237))%64) | int64(base.Ui64(v1233)>>(uint(base.I64_extend_i32_u(v1237|v1254))%64))
	goto L194
L196:
	;
	goto L197
L197:
	;
	v1272 = int32(3)
	v1282 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v1235+v1242)<<(uint(v1272)%32)))%64))&v1233) >> (uint(base.I64_extend_i32_u(v1237|v1272)) % 64))
	goto L194
L198:
	;
	v1288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	v1289 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))))
	v1291 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v1288, v1289, int32(8579755))
	mBase = m.M
	v1292 = m.ExcPending
	if v1292 != 0 {
		goto L11
	} else {
		goto L201
	}
L199:
	;
	goto L200
L200:
	;
	v1294 = v971 - int32(80)
	v1295 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294)), 0, 8))) = v1295
	v1305 = v1286 & int32(-8)
	v1306 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 0, 8)))
	v1307 = int32(7)
	v1308 = v1286 & v1307
	v1309 = int32(3)
	v1310 = v1308 << (uint(v1309) % 32)
	v1315 = base.I32_wrap_i64(int64(base.Ui64(v1306)>>(uint(base.I64_extend_i32_u(v1310))%64))) & v1307
	v1317 = v1315 + int32(1)
	v1320 = int32(base.Ui32(v1317)>>(uint(v1309)%32)) + v1317
	v1321 = v1320 + v1308
	if base.Ui32(int32(9)) <= base.Ui32(v1321) {
		goto L204
	} else {
		goto L205
	}
L201:
	;
	v1553 = v1291
	goto L146
L202:
	;
	v1359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 8, 4)))
	if base.Ui32(v1077) < base.Ui32(v1359) {
		goto L207
	} else {
		goto L208
	}
L203:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 0, 8))) = v1355
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 8, 4))) = v1286 + v1320
	goto L202
L204:
	;
	v1324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 8, 8)))
	v1327 = int32(3)
	v1355 = v1324&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v1321<<(uint(v1327)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v1310))%64) | int64(base.Ui64(v1306)>>(uint(base.I64_extend_i32_u(v1310|v1327))%64))
	goto L203
L205:
	;
	goto L206
L206:
	;
	v1345 = int32(3)
	v1355 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v1308+v1315)<<(uint(v1345)%32)))%64))&v1306) >> (uint(base.I64_extend_i32_u(v1310|v1345)) % 64))
	goto L203
L207:
	;
	v1361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	v1362 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))))
	v1364 = F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m, v1361, v1362, int32(8579755))
	mBase = m.M
	v1365 = m.ExcPending
	if v1365 != 0 {
		goto L11
	} else {
		goto L210
	}
L208:
	;
	goto L209
L209:
	;
	v1366 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971-int32(56))), 0, 4))) = v1359 - v987
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971-int32(72))), 0, 8))) = v1366
	if v1223|v1153 == int64(0) {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	v1553 = v1364
	goto L146
L211:
	;
	v1379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971-int32(3))), 0, 1))))
	if v1379 != int32(1) {
		goto L152
	} else {
		goto L214
	}
L212:
	;
	goto L213
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 0, 4))) = int32(2)
	v1423 = int32(24)
	v1427 = int32(8)
	base.Simd_p_fx333(m, v37, v973)
	v1431 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 0, 8))) = v1431
	v1435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971-int32(3))), 0, 1))))
	v1436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v1437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if base.Ui32(v1437) <= base.Ui32(v1436) {
		goto L220
	} else {
		goto L221
	}
L214:
	;
	v1382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294)), 0, 8)))
	if v1382|v1366 == int64(0) {
		goto L152
	} else {
		goto L215
	}
L215:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 0, 4))) = int32(1)
	v1388 = int32(24)
	v1392 = int32(8)
	base.Simd_p_fx333(m, v37, v973)
	v1396 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 0, 8))) = v1396
	v1398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if base.Ui32(v1399) <= base.Ui32(v1398) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v33, v942, int32(136))
	mBase = m.M
	v1403 = m.ExcPending
	if v1403 != 0 {
		goto L11
	} else {
		goto L219
	}
L217:
	;
	v1405 = v1398
	goto L218
L218:
	;
	v1406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v1409 = v1406 + v1405*int32(136)
	v1410 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1409)), 133, 1))) = uint8(v1410)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1409)), 84, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1409)), 48, 8))) = v1366
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1409)), 40, 8))) = v1382
	v1416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v1416 + v1410
	v1420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v947 = v1420
	goto L148
L219:
	;
	v1404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v1405 = v1404
	goto L218
L220:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v33, v942, int32(136))
	mBase = m.M
	v1441 = m.ExcPending
	if v1441 != 0 {
		goto L11
	} else {
		goto L223
	}
L221:
	;
	v1443 = v1436
	goto L222
L222:
	;
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v1447 = v1444 + v1443*int32(136)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1447)), 133, 1))) = uint8(v1435)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1447)), 84, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1447)), 48, 8))) = v1223
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1447)), 40, 8))) = v1153
	v1453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v1453 + int32(1)
	v1457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v947 = v1457
	goto L148
L223:
	;
	v1442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v1443 = v1442
	goto L222
L224:
	;
	goto L152
L225:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v33, v942, int32(136))
	mBase = m.M
	v1483 = m.ExcPending
	if v1483 != 0 {
		goto L11
	} else {
		goto L228
	}
L226:
	;
	v1485 = v1478
	goto L227
L227:
	;
	v1486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v1489 = v1486 + v1485*int32(136)
	v1490 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1489)), 133, 1))) = uint8(v1490)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1489)), 84, 4))) = v1490
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1489)), 48, 8))) = v1474
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1489)), 40, 8))) = v1477
	v1496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v1496 + int32(1)
	v1500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v947 = v1500
	goto L148
L228:
	;
	v1484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v1485 = v1484
	goto L227
L229:
	;
	v1509 = v1504 - v1507
	if v54 < v1509 {
		goto L232
	} else {
		goto L233
	}
L230:
	;
	v1521 = v56
	v1522 = v54
	v1523 = int32(0)
	goto L231
L231:
	;
	if v1522 <= int32(0) {
		v1536 = v1523
		goto L238
	} else {
		goto L239
	}
L232:
	;
	v1511 = v54
	goto L234
L233:
	;
	v1511 = v1509
	goto L234
L234:
	;
	if v1511 != 0 {
		goto L235
	} else {
		goto L236
	}
L235:
	;
	base.MemoryCopy(m, v56, v971+v1507-int32(48), v1511)
	goto L237
L236:
	;
	goto L237
L237:
	;
	v1516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1506)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1506)), 0, 4))) = v1516 + v1511
	v1521 = v56 + v1511
	v1522 = v54 - v1511
	v1523 = v1511
	goto L231
L238:
	;
	v1537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 34, 1))))
	if v1537 != 0 {
		v1553 = v1536
		goto L146
	} else {
		goto L243
	}
L239:
	;
	v1526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 34, 1))))
	if v1526 != int32(1) {
		v1536 = v1523
		goto L238
	} else {
		goto L240
	}
L240:
	;
	v1530 = F__ZN19binlog_chunk_reader9read_dataEPhib(m, v37, v1521, v1522, int32(0))
	mBase = m.M
	v1531 = m.ExcPending
	if v1531 != 0 {
		goto L11
	} else {
		goto L241
	}
L241:
	;
	if v1530 < int32(0) {
		v1553 = v974
		goto L146
	} else {
		goto L242
	}
L242:
	;
	v1536 = v1530 + v1523
	goto L238
L243:
	;
	v1538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v1538 - int32(1)
	v1553 = v1536
	goto L146
L244:
	;
	v1572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v1572 == int32(0) {
		goto L245
	} else {
		goto L246
	}
L245:
	;
	v1575 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 8)))
	if v1575 != int64(0) {
		goto L249
	} else {
		goto L250
	}
L246:
	;
	goto L247
L247:
	;
	if v1553 == int32(0) {
		goto L257
	} else {
		goto L258
	}
L248:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4))) = v1619
	goto L247
L249:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 8))) = v1575
	v1581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 8))) = v1581
	v1583 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1320, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 8))) = v1583
	v1585 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v1585
	v1588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if v1588 == v1585 {
		goto L252
	} else {
		goto L253
	}
L250:
	;
	goto L251
L251:
	;
	F__ZN19binlog_chunk_reader11restore_posEPNS_14saved_positionE(m, v37, v31)
	mBase = m.M
	v1614 = m.ExcPending
	if v1614 != 0 {
		goto L11
	} else {
		goto L256
	}
L252:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v33, l0+int32(144), int32(136))
	mBase = m.M
	v1595 = m.ExcPending
	if v1595 != 0 {
		goto L11
	} else {
		goto L255
	}
L253:
	;
	v1597 = v1585
	goto L254
L254:
	;
	v1598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v1601 = v1598 + v1597*int32(136)
	v1602 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601)), 133, 1))) = uint8(v1602)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601)), 84, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601)), 48, 8))) = v1583
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601)), 40, 8))) = v1581
	v1608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v1608 + v1602
	v1619 = v1602
	goto L248
L255:
	;
	v1596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v1597 = v1596
	goto L254
L256:
	;
	v1619 = int32(0)
	goto L248
L257:
	;
	v1626 = int32(0)
	if v43 == v1626 {
		v43 = v1626
		goto L2
	} else {
		goto L260
	}
L258:
	;
	goto L259
L259:
	;
	goto L3
L260:
	;
	goto L259
L261:
	;
	v1665 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v1665
	v1667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v1668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v1670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = base.I64_extend_i32_u(v1667 + v1668<<(uint(v1670)%32))
	return v1632
}
func F__ZN23ha_innodb_binlog_readerD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16873400)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1336, 4)))
	if v7 == int32(0) {
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
		if v11 == int32(0) {
		} else {
			v15 = F_malloc_usable_size(m, v7)
			mBase = m.M
			v18 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v15))
		}
	}
	F_dlfree(m, v7)
	mBase = m.M
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v20 != l0+int32(144) {
		F_my_free(m, v20)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			F__ZN19binlog_chunk_readerD2Ev(m, l0+int32(40))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16873732)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v38)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if l0 == int32(0) {
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v50 == int32(0) {
						} else {
							v54 = F_malloc_usable_size(m, l0)
							mBase = m.M
							v57 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v54))
						}
					}
					F_dlfree(m, l0)
					mBase = m.M
					return
				}
			}
		}
	} else {
		F__ZN19binlog_chunk_readerD2Ev(m, l0+int32(40))
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16873732)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v38)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if l0 == int32(0) {
				} else {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v50 == int32(0) {
					} else {
						v54 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v57 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v54))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				return
			}
		}
	}
}
