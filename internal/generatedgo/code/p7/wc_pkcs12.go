package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_PKCS12_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int64
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int64
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v606 int32
	_ = v606
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v637 int32
	_ = v637
	var v646 int32
	_ = v646
	var v651 int32
	_ = v651
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v671 int32
	_ = v671
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v692 int32
	_ = v692
	var v704 int32
	_ = v704
	var v708 int32
	_ = v708
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v722 int64
	_ = v722
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v746 int64
	_ = v746
	var v750 int32
	_ = v750
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v776 int32
	_ = v776
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v811 int32
	_ = v811
	var v819 int32
	_ = v819
	var v831 int32
	_ = v831
	var v837 int32
	_ = v837
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v860 int32
	_ = v860
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v878 int64
	_ = v878
	var v886 int32
	_ = v886
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v902 int64
	_ = v902
	var v906 int32
	_ = v906
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v944 int32
	_ = v944
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v967 int32
	_ = v967
	var v975 int32
	_ = v975
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v995 int32
	_ = v995
	var v1002 int32
	_ = v1002
	var v1007 int32
	_ = v1007
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1041 int32
	_ = v1041
	var v1047 int32
	_ = v1047
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1059 int32
	_ = v1059
	var v1063 int32
	_ = v1063
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1083 int32
	_ = v1083
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1091 int32
	_ = v1091
	var v1097 int32
	_ = v1097
	var v1115 int32
	_ = v1115
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1152 int32
	_ = v1152
	var v1155 int32
	_ = v1155
	var v1157 int32
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1178 int32
	_ = v1178
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1186 int32
	_ = v1186
	var v1192 int32
	_ = v1192
	var v1194 int32
	_ = v1194
	var v1195 int32
	_ = v1195
	var v1197 int32
	_ = v1197
	var v1204 int32
	_ = v1204
	var v1209 int32
	_ = v1209
	var v1218 int32
	_ = v1218
	var v1220 int32
	_ = v1220
	var v1267 int32
	_ = v1267
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1278 int32
	_ = v1278
	var v1281 int32
	_ = v1281
	var v1283 int32
	_ = v1283
	var v1285 int32
	_ = v1285
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1304 int32
	_ = v1304
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1312 int32
	_ = v1312
	var v1318 int32
	_ = v1318
	var v1320 int32
	_ = v1320
	var v1321 int32
	_ = v1321
	var v1323 int32
	_ = v1323
	var v1330 int32
	_ = v1330
	var v1335 int32
	_ = v1335
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1360 int32
	_ = v1360
	var v1365 int32
	_ = v1365
	var v1366 int32
	_ = v1366
	var v1368 int32
	_ = v1368
	var v1374 int32
	_ = v1374
	var v1376 int32
	_ = v1376
	var v1377 int32
	_ = v1377
	var v1379 int32
	_ = v1379
	var v1384 int32
	_ = v1384
	var v1392 int32
	_ = v1392
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1402 int32
	_ = v1402
	var v1405 int32
	_ = v1405
	var v1407 int32
	_ = v1407
	var v1409 int32
	_ = v1409
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1425 int32
	_ = v1425
	var v1426 int32
	_ = v1426
	var v1428 int32
	_ = v1428
	var v1432 int32
	_ = v1432
	var v1433 int32
	_ = v1433
	var v1436 int32
	_ = v1436
	var v1442 int32
	_ = v1442
	var v1444 int32
	_ = v1444
	var v1445 int32
	_ = v1445
	var v1447 int32
	_ = v1447
	var v1454 int32
	_ = v1454
	var v1459 int32
	_ = v1459
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1464 int32
	_ = v1464
	var v1467 int32
	_ = v1467
	var v1472 int32
	_ = v1472
	var v1475 int32
	_ = v1475
	var v1477 int32
	_ = v1477
	var v1479 int32
	_ = v1479
	var v1483 int32
	_ = v1483
	var v1484 int32
	_ = v1484
	var v1495 int32
	_ = v1495
	var v1496 int32
	_ = v1496
	var v1498 int32
	_ = v1498
	var v1502 int32
	_ = v1502
	var v1503 int32
	_ = v1503
	var v1506 int32
	_ = v1506
	var v1512 int32
	_ = v1512
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1517 int32
	_ = v1517
	var v1524 int32
	_ = v1524
	var v1529 int32
	_ = v1529
	var v1533 int32
	_ = v1533
	var v1540 int32
	_ = v1540
	var v1541 int32
	_ = v1541
	var v1543 int32
	_ = v1543
	var v1546 int32
	_ = v1546
	var v1549 int32
	_ = v1549
	var v1552 int32
	_ = v1552
	var v1562 int32
	_ = v1562
	var v1565 int32
	_ = v1565
	var v1567 int32
	_ = v1567
	var v1570 int32
	_ = v1570
	var v1574 int32
	_ = v1574
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1582 int32
	_ = v1582
	var v1595 int32
	_ = v1595
	var v1596 int32
	_ = v1596
	var v1601 int32
	_ = v1601
	var v1603 int32
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1606 int32
	_ = v1606
	var v1613 int32
	_ = v1613
	var v1616 int32
	_ = v1616
	var v1621 int32
	_ = v1621
	var v1631 int32
	_ = v1631
	var v1635 int32
	_ = v1635
	var v1641 int32
	_ = v1641
	var v1645 int32
	_ = v1645
	var v1652 int32
	_ = v1652
	var v1654 int32
	_ = v1654
	var v1662 int32
	_ = v1662
	var v1666 int32
	_ = v1666
	var v1672 int32
	_ = v1672
	var v1675 int32
	_ = v1675
	var v1678 int32
	_ = v1678
	var v1679 int32
	_ = v1679
	var v1682 int32
	_ = v1682
	var v1687 int32
	_ = v1687
	var v1700 int32
	_ = v1700
	var v1702 int32
	_ = v1702
	var v1705 int32
	_ = v1705
	var v1716 int32
	_ = v1716
	var v1718 int32
	_ = v1718
	var v1740 int32
	_ = v1740
	var v1746 int32
	_ = v1746
	var v1747 int32
	_ = v1747
	var v1749 int32
	_ = v1749
	var v1751 int32
	_ = v1751
	var v1753 int32
	_ = v1753
	var v1759 int32
	_ = v1759
	var v1760 int32
	_ = v1760
	var v1769 int32
	_ = v1769
	var v1772 int32
	_ = v1772
	var v1773 int32
	_ = v1773
	var v1779 int32
	_ = v1779
	var v1780 int32
	_ = v1780
	var v1781 int32
	_ = v1781
	var v1782 int32
	_ = v1782
	var v1783 int32
	_ = v1783
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1786 int32
	_ = v1786
	var v1790 int32
	_ = v1790
	var v1791 int32
	_ = v1791
	var v1795 int32
	_ = v1795
	var v1802 int32
	_ = v1802
	var v1807 int32
	_ = v1807
	var v1809 int32
	_ = v1809
	var v1814 int32
	_ = v1814
	var v1817 int32
	_ = v1817
	var v1818 int32
	_ = v1818
	var v1825 int32
	_ = v1825
	var v1826 int32
	_ = v1826
	var v1829 int32
	_ = v1829
	var v1832 int32
	_ = v1832
	var v1833 int32
	_ = v1833
	var v1867 int32
	_ = v1867
	v19, v19__h = 0x0, 0x0
	v21 = m.G0
	v23 = v21 - int32(112)
	m.G0 = v23
	v29 = F_wc_InitRng_ex(m, v23+int32(76), l13, int32(-2))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v23 + int32(112)
	return v1867
L2:
	;
	return int32(0)
L3:
	;
	if v29 != 0 {
		v1867 = int32(0)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v34 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L2
	} else {
		goto L6
	}
L5:
	;
	v1867 = int32(0)
	goto L1
L6:
	;
	if v34 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v40 = F_wc_FreeRng(m, v23+int32(76))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L2
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v42, v42__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v34, int32(4), v42, v42__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = l13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4))) = int32(0)
	if base.B2i32(l8 != int32(-1))&base.B2i32(base.Ui32(int32(5)) <= base.Ui32(l8-int32(1))) != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L5
L11:
	;
	v623 = l9 + int32(1)
	if base.Ui32(int32(6)) < base.Ui32(v623) {
		goto L195
	} else {
		goto L196
	}
L12:
	;
	F_wc_PKCS12_free(m, v34)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L2
	} else {
		goto L192
	}
L13:
	;
	v55 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v55
	if l10 <= v55 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v63 = int32(2048)
	goto L16
L15:
	;
	v63 = l10
	goto L16
L16:
	;
	v64 = F_wc_PKCS12_shroud_key(m, v34, v23+int32(76), v55, v23, l3, l4, l8, l0, l1, v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L2
	} else {
		goto L17
	}
L17:
	;
	if base.B2i32(v64 != int32(-202))&base.B2i32(v64 < int32(0)) != 0 {
		goto L12
	} else {
		goto L18
	}
L18:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v74 = F_wolfSSL_Malloc(m, v71+int32(29))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L2
	} else {
		goto L19
	}
L19:
	;
	if v74 == int32(0) {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	v78 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v78
	v83 = F_wc_PKCS12_shroud_key(m, v34, v23+int32(76), v78, v23, l3, l4, l8, l0, l1, v63)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L2
	} else {
		goto L23
	}
L21:
	;
	v271 = int32(0)
	if v74 == v271 {
		goto L86
	} else {
		goto L87
	}
L22:
	;
	F_wolfSSL_Free(m, v74)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L2
	} else {
		goto L82
	}
L23:
	;
	if base.B2i32(v83 != int32(-202))&base.B2i32(v83 < int32(0)) != 0 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v90 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 1))) = uint8(v90)
	v93 = v74 + v90
	v94 = int32(11)
	v96 = v74 + int32(13)
	goto L28
L25:
	;
	v154 = v93 + v153
	v156 = v154 + int32(7)
	if l8 < int32(0) {
		goto L43
	} else {
		goto L44
	}
L27:
	;
	v153 = int32(1)
	goto L25
L28:
	;
	if v96 == int32(0) {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v94)
	v153 = int32(1)
	goto L25
L42:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v171 = F_wolfSSL_Malloc(m, v170)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L2
	} else {
		goto L46
	}
L43:
	;
	v159 = int32(15988487)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15988487, 7, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 7, 4))) = v160
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15988487, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = v162
	goto L42
L44:
	;
	goto L45
L45:
	;
	v164 = int32(15988498)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15988498, 7, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 7, 4))) = v165
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15988498, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = v167
	goto L42
L46:
	;
	if v171 == int32(0) {
		goto L22
	} else {
		goto L47
	}
L47:
	;
	v177 = F_wc_PKCS12_shroud_key(m, v34, v23+int32(76), v171, v23, l3, l4, l8, l0, l1, v63)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L2
	} else {
		goto L48
	}
L48:
	;
	if v177 < int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	F_wolfSSL_Free(m, v171)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L2
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if v177 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	F_wolfSSL_Free(m, v74)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L2
	} else {
		goto L53
	}
L53:
	;
	goto L12
L54:
	;
	base.MemoryCopy(m, v154+int32(18), v171, v177)
	goto L56
L55:
	;
	goto L56
L56:
	;
	F_wolfSSL_Free(m, v171)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L2
	} else {
		goto L57
	}
L57:
	;
	v192 = v153 + int32(12) + v177
	v193 = int32(0)
	if v93 == v193 {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	if v192 != 0 {
		goto L78
	} else {
		goto L79
	}
L59:
	;
	v254 = v250 + int32(1)
	goto L58
L60:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v192) {
		v222 = int32(4)
		goto L66
	} else {
		goto L67
	}
L61:
	;
	v198 = int32(1)
	if base.Ui32(v192) < base.Ui32(int32(128)) {
		v250 = v198
		goto L59
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v201 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))) = uint8(v201)
	v203 = int32(1)
	v205 = v74 + int32(7)
	if base.Ui32(int32(127)) < base.Ui32(v192) {
		v209 = v203
		v210 = v205
		goto L60
	} else {
		goto L65
	}
L64:
	;
	v209 = v198
	v210 = v193
	goto L60
L65:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))) = uint8(v192)
	v250 = v203
	goto L59
L66:
	;
	if v93 != 0 {
		goto L72
	} else {
		goto L73
	}
L67:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v192) {
		v222 = int32(3)
		goto L66
	} else {
		goto L68
	}
L68:
	;
	if base.Ui32(v192) < base.Ui32(int32(256)) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v221 = int32(1)
	goto L71
L70:
	;
	v221 = int32(2)
	goto L71
L71:
	;
	v222 = v221
	goto L66
L72:
	;
	v224 = v222 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v224)
	v228 = v209
	v229 = v222
	goto L75
L73:
	;
	goto L74
L74:
	;
	v250 = v222 + int32(1)
	goto L59
L75:
	;
	v232 = int32(255)
	v238 = int32(base.Ui32(v192) >> (uint(v229&v232<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v210)), 0, 1))) = uint8(v238)
	v240 = int32(1)
	v241 = v228 + v240
	v243 = v229 - v240
	if v243&v232 != 0 {
		v228 = v241
		v229 = v243
		goto L75
	} else {
		goto L77
	}
L76:
	;
	v250 = v241
	goto L59
L77:
	;
	goto L76
L78:
	;
	base.MemoryCopy(m, v254+v93, v74+int32(12), v192)
	goto L80
L79:
	;
	goto L80
L80:
	;
	v259 = v254 + v192
	if int32(0) <= v259 {
		goto L21
	} else {
		goto L81
	}
L81:
	;
	goto L22
L82:
	;
	goto L12
L83:
	;
	if v259 != 0 {
		goto L103
	} else {
		goto L104
	}
L84:
	;
	v332 = v328 + int32(1)
	goto L83
L85:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v259) {
		v300 = int32(4)
		goto L91
	} else {
		goto L92
	}
L86:
	;
	v276 = int32(1)
	if base.Ui32(v259) < base.Ui32(int32(128)) {
		v328 = v276
		goto L84
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v279 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v279)
	v281 = int32(1)
	v283 = v74 + v281
	if base.Ui32(int32(127)) < base.Ui32(v259) {
		v287 = v281
		v288 = v283
		goto L85
	} else {
		goto L90
	}
L89:
	;
	v287 = v276
	v288 = v271
	goto L85
L90:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 1))) = uint8(v259)
	v328 = v281
	goto L84
L91:
	;
	if v74 != 0 {
		goto L97
	} else {
		goto L98
	}
L92:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v259) {
		v300 = int32(3)
		goto L91
	} else {
		goto L93
	}
L93:
	;
	if base.Ui32(v259) < base.Ui32(int32(256)) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v299 = int32(1)
	goto L96
L95:
	;
	v299 = int32(2)
	goto L96
L96:
	;
	v300 = v299
	goto L91
L97:
	;
	v302 = v300 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))) = uint8(v302)
	v306 = v287
	v307 = v300
	goto L100
L98:
	;
	goto L99
L99:
	;
	v328 = v300 + int32(1)
	goto L84
L100:
	;
	v310 = int32(255)
	v316 = int32(base.Ui32(v259) >> (uint(v307&v310<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v288)), 0, 1))) = uint8(v316)
	v318 = int32(1)
	v319 = v306 + v318
	v321 = v307 - v318
	if v321&v310 != 0 {
		v306 = v319
		v307 = v321
		goto L100
	} else {
		goto L102
	}
L101:
	;
	v328 = v319
	goto L84
L102:
	;
	goto L101
L103:
	;
	base.MemoryCopy(m, v332+v74, v93, v259)
	goto L105
L104:
	;
	goto L105
L105:
	;
	v335 = int32(9)
	if v23 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	v398 = v332 + v259
	v399 = int32(0)
	if v23 == v399 {
		goto L129
	} else {
		goto L130
	}
L107:
	;
	goto L106
L109:
	;
	v393 = int32(1)
	goto L107
L110:
	;
	goto L111
L111:
	;
	v344 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v344)
	v346 = int32(1)
	goto L113
L113:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v346)), 0, 1))) = uint8(v335)
	v393 = v346
	goto L107
L126:
	;
	v461 = v456 + int32(1) + v398
	if base.Ui32(v461) <= base.Ui32(int32(127)) {
		goto L149
	} else {
		goto L150
	}
L127:
	;
	goto L126
L128:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v398) {
		v428 = int32(4)
		goto L134
	} else {
		goto L135
	}
L129:
	;
	v404 = int32(1)
	if base.Ui32(v398) < base.Ui32(int32(128)) {
		v456 = v404
		goto L127
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	v407 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v407)
	v409 = int32(1)
	v411 = v23 + v409
	if base.Ui32(int32(127)) < base.Ui32(v398) {
		v415 = v409
		v416 = v411
		goto L128
	} else {
		goto L133
	}
L132:
	;
	v415 = v404
	v416 = v399
	goto L128
L133:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 1))) = uint8(v398)
	v456 = v409
	goto L127
L134:
	;
	if v23 != 0 {
		goto L140
	} else {
		goto L141
	}
L135:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v398) {
		v428 = int32(3)
		goto L134
	} else {
		goto L136
	}
L136:
	;
	if base.Ui32(v398) < base.Ui32(int32(256)) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v427 = int32(1)
	goto L139
L138:
	;
	v427 = int32(2)
	goto L139
L139:
	;
	v428 = v427
	goto L134
L140:
	;
	v430 = v428 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 1))) = uint8(v430)
	v434 = v415
	v435 = v428
	goto L143
L141:
	;
	goto L142
L142:
	;
	v456 = v428 + int32(1)
	goto L127
L143:
	;
	v438 = int32(255)
	v444 = int32(base.Ui32(v398) >> (uint(v435&v438<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434+v416)), 0, 1))) = uint8(v444)
	v446 = int32(1)
	v447 = v434 + v446
	v449 = v435 - v446
	if v449&v438 != 0 {
		v434 = v447
		v435 = v449
		goto L143
	} else {
		goto L145
	}
L144:
	;
	v456 = v447
	goto L127
L145:
	;
	goto L144
L146:
	;
	v522 = v393 + int32(1) + v518 + v461 + int32(10)
	v523 = int32(0)
	if v23 == v523 {
		goto L166
	} else {
		goto L167
	}
L147:
	;
	v518 = v482 + int32(1)
	goto L146
L148:
	;
	v518 = v510
	goto L146
L149:
	;
	if v23 == int32(0) {
		v510 = int32(1)
		goto L148
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v461) {
		v482 = int32(4)
		goto L153
	} else {
		goto L154
	}
L152:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v461)
	v518 = int32(1)
	goto L146
L153:
	;
	if v23 == int32(0) {
		goto L147
	} else {
		goto L159
	}
L154:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v461) {
		v482 = int32(3)
		goto L153
	} else {
		goto L155
	}
L155:
	;
	if base.Ui32(v461) < base.Ui32(int32(256)) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v481 = int32(1)
	goto L158
L157:
	;
	v481 = int32(2)
	goto L158
L158:
	;
	v482 = v481
	goto L153
L159:
	;
	v486 = v482 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v486)
	v491 = int32(1)
	v492 = v482
	goto L160
L160:
	;
	v494 = int32(255)
	v500 = int32(base.Ui32(v461) >> (uint(v492&v494<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v491)), 0, 1))) = uint8(v500)
	v502 = int32(1)
	v503 = v491 + v502
	v505 = v492 - v502
	if v505&v494 != 0 {
		v491 = v503
		v492 = v505
		goto L160
	} else {
		goto L162
	}
L161:
	;
	v510 = v503
	goto L148
L162:
	;
	goto L161
L163:
	;
	v585 = v580 + int32(1) + v522
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4))) = v585
	v587 = F_wolfSSL_Malloc(m, v585)
	mBase = m.M
	v588 = m.ExcPending
	if v588 != 0 {
		goto L2
	} else {
		goto L183
	}
L164:
	;
	goto L163
L165:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v522) {
		v552 = int32(4)
		goto L171
	} else {
		goto L172
	}
L166:
	;
	v528 = int32(1)
	if base.Ui32(v522) < base.Ui32(int32(128)) {
		v580 = v528
		goto L164
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v531 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v531)
	v533 = int32(1)
	v535 = v23 + v533
	if base.Ui32(int32(127)) < base.Ui32(v522) {
		v539 = v533
		v540 = v535
		goto L165
	} else {
		goto L170
	}
L169:
	;
	v539 = v528
	v540 = v523
	goto L165
L170:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 1))) = uint8(v522)
	v580 = v533
	goto L164
L171:
	;
	if v23 != 0 {
		goto L177
	} else {
		goto L178
	}
L172:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v522) {
		v552 = int32(3)
		goto L171
	} else {
		goto L173
	}
L173:
	;
	if base.Ui32(v522) < base.Ui32(int32(256)) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v551 = int32(1)
	goto L176
L175:
	;
	v551 = int32(2)
	goto L176
L176:
	;
	v552 = v551
	goto L171
L177:
	;
	v554 = v552 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 1))) = uint8(v554)
	v558 = v539
	v559 = v552
	goto L180
L178:
	;
	goto L179
L179:
	;
	v580 = v552 + int32(1)
	goto L164
L180:
	;
	v562 = int32(255)
	v568 = int32(base.Ui32(v522) >> (uint(v559&v562<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558+v540)), 0, 1))) = uint8(v568)
	v570 = int32(1)
	v571 = v558 + v570
	v573 = v559 - v570
	if v573&v562 != 0 {
		v558 = v571
		v559 = v573
		goto L180
	} else {
		goto L182
	}
L181:
	;
	v580 = v571
	goto L164
L182:
	;
	goto L181
L183:
	;
	if v587 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	F_wolfSSL_Free(m, v74)
	mBase = m.M
	v592 = m.ExcPending
	if v592 != 0 {
		goto L2
	} else {
		goto L187
	}
L185:
	;
	goto L186
L186:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v599 = F_wc_PKCS12_encrypt_content(m, v593, v23+int32(76), v587, v23+int32(68), v74, v398, l8, l0, l1, v63, int32(2125886499))
	mBase = m.M
	v600 = m.ExcPending
	if v600 != 0 {
		goto L2
	} else {
		goto L188
	}
L187:
	;
	goto L12
L188:
	;
	F_wolfSSL_Free(m, v74)
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L2
	} else {
		goto L189
	}
L189:
	;
	if int32(0) <= v599 {
		goto L11
	} else {
		goto L190
	}
L190:
	;
	F_wolfSSL_Free(m, v587)
	mBase = m.M
	v606 = m.ExcPending
	if v606 != 0 {
		goto L2
	} else {
		goto L191
	}
L191:
	;
	goto L12
L192:
	;
	v620 = F_wc_FreeRng(m, v23+int32(76))
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L2
	} else {
		goto L193
	}
L193:
	;
	goto L5
L194:
	;
	v1144 = v1088 + v599
	v1146 = v23 + int32(102)
	v1147 = int32(0)
	if v1146 == v1147 {
		goto L296
	} else {
		goto L297
	}
L195:
	;
	F_wolfSSL_Free(m, v587)
	mBase = m.M
	v1137 = m.ExcPending
	if v1137 != 0 {
		goto L2
	} else {
		goto L290
	}
L196:
	;
	if int32(base.Ui32(int32(125))>>(uint(v623)%32))&int32(1) == int32(0) {
		goto L195
	} else {
		goto L197
	}
L197:
	;
	v637 = l6 + int32(55)
	if l7 != 0 {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v646 = v637
	v651 = l7
	goto L201
L199:
	;
	v671 = v637
	goto L200
L200:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623<<(uint(int32(2))%32)+int32(15988540))), 0, 4)))
	v685 = v671 + int32(6)
	v686 = F_wolfSSL_Malloc(m, v685)
	mBase = m.M
	v687 = m.ExcPending
	if v687 != 0 {
		goto L2
	} else {
		goto L204
	}
L201:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 4, 4)))
	v661 = v646 + v658 + int32(55)
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 8, 4)))
	if v662 != 0 {
		v646 = v661
		v651 = v662
		goto L201
	} else {
		goto L203
	}
L202:
	;
	v671 = v661
	goto L200
L203:
	;
	goto L202
L204:
	;
	if v686 == int32(0) {
		goto L195
	} else {
		goto L205
	}
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v671
	v692 = v686 + int32(6)
	if v692 == int32(0) {
		goto L208
	} else {
		goto L209
	}
L206:
	;
	F_wolfSSL_Free(m, v1097)
	mBase = m.M
	v1115 = m.ExcPending
	if v1115 != 0 {
		goto L2
	} else {
		goto L289
	}
L207:
	;
	if v819 < int32(0) {
		v1097 = v686
		goto L206
	} else {
		goto L229
	}
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = l6 + int32(55)
	v819 = int32(-202)
	goto L207
L209:
	;
	goto L210
L210:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if base.Ui32(l6+int32(55)) <= base.Ui32(v704) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v708 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 6, 1))) = uint8(v708)
	v713 = F_SetLength(m, int32(11), v686+int32(13))
	mBase = m.M
	v714 = v692 + v713
	v717 = int32(15988518)
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15988518, 7, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714+int32(14))), 0, 4))) = v718
	v722 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15988518, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714+int32(7))), 0, 8))) = v722
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714+int32(30))), 0, 1))) = uint8(v708)
	v730 = int32(160)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714+int32(18))), 0, 1))) = uint8(v730)
	v733 = int32(31)
	v735 = F_SetLength(m, int32(10), v714+v733)
	mBase = m.M
	v736 = v713 + v735
	v737 = v692 + v736
	v740 = int32(15988529)
	v742 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 15988529, 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+int32(39))), 0, 2))) = uint16(v742)
	v746 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15988529, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+v733)), 0, 8))) = v746
	v750 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+int32(47))), 0, 1))) = uint8(v750)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+int32(41))), 0, 1))) = uint8(v730)
	v757 = v736 + int32(48)
	v759 = F_SetLength(m, l6, v692+v757)
	mBase = m.M
	v760 = v759 + v757
	if l6 != 0 {
		goto L214
	} else {
		goto L215
	}
L212:
	;
	v811 = int32(-132)
	goto L213
L213:
	;
	v819 = v811
	goto L207
L214:
	;
	base.MemoryCopy(m, v692+v760, l5, l6)
	goto L216
L215:
	;
	goto L216
L216:
	;
	v765 = l6 + v759 + int32(1)
	v769 = l6 + v760 - v765 - int32(5)
	v770 = v692 + v769
	v771 = F_SetLength(m, v765, v770)
	mBase = m.M
	if v765 != 0 {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	base.MemoryCopy(m, v771+v770, v770+int32(5), v765)
	goto L219
L218:
	;
	goto L219
L219:
	;
	v776 = v765 + v771
	v779 = v735 + v776 + int32(12)
	v782 = v776 + v769 - v779 + v692
	v784 = v782 - int32(6)
	v785 = F_SetSequence(m, v779, v784)
	mBase = m.M
	if v779 != 0 {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	base.MemoryCopy(m, v785+v784, v782, v779)
	goto L222
L221:
	;
	goto L222
L222:
	;
	v788 = v785 + v779
	v790 = v782 - int32(11)
	v791 = F_SetLength(m, v788, v790)
	mBase = m.M
	if v788 != 0 {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	base.MemoryCopy(m, v791+v790, v784, v788)
	goto L225
L224:
	;
	goto L225
L225:
	;
	v797 = v788 + v713 + v791 + int32(13)
	v798 = F_SetSequence(m, v797, v692)
	mBase = m.M
	if v797 != 0 {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	base.MemoryCopy(m, v692+v798, v686+int32(12), v797)
	goto L228
L227:
	;
	goto L228
L228:
	;
	v811 = v798 + v797
	goto L213
L229:
	;
	if l7 != 0 {
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v831 = l7
	v837 = v819 + int32(6)
	goto L233
L231:
	;
	v995 = v819
	goto L232
L232:
	;
	v1002 = int32(0)
	if v686 == v1002 {
		goto L262
	} else {
		goto L263
	}
L233:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v685 - v837
	v846 = v686 + v837
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 0, 4)))
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 4, 4)))
	if v846 == int32(0) {
		goto L236
	} else {
		goto L237
	}
L234:
	;
	v995 = v978 - int32(6)
	goto L232
L235:
	;
	if v975 < int32(0) {
		v1097 = v686
		goto L206
	} else {
		goto L257
	}
L236:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v848 + int32(55)
	v975 = int32(-202)
	goto L235
L237:
	;
	goto L238
L238:
	;
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if base.Ui32(v848+int32(55)) <= base.Ui32(v860) {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	v864 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 6, 1))) = uint8(v864)
	v867 = int32(7)
	v869 = F_SetLength(m, int32(11), v846+v867)
	mBase = m.M
	v870 = v846 + v869
	v873 = int32(15988518)
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15988518, 7, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870+int32(14))), 0, 4))) = v874
	v878 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15988518, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870+v867)), 0, 8))) = v878
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870+int32(30))), 0, 1))) = uint8(v864)
	v886 = int32(160)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870+int32(18))), 0, 1))) = uint8(v886)
	v889 = int32(31)
	v891 = F_SetLength(m, int32(10), v870+v889)
	mBase = m.M
	v892 = v869 + v891
	v893 = v846 + v892
	v896 = int32(15988529)
	v898 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 15988529, 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+int32(39))), 0, 2))) = uint16(v898)
	v902 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15988529, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+v889)), 0, 8))) = v902
	v906 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+int32(47))), 0, 1))) = uint8(v906)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+int32(41))), 0, 1))) = uint8(v886)
	v913 = v892 + int32(48)
	v915 = F_SetLength(m, v848, v846+v913)
	mBase = m.M
	v916 = v915 + v913
	if v848 != 0 {
		goto L242
	} else {
		goto L243
	}
L240:
	;
	v967 = int32(-132)
	goto L241
L241:
	;
	v975 = v967
	goto L235
L242:
	;
	base.MemoryCopy(m, v846+v916, v847, v848)
	goto L244
L243:
	;
	goto L244
L244:
	;
	v921 = v848 + v915 + int32(1)
	v925 = v848 + v916 - v921 - int32(5)
	v926 = v846 + v925
	v927 = F_SetLength(m, v921, v926)
	mBase = m.M
	if v921 != 0 {
		goto L245
	} else {
		goto L246
	}
L245:
	;
	base.MemoryCopy(m, v927+v926, v926+int32(5), v921)
	goto L247
L246:
	;
	goto L247
L247:
	;
	v932 = v921 + v927
	v935 = v891 + v932 + int32(12)
	v938 = v932 + v925 - v935 + v846
	v940 = v938 - int32(6)
	v941 = F_SetSequence(m, v935, v940)
	mBase = m.M
	if v935 != 0 {
		goto L248
	} else {
		goto L249
	}
L248:
	;
	base.MemoryCopy(m, v941+v940, v938, v935)
	goto L250
L249:
	;
	goto L250
L250:
	;
	v944 = v941 + v935
	v946 = v938 - int32(11)
	v947 = F_SetLength(m, v944, v946)
	mBase = m.M
	if v944 != 0 {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	base.MemoryCopy(m, v947+v946, v940, v944)
	goto L253
L252:
	;
	goto L253
L253:
	;
	v953 = v944 + v869 + v947 + int32(13)
	v954 = F_SetSequence(m, v953, v846)
	mBase = m.M
	if v953 != 0 {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	base.MemoryCopy(m, v846+v954, v846+int32(6), v953)
	goto L256
L255:
	;
	goto L256
L256:
	;
	v967 = v954 + v953
	goto L241
L257:
	;
	v978 = v975 + v837
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 8, 4)))
	if v979 != 0 {
		v831 = v979
		v837 = v978
		goto L233
	} else {
		goto L258
	}
L258:
	;
	goto L234
L259:
	;
	if v995 != 0 {
		goto L279
	} else {
		goto L280
	}
L260:
	;
	v1063 = v1059 + int32(1)
	goto L259
L261:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v995) {
		v1031 = int32(4)
		goto L267
	} else {
		goto L268
	}
L262:
	;
	v1007 = int32(1)
	if base.Ui32(v995) < base.Ui32(int32(128)) {
		v1059 = v1007
		goto L260
	} else {
		goto L265
	}
L263:
	;
	goto L264
L264:
	;
	v1010 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 0, 1))) = uint8(v1010)
	v1012 = int32(1)
	v1014 = v686 + v1012
	if base.Ui32(int32(127)) < base.Ui32(v995) {
		v1018 = v1012
		v1019 = v1014
		goto L261
	} else {
		goto L266
	}
L265:
	;
	v1018 = v1007
	v1019 = v1002
	goto L261
L266:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 0, 1))) = uint8(v995)
	v1059 = v1012
	goto L260
L267:
	;
	if v686 != 0 {
		goto L273
	} else {
		goto L274
	}
L268:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v995) {
		v1031 = int32(3)
		goto L267
	} else {
		goto L269
	}
L269:
	;
	if base.Ui32(v995) < base.Ui32(int32(256)) {
		goto L270
	} else {
		goto L271
	}
L270:
	;
	v1030 = int32(1)
	goto L272
L271:
	;
	v1030 = int32(2)
	goto L272
L272:
	;
	v1031 = v1030
	goto L267
L273:
	;
	v1033 = v1031 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 0, 1))) = uint8(v1033)
	v1037 = v1018
	v1038 = v1031
	goto L276
L274:
	;
	goto L275
L275:
	;
	v1059 = v1031 + int32(1)
	goto L260
L276:
	;
	v1041 = int32(255)
	v1047 = int32(base.Ui32(v995) >> (uint(v1038&v1041<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037+v1019)), 0, 1))) = uint8(v1047)
	v1049 = int32(1)
	v1050 = v1037 + v1049
	v1052 = v1038 - v1049
	if v1052&v1041 != 0 {
		v1037 = v1050
		v1038 = v1052
		goto L276
	} else {
		goto L278
	}
L277:
	;
	v1059 = v1050
	goto L260
L278:
	;
	goto L277
L279:
	;
	base.MemoryCopy(m, v686+v1063, v692, v995)
	goto L281
L280:
	;
	goto L281
L281:
	;
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v1069 = int32(0)
	v1073 = v1063 + v995
	v1074 = F_wc_PKCS12_encrypt_content(m, v1066, v23+int32(76), v1069, v23+int32(72), v1069, v1073, l9, l0, l1, v63, v683)
	mBase = m.M
	v1075 = m.ExcPending
	if v1075 != 0 {
		goto L2
	} else {
		goto L282
	}
L282:
	;
	if v1074 != int32(-202) {
		v1097 = v686
		goto L206
	} else {
		goto L283
	}
L283:
	;
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 4)))
	v1079 = F_wolfSSL_Malloc(m, v1078)
	mBase = m.M
	v1080 = m.ExcPending
	if v1080 != 0 {
		goto L2
	} else {
		goto L284
	}
L284:
	;
	if v1079 == int32(0) {
		v1097 = v686
		goto L206
	} else {
		goto L285
	}
L285:
	;
	v1083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v1088 = F_wc_PKCS12_encrypt_content(m, v1083, v23+int32(76), v1079, v23+int32(72), v686, v1073, l9, l0, l1, v63, v683)
	mBase = m.M
	v1089 = m.ExcPending
	if v1089 != 0 {
		goto L2
	} else {
		goto L286
	}
L286:
	;
	F_wolfSSL_Free(m, v686)
	mBase = m.M
	v1091 = m.ExcPending
	if v1091 != 0 {
		goto L2
	} else {
		goto L287
	}
L287:
	;
	if int32(0) <= v1088 {
		goto L194
	} else {
		goto L288
	}
L288:
	;
	v1097 = v1079
	goto L206
L289:
	;
	goto L195
L290:
	;
	F_wc_PKCS12_free(m, v34)
	mBase = m.M
	v1139 = m.ExcPending
	if v1139 != 0 {
		goto L2
	} else {
		goto L291
	}
L291:
	;
	v1142 = F_wc_FreeRng(m, v23+int32(76))
	mBase = m.M
	v1143 = m.ExcPending
	if v1143 != 0 {
		goto L2
	} else {
		goto L292
	}
L292:
	;
	goto L5
L293:
	;
	v1209 = int32(9)
	if v23 == int32(0) {
		goto L316
	} else {
		goto L317
	}
L294:
	;
	goto L293
L295:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v1144) {
		v1176 = int32(4)
		goto L301
	} else {
		goto L302
	}
L296:
	;
	v1152 = int32(1)
	if base.Ui32(v1144) < base.Ui32(int32(128)) {
		v1204 = v1152
		goto L294
	} else {
		goto L299
	}
L297:
	;
	goto L298
L298:
	;
	v1155 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 0, 1))) = uint8(v1155)
	v1157 = int32(1)
	v1159 = v23 + int32(103)
	if base.Ui32(int32(127)) < base.Ui32(v1144) {
		v1163 = v1157
		v1164 = v1159
		goto L295
	} else {
		goto L300
	}
L299:
	;
	v1163 = v1152
	v1164 = v1147
	goto L295
L300:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1159)), 0, 1))) = uint8(v1144)
	v1204 = v1157
	goto L294
L301:
	;
	if v1146 != 0 {
		goto L307
	} else {
		goto L308
	}
L302:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v1144) {
		v1176 = int32(3)
		goto L301
	} else {
		goto L303
	}
L303:
	;
	if base.Ui32(v1144) < base.Ui32(int32(256)) {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v1175 = int32(1)
	goto L306
L305:
	;
	v1175 = int32(2)
	goto L306
L306:
	;
	v1176 = v1175
	goto L301
L307:
	;
	v1178 = v1176 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1164)), 0, 1))) = uint8(v1178)
	v1182 = v1163
	v1183 = v1176
	goto L310
L308:
	;
	goto L309
L309:
	;
	v1204 = v1176 + int32(1)
	goto L294
L310:
	;
	v1186 = int32(255)
	v1192 = int32(base.Ui32(v1144) >> (uint(v1183&v1186<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182+v1164)), 0, 1))) = uint8(v1192)
	v1194 = int32(1)
	v1195 = v1182 + v1194
	v1197 = v1183 - v1194
	if v1197&v1186 != 0 {
		v1182 = v1195
		v1183 = v1197
		goto L310
	} else {
		goto L312
	}
L311:
	;
	v1204 = v1195
	goto L294
L312:
	;
	goto L311
L313:
	;
	v1272 = v1204 + int32(1) + v1144
	v1273 = int32(0)
	if v23 == v1273 {
		goto L336
	} else {
		goto L337
	}
L314:
	;
	goto L313
L316:
	;
	v1267 = int32(1)
	goto L314
L317:
	;
	goto L318
L318:
	;
	v1218 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v1218)
	v1220 = int32(1)
	goto L320
L320:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v1220)), 0, 1))) = uint8(v1209)
	v1267 = v1220
	goto L314
L333:
	;
	v1335 = v1330 + int32(1) + v1272
	if base.Ui32(v1335) <= base.Ui32(int32(127)) {
		goto L356
	} else {
		goto L357
	}
L334:
	;
	goto L333
L335:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v1272) {
		v1302 = int32(4)
		goto L341
	} else {
		goto L342
	}
L336:
	;
	v1278 = int32(1)
	if base.Ui32(v1272) < base.Ui32(int32(128)) {
		v1330 = v1278
		goto L334
	} else {
		goto L339
	}
L337:
	;
	goto L338
L338:
	;
	v1281 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v1281)
	v1283 = int32(1)
	v1285 = v23 + v1283
	if base.Ui32(int32(127)) < base.Ui32(v1272) {
		v1289 = v1283
		v1290 = v1285
		goto L335
	} else {
		goto L340
	}
L339:
	;
	v1289 = v1278
	v1290 = v1273
	goto L335
L340:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 0, 1))) = uint8(v1272)
	v1330 = v1283
	goto L334
L341:
	;
	if v23 != 0 {
		goto L347
	} else {
		goto L348
	}
L342:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v1272) {
		v1302 = int32(3)
		goto L341
	} else {
		goto L343
	}
L343:
	;
	if base.Ui32(v1272) < base.Ui32(int32(256)) {
		goto L344
	} else {
		goto L345
	}
L344:
	;
	v1301 = int32(1)
	goto L346
L345:
	;
	v1301 = int32(2)
	goto L346
L346:
	;
	v1302 = v1301
	goto L341
L347:
	;
	v1304 = v1302 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1290)), 0, 1))) = uint8(v1304)
	v1308 = v1289
	v1309 = v1302
	goto L350
L348:
	;
	goto L349
L349:
	;
	v1330 = v1302 + int32(1)
	goto L334
L350:
	;
	v1312 = int32(255)
	v1318 = int32(base.Ui32(v1272) >> (uint(v1309&v1312<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308+v1290)), 0, 1))) = uint8(v1318)
	v1320 = int32(1)
	v1321 = v1308 + v1320
	v1323 = v1309 - v1320
	if v1323&v1312 != 0 {
		v1308 = v1321
		v1309 = v1323
		goto L350
	} else {
		goto L352
	}
L351:
	;
	v1330 = v1321
	goto L334
L352:
	;
	goto L351
L353:
	;
	v1396 = v1267 + int32(1) + v1392 + v1335 + int32(10)
	v1397 = int32(0)
	if v23 == v1397 {
		goto L373
	} else {
		goto L374
	}
L354:
	;
	v1392 = v1356 + int32(1)
	goto L353
L355:
	;
	v1392 = v1384
	goto L353
L356:
	;
	if v23 == int32(0) {
		v1384 = int32(1)
		goto L355
	} else {
		goto L359
	}
L357:
	;
	goto L358
L358:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v1335) {
		v1356 = int32(4)
		goto L360
	} else {
		goto L361
	}
L359:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v1335)
	v1392 = int32(1)
	goto L353
L360:
	;
	if v23 == int32(0) {
		goto L354
	} else {
		goto L366
	}
L361:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v1335) {
		v1356 = int32(3)
		goto L360
	} else {
		goto L362
	}
L362:
	;
	if base.Ui32(v1335) < base.Ui32(int32(256)) {
		goto L363
	} else {
		goto L364
	}
L363:
	;
	v1355 = int32(1)
	goto L365
L364:
	;
	v1355 = int32(2)
	goto L365
L365:
	;
	v1356 = v1355
	goto L360
L366:
	;
	v1360 = v1356 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v1360)
	v1365 = int32(1)
	v1366 = v1356
	goto L367
L367:
	;
	v1368 = int32(255)
	v1374 = int32(base.Ui32(v1335) >> (uint(v1366&v1368<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v1365)), 0, 1))) = uint8(v1374)
	v1376 = int32(1)
	v1377 = v1365 + v1376
	v1379 = v1366 - v1376
	if v1379&v1368 != 0 {
		v1365 = v1377
		v1366 = v1379
		goto L367
	} else {
		goto L369
	}
L368:
	;
	v1384 = v1377
	goto L355
L369:
	;
	goto L368
L370:
	;
	v1459 = v1454 + int32(1) + v1396
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 96, 4))) = v1459
	v1461 = F_wolfSSL_Malloc(m, v1459)
	mBase = m.M
	v1462 = m.ExcPending
	if v1462 != 0 {
		goto L2
	} else {
		goto L394
	}
L371:
	;
	goto L370
L372:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v1396) {
		v1426 = int32(4)
		goto L378
	} else {
		goto L379
	}
L373:
	;
	v1402 = int32(1)
	if base.Ui32(v1396) < base.Ui32(int32(128)) {
		v1454 = v1402
		goto L371
	} else {
		goto L376
	}
L374:
	;
	goto L375
L375:
	;
	v1405 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v1405)
	v1407 = int32(1)
	v1409 = v23 + v1407
	if base.Ui32(int32(127)) < base.Ui32(v1396) {
		v1413 = v1407
		v1414 = v1409
		goto L372
	} else {
		goto L377
	}
L376:
	;
	v1413 = v1402
	v1414 = v1397
	goto L372
L377:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1409)), 0, 1))) = uint8(v1396)
	v1454 = v1407
	goto L371
L378:
	;
	if v23 != 0 {
		goto L384
	} else {
		goto L385
	}
L379:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v1396) {
		v1426 = int32(3)
		goto L378
	} else {
		goto L380
	}
L380:
	;
	if base.Ui32(v1396) < base.Ui32(int32(256)) {
		goto L381
	} else {
		goto L382
	}
L381:
	;
	v1425 = int32(1)
	goto L383
L382:
	;
	v1425 = int32(2)
	goto L383
L383:
	;
	v1426 = v1425
	goto L378
L384:
	;
	v1428 = v1426 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1414)), 0, 1))) = uint8(v1428)
	v1432 = v1413
	v1433 = v1426
	goto L387
L385:
	;
	goto L386
L386:
	;
	v1454 = v1426 + int32(1)
	goto L371
L387:
	;
	v1436 = int32(255)
	v1442 = int32(base.Ui32(v1396) >> (uint(v1433&v1436<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432+v1414)), 0, 1))) = uint8(v1442)
	v1444 = int32(1)
	v1445 = v1432 + v1444
	v1447 = v1433 - v1444
	if v1447&v1436 != 0 {
		v1432 = v1445
		v1433 = v1447
		goto L387
	} else {
		goto L389
	}
L388:
	;
	v1454 = v1445
	goto L371
L389:
	;
	goto L388
L390:
	;
	F_wc_PKCS12_free(m, v34)
	mBase = m.M
	v1829 = m.ExcPending
	if v1829 != 0 {
		goto L2
	} else {
		goto L489
	}
L391:
	;
	v1825 = F_wc_FreeRng(m, v23+int32(76))
	mBase = m.M
	v1826 = m.ExcPending
	if v1826 != 0 {
		goto L2
	} else {
		goto L488
	}
L392:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = int32(0)
	goto L391
L393:
	;
	F_wc_PKCS12_free(m, v34)
	mBase = m.M
	v1814 = m.ExcPending
	if v1814 != 0 {
		goto L2
	} else {
		goto L486
	}
L394:
	;
	if v1461 != 0 {
		goto L395
	} else {
		goto L396
	}
L395:
	;
	v1463 = F_wolfSSL_Malloc(m, v1272)
	mBase = m.M
	v1464 = m.ExcPending
	if v1464 != 0 {
		goto L2
	} else {
		goto L399
	}
L396:
	;
	goto L397
L397:
	;
	F_wolfSSL_Free(m, v587)
	mBase = m.M
	v1807 = m.ExcPending
	if v1807 != 0 {
		goto L2
	} else {
		goto L484
	}
L398:
	;
	F_wolfSSL_Free(m, v1461)
	mBase = m.M
	v1802 = m.ExcPending
	if v1802 != 0 {
		goto L2
	} else {
		goto L483
	}
L399:
	;
	if v1463 == int32(0) {
		goto L398
	} else {
		goto L400
	}
L400:
	;
	v1467 = int32(0)
	if v1463 == v1467 {
		goto L404
	} else {
		goto L405
	}
L401:
	;
	v1529 = v1524 + int32(1) + v1463
	if v1088 != 0 {
		goto L421
	} else {
		goto L422
	}
L402:
	;
	goto L401
L403:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v1144) {
		v1496 = int32(4)
		goto L409
	} else {
		goto L410
	}
L404:
	;
	v1472 = int32(1)
	if base.Ui32(v1144) < base.Ui32(int32(128)) {
		v1524 = v1472
		goto L402
	} else {
		goto L407
	}
L405:
	;
	goto L406
L406:
	;
	v1475 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1463)), 0, 1))) = uint8(v1475)
	v1477 = int32(1)
	v1479 = v1463 + v1477
	if base.Ui32(int32(127)) < base.Ui32(v1144) {
		v1483 = v1477
		v1484 = v1479
		goto L403
	} else {
		goto L408
	}
L407:
	;
	v1483 = v1472
	v1484 = v1467
	goto L403
L408:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 0, 1))) = uint8(v1144)
	v1524 = v1477
	goto L402
L409:
	;
	if v1463 != 0 {
		goto L415
	} else {
		goto L416
	}
L410:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v1144) {
		v1496 = int32(3)
		goto L409
	} else {
		goto L411
	}
L411:
	;
	if base.Ui32(v1144) < base.Ui32(int32(256)) {
		goto L412
	} else {
		goto L413
	}
L412:
	;
	v1495 = int32(1)
	goto L414
L413:
	;
	v1495 = int32(2)
	goto L414
L414:
	;
	v1496 = v1495
	goto L409
L415:
	;
	v1498 = v1496 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1484)), 0, 1))) = uint8(v1498)
	v1502 = v1483
	v1503 = v1496
	goto L418
L416:
	;
	goto L417
L417:
	;
	v1524 = v1496 + int32(1)
	goto L402
L418:
	;
	v1506 = int32(255)
	v1512 = int32(base.Ui32(v1144) >> (uint(v1503&v1506<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1502+v1484)), 0, 1))) = uint8(v1512)
	v1514 = int32(1)
	v1515 = v1502 + v1514
	v1517 = v1503 - v1514
	if v1517&v1506 != 0 {
		v1502 = v1515
		v1503 = v1517
		goto L418
	} else {
		goto L420
	}
L419:
	;
	v1524 = v1515
	goto L402
L420:
	;
	goto L419
L421:
	;
	base.MemoryCopy(m, v1529, v1079, v1088)
	goto L423
L422:
	;
	goto L423
L423:
	;
	if v599 != 0 {
		goto L424
	} else {
		goto L425
	}
L424:
	;
	base.MemoryCopy(m, v1529+v1088, v587, v599)
	goto L426
L425:
	;
	goto L426
L426:
	;
	v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v1540 = F_wc_PKCS12_encrypt_content(m, v1533, v23+int32(76), v1461, v23+int32(96), v1463, v1272, int32(0), l0, l1, v63, int32(2125886499))
	mBase = m.M
	v1541 = m.ExcPending
	if v1541 != 0 {
		goto L2
	} else {
		goto L427
	}
L427:
	;
	F_wolfSSL_Free(m, v1463)
	mBase = m.M
	v1543 = m.ExcPending
	if v1543 != 0 {
		goto L2
	} else {
		goto L428
	}
L428:
	;
	if v1540 < int32(0) {
		goto L398
	} else {
		goto L429
	}
L429:
	;
	v1546 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4))) = v1546
	v1549 = v23 + int32(92)
	v1552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 96, 4)))
	v1562 = int32(-140)
	if v1461 == v1546 {
		v1740 = v1562
		goto L431
	} else {
		goto L432
	}
L430:
	;
	if v1740 < int32(0) {
		goto L398
	} else {
		goto L465
	}
L431:
	;
	goto L430
L432:
	;
	v1565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 0, 4)))
	v1567 = v1565 + int32(1)
	if base.Ui32(v1552) < base.Ui32(v1567) {
		v1740 = v1562
		goto L431
	} else {
		goto L433
	}
L433:
	;
	v1570 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1461+v1565)), 0, 1))))
	if v1570 != int32(48) {
		v1740 = v1562
		goto L431
	} else {
		goto L434
	}
L434:
	;
	v1574 = v1565 + int32(2)
	if base.Ui32(v1552) < base.Ui32(v1574) {
		v1740 = v1562
		goto L431
	} else {
		goto L435
	}
L435:
	;
	v1577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1461+v1567)), 0, 1))))
	v1578 = base.I32_extend8_s(v1577)
	if int32(0) <= v1578 {
		goto L437
	} else {
		goto L438
	}
L436:
	;
	if base.Ui32(v1552) < base.Ui32(v1716+v1718) {
		v1740 = v1562
		goto L431
	} else {
		goto L464
	}
L437:
	;
	v1716 = v1577
	v1718 = v1574
	goto L436
L438:
	;
	goto L439
L439:
	;
	v1582 = v1577 & int32(127)
	if v1578 != int32(-128) {
		goto L443
	} else {
		goto L444
	}
L440:
	;
	if v1700 < int32(0) {
		v1740 = v1562
		goto L431
	} else {
		goto L462
	}
L441:
	;
	v1605 = int32(3)
	v1606 = v1577 & v1605
	if base.Ui32(v1605) <= base.Ui32(v1582-int32(1)) {
		goto L452
	} else {
		goto L453
	}
L442:
	;
	v1601 = v1565 + int32(3)
	if base.Ui32(v1552) < base.Ui32(v1601) {
		v1740 = v1562
		goto L431
	} else {
		goto L450
	}
L443:
	;
	if v1582 == int32(1) {
		goto L442
	} else {
		goto L446
	}
L444:
	;
	v1595 = v1546
	goto L445
L445:
	;
	v1596 = v1574 + v1582
	if base.Ui32(v1552) < base.Ui32(v1596) {
		v1740 = v1562
		goto L431
	} else {
		goto L448
	}
L446:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1582) {
		v1740 = v1562
		goto L431
	} else {
		goto L447
	}
L447:
	;
	v1595 = int32(1) << (uint(v1582<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L445
L448:
	;
	if v1582 != 0 {
		v1603 = v1595
		v1604 = v1596
		goto L441
	} else {
		goto L449
	}
L449:
	;
	v1700 = int32(0)
	v1702 = v1574
	v1705 = v1595
	goto L440
L450:
	;
	v1603 = int32(128)
	v1604 = v1601
	goto L441
L451:
	;
	v1700 = v1687
	v1702 = v1604
	v1705 = v1603
	goto L440
L452:
	;
	v1613 = v1577 & int32(124)
	v1616 = v1565 + v1613 + int32(2)
	v1621 = v1613
	goto L455
L453:
	;
	v1652 = int32(0)
	v1654 = v1574
	goto L454
L454:
	;
	v1662 = v1461 + v1654
	v1666 = v1652
	v1672 = v1606
	goto L459
L455:
	;
	v1631 = v1621 - int32(4)
	if v1631 != 0 {
		v1621 = v1631
		goto L455
	} else {
		goto L457
	}
L456:
	;
	v1635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1461+v1616-int32(4))), 0, 4)))
	v1641 = int32(8)
	v1645 = int32(base.Ui32((v1635^base.I32_rotr(v1635, int32(16)))&int32(-16711936))>>(uint(v1641)%32)) ^ base.I32_rotr(v1635, v1641)
	if v1606 == int32(0) {
		v1687 = v1645
		goto L451
	} else {
		goto L458
	}
L457:
	;
	goto L456
L458:
	;
	v1652 = v1645
	v1654 = v1616
	goto L454
L459:
	;
	v1675 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 0, 1))))
	v1678 = v1675 | v1666<<(uint(int32(8))%32)
	v1679 = int32(1)
	v1682 = v1672 - v1679
	if v1682 != 0 {
		v1662 = v1662 + v1679
		v1666 = v1678
		v1672 = v1682
		goto L459
	} else {
		goto L461
	}
L460:
	;
	v1687 = v1678
	goto L451
L461:
	;
	goto L460
L462:
	;
	if base.Ui32(v1700) < base.Ui32(v1705) {
		v1740 = v1562
		goto L431
	} else {
		goto L463
	}
L463:
	;
	v1716 = v1700
	v1718 = v1702
	goto L436
L464:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(108))), 0, 4))) = v1716
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 0, 4))) = v1718
	v1740 = v1716
	goto L431
L465:
	;
	v1746 = F_GetSafeContent(m, v34, v1461, v23+int32(92), v1552)
	mBase = m.M
	v1747 = m.ExcPending
	if v1747 != 0 {
		goto L2
	} else {
		goto L466
	}
L466:
	;
	F_wolfSSL_Free(m, v1461)
	mBase = m.M
	v1749 = m.ExcPending
	if v1749 != 0 {
		goto L2
	} else {
		goto L467
	}
L467:
	;
	F_wolfSSL_Free(m, v587)
	mBase = m.M
	v1751 = m.ExcPending
	if v1751 != 0 {
		goto L2
	} else {
		goto L468
	}
L468:
	;
	F_wolfSSL_Free(m, v1079)
	mBase = m.M
	v1753 = m.ExcPending
	if v1753 != 0 {
		goto L2
	} else {
		goto L469
	}
L469:
	;
	if v1746 < int32(0) {
		goto L393
	} else {
		goto L470
	}
L470:
	;
	if l11 <= int32(0) {
		goto L392
	} else {
		goto L471
	}
L471:
	;
	v1759 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v1760 = m.ExcPending
	if v1760 != 0 {
		goto L2
	} else {
		goto L472
	}
L472:
	;
	if v1759 == int32(0) {
		goto L390
	} else {
		goto L473
	}
L473:
	;
	base.Simd_p_v128_store(m, v1759, int32(0), v19, v19__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = v1759
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1759)), 20, 4))) = l11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1759)), 8, 4))) = int32(2092137211)
	v1769 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1759)), 16, 4))) = v1769
	v1772 = F_wolfSSL_Malloc(m, v1769)
	mBase = m.M
	v1773 = m.ExcPending
	if v1773 != 0 {
		goto L2
	} else {
		goto L474
	}
L474:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1759)), 4, 4))) = v1772
	if v1772 == int32(0) {
		goto L390
	} else {
		goto L475
	}
L475:
	;
	v1779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1759)), 16, 4)))
	v1780 = F_wc_RNG_GenerateBlock(m, v23+int32(76), v1772, v1779)
	mBase = m.M
	v1781 = m.ExcPending
	if v1781 != 0 {
		goto L2
	} else {
		goto L476
	}
L476:
	;
	if v1780 != 0 {
		goto L390
	} else {
		goto L477
	}
L477:
	;
	v1782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v1783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1782)), 4, 4)))
	v1784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1782)), 16, 4)))
	v1785 = F_wc_PKCS12_create_mac(m, v34, v1783, v1784, l0, l1, v23)
	mBase = m.M
	v1786 = m.ExcPending
	if v1786 != 0 {
		goto L2
	} else {
		goto L478
	}
L478:
	;
	if v1785 < int32(0) {
		goto L390
	} else {
		goto L479
	}
L479:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1759)), 12, 4))) = v1785
	v1790 = F_wolfSSL_Malloc(m, v1785)
	mBase = m.M
	v1791 = m.ExcPending
	if v1791 != 0 {
		goto L2
	} else {
		goto L480
	}
L480:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1759)), 0, 4))) = v1790
	if v1790 == int32(0) {
		goto L390
	} else {
		goto L481
	}
L481:
	;
	v1795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1759)), 12, 4)))
	if v1795 == int32(0) {
		goto L391
	} else {
		goto L482
	}
L482:
	;
	base.MemoryCopy(m, v1790, v23, v1795)
	goto L391
L483:
	;
	goto L397
L484:
	;
	F_wolfSSL_Free(m, v1079)
	mBase = m.M
	v1809 = m.ExcPending
	if v1809 != 0 {
		goto L2
	} else {
		goto L485
	}
L485:
	;
	goto L393
L486:
	;
	v1817 = F_wc_FreeRng(m, v23+int32(76))
	mBase = m.M
	v1818 = m.ExcPending
	if v1818 != 0 {
		goto L2
	} else {
		goto L487
	}
L487:
	;
	goto L5
L488:
	;
	v1867 = v34
	goto L1
L489:
	;
	v1832 = F_wc_FreeRng(m, v23+int32(76))
	mBase = m.M
	v1833 = m.ExcPending
	if v1833 != 0 {
		goto L2
	} else {
		goto L490
	}
L490:
	;
	goto L5
}
