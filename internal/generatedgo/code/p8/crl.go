package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ParseCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v78 int32
	_ = v78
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
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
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
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v362 int32
	_ = v362
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v490 int32
	_ = v490
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v542 int32
	_ = v542
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	var v640 int32
	_ = v640
	var v644 int32
	_ = v644
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v685 int32
	_ = v685
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v701 int32
	_ = v701
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v722 int32
	_ = v722
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v737 int32
	_ = v737
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v777 int32
	_ = v777
	var v786 int32
	_ = v786
	var v790 int32
	_ = v790
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v835 int32
	_ = v835
	var v841 int32
	_ = v841
	var v853 int32
	_ = v853
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v868 int32
	_ = v868
	var v870 int32
	_ = v870
	var v880 int32
	_ = v880
	var v911 int32
	_ = v911
	var v914 int32
	_ = v914
	var v918 int32
	_ = v918
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v945 int32
	_ = v945
	var v951 int32
	_ = v951
	var v968 int32
	_ = v968
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v975 int32
	_ = v975
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1005 int32
	_ = v1005
	var v1009 int32
	_ = v1009
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1034 int32
	_ = v1034
	var v1036 int32
	_ = v1036
	var v1043 int32
	_ = v1043
	var v1046 int32
	_ = v1046
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1062 int32
	_ = v1062
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1072, v1072__h uint64
	_, _ = v1072, v1072__h
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1080 int32
	_ = v1080
	var v1084 int32
	_ = v1084
	var v1087 int32
	_ = v1087
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1097 int32
	_ = v1097
	var v1099 int32
	_ = v1099
	var v1102 int32
	_ = v1102
	var v1104, v1104__h uint64
	_, _ = v1104, v1104__h
	var v1111 int32
	_ = v1111
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1124 int32
	_ = v1124
	var v1132 int32
	_ = v1132
	var v1134 int32
	_ = v1134
	var v1138 int32
	_ = v1138
	var v1140 int32
	_ = v1140
	var v1150 int32
	_ = v1150
	var v1153 int32
	_ = v1153
	var v1155 int32
	_ = v1155
	var v1158 int32
	_ = v1158
	var v1162 int32
	_ = v1162
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1170 int32
	_ = v1170
	var v1183 int32
	_ = v1183
	var v1184 int32
	_ = v1184
	var v1189 int32
	_ = v1189
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1201 int32
	_ = v1201
	var v1204 int32
	_ = v1204
	var v1209 int32
	_ = v1209
	var v1219 int32
	_ = v1219
	var v1223 int32
	_ = v1223
	var v1229 int32
	_ = v1229
	var v1233 int32
	_ = v1233
	var v1240 int32
	_ = v1240
	var v1242 int32
	_ = v1242
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1270 int32
	_ = v1270
	var v1275 int32
	_ = v1275
	var v1288 int32
	_ = v1288
	var v1290 int32
	_ = v1290
	var v1294 int32
	_ = v1294
	var v1304 int32
	_ = v1304
	var v1306 int32
	_ = v1306
	var v1317 int32
	_ = v1317
	var v1320 int32
	_ = v1320
	var v1321 int32
	_ = v1321
	var v1326 int32
	_ = v1326
	var v1330 int32
	_ = v1330
	var v1333 int32
	_ = v1333
	var v1339 int32
	_ = v1339
	var v1341 int32
	_ = v1341
	var v1355 int32
	_ = v1355
	var v1374 int32
	_ = v1374
	var v1376 int32
	_ = v1376
	var v1379 int32
	_ = v1379
	var v1380 int32
	_ = v1380
	var v1384 int32
	_ = v1384
	var v1387 int32
	_ = v1387
	var v1391 int32
	_ = v1391
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1399 int32
	_ = v1399
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1419 int32
	_ = v1419
	var v1421 int32
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1424 int32
	_ = v1424
	var v1431 int32
	_ = v1431
	var v1434 int32
	_ = v1434
	var v1438 int32
	_ = v1438
	var v1456 int32
	_ = v1456
	var v1460 int32
	_ = v1460
	var v1466 int32
	_ = v1466
	var v1470 int32
	_ = v1470
	var v1473 int32
	_ = v1473
	var v1477 int32
	_ = v1477
	var v1497 int32
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1504 int32
	_ = v1504
	var v1514 int32
	_ = v1514
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1521 int32
	_ = v1521
	var v1526 int32
	_ = v1526
	var v1542 int32
	_ = v1542
	var v1546 int32
	_ = v1546
	var v1557 int32
	_ = v1557
	var v1565 int32
	_ = v1565
	var v1569 int32
	_ = v1569
	var v1590 int32
	_ = v1590
	var v1614 int32
	_ = v1614
	var v1616, v1616__h uint64
	_, _ = v1616, v1616__h
	var v1617 int32
	_ = v1617
	var v1621 int32
	_ = v1621
	var v1633 int32
	_ = v1633
	var v1635 int32
	_ = v1635
	var v1638 int32
	_ = v1638
	var v1645 int32
	_ = v1645
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1649 int32
	_ = v1649
	var v1651 int32
	_ = v1651
	var v1653 int32
	_ = v1653
	var v1659 int32
	_ = v1659
	var v1680 int32
	_ = v1680
	var v1687 int32
	_ = v1687
	var v1696 int32
	_ = v1696
	var v1697 int32
	_ = v1697
	var v1706 int32
	_ = v1706
	var v1707 int32
	_ = v1707
	var v1710 int32
	_ = v1710
	var v1711 int32
	_ = v1711
	var v1717 int32
	_ = v1717
	var v1718 int32
	_ = v1718
	var v1719 int32
	_ = v1719
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1731 int32
	_ = v1731
	var v1732 int32
	_ = v1732
	var v1738 int32
	_ = v1738
	var v1739 int32
	_ = v1739
	var v1740 int32
	_ = v1740
	var v1746 int32
	_ = v1746
	var v1752 int32
	_ = v1752
	var v1753 int32
	_ = v1753
	var v1765 int32
	_ = v1765
	var v1766 int32
	_ = v1766
	var v1767 int32
	_ = v1767
	var v1768 int32
	_ = v1768
	var v1770 int32
	_ = v1770
	var v1771 int32
	_ = v1771
	var v1782 int32
	_ = v1782
	var v1786 int32
	_ = v1786
	var v1791 int32
	_ = v1791
	var v1792 int64
	_ = v1792
	var v1793 int64
	_ = v1793
	var v1794 int32
	_ = v1794
	var v1806 int32
	_ = v1806
	var v1809 int64
	_ = v1809
	var v1812 int64
	_ = v1812
	var v1817 int32
	_ = v1817
	var v1820 int32
	_ = v1820
	var v1828 int32
	_ = v1828
	var v1831 int32
	_ = v1831
	var v1843 int32
	_ = v1843
	var v1846 int32
	_ = v1846
	var v1849 int64
	_ = v1849
	var v1850 int64
	_ = v1850
	var v1853 int64
	_ = v1853
	var v1854 int64
	_ = v1854
	var v1860 int32
	_ = v1860
	var v1861 int32
	_ = v1861
	var v1869 int32
	_ = v1869
	var v1870 int32
	_ = v1870
	var v1877 int32
	_ = v1877
	var v1880 int32
	_ = v1880
	var v1884 int32
	_ = v1884
	var v1889 int32
	_ = v1889
	var v1895 int32
	_ = v1895
	var v1898 int32
	_ = v1898
	var v1901 int64
	_ = v1901
	var v1902 int64
	_ = v1902
	var v1905 int64
	_ = v1905
	var v1906 int64
	_ = v1906
	var v1911 int32
	_ = v1911
	var v1912 int32
	_ = v1912
	var v1916 int32
	_ = v1916
	var v1928 int32
	_ = v1928
	var v1932 int32
	_ = v1932
	var v1938 int32
	_ = v1938
	var v1942 int32
	_ = v1942
	var v1944 int32
	_ = v1944
	var v1949, v1949__h uint64
	_, _ = v1949, v1949__h
	var v1960 int32
	_ = v1960
	var v1962 int32
	_ = v1962
	var v1963 int32
	_ = v1963
	var v1964 int32
	_ = v1964
	var v1972 int32
	_ = v1972
	var v1973 int32
	_ = v1973
	var v1974 int32
	_ = v1974
	var v1975 int32
	_ = v1975
	var v1976 int32
	_ = v1976
	var v1977 int32
	_ = v1977
	var v1978 int32
	_ = v1978
	var v1979 int32
	_ = v1979
	var v1980 int32
	_ = v1980
	var v1984 int32
	_ = v1984
	var v1987 int32
	_ = v1987
	v7 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(896)
	m.G0 = v23
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 15, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v7
	v29 = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v29
	v34 = v23 + int32(16)
	base.MemoryFill(m, v34, v7, int32(560))
	v38 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 1))) = uint8(v38)
	v40 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 144, 4))) = v40
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 96, 1))) = uint8(v40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 292, 1))) = uint8(v38)
	v47 = l1 + int32(109)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 248, 4))) = v47
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 320, 1))) = uint8(v38)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 276, 4))) = v47
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 348, 1))) = uint8(v38)
	v55 = l1 + int32(141)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 304, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 480, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 332, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 80, 4))) = v23 + int32(15)
	v64 = v23 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 252, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 280, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 308, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 336, 4))) = v23
	v78 = F_GetASN_Items(m, int32(15942304), v34, int32(20), v40, l2, v23+int32(8), l3)
	mBase = m.M
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 15, 1))))
	if v80 != v40 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v83 = int32(-140)
	goto L3
L2:
	;
	v83 = v78
	goto L3
L3:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 97, 1))))
	if v84 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v85 = v83
	goto L6
L5:
	;
	v85 = v78
	goto L6
L6:
	;
	if v78 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v86 = v78
	goto L9
L8:
	;
	v86 = v85
	goto L9
L9:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if base.Ui32(v88) < base.Ui32(int32(12)) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v91 = int32(-140)
	goto L12
L11:
	;
	v91 = v86
	goto L12
L12:
	;
	if v86 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v92 = v86
	goto L15
L14:
	;
	v92 = v91
	goto L15
L15:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if base.Ui32(v94) < base.Ui32(int32(12)) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v97 = int32(-140)
	goto L18
L17:
	;
	v97 = v92
	goto L18
L18:
	;
	if v92 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v98 = v92
	goto L21
L20:
	;
	v98 = v97
	goto L21
L21:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 484, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 148, 4)))
	if v101 != v102 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v104 = int32(-140)
	goto L24
L23:
	;
	v104 = int32(0)
	goto L24
L24:
	;
	if v98 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v105 = v98
	goto L27
L26:
	;
	v105 = v104
	goto L27
L27:
	;
	if v98 != 0 {
		v1984 = v105
		v1987 = v23
		goto L28
	} else {
		goto L29
	}
L28:
	;
	m.G0 = v1987 + int32(896)
	return v1984
L29:
	;
	if v101 != v102 {
		v1984 = v105
		v1987 = v23
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v107
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 436, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v109
	v112 = v80 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 15, 1))) = uint8(v112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4))) = v112 & int32(255)
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 209, 1))))
	if v118 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 188, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 184, 4)))
	v122 = l2 + v121
	v126 = v122
	v127 = v119 + (v120 - v122)
	goto L33
L32:
	;
	v126 = v7
	v127 = int32(0)
	goto L33
L33:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 545, 1))))
	if v128 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 556, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v101
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v146
	if v127 != v142 {
		v191 = int32(-140)
		goto L38
	} else {
		goto L39
	}
L35:
	;
	v141 = int32(0)
	v142 = int32(0)
	goto L34
L36:
	;
	goto L37
L37:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 520, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v132
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 528, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 524, 4)))
	v136 = l2 + v132
	v138 = v134 + (v135 - v136)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v138
	v141 = v136
	v142 = v138
	goto L34
L38:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 265, 1))))
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 293, 1))))
	if v193 != 0 {
		goto L60
	} else {
		goto L61
	}
L39:
	;
	v153 = base.B2i32(v101 != int32(2025223208))
	if v101 != int32(2025223208) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v154 = int32(-140)
	goto L42
L41:
	;
	v154 = int32(0)
	goto L42
L42:
	;
	v155 = int32(0)
	if v155 < v127 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v158 = v154
	goto L45
L44:
	;
	v158 = v155
	goto L45
L45:
	;
	if v127 <= int32(0) {
		v191 = v158
		goto L38
	} else {
		goto L46
	}
L46:
	;
	if v101 != int32(2025223208) {
		v191 = v158
		goto L38
	} else {
		goto L47
	}
L47:
	;
	v162 = int32(0)
	if v127 == v162 {
		v187 = v162
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v187 != 0 {
		goto L57
	} else {
		goto L58
	}
L49:
	;
	goto L48
L50:
	;
	v168 = v126
	v169 = v141
	v170 = v127
	goto L51
L51:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))))
	if v174 == v175 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v187 = v174 - v175
	goto L49
L53:
	;
	v177 = int32(1)
	v182 = v170 - v177
	if v182 != 0 {
		v168 = v168 + v177
		v169 = v169 + v177
		v170 = v182
		goto L51
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	goto L52
L56:
	;
	v187 = v162
	goto L49
L57:
	;
	v190 = int32(-140)
	goto L59
L58:
	;
	v190 = v162
	goto L59
L59:
	;
	v191 = v190
	goto L38
L60:
	;
	v195 = v193
	goto L62
L61:
	;
	v195 = v194
	goto L62
L62:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 173, 1))) = uint8(v195)
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 321, 1))))
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 349, 1))))
	if v197 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v199 = v197
	goto L65
L64:
	;
	v199 = v198
	goto L65
L65:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 174, 1))) = uint8(v199)
	if l4 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	if v191 != 0 {
		v1984 = v191
		v1987 = v23
		goto L28
	} else {
		goto L72
	}
L67:
	;
	v204 = v199 & int32(255)
	if v204 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v210 = F_wc_ValidateDateWithTime(m, v55, v204, int32(1), int64(0), int32(32))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	return int32(0)
L70:
	;
	if v210 != 0 {
		goto L66
	} else {
		goto L71
	}
L71:
	;
	v1984 = int32(-179)
	v1987 = v23
	goto L28
L72:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 216, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 220, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 212, 4)))
	v220 = v219 + l2
	v221 = v216 + v217 - v220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4))) = v221
	v223 = F_wolfSSL_Malloc(m, v221)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L69
	} else {
		goto L74
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v223
	v233 = l1 + int32(69)
	v234 = int32(0)
	v236 = m.G0
	v238 = v236 - int32(112)
	m.G0 = v238
	v242 = F_wc_InitSha_ex(m, v238, v234, int32(-2))
	mBase = m.M
	if v242 == v234 {
		goto L79
	} else {
		goto L80
	}
L74:
	;
	if v223 == int32(0) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	if v221 == int32(0) {
		goto L73
	} else {
		goto L76
	}
L76:
	;
	base.MemoryCopy(m, v223, v220, v221)
	goto L73
L77:
	;
	if v951 != 0 {
		v1727 = l1
		v1728 = l2
		v1729 = v951
		v1731 = l5
		v1732 = v23
		v1738 = v141
		v1739 = v142
		v1740 = v233
		goto L233
	} else {
		goto L234
	}
L78:
	;
	if v250 < int32(0) {
		goto L85
	} else {
		goto L86
	}
L79:
	;
	v245 = F_wc_ShaUpdate(m, v238, v220, v221)
	mBase = m.M
	if v245 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	v250 = v242
	goto L81
L81:
	;
	m.G0 = v238 + int32(112)
	goto L78
L82:
	;
	v248 = F_wc_ShaFinal(m, v238, v233)
	mBase = m.M
	v249 = v248
	goto L84
L83:
	;
	v249 = v245
	goto L84
L84:
	;
	v250 = v249
	goto L81
L85:
	;
	v256 = int32(-140)
	goto L87
L86:
	;
	v256 = v250
	goto L87
L87:
	;
	if v256 != 0 {
		v951 = v256
		goto L77
	} else {
		goto L88
	}
L88:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 377, 1))))
	if v257 == int32(0) {
		v951 = v256
		goto L77
	} else {
		goto L89
	}
L89:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 364, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 360, 4)))
	v262 = v261 - l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 860, 4))) = v262
	v264 = v262 + v260
	if base.Ui32(v262) < base.Ui32(v264) {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	v951 = int32(-140)
	goto L77
L91:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 80, 4)))
	if v941 != 0 {
		goto L228
	} else {
		goto L229
	}
L92:
	;
	goto L95
L93:
	;
	goto L94
L94:
	;
	v951 = int32(0)
	goto L77
L95:
	;
	v286 = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 736, 4))) = v286
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 864, 4))) = v286
	v291 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L69
	} else {
		goto L97
	}
L96:
	;
	goto L94
L97:
	;
	if v291 == int32(0) {
		goto L90
	} else {
		goto L98
	}
L98:
	;
	v295 = int32(0)
	base.MemoryFill(m, v291, v295, int32(88))
	v299 = v23 + int32(576)
	base.MemoryFill(m, v299, v295, int32(140))
	v303 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 656, 1))) = uint8(v303)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 612, 4))) = v291
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 628, 1))) = uint8(v303)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 684, 1))) = uint8(v303)
	v311 = v291 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 640, 4))) = v311
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 668, 4))) = v311
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 616, 4))) = v23 + int32(736)
	v318 = v23 + int32(864)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 644, 4))) = v318
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 672, 4))) = v318
	v330 = F_GetASN_Items(m, int32(15943088), v299, v303, int32(1), l2, v23+int32(860), v264)
	mBase = m.M
	if v330 != 0 {
		goto L91
	} else {
		goto L99
	}
L99:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 736, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 32, 4))) = v331
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 76, 4))) = int32(-1)
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 657, 1))))
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 685, 1))))
	if v335 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v337 = v335
	goto L102
L101:
	;
	v337 = v336
	goto L102
L102:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 72, 1))) = uint8(v337)
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 692, 4)))
	if v339 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 688, 4)))
	v343 = F_wolfSSL_Malloc(m, v339)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L69
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 36, 4))) = v911
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4))) = v291
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 188, 4))) = v914 + int32(1)
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 860, 4)))
	if base.Ui32(v918) < base.Ui32(v264) {
		goto L95
	} else {
		goto L227
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 80, 4))) = v343
	v346 = v339 + v342
	if v343 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	if v339 != 0 {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	goto L109
L109:
	;
	if base.Ui32(v346) <= base.Ui32(v342) {
		goto L114
	} else {
		goto L115
	}
L110:
	;
	base.MemoryCopy(m, v343, l2+v342, v339)
	goto L112
L111:
	;
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 84, 4))) = v339
	goto L109
L113:
	;
	goto L105
L114:
	;
	goto L113
L115:
	;
	if l2 == int32(0) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v362 = v342
	goto L117
L117:
	;
	if base.Ui32(v346) <= base.Ui32(v362) {
		goto L114
	} else {
		goto L119
	}
L118:
	;
	goto L114
L119:
	;
	v374 = l2 + v362
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 1))))
	if v375 != int32(48) {
		goto L114
	} else {
		goto L120
	}
L120:
	;
	v379 = v362 + int32(2)
	if base.Ui32(v346) < base.Ui32(v379) {
		goto L114
	} else {
		goto L121
	}
L121:
	;
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 1, 1))))
	v382 = base.I32_extend8_s(v381)
	if int32(0) <= v382 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v524 = v517 + v518
	if base.Ui32(v346) < base.Ui32(v524) {
		goto L114
	} else {
		goto L150
	}
L123:
	;
	v517 = v381
	v518 = v379
	goto L122
L124:
	;
	goto L125
L125:
	;
	v386 = v381 & int32(127)
	if v382 != int32(-128) {
		goto L129
	} else {
		goto L130
	}
L126:
	;
	if v502 < int32(0) {
		goto L114
	} else {
		goto L148
	}
L127:
	;
	v410 = int32(3)
	v411 = v381 & v410
	if base.Ui32(v410) <= base.Ui32(v386-int32(1)) {
		goto L138
	} else {
		goto L139
	}
L128:
	;
	v406 = v362 + int32(3)
	if base.Ui32(v346) < base.Ui32(v406) {
		goto L114
	} else {
		goto L136
	}
L129:
	;
	if v386 == int32(1) {
		goto L128
	} else {
		goto L132
	}
L130:
	;
	v400 = int32(0)
	goto L131
L131:
	;
	v401 = v379 + v386
	if base.Ui32(v346) < base.Ui32(v401) {
		goto L114
	} else {
		goto L134
	}
L132:
	;
	if base.Ui32(int32(4)) < base.Ui32(v386) {
		goto L114
	} else {
		goto L133
	}
L133:
	;
	v400 = int32(1) << (uint(v386<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L131
L134:
	;
	if v386 != 0 {
		v408 = v400
		v409 = v401
		goto L127
	} else {
		goto L135
	}
L135:
	;
	v502 = int32(0)
	v503 = v379
	v505 = v400
	goto L126
L136:
	;
	v408 = int32(128)
	v409 = v406
	goto L127
L137:
	;
	v502 = v490
	v503 = v409
	v505 = v408
	goto L126
L138:
	;
	v418 = v381 & int32(124)
	v421 = v362 + v418 + int32(2)
	v426 = v418
	goto L141
L139:
	;
	v457 = int32(0)
	v458 = v379
	goto L140
L140:
	;
	v469 = l2 + v458
	v470 = v457
	v475 = v411
	goto L145
L141:
	;
	v435 = v426 - int32(4)
	if v435 != 0 {
		v426 = v435
		goto L141
	} else {
		goto L143
	}
L142:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v421-int32(4))), 0, 4)))
	v445 = int32(8)
	v449 = int32(base.Ui32((v439^base.I32_rotr(v439, int32(16)))&int32(-16711936))>>(uint(v445)%32)) ^ base.I32_rotr(v439, v445)
	if v411 == int32(0) {
		v490 = v449
		goto L137
	} else {
		goto L144
	}
L143:
	;
	goto L142
L144:
	;
	v457 = v449
	v458 = v421
	goto L140
L145:
	;
	v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 1))))
	v480 = v477 | v470<<(uint(int32(8))%32)
	v481 = int32(1)
	v484 = v475 - v481
	if v484 != 0 {
		v469 = v469 + v481
		v470 = v480
		v475 = v484
		goto L145
	} else {
		goto L147
	}
L146:
	;
	v490 = v480
	goto L137
L147:
	;
	goto L146
L148:
	;
	if base.Ui32(v502) < base.Ui32(v505) {
		goto L114
	} else {
		goto L149
	}
L149:
	;
	v517 = v502
	v518 = v503
	goto L122
L150:
	;
	if base.Ui32(v517) < base.Ui32(int32(5)) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	if base.Ui32(v524) < base.Ui32(v346) {
		v362 = v524
		goto L117
	} else {
		goto L226
	}
L152:
	;
	v528 = l2 + v518
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 1))))
	if v529 != int32(6) {
		goto L151
	} else {
		goto L153
	}
L153:
	;
	v534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528+int32(1))), 0, 1))))
	if v534 != int32(3) {
		goto L151
	} else {
		goto L154
	}
L154:
	;
	v537 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 2, 2))))
	v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528+int32(4))), 0, 1))))
	if v537^int32(7509)|(v542^int32(21)) != 0 {
		goto L151
	} else {
		goto L155
	}
L155:
	;
	v547 = v518 + int32(5)
	if base.Ui32(v524) < base.Ui32(v518+int32(6)) {
		v563 = v547
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v566 = v563 + int32(1)
	if base.Ui32(v524) < base.Ui32(v566) {
		goto L151
	} else {
		goto L161
	}
L157:
	;
	v551 = l2 + v547
	v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 1))))
	if v552 != int32(1) {
		v563 = v547
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v556 = v518 + int32(8)
	if base.Ui32(v524) < base.Ui32(v556) {
		goto L114
	} else {
		goto L159
	}
L159:
	;
	v558 = int32(1)
	v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v558)), 0, 1))))
	if v560 != v558 {
		goto L114
	} else {
		goto L160
	}
L160:
	;
	v563 = v556
	goto L156
L161:
	;
	v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v563)), 0, 1))))
	if v569 != int32(4) {
		goto L151
	} else {
		goto L162
	}
L162:
	;
	v573 = v563 + int32(2)
	if base.Ui32(v524) < base.Ui32(v573) {
		goto L151
	} else {
		goto L163
	}
L163:
	;
	v576 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v566)), 0, 1))))
	v577 = base.I32_extend8_s(v576)
	if int32(0) <= v577 {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	if base.Ui32(v524) < base.Ui32(v712+v713) {
		goto L151
	} else {
		goto L192
	}
L165:
	;
	v712 = v576
	v713 = v573
	goto L164
L166:
	;
	goto L167
L167:
	;
	v581 = v576 & int32(127)
	if v577 != int32(-128) {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	if v697 < int32(0) {
		goto L151
	} else {
		goto L190
	}
L169:
	;
	v605 = int32(3)
	v606 = v576 & v605
	if base.Ui32(v605) <= base.Ui32(v581-int32(1)) {
		goto L180
	} else {
		goto L181
	}
L170:
	;
	v601 = v563 + int32(3)
	if base.Ui32(v524) < base.Ui32(v601) {
		goto L151
	} else {
		goto L178
	}
L171:
	;
	if v581 == int32(1) {
		goto L170
	} else {
		goto L174
	}
L172:
	;
	v595 = int32(0)
	goto L173
L173:
	;
	v596 = v573 + v581
	if base.Ui32(v524) < base.Ui32(v596) {
		goto L151
	} else {
		goto L176
	}
L174:
	;
	if base.Ui32(int32(4)) < base.Ui32(v581) {
		goto L151
	} else {
		goto L175
	}
L175:
	;
	v595 = int32(1) << (uint(v581<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L173
L176:
	;
	if v581 != 0 {
		v603 = v595
		v604 = v596
		goto L169
	} else {
		goto L177
	}
L177:
	;
	v697 = int32(0)
	v698 = v573
	v701 = v595
	goto L168
L178:
	;
	v603 = int32(128)
	v604 = v601
	goto L169
L179:
	;
	v697 = v685
	v698 = v604
	v701 = v603
	goto L168
L180:
	;
	v613 = v576 & int32(124)
	v616 = v563 + v613 + int32(2)
	v622 = v613
	goto L183
L181:
	;
	v652 = int32(0)
	v653 = v573
	goto L182
L182:
	;
	v664 = l2 + v653
	v665 = v652
	v670 = v606
	goto L187
L183:
	;
	v630 = v622 - int32(4)
	if v630 != 0 {
		v622 = v630
		goto L183
	} else {
		goto L185
	}
L184:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v616-int32(4))), 0, 4)))
	v640 = int32(8)
	v644 = int32(base.Ui32((v634^base.I32_rotr(v634, int32(16)))&int32(-16711936))>>(uint(v640)%32)) ^ base.I32_rotr(v634, v640)
	if v606 == int32(0) {
		v685 = v644
		goto L179
	} else {
		goto L186
	}
L185:
	;
	goto L184
L186:
	;
	v652 = v644
	v653 = v616
	goto L182
L187:
	;
	v672 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 1))))
	v675 = v672 | v665<<(uint(int32(8))%32)
	v676 = int32(1)
	v679 = v670 - v676
	if v679 != 0 {
		v664 = v664 + v676
		v665 = v675
		v670 = v679
		goto L187
	} else {
		goto L189
	}
L188:
	;
	v685 = v675
	goto L179
L189:
	;
	goto L188
L190:
	;
	if base.Ui32(v697) < base.Ui32(v701) {
		goto L151
	} else {
		goto L191
	}
L191:
	;
	v712 = v697
	v713 = v698
	goto L164
L192:
	;
	v722 = v713 + int32(1)
	if base.Ui32(v524) < base.Ui32(v722) {
		goto L151
	} else {
		goto L193
	}
L193:
	;
	v725 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v713)), 0, 1))))
	if v725 != int32(10) {
		goto L151
	} else {
		goto L194
	}
L194:
	;
	v729 = v713 + int32(2)
	if base.Ui32(v524) < base.Ui32(v729) {
		goto L151
	} else {
		goto L195
	}
L195:
	;
	v732 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v722)), 0, 1))))
	v733 = base.I32_extend8_s(v732)
	if int32(0) <= v733 {
		goto L197
	} else {
		goto L198
	}
L196:
	;
	if v868 != int32(1) {
		goto L151
	} else {
		goto L224
	}
L197:
	;
	v868 = v732
	v870 = v729
	goto L196
L198:
	;
	goto L199
L199:
	;
	v737 = v732 & int32(127)
	if v733 != int32(-128) {
		goto L203
	} else {
		goto L204
	}
L200:
	;
	if v853 < int32(0) {
		goto L151
	} else {
		goto L222
	}
L201:
	;
	v761 = int32(3)
	v762 = v732 & v761
	if base.Ui32(v761) <= base.Ui32(v737-int32(1)) {
		goto L212
	} else {
		goto L213
	}
L202:
	;
	v757 = v713 + int32(3)
	if base.Ui32(v524) < base.Ui32(v757) {
		goto L151
	} else {
		goto L210
	}
L203:
	;
	if v737 == int32(1) {
		goto L202
	} else {
		goto L206
	}
L204:
	;
	v751 = int32(0)
	goto L205
L205:
	;
	v752 = v729 + v737
	if base.Ui32(v524) < base.Ui32(v752) {
		goto L151
	} else {
		goto L208
	}
L206:
	;
	if base.Ui32(int32(4)) < base.Ui32(v737) {
		goto L151
	} else {
		goto L207
	}
L207:
	;
	v751 = int32(1) << (uint(v737<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L205
L208:
	;
	if v737 != 0 {
		v759 = v751
		v760 = v752
		goto L201
	} else {
		goto L209
	}
L209:
	;
	v853 = int32(0)
	v855 = v729
	v857 = v751
	goto L200
L210:
	;
	v759 = int32(128)
	v760 = v757
	goto L201
L211:
	;
	v853 = v841
	v855 = v760
	v857 = v759
	goto L200
L212:
	;
	v769 = v732 & int32(124)
	v772 = v713 + v769 + int32(2)
	v777 = v769
	goto L215
L213:
	;
	v808 = int32(0)
	v810 = v729
	goto L214
L214:
	;
	v820 = l2 + v810
	v821 = v808
	v826 = v762
	goto L219
L215:
	;
	v786 = v777 - int32(4)
	if v786 != 0 {
		v777 = v786
		goto L215
	} else {
		goto L217
	}
L216:
	;
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v772-int32(4))), 0, 4)))
	v796 = int32(8)
	v800 = int32(base.Ui32((v790^base.I32_rotr(v790, int32(16)))&int32(-16711936))>>(uint(v796)%32)) ^ base.I32_rotr(v790, v796)
	if v762 == int32(0) {
		v841 = v800
		goto L211
	} else {
		goto L218
	}
L217:
	;
	goto L216
L218:
	;
	v808 = v800
	v810 = v772
	goto L214
L219:
	;
	v828 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 0, 1))))
	v831 = v828 | v821<<(uint(int32(8))%32)
	v832 = int32(1)
	v835 = v826 - v832
	if v835 != 0 {
		v820 = v820 + v832
		v821 = v831
		v826 = v835
		goto L219
	} else {
		goto L221
	}
L220:
	;
	v841 = v831
	goto L211
L221:
	;
	goto L220
L222:
	;
	if base.Ui32(v853) < base.Ui32(v857) {
		goto L151
	} else {
		goto L223
	}
L223:
	;
	v868 = v853
	v870 = v855
	goto L196
L224:
	;
	if base.Ui32(v524) < base.Ui32(v868+v870) {
		goto L151
	} else {
		goto L225
	}
L225:
	;
	v880 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v870)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+int32(76))), 0, 4))) = v880
	goto L151
L226:
	;
	goto L118
L227:
	;
	goto L96
L228:
	;
	F_wolfSSL_Free(m, v941)
	mBase = m.M
	v943 = m.ExcPending
	if v943 != 0 {
		goto L69
	} else {
		goto L231
	}
L229:
	;
	goto L230
L230:
	;
	F_wolfSSL_Free(m, v291)
	mBase = m.M
	v945 = m.ExcPending
	if v945 != 0 {
		goto L69
	} else {
		goto L232
	}
L231:
	;
	goto L230
L232:
	;
	goto L90
L233:
	;
	if v1729 != 0 {
		v1984 = v1729
		v1987 = v1732
		goto L28
	} else {
		goto L374
	}
L234:
	;
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 416, 4)))
	if v968 == int32(0) {
		v1727 = l1
		v1728 = l2
		v1729 = v951
		v1731 = l5
		v1732 = v23
		v1738 = v141
		v1739 = v142
		v1740 = v233
		goto L233
	} else {
		goto L235
	}
L235:
	;
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 420, 4)))
	v972 = v968 - l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 860, 4))) = v972
	v975 = v972 + v971
	if base.Ui32(v975) <= base.Ui32(v972) {
		v1727 = l1
		v1728 = l2
		v1729 = int32(0)
		v1731 = l5
		v1732 = v23
		v1738 = v141
		v1739 = v142
		v1740 = v233
		goto L233
	} else {
		goto L236
	}
L236:
	;
	v983 = l1
	v984 = l2
	v987 = l5
	v988 = v23
	v991 = v975
	v992 = int32(0)
	v994 = v141
	v995 = v142
	v996 = v233
	v998 = l1 + int32(200)
	v1000 = l1 + int32(28)
	v1001 = v7
	goto L238
L237:
	;
	v1727 = v1706
	v1728 = v1707
	v1729 = int32(-140)
	v1731 = v1710
	v1732 = v1711
	v1738 = v1717
	v1739 = v1718
	v1740 = v1719
	goto L233
L238:
	;
	v1002 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 735, 1))) = uint8(v1002)
	v1005 = v988 + int32(736)
	base.MemoryFill(m, v1005, v1002, int32(112))
	v1009 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 816, 1))) = uint8(v1009)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 780, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 800, 4))) = v988 + int32(735)
	v1023 = F_GetASN_Items(m, int32(15942864), v1005, int32(4), v1002, v984, v988+int32(860), v991)
	mBase = m.M
	if v1023 != 0 {
		v1706 = v983
		v1707 = v984
		v1710 = v987
		v1711 = v988
		v1717 = v994
		v1718 = v995
		v1719 = v996
		goto L237
	} else {
		goto L240
	}
L239:
	;
	if int32(0) <= v1680 {
		v1727 = v983
		v1728 = v984
		v1729 = v1680
		v1731 = v987
		v1732 = v988
		v1738 = v994
		v1739 = v995
		v1740 = v996
		goto L233
	} else {
		goto L373
	}
L240:
	;
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 860, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 728, 4))) = v1024
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 824, 4)))
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 784, 4)))
	v1029 = base.B2i32(v1027 != int32(2145131946))
	if v1001&base.B2i32(v1029 == int32(0)) != 0 {
		v1706 = v983
		v1707 = v984
		v1710 = v987
		v1711 = v988
		v1717 = v994
		v1718 = v995
		v1719 = v996
		goto L237
	} else {
		goto L241
	}
L241:
	;
	v1034 = base.B2i32(v1027 != int32(2146114986))
	if v992 != 0 {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v1036 = v1034
	goto L244
L243:
	;
	v1036 = int32(1)
	goto L244
L244:
	;
	if v1036 == int32(0) {
		v1706 = v983
		v1707 = v984
		v1710 = v987
		v1711 = v988
		v1717 = v994
		v1718 = v995
		v1719 = v996
		goto L237
	} else {
		goto L245
	}
L245:
	;
	if v1029 == int32(0) {
		goto L247
	} else {
		goto L248
	}
L246:
	;
	v1697 = v1024 + v1026
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 860, 4))) = v1697
	if base.B2i32(v1680 == int32(0))&base.B2i32(base.Ui32(v1697) < base.Ui32(v991)) != 0 {
		v992 = v1687
		v1001 = v1696
		goto L238
	} else {
		goto L372
	}
L247:
	;
	v1043 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 864, 4))) = v1043
	v1046 = v988 + int32(576)
	base.MemoryFill(m, v1046, v1043, int32(112))
	v1058 = F_GetASN_Items(m, int32(15940784), v1046, int32(4), int32(1), v984+v1024, v988+int32(864), v1026)
	mBase = m.M
	if v1058 != 0 {
		v1097 = v1058
		goto L250
	} else {
		goto L251
	}
L248:
	;
	goto L249
L249:
	;
	if v1027 != int32(2146114986) {
		v1680 = int32(0)
		v1687 = v992
		v1696 = v1001
		goto L246
	} else {
		goto L266
	}
L250:
	;
	if v1027 == int32(2146114986) {
		goto L263
	} else {
		goto L264
	}
L251:
	;
	v1059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 612, 4)))
	if v1059 == int32(0) {
		v1097 = v1058
		goto L250
	} else {
		goto L252
	}
L252:
	;
	v1062 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 220, 1))))
	v1064 = v1062 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 220, 1))) = uint8(v1064)
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 616, 4)))
	if v1066 == int32(20) {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 16, 4))) = v1069
	v1071 = int32(0)
	base.Simd_p_fx0(m, v1059, v998)
	v1097 = v1071
	goto L250
L254:
	;
	goto L255
L255:
	;
	v1076 = int32(0)
	v1078 = m.G0
	v1080 = v1078 - int32(112)
	m.G0 = v1080
	v1084 = F_wc_InitSha_ex(m, v1080, v1076, int32(-2))
	mBase = m.M
	if v1084 == v1076 {
		goto L257
	} else {
		goto L258
	}
L256:
	;
	v1097 = v1092
	goto L250
L257:
	;
	v1087 = F_wc_ShaUpdate(m, v1080, v1059, v1066)
	mBase = m.M
	if v1087 == int32(0) {
		goto L260
	} else {
		goto L261
	}
L258:
	;
	v1092 = v1084
	goto L259
L259:
	;
	m.G0 = v1080 + int32(112)
	goto L256
L260:
	;
	v1090 = F_wc_ShaFinal(m, v1080, v998)
	mBase = m.M
	v1091 = v1090
	goto L262
L261:
	;
	v1091 = v1087
	goto L262
L262:
	;
	v1092 = v1091
	goto L259
L263:
	;
	v1099 = int32(1)
	goto L265
L264:
	;
	v1099 = v992
	goto L265
L265:
	;
	v1680 = v1097
	v1687 = v1099
	v1696 = int32(1)
	goto L246
L266:
	;
	v1102 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 624, 4))) = v1102
	v1104, v1104__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v988, int32(608), v1104, v1104__h)
	base.Simd_p_v128_store(m, v988, int32(592), v1104, v1104__h)
	v1111 = int32(576)
	base.Simd_p_v128_store(m, v988, v1111, v1104, v1104__h)
	v1114 = v988 + v1111
	v1115 = int32(11)
	if v1114 == v1102 {
		v1132 = int32(-98)
		goto L269
	} else {
		goto L270
	}
L267:
	;
	v1680 = v1659
	v1687 = int32(1)
	v1696 = v1001
	goto L246
L268:
	;
	if v1132 != 0 {
		goto L272
	} else {
		goto L273
	}
L269:
	;
	goto L268
L270:
	;
	goto L271
L271:
	;
	v1124 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 0, 2))) = uint16(v1124)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 8, 4))) = v1124
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 4, 1))) = uint8(v1124)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 2, 2))) = uint16(v1115)
	v1132 = v1124
	goto L269
L272:
	;
	v1659 = int32(-110)
	goto L267
L273:
	;
	goto L274
L274:
	;
	v1134 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 724, 4))) = v1134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 720, 4))) = v1024
	v1138 = v988 + int32(720)
	v1140 = v988 + int32(724)
	v1150 = int32(-140)
	if v984 == v1134 {
		v1355 = v1150
		goto L276
	} else {
		goto L277
	}
L275:
	;
	v1376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 724, 4)))
	if int32(20) < v1376 {
		goto L319
	} else {
		goto L320
	}
L276:
	;
	v1374 = v1355
	goto L275
L277:
	;
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 0, 4)))
	v1155 = v1153 + int32(1)
	if base.Ui32(v991) < base.Ui32(v1155) {
		v1355 = v1150
		goto L276
	} else {
		goto L278
	}
L278:
	;
	v1158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984+v1153)), 0, 1))))
	if v1158 != int32(2) {
		v1355 = v1150
		goto L276
	} else {
		goto L279
	}
L279:
	;
	v1162 = v1153 + int32(2)
	if base.Ui32(v991) < base.Ui32(v1162) {
		v1355 = v1150
		goto L276
	} else {
		goto L280
	}
L280:
	;
	v1165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984+v1155)), 0, 1))))
	v1166 = base.I32_extend8_s(v1165)
	if int32(0) <= v1166 {
		goto L282
	} else {
		goto L283
	}
L281:
	;
	if base.Ui32(v991) < base.Ui32(v1304+v1306) {
		v1355 = v1150
		goto L276
	} else {
		goto L309
	}
L282:
	;
	v1304 = v1165
	v1306 = v1162
	goto L281
L283:
	;
	goto L284
L284:
	;
	v1170 = v1165 & int32(127)
	if v1166 != int32(-128) {
		goto L288
	} else {
		goto L289
	}
L285:
	;
	if v1288 < int32(0) {
		v1355 = v1150
		goto L276
	} else {
		goto L307
	}
L286:
	;
	v1193 = int32(3)
	v1194 = v1165 & v1193
	if base.Ui32(v1193) <= base.Ui32(v1170-int32(1)) {
		goto L297
	} else {
		goto L298
	}
L287:
	;
	v1189 = v1153 + int32(3)
	if base.Ui32(v991) < base.Ui32(v1189) {
		v1355 = v1150
		goto L276
	} else {
		goto L295
	}
L288:
	;
	if v1170 == int32(1) {
		goto L287
	} else {
		goto L291
	}
L289:
	;
	v1183 = v1134
	goto L290
L290:
	;
	v1184 = v1162 + v1170
	if base.Ui32(v991) < base.Ui32(v1184) {
		v1355 = v1150
		goto L276
	} else {
		goto L293
	}
L291:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1170) {
		v1355 = v1150
		goto L276
	} else {
		goto L292
	}
L292:
	;
	v1183 = int32(1) << (uint(v1170<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L290
L293:
	;
	if v1170 != 0 {
		v1191 = v1183
		v1192 = v1184
		goto L286
	} else {
		goto L294
	}
L294:
	;
	v1288 = int32(0)
	v1290 = v1162
	v1294 = v1183
	goto L285
L295:
	;
	v1191 = int32(128)
	v1192 = v1189
	goto L286
L296:
	;
	v1288 = v1275
	v1290 = v1192
	v1294 = v1191
	goto L285
L297:
	;
	v1201 = v1165 & int32(124)
	v1204 = v1153 + v1201 + int32(2)
	v1209 = v1201
	goto L300
L298:
	;
	v1240 = int32(0)
	v1242 = v1162
	goto L299
L299:
	;
	v1254 = v1240
	v1255 = v984 + v1242
	v1261 = v1194
	goto L304
L300:
	;
	v1219 = v1209 - int32(4)
	if v1219 != 0 {
		v1209 = v1219
		goto L300
	} else {
		goto L302
	}
L301:
	;
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984+v1204-int32(4))), 0, 4)))
	v1229 = int32(8)
	v1233 = int32(base.Ui32((v1223^base.I32_rotr(v1223, int32(16)))&int32(-16711936))>>(uint(v1229)%32)) ^ base.I32_rotr(v1223, v1229)
	if v1194 == int32(0) {
		v1275 = v1233
		goto L296
	} else {
		goto L303
	}
L302:
	;
	goto L301
L303:
	;
	v1240 = v1233
	v1242 = v1204
	goto L299
L304:
	;
	v1263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 0, 1))))
	v1266 = v1263 | v1254<<(uint(int32(8))%32)
	v1267 = int32(1)
	v1270 = v1261 - v1267
	if v1270 != 0 {
		v1254 = v1266
		v1255 = v1255 + v1267
		v1261 = v1270
		goto L304
	} else {
		goto L306
	}
L305:
	;
	v1275 = v1266
	goto L296
L306:
	;
	goto L305
L307:
	;
	if base.Ui32(v1288) < base.Ui32(v1294) {
		v1355 = v1150
		goto L276
	} else {
		goto L308
	}
L308:
	;
	v1304 = v1288
	v1306 = v1290
	goto L281
L309:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 0, 4))) = v1304
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 0, 4))) = v1306
	v1317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 0, 4)))
	if v1317 < int32(2) {
		goto L310
	} else {
		goto L311
	}
L310:
	;
	v1355 = int32(0)
	goto L276
L311:
	;
	v1320 = v984 + v1306
	v1321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1320)), 0, 1))))
	if v1321 != 0 {
		goto L312
	} else {
		goto L313
	}
L312:
	;
	if v1321 != int32(255) {
		goto L310
	} else {
		goto L315
	}
L313:
	;
	goto L314
L314:
	;
	v1330 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 0, 4))) = v1306 + v1330
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 0, 4))) = v1333 - v1330
	if v1333 < int32(2) {
		goto L310
	} else {
		goto L317
	}
L315:
	;
	v1326 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1320+int32(1))), 0, 1))))
	if int32(0) <= v1326 {
		goto L310
	} else {
		goto L316
	}
L316:
	;
	v1374 = int32(-146)
	goto L275
L317:
	;
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 0, 4)))
	v1341 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984+v1339)), 0, 1))))
	if v1341 < int32(0) {
		goto L310
	} else {
		goto L318
	}
L318:
	;
	v1374 = int32(-146)
	goto L275
L319:
	;
	v1379 = int32(-132)
	goto L321
L320:
	;
	v1379 = v1374
	goto L321
L321:
	;
	if v1374 != 0 {
		goto L322
	} else {
		goto L323
	}
L322:
	;
	v1380 = v1374
	goto L324
L323:
	;
	v1380 = v1379
	goto L324
L324:
	;
	if v1380 != 0 {
		v1659 = v1380
		goto L267
	} else {
		goto L325
	}
L325:
	;
	if v984 == int32(0) {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v1614 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 888, 4))) = v1614
	v1616, v1616__h = 0x0, 0x0
	v1617 = int32(864)
	base.Simd_p_v128_store(m, v988, v1617, v1616, v1616__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 880, 8))) = int64(0)
	v1621 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 888, 1))) = uint8(v1621)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 872, 4))) = v988 + int32(576)
	v1633 = F_GetASN_Items(m, int32(15939928), v988+v1617, int32(1), v1614, v984, v988+int32(728), v991)
	mBase = m.M
	if v1633 != 0 {
		v1659 = v1633
		goto L267
	} else {
		goto L362
	}
L327:
	;
	v1384 = v1024 + int32(1)
	if base.Ui32(v991) < base.Ui32(v1384) {
		goto L326
	} else {
		goto L328
	}
L328:
	;
	v1387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984+v1024)), 0, 1))))
	if v1387 != int32(2) {
		goto L326
	} else {
		goto L329
	}
L329:
	;
	v1391 = v1024 + int32(2)
	if base.Ui32(v991) < base.Ui32(v1391) {
		goto L326
	} else {
		goto L330
	}
L330:
	;
	v1394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984+v1384)), 0, 1))))
	v1395 = base.I32_extend8_s(v1394)
	if int32(0) <= v1395 {
		goto L332
	} else {
		goto L333
	}
L331:
	;
	if v1569 == int32(0) {
		goto L326
	} else {
		goto L359
	}
L332:
	;
	v1565 = v1391
	v1569 = v1394
	goto L331
L333:
	;
	goto L334
L334:
	;
	v1399 = v1394 & int32(127)
	if v1395 != int32(-128) {
		goto L338
	} else {
		goto L339
	}
L335:
	;
	if v1546 < int32(0) {
		goto L326
	} else {
		goto L357
	}
L336:
	;
	v1423 = int32(3)
	v1424 = v1394 & v1423
	if base.Ui32(v1423) <= base.Ui32(v1399-int32(1)) {
		goto L347
	} else {
		goto L348
	}
L337:
	;
	v1419 = v1024 + int32(3)
	if base.Ui32(v991) < base.Ui32(v1419) {
		goto L326
	} else {
		goto L345
	}
L338:
	;
	if v1399 == int32(1) {
		goto L337
	} else {
		goto L341
	}
L339:
	;
	v1413 = int32(0)
	goto L340
L340:
	;
	v1414 = v1391 + v1399
	if base.Ui32(v991) < base.Ui32(v1414) {
		goto L326
	} else {
		goto L343
	}
L341:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1399) {
		goto L326
	} else {
		goto L342
	}
L342:
	;
	v1413 = int32(1) << (uint(v1399<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L340
L343:
	;
	if v1399 != 0 {
		v1421 = v1413
		v1422 = v1414
		goto L336
	} else {
		goto L344
	}
L344:
	;
	v1542 = v1391
	v1546 = int32(0)
	v1557 = v1413
	goto L335
L345:
	;
	v1421 = int32(128)
	v1422 = v1419
	goto L336
L346:
	;
	v1542 = v1422
	v1546 = v1526
	v1557 = v1421
	goto L335
L347:
	;
	v1431 = v1394 & int32(124)
	v1434 = v1024 + v1431 + int32(2)
	v1438 = v1431
	goto L350
L348:
	;
	v1473 = v1391
	v1477 = int32(0)
	goto L349
L349:
	;
	v1497 = v1473 + v984
	v1498 = v1477
	v1504 = v1424
	goto L354
L350:
	;
	v1456 = v1438 - int32(4)
	if v1456 != 0 {
		v1438 = v1456
		goto L350
	} else {
		goto L352
	}
L351:
	;
	v1460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434+v984-int32(4))), 0, 4)))
	v1466 = int32(8)
	v1470 = int32(base.Ui32((v1460^base.I32_rotr(v1460, int32(16)))&int32(-16711936))>>(uint(v1466)%32)) ^ base.I32_rotr(v1460, v1466)
	if v1424 == int32(0) {
		v1526 = v1470
		goto L346
	} else {
		goto L353
	}
L352:
	;
	goto L351
L353:
	;
	v1473 = v1434
	v1477 = v1470
	goto L349
L354:
	;
	v1514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1497)), 0, 1))))
	v1517 = v1514 | v1498<<(uint(int32(8))%32)
	v1518 = int32(1)
	v1521 = v1504 - v1518
	if v1521 != 0 {
		v1497 = v1497 + v1518
		v1498 = v1517
		v1504 = v1521
		goto L354
	} else {
		goto L356
	}
L355:
	;
	v1526 = v1517
	goto L346
L356:
	;
	goto L355
L357:
	;
	if base.Ui32(v1546) < base.Ui32(v1557) {
		goto L326
	} else {
		goto L358
	}
L358:
	;
	v1565 = v1542
	v1569 = v1546
	goto L331
L359:
	;
	if base.Ui32(v991) < base.Ui32(v1565+v1569) {
		goto L326
	} else {
		goto L360
	}
L360:
	;
	v1590 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565+v984)), 0, 1))))
	if int32(0) <= v1590 {
		goto L326
	} else {
		goto L361
	}
L361:
	;
	v1659 = int32(-140)
	goto L267
L362:
	;
	v1635 = v988 + int32(576)
	v1638 = int32(-98)
	if v1635 == int32(0) {
		v1647 = v1638
		goto L364
	} else {
		goto L365
	}
L363:
	;
	if v1649 != 0 {
		goto L369
	} else {
		goto L370
	}
L364:
	;
	v1649 = v1647
	goto L363
L365:
	;
	if v1000 == int32(0) {
		v1647 = v1638
		goto L364
	} else {
		goto L366
	}
L366:
	;
	switch int32(6) {
	case 0:
		goto L367
	default:
		v1647 = v1638
		goto L364
	case 6:
		goto L368
	}
L367:
	;
	v1646 = F_sp_todecimal(m, v1635, v1000)
	mBase = m.M
	v1647 = v1646
	goto L364
L368:
	;
	v1645 = F_sp_tohex(m, v1635, v1000)
	mBase = m.M
	v1649 = v1645
	goto L363
L369:
	;
	v1659 = int32(-132)
	goto L267
L370:
	;
	goto L371
L371:
	;
	v1651 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 220, 1))))
	v1653 = v1651 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 220, 1))) = uint8(v1653)
	v1659 = int32(0)
	goto L267
L372:
	;
	goto L239
L373:
	;
	v1706 = v983
	v1707 = v984
	v1710 = v987
	v1711 = v988
	v1717 = v994
	v1718 = v995
	v1719 = v996
	goto L237
L374:
	;
	v1746 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 220, 1))))
	if v1746&int32(1) == int32(0) {
		goto L376
	} else {
		goto L377
	}
L375:
	;
	v1944 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1942)), 8, 1))))
	if v1944&int32(2) == int32(0) {
		v1984 = int32(-190)
		v1987 = v1732
		goto L28
	} else {
		goto L414
	}
L376:
	;
	v1860 = int32(-190)
	v1861 = int32(0)
	if v1731 == v1861 {
		v1932 = v1861
		goto L394
	} else {
		goto L395
	}
L377:
	;
	v1752 = v1727 + int32(200)
	v1753 = int32(0)
	if v1731 == v1753 {
		v1831 = v1753
		goto L379
	} else {
		goto L380
	}
L378:
	;
	if v1831 == int32(0) {
		goto L376
	} else {
		goto L391
	}
L379:
	;
	goto L378
L380:
	;
	if v1752 == int32(0) {
		v1831 = v1753
		goto L379
	} else {
		goto L381
	}
L381:
	;
	v1765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 3, 1))))
	v1766 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 2, 1))))
	v1767 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 1, 1))))
	v1768 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 0, 1))))
	v1770 = v1731 + int32(92)
	v1771 = F_wc_LockMutex(m, v1770)
	mBase = m.M
	if v1771 != 0 {
		v1831 = v1753
		goto L379
	} else {
		goto L382
	}
L382:
	;
	v1782 = base.I32_rem_u_s(v1767<<(uint(int32(16))%32)|v1768<<(uint(int32(24))%32)|v1766<<(uint(int32(8))%32)|v1765, int32(11))
	v1786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1731+v1782<<(uint(int32(2))%32))), 0, 4)))
	if v1786 == int32(0) {
		v1820 = v1753
		goto L383
	} else {
		goto L384
	}
L383:
	;
	v1828 = F_wc_UnLockMutex(m, v1770)
	mBase = m.M
	v1831 = v1820
	goto L379
L384:
	;
	v1791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727+int32(216))), 0, 4)))
	v1792 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 0, 8)))
	v1793 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 8, 8)))
	v1794 = v1786
	goto L385
L385:
	;
	v1806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1794+int32(92))), 0, 4)))
	v1809 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1794)), 76, 8)))
	v1812 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1794)), 84, 8)))
	if base.I64_extend_i32_u(v1791^v1806)|(v1792^v1809)|(v1793^v1812) == int64(0) {
		goto L387
	} else {
		goto L388
	}
L386:
	;
	v1820 = v1753
	goto L383
L387:
	;
	v1820 = v1794
	goto L383
L388:
	;
	goto L389
L389:
	;
	v1817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1794)), 120, 4)))
	if v1817 != 0 {
		v1794 = v1817
		goto L385
	} else {
		goto L390
	}
L390:
	;
	goto L386
L391:
	;
	v1843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740+int32(16))), 0, 4)))
	v1846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1831+int32(52))), 0, 4)))
	v1849 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740)), 0, 8)))
	v1850 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1831)), 36, 8)))
	v1853 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740)), 8, 8)))
	v1854 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1831)), 44, 8)))
	if base.I64_extend_i32_u(v1843^v1846)|(v1849^v1850)|(v1853^v1854) == int64(0) {
		v1942 = v1831
		goto L375
	} else {
		goto L392
	}
L392:
	;
	goto L376
L393:
	;
	if v1932 == int32(0) {
		v1984 = v1860
		v1987 = v1732
		goto L28
	} else {
		goto L412
	}
L394:
	;
	goto L393
L395:
	;
	v1869 = v1731 + int32(92)
	v1870 = F_wc_LockMutex(m, v1869)
	mBase = m.M
	if v1870 != 0 {
		v1932 = v1861
		goto L394
	} else {
		goto L396
	}
L396:
	;
	v1877 = v1861
	goto L397
L397:
	;
	v1880 = int32(0)
	v1884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1731+v1877<<(uint(int32(2))%32))), 0, 4)))
	if v1884 == v1880 {
		v1916 = v1880
		goto L399
	} else {
		goto L400
	}
L398:
	;
	v1928 = F_wc_UnLockMutex(m, v1869)
	mBase = m.M
	v1932 = v1916
	goto L394
L399:
	;
	if v1916 == int32(0) {
		goto L408
	} else {
		goto L409
	}
L400:
	;
	v1889 = v1884
	goto L401
L401:
	;
	v1895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740+int32(16))), 0, 4)))
	v1898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889+int32(52))), 0, 4)))
	v1901 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740)), 0, 8)))
	v1902 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 36, 8)))
	v1905 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740)), 8, 8)))
	v1906 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 44, 8)))
	if base.I64_extend_i32_u(v1895^v1898)|(v1901^v1902)|(v1905^v1906) == int64(0) {
		goto L403
	} else {
		goto L404
	}
L402:
	;
	v1916 = v1911
	goto L399
L403:
	;
	v1911 = v1889
	goto L405
L404:
	;
	v1911 = int32(0)
	goto L405
L405:
	;
	if v1911 != 0 {
		v1916 = v1911
		goto L399
	} else {
		goto L406
	}
L406:
	;
	v1912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1889)), 120, 4)))
	if v1912 != 0 {
		v1889 = v1912
		goto L401
	} else {
		goto L407
	}
L407:
	;
	goto L402
L408:
	;
	if base.Ui32(v1877) < base.Ui32(int32(10)) {
		v1877 = v1877 + int32(1)
		goto L397
	} else {
		goto L411
	}
L409:
	;
	goto L410
L410:
	;
	goto L398
L411:
	;
	goto L410
L412:
	;
	v1938 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 220, 1))))
	if v1938&int32(1) != 0 {
		v1984 = v1860
		v1987 = v1732
		goto L28
	} else {
		goto L413
	}
L413:
	;
	v1942 = v1932
	goto L375
L414:
	;
	v1949, v1949__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1732, int32(596), v1949, v1949__h)
	base.Simd_p_v128_store(m, v1732, int32(612), v1949, v1949__h)
	base.Simd_p_v128_store(m, v1732, int32(580), v1949, v1949__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1732)), 600, 4))) = int32(-2)
	v1960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 196, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1732)), 576, 4))) = v1960
	v1962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 0, 4)))
	v1963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 4, 4)))
	v1964 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1732)), 628, 4))) = v1964
	v1972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1942)), 16, 4)))
	v1973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1942)), 0, 4)))
	v1974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1942)), 4, 4)))
	v1975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 24, 4)))
	v1976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 8, 4)))
	v1977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 12, 4)))
	v1978 = F_ConfirmSignature(m, v1732+int32(576), v1728+v1962, v1963-v1962, v1972, v1973, v1974, v1975, v1976, v1977, v1738, v1739, v1732)
	mBase = m.M
	v1979 = m.ExcPending
	if v1979 != 0 {
		goto L69
	} else {
		goto L415
	}
L415:
	;
	if v1978 != 0 {
		goto L416
	} else {
		goto L417
	}
L416:
	;
	v1980 = int32(-189)
	goto L418
L417:
	;
	v1980 = v1964
	goto L418
L418:
	;
	v1984 = v1980
	v1987 = v1732
	goto L28
}
