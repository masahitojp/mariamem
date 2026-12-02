package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19Gcalc_scan_iterator16add_intersectionEPNS_5pointES1_PN10Gcalc_heap4InfoE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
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
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v121 int32
	_ = v121
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v186 int32
	_ = v186
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v243 int32
	_ = v243
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v318 int32
	_ = v318
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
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
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v435 int32
	_ = v435
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v522, v522__h uint64
	_, _ = v522, v522__h
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v533 int64
	_ = v533
	var v534 int64
	_ = v534
	var v535 int64
	_ = v535
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v593 int64
	_ = v593
	var v594 int64
	_ = v594
	var v596 int64
	_ = v596
	var v597 int64
	_ = v597
	var v598 int64
	_ = v598
	var v601 int64
	_ = v601
	var v604 int32
	_ = v604
	var v605 int64
	_ = v605
	var v608 int64
	_ = v608
	var v610 int64
	_ = v610
	var v612 int64
	_ = v612
	var v615 int64
	_ = v615
	var v618 int32
	_ = v618
	var v619 int64
	_ = v619
	var v624 int64
	_ = v624
	var v626 int64
	_ = v626
	var v629 int64
	_ = v629
	var v632 int32
	_ = v632
	var v633 int64
	_ = v633
	var v638 int64
	_ = v638
	var v640 int64
	_ = v640
	var v643 int64
	_ = v643
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v747, v747__h uint64
	_, _ = v747, v747__h
	var v750, v750__h uint64
	_, _ = v750, v750__h
	var v753 int32
	_ = v753
	var v755, v755__h uint64
	_, _ = v755, v755__h
	var v760 int32
	_ = v760
	var v764 int32
	_ = v764
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v783 int64
	_ = v783
	var v784 int64
	_ = v784
	var v785 int64
	_ = v785
	var v787 int32
	_ = v787
	var v790 int32
	_ = v790
	var v827 int32
	_ = v827
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v835 int32
	_ = v835
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v841 int64
	_ = v841
	var v842 int64
	_ = v842
	var v844 int64
	_ = v844
	var v845 int64
	_ = v845
	var v846 int64
	_ = v846
	var v849 int64
	_ = v849
	var v852 int32
	_ = v852
	var v853 int64
	_ = v853
	var v856 int64
	_ = v856
	var v858 int64
	_ = v858
	var v860 int64
	_ = v860
	var v863 int64
	_ = v863
	var v866 int32
	_ = v866
	var v867 int64
	_ = v867
	var v872 int64
	_ = v872
	var v874 int64
	_ = v874
	var v877 int64
	_ = v877
	var v880 int32
	_ = v880
	var v881 int64
	_ = v881
	var v886 int64
	_ = v886
	var v888 int64
	_ = v888
	var v891 int64
	_ = v891
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v947 int32
	_ = v947
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v995, v995__h uint64
	_, _ = v995, v995__h
	var v999 int32
	_ = v999
	var v1001, v1001__h uint64
	_, _ = v1001, v1001__h
	var v1006 int32
	_ = v1006
	var v1009 int32
	_ = v1009
	var v1014 int32
	_ = v1014
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1040 int32
	_ = v1040
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1055 int32
	_ = v1055
	var v1057 int32
	_ = v1057
	var v1061 int32
	_ = v1061
	var v1069 int32
	_ = v1069
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1077 int64
	_ = v1077
	var v1078 int64
	_ = v1078
	var v1079 int64
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1084 int32
	_ = v1084
	var v1121 int32
	_ = v1121
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1129 int32
	_ = v1129
	var v1134 int32
	_ = v1134
	var v1136 int32
	_ = v1136
	var v1137 int64
	_ = v1137
	var v1138 int64
	_ = v1138
	var v1140 int64
	_ = v1140
	var v1141 int64
	_ = v1141
	var v1142 int64
	_ = v1142
	var v1145 int64
	_ = v1145
	var v1148 int32
	_ = v1148
	var v1149 int64
	_ = v1149
	var v1152 int64
	_ = v1152
	var v1154 int64
	_ = v1154
	var v1156 int64
	_ = v1156
	var v1159 int64
	_ = v1159
	var v1162 int32
	_ = v1162
	var v1163 int64
	_ = v1163
	var v1168 int64
	_ = v1168
	var v1170 int64
	_ = v1170
	var v1173 int64
	_ = v1173
	var v1176 int32
	_ = v1176
	var v1177 int64
	_ = v1177
	var v1182 int64
	_ = v1182
	var v1184 int64
	_ = v1184
	var v1187 int64
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1243 int32
	_ = v1243
	var v1288 int32
	_ = v1288
	var v1289 int32
	_ = v1289
	var v1291, v1291__h uint64
	_, _ = v1291, v1291__h
	var v1295, v1295__h uint64
	_, _ = v1295, v1295__h
	var v1300 int32
	_ = v1300
	var v1303 int32
	_ = v1303
	var v1308 int32
	_ = v1308
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1321 int64
	_ = v1321
	var v1322 int64
	_ = v1322
	var v1323 int64
	_ = v1323
	var v1325 int32
	_ = v1325
	var v1328 int32
	_ = v1328
	var v1365 int32
	_ = v1365
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1373 int32
	_ = v1373
	var v1376 int32
	_ = v1376
	var v1378 int32
	_ = v1378
	var v1379 int64
	_ = v1379
	var v1380 int64
	_ = v1380
	var v1382 int64
	_ = v1382
	var v1383 int64
	_ = v1383
	var v1384 int64
	_ = v1384
	var v1387 int64
	_ = v1387
	var v1390 int32
	_ = v1390
	var v1391 int64
	_ = v1391
	var v1394 int64
	_ = v1394
	var v1396 int64
	_ = v1396
	var v1398 int64
	_ = v1398
	var v1401 int64
	_ = v1401
	var v1404 int32
	_ = v1404
	var v1405 int64
	_ = v1405
	var v1410 int64
	_ = v1410
	var v1412 int64
	_ = v1412
	var v1415 int64
	_ = v1415
	var v1418 int32
	_ = v1418
	var v1419 int64
	_ = v1419
	var v1424 int64
	_ = v1424
	var v1426 int64
	_ = v1426
	var v1429 int64
	_ = v1429
	var v1431 int32
	_ = v1431
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1443 int32
	_ = v1443
	var v1444 int32
	_ = v1444
	var v1482 int32
	_ = v1482
	var v1483 int32
	_ = v1483
	var v1485 int32
	_ = v1485
	var v1530 int32
	_ = v1530
	var v1531 int32
	_ = v1531
	var v1533, v1533__h uint64
	_, _ = v1533, v1533__h
	var v1537, v1537__h uint64
	_, _ = v1537, v1537__h
	var v1542 int32
	_ = v1542
	var v1545 int32
	_ = v1545
	var v1550 int32
	_ = v1550
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1556 int32
	_ = v1556
	var v1558 int32
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1561 int32
	_ = v1561
	var v1563 int32
	_ = v1563
	var v1564 int32
	_ = v1564
	var v1566 int32
	_ = v1566
	var v1568 int32
	_ = v1568
	var v1569 int32
	_ = v1569
	var v1571 int32
	_ = v1571
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1576 int32
	_ = v1576
	var v1578 int32
	_ = v1578
	var v1579 int32
	_ = v1579
	var v1581 int32
	_ = v1581
	var v1583 int32
	_ = v1583
	var v1584 int32
	_ = v1584
	var v1586 int32
	_ = v1586
	var v1589 int32
	_ = v1589
	var v1590 int32
	_ = v1590
	var v1592 int32
	_ = v1592
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1601 int32
	_ = v1601
	var v1606 int32
	_ = v1606
	var v1609 int32
	_ = v1609
	var v1610 int32
	_ = v1610
	var v1611 int32
	_ = v1611
	var v1612 int32
	_ = v1612
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1624 int32
	_ = v1624
	var v1625 int32
	_ = v1625
	var v1626 int32
	_ = v1626
	var v1627 int32
	_ = v1627
	var v1628 int32
	_ = v1628
	var v1631 int32
	_ = v1631
	var v1632 int32
	_ = v1632
	var v1637 int32
	_ = v1637
	var v1645 int32
	_ = v1645
	var v1646 int32
	_ = v1646
	var v1648 int32
	_ = v1648
	var v1651 int32
	_ = v1651
	var v1654 int32
	_ = v1654
	var v1668 int32
	_ = v1668
	var v1674 int32
	_ = v1674
	var v1689 int32
	_ = v1689
	var v1693, v1693__h uint64
	_, _ = v1693, v1693__h
	var v1696 int64
	_ = v1696
	var v1697 int64
	_ = v1697
	var v1698 int64
	_ = v1698
	var v1699 int64
	_ = v1699
	var v1700 int64
	_ = v1700
	var v1703 int64
	_ = v1703
	var v1705 int32
	_ = v1705
	var v1708 int64
	_ = v1708
	var v1712 int64
	_ = v1712
	var v1714 int64
	_ = v1714
	var v1717 int64
	_ = v1717
	var v1719 int32
	_ = v1719
	var v1720 int32
	_ = v1720
	var v1730 int32
	_ = v1730
	var v1732 int32
	_ = v1732
	var v1770 int32
	_ = v1770
	var v1771 int32
	_ = v1771
	var v1773 int32
	_ = v1773
	var v1777 int64
	_ = v1777
	var v1778 int64
	_ = v1778
	var v1779 int32
	_ = v1779
	var v1780 int32
	_ = v1780
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1788 int64
	_ = v1788
	var v1790 int64
	_ = v1790
	var v1820 int64
	_ = v1820
	var v1822 int64
	_ = v1822
	var v1823 int64
	_ = v1823
	var v1824 int64
	_ = v1824
	var v1827 int64
	_ = v1827
	var v1834 int64
	_ = v1834
	var v1836 int64
	_ = v1836
	var v1839 int64
	_ = v1839
	var v1841 int32
	_ = v1841
	var v1844 int32
	_ = v1844
	var v1852 int32
	_ = v1852
	var v1853 int32
	_ = v1853
	var v1891 int32
	_ = v1891
	var v1892 int32
	_ = v1892
	var v1894 int32
	_ = v1894
	var v1898 int64
	_ = v1898
	var v1899 int64
	_ = v1899
	var v1900 int32
	_ = v1900
	var v1905 int32
	_ = v1905
	var v1908 int64
	_ = v1908
	var v1910 int64
	_ = v1910
	var v1940 int64
	_ = v1940
	var v1942 int64
	_ = v1942
	var v1943 int64
	_ = v1943
	var v1944 int64
	_ = v1944
	var v1947 int64
	_ = v1947
	var v1954 int64
	_ = v1954
	var v1956 int64
	_ = v1956
	var v1959 int64
	_ = v1959
	var v1961 int32
	_ = v1961
	var v1962 int32
	_ = v1962
	var v1965 int32
	_ = v1965
	var v1975 int32
	_ = v1975
	var v1976 int32
	_ = v1976
	var v2010 int32
	_ = v2010
	var v2015 int32
	_ = v2015
	var v2017 int32
	_ = v2017
	var v2023 int64
	_ = v2023
	var v2024 int64
	_ = v2024
	var v2025 int32
	_ = v2025
	var v2030 int32
	_ = v2030
	var v2033 int64
	_ = v2033
	var v2035 int64
	_ = v2035
	var v2065 int32
	_ = v2065
	var v2068 int64
	_ = v2068
	var v2070 int64
	_ = v2070
	var v2071 int64
	_ = v2071
	var v2072 int64
	_ = v2072
	var v2076 int32
	_ = v2076
	var v2083 int64
	_ = v2083
	var v2085 int64
	_ = v2085
	var v2089 int32
	_ = v2089
	var v2091 int32
	_ = v2091
	var v2092 int32
	_ = v2092
	var v2095 int32
	_ = v2095
	var v2103 int32
	_ = v2103
	var v2104 int32
	_ = v2104
	var v2138 int32
	_ = v2138
	var v2143 int32
	_ = v2143
	var v2145 int32
	_ = v2145
	var v2151 int32
	_ = v2151
	var v2152 int32
	_ = v2152
	var v2153 int32
	_ = v2153
	var v2158 int32
	_ = v2158
	var v2159 int32
	_ = v2159
	var v2165 int32
	_ = v2165
	var v2198 int32
	_ = v2198
	var v2199 int32
	_ = v2199
	var v2201 int32
	_ = v2201
	var v2206 int32
	_ = v2206
	var v2207 int32
	_ = v2207
	var v2209 int32
	_ = v2209
	var v2211 int32
	_ = v2211
	var v2213 int32
	_ = v2213
	var v2215 int32
	_ = v2215
	var v2217 int32
	_ = v2217
	var v2219 int32
	_ = v2219
	var v2225 int64
	_ = v2225
	var v2226 int64
	_ = v2226
	var v2227 int64
	_ = v2227
	var v2228 int64
	_ = v2228
	var v2229 int64
	_ = v2229
	var v2232 int64
	_ = v2232
	var v2234 int32
	_ = v2234
	var v2237 int64
	_ = v2237
	var v2241 int64
	_ = v2241
	var v2243 int64
	_ = v2243
	var v2246 int64
	_ = v2246
	var v2248 int32
	_ = v2248
	var v2249 int32
	_ = v2249
	var v2251 int32
	_ = v2251
	var v2252 int32
	_ = v2252
	var v2262 int32
	_ = v2262
	var v2269 int32
	_ = v2269
	var v2271 int32
	_ = v2271
	var v2309 int32
	_ = v2309
	var v2310 int32
	_ = v2310
	var v2312 int32
	_ = v2312
	var v2316 int64
	_ = v2316
	var v2317 int64
	_ = v2317
	var v2318 int32
	_ = v2318
	var v2319 int32
	_ = v2319
	var v2323 int32
	_ = v2323
	var v2324 int32
	_ = v2324
	var v2327 int64
	_ = v2327
	var v2329 int64
	_ = v2329
	var v2359 int64
	_ = v2359
	var v2361 int64
	_ = v2361
	var v2362 int64
	_ = v2362
	var v2363 int64
	_ = v2363
	var v2366 int64
	_ = v2366
	var v2373 int64
	_ = v2373
	var v2375 int64
	_ = v2375
	var v2378 int64
	_ = v2378
	var v2380 int32
	_ = v2380
	var v2383 int32
	_ = v2383
	var v2391 int32
	_ = v2391
	var v2392 int32
	_ = v2392
	var v2430 int32
	_ = v2430
	var v2431 int32
	_ = v2431
	var v2433 int32
	_ = v2433
	var v2437 int64
	_ = v2437
	var v2438 int64
	_ = v2438
	var v2439 int32
	_ = v2439
	var v2444 int32
	_ = v2444
	var v2447 int64
	_ = v2447
	var v2449 int64
	_ = v2449
	var v2479 int64
	_ = v2479
	var v2481 int64
	_ = v2481
	var v2482 int64
	_ = v2482
	var v2483 int64
	_ = v2483
	var v2486 int64
	_ = v2486
	var v2493 int64
	_ = v2493
	var v2495 int64
	_ = v2495
	var v2498 int64
	_ = v2498
	var v2500 int32
	_ = v2500
	var v2501 int32
	_ = v2501
	var v2504 int32
	_ = v2504
	var v2514 int32
	_ = v2514
	var v2515 int32
	_ = v2515
	var v2549 int32
	_ = v2549
	var v2554 int32
	_ = v2554
	var v2556 int32
	_ = v2556
	var v2562 int64
	_ = v2562
	var v2563 int64
	_ = v2563
	var v2564 int32
	_ = v2564
	var v2569 int32
	_ = v2569
	var v2572 int64
	_ = v2572
	var v2574 int64
	_ = v2574
	var v2604 int32
	_ = v2604
	var v2607 int64
	_ = v2607
	var v2609 int64
	_ = v2609
	var v2610 int64
	_ = v2610
	var v2611 int64
	_ = v2611
	var v2615 int32
	_ = v2615
	var v2622 int64
	_ = v2622
	var v2624 int64
	_ = v2624
	var v2628 int32
	_ = v2628
	var v2630 int32
	_ = v2630
	var v2631 int32
	_ = v2631
	var v2634 int32
	_ = v2634
	var v2642 int32
	_ = v2642
	var v2643 int32
	_ = v2643
	var v2677 int32
	_ = v2677
	var v2682 int32
	_ = v2682
	var v2684 int32
	_ = v2684
	var v2690 int32
	_ = v2690
	var v2691 int32
	_ = v2691
	var v2692 int32
	_ = v2692
	var v2697 int32
	_ = v2697
	var v2698 int32
	_ = v2698
	var v2707 int32
	_ = v2707
	var v2737 int32
	_ = v2737
	var v2738 int32
	_ = v2738
	var v2740 int32
	_ = v2740
	var v2745 int32
	_ = v2745
	var v2746 int32
	_ = v2746
	var v2748 int32
	_ = v2748
	var v2750 int32
	_ = v2750
	var v2752 int32
	_ = v2752
	var v2754 int32
	_ = v2754
	var v2757 int32
	_ = v2757
	var v2759 int32
	_ = v2759
	var v2760 int32
	_ = v2760
	var v2770 int32
	_ = v2770
	var v2810 int32
	_ = v2810
	var v2812 int32
	_ = v2812
	var v2813 int32
	_ = v2813
	var v2819 int32
	_ = v2819
	var v2824 int32
	_ = v2824
	var v2825 int32
	_ = v2825
	var v2830 int32
	_ = v2830
	var v2865 int32
	_ = v2865
	var v2872 int32
	_ = v2872
	var v2873 int32
	_ = v2873
	var v2874 int32
	_ = v2874
	var v2877 int32
	_ = v2877
	var v2879 int32
	_ = v2879
	var v2913 int32
	_ = v2913
	var v2918 int32
	_ = v2918
	var v2954 int32
	_ = v2954
	var v2997 int32
	_ = v2997
	v18, v18__h = 0x0, 0x0
	v40 = m.G0
	v42 = v40 - int32(96)
	m.G0 = v42
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v44 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v49 = F_my_malloc(m, v47, int32(16))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v121 = v44
	goto L3
L3:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v149
	v151 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 100, 4))) = v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 72, 4))) = v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 44, 4))) = v151
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 20, 4)))
	if v160 == v151 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	return int32(0)
L5:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v49
	v57 = v49 + int32(8)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v69 = v57
	goto L6
L6:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v104 = v69 + v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v104
	if base.Ui32(v104) < base.Ui32(v57+v58*(v59-int32(1))) {
		v69 = v104
		goto L6
	} else {
		goto L8
	}
L7:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v57
	v121 = v57
	goto L3
L8:
	;
	goto L7
L9:
	;
	m.G0 = v42 + int32(96)
	return v2997
L10:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v166 = F_my_malloc(m, v164, int32(16))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L4
	} else {
		goto L13
	}
L11:
	;
	v243 = v160
	goto L12
L12:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 20, 4))) = v266
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4))) = int32(1)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 8, 4))) = v271
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4))) = v274
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 16, 4))) = v277
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 28, 4))) = int32(0)
	v284 = v243 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 20, 4))) = v280
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v287 == v288 {
		v2918 = l3
		goto L18
	} else {
		goto L19
	}
L13:
	;
	if v166 == int32(0) {
		v2997 = int32(1)
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4))) = v166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4))) = v166
	v174 = v166 + int32(8)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4)))
	v186 = v174
	goto L15
L15:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	v221 = v186 + v220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4))) = v221
	if base.Ui32(v221) < base.Ui32(v174+v175*(v176-int32(1))) {
		v186 = v221
		goto L15
	} else {
		goto L17
	}
L16:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 20, 4))) = v174
	v243 = v174
	goto L12
L17:
	;
	goto L16
L18:
	;
	v2954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2918)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = v2954
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2918)), 0, 4))) = v243
	v2997 = int32(0)
	goto L9
L19:
	;
	v291 = v42 + int32(44)
	v293 = v42 + int32(20)
	v295 = v42 + int32(68)
	v297 = v42 + int32(48)
	v299 = v297 | int32(8)
	v303 = v297 | int32(12)
	v305 = v288
	v308 = l3
	v310 = int32(0)
	v318 = v287
	goto L20
L20:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v344 == v318 {
		v2918 = v308
		goto L18
	} else {
		goto L22
	}
L21:
	;
	v2918 = v2877
	goto L18
L22:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
	if v310 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v2913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2877)), 0, 4)))
	if v2913 != v2874 {
		v305 = v2874
		v308 = v2877
		v310 = v2879
		v318 = v2913
		goto L20
	} else {
		goto L256
	}
L24:
	;
	if v346 != int32(1) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	switch v346 - int32(1) {
	case 0:
		goto L33
	case 1:
		v2874 = v305
		v2877 = v318
		v2879 = int32(0)
		goto L23
	default:
		goto L32
	}
L27:
	;
	v2874 = v305
	v2877 = v318
	v2879 = int32(0)
	goto L23
L28:
	;
	goto L29
L29:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 28, 4)))
	v2874 = v305
	v2877 = v318
	v2879 = v350
	goto L23
L30:
	;
	if v2830 == int32(0) {
		goto L250
	} else {
		goto L251
	}
L31:
	;
	if base.Ui32(v2812) < base.Ui32(v2813) {
		goto L244
	} else {
		goto L245
	}
L32:
	;
	v1611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	v1612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 44, 4)))
	if v1612 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L33:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318+int32(24))), 0, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 44, 4)))
	if v358 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v366 = m.G0
	v367 = int32(48)
	v368 = v366 - v367
	m.G0 = v368
	v370 = int32(40)
	v371 = v368 + v370
	v372 = int32(2)
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 8, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 20, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 20, 4)))
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v371, v372, v374+v370, v378+v370)
	mBase = m.M
	v383 = v368 + int32(32)
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v383, v372, v374+v367, v378+v367)
	mBase = m.M
	v391 = v368 + int32(16)
	v392 = int32(4)
	v394 = int32(12)
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v391, v377+v392, v373+v394)
	mBase = m.M
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 8, 4)))
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v368, v397+v394, v400+v392)
	mBase = m.M
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v357+int32(28), v392, v391, v368)
	mBase = m.M
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 8, 4)))
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v391, v371, v414+v394)
	mBase = m.M
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 8, 4)))
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v368, v383, v420+v392)
	mBase = m.M
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v357+v394, v392, v391, v368)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 44, 4))) = int32(1)
	m.G0 = v368 + v367
	goto L37
L35:
	;
	goto L36
L36:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 44, 4)))
	if v435 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L36
L38:
	;
	v443 = m.G0
	v444 = int32(48)
	v445 = v443 - v444
	m.G0 = v445
	v447 = int32(40)
	v448 = v445 + v447
	v449 = int32(2)
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 8, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 20, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 4, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 20, 4)))
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v448, v449, v451+v447, v455+v447)
	mBase = m.M
	v460 = v445 + int32(32)
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v460, v449, v451+v444, v455+v444)
	mBase = m.M
	v468 = v445 + int32(16)
	v469 = int32(4)
	v471 = int32(12)
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v468, v454+v469, v450+v471)
	mBase = m.M
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 4, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 8, 4)))
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v445, v474+v471, v477+v469)
	mBase = m.M
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v354+int32(28), v469, v468, v445)
	mBase = m.M
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 8, 4)))
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v468, v448, v491+v471)
	mBase = m.M
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 8, 4)))
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v445, v460, v497+v469)
	mBase = m.M
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v354+v471, v469, v468, v445)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 44, 4))) = int32(1)
	m.G0 = v445 + v444
	goto L41
L39:
	;
	goto L40
L40:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 100, 4)))
	if v512 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L40
L42:
	;
	F__ZN19Gcalc_scan_iterator17intersection_info9do_calc_yEv(m, v357)
	mBase = m.M
	goto L44
L43:
	;
	goto L44
L44:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 100, 4)))
	if v516 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	F__ZN19Gcalc_scan_iterator17intersection_info9do_calc_yEv(m, v354)
	mBase = m.M
	goto L47
L46:
	;
	goto L47
L47:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 8))) = int64(0)
	v522, v522__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v42, int32(64), v522, v522__h)
	base.Simd_p_v128_store(m, v42, int32(48), v522, v522__h)
	v528 = v357 + int32(76)
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 28, 4)))
	v533 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 32, 4))))
	v534 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 36, 4))))
	v535 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 40, 4))))
	v537 = v295
	v540 = int32(6)
	goto L48
L48:
	;
	v577 = v540 - int32(1)
	if v577 != 0 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	v747, v747__h = base.Simd_p_v128_load_rng(m, v42, int32(56), int32(56), int32(32))
	v750, v750__h = 0xffff0000ffff, 0xffff0000ffff
	v753 = v42 + int32(72)
	v755, v755__h = base.Simd_p_v128_load_nc(m, v753, int32(0))
	__sv1, __sv1__h = base.Simd_p_fx456(m, v747, v747__h, 0x0, 0x0, v750, v750__h, v755, v755__h, v18, v18__h)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L62
	} else {
		goto L63
	}
L50:
	;
	v590 = v42 + int32(48) + v577<<(uint(int32(2))%32)
	v592 = v590 + int32(16)
	v593 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4))))
	v594 = base.I64_extend_i32_u(v585)
	v596 = v593 + v594*v535
	v597 = int64(1000000000)
	v598 = base.I64_div_u_s(v596, v597)
	v601 = v596 - v598*v597
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4))) = uint32(v601)
	v604 = v590 + int32(12)
	v605 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4))))
	v608 = int64(4294967295)
	v610 = v605 + v594*v534 + v598&v608
	v612 = base.I64_div_u_s(v610, v597)
	v615 = v610 - v612*v597
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4))) = uint32(v615)
	v618 = v590 + int32(8)
	v619 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4))))
	v624 = v619 + v594*v533 + v612&v608
	v626 = base.I64_div_u_s(v624, v597)
	v629 = v624 - v626*v597
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4))) = uint32(v629)
	v632 = v590 + int32(4)
	v633 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 4))))
	v638 = v633 + v594*base.I64_extend_i32_u(v529&int32(2147483647)) + v626&v608
	v640 = base.I64_div_u_s(v638, v597)
	v643 = v638 - v640*v597
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 4))) = uint32(v643)
	v645 = base.I32_wrap_i64(v640)
	if v645 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528+v577<<(uint(int32(2))%32))), 0, 4)))
	v585 = v581
	goto L50
L52:
	;
	goto L53
L53:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4)))
	v585 = v582 & int32(2147483647)
	goto L50
L54:
	;
	if v577 != 0 {
		v537 = v537 - int32(4)
		v540 = v577
		goto L48
	} else {
		goto L60
	}
L55:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4)))
	v649 = v648 + v645
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4))) = v649
	if base.Ui32(v649) < base.Ui32(int32(1000000000)) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v657 = v649
	v658 = v537
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 4))) = v657 - int32(1000000000)
	v696 = v658 - int32(4)
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 4)))
	v699 = v697 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 4))) = v699
	if base.Ui32(int32(999999999)) < base.Ui32(v699) {
		v657 = v699
		v658 = v696
		goto L57
	} else {
		goto L59
	}
L58:
	;
	goto L54
L59:
	;
	goto L58
L60:
	;
	goto L49
L61:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v42, int32(16), v522, v522__h)
	base.Simd_p_v128_store(m, v42, int32(0), v522, v522__h)
	v778 = v354 + int32(76)
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 28, 4)))
	v783 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 32, 4))))
	v784 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 36, 4))))
	v785 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 40, 4))))
	v787 = v293
	v790 = int32(6)
	goto L66
L62:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4)))
	v768 = (v764^v529)&int32(-2147483648) | v745
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4))) = v768
	v770 = v768
	goto L61
L63:
	;
	if v744 != 0 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v760 = int32(0)
	if v745 == v760 {
		v770 = v760
		goto L61
	} else {
		goto L65
	}
L65:
	;
	goto L62
L66:
	;
	v827 = v790 - int32(1)
	if v827 != 0 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v995, v995__h = base.Simd_p_v128_load_rng(m, v42, int32(8), int32(8), int32(32))
	v999 = v42 + int32(24)
	v1001, v1001__h = base.Simd_p_v128_load_nc(m, v999, int32(0))
	__sv2, __sv2__h = base.Simd_p_fx457(m, v995, v995__h, v18, v18__h, v750, v750__h, v1001, v1001__h)
	if base.Simd_p_v128_any_true(__sv2, __sv2__h) != 0 {
		goto L80
	} else {
		goto L81
	}
L68:
	;
	v838 = v42 + v827<<(uint(int32(2))%32)
	v840 = v838 + int32(16)
	v841 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4))))
	v842 = base.I64_extend_i32_u(v835)
	v844 = v841 + v842*v785
	v845 = int64(1000000000)
	v846 = base.I64_div_u_s(v844, v845)
	v849 = v844 - v846*v845
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4))) = uint32(v849)
	v852 = v838 + int32(12)
	v853 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 0, 4))))
	v856 = int64(4294967295)
	v858 = v853 + v842*v784 + v846&v856
	v860 = base.I64_div_u_s(v858, v845)
	v863 = v858 - v860*v845
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 0, 4))) = uint32(v863)
	v866 = v838 + int32(8)
	v867 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 0, 4))))
	v872 = v867 + v842*v783 + v860&v856
	v874 = base.I64_div_u_s(v872, v845)
	v877 = v872 - v874*v845
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 0, 4))) = uint32(v877)
	v880 = v838 + int32(4)
	v881 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 0, 4))))
	v886 = v881 + v842*base.I64_extend_i32_u(v779&int32(2147483647)) + v874&v856
	v888 = base.I64_div_u_s(v886, v845)
	v891 = v886 - v888*v845
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 0, 4))) = uint32(v891)
	v893 = base.I32_wrap_i64(v888)
	if v893 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778+v827<<(uint(int32(2))%32))), 0, 4)))
	v835 = v831
	goto L68
L70:
	;
	goto L71
L71:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 4)))
	v835 = v832 & int32(2147483647)
	goto L68
L72:
	;
	if v827 != 0 {
		v787 = v787 - int32(4)
		v790 = v827
		goto L66
	} else {
		goto L78
	}
L73:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 0, 4)))
	v897 = v896 + v893
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 0, 4))) = v897
	if base.Ui32(v897) < base.Ui32(int32(1000000000)) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v905 = v897
	v906 = v787
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4))) = v905 - int32(1000000000)
	v944 = v906 - int32(4)
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 0, 4)))
	v947 = v945 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 0, 4))) = v947
	if base.Ui32(int32(999999999)) < base.Ui32(v947) {
		v905 = v947
		v906 = v944
		goto L75
	} else {
		goto L77
	}
L76:
	;
	goto L72
L77:
	;
	goto L76
L78:
	;
	goto L67
L79:
	;
	if v770 != v1014 {
		v2812 = v1014
		v2813 = v770
		goto L31
	} else {
		goto L84
	}
L80:
	;
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 4)))
	v1014 = (v1009^v779)&int32(-2147483648) | v993
	goto L79
L81:
	;
	if v992 != 0 {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v1006 = int32(0)
	if v993 == v1006 {
		v1014 = v1006
		goto L79
	} else {
		goto L83
	}
L83:
	;
	goto L80
L84:
	;
	if v744 != v992 {
		v2812 = v992
		v2813 = v744
		goto L31
	} else {
		goto L85
	}
L85:
	;
	v1017 = int32(0)
	v1018 = base.Simd_p_i32x4_extract_lane(v747, v747__h, v1017)
	v1020 = base.Simd_p_i32x4_extract_lane(v995, v995__h, v1017)
	if v1018 != v1020 {
		v2812 = v1020
		v2813 = v1018
		goto L31
	} else {
		goto L86
	}
L86:
	;
	v1022 = int32(1)
	v1023 = base.Simd_p_i32x4_extract_lane(v747, v747__h, v1022)
	v1025 = base.Simd_p_i32x4_extract_lane(v995, v995__h, v1022)
	if v1023 != v1025 {
		v2812 = v1025
		v2813 = v1023
		goto L31
	} else {
		goto L87
	}
L87:
	;
	v1027 = int32(2)
	v1028 = base.Simd_p_i32x4_extract_lane(v747, v747__h, v1027)
	v1030 = base.Simd_p_i32x4_extract_lane(v995, v995__h, v1027)
	if v1028 != v1030 {
		v2812 = v1030
		v2813 = v1028
		goto L31
	} else {
		goto L88
	}
L88:
	;
	v1032 = int32(3)
	v1033 = base.Simd_p_i32x4_extract_lane(v747, v747__h, v1032)
	v1035 = base.Simd_p_i32x4_extract_lane(v995, v995__h, v1032)
	if v1033 != v1035 {
		v2812 = v1035
		v2813 = v1033
		goto L31
	} else {
		goto L89
	}
L89:
	;
	v1037 = int32(0)
	v1038 = base.Simd_p_i32x4_extract_lane(v755, v755__h, v1037)
	v1040 = base.Simd_p_i32x4_extract_lane(v1001, v1001__h, v1037)
	if v1038 != v1040 {
		v2812 = v1040
		v2813 = v1038
		goto L31
	} else {
		goto L90
	}
L90:
	;
	v1042 = int32(1)
	v1043 = base.Simd_p_i32x4_extract_lane(v755, v755__h, v1042)
	v1045 = base.Simd_p_i32x4_extract_lane(v1001, v1001__h, v1042)
	if v1043 != v1045 {
		v2812 = v1045
		v2813 = v1043
		goto L31
	} else {
		goto L91
	}
L91:
	;
	v1047 = int32(2)
	v1048 = base.Simd_p_i32x4_extract_lane(v755, v755__h, v1047)
	v1050 = base.Simd_p_i32x4_extract_lane(v1001, v1001__h, v1047)
	if v1048 != v1050 {
		v2812 = v1050
		v2813 = v1048
		goto L31
	} else {
		goto L92
	}
L92:
	;
	v1052 = int32(3)
	v1053 = base.Simd_p_i32x4_extract_lane(v755, v755__h, v1052)
	v1055 = base.Simd_p_i32x4_extract_lane(v1001, v1001__h, v1052)
	if v1053 != v1055 {
		v2812 = v1055
		v2813 = v1053
		goto L31
	} else {
		goto L93
	}
L93:
	;
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 72, 4)))
	if v1057 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	F__ZN19Gcalc_scan_iterator17intersection_info9do_calc_xEv(m, v357)
	mBase = m.M
	goto L96
L95:
	;
	goto L96
L96:
	;
	v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 72, 4)))
	if v1061 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	F__ZN19Gcalc_scan_iterator17intersection_info9do_calc_xEv(m, v354)
	mBase = m.M
	goto L99
L98:
	;
	goto L99
L99:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 8))) = int64(0)
	base.Simd_p_v128_store(m, v42, int32(64), v522, v522__h)
	v1069 = int32(48)
	base.Simd_p_v128_store(m, v42, v1069, v522, v522__h)
	v1072 = v357 + v1069
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 28, 4)))
	v1077 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 32, 4))))
	v1078 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 36, 4))))
	v1079 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 40, 4))))
	v1081 = v295
	v1084 = int32(6)
	goto L100
L100:
	;
	v1121 = v1084 - int32(1)
	if v1121 != 0 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	v1288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4)))
	v1289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	v1291, v1291__h = base.Simd_p_v128_load_rng(m, v42, int32(56), int32(56), int32(32))
	v1295, v1295__h = base.Simd_p_v128_load_nc(m, v753, int32(0))
	__sv3, __sv3__h = base.Simd_p_fx457(m, v1291, v1291__h, v18, v18__h, v750, v750__h, v1295, v1295__h)
	if base.Simd_p_v128_any_true(__sv3, __sv3__h) != 0 {
		goto L114
	} else {
		goto L115
	}
L102:
	;
	v1134 = v42 + int32(48) + v1121<<(uint(int32(2))%32)
	v1136 = v1134 + int32(16)
	v1137 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136)), 0, 4))))
	v1138 = base.I64_extend_i32_u(v1129)
	v1140 = v1137 + v1138*v1079
	v1141 = int64(1000000000)
	v1142 = base.I64_div_u_s(v1140, v1141)
	v1145 = v1140 - v1142*v1141
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136)), 0, 4))) = uint32(v1145)
	v1148 = v1134 + int32(12)
	v1149 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1148)), 0, 4))))
	v1152 = int64(4294967295)
	v1154 = v1149 + v1138*v1078 + v1142&v1152
	v1156 = base.I64_div_u_s(v1154, v1141)
	v1159 = v1154 - v1156*v1141
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1148)), 0, 4))) = uint32(v1159)
	v1162 = v1134 + int32(8)
	v1163 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 0, 4))))
	v1168 = v1163 + v1138*v1077 + v1156&v1152
	v1170 = base.I64_div_u_s(v1168, v1141)
	v1173 = v1168 - v1170*v1141
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 0, 4))) = uint32(v1173)
	v1176 = v1134 + int32(4)
	v1177 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 0, 4))))
	v1182 = v1177 + v1138*base.I64_extend_i32_u(v1073&int32(2147483647)) + v1170&v1152
	v1184 = base.I64_div_u_s(v1182, v1141)
	v1187 = v1182 - v1184*v1141
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 0, 4))) = uint32(v1187)
	v1189 = base.I32_wrap_i64(v1184)
	if v1189 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072+v1121<<(uint(int32(2))%32))), 0, 4)))
	v1129 = v1125
	goto L102
L104:
	;
	goto L105
L105:
	;
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 0, 4)))
	v1129 = v1126 & int32(2147483647)
	goto L102
L106:
	;
	if v1121 != 0 {
		v1081 = v1081 - int32(4)
		v1084 = v1121
		goto L100
	} else {
		goto L112
	}
L107:
	;
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134)), 0, 4)))
	v1193 = v1192 + v1189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134)), 0, 4))) = v1193
	if base.Ui32(v1193) < base.Ui32(int32(1000000000)) {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v1201 = v1193
	v1202 = v1081
	goto L109
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 0, 4))) = v1201 - int32(1000000000)
	v1240 = v1202 - int32(4)
	v1241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 0, 4)))
	v1243 = v1241 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 0, 4))) = v1243
	if base.Ui32(int32(999999999)) < base.Ui32(v1243) {
		v1201 = v1243
		v1202 = v1240
		goto L109
	} else {
		goto L111
	}
L110:
	;
	goto L106
L111:
	;
	goto L110
L112:
	;
	goto L101
L113:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v42, int32(16), v522, v522__h)
	base.Simd_p_v128_store(m, v42, int32(0), v522, v522__h)
	v1316 = v354 + int32(48)
	v1317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 28, 4)))
	v1321 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 32, 4))))
	v1322 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 36, 4))))
	v1323 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 40, 4))))
	v1325 = v293
	v1328 = int32(6)
	goto L118
L114:
	;
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 0, 4)))
	v1308 = (v1303^v1073)&int32(-2147483648) | v1289
	goto L113
L115:
	;
	if v1288 != 0 {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v1300 = int32(0)
	if v1289 == v1300 {
		v1308 = v1300
		goto L113
	} else {
		goto L117
	}
L117:
	;
	goto L114
L118:
	;
	v1365 = v1328 - int32(1)
	if v1365 != 0 {
		goto L121
	} else {
		goto L122
	}
L119:
	;
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v1531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v1533, v1533__h = base.Simd_p_v128_load_rng(m, v42, int32(8), int32(8), int32(32))
	v1537, v1537__h = base.Simd_p_v128_load_nc(m, v999, int32(0))
	__sv4, __sv4__h = base.Simd_p_fx457(m, v1533, v1533__h, v18, v18__h, v750, v750__h, v1537, v1537__h)
	if base.Simd_p_v128_any_true(__sv4, __sv4__h) != 0 {
		goto L132
	} else {
		goto L133
	}
L120:
	;
	v1376 = v42 + v1365<<(uint(int32(2))%32)
	v1378 = v1376 + int32(16)
	v1379 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1378)), 0, 4))))
	v1380 = base.I64_extend_i32_u(v1373)
	v1382 = v1379 + v1380*v1323
	v1383 = int64(1000000000)
	v1384 = base.I64_div_u_s(v1382, v1383)
	v1387 = v1382 - v1384*v1383
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1378)), 0, 4))) = uint32(v1387)
	v1390 = v1376 + int32(12)
	v1391 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390)), 0, 4))))
	v1394 = int64(4294967295)
	v1396 = v1391 + v1380*v1322 + v1384&v1394
	v1398 = base.I64_div_u_s(v1396, v1383)
	v1401 = v1396 - v1398*v1383
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390)), 0, 4))) = uint32(v1401)
	v1404 = v1376 + int32(8)
	v1405 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 0, 4))))
	v1410 = v1405 + v1380*v1321 + v1398&v1394
	v1412 = base.I64_div_u_s(v1410, v1383)
	v1415 = v1410 - v1412*v1383
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 0, 4))) = uint32(v1415)
	v1418 = v1376 + int32(4)
	v1419 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1418)), 0, 4))))
	v1424 = v1419 + v1380*base.I64_extend_i32_u(v1317&int32(2147483647)) + v1412&v1394
	v1426 = base.I64_div_u_s(v1424, v1383)
	v1429 = v1424 - v1426*v1383
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1418)), 0, 4))) = uint32(v1429)
	v1431 = base.I32_wrap_i64(v1426)
	if v1431 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L121:
	;
	v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316+v1365<<(uint(int32(2))%32))), 0, 4)))
	v1373 = v1369
	goto L120
L122:
	;
	goto L123
L123:
	;
	v1370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316)), 0, 4)))
	v1373 = v1370 & int32(2147483647)
	goto L120
L124:
	;
	if v1365 != 0 {
		v1325 = v1325 - int32(4)
		v1328 = v1365
		goto L118
	} else {
		goto L130
	}
L125:
	;
	v1434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1376)), 0, 4)))
	v1435 = v1434 + v1431
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1376)), 0, 4))) = v1435
	if base.Ui32(v1435) < base.Ui32(int32(1000000000)) {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v1443 = v1435
	v1444 = v1325
	goto L127
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1444)), 0, 4))) = v1443 - int32(1000000000)
	v1482 = v1444 - int32(4)
	v1483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 0, 4)))
	v1485 = v1483 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 0, 4))) = v1485
	if base.Ui32(int32(999999999)) < base.Ui32(v1485) {
		v1443 = v1485
		v1444 = v1482
		goto L127
	} else {
		goto L129
	}
L128:
	;
	goto L124
L129:
	;
	goto L128
L130:
	;
	goto L119
L131:
	;
	if v1308 != v1550 {
		v1594 = v1550
		v1595 = v1308
		goto L137
	} else {
		goto L138
	}
L132:
	;
	v1545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316)), 0, 4)))
	v1550 = (v1545^v1317)&int32(-2147483648) | v1531
	goto L131
L133:
	;
	if v1530 != 0 {
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v1542 = int32(0)
	if v1531 == v1542 {
		v1550 = v1542
		goto L131
	} else {
		goto L135
	}
L135:
	;
	goto L132
L136:
	;
	v1610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 28, 4)))
	v2830 = v1609
	v2865 = v1610
	goto L30
L137:
	;
	if base.Ui32(v1594) < base.Ui32(v1595) {
		goto L148
	} else {
		goto L149
	}
L138:
	;
	if v1288 != v1530 {
		v1594 = v1530
		v1595 = v1288
		goto L137
	} else {
		goto L139
	}
L139:
	;
	v1553 = int32(0)
	v1554 = base.Simd_p_i32x4_extract_lane(v1291, v1291__h, v1553)
	v1556 = base.Simd_p_i32x4_extract_lane(v1533, v1533__h, v1553)
	if v1554 != v1556 {
		v1594 = v1556
		v1595 = v1554
		goto L137
	} else {
		goto L140
	}
L140:
	;
	v1558 = int32(1)
	v1559 = base.Simd_p_i32x4_extract_lane(v1291, v1291__h, v1558)
	v1561 = base.Simd_p_i32x4_extract_lane(v1533, v1533__h, v1558)
	if v1559 != v1561 {
		v1594 = v1561
		v1595 = v1559
		goto L137
	} else {
		goto L141
	}
L141:
	;
	v1563 = int32(2)
	v1564 = base.Simd_p_i32x4_extract_lane(v1291, v1291__h, v1563)
	v1566 = base.Simd_p_i32x4_extract_lane(v1533, v1533__h, v1563)
	if v1564 != v1566 {
		v1594 = v1566
		v1595 = v1564
		goto L137
	} else {
		goto L142
	}
L142:
	;
	v1568 = int32(3)
	v1569 = base.Simd_p_i32x4_extract_lane(v1291, v1291__h, v1568)
	v1571 = base.Simd_p_i32x4_extract_lane(v1533, v1533__h, v1568)
	if v1569 != v1571 {
		v1594 = v1571
		v1595 = v1569
		goto L137
	} else {
		goto L143
	}
L143:
	;
	v1573 = int32(0)
	v1574 = base.Simd_p_i32x4_extract_lane(v1295, v1295__h, v1573)
	v1576 = base.Simd_p_i32x4_extract_lane(v1537, v1537__h, v1573)
	if v1574 != v1576 {
		v1594 = v1576
		v1595 = v1574
		goto L137
	} else {
		goto L144
	}
L144:
	;
	v1578 = int32(1)
	v1579 = base.Simd_p_i32x4_extract_lane(v1295, v1295__h, v1578)
	v1581 = base.Simd_p_i32x4_extract_lane(v1537, v1537__h, v1578)
	if v1579 != v1581 {
		v1594 = v1581
		v1595 = v1579
		goto L137
	} else {
		goto L145
	}
L145:
	;
	v1583 = int32(2)
	v1584 = base.Simd_p_i32x4_extract_lane(v1295, v1295__h, v1583)
	v1586 = base.Simd_p_i32x4_extract_lane(v1537, v1537__h, v1583)
	if v1584 != v1586 {
		v1594 = v1586
		v1595 = v1584
		goto L137
	} else {
		goto L146
	}
L146:
	;
	v1589 = int32(3)
	v1590 = base.Simd_p_i32x4_extract_lane(v1295, v1295__h, v1589)
	v1592 = base.Simd_p_i32x4_extract_lane(v1537, v1537__h, v1589)
	if v1590 == v1592 {
		v1609 = int32(0)
		goto L136
	} else {
		goto L147
	}
L147:
	;
	v1594 = v1592
	v1595 = v1590
	goto L137
L148:
	;
	v1601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 28, 4)))
	v2830 = v1308>>(uint(int32(31))%32) | int32(1)
	v2865 = v1601
	goto L30
L149:
	;
	goto L150
L150:
	;
	if int32(0) <= v1550 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v1606 = int32(-1)
	goto L153
L152:
	;
	v1606 = int32(1)
	goto L153
L153:
	;
	v1609 = v1606
	goto L136
L154:
	;
	v1620 = m.G0
	v1621 = int32(48)
	v1622 = v1620 - v1621
	m.G0 = v1622
	v1624 = int32(40)
	v1625 = v1622 + v1624
	v1626 = int32(2)
	v1627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 8, 4)))
	v1628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1627)), 20, 4)))
	v1631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 4, 4)))
	v1632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1631)), 20, 4)))
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v1625, v1626, v1628+v1624, v1632+v1624)
	mBase = m.M
	v1637 = v1622 + int32(32)
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v1637, v1626, v1628+v1621, v1632+v1621)
	mBase = m.M
	v1645 = v1622 + int32(16)
	v1646 = int32(4)
	v1648 = int32(12)
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v1645, v1631+v1646, v1627+v1648)
	mBase = m.M
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 4, 4)))
	v1654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 8, 4)))
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v1622, v1651+v1648, v1654+v1646)
	mBase = m.M
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v1611+int32(28), v1646, v1645, v1622)
	mBase = m.M
	v1668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 8, 4)))
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v1645, v1625, v1668+v1648)
	mBase = m.M
	v1674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 8, 4)))
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v1622, v1637, v1674+v1646)
	mBase = m.M
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v1611+v1648, v1646, v1645, v1622)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 44, 4))) = int32(1)
	m.G0 = v1622 + v1621
	goto L157
L155:
	;
	goto L156
L156:
	;
	v1689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 100, 4)))
	if v1689 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	goto L156
L158:
	;
	F__ZN19Gcalc_scan_iterator17intersection_info9do_calc_yEv(m, v1611)
	mBase = m.M
	goto L160
L159:
	;
	goto L160
L160:
	;
	v1693, v1693__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v42, int32(48), v1693, v1693__h)
	v1696 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 52, 4))))
	v1697 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 40, 4))))
	v1698 = v1696 * v1697
	v1699 = int64(1000000000)
	v1700 = base.I64_div_u_s(v1698, v1699)
	v1703 = v1698 - v1700*v1699
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 4))) = uint32(v1703)
	v1705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 48, 4)))
	v1708 = base.I64_extend_i32_u(v1705 & int32(2147483647))
	v1712 = v1697*v1708 + v1700&int64(4294967295)
	v1714 = base.I64_div_u_s(v1712, v1699)
	v1717 = v1712 - v1714*v1699
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 4))) = uint32(v1717)
	v1719 = int32(0)
	v1720 = base.I32_wrap_i64(v1714)
	if v1720 == v1719 {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	v1820 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 36, 4))))
	v1822 = v1788*v1820 + v1790
	v1823 = int64(1000000000)
	v1824 = base.I64_div_u_s(v1822, v1823)
	v1827 = v1822 - v1824*v1823
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 4))) = uint32(v1827)
	v1834 = base.I64_extend_i32_u(v1784) + v1708*v1820 + v1824&int64(4294967295)
	v1836 = base.I64_div_u_s(v1834, v1823)
	v1839 = v1834 - v1836*v1823
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 60, 4))) = uint32(v1839)
	v1841 = base.I32_wrap_i64(v1836)
	if v1841 == int32(0) {
		v1905 = v1785
		v1908 = v1788
		v1910 = v1839
		goto L169
	} else {
		goto L170
	}
L162:
	;
	v1784 = int32(0)
	v1785 = v1719
	v1788 = v1696
	v1790 = v1717
	goto L161
L163:
	;
	goto L164
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 60, 4))) = v1720
	if base.Ui32(v1720) < base.Ui32(int32(1000000000)) {
		v1784 = v1720
		v1785 = v1719
		v1788 = v1696
		v1790 = v1717
		goto L161
	} else {
		goto L165
	}
L165:
	;
	v1730 = v1720
	v1732 = v303
	goto L166
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1732)), 0, 4))) = v1730 - int32(1000000000)
	v1770 = v1732 - int32(4)
	v1771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 0, 4)))
	v1773 = v1771 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 0, 4))) = v1773
	if base.Ui32(int32(999999999)) < base.Ui32(v1773) {
		v1730 = v1773
		v1732 = v1770
		goto L166
	} else {
		goto L168
	}
L167:
	;
	v1777 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 52, 4))))
	v1778 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 4))))
	v1779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4)))
	v1780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 60, 4)))
	v1784 = v1780
	v1785 = v1779
	v1788 = v1777
	v1790 = v1778
	goto L161
L168:
	;
	goto L167
L169:
	;
	v1940 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 32, 4))))
	v1942 = v1908*v1940 + v1910
	v1943 = int64(1000000000)
	v1944 = base.I64_div_u_s(v1942, v1943)
	v1947 = v1942 - v1944*v1943
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 60, 4))) = uint32(v1947)
	v1954 = base.I64_extend_i32_u(v1905) + v1708*v1940 + v1944&int64(4294967295)
	v1956 = base.I64_div_u_s(v1954, v1943)
	v1959 = v1954 - v1956*v1943
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4))) = uint32(v1959)
	v1961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4)))
	v1962 = base.I32_wrap_i64(v1956)
	if v1962 == int32(0) {
		v2030 = v1961
		v2033 = v1908
		v2035 = v1959
		goto L175
	} else {
		goto L176
	}
L170:
	;
	v1844 = v1785 + v1841
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4))) = v1844
	if base.Ui32(v1844) < base.Ui32(int32(1000000000)) {
		v1905 = v1844
		v1908 = v1788
		v1910 = v1839
		goto L169
	} else {
		goto L171
	}
L171:
	;
	v1852 = v1844
	v1853 = v299
	goto L172
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1853)), 0, 4))) = v1852 - int32(1000000000)
	v1891 = v1853 - int32(4)
	v1892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1891)), 0, 4)))
	v1894 = v1892 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1891)), 0, 4))) = v1894
	if base.Ui32(int32(999999999)) < base.Ui32(v1894) {
		v1852 = v1894
		v1853 = v1891
		goto L172
	} else {
		goto L174
	}
L173:
	;
	v1898 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 52, 4))))
	v1899 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 60, 4))))
	v1900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4)))
	v1905 = v1900
	v1908 = v1898
	v1910 = v1899
	goto L169
L174:
	;
	goto L173
L175:
	;
	v2065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 28, 4)))
	v2068 = base.I64_extend_i32_u(v2065 & int32(2147483647))
	v2070 = v2033*v2068 + v2035
	v2071 = int64(1000000000)
	v2072 = base.I64_div_u_s(v2070, v2071)
	v2076 = base.I32_wrap_i64(v2070 - v2072*v2071)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4))) = v2076
	v2083 = base.I64_extend_i32_u(v2030) + v1708*v2068 + v2072&int64(4294967295)
	v2085 = base.I64_div_u_s(v2083, v2071)
	v2089 = base.I32_wrap_i64(v2083 - v2085*v2071)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4))) = v2089
	v2091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	v2092 = base.I32_wrap_i64(v2085)
	if v2092 == int32(0) {
		v2158 = v2091
		v2159 = v2089
		v2165 = v2076
		goto L181
	} else {
		goto L182
	}
L176:
	;
	v1965 = v1961 + v1962
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4))) = v1965
	if base.Ui32(v1965) < base.Ui32(int32(1000000000)) {
		v2030 = v1965
		v2033 = v1908
		v2035 = v1959
		goto L175
	} else {
		goto L177
	}
L177:
	;
	v1975 = v1965
	v1976 = v42 + int32(48)
	goto L178
L178:
	;
	v2010 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976+v2010)), 0, 4))) = v1975 - int32(1000000000)
	v2015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 0, 4)))
	v2017 = v2015 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 0, 4))) = v2017
	if base.Ui32(int32(999999999)) < base.Ui32(v2017) {
		v1975 = v2017
		v1976 = v1976 - v2010
		goto L178
	} else {
		goto L180
	}
L179:
	;
	v2023 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 52, 4))))
	v2024 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4))))
	v2025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4)))
	v2030 = v2025
	v2033 = v2023
	v2035 = v2024
	goto L175
L180:
	;
	goto L179
L181:
	;
	v2198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 4)))
	v2199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 4)))
	v2201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 60, 4)))
	if v2198|v2199|(v2201|(v2165|(v2158|v2159))) != 0 {
		goto L187
	} else {
		goto L188
	}
L182:
	;
	v2095 = v2091 + v2092
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4))) = v2095
	if base.Ui32(v2095) < base.Ui32(int32(1000000000)) {
		v2158 = v2095
		v2159 = v2089
		v2165 = v2076
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v2103 = v2095
	v2104 = v291
	goto L184
L184:
	;
	v2138 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2104+v2138)), 0, 4))) = v2103 - int32(1000000000)
	v2143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2104)), 0, 4)))
	v2145 = v2143 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2104)), 0, 4))) = v2145
	if base.Ui32(int32(999999999)) < base.Ui32(v2145) {
		v2103 = v2145
		v2104 = v2104 - v2138
		goto L184
	} else {
		goto L186
	}
L185:
	;
	v2151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	v2152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4)))
	v2153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4)))
	v2158 = v2151
	v2159 = v2152
	v2165 = v2153
	goto L181
L186:
	;
	goto L185
L187:
	;
	v2206 = v2158 | (v2065^v1705)&int32(-2147483648)
	goto L189
L188:
	;
	v2206 = int32(0)
	goto L189
L189:
	;
	v2207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 76, 4)))
	if v2207 != v2206 {
		v2251 = v2207
		v2252 = v2206
		goto L193
	} else {
		goto L194
	}
L190:
	;
	v2830 = v2810
	v2865 = int32(0)
	goto L30
L191:
	;
	v2359 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 36, 4))))
	v2361 = v2327*v2359 + v2329
	v2362 = int64(1000000000)
	v2363 = base.I64_div_u_s(v2361, v2362)
	v2366 = v2361 - v2363*v2362
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 4))) = uint32(v2366)
	v2373 = base.I64_extend_i32_u(v2323) + v2237*v2359 + v2363&int64(4294967295)
	v2375 = base.I64_div_u_s(v2373, v2362)
	v2378 = v2373 - v2375*v2362
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 60, 4))) = uint32(v2378)
	v2380 = base.I32_wrap_i64(v2375)
	if v2380 == int32(0) {
		v2444 = v2324
		v2447 = v2327
		v2449 = v2378
		goto L212
	} else {
		goto L213
	}
L192:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 60, 4))) = v2249
	if base.Ui32(v2249) < base.Ui32(int32(1000000000)) {
		v2323 = v2249
		v2324 = v2248
		v2327 = v2225
		v2329 = v2246
		goto L191
	} else {
		goto L208
	}
L193:
	;
	if base.Ui32(v2251) < base.Ui32(v2252) {
		v2810 = v2206>>(uint(int32(31))%32) | int32(1)
		goto L190
	} else {
		goto L204
	}
L194:
	;
	v2209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 80, 4)))
	if v2159 != v2209 {
		v2251 = v2209
		v2252 = v2159
		goto L193
	} else {
		goto L195
	}
L195:
	;
	v2211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 84, 4)))
	if v2211 != v2165 {
		v2251 = v2211
		v2252 = v2165
		goto L193
	} else {
		goto L196
	}
L196:
	;
	v2213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 88, 4)))
	if v2213 != v2201 {
		v2251 = v2213
		v2252 = v2201
		goto L193
	} else {
		goto L197
	}
L197:
	;
	v2215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 92, 4)))
	if v2215 != v2199 {
		v2251 = v2215
		v2252 = v2199
		goto L193
	} else {
		goto L198
	}
L198:
	;
	v2217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 96, 4)))
	if v2217 != v2198 {
		v2251 = v2217
		v2252 = v2198
		goto L193
	} else {
		goto L199
	}
L199:
	;
	v2219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 72, 4)))
	if v2219 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	F__ZN19Gcalc_scan_iterator17intersection_info9do_calc_xEv(m, v1611)
	mBase = m.M
	goto L202
L201:
	;
	goto L202
L202:
	;
	base.Simd_p_v128_store(m, v42, int32(48), v1693, v1693__h)
	v2225 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 44, 4))))
	v2226 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 40, 4))))
	v2227 = v2225 * v2226
	v2228 = int64(1000000000)
	v2229 = base.I64_div_u_s(v2227, v2228)
	v2232 = v2227 - v2229*v2228
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 4))) = uint32(v2232)
	v2234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 40, 4)))
	v2237 = base.I64_extend_i32_u(v2234 & int32(2147483647))
	v2241 = v2226*v2237 + v2229&int64(4294967295)
	v2243 = base.I64_div_u_s(v2241, v2228)
	v2246 = v2241 - v2243*v2228
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 4))) = uint32(v2246)
	v2248 = int32(0)
	v2249 = base.I32_wrap_i64(v2243)
	if v2249 != 0 {
		goto L192
	} else {
		goto L203
	}
L203:
	;
	v2323 = int32(0)
	v2324 = v2248
	v2327 = v2225
	v2329 = v2246
	goto L191
L204:
	;
	if int32(0) <= v2207 {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v2262 = int32(-1)
	goto L207
L206:
	;
	v2262 = int32(1)
	goto L207
L207:
	;
	v2810 = v2262
	goto L190
L208:
	;
	v2269 = v2249
	v2271 = v303
	goto L209
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2271)), 0, 4))) = v2269 - int32(1000000000)
	v2309 = v2271 - int32(4)
	v2310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2309)), 0, 4)))
	v2312 = v2310 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2309)), 0, 4))) = v2312
	if base.Ui32(int32(999999999)) < base.Ui32(v2312) {
		v2269 = v2312
		v2271 = v2309
		goto L209
	} else {
		goto L211
	}
L210:
	;
	v2316 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 44, 4))))
	v2317 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 4))))
	v2318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4)))
	v2319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 60, 4)))
	v2323 = v2319
	v2324 = v2318
	v2327 = v2316
	v2329 = v2317
	goto L191
L211:
	;
	goto L210
L212:
	;
	v2479 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 32, 4))))
	v2481 = v2447*v2479 + v2449
	v2482 = int64(1000000000)
	v2483 = base.I64_div_u_s(v2481, v2482)
	v2486 = v2481 - v2483*v2482
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 60, 4))) = uint32(v2486)
	v2493 = base.I64_extend_i32_u(v2444) + v2237*v2479 + v2483&int64(4294967295)
	v2495 = base.I64_div_u_s(v2493, v2482)
	v2498 = v2493 - v2495*v2482
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4))) = uint32(v2498)
	v2500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4)))
	v2501 = base.I32_wrap_i64(v2495)
	if v2501 == int32(0) {
		v2569 = v2500
		v2572 = v2447
		v2574 = v2498
		goto L218
	} else {
		goto L219
	}
L213:
	;
	v2383 = v2324 + v2380
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4))) = v2383
	if base.Ui32(v2383) < base.Ui32(int32(1000000000)) {
		v2444 = v2383
		v2447 = v2327
		v2449 = v2378
		goto L212
	} else {
		goto L214
	}
L214:
	;
	v2391 = v2383
	v2392 = v299
	goto L215
L215:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2392)), 0, 4))) = v2391 - int32(1000000000)
	v2430 = v2392 - int32(4)
	v2431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2430)), 0, 4)))
	v2433 = v2431 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2430)), 0, 4))) = v2433
	if base.Ui32(int32(999999999)) < base.Ui32(v2433) {
		v2391 = v2433
		v2392 = v2430
		goto L215
	} else {
		goto L217
	}
L216:
	;
	v2437 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 44, 4))))
	v2438 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 60, 4))))
	v2439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4)))
	v2444 = v2439
	v2447 = v2437
	v2449 = v2438
	goto L212
L217:
	;
	goto L216
L218:
	;
	v2604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 28, 4)))
	v2607 = base.I64_extend_i32_u(v2604 & int32(2147483647))
	v2609 = v2572*v2607 + v2574
	v2610 = int64(1000000000)
	v2611 = base.I64_div_u_s(v2609, v2610)
	v2615 = base.I32_wrap_i64(v2609 - v2611*v2610)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4))) = v2615
	v2622 = base.I64_extend_i32_u(v2569) + v2237*v2607 + v2611&int64(4294967295)
	v2624 = base.I64_div_u_s(v2622, v2610)
	v2628 = base.I32_wrap_i64(v2622 - v2624*v2610)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4))) = v2628
	v2630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	v2631 = base.I32_wrap_i64(v2624)
	if v2631 == int32(0) {
		v2697 = v2630
		v2698 = v2628
		v2707 = v2615
		goto L224
	} else {
		goto L225
	}
L219:
	;
	v2504 = v2500 + v2501
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4))) = v2504
	if base.Ui32(v2504) < base.Ui32(int32(1000000000)) {
		v2569 = v2504
		v2572 = v2447
		v2574 = v2498
		goto L218
	} else {
		goto L220
	}
L220:
	;
	v2514 = v2504
	v2515 = v42 + int32(48)
	goto L221
L221:
	;
	v2549 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2515+v2549)), 0, 4))) = v2514 - int32(1000000000)
	v2554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2515)), 0, 4)))
	v2556 = v2554 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2515)), 0, 4))) = v2556
	if base.Ui32(int32(999999999)) < base.Ui32(v2556) {
		v2514 = v2556
		v2515 = v2515 - v2549
		goto L221
	} else {
		goto L223
	}
L222:
	;
	v2562 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 44, 4))))
	v2563 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4))))
	v2564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4)))
	v2569 = v2564
	v2572 = v2562
	v2574 = v2563
	goto L218
L223:
	;
	goto L222
L224:
	;
	v2737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 4)))
	v2738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 4)))
	v2740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 60, 4)))
	if v2737|v2738|(v2740|(v2707|(v2697|v2698))) != 0 {
		goto L230
	} else {
		goto L231
	}
L225:
	;
	v2634 = v2630 + v2631
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4))) = v2634
	if base.Ui32(v2634) < base.Ui32(int32(1000000000)) {
		v2697 = v2634
		v2698 = v2628
		v2707 = v2615
		goto L224
	} else {
		goto L226
	}
L226:
	;
	v2642 = v2634
	v2643 = v291
	goto L227
L227:
	;
	v2677 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2643+v2677)), 0, 4))) = v2642 - int32(1000000000)
	v2682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2643)), 0, 4)))
	v2684 = v2682 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2643)), 0, 4))) = v2684
	if base.Ui32(int32(999999999)) < base.Ui32(v2684) {
		v2642 = v2684
		v2643 = v2643 - v2677
		goto L227
	} else {
		goto L229
	}
L228:
	;
	v2690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	v2691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4)))
	v2692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4)))
	v2697 = v2690
	v2698 = v2691
	v2707 = v2692
	goto L224
L229:
	;
	goto L228
L230:
	;
	v2745 = v2697 | (v2604^v2234)&int32(-2147483648)
	goto L232
L231:
	;
	v2745 = int32(0)
	goto L232
L232:
	;
	v2746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 48, 4)))
	if v2746 != v2745 {
		v2759 = v2745
		v2760 = v2746
		goto L233
	} else {
		goto L234
	}
L233:
	;
	if base.Ui32(v2760) < base.Ui32(v2759) {
		v2810 = v2745>>(uint(int32(31))%32) | int32(1)
		goto L190
	} else {
		goto L240
	}
L234:
	;
	v2748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 52, 4)))
	if v2698 != v2748 {
		v2759 = v2698
		v2760 = v2748
		goto L233
	} else {
		goto L235
	}
L235:
	;
	v2750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 56, 4)))
	if v2750 != v2707 {
		v2759 = v2707
		v2760 = v2750
		goto L233
	} else {
		goto L236
	}
L236:
	;
	v2752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 60, 4)))
	if v2752 != v2740 {
		v2759 = v2740
		v2760 = v2752
		goto L233
	} else {
		goto L237
	}
L237:
	;
	v2754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 64, 4)))
	if v2754 != v2738 {
		v2759 = v2738
		v2760 = v2754
		goto L233
	} else {
		goto L238
	}
L238:
	;
	v2757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 68, 4)))
	if v2757 == v2737 {
		v2810 = int32(0)
		goto L190
	} else {
		goto L239
	}
L239:
	;
	v2759 = v2737
	v2760 = v2757
	goto L233
L240:
	;
	if int32(0) <= v2746 {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	v2770 = int32(-1)
	goto L243
L242:
	;
	v2770 = int32(1)
	goto L243
L243:
	;
	v2810 = v2770
	goto L190
L244:
	;
	v2819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 28, 4)))
	v2830 = v770>>(uint(int32(31))%32) | int32(1)
	v2865 = v2819
	goto L30
L245:
	;
	goto L246
L246:
	;
	if int32(0) <= v1014 {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	v2824 = int32(-1)
	goto L249
L248:
	;
	v2824 = int32(1)
	goto L249
L249:
	;
	v2825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 28, 4)))
	v2830 = v2824
	v2865 = v2825
	goto L30
L250:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 28, 4))) = int32(1)
	v2918 = v308
	goto L18
L251:
	;
	goto L252
L252:
	;
	if int32(0) < v2830 {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v2918 = v308
	goto L18
L254:
	;
	goto L255
L255:
	;
	v2872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v2873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	v2874 = v2872
	v2877 = v2873
	v2879 = v2865
	goto L23
L256:
	;
	goto L21
}
