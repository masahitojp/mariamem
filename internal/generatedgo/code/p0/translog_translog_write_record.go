package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_translog_write_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v74 int32
	_ = v74
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v183 int32
	_ = v183
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int64
	_ = v217
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v266 int32
	_ = v266
	var v287 int32
	_ = v287
	var v319 int32
	_ = v319
	var v352 int64
	_ = v352
	var v358 int32
	_ = v358
	var v360 int64
	_ = v360
	var v363 int64
	_ = v363
	var v371 int32
	_ = v371
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v428 int32
	_ = v428
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v517, v517__h uint64
	_, _ = v517, v517__h
	var v525, v525__h uint64
	_, _ = v525, v525__h
	var v530, v530__h uint64
	_, _ = v530, v530__h
	var v533, v533__h uint64
	_, _ = v533, v533__h
	var v534, v534__h uint64
	_, _ = v534, v534__h
	var v538 int32
	_ = v538
	var v541, v541__h uint64
	_, _ = v541, v541__h
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v620 int32
	_ = v620
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v690 int32
	_ = v690
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v778 int32
	_ = v778
	var v780 int64
	_ = v780
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v831 int32
	_ = v831
	var v835 int32
	_ = v835
	var v839 int32
	_ = v839
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v850 int32
	_ = v850
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v883 int32
	_ = v883
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v916 int32
	_ = v916
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v938 int32
	_ = v938
	var v942 int32
	_ = v942
	var v948 int32
	_ = v948
	var v956 int64
	_ = v956
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v968 int32
	_ = v968
	var v976 int32
	_ = v976
	var v981 int32
	_ = v981
	var v988 int64
	_ = v988
	var v994 int32
	_ = v994
	var v999 int32
	_ = v999
	var v1007 int32
	_ = v1007
	var v1012 int32
	_ = v1012
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1030 int32
	_ = v1030
	var v1036 int32
	_ = v1036
	var v1046 int32
	_ = v1046
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1052 int32
	_ = v1052
	var v1056 int32
	_ = v1056
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1079 int32
	_ = v1079
	var v1090 int32
	_ = v1090
	var v1092 int32
	_ = v1092
	var v1096 int32
	_ = v1096
	var v1099 int32
	_ = v1099
	var v1101 int32
	_ = v1101
	var v1103 int64
	_ = v1103
	var v1108 int32
	_ = v1108
	var v1113 int64
	_ = v1113
	var v1116 int32
	_ = v1116
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1159 int32
	_ = v1159
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1170 int32
	_ = v1170
	var v1172 int32
	_ = v1172
	var v1174 int32
	_ = v1174
	var v1178 int32
	_ = v1178
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1182 int64
	_ = v1182
	var v1186 int32
	_ = v1186
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1192 int32
	_ = v1192
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1203 int64
	_ = v1203
	var v1206 int32
	_ = v1206
	var v1209 int32
	_ = v1209
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1216 int32
	_ = v1216
	var v1219 int32
	_ = v1219
	var v1221 int32
	_ = v1221
	var v1223 int32
	_ = v1223
	var v1229 int32
	_ = v1229
	var v1231 int32
	_ = v1231
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1238 int64
	_ = v1238
	var v1241 int32
	_ = v1241
	var v1244 int64
	_ = v1244
	var v1247 int32
	_ = v1247
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1253 int32
	_ = v1253
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1262 int32
	_ = v1262
	var v1265 int32
	_ = v1265
	var v1268 int32
	_ = v1268
	var v1269 int32
	_ = v1269
	var v1272 int32
	_ = v1272
	var v1274 int32
	_ = v1274
	var v1275, v1275__h uint64
	_, _ = v1275, v1275__h
	var v1279 int32
	_ = v1279
	var v1283, v1283__h uint64
	_, _ = v1283, v1283__h
	var v1287 int32
	_ = v1287
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1294 int32
	_ = v1294
	var v1296 int32
	_ = v1296
	var v1297 int32
	_ = v1297
	var v1299 int32
	_ = v1299
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1305 int32
	_ = v1305
	var v1309 int32
	_ = v1309
	var v1314 int32
	_ = v1314
	var v1315 int32
	_ = v1315
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1318 int64
	_ = v1318
	var v1321 int32
	_ = v1321
	var v1324 int32
	_ = v1324
	var v1329 int32
	_ = v1329
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1334 int32
	_ = v1334
	var v1335 int32
	_ = v1335
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1339 int32
	_ = v1339
	var v1342 int32
	_ = v1342
	var v1347 int32
	_ = v1347
	var v1356 int32
	_ = v1356
	var v1358 int32
	_ = v1358
	var v1362 int32
	_ = v1362
	var v1365 int32
	_ = v1365
	var v1370 int32
	_ = v1370
	var v1372 int32
	_ = v1372
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1404 int32
	_ = v1404
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1409 int32
	_ = v1409
	var v1417 int32
	_ = v1417
	var v1418 int32
	_ = v1418
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1432 int32
	_ = v1432
	var v1435 int32
	_ = v1435
	var v1436 int32
	_ = v1436
	var v1449 int32
	_ = v1449
	var v1479 int32
	_ = v1479
	var v1480 int32
	_ = v1480
	var v1482 int32
	_ = v1482
	var v1519 int32
	_ = v1519
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1536 int32
	_ = v1536
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1540 int32
	_ = v1540
	var v1541 int32
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1549 int32
	_ = v1549
	var v1551 int32
	_ = v1551
	var v1555 int32
	_ = v1555
	var v1556 int32
	_ = v1556
	var v1558 int32
	_ = v1558
	var v1561 int32
	_ = v1561
	var v1565 int32
	_ = v1565
	var v1575 int32
	_ = v1575
	var v1578 int32
	_ = v1578
	var v1583 int32
	_ = v1583
	var v1586 int32
	_ = v1586
	var v1587 int32
	_ = v1587
	var v1589 int32
	_ = v1589
	var v1592 int32
	_ = v1592
	var v1595 int32
	_ = v1595
	var v1596 int32
	_ = v1596
	var v1599 int32
	_ = v1599
	var v1600 int32
	_ = v1600
	var v1603 int32
	_ = v1603
	var v1605 int32
	_ = v1605
	var v1608 int32
	_ = v1608
	var v1610 int32
	_ = v1610
	var v1612 int32
	_ = v1612
	var v1617 int32
	_ = v1617
	var v1623 int32
	_ = v1623
	var v1625 int32
	_ = v1625
	var v1626 int32
	_ = v1626
	var v1628 int32
	_ = v1628
	var v1631 int32
	_ = v1631
	var v1633 int32
	_ = v1633
	var v1635 int32
	_ = v1635
	var v1641 int32
	_ = v1641
	var v1642 int32
	_ = v1642
	var v1655 int32
	_ = v1655
	var v1658 int32
	_ = v1658
	var v1679 int32
	_ = v1679
	var v1684 int32
	_ = v1684
	var v1700 int32
	_ = v1700
	var v1702 int32
	_ = v1702
	var v1725 int32
	_ = v1725
	var v1726 int32
	_ = v1726
	var v1733 int32
	_ = v1733
	var v1734 int32
	_ = v1734
	var v1736 int32
	_ = v1736
	var v1738 int32
	_ = v1738
	var v1747 int32
	_ = v1747
	var v1750 int32
	_ = v1750
	var v1760 int32
	_ = v1760
	var v1764 int32
	_ = v1764
	var v1785 int32
	_ = v1785
	var v1786 int32
	_ = v1786
	var v1787 int32
	_ = v1787
	var v1789 int64
	_ = v1789
	var v1794 int32
	_ = v1794
	var v1801 int32
	_ = v1801
	var v1810 int32
	_ = v1810
	var v1838 int32
	_ = v1838
	var __phi1838 int32
	_ = __phi1838
	var v1841 int32
	_ = v1841
	var __phi1841 int32
	_ = __phi1841
	var v1847 int32
	_ = v1847
	var __phi1847 int32
	_ = __phi1847
	var v1865 int32
	_ = v1865
	var v1866 int32
	_ = v1866
	var v1868 int32
	_ = v1868
	var v1870 int32
	_ = v1870
	var v1873 int64
	_ = v1873
	var v1876 int32
	_ = v1876
	var v1877 int32
	_ = v1877
	var v1880 int64
	_ = v1880
	var v1883 int32
	_ = v1883
	var v1884 int32
	_ = v1884
	var v1887 int64
	_ = v1887
	var v1890 int32
	_ = v1890
	var v1891 int32
	_ = v1891
	var v1896 int64
	_ = v1896
	var v1903 int32
	_ = v1903
	var v1937 int32
	_ = v1937
	var v1941 int64
	_ = v1941
	var v1945 int32
	_ = v1945
	var v1946 int32
	_ = v1946
	var v1950 int32
	_ = v1950
	var v1951 int32
	_ = v1951
	var v1953 int32
	_ = v1953
	var v1962 int32
	_ = v1962
	var v1986 int32
	_ = v1986
	var v1987 int32
	_ = v1987
	var v1988 int32
	_ = v1988
	var v1992 int32
	_ = v1992
	var v1993 int32
	_ = v1993
	var v1995 int32
	_ = v1995
	var v2029 int32
	_ = v2029
	var v2031 int32
	_ = v2031
	var v2033 int32
	_ = v2033
	var v2044 int32
	_ = v2044
	var v2045 int32
	_ = v2045
	var v2047 int32
	_ = v2047
	var v2049 int64
	_ = v2049
	var v2054 int64
	_ = v2054
	var v2057 int32
	_ = v2057
	var v2059 int32
	_ = v2059
	var v2060 int32
	_ = v2060
	var v2061 int32
	_ = v2061
	var v2062 int32
	_ = v2062
	var v2063 int32
	_ = v2063
	var v2065 int32
	_ = v2065
	var v2069 int32
	_ = v2069
	var v2070 int64
	_ = v2070
	var v2071 int32
	_ = v2071
	var v2084 int32
	_ = v2084
	var v2086 int32
	_ = v2086
	var v2087 int32
	_ = v2087
	var v2088 int32
	_ = v2088
	var v2091 int32
	_ = v2091
	var v2092 int32
	_ = v2092
	var v2093 int32
	_ = v2093
	var v2095 int32
	_ = v2095
	var v2101 int32
	_ = v2101
	var v2102 int32
	_ = v2102
	var v2111 int32
	_ = v2111
	var v2112 int32
	_ = v2112
	var v2114 int32
	_ = v2114
	var v2122 int32
	_ = v2122
	var v2126 int32
	_ = v2126
	var v2130 int32
	_ = v2130
	var v2132 int32
	_ = v2132
	var v2134 int32
	_ = v2134
	var v2137 int32
	_ = v2137
	var v2138 int32
	_ = v2138
	var v2141 int32
	_ = v2141
	var v2151 int32
	_ = v2151
	var v2152 int32
	_ = v2152
	var v2154 int32
	_ = v2154
	var v2155 int32
	_ = v2155
	var v2161 int32
	_ = v2161
	var v2162 int32
	_ = v2162
	var v2163 int32
	_ = v2163
	var v2174 int32
	_ = v2174
	var v2184 int32
	_ = v2184
	var v2186 int32
	_ = v2186
	var v2188 int32
	_ = v2188
	var v2199 int32
	_ = v2199
	var v2200 int32
	_ = v2200
	var v2207 int32
	_ = v2207
	var v2217 int32
	_ = v2217
	var v2218 int32
	_ = v2218
	var v2229 int32
	_ = v2229
	var v2233 int32
	_ = v2233
	var v2239 int32
	_ = v2239
	var v2247 int64
	_ = v2247
	var v2251 int32
	_ = v2251
	var v2252 int32
	_ = v2252
	var v2253 int32
	_ = v2253
	var v2259 int32
	_ = v2259
	var v2267 int32
	_ = v2267
	var v2272 int32
	_ = v2272
	var v2279 int64
	_ = v2279
	var v2285 int32
	_ = v2285
	var v2290 int32
	_ = v2290
	var v2298 int32
	_ = v2298
	var v2303 int32
	_ = v2303
	var v2315 int32
	_ = v2315
	var v2316 int32
	_ = v2316
	var v2318 int32
	_ = v2318
	var v2321 int32
	_ = v2321
	var v2327 int32
	_ = v2327
	var v2337 int32
	_ = v2337
	var v2339 int32
	_ = v2339
	var v2340 int32
	_ = v2340
	var v2343 int32
	_ = v2343
	var v2347 int32
	_ = v2347
	var v2350 int32
	_ = v2350
	var v2351 int32
	_ = v2351
	var v2354 int32
	_ = v2354
	var v2355 int32
	_ = v2355
	var v2356 int32
	_ = v2356
	var v2357 int32
	_ = v2357
	var v2359 int32
	_ = v2359
	var v2364 int32
	_ = v2364
	var v2373 int32
	_ = v2373
	var v2374 int32
	_ = v2374
	var v2402 int32
	_ = v2402
	var v2403 int32
	_ = v2403
	var v2404 int32
	_ = v2404
	var v2412 int32
	_ = v2412
	var v2413 int32
	_ = v2413
	var v2415 int32
	_ = v2415
	var v2417 int32
	_ = v2417
	var v2419 int32
	_ = v2419
	var v2423 int32
	_ = v2423
	var v2424 int32
	_ = v2424
	var v2425 int32
	_ = v2425
	var v2427 int64
	_ = v2427
	var v2431 int32
	_ = v2431
	var v2433 int32
	_ = v2433
	var v2434 int32
	_ = v2434
	var v2437 int32
	_ = v2437
	var v2441 int32
	_ = v2441
	var v2442 int32
	_ = v2442
	var v2447 int32
	_ = v2447
	var v2448 int64
	_ = v2448
	var v2458 int32
	_ = v2458
	var v2462 int32
	_ = v2462
	var v2483 int32
	_ = v2483
	var v2486 int32
	_ = v2486
	var v2487 int32
	_ = v2487
	var v2490 int32
	_ = v2490
	var v2491 int32
	_ = v2491
	var v2492 int32
	_ = v2492
	var v2495 int32
	_ = v2495
	var v2498 int32
	_ = v2498
	var v2501 int32
	_ = v2501
	var v2503 int32
	_ = v2503
	var v2504 int32
	_ = v2504
	var v2540 int32
	_ = v2540
	var v2545 int32
	_ = v2545
	var v2547 int32
	_ = v2547
	var v2548 int32
	_ = v2548
	var v2556 int32
	_ = v2556
	var v2557 int32
	_ = v2557
	var v2558 int32
	_ = v2558
	var v2561 int32
	_ = v2561
	var v2562 int32
	_ = v2562
	var v2563 int32
	_ = v2563
	var v2572 int32
	_ = v2572
	var v2583 int32
	_ = v2583
	var v2584, v2584__h uint64
	_, _ = v2584, v2584__h
	var v2588 int64
	_ = v2588
	var v2593, v2593__h uint64
	_, _ = v2593, v2593__h
	var v2597 int32
	_ = v2597
	var v2599 int32
	_ = v2599
	var v2601 int32
	_ = v2601
	var v2603 int32
	_ = v2603
	var v2604 int32
	_ = v2604
	var v2607 int32
	_ = v2607
	var v2613 int32
	_ = v2613
	var v2614 int32
	_ = v2614
	var v2618 int32
	_ = v2618
	var v2619 int32
	_ = v2619
	var v2621 int32
	_ = v2621
	var v2624 int32
	_ = v2624
	var v2631 int32
	_ = v2631
	var v2633 int32
	_ = v2633
	var v2636 int32
	_ = v2636
	var v2638 int32
	_ = v2638
	var v2642 int32
	_ = v2642
	var v2643 int32
	_ = v2643
	var v2645 int32
	_ = v2645
	var v2648 int32
	_ = v2648
	var v2652 int32
	_ = v2652
	var v2666 int32
	_ = v2666
	var v2667 int32
	_ = v2667
	var v2668 int32
	_ = v2668
	var v2671 int32
	_ = v2671
	var v2674 int32
	_ = v2674
	var v2676 int32
	_ = v2676
	var v2677 int32
	_ = v2677
	var v2678 int32
	_ = v2678
	var v2682 int32
	_ = v2682
	var v2683 int32
	_ = v2683
	var v2685 int32
	_ = v2685
	var v2687 int32
	_ = v2687
	var v2689 int32
	_ = v2689
	var v2692 int32
	_ = v2692
	var v2693 int32
	_ = v2693
	var v2698 int32
	_ = v2698
	var v2699 int32
	_ = v2699
	var v2701 int32
	_ = v2701
	var v2703 int32
	_ = v2703
	var v2708 int32
	_ = v2708
	var v2709 int32
	_ = v2709
	var v2710 int32
	_ = v2710
	var v2735 int32
	_ = v2735
	var v2738 int32
	_ = v2738
	var v2739 int32
	_ = v2739
	var v2740 int32
	_ = v2740
	var v2748 int32
	_ = v2748
	var v2749 int32
	_ = v2749
	var v2753 int32
	_ = v2753
	var v2754 int32
	_ = v2754
	var v2757 int32
	_ = v2757
	var v2758 int32
	_ = v2758
	var v2765 int32
	_ = v2765
	var v2768 int32
	_ = v2768
	var v2769 int32
	_ = v2769
	var v2782 int32
	_ = v2782
	var v2812 int32
	_ = v2812
	var v2813 int32
	_ = v2813
	var v2815 int32
	_ = v2815
	var v2854 int32
	_ = v2854
	var v2855 int32
	_ = v2855
	var v2856 int32
	_ = v2856
	var v2860 int32
	_ = v2860
	var v2861 int32
	_ = v2861
	var v2862 int32
	_ = v2862
	var v2864 int32
	_ = v2864
	var v2869 int32
	_ = v2869
	var v2871 int32
	_ = v2871
	var v2875 int32
	_ = v2875
	var v2876 int32
	_ = v2876
	var v2878 int32
	_ = v2878
	var v2881 int32
	_ = v2881
	var v2885 int32
	_ = v2885
	var v2895 int32
	_ = v2895
	var v2896 int32
	_ = v2896
	var v2898 int32
	_ = v2898
	var v2902 int32
	_ = v2902
	var v2903 int32
	_ = v2903
	var v2904 int32
	_ = v2904
	var v2905 int32
	_ = v2905
	var v2907 int32
	_ = v2907
	var v2908 int32
	_ = v2908
	var v2910 int32
	_ = v2910
	var v2911 int32
	_ = v2911
	var v2912 int32
	_ = v2912
	var v2914 int32
	_ = v2914
	var v2919 int32
	_ = v2919
	var v2921 int32
	_ = v2921
	var v2925 int32
	_ = v2925
	var v2926 int32
	_ = v2926
	var v2928 int32
	_ = v2928
	var v2931 int32
	_ = v2931
	var v2935 int32
	_ = v2935
	var v2945 int32
	_ = v2945
	var v2947 int32
	_ = v2947
	var v2949 int32
	_ = v2949
	var v2950 int32
	_ = v2950
	var v2951 int32
	_ = v2951
	var v2955 int32
	_ = v2955
	var v2956 int32
	_ = v2956
	var v2958 int32
	_ = v2958
	var v2967 int32
	_ = v2967
	var v2991 int32
	_ = v2991
	var v2992 int32
	_ = v2992
	var v2993 int32
	_ = v2993
	var v2997 int32
	_ = v2997
	var v2998 int32
	_ = v2998
	var v3000 int32
	_ = v3000
	var v3035 int32
	_ = v3035
	var v3036 int32
	_ = v3036
	var v3043 int32
	_ = v3043
	var v3044 int32
	_ = v3044
	var v3079 int32
	_ = v3079
	var v3086 int32
	_ = v3086
	var v3088 int32
	_ = v3088
	var v3090 int32
	_ = v3090
	var v3092 int32
	_ = v3092
	var v3095 int32
	_ = v3095
	var v3097 int32
	_ = v3097
	var v3099 int32
	_ = v3099
	var v3105 int32
	_ = v3105
	var v3107 int32
	_ = v3107
	var v3109 int32
	_ = v3109
	var v3110 int32
	_ = v3110
	var v3111 int32
	_ = v3111
	var v3113 int32
	_ = v3113
	var v3117 int32
	_ = v3117
	var v3118 int32
	_ = v3118
	var v3121 int32
	_ = v3121
	var v3125, v3125__h uint64
	_, _ = v3125, v3125__h
	var v3129 int64
	_ = v3129
	var v3134, v3134__h uint64
	_, _ = v3134, v3134__h
	var v3138 int32
	_ = v3138
	var v3140 int32
	_ = v3140
	var v3146 int32
	_ = v3146
	var v3147 int32
	_ = v3147
	var v3149 int32
	_ = v3149
	var v3156 int32
	_ = v3156
	var v3157 int32
	_ = v3157
	var v3159 int32
	_ = v3159
	var v3160 int32
	_ = v3160
	var v3162 int32
	_ = v3162
	var v3165 int32
	_ = v3165
	var v3166 int32
	_ = v3166
	var v3168 int32
	_ = v3168
	var v3169 int32
	_ = v3169
	var v3170 int32
	_ = v3170
	var v3173 int32
	_ = v3173
	var v3177 int32
	_ = v3177
	var v3180 int32
	_ = v3180
	var v3191 int32
	_ = v3191
	var v3194 int32
	_ = v3194
	var v3195 int32
	_ = v3195
	var v3197 int32
	_ = v3197
	var v3198 int32
	_ = v3198
	var v3199 int32
	_ = v3199
	var v3200 int32
	_ = v3200
	var v3201 int32
	_ = v3201
	var v3216 int32
	_ = v3216
	var v3217 int32
	_ = v3217
	var v3242 int32
	_ = v3242
	var v3243 int32
	_ = v3243
	var v3251 int32
	_ = v3251
	var v3252 int32
	_ = v3252
	var v3254 int32
	_ = v3254
	var v3257 int32
	_ = v3257
	var v3260 int32
	_ = v3260
	var v3262 int32
	_ = v3262
	var v3267 int32
	_ = v3267
	var v3269 int32
	_ = v3269
	var v3273 int32
	_ = v3273
	var v3274 int32
	_ = v3274
	var v3276 int32
	_ = v3276
	var v3279 int32
	_ = v3279
	var v3283 int32
	_ = v3283
	var v3296 int32
	_ = v3296
	var v3297 int32
	_ = v3297
	var v3298 int32
	_ = v3298
	var v3301 int32
	_ = v3301
	var v3304 int32
	_ = v3304
	var v3306 int32
	_ = v3306
	var v3308 int32
	_ = v3308
	var v3310 int32
	_ = v3310
	var v3311 int32
	_ = v3311
	var v3313 int32
	_ = v3313
	var v3319 int32
	_ = v3319
	var v3321 int32
	_ = v3321
	var v3323 int32
	_ = v3323
	var v3326 int32
	_ = v3326
	var v3327 int32
	_ = v3327
	var v3334 int32
	_ = v3334
	var v3336 int32
	_ = v3336
	var v3338 int32
	_ = v3338
	var v3340 int32
	_ = v3340
	var v3346 int32
	_ = v3346
	var v3348 int32
	_ = v3348
	var v3350 int32
	_ = v3350
	var v3353 int32
	_ = v3353
	var v3354 int32
	_ = v3354
	var v3363 int32
	_ = v3363
	var v3364 int32
	_ = v3364
	var v3366 int32
	_ = v3366
	var v3372 int32
	_ = v3372
	var v3378 int32
	_ = v3378
	var v3379 int32
	_ = v3379
	var v3382 int32
	_ = v3382
	var v3385 int32
	_ = v3385
	var v3386 int32
	_ = v3386
	var v3387 int32
	_ = v3387
	var v3395 int32
	_ = v3395
	var v3396 int32
	_ = v3396
	var v3397 int32
	_ = v3397
	var v3399 int32
	_ = v3399
	var v3403 int32
	_ = v3403
	var v3405 int64
	_ = v3405
	var v3409 int32
	_ = v3409
	var v3410 int32
	_ = v3410
	var v3412 int32
	_ = v3412
	var v3415 int32
	_ = v3415
	var v3416 int32
	_ = v3416
	var v3421 int32
	_ = v3421
	var v3423 int32
	_ = v3423
	var v3437 int32
	_ = v3437
	var v3461 int32
	_ = v3461
	var v3462 int32
	_ = v3462
	var v3464 int32
	_ = v3464
	var v3506 int32
	_ = v3506
	var v3507 int32
	_ = v3507
	var v3510 int32
	_ = v3510
	var v3515 int32
	_ = v3515
	var v3517 int32
	_ = v3517
	var v3521 int32
	_ = v3521
	var v3524 int32
	_ = v3524
	var v3526 int32
	_ = v3526
	var v3530 int32
	_ = v3530
	var v3534 int32
	_ = v3534
	var v3541 int32
	_ = v3541
	var v3542 int32
	_ = v3542
	var v3543 int32
	_ = v3543
	var v3552 int32
	_ = v3552
	var v3569 int32
	_ = v3569
	var v3571 int32
	_ = v3571
	var v3576 int32
	_ = v3576
	var v3579 int32
	_ = v3579
	var v3580 int32
	_ = v3580
	var v3581 int32
	_ = v3581
	var v3585 int32
	_ = v3585
	var v3586 int32
	_ = v3586
	var v3587 int32
	_ = v3587
	var v3589 int32
	_ = v3589
	var v3594 int32
	_ = v3594
	var v3596 int32
	_ = v3596
	var v3600 int32
	_ = v3600
	var v3601 int32
	_ = v3601
	var v3603 int32
	_ = v3603
	var v3606 int32
	_ = v3606
	var v3610 int32
	_ = v3610
	var v3620 int32
	_ = v3620
	var v3621 int32
	_ = v3621
	var v3623 int32
	_ = v3623
	var v3627 int32
	_ = v3627
	var v3628 int32
	_ = v3628
	var v3629 int32
	_ = v3629
	var v3630 int32
	_ = v3630
	var v3631 int32
	_ = v3631
	var v3647 int64
	_ = v3647
	var v3650 int32
	_ = v3650
	var v3651 int32
	_ = v3651
	var v3655 int32
	_ = v3655
	var v3656 int32
	_ = v3656
	var v3658 int32
	_ = v3658
	var v3661 int32
	_ = v3661
	var v3662 int32
	_ = v3662
	var v3663 int32
	_ = v3663
	var v3664 int32
	_ = v3664
	var v3668 int32
	_ = v3668
	var v3669 int32
	_ = v3669
	var v3671 int32
	_ = v3671
	var v3675 int64
	_ = v3675
	var v3678 int32
	_ = v3678
	var v3680 int64
	_ = v3680
	var v3682 int32
	_ = v3682
	var v3685 int32
	_ = v3685
	var v3686 int32
	_ = v3686
	var v3690 int32
	_ = v3690
	var v3693 int32
	_ = v3693
	var v3695 int64
	_ = v3695
	var v3696 int32
	_ = v3696
	var v3697 int32
	_ = v3697
	var v3700 int32
	_ = v3700
	var v3702 int32
	_ = v3702
	var v3708 int32
	_ = v3708
	var v3710 int32
	_ = v3710
	var v3714 int32
	_ = v3714
	var v3716 int32
	_ = v3716
	var v3717 int32
	_ = v3717
	var v3719 int64
	_ = v3719
	var v3720 int32
	_ = v3720
	var v3723 int32
	_ = v3723
	var v3724 int32
	_ = v3724
	var v3727 int32
	_ = v3727
	var v3729 int32
	_ = v3729
	var v3733 int32
	_ = v3733
	var v3736 int32
	_ = v3736
	var v3737 int64
	_ = v3737
	var v3738 int32
	_ = v3738
	var v3742 int64
	_ = v3742
	var v3745 int64
	_ = v3745
	var v3754 int32
	_ = v3754
	var v3755 int64
	_ = v3755
	var v3757 int32
	_ = v3757
	var v3769 int32
	_ = v3769
	var v3771 int32
	_ = v3771
	var v3774 int32
	_ = v3774
	var v3779 int64
	_ = v3779
	var v3795 int32
	_ = v3795
	var v3796 int32
	_ = v3796
	var v3797 int64
	_ = v3797
	var v3800 int32
	_ = v3800
	var v3802 int32
	_ = v3802
	var v3807 int32
	_ = v3807
	var v3809 int64
	_ = v3809
	var v3810 int64
	_ = v3810
	var v3812 int64
	_ = v3812
	var v3813 int64
	_ = v3813
	var v3815 int32
	_ = v3815
	var v3816 int32
	_ = v3816
	var v3817 int32
	_ = v3817
	var v3819 int64
	_ = v3819
	var v3824 int32
	_ = v3824
	var v3832 int64
	_ = v3832
	var v3837 int64
	_ = v3837
	var v3842 int64
	_ = v3842
	var v3844 int32
	_ = v3844
	var v3846 int32
	_ = v3846
	var v3854 int32
	_ = v3854
	var v3862 int64
	_ = v3862
	var v3885 int32
	_ = v3885
	var v3887 int32
	_ = v3887
	var v3890 int32
	_ = v3890
	var v3895 int64
	_ = v3895
	var v3911 int32
	_ = v3911
	var v3912 int32
	_ = v3912
	var v3913 int64
	_ = v3913
	var v3916 int32
	_ = v3916
	var v3918 int32
	_ = v3918
	var v3926 int64
	_ = v3926
	var v3929 int64
	_ = v3929
	var v3931 int32
	_ = v3931
	var v3936 int32
	_ = v3936
	var v3940 int64
	_ = v3940
	var v3942 int32
	_ = v3942
	var v3950 int32
	_ = v3950
	var v3958 int64
	_ = v3958
	var v3974 int32
	_ = v3974
	var v3976 int32
	_ = v3976
	var v3993 int64
	_ = v3993
	var v3994 int32
	_ = v3994
	var v4015 int32
	_ = v4015
	var v4017 int32
	_ = v4017
	var v4019 int32
	_ = v4019
	var v4025 int32
	_ = v4025
	var v4031 int32
	_ = v4031
	var v4032 int32
	_ = v4032
	var v4035 int32
	_ = v4035
	var v4038 int32
	_ = v4038
	var v4039 int32
	_ = v4039
	var v4040 int32
	_ = v4040
	var v4048 int32
	_ = v4048
	var v4049 int32
	_ = v4049
	var v4050 int32
	_ = v4050
	var v4052 int32
	_ = v4052
	var v4056 int32
	_ = v4056
	var v4058 int64
	_ = v4058
	var v4062 int32
	_ = v4062
	var v4063 int32
	_ = v4063
	var v4065 int32
	_ = v4065
	var v4068 int32
	_ = v4068
	var v4069 int32
	_ = v4069
	var v4073 int32
	_ = v4073
	var v4075 int32
	_ = v4075
	var v4078 int32
	_ = v4078
	var v4082 int32
	_ = v4082
	var v4084 int32
	_ = v4084
	var v4085 int32
	_ = v4085
	var v4086 int32
	_ = v4086
	var v4088 int32
	_ = v4088
	var v4093 int32
	_ = v4093
	var v4095 int32
	_ = v4095
	var v4099 int32
	_ = v4099
	var v4100 int32
	_ = v4100
	var v4102 int32
	_ = v4102
	var v4105 int32
	_ = v4105
	var v4109 int32
	_ = v4109
	var v4119 int32
	_ = v4119
	var v4120 int32
	_ = v4120
	var v4122 int32
	_ = v4122
	var v4124 int32
	_ = v4124
	var v4125 int32
	_ = v4125
	var v4126 int64
	_ = v4126
	var v4131 int32
	_ = v4131
	var v4132 int32
	_ = v4132
	var v4135 int32
	_ = v4135
	var v4137 int32
	_ = v4137
	var v4139 int32
	_ = v4139
	var v4145 int32
	_ = v4145
	var v4146 int32
	_ = v4146
	var v4176 int32
	_ = v4176
	var v4181 int32
	_ = v4181
	var v4183 int32
	_ = v4183
	var v4184 int32
	_ = v4184
	var v4185 int32
	_ = v4185
	var v4187 int32
	_ = v4187
	var v4191 int32
	_ = v4191
	var v4194 int32
	_ = v4194
	var v4196 int32
	_ = v4196
	var v4199 int32
	_ = v4199
	var v4200 int32
	_ = v4200
	var v4201 int32
	_ = v4201
	var v4203 int32
	_ = v4203
	var v4208 int32
	_ = v4208
	var v4212 int32
	_ = v4212
	var v4242 int32
	_ = v4242
	var v4245 int32
	_ = v4245
	var v4248 int32
	_ = v4248
	var v4308 int32
	_ = v4308
	var v4311 int32
	_ = v4311
	var v4313 int32
	_ = v4313
	var v4314 int32
	_ = v4314
	var v4317 int32
	_ = v4317
	var v4323 int32
	_ = v4323
	var v4324 int32
	_ = v4324
	var v4328 int32
	_ = v4328
	var v4329 int32
	_ = v4329
	var v4331 int32
	_ = v4331
	var v4335 int32
	_ = v4335
	var v4339 int32
	_ = v4339
	var v4340 int32
	_ = v4340
	var v4341 int32
	_ = v4341
	var v4345 int32
	_ = v4345
	var v4346 int32
	_ = v4346
	var v4348 int32
	_ = v4348
	var v4357 int32
	_ = v4357
	var v4362 int32
	_ = v4362
	var v4366 int32
	_ = v4366
	var v4369 int32
	_ = v4369
	var v4372 int32
	_ = v4372
	var v4375 int32
	_ = v4375
	var v4376 int32
	_ = v4376
	var v4377 int32
	_ = v4377
	var v4384 int32
	_ = v4384
	var v4385 int32
	_ = v4385
	var v4388 int32
	_ = v4388
	var v4390 int32
	_ = v4390
	var v4391 int32
	_ = v4391
	var v4392 int32
	_ = v4392
	var v4394 int32
	_ = v4394
	var v4400 int32
	_ = v4400
	var v4401 int32
	_ = v4401
	var v4407 int32
	_ = v4407
	var v4408 int32
	_ = v4408
	var v4416 int32
	_ = v4416
	var v4418 int32
	_ = v4418
	var v4421 int32
	_ = v4421
	var v4423 int32
	_ = v4423
	var v4426 int32
	_ = v4426
	var v4428 int32
	_ = v4428
	var v4432 int32
	_ = v4432
	var v4433 int32
	_ = v4433
	var v4435 int32
	_ = v4435
	var v4438 int32
	_ = v4438
	var v4442 int32
	_ = v4442
	var v4453 int32
	_ = v4453
	var v4454 int32
	_ = v4454
	var v4457 int32
	_ = v4457
	var v4460 int32
	_ = v4460
	var v4463 int32
	_ = v4463
	var v4465 int32
	_ = v4465
	var v4476 int32
	_ = v4476
	var v4478 int32
	_ = v4478
	var v4502 int32
	_ = v4502
	var v4507 int32
	_ = v4507
	var v4509 int32
	_ = v4509
	var v4510 int32
	_ = v4510
	var v4511 int32
	_ = v4511
	var v4513 int32
	_ = v4513
	var v4517 int32
	_ = v4517
	var v4520 int32
	_ = v4520
	var v4522 int32
	_ = v4522
	var v4525 int32
	_ = v4525
	var v4526 int32
	_ = v4526
	var v4527 int32
	_ = v4527
	var v4529 int32
	_ = v4529
	var v4534 int32
	_ = v4534
	var v4538 int32
	_ = v4538
	var v4572 int32
	_ = v4572
	var v4578 int32
	_ = v4578
	var v4579 int32
	_ = v4579
	var v4583 int32
	_ = v4583
	var v4584 int32
	_ = v4584
	var v4586 int32
	_ = v4586
	var v4590 int32
	_ = v4590
	var v4594 int32
	_ = v4594
	var v4595 int32
	_ = v4595
	var v4596 int32
	_ = v4596
	var v4600 int32
	_ = v4600
	var v4601 int32
	_ = v4601
	var v4603 int32
	_ = v4603
	var v4612 int32
	_ = v4612
	var v4617 int32
	_ = v4617
	var v4621 int32
	_ = v4621
	var v4624 int32
	_ = v4624
	var v4627 int32
	_ = v4627
	var v4630 int32
	_ = v4630
	var v4631 int32
	_ = v4631
	var v4632 int32
	_ = v4632
	var v4639 int32
	_ = v4639
	var v4640 int32
	_ = v4640
	var v4643 int32
	_ = v4643
	var v4645 int32
	_ = v4645
	var v4646 int32
	_ = v4646
	var v4647 int32
	_ = v4647
	var v4649 int32
	_ = v4649
	var v4655 int32
	_ = v4655
	var v4656 int32
	_ = v4656
	var v4662 int32
	_ = v4662
	var v4663 int32
	_ = v4663
	var v4671 int32
	_ = v4671
	var v4684 int32
	_ = v4684
	var v4706 int32
	_ = v4706
	var v4718 int32
	_ = v4718
	v2 = l1
	v32 = m.G0
	v34 = v32 - int32(192)
	m.G0 = v34
	v36 = int32(1)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999328, 0, 4)))
	if v38 != v36 {
		v4718 = v36
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v34 + int32(192)
	return v4718
L2:
	;
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 2))))
	if v2 == int32(35) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v352 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 8)))
	if int64(0) <= v352 {
		goto L31
	} else {
		goto L32
	}
L4:
	;
	if l3 == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1220, 2))))
	if v47 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v319 = v47
	goto L8
L7:
	;
	v48 = m.G0
	v50 = v48 + int32(-64)
	m.G0 = v50
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v54 = v52 + int32(1672)
	v55 = F___pthread_mutex_lock(m, v54)
	mBase = m.M
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1220, 2))))
	if v56 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 2))) = uint16(v319)
	goto L3
L9:
	;
	m.G0 = v50 - int32(-64)
	if v266 != 0 {
		v4718 = v36
		goto L1
	} else {
		goto L30
	}
L10:
	;
	v252 = F___pthread_mutex_unlock(m, v54)
	mBase = m.M
	v266 = v194
	goto L9
L11:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1396, 4)))
	v61 = base.I32_rem_s(v59, int32(65535))
	v74 = v61 + int32(1)
	goto L14
L12:
	;
	goto L13
L13:
	;
	v250 = F___pthread_mutex_unlock(m, v54)
	mBase = m.M
	v266 = int32(0)
	goto L9
L14:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v74) {
		v183 = int32(0)
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 36, 4))) = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 14, 2))) = uint16(v183)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 4))) = v192
	v194 = int32(1)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 44, 4))) = v195 + v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4))) = v48 + int32(-50)
	v210 = int32(0)
	v212 = F_translog_write_record(m, v48+int32(-8), int32(35), l2, l3, v195+int32(3), int32(4), v48+int32(-48), v210, v210)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L27
	} else {
		goto L28
	}
L16:
	;
	if v183&int32(65535) == int32(0) {
		v74 = int32(1)
		goto L14
	} else {
		goto L26
	}
L17:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393416, 0, 4)))
	v112 = v74
	v114 = v101
	v115 = v74 << (uint(int32(2)) % 32)
	goto L19
L18:
	;
	v183 = v112
	goto L16
L19:
	;
	v133 = v114 + v115
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	if v134 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v183 = int32(0)
	goto L16
L21:
	;
	v137 = int32(0)
	v139 = base.AtomicRmwCmpxchg32(m, v133, v137, v137, v52)
	if v139 == v137 {
		goto L18
	} else {
		goto L24
	}
L22:
	;
	v144 = v114
	goto L23
L23:
	;
	v148 = v112 + int32(1)
	if v148 != int32(65536) {
		v112 = v148
		v114 = v144
		v115 = v115 + int32(4)
		goto L19
	} else {
		goto L25
	}
L24:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393416, 0, 4)))
	v144 = v143
	goto L23
L25:
	;
	goto L20
L26:
	;
	goto L15
L27:
	;
	return int32(0)
L28:
	;
	if v212 != 0 {
		goto L10
	} else {
		goto L29
	}
L29:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1220, 2))) = uint16(v183)
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 368, 8))) = v217
	goto L13
L30:
	;
	v287 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1220, 2))))
	v319 = v287
	goto L8
L31:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 8))) = v352 | int64(-9223372036854775807-1)
	v358 = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 4))) = v358
	v360 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = uint32(v360)
	v363 = int64(base.Ui64(v360) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 2))) = uint16(v363)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 4))) = v34 + int32(12)
	v371 = int32(0)
	v378 = F_translog_write_record(m, v34+int32(80), int32(36), l2, v371, v358, int32(3), v34+int32(128), v371, v371)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L27
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4))) = l6
	if l5 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	if v378 != 0 {
		v4718 = v36
		goto L1
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v392 = int32(1)
	v394 = l6 + int32(20)
	goto L39
L37:
	;
	v428 = l5
	goto L38
L38:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4))) = v428
	if l4 != 0 {
		v620 = l4
		goto L42
	} else {
		goto L43
	}
L39:
	;
	v419 = v392 + int32(1)
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4)))
	if v420 != 0 {
		v392 = v419
		v394 = v394 + int32(8)
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v428 = v419
	goto L38
L41:
	;
	goto L40
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = v620
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = v620
	v650 = v2 * int32(40)
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 18999352, 4)))
	if v651 != 0 {
		goto L60
	} else {
		goto L61
	}
L43:
	;
	v459 = int32(0)
	if base.Ui32(v428) < base.Ui32(int32(3)) {
		v620 = v459
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v463 = l6 + int32(16)
	v466 = l6 + v428<<(uint(int32(3))%32)
	v468 = l6 + int32(24)
	if base.Ui32(v468) < base.Ui32(v466) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v470 = v466
	goto L47
L46:
	;
	v470 = v468
	goto L47
L47:
	;
	v473 = v470 - l6 - int32(17)
	if base.Ui32(int32(32)) <= base.Ui32(v473) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v476 = int32(3)
	v477 = int32(base.Ui32(v473) >> (uint(v476) % 32))
	v481 = v477 + int32(1)
	v483 = v481 & v476
	if v483 != 0 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v551 = v459
	v554 = v463
	goto L50
L50:
	;
	v582 = v551
	v585 = v554
	goto L57
L51:
	;
	v485 = v483
	goto L53
L52:
	;
	v485 = int32(4)
	goto L53
L53:
	;
	v497 = v477 ^ int32(-1) + v485
	v498 = l6 + int32(20)
	v517, v517__h = 0x0, 0x0
	goto L54
L54:
	;
	v534, v534__h = base.Simd_p_fx95(m, v498, v517, v517__h)
	v538 = v497 + int32(4)
	if v538 != 0 {
		v497 = v538
		v498 = v498 + int32(32)
		v517, v517__h = v534, v534__h
		goto L54
	} else {
		goto L56
	}
L55:
	;
	v541, v541__h = base.Simd_p_fx96(m, v534, v534__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v541, v541__h)
	v551 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	v554 = v463 + (v481-v485)<<(uint(int32(3))%32)
	goto L50
L56:
	;
	goto L55
L57:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585+int32(4))), 0, 4)))
	v612 = v611 + v582
	v614 = v585 + int32(8)
	if base.Ui32(v614) < base.Ui32(v466) {
		v582 = v612
		v585 = v614
		goto L57
	} else {
		goto L59
	}
L58:
	;
	v620 = v612
	goto L42
L59:
	;
	goto L58
L60:
	;
	v652 = m.T0[v651].(func(*base.Module, int32, int32, int32, int32) int32)(m, v2, l2, l3, l8)
	mBase = m.M
	v653 = m.ExcPending
	if v653 != 0 {
		goto L27
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v655 = v650 + int32(18999344)
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 4)))
	switch v656 - int32(1) {
	case 0:
		goto L71
	case 1, 2:
		goto L70
	default:
		v4718 = v36
		goto L1
	}
L63:
	;
	if v652 != 0 {
		v4718 = v36
		goto L1
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	v4706 = F___pthread_mutex_unlock(m, v1072+int32(1048704))
	mBase = m.M
	v4718 = v4684
	goto L1
L66:
	;
	v4572 = v34 + int32(128)
	v4578 = int32(27392998)
	v4579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v4583 = v4579*int32(1048800) + int32(20051232)
	v4584 = F___pthread_mutex_lock(m, v4583)
	mBase = m.M
	v4586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	if v4586 != v4579 {
		goto L769
	} else {
		goto L770
	}
L67:
	;
	v2540 = int32(base.Ui32(v1603-v1605) >> (uint(int32(3)) % 32))
	v2545 = F___pthread_mutex_unlock(m, int32(27393244))
	mBase = m.M
	v2547 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001938, 0, 2))))
	v2548 = int32(0)
	v2556 = v1214
	v2557 = int32(1)
	v2558 = v2547
	v2561 = int32(8192) - v1610
	v2562 = v2548
	v2563 = v1234 - v1623
	v2572 = v2548
	goto L385
L68:
	;
	v2503 = v1655 + int32(4)
	v2504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2503)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2503)), 0, 4))) = v2504 + int32(1)
	goto L67
L69:
	;
	v2498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v2501 = F___pthread_mutex_unlock(m, v2498+int32(1048704))
	mBase = m.M
	if v1072 != 0 {
		v4684 = v36
		goto L65
	} else {
		goto L381
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
	v1945 = int32(27392998)
	v1946 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v1950 = v1946*int32(1048800) + int32(20051232)
	v1951 = F___pthread_mutex_lock(m, v1950)
	mBase = m.M
	v1953 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	if v1953 != v1946 {
		goto L297
	} else {
		goto L298
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 4))) = int32(0)
	if base.Ui32(v620) < base.Ui32(int32(250)) {
		v672 = int32(6)
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v673 = int32(27392998)
	v674 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v678 = v674*int32(1048800) + int32(20051232)
	v679 = F___pthread_mutex_lock(m, v678)
	mBase = m.M
	v681 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	if v681 != v674 {
		goto L78
	} else {
		goto L79
	}
L73:
	;
	if base.Ui32(v620) < base.Ui32(int32(65535)) {
		v672 = int32(8)
		goto L72
	} else {
		goto L74
	}
L74:
	;
	if base.Ui32(v620) < base.Ui32(int32(16777215)) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v671 = int32(9)
	goto L77
L76:
	;
	v671 = int32(10)
	goto L77
L77:
	;
	v672 = v671
	goto L72
L78:
	;
	v690 = v678
	goto L81
L79:
	;
	goto L80
L80:
	;
	v758 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))))
	v759 = int32(8192) - v758
	v760 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 6, 2))))
	if base.Ui32(v759) < base.Ui32(v672+v760) {
		goto L84
	} else {
		goto L85
	}
L81:
	;
	v714 = F___pthread_mutex_unlock(m, v690)
	mBase = m.M
	v715 = int32(27392998)
	v716 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v720 = v716*int32(1048800) + int32(20051232)
	v721 = F___pthread_mutex_lock(m, v720)
	mBase = m.M
	v723 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	if v716 != v723 {
		v690 = v720
		goto L81
	} else {
		goto L83
	}
L82:
	;
	goto L80
L83:
	;
	goto L82
L84:
	;
	v767 = F_translog_page_next(m, int32(27392960), int32(27392968), v34-int32(-64))
	mBase = m.M
	v768 = m.ExcPending
	if v768 != 0 {
		goto L27
	} else {
		goto L87
	}
L85:
	;
	v773 = v759
	goto L86
L86:
	;
	v774 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 20, 2))))
	if v774 <= int32(0) {
		v1068 = v620
		v1069 = v672
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v770 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001938, 0, 2))))
	v773 = v770 + int32(1)
	goto L86
L88:
	;
	v1070 = v1068 + v1069
	if base.Ui32(v1070) <= base.Ui32(v773) {
		goto L140
	} else {
		goto L141
	}
L89:
	;
	v778 = v34 + int32(12)
	v780 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	v793 = m.G0
	v795 = v793 - int32(16)
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 16, 4)))
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 8, 4)))
	v800 = v796 + v797<<(uint(int32(3))%32)
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 0, 4)))
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 4, 4)))
	v804 = v774 * int32(7)
	if base.Ui32(v802) < base.Ui32(v804) {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
	if base.Ui32(v1056) < base.Ui32(int32(250)) {
		goto L131
	} else {
		goto L132
	}
L91:
	;
	v916 = v34 + int32(50)
	if int32(0) < v774 {
		goto L112
	} else {
		goto L113
	}
L92:
	;
	if v802 != 0 {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 4, 4))) = v802 - v804
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 0, 4))) = v801 + v804
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 8, 4)))
	v895 = v893 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 8, 4))) = v895
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 16, 4)))
	v908 = v801
	v909 = v897 + v895<<(uint(int32(3))%32)
	goto L91
L95:
	;
	base.MemoryCopy(m, v795+int32(2), v801, v802)
	goto L97
L96:
	;
	goto L97
L97:
	;
	v810 = v800 + int32(12)
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 12, 4)))
	if base.Ui32(v804) <= base.Ui32(v811+v802) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 16, 4)))
	v908 = v795 + int32(2)
	v909 = v883 + v841<<(uint(int32(3))%32)
	goto L91
L99:
	;
	v860 = v811
	v861 = v802
	v863 = v810
	v864 = v800
	v870 = v800 + int32(8)
	goto L101
L100:
	;
	v820 = v811
	v821 = v802
	v823 = v810
	goto L102
L101:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 0, 4)))
	v872 = v804 - v861
	if v872 != 0 {
		goto L109
	} else {
		goto L110
	}
L102:
	;
	v831 = v823 - int32(4)
	if v820 != 0 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 16, 4)))
	v860 = v847
	v861 = v843
	v863 = v846
	v864 = v850 + v841<<(uint(int32(3))%32)
	v870 = v846 - int32(4)
	goto L101
L104:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 0, 4)))
	base.MemoryCopy(m, v795+int32(2)+v821, v835, v820)
	goto L106
L105:
	;
	goto L106
L106:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 0, 8))) = int64(0)
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 8, 4)))
	v841 = v839 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 8, 4))) = v841
	v843 = v820 + v821
	if base.Ui32(v804) <= base.Ui32(v843) {
		goto L98
	} else {
		goto L107
	}
L107:
	;
	v846 = v823 + int32(8)
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 0, 4)))
	if base.Ui32(v847+v843) < base.Ui32(v804) {
		v820 = v847
		v821 = v843
		v823 = v846
		goto L102
	} else {
		goto L108
	}
L108:
	;
	goto L103
L109:
	;
	base.MemoryCopy(m, v795+int32(2)+v861, v871, v872)
	goto L111
L110:
	;
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 0, 4))) = v860 - v872
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 0, 4))) = v872 + v871
	v908 = v795 + int32(2)
	v909 = v864
	goto L91
L112:
	;
	v926 = v916
	v927 = v908 + v804 - int32(7)
	goto L115
L113:
	;
	v1036 = v916
	goto L114
L114:
	;
	v1046 = v916 - v1036
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 4, 4))) = v1046
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 4)))
	v1049 = v804 - v1046
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 4))) = v1048 - v1049
	v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 4, 4))) = v1052 - v1049
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 0, 4))) = v1036
	goto L90
L115:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927+int32(3))), 0, 4)))
	v942 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927+int32(2))), 0, 1))))
	v948 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 0, 2))))
	v956 = v780 - (base.I64_extend_i32_u(v938) | (base.I64_extend_i32_u(v942)&int64(255)<<(uint(int64(48))%64) | base.I64_extend_i32_u(v948)&int64(65535)<<(uint(int64(32))%64)))
	if base.Ui64(v956) <= base.Ui64(int64(16383)) {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	v1036 = v1027
	goto L114
L117:
	;
	v1030 = v927 - int32(7)
	if base.Ui32(v908) <= base.Ui32(v1030) {
		v926 = v1027
		v927 = v1030
		goto L115
	} else {
		goto L130
	}
L118:
	;
	v960 = v926 - int32(2)
	v961 = base.I32_wrap_i64(v956)
	v962 = int32(8)
	v968 = v961<<(uint(v962)%32) | int32(base.Ui32(v961&int32(65280))>>(uint(v962)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960)), 0, 2))) = uint16(v968)
	v1027 = v960
	goto L117
L119:
	;
	goto L120
L120:
	;
	if base.Ui64(v956) <= base.Ui64(int64(4194303)) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926-int32(2))), 0, 2))) = uint16(v956)
	v976 = v926 - int32(3)
	v981 = int32(base.Ui32(base.I32_wrap_i64(v956))>>(uint(int32(16))%32)) | int32(64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 0, 1))) = uint8(v981)
	v1027 = v976
	goto L117
L122:
	;
	goto L123
L123:
	;
	if base.Ui64(v956) <= base.Ui64(int64(1073741823)) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v988 = int64(base.Ui64(v956) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926-int32(1))), 0, 1))) = uint8(v988)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926-int32(3))), 0, 2))) = uint16(v956)
	v994 = v926 - int32(4)
	v999 = int32(base.Ui32(base.I32_wrap_i64(v956))>>(uint(int32(24))%32)) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 0, 1))) = uint8(v999)
	v1027 = v994
	goto L117
L125:
	;
	goto L126
L126:
	;
	if base.Ui64(v956) <= base.Ui64(int64(274877906943)) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926-int32(4))), 0, 4))) = uint32(v956)
	v1007 = v926 - int32(5)
	v1012 = base.I32_wrap_i64(int64(base.Ui64(v956)>>(uint(int64(32))%64))) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1007)), 0, 1))) = uint8(v1012)
	v1027 = v1007
	goto L117
L128:
	;
	goto L129
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926-int32(4))), 0, 4))) = v938
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926-int32(5))), 0, 1))) = uint8(v942)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926-int32(7))), 0, 2))) = uint16(v948)
	v1024 = v926 - int32(9)
	v1025 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 0, 2))) = uint16(v1025)
	v1027 = v1024
	goto L117
L130:
	;
	goto L116
L131:
	;
	v1068 = v1056
	v1069 = int32(6)
	goto L88
L132:
	;
	goto L133
L133:
	;
	if base.Ui32(v1056) < base.Ui32(int32(65535)) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v1068 = v1056
	v1069 = int32(8)
	goto L88
L135:
	;
	goto L136
L136:
	;
	if base.Ui32(v1056) < base.Ui32(int32(16777215)) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v1067 = int32(9)
	goto L139
L138:
	;
	v1067 = int32(10)
	goto L139
L139:
	;
	v1068 = v1056
	v1069 = v1067
	goto L88
L140:
	;
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 4)))
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
	v1076 = v1074 - int32(1)
	v1079 = v1073 + v1076<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 4, 4))) = v1069
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 0, 4))) = v34 + int32(128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 129, 2))) = uint16(v41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 128, 1))) = uint8(v2)
	switch v1069 - int32(6) {
	case 0:
		goto L147
	default:
		goto L143
	case 2:
		goto L146
	case 3:
		goto L145
	case 4:
		goto L144
	}
L141:
	;
	goto L142
L142:
	;
	v1214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 4)))
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001928, 0, 4)))
	v1219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001938, 0, 2))))
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	v1229 = v1219 * int32(base.Ui32(v1221-v1223-int32(-1048576))>>(uint(int32(13))%32))
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001932, 0, 4)))
	if base.Ui32(v1229) < base.Ui32(v1231) {
		goto L173
	} else {
		goto L174
	}
L143:
	;
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	v1103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v1103
	v1108 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v1069+int32(126))), 0, 2))) = uint16(v1108)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393344, 0, 1))) = uint8(v1108)
	v1113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v1116 = base.I32_wrap_i64(int64(base.Ui64(v1113) >> (uint(int64(32)) % 64)))
	v1118 = F_translog_set_lsn_for_files(m, v1116, v1116, v1113, int32(1))
	mBase = m.M
	v1119 = m.ExcPending
	if v1119 != 0 {
		goto L27
	} else {
		goto L148
	}
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 132, 4))) = v1068
	v1099 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 131, 1))) = uint8(v1099)
	goto L143
L145:
	;
	v1092 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 131, 1))) = uint8(v1092)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 132, 2))) = uint16(v1068)
	v1096 = int32(base.Ui32(v1068) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 134, 1))) = uint8(v1096)
	goto L143
L146:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 132, 2))) = uint16(v1068)
	v1090 = int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 131, 1))) = uint8(v1090)
	goto L143
L147:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 131, 1))) = uint8(v1068)
	goto L143
L148:
	;
	if v1118 != 0 {
		goto L69
	} else {
		goto L149
	}
L149:
	;
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 12, 4)))
	if v1120 != 0 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v1121 = m.T0[v1120].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v2, l2, l3, l0, l8)
	mBase = m.M
	v1122 = m.ExcPending
	if v1122 != 0 {
		goto L27
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v1123 = v1101 + v1069
	v1129 = v1123
	v1130 = v1076
	goto L155
L153:
	;
	if v1121 != 0 {
		goto L69
	} else {
		goto L154
	}
L154:
	;
	goto L152
L155:
	;
	v1157 = v1073 + v1130<<(uint(int32(3))%32)
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157)), 0, 4)))
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157)), 4, 4)))
	if base.Ui32(v1129) < base.Ui32(v1159) {
		goto L158
	} else {
		goto L159
	}
L156:
	;
	v1179 = int32(0)
	v1180 = int32(27392960)
	v1182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8))) = v1182 + base.I64_extend_i32_u(v1123)
	v1186 = int32(27392992)
	v1188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))))
	v1189 = v1188 + v1123
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))) = uint16(v1189)
	v1192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392999, 0, 1))))
	if v1192 == v1179 {
		goto L168
	} else {
		goto L169
	}
L157:
	;
	if v1168 != 0 {
		goto L161
	} else {
		goto L162
	}
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157)), 0, 4))) = v1158 + v1129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157)), 4, 4))) = v1159 - v1129
	v1167 = v1130
	v1168 = v1129
	goto L157
L159:
	;
	goto L160
L160:
	;
	v1167 = v1130 + int32(1)
	v1168 = v1159
	goto L157
L161:
	;
	if v1168 != 0 {
		goto L164
	} else {
		goto L165
	}
L162:
	;
	v1178 = v1129
	goto L163
L163:
	;
	if v1178 != 0 {
		v1129 = v1178
		v1130 = v1167
		goto L155
	} else {
		goto L167
	}
L164:
	;
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	base.MemoryCopy(m, v1170, v1158, v1168)
	goto L166
L165:
	;
	goto L166
L166:
	;
	v1172 = int32(27392984)
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4))) = v1174 + v1168
	v1178 = v1129 - v1168
	goto L163
L167:
	;
	goto L156
L168:
	;
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196)), 1048624, 4))) = v1197 + v1123
	goto L170
L169:
	;
	goto L170
L170:
	;
	v1201 = int32(27392988)
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v1203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 1048576, 8))) = v1203
	v1206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v1209 = F___pthread_mutex_unlock(m, v1206+int32(1048704))
	mBase = m.M
	if v1072 == int32(0) {
		v4718 = v1179
		goto L1
	} else {
		goto L171
	}
L171:
	;
	v1212 = F_translog_buffer_flush(m, v1072)
	mBase = m.M
	v1213 = m.ExcPending
	if v1213 != 0 {
		goto L27
	} else {
		goto L172
	}
L172:
	;
	v4684 = v1212
	goto L65
L173:
	;
	v1233 = v1216
	goto L175
L174:
	;
	v1233 = int32(0)
	goto L175
L175:
	;
	v1234 = v1233 + v1229
	if base.Ui32(v1070-v773) <= base.Ui32(v1234) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v1238 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v1238
	v1241 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393344, 0, 1))) = uint8(v1241)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 112, 8))) = v1238
	v1244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v1247 = base.I32_wrap_i64(int64(base.Ui64(v1244) >> (uint(int64(32)) % 64)))
	v1249 = F_translog_set_lsn_for_files(m, v1247, v1247, v1244, int32(1))
	mBase = m.M
	v1250 = m.ExcPending
	if v1250 != 0 {
		goto L27
	} else {
		goto L180
	}
L177:
	;
	goto L178
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 188, 4))) = v1214
	v1578 = int32(0)
	v1583 = int32(10)
	v1586 = F_init_dynamic_array2(m, v1578, v34+int32(80), int32(16), v1578, v1583, v1583, v1578)
	mBase = m.M
	v1587 = m.ExcPending
	if v1587 != 0 {
		goto L27
	} else {
		goto L254
	}
L179:
	;
	v1274 = int32(0)
	base.Simd_p_fx98(m, v34)
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393000, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 160, 4))) = v1279
	base.Simd_p_fx99(m, v34)
	v1287 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))))
	v1289 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001938, 0, 2))))
	v1290 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 159, 1))) = uint8(v1290)
	v1294 = int32(8192) - v1287
	v1296 = v1069 - v1294 + v1068
	v1297 = base.I32_div_u_s(v1296, v1289)
	v1299 = v1296 - v1297*v1289
	v1301 = v1299 + v1290
	v1302 = base.B2i32(v1289 == v1301)
	if v1289 == v1301 {
		goto L189
	} else {
		goto L190
	}
L180:
	;
	if v1249 == int32(0) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v1253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 12, 4)))
	if v1253 == int32(0) {
		goto L179
	} else {
		goto L184
	}
L182:
	;
	goto L183
L183:
	;
	v1262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v1265 = F___pthread_mutex_unlock(m, v1262+int32(1048704))
	mBase = m.M
	if v1214 == int32(0) {
		v4718 = v36
		goto L1
	} else {
		goto L187
	}
L184:
	;
	v1256 = m.T0[v1253].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v2, l2, l3, l0, l8)
	mBase = m.M
	v1257 = m.ExcPending
	if v1257 != 0 {
		goto L27
	} else {
		goto L185
	}
L185:
	;
	if v1256 == int32(0) {
		goto L179
	} else {
		goto L186
	}
L186:
	;
	goto L183
L187:
	;
	v1268 = F_translog_buffer_flush(m, v1214)
	mBase = m.M
	v1269 = m.ExcPending
	if v1269 != 0 {
		goto L27
	} else {
		goto L188
	}
L188:
	;
	v1272 = F___pthread_mutex_unlock(m, v1214+int32(1048704))
	mBase = m.M
	v4718 = v36
	goto L1
L189:
	;
	v1305 = v1290
	goto L191
L190:
	;
	v1305 = v1299
	goto L191
L191:
	;
	if v1305 != 0 {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v1309 = v1305 + int32(3)
	goto L194
L193:
	;
	v1309 = int32(0)
	goto L194
L194:
	;
	v1314 = F_translog_advance_pointer(m, v1297+v1302, v1309&int32(65535), v34+int32(128))
	mBase = m.M
	v1315 = m.ExcPending
	if v1315 != 0 {
		goto L27
	} else {
		goto L195
	}
L195:
	;
	v1316 = int32(27392988)
	v1317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v1318 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317)), 1048576, 8))) = v1318
	v1321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v1324 = F___pthread_mutex_unlock(m, v1321+int32(1048704))
	mBase = m.M
	if v1214 == int32(0) {
		goto L197
	} else {
		goto L198
	}
L196:
	;
	if v1335 != 0 {
		v4718 = v36
		goto L1
	} else {
		goto L204
	}
L197:
	;
	v1335 = v1314
	goto L196
L198:
	;
	goto L199
L199:
	;
	if v1314 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v1329 = F_translog_buffer_flush(m, v1214)
	mBase = m.M
	v1330 = m.ExcPending
	if v1330 != 0 {
		goto L27
	} else {
		goto L203
	}
L201:
	;
	v1331 = v1290
	goto L202
L202:
	;
	v1334 = F___pthread_mutex_unlock(m, v1214+int32(1048704))
	mBase = m.M
	v1335 = v1331
	goto L196
L203:
	;
	v1331 = v1329
	goto L202
L204:
	;
	v1336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
	v1337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
	v1339 = v1337 - int32(1)
	v1342 = v1336 + v1339<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 4, 4))) = v1069
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 0, 4))) = v34 + int32(80)
	v1347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = v1347 + v1069
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 81, 2))) = uint16(v41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 1))) = uint8(v2)
	switch v1069 - int32(6) {
	case 0:
		goto L209
	default:
		goto L205
	case 2:
		goto L208
	case 3:
		goto L207
	case 4:
		goto L206
	}
L205:
	;
	v1370 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v1069+int32(78))), 0, 2))) = uint16(v1370)
	v1372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 4)))
	v1377 = v1372
	v1378 = v1294
	v1379 = v1339
	goto L210
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 4))) = v1068
	v1365 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 83, 1))) = uint8(v1365)
	goto L205
L207:
	;
	v1358 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 83, 1))) = uint8(v1358)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 2))) = uint16(v1068)
	v1362 = int32(base.Ui32(v1068) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 86, 1))) = uint8(v1362)
	goto L205
L208:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 2))) = uint16(v1068)
	v1356 = int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 83, 1))) = uint8(v1356)
	goto L205
L209:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 83, 1))) = uint8(v1068)
	goto L205
L210:
	;
	v1404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
	v1407 = v1404 + v1379<<(uint(int32(3))%32)
	v1408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 0, 4)))
	v1409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 4, 4)))
	if base.Ui32(v1378) < base.Ui32(v1409) {
		goto L213
	} else {
		goto L214
	}
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4))) = v1417
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 4))) = v1422
	v1426 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 152, 2))))
	v1427 = v1426 + v1294
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 152, 2))) = uint16(v1427)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 112, 8))) = v1238 + base.I64_extend_i32_u(v1294)
	v1432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 159, 1))))
	if v1432 == int32(0) {
		goto L223
	} else {
		goto L224
	}
L212:
	;
	if v1418 != 0 {
		goto L216
	} else {
		goto L217
	}
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 0, 4))) = v1408 + v1378
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 4, 4))) = v1409 - v1378
	v1417 = v1379
	v1418 = v1378
	goto L212
L214:
	;
	goto L215
L215:
	;
	v1417 = v1379 + int32(1)
	v1418 = v1409
	goto L212
L216:
	;
	if v1418 != 0 {
		goto L219
	} else {
		goto L220
	}
L217:
	;
	v1422 = v1377
	v1423 = v1378
	goto L218
L218:
	;
	if v1423 != 0 {
		v1377 = v1422
		v1378 = v1423
		v1379 = v1417
		goto L210
	} else {
		goto L222
	}
L219:
	;
	base.MemoryCopy(m, v1377, v1408, v1418)
	goto L221
L220:
	;
	goto L221
L221:
	;
	v1422 = v1377 + v1418
	v1423 = v1378 - v1418
	goto L218
L222:
	;
	goto L211
L223:
	;
	v1435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 4)))
	v1436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1435)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1435)), 1048624, 4))) = v1436 + v1294
	goto L225
L224:
	;
	goto L225
L225:
	;
	if base.Ui32(v1289) <= base.Ui32(v1296) {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v1449 = int32(0)
	goto L229
L227:
	;
	goto L228
L228:
	;
	if v1289 == v1301 {
		goto L234
	} else {
		goto L235
	}
L229:
	;
	v1479 = F_translog_write_variable_record_chunk2_page(m, v34+int32(12), v34+int32(112), v34+int32(128))
	mBase = m.M
	v1480 = m.ExcPending
	if v1480 != 0 {
		goto L27
	} else {
		goto L231
	}
L230:
	;
	goto L228
L231:
	;
	if v1479 != 0 {
		goto L66
	} else {
		goto L232
	}
L232:
	;
	v1482 = v1449 + int32(1)
	if base.Ui32(v1482) < base.Ui32(v1297) {
		v1449 = v1482
		goto L229
	} else {
		goto L233
	}
L233:
	;
	goto L230
L234:
	;
	v1519 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001938, 0, 2))))
	v1528 = F_translog_write_variable_record_chunk3_page(m, v34+int32(12), (v1519-int32(2))&int32(65535), v34+int32(112), v34+int32(128))
	mBase = m.M
	v1529 = m.ExcPending
	if v1529 != 0 {
		goto L27
	} else {
		goto L237
	}
L235:
	;
	goto L236
L236:
	;
	v1536 = F_translog_write_variable_record_chunk3_page(m, v34+int32(12), v1305, v34+int32(112), v34+int32(128))
	mBase = m.M
	v1537 = m.ExcPending
	if v1537 != 0 {
		goto L27
	} else {
		goto L239
	}
L237:
	;
	if v1528 != 0 {
		goto L66
	} else {
		goto L238
	}
L238:
	;
	goto L236
L239:
	;
	if v1536 != 0 {
		goto L66
	} else {
		goto L240
	}
L240:
	;
	v1538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 4)))
	v1540 = v1538 + int32(1048704)
	v1541 = F___pthread_mutex_lock(m, v1540)
	mBase = m.M
	v1542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1538)), 1048688, 4)))
	v1544 = v1542 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1538)), 1048688, 4))) = v1544
	if v1544 == int32(0) {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	v1549 = v1538 + int32(1048636)
	v1551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 0, 4)))
	if v1551 == int32(0) {
		goto L245
	} else {
		goto L246
	}
L242:
	;
	goto L243
L243:
	;
	v1575 = F___pthread_mutex_unlock(m, v1540)
	mBase = m.M
	v4718 = int32(0)
	goto L1
L244:
	;
	goto L243
L245:
	;
	v1555 = F___private_cond_signal(m, v1549, int32(-1))
	mBase = m.M
	goto L244
L246:
	;
	goto L247
L247:
	;
	v1556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 12, 4)))
	if v1556 != 0 {
		goto L248
	} else {
		goto L249
	}
L248:
	;
	v1558 = v1538 + int32(1048644)
	goto L251
L249:
	;
	goto L250
L250:
	;
	goto L244
L251:
	;
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558)), 0, 4)))
	v1565 = base.AtomicRmwCmpxchg32(m, v1558, int32(0), v1561, v1561+int32(1))
	if v1561 != v1565 {
		goto L251
	} else {
		goto L253
	}
L252:
	;
	F___wasilibc_futex_wake_wasix(m, v1558, int32(2147483647))
	mBase = m.M
	goto L250
L253:
	;
	goto L252
L254:
	;
	if v1586 != 0 {
		goto L255
	} else {
		goto L256
	}
L255:
	;
	v1589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v1592 = F___pthread_mutex_unlock(m, v1589+int32(1048704))
	mBase = m.M
	if v1214 == int32(0) {
		v4718 = v36
		goto L1
	} else {
		goto L258
	}
L256:
	;
	goto L257
L257:
	;
	v1600 = int32(1)
	v1603 = (v1219 + v1600) & int32(65535)
	v1605 = v1069 + int32(2)
	v1608 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001938, 0, 2))))
	v1610 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))))
	v1612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392964, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 132, 4))) = v1600
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 128, 4))) = v1612
	v1617 = F___pthread_mutex_lock(m, int32(27393244))
	mBase = m.M
	if base.Ui32(v1068+v1610-int32(8191)) < base.Ui32(v1234) {
		goto L260
	} else {
		goto L261
	}
L258:
	;
	v1595 = F_translog_buffer_flush(m, v1214)
	mBase = m.M
	v1596 = m.ExcPending
	if v1596 != 0 {
		goto L27
	} else {
		goto L259
	}
L259:
	;
	v1599 = F___pthread_mutex_unlock(m, v1214+int32(1048704))
	mBase = m.M
	v4718 = v36
	goto L1
L260:
	;
	v1623 = v1608
	goto L262
L261:
	;
	v1623 = int32(0)
	goto L262
L262:
	;
	v1625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393276, 0, 4)))
	if v1625 != 0 {
		goto L265
	} else {
		goto L266
	}
L263:
	;
	if v1625 == v1702 {
		goto L279
	} else {
		goto L280
	}
L264:
	;
	v1655 = v1625<<(uint(int32(3))%32) + v1635 - int32(8)
	v1658 = v1625
	goto L274
L265:
	;
	v1626 = int32(-1)
	v1628 = v1625 - int32(1)
	if v1626 <= v1628 {
		goto L268
	} else {
		goto L269
	}
L266:
	;
	goto L267
L267:
	;
	v1641 = F_insert_dynamic(m, int32(27393272), v34+int32(128))
	mBase = m.M
	v1642 = m.ExcPending
	if v1642 != 0 {
		goto L27
	} else {
		goto L272
	}
L268:
	;
	v1631 = v1626
	goto L270
L269:
	;
	v1631 = v1628
	goto L270
L270:
	;
	v1633 = v1631 + int32(1)
	v1635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 0, 4)))
	if int32(0) <= v1628 {
		goto L264
	} else {
		goto L271
	}
L271:
	;
	v1700 = v1633
	v1702 = v1631
	goto L263
L272:
	;
	goto L67
L273:
	;
	if v1679 == v1612 {
		goto L68
	} else {
		goto L278
	}
L274:
	;
	v1679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1655)), 0, 4)))
	if base.Ui32(v1679) <= base.Ui32(v1612) {
		goto L273
	} else {
		goto L276
	}
L275:
	;
	v1700 = v1633
	v1702 = v1631
	goto L263
L276:
	;
	v1684 = v1658 - int32(1)
	if int32(0) < v1684 {
		v1655 = v1655 - int32(8)
		v1658 = v1684
		goto L274
	} else {
		goto L277
	}
L277:
	;
	goto L275
L278:
	;
	v1700 = v1658
	v1702 = v1658 - int32(1)
	goto L263
L279:
	;
	v1725 = F_insert_dynamic(m, int32(27393272), v34+int32(128))
	mBase = m.M
	v1726 = m.ExcPending
	if v1726 != 0 {
		goto L27
	} else {
		goto L282
	}
L280:
	;
	goto L281
L281:
	;
	v1733 = F_insert_dynamic(m, int32(27393272), v1635+v1625<<(uint(int32(3))%32)-int32(8))
	mBase = m.M
	v1734 = m.ExcPending
	if v1734 != 0 {
		goto L27
	} else {
		goto L283
	}
L282:
	;
	goto L67
L283:
	;
	v1736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393276, 0, 4)))
	v1738 = v1736 - int32(1)
	if v1738 <= v1702 {
		goto L284
	} else {
		goto L285
	}
L284:
	;
	v1937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 0, 4)))
	v1941 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1937+v1700<<(uint(int32(3))%32))), 0, 8))) = v1941
	goto L67
L285:
	;
	v1747 = (v1736 + (v1702 ^ int32(-1))) & int32(3)
	if v1747 == int32(0) {
		goto L287
	} else {
		goto L288
	}
L286:
	;
	if base.Ui32(v1736-v1702-int32(2)) < base.Ui32(int32(3)) {
		goto L284
	} else {
		goto L293
	}
L287:
	;
	v1801 = v1738
	v1810 = v1736
	goto L286
L288:
	;
	goto L289
L289:
	;
	v1750 = v1736 - v1747
	v1760 = v1736 << (uint(int32(3)) % 32)
	v1764 = v1747
	goto L290
L290:
	;
	v1785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 0, 4)))
	v1786 = v1785 + v1760
	v1787 = int32(8)
	v1789 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1786)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1786-v1787)), 0, 8))) = v1789
	v1794 = v1764 - int32(1)
	if v1794 != 0 {
		v1760 = v1760 - v1787
		v1764 = v1794
		goto L290
	} else {
		goto L292
	}
L291:
	;
	v1801 = v1750 - int32(1)
	v1810 = v1750
	goto L286
L292:
	;
	goto L291
L293:
	;
	__phi1838 = v1801
	__phi1841 = v1801<<(uint(int32(3))%32) - int32(8)
	__phi1847 = v1810
	v1838 = __phi1838
	v1841 = __phi1841
	v1847 = __phi1847
	goto L294
L294:
	;
	v1865 = int32(27393272)
	v1866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 0, 4)))
	v1868 = int32(8)
	v1870 = int32(3)
	v1873 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866+v1847<<(uint(v1870)%32))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866+v1841+v1868)), 0, 8))) = v1873
	v1876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 0, 4)))
	v1877 = v1876 + v1841
	v1880 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877+v1868)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877)), 0, 8))) = v1880
	v1883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 0, 4)))
	v1884 = v1883 + v1841
	v1887 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1884)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1884-v1868)), 0, 8))) = v1887
	v1890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 0, 4)))
	v1891 = v1890 + v1841
	v1896 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1891-v1868)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1891-int32(16))), 0, 8))) = v1896
	v1903 = v1838 - int32(4)
	if v1702 < v1903 {
		__phi1838 = v1903
		__phi1841 = v1841 - int32(32)
		__phi1847 = v1838 - v1870
		v1838 = __phi1838
		v1841 = __phi1841
		v1847 = __phi1847
		goto L294
	} else {
		goto L296
	}
L295:
	;
	goto L284
L296:
	;
	goto L295
L297:
	;
	v1962 = v1950
	goto L300
L298:
	;
	goto L299
L299:
	;
	v2029 = v620 + int32(3)
	v2031 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))))
	v2033 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 20, 2))))
	if base.Ui32(int32(8193)) <= base.Ui32(v2029+v2031+v2033<<(uint(int32(1))%32)) {
		goto L304
	} else {
		goto L305
	}
L300:
	;
	v1986 = F___pthread_mutex_unlock(m, v1962)
	mBase = m.M
	v1987 = int32(27392998)
	v1988 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v1992 = v1988*int32(1048800) + int32(20051232)
	v1993 = F___pthread_mutex_lock(m, v1992)
	mBase = m.M
	v1995 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	if v1988 != v1995 {
		v1962 = v1992
		goto L300
	} else {
		goto L302
	}
L301:
	;
	goto L299
L302:
	;
	goto L301
L303:
	;
	v2483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v2486 = F___pthread_mutex_unlock(m, v2483+int32(1048704))
	mBase = m.M
	v2487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4)))
	if v2487 == int32(0) {
		v4718 = v2462
		goto L1
	} else {
		goto L376
	}
L304:
	;
	v2044 = F_translog_page_next(m, int32(27392960), int32(27392968), v34+int32(80))
	mBase = m.M
	v2045 = m.ExcPending
	if v2045 != 0 {
		goto L27
	} else {
		goto L307
	}
L305:
	;
	goto L306
L306:
	;
	v2047 = int32(0)
	v2049 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v2049
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393344, 0, 1))) = uint8(v2047)
	v2054 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v2057 = base.I32_wrap_i64(int64(base.Ui64(v2054) >> (uint(int64(32)) % 64)))
	v2059 = F_translog_set_lsn_for_files(m, v2057, v2057, v2054, int32(1))
	mBase = m.M
	v2060 = m.ExcPending
	if v2060 != 0 {
		goto L27
	} else {
		goto L309
	}
L307:
	;
	if v2044 != 0 {
		v2458 = int32(0)
		v2462 = v36
		goto L303
	} else {
		goto L308
	}
L308:
	;
	goto L306
L309:
	;
	if v2059 != 0 {
		v2458 = v2047
		v2462 = v36
		goto L303
	} else {
		goto L310
	}
L310:
	;
	v2061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 12, 4)))
	if v2061 != 0 {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	v2062 = m.T0[v2061].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v2, l2, l3, l0, l8)
	mBase = m.M
	v2063 = m.ExcPending
	if v2063 != 0 {
		goto L27
	} else {
		goto L314
	}
L312:
	;
	goto L313
L313:
	;
	v2065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 4)))
	if v2065 == int32(2) {
		goto L316
	} else {
		goto L317
	}
L314:
	;
	if v2062 != 0 {
		v2458 = v2047
		v2462 = v36
		goto L303
	} else {
		goto L315
	}
L315:
	;
	goto L313
L316:
	;
	v2069 = v34 + int32(12)
	v2070 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v2071 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 20, 2))))
	v2084 = m.G0
	v2086 = v2084 - int32(16)
	v2087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 16, 4)))
	v2088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 8, 4)))
	v2091 = v2087 + v2088<<(uint(int32(3))%32)
	v2092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2091)), 0, 4)))
	v2093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2091)), 4, 4)))
	v2095 = v2071 * int32(7)
	if base.Ui32(v2093) < base.Ui32(v2095) {
		goto L321
	} else {
		goto L322
	}
L317:
	;
	v2354 = int32(1)
	v2355 = l6
	v2356 = v2029
	goto L318
L318:
	;
	v2357 = int32(3)
	v2359 = v2355 + v2354<<(uint(v2357)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2359)), 4, 4))) = v2357
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 33, 2))) = uint16(v41)
	v2364 = v2 | int32(64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 1))) = uint8(v2364)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2359)), 0, 4))) = v34 + int32(32)
	v2373 = v2354
	v2374 = v2356
	goto L360
L319:
	;
	v2347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	v2350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
	v2351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
	v2354 = v2351 - int32(1)
	v2355 = v2350
	v2356 = v2347 + int32(3)
	goto L318
L320:
	;
	v2207 = v34 + int32(146)
	if int32(0) < v2071 {
		goto L341
	} else {
		goto L342
	}
L321:
	;
	if v2093 != 0 {
		goto L324
	} else {
		goto L325
	}
L322:
	;
	goto L323
L323:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2091)), 4, 4))) = v2093 - v2095
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2091)), 0, 4))) = v2092 + v2095
	v2184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 8, 4)))
	v2186 = v2184 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 8, 4))) = v2186
	v2188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 16, 4)))
	v2199 = v2092
	v2200 = v2188 + v2186<<(uint(int32(3))%32)
	goto L320
L324:
	;
	base.MemoryCopy(m, v2086+int32(2), v2092, v2093)
	goto L326
L325:
	;
	goto L326
L326:
	;
	v2101 = v2091 + int32(12)
	v2102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2091)), 12, 4)))
	if base.Ui32(v2095) <= base.Ui32(v2102+v2093) {
		goto L328
	} else {
		goto L329
	}
L327:
	;
	v2174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 16, 4)))
	v2199 = v2086 + int32(2)
	v2200 = v2174 + v2132<<(uint(int32(3))%32)
	goto L320
L328:
	;
	v2151 = v2102
	v2152 = v2093
	v2154 = v2101
	v2155 = v2091
	v2161 = v2091 + int32(8)
	goto L330
L329:
	;
	v2111 = v2102
	v2112 = v2093
	v2114 = v2101
	goto L331
L330:
	;
	v2162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2161)), 0, 4)))
	v2163 = v2095 - v2152
	if v2163 != 0 {
		goto L338
	} else {
		goto L339
	}
L331:
	;
	v2122 = v2114 - int32(4)
	if v2111 != 0 {
		goto L333
	} else {
		goto L334
	}
L332:
	;
	v2141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 16, 4)))
	v2151 = v2138
	v2152 = v2134
	v2154 = v2137
	v2155 = v2141 + v2132<<(uint(int32(3))%32)
	v2161 = v2137 - int32(4)
	goto L330
L333:
	;
	v2126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2122)), 0, 4)))
	base.MemoryCopy(m, v2086+int32(2)+v2112, v2126, v2111)
	goto L335
L334:
	;
	goto L335
L335:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2122)), 0, 8))) = int64(0)
	v2130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 8, 4)))
	v2132 = v2130 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 8, 4))) = v2132
	v2134 = v2111 + v2112
	if base.Ui32(v2095) <= base.Ui32(v2134) {
		goto L327
	} else {
		goto L336
	}
L336:
	;
	v2137 = v2114 + int32(8)
	v2138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2137)), 0, 4)))
	if base.Ui32(v2138+v2134) < base.Ui32(v2095) {
		v2111 = v2138
		v2112 = v2134
		v2114 = v2137
		goto L331
	} else {
		goto L337
	}
L337:
	;
	goto L332
L338:
	;
	base.MemoryCopy(m, v2086+int32(2)+v2152, v2162, v2163)
	goto L340
L339:
	;
	goto L340
L340:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2154)), 0, 4))) = v2151 - v2163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2161)), 0, 4))) = v2163 + v2162
	v2199 = v2086 + int32(2)
	v2200 = v2155
	goto L320
L341:
	;
	v2217 = v2207
	v2218 = v2199 + v2095 - int32(7)
	goto L344
L342:
	;
	v2327 = v2207
	goto L343
L343:
	;
	v2337 = v2207 - v2327
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2200)), 4, 4))) = v2337
	v2339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 0, 4)))
	v2340 = v2095 - v2337
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 0, 4))) = v2339 - v2340
	v2343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 4, 4))) = v2343 - v2340
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2200)), 0, 4))) = v2327
	goto L319
L344:
	;
	v2229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2218+int32(3))), 0, 4)))
	v2233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2218+int32(2))), 0, 1))))
	v2239 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2218)), 0, 2))))
	v2247 = v2070 - (base.I64_extend_i32_u(v2229) | (base.I64_extend_i32_u(v2233)&int64(255)<<(uint(int64(48))%64) | base.I64_extend_i32_u(v2239)&int64(65535)<<(uint(int64(32))%64)))
	if base.Ui64(v2247) <= base.Ui64(int64(16383)) {
		goto L347
	} else {
		goto L348
	}
L345:
	;
	v2327 = v2318
	goto L343
L346:
	;
	v2321 = v2218 - int32(7)
	if base.Ui32(v2199) <= base.Ui32(v2321) {
		v2217 = v2318
		v2218 = v2321
		goto L344
	} else {
		goto L359
	}
L347:
	;
	v2251 = v2217 - int32(2)
	v2252 = base.I32_wrap_i64(v2247)
	v2253 = int32(8)
	v2259 = v2252<<(uint(v2253)%32) | int32(base.Ui32(v2252&int32(65280))>>(uint(v2253)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2251)), 0, 2))) = uint16(v2259)
	v2318 = v2251
	goto L346
L348:
	;
	goto L349
L349:
	;
	if base.Ui64(v2247) <= base.Ui64(int64(4194303)) {
		goto L350
	} else {
		goto L351
	}
L350:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2217-int32(2))), 0, 2))) = uint16(v2247)
	v2267 = v2217 - int32(3)
	v2272 = int32(base.Ui32(base.I32_wrap_i64(v2247))>>(uint(int32(16))%32)) | int32(64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2267)), 0, 1))) = uint8(v2272)
	v2318 = v2267
	goto L346
L351:
	;
	goto L352
L352:
	;
	if base.Ui64(v2247) <= base.Ui64(int64(1073741823)) {
		goto L353
	} else {
		goto L354
	}
L353:
	;
	v2279 = int64(base.Ui64(v2247) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2217-int32(1))), 0, 1))) = uint8(v2279)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2217-int32(3))), 0, 2))) = uint16(v2247)
	v2285 = v2217 - int32(4)
	v2290 = int32(base.Ui32(base.I32_wrap_i64(v2247))>>(uint(int32(24))%32)) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2285)), 0, 1))) = uint8(v2290)
	v2318 = v2285
	goto L346
L354:
	;
	goto L355
L355:
	;
	if base.Ui64(v2247) <= base.Ui64(int64(274877906943)) {
		goto L356
	} else {
		goto L357
	}
L356:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2217-int32(4))), 0, 4))) = uint32(v2247)
	v2298 = v2217 - int32(5)
	v2303 = base.I32_wrap_i64(int64(base.Ui64(v2247)>>(uint(int64(32))%64))) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2298)), 0, 1))) = uint8(v2303)
	v2318 = v2298
	goto L346
L357:
	;
	goto L358
L358:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2217-int32(4))), 0, 4))) = v2229
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2217-int32(5))), 0, 1))) = uint8(v2233)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2217-int32(7))), 0, 2))) = uint16(v2239)
	v2315 = v2217 - int32(9)
	v2316 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2315)), 0, 2))) = uint16(v2316)
	v2318 = v2315
	goto L346
L359:
	;
	goto L345
L360:
	;
	v2402 = v2355 + v2373<<(uint(int32(3))%32)
	v2403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2402)), 0, 4)))
	v2404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2402)), 4, 4)))
	if base.Ui32(v2374) < base.Ui32(v2404) {
		goto L363
	} else {
		goto L364
	}
L361:
	;
	v2424 = int32(0)
	v2425 = int32(27392960)
	v2427 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8))) = v2427 + base.I64_extend_i32_u(v2356)
	v2431 = int32(27392992)
	v2433 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))))
	v2434 = v2433 + v2356
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))) = uint16(v2434)
	v2437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392999, 0, 1))))
	if v2437 == v2424 {
		goto L373
	} else {
		goto L374
	}
L362:
	;
	if v2413 != 0 {
		goto L366
	} else {
		goto L367
	}
L363:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2402)), 0, 4))) = v2403 + v2374
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2402)), 4, 4))) = v2404 - v2374
	v2412 = v2373
	v2413 = v2374
	goto L362
L364:
	;
	goto L365
L365:
	;
	v2412 = v2373 + int32(1)
	v2413 = v2404
	goto L362
L366:
	;
	if v2413 != 0 {
		goto L369
	} else {
		goto L370
	}
L367:
	;
	v2423 = v2374
	goto L368
L368:
	;
	if v2423 != 0 {
		v2373 = v2412
		v2374 = v2423
		goto L360
	} else {
		goto L372
	}
L369:
	;
	v2415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	base.MemoryCopy(m, v2415, v2403, v2413)
	goto L371
L370:
	;
	goto L371
L371:
	;
	v2417 = int32(27392984)
	v2419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4))) = v2419 + v2413
	v2423 = v2374 - v2413
	goto L368
L372:
	;
	goto L361
L373:
	;
	v2441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v2442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2441)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2441)), 1048624, 4))) = v2442 + v2356
	goto L375
L374:
	;
	goto L375
L375:
	;
	v2447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v2448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2447)), 1048576, 8))) = v2448
	v2458 = int32(1)
	v2462 = v2424
	goto L303
L376:
	;
	if v2458 != 0 {
		goto L377
	} else {
		goto L378
	}
L377:
	;
	v2490 = F_translog_buffer_flush(m, v2487)
	mBase = m.M
	v2491 = m.ExcPending
	if v2491 != 0 {
		goto L27
	} else {
		goto L380
	}
L378:
	;
	v2492 = v2462
	goto L379
L379:
	;
	v2495 = F___pthread_mutex_unlock(m, v2487+int32(1048704))
	mBase = m.M
	v4718 = v2492
	goto L1
L380:
	;
	v2492 = v2490
	goto L379
L381:
	;
	v4718 = v36
	goto L1
L382:
	;
	v4313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 141, 1))))
	v4314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 140, 1))))
	if v4313 != v4314 {
		goto L713
	} else {
		goto L714
	}
L383:
	;
	v4308 = int32(1)
	v4311 = v2677
	goto L382
L384:
	;
	v4245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v4248 = F___pthread_mutex_unlock(m, v4245+int32(1048704))
	mBase = m.M
	v4308 = int32(1)
	v4311 = v4242
	goto L382
L385:
	;
	v2583 = int32(0)
	base.Simd_p_fx98(m, v34)
	v2588 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 176, 8))) = v2588
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 112, 8))) = v2588
	base.Simd_p_fx99(m, v34)
	v2597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393000, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 160, 4))) = v2597
	v2599 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 159, 1))) = uint8(v2599)
	v2601 = int32(255)
	v2603 = v2558 & int32(65535)
	v2604 = base.I32_div_u_s(v2563, v2603)
	if base.Ui32(v2601) <= base.Ui32(v2604) {
		goto L387
	} else {
		goto L388
	}
L386:
	;
	v3121 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 120, 1))) = uint8(v3121)
	base.Simd_p_fx98(m, v34)
	v3129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 176, 8))) = v3129
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 112, 8))) = v3129
	base.Simd_p_fx99(m, v34)
	v3138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393000, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 160, 4))) = v3138
	v3140 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 159, 1))) = uint8(v3140)
	v3146 = F_insert_dynamic(m, v34+int32(80), v34+int32(112))
	mBase = m.M
	v3147 = m.ExcPending
	if v3147 != 0 {
		goto L27
	} else {
		goto L501
	}
L387:
	;
	v2607 = v2601
	goto L389
L388:
	;
	v2607 = v2604
	goto L389
L389:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 120, 1))) = uint8(v2607)
	v2613 = F_insert_dynamic(m, v34+int32(80), v34+int32(112))
	mBase = m.M
	v2614 = m.ExcPending
	if v2614 != 0 {
		goto L27
	} else {
		goto L392
	}
L390:
	;
	v3090 = v2572 + v2703 + v2698
	v3092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001928, 0, 4)))
	v3095 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001938, 0, 2))))
	v3097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v3099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4)))
	v3105 = v3095 * int32(base.Ui32(v3097-v3099-int32(-1048576))>>(uint(int32(13))%32))
	v3107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001932, 0, 4)))
	if base.Ui32(v3105) < base.Ui32(v3107) {
		goto L494
	} else {
		goto L495
	}
L391:
	;
	v3086 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))))
	v3088 = int32(8192) - v3086
	goto L390
L392:
	;
	if v2613 != 0 {
		goto L393
	} else {
		goto L394
	}
L393:
	;
	v3079 = v2557
	goto L395
L394:
	;
	v2618 = F_translog_advance_pointer(m, v2607, int32(0), v34+int32(128))
	mBase = m.M
	v2619 = m.ExcPending
	if v2619 != 0 {
		goto L27
	} else {
		goto L396
	}
L395:
	;
	v4242 = base.B2i32(v3079&int32(255) == int32(0))
	goto L384
L396:
	;
	v2621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v2624 = F___pthread_mutex_unlock(m, v2621+int32(1048704))
	mBase = m.M
	if v2556 == int32(0) {
		goto L398
	} else {
		goto L399
	}
L397:
	;
	v2676 = base.B2i32(v2674 == int32(0))
	v2677 = int32(1)
	if v2674 != 0 {
		v4308 = v2676
		v4311 = v2677
		goto L382
	} else {
		goto L418
	}
L398:
	;
	v2674 = v2618
	goto L397
L399:
	;
	goto L400
L400:
	;
	if v2562&int32(1) == int32(0) {
		goto L401
	} else {
		goto L402
	}
L401:
	;
	if v2618 == int32(0) {
		goto L414
	} else {
		goto L415
	}
L402:
	;
	v2631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2556)), 1048688, 4)))
	v2633 = v2631 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2556)), 1048688, 4))) = v2633
	if v2633 != 0 {
		goto L401
	} else {
		goto L403
	}
L403:
	;
	v2636 = v2556 + int32(1048636)
	v2638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2636)), 0, 4)))
	if v2638 == int32(0) {
		goto L405
	} else {
		goto L406
	}
L404:
	;
	goto L401
L405:
	;
	v2642 = F___private_cond_signal(m, v2636, int32(-1))
	mBase = m.M
	goto L404
L406:
	;
	goto L407
L407:
	;
	v2643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2636)), 12, 4)))
	if v2643 != 0 {
		goto L408
	} else {
		goto L409
	}
L408:
	;
	v2645 = v2556 + int32(1048644)
	goto L411
L409:
	;
	goto L410
L410:
	;
	goto L404
L411:
	;
	v2648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2645)), 0, 4)))
	v2652 = base.AtomicRmwCmpxchg32(m, v2645, int32(0), v2648, v2648+int32(1))
	if v2648 != v2652 {
		goto L411
	} else {
		goto L413
	}
L412:
	;
	F___wasilibc_futex_wake_wasix(m, v2645, int32(2147483647))
	mBase = m.M
	goto L410
L413:
	;
	goto L412
L414:
	;
	v2666 = F_translog_buffer_flush(m, v2556)
	mBase = m.M
	v2667 = m.ExcPending
	if v2667 != 0 {
		goto L27
	} else {
		goto L417
	}
L415:
	;
	v2668 = int32(1)
	goto L416
L416:
	;
	v2671 = F___pthread_mutex_unlock(m, v2556+int32(1048704))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 188, 4))) = int32(0)
	v2674 = v2668
	goto L397
L417:
	;
	v2668 = v2666
	goto L416
L418:
	;
	v2678 = int32(255)
	v2682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 4)))
	v2683 = int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2682)), 0, 1))) = uint8(v2683)
	v2685 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 152, 2))))
	v2687 = v2685 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 152, 2))) = uint16(v2687)
	v2689 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 159, 1))))
	if v2689 == int32(0) {
		goto L419
	} else {
		goto L420
	}
L419:
	;
	v2692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 4)))
	v2693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2692)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2692)), 1048624, 4))) = v2693 + int32(1)
	goto L421
L420:
	;
	goto L421
L421:
	;
	if base.Ui32(v2678) < base.Ui32(v2604) {
		goto L422
	} else {
		goto L423
	}
L422:
	;
	v2698 = v2603 * v2678
	goto L424
L423:
	;
	v2698 = v2563
	goto L424
L424:
	;
	v2699 = int32(1)
	v2701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
	v2703 = v2561 - v2699
	v2708 = v2682 + v2699
	v2709 = v2703
	v2710 = v2701
	goto L425
L425:
	;
	v2735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
	v2738 = v2735 + v2710<<(uint(int32(3))%32)
	v2739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2738)), 0, 4)))
	v2740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2738)), 4, 4)))
	if base.Ui32(v2709) < base.Ui32(v2740) {
		goto L428
	} else {
		goto L429
	}
L426:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4))) = v2748
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 4))) = v2753
	v2757 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 152, 2))))
	v2758 = v2757 + v2703
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 152, 2))) = uint16(v2758)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 176, 8))) = base.I64_extend_i32_u(v2703) + v2588 + int64(1)
	v2765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 159, 1))))
	if v2765 == int32(0) {
		goto L438
	} else {
		goto L439
	}
L427:
	;
	if v2749 != 0 {
		goto L431
	} else {
		goto L432
	}
L428:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2738)), 0, 4))) = v2709 + v2739
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2738)), 4, 4))) = v2740 - v2709
	v2748 = v2710
	v2749 = v2709
	goto L427
L429:
	;
	goto L430
L430:
	;
	v2748 = v2710 + int32(1)
	v2749 = v2740
	goto L427
L431:
	;
	if v2749 != 0 {
		goto L434
	} else {
		goto L435
	}
L432:
	;
	v2753 = v2708
	v2754 = v2709
	goto L433
L433:
	;
	if v2754 != 0 {
		v2708 = v2753
		v2709 = v2754
		v2710 = v2748
		goto L425
	} else {
		goto L437
	}
L434:
	;
	base.MemoryCopy(m, v2708, v2739, v2749)
	goto L436
L435:
	;
	goto L436
L436:
	;
	v2753 = v2708 + v2749
	v2754 = v2709 - v2749
	goto L433
L437:
	;
	goto L426
L438:
	;
	v2768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 4)))
	v2769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2768)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2768)), 1048624, 4))) = v2769 + v2703
	goto L440
L439:
	;
	goto L440
L440:
	;
	if base.Ui32(v2603) <= base.Ui32(v2563) {
		goto L441
	} else {
		goto L442
	}
L441:
	;
	v2782 = int32(0)
	goto L444
L442:
	;
	goto L443
L443:
	;
	v2854 = F_translog_page_next(m, v34+int32(176), v34+int32(128), v34+int32(68))
	mBase = m.M
	v2855 = m.ExcPending
	if v2855 != 0 {
		goto L27
	} else {
		goto L449
	}
L444:
	;
	v2812 = F_translog_write_variable_record_chunk2_page(m, v34+int32(12), v34+int32(176), v34+int32(128))
	mBase = m.M
	v2813 = m.ExcPending
	if v2813 != 0 {
		goto L27
	} else {
		goto L446
	}
L445:
	;
	goto L443
L446:
	;
	if v2812 != 0 {
		goto L383
	} else {
		goto L447
	}
L447:
	;
	v2815 = v2782 + int32(1)
	if base.Ui32(v2815) < base.Ui32(v2607) {
		v2782 = v2815
		goto L444
	} else {
		goto L448
	}
L448:
	;
	goto L445
L449:
	;
	v2856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 68, 4)))
	if v2856 == int32(0) {
		goto L451
	} else {
		goto L452
	}
L450:
	;
	if v2907 != 0 {
		v4308 = v2676
		v4311 = v2677
		goto L382
	} else {
		goto L471
	}
L451:
	;
	v2907 = v2854
	goto L450
L452:
	;
	goto L453
L453:
	;
	v2860 = v2856 + int32(1048704)
	v2861 = F___pthread_mutex_lock(m, v2860)
	mBase = m.M
	v2862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2856)), 1048688, 4)))
	v2864 = v2862 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2856)), 1048688, 4))) = v2864
	if v2864 == int32(0) {
		goto L454
	} else {
		goto L455
	}
L454:
	;
	v2869 = v2856 + int32(1048636)
	v2871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2869)), 0, 4)))
	if v2871 == int32(0) {
		goto L458
	} else {
		goto L459
	}
L455:
	;
	goto L456
L456:
	;
	v2895 = int32(1)
	v2896 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 141, 1))))
	v2898 = v2896 + v2895
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 141, 1))) = uint8(v2898)
	if v2854 == int32(0) {
		goto L467
	} else {
		goto L468
	}
L457:
	;
	goto L456
L458:
	;
	v2875 = F___private_cond_signal(m, v2869, int32(-1))
	mBase = m.M
	goto L457
L459:
	;
	goto L460
L460:
	;
	v2876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2869)), 12, 4)))
	if v2876 != 0 {
		goto L461
	} else {
		goto L462
	}
L461:
	;
	v2878 = v2856 + int32(1048644)
	goto L464
L462:
	;
	goto L463
L463:
	;
	goto L457
L464:
	;
	v2881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2878)), 0, 4)))
	v2885 = base.AtomicRmwCmpxchg32(m, v2878, int32(0), v2881, v2881+int32(1))
	if v2881 != v2885 {
		goto L464
	} else {
		goto L466
	}
L465:
	;
	F___wasilibc_futex_wake_wasix(m, v2878, int32(2147483647))
	mBase = m.M
	goto L463
L466:
	;
	goto L465
L467:
	;
	v2902 = F_translog_buffer_flush(m, v2856)
	mBase = m.M
	v2903 = m.ExcPending
	if v2903 != 0 {
		goto L27
	} else {
		goto L470
	}
L468:
	;
	v2904 = v2895
	goto L469
L469:
	;
	v2905 = F___pthread_mutex_unlock(m, v2860)
	mBase = m.M
	v2907 = v2904
	goto L450
L470:
	;
	v2904 = v2902
	goto L469
L471:
	;
	v2908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 4)))
	v2910 = v2908 + int32(1048704)
	v2911 = F___pthread_mutex_lock(m, v2910)
	mBase = m.M
	v2912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2908)), 1048688, 4)))
	v2914 = v2912 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2908)), 1048688, 4))) = v2914
	if v2914 == int32(0) {
		goto L472
	} else {
		goto L473
	}
L472:
	;
	v2919 = v2908 + int32(1048636)
	v2921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2919)), 0, 4)))
	if v2921 == int32(0) {
		goto L476
	} else {
		goto L477
	}
L473:
	;
	goto L474
L474:
	;
	v2945 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 141, 1))))
	v2947 = v2945 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 141, 1))) = uint8(v2947)
	v2949 = F___pthread_mutex_unlock(m, v2910)
	mBase = m.M
	v2950 = int32(27392998)
	v2951 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v2955 = v2951*int32(1048800) + int32(20051232)
	v2956 = F___pthread_mutex_lock(m, v2955)
	mBase = m.M
	v2958 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	if v2958 != v2951 {
		goto L485
	} else {
		goto L486
	}
L475:
	;
	goto L474
L476:
	;
	v2925 = F___private_cond_signal(m, v2919, int32(-1))
	mBase = m.M
	goto L475
L477:
	;
	goto L478
L478:
	;
	v2926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2919)), 12, 4)))
	if v2926 != 0 {
		goto L479
	} else {
		goto L480
	}
L479:
	;
	v2928 = v2908 + int32(1048644)
	goto L482
L480:
	;
	goto L481
L481:
	;
	goto L475
L482:
	;
	v2931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2928)), 0, 4)))
	v2935 = base.AtomicRmwCmpxchg32(m, v2928, int32(0), v2931, v2931+int32(1))
	if v2931 != v2935 {
		goto L482
	} else {
		goto L484
	}
L483:
	;
	F___wasilibc_futex_wake_wasix(m, v2928, int32(2147483647))
	mBase = m.M
	goto L481
L484:
	;
	goto L483
L485:
	;
	v2967 = v2955
	goto L488
L486:
	;
	goto L487
L487:
	;
	v3035 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))))
	v3036 = int32(8192) - v3035
	if base.Ui32(int32(1)) < base.Ui32(v3036) {
		v3088 = v3036
		goto L390
	} else {
		goto L491
	}
L488:
	;
	v2991 = F___pthread_mutex_unlock(m, v2967)
	mBase = m.M
	v2992 = int32(27392998)
	v2993 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v2997 = v2993*int32(1048800) + int32(20051232)
	v2998 = F___pthread_mutex_lock(m, v2997)
	mBase = m.M
	v3000 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	if v2993 != v3000 {
		v2967 = v2997
		goto L488
	} else {
		goto L490
	}
L489:
	;
	goto L487
L490:
	;
	goto L489
L491:
	;
	v3043 = F_translog_page_next(m, int32(27392960), int32(27392968), v34+int32(188))
	mBase = m.M
	v3044 = m.ExcPending
	if v3044 != 0 {
		goto L27
	} else {
		goto L492
	}
L492:
	;
	if v3043 == int32(0) {
		goto L391
	} else {
		goto L493
	}
L493:
	;
	v3079 = int32(0)
	goto L395
L494:
	;
	v3109 = v3092
	goto L496
L495:
	;
	v3109 = int32(0)
	goto L496
L496:
	;
	v3110 = v3109 + v3105
	v3111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 188, 4)))
	if v3111 != 0 {
		goto L497
	} else {
		goto L498
	}
L497:
	;
	v3113 = v2945 + int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 141, 1))) = uint8(v3113)
	goto L499
L498:
	;
	goto L499
L499:
	;
	v3117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
	v3118 = v3117 - v3090
	if base.Ui32(v3088+v3110) < base.Ui32(v3118) {
		v2556 = v3111
		v2557 = int32(0)
		v2558 = v3095
		v2561 = v3088
		v2562 = int32(1)
		v2563 = v3110
		v2572 = v3090
		goto L385
	} else {
		goto L500
	}
L500:
	;
	goto L386
L501:
	;
	if v3146 != 0 {
		v4242 = v2677
		goto L384
	} else {
		goto L502
	}
L502:
	;
	v3149 = v3118 + int32(1)
	if base.Ui32(v3149) < base.Ui32(v3088) {
		goto L504
	} else {
		goto L505
	}
L503:
	;
	if v3165 != 0 {
		goto L508
	} else {
		goto L509
	}
L504:
	;
	v3165 = v3118
	v3166 = v3149
	v3168 = int32(-1)
	v3169 = int32(0)
	v3170 = v3088 & int32(65535)
	goto L503
L505:
	;
	goto L506
L506:
	;
	v3156 = int32(1)
	v3157 = v3118 - v3088 + v3156
	v3159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001938, 0, 2))))
	v3160 = base.I32_div_u_s(v3157, v3159)
	v3162 = v3157 - v3160*v3159
	v3165 = v3162
	v3166 = v3162 + v3156
	v3168 = v3160
	v3169 = v3160
	v3170 = v1603
	goto L503
L507:
	;
	v3200 = int32(3)
	v3201 = v2540 << (uint(v3200) % 32)
	v3216 = int32(0)
	v3217 = v3201 + (v3194 + v1069 + v3195<<(uint(v3200)%32)) + int32(2)
	goto L517
L508:
	;
	v3173 = base.B2i32(base.Ui32(v3166) < base.Ui32(v3170))
	goto L510
L509:
	;
	v3173 = int32(0)
	goto L510
L510:
	;
	if v3173 == int32(0) {
		goto L511
	} else {
		goto L512
	}
L511:
	;
	v3177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 4)))
	v3194 = v3165
	v3195 = v3177
	v3197 = v3168
	v3198 = int32(0)
	v3199 = int32(1)
	goto L507
L512:
	;
	goto L513
L513:
	;
	v3180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 4)))
	if base.Ui32(v3165+v1605+v3180<<(uint(int32(3))%32)) < base.Ui32(v3170) {
		goto L514
	} else {
		goto L515
	}
L514:
	;
	v3194 = v3165
	v3195 = v3180
	v3197 = v3168
	v3198 = int32(0)
	v3199 = int32(1)
	goto L507
L515:
	;
	goto L516
L516:
	;
	v3191 = base.B2i32(v3165+int32(2) == v3170)
	v3194 = v3191
	v3195 = v3180
	v3197 = v3168 + int32(1)
	v3198 = v3165 - v3191
	v3199 = int32(0)
	goto L507
L517:
	;
	v3242 = v3216 + int32(1)
	v3243 = v3217 - v3201
	if base.Ui32(v1603) < base.Ui32(v3243) {
		v3216 = v3242
		v3217 = v3243
		goto L517
	} else {
		goto L519
	}
L518:
	;
	v3251 = F_translog_advance_pointer(m, v3242+v3197-int32(1), v3243, v34+int32(128))
	mBase = m.M
	v3252 = m.ExcPending
	if v3252 != 0 {
		goto L27
	} else {
		goto L520
	}
L519:
	;
	goto L518
L520:
	;
	v3254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v3257 = F___pthread_mutex_unlock(m, v3254+int32(1048704))
	mBase = m.M
	if v3111 == int32(0) {
		goto L522
	} else {
		goto L523
	}
L521:
	;
	if v3304 != 0 {
		v4308 = int32(0)
		v4311 = v2677
		goto L382
	} else {
		goto L542
	}
L522:
	;
	v3304 = v3251
	goto L521
L523:
	;
	goto L524
L524:
	;
	v3260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3111)), 1048688, 4)))
	v3262 = v3260 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3111)), 1048688, 4))) = v3262
	if v3262 == int32(0) {
		goto L525
	} else {
		goto L526
	}
L525:
	;
	v3267 = v3111 + int32(1048636)
	v3269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3267)), 0, 4)))
	if v3269 == int32(0) {
		goto L529
	} else {
		goto L530
	}
L526:
	;
	goto L527
L527:
	;
	if v3251 == int32(0) {
		goto L538
	} else {
		goto L539
	}
L528:
	;
	goto L527
L529:
	;
	v3273 = F___private_cond_signal(m, v3267, int32(-1))
	mBase = m.M
	goto L528
L530:
	;
	goto L531
L531:
	;
	v3274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3267)), 12, 4)))
	if v3274 != 0 {
		goto L532
	} else {
		goto L533
	}
L532:
	;
	v3276 = v3111 + int32(1048644)
	goto L535
L533:
	;
	goto L534
L534:
	;
	goto L528
L535:
	;
	v3279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3276)), 0, 4)))
	v3283 = base.AtomicRmwCmpxchg32(m, v3276, int32(0), v3279, v3279+int32(1))
	if v3279 != v3283 {
		goto L535
	} else {
		goto L537
	}
L536:
	;
	F___wasilibc_futex_wake_wasix(m, v3276, int32(2147483647))
	mBase = m.M
	goto L534
L537:
	;
	goto L536
L538:
	;
	v3296 = F_translog_buffer_flush(m, v3111)
	mBase = m.M
	v3297 = m.ExcPending
	if v3297 != 0 {
		goto L27
	} else {
		goto L541
	}
L539:
	;
	v3298 = int32(1)
	goto L540
L540:
	;
	v3301 = F___pthread_mutex_unlock(m, v3111+int32(1048704))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 188, 4))) = int32(0)
	v3304 = v3298
	goto L521
L541:
	;
	v3298 = v3296
	goto L540
L542:
	;
	v3306 = v34 + int32(176)
	v3308 = v34 + int32(128)
	if base.Ui32(v3088) <= base.Ui32(v3149) {
		goto L545
	} else {
		goto L546
	}
L543:
	;
	if v3169 != 0 {
		goto L572
	} else {
		goto L573
	}
L544:
	;
	v3366 = v34 + int32(12)
	v3372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3366)), 8, 4)))
	v3378 = v3364
	v3379 = v3372
	goto L556
L545:
	;
	v3310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 4)))
	v3311 = int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3310)), 0, 1))) = uint8(v3311)
	v3313 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 4))) = v3310 + v3313
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 176, 8))) = v3129 + int64(1)
	v3319 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 152, 2))))
	v3321 = v3319 + v3313
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 152, 2))) = uint16(v3321)
	v3323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 159, 1))))
	if v3323 == int32(0) {
		goto L548
	} else {
		goto L549
	}
L546:
	;
	goto L547
L547:
	;
	v3334 = int32(1)
	if v3199 != 0 {
		v3421 = v3334
		v3423 = v3334
		goto L543
	} else {
		goto L551
	}
L548:
	;
	v3326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 4)))
	v3327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3326)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3326)), 1048624, 4))) = v3327 + int32(1)
	goto L550
L549:
	;
	goto L550
L550:
	;
	v3363 = v3199
	v3364 = v3088 - int32(1)
	goto L544
L551:
	;
	v3336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3336)), 1, 2))) = uint16(v3198)
	v3338 = int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3336)), 0, 1))) = uint8(v3338)
	v3340 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 4))) = v3336 + v3340
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 176, 8))) = v3129 + int64(3)
	v3346 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 152, 2))))
	v3348 = v3346 + v3340
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 152, 2))) = uint16(v3348)
	v3350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 159, 1))))
	if v3350 == int32(0) {
		goto L552
	} else {
		goto L553
	}
L552:
	;
	v3353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 4)))
	v3354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3353)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3353)), 1048624, 4))) = v3354 + int32(3)
	goto L554
L553:
	;
	goto L554
L554:
	;
	v3363 = int32(1)
	v3364 = v3198 & int32(65535)
	goto L544
L555:
	;
	v3421 = int32(0)
	v3423 = v3363
	goto L543
L556:
	;
	v3382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3366)), 16, 4)))
	v3385 = v3382 + v3379<<(uint(int32(3))%32)
	v3386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3385)), 0, 4)))
	v3387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3385)), 4, 4)))
	if base.Ui32(v3378) < base.Ui32(v3387) {
		goto L559
	} else {
		goto L560
	}
L557:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3366)), 8, 4))) = v3396
	v3405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3306)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3306)), 0, 8))) = v3405 + base.I64_extend_i32_u(v3364)
	v3409 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3308)), 24, 2))))
	v3410 = v3409 + v3364
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3308)), 24, 2))) = uint16(v3410)
	v3412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3308)), 31, 1))))
	if v3412 == int32(0) {
		goto L569
	} else {
		goto L570
	}
L558:
	;
	if v3395 != 0 {
		goto L562
	} else {
		goto L563
	}
L559:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3385)), 0, 4))) = v3378 + v3386
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3385)), 4, 4))) = v3387 - v3378
	v3395 = v3378
	v3396 = v3379
	goto L558
L560:
	;
	goto L561
L561:
	;
	v3395 = v3387
	v3396 = v3379 + int32(1)
	goto L558
L562:
	;
	if v3395 != 0 {
		goto L565
	} else {
		goto L566
	}
L563:
	;
	v3403 = v3378
	goto L564
L564:
	;
	if v3403 != 0 {
		v3378 = v3403
		v3379 = v3396
		goto L556
	} else {
		goto L568
	}
L565:
	;
	v3397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3308)), 16, 4)))
	base.MemoryCopy(m, v3397, v3386, v3395)
	goto L567
L566:
	;
	goto L567
L567:
	;
	v3399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3308)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3308)), 16, 4))) = v3399 + v3395
	v3403 = v3378 - v3395
	goto L564
L568:
	;
	goto L557
L569:
	;
	v3415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3308)), 20, 4)))
	v3416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3415)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3415)), 1048624, 4))) = v3416 + v3364
	goto L571
L570:
	;
	goto L571
L571:
	;
	goto L555
L572:
	;
	v3437 = v3169
	goto L575
L573:
	;
	goto L574
L574:
	;
	if v3423 == int32(0) {
		goto L580
	} else {
		goto L581
	}
L575:
	;
	v3461 = F_translog_write_variable_record_chunk2_page(m, v34+int32(12), v34+int32(176), v34+int32(128))
	mBase = m.M
	v3462 = m.ExcPending
	if v3462 != 0 {
		goto L27
	} else {
		goto L577
	}
L576:
	;
	goto L574
L577:
	;
	if v3461 != 0 {
		goto L383
	} else {
		goto L578
	}
L578:
	;
	v3464 = v3437 - int32(1)
	if v3464 != 0 {
		v3437 = v3464
		goto L575
	} else {
		goto L579
	}
L579:
	;
	goto L576
L580:
	;
	v3506 = F_translog_write_variable_record_chunk3_page(m, v34+int32(12), v3198&int32(65535), v34+int32(176), v34+int32(128))
	mBase = m.M
	v3507 = m.ExcPending
	if v3507 != 0 {
		goto L27
	} else {
		goto L583
	}
L581:
	;
	goto L582
L582:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 69, 2))) = uint16(v41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 68, 1))) = uint8(v2)
	v3510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
	switch v1069 - int32(6) {
	case 0:
		goto L589
	default:
		goto L585
	case 2:
		goto L588
	case 3:
		goto L587
	case 4:
		goto L586
	}
L583:
	;
	if v3506 != 0 {
		goto L383
	} else {
		goto L584
	}
L584:
	;
	goto L582
L585:
	;
	v3526 = int32(2)
	v3530 = v34 + int32(68) + v1069
	v3534 = int32(0)
	v3541 = v3534
	v3542 = v3242
	v3543 = v3421
	v3552 = v3534
	goto L590
L586:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v3510
	v3524 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 71, 1))) = uint8(v3524)
	goto L585
L587:
	;
	v3517 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 71, 1))) = uint8(v3517)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 2))) = uint16(v3510)
	v3521 = int32(base.Ui32(v3510) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 74, 1))) = uint8(v3521)
	goto L585
L588:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 2))) = uint16(v3510)
	v3515 = int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 71, 1))) = uint8(v3515)
	goto L585
L589:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 71, 1))) = uint8(v3510)
	goto L585
L590:
	;
	if v3543&int32(1) != 0 {
		goto L592
	} else {
		goto L593
	}
L591:
	;
	v4082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 4)))
	v4084 = v4082 + int32(1048704)
	v4085 = F___pthread_mutex_lock(m, v4084)
	mBase = m.M
	v4086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4082)), 1048688, 4)))
	v4088 = v4086 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4082)), 1048688, 4))) = v4088
	if v4088 == int32(0) {
		goto L685
	} else {
		goto L686
	}
L592:
	;
	if v3541&int32(1) != 0 {
		goto L618
	} else {
		goto L619
	}
L593:
	;
	v3569 = m.G0
	v3571 = v3569 - int32(16)
	m.G0 = v3571
	v3576 = v34 + int32(128)
	v3579 = F_translog_page_next(m, v34+int32(176), v3576, v3571+int32(12))
	mBase = m.M
	v3580 = m.ExcPending
	if v3580 != 0 {
		goto L27
	} else {
		goto L594
	}
L594:
	;
	v3581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3571)), 12, 4)))
	if v3581 == int32(0) {
		goto L596
	} else {
		goto L597
	}
L595:
	;
	m.G0 = v3571 + int32(16)
	if v3631 == int32(0) {
		goto L592
	} else {
		goto L616
	}
L596:
	;
	v3631 = v3579
	goto L595
L597:
	;
	goto L598
L598:
	;
	v3585 = v3581 + int32(1048704)
	v3586 = F___pthread_mutex_lock(m, v3585)
	mBase = m.M
	v3587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 1048688, 4)))
	v3589 = v3587 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 1048688, 4))) = v3589
	if v3589 == int32(0) {
		goto L599
	} else {
		goto L600
	}
L599:
	;
	v3594 = v3581 + int32(1048636)
	v3596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3594)), 0, 4)))
	if v3596 == int32(0) {
		goto L603
	} else {
		goto L604
	}
L600:
	;
	goto L601
L601:
	;
	v3620 = int32(1)
	v3621 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3576)), 13, 1))))
	v3623 = v3621 + v3620
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3576)), 13, 1))) = uint8(v3623)
	if v3579 == int32(0) {
		goto L612
	} else {
		goto L613
	}
L602:
	;
	goto L601
L603:
	;
	v3600 = F___private_cond_signal(m, v3594, int32(-1))
	mBase = m.M
	goto L602
L604:
	;
	goto L605
L605:
	;
	v3601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3594)), 12, 4)))
	if v3601 != 0 {
		goto L606
	} else {
		goto L607
	}
L606:
	;
	v3603 = v3581 + int32(1048644)
	goto L609
L607:
	;
	goto L608
L608:
	;
	goto L602
L609:
	;
	v3606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3603)), 0, 4)))
	v3610 = base.AtomicRmwCmpxchg32(m, v3603, int32(0), v3606, v3606+int32(1))
	if v3606 != v3610 {
		goto L609
	} else {
		goto L611
	}
L610:
	;
	F___wasilibc_futex_wake_wasix(m, v3603, int32(2147483647))
	mBase = m.M
	goto L608
L611:
	;
	goto L610
L612:
	;
	v3627 = F_translog_buffer_flush(m, v3581)
	mBase = m.M
	v3628 = m.ExcPending
	if v3628 != 0 {
		goto L27
	} else {
		goto L615
	}
L613:
	;
	v3629 = v3620
	goto L614
L614:
	;
	v3630 = F___pthread_mutex_unlock(m, v3585)
	mBase = m.M
	v3631 = v3629
	goto L595
L615:
	;
	v3629 = v3627
	goto L614
L616:
	;
	v4308 = int32(1)
	v4311 = v2677
	goto L382
L617:
	;
	v3696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 4)))
	v3697 = v3696 - v3552
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3530)), 0, 2))) = uint16(v3697)
	if base.Ui32(v2540) < base.Ui32(v3697) {
		goto L632
	} else {
		goto L633
	}
L618:
	;
	v3647 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 176, 8)))
	v3695 = v3647
	goto L617
L619:
	;
	goto L620
L620:
	;
	v3650 = int32(27392998)
	v3651 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v3655 = v3651*int32(1048800) + int32(20051232)
	v3656 = F___pthread_mutex_lock(m, v3655)
	mBase = m.M
	v3658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	if v3658 != v3651 {
		goto L622
	} else {
		goto L623
	}
L621:
	;
	v3675 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v3675
	v3678 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393344, 0, 1))) = uint8(v3678)
	v3680 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3254)), 1048576, 8))) = v3680
	v3682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 12, 4)))
	if v3682 == v3678 {
		goto L628
	} else {
		goto L629
	}
L622:
	;
	v3661 = v3655
	goto L625
L623:
	;
	goto L624
L624:
	;
	goto L621
L625:
	;
	v3662 = F___pthread_mutex_unlock(m, v3661)
	mBase = m.M
	v3663 = int32(27392998)
	v3664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v3668 = v3664*int32(1048800) + int32(20051232)
	v3669 = F___pthread_mutex_lock(m, v3668)
	mBase = m.M
	v3671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	if v3664 != v3671 {
		v3661 = v3668
		goto L625
	} else {
		goto L627
	}
L626:
	;
	goto L624
L627:
	;
	goto L626
L628:
	;
	v3690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v3693 = F___pthread_mutex_unlock(m, v3690+int32(1048704))
	mBase = m.M
	v3695 = v3675
	goto L617
L629:
	;
	v3685 = m.T0[v3682].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v2, l2, l3, l0, l8)
	mBase = m.M
	v3686 = m.ExcPending
	if v3686 != 0 {
		goto L27
	} else {
		goto L630
	}
L630:
	;
	if v3685 == int32(0) {
		goto L628
	} else {
		goto L631
	}
L631:
	;
	v4242 = v2677
	goto L384
L632:
	;
	v3700 = v2540
	goto L634
L633:
	;
	v3700 = v3697
	goto L634
L634:
	;
	v3702 = v3700 << (uint(int32(3)) % 32)
	if v3542 == int32(1) {
		goto L635
	} else {
		goto L636
	}
L635:
	;
	v3708 = v3194 + v3526 + v3702
	goto L637
L636:
	;
	v3708 = v3702 | int32(2)
	goto L637
L637:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3530-v3526)), 0, 2))) = uint16(v3708)
	v3710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 4)))
	if v1605 != 0 {
		goto L638
	} else {
		goto L639
	}
L638:
	;
	base.MemoryCopy(m, v3710, v34+int32(68), v1605)
	goto L640
L639:
	;
	goto L640
L640:
	;
	v3714 = v3710 + v1605
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 4))) = v3714
	v3716 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 152, 2))))
	v3717 = v3716 + v1605
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 152, 2))) = uint16(v3717)
	v3719 = v3695 + base.I64_extend_i32_u(v1605)
	v3720 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 159, 1))))
	if v3720 == int32(0) {
		goto L644
	} else {
		goto L645
	}
L641:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 176, 8))) = v3993
	if v3194 == int32(0) {
		goto L664
	} else {
		goto L665
	}
L642:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 4))) = v3950
	v3976 = v3717 + v3702
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 152, 2))) = uint16(v3976)
	v3993 = v3958
	v3994 = v3974
	goto L641
L643:
	;
	v3885 = v3552 << (uint(int32(4)) % 32)
	v3887 = v3714
	v3890 = v3700
	v3895 = v3719
	goto L660
L644:
	;
	v3723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 4)))
	v3724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3723)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3723)), 1048624, 4))) = v3724 + v1605
	v3727 = v3700 + v3552
	if base.Ui32(v3552) < base.Ui32(v3727) {
		goto L643
	} else {
		goto L647
	}
L645:
	;
	goto L646
L646:
	;
	v3729 = v3700 + v3552
	if base.Ui32(v3729) <= base.Ui32(v3552) {
		goto L648
	} else {
		goto L649
	}
L647:
	;
	v3993 = v3719
	v3994 = v3727
	goto L641
L648:
	;
	v3993 = v3719
	v3994 = v3729
	goto L641
L649:
	;
	goto L650
L650:
	;
	if v3700&int32(1) != 0 {
		goto L651
	} else {
		goto L652
	}
L651:
	;
	v3733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4)))
	v3736 = v3733 + v3552<<(uint(int32(4))%32)
	v3737 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3736)), 0, 8)))
	v3738 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3736)), 8, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3714)), 7, 1))) = uint8(v3738)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3714)), 3, 4))) = uint32(v3737)
	v3742 = int64(base.Ui64(v3737) >> (uint(int64(48)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3714)), 2, 1))) = uint8(v3742)
	v3745 = int64(base.Ui64(v3737) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3714)), 0, 2))) = uint16(v3745)
	v3754 = v3714 + int32(8)
	v3755 = v3719 + int64(8)
	v3757 = v3552 + int32(1)
	goto L653
L652:
	;
	v3754 = v3714
	v3755 = v3719
	v3757 = v3552
	goto L653
L653:
	;
	if v3700 != int32(1) {
		goto L654
	} else {
		goto L655
	}
L654:
	;
	v3769 = v3757 << (uint(int32(4)) % 32)
	v3771 = v3754
	v3774 = v3757 - v3552 - v3700
	v3779 = v3755
	goto L657
L655:
	;
	v3854 = v3754
	v3862 = v3755
	goto L656
L656:
	;
	v3950 = v3854
	v3958 = v3862
	v3974 = v3729
	goto L642
L657:
	;
	v3795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4)))
	v3796 = v3795 + v3769
	v3797 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3796)), 0, 8)))
	v3800 = int32(8)
	v3802 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3796+v3800)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3771+int32(7))), 0, 1))) = uint8(v3802)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3771+int32(3))), 0, 4))) = uint32(v3797)
	v3807 = int32(2)
	v3809 = int64(48)
	v3810 = int64(base.Ui64(v3797) >> (uint(v3809) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3771+v3807)), 0, 1))) = uint8(v3810)
	v3812 = int64(32)
	v3813 = int64(base.Ui64(v3797) >> (uint(v3812) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3771)), 0, 2))) = uint16(v3813)
	v3815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4)))
	v3816 = v3815 + v3769
	v3817 = int32(16)
	v3819 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3816+v3817)), 0, 8)))
	v3824 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3816+int32(24))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3771+int32(15))), 0, 1))) = uint8(v3824)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3771+int32(11))), 0, 4))) = uint32(v3819)
	v3832 = int64(base.Ui64(v3819) >> (uint(v3809) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3771+int32(10))), 0, 1))) = uint8(v3832)
	v3837 = int64(base.Ui64(v3819) >> (uint(v3812) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3771+v3800)), 0, 2))) = uint16(v3837)
	v3842 = v3779 + int64(16)
	v3844 = v3771 + v3817
	v3846 = v3774 + v3807
	if v3846 != 0 {
		v3769 = v3769 + int32(32)
		v3771 = v3844
		v3774 = v3846
		v3779 = v3842
		goto L657
	} else {
		goto L659
	}
L658:
	;
	v3854 = v3844
	v3862 = v3842
	goto L656
L659:
	;
	goto L658
L660:
	;
	v3911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4)))
	v3912 = v3911 + v3885
	v3913 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3912)), 0, 8)))
	v3916 = int32(8)
	v3918 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3912+v3916)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3887+int32(7))), 0, 1))) = uint8(v3918)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3887+int32(3))), 0, 4))) = uint32(v3913)
	v3926 = int64(base.Ui64(v3913) >> (uint(int64(48)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3887+int32(2))), 0, 1))) = uint8(v3926)
	v3929 = int64(base.Ui64(v3913) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3887)), 0, 2))) = uint16(v3929)
	v3931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3723)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3723)), 1048624, 4))) = v3931 + v3916
	v3936 = v3887 + v3916
	v3940 = v3895 + int64(8)
	v3942 = v3890 - int32(1)
	if v3942 != 0 {
		v3885 = v3885 + int32(16)
		v3887 = v3936
		v3890 = v3942
		v3895 = v3940
		goto L660
	} else {
		goto L662
	}
L661:
	;
	v3950 = v3936
	v3958 = v3940
	v3974 = v3727
	goto L642
L662:
	;
	goto L661
L663:
	;
	goto L591
L664:
	;
	v4073 = int32(63)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 68, 1))) = uint8(v4073)
	v4075 = int32(1)
	v4078 = v3542 - v4075
	if v4078 != 0 {
		v3541 = v4075
		v3542 = v4078
		v3543 = int32(0)
		v3552 = v3994
		goto L590
	} else {
		goto L684
	}
L665:
	;
	if v3542 != int32(1) {
		goto L664
	} else {
		goto L666
	}
L666:
	;
	v4015 = v34 + int32(176)
	v4017 = v34 + int32(128)
	v4019 = v34 + int32(12)
	v4025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4019)), 8, 4)))
	v4031 = v3194
	v4032 = v4025
	goto L668
L667:
	;
	goto L663
L668:
	;
	v4035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4019)), 16, 4)))
	v4038 = v4035 + v4032<<(uint(int32(3))%32)
	v4039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4038)), 0, 4)))
	v4040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4038)), 4, 4)))
	if base.Ui32(v4031) < base.Ui32(v4040) {
		goto L671
	} else {
		goto L672
	}
L669:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4019)), 8, 4))) = v4049
	v4058 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4015)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4015)), 0, 8))) = v4058 + base.I64_extend_i32_u(v3194)
	v4062 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4017)), 24, 2))))
	v4063 = v4062 + v3194
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4017)), 24, 2))) = uint16(v4063)
	v4065 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4017)), 31, 1))))
	if v4065 == int32(0) {
		goto L681
	} else {
		goto L682
	}
L670:
	;
	if v4048 != 0 {
		goto L674
	} else {
		goto L675
	}
L671:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4038)), 0, 4))) = v4031 + v4039
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4038)), 4, 4))) = v4040 - v4031
	v4048 = v4031
	v4049 = v4032
	goto L670
L672:
	;
	goto L673
L673:
	;
	v4048 = v4040
	v4049 = v4032 + int32(1)
	goto L670
L674:
	;
	if v4048 != 0 {
		goto L677
	} else {
		goto L678
	}
L675:
	;
	v4056 = v4031
	goto L676
L676:
	;
	if v4056 != 0 {
		v4031 = v4056
		v4032 = v4049
		goto L668
	} else {
		goto L680
	}
L677:
	;
	v4050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4017)), 16, 4)))
	base.MemoryCopy(m, v4050, v4039, v4048)
	goto L679
L678:
	;
	goto L679
L679:
	;
	v4052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4017)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4017)), 16, 4))) = v4052 + v4048
	v4056 = v4031 - v4048
	goto L676
L680:
	;
	goto L669
L681:
	;
	v4068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4017)), 20, 4)))
	v4069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4068)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4068)), 1048624, 4))) = v4069 + v3194
	goto L683
L682:
	;
	goto L683
L683:
	;
	goto L667
L684:
	;
	goto L663
L685:
	;
	v4093 = v4082 + int32(1048636)
	v4095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4093)), 0, 4)))
	if v4095 == int32(0) {
		goto L689
	} else {
		goto L690
	}
L686:
	;
	goto L687
L687:
	;
	v4119 = int32(1)
	v4120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 141, 1))))
	v4122 = v4120 + v4119
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 141, 1))) = uint8(v4122)
	v4124 = F___pthread_mutex_unlock(m, v4084)
	mBase = m.M
	v4125 = int32(0)
	v4126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v4131 = F_translog_set_lsn_for_files(m, v1612, base.I32_wrap_i64(int64(base.Ui64(v4126)>>(uint(int64(32))%64))), v4126, v4125)
	mBase = m.M
	v4132 = m.ExcPending
	if v4132 != 0 {
		goto L27
	} else {
		goto L698
	}
L688:
	;
	goto L687
L689:
	;
	v4099 = F___private_cond_signal(m, v4093, int32(-1))
	mBase = m.M
	goto L688
L690:
	;
	goto L691
L691:
	;
	v4100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4093)), 12, 4)))
	if v4100 != 0 {
		goto L692
	} else {
		goto L693
	}
L692:
	;
	v4102 = v4082 + int32(1048644)
	goto L695
L693:
	;
	goto L694
L694:
	;
	goto L688
L695:
	;
	v4105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4102)), 0, 4)))
	v4109 = base.AtomicRmwCmpxchg32(m, v4102, int32(0), v4105, v4105+int32(1))
	if v4105 != v4109 {
		goto L695
	} else {
		goto L697
	}
L696:
	;
	F___wasilibc_futex_wake_wasix(m, v4102, int32(2147483647))
	mBase = m.M
	goto L694
L697:
	;
	goto L696
L698:
	;
	if v4131 != 0 {
		v4308 = v4119
		v4311 = v2677
		goto L382
	} else {
		goto L699
	}
L699:
	;
	v4135 = F___pthread_mutex_lock(m, int32(27393244))
	mBase = m.M
	v4137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 0, 4)))
	v4139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393276, 0, 4)))
	v4145 = v4137
	v4146 = int32(0)
	goto L701
L700:
	;
	v4185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4183)), 4, 4)))
	v4187 = v4185 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4183)), 4, 4))) = v4187
	if v4187 == int32(0) {
		goto L705
	} else {
		goto L706
	}
L701:
	;
	v4176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4145)), 0, 4)))
	if v4176 == v1612 {
		v4183 = v4145
		v4184 = v4146
		goto L700
	} else {
		goto L703
	}
L702:
	;
	v4183 = v4137 + v4139<<(uint(int32(3))%32) - int32(8)
	v4184 = v4139
	goto L700
L703:
	;
	v4181 = v4146 + int32(1)
	if v4139 != v4181 {
		v4145 = v4145 + int32(8)
		v4146 = v4181
		goto L701
	} else {
		goto L704
	}
L704:
	;
	goto L702
L705:
	;
	v4191 = int32(27393272)
	v4194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 4, 4)))
	v4196 = v4194 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 4, 4))) = v4196
	v4199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 16, 4)))
	v4200 = (v4196 - v4184) * v4199
	if v4200 != 0 {
		goto L709
	} else {
		goto L710
	}
L706:
	;
	goto L707
L707:
	;
	v4208 = F___pthread_mutex_unlock(m, int32(27393244))
	mBase = m.M
	F_delete_dynamic(m, v34+int32(80))
	mBase = m.M
	v4212 = m.ExcPending
	if v4212 != 0 {
		goto L27
	} else {
		goto L712
	}
L708:
	;
	goto L707
L709:
	;
	v4201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 0, 4)))
	v4203 = v4201 + v4184*v4199
	base.MemoryCopy(m, v4203, v4203+v4199, v4200)
	goto L711
L710:
	;
	goto L711
L711:
	;
	goto L708
L712:
	;
	v4718 = v4125
	goto L1
L713:
	;
	v4317 = v34 + int32(128)
	v4323 = int32(27392998)
	v4324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v4328 = v4324*int32(1048800) + int32(20051232)
	v4329 = F___pthread_mutex_lock(m, v4328)
	mBase = m.M
	v4331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	if v4331 != v4324 {
		goto L717
	} else {
		goto L718
	}
L714:
	;
	goto L715
L715:
	;
	v4418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 188, 4)))
	if v4418 != 0 {
		goto L735
	} else {
		goto L736
	}
L716:
	;
	goto L715
L717:
	;
	v4335 = v4328
	goto L720
L718:
	;
	goto L719
L719:
	;
	v4357 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393344, 0, 1))) = uint8(v4357)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001912, 0, 4))) = int32(67108864)
	v4362 = int32(18999328)
	v4366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999328, 0, 4)))
	if v4366 != int32(3) {
		goto L723
	} else {
		goto L724
	}
L720:
	;
	v4339 = F___pthread_mutex_unlock(m, v4335)
	mBase = m.M
	v4340 = int32(27392998)
	v4341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v4345 = v4341*int32(1048800) + int32(20051232)
	v4346 = F___pthread_mutex_lock(m, v4345)
	mBase = m.M
	v4348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	if v4341 != v4348 {
		v4335 = v4345
		goto L720
	} else {
		goto L722
	}
L721:
	;
	goto L719
L722:
	;
	goto L721
L723:
	;
	v4369 = int32(2)
	goto L725
L724:
	;
	v4369 = int32(0)
	goto L725
L725:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999328, 0, 4))) = v4369
	v4372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v4375 = F___pthread_mutex_unlock(m, v4372+int32(1048704))
	mBase = m.M
	v4376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4317)), 13, 1))))
	v4377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4317)), 12, 1))))
	if base.Ui32(v4376) < base.Ui32(v4377) {
		goto L726
	} else {
		goto L727
	}
L726:
	;
	v4384 = v4317 + v4376<<(uint(int32(2))%32)
	v4385 = v4376
	goto L729
L727:
	;
	goto L728
L728:
	;
	v4416 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4317)), 12, 2))) = uint16(v4416)
	goto L716
L729:
	;
	v4388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4384)), 0, 4)))
	v4390 = v4388 + int32(1048704)
	v4391 = F___pthread_mutex_lock(m, v4390)
	mBase = m.M
	v4392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4388)), 1048688, 4)))
	v4394 = v4392 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4388)), 1048688, 4))) = v4394
	if v4394 == int32(0) {
		goto L731
	} else {
		goto L732
	}
L730:
	;
	goto L728
L731:
	;
	v4400 = F_pthread_cond_broadcast(m, v4388+int32(1048636))
	mBase = m.M
	goto L733
L732:
	;
	goto L733
L733:
	;
	v4401 = F___pthread_mutex_unlock(m, v4390)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4384)), 0, 4))) = int32(0)
	v4407 = v4385 + int32(1)
	v4408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4317)), 12, 1))))
	if base.Ui32(v4407) < base.Ui32(v4408) {
		v4384 = v4384 + int32(4)
		v4385 = v4407
		goto L729
	} else {
		goto L734
	}
L734:
	;
	goto L730
L735:
	;
	if v4311 == int32(0) {
		goto L738
	} else {
		goto L739
	}
L736:
	;
	goto L737
L737:
	;
	v4460 = F___pthread_mutex_lock(m, int32(27393244))
	mBase = m.M
	v4463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 0, 4)))
	v4465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393276, 0, 4)))
	v4476 = int32(0)
	v4478 = v4463
	goto L756
L738:
	;
	if v4308 != 0 {
		goto L751
	} else {
		goto L752
	}
L739:
	;
	v4421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4418)), 1048688, 4)))
	v4423 = v4421 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4418)), 1048688, 4))) = v4423
	if v4423 != 0 {
		goto L738
	} else {
		goto L740
	}
L740:
	;
	v4426 = v4418 + int32(1048636)
	v4428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4426)), 0, 4)))
	if v4428 == int32(0) {
		goto L742
	} else {
		goto L743
	}
L741:
	;
	goto L738
L742:
	;
	v4432 = F___private_cond_signal(m, v4426, int32(-1))
	mBase = m.M
	goto L741
L743:
	;
	goto L744
L744:
	;
	v4433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4426)), 12, 4)))
	if v4433 != 0 {
		goto L745
	} else {
		goto L746
	}
L745:
	;
	v4435 = v4418 + int32(1048644)
	goto L748
L746:
	;
	goto L747
L747:
	;
	goto L741
L748:
	;
	v4438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4435)), 0, 4)))
	v4442 = base.AtomicRmwCmpxchg32(m, v4435, int32(0), v4438, v4438+int32(1))
	if v4438 != v4442 {
		goto L748
	} else {
		goto L750
	}
L749:
	;
	F___wasilibc_futex_wake_wasix(m, v4435, int32(2147483647))
	mBase = m.M
	goto L747
L750:
	;
	goto L749
L751:
	;
	v4453 = F_translog_buffer_flush(m, v4418)
	mBase = m.M
	v4454 = m.ExcPending
	if v4454 != 0 {
		goto L27
	} else {
		goto L754
	}
L752:
	;
	goto L753
L753:
	;
	v4457 = F___pthread_mutex_unlock(m, v4418+int32(1048704))
	mBase = m.M
	goto L737
L754:
	;
	goto L753
L755:
	;
	v4511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4510)), 4, 4)))
	v4513 = v4511 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4510)), 4, 4))) = v4513
	if v4513 == int32(0) {
		goto L760
	} else {
		goto L761
	}
L756:
	;
	v4502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4478)), 0, 4)))
	if v4502 == v1612 {
		v4509 = v4476
		v4510 = v4478
		goto L755
	} else {
		goto L758
	}
L757:
	;
	v4509 = v4465
	v4510 = v4463 + v4465<<(uint(int32(3))%32) - int32(8)
	goto L755
L758:
	;
	v4507 = v4476 + int32(1)
	if v4465 != v4507 {
		v4476 = v4507
		v4478 = v4478 + int32(8)
		goto L756
	} else {
		goto L759
	}
L759:
	;
	goto L757
L760:
	;
	v4517 = int32(27393272)
	v4520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 4, 4)))
	v4522 = v4520 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 4, 4))) = v4522
	v4525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 16, 4)))
	v4526 = (v4522 - v4509) * v4525
	if v4526 != 0 {
		goto L764
	} else {
		goto L765
	}
L761:
	;
	goto L762
L762:
	;
	v4534 = F___pthread_mutex_unlock(m, int32(27393244))
	mBase = m.M
	F_delete_dynamic(m, v34+int32(80))
	mBase = m.M
	v4538 = m.ExcPending
	if v4538 != 0 {
		goto L27
	} else {
		goto L767
	}
L763:
	;
	goto L762
L764:
	;
	v4527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393272, 0, 4)))
	v4529 = v4527 + v4509*v4525
	base.MemoryCopy(m, v4529, v4529+v4525, v4526)
	goto L766
L765:
	;
	goto L766
L766:
	;
	goto L763
L767:
	;
	v4718 = int32(1)
	goto L1
L768:
	;
	v4718 = v36
	goto L1
L769:
	;
	v4590 = v4583
	goto L772
L770:
	;
	goto L771
L771:
	;
	v4612 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393344, 0, 1))) = uint8(v4612)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001912, 0, 4))) = int32(67108864)
	v4617 = int32(18999328)
	v4621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999328, 0, 4)))
	if v4621 != int32(3) {
		goto L775
	} else {
		goto L776
	}
L772:
	;
	v4594 = F___pthread_mutex_unlock(m, v4590)
	mBase = m.M
	v4595 = int32(27392998)
	v4596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v4600 = v4596*int32(1048800) + int32(20051232)
	v4601 = F___pthread_mutex_lock(m, v4600)
	mBase = m.M
	v4603 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	if v4596 != v4603 {
		v4590 = v4600
		goto L772
	} else {
		goto L774
	}
L773:
	;
	goto L771
L774:
	;
	goto L773
L775:
	;
	v4624 = int32(2)
	goto L777
L776:
	;
	v4624 = int32(0)
	goto L777
L777:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999328, 0, 4))) = v4624
	v4627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v4630 = F___pthread_mutex_unlock(m, v4627+int32(1048704))
	mBase = m.M
	v4631 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4572)), 13, 1))))
	v4632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4572)), 12, 1))))
	if base.Ui32(v4631) < base.Ui32(v4632) {
		goto L778
	} else {
		goto L779
	}
L778:
	;
	v4639 = v4572 + v4631<<(uint(int32(2))%32)
	v4640 = v4631
	goto L781
L779:
	;
	goto L780
L780:
	;
	v4671 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4572)), 12, 2))) = uint16(v4671)
	goto L768
L781:
	;
	v4643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4639)), 0, 4)))
	v4645 = v4643 + int32(1048704)
	v4646 = F___pthread_mutex_lock(m, v4645)
	mBase = m.M
	v4647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4643)), 1048688, 4)))
	v4649 = v4647 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4643)), 1048688, 4))) = v4649
	if v4649 == int32(0) {
		goto L783
	} else {
		goto L784
	}
L782:
	;
	goto L780
L783:
	;
	v4655 = F_pthread_cond_broadcast(m, v4643+int32(1048636))
	mBase = m.M
	goto L785
L784:
	;
	goto L785
L785:
	;
	v4656 = F___pthread_mutex_unlock(m, v4645)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4639)), 0, 4))) = int32(0)
	v4662 = v4640 + int32(1)
	v4663 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4572)), 12, 1))))
	if base.Ui32(v4662) < base.Ui32(v4663) {
		v4639 = v4639 + int32(4)
		v4640 = v4662
		goto L781
	} else {
		goto L786
	}
L786:
	;
	goto L782
}
