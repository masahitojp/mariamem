package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_PKCS12_new_ex(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8, v8__h uint64
	_, _ = v8, v8__h
	v4 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			v8, v8__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v4, int32(4), v8, v8__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = l0
		} else {
		}
		return v4
	}
}
func F_wc_PKCS12_parse_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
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
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99, v99__h uint64
	_, _ = v99, v99__h
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v108, v108__h uint64
	_, _ = v108, v108__h
	var v113 int32
	_ = v113
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v181 int32
	_ = v181
	var v210 int32
	_ = v210
	var v211, v211__h uint64
	_, _ = v211, v211__h
	var v220 int32
	_ = v220
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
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
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v438 int32
	_ = v438
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v488 int32
	_ = v488
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v602 int32
	_ = v602
	var v606 int32
	_ = v606
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v648 int32
	_ = v648
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v701 int32
	_ = v701
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v717, v717__h uint64
	_, _ = v717, v717__h
	var v724 int32
	_ = v724
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v767 int32
	_ = v767
	var v771 int32
	_ = v771
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v779 int32
	_ = v779
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v818 int32
	_ = v818
	var v828 int32
	_ = v828
	var v832 int32
	_ = v832
	var v838 int32
	_ = v838
	var v842 int32
	_ = v842
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v859 int32
	_ = v859
	var v863 int32
	_ = v863
	var v869 int32
	_ = v869
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v879 int32
	_ = v879
	var v884 int32
	_ = v884
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v937 int32
	_ = v937
	var v941 int32
	_ = v941
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v950 int32
	_ = v950
	var v956, v956__h uint64
	_, _ = v956, v956__h
	var v963 int32
	_ = v963
	var v966 int32
	_ = v966
	var v974 int32
	_ = v974
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1016 int32
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1021 int32
	_ = v1021
	var v1026 int32
	_ = v1026
	var v1030 int32
	_ = v1030
	var v1034 int32
	_ = v1034
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1046 int32
	_ = v1046
	var v1049 int32
	_ = v1049
	var v1051 int32
	_ = v1051
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1059 int32
	_ = v1059
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1079 int32
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1091 int32
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1099 int32
	_ = v1099
	var v1108 int32
	_ = v1108
	var v1112 int32
	_ = v1112
	var v1118 int32
	_ = v1118
	var v1122 int32
	_ = v1122
	var v1129 int32
	_ = v1129
	var v1132 int32
	_ = v1132
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1150 int32
	_ = v1150
	var v1153 int32
	_ = v1153
	var v1154 int32
	_ = v1154
	var v1157 int32
	_ = v1157
	var v1162 int32
	_ = v1162
	var v1174 int32
	_ = v1174
	var v1177 int32
	_ = v1177
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1190 int32
	_ = v1190
	var v1193 int32
	_ = v1193
	var v1212 int32
	_ = v1212
	var v1230 int32
	_ = v1230
	var v1234 int32
	_ = v1234
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1240 int32
	_ = v1240
	var v1248 int32
	_ = v1248
	var v1250 int32
	_ = v1250
	var v1253 int32
	_ = v1253
	var v1258 int32
	_ = v1258
	var v1262 int32
	_ = v1262
	var v1266 int32
	_ = v1266
	var v1268 int32
	_ = v1268
	var v1269 int32
	_ = v1269
	var v1270 int32
	_ = v1270
	var v1278 int32
	_ = v1278
	var v1281 int32
	_ = v1281
	var v1283 int32
	_ = v1283
	var v1286 int32
	_ = v1286
	var v1287 int32
	_ = v1287
	var v1291 int32
	_ = v1291
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1311 int32
	_ = v1311
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1315 int32
	_ = v1315
	var v1316 int32
	_ = v1316
	var v1323 int32
	_ = v1323
	var v1326 int32
	_ = v1326
	var v1331 int32
	_ = v1331
	var v1340 int32
	_ = v1340
	var v1344 int32
	_ = v1344
	var v1350 int32
	_ = v1350
	var v1354 int32
	_ = v1354
	var v1361 int32
	_ = v1361
	var v1364 int32
	_ = v1364
	var v1374 int32
	_ = v1374
	var v1375 int32
	_ = v1375
	var v1376 int32
	_ = v1376
	var v1382 int32
	_ = v1382
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1389 int32
	_ = v1389
	var v1394 int32
	_ = v1394
	var v1406 int32
	_ = v1406
	var v1409 int32
	_ = v1409
	var v1412 int32
	_ = v1412
	var v1414 int32
	_ = v1414
	var v1422 int32
	_ = v1422
	var v1425 int32
	_ = v1425
	var v1444 int32
	_ = v1444
	var v1462 int32
	_ = v1462
	var v1466 int32
	_ = v1466
	var v1467 int32
	_ = v1467
	var v1469 int32
	_ = v1469
	var v1472 int32
	_ = v1472
	var v1473 int32
	_ = v1473
	var v1482 int32
	_ = v1482
	var v1485 int32
	_ = v1485
	var v1487 int32
	_ = v1487
	var v1490 int32
	_ = v1490
	var v1494 int32
	_ = v1494
	var v1497 int32
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1502 int32
	_ = v1502
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1521 int32
	_ = v1521
	var v1523 int32
	_ = v1523
	var v1524 int32
	_ = v1524
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1533 int32
	_ = v1533
	var v1536 int32
	_ = v1536
	var v1541 int32
	_ = v1541
	var v1551 int32
	_ = v1551
	var v1555 int32
	_ = v1555
	var v1561 int32
	_ = v1561
	var v1565 int32
	_ = v1565
	var v1572 int32
	_ = v1572
	var v1574 int32
	_ = v1574
	var v1582 int32
	_ = v1582
	var v1586 int32
	_ = v1586
	var v1592 int32
	_ = v1592
	var v1595 int32
	_ = v1595
	var v1598 int32
	_ = v1598
	var v1599 int32
	_ = v1599
	var v1602 int32
	_ = v1602
	var v1607 int32
	_ = v1607
	var v1620 int32
	_ = v1620
	var v1622 int32
	_ = v1622
	var v1625 int32
	_ = v1625
	var v1636 int32
	_ = v1636
	var v1638 int32
	_ = v1638
	var v1660 int32
	_ = v1660
	var v1664 int32
	_ = v1664
	var v1665 int32
	_ = v1665
	var v1683 int32
	_ = v1683
	var v1687 int32
	_ = v1687
	var v1691 int32
	_ = v1691
	var v1694 int32
	_ = v1694
	var v1695 int32
	_ = v1695
	var v1704 int32
	_ = v1704
	var v1707 int32
	_ = v1707
	var v1709 int32
	_ = v1709
	var v1712 int32
	_ = v1712
	var v1716 int32
	_ = v1716
	var v1719 int32
	_ = v1719
	var v1720 int32
	_ = v1720
	var v1724 int32
	_ = v1724
	var v1737 int32
	_ = v1737
	var v1738 int32
	_ = v1738
	var v1743 int32
	_ = v1743
	var v1745 int32
	_ = v1745
	var v1746 int32
	_ = v1746
	var v1747 int32
	_ = v1747
	var v1748 int32
	_ = v1748
	var v1755 int32
	_ = v1755
	var v1758 int32
	_ = v1758
	var v1763 int32
	_ = v1763
	var v1773 int32
	_ = v1773
	var v1777 int32
	_ = v1777
	var v1783 int32
	_ = v1783
	var v1787 int32
	_ = v1787
	var v1794 int32
	_ = v1794
	var v1796 int32
	_ = v1796
	var v1804 int32
	_ = v1804
	var v1808 int32
	_ = v1808
	var v1814 int32
	_ = v1814
	var v1817 int32
	_ = v1817
	var v1820 int32
	_ = v1820
	var v1821 int32
	_ = v1821
	var v1824 int32
	_ = v1824
	var v1829 int32
	_ = v1829
	var v1842 int32
	_ = v1842
	var v1844 int32
	_ = v1844
	var v1847 int32
	_ = v1847
	var v1858 int32
	_ = v1858
	var v1860 int32
	_ = v1860
	var v1882 int32
	_ = v1882
	var v1886 int32
	_ = v1886
	var v1887 int32
	_ = v1887
	var v1890 int32
	_ = v1890
	var v1895 int32
	_ = v1895
	var v1896 int32
	_ = v1896
	var v1897 int32
	_ = v1897
	var v1899 int32
	_ = v1899
	var v1905, v1905__h uint64
	_, _ = v1905, v1905__h
	var v1912 int32
	_ = v1912
	var v1915 int32
	_ = v1915
	var v1922 int32
	_ = v1922
	var v1929 int32
	_ = v1929
	var v1930 int32
	_ = v1930
	var v1932 int32
	_ = v1932
	var v1934 int32
	_ = v1934
	var v1935 int32
	_ = v1935
	var v1938 int32
	_ = v1938
	var v1946 int32
	_ = v1946
	var v1948 int32
	_ = v1948
	var v1951 int32
	_ = v1951
	var v1956 int32
	_ = v1956
	var v1960 int32
	_ = v1960
	var v1964 int32
	_ = v1964
	var v1966 int32
	_ = v1966
	var v1967 int32
	_ = v1967
	var v1968 int32
	_ = v1968
	var v1976 int32
	_ = v1976
	var v1979 int32
	_ = v1979
	var v1981 int32
	_ = v1981
	var v1984 int32
	_ = v1984
	var v1985 int32
	_ = v1985
	var v1989 int32
	_ = v1989
	var v2003 int32
	_ = v2003
	var v2004 int32
	_ = v2004
	var v2009 int32
	_ = v2009
	var v2011 int32
	_ = v2011
	var v2012 int32
	_ = v2012
	var v2013 int32
	_ = v2013
	var v2014 int32
	_ = v2014
	var v2021 int32
	_ = v2021
	var v2024 int32
	_ = v2024
	var v2029 int32
	_ = v2029
	var v2038 int32
	_ = v2038
	var v2042 int32
	_ = v2042
	var v2048 int32
	_ = v2048
	var v2052 int32
	_ = v2052
	var v2059 int32
	_ = v2059
	var v2062 int32
	_ = v2062
	var v2072 int32
	_ = v2072
	var v2073 int32
	_ = v2073
	var v2074 int32
	_ = v2074
	var v2080 int32
	_ = v2080
	var v2083 int32
	_ = v2083
	var v2084 int32
	_ = v2084
	var v2087 int32
	_ = v2087
	var v2092 int32
	_ = v2092
	var v2104 int32
	_ = v2104
	var v2107 int32
	_ = v2107
	var v2110 int32
	_ = v2110
	var v2112 int32
	_ = v2112
	var v2120 int32
	_ = v2120
	var v2123 int32
	_ = v2123
	var v2142 int32
	_ = v2142
	var v2160 int32
	_ = v2160
	var v2164 int32
	_ = v2164
	var v2165 int32
	_ = v2165
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2168 int32
	_ = v2168
	var v2173 int32
	_ = v2173
	var v2174 int32
	_ = v2174
	var v2177 int32
	_ = v2177
	var v2179 int32
	_ = v2179
	var v2180 int32
	_ = v2180
	var v2183 int32
	_ = v2183
	var v2185 int32
	_ = v2185
	var v2187 int32
	_ = v2187
	var v2196 int32
	_ = v2196
	var v2197 int32
	_ = v2197
	var v2200 int32
	_ = v2200
	var v2208 int32
	_ = v2208
	var v2214 int32
	_ = v2214
	var v2215 int32
	_ = v2215
	var v2217 int32
	_ = v2217
	var v2218 int32
	_ = v2218
	var v2220 int32
	_ = v2220
	var v2222 int32
	_ = v2222
	var v2224 int32
	_ = v2224
	var v2225 int32
	_ = v2225
	var v2228 int32
	_ = v2228
	var v2236 int32
	_ = v2236
	var v2238 int32
	_ = v2238
	var v2241 int32
	_ = v2241
	var v2246 int32
	_ = v2246
	var v2250 int32
	_ = v2250
	var v2254 int32
	_ = v2254
	var v2256 int32
	_ = v2256
	var v2257 int32
	_ = v2257
	var v2258 int32
	_ = v2258
	var v2266 int32
	_ = v2266
	var v2269 int32
	_ = v2269
	var v2271 int32
	_ = v2271
	var v2274 int32
	_ = v2274
	var v2275 int32
	_ = v2275
	var v2279 int32
	_ = v2279
	var v2293 int32
	_ = v2293
	var v2294 int32
	_ = v2294
	var v2299 int32
	_ = v2299
	var v2301 int32
	_ = v2301
	var v2302 int32
	_ = v2302
	var v2303 int32
	_ = v2303
	var v2304 int32
	_ = v2304
	var v2311 int32
	_ = v2311
	var v2314 int32
	_ = v2314
	var v2319 int32
	_ = v2319
	var v2328 int32
	_ = v2328
	var v2332 int32
	_ = v2332
	var v2338 int32
	_ = v2338
	var v2342 int32
	_ = v2342
	var v2349 int32
	_ = v2349
	var v2352 int32
	_ = v2352
	var v2362 int32
	_ = v2362
	var v2363 int32
	_ = v2363
	var v2364 int32
	_ = v2364
	var v2370 int32
	_ = v2370
	var v2373 int32
	_ = v2373
	var v2374 int32
	_ = v2374
	var v2377 int32
	_ = v2377
	var v2382 int32
	_ = v2382
	var v2394 int32
	_ = v2394
	var v2397 int32
	_ = v2397
	var v2400 int32
	_ = v2400
	var v2402 int32
	_ = v2402
	var v2410 int32
	_ = v2410
	var v2413 int32
	_ = v2413
	var v2432 int32
	_ = v2432
	var v2450 int32
	_ = v2450
	var v2454 int32
	_ = v2454
	var v2455 int32
	_ = v2455
	var v2456 int32
	_ = v2456
	var v2459 int32
	_ = v2459
	var v2460 int32
	_ = v2460
	var v2463 int32
	_ = v2463
	var v2464 int32
	_ = v2464
	var v2465 int32
	_ = v2465
	var v2469 int32
	_ = v2469
	var v2472 int32
	_ = v2472
	var v2473 int32
	_ = v2473
	var v2477 int32
	_ = v2477
	var v2478 int32
	_ = v2478
	var v2479 int32
	_ = v2479
	var v2481 int32
	_ = v2481
	var v2482 int32
	_ = v2482
	var v2486 int32
	_ = v2486
	var v2490 int32
	_ = v2490
	var v2491 int32
	_ = v2491
	var v2493 int32
	_ = v2493
	var v2499 int32
	_ = v2499
	var v2500 int32
	_ = v2500
	var v2501 int32
	_ = v2501
	var v2502 int32
	_ = v2502
	var v2503 int32
	_ = v2503
	var v2506 int32
	_ = v2506
	var v2508 int32
	_ = v2508
	var v2509 int32
	_ = v2509
	var v2512 int32
	_ = v2512
	var v2520 int32
	_ = v2520
	var v2522 int32
	_ = v2522
	var v2525 int32
	_ = v2525
	var v2530 int32
	_ = v2530
	var v2535 int32
	_ = v2535
	var v2540 int32
	_ = v2540
	var v2542 int32
	_ = v2542
	var v2543 int32
	_ = v2543
	var v2544 int32
	_ = v2544
	var v2552 int32
	_ = v2552
	var v2555 int32
	_ = v2555
	var v2557 int32
	_ = v2557
	var v2560 int32
	_ = v2560
	var v2561 int32
	_ = v2561
	var v2565 int32
	_ = v2565
	var v2579 int32
	_ = v2579
	var v2580 int32
	_ = v2580
	var v2585 int32
	_ = v2585
	var v2587 int32
	_ = v2587
	var v2588 int32
	_ = v2588
	var v2589 int32
	_ = v2589
	var v2590 int32
	_ = v2590
	var v2597 int32
	_ = v2597
	var v2600 int32
	_ = v2600
	var v2605 int32
	_ = v2605
	var v2614 int32
	_ = v2614
	var v2618 int32
	_ = v2618
	var v2624 int32
	_ = v2624
	var v2628 int32
	_ = v2628
	var v2635 int32
	_ = v2635
	var v2638 int32
	_ = v2638
	var v2648 int32
	_ = v2648
	var v2649 int32
	_ = v2649
	var v2650 int32
	_ = v2650
	var v2656 int32
	_ = v2656
	var v2659 int32
	_ = v2659
	var v2660 int32
	_ = v2660
	var v2663 int32
	_ = v2663
	var v2668 int32
	_ = v2668
	var v2680 int32
	_ = v2680
	var v2683 int32
	_ = v2683
	var v2686 int32
	_ = v2686
	var v2688 int32
	_ = v2688
	var v2696 int32
	_ = v2696
	var v2699 int32
	_ = v2699
	var v2718 int32
	_ = v2718
	var v2736 int32
	_ = v2736
	var v2740 int32
	_ = v2740
	var v2743 int32
	_ = v2743
	var v2744 int32
	_ = v2744
	var v2753 int32
	_ = v2753
	var v2756 int32
	_ = v2756
	var v2758 int32
	_ = v2758
	var v2761 int32
	_ = v2761
	var v2765 int32
	_ = v2765
	var v2768 int32
	_ = v2768
	var v2769 int32
	_ = v2769
	var v2773 int32
	_ = v2773
	var v2786 int32
	_ = v2786
	var v2787 int32
	_ = v2787
	var v2792 int32
	_ = v2792
	var v2794 int32
	_ = v2794
	var v2795 int32
	_ = v2795
	var v2796 int32
	_ = v2796
	var v2797 int32
	_ = v2797
	var v2804 int32
	_ = v2804
	var v2807 int32
	_ = v2807
	var v2812 int32
	_ = v2812
	var v2822 int32
	_ = v2822
	var v2826 int32
	_ = v2826
	var v2832 int32
	_ = v2832
	var v2836 int32
	_ = v2836
	var v2843 int32
	_ = v2843
	var v2845 int32
	_ = v2845
	var v2853 int32
	_ = v2853
	var v2857 int32
	_ = v2857
	var v2863 int32
	_ = v2863
	var v2866 int32
	_ = v2866
	var v2869 int32
	_ = v2869
	var v2870 int32
	_ = v2870
	var v2873 int32
	_ = v2873
	var v2878 int32
	_ = v2878
	var v2891 int32
	_ = v2891
	var v2893 int32
	_ = v2893
	var v2896 int32
	_ = v2896
	var v2907 int32
	_ = v2907
	var v2909 int32
	_ = v2909
	var v2931 int32
	_ = v2931
	var v2935 int32
	_ = v2935
	var v2940 int32
	_ = v2940
	var v2941 int32
	_ = v2941
	var v2942 int32
	_ = v2942
	var v2944 int32
	_ = v2944
	var v2950, v2950__h uint64
	_, _ = v2950, v2950__h
	var v2957 int32
	_ = v2957
	var v2960 int32
	_ = v2960
	var v2967 int32
	_ = v2967
	var v2971 int32
	_ = v2971
	var v2973 int32
	_ = v2973
	var v2974 int32
	_ = v2974
	var v2977 int32
	_ = v2977
	var v2985 int32
	_ = v2985
	var v2987 int32
	_ = v2987
	var v2990 int32
	_ = v2990
	var v2995 int32
	_ = v2995
	var v3000 int32
	_ = v3000
	var v3005 int32
	_ = v3005
	var v3007 int32
	_ = v3007
	var v3008 int32
	_ = v3008
	var v3009 int32
	_ = v3009
	var v3017 int32
	_ = v3017
	var v3020 int32
	_ = v3020
	var v3022 int32
	_ = v3022
	var v3025 int32
	_ = v3025
	var v3026 int32
	_ = v3026
	var v3030 int32
	_ = v3030
	var v3044 int32
	_ = v3044
	var v3045 int32
	_ = v3045
	var v3050 int32
	_ = v3050
	var v3052 int32
	_ = v3052
	var v3053 int32
	_ = v3053
	var v3054 int32
	_ = v3054
	var v3055 int32
	_ = v3055
	var v3062 int32
	_ = v3062
	var v3065 int32
	_ = v3065
	var v3070 int32
	_ = v3070
	var v3079 int32
	_ = v3079
	var v3083 int32
	_ = v3083
	var v3089 int32
	_ = v3089
	var v3093 int32
	_ = v3093
	var v3100 int32
	_ = v3100
	var v3103 int32
	_ = v3103
	var v3113 int32
	_ = v3113
	var v3114 int32
	_ = v3114
	var v3115 int32
	_ = v3115
	var v3121 int32
	_ = v3121
	var v3124 int32
	_ = v3124
	var v3125 int32
	_ = v3125
	var v3128 int32
	_ = v3128
	var v3133 int32
	_ = v3133
	var v3145 int32
	_ = v3145
	var v3148 int32
	_ = v3148
	var v3151 int32
	_ = v3151
	var v3153 int32
	_ = v3153
	var v3161 int32
	_ = v3161
	var v3164 int32
	_ = v3164
	var v3183 int32
	_ = v3183
	var v3201 int32
	_ = v3201
	var v3205 int32
	_ = v3205
	var v3207 int32
	_ = v3207
	var v3209 int32
	_ = v3209
	var v3210 int32
	_ = v3210
	var v3213 int32
	_ = v3213
	var v3221 int32
	_ = v3221
	var v3223 int32
	_ = v3223
	var v3226 int32
	_ = v3226
	var v3231 int32
	_ = v3231
	var v3236 int32
	_ = v3236
	var v3241 int32
	_ = v3241
	var v3243 int32
	_ = v3243
	var v3244 int32
	_ = v3244
	var v3245 int32
	_ = v3245
	var v3253 int32
	_ = v3253
	var v3256 int32
	_ = v3256
	var v3258 int32
	_ = v3258
	var v3261 int32
	_ = v3261
	var v3262 int32
	_ = v3262
	var v3266 int32
	_ = v3266
	var v3280 int32
	_ = v3280
	var v3281 int32
	_ = v3281
	var v3286 int32
	_ = v3286
	var v3288 int32
	_ = v3288
	var v3289 int32
	_ = v3289
	var v3290 int32
	_ = v3290
	var v3291 int32
	_ = v3291
	var v3298 int32
	_ = v3298
	var v3301 int32
	_ = v3301
	var v3306 int32
	_ = v3306
	var v3315 int32
	_ = v3315
	var v3319 int32
	_ = v3319
	var v3325 int32
	_ = v3325
	var v3329 int32
	_ = v3329
	var v3336 int32
	_ = v3336
	var v3339 int32
	_ = v3339
	var v3349 int32
	_ = v3349
	var v3350 int32
	_ = v3350
	var v3351 int32
	_ = v3351
	var v3357 int32
	_ = v3357
	var v3360 int32
	_ = v3360
	var v3361 int32
	_ = v3361
	var v3364 int32
	_ = v3364
	var v3369 int32
	_ = v3369
	var v3381 int32
	_ = v3381
	var v3384 int32
	_ = v3384
	var v3387 int32
	_ = v3387
	var v3389 int32
	_ = v3389
	var v3397 int32
	_ = v3397
	var v3400 int32
	_ = v3400
	var v3419 int32
	_ = v3419
	var v3437 int32
	_ = v3437
	var v3442 int32
	_ = v3442
	var v3443 int32
	_ = v3443
	var v3444 int32
	_ = v3444
	var v3447 int32
	_ = v3447
	var v3449 int32
	_ = v3449
	var v3450 int32
	_ = v3450
	var v3457 int32
	_ = v3457
	var v3458 int32
	_ = v3458
	var v3459 int32
	_ = v3459
	var v3464 int32
	_ = v3464
	var v3465 int32
	_ = v3465
	var v3466 int32
	_ = v3466
	var v3469 int32
	_ = v3469
	var v3472 int32
	_ = v3472
	var v3473 int32
	_ = v3473
	var v3474 int32
	_ = v3474
	var v3476 int32
	_ = v3476
	var v3478 int32
	_ = v3478
	var v3480 int32
	_ = v3480
	var v3481 int32
	_ = v3481
	var v3484 int32
	_ = v3484
	var v3485 int32
	_ = v3485
	var v3500 int32
	_ = v3500
	var v3504 int32
	_ = v3504
	var v3508 int32
	_ = v3508
	var v3509 int32
	_ = v3509
	var v3511 int32
	_ = v3511
	var v3512 int32
	_ = v3512
	var v3513 int32
	_ = v3513
	var v3515 int32
	_ = v3515
	var v3519 int32
	_ = v3519
	var v3523 int32
	_ = v3523
	var v3525 int32
	_ = v3525
	var __phi3525 int32
	_ = __phi3525
	var v3534 int32
	_ = v3534
	var __phi3534 int32
	_ = __phi3534
	var v3546 int32
	_ = v3546
	var v3547 int32
	_ = v3547
	var v3548 int32
	_ = v3548
	var v3549, v3549__h uint64
	_, _ = v3549, v3549__h
	var v3550 int32
	_ = v3550
	var v3553, v3553__h uint64
	_, _ = v3553, v3553__h
	var v3556 int32
	_ = v3556
	var v3564 int32
	_ = v3564
	var v3568 int32
	_ = v3568
	var v3586 int32
	_ = v3586
	var v3590 int32
	_ = v3590
	var v3591 int32
	_ = v3591
	var v3592 int32
	_ = v3592
	var v3593 int32
	_ = v3593
	var v3597 int32
	_ = v3597
	var v3598 int32
	_ = v3598
	var v3601 int32
	_ = v3601
	var v3603 int32
	_ = v3603
	var v3605 int32
	_ = v3605
	var v3609 int32
	_ = v3609
	var v3613 int32
	_ = v3613
	var v3615 int32
	_ = v3615
	var v3619 int32
	_ = v3619
	var v3620 int32
	_ = v3620
	var v3634 int32
	_ = v3634
	var v3656 int32
	_ = v3656
	var v3663 int32
	_ = v3663
	var v3664 int32
	_ = v3664
	var v3666 int32
	_ = v3666
	var v3668 int32
	_ = v3668
	var v3669 int32
	_ = v3669
	var v3685 int32
	_ = v3685
	var v3715 int32
	_ = v3715
	var v3716, v3716__h uint64
	_, _ = v3716, v3716__h
	var v3725 int32
	_ = v3725
	var v3736 int32
	_ = v3736
	var v3740 int32
	_ = v3740
	var v3741 int32
	_ = v3741
	var v3747 int32
	_ = v3747
	var v3749 int32
	_ = v3749
	var v3753 int32
	_ = v3753
	var v3767 int32
	_ = v3767
	var v3774 int32
	_ = v3774
	var v3775 int32
	_ = v3775
	var v3777 int32
	_ = v3777
	var v3779 int32
	_ = v3779
	var v3813 int32
	_ = v3813
	v9 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(1456)
	m.G0 = v23
	v25 = int32(-173)
	if l3 == v9 {
		v3813 = v25
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v23 + int32(1456)
	return v3813
L2:
	;
	if l2 == int32(0) {
		v3813 = v25
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l0 == int32(0) {
		v3813 = v25
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l1 == int32(0) {
		v3813 = v25
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l4 == int32(0) {
		v3813 = v25
		goto L1
	} else {
		goto L6
	}
L6:
	;
	if l5 == int32(0) {
		v3813 = v25
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v38 = F_strlen(m, l1)
	mBase = m.M
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v39
	if l6 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
	goto L10
L9:
	;
	goto L10
L10:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v45 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v3747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v3747 != 0 {
		goto L784
	} else {
		goto L785
	}
L12:
	;
	v3715 = base.AtomicFence(m)
	v3716, v3716__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v23, int32(80), v3716, v3716__h)
	base.Simd_p_v128_store(m, v23, int32(64), v3716, v3716__h)
	base.Simd_p_v128_store(m, v23, int32(48), v3716, v3716__h)
	base.Simd_p_v128_store(m, v23, int32(32), v3716, v3716__h)
	v3725 = base.AtomicFence(m)
	v3813 = int32(-213)
	goto L1
L13:
	;
	v3813 = int32(-213)
	goto L1
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v47 == int32(0) {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v241 == int32(0) {
		v3813 = v25
		goto L1
	} else {
		goto L37
	}
L17:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
	if base.Ui32(int32(64)) < base.Ui32(v50) {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4)))
	v56 = F_wc_PKCS12_create_mac(m, l0, v47, v53, l1, v38, v23+int32(32))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return int32(0)
L20:
	;
	if v56 < int32(0) {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
	if int32(0) < v62 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if base.Ui32(int32(4)) <= base.Ui32(v62) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	v210 = base.AtomicFence(m)
	v211, v211__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v23, int32(80), v211, v211__h)
	base.Simd_p_v128_store(m, v23, int32(64), v211, v211__h)
	base.Simd_p_v128_store(m, v23, int32(48), v211, v211__h)
	base.Simd_p_v128_store(m, v23, int32(32), v211, v211__h)
	v220 = base.AtomicFence(m)
	goto L16
L25:
	;
	if v181 != 0 {
		goto L12
	} else {
		goto L36
	}
L26:
	;
	v72 = v62 & int32(2147483644)
	v82 = v65
	v83 = v23 + int32(32)
	v84 = v72
	v88, v88__h = 0x0, 0x0
	goto L29
L27:
	;
	v126 = int32(0)
	v127 = v9
	goto L28
L28:
	;
	v149 = v23 + int32(32) + v127
	v150 = v127 + v65
	v151 = v126
	v154 = v62 - v127
	goto L33
L29:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v99, v99__h = base.Simd_p_fx235(m, v93^v94, v88, v88__h)
	v100 = int32(4)
	v105 = v84 - v100
	if v105 != 0 {
		v82 = v82 + v100
		v83 = v83 + v100
		v84 = v105
		v88, v88__h = v99, v99__h
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v108, v108__h = base.Simd_p_fx236(m, v99, v99__h)
	__sv1, __sv1__h = base.Simd_p_fx222(m, v108, v108__h)
	v113 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v72 == v62 {
		v181 = v113
		goto L25
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	v126 = v113
	v127 = v72
	goto L28
L33:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	v163 = v151 | (v160 ^ v161)
	v164 = int32(1)
	v169 = v154 - v164
	if v169 != 0 {
		v149 = v149 + v164
		v150 = v150 + v164
		v151 = v163
		v154 = v169
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v181 = v163
	goto L25
L35:
	;
	goto L34
L36:
	;
	goto L24
L37:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 12, 4)))
	if v244 != 0 {
		goto L43
	} else {
		goto L44
	}
L38:
	;
	v3813 = int32(0)
	goto L1
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v3685
	goto L38
L40:
	;
	v3669 = int32(0)
	if l6 == v3669 {
		v3813 = v3669
		goto L1
	} else {
		goto L783
	}
L41:
	;
	if l6 != 0 {
		v3685 = v3634
		goto L39
	} else {
		goto L773
	}
L42:
	;
	v3523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	__phi3525 = v3500
	__phi3534 = int32(0)
	v3525 = __phi3525
	v3534 = __phi3534
	goto L754
L43:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	v246 = int32(0)
	v258 = v245
	v261 = v246
	v265 = v246
	v267 = v9
	goto L46
L44:
	;
	goto L45
L45:
	;
	v3519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v3519 == int32(0) {
		goto L40
	} else {
		goto L753
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = int32(0)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 16, 4)))
	if v271 == int32(2125886500) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v3515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v3515 == int32(0) {
		v3634 = v3500
		goto L41
	} else {
		goto L751
	}
L48:
	;
	v1469 = v23 + int32(32)
	v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v1473 = int32(0)
	v1482 = int32(-140)
	if v1466 == v1473 {
		v1660 = v1482
		goto L291
	} else {
		goto L292
	}
L49:
	;
	v274 = int32(0)
	v276 = v23 + int32(32)
	v278 = v23 + int32(15)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v282 = int32(-173)
	if v270 == v274 {
		v300 = v282
		goto L53
	} else {
		goto L54
	}
L50:
	;
	goto L51
L51:
	;
	v999 = int32(0)
	v1000 = int32(-140)
	v1002 = v23 + int32(32)
	v1004 = v23 + int32(15)
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v1008 = int32(-173)
	if v270 == v999 {
		v1026 = v1008
		goto L199
	} else {
		goto L200
	}
L52:
	;
	if v300 < int32(0) {
		goto L58
	} else {
		goto L59
	}
L53:
	;
	goto L52
L54:
	;
	if v276 == int32(0) {
		v300 = v282
		goto L53
	} else {
		goto L55
	}
L55:
	;
	if v278 == int32(0) {
		v300 = v282
		goto L53
	} else {
		goto L56
	}
L56:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	v292 = v290 + int32(1)
	if base.Ui32(v279) < base.Ui32(v292) {
		v300 = int32(-132)
		goto L53
	} else {
		goto L57
	}
L57:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v290)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))) = uint8(v295)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4))) = v292
	v300 = int32(0)
	goto L53
L58:
	;
	v3736 = int32(-140)
	v3740 = v261
	v3741 = v274
	goto L11
L59:
	;
	goto L60
L60:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 15, 1))))
	if v305 != int32(160) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v3736 = int32(-140)
	v3740 = v261
	v3741 = v274
	goto L11
L62:
	;
	goto L63
L63:
	;
	v310 = v23 + int32(32)
	v312 = v23 + int32(20)
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v314 = int32(0)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4))) = v314
	v325 = int32(-132)
	v327 = v322 + int32(1)
	if base.Ui32(v313) < base.Ui32(v327) {
		v488 = v325
		goto L65
	} else {
		goto L66
	}
L64:
	;
	if v506 < int32(0) {
		v3736 = v506
		v3740 = v261
		v3741 = v274
		goto L11
	} else {
		goto L101
	}
L65:
	;
	v506 = v488
	goto L64
L66:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v322)), 0, 1))))
	v331 = base.I32_extend8_s(v330)
	if int32(0) <= v331 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if base.Ui32(v313) < base.Ui32(v466+v469) {
		v488 = int32(-132)
		goto L65
	} else {
		goto L97
	}
L68:
	;
	v466 = v330
	v469 = v327
	goto L67
L69:
	;
	goto L70
L70:
	;
	v335 = v330 & int32(127)
	if v331 != int32(-128) {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	v458 = int32(-140)
	if v450 < int32(0) {
		v488 = v458
		goto L65
	} else {
		goto L95
	}
L72:
	;
	v359 = int32(3)
	v360 = v330 & v359
	if base.Ui32(v359) <= base.Ui32(v335-int32(1)) {
		goto L85
	} else {
		goto L86
	}
L73:
	;
	v355 = v322 + int32(2)
	if base.Ui32(v313) < base.Ui32(v355) {
		v488 = v325
		goto L65
	} else {
		goto L83
	}
L74:
	;
	if v335 == int32(1) {
		goto L73
	} else {
		goto L77
	}
L75:
	;
	v349 = v314
	goto L76
L76:
	;
	v350 = v327 + v335
	if base.Ui32(v313) < base.Ui32(v350) {
		v488 = v325
		goto L65
	} else {
		goto L81
	}
L77:
	;
	if base.Ui32(int32(4)) < base.Ui32(v335) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v506 = int32(-140)
	goto L64
L79:
	;
	goto L80
L80:
	;
	v349 = int32(1) << (uint(v335<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L76
L81:
	;
	if v335 != 0 {
		v357 = v349
		v358 = v350
		goto L72
	} else {
		goto L82
	}
L82:
	;
	v450 = int32(0)
	v453 = v327
	v456 = v349
	goto L71
L83:
	;
	v357 = int32(128)
	v358 = v355
	goto L72
L84:
	;
	v450 = v438
	v453 = v358
	v456 = v357
	goto L71
L85:
	;
	v367 = v330 & int32(124)
	v370 = v322 + v367 + int32(1)
	v375 = v367
	goto L88
L86:
	;
	v405 = int32(0)
	v408 = v327
	goto L87
L87:
	;
	v418 = v405
	v419 = v270 + v408
	v420 = v360
	goto L92
L88:
	;
	v384 = v375 - int32(4)
	if v384 != 0 {
		v375 = v384
		goto L88
	} else {
		goto L90
	}
L89:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v370-int32(4))), 0, 4)))
	v394 = int32(8)
	v398 = int32(base.Ui32((v388^base.I32_rotr(v388, int32(16)))&int32(-16711936))>>(uint(v394)%32)) ^ base.I32_rotr(v388, v394)
	if v360 == int32(0) {
		v438 = v398
		goto L84
	} else {
		goto L91
	}
L90:
	;
	goto L89
L91:
	;
	v405 = v398
	v408 = v370
	goto L87
L92:
	;
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))))
	v429 = v426 | v418<<(uint(int32(8))%32)
	v430 = int32(1)
	v433 = v420 - v430
	if v433 != 0 {
		v418 = v429
		v419 = v419 + v430
		v420 = v433
		goto L92
	} else {
		goto L94
	}
L93:
	;
	v438 = v429
	goto L84
L94:
	;
	goto L93
L95:
	;
	if base.Ui32(v450) < base.Ui32(v456) {
		v488 = v458
		goto L65
	} else {
		goto L96
	}
L96:
	;
	v466 = v450
	v469 = v453
	goto L67
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4))) = v469
	if v466 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v506 = int32(0)
	goto L64
L99:
	;
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4))) = v466
	v488 = v466
	goto L65
L101:
	;
	v510 = v23 + int32(32)
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v514 = int32(0)
	v523 = int32(-140)
	if v270 == v514 {
		v701 = v523
		goto L103
	} else {
		goto L104
	}
L102:
	;
	if v701 < int32(0) {
		v3736 = v701
		v3740 = v261
		v3741 = v274
		goto L11
	} else {
		goto L137
	}
L103:
	;
	goto L102
L104:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4)))
	v528 = v526 + int32(1)
	if base.Ui32(v513) < base.Ui32(v528) {
		v701 = v523
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v526)), 0, 1))))
	if v531 != int32(48) {
		v701 = v523
		goto L103
	} else {
		goto L106
	}
L106:
	;
	v535 = v526 + int32(2)
	if base.Ui32(v513) < base.Ui32(v535) {
		v701 = v523
		goto L103
	} else {
		goto L107
	}
L107:
	;
	v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v528)), 0, 1))))
	v539 = base.I32_extend8_s(v538)
	if int32(0) <= v539 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	if base.Ui32(v513) < base.Ui32(v677+v679) {
		v701 = v523
		goto L103
	} else {
		goto L136
	}
L109:
	;
	v677 = v538
	v679 = v535
	goto L108
L110:
	;
	goto L111
L111:
	;
	v543 = v538 & int32(127)
	if v539 != int32(-128) {
		goto L115
	} else {
		goto L116
	}
L112:
	;
	if v661 < int32(0) {
		v701 = v523
		goto L103
	} else {
		goto L134
	}
L113:
	;
	v566 = int32(3)
	v567 = v538 & v566
	if base.Ui32(v566) <= base.Ui32(v543-int32(1)) {
		goto L124
	} else {
		goto L125
	}
L114:
	;
	v562 = v526 + int32(3)
	if base.Ui32(v513) < base.Ui32(v562) {
		v701 = v523
		goto L103
	} else {
		goto L122
	}
L115:
	;
	if v543 == int32(1) {
		goto L114
	} else {
		goto L118
	}
L116:
	;
	v556 = v514
	goto L117
L117:
	;
	v557 = v535 + v543
	if base.Ui32(v513) < base.Ui32(v557) {
		v701 = v523
		goto L103
	} else {
		goto L120
	}
L118:
	;
	if base.Ui32(int32(4)) < base.Ui32(v543) {
		v701 = v523
		goto L103
	} else {
		goto L119
	}
L119:
	;
	v556 = int32(1) << (uint(v543<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L117
L120:
	;
	if v543 != 0 {
		v564 = v556
		v565 = v557
		goto L113
	} else {
		goto L121
	}
L121:
	;
	v661 = int32(0)
	v663 = v535
	v666 = v556
	goto L112
L122:
	;
	v564 = int32(128)
	v565 = v562
	goto L113
L123:
	;
	v661 = v648
	v663 = v565
	v666 = v564
	goto L112
L124:
	;
	v574 = v538 & int32(124)
	v577 = v526 + v574 + int32(2)
	v582 = v574
	goto L127
L125:
	;
	v613 = int32(0)
	v615 = v535
	goto L126
L126:
	;
	v623 = v270 + v615
	v627 = v613
	v633 = v567
	goto L131
L127:
	;
	v592 = v582 - int32(4)
	if v592 != 0 {
		v582 = v592
		goto L127
	} else {
		goto L129
	}
L128:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v577-int32(4))), 0, 4)))
	v602 = int32(8)
	v606 = int32(base.Ui32((v596^base.I32_rotr(v596, int32(16)))&int32(-16711936))>>(uint(v602)%32)) ^ base.I32_rotr(v596, v602)
	if v567 == int32(0) {
		v648 = v606
		goto L123
	} else {
		goto L130
	}
L129:
	;
	goto L128
L130:
	;
	v613 = v606
	v615 = v577
	goto L126
L131:
	;
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 1))))
	v639 = v636 | v627<<(uint(int32(8))%32)
	v640 = int32(1)
	v643 = v633 - v640
	if v643 != 0 {
		v623 = v623 + v640
		v627 = v639
		v633 = v643
		goto L131
	} else {
		goto L133
	}
L132:
	;
	v648 = v639
	goto L123
L133:
	;
	goto L132
L134:
	;
	if base.Ui32(v661) < base.Ui32(v666) {
		v701 = v523
		goto L103
	} else {
		goto L135
	}
L135:
	;
	v677 = v661
	v679 = v663
	goto L108
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(20))), 0, 4))) = v677
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4))) = v679
	v701 = v677
	goto L103
L137:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v710 = int32(0)
	v711 = m.G0
	v713 = v711 - int32(48)
	m.G0 = v713
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 40, 4))) = v710
	v717, v717__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v713, int32(24), v717, v717__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 12, 4))) = v710
	v724 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 40, 1))) = uint8(v724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 24, 4))) = v713 + int32(12)
	v734 = F_GetASN_Items(m, int32(15939928), v713+int32(16), int32(1), v710, v270, v23+int32(32), v709)
	mBase = m.M
	if v734 == v710 {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	if v739 < int32(0) {
		v3736 = v739
		v3740 = v261
		v3741 = v274
		goto L11
	} else {
		goto L142
	}
L139:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(8))), 0, 4))) = v737
	v739 = v737
	goto L141
L140:
	;
	v739 = v734
	goto L141
L141:
	;
	m.G0 = v713 + int32(48)
	goto L138
L142:
	;
	v746 = v23 + int32(32)
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v750 = int32(0)
	v759 = int32(-140)
	if v270 == v750 {
		v937 = v759
		goto L144
	} else {
		goto L145
	}
L143:
	;
	if v937 < int32(0) {
		v3736 = v937
		v3740 = v261
		v3741 = v274
		goto L11
	} else {
		goto L178
	}
L144:
	;
	goto L143
L145:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 4)))
	v764 = v762 + int32(1)
	if base.Ui32(v749) < base.Ui32(v764) {
		v937 = v759
		goto L144
	} else {
		goto L146
	}
L146:
	;
	v767 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v762)), 0, 1))))
	if v767 != int32(48) {
		v937 = v759
		goto L144
	} else {
		goto L147
	}
L147:
	;
	v771 = v762 + int32(2)
	if base.Ui32(v749) < base.Ui32(v771) {
		v937 = v759
		goto L144
	} else {
		goto L148
	}
L148:
	;
	v774 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v764)), 0, 1))))
	v775 = base.I32_extend8_s(v774)
	if int32(0) <= v775 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	if base.Ui32(v749) < base.Ui32(v913+v915) {
		v937 = v759
		goto L144
	} else {
		goto L177
	}
L150:
	;
	v913 = v774
	v915 = v771
	goto L149
L151:
	;
	goto L152
L152:
	;
	v779 = v774 & int32(127)
	if v775 != int32(-128) {
		goto L156
	} else {
		goto L157
	}
L153:
	;
	if v897 < int32(0) {
		v937 = v759
		goto L144
	} else {
		goto L175
	}
L154:
	;
	v802 = int32(3)
	v803 = v774 & v802
	if base.Ui32(v802) <= base.Ui32(v779-int32(1)) {
		goto L165
	} else {
		goto L166
	}
L155:
	;
	v798 = v762 + int32(3)
	if base.Ui32(v749) < base.Ui32(v798) {
		v937 = v759
		goto L144
	} else {
		goto L163
	}
L156:
	;
	if v779 == int32(1) {
		goto L155
	} else {
		goto L159
	}
L157:
	;
	v792 = v750
	goto L158
L158:
	;
	v793 = v771 + v779
	if base.Ui32(v749) < base.Ui32(v793) {
		v937 = v759
		goto L144
	} else {
		goto L161
	}
L159:
	;
	if base.Ui32(int32(4)) < base.Ui32(v779) {
		v937 = v759
		goto L144
	} else {
		goto L160
	}
L160:
	;
	v792 = int32(1) << (uint(v779<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L158
L161:
	;
	if v779 != 0 {
		v800 = v792
		v801 = v793
		goto L154
	} else {
		goto L162
	}
L162:
	;
	v897 = int32(0)
	v899 = v771
	v902 = v792
	goto L153
L163:
	;
	v800 = int32(128)
	v801 = v798
	goto L154
L164:
	;
	v897 = v884
	v899 = v801
	v902 = v800
	goto L153
L165:
	;
	v810 = v774 & int32(124)
	v813 = v762 + v810 + int32(2)
	v818 = v810
	goto L168
L166:
	;
	v849 = int32(0)
	v851 = v771
	goto L167
L167:
	;
	v859 = v270 + v851
	v863 = v849
	v869 = v803
	goto L172
L168:
	;
	v828 = v818 - int32(4)
	if v828 != 0 {
		v818 = v828
		goto L168
	} else {
		goto L170
	}
L169:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v813-int32(4))), 0, 4)))
	v838 = int32(8)
	v842 = int32(base.Ui32((v832^base.I32_rotr(v832, int32(16)))&int32(-16711936))>>(uint(v838)%32)) ^ base.I32_rotr(v832, v838)
	if v803 == int32(0) {
		v884 = v842
		goto L164
	} else {
		goto L171
	}
L170:
	;
	goto L169
L171:
	;
	v849 = v842
	v851 = v813
	goto L167
L172:
	;
	v872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 0, 1))))
	v875 = v872 | v863<<(uint(int32(8))%32)
	v876 = int32(1)
	v879 = v869 - v876
	if v879 != 0 {
		v859 = v859 + v876
		v863 = v875
		v869 = v879
		goto L172
	} else {
		goto L174
	}
L173:
	;
	v884 = v875
	goto L164
L174:
	;
	goto L173
L175:
	;
	if base.Ui32(v897) < base.Ui32(v902) {
		v937 = v759
		goto L144
	} else {
		goto L176
	}
L176:
	;
	v913 = v897
	v915 = v899
	goto L149
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(20))), 0, 4))) = v913
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 4))) = v915
	v937 = v913
	goto L144
L178:
	;
	v941 = int32(32)
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v947 = int32(0)
	v948 = m.G0
	v950 = v948 - v941
	m.G0 = v950
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 24, 4))) = v947
	v956, v956__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v950, v947, v956, v956__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 16, 4))) = int32(21)
	v963 = F_GetASN_Items(m, int32(15940482), v950, int32(1), v947, v270, v23+v941, v946)
	mBase = m.M
	if v963 == v947 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	if v963 < int32(0) {
		goto L183
	} else {
		goto L184
	}
L180:
	;
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(28))), 0, 4))) = v966
	goto L182
L181:
	;
	goto L182
L182:
	;
	m.G0 = v950 + int32(32)
	goto L179
L183:
	;
	v3736 = int32(-140)
	v3740 = v261
	v3741 = v274
	goto L11
L184:
	;
	goto L185
L185:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	if v974 != int32(2125886499) {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v3736 = int32(-140)
	v3740 = v261
	v3741 = v274
	goto L11
L187:
	;
	goto L188
L188:
	;
	v978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	v980 = v978 - v979
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = v980
	v982 = F_wolfSSL_Malloc(m, v980)
	mBase = m.M
	v983 = m.ExcPending
	if v983 != 0 {
		goto L19
	} else {
		goto L189
	}
L189:
	;
	if v982 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v3736 = int32(-125)
	v3740 = v261
	v3741 = int32(0)
	goto L11
L191:
	;
	goto L192
L192:
	;
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	if v988 != 0 {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	base.MemoryCopy(m, v982, v270+v989, v988)
	goto L195
L194:
	;
	goto L195
L195:
	;
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v993 = F_DecryptContent(m, v982, v992, l1, v38)
	mBase = m.M
	v994 = m.ExcPending
	if v994 != 0 {
		goto L19
	} else {
		goto L196
	}
L196:
	;
	if v993 < int32(0) {
		v3736 = v993
		v3740 = v261
		v3741 = v982
		goto L11
	} else {
		goto L197
	}
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = int32(0)
	v1466 = v982
	v1467 = v982
	goto L48
L198:
	;
	if v1026 < int32(0) {
		v3736 = v1000
		v3740 = v261
		v3741 = v999
		goto L11
	} else {
		goto L204
	}
L199:
	;
	goto L198
L200:
	;
	if v1002 == int32(0) {
		v1026 = v1008
		goto L199
	} else {
		goto L201
	}
L201:
	;
	if v1004 == int32(0) {
		v1026 = v1008
		goto L199
	} else {
		goto L202
	}
L202:
	;
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002)), 0, 4)))
	v1018 = v1016 + int32(1)
	if base.Ui32(v1005) < base.Ui32(v1018) {
		v1026 = int32(-132)
		goto L199
	} else {
		goto L203
	}
L203:
	;
	v1021 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v1016)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 1))) = uint8(v1021)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002)), 0, 4))) = v1018
	v1026 = int32(0)
	goto L199
L204:
	;
	v1030 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 15, 1))))
	if v1030 != int32(160) {
		v3736 = v1000
		v3740 = v261
		v3741 = v999
		goto L11
	} else {
		goto L205
	}
L205:
	;
	v1034 = v23 + int32(32)
	v1036 = v23 + int32(20)
	v1037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v1038 = int32(0)
	v1046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 0, 4))) = v1038
	v1049 = int32(-132)
	v1051 = v1046 + int32(1)
	if base.Ui32(v1037) < base.Ui32(v1051) {
		v1212 = v1049
		goto L207
	} else {
		goto L208
	}
L206:
	;
	if v1230 <= int32(0) {
		v3736 = v1000
		v3740 = v261
		v3741 = v999
		goto L11
	} else {
		goto L243
	}
L207:
	;
	v1230 = v1212
	goto L206
L208:
	;
	v1054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v1046)), 0, 1))))
	v1055 = base.I32_extend8_s(v1054)
	if int32(0) <= v1055 {
		goto L210
	} else {
		goto L211
	}
L209:
	;
	if base.Ui32(v1037) < base.Ui32(v1190+v1193) {
		v1212 = int32(-132)
		goto L207
	} else {
		goto L239
	}
L210:
	;
	v1190 = v1054
	v1193 = v1051
	goto L209
L211:
	;
	goto L212
L212:
	;
	v1059 = v1054 & int32(127)
	if v1055 != int32(-128) {
		goto L216
	} else {
		goto L217
	}
L213:
	;
	v1182 = int32(-140)
	if v1174 < int32(0) {
		v1212 = v1182
		goto L207
	} else {
		goto L237
	}
L214:
	;
	v1083 = int32(3)
	v1084 = v1054 & v1083
	if base.Ui32(v1083) <= base.Ui32(v1059-int32(1)) {
		goto L227
	} else {
		goto L228
	}
L215:
	;
	v1079 = v1046 + int32(2)
	if base.Ui32(v1037) < base.Ui32(v1079) {
		v1212 = v1049
		goto L207
	} else {
		goto L225
	}
L216:
	;
	if v1059 == int32(1) {
		goto L215
	} else {
		goto L219
	}
L217:
	;
	v1073 = v1038
	goto L218
L218:
	;
	v1074 = v1051 + v1059
	if base.Ui32(v1037) < base.Ui32(v1074) {
		v1212 = v1049
		goto L207
	} else {
		goto L223
	}
L219:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1059) {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	v1230 = int32(-140)
	goto L206
L221:
	;
	goto L222
L222:
	;
	v1073 = int32(1) << (uint(v1059<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L218
L223:
	;
	if v1059 != 0 {
		v1081 = v1073
		v1082 = v1074
		goto L214
	} else {
		goto L224
	}
L224:
	;
	v1174 = int32(0)
	v1177 = v1051
	v1180 = v1073
	goto L213
L225:
	;
	v1081 = int32(128)
	v1082 = v1079
	goto L214
L226:
	;
	v1174 = v1162
	v1177 = v1082
	v1180 = v1081
	goto L213
L227:
	;
	v1091 = v1054 & int32(124)
	v1094 = v1046 + v1091 + int32(1)
	v1099 = v1091
	goto L230
L228:
	;
	v1129 = int32(0)
	v1132 = v1051
	goto L229
L229:
	;
	v1142 = v1129
	v1143 = v270 + v1132
	v1144 = v1084
	goto L234
L230:
	;
	v1108 = v1099 - int32(4)
	if v1108 != 0 {
		v1099 = v1108
		goto L230
	} else {
		goto L232
	}
L231:
	;
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v1094-int32(4))), 0, 4)))
	v1118 = int32(8)
	v1122 = int32(base.Ui32((v1112^base.I32_rotr(v1112, int32(16)))&int32(-16711936))>>(uint(v1118)%32)) ^ base.I32_rotr(v1112, v1118)
	if v1084 == int32(0) {
		v1162 = v1122
		goto L226
	} else {
		goto L233
	}
L232:
	;
	goto L231
L233:
	;
	v1129 = v1122
	v1132 = v1094
	goto L229
L234:
	;
	v1150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 0, 1))))
	v1153 = v1150 | v1142<<(uint(int32(8))%32)
	v1154 = int32(1)
	v1157 = v1144 - v1154
	if v1157 != 0 {
		v1142 = v1153
		v1143 = v1143 + v1154
		v1144 = v1157
		goto L234
	} else {
		goto L236
	}
L235:
	;
	v1162 = v1153
	goto L226
L236:
	;
	goto L235
L237:
	;
	if base.Ui32(v1174) < base.Ui32(v1180) {
		v1212 = v1182
		goto L207
	} else {
		goto L238
	}
L238:
	;
	v1190 = v1174
	v1193 = v1177
	goto L209
L239:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 0, 4))) = v1193
	if v1190 == int32(0) {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	v1230 = int32(0)
	goto L206
L241:
	;
	goto L242
L242:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 0, 4))) = v1190
	v1212 = v1190
	goto L207
L243:
	;
	v1234 = v23 + int32(32)
	v1236 = v23 + int32(15)
	v1237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v1240 = int32(-173)
	if v270 == int32(0) {
		v1258 = v1240
		goto L245
	} else {
		goto L246
	}
L244:
	;
	if v1258 < int32(0) {
		v3736 = v1000
		v3740 = v261
		v3741 = v999
		goto L11
	} else {
		goto L250
	}
L245:
	;
	goto L244
L246:
	;
	if v1234 == int32(0) {
		v1258 = v1240
		goto L245
	} else {
		goto L247
	}
L247:
	;
	if v1236 == int32(0) {
		v1258 = v1240
		goto L245
	} else {
		goto L248
	}
L248:
	;
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1234)), 0, 4)))
	v1250 = v1248 + int32(1)
	if base.Ui32(v1237) < base.Ui32(v1250) {
		v1258 = int32(-132)
		goto L245
	} else {
		goto L249
	}
L249:
	;
	v1253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v1248)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236)), 0, 1))) = uint8(v1253)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1234)), 0, 4))) = v1250
	v1258 = int32(0)
	goto L245
L250:
	;
	v1262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 15, 1))))
	if v1262 != int32(4) {
		v3736 = v1000
		v3740 = v261
		v3741 = v999
		goto L11
	} else {
		goto L251
	}
L251:
	;
	v1266 = v23 + int32(32)
	v1268 = v23 + int32(20)
	v1269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v1270 = int32(0)
	v1278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1266)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1268)), 0, 4))) = v1270
	v1281 = int32(-132)
	v1283 = v1278 + int32(1)
	if base.Ui32(v1269) < base.Ui32(v1283) {
		v1444 = v1281
		goto L253
	} else {
		goto L254
	}
L252:
	;
	if v1462 < int32(0) {
		v3736 = v1462
		v3740 = v261
		v3741 = v999
		goto L11
	} else {
		goto L289
	}
L253:
	;
	v1462 = v1444
	goto L252
L254:
	;
	v1286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v1278)), 0, 1))))
	v1287 = base.I32_extend8_s(v1286)
	if int32(0) <= v1287 {
		goto L256
	} else {
		goto L257
	}
L255:
	;
	if base.Ui32(v1269) < base.Ui32(v1422+v1425) {
		v1444 = int32(-132)
		goto L253
	} else {
		goto L285
	}
L256:
	;
	v1422 = v1286
	v1425 = v1283
	goto L255
L257:
	;
	goto L258
L258:
	;
	v1291 = v1286 & int32(127)
	if v1287 != int32(-128) {
		goto L262
	} else {
		goto L263
	}
L259:
	;
	v1414 = int32(-140)
	if v1406 < int32(0) {
		v1444 = v1414
		goto L253
	} else {
		goto L283
	}
L260:
	;
	v1315 = int32(3)
	v1316 = v1286 & v1315
	if base.Ui32(v1315) <= base.Ui32(v1291-int32(1)) {
		goto L273
	} else {
		goto L274
	}
L261:
	;
	v1311 = v1278 + int32(2)
	if base.Ui32(v1269) < base.Ui32(v1311) {
		v1444 = v1281
		goto L253
	} else {
		goto L271
	}
L262:
	;
	if v1291 == int32(1) {
		goto L261
	} else {
		goto L265
	}
L263:
	;
	v1305 = v1270
	goto L264
L264:
	;
	v1306 = v1283 + v1291
	if base.Ui32(v1269) < base.Ui32(v1306) {
		v1444 = v1281
		goto L253
	} else {
		goto L269
	}
L265:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1291) {
		goto L266
	} else {
		goto L267
	}
L266:
	;
	v1462 = int32(-140)
	goto L252
L267:
	;
	goto L268
L268:
	;
	v1305 = int32(1) << (uint(v1291<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L264
L269:
	;
	if v1291 != 0 {
		v1313 = v1305
		v1314 = v1306
		goto L260
	} else {
		goto L270
	}
L270:
	;
	v1406 = int32(0)
	v1409 = v1283
	v1412 = v1305
	goto L259
L271:
	;
	v1313 = int32(128)
	v1314 = v1311
	goto L260
L272:
	;
	v1406 = v1394
	v1409 = v1314
	v1412 = v1313
	goto L259
L273:
	;
	v1323 = v1286 & int32(124)
	v1326 = v1278 + v1323 + int32(1)
	v1331 = v1323
	goto L276
L274:
	;
	v1361 = int32(0)
	v1364 = v1283
	goto L275
L275:
	;
	v1374 = v1361
	v1375 = v270 + v1364
	v1376 = v1316
	goto L280
L276:
	;
	v1340 = v1331 - int32(4)
	if v1340 != 0 {
		v1331 = v1340
		goto L276
	} else {
		goto L278
	}
L277:
	;
	v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v1326-int32(4))), 0, 4)))
	v1350 = int32(8)
	v1354 = int32(base.Ui32((v1344^base.I32_rotr(v1344, int32(16)))&int32(-16711936))>>(uint(v1350)%32)) ^ base.I32_rotr(v1344, v1350)
	if v1316 == int32(0) {
		v1394 = v1354
		goto L272
	} else {
		goto L279
	}
L278:
	;
	goto L277
L279:
	;
	v1361 = v1354
	v1364 = v1326
	goto L275
L280:
	;
	v1382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1375)), 0, 1))))
	v1385 = v1382 | v1374<<(uint(int32(8))%32)
	v1386 = int32(1)
	v1389 = v1376 - v1386
	if v1389 != 0 {
		v1374 = v1385
		v1375 = v1375 + v1386
		v1376 = v1389
		goto L280
	} else {
		goto L282
	}
L281:
	;
	v1394 = v1385
	goto L272
L282:
	;
	goto L281
L283:
	;
	if base.Ui32(v1406) < base.Ui32(v1412) {
		v1444 = v1414
		goto L253
	} else {
		goto L284
	}
L284:
	;
	v1422 = v1406
	v1425 = v1409
	goto L255
L285:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1266)), 0, 4))) = v1425
	if v1422 == int32(0) {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v1462 = int32(0)
	goto L252
L287:
	;
	goto L288
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1268)), 0, 4))) = v1422
	v1444 = v1422
	goto L253
L289:
	;
	v1466 = v270
	v1467 = v999
	goto L48
L290:
	;
	if v1660 < int32(0) {
		v3736 = v1660
		v3740 = v261
		v3741 = v1467
		goto L11
	} else {
		goto L325
	}
L291:
	;
	goto L290
L292:
	;
	v1485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469)), 0, 4)))
	v1487 = v1485 + int32(1)
	if base.Ui32(v1472) < base.Ui32(v1487) {
		v1660 = v1482
		goto L291
	} else {
		goto L293
	}
L293:
	;
	v1490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v1485)), 0, 1))))
	if v1490 != int32(48) {
		v1660 = v1482
		goto L291
	} else {
		goto L294
	}
L294:
	;
	v1494 = v1485 + int32(2)
	if base.Ui32(v1472) < base.Ui32(v1494) {
		v1660 = v1482
		goto L291
	} else {
		goto L295
	}
L295:
	;
	v1497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v1487)), 0, 1))))
	v1498 = base.I32_extend8_s(v1497)
	if int32(0) <= v1498 {
		goto L297
	} else {
		goto L298
	}
L296:
	;
	if base.Ui32(v1472) < base.Ui32(v1636+v1638) {
		v1660 = v1482
		goto L291
	} else {
		goto L324
	}
L297:
	;
	v1636 = v1497
	v1638 = v1494
	goto L296
L298:
	;
	goto L299
L299:
	;
	v1502 = v1497 & int32(127)
	if v1498 != int32(-128) {
		goto L303
	} else {
		goto L304
	}
L300:
	;
	if v1620 < int32(0) {
		v1660 = v1482
		goto L291
	} else {
		goto L322
	}
L301:
	;
	v1525 = int32(3)
	v1526 = v1497 & v1525
	if base.Ui32(v1525) <= base.Ui32(v1502-int32(1)) {
		goto L312
	} else {
		goto L313
	}
L302:
	;
	v1521 = v1485 + int32(3)
	if base.Ui32(v1472) < base.Ui32(v1521) {
		v1660 = v1482
		goto L291
	} else {
		goto L310
	}
L303:
	;
	if v1502 == int32(1) {
		goto L302
	} else {
		goto L306
	}
L304:
	;
	v1515 = v1473
	goto L305
L305:
	;
	v1516 = v1494 + v1502
	if base.Ui32(v1472) < base.Ui32(v1516) {
		v1660 = v1482
		goto L291
	} else {
		goto L308
	}
L306:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1502) {
		v1660 = v1482
		goto L291
	} else {
		goto L307
	}
L307:
	;
	v1515 = int32(1) << (uint(v1502<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L305
L308:
	;
	if v1502 != 0 {
		v1523 = v1515
		v1524 = v1516
		goto L301
	} else {
		goto L309
	}
L309:
	;
	v1620 = int32(0)
	v1622 = v1494
	v1625 = v1515
	goto L300
L310:
	;
	v1523 = int32(128)
	v1524 = v1521
	goto L301
L311:
	;
	v1620 = v1607
	v1622 = v1524
	v1625 = v1523
	goto L300
L312:
	;
	v1533 = v1497 & int32(124)
	v1536 = v1485 + v1533 + int32(2)
	v1541 = v1533
	goto L315
L313:
	;
	v1572 = int32(0)
	v1574 = v1494
	goto L314
L314:
	;
	v1582 = v1466 + v1574
	v1586 = v1572
	v1592 = v1526
	goto L319
L315:
	;
	v1551 = v1541 - int32(4)
	if v1551 != 0 {
		v1541 = v1551
		goto L315
	} else {
		goto L317
	}
L316:
	;
	v1555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v1536-int32(4))), 0, 4)))
	v1561 = int32(8)
	v1565 = int32(base.Ui32((v1555^base.I32_rotr(v1555, int32(16)))&int32(-16711936))>>(uint(v1561)%32)) ^ base.I32_rotr(v1555, v1561)
	if v1526 == int32(0) {
		v1607 = v1565
		goto L311
	} else {
		goto L318
	}
L317:
	;
	goto L316
L318:
	;
	v1572 = v1565
	v1574 = v1536
	goto L314
L319:
	;
	v1595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1582)), 0, 1))))
	v1598 = v1595 | v1586<<(uint(int32(8))%32)
	v1599 = int32(1)
	v1602 = v1592 - v1599
	if v1602 != 0 {
		v1582 = v1582 + v1599
		v1586 = v1598
		v1592 = v1602
		goto L319
	} else {
		goto L321
	}
L320:
	;
	v1607 = v1598
	goto L311
L321:
	;
	goto L320
L322:
	;
	if base.Ui32(v1620) < base.Ui32(v1625) {
		v1660 = v1482
		goto L291
	} else {
		goto L323
	}
L323:
	;
	v1636 = v1620
	v1638 = v1622
	goto L296
L324:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(16))), 0, 4))) = v1636
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469)), 0, 4))) = v1638
	v1660 = v1636
	goto L291
L325:
	;
	v1664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	v1665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v1664 + v1665
	if int32(0) < v1664 {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v1683 = v261
	v1687 = v265
	goto L329
L327:
	;
	v3500 = v261
	v3504 = v265
	goto L328
L328:
	;
	if v1467 != 0 {
		goto L746
	} else {
		goto L747
	}
L329:
	;
	v1691 = v23 + int32(32)
	v1694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v1695 = int32(0)
	v1704 = int32(-140)
	if v1466 == v1695 {
		v1882 = v1704
		goto L332
	} else {
		goto L333
	}
L330:
	;
	v3500 = v3478
	v3504 = v3480
	goto L328
L331:
	;
	if v1882 < int32(0) {
		v3736 = v1882
		v3740 = v1683
		v3741 = v1467
		goto L11
	} else {
		goto L366
	}
L332:
	;
	goto L331
L333:
	;
	v1707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1691)), 0, 4)))
	v1709 = v1707 + int32(1)
	if base.Ui32(v1694) < base.Ui32(v1709) {
		v1882 = v1704
		goto L332
	} else {
		goto L334
	}
L334:
	;
	v1712 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v1707)), 0, 1))))
	if v1712 != int32(48) {
		v1882 = v1704
		goto L332
	} else {
		goto L335
	}
L335:
	;
	v1716 = v1707 + int32(2)
	if base.Ui32(v1694) < base.Ui32(v1716) {
		v1882 = v1704
		goto L332
	} else {
		goto L336
	}
L336:
	;
	v1719 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v1709)), 0, 1))))
	v1720 = base.I32_extend8_s(v1719)
	if int32(0) <= v1720 {
		goto L338
	} else {
		goto L339
	}
L337:
	;
	if base.Ui32(v1694) < base.Ui32(v1858+v1860) {
		v1882 = v1704
		goto L332
	} else {
		goto L365
	}
L338:
	;
	v1858 = v1719
	v1860 = v1716
	goto L337
L339:
	;
	goto L340
L340:
	;
	v1724 = v1719 & int32(127)
	if v1720 != int32(-128) {
		goto L344
	} else {
		goto L345
	}
L341:
	;
	if v1842 < int32(0) {
		v1882 = v1704
		goto L332
	} else {
		goto L363
	}
L342:
	;
	v1747 = int32(3)
	v1748 = v1719 & v1747
	if base.Ui32(v1747) <= base.Ui32(v1724-int32(1)) {
		goto L353
	} else {
		goto L354
	}
L343:
	;
	v1743 = v1707 + int32(3)
	if base.Ui32(v1694) < base.Ui32(v1743) {
		v1882 = v1704
		goto L332
	} else {
		goto L351
	}
L344:
	;
	if v1724 == int32(1) {
		goto L343
	} else {
		goto L347
	}
L345:
	;
	v1737 = v1695
	goto L346
L346:
	;
	v1738 = v1716 + v1724
	if base.Ui32(v1694) < base.Ui32(v1738) {
		v1882 = v1704
		goto L332
	} else {
		goto L349
	}
L347:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1724) {
		v1882 = v1704
		goto L332
	} else {
		goto L348
	}
L348:
	;
	v1737 = int32(1) << (uint(v1724<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L346
L349:
	;
	if v1724 != 0 {
		v1745 = v1737
		v1746 = v1738
		goto L342
	} else {
		goto L350
	}
L350:
	;
	v1842 = int32(0)
	v1844 = v1716
	v1847 = v1737
	goto L341
L351:
	;
	v1745 = int32(128)
	v1746 = v1743
	goto L342
L352:
	;
	v1842 = v1829
	v1844 = v1746
	v1847 = v1745
	goto L341
L353:
	;
	v1755 = v1719 & int32(124)
	v1758 = v1707 + v1755 + int32(2)
	v1763 = v1755
	goto L356
L354:
	;
	v1794 = int32(0)
	v1796 = v1716
	goto L355
L355:
	;
	v1804 = v1466 + v1796
	v1808 = v1794
	v1814 = v1748
	goto L360
L356:
	;
	v1773 = v1763 - int32(4)
	if v1773 != 0 {
		v1763 = v1773
		goto L356
	} else {
		goto L358
	}
L357:
	;
	v1777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v1758-int32(4))), 0, 4)))
	v1783 = int32(8)
	v1787 = int32(base.Ui32((v1777^base.I32_rotr(v1777, int32(16)))&int32(-16711936))>>(uint(v1783)%32)) ^ base.I32_rotr(v1777, v1783)
	if v1748 == int32(0) {
		v1829 = v1787
		goto L352
	} else {
		goto L359
	}
L358:
	;
	goto L357
L359:
	;
	v1794 = v1787
	v1796 = v1758
	goto L355
L360:
	;
	v1817 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1804)), 0, 1))))
	v1820 = v1817 | v1808<<(uint(int32(8))%32)
	v1821 = int32(1)
	v1824 = v1814 - v1821
	if v1824 != 0 {
		v1804 = v1804 + v1821
		v1808 = v1820
		v1814 = v1824
		goto L360
	} else {
		goto L362
	}
L361:
	;
	v1829 = v1820
	goto L352
L362:
	;
	goto L361
L363:
	;
	if base.Ui32(v1842) < base.Ui32(v1847) {
		v1882 = v1704
		goto L332
	} else {
		goto L364
	}
L364:
	;
	v1858 = v1842
	v1860 = v1844
	goto L337
L365:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(8))), 0, 4))) = v1858
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1691)), 0, 4))) = v1860
	v1882 = v1858
	goto L332
L366:
	;
	v1886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v1887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v1886 + v1887
	v1890 = int32(32)
	v1895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v1896 = int32(0)
	v1897 = m.G0
	v1899 = v1897 - v1890
	m.G0 = v1899
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1899)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1899)), 24, 4))) = v1896
	v1905, v1905__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1899, v1896, v1905, v1905__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1899)), 16, 4))) = int32(21)
	v1912 = F_GetASN_Items(m, int32(15940482), v1899, int32(1), v1896, v1466, v23+v1890, v1895)
	mBase = m.M
	if v1912 == v1896 {
		goto L368
	} else {
		goto L369
	}
L367:
	;
	if v1912 < int32(0) {
		v3736 = v1912
		v3740 = v1683
		v3741 = v1467
		goto L11
	} else {
		goto L371
	}
L368:
	;
	v1915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1899)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(28))), 0, 4))) = v1915
	goto L370
L369:
	;
	goto L370
L370:
	;
	m.G0 = v1899 + int32(32)
	goto L367
L371:
	;
	v1922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	switch base.I32_rotl(v1922-int32(1974503976), int32(16)) - int32(4) {
	case 0:
		goto L374
	case 1:
		goto L373
	default:
		goto L376
	case 3:
		goto L375
	}
L372:
	;
	v3481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	if v3476 < v3481 {
		goto L742
	} else {
		goto L743
	}
L373:
	;
	v2506 = v23 + int32(32)
	v2508 = v23 + int32(15)
	v2509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v2512 = int32(-173)
	if v1466 == int32(0) {
		v2530 = v2512
		goto L530
	} else {
		goto L531
	}
L374:
	;
	v2220 = int32(-140)
	v2222 = v23 + int32(32)
	v2224 = v23 + int32(15)
	v2225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v2228 = int32(-173)
	if v1466 == int32(0) {
		v2246 = v2228
		goto L451
	} else {
		goto L452
	}
L375:
	;
	v1930 = int32(-140)
	v1932 = v23 + int32(32)
	v1934 = v23 + int32(15)
	v1935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v1938 = int32(-173)
	if v1466 == int32(0) {
		v1956 = v1938
		goto L378
	} else {
		goto L379
	}
L376:
	;
	v1929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	v3476 = v1929
	v3478 = v1683
	v3480 = v1687
	goto L372
L377:
	;
	if v1956 < int32(0) {
		v3736 = v1930
		v3740 = v1683
		v3741 = v1467
		goto L11
	} else {
		goto L383
	}
L378:
	;
	goto L377
L379:
	;
	if v1932 == int32(0) {
		v1956 = v1938
		goto L378
	} else {
		goto L380
	}
L380:
	;
	if v1934 == int32(0) {
		v1956 = v1938
		goto L378
	} else {
		goto L381
	}
L381:
	;
	v1946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1932)), 0, 4)))
	v1948 = v1946 + int32(1)
	if base.Ui32(v1935) < base.Ui32(v1948) {
		v1956 = int32(-132)
		goto L378
	} else {
		goto L382
	}
L382:
	;
	v1951 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v1946)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1934)), 0, 1))) = uint8(v1951)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1932)), 0, 4))) = v1948
	v1956 = int32(0)
	goto L378
L383:
	;
	v1960 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 15, 1))))
	if v1960 != int32(160) {
		v3736 = v1930
		v3740 = v1683
		v3741 = v1467
		goto L11
	} else {
		goto L384
	}
L384:
	;
	v1964 = v23 + int32(32)
	v1966 = v23 + int32(20)
	v1967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v1968 = int32(0)
	v1976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1966)), 0, 4))) = v1968
	v1979 = int32(-132)
	v1981 = v1976 + int32(1)
	if base.Ui32(v1967) < base.Ui32(v1981) {
		v2142 = v1979
		goto L386
	} else {
		goto L387
	}
L385:
	;
	if v2160 <= int32(0) {
		goto L422
	} else {
		goto L423
	}
L386:
	;
	v2160 = v2142
	goto L385
L387:
	;
	v1984 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v1976)), 0, 1))))
	v1985 = base.I32_extend8_s(v1984)
	if int32(0) <= v1985 {
		goto L389
	} else {
		goto L390
	}
L388:
	;
	if base.Ui32(v1967) < base.Ui32(v2120+v2123) {
		v2142 = int32(-132)
		goto L386
	} else {
		goto L418
	}
L389:
	;
	v2120 = v1984
	v2123 = v1981
	goto L388
L390:
	;
	goto L391
L391:
	;
	v1989 = v1984 & int32(127)
	if v1985 != int32(-128) {
		goto L395
	} else {
		goto L396
	}
L392:
	;
	v2112 = int32(-140)
	if v2104 < int32(0) {
		v2142 = v2112
		goto L386
	} else {
		goto L416
	}
L393:
	;
	v2013 = int32(3)
	v2014 = v1984 & v2013
	if base.Ui32(v2013) <= base.Ui32(v1989-int32(1)) {
		goto L406
	} else {
		goto L407
	}
L394:
	;
	v2009 = v1976 + int32(2)
	if base.Ui32(v1967) < base.Ui32(v2009) {
		v2142 = v1979
		goto L386
	} else {
		goto L404
	}
L395:
	;
	if v1989 == int32(1) {
		goto L394
	} else {
		goto L398
	}
L396:
	;
	v2003 = v1968
	goto L397
L397:
	;
	v2004 = v1981 + v1989
	if base.Ui32(v1967) < base.Ui32(v2004) {
		v2142 = v1979
		goto L386
	} else {
		goto L402
	}
L398:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1989) {
		goto L399
	} else {
		goto L400
	}
L399:
	;
	v2160 = int32(-140)
	goto L385
L400:
	;
	goto L401
L401:
	;
	v2003 = int32(1) << (uint(v1989<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L397
L402:
	;
	if v1989 != 0 {
		v2011 = v2003
		v2012 = v2004
		goto L393
	} else {
		goto L403
	}
L403:
	;
	v2104 = int32(0)
	v2107 = v1981
	v2110 = v2003
	goto L392
L404:
	;
	v2011 = int32(128)
	v2012 = v2009
	goto L393
L405:
	;
	v2104 = v2092
	v2107 = v2012
	v2110 = v2011
	goto L392
L406:
	;
	v2021 = v1984 & int32(124)
	v2024 = v1976 + v2021 + int32(1)
	v2029 = v2021
	goto L409
L407:
	;
	v2059 = int32(0)
	v2062 = v1981
	goto L408
L408:
	;
	v2072 = v2059
	v2073 = v1466 + v2062
	v2074 = v2014
	goto L413
L409:
	;
	v2038 = v2029 - int32(4)
	if v2038 != 0 {
		v2029 = v2038
		goto L409
	} else {
		goto L411
	}
L410:
	;
	v2042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v2024-int32(4))), 0, 4)))
	v2048 = int32(8)
	v2052 = int32(base.Ui32((v2042^base.I32_rotr(v2042, int32(16)))&int32(-16711936))>>(uint(v2048)%32)) ^ base.I32_rotr(v2042, v2048)
	if v2014 == int32(0) {
		v2092 = v2052
		goto L405
	} else {
		goto L412
	}
L411:
	;
	goto L410
L412:
	;
	v2059 = v2052
	v2062 = v2024
	goto L408
L413:
	;
	v2080 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 0, 1))))
	v2083 = v2080 | v2072<<(uint(int32(8))%32)
	v2084 = int32(1)
	v2087 = v2074 - v2084
	if v2087 != 0 {
		v2072 = v2083
		v2073 = v2073 + v2084
		v2074 = v2087
		goto L413
	} else {
		goto L415
	}
L414:
	;
	v2092 = v2083
	goto L405
L415:
	;
	goto L414
L416:
	;
	if base.Ui32(v2104) < base.Ui32(v2110) {
		v2142 = v2112
		goto L386
	} else {
		goto L417
	}
L417:
	;
	v2120 = v2104
	v2123 = v2107
	goto L388
L418:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 0, 4))) = v2123
	if v2120 == int32(0) {
		goto L419
	} else {
		goto L420
	}
L419:
	;
	v2160 = int32(0)
	goto L385
L420:
	;
	goto L421
L421:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1966)), 0, 4))) = v2120
	v2142 = v2120
	goto L386
L422:
	;
	if v2160 != 0 {
		goto L425
	} else {
		goto L426
	}
L423:
	;
	goto L424
L424:
	;
	v2165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v2166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v2166 != 0 {
		v2215 = v2165
		goto L428
	} else {
		goto L429
	}
L425:
	;
	v2164 = v2160
	goto L427
L426:
	;
	v2164 = int32(-140)
	goto L427
L427:
	;
	v3736 = v2164
	v3740 = v1683
	v3741 = v1467
	goto L11
L428:
	;
	v2217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	v2218 = v2217 + v2215
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = v2218
	v3476 = v2218
	v3478 = v1683
	v3480 = v1687
	goto L372
L429:
	;
	v2167 = F_wolfSSL_Malloc(m, v2165)
	mBase = m.M
	v2168 = m.ExcPending
	if v2168 != 0 {
		goto L19
	} else {
		goto L430
	}
L430:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v2167
	if v2167 == int32(0) {
		goto L431
	} else {
		goto L432
	}
L431:
	;
	v3736 = int32(-125)
	v3740 = v1683
	v3741 = v1467
	goto L11
L432:
	;
	goto L433
L433:
	;
	v2173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	if v2173 != 0 {
		goto L434
	} else {
		goto L435
	}
L434:
	;
	v2174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	base.MemoryCopy(m, v2167, v1466+v2174, v2173)
	goto L436
L435:
	;
	goto L436
L436:
	;
	if l7 != 0 {
		goto L437
	} else {
		goto L438
	}
L437:
	;
	v2177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v2177
	v2215 = v2177
	goto L428
L438:
	;
	goto L439
L439:
	;
	v2179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v2180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v2183 = int32(0)
	v2185 = m.G0
	v2187 = v2185 - int32(16)
	m.G0 = v2187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2187)), 12, 4))) = v2183
	if v2179 == v2183 {
		goto L442
	} else {
		goto L443
	}
L440:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v2208
	v2214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v2215 = v2214
	goto L428
L441:
	;
	m.G0 = v2187 + int32(16)
	goto L440
L442:
	;
	v2208 = int32(-173)
	goto L441
L443:
	;
	goto L444
L444:
	;
	v2196 = int32(0)
	v2197 = F_ToTraditionalInline_ex2(m, v2179, v2187+int32(12), v2180, v23+int32(24), v2196)
	mBase = m.M
	if v2197 < v2196 {
		v2208 = v2197
		goto L441
	} else {
		goto L445
	}
L445:
	;
	v2200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2187)), 12, 4)))
	if base.Ui32(v2180) < base.Ui32(v2200+v2197) {
		goto L446
	} else {
		goto L447
	}
L446:
	;
	v2208 = int32(-132)
	goto L441
L447:
	;
	goto L448
L448:
	;
	if v2197 == int32(0) {
		v2208 = v2197
		goto L441
	} else {
		goto L449
	}
L449:
	;
	base.MemoryCopy(m, v2179, v2179+v2200, v2197)
	v2208 = v2197
	goto L441
L450:
	;
	if v2246 < int32(0) {
		v3736 = v2220
		v3740 = v1683
		v3741 = v1467
		goto L11
	} else {
		goto L456
	}
L451:
	;
	goto L450
L452:
	;
	if v2222 == int32(0) {
		v2246 = v2228
		goto L451
	} else {
		goto L453
	}
L453:
	;
	if v2224 == int32(0) {
		v2246 = v2228
		goto L451
	} else {
		goto L454
	}
L454:
	;
	v2236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2222)), 0, 4)))
	v2238 = v2236 + int32(1)
	if base.Ui32(v2225) < base.Ui32(v2238) {
		v2246 = int32(-132)
		goto L451
	} else {
		goto L455
	}
L455:
	;
	v2241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v2236)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2224)), 0, 1))) = uint8(v2241)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2222)), 0, 4))) = v2238
	v2246 = int32(0)
	goto L451
L456:
	;
	v2250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 15, 1))))
	if v2250 != int32(160) {
		v3736 = v2220
		v3740 = v1683
		v3741 = v1467
		goto L11
	} else {
		goto L457
	}
L457:
	;
	v2254 = v23 + int32(32)
	v2256 = v23 + int32(20)
	v2257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v2258 = int32(0)
	v2266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2254)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2256)), 0, 4))) = v2258
	v2269 = int32(-132)
	v2271 = v2266 + int32(1)
	if base.Ui32(v2257) < base.Ui32(v2271) {
		v2432 = v2269
		goto L459
	} else {
		goto L460
	}
L458:
	;
	if v2450 < int32(0) {
		v3736 = v2450
		v3740 = v1683
		v3741 = v1467
		goto L11
	} else {
		goto L495
	}
L459:
	;
	v2450 = v2432
	goto L458
L460:
	;
	v2274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v2266)), 0, 1))))
	v2275 = base.I32_extend8_s(v2274)
	if int32(0) <= v2275 {
		goto L462
	} else {
		goto L463
	}
L461:
	;
	if base.Ui32(v2257) < base.Ui32(v2410+v2413) {
		v2432 = int32(-132)
		goto L459
	} else {
		goto L491
	}
L462:
	;
	v2410 = v2274
	v2413 = v2271
	goto L461
L463:
	;
	goto L464
L464:
	;
	v2279 = v2274 & int32(127)
	if v2275 != int32(-128) {
		goto L468
	} else {
		goto L469
	}
L465:
	;
	v2402 = int32(-140)
	if v2394 < int32(0) {
		v2432 = v2402
		goto L459
	} else {
		goto L489
	}
L466:
	;
	v2303 = int32(3)
	v2304 = v2274 & v2303
	if base.Ui32(v2303) <= base.Ui32(v2279-int32(1)) {
		goto L479
	} else {
		goto L480
	}
L467:
	;
	v2299 = v2266 + int32(2)
	if base.Ui32(v2257) < base.Ui32(v2299) {
		v2432 = v2269
		goto L459
	} else {
		goto L477
	}
L468:
	;
	if v2279 == int32(1) {
		goto L467
	} else {
		goto L471
	}
L469:
	;
	v2293 = v2258
	goto L470
L470:
	;
	v2294 = v2271 + v2279
	if base.Ui32(v2257) < base.Ui32(v2294) {
		v2432 = v2269
		goto L459
	} else {
		goto L475
	}
L471:
	;
	if base.Ui32(int32(4)) < base.Ui32(v2279) {
		goto L472
	} else {
		goto L473
	}
L472:
	;
	v2450 = int32(-140)
	goto L458
L473:
	;
	goto L474
L474:
	;
	v2293 = int32(1) << (uint(v2279<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L470
L475:
	;
	if v2279 != 0 {
		v2301 = v2293
		v2302 = v2294
		goto L466
	} else {
		goto L476
	}
L476:
	;
	v2394 = int32(0)
	v2397 = v2271
	v2400 = v2293
	goto L465
L477:
	;
	v2301 = int32(128)
	v2302 = v2299
	goto L466
L478:
	;
	v2394 = v2382
	v2397 = v2302
	v2400 = v2301
	goto L465
L479:
	;
	v2311 = v2274 & int32(124)
	v2314 = v2266 + v2311 + int32(1)
	v2319 = v2311
	goto L482
L480:
	;
	v2349 = int32(0)
	v2352 = v2271
	goto L481
L481:
	;
	v2362 = v2349
	v2363 = v1466 + v2352
	v2364 = v2304
	goto L486
L482:
	;
	v2328 = v2319 - int32(4)
	if v2328 != 0 {
		v2319 = v2328
		goto L482
	} else {
		goto L484
	}
L483:
	;
	v2332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v2314-int32(4))), 0, 4)))
	v2338 = int32(8)
	v2342 = int32(base.Ui32((v2332^base.I32_rotr(v2332, int32(16)))&int32(-16711936))>>(uint(v2338)%32)) ^ base.I32_rotr(v2332, v2338)
	if v2304 == int32(0) {
		v2382 = v2342
		goto L478
	} else {
		goto L485
	}
L484:
	;
	goto L483
L485:
	;
	v2349 = v2342
	v2352 = v2314
	goto L481
L486:
	;
	v2370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2363)), 0, 1))))
	v2373 = v2370 | v2362<<(uint(int32(8))%32)
	v2374 = int32(1)
	v2377 = v2364 - v2374
	if v2377 != 0 {
		v2362 = v2373
		v2363 = v2363 + v2374
		v2364 = v2377
		goto L486
	} else {
		goto L488
	}
L487:
	;
	v2382 = v2373
	goto L478
L488:
	;
	goto L487
L489:
	;
	if base.Ui32(v2394) < base.Ui32(v2400) {
		v2432 = v2402
		goto L459
	} else {
		goto L490
	}
L490:
	;
	v2410 = v2394
	v2413 = v2397
	goto L461
L491:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2254)), 0, 4))) = v2413
	if v2410 == int32(0) {
		goto L492
	} else {
		goto L493
	}
L492:
	;
	v2450 = int32(0)
	goto L458
L493:
	;
	goto L494
L494:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2256)), 0, 4))) = v2410
	v2432 = v2410
	goto L459
L495:
	;
	v2454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v2455 = F_wolfSSL_Malloc(m, v2454)
	mBase = m.M
	v2456 = m.ExcPending
	if v2456 != 0 {
		goto L19
	} else {
		goto L496
	}
L496:
	;
	if v2455 == int32(0) {
		v3736 = int32(-125)
		v3740 = v1683
		v3741 = v1467
		goto L11
	} else {
		goto L497
	}
L497:
	;
	v2459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	if v2459 != 0 {
		goto L498
	} else {
		goto L499
	}
L498:
	;
	v2460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	base.MemoryCopy(m, v2455, v1466+v2460, v2459)
	goto L500
L499:
	;
	goto L500
L500:
	;
	v2463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	if l7 != 0 {
		goto L502
	} else {
		goto L503
	}
L501:
	;
	v2479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	if v2479 <= v2478 {
		goto L512
	} else {
		goto L513
	}
L502:
	;
	v2464 = F_wc_DecryptPKCS8Key(m, v2455, v2463, l1, v38)
	mBase = m.M
	v2465 = m.ExcPending
	if v2465 != 0 {
		goto L19
	} else {
		goto L505
	}
L503:
	;
	goto L504
L504:
	;
	v2472 = F_ToTraditionalEnc(m, v2455, v2463, l1, v38, v23+int32(24))
	mBase = m.M
	v2473 = m.ExcPending
	if v2473 != 0 {
		goto L19
	} else {
		goto L508
	}
L505:
	;
	if int32(0) <= v2464 {
		v2478 = v2464
		goto L501
	} else {
		goto L506
	}
L506:
	;
	F_wolfSSL_Free(m, v2455)
	mBase = m.M
	v2469 = m.ExcPending
	if v2469 != 0 {
		goto L19
	} else {
		goto L507
	}
L507:
	;
	v3736 = v2464
	v3740 = v1683
	v3741 = v1467
	goto L11
L508:
	;
	if int32(0) <= v2472 {
		v2478 = v2472
		goto L501
	} else {
		goto L509
	}
L509:
	;
	F_wolfSSL_Free(m, v2455)
	mBase = m.M
	v2477 = m.ExcPending
	if v2477 != 0 {
		goto L19
	} else {
		goto L510
	}
L510:
	;
	v3736 = v2472
	v3740 = v1683
	v3741 = v1467
	goto L11
L511:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = v2478
	v2493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v2493 == int32(0) {
		goto L525
	} else {
		goto L526
	}
L512:
	;
	v2491 = v2455
	goto L511
L513:
	;
	goto L514
L514:
	;
	v2481 = F_wolfSSL_Malloc(m, v2478)
	mBase = m.M
	v2482 = m.ExcPending
	if v2482 != 0 {
		goto L19
	} else {
		goto L515
	}
L515:
	;
	if v2481 == int32(0) {
		goto L516
	} else {
		goto L517
	}
L516:
	;
	F_wolfSSL_Free(m, v2455)
	mBase = m.M
	v2486 = m.ExcPending
	if v2486 != 0 {
		goto L19
	} else {
		goto L519
	}
L517:
	;
	goto L518
L518:
	;
	if v2478 != 0 {
		goto L520
	} else {
		goto L521
	}
L519:
	;
	v3736 = int32(-125)
	v3740 = v1683
	v3741 = v1467
	goto L11
L520:
	;
	base.MemoryCopy(m, v2481, v2455, v2478)
	goto L522
L521:
	;
	goto L522
L522:
	;
	F_wolfSSL_Free(m, v2455)
	mBase = m.M
	v2490 = m.ExcPending
	if v2490 != 0 {
		goto L19
	} else {
		goto L523
	}
L523:
	;
	v2491 = v2481
	goto L511
L524:
	;
	v2502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	v2503 = v2502 + v2501
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = v2503
	v3476 = v2503
	v3478 = v1683
	v3480 = v1687
	goto L372
L525:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v2491
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v2478
	v2501 = v2478
	goto L524
L526:
	;
	goto L527
L527:
	;
	F_wolfSSL_Free(m, v2491)
	mBase = m.M
	v2499 = m.ExcPending
	if v2499 != 0 {
		goto L19
	} else {
		goto L528
	}
L528:
	;
	v2500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v2501 = v2500
	goto L524
L529:
	;
	if v2530 < int32(0) {
		goto L535
	} else {
		goto L536
	}
L530:
	;
	goto L529
L531:
	;
	if v2506 == int32(0) {
		v2530 = v2512
		goto L530
	} else {
		goto L532
	}
L532:
	;
	if v2508 == int32(0) {
		v2530 = v2512
		goto L530
	} else {
		goto L533
	}
L533:
	;
	v2520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2506)), 0, 4)))
	v2522 = v2520 + int32(1)
	if base.Ui32(v2509) < base.Ui32(v2522) {
		v2530 = int32(-132)
		goto L530
	} else {
		goto L534
	}
L534:
	;
	v2525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v2520)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2508)), 0, 1))) = uint8(v2525)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2506)), 0, 4))) = v2522
	v2530 = int32(0)
	goto L530
L535:
	;
	v3736 = int32(-140)
	v3740 = v1683
	v3741 = v1467
	goto L11
L536:
	;
	goto L537
L537:
	;
	v2535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 15, 1))))
	if v2535 != int32(160) {
		goto L538
	} else {
		goto L539
	}
L538:
	;
	v3736 = int32(-140)
	v3740 = v1683
	v3741 = v1467
	goto L11
L539:
	;
	goto L540
L540:
	;
	v2540 = v23 + int32(32)
	v2542 = v23 + int32(20)
	v2543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v2544 = int32(0)
	v2552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2540)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2542)), 0, 4))) = v2544
	v2555 = int32(-132)
	v2557 = v2552 + int32(1)
	if base.Ui32(v2543) < base.Ui32(v2557) {
		v2718 = v2555
		goto L542
	} else {
		goto L543
	}
L541:
	;
	if v2736 < int32(0) {
		v3736 = v2736
		v3740 = v1683
		v3741 = v1467
		goto L11
	} else {
		goto L578
	}
L542:
	;
	v2736 = v2718
	goto L541
L543:
	;
	v2560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v2552)), 0, 1))))
	v2561 = base.I32_extend8_s(v2560)
	if int32(0) <= v2561 {
		goto L545
	} else {
		goto L546
	}
L544:
	;
	if base.Ui32(v2543) < base.Ui32(v2696+v2699) {
		v2718 = int32(-132)
		goto L542
	} else {
		goto L574
	}
L545:
	;
	v2696 = v2560
	v2699 = v2557
	goto L544
L546:
	;
	goto L547
L547:
	;
	v2565 = v2560 & int32(127)
	if v2561 != int32(-128) {
		goto L551
	} else {
		goto L552
	}
L548:
	;
	v2688 = int32(-140)
	if v2680 < int32(0) {
		v2718 = v2688
		goto L542
	} else {
		goto L572
	}
L549:
	;
	v2589 = int32(3)
	v2590 = v2560 & v2589
	if base.Ui32(v2589) <= base.Ui32(v2565-int32(1)) {
		goto L562
	} else {
		goto L563
	}
L550:
	;
	v2585 = v2552 + int32(2)
	if base.Ui32(v2543) < base.Ui32(v2585) {
		v2718 = v2555
		goto L542
	} else {
		goto L560
	}
L551:
	;
	if v2565 == int32(1) {
		goto L550
	} else {
		goto L554
	}
L552:
	;
	v2579 = v2544
	goto L553
L553:
	;
	v2580 = v2557 + v2565
	if base.Ui32(v2543) < base.Ui32(v2580) {
		v2718 = v2555
		goto L542
	} else {
		goto L558
	}
L554:
	;
	if base.Ui32(int32(4)) < base.Ui32(v2565) {
		goto L555
	} else {
		goto L556
	}
L555:
	;
	v2736 = int32(-140)
	goto L541
L556:
	;
	goto L557
L557:
	;
	v2579 = int32(1) << (uint(v2565<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L553
L558:
	;
	if v2565 != 0 {
		v2587 = v2579
		v2588 = v2580
		goto L549
	} else {
		goto L559
	}
L559:
	;
	v2680 = int32(0)
	v2683 = v2557
	v2686 = v2579
	goto L548
L560:
	;
	v2587 = int32(128)
	v2588 = v2585
	goto L549
L561:
	;
	v2680 = v2668
	v2683 = v2588
	v2686 = v2587
	goto L548
L562:
	;
	v2597 = v2560 & int32(124)
	v2600 = v2552 + v2597 + int32(1)
	v2605 = v2597
	goto L565
L563:
	;
	v2635 = int32(0)
	v2638 = v2557
	goto L564
L564:
	;
	v2648 = v2635
	v2649 = v1466 + v2638
	v2650 = v2590
	goto L569
L565:
	;
	v2614 = v2605 - int32(4)
	if v2614 != 0 {
		v2605 = v2614
		goto L565
	} else {
		goto L567
	}
L566:
	;
	v2618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v2600-int32(4))), 0, 4)))
	v2624 = int32(8)
	v2628 = int32(base.Ui32((v2618^base.I32_rotr(v2618, int32(16)))&int32(-16711936))>>(uint(v2624)%32)) ^ base.I32_rotr(v2618, v2624)
	if v2590 == int32(0) {
		v2668 = v2628
		goto L561
	} else {
		goto L568
	}
L567:
	;
	goto L566
L568:
	;
	v2635 = v2628
	v2638 = v2600
	goto L564
L569:
	;
	v2656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2649)), 0, 1))))
	v2659 = v2656 | v2648<<(uint(int32(8))%32)
	v2660 = int32(1)
	v2663 = v2650 - v2660
	if v2663 != 0 {
		v2648 = v2659
		v2649 = v2649 + v2660
		v2650 = v2663
		goto L569
	} else {
		goto L571
	}
L570:
	;
	v2668 = v2659
	goto L561
L571:
	;
	goto L570
L572:
	;
	if base.Ui32(v2680) < base.Ui32(v2686) {
		v2718 = v2688
		goto L542
	} else {
		goto L573
	}
L573:
	;
	v2696 = v2680
	v2699 = v2683
	goto L544
L574:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2540)), 0, 4))) = v2699
	if v2696 == int32(0) {
		goto L575
	} else {
		goto L576
	}
L575:
	;
	v2736 = int32(0)
	goto L541
L576:
	;
	goto L577
L577:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2542)), 0, 4))) = v2696
	v2718 = v2696
	goto L542
L578:
	;
	v2740 = v23 + int32(32)
	v2743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v2744 = int32(0)
	v2753 = int32(-140)
	if v1466 == v2744 {
		v2931 = v2753
		goto L580
	} else {
		goto L581
	}
L579:
	;
	if v2931 < int32(0) {
		v3736 = v2931
		v3740 = v1683
		v3741 = v1467
		goto L11
	} else {
		goto L614
	}
L580:
	;
	goto L579
L581:
	;
	v2756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2740)), 0, 4)))
	v2758 = v2756 + int32(1)
	if base.Ui32(v2743) < base.Ui32(v2758) {
		v2931 = v2753
		goto L580
	} else {
		goto L582
	}
L582:
	;
	v2761 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v2756)), 0, 1))))
	if v2761 != int32(48) {
		v2931 = v2753
		goto L580
	} else {
		goto L583
	}
L583:
	;
	v2765 = v2756 + int32(2)
	if base.Ui32(v2743) < base.Ui32(v2765) {
		v2931 = v2753
		goto L580
	} else {
		goto L584
	}
L584:
	;
	v2768 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v2758)), 0, 1))))
	v2769 = base.I32_extend8_s(v2768)
	if int32(0) <= v2769 {
		goto L586
	} else {
		goto L587
	}
L585:
	;
	if base.Ui32(v2743) < base.Ui32(v2907+v2909) {
		v2931 = v2753
		goto L580
	} else {
		goto L613
	}
L586:
	;
	v2907 = v2768
	v2909 = v2765
	goto L585
L587:
	;
	goto L588
L588:
	;
	v2773 = v2768 & int32(127)
	if v2769 != int32(-128) {
		goto L592
	} else {
		goto L593
	}
L589:
	;
	if v2891 < int32(0) {
		v2931 = v2753
		goto L580
	} else {
		goto L611
	}
L590:
	;
	v2796 = int32(3)
	v2797 = v2768 & v2796
	if base.Ui32(v2796) <= base.Ui32(v2773-int32(1)) {
		goto L601
	} else {
		goto L602
	}
L591:
	;
	v2792 = v2756 + int32(3)
	if base.Ui32(v2743) < base.Ui32(v2792) {
		v2931 = v2753
		goto L580
	} else {
		goto L599
	}
L592:
	;
	if v2773 == int32(1) {
		goto L591
	} else {
		goto L595
	}
L593:
	;
	v2786 = v2744
	goto L594
L594:
	;
	v2787 = v2765 + v2773
	if base.Ui32(v2743) < base.Ui32(v2787) {
		v2931 = v2753
		goto L580
	} else {
		goto L597
	}
L595:
	;
	if base.Ui32(int32(4)) < base.Ui32(v2773) {
		v2931 = v2753
		goto L580
	} else {
		goto L596
	}
L596:
	;
	v2786 = int32(1) << (uint(v2773<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L594
L597:
	;
	if v2773 != 0 {
		v2794 = v2786
		v2795 = v2787
		goto L590
	} else {
		goto L598
	}
L598:
	;
	v2891 = int32(0)
	v2893 = v2765
	v2896 = v2786
	goto L589
L599:
	;
	v2794 = int32(128)
	v2795 = v2792
	goto L590
L600:
	;
	v2891 = v2878
	v2893 = v2795
	v2896 = v2794
	goto L589
L601:
	;
	v2804 = v2768 & int32(124)
	v2807 = v2756 + v2804 + int32(2)
	v2812 = v2804
	goto L604
L602:
	;
	v2843 = int32(0)
	v2845 = v2765
	goto L603
L603:
	;
	v2853 = v1466 + v2845
	v2857 = v2843
	v2863 = v2797
	goto L608
L604:
	;
	v2822 = v2812 - int32(4)
	if v2822 != 0 {
		v2812 = v2822
		goto L604
	} else {
		goto L606
	}
L605:
	;
	v2826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v2807-int32(4))), 0, 4)))
	v2832 = int32(8)
	v2836 = int32(base.Ui32((v2826^base.I32_rotr(v2826, int32(16)))&int32(-16711936))>>(uint(v2832)%32)) ^ base.I32_rotr(v2826, v2832)
	if v2797 == int32(0) {
		v2878 = v2836
		goto L600
	} else {
		goto L607
	}
L606:
	;
	goto L605
L607:
	;
	v2843 = v2836
	v2845 = v2807
	goto L603
L608:
	;
	v2866 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2853)), 0, 1))))
	v2869 = v2866 | v2857<<(uint(int32(8))%32)
	v2870 = int32(1)
	v2873 = v2863 - v2870
	if v2873 != 0 {
		v2853 = v2853 + v2870
		v2857 = v2869
		v2863 = v2873
		goto L608
	} else {
		goto L610
	}
L609:
	;
	v2878 = v2869
	goto L600
L610:
	;
	goto L609
L611:
	;
	if base.Ui32(v2891) < base.Ui32(v2896) {
		v2931 = v2753
		goto L580
	} else {
		goto L612
	}
L612:
	;
	v2907 = v2891
	v2909 = v2893
	goto L585
L613:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(20))), 0, 4))) = v2907
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2740)), 0, 4))) = v2909
	v2931 = v2907
	goto L580
L614:
	;
	v2935 = int32(32)
	v2940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v2941 = int32(0)
	v2942 = m.G0
	v2944 = v2942 - v2935
	m.G0 = v2944
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2944)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2944)), 24, 4))) = v2941
	v2950, v2950__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v2944, v2941, v2950, v2950__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2944)), 16, 4))) = int32(21)
	v2957 = F_GetASN_Items(m, int32(15940482), v2944, int32(1), v2941, v1466, v23+v2935, v2940)
	mBase = m.M
	if v2957 == v2941 {
		goto L616
	} else {
		goto L617
	}
L615:
	;
	if v2957 < int32(0) {
		v3736 = v2957
		v3740 = v1683
		v3741 = v1467
		goto L11
	} else {
		goto L619
	}
L616:
	;
	v2960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2944)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(28))), 0, 4))) = v2960
	goto L618
L617:
	;
	goto L618
L618:
	;
	m.G0 = v2944 + int32(32)
	goto L615
L619:
	;
	v2967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	if v2967 == int32(256477748) {
		goto L620
	} else {
		goto L621
	}
L620:
	;
	v2971 = v23 + int32(32)
	v2973 = v23 + int32(15)
	v2974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v2977 = int32(-173)
	if v1466 == int32(0) {
		v2995 = v2977
		goto L624
	} else {
		goto L625
	}
L621:
	;
	goto L622
L622:
	;
	v3442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v3443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	v3444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	if v3442 < v3443+v3444 {
		v3736 = int32(-140)
		v3740 = v1683
		v3741 = v1467
		goto L11
	} else {
		goto L728
	}
L623:
	;
	if v2995 < int32(0) {
		goto L629
	} else {
		goto L630
	}
L624:
	;
	goto L623
L625:
	;
	if v2971 == int32(0) {
		v2995 = v2977
		goto L624
	} else {
		goto L626
	}
L626:
	;
	if v2973 == int32(0) {
		v2995 = v2977
		goto L624
	} else {
		goto L627
	}
L627:
	;
	v2985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2971)), 0, 4)))
	v2987 = v2985 + int32(1)
	if base.Ui32(v2974) < base.Ui32(v2987) {
		v2995 = int32(-132)
		goto L624
	} else {
		goto L628
	}
L628:
	;
	v2990 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v2985)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2973)), 0, 1))) = uint8(v2990)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2971)), 0, 4))) = v2987
	v2995 = int32(0)
	goto L624
L629:
	;
	v3736 = int32(-140)
	v3740 = v1683
	v3741 = v1467
	goto L11
L630:
	;
	goto L631
L631:
	;
	v3000 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 15, 1))))
	if v3000 != int32(160) {
		goto L632
	} else {
		goto L633
	}
L632:
	;
	v3736 = int32(-140)
	v3740 = v1683
	v3741 = v1467
	goto L11
L633:
	;
	goto L634
L634:
	;
	v3005 = v23 + int32(32)
	v3007 = v23 + int32(20)
	v3008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v3009 = int32(0)
	v3017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3005)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3007)), 0, 4))) = v3009
	v3020 = int32(-132)
	v3022 = v3017 + int32(1)
	if base.Ui32(v3008) < base.Ui32(v3022) {
		v3183 = v3020
		goto L636
	} else {
		goto L637
	}
L635:
	;
	if v3201 <= int32(0) {
		goto L672
	} else {
		goto L673
	}
L636:
	;
	v3201 = v3183
	goto L635
L637:
	;
	v3025 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v3017)), 0, 1))))
	v3026 = base.I32_extend8_s(v3025)
	if int32(0) <= v3026 {
		goto L639
	} else {
		goto L640
	}
L638:
	;
	if base.Ui32(v3008) < base.Ui32(v3161+v3164) {
		v3183 = int32(-132)
		goto L636
	} else {
		goto L668
	}
L639:
	;
	v3161 = v3025
	v3164 = v3022
	goto L638
L640:
	;
	goto L641
L641:
	;
	v3030 = v3025 & int32(127)
	if v3026 != int32(-128) {
		goto L645
	} else {
		goto L646
	}
L642:
	;
	v3153 = int32(-140)
	if v3145 < int32(0) {
		v3183 = v3153
		goto L636
	} else {
		goto L666
	}
L643:
	;
	v3054 = int32(3)
	v3055 = v3025 & v3054
	if base.Ui32(v3054) <= base.Ui32(v3030-int32(1)) {
		goto L656
	} else {
		goto L657
	}
L644:
	;
	v3050 = v3017 + int32(2)
	if base.Ui32(v3008) < base.Ui32(v3050) {
		v3183 = v3020
		goto L636
	} else {
		goto L654
	}
L645:
	;
	if v3030 == int32(1) {
		goto L644
	} else {
		goto L648
	}
L646:
	;
	v3044 = v3009
	goto L647
L647:
	;
	v3045 = v3022 + v3030
	if base.Ui32(v3008) < base.Ui32(v3045) {
		v3183 = v3020
		goto L636
	} else {
		goto L652
	}
L648:
	;
	if base.Ui32(int32(4)) < base.Ui32(v3030) {
		goto L649
	} else {
		goto L650
	}
L649:
	;
	v3201 = int32(-140)
	goto L635
L650:
	;
	goto L651
L651:
	;
	v3044 = int32(1) << (uint(v3030<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L647
L652:
	;
	if v3030 != 0 {
		v3052 = v3044
		v3053 = v3045
		goto L643
	} else {
		goto L653
	}
L653:
	;
	v3145 = int32(0)
	v3148 = v3022
	v3151 = v3044
	goto L642
L654:
	;
	v3052 = int32(128)
	v3053 = v3050
	goto L643
L655:
	;
	v3145 = v3133
	v3148 = v3053
	v3151 = v3052
	goto L642
L656:
	;
	v3062 = v3025 & int32(124)
	v3065 = v3017 + v3062 + int32(1)
	v3070 = v3062
	goto L659
L657:
	;
	v3100 = int32(0)
	v3103 = v3022
	goto L658
L658:
	;
	v3113 = v3100
	v3114 = v1466 + v3103
	v3115 = v3055
	goto L663
L659:
	;
	v3079 = v3070 - int32(4)
	if v3079 != 0 {
		v3070 = v3079
		goto L659
	} else {
		goto L661
	}
L660:
	;
	v3083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v3065-int32(4))), 0, 4)))
	v3089 = int32(8)
	v3093 = int32(base.Ui32((v3083^base.I32_rotr(v3083, int32(16)))&int32(-16711936))>>(uint(v3089)%32)) ^ base.I32_rotr(v3083, v3089)
	if v3055 == int32(0) {
		v3133 = v3093
		goto L655
	} else {
		goto L662
	}
L661:
	;
	goto L660
L662:
	;
	v3100 = v3093
	v3103 = v3065
	goto L658
L663:
	;
	v3121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3114)), 0, 1))))
	v3124 = v3121 | v3113<<(uint(int32(8))%32)
	v3125 = int32(1)
	v3128 = v3115 - v3125
	if v3128 != 0 {
		v3113 = v3124
		v3114 = v3114 + v3125
		v3115 = v3128
		goto L663
	} else {
		goto L665
	}
L664:
	;
	v3133 = v3124
	goto L655
L665:
	;
	goto L664
L666:
	;
	if base.Ui32(v3145) < base.Ui32(v3151) {
		v3183 = v3153
		goto L636
	} else {
		goto L667
	}
L667:
	;
	v3161 = v3145
	v3164 = v3148
	goto L638
L668:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3005)), 0, 4))) = v3164
	if v3161 == int32(0) {
		goto L669
	} else {
		goto L670
	}
L669:
	;
	v3201 = int32(0)
	goto L635
L670:
	;
	goto L671
L671:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3007)), 0, 4))) = v3161
	v3183 = v3161
	goto L636
L672:
	;
	if v3201 != 0 {
		goto L675
	} else {
		goto L676
	}
L673:
	;
	goto L674
L674:
	;
	v3207 = v23 + int32(32)
	v3209 = v23 + int32(15)
	v3210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v3213 = int32(-173)
	if v1466 == int32(0) {
		v3231 = v3213
		goto L679
	} else {
		goto L680
	}
L675:
	;
	v3205 = v3201
	goto L677
L676:
	;
	v3205 = int32(-140)
	goto L677
L677:
	;
	v3736 = v3205
	v3740 = v1683
	v3741 = v1467
	goto L11
L678:
	;
	if v3231 < int32(0) {
		goto L684
	} else {
		goto L685
	}
L679:
	;
	goto L678
L680:
	;
	if v3207 == int32(0) {
		v3231 = v3213
		goto L679
	} else {
		goto L681
	}
L681:
	;
	if v3209 == int32(0) {
		v3231 = v3213
		goto L679
	} else {
		goto L682
	}
L682:
	;
	v3221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3207)), 0, 4)))
	v3223 = v3221 + int32(1)
	if base.Ui32(v3210) < base.Ui32(v3223) {
		v3231 = int32(-132)
		goto L679
	} else {
		goto L683
	}
L683:
	;
	v3226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v3221)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3209)), 0, 1))) = uint8(v3226)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3207)), 0, 4))) = v3223
	v3231 = int32(0)
	goto L679
L684:
	;
	v3736 = int32(-140)
	v3740 = v1683
	v3741 = v1467
	goto L11
L685:
	;
	goto L686
L686:
	;
	v3236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 15, 1))))
	if v3236 != int32(4) {
		goto L687
	} else {
		goto L688
	}
L687:
	;
	v3736 = int32(-140)
	v3740 = v1683
	v3741 = v1467
	goto L11
L688:
	;
	goto L689
L689:
	;
	v3241 = v23 + int32(32)
	v3243 = v23 + int32(20)
	v3244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	v3245 = int32(0)
	v3253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3241)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3243)), 0, 4))) = v3245
	v3256 = int32(-132)
	v3258 = v3253 + int32(1)
	if base.Ui32(v3244) < base.Ui32(v3258) {
		v3419 = v3256
		goto L691
	} else {
		goto L692
	}
L690:
	;
	if v3437 < int32(0) {
		v3736 = v3437
		v3740 = v1683
		v3741 = v1467
		goto L11
	} else {
		goto L727
	}
L691:
	;
	v3437 = v3419
	goto L690
L692:
	;
	v3261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v3253)), 0, 1))))
	v3262 = base.I32_extend8_s(v3261)
	if int32(0) <= v3262 {
		goto L694
	} else {
		goto L695
	}
L693:
	;
	if base.Ui32(v3244) < base.Ui32(v3397+v3400) {
		v3419 = int32(-132)
		goto L691
	} else {
		goto L723
	}
L694:
	;
	v3397 = v3261
	v3400 = v3258
	goto L693
L695:
	;
	goto L696
L696:
	;
	v3266 = v3261 & int32(127)
	if v3262 != int32(-128) {
		goto L700
	} else {
		goto L701
	}
L697:
	;
	v3389 = int32(-140)
	if v3381 < int32(0) {
		v3419 = v3389
		goto L691
	} else {
		goto L721
	}
L698:
	;
	v3290 = int32(3)
	v3291 = v3261 & v3290
	if base.Ui32(v3290) <= base.Ui32(v3266-int32(1)) {
		goto L711
	} else {
		goto L712
	}
L699:
	;
	v3286 = v3253 + int32(2)
	if base.Ui32(v3244) < base.Ui32(v3286) {
		v3419 = v3256
		goto L691
	} else {
		goto L709
	}
L700:
	;
	if v3266 == int32(1) {
		goto L699
	} else {
		goto L703
	}
L701:
	;
	v3280 = v3245
	goto L702
L702:
	;
	v3281 = v3258 + v3266
	if base.Ui32(v3244) < base.Ui32(v3281) {
		v3419 = v3256
		goto L691
	} else {
		goto L707
	}
L703:
	;
	if base.Ui32(int32(4)) < base.Ui32(v3266) {
		goto L704
	} else {
		goto L705
	}
L704:
	;
	v3437 = int32(-140)
	goto L690
L705:
	;
	goto L706
L706:
	;
	v3280 = int32(1) << (uint(v3266<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L702
L707:
	;
	if v3266 != 0 {
		v3288 = v3280
		v3289 = v3281
		goto L698
	} else {
		goto L708
	}
L708:
	;
	v3381 = int32(0)
	v3384 = v3258
	v3387 = v3280
	goto L697
L709:
	;
	v3288 = int32(128)
	v3289 = v3286
	goto L698
L710:
	;
	v3381 = v3369
	v3384 = v3289
	v3387 = v3288
	goto L697
L711:
	;
	v3298 = v3261 & int32(124)
	v3301 = v3253 + v3298 + int32(1)
	v3306 = v3298
	goto L714
L712:
	;
	v3336 = int32(0)
	v3339 = v3258
	goto L713
L713:
	;
	v3349 = v3336
	v3350 = v1466 + v3339
	v3351 = v3291
	goto L718
L714:
	;
	v3315 = v3306 - int32(4)
	if v3315 != 0 {
		v3306 = v3315
		goto L714
	} else {
		goto L716
	}
L715:
	;
	v3319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466+v3301-int32(4))), 0, 4)))
	v3325 = int32(8)
	v3329 = int32(base.Ui32((v3319^base.I32_rotr(v3319, int32(16)))&int32(-16711936))>>(uint(v3325)%32)) ^ base.I32_rotr(v3319, v3325)
	if v3291 == int32(0) {
		v3369 = v3329
		goto L710
	} else {
		goto L717
	}
L716:
	;
	goto L715
L717:
	;
	v3336 = v3329
	v3339 = v3301
	goto L713
L718:
	;
	v3357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3350)), 0, 1))))
	v3360 = v3357 | v3349<<(uint(int32(8))%32)
	v3361 = int32(1)
	v3364 = v3351 - v3361
	if v3364 != 0 {
		v3349 = v3360
		v3350 = v3350 + v3361
		v3351 = v3364
		goto L718
	} else {
		goto L720
	}
L719:
	;
	v3369 = v3360
	goto L710
L720:
	;
	goto L719
L721:
	;
	if base.Ui32(v3381) < base.Ui32(v3387) {
		v3419 = v3389
		goto L691
	} else {
		goto L722
	}
L722:
	;
	v3397 = v3381
	v3400 = v3384
	goto L693
L723:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3241)), 0, 4))) = v3400
	if v3397 == int32(0) {
		goto L724
	} else {
		goto L725
	}
L724:
	;
	v3437 = int32(0)
	goto L690
L725:
	;
	goto L726
L726:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3243)), 0, 4))) = v3397
	v3419 = v3397
	goto L691
L727:
	;
	goto L622
L728:
	;
	v3447 = int32(-125)
	v3449 = F_wolfSSL_Malloc(m, int32(12))
	mBase = m.M
	v3450 = m.ExcPending
	if v3450 != 0 {
		goto L19
	} else {
		goto L729
	}
L729:
	;
	if v3449 == int32(0) {
		v3736 = v3447
		v3740 = v1683
		v3741 = v1467
		goto L11
	} else {
		goto L730
	}
L730:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3449)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3449)), 0, 8))) = int64(0)
	v3457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v3458 = F_wolfSSL_Malloc(m, v3457)
	mBase = m.M
	v3459 = m.ExcPending
	if v3459 != 0 {
		goto L19
	} else {
		goto L731
	}
L731:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3449)), 0, 4))) = v3458
	if v3458 == int32(0) {
		goto L732
	} else {
		goto L733
	}
L732:
	;
	F_wolfSSL_Free(m, v3449)
	mBase = m.M
	v3464 = m.ExcPending
	if v3464 != 0 {
		goto L19
	} else {
		goto L735
	}
L733:
	;
	goto L734
L734:
	;
	v3465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	if v3465 != 0 {
		goto L736
	} else {
		goto L737
	}
L735:
	;
	v3736 = v3447
	v3740 = v1683
	v3741 = v1467
	goto L11
L736:
	;
	v3466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	base.MemoryCopy(m, v3458, v1466+v3466, v3465)
	goto L738
L737:
	;
	goto L738
L738:
	;
	v3469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3449)), 4, 4))) = v3469
	if v1683 != 0 {
		goto L739
	} else {
		goto L740
	}
L739:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687)), 8, 4))) = v3449
	v3472 = v1683
	goto L741
L740:
	;
	v3472 = v3449
	goto L741
L741:
	;
	v3473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	v3474 = v3473 + v3469
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = v3474
	v3476 = v3474
	v3478 = v3472
	v3480 = v3449
	goto L372
L742:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = v3481
	v3484 = v3481
	goto L744
L743:
	;
	v3484 = v3476
	goto L744
L744:
	;
	v3485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	if v3484 < v3485 {
		v1683 = v3478
		v1687 = v3480
		goto L329
	} else {
		goto L745
	}
L745:
	;
	goto L330
L746:
	;
	F_wolfSSL_Free(m, v1467)
	mBase = m.M
	v3508 = m.ExcPending
	if v3508 != 0 {
		goto L19
	} else {
		goto L749
	}
L747:
	;
	goto L748
L748:
	;
	v3509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4)))
	v3511 = v267 + int32(1)
	v3512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3512)), 12, 4)))
	if base.Ui32(v3511) < base.Ui32(v3513) {
		v258 = v3509
		v261 = v3500
		v265 = v3504
		v267 = v3511
		goto L46
	} else {
		goto L750
	}
L749:
	;
	goto L748
L750:
	;
	goto L47
L751:
	;
	if v3500 != 0 {
		goto L42
	} else {
		goto L752
	}
L752:
	;
	v3634 = int32(0)
	goto L41
L753:
	;
	v3634 = int32(0)
	goto L41
L754:
	;
	v3546 = v23 + int32(32)
	v3547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3525)), 0, 4)))
	v3548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3525)), 4, 4)))
	v3549, v3549__h = 0x0, 0x0
	if v3546 != 0 {
		goto L757
	} else {
		goto L758
	}
L755:
	;
	v3634 = v3500
	goto L41
L756:
	;
	v3586 = int32(0)
	v3590 = F_ParseCertRelative(m, v23+int32(32), v3586, v3586, v3586, v3586)
	mBase = m.M
	v3591 = m.ExcPending
	if v3591 != 0 {
		goto L19
	} else {
		goto L761
	}
L757:
	;
	v3550 = int32(0)
	base.MemoryFill(m, v3546, v3550, int32(1420))
	v3553, v3553__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v3546, int32(1272), v3553, v3553__h)
	v3556 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3546)), 1148, 1))) = uint8(v3556)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3546)), 1136, 1))) = uint8(v3556)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3546)), 1124, 1))) = uint8(v3556)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3546)), 1112, 1))) = uint8(v3556)
	v3564 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3546)), 1100, 1))) = uint8(v3564)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3546)), 1088, 1))) = uint8(v3556)
	v3568 = int32(127)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3546)), 1006, 2))) = uint16(v3568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3546)), 856, 4))) = v3523
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3546)), 852, 4))) = v3548
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3546)), 844, 4))) = v3547
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3546)), 116, 1))) = uint8(v3556)
	base.Simd_p_v128_store(m, v3546, int32(1256), v3549, v3549__h)
	base.Simd_p_v128_store(m, v3546, int32(1288), v3549, v3549__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3546)), 1304, 4))) = v3550
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3546)), 1252, 4))) = v3523
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3546)), 1276, 4))) = int32(-2)
	goto L759
L758:
	;
	goto L759
L759:
	;
	goto L756
L760:
	;
	F_FreeDecodedCert(m, v23+int32(32))
	mBase = m.M
	v3619 = m.ExcPending
	if v3619 != 0 {
		goto L19
	} else {
		goto L771
	}
L761:
	;
	if v3590 != 0 {
		goto L760
	} else {
		goto L762
	}
L762:
	;
	v3592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v3593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v3597 = F_wc_CheckPrivateKeyCert(m, v3592, v3593, v23+int32(32), int32(0), v3523)
	mBase = m.M
	v3598 = m.ExcPending
	if v3598 != 0 {
		goto L19
	} else {
		goto L763
	}
L763:
	;
	if v3597 != int32(1) {
		goto L760
	} else {
		goto L764
	}
L764:
	;
	v3601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3525)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v3601
	v3603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3525)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v3603
	v3605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3525)), 8, 4)))
	if v3534 == int32(0) {
		goto L766
	} else {
		goto L767
	}
L765:
	;
	F_FreeDecodedCert(m, v23+int32(32))
	mBase = m.M
	v3613 = m.ExcPending
	if v3613 != 0 {
		goto L19
	} else {
		goto L769
	}
L766:
	;
	v3609 = v3605
	goto L765
L767:
	;
	goto L768
L768:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3534)), 8, 4))) = v3605
	v3609 = v3500
	goto L765
L769:
	;
	F_wolfSSL_Free(m, v3525)
	mBase = m.M
	v3615 = m.ExcPending
	if v3615 != 0 {
		goto L19
	} else {
		goto L770
	}
L770:
	;
	v3634 = v3609
	goto L41
L771:
	;
	v3620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3525)), 8, 4)))
	if v3620 != 0 {
		__phi3525 = v3620
		__phi3534 = v3525
		v3525 = __phi3525
		v3534 = __phi3534
		goto L754
	} else {
		goto L772
	}
L772:
	;
	goto L755
L773:
	;
	if v3634 == int32(0) {
		goto L38
	} else {
		goto L774
	}
L774:
	;
	v3656 = v3634
	goto L775
L775:
	;
	v3663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3656)), 8, 4)))
	v3664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3656)), 0, 4)))
	if v3664 != 0 {
		goto L777
	} else {
		goto L778
	}
L776:
	;
	goto L38
L777:
	;
	F_wolfSSL_Free(m, v3664)
	mBase = m.M
	v3666 = m.ExcPending
	if v3666 != 0 {
		goto L19
	} else {
		goto L780
	}
L778:
	;
	goto L779
L779:
	;
	F_wolfSSL_Free(m, v3656)
	mBase = m.M
	v3668 = m.ExcPending
	if v3668 != 0 {
		goto L19
	} else {
		goto L781
	}
L780:
	;
	goto L779
L781:
	;
	if v3663 != 0 {
		v3656 = v3663
		goto L775
	} else {
		goto L782
	}
L782:
	;
	goto L776
L783:
	;
	v3685 = v3669
	goto L39
L784:
	;
	F_wolfSSL_Free(m, v3747)
	mBase = m.M
	v3749 = m.ExcPending
	if v3749 != 0 {
		goto L19
	} else {
		goto L787
	}
L785:
	;
	goto L786
L786:
	;
	if v3741 != 0 {
		goto L788
	} else {
		goto L789
	}
L787:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	goto L786
L788:
	;
	F_wolfSSL_Free(m, v3741)
	mBase = m.M
	v3753 = m.ExcPending
	if v3753 != 0 {
		goto L19
	} else {
		goto L791
	}
L789:
	;
	goto L790
L790:
	;
	if v3740 != 0 {
		goto L792
	} else {
		goto L793
	}
L791:
	;
	goto L790
L792:
	;
	v3767 = v3740
	goto L795
L793:
	;
	goto L794
L794:
	;
	v3813 = v3736
	goto L1
L795:
	;
	v3774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3767)), 8, 4)))
	v3775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3767)), 0, 4)))
	if v3775 != 0 {
		goto L797
	} else {
		goto L798
	}
L796:
	;
	goto L794
L797:
	;
	F_wolfSSL_Free(m, v3775)
	mBase = m.M
	v3777 = m.ExcPending
	if v3777 != 0 {
		goto L19
	} else {
		goto L800
	}
L798:
	;
	goto L799
L799:
	;
	F_wolfSSL_Free(m, v3767)
	mBase = m.M
	v3779 = m.ExcPending
	if v3779 != 0 {
		goto L19
	} else {
		goto L801
	}
L800:
	;
	goto L799
L801:
	;
	if v3774 != 0 {
		v3767 = v3774
		goto L795
	} else {
		goto L802
	}
L802:
	;
	goto L796
}
