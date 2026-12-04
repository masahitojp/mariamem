package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11ha_innobase13external_lockEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int64
	_ = v77
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v287 int64
	_ = v287
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v348 int32
	_ = v348
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v414 int32
	_ = v414
	var v433 int64
	_ = v433
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v462 int32
	_ = v462
	var v468 int32
	_ = v468
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v495 int32
	_ = v495
	var v515 int32
	_ = v515
	var v522 int32
	_ = v522
	var v542 int32
	_ = v542
	var v549 int32
	_ = v549
	var v569 int64
	_ = v569
	var v574 int32
	_ = v574
	var v579 int32
	_ = v579
	var v583 int32
	_ = v583
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v664 int64
	_ = v664
	var v668 int32
	_ = v668
	var v674 int32
	_ = v674
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v696 int32
	_ = v696
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v797 int64
	_ = v797
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v813 int64
	_ = v813
	var v815 int64
	_ = v815
	var v817 int64
	_ = v817
	var v819 int64
	_ = v819
	var v825 int32
	_ = v825
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v875 int32
	_ = v875
	var v900 int32
	_ = v900
	var v905 int32
	_ = v905
	var v908 int32
	_ = v908
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v918 int32
	_ = v918
	var v920 int32
	_ = v920
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v949 int64
	_ = v949
	var v953 int32
	_ = v953
	var v956 int32
	_ = v956
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v979 int32
	_ = v979
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v994 int32
	_ = v994
	var v997 int32
	_ = v997
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1011 int32
	_ = v1011
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1022 int32
	_ = v1022
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1046 int32
	_ = v1046
	var v1050 int32
	_ = v1050
	var v1053 int32
	_ = v1053
	var v1055 int32
	_ = v1055
	var v1057 int32
	_ = v1057
	var v1061 int32
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1078 int32
	_ = v1078
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1089 int32
	_ = v1089
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1103 int32
	_ = v1103
	var v1105 int32
	_ = v1105
	var v1106 int32
	_ = v1106
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1113 int32
	_ = v1113
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1122 int32
	_ = v1122
	var v1124 int32
	_ = v1124
	var v1128 int32
	_ = v1128
	var v1131 int32
	_ = v1131
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1145 int32
	_ = v1145
	var v1147 int64
	_ = v1147
	var v1148 int64
	_ = v1148
	var v1150 int64
	_ = v1150
	var v1152 int64
	_ = v1152
	var v1155 int64
	_ = v1155
	var v1157 int64
	_ = v1157
	var v1159 int64
	_ = v1159
	var v1161 int64
	_ = v1161
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1197 int32
	_ = v1197
	var v1201 int32
	_ = v1201
	var v1204 int32
	_ = v1204
	var v1206 int32
	_ = v1206
	var v1208 int32
	_ = v1208
	var v1212 int32
	_ = v1212
	var v1215 int32
	_ = v1215
	var v1218 int32
	_ = v1218
	var v1219 int32
	_ = v1219
	var v1229 int32
	_ = v1229
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1238 int32
	_ = v1238
	var v1244 int32
	_ = v1244
	var v1246 int32
	_ = v1246
	var v1258 int32
	_ = v1258
	var v1260 int32
	_ = v1260
	var v1262 int32
	_ = v1262
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1287 int32
	_ = v1287
	var v1291 int32
	_ = v1291
	var v1294 int32
	_ = v1294
	var v1296 int32
	_ = v1296
	var v1298 int32
	_ = v1298
	var v1302 int32
	_ = v1302
	var v1305 int32
	_ = v1305
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1319 int32
	_ = v1319
	var v1321 int32
	_ = v1321
	var v1324 int32
	_ = v1324
	var v1338 int32
	_ = v1338
	var v1347 int32
	_ = v1347
	var v1349 int32
	_ = v1349
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1367 int32
	_ = v1367
	var v1369 int32
	_ = v1369
	var v1375 int32
	_ = v1375
	var v1377 int32
	_ = v1377
	var v1390 int32
	_ = v1390
	var v1392 int32
	_ = v1392
	var v1404 int32
	_ = v1404
	var v1406 int32
	_ = v1406
	var v1409 int32
	_ = v1409
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1429 int32
	_ = v1429
	var v1436 int32
	_ = v1436
	var v1439 int32
	_ = v1439
	var v1444 int32
	_ = v1444
	var v1448 int32
	_ = v1448
	var v1451 int32
	_ = v1451
	var v1452 int32
	_ = v1452
	var v1456 int32
	_ = v1456
	var v1459 int32
	_ = v1459
	var v1467 int32
	_ = v1467
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1477 int32
	_ = v1477
	var v1481 int32
	_ = v1481
	var v1483 int32
	_ = v1483
	var v1489 int32
	_ = v1489
	var v1492 int32
	_ = v1492
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1496 int32
	_ = v1496
	var v1500 int32
	_ = v1500
	var v1515 int32
	_ = v1515
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1525 int32
	_ = v1525
	var v1530 int32
	_ = v1530
	var v1536 int32
	_ = v1536
	var v1547 int32
	_ = v1547
	var v1565 int32
	_ = v1565
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1581 int32
	_ = v1581
	var v1585 int32
	_ = v1585
	var v1588 int32
	_ = v1588
	var v1590 int32
	_ = v1590
	var v1592 int32
	_ = v1592
	var v1596 int32
	_ = v1596
	var v1599 int32
	_ = v1599
	var v1602 int32
	_ = v1602
	var v1603 int32
	_ = v1603
	var v1613 int32
	_ = v1613
	var v1616 int32
	_ = v1616
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1623 int32
	_ = v1623
	var v1628 int32
	_ = v1628
	var v1631 int32
	_ = v1631
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1645 int32
	_ = v1645
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1654 int32
	_ = v1654
	var v1658 int32
	_ = v1658
	var v1659 int32
	_ = v1659
	var v1664 int32
	_ = v1664
	var v1667 int32
	_ = v1667
	var v1668 int32
	_ = v1668
	var v1673 int32
	_ = v1673
	var v1678 int32
	_ = v1678
	var v1679 int32
	_ = v1679
	var v1680 int32
	_ = v1680
	var v1683 int32
	_ = v1683
	var v1684 int32
	_ = v1684
	var v1685 int32
	_ = v1685
	var v1687 int32
	_ = v1687
	var v1691 int32
	_ = v1691
	var v1692 int32
	_ = v1692
	var v1704 int32
	_ = v1704
	var v1705 int32
	_ = v1705
	var v1706 int32
	_ = v1706
	var v1714 int32
	_ = v1714
	var v1724 int32
	_ = v1724
	var v1725 int32
	_ = v1725
	var v1728 int32
	_ = v1728
	var v1730 int32
	_ = v1730
	var v1731 int32
	_ = v1731
	var v1733 int32
	_ = v1733
	var v1734 int32
	_ = v1734
	var v1738 int32
	_ = v1738
	var v1742 int32
	_ = v1742
	var v1745 int32
	_ = v1745
	var v1747 int32
	_ = v1747
	var v1749 int32
	_ = v1749
	var v1753 int32
	_ = v1753
	var v1756 int32
	_ = v1756
	var v1759 int32
	_ = v1759
	var v1760 int32
	_ = v1760
	var v1770 int32
	_ = v1770
	var v1775 int32
	_ = v1775
	var v1776 int32
	_ = v1776
	var v1806 int32
	_ = v1806
	var v1807 int32
	_ = v1807
	var v1814 int32
	_ = v1814
	var v1817 int32
	_ = v1817
	var v1835 int32
	_ = v1835
	var v1840 int32
	_ = v1840
	var v1841 int32
	_ = v1841
	var v1846 int32
	_ = v1846
	var v1851 int32
	_ = v1851
	var v1857 int32
	_ = v1857
	var v1886 int32
	_ = v1886
	var v1892 int32
	_ = v1892
	var v1893 int32
	_ = v1893
	var v1896 int32
	_ = v1896
	var v1898 int32
	_ = v1898
	var v1899 int32
	_ = v1899
	var v1903 int32
	_ = v1903
	var v1907 int32
	_ = v1907
	var v1910 int32
	_ = v1910
	var v1912 int32
	_ = v1912
	var v1914 int32
	_ = v1914
	var v1918 int32
	_ = v1918
	var v1921 int32
	_ = v1921
	var v1924 int32
	_ = v1924
	var v1925 int32
	_ = v1925
	var v1935 int32
	_ = v1935
	var v1937 int32
	_ = v1937
	var v1944 int32
	_ = v1944
	var v1963 int32
	_ = v1963
	var v1966 int32
	_ = v1966
	var v1972 int64
	_ = v1972
	var v1973 int64
	_ = v1973
	var v1975 int64
	_ = v1975
	var v1977 int64
	_ = v1977
	var v1980 int64
	_ = v1980
	var v1982 int64
	_ = v1982
	var v1984 int64
	_ = v1984
	var v1986 int64
	_ = v1986
	var v2009 int32
	_ = v2009
	var v2010 int32
	_ = v2010
	var v2013 int32
	_ = v2013
	var v2015 int32
	_ = v2015
	var v2021 int32
	_ = v2021
	var v2033 int32
	_ = v2033
	var v2034 int32
	_ = v2034
	var v2035 int32
	_ = v2035
	var v2039 int32
	_ = v2039
	var v2047 int32
	_ = v2047
	var v2049 int32
	_ = v2049
	var v2062 int32
	_ = v2062
	var v2064 int32
	_ = v2064
	var v2076 int32
	_ = v2076
	var v2077 int32
	_ = v2077
	var v2079 int32
	_ = v2079
	var v2092 int32
	_ = v2092
	var v2094 int32
	_ = v2094
	var v2110 int32
	_ = v2110
	var v2111 int32
	_ = v2111
	var v2114 int32
	_ = v2114
	var v2118 int32
	_ = v2118
	var v2122 int32
	_ = v2122
	var v2125 int32
	_ = v2125
	var v2127 int32
	_ = v2127
	var v2129 int32
	_ = v2129
	var v2133 int32
	_ = v2133
	var v2136 int32
	_ = v2136
	var v2139 int32
	_ = v2139
	var v2140 int32
	_ = v2140
	var v2150 int32
	_ = v2150
	var v2152 int32
	_ = v2152
	var v2153 int32
	_ = v2153
	var v2154 int32
	_ = v2154
	var v2155 int32
	_ = v2155
	var v2163 int32
	_ = v2163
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
	var v2182 int32
	_ = v2182
	var v2186 int32
	_ = v2186
	var v2190 int32
	_ = v2190
	var v2193 int32
	_ = v2193
	var v2195 int32
	_ = v2195
	var v2197 int32
	_ = v2197
	var v2201 int32
	_ = v2201
	var v2204 int32
	_ = v2204
	var v2207 int32
	_ = v2207
	var v2208 int32
	_ = v2208
	var v2218 int32
	_ = v2218
	var v2220 int32
	_ = v2220
	var v2221 int32
	_ = v2221
	var v2242 int32
	_ = v2242
	var v2243 int32
	_ = v2243
	var v2252 int32
	_ = v2252
	var v2253 int32
	_ = v2253
	var v2256 int32
	_ = v2256
	var v2259 int32
	_ = v2259
	var v2260 int32
	_ = v2260
	var v2262 int32
	_ = v2262
	var v2264 int32
	_ = v2264
	var v2270 int32
	_ = v2270
	var v2282 int32
	_ = v2282
	var v2294 int32
	_ = v2294
	var v2296 int32
	_ = v2296
	var v2297 int32
	_ = v2297
	var v2298 int32
	_ = v2298
	var v2299 int32
	_ = v2299
	var v2305 int32
	_ = v2305
	var v2315 int32
	_ = v2315
	var v2316 int32
	_ = v2316
	var v2320 int32
	_ = v2320
	var v2321 int32
	_ = v2321
	var v2326 int32
	_ = v2326
	var v2327 int32
	_ = v2327
	var v2332 int32
	_ = v2332
	var v2336 int32
	_ = v2336
	var v2340 int32
	_ = v2340
	var v2343 int32
	_ = v2343
	var v2345 int32
	_ = v2345
	var v2347 int32
	_ = v2347
	var v2351 int32
	_ = v2351
	var v2354 int32
	_ = v2354
	var v2357 int32
	_ = v2357
	var v2358 int32
	_ = v2358
	var v2368 int32
	_ = v2368
	var v2394 int32
	_ = v2394
	var v2395 int32
	_ = v2395
	var v2399 int32
	_ = v2399
	var v2420 int32
	_ = v2420
	var v2421 int32
	_ = v2421
	var v2422 int32
	_ = v2422
	var v2423 int32
	_ = v2423
	var v2429 int32
	_ = v2429
	var v2454 int32
	_ = v2454
	var v2455 int32
	_ = v2455
	var v2459 int32
	_ = v2459
	var v2463 int32
	_ = v2463
	var v2466 int32
	_ = v2466
	var v2468 int32
	_ = v2468
	var v2470 int32
	_ = v2470
	var v2474 int32
	_ = v2474
	var v2477 int32
	_ = v2477
	var v2480 int32
	_ = v2480
	var v2481 int32
	_ = v2481
	var v2490 int32
	_ = v2490
	var v2492 int32
	_ = v2492
	var v2493 int32
	_ = v2493
	var v2495 int32
	_ = v2495
	var v2497 int32
	_ = v2497
	var v2499 int32
	_ = v2499
	var v2501 int32
	_ = v2501
	var v2510 int32
	_ = v2510
	var v2511 int32
	_ = v2511
	var v2512 int64
	_ = v2512
	var v2513 int32
	_ = v2513
	var v2522 int32
	_ = v2522
	var v2523 int32
	_ = v2523
	var v2528 int32
	_ = v2528
	var v2529 int32
	_ = v2529
	var v2530 int32
	_ = v2530
	var v2531 int64
	_ = v2531
	var v2534 int32
	_ = v2534
	var v2535 int32
	_ = v2535
	var v2540 int32
	_ = v2540
	var v2541 int32
	_ = v2541
	var v2546 int32
	_ = v2546
	var v2547 int32
	_ = v2547
	var v2548 int32
	_ = v2548
	var v2549 int32
	_ = v2549
	var v2554 int32
	_ = v2554
	var v2555 int32
	_ = v2555
	var v2557 int32
	_ = v2557
	var v2558 int64
	_ = v2558
	var v2562 int32
	_ = v2562
	var v2565 int32
	_ = v2565
	var v2566 int32
	_ = v2566
	var v2567 int32
	_ = v2567
	var v2571 int32
	_ = v2571
	var v2572 int32
	_ = v2572
	var v2577 int32
	_ = v2577
	var v2578 int32
	_ = v2578
	var v2579 int32
	_ = v2579
	var v2580 int64
	_ = v2580
	var v2583 int32
	_ = v2583
	var v2584 int32
	_ = v2584
	var v2586 int32
	_ = v2586
	var v2587 int32
	_ = v2587
	var v2588 int32
	_ = v2588
	var v2589 int32
	_ = v2589
	var v2593 int32
	_ = v2593
	var v2595 int32
	_ = v2595
	var v2597 int32
	_ = v2597
	var v2606 int32
	_ = v2606
	var v2607 int32
	_ = v2607
	var v2608 int64
	_ = v2608
	var v2609 int32
	_ = v2609
	var v2613 int32
	_ = v2613
	var v2614 int32
	_ = v2614
	var v2624 int32
	_ = v2624
	var v2625 int32
	_ = v2625
	var v2629 int32
	_ = v2629
	var v2634 int32
	_ = v2634
	var v2637 int32
	_ = v2637
	var v2638 int32
	_ = v2638
	var v2641 int32
	_ = v2641
	var v2642 int32
	_ = v2642
	var v2643 int32
	_ = v2643
	var v2644 int32
	_ = v2644
	var v2646 int32
	_ = v2646
	var v2648 int32
	_ = v2648
	var v2650 int32
	_ = v2650
	var v2651 int32
	_ = v2651
	var v2659 int32
	_ = v2659
	var v2662 int32
	_ = v2662
	var v2680 int32
	_ = v2680
	var v2681 int32
	_ = v2681
	var v2688 int32
	_ = v2688
	var v2694 int32
	_ = v2694
	var v2695 int32
	_ = v2695
	var v2700 int32
	_ = v2700
	var v2701 int32
	_ = v2701
	var v2702 int32
	_ = v2702
	var v2703 int32
	_ = v2703
	var v2708 int32
	_ = v2708
	var v2709 int32
	_ = v2709
	var v2711 int32
	_ = v2711
	var v2712 int64
	_ = v2712
	var v2715 int32
	_ = v2715
	var v2716 int32
	_ = v2716
	var v2718 int32
	_ = v2718
	var v2719 int32
	_ = v2719
	var v2724 int32
	_ = v2724
	var v2734 int32
	_ = v2734
	var v2736 int32
	_ = v2736
	var v2738 int64
	_ = v2738
	var v2742 int64
	_ = v2742
	var v2746 int64
	_ = v2746
	var v2748 int32
	_ = v2748
	var v2754 int32
	_ = v2754
	var v2755 int32
	_ = v2755
	var v2759 int32
	_ = v2759
	var v2762 int32
	_ = v2762
	var v2773 int32
	_ = v2773
	var v2801 int32
	_ = v2801
	var v2805 int32
	_ = v2805
	var v2809 int32
	_ = v2809
	var v2810 int32
	_ = v2810
	var v2812 int32
	_ = v2812
	var v2818 int32
	_ = v2818
	var v2819 int32
	_ = v2819
	var v2824 int32
	_ = v2824
	var v2825 int32
	_ = v2825
	var v2831 int32
	_ = v2831
	var v2832 int32
	_ = v2832
	var v2837 int32
	_ = v2837
	var v2838 int32
	_ = v2838
	var v2840 int32
	_ = v2840
	var v2841 int64
	_ = v2841
	var v2845 int32
	_ = v2845
	var v2851 int32
	_ = v2851
	var v2853 int32
	_ = v2853
	var v2857 int32
	_ = v2857
	var v2860 int32
	_ = v2860
	var v2862 int32
	_ = v2862
	var v2866 int32
	_ = v2866
	var v2869 int32
	_ = v2869
	var v2871 int32
	_ = v2871
	var v2873 int32
	_ = v2873
	var v2875 int32
	_ = v2875
	var v2879 int32
	_ = v2879
	var v2881 int32
	_ = v2881
	var v2884 int32
	_ = v2884
	var v2886 int32
	_ = v2886
	var v2891 int32
	_ = v2891
	var v2898 int32
	_ = v2898
	var v2928 int32
	_ = v2928
	var v2930 int32
	_ = v2930
	var v2933 int32
	_ = v2933
	var v2935 int32
	_ = v2935
	var v2937 int32
	_ = v2937
	var v2938 int32
	_ = v2938
	var v2941 int32
	_ = v2941
	var v2968 int32
	_ = v2968
	var v2970 int32
	_ = v2970
	var v3000 int32
	_ = v3000
	var v3004 int32
	_ = v3004
	var v3011 int32
	_ = v3011
	var v3015 int32
	_ = v3015
	var v3020 int32
	_ = v3020
	var v3024 int32
	_ = v3024
	var v3025 int32
	_ = v3025
	var v3030 int32
	_ = v3030
	var v3031 int32
	_ = v3031
	var v3032 int32
	_ = v3032
	var v3033 int64
	_ = v3033
	var v3037 int32
	_ = v3037
	var v3040 int32
	_ = v3040
	var v3042 int32
	_ = v3042
	var v3046 int32
	_ = v3046
	var v3048 int32
	_ = v3048
	var v3049 int32
	_ = v3049
	var v3051 int32
	_ = v3051
	var v3053 int32
	_ = v3053
	var v3054 int32
	_ = v3054
	var v3060 int64
	_ = v3060
	var v3062 int64
	_ = v3062
	var v3064 int64
	_ = v3064
	var v3066 int64
	_ = v3066
	var v3072 int32
	_ = v3072
	var v3082 int32
	_ = v3082
	var v3083 int32
	_ = v3083
	var v3084 int32
	_ = v3084
	var v3088 int32
	_ = v3088
	var v3091 int32
	_ = v3091
	var v3095 int32
	_ = v3095
	var v3097 int32
	_ = v3097
	var v3099 int32
	_ = v3099
	var v3160 int32
	_ = v3160
	var v3161 int32
	_ = v3161
	var v3171 int32
	_ = v3171
	var v3172 int32
	_ = v3172
	var v3202 int32
	_ = v3202
	var v3203 int32
	_ = v3203
	var v3205 int32
	_ = v3205
	var v3209 int32
	_ = v3209
	var v3213 int32
	_ = v3213
	var v3214 int32
	_ = v3214
	var v3221 int32
	_ = v3221
	var v3222 int32
	_ = v3222
	var v3223 int32
	_ = v3223
	var v3226 int32
	_ = v3226
	var v3229 int32
	_ = v3229
	var v3230 int32
	_ = v3230
	var v3232 int32
	_ = v3232
	var v3235 int32
	_ = v3235
	var v3236 int32
	_ = v3236
	var v3242 int32
	_ = v3242
	var v3253 int32
	_ = v3253
	var v3254 int32
	_ = v3254
	var v3255 int64
	_ = v3255
	var v3256 int32
	_ = v3256
	var v3259 int32
	_ = v3259
	var v3260 int32
	_ = v3260
	var v3262 int64
	_ = v3262
	var v3264 int32
	_ = v3264
	var v3267 int32
	_ = v3267
	var v3281 int32
	_ = v3281
	var v3284 int32
	_ = v3284
	var v3287 int32
	_ = v3287
	var v3291 int32
	_ = v3291
	var v3293 int32
	_ = v3293
	var v3294 int32
	_ = v3294
	var v3297 int32
	_ = v3297
	var v3300 int32
	_ = v3300
	var v3301 int32
	_ = v3301
	var v3304 int32
	_ = v3304
	var v3306 int32
	_ = v3306
	var v3307 int32
	_ = v3307
	var v3310 int64
	_ = v3310
	var v3313 int32
	_ = v3313
	var v3323 int32
	_ = v3323
	var v3327 int32
	_ = v3327
	var v3328 int32
	_ = v3328
	var v3330 int32
	_ = v3330
	var v3338 int32
	_ = v3338
	var v3339 int32
	_ = v3339
	var v3340 int32
	_ = v3340
	var v3344 int32
	_ = v3344
	var v3345 int32
	_ = v3345
	var v3355 int32
	_ = v3355
	var v3358 int32
	_ = v3358
	var v3362 int32
	_ = v3362
	var v3364 int32
	_ = v3364
	var v3365 int32
	_ = v3365
	var v3368 int32
	_ = v3368
	var v3371 int32
	_ = v3371
	var v3372 int32
	_ = v3372
	var v3375 int32
	_ = v3375
	var v3377 int32
	_ = v3377
	var v3378 int32
	_ = v3378
	var v3381 int64
	_ = v3381
	var v3384 int32
	_ = v3384
	var v3394 int32
	_ = v3394
	var v3400 int32
	_ = v3400
	var v3401 int32
	_ = v3401
	var v3405 int32
	_ = v3405
	var v3406 int32
	_ = v3406
	var v3409 int32
	_ = v3409
	var v3411 int32
	_ = v3411
	var v3415 int32
	_ = v3415
	var v3416 int32
	_ = v3416
	var v3422 int32
	_ = v3422
	var v3424 int32
	_ = v3424
	var v3425 int32
	_ = v3425
	var v3426 int32
	_ = v3426
	var v3427 int32
	_ = v3427
	var v3430 int32
	_ = v3430
	var v3435 int32
	_ = v3435
	var v3438 int32
	_ = v3438
	var v3439 int32
	_ = v3439
	var v3440 int32
	_ = v3440
	var v3444 int32
	_ = v3444
	var v3445 int32
	_ = v3445
	var v3447 int32
	_ = v3447
	var v3452 int32
	_ = v3452
	var v3453 int32
	_ = v3453
	var v3458 int32
	_ = v3458
	var v3461 int32
	_ = v3461
	var v3462 int32
	_ = v3462
	var v3465 int32
	_ = v3465
	var v3468 int32
	_ = v3468
	var v3474 int32
	_ = v3474
	var v3479 int32
	_ = v3479
	var v3484 int32
	_ = v3484
	var v3491 int32
	_ = v3491
	var v3504 int32
	_ = v3504
	v4 = int32(0)
	v25 = m.G0
	v27 = v25 - int32(32)
	m.G0 = v27
	v29 = F__ZL16check_trx_existsP3THD(m, l1)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	if v29 != v34 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m, v33, v29)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v39 = v33
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4))) = l1
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 552, 4)))
	if v44 == int32(3) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v39 = v38
	goto L5
L7:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1432, 1))))
	v49 = v47 | int32(16)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1432, 1))) = uint8(v49)
	goto L9
L8:
	;
	goto L9
L9:
	;
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
	v53 = v51 & int64(1572864)
	v54 = int32(131)
	v56 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v41, int32(112), 4)))))
	switch v56 {
	case 0:
		goto L12
	case 1:
		goto L13
	case 2:
		v66 = v4
		goto L11
	default:
		v3491 = v54
		v3504 = v27
		goto L10
	}
L10:
	;
	m.G0 = v3504 + int32(32)
	return v3491
L11:
	;
	if l2 != int32(1) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v66 = int32(1)
	goto L11
L13:
	;
	if base.B2i32(l2 != int32(2))&base.B2i32(v53 != int64(0)) != 0 {
		v3491 = v54
		v3504 = v27
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v62 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v41, int32(112), 4))), uint32(v62))
	goto L12
L15:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 4)))
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v191 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L16:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v69 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10356, 4)))
	if int32(1) < v74 {
		goto L15
	} else {
		goto L23
	}
L18:
	;
	goto L17
L19:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 32, 4)))
	if v70 != 0 {
		v73 = v70
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v72 = F__current_thd(m)
	mBase = m.M
	v73 = v72
	goto L18
L22:
	;
	goto L21
L23:
	;
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1600, 8)))
	if v77&int64(34359738368) != int64(0) {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v82 = int32(3)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v84 == int32(1) {
		v93 = v82
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if v93 != int32(1) {
		goto L15
	} else {
		goto L28
	}
L26:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1906, 1))))
	if v87&int32(4) == int32(0) {
		v93 = v82
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4)))
	v93 = v92
	goto L25
L28:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402848, 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	v103 = v97 + int32(200)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 196, 4)))
	if v103 == v104 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	if v160 == int32(0) {
		goto L15
	} else {
		goto L47
	}
L30:
	;
	v160 = v154
	goto L29
L31:
	;
	v106 = int32(1)
	if v98 == int32(0) {
		v154 = v106
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	if v98 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L34:
	;
	v110 = v97 + int32(216)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 212, 4)))
	if v110 == v111 {
		v154 = v106
		goto L30
	} else {
		goto L35
	}
L35:
	;
	v117 = v97 + int32(212)
	goto L36
L36:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v124 = base.B2i32(v120 == v110) | base.B2i32(v120 == int32(0))
	if v124 != 0 {
		v154 = v124
		goto L30
	} else {
		goto L38
	}
L37:
	;
	v154 = v124
	goto L30
L38:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
	v128 = F_strcmp(m, v127, v98)
	mBase = m.M
	if v128 != 0 {
		v117 = v120 + int32(8)
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v160 = int32(1)
	goto L29
L41:
	;
	goto L42
L42:
	;
	v136 = v97 + int32(196)
	goto L43
L43:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v141 = int32(0)
	v143 = base.B2i32(v139 != v103) & base.B2i32(v139 != v141)
	if v143 == v141 {
		v154 = v143
		goto L30
	} else {
		goto L45
	}
L44:
	;
	v154 = v143
	goto L30
L45:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
	v149 = F_strcmp(m, v148, v98)
	mBase = m.M
	if v149 != 0 {
		v136 = v139 + int32(8)
		goto L43
	} else {
		goto L46
	}
L46:
	;
	goto L44
L47:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4)))
	v165 = int32(2)
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164<<(uint(v165)%32))), 27475921, 1))))
	goto L48
L48:
	;
	if int32(base.Ui32(v167&v165)>>(uint(int32(1))%32)) != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4)))
	v177 = base.B2i32(v173 != int32(1))
	goto L51
L50:
	;
	v177 = int32(0)
	goto L51
L51:
	;
	if v177 == int32(0) {
		goto L15
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(8860045)
	F_my_error(m, int32(1665), int32(0), v27)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v3491 = int32(170)
	v3504 = v27
	goto L10
L54:
	;
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(1), int32(1836), int32(0))
	mBase = m.M
	v3484 = m.ExcPending
	if v3484 != 0 {
		goto L1
	} else {
		goto L700
	}
L55:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 16, 4))) = v203 | int32(1)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v208 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 40, 4))) = v208
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 168, 1))) = uint8(v208)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 16, 4))) = v214 & int32(-9)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 188, 1))) = uint8(v208)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 224, 4)))
	if v222 != 0 {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	switch v189 - int32(1) {
	case 0:
		goto L58
	case 1, 2, 3, 4, 6, 8, 9, 39, 44:
		goto L54
	case 5, 7, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 40, 41, 42, 43:
		goto L55
	default:
		goto L57
	}
L57:
	;
	if base.Ui32(v189-int32(147)) < base.Ui32(int32(2)) {
		goto L54
	} else {
		goto L60
	}
L58:
	;
	if l2 != int32(1) {
		goto L55
	} else {
		goto L59
	}
L59:
	;
	goto L54
L60:
	;
	goto L55
L61:
	;
	v223 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 224, 4))) = v223
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 228, 4))) = v223
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 16, 4))) = v229&int32(-97) | int32(64)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v236 = v235
	goto L63
L62:
	;
	v236 = v221
	goto L63
L63:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 220, 4)))
	if v237 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 220, 4))) = int32(0)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4))) = v241&int32(-97) | int32(64)
	goto L66
L65:
	;
	goto L66
L66:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1432, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v189-int32(5)) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 4, 4)))
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 344, 4)))
	switch v611 - int32(1) {
	case 0:
		goto L119
	case 1:
		goto L118
	default:
		goto L117
	}
L68:
	;
	v393 = v248 & int32(96)
	if v393 == int32(64) {
		goto L87
	} else {
		goto L88
	}
L69:
	;
	switch int32(base.Ui32(v248)>>(uint(int32(5))%32)) & int32(3) {
	case 0:
		goto L68
	default:
		goto L70
	case 3:
		goto L67
	}
L70:
	;
	if v248&int32(24) != 0 {
		goto L68
	} else {
		goto L71
	}
L71:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1752, 4)))
	v261 = v41 + int32(1756)
	if v259 == v261 {
		goto L68
	} else {
		goto L72
	}
L72:
	;
	v268 = v259
	goto L73
L73:
	;
	v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 24, 8)))
	if v287 < int64(0) {
		goto L67
	} else {
		goto L75
	}
L74:
	;
	goto L68
L75:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 4, 4)))
	if v290 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v348 != v261 {
		v268 = v348
		goto L73
	} else {
		goto L86
	}
L77:
	;
	v294 = v290
	goto L80
L78:
	;
	goto L79
L79:
	;
	v321 = v268
	goto L83
L80:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	if v315 != 0 {
		v294 = v315
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v348 = v294
	goto L76
L83:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 8, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4)))
	if v321 != v341 {
		v321 = v340
		goto L83
	} else {
		goto L85
	}
L84:
	;
	v348 = v340
	goto L76
L85:
	;
	goto L84
L86:
	;
	goto L74
L87:
	;
	v396 = F__ZN5trx_t21bulk_insert_apply_lowEv(m, v41)
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L1
	} else {
		goto L90
	}
L88:
	;
	v401 = v393
	v402 = v248
	goto L89
L89:
	;
	if v401 != int32(96) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1432, 1))))
	v401 = v398 & int32(96)
	v402 = v398
	goto L89
L91:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1752, 4)))
	v407 = v41 + int32(1756)
	if v405 != v407 {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	v549 = v402
	goto L93
L93:
	;
	v569 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1512, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1520, 8))) = v569
	v574 = int32(base.Ui32(v549) >> (uint(int32(5)) % 32))
	if v574&int32(1) != 0 {
		goto L111
	} else {
		goto L112
	}
L94:
	;
	v414 = v405
	goto L97
L95:
	;
	v522 = v402
	v542 = v401
	goto L96
L96:
	;
	if v542 == int32(0) {
		goto L67
	} else {
		goto L110
	}
L97:
	;
	v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 24, 8))) = v433 & int64(9223372036854775807)
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 4, 4)))
	if v437 != 0 {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	v515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1432, 1))))
	v522 = v515
	v542 = v515 & int32(96)
	goto L96
L99:
	;
	if v495 != v407 {
		v414 = v495
		goto L97
	} else {
		goto L109
	}
L100:
	;
	v441 = v437
	goto L103
L101:
	;
	goto L102
L102:
	;
	v468 = v414
	goto L106
L103:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
	if v462 != 0 {
		v441 = v462
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v495 = v441
	goto L99
L106:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 8, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
	if v468 != v488 {
		v468 = v487
		goto L106
	} else {
		goto L108
	}
L107:
	;
	v495 = v487
	goto L99
L108:
	;
	goto L107
L109:
	;
	goto L98
L110:
	;
	v549 = v522
	goto L93
L111:
	;
	v579 = int32(3)
	goto L113
L112:
	;
	v579 = int32(0)
	goto L113
L113:
	;
	v583 = v549&int32(159) | v574&v579<<(uint(int32(5))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1432, 1))) = uint8(v583)
	goto L67
L114:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8624872), int32(8706166), int32(16775))
	mBase = m.M
	v3479 = m.ExcPending
	if v3479 != 0 {
		goto L1
	} else {
		goto L699
	}
L115:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824194), int32(8706166), int32(16761))
	mBase = m.M
	v3474 = m.ExcPending
	if v3474 != 0 {
		goto L1
	} else {
		goto L698
	}
L116:
	;
	v3259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3242)), 1764, 4)))
	v3260 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3259)), 0, 1))) = uint8(v3260)
	v3262 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3242)), 72, 8)))
	v3264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3235)), 112, 4)))
	v3267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 9936, 4)))
	goto L651
L117:
	;
	v3202 = int32(0)
	switch l2 {
	case 0:
		v3235 = l0
		v3236 = l1
		v3242 = v41
		v3253 = v27
		v3254 = v189
		v3255 = v53
		v3256 = v66
		goto L116
	case 1:
		goto L638
	case 2:
		goto L639
	default:
		v3491 = v3202
		v3504 = v27
		goto L10
	}
L118:
	;
	v2629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1608, 4)))
	if v2629 == int32(0) {
		goto L117
	} else {
		goto L518
	}
L119:
	;
	if l2 != 0 {
		goto L117
	} else {
		goto L120
	}
L120:
	;
	v615 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v615 != 0 {
		goto L117
	} else {
		goto L121
	}
L121:
	;
	if v189 != int32(49) {
		goto L117
	} else {
		goto L122
	}
L122:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 28, 4)))
	if v618 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1464, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4)))
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4))) = v624
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v621, int32(2), int32(1814), v27+int32(16))
	mBase = m.M
	v631 = m.ExcPending
	if v631 != 0 {
		goto L1
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v633 = m.G0
	v635 = v633 - int32(144)
	m.G0 = v635
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1464, 4)))
	if v637 != 0 {
		goto L128
	} else {
		goto L129
	}
L126:
	;
	v3491 = int32(194)
	v3504 = v27
	goto L10
L127:
	;
	F__ZN2ib4infoD2Ev(m, v643)
	mBase = m.M
	v681 = m.ExcPending
	if v681 != 0 {
		goto L1
	} else {
		goto L144
	}
L128:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621364, 0, 4)))
	if v639 != 0 {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	goto L130
L130:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8825870), int32(8705523), int32(557))
	mBase = m.M
	v679 = m.ExcPending
	if v679 != 0 {
		goto L1
	} else {
		goto L143
	}
L131:
	;
	base.MemoryFill(m, v635, int32(0), int32(140))
	v643 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v635)
	mBase = m.M
	v644 = m.ExcPending
	if v644 != 0 {
		goto L1
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824295), int32(8705523), int32(558))
	mBase = m.M
	v674 = m.ExcPending
	if v674 != 0 {
		goto L1
	} else {
		goto L142
	}
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 140, 4))) = int32(8922474)
	goto L135
L135:
	;
	v649 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v643, v635+int32(140))
	mBase = m.M
	v650 = m.ExcPending
	if v650 != 0 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v663 = int32(m.ExcTag)
	v664 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v635
	F__ZN2ib4infoD2Ev(m, v643)
	mBase = m.M
	v668 = m.ExcPending
	if v668 != 0 {
		goto L1
	} else {
		goto L141
	}
L138:
	;
	v652 = v610 + int32(12)
	v653 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v649, v652)
	mBase = m.M
	v654 = m.ExcPending
	if v654 != 0 {
		goto L137
	} else {
		goto L139
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 140, 4))) = int32(8854218)
	v659 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v653, v635+int32(140))
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L137
	} else {
		goto L140
	}
L140:
	;
	goto L127
L141:
	;
	{
		m.ExcTag = uint32(v663)
		m.ExcVals[0] = uint64(v664)
		m.ExcPending = 1
	}
	goto L1
L142:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L143:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L144:
	;
	v683 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746559, 0, 1))))
	if v683 == int32(1) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v686 = m.G0
	v688 = v686 - int32(144)
	m.G0 = v688
	goto L148
L146:
	;
	goto L147
L147:
	;
	goto L209
L148:
	;
	v692 = int32(0)
	v696 = base.AtomicRmwCmpxchg32(m, int32(27587008), v692, v692, int32(2147483647))
	goto L152
L149:
	;
	if v696 != 0 {
		goto L155
	} else {
		goto L156
	}
L151:
	;
	goto L149
L152:
	;
	goto L154
L154:
	;
	goto L151
L155:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(27587008))
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L1
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	v705 = int32(0)
	v706 = base.AtomicLoad32_8u(m, int32(27587081), v705)
	if v706 == v705 {
		goto L160
	} else {
		goto L161
	}
L158:
	;
	goto L157
L159:
	;
	m.G0 = v688 + int32(144)
	goto L147
L160:
	;
	goto L163
L161:
	;
	goto L162
L162:
	;
	v748 = base.AtomicRmwAdd32(m, int32(27587008), int32(76), int32(1))
	goto L179
L163:
	;
	v709 = int32(27587008)
	goto L167
L166:
	;
	goto L159
L167:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587008, 4, 4)))
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587008, 0, 4)))
	v721 = int32(1)
	v725 = v720 & int32(2147483647)
	if v725 != v721 {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	if v732 != 0 {
		goto L176
	} else {
		goto L177
	}
L169:
	;
	v728 = v720 - v721
	goto L171
L170:
	;
	v728 = int32(0)
	goto L171
L171:
	;
	if v725 != int32(2147483647) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v732 = v728
	goto L174
L173:
	;
	v732 = int32(0)
	goto L174
L174:
	;
	v734 = base.AtomicRmwCmpxchg32(m, v709, int32(0), v720, v732)
	if v734 != v720 {
		goto L167
	} else {
		goto L175
	}
L175:
	;
	goto L168
L176:
	;
	goto L166
L177:
	;
	v736 = int32(0)
	if base.B2i32(v719 == v736)&base.B2i32(v736 <= v720) != 0 {
		goto L176
	} else {
		goto L178
	}
L178:
	;
	F___wasilibc_futex_wake_wasix(m, v709, v725)
	mBase = m.M
	goto L176
L179:
	;
	v749 = int32(27587008)
	goto L183
L180:
	;
	if v748 != 0 {
		goto L159
	} else {
		goto L195
	}
L182:
	;
	goto L180
L183:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587008, 4, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587008, 0, 4)))
	v761 = int32(1)
	v765 = v760 & int32(2147483647)
	if v765 != v761 {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	if v772 != 0 {
		goto L192
	} else {
		goto L193
	}
L185:
	;
	v768 = v760 - v761
	goto L187
L186:
	;
	v768 = int32(0)
	goto L187
L187:
	;
	if v765 != int32(2147483647) {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v772 = v768
	goto L190
L189:
	;
	v772 = int32(0)
	goto L190
L190:
	;
	v774 = base.AtomicRmwCmpxchg32(m, v749, int32(0), v760, v772)
	if v774 != v760 {
		goto L183
	} else {
		goto L191
	}
L191:
	;
	goto L184
L192:
	;
	goto L182
L193:
	;
	v776 = int32(0)
	if base.B2i32(v759 == v776)&base.B2i32(v776 <= v760) != 0 {
		goto L192
	} else {
		goto L194
	}
L194:
	;
	F___wasilibc_futex_wake_wasix(m, v749, v765)
	mBase = m.M
	goto L192
L195:
	;
	base.MemoryFill(m, v688, int32(0), int32(140))
	v788 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v688)
	mBase = m.M
	v789 = m.ExcPending
	if v789 != 0 {
		goto L1
	} else {
		goto L196
	}
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 140, 4))) = int32(8651743)
	goto L197
L197:
	;
	v794 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v788, v688+int32(140))
	mBase = m.M
	v795 = m.ExcPending
	if v795 != 0 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	F__ZN2ib4infoD2Ev(m, v788)
	mBase = m.M
	v804 = m.ExcPending
	if v804 != 0 {
		goto L1
	} else {
		goto L202
	}
L199:
	;
	v796 = int32(m.ExcTag)
	v797 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v688
	F__ZN2ib4infoD2Ev(m, v788)
	mBase = m.M
	v801 = m.ExcPending
	if v801 != 0 {
		goto L1
	} else {
		goto L201
	}
L200:
	;
	goto L198
L201:
	;
	{
		m.ExcTag = uint32(v796)
		m.ExcVals[0] = uint64(v797)
		m.ExcPending = 1
	}
	goto L1
L202:
	;
	v806 = int32(0)
	v807 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569472), int32(0), 4)))))
	if v807&int32(2) == v806 {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	F__ZN5tpool13waitable_task7disableEv(m)
	mBase = m.M
	v825 = m.ExcPending
	if v825 != 0 {
		goto L1
	} else {
		goto L206
	}
L204:
	;
	v813 = int64(1)
	v815 = base.AtomicRmwAdd64(m, int32(12408), int32(27550640), v813)
	v817 = v815 + v813
	v819 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563056, 0, 8)))
	if base.Ui64(v817) <= base.Ui64(v819) {
		goto L203
	} else {
		goto L205
	}
L205:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563056, 0, 8))) = v817
	goto L203
L206:
	;
	goto L159
L207:
	;
	v2613 = F__Z21row_quiesce_set_stateP12dict_table_t12ib_quiesce_tP5trx_t(m, v2593, int32(2), v2595)
	mBase = m.M
	v2614 = m.ExcPending
	if v2614 != 0 {
		goto L1
	} else {
		goto L513
	}
L208:
	;
	base.MemoryFill(m, v635, int32(0), int32(140))
	v2571 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v635)
	mBase = m.M
	v2572 = m.ExcPending
	if v2572 != 0 {
		goto L1
	} else {
		goto L505
	}
L209:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 28, 4)))
	v860 = F__Z20buf_flush_list_spaceP11fil_space_tPm(m, v858, int32(0))
	mBase = m.M
	v861 = m.ExcPending
	if v861 != 0 {
		goto L1
	} else {
		goto L212
	}
L210:
	;
	if v862 != 0 {
		goto L208
	} else {
		goto L216
	}
L211:
	;
	goto L210
L212:
	;
	v862 = F__Z18trx_is_interruptedPK5trx_t(m, v41)
	mBase = m.M
	v863 = m.ExcPending
	if v863 != 0 {
		goto L1
	} else {
		goto L213
	}
L213:
	;
	if v860 == int32(0) {
		goto L211
	} else {
		goto L214
	}
L214:
	;
	if v862 == int32(0) {
		goto L209
	} else {
		goto L215
	}
L215:
	;
	goto L208
L216:
	;
	F__Z35os_aio_wait_until_no_pending_writesb(m, int32(1))
	mBase = m.M
	v870 = m.ExcPending
	if v870 != 0 {
		goto L1
	} else {
		goto L217
	}
L217:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 28, 4)))
	v875 = int32(0)
	goto L219
L218:
	;
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1464, 4)))
	v911 = m.G0
	v913 = v911 - int32(4352)
	m.G0 = v913
	F__Z26srv_get_meta_data_filenameP12dict_table_tPcm(m, v610, v913+int32(192))
	mBase = m.M
	v918 = m.ExcPending
	if v918 != 0 {
		goto L1
	} else {
		goto L226
	}
L219:
	;
	v900 = base.AtomicRmwCmpxchg32(m, v871, int32(92), v875, v875+int32(1))
	if v875 != v900 {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	F__ZN11fil_space_t9flush_lowEv(m, v871)
	mBase = m.M
	v905 = m.ExcPending
	if v905 != 0 {
		goto L1
	} else {
		goto L225
	}
L221:
	;
	if base.Ui32(v900) < base.Ui32(int32(536870912)) {
		v875 = v900
		goto L219
	} else {
		goto L224
	}
L222:
	;
	goto L223
L223:
	;
	goto L220
L224:
	;
	goto L218
L225:
	;
	v908 = base.AtomicRmwSub32(m, v871, int32(92), int32(1))
	goto L218
L226:
	;
	v920 = v913 + int32(4192)
	base.MemoryFill(m, v920, int32(0), int32(140))
	v926 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v920)
	mBase = m.M
	v927 = m.ExcPending
	if v927 != 0 {
		goto L1
	} else {
		goto L227
	}
L227:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4340, 4))) = int32(8911843)
	goto L228
L228:
	;
	v932 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v926, v913+int32(4340))
	mBase = m.M
	v933 = m.ExcPending
	if v933 != 0 {
		goto L230
	} else {
		goto L231
	}
L229:
	;
	F__ZN2ib4infoD2Ev(m, v926)
	mBase = m.M
	v956 = m.ExcPending
	if v956 != 0 {
		goto L1
	} else {
		goto L235
	}
L230:
	;
	v948 = int32(m.ExcTag)
	v949 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v913
	F__ZN2ib4infoD2Ev(m, v926)
	mBase = m.M
	v953 = m.ExcPending
	if v953 != 0 {
		goto L1
	} else {
		goto L234
	}
L231:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4340, 4))) = v913 + int32(192)
	v939 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v932, v913+int32(4340))
	mBase = m.M
	v940 = m.ExcPending
	if v940 != 0 {
		goto L230
	} else {
		goto L232
	}
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4340, 4))) = int32(8912782)
	v945 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v939, v913+int32(4340))
	mBase = m.M
	v946 = m.ExcPending
	if v946 != 0 {
		goto L230
	} else {
		goto L233
	}
L233:
	;
	goto L229
L234:
	;
	{
		m.ExcTag = uint32(v948)
		m.ExcVals[0] = uint64(v949)
		m.ExcPending = 1
	}
	goto L1
L235:
	;
	v960 = F_fopen(m, v913+int32(192), int32(8708797))
	mBase = m.M
	v961 = m.ExcPending
	if v961 != 0 {
		goto L1
	} else {
		goto L238
	}
L236:
	;
	m.G0 = v913 + int32(4352)
	if v2495 != 0 {
		goto L486
	} else {
		goto L487
	}
L237:
	;
	v2454 = m.G1
	v2455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2454)), 0, 4)))
	v2459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v2459 == int32(0) {
		goto L478
	} else {
		goto L479
	}
L238:
	;
	if v960 == int32(0) {
		goto L237
	} else {
		goto L239
	}
L239:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4336, 4))) = int32(16777216)
	v970 = F_fwrite(m, v913+int32(4336), int32(1), int32(4), v960)
	mBase = m.M
	v971 = m.ExcPending
	if v971 != 0 {
		goto L1
	} else {
		goto L242
	}
L240:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820407), int32(8705523), int32(188))
	mBase = m.M
	v2429 = m.ExcPending
	if v2429 != 0 {
		goto L1
	} else {
		goto L476
	}
L241:
	;
	v2420 = F_fflush(m, v960)
	mBase = m.M
	v2421 = m.ExcPending
	if v2421 != 0 {
		goto L1
	} else {
		goto L473
	}
L242:
	;
	if v970 != int32(4) {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	v974 = m.G1
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974)), 0, 4)))
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v979 == int32(0) {
		goto L247
	} else {
		goto L248
	}
L244:
	;
	goto L245
L245:
	;
	v1014 = F_strlen(m, int32(27400016))
	mBase = m.M
	v1015 = int32(1)
	v1016 = v1014 + v1015
	v1022 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4336, 4))) = int32(base.Ui32((v1016^base.I32_rotr(v1016, int32(16)))&int32(-16711936))>>(uint(v1022)%32)) ^ base.I32_rotr(v1016, v1022)
	v1032 = F_fwrite(m, v913+int32(4336), v1015, int32(4), v960)
	mBase = m.M
	v1033 = m.ExcPending
	if v1033 != 0 {
		goto L1
	} else {
		goto L255
	}
L246:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 184, 4))) = int32(8840031)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 180, 4))) = v1001
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 176, 4))) = v975
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v910, int32(1), int32(1811), v913+int32(176))
	mBase = m.M
	v1011 = m.ExcPending
	if v1011 != 0 {
		goto L1
	} else {
		goto L253
	}
L247:
	;
	v983 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v983
	v986 = v983
	goto L249
L248:
	;
	v986 = v979
	goto L249
L249:
	;
	v988 = v975 >> (uint(int32(31)) % 32)
	v990 = v975 ^ v988 - v988
	if base.Ui32(v990) <= base.Ui32(int32(79)) {
		goto L250
	} else {
		goto L251
	}
L250:
	;
	v994 = v990
	goto L252
L251:
	;
	v994 = int32(0)
	goto L252
L252:
	;
	v997 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994<<(uint(int32(1))%32))), 8390192, 2))))
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 20, 4)))
	v1001 = F___lctrans_impl(m, v997+int32(8388608), v1000)
	mBase = m.M
	goto L246
L253:
	;
	v2399 = int32(100)
	goto L241
L254:
	;
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 12, 4)))
	if v1080 != 0 {
		goto L272
	} else {
		goto L273
	}
L255:
	;
	if v1032 == int32(4) {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	v1038 = F_fwrite(m, int32(27400016), int32(1), v1016, v960)
	mBase = m.M
	v1039 = m.ExcPending
	if v1039 != 0 {
		goto L1
	} else {
		goto L259
	}
L257:
	;
	goto L258
L258:
	;
	v1041 = m.G1
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 0, 4)))
	v1046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v1046 == int32(0) {
		goto L262
	} else {
		goto L263
	}
L259:
	;
	if v1038 == v1016 {
		goto L254
	} else {
		goto L260
	}
L260:
	;
	goto L258
L261:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 168, 4))) = int32(8849144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 164, 4))) = v1068
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 160, 4))) = v1042
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v910, int32(1), int32(1811), v913+int32(160))
	mBase = m.M
	v1078 = m.ExcPending
	if v1078 != 0 {
		goto L1
	} else {
		goto L268
	}
L262:
	;
	v1050 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v1050
	v1053 = v1050
	goto L264
L263:
	;
	v1053 = v1046
	goto L264
L264:
	;
	v1055 = v1042 >> (uint(int32(31)) % 32)
	v1057 = v1042 ^ v1055 - v1055
	if base.Ui32(v1057) <= base.Ui32(int32(79)) {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v1061 = v1057
	goto L267
L266:
	;
	v1061 = int32(0)
	goto L267
L267:
	;
	v1064 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061<<(uint(int32(1))%32))), 8390192, 2))))
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 20, 4)))
	v1068 = F___lctrans_impl(m, v1064+int32(8388608), v1067)
	mBase = m.M
	goto L261
L268:
	;
	v2399 = int32(100)
	goto L241
L269:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4192, 4))) = v1886
	v1892 = F_fwrite(m, v913+int32(4192), int32(1), int32(4), v960)
	mBase = m.M
	v1893 = m.ExcPending
	if v1893 != 0 {
		goto L1
	} else {
		goto L406
	}
L270:
	;
	v1857 = int32(8)
	v1886 = int32(base.Ui32((v1840^base.I32_rotr(v1840, int32(16)))&int32(-16711936))>>(uint(v1857)%32)) ^ base.I32_rotr(v1840, v1857)
	goto L269
L271:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820407), int32(8705523), int32(331))
	mBase = m.M
	v1851 = m.ExcPending
	if v1851 != 0 {
		goto L1
	} else {
		goto L404
	}
L272:
	;
	v1081 = F_strlen(m, v1080)
	mBase = m.M
	v1082 = int32(1)
	v1083 = v1081 + v1082
	v1089 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4336, 4))) = int32(base.Ui32((v1083^base.I32_rotr(v1083, int32(16)))&int32(-16711936))>>(uint(v1089)%32)) ^ base.I32_rotr(v1083, v1089)
	v1099 = F_fwrite(m, v913+int32(4336), v1082, int32(4), v960)
	mBase = m.M
	v1100 = m.ExcPending
	if v1100 != 0 {
		goto L1
	} else {
		goto L276
	}
L273:
	;
	goto L274
L274:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760761), int32(8705523), int32(412))
	mBase = m.M
	v1846 = m.ExcPending
	if v1846 != 0 {
		goto L1
	} else {
		goto L403
	}
L275:
	;
	v1147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 320, 8)))
	v1148 = int64(56)
	v1150 = int64(65280)
	v1152 = int64(40)
	v1155 = int64(16711680)
	v1157 = int64(24)
	v1159 = int64(4278190080)
	v1161 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4192, 8))) = v1147<<(uint(v1148)%64) | v1147&v1150<<(uint(v1152)%64) | (v1147&v1155<<(uint(v1157)%64) | v1147&v1159<<(uint(v1161)%64)) | (int64(base.Ui64(v1147)>>(uint(v1161)%64))&v1159 | int64(base.Ui64(v1147)>>(uint(v1157)%64))&v1155 | (int64(base.Ui64(v1147)>>(uint(v1152)%64))&v1150 | int64(base.Ui64(v1147)>>(uint(v1148)%64))))
	v1188 = F_fwrite(m, v913+int32(4192), int32(1), int32(8), v960)
	mBase = m.M
	v1189 = m.ExcPending
	if v1189 != 0 {
		goto L1
	} else {
		goto L290
	}
L276:
	;
	if v1099 == int32(4) {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 12, 4)))
	v1105 = F_fwrite(m, v1103, int32(1), v1083, v960)
	mBase = m.M
	v1106 = m.ExcPending
	if v1106 != 0 {
		goto L1
	} else {
		goto L280
	}
L278:
	;
	goto L279
L279:
	;
	v1108 = m.G1
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108)), 0, 4)))
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v1113 == int32(0) {
		goto L283
	} else {
		goto L284
	}
L280:
	;
	if v1105 == v1083 {
		goto L275
	} else {
		goto L281
	}
L281:
	;
	goto L279
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 152, 4))) = int32(8849549)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 148, 4))) = v1135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 144, 4))) = v1109
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v910, int32(1), int32(1811), v913+int32(144))
	mBase = m.M
	v1145 = m.ExcPending
	if v1145 != 0 {
		goto L1
	} else {
		goto L289
	}
L283:
	;
	v1117 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v1117
	v1120 = v1117
	goto L285
L284:
	;
	v1120 = v1113
	goto L285
L285:
	;
	v1122 = v1109 >> (uint(int32(31)) % 32)
	v1124 = v1109 ^ v1122 - v1122
	if base.Ui32(v1124) <= base.Ui32(int32(79)) {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v1128 = v1124
	goto L288
L287:
	;
	v1128 = int32(0)
	goto L288
L288:
	;
	v1131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1128<<(uint(int32(1))%32))), 8390192, 2))))
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 20, 4)))
	v1135 = F___lctrans_impl(m, v1131+int32(8388608), v1134)
	mBase = m.M
	goto L282
L289:
	;
	v2399 = int32(100)
	goto L241
L290:
	;
	if v1188 != int32(8) {
		goto L291
	} else {
		goto L292
	}
L291:
	;
	v1192 = m.G1
	v1193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 0, 4)))
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v1197 == int32(0) {
		goto L295
	} else {
		goto L296
	}
L292:
	;
	goto L293
L293:
	;
	v1232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1233 = int32(16)
	v1238 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4192, 4))) = int32(base.Ui32((v1232^base.I32_rotr(v1232, v1233))&int32(-16711936))>>(uint(v1238)%32)) ^ base.I32_rotr(v1232, v1238)
	v1244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 36, 4)))
	v1246 = v1244 & int32(16383)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4196, 4))) = int32(base.Ui32((v1246|base.I32_rotr(v1246, v1233))&int32(1056980736))>>(uint(v1238)%32)) ^ base.I32_rotr(v1246, v1238)
	v1258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 40, 4)))
	v1260 = int32(base.Ui32(v1258) >> (uint(int32(10)) % 32))
	v1262 = v1260 & int32(1023)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4200, 4))) = int32(base.Ui32((v1260^base.I32_rotr(v1262, v1233))&int32(50332416))>>(uint(v1238)%32)) ^ base.I32_rotr(v1262, v1238)
	v1278 = F_fwrite(m, v913+int32(4192), int32(1), int32(12), v960)
	mBase = m.M
	v1279 = m.ExcPending
	if v1279 != 0 {
		goto L1
	} else {
		goto L302
	}
L294:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 136, 4))) = int32(8847158)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 132, 4))) = v1219
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 128, 4))) = v1193
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v910, int32(1), int32(1811), v913+int32(128))
	mBase = m.M
	v1229 = m.ExcPending
	if v1229 != 0 {
		goto L1
	} else {
		goto L301
	}
L295:
	;
	v1201 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v1201
	v1204 = v1201
	goto L297
L296:
	;
	v1204 = v1197
	goto L297
L297:
	;
	v1206 = v1193 >> (uint(int32(31)) % 32)
	v1208 = v1193 ^ v1206 - v1206
	if base.Ui32(v1208) <= base.Ui32(int32(79)) {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v1212 = v1208
	goto L300
L299:
	;
	v1212 = int32(0)
	goto L300
L300:
	;
	v1215 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212<<(uint(int32(1))%32))), 8390192, 2))))
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1204)), 20, 4)))
	v1219 = F___lctrans_impl(m, v1215+int32(8388608), v1218)
	mBase = m.M
	goto L294
L301:
	;
	v2399 = int32(100)
	goto L241
L302:
	;
	if v1278 != int32(12) {
		goto L303
	} else {
		goto L304
	}
L303:
	;
	v1282 = m.G1
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 0, 4)))
	v1287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v1287 == int32(0) {
		goto L307
	} else {
		goto L308
	}
L304:
	;
	goto L305
L305:
	;
	v1321 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 41, 2))))
	if v1321&int32(4092) != 0 {
		goto L314
	} else {
		goto L315
	}
L306:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 120, 4))) = int32(8857701)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 116, 4))) = v1309
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 112, 4))) = v1283
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v910, int32(1), int32(1811), v913+int32(112))
	mBase = m.M
	v1319 = m.ExcPending
	if v1319 != 0 {
		goto L1
	} else {
		goto L313
	}
L307:
	;
	v1291 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v1291
	v1294 = v1291
	goto L309
L308:
	;
	v1294 = v1287
	goto L309
L309:
	;
	v1296 = v1283 >> (uint(int32(31)) % 32)
	v1298 = v1283 ^ v1296 - v1296
	if base.Ui32(v1298) <= base.Ui32(int32(79)) {
		goto L310
	} else {
		goto L311
	}
L310:
	;
	v1302 = v1298
	goto L312
L311:
	;
	v1302 = int32(0)
	goto L312
L312:
	;
	v1305 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302<<(uint(int32(1))%32))), 8390192, 2))))
	v1308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294)), 20, 4)))
	v1309 = F___lctrans_impl(m, v1305+int32(8388608), v1308)
	mBase = m.M
	goto L306
L313:
	;
	v2399 = int32(100)
	goto L241
L314:
	;
	v1324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 52, 4)))
	v1338 = v1324
	v1347 = v4
	goto L317
L315:
	;
	goto L316
L316:
	;
	v1806 = int32(0)
	v1807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 92, 4)))
	if v1807 == v1806 {
		v1886 = v1806
		goto L269
	} else {
		goto L399
	}
L317:
	;
	v1349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1338)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4196, 4))) = v1349 << (uint(int32(24)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4204, 4))) = int32(base.Ui32(v1349)>>(uint(int32(27))%32))&int32(7)*int32(83886080) + v1349&int32(117440512)
	v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1338)), 0, 4)))
	v1364 = int32(16)
	v1367 = int32(-16711936)
	v1369 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4192, 4))) = int32(base.Ui32((v1363^base.I32_rotr(v1363, v1364))&v1367)>>(uint(v1369)%32)) ^ base.I32_rotr(v1363, v1369)
	v1375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1338)), 8, 4)))
	v1377 = v1375 & int32(1023)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4208, 4))) = int32(base.Ui32((v1377|base.I32_rotr(v1377, v1364))&int32(50332416))>>(uint(v1369)%32)) ^ base.I32_rotr(v1377, v1369)
	v1390 = int32(base.Ui32(v1349) >> (uint(v1369) % 32))
	v1392 = v1390 & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4200, 4))) = int32(base.Ui32((v1390^base.I32_rotr(v1392, v1364))&v1367)>>(uint(v1369)%32)) ^ base.I32_rotr(v1392, v1369)
	v1404 = int32(0)
	v1406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 92, 4)))
	if v1406 == v1404 {
		v1547 = v1404
		v1565 = v1404
		goto L319
	} else {
		goto L320
	}
L318:
	;
	goto L316
L319:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4216, 4))) = v1565
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4212, 4))) = v1547
	v1572 = F_fwrite(m, v913+int32(4192), int32(1), int32(28), v960)
	mBase = m.M
	v1573 = m.ExcPending
	if v1573 != 0 {
		goto L1
	} else {
		goto L348
	}
L320:
	;
	v1409 = int32(0)
	v1426 = v1409
	v1427 = v1406
	v1428 = v1409
	v1429 = v1409
	goto L321
L321:
	;
	v1436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1427)), 37, 1))))
	if v1436&int32(16) != 0 {
		v1515 = v1426
		v1517 = v1428
		v1518 = v1429
		goto L323
	} else {
		goto L324
	}
L322:
	;
	if v1518&int32(1) != 0 {
		goto L345
	} else {
		goto L346
	}
L323:
	;
	v1525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1427)), 60, 4)))
	if v1525 != 0 {
		v1426 = v1515
		v1427 = v1525
		v1428 = v1517
		v1429 = v1518
		goto L321
	} else {
		goto L344
	}
L324:
	;
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1427)), 28, 4)))
	if v1439&int32(1047552) == int32(0) {
		v1515 = v1426
		v1517 = v1428
		v1518 = v1429
		goto L323
	} else {
		goto L325
	}
L325:
	;
	v1444 = int32(1)
	v1448 = int32(base.Ui32(v1439)>>(uint(int32(10))%32)) & int32(1023)
	if base.Ui32(v1448) <= base.Ui32(v1444) {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v1451 = v1444
	goto L328
L327:
	;
	v1451 = v1448
	goto L328
L328:
	;
	v1452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1427)), 40, 4)))
	v1456 = v1452
	v1459 = v1451
	v1467 = v1426
	v1469 = v1428
	v1470 = v1429
	goto L329
L329:
	;
	v1477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1456)), 0, 4)))
	if v1338 == v1477 {
		goto L331
	} else {
		goto L332
	}
L330:
	;
	v1515 = v1494
	v1517 = v1495
	v1518 = v1496
	goto L323
L331:
	;
	v1481 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1456+int32(8))), 0, 2))))
	v1483 = v1481 & int32(4095)
	if v1483 == int32(0) {
		goto L334
	} else {
		goto L335
	}
L332:
	;
	v1494 = v1467
	v1495 = v1469
	v1496 = v1470
	goto L333
L333:
	;
	v1500 = v1459 - int32(1)
	if v1500 != 0 {
		v1456 = v1456 + int32(12)
		v1459 = v1500
		v1467 = v1494
		v1469 = v1495
		v1470 = v1496
		goto L329
	} else {
		goto L343
	}
L334:
	;
	v1547 = int32(16777216)
	v1565 = int32(0)
	goto L319
L335:
	;
	goto L336
L336:
	;
	if base.Ui32(v1467) < base.Ui32(v1483) {
		goto L337
	} else {
		goto L338
	}
L337:
	;
	v1489 = v1483
	goto L339
L338:
	;
	v1489 = v1469
	goto L339
L339:
	;
	if base.Ui32(v1483) < base.Ui32(v1467) {
		goto L340
	} else {
		goto L341
	}
L340:
	;
	v1492 = v1467
	goto L342
L341:
	;
	v1492 = v1483
	goto L342
L342:
	;
	v1494 = v1492
	v1495 = v1489
	v1496 = int32(1)
	goto L333
L343:
	;
	goto L330
L344:
	;
	goto L322
L345:
	;
	v1530 = int32(16777216)
	goto L347
L346:
	;
	v1530 = int32(0)
	goto L347
L347:
	;
	v1536 = int32(8)
	v1547 = v1530
	v1565 = int32(base.Ui32((v1517^base.I32_rotr(v1517, int32(16)))&int32(-16711936))>>(uint(v1536)%32)) ^ base.I32_rotr(v1517, v1536)
	goto L319
L348:
	;
	if v1572 != int32(28) {
		goto L349
	} else {
		goto L350
	}
L349:
	;
	v1576 = m.G1
	v1577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1576)), 0, 4)))
	v1581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v1581 == int32(0) {
		goto L353
	} else {
		goto L354
	}
L350:
	;
	goto L351
L351:
	;
	v1616 = v913 + int32(4340)
	v1617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 52, 4)))
	v1618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1338)), 8, 4)))
	v1623 = v1617 + v1618&int32(1023)*int32(20)
	v1628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1623)), 1, 1))))
	if v1628&int32(32) != 0 {
		goto L361
	} else {
		goto L362
	}
L352:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 104, 4))) = int32(8857732)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 100, 4))) = v1603
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 96, 4))) = v1577
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v910, int32(1), int32(1811), v913+int32(96))
	mBase = m.M
	v1613 = m.ExcPending
	if v1613 != 0 {
		goto L1
	} else {
		goto L359
	}
L353:
	;
	v1585 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v1585
	v1588 = v1585
	goto L355
L354:
	;
	v1588 = v1581
	goto L355
L355:
	;
	v1590 = v1577 >> (uint(int32(31)) % 32)
	v1592 = v1577 ^ v1590 - v1590
	if base.Ui32(v1592) <= base.Ui32(int32(79)) {
		goto L356
	} else {
		goto L357
	}
L356:
	;
	v1596 = v1592
	goto L358
L357:
	;
	v1596 = int32(0)
	goto L358
L358:
	;
	v1599 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1596<<(uint(int32(1))%32))), 8390192, 2))))
	v1602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1588)), 20, 4)))
	v1603 = F___lctrans_impl(m, v1599+int32(8388608), v1602)
	mBase = m.M
	goto L352
L359:
	;
	v2399 = int32(100)
	goto L241
L360:
	;
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4344, 4)))
	v1705 = int32(1)
	v1706 = v1704 + v1705
	if base.Ui32(v1706) <= base.Ui32(v1705) {
		goto L271
	} else {
		goto L382
	}
L361:
	;
	v1631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 72, 4)))
	if v1631 == int32(0) {
		goto L364
	} else {
		goto L365
	}
L362:
	;
	goto L363
L363:
	;
	v1664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 52, 4)))
	v1667 = base.I32_div_s(v1623-v1664, int32(20))
	v1668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 68, 4)))
	if v1668 == int32(0) {
		goto L373
	} else {
		goto L374
	}
L364:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1616)), 0, 8))) = int64(0)
	goto L360
L365:
	;
	goto L366
L366:
	;
	v1636 = F_strlen(m, v1631)
	mBase = m.M
	v1637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 56, 4)))
	if v1637 != v1623 {
		goto L367
	} else {
		goto L368
	}
L367:
	;
	v1645 = v1631
	v1646 = v1636
	v1647 = (v1623 - v1637) >> (uint(int32(5)) % 32)
	goto L370
L368:
	;
	v1658 = v1631
	v1659 = v1636
	goto L369
L369:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1616)), 0, 4))) = v1658
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1616)), 4, 4))) = v1659
	goto L360
L370:
	;
	v1650 = int32(1)
	v1651 = v1645 + v1646 + v1650
	v1652 = F_strlen(m, v1651)
	mBase = m.M
	v1654 = v1647 - v1650
	if v1654 != 0 {
		v1645 = v1651
		v1646 = v1652
		v1647 = v1654
		goto L370
	} else {
		goto L372
	}
L371:
	;
	v1658 = v1651
	v1659 = v1652
	goto L369
L372:
	;
	goto L371
L373:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1616)), 0, 8))) = int64(0)
	goto L360
L374:
	;
	goto L375
L375:
	;
	v1673 = F_strlen(m, v1668)
	mBase = m.M
	if v1623 != v1664 {
		goto L376
	} else {
		goto L377
	}
L376:
	;
	v1678 = v1668
	v1679 = v1673
	v1680 = v1667
	goto L379
L377:
	;
	v1691 = v1668
	v1692 = v1673
	goto L378
L378:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1616)), 0, 4))) = v1691
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1616)), 4, 4))) = v1692
	goto L360
L379:
	;
	v1683 = int32(1)
	v1684 = v1678 + v1679 + v1683
	v1685 = F_strlen(m, v1684)
	mBase = m.M
	v1687 = v1680 - v1683
	if v1687 != 0 {
		v1678 = v1684
		v1679 = v1685
		v1680 = v1687
		goto L379
	} else {
		goto L381
	}
L380:
	;
	v1691 = v1684
	v1692 = v1685
	goto L378
L381:
	;
	goto L380
L382:
	;
	v1714 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4192, 4))) = int32(base.Ui32((v1706^base.I32_rotr(v1706, int32(16)))&int32(-16711936))>>(uint(v1714)%32)) ^ base.I32_rotr(v1706, v1714)
	v1724 = F_fwrite(m, v913+int32(4192), int32(1), int32(4), v960)
	mBase = m.M
	v1725 = m.ExcPending
	if v1725 != 0 {
		goto L1
	} else {
		goto L384
	}
L383:
	;
	v1775 = v1347 + int32(1)
	v1776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 40, 4)))
	if base.Ui32(v1775) < base.Ui32(int32(base.Ui32(v1776)>>(uint(int32(10))%32))&int32(1023)) {
		v1338 = v1338 + int32(20)
		v1347 = v1775
		goto L317
	} else {
		goto L398
	}
L384:
	;
	if v1724 == int32(4) {
		goto L385
	} else {
		goto L386
	}
L385:
	;
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4340, 4)))
	v1730 = F_fwrite(m, v1728, int32(1), v1706, v960)
	mBase = m.M
	v1731 = m.ExcPending
	if v1731 != 0 {
		goto L1
	} else {
		goto L388
	}
L386:
	;
	goto L387
L387:
	;
	v1733 = m.G1
	v1734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 0, 4)))
	v1738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v1738 == int32(0) {
		goto L391
	} else {
		goto L392
	}
L388:
	;
	if v1730 == v1706 {
		goto L383
	} else {
		goto L389
	}
L389:
	;
	goto L387
L390:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 88, 4))) = int32(8849338)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 84, 4))) = v1760
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 80, 4))) = v1734
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v910, int32(1), int32(1811), v913+int32(80))
	mBase = m.M
	v1770 = m.ExcPending
	if v1770 != 0 {
		goto L1
	} else {
		goto L397
	}
L391:
	;
	v1742 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v1742
	v1745 = v1742
	goto L393
L392:
	;
	v1745 = v1738
	goto L393
L393:
	;
	v1747 = v1734 >> (uint(int32(31)) % 32)
	v1749 = v1734 ^ v1747 - v1747
	if base.Ui32(v1749) <= base.Ui32(int32(79)) {
		goto L394
	} else {
		goto L395
	}
L394:
	;
	v1753 = v1749
	goto L396
L395:
	;
	v1753 = int32(0)
	goto L396
L396:
	;
	v1756 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753<<(uint(int32(1))%32))), 8390192, 2))))
	v1759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1745)), 20, 4)))
	v1760 = F___lctrans_impl(m, v1756+int32(8388608), v1759)
	mBase = m.M
	goto L390
L397:
	;
	v2399 = int32(100)
	goto L241
L398:
	;
	goto L318
L399:
	;
	v1814 = v1807
	v1817 = int32(0)
	goto L400
L400:
	;
	v1835 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1814)), 37, 1))))
	v1840 = v1817 + base.B2i32(v1835&int32(16) == int32(0))
	v1841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1814)), 60, 4)))
	if v1841 != 0 {
		v1814 = v1841
		v1817 = v1840
		goto L400
	} else {
		goto L402
	}
L401:
	;
	goto L270
L402:
	;
	goto L401
L403:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L404:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L405:
	;
	v1937 = m.G1
	v1944 = v1896
	goto L419
L406:
	;
	if v1892 == int32(4) {
		goto L407
	} else {
		goto L408
	}
L407:
	;
	v1896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 92, 4)))
	if v1896 != 0 {
		goto L405
	} else {
		goto L410
	}
L408:
	;
	goto L409
L409:
	;
	v1898 = m.G1
	v1899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1898)), 0, 4)))
	v1903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v1903 == int32(0) {
		goto L412
	} else {
		goto L413
	}
L410:
	;
	v2399 = int32(0)
	goto L241
L411:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 72, 4))) = int32(8831797)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 68, 4))) = v1925
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 64, 4))) = v1899
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v910, int32(1), int32(1811), v913-int32(-64))
	mBase = m.M
	v1935 = m.ExcPending
	if v1935 != 0 {
		goto L1
	} else {
		goto L418
	}
L412:
	;
	v1907 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v1907
	v1910 = v1907
	goto L414
L413:
	;
	v1910 = v1903
	goto L414
L414:
	;
	v1912 = v1899 >> (uint(int32(31)) % 32)
	v1914 = v1899 ^ v1912 - v1912
	if base.Ui32(v1914) <= base.Ui32(int32(79)) {
		goto L415
	} else {
		goto L416
	}
L415:
	;
	v1918 = v1914
	goto L417
L416:
	;
	v1918 = int32(0)
	goto L417
L417:
	;
	v1921 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918<<(uint(int32(1))%32))), 8390192, 2))))
	v1924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1910)), 20, 4)))
	v1925 = F___lctrans_impl(m, v1921+int32(8388608), v1924)
	mBase = m.M
	goto L411
L418:
	;
	v2399 = int32(100)
	goto L241
L419:
	;
	v1963 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 37, 1))))
	if v1963&int32(16) != 0 {
		v2394 = int32(0)
		goto L421
	} else {
		goto L422
	}
L420:
	;
	v2399 = v2394
	goto L241
L421:
	;
	if v2394 != 0 {
		v2399 = v2394
		goto L241
	} else {
		goto L471
	}
L422:
	;
	v1966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4208, 4))) = v1966 << (uint(int32(18)) % 32) & int32(-16777216)
	v1972 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 0, 8)))
	v1973 = int64(56)
	v1975 = int64(65280)
	v1977 = int64(40)
	v1980 = int64(16711680)
	v1982 = int64(24)
	v1984 = int64(4278190080)
	v1986 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4192, 8))) = v1972<<(uint(v1973)%64) | v1972&v1975<<(uint(v1977)%64) | (v1972&v1980<<(uint(v1982)%64) | v1972&v1984<<(uint(v1986)%64)) | (int64(base.Ui64(v1972)>>(uint(v1986)%64))&v1984 | int64(base.Ui64(v1972)>>(uint(v1982)%64))&v1980 | (int64(base.Ui64(v1972)>>(uint(v1977)%64))&v1975 | int64(base.Ui64(v1972)>>(uint(v1973)%64))))
	v2009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 32, 4)))
	v2010 = int32(16)
	v2013 = int32(-16711936)
	v2015 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4200, 4))) = int32(base.Ui32((v2009^base.I32_rotr(v2009, v2010))&v2013)>>(uint(v2015)%32)) ^ base.I32_rotr(v2009, v2015)
	v2021 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4204, 4))) = int32(base.Ui32((v2021^base.I32_rotr(v2021, v2010))&v2013)>>(uint(v2015)%32)) ^ base.I32_rotr(v2021, v2015)
	v2033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 28, 4)))
	v2034 = int32(1023)
	v2035 = v2033 & v2034
	v2039 = int32(50332416)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4216, 4))) = int32(base.Ui32((v2035|base.I32_rotr(v2035, v2010))&v2039)>>(uint(v2015)%32)) ^ base.I32_rotr(v2035, v2015)
	v2047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 32, 4)))
	v2049 = v2047 & v2034
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4228, 4))) = int32(base.Ui32((v2049|base.I32_rotr(v2049, v2010))&v2039)>>(uint(v2015)%32)) ^ base.I32_rotr(v2049, v2015)
	v2062 = int32(base.Ui32(v1966) >> (uint(int32(14)) % 32))
	v2064 = v2062 & int32(4095)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4212, 4))) = int32(base.Ui32((v2062^base.I32_rotr(v2064, v2010))&int32(251662080))>>(uint(v2015)%32)) ^ base.I32_rotr(v2064, v2015)
	v2076 = int32(10)
	v2077 = int32(base.Ui32(v2033) >> (uint(v2076) % 32))
	v2079 = v2077 & v2034
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4220, 4))) = int32(base.Ui32((v2077^base.I32_rotr(v2079, v2010))&v2039)>>(uint(v2015)%32)) ^ base.I32_rotr(v2079, v2015)
	v2092 = int32(base.Ui32(v2047) >> (uint(v2076) % 32))
	v2094 = v2092 & v2034
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4224, 4))) = int32(base.Ui32((v2092^base.I32_rotr(v2094, v2010))&v2039)>>(uint(v2015)%32)) ^ base.I32_rotr(v2094, v2015)
	v2110 = F_fwrite(m, v913+int32(4192), int32(1), int32(40), v960)
	mBase = m.M
	v2111 = m.ExcPending
	if v2111 != 0 {
		goto L1
	} else {
		goto L423
	}
L423:
	;
	if v2110 != int32(40) {
		goto L424
	} else {
		goto L425
	}
L424:
	;
	v2114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1937)), 0, 4)))
	v2118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v2118 == int32(0) {
		goto L428
	} else {
		goto L429
	}
L425:
	;
	goto L426
L426:
	;
	v2152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 12, 4)))
	v2153 = F_strlen(m, v2152)
	mBase = m.M
	v2154 = int32(1)
	v2155 = v2153 + v2154
	if base.Ui32(v2155) <= base.Ui32(v2154) {
		goto L240
	} else {
		goto L435
	}
L427:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 56, 4))) = int32(8857632)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 52, 4))) = v2140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 48, 4))) = v2114
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v910, int32(1), int32(1811), v913+int32(48))
	mBase = m.M
	v2150 = m.ExcPending
	if v2150 != 0 {
		goto L1
	} else {
		goto L434
	}
L428:
	;
	v2122 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v2122
	v2125 = v2122
	goto L430
L429:
	;
	v2125 = v2118
	goto L430
L430:
	;
	v2127 = v2114 >> (uint(int32(31)) % 32)
	v2129 = v2114 ^ v2127 - v2127
	if base.Ui32(v2129) <= base.Ui32(int32(79)) {
		goto L431
	} else {
		goto L432
	}
L431:
	;
	v2133 = v2129
	goto L433
L432:
	;
	v2133 = int32(0)
	goto L433
L433:
	;
	v2136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2133<<(uint(int32(1))%32))), 8390192, 2))))
	v2139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2125)), 20, 4)))
	v2140 = F___lctrans_impl(m, v2136+int32(8388608), v2139)
	mBase = m.M
	goto L427
L434:
	;
	v2399 = int32(100)
	goto L241
L435:
	;
	v2163 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4192, 4))) = int32(base.Ui32((v2155^base.I32_rotr(v2155, int32(16)))&int32(-16711936))>>(uint(v2163)%32)) ^ base.I32_rotr(v2155, v2163)
	v2173 = F_fwrite(m, v913+int32(4192), int32(1), int32(4), v960)
	mBase = m.M
	v2174 = m.ExcPending
	if v2174 != 0 {
		goto L1
	} else {
		goto L437
	}
L436:
	;
	v2220 = int32(0)
	v2221 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 32, 2))))
	if v2221&int32(1023) == v2220 {
		v2394 = v2220
		goto L421
	} else {
		goto L451
	}
L437:
	;
	if v2173 == int32(4) {
		goto L438
	} else {
		goto L439
	}
L438:
	;
	v2177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 12, 4)))
	v2179 = F_fwrite(m, v2177, int32(1), v2155, v960)
	mBase = m.M
	v2180 = m.ExcPending
	if v2180 != 0 {
		goto L1
	} else {
		goto L441
	}
L439:
	;
	goto L440
L440:
	;
	v2182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1937)), 0, 4)))
	v2186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v2186 == int32(0) {
		goto L444
	} else {
		goto L445
	}
L441:
	;
	if v2179 == v2155 {
		goto L436
	} else {
		goto L442
	}
L442:
	;
	goto L440
L443:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 40, 4))) = int32(8849286)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 36, 4))) = v2208
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 32, 4))) = v2182
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v910, int32(1), int32(1811), v913+int32(32))
	mBase = m.M
	v2218 = m.ExcPending
	if v2218 != 0 {
		goto L1
	} else {
		goto L450
	}
L444:
	;
	v2190 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v2190
	v2193 = v2190
	goto L446
L445:
	;
	v2193 = v2186
	goto L446
L446:
	;
	v2195 = v2182 >> (uint(int32(31)) % 32)
	v2197 = v2182 ^ v2195 - v2195
	if base.Ui32(v2197) <= base.Ui32(int32(79)) {
		goto L447
	} else {
		goto L448
	}
L447:
	;
	v2201 = v2197
	goto L449
L448:
	;
	v2201 = int32(0)
	goto L449
L449:
	;
	v2204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2201<<(uint(int32(1))%32))), 8390192, 2))))
	v2207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2193)), 20, 4)))
	v2208 = F___lctrans_impl(m, v2204+int32(8388608), v2207)
	mBase = m.M
	goto L443
L450:
	;
	v2399 = int32(100)
	goto L241
L451:
	;
	v2242 = int32(4)
	v2243 = int32(0)
	goto L453
L452:
	;
	v2332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1937)), 0, 4)))
	v2336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v2336 == int32(0) {
		goto L464
	} else {
		goto L465
	}
L453:
	;
	v2252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 40, 4)))
	v2253 = v2252 + v2242
	v2256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2253+int32(4))), 0, 2))))
	v2259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2253+int32(6))), 0, 1))))
	v2260 = int32(16)
	v2262 = v2256 | v2259<<(uint(v2260)%32)
	v2264 = v2262 & int32(4095)
	v2270 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4340, 4))) = int32(base.Ui32((v2256|base.I32_rotr(v2264, v2260))&int32(251662080))>>(uint(v2270)%32)) ^ base.I32_rotr(v2264, v2270)
	v2282 = (v2259<<(uint(int32(25))%32) | int32(base.Ui32(v2262)>>(uint(int32(12))%32))) & int32(-2147482625)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4344, 4))) = int32(base.Ui32((v2282|base.I32_rotr(v2282, v2260))&int32(-2097118464))>>(uint(v2270)%32)) ^ base.I32_rotr(v2282, v2270)
	v2294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2253)), 0, 4)))
	if v2294 != 0 {
		goto L455
	} else {
		goto L456
	}
L454:
	;
	v2394 = int32(0)
	goto L421
L455:
	;
	v2296 = v2294
	goto L457
L456:
	;
	v2296 = int32(8953159)
	goto L457
L457:
	;
	v2297 = F_strlen(m, v2296)
	mBase = m.M
	v2298 = int32(1)
	v2299 = v2297 + v2298
	v2305 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4348, 4))) = int32(base.Ui32((v2299^base.I32_rotr(v2299, int32(16)))&int32(-16711936))>>(uint(v2305)%32)) ^ base.I32_rotr(v2299, v2305)
	v2315 = F_fwrite(m, v913+int32(4340), v2298, int32(12), v960)
	mBase = m.M
	v2316 = m.ExcPending
	if v2316 != 0 {
		goto L1
	} else {
		goto L458
	}
L458:
	;
	if v2315 != int32(12) {
		goto L452
	} else {
		goto L459
	}
L459:
	;
	v2320 = F_fwrite(m, v2296, int32(1), v2299, v960)
	mBase = m.M
	v2321 = m.ExcPending
	if v2321 != 0 {
		goto L1
	} else {
		goto L460
	}
L460:
	;
	if v2320 != v2299 {
		goto L452
	} else {
		goto L461
	}
L461:
	;
	v2326 = v2243 + int32(1)
	v2327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 32, 4)))
	if base.Ui32(v2326) < base.Ui32(v2327&int32(1023)) {
		v2242 = v2242 + int32(12)
		v2243 = v2326
		goto L453
	} else {
		goto L462
	}
L462:
	;
	goto L454
L463:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 24, 4))) = int32(8836392)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 20, 4))) = v2358
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 16, 4))) = v2332
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v910, int32(1), int32(1811), v913+int32(16))
	mBase = m.M
	v2368 = m.ExcPending
	if v2368 != 0 {
		goto L1
	} else {
		goto L470
	}
L464:
	;
	v2340 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v2340
	v2343 = v2340
	goto L466
L465:
	;
	v2343 = v2336
	goto L466
L466:
	;
	v2345 = v2332 >> (uint(int32(31)) % 32)
	v2347 = v2332 ^ v2345 - v2345
	if base.Ui32(v2347) <= base.Ui32(int32(79)) {
		goto L467
	} else {
		goto L468
	}
L467:
	;
	v2351 = v2347
	goto L469
L468:
	;
	v2351 = int32(0)
	goto L469
L469:
	;
	v2354 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2351<<(uint(int32(1))%32))), 8390192, 2))))
	v2357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2343)), 20, 4)))
	v2358 = F___lctrans_impl(m, v2354+int32(8388608), v2357)
	mBase = m.M
	goto L463
L470:
	;
	v2394 = int32(100)
	goto L421
L471:
	;
	v2395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 60, 4)))
	if v2395 != 0 {
		v1944 = v2395
		goto L419
	} else {
		goto L472
	}
L472:
	;
	goto L420
L473:
	;
	v2422 = F_fclose(m, v960)
	mBase = m.M
	v2423 = m.ExcPending
	if v2423 != 0 {
		goto L1
	} else {
		goto L474
	}
L474:
	;
	if v2420|v2422 != 0 {
		goto L237
	} else {
		goto L475
	}
L475:
	;
	v2492 = l0
	v2493 = l1
	v2495 = v2399
	v2497 = v610
	v2499 = v41
	v2501 = v635
	v2510 = v27
	v2511 = v189
	v2512 = v53
	v2513 = v66
	goto L236
L476:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L477:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 8, 4))) = v2481
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4, 4))) = v2455
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 0, 4))) = v913 + int32(192)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v910, int32(1), int32(1004), v913)
	mBase = m.M
	v2490 = m.ExcPending
	if v2490 != 0 {
		goto L1
	} else {
		goto L484
	}
L478:
	;
	v2463 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v2463
	v2466 = v2463
	goto L480
L479:
	;
	v2466 = v2459
	goto L480
L480:
	;
	v2468 = v2455 >> (uint(int32(31)) % 32)
	v2470 = v2455 ^ v2468 - v2468
	if base.Ui32(v2470) <= base.Ui32(int32(79)) {
		goto L481
	} else {
		goto L482
	}
L481:
	;
	v2474 = v2470
	goto L483
L482:
	;
	v2474 = int32(0)
	goto L483
L483:
	;
	v2477 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2474<<(uint(int32(1))%32))), 8390192, 2))))
	v2480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2466)), 20, 4)))
	v2481 = F___lctrans_impl(m, v2477+int32(8388608), v2480)
	mBase = m.M
	goto L477
L484:
	;
	v2492 = l0
	v2493 = l1
	v2495 = int32(100)
	v2497 = v610
	v2499 = v41
	v2501 = v635
	v2510 = v27
	v2511 = v189
	v2512 = v53
	v2513 = v66
	goto L236
L485:
	;
	v2566 = F__ZN2ib4warnD2Ev(m, v2522)
	mBase = m.M
	v2567 = m.ExcPending
	if v2567 != 0 {
		goto L1
	} else {
		goto L504
	}
L486:
	;
	base.MemoryFill(m, v2501, int32(0), int32(140))
	v2522 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v2501)
	mBase = m.M
	v2523 = m.ExcPending
	if v2523 != 0 {
		goto L1
	} else {
		goto L489
	}
L487:
	;
	goto L488
L488:
	;
	base.MemoryFill(m, v2501, int32(0), int32(140))
	v2540 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v2501)
	mBase = m.M
	v2541 = m.ExcPending
	if v2541 != 0 {
		goto L1
	} else {
		goto L495
	}
L489:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2501)), 140, 4))) = int32(8641626)
	goto L490
L490:
	;
	v2528 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2522, v2501+int32(140))
	mBase = m.M
	v2529 = m.ExcPending
	if v2529 != 0 {
		goto L492
	} else {
		goto L493
	}
L492:
	;
	v2530 = int32(m.ExcTag)
	v2531 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v2501
	v2534 = F__ZN2ib4warnD2Ev(m, v2522)
	mBase = m.M
	v2535 = m.ExcPending
	if v2535 != 0 {
		goto L1
	} else {
		goto L494
	}
L493:
	;
	goto L485
L494:
	;
	{
		m.ExcTag = uint32(v2530)
		m.ExcVals[0] = uint64(v2531)
		m.ExcPending = 1
	}
	goto L1
L495:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2501)), 140, 4))) = int32(8925465)
	goto L496
L496:
	;
	v2546 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2540, v2501+int32(140))
	mBase = m.M
	v2547 = m.ExcPending
	if v2547 != 0 {
		goto L498
	} else {
		goto L499
	}
L497:
	;
	F__ZN2ib4infoD2Ev(m, v2540)
	mBase = m.M
	v2565 = m.ExcPending
	if v2565 != 0 {
		goto L1
	} else {
		goto L503
	}
L498:
	;
	v2557 = int32(m.ExcTag)
	v2558 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v2501
	F__ZN2ib4infoD2Ev(m, v2540)
	mBase = m.M
	v2562 = m.ExcPending
	if v2562 != 0 {
		goto L1
	} else {
		goto L502
	}
L499:
	;
	v2548 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v2546, v652)
	mBase = m.M
	v2549 = m.ExcPending
	if v2549 != 0 {
		goto L498
	} else {
		goto L500
	}
L500:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2501)), 140, 4))) = int32(8579161)
	v2554 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2548, v2501+int32(140))
	mBase = m.M
	v2555 = m.ExcPending
	if v2555 != 0 {
		goto L498
	} else {
		goto L501
	}
L501:
	;
	goto L497
L502:
	;
	{
		m.ExcTag = uint32(v2557)
		m.ExcVals[0] = uint64(v2558)
		m.ExcPending = 1
	}
	goto L1
L503:
	;
	v2588 = v2492
	v2589 = v2493
	v2593 = v2497
	v2595 = v2499
	v2597 = v2501
	v2606 = v2510
	v2607 = v2511
	v2608 = v2512
	v2609 = v2513
	goto L207
L504:
	;
	v2588 = v2492
	v2589 = v2493
	v2593 = v2497
	v2595 = v2499
	v2597 = v2501
	v2606 = v2510
	v2607 = v2511
	v2608 = v2512
	v2609 = v2513
	goto L207
L505:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 140, 4))) = int32(8915777)
	goto L506
L506:
	;
	v2577 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2571, v635+int32(140))
	mBase = m.M
	v2578 = m.ExcPending
	if v2578 != 0 {
		goto L508
	} else {
		goto L509
	}
L507:
	;
	v2586 = F__ZN2ib4warnD2Ev(m, v2571)
	mBase = m.M
	v2587 = m.ExcPending
	if v2587 != 0 {
		goto L1
	} else {
		goto L511
	}
L508:
	;
	v2579 = int32(m.ExcTag)
	v2580 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v635
	v2583 = F__ZN2ib4warnD2Ev(m, v2571)
	mBase = m.M
	v2584 = m.ExcPending
	if v2584 != 0 {
		goto L1
	} else {
		goto L510
	}
L509:
	;
	goto L507
L510:
	;
	{
		m.ExcTag = uint32(v2579)
		m.ExcVals[0] = uint64(v2580)
		m.ExcPending = 1
	}
	goto L1
L511:
	;
	v2588 = l0
	v2589 = l1
	v2593 = v610
	v2595 = v41
	v2597 = v635
	v2606 = v27
	v2607 = v189
	v2608 = v53
	v2609 = v66
	goto L207
L512:
	;
	v2625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2595)), 1608, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2595)), 1608, 4))) = v2625 + int32(1)
	v3235 = v2588
	v3236 = v2589
	v3242 = v2595
	v3253 = v2606
	v3254 = v2607
	v3255 = v2608
	v3256 = v2609
	goto L116
L513:
	;
	if v2613 == int32(0) {
		goto L514
	} else {
		goto L515
	}
L514:
	;
	m.G0 = v2597 + int32(144)
	goto L512
L515:
	;
	goto L516
L516:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8733189), int32(8705523), int32(595))
	mBase = m.M
	v2624 = m.ExcPending
	if v2624 != 0 {
		goto L1
	} else {
		goto L517
	}
L517:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L518:
	;
	if l2 != int32(2) {
		goto L519
	} else {
		goto L520
	}
L519:
	;
	v2634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1464, 4)))
	if v2634 == int32(0) {
		goto L117
	} else {
		goto L522
	}
L520:
	;
	v2643 = v610
	goto L521
L521:
	;
	v2644 = int32(0)
	v2646 = m.G0
	v2648 = v2646 - int32(4160)
	m.G0 = v2648
	v2650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1464, 4)))
	if v2650 != 0 {
		goto L527
	} else {
		goto L528
	}
L522:
	;
	v2637 = F_thd_kill_level(m, v2634)
	mBase = m.M
	v2638 = m.ExcPending
	if v2638 != 0 {
		goto L1
	} else {
		goto L523
	}
L523:
	;
	if v2637 == int32(0) {
		goto L117
	} else {
		goto L524
	}
L524:
	;
	v2641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v2642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2641)), 4, 4)))
	v2643 = v2642
	goto L521
L525:
	;
	v2857 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746559, 0, 1))))
	if v2857 == int32(1) {
		goto L571
	} else {
		goto L572
	}
L526:
	;
	F__ZN2ib4infoD2Ev(m, v2818)
	mBase = m.M
	v2853 = m.ExcPending
	if v2853 != 0 {
		goto L1
	} else {
		goto L570
	}
L527:
	;
	v2651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2643)), 344, 4)))
	if v2651 != int32(2) {
		goto L530
	} else {
		goto L531
	}
L528:
	;
	goto L529
L529:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8825870), int32(8705523), int32(608))
	mBase = m.M
	v2851 = m.ExcPending
	if v2851 != 0 {
		goto L1
	} else {
		goto L569
	}
L530:
	;
	v2659 = v2644
	v2662 = v2644
	goto L533
L531:
	;
	goto L532
L532:
	;
	v2801 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
	if v2801 != 0 {
		goto L525
	} else {
		goto L558
	}
L533:
	;
	v2680 = int32(60)
	v2681 = base.I32_div_u_s(v2659, v2680)
	if v2662+v2681*v2680 == int32(0) {
		goto L535
	} else {
		goto L536
	}
L534:
	;
	goto L532
L535:
	;
	v2688 = v2648 + int32(144)
	base.MemoryFill(m, v2688, int32(0), int32(140))
	v2694 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v2688)
	mBase = m.M
	v2695 = m.ExcPending
	if v2695 != 0 {
		goto L1
	} else {
		goto L538
	}
L536:
	;
	goto L537
L537:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2648)), 144, 8))) = int64(1000000000)
	v2724 = int32(1)
	v2734 = m.G0
	v2736 = v2734 - int32(16)
	m.G0 = v2736
	v2738 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2648+int32(144))), 0, 8)))
	if v2738 <= int64(0) {
		goto L548
	} else {
		goto L549
	}
L538:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2648)), 4, 4))) = int32(8922634)
	goto L539
L539:
	;
	v2700 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2694, v2648+int32(4))
	mBase = m.M
	v2701 = m.ExcPending
	if v2701 != 0 {
		goto L541
	} else {
		goto L542
	}
L540:
	;
	v2718 = F__ZN2ib4warnD2Ev(m, v2694)
	mBase = m.M
	v2719 = m.ExcPending
	if v2719 != 0 {
		goto L1
	} else {
		goto L546
	}
L541:
	;
	v2711 = int32(m.ExcTag)
	v2712 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v2648
	v2715 = F__ZN2ib4warnD2Ev(m, v2694)
	mBase = m.M
	v2716 = m.ExcPending
	if v2716 != 0 {
		goto L1
	} else {
		goto L545
	}
L542:
	;
	v2702 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v2700, v2643+int32(12))
	mBase = m.M
	v2703 = m.ExcPending
	if v2703 != 0 {
		goto L541
	} else {
		goto L543
	}
L543:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2648)), 4, 4))) = int32(8620748)
	v2708 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2702, v2648+int32(4))
	mBase = m.M
	v2709 = m.ExcPending
	if v2709 != 0 {
		goto L541
	} else {
		goto L544
	}
L544:
	;
	goto L540
L545:
	;
	{
		m.ExcTag = uint32(v2711)
		m.ExcVals[0] = uint64(v2712)
		m.ExcPending = 1
	}
	goto L1
L546:
	;
	goto L537
L547:
	;
	v2773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2643)), 344, 4)))
	if v2773 != int32(2) {
		v2659 = v2659 + v2724
		v2662 = v2662 - v2724
		goto L533
	} else {
		goto L557
	}
L548:
	;
	m.G0 = v2736 + int32(16)
	goto L547
L549:
	;
	v2742 = base.I64_div_u_s(v2738, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2736)), 0, 8))) = v2742
	v2746 = v2742*int64(3294967296) + v2738
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2736)), 8, 4))) = uint32(v2746)
	v2748 = m.G1
	goto L550
L550:
	;
	v2754 = F_clock_nanosleep(m, v2736)
	mBase = m.M
	if v2754 != 0 {
		goto L552
	} else {
		goto L553
	}
L551:
	;
	goto L548
L552:
	;
	v2755 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2755)), 0, 4))) = v2754
	v2759 = int32(-1)
	goto L554
L553:
	;
	v2759 = int32(0)
	goto L554
L554:
	;
	if v2759 != int32(-1) {
		goto L548
	} else {
		goto L555
	}
L555:
	;
	v2762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2748)), 0, 4)))
	if v2762 == int32(27) {
		goto L550
	} else {
		goto L556
	}
L556:
	;
	goto L551
L557:
	;
	goto L534
L558:
	;
	F__Z26srv_get_meta_data_filenameP12dict_table_tPcm(m, v2643, v2648+int32(144))
	mBase = m.M
	v2805 = m.ExcPending
	if v2805 != 0 {
		goto L1
	} else {
		goto L559
	}
L559:
	;
	v2809 = F__Z29os_file_delete_if_exists_funcPKcPb(m, v2648+int32(144), int32(0))
	mBase = m.M
	v2810 = m.ExcPending
	if v2810 != 0 {
		goto L1
	} else {
		goto L560
	}
L560:
	;
	v2812 = v2648 + int32(4)
	base.MemoryFill(m, v2812, int32(0), int32(140))
	v2818 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v2812)
	mBase = m.M
	v2819 = m.ExcPending
	if v2819 != 0 {
		goto L1
	} else {
		goto L561
	}
L561:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2648)), 4156, 4))) = int32(8912400)
	goto L562
L562:
	;
	v2824 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2818, v2648+int32(4156))
	mBase = m.M
	v2825 = m.ExcPending
	if v2825 != 0 {
		goto L564
	} else {
		goto L565
	}
L564:
	;
	v2840 = int32(m.ExcTag)
	v2841 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v2648
	F__ZN2ib4infoD2Ev(m, v2818)
	mBase = m.M
	v2845 = m.ExcPending
	if v2845 != 0 {
		goto L1
	} else {
		goto L568
	}
L565:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2648)), 4156, 4))) = v2648 + int32(144)
	v2831 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2824, v2648+int32(4156))
	mBase = m.M
	v2832 = m.ExcPending
	if v2832 != 0 {
		goto L564
	} else {
		goto L566
	}
L566:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2648)), 4156, 4))) = int32(8912782)
	v2837 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2831, v2648+int32(4156))
	mBase = m.M
	v2838 = m.ExcPending
	if v2838 != 0 {
		goto L564
	} else {
		goto L567
	}
L567:
	;
	goto L526
L568:
	;
	{
		m.ExcTag = uint32(v2840)
		m.ExcVals[0] = uint64(v2841)
		m.ExcPending = 1
	}
	goto L1
L569:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L570:
	;
	goto L525
L571:
	;
	v2860 = m.G0
	v2862 = v2860 - int32(144)
	m.G0 = v2862
	v2866 = base.AtomicLoad32_8u(m, int32(27587081), int32(0))
	if v2866 == int32(1) {
		goto L574
	} else {
		goto L575
	}
L572:
	;
	goto L573
L573:
	;
	v3160 = F__Z21row_quiesce_set_stateP12dict_table_t12ib_quiesce_tP5trx_t(m, v2643, int32(0), v41)
	mBase = m.M
	v3161 = m.ExcPending
	if v3161 != 0 {
		goto L1
	} else {
		goto L632
	}
L574:
	;
	v2869 = m.G0
	v2871 = v2869 - int32(16)
	m.G0 = v2871
	v2873 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2871)), 12, 1))) = uint8(v2873)
	v2875 = int32(27745544)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2871)), 8, 4))) = v2875
	F__ZNSt3__25mutex4lockEv(m, v2875)
	mBase = m.M
	v2879 = m.ExcPending
	if v2879 != 0 {
		goto L1
	} else {
		goto L577
	}
L575:
	;
	goto L576
L576:
	;
	m.G0 = v2862 + int32(144)
	goto L573
L577:
	;
	v2881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745532, 0, 4)))
	if v2881 != int32(12321) {
		goto L579
	} else {
		goto L580
	}
L578:
	;
	m.G0 = v2871 + int32(16)
	goto L590
L579:
	;
	v2968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2871)), 8, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v2968)
	mBase = m.M
	v2970 = m.ExcPending
	if v2970 != 0 {
		goto L1
	} else {
		goto L589
	}
L580:
	;
	v2884 = int32(27745620)
	v2886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745620, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745620, 0, 4))) = v2886 + int32(1)
	v2891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745616, 0, 4)))
	if v2891 == int32(0) {
		goto L581
	} else {
		goto L582
	}
L581:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745620, 0, 4))) = v2886
	v2898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745624, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745532, 0, 4))) = v2898
	goto L579
L582:
	;
	goto L583
L583:
	;
	goto L584
L584:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, int32(27745568), v2871+int32(8))
	mBase = m.M
	v2928 = m.ExcPending
	if v2928 != 0 {
		goto L1
	} else {
		goto L586
	}
L585:
	;
	v2933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745624, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745532, 0, 4))) = v2933
	v2935 = int32(27745620)
	v2937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745620, 0, 4)))
	v2938 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745620, 0, 4))) = v2937 - v2938
	v2941 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2871)), 12, 1))))
	if v2941 != v2938 {
		goto L578
	} else {
		goto L588
	}
L586:
	;
	v2930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745616, 0, 4)))
	if v2930 != 0 {
		goto L584
	} else {
		goto L587
	}
L587:
	;
	goto L585
L588:
	;
	goto L579
L589:
	;
	goto L578
L590:
	;
	v3000 = int32(0)
	v3004 = base.AtomicRmwCmpxchg32(m, int32(27587008), v3000, v3000, int32(2147483647))
	goto L594
L591:
	;
	if v3004 != 0 {
		goto L597
	} else {
		goto L598
	}
L593:
	;
	goto L591
L594:
	;
	goto L596
L596:
	;
	goto L593
L597:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(27587008))
	mBase = m.M
	v3011 = m.ExcPending
	if v3011 != 0 {
		goto L1
	} else {
		goto L600
	}
L598:
	;
	goto L599
L599:
	;
	v3015 = base.AtomicRmwSub32(m, int32(27587008), int32(76), int32(1))
	switch v3015 {
	case 0:
		goto L603
	case 1:
		goto L602
	default:
		goto L601
	}
L600:
	;
	goto L599
L601:
	;
	goto L615
L602:
	;
	base.MemoryFill(m, v2862, int32(0), int32(140))
	v3024 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v2862)
	mBase = m.M
	v3025 = m.ExcPending
	if v3025 != 0 {
		goto L1
	} else {
		goto L605
	}
L603:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8675791), int32(8701718), int32(1192))
	mBase = m.M
	v3020 = m.ExcPending
	if v3020 != 0 {
		goto L1
	} else {
		goto L604
	}
L604:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L605:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2862)), 140, 4))) = int32(8651758)
	goto L606
L606:
	;
	v3030 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v3024, v2862+int32(140))
	mBase = m.M
	v3031 = m.ExcPending
	if v3031 != 0 {
		goto L608
	} else {
		goto L609
	}
L607:
	;
	F__ZN2ib4infoD2Ev(m, v3024)
	mBase = m.M
	v3040 = m.ExcPending
	if v3040 != 0 {
		goto L1
	} else {
		goto L611
	}
L608:
	;
	v3032 = int32(m.ExcTag)
	v3033 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v2862
	F__ZN2ib4infoD2Ev(m, v3024)
	mBase = m.M
	v3037 = m.ExcPending
	if v3037 != 0 {
		goto L1
	} else {
		goto L610
	}
L609:
	;
	goto L607
L610:
	;
	{
		m.ExcTag = uint32(v3032)
		m.ExcVals[0] = uint64(v3033)
		m.ExcPending = 1
	}
	goto L1
L611:
	;
	v3042 = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27745864), int32(0), 4))), uint32(v3042))
	v3046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
	v3048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3046)), 0, 4)))
	v3049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3048)), 4, 4)))
	m.T0[v3049].(func(*base.Module, int32, int32))(m, v3046, int32(27745528))
	mBase = m.M
	v3051 = m.ExcPending
	if v3051 != 0 {
		goto L1
	} else {
		goto L612
	}
L612:
	;
	v3053 = int32(0)
	v3054 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569472), int32(0), 4)))))
	if v3054&int32(4) == v3053 {
		goto L601
	} else {
		goto L613
	}
L613:
	;
	v3060 = int64(1)
	v3062 = base.AtomicRmwAdd64(m, int32(12504), int32(27550640), v3060)
	v3064 = v3062 + v3060
	v3066 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563152, 0, 8)))
	if base.Ui64(v3064) <= base.Ui64(v3066) {
		goto L601
	} else {
		goto L614
	}
L614:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563152, 0, 8))) = v3064
	goto L601
L615:
	;
	v3072 = int32(27587008)
	goto L619
L616:
	;
	goto L576
L618:
	;
	goto L616
L619:
	;
	v3082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587008, 4, 4)))
	v3083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587008, 0, 4)))
	v3084 = int32(1)
	v3088 = v3083 & int32(2147483647)
	if v3088 != v3084 {
		goto L621
	} else {
		goto L622
	}
L620:
	;
	if v3095 != 0 {
		goto L628
	} else {
		goto L629
	}
L621:
	;
	v3091 = v3083 - v3084
	goto L623
L622:
	;
	v3091 = int32(0)
	goto L623
L623:
	;
	if v3088 != int32(2147483647) {
		goto L624
	} else {
		goto L625
	}
L624:
	;
	v3095 = v3091
	goto L626
L625:
	;
	v3095 = int32(0)
	goto L626
L626:
	;
	v3097 = base.AtomicRmwCmpxchg32(m, v3072, int32(0), v3083, v3095)
	if v3097 != v3083 {
		goto L619
	} else {
		goto L627
	}
L627:
	;
	goto L620
L628:
	;
	goto L618
L629:
	;
	v3099 = int32(0)
	if base.B2i32(v3082 == v3099)&base.B2i32(v3099 <= v3083) != 0 {
		goto L628
	} else {
		goto L630
	}
L630:
	;
	F___wasilibc_futex_wake_wasix(m, v3072, v3088)
	mBase = m.M
	goto L628
L631:
	;
	v3172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1608, 4)))
	if v3172 == int32(0) {
		goto L115
	} else {
		goto L637
	}
L632:
	;
	if v3160 == int32(0) {
		goto L633
	} else {
		goto L634
	}
L633:
	;
	m.G0 = v2648 + int32(4160)
	goto L631
L634:
	;
	goto L635
L635:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8733189), int32(8705523), int32(644))
	mBase = m.M
	v3171 = m.ExcPending
	if v3171 != 0 {
		goto L1
	} else {
		goto L636
	}
L636:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L637:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1608, 4))) = v3172 - int32(1)
	goto L117
L638:
	;
	v3229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v3230 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3229)), 100, 4))) = v3230
	v3232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3232)), 108, 4))) = v3230
	v3235 = l0
	v3236 = l1
	v3242 = v41
	v3253 = v27
	v3254 = v189
	v3255 = v53
	v3256 = v66
	goto L116
L639:
	;
	v3203 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1620, 1))) = uint8(v3203)
	v3205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1488, 4)))
	if v3205 == v3203 {
		goto L114
	} else {
		goto L640
	}
L640:
	;
	v3209 = v3205 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1488, 4))) = v3209
	if v3209 != 0 {
		v3491 = v3202
		v3504 = v27
		goto L10
	} else {
		goto L641
	}
L641:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1492, 4))) = int32(0)
	v3213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v3214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3213)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3213)), 16, 4))) = v3214 & int32(-17)
	if v53 == int64(0) {
		goto L642
	} else {
		goto L643
	}
L642:
	;
	if v66 != 0 {
		v3491 = v3202
		v3504 = v27
		goto L10
	} else {
		goto L645
	}
L643:
	;
	goto L644
L644:
	;
	v3223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1432, 1))))
	if v3223&int32(2) != 0 {
		v3491 = v3202
		v3504 = v27
		goto L10
	} else {
		goto L647
	}
L645:
	;
	v3221 = F__ZL15innobase_commitP3THDb(m, l1, int32(1))
	mBase = m.M
	v3222 = m.ExcPending
	if v3222 != 0 {
		goto L1
	} else {
		goto L646
	}
L646:
	;
	v3491 = v3202
	v3504 = v27
	goto L10
L647:
	;
	v3226 = int32(0)
	base.AtomicStore32_8(m, v41, int32(1384), v3226)
	v3491 = v3202
	v3504 = v27
	goto L10
L648:
	;
	v3327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3242)), 1433, 1))))
	if v3327 != 0 {
		goto L661
	} else {
		goto L662
	}
L649:
	;
	v3284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3264)), 0, 4)))
	v3287 = v3236 + v3284<<(uint(int32(5))%32)
	v3291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3287+int32(0))), 7560, 4)))
	if v3291 != 0 {
		goto L654
	} else {
		goto L655
	}
L651:
	;
	goto L652
L652:
	;
	v3281 = v3267 + int32(20)
	goto L649
L654:
	;
	goto L648
L655:
	;
	v3293 = v3287 + int32(7556)
	v3294 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3293)), 8, 1))) = uint8(v3294)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3293)), 4, 4))) = v3264
	v3297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3281)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3293)), 0, 4))) = v3297
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3281)), 4, 4))) = v3293
	v3300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3281)), 0, 1))))
	v3301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3264)), 40, 4)))
	v3304 = v3300 | base.B2i32(v3301 == v3294)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3281)), 0, 1))) = uint8(v3304)
	v3306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 9936, 4)))
	v3307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3306)), 44, 4)))
	if v3307 == int32(-1) {
		goto L656
	} else {
		goto L657
	}
L656:
	;
	v3310 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3306)), 68, 8))) = v3310
	v3313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3306)), 64, 4))) = v3313
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3306)), 56, 8))) = int64(7235411361152596301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3306)), 52, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3306)), 44, 8))) = int64(85899345921)
	goto L658
L657:
	;
	goto L658
L658:
	;
	if v3264 == int32(27471048) {
		goto L654
	} else {
		goto L659
	}
L659:
	;
	v3323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 10184, 4)))
	if v3323 != 0 {
		goto L654
	} else {
		goto L660
	}
L660:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 10184, 4))) = int32(0)
	goto L654
L661:
	;
	if v3255 == int64(0) {
		goto L677
	} else {
		goto L678
	}
L662:
	;
	v3328 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3242)), 1433, 1))) = uint8(v3328)
	v3330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 1906, 1))))
	if v3330&int32(24) == int32(0) {
		goto L661
	} else {
		goto L663
	}
L663:
	;
	v3338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 9936, 4)))
	goto L666
L664:
	;
	goto L661
L665:
	;
	v3355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3264)), 0, 4)))
	v3358 = v3236 + v3355<<(uint(int32(5))%32)
	v3362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3358+int32(12))), 7560, 4)))
	if v3362 != 0 {
		goto L670
	} else {
		goto L671
	}
L666:
	;
	v3339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 10340, 4)))
	v3340 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 10340, 4))) = v3339 | v3340
	v3344 = v3338 + int32(4)
	v3345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 10360, 1))))
	if v3345 != v3340 {
		goto L665
	} else {
		goto L669
	}
L669:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 10340, 4))) = v3339 | int32(8193)
	goto L665
L670:
	;
	goto L664
L671:
	;
	v3364 = v3358 + int32(7568)
	v3365 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3364)), 8, 1))) = uint8(v3365)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3364)), 4, 4))) = v3264
	v3368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3344)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3364)), 0, 4))) = v3368
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3344)), 4, 4))) = v3364
	v3371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3344)), 0, 1))))
	v3372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3264)), 40, 4)))
	v3375 = v3371 | base.B2i32(v3372 == v3365)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3344)), 0, 1))) = uint8(v3375)
	v3377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 9936, 4)))
	v3378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3377)), 44, 4)))
	if v3378 == int32(-1) {
		goto L672
	} else {
		goto L673
	}
L672:
	;
	v3381 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3377)), 68, 8))) = v3381
	v3384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3377)), 64, 4))) = v3384
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3377)), 56, 8))) = int64(7235411361152596301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3377)), 52, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3377)), 44, 8))) = int64(85899345921)
	goto L674
L673:
	;
	goto L674
L674:
	;
	if v3264 == int32(27471048) {
		goto L670
	} else {
		goto L675
	}
L675:
	;
	v3394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 10184, 4)))
	if v3394 != 0 {
		goto L670
	} else {
		goto L676
	}
L676:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 10184, 4))) = int32(0)
	goto L670
L677:
	;
	v3415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3235)), 1580, 4)))
	v3416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3415)), 100, 4)))
	if v3416 != int32(5) {
		goto L681
	} else {
		goto L682
	}
L678:
	;
	v3400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3242)), 1432, 1))))
	v3401 = int32(3)
	if v3400&v3401 != v3401 {
		goto L677
	} else {
		goto L679
	}
L679:
	;
	v3405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3235)), 1580, 4)))
	v3406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3405)), 100, 4)))
	if v3406 != int32(5) {
		goto L677
	} else {
		goto L680
	}
L680:
	;
	v3409 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3405)), 100, 4))) = v3409
	v3411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3235)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3411)), 108, 4))) = v3409
	goto L677
L681:
	;
	if v3254 != int32(32) {
		goto L684
	} else {
		goto L685
	}
L682:
	;
	goto L683
L683:
	;
	v3452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3242)), 1488, 4)))
	v3453 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3242)), 1488, 4))) = v3452 + v3453
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3235)), 1620, 1))) = uint8(v3453)
	v3458 = int32(0)
	if v3256 == v3458 {
		v3491 = v3458
		v3504 = v3253
		goto L10
	} else {
		goto L693
	}
L684:
	;
	v3447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3242)), 1492, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3242)), 1492, 4))) = v3447 + int32(1)
	goto L683
L685:
	;
	v3422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755904, 0, 4)))
	v3424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755912, 0, 4)))
	v3425 = m.T0[v3424].(func(*base.Module, int32, int32) int32)(m, v3236, v3422)
	mBase = m.M
	v3426 = m.ExcPending
	if v3426 != 0 {
		goto L1
	} else {
		goto L686
	}
L686:
	;
	v3427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3425)), 0, 1))))
	if v3427 == int32(0) {
		goto L684
	} else {
		goto L687
	}
L687:
	;
	v3430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 1906, 1))))
	if v3430&int32(8) == int32(0) {
		goto L684
	} else {
		goto L688
	}
L688:
	;
	v3435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3236)), 10452, 1))))
	if v3435 != int32(1) {
		goto L684
	} else {
		goto L689
	}
L689:
	;
	v3438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3235)), 1580, 4)))
	v3439 = F__Z14row_lock_tableP14row_prebuilt_t(m, v3438)
	mBase = m.M
	v3440 = m.ExcPending
	if v3440 != 0 {
		goto L1
	} else {
		goto L690
	}
L690:
	;
	if v3439 == int32(0) {
		goto L684
	} else {
		goto L691
	}
L691:
	;
	v3444 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v3439, int32(0), v3236)
	mBase = m.M
	v3445 = m.ExcPending
	if v3445 != 0 {
		goto L1
	} else {
		goto L692
	}
L692:
	;
	v3491 = v3444
	v3504 = v3253
	goto L10
L693:
	;
	v3461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3235)), 1580, 4)))
	v3462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3461)), 100, 4)))
	if v3462 == int32(5) {
		goto L694
	} else {
		goto L695
	}
L694:
	;
	v3465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3461)), 108, 4)))
	if v3465 == int32(5) {
		v3491 = v3458
		v3504 = v3253
		goto L10
	} else {
		goto L697
	}
L695:
	;
	goto L696
L696:
	;
	v3468 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3242)), 1594, 1))) = uint8(v3468)
	v3491 = v3458
	v3504 = v3253
	goto L10
L697:
	;
	goto L696
L698:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L699:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L700:
	;
	v3491 = int32(165)
	v3504 = v27
	goto L10
}
func F__ZN11ha_innobase16records_in_rangeEjPK12st_key_rangeS2_P13st_page_range(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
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
	var v79 int64
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v123 int64
	_ = v123
	var v127 int32
	_ = v127
	var v131 int64
	_ = v131
	var v135 int64
	_ = v135
	var v137 int64
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int64
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v169 int64
	_ = v169
	var v173 int32
	_ = v173
	var v183 int32
	_ = v183
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v302 int64
	_ = v302
	var v303 int32
	_ = v303
	var v312 int32
	_ = v312
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v384 int32
	_ = v384
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v413 int64
	_ = v413
	var v414 int32
	_ = v414
	var v423 int32
	_ = v423
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v480 int32
	_ = v480
	var v495 int32
	_ = v495
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int64
	_ = v533
	var v534 int32
	_ = v534
	var v537 int64
	_ = v537
	var v539 int64
	_ = v539
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v549 int64
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int64
	_ = v552
	var v558 int64
	_ = v558
	var v560 int64
	_ = v560
	var v562 int64
	_ = v562
	var v565 int64
	_ = v565
	var v568 int64
	_ = v568
	var v573 int64
	_ = v573
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v608 int64
	_ = v608
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	v17 = m.G0
	v19 = v17 - int32(48)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1428, 4))) = int32(8652263)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = l1
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 112, 4)))
	v30 = v27 + l1*int32(120)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	if l1 == int32(64) {
		goto L7
	} else {
		goto L8
	}
L1:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 1428, 4))) = int32(8953159)
	m.G0 = v19 + int32(48)
	return v608
L2:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
	v195 = v191*int32(40) + int32(32)
	if v195 != 0 {
		goto L71
	} else {
		goto L72
	}
L3:
	;
	v608 = int64(-1)
	goto L1
L4:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 28, 4)))
	if v76 == int32(0) {
		goto L3
	} else {
		goto L24
	}
L5:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = l1
	F__Z15sql_print_errorPKcz(m, int32(8511056), v19)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L22
	} else {
		goto L23
	}
L6:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 56, 4)))
	v63 = v61
	goto L5
L7:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4)))
	if v59 != 0 {
		v73 = v32
		v74 = v31
		v75 = v59
		goto L4
	} else {
		goto L21
	}
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 644, 4)))
	if v36 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 56, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4)))
	if v40 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v54 == int32(0) {
		goto L6
	} else {
		goto L20
	}
L11:
	;
	v41 = v40
	goto L14
L12:
	;
	goto L13
L13:
	;
	v54 = int32(0)
	goto L10
L14:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 37, 1))))
	if v43&int32(16) != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 60, 4)))
	if v48 != 0 {
		v41 = v48
		goto L14
	} else {
		goto L19
	}
L17:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	v47 = F_strcmp(m, v46, v39)
	mBase = m.M
	if v47 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v54 = v41
	goto L10
L19:
	;
	goto L15
L20:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v73 = v58
	v74 = v57
	v75 = v54
	goto L4
L21:
	;
	v63 = int32(8761110)
	goto L5
L22:
	;
	return int64(0)
L23:
	;
	goto L3
L24:
	;
	v79 = int64(180)
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 37, 1))))
	if v80&int32(8) != 0 {
		v608 = v79
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 25, 1))))
	if v83&int32(4) != 0 {
		v608 = v79
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 4)))
	if v86 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 49, 1))))
	if v87&int32(8) != 0 {
		v608 = v79
		goto L1
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4)))
	v91 = int32(0)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 24, 4)))
	v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(36))), 0, 2))))
	if v101&int32(3072) != 0 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L29
L31:
	;
	if v183 != 0 {
		goto L2
	} else {
		goto L69
	}
L32:
	;
	v183 = v173
	goto L31
L33:
	;
	v104 = v95 & int32(64)
	goto L35
L34:
	;
	v104 = int32(1)
	goto L35
L35:
	;
	if v104 == int32(0) {
		v173 = v91
		goto L32
	} else {
		goto L36
	}
L36:
	;
	if v95&int32(1024) != 0 {
		v173 = v91
		goto L32
	} else {
		goto L37
	}
L37:
	;
	if v101&int32(2048) != 0 {
		v173 = v91
		goto L32
	} else {
		goto L38
	}
L38:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 4)))
	if v111 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 49, 1))))
	if v112&int32(8) != 0 {
		v173 = v91
		goto L32
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v115 = int32(1)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 36, 4)))
	if v116&int32(16384) != 0 {
		v173 = v115
		goto L32
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	v119 = int32(12288)
	if v116&v119 == v119 {
		v173 = v115
		goto L32
	} else {
		goto L44
	}
L44:
	;
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 112, 8)))
	if v123 == int64(0) {
		v173 = v115
		goto L32
	} else {
		goto L45
	}
L45:
	;
	v127 = base.AtomicLoad32_8u(m, v90, int32(1384))
	if v127 != int32(1) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v183 = int32(1)
	goto L31
L47:
	;
	goto L48
L48:
	;
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1416, 8)))
	if v131 == v123 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v183 = int32(1)
	goto L31
L50:
	;
	goto L51
L51:
	;
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1344, 8)))
	if base.Ui64(v135) <= base.Ui64(v123) {
		v173 = int32(0)
		goto L32
	} else {
		goto L52
	}
L52:
	;
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1352, 8)))
	if base.Ui64(v123) < base.Ui64(v137) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v183 = int32(1)
	goto L31
L54:
	;
	goto L55
L55:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1360, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1364, 4)))
	if v141 == v142 {
		v173 = int32(1)
		goto L32
	} else {
		goto L56
	}
L56:
	;
	v148 = v141
	v149 = (v142 - v141) >> (uint(int32(3)) % 32)
	goto L57
L57:
	;
	v154 = int32(base.Ui32(v149) >> (uint(int32(1)) % 32))
	v157 = v148 + v154<<(uint(int32(3))%32)
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 8)))
	v161 = base.B2i32(base.Ui64(v160) < base.Ui64(v123))
	if base.Ui64(v160) < base.Ui64(v123) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if v142 == v162 {
		goto L66
	} else {
		goto L67
	}
L59:
	;
	v162 = v157 + int32(8)
	goto L61
L60:
	;
	v162 = v148
	goto L61
L61:
	;
	if base.Ui64(v160) < base.Ui64(v123) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v166 = v149 + (v154 ^ int32(-1))
	goto L64
L63:
	;
	v166 = v154
	goto L64
L64:
	;
	if v166 != 0 {
		v148 = v162
		v149 = v166
		goto L57
	} else {
		goto L65
	}
L65:
	;
	goto L58
L66:
	;
	v183 = int32(1)
	goto L31
L67:
	;
	goto L68
L68:
	;
	v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 8)))
	v173 = base.B2i32(base.Ui64(v123) < base.Ui64(v169))
	goto L32
L69:
	;
	v608 = int64(159)
	goto L1
L70:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+int32(36))), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
	v218 = int32(20)
	v219 = v217 * v218
	v223 = (v219 + v218) & int32(-8)
	v224 = v216 + v223
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+int32(24))), 0, 4)))
	if base.Ui32(v227) < base.Ui32(v224) {
		goto L78
	} else {
		goto L79
	}
L71:
	;
	v197 = v195
	goto L73
L72:
	;
	v197 = int32(64)
	goto L73
L73:
	;
	v199 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, int32(0), v197, int32(0))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L22
	} else {
		goto L74
	}
L74:
	;
	if v199 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v213 = v204
	goto L70
L76:
	;
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4))) = v199
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 4, 4))) = v199
	v213 = v199
	goto L70
L78:
	;
	v231 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v199, v219+int32(16))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L22
	} else {
		goto L81
	}
L79:
	;
	v237 = v213
	v238 = v216
	v239 = v224
	goto L80
L80:
	;
	v240 = int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+v240)), 0, 4))) = v239
	v243 = v237 + v238
	v244 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 6, 2))) = uint16(v244)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 2, 2))) = uint16(v217)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4))) = v244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 8, 4))) = v243 + int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 2))) = uint16(v217)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(24))), 0, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v240)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
	v263 = int32(20)
	v264 = v262 * v263
	v268 = (v264 + v263) & int32(-8)
	v269 = v261 + v268
	if base.Ui32(v258) < base.Ui32(v269) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(36))), 0, 4)))
	v237 = v231
	v238 = v235
	v239 = v235 + v223
	goto L80
L82:
	;
	v273 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v199, v264+int32(16))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L22
	} else {
		goto L85
	}
L83:
	;
	v279 = v255
	v280 = v261
	v281 = v269
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(36))), 0, 4))) = v281
	v285 = v279 + v280
	v286 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 6, 2))) = uint16(v286)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 2, 2))) = uint16(v262)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))) = uint8(v286)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 12, 4))) = v286
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 4))) = v285 + int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 4, 2))) = uint16(v262)
	if l2 == v286 {
		goto L88
	} else {
		goto L89
	}
L85:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273+int32(36))), 0, 4)))
	v279 = v273
	v280 = v277
	v281 = v277 + v268
	goto L84
L86:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4)))
	if v575 == int32(0) {
		v608 = v573
		goto L1
	} else {
		goto L139
	}
L87:
	;
	if l3 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 2, 4))) = int32(0)
	v407 = int32(2)
	goto L87
L89:
	;
	goto L90
L90:
	;
	v302 = int64(-1)
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(int32(12)) < base.Ui32(v303) {
		v573 = v302
		goto L86
	} else {
		goto L91
	}
L91:
	;
	if int32(base.Ui32(int32(8159))>>(uint(v303)%32))&int32(1) == int32(0) {
		v573 = v302
		goto L86
	} else {
		goto L92
	}
L92:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
	if v312 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 240, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 248, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	F__Z37row_sel_convert_mysql_key_to_innobaseP8dtuple_tPhmP12dict_index_tPKhm(m, v243, v397, v398, v75, v399, v400)
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L22
	} else {
		goto L103
	}
L94:
	;
	v324 = v312
	v328 = int32(0)
	v329 = int32(16)
	goto L97
L95:
	;
	goto L96
L96:
	;
	goto L93
L97:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 8, 4)))
	v334 = v333 + v329
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 40, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+v328)), 0, 4)))
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 1))))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	v342 = v338 | v339&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = v342
	v345 = v334 - int32(4)
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4))) = v346
	v350 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 5, 2))))
	v353 = v342&int32(-16776961) | v350<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = v353
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4)))
	v360 = v353&int32(-117440513) | v357&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = v360
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = v360&int32(-939524097) | v364&int32(939524096)
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 25, 1))))
	if v369&int32(16) == int32(0) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L96
L99:
	;
	v384 = v324 - int32(1)
	if v384 != 0 {
		v324 = v384
		v328 = v328 + int32(12)
		v329 = v329 + int32(20)
		goto L97
	} else {
		goto L102
	}
L100:
	;
	if v338 != int32(14) {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4))) = v346 | int32(2048)
	goto L99
L102:
	;
	goto L98
L103:
	;
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 16882032, 1))))
	v407 = v403
	goto L87
L104:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 12, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v521 != 0 {
		goto L121
	} else {
		goto L122
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 2, 4))) = int32(0)
	v518 = int32(2)
	goto L104
L106:
	;
	goto L107
L107:
	;
	v413 = int64(-1)
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if base.Ui32(int32(12)) < base.Ui32(v414) {
		v573 = v413
		goto L86
	} else {
		goto L108
	}
L108:
	;
	if int32(base.Ui32(int32(8159))>>(uint(v414)%32))&int32(1) == int32(0) {
		v573 = v413
		goto L86
	} else {
		goto L109
	}
L109:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
	if v423 != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 244, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 248, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	F__Z37row_sel_convert_mysql_key_to_innobaseP8dtuple_tPhmP12dict_index_tPKhm(m, v285, v508, v509, v75, v510, v511)
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L22
	} else {
		goto L120
	}
L111:
	;
	v435 = v423
	v439 = int32(0)
	v440 = int32(16)
	goto L114
L112:
	;
	goto L113
L113:
	;
	goto L110
L114:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 4)))
	v445 = v444 + v440
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 40, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446+v439)), 0, 4)))
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 4, 1))))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	v453 = v449 | v450&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4))) = v453
	v456 = v445 - int32(4)
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4))) = v457
	v461 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 5, 2))))
	v464 = v453&int32(-16776961) | v461<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4))) = v464
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 4, 4)))
	v471 = v464&int32(-117440513) | v468&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4))) = v471
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4))) = v471&int32(-939524097) | v475&int32(939524096)
	v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 25, 1))))
	if v480&int32(16) == int32(0) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	goto L113
L116:
	;
	v495 = v435 - int32(1)
	if v495 != 0 {
		v435 = v495
		v439 = v439 + int32(12)
		v440 = v440 + int32(20)
		goto L114
	} else {
		goto L119
	}
L117:
	;
	if v449 != int32(14) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4))) = v457 | int32(2048)
	goto L116
L119:
	;
	goto L115
L120:
	;
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 16882032, 1))))
	v518 = v514
	goto L104
L121:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 72, 4)))
	if v523 != 0 {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	v526 = int32(0)
	goto L123
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 1468, 4))) = v526
	goto L128
L124:
	;
	v524 = v521
	goto L126
L125:
	;
	v524 = int32(0)
	goto L126
L126:
	;
	v526 = v524
	goto L123
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 1468, 4))) = int32(0)
	v565 = int64(1)
	if base.Ui64(v562) <= base.Ui64(v565) {
		goto L136
	} else {
		goto L137
	}
L128:
	;
	v528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 25, 1))))
	if v528&int32(16) != 0 {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	v558 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v558
	v560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8))) = v560
	v562 = v549
	goto L127
L130:
	;
	v551 = int32(m.ExcTag)
	v552 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 1468, 4))) = int32(0)
	{
		m.ExcTag = uint32(v551)
		m.ExcVals[0] = uint64(v552)
		m.ExcPending = 1
	}
	goto L22
L131:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 12, 4)))
	v533 = F__Z28rtr_estimate_n_rows_in_rangeP5trx_tP12dict_index_tPK8dtuple_t15page_cur_mode_t(m, v532, v75, v243, v407)
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L130
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v407
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = v243
	v537 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 8))) = v537
	v539 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8))) = v539
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v518
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v285
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 12, 4)))
	v549 = F__Z28btr_estimate_n_rows_in_rangeP5trx_tP12dict_index_tP9btr_pos_tS4_(m, v544, v75, v19+int32(32), v19+int32(16))
	mBase = m.M
	v550 = m.ExcPending
	if v550 != 0 {
		goto L130
	} else {
		goto L135
	}
L134:
	;
	v562 = v533
	goto L127
L135:
	;
	goto L129
L136:
	;
	v568 = v565
	goto L138
L137:
	;
	v568 = v562
	goto L138
L138:
	;
	v573 = v568
	goto L86
L139:
	;
	v579 = v575
	goto L140
L140:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v199, v579)
	mBase = m.M
	v596 = m.ExcPending
	if v596 != 0 {
		goto L22
	} else {
		goto L142
	}
L141:
	;
	v608 = v573
	goto L1
L142:
	;
	if v594 != 0 {
		v579 = v594
		goto L140
	} else {
		goto L143
	}
L143:
	;
	goto L141
}
func F__ZN11ha_innobase6createEPKcP5TABLEP14HA_CREATE_INFObP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int64
	_ = v55
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v73 int64
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int64
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int64
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int64
	_ = v273
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v289 int64
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v305 int64
	_ = v305
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v362 int64
	_ = v362
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v395 int32
	_ = v395
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	v5 = l4
	v13 = m.G0
	v15 = v13 - int32(1104)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v17 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v21
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1088, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4))) = l3
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755780, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4)))
	goto L7
L2:
	;
	goto L1
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	if v18 != 0 {
		v21 = v18
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v20 = F__current_thd(m)
	mBase = m.M
	v21 = v20
	goto L2
L6:
	;
	goto L5
L7:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(3528))), 1, 1))))
	v37 = v35 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1100, 1))) = uint8(v37)
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 1))) = uint8(v39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 576, 1))) = uint8(v39)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 588, 4)))
	if base.Ui32(int32(1017)) < base.Ui32(v45) {
		v395 = int32(185)
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v406 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589032), int32(0), 4)))))
	if v406 != 0 {
		goto L122
	} else {
		goto L123
	}
L9:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 644, 4)))
	if v48 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v118 = F__ZL16check_trx_existsP3THD(m, v21)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L14
	} else {
		goto L22
	}
L11:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4)))
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16880336, 0, 8)))
	v64 = v51 + int32(56)
	v67 = v48
	goto L12
L12:
	;
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v73), base.I32_wrap_i64(int64(base.Ui64(v73)>>(uint(int64(32))%64))), base.I32_wrap_i64(v55), base.I32_wrap_i64(int64(base.Ui64(v55)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(8720635)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v21, int32(1), int32(1280), int32(8829371), v15+int32(16))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L14
	} else {
		goto L20
	}
L14:
	;
	return int32(0)
L15:
	;
	if v82 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v89 = v67 - int32(1)
	if v89 != 0 {
		v64 = v64 + int32(120)
		v67 = v89
		goto L12
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	goto L13
L19:
	;
	goto L10
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(8720635)
	F_my_error(m, int32(1280), int32(0), v15)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L14
	} else {
		goto L21
	}
L21:
	;
	v395 = int32(124)
	goto L8
L22:
	;
	v124 = F__ZN19create_table_info_t20prepare_create_tableEPKcb(m, v15+int32(40), l1, base.B2i32(l5 == int32(0)))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L14
	} else {
		goto L23
	}
L23:
	;
	if v124 != 0 {
		v395 = v124
		goto L8
	} else {
		goto L24
	}
L24:
	;
	if l5 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L25:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 684, 4)))
	if base.Ui32(int32(64)) <= base.Ui32(v380) {
		goto L118
	} else {
		goto L119
	}
L26:
	;
	if l5 != 0 {
		v375 = v309
		goto L25
	} else {
		goto L89
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 8))) = int64(0)
	goto L70
L28:
	;
	v254 = F__Z22trx_rollback_for_mysqlP5trx_t(m, v251)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L14
	} else {
		goto L69
	}
L29:
	;
	if v244 == int32(0) {
		goto L27
	} else {
		goto L68
	}
L30:
	;
	if v206 != 0 {
		goto L62
	} else {
		goto L63
	}
L31:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v129 = F__Z10trx_createv(m)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L14
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 170, 1))))
	v219 = F__ZN19create_table_info_t12create_tableEbb(m, v15+int32(40), int32(0), (v214^int32(-1))&int32(1))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L14
	} else {
		goto L56
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1464, 4))) = v128
	v132 = int32(0)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755724, 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755744, 0, 4)))
	v137 = m.T0[v136].(func(*base.Module, int32, int32) int32)(m, v128, v134)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L14
	} else {
		goto L35
	}
L35:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1432, 1))))
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1904, 8)))
	if v144&int64(67108864) == int64(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v149 = int32(8)
	goto L38
L37:
	;
	v149 = int32(0)
	goto L38
L38:
	;
	v150 = v139&int32(-9) | v149
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1432, 1))) = uint8(v150)
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1904, 8)))
	if v156&int64(134217728) == int64(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v161 = int32(16)
	goto L41
L40:
	;
	v161 = int32(0)
	goto L41
L41:
	;
	v162 = v150&int32(239) | v161
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1432, 1))) = uint8(v162)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756564, 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756572, 0, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32, int32) int32)(m, v128, v165)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L14
	} else {
		goto L42
	}
L42:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	v171 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1594, 1))) = uint8(v171)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1464, 4))) = v173
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1432, 1))))
	v182 = v175&int32(251) | v170<<(uint(int32(2))%32)&int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1432, 1))) = uint8(v182)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v129
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1096, 1))))
	if v185&v171 != 0 {
		v198 = v132
		goto L43
	} else {
		goto L44
	}
L43:
	;
	goto L49
L44:
	;
	F__Z21trx_start_for_ddl_lowP5trx_t(m, v129)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L14
	} else {
		goto L45
	}
L45:
	;
	v190 = F__Z15lock_sys_tablesP5trx_t(m, v129)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L14
	} else {
		goto L46
	}
L46:
	;
	if v190 == int32(0) {
		v198 = v132
		goto L43
	} else {
		goto L47
	}
L47:
	;
	v194 = int32(0)
	v196 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v190, v194, v194)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L14
	} else {
		goto L48
	}
L48:
	;
	v198 = v196
	goto L43
L49:
	;
	v202 = int32(0)
	v206 = base.AtomicRmwCmpxchg32(m, int32(18741824), v202, v202, int32(2147483647))
	goto L53
L52:
	;
	goto L30
L53:
	;
	goto L55
L55:
	;
	goto L52
L56:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1096, 1))))
	if v221&int32(1) != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v244 = v219
	v245 = l5
	goto L29
L58:
	;
	goto L59
L59:
	;
	if v219 != 0 {
		v375 = v219
		goto L25
	} else {
		goto L60
	}
L60:
	;
	v224 = int32(0)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	if v225 == v224 {
		v375 = v224
		goto L25
	} else {
		goto L61
	}
L61:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4))) = v228
	v375 = v224
	goto L25
L62:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L14
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v232 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1439, 1))) = uint8(v232)
	if v198 != 0 {
		v250 = v198
		v251 = v129
		goto L28
	} else {
		goto L66
	}
L65:
	;
	goto L64
L66:
	;
	v236 = int32(1)
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 170, 1))))
	v242 = F__ZN19create_table_info_t12create_tableEbb(m, v15+int32(40), v236, (v237^int32(-1))&v236)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L14
	} else {
		goto L67
	}
L67:
	;
	v244 = v242
	v245 = v129
	goto L29
L68:
	;
	v250 = v244
	v251 = v245
	goto L28
L69:
	;
	v309 = v250
	v310 = v251
	v313 = int32(0)
	goto L26
L70:
	;
	F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE(m, v245, v15+int32(28))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	if v292 != 0 {
		goto L82
	} else {
		goto L83
	}
L72:
	;
	v272 = int32(m.ExcTag)
	v273 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	if v276 != 0 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4)))
	v268 = base.AtomicRmwAdd32(m, v265, int32(352), int32(1))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4)))
	F__ZN19create_table_info_t24create_table_update_dictEP12dict_table_tP5trx_tRK14HA_CREATE_INFORK5TABLE(m, v269, v245, l3, l2)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	goto L71
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v276
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	if v276 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	goto L77
L77:
	;
	{
		m.ExcTag = uint32(v272)
		m.ExcVals[0] = uint64(v273)
		m.ExcPending = 1
	}
	goto L14
L78:
	;
	goto L77
L79:
	;
	F_dlfree(m, v276)
	mBase = m.M
	goto L78
L80:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v282 == int32(0) {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v286 = F_malloc_usable_size(m, v276)
	mBase = m.M
	v289 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v286))
	goto L79
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v292
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	if v292 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	goto L84
L84:
	;
	v309 = int32(0)
	v310 = v245
	v313 = int32(1)
	goto L26
L85:
	;
	goto L84
L86:
	;
	F_dlfree(m, v292)
	mBase = m.M
	goto L85
L87:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v298 == int32(0) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v302 = F_malloc_usable_size(m, v292)
	mBase = m.M
	v305 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v302))
	goto L86
L89:
	;
	v314 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 1439, 1))) = uint8(v314)
	goto L90
L90:
	;
	v316 = int32(18741824)
	goto L94
L91:
	;
	if v313 != 0 {
		goto L106
	} else {
		goto L107
	}
L93:
	;
	goto L91
L94:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v328 = int32(1)
	v332 = v327 & int32(2147483647)
	if v332 != v328 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	if v339 != 0 {
		goto L103
	} else {
		goto L104
	}
L96:
	;
	v335 = v327 - v328
	goto L98
L97:
	;
	v335 = int32(0)
	goto L98
L98:
	;
	if v332 != int32(2147483647) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v339 = v335
	goto L101
L100:
	;
	v339 = int32(0)
	goto L101
L101:
	;
	v341 = base.AtomicRmwCmpxchg32(m, v316, int32(0), v327, v339)
	if v341 != v327 {
		goto L94
	} else {
		goto L102
	}
L102:
	;
	goto L95
L103:
	;
	goto L93
L104:
	;
	v343 = int32(0)
	if base.B2i32(v326 == v343)&base.B2i32(v343 <= v327) != 0 {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	F___wasilibc_futex_wake_wasix(m, v316, v332)
	mBase = m.M
	goto L103
L106:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1100, 1))))
	if v352 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	goto L108
L108:
	;
	F__ZN5trx_t4freeEv(m, v310)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L14
	} else {
		goto L117
	}
L109:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4)))
	F__Z31dict_stats_empty_table_and_saveP12dict_table_t(m, v355)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L14
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4)))
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 37, 1))))
	if v359&int32(64) != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	goto L111
L113:
	;
	v368 = v358
	goto L115
L114:
	;
	v362 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 1456, 8)))
	F__Z15log_write_up_toybPK19completion_callback(m, v362, int32(1), int32(0))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L14
	} else {
		goto L116
	}
L115:
	;
	v371 = base.AtomicRmwSub32(m, v368, int32(352), int32(1))
	goto L108
L116:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4)))
	v368 = v367
	goto L115
L117:
	;
	v375 = v309
	goto L25
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(6)
	v395 = v375
	goto L8
L119:
	;
	goto L120
L120:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+v380*int32(120))), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v389
	v395 = v375
	goto L8
L121:
	;
	m.G0 = v15 + int32(1104)
	return v395
L122:
	;
	v408 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	v410 = int32(0)
	v411 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589032), int32(0), 4)))))
	if v411 == v410 {
		goto L125
	} else {
		goto L126
	}
L123:
	;
	goto L124
L124:
	;
	goto L121
L125:
	;
	v419 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	goto L124
L126:
	;
	goto L128
L128:
	;
	goto L129
L129:
	;
	v417 = F_pthread_cond_signal(m, int32(27589076))
	mBase = m.M
	goto L125
}
func F__ZN11ha_innobase8info_lowEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v64 int64
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v114 int64
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v146 int64
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v238 int32
	_ = v238
	var v245 int32
	_ = v245
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v265 int64
	_ = v265
	var v266 int64
	_ = v266
	var v267 int64
	_ = v267
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v315 int64
	_ = v315
	var v316 int32
	_ = v316
	var v320 int64
	_ = v320
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v352 int64
	_ = v352
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v427 int32
	_ = v427
	var v436 int64
	_ = v436
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v509 int64
	_ = v509
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v549 int64
	_ = v549
	var v554 int64
	_ = v554
	var v560 int64
	_ = v560
	var v562 int32
	_ = v562
	var v569 int64
	_ = v569
	var v570 int64
	_ = v570
	var v572 int32
	_ = v572
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v614 int32
	_ = v614
	var v622 int32
	_ = v622
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v643 int32
	_ = v643
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v675 int32
	_ = v675
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v727 int64
	_ = v727
	var v730 int32
	_ = v730
	var v737 int32
	_ = v737
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v770 int32
	_ = v770
	var v773 int32
	_ = v773
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v874 int64
	_ = v874
	var v877 int32
	_ = v877
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v885 int64
	_ = v885
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v900 int32
	_ = v900
	var v906 int32
	_ = v906
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v939 int32
	_ = v939
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v946 int32
	_ = v946
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v963 int64
	_ = v963
	var v970 int32
	_ = v970
	var v974 int64
	_ = v974
	var v978 int32
	_ = v978
	var v981 int32
	_ = v981
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v995 int64
	_ = v995
	var v998 int32
	_ = v998
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1016 int32
	_ = v1016
	var v1020 int64
	_ = v1020
	var v1022 int64
	_ = v1022
	var v1023 int64
	_ = v1023
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1033 int32
	_ = v1033
	var v1035 int64
	_ = v1035
	var v1037 int64
	_ = v1037
	var v1038 int64
	_ = v1038
	var v1045 int32
	_ = v1045
	var v1058 int64
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1080 int32
	_ = v1080
	var v1084 int64
	_ = v1084
	var v1086 int64
	_ = v1086
	var v1093 int64
	_ = v1093
	var v1109 int64
	_ = v1109
	var v1112 int64
	_ = v1112
	var v1140 float32
	_ = v1140
	var v1143 float32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1147 int32
	_ = v1147
	var v1169 int32
	_ = v1169
	var v1171 int32
	_ = v1171
	var v1175 int32
	_ = v1175
	var v1193 int32
	_ = v1193
	var v1196 int32
	_ = v1196
	var v1242 int32
	_ = v1242
	var v1243 int64
	_ = v1243
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1261 int32
	_ = v1261
	var v1264 int32
	_ = v1264
	var v1268 int32
	_ = v1268
	var v1270 int32
	_ = v1270
	var v1272 int32
	_ = v1272
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1303 int32
	_ = v1303
	var v1305 int32
	_ = v1305
	var v1310 int32
	_ = v1310
	var v1311 int32
	_ = v1311
	var v1314 int32
	_ = v1314
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1322 int32
	_ = v1322
	var v1323 int32
	_ = v1323
	var v1324 int32
	_ = v1324
	var v1329 int32
	_ = v1329
	var v1331 int32
	_ = v1331
	var v1348 int32
	_ = v1348
	var v1350 int32
	_ = v1350
	var v1351 int32
	_ = v1351
	var v1352 int32
	_ = v1352
	var v1354 int32
	_ = v1354
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1365 int32
	_ = v1365
	var v1370 int32
	_ = v1370
	var v1371 int32
	_ = v1371
	var v1372 int32
	_ = v1372
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1399 int32
	_ = v1399
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1424 int32
	_ = v1424
	var v1425 int32
	_ = v1425
	var v1457 int32
	_ = v1457
	var v1462 int32
	_ = v1462
	var v1480 int32
	_ = v1480
	var v1481 int32
	_ = v1481
	var v1482 int32
	_ = v1482
	var v1485 int32
	_ = v1485
	var v1489 int32
	_ = v1489
	var v1490 int32
	_ = v1490
	var v1493 int32
	_ = v1493
	var v1538 int32
	_ = v1538
	var v1539 int32
	_ = v1539
	var v1542 int32
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1546 int32
	_ = v1546
	var v1547 int32
	_ = v1547
	var v1549 int32
	_ = v1549
	var v1556 int32
	_ = v1556
	var v1562 int32
	_ = v1562
	var v1564 int32
	_ = v1564
	var v1567 int32
	_ = v1567
	var v1568 int32
	_ = v1568
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1574 int32
	_ = v1574
	var v1575 int32
	_ = v1575
	var v1581 int32
	_ = v1581
	var v1593 int32
	_ = v1593
	var v1600 int32
	_ = v1600
	var v1612 int32
	_ = v1612
	var v1617 int32
	_ = v1617
	var v1623 int32
	_ = v1623
	var v1625 int32
	_ = v1625
	var v1630 int32
	_ = v1630
	var v1634 int32
	_ = v1634
	var v1638 int32
	_ = v1638
	var v1644 int32
	_ = v1644
	var v1647 int32
	_ = v1647
	var v1656 int32
	_ = v1656
	var v1657 int32
	_ = v1657
	var v1660 int32
	_ = v1660
	var v1663 int32
	_ = v1663
	var v1666 int32
	_ = v1666
	var v1672 int32
	_ = v1672
	var v1684 int32
	_ = v1684
	var v1690 int32
	_ = v1690
	var v1697 int32
	_ = v1697
	var v1705 int32
	_ = v1705
	var v1710 int32
	_ = v1710
	var v1712 int32
	_ = v1712
	var v1715 int64
	_ = v1715
	var v1721 int32
	_ = v1721
	var v1722 int32
	_ = v1722
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1731 int32
	_ = v1731
	var v1732 int32
	_ = v1732
	var v1737 int32
	_ = v1737
	var v1738 int32
	_ = v1738
	var v1740 int32
	_ = v1740
	var v1741 int64
	_ = v1741
	var v1745 int32
	_ = v1745
	var v1748 int32
	_ = v1748
	var v1751 int32
	_ = v1751
	var v1759 int32
	_ = v1759
	var v1766 int32
	_ = v1766
	var v1768 int32
	_ = v1768
	var v1780 int32
	_ = v1780
	var v1781 int32
	_ = v1781
	var v1792 int32
	_ = v1792
	var v1797 int32
	_ = v1797
	var v1823 int32
	_ = v1823
	v22 = m.G0
	v24 = v22 - int32(4656)
	m.G0 = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v26 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v31 = F__ZL16check_trx_existsP3THD(m, v30)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	goto L1
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	if v27 != 0 {
		v30 = v27
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v29 = F__current_thd(m)
	mBase = m.M
	v30 = v29
	goto L2
L6:
	;
	goto L5
L7:
	;
	return int32(0)
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	if v31 != v36 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m, v35, v31)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	v41 = v35
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4))) = v30
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1428, 4))) = int32(8797718)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 38, 1))))
	if v48&int32(128) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v41 = v40
	goto L11
L13:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8706166), int32(14968))
	mBase = m.M
	v1823 = m.ExcPending
	if v1823 != 0 {
		goto L7
	} else {
		goto L493
	}
L14:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8749596), int32(8706166), int32(15481))
	mBase = m.M
	v1797 = m.ExcPending
	if v1797 != 0 {
		goto L7
	} else {
		goto L492
	}
L15:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8418882), int32(8706166), int32(15480))
	mBase = m.M
	v1792 = m.ExcPending
	if v1792 != 0 {
		goto L7
	} else {
		goto L491
	}
L16:
	;
	v1780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1759)), 1580, 4)))
	v1781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1780)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1781)), 1428, 4))) = int32(8953159)
	m.G0 = v1766 + int32(4656)
	return v1768
L17:
	;
	if l1&int32(16) != 0 {
		goto L81
	} else {
		goto L82
	}
L18:
	;
	if l1&int32(4) == int32(0) {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
	if base.Ui32(v54) < base.Ui32(int32(5)) {
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	F__Z22dict_stats_empty_tableP12dict_table_t(m, v47)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L7
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	goto L17
L24:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1428, 4))) = int32(8797718)
	goto L17
L25:
	;
	v223 = F__ZN11ha_innobase15statistics_initEP12dict_table_tb(m, l0, v47, int32(1))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L7
	} else {
		goto L80
	}
L26:
	;
	v217 = F__ZN11ha_innobase15statistics_initEP12dict_table_tb(m, l0, v47, int32(0))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L7
	} else {
		goto L79
	}
L27:
	;
	v64 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(376), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = v64
	if l2 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746665, 0, 1))))
	if v69 == int32(0) {
		goto L26
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1428, 4))) = int32(8501843)
	v77 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(216), 4)))))
	if v77&int32(2) != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L30
L32:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 12, 4)))
	v214 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v213, v47)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L7
	} else {
		goto L77
	}
L33:
	;
	v90 = int32(1)
	goto L35
L34:
	;
	v83 = int32(0)
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744924, 0, 1))))
	v90 = base.B2i32(v77&int32(4) == v83) & base.B2i32(v86 != v83)
	goto L35
L35:
	;
	if v90 == int32(0) {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v94 != 0 {
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v95 = F__Z35dict_stats_persistent_storage_checkb(m)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L7
	} else {
		goto L38
	}
L38:
	;
	if v95 != 0 {
		goto L32
	} else {
		goto L39
	}
L39:
	;
	if l2 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8)))
	v103 = F___pthread_mutex_lock(m, int32(27569548))
	mBase = m.M
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569536, 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569540, 0, 4)))
	if v105 == v107 {
		v121 = v105
		goto L44
	} else {
		goto L45
	}
L41:
	;
	goto L42
L42:
	;
	v182 = int32(168)
	v184 = F__ZN11ha_innobase15statistics_initEP12dict_table_tb(m, l0, v47, int32(0))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L7
	} else {
		goto L70
	}
L43:
	;
	goto L25
L44:
	;
	if v121 == v107 {
		goto L50
	} else {
		goto L51
	}
L45:
	;
	v111 = v105
	goto L46
L46:
	;
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8)))
	if v114 == v97 {
		v121 = v111
		goto L44
	} else {
		goto L48
	}
L47:
	;
	v121 = v117
	goto L44
L48:
	;
	v117 = v111 + int32(16)
	if v117 != v107 {
		v111 = v117
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L47
L50:
	;
	v181 = F___pthread_mutex_unlock(m, int32(27569548))
	mBase = m.M
	goto L43
L51:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
	switch v125 {
	case 0:
		v162 = v121
		v163 = v107
		goto L52
	case 1:
		goto L53
	default:
		goto L50
	}
L52:
	;
	v166 = v162 + int32(16)
	v167 = v163 - v166
	if v163 == v166 {
		goto L65
	} else {
		goto L66
	}
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4))) = int32(2)
	goto L55
L55:
	;
	v135 = F_pthread_cond_wait(m, int32(27569576), int32(27569548))
	mBase = m.M
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569536, 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569540, 0, 4)))
	if v137 == v139 {
		v153 = v137
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v162 = v153
	v163 = v139
	goto L52
L57:
	;
	if v153 == v139 {
		goto L50
	} else {
		goto L63
	}
L58:
	;
	v143 = v137
	goto L59
L59:
	;
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 8)))
	if v146 == v97 {
		v153 = v143
		goto L57
	} else {
		goto L61
	}
L60:
	;
	v153 = v149
	goto L57
L61:
	;
	v149 = v143 + int32(16)
	if v149 != v139 {
		v143 = v149
		goto L59
	} else {
		goto L62
	}
L62:
	;
	goto L60
L63:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4)))
	if v157 == int32(2) {
		goto L55
	} else {
		goto L64
	}
L64:
	;
	goto L56
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569540, 0, 4))) = v167 + v162
	goto L50
L66:
	;
	if v167 == int32(0) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	base.MemoryCopy(m, v162, v166, v167)
	goto L65
L68:
	;
	v191 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(216), 4)))))
	if v191&int32(8) != 0 {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	if v184 == int32(0) {
		goto L24
	} else {
		goto L71
	}
L70:
	;
	switch v184 - int32(47) {
	case 0:
		goto L68
	case 1, 2, 3, 4, 5, 6:
		v1759 = l0
		v1766 = v24
		v1768 = v182
		goto L16
	case 7:
		goto L24
	default:
		goto L69
	}
L71:
	;
	v1759 = l0
	v1766 = v24
	v1768 = v182
	goto L16
L72:
	;
	v204 = int32(1)
	goto L74
L73:
	;
	v197 = int32(0)
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744932, 0, 1))))
	v204 = base.B2i32(v191&int32(16) == v197) & base.B2i32(v200 != v197)
	goto L74
L74:
	;
	if v204 == int32(0) {
		goto L24
	} else {
		goto L75
	}
L75:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
	if v208 == int32(0) {
		goto L25
	} else {
		goto L76
	}
L76:
	;
	goto L24
L77:
	;
	if v214 != 0 {
		v1759 = l0
		v1766 = v24
		v1768 = int32(168)
		goto L16
	} else {
		goto L78
	}
L78:
	;
	goto L24
L79:
	;
	goto L17
L80:
	;
	goto L24
L81:
	;
	goto L84
L82:
	;
	goto L83
L83:
	;
	if l1&int32(8) != 0 {
		goto L198
	} else {
		goto L199
	}
L84:
	;
	v238 = v47 + int32(280)
	goto L90
L85:
	;
	if v259 != 0 {
		goto L94
	} else {
		goto L95
	}
L87:
	;
	goto L85
L88:
	;
	v259 = v257
	goto L87
L89:
	;
	v257 = int32(10)
	goto L88
L90:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	switch v245&int32(2147483647) - int32(2147483646) {
	case 0:
		v257 = int32(6)
		goto L88
	case 1:
		goto L89
	default:
		goto L92
	}
L91:
	;
	v259 = int32(0)
	goto L87
L92:
	;
	v253 = base.AtomicRmwCmpxchg32(m, v238, int32(0), v245, v245+int32(1))
	if v253 != v245 {
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L91
L94:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v238)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L7
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v265 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 224, 4))))
	v266 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 220, 4))))
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 232, 8)))
	goto L98
L97:
	;
	goto L96
L98:
	;
	goto L102
L99:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 48, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4)))
	if v305 != int32(8) {
		goto L114
	} else {
		goto L115
	}
L101:
	;
	goto L99
L102:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 4, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	v279 = int32(1)
	v283 = v278 & int32(2147483647)
	if v283 != v279 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	if v290 != 0 {
		goto L111
	} else {
		goto L112
	}
L104:
	;
	v286 = v278 - v279
	goto L106
L105:
	;
	v286 = int32(0)
	goto L106
L106:
	;
	if v283 != int32(2147483647) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v290 = v286
	goto L109
L108:
	;
	v290 = int32(0)
	goto L109
L109:
	;
	v292 = base.AtomicRmwCmpxchg32(m, v238, int32(0), v278, v290)
	if v292 != v278 {
		goto L102
	} else {
		goto L110
	}
L110:
	;
	goto L103
L111:
	;
	goto L101
L112:
	;
	v294 = int32(0)
	if base.B2i32(v277 == v294)&base.B2i32(v294 <= v278) != 0 {
		goto L111
	} else {
		goto L113
	}
L113:
	;
	F___wasilibc_futex_wake_wasix(m, v238, v283)
	mBase = m.M
	goto L111
L114:
	;
	if v267 == int64(0) {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 192, 8))) = int64(0)
	v320 = int64(1)
	goto L116
L116:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v320
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4)))
	if v324 == int32(0) {
		v554 = v320
		goto L120
	} else {
		goto L121
	}
L117:
	;
	v315 = base.I64_extend_i32_u(base.B2i32(l1&int32(260) == int32(0)))
	goto L119
L118:
	;
	v315 = v267
	goto L119
L119:
	;
	v320 = v315
	goto L116
L120:
	;
	v560 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v560
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v562 + int32(8)
	if v554 == v560 {
		goto L195
	} else {
		goto L196
	}
L121:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 192, 4)))
	if v327&int32(16) != 0 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v352 = base.I64_extend_i32_u(v351)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8))) = v352 * v265
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v266 * v352
	if l1&int32(128) == int32(0) {
		v554 = v320
		goto L120
	} else {
		goto L130
	}
L123:
	;
	v334 = v327&int32(15) - int32(3)
	if base.Ui32(int32(5)) <= base.Ui32(v334) {
		v351 = int32(0)
		goto L122
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v344 = int32(base.Ui32(v327)>>(uint(int32(1))%32)) & int32(7)
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v344 != 0 {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334<<(uint(int32(2))%32))), 16882048, 4)))
	v351 = v339
	goto L122
L127:
	;
	v348 = int32(512) << (uint(v344) % 32)
	goto L129
L128:
	;
	v348 = v347
	goto L129
L129:
	;
	v351 = v348
	goto L122
L130:
	;
	goto L131
L131:
	;
	v362 = v324 + int32(96)
	v365 = F___pthread_rwlock_tryrdlock(m, v362)
	mBase = m.M
	if v365 != int32(10) {
		goto L135
	} else {
		goto L136
	}
L132:
	;
	v436 = int64(0)
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 68, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v444 = base.B2i32(base.Ui32(v440) < base.Ui32(int32(14)))
	if base.Ui32(v440) < base.Ui32(int32(14)) {
		goto L160
	} else {
		goto L161
	}
L134:
	;
	goto L132
L135:
	;
	goto L134
L136:
	;
	v370 = int32(-100)
	goto L137
L137:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	if v372 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	v385 = F___pthread_rwlock_tryrdlock(m, v362)
	mBase = m.M
	if v385 != int32(10) {
		goto L135
	} else {
		goto L145
	}
L139:
	;
	goto L138
L140:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4)))
	if v375 != 0 {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	v376 = base.AtomicFence(m)
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	if v377 == int32(0) {
		goto L139
	} else {
		goto L142
	}
L142:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4)))
	if v380 != 0 {
		goto L139
	} else {
		goto L143
	}
L143:
	;
	v381 = base.AtomicFence(m)
	v383 = v370 + int32(2)
	if v383 != 0 {
		v370 = v383
		goto L137
	} else {
		goto L144
	}
L144:
	;
	goto L139
L145:
	;
	goto L146
L146:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	v392 = int32(2147483647)
	if v391&v392 != v392 {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	goto L135
L148:
	;
	v427 = F___pthread_rwlock_tryrdlock(m, v362)
	mBase = m.M
	if v427 == int32(10) {
		goto L146
	} else {
		goto L158
	}
L149:
	;
	goto L150
L150:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4)))
	v403 = base.AtomicRmwCmpxchg32(m, v362, int32(4), v399, v399+int32(1))
	if v399 != v403 {
		goto L150
	} else {
		goto L152
	}
L151:
	;
	v405 = int32(-1)
	v407 = base.AtomicRmwCmpxchg32(m, v362, int32(0), v391, v405)
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 8, 4)))
	v410 = F___timedwait(m, v362, v405)
	mBase = m.M
	goto L153
L152:
	;
	goto L151
L153:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4)))
	v418 = base.AtomicRmwCmpxchg32(m, v362, int32(4), v414, v414-int32(1))
	if v414 != v418 {
		goto L153
	} else {
		goto L155
	}
L154:
	;
	if v410 == int32(0) {
		goto L148
	} else {
		goto L156
	}
L155:
	;
	goto L154
L156:
	;
	if v410 != int32(27) {
		goto L135
	} else {
		goto L157
	}
L157:
	;
	goto L148
L158:
	;
	goto L147
L159:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v509
	goto L179
L160:
	;
	v445 = int32(base.Ui32(int32(1048576)) >> (uint(v440) % 32))
	goto L162
L161:
	;
	v445 = int32(64)
	goto L162
L162:
	;
	if base.Ui32(v437) < base.Ui32(v445) {
		v509 = v436
		goto L159
	} else {
		goto L163
	}
L163:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 76, 4)))
	if base.Ui32(v440) < base.Ui32(int32(14)) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v452 = int32(20) - v440
	goto L166
L165:
	;
	v452 = int32(6)
	goto L166
L166:
	;
	v453 = int32(base.Ui32(v437-v447) >> (uint(v452) % 32))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 192, 4)))
	if v454&int32(16) != 0 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	if v453 != 0 {
		goto L175
	} else {
		goto L176
	}
L168:
	;
	v461 = v454&int32(15) - int32(3)
	if base.Ui32(int32(5)) <= base.Ui32(v461) {
		v478 = int32(0)
		goto L167
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	v471 = int32(base.Ui32(v454)>>(uint(int32(1))%32)) & int32(7)
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v471 != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461<<(uint(int32(2))%32))), 16882048, 4)))
	v478 = v466
	goto L167
L172:
	;
	v475 = int32(512) << (uint(v471) % 32)
	goto L174
L173:
	;
	v475 = v474
	goto L174
L174:
	;
	v478 = v475
	goto L167
L175:
	;
	v480 = v453 - int32(1)
	v482 = base.I32_div_u_s(v480, int32(base.Ui32(v478)>>(uint(v452)%32)))
	v486 = v480 - v482
	goto L177
L176:
	;
	v486 = int32(0)
	goto L177
L177:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 72, 4)))
	v488 = v486 + v487
	v493 = base.I32_div_u_s(int32(base.Ui32(v437)>>(uint(v452)%32))<<(uint(int32(1))%32), int32(200))
	v495 = v493 + int32(2)
	if base.Ui32(v488) < base.Ui32(v495) {
		v509 = v436
		goto L159
	} else {
		goto L178
	}
L178:
	;
	v499 = int32(10)
	v509 = base.I64_extend_i32_u(v488-v495) * (base.I64_extend_i32_u(v445<<(uint(v499)%32)) * base.I64_extend_i32_u(int32(base.Ui32(v478)>>(uint(v499)%32))))
	goto L159
L179:
	;
	goto L183
L180:
	;
	v549 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	v554 = v549
	goto L120
L182:
	;
	goto L180
L183:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4)))
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	v525 = int32(1)
	v529 = v524 & int32(2147483647)
	if v529 != v525 {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	if v536 != 0 {
		goto L192
	} else {
		goto L193
	}
L185:
	;
	v532 = v524 - v525
	goto L187
L186:
	;
	v532 = int32(0)
	goto L187
L187:
	;
	if v529 != int32(2147483647) {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v536 = v532
	goto L190
L189:
	;
	v536 = int32(0)
	goto L190
L190:
	;
	v538 = base.AtomicRmwCmpxchg32(m, v362, int32(0), v524, v536)
	if v538 != v524 {
		goto L183
	} else {
		goto L191
	}
L191:
	;
	goto L184
L192:
	;
	goto L182
L193:
	;
	v540 = int32(0)
	if base.B2i32(v523 == v540)&base.B2i32(v540 <= v524) != 0 {
		goto L192
	} else {
		goto L194
	}
L194:
	;
	F___wasilibc_futex_wake_wasix(m, v362, v529)
	mBase = m.M
	goto L192
L195:
	;
	v572 = int32(0)
	goto L197
L196:
	;
	v569 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	v570 = base.I64_div_u_s(v569, v554)
	v572 = base.I32_wrap_i64(v570)
	goto L197
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v572
	goto L83
L198:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 4)))
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 644, 4)))
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 88, 4)))
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 16, 4)))
	v598 = v591 + v593<<(uint(int32(30))%32)>>(uint(int32(31))%32)
	if base.Ui32(v598) <= base.Ui32(v590) {
		v666 = v589
		v667 = v590
		v675 = v598
		goto L201
	} else {
		goto L202
	}
L199:
	;
	v1282 = l0
	v1283 = l1
	v1289 = v24
	v1290 = v47
	goto L200
L200:
	;
	v1303 = int32(0)
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
	if base.Ui32(int32(4)) < base.Ui32(v1305) {
		v1759 = v1282
		v1766 = v1289
		v1768 = v1303
		goto L16
	} else {
		goto L359
	}
L201:
	;
	if v667 != v675 {
		goto L211
	} else {
		goto L212
	}
L202:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
	if v600 != 0 {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v604 = v600
	v614 = v598
	goto L206
L204:
	;
	v643 = v598
	goto L205
L205:
	;
	if base.Ui32(v643) <= base.Ui32(v590) {
		v666 = v589
		v667 = v590
		v675 = v643
		goto L201
	} else {
		goto L209
	}
L206:
	;
	v622 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 36, 2))))
	v628 = v614 + base.I32_extend16_s(v622<<(uint(int32(3))%32))>>(uint(int32(15))%32)
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 60, 4)))
	if v629 != 0 {
		v604 = v629
		v614 = v628
		goto L206
	} else {
		goto L208
	}
L207:
	;
	v643 = v628
	goto L205
L208:
	;
	goto L207
L209:
	;
	v652 = int32(0)
	v654 = F__Z31innobase_fts_check_doc_id_indexPK12dict_table_tPK5TABLEPm(m, v47, v652, v652)
	mBase = m.M
	v655 = m.ExcPending
	if v655 != 0 {
		goto L7
	} else {
		goto L210
	}
L210:
	;
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 4)))
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 644, 4)))
	v666 = v660
	v667 = v661
	v675 = v643 - base.B2i32(v654 == int32(1))
	goto L201
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 80, 4))) = int32(3)
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F__Z17ib_push_frm_errorP3THDP12dict_table_tP5TABLEmb(m, v686, v47, v687, v675)
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L7
	} else {
		goto L214
	}
L212:
	;
	v692 = v666
	goto L213
L213:
	;
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 368, 4)))
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129028, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 64, 4))) = v695
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4))) = v693
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 72, 4))) = int32(27401568)
	v706 = F_snprintf(m, v24+int32(4144), int32(512), int32(8505710), v24-int32(-64))
	mBase = m.M
	v707 = m.ExcPending
	if v707 != 0 {
		goto L7
	} else {
		goto L215
	}
L214:
	;
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4)))
	v692 = v691
	goto L213
L215:
	;
	v709 = v24 + int32(4144)
	v712 = F_unpack_filename(m, v709, v709)
	mBase = m.M
	v713 = m.ExcPending
	if v713 != 0 {
		goto L7
	} else {
		goto L216
	}
L216:
	;
	v718 = int32(0)
	v720 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	v723 = F__Z18os_file_get_statusPKcP14os_file_stat_tbb(m, v24+int32(4144), v24+int32(80), v718, base.B2i32(v720 != v718))
	mBase = m.M
	v724 = m.ExcPending
	if v724 != 0 {
		goto L7
	} else {
		goto L217
	}
L217:
	;
	if v723 == int32(0) {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v727 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4112, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = v727
	goto L220
L219:
	;
	goto L220
L220:
	;
	goto L221
L221:
	;
	v730 = v47 + int32(280)
	goto L227
L222:
	;
	if v751 != 0 {
		goto L231
	} else {
		goto L232
	}
L224:
	;
	goto L222
L225:
	;
	v751 = v749
	goto L224
L226:
	;
	v749 = int32(10)
	goto L225
L227:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 0, 4)))
	switch v737&int32(2147483647) - int32(2147483646) {
	case 0:
		v749 = int32(6)
		goto L225
	case 1:
		goto L226
	default:
		goto L229
	}
L228:
	;
	v751 = int32(0)
	goto L224
L229:
	;
	v745 = base.AtomicRmwCmpxchg32(m, v730, int32(0), v737, v737+int32(1))
	if v745 != v737 {
		goto L227
	} else {
		goto L230
	}
L230:
	;
	goto L228
L231:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v730)
	mBase = m.M
	v756 = m.ExcPending
	if v756 != 0 {
		goto L7
	} else {
		goto L234
	}
L232:
	;
	goto L233
L233:
	;
	goto L236
L234:
	;
	goto L233
L235:
	;
	v1282 = v757
	v1283 = v758
	v1289 = v764
	v1290 = v765
	goto L200
L236:
	;
	v757 = l0
	v758 = l1
	v764 = v24
	v765 = v47
	v770 = v675
	v773 = int32(0)
	v775 = v730
	goto L239
L238:
	;
	v1242 = int32(m.ExcTag)
	v1243 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v764
	goto L343
L239:
	;
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 8, 4)))
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 4)))
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 644, 4)))
	if base.Ui32(v773) < base.Ui32(v780) {
		goto L242
	} else {
		goto L243
	}
L241:
	;
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 112, 4)))
	v872 = v773 * int32(120)
	v873 = v870 + v872
	v874 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 232, 8)))
	if v874 == int64(0) {
		goto L280
	} else {
		goto L281
	}
L242:
	;
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 1580, 4)))
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 4, 4)))
	if v773 != int32(64) {
		goto L247
	} else {
		goto L248
	}
L243:
	;
	goto L244
L244:
	;
	goto L264
L245:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 24, 4))) = v815
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 20, 4))) = v814
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 16, 4))) = v773
	F__Z15sql_print_errorPKcz(m, int32(8511056), v764+int32(16))
	mBase = m.M
	v823 = m.ExcPending
	if v823 != 0 {
		goto L238
	} else {
		goto L262
	}
L246:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 56, 4)))
	v814 = v811
	goto L245
L247:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 112, 4)))
	v789 = v786 + v773*int32(120)
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 56, 4)))
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 92, 4)))
	if v791 != 0 {
		goto L251
	} else {
		goto L252
	}
L248:
	;
	goto L249
L249:
	;
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 92, 4)))
	if v809 != 0 {
		v868 = v778
		v869 = v809
		goto L241
	} else {
		goto L261
	}
L250:
	;
	if v805 == int32(0) {
		goto L246
	} else {
		goto L260
	}
L251:
	;
	v792 = v791
	goto L254
L252:
	;
	goto L253
L253:
	;
	v805 = int32(0)
	goto L250
L254:
	;
	v794 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 37, 1))))
	if v794&int32(16) != 0 {
		goto L256
	} else {
		goto L257
	}
L255:
	;
	goto L253
L256:
	;
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 60, 4)))
	if v799 != 0 {
		v792 = v799
		goto L254
	} else {
		goto L259
	}
L257:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 12, 4)))
	v798 = F_strcmp(m, v797, v790)
	mBase = m.M
	if v798 != 0 {
		goto L256
	} else {
		goto L258
	}
L258:
	;
	v805 = v792
	goto L250
L259:
	;
	goto L255
L260:
	;
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 8, 4)))
	v868 = v808
	v869 = v805
	goto L241
L261:
	;
	v814 = int32(8761110)
	goto L245
L262:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 80, 4))) = int32(3)
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 1584, 4)))
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 8, 4)))
	F__Z17ib_push_frm_errorP3THDP12dict_table_tP5TABLEmb(m, v826, v765, v827, v770)
	mBase = m.M
	v829 = m.ExcPending
	if v829 != 0 {
		goto L238
	} else {
		goto L263
	}
L263:
	;
	goto L244
L264:
	;
	goto L268
L267:
	;
	goto L235
L268:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 4, 4)))
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 0, 4)))
	v844 = int32(1)
	v848 = v843 & int32(2147483647)
	if v848 != v844 {
		goto L270
	} else {
		goto L271
	}
L269:
	;
	if v855 != 0 {
		goto L277
	} else {
		goto L278
	}
L270:
	;
	v851 = v843 - v844
	goto L272
L271:
	;
	v851 = int32(0)
	goto L272
L272:
	;
	if v848 != int32(2147483647) {
		goto L273
	} else {
		goto L274
	}
L273:
	;
	v855 = v851
	goto L275
L274:
	;
	v855 = int32(0)
	goto L275
L275:
	;
	v857 = base.AtomicRmwCmpxchg32(m, v775, int32(0), v843, v855)
	if v857 != v843 {
		goto L268
	} else {
		goto L276
	}
L276:
	;
	goto L269
L277:
	;
	goto L267
L278:
	;
	v859 = int32(0)
	if base.B2i32(v842 == v859)&base.B2i32(v859 <= v843) != 0 {
		goto L277
	} else {
		goto L279
	}
L279:
	;
	F___wasilibc_futex_wake_wasix(m, v775, v848)
	mBase = m.M
	goto L277
L280:
	;
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 24, 4)))
	if v906 == int32(0) {
		goto L288
	} else {
		goto L289
	}
L281:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 64, 4)))
	switch v877 - int32(2) {
	case 0, 2:
		goto L280
	default:
		goto L282
	}
L282:
	;
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 96, 4)))
	v885 = base.I64_div_u_s(base.I64_extend_i32_u(v881*v882), v874)
	v886 = base.I32_wrap_i64(v885)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 84, 4))) = v886
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 8, 4)))
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 112, 4)))
	v890 = v889 + v872
	v891 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 9, 1))))
	if v891&int32(2) != 0 {
		goto L284
	} else {
		goto L285
	}
L283:
	;
	if base.Ui32(v886) <= base.Ui32(v900) {
		goto L280
	} else {
		goto L287
	}
L284:
	;
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 0, 4)))
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 428, 4)))
	v900 = v895
	goto L283
L285:
	;
	goto L286
L286:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 4, 4)))
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 396, 4)))
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 12, 4)))
	v900 = v897 + v898
	goto L283
L287:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 84, 4))) = v900
	goto L280
L288:
	;
	v773 = v773 + int32(1)
	goto L239
L289:
	;
	v913 = int32(1)
	v914 = v906
	v915 = int32(0)
	goto L290
L290:
	;
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 64, 4)))
	switch v932 - int32(2) {
	case 0, 2:
		v1175 = v914
		goto L292
	default:
		goto L293
	}
L291:
	;
	goto L288
L292:
	;
	v1193 = int32(1)
	v1196 = v915 + v1193
	if base.Ui32(v1196) < base.Ui32(v1175) {
		v913 = v913 + v1193
		v914 = v1175
		v915 = v1196
		goto L290
	} else {
		goto L342
	}
L293:
	;
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 28, 4)))
	v939 = int32(base.Ui32(v935)>>(uint(int32(10))%32)) & int32(1023)
	if base.Ui32(v939) <= base.Ui32(v915) {
		goto L294
	} else {
		goto L295
	}
L294:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 12, 4)))
	v942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 12, 4)))
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755880, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+int32(48))), 0, 4))) = v946
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 44, 4))) = v915 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 40, 4))) = v939
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 36, 4))) = v942
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 32, 4))) = v941
	F__Z15sql_print_errorPKcz(m, int32(8512130), v764+int32(32))
	mBase = m.M
	v958 = m.ExcPending
	if v958 != 0 {
		goto L238
	} else {
		goto L297
	}
L295:
	;
	goto L296
L296:
	;
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 80, 4)))
	v963 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 192, 8)))
	if v963 == int64(0) {
		goto L298
	} else {
		goto L299
	}
L297:
	;
	goto L288
L298:
	;
	v1169 = int32(1)
	goto L300
L299:
	;
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 84, 4)))
	v974 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+v915<<(uint(int32(3))%32))), 0, 8)))
	if v974 == int64(0) {
		v1140 = base.F32_convert_i64_u(v963)
		goto L301
	} else {
		goto L302
	}
L300:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959+v915<<(uint(int32(2))%32))), 0, 4))) = v1169
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 24, 4)))
	v1175 = v1171
	goto L292
L301:
	;
	if base.F32_lt(v1140, float32(1)) != 0 {
		goto L336
	} else {
		goto L337
	}
L302:
	;
	v978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621372, 0, 4)))
	if v978 == int32(2) {
		goto L306
	} else {
		goto L307
	}
L303:
	;
	v1109 = v963 - v1093
	if base.Ui64(v1109) <= base.Ui64(v963) {
		goto L332
	} else {
		goto L333
	}
L304:
	;
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v981+v1061*int32(12))), 0, 4)))
	v1077 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 1, 1))))
	if v1077&int32(1) != 0 {
		v1093 = v1058
		goto L303
	} else {
		goto L328
	}
L305:
	;
	if v915&int32(1) != 0 {
		v1093 = v1038
		goto L303
	} else {
		goto L327
	}
L306:
	;
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 40, 4)))
	if v915 == int32(0) {
		goto L309
	} else {
		goto L310
	}
L307:
	;
	goto L308
L308:
	;
	v1140 = base.F32_div(base.F32_convert_i64_u(v963), base.F32_convert_i64_u(v974))
	goto L301
L309:
	;
	v1058 = v963
	v1061 = int32(0)
	goto L304
L310:
	;
	goto L311
L311:
	;
	v992 = v981
	v994 = int32(8)
	v995 = v963
	v998 = int32(0)
	goto L312
L312:
	;
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 4)))
	v1011 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 1, 1))))
	if v1011&int32(1) == int32(0) {
		goto L314
	} else {
		goto L315
	}
L313:
	;
	goto L305
L314:
	;
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 92, 4)))
	v1020 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016+v994-int32(8))), 0, 8)))
	if base.Ui64(v1020) < base.Ui64(v995) {
		goto L317
	} else {
		goto L318
	}
L315:
	;
	v1023 = v995
	goto L316
L316:
	;
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992+int32(12))), 0, 4)))
	v1028 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 1, 1))))
	if v1028&int32(1) == int32(0) {
		goto L320
	} else {
		goto L321
	}
L317:
	;
	v1022 = v1020
	goto L319
L318:
	;
	v1022 = v995
	goto L319
L319:
	;
	v1023 = v1022
	goto L316
L320:
	;
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 92, 4)))
	v1035 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033+v994)), 0, 8)))
	if base.Ui64(v1035) < base.Ui64(v1023) {
		goto L323
	} else {
		goto L324
	}
L321:
	;
	v1038 = v1023
	goto L322
L322:
	;
	v1045 = v998 + int32(2)
	if v1045 != v913&int32(-2) {
		v992 = v992 + int32(24)
		v994 = v994 + int32(16)
		v995 = v1038
		v998 = v1045
		goto L312
	} else {
		goto L326
	}
L323:
	;
	v1037 = v1035
	goto L325
L324:
	;
	v1037 = v1023
	goto L325
L325:
	;
	v1038 = v1037
	goto L322
L326:
	;
	goto L313
L327:
	;
	v1058 = v1038
	v1061 = v1045
	goto L304
L328:
	;
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 92, 4)))
	v1084 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1080+v1061<<(uint(int32(3))%32))), 0, 8)))
	if base.Ui64(v1084) < base.Ui64(v1058) {
		goto L329
	} else {
		goto L330
	}
L329:
	;
	v1086 = v1084
	goto L331
L330:
	;
	v1086 = v1058
	goto L331
L331:
	;
	v1093 = v1086
	goto L303
L332:
	;
	v1112 = v1109
	goto L334
L333:
	;
	v1112 = int64(0)
	goto L334
L334:
	;
	if base.Ui64(v974) <= base.Ui64(v1112) {
		v1140 = float32(1)
		goto L301
	} else {
		goto L335
	}
L335:
	;
	v1140 = base.F32_div(base.F32_convert_i64_u(v963-v1112), base.F32_convert_i64_u(v974-v1112))
	goto L301
L336:
	;
	v1143 = float32(1)
	goto L338
L337:
	;
	v1143 = v1140
	goto L338
L338:
	;
	v1144 = base.I32_trunc_sat_f32_u(v1143)
	if base.Ui32(v1144) <= base.Ui32(int32(1)) {
		goto L339
	} else {
		goto L340
	}
L339:
	;
	v1147 = int32(1)
	goto L341
L340:
	;
	v1147 = v1144
	goto L341
L341:
	;
	v1169 = v1147
	goto L300
L342:
	;
	goto L291
L343:
	;
	goto L347
L344:
	;
	{
		m.ExcTag = uint32(v1242)
		m.ExcVals[0] = uint64(v1243)
		m.ExcPending = 1
	}
	goto L7
L346:
	;
	goto L344
L347:
	;
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 4, 4)))
	v1256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 0, 4)))
	v1257 = int32(1)
	v1261 = v1256 & int32(2147483647)
	if v1261 != v1257 {
		goto L349
	} else {
		goto L350
	}
L348:
	;
	if v1268 != 0 {
		goto L356
	} else {
		goto L357
	}
L349:
	;
	v1264 = v1256 - v1257
	goto L351
L350:
	;
	v1264 = int32(0)
	goto L351
L351:
	;
	if v1261 != int32(2147483647) {
		goto L352
	} else {
		goto L353
	}
L352:
	;
	v1268 = v1264
	goto L354
L353:
	;
	v1268 = int32(0)
	goto L354
L354:
	;
	v1270 = base.AtomicRmwCmpxchg32(m, v775, int32(0), v1256, v1268)
	if v1270 != v1256 {
		goto L347
	} else {
		goto L355
	}
L355:
	;
	goto L348
L356:
	;
	goto L346
L357:
	;
	v1272 = int32(0)
	if base.B2i32(v1255 == v1272)&base.B2i32(v1272 <= v1256) != 0 {
		goto L356
	} else {
		goto L358
	}
L358:
	;
	F___wasilibc_futex_wake_wasix(m, v775, v1261)
	mBase = m.M
	goto L356
L359:
	;
	if v1283&int32(32) != 0 {
		goto L360
	} else {
		goto L361
	}
L360:
	;
	v1310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 1580, 4)))
	v1311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1310)), 12, 4)))
	if v1311 == int32(0) {
		goto L15
	} else {
		goto L363
	}
L361:
	;
	goto L362
L362:
	;
	if v1283&int32(64) == int32(0) {
		v1759 = v1282
		v1766 = v1289
		v1768 = v1303
		goto L16
	} else {
		goto L411
	}
L363:
	;
	v1314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311)), 1776, 4)))
	if v1314 != int32(91118598) {
		goto L14
	} else {
		goto L364
	}
L364:
	;
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311+int32(1500))), 0, 4)))
	if v1319 != 0 {
		goto L366
	} else {
		goto L367
	}
L365:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 380, 4))) = v1493
	goto L362
L366:
	;
	v1320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 16, 4)))
	if v1290 == v1320 {
		goto L370
	} else {
		goto L371
	}
L367:
	;
	goto L368
L368:
	;
	v1490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311)), 1504, 4)))
	v1493 = v1490
	goto L365
L369:
	;
	v1462 = v1395
	goto L403
L370:
	;
	v1322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 8, 4)))
	v1323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 0, 4)))
	v1324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 644, 4)))
	if v1324 != 0 {
		goto L373
	} else {
		goto L374
	}
L371:
	;
	goto L372
L372:
	;
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1320)), 92, 4)))
	v1397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 24, 4)))
	v1399 = v1397 & int32(16320)
	if v1319 != v1396 {
		goto L393
	} else {
		goto L394
	}
L373:
	;
	v1329 = int32(0)
	v1331 = int32(56)
	goto L376
L374:
	;
	goto L375
L375:
	;
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1290)), 92, 4)))
	if v1395 != 0 {
		goto L369
	} else {
		goto L390
	}
L376:
	;
	v1348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 112, 4)))
	v1350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1348+v1331)), 0, 4)))
	v1351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1290)), 92, 4)))
	if v1351 != 0 {
		goto L379
	} else {
		goto L380
	}
L377:
	;
	goto L375
L378:
	;
	if v1365 == v1319 {
		v1493 = v1329
		goto L365
	} else {
		goto L388
	}
L379:
	;
	v1352 = v1351
	goto L382
L380:
	;
	goto L381
L381:
	;
	v1365 = int32(0)
	goto L378
L382:
	;
	v1354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1352)), 37, 1))))
	if v1354&int32(16) != 0 {
		goto L384
	} else {
		goto L385
	}
L383:
	;
	goto L381
L384:
	;
	v1359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1352)), 60, 4)))
	if v1359 != 0 {
		v1352 = v1359
		goto L382
	} else {
		goto L387
	}
L385:
	;
	v1357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1352)), 12, 4)))
	v1358 = F_strcmp(m, v1357, v1350)
	mBase = m.M
	if v1358 != 0 {
		goto L384
	} else {
		goto L386
	}
L386:
	;
	v1365 = v1352
	goto L378
L387:
	;
	goto L383
L388:
	;
	v1370 = v1329 + int32(1)
	v1371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 0, 4)))
	v1372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1371)), 644, 4)))
	if base.Ui32(v1370) < base.Ui32(v1372) {
		v1329 = v1370
		v1331 = v1331 + int32(120)
		goto L376
	} else {
		goto L389
	}
L389:
	;
	goto L377
L390:
	;
	goto L13
L391:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824520), int32(8706166), int32(14930))
	mBase = m.M
	v1457 = m.ExcPending
	if v1457 != 0 {
		goto L7
	} else {
		goto L402
	}
L392:
	;
	if v1424 != 0 {
		v1493 = v1407
		goto L365
	} else {
		goto L401
	}
L393:
	;
	v1406 = v1396
	v1407 = int32(0)
	goto L396
L394:
	;
	goto L395
L395:
	;
	if v1399 == int32(64) {
		goto L391
	} else {
		goto L400
	}
L396:
	;
	v1424 = v1407 + int32(1)
	v1425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1406)), 60, 4)))
	if v1319 != v1425 {
		v1406 = v1425
		v1407 = v1424
		goto L396
	} else {
		goto L398
	}
L397:
	;
	if v1399 == int32(64) {
		goto L392
	} else {
		goto L399
	}
L398:
	;
	goto L397
L399:
	;
	v1493 = v1424
	goto L365
L400:
	;
	v1493 = int32(0)
	goto L365
L401:
	;
	goto L391
L402:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L403:
	;
	if v1319 != v1462 {
		goto L405
	} else {
		goto L406
	}
L404:
	;
	v1481 = int32(-1)
	v1482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 37, 1))))
	if v1482&int32(16) != 0 {
		v1493 = v1481
		goto L365
	} else {
		goto L409
	}
L405:
	;
	v1480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1462)), 60, 4)))
	if v1480 != 0 {
		v1462 = v1480
		goto L403
	} else {
		goto L408
	}
L406:
	;
	goto L407
L407:
	;
	goto L404
L408:
	;
	goto L13
L409:
	;
	v1485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 0, 4))) = v1485
	F__Z17sql_print_warningPKcz(m, int32(8829609), v1289)
	mBase = m.M
	v1489 = m.ExcPending
	if v1489 != 0 {
		goto L7
	} else {
		goto L410
	}
L410:
	;
	v1493 = v1481
	goto L365
L411:
	;
	v1538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 8, 4)))
	v1539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1538)), 132, 4)))
	if v1539 == int32(0) {
		v1759 = v1282
		v1766 = v1289
		v1768 = v1303
		goto L16
	} else {
		goto L412
	}
L412:
	;
	v1542 = m.G0
	v1544 = v1542 - int32(144)
	m.G0 = v1544
	v1546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 1580, 4)))
	if v1546 != 0 {
		goto L414
	} else {
		goto L415
	}
L413:
	;
	if v1697 != 0 {
		goto L472
	} else {
		goto L473
	}
L414:
	;
	v1547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1546)), 4, 4)))
	if v1547 != 0 {
		goto L417
	} else {
		goto L418
	}
L415:
	;
	goto L416
L416:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760563), int32(8706166), int32(17265))
	mBase = m.M
	v1710 = m.ExcPending
	if v1710 != 0 {
		goto L7
	} else {
		goto L471
	}
L417:
	;
	goto L420
L418:
	;
	goto L419
L419:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760806), int32(8706166), int32(17266))
	mBase = m.M
	v1705 = m.ExcPending
	if v1705 != 0 {
		goto L7
	} else {
		goto L470
	}
L420:
	;
	v1549 = v1547 + int32(256)
	v1556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 0, 1))))
	if v1556&int32(15) == int32(0) {
		goto L424
	} else {
		goto L425
	}
L423:
	;
	goto L413
L424:
	;
	v1562 = int32(10)
	v1564 = base.AtomicRmwCmpxchg32(m, v1549, int32(4), int32(0), v1562)
	v1697 = v1564 & v1562
	goto L423
L425:
	;
	goto L426
L426:
	;
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 0, 4)))
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 4, 4)))
	v1570 = v1568 & int32(1073741823)
	v1571 = m.G1
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1571+int32(4))), 0, 4)))
	v1575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574)), 20, 4)))
	if v1570 != v1575 {
		goto L431
	} else {
		goto L432
	}
L427:
	;
	v1697 = v1690
	goto L423
L428:
	;
	v1690 = v1684
	goto L427
L429:
	;
	v1660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 16, 4))) = v1660
	v1663 = v1574 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 12, 4))) = v1663
	v1666 = v1547 + int32(272)
	if v1660 != v1663 {
		goto L466
	} else {
		goto L467
	}
L430:
	;
	v1647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 8, 4)))
	if v1647 == int32(0) {
		v1657 = v1644
		goto L429
	} else {
		goto L462
	}
L431:
	;
	v1600 = int32(56)
	if v1570 == int32(1073741822) {
		v1684 = v1600
		goto L428
	} else {
		goto L438
	}
L432:
	;
	if v1567&int32(8) == int32(0) {
		goto L433
	} else {
		goto L434
	}
L433:
	;
	if v1567&int32(3) != int32(1) {
		goto L431
	} else {
		goto L436
	}
L434:
	;
	v1581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 20, 4)))
	if int32(0) <= v1581 {
		goto L433
	} else {
		goto L435
	}
L435:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 20, 4))) = int32(0)
	v1644 = v1568 & int32(1073741824)
	goto L430
L436:
	;
	v1593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v1593) {
		v1684 = int32(6)
		goto L428
	} else {
		goto L437
	}
L437:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 20, 4))) = v1593 + int32(1)
	v1690 = int32(0)
	goto L427
L438:
	;
	if v1570 == int32(0) {
		goto L440
	} else {
		goto L441
	}
L439:
	;
	if v1567&int32(128) != 0 {
		goto L445
	} else {
		goto L446
	}
L440:
	;
	if v1568 == int32(0) {
		goto L439
	} else {
		goto L443
	}
L441:
	;
	goto L442
L442:
	;
	v1690 = int32(10)
	goto L427
L443:
	;
	if v1567&int32(4) != 0 {
		goto L439
	} else {
		goto L444
	}
L444:
	;
	goto L442
L445:
	;
	v1612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574)), 76, 4)))
	if v1612 == int32(0) {
		goto L448
	} else {
		goto L449
	}
L446:
	;
	v1625 = v1575
	goto L447
L447:
	;
	v1630 = base.AtomicRmwCmpxchg32(m, v1549, int32(4), v1568, v1625|v1568&int32(1073741824))
	if v1568 != v1630 {
		goto L454
	} else {
		goto L455
	}
L448:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574)), 76, 4))) = int32(-12)
	goto L450
L449:
	;
	goto L450
L450:
	;
	v1617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574)), 80, 4))) = v1547 + int32(272)
	if v1617 != 0 {
		goto L451
	} else {
		goto L452
	}
L451:
	;
	v1623 = v1575 | int32(-2147483648)
	goto L453
L452:
	;
	v1623 = v1575
	goto L453
L453:
	;
	v1625 = v1623
	goto L447
L454:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574)), 80, 4))) = int32(0)
	v1634 = int32(12)
	if v1567&v1634 == v1634 {
		goto L457
	} else {
		goto L458
	}
L455:
	;
	goto L456
L456:
	;
	if v1567&int32(8) == int32(0) {
		v1657 = v1568
		goto L429
	} else {
		goto L461
	}
L457:
	;
	v1638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 8, 4)))
	if v1638 != 0 {
		v1684 = v1600
		goto L428
	} else {
		goto L460
	}
L458:
	;
	goto L459
L459:
	;
	v1690 = int32(10)
	goto L427
L460:
	;
	goto L459
L461:
	;
	v1644 = v1568
	goto L430
L462:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574)), 80, 4))) = int32(0)
	if v1567&int32(4) != 0 {
		goto L463
	} else {
		goto L464
	}
L463:
	;
	v1656 = int32(56)
	goto L465
L464:
	;
	v1656 = int32(10)
	goto L465
L465:
	;
	v1690 = v1656
	goto L427
L466:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660-int32(4))), 0, 4))) = v1666
	goto L468
L467:
	;
	goto L468
L468:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574)), 72, 4))) = v1666
	v1672 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574)), 80, 4))) = v1672
	if v1657 == v1672 {
		v1684 = v1672
		goto L428
	} else {
		goto L469
	}
L469:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 20, 4))) = int32(0)
	v1684 = int32(62)
	goto L428
L470:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L471:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L472:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v1549)
	mBase = m.M
	v1712 = m.ExcPending
	if v1712 != 0 {
		goto L7
	} else {
		goto L475
	}
L473:
	;
	goto L474
L474:
	;
	v1715 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1547+int32(320))), 0, 8)))
	if v1715 == int64(0) {
		goto L476
	} else {
		goto L477
	}
L475:
	;
	goto L474
L476:
	;
	base.MemoryFill(m, v1544, int32(0), int32(140))
	v1721 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1544)
	mBase = m.M
	v1722 = m.ExcPending
	if v1722 != 0 {
		goto L7
	} else {
		goto L479
	}
L477:
	;
	goto L478
L478:
	;
	goto L488
L479:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 140, 4))) = int32(8911795)
	goto L480
L480:
	;
	v1727 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1721, v1544+int32(140))
	mBase = m.M
	v1728 = m.ExcPending
	if v1728 != 0 {
		goto L482
	} else {
		goto L483
	}
L481:
	;
	F__ZN2ib4infoD2Ev(m, v1721)
	mBase = m.M
	v1748 = m.ExcPending
	if v1748 != 0 {
		goto L7
	} else {
		goto L487
	}
L482:
	;
	v1740 = int32(m.ExcTag)
	v1741 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1544
	F__ZN2ib4infoD2Ev(m, v1721)
	mBase = m.M
	v1745 = m.ExcPending
	if v1745 != 0 {
		goto L7
	} else {
		goto L486
	}
L483:
	;
	v1731 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v1727, v1547+int32(12))
	mBase = m.M
	v1732 = m.ExcPending
	if v1732 != 0 {
		goto L482
	} else {
		goto L484
	}
L484:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 140, 4))) = int32(8912782)
	v1737 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1731, v1544+int32(140))
	mBase = m.M
	v1738 = m.ExcPending
	if v1738 != 0 {
		goto L482
	} else {
		goto L485
	}
L485:
	;
	goto L481
L486:
	;
	{
		m.ExcTag = uint32(v1740)
		m.ExcVals[0] = uint64(v1741)
		m.ExcPending = 1
	}
	goto L7
L487:
	;
	goto L478
L488:
	;
	v1751 = F___pthread_mutex_unlock(m, v1549)
	mBase = m.M
	goto L489
L489:
	;
	m.G0 = v1544 + int32(144)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 184, 8))) = v1715
	v1759 = v1282
	v1766 = v1289
	v1768 = v1303
	goto L16
L491:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L492:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L493:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN11ha_innobase8rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1612, 1))))
	if v3 == int32(1) {
		v6 = int32(0)
		v9 = F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function(m, l0, l1, v6, v6, int32(3))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v13 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1612, 1))) = uint8(v13)
			if v9 == int32(120) {
				v18 = int32(137)
			} else {
				v18 = v9
			}
			return v18
		}
	} else {
		v22 = F__ZN11ha_innobase13general_fetchEPhjj(m, l0, l1, int32(1), int32(0))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			return v22
		}
	}
}
func F__ZN11ha_innobase8truncateEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v97 int64
	_ = v97
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v125 int64
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int64
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v230 int64
	_ = v230
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v242 int64
	_ = v242
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v313 int64
	_ = v313
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v336 int64
	_ = v336
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v359 int32
	_ = v359
	var v367 int32
	_ = v367
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v402 int32
	_ = v402
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v530 int64
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v609 int32
	_ = v609
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v643 int64
	_ = v643
	var v647 int64
	_ = v647
	var v651 int64
	_ = v651
	var v653 int32
	_ = v653
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v667 int32
	_ = v667
	var v679 int32
	_ = v679
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v694 int64
	_ = v694
	var v698 int64
	_ = v698
	var v702 int64
	_ = v702
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v730 int32
	_ = v730
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v745 int64
	_ = v745
	var v749 int64
	_ = v749
	var v753 int64
	_ = v753
	var v755 int32
	_ = v755
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v781 int32
	_ = v781
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v796 int64
	_ = v796
	var v800 int64
	_ = v800
	var v804 int64
	_ = v804
	var v806 int32
	_ = v806
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v820 int32
	_ = v820
	var v832 int32
	_ = v832
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v847 int64
	_ = v847
	var v851 int64
	_ = v851
	var v855 int64
	_ = v855
	var v857 int32
	_ = v857
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v883 int32
	_ = v883
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v898 int64
	_ = v898
	var v902 int64
	_ = v902
	var v906 int64
	_ = v906
	var v908 int32
	_ = v908
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v919 int32
	_ = v919
	var v922 int32
	_ = v922
	var v934 int32
	_ = v934
	var v945 int32
	_ = v945
	var v947 int32
	_ = v947
	var v949 int64
	_ = v949
	var v953 int64
	_ = v953
	var v957 int64
	_ = v957
	var v959 int32
	_ = v959
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v970 int32
	_ = v970
	var v973 int32
	_ = v973
	var v985 int32
	_ = v985
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v1000 int64
	_ = v1000
	var v1004 int64
	_ = v1004
	var v1008 int64
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1021 int32
	_ = v1021
	var v1024 int32
	_ = v1024
	var v1036 int32
	_ = v1036
	var v1047 int32
	_ = v1047
	var v1049 int32
	_ = v1049
	var v1051 int64
	_ = v1051
	var v1055 int64
	_ = v1055
	var v1059 int64
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1072 int32
	_ = v1072
	var v1075 int32
	_ = v1075
	var v1087 int32
	_ = v1087
	var v1098 int32
	_ = v1098
	var v1100 int32
	_ = v1100
	var v1102 int64
	_ = v1102
	var v1106 int64
	_ = v1106
	var v1110 int64
	_ = v1110
	var v1112 int32
	_ = v1112
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1123 int32
	_ = v1123
	var v1126 int32
	_ = v1126
	var v1138 int32
	_ = v1138
	var v1149 int32
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1153 int64
	_ = v1153
	var v1157 int64
	_ = v1157
	var v1161 int64
	_ = v1161
	var v1163 int32
	_ = v1163
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1174 int32
	_ = v1174
	var v1177 int32
	_ = v1177
	var v1189 int32
	_ = v1189
	var v1200 int32
	_ = v1200
	var v1202 int32
	_ = v1202
	var v1204 int64
	_ = v1204
	var v1208 int64
	_ = v1208
	var v1212 int64
	_ = v1212
	var v1214 int32
	_ = v1214
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1225 int32
	_ = v1225
	var v1228 int32
	_ = v1228
	var v1240 int32
	_ = v1240
	var v1251 int32
	_ = v1251
	var v1253 int32
	_ = v1253
	var v1255 int64
	_ = v1255
	var v1259 int64
	_ = v1259
	var v1263 int64
	_ = v1263
	var v1265 int32
	_ = v1265
	var v1271 int32
	_ = v1271
	var v1272 int32
	_ = v1272
	var v1276 int32
	_ = v1276
	var v1279 int32
	_ = v1279
	var v1291 int32
	_ = v1291
	var v1302 int32
	_ = v1302
	var v1304 int32
	_ = v1304
	var v1306 int64
	_ = v1306
	var v1310 int64
	_ = v1310
	var v1314 int64
	_ = v1314
	var v1316 int32
	_ = v1316
	var v1322 int32
	_ = v1322
	var v1323 int32
	_ = v1323
	var v1327 int32
	_ = v1327
	var v1330 int32
	_ = v1330
	var v1342 int32
	_ = v1342
	var v1346 int32
	_ = v1346
	var v1349 int32
	_ = v1349
	var v1352, v1352__h uint64
	_, _ = v1352, v1352__h
	var v1356 int32
	_ = v1356
	var v1358, v1358__h uint64
	_, _ = v1358, v1358__h
	var v1362 int32
	_ = v1362
	var v1367 int32
	_ = v1367
	var v1371 int32
	_ = v1371
	var v1375 int32
	_ = v1375
	var v1376 int32
	_ = v1376
	var v1378 int32
	_ = v1378
	var v1383 int32
	_ = v1383
	var v1386 int32
	_ = v1386
	var v1389 int32
	_ = v1389
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1392 int32
	_ = v1392
	var v1393 int32
	_ = v1393
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1410 int32
	_ = v1410
	var v1411 int32
	_ = v1411
	var v1418 int32
	_ = v1418
	var v1422 int32
	_ = v1422
	var v1428 int32
	_ = v1428
	var v1429 int32
	_ = v1429
	var v1431 int32
	_ = v1431
	var v1433 int32
	_ = v1433
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1436 int32
	_ = v1436
	var v1437 int32
	_ = v1437
	var v1438 int32
	_ = v1438
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1445 int64
	_ = v1445
	var v1446 int32
	_ = v1446
	var v1447 int32
	_ = v1447
	var v1451 int32
	_ = v1451
	var v1452 int64
	_ = v1452
	var v1455 int32
	_ = v1455
	var v1456 int32
	_ = v1456
	var v1459 int32
	_ = v1459
	var v1462 int32
	_ = v1462
	var v1464 int32
	_ = v1464
	var v1467 int32
	_ = v1467
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1477 int32
	_ = v1477
	var v1478 int32
	_ = v1478
	var v1479 int32
	_ = v1479
	var v1482 int32
	_ = v1482
	var v1483 int32
	_ = v1483
	var v1484 int32
	_ = v1484
	var v1487 int32
	_ = v1487
	var v1489 int32
	_ = v1489
	var v1490 int32
	_ = v1490
	var v1491 int32
	_ = v1491
	var v1492 int32
	_ = v1492
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1496 int32
	_ = v1496
	var v1498 int32
	_ = v1498
	var v1499 int32
	_ = v1499
	var v1504, v1504__h uint64
	_, _ = v1504, v1504__h
	var v1508 int32
	_ = v1508
	var v1509 int32
	_ = v1509
	var v1523 int32
	_ = v1523
	var v1526 int32
	_ = v1526
	var v1530 int32
	_ = v1530
	var v1531 int32
	_ = v1531
	var v1532 int32
	_ = v1532
	var v1535 int32
	_ = v1535
	var v1539 int32
	_ = v1539
	var v1540 int32
	_ = v1540
	var v1541 int32
	_ = v1541
	var v1542 int64
	_ = v1542
	var v1546 int32
	_ = v1546
	var v1548 int32
	_ = v1548
	var v1549 int64
	_ = v1549
	var v1553 int32
	_ = v1553
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1564 int32
	_ = v1564
	var v1568 int32
	_ = v1568
	var v1572 int32
	_ = v1572
	var v1574 int32
	_ = v1574
	var v1576 int32
	_ = v1576
	var v1578 int32
	_ = v1578
	var v1580 int32
	_ = v1580
	var v1581 int32
	_ = v1581
	var v1585 int32
	_ = v1585
	var v1586 int32
	_ = v1586
	var v1587 int32
	_ = v1587
	var v1593 int32
	_ = v1593
	var v1598 int32
	_ = v1598
	var v1602 int32
	_ = v1602
	var v1605 int32
	_ = v1605
	var v1607 int32
	_ = v1607
	var v1608 int32
	_ = v1608
	var v1622 int32
	_ = v1622
	var v1626 int32
	_ = v1626
	var v1627 int32
	_ = v1627
	var v1628 int32
	_ = v1628
	var v1630 int32
	_ = v1630
	var v1631 int32
	_ = v1631
	var v1633 int32
	_ = v1633
	var v1635 int32
	_ = v1635
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1639 int32
	_ = v1639
	var v1641 int32
	_ = v1641
	var v1642 int32
	_ = v1642
	var v1643 int32
	_ = v1643
	var v1649 int32
	_ = v1649
	var v1654 int32
	_ = v1654
	var v1659 int32
	_ = v1659
	var v1663 int32
	_ = v1663
	var v1673 int32
	_ = v1673
	var v1674 int32
	_ = v1674
	var v1680 int32
	_ = v1680
	var v1681 int32
	_ = v1681
	var v1683 int32
	_ = v1683
	var v1684 int32
	_ = v1684
	var v1688 int32
	_ = v1688
	var v1691 int32
	_ = v1691
	var v1692 int32
	_ = v1692
	var v1694 int32
	_ = v1694
	var v1695 int32
	_ = v1695
	var v1698 int32
	_ = v1698
	var v1704 int32
	_ = v1704
	var v1717 int32
	_ = v1717
	var v1722 int32
	_ = v1722
	var v1737 int32
	_ = v1737
	var v1741 int32
	_ = v1741
	var v1745 int32
	_ = v1745
	var v1748 int64
	_ = v1748
	var v1750 int32
	_ = v1750
	var v1752 int32
	_ = v1752
	var v1754 int32
	_ = v1754
	var v1756 int32
	_ = v1756
	var v1757 int32
	_ = v1757
	var v1762 int32
	_ = v1762
	var v1763 int32
	_ = v1763
	var v1768 int32
	_ = v1768
	var v1781 int32
	_ = v1781
	var v1787 int32
	_ = v1787
	var v1802 int32
	_ = v1802
	var v1806 int32
	_ = v1806
	var v1810 int32
	_ = v1810
	var v1813 int64
	_ = v1813
	var v1816 int32
	_ = v1816
	var v1818 int32
	_ = v1818
	var v1819 int32
	_ = v1819
	var v1845 int32
	_ = v1845
	var v1849 int32
	_ = v1849
	var v1853 int32
	_ = v1853
	var v1856 int64
	_ = v1856
	var v1866 int32
	_ = v1866
	var v1880 int32
	_ = v1880
	var v1887 int32
	_ = v1887
	var v1898 int32
	_ = v1898
	var v1900 int32
	_ = v1900
	var v1910 int32
	_ = v1910
	var v1911 int32
	_ = v1911
	var v1912 int32
	_ = v1912
	var v1916 int32
	_ = v1916
	var v1919 int32
	_ = v1919
	var v1923 int32
	_ = v1923
	var v1925 int32
	_ = v1925
	var v1927 int32
	_ = v1927
	var v1936 int32
	_ = v1936
	var v1937 int32
	_ = v1937
	var v1940 int32
	_ = v1940
	var v1956 int32
	_ = v1956
	var v1957 int32
	_ = v1957
	var v1959 int32
	_ = v1959
	var v1960 int64
	_ = v1960
	var v1964 int32
	_ = v1964
	var v1965 int32
	_ = v1965
	var v1966 int32
	_ = v1966
	var v1969 int32
	_ = v1969
	var v1972 int32
	_ = v1972
	var v1973 int32
	_ = v1973
	var v1974 int32
	_ = v1974
	var v1976 int32
	_ = v1976
	var v1977 int32
	_ = v1977
	var v1981 int32
	_ = v1981
	var v1984 int32
	_ = v1984
	var v1985 int32
	_ = v1985
	var v1986 int32
	_ = v1986
	var v1987 int32
	_ = v1987
	var v1995 int32
	_ = v1995
	var v1998 int32
	_ = v1998
	var v2004 int32
	_ = v2004
	var v2005 int32
	_ = v2005
	var v2008 int32
	_ = v2008
	var v2023 int32
	_ = v2023
	var v2025 int32
	_ = v2025
	var v2046 int32
	_ = v2046
	var v2048 int32
	_ = v2048
	var v2050 int32
	_ = v2050
	var v2051 int32
	_ = v2051
	var v2057 int32
	_ = v2057
	var v2059 int32
	_ = v2059
	var v2077 int32
	_ = v2077
	var v2078 int64
	_ = v2078
	var v2081 int32
	_ = v2081
	var v2083 int32
	_ = v2083
	var v2087 int32
	_ = v2087
	var v2091 int32
	_ = v2091
	var v2094 int64
	_ = v2094
	var v2097 int32
	_ = v2097
	var v2101 int32
	_ = v2101
	var v2105 int32
	_ = v2105
	var v2109 int32
	_ = v2109
	var v2112 int64
	_ = v2112
	var v2116 int32
	_ = v2116
	var v2117 int32
	_ = v2117
	var v2118 int32
	_ = v2118
	var v2119 int32
	_ = v2119
	var v2120 int32
	_ = v2120
	var v2123 int32
	_ = v2123
	var v2124 int32
	_ = v2124
	var v2126 int32
	_ = v2126
	var v2128 int32
	_ = v2128
	var v2129 int32
	_ = v2129
	var v2135 int32
	_ = v2135
	var v2143 int32
	_ = v2143
	var v2151 int32
	_ = v2151
	v18 = m.G0
	v20 = v18 - int32(1504)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v22 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v27 = F__ZL16check_trx_existsP3THD(m, v26)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	goto L1
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
	if v23 != 0 {
		v26 = v23
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v25 = F__current_thd(m)
	mBase = m.M
	v26 = v25
	goto L2
L6:
	;
	goto L5
L7:
	;
	return int32(0)
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	if v27 != v32 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m, v31, v27)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4))) = v26
	goto L16
L12:
	;
	goto L11
L13:
	;
	m.G0 = v20 + int32(1504)
	return v2151
L14:
	;
	v2151 = int32(165)
	goto L13
L15:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v84 = v20 + int32(1176)
	v85 = int32(0)
	base.MemoryFill(m, v84, v85, int32(216))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1396, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1392, 4))) = int32(8777533)
	v92, v92__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v20, int32(1400), v92, v92__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1416, 1))) = uint8(v85)
	v97 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1420, 8))) = v97
	base.Simd_p_v128_store(m, v20, int32(1428), v92, v92__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1444, 1))) = uint8(v85)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1452, 8))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1448, 4))) = int32(-1)
	base.Simd_p_v128_store(m, v20, int32(1460), v92, v92__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1476, 1))) = uint8(v85)
	base.Simd_p_v128_store(m, v20, int32(1480), v92, v92__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1493, 8))) = v97
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 408, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 72, 8))) = v123
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 400, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 80, 8))) = v125
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 668, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 96, 4))) = v127
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 100, 4))) = v129
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 144, 4))) = v131
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 564, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 108, 4))) = v133
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 312, 4))) = v135
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 292, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 20, 8))) = v139
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 556, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 148, 4))) = v141
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 156, 4))) = v143
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 160, 4))) = v145
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 176, 4))) = v147
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 752, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 169, 1))) = uint8(base.B2i32(v149 != v85))
	goto L33
L16:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621234, 0, 1))))
	if v38 == int32(1) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L7
	} else {
		goto L32
	}
L19:
	;
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v26, int32(1), int32(1836), int32(0))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4)))
	v50 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v48, int32(112), 4)))))
	if v50 != int32(2) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v2151 = int32(165)
	goto L13
L23:
	;
	if v50 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 36, 1))))
	if v60&int32(30) == int32(0) {
		goto L15
	} else {
		goto L29
	}
L26:
	;
	v2151 = int32(200)
	goto L13
L27:
	;
	goto L28
L28:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	v56 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1594, 1))) = uint8(v56)
	goto L25
L29:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746728, 0, 1))))
	if v66 == int32(0) {
		goto L15
	} else {
		goto L30
	}
L30:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v69, int32(1), int32(4047), int32(0))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L18
	} else {
		goto L31
	}
L31:
	;
	goto L14
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 36, 4)))
	if v153&int32(1) == int32(0) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
	mBase = m.M
	v2143 = m.ExcPending
	if v2143 != 0 {
		goto L7
	} else {
		goto L525
	}
L35:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1352, 4))) = v211
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 108, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v216 = F__Z10trx_createv(m)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L7
	} else {
		goto L64
	}
L36:
	;
	v159 = v153 & int32(16318)
	if v159 != int32(12288) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L38
L38:
	;
	v169 = int32(base.Ui32(v153)>>(uint(int32(1))%32)) & int32(15)
	if v169 != 0 {
		goto L43
	} else {
		goto L44
	}
L39:
	;
	v163 = v159
	goto L41
L40:
	;
	v163 = int32(0)
	goto L41
L41:
	;
	if v163 != 0 {
		goto L34
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1320, 4))) = int32(4)
	goto L35
L43:
	;
	if v153&int32(32) == int32(0) {
		goto L34
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v185 = int32(base.Ui32(v153)>>(uint(int32(8))%32)) & int32(15)
	if base.Ui32(int32(9)) <= base.Ui32(v185-int32(1)) {
		goto L51
	} else {
		goto L52
	}
L46:
	;
	if base.Ui32(int32(5)) < base.Ui32(v169) {
		goto L34
	} else {
		goto L47
	}
L47:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	if base.Ui32(v177) < base.Ui32(v169) {
		goto L34
	} else {
		goto L48
	}
L48:
	;
	if base.Ui32(int32(14)) < base.Ui32(v177) {
		goto L34
	} else {
		goto L49
	}
L49:
	;
	goto L45
L50:
	;
	if v153&int32(32) != 0 {
		goto L58
	} else {
		goto L59
	}
L51:
	;
	if v185 != 0 {
		goto L34
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	if v153&int32(128) == int32(0) {
		goto L34
	} else {
		goto L56
	}
L54:
	;
	if v153&int32(128) == int32(0) {
		goto L50
	} else {
		goto L55
	}
L55:
	;
	goto L34
L56:
	;
	if v169 != 0 {
		goto L34
	} else {
		goto L57
	}
L57:
	;
	goto L50
L58:
	;
	if v153&int32(30) != 0 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1320, 4))) = int32(5)
	goto L35
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1320, 4))) = int32(3)
	goto L35
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1320, 4))) = int32(2)
	goto L35
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1464, 4))) = v215
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755724, 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755744, 0, 4)))
	v223 = m.T0[v222].(func(*base.Module, int32, int32) int32)(m, v215, v220)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L7
	} else {
		goto L65
	}
L65:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1432, 1))))
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 1904, 8)))
	if v230&int64(67108864) == int64(0) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v235 = int32(8)
	goto L68
L67:
	;
	v235 = int32(0)
	goto L68
L68:
	;
	v236 = v225&int32(-9) | v235
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1432, 1))) = uint8(v236)
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 1904, 8)))
	if v242&int64(134217728) == int64(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v247 = int32(16)
	goto L71
L70:
	;
	v247 = int32(0)
	goto L71
L71:
	;
	v248 = v236&int32(239) | v247
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1432, 1))) = uint8(v248)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756564, 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756572, 0, 4)))
	v254 = m.T0[v253].(func(*base.Module, int32, int32) int32)(m, v215, v251)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L7
	} else {
		goto L72
	}
L72:
	;
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1432, 1))))
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
	v264 = v256&int32(251) | v259<<(uint(int32(2))%32)&int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1432, 1))) = uint8(v264)
	F__Z21trx_start_for_ddl_lowP5trx_t(m, v216)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L7
	} else {
		goto L73
	}
L73:
	;
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 37, 1))))
	if v268&int32(64) != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if v459 == int32(0) {
		goto L516
	} else {
		goto L517
	}
L75:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1304, 4)))
	v272 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1304, 4))) = v271 | v272
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 116, 4))) = v216
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1160, 1))) = uint8(v272)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 644, 4))) = int32(0)
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755780, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 124, 4))) = v281
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 120, 4))) = v283
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 4))) = v285
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 128, 4))) = v20 + int32(1176)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 48, 4)))
	goto L78
L76:
	;
	goto L77
L77:
	;
	v499 = int32(0)
	v502 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v499, int32(1000), v499)
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L7
	} else {
		goto L130
	}
L78:
	;
	v293 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 132, 1))) = uint8(v293)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 648, 1))) = uint8(v293)
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(3528))), 1, 1))))
	v299 = v297 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1172, 1))) = uint8(v299)
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 588, 4)))
	if base.Ui32(int32(1017)) < base.Ui32(v303) {
		v402 = int32(185)
		goto L80
	} else {
		goto L81
	}
L79:
	;
	F__Z24btr_drop_temporary_tableP5trx_tRK12dict_table_t(m, v216, v82)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L7
	} else {
		goto L98
	}
L80:
	;
	v413 = F__Z22trx_rollback_for_mysqlP5trx_t(m, v216)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L7
	} else {
		goto L96
	}
L81:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 644, 4)))
	if v306 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v386 = F__ZL16check_trx_existsP3THD(m, v285)
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L7
	} else {
		goto L93
	}
L83:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 112, 4)))
	v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16880336, 0, 8)))
	v321 = v309 + int32(56)
	v323 = v306
	goto L84
L84:
	;
	v336 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 8)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 4, 4)))
	v345 = m.T0[v344].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v336), base.I32_wrap_i64(int64(base.Ui64(v336)>>(uint(int64(32))%64))), base.I32_wrap_i64(v313), base.I32_wrap_i64(int64(base.Ui64(v313)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L7
	} else {
		goto L86
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = int32(8720635)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v285, int32(1), int32(1280), int32(8829371), v20+int32(32))
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L7
	} else {
		goto L91
	}
L86:
	;
	if v345 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v350 = v323 - int32(1)
	if v350 != 0 {
		v321 = v321 + int32(120)
		v323 = v350
		goto L84
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	goto L85
L90:
	;
	goto L82
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = int32(8720635)
	F_my_error(m, int32(1280), int32(0), v20+int32(16))
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L7
	} else {
		goto L92
	}
L92:
	;
	v402 = int32(124)
	goto L80
L93:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
	v392 = F__ZN19create_table_info_t20prepare_create_tableEPKcb(m, v20+int32(112), v390, int32(0))
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L7
	} else {
		goto L94
	}
L94:
	;
	if v392 == int32(0) {
		goto L79
	} else {
		goto L95
	}
L95:
	;
	v402 = v392
	goto L80
L96:
	;
	F__ZN5trx_t4freeEv(m, v216)
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L7
	} else {
		goto L97
	}
L97:
	;
	v2151 = v402
	goto L13
L98:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 4, 4))) = int32(0)
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	F__Z17row_prebuilt_freeP14row_prebuilt_t(m, v422)
	mBase = m.M
	v424 = m.ExcPending
	if v424 != 0 {
		goto L7
	} else {
		goto L99
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4))) = int32(0)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1588, 4)))
	F_my_free(m, v427)
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L7
	} else {
		goto L100
	}
L100:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1588, 8))) = int64(0)
	goto L101
L101:
	;
	v434 = int32(0)
	v438 = base.AtomicRmwCmpxchg32(m, int32(18741824), v434, v434, int32(2147483647))
	goto L105
L102:
	;
	if v438 != 0 {
		goto L108
	} else {
		goto L109
	}
L104:
	;
	goto L102
L105:
	;
	goto L107
L107:
	;
	goto L104
L108:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L7
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	v445 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1439, 1))) = uint8(v445)
	v449 = base.AtomicRmwSub32(m, v82, int32(352), v445)
	F__ZN10dict_sys_t6removeEP12dict_table_tbb(m, v82, int32(0), v445)
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L7
	} else {
		goto L112
	}
L111:
	;
	goto L110
L112:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v459 = F__ZN11ha_innobase6createEPKcP5TABLEP14HA_CREATE_INFObP5trx_t(m, l0, v454, v455, v20+int32(1176), int32(1), v216)
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L7
	} else {
		goto L113
	}
L113:
	;
	v461 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1439, 1))) = uint8(v461)
	goto L114
L114:
	;
	v463 = int32(18741824)
	goto L118
L117:
	;
	goto L74
L118:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v475 = int32(1)
	v479 = v474 & int32(2147483647)
	if v479 != v475 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	if v486 != 0 {
		goto L127
	} else {
		goto L128
	}
L120:
	;
	v482 = v474 - v475
	goto L122
L121:
	;
	v482 = int32(0)
	goto L122
L122:
	;
	if v479 != int32(2147483647) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v486 = v482
	goto L125
L124:
	;
	v486 = int32(0)
	goto L125
L125:
	;
	v488 = base.AtomicRmwCmpxchg32(m, v463, int32(0), v474, v486)
	if v488 != v474 {
		goto L118
	} else {
		goto L126
	}
L126:
	;
	goto L119
L127:
	;
	goto L117
L128:
	;
	v490 = int32(0)
	if base.B2i32(v473 == v490)&base.B2i32(v490 <= v474) != 0 {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	F___wasilibc_futex_wake_wasix(m, v463, v479)
	mBase = m.M
	goto L127
L130:
	;
	if v502 != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 8, 4))) = v502
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 4, 4))) = v502
	goto L133
L132:
	;
	goto L133
L133:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 28, 4)))
	if v512 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v518
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v515, int32(1), int32(1814), v20)
	mBase = m.M
	v523 = m.ExcPending
	if v523 != 0 {
		goto L7
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	F__Z31dict_get_and_save_data_dir_pathP12dict_table_t(m, v82)
	mBase = m.M
	v526 = m.ExcPending
	if v526 != 0 {
		goto L7
	} else {
		goto L138
	}
L137:
	;
	goto L136
L138:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1236, 4))) = v527
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
	v530 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8)))
	v531 = F__Z35dict_mem_create_temporary_tablenameP16mem_block_info_tPKcy(m, v502, v529, v530)
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L7
	} else {
		goto L139
	}
L139:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
	v534 = F_strlen(m, v533)
	mBase = m.M
	v536 = v534 + int32(1)
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 8, 4)))
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537+int32(24))), 0, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537+int32(36))), 0, 4)))
	v547 = v534&int32(-8) + int32(8)
	v548 = v543 + v547
	if base.Ui32(v540) < base.Ui32(v548) {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	if v536 != 0 {
		goto L146
	} else {
		goto L147
	}
L141:
	;
	v551 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v502, v536)
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L7
	} else {
		goto L144
	}
L142:
	;
	v559 = v537
	v560 = v548
	v561 = v543
	goto L143
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559+int32(36))), 0, 4))) = v560
	v569 = v559 + v561
	goto L140
L144:
	;
	if v551 == int32(0) {
		v569 = int32(0)
		goto L140
	} else {
		goto L145
	}
L145:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+int32(36))), 0, 4)))
	v559 = v551
	v560 = v557 + v547
	v561 = v557
	goto L143
L146:
	;
	base.MemoryCopy(m, v569, v533, v536)
	goto L148
L147:
	;
	goto L148
L148:
	;
	v571 = int32(0)
	v572 = F__Z19lock_table_childrenP12dict_table_tP5trx_t(m, v82, v216)
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L7
	} else {
		goto L152
	}
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 76, 8))) = int64(0)
	goto L345
L150:
	;
	v1356 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 4))) = v1356
	v1358, v1358__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v20, int32(88), v1358, v1358__h)
	v1362 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(216), 4)))))
	if v1362&int32(2) == v1356 {
		goto L328
	} else {
		goto L329
	}
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 4))) = int32(0)
	v1352, v1352__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v20, int32(88), v1352, v1352__h)
	v1407 = v1346
	v1410 = v1349
	v1411 = int32(1)
	goto L149
L152:
	;
	if v572 != 0 {
		v1346 = v572
		v1349 = v571
		goto L151
	} else {
		goto L153
	}
L153:
	;
	v576 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v82, v216, int32(3), int32(0))
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L7
	} else {
		goto L154
	}
L154:
	;
	if v576 != 0 {
		v1346 = v576
		v1349 = v571
		goto L151
	} else {
		goto L155
	}
L155:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 36, 4)))
	v580 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	v582 = v578 & int32(98304)
	if v582 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	v626 = base.B2i32(v582 != int32(0))
	v628 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v628) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L172
	}
L157:
	;
	if base.Ui32(v580) < base.Ui32(int32(2)) {
		goto L156
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	F__Z25fts_optimize_remove_tableP12dict_table_t(m, v82)
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L7
	} else {
		goto L168
	}
L160:
	;
	v588 = m.G0
	v590 = v588 - int32(16)
	m.G0 = v590
	v593 = int32(1)
	v595 = base.AtomicRmwAdd32(m, int32(27587008), int32(80), v593)
	v598 = base.AtomicLoad32_8u(m, int32(27587083), int32(0))
	if v598 == v593 {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	goto L156
L162:
	;
	goto L165
L163:
	;
	goto L164
L164:
	;
	m.G0 = v590 + int32(16)
	goto L161
L165:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 8))) = int64(1000000000)
	F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE(m, v590+int32(8))
	mBase = m.M
	v609 = base.AtomicLoad32_8u(m, int32(27587083), int32(0))
	if v609 != 0 {
		goto L165
	} else {
		goto L167
	}
L166:
	;
	goto L164
L167:
	;
	goto L166
L168:
	;
	F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb(m, v82, int32(0))
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L7
	} else {
		goto L169
	}
L169:
	;
	v619 = F__Z15fts_lock_tablesP5trx_tRK12dict_table_t(m, v216, v82)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L7
	} else {
		goto L170
	}
L170:
	;
	if v619 == int32(0) {
		goto L156
	} else {
		goto L171
	}
L171:
	;
	v1346 = v619
	v1349 = int32(1)
	goto L151
L172:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 8))) = int64(50000000)
	v639 = m.G0
	v641 = v639 - int32(16)
	m.G0 = v641
	v643 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(112))), 0, 8)))
	if v643 <= int64(0) {
		goto L174
	} else {
		goto L175
	}
L173:
	;
	v679 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v679) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L183
	}
L174:
	;
	m.G0 = v641 + int32(16)
	goto L173
L175:
	;
	v647 = base.I64_div_u_s(v643, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 8))) = v647
	v651 = v647*int64(3294967296) + v643
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 8, 4))) = uint32(v651)
	v653 = m.G1
	goto L176
L176:
	;
	v659 = F_clock_nanosleep(m, v641)
	mBase = m.M
	if v659 != 0 {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	goto L174
L178:
	;
	v660 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 0, 4))) = v659
	v664 = int32(-1)
	goto L180
L179:
	;
	v664 = int32(0)
	goto L180
L180:
	;
	if v664 != int32(-1) {
		goto L174
	} else {
		goto L181
	}
L181:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 4)))
	if v667 == int32(27) {
		goto L176
	} else {
		goto L182
	}
L182:
	;
	goto L177
L183:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 8))) = int64(50000000)
	v690 = m.G0
	v692 = v690 - int32(16)
	m.G0 = v692
	v694 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(112))), 0, 8)))
	if v694 <= int64(0) {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	v730 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v730) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L194
	}
L185:
	;
	m.G0 = v692 + int32(16)
	goto L184
L186:
	;
	v698 = base.I64_div_u_s(v694, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 8))) = v698
	v702 = v698*int64(3294967296) + v694
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 8, 4))) = uint32(v702)
	v704 = m.G1
	goto L187
L187:
	;
	v710 = F_clock_nanosleep(m, v692)
	mBase = m.M
	if v710 != 0 {
		goto L189
	} else {
		goto L190
	}
L188:
	;
	goto L185
L189:
	;
	v711 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4))) = v710
	v715 = int32(-1)
	goto L191
L190:
	;
	v715 = int32(0)
	goto L191
L191:
	;
	if v715 != int32(-1) {
		goto L185
	} else {
		goto L192
	}
L192:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 0, 4)))
	if v718 == int32(27) {
		goto L187
	} else {
		goto L193
	}
L193:
	;
	goto L188
L194:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 8))) = int64(50000000)
	v741 = m.G0
	v743 = v741 - int32(16)
	m.G0 = v743
	v745 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(112))), 0, 8)))
	if v745 <= int64(0) {
		goto L196
	} else {
		goto L197
	}
L195:
	;
	v781 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v781) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L205
	}
L196:
	;
	m.G0 = v743 + int32(16)
	goto L195
L197:
	;
	v749 = base.I64_div_u_s(v745, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 0, 8))) = v749
	v753 = v749*int64(3294967296) + v745
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 8, 4))) = uint32(v753)
	v755 = m.G1
	goto L198
L198:
	;
	v761 = F_clock_nanosleep(m, v743)
	mBase = m.M
	if v761 != 0 {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	goto L196
L200:
	;
	v762 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 0, 4))) = v761
	v766 = int32(-1)
	goto L202
L201:
	;
	v766 = int32(0)
	goto L202
L202:
	;
	if v766 != int32(-1) {
		goto L196
	} else {
		goto L203
	}
L203:
	;
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 0, 4)))
	if v769 == int32(27) {
		goto L198
	} else {
		goto L204
	}
L204:
	;
	goto L199
L205:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 8))) = int64(50000000)
	v792 = m.G0
	v794 = v792 - int32(16)
	m.G0 = v794
	v796 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(112))), 0, 8)))
	if v796 <= int64(0) {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	v832 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v832) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L216
	}
L207:
	;
	m.G0 = v794 + int32(16)
	goto L206
L208:
	;
	v800 = base.I64_div_u_s(v796, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 8))) = v800
	v804 = v800*int64(3294967296) + v796
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 8, 4))) = uint32(v804)
	v806 = m.G1
	goto L209
L209:
	;
	v812 = F_clock_nanosleep(m, v794)
	mBase = m.M
	if v812 != 0 {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	goto L207
L211:
	;
	v813 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 0, 4))) = v812
	v817 = int32(-1)
	goto L213
L212:
	;
	v817 = int32(0)
	goto L213
L213:
	;
	if v817 != int32(-1) {
		goto L207
	} else {
		goto L214
	}
L214:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	if v820 == int32(27) {
		goto L209
	} else {
		goto L215
	}
L215:
	;
	goto L210
L216:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 8))) = int64(50000000)
	v843 = m.G0
	v845 = v843 - int32(16)
	m.G0 = v845
	v847 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(112))), 0, 8)))
	if v847 <= int64(0) {
		goto L218
	} else {
		goto L219
	}
L217:
	;
	v883 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v883) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L227
	}
L218:
	;
	m.G0 = v845 + int32(16)
	goto L217
L219:
	;
	v851 = base.I64_div_u_s(v847, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845)), 0, 8))) = v851
	v855 = v851*int64(3294967296) + v847
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845)), 8, 4))) = uint32(v855)
	v857 = m.G1
	goto L220
L220:
	;
	v863 = F_clock_nanosleep(m, v845)
	mBase = m.M
	if v863 != 0 {
		goto L222
	} else {
		goto L223
	}
L221:
	;
	goto L218
L222:
	;
	v864 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 0, 4))) = v863
	v868 = int32(-1)
	goto L224
L223:
	;
	v868 = int32(0)
	goto L224
L224:
	;
	if v868 != int32(-1) {
		goto L218
	} else {
		goto L225
	}
L225:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4)))
	if v871 == int32(27) {
		goto L220
	} else {
		goto L226
	}
L226:
	;
	goto L221
L227:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 8))) = int64(50000000)
	v894 = m.G0
	v896 = v894 - int32(16)
	m.G0 = v896
	v898 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(112))), 0, 8)))
	if v898 <= int64(0) {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	v934 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v934) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L238
	}
L229:
	;
	m.G0 = v896 + int32(16)
	goto L228
L230:
	;
	v902 = base.I64_div_u_s(v898, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 0, 8))) = v902
	v906 = v902*int64(3294967296) + v898
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 8, 4))) = uint32(v906)
	v908 = m.G1
	goto L231
L231:
	;
	v914 = F_clock_nanosleep(m, v896)
	mBase = m.M
	if v914 != 0 {
		goto L233
	} else {
		goto L234
	}
L232:
	;
	goto L229
L233:
	;
	v915 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 0, 4))) = v914
	v919 = int32(-1)
	goto L235
L234:
	;
	v919 = int32(0)
	goto L235
L235:
	;
	if v919 != int32(-1) {
		goto L229
	} else {
		goto L236
	}
L236:
	;
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 0, 4)))
	if v922 == int32(27) {
		goto L231
	} else {
		goto L237
	}
L237:
	;
	goto L232
L238:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 8))) = int64(50000000)
	v945 = m.G0
	v947 = v945 - int32(16)
	m.G0 = v947
	v949 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(112))), 0, 8)))
	if v949 <= int64(0) {
		goto L240
	} else {
		goto L241
	}
L239:
	;
	v985 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v985) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L249
	}
L240:
	;
	m.G0 = v947 + int32(16)
	goto L239
L241:
	;
	v953 = base.I64_div_u_s(v949, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 0, 8))) = v953
	v957 = v953*int64(3294967296) + v949
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 8, 4))) = uint32(v957)
	v959 = m.G1
	goto L242
L242:
	;
	v965 = F_clock_nanosleep(m, v947)
	mBase = m.M
	if v965 != 0 {
		goto L244
	} else {
		goto L245
	}
L243:
	;
	goto L240
L244:
	;
	v966 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 0, 4))) = v965
	v970 = int32(-1)
	goto L246
L245:
	;
	v970 = int32(0)
	goto L246
L246:
	;
	if v970 != int32(-1) {
		goto L240
	} else {
		goto L247
	}
L247:
	;
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 0, 4)))
	if v973 == int32(27) {
		goto L242
	} else {
		goto L248
	}
L248:
	;
	goto L243
L249:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 8))) = int64(50000000)
	v996 = m.G0
	v998 = v996 - int32(16)
	m.G0 = v998
	v1000 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(112))), 0, 8)))
	if v1000 <= int64(0) {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	v1036 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v1036) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L260
	}
L251:
	;
	m.G0 = v998 + int32(16)
	goto L250
L252:
	;
	v1004 = base.I64_div_u_s(v1000, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 0, 8))) = v1004
	v1008 = v1004*int64(3294967296) + v1000
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 8, 4))) = uint32(v1008)
	v1010 = m.G1
	goto L253
L253:
	;
	v1016 = F_clock_nanosleep(m, v998)
	mBase = m.M
	if v1016 != 0 {
		goto L255
	} else {
		goto L256
	}
L254:
	;
	goto L251
L255:
	;
	v1017 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 4))) = v1016
	v1021 = int32(-1)
	goto L257
L256:
	;
	v1021 = int32(0)
	goto L257
L257:
	;
	if v1021 != int32(-1) {
		goto L251
	} else {
		goto L258
	}
L258:
	;
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 0, 4)))
	if v1024 == int32(27) {
		goto L253
	} else {
		goto L259
	}
L259:
	;
	goto L254
L260:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 8))) = int64(50000000)
	v1047 = m.G0
	v1049 = v1047 - int32(16)
	m.G0 = v1049
	v1051 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(112))), 0, 8)))
	if v1051 <= int64(0) {
		goto L262
	} else {
		goto L263
	}
L261:
	;
	v1087 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v1087) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L271
	}
L262:
	;
	m.G0 = v1049 + int32(16)
	goto L261
L263:
	;
	v1055 = base.I64_div_u_s(v1051, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 0, 8))) = v1055
	v1059 = v1055*int64(3294967296) + v1051
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 8, 4))) = uint32(v1059)
	v1061 = m.G1
	goto L264
L264:
	;
	v1067 = F_clock_nanosleep(m, v1049)
	mBase = m.M
	if v1067 != 0 {
		goto L266
	} else {
		goto L267
	}
L265:
	;
	goto L262
L266:
	;
	v1068 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 0, 4))) = v1067
	v1072 = int32(-1)
	goto L268
L267:
	;
	v1072 = int32(0)
	goto L268
L268:
	;
	if v1072 != int32(-1) {
		goto L262
	} else {
		goto L269
	}
L269:
	;
	v1075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 0, 4)))
	if v1075 == int32(27) {
		goto L264
	} else {
		goto L270
	}
L270:
	;
	goto L265
L271:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 8))) = int64(50000000)
	v1098 = m.G0
	v1100 = v1098 - int32(16)
	m.G0 = v1100
	v1102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(112))), 0, 8)))
	if v1102 <= int64(0) {
		goto L273
	} else {
		goto L274
	}
L272:
	;
	v1138 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v1138) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L282
	}
L273:
	;
	m.G0 = v1100 + int32(16)
	goto L272
L274:
	;
	v1106 = base.I64_div_u_s(v1102, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 0, 8))) = v1106
	v1110 = v1106*int64(3294967296) + v1102
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 8, 4))) = uint32(v1110)
	v1112 = m.G1
	goto L275
L275:
	;
	v1118 = F_clock_nanosleep(m, v1100)
	mBase = m.M
	if v1118 != 0 {
		goto L277
	} else {
		goto L278
	}
L276:
	;
	goto L273
L277:
	;
	v1119 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 0, 4))) = v1118
	v1123 = int32(-1)
	goto L279
L278:
	;
	v1123 = int32(0)
	goto L279
L279:
	;
	if v1123 != int32(-1) {
		goto L273
	} else {
		goto L280
	}
L280:
	;
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 0, 4)))
	if v1126 == int32(27) {
		goto L275
	} else {
		goto L281
	}
L281:
	;
	goto L276
L282:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 8))) = int64(50000000)
	v1149 = m.G0
	v1151 = v1149 - int32(16)
	m.G0 = v1151
	v1153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(112))), 0, 8)))
	if v1153 <= int64(0) {
		goto L284
	} else {
		goto L285
	}
L283:
	;
	v1189 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v1189) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L293
	}
L284:
	;
	m.G0 = v1151 + int32(16)
	goto L283
L285:
	;
	v1157 = base.I64_div_u_s(v1153, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 0, 8))) = v1157
	v1161 = v1157*int64(3294967296) + v1153
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 8, 4))) = uint32(v1161)
	v1163 = m.G1
	goto L286
L286:
	;
	v1169 = F_clock_nanosleep(m, v1151)
	mBase = m.M
	if v1169 != 0 {
		goto L288
	} else {
		goto L289
	}
L287:
	;
	goto L284
L288:
	;
	v1170 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 0, 4))) = v1169
	v1174 = int32(-1)
	goto L290
L289:
	;
	v1174 = int32(0)
	goto L290
L290:
	;
	if v1174 != int32(-1) {
		goto L284
	} else {
		goto L291
	}
L291:
	;
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1163)), 0, 4)))
	if v1177 == int32(27) {
		goto L286
	} else {
		goto L292
	}
L292:
	;
	goto L287
L293:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 8))) = int64(50000000)
	v1200 = m.G0
	v1202 = v1200 - int32(16)
	m.G0 = v1202
	v1204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(112))), 0, 8)))
	if v1204 <= int64(0) {
		goto L295
	} else {
		goto L296
	}
L294:
	;
	v1240 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v1240) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L304
	}
L295:
	;
	m.G0 = v1202 + int32(16)
	goto L294
L296:
	;
	v1208 = base.I64_div_u_s(v1204, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 0, 8))) = v1208
	v1212 = v1208*int64(3294967296) + v1204
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 8, 4))) = uint32(v1212)
	v1214 = m.G1
	goto L297
L297:
	;
	v1220 = F_clock_nanosleep(m, v1202)
	mBase = m.M
	if v1220 != 0 {
		goto L299
	} else {
		goto L300
	}
L298:
	;
	goto L295
L299:
	;
	v1221 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 0, 4))) = v1220
	v1225 = int32(-1)
	goto L301
L300:
	;
	v1225 = int32(0)
	goto L301
L301:
	;
	if v1225 != int32(-1) {
		goto L295
	} else {
		goto L302
	}
L302:
	;
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 0, 4)))
	if v1228 == int32(27) {
		goto L297
	} else {
		goto L303
	}
L303:
	;
	goto L298
L304:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 8))) = int64(50000000)
	v1251 = m.G0
	v1253 = v1251 - int32(16)
	m.G0 = v1253
	v1255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(112))), 0, 8)))
	if v1255 <= int64(0) {
		goto L306
	} else {
		goto L307
	}
L305:
	;
	v1291 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v1291) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L315
	}
L306:
	;
	m.G0 = v1253 + int32(16)
	goto L305
L307:
	;
	v1259 = base.I64_div_u_s(v1255, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1253)), 0, 8))) = v1259
	v1263 = v1259*int64(3294967296) + v1255
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1253)), 8, 4))) = uint32(v1263)
	v1265 = m.G1
	goto L308
L308:
	;
	v1271 = F_clock_nanosleep(m, v1253)
	mBase = m.M
	if v1271 != 0 {
		goto L310
	} else {
		goto L311
	}
L309:
	;
	goto L306
L310:
	;
	v1272 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1272)), 0, 4))) = v1271
	v1276 = int32(-1)
	goto L312
L311:
	;
	v1276 = int32(0)
	goto L312
L312:
	;
	if v1276 != int32(-1) {
		goto L306
	} else {
		goto L313
	}
L313:
	;
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 0, 4)))
	if v1279 == int32(27) {
		goto L308
	} else {
		goto L314
	}
L314:
	;
	goto L309
L315:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 8))) = int64(50000000)
	v1302 = m.G0
	v1304 = v1302 - int32(16)
	m.G0 = v1304
	v1306 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(112))), 0, 8)))
	if v1306 <= int64(0) {
		goto L317
	} else {
		goto L318
	}
L316:
	;
	v1342 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(352), 4)))))
	if base.Ui32(v1342) < base.Ui32(int32(2)) {
		goto L150
	} else {
		goto L326
	}
L317:
	;
	m.G0 = v1304 + int32(16)
	goto L316
L318:
	;
	v1310 = base.I64_div_u_s(v1306, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 0, 8))) = v1310
	v1314 = v1310*int64(3294967296) + v1306
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 8, 4))) = uint32(v1314)
	v1316 = m.G1
	goto L319
L319:
	;
	v1322 = F_clock_nanosleep(m, v1304)
	mBase = m.M
	if v1322 != 0 {
		goto L321
	} else {
		goto L322
	}
L320:
	;
	goto L317
L321:
	;
	v1323 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 0, 4))) = v1322
	v1327 = int32(-1)
	goto L323
L322:
	;
	v1327 = int32(0)
	goto L323
L323:
	;
	if v1327 != int32(-1) {
		goto L317
	} else {
		goto L324
	}
L324:
	;
	v1330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316)), 0, 4)))
	if v1330 == int32(27) {
		goto L319
	} else {
		goto L325
	}
L325:
	;
	goto L320
L326:
	;
	v1346 = int32(33)
	v1349 = v626
	goto L151
L327:
	;
	v1405 = F__Z15lock_sys_tablesP5trx_t(m, v216)
	mBase = m.M
	v1406 = m.ExcPending
	if v1406 != 0 {
		goto L7
	} else {
		goto L344
	}
L328:
	;
	v1367 = int32(1)
	if v1362&int32(4) != 0 {
		v1404 = v1367
		goto L327
	} else {
		goto L331
	}
L329:
	;
	goto L330
L330:
	;
	v1375 = int32(1)
	v1376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
	v1378 = F_strcmp(m, v1376, int32(8464872))
	mBase = m.M
	if v1378 == int32(0) {
		goto L334
	} else {
		goto L335
	}
L331:
	;
	v1371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744924, 0, 1))))
	if v1371 == int32(0) {
		v1404 = v1367
		goto L327
	} else {
		goto L332
	}
L332:
	;
	goto L330
L333:
	;
	if v1386 != 0 {
		v1404 = v1375
		goto L327
	} else {
		goto L337
	}
L334:
	;
	v1386 = int32(1)
	goto L333
L335:
	;
	goto L336
L336:
	;
	v1383 = F_strcmp(m, v1376, int32(8464794))
	mBase = m.M
	v1386 = base.B2i32(v1383 == int32(0))
	goto L333
L337:
	;
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v1390 = F__ZN10dict_stats4openEP3THD(m, v20+int32(88), v1389)
	mBase = m.M
	v1391 = m.ExcPending
	if v1391 != 0 {
		goto L7
	} else {
		goto L338
	}
L338:
	;
	if v1390 != 0 {
		v1404 = v1375
		goto L327
	} else {
		goto L339
	}
L339:
	;
	v1392 = int32(0)
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 100, 4)))
	v1396 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v1393, v216, int32(3), v1392)
	mBase = m.M
	v1397 = m.ExcPending
	if v1397 != 0 {
		goto L7
	} else {
		goto L340
	}
L340:
	;
	if v1396 != 0 {
		v1407 = v1396
		v1410 = v626
		v1411 = v1392
		goto L149
	} else {
		goto L341
	}
L341:
	;
	v1398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 4)))
	v1401 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v1398, v216, int32(3), int32(0))
	mBase = m.M
	v1402 = m.ExcPending
	if v1402 != 0 {
		goto L7
	} else {
		goto L342
	}
L342:
	;
	if v1401 != 0 {
		v1407 = v1401
		v1410 = v626
		v1411 = v1392
		goto L149
	} else {
		goto L343
	}
L343:
	;
	v1404 = v1392
	goto L327
L344:
	;
	v1407 = v1405
	v1410 = v626
	v1411 = v1404
	goto L149
L345:
	;
	v1418 = int32(0)
	v1422 = base.AtomicRmwCmpxchg32(m, int32(18741824), v1418, v1418, int32(2147483647))
	goto L349
L346:
	;
	if v1422 != 0 {
		goto L352
	} else {
		goto L353
	}
L348:
	;
	goto L346
L349:
	;
	goto L351
L351:
	;
	goto L348
L352:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v1428 = m.ExcPending
	if v1428 != 0 {
		goto L7
	} else {
		goto L355
	}
L353:
	;
	goto L354
L354:
	;
	v1429 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1439, 1))) = uint8(v1429)
	goto L356
L355:
	;
	goto L354
L356:
	;
	if v1407 != 0 {
		v1437 = v1407
		goto L359
	} else {
		goto L360
	}
L357:
	;
	v2097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 76, 4)))
	if v2097 == int32(0) {
		v2151 = v1995
		goto L13
	} else {
		goto L511
	}
L358:
	;
	v2077 = int32(m.ExcTag)
	v2078 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	v2081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 76, 4)))
	if v2081 != 0 {
		goto L504
	} else {
		goto L505
	}
L359:
	;
	v1438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 36, 4)))
	v1441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v1442 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v1437, v1438&int32(16383), v1441)
	mBase = m.M
	v1443 = m.ExcPending
	if v1443 != 0 {
		goto L358
	} else {
		goto L364
	}
L360:
	;
	v1431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
	v1433 = F__ZL21innobase_rename_tableP5trx_tPKcS2_9rename_fk(m, v216, v1431, v531, int32(1))
	mBase = m.M
	v1434 = m.ExcPending
	if v1434 != 0 {
		goto L358
	} else {
		goto L361
	}
L361:
	;
	if v1433 != 0 {
		v1437 = v1433
		goto L359
	} else {
		goto L362
	}
L362:
	;
	v1435 = F__ZN5trx_t10drop_tableERK12dict_table_t(m, v216, v82)
	mBase = m.M
	v1436 = m.ExcPending
	if v1436 != 0 {
		goto L358
	} else {
		goto L363
	}
L363:
	;
	v1437 = v1435
	goto L359
L364:
	;
	v1445 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v82, int32(376), 8)))))
	if v1442 != 0 {
		goto L367
	} else {
		goto L368
	}
L365:
	;
	v1898 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1439, 1))) = uint8(v1898)
	goto L452
L366:
	;
	v1880 = base.AtomicRmwSub32(m, int32(80), int32(27587008), int32(1))
	v1887 = v1866
	goto L365
L367:
	;
	v1446 = F__Z22trx_rollback_for_mysqlP5trx_t(m, v216)
	mBase = m.M
	v1447 = m.ExcPending
	if v1447 != 0 {
		goto L358
	} else {
		goto L370
	}
L368:
	;
	goto L369
L369:
	;
	v1452 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 160, 8)))
	v1455 = base.AtomicRmwSub32(m, v82, int32(352), int32(1))
	v1456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1456)), 4, 4))) = int32(0)
	v1459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 28, 4)))
	v1464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v1467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	v1470 = F__ZN11ha_innobase6createEPKcP5TABLEP14HA_CREATE_INFObP5trx_t(m, l0, v569, v1459, v20+int32(1176), base.B2i32(v1462 != v1464)&base.B2i32(v1462 != v1467), v216)
	mBase = m.M
	v1471 = m.ExcPending
	if v1471 != 0 {
		goto L358
	} else {
		goto L374
	}
L370:
	;
	if v1410 == int32(0) {
		v1887 = v1442
		goto L365
	} else {
		goto L371
	}
L371:
	;
	F__Z22fts_optimize_add_tableP12dict_table_t(m, v82)
	mBase = m.M
	v1451 = m.ExcPending
	if v1451 != 0 {
		goto L358
	} else {
		goto L372
	}
L372:
	;
	v1866 = v1442
	goto L366
L373:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 8))) = int64(0)
	v1504, v1504__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v20, int32(48), v1504, v1504__h)
	goto L382
L374:
	;
	if v1470 == int32(0) {
		goto L375
	} else {
		goto L376
	}
L375:
	;
	F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE(m, v216, v20+int32(76))
	mBase = m.M
	v1477 = m.ExcPending
	if v1477 != 0 {
		goto L358
	} else {
		goto L378
	}
L376:
	;
	goto L377
L377:
	;
	v1490 = F__Z22trx_rollback_for_mysqlP5trx_t(m, v216)
	mBase = m.M
	v1491 = m.ExcPending
	if v1491 != 0 {
		goto L358
	} else {
		goto L380
	}
L378:
	;
	v1478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1478)), 4, 4)))
	v1482 = base.AtomicRmwAdd32(m, v1479, int32(352), int32(1))
	v1483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1483)), 4, 4)))
	v1487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F__ZN19create_table_info_t24create_table_update_dictEP12dict_table_tP5trx_tRK14HA_CREATE_INFORK5TABLE(m, v1484, v216, v20+int32(1176), v1487)
	mBase = m.M
	v1489 = m.ExcPending
	if v1489 != 0 {
		goto L358
	} else {
		goto L379
	}
L379:
	;
	goto L373
L380:
	;
	v1492 = int32(1)
	v1494 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v569, v1492, v1492)
	mBase = m.M
	v1495 = m.ExcPending
	if v1495 != 0 {
		goto L358
	} else {
		goto L381
	}
L381:
	;
	v1496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1496)), 4, 4))) = v1494
	v1498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1498)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1499)), 160, 8))) = v1452
	goto L373
L382:
	;
	v1508 = v20 + int32(112)
	v1509 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 688, 4))) = v1509
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 160, 4))) = v1509
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 12, 4))) = v216
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 20, 4))) = v20 + int32(144)
	v1523 = v20 + int32(276)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 176, 4))) = v1523
	v1526 = v20 + int32(284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 168, 4))) = v1526
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 164, 4))) = v1526
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 172, 4))) = v1523
	goto L385
L383:
	;
	F__ZN5mtr_tD2Ev(m, v1508)
	mBase = m.M
	v1626 = m.ExcPending
	if v1626 != 0 {
		goto L358
	} else {
		goto L410
	}
L384:
	;
	v1548 = int32(m.ExcTag)
	v1549 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	v1553 = v20 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 20, 4))) = int32(0)
	v1560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 8, 4)))
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 4, 4)))
	v1564 = (v1560 - v1561) >> (uint(int32(2)) % 32)
	if base.Ui32(int32(3)) <= base.Ui32(v1564) {
		goto L392
	} else {
		goto L393
	}
L385:
	;
	goto L386
L386:
	;
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1530)), 4, 4)))
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 12, 4)))
	v1535 = int32(1)
	v1539 = F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE(m, v1508, v1532, int32(0), int64(1), v1535, v1535, v20+int32(48))
	mBase = m.M
	v1540 = m.ExcPending
	if v1540 != 0 {
		goto L388
	} else {
		goto L389
	}
L387:
	;
	goto L383
L388:
	;
	v1541 = int32(m.ExcTag)
	v1542 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	F__ZN5mtr_tD2Ev(m, v1508)
	mBase = m.M
	v1546 = m.ExcPending
	if v1546 != 0 {
		goto L384
	} else {
		goto L390
	}
L389:
	;
	goto L387
L390:
	;
	{
		m.ExcTag = uint32(v1541)
		m.ExcVals[0] = uint64(v1542)
		m.ExcPending = 1
	}
	goto L384
L391:
	;
	{
		m.ExcTag = uint32(v1548)
		m.ExcVals[0] = uint64(v1549)
		m.ExcPending = 1
	}
	goto L358
L392:
	;
	v1568 = v1561
	goto L395
L393:
	;
	v1585 = v1561
	v1586 = v1560
	v1587 = v1564
	goto L394
L394:
	;
	switch v1587 - int32(1) {
	case 0:
		v1593 = int32(512)
		goto L399
	case 1:
		goto L400
	default:
		goto L398
	}
L395:
	;
	v1572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1568)), 0, 4)))
	F___wrap_free(m, v1572)
	mBase = m.M
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 4, 4)))
	v1576 = v1574 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 4, 4))) = v1576
	v1578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 8, 4)))
	v1580 = int32(2)
	v1581 = (v1578 - v1576) >> (uint(v1580) % 32)
	if base.Ui32(v1580) < base.Ui32(v1581) {
		v1568 = v1576
		goto L395
	} else {
		goto L397
	}
L396:
	;
	v1585 = v1576
	v1586 = v1578
	v1587 = v1581
	goto L394
L397:
	;
	goto L396
L398:
	;
	if v1585 == v1586 {
		goto L401
	} else {
		goto L402
	}
L399:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 16, 4))) = v1593
	goto L398
L400:
	;
	v1593 = int32(1024)
	goto L399
L401:
	;
	v1622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 0, 4)))
	if v1622 != 0 {
		goto L407
	} else {
		goto L408
	}
L402:
	;
	v1598 = v1585
	goto L403
L403:
	;
	v1602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1598)), 0, 4)))
	F___wrap_free(m, v1602)
	mBase = m.M
	v1605 = v1598 + int32(4)
	if v1605 != v1586 {
		v1598 = v1605
		goto L403
	} else {
		goto L405
	}
L404:
	;
	v1607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 4, 4)))
	v1608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 8, 4)))
	if v1607 == v1608 {
		goto L401
	} else {
		goto L406
	}
L405:
	;
	goto L404
L406:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 8, 4))) = v1608 + (v1607-v1608+int32(3))&int32(-4)
	goto L401
L407:
	;
	F___wrap_free(m, v1622)
	mBase = m.M
	goto L409
L408:
	;
	goto L409
L409:
	;
	goto L391
L410:
	;
	v1627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4)))
	v1628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4)))
	if v1627 == v1628 {
		v1698 = v1628
		v1704 = v1627
		goto L411
	} else {
		goto L412
	}
L411:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4))) = int32(0)
	v1717 = (v1704 - v1698) >> (uint(int32(2)) % 32)
	if base.Ui32(int32(3)) <= base.Ui32(v1717) {
		goto L421
	} else {
		goto L422
	}
L412:
	;
	v1630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4)))
	v1631 = int32(8)
	v1633 = int32(16777212)
	v1635 = v1628 + int32(base.Ui32(v1630)>>(uint(v1631)%32))&v1633
	v1636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1635)), 0, 4)))
	v1637 = int32(1023)
	v1639 = int32(2)
	v1641 = v1636 + v1630&v1637<<(uint(v1639)%32)
	v1642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4)))
	v1643 = v1642 + v1630
	v1649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1628+int32(base.Ui32(v1643)>>(uint(v1631)%32))&v1633)), 0, 4)))
	v1654 = v1649 + v1643&v1637<<(uint(v1639)%32)
	if v1641 == v1654 {
		v1698 = v1628
		v1704 = v1627
		goto L411
	} else {
		goto L413
	}
L413:
	;
	v1659 = v1641
	v1663 = v1635
	goto L414
L414:
	;
	v1673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1659)), 0, 4)))
	v1674 = F_strlen(m, v1673)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 116, 4))) = v1674
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 4))) = v1673
	v1680 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, v20+int32(112), int32(0))
	mBase = m.M
	v1681 = m.ExcPending
	if v1681 != 0 {
		goto L358
	} else {
		goto L416
	}
L415:
	;
	v1694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4)))
	v1695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4)))
	v1698 = v1695
	v1704 = v1694
	goto L411
L416:
	;
	v1683 = v1659 + int32(4)
	v1684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1663)), 0, 4)))
	if v1683-v1684 == int32(4096) {
		goto L417
	} else {
		goto L418
	}
L417:
	;
	v1688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1663)), 4, 4)))
	v1691 = v1688
	v1692 = v1663 + int32(4)
	goto L419
L418:
	;
	v1691 = v1683
	v1692 = v1663
	goto L419
L419:
	;
	if v1691 != v1654 {
		v1659 = v1691
		v1663 = v1692
		goto L414
	} else {
		goto L420
	}
L420:
	;
	goto L415
L421:
	;
	v1722 = v1698
	goto L424
L422:
	;
	v1762 = v1698
	v1763 = v1717
	v1768 = v1704
	goto L423
L423:
	;
	switch v1763 - int32(1) {
	case 0:
		v1781 = int32(512)
		goto L432
	case 1:
		goto L433
	default:
		goto L431
	}
L424:
	;
	v1737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722)), 0, 4)))
	if v1737 == int32(0) {
		goto L427
	} else {
		goto L428
	}
L425:
	;
	v1762 = v1752
	v1763 = v1757
	v1768 = v1754
	goto L423
L426:
	;
	v1750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4)))
	v1752 = v1750 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4))) = v1752
	v1754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4)))
	v1756 = int32(2)
	v1757 = (v1754 - v1752) >> (uint(v1756) % 32)
	if base.Ui32(v1756) < base.Ui32(v1757) {
		v1722 = v1752
		goto L424
	} else {
		goto L430
	}
L427:
	;
	F_dlfree(m, v1737)
	mBase = m.M
	goto L426
L428:
	;
	v1741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1741 == int32(0) {
		goto L427
	} else {
		goto L429
	}
L429:
	;
	v1745 = F_malloc_usable_size(m, v1737)
	mBase = m.M
	v1748 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1745))
	goto L427
L430:
	;
	goto L425
L431:
	;
	if v1762 == v1768 {
		goto L434
	} else {
		goto L435
	}
L432:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4))) = v1781
	goto L431
L433:
	;
	v1781 = int32(1024)
	goto L432
L434:
	;
	v1845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4)))
	if v1845 != 0 {
		goto L444
	} else {
		goto L445
	}
L435:
	;
	v1787 = v1762
	goto L436
L436:
	;
	v1802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1787)), 0, 4)))
	if v1802 == int32(0) {
		goto L439
	} else {
		goto L440
	}
L437:
	;
	v1818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4)))
	v1819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4)))
	if v1818 == v1819 {
		goto L434
	} else {
		goto L443
	}
L438:
	;
	v1816 = v1787 + int32(4)
	if v1816 != v1768 {
		v1787 = v1816
		goto L436
	} else {
		goto L442
	}
L439:
	;
	F_dlfree(m, v1802)
	mBase = m.M
	goto L438
L440:
	;
	v1806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1806 == int32(0) {
		goto L439
	} else {
		goto L441
	}
L441:
	;
	v1810 = F_malloc_usable_size(m, v1802)
	mBase = m.M
	v1813 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1810))
	goto L439
L442:
	;
	goto L437
L443:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4))) = v1819 + (v1818-v1819+int32(3))&int32(-4)
	goto L434
L444:
	;
	if v1845 == int32(0) {
		goto L448
	} else {
		goto L449
	}
L445:
	;
	goto L446
L446:
	;
	if v1410 == int32(0) {
		v1887 = v1470
		goto L365
	} else {
		goto L451
	}
L447:
	;
	goto L446
L448:
	;
	F_dlfree(m, v1845)
	mBase = m.M
	goto L447
L449:
	;
	v1849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1849 == int32(0) {
		goto L448
	} else {
		goto L450
	}
L450:
	;
	v1853 = F_malloc_usable_size(m, v1845)
	mBase = m.M
	v1856 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1853))
	goto L448
L451:
	;
	v1866 = v1470
	goto L366
L452:
	;
	v1900 = int32(18741824)
	goto L456
L453:
	;
	v1936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4)))
	v1937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 76, 4)))
	v1940 = v1937
	goto L469
L455:
	;
	goto L453
L456:
	;
	v1910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1912 = int32(1)
	v1916 = v1911 & int32(2147483647)
	if v1916 != v1912 {
		goto L458
	} else {
		goto L459
	}
L457:
	;
	if v1923 != 0 {
		goto L465
	} else {
		goto L466
	}
L458:
	;
	v1919 = v1911 - v1912
	goto L460
L459:
	;
	v1919 = int32(0)
	goto L460
L460:
	;
	if v1916 != int32(2147483647) {
		goto L461
	} else {
		goto L462
	}
L461:
	;
	v1923 = v1919
	goto L463
L462:
	;
	v1923 = int32(0)
	goto L463
L463:
	;
	v1925 = base.AtomicRmwCmpxchg32(m, v1900, int32(0), v1911, v1923)
	if v1925 != v1911 {
		goto L456
	} else {
		goto L464
	}
L464:
	;
	goto L457
L465:
	;
	goto L455
L466:
	;
	v1927 = int32(0)
	if base.B2i32(v1910 == v1927)&base.B2i32(v1927 <= v1911) != 0 {
		goto L465
	} else {
		goto L467
	}
L467:
	;
	F___wasilibc_futex_wake_wasix(m, v1900, v1916)
	mBase = m.M
	goto L465
L468:
	;
	F__ZN5trx_t4freeEv(m, v216)
	mBase = m.M
	v1998 = m.ExcPending
	if v1998 != 0 {
		goto L358
	} else {
		goto L483
	}
L469:
	;
	if v1940 == v1936 {
		goto L472
	} else {
		goto L473
	}
L470:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 4))) = v1965
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1588, 4))) = v1966
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4))) = v1969
	v1995 = v1972
	goto L468
L471:
	;
	goto L470
L472:
	;
	if v1887 != 0 {
		v1995 = v1887
		goto L468
	} else {
		goto L475
	}
L473:
	;
	goto L474
L474:
	;
	v1985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1940)), 0, 4)))
	v1986 = F__Z18os_file_close_funci(m, v1985)
	mBase = m.M
	v1987 = m.ExcPending
	if v1987 != 0 {
		goto L358
	} else {
		goto L482
	}
L475:
	;
	v1956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1956)), 4, 4)))
	F__Z31dict_stats_empty_table_and_saveP12dict_table_t(m, v1957)
	mBase = m.M
	v1959 = m.ExcPending
	if v1959 != 0 {
		goto L358
	} else {
		goto L476
	}
L476:
	;
	v1960 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1456, 8)))
	F__Z15log_write_up_toybPK19completion_callback(m, v1960, int32(1), int32(0))
	mBase = m.M
	v1964 = m.ExcPending
	if v1964 != 0 {
		goto L358
	} else {
		goto L477
	}
L477:
	;
	v1965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 4)))
	v1966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1588, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1588, 8))) = int64(0)
	v1969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4))) = int32(0)
	v1972 = F__ZN11ha_innobase4openEPKcij(m, l0, v569, v1969, v1969)
	mBase = m.M
	v1973 = m.ExcPending
	if v1973 != 0 {
		goto L358
	} else {
		goto L478
	}
L478:
	;
	if v1972 != 0 {
		goto L471
	} else {
		goto L479
	}
L479:
	;
	v1974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1974)), 108, 4))) = v214
	v1976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 4, 4)))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v1977, int32(376), 8))), uint64(v1445))
	F__Z17row_prebuilt_freeP14row_prebuilt_t(m, v1969)
	mBase = m.M
	v1981 = m.ExcPending
	if v1981 != 0 {
		goto L358
	} else {
		goto L480
	}
L480:
	;
	F_my_free(m, v1966)
	mBase = m.M
	v1984 = m.ExcPending
	if v1984 != 0 {
		goto L358
	} else {
		goto L481
	}
L481:
	;
	v1995 = int32(0)
	goto L468
L482:
	;
	v1940 = v1940 + int32(4)
	goto L469
L483:
	;
	if v1411 == int32(0) {
		goto L484
	} else {
		goto L485
	}
L484:
	;
	F__ZN10dict_stats5closeEv(m, v20+int32(88))
	mBase = m.M
	v2004 = m.ExcPending
	if v2004 != 0 {
		goto L358
	} else {
		goto L487
	}
L485:
	;
	goto L486
L486:
	;
	v2005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 8, 4)))
	if v2005 != 0 {
		goto L488
	} else {
		goto L489
	}
L487:
	;
	goto L486
L488:
	;
	v2008 = v2005
	goto L491
L489:
	;
	goto L490
L490:
	;
	v2046 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589032), int32(0), 4)))))
	if v2046 != 0 {
		goto L496
	} else {
		goto L497
	}
L491:
	;
	v2023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2008)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v502, v2008)
	mBase = m.M
	v2025 = m.ExcPending
	if v2025 != 0 {
		goto L358
	} else {
		goto L493
	}
L492:
	;
	goto L490
L493:
	;
	if v2023 != 0 {
		v2008 = v2023
		goto L491
	} else {
		goto L494
	}
L494:
	;
	goto L492
L495:
	;
	goto L357
L496:
	;
	v2048 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	v2050 = int32(0)
	v2051 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589032), int32(0), 4)))))
	if v2051 == v2050 {
		goto L499
	} else {
		goto L500
	}
L497:
	;
	goto L498
L498:
	;
	goto L495
L499:
	;
	v2059 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	goto L498
L500:
	;
	goto L502
L502:
	;
	goto L503
L503:
	;
	v2057 = F_pthread_cond_signal(m, int32(27589076))
	mBase = m.M
	goto L499
L504:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4))) = v2081
	v2083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4)))
	if v2081 == int32(0) {
		goto L508
	} else {
		goto L509
	}
L505:
	;
	goto L506
L506:
	;
	{
		m.ExcTag = uint32(v2077)
		m.ExcVals[0] = uint64(v2078)
		m.ExcPending = 1
	}
	goto L7
L507:
	;
	goto L506
L508:
	;
	F_dlfree(m, v2081)
	mBase = m.M
	goto L507
L509:
	;
	v2087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2087 == int32(0) {
		goto L508
	} else {
		goto L510
	}
L510:
	;
	v2091 = F_malloc_usable_size(m, v2081)
	mBase = m.M
	v2094 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2091))
	goto L508
L511:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4))) = v2097
	v2101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4)))
	if v2097 == int32(0) {
		goto L513
	} else {
		goto L514
	}
L512:
	;
	v2151 = v1995
	goto L13
L513:
	;
	F_dlfree(m, v2097)
	mBase = m.M
	goto L512
L514:
	;
	v2105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2105 == int32(0) {
		goto L513
	} else {
		goto L515
	}
L515:
	;
	v2109 = F_malloc_usable_size(m, v2097)
	mBase = m.M
	v2112 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2109))
	goto L513
L516:
	;
	v2116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
	v2117 = F__ZN11ha_innobase4openEPKcij(m, l0, v2116, v82, v82)
	mBase = m.M
	v2118 = m.ExcPending
	if v2118 != 0 {
		goto L7
	} else {
		goto L519
	}
L517:
	;
	v2126 = v459
	goto L518
L518:
	;
	F__ZN5trx_t4freeEv(m, v216)
	mBase = m.M
	v2128 = m.ExcPending
	if v2128 != 0 {
		goto L7
	} else {
		goto L520
	}
L519:
	;
	v2119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v2120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2119)), 4, 4)))
	v2123 = base.AtomicRmwSub32(m, v2120, int32(352), int32(1))
	v2124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2124)), 108, 4))) = v214
	v2126 = v2117
	goto L518
L520:
	;
	v2129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 104, 4)))
	if v2129 != 0 {
		goto L521
	} else {
		goto L522
	}
L521:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 392, 4))) = int32(0)
	v2151 = v2126
	goto L13
L522:
	;
	goto L523
L523:
	;
	F__Z19dict_mem_table_freeP12dict_table_t(m, v82)
	mBase = m.M
	v2135 = m.ExcPending
	if v2135 != 0 {
		goto L7
	} else {
		goto L524
	}
L524:
	;
	v2151 = v2126
	goto L13
L525:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN11ha_sequence12delete_tableEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 620, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, v3, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN11ha_sequence12rename_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 616, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, v4, l1, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN11ha_sequence5extraE17ha_extra_function(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	if l1 == int32(49) {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 164, 4))) = int32(2)
	} else {
	}
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 340, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32, int32) int32)(m, v8, l1)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		return v11
	}
}
func F__ZN11ha_sequence6repairEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 720, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32, int32) int32)(m, v11, l1, l2)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 != 0 {
			v78 = v14
			m.G0 = v9 + int32(16)
			return v78
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v21 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v19, int32(1))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				if v21 != 0 {
					v78 = int32(-2)
					m.G0 = v9 + int32(16)
					return v78
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4)))
					v26 = F__ZN7handler11ha_rnd_nextEPh(m, v23, v25)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						if v26 != 0 {
							v43 = v26
							v44 = int32(0)
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 352, 4))) = v44
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 404, 4))) = v44
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 644, 4)))
							v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v45)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								if v43 != int32(137) {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 40, 4)))
									m.T0[v59].(func(*base.Module, int32, int32, int32))(m, v56, v43, int32(0))
									mBase = m.M
									v61 = m.ExcPending
									if v61 != 0 {
										return int32(0)
									} else {
										v78 = int32(-2)
										m.G0 = v9 + int32(16)
										return v78
									}
								} else {
									if v26 == int32(0) {
										v78 = v44
										m.G0 = v9 + int32(16)
										return v78
									} else {
										v66 = int32(8645590)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v66
										F_my_error(m, int32(1815), int32(0), v9)
										mBase = m.M
										v74 = m.ExcPending
										if v74 != 0 {
											return int32(0)
										} else {
											v78 = int32(-3)
											m.G0 = v9 + int32(16)
											return v78
										}
									}
								}
							}
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
							v31 = F__ZN7handler11ha_rnd_nextEPh(m, v28, v30)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return int32(0)
							} else {
								if v31 != 0 {
									v43 = v31
									v44 = int32(0)
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 352, 4))) = v44
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 404, 4))) = v44
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 644, 4)))
									v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v45)
									mBase = m.M
									v53 = m.ExcPending
									if v53 != 0 {
										return int32(0)
									} else {
										if v43 != int32(137) {
											v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
											v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 40, 4)))
											m.T0[v59].(func(*base.Module, int32, int32, int32))(m, v56, v43, int32(0))
											mBase = m.M
											v61 = m.ExcPending
											if v61 != 0 {
												return int32(0)
											} else {
												v78 = int32(-2)
												m.G0 = v9 + int32(16)
												return v78
											}
										} else {
											if v26 == int32(0) {
												v78 = v44
												m.G0 = v9 + int32(16)
												return v78
											} else {
												v66 = int32(8645590)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v66
												F_my_error(m, int32(1815), int32(0), v9)
												mBase = m.M
												v74 = m.ExcPending
												if v74 != 0 {
													return int32(0)
												} else {
													v78 = int32(-3)
													m.G0 = v9 + int32(16)
													return v78
												}
											}
										}
									}
								} else {
									v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v34 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 352, 4))) = v34
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 404, 4))) = v34
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 644, 4)))
									v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v33)
									mBase = m.M
									v41 = m.ExcPending
									if v41 != 0 {
										return int32(0)
									} else {
										v66 = int32(8645622)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v66
										F_my_error(m, int32(1815), int32(0), v9)
										mBase = m.M
										v74 = m.ExcPending
										if v74 != 0 {
											return int32(0)
										} else {
											v78 = int32(-3)
											m.G0 = v9 + int32(16)
											return v78
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN11ha_sequence7rnd_endEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 644, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN11ha_sequenceD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16071944)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
		m.T0[v7].(func(*base.Module, int32))(m, v5)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return l0
		}
	} else {
		return l0
	}
}
