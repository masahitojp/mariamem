package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_PemToDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v120 int32
	_ = v120
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v293 int32
	_ = v293
	var v310 int32
	_ = v310
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v364 int32
	_ = v364
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v410 int32
	_ = v410
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v451 int32
	_ = v451
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v527 int32
	_ = v527
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v557 int32
	_ = v557
	var v564 int32
	_ = v564
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v625 int32
	_ = v625
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v688 int32
	_ = v688
	var v697 int32
	_ = v697
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v717 int32
	_ = v717
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v725 int32
	_ = v725
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v741 int32
	_ = v741
	var v748 int32
	_ = v748
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v766 int32
	_ = v766
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v779 int32
	_ = v779
	var v785 int32
	_ = v785
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v794 int32
	_ = v794
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v811 int32
	_ = v811
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v841 int32
	_ = v841
	var v848 int32
	_ = v848
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v866 int32
	_ = v866
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v893 int32
	_ = v893
	var v903 int32
	_ = v903
	var v907 int32
	_ = v907
	var v916 int32
	_ = v916
	var v937 int32
	_ = v937
	var v939 int32
	_ = v939
	var v942 int32
	_ = v942
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v959 int32
	_ = v959
	var v962 int32
	_ = v962
	var v964 int32
	_ = v964
	var v967 int32
	_ = v967
	var v970 int32
	_ = v970
	var v978 int32
	_ = v978
	var v985 int32
	_ = v985
	var v988 int32
	_ = v988
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v997 int32
	_ = v997
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1016 int32
	_ = v1016
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1036 int32
	_ = v1036
	var v1046 int32
	_ = v1046
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1054 int32
	_ = v1054
	var v1065 int32
	_ = v1065
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1087 int32
	_ = v1087
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1108 int32
	_ = v1108
	var v1112 int32
	_ = v1112
	var v1117 int32
	_ = v1117
	var v1124 int32
	_ = v1124
	var v1128 int32
	_ = v1128
	var v1132 int32
	_ = v1132
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1148 int32
	_ = v1148
	var v1154 int32
	_ = v1154
	var v1157 int32
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1174 int32
	_ = v1174
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1194 int32
	_ = v1194
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1203 int32
	_ = v1203
	var v1209 int32
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1214 int32
	_ = v1214
	var v1227 int32
	_ = v1227
	var v1230 int32
	_ = v1230
	var v1233 int32
	_ = v1233
	var v1235 int32
	_ = v1235
	var v1238 int32
	_ = v1238
	var v1239 int32
	_ = v1239
	var v1251 int32
	_ = v1251
	var v1254 int32
	_ = v1254
	var v1256 int32
	_ = v1256
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1262 int32
	_ = v1262
	var v1268 int32
	_ = v1268
	var v1272 int32
	_ = v1272
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1288 int32
	_ = v1288
	var v1290 int32
	_ = v1290
	var v1296 int32
	_ = v1296
	var v1299 int32
	_ = v1299
	var v1301 int32
	_ = v1301
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1316 int32
	_ = v1316
	var v1321 int32
	_ = v1321
	var v1324 int32
	_ = v1324
	var v1327 int32
	_ = v1327
	var v1328 int32
	_ = v1328
	var v1329 int32
	_ = v1329
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1338 int32
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1345 int32
	_ = v1345
	var v1351 int32
	_ = v1351
	var v1353 int32
	_ = v1353
	var v1356 int32
	_ = v1356
	var v1369 int32
	_ = v1369
	var v1372 int32
	_ = v1372
	var v1375 int32
	_ = v1375
	var v1377 int32
	_ = v1377
	var v1380 int32
	_ = v1380
	var v1383 int32
	_ = v1383
	var v1393 int32
	_ = v1393
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1399 int32
	_ = v1399
	var v1405 int32
	_ = v1405
	var v1409 int32
	_ = v1409
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1425 int32
	_ = v1425
	var v1427 int32
	_ = v1427
	var v1433 int32
	_ = v1433
	var v1436 int32
	_ = v1436
	var v1438 int32
	_ = v1438
	var v1450 int32
	_ = v1450
	var v1451 int32
	_ = v1451
	var v1453 int32
	_ = v1453
	var v1458 int32
	_ = v1458
	var v1461 int32
	_ = v1461
	var v1464 int32
	_ = v1464
	var v1465 int32
	_ = v1465
	var v1466 int32
	_ = v1466
	var v1473 int32
	_ = v1473
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1482 int32
	_ = v1482
	var v1488 int32
	_ = v1488
	var v1490 int32
	_ = v1490
	var v1493 int32
	_ = v1493
	var v1506 int32
	_ = v1506
	var v1509 int32
	_ = v1509
	var v1512 int32
	_ = v1512
	var v1514 int32
	_ = v1514
	var v1517 int32
	_ = v1517
	var v1521 int32
	_ = v1521
	var v1530 int32
	_ = v1530
	var v1533 int32
	_ = v1533
	var v1534 int32
	_ = v1534
	var v1536 int32
	_ = v1536
	var v1542 int32
	_ = v1542
	var v1546 int32
	_ = v1546
	var v1557 int32
	_ = v1557
	var v1558 int32
	_ = v1558
	var v1562 int32
	_ = v1562
	var v1564 int32
	_ = v1564
	var v1570 int32
	_ = v1570
	var v1573 int32
	_ = v1573
	var v1575 int32
	_ = v1575
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1590 int32
	_ = v1590
	var v1595 int32
	_ = v1595
	var v1598 int32
	_ = v1598
	var v1601 int32
	_ = v1601
	var v1602 int32
	_ = v1602
	var v1603 int32
	_ = v1603
	var v1610 int32
	_ = v1610
	var v1611 int32
	_ = v1611
	var v1612 int32
	_ = v1612
	var v1613 int32
	_ = v1613
	var v1619 int32
	_ = v1619
	var v1625 int32
	_ = v1625
	var v1627 int32
	_ = v1627
	var v1630 int32
	_ = v1630
	var v1643 int32
	_ = v1643
	var v1646 int32
	_ = v1646
	var v1649 int32
	_ = v1649
	var v1651 int32
	_ = v1651
	var v1654 int32
	_ = v1654
	var v1655 int32
	_ = v1655
	var v1667 int32
	_ = v1667
	var v1669 int32
	_ = v1669
	var v1679 int32
	_ = v1679
	var v1687 int32
	_ = v1687
	var v1703 int32
	_ = v1703
	var v1705 int32
	_ = v1705
	var v1711 int32
	_ = v1711
	var v1713 int32
	_ = v1713
	var v1715 int32
	_ = v1715
	var v1719 int32
	_ = v1719
	var v1720 int32
	_ = v1720
	var v1723 int32
	_ = v1723
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1731 int32
	_ = v1731
	var v1736 int32
	_ = v1736
	var v1737 int32
	_ = v1737
	var v1738 int32
	_ = v1738
	var v1743 int32
	_ = v1743
	var v1761 int32
	_ = v1761
	var v1768 int32
	_ = v1768
	var v1770 int32
	_ = v1770
	var v1774 int32
	_ = v1774
	var v1775 int32
	_ = v1775
	var v1780 int32
	_ = v1780
	var v1783 int32
	_ = v1783
	var v1785 int32
	_ = v1785
	var v1798 int32
	_ = v1798
	var v1816 int32
	_ = v1816
	var v1822 int32
	_ = v1822
	var v1825 int32
	_ = v1825
	var v1837 int32
	_ = v1837
	var v1857 int32
	_ = v1857
	var v1877 int32
	_ = v1877
	var v1880 int32
	_ = v1880
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1891 int32
	_ = v1891
	var v1898 int32
	_ = v1898
	var v1913 int32
	_ = v1913
	var v1916 int32
	_ = v1916
	var v1918 int32
	_ = v1918
	var v1919 int32
	_ = v1919
	var v1925 int32
	_ = v1925
	var v1927 int32
	_ = v1927
	var v1931 int32
	_ = v1931
	var v1936 int32
	_ = v1936
	var v1939 int32
	_ = v1939
	var v1940 int32
	_ = v1940
	var v1947 int32
	_ = v1947
	var v1959 int32
	_ = v1959
	var v1962 int32
	_ = v1962
	var v1965 int32
	_ = v1965
	var v1966 int32
	_ = v1966
	var v1968 int32
	_ = v1968
	var v1969 int32
	_ = v1969
	var v1978 int32
	_ = v1978
	var v1979 int32
	_ = v1979
	var v1983 int32
	_ = v1983
	var v1984 int32
	_ = v1984
	var v1987 int32
	_ = v1987
	var v1991 int32
	_ = v1991
	var v1996 int32
	_ = v1996
	var v1997 int32
	_ = v1997
	var v2000 int32
	_ = v2000
	var v2001 int32
	_ = v2001
	var v2002 int32
	_ = v2002
	var v2003 int32
	_ = v2003
	var v2012 int32
	_ = v2012
	var v2017 int32
	_ = v2017
	var v2018 int32
	_ = v2018
	var v2023 int32
	_ = v2023
	var v2024 int32
	_ = v2024
	var v2032 int32
	_ = v2032
	var v2035 int32
	_ = v2035
	var v2038 int32
	_ = v2038
	var v2046 int32
	_ = v2046
	var v2056 int32
	_ = v2056
	var v2061 int32
	_ = v2061
	var v2062 int32
	_ = v2062
	var v2063 int32
	_ = v2063
	var v2068 int32
	_ = v2068
	var v2069 int32
	_ = v2069
	var v2070 int32
	_ = v2070
	var v2071 int32
	_ = v2071
	var v2075 int32
	_ = v2075
	var v2077 int32
	_ = v2077
	var v2079 int32
	_ = v2079
	var v2085 int32
	_ = v2085
	var v2087 int32
	_ = v2087
	var v2091 int32
	_ = v2091
	var v2096 int32
	_ = v2096
	var v2099 int32
	_ = v2099
	var v2100 int32
	_ = v2100
	var v2107 int32
	_ = v2107
	var v2119 int32
	_ = v2119
	var v2122 int32
	_ = v2122
	var v2125 int32
	_ = v2125
	var v2126 int32
	_ = v2126
	var v2128 int32
	_ = v2128
	var v2129 int32
	_ = v2129
	var v2138 int32
	_ = v2138
	var v2139 int32
	_ = v2139
	var v2143 int32
	_ = v2143
	var v2144 int32
	_ = v2144
	var v2147 int32
	_ = v2147
	var v2151 int32
	_ = v2151
	var v2156 int32
	_ = v2156
	var v2157 int32
	_ = v2157
	var v2160 int32
	_ = v2160
	var v2161 int32
	_ = v2161
	var v2162 int32
	_ = v2162
	var v2163 int32
	_ = v2163
	var v2172 int32
	_ = v2172
	var v2177 int32
	_ = v2177
	var v2178 int32
	_ = v2178
	var v2183 int32
	_ = v2183
	var v2184 int32
	_ = v2184
	var v2192 int32
	_ = v2192
	var v2195 int32
	_ = v2195
	var v2198 int32
	_ = v2198
	var v2202 int32
	_ = v2202
	var v2205 int32
	_ = v2205
	var v2210 int32
	_ = v2210
	var v2215 int32
	_ = v2215
	var v2216 int32
	_ = v2216
	var v2221, v2221__h uint64
	_, _ = v2221, v2221__h
	var v2223 int32
	_ = v2223
	var v2225 int32
	_ = v2225
	var v2227 int32
	_ = v2227
	var v2234 int32
	_ = v2234
	var v2237 int32
	_ = v2237
	var v2239 int32
	_ = v2239
	var v2240 int32
	_ = v2240
	var v2242 int32
	_ = v2242
	var v2243 int32
	_ = v2243
	var v2244 int32
	_ = v2244
	var v2247, v2247__h uint64
	_, _ = v2247, v2247__h
	var v2254 int32
	_ = v2254
	var v2255 int32
	_ = v2255
	var v2257 int32
	_ = v2257
	var v2260 int32
	_ = v2260
	var v2261 int32
	_ = v2261
	var v2262 int32
	_ = v2262
	var v2263 int32
	_ = v2263
	var v2266 int32
	_ = v2266
	var v2267 int32
	_ = v2267
	var v2268 int32
	_ = v2268
	var v2269 int32
	_ = v2269
	var v2272 int32
	_ = v2272
	var v2273 int32
	_ = v2273
	var v2274 int32
	_ = v2274
	var v2275 int32
	_ = v2275
	var v2280 int32
	_ = v2280
	var v2282 int32
	_ = v2282
	var v2288 int32
	_ = v2288
	var v2291 int32
	_ = v2291
	var v2298 int32
	_ = v2298
	var v2302 int32
	_ = v2302
	var v2307 int32
	_ = v2307
	var v2310 int32
	_ = v2310
	var v2313 int32
	_ = v2313
	var v2316 int32
	_ = v2316
	var v2320 int32
	_ = v2320
	var v2326 int32
	_ = v2326
	var v2331 int32
	_ = v2331
	var v2334 int32
	_ = v2334
	var v2341 int32
	_ = v2341
	var v2343 int32
	_ = v2343
	var v2344 int32
	_ = v2344
	var v2346 int32
	_ = v2346
	var v2353 int32
	_ = v2353
	var v2355 int32
	_ = v2355
	var v2356 int32
	_ = v2356
	var v2358 int32
	_ = v2358
	var v2365 int32
	_ = v2365
	var v2367 int32
	_ = v2367
	var v2368 int32
	_ = v2368
	var v2370 int32
	_ = v2370
	var v2377 int32
	_ = v2377
	var v2379 int32
	_ = v2379
	var v2383 int32
	_ = v2383
	var v2384 int32
	_ = v2384
	var v2390 int32
	_ = v2390
	var v2396 int32
	_ = v2396
	var v2397 int32
	_ = v2397
	var v2405 int32
	_ = v2405
	var v2418 int32
	_ = v2418
	var v2420 int32
	_ = v2420
	var v2428 int32
	_ = v2428
	var v2431 int32
	_ = v2431
	var v2438 int32
	_ = v2438
	var v2440 int32
	_ = v2440
	var v2441 int32
	_ = v2441
	var v2443 int32
	_ = v2443
	var v2450 int32
	_ = v2450
	var v2452 int32
	_ = v2452
	var v2453 int32
	_ = v2453
	var v2455 int32
	_ = v2455
	var v2462 int32
	_ = v2462
	var v2464 int32
	_ = v2464
	var v2465 int32
	_ = v2465
	var v2467 int32
	_ = v2467
	var v2474 int32
	_ = v2474
	var v2476 int32
	_ = v2476
	var v2480 int32
	_ = v2480
	var v2481 int32
	_ = v2481
	var v2487 int32
	_ = v2487
	var v2493 int32
	_ = v2493
	var v2494 int32
	_ = v2494
	var v2502 int32
	_ = v2502
	var v2517 int32
	_ = v2517
	v8 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(256)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 248, 4))) = v8
	switch l2 {
	case 0, 6, 17, 42:
		goto L6
	case 1, 13:
		goto L13
	default:
		v2517 = int32(-173)
		goto L1
	case 3:
		goto L17
	case 5:
		v70 = int32(15940928)
		v71 = int32(15940960)
		v72 = v8
		v73 = v8
		v74 = int32(1)
		v75 = v8
		goto L2
	case 7, 12:
		goto L15
	case 14, 16:
		goto L11
	case 15:
		goto L10
	case 18, 19:
		goto L12
	case 22, 25:
		goto L9
	case 23:
		goto L8
	case 26:
		goto L16
	case 41:
		goto L14
	case 44:
		goto L7
	}
L1:
	;
	m.G0 = v20 + int32(256)
	return v2517
L2:
	;
	v76 = l0 + l1
	v79 = F_strlen(m, v70)
	mBase = m.M
	if v79 == int32(0) {
		v107 = l0
		goto L21
	} else {
		goto L22
	}
L3:
	;
	v70 = v64
	v71 = v65
	v72 = v66
	v73 = v67
	v74 = int32(0)
	v75 = v68
	goto L2
L4:
	;
	v64 = v59
	v65 = v60
	v66 = v61
	v67 = v62
	v68 = int32(0)
	goto L3
L5:
	;
	v59 = v57
	v60 = v56
	v61 = v8
	v62 = int32(0)
	goto L4
L6:
	;
	v56 = int32(15940896)
	v57 = int32(15940864)
	goto L5
L7:
	;
	v64 = int32(15941712)
	v65 = int32(15941760)
	v66 = v8
	v67 = v8
	v68 = int32(1)
	goto L3
L8:
	;
	v56 = int32(15941664)
	v57 = int32(15941616)
	goto L5
L9:
	;
	v56 = int32(15941584)
	v57 = int32(15941552)
	goto L5
L10:
	;
	v56 = int32(15941520)
	v57 = int32(15941488)
	goto L5
L11:
	;
	v59 = int32(15941424)
	v60 = int32(15941456)
	v61 = int32(1)
	v62 = int32(0)
	goto L4
L12:
	;
	v56 = int32(15941392)
	v57 = int32(15941344)
	goto L5
L13:
	;
	v56 = int32(15941312)
	v57 = int32(15941280)
	goto L5
L14:
	;
	v59 = int32(15941216)
	v60 = int32(15941248)
	v61 = v8
	v62 = int32(1)
	goto L4
L15:
	;
	v56 = int32(15941184)
	v57 = int32(15941152)
	goto L5
L16:
	;
	v56 = int32(15941104)
	v57 = int32(15941056)
	goto L5
L17:
	;
	v56 = int32(15941024)
	v57 = int32(15940992)
	goto L5
L18:
	;
	if base.Ui32(v76) <= base.Ui32(v875) {
		v916 = v875
		goto L258
	} else {
		goto L259
	}
L19:
	;
	v866 = F_strlen(m, v857)
	mBase = m.M
	v875 = v866 + v856
	v876 = v857
	v877 = v858
	goto L18
L20:
	;
	if v107 != 0 {
		v856 = v107
		v857 = v70
		v858 = v71
		goto L19
	} else {
		goto L33
	}
L21:
	;
	goto L20
L22:
	;
	if base.Ui32(l1) < base.Ui32(v79) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v107 = int32(0)
	goto L21
L24:
	;
	v83 = l0
	v85 = l1
	goto L25
L25:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	if v88 == int32(0) {
		goto L23
	} else {
		goto L27
	}
L26:
	;
	goto L23
L27:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	if v91 == v88 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v93 = F_memcmp(m, v83, v70, v79)
	mBase = m.M
	if v93 == int32(0) {
		v107 = v83
		goto L21
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v96 = int32(1)
	v99 = v85 - v96
	if base.Ui32(v79) <= base.Ui32(v99) {
		v83 = v83 + v96
		v85 = v99
		goto L25
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	goto L26
L33:
	;
	switch l2 {
	case 0, 6, 17, 42:
		goto L38
	case 1:
		goto L41
	default:
		goto L37
	case 14:
		goto L40
	case 41:
		goto L39
	}
L34:
	;
	v841 = int32(-162)
	F_WOLFSSL_ERROR_LINE(m, v841, int32(8535809), int32(24019), int32(8706730), int32(0))
	mBase = m.M
	v848 = m.ExcPending
	if v848 != 0 {
		goto L215
	} else {
		goto L257
	}
L35:
	;
	v496 = int32(15941984)
	v499 = F_strlen(m, v496)
	mBase = m.M
	if v499 == int32(0) {
		v527 = l0
		goto L160
	} else {
		goto L161
	}
L36:
	;
	if l2 != int32(1) {
		goto L34
	} else {
		goto L158
	}
L37:
	;
	if l2 != int32(5) {
		goto L125
	} else {
		goto L126
	}
L38:
	;
	v310 = v70
	goto L104
L39:
	;
	if v73 == int32(0) {
		goto L34
	} else {
		goto L87
	}
L40:
	;
	if v72 == int32(0) {
		goto L34
	} else {
		goto L72
	}
L41:
	;
	v120 = v70
	goto L42
L42:
	;
	if v120 == int32(15941280) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v856 = v192
	v857 = v161
	v858 = v160
	goto L19
L44:
	;
	v164 = F_strlen(m, v161)
	mBase = m.M
	if v164 == int32(0) {
		v192 = l0
		goto L59
	} else {
		goto L60
	}
L45:
	;
	v160 = int32(15941584)
	v161 = int32(15941552)
	goto L44
L46:
	;
	goto L47
L47:
	;
	if v120 == int32(15941552) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v160 = int32(15941664)
	v161 = int32(15941616)
	goto L44
L49:
	;
	goto L50
L50:
	;
	if v120 == int32(15941616) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v160 = int32(15941184)
	v161 = int32(15941152)
	goto L44
L52:
	;
	goto L53
L53:
	;
	if v120 == int32(15941152) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v160 = int32(15941952)
	v161 = int32(15941920)
	goto L44
L55:
	;
	goto L56
L56:
	;
	if v120 != int32(15941920) {
		goto L35
	} else {
		goto L57
	}
L57:
	;
	v160 = int32(15941392)
	v161 = int32(15941344)
	goto L44
L58:
	;
	if v192 == int32(0) {
		v120 = v161
		goto L42
	} else {
		goto L71
	}
L59:
	;
	goto L58
L60:
	;
	if base.Ui32(l1) < base.Ui32(v164) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v192 = int32(0)
	goto L59
L62:
	;
	v168 = l0
	v170 = l1
	goto L63
L63:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	if v173 == int32(0) {
		goto L61
	} else {
		goto L65
	}
L64:
	;
	goto L61
L65:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	if v176 == v173 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v178 = F_memcmp(m, v168, v161, v164)
	mBase = m.M
	if v178 == int32(0) {
		v192 = v168
		goto L59
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v181 = int32(1)
	v184 = v170 - v181
	if base.Ui32(v164) <= base.Ui32(v184) {
		v168 = v168 + v181
		v170 = v184
		goto L63
	} else {
		goto L70
	}
L69:
	;
	goto L68
L70:
	;
	goto L64
L71:
	;
	goto L43
L72:
	;
	v202 = int32(15941488)
	v205 = F_strlen(m, v202)
	mBase = m.M
	if v205 == int32(0) {
		v233 = l0
		goto L74
	} else {
		goto L75
	}
L73:
	;
	if v233 == int32(0) {
		goto L34
	} else {
		goto L86
	}
L74:
	;
	goto L73
L75:
	;
	if base.Ui32(l1) < base.Ui32(v205) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v233 = int32(0)
	goto L74
L77:
	;
	v209 = l0
	v211 = l1
	goto L78
L78:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))))
	if v214 == int32(0) {
		goto L76
	} else {
		goto L80
	}
L79:
	;
	goto L76
L80:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15941488, 0, 1))))
	if v217 == v214 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v219 = F_memcmp(m, v209, v202, v205)
	mBase = m.M
	if v219 == int32(0) {
		v233 = v209
		goto L74
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v222 = int32(1)
	v225 = v211 - v222
	if base.Ui32(v205) <= base.Ui32(v225) {
		v209 = v209 + v222
		v211 = v225
		goto L78
	} else {
		goto L85
	}
L84:
	;
	goto L83
L85:
	;
	goto L79
L86:
	;
	v856 = v233
	v857 = v202
	v858 = int32(15941520)
	goto L19
L87:
	;
	goto L88
L88:
	;
	v262 = int32(15941216)
	v265 = F_strlen(m, v262)
	mBase = m.M
	if v265 == int32(0) {
		v293 = l0
		goto L91
	} else {
		goto L92
	}
L89:
	;
	v856 = v293
	v857 = v262
	v858 = int32(15941248)
	goto L19
L90:
	;
	if v293 == int32(0) {
		goto L88
	} else {
		goto L103
	}
L91:
	;
	goto L90
L92:
	;
	if base.Ui32(l1) < base.Ui32(v265) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v293 = int32(0)
	goto L91
L94:
	;
	v269 = l0
	v271 = l1
	goto L95
L95:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 1))))
	if v274 == int32(0) {
		goto L93
	} else {
		goto L97
	}
L96:
	;
	goto L93
L97:
	;
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15941216, 0, 1))))
	if v277 == v274 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v279 = F_memcmp(m, v269, v262, v265)
	mBase = m.M
	if v279 == int32(0) {
		v293 = v269
		goto L91
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v282 = int32(1)
	v285 = v271 - v282
	if base.Ui32(v265) <= base.Ui32(v285) {
		v269 = v269 + v282
		v271 = v285
		goto L95
	} else {
		goto L102
	}
L101:
	;
	goto L100
L102:
	;
	goto L96
L103:
	;
	goto L89
L104:
	;
	if l2 != int32(5) {
		goto L107
	} else {
		goto L108
	}
L105:
	;
	v856 = v364
	v857 = v333
	v858 = v332
	goto L19
L106:
	;
	v336 = F_strlen(m, v333)
	mBase = m.M
	if v336 == int32(0) {
		v364 = l0
		goto L112
	} else {
		goto L113
	}
L107:
	;
	if v310 != int32(15940864) {
		goto L36
	} else {
		goto L110
	}
L108:
	;
	if v310 == int32(15940928) {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v332 = int32(15940960)
	v333 = int32(15940928)
	goto L106
L110:
	;
	v332 = int32(15941760)
	v333 = int32(15941712)
	goto L106
L111:
	;
	if v364 == int32(0) {
		v310 = v333
		goto L104
	} else {
		goto L124
	}
L112:
	;
	goto L111
L113:
	;
	if base.Ui32(l1) < base.Ui32(v336) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v364 = int32(0)
	goto L112
L115:
	;
	v340 = l0
	v342 = l1
	goto L116
L116:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
	if v345 == int32(0) {
		goto L114
	} else {
		goto L118
	}
L117:
	;
	goto L114
L118:
	;
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
	if v348 == v345 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v350 = F_memcmp(m, v340, v333, v336)
	mBase = m.M
	if v350 == int32(0) {
		v364 = v340
		goto L112
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	v353 = int32(1)
	v356 = v342 - v353
	if base.Ui32(v336) <= base.Ui32(v356) {
		v340 = v340 + v353
		v342 = v356
		goto L116
	} else {
		goto L123
	}
L122:
	;
	goto L121
L123:
	;
	goto L117
L124:
	;
	goto L105
L125:
	;
	if base.B2i32(v75 == int32(0))|base.B2i32(l2 != int32(44)) != 0 {
		goto L36
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	if v74 != 0 {
		goto L34
	} else {
		goto L143
	}
L128:
	;
	v379 = int32(15940864)
	v382 = F_strlen(m, v379)
	mBase = m.M
	if v382 == int32(0) {
		v410 = l0
		goto L130
	} else {
		goto L131
	}
L129:
	;
	if v410 == int32(0) {
		goto L34
	} else {
		goto L142
	}
L130:
	;
	goto L129
L131:
	;
	if base.Ui32(l1) < base.Ui32(v382) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v410 = int32(0)
	goto L130
L133:
	;
	v386 = l0
	v388 = l1
	goto L134
L134:
	;
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 1))))
	if v391 == int32(0) {
		goto L132
	} else {
		goto L136
	}
L135:
	;
	goto L132
L136:
	;
	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15940864, 0, 1))))
	if v394 == v391 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v396 = F_memcmp(m, v386, v379, v382)
	mBase = m.M
	if v396 == int32(0) {
		v410 = v386
		goto L130
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v399 = int32(1)
	v402 = v388 - v399
	if base.Ui32(v382) <= base.Ui32(v402) {
		v386 = v386 + v399
		v388 = v402
		goto L134
	} else {
		goto L141
	}
L140:
	;
	goto L139
L141:
	;
	goto L135
L142:
	;
	v856 = v410
	v857 = v379
	v858 = int32(15940896)
	goto L19
L143:
	;
	v420 = int32(15940928)
	v423 = F_strlen(m, v420)
	mBase = m.M
	if v423 == int32(0) {
		v451 = l0
		goto L145
	} else {
		goto L146
	}
L144:
	;
	if v451 == int32(0) {
		goto L34
	} else {
		goto L157
	}
L145:
	;
	goto L144
L146:
	;
	if base.Ui32(l1) < base.Ui32(v423) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v451 = int32(0)
	goto L145
L148:
	;
	v427 = l0
	v429 = l1
	goto L149
L149:
	;
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 1))))
	if v432 == int32(0) {
		goto L147
	} else {
		goto L151
	}
L150:
	;
	goto L147
L151:
	;
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15940928, 0, 1))))
	if v435 == v432 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v437 = F_memcmp(m, v427, v420, v423)
	mBase = m.M
	if v437 == int32(0) {
		v451 = v427
		goto L145
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	v440 = int32(1)
	v443 = v429 - v440
	if base.Ui32(v423) <= base.Ui32(v443) {
		v427 = v427 + v440
		v429 = v443
		goto L149
	} else {
		goto L156
	}
L155:
	;
	goto L154
L156:
	;
	goto L150
L157:
	;
	v856 = v451
	v857 = v420
	v858 = int32(15940960)
	goto L19
L158:
	;
	goto L35
L159:
	;
	if v527 == int32(0) {
		goto L34
	} else {
		goto L172
	}
L160:
	;
	goto L159
L161:
	;
	if base.Ui32(l1) < base.Ui32(v499) {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v527 = int32(0)
	goto L160
L163:
	;
	v503 = l0
	v505 = l1
	goto L164
L164:
	;
	v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 1))))
	if v508 == int32(0) {
		goto L162
	} else {
		goto L166
	}
L165:
	;
	goto L162
L166:
	;
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15941984, 0, 1))))
	if v511 == v508 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v513 = F_memcmp(m, v503, v496, v499)
	mBase = m.M
	if v513 == int32(0) {
		v527 = v503
		goto L160
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	v516 = int32(1)
	v519 = v505 - v516
	if base.Ui32(v499) <= base.Ui32(v519) {
		v503 = v503 + v516
		v505 = v519
		goto L164
	} else {
		goto L171
	}
L170:
	;
	goto L169
L171:
	;
	goto L165
L172:
	;
	v534 = int32(-132)
	v536 = v527 + int32(16)
	if base.Ui32(v76) <= base.Ui32(v536) {
		v2517 = v534
		goto L1
	} else {
		goto L173
	}
L173:
	;
	if base.Ui32(v527) <= base.Ui32(l0) {
		goto L175
	} else {
		goto L176
	}
L174:
	;
	if v549 != 0 {
		goto L217
	} else {
		goto L218
	}
L175:
	;
	v688 = int32(-162)
	F_WOLFSSL_ERROR_LINE(m, v688, int32(8535809), int32(23980), int32(8706730), int32(0))
	mBase = m.M
	v697 = m.ExcPending
	if v697 != 0 {
		goto L215
	} else {
		goto L216
	}
L176:
	;
	v548 = v527
	v549 = int32(16)
	goto L177
L177:
	;
	v557 = int32(15942001)
	goto L182
L178:
	;
	v618 = int32(15942001)
	goto L200
L179:
	;
	goto L178
L180:
	;
	if v598-v600 == int32(0) {
		goto L179
	} else {
		goto L195
	}
L182:
	;
	goto L183
L183:
	;
	v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 1))))
	if v564 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 1))))
	goto L180
L185:
	;
	v596 = v557
	v598 = int32(0)
	goto L184
L186:
	;
	goto L187
L187:
	;
	v572 = v548 + int32(1)
	v573 = v557
	v574 = int32(9)
	v575 = v564
	goto L189
L188:
	;
	v596 = v592
	v598 = v594
	goto L184
L189:
	;
	v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))))
	if v575 != v577 {
		v592 = v573
		v594 = v575
		goto L188
	} else {
		goto L191
	}
L190:
	;
	v592 = v586
	v594 = int32(0)
	goto L188
L191:
	;
	if v577 == int32(0) {
		v592 = v573
		v594 = v575
		goto L188
	} else {
		goto L192
	}
L192:
	;
	if v574 == int32(0) {
		v592 = v573
		v594 = v575
		goto L188
	} else {
		goto L193
	}
L193:
	;
	v583 = int32(1)
	v586 = v573 + v583
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 1))))
	if v587 != 0 {
		v572 = v572 + v583
		v573 = v586
		v574 = v574 - v583
		v575 = v587
		goto L189
	} else {
		goto L194
	}
L194:
	;
	goto L190
L195:
	;
	v610 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 1))))
	if v610 == int32(10) {
		goto L179
	} else {
		goto L196
	}
L196:
	;
	v613 = int32(1)
	v616 = v548 - v613
	if base.Ui32(l0) < base.Ui32(v616) {
		v548 = v616
		v549 = v549 + v613
		goto L177
	} else {
		goto L197
	}
L197:
	;
	goto L175
L198:
	;
	if v659-v661 != 0 {
		goto L175
	} else {
		goto L213
	}
L200:
	;
	goto L201
L201:
	;
	v625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 1))))
	if v625 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	v661 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 1))))
	goto L198
L203:
	;
	v657 = v618
	v659 = int32(0)
	goto L202
L204:
	;
	goto L205
L205:
	;
	v633 = v548 + int32(1)
	v634 = v618
	v635 = int32(9)
	v636 = v625
	goto L207
L206:
	;
	v657 = v653
	v659 = v655
	goto L202
L207:
	;
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 0, 1))))
	if v636 != v638 {
		v653 = v634
		v655 = v636
		goto L206
	} else {
		goto L209
	}
L208:
	;
	v653 = v647
	v655 = int32(0)
	goto L206
L209:
	;
	if v638 == int32(0) {
		v653 = v634
		v655 = v636
		goto L206
	} else {
		goto L210
	}
L210:
	;
	if v635 == int32(0) {
		v653 = v634
		v655 = v636
		goto L206
	} else {
		goto L211
	}
L211:
	;
	v644 = int32(1)
	v647 = v634 + v644
	v648 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 1))))
	if v648 != 0 {
		v633 = v633 + v644
		v634 = v647
		v635 = v635 - v644
		v636 = v648
		goto L207
	} else {
		goto L212
	}
L212:
	;
	goto L208
L213:
	;
	if v549 < int32(77) {
		goto L174
	} else {
		goto L214
	}
L214:
	;
	goto L175
L215:
	;
	return int32(0)
L216:
	;
	v2517 = v688
	goto L1
L217:
	;
	base.MemoryCopy(m, v20+int32(160), v548, v549)
	goto L219
L218:
	;
	goto L219
L219:
	;
	v702 = v20 + int32(160)
	v704 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702+v549)), 0, 1))) = uint8(v704)
	v709 = v702 | int32(10)
	v710 = v76 - v536
	v713 = F_strlen(m, v709)
	mBase = m.M
	if v713 == v704 {
		v741 = v536
		goto L221
	} else {
		goto L222
	}
L220:
	;
	if v741 == int32(0) {
		goto L233
	} else {
		goto L234
	}
L221:
	;
	goto L220
L222:
	;
	if base.Ui32(v710) < base.Ui32(v713) {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v741 = int32(0)
	goto L221
L224:
	;
	v717 = v536
	v719 = v710
	goto L225
L225:
	;
	v722 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 0, 1))))
	if v722 == int32(0) {
		goto L223
	} else {
		goto L227
	}
L226:
	;
	goto L223
L227:
	;
	v725 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 0, 1))))
	if v725 == v722 {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v727 = F_memcmp(m, v717, v709, v713)
	mBase = m.M
	if v727 == int32(0) {
		v741 = v717
		goto L221
	} else {
		goto L231
	}
L229:
	;
	goto L230
L230:
	;
	v730 = int32(1)
	v733 = v719 - v730
	if base.Ui32(v713) <= base.Ui32(v733) {
		v717 = v717 + v730
		v719 = v733
		goto L225
	} else {
		goto L232
	}
L231:
	;
	goto L230
L232:
	;
	goto L226
L233:
	;
	v748 = int32(-162)
	F_WOLFSSL_ERROR_LINE(m, v748, int32(8535809), int32(23993), int32(8706730), int32(0))
	mBase = m.M
	v755 = m.ExcPending
	if v755 != 0 {
		goto L215
	} else {
		goto L236
	}
L234:
	;
	goto L235
L235:
	;
	if base.Ui32(v76) < base.Ui32(v741) {
		v2517 = v534
		goto L1
	} else {
		goto L237
	}
L236:
	;
	v2517 = v748
	goto L1
L237:
	;
	v758 = v741 - int32(8)
	v759 = int32(15942012)
	goto L240
L238:
	;
	if v800-v802 != 0 {
		v2517 = v534
		goto L1
	} else {
		goto L253
	}
L240:
	;
	goto L241
L241:
	;
	v766 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 0, 1))))
	if v766 == int32(0) {
		goto L243
	} else {
		goto L244
	}
L242:
	;
	v802 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 1))))
	goto L238
L243:
	;
	v798 = v759
	v800 = int32(0)
	goto L242
L244:
	;
	goto L245
L245:
	;
	v774 = v758 + int32(1)
	v775 = v759
	v776 = int32(7)
	v777 = v766
	goto L247
L246:
	;
	v798 = v794
	v800 = v796
	goto L242
L247:
	;
	v779 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 0, 1))))
	if v777 != v779 {
		v794 = v775
		v796 = v777
		goto L246
	} else {
		goto L249
	}
L248:
	;
	v794 = v788
	v796 = int32(0)
	goto L246
L249:
	;
	if v779 == int32(0) {
		v794 = v775
		v796 = v777
		goto L246
	} else {
		goto L250
	}
L250:
	;
	if v776 == int32(0) {
		v794 = v775
		v796 = v777
		goto L246
	} else {
		goto L251
	}
L251:
	;
	v785 = int32(1)
	v788 = v775 + v785
	v789 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 1))))
	if v789 != 0 {
		v774 = v774 + v785
		v775 = v788
		v776 = v776 - v785
		v777 = v789
		goto L247
	} else {
		goto L252
	}
L252:
	;
	goto L248
L253:
	;
	v811 = v549 - int32(2)
	if v811 != 0 {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	base.MemoryCopy(m, v20+int32(80), v758, v811)
	goto L256
L255:
	;
	goto L256
L256:
	;
	v816 = v20 + int32(80)
	v818 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811+v816)), 0, 1))) = uint8(v818)
	v875 = v536
	v876 = v20 + int32(160)
	v877 = v816
	goto L18
L257:
	;
	v2517 = v841
	goto L1
L258:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 252, 4))) = v916
	if l2 != int32(1) {
		goto L264
	} else {
		goto L265
	}
L259:
	;
	v893 = v875
	goto L260
L260:
	;
	v903 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 0, 1))))
	switch v903 - int32(10) {
	case 0, 3:
		goto L262
	default:
		v916 = v893
		goto L258
	}
L261:
	;
	v916 = v76
	goto L258
L262:
	;
	v907 = v893 + int32(1)
	if v907 != v76 {
		v893 = v907
		goto L260
	} else {
		goto L263
	}
L263:
	;
	goto L261
L264:
	;
	v939 = v76 - v916
	if l5 != 0 {
		goto L272
	} else {
		goto L273
	}
L265:
	;
	if l6 == int32(0) {
		goto L264
	} else {
		goto L266
	}
L266:
	;
	if v876 == int32(15941280) {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v937 = int32(2025223203)
	goto L269
L268:
	;
	if v876 != int32(15941152) {
		goto L264
	} else {
		goto L270
	}
L269:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v937
	goto L264
L270:
	;
	v937 = int32(826901527)
	goto L269
L271:
	;
	v1026 = F_strlen(m, v877)
	mBase = m.M
	v1027 = v1026 + v1025
	if base.Ui32(v76) <= base.Ui32(v1027) {
		v1065 = v1027
		goto L304
	} else {
		goto L305
	}
L272:
	;
	v942 = F_wc_EncryptedInfoParse(m, l5, v20+int32(252), v939)
	mBase = m.M
	if v942 < int32(0) {
		v2517 = v942
		goto L1
	} else {
		goto L275
	}
L273:
	;
	goto L274
L274:
	;
	v985 = int32(0)
	v988 = F_strlen(m, v877)
	mBase = m.M
	if v988 == v985 {
		v1016 = v916
		goto L291
	} else {
		goto L292
	}
L275:
	;
	v945 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 136, 1))))
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 252, 4)))
	v947 = v76 - v946
	v950 = F_strlen(m, v877)
	mBase = m.M
	if v950 == int32(0) {
		v978 = v946
		goto L277
	} else {
		goto L278
	}
L276:
	;
	if v978 != 0 {
		v1024 = v945
		v1025 = v978
		goto L271
	} else {
		goto L289
	}
L277:
	;
	goto L276
L278:
	;
	if base.Ui32(v947) < base.Ui32(v950) {
		goto L279
	} else {
		goto L280
	}
L279:
	;
	v978 = int32(0)
	goto L277
L280:
	;
	v954 = v946
	v956 = v947
	goto L281
L281:
	;
	v959 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 0, 1))))
	if v959 == int32(0) {
		goto L279
	} else {
		goto L283
	}
L282:
	;
	goto L279
L283:
	;
	v962 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 0, 1))))
	if v962 == v959 {
		goto L284
	} else {
		goto L285
	}
L284:
	;
	v964 = F_memcmp(m, v954, v877, v950)
	mBase = m.M
	if v964 == int32(0) {
		v978 = v954
		goto L277
	} else {
		goto L287
	}
L285:
	;
	goto L286
L286:
	;
	v967 = int32(1)
	v970 = v956 - v967
	if base.Ui32(v950) <= base.Ui32(v970) {
		v954 = v954 + v967
		v956 = v970
		goto L281
	} else {
		goto L288
	}
L287:
	;
	goto L286
L288:
	;
	goto L282
L289:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = l1
	v2517 = int32(-132)
	goto L1
L290:
	;
	if v1016 != 0 {
		v1024 = v985
		v1025 = v1016
		goto L271
	} else {
		goto L303
	}
L291:
	;
	goto L290
L292:
	;
	if base.Ui32(v939) < base.Ui32(v988) {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	v1016 = int32(0)
	goto L291
L294:
	;
	v992 = v916
	v994 = v939
	goto L295
L295:
	;
	v997 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 1))))
	if v997 == int32(0) {
		goto L293
	} else {
		goto L297
	}
L296:
	;
	goto L293
L297:
	;
	v1000 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 0, 1))))
	if v1000 == v997 {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v1002 = F_memcmp(m, v992, v877, v988)
	mBase = m.M
	if v1002 == int32(0) {
		v1016 = v992
		goto L291
	} else {
		goto L301
	}
L299:
	;
	goto L300
L300:
	;
	v1005 = int32(1)
	v1008 = v994 - v1005
	if base.Ui32(v988) <= base.Ui32(v1008) {
		v992 = v992 + v1005
		v994 = v1008
		goto L295
	} else {
		goto L302
	}
L301:
	;
	goto L300
L302:
	;
	goto L296
L303:
	;
	v2517 = int32(-132)
	goto L1
L304:
	;
	if l5 != 0 {
		goto L312
	} else {
		goto L313
	}
L305:
	;
	v1036 = v1027
	goto L307
L306:
	;
	if base.Ui32(v76) <= base.Ui32(v1052) {
		v1065 = v1052
		goto L304
	} else {
		goto L311
	}
L307:
	;
	v1046 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 0, 1))))
	switch v1046 - int32(10) {
	case 0, 3:
		goto L309
	default:
		v1052 = v1036
		goto L306
	}
L308:
	;
	v1052 = v76
	goto L306
L309:
	;
	v1050 = v1036 + int32(1)
	if v1050 != v76 {
		v1036 = v1050
		goto L307
	} else {
		goto L310
	}
L310:
	;
	goto L308
L311:
	;
	v1054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 0, 1))))
	v1065 = v1052 + base.B2i32(v1054 == int32(0))
	goto L304
L312:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v1065 - l0
	goto L314
L313:
	;
	goto L314
L314:
	;
	v1077 = int32(-132)
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 252, 4)))
	v1079 = v1025 - v1078
	if l1 < v1079 {
		v2517 = v1077
		goto L1
	} else {
		goto L315
	}
L315:
	;
	if v1079 <= int32(0) {
		v2517 = v1077
		goto L1
	} else {
		goto L316
	}
L316:
	;
	v1083 = F_AllocDer(m, l3, v1079, l2, l4)
	mBase = m.M
	v1084 = m.ExcPending
	if v1084 != 0 {
		goto L215
	} else {
		goto L317
	}
L317:
	;
	if v1083 < int32(0) {
		v2517 = v1083
		goto L1
	} else {
		goto L318
	}
L318:
	;
	v1087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v1089 = v1087 + int32(8)
	v1090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 0, 4)))
	switch l2 {
	case 0, 5, 14, 15, 16, 44:
		goto L321
	default:
		goto L320
	}
L319:
	;
	if (base.B2i32(v876 != int32(15941552))&base.B2i32(v876 != v20+int32(160))&base.B2i32(v876 != int32(15941152))|v1024)&int32(1) == int32(0) {
		goto L512
	} else {
		goto L513
	}
L320:
	;
	v1888 = F_Base64_Decode(m, v1078, v1079, v1090, v1089)
	mBase = m.M
	if int32(0) <= v1888 {
		goto L319
	} else {
		goto L510
	}
L321:
	;
	v1091 = int32(0)
	if base.Ui32(v1079) < base.Ui32(int32(4)) {
		v1798 = v1091
		goto L326
	} else {
		goto L327
	}
L322:
	;
	if int32(0) <= v1877 {
		goto L319
	} else {
		goto L508
	}
L323:
	;
	v1877 = v1857
	goto L322
L324:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1089)), 0, 4))) = v1837
	v1857 = int32(0)
	goto L323
L325:
	;
	v1822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1089)), 0, 4)))
	if base.Ui32(v1822) <= base.Ui32(v1816) {
		v1837 = v1816
		goto L324
	} else {
		goto L507
	}
L326:
	;
	if v1090 == int32(0) {
		v1837 = v1798
		goto L324
	} else {
		goto L506
	}
L327:
	;
	v1108 = v1079
	v1112 = v1091
	v1117 = v1091
	goto L328
L328:
	;
	v1124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1112)), 0, 1))))
	if v1124 != int32(32) {
		goto L331
	} else {
		goto L332
	}
L329:
	;
	v1816 = v1783
	goto L325
L330:
	;
	switch v1159 - int32(10) {
	case 0, 3:
		goto L339
	default:
		v1195 = v1154
		v1196 = v1157
		v1197 = v1159
		goto L338
	}
L331:
	;
	v1154 = v1108
	v1157 = v1112
	v1159 = v1124
	goto L330
L332:
	;
	goto L333
L333:
	;
	v1128 = v1108
	v1132 = v1112
	goto L334
L334:
	;
	v1143 = int32(1)
	v1144 = v1132 + v1143
	v1146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132+(v1078+int32(1)))), 0, 1))))
	v1148 = v1128 - v1143
	if base.Ui32(v1148) < base.Ui32(int32(2)) {
		v1154 = v1148
		v1157 = v1144
		v1159 = v1146
		goto L330
	} else {
		goto L336
	}
L335:
	;
	v1154 = v1148
	v1157 = v1144
	v1159 = v1146
	goto L330
L336:
	;
	if v1146 == int32(32) {
		v1128 = v1148
		v1132 = v1144
		goto L334
	} else {
		goto L337
	}
L337:
	;
	goto L335
L338:
	;
	if v1197 == int32(32) {
		goto L350
	} else {
		goto L351
	}
L339:
	;
	v1171 = int32(1)
	v1172 = v1157 + v1171
	v1174 = v1154 - v1171
	if v1174 == int32(0) {
		goto L341
	} else {
		goto L342
	}
L340:
	;
	if v1186 != int32(10) {
		goto L344
	} else {
		goto L345
	}
L341:
	;
	v1185 = v1172
	v1186 = v1159
	v1187 = v1174
	goto L340
L342:
	;
	if v1159 != int32(13) {
		goto L341
	} else {
		goto L343
	}
L343:
	;
	v1179 = int32(2)
	v1182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1172)), 0, 1))))
	v1185 = v1157 + v1179
	v1186 = v1182
	v1187 = v1154 - v1179
	goto L340
L344:
	;
	v1877 = int32(-154)
	goto L322
L345:
	;
	goto L346
L346:
	;
	if v1187 == int32(0) {
		v1798 = v1117
		goto L326
	} else {
		goto L347
	}
L347:
	;
	v1194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1185)), 0, 1))))
	v1195 = v1187
	v1196 = v1185
	v1197 = v1194
	goto L338
L348:
	;
	v1251 = v1239 & int32(255)
	if v1251 == int32(0) {
		v1798 = v1117
		goto L326
	} else {
		goto L358
	}
L349:
	;
	v1211 = v1203
	v1214 = v1196 + int32(1)
	goto L354
L350:
	;
	v1203 = v1195 - int32(1)
	if v1203 == int32(0) {
		v1798 = v1117
		goto L326
	} else {
		goto L353
	}
L351:
	;
	goto L352
L352:
	;
	v1209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1196)), 0, 1))))
	v1235 = v1195
	v1238 = v1196
	v1239 = v1209
	goto L348
L353:
	;
	goto L349
L354:
	;
	v1227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1214)), 0, 1))))
	if v1227 != int32(32) {
		v1235 = v1211
		v1238 = v1214
		v1239 = v1227
		goto L348
	} else {
		goto L356
	}
L355:
	;
	v1798 = v1117
	goto L326
L356:
	;
	v1230 = int32(1)
	v1233 = v1211 - v1230
	if v1233 != 0 {
		v1211 = v1233
		v1214 = v1214 + v1230
		goto L354
	} else {
		goto L357
	}
L357:
	;
	goto L355
L358:
	;
	v1254 = int32(-132)
	v1256 = v1235 - int32(1)
	if v1256 == int32(0) {
		v1857 = v1254
		goto L323
	} else {
		goto L359
	}
L359:
	;
	v1259 = int32(1)
	v1260 = v1238 + v1259
	v1262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1260)), 0, 1))))
	if v1256 == v1259 {
		goto L361
	} else {
		goto L362
	}
L360:
	;
	switch v1301 - int32(10) {
	case 0, 3:
		goto L372
	default:
		v1337 = v1296
		v1338 = v1299
		v1339 = v1301
		goto L371
	}
L361:
	;
	v1296 = v1256
	v1299 = v1260
	v1301 = v1262
	goto L360
L362:
	;
	goto L363
L363:
	;
	if v1262 != int32(32) {
		goto L364
	} else {
		goto L365
	}
L364:
	;
	v1296 = v1256
	v1299 = v1260
	v1301 = v1262
	goto L360
L365:
	;
	goto L366
L366:
	;
	v1268 = v1256
	v1272 = v1260
	goto L367
L367:
	;
	v1283 = int32(1)
	v1284 = v1272 + v1283
	v1288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1272+v1283)), 0, 1))))
	v1290 = v1268 - v1283
	if base.Ui32(v1290) < base.Ui32(int32(2)) {
		v1296 = v1290
		v1299 = v1284
		v1301 = v1288
		goto L360
	} else {
		goto L369
	}
L368:
	;
	v1296 = v1290
	v1299 = v1284
	v1301 = v1288
	goto L360
L369:
	;
	if v1288 == int32(32) {
		v1268 = v1290
		v1272 = v1284
		goto L367
	} else {
		goto L370
	}
L370:
	;
	goto L368
L371:
	;
	if v1339 == int32(32) {
		goto L383
	} else {
		goto L384
	}
L372:
	;
	v1313 = int32(1)
	v1314 = v1299 + v1313
	v1316 = v1296 - v1313
	if v1316 == int32(0) {
		goto L374
	} else {
		goto L375
	}
L373:
	;
	if v1328 != int32(10) {
		goto L377
	} else {
		goto L378
	}
L374:
	;
	v1327 = v1314
	v1328 = v1301
	v1329 = v1316
	goto L373
L375:
	;
	if v1301 != int32(13) {
		goto L374
	} else {
		goto L376
	}
L376:
	;
	v1321 = int32(2)
	v1324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1314)), 0, 1))))
	v1327 = v1299 + v1321
	v1328 = v1324
	v1329 = v1296 - v1321
	goto L373
L377:
	;
	v1877 = int32(-154)
	goto L322
L378:
	;
	goto L379
L379:
	;
	if v1329 == int32(0) {
		v1857 = v1254
		goto L323
	} else {
		goto L380
	}
L380:
	;
	v1336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1327)), 0, 1))))
	v1337 = v1329
	v1338 = v1327
	v1339 = v1336
	goto L371
L381:
	;
	v1393 = v1377 - int32(1)
	if v1393 == int32(0) {
		v1857 = v1254
		goto L323
	} else {
		goto L391
	}
L382:
	;
	v1353 = v1345
	v1356 = v1338 + int32(1)
	goto L387
L383:
	;
	v1345 = v1337 - int32(1)
	if v1345 == int32(0) {
		v1857 = v1254
		goto L323
	} else {
		goto L386
	}
L384:
	;
	goto L385
L385:
	;
	v1351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1338)), 0, 1))))
	v1377 = v1337
	v1380 = v1338
	v1383 = v1351
	goto L381
L386:
	;
	goto L382
L387:
	;
	v1369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1356)), 0, 1))))
	if v1369 != int32(32) {
		v1377 = v1353
		v1380 = v1356
		v1383 = v1369
		goto L381
	} else {
		goto L389
	}
L388:
	;
	v1857 = v1254
	goto L323
L389:
	;
	v1372 = int32(1)
	v1375 = v1353 - v1372
	if v1375 != 0 {
		v1353 = v1375
		v1356 = v1356 + v1372
		goto L387
	} else {
		goto L390
	}
L390:
	;
	goto L388
L391:
	;
	v1396 = int32(1)
	v1397 = v1380 + v1396
	v1399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1397)), 0, 1))))
	if v1393 == v1396 {
		goto L393
	} else {
		goto L394
	}
L392:
	;
	switch v1438 - int32(10) {
	case 0, 3:
		goto L404
	default:
		v1474 = v1433
		v1475 = v1436
		v1476 = v1438
		goto L403
	}
L393:
	;
	v1433 = v1393
	v1436 = v1397
	v1438 = v1399
	goto L392
L394:
	;
	goto L395
L395:
	;
	if v1399 != int32(32) {
		goto L396
	} else {
		goto L397
	}
L396:
	;
	v1433 = v1393
	v1436 = v1397
	v1438 = v1399
	goto L392
L397:
	;
	goto L398
L398:
	;
	v1405 = v1393
	v1409 = v1397
	goto L399
L399:
	;
	v1420 = int32(1)
	v1421 = v1409 + v1420
	v1425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1409+v1420)), 0, 1))))
	v1427 = v1405 - v1420
	if base.Ui32(v1427) < base.Ui32(int32(2)) {
		v1433 = v1427
		v1436 = v1421
		v1438 = v1425
		goto L392
	} else {
		goto L401
	}
L400:
	;
	v1433 = v1427
	v1436 = v1421
	v1438 = v1425
	goto L392
L401:
	;
	if v1425 == int32(32) {
		v1405 = v1427
		v1409 = v1421
		goto L399
	} else {
		goto L402
	}
L402:
	;
	goto L400
L403:
	;
	if v1476 == int32(32) {
		goto L415
	} else {
		goto L416
	}
L404:
	;
	v1450 = int32(1)
	v1451 = v1436 + v1450
	v1453 = v1433 - v1450
	if v1453 == int32(0) {
		goto L406
	} else {
		goto L407
	}
L405:
	;
	if v1465 != int32(10) {
		goto L409
	} else {
		goto L410
	}
L406:
	;
	v1464 = v1451
	v1465 = v1438
	v1466 = v1453
	goto L405
L407:
	;
	if v1438 != int32(13) {
		goto L406
	} else {
		goto L408
	}
L408:
	;
	v1458 = int32(2)
	v1461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1451)), 0, 1))))
	v1464 = v1436 + v1458
	v1465 = v1461
	v1466 = v1433 - v1458
	goto L405
L409:
	;
	v1877 = int32(-154)
	goto L322
L410:
	;
	goto L411
L411:
	;
	if v1466 == int32(0) {
		v1857 = v1254
		goto L323
	} else {
		goto L412
	}
L412:
	;
	v1473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1464)), 0, 1))))
	v1474 = v1466
	v1475 = v1464
	v1476 = v1473
	goto L403
L413:
	;
	v1530 = v1514 - int32(1)
	if v1530 == int32(0) {
		v1857 = v1254
		goto L323
	} else {
		goto L423
	}
L414:
	;
	v1490 = v1482
	v1493 = v1475 + int32(1)
	goto L419
L415:
	;
	v1482 = v1474 - int32(1)
	if v1482 == int32(0) {
		v1857 = v1254
		goto L323
	} else {
		goto L418
	}
L416:
	;
	goto L417
L417:
	;
	v1488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1475)), 0, 1))))
	v1514 = v1474
	v1517 = v1475
	v1521 = v1488
	goto L413
L418:
	;
	goto L414
L419:
	;
	v1506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1493)), 0, 1))))
	if v1506 != int32(32) {
		v1514 = v1490
		v1517 = v1493
		v1521 = v1506
		goto L413
	} else {
		goto L421
	}
L420:
	;
	v1857 = v1254
	goto L323
L421:
	;
	v1509 = int32(1)
	v1512 = v1490 - v1509
	if v1512 != 0 {
		v1490 = v1512
		v1493 = v1493 + v1509
		goto L419
	} else {
		goto L422
	}
L422:
	;
	goto L420
L423:
	;
	v1533 = int32(1)
	v1534 = v1517 + v1533
	v1536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1534)), 0, 1))))
	if v1530 == v1533 {
		goto L425
	} else {
		goto L426
	}
L424:
	;
	switch v1575 - int32(10) {
	case 0, 3:
		goto L436
	default:
		v1611 = v1570
		v1612 = v1573
		v1613 = v1575
		goto L435
	}
L425:
	;
	v1570 = v1530
	v1573 = v1534
	v1575 = v1536
	goto L424
L426:
	;
	goto L427
L427:
	;
	if v1536 != int32(32) {
		goto L428
	} else {
		goto L429
	}
L428:
	;
	v1570 = v1530
	v1573 = v1534
	v1575 = v1536
	goto L424
L429:
	;
	goto L430
L430:
	;
	v1542 = v1530
	v1546 = v1534
	goto L431
L431:
	;
	v1557 = int32(1)
	v1558 = v1546 + v1557
	v1562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1546+v1557)), 0, 1))))
	v1564 = v1542 - v1557
	if base.Ui32(v1564) < base.Ui32(int32(2)) {
		v1570 = v1564
		v1573 = v1558
		v1575 = v1562
		goto L424
	} else {
		goto L433
	}
L432:
	;
	v1570 = v1564
	v1573 = v1558
	v1575 = v1562
	goto L424
L433:
	;
	if v1562 == int32(32) {
		v1542 = v1564
		v1546 = v1558
		goto L431
	} else {
		goto L434
	}
L434:
	;
	goto L432
L435:
	;
	if v1613 == int32(32) {
		goto L447
	} else {
		goto L448
	}
L436:
	;
	v1587 = int32(1)
	v1588 = v1573 + v1587
	v1590 = v1570 - v1587
	if v1590 == int32(0) {
		goto L438
	} else {
		goto L439
	}
L437:
	;
	if v1602 != int32(10) {
		goto L441
	} else {
		goto L442
	}
L438:
	;
	v1601 = v1588
	v1602 = v1575
	v1603 = v1590
	goto L437
L439:
	;
	if v1575 != int32(13) {
		goto L438
	} else {
		goto L440
	}
L440:
	;
	v1595 = int32(2)
	v1598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1588)), 0, 1))))
	v1601 = v1573 + v1595
	v1602 = v1598
	v1603 = v1570 - v1595
	goto L437
L441:
	;
	v1877 = int32(-154)
	goto L322
L442:
	;
	goto L443
L443:
	;
	if v1603 == int32(0) {
		v1857 = v1254
		goto L323
	} else {
		goto L444
	}
L444:
	;
	v1610 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1601)), 0, 1))))
	v1611 = v1603
	v1612 = v1601
	v1613 = v1610
	goto L435
L445:
	;
	v1667 = v1521 & int32(255)
	v1669 = base.B2i32(v1667 != int32(61))
	if v1667 != int32(61) {
		goto L455
	} else {
		goto L456
	}
L446:
	;
	v1627 = v1619
	v1630 = v1612 + int32(1)
	goto L451
L447:
	;
	v1619 = v1611 - int32(1)
	if v1619 == int32(0) {
		v1857 = v1254
		goto L323
	} else {
		goto L450
	}
L448:
	;
	goto L449
L449:
	;
	v1625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1612)), 0, 1))))
	v1651 = v1611
	v1654 = v1612
	v1655 = v1625
	goto L445
L450:
	;
	goto L446
L451:
	;
	v1643 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+v1630)), 0, 1))))
	if v1643 != int32(32) {
		v1651 = v1627
		v1654 = v1630
		v1655 = v1643
		goto L445
	} else {
		goto L453
	}
L452:
	;
	v1857 = v1254
	goto L323
L453:
	;
	v1646 = int32(1)
	v1649 = v1627 - v1646
	if v1649 != 0 {
		v1627 = v1649
		v1630 = v1630 + v1646
		goto L451
	} else {
		goto L454
	}
L454:
	;
	goto L452
L455:
	;
	if base.Ui32(v1251) < base.Ui32(int32(43)) {
		goto L458
	} else {
		goto L459
	}
L456:
	;
	if v1655&int32(255) == int32(61) {
		goto L455
	} else {
		goto L457
	}
L457:
	;
	v1877 = int32(-154)
	goto L322
L458:
	;
	v1877 = int32(-154)
	goto L322
L459:
	;
	goto L460
L460:
	;
	v1679 = v1383 & int32(255)
	if base.Ui32(v1679) < base.Ui32(int32(43)) {
		goto L461
	} else {
		goto L462
	}
L461:
	;
	v1877 = int32(-154)
	goto L322
L462:
	;
	goto L463
L463:
	;
	if base.Ui32(v1667) < base.Ui32(int32(43)) {
		goto L464
	} else {
		goto L465
	}
L464:
	;
	v1877 = int32(-154)
	goto L322
L465:
	;
	goto L466
L466:
	;
	v1687 = v1655 & int32(255)
	if base.Ui32(v1687) < base.Ui32(int32(43)) {
		goto L467
	} else {
		goto L468
	}
L467:
	;
	v1877 = int32(-154)
	goto L322
L468:
	;
	goto L469
L469:
	;
	if base.Ui32(int32(122)) < base.Ui32(v1251) {
		goto L470
	} else {
		goto L471
	}
L470:
	;
	v1877 = int32(-154)
	goto L322
L471:
	;
	goto L472
L472:
	;
	if base.Ui32(int32(122)) < base.Ui32(v1679) {
		goto L473
	} else {
		goto L474
	}
L473:
	;
	v1877 = int32(-154)
	goto L322
L474:
	;
	goto L475
L475:
	;
	if base.Ui32(int32(122)) < base.Ui32(v1667) {
		goto L476
	} else {
		goto L477
	}
L476:
	;
	v1877 = int32(-154)
	goto L322
L477:
	;
	goto L478
L478:
	;
	if base.Ui32(int32(122)) < base.Ui32(v1687) {
		goto L479
	} else {
		goto L480
	}
L479:
	;
	v1877 = int32(-154)
	goto L322
L480:
	;
	goto L481
L481:
	;
	v1703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1089)), 0, 4)))
	v1705 = v1117 + int32(1)
	if base.Ui32(v1703) < base.Ui32(v1705+v1669+base.B2i32(v1687 != int32(61))) {
		v1857 = v1254
		goto L323
	} else {
		goto L482
	}
L482:
	;
	v1711 = int32(15943280)
	v1713 = int32(43)
	v1715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1711+v1679-v1713)), 0, 1))))
	v1719 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251+v1711-v1713)), 0, 1))))
	v1720 = int32(0)
	v1723 = base.B2i32(v1667 == int32(61))
	if v1723 == v1720 {
		goto L483
	} else {
		goto L484
	}
L483:
	;
	v1728 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667+int32(15943237))), 0, 1))))
	v1729 = v1728
	goto L485
L484:
	;
	v1729 = v1720
	goto L485
L485:
	;
	v1731 = base.B2i32(v1687 == int32(61))
	if v1731 == int32(0) {
		goto L486
	} else {
		goto L487
	}
L486:
	;
	v1736 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687+int32(15943237))), 0, 1))))
	v1737 = v1736
	goto L488
L487:
	;
	v1737 = v1720
	goto L488
L488:
	;
	v1738 = int32(255)
	if v1719&v1738 == v1738 {
		goto L489
	} else {
		goto L490
	}
L489:
	;
	v1877 = int32(-154)
	goto L322
L490:
	;
	goto L491
L491:
	;
	v1743 = int32(255)
	if v1715&v1743 == v1743 {
		goto L492
	} else {
		goto L493
	}
L492:
	;
	v1877 = int32(-154)
	goto L322
L493:
	;
	goto L494
L494:
	;
	if v1729 == int32(255) {
		goto L495
	} else {
		goto L496
	}
L495:
	;
	v1877 = int32(-154)
	goto L322
L496:
	;
	goto L497
L497:
	;
	if v1737 == int32(255) {
		v1857 = int32(-154)
		goto L323
	} else {
		goto L498
	}
L498:
	;
	v1761 = v1719<<(uint(int32(2))%32) | int32(base.Ui32(v1715&int32(240))>>(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090+v1117)), 0, 1))) = uint8(v1761)
	if v1723 == int32(0) {
		goto L499
	} else {
		goto L500
	}
L499:
	;
	v1768 = int32(2)
	v1770 = v1715<<(uint(int32(4))%32) | int32(base.Ui32(v1729)>>(uint(v1768)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090+v1705)), 0, 1))) = uint8(v1770)
	v1774 = v1117 + v1768
	goto L501
L500:
	;
	v1774 = v1705
	goto L501
L501:
	;
	if v1687 == int32(61) {
		goto L502
	} else {
		goto L503
	}
L502:
	;
	v1816 = v1774
	goto L325
L503:
	;
	goto L504
L504:
	;
	v1775 = int32(1)
	v1780 = v1737 | v1729<<(uint(int32(6))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090+v1774)), 0, 1))) = uint8(v1780)
	v1783 = v1774 + v1775
	v1785 = v1651 - v1775
	if base.Ui32(int32(3)) < base.Ui32(v1785) {
		v1108 = v1785
		v1112 = v1654 + v1775
		v1117 = v1783
		goto L328
	} else {
		goto L505
	}
L505:
	;
	goto L329
L506:
	;
	v1816 = v1798
	goto L325
L507:
	;
	v1825 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090+v1816)), 0, 1))) = uint8(v1825)
	v1837 = v1816
	goto L324
L508:
	;
	v1880 = int32(-132)
	F_WOLFSSL_ERROR_LINE(m, v1880, int32(8535809), int32(24117), int32(8706730), int32(0))
	mBase = m.M
	v1887 = m.ExcPending
	if v1887 != 0 {
		goto L215
	} else {
		goto L509
	}
L509:
	;
	v2517 = v1880
	goto L1
L510:
	;
	v1891 = int32(-132)
	F_WOLFSSL_ERROR_LINE(m, v1891, int32(8535809), int32(24124), int32(8706730), int32(0))
	mBase = m.M
	v1898 = m.ExcPending
	if v1898 != 0 {
		goto L215
	} else {
		goto L511
	}
L511:
	;
	v2517 = v1891
	goto L1
L512:
	;
	v1913 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 244, 4))) = v1913
	v1916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 0, 4)))
	v1918 = v20 + int32(244)
	v1919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 8, 4)))
	v1925 = m.G0
	v1927 = v1925 - int32(288)
	m.G0 = v1927
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 31, 1))) = uint8(v1913)
	v1931 = int32(-173)
	if v1916 == v1913 {
		v2038 = v1931
		goto L516
	} else {
		goto L517
	}
L513:
	;
	goto L514
L514:
	;
	if (v1024^int32(1))&base.B2i32(v876 != int32(15941616)) != 0 {
		goto L562
	} else {
		goto L563
	}
L515:
	;
	if l6 == int32(0) {
		v2517 = v1913
		goto L1
	} else {
		goto L560
	}
L516:
	;
	m.G0 = v1927 + int32(288)
	goto L515
L517:
	;
	if v1918 == int32(0) {
		v2038 = v1931
		goto L516
	} else {
		goto L518
	}
L518:
	;
	v1936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 24, 4))) = v1936
	v1939 = v1927 + int32(32)
	v1940 = int32(0)
	base.MemoryFill(m, v1939, v1940, int32(252))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 160, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 132, 4))) = int32(2)
	v1947 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 84, 1))) = uint8(v1947)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 68, 4))) = v1927 + int32(31)
	v1959 = F_GetASN_Items(m, int32(15940496), v1939, int32(9), v1947, v1916, v1927+int32(24), v1919)
	mBase = m.M
	v1962 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 31, 1))))
	if base.Ui32(v1947) < base.Ui32(v1962) {
		goto L519
	} else {
		goto L520
	}
L519:
	;
	v1965 = int32(-140)
	goto L521
L520:
	;
	v1965 = v1940
	goto L521
L521:
	;
	if v1959 != 0 {
		goto L522
	} else {
		goto L523
	}
L522:
	;
	v1966 = v1959
	goto L524
L523:
	;
	v1966 = v1965
	goto L524
L524:
	;
	if v1966 != 0 {
		v2038 = v1966
		goto L516
	} else {
		goto L525
	}
L525:
	;
	v1968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 136, 4)))
	if v1959 != 0 {
		goto L532
	} else {
		goto L533
	}
L526:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(248))), 0, 4))) = v1969
	v2032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 0, 4))) = v2032 - v1916
	v2035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 240, 4)))
	v2038 = v2035
	goto L516
L527:
	;
	v2038 = int32(-140)
	goto L516
L528:
	;
	v2023 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 197, 1))))
	v2024 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 169, 1))))
	if v2023|v2024 == int32(0) {
		goto L526
	} else {
		goto L559
	}
L529:
	;
	if v1969 != int32(826901527) {
		goto L526
	} else {
		goto L551
	}
L530:
	;
	v1991 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 225, 1))))
	if v1991 == int32(0) {
		goto L543
	} else {
		goto L544
	}
L531:
	;
	v1983 = int32(-140)
	v1984 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 197, 1))))
	if v1984 == int32(0) {
		v2038 = v1983
		goto L516
	} else {
		goto L541
	}
L532:
	;
	v1969 = int32(9)
	goto L534
L533:
	;
	v1969 = v1968
	goto L534
L534:
	;
	if v1969 <= int32(2058777634) {
		goto L535
	} else {
		goto L536
	}
L535:
	;
	switch v1969 - int32(2025223203) {
	case 0:
		goto L531
	case 1, 2, 3, 4:
		goto L526
	case 5:
		goto L530
	default:
		goto L529
	}
L536:
	;
	goto L537
L537:
	;
	if v1969 == int32(2058777635) {
		goto L528
	} else {
		goto L538
	}
L538:
	;
	if v1969 != int32(2140104148) {
		goto L526
	} else {
		goto L539
	}
L539:
	;
	v1978 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 197, 1))))
	v1979 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 169, 1))))
	if v1978|v1979 == int32(0) {
		goto L526
	} else {
		goto L540
	}
L540:
	;
	goto L527
L541:
	;
	v1987 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 169, 1))))
	if v1987 == int32(0) {
		goto L526
	} else {
		goto L542
	}
L542:
	;
	v2038 = v1983
	goto L516
L543:
	;
	v1996 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 197, 1))))
	if v1996 != 0 {
		goto L546
	} else {
		goto L547
	}
L544:
	;
	goto L545
L545:
	;
	v2000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 200, 4)))
	v2001 = v1916 + v2000
	v2002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 208, 4)))
	v2003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 204, 4)))
	v2012 = F_DecodeRsaPssParams(m, v2001, v2002+(v2003-v2001), v1927+int32(20), v1927+int32(16), v1927+int32(12))
	mBase = m.M
	if v2012 != 0 {
		v2038 = int32(-140)
		goto L516
	} else {
		goto L550
	}
L546:
	;
	v1997 = int32(-140)
	goto L548
L547:
	;
	v1997 = int32(0)
	goto L548
L548:
	;
	if v1997 == int32(0) {
		goto L526
	} else {
		goto L549
	}
L549:
	;
	v2038 = v1997
	goto L516
L550:
	;
	goto L526
L551:
	;
	v2017 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 197, 1))))
	if v2017 != 0 {
		goto L552
	} else {
		goto L553
	}
L552:
	;
	v2018 = int32(-140)
	goto L554
L553:
	;
	v2018 = int32(0)
	goto L554
L554:
	;
	goto L556
L556:
	;
	goto L557
L557:
	;
	if v2018 == int32(0) {
		goto L526
	} else {
		goto L558
	}
L558:
	;
	v2038 = v2018
	goto L516
L559:
	;
	goto L527
L560:
	;
	if v2038 < int32(0) {
		v2517 = v1913
		goto L1
	} else {
		goto L561
	}
L561:
	;
	v2046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v2046
	v2517 = v1913
	goto L1
L562:
	;
	v2517 = int32(0)
	goto L1
L563:
	;
	goto L564
L564:
	;
	if l5 == int32(0) {
		goto L567
	} else {
		goto L568
	}
L565:
	;
	F_wolfSSL_ERR_put_error(m, int32(9), int32(0), int32(-510), int32(8706730), int32(24261))
	mBase = m.M
	v2428 = m.ExcPending
	if v2428 != 0 {
		goto L215
	} else {
		goto L687
	}
L566:
	;
	F_wolfSSL_ERR_put_error(m, int32(9), int32(0), int32(-509), int32(8706730), int32(24268))
	mBase = m.M
	v2418 = m.ExcPending
	if v2418 != 0 {
		goto L215
	} else {
		goto L686
	}
L567:
	;
	v2517 = int32(-176)
	goto L1
L568:
	;
	v2056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if v2056 == int32(0) {
		goto L567
	} else {
		goto L569
	}
L569:
	;
	v2061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	v2062 = m.T0[v2056].(func(*base.Module, int32, int32, int32, int32) int32)(m, v20, int32(80), int32(0), v2061)
	mBase = m.M
	v2063 = m.ExcPending
	if v2063 != 0 {
		goto L215
	} else {
		goto L570
	}
L570:
	;
	if v2062 < int32(0) {
		goto L566
	} else {
		goto L571
	}
L571:
	;
	if v876 == int32(15941616) {
		goto L574
	} else {
		goto L575
	}
L572:
	;
	v2331 = int32(0)
	v2334 = base.AtomicFence(m)
	if v20&int32(3) == v2331 {
		v2383 = v20
		v2384 = v2062
		goto L662
	} else {
		goto L663
	}
L573:
	;
	if v2326 != 0 {
		v2420 = v2326
		goto L565
	} else {
		goto L659
	}
L574:
	;
	v2068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 0, 4)))
	v2069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 8, 4)))
	v2070 = F_wc_DecryptPKCS8Key(m, v2068, v2069, v20, v2062)
	mBase = m.M
	v2071 = m.ExcPending
	if v2071 != 0 {
		goto L215
	} else {
		goto L577
	}
L575:
	;
	goto L576
L576:
	;
	if v2062 == int32(0) {
		goto L629
	} else {
		goto L630
	}
L577:
	;
	if v2070 <= int32(0) {
		v2326 = v2070
		goto L573
	} else {
		goto L578
	}
L578:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 8, 4))) = v2070
	v2075 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 244, 4))) = v2075
	v2077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 0, 4)))
	v2079 = v20 + int32(244)
	v2085 = m.G0
	v2087 = v2085 - int32(288)
	m.G0 = v2087
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 31, 1))) = uint8(v2075)
	v2091 = int32(-173)
	if v2077 == v2075 {
		v2198 = v2091
		goto L580
	} else {
		goto L581
	}
L579:
	;
	v2202 = int32(0)
	if v2198 < v2202 {
		goto L624
	} else {
		goto L625
	}
L580:
	;
	m.G0 = v2087 + int32(288)
	goto L579
L581:
	;
	if v2079 == int32(0) {
		v2198 = v2091
		goto L580
	} else {
		goto L582
	}
L582:
	;
	v2096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2079)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 24, 4))) = v2096
	v2099 = v2087 + int32(32)
	v2100 = int32(0)
	base.MemoryFill(m, v2099, v2100, int32(252))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 160, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 132, 4))) = int32(2)
	v2107 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 84, 1))) = uint8(v2107)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 68, 4))) = v2087 + int32(31)
	v2119 = F_GetASN_Items(m, int32(15940496), v2099, int32(9), v2107, v2077, v2087+int32(24), v2070)
	mBase = m.M
	v2122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 31, 1))))
	if base.Ui32(v2107) < base.Ui32(v2122) {
		goto L583
	} else {
		goto L584
	}
L583:
	;
	v2125 = int32(-140)
	goto L585
L584:
	;
	v2125 = v2100
	goto L585
L585:
	;
	if v2119 != 0 {
		goto L586
	} else {
		goto L587
	}
L586:
	;
	v2126 = v2119
	goto L588
L587:
	;
	v2126 = v2125
	goto L588
L588:
	;
	if v2126 != 0 {
		v2198 = v2126
		goto L580
	} else {
		goto L589
	}
L589:
	;
	v2128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 136, 4)))
	if v2119 != 0 {
		goto L596
	} else {
		goto L597
	}
L590:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(248))), 0, 4))) = v2129
	v2192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2079)), 0, 4))) = v2192 - v2077
	v2195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 240, 4)))
	v2198 = v2195
	goto L580
L591:
	;
	v2198 = int32(-140)
	goto L580
L592:
	;
	v2183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 197, 1))))
	v2184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 169, 1))))
	if v2183|v2184 == int32(0) {
		goto L590
	} else {
		goto L623
	}
L593:
	;
	if v2129 != int32(826901527) {
		goto L590
	} else {
		goto L615
	}
L594:
	;
	v2151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 225, 1))))
	if v2151 == int32(0) {
		goto L607
	} else {
		goto L608
	}
L595:
	;
	v2143 = int32(-140)
	v2144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 197, 1))))
	if v2144 == int32(0) {
		v2198 = v2143
		goto L580
	} else {
		goto L605
	}
L596:
	;
	v2129 = int32(9)
	goto L598
L597:
	;
	v2129 = v2128
	goto L598
L598:
	;
	if v2129 <= int32(2058777634) {
		goto L599
	} else {
		goto L600
	}
L599:
	;
	switch v2129 - int32(2025223203) {
	case 0:
		goto L595
	case 1, 2, 3, 4:
		goto L590
	case 5:
		goto L594
	default:
		goto L593
	}
L600:
	;
	goto L601
L601:
	;
	if v2129 == int32(2058777635) {
		goto L592
	} else {
		goto L602
	}
L602:
	;
	if v2129 != int32(2140104148) {
		goto L590
	} else {
		goto L603
	}
L603:
	;
	v2138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 197, 1))))
	v2139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 169, 1))))
	if v2138|v2139 == int32(0) {
		goto L590
	} else {
		goto L604
	}
L604:
	;
	goto L591
L605:
	;
	v2147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 169, 1))))
	if v2147 == int32(0) {
		goto L590
	} else {
		goto L606
	}
L606:
	;
	v2198 = v2143
	goto L580
L607:
	;
	v2156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 197, 1))))
	if v2156 != 0 {
		goto L610
	} else {
		goto L611
	}
L608:
	;
	goto L609
L609:
	;
	v2160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 200, 4)))
	v2161 = v2077 + v2160
	v2162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 208, 4)))
	v2163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 204, 4)))
	v2172 = F_DecodeRsaPssParams(m, v2161, v2162+(v2163-v2161), v2087+int32(20), v2087+int32(16), v2087+int32(12))
	mBase = m.M
	if v2172 != 0 {
		v2198 = int32(-140)
		goto L580
	} else {
		goto L614
	}
L610:
	;
	v2157 = int32(-140)
	goto L612
L611:
	;
	v2157 = int32(0)
	goto L612
L612:
	;
	if v2157 == int32(0) {
		goto L590
	} else {
		goto L613
	}
L613:
	;
	v2198 = v2157
	goto L580
L614:
	;
	goto L590
L615:
	;
	v2177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 197, 1))))
	if v2177 != 0 {
		goto L616
	} else {
		goto L617
	}
L616:
	;
	v2178 = int32(-140)
	goto L618
L617:
	;
	v2178 = int32(0)
	goto L618
L618:
	;
	goto L620
L620:
	;
	goto L621
L621:
	;
	if v2178 == int32(0) {
		goto L590
	} else {
		goto L622
	}
L622:
	;
	v2198 = v2178
	goto L580
L623:
	;
	goto L591
L624:
	;
	v2205 = v2198
	goto L626
L625:
	;
	v2205 = v2202
	goto L626
L626:
	;
	if l6 == int32(0) {
		v2326 = v2205
		goto L573
	} else {
		goto L627
	}
L627:
	;
	if v2198 < int32(0) {
		v2326 = v2205
		goto L573
	} else {
		goto L628
	}
L628:
	;
	v2210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v2210
	goto L572
L629:
	;
	v2420 = int32(-176)
	goto L565
L630:
	;
	goto L631
L631:
	;
	v2215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 0, 4)))
	v2216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 8, 4)))
	v2221, v2221__h = 0x0, 0x0
	v2223 = m.G0
	v2225 = v2223 - int32(32)
	m.G0 = v2225
	v2227 = int32(-173)
	if l5 == int32(0) {
		v2282 = v2227
		goto L633
	} else {
		goto L634
	}
L632:
	;
	v2288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
	if v2288 == int32(7) {
		goto L650
	} else {
		goto L651
	}
L633:
	;
	m.G0 = v2225 + int32(32)
	goto L632
L634:
	;
	if v2215 == int32(0) {
		v2282 = v2227
		goto L633
	} else {
		goto L635
	}
L635:
	;
	if v20 == int32(0) {
		v2282 = v2227
		goto L633
	} else {
		goto L636
	}
L636:
	;
	v2234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
	if v2234 == int32(0) {
		v2282 = v2227
		goto L633
	} else {
		goto L637
	}
L637:
	;
	v2237 = int32(-132)
	v2239 = l5 + int32(104)
	v2240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v2242 = l5 + int32(20)
	v2243 = F_Base16_Decode(m, v2239, v2240, v2239, v2242)
	mBase = m.M
	if v2243 != 0 {
		v2282 = v2237
		goto L633
	} else {
		goto L638
	}
L638:
	;
	v2244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 0, 4)))
	if base.Ui32(v2244) < base.Ui32(int32(8)) {
		v2282 = v2237
		goto L633
	} else {
		goto L639
	}
L639:
	;
	v2247, v2247__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v2225, int32(16), v2247, v2247__h)
	base.Simd_p_v128_store(m, v2225, int32(0), v2221, v2221__h)
	v2254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
	v2255 = F_wc_PBKDF1(m, v2225, v20, v2062, v2239, int32(8), int32(1), v2254, int32(3))
	mBase = m.M
	if v2255 != 0 {
		v2282 = v2255
		goto L633
	} else {
		goto L640
	}
L640:
	;
	v2257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
	if v2257 == int32(8) {
		goto L641
	} else {
		goto L642
	}
L641:
	;
	v2260 = F_wc_Des_CbcDecryptWithKey(m, v2215, v2215, v2216, v2225, v2239)
	mBase = m.M
	v2261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
	v2262 = v2261
	v2263 = v2260
	goto L643
L642:
	;
	v2262 = v2257
	v2263 = int32(0)
	goto L643
L643:
	;
	if v2262 == int32(7) {
		goto L644
	} else {
		goto L645
	}
L644:
	;
	v2266 = F_wc_Des3_CbcDecryptWithKey(m, v2215, v2215, v2216, v2225, v2239)
	mBase = m.M
	v2267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
	v2268 = v2266
	v2269 = v2267
	goto L646
L645:
	;
	v2268 = v2263
	v2269 = v2262
	goto L646
L646:
	;
	if v2269 == int32(2) {
		goto L647
	} else {
		goto L648
	}
L647:
	;
	v2272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
	v2273 = F_wc_AesCbcDecryptWithKey(m, v2215, v2215, v2216, v2225, v2272, v2239)
	mBase = m.M
	v2274 = v2273
	goto L649
L648:
	;
	v2274 = v2268
	goto L649
L649:
	;
	v2275 = base.AtomicFence(m)
	base.Simd_p_v128_store(m, v2225, int32(16), v2221, v2221__h)
	base.Simd_p_v128_store(m, v2225, int32(0), v2221, v2221__h)
	v2280 = base.AtomicFence(m)
	v2282 = v2274
	goto L633
L650:
	;
	v2291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 8, 4)))
	if base.Ui32(v2291) < base.Ui32(int32(9)) {
		v2326 = v2282
		goto L573
	} else {
		goto L653
	}
L651:
	;
	v2310 = v2288
	goto L652
L652:
	;
	if v2310 != int32(2) {
		v2326 = v2282
		goto L573
	} else {
		goto L656
	}
L653:
	;
	if v2291&int32(7) == int32(0) {
		v2326 = v2282
		goto L573
	} else {
		goto L654
	}
L654:
	;
	v2298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 0, 4)))
	v2302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2298+v2291-int32(1))), 0, 1))))
	if base.Ui32(int32(7)) < base.Ui32(v2302) {
		v2326 = v2282
		goto L573
	} else {
		goto L655
	}
L655:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 8, 4))) = v2291 - v2302
	v2307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
	v2310 = v2307
	goto L652
L656:
	;
	v2313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 8, 4)))
	if base.Ui32(v2313) < base.Ui32(int32(17)) {
		v2326 = v2282
		goto L573
	} else {
		goto L657
	}
L657:
	;
	v2316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 0, 4)))
	v2320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2316+v2313-int32(1))), 0, 1))))
	if base.Ui32(int32(16)) < base.Ui32(v2320) {
		v2326 = v2282
		goto L573
	} else {
		goto L658
	}
L658:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 8, 4))) = v2313 - v2320
	v2326 = v2282
	goto L573
L659:
	;
	goto L572
L660:
	;
	v2517 = v2331
	goto L1
L661:
	;
	goto L660
L662:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2384) {
		goto L677
	} else {
		goto L678
	}
L663:
	;
	if v2062 == int32(0) {
		goto L661
	} else {
		goto L664
	}
L664:
	;
	v2341 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v2341)
	v2343 = int32(1)
	v2344 = v2062 - v2343
	v2346 = v20 + v2343
	if v2346&int32(3) == v2341 {
		goto L665
	} else {
		goto L666
	}
L665:
	;
	v2383 = v2346
	v2384 = v2344
	goto L662
L666:
	;
	goto L667
L667:
	;
	if v2344 == int32(0) {
		goto L661
	} else {
		goto L668
	}
L668:
	;
	v2353 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))) = uint8(v2353)
	v2355 = int32(2)
	v2356 = v2062 - v2355
	v2358 = v20 + v2355
	if v2358&int32(3) == v2353 {
		goto L669
	} else {
		goto L670
	}
L669:
	;
	v2383 = v2358
	v2384 = v2356
	goto L662
L670:
	;
	goto L671
L671:
	;
	if v2356 == int32(0) {
		goto L661
	} else {
		goto L672
	}
L672:
	;
	v2365 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))) = uint8(v2365)
	v2367 = int32(3)
	v2368 = v2062 - v2367
	v2370 = v20 + v2367
	if v2370&v2367 == v2365 {
		goto L673
	} else {
		goto L674
	}
L673:
	;
	v2383 = v2370
	v2384 = v2368
	goto L662
L674:
	;
	goto L675
L675:
	;
	if v2368 == int32(0) {
		goto L661
	} else {
		goto L676
	}
L676:
	;
	v2377 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))) = uint8(v2377)
	v2379 = int32(4)
	v2383 = v20 + v2379
	v2384 = v2062 - v2379
	goto L662
L677:
	;
	v2390 = v2384 & int32(-4)
	if v2390 != 0 {
		goto L680
	} else {
		goto L681
	}
L678:
	;
	v2396 = v2383
	v2397 = v2384
	goto L679
L679:
	;
	if v2397 == int32(0) {
		goto L683
	} else {
		goto L684
	}
L680:
	;
	base.MemoryFill(m, v2383, int32(0), v2390)
	goto L682
L681:
	;
	goto L682
L682:
	;
	v2396 = v2383 + v2390
	v2397 = v2384 & int32(3)
	goto L679
L683:
	;
	v2405 = base.AtomicFence(m)
	goto L661
L684:
	;
	if v2397 == int32(0) {
		goto L683
	} else {
		goto L685
	}
L685:
	;
	base.MemoryFill(m, v2396, int32(0), v2397)
	goto L683
L686:
	;
	v2517 = v2062
	goto L1
L687:
	;
	v2431 = base.AtomicFence(m)
	if v20&int32(3) == int32(0) {
		v2480 = v20
		v2481 = v2062
		goto L690
	} else {
		goto L691
	}
L688:
	;
	v2517 = v2420
	goto L1
L689:
	;
	goto L688
L690:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2481) {
		goto L705
	} else {
		goto L706
	}
L691:
	;
	if v2062 == int32(0) {
		goto L689
	} else {
		goto L692
	}
L692:
	;
	v2438 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v2438)
	v2440 = int32(1)
	v2441 = v2062 - v2440
	v2443 = v20 + v2440
	if v2443&int32(3) == v2438 {
		goto L693
	} else {
		goto L694
	}
L693:
	;
	v2480 = v2443
	v2481 = v2441
	goto L690
L694:
	;
	goto L695
L695:
	;
	if v2441 == int32(0) {
		goto L689
	} else {
		goto L696
	}
L696:
	;
	v2450 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))) = uint8(v2450)
	v2452 = int32(2)
	v2453 = v2062 - v2452
	v2455 = v20 + v2452
	if v2455&int32(3) == v2450 {
		goto L697
	} else {
		goto L698
	}
L697:
	;
	v2480 = v2455
	v2481 = v2453
	goto L690
L698:
	;
	goto L699
L699:
	;
	if v2453 == int32(0) {
		goto L689
	} else {
		goto L700
	}
L700:
	;
	v2462 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))) = uint8(v2462)
	v2464 = int32(3)
	v2465 = v2062 - v2464
	v2467 = v20 + v2464
	if v2467&v2464 == v2462 {
		goto L701
	} else {
		goto L702
	}
L701:
	;
	v2480 = v2467
	v2481 = v2465
	goto L690
L702:
	;
	goto L703
L703:
	;
	if v2465 == int32(0) {
		goto L689
	} else {
		goto L704
	}
L704:
	;
	v2474 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))) = uint8(v2474)
	v2476 = int32(4)
	v2480 = v20 + v2476
	v2481 = v2062 - v2476
	goto L690
L705:
	;
	v2487 = v2481 & int32(-4)
	if v2487 != 0 {
		goto L708
	} else {
		goto L709
	}
L706:
	;
	v2493 = v2480
	v2494 = v2481
	goto L707
L707:
	;
	if v2494 == int32(0) {
		goto L711
	} else {
		goto L712
	}
L708:
	;
	base.MemoryFill(m, v2480, int32(0), v2487)
	goto L710
L709:
	;
	goto L710
L710:
	;
	v2493 = v2480 + v2487
	v2494 = v2481 & int32(3)
	goto L707
L711:
	;
	v2502 = base.AtomicFence(m)
	goto L689
L712:
	;
	if v2494 == int32(0) {
		goto L711
	} else {
		goto L713
	}
L713:
	;
	base.MemoryFill(m, v2493, int32(0), v2494)
	goto L711
}
func F_ProcessBufferTryDecode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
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
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v379 int32
	_ = v379
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v493 int32
	_ = v493
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v529 int32
	_ = v529
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	v12 = m.G0
	v14 = v12 - int32(8288)
	m.G0 = v14
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4484, 4)))
	v18 = v16
	goto L3
L2:
	;
	v18 = int32(-2)
	goto L3
L3:
	;
	if l0 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v25 = int32(-173)
	if l0|l1 == int32(0) {
		v548 = v25
		goto L7
	} else {
		goto L8
	}
L5:
	;
	if v18 != int32(-2) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	goto L4
L7:
	;
	m.G0 = v14 + int32(8288)
	return v548
L8:
	;
	if l2 == int32(0) {
		v548 = v25
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if l1 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v35 = l1 + int32(396)
	goto L12
L11:
	;
	v35 = l0 + int32(96)
	goto L12
L12:
	;
	if l1 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v40 = l1 + int32(392)
	goto L15
L14:
	;
	v40 = l0 + int32(92)
	goto L15
L15:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v41 != int32(2025223203) {
		goto L21
	} else {
		goto L22
	}
L16:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v339 != 0 {
		goto L109
	} else {
		goto L110
	}
L17:
	;
	v338 = int32(1)
	goto L16
L18:
	;
	if v14 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L19:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v152 != 0 {
		v548 = v104
		goto L7
	} else {
		goto L53
	}
L20:
	;
	if v143 == int32(0) {
		goto L18
	} else {
		goto L50
	}
L21:
	;
	if v41 != 0 {
		v143 = v41
		v145 = int32(0)
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(8))), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v49 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8284, 4))) = v49
	v54 = v14 + int32(8284)
	v56 = m.G0
	v58 = v56 - int32(304)
	m.G0 = v58
	v60 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 15, 1))) = uint8(v60)
	if v48 == v49 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	goto L23
L25:
	;
	if v104 != 0 {
		goto L19
	} else {
		goto L40
	}
L26:
	;
	if v99&int32(1) != 0 {
		goto L32
	} else {
		goto L33
	}
L27:
	;
	base.MemoryFill(m, v58+int32(16), int32(0), int32(280))
	v98 = int32(-173)
	v99 = int32(1)
	goto L26
L28:
	;
	if v14 == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	if v54 == int32(0) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v70 = int32(0)
	v71 = F_ToTraditionalInline_ex2(m, v48, v14, v47, v58+int32(8), v70)
	mBase = m.M
	v73 = v58 + int32(16)
	base.MemoryFill(m, v73, v70, int32(280))
	v77 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 68, 1))) = uint8(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 52, 4))) = v58 + int32(15)
	v87 = F_GetASN_Items(m, int32(15942032), v73, int32(10), v77, v48, v14, v47)
	mBase = m.M
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 15, 1))))
	v98 = v87
	v99 = base.B2i32(base.Ui32(v77) < base.Ui32(v88))
	goto L26
L31:
	;
	m.G0 = v58 + int32(304)
	goto L25
L32:
	;
	v103 = int32(-140)
	goto L34
L33:
	;
	v103 = v98
	goto L34
L34:
	;
	if v98 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v104 = v98
	goto L37
L36:
	;
	v104 = v103
	goto L37
L37:
	;
	if v104 != 0 {
		goto L31
	} else {
		goto L38
	}
L38:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v105
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 100, 4)))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+(v107-v105))), 0, 1))))
	if v110 != 0 {
		goto L31
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v105 - int32(1)
	goto L31
L40:
	;
	if l1 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v122 = l1 + int32(842)
	goto L43
L42:
	;
	v122 = l0 + int32(134)
	goto L43
L43:
	;
	v123 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(2025223203)
	v126 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v126)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v128
	if l1 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	if v128 < v123 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 805, 1))))
	if v132&int32(3) != 0 {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 808, 4))) = v135 & int32(-2)
	goto L44
L47:
	;
	v548 = int32(-409)
	goto L7
L48:
	;
	goto L49
L49:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v143 = v141
	v145 = int32(1)
	goto L20
L50:
	;
	if v143 == int32(2025223208) {
		goto L17
	} else {
		goto L51
	}
L51:
	;
	if v143 != int32(826901527) {
		v338 = v145
		goto L16
	} else {
		goto L52
	}
L52:
	;
	goto L18
L53:
	;
	goto L18
L54:
	;
	if v175 != 0 {
		goto L17
	} else {
		goto L61
	}
L55:
	;
	v175 = int32(-173)
	goto L54
L56:
	;
	goto L57
L57:
	;
	v158 = int32(0)
	base.MemoryFill(m, v14, v158, int32(8272))
	v171 = F_sp_init_multi(m, v14+int32(6208), v14+int32(24), v14+int32(2084), v14+int32(4144), v158, v158)
	mBase = m.M
	if v171 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v175 = int32(-125)
	goto L54
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = l4
	v175 = int32(0)
	goto L54
L61:
	;
	v176 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8284, 4))) = v176
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v180 = v14 + int32(8284)
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v185 = m.G0
	v187 = v185 - int32(256)
	m.G0 = v187
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 15, 1))) = uint8(v176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4))) = v176
	v208 = F_ToTraditionalInline_ex2(m, v178, v180, v181, v187+int32(8), v187+int32(4))
	mBase = m.M
	if v176 <= v208 {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	if v14 != 0 {
		goto L105
	} else {
		goto L106
	}
L63:
	;
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))))
	v317 = v315 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))) = uint8(v317)
	goto L62
L64:
	;
	if v266 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L65:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
	v212 = int32(0)
	v214 = F_wc_ecc_get_oid(m, v211, v212, v212)
	mBase = m.M
	v215 = v214
	goto L67
L66:
	;
	v215 = v176
	goto L67
L67:
	;
	if base.B2i32(v178 != v176)&base.B2i32(v180 != v176)&base.B2i32(v14 != v176)&base.B2i32(v181 != v176) == int32(0) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	m.G0 = v187 + int32(256)
	goto L64
L69:
	;
	v266 = int32(-173)
	goto L68
L70:
	;
	goto L71
L71:
	;
	v220 = v187 + int32(16)
	base.MemoryFill(m, v220, int32(0), int32(224))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 144, 4))) = int32(3)
	v226 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 68, 1))) = uint8(v226)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 52, 4))) = v187 + int32(15)
	v236 = F_GetASN_Items(m, int32(15942176), v220, int32(8), v226, v178, v180, v181)
	mBase = m.M
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 15, 1))))
	if v238 != v226 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 80, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 84, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 220, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 224, 4)))
	v265 = F_wc_ecc_import_private_key_ex(m, v261, v262, v263, v264, v14, v260)
	mBase = m.M
	v266 = v265
	goto L68
L73:
	;
	if v242 != 0 {
		v266 = v242
		goto L68
	} else {
		goto L87
	}
L74:
	;
	v241 = int32(-140)
	goto L76
L75:
	;
	v241 = v236
	goto L76
L76:
	;
	if v236 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v242 = v236
	goto L79
L78:
	;
	v242 = v241
	goto L79
L79:
	;
	if v242 != 0 {
		goto L73
	} else {
		goto L80
	}
L80:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 125, 1))))
	if v243 == int32(0) {
		goto L73
	} else {
		goto L81
	}
L81:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 153, 1))))
	if v246 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v266 = int32(-140)
	goto L68
L83:
	;
	goto L84
L84:
	;
	v250 = int32(-172)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 148, 4)))
	v252 = int32(0)
	v255 = F_wc_ecc_get_oid(m, v251, v252, v187+int32(252))
	mBase = m.M
	if v255 < v252 {
		v266 = v250
		goto L68
	} else {
		goto L85
	}
L85:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 252, 4)))
	if v258 != 0 {
		v260 = v255
		goto L72
	} else {
		goto L86
	}
L86:
	;
	v266 = v250
	goto L68
L87:
	;
	v260 = v215
	goto L72
L88:
	;
	if l1 != 0 {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	goto L90
L90:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v14 != 0 {
		goto L100
	} else {
		goto L101
	}
L91:
	;
	v277 = l1 + int32(844)
	goto L93
L92:
	;
	v277 = l0 + int32(138)
	goto L93
L93:
	;
	v278 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 2))))
	v279 = int32(0)
	if v14 == v279 {
		v287 = v279
		goto L95
	} else {
		goto L96
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(826901527)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v287
	v291 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v291)
	if l1 == int32(0) {
		goto L63
	} else {
		goto L98
	}
L95:
	;
	goto L94
L96:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v282 == int32(0) {
		v287 = v279
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v287 = v285
	goto L95
L98:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 808, 4))) = v295 | int32(1)
	goto L62
L99:
	;
	if v299 == int32(0) {
		goto L17
	} else {
		goto L103
	}
L100:
	;
	F_sp_clear(m, v14+int32(24))
	mBase = m.M
	F_sp_clear(m, v14+int32(2084))
	mBase = m.M
	F_sp_clear(m, v14+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v14+int32(6208))
	mBase = m.M
	goto L102
L101:
	;
	goto L102
L102:
	;
	goto L99
L103:
	;
	v548 = v266
	goto L7
L104:
	;
	if v278 <= v287 {
		goto L17
	} else {
		goto L108
	}
L105:
	;
	F_sp_clear(m, v14+int32(24))
	mBase = m.M
	F_sp_clear(m, v14+int32(2084))
	mBase = m.M
	F_sp_clear(m, v14+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v14+int32(6208))
	mBase = m.M
	goto L107
L106:
	;
	goto L107
L107:
	;
	goto L104
L108:
	;
	v548 = int32(-410)
	goto L7
L109:
	;
	v343 = base.B2i32(v339 != int32(2140104148))
	goto L111
L110:
	;
	v343 = int32(0)
	goto L111
L111:
	;
	if v343 == int32(0) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	if v14 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L113:
	;
	v539 = v338
	goto L114
L114:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v542 != 0 {
		goto L185
	} else {
		goto L186
	}
L115:
	;
	if v354 != 0 {
		v548 = v354
		goto L7
	} else {
		goto L119
	}
L116:
	;
	v354 = int32(-173)
	goto L115
L117:
	;
	goto L118
L118:
	;
	v349 = int32(0)
	base.MemoryFill(m, v14, v349, int32(100))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 100, 4))) = l4
	v354 = v349
	goto L115
L119:
	;
	v355 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8284, 4))) = v355
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v359 = v14 + int32(8284)
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v364 = m.G0
	v366 = v364 - int32(144)
	m.G0 = v366
	v368 = int32(-173)
	if v357 == v355 {
		v442 = v368
		goto L122
	} else {
		goto L123
	}
L120:
	;
	v539 = int32(1)
	goto L114
L121:
	;
	if v442 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L122:
	;
	m.G0 = v366 + int32(144)
	goto L121
L123:
	;
	if v359 == int32(0) {
		v442 = v368
		goto L122
	} else {
		goto L124
	}
L124:
	;
	if v14 == int32(0) {
		v442 = v368
		goto L122
	} else {
		goto L125
	}
L125:
	;
	if v360 == int32(0) {
		v442 = v368
		goto L122
	} else {
		goto L126
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 140, 4))) = int32(2140104148)
	v379 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 136, 4))) = v379
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 132, 4))) = v379
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 128, 4))) = v379
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 124, 4))) = v379
	v399 = F_DecodeAsymKey_Assign(m, v357, v359, v360, v379, v379, v366+int32(136), v366+int32(128), v366+int32(132), v366+int32(124), v366+int32(140))
	mBase = m.M
	if v399 != 0 {
		v442 = v399
		goto L122
	} else {
		goto L127
	}
L127:
	;
	v400 = int32(32)
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 128, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 124, 4)))
	v407 = base.B2i32(base.Ui32(v401) < base.Ui32(int32(33))) & base.B2i32(base.Ui32(v404) < base.Ui32(int32(66)))
	if v407 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	if v419 != 0 {
		goto L142
	} else {
		goto L143
	}
L129:
	;
	if v419 == int32(0) {
		goto L128
	} else {
		goto L137
	}
L130:
	;
	v418 = v400
	v419 = v407
	goto L129
L131:
	;
	goto L132
L132:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 136, 4)))
	if v410 == int32(0) {
		v418 = v400
		v419 = v407
		goto L129
	} else {
		goto L133
	}
L133:
	;
	if v401 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	base.MemoryCopy(m, v366+int32(80), v410, v401)
	goto L136
L135:
	;
	goto L136
L136:
	;
	v418 = v401
	v419 = int32(1)
	goto L129
L137:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 132, 4)))
	if v422 == int32(0) {
		goto L128
	} else {
		goto L138
	}
L138:
	;
	if v404 == int32(0) {
		goto L128
	} else {
		goto L139
	}
L139:
	;
	base.MemoryCopy(m, v366, v422, v404)
	goto L128
L140:
	;
	v438 = F_wc_ed25519_import_private_key(m, v366+int32(80), v418, v366, v435, v14)
	mBase = m.M
	v442 = v438
	goto L122
L141:
	;
	if v404 != 0 {
		v435 = v404
		goto L140
	} else {
		goto L147
	}
L142:
	;
	if v407 != 0 {
		goto L141
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	if v407 != 0 {
		v435 = int32(65)
		goto L140
	} else {
		goto L146
	}
L145:
	;
	v442 = int32(-132)
	goto L122
L146:
	;
	v442 = int32(-132)
	goto L122
L147:
	;
	v434 = F_wc_ed25519_import_private_only(m, v366+int32(80), v418, v14)
	mBase = m.M
	v442 = v434
	goto L122
L148:
	;
	if l1 != 0 {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	goto L150
L150:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v14 != 0 {
		goto L172
	} else {
		goto L173
	}
L151:
	;
	v453 = l1 + int32(844)
	goto L153
L152:
	;
	v453 = l0 + int32(138)
	goto L153
L153:
	;
	v454 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(2140104148)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(32)
	v459 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v459)
	if l1 != 0 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 808, 4))) = v461 | int32(8388608)
	goto L156
L155:
	;
	goto L156
L156:
	;
	if v14 != 0 {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	if v454 <= int32(32) {
		goto L120
	} else {
		goto L170
	}
L158:
	;
	v467 = base.AtomicFence(m)
	v469 = v14 & int32(3)
	if v469 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L159:
	;
	goto L160
L160:
	;
	goto L157
L161:
	;
	v493 = base.AtomicFence(m)
	goto L160
L162:
	;
	base.MemoryFill(m, v14, int32(0), int32(104))
	goto L161
L163:
	;
	goto L164
L164:
	;
	v476 = int32(4) - v469
	if v476 != 0 {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	base.MemoryFill(m, v14, int32(0), v476)
	goto L167
L166:
	;
	goto L167
L167:
	;
	v479 = v14 + v476
	v480 = int32(0)
	base.MemoryFill(m, v479, v480, int32(100))
	if v469 == v480 {
		goto L161
	} else {
		goto L168
	}
L168:
	;
	if v469 == int32(0) {
		goto L161
	} else {
		goto L169
	}
L169:
	;
	base.MemoryFill(m, v479+int32(100), int32(0), v469)
	goto L161
L170:
	;
	v548 = int32(-410)
	goto L7
L171:
	;
	if v500 != 0 {
		v548 = v442
		goto L7
	} else {
		goto L184
	}
L172:
	;
	v503 = base.AtomicFence(m)
	v505 = v14 & int32(3)
	if v505 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L173:
	;
	goto L174
L174:
	;
	goto L171
L175:
	;
	v529 = base.AtomicFence(m)
	goto L174
L176:
	;
	base.MemoryFill(m, v14, int32(0), int32(104))
	goto L175
L177:
	;
	goto L178
L178:
	;
	v512 = int32(4) - v505
	if v512 != 0 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	base.MemoryFill(m, v14, int32(0), v512)
	goto L181
L180:
	;
	goto L181
L181:
	;
	v515 = v14 + v512
	v516 = int32(0)
	base.MemoryFill(m, v515, v516, int32(100))
	if v505 == v516 {
		goto L175
	} else {
		goto L182
	}
L182:
	;
	if v505 == int32(0) {
		goto L175
	} else {
		goto L183
	}
L183:
	;
	base.MemoryFill(m, v515+int32(100), int32(0), v505)
	goto L175
L184:
	;
	goto L120
L185:
	;
	v543 = int32(0)
	goto L187
L186:
	;
	v543 = int32(-463)
	goto L187
L187:
	;
	if v539 != 0 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v545 = v543
	goto L190
L189:
	;
	v545 = int32(-463)
	goto L190
L190:
	;
	v548 = v545
	goto L7
}
func F_prepare_resize_simple_key_cache(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	v10 = l0 + int32(108)
	v11 = F___pthread_mutex_lock(m, v10)
	mBase = m.M
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L4
L2:
	;
	goto L3
L3:
	;
	v55 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v55)
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	if v57 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L4:
	;
	v21 = m.G1
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(368))), 0, 4)))
	goto L6
L5:
	;
	goto L3
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v25 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v24
	goto L11
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v24
	goto L7
L9:
	;
	goto L10
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 84, 4))) = v24
	goto L7
L11:
	;
	v44 = F___pthread_cond_timedwait(m, v24+int32(4), v10, int32(0))
	mBase = m.M
	goto L13
L12:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v46 != 0 {
		goto L4
	} else {
		goto L15
	}
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4)))
	if v45 != 0 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	goto L5
L16:
	;
	if l1 != 0 {
		goto L70
	} else {
		goto L71
	}
L17:
	;
	v231 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v231)
	v236 = int32(1)
	goto L16
L18:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v155 != 0 {
		goto L46
	} else {
		goto L47
	}
L19:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v60 == int32(-1) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v63 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v63)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v65 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v145 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v145)
	goto L18
L22:
	;
	v72 = int32(0)
	v73 = int32(0)
	goto L23
L23:
	;
	v81 = v72
	goto L25
L25:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v73<<(uint(int32(2))%32))), 0, 4)))
	if v89 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v102 = v73 + int32(1)
	if v102 != v65 {
		v72 = v81
		v73 = v102
		goto L23
	} else {
		goto L33
	}
L27:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4)))
	v95 = F_flush_key_blocks_int(m, l0, v93, int32(3))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	goto L26
L30:
	;
	return int32(0)
L31:
	;
	if v95 == int32(0) {
		v81 = v81 + int32(1)
		goto L25
	} else {
		goto L32
	}
L32:
	;
	goto L17
L33:
	;
	v104 = int32(0)
	if v81 != 0 {
		v72 = v104
		v73 = v104
		goto L23
	} else {
		goto L34
	}
L34:
	;
	v106 = int32(0)
	v110 = v106
	v112 = v104
	v113 = v106
	goto L35
L35:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v112<<(uint(int32(2))%32))), 0, 4)))
	if v120 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v121 = int32(1)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
	v128 = F_flush_key_blocks_int(m, l0, v126, v121)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L30
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v131 = v112 + int32(1)
	if v131 != v65 {
		v135 = v110
		v136 = v131
		goto L42
	} else {
		goto L43
	}
L40:
	;
	if v128 != 0 {
		goto L17
	} else {
		goto L41
	}
L41:
	;
	v110 = v110 + v121
	v113 = v113 + v121
	goto L35
L42:
	;
	v110 = v135
	v112 = v136
	goto L35
L43:
	;
	v133 = int32(0)
	if v110 != 0 {
		v135 = v133
		v136 = v133
		goto L42
	} else {
		goto L44
	}
L44:
	;
	if v113 != 0 {
		v72 = v133
		v73 = v133
		goto L23
	} else {
		goto L45
	}
L45:
	;
	goto L21
L46:
	;
	goto L49
L47:
	;
	goto L48
L48:
	;
	v198 = int32(0)
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v199 == v198 {
		v236 = v198
		goto L16
	} else {
		goto L61
	}
L49:
	;
	v164 = m.G1
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(368))), 0, 4)))
	goto L51
L50:
	;
	goto L48
L51:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v168 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v167
	goto L56
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 84, 4))) = v167
	goto L52
L54:
	;
	goto L55
L55:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 84, 4))) = v172
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 84, 4))) = v167
	goto L52
L56:
	;
	v187 = F___pthread_cond_timedwait(m, v167+int32(4), v10, int32(0))
	mBase = m.M
	goto L58
L57:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v189 != 0 {
		goto L49
	} else {
		goto L60
	}
L58:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 84, 4)))
	if v188 != 0 {
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	goto L50
L61:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if int32(0) < v202 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v205 != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = int64(0)
	v236 = v198
	goto L16
L65:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F_my_large_free(m, v205, v206)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L30
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(-1)
	goto L64
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(0)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	F_my_free(m, v211)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L30
	} else {
		goto L69
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(0)
	goto L67
L70:
	;
	v242 = F___pthread_mutex_unlock(m, v10)
	mBase = m.M
	goto L72
L71:
	;
	goto L72
L72:
	;
	return v236
}
func F_process_int_arg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v45 int64
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int64
	_ = v63
	var v68 int32
	_ = v68
	var v74 int64
	_ = v74
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int64
	_ = v163
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v173 int64
	_ = v173
	var v178 int32
	_ = v178
	var v184 int64
	_ = v184
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int64
	_ = v306
	var v307 int64
	_ = v307
	var v309 int32
	_ = v309
	var v318 int32
	_ = v318
	var v319 int64
	_ = v319
	var v324 int32
	_ = v324
	var v328 int64
	_ = v328
	var v330 int32
	_ = v330
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v368 int32
	_ = v368
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v395 int32
	_ = v395
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v447 int32
	_ = v447
	var v453 int32
	_ = v453
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v466 int64
	_ = v466
	var v467 int64
	_ = v467
	var v469 int32
	_ = v469
	var v478 int32
	_ = v478
	var v479 int64
	_ = v479
	var v484 int32
	_ = v484
	var v488 int64
	_ = v488
	var v490 int32
	_ = v490
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v513 int32
	_ = v513
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v528 int32
	_ = v528
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v555 int32
	_ = v555
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v608 int32
	_ = v608
	var v615 int32
	_ = v615
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v627 int64
	_ = v627
	var v628 int64
	_ = v628
	var v630 int32
	_ = v630
	var v639 int32
	_ = v639
	var v640 int64
	_ = v640
	var v645 int32
	_ = v645
	var v649 int64
	_ = v649
	var v651 int32
	_ = v651
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v674 int32
	_ = v674
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v689 int32
	_ = v689
	var v698 int32
	_ = v698
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v716 int32
	_ = v716
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = l1 - l0
	if base.B2i32(base.Ui32(v14) < base.Ui32(int32(16)))|l2 != 0 {
		v18 = v12
	} else {
		v18 = l0
	}
	switch l4 - int32(100) {
	case 0, 5:
		v26 = m.G0
		v28 = v26 - int32(80)
		if int64(0) <= l3 {
			if l3 != int64(0) {
				v45 = l3
				v46 = v18
				v47 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 1))) = uint8(v47)
				v50 = v28 - int32(-64)
				if base.Ui64(int64(2147483648)) <= base.Ui64(v45) {
					v53 = v45
					v56 = v50
					for {
						v61 = v56 - int32(1)
						v63 = base.I64_div_u_s(v53, int64(10))
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v53+v63*int64(4294967286)))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))) = uint8(v68)
						if base.Ui64(int64(21474836479)) < base.Ui64(v53) {
							v53 = v63
							v56 = v61
							continue
						} else {
							break
						}
						break
					}
					if base.Ui64(v53) < base.Ui64(int64(10)) {
						v105 = v61
					} else {
						v74 = v63
						v77 = v61
						v84 = base.I32_wrap_i64(v74)
						v85 = v77
						for {
							v90 = v85 - int32(1)
							v92 = base.I32_div_u_s(v84, int32(10))
							v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v92*int32(246)+v84)&int32(255))), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v98)
							if base.Ui32(int32(9)) < base.Ui32(v84) {
								v84 = v92
								v85 = v90
								continue
							} else {
								break
							}
							break
						}
						v105 = v90
					}
				} else {
					v74 = v45
					v77 = v50
					v84 = base.I32_wrap_i64(v74)
					v85 = v77
					for {
						v90 = v85 - int32(1)
						v92 = base.I32_div_u_s(v84, int32(10))
						v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v92*int32(246)+v84)&int32(255))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v98)
						if base.Ui32(int32(9)) < base.Ui32(v84) {
							v84 = v92
							v85 = v90
							continue
						} else {
							break
						}
						break
					}
					v105 = v90
				}
				v113 = v46 - int32(1)
				v114 = v105
				for {
					v118 = int32(1)
					v119 = v113 + v118
					v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))) = uint8(v120)
					if v120 != 0 {
						v113 = v119
						v114 = v114 + v118
						continue
					} else {
						break
					}
					break
				}
				v126 = v119
			} else {
				v41 = int32(48)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))) = uint16(v41)
				v126 = v18 + int32(1)
			}
		} else {
			v33 = int32(45)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v33)
			v45 = int64(0) - l3
			v46 = v18 + int32(1)
			v47 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 1))) = uint8(v47)
			v50 = v28 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(v45) {
				v53 = v45
				v56 = v50
				for {
					v61 = v56 - int32(1)
					v63 = base.I64_div_u_s(v53, int64(10))
					v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v53+v63*int64(4294967286)))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))) = uint8(v68)
					if base.Ui64(int64(21474836479)) < base.Ui64(v53) {
						v53 = v63
						v56 = v61
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v53) < base.Ui64(int64(10)) {
					v105 = v61
				} else {
					v74 = v63
					v77 = v61
					v84 = base.I32_wrap_i64(v74)
					v85 = v77
					for {
						v90 = v85 - int32(1)
						v92 = base.I32_div_u_s(v84, int32(10))
						v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v92*int32(246)+v84)&int32(255))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v98)
						if base.Ui32(int32(9)) < base.Ui32(v84) {
							v84 = v92
							v85 = v90
							continue
						} else {
							break
						}
						break
					}
					v105 = v90
				}
			} else {
				v74 = v45
				v77 = v50
				v84 = base.I32_wrap_i64(v74)
				v85 = v77
				for {
					v90 = v85 - int32(1)
					v92 = base.I32_div_u_s(v84, int32(10))
					v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v92*int32(246)+v84)&int32(255))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v98)
					if base.Ui32(int32(9)) < base.Ui32(v84) {
						v84 = v92
						v85 = v90
						continue
					} else {
						break
					}
					break
				}
				v105 = v90
			}
			v113 = v46 - int32(1)
			v114 = v105
			for {
				v118 = int32(1)
				v119 = v113 + v118
				v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))) = uint8(v120)
				if v120 != 0 {
					v113 = v119
					v114 = v114 + v118
					continue
				} else {
					break
				}
				break
			}
			v126 = v119
		}
		v728 = v126
	default:
		v567 = int32(16)
		v576 = m.G0
		v578 = v576 - int32(80)
		if l3 == int64(0) {
			v608 = int32(48)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))) = uint16(v608)
			v727 = v18 + int32(1)
		} else {
			if l4 == int32(88) {
				v615 = int32(9692512)
			} else {
				v615 = int32(9692560)
			}
			v621 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 64, 1))) = uint8(v621)
			v624 = v578 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(l3) {
				v627 = base.I64_extend_i32_u(v567)
				v628 = l3
				v630 = v624
				for {
					v639 = v630 - int32(1)
					v640 = base.I64_div_u_s(v628, v627)
					v645 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615+base.I32_wrap_i64(v628-v640*v627))), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 1))) = uint8(v645)
					if base.Ui64(int64(2147483647)) < base.Ui64(v640) {
						v628 = v640
						v630 = v639
						continue
					} else {
						break
					}
					break
				}
				v649 = v640
				v651 = v639
			} else {
				v649 = l3
				v651 = v624
			}
			v664 = base.I32_wrap_i64(v649)
			v666 = v651 + int32(1)
			for {
				v674 = base.I32_div_u_s(v664, v567)
				v680 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615+(v664-v674*v567)&int32(255))), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666-int32(2))), 0, 1))) = uint8(v680)
				v683 = v666 - int32(1)
				if base.Ui32(v567) <= base.Ui32(v664) {
					v664 = v674
					v666 = v683
					continue
				} else {
					break
				}
				break
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v680)
			if v680 != 0 {
				v689 = int32(0)
				for {
					v698 = int32(1)
					v701 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689+v683)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v689+v698)), 0, 1))) = uint8(v701)
					v704 = v689 + v698
					if v701 != 0 {
						v689 = v704
						continue
					} else {
						break
					}
					break
				}
				v716 = v18 + v704
			} else {
				v716 = v18
			}
			v727 = v716
		}
		v728 = v727
	case 11:
		v407 = int32(8)
		v415 = m.G0
		v417 = v415 - int32(80)
		if l3 == int64(0) {
			v447 = int32(48)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))) = uint16(v447)
			v566 = v18 + int32(1)
		} else {
			v453 = int32(9692560)
			v460 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 64, 1))) = uint8(v460)
			v463 = v417 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(l3) {
				v466 = base.I64_extend_i32_u(v407)
				v467 = l3
				v469 = v463
				for {
					v478 = v469 - int32(1)
					v479 = base.I64_div_u_s(v467, v466)
					v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453+base.I32_wrap_i64(v467-v479*v466))), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 1))) = uint8(v484)
					if base.Ui64(int64(2147483647)) < base.Ui64(v479) {
						v467 = v479
						v469 = v478
						continue
					} else {
						break
					}
					break
				}
				v488 = v479
				v490 = v478
			} else {
				v488 = l3
				v490 = v463
			}
			v503 = base.I32_wrap_i64(v488)
			v505 = v490 + int32(1)
			for {
				v513 = base.I32_div_u_s(v503, v407)
				v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453+(v503-v513*v407)&int32(255))), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505-int32(2))), 0, 1))) = uint8(v519)
				v522 = v505 - int32(1)
				if base.Ui32(v407) <= base.Ui32(v503) {
					v503 = v513
					v505 = v522
					continue
				} else {
					break
				}
				break
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v519)
			if v519 != 0 {
				v528 = int32(0)
				for {
					v537 = int32(1)
					v540 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528+v522)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v528+v537)), 0, 1))) = uint8(v540)
					v543 = v528 + v537
					if v540 != 0 {
						v528 = v543
						continue
					} else {
						break
					}
					break
				}
				v555 = v18 + v543
			} else {
				v555 = v18
			}
			v566 = v555
		}
		v728 = v566
	case 12:
		v241 = int32(48)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v241)
		v243 = int32(120)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))) = uint8(v243)
		v246 = v18 + int32(2)
		v247 = int32(16)
		v255 = m.G0
		v257 = v255 - int32(80)
		if l3 == int64(0) {
			v287 = int32(48)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 2))) = uint16(v287)
			v406 = v18 + int32(3)
		} else {
			v293 = int32(9692560)
			v300 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 64, 1))) = uint8(v300)
			v303 = v257 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(l3) {
				v306 = base.I64_extend_i32_u(v247)
				v307 = l3
				v309 = v303
				for {
					v318 = v309 - int32(1)
					v319 = base.I64_div_u_s(v307, v306)
					v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293+base.I32_wrap_i64(v307-v319*v306))), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 1))) = uint8(v324)
					if base.Ui64(int64(2147483647)) < base.Ui64(v319) {
						v307 = v319
						v309 = v318
						continue
					} else {
						break
					}
					break
				}
				v328 = v319
				v330 = v318
			} else {
				v328 = l3
				v330 = v303
			}
			v343 = base.I32_wrap_i64(v328)
			v345 = v330 + int32(1)
			for {
				v353 = base.I32_div_u_s(v343, v247)
				v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293+(v343-v353*v247)&int32(255))), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345-int32(2))), 0, 1))) = uint8(v359)
				v362 = v345 - int32(1)
				if base.Ui32(v247) <= base.Ui32(v343) {
					v343 = v353
					v345 = v362
					continue
				} else {
					break
				}
				break
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))) = uint8(v359)
			if v359 != 0 {
				v368 = int32(0)
				for {
					v377 = int32(1)
					v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368+v362)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v368+v377)), 0, 1))) = uint8(v380)
					v383 = v368 + v377
					if v380 != 0 {
						v368 = v383
						continue
					} else {
						break
					}
					break
				}
				v395 = v246 + v383
			} else {
				v395 = v246
			}
			v406 = v395
		}
		v728 = v406
	case 17:
		v136 = m.G0
		v138 = v136 - int32(80)
		if int64(0) <= l3 {
		} else {
		}
		if l3 != int64(0) {
			v157 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 64, 1))) = uint8(v157)
			v160 = v138 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(l3) {
				v163 = l3
				v166 = v160
				for {
					v171 = v166 - int32(1)
					v173 = base.I64_div_u_s(v163, int64(10))
					v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v163+v173*int64(4294967286)))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))) = uint8(v178)
					if base.Ui64(int64(21474836479)) < base.Ui64(v163) {
						v163 = v173
						v166 = v171
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v163) < base.Ui64(int64(10)) {
					v215 = v171
				} else {
					v184 = v173
					v187 = v171
					v194 = base.I32_wrap_i64(v184)
					v195 = v187
					for {
						v200 = v195 - int32(1)
						v202 = base.I32_div_u_s(v194, int32(10))
						v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v202*int32(246)+v194)&int32(255))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))) = uint8(v208)
						if base.Ui32(int32(9)) < base.Ui32(v194) {
							v194 = v202
							v195 = v200
							continue
						} else {
							break
						}
						break
					}
					v215 = v200
				}
			} else {
				v184 = l3
				v187 = v160
				v194 = base.I32_wrap_i64(v184)
				v195 = v187
				for {
					v200 = v195 - int32(1)
					v202 = base.I32_div_u_s(v194, int32(10))
					v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v202*int32(246)+v194)&int32(255))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))) = uint8(v208)
					if base.Ui32(int32(9)) < base.Ui32(v194) {
						v194 = v202
						v195 = v200
						continue
					} else {
						break
					}
					break
				}
				v215 = v200
			}
			v223 = v18 - int32(1)
			v224 = v215
			for {
				v228 = int32(1)
				v229 = v223 + v228
				v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))) = uint8(v230)
				if v230 != 0 {
					v223 = v229
					v224 = v224 + v228
					continue
				} else {
					break
				}
				break
			}
			v236 = v229
		} else {
			v151 = int32(48)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))) = uint16(v151)
			v236 = v18 + int32(1)
		}
		v728 = v236
	}
	v729 = v728 - v18
	if base.Ui32(v729) <= base.Ui32(v14) {
		if v18 != v12 {
			v761 = l0
		} else {
			if base.Ui32(l2) < base.Ui32(v14) {
				v733 = l2
			} else {
				v733 = v14
			}
			if base.Ui32(v729) < base.Ui32(v733) {
				v736 = l5 & int32(4)
				v737 = v733 - v729
				if v737 != 0 {
					if v736 != 0 {
						v740 = int32(48)
					} else {
						v740 = int32(32)
					}
					base.MemoryFill(m, l0, v740, v737)
				} else {
				}
				if l4 != int32(112) {
				} else {
					if v736 == int32(0) {
					} else {
						if base.Ui32(int32(2)) <= base.Ui32(v737) {
							v748 = int32(120)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v748)
						} else {
							v750 = int32(120)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v750)
						}
						v752 = int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))) = uint8(v752)
					}
				}
				v755 = l0 + v737
			} else {
				v755 = l0
			}
			if v729 == int32(0) {
				v761 = v755
			} else {
				base.MemoryCopy(m, v755, v18, v729)
				v761 = v755
			}
		}
		v765 = v761 + v729
	} else {
		v765 = l0
	}
	m.G0 = v12 + int32(32)
	return v765
}
