package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v51 int32
	_ = v51
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v391 int64
	_ = v391
	var v392 int64
	_ = v392
	var v393 int64
	_ = v393
	var v394 int32
	_ = v394
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v424 int64
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v438 int64
	_ = v438
	var v442 int64
	_ = v442
	var v444 int32
	_ = v444
	var v449 int64
	_ = v449
	var v455 int32
	_ = v455
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v492 int32
	_ = v492
	var v502 int32
	_ = v502
	var v508 int32
	_ = v508
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v526 int32
	_ = v526
	var v536 int32
	_ = v536
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v573 int64
	_ = v573
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v623 int32
	_ = v623
	var v633 int32
	_ = v633
	var v639 int32
	_ = v639
	var v647 int32
	_ = v647
	var v652 int32
	_ = v652
	var v657 int32
	_ = v657
	var v667 int32
	_ = v667
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v711 int32
	_ = v711
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v726 int32
	_ = v726
	var v736 int32
	_ = v736
	var v742 int32
	_ = v742
	var v750 int32
	_ = v750
	var v755 int32
	_ = v755
	var v760 int32
	_ = v760
	var v770 int32
	_ = v770
	var v776 int32
	_ = v776
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v787 int32
	_ = v787
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v802 int32
	_ = v802
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v825 int64
	_ = v825
	var v827 int64
	_ = v827
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v840 int32
	_ = v840
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v856 int32
	_ = v856
	var v866 int32
	_ = v866
	var v872 int32
	_ = v872
	var v880 int32
	_ = v880
	var v885 int32
	_ = v885
	var v890 int32
	_ = v890
	var v900 int32
	_ = v900
	var v906 int32
	_ = v906
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v917 int32
	_ = v917
	var v921 int32
	_ = v921
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v949 int32
	_ = v949
	var v957 int32
	_ = v957
	var v961 int32
	_ = v961
	var v965 int32
	_ = v965
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v985 int64
	_ = v985
	var v987 int32
	_ = v987
	var v989 int32
	_ = v989
	var v991 int64
	_ = v991
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1005 int32
	_ = v1005
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1018 int32
	_ = v1018
	var v1022 int64
	_ = v1022
	var v1027 int64
	_ = v1027
	var v1036 int32
	_ = v1036
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1043 int32
	_ = v1043
	var v1049 int64
	_ = v1049
	var v1068 int64
	_ = v1068
	var v1076 int32
	_ = v1076
	var v1079 int32
	_ = v1079
	var v1091 int32
	_ = v1091
	var v1095 int32
	_ = v1095
	var v1098 int32
	_ = v1098
	var v1101 int32
	_ = v1101
	var v1104 int32
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1107 int32
	_ = v1107
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1121 int32
	_ = v1121
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1137 int32
	_ = v1137
	var v1146 int32
	_ = v1146
	var v1148 int32
	_ = v1148
	var v1156 int32
	_ = v1156
	var v1160 int32
	_ = v1160
	var v1163 int64
	_ = v1163
	var v1166 int64
	_ = v1166
	var v1173 int32
	_ = v1173
	var v1175 int32
	_ = v1175
	var v1180 int32
	_ = v1180
	var v1184 int64
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1195 int64
	_ = v1195
	var v1200 int32
	_ = v1200
	var v1219 int32
	_ = v1219
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1238 int32
	_ = v1238
	var v1241 int32
	_ = v1241
	var v1252 int32
	_ = v1252
	var v1256 int32
	_ = v1256
	var v1259 int32
	_ = v1259
	var v1262 int32
	_ = v1262
	var v1265 int32
	_ = v1265
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1271 int64
	_ = v1271
	var v1287 int32
	_ = v1287
	var v1297 int32
	_ = v1297
	var v1301 int32
	_ = v1301
	var v1304 int32
	_ = v1304
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1313 int64
	_ = v1313
	var v1325 int32
	_ = v1325
	var v1328 int32
	_ = v1328
	var v1340 int32
	_ = v1340
	var v1344 int32
	_ = v1344
	var v1347 int32
	_ = v1347
	var v1350 int32
	_ = v1350
	var v1353 int32
	_ = v1353
	var v1354 int32
	_ = v1354
	var v1355 int64
	_ = v1355
	var v1358 int32
	_ = v1358
	var v1359 int64
	_ = v1359
	var v1360 int64
	_ = v1360
	var v1362 int32
	_ = v1362
	var v1371 int32
	_ = v1371
	var v1372 int32
	_ = v1372
	var v1376 int32
	_ = v1376
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1413 int32
	_ = v1413
	var v1440 int32
	_ = v1440
	var v1443, v1443__h uint64
	_, _ = v1443, v1443__h
	var v1451 int64
	_ = v1451
	var v1457 int32
	_ = v1457
	var v1472 int32
	_ = v1472
	var v1490 int32
	_ = v1490
	var v1492 int32
	_ = v1492
	var v1495 int32
	_ = v1495
	var v1497 int32
	_ = v1497
	var v1501 int64
	_ = v1501
	var v1504 int64
	_ = v1504
	var v1506 int64
	_ = v1506
	var v1507 int64
	_ = v1507
	var v1509 int64
	_ = v1509
	var v1514 int64
	_ = v1514
	var v1516 int32
	_ = v1516
	var v1533 int32
	_ = v1533
	var v1537 int32
	_ = v1537
	var v1540 int64
	_ = v1540
	var v1542 int32
	_ = v1542
	var v1547 int64
	_ = v1547
	var v1548 int32
	_ = v1548
	var v1556 int64
	_ = v1556
	var v1558 int64
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1561 int32
	_ = v1561
	var v1567 int32
	_ = v1567
	var v1569 int32
	_ = v1569
	var v1574 int32
	_ = v1574
	var v1575 int32
	_ = v1575
	var v1578 int32
	_ = v1578
	var v1584 int64
	_ = v1584
	var v1586 int64
	_ = v1586
	var v1599 int32
	_ = v1599
	var v1602 int32
	_ = v1602
	var v1611 int32
	_ = v1611
	var v1618 int32
	_ = v1618
	var v1620 int32
	_ = v1620
	var v1628 int32
	_ = v1628
	var v1631 int32
	_ = v1631
	var v1633 int32
	_ = v1633
	var v1638 int32
	_ = v1638
	var v1642 int32
	_ = v1642
	var v1643 int32
	_ = v1643
	var v1645 int32
	_ = v1645
	var v1646 int32
	_ = v1646
	var v1648 int32
	_ = v1648
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1654 int32
	_ = v1654
	var v1657 int32
	_ = v1657
	var v1662 int32
	_ = v1662
	var v1667 int32
	_ = v1667
	var v1672 int32
	_ = v1672
	var v1673 int32
	_ = v1673
	var v1675 int32
	_ = v1675
	var v1677 int32
	_ = v1677
	var v1678 int32
	_ = v1678
	var v1684 int32
	_ = v1684
	var v1692 int32
	_ = v1692
	var v1694 int32
	_ = v1694
	var v1696 int64
	_ = v1696
	var v1702 int32
	_ = v1702
	var v1707 int32
	_ = v1707
	var v1710 int32
	_ = v1710
	var v1712 int32
	_ = v1712
	var v1716 int32
	_ = v1716
	var v1729 int32
	_ = v1729
	var v1731 int32
	_ = v1731
	var v1735 int32
	_ = v1735
	var v1747 int32
	_ = v1747
	var v1751 int32
	_ = v1751
	var v1754 int32
	_ = v1754
	var v1764 int32
	_ = v1764
	var v1775 int32
	_ = v1775
	var v1777 int32
	_ = v1777
	var v1782 int32
	_ = v1782
	var v1786 int32
	_ = v1786
	var v1787 int32
	_ = v1787
	var v1789 int32
	_ = v1789
	var v1790 int32
	_ = v1790
	var v1792 int32
	_ = v1792
	var v1794 int32
	_ = v1794
	var v1795 int32
	_ = v1795
	var v1796 int32
	_ = v1796
	var v1798 int32
	_ = v1798
	var v1801 int32
	_ = v1801
	var v1806 int32
	_ = v1806
	var v1810 int32
	_ = v1810
	var v1812 int32
	_ = v1812
	var v1818 int32
	_ = v1818
	var v1824 int32
	_ = v1824
	var v1828 int32
	_ = v1828
	var v1831 int32
	_ = v1831
	var v1832 int32
	_ = v1832
	var v1834 int32
	_ = v1834
	var v1869 int32
	_ = v1869
	var v1877 int32
	_ = v1877
	var v1899 int32
	_ = v1899
	var v1911 int32
	_ = v1911
	var v1914 int32
	_ = v1914
	var v1922 int32
	_ = v1922
	var v1924 int32
	_ = v1924
	var v1925 int32
	_ = v1925
	var v1928 int32
	_ = v1928
	var v1929 int32
	_ = v1929
	var v1932 int32
	_ = v1932
	var v1934 int32
	_ = v1934
	var v1935 int32
	_ = v1935
	var v1939 int32
	_ = v1939
	var v1943 int32
	_ = v1943
	var v1947 int32
	_ = v1947
	var v1978 int32
	_ = v1978
	var v1980 int32
	_ = v1980
	var v1984 int32
	_ = v1984
	var v1988 int32
	_ = v1988
	var v1989 int32
	_ = v1989
	var v1990 int32
	_ = v1990
	var v1991 int32
	_ = v1991
	var v1995 int32
	_ = v1995
	var v2002 int32
	_ = v2002
	var v2007 int32
	_ = v2007
	var v2010 int32
	_ = v2010
	var v2014 int32
	_ = v2014
	var v2018 int32
	_ = v2018
	var v2025 int32
	_ = v2025
	v26 = m.G0
	v28 = v26 - int32(16)
	m.G0 = v28
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8))) = v32
	v35 = l0
	v36 = l1
	v51 = v28
	v58 = base.I64_extend_i32_u(l2)
	goto L1
L1:
	;
	v60 = int32(18737200)
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8))) = v62 + v58
	v65 = int32(0)
	v76 = v35
	v78 = v65
	v83 = v65
	v86 = v65
	v90 = v65
	goto L3
L2:
	;
	m.G0 = v51 + int32(16)
	return v2025
L3:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	if base.Ui32(v94) < base.Ui32(int32(2)) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L2
L5:
	;
	goto L4
L6:
	;
	v2025 = int32(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v99 = v94 & int32(112)
	if v99 == int32(96) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v102 = F__ZL11log_unknownv(m)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v108 = v51 + int32(12)
	v111 = v76 + int32(1)
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	v114 = v112 & int32(15)
	if v114 != 0 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	return int32(0)
L13:
	;
	if v102 != 0 {
		v2025 = v102
		goto L5
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	goto L24
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v114
	v137 = v111
	goto L15
L17:
	;
	goto L18
L18:
	;
	v116 = F__ZL18mlog_decode_varintPKh(m, v111)
	mBase = m.M
	v117 = int32(-1)
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	if v118 == int32(255) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v128 = v117
	goto L21
L20:
	;
	v128 = base.I32_clz((v118^v117)<<(uint(int32(24))%32)) + int32(1)
	goto L21
L21:
	;
	v130 = v128 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v116 - v130 + int32(15)
	v137 = v130 + v111
	goto L15
L22:
	;
	v2018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4)))
	v76 = v1995 + v2018
	v78 = v2002
	v83 = v2007
	v86 = v2010
	v90 = v2014
	goto L3
L23:
	;
	v1990 = F__ZL21log_page_id_corruptedv(m)
	mBase = m.M
	v1991 = m.ExcPending
	if v1991 != 0 {
		goto L12
	} else {
		goto L449
	}
L24:
	;
	if v90&base.B2i32(v94<<(uint(int32(24))%32) < int32(0)) != 0 {
		goto L30
	} else {
		goto L31
	}
L25:
	;
	v1980 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18737181, 0, 1))))
	if v1980 == int32(0) {
		goto L1
	} else {
		goto L448
	}
L26:
	;
	m.ExcPending = 0
	m.G0 = v51
	F__ZSt9terminatev(m)
	mBase = m.M
	v1978 = m.ExcPending
	if v1978 != 0 {
		goto L12
	} else {
		goto L447
	}
L27:
	;
	if v36 != 0 {
		goto L434
	} else {
		goto L435
	}
L28:
	;
	v1922 = int32(1)
	v1924 = F__ZL20log_record_corruptedv(m)
	mBase = m.M
	v1925 = m.ExcPending
	if v1925 != 0 {
		goto L26
	} else {
		goto L432
	}
L29:
	;
	v379 = int32(0)
	v381 = v374 | base.B2i32(v372 == v379)
	if v381 == v379 {
		goto L95
	} else {
		goto L96
	}
L30:
	;
	if base.Ui32(v99) < base.Ui32(int32(17)) {
		v1899 = v137
		v1911 = v83
		v1914 = v86
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v147 = int32(-1)
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	if v148 == int32(255) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4)))
	v371 = v137
	v372 = v146
	v373 = v78
	v374 = int32(0)
	v376 = v83
	v377 = v86
	goto L29
L34:
	;
	v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	v174 = v172 & int32(255)
	if int32(0) <= v172 {
		v240 = v174
		goto L45
	} else {
		goto L46
	}
L35:
	;
	v158 = v147
	goto L37
L36:
	;
	v158 = base.I32_clz((v148^v147)<<(uint(int32(24))%32)) + int32(1)
	goto L37
L37:
	;
	if base.Ui32(v158) <= base.Ui32(int32(5)) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4)))
	v163 = v158 & int32(255)
	if base.Ui32(v163) < base.Ui32(v161) {
		goto L34
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	if v94 != int32(241) {
		v1984 = v137
		v1988 = v83
		v1989 = v86
		goto L23
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	if v148 != 0 {
		v1984 = v137
		v1988 = v83
		v1989 = v86
		goto L23
	} else {
		goto L43
	}
L43:
	;
	v1995 = v137
	v2002 = int32(0)
	v2007 = v83
	v2010 = v86
	v2014 = v90
	goto L22
L44:
	;
	if v244 == int32(-1) {
		goto L60
	} else {
		goto L61
	}
L45:
	;
	v244 = v240
	goto L44
L46:
	;
	if base.Ui32(v172) <= base.Ui32(int32(-65)) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1, 1))))
	v244 = v179 | v174<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L44
L48:
	;
	goto L49
L49:
	;
	if base.Ui32(v172) <= base.Ui32(int32(-33)) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 2, 1))))
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1, 1))))
	v244 = v189 | v174<<(uint(int32(16))%32)&int32(2031616) | v195<<(uint(int32(8))%32) + int32(16512)
	goto L44
L51:
	;
	goto L52
L52:
	;
	if base.Ui32(v172) <= base.Ui32(int32(-17)) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 3, 1))))
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1, 1))))
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 2, 1))))
	v244 = v203 | (v174<<(uint(int32(24))%32)&int32(251658240) | v208<<(uint(int32(16))%32)) | v213<<(uint(int32(8))%32) + int32(2113664)
	goto L44
L54:
	;
	goto L55
L55:
	;
	if v172 != int32(-16) {
		v240 = int32(-1)
		goto L45
	} else {
		goto L56
	}
L56:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 1, 4)))
	v229 = int32(8)
	v233 = int32(base.Ui32((v223^base.I32_rotr(v223, int32(16)))&int32(-16711936))>>(uint(v229)%32)) ^ base.I32_rotr(v223, v229)
	v235 = v233 + int32(270549120)
	if base.Ui32(v235) < base.Ui32(v233) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v237 = int32(-1)
	goto L59
L58:
	;
	v237 = v235
	goto L59
L59:
	;
	v240 = v237
	goto L45
L60:
	;
	v1984 = v137
	v1988 = int32(-1)
	v1989 = v86
	goto L23
L61:
	;
	goto L62
L62:
	;
	v248 = v161 - v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))) = v248
	v250 = int32(-1)
	v251 = v137 + v163
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))))
	if v252 == int32(255) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v262 = v250
	goto L65
L64:
	;
	v262 = base.I32_clz((v252^v250)<<(uint(int32(24))%32)) + int32(1)
	goto L65
L65:
	;
	if base.Ui32(int32(5)) < base.Ui32(v262) {
		v1984 = v251
		v1988 = v244
		v1989 = v86
		goto L23
	} else {
		goto L66
	}
L66:
	;
	v266 = v262 & int32(255)
	if base.Ui32(v248) < base.Ui32(v266) {
		v1984 = v251
		v1988 = v244
		v1989 = v86
		goto L23
	} else {
		goto L67
	}
L67:
	;
	v270 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))))
	v272 = v270 & int32(255)
	if int32(0) <= v270 {
		v338 = v272
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v342 == int32(-1) {
		goto L84
	} else {
		goto L85
	}
L69:
	;
	v342 = v338
	goto L68
L70:
	;
	if base.Ui32(v270) <= base.Ui32(int32(-65)) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 1, 1))))
	v342 = v277 | v272<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L68
L72:
	;
	goto L73
L73:
	;
	if base.Ui32(v270) <= base.Ui32(int32(-33)) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 2, 1))))
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 1, 1))))
	v342 = v287 | v272<<(uint(int32(16))%32)&int32(2031616) | v293<<(uint(int32(8))%32) + int32(16512)
	goto L68
L75:
	;
	goto L76
L76:
	;
	if base.Ui32(v270) <= base.Ui32(int32(-17)) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 3, 1))))
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 1, 1))))
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 2, 1))))
	v342 = v301 | (v272<<(uint(int32(24))%32)&int32(251658240) | v306<<(uint(int32(16))%32)) | v311<<(uint(int32(8))%32) + int32(2113664)
	goto L68
L78:
	;
	goto L79
L79:
	;
	if v270 != int32(-16) {
		v338 = int32(-1)
		goto L69
	} else {
		goto L80
	}
L80:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 1, 4)))
	v327 = int32(8)
	v331 = int32(base.Ui32((v321^base.I32_rotr(v321, int32(16)))&int32(-16711936))>>(uint(v327)%32)) ^ base.I32_rotr(v321, v327)
	v333 = v331 + int32(270549120)
	if base.Ui32(v333) < base.Ui32(v331) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v335 = int32(-1)
	goto L83
L82:
	;
	v335 = v333
	goto L83
L83:
	;
	v338 = v335
	goto L69
L84:
	;
	v1984 = v251
	v1988 = v244
	v1989 = int32(-1)
	goto L23
L85:
	;
	goto L86
L86:
	;
	v346 = v248 - v266
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))) = v346
	v348 = v251 + v266
	if int32(0) <= base.I32_extend8_s(v94) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v369 = F__ZL15log_page_modifyjj(m, v244, v342)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L26
	} else {
		goto L94
	}
L88:
	;
	v355 = base.B2i32(v244&int32(-2) == int32(-16))
	if v244 != 0 {
		goto L87
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v363 = F__ZL14log_parse_file9page_id_tbhPKhj(m, base.I64_extend_i32_u(v342)|base.I64_extend_i32_u(v244)<<(uint(int64(32))%64), v36, v94, v348, v346)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L26
	} else {
		goto L92
	}
L91:
	;
	v356 = int32(0)
	v371 = v348
	v372 = v346
	v373 = v356
	v374 = v355
	v376 = v356
	v377 = v342
	goto L29
L92:
	;
	v365 = int32(0)
	if v363 != 0 {
		v2025 = v363
		goto L5
	} else {
		goto L93
	}
L93:
	;
	v1995 = v348
	v2002 = v365
	v2007 = v244
	v2010 = v342
	v2014 = v365
	goto L22
L94:
	;
	switch v369 {
	case 0:
		v371 = v348
		v372 = v346
		v373 = v369
		v374 = v355
		v376 = v244
		v377 = v342
		goto L29
	case 1:
		v1995 = v348
		v2002 = int32(0)
		v2007 = v244
		v2010 = v342
		v2014 = int32(1)
		goto L22
	default:
		v2025 = v369
		goto L5
	}
L95:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v385) < base.Ui32(v371-v76+v372) {
		v1899 = v371
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v391 = base.I64_extend_i32_u(v376) << (uint(int64(32)) % 64)
	v392 = base.I64_extend_i32_u(v377)
	v393 = v391 | v392
	v394 = int32(1)
	switch int32(base.Ui32(v99)>>(uint(int32(4))%32)) - v394 {
	case 0:
		goto L109
	case 1:
		goto L107
	case 2:
		goto L104
	case 3, 4:
		goto L105
	case 5:
		v1995 = v371
		v2002 = v373
		v2007 = v376
		v2010 = v377
		v2014 = v394
		goto L22
	case 6:
		goto L106
	default:
		v401 = v394
		goto L108
	}
L98:
	;
	goto L97
L99:
	;
	if v374 == int32(0) {
		goto L27
	} else {
		goto L211
	}
L100:
	;
	v815 = v807
	v816 = v808
	v819 = v808 + v811
	goto L99
L101:
	;
	v597 = int32(-1)
	v598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 1))))
	if v598 == int32(255) {
		goto L159
	} else {
		goto L160
	}
L102:
	;
	if v99 == int32(48) {
		v807 = v371
		v808 = v372
		v811 = v373
		goto L100
	} else {
		goto L158
	}
L103:
	;
	v466 = int32(-1)
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	if v467 == int32(255) {
		goto L129
	} else {
		goto L130
	}
L104:
	;
	if v372 == int32(0) {
		v1899 = v371
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L126
	}
L105:
	;
	if v381|base.B2i32(v373 == int32(1)) == int32(0) {
		goto L103
	} else {
		goto L125
	}
L106:
	;
	if v372 != int32(5) {
		v1995 = v371
		v2002 = v373
		v2007 = v376
		v2010 = v377
		v2014 = v394
		goto L22
	} else {
		goto L123
	}
L107:
	;
	v407 = int32(24)
	switch v372 {
	case 0:
		v1899 = v371
		v1911 = v376
		v1914 = v377
		goto L28
	case 1:
		goto L112
	default:
		v815 = v371
		v816 = v372
		v819 = v407
		goto L99
	}
L108:
	;
	if v372 != 0 {
		v1899 = v371
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L110
	}
L109:
	;
	v401 = int32(24)
	goto L108
L110:
	;
	F__ZL23store_freed_or_init_rec9page_id_tb(m, v393, base.B2i32(v99 == int32(0)))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L26
	} else {
		goto L111
	}
L111:
	;
	v815 = v371
	v816 = int32(0)
	v819 = v401
	goto L99
L112:
	;
	v408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	if v408 != int32(10) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v815 = v371
	v816 = int32(1)
	v819 = v407
	goto L99
L114:
	;
	goto L115
L115:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	if base.Ui32(v376) <= base.Ui32(v413-int32(1)) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	if v376 != 0 {
		v1899 = v371
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L121
	}
L117:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619036, 0, 4)))
	if base.Ui32(v418+v413) <= base.Ui32(v376) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	if v377 != int32(640) {
		v1899 = v371
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L119
	}
L119:
	;
	v424 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8)))
	F__ZN10recv_sys_t4trimE9page_id_ty(m, v391, v424)
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L26
	} else {
		goto L120
	}
L120:
	;
	v427 = int32(640)
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	v434 = (v376-v429)<<(uint(int32(4))%32) + int32(18737264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 8, 4))) = v427
	v438 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 8))) = v438
	v1995 = v371
	v2002 = int32(1)
	v2007 = v376
	v2010 = v427
	v2014 = v394
	goto L22
L121:
	;
	v442 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8)))
	F__ZN10recv_sys_t4trimE9page_id_ty(m, v392, v442)
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L26
	} else {
		goto L122
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739304, 0, 4))) = v377
	v449 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739296, 0, 8))) = v449
	v1995 = v371
	v2002 = int32(1)
	v2007 = int32(0)
	v2010 = v377
	v2014 = v394
	goto L22
L123:
	;
	v455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	if v455 != 0 {
		v1995 = v371
		v2002 = v373
		v2007 = v376
		v2010 = v377
		v2014 = v394
		goto L22
	} else {
		goto L124
	}
L124:
	;
	v815 = v371
	v816 = int32(5)
	v819 = v373
	goto L99
L125:
	;
	v1899 = v371
	v1911 = v376
	v1914 = v377
	goto L28
L126:
	;
	if v373 == int32(1) {
		v1899 = v371
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L127
	}
L127:
	;
	if v374 != 0 {
		goto L102
	} else {
		goto L128
	}
L128:
	;
	goto L103
L129:
	;
	v477 = v466
	goto L131
L130:
	;
	v477 = base.I32_clz((v467^v466)<<(uint(int32(24))%32)) + int32(1)
	goto L131
L131:
	;
	if base.Ui32(int32(3)) < base.Ui32(v477) {
		v1899 = v371
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L132
	}
L132:
	;
	v481 = v477 & int32(255)
	if base.Ui32(v372) <= base.Ui32(v481) {
		v1899 = v371
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L133
	}
L133:
	;
	v485 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	v487 = v485 & int32(255)
	if int32(0) <= v485 {
		v553 = v487
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v559) <= base.Ui32(v557) {
		v1899 = v371
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L150
	}
L135:
	;
	v557 = v553
	goto L134
L136:
	;
	if base.Ui32(v485) <= base.Ui32(int32(-65)) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 1, 1))))
	v557 = v492 | v487<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L134
L138:
	;
	goto L139
L139:
	;
	if base.Ui32(v485) <= base.Ui32(int32(-33)) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 2, 1))))
	v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 1, 1))))
	v557 = v502 | v487<<(uint(int32(16))%32)&int32(2031616) | v508<<(uint(int32(8))%32) + int32(16512)
	goto L134
L141:
	;
	goto L142
L142:
	;
	if base.Ui32(v485) <= base.Ui32(int32(-17)) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 3, 1))))
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 1, 1))))
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 2, 1))))
	v557 = v516 | (v487<<(uint(int32(24))%32)&int32(251658240) | v521<<(uint(int32(16))%32)) | v526<<(uint(int32(8))%32) + int32(2113664)
	goto L134
L144:
	;
	goto L145
L145:
	;
	if v485 != int32(-16) {
		v553 = int32(-1)
		goto L135
	} else {
		goto L146
	}
L146:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 1, 4)))
	v542 = int32(8)
	v546 = int32(base.Ui32((v536^base.I32_rotr(v536, int32(16)))&int32(-16711936))>>(uint(v542)%32)) ^ base.I32_rotr(v536, v542)
	v548 = v546 + int32(270549120)
	if base.Ui32(v548) < base.Ui32(v546) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v550 = int32(-1)
	goto L149
L148:
	;
	v550 = v548
	goto L149
L149:
	;
	v553 = v550
	goto L135
L150:
	;
	v561 = v373 + v557
	if base.Ui32(v561) < base.Ui32(int32(8)) {
		v1899 = v371
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L151
	}
L151:
	;
	if base.Ui32(v559) <= base.Ui32(v561) {
		v1899 = v371
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L152
	}
L152:
	;
	v565 = v372 - v481
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))) = v565
	v567 = v371 + v481
	if v99 != int32(48) {
		v591 = v567
		v592 = v565
		v594 = v561
		goto L101
	} else {
		goto L153
	}
L153:
	;
	v570 = v565 + v561
	if base.Ui32(v559) < base.Ui32(v570) {
		v1899 = v567
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L154
	}
L154:
	;
	if v377 != 0 {
		v807 = v567
		v808 = v565
		v811 = v561
		goto L100
	} else {
		goto L155
	}
L155:
	;
	v573 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737224, 0, 8)))
	if v573 == int64(0) {
		v807 = v567
		v808 = v565
		v811 = v561
		goto L100
	} else {
		goto L156
	}
L156:
	;
	F__ZN10recv_sys_t11parse_page0E9page_id_tPKhbb(m, v393, v567-v561, base.B2i32(base.Ui32(v561) < base.Ui32(int32(47)))&base.B2i32(base.Ui32(int32(49)) < base.Ui32(v570)), base.B2i32(base.Ui32(v561) < base.Ui32(int32(55)))&base.B2i32(base.Ui32(int32(57)) < base.Ui32(v570)))
	mBase = m.M
	v588 = m.ExcPending
	if v588 != 0 {
		goto L26
	} else {
		goto L157
	}
L157:
	;
	v807 = v567
	v808 = v565
	v811 = v561
	goto L100
L158:
	;
	v591 = v371
	v592 = v372
	v594 = v373
	goto L101
L159:
	;
	v608 = v597
	goto L161
L160:
	;
	v608 = base.I32_clz((v598^v597)<<(uint(int32(24))%32)) + int32(1)
	goto L161
L161:
	;
	if base.Ui32(int32(3)) < base.Ui32(v608) {
		v1899 = v591
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L162
	}
L162:
	;
	v612 = v608 & int32(255)
	if base.Ui32(v592) < base.Ui32(v612) {
		v1899 = v591
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L163
	}
L163:
	;
	v616 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 1))))
	v618 = v616 & int32(255)
	if int32(0) <= v616 {
		v684 = v618
		goto L165
	} else {
		goto L166
	}
L164:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v374|base.B2i32(base.Ui32(v691) < base.Ui32(v688+v594)) != 0 {
		v1899 = v591
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L180
	}
L165:
	;
	v688 = v684
	goto L164
L166:
	;
	if base.Ui32(v616) <= base.Ui32(int32(-65)) {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v623 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 1, 1))))
	v688 = v623 | v618<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L164
L168:
	;
	goto L169
L169:
	;
	if base.Ui32(v616) <= base.Ui32(int32(-33)) {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v633 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 2, 1))))
	v639 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 1, 1))))
	v688 = v633 | v618<<(uint(int32(16))%32)&int32(2031616) | v639<<(uint(int32(8))%32) + int32(16512)
	goto L164
L171:
	;
	goto L172
L172:
	;
	if base.Ui32(v616) <= base.Ui32(int32(-17)) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v647 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 3, 1))))
	v652 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 1, 1))))
	v657 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 2, 1))))
	v688 = v647 | (v618<<(uint(int32(24))%32)&int32(251658240) | v652<<(uint(int32(16))%32)) | v657<<(uint(int32(8))%32) + int32(2113664)
	goto L164
L174:
	;
	goto L175
L175:
	;
	if v616 != int32(-16) {
		v684 = int32(-1)
		goto L165
	} else {
		goto L176
	}
L176:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 1, 4)))
	v673 = int32(8)
	v677 = int32(base.Ui32((v667^base.I32_rotr(v667, int32(16)))&int32(-16711936))>>(uint(v673)%32)) ^ base.I32_rotr(v667, v673)
	v679 = v677 + int32(270549120)
	if base.Ui32(v679) < base.Ui32(v677) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v681 = int32(-1)
	goto L179
L178:
	;
	v681 = v679
	goto L179
L179:
	;
	v684 = v681
	goto L165
L180:
	;
	v694 = v592 - v612
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))) = v694
	v696 = v591 + v612
	if v99 == int32(64) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	if base.Ui32(v694) <= base.Ui32(v688) {
		v807 = v696
		v808 = v694
		v811 = v594
		goto L100
	} else {
		goto L184
	}
L182:
	;
	goto L183
L183:
	;
	v700 = int32(-1)
	v701 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 1))))
	if v701 == int32(255) {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	v1899 = v696
	v1911 = v376
	v1914 = v377
	goto L28
L185:
	;
	v711 = v700
	goto L187
L186:
	;
	v711 = base.I32_clz((v701^v700)<<(uint(int32(24))%32)) + int32(1)
	goto L187
L187:
	;
	if base.Ui32(int32(3)) < base.Ui32(v711) {
		v1899 = v696
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L188
	}
L188:
	;
	if v694 != v711&int32(255) {
		v1899 = v696
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L189
	}
L189:
	;
	v719 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 1))))
	v721 = v719 & int32(255)
	if int32(0) <= v719 {
		v787 = v721
		goto L191
	} else {
		goto L192
	}
L190:
	;
	v792 = int32(1)
	v793 = int32(base.Ui32(v791) >> (uint(v792) % 32))
	if v791&v792 != 0 {
		goto L206
	} else {
		goto L207
	}
L191:
	;
	v791 = v787
	goto L190
L192:
	;
	if base.Ui32(v719) <= base.Ui32(int32(-65)) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v726 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 1, 1))))
	v791 = v726 | v721<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L190
L194:
	;
	goto L195
L195:
	;
	if base.Ui32(v719) <= base.Ui32(int32(-33)) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v736 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 2, 1))))
	v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 1, 1))))
	v791 = v736 | v721<<(uint(int32(16))%32)&int32(2031616) | v742<<(uint(int32(8))%32) + int32(16512)
	goto L190
L197:
	;
	goto L198
L198:
	;
	if base.Ui32(v719) <= base.Ui32(int32(-17)) {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 3, 1))))
	v755 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 1, 1))))
	v760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 2, 1))))
	v791 = v750 | (v721<<(uint(int32(24))%32)&int32(251658240) | v755<<(uint(int32(16))%32)) | v760<<(uint(int32(8))%32) + int32(2113664)
	goto L190
L200:
	;
	goto L201
L201:
	;
	if v719 != int32(-16) {
		v787 = int32(-1)
		goto L191
	} else {
		goto L202
	}
L202:
	;
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 1, 4)))
	v776 = int32(8)
	v780 = int32(base.Ui32((v770^base.I32_rotr(v770, int32(16)))&int32(-16711936))>>(uint(v776)%32)) ^ base.I32_rotr(v770, v776)
	v782 = v780 + int32(270549120)
	if base.Ui32(v782) < base.Ui32(v780) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v784 = int32(-1)
	goto L205
L204:
	;
	v784 = v782
	goto L205
L205:
	;
	v787 = v784
	goto L191
L206:
	;
	v802 = v594 + (v793 ^ int32(-1))
	goto L208
L207:
	;
	v802 = v793 + v594 + v792
	goto L208
L208:
	;
	if base.Ui32(v802) < base.Ui32(int32(8)) {
		v1899 = v696
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L209
	}
L209:
	;
	if base.Ui32(v691) < base.Ui32(v802+v688) {
		v1899 = v696
		v1911 = v376
		v1914 = v377
		goto L28
	} else {
		goto L210
	}
L210:
	;
	v807 = v696
	v808 = v694
	v811 = v594
	goto L100
L211:
	;
	v825 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8)))
	v827 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	v828 = int32(1)
	v829 = int32(-1)
	v830 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 0, 1))))
	if v830 == int32(255) {
		goto L213
	} else {
		goto L214
	}
L212:
	;
	if v1877 == int32(0) {
		v1995 = v815
		v2002 = v819
		v2007 = v376
		v2010 = v377
		v2014 = v394
		goto L22
	} else {
		goto L431
	}
L213:
	;
	v840 = v829
	goto L215
L214:
	;
	v840 = base.I32_clz((v830^v829)<<(uint(int32(24))%32)) + v828
	goto L215
L215:
	;
	if base.Ui32(int32(3)) < base.Ui32(v840) {
		v1877 = v828
		goto L212
	} else {
		goto L216
	}
L216:
	;
	v844 = v840 & int32(255)
	if base.Ui32(v816) <= base.Ui32(v844) {
		v1877 = v828
		goto L212
	} else {
		goto L217
	}
L217:
	;
	v846 = v816 - v844
	v849 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 0, 1))))
	v851 = v849 & int32(255)
	if int32(0) <= v849 {
		v917 = v851
		goto L219
	} else {
		goto L220
	}
L218:
	;
	if base.Ui32(int32(65534)) < base.Ui32(v846+v921) {
		v1877 = v828
		goto L212
	} else {
		goto L234
	}
L219:
	;
	v921 = v917
	goto L218
L220:
	;
	if base.Ui32(v849) <= base.Ui32(int32(-65)) {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	v856 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 1, 1))))
	v921 = v856 | v851<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L218
L222:
	;
	goto L223
L223:
	;
	if base.Ui32(v849) <= base.Ui32(int32(-33)) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v866 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 2, 1))))
	v872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 1, 1))))
	v921 = v866 | v851<<(uint(int32(16))%32)&int32(2031616) | v872<<(uint(int32(8))%32) + int32(16512)
	goto L218
L225:
	;
	goto L226
L226:
	;
	if base.Ui32(v849) <= base.Ui32(int32(-17)) {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v880 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 3, 1))))
	v885 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 1, 1))))
	v890 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 2, 1))))
	v921 = v880 | (v851<<(uint(int32(24))%32)&int32(251658240) | v885<<(uint(int32(16))%32)) | v890<<(uint(int32(8))%32) + int32(2113664)
	goto L218
L228:
	;
	goto L229
L229:
	;
	if v849 != int32(-16) {
		v917 = int32(-1)
		goto L219
	} else {
		goto L230
	}
L230:
	;
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 1, 4)))
	v906 = int32(8)
	v910 = int32(base.Ui32((v900^base.I32_rotr(v900, int32(16)))&int32(-16711936))>>(uint(v906)%32)) ^ base.I32_rotr(v900, v906)
	v912 = v910 + int32(270549120)
	if base.Ui32(v912) < base.Ui32(v910) {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	v914 = int32(-1)
	goto L233
L232:
	;
	v914 = v912
	goto L233
L233:
	;
	v917 = v914
	goto L219
L234:
	;
	v926 = v376 & int32(1)
	v928 = v921 & int32(65535)
	v929 = v815 + v844
	v930 = int32(0)
	v932 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616551, 0, 1))))
	if v932 == v930 {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	v1877 = v1869
	goto L212
L236:
	;
	v935 = m.G0
	v937 = v935 - int32(4128)
	m.G0 = v937
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4))) = int32(-1)
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	v945 = F___wrap_malloc(m, v944)
	mBase = m.M
	v946 = m.ExcPending
	if v946 != 0 {
		goto L26
	} else {
		goto L239
	}
L237:
	;
	goto L238
L238:
	;
	v1490 = m.G0
	v1492 = v1490 - int32(160)
	m.G0 = v1492
	v1495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616552, 0, 1))))
	if v1495 != 0 {
		v1834 = v930
		goto L329
	} else {
		goto L330
	}
L239:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4))) = v945
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	goto L242
L240:
	;
	m.G0 = v937 + int32(4128)
	v1869 = v1472
	goto L235
L241:
	;
	v1440 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612528, 0, 4))) = v1440
	v1443, v1443__h = 0x0, 0x0
	base.Simd_p_v128_store(m, int32(27612512), v1440, v1443, v1443__h)
	base.Simd_p_v128_store(m, int32(27612496), v1440, v1443, v1443__h)
	v1451 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 8))) = v1451
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612543, 0, 8))) = v1451
	v1457 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616556, 0, 1))) = uint8(v1457)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616552, 0, 4))) = int32(256)
	v1472 = v980
	goto L240
L242:
	;
	if v945 == int32(0) {
		goto L245
	} else {
		goto L246
	}
L243:
	;
	goto L241
L244:
	;
	m.ExcPending = 0
	m.G0 = v937
	F__ZSt9terminatev(m)
	mBase = m.M
	v1413 = m.ExcPending
	if v1413 != 0 {
		goto L26
	} else {
		goto L328
	}
L245:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 0, 4))) = v949
	F_my_error(m, int32(1037), int32(16), v937)
	mBase = m.M
	v957 = m.ExcPending
	if v957 != 0 {
		goto L244
	} else {
		goto L248
	}
L246:
	;
	goto L247
L247:
	;
	if v949 != 0 {
		goto L249
	} else {
		goto L250
	}
L248:
	;
	v1472 = int32(1)
	goto L240
L249:
	;
	base.MemoryFill(m, v945, int32(0), v949)
	goto L251
L250:
	;
	goto L251
L251:
	;
	v961 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616551, 0, 1))) = uint8(v961)
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395620, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612492, 0, 4))) = v965
	if v965 != 0 {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	v973 = int32(1)
	v976 = F__ZL16scan_for_binlogsPKcP13found_binlogsb(m, v972, int32(27612448), v973)
	mBase = m.M
	v977 = m.ExcPending
	if v977 != 0 {
		goto L244
	} else {
		goto L257
	}
L253:
	;
	v967 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 0, 1))))
	if v967 != 0 {
		v972 = v965
		goto L252
	} else {
		goto L256
	}
L254:
	;
	goto L255
L255:
	;
	v968 = int32(8861934)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612492, 0, 4))) = v968
	v972 = v968
	goto L252
L256:
	;
	goto L255
L257:
	;
	if v976 <= int32(0) {
		v1472 = v973
		goto L240
	} else {
		goto L258
	}
L258:
	;
	v980 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616554, 0, 1))) = uint8(v980)
	v985 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612456, 0, 8)))
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612484, 0, 4)))
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612492, 0, 4)))
	v991 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612448, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 88, 8))) = v991
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 80, 4))) = v989
	v1000 = F_snprintf(m, v937+int32(128), int32(4000), int32(8708570), v937+int32(80))
	mBase = m.M
	v1001 = m.ExcPending
	if v1001 != 0 {
		goto L244
	} else {
		goto L259
	}
L259:
	;
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	v1010 = F__Z17get_binlog_headerPKcPhRyRb(m, v937+int32(128), v1005, v937+int32(112), v937+int32(110))
	mBase = m.M
	v1011 = m.ExcPending
	if v1011 != 0 {
		goto L244
	} else {
		goto L260
	}
L260:
	;
	if v987 == int32(0) {
		goto L241
	} else {
		goto L261
	}
L261:
	;
	v1018 = v987
	v1022 = v991
	v1027 = v985
	v1036 = v1010
	goto L262
L262:
	;
	v1039 = int32(1)
	v1040 = base.B2i32(v1018 != v1039)
	v1043 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 110, 1))))
	if base.B2i32(v1040 == int32(0))&(v1043&v1039) != 0 {
		goto L241
	} else {
		goto L264
	}
L263:
	;
	goto L243
L264:
	;
	if v1040 == int32(0) {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v1049 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612520, 0, 8))) = v825
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612512, 0, 8))) = v1049
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612504, 0, 8))) = int64(0)
	if base.I32_wrap_i64(v1022)&int32(1) != v926 {
		goto L268
	} else {
		goto L269
	}
L266:
	;
	goto L267
L267:
	;
	v1107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612492, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 72, 8))) = v1027
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 64, 4))) = v1107
	v1116 = F_snprintf(m, v937+int32(128), int32(4000), int32(8708570), v937-int32(-64))
	mBase = m.M
	v1117 = m.ExcPending
	if v1117 != 0 {
		goto L244
	} else {
		goto L276
	}
L268:
	;
	v1068 = v1022 + base.I64_extend_i32_u(base.B2i32(v377|v928 == int32(0))&base.B2i32(base.Ui64(v1049) <= base.Ui64(v825)))
	goto L270
L269:
	;
	v1068 = v1022
	goto L270
L270:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612496, 0, 8))) = v1068
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27612548, 0, 2))) = uint16(v928)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612544, 0, 4))) = v377
	v1076 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616556, 0, 1))) = uint8(v1076)
	v1079 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27616552, 0, 2))) = uint16(v1079)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612540, 0, 4))) = v1079
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 4))) = v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612528, 0, 4))) = v846
	v1091 = base.I32_wrap_i64(v1068) & v1076
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27612550, 0, 1))) = uint8(v1091)
	if base.Ui64(v825) < base.Ui64(v1049) {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1095 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616555, 0, 1))) = uint8(v1095)
	v1472 = v980
	goto L240
L272:
	;
	goto L273
L273:
	;
	v1098 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616555, 0, 1))) = uint8(v1098)
	if v928 != 0 {
		v1472 = v980
		goto L240
	} else {
		goto L274
	}
L274:
	;
	v1101 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616556, 0, 1))) = uint8(v1101)
	v1104 = F__ZN15binlog_recovery23update_page_from_recordEtPKhm(m, v1101, v929, v846)
	mBase = m.M
	v1105 = m.ExcPending
	if v1105 != 0 {
		goto L244
	} else {
		goto L275
	}
L275:
	;
	v1472 = v1104
	goto L240
L276:
	;
	v1121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	v1126 = F__Z17get_binlog_headerPKcPhRyRb(m, v937+int32(128), v1121, v937+int32(120), v937+int32(111))
	mBase = m.M
	v1127 = m.ExcPending
	if v1127 != 0 {
		goto L244
	} else {
		goto L277
	}
L277:
	;
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if int32(0) <= v1036 {
		goto L278
	} else {
		goto L279
	}
L278:
	;
	if int32(0) <= v1126 {
		goto L282
	} else {
		goto L283
	}
L279:
	;
	if v1129 != 0 {
		goto L278
	} else {
		goto L280
	}
L280:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 48, 8))) = v1022
	F__Z15sql_print_errorPKcz(m, int32(8425834), v937+int32(48))
	mBase = m.M
	v1137 = m.ExcPending
	if v1137 != 0 {
		goto L244
	} else {
		goto L281
	}
L281:
	;
	v1472 = int32(1)
	goto L240
L282:
	;
	v1148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 111, 1))))
	if v1148 != int32(1) {
		goto L288
	} else {
		goto L289
	}
L283:
	;
	if v1129 != 0 {
		goto L282
	} else {
		goto L284
	}
L284:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 32, 8))) = v1027
	F__Z15sql_print_errorPKcz(m, int32(8425834), v937+int32(32))
	mBase = m.M
	v1146 = m.ExcPending
	if v1146 != 0 {
		goto L244
	} else {
		goto L285
	}
L285:
	;
	v1472 = int32(1)
	goto L240
L286:
	;
	v1362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612492, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 24, 8))) = v1359
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 16, 4))) = v1362
	v1371 = F_snprintf(m, v937+int32(128), int32(4000), int32(8708570), v937+int32(16))
	mBase = m.M
	v1372 = m.ExcPending
	if v1372 != 0 {
		goto L244
	} else {
		goto L325
	}
L287:
	;
	v1358 = v1018 - int32(1)
	v1359 = v1355
	v1360 = v1027
	goto L286
L288:
	;
	if v1043&int32(1) != 0 {
		goto L301
	} else {
		goto L302
	}
L289:
	;
	if v1043&int32(1) == int32(0) {
		goto L288
	} else {
		goto L290
	}
L290:
	;
	v1156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616554, 0, 1))))
	if v1156 == int32(0) {
		goto L291
	} else {
		goto L292
	}
L291:
	;
	v1160 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616554, 0, 1))) = uint8(v1160)
	v1163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612464, 0, 8)))
	if base.Ui64(v1022) <= base.Ui64(v1163) {
		v1355 = v1022
		goto L287
	} else {
		goto L294
	}
L292:
	;
	goto L293
L293:
	;
	if v1129 != 0 {
		goto L296
	} else {
		goto L297
	}
L294:
	;
	v1166 = v1022 - int64(1)
	if base.Ui64(v1027) <= base.Ui64(v1163) {
		v1355 = v1166
		goto L287
	} else {
		goto L295
	}
L295:
	;
	v1358 = v1018
	v1359 = v1166
	v1360 = v1027 - int64(1)
	goto L286
L296:
	;
	F__Z17sql_print_warningPKcz(m, int32(8410312), int32(0))
	mBase = m.M
	v1173 = m.ExcPending
	if v1173 != 0 {
		goto L244
	} else {
		goto L299
	}
L297:
	;
	goto L298
L298:
	;
	F__Z15sql_print_errorPKcz(m, int32(8642311), int32(0))
	mBase = m.M
	v1180 = m.ExcPending
	if v1180 != 0 {
		goto L244
	} else {
		goto L300
	}
L299:
	;
	v1175 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616552, 0, 1))) = uint8(v1175)
	v1472 = v980
	goto L240
L300:
	;
	v1472 = int32(1)
	goto L240
L301:
	;
	v1184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 120, 8)))
	v1185 = base.I32_wrap_i64(v1027)
	if v926 == v1185&int32(1) {
		goto L304
	} else {
		goto L305
	}
L302:
	;
	goto L303
L303:
	;
	v1267 = base.I32_wrap_i64(v1022)
	if v926 != v1267&int32(1) {
		goto L315
	} else {
		goto L316
	}
L304:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612520, 0, 8))) = v825
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612512, 0, 8))) = v1184
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612504, 0, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612496, 0, 8))) = v1027
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27612548, 0, 2))) = uint16(v928)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612544, 0, 4))) = v377
	v1238 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616556, 0, 1))) = uint8(v1238)
	v1241 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27616552, 0, 2))) = uint16(v1241)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612540, 0, 4))) = v1241
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 4))) = v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612528, 0, 4))) = v846
	v1252 = v1185 & v1238
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27612550, 0, 1))) = uint8(v1252)
	if base.Ui64(v825) < base.Ui64(v1184) {
		goto L310
	} else {
		goto L311
	}
L305:
	;
	if v928 != 0 {
		goto L304
	} else {
		goto L306
	}
L306:
	;
	if v377 != 0 {
		goto L304
	} else {
		goto L307
	}
L307:
	;
	if base.Ui64(v825) < base.Ui64(v1184) {
		goto L304
	} else {
		goto L308
	}
L308:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612520, 0, 8))) = v825
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612512, 0, 8))) = v1184
	v1195 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612504, 0, 8))) = v1195
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612496, 0, 8))) = v1022
	v1200 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27612548, 0, 2))) = uint16(v1200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612544, 0, 4))) = v1200
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27616555, 0, 2))) = uint16(v1200)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27616552, 0, 2))) = uint16(v1200)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 8))) = v1195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612528, 0, 4))) = v846
	v1219 = base.I32_wrap_i64(v1022) & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27612550, 0, 1))) = uint8(v1219)
	v1222 = F__ZN15binlog_recovery23update_page_from_recordEtPKhm(m, v1200, v929, v846)
	mBase = m.M
	v1223 = m.ExcPending
	if v1223 != 0 {
		goto L244
	} else {
		goto L309
	}
L309:
	;
	v1472 = v1222
	goto L240
L310:
	;
	v1256 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616555, 0, 1))) = uint8(v1256)
	v1472 = v980
	goto L240
L311:
	;
	goto L312
L312:
	;
	v1259 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616555, 0, 1))) = uint8(v1259)
	if v928 != 0 {
		v1472 = v980
		goto L240
	} else {
		goto L313
	}
L313:
	;
	v1262 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616556, 0, 1))) = uint8(v1262)
	v1265 = F__ZN15binlog_recovery23update_page_from_recordEtPKhm(m, v1262, v929, v846)
	mBase = m.M
	v1266 = m.ExcPending
	if v1266 != 0 {
		goto L244
	} else {
		goto L314
	}
L314:
	;
	v1472 = v1265
	goto L240
L315:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612520, 0, 8))) = v825
	v1313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 120, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612512, 0, 8))) = v1313
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612504, 0, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612496, 0, 8))) = v1027
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27612548, 0, 2))) = uint16(v928)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612544, 0, 4))) = v377
	v1325 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616556, 0, 1))) = uint8(v1325)
	v1328 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27616552, 0, 2))) = uint16(v1328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612540, 0, 4))) = v1328
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 4))) = v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612528, 0, 4))) = v846
	v1340 = base.I32_wrap_i64(v1027) & v1325
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27612550, 0, 1))) = uint8(v1340)
	if base.Ui64(v825) < base.Ui64(v1313) {
		goto L320
	} else {
		goto L321
	}
L316:
	;
	v1271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 112, 8)))
	if base.Ui64(v825) < base.Ui64(v1271) {
		goto L315
	} else {
		goto L317
	}
L317:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612520, 0, 8))) = v825
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612512, 0, 8))) = v1271
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612504, 0, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612496, 0, 8))) = v1022
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27612548, 0, 2))) = uint16(v928)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612544, 0, 4))) = v377
	v1287 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27616552, 0, 2))) = uint16(v1287)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612540, 0, 4))) = v1287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 4))) = v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612528, 0, 4))) = v846
	v1297 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27616555, 0, 2))) = uint16(v1297)
	v1301 = v1267 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27612550, 0, 1))) = uint8(v1301)
	if v928 != 0 {
		v1472 = v980
		goto L240
	} else {
		goto L318
	}
L318:
	;
	v1304 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616556, 0, 1))) = uint8(v1304)
	v1307 = F__ZN15binlog_recovery23update_page_from_recordEtPKhm(m, v1304, v929, v846)
	mBase = m.M
	v1308 = m.ExcPending
	if v1308 != 0 {
		goto L244
	} else {
		goto L319
	}
L319:
	;
	v1472 = v1307
	goto L240
L320:
	;
	v1344 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616555, 0, 1))) = uint8(v1344)
	v1472 = v980
	goto L240
L321:
	;
	goto L322
L322:
	;
	v1347 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616555, 0, 1))) = uint8(v1347)
	if v928 != 0 {
		v1472 = v980
		goto L240
	} else {
		goto L323
	}
L323:
	;
	v1350 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616556, 0, 1))) = uint8(v1350)
	v1353 = F__ZN15binlog_recovery23update_page_from_recordEtPKhm(m, v1350, v929, v846)
	mBase = m.M
	v1354 = m.ExcPending
	if v1354 != 0 {
		goto L244
	} else {
		goto L324
	}
L324:
	;
	v1472 = v1353
	goto L240
L325:
	;
	v1376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	v1381 = F__Z17get_binlog_headerPKcPhRyRb(m, v937+int32(128), v1376, v937+int32(112), v937+int32(110))
	mBase = m.M
	v1382 = m.ExcPending
	if v1382 != 0 {
		goto L244
	} else {
		goto L326
	}
L326:
	;
	if v1358 != 0 {
		v1018 = v1358
		v1022 = v1359
		v1027 = v1360
		v1036 = v1381
		goto L262
	} else {
		goto L327
	}
L327:
	;
	goto L263
L328:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L329:
	;
	m.G0 = v1492 + int32(160)
	v1869 = v1834
	goto L235
L330:
	;
	v1497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616553, 0, 1))))
	if v1497&int32(1) != 0 {
		v1834 = v930
		goto L329
	} else {
		goto L331
	}
L331:
	;
	v1501 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612520, 0, 8)))
	if v827 != v1501 {
		goto L332
	} else {
		goto L333
	}
L332:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27612550, 0, 1))) = uint8(v926)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612520, 0, 8))) = v827
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27612548, 0, 2))) = uint16(v928)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612544, 0, 4))) = v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612528, 0, 4))) = v846
	v1533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616556, 0, 1))))
	if v1533 == int32(1) {
		goto L339
	} else {
		goto L340
	}
L333:
	;
	v1504 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27612548, 0, 2))))
	v1506 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27612544, 0, 4))))
	v1507 = int64(32)
	v1509 = v1504 | v1506<<(uint(v1507)%64)
	v1514 = base.I64_extend_i32_u(v928) | base.I64_extend_i32_u(v377)<<(uint(v1507)%64)
	v1516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27612550, 0, 1))))
	if v926 == v1516 {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	if base.Ui64(v1509) < base.Ui64(v1514) {
		goto L332
	} else {
		goto L337
	}
L335:
	;
	goto L336
L336:
	;
	if base.Ui64(v1509) < base.Ui64(v1514) {
		v1834 = v930
		goto L329
	} else {
		goto L338
	}
L337:
	;
	v1834 = v930
	goto L329
L338:
	;
	goto L332
L339:
	;
	if v928 != 0 {
		v1834 = v930
		goto L329
	} else {
		goto L342
	}
L340:
	;
	goto L341
L341:
	;
	v1540 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612512, 0, 8)))
	goto L346
L342:
	;
	v1537 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616556, 0, 1))) = uint8(v1537)
	goto L341
L343:
	;
	v1834 = int32(1)
	goto L329
L344:
	;
	v1824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if base.Ui32(v1824) <= base.Ui32(v846+v928) {
		goto L427
	} else {
		goto L428
	}
L345:
	;
	v1777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612540, 0, 4)))
	if v1777 == int32(0) {
		goto L416
	} else {
		goto L417
	}
L346:
	;
	v1542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616555, 0, 1))))
	if v1542 == int32(1) {
		goto L355
	} else {
		goto L356
	}
L348:
	;
	m.ExcPending = 0
	m.G0 = v1492
	F__ZSt9terminatev(m)
	mBase = m.M
	v1775 = m.ExcPending
	if v1775 != 0 {
		goto L26
	} else {
		goto L414
	}
L349:
	;
	v1707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 4)))
	if v1707 != v377 {
		goto L399
	} else {
		goto L400
	}
L350:
	;
	v1631 = m.G0
	v1633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612540, 0, 4)))
	if v1633 == int32(0) {
		goto L378
	} else {
		goto L379
	}
L351:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 24, 8))) = v825
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 16, 8))) = v1558
	F__Z15sql_print_errorPKcz(m, int32(8427041), v1492+int32(16))
	mBase = m.M
	v1628 = m.ExcPending
	if v1628 != 0 {
		goto L348
	} else {
		goto L376
	}
L352:
	;
	v1620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if v1620 != 0 {
		goto L350
	} else {
		goto L375
	}
L353:
	;
	v1602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if v1602 == int32(0) {
		goto L370
	} else {
		goto L371
	}
L354:
	;
	v1561 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616555, 0, 1))) = uint8(v1561)
	if v926 == v1559&int32(1) {
		goto L349
	} else {
		goto L361
	}
L355:
	;
	if base.Ui64(v825) < base.Ui64(v1540) {
		v1834 = v930
		goto L329
	} else {
		goto L358
	}
L356:
	;
	goto L357
L357:
	;
	if base.Ui64(v825) < base.Ui64(v1540) {
		goto L353
	} else {
		goto L360
	}
L358:
	;
	v1547 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612496, 0, 8)))
	v1548 = base.I32_wrap_i64(v1547)
	if v926 != v1548&int32(1) {
		v1834 = v930
		goto L329
	} else {
		goto L359
	}
L359:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 4))) = v377
	v1558 = v1547
	v1559 = v1548
	goto L354
L360:
	;
	v1556 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612496, 0, 8)))
	v1558 = v1556
	v1559 = base.I32_wrap_i64(v1556)
	goto L354
L361:
	;
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612540, 0, 4)))
	if v1567 != 0 {
		goto L362
	} else {
		goto L363
	}
L362:
	;
	v1569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if base.Ui32(v1567) < base.Ui32(v1569-int32(4)) {
		goto L352
	} else {
		goto L365
	}
L363:
	;
	goto L364
L364:
	;
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	v1575 = int32(0)
	v1578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 4)))
	v1584 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612504, 0, 8)))
	v1586 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4))))
	if base.B2i32(v1574 == v1575)&base.B2i32(base.Ui64(base.I64_extend_i32_u(v1578+base.B2i32(v1567 != v1575))) < base.Ui64(int64(base.Ui64(v1584)>>(uint(v1586)%64)))) != 0 {
		goto L351
	} else {
		goto L366
	}
L365:
	;
	goto L364
L366:
	;
	if v377|v928 == int32(0) {
		goto L350
	} else {
		goto L367
	}
L367:
	;
	if v1574 != 0 {
		goto L350
	} else {
		goto L368
	}
L368:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 8, 8))) = v825
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 0, 8))) = v1558 + int64(1)
	F__Z15sql_print_errorPKcz(m, int32(8426974), v1492)
	mBase = m.M
	v1599 = m.ExcPending
	if v1599 != 0 {
		goto L348
	} else {
		goto L369
	}
L369:
	;
	v1834 = int32(1)
	goto L329
L370:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 136, 8))) = v1540
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 128, 8))) = v825
	F__Z15sql_print_errorPKcz(m, int32(8425418), v1492+int32(128))
	mBase = m.M
	v1611 = m.ExcPending
	if v1611 != 0 {
		goto L348
	} else {
		goto L373
	}
L371:
	;
	goto L372
L372:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 144, 8))) = v825
	F__Z17sql_print_warningPKcz(m, int32(8929190), v1492+int32(144))
	mBase = m.M
	v1618 = m.ExcPending
	if v1618 != 0 {
		goto L348
	} else {
		goto L374
	}
L373:
	;
	v1834 = int32(1)
	goto L329
L374:
	;
	v1834 = v930
	goto L329
L375:
	;
	goto L351
L376:
	;
	v1834 = int32(1)
	goto L329
L377:
	;
	if v1702 == int32(0) {
		goto L344
	} else {
		goto L398
	}
L378:
	;
	v1667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	if int32(0) <= v1667 {
		goto L388
	} else {
		goto L389
	}
L379:
	;
	v1638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	if v1638 < int32(0) {
		goto L380
	} else {
		goto L381
	}
L380:
	;
	v1642 = F__ZN15binlog_recovery13open_cur_fileEv(m)
	mBase = m.M
	v1643 = m.ExcPending
	if v1643 != 0 {
		goto L348
	} else {
		goto L383
	}
L381:
	;
	v1646 = v1638
	goto L382
L382:
	;
	v1648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	v1650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 4)))
	v1651 = F__Z17crc32_pwrite_pageiPhjm(m, v1646, v1648, v1650)
	mBase = m.M
	v1652 = m.ExcPending
	if v1652 != 0 {
		goto L348
	} else {
		goto L385
	}
L383:
	;
	if v1642 != 0 {
		v1702 = int32(1)
		goto L377
	} else {
		goto L384
	}
L384:
	;
	v1645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	v1646 = v1645
	goto L382
L385:
	;
	v1654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if v1651 != v1654 {
		v1702 = int32(1)
		goto L377
	} else {
		goto L386
	}
L386:
	;
	v1657 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612540, 0, 4))) = v1657
	if v1651 == v1657 {
		goto L378
	} else {
		goto L387
	}
L387:
	;
	v1662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	base.MemoryFill(m, v1662, int32(0), v1651)
	goto L378
L388:
	;
	goto L391
L389:
	;
	goto L390
L390:
	;
	v1692 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 4))) = v1692
	v1694 = int32(27612496)
	v1696 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612496, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612496, 0, 8))) = v1696 + int64(1)
	v1702 = v1692
	goto L377
L391:
	;
	v1672 = F_my_sync(m, v1667, int32(16))
	mBase = m.M
	v1673 = m.ExcPending
	if v1673 != 0 {
		goto L393
	} else {
		goto L394
	}
L392:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612504, 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4))) = int32(-1)
	goto L390
L393:
	;
	m.ExcPending = 0
	m.G0 = v1631
	F__ZSt9terminatev(m)
	mBase = m.M
	v1684 = m.ExcPending
	if v1684 != 0 {
		goto L348
	} else {
		goto L397
	}
L394:
	;
	if v1672 != 0 {
		v1702 = int32(1)
		goto L377
	} else {
		goto L395
	}
L395:
	;
	v1675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	v1677 = F_my_close(m, v1675, int32(0))
	mBase = m.M
	v1678 = m.ExcPending
	if v1678 != 0 {
		goto L393
	} else {
		goto L396
	}
L396:
	;
	goto L392
L397:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L398:
	;
	v1834 = int32(1)
	goto L329
L399:
	;
	v1710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	v1712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612540, 0, 4)))
	if v1712 == int32(0) {
		goto L402
	} else {
		goto L403
	}
L400:
	;
	goto L401
L401:
	;
	if v928 == int32(0) {
		goto L344
	} else {
		goto L410
	}
L402:
	;
	v1731 = int32(1)
	v1735 = v1707 + v1731
	if base.B2i32(v928 == int32(0))&base.B2i32(v377 == v1735) != 0 {
		goto L345
	} else {
		goto L407
	}
L403:
	;
	v1716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if base.Ui32(v1716-int32(4)) <= base.Ui32(v1712) {
		goto L402
	} else {
		goto L404
	}
L404:
	;
	if v1710 != 0 {
		goto L402
	} else {
		goto L405
	}
L405:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492+int32(112))), 0, 8))) = v825
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 104, 4))) = v1707
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 96, 8))) = v1558
	F__Z15sql_print_errorPKcz(m, int32(8427106), v1492+int32(96))
	mBase = m.M
	v1729 = m.ExcPending
	if v1729 != 0 {
		goto L348
	} else {
		goto L406
	}
L406:
	;
	v1834 = int32(1)
	goto L329
L407:
	;
	if v1710 != 0 {
		goto L345
	} else {
		goto L408
	}
L408:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492+int32(80))), 0, 8))) = v825
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 72, 4))) = v1735
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 64, 8))) = v1558
	F__Z15sql_print_errorPKcz(m, int32(8427106), v1492-int32(-64))
	mBase = m.M
	v1747 = m.ExcPending
	if v1747 != 0 {
		goto L348
	} else {
		goto L409
	}
L409:
	;
	v1834 = v1731
	goto L329
L410:
	;
	v1751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612540, 0, 4)))
	if v1751 == v928 {
		goto L344
	} else {
		goto L411
	}
L411:
	;
	v1754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if v1754 != 0 {
		goto L344
	} else {
		goto L412
	}
L412:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492+int32(48))), 0, 8))) = v825
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 40, 4))) = v377
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 32, 8))) = v1558
	F__Z15sql_print_errorPKcz(m, int32(8427106), v1492+int32(32))
	mBase = m.M
	v1764 = m.ExcPending
	if v1764 != 0 {
		goto L348
	} else {
		goto L413
	}
L413:
	;
	goto L343
L414:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L415:
	;
	if v1818 != 0 {
		v1834 = v1731
		goto L329
	} else {
		goto L426
	}
L416:
	;
	v1810 = int32(27612536)
	v1812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 4))) = v1812 + int32(1)
	v1818 = int32(0)
	goto L415
L417:
	;
	v1782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	if v1782 < int32(0) {
		goto L418
	} else {
		goto L419
	}
L418:
	;
	v1786 = F__ZN15binlog_recovery13open_cur_fileEv(m)
	mBase = m.M
	v1787 = m.ExcPending
	if v1787 != 0 {
		goto L26
	} else {
		goto L421
	}
L419:
	;
	v1790 = v1782
	goto L420
L420:
	;
	v1792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	v1794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 4)))
	v1795 = F__Z17crc32_pwrite_pageiPhjm(m, v1790, v1792, v1794)
	mBase = m.M
	v1796 = m.ExcPending
	if v1796 != 0 {
		goto L26
	} else {
		goto L423
	}
L421:
	;
	if v1786 != 0 {
		v1818 = int32(1)
		goto L415
	} else {
		goto L422
	}
L422:
	;
	v1789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	v1790 = v1789
	goto L420
L423:
	;
	v1798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if v1795 != v1798 {
		v1818 = int32(1)
		goto L415
	} else {
		goto L424
	}
L424:
	;
	v1801 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612540, 0, 4))) = v1801
	if v1795 == v1801 {
		goto L416
	} else {
		goto L425
	}
L425:
	;
	v1806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	base.MemoryFill(m, v1806, int32(0), v1795)
	goto L416
L426:
	;
	goto L344
L427:
	;
	v1828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	v1834 = base.B2i32(v1828 == int32(0))
	goto L329
L428:
	;
	goto L429
L429:
	;
	v1831 = F__ZN15binlog_recovery23update_page_from_recordEtPKhm(m, v928, v929, v846)
	mBase = m.M
	v1832 = m.ExcPending
	if v1832 != 0 {
		goto L26
	} else {
		goto L430
	}
L430:
	;
	v1834 = v1831
	goto L329
L431:
	;
	v1899 = v815
	v1911 = v376
	v1914 = v377
	goto L28
L432:
	;
	if v1924 == int32(0) {
		v1995 = v1899
		v2002 = v1922
		v2007 = v1911
		v2010 = v1914
		v2014 = v1922
		goto L22
	} else {
		goto L433
	}
L433:
	;
	v2025 = v1924
	goto L5
L434:
	;
	v1928 = F__ZNK10recv_sys_t21parse_store_if_existsEj(m, v376)
	mBase = m.M
	v1929 = m.ExcPending
	if v1929 != 0 {
		goto L26
	} else {
		goto L437
	}
L435:
	;
	goto L436
L436:
	;
	v1932 = v815 + v816
	v1934 = F__ZN10recv_sys_t11parse_storeE9page_id_tPKhm(m, v393, v76, v1932-v76)
	mBase = m.M
	v1935 = m.ExcPending
	if v1935 != 0 {
		goto L26
	} else {
		goto L439
	}
L437:
	;
	if v1928 == int32(0) {
		v1995 = v815
		v2002 = v819
		v2007 = v376
		v2010 = v377
		v2014 = v394
		goto L22
	} else {
		goto L438
	}
L438:
	;
	goto L436
L439:
	;
	if v1934 == int32(0) {
		v1995 = v815
		v2002 = v819
		v2007 = v376
		v2010 = v377
		v2014 = v394
		goto L22
	} else {
		goto L440
	}
L440:
	;
	F__ZN10recv_sys_t6rewindEPKhS1_(m, v35, v1932)
	mBase = m.M
	v1939 = m.ExcPending
	if v1939 != 0 {
		goto L26
	} else {
		goto L441
	}
L441:
	;
	if v36 == int32(0) {
		goto L442
	} else {
		goto L443
	}
L442:
	;
	F__ZN10recv_sys_t9parse_oomEv(m)
	mBase = m.M
	v1943 = m.ExcPending
	if v1943 != 0 {
		goto L26
	} else {
		goto L445
	}
L443:
	;
	goto L444
L444:
	;
	F__ZN10recv_sys_t5applyEb(m, int32(0))
	mBase = m.M
	v1947 = m.ExcPending
	if v1947 != 0 {
		goto L26
	} else {
		goto L446
	}
L445:
	;
	v2025 = int32(3)
	goto L5
L446:
	;
	goto L25
L447:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L448:
	;
	v2025 = int32(2)
	goto L5
L449:
	;
	if v1990 != 0 {
		v2025 = v1990
		goto L5
	} else {
		goto L450
	}
L450:
	;
	v1995 = v1984
	v2002 = int32(0)
	v2007 = v1988
	v2010 = v1989
	v2014 = v90
	goto L22
}
func F__ZN10recv_sys_t10parse_tailILb1ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v356 int64
	_ = v356
	var v357 int32
	_ = v357
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v449 int32
	_ = v449
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v486 int64
	_ = v486
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v530 int32
	_ = v530
	var v540 int32
	_ = v540
	var v546 int32
	_ = v546
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v564 int32
	_ = v564
	var v574 int32
	_ = v574
	var v580 int32
	_ = v580
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v615 int32
	_ = v615
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v640 int32
	_ = v640
	var v646 int32
	_ = v646
	var v654 int32
	_ = v654
	var v659 int32
	_ = v659
	var v664 int32
	_ = v664
	var v674 int32
	_ = v674
	var v680 int32
	_ = v680
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v706 int32
	_ = v706
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v789 int32
	_ = v789
	var v794 int32
	_ = v794
	var v801 int32
	_ = v801
	v4 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+l2-int32(12))), 0, 8)))
	v26 = int32(18737200)
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8))) = v28 + base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8))) = v28
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v25
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v42 = v20 - (v37+int32(15))&int32(-16)
	m.G0 = v42
	if base.Ui32(v35) < base.Ui32(int32(2)) {
		v801 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v20 + int32(32)
	return v801
L2:
	;
	v47 = l0
	v51 = v35
	v52 = v4
	v54 = int32(0)
	v58 = v4
	v60 = v42
	v62 = v4
	goto L3
L3:
	;
	v65 = v51 & int32(112)
	if v65 == int32(96) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v801 = int32(0)
	goto L1
L5:
	;
	v68 = F__ZL11log_unknownv(m)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v74 = v20 + int32(28)
	v77 = v47 + int32(1)
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	v80 = v78 & int32(15)
	if v80 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	return int32(0)
L9:
	;
	if v68 != 0 {
		v801 = v68
		goto L1
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	if v62&base.B2i32(v51<<(uint(int32(24))%32) < int32(0)) != 0 {
		goto L24
	} else {
		goto L25
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v80
	v103 = v77
	goto L11
L13:
	;
	goto L14
L14:
	;
	v82 = F__ZL18mlog_decode_varintPKh(m, v77)
	mBase = m.M
	v83 = int32(-1)
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if v84 == int32(255) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v94 = v83
	goto L17
L16:
	;
	v94 = base.I32_clz((v84^v83)<<(uint(int32(24))%32)) + int32(1)
	goto L17
L17:
	;
	v96 = v94 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v82 - v96 + int32(15)
	v103 = v96 + v77
	goto L11
L18:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	v785 = v772 + v784
	v786 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 1))))
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v794 = v60 - (v789+int32(15))&int32(-16)
	m.G0 = v794
	if base.Ui32(int32(1)) < base.Ui32(v786) {
		v47 = v785
		v51 = v786
		v52 = v775
		v54 = v777
		v58 = v780
		v60 = v794
		v62 = v783
		goto L3
	} else {
		goto L192
	}
L19:
	;
	v772 = v765
	v775 = int32(0)
	v777 = v768
	v780 = v770
	v783 = v62
	goto L18
L20:
	;
	v763 = F__ZL21log_page_id_corruptedv(m)
	mBase = m.M
	v764 = m.ExcPending
	if v764 != 0 {
		goto L8
	} else {
		goto L190
	}
L21:
	;
	v751 = int32(1)
	v753 = F__ZL20log_record_corruptedv(m)
	mBase = m.M
	v754 = m.ExcPending
	if v754 != 0 {
		goto L8
	} else {
		goto L188
	}
L22:
	;
	goto L182
L23:
	;
	if v342 != 0 {
		goto L82
	} else {
		goto L83
	}
L24:
	;
	if base.Ui32(v65) < base.Ui32(int32(17)) {
		v739 = v103
		v744 = v54
		v747 = v58
		goto L21
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v112 = int32(-1)
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
	if v113 == int32(255) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	v341 = v103
	v342 = v111
	v343 = v52
	v344 = v54
	v346 = v58
	goto L23
L28:
	;
	v138 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
	v140 = v138 & int32(255)
	if int32(0) <= v138 {
		v206 = v140
		goto L39
	} else {
		goto L40
	}
L29:
	;
	v123 = v112
	goto L31
L30:
	;
	v123 = base.I32_clz((v113^v112)<<(uint(int32(24))%32)) + int32(1)
	goto L31
L31:
	;
	if base.Ui32(v123) <= base.Ui32(int32(5)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	v128 = v123 & int32(255)
	if base.Ui32(v128) < base.Ui32(v126) {
		goto L28
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	if v51&int32(255) != int32(241) {
		v757 = v103
		v760 = v54
		v762 = v58
		goto L20
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	if v113 != 0 {
		v757 = v103
		v760 = v54
		v762 = v58
		goto L20
	} else {
		goto L37
	}
L37:
	;
	v765 = v103
	v768 = v54
	v770 = v58
	goto L19
L38:
	;
	if v210 == int32(-1) {
		goto L54
	} else {
		goto L55
	}
L39:
	;
	v210 = v206
	goto L38
L40:
	;
	if base.Ui32(v138) <= base.Ui32(int32(-65)) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 1, 1))))
	v210 = v145 | v140<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L38
L42:
	;
	goto L43
L43:
	;
	if base.Ui32(v138) <= base.Ui32(int32(-33)) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 2, 1))))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 1, 1))))
	v210 = v155 | v140<<(uint(int32(16))%32)&int32(2031616) | v161<<(uint(int32(8))%32) + int32(16512)
	goto L38
L45:
	;
	goto L46
L46:
	;
	if base.Ui32(v138) <= base.Ui32(int32(-17)) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 3, 1))))
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 1, 1))))
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 2, 1))))
	v210 = v169 | (v140<<(uint(int32(24))%32)&int32(251658240) | v174<<(uint(int32(16))%32)) | v179<<(uint(int32(8))%32) + int32(2113664)
	goto L38
L48:
	;
	goto L49
L49:
	;
	if v138 != int32(-16) {
		v206 = int32(-1)
		goto L39
	} else {
		goto L50
	}
L50:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 1, 4)))
	v195 = int32(8)
	v199 = int32(base.Ui32((v189^base.I32_rotr(v189, int32(16)))&int32(-16711936))>>(uint(v195)%32)) ^ base.I32_rotr(v189, v195)
	v201 = v199 + int32(270549120)
	if base.Ui32(v201) < base.Ui32(v199) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v203 = int32(-1)
	goto L53
L52:
	;
	v203 = v201
	goto L53
L53:
	;
	v206 = v203
	goto L39
L54:
	;
	v757 = v103
	v760 = v54
	v762 = int32(-1)
	goto L20
L55:
	;
	goto L56
L56:
	;
	v214 = v126 - v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v214
	v216 = int32(-1)
	v217 = v103 + v128
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))))
	if v218 == int32(255) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v228 = v216
	goto L59
L58:
	;
	v228 = base.I32_clz((v218^v216)<<(uint(int32(24))%32)) + int32(1)
	goto L59
L59:
	;
	if base.Ui32(int32(5)) < base.Ui32(v228) {
		v757 = v217
		v760 = v54
		v762 = v210
		goto L20
	} else {
		goto L60
	}
L60:
	;
	v232 = v228 & int32(255)
	if base.Ui32(v214) < base.Ui32(v232) {
		v757 = v217
		v760 = v54
		v762 = v210
		goto L20
	} else {
		goto L61
	}
L61:
	;
	v236 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))))
	v238 = v236 & int32(255)
	if int32(0) <= v236 {
		v304 = v238
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v308 == int32(-1) {
		goto L78
	} else {
		goto L79
	}
L63:
	;
	v308 = v304
	goto L62
L64:
	;
	if base.Ui32(v236) <= base.Ui32(int32(-65)) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 1, 1))))
	v308 = v243 | v238<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L62
L66:
	;
	goto L67
L67:
	;
	if base.Ui32(v236) <= base.Ui32(int32(-33)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2, 1))))
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 1, 1))))
	v308 = v253 | v238<<(uint(int32(16))%32)&int32(2031616) | v259<<(uint(int32(8))%32) + int32(16512)
	goto L62
L69:
	;
	goto L70
L70:
	;
	if base.Ui32(v236) <= base.Ui32(int32(-17)) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 3, 1))))
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 1, 1))))
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2, 1))))
	v308 = v267 | (v238<<(uint(int32(24))%32)&int32(251658240) | v272<<(uint(int32(16))%32)) | v277<<(uint(int32(8))%32) + int32(2113664)
	goto L62
L72:
	;
	goto L73
L73:
	;
	if v236 != int32(-16) {
		v304 = int32(-1)
		goto L63
	} else {
		goto L74
	}
L74:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 1, 4)))
	v293 = int32(8)
	v297 = int32(base.Ui32((v287^base.I32_rotr(v287, int32(16)))&int32(-16711936))>>(uint(v293)%32)) ^ base.I32_rotr(v287, v293)
	v299 = v297 + int32(270549120)
	if base.Ui32(v299) < base.Ui32(v297) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v301 = int32(-1)
	goto L77
L76:
	;
	v301 = v299
	goto L77
L77:
	;
	v304 = v301
	goto L63
L78:
	;
	v757 = v217
	v760 = int32(-1)
	v762 = v210
	goto L20
L79:
	;
	goto L80
L80:
	;
	v312 = v214 - v232
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v312
	v314 = int32(16)
	v317 = int32(-16711936)
	v319 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(base.Ui32((v308^base.I32_rotr(v308, v314))&v317)>>(uint(v319)%32)) ^ base.I32_rotr(v308, v319)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = int32(base.Ui32((v210^base.I32_rotr(v210, v314))&v317)>>(uint(v319)%32)) ^ base.I32_rotr(v210, v319)
	v336 = v217 + v232
	v337 = int32(0)
	if base.I32_extend8_s(v51) < v337 {
		goto L22
	} else {
		goto L81
	}
L81:
	;
	v341 = v336
	v342 = v312
	v343 = v337
	v344 = v308
	v346 = v210
	goto L23
L82:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v348) < base.Ui32(v341-v47+v342) {
		v739 = v341
		v744 = v344
		v747 = v346
		goto L21
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v356 = base.I64_extend_i32_u(v344) | base.I64_extend_i32_u(v346)<<(uint(int64(32))%64)
	v357 = int32(1)
	switch int32(base.Ui32(v65)>>(uint(int32(4))%32)) - v357 {
	case 0:
		goto L88
	case 1, 5, 6:
		v772 = v341
		v775 = v343
		v777 = v344
		v780 = v346
		v783 = v357
		goto L18
	case 2, 3, 4:
		goto L86
	default:
		v364 = v357
		goto L87
	}
L85:
	;
	goto L84
L86:
	;
	if v344 != 0 {
		v772 = v341
		v775 = v343
		v777 = v344
		v780 = v346
		v783 = v357
		goto L18
	} else {
		goto L92
	}
L87:
	;
	if v342 != 0 {
		v739 = v341
		v744 = v344
		v747 = v346
		goto L21
	} else {
		goto L89
	}
L88:
	;
	v364 = int32(24)
	goto L87
L89:
	;
	F__ZL23store_freed_or_init_rec9page_id_tb(m, v356, base.B2i32(v65 == int32(0)))
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L8
	} else {
		goto L90
	}
L90:
	;
	F__ZN10recv_sys_t10parse_initE9page_id_t(m, v356)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L8
	} else {
		goto L91
	}
L91:
	;
	v772 = v341
	v775 = v364
	v777 = v344
	v780 = v346
	v783 = v357
	goto L18
L92:
	;
	v371 = int32(0)
	if v342 == v371 {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L93
	}
L93:
	;
	if v343 == int32(1) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L94
	}
L94:
	;
	v377 = F__ZL18log_decrypt_legacyPhPKhS1_jS_(m, v20, v47, v341, v342, v60)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L8
	} else {
		goto L95
	}
L95:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
	if v379 == int32(255) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v389 = int32(-1)
	goto L98
L97:
	;
	v389 = base.I32_clz((v379^int32(-1))<<(uint(int32(24))%32)) + int32(1)
	goto L98
L98:
	;
	if base.Ui32(int32(3)) < base.Ui32(v389) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L99
	}
L99:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	v394 = v389 & int32(255)
	if base.Ui32(v392) <= base.Ui32(v394) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L100
	}
L100:
	;
	v398 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
	v400 = v398 & int32(255)
	if int32(0) <= v398 {
		v466 = v400
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v472) <= base.Ui32(v470) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L117
	}
L102:
	;
	v470 = v466
	goto L101
L103:
	;
	if base.Ui32(v398) <= base.Ui32(int32(-65)) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 1, 1))))
	v470 = v405 | v400<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L101
L105:
	;
	goto L106
L106:
	;
	if base.Ui32(v398) <= base.Ui32(int32(-33)) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 2, 1))))
	v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 1, 1))))
	v470 = v415 | v400<<(uint(int32(16))%32)&int32(2031616) | v421<<(uint(int32(8))%32) + int32(16512)
	goto L101
L108:
	;
	goto L109
L109:
	;
	if base.Ui32(v398) <= base.Ui32(int32(-17)) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 3, 1))))
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 1, 1))))
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 2, 1))))
	v470 = v429 | (v400<<(uint(int32(24))%32)&int32(251658240) | v434<<(uint(int32(16))%32)) | v439<<(uint(int32(8))%32) + int32(2113664)
	goto L101
L111:
	;
	goto L112
L112:
	;
	if v398 != int32(-16) {
		v466 = int32(-1)
		goto L102
	} else {
		goto L113
	}
L113:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 1, 4)))
	v455 = int32(8)
	v459 = int32(base.Ui32((v449^base.I32_rotr(v449, int32(16)))&int32(-16711936))>>(uint(v455)%32)) ^ base.I32_rotr(v449, v455)
	v461 = v459 + int32(270549120)
	if base.Ui32(v461) < base.Ui32(v459) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v463 = int32(-1)
	goto L116
L115:
	;
	v463 = v461
	goto L116
L116:
	;
	v466 = v463
	goto L102
L117:
	;
	v474 = v470 + v343
	if base.Ui32(v474) < base.Ui32(int32(8)) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L118
	}
L118:
	;
	if base.Ui32(v472) <= base.Ui32(v474) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L119
	}
L119:
	;
	v478 = v392 - v394
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v478
	v480 = v377 + v394
	if v65 == int32(48) {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	v717 = v712 - v60
	if base.Ui32(v717) < base.Ui32(v711) {
		goto L179
	} else {
		goto L180
	}
L121:
	;
	v483 = v474 + v478
	if base.Ui32(v472) < base.Ui32(v483) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v504 = int32(-1)
	v505 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 1))))
	if v505 == int32(255) {
		goto L127
	} else {
		goto L128
	}
L124:
	;
	v486 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737224, 0, 8)))
	if v486 == int64(0) {
		v711 = v472
		v712 = v480
		v714 = v478
		goto L120
	} else {
		goto L125
	}
L125:
	;
	F__ZN10recv_sys_t11parse_page0E9page_id_tPKhbb(m, v356, v480-v474, base.B2i32(base.Ui32(v474) < base.Ui32(int32(47)))&base.B2i32(base.Ui32(int32(49)) < base.Ui32(v483)), base.B2i32(base.Ui32(v474) < base.Ui32(int32(55)))&base.B2i32(base.Ui32(int32(57)) < base.Ui32(v483)))
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L8
	} else {
		goto L126
	}
L126:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v711 = v503
	v712 = v480
	v714 = v478
	goto L120
L127:
	;
	v515 = v504
	goto L129
L128:
	;
	v515 = base.I32_clz((v505^v504)<<(uint(int32(24))%32)) + int32(1)
	goto L129
L129:
	;
	if base.Ui32(int32(3)) < base.Ui32(v515) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L130
	}
L130:
	;
	v519 = v515 & int32(255)
	if base.Ui32(v478) < base.Ui32(v519) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L131
	}
L131:
	;
	v523 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 1))))
	v525 = v523 & int32(255)
	if int32(0) <= v523 {
		v591 = v525
		goto L133
	} else {
		goto L134
	}
L132:
	;
	if base.Ui32(v472) < base.Ui32(v595+v474) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L148
	}
L133:
	;
	v595 = v591
	goto L132
L134:
	;
	if base.Ui32(v523) <= base.Ui32(int32(-65)) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 1, 1))))
	v595 = v530 | v525<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L132
L136:
	;
	goto L137
L137:
	;
	if base.Ui32(v523) <= base.Ui32(int32(-33)) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v540 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 2, 1))))
	v546 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 1, 1))))
	v595 = v540 | v525<<(uint(int32(16))%32)&int32(2031616) | v546<<(uint(int32(8))%32) + int32(16512)
	goto L132
L139:
	;
	goto L140
L140:
	;
	if base.Ui32(v523) <= base.Ui32(int32(-17)) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 3, 1))))
	v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 1, 1))))
	v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 2, 1))))
	v595 = v554 | (v525<<(uint(int32(24))%32)&int32(251658240) | v559<<(uint(int32(16))%32)) | v564<<(uint(int32(8))%32) + int32(2113664)
	goto L132
L142:
	;
	goto L143
L143:
	;
	if v523 != int32(-16) {
		v591 = int32(-1)
		goto L133
	} else {
		goto L144
	}
L144:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 1, 4)))
	v580 = int32(8)
	v584 = int32(base.Ui32((v574^base.I32_rotr(v574, int32(16)))&int32(-16711936))>>(uint(v580)%32)) ^ base.I32_rotr(v574, v580)
	v586 = v584 + int32(270549120)
	if base.Ui32(v586) < base.Ui32(v584) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v588 = int32(-1)
	goto L147
L146:
	;
	v588 = v586
	goto L147
L147:
	;
	v591 = v588
	goto L133
L148:
	;
	v598 = v478 - v519
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v598
	v600 = v480 + v519
	if v65 == int32(64) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	if base.Ui32(v595) < base.Ui32(v598) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	v604 = int32(-1)
	v605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 0, 1))))
	if v605 == int32(255) {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	v711 = v472
	v712 = v600
	v714 = v598
	goto L120
L153:
	;
	v615 = v604
	goto L155
L154:
	;
	v615 = base.I32_clz((v605^v604)<<(uint(int32(24))%32)) + int32(1)
	goto L155
L155:
	;
	if base.Ui32(int32(3)) < base.Ui32(v615) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L156
	}
L156:
	;
	if v598 != v615&int32(255) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L157
	}
L157:
	;
	v623 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 0, 1))))
	v625 = v623 & int32(255)
	if int32(0) <= v623 {
		v691 = v625
		goto L159
	} else {
		goto L160
	}
L158:
	;
	v696 = int32(1)
	v697 = int32(base.Ui32(v695) >> (uint(v696) % 32))
	if v695&v696 != 0 {
		goto L174
	} else {
		goto L175
	}
L159:
	;
	v695 = v691
	goto L158
L160:
	;
	if base.Ui32(v623) <= base.Ui32(int32(-65)) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v630 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 1, 1))))
	v695 = v630 | v625<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L158
L162:
	;
	goto L163
L163:
	;
	if base.Ui32(v623) <= base.Ui32(int32(-33)) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v640 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 2, 1))))
	v646 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 1, 1))))
	v695 = v640 | v625<<(uint(int32(16))%32)&int32(2031616) | v646<<(uint(int32(8))%32) + int32(16512)
	goto L158
L165:
	;
	goto L166
L166:
	;
	if base.Ui32(v623) <= base.Ui32(int32(-17)) {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v654 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 3, 1))))
	v659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 1, 1))))
	v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 2, 1))))
	v695 = v654 | (v625<<(uint(int32(24))%32)&int32(251658240) | v659<<(uint(int32(16))%32)) | v664<<(uint(int32(8))%32) + int32(2113664)
	goto L158
L168:
	;
	goto L169
L169:
	;
	if v623 != int32(-16) {
		v691 = int32(-1)
		goto L159
	} else {
		goto L170
	}
L170:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 1, 4)))
	v680 = int32(8)
	v684 = int32(base.Ui32((v674^base.I32_rotr(v674, int32(16)))&int32(-16711936))>>(uint(v680)%32)) ^ base.I32_rotr(v674, v680)
	v686 = v684 + int32(270549120)
	if base.Ui32(v686) < base.Ui32(v684) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v688 = int32(-1)
	goto L173
L172:
	;
	v688 = v686
	goto L173
L173:
	;
	v691 = v688
	goto L159
L174:
	;
	v706 = v474 + (v697 ^ int32(-1))
	goto L176
L175:
	;
	v706 = v474 + v697 + v696
	goto L176
L176:
	;
	if base.Ui32(v706) < base.Ui32(int32(8)) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L177
	}
L177:
	;
	if base.Ui32(v472) < base.Ui32(v706+v595) {
		v739 = v341
		v744 = v371
		v747 = v346
		goto L21
	} else {
		goto L178
	}
L178:
	;
	v711 = v472
	v712 = v600
	v714 = v598
	goto L120
L179:
	;
	v720 = v47 + v717
	goto L181
L180:
	;
	v720 = v341
	goto L181
L181:
	;
	v772 = v720
	v775 = v474 + v714
	v777 = int32(0)
	v780 = v346
	v783 = v357
	goto L18
L182:
	;
	v730 = F__ZL14log_parse_file9page_id_tbhPKhj(m, base.I64_extend_i32_u(v308)|base.I64_extend_i32_u(v210)<<(uint(int64(32))%64), l1, v51&int32(255), v336, v312)
	mBase = m.M
	v731 = m.ExcPending
	if v731 != 0 {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	if v730 != 0 {
		v801 = v730
		goto L1
	} else {
		goto L187
	}
L184:
	;
	m.ExcPending = 0
	m.G0 = v60
	F__ZSt9terminatev(m)
	mBase = m.M
	v737 = m.ExcPending
	if v737 != 0 {
		goto L8
	} else {
		goto L186
	}
L185:
	;
	goto L183
L186:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L187:
	;
	v772 = v336
	v775 = v337
	v777 = v308
	v780 = v210
	v783 = int32(0)
	goto L18
L188:
	;
	if v753 == int32(0) {
		v772 = v739
		v775 = v751
		v777 = v744
		v780 = v747
		v783 = v751
		goto L18
	} else {
		goto L189
	}
L189:
	;
	v801 = v753
	goto L1
L190:
	;
	if v763 != 0 {
		v801 = v763
		goto L1
	} else {
		goto L191
	}
L191:
	;
	v765 = v757
	v768 = v760
	v770 = v762
	goto L19
L192:
	;
	goto L4
}
func F__ZN10recv_sys_t11parse_page0E9page_id_tPKhbb(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v71 int64
	_ = v71
	var v74 int32
	_ = v74
	var v89 int32
	_ = v89
	v5 = int32(0)
	if l2|l3 == v5 {
		return
	} else {
		if l2 != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 46, 4)))
			v19 = int32(8)
			v25 = int32(base.Ui32((v13^base.I32_rotr(v13, int32(16)))&int32(-16711936))>>(uint(v19)%32)) ^ base.I32_rotr(v13, v19)
		} else {
			v25 = v5
		}
		if l3 != 0 {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 54, 4)))
			v35 = int32(8)
			v41 = int32(base.Ui32((v29^base.I32_rotr(v29, int32(16)))&int32(-16711936))>>(uint(v35)%32)) ^ base.I32_rotr(v29, v35)
		} else {
			v41 = int32(16)
		}
		v42 = base.I32_wrap_i64(int64(base.Ui64(l0) >> (uint(int64(32)) % 64)))
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616620, 0, 4)))
		if v44 == int32(0) {
			F__Z33fil_space_set_recv_size_and_flagsjjj(m, v42, v25, v41)
			mBase = m.M
			v89 = m.ExcPending
			if v89 != 0 {
				return
			} else {
				return
			}
		} else {
			v49 = v44
			v52 = int32(27616620)
			for {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
				v58 = base.B2i32(base.Ui32(v57) < base.Ui32(v42))
				if base.Ui32(v57) < base.Ui32(v42) {
					v59 = v52
				} else {
					v59 = v49
				}
				if base.Ui32(v57) < base.Ui32(v42) {
					v62 = int32(4)
				} else {
					v62 = int32(0)
				}
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v62)), 0, 4)))
				if v64 != 0 {
					v49 = v64
					v52 = v59
					continue
				} else {
					break
				}
				break
			}
			if v59 == int32(27616620) {
				F__Z33fil_space_set_recv_size_and_flagsjjj(m, v42, v25, v41)
				mBase = m.M
				v89 = m.ExcPending
				if v89 != 0 {
					return
				} else {
					return
				}
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4)))
				if base.Ui32(v42) < base.Ui32(v67) {
					F__Z33fil_space_set_recv_size_and_flagsjjj(m, v42, v25, v41)
					mBase = m.M
					v89 = m.ExcPending
					if v89 != 0 {
						return
					} else {
						return
					}
				} else {
					v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
					v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 56, 8)))
					if base.Ui64(v70) < base.Ui64(v71) {
						return
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 56, 8))) = v70
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 36, 4)))
						if v74 != 0 {
						} else {
							if l2 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 64, 4))) = v25
							} else {
							}
							if l3 == int32(0) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 80, 4))) = v41
							}
						}
						F__Z33fil_space_set_recv_size_and_flagsjjj(m, v42, v25, v41)
						mBase = m.M
						v89 = m.ExcPending
						if v89 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN10recv_sys_t4trimE9page_id_ty(m *base.Module, l0 int64, l1 int64) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v54 int64
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v232 int32
	_ = v232
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	if v11 == int32(18737244) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737244, 0, 4)))
	if v22 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
	if base.Ui64(int64(4294967295)) < base.Ui64(v14^l0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = int32(18737244)
	goto L1
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L49
	} else {
		goto L67
	}
L5:
	;
	return
L6:
	;
	v29 = v22
	v30 = int32(18737244)
	goto L7
L7:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 8)))
	v36 = base.B2i32(base.Ui64(v35) < base.Ui64(l0))
	if base.Ui64(v35) < base.Ui64(l0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v37 == int32(18737244) {
		goto L5
	} else {
		goto L16
	}
L9:
	;
	v37 = v30
	goto L11
L10:
	;
	v37 = v29
	goto L11
L11:
	;
	if base.Ui64(v35) < base.Ui64(l0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v40 = int32(4)
	goto L14
L13:
	;
	v40 = int32(0)
	goto L14
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v40)), 0, 4)))
	if v42 != 0 {
		v29 = v42
		v30 = v37
		goto L7
	} else {
		goto L15
	}
L15:
	;
	goto L8
L16:
	;
	v49 = v37
	goto L17
L17:
	;
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 8)))
	if base.Ui64(int64(4294967296)) <= base.Ui64(v54^l0) {
		goto L5
	} else {
		goto L19
	}
L18:
	;
	goto L5
L19:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v58 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 28, 4)))
	if v90 != 0 {
		goto L31
	} else {
		goto L32
	}
L21:
	;
	v61 = v58
	goto L24
L22:
	;
	goto L23
L23:
	;
	v72 = v49
	goto L27
L24:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v68 != 0 {
		v61 = v68
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v84 = v61
	goto L20
L27:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	if v72 != v79 {
		v72 = v78
		goto L27
	} else {
		goto L29
	}
L28:
	;
	v84 = v78
	goto L20
L29:
	;
	goto L28
L30:
	;
	if v84 != int32(18737244) {
		v49 = v84
		goto L17
	} else {
		goto L66
	}
L31:
	;
	v93 = v90
	goto L34
L32:
	;
	goto L33
L33:
	;
	v174 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4))) = v174
	v176 = int32(18737240)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v179 == v174 {
		goto L54
	} else {
		goto L55
	}
L34:
	;
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 8)))
	if base.Ui64(l1) < base.Ui64(v100) {
		goto L30
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	v102 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 26, 2))) = uint16(v102)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110<<(uint(int32(2))%32)+int32(16874736))), 0, 4)))
	v120 = v93&int32(-2097152) + int32(base.Ui32(v93&int32(2097151)-v115)>>(uint(v110)%32))*int32(224)
	goto L37
L37:
	;
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 2))))
	v123 = v121 - int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 2))) = uint16(v123)
	if v123&int32(65535) == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v129 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4))) = v129
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4)))
	if v132 == v129 {
		goto L4
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 28, 4))) = v104
	if v104 != 0 {
		v93 = v104
		goto L34
	} else {
		goto L51
	}
L41:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
	v137 = v120 + v136
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	if v138 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v145 != 0 {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v136)), 0, 4))) = v140
	v145 = v140
	goto L42
L44:
	;
	goto L45
L45:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739356, 0, 4))) = v143
	v145 = v143
	goto L42
L46:
	;
	v148 = v145 + v136
	goto L48
L47:
	;
	v148 = int32(18739348)
	goto L48
L48:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4))) = v149
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8))) = int64(0)
	v153 = int32(18739348)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4))) = v155 - int32(1)
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v120)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	return
L50:
	;
	goto L40
L51:
	;
	goto L35
L52:
	;
	goto L30
L53:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737240, 0, 4)))
	if v49 == v198 {
		goto L63
	} else {
		goto L64
	}
L54:
	;
	v184 = v49
	goto L57
L55:
	;
	goto L56
L56:
	;
	v192 = v179
	goto L60
L57:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 8, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	if v184 != v187 {
		v184 = v186
		goto L57
	} else {
		goto L59
	}
L58:
	;
	v196 = v186
	goto L53
L59:
	;
	goto L58
L60:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	if v193 != 0 {
		v192 = v193
		goto L60
	} else {
		goto L62
	}
L61:
	;
	v196 = v192
	goto L53
L62:
	;
	goto L61
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737240, 0, 4))) = v196
	goto L65
L64:
	;
	goto L65
L65:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737240, 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737240, 8, 4))) = v201 - int32(1)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737240, 4, 4)))
	F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_(m, v205, v49)
	mBase = m.M
	F___wrap_free(m, v49)
	mBase = m.M
	goto L52
L66:
	;
	goto L18
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN10recv_sys_t5applyEb(m *base.Module, l0 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v86 int32
	_ = v86
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v97, v97__h uint64
	_, _ = v97, v97__h
	var v101 int32
	_ = v101
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int64
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v226 int32
	_ = v226
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v281 int64
	_ = v281
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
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
	var v302 int64
	_ = v302
	var v304 int64
	_ = v304
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v340 int32
	_ = v340
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v354 int64
	_ = v354
	var v357 int32
	_ = v357
	var v358 int64
	_ = v358
	var v360 int64
	_ = v360
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v420 int32
	_ = v420
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v486 int32
	_ = v486
	var v499 int32
	_ = v499
	var v504 int32
	_ = v504
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v595 int32
	_ = v595
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v620 int32
	_ = v620
	var v629 int32
	_ = v629
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v654 int32
	_ = v654
	var v668 int32
	_ = v668
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v711 int64
	_ = v711
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v743 int64
	_ = v743
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v835 int32
	_ = v835
	var v838 int32
	_ = v838
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v864 int32
	_ = v864
	var v886 int32
	_ = v886
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v897 int32
	_ = v897
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v911 int32
	_ = v911
	var v916 int32
	_ = v916
	var v919 int32
	_ = v919
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v931 int32
	_ = v931
	var v933 int32
	_ = v933
	var v937 int32
	_ = v937
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v965 int32
	_ = v965
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v975 int32
	_ = v975
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v987 int32
	_ = v987
	var v990 int32
	_ = v990
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v1003 int32
	_ = v1003
	var v1005 int32
	_ = v1005
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1037 int32
	_ = v1037
	var v1039 int32
	_ = v1039
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1044 int32
	_ = v1044
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1052 int32
	_ = v1052
	var v1054 int32
	_ = v1054
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1060 int32
	_ = v1060
	var v1062 int32
	_ = v1062
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1074 int32
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1084 int32
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1096 int32
	_ = v1096
	var v1098 int32
	_ = v1098
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1105 int32
	_ = v1105
	var v1107 int32
	_ = v1107
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1122 int32
	_ = v1122
	var v1125 int32
	_ = v1125
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1132 int32
	_ = v1132
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1140 int32
	_ = v1140
	var v1142 int32
	_ = v1142
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1149 int32
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1155 int32
	_ = v1155
	var v1157 int32
	_ = v1157
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1169 int32
	_ = v1169
	var v1171 int32
	_ = v1171
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1179 int32
	_ = v1179
	var v1181 int32
	_ = v1181
	var v1187 int32
	_ = v1187
	var v1190 int32
	_ = v1190
	var v1192 int32
	_ = v1192
	var v1195 int32
	_ = v1195
	var v1197 int32
	_ = v1197
	var v1199 int32
	_ = v1199
	var v1200 int32
	_ = v1200
	var v1210 int32
	_ = v1210
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1218 int32
	_ = v1218
	var v1222 int32
	_ = v1222
	var v1225 int64
	_ = v1225
	var v1230 int32
	_ = v1230
	var v1234 int32
	_ = v1234
	var v1237 int64
	_ = v1237
	var v1239 int32
	_ = v1239
	var v1241 int32
	_ = v1241
	var v1243 int32
	_ = v1243
	var v1250 int32
	_ = v1250
	var v1252 int32
	_ = v1252
	var v1275 int32
	_ = v1275
	var v1277 int32
	_ = v1277
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1297 int32
	_ = v1297
	var v1299 int32
	_ = v1299
	var v1305 int32
	_ = v1305
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1310 int32
	_ = v1310
	var v1311 int32
	_ = v1311
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1337 int32
	_ = v1337
	var v1339 int32
	_ = v1339
	var v1341 int32
	_ = v1341
	var v1348 int32
	_ = v1348
	var v1367 int32
	_ = v1367
	var v1368 int32
	_ = v1368
	var v1372 int32
	_ = v1372
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1398 int32
	_ = v1398
	var v1420 int32
	_ = v1420
	var v1422 int32
	_ = v1422
	var v1425 int32
	_ = v1425
	var v1432 int32
	_ = v1432
	var v1450 int32
	_ = v1450
	var v1451 int32
	_ = v1451
	var v1452 int32
	_ = v1452
	var v1456 int32
	_ = v1456
	var v1481 int32
	_ = v1481
	var v1506 int32
	_ = v1506
	var v1509 int64
	_ = v1509
	var v1513 int32
	_ = v1513
	var v1516 int32
	_ = v1516
	var v1523 int32
	_ = v1523
	var v1525 int32
	_ = v1525
	var v1530 int64
	_ = v1530
	var v1534 int32
	_ = v1534
	var v1536 int32
	_ = v1536
	var v1558 int32
	_ = v1558
	var v1561 int32
	_ = v1561
	var v1582 int32
	_ = v1582
	var v1583 int32
	_ = v1583
	var v1587 int32
	_ = v1587
	var v1621 int32
	_ = v1621
	var v1628 int32
	_ = v1628
	var v1630 int32
	_ = v1630
	var v1635 int64
	_ = v1635
	var v1641 int32
	_ = v1641
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1653 int32
	_ = v1653
	var v1657 int32
	_ = v1657
	var v1660 int32
	_ = v1660
	var v1664 int32
	_ = v1664
	var v1666 int32
	_ = v1666
	var v1668 int32
	_ = v1668
	var v1682 int32
	_ = v1682
	var v1684 int32
	_ = v1684
	var v1689 int64
	_ = v1689
	var v1692 int32
	_ = v1692
	var v1693 int64
	_ = v1693
	var v1695 int64
	_ = v1695
	var v1701 int64
	_ = v1701
	var v1708 int32
	_ = v1708
	var v1709 int32
	_ = v1709
	var v1710 int32
	_ = v1710
	var v1712 int32
	_ = v1712
	var v1714 int32
	_ = v1714
	var v1717 int32
	_ = v1717
	var v1718 int32
	_ = v1718
	var v1720 int32
	_ = v1720
	var v1722 int32
	_ = v1722
	var v1723 int32
	_ = v1723
	var v1744 int64
	_ = v1744
	var v1745 int32
	_ = v1745
	var v1746 int32
	_ = v1746
	var v1749 int32
	_ = v1749
	var v1751 int32
	_ = v1751
	var v1754 int32
	_ = v1754
	var v1778 int32
	_ = v1778
	var v1781 int32
	_ = v1781
	var v1806 int32
	_ = v1806
	var v1809 int32
	_ = v1809
	var v1818 int32
	_ = v1818
	var v1828 int32
	_ = v1828
	var v1829 int32
	_ = v1829
	var v1831 int32
	_ = v1831
	var v1832 int64
	_ = v1832
	var v1835 int32
	_ = v1835
	var v1839 int32
	_ = v1839
	var v1840 int32
	_ = v1840
	var v1841 int32
	_ = v1841
	var v1843 int32
	_ = v1843
	var v1844 int32
	_ = v1844
	var v1848 int32
	_ = v1848
	var v1853 int32
	_ = v1853
	var v1854 int32
	_ = v1854
	var v1875 int32
	_ = v1875
	var v1876 int32
	_ = v1876
	var v1877 int32
	_ = v1877
	var v1880 int32
	_ = v1880
	var v1882 int32
	_ = v1882
	var v1885 int32
	_ = v1885
	var v1887 int32
	_ = v1887
	var v1889 int32
	_ = v1889
	var v1891 int32
	_ = v1891
	var v1897 int32
	_ = v1897
	var v1898 int32
	_ = v1898
	var v1900 int32
	_ = v1900
	var v1901 int32
	_ = v1901
	var v1903 int32
	_ = v1903
	var v1904 int32
	_ = v1904
	var v1925 int32
	_ = v1925
	var v1926 int32
	_ = v1926
	var v1927 int32
	_ = v1927
	var v1930 int32
	_ = v1930
	var v1932 int32
	_ = v1932
	var v1934 int32
	_ = v1934
	var v1941 int32
	_ = v1941
	var v1960 int32
	_ = v1960
	var v1961 int32
	_ = v1961
	var v1965 int32
	_ = v1965
	var v1987 int32
	_ = v1987
	var v1988 int32
	_ = v1988
	var v1991 int32
	_ = v1991
	var v2013 int32
	_ = v2013
	var v2015 int32
	_ = v2015
	var v2018 int32
	_ = v2018
	var v2044 int32
	_ = v2044
	var v2045 int32
	_ = v2045
	var v2057 int32
	_ = v2057
	var v2072 int32
	_ = v2072
	var v2073 int32
	_ = v2073
	var v2077 int32
	_ = v2077
	var v2099 int32
	_ = v2099
	var v2124 int32
	_ = v2124
	var v2149 int32
	_ = v2149
	var v2150 int32
	_ = v2150
	var v2151 int32
	_ = v2151
	var v2156 int32
	_ = v2156
	var v2160 int32
	_ = v2160
	var v2165 int32
	_ = v2165
	var v2166 int32
	_ = v2166
	var v2187 int64
	_ = v2187
	var v2188 int32
	_ = v2188
	var v2189 int32
	_ = v2189
	var v2192 int32
	_ = v2192
	var v2194 int32
	_ = v2194
	var v2197 int64
	_ = v2197
	var v2224 int32
	_ = v2224
	var v2246 int64
	_ = v2246
	var v2265 int64
	_ = v2265
	var v2271 int32
	_ = v2271
	var v2272 int32
	_ = v2272
	var v2273 int32
	_ = v2273
	var v2275 int32
	_ = v2275
	var v2277 int32
	_ = v2277
	var v2280 int32
	_ = v2280
	var v2281 int32
	_ = v2281
	var v2287 int32
	_ = v2287
	var v2290 int32
	_ = v2290
	var v2295 int32
	_ = v2295
	var v2296 int32
	_ = v2296
	var v2298 int32
	_ = v2298
	var v2299 int32
	_ = v2299
	var v2308 int32
	_ = v2308
	var v2309 int32
	_ = v2309
	var v2311 int32
	_ = v2311
	var v2313 int32
	_ = v2313
	var v2314 int32
	_ = v2314
	var v2315 int32
	_ = v2315
	var v2322 int32
	_ = v2322
	var v2328 int32
	_ = v2328
	var v2329 int32
	_ = v2329
	var v2333 int32
	_ = v2333
	var v2334 int32
	_ = v2334
	var v2336 int32
	_ = v2336
	var v2343 int32
	_ = v2343
	var v2346 int32
	_ = v2346
	var v2347 int32
	_ = v2347
	var v2349 int32
	_ = v2349
	var v2350 int32
	_ = v2350
	var v2351 int32
	_ = v2351
	var v2353 int32
	_ = v2353
	var v2355 int32
	_ = v2355
	var v2357 int32
	_ = v2357
	var v2358 int32
	_ = v2358
	var v2362 int32
	_ = v2362
	var v2366, v2366__h uint64
	_, _ = v2366, v2366__h
	var v2374 int32
	_ = v2374
	var v2377 int32
	_ = v2377
	var v2378 int32
	_ = v2378
	var v2380 int32
	_ = v2380
	var v2390 int32
	_ = v2390
	var v2391 int32
	_ = v2391
	var v2395 int32
	_ = v2395
	var v2396 int32
	_ = v2396
	var v2398 int32
	_ = v2398
	var v2399 int32
	_ = v2399
	var v2404 int32
	_ = v2404
	var v2416 int32
	_ = v2416
	var v2422 int32
	_ = v2422
	var v2424 int32
	_ = v2424
	var v2426 int32
	_ = v2426
	var v2428 int32
	_ = v2428
	var v2434 int32
	_ = v2434
	var v2439 int32
	_ = v2439
	var v2445 int32
	_ = v2445
	var v2446 int32
	_ = v2446
	var v2448 int32
	_ = v2448
	var v2457 int32
	_ = v2457
	var v2458 int32
	_ = v2458
	var v2479 int64
	_ = v2479
	var v2480 int32
	_ = v2480
	var v2481 int32
	_ = v2481
	var v2484 int32
	_ = v2484
	var v2486 int32
	_ = v2486
	var v2489 int32
	_ = v2489
	var v2510 int32
	_ = v2510
	var v2511 int32
	_ = v2511
	var v2515 int32
	_ = v2515
	var v2522 int32
	_ = v2522
	var v2527 int32
	_ = v2527
	var v2567 int32
	_ = v2567
	var v2592 int32
	_ = v2592
	var v2593 int32
	_ = v2593
	var v2603 int32
	_ = v2603
	var v2612 int64
	_ = v2612
	var v2613 int32
	_ = v2613
	var v2616 int32
	_ = v2616
	var v2619 int32
	_ = v2619
	var v2624 int32
	_ = v2624
	var v2626 int32
	_ = v2626
	var v2629 int32
	_ = v2629
	var v2630 int32
	_ = v2630
	var v2631 int32
	_ = v2631
	var v2634 int32
	_ = v2634
	var v2635 int32
	_ = v2635
	var v2637 int32
	_ = v2637
	var v2639 int32
	_ = v2639
	var v2645 int32
	_ = v2645
	var v2651 int32
	_ = v2651
	var v2655 int32
	_ = v2655
	var v2658 int32
	_ = v2658
	var v2660 int32
	_ = v2660
	var v2661 int32
	_ = v2661
	var v2662 int32
	_ = v2662
	var v2666 int32
	_ = v2666
	var v2670 int32
	_ = v2670
	var v2679 int32
	_ = v2679
	var v2688 int32
	_ = v2688
	var v2698 int32
	_ = v2698
	var v2707 int64
	_ = v2707
	var v2708 int32
	_ = v2708
	var v2712 int32
	_ = v2712
	var v2713 int32
	_ = v2713
	var v2723 int32
	_ = v2723
	var v2732 int64
	_ = v2732
	var v2733 int32
	_ = v2733
	var v2737 int32
	_ = v2737
	var v2740 int32
	_ = v2740
	var v2758 int32
	_ = v2758
	var v2761 int64
	_ = v2761
	var v2762 int32
	_ = v2762
	var v2763 int32
	_ = v2763
	var v2766 int32
	_ = v2766
	var v2768 int32
	_ = v2768
	var v2789 int32
	_ = v2789
	var v2794 int32
	_ = v2794
	var v2804 int32
	_ = v2804
	var v2818 int32
	_ = v2818
	var v2828 int32
	_ = v2828
	var v2841 int32
	_ = v2841
	var v2844 int32
	_ = v2844
	var v2854 int32
	_ = v2854
	var v2869 int32
	_ = v2869
	var v2873 int32
	_ = v2873
	var v2878 int32
	_ = v2878
	var v2879 int32
	_ = v2879
	var v2889 int32
	_ = v2889
	var v2902 int32
	_ = v2902
	var v2906 int32
	_ = v2906
	var v2908 int32
	_ = v2908
	var v2910 int32
	_ = v2910
	var v2911 int32
	_ = v2911
	var v2921 int32
	_ = v2921
	var v2934 int32
	_ = v2934
	var v2936 int32
	_ = v2936
	var v2937 int32
	_ = v2937
	var v2939 int32
	_ = v2939
	var v2943 int32
	_ = v2943
	var v2955 int32
	_ = v2955
	var v2957 int32
	_ = v2957
	var v2960 int32
	_ = v2960
	var v2964 int32
	_ = v2964
	var v2986 int32
	_ = v2986
	var v2990 int32
	_ = v2990
	var v2994 int32
	_ = v2994
	var v2997 int64
	_ = v2997
	var v2999 int32
	_ = v2999
	var v3001 int32
	_ = v3001
	var v3003 int32
	_ = v3003
	var v3006 int32
	_ = v3006
	var v3008 int32
	_ = v3008
	var v3009 int32
	_ = v3009
	var v3016 int32
	_ = v3016
	var v3039 int32
	_ = v3039
	var v3044 int32
	_ = v3044
	var v3046 int32
	_ = v3046
	var v3049 int32
	_ = v3049
	var v3059 int32
	_ = v3059
	var v3060 int32
	_ = v3060
	var v3061 int32
	_ = v3061
	var v3065 int32
	_ = v3065
	var v3068 int32
	_ = v3068
	var v3072 int32
	_ = v3072
	var v3074 int32
	_ = v3074
	var v3076 int32
	_ = v3076
	var v3086 int32
	_ = v3086
	var v3088 int64
	_ = v3088
	var v3091 int32
	_ = v3091
	var v3092 int32
	_ = v3092
	var v3094 int32
	_ = v3094
	var v3119 int32
	_ = v3119
	var v3121 int32
	_ = v3121
	var v3122 int32
	_ = v3122
	var v3131 int32
	_ = v3131
	var v3133 int32
	_ = v3133
	var v3139 int32
	_ = v3139
	var v3140 int32
	_ = v3140
	var v3143 int32
	_ = v3143
	var v3148 int32
	_ = v3148
	var v3150 int32
	_ = v3150
	var v3153 int32
	_ = v3153
	var v3154 int32
	_ = v3154
	var v3155 int32
	_ = v3155
	var v3158 int32
	_ = v3158
	var v3159 int32
	_ = v3159
	var v3161 int32
	_ = v3161
	var v3163 int32
	_ = v3163
	var v3169 int32
	_ = v3169
	var v3175 int32
	_ = v3175
	var v3179 int32
	_ = v3179
	var v3182 int32
	_ = v3182
	var v3184 int32
	_ = v3184
	var v3185 int32
	_ = v3185
	var v3186 int32
	_ = v3186
	var v3190 int32
	_ = v3190
	var v3194 int32
	_ = v3194
	var v3203 int32
	_ = v3203
	var v3213 int64
	_ = v3213
	var v3216 int32
	_ = v3216
	var v3217 int32
	_ = v3217
	var v3218 float64
	_ = v3218
	var v3247 int32
	_ = v3247
	var v3249 int32
	_ = v3249
	var v3251 int32
	_ = v3251
	var v3255 int32
	_ = v3255
	var v3256 int32
	_ = v3256
	var v3257 int32
	_ = v3257
	var v3261 int32
	_ = v3261
	var v3262 int32
	_ = v3262
	var v3267 int32
	_ = v3267
	var v3272 int32
	_ = v3272
	var v3273 int32
	_ = v3273
	var v3274 int32
	_ = v3274
	var v3276 int32
	_ = v3276
	var v3278 int32
	_ = v3278
	var v3281 int32
	_ = v3281
	var v3301 int64
	_ = v3301
	var v3302 int32
	_ = v3302
	var v3312 int32
	_ = v3312
	var v3313 int32
	_ = v3313
	var v3318 int32
	_ = v3318
	var v3346 int32
	_ = v3346
	var v3356 int32
	_ = v3356
	var v3359 int32
	_ = v3359
	var v3378 int32
	_ = v3378
	var v3380 int32
	_ = v3380
	var v3381 int32
	_ = v3381
	var v3385 int32
	_ = v3385
	var v3392 int32
	_ = v3392
	var v3397 int32
	_ = v3397
	var v3399 int32
	_ = v3399
	var v3400 int32
	_ = v3400
	var v3406 int32
	_ = v3406
	var v3431 int32
	_ = v3431
	var v3460 int32
	_ = v3460
	var v3462 int32
	_ = v3462
	var v3466 int32
	_ = v3466
	var v3470 int32
	_ = v3470
	var v3473 int64
	_ = v3473
	var v3499 int32
	_ = v3499
	var v3501 int32
	_ = v3501
	var v3512 int32
	_ = v3512
	v2 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(16)
	m.G0 = v26
	F__ZN10recv_sys_t15garbage_collectEv(m)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739296, 0, 8)))
	if v31 != int64(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.G0 = v3512 + int32(16)
	return
L4:
	;
	v3499 = F___pthread_mutex_lock(m, int32(18737152))
	mBase = m.M
	F__ZN10recv_sys_t5clearEv(m)
	mBase = m.M
	v3501 = m.ExcPending
	if v3501 != 0 {
		goto L1
	} else {
		goto L768
	}
L5:
	;
	if v3273 == int32(0) {
		goto L765
	} else {
		goto L766
	}
L6:
	;
	F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m)
	mBase = m.M
	v3462 = m.ExcPending
	if v3462 != 0 {
		goto L1
	} else {
		goto L763
	}
L7:
	;
	v35 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18739304, 0, 4))))
	F__ZN10recv_sys_t4trimE9page_id_ty(m, v35, v31)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L1
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619036, 0, 4)))
	if v251 != 0 {
		goto L24
	} else {
		goto L25
	}
L10:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547784, 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547780, 0, 4)))
	if v39 == v41 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739304, 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 56, 4)))
	v50 = base.I32_div_s(v39-v41, int32(208))
	if base.Ui32(int32(4)) <= base.Ui32(v50) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39-int32(184))), 0, 4)))
	v198 = v196 - v173 + v44
	v201 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4))))
	F__Z16os_file_truncatePKciyb(m, v192, v193, base.I64_extend_i32_u(v198)<<(uint(v201)%64))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L1
	} else {
		goto L23
	}
L13:
	;
	v56 = v50 & int32(-4)
	v58 = v41 + int32(648)
	v61 = v56
	v72, v72__h = 0x0, 0x0
	goto L16
L14:
	;
	v115 = v2
	v120 = v2
	goto L15
L15:
	;
	v141 = v120*int32(208) + v41 + int32(24)
	v142 = v50 - v120
	v144 = v115
	goto L20
L16:
	;
	v86 = int32(0)
	v97, v97__h = base.Simd_p_fx176(m, v58-int32(624), v58-int32(416), v58-int32(208), v58, v72, v72__h)
	v101 = v61 - int32(4)
	if v101 != 0 {
		v58 = v58 + int32(832)
		v61 = v101
		v72, v72__h = v97, v97__h
		goto L16
	} else {
		goto L18
	}
L17:
	;
	v104, v104__h = base.Simd_p_fx96(m, v97, v97__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v104, v104__h)
	v109 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v50 == v56 {
		v173 = v109
		goto L12
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	v115 = v109
	v120 = v56
	goto L15
L20:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v164 = v163 + v144
	v168 = v142 - int32(1)
	if v168 != 0 {
		v141 = v141 + int32(208)
		v142 = v168
		v144 = v164
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v173 = v164
	goto L12
L22:
	;
	goto L21
L23:
	;
	v205 = int32(18739396)
	v206 = F___pthread_mutex_lock(m, v205)
	mBase = m.M
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	v209 = int32(18739304)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739304, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 64, 4))) = v210
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 16, 4))) = v198
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547784, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215-int32(188))), 0, 4))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739304, 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739296, 0, 8))) = int64(0)
	v226 = F___pthread_mutex_unlock(m, v205)
	mBase = m.M
	goto L9
L24:
	;
	v259 = v251<<(uint(int32(4))%32) + int32(18737248)
	v262 = v251 - int32(1)
	goto L27
L25:
	;
	goto L26
L26:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737248, 0, 4)))
	if v340 == int32(0) {
		v2911 = l0
		v2921 = v26
		goto L36
	} else {
		goto L37
	}
L27:
	;
	v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 8)))
	if v281 == int64(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	v313 = v262 - int32(1)
	if v313 != int32(-1) {
		v259 = v259 - int32(16)
		v262 = v313
		goto L27
	} else {
		goto L35
	}
L30:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	F__ZN10recv_sys_t4trimE9page_id_ty(m, base.I64_extend_i32_u(v262+v285)<<(uint(int64(32))%64), v281)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	v295 = F__Z13fil_space_getj(m, v262+v293)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	if v295 == int32(0) {
		goto L29
	} else {
		goto L33
	}
L33:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 52, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 4, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 8, 4)))
	v302 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 80, 4))))
	v304 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4))))
	F__Z16os_file_truncatePKciyb(m, v300, v301, v302<<(uint(v304)%64))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	goto L29
L35:
	;
	goto L28
L36:
	;
	if v2911 != 0 {
		goto L641
	} else {
		goto L642
	}
L37:
	;
	v347 = m.G0
	v349 = v347 - int32(16)
	m.G0 = v349
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 8))) = int64(0)
	v354 = int64(1000000000)
	v357 = F___wasi_clock_time_get(m, int32(0), v354, v349+int32(8))
	mBase = m.M
	v358 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 8)))
	v360 = base.I64_div_u_s(v358, v354)
	goto L40
L38:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737232, 0, 8))) = v360
	F__ZNK10recv_sys_t15report_progressEv(m)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L1
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	m.G0 = v349 + int32(16)
	goto L38
L42:
	;
	v369 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18737183, 0, 1))) = uint8(v369)
	v371 = m.G0
	v373 = v371 - int32(16)
	m.G0 = v373
	goto L44
L43:
	;
	v466 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v466
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737240, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v466
	if v470 == int32(18737244) {
		v2879 = l0
		v2889 = v26
		goto L65
	} else {
		goto L66
	}
L44:
	;
	v376 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v379 = int32(18739480)
	goto L47
L46:
	;
	m.ExcPending = 0
	m.G0 = v373
	F__ZSt9terminatev(m)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L1
	} else {
		goto L64
	}
L47:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 4)))
	if v401 == int32(18739480) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v405 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	m.G0 = v373 + int32(16)
	goto L43
L50:
	;
	goto L51
L51:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 64, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 48, 4)))
	if base.Ui32(v409) <= base.Ui32(v410) {
		v379 = v401
		goto L47
	} else {
		goto L52
	}
L52:
	;
	v413 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v401, int32(76), 4)))))
	if v413&int32(536870912) != 0 {
		v379 = v401
		goto L47
	} else {
		goto L53
	}
L53:
	;
	v420 = base.AtomicRmwAdd32(m, v401, int32(76), int32(1))
	goto L54
L54:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 40, 4)))
	v447 = F__ZL27fil_space_extend_must_retryP11fil_space_tP10fil_node_tjPb(m, v401-int32(16), v444, v409, v373+int32(15))
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L46
	} else {
		goto L56
	}
L55:
	;
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 15, 1))))
	if v451 != 0 {
		goto L60
	} else {
		goto L61
	}
L56:
	;
	if v447 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v450 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	goto L54
L58:
	;
	goto L59
L59:
	;
	goto L55
L60:
	;
	v454 = base.AtomicRmwSub32(m, v401, int32(76), int32(1))
	v379 = v401
	goto L47
L61:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8465871), int32(8704066), int32(1328))
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L46
	} else {
		goto L63
	}
L63:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L65:
	;
	v2902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2889)), 8, 4)))
	if v2902 == int32(0) {
		v2911 = v2879
		v2921 = v2889
		goto L36
	} else {
		goto L637
	}
L66:
	;
	v476 = l0
	v486 = v26
	goto L67
L67:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 4)))
	if v499 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	v2873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2854)), 12, 4)))
	if v2873 == int32(0) {
		v2879 = v2844
		v2889 = v2854
		goto L65
	} else {
		goto L636
	}
L69:
	;
	if v476 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L70:
	;
	goto L71
L71:
	;
	v644 = v476
	v654 = v486
	goto L125
L72:
	;
	v639 = F___pthread_mutex_lock(m, int32(18737152))
	mBase = m.M
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737240, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = v642
	goto L71
L73:
	;
	F__ZN10recv_sys_t13wait_for_poolEm(m, int32(1))
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L1
	} else {
		goto L95
	}
L74:
	;
	goto L77
L75:
	;
	goto L76
L76:
	;
	F__ZN10recv_sys_t13wait_for_poolEm(m, int32(1))
	mBase = m.M
	v542 = m.ExcPending
	if v542 != 0 {
		goto L1
	} else {
		goto L93
	}
L77:
	;
	v504 = int32(27744040)
	goto L81
L80:
	;
	goto L73
L81:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v516 = int32(1)
	v520 = v515 & int32(2147483647)
	if v520 != v516 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	if v527 != 0 {
		goto L90
	} else {
		goto L91
	}
L83:
	;
	v523 = v515 - v516
	goto L85
L84:
	;
	v523 = int32(0)
	goto L85
L85:
	;
	if v520 != int32(2147483647) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v527 = v523
	goto L88
L87:
	;
	v527 = int32(0)
	goto L88
L88:
	;
	v529 = base.AtomicRmwCmpxchg32(m, v504, int32(0), v515, v527)
	if v529 != v515 {
		goto L81
	} else {
		goto L89
	}
L89:
	;
	goto L82
L90:
	;
	goto L80
L91:
	;
	v531 = int32(0)
	if base.B2i32(v514 == v531)&base.B2i32(v531 <= v515) != 0 {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	F___wasilibc_futex_wake_wasix(m, v504, v520)
	mBase = m.M
	goto L90
L93:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737240, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = v545
	v548 = F___pthread_mutex_unlock(m, int32(18737152))
	mBase = m.M
	v550 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(0))
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L1
	} else {
		goto L94
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 4))) = v550
	goto L72
L95:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737240, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = v558
	v561 = F___pthread_mutex_unlock(m, int32(18737152))
	mBase = m.M
	v563 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(0))
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L1
	} else {
		goto L96
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 4))) = v563
	goto L97
L97:
	;
	v566 = int32(27744040)
	v569 = F___pthread_rwlock_trywrlock(m, v566)
	mBase = m.M
	if v569 != int32(10) {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	goto L72
L100:
	;
	goto L98
L101:
	;
	goto L100
L102:
	;
	v574 = int32(-100)
	goto L103
L103:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v576 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v589 = F___pthread_rwlock_trywrlock(m, v566)
	mBase = m.M
	if v589 != int32(10) {
		goto L101
	} else {
		goto L111
	}
L105:
	;
	goto L104
L106:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v579 != 0 {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v580 = base.AtomicFence(m)
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v581 == int32(0) {
		goto L105
	} else {
		goto L108
	}
L108:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v584 != 0 {
		goto L105
	} else {
		goto L109
	}
L109:
	;
	v585 = base.AtomicFence(m)
	v587 = v574 + int32(2)
	if v587 != 0 {
		v574 = v587
		goto L103
	} else {
		goto L110
	}
L110:
	;
	goto L105
L111:
	;
	goto L112
L112:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v595 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	goto L101
L114:
	;
	v629 = F___pthread_rwlock_trywrlock(m, v566)
	mBase = m.M
	if v629 == int32(10) {
		goto L112
	} else {
		goto L124
	}
L115:
	;
	goto L116
L116:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v605 = base.AtomicRmwCmpxchg32(m, v566, int32(4), v601, v601+int32(1))
	if v601 != v605 {
		goto L116
	} else {
		goto L118
	}
L117:
	;
	v608 = v595 | int32(-2147483648)
	v610 = base.AtomicRmwCmpxchg32(m, v566, int32(0), v595, v608)
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v612 = F___timedwait(m, v566, v608)
	mBase = m.M
	goto L119
L118:
	;
	goto L117
L119:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v620 = base.AtomicRmwCmpxchg32(m, v566, int32(4), v616, v616-int32(1))
	if v616 != v620 {
		goto L119
	} else {
		goto L121
	}
L120:
	;
	if v612 == int32(0) {
		goto L114
	} else {
		goto L122
	}
L121:
	;
	goto L120
L122:
	;
	if v612 != int32(27) {
		goto L101
	} else {
		goto L123
	}
L123:
	;
	goto L114
L124:
	;
	goto L113
L125:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	if v668 != int32(18737244) {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	v2869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737240, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = v2869
	if v2869 != int32(18737244) {
		v476 = v2844
		v486 = v2854
		goto L67
	} else {
		goto L635
	}
L127:
	;
	v672 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18737181, 0, 1))))
	if v672 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L128:
	;
	v2844 = v644
	v2854 = v654
	goto L129
L129:
	;
	goto L126
L130:
	;
	v697 = v654 + int32(12)
	v699 = v654 + int32(8)
	v700 = int32(0)
	v702 = m.G0
	v703 = int32(18740096)
	v704 = F___pthread_mutex_lock(m, v703)
	mBase = m.M
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	v710 = F___pthread_mutex_unlock(m, v703)
	mBase = m.M
	v711 = int64(-1)
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	v714 = int32(18737244)
	if v713 == v714 {
		goto L142
	} else {
		goto L143
	}
L131:
	;
	v676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18737180, 0, 1))))
	if v676 != int32(1) {
		goto L130
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 12, 4)))
	if v679 != 0 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	goto L133
L135:
	;
	v682 = base.AtomicRmwSub32(m, v679, int32(92), int32(1))
	goto L137
L136:
	;
	goto L137
L137:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 8, 4)))
	if v683 == int32(0) {
		v3512 = v654
		goto L3
	} else {
		goto L138
	}
L138:
	;
	v687 = F___pthread_mutex_unlock(m, int32(18737152))
	mBase = m.M
	v689 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, v683)
	mBase = m.M
	v691 = m.ExcPending
	if v691 != 0 {
		goto L1
	} else {
		goto L139
	}
L139:
	;
	v693 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	v695 = F___pthread_mutex_lock(m, int32(18737152))
	mBase = m.M
	v3512 = v654
	goto L3
L140:
	;
	if v2841 == int32(0) {
		v644 = v2818
		v654 = v2828
		goto L125
	} else {
		goto L634
	}
L141:
	;
	if v644 == int32(0) {
		goto L391
	} else {
		goto L392
	}
L142:
	;
	v1621 = int32(-1)
	v1628 = int32(18737244)
	v1630 = v700
	v1635 = v711
	goto L141
L143:
	;
	v716 = v706 + v708
	if v716 == int32(0) {
		goto L142
	} else {
		goto L144
	}
L144:
	;
	v719 = int32(256)
	if base.Ui32(v719) <= base.Ui32(v716) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v722 = v719
	goto L147
L146:
	;
	v722 = v716
	goto L147
L147:
	;
	v725 = int32(-1)
	v726 = v713
	v736 = int32(18737244)
	v738 = v700
	v743 = v711
	goto L148
L148:
	;
	v748 = base.AtomicLoad32_8u(m, v726, int32(24))
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	if v748 != 0 {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	v1621 = v1516
	v1628 = v1523
	v1630 = v1525
	v1635 = v1530
	goto L141
L150:
	;
	v1534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 4, 4)))
	if v1534 != 0 {
		goto L380
	} else {
		goto L381
	}
L151:
	;
	v1513 = v750
	v1516 = v725
	v1523 = v736
	v1525 = v738
	v1530 = v743
	goto L150
L152:
	;
	goto L153
L153:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 4)))
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 20, 4)))
	if v752 == v725 {
		goto L159
	} else {
		goto L160
	}
L154:
	;
	v1506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	if v738 != 0 {
		goto L376
	} else {
		goto L377
	}
L155:
	;
	F__ZNSt3__25mutex6unlockEv(m, v1297)
	mBase = m.M
	v1481 = m.ExcPending
	if v1481 != 0 {
		goto L1
	} else {
		goto L375
	}
L156:
	;
	v1450 = int32(18737252)
	v1451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	v1452 = int32(255)
	base.AtomicStore32_8(m, v1451, int32(24), v1452)
	v1456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	v1513 = v1456
	v1516 = v1432
	v1523 = v736
	v1525 = v738
	v1530 = v743
	goto L150
L157:
	;
	v1294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	v1295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294)), 16, 4)))
	goto L344
L158:
	;
	if v1252 == int32(0) {
		v1432 = v1250
		goto L156
	} else {
		goto L343
	}
L159:
	;
	v1250 = v725
	v1252 = v751
	goto L158
L160:
	;
	goto L161
L161:
	;
	if v751 != 0 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v756 = base.AtomicRmwSub32(m, v751, int32(92), int32(1))
	goto L164
L163:
	;
	goto L164
L164:
	;
	v757 = F__ZN11fil_space_t3getEj(m, v752)
	mBase = m.M
	v758 = m.ExcPending
	if v758 != 0 {
		goto L1
	} else {
		goto L165
	}
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 4))) = v757
	if v757 != 0 {
		v1275 = v752
		v1277 = v757
		goto L157
	} else {
		goto L166
	}
L166:
	;
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616644, 0, 4)))
	if v761 == int32(0) {
		v1432 = v752
		goto L156
	} else {
		goto L167
	}
L167:
	;
	v766 = int32(27616644)
	v767 = v761
	goto L168
L168:
	;
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 16, 4)))
	v789 = base.B2i32(base.Ui32(v788) < base.Ui32(v752))
	if base.Ui32(v788) < base.Ui32(v752) {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	if v790 == int32(27616644) {
		v1432 = v752
		goto L156
	} else {
		goto L177
	}
L170:
	;
	v790 = v766
	goto L172
L171:
	;
	v790 = v767
	goto L172
L172:
	;
	if base.Ui32(v788) < base.Ui32(v752) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v793 = int32(4)
	goto L175
L174:
	;
	v793 = int32(0)
	goto L175
L175:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767+v793)), 0, 4)))
	if v795 != 0 {
		v766 = v790
		v767 = v795
		goto L168
	} else {
		goto L176
	}
L176:
	;
	goto L169
L177:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 16, 4)))
	if base.Ui32(v752) < base.Ui32(v798) {
		v1432 = v752
		goto L156
	} else {
		goto L178
	}
L178:
	;
	v800 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 32, 1))))
	if v800 != 0 {
		v1432 = v752
		goto L156
	} else {
		goto L179
	}
L179:
	;
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 4)))
	if v802 == int32(0) {
		v2818 = v644
		v2828 = v654
		v2841 = int32(1)
		goto L140
	} else {
		goto L180
	}
L180:
	;
	v808 = F__ZN10recv_sys_t16recover_deferredERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEERKNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEERP11buf_block_t(m, int32(18737252), v790+int32(20), v699)
	mBase = m.M
	v809 = m.ExcPending
	if v809 != 0 {
		goto L1
	} else {
		goto L181
	}
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 4))) = v808
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 4, 4)))
	if v811 != 0 {
		goto L183
	} else {
		goto L184
	}
L182:
	;
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616640, 0, 4)))
	if v790 == v886 {
		goto L192
	} else {
		goto L193
	}
L183:
	;
	v815 = v811
	goto L186
L184:
	;
	goto L185
L185:
	;
	v838 = v790
	goto L189
L186:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 0, 4)))
	if v835 != 0 {
		v815 = v835
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v864 = v815
	goto L182
L189:
	;
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 8, 4)))
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 0, 4)))
	if v838 != v860 {
		v838 = v859
		goto L189
	} else {
		goto L191
	}
L190:
	;
	v864 = v859
	goto L182
L191:
	;
	goto L190
L192:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616640, 0, 4))) = v864
	goto L194
L193:
	;
	goto L194
L194:
	;
	v890 = int32(27616648)
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616648, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616648, 0, 4))) = v892 - int32(1)
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616644, 0, 4)))
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 0, 4)))
	if v904 != 0 {
		goto L198
	} else {
		goto L199
	}
L195:
	;
	v1210 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 31, 1))))
	if v1210 < int32(0) {
		goto L329
	} else {
		goto L330
	}
L196:
	;
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 0, 4)))
	if v949 == v942 {
		goto L207
	} else {
		goto L208
	}
L197:
	;
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v931)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v933)), 8, 4))) = v937
	v942 = v931
	v943 = v937
	v944 = v933
	v948 = int32(0)
	goto L196
L198:
	;
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 4, 4)))
	if v905 == int32(0) {
		v931 = v790
		v933 = v904
		goto L197
	} else {
		goto L201
	}
L199:
	;
	v919 = v790
	goto L200
L200:
	;
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 4, 4)))
	if v925 != 0 {
		v931 = v919
		v933 = v925
		goto L197
	} else {
		goto L205
	}
L201:
	;
	v911 = v905
	goto L202
L202:
	;
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 0, 4)))
	if v916 != 0 {
		v911 = v916
		goto L202
	} else {
		goto L204
	}
L203:
	;
	v919 = v911
	goto L200
L204:
	;
	goto L203
L205:
	;
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 8, 4)))
	v942 = v919
	v943 = v926
	v944 = int32(0)
	v948 = int32(1)
	goto L196
L206:
	;
	v961 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 12, 1))))
	if v790 != v942 {
		goto L213
	} else {
		goto L214
	}
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 0, 4))) = v944
	if v897 == v942 {
		goto L210
	} else {
		goto L211
	}
L208:
	;
	goto L209
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 4, 4))) = v944
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 8, 4)))
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 0, 4)))
	v959 = v897
	v960 = v958
	goto L206
L210:
	;
	v959 = v944
	v960 = int32(0)
	goto L206
L211:
	;
	goto L212
L212:
	;
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 8, 4)))
	v955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 4, 4)))
	v959 = v897
	v960 = v955
	goto L206
L213:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 8, 4))) = v963
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 0, 4)))
	if v965 == v790 {
		goto L217
	} else {
		goto L218
	}
L214:
	;
	v979 = v959
	goto L215
L215:
	;
	if v979 == int32(0) {
		goto L226
	} else {
		goto L227
	}
L216:
	;
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 0, 4))) = v969
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 8, 4))) = v942
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 4, 4))) = v972
	if v972 != 0 {
		goto L220
	} else {
		goto L221
	}
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 0, 4))) = v942
	goto L216
L218:
	;
	goto L219
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 4, 4))) = v942
	goto L216
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 8, 4))) = v942
	goto L222
L221:
	;
	goto L222
L222:
	;
	v975 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 12, 1))) = uint8(v975)
	if v959 == v790 {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v978 = v942
	goto L225
L224:
	;
	v978 = v959
	goto L225
L225:
	;
	v979 = v978
	goto L215
L226:
	;
	goto L195
L227:
	;
	if v961&int32(1) == int32(0) {
		goto L226
	} else {
		goto L228
	}
L228:
	;
	if v948 != 0 {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v987 = v979
	v990 = v960
	goto L232
L230:
	;
	goto L231
L231:
	;
	v1200 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 12, 1))) = uint8(v1200)
	goto L226
L232:
	;
	v995 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 12, 1))))
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 8, 4)))
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 0, 4)))
	if v997 != v990 {
		goto L235
	} else {
		goto L236
	}
L234:
	;
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1190)), 8, 4)))
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 0, 4)))
	if v1190 == v1195 {
		goto L326
	} else {
		goto L327
	}
L235:
	;
	if v995&int32(1) == int32(0) {
		goto L238
	} else {
		goto L239
	}
L236:
	;
	goto L237
L237:
	;
	if v995&int32(1) == int32(0) {
		goto L283
	} else {
		goto L284
	}
L238:
	;
	v1003 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 12, 1))) = uint8(v1003)
	v1005 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 12, 1))) = uint8(v1005)
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 8, 4)))
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1007)), 4, 4)))
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1008)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1007)), 4, 4))) = v1009
	if v1009 != 0 {
		goto L241
	} else {
		goto L242
	}
L239:
	;
	v1024 = v987
	v1027 = v990
	goto L240
L240:
	;
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 0, 4)))
	if v1029 != 0 {
		goto L255
	} else {
		goto L256
	}
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 8, 4))) = v1007
	goto L243
L242:
	;
	goto L243
L243:
	;
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1007)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1008)), 8, 4))) = v1012
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 0, 4)))
	if v1014 == v1007 {
		goto L245
	} else {
		goto L246
	}
L244:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1008)), 0, 4))) = v1007
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1007)), 8, 4))) = v1008
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 0, 4)))
	if v987 == v1020 {
		goto L248
	} else {
		goto L249
	}
L245:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 0, 4))) = v1008
	goto L244
L246:
	;
	goto L247
L247:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 4, 4))) = v1008
	goto L244
L248:
	;
	v1022 = v990
	goto L250
L249:
	;
	v1022 = v987
	goto L250
L250:
	;
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 4, 4)))
	v1024 = v1022
	v1027 = v1023
	goto L240
L251:
	;
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 8, 4)))
	v1072 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 12, 1))) = uint8(v1072)
	v1074 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 12, 1))) = uint8(v1074)
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 12, 1))) = uint8(v1074)
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 8, 4)))
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 4, 4)))
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1080)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 4, 4))) = v1081
	if v1081 != 0 {
		goto L276
	} else {
		goto L277
	}
L252:
	;
	v1052 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 12, 1))) = uint8(v1052)
	v1054 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 12, 1))) = uint8(v1054)
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 0, 4)))
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 0, 4))) = v1057
	if v1057 != 0 {
		goto L269
	} else {
		goto L270
	}
L253:
	;
	v1048 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 12, 1))))
	if v1048 == int32(1) {
		goto L252
	} else {
		goto L268
	}
L254:
	;
	v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 4, 4)))
	if v1044 == int32(0) {
		goto L252
	} else {
		goto L267
	}
L255:
	;
	v1030 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 12, 1))))
	if v1030 != int32(1) {
		goto L254
	} else {
		goto L258
	}
L256:
	;
	goto L257
L257:
	;
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 4, 4)))
	if v1033 != 0 {
		goto L259
	} else {
		goto L260
	}
L258:
	;
	goto L257
L259:
	;
	v1034 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 12, 1))))
	if v1034 != int32(1) {
		v1047 = v1033
		goto L253
	} else {
		goto L262
	}
L260:
	;
	goto L261
L261:
	;
	v1037 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 12, 1))) = uint8(v1037)
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 8, 4)))
	if v1024 != v1039 {
		goto L263
	} else {
		goto L264
	}
L262:
	;
	goto L261
L263:
	;
	v1041 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1039)), 12, 1))))
	if v1041 != 0 {
		v1187 = v1024
		v1190 = v1039
		goto L234
	} else {
		goto L266
	}
L264:
	;
	goto L265
L265:
	;
	v1042 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1039)), 12, 1))) = uint8(v1042)
	goto L195
L266:
	;
	goto L265
L267:
	;
	v1047 = v1044
	goto L253
L268:
	;
	v1070 = v1027
	goto L251
L269:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 8, 4))) = v1027
	goto L271
L270:
	;
	goto L271
L271:
	;
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 8, 4))) = v1060
	v1062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 0, 4)))
	if v1062 == v1027 {
		goto L273
	} else {
		goto L274
	}
L272:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 4, 4))) = v1027
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 8, 4))) = v1056
	v1070 = v1056
	goto L251
L273:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 0, 4))) = v1056
	goto L272
L274:
	;
	goto L275
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 4, 4))) = v1056
	goto L272
L276:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 8, 4))) = v1079
	goto L278
L277:
	;
	goto L278
L278:
	;
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1080)), 8, 4))) = v1084
	v1086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 0, 4)))
	if v1086 == v1079 {
		goto L280
	} else {
		goto L281
	}
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1080)), 0, 4))) = v1079
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 8, 4))) = v1080
	goto L195
L280:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 0, 4))) = v1080
	goto L279
L281:
	;
	goto L282
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 4, 4))) = v1080
	goto L279
L283:
	;
	v1096 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 12, 1))) = uint8(v1096)
	v1098 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 12, 1))) = uint8(v1098)
	v1100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 8, 4)))
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 0, 4)))
	v1102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1101)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 0, 4))) = v1102
	if v1102 != 0 {
		goto L286
	} else {
		goto L287
	}
L284:
	;
	v1117 = v987
	v1120 = v990
	goto L285
L285:
	;
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 0, 4)))
	if v1122 == int32(0) {
		goto L297
	} else {
		goto L298
	}
L286:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102)), 8, 4))) = v1100
	goto L288
L287:
	;
	goto L288
L288:
	;
	v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1101)), 8, 4))) = v1105
	v1107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 0, 4)))
	if v1107 == v1100 {
		goto L290
	} else {
		goto L291
	}
L289:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1101)), 4, 4))) = v1100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 8, 4))) = v1101
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 4, 4)))
	if v987 == v1113 {
		goto L293
	} else {
		goto L294
	}
L290:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 0, 4))) = v1101
	goto L289
L291:
	;
	goto L292
L292:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 4, 4))) = v1101
	goto L289
L293:
	;
	v1115 = v990
	goto L295
L294:
	;
	v1115 = v987
	goto L295
L295:
	;
	v1116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1113)), 0, 4)))
	v1117 = v1115
	v1120 = v1116
	goto L285
L296:
	;
	v1166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1165)), 8, 4)))
	v1167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1166)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1165)), 12, 1))) = uint8(v1167)
	v1169 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1166)), 12, 1))) = uint8(v1169)
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1165)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171)), 12, 1))) = uint8(v1169)
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1165)), 8, 4)))
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 0, 4)))
	v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 0, 4))) = v1176
	if v1176 != 0 {
		goto L319
	} else {
		goto L320
	}
L297:
	;
	v1128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 4, 4)))
	if v1128 != 0 {
		goto L301
	} else {
		goto L302
	}
L298:
	;
	v1125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 12, 1))))
	if v1125 == int32(1) {
		goto L297
	} else {
		goto L299
	}
L299:
	;
	v1165 = v1120
	goto L296
L300:
	;
	if v1122 != 0 {
		goto L306
	} else {
		goto L307
	}
L301:
	;
	v1129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1128)), 12, 1))))
	if v1129 != int32(1) {
		goto L300
	} else {
		goto L304
	}
L302:
	;
	goto L303
L303:
	;
	v1132 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 12, 1))) = uint8(v1132)
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 8, 4)))
	v1135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134)), 12, 1))))
	if base.B2i32(v1135 == int32(1))&base.B2i32(v1117 != v1134) != 0 {
		v1187 = v1117
		v1190 = v1134
		goto L234
	} else {
		goto L305
	}
L304:
	;
	goto L303
L305:
	;
	v1140 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134)), 12, 1))) = uint8(v1140)
	goto L195
L306:
	;
	v1142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 12, 1))))
	if v1142 != int32(1) {
		goto L309
	} else {
		goto L310
	}
L307:
	;
	v1146 = v1128
	goto L308
L308:
	;
	v1147 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 12, 1))) = uint8(v1147)
	v1149 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 12, 1))) = uint8(v1149)
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 4, 4)))
	v1152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 4, 4))) = v1152
	if v1152 != 0 {
		goto L312
	} else {
		goto L313
	}
L309:
	;
	v1165 = v1120
	goto L296
L310:
	;
	goto L311
L311:
	;
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 4, 4)))
	v1146 = v1145
	goto L308
L312:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 8, 4))) = v1120
	goto L314
L313:
	;
	goto L314
L314:
	;
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 8, 4))) = v1155
	v1157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 0, 4)))
	if v1157 == v1120 {
		goto L316
	} else {
		goto L317
	}
L315:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 0, 4))) = v1120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 8, 4))) = v1151
	v1165 = v1151
	goto L296
L316:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 0, 4))) = v1151
	goto L315
L317:
	;
	goto L318
L318:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 4, 4))) = v1151
	goto L315
L319:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 8, 4))) = v1174
	goto L321
L320:
	;
	goto L321
L321:
	;
	v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 8, 4))) = v1179
	v1181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179)), 0, 4)))
	if v1181 == v1174 {
		goto L323
	} else {
		goto L324
	}
L322:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 4, 4))) = v1174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 8, 4))) = v1175
	goto L195
L323:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179)), 0, 4))) = v1175
	goto L322
L324:
	;
	goto L325
L325:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179)), 4, 4))) = v1175
	goto L322
L326:
	;
	v1197 = int32(4)
	goto L328
L327:
	;
	v1197 = int32(0)
	goto L328
L328:
	;
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192+v1197)), 0, 4)))
	v987 = v1187
	v990 = v1199
	goto L232
L329:
	;
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 28, 4)))
	v1214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 20, 4)))
	if v1214 == int32(0) {
		goto L333
	} else {
		goto L334
	}
L330:
	;
	goto L331
L331:
	;
	if v790 == int32(0) {
		goto L337
	} else {
		goto L338
	}
L332:
	;
	goto L331
L333:
	;
	F_dlfree(m, v1214)
	mBase = m.M
	goto L332
L334:
	;
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1218 == int32(0) {
		goto L333
	} else {
		goto L335
	}
L335:
	;
	v1222 = F_malloc_usable_size(m, v1214)
	mBase = m.M
	v1225 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1222))
	goto L333
L336:
	;
	v1239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 4)))
	if v1239 != 0 {
		v1250 = v752
		v1252 = v1239
		goto L158
	} else {
		goto L340
	}
L337:
	;
	F_dlfree(m, v790)
	mBase = m.M
	goto L336
L338:
	;
	v1230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1230 == int32(0) {
		goto L337
	} else {
		goto L339
	}
L339:
	;
	v1234 = F_malloc_usable_size(m, v790)
	mBase = m.M
	v1237 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1234))
	goto L337
L340:
	;
	v1241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if v1241 != 0 {
		v1250 = v752
		v1252 = v1239
		goto L158
	} else {
		goto L341
	}
L341:
	;
	F__ZN10recv_sys_t14set_corrupt_fsEv(m)
	mBase = m.M
	v1243 = m.ExcPending
	if v1243 != 0 {
		goto L1
	} else {
		goto L342
	}
L342:
	;
	v2818 = v644
	v2828 = v654
	v2841 = int32(0)
	goto L140
L343:
	;
	v1275 = v1250
	v1277 = v1252
	goto L157
L344:
	;
	v1297 = v1277 + int32(140)
	F__ZNSt3__25mutex4lockEv(m, v1297)
	mBase = m.M
	v1299 = m.ExcPending
	if v1299 != 0 {
		goto L346
	} else {
		goto L347
	}
L345:
	;
	v1307 = v1277 + int32(168)
	v1308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1277)), 168, 4)))
	if v1308 != 0 {
		goto L350
	} else {
		goto L351
	}
L346:
	;
	m.ExcPending = 0
	m.G0 = v702
	F__ZSt9terminatev(m)
	mBase = m.M
	v1305 = m.ExcPending
	if v1305 != 0 {
		goto L1
	} else {
		goto L348
	}
L347:
	;
	goto L345
L348:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L349:
	;
	v1420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 16, 4)))
	if base.Ui32(v1295) < base.Ui32(v1420) {
		goto L155
	} else {
		goto L371
	}
L350:
	;
	v1310 = v1307
	v1311 = v1308
	goto L353
L351:
	;
	goto L352
L352:
	;
	v1368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1277)), 172, 4)))
	if v1368 == int32(0) {
		goto L155
	} else {
		goto L367
	}
L353:
	;
	v1332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311)), 16, 4)))
	v1333 = base.B2i32(base.Ui32(v1332) < base.Ui32(v1295))
	if base.Ui32(v1332) < base.Ui32(v1295) {
		goto L355
	} else {
		goto L356
	}
L354:
	;
	if v1334 != v1307 {
		v1398 = v1334
		goto L349
	} else {
		goto L362
	}
L355:
	;
	v1334 = v1310
	goto L357
L356:
	;
	v1334 = v1311
	goto L357
L357:
	;
	if base.Ui32(v1332) < base.Ui32(v1295) {
		goto L358
	} else {
		goto L359
	}
L358:
	;
	v1337 = int32(4)
	goto L360
L359:
	;
	v1337 = int32(0)
	goto L360
L360:
	;
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311+v1337)), 0, 4)))
	if v1339 != 0 {
		v1310 = v1334
		v1311 = v1339
		goto L353
	} else {
		goto L361
	}
L361:
	;
	goto L354
L362:
	;
	v1341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1277)), 172, 4)))
	if v1341 == int32(0) {
		goto L155
	} else {
		goto L363
	}
L363:
	;
	v1348 = v1308
	goto L364
L364:
	;
	v1367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1348)), 4, 4)))
	if v1367 != 0 {
		v1348 = v1367
		goto L364
	} else {
		goto L366
	}
L365:
	;
	v1398 = v1348
	goto L349
L366:
	;
	goto L365
L367:
	;
	v1372 = v1307
	goto L368
L368:
	;
	v1394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 8, 4)))
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 0, 4)))
	if v1372 == v1395 {
		v1372 = v1394
		goto L368
	} else {
		goto L370
	}
L369:
	;
	v1398 = v1394
	goto L349
L370:
	;
	goto L369
L371:
	;
	v1422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 20, 4)))
	if base.Ui32(v1422) < base.Ui32(v1295) {
		goto L155
	} else {
		goto L372
	}
L372:
	;
	F__ZNSt3__25mutex6unlockEv(m, v1297)
	mBase = m.M
	v1425 = m.ExcPending
	if v1425 != 0 {
		goto L1
	} else {
		goto L373
	}
L373:
	;
	if v1398 == v1307 {
		goto L154
	} else {
		goto L374
	}
L374:
	;
	v1432 = v1275
	goto L156
L375:
	;
	goto L154
L376:
	;
	v1513 = v1506
	v1516 = v1275
	v1523 = v736
	v1525 = v738 + int32(1)
	v1530 = v743
	goto L150
L377:
	;
	goto L378
L378:
	;
	v1509 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1506)), 16, 8)))
	v1513 = v1506
	v1516 = v1275
	v1523 = v1506
	v1525 = int32(1)
	v1530 = v1509
	goto L150
L379:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = v1587
	if v1587 == int32(18737244) {
		v1621 = v1516
		v1628 = v1523
		v1630 = v1525
		v1635 = v1530
		goto L141
	} else {
		goto L389
	}
L380:
	;
	v1536 = v1534
	goto L383
L381:
	;
	goto L382
L382:
	;
	v1561 = v1513
	goto L386
L383:
	;
	v1558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1536)), 0, 4)))
	if v1558 != 0 {
		v1536 = v1558
		goto L383
	} else {
		goto L385
	}
L385:
	;
	v1587 = v1536
	goto L379
L386:
	;
	v1582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1561)), 8, 4)))
	v1583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1582)), 0, 4)))
	if v1561 != v1583 {
		v1561 = v1582
		goto L386
	} else {
		goto L388
	}
L387:
	;
	v1587 = v1582
	goto L379
L388:
	;
	goto L387
L389:
	;
	if base.Ui32(v1525) < base.Ui32(v722) {
		v725 = v1516
		v726 = v1587
		v736 = v1523
		v738 = v1525
		v743 = v1530
		goto L148
	} else {
		goto L390
	}
L390:
	;
	goto L149
L391:
	;
	goto L394
L392:
	;
	goto L393
L393:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = v1628
	v1682 = m.G0
	v1684 = v1682 - int32(16)
	m.G0 = v1684
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1684)), 8, 8))) = int64(0)
	v1689 = int64(1000000000)
	v1692 = F___wasi_clock_time_get(m, int32(0), v1689, v1684+int32(8))
	mBase = m.M
	v1693 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1684)), 8, 8)))
	v1695 = base.I64_div_u_s(v1693, v1689)
	goto L412
L394:
	;
	v1641 = int32(27744040)
	goto L398
L395:
	;
	goto L393
L397:
	;
	goto L395
L398:
	;
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v1652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v1653 = int32(1)
	v1657 = v1652 & int32(2147483647)
	if v1657 != v1653 {
		goto L400
	} else {
		goto L401
	}
L399:
	;
	if v1664 != 0 {
		goto L407
	} else {
		goto L408
	}
L400:
	;
	v1660 = v1652 - v1653
	goto L402
L401:
	;
	v1660 = int32(0)
	goto L402
L402:
	;
	if v1657 != int32(2147483647) {
		goto L403
	} else {
		goto L404
	}
L403:
	;
	v1664 = v1660
	goto L405
L404:
	;
	v1664 = int32(0)
	goto L405
L405:
	;
	v1666 = base.AtomicRmwCmpxchg32(m, v1641, int32(0), v1652, v1664)
	if v1666 != v1652 {
		goto L398
	} else {
		goto L406
	}
L406:
	;
	goto L399
L407:
	;
	goto L397
L408:
	;
	v1668 = int32(0)
	if base.B2i32(v1651 == v1668)&base.B2i32(v1668 <= v1652) != 0 {
		goto L407
	} else {
		goto L409
	}
L409:
	;
	F___wasilibc_futex_wake_wasix(m, v1641, v1657)
	mBase = m.M
	goto L407
L410:
	;
	v1701 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737232, 0, 8)))
	if int64(15) <= v1695-v1701 {
		goto L414
	} else {
		goto L415
	}
L412:
	;
	goto L413
L413:
	;
	m.G0 = v1684 + int32(16)
	goto L410
L414:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737232, 0, 8))) = v1695
	F__ZNK10recv_sys_t15report_progressEv(m)
	mBase = m.M
	v1708 = m.ExcPending
	if v1708 != 0 {
		goto L1
	} else {
		goto L417
	}
L415:
	;
	goto L416
L416:
	;
	if v1630 != 0 {
		goto L423
	} else {
		goto L424
	}
L417:
	;
	goto L416
L418:
	;
	v2818 = v2794
	v2828 = v2804
	v2841 = int32(0)
	goto L140
L419:
	;
	v2737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737244, 0, 4)))
	if v2737 != 0 {
		goto L622
	} else {
		goto L623
	}
L420:
	;
	v2712 = F___pthread_mutex_lock(m, int32(18737152))
	mBase = m.M
	v2713 = v2688
	v2723 = v2698
	v2732 = v2707
	v2733 = v2708
	goto L419
L421:
	;
	goto L594
L422:
	;
	v2592 = F___pthread_mutex_unlock(m, int32(18737152))
	mBase = m.M
	v2593 = v644
	v2603 = v654
	v2612 = v1635
	v2613 = v714
	goto L421
L423:
	;
	v1709 = int32(18740096)
	v1710 = F___pthread_mutex_lock(m, v1709)
	mBase = m.M
	v1712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	v1714 = F___pthread_mutex_unlock(m, v1709)
	mBase = m.M
	if base.Ui32(v1712) < base.Ui32(v1630) {
		goto L427
	} else {
		goto L428
	}
L424:
	;
	goto L425
L425:
	;
	F__ZN10recv_sys_t13wait_for_poolEm(m, int32(0))
	mBase = m.M
	v2567 = m.ExcPending
	if v2567 != 0 {
		goto L1
	} else {
		goto L592
	}
L426:
	;
	if v1781 != int32(18737244) {
		goto L443
	} else {
		goto L444
	}
L427:
	;
	F__ZN10recv_sys_t13wait_for_poolEm(m, v1630)
	mBase = m.M
	v1717 = m.ExcPending
	if v1717 != 0 {
		goto L1
	} else {
		goto L430
	}
L428:
	;
	goto L429
L429:
	;
	v1778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	v1781 = v1778
	goto L426
L430:
	;
	v1718 = int32(18737244)
	v1720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737244, 0, 4)))
	if v1720 != 0 {
		goto L431
	} else {
		goto L432
	}
L431:
	;
	v1722 = v1720
	v1723 = v1718
	goto L434
L432:
	;
	v1754 = v1718
	goto L433
L433:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = v1754
	v1781 = v1754
	goto L426
L434:
	;
	v1744 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722)), 16, 8)))
	v1745 = base.B2i32(base.Ui64(v1744) < base.Ui64(v1635))
	if base.Ui64(v1744) < base.Ui64(v1635) {
		goto L436
	} else {
		goto L437
	}
L435:
	;
	v1754 = v1746
	goto L433
L436:
	;
	v1746 = v1723
	goto L438
L437:
	;
	v1746 = v1722
	goto L438
L438:
	;
	if base.Ui64(v1744) < base.Ui64(v1635) {
		goto L439
	} else {
		goto L440
	}
L439:
	;
	v1749 = int32(4)
	goto L441
L440:
	;
	v1749 = int32(0)
	goto L441
L441:
	;
	v1751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722+v1749)), 0, 4)))
	if v1751 != 0 {
		v1722 = v1751
		v1723 = v1746
		goto L434
	} else {
		goto L442
	}
L442:
	;
	goto L435
L443:
	;
	v1806 = v1781
	v1809 = v1621
	v1818 = v1630
	goto L446
L444:
	;
	goto L445
L445:
	;
	if v644 == int32(0) {
		goto L422
	} else {
		goto L591
	}
L446:
	;
	v1828 = base.AtomicLoad32_8u(m, v1806, int32(24))
	if v1828 != 0 {
		goto L453
	} else {
		goto L454
	}
L447:
	;
	goto L445
L448:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = v2515
	if v2515 != int32(18737244) {
		v1806 = v2515
		v1809 = v2522
		v1818 = v2527
		goto L446
	} else {
		goto L590
	}
L449:
	;
	v2489 = v2072
	goto L587
L450:
	;
	v2149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	v2150 = int32(1)
	v2151 = int32(24)
	base.AtomicStore32_8(m, v2149, v2151, v2150)
	v2156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2149)), 25, 1))))
	if v2156 == v2150 {
		goto L517
	} else {
		goto L518
	}
L451:
	;
	F__ZNSt3__25mutex6unlockEv(m, v1889)
	mBase = m.M
	v2124 = m.ExcPending
	if v2124 != 0 {
		goto L1
	} else {
		goto L516
	}
L452:
	;
	v2072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	v2073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2072)), 4, 4)))
	if v2073 == int32(0) {
		goto L449
	} else {
		goto L512
	}
L453:
	;
	v2057 = v1809
	goto L452
L454:
	;
	goto L455
L455:
	;
	v1829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 4)))
	v1831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	v1832 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1831)), 16, 8)))
	v1835 = base.I32_wrap_i64(int64(base.Ui64(v1832) >> (uint(int64(32)) % 64)))
	if v1835 == v1809 {
		goto L457
	} else {
		goto L458
	}
L456:
	;
	if v1843 == int32(0) {
		goto L465
	} else {
		goto L466
	}
L457:
	;
	v1843 = v1829
	v1844 = v1809
	goto L456
L458:
	;
	goto L459
L459:
	;
	if v1829 != 0 {
		goto L460
	} else {
		goto L461
	}
L460:
	;
	v1839 = base.AtomicRmwSub32(m, v1829, int32(92), int32(1))
	goto L462
L461:
	;
	goto L462
L462:
	;
	v1840 = F__ZN11fil_space_t3getEj(m, v1835)
	mBase = m.M
	v1841 = m.ExcPending
	if v1841 != 0 {
		goto L1
	} else {
		goto L463
	}
L463:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 4))) = v1840
	v1843 = v1840
	v1844 = v1835
	goto L456
L464:
	;
	v2044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
	v2045 = int32(255)
	base.AtomicStore32_8(m, v2044, int32(24), v2045)
	v2057 = v1844
	goto L452
L465:
	;
	v1848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616644, 0, 4)))
	if v1848 == int32(0) {
		goto L464
	} else {
		goto L468
	}
L466:
	;
	goto L467
L467:
	;
	goto L481
L468:
	;
	v1853 = int32(27616644)
	v1854 = v1848
	goto L469
L469:
	;
	v1875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1854)), 16, 4)))
	v1876 = base.B2i32(base.Ui32(v1875) < base.Ui32(v1844))
	if base.Ui32(v1875) < base.Ui32(v1844) {
		goto L471
	} else {
		goto L472
	}
L470:
	;
	if v1877 == int32(27616644) {
		goto L464
	} else {
		goto L478
	}
L471:
	;
	v1877 = v1853
	goto L473
L472:
	;
	v1877 = v1854
	goto L473
L473:
	;
	if base.Ui32(v1875) < base.Ui32(v1844) {
		goto L474
	} else {
		goto L475
	}
L474:
	;
	v1880 = int32(4)
	goto L476
L475:
	;
	v1880 = int32(0)
	goto L476
L476:
	;
	v1882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1854+v1880)), 0, 4)))
	if v1882 != 0 {
		v1853 = v1877
		v1854 = v1882
		goto L469
	} else {
		goto L477
	}
L477:
	;
	goto L470
L478:
	;
	v1885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877)), 16, 4)))
	if base.Ui32(v1844) < base.Ui32(v1885) {
		goto L464
	} else {
		goto L479
	}
L479:
	;
	v1887 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877)), 32, 1))))
	if v1887 != 0 {
		goto L464
	} else {
		goto L480
	}
L480:
	;
	v2057 = v1844
	goto L452
L481:
	;
	v1889 = v1843 + int32(140)
	F__ZNSt3__25mutex4lockEv(m, v1889)
	mBase = m.M
	v1891 = m.ExcPending
	if v1891 != 0 {
		goto L483
	} else {
		goto L484
	}
L482:
	;
	v1898 = base.I32_wrap_i64(v1832)
	v1900 = v1843 + int32(168)
	v1901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1843)), 168, 4)))
	if v1901 != 0 {
		goto L487
	} else {
		goto L488
	}
L483:
	;
	m.ExcPending = 0
	m.G0 = v702
	F__ZSt9terminatev(m)
	mBase = m.M
	v1897 = m.ExcPending
	if v1897 != 0 {
		goto L1
	} else {
		goto L485
	}
L484:
	;
	goto L482
L485:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L486:
	;
	v2013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1991)), 16, 4)))
	if base.Ui32(v1898) < base.Ui32(v2013) {
		goto L451
	} else {
		goto L508
	}
L487:
	;
	v1903 = v1900
	v1904 = v1901
	goto L490
L488:
	;
	goto L489
L489:
	;
	v1961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1843)), 172, 4)))
	if v1961 == int32(0) {
		goto L451
	} else {
		goto L504
	}
L490:
	;
	v1925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1904)), 16, 4)))
	v1926 = base.B2i32(base.Ui32(v1925) < base.Ui32(v1898))
	if base.Ui32(v1925) < base.Ui32(v1898) {
		goto L492
	} else {
		goto L493
	}
L491:
	;
	if v1927 != v1900 {
		v1991 = v1927
		goto L486
	} else {
		goto L499
	}
L492:
	;
	v1927 = v1903
	goto L494
L493:
	;
	v1927 = v1904
	goto L494
L494:
	;
	if base.Ui32(v1925) < base.Ui32(v1898) {
		goto L495
	} else {
		goto L496
	}
L495:
	;
	v1930 = int32(4)
	goto L497
L496:
	;
	v1930 = int32(0)
	goto L497
L497:
	;
	v1932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1904+v1930)), 0, 4)))
	if v1932 != 0 {
		v1903 = v1927
		v1904 = v1932
		goto L490
	} else {
		goto L498
	}
L498:
	;
	goto L491
L499:
	;
	v1934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1843)), 172, 4)))
	if v1934 == int32(0) {
		goto L451
	} else {
		goto L500
	}
L500:
	;
	v1941 = v1901
	goto L501
L501:
	;
	v1960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1941)), 4, 4)))
	if v1960 != 0 {
		v1941 = v1960
		goto L501
	} else {
		goto L503
	}
L502:
	;
	v1991 = v1941
	goto L486
L503:
	;
	goto L502
L504:
	;
	v1965 = v1900
	goto L505
L505:
	;
	v1987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1965)), 8, 4)))
	v1988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1987)), 0, 4)))
	if v1965 == v1988 {
		v1965 = v1987
		goto L505
	} else {
		goto L507
	}
L506:
	;
	v1991 = v1987
	goto L486
L507:
	;
	goto L506
L508:
	;
	v2015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1991)), 20, 4)))
	if base.Ui32(v2015) < base.Ui32(v1898) {
		goto L451
	} else {
		goto L509
	}
L509:
	;
	F__ZNSt3__25mutex6unlockEv(m, v1889)
	mBase = m.M
	v2018 = m.ExcPending
	if v2018 != 0 {
		goto L1
	} else {
		goto L510
	}
L510:
	;
	if v1991 == v1900 {
		goto L450
	} else {
		goto L511
	}
L511:
	;
	goto L464
L512:
	;
	v2077 = v2073
	goto L513
L513:
	;
	v2099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2077)), 0, 4)))
	if v2099 != 0 {
		v2077 = v2099
		goto L513
	} else {
		goto L515
	}
L514:
	;
	v2515 = v2077
	v2522 = v2057
	v2527 = v1818
	goto L448
L515:
	;
	goto L514
L516:
	;
	goto L450
L517:
	;
	v2160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616660, 0, 4)))
	if v2160 == int32(0) {
		goto L521
	} else {
		goto L522
	}
L518:
	;
	v2265 = int64(0)
	goto L519
L519:
	;
	v2271 = F___pthread_mutex_unlock(m, int32(18737152))
	mBase = m.M
	v2272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 4)))
	v2273 = m.G0
	v2275 = v2273 - int32(32)
	m.G0 = v2275
	v2277 = int32(1)
	v2280 = base.AtomicRmwAdd32(m, v2272, int32(92), v2277)
	v2281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2272)), 192, 4)))
	if v2281&int32(16) == int32(0) {
		goto L534
	} else {
		goto L535
	}
L520:
	;
	v2246 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2224)), 24, 8)))
	v2265 = v2246
	goto L519
L521:
	;
	v2224 = int32(27616660)
	goto L520
L522:
	;
	v2165 = int32(27616660)
	v2166 = v2160
	goto L523
L523:
	;
	v2187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166)), 16, 8)))
	v2188 = base.B2i32(base.Ui64(v2187) < base.Ui64(v1832))
	if base.Ui64(v2187) < base.Ui64(v1832) {
		goto L525
	} else {
		goto L526
	}
L524:
	;
	if v2189 == int32(27616660) {
		goto L521
	} else {
		goto L532
	}
L525:
	;
	v2189 = v2165
	goto L527
L526:
	;
	v2189 = v2166
	goto L527
L527:
	;
	if base.Ui64(v2187) < base.Ui64(v1832) {
		goto L528
	} else {
		goto L529
	}
L528:
	;
	v2192 = int32(4)
	goto L530
L529:
	;
	v2192 = int32(0)
	goto L530
L530:
	;
	v2194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166+v2192)), 0, 4)))
	if v2194 != 0 {
		v2165 = v2189
		v2166 = v2194
		goto L523
	} else {
		goto L531
	}
L531:
	;
	goto L524
L532:
	;
	v2197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2189)), 16, 8)))
	if base.Ui64(v2197) <= base.Ui64(v1832) {
		v2224 = v2189
		goto L520
	} else {
		goto L533
	}
L533:
	;
	goto L521
L534:
	;
	v2287 = int32(1)
	v2290 = int32(base.Ui32(v2281)>>(uint(v2287)%32)) & int32(7)
	if v2290 != 0 {
		goto L537
	} else {
		goto L538
	}
L535:
	;
	v2296 = v2277
	goto L536
L536:
	;
	v2298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740136, 0, 4)))
	v2299 = base.I32_wrap_i64(v1832)
	v2308 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18740132), int32(0), 4)))))
	v2309 = base.I32_rem_u_s(v2299+base.I32_wrap_i64(int64(base.Ui64(v1832)>>(uint(int64(32))%64)))*int32(1048577), v2308)
	v2311 = base.I32_div_u_s(v2309, int32(15))
	goto L541
L537:
	;
	v2295 = int32(512)<<(uint(v2290)%32) | v2287
	goto L539
L538:
	;
	v2295 = v2287
	goto L539
L539:
	;
	v2296 = v2295
	goto L536
L540:
	;
	v2422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2275)), 28, 4)))
	if v2422 != 0 {
		goto L562
	} else {
		goto L563
	}
L541:
	;
	v2313 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(0))
	mBase = m.M
	v2314 = m.ExcPending
	if v2314 != 0 {
		goto L543
	} else {
		goto L544
	}
L542:
	;
	goto L540
L543:
	;
	m.ExcPending = 0
	m.G0 = v2275
	F__ZSt9terminatev(m)
	mBase = m.M
	v2416 = m.ExcPending
	if v2416 != 0 {
		goto L1
	} else {
		goto L561
	}
L544:
	;
	v2315 = int32(2)
	v2322 = v2298 + v2309<<(uint(v2315)%32) + v2311<<(uint(v2315)%32) + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2275)), 28, 4))) = v2313
	if v2265 != int64(0) {
		goto L546
	} else {
		goto L547
	}
L545:
	;
	v2398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2272)), 52, 4)))
	v2399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2398)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2275)), 4, 4))) = v2399
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2275)), 0, 4))) = v2299
	F__Z15sql_print_errorPKcz(m, int32(8509717), v2275)
	mBase = m.M
	v2404 = m.ExcPending
	if v2404 != 0 {
		goto L543
	} else {
		goto L560
	}
L546:
	;
	v2328 = F__ZL22buf_page_init_for_read9page_id_tmRN10buf_pool_t10hash_chainERP11buf_block_t(m, v1832, v2296, v2322, v2275+int32(28))
	mBase = m.M
	v2329 = m.ExcPending
	if v2329 != 0 {
		goto L543
	} else {
		goto L549
	}
L547:
	;
	goto L548
L548:
	;
	v2391 = int32(0)
	v2395 = F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD(m, v1832, v2296, v2391, v2322, v2272, v2275+int32(28), v2391)
	mBase = m.M
	v2396 = m.ExcPending
	if v2396 != 0 {
		goto L543
	} else {
		goto L558
	}
L549:
	;
	if v2328 == int32(0) {
		goto L545
	} else {
		goto L550
	}
L550:
	;
	v2333 = v2328 & int32(-2)
	v2334 = int32(1)
	v2336 = base.AtomicRmwSub32(m, v2333, int32(180), v2334)
	if v2328&v2334 != 0 {
		goto L540
	} else {
		goto L551
	}
L551:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2275)), 24, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2275)), 16, 4))) = v2149 + v2151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2275)), 12, 4))) = v2333
	v2343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2272)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2275)), 20, 4))) = v2343
	v2346 = v2275 + int32(12)
	v2347 = m.G0
	goto L552
L552:
	;
	v2349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
	v2350 = F__ZN5tpool5cacheINS_5aiocbELb1EE3getEv(m, v2349)
	mBase = m.M
	v2351 = m.ExcPending
	if v2351 != 0 {
		goto L554
	} else {
		goto L555
	}
L553:
	;
	goto L540
L554:
	;
	m.ExcPending = 0
	m.G0 = v2347
	F__ZSt9terminatev(m)
	mBase = m.M
	v2390 = m.ExcPending
	if v2390 != 0 {
		goto L543
	} else {
		goto L557
	}
L555:
	;
	v2353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
	v2355 = v2353 + int32(112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2350)), 28, 4))) = v2355
	v2357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2346)), 8, 4)))
	v2358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2357)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2350)), 16, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2350)), 8, 8))) = v2265
	v2362 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2350)), 4, 4))) = v2362
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2350)), 0, 4))) = v2358
	base.Simd_p_fx190(m, v2346, v2350)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2350)), 56, 4))) = v2355
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2350)), 48, 4))) = int32(12519)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2350)), 52, 4))) = v2350
	v2374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
	v2377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2374)), 0, 4)))
	v2378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2377)), 4, 4)))
	m.T0[v2378].(func(*base.Module, int32, int32))(m, v2374, v2350+int32(44))
	mBase = m.M
	v2380 = m.ExcPending
	if v2380 != 0 {
		goto L554
	} else {
		goto L556
	}
L556:
	;
	goto L553
L557:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L558:
	;
	if v2395 != 0 {
		goto L540
	} else {
		goto L559
	}
L559:
	;
	goto L545
L560:
	;
	goto L542
L561:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L562:
	;
	goto L565
L563:
	;
	goto L564
L564:
	;
	m.G0 = v2275 + int32(32)
	v2439 = v1818 - int32(1)
	if v2439 == int32(0) {
		goto L570
	} else {
		goto L571
	}
L565:
	;
	v2424 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, v2422)
	mBase = m.M
	v2426 = m.ExcPending
	if v2426 != 0 {
		goto L567
	} else {
		goto L568
	}
L566:
	;
	goto L564
L567:
	;
	m.ExcPending = 0
	m.G0 = v2275
	F__ZSt9terminatev(m)
	mBase = m.M
	v2434 = m.ExcPending
	if v2434 != 0 {
		goto L1
	} else {
		goto L569
	}
L568:
	;
	v2428 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	goto L566
L569:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L570:
	;
	if v644 == int32(0) {
		v2593 = v644
		v2603 = v654
		v2612 = v1635
		v2613 = v714
		goto L421
	} else {
		goto L573
	}
L571:
	;
	goto L572
L572:
	;
	v2445 = F___pthread_mutex_lock(m, int32(18737152))
	mBase = m.M
	v2446 = int32(18737244)
	v2448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737244, 0, 4)))
	if v2448 == int32(0) {
		goto L574
	} else {
		goto L575
	}
L573:
	;
	v2688 = v644
	v2698 = v654
	v2707 = v1635
	v2708 = v714
	goto L420
L574:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = int32(18737244)
	if v644 == int32(0) {
		goto L422
	} else {
		goto L577
	}
L575:
	;
	goto L576
L576:
	;
	v2457 = v2448
	v2458 = v2446
	goto L578
L577:
	;
	v2794 = v644
	v2804 = v654
	goto L418
L578:
	;
	v2479 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2457)), 16, 8)))
	v2480 = base.B2i32(base.Ui64(v2479) < base.Ui64(v1832))
	if base.Ui64(v2479) < base.Ui64(v1832) {
		goto L580
	} else {
		goto L581
	}
L579:
	;
	v2515 = v2481
	v2522 = v1844
	v2527 = v2439
	goto L448
L580:
	;
	v2481 = v2458
	goto L582
L581:
	;
	v2481 = v2457
	goto L582
L582:
	;
	if base.Ui64(v2479) < base.Ui64(v1832) {
		goto L583
	} else {
		goto L584
	}
L583:
	;
	v2484 = int32(4)
	goto L585
L584:
	;
	v2484 = int32(0)
	goto L585
L585:
	;
	v2486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2457+v2484)), 0, 4)))
	if v2486 != 0 {
		v2457 = v2486
		v2458 = v2481
		goto L578
	} else {
		goto L586
	}
L586:
	;
	goto L579
L587:
	;
	v2510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2489)), 8, 4)))
	v2511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2510)), 0, 4)))
	if v2489 != v2511 {
		v2489 = v2510
		goto L587
	} else {
		goto L589
	}
L588:
	;
	v2515 = v2510
	v2522 = v2057
	v2527 = v1818
	goto L448
L589:
	;
	goto L588
L590:
	;
	goto L447
L591:
	;
	v2794 = v644
	v2804 = v654
	goto L418
L592:
	;
	if v644 != 0 {
		v2713 = v644
		v2723 = v654
		v2732 = v1635
		v2733 = v714
		goto L419
	} else {
		goto L593
	}
L593:
	;
	goto L422
L594:
	;
	v2616 = int32(27744040)
	v2619 = F___pthread_rwlock_trywrlock(m, v2616)
	mBase = m.M
	if v2619 != int32(10) {
		goto L598
	} else {
		goto L599
	}
L595:
	;
	v2688 = v2593
	v2698 = v2603
	v2707 = v2612
	v2708 = v2613
	goto L420
L597:
	;
	goto L595
L598:
	;
	goto L597
L599:
	;
	v2624 = int32(-100)
	goto L600
L600:
	;
	v2626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v2626 == int32(0) {
		goto L602
	} else {
		goto L603
	}
L601:
	;
	v2639 = F___pthread_rwlock_trywrlock(m, v2616)
	mBase = m.M
	if v2639 != int32(10) {
		goto L598
	} else {
		goto L608
	}
L602:
	;
	goto L601
L603:
	;
	v2629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v2629 != 0 {
		goto L602
	} else {
		goto L604
	}
L604:
	;
	v2630 = base.AtomicFence(m)
	v2631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v2631 == int32(0) {
		goto L602
	} else {
		goto L605
	}
L605:
	;
	v2634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v2634 != 0 {
		goto L602
	} else {
		goto L606
	}
L606:
	;
	v2635 = base.AtomicFence(m)
	v2637 = v2624 + int32(2)
	if v2637 != 0 {
		v2624 = v2637
		goto L600
	} else {
		goto L607
	}
L607:
	;
	goto L602
L608:
	;
	goto L609
L609:
	;
	v2645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v2645 == int32(0) {
		goto L611
	} else {
		goto L612
	}
L610:
	;
	goto L598
L611:
	;
	v2679 = F___pthread_rwlock_trywrlock(m, v2616)
	mBase = m.M
	if v2679 == int32(10) {
		goto L609
	} else {
		goto L621
	}
L612:
	;
	goto L613
L613:
	;
	v2651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v2655 = base.AtomicRmwCmpxchg32(m, v2616, int32(4), v2651, v2651+int32(1))
	if v2651 != v2655 {
		goto L613
	} else {
		goto L615
	}
L614:
	;
	v2658 = v2645 | int32(-2147483648)
	v2660 = base.AtomicRmwCmpxchg32(m, v2616, int32(0), v2645, v2658)
	v2661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v2662 = F___timedwait(m, v2616, v2658)
	mBase = m.M
	goto L616
L615:
	;
	goto L614
L616:
	;
	v2666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v2670 = base.AtomicRmwCmpxchg32(m, v2616, int32(4), v2666, v2666-int32(1))
	if v2666 != v2670 {
		goto L616
	} else {
		goto L618
	}
L617:
	;
	if v2662 == int32(0) {
		goto L611
	} else {
		goto L619
	}
L618:
	;
	goto L617
L619:
	;
	if v2662 != int32(27) {
		goto L598
	} else {
		goto L620
	}
L620:
	;
	goto L611
L621:
	;
	goto L610
L622:
	;
	v2740 = v2737
	v2758 = v2733
	goto L625
L623:
	;
	v2789 = v2733
	goto L624
L624:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = v2789
	v2794 = v2713
	v2804 = v2723
	goto L418
L625:
	;
	v2761 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2740)), 16, 8)))
	v2762 = base.B2i32(base.Ui64(v2761) < base.Ui64(v2732))
	if base.Ui64(v2761) < base.Ui64(v2732) {
		goto L627
	} else {
		goto L628
	}
L626:
	;
	v2789 = v2763
	goto L624
L627:
	;
	v2763 = v2758
	goto L629
L628:
	;
	v2763 = v2740
	goto L629
L629:
	;
	if base.Ui64(v2761) < base.Ui64(v2732) {
		goto L630
	} else {
		goto L631
	}
L630:
	;
	v2766 = int32(4)
	goto L632
L631:
	;
	v2766 = int32(0)
	goto L632
L632:
	;
	v2768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2740+v2766)), 0, 4)))
	if v2768 != 0 {
		v2740 = v2768
		v2758 = v2763
		goto L625
	} else {
		goto L633
	}
L633:
	;
	goto L626
L634:
	;
	v2844 = v2818
	v2854 = v2828
	goto L129
L635:
	;
	goto L68
L636:
	;
	v2878 = base.AtomicRmwSub32(m, v2873, int32(92), int32(1))
	v2879 = v2844
	v2889 = v2854
	goto L65
L637:
	;
	v2906 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, v2902)
	mBase = m.M
	v2908 = m.ExcPending
	if v2908 != 0 {
		goto L1
	} else {
		goto L638
	}
L638:
	;
	v2910 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	v2911 = v2879
	v2921 = v2889
	goto L36
L639:
	;
	v3217 = int32(27619168)
	v3218 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27619168, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27619168, 0, 8))) = int64(0)
	goto L718
L640:
	;
	v3213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	F__Z20buf_flush_sync_batchyb(m, v3213, int32(0))
	mBase = m.M
	v3216 = m.ExcPending
	if v3216 != 0 {
		goto L1
	} else {
		goto L717
	}
L641:
	;
	v2934 = int32(27616656)
	v2936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616660, 0, 4)))
	if v2936 != 0 {
		goto L645
	} else {
		goto L646
	}
L642:
	;
	goto L643
L643:
	;
	goto L661
L644:
	;
	v2943 = int32(27616660)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616668, 0, 4))) = v2943
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616656, 0, 4))) = v2943
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27616660, 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739332, 0, 4))) = int32(0)
	v2955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739320, 0, 4)))
	v2957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739316, 0, 4)))
	v2960 = (v2955 - v2957) >> (uint(int32(2)) % 32)
	if base.Ui32(int32(3)) <= base.Ui32(v2960) {
		goto L648
	} else {
		goto L649
	}
L645:
	;
	v2937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2936)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v2934, v2937)
	mBase = m.M
	v2939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2936)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v2934, v2939)
	mBase = m.M
	F___wrap_free(m, v2936)
	mBase = m.M
	goto L647
L646:
	;
	goto L647
L647:
	;
	goto L644
L648:
	;
	v2964 = v2957
	goto L651
L649:
	;
	v3016 = v2960
	goto L650
L650:
	;
	switch v3016 - int32(1) {
	case 0:
		v3039 = int32(512)
		goto L659
	case 1:
		goto L660
	default:
		goto L658
	}
L651:
	;
	v2986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 0, 4)))
	if v2986 == int32(0) {
		goto L654
	} else {
		goto L655
	}
L652:
	;
	v3016 = v3009
	goto L650
L653:
	;
	v2999 = int32(18739316)
	v3001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739316, 0, 4)))
	v3003 = v3001 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739316, 0, 4))) = v3003
	v3006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739320, 0, 4)))
	v3008 = int32(2)
	v3009 = (v3006 - v3003) >> (uint(v3008) % 32)
	if base.Ui32(v3008) < base.Ui32(v3009) {
		v2964 = v3003
		goto L651
	} else {
		goto L657
	}
L654:
	;
	F_dlfree(m, v2986)
	mBase = m.M
	goto L653
L655:
	;
	v2990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v2990 == int32(0) {
		goto L654
	} else {
		goto L656
	}
L656:
	;
	v2994 = F_malloc_usable_size(m, v2986)
	mBase = m.M
	v2997 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v2994))
	goto L654
L657:
	;
	goto L652
L658:
	;
	v3044 = F___pthread_mutex_unlock(m, int32(18737152))
	mBase = m.M
	v3046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742784, 0, 4)))
	switch v3046 - int32(3) {
	case 0, 2:
		goto L640
	default:
		goto L639
	}
L659:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739328, 0, 4))) = v3039
	goto L658
L660:
	;
	v3039 = int32(1024)
	goto L659
L661:
	;
	v3049 = int32(27744040)
	goto L665
L662:
	;
	v3086 = F___pthread_mutex_unlock(m, int32(18737152))
	mBase = m.M
	v3088 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	F__Z20buf_flush_sync_batchyb(m, v3088, int32(0))
	mBase = m.M
	v3091 = m.ExcPending
	if v3091 != 0 {
		goto L1
	} else {
		goto L677
	}
L664:
	;
	goto L662
L665:
	;
	v3059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v3060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v3061 = int32(1)
	v3065 = v3060 & int32(2147483647)
	if v3065 != v3061 {
		goto L667
	} else {
		goto L668
	}
L666:
	;
	if v3072 != 0 {
		goto L674
	} else {
		goto L675
	}
L667:
	;
	v3068 = v3060 - v3061
	goto L669
L668:
	;
	v3068 = int32(0)
	goto L669
L669:
	;
	if v3065 != int32(2147483647) {
		goto L670
	} else {
		goto L671
	}
L670:
	;
	v3072 = v3068
	goto L672
L671:
	;
	v3072 = int32(0)
	goto L672
L672:
	;
	v3074 = base.AtomicRmwCmpxchg32(m, v3049, int32(0), v3060, v3072)
	if v3074 != v3060 {
		goto L665
	} else {
		goto L673
	}
L673:
	;
	goto L666
L674:
	;
	goto L664
L675:
	;
	v3076 = int32(0)
	if base.B2i32(v3059 == v3076)&base.B2i32(v3076 <= v3060) != 0 {
		goto L674
	} else {
		goto L676
	}
L676:
	;
	F___wasilibc_futex_wake_wasix(m, v3049, v3065)
	mBase = m.M
	goto L674
L677:
	;
	v3092 = m.G0
	goto L678
L678:
	;
	v3094 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	goto L681
L679:
	;
	goto L689
L680:
	;
	m.ExcPending = 0
	m.G0 = v3092
	F__ZSt9terminatev(m)
	mBase = m.M
	v3139 = m.ExcPending
	if v3139 != 0 {
		goto L1
	} else {
		goto L688
	}
L681:
	;
	v3119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	if v3119 != 0 {
		goto L683
	} else {
		goto L684
	}
L682:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 8))) = int64(0)
	base.MemoryFill(m, int32(18739876), int32(0), int32(44))
	F__Z20buf_refresh_io_statsv(m)
	mBase = m.M
	v3131 = m.ExcPending
	if v3131 != 0 {
		goto L680
	} else {
		goto L687
	}
L683:
	;
	v3121 = F__ZL27buf_LRU_scan_and_free_blockm(m, int32(-1))
	mBase = m.M
	v3122 = m.ExcPending
	if v3122 != 0 {
		goto L680
	} else {
		goto L686
	}
L684:
	;
	goto L685
L685:
	;
	goto L682
L686:
	;
	goto L681
L687:
	;
	v3133 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	goto L679
L688:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L689:
	;
	v3140 = int32(27744040)
	v3143 = F___pthread_rwlock_trywrlock(m, v3140)
	mBase = m.M
	if v3143 != int32(10) {
		goto L693
	} else {
		goto L694
	}
L692:
	;
	goto L4
L693:
	;
	goto L692
L694:
	;
	v3148 = int32(-100)
	goto L695
L695:
	;
	v3150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v3150 == int32(0) {
		goto L697
	} else {
		goto L698
	}
L696:
	;
	v3163 = F___pthread_rwlock_trywrlock(m, v3140)
	mBase = m.M
	if v3163 != int32(10) {
		goto L693
	} else {
		goto L703
	}
L697:
	;
	goto L696
L698:
	;
	v3153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v3153 != 0 {
		goto L697
	} else {
		goto L699
	}
L699:
	;
	v3154 = base.AtomicFence(m)
	v3155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v3155 == int32(0) {
		goto L697
	} else {
		goto L700
	}
L700:
	;
	v3158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v3158 != 0 {
		goto L697
	} else {
		goto L701
	}
L701:
	;
	v3159 = base.AtomicFence(m)
	v3161 = v3148 + int32(2)
	if v3161 != 0 {
		v3148 = v3161
		goto L695
	} else {
		goto L702
	}
L702:
	;
	goto L697
L703:
	;
	goto L704
L704:
	;
	v3169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v3169 == int32(0) {
		goto L706
	} else {
		goto L707
	}
L705:
	;
	goto L693
L706:
	;
	v3203 = F___pthread_rwlock_trywrlock(m, v3140)
	mBase = m.M
	if v3203 == int32(10) {
		goto L704
	} else {
		goto L716
	}
L707:
	;
	goto L708
L708:
	;
	v3175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v3179 = base.AtomicRmwCmpxchg32(m, v3140, int32(4), v3175, v3175+int32(1))
	if v3175 != v3179 {
		goto L708
	} else {
		goto L710
	}
L709:
	;
	v3182 = v3169 | int32(-2147483648)
	v3184 = base.AtomicRmwCmpxchg32(m, v3140, int32(0), v3169, v3182)
	v3185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v3186 = F___timedwait(m, v3140, v3182)
	mBase = m.M
	goto L711
L710:
	;
	goto L709
L711:
	;
	v3190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v3194 = base.AtomicRmwCmpxchg32(m, v3140, int32(4), v3190, v3190-int32(1))
	if v3190 != v3194 {
		goto L711
	} else {
		goto L713
	}
L712:
	;
	if v3186 == int32(0) {
		goto L706
	} else {
		goto L714
	}
L713:
	;
	goto L712
L714:
	;
	if v3186 != int32(27) {
		goto L693
	} else {
		goto L715
	}
L715:
	;
	goto L706
L716:
	;
	goto L705
L717:
	;
	goto L4
L718:
	;
	goto L721
L720:
	;
	m.ExcPending = 0
	m.G0 = v2921
	F__ZSt9terminatev(m)
	mBase = m.M
	v3460 = m.ExcPending
	if v3460 != 0 {
		goto L1
	} else {
		goto L762
	}
L721:
	;
	F__Z35os_aio_wait_until_no_pending_writesb(m, int32(0))
	mBase = m.M
	v3247 = m.ExcPending
	if v3247 != 0 {
		goto L720
	} else {
		goto L723
	}
L722:
	;
	v3262 = int32(0)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27619168, 0, 8))) = v3218
	v3267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740392, 0, 4)))
	if base.Ui32(int32(1073741823)) < base.Ui32(v3267) {
		goto L732
	} else {
		goto L733
	}
L723:
	;
	v3249 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	v3251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740412, 0, 4)))
	if v3251 != 0 {
		goto L726
	} else {
		goto L727
	}
L724:
	;
	goto L722
L725:
	;
	v3261 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	goto L721
L726:
	;
	v3255 = F___pthread_cond_timedwait(m, int32(18740520), int32(18740352), int32(0))
	mBase = m.M
	goto L729
L727:
	;
	goto L728
L728:
	;
	v3256 = F__Z21os_aio_pending_writesv(m)
	mBase = m.M
	v3257 = m.ExcPending
	if v3257 != 0 {
		goto L720
	} else {
		goto L730
	}
L729:
	;
	goto L725
L730:
	;
	if v3256 == int32(0) {
		goto L724
	} else {
		goto L731
	}
L731:
	;
	goto L725
L732:
	;
	v3272 = int32(-1)
	goto L734
L733:
	;
	v3272 = v3267 << (uint(int32(2)) % 32)
	goto L734
L734:
	;
	v3273 = F__Znwm(m, v3272)
	mBase = m.M
	v3274 = m.ExcPending
	if v3274 != 0 {
		goto L720
	} else {
		goto L735
	}
L735:
	;
	v3276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740396, 0, 4)))
	if v3276 != 0 {
		goto L736
	} else {
		goto L737
	}
L736:
	;
	v3278 = v3276
	v3281 = v3262
	goto L739
L737:
	;
	v3318 = v3262
	goto L738
L738:
	;
	if v3318 != 0 {
		goto L747
	} else {
		goto L748
	}
L739:
	;
	v3301 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v3278, int32(16), 8)))))
	v3302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3278)), 188, 4)))
	if base.Ui64(int64(2)) <= base.Ui64(v3301) {
		goto L742
	} else {
		goto L743
	}
L740:
	;
	v3318 = v3313
	goto L738
L741:
	;
	if v3302 != 0 {
		v3278 = v3302
		v3281 = v3313
		goto L739
	} else {
		goto L746
	}
L742:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3273+v3281<<(uint(int32(2))%32))), 0, 4))) = v3278
	v3313 = v3281 + int32(1)
	goto L741
L743:
	;
	goto L744
L744:
	;
	F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m, v3278)
	mBase = m.M
	v3312 = m.ExcPending
	if v3312 != 0 {
		goto L720
	} else {
		goto L745
	}
L745:
	;
	v3313 = v3281
	goto L741
L746:
	;
	goto L740
L747:
	;
	v3346 = int32(62) - base.I32_clz(v3318)<<(uint(int32(1))%32)
	goto L749
L748:
	;
	v3346 = int32(0)
	goto L749
L749:
	;
	F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyERZL19log_sort_flush_listvE3_x24_0PP10buf_page_tLb0EEEvT1_S7_T0_NS_15iterator_traitsIS7_E15difference_typeEb(m, v3273, v3273+v3318<<(uint(int32(2))%32), v3346, int32(1))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18740400, 0, 8))) = int64(790273982464)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18740392, 0, 8))) = int64(0)
	if v3318 != 0 {
		goto L750
	} else {
		goto L751
	}
L750:
	;
	v3356 = v3273
	v3359 = v3318
	goto L753
L751:
	;
	goto L752
L752:
	;
	v3431 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	goto L5
L753:
	;
	v3378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3356)), 0, 4)))
	v3380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740404, 0, 4)))
	v3381 = v3378 + v3380
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3381)), 4, 4))) = int32(0)
	v3385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740400, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3381)), 0, 4))) = v3385
	if v3385 != 0 {
		goto L755
	} else {
		goto L756
	}
L754:
	;
	goto L752
L755:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3385+v3380)), 4, 4))) = v3378
	goto L757
L756:
	;
	goto L757
L757:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740400, 0, 4))) = v3378
	v3392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740396, 0, 4)))
	if v3392 == int32(0) {
		goto L758
	} else {
		goto L759
	}
L758:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740396, 0, 4))) = v3378
	goto L760
L759:
	;
	goto L760
L760:
	;
	v3397 = int32(18740392)
	v3399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740392, 0, 4)))
	v3400 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740392, 0, 4))) = v3399 + v3400
	v3406 = v3359 - v3400
	if v3406 != 0 {
		v3356 = v3356 + int32(4)
		v3359 = v3406
		goto L753
	} else {
		goto L761
	}
L761:
	;
	goto L754
L762:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L763:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L764:
	;
	goto L4
L765:
	;
	F_dlfree(m, v3273)
	mBase = m.M
	goto L764
L766:
	;
	v3466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v3466 == int32(0) {
		goto L765
	} else {
		goto L767
	}
L767:
	;
	v3470 = F_malloc_usable_size(m, v3273)
	mBase = m.M
	v3473 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v3470))
	goto L765
L768:
	;
	v3512 = v2921
	goto L3
}
