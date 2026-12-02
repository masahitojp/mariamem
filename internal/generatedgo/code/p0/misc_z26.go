package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v366, v366__h uint64
	_, _ = v366, v366__h
	var v369 int32
	_ = v369
	var v372, v372__h uint64
	_, _ = v372, v372__h
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v386 int64
	_ = v386
	var v388 int64
	_ = v388
	var v391 int64
	_ = v391
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int64
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v460 int64
	_ = v460
	var v466 int32
	_ = v466
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v542 int64
	_ = v542
	var v548 int32
	_ = v548
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v584 int32
	_ = v584
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v667 int32
	_ = v667
	var v673 int32
	_ = v673
	var v678 int64
	_ = v678
	var v681 int64
	_ = v681
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v692 int32
	_ = v692
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v708 int32
	_ = v708
	var v720 int32
	_ = v720
	var v724 int64
	_ = v724
	var v725 int32
	_ = v725
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v752 int32
	_ = v752
	var v755 int64
	_ = v755
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v830 int32
	_ = v830
	var v833 int32
	_ = v833
	var v835 int64
	_ = v835
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v843 int32
	_ = v843
	var v850 int32
	_ = v850
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v885 int64
	_ = v885
	var v890 int32
	_ = v890
	var v893 int32
	_ = v893
	var v898 int32
	_ = v898
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v912 int32
	_ = v912
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v926 int32
	_ = v926
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v951 int32
	_ = v951
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v972 int32
	_ = v972
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v996 int32
	_ = v996
	var v1002 int32
	_ = v1002
	var v1024 int32
	_ = v1024
	var v1033 int32
	_ = v1033
	var v1046 int32
	_ = v1046
	var v1052 int32
	_ = v1052
	var v1057 int32
	_ = v1057
	var v1062 int32
	_ = v1062
	var v1066 int32
	_ = v1066
	var v1068 int32
	_ = v1068
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1082 int32
	_ = v1082
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1104 int32
	_ = v1104
	var v1107 int32
	_ = v1107
	var v1111 int32
	_ = v1111
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1124 int32
	_ = v1124
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1128 int32
	_ = v1128
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1144 int32
	_ = v1144
	var v1147 int32
	_ = v1147
	var v1155 int32
	_ = v1155
	var v1160 int32
	_ = v1160
	var v1165 int32
	_ = v1165
	var v1189 int32
	_ = v1189
	var v1199 int32
	_ = v1199
	var v1210 int32
	_ = v1210
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1222 int32
	_ = v1222
	var v1225 int32
	_ = v1225
	var v1228 int32
	_ = v1228
	var v1232 int32
	_ = v1232
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1238 int32
	_ = v1238
	var v1242 int32
	_ = v1242
	var v1262 int32
	_ = v1262
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1267 int32
	_ = v1267
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1277 int32
	_ = v1277
	var v1278 int32
	_ = v1278
	var v1280 int32
	_ = v1280
	var v1285 int32
	_ = v1285
	var v1287 int32
	_ = v1287
	var v1305 int32
	_ = v1305
	var v1307 int32
	_ = v1307
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1316 int32
	_ = v1316
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1352 int32
	_ = v1352
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1358 int64
	_ = v1358
	var v1360 int64
	_ = v1360
	var v1362 int64
	_ = v1362
	var v1365 int64
	_ = v1365
	var v1367 int64
	_ = v1367
	var v1369 int64
	_ = v1369
	var v1371 int64
	_ = v1371
	var v1392 int64
	_ = v1392
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1400 int32
	_ = v1400
	var v1429 int32
	_ = v1429
	var v1438 int32
	_ = v1438
	var v1453 int32
	_ = v1453
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1456 int32
	_ = v1456
	var v1460 int32
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1467 int32
	_ = v1467
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1472 int32
	_ = v1472
	var v1473 int32
	_ = v1473
	var v1476 int32
	_ = v1476
	var v1478 int32
	_ = v1478
	var v1479 int32
	_ = v1479
	var v1483 int32
	_ = v1483
	var v1486 int32
	_ = v1486
	var v1487 int32
	_ = v1487
	var v1497 int32
	_ = v1497
	var v1499 int32
	_ = v1499
	var v1500 int32
	_ = v1500
	var v1508 int32
	_ = v1508
	var v1510 int32
	_ = v1510
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1527 int32
	_ = v1527
	var v1529 int32
	_ = v1529
	var v1530 int32
	_ = v1530
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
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
	var v1545 int64
	_ = v1545
	var v1550 int32
	_ = v1550
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1556 int32
	_ = v1556
	var v1559 int32
	_ = v1559
	var v1560 int32
	_ = v1560
	var v1582 int32
	_ = v1582
	var v1608 int32
	_ = v1608
	var v1616 int32
	_ = v1616
	var v1617 int32
	_ = v1617
	var v1623 int32
	_ = v1623
	var v1627 int32
	_ = v1627
	var v1629 int32
	_ = v1629
	var v1630 int32
	_ = v1630
	var v1640 int32
	_ = v1640
	var v1641 int32
	_ = v1641
	var v1647 int32
	_ = v1647
	var v1648 int32
	_ = v1648
	var v1656 int32
	_ = v1656
	var v1659 int32
	_ = v1659
	var v1666, v1666__h uint64
	_, _ = v1666, v1666__h
	var v1676 int32
	_ = v1676
	var v1677 int32
	_ = v1677
	var v1679 int32
	_ = v1679
	var v1680 int32
	_ = v1680
	var v1683 int32
	_ = v1683
	var v1687 int32
	_ = v1687
	var v1688 int32
	_ = v1688
	var v1689 int32
	_ = v1689
	var v1690 int32
	_ = v1690
	var v1691 int32
	_ = v1691
	var v1692 int32
	_ = v1692
	var v1697 int32
	_ = v1697
	var v1698 int32
	_ = v1698
	var v1699 int32
	_ = v1699
	var v1700, v1700__h uint64
	_, _ = v1700, v1700__h
	var v1702, v1702__h uint64
	_, _ = v1702, v1702__h
	var v1705 int32
	_ = v1705
	var v1713 int32
	_ = v1713
	var v1716 int32
	_ = v1716
	var v1717 int32
	_ = v1717
	var v1724 int32
	_ = v1724
	var v1725 int32
	_ = v1725
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1734 int32
	_ = v1734
	var v1737 int32
	_ = v1737
	var v1738 int32
	_ = v1738
	var v1739 int32
	_ = v1739
	var v1740 int32
	_ = v1740
	var v1741 int32
	_ = v1741
	var v1742 int32
	_ = v1742
	var v1747 int32
	_ = v1747
	var v1748 int32
	_ = v1748
	var v1752 int32
	_ = v1752
	var v1772 int32
	_ = v1772
	var v1775 int32
	_ = v1775
	var v1804 int32
	_ = v1804
	var v1805 int32
	_ = v1805
	var v1806 int32
	_ = v1806
	var v1832 int32
	_ = v1832
	var v1835 int32
	_ = v1835
	var v1836 int32
	_ = v1836
	var v1839 int32
	_ = v1839
	var v1840 int32
	_ = v1840
	var v1846 int32
	_ = v1846
	var v1848 int32
	_ = v1848
	var v1850 int32
	_ = v1850
	var v1852 int32
	_ = v1852
	var v1853 int32
	_ = v1853
	var v1863 int32
	_ = v1863
	var v1864 int32
	_ = v1864
	var v1868 int32
	_ = v1868
	var v1869 int32
	_ = v1869
	var v1885 int32
	_ = v1885
	var v1890 int32
	_ = v1890
	var v1891 int32
	_ = v1891
	var v1894 int32
	_ = v1894
	var v1896 int32
	_ = v1896
	var v1897 int32
	_ = v1897
	var v1903 int32
	_ = v1903
	var v1911 int32
	_ = v1911
	var v1912 int32
	_ = v1912
	var v1920 int32
	_ = v1920
	var v1925 int32
	_ = v1925
	var v1926 int32
	_ = v1926
	var v1931 int32
	_ = v1931
	var v1934 int32
	_ = v1934
	var v1937 int32
	_ = v1937
	var v1963 int32
	_ = v1963
	var v1965 int32
	_ = v1965
	var v1968 int32
	_ = v1968
	var v1973 int32
	_ = v1973
	var v1974 int32
	_ = v1974
	var v1988 int32
	_ = v1988
	var v1989 int32
	_ = v1989
	var v1992 int32
	_ = v1992
	var v1995 int32
	_ = v1995
	var v1996 int32
	_ = v1996
	var v1998 int32
	_ = v1998
	var v1999 int64
	_ = v1999
	var v2003 int32
	_ = v2003
	var v2004 int32
	_ = v2004
	var v2009 int32
	_ = v2009
	var v2013 int32
	_ = v2013
	var v2014 int32
	_ = v2014
	var v2021 int32
	_ = v2021
	var v2024 int32
	_ = v2024
	var v2028 int32
	_ = v2028
	var v2029 int32
	_ = v2029
	var v2039 int32
	_ = v2039
	var v2041 int32
	_ = v2041
	var v2046 int32
	_ = v2046
	var v2047 int32
	_ = v2047
	var v2050 int32
	_ = v2050
	var v2051 int32
	_ = v2051
	var v2052 int32
	_ = v2052
	var v2054 int32
	_ = v2054
	var v2055 int32
	_ = v2055
	var v2057 int32
	_ = v2057
	var v2062 int32
	_ = v2062
	var v2068 int32
	_ = v2068
	var v2073 int64
	_ = v2073
	var v2076 int64
	_ = v2076
	var v2079 int32
	_ = v2079
	var v2081 int32
	_ = v2081
	var v2087 int32
	_ = v2087
	var v2092 int32
	_ = v2092
	var v2095 int32
	_ = v2095
	var v2096 int32
	_ = v2096
	var v2099 int32
	_ = v2099
	var v2103 int32
	_ = v2103
	var v2115 int32
	_ = v2115
	var v2119 int64
	_ = v2119
	var v2120 int32
	_ = v2120
	var v2127 int32
	_ = v2127
	var v2128 int32
	_ = v2128
	var v2131 int32
	_ = v2131
	var v2134 int32
	_ = v2134
	var v2147 int32
	_ = v2147
	var v2150 int64
	_ = v2150
	var v2151 int32
	_ = v2151
	var v2153 int32
	_ = v2153
	var v2156 int32
	_ = v2156
	var v2157 int32
	_ = v2157
	var v2158 int32
	_ = v2158
	var v2160 int32
	_ = v2160
	var v2166 int32
	_ = v2166
	var v2174 int32
	_ = v2174
	var v2175 int32
	_ = v2175
	var v2176 int32
	_ = v2176
	var v2177 int64
	_ = v2177
	var v2180 int32
	_ = v2180
	var v2182 int32
	_ = v2182
	var v2183 int32
	_ = v2183
	var v2188 int32
	_ = v2188
	var v2191 int32
	_ = v2191
	var v2192 int32
	_ = v2192
	var v2199 int32
	_ = v2199
	var v2202 int32
	_ = v2202
	var v2206 int32
	_ = v2206
	var v2207 int32
	_ = v2207
	var v2218 int32
	_ = v2218
	var v2219 int32
	_ = v2219
	var v2222 int32
	_ = v2222
	var v2223 int32
	_ = v2223
	var v2225 int32
	_ = v2225
	var v2231 int32
	_ = v2231
	var v2232 int32
	_ = v2232
	var v2237 int32
	_ = v2237
	var v2238 int32
	_ = v2238
	var v2239 int32
	_ = v2239
	var v2240 int32
	_ = v2240
	var v2245 int32
	_ = v2245
	var v2246 int32
	_ = v2246
	var v2249 int32
	_ = v2249
	var v2250 int32
	_ = v2250
	var v2255 int32
	_ = v2255
	var v2256 int32
	_ = v2256
	var v2257 int32
	_ = v2257
	var v2260 int32
	_ = v2260
	var v2261 int32
	_ = v2261
	var v2263 int32
	_ = v2263
	var v2264 int64
	_ = v2264
	var v2267 int32
	_ = v2267
	var v2268 int32
	_ = v2268
	var v2270 int32
	_ = v2270
	var v2271 int32
	_ = v2271
	var v2296 int32
	_ = v2296
	var v2309 int32
	_ = v2309
	var v2311 int32
	_ = v2311
	var v2320 int32
	_ = v2320
	var v2321 int32
	_ = v2321
	var v2323 int32
	_ = v2323
	var v2343 int32
	_ = v2343
	var v2345 int32
	_ = v2345
	var v2367 int32
	_ = v2367
	var v2370 int32
	_ = v2370
	var v2371 int32
	_ = v2371
	var v2372 int32
	_ = v2372
	var v2378 int32
	_ = v2378
	var v2384 int32
	_ = v2384
	var v2397 int32
	_ = v2397
	var v2399 int32
	_ = v2399
	v7 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(192)
	m.G0 = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 4))) = v7
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 4)))
	if l1 == v7 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	m.G0 = v2399 + int32(192)
	return v2397
L3:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v43 = F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj(m, v24+int32(188), v36, int32(base.Ui32(v37)>>(uint(int32(5))%32))+int32(1), int32(2), l5)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v49 = int32(0)
	v52 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v49, int32(1024), v49)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L6
	} else {
		goto L9
	}
L6:
	;
	return int32(0)
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v43
	if v43 != 0 {
		v2397 = v7
		v2399 = v24
		goto L2
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	if v52 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v52
	goto L12
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 184, 4))) = v52
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 172, 4)))
	if v66 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v67 = v29 + int32(172)
	goto L15
L14:
	;
	v67 = int32(0)
	goto L15
L15:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 2))))
	if v70 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 2))))
	if v174 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L17:
	;
	v77 = int32(0)
	goto L19
L18:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
	v77 = int32(base.Ui32(v72)>>(uint(int32(20))%32)) & int32(1023)
	goto L19
L19:
	;
	v81 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v68, v28, int32(0), v77, int32(-1), v24+int32(184))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L6
	} else {
		goto L20
	}
L20:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 5, 1))))
	if v83&int32(64) == int32(0) {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2, 2))))
	if v88 == int32(0) {
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v92 = v81 + int32(6)
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 2))))
	if v93&int32(49152) == int32(16384) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	F__Z32btr_free_externally_stored_fieldP12dict_index_tPhPKhPKtP11buf_block_tmbP5mtr_t(m, v28, v68+v93&int32(16383)-int32(20), v68, v81, v29, int32(0), l4, l5)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L6
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	if v88 == int32(1) {
		goto L16
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	v110 = v92
	v115 = int32(1)
	goto L28
L28:
	;
	v131 = v110 + int32(2)
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 2))))
	if v132&int32(49152) == int32(16384) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L16
L30:
	;
	v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 2))))
	v138 = int32(16383)
	v139 = v137 & v138
	F__Z32btr_free_externally_stored_fieldP12dict_index_tPhPKhPKtP11buf_block_tmbP5mtr_t(m, v28, v68+v139+(v132&v138-v139)-int32(20), v68, v81, v29, v115, l4, l5)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L6
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v151 = v115 + int32(1)
	if v88 != v151 {
		v110 = v131
		v115 = v151
		goto L28
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	goto L29
L35:
	;
	v2320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2311)), 184, 4)))
	v2321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320)), 8, 4)))
	if v2321 != 0 {
		goto L483
	} else {
		goto L484
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v2309 = v2296
	v2311 = v24
	goto L35
L37:
	;
	v1988 = int32(1)
	v1989 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 2))))
	if v1989 == int32(0) {
		v2039 = v1988
		goto L415
	} else {
		goto L416
	}
L38:
	;
	F__Z32btr_search_update_hash_on_deleteP9btr_cur_t(m, l2)
	mBase = m.M
	v1963 = m.ExcPending
	if v1963 != 0 {
		goto L6
	} else {
		goto L414
	}
L39:
	;
	v1832 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 42, 1))))
	if int32(0) <= v1832 {
		goto L384
	} else {
		goto L385
	}
L40:
	;
	if v187 == int32(0) {
		goto L38
	} else {
		goto L381
	}
L41:
	;
	v1752 = v28
	goto L377
L42:
	;
	v1747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v1748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1747)), 64, 4)))
	if v1748 == int32(0) {
		goto L39
	} else {
		goto L376
	}
L43:
	;
	v1608 = int32(0)
	v1616 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68-int32(2))), 0, 2))))
	v1617 = int32(8)
	v1623 = (v1616<<(uint(v1617)%32) | int32(base.Ui32(v1616)>>(uint(v1617)%32))) & int32(65535)
	v1627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1629 = (v1608 - v1627) & v68
	v1630 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1629)), 42, 1))))
	if v1630 < v1608 {
		goto L348
	} else {
		goto L349
	}
L44:
	;
	v360 = m.G0
	v362 = v360 + int32(-64)
	m.G0 = v362
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 32, 8))) = int64(0)
	v366, v366__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v362, int32(40), v366, v366__h)
	v369 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 56, 4))) = v369
	base.Simd_p_fx45(m, l2, v362)
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v379 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v379&int32(1) == v369 {
		goto L105
	} else {
		goto L106
	}
L45:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 4)))
	v180 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 42, 1))))
	if int32(0) <= v180 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	v234 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 42, 1))))
	if int32(0) <= v234 {
		goto L76
	} else {
		goto L77
	}
L48:
	;
	v183 = int32(-6)
	goto L50
L49:
	;
	v183 = int32(-5)
	goto L50
L50:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v183)), 0, 1))))
	v187 = v185 & int32(16)
	if l3 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(54))), 0, 2))))
	v193 = int32(8)
	v197 = v192<<(uint(v193)%32) | int32(base.Ui32(v192)>>(uint(v193)%32))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v198 != v199 {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	if v187 != 0 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	F__Z18lock_update_deletePK11buf_block_tPKh(m, v29, v68)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L6
	} else {
		goto L54
	}
L54:
	;
	goto L51
L55:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v197&int32(65535)) {
		goto L40
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v206 = v197 & int32(65535)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
	v212 = (int32(base.Ui32(v207)>>(uint(int32(20))%32)) ^ v207) & int32(1023)
	if v212 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L44
L59:
	;
	if v187 != 0 {
		goto L69
	} else {
		goto L70
	}
L60:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 1))))
	if v215&int32(64) != 0 {
		goto L59
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	if v187 != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	if v192 != int32(256) {
		goto L40
	} else {
		goto L64
	}
L64:
	;
	goto L39
L65:
	;
	v222 = int32(1)
	goto L67
L66:
	;
	v222 = int32(2)
	goto L67
L67:
	;
	if v222 == v206 {
		goto L41
	} else {
		goto L68
	}
L68:
	;
	goto L40
L69:
	;
	v226 = int32(1)
	goto L71
L70:
	;
	v226 = int32(2)
	goto L71
L71:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 64, 4)))
	if v229 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v230 = v226
	goto L74
L73:
	;
	v230 = int32(1)
	goto L74
L74:
	;
	if v230 == v206 {
		goto L42
	} else {
		goto L75
	}
L75:
	;
	goto L40
L76:
	;
	v237 = int32(101)
	goto L78
L77:
	;
	v237 = int32(99)
	goto L78
L78:
	;
	v238 = v30 + v237
	v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238-int32(2))), 0, 2))))
	v242 = int32(8)
	v248 = (v241<<(uint(v242)%32) | int32(base.Ui32(v241)>>(uint(v242)%32))) & int32(65535)
	v249 = int32(0)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v255 = v238 & (v249 - v253)
	v256 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 42, 1))))
	if v256 < v249 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	if v285 != v68 {
		goto L88
	} else {
		goto L89
	}
L80:
	;
	if v241 == int32(0) {
		v285 = v249
		goto L79
	} else {
		goto L83
	}
L81:
	;
	v266 = v248
	v267 = int32(116)
	goto L82
L82:
	;
	if base.Ui32(v266) < base.Ui32(v267) {
		v285 = v249
		goto L79
	} else {
		goto L84
	}
L83:
	;
	v266 = (v253 - int32(1)) & (v248 + v238)
	v267 = int32(112)
	goto L82
L84:
	;
	v273 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(40))), 0, 2))))
	v274 = int32(8)
	if base.Ui32(v266) <= base.Ui32((v273<<(uint(v274)%32)|int32(base.Ui32(v273)>>(uint(v274)%32)))&int32(65535)) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v282 = v266 + v255
	goto L87
L86:
	;
	v282 = int32(0)
	goto L87
L87:
	;
	v285 = v282
	goto L79
L88:
	;
	v288 = int32(0)
	v1968 = int32(1)
	v1973 = v288
	v1974 = v288
	goto L37
L89:
	;
	goto L90
L90:
	;
	v290 = int32(0)
	v298 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68-int32(2))), 0, 2))))
	v299 = int32(8)
	v305 = (v298<<(uint(v299)%32) | int32(base.Ui32(v298)>>(uint(v299)%32))) & int32(65535)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v311 = (v290 - v309) & v68
	v312 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 42, 1))))
	if v312 < v290 {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	if base.B2i32(v341 == v30+v348) == int32(0) {
		goto L43
	} else {
		goto L104
	}
L92:
	;
	v345 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 42, 1))))
	if int32(0) <= v345 {
		goto L101
	} else {
		goto L102
	}
L93:
	;
	if v298 == int32(0) {
		v341 = v290
		goto L92
	} else {
		goto L96
	}
L94:
	;
	v322 = v305
	v323 = int32(116)
	goto L95
L95:
	;
	if base.Ui32(v322) < base.Ui32(v323) {
		v341 = v290
		goto L92
	} else {
		goto L97
	}
L96:
	;
	v322 = (v309 - int32(1)) & (v68 + v305)
	v323 = int32(112)
	goto L95
L97:
	;
	v329 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311+int32(40))), 0, 2))))
	v330 = int32(8)
	if base.Ui32(v322) <= base.Ui32((v329<<(uint(v330)%32)|int32(base.Ui32(v329)>>(uint(v330)%32)))&int32(65535)) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v338 = v322 + v311
	goto L100
L99:
	;
	v338 = int32(0)
	goto L100
L100:
	;
	v341 = v338
	goto L92
L101:
	;
	v348 = int32(116)
	goto L103
L102:
	;
	v348 = int32(112)
	goto L103
L103:
	;
	goto L91
L104:
	;
	goto L44
L105:
	;
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 25, 1))))
	if v397&int32(16) != 0 {
		goto L110
	} else {
		goto L111
	}
L106:
	;
	v384 = int32(27563848)
	v386 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563848, 0, 8)))
	v388 = v386 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563848, 0, 8))) = v388
	v391 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563856, 0, 8)))
	if v386 < v391 {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563856, 0, 8))) = v388
	goto L105
L108:
	;
	m.G0 = v362 - int32(-64)
	v2296 = int32(1)
	goto L36
L109:
	;
	v410 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 8)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 168, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 8, 4)))
	if v412 != int32(-1) {
		goto L120
	} else {
		goto L121
	}
L110:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 72, 4)))
	v404 = F__Z19rtr_page_get_fatherP5mtr_tP9btr_cur_tS2_P9que_thr_t(m, l5, l2, v360+int32(-48), v403)
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L6
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v408 = F__Z19btr_page_get_fatherP5mtr_tP9btr_cur_t(m, l5, v360+int32(-48))
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L6
	} else {
		goto L115
	}
L113:
	;
	if v404 != 0 {
		goto L109
	} else {
		goto L114
	}
L114:
	;
	goto L108
L115:
	;
	if v408 != 0 {
		goto L109
	} else {
		goto L116
	}
L116:
	;
	goto L108
L117:
	;
	v1582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 12, 4)))
	goto L108
L118:
	;
	v1453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1438)), 168, 4)))
	v1454 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 64, 2))))
	v1455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 168, 4)))
	v1456 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1455)), 64, 2))))
	if v1454 != v1456 {
		goto L108
	} else {
		goto L311
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 12, 4))) = int32(0)
	v1438 = v459
	goto L118
L120:
	;
	v420 = int32(8)
	v424 = int32(base.Ui32((v412^base.I32_rotr(v412, int32(16)))&int32(-16711936))>>(uint(v420)%32)) ^ base.I32_rotr(v412, v420)
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v425 != 0 {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	goto L122
L122:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 12, 4)))
	if v494 != int32(-1) {
		goto L135
	} else {
		goto L136
	}
L123:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v432 = v430
	v434 = v425
	goto L126
L124:
	;
	goto L125
L125:
	;
	v492 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v375, v424, int32(2), l5, v360+int32(-52), int32(0))
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L6
	} else {
		goto L133
	}
L126:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432+int32(4))), 0, 4)))
	if v454&int32(-17) == int32(2) {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	goto L125
L128:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	v460 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 8)))
	if v460 == base.I64_extend_i32_u(v424)|v410&int64(-4294967296) {
		goto L119
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v466 = v434 - int32(1)
	if v466 != 0 {
		v432 = v432 + int32(8)
		v434 = v466
		goto L126
	} else {
		goto L132
	}
L131:
	;
	goto L130
L132:
	;
	goto L127
L133:
	;
	if v492 != 0 {
		v1438 = v492
		goto L118
	} else {
		goto L134
	}
L134:
	;
	goto L117
L135:
	;
	v502 = int32(8)
	v506 = int32(base.Ui32((v494^base.I32_rotr(v494, int32(16)))&int32(-16711936))>>(uint(v502)%32)) ^ base.I32_rotr(v494, v502)
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v507 != 0 {
		goto L140
	} else {
		goto L141
	}
L136:
	;
	goto L137
L137:
	;
	v773 = int32(0)
	v774 = m.G0
	v776 = v774 - int32(48)
	m.G0 = v776
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 168, 4)))
	v782 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 42, 1))))
	if v773 <= v782 {
		goto L192
	} else {
		goto L193
	}
L138:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 168, 4)))
	v600 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 64, 2))))
	if v600 == int32(0) {
		v1438 = v584
		goto L118
	} else {
		goto L152
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 12, 4))) = int32(0)
	v584 = v541
	goto L138
L140:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v514 = v512
	v516 = v507
	goto L143
L141:
	;
	goto L142
L142:
	;
	v574 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v375, v506, int32(2), l5, v360+int32(-52), int32(0))
	mBase = m.M
	v575 = m.ExcPending
	if v575 != 0 {
		goto L6
	} else {
		goto L150
	}
L143:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514+int32(4))), 0, 4)))
	if v536&int32(-17) == int32(2) {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	goto L142
L145:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 4)))
	v542 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 8)))
	if v542 == base.I64_extend_i32_u(v506)|v410&int64(-4294967296) {
		goto L139
	} else {
		goto L148
	}
L146:
	;
	goto L147
L147:
	;
	v548 = v516 - int32(1)
	if v548 != 0 {
		v514 = v514 + int32(8)
		v516 = v548
		goto L143
	} else {
		goto L149
	}
L148:
	;
	goto L147
L149:
	;
	goto L144
L150:
	;
	if v574 != 0 {
		v584 = v574
		goto L138
	} else {
		goto L151
	}
L151:
	;
	goto L117
L152:
	;
	v605 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 42, 1))))
	if int32(0) <= v605 {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v608 = int32(101)
	goto L155
L154:
	;
	v608 = int32(99)
	goto L155
L155:
	;
	v609 = v599 + v608
	v612 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609-int32(2))), 0, 2))))
	v613 = int32(8)
	v619 = (v612<<(uint(v613)%32) | int32(base.Ui32(v612)>>(uint(v613)%32))) & int32(65535)
	v621 = int32(0)
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v625 = v609 & (v621 - v623)
	v626 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 42, 1))))
	if v626 < v621 {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	if v612 == int32(0) {
		goto L108
	} else {
		goto L159
	}
L157:
	;
	v636 = v619
	v637 = int32(116)
	goto L158
L158:
	;
	if base.Ui32(v636) < base.Ui32(v637) {
		goto L108
	} else {
		goto L160
	}
L159:
	;
	v636 = (v623 - int32(1)) & (v619 + v609)
	v637 = int32(112)
	goto L158
L160:
	;
	v641 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625+int32(40))), 0, 2))))
	v642 = int32(8)
	if base.Ui32((v641<<(uint(v642)%32)|int32(base.Ui32(v641)>>(uint(v642)%32)))&int32(65535)) < base.Ui32(v636) {
		goto L108
	} else {
		goto L161
	}
L161:
	;
	if int32(0) <= v605 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v655 = int32(-6)
	goto L164
L163:
	;
	v655 = int32(-5)
	goto L164
L164:
	;
	v656 = v636 + v625 + v655
	v657 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 0, 1))))
	v659 = v657 | int32(16)
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 172, 4)))
	if v660 != 0 {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 0, 1))) = uint8(v659)
	v1438 = v584
	goto L118
L166:
	;
	goto L167
L167:
	;
	v662 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v662&int32(1) == int32(0) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v667 = int32(255)
	if v657&v667 == v659&v667 {
		v1438 = v584
		goto L118
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 0, 1))) = uint8(v659)
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 168, 4)))
	v678 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v678) {
		goto L173
	} else {
		goto L174
	}
L171:
	;
	goto L170
L172:
	;
	v752 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v752&int32(1) != 0 {
		v1438 = v584
		goto L118
	} else {
		goto L190
	}
L173:
	;
	v681 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v584, int32(16), 8))), uint64(v681))
	goto L172
L174:
	;
	goto L175
L175:
	;
	v684 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	v686 = v684 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v686)
	if v684&int32(3) == int32(1) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	goto L172
L177:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v692 == int32(0) {
		goto L176
	} else {
		goto L178
	}
L178:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v700 = v697
	v701 = v692 << (uint(int32(3)) % 32)
	goto L179
L179:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 4)))
	if v704 != v584 {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	goto L176
L181:
	;
	v736 = int32(8)
	v739 = v701 - v736
	if v739 != 0 {
		v700 = v700 + v736
		v701 = v739
		goto L179
	} else {
		goto L189
	}
L182:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700+int32(4))), 0, 4)))
	if v708&int32(6) == int32(0) {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	if v708&int32(16) != 0 {
		goto L176
	} else {
		goto L184
	}
L184:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700+int32(4))), 0, 4))) = v708 | int32(16)
	v720 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v720&int32(8) != 0 {
		goto L176
	} else {
		goto L185
	}
L185:
	;
	v724 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v584, int32(16), 8)))))
	v725 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if base.Ui64(v724) < base.Ui64(int64(2)) {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v732 = int32(8)
	goto L188
L187:
	;
	v732 = int32(0)
	goto L188
L188:
	;
	v733 = v725&int32(247) | v732
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v733)
	goto L172
L189:
	;
	goto L180
L190:
	;
	v755 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 0, 8)))
	v756 = int32(1)
	v758 = v656 - v673
	v761 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l5, v755, v584, v756, v756, v758&int32(65535))
	mBase = m.M
	v762 = m.ExcPending
	if v762 != 0 {
		goto L6
	} else {
		goto L191
	}
L191:
	;
	v763 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 1))) = uint8(v763)
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 516, 4))) = v761 - v765 - int32(7)
	v771 = v758 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 2))) = uint16(v771)
	v1438 = v584
	goto L118
L192:
	;
	v785 = int32(101)
	goto L194
L193:
	;
	v785 = int32(99)
	goto L194
L194:
	;
	v786 = v779 + v785
	v789 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786-int32(2))), 0, 2))))
	v790 = int32(8)
	v796 = (v789<<(uint(v790)%32) | int32(base.Ui32(v789)>>(uint(v790)%32))) & int32(65535)
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v799 = int32(0)
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v803 = v786 & (v799 - v801)
	v804 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 42, 1))))
	if v804 < v799 {
		goto L196
	} else {
		goto L197
	}
L195:
	;
	v835 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 56, 8)))
	v837 = v797 + int32(20)
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 0, 4)))
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 4)))
	if v838 == v839 {
		goto L213
	} else {
		goto L214
	}
L196:
	;
	if v789 == int32(0) {
		v833 = v773
		goto L195
	} else {
		goto L199
	}
L197:
	;
	v814 = v796
	v815 = int32(116)
	goto L198
L198:
	;
	if base.Ui32(v814) < base.Ui32(v815) {
		v833 = v773
		goto L195
	} else {
		goto L200
	}
L199:
	;
	v814 = (v801 - int32(1)) & (v796 + v786)
	v815 = int32(112)
	goto L198
L200:
	;
	v821 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803+int32(40))), 0, 2))))
	v822 = int32(8)
	if base.Ui32(v814) <= base.Ui32((v821<<(uint(v822)%32)|int32(base.Ui32(v821)>>(uint(v822)%32)))&int32(65535)) {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v830 = v814 + v803
	goto L203
L202:
	;
	v830 = int32(0)
	goto L203
L203:
	;
	v833 = v830
	goto L195
L204:
	;
	goto L108
L205:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8666793), int32(8703124), int32(4063))
	mBase = m.M
	v1429 = m.ExcPending
	if v1429 != 0 {
		goto L6
	} else {
		goto L310
	}
L206:
	;
	m.G0 = v776 + int32(48)
	goto L204
L207:
	;
	v1210 = v926 + int32(172)
	v1212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 172, 4)))
	if v1212 != 0 {
		goto L274
	} else {
		goto L275
	}
L208:
	;
	v1189 = int32(0)
	v1199 = v944
	goto L207
L209:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8878659), int32(8703124), int32(3985))
	mBase = m.M
	v1165 = m.ExcPending
	if v1165 != 0 {
		goto L6
	} else {
		goto L273
	}
L210:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8878704), int32(8703124), int32(3984))
	mBase = m.M
	v1160 = m.ExcPending
	if v1160 != 0 {
		goto L6
	} else {
		goto L272
	}
L211:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8818925), int32(8703124), int32(3983))
	mBase = m.M
	v1155 = m.ExcPending
	if v1155 != 0 {
		goto L6
	} else {
		goto L271
	}
L212:
	;
	v944 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 4))) = v944
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 16, 4)))
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 64, 4)))
	if v948 == v944 {
		goto L235
	} else {
		goto L236
	}
L213:
	;
	v926 = v778
	goto L212
L214:
	;
	goto L215
L215:
	;
	v843 = v778
	v850 = int32(-1)
	goto L216
L216:
	;
	base.MemoryFill(m, v776+int32(4), int32(0), int32(44))
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 168, 4)))
	v871 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868+int32(54))), 0, 2))))
	if v871 != int32(256) {
		goto L211
	} else {
		goto L218
	}
L217:
	;
	v926 = v912
	goto L212
L218:
	;
	v875 = v850 + int32(1)
	v876 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 64, 2))))
	v877 = int32(8)
	if v875 != (v876<<(uint(v877)%32)|int32(base.Ui32(v876)>>(uint(v877)%32)))&int32(65535) {
		goto L210
	} else {
		goto L219
	}
L219:
	;
	v885 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 8, 8)))
	if v885 != int64(-1) {
		goto L209
	} else {
		goto L220
	}
L220:
	;
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v843, int32(0))
	mBase = m.M
	v890 = m.ExcPending
	if v890 != 0 {
		goto L6
	} else {
		goto L221
	}
L221:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 16, 4))) = v843
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 4, 4))) = v797
	v893 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 25, 1))))
	if v893&int32(16) != 0 {
		goto L223
	} else {
		goto L224
	}
L222:
	;
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 16, 4)))
	F__Z19lock_update_discardPK11buf_block_tmS1_(m, v912, int32(1), v843)
	mBase = m.M
	v915 = m.ExcPending
	if v915 != 0 {
		goto L6
	} else {
		goto L231
	}
L223:
	;
	F__Z22rtr_check_discard_pageP12dict_index_tP9btr_cur_tP11buf_block_t(m, v797, int32(0), v843)
	mBase = m.M
	v898 = m.ExcPending
	if v898 != 0 {
		goto L6
	} else {
		goto L226
	}
L224:
	;
	goto L225
L225:
	;
	v908 = F__Z19btr_page_get_fatherP5mtr_tP9btr_cur_t(m, l5, v776+int32(4))
	mBase = m.M
	v909 = m.ExcPending
	if v909 != 0 {
		goto L6
	} else {
		goto L229
	}
L226:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 72, 4)))
	v904 = F__Z19rtr_page_get_fatherP5mtr_tP9btr_cur_tS2_P9que_thr_t(m, l5, int32(0), v776+int32(4), v903)
	mBase = m.M
	v905 = m.ExcPending
	if v905 != 0 {
		goto L6
	} else {
		goto L227
	}
L227:
	;
	if v904 != 0 {
		goto L222
	} else {
		goto L228
	}
L228:
	;
	goto L206
L229:
	;
	if v908 == int32(0) {
		goto L206
	} else {
		goto L230
	}
L230:
	;
	goto L222
L231:
	;
	v916 = int32(0)
	v918 = F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb(m, v797, v843, l5, v916, v916)
	mBase = m.M
	v919 = m.ExcPending
	if v919 != 0 {
		goto L6
	} else {
		goto L232
	}
L232:
	;
	if v918 != 0 {
		goto L206
	} else {
		goto L233
	}
L233:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 0, 4)))
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 0, 4)))
	if v920 != v921 {
		v843 = v912
		v850 = v875
		goto L216
	} else {
		goto L234
	}
L234:
	;
	goto L217
L235:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 32, 4)))
	if (int32(base.Ui32(v951)>>(uint(int32(20))%32))^v951)&int32(1023) == int32(0) {
		goto L239
	} else {
		goto L240
	}
L236:
	;
	v1033 = v947
	goto L237
L237:
	;
	v1046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 36, 4)))
	v1052 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833+v1046&int32(1)-int32(6))), 0, 1))))
	if v1052&int32(16) == int32(0) {
		goto L208
	} else {
		goto L249
	}
L238:
	;
	if v1002 == int32(0) {
		goto L208
	} else {
		goto L248
	}
L239:
	;
	v959 = int32(0)
	v960 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 24, 1))))
	if v960&int32(64) == v959 {
		v1002 = v959
		goto L238
	} else {
		goto L242
	}
L240:
	;
	goto L241
L241:
	;
	v972 = v797
	goto L244
L242:
	;
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 16, 4)))
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 64, 4)))
	if v966 == int32(0) {
		v1002 = v959
		goto L238
	} else {
		goto L243
	}
L243:
	;
	goto L241
L244:
	;
	v991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 60, 4)))
	v992 = int32(0)
	v993 = base.B2i32(v991 != v992)
	if v991 == v992 {
		v1002 = v993
		goto L238
	} else {
		goto L246
	}
L245:
	;
	v1002 = v993
	goto L238
L246:
	;
	v996 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 37, 1))))
	if v996&int32(2) == int32(0) {
		v972 = v991
		goto L244
	} else {
		goto L247
	}
L247:
	;
	goto L245
L248:
	;
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 16, 4)))
	v1033 = v1024
	goto L237
L249:
	;
	v1057 = int32(48)
	if v1052&v1057 != v1057 {
		goto L250
	} else {
		goto L251
	}
L250:
	;
	v1062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 64, 4)))
	if v1062 != 0 {
		v1189 = int32(0)
		v1199 = v944
		goto L207
	} else {
		goto L253
	}
L251:
	;
	goto L252
L252:
	;
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v1066 != 0 {
		goto L254
	} else {
		goto L255
	}
L253:
	;
	goto L252
L254:
	;
	v1068 = v1066
	goto L256
L255:
	;
	v1068 = int32(64)
	goto L256
L256:
	;
	v1070 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, int32(0), v1068, int32(0))
	mBase = m.M
	v1071 = m.ExcPending
	if v1071 != 0 {
		goto L6
	} else {
		goto L257
	}
L257:
	;
	if v1070 != 0 {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 8, 4))) = v1070
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 4, 4))) = v1070
	goto L260
L259:
	;
	goto L260
L260:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 4))) = v1070
	v1082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 32, 4)))
	v1088 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v833, v797, int32(0), int32(base.Ui32(v1082)>>(uint(int32(20))%32))&int32(1023), int32(-1), v776)
	mBase = m.M
	v1089 = m.ExcPending
	if v1089 != 0 {
		goto L6
	} else {
		goto L261
	}
L261:
	;
	v1090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 4)))
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 8, 4)))
	v1094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+int32(24))), 0, 4)))
	v1095 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 4, 2))))
	v1099 = v1088 + int32(4)
	v1100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 2, 2))))
	v1104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1099+v1100<<(uint(int32(1))%32))), 0, 2))))
	v1107 = v1095&int32(8191) + v1104&int32(16383)
	v1111 = (v1107 + int32(7)) & int32(65528)
	v1114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+int32(36))), 0, 4)))
	v1115 = v1111 + v1114
	if base.Ui32(v1094) < base.Ui32(v1115) {
		goto L263
	} else {
		goto L264
	}
L262:
	;
	v1137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 4, 2))))
	v1139 = v1137 & int32(8191)
	v1140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 2, 2))))
	v1144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1099+v1140<<(uint(int32(1))%32))), 0, 2))))
	v1147 = v1139 + v1144&int32(16383)
	if v1147 != 0 {
		goto L268
	} else {
		goto L269
	}
L263:
	;
	v1118 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v1090, v1107)
	mBase = m.M
	v1119 = m.ExcPending
	if v1119 != 0 {
		goto L6
	} else {
		goto L266
	}
L264:
	;
	v1126 = v1091
	v1127 = v1114
	v1128 = v1115
	goto L265
L265:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126+int32(36))), 0, 4))) = v1128
	v1136 = v1126 + v1127
	goto L262
L266:
	;
	if v1118 == int32(0) {
		v1136 = int32(0)
		goto L262
	} else {
		goto L267
	}
L267:
	;
	v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118+int32(36))), 0, 4)))
	v1126 = v1118
	v1127 = v1124
	v1128 = v1124 + v1111
	goto L265
L268:
	;
	base.MemoryCopy(m, v1136, v833-v1139, v1147)
	goto L270
L269:
	;
	goto L270
L270:
	;
	v1189 = v1088
	v1199 = v1136 + v1139
	goto L207
L271:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L272:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L273:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L274:
	;
	v1213 = v1210
	goto L276
L275:
	;
	v1213 = int32(0)
	goto L276
L276:
	;
	F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t(m, v926, v1213, v797, int32(0), l5)
	mBase = m.M
	v1216 = m.ExcPending
	if v1216 != 0 {
		goto L6
	} else {
		goto L277
	}
L277:
	;
	v1217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 24, 1))))
	if v1217&int32(64) != 0 {
		goto L278
	} else {
		goto L279
	}
L278:
	;
	if v1199 != 0 {
		goto L281
	} else {
		goto L282
	}
L279:
	;
	goto L280
L280:
	;
	v1354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 16, 4)))
	v1355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354)), 37, 1))))
	if v1355&int32(64) != 0 {
		goto L206
	} else {
		goto L304
	}
L281:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 16, 4))) = v926
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 4, 4))) = v797
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 168, 4)))
	v1225 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222)), 42, 1))))
	if int32(0) <= v1225 {
		goto L284
	} else {
		goto L285
	}
L282:
	;
	goto L283
L283:
	;
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 32, 4)))
	v1267 = int32(base.Ui32(v1265) >> (uint(int32(20)) % 32))
	if (v1267^v1265)&int32(1023) == int32(0) {
		goto L294
	} else {
		goto L295
	}
L284:
	;
	v1228 = int32(101)
	goto L286
L285:
	;
	v1228 = int32(99)
	goto L286
L286:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 8, 4))) = v1222 + v1228
	F__Z15btr_set_instantP11buf_block_tRK12dict_index_tP5mtr_t(m, v926, v797, l5)
	mBase = m.M
	v1232 = m.ExcPending
	if v1232 != 0 {
		goto L6
	} else {
		goto L287
	}
L287:
	;
	v1235 = F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t(m, v776+int32(4), v1199, v1189, l5)
	mBase = m.M
	v1236 = m.ExcPending
	if v1236 != 0 {
		goto L6
	} else {
		goto L288
	}
L288:
	;
	v1237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 4)))
	v1238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 8, 4)))
	if v1238 == int32(0) {
		goto L206
	} else {
		goto L289
	}
L289:
	;
	v1242 = v1238
	goto L290
L290:
	;
	v1262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1237, v1242)
	mBase = m.M
	v1264 = m.ExcPending
	if v1264 != 0 {
		goto L6
	} else {
		goto L292
	}
L291:
	;
	goto L206
L292:
	;
	if v1262 != 0 {
		v1242 = v1262
		goto L290
	} else {
		goto L293
	}
L293:
	;
	goto L291
L294:
	;
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 16, 4)))
	v1274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 64, 4)))
	if v1274 == int32(0) {
		goto L206
	} else {
		goto L297
	}
L295:
	;
	goto L296
L296:
	;
	v1277 = int32(1023)
	v1278 = v1267 & v1277
	v1280 = v1265 & v1277
	if base.Ui32(v1278) < base.Ui32(v1280) {
		goto L298
	} else {
		goto L299
	}
L297:
	;
	goto L296
L298:
	;
	v1285 = v1278 * int32(12)
	v1287 = v1278
	goto L301
L299:
	;
	v1325 = v1265
	v1326 = v1280
	goto L300
L300:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 32, 4))) = v1325&int32(-1072693249) | v1326<<(uint(int32(20))%32)
	v1352 = int32(base.Ui32(int32(base.Ui32(v1325)>>(uint(int32(10))%32))&int32(1023)+int32(7)) >> (uint(int32(3)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 36, 1))) = uint8(v1352)
	goto L206
L301:
	;
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 40, 4)))
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305+v1285)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1307)), 12, 8))) = int64(-8589934592)
	v1313 = v1287 + int32(1)
	v1314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 32, 4)))
	v1316 = v1314 & int32(1023)
	if base.Ui32(v1313) < base.Ui32(v1316) {
		v1285 = v1285 + int32(12)
		v1287 = v1313
		goto L301
	} else {
		goto L303
	}
L302:
	;
	v1325 = v1314
	v1326 = v1316
	goto L300
L303:
	;
	goto L302
L304:
	;
	v1358 = int64(56)
	v1360 = int64(65280)
	v1362 = int64(40)
	v1365 = int64(16711680)
	v1367 = int64(24)
	v1369 = int64(4278190080)
	v1371 = int64(8)
	v1392 = v835<<(uint(v1358)%64) | v835&v1360<<(uint(v1362)%64) | (v835&v1365<<(uint(v1367)%64) | v835&v1369<<(uint(v1371)%64)) | (int64(base.Ui64(v835)>>(uint(v1371)%64))&v1369 | int64(base.Ui64(v835)>>(uint(v1367)%64))&v1365 | (int64(base.Ui64(v835)>>(uint(v1362)%64))&v1360 | int64(base.Ui64(v835)>>(uint(v1358)%64))))
	if base.I32_wrap_i64(v1392) == int32(0) {
		goto L205
	} else {
		goto L305
	}
L305:
	;
	v1397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 0, 4)))
	if v1397 != 0 {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v1398 = v1210
	goto L308
L307:
	;
	v1398 = int32(0)
	goto L308
L308:
	;
	F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t(m, v926, v1398, v1392, l5)
	mBase = m.M
	v1400 = m.ExcPending
	if v1400 != 0 {
		goto L6
	} else {
		goto L309
	}
L309:
	;
	goto L206
L310:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L311:
	;
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v376, int32(0))
	mBase = m.M
	v1460 = m.ExcPending
	if v1460 != 0 {
		goto L6
	} else {
		goto L312
	}
L312:
	;
	v1461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 25, 1))))
	if v1461&int32(16) != 0 {
		goto L314
	} else {
		goto L315
	}
L313:
	;
	v1472 = F__Z21btr_level_list_removeRK11buf_block_tRK12dict_index_tP5mtr_t(m, v376, v375, l5)
	mBase = m.M
	v1473 = m.ExcPending
	if v1473 != 0 {
		goto L6
	} else {
		goto L320
	}
L314:
	;
	F__Z19rtr_node_ptr_deleteP9btr_cur_tP5mtr_t(m, v360+int32(-48), l5)
	mBase = m.M
	v1467 = m.ExcPending
	if v1467 != 0 {
		goto L6
	} else {
		goto L317
	}
L315:
	;
	goto L316
L316:
	;
	v1470 = F__Z23btr_cur_node_ptr_deleteP9btr_cur_tP5mtr_t(m, v360+int32(-48), l5)
	mBase = m.M
	v1471 = m.ExcPending
	if v1471 != 0 {
		goto L6
	} else {
		goto L318
	}
L317:
	;
	goto L313
L318:
	;
	if v1470 != 0 {
		goto L108
	} else {
		goto L319
	}
L319:
	;
	goto L313
L320:
	;
	if v1472 != 0 {
		goto L108
	} else {
		goto L321
	}
L321:
	;
	if v412 == int32(-1) {
		goto L322
	} else {
		goto L323
	}
L322:
	;
	v1476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1438)), 168, 4)))
	v1478 = v1476 + int32(99)
	v1479 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 42, 1))))
	if v1479 < int32(0) {
		goto L326
	} else {
		goto L327
	}
L323:
	;
	v1527 = int32(1)
	goto L324
L324:
	;
	F__Z19lock_update_discardPK11buf_block_tmS1_(m, v1438, v1527, v376)
	mBase = m.M
	v1529 = m.ExcPending
	if v1529 != 0 {
		goto L6
	} else {
		goto L332
	}
L325:
	;
	v1513 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1510+(v1476+v1508))), 0, 2))))
	v1514 = int32(8)
	v1527 = int32(base.Ui32((v1513<<(uint(v1514)%32)|int32(base.Ui32(v1513)>>(uint(v1514)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	goto L324
L326:
	;
	v1483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1486 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 97, 2))))
	v1487 = int32(8)
	if v1486 != 0 {
		goto L329
	} else {
		goto L330
	}
L327:
	;
	goto L328
L328:
	;
	v1499 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1478)), 0, 2))))
	v1500 = int32(8)
	v1508 = (v1499<<(uint(v1500)%32) | int32(base.Ui32(v1499)>>(uint(v1500)%32))) & int32(65535)
	v1510 = int32(-5)
	goto L325
L329:
	;
	v1497 = (v1483 - int32(1)) & (v1478 + (v1486<<(uint(v1487)%32)|int32(base.Ui32(v1486)>>(uint(v1487)%32)))&int32(65535))
	goto L331
L330:
	;
	v1497 = int32(0)
	goto L331
L331:
	;
	v1508 = v1497
	v1510 = int32(-4)
	goto L325
L332:
	;
	v1530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 25, 1))))
	if v1530&int32(16) != 0 {
		goto L333
	} else {
		goto L334
	}
L333:
	;
	F__Z22rtr_check_discard_pageP12dict_index_tP9btr_cur_tP11buf_block_t(m, v375, l2, v376)
	mBase = m.M
	v1534 = m.ExcPending
	if v1534 != 0 {
		goto L6
	} else {
		goto L336
	}
L334:
	;
	goto L335
L335:
	;
	v1535 = int32(0)
	v1537 = F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb(m, v375, v376, l5, v1535, v1535)
	mBase = m.M
	v1538 = m.ExcPending
	if v1538 != 0 {
		goto L6
	} else {
		goto L337
	}
L336:
	;
	goto L335
L337:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 12, 4))) = v1537
	if v1537 != 0 {
		goto L108
	} else {
		goto L338
	}
L338:
	;
	v1540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 20, 4)))
	v1541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 28, 4)))
	v1542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1541)), 0, 4)))
	if v1540 != v1542 {
		goto L108
	} else {
		goto L339
	}
L339:
	;
	v1544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1541)), 168, 4)))
	v1545 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 8, 8)))
	if v1545 != int64(-1) {
		goto L108
	} else {
		goto L340
	}
L340:
	;
	v1550 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544+int32(54))), 0, 2))))
	if v1550 != int32(256) {
		goto L108
	} else {
		goto L341
	}
L341:
	;
	v1553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	if v1553 != 0 {
		goto L342
	} else {
		goto L343
	}
L342:
	;
	v1554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 72, 4)))
	v1556 = v1554
	goto L344
L343:
	;
	v1556 = int32(0)
	goto L344
L344:
	;
	v1559 = F__Z16btr_lift_page_upP12dict_index_tP11buf_block_tP9que_thr_tP5mtr_tP7dberr_t(m, v375, v1438, v1556, l5, v360+int32(-52))
	mBase = m.M
	v1560 = m.ExcPending
	if v1560 != 0 {
		goto L6
	} else {
		goto L345
	}
L345:
	;
	goto L117
L346:
	;
	if v1659 == int32(0) {
		goto L356
	} else {
		goto L357
	}
L347:
	;
	goto L346
L348:
	;
	if v1616 == int32(0) {
		v1659 = v1608
		goto L347
	} else {
		goto L351
	}
L349:
	;
	v1640 = v1623
	v1641 = int32(116)
	goto L350
L350:
	;
	if base.Ui32(v1640) < base.Ui32(v1641) {
		v1659 = v1608
		goto L347
	} else {
		goto L352
	}
L351:
	;
	v1640 = (v1627 - int32(1)) & (v68 + v1623)
	v1641 = int32(112)
	goto L350
L352:
	;
	v1647 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1629+int32(40))), 0, 2))))
	v1648 = int32(8)
	if base.Ui32(v1640) <= base.Ui32((v1647<<(uint(v1648)%32)|int32(base.Ui32(v1647)>>(uint(v1648)%32)))&int32(65535)) {
		goto L353
	} else {
		goto L354
	}
L353:
	;
	v1656 = v1640 + v1629
	goto L355
L354:
	;
	v1656 = int32(0)
	goto L355
L355:
	;
	v1659 = v1656
	goto L347
L356:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(37)
	v2309 = int32(0)
	v2311 = v24
	goto L35
L357:
	;
	goto L358
L358:
	;
	v1666, v1666__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v24, int32(16), v1666, v1666__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 8))) = int64(0)
	base.Simd_p_v128_store(m, v24, int32(32), v1666, v1666__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v28
	v1676 = int32(1)
	v1677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	v1679 = base.B2i32(v1677 == int32(-1))
	if v1677 == int32(-1) {
		v1968 = v1676
		v1973 = v1679
		v1974 = v1659
		goto L37
	} else {
		goto L359
	}
L359:
	;
	v1680 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 25, 1))))
	if v1680&int32(16) != 0 {
		goto L360
	} else {
		goto L361
	}
L360:
	;
	v1683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 184, 4)))
	v1687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v1688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687)), 72, 4)))
	v1689 = F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t(m, v1683, int32(0), v24+int32(12), v1688, l5)
	mBase = m.M
	v1690 = m.ExcPending
	if v1690 != 0 {
		goto L6
	} else {
		goto L363
	}
L361:
	;
	goto L362
L362:
	;
	v1716 = F__Z19btr_page_get_fatherP5mtr_tP9btr_cur_t(m, l5, v24+int32(12))
	mBase = m.M
	v1717 = m.ExcPending
	if v1717 != 0 {
		goto L6
	} else {
		goto L367
	}
L363:
	;
	v1691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	v1692 = int32(0)
	v1697 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v1691, v28, v1692, v1692, int32(-1), v24+int32(184))
	mBase = m.M
	v1698 = m.ExcPending
	if v1698 != 0 {
		goto L6
	} else {
		goto L364
	}
L364:
	;
	v1699 = int32(0)
	v1705 = int32(152)
	base.Simd_p_fx177(m, v1691, v24)
	F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t(m, v24+int32(12), v1697, v1699, v30, v24+v1705, v1659, l5)
	mBase = m.M
	v1713 = m.ExcPending
	if v1713 != 0 {
		goto L6
	} else {
		goto L365
	}
L365:
	;
	v1968 = v1676
	v1973 = v1679
	v1974 = v1659
	goto L37
L366:
	;
	v2309 = int32(0)
	v2311 = v24
	goto L35
L367:
	;
	if v1716 == int32(0) {
		goto L368
	} else {
		goto L369
	}
L368:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(37)
	goto L366
L369:
	;
	goto L370
L370:
	;
	v1724 = F__Z23btr_cur_node_ptr_deleteP9btr_cur_tP5mtr_t(m, v24+int32(12), l5)
	mBase = m.M
	v1725 = m.ExcPending
	if v1725 != 0 {
		goto L6
	} else {
		goto L371
	}
L371:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1724
	if v1724 != 0 {
		goto L366
	} else {
		goto L372
	}
L372:
	;
	v1727 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 2))))
	v1728 = int32(8)
	v1734 = (v1727<<(uint(v1728)%32) | int32(base.Ui32(v1727)>>(uint(v1728)%32))) & int32(65535)
	v1737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v1738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 184, 4)))
	v1739 = F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm(m, v28, v1659, v1737, v1738, v1734)
	mBase = m.M
	v1740 = m.ExcPending
	if v1740 != 0 {
		goto L6
	} else {
		goto L373
	}
L373:
	;
	v1741 = F__Z28btr_insert_on_non_leaf_levelmP12dict_index_tmP8dtuple_tP5mtr_t(m, l3, v28, v1734+int32(1), v1739, l5)
	mBase = m.M
	v1742 = m.ExcPending
	if v1742 != 0 {
		goto L6
	} else {
		goto L374
	}
L374:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1741
	if v1741 != 0 {
		goto L366
	} else {
		goto L375
	}
L375:
	;
	v1968 = int32(0)
	v1973 = v1679
	v1974 = v1659
	goto L37
L376:
	;
	goto L41
L377:
	;
	v1772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 60, 4)))
	if v1772 == int32(0) {
		goto L39
	} else {
		goto L379
	}
L378:
	;
	goto L40
L379:
	;
	v1775 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1772)), 37, 1))))
	if v1775&int32(2) == int32(0) {
		v1752 = v1772
		goto L377
	} else {
		goto L380
	}
L380:
	;
	goto L378
L381:
	;
	F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t(m, l2, v81, l5)
	mBase = m.M
	v1804 = m.ExcPending
	if v1804 != 0 {
		goto L6
	} else {
		goto L382
	}
L382:
	;
	v1805 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l2, l5)
	mBase = m.M
	v1806 = m.ExcPending
	if v1806 != 0 {
		goto L6
	} else {
		goto L383
	}
L383:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1805
	v2309 = int32(0)
	v2311 = v24
	goto L35
L384:
	;
	v1835 = int32(101)
	goto L386
L385:
	;
	v1835 = int32(99)
	goto L386
L386:
	;
	v1836 = v30 + v1835
	v1839 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1836-int32(2))), 0, 2))))
	v1840 = int32(8)
	v1846 = (v1839<<(uint(v1840)%32) | int32(base.Ui32(v1839)>>(uint(v1840)%32))) & int32(65535)
	v1848 = int32(0)
	v1850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1852 = v1836 & (v1848 - v1850)
	v1853 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 42, 1))))
	if v1853 < v1848 {
		goto L389
	} else {
		goto L390
	}
L387:
	;
	if v187 != 0 {
		goto L395
	} else {
		goto L396
	}
L388:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(37)
	v2309 = int32(0)
	v2311 = v24
	goto L35
L389:
	;
	if v1839 == int32(0) {
		goto L388
	} else {
		goto L392
	}
L390:
	;
	v1863 = v1846
	v1864 = int32(116)
	goto L391
L391:
	;
	if base.Ui32(v1863) < base.Ui32(v1864) {
		goto L388
	} else {
		goto L393
	}
L392:
	;
	v1863 = (v1850 - int32(1)) & (v1846 + v1836)
	v1864 = int32(112)
	goto L391
L393:
	;
	v1868 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852+int32(40))), 0, 2))))
	v1869 = int32(8)
	if base.Ui32(v1863) <= base.Ui32((v1868<<(uint(v1869)%32)|int32(base.Ui32(v1868)>>(uint(v1869)%32)))&int32(65535)) {
		goto L387
	} else {
		goto L394
	}
L394:
	;
	goto L388
L395:
	;
	F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t(m, v29, v67, v28, int32(0), l5)
	mBase = m.M
	v1911 = m.ExcPending
	if v1911 != 0 {
		goto L6
	} else {
		goto L404
	}
L396:
	;
	if v212 == int32(0) {
		goto L397
	} else {
		goto L398
	}
L397:
	;
	v1885 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 1))))
	if v1885&int32(64) == int32(0) {
		goto L395
	} else {
		goto L400
	}
L398:
	;
	goto L399
L399:
	;
	v1894 = v1863 + v1852
	if v1894 == v68 {
		goto L38
	} else {
		goto L402
	}
L400:
	;
	v1890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v1891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1890)), 64, 4)))
	if v1891 == int32(0) {
		goto L395
	} else {
		goto L401
	}
L401:
	;
	goto L399
L402:
	;
	v1896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v1897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1896)), 36, 4)))
	v1903 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1894+v1897&int32(1)-int32(6))), 0, 1))))
	if v1903&int32(240) != int32(16) {
		goto L38
	} else {
		goto L403
	}
L403:
	;
	goto L395
L404:
	;
	v1912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
	if (int32(base.Ui32(v1912)>>(uint(int32(20))%32))^v1912)&int32(1023) == int32(0) {
		goto L406
	} else {
		goto L407
	}
L405:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v29
	v1931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 4)))
	v1934 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 42, 1))))
	if int32(0) <= v1934 {
		goto L411
	} else {
		goto L412
	}
L406:
	;
	v1920 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 1))))
	if v1920&int32(64) == int32(0) {
		goto L405
	} else {
		goto L409
	}
L407:
	;
	goto L408
L408:
	;
	F__ZN12dict_index_t19clear_instant_alterEv(m, v28)
	mBase = m.M
	goto L405
L409:
	;
	v1925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v1926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925)), 64, 4)))
	if v1926 == int32(0) {
		goto L405
	} else {
		goto L410
	}
L410:
	;
	goto L408
L411:
	;
	v1937 = int32(116)
	goto L413
L412:
	;
	v1937 = int32(112)
	goto L413
L413:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v1931 + v1937
	v2296 = int32(1)
	goto L36
L414:
	;
	v1965 = int32(0)
	v1968 = int32(1)
	v1973 = v1965
	v1974 = v1965
	goto L37
L415:
	;
	F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t(m, l2, v81, l5)
	mBase = m.M
	v2041 = m.ExcPending
	if v2041 != 0 {
		goto L6
	} else {
		goto L423
	}
L416:
	;
	v1992 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 25, 1))))
	if v1992&int32(16) != 0 {
		v2039 = v1988
		goto L415
	} else {
		goto L417
	}
L417:
	;
	v1995 = F__ZL21btr_node_ptr_max_sizePK12dict_index_t(m, v28)
	mBase = m.M
	v1996 = m.ExcPending
	if v1996 != 0 {
		goto L6
	} else {
		goto L418
	}
L418:
	;
	v1998 = base.AtomicLoad32_16u(m, v29, int32(178))
	v1999 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8)))
	if v1999 == int64(-1) {
		v2039 = v1988
		goto L415
	} else {
		goto L419
	}
L419:
	;
	v2003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v2004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4)))
	v2009 = base.I32_div_u_s(v2003*(v2004&int32(63)), int32(100))
	v2013 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(40))), 0, 2))))
	v2014 = int32(8)
	v2021 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 42, 1))))
	if int32(0) <= v2021 {
		goto L420
	} else {
		goto L421
	}
L420:
	;
	v2024 = int32(-125)
	goto L422
L421:
	;
	v2024 = int32(-120)
	goto L422
L422:
	;
	v2028 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(46))), 0, 2))))
	v2029 = int32(8)
	v2039 = base.B2i32(base.Ui32((v2013<<(uint(v2014)%32)|int32(base.Ui32(v2013)>>(uint(v2014)%32))+v2024-(v2028<<(uint(v2029)%32)|int32(base.Ui32(v2028)>>(uint(v2029)%32))))&int32(65535)) < base.Ui32(v2009+v1995))
	goto L415
L423:
	;
	if v1973 == int32(0) {
		goto L424
	} else {
		goto L425
	}
L424:
	;
	if v1968 == int32(0) {
		v2296 = int32(1)
		goto L36
	} else {
		goto L456
	}
L425:
	;
	v2046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 4)))
	v2047 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2046)), 42, 1))))
	if int32(0) <= v2047 {
		goto L426
	} else {
		goto L427
	}
L426:
	;
	v2050 = int32(-6)
	goto L428
L427:
	;
	v2050 = int32(-5)
	goto L428
L428:
	;
	v2051 = v1974 + v2050
	v2052 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 0, 1))))
	v2054 = v2052 | int32(16)
	v2055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 172, 4)))
	if v2055 != 0 {
		goto L429
	} else {
		goto L430
	}
L429:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 0, 1))) = uint8(v2054)
	goto L424
L430:
	;
	goto L431
L431:
	;
	v2057 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v2057&int32(1) == int32(0) {
		goto L432
	} else {
		goto L433
	}
L432:
	;
	v2062 = int32(255)
	if v2052&v2062 == v2054&v2062 {
		goto L424
	} else {
		goto L435
	}
L433:
	;
	goto L434
L434:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 0, 1))) = uint8(v2054)
	v2068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 4)))
	v2073 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v2073) {
		goto L437
	} else {
		goto L438
	}
L435:
	;
	goto L434
L436:
	;
	v2147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v2147&int32(1) != 0 {
		goto L424
	} else {
		goto L454
	}
L437:
	;
	v2076 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v29, int32(16), 8))), uint64(v2076))
	goto L436
L438:
	;
	goto L439
L439:
	;
	v2079 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	v2081 = v2079 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v2081)
	if v2079&int32(3) == int32(1) {
		goto L440
	} else {
		goto L441
	}
L440:
	;
	goto L436
L441:
	;
	v2087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v2087 == int32(0) {
		goto L440
	} else {
		goto L442
	}
L442:
	;
	v2092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v2095 = v2092
	v2096 = v2087 << (uint(int32(3)) % 32)
	goto L443
L443:
	;
	v2099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2095)), 0, 4)))
	if v2099 != v29 {
		goto L445
	} else {
		goto L446
	}
L444:
	;
	goto L440
L445:
	;
	v2131 = int32(8)
	v2134 = v2096 - v2131
	if v2134 != 0 {
		v2095 = v2095 + v2131
		v2096 = v2134
		goto L443
	} else {
		goto L453
	}
L446:
	;
	v2103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2095+int32(4))), 0, 4)))
	if v2103&int32(6) == int32(0) {
		goto L445
	} else {
		goto L447
	}
L447:
	;
	if v2103&int32(16) != 0 {
		goto L440
	} else {
		goto L448
	}
L448:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2095+int32(4))), 0, 4))) = v2103 | int32(16)
	v2115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v2115&int32(8) != 0 {
		goto L440
	} else {
		goto L449
	}
L449:
	;
	v2119 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v29, int32(16), 8)))))
	v2120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if base.Ui64(v2119) < base.Ui64(int64(2)) {
		goto L450
	} else {
		goto L451
	}
L450:
	;
	v2127 = int32(8)
	goto L452
L451:
	;
	v2127 = int32(0)
	goto L452
L452:
	;
	v2128 = v2120&int32(247) | v2127
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v2128)
	goto L436
L453:
	;
	goto L444
L454:
	;
	v2150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	v2151 = int32(1)
	v2153 = v2051 - v2068
	v2156 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l5, v2150, v29, v2151, v2151, v2153&int32(65535))
	mBase = m.M
	v2157 = m.ExcPending
	if v2157 != 0 {
		goto L6
	} else {
		goto L455
	}
L455:
	;
	v2158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2156)), 0, 1))) = uint8(v2158)
	v2160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2160)), 516, 4))) = v2156 - v2160 - int32(7)
	v2166 = v2153 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 2))) = uint16(v2166)
	goto L424
L456:
	;
	v2174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v2175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v2176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2175)), 168, 4)))
	v2177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2176)), 8, 8)))
	if v2177 != int64(-1) {
		goto L457
	} else {
		goto L458
	}
L457:
	;
	v2180 = int32(0)
	v2182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v2183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2174)), 24, 4)))
	v2188 = base.I32_div_u_s(v2182*(v2183&int32(63)), int32(100))
	v2191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2176+int32(40))), 0, 2))))
	v2192 = int32(8)
	v2199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2176)), 42, 1))))
	if v2180 <= v2199 {
		goto L460
	} else {
		goto L461
	}
L458:
	;
	goto L459
L459:
	;
	v2218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2174)), 20, 4)))
	v2219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2175)), 0, 4)))
	if v2218 != v2219 {
		goto L464
	} else {
		goto L465
	}
L460:
	;
	v2202 = int32(-125)
	goto L462
L461:
	;
	v2202 = int32(-120)
	goto L462
L462:
	;
	v2206 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2176+int32(46))), 0, 2))))
	v2207 = int32(8)
	if base.Ui32(v2188) <= base.Ui32((v2191<<(uint(v2192)%32)|int32(base.Ui32(v2191)>>(uint(v2192)%32))+v2202-(v2206<<(uint(v2207)%32)|int32(base.Ui32(v2206)>>(uint(v2207)%32))))&int32(65535)) {
		v2296 = v2180
		goto L36
	} else {
		goto L463
	}
L463:
	;
	goto L459
L464:
	;
	if v2039 != 0 {
		goto L467
	} else {
		goto L468
	}
L465:
	;
	goto L466
L466:
	;
	v2296 = int32(0)
	goto L36
L467:
	;
	v2222 = F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t(m, l2, int32(0), l5)
	mBase = m.M
	v2223 = m.ExcPending
	if v2223 != 0 {
		goto L6
	} else {
		goto L470
	}
L468:
	;
	goto L469
L469:
	;
	v2225 = v24 + int32(12)
	base.MemoryFill(m, v2225, int32(0), int32(140))
	v2231 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v2225)
	mBase = m.M
	v2232 = m.ExcPending
	if v2232 != 0 {
		goto L6
	} else {
		goto L471
	}
L470:
	;
	v2296 = v2222
	goto L36
L471:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4))) = int32(8923976)
	goto L472
L472:
	;
	v2237 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2231, v24+int32(152))
	mBase = m.M
	v2238 = m.ExcPending
	if v2238 != 0 {
		goto L474
	} else {
		goto L475
	}
L473:
	;
	v2270 = F__ZN2ib4warnD2Ev(m, v2231)
	mBase = m.M
	v2271 = m.ExcPending
	if v2271 != 0 {
		goto L6
	} else {
		goto L482
	}
L474:
	;
	v2263 = int32(m.ExcTag)
	v2264 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v2267 = F__ZN2ib4warnD2Ev(m, v2231)
	mBase = m.M
	v2268 = m.ExcPending
	if v2268 != 0 {
		goto L6
	} else {
		goto L481
	}
L475:
	;
	v2239 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v2237, v29)
	mBase = m.M
	v2240 = m.ExcPending
	if v2240 != 0 {
		goto L474
	} else {
		goto L476
	}
L476:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4))) = int32(8915903)
	v2245 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2239, v24+int32(152))
	mBase = m.M
	v2246 = m.ExcPending
	if v2246 != 0 {
		goto L474
	} else {
		goto L477
	}
L477:
	;
	v2249 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v2245, v28+int32(12))
	mBase = m.M
	v2250 = m.ExcPending
	if v2250 != 0 {
		goto L474
	} else {
		goto L478
	}
L478:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4))) = int32(8921030)
	v2255 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2249, v24+int32(152))
	mBase = m.M
	v2256 = m.ExcPending
	if v2256 != 0 {
		goto L474
	} else {
		goto L479
	}
L479:
	;
	v2257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v2260 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v2255, v2257+int32(12))
	mBase = m.M
	v2261 = m.ExcPending
	if v2261 != 0 {
		goto L474
	} else {
		goto L480
	}
L480:
	;
	goto L473
L481:
	;
	{
		m.ExcTag = uint32(v2263)
		m.ExcVals[0] = uint64(v2264)
		m.ExcPending = 1
	}
	goto L6
L482:
	;
	goto L466
L483:
	;
	v2323 = v2321
	goto L486
L484:
	;
	goto L485
L485:
	;
	v2367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2311)), 188, 4)))
	if v2367 == int32(0) {
		v2397 = v2309
		v2399 = v2311
		goto L2
	} else {
		goto L490
	}
L486:
	;
	v2343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2323)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v2320, v2323)
	mBase = m.M
	v2345 = m.ExcPending
	if v2345 != 0 {
		goto L6
	} else {
		goto L488
	}
L487:
	;
	goto L485
L488:
	;
	if v2343 != 0 {
		v2323 = v2343
		goto L486
	} else {
		goto L489
	}
L489:
	;
	goto L487
L490:
	;
	v2370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v2371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2370)), 28, 4)))
	v2372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2371)), 84, 4)))
	if base.Ui32(v2372) < base.Ui32(v2367) {
		goto L491
	} else {
		goto L492
	}
L491:
	;
	goto L494
L492:
	;
	goto L493
L493:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2371)), 84, 4))) = v2372 - v2367
	v2397 = v2309
	v2399 = v2311
	goto L2
L494:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8668937), int32(8595088), int32(487))
	mBase = m.M
	v2378 = m.ExcPending
	if v2378 != 0 {
		goto L496
	} else {
		goto L497
	}
L496:
	;
	m.ExcPending = 0
	m.G0 = v2311
	F__ZSt9terminatev(m)
	mBase = m.M
	v2384 = m.ExcPending
	if v2384 != 0 {
		goto L6
	} else {
		goto L498
	}
L497:
	;
	goto L1
L498:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z26fast_alter_partition_tableP3THDP5TABLEP10Alter_infoP15Alter_table_ctxP14HA_CREATE_INFOP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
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
	var v71 int64
	_ = v71
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int64
	_ = v99
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v487, v487__h uint64
	_, _ = v487, v487__h
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v549 int32
	_ = v549
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v590 int32
	_ = v590
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v651 int32
	_ = v651
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v690 int32
	_ = v690
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v715 int64
	_ = v715
	var v717 int32
	_ = v717
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v767, v767__h uint64
	_, _ = v767, v767__h
	var v772 int32
	_ = v772
	var v777 int32
	_ = v777
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v798, v798__h uint64
	_, _ = v798, v798__h
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v856 int32
	_ = v856
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v956 int32
	_ = v956
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v983 int64
	_ = v983
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1017, v1017__h uint64
	_, _ = v1017, v1017__h
	var v1022 int32
	_ = v1022
	var v1027 int32
	_ = v1027
	var v1031 int32
	_ = v1031
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1048 int32
	_ = v1048
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1087 int32
	_ = v1087
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1106 int32
	_ = v1106
	var v1108 int32
	_ = v1108
	var v1114 int32
	_ = v1114
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1126 int32
	_ = v1126
	var v1129 int32
	_ = v1129
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1154 int32
	_ = v1154
	var v1174 int32
	_ = v1174
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1179 int32
	_ = v1179
	var v1183 int32
	_ = v1183
	var v1214 int32
	_ = v1214
	var v1217 int32
	_ = v1217
	var v1219 int32
	_ = v1219
	var v1241 int32
	_ = v1241
	var v1244 int32
	_ = v1244
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1250 int32
	_ = v1250
	var v1281 int32
	_ = v1281
	var v1282 int32
	_ = v1282
	var v1289 int32
	_ = v1289
	var v1314 int32
	_ = v1314
	var v1322 int32
	_ = v1322
	var v1323 int32
	_ = v1323
	var v1327 int32
	_ = v1327
	var v1328 int32
	_ = v1328
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1332 int32
	_ = v1332
	var v1337 int32
	_ = v1337
	var v1338 int32
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1345 int32
	_ = v1345
	var v1346 int32
	_ = v1346
	var v1349 int32
	_ = v1349
	var v1353 int32
	_ = v1353
	var v1354 int32
	_ = v1354
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1362 int32
	_ = v1362
	var v1363 int32
	_ = v1363
	var v1367 int32
	_ = v1367
	var v1368 int32
	_ = v1368
	var v1370 int32
	_ = v1370
	var v1371 int32
	_ = v1371
	var v1372 int32
	_ = v1372
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1375 int32
	_ = v1375
	var v1376 int32
	_ = v1376
	var v1377 int32
	_ = v1377
	var v1379 int32
	_ = v1379
	var v1382 int32
	_ = v1382
	var v1383 int32
	_ = v1383
	var v1384 int32
	_ = v1384
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1392 int32
	_ = v1392
	var v1393 int32
	_ = v1393
	var v1394 int32
	_ = v1394
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1403 int32
	_ = v1403
	var v1405 int32
	_ = v1405
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1411 int32
	_ = v1411
	var v1414 int32
	_ = v1414
	var v1433 int32
	_ = v1433
	var v1435 int32
	_ = v1435
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1444 int32
	_ = v1444
	var v1458 int32
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1463 int32
	_ = v1463
	var v1480 int32
	_ = v1480
	var v1483 int32
	_ = v1483
	var v1484 int32
	_ = v1484
	var v1489 int32
	_ = v1489
	var v1490 int32
	_ = v1490
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1497 int32
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1500 int32
	_ = v1500
	var v1502 int32
	_ = v1502
	var v1504 int32
	_ = v1504
	var v1507 int32
	_ = v1507
	var v1508 int32
	_ = v1508
	var v1509 int32
	_ = v1509
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1531 int32
	_ = v1531
	var v1534 int32
	_ = v1534
	var v1538 int32
	_ = v1538
	var v1540 int32
	_ = v1540
	var v1544 int32
	_ = v1544
	var v1545 int32
	_ = v1545
	var v1547 int32
	_ = v1547
	var v1551 int32
	_ = v1551
	var v1553 int32
	_ = v1553
	var v1556 int32
	_ = v1556
	var v1560 int32
	_ = v1560
	var v1563 int32
	_ = v1563
	var v1565 int32
	_ = v1565
	var v1569 int32
	_ = v1569
	var v1570 int32
	_ = v1570
	var v1575 int32
	_ = v1575
	var v1585 int32
	_ = v1585
	var v1587 int32
	_ = v1587
	var v1590 int32
	_ = v1590
	var v1593 int32
	_ = v1593
	var v1595 int32
	_ = v1595
	var v1598 int32
	_ = v1598
	var v1599 int32
	_ = v1599
	var v1601 int32
	_ = v1601
	var v1608 int32
	_ = v1608
	var v1609 int32
	_ = v1609
	var v1612 int32
	_ = v1612
	var v1613 int32
	_ = v1613
	var v1614 int32
	_ = v1614
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1621 int32
	_ = v1621
	var v1634 int32
	_ = v1634
	var v1637 int32
	_ = v1637
	var v1641 int32
	_ = v1641
	var v1643 int32
	_ = v1643
	var v1647 int32
	_ = v1647
	var v1648 int32
	_ = v1648
	var v1650 int32
	_ = v1650
	var v1654 int32
	_ = v1654
	var v1656 int32
	_ = v1656
	var v1659 int32
	_ = v1659
	var v1663 int32
	_ = v1663
	var v1666 int32
	_ = v1666
	var v1668 int32
	_ = v1668
	var v1672 int32
	_ = v1672
	var v1673 int32
	_ = v1673
	var v1678 int32
	_ = v1678
	var v1688 int32
	_ = v1688
	var v1690 int32
	_ = v1690
	var v1693 int32
	_ = v1693
	var v1696 int32
	_ = v1696
	var v1698 int32
	_ = v1698
	var v1701 int32
	_ = v1701
	var v1702 int32
	_ = v1702
	var v1704 int32
	_ = v1704
	var v1711 int32
	_ = v1711
	var v1713 int32
	_ = v1713
	var v1717 int32
	_ = v1717
	var v1720 int32
	_ = v1720
	var v1724 int32
	_ = v1724
	var v1728 int32
	_ = v1728
	var v1731 int32
	_ = v1731
	var v1737 int32
	_ = v1737
	var v1738 int32
	_ = v1738
	var v1739 int32
	_ = v1739
	var v1740 int32
	_ = v1740
	var v1742 int32
	_ = v1742
	var v1747 int32
	_ = v1747
	var v1750 int32
	_ = v1750
	var v1751 int32
	_ = v1751
	var v1754 int32
	_ = v1754
	var v1755 int32
	_ = v1755
	var v1757 int32
	_ = v1757
	var v1759 int32
	_ = v1759
	var v1761 int32
	_ = v1761
	var v1764 int32
	_ = v1764
	var v1765 int32
	_ = v1765
	var v1766 int32
	_ = v1766
	var v1776 int32
	_ = v1776
	var v1779 int32
	_ = v1779
	var v1783 int32
	_ = v1783
	var v1785 int32
	_ = v1785
	var v1789 int32
	_ = v1789
	var v1790 int32
	_ = v1790
	var v1792 int32
	_ = v1792
	var v1796 int32
	_ = v1796
	var v1798 int32
	_ = v1798
	var v1801 int32
	_ = v1801
	var v1805 int32
	_ = v1805
	var v1808 int32
	_ = v1808
	var v1810 int32
	_ = v1810
	var v1814 int32
	_ = v1814
	var v1815 int32
	_ = v1815
	var v1820 int32
	_ = v1820
	var v1828 int32
	_ = v1828
	var v1830 int32
	_ = v1830
	var v1833 int32
	_ = v1833
	var v1836 int32
	_ = v1836
	var v1838 int32
	_ = v1838
	var v1843 int32
	_ = v1843
	var v1844 int32
	_ = v1844
	var v1847 int32
	_ = v1847
	var v1848 int32
	_ = v1848
	var v1849 int32
	_ = v1849
	var v1857 int32
	_ = v1857
	var v1860 int32
	_ = v1860
	var v1864 int32
	_ = v1864
	var v1866 int32
	_ = v1866
	var v1870 int32
	_ = v1870
	var v1871 int32
	_ = v1871
	var v1873 int32
	_ = v1873
	var v1877 int32
	_ = v1877
	var v1879 int32
	_ = v1879
	var v1882 int32
	_ = v1882
	var v1886 int32
	_ = v1886
	var v1889 int32
	_ = v1889
	var v1891 int32
	_ = v1891
	var v1895 int32
	_ = v1895
	var v1896 int32
	_ = v1896
	var v1901 int32
	_ = v1901
	var v1909 int32
	_ = v1909
	var v1911 int32
	_ = v1911
	var v1914 int32
	_ = v1914
	var v1917 int32
	_ = v1917
	var v1919 int32
	_ = v1919
	var v1926 int32
	_ = v1926
	var v1928 int32
	_ = v1928
	var v1932 int32
	_ = v1932
	var v1935 int32
	_ = v1935
	var v1939 int32
	_ = v1939
	var v1943 int32
	_ = v1943
	var v1946 int32
	_ = v1946
	var v1952 int32
	_ = v1952
	var v1953 int32
	_ = v1953
	var v1954 int32
	_ = v1954
	var v1955 int32
	_ = v1955
	var v1957 int32
	_ = v1957
	var v1975 int32
	_ = v1975
	var v1985 int32
	_ = v1985
	var v1988 int32
	_ = v1988
	var v1993 int32
	_ = v1993
	var v1994 int32
	_ = v1994
	var v1995 int32
	_ = v1995
	var v2001 int32
	_ = v2001
	var v2002 int32
	_ = v2002
	var v2003 int32
	_ = v2003
	var v2012 int32
	_ = v2012
	var v2015 int32
	_ = v2015
	var v2018 int32
	_ = v2018
	var v2022 int32
	_ = v2022
	var v2025 int32
	_ = v2025
	var v2029 int32
	_ = v2029
	var v2035 int32
	_ = v2035
	var v2036 int32
	_ = v2036
	var v2037 int32
	_ = v2037
	var v2038 int32
	_ = v2038
	var v2039 int32
	_ = v2039
	var v2043 int32
	_ = v2043
	var v2045 int32
	_ = v2045
	var v2049 int32
	_ = v2049
	var v2050 int32
	_ = v2050
	var v2056 int32
	_ = v2056
	var v2074 int32
	_ = v2074
	var v2077 int32
	_ = v2077
	var v2078 int32
	_ = v2078
	var v2079 int32
	_ = v2079
	var v2083 int32
	_ = v2083
	var v2114 int32
	_ = v2114
	var v2139 int32
	_ = v2139
	var v2141 int32
	_ = v2141
	var v2163 int32
	_ = v2163
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2168 int32
	_ = v2168
	var v2172 int32
	_ = v2172
	var v2203 int32
	_ = v2203
	var v2204 int32
	_ = v2204
	var v2211 int32
	_ = v2211
	var v2236 int32
	_ = v2236
	var v2240 int32
	_ = v2240
	var v2244 int32
	_ = v2244
	var v2245 int32
	_ = v2245
	var v2250 int32
	_ = v2250
	var v2253 int32
	_ = v2253
	var v2254 int32
	_ = v2254
	var v2255 int32
	_ = v2255
	var v2257 int32
	_ = v2257
	var v2261 int32
	_ = v2261
	var v2262 int32
	_ = v2262
	var v2263 int32
	_ = v2263
	var v2264 int32
	_ = v2264
	var v2267 int32
	_ = v2267
	var v2268 int32
	_ = v2268
	var v2269 int32
	_ = v2269
	var v2270 int32
	_ = v2270
	var v2271 int32
	_ = v2271
	var v2274 int32
	_ = v2274
	var v2279 int32
	_ = v2279
	var v2280 int32
	_ = v2280
	var v2282 int32
	_ = v2282
	var v2283 int32
	_ = v2283
	var v2284 int32
	_ = v2284
	var v2285 int32
	_ = v2285
	var v2288 int32
	_ = v2288
	var v2289 int32
	_ = v2289
	var v2292 int32
	_ = v2292
	var v2293 int32
	_ = v2293
	var v2294 int32
	_ = v2294
	var v2296 int32
	_ = v2296
	var v2298 int32
	_ = v2298
	var v2299 int32
	_ = v2299
	var v2300 int32
	_ = v2300
	var v2305 int32
	_ = v2305
	var v2307 int32
	_ = v2307
	var v2311 int32
	_ = v2311
	var v2312 int32
	_ = v2312
	var v2313 int32
	_ = v2313
	var v2314 int32
	_ = v2314
	var v2319 int32
	_ = v2319
	var v2320 int32
	_ = v2320
	var v2322 int32
	_ = v2322
	var v2323 int32
	_ = v2323
	var v2325 int32
	_ = v2325
	var v2330 int32
	_ = v2330
	var v2332 int32
	_ = v2332
	var v2333 int32
	_ = v2333
	var v2334 int32
	_ = v2334
	var v2339 int32
	_ = v2339
	var v2340 int32
	_ = v2340
	var v2341 int32
	_ = v2341
	var v2343 int32
	_ = v2343
	var v2344 int32
	_ = v2344
	var v2347 int32
	_ = v2347
	var v2348 int32
	_ = v2348
	var v2375 int32
	_ = v2375
	var v2378 int32
	_ = v2378
	var v2379 int64
	_ = v2379
	var v2380 int64
	_ = v2380
	var v2383 int32
	_ = v2383
	var v2384 int32
	_ = v2384
	var v2385 int32
	_ = v2385
	var v2389 int64
	_ = v2389
	var v2394 int32
	_ = v2394
	var v2395 int32
	_ = v2395
	var v2397 int64
	_ = v2397
	var v2398 int64
	_ = v2398
	var v2401 int64
	_ = v2401
	var v2404 int32
	_ = v2404
	var v2405 int32
	_ = v2405
	var v2406 int32
	_ = v2406
	var v2409 int32
	_ = v2409
	var v2411 int32
	_ = v2411
	var v2414 int32
	_ = v2414
	var v2415 int32
	_ = v2415
	var v2416 int64
	_ = v2416
	var v2419 int32
	_ = v2419
	var v2422 int32
	_ = v2422
	var v2423 int32
	_ = v2423
	var v2428 int32
	_ = v2428
	var v2429 int32
	_ = v2429
	var v2438 int32
	_ = v2438
	var v2440 int32
	_ = v2440
	var v2441 int32
	_ = v2441
	var v2450 int32
	_ = v2450
	var v2476 int32
	_ = v2476
	var v2479 int32
	_ = v2479
	var v2481 int32
	_ = v2481
	var v2505 int32
	_ = v2505
	var v2508 int32
	_ = v2508
	var v2510 int32
	_ = v2510
	var v2531 int32
	_ = v2531
	var v2534 int32
	_ = v2534
	var v2559 int32
	_ = v2559
	var v2562 int32
	_ = v2562
	var v2567 int32
	_ = v2567
	var v2569 int32
	_ = v2569
	v7 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(1296)
	m.G0 = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 4))) = l2
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 660, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4))) = l4
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 144, 4)))
	switch v36 - int32(2) {
	case 0, 4:
		goto L2
	default:
		v41 = v35
		goto L1
	}
L1:
	;
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 664, 4)))
	v44 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4))) = v44
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 80, 8))) = int64(0)
	v51, v51__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v26, int32(32), v51, v51__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4))) = l1
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 236, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 8))) = v56
	F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m, l0, l5, v44)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v41 = v35 | int32(1)
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 812, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, v63)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 9, 1))))
	if v68&int32(128) != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v71 | int64(268435456)
	goto L8
L7:
	;
	goto L8
L8:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 8)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 608, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32, int64) int64)(m, v75, v76)
	mBase = m.M
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4)))
	if v79&int64(16384) == int64(0) {
		goto L15
	} else {
		goto L16
	}
L9:
	;
	m.G0 = v26 + int32(1296)
	return v2569
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v42
	v2559 = int32(1)
	v2562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(232))), 0, 4)))
	if v2562 == int32(0) {
		v2569 = v2559
		goto L9
	} else {
		goto L554
	}
L11:
	;
	v2531 = int32(1)
	F__ZL23handle_alter_part_errorP18st_lock_param_typebbbb(m, v26+int32(24), v2510, v2531, v2508, v2531)
	mBase = m.M
	v2534 = m.ExcPending
	if v2534 != 0 {
		goto L3
	} else {
		goto L553
	}
L12:
	;
	F__ZL23handle_alter_part_errorP18st_lock_param_typebbbb(m, v26+int32(24), v2481, int32(0), v2479, int32(1))
	mBase = m.M
	v2505 = m.ExcPending
	if v2505 != 0 {
		goto L3
	} else {
		goto L552
	}
L13:
	;
	F__ZL23handle_alter_part_errorP18st_lock_param_typebbbb(m, v26+int32(24), v2450, int32(0), v2450, int32(1))
	mBase = m.M
	v2476 = m.ExcPending
	if v2476 != 0 {
		goto L3
	} else {
		goto L551
	}
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v42
	v2375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(232))), 0, 4)))
	if v2375 != 0 {
		goto L526
	} else {
		goto L527
	}
L15:
	;
	v99 = base.I64_extend_i32_u(v80)
	if v99&int64(4) != int64(0) {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	if v80&int32(32768) != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v90 = F__Z15mysql_write_frmP18st_lock_param_typej(m, v26+int32(24), int32(1))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L3
	} else {
		goto L18
	}
L18:
	;
	if v90 != 0 {
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v95 = F__ZL23mysql_change_partitionsP18st_lock_param_typeb(m, v26+int32(24), int32(1))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	if v95 == int32(0) {
		goto L14
	} else {
		goto L21
	}
L21:
	;
	goto L10
L22:
	;
	v104 = int32(0)
	v107 = F__ZL18write_log_drop_frmP18st_lock_param_typeP16st_ddl_log_state(m, v26+int32(24), v32)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L3
	} else {
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	if v99&int64(16384) != int64(0) {
		goto L106
	} else {
		goto L107
	}
L25:
	;
	F__Z30log_partition_alter_to_ddl_logP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L3
	} else {
		goto L96
	}
L26:
	;
	v2508 = v432
	v2510 = int32(0)
	goto L11
L27:
	;
	if v107 != 0 {
		v432 = v104
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v112 = F__Z15mysql_write_frmP18st_lock_param_typej(m, v26+int32(24), int32(1))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L3
	} else {
		goto L29
	}
L29:
	;
	if v112 != 0 {
		v432 = v104
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v116 = F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m, l0, l1, int32(2))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L3
	} else {
		goto L31
	}
L31:
	;
	if v116 != 0 {
		v2508 = v104
		v2510 = int32(0)
		goto L11
	} else {
		goto L32
	}
L32:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1168, 4))) = v119
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v122 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 108, 4))) = v122
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
	v134 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v26+int32(112), int32(512), v130, v131, int32(8951523), v122)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L3
	} else {
		goto L33
	}
L33:
	;
	F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb(m, v26+int32(640), v26+int32(24), int32(0))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L3
	} else {
		goto L34
	}
L34:
	;
	v144 = F___pthread_mutex_lock(m, int32(27498744))
	mBase = m.M
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	v150 = int32(0)
	v153 = F__ZL26log_drop_or_convert_actionP18st_lock_param_typePjPKcS3_b15log_action_enum(m, v145, v26+int32(108), v26+int32(112), v150, v150, v150)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L3
	} else {
		goto L36
	}
L35:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	if v356 != 0 {
		goto L81
	} else {
		goto L82
	}
L36:
	;
	if v153 != 0 {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 108, 4)))
	base.MemoryFill(m, v26+int32(1200), int32(0), int32(96))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1272, 4))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1288, 4))) = int32(3)
	v164 = int32(27399392)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1192, 4))) = v164
	v167 = F_strlen(m, v164)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1196, 4))) = v167
	v170 = v26 + int32(112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1176, 4))) = v170
	v174 = F_strlen(m, v170)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1180, 4))) = v174
	v177 = v26 + int32(640)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1184, 4))) = v177
	v181 = F_strlen(m, v177)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1188, 4))) = v181
	v187 = F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m, v26+int32(1176), v26+int32(1172))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L3
	} else {
		goto L38
	}
L38:
	;
	if v187 != 0 {
		goto L35
	} else {
		goto L39
	}
L39:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1172, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 8, 4))) = v190
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4))) = v190
	goto L40
L40:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4))) = v195
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v201 = F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m, v197, int32(0), v26+int32(1168))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L3
	} else {
		goto L41
	}
L41:
	;
	if v201 != 0 {
		goto L35
	} else {
		goto L42
	}
L42:
	;
	if v121 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v207 = v121
	goto L46
L44:
	;
	goto L45
L45:
	;
	v266 = F___pthread_mutex_unlock(m, int32(27498744))
	mBase = m.M
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 208, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	v272 = v268
	goto L57
L46:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 12, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 4, 4)))
	v230 = int32(27498776)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 4, 4))) = v231
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v207
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 8, 4)))
	if v235 != 0 {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L45
L48:
	;
	if v226 != 0 {
		v207 = v226
		goto L46
	} else {
		goto L56
	}
L49:
	;
	if v229 != 0 {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4))) = v229
	goto L49
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v229
	goto L49
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8, 4))) = v235
	goto L55
L54:
	;
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 12, 4))) = int32(1)
	goto L48
L56:
	;
	goto L47
L57:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 344, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 352, 4)))
	v296 = int32(0)
	v298 = m.G0
	v300 = v298 - int32(400)
	m.G0 = v300
	v302 = int32(192)
	v303 = F_strmake(m, v300, v294, v302)
	mBase = m.M
	v307 = F_strmake(m, v303+int32(1), v295, v302)
	mBase = m.M
	if v272 == v296 {
		v328 = v296
		goto L60
	} else {
		goto L61
	}
L58:
	;
	v346 = int32(1)
	v350 = F__Z15mysql_write_frmP18st_lock_param_typej(m, v26+int32(24), int32(2))
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L3
	} else {
		goto L79
	}
L59:
	;
	if v328 != 0 {
		goto L68
	} else {
		goto L69
	}
L60:
	;
	m.G0 = v300 + int32(400)
	goto L59
L61:
	;
	v312 = v307 - v300 + int32(1)
	v313 = v272
	goto L62
L62:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 340, 4)))
	if v319 != v312 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v328 = v296
	goto L60
L64:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 8, 4)))
	if v323 != 0 {
		v313 = v323
		goto L62
	} else {
		goto L67
	}
L65:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 336, 4)))
	v322 = F_memcmp(m, v321, v300, v312)
	mBase = m.M
	if v322 != 0 {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v328 = v313
	goto L60
L67:
	;
	goto L63
L68:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 476, 4)))
	if v332 != 0 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	goto L58
L71:
	;
	v333 = int32(1)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 224, 4)))
	v335 = F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m, v267, v334, v328)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L3
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 8, 4)))
	if v343 != 0 {
		v272 = v343
		goto L57
	} else {
		goto L78
	}
L74:
	;
	if v335 != 0 {
		v2508 = v104
		v2510 = v333
		goto L11
	} else {
		goto L75
	}
L75:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4, 4)))
	v338 = F__ZN7handler8ha_closeEv(m, v337)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L3
	} else {
		goto L76
	}
L76:
	;
	if v338 != 0 {
		v2508 = v104
		v2510 = v333
		goto L11
	} else {
		goto L77
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 476, 4))) = int32(0)
	goto L73
L78:
	;
	goto L70
L79:
	;
	if v350 == int32(0) {
		goto L25
	} else {
		goto L80
	}
L80:
	;
	v2508 = int32(1)
	v2510 = v346
	goto L11
L81:
	;
	v358 = v356
	goto L84
L82:
	;
	goto L83
L83:
	;
	v420 = F___pthread_mutex_unlock(m, int32(27498744))
	mBase = m.M
	v421 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4))) = v421
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = v121
	F_my_error(m, int32(1565), v421, v421)
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L3
	} else {
		goto L95
	}
L84:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 12, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 4, 4)))
	v384 = int32(27498776)
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 4, 4))) = v385
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v358
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 8, 4)))
	if v389 != 0 {
		goto L88
	} else {
		goto L89
	}
L85:
	;
	goto L83
L86:
	;
	if v380 != 0 {
		v358 = v380
		goto L84
	} else {
		goto L94
	}
L87:
	;
	if v383 != 0 {
		goto L91
	} else {
		goto L92
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 4, 4))) = v383
	goto L87
L89:
	;
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v383
	goto L87
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 8, 4))) = v389
	goto L93
L92:
	;
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 12, 4))) = int32(1)
	goto L86
L94:
	;
	goto L85
L95:
	;
	v432 = v421
	goto L26
L96:
	;
	v460 = F__ZL21mysql_drop_partitionsP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L3
	} else {
		goto L97
	}
L97:
	;
	if v460 != 0 {
		v2508 = v104
		v2510 = v346
		goto L11
	} else {
		goto L98
	}
L98:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	F__ZL19write_log_completedP16st_ddl_log_stateb(m, v462)
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L3
	} else {
		goto L99
	}
L99:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 4059, 1))))
	if v466&int32(4) == int32(0) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v471 = int32(0)
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v475 = F__Z13write_bin_logP3THDbPKcmb(m, l0, v471, v472, v473, v471)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L3
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v479 = F__ZL29alter_partition_lock_handlingP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v480 = m.ExcPending
	if v480 != 0 {
		goto L3
	} else {
		goto L104
	}
L103:
	;
	goto L102
L104:
	;
	if v479 == int32(0) {
		goto L14
	} else {
		goto L105
	}
L105:
	;
	goto L10
L106:
	;
	v487, v487__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v26, int32(640), v487, v487__h)
	v493 = F__Z15mysql_write_frmP18st_lock_param_typej(m, v26+int32(24), int32(8))
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L3
	} else {
		goto L110
	}
L107:
	;
	goto L108
L108:
	;
	if v99&int64(8192) != int64(0) {
		goto L177
	} else {
		goto L178
	}
L109:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	v766 = int32(0)
	base.Simd_p_fx156(m, v765, v26)
	v772 = int32(1)
	F__ZL23handle_alter_part_errorP18st_lock_param_typebbbb(m, v26+int32(24), v772, v772, v766, v766)
	mBase = m.M
	v777 = m.ExcPending
	if v777 != 0 {
		goto L3
	} else {
		goto L172
	}
L110:
	;
	if v493 != 0 {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	v498 = F__ZL18write_log_drop_frmP18st_lock_param_typeP16st_ddl_log_state(m, v26+int32(24), v497)
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L3
	} else {
		goto L112
	}
L112:
	;
	if v498 != 0 {
		goto L109
	} else {
		goto L113
	}
L113:
	;
	v503 = F__Z15mysql_write_frmP18st_lock_param_typej(m, v26+int32(24), int32(33))
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L3
	} else {
		goto L114
	}
L114:
	;
	if v503 != 0 {
		goto L109
	} else {
		goto L115
	}
L115:
	;
	v506 = F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m, l0, l1, int32(2))
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L3
	} else {
		goto L116
	}
L116:
	;
	if v506 != 0 {
		goto L109
	} else {
		goto L117
	}
L117:
	;
	v510 = F__ZL27write_log_convert_partitionP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L3
	} else {
		goto L118
	}
L118:
	;
	if v510 != 0 {
		goto L109
	} else {
		goto L119
	}
L119:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4)))
	v515 = F__ZL17alter_close_tableP18st_lock_param_type(m, v512, v514)
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		goto L3
	} else {
		goto L120
	}
L120:
	;
	if v515 != 0 {
		goto L109
	} else {
		goto L121
	}
L121:
	;
	v517 = int32(0)
	v518 = m.G0
	v520 = v518 - int32(1616)
	m.G0 = v520
	v524 = v26 + int32(24)
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 24, 4)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 20, 4)))
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 40, 4)))
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 660, 4)))
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 312, 4)))
	v530 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, v517, v526, v529)
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L3
	} else {
		goto L122
	}
L122:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 40, 4)))
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 360, 4)))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 36, 4)))
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 44, 4)))
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 52, 4)))
	v543 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v520+int32(48), int32(512), v539, v540, int32(8951523), int32(0))
	mBase = m.M
	v544 = m.ExcPending
	if v544 != 0 {
		goto L3
	} else {
		goto L123
	}
L123:
	;
	v549 = v528 + int32(16)
	goto L125
L124:
	;
	m.G0 = v520 + int32(1616)
	if v690 != 0 {
		goto L109
	} else {
		goto L157
	}
L125:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 4)))
	if v570 == int32(18584248) {
		v690 = v517
		goto L124
	} else {
		goto L127
	}
L126:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 56, 4)))
	v580 = F__Z21tablename_to_filenamePKcPcm(m, v577, v520+int32(1104))
	mBase = m.M
	v581 = m.ExcPending
	if v581 != 0 {
		goto L3
	} else {
		goto L129
	}
L127:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 4, 4)))
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 84, 4)))
	if v574 != int32(2) {
		v549 = v570
		goto L125
	} else {
		goto L128
	}
L128:
	;
	goto L126
L129:
	;
	v582 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 40, 4))) = v582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 32, 4))) = int32(8911911)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 36, 4))) = v520 + int32(1104)
	v590 = v520 + int32(576)
	v595 = m.G0
	v597 = v595 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 12, 4))) = v520 + int32(32)
	if v534 == v582 {
		v627 = v590
		goto L132
	} else {
		goto L133
	}
L130:
	;
	v690 = int32(1)
	goto L124
L131:
	;
	if v627-(v520+int32(576)) == int32(512) {
		goto L145
	} else {
		goto L146
	}
L132:
	;
	v632 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627)), 0, 1))) = uint8(v632)
	goto L131
L133:
	;
	v601 = v520 + int32(1088)
	v602 = v590
	v604 = v534
	goto L134
L134:
	;
	if v602 == v601 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v627 = v608
	goto L132
L136:
	;
	v627 = v601
	goto L132
L137:
	;
	goto L138
L138:
	;
	v608 = v602
	v610 = v604
	goto L140
L139:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 12, 4))) = v622 + int32(4)
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4)))
	if v626 != 0 {
		v602 = v608
		v604 = v626
		goto L134
	} else {
		goto L144
	}
L140:
	;
	v613 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 1))) = uint8(v613)
	if v613 == int32(0) {
		goto L139
	} else {
		goto L142
	}
L141:
	;
	v627 = v601
	goto L132
L142:
	;
	v617 = int32(1)
	v620 = v608 + v617
	if v620 != v601 {
		v608 = v620
		v610 = v610 + v617
		goto L140
	} else {
		goto L143
	}
L143:
	;
	goto L141
L144:
	;
	goto L135
L145:
	;
	v640 = v520 + int32(1104)
	v643 = F_strlen(m, v640)
	mBase = m.M
	v644 = F_strlen(m, v534)
	mBase = m.M
	if base.Ui32(v644) < base.Ui32(v643) {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	goto L147
L147:
	;
	v656 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v530, v520+int32(576), v520+int32(48))
	mBase = m.M
	v657 = m.ExcPending
	if v657 != 0 {
		goto L3
	} else {
		goto L152
	}
L148:
	;
	v646 = v640
	goto L150
L149:
	;
	v646 = v534
	goto L150
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4))) = v646
	F_my_error(m, int32(1680), int32(0), v520)
	mBase = m.M
	v651 = m.ExcPending
	if v651 != 0 {
		goto L3
	} else {
		goto L151
	}
L151:
	;
	goto L130
L152:
	;
	if v656 == int32(0) {
		v690 = v517
		goto L124
	} else {
		goto L153
	}
L153:
	;
	v660 = m.G1
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660+int32(368))), 0, 4)))
	goto L154
L154:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 24, 4))) = v664
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 20, 4))) = v520 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 16, 4))) = v520 + int32(576)
	F_my_error(m, int32(1025), int32(0), v520+int32(16))
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L3
	} else {
		goto L155
	}
L155:
	;
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 40, 4)))
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 4, 4)))
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 4)))
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 40, 4)))
	m.T0[v682].(func(*base.Module, int32, int32, int32))(m, v679, v656, int32(0))
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L3
	} else {
		goto L156
	}
L156:
	;
	goto L130
L157:
	;
	v698 = F__ZL18write_log_drop_frmP18st_lock_param_typeP16st_ddl_log_state(m, v26+int32(24), v26+int32(640))
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L3
	} else {
		goto L158
	}
L158:
	;
	if v698 != 0 {
		goto L109
	} else {
		goto L159
	}
L159:
	;
	v703 = F__Z15mysql_write_frmP18st_lock_param_typej(m, v26+int32(24), int32(18))
	mBase = m.M
	v704 = m.ExcPending
	if v704 != 0 {
		goto L3
	} else {
		goto L160
	}
L160:
	;
	if v703 != 0 {
		goto L109
	} else {
		goto L161
	}
L161:
	;
	F__Z30log_partition_alter_to_ddl_logP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v708 = m.ExcPending
	if v708 != 0 {
		goto L3
	} else {
		goto L162
	}
L162:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v710 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 4059, 1))))
	if v710&int32(4) == int32(0) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v715 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = v715
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	F__Z18ddl_log_update_xidP16st_ddl_log_statey(m, v717, v715)
	mBase = m.M
	v719 = m.ExcPending
	if v719 != 0 {
		goto L3
	} else {
		goto L166
	}
L164:
	;
	goto L165
L165:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v729)
	mBase = m.M
	v731 = m.ExcPending
	if v731 != 0 {
		goto L3
	} else {
		goto L168
	}
L166:
	;
	v720 = int32(0)
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v724 = F__Z13write_bin_logP3THDbPKcmb(m, l0, v720, v721, v722, v720)
	mBase = m.M
	v725 = m.ExcPending
	if v725 != 0 {
		goto L3
	} else {
		goto L167
	}
L167:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = int64(0)
	goto L165
L168:
	;
	v734 = F__Z14ddl_log_revertP3THDP16st_ddl_log_state(m, l0, v26+int32(640))
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L3
	} else {
		goto L169
	}
L169:
	;
	v738 = F__ZL29alter_partition_lock_handlingP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v739 = m.ExcPending
	if v739 != 0 {
		goto L3
	} else {
		goto L170
	}
L170:
	;
	if v738 == int32(0) {
		goto L14
	} else {
		goto L171
	}
L171:
	;
	goto L10
L172:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v26+int32(640))
	mBase = m.M
	v781 = m.ExcPending
	if v781 != 0 {
		goto L3
	} else {
		goto L173
	}
L173:
	;
	v784 = F__Z14ddl_log_revertP3THDP16st_ddl_log_state(m, l0, v26+int32(112))
	mBase = m.M
	v785 = m.ExcPending
	if v785 != 0 {
		goto L3
	} else {
		goto L174
	}
L174:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v786 == int32(0) {
		goto L10
	} else {
		goto L175
	}
L175:
	;
	v792 = F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m, l0+int32(10564), l0, int32(0))
	mBase = m.M
	v793 = m.ExcPending
	if v793 != 0 {
		goto L3
	} else {
		goto L176
	}
L176:
	;
	goto L10
L177:
	;
	v798, v798__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v26, int32(640), v798, v798__h)
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 148, 4)))
	v804 = F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m, l0, l1, int32(2))
	mBase = m.M
	v805 = m.ExcPending
	if v805 != 0 {
		goto L3
	} else {
		goto L180
	}
L178:
	;
	goto L179
L179:
	;
	if v99&int64(2) == int64(0) {
		goto L238
	} else {
		goto L239
	}
L180:
	;
	if v804 != 0 {
		goto L10
	} else {
		goto L181
	}
L181:
	;
	v807 = F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m, l0, v802, int32(42))
	mBase = m.M
	v808 = m.ExcPending
	if v808 != 0 {
		goto L3
	} else {
		goto L182
	}
L182:
	;
	if v807 != 0 {
		goto L10
	} else {
		goto L183
	}
L183:
	;
	v809 = int32(0)
	v811 = F__Z28compare_table_with_partitionP3THDP5TABLES2_P17partition_elementj(m, l0, v802, l1, v809, v809)
	mBase = m.M
	v812 = m.ExcPending
	if v812 != 0 {
		goto L3
	} else {
		goto L184
	}
L184:
	;
	if v811 != 0 {
		goto L10
	} else {
		goto L185
	}
L185:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v814 = int32(148)
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813+v814)), 0, 4)))
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v814)), 0, 4)))
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(48))), 0, 4)))
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822+int32(2536))), 0, 4)))
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825+int32(252))), 0, 4)))
	v829 = m.G0
	v831 = v829 - int32(16)
	m.G0 = v831
	v833 = int32(1)
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 660, 4)))
	v837 = int32(0)
	v841 = F__ZN14partition_info13get_part_elemERK19Lex_ident_partitionPcmPj(m, v834, v828+int32(56), v837, v837, v831+int32(12))
	mBase = m.M
	v842 = m.ExcPending
	if v842 != 0 {
		goto L3
	} else {
		goto L187
	}
L186:
	;
	m.G0 = v831 + int32(16)
	if v856 != 0 {
		goto L10
	} else {
		goto L194
	}
L187:
	;
	if v841 == int32(0) {
		v856 = v833
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 12, 4)))
	if v845 == int32(-1) {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v849 = int32(0)
	F_my_error(m, int32(1734), v849, v849)
	mBase = m.M
	v852 = m.ExcPending
	if v852 != 0 {
		goto L3
	} else {
		goto L192
	}
L190:
	;
	goto L191
L191:
	;
	v853 = F__Z26verify_data_with_partitionP5TABLES0_j(m, v816, v819, v845)
	mBase = m.M
	v854 = m.ExcPending
	if v854 != 0 {
		goto L3
	} else {
		goto L193
	}
L192:
	;
	v856 = v833
	goto L186
L193:
	;
	v856 = v853
	goto L186
L194:
	;
	v862 = F__ZL18write_log_drop_frmP18st_lock_param_typeP16st_ddl_log_state(m, v26+int32(24), v32)
	mBase = m.M
	v863 = m.ExcPending
	if v863 != 0 {
		goto L3
	} else {
		goto L196
	}
L195:
	;
	v1015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	v1016 = int32(0)
	base.Simd_p_fx156(m, v1015, v26)
	v1022 = int32(1)
	F__ZL23handle_alter_part_errorP18st_lock_param_typebbbb(m, v26+int32(24), v1022, v1022, v1016, v1016)
	mBase = m.M
	v1027 = m.ExcPending
	if v1027 != 0 {
		goto L3
	} else {
		goto L233
	}
L196:
	;
	if v862 != 0 {
		goto L195
	} else {
		goto L197
	}
L197:
	;
	v867 = F__Z15mysql_write_frmP18st_lock_param_typej(m, v26+int32(24), int32(1))
	mBase = m.M
	v868 = m.ExcPending
	if v868 != 0 {
		goto L3
	} else {
		goto L198
	}
L198:
	;
	if v867 != 0 {
		goto L195
	} else {
		goto L199
	}
L199:
	;
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 0, 4)))
	v872 = F__ZL17alter_close_tableP18st_lock_param_type(m, v869, v871)
	mBase = m.M
	v873 = m.ExcPending
	if v873 != 0 {
		goto L3
	} else {
		goto L200
	}
L200:
	;
	if v872 != 0 {
		goto L195
	} else {
		goto L201
	}
L201:
	;
	v876 = F__ZL27write_log_convert_partitionP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v877 = m.ExcPending
	if v877 != 0 {
		goto L3
	} else {
		goto L202
	}
L202:
	;
	if v876 != 0 {
		goto L195
	} else {
		goto L203
	}
L203:
	;
	v878 = m.G0
	v880 = v878 - int32(1584)
	m.G0 = v880
	v883 = v26 + int32(24)
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 0, 4)))
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 0, 4)))
	v886 = int32(1)
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 148, 4)))
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 0, 4)))
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 360, 4)))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 24, 4)))
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 48, 4)))
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 2536, 4)))
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895)), 252, 4)))
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 56, 4)))
	v900 = F__Z21create_partition_namePcmPKcS1_jb(m, v880+int32(544), int32(1025), v892, v897, int32(0), v886)
	mBase = m.M
	v901 = m.ExcPending
	if v901 != 0 {
		goto L3
	} else {
		goto L205
	}
L204:
	;
	m.G0 = v880 + int32(1584)
	if v956 != 0 {
		goto L195
	} else {
		goto L218
	}
L205:
	;
	if v900 != 0 {
		v956 = v886
		goto L204
	} else {
		goto L206
	}
L206:
	;
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 20, 4)))
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 28, 4)))
	v909 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v880+int32(16), int32(513), v905, v906, int32(8951523), int32(0))
	mBase = m.M
	v910 = m.ExcPending
	if v910 != 0 {
		goto L3
	} else {
		goto L207
	}
L207:
	;
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 20, 4)))
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 148, 4)))
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 4, 4)))
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 112, 4)))
	v916 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, int32(0), v912, v915)
	mBase = m.M
	v917 = m.ExcPending
	if v917 != 0 {
		goto L3
	} else {
		goto L208
	}
L208:
	;
	if v916 == int32(0) {
		v956 = v886
		goto L204
	} else {
		goto L209
	}
L209:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 148, 4)))
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920)), 0, 4)))
	F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m, v893, v921, int32(42), int32(0))
	mBase = m.M
	v925 = m.ExcPending
	if v925 != 0 {
		goto L3
	} else {
		goto L210
	}
L210:
	;
	v930 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v916, v880+int32(16), v880+int32(544))
	mBase = m.M
	v931 = m.ExcPending
	if v931 != 0 {
		goto L3
	} else {
		goto L211
	}
L211:
	;
	if v930 != 0 {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v932 = m.G1
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932+int32(368))), 0, 4)))
	goto L215
L213:
	;
	goto L214
L214:
	;
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v916)), 0, 4)))
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 16, 4)))
	m.T0[v951].(func(*base.Module, int32))(m, v916)
	mBase = m.M
	v953 = m.ExcPending
	if v953 != 0 {
		goto L3
	} else {
		goto L217
	}
L215:
	;
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 8, 4))) = v936
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 4, 4))) = v880 + int32(544)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 0, 4))) = v880 + int32(16)
	F_my_error(m, int32(1025), int32(0), v880)
	mBase = m.M
	v947 = m.ExcPending
	if v947 != 0 {
		goto L3
	} else {
		goto L216
	}
L216:
	;
	goto L214
L217:
	;
	v956 = base.B2i32(v930 != int32(0))
	goto L204
L218:
	;
	v964 = F__ZL18write_log_drop_frmP18st_lock_param_typeP16st_ddl_log_state(m, v26+int32(24), v26+int32(640))
	mBase = m.M
	v965 = m.ExcPending
	if v965 != 0 {
		goto L3
	} else {
		goto L219
	}
L219:
	;
	if v964 != 0 {
		goto L195
	} else {
		goto L220
	}
L220:
	;
	v969 = F__Z15mysql_write_frmP18st_lock_param_typej(m, v26+int32(24), int32(18))
	mBase = m.M
	v970 = m.ExcPending
	if v970 != 0 {
		goto L3
	} else {
		goto L221
	}
L221:
	;
	if v969 != 0 {
		goto L195
	} else {
		goto L222
	}
L222:
	;
	F__Z30log_partition_alter_to_ddl_logP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v974 = m.ExcPending
	if v974 != 0 {
		goto L3
	} else {
		goto L223
	}
L223:
	;
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(48))), 0, 4)))
	v978 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v977)), 4059, 1))))
	if v978&int32(4) == int32(0) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v983 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = v983
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	F__Z18ddl_log_update_xidP16st_ddl_log_statey(m, v985, v983)
	mBase = m.M
	v987 = m.ExcPending
	if v987 != 0 {
		goto L3
	} else {
		goto L227
	}
L225:
	;
	goto L226
L226:
	;
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v997)
	mBase = m.M
	v999 = m.ExcPending
	if v999 != 0 {
		goto L3
	} else {
		goto L229
	}
L227:
	;
	v988 = int32(0)
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v992 = F__Z13write_bin_logP3THDbPKcmb(m, l0, v988, v989, v990, v988)
	mBase = m.M
	v993 = m.ExcPending
	if v993 != 0 {
		goto L3
	} else {
		goto L228
	}
L228:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = int64(0)
	goto L226
L229:
	;
	v1002 = F__Z14ddl_log_revertP3THDP16st_ddl_log_state(m, l0, v26+int32(640))
	mBase = m.M
	v1003 = m.ExcPending
	if v1003 != 0 {
		goto L3
	} else {
		goto L230
	}
L230:
	;
	v1006 = F__ZL29alter_partition_lock_handlingP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v1007 = m.ExcPending
	if v1007 != 0 {
		goto L3
	} else {
		goto L231
	}
L231:
	;
	if v1006 == int32(0) {
		goto L14
	} else {
		goto L232
	}
L232:
	;
	goto L10
L233:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v26+int32(640))
	mBase = m.M
	v1031 = m.ExcPending
	if v1031 != 0 {
		goto L3
	} else {
		goto L234
	}
L234:
	;
	v1034 = F__Z14ddl_log_revertP3THDP16st_ddl_log_state(m, l0, v26+int32(112))
	mBase = m.M
	v1035 = m.ExcPending
	if v1035 != 0 {
		goto L3
	} else {
		goto L235
	}
L235:
	;
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v1036 == int32(0) {
		goto L10
	} else {
		goto L236
	}
L236:
	;
	v1042 = F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m, l0+int32(10564), l0, int32(0))
	mBase = m.M
	v1043 = m.ExcPending
	if v1043 != 0 {
		goto L3
	} else {
		goto L237
	}
L237:
	;
	goto L10
L238:
	;
	v1349 = int32(0)
	v1353 = F__ZL18write_log_drop_frmP18st_lock_param_typeP16st_ddl_log_state(m, v26+int32(24), v32)
	mBase = m.M
	v1354 = m.ExcPending
	if v1354 != 0 {
		goto L3
	} else {
		goto L304
	}
L239:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 316, 4)))
	switch v1048 - int32(1) {
	case 0, 2:
		goto L240
	default:
		goto L241
	}
L240:
	;
	v1055 = int32(0)
	v1058 = F__ZL18write_log_drop_frmP18st_lock_param_typeP16st_ddl_log_state(m, v26+int32(24), v32)
	mBase = m.M
	v1059 = m.ExcPending
	if v1059 != 0 {
		goto L3
	} else {
		goto L243
	}
L241:
	;
	if v99&int64(32768) == int64(0) {
		goto L238
	} else {
		goto L242
	}
L242:
	;
	goto L240
L243:
	;
	if v1058 != 0 {
		v2450 = v1055
		goto L13
	} else {
		goto L244
	}
L244:
	;
	v1063 = F__Z15mysql_write_frmP18st_lock_param_typej(m, v26+int32(24), int32(1))
	mBase = m.M
	v1064 = m.ExcPending
	if v1064 != 0 {
		goto L3
	} else {
		goto L245
	}
L245:
	;
	if v1063 != 0 {
		v2450 = v1055
		goto L13
	} else {
		goto L246
	}
L246:
	;
	v1066 = F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m, l0, l1, int32(42))
	mBase = m.M
	v1067 = m.ExcPending
	if v1067 != 0 {
		goto L3
	} else {
		goto L247
	}
L247:
	;
	if v1066 != 0 {
		v2450 = v1055
		goto L13
	} else {
		goto L248
	}
L248:
	;
	v1070 = F__ZL30write_log_add_change_partitionP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v1071 = m.ExcPending
	if v1071 != 0 {
		goto L3
	} else {
		goto L249
	}
L249:
	;
	if v1070 != 0 {
		v2450 = v1055
		goto L13
	} else {
		goto L250
	}
L250:
	;
	v1075 = F__ZL23mysql_change_partitionsP18st_lock_param_typeb(m, v26+int32(24), int32(0))
	mBase = m.M
	v1076 = m.ExcPending
	if v1076 != 0 {
		goto L3
	} else {
		goto L251
	}
L251:
	;
	if v1075 != 0 {
		v2450 = v1055
		goto L13
	} else {
		goto L252
	}
L252:
	;
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 0, 4)))
	v1080 = F__ZL17alter_close_tableP18st_lock_param_type(m, v1077, v1079)
	mBase = m.M
	v1081 = m.ExcPending
	if v1081 != 0 {
		goto L3
	} else {
		goto L253
	}
L253:
	;
	if v1080 != 0 {
		v2450 = v1055
		goto L13
	} else {
		goto L254
	}
L254:
	;
	v1082 = m.G0
	v1084 = v1082 - int32(1184)
	m.G0 = v1084
	v1087 = v26 + int32(24)
	v1088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 72, 4)))
	v1089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 1056, 4))) = v1089
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 0, 4)))
	v1092 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 0, 4))) = v1092
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 32, 4)))
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097)), 0, 4)))
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097)), 8, 4)))
	v1102 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v1084+int32(528), int32(512), v1098, v1099, int32(8951523), v1092)
	mBase = m.M
	v1103 = m.ExcPending
	if v1103 != 0 {
		goto L3
	} else {
		goto L255
	}
L255:
	;
	F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb(m, v1084, v1087, int32(0))
	mBase = m.M
	v1106 = m.ExcPending
	if v1106 != 0 {
		goto L3
	} else {
		goto L256
	}
L256:
	;
	v1108 = F___pthread_mutex_lock(m, int32(27498744))
	mBase = m.M
	base.MemoryFill(m, v1084+int32(1088), int32(0), int32(96))
	v1114 = int32(27399392)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 1080, 4))) = v1114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 1176, 4))) = int32(3)
	v1119 = F_strlen(m, v1114)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 1084, 4))) = v1119
	v1122 = v1084 + int32(528)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 1064, 4))) = v1122
	v1126 = F_strlen(m, v1122)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 1068, 4))) = v1126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 1072, 4))) = v1084
	v1129 = F_strlen(m, v1084)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 1076, 4))) = v1129
	v1135 = F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m, v1084+int32(1064), v1084+int32(1060))
	mBase = m.M
	v1136 = m.ExcPending
	if v1136 != 0 {
		goto L3
	} else {
		goto L259
	}
L257:
	;
	m.G0 = v1084 + int32(1184)
	if v1314 != 0 {
		v2450 = v1055
		goto L13
	} else {
		goto L293
	}
L258:
	;
	v1217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 0, 4)))
	if v1217 != 0 {
		goto L278
	} else {
		goto L279
	}
L259:
	;
	if v1135 != 0 {
		goto L258
	} else {
		goto L260
	}
L260:
	;
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 72, 4)))
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 1060, 4)))
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1137)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 12, 4))) = v1139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1137)), 8, 4))) = v1138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1137)), 0, 4))) = v1138
	goto L261
L261:
	;
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 8, 4))) = v1143
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 0, 4)))
	v1149 = F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m, v1145, int32(0), v1084+int32(1056))
	mBase = m.M
	v1150 = m.ExcPending
	if v1150 != 0 {
		goto L3
	} else {
		goto L262
	}
L262:
	;
	if v1149 != 0 {
		goto L258
	} else {
		goto L263
	}
L263:
	;
	if v1091 != 0 {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v1154 = v1091
	goto L267
L265:
	;
	goto L266
L266:
	;
	v1214 = F___pthread_mutex_unlock(m, int32(27498744))
	mBase = m.M
	v1314 = int32(0)
	goto L257
L267:
	;
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 12, 4)))
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 4, 4)))
	v1178 = int32(27498776)
	v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 4, 4))) = v1179
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v1154
	v1183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 8, 4)))
	if v1183 != 0 {
		goto L271
	} else {
		goto L272
	}
L268:
	;
	goto L266
L269:
	;
	if v1174 != 0 {
		v1154 = v1174
		goto L267
	} else {
		goto L277
	}
L270:
	;
	if v1177 != 0 {
		goto L274
	} else {
		goto L275
	}
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 4, 4))) = v1177
	goto L270
L272:
	;
	goto L273
L273:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v1177
	goto L270
L274:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177)), 8, 4))) = v1183
	goto L276
L275:
	;
	goto L276
L276:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 12, 4))) = int32(1)
	goto L269
L277:
	;
	goto L268
L278:
	;
	v1219 = v1217
	goto L281
L279:
	;
	goto L280
L280:
	;
	v1281 = F___pthread_mutex_unlock(m, int32(27498744))
	mBase = m.M
	v1282 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 8, 4))) = v1282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 0, 4))) = v1091
	F_my_error(m, int32(1565), v1282, v1282)
	mBase = m.M
	v1289 = m.ExcPending
	if v1289 != 0 {
		goto L3
	} else {
		goto L292
	}
L281:
	;
	v1241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1219)), 12, 4)))
	v1244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1219)), 4, 4)))
	v1245 = int32(27498776)
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1219)), 4, 4))) = v1246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v1219
	v1250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1219)), 8, 4)))
	if v1250 != 0 {
		goto L285
	} else {
		goto L286
	}
L282:
	;
	goto L280
L283:
	;
	if v1241 != 0 {
		v1219 = v1241
		goto L281
	} else {
		goto L291
	}
L284:
	;
	if v1244 != 0 {
		goto L288
	} else {
		goto L289
	}
L285:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1250)), 4, 4))) = v1244
	goto L284
L286:
	;
	goto L287
L287:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v1244
	goto L284
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1244)), 8, 4))) = v1250
	goto L290
L289:
	;
	goto L290
L290:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1219)), 12, 4))) = int32(1)
	goto L283
L291:
	;
	goto L282
L292:
	;
	v1314 = int32(1)
	goto L257
L293:
	;
	v1322 = F__Z15mysql_write_frmP18st_lock_param_typej(m, v26+int32(24), int32(2))
	mBase = m.M
	v1323 = m.ExcPending
	if v1323 != 0 {
		goto L3
	} else {
		goto L294
	}
L294:
	;
	if v1322 != 0 {
		v2450 = int32(1)
		goto L13
	} else {
		goto L295
	}
L295:
	;
	F__Z30log_partition_alter_to_ddl_logP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v1327 = m.ExcPending
	if v1327 != 0 {
		goto L3
	} else {
		goto L296
	}
L296:
	;
	v1328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	F__ZL19write_log_completedP16st_ddl_log_stateb(m, v1328)
	mBase = m.M
	v1330 = m.ExcPending
	if v1330 != 0 {
		goto L3
	} else {
		goto L297
	}
L297:
	;
	v1331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v1332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331)), 4059, 1))))
	if v1332&int32(4) == int32(0) {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v1337 = int32(0)
	v1338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v1341 = F__Z13write_bin_logP3THDbPKcmb(m, l0, v1337, v1338, v1339, v1337)
	mBase = m.M
	v1342 = m.ExcPending
	if v1342 != 0 {
		goto L3
	} else {
		goto L301
	}
L299:
	;
	goto L300
L300:
	;
	v1345 = F__ZL29alter_partition_lock_handlingP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v1346 = m.ExcPending
	if v1346 != 0 {
		goto L3
	} else {
		goto L302
	}
L301:
	;
	goto L300
L302:
	;
	if v1345 == int32(0) {
		goto L14
	} else {
		goto L303
	}
L303:
	;
	goto L10
L304:
	;
	if v1353 != 0 {
		v2479 = v1349
		v2481 = v1349
		goto L12
	} else {
		goto L305
	}
L305:
	;
	v1358 = F__Z15mysql_write_frmP18st_lock_param_typej(m, v26+int32(24), int32(1))
	mBase = m.M
	v1359 = m.ExcPending
	if v1359 != 0 {
		goto L3
	} else {
		goto L306
	}
L306:
	;
	if v1358 != 0 {
		v2479 = v1349
		v2481 = v1349
		goto L12
	} else {
		goto L307
	}
L307:
	;
	v1362 = F__ZL30write_log_add_change_partitionP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v1363 = m.ExcPending
	if v1363 != 0 {
		goto L3
	} else {
		goto L308
	}
L308:
	;
	if v1362 != 0 {
		v2479 = v1349
		v2481 = v1349
		goto L12
	} else {
		goto L309
	}
L309:
	;
	v1367 = F__ZL23mysql_change_partitionsP18st_lock_param_typeb(m, v26+int32(24), int32(1))
	mBase = m.M
	v1368 = m.ExcPending
	if v1368 != 0 {
		goto L3
	} else {
		goto L310
	}
L310:
	;
	if v1367 != 0 {
		v2479 = v1349
		v2481 = v1349
		goto L12
	} else {
		goto L311
	}
L311:
	;
	v1370 = F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m, l0, l1, int32(2))
	mBase = m.M
	v1371 = m.ExcPending
	if v1371 != 0 {
		goto L3
	} else {
		goto L312
	}
L312:
	;
	if v1370 != 0 {
		v2479 = v1349
		v2481 = v1349
		goto L12
	} else {
		goto L313
	}
L313:
	;
	v1372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
	v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
	v1374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1373)), 0, 4)))
	v1375 = F__ZL17alter_close_tableP18st_lock_param_type(m, v1372, v1374)
	mBase = m.M
	v1376 = m.ExcPending
	if v1376 != 0 {
		goto L3
	} else {
		goto L314
	}
L314:
	;
	if v1375 != 0 {
		v2479 = v1349
		v2481 = v1349
		goto L12
	} else {
		goto L315
	}
L315:
	;
	v1377 = m.G0
	v1379 = v1377 - int32(3408)
	m.G0 = v1379
	v1382 = v26 + int32(24)
	v1383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1382)), 72, 4)))
	v1384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 1212, 4))) = v1384
	v1386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 0, 4)))
	v1387 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 0, 4))) = v1387
	v1392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1382)), 32, 4)))
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 0, 4)))
	v1394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 8, 4)))
	v1397 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v1379+int32(688), int32(512), v1393, v1394, int32(8951523), v1387)
	mBase = m.M
	v1398 = m.ExcPending
	if v1398 != 0 {
		goto L3
	} else {
		goto L316
	}
L316:
	;
	F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb(m, v1379+int32(160), v1382, int32(0))
	mBase = m.M
	v1403 = m.ExcPending
	if v1403 != 0 {
		goto L3
	} else {
		goto L317
	}
L317:
	;
	v1405 = F___pthread_mutex_lock(m, int32(27498744))
	mBase = m.M
	v1406 = int32(1)
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1382)), 72, 4)))
	v1408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 24, 4)))
	if base.Ui32(v1408) <= base.Ui32(v1406) {
		goto L318
	} else {
		goto L319
	}
L318:
	;
	v1411 = v1406
	goto L320
L319:
	;
	v1411 = v1408
	goto L320
L320:
	;
	v1414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 36, 4)))
	v1433 = v7
	v1435 = v1407 + int32(16)
	v1441 = v7
	goto L323
L321:
	;
	m.G0 = v1379 + int32(3408)
	if v2236 != 0 {
		v2479 = v1349
		v2481 = v1349
		goto L12
	} else {
		goto L487
	}
L322:
	;
	v2139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 0, 4)))
	if v2139 != 0 {
		goto L472
	} else {
		goto L473
	}
L323:
	;
	v1442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1435)), 0, 4)))
	v1443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1442)), 4, 4)))
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 84, 4)))
	if base.B2i32(v1444 != int32(7))&base.B2i32(base.B2i32(v1444 == int32(8))&base.B2i32(v1414 != int32(0)) == int32(0)) != 0 {
		v1975 = v1433
		goto L325
	} else {
		goto L326
	}
L324:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2896, 4))) = v1975
	v1988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1382)), 72, 4)))
	v1993 = int32(0)
	v1994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1382)), 32, 4)))
	v1995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1994)), 112, 4)))
	v2001 = F__ZL26log_drop_or_convert_actionP18st_lock_param_typePjPKcS3_b15log_action_enum(m, v1988, v1379+int32(2896), v1379+int32(688), v1993, int32(base.Ui32(v1995&int32(16))>>(uint(int32(4))%32)), v1993)
	mBase = m.M
	v2002 = m.ExcPending
	if v2002 != 0 {
		goto L3
	} else {
		goto L451
	}
L325:
	;
	v1985 = v1441 + int32(1)
	if v1985 != v1411 {
		v1433 = v1975
		v1435 = v1442
		v1441 = v1985
		goto L323
	} else {
		goto L450
	}
L326:
	;
	base.MemoryFill(m, v1379+int32(2264), int32(0), int32(120))
	v1458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 320, 4)))
	if v1458 != 0 {
		goto L327
	} else {
		goto L328
	}
L327:
	;
	v1459 = int32(1)
	v1460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 332, 4)))
	if base.Ui32(v1460) <= base.Ui32(v1459) {
		goto L330
	} else {
		goto L331
	}
L328:
	;
	goto L329
L329:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2360, 4))) = v1433
	v1750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 80, 4)))
	switch v1750 {
	case 0:
		v1757 = int32(8749509)
		goto L397
	case 1:
		goto L398
	default:
		goto L399
	}
L330:
	;
	v1463 = v1459
	goto L332
L331:
	;
	v1463 = v1460
	goto L332
L332:
	;
	v1480 = v1433
	v1483 = v1463
	v1484 = v1443 + int32(4)
	goto L333
L333:
	;
	v1489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1484)), 0, 4)))
	v1490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1489)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2360, 4))) = v1480
	v1493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1490)), 80, 4)))
	switch v1493 {
	case 0:
		v1500 = int32(8749509)
		goto L335
	case 1:
		goto L336
	default:
		goto L337
	}
L334:
	;
	v1975 = v1740
	goto L325
L335:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2280, 4))) = v1500
	v1502 = F_strlen(m, v1500)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2284, 4))) = v1502
	v1504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 56, 4)))
	v1507 = F__Z21tablename_to_filenamePKcPcm(m, v1504, v1379+int32(2896))
	mBase = m.M
	v1508 = m.ExcPending
	if v1508 != 0 {
		goto L3
	} else {
		goto L338
	}
L336:
	;
	v1500 = int32(8722012)
	goto L335
L337:
	;
	v1494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1493)), 0, 4)))
	v1497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1494<<(uint(int32(2))%32))), 27458080, 4)))
	v1498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1497)), 0, 4)))
	v1500 = v1498
	goto L335
L338:
	;
	v1509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1490)), 56, 4)))
	v1512 = F__Z21tablename_to_filenamePKcPcm(m, v1509, v1379+int32(2384))
	mBase = m.M
	v1513 = m.ExcPending
	if v1513 != 0 {
		goto L3
	} else {
		goto L339
	}
L339:
	;
	v1514 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379+int32(148))), 0, 4))) = v1514
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379+int32(144))), 0, 4))) = int32(8911905)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 136, 4))) = int32(8911900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 128, 4))) = int32(8911911)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 140, 4))) = v1379 + int32(2384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 132, 4))) = v1379 + int32(2896)
	v1531 = v1379 + int32(1744)
	v1534 = v1379 + int32(688)
	v1538 = m.G0
	v1540 = v1538 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 12, 4))) = v1379 + int32(128)
	if v1534 == v1514 {
		v1570 = v1531
		goto L341
	} else {
		goto L342
	}
L340:
	;
	if v1570-(v1379+int32(1744)) == int32(512) {
		goto L354
	} else {
		goto L355
	}
L341:
	;
	v1575 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570)), 0, 1))) = uint8(v1575)
	goto L340
L342:
	;
	v1544 = v1379 + int32(2256)
	v1545 = v1531
	v1547 = v1534
	goto L343
L343:
	;
	if v1545 == v1544 {
		goto L345
	} else {
		goto L346
	}
L344:
	;
	v1570 = v1551
	goto L341
L345:
	;
	v1570 = v1544
	goto L341
L346:
	;
	goto L347
L347:
	;
	v1551 = v1545
	v1553 = v1547
	goto L349
L348:
	;
	v1565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 12, 4))) = v1565 + int32(4)
	v1569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565)), 0, 4)))
	if v1569 != 0 {
		v1545 = v1551
		v1547 = v1569
		goto L343
	} else {
		goto L353
	}
L349:
	;
	v1556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1551)), 0, 1))) = uint8(v1556)
	if v1556 == int32(0) {
		goto L348
	} else {
		goto L351
	}
L350:
	;
	v1570 = v1544
	goto L341
L351:
	;
	v1560 = int32(1)
	v1563 = v1551 + v1560
	if v1563 != v1544 {
		v1551 = v1563
		v1553 = v1553 + v1560
		goto L349
	} else {
		goto L352
	}
L352:
	;
	goto L350
L353:
	;
	goto L344
L354:
	;
	v1585 = v1379 + int32(2896)
	v1587 = v1379 + int32(688)
	v1590 = F_strlen(m, v1585)
	mBase = m.M
	v1593 = F_strlen(m, v1587)
	mBase = m.M
	if base.Ui32(v1593) < base.Ui32(v1590) {
		goto L357
	} else {
		goto L358
	}
L355:
	;
	goto L356
L356:
	;
	v1609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 56, 4)))
	v1612 = F__Z21tablename_to_filenamePKcPcm(m, v1609, v1379+int32(2896))
	mBase = m.M
	v1613 = m.ExcPending
	if v1613 != 0 {
		goto L3
	} else {
		goto L364
	}
L357:
	;
	v1595 = v1585
	goto L359
L358:
	;
	v1595 = v1587
	goto L359
L359:
	;
	v1598 = F_strlen(m, v1379+int32(2384))
	mBase = m.M
	v1599 = F_strlen(m, v1595)
	mBase = m.M
	if base.Ui32(v1599) < base.Ui32(v1598) {
		goto L360
	} else {
		goto L361
	}
L360:
	;
	v1601 = v1379 + int32(2384)
	goto L362
L361:
	;
	v1601 = v1595
	goto L362
L362:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 64, 4))) = v1601
	F_my_error(m, int32(1680), int32(0), v1379-int32(-64))
	mBase = m.M
	v1608 = m.ExcPending
	if v1608 != 0 {
		goto L3
	} else {
		goto L363
	}
L363:
	;
	goto L322
L364:
	;
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1490)), 56, 4)))
	v1617 = F__Z21tablename_to_filenamePKcPcm(m, v1614, v1379+int32(2384))
	mBase = m.M
	v1618 = m.ExcPending
	if v1618 != 0 {
		goto L3
	} else {
		goto L365
	}
L365:
	;
	v1621 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379+int32(112))), 0, 4))) = v1621
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 104, 4))) = int32(8911900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 96, 4))) = int32(8911911)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 108, 4))) = v1379 + int32(2384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 100, 4))) = v1379 + int32(2896)
	v1634 = v1379 + int32(1216)
	v1637 = v1379 + int32(688)
	v1641 = m.G0
	v1643 = v1641 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1643)), 12, 4))) = v1379 + int32(96)
	if v1637 == v1621 {
		v1673 = v1634
		goto L367
	} else {
		goto L368
	}
L366:
	;
	if v1673-(v1379+int32(1216)) == int32(512) {
		goto L380
	} else {
		goto L381
	}
L367:
	;
	v1678 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1673)), 0, 1))) = uint8(v1678)
	goto L366
L368:
	;
	v1647 = v1379 + int32(1728)
	v1648 = v1634
	v1650 = v1637
	goto L369
L369:
	;
	if v1648 == v1647 {
		goto L371
	} else {
		goto L372
	}
L370:
	;
	v1673 = v1654
	goto L367
L371:
	;
	v1673 = v1647
	goto L367
L372:
	;
	goto L373
L373:
	;
	v1654 = v1648
	v1656 = v1650
	goto L375
L374:
	;
	v1668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1643)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1643)), 12, 4))) = v1668 + int32(4)
	v1672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1668)), 0, 4)))
	if v1672 != 0 {
		v1648 = v1654
		v1650 = v1672
		goto L369
	} else {
		goto L379
	}
L375:
	;
	v1659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1656)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1654)), 0, 1))) = uint8(v1659)
	if v1659 == int32(0) {
		goto L374
	} else {
		goto L377
	}
L376:
	;
	v1673 = v1647
	goto L367
L377:
	;
	v1663 = int32(1)
	v1666 = v1654 + v1663
	if v1666 != v1647 {
		v1654 = v1666
		v1656 = v1656 + v1663
		goto L375
	} else {
		goto L378
	}
L378:
	;
	goto L376
L379:
	;
	goto L370
L380:
	;
	v1688 = v1379 + int32(2896)
	v1690 = v1379 + int32(688)
	v1693 = F_strlen(m, v1688)
	mBase = m.M
	v1696 = F_strlen(m, v1690)
	mBase = m.M
	if base.Ui32(v1696) < base.Ui32(v1693) {
		goto L383
	} else {
		goto L384
	}
L381:
	;
	goto L382
L382:
	;
	v1713 = v1379 + int32(1216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2264, 4))) = v1713
	v1717 = F_strlen(m, v1713)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2268, 4))) = v1717
	v1720 = v1379 + int32(1744)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2272, 4))) = v1720
	v1724 = F_strlen(m, v1720)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2276, 4))) = v1724
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 84, 4)))
	if v1728 == int32(7) {
		goto L390
	} else {
		goto L391
	}
L383:
	;
	v1698 = v1688
	goto L385
L384:
	;
	v1698 = v1690
	goto L385
L385:
	;
	v1701 = F_strlen(m, v1379+int32(2384))
	mBase = m.M
	v1702 = F_strlen(m, v1698)
	mBase = m.M
	if base.Ui32(v1702) < base.Ui32(v1701) {
		goto L386
	} else {
		goto L387
	}
L386:
	;
	v1704 = v1379 + int32(2384)
	goto L388
L387:
	;
	v1704 = v1698
	goto L388
L388:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 80, 4))) = v1704
	F_my_error(m, int32(1680), int32(0), v1379+int32(80))
	mBase = m.M
	v1711 = m.ExcPending
	if v1711 != 0 {
		goto L3
	} else {
		goto L389
	}
L389:
	;
	goto L322
L390:
	;
	v1731 = int32(3)
	goto L392
L391:
	;
	v1731 = int32(2)
	goto L392
L392:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2376, 4))) = v1731
	v1737 = F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m, v1379+int32(2264), v1379+int32(2260))
	mBase = m.M
	v1738 = m.ExcPending
	if v1738 != 0 {
		goto L3
	} else {
		goto L393
	}
L393:
	;
	if v1737 != 0 {
		goto L322
	} else {
		goto L394
	}
L394:
	;
	v1739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2260, 4)))
	v1740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1739)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1490)), 64, 4))) = v1739
	v1742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1739)), 12, 4))) = v1742
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 8, 4))) = v1739
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 0, 4))) = v1739
	goto L395
L395:
	;
	v1747 = v1483 - int32(1)
	if v1747 != 0 {
		v1480 = v1740
		v1483 = v1747
		v1484 = v1489
		goto L333
	} else {
		goto L396
	}
L396:
	;
	goto L334
L397:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2280, 4))) = v1757
	v1759 = F_strlen(m, v1757)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2284, 4))) = v1759
	v1761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 56, 4)))
	v1764 = F__Z21tablename_to_filenamePKcPcm(m, v1761, v1379+int32(2896))
	mBase = m.M
	v1765 = m.ExcPending
	if v1765 != 0 {
		goto L3
	} else {
		goto L400
	}
L398:
	;
	v1757 = int32(8722012)
	goto L397
L399:
	;
	v1751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 4)))
	v1754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1751<<(uint(int32(2))%32))), 27458080, 4)))
	v1755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1754)), 0, 4)))
	v1757 = v1755
	goto L397
L400:
	;
	v1766 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 60, 4))) = v1766
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 56, 4))) = int32(8911905)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 48, 4))) = int32(8911911)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 52, 4))) = v1379 + int32(2896)
	v1776 = v1379 + int32(1744)
	v1779 = v1379 + int32(688)
	v1783 = m.G0
	v1785 = v1783 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1785)), 12, 4))) = v1379 + int32(48)
	if v1779 == v1766 {
		v1815 = v1776
		goto L402
	} else {
		goto L403
	}
L401:
	;
	if v1815-(v1379+int32(1744)) == int32(512) {
		goto L415
	} else {
		goto L416
	}
L402:
	;
	v1820 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1815)), 0, 1))) = uint8(v1820)
	goto L401
L403:
	;
	v1789 = v1379 + int32(2256)
	v1790 = v1776
	v1792 = v1779
	goto L404
L404:
	;
	if v1790 == v1789 {
		goto L406
	} else {
		goto L407
	}
L405:
	;
	v1815 = v1796
	goto L402
L406:
	;
	v1815 = v1789
	goto L402
L407:
	;
	goto L408
L408:
	;
	v1796 = v1790
	v1798 = v1792
	goto L410
L409:
	;
	v1810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1785)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1785)), 12, 4))) = v1810 + int32(4)
	v1814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 0, 4)))
	if v1814 != 0 {
		v1790 = v1796
		v1792 = v1814
		goto L404
	} else {
		goto L414
	}
L410:
	;
	v1801 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1798)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 0, 1))) = uint8(v1801)
	if v1801 == int32(0) {
		goto L409
	} else {
		goto L412
	}
L411:
	;
	v1815 = v1789
	goto L402
L412:
	;
	v1805 = int32(1)
	v1808 = v1796 + v1805
	if v1808 != v1789 {
		v1796 = v1808
		v1798 = v1798 + v1805
		goto L410
	} else {
		goto L413
	}
L413:
	;
	goto L411
L414:
	;
	goto L405
L415:
	;
	v1828 = v1379 + int32(2896)
	v1830 = v1379 + int32(688)
	v1833 = F_strlen(m, v1828)
	mBase = m.M
	v1836 = F_strlen(m, v1830)
	mBase = m.M
	if base.Ui32(v1836) < base.Ui32(v1833) {
		goto L418
	} else {
		goto L419
	}
L416:
	;
	goto L417
L417:
	;
	v1844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 56, 4)))
	v1847 = F__Z21tablename_to_filenamePKcPcm(m, v1844, v1379+int32(2896))
	mBase = m.M
	v1848 = m.ExcPending
	if v1848 != 0 {
		goto L3
	} else {
		goto L422
	}
L418:
	;
	v1838 = v1828
	goto L420
L419:
	;
	v1838 = v1830
	goto L420
L420:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 0, 4))) = v1838
	F_my_error(m, int32(1680), int32(0), v1379)
	mBase = m.M
	v1843 = m.ExcPending
	if v1843 != 0 {
		goto L3
	} else {
		goto L421
	}
L421:
	;
	goto L322
L422:
	;
	v1849 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 40, 4))) = v1849
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 32, 4))) = int32(8911911)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 36, 4))) = v1379 + int32(2896)
	v1857 = v1379 + int32(1216)
	v1860 = v1379 + int32(688)
	v1864 = m.G0
	v1866 = v1864 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 12, 4))) = v1379 + int32(32)
	if v1860 == v1849 {
		v1896 = v1857
		goto L424
	} else {
		goto L425
	}
L423:
	;
	if v1896-(v1379+int32(1216)) == int32(512) {
		goto L437
	} else {
		goto L438
	}
L424:
	;
	v1901 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1896)), 0, 1))) = uint8(v1901)
	goto L423
L425:
	;
	v1870 = v1379 + int32(1728)
	v1871 = v1857
	v1873 = v1860
	goto L426
L426:
	;
	if v1871 == v1870 {
		goto L428
	} else {
		goto L429
	}
L427:
	;
	v1896 = v1877
	goto L424
L428:
	;
	v1896 = v1870
	goto L424
L429:
	;
	goto L430
L430:
	;
	v1877 = v1871
	v1879 = v1873
	goto L432
L431:
	;
	v1891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 12, 4))) = v1891 + int32(4)
	v1895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1891)), 0, 4)))
	if v1895 != 0 {
		v1871 = v1877
		v1873 = v1895
		goto L426
	} else {
		goto L436
	}
L432:
	;
	v1882 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877)), 0, 1))) = uint8(v1882)
	if v1882 == int32(0) {
		goto L431
	} else {
		goto L434
	}
L433:
	;
	v1896 = v1870
	goto L424
L434:
	;
	v1886 = int32(1)
	v1889 = v1877 + v1886
	if v1889 != v1870 {
		v1877 = v1889
		v1879 = v1879 + v1886
		goto L432
	} else {
		goto L435
	}
L435:
	;
	goto L433
L436:
	;
	goto L427
L437:
	;
	v1909 = v1379 + int32(2896)
	v1911 = v1379 + int32(688)
	v1914 = F_strlen(m, v1909)
	mBase = m.M
	v1917 = F_strlen(m, v1911)
	mBase = m.M
	if base.Ui32(v1917) < base.Ui32(v1914) {
		goto L440
	} else {
		goto L441
	}
L438:
	;
	goto L439
L439:
	;
	v1928 = v1379 + int32(1216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2264, 4))) = v1928
	v1932 = F_strlen(m, v1928)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2268, 4))) = v1932
	v1935 = v1379 + int32(1744)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2272, 4))) = v1935
	v1939 = F_strlen(m, v1935)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2276, 4))) = v1939
	v1943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 84, 4)))
	if v1943 == int32(7) {
		goto L444
	} else {
		goto L445
	}
L440:
	;
	v1919 = v1909
	goto L442
L441:
	;
	v1919 = v1911
	goto L442
L442:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 16, 4))) = v1919
	F_my_error(m, int32(1680), int32(0), v1379+int32(16))
	mBase = m.M
	v1926 = m.ExcPending
	if v1926 != 0 {
		goto L3
	} else {
		goto L443
	}
L443:
	;
	goto L322
L444:
	;
	v1946 = int32(3)
	goto L446
L445:
	;
	v1946 = int32(2)
	goto L446
L446:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2376, 4))) = v1946
	v1952 = F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m, v1379+int32(2264), v1379+int32(2260))
	mBase = m.M
	v1953 = m.ExcPending
	if v1953 != 0 {
		goto L3
	} else {
		goto L447
	}
L447:
	;
	if v1952 != 0 {
		goto L322
	} else {
		goto L448
	}
L448:
	;
	v1954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2260, 4)))
	v1955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 64, 4))) = v1954
	v1957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954)), 12, 4))) = v1957
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 8, 4))) = v1954
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 0, 4))) = v1954
	goto L449
L449:
	;
	v1975 = v1955
	goto L325
L450:
	;
	goto L324
L451:
	;
	if v2001 != 0 {
		goto L322
	} else {
		goto L452
	}
L452:
	;
	v2003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 2896, 4)))
	base.MemoryFill(m, v1379+int32(1768), int32(0), int32(96))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 1840, 4))) = v2003
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 1856, 4))) = int32(3)
	v2012 = int32(27399392)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 1760, 4))) = v2012
	v2015 = F_strlen(m, v2012)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 1764, 4))) = v2015
	v2018 = v1379 + int32(688)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 1744, 4))) = v2018
	v2022 = F_strlen(m, v2018)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 1748, 4))) = v2022
	v2025 = v1379 + int32(160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 1752, 4))) = v2025
	v2029 = F_strlen(m, v2025)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 1756, 4))) = v2029
	v2035 = F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m, v1379+int32(1744), v1379+int32(1216))
	mBase = m.M
	v2036 = m.ExcPending
	if v2036 != 0 {
		goto L3
	} else {
		goto L453
	}
L453:
	;
	if v2035 != 0 {
		goto L322
	} else {
		goto L454
	}
L454:
	;
	v2037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1382)), 72, 4)))
	v2038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 1216, 4)))
	v2039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2037)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2038)), 12, 4))) = v2039
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2037)), 8, 4))) = v2038
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2037)), 0, 4))) = v2038
	goto L455
L455:
	;
	v2043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 8, 4))) = v2043
	v2045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2043)), 0, 4)))
	v2049 = F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m, v2045, int32(0), v1379+int32(1212))
	mBase = m.M
	v2050 = m.ExcPending
	if v2050 != 0 {
		goto L3
	} else {
		goto L456
	}
L456:
	;
	if v2049 != 0 {
		goto L322
	} else {
		goto L457
	}
L457:
	;
	if v1386 != 0 {
		goto L458
	} else {
		goto L459
	}
L458:
	;
	v2056 = v1386
	goto L461
L459:
	;
	goto L460
L460:
	;
	v2114 = F___pthread_mutex_unlock(m, int32(27498744))
	mBase = m.M
	v2236 = int32(0)
	goto L321
L461:
	;
	v2074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2056)), 12, 4)))
	v2077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2056)), 4, 4)))
	v2078 = int32(27498776)
	v2079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2056)), 4, 4))) = v2079
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v2056
	v2083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2056)), 8, 4)))
	if v2083 != 0 {
		goto L465
	} else {
		goto L466
	}
L462:
	;
	goto L460
L463:
	;
	if v2074 != 0 {
		v2056 = v2074
		goto L461
	} else {
		goto L471
	}
L464:
	;
	if v2077 != 0 {
		goto L468
	} else {
		goto L469
	}
L465:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2083)), 4, 4))) = v2077
	goto L464
L466:
	;
	goto L467
L467:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v2077
	goto L464
L468:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2077)), 8, 4))) = v2083
	goto L470
L469:
	;
	goto L470
L470:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2056)), 12, 4))) = int32(1)
	goto L463
L471:
	;
	goto L462
L472:
	;
	v2141 = v2139
	goto L475
L473:
	;
	goto L474
L474:
	;
	v2203 = F___pthread_mutex_unlock(m, int32(27498744))
	mBase = m.M
	v2204 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 8, 4))) = v2204
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 0, 4))) = v1386
	F_my_error(m, int32(1565), v2204, v2204)
	mBase = m.M
	v2211 = m.ExcPending
	if v2211 != 0 {
		goto L3
	} else {
		goto L486
	}
L475:
	;
	v2163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2141)), 12, 4)))
	v2166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2141)), 4, 4)))
	v2167 = int32(27498776)
	v2168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2141)), 4, 4))) = v2168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v2141
	v2172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2141)), 8, 4)))
	if v2172 != 0 {
		goto L479
	} else {
		goto L480
	}
L476:
	;
	goto L474
L477:
	;
	if v2163 != 0 {
		v2141 = v2163
		goto L475
	} else {
		goto L485
	}
L478:
	;
	if v2166 != 0 {
		goto L482
	} else {
		goto L483
	}
L479:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2172)), 4, 4))) = v2166
	goto L478
L480:
	;
	goto L481
L481:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v2166
	goto L478
L482:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166)), 8, 4))) = v2172
	goto L484
L483:
	;
	goto L484
L484:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2141)), 12, 4))) = int32(1)
	goto L477
L485:
	;
	goto L476
L486:
	;
	v2236 = int32(1)
	goto L321
L487:
	;
	v2240 = int32(1)
	v2244 = F__Z15mysql_write_frmP18st_lock_param_typej(m, v26+int32(24), int32(2))
	mBase = m.M
	v2245 = m.ExcPending
	if v2245 != 0 {
		goto L3
	} else {
		goto L488
	}
L488:
	;
	if v2244 != 0 {
		goto L489
	} else {
		goto L490
	}
L489:
	;
	v2479 = int32(1)
	v2481 = v2240
	goto L12
L490:
	;
	goto L491
L491:
	;
	F__Z30log_partition_alter_to_ddl_logP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v2250 = m.ExcPending
	if v2250 != 0 {
		goto L3
	} else {
		goto L492
	}
L492:
	;
	v2253 = F__ZL21mysql_drop_partitionsP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v2254 = m.ExcPending
	if v2254 != 0 {
		goto L3
	} else {
		goto L493
	}
L493:
	;
	if v2253 != 0 {
		v2479 = v1349
		v2481 = v2240
		goto L12
	} else {
		goto L494
	}
L494:
	;
	v2255 = m.G0
	v2257 = v2255 - int32(528)
	m.G0 = v2257
	v2261 = v26 + int32(24)
	v2262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2261)), 32, 4)))
	v2263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2262)), 0, 4)))
	v2264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2262)), 8, 4)))
	v2267 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v2257, int32(512), v2263, v2264, int32(8951523), int32(0))
	mBase = m.M
	v2268 = m.ExcPending
	if v2268 != 0 {
		goto L3
	} else {
		goto L495
	}
L495:
	;
	v2269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2261)), 40, 4)))
	v2270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2269)), 4, 4)))
	v2271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2270)), 369, 1))))
	if v2271 == int32(0) {
		goto L496
	} else {
		goto L497
	}
L496:
	;
	v2274 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2270)), 369, 1))) = uint8(v2274)
	v2279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2270)), 8, 4)))
	if v2279 != 0 {
		goto L501
	} else {
		goto L502
	}
L497:
	;
	goto L498
L498:
	;
	v2311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2270)), 0, 4)))
	v2312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2311)), 804, 4)))
	v2313 = m.T0[v2312].(func(*base.Module, int32, int32) int32)(m, v2270, v2257)
	mBase = m.M
	v2314 = m.ExcPending
	if v2314 != 0 {
		goto L3
	} else {
		goto L514
	}
L499:
	;
	goto L498
L500:
	;
	v2284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2270)), 112, 4)))
	v2285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2284)), 0, 4)))
	v2288 = v2283 + v2285<<(uint(int32(5))%32)
	v2289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2288)), 7560, 4)))
	if v2289 == int32(0) {
		goto L505
	} else {
		goto L506
	}
L501:
	;
	v2280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 32, 4)))
	if v2280 != 0 {
		v2283 = v2280
		goto L500
	} else {
		goto L504
	}
L502:
	;
	goto L503
L503:
	;
	v2282 = F__current_thd(m)
	mBase = m.M
	v2283 = v2282
	goto L500
L504:
	;
	goto L503
L505:
	;
	goto L499
L506:
	;
	v2292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2270)), 4, 4)))
	if v2292 != 0 {
		goto L508
	} else {
		goto L509
	}
L507:
	;
	v2300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2299)), 10, 1))))
	if v2300&int32(1) == int32(0) {
		goto L505
	} else {
		goto L512
	}
L508:
	;
	v2293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2292)), 552, 4)))
	if v2293 != 0 {
		v2299 = v2284
		goto L507
	} else {
		goto L511
	}
L509:
	;
	goto L510
L510:
	;
	v2294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2288)), 7564, 1))))
	v2296 = v2294 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2288)), 7564, 1))) = uint8(v2296)
	v2298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2270)), 112, 4)))
	v2299 = v2298
	goto L507
L511:
	;
	goto L510
L512:
	;
	v2305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2288)), 7564, 1))))
	v2307 = v2305 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2288)), 7564, 1))) = uint8(v2307)
	goto L505
L513:
	;
	m.G0 = v2257 + int32(528)
	if v2313 != 0 {
		v2479 = v1349
		v2481 = v2240
		goto L12
	} else {
		goto L518
	}
L514:
	;
	if v2313 == int32(0) {
		goto L513
	} else {
		goto L515
	}
L515:
	;
	if v2313 == int32(1) {
		goto L513
	} else {
		goto L516
	}
L516:
	;
	v2319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2261)), 40, 4)))
	v2320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2319)), 4, 4)))
	v2322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320)), 0, 4)))
	v2323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2322)), 40, 4)))
	m.T0[v2323].(func(*base.Module, int32, int32, int32))(m, v2320, v2313, int32(0))
	mBase = m.M
	v2325 = m.ExcPending
	if v2325 != 0 {
		goto L3
	} else {
		goto L517
	}
L517:
	;
	goto L513
L518:
	;
	v2330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	F__ZL19write_log_completedP16st_ddl_log_stateb(m, v2330)
	mBase = m.M
	v2332 = m.ExcPending
	if v2332 != 0 {
		goto L3
	} else {
		goto L519
	}
L519:
	;
	v2333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v2334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2333)), 4059, 1))))
	if v2334&int32(4) == int32(0) {
		goto L520
	} else {
		goto L521
	}
L520:
	;
	v2339 = int32(0)
	v2340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v2341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v2343 = F__Z13write_bin_logP3THDbPKcmb(m, l0, v2339, v2340, v2341, v2339)
	mBase = m.M
	v2344 = m.ExcPending
	if v2344 != 0 {
		goto L3
	} else {
		goto L523
	}
L521:
	;
	goto L522
L522:
	;
	v2347 = F__ZL29alter_partition_lock_handlingP18st_lock_param_type(m, v26+int32(24))
	mBase = m.M
	v2348 = m.ExcPending
	if v2348 != 0 {
		goto L3
	} else {
		goto L524
	}
L523:
	;
	goto L522
L524:
	;
	if v2347 != 0 {
		goto L10
	} else {
		goto L525
	}
L525:
	;
	goto L14
L526:
	;
	F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m, v43, int32(8))
	mBase = m.M
	v2378 = m.ExcPending
	if v2378 != 0 {
		goto L3
	} else {
		goto L529
	}
L527:
	;
	goto L528
L528:
	;
	v2379 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 8)))
	v2380 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4))) = int32(8663713)
	v2383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v2384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2383)), 0, 4)))
	v2385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2384)), 368, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = int32(0)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = uint32(v2380)
	v2389 = v2379 + v2380
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = uint32(v2389)
	v2394 = F_my_snprintf(m, v26+int32(640), int32(80), v2385, v26)
	mBase = m.M
	v2395 = m.ExcPending
	if v2395 != 0 {
		goto L3
	} else {
		goto L530
	}
L529:
	;
	goto L528
L530:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10064, 8))) = v2389
	v2397 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8)))
	v2398 = int64(0)
	if v2398 < v2389 {
		goto L531
	} else {
		goto L532
	}
L531:
	;
	v2401 = v2389
	goto L533
L532:
	;
	v2401 = v2398
	goto L533
L533:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8))) = v2397 + v2401
	v2404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v2405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v2405 != 0 {
		goto L535
	} else {
		goto L536
	}
L534:
	;
	v2569 = int32(0)
	goto L9
L535:
	;
	v2406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 564, 1))))
	if v2406 != 0 {
		goto L534
	} else {
		goto L538
	}
L536:
	;
	goto L537
L537:
	;
	v2409 = v26 + int32(640)
	v2411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 556, 4)))
	switch v2411 - int32(3) {
	case 0:
		goto L543
	default:
		goto L542
	case 2, 3:
		goto L540
	}
L538:
	;
	goto L537
L539:
	;
	goto L534
L540:
	;
	goto L539
L541:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 544, 8))) = int64(0)
	v2438 = v2404 + int32(18)
	if v2409 != 0 {
		goto L548
	} else {
		goto L549
	}
L542:
	;
	v2422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 688, 4)))
	v2423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2422)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 552, 4))) = v2423
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 536, 8))) = v2389
	v2428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 564, 1))))
	if v2428 != 0 {
		goto L544
	} else {
		goto L545
	}
L543:
	;
	v2414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 688, 4)))
	v2415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2414)), 60, 4)))
	v2416 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 536, 8))) = v2416 + v2389
	v2419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 552, 4))) = v2415 + v2419
	goto L541
L544:
	;
	v2429 = int32(3)
	goto L546
L545:
	;
	v2429 = int32(1)
	goto L546
L546:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 556, 4))) = v2429
	if v2428 == int32(0) {
		goto L541
	} else {
		goto L547
	}
L547:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 560, 4))) = int32(3)
	goto L541
L548:
	;
	v2440 = F_strmake(m, v2438, v2409, int32(511))
	mBase = m.M
	goto L539
L549:
	;
	goto L550
L550:
	;
	v2441 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2438)), 0, 1))) = uint8(v2441)
	goto L540
L551:
	;
	goto L10
L552:
	;
	goto L10
L553:
	;
	goto L10
L554:
	;
	F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m, v43, int32(8))
	mBase = m.M
	v2567 = m.ExcPending
	if v2567 != 0 {
		goto L3
	} else {
		goto L555
	}
L555:
	;
	v2569 = v2559
	goto L9
}
func F__Z26fts_config_set_index_valueP5trx_tP12dict_index_tPKcP12fts_string_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int64
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = int32(8768171)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(1)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v17
	v21 = F_strlen(m, int32(8660550))
	mBase = m.M
	v24 = F___wrap_malloc(m, v21+int32(50))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		v29 = F___stpcpy(m, v24, int32(8660550))
		mBase = m.M
		v30 = v24 + v21
		v31 = int32(95)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v31)
		v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v33
		v39 = F_snprintf(m, v30+int32(1), int32(49), int32(8418975), v10)
		mBase = m.M
		v40 = m.ExcPending
		if v40 != 0 {
			return int32(0)
		} else {
			v43 = F__Z20fts_config_set_valueP5trx_tP11fts_table_tPKcPK12fts_string_t(m, l0, v10+int32(8), v24, l2)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				if v24 == int32(0) {
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v48 == int32(0) {
					} else {
						v52 = F_malloc_usable_size(m, v24)
						mBase = m.M
						v55 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v52))
					}
				}
				F_dlfree(m, v24)
				mBase = m.M
				m.G0 = v10 + int32(48)
				return v43
			}
		}
	}
}
func F__Z26print_explain_message_lineP18select_result_sinkhbjPKcPyS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v323 int64
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v408 int32
	_ = v408
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v576 int64
	_ = v576
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v611 int32
	_ = v611
	v14 = m.G0
	v16 = v14 - int32(112)
	m.G0 = v16
	goto L1
L1:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v21 = F_alloc_root(m, v19, int32(84))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v21 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	v31 = F__ZN4ItemC2EP3THD(m, v21, v18)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(16278920)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(16278044)
	v36 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 74, 1))) = uint8(v36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 56, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 52, 4))) = int32(8760815)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 8))) = int64(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4))) = int32(18519724)
	v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 68, 2))))
	v50 = v48 | v36
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 68, 2))) = uint16(v50)
	goto L9
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 100, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v16 + int32(100)
	goto L10
L10:
	;
	v61 = F_alloc_root(m, v19, int32(96))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v61 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L5
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	v69 = F__ZN4ItemC2EP3THD(m, v61, v18)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 88, 8))) = base.I64_extend_i32_s(l3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 80, 4))) = int32(16265600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(16264724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = int32(11)
	goto L17
L16:
	;
	goto L17
L17:
	;
	goto L18
L18:
	;
	v84 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if v84 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L5
	} else {
		goto L22
	}
L21:
	;
	goto L19
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L23:
	;
	goto L27
L24:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = int32(0)
	goto L23
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(18584248)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v84
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v103
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v105 + int32(1)
	goto L23
L27:
	;
	v110 = F_alloc_root(m, v19, int32(84))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v110 != 0 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L5
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	v118 = F_strlen(m, l4)
	mBase = m.M
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403932, 0, 4)))
	v121 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v110, v18, l4, v118, v120)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L5
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	goto L36
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 80, 4))) = int32(16352904)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = int32(16352024)
	goto L34
L36:
	;
	v129 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v129 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L5
	} else {
		goto L40
	}
L39:
	;
	goto L37
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	goto L45
L42:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4))) = int32(0)
	goto L41
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4))) = v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = int32(18584248)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v129
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v148
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v150 + int32(1)
	goto L41
L45:
	;
	v155 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v155 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L47:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L5
	} else {
		goto L49
	}
L48:
	;
	goto L46
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L50:
	;
	if l1&int32(4) == int32(0) {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))) = int32(0)
	goto L50
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(18584248)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v155
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v174
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v176 + int32(1)
	goto L50
L54:
	;
	goto L64
L55:
	;
	goto L56
L56:
	;
	v185 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v185 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L5
	} else {
		goto L60
	}
L59:
	;
	goto L57
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L61:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = int32(0)
	goto L54
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4))) = int32(18584248)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v185
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v204
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v206 + int32(1)
	goto L54
L64:
	;
	v212 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L66
	} else {
		goto L68
	}
L65:
	;
	if v286 != 0 {
		goto L90
	} else {
		goto L91
	}
L66:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L5
	} else {
		goto L88
	}
L67:
	;
	v232 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L66
	} else {
		goto L73
	}
L68:
	;
	if v212 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4))) = int32(0)
	goto L67
L70:
	;
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4))) = int32(18584248)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = v212
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v225
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v227 + int32(1)
	goto L67
L72:
	;
	v250 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L66
	} else {
		goto L78
	}
L73:
	;
	if v232 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = int32(18584248)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4))) = v232
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v240
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v242 + int32(1)
	goto L72
L75:
	;
	goto L76
L76:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = int32(0)
	goto L72
L77:
	;
	v268 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L66
	} else {
		goto L83
	}
L78:
	;
	if v250 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4))) = int32(18584248)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v250
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v258
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v260 + int32(1)
	goto L77
L80:
	;
	goto L81
L81:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4))) = int32(0)
	goto L77
L82:
	;
	v286 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L66
	} else {
		goto L87
	}
L83:
	;
	if v268 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = int32(18584248)
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = v268
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v276
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v278 + int32(1)
	goto L82
L85:
	;
	goto L86
L86:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = int32(0)
	goto L82
L87:
	;
	goto L65
L88:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L89:
	;
	v310 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 2))) = uint16(v310)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v16 + int32(34)
	goto L94
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = int32(18584248)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4))) = v286
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v301
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v303 + int32(1)
	goto L89
L91:
	;
	goto L92
L92:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = int32(0)
	goto L89
L93:
	;
	v598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 1))))
	if v598 == int32(1) {
		goto L201
	} else {
		goto L202
	}
L94:
	;
	if l5 != 0 {
		goto L99
	} else {
		goto L100
	}
L95:
	;
	v597 = base.B2i32(v569 != int32(0))
	goto L93
L96:
	;
	v575 = int32(m.ExcTag)
	v576 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 1))))
	if v579 == int32(1) {
		goto L193
	} else {
		goto L194
	}
L97:
	;
	if l2 != 0 {
		goto L131
	} else {
		goto L132
	}
L98:
	;
	if v327 != 0 {
		goto L116
	} else {
		goto L117
	}
L99:
	;
	v323 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	v324 = F__ZN13Binary_string16append_ulonglongEy(m, v16+int32(16), v323)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L96
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	goto L108
L102:
	;
	goto L103
L103:
	;
	v327 = F_alloc_root(m, v19, int32(84))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L96
	} else {
		goto L107
	}
L106:
	;
	goto L98
L107:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L108:
	;
	v336 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	if v336 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L110:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L96
	} else {
		goto L112
	}
L111:
	;
	goto L109
L112:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L113:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(0)
	goto L97
L114:
	;
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4))) = int32(18584248)
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = v336
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v355
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v357 + int32(1)
	goto L97
L116:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403932, 0, 4)))
	v365 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v327, v18, v361, v362, v364)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L96
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	goto L120
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 80, 4))) = int32(16352904)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4))) = int32(16352024)
	goto L118
L120:
	;
	v373 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	if v373 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L122:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L96
	} else {
		goto L124
	}
L123:
	;
	goto L121
L124:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L125:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4))) = int32(0)
	goto L97
L126:
	;
	goto L127
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 4, 4))) = v327
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4))) = int32(18584248)
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4))) = v373
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v392
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v394 + int32(1)
	goto L97
L128:
	;
	if l6 != 0 {
		goto L163
	} else {
		goto L164
	}
L129:
	;
	goto L143
L130:
	;
	if v401 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L131:
	;
	goto L134
L132:
	;
	goto L133
L133:
	;
	if l1&int32(2) == int32(0) {
		goto L128
	} else {
		goto L139
	}
L134:
	;
	v401 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L96
	} else {
		goto L138
	}
L137:
	;
	goto L130
L138:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L139:
	;
	goto L129
L140:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4))) = int32(0)
	goto L129
L141:
	;
	goto L142
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 4))) = int32(18584248)
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4))) = v401
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v424
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v426 + int32(1)
	goto L129
L143:
	;
	v432 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	if v432 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L145:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L96
	} else {
		goto L147
	}
L146:
	;
	goto L144
L147:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L148:
	;
	if l2 == int32(0) {
		goto L128
	} else {
		goto L152
	}
L149:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4))) = int32(0)
	goto L148
L150:
	;
	goto L151
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4))) = int32(18584248)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4))) = v432
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v451
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v453 + int32(1)
	goto L148
L152:
	;
	goto L153
L153:
	;
	v460 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	if v460 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L155:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L96
	} else {
		goto L157
	}
L156:
	;
	goto L154
L157:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L158:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 4))) = int32(0)
	goto L128
L159:
	;
	goto L160
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 4))) = int32(18584248)
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4))) = v460
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v479
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v481 + int32(1)
	goto L128
L161:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16248, 4)))
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 556, 4)))
	if v562 == int32(5) {
		v597 = int32(1)
		goto L93
	} else {
		goto L191
	}
L162:
	;
	if v487 != 0 {
		goto L179
	} else {
		goto L180
	}
L163:
	;
	goto L166
L164:
	;
	goto L165
L165:
	;
	goto L171
L166:
	;
	v487 = F_alloc_root(m, v19, int32(84))
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L96
	} else {
		goto L170
	}
L169:
	;
	goto L162
L170:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L171:
	;
	v496 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	if v496 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L173:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L96
	} else {
		goto L175
	}
L174:
	;
	goto L172
L175:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L176:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4))) = int32(0)
	goto L161
L177:
	;
	goto L178
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 4))) = int32(18584248)
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4))) = v496
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v515
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v517 + int32(1)
	goto L161
L179:
	;
	v521 = F_strlen(m, l6)
	mBase = m.M
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403932, 0, 4)))
	v524 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v487, v18, l6, v521, v523)
	mBase = m.M
	v525 = m.ExcPending
	if v525 != 0 {
		goto L96
	} else {
		goto L182
	}
L180:
	;
	goto L181
L181:
	;
	goto L183
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 80, 4))) = int32(16352904)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 4))) = int32(16352024)
	goto L181
L183:
	;
	v532 = F_alloc_root(m, v19, int32(8))
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	if v532 == int32(0) {
		goto L188
	} else {
		goto L189
	}
L185:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L96
	} else {
		goto L187
	}
L186:
	;
	goto L184
L187:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L188:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 4))) = int32(0)
	goto L161
L189:
	;
	goto L190
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 4, 4))) = v487
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 4))) = int32(18584248)
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 4))) = v532
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v551
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v553 + int32(1)
	goto L161
L191:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 0, 4)))
	v569 = m.T0[v568].(func(*base.Module, int32, int32) int32)(m, l0, v16+int32(100))
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L96
	} else {
		goto L192
	}
L192:
	;
	goto L95
L193:
	;
	v582 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 1))) = uint8(v582)
	goto L196
L194:
	;
	goto L195
L195:
	;
	{
		m.ExcTag = uint32(v575)
		m.ExcVals[0] = uint64(v576)
		m.ExcPending = 1
	}
	goto L5
L196:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	F_my_free(m, v584)
	mBase = m.M
	v586 = m.ExcPending
	if v586 != 0 {
		goto L198
	} else {
		goto L199
	}
L197:
	;
	goto L195
L198:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v592 = m.ExcPending
	if v592 != 0 {
		goto L5
	} else {
		goto L200
	}
L199:
	;
	goto L197
L200:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L201:
	;
	v601 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 1))) = uint8(v601)
	goto L204
L202:
	;
	goto L203
L203:
	;
	m.G0 = v16 + int32(112)
	return v597
L204:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	F_my_free(m, v603)
	mBase = m.M
	v605 = m.ExcPending
	if v605 != 0 {
		goto L206
	} else {
		goto L207
	}
L205:
	;
	goto L203
L206:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v611 = m.ExcPending
	if v611 != 0 {
		goto L5
	} else {
		goto L208
	}
L207:
	;
	goto L205
L208:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z26rec_get_nth_field_offs_oldPKhmPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(4))), 0, 2))))
	v8 = int32(8)
	if base.Ui32(l1) < base.Ui32(int32(base.Ui32((v7<<(uint(v8)%32)|int32(base.Ui32(v7)>>(uint(v8)%32)))&int32(2046))>>(uint(int32(1))%32))) {
		if v7&int32(256) != 0 {
			if l1 != 0 {
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-l1-int32(6))), 0, 1))))
				v27 = v24 & int32(127)
			} else {
				v27 = int32(0)
			}
			v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-l1-int32(7))), 0, 1))))
			if int32(0) <= v31 {
				v74 = v31
				v75 = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v74 - v75
				return v75
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(-1)
				return v27
			}
		} else {
			if l1 == int32(0) {
				v57 = int32(0)
				v58 = int32(-8)
			} else {
				v42 = l1 << (uint(int32(1)) % 32)
				v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v42-int32(6))), 0, 2))))
				v47 = int32(8)
				v57 = (v46<<(uint(v47)%32) | int32(base.Ui32(v46)>>(uint(v47)%32))) & int32(16383)
				v58 = int32(-8) - v42
			}
			v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+l0)), 0, 2))))
			v61 = int32(8)
			v66 = base.I32_extend16_s(v60<<(uint(v61)%32) | int32(base.Ui32(v60)>>(uint(v61)%32)))
			if v66 < int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(-1)
				return v57
			} else {
				v74 = v66 & int32(16383)
				v75 = v57
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v74 - v75
				return v75
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8883106), int32(8705966), int32(1070))
		mBase = m.M
		v85 = m.ExcPending
		if v85 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__Z26sp_create_assignment_instrP3THDbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v218 int32
	_ = v218
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4396, 4)))
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v218
L2:
	;
	v218 = int32(0)
	goto L1
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 3060, 4)))
	if v170 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L6:
	;
	return int32(0)
L7:
	;
	if v15 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2704, 4)))
	if v19 == int32(18584248) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 3060, 4)))
	if v50 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L10:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4)))
	if l1 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v25 = int32(12)
	goto L13
L12:
	;
	v25 = int32(20)
	goto L13
L13:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v25)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4396, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v27 - v29
	if l2 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v36 = int32(16784392)
	goto L16
L15:
	;
	v36 = int32(16784344)
	goto L16
L16:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4096, 4)))
	if v37 == int32(2) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v40 = int32(16784400)
	goto L19
L18:
	;
	v40 = v36
	goto L19
L19:
	;
	v43 = F__ZN3LEX17new_sp_instr_stmtEP3THDRK25st_mysql_const_lex_stringS4_(m, v11, l0, v40, v9+int32(8))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L6
	} else {
		goto L20
	}
L20:
	;
	if v43 == int32(0) {
		goto L9
	} else {
		goto L21
	}
L21:
	;
	v218 = int32(1)
	goto L1
L22:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2792, 4)))
	if v58 == int32(18584248) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v57 = int32(0)
	goto L22
L24:
	;
	goto L25
L25:
	;
	v55 = v50 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 3060, 4))) = v55
	v57 = v55
	goto L22
L26:
	;
	if v57 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2792, 4))) = v61
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2800, 4)))
	v65 = v63 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2800, 4))) = v65
	if v65 != 0 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2796, 4))) = v11 + int32(2792)
	goto L26
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2320, 4))) = v85
	v90 = F__ZN18st_select_lex_unit14set_nest_levelEi(m, v11+int32(120), int32(0))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L6
	} else {
		goto L35
	}
L30:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2104, 4))) = v73 & int32(-16777217)
	v85 = v11 + int32(1608)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v57<<(uint(int32(2))%32)+int32(2800))), 0, 4)))
	v85 = v84
	goto L29
L33:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4096, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4396, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2336, 4)))
	if v144 == int32(18584248) {
		goto L58
	} else {
		goto L59
	}
L34:
	;
	v121 = int32(1)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4396, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2336, 4)))
	if v123 == int32(18584248) {
		v218 = v121
		goto L1
	} else {
		goto L52
	}
L35:
	;
	if v90 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4)))
	if v92 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v97 = v92
	goto L40
L38:
	;
	goto L39
L39:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1552, 4)))
	if v108 != 0 {
		goto L45
	} else {
		goto L46
	}
L40:
	;
	v99 = F__ZN13st_select_lex16check_parametersEPS_(m, v97, v92)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L6
	} else {
		goto L42
	}
L41:
	;
	goto L39
L42:
	;
	if v99 != 0 {
		goto L34
	} else {
		goto L43
	}
L43:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	if v101 != 0 {
		v97 = v101
		goto L40
	} else {
		goto L44
	}
L44:
	;
	goto L41
L45:
	;
	v109 = F__ZN13st_select_lex16check_parametersEPS_(m, v108, v92)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L6
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v111 = F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv(m, v11)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L6
	} else {
		goto L50
	}
L48:
	;
	if v109 != 0 {
		goto L34
	} else {
		goto L49
	}
L49:
	;
	goto L47
L50:
	;
	if v111 == int32(0) {
		goto L33
	} else {
		goto L51
	}
L51:
	;
	goto L34
L52:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2336, 4))) = v126
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2344, 4)))
	v130 = v128 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2344, 4))) = v130
	if v130 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2340, 4))) = v122 + int32(2336)
	goto L55
L54:
	;
	goto L55
L55:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4)))
	if v137 == int32(0) {
		v218 = v121
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v140 = F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m, l0, v137)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L6
	} else {
		goto L57
	}
L57:
	;
	v218 = v121
	goto L1
L58:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4096, 4))) = v142
	goto L2
L59:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2336, 4))) = v147
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2344, 4)))
	v151 = v149 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2344, 4))) = v151
	if v151 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2340, 4))) = v143 + int32(2336)
	goto L62
L61:
	;
	goto L62
L62:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	if v158 == int32(0) {
		goto L58
	} else {
		goto L63
	}
L63:
	;
	v161 = F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m, l0, v158)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L6
	} else {
		goto L64
	}
L64:
	;
	if v161 == int32(0) {
		goto L58
	} else {
		goto L65
	}
L65:
	;
	v218 = int32(1)
	goto L1
L66:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2792, 4)))
	if v178 == int32(18584248) {
		goto L70
	} else {
		goto L71
	}
L67:
	;
	v177 = int32(0)
	goto L66
L68:
	;
	goto L69
L69:
	;
	v175 = v170 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 3060, 4))) = v175
	v177 = v175
	goto L66
L70:
	;
	if v177 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2792, 4))) = v181
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2800, 4)))
	v185 = v183 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2800, 4))) = v185
	if v185 != 0 {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2796, 4))) = v11 + int32(2792)
	goto L70
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2320, 4))) = v205
	goto L2
L74:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2104, 4))) = v193 & int32(-16777217)
	v205 = v11 + int32(1608)
	goto L73
L75:
	;
	goto L76
L76:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v177<<(uint(int32(2))%32)+int32(2800))), 0, 4)))
	v205 = v204
	goto L73
}
func F__Z26srv_mon_set_module_control12monitor_id_t12mon_option_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int64
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int64
	_ = v147
	var v151 int32
	_ = v151
	var v152 int64
	_ = v152
	var v157 int64
	_ = v157
	var v163 int64
	_ = v163
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v181 int64
	_ = v181
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v187 int64
	_ = v187
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int64
	_ = v202
	var v204 int32
	_ = v204
	var v205 int64
	_ = v205
	var v212 int64
	_ = v212
	var v213 int64
	_ = v213
	var v215 int64
	_ = v215
	var v219 int32
	_ = v219
	var v220 int64
	_ = v220
	var v222 int32
	_ = v222
	var v223 int64
	_ = v223
	var v230 int64
	_ = v230
	var v231 int64
	_ = v231
	var v233 int64
	_ = v233
	var v237 int32
	_ = v237
	var v244 int64
	_ = v244
	var v247 int64
	_ = v247
	var v249 int64
	_ = v249
	var v256 int64
	_ = v256
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v273 int64
	_ = v273
	var v276 int32
	_ = v276
	var v277 int64
	_ = v277
	var v279 int64
	_ = v279
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v330 int64
	_ = v330
	var v333 int32
	_ = v333
	var v334 int64
	_ = v334
	var v336 int64
	_ = v336
	var v342 int64
	_ = v342
	var v344, v344__h uint64
	_, _ = v344, v344__h
	var v349, v349__h uint64
	_, _ = v349, v349__h
	var v350 int32
	_ = v350
	var v354, v354__h uint64
	_, _ = v354, v354__h
	var v359, v359__h uint64
	_, _ = v359, v359__h
	var v367 int32
	_ = v367
	var v375 int32
	_ = v375
	var v383 int32
	_ = v383
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	v18 = m.G0
	v20 = v18 - int32(160)
	m.G0 = v20
	if l0 < int32(197) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = int32(1)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0*int32(24))), 18632572, 4)))
	if v27&v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8739236), int32(8703585), int32(1105))
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L24
	} else {
		goto L88
	}
L4:
	;
	if l0 != int32(195) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8778949), int32(8703585), int32(1110))
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		goto L24
	} else {
		goto L87
	}
L7:
	;
	m.G0 = v20 + int32(160)
	return
L8:
	;
	v35 = int32(base.Ui32(v27)>>(uint(int32(4))%32)) & int32(1)
	v38 = base.B2i32(v35 == int32(0)) + l0
	if int32(195) < v38 {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	v41 = v24
	v42 = int32(0)
	goto L10
L10:
	;
	v57 = v41*int32(96) + int32(27548464)
	v61 = v41
	v63 = v41*int32(24) + int32(18632560)
	v67 = v42
	goto L12
L11:
	;
	v41 = v38
	v42 = v35
	goto L10
L12:
	;
	v73 = v63 + int32(12)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if v74&int32(1) == int32(0) {
		v84 = v67
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L7
L14:
	;
	v383 = v61 + int32(1)
	if v383 != int32(196) {
		v57 = v57 + int32(96)
		v61 = v383
		v63 = v63 + int32(24)
		v67 = v375
		goto L12
	} else {
		goto L86
	}
L15:
	;
	v85 = int32(1)
	v86 = v85 << (uint(v61) % 32)
	v90 = int32(base.Ui32(v61)>>(uint(int32(3))%32)) & int32(536870908)
	v92 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v90, int32(27567280), 4)))))
	if l1 != v85 {
		goto L21
	} else {
		goto L22
	}
L16:
	;
	v79 = int32(0)
	if v67 != 0 {
		v84 = v79
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if l0 != int32(195) {
		goto L7
	} else {
		goto L18
	}
L18:
	;
	if v74&int32(16) == int32(0) {
		v375 = v79
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v84 = v79
	goto L15
L20:
	;
	F__ZN2ib4infoD2Ev(m, v105)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L24
	} else {
		goto L85
	}
L21:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	if v133&int32(2) != 0 {
		goto L33
	} else {
		goto L34
	}
L22:
	;
	if v86&v92 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v99 = v20 + int32(16)
	base.MemoryFill(m, v99, int32(0), int32(140))
	v105 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v99)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	return
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 156, 4))) = int32(8910106)
	goto L26
L26:
	;
	v111 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v105, v20+int32(156))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v126 = int32(m.ExcTag)
	v127 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	F__ZN2ib4infoD2Ev(m, v105)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L24
	} else {
		goto L32
	}
L29:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v113
	v117 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v111, v20+int32(12))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 156, 4))) = int32(8853857)
	v123 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v117, v20+int32(156))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L20
L32:
	;
	{
		m.ExcTag = uint32(v126)
		m.ExcVals[0] = uint64(v127)
		m.ExcPending = 1
	}
	goto L24
L33:
	;
	F__Z32srv_mon_process_existing_counter12monitor_id_t12mon_option_t(m, v61, l1)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L24
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v139 = v90 + int32(27567280)
	switch l1 - int32(1) {
	case 0:
		goto L42
	case 1:
		goto L38
	case 2:
		goto L41
	case 3:
		goto L40
	default:
		goto L39
	}
L36:
	;
	goto L35
L37:
	;
	v342 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v342
	v344, v344__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v57, int32(8), v344, v344__h)
	v349, v349__h = 0x8000000000000000, 0x7fffffffffffffff
	v350 = int32(0)
	base.Simd_p_v128_store(m, v57+int32(56), v350, v349, v349__h)
	v354, v354__h = 0x7fffffffffffffff, 0x0
	base.Simd_p_v128_store(m, v57+int32(40), v350, v354, v354__h)
	v359, v359__h = 0x0, 0x8000000000000000
	base.Simd_p_v128_store(m, v57+int32(24), v350, v359, v359__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(80))), 0, 8))) = v342
	v375 = v84
	goto L14
L38:
	;
	v312 = int32(0)
	v313 = base.AtomicRmwAnd32(m, v139, v312, v86^int32(-1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(88))), 0, 4))) = int32(2)
	v318 = int32(8)
	v323 = m.G0
	v325 = v323 - int32(16)
	m.G0 = v325
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 8))) = int64(0)
	v330 = int64(1000000000)
	v333 = F___wasi_clock_time_get(m, v312, v330, v325+v318)
	mBase = m.M
	v334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 8)))
	v336 = base.I64_div_u_s(v334, v330)
	goto L83
L39:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8703585), int32(1192))
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L24
	} else {
		goto L80
	}
L40:
	;
	v289 = int32(0)
	v290 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v139, int32(0), 4)))))
	if v290&v86 == v289 {
		goto L37
	} else {
		goto L74
	}
L41:
	;
	v194 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v139, int32(0), 4)))))
	v195 = v194 & v86
	if v195 != 0 {
		goto L51
	} else {
		goto L52
	}
L42:
	;
	v141 = base.AtomicRmwOr32(m, v139, int32(0), v86)
	v143 = v57 + int32(88)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	if v144 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(1)
	v174 = m.G0
	v176 = v174 - int32(16)
	m.G0 = v176
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 8))) = int64(0)
	v181 = int64(1000000000)
	v184 = F___wasi_clock_time_get(m, int32(0), v181, v176+int32(8))
	mBase = m.M
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 8)))
	v187 = base.I64_div_u_s(v185, v181)
	goto L49
L44:
	;
	v146 = v57 + int32(40)
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 8)))
	if v147 != int64(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v151 = v57 + int32(32)
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 8)))
	if v152 != int64(0) {
		goto L43
	} else {
		goto L46
	}
L46:
	;
	v157 = int64(9223372036854775807)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57-int32(-64))), 0, 8))) = v157
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 8))) = v157
	v163 = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(56))), 0, 8))) = v163
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 8))) = v163
	goto L43
L47:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v187
	v375 = v84
	goto L14
L49:
	;
	goto L50
L50:
	;
	m.G0 = v176 + int32(16)
	goto L47
L51:
	;
	v199 = base.AtomicRmwAnd32(m, v139, int32(0), v86^int32(-1))
	goto L53
L52:
	;
	goto L53
L53:
	;
	v201 = v57 + int32(32)
	v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 8)))
	v204 = v57 + int32(56)
	v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 8)))
	if v205 != int64(-9223372036854775807-1) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v219 = v57 + int32(40)
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 8)))
	v222 = v57 - int32(-64)
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 8)))
	if v223 != int64(9223372036854775807) {
		goto L61
	} else {
		goto L62
	}
L55:
	;
	if v202 == int64(-9223372036854775807-1) {
		goto L54
	} else {
		goto L58
	}
L56:
	;
	v215 = v202
	goto L57
L57:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 8))) = v215
	goto L54
L58:
	;
	v212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(48))), 0, 8)))
	v213 = v212 + v202
	if v213 <= v205 {
		goto L54
	} else {
		goto L59
	}
L59:
	;
	v215 = v213
	goto L57
L60:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	if v237&int32(8) == int32(0) {
		goto L66
	} else {
		goto L67
	}
L61:
	;
	if v220 == int64(9223372036854775807) {
		goto L60
	} else {
		goto L64
	}
L62:
	;
	v233 = v220
	goto L63
L63:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 8))) = v233
	goto L60
L64:
	;
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(48))), 0, 8)))
	v231 = v230 + v220
	if v223 <= v231 {
		goto L60
	} else {
		goto L65
	}
L65:
	;
	v233 = v231
	goto L63
L66:
	;
	v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(24))), 0, 8)))
	v247 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(48))), 0, 8)))
	v249 = v244 + v247
	goto L68
L67:
	;
	v249 = int64(0)
	goto L68
L68:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 8))) = int64(9223372036854775807)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 8))) = int64(-9223372036854775807 - 1)
	v256 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(24))), 0, 8))) = v256
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(48))), 0, 8))) = v249
	v261 = int32(16)
	v266 = m.G0
	v268 = v266 - v261
	m.G0 = v268
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 8, 8))) = v256
	v273 = int64(1000000000)
	v276 = F___wasi_clock_time_get(m, int32(0), v273, v268+int32(8))
	mBase = m.M
	v277 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 8, 8)))
	v279 = base.I64_div_u_s(v277, v273)
	goto L71
L69:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v261)), 0, 8))) = v279
	if v195 == int32(0) {
		v375 = v84
		goto L14
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	m.G0 = v268 + int32(16)
	goto L69
L73:
	;
	v288 = base.AtomicRmwOr32(m, v139, int32(0), v86)
	v375 = v84
	goto L14
L74:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v294
	goto L75
L75:
	;
	F__Z17sql_print_warningPKcz(m, int32(8826327), v20)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L24
	} else {
		goto L79
	}
L78:
	;
	v375 = v84
	goto L14
L79:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L81:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v318)), 0, 8))) = v336
	v375 = v84
	goto L14
L83:
	;
	goto L84
L84:
	;
	m.G0 = v325 + int32(16)
	goto L81
L85:
	;
	v375 = v84
	goto L14
L86:
	;
	goto L13
L87:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L88:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(1056)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 540, 4))) = v5
	v14 = F__Z16time_to_datetimeP3THDPK13st_mysql_timePS1_(m, l0, l1, l2)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 == int32(0) {
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 1))))
			if v20&int32(4) == int32(0) {
				v199 = v5
				m.G0 = v10 + int32(1056)
				return v199
			} else {
				v25 = int32(1)
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if v26 != 0 {
					v42 = v25
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					if v27 != 0 {
						v42 = v25
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						if v28 != 0 {
							v42 = v25
						} else {
							v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
							if v30 != int32(1) {
								v42 = int32(0)
							} else {
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
								if v33 != 0 {
									v42 = int32(1)
								} else {
									v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
									if v35 != 0 {
										v42 = int32(1)
									} else {
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
										if v38 != 0 {
											v42 = int32(1)
										} else {
											v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
											v42 = base.B2i32(v39 != int32(0))
										}
									}
								}
							}
						}
					}
				}
				v45 = base.I64_extend_i32_u(l3 & int32(58720256))
				v47 = v10 + int32(540)
				v48 = int32(0)
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
				if v51 == int32(2) {
					v113 = v48
				} else {
					if v42 != 0 {
						if v45&int64(8388608) != int64(0) {
							v58 = int32(2)
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							if v59 == int32(0) {
								v105 = v58
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
								v113 = int32(1)
							} else {
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
								if v62 == int32(0) {
									v105 = v58
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
									v113 = int32(1)
								} else {
									v66 = int32(2)
									v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
									if v67 != 0 {
										v105 = v66
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
										v113 = int32(1)
									} else {
										if v45&int64(33554432) != int64(0) {
											v113 = v48
										} else {
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											if v72 == int32(0) {
												v113 = v48
											} else {
												v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
												v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(18548351))), 0, 1))))
												if base.Ui32(v75) <= base.Ui32(v78) {
													v113 = v48
												} else {
													if v72 != int32(2) {
														v105 = v66
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
														v113 = int32(1)
													} else {
														v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														if v82&int32(3) != 0 {
															v105 = v66
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
															v113 = int32(1)
														} else {
															v86 = base.I32_rem_u_s(v82, int32(100))
															if v86 == int32(0) {
																v90 = base.I32_rem_u_s(v82, int32(400))
																if v75 != int32(29) {
																	v105 = v66
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
																	v113 = int32(1)
																} else {
																	if v82 == int32(0) {
																		v105 = v66
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
																		v113 = int32(1)
																	} else {
																		if v90 != 0 {
																			v105 = v66
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
																			v113 = int32(1)
																		} else {
																			v113 = v48
																		}
																	}
																}
															} else {
																if v75 != int32(29) {
																	v105 = v66
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
																	v113 = int32(1)
																} else {
																	v113 = v48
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
						} else {
							v66 = int32(2)
							v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
							if v67 != 0 {
								v105 = v66
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
								v113 = int32(1)
							} else {
								if v45&int64(33554432) != int64(0) {
									v113 = v48
								} else {
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									if v72 == int32(0) {
										v113 = v48
									} else {
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
										v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(18548351))), 0, 1))))
										if base.Ui32(v75) <= base.Ui32(v78) {
											v113 = v48
										} else {
											if v72 != int32(2) {
												v105 = v66
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
												v113 = int32(1)
											} else {
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												if v82&int32(3) != 0 {
													v105 = v66
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
													v113 = int32(1)
												} else {
													v86 = base.I32_rem_u_s(v82, int32(100))
													if v86 == int32(0) {
														v90 = base.I32_rem_u_s(v82, int32(400))
														if v75 != int32(29) {
															v105 = v66
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
															v113 = int32(1)
														} else {
															if v82 == int32(0) {
																v105 = v66
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
																v113 = int32(1)
															} else {
																if v90 != 0 {
																	v105 = v66
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
																	v113 = int32(1)
																} else {
																	v113 = v48
																}
															}
														}
													} else {
														if v75 != int32(29) {
															v105 = v66
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
															v113 = int32(1)
														} else {
															v113 = v48
														}
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						if v45&int64(16777216) == int64(0) {
							v113 = v48
						} else {
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
							v105 = v101 | int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v105
							v113 = int32(1)
						}
					}
				}
				if v113 == int32(0) {
					v199 = v5
					m.G0 = v10 + int32(1056)
					return v199
				} else {
					v119 = v10 + int32(24)
					base.MemoryFill(m, v119, int32(0), int32(512))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 536, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = int32(16058372)
					v126 = int32(39)
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
					switch v128 + int32(2) {
					case 0, 1:
						v168 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))) = uint8(v168)
					case 2:
						v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
						v133 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 1))) = uint8(v133)
						v135 = int32(100)
						v136 = base.I32_div_u_s(v132, v135)
						v139 = int32(1)
						v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136&int32(255)<<(uint(v139)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 2))) = uint16(v141)
						v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v132-v136*v135)&int32(65535)<<(uint(v139)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 2, 2))) = uint16(v150)
						v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 7, 1))) = uint8(v133)
						v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152<<(uint(v139)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 5, 2))) = uint16(v157)
						v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
						v160 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 10, 1))) = uint8(v160)
						v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159<<(uint(v139)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 2))) = uint16(v164)
					case 3:
						v131 = F_my_datetime_to_str(m, l1, v119, v126)
						mBase = m.M
					case 4:
						v167 = F_my_time_to_str(m, l1, v119, v126)
						mBase = m.M
					default:
					}
					v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
					v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 4)))
					v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
					v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 1168, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8634776)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v119
					v187 = m.T0[v176].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v10+int32(544), int32(512), v179, v10)
					mBase = m.M
					v188 = m.ExcPending
					if v188 != 0 {
						return int32(0)
					} else {
						v189 = int32(1)
						F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, v189, int32(1292), v10+int32(544))
						mBase = m.M
						v195 = m.ExcPending
						if v195 != 0 {
							return int32(0)
						} else {
							v199 = v189
							m.G0 = v10 + int32(1056)
							return v199
						}
					}
				}
			}
		} else {
			v119 = v10 + int32(24)
			base.MemoryFill(m, v119, int32(0), int32(512))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 536, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = int32(16058372)
			v126 = int32(39)
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			switch v128 + int32(2) {
			case 0, 1:
				v168 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))) = uint8(v168)
			case 2:
				v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
				v133 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 1))) = uint8(v133)
				v135 = int32(100)
				v136 = base.I32_div_u_s(v132, v135)
				v139 = int32(1)
				v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136&int32(255)<<(uint(v139)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 2))) = uint16(v141)
				v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v132-v136*v135)&int32(65535)<<(uint(v139)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 2, 2))) = uint16(v150)
				v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 7, 1))) = uint8(v133)
				v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152<<(uint(v139)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 5, 2))) = uint16(v157)
				v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
				v160 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 10, 1))) = uint8(v160)
				v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159<<(uint(v139)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 2))) = uint16(v164)
			case 3:
				v131 = F_my_datetime_to_str(m, l1, v119, v126)
				mBase = m.M
			case 4:
				v167 = F_my_time_to_str(m, l1, v119, v126)
				mBase = m.M
			default:
			}
			v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
			v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 4)))
			v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
			v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
			v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 1168, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8634776)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v119
			v187 = m.T0[v176].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v10+int32(544), int32(512), v179, v10)
			mBase = m.M
			v188 = m.ExcPending
			if v188 != 0 {
				return int32(0)
			} else {
				v189 = int32(1)
				F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, v189, int32(1292), v10+int32(544))
				mBase = m.M
				v195 = m.ExcPending
				if v195 != 0 {
					return int32(0)
				} else {
					v199 = v189
					m.G0 = v10 + int32(1056)
					return v199
				}
			}
		}
	}
}
func F__Z26trx_purge_truncate_historyv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int64
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	var v74 int64
	_ = v74
	var v76 int64
	_ = v76
	var v77 int64
	_ = v77
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v133 int32
	_ = v133
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v180 int64
	_ = v180
	var v182 int64
	_ = v182
	var v184 int32
	_ = v184
	var v190 int64
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v210 int64
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int64
	_ = v352
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v367 int64
	_ = v367
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v406 int32
	_ = v406
	var v407, v407__h uint64
	_, _ = v407, v407__h
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v435 int32
	_ = v435
	var v442 int32
	_ = v442
	var v449 int64
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v465 int32
	_ = v465
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v485 int32
	_ = v485
	var v492 int32
	_ = v492
	var v505 int32
	_ = v505
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v526 int64
	_ = v526
	var v531 int64
	_ = v531
	var v539 int32
	_ = v539
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int64
	_ = v548
	var v551 int32
	_ = v551
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v563 int64
	_ = v563
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v582 int64
	_ = v582
	var v584 int32
	_ = v584
	var v585 int64
	_ = v585
	var v588 int32
	_ = v588
	var __phi588 int32
	_ = __phi588
	var v589 int32
	_ = v589
	var __phi589 int32
	_ = __phi589
	var v594 int32
	_ = v594
	var __phi594 int32
	_ = __phi594
	var v600 int64
	_ = v600
	var __phi600 int64
	_ = __phi600
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v613 int64
	_ = v613
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v699 int32
	_ = v699
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v793 int32
	_ = v793
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v825 int64
	_ = v825
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v847 int32
	_ = v847
	var v851 int32
	_ = v851
	var v864 int32
	_ = v864
	var v865 int64
	_ = v865
	var v869 int32
	_ = v869
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v902 int32
	_ = v902
	var v905 int32
	_ = v905
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	v17 = m.G0
	v19 = v17 - int32(752)
	m.G0 = v19
	v22 = int32(27585072)
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585072, 0, 8)))
	v26 = base.B2i32(v24 == int64(0))
	if v24 == int64(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v27 = int32(27585056)
	goto L3
L2:
	;
	v27 = v22
	goto L3
L3:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27584896, 0, 8)))
	if v24 == int64(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v32 = int32(224)
	goto L6
L5:
	;
	v32 = int32(240)
	goto L6
L6:
	;
	v34 = v32 + int32(27584832)
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
	if base.Ui64(v29) <= base.Ui64(v35) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = v29
	if v24 == int64(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v43 = F__ZNK11purge_sys_t8iterator12free_historyEv(m, v27)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v40 = int32(27585064)
	goto L12
L11:
	;
	v40 = int32(27585080)
	goto L12
L12:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 8))) = int64(0)
	goto L9
L13:
	;
	m.G0 = v19 + int32(752)
	return
L14:
	;
	return
L15:
	;
	if v43 != 0 {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L18
L17:
	;
	goto L223
L18:
	;
	goto L21
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	v864 = int32(m.ExcTag)
	v865 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	F__ZN5mtr_tD2Ev(m, v851)
	mBase = m.M
	v869 = m.ExcPending
	if v869 != 0 {
		goto L14
	} else {
		goto L222
	}
L21:
	;
	v63 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27585152), int32(0), 4)))))
	if v63 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8733096), int32(8705132), int32(720))
	mBase = m.M
	v847 = m.ExcPending
	if v847 != 0 {
		v851 = v676
		goto L20
	} else {
		goto L221
	}
L23:
	;
	v133 = int32(18654400)
	goto L40
L24:
	;
	if v63 == int32(0) {
		goto L13
	} else {
		goto L39
	}
L25:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619040, 0, 4)))
	if base.Ui32(v65) < base.Ui32(int32(2)) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619044, 0, 1))))
	if v69 == int32(0) {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	v72 = int64(4294967295)
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27619048, 0, 8)))
	v76 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4))))
	v77 = int64(base.Ui64(v74) >> (uint(v76) % 64))
	if base.Ui64(v72) <= base.Ui64(v77) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v80 = v72
	goto L30
L29:
	;
	v80 = v77
	goto L30
L30:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585156, 0, 4)))
	v84 = v83
	goto L31
L31:
	;
	goto L33
L32:
	;
	goto L13
L33:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	v103 = F__ZN11purge_sys_t17undo_truncate_tryEjj(m, v101+v84, base.I32_wrap_i64(v80))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v103 != 0 {
		v117 = v103
		goto L23
	} else {
		goto L37
	}
L35:
	;
	v851 = v83
	goto L20
L36:
	;
	goto L34
L37:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619040, 0, 4)))
	v109 = base.I32_rem_u_s(v84+int32(1), v108)
	if v109 != v83 {
		v84 = v109
		goto L31
	} else {
		goto L38
	}
L38:
	;
	goto L32
L39:
	;
	v117 = v63
	goto L23
L40:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	if v117 == v146 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 52, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v318
	goto L98
L42:
	;
	goto L45
L43:
	;
	goto L44
L44:
	;
	v314 = v133 + int32(128)
	if v314 != int32(18670784) {
		v133 = v314
		goto L40
	} else {
		goto L97
	}
L45:
	;
	v149 = v133 + int32(4)
	goto L51
L46:
	;
	if v170 != 0 {
		goto L55
	} else {
		goto L56
	}
L48:
	;
	goto L46
L49:
	;
	v170 = v168
	goto L48
L50:
	;
	v168 = int32(10)
	goto L49
L51:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	switch v156&int32(2147483647) - int32(2147483646) {
	case 0:
		v168 = int32(6)
		goto L49
	case 1:
		goto L50
	default:
		goto L53
	}
L52:
	;
	v170 = int32(0)
	goto L48
L53:
	;
	v164 = base.AtomicRmwCmpxchg32(m, v149, int32(0), v156, v156+int32(1))
	if v164 != v156 {
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v149)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		v851 = v133
		goto L20
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v177 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v133, int32(56), 4)))))
	if base.Ui32(int32(1)) < base.Ui32(v177) {
		goto L17
	} else {
		goto L59
	}
L58:
	;
	goto L57
L59:
	;
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 48, 8)))
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27584872, 0, 8)))
	if base.Ui64(v182) <= base.Ui64(v180) {
		goto L17
	} else {
		goto L60
	}
L60:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 84, 4)))
	if v184 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 60, 4)))
	if base.Ui32(v236+int32(1)) < base.Ui32(v251) {
		goto L75
	} else {
		goto L76
	}
L62:
	;
	v236 = int32(0)
	goto L61
L63:
	;
	goto L64
L64:
	;
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(27584832))), 0, 8)))
	if v190 != int64(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v194 = v184
	v195 = int32(0)
	goto L68
L66:
	;
	goto L67
L67:
	;
	v216 = v184
	v217 = int32(0)
	goto L72
L68:
	;
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 8, 8)))
	if base.Ui64(v190) < base.Ui64(v210) {
		goto L17
	} else {
		goto L70
	}
L69:
	;
	v236 = v213
	goto L61
L70:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 176, 4)))
	v213 = v212 + v195
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 208, 4)))
	if v214 != 0 {
		v194 = v214
		v195 = v213
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 176, 4)))
	v233 = v232 + v217
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 208, 4)))
	if v234 != 0 {
		v216 = v234
		v217 = v233
		goto L72
	} else {
		goto L74
	}
L73:
	;
	v236 = v233
	goto L61
L74:
	;
	goto L73
L75:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 40, 4)))
	if v255 != 0 {
		goto L17
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	goto L81
L78:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
	if v257 != 0 {
		goto L17
	} else {
		goto L79
	}
L79:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744383, 0, 1))))
	if v259&int32(1) != 0 {
		goto L17
	} else {
		goto L80
	}
L80:
	;
	goto L77
L81:
	;
	goto L85
L82:
	;
	goto L44
L84:
	;
	goto L82
L85:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v273 = int32(1)
	v277 = v272 & int32(2147483647)
	if v277 != v273 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if v284 != 0 {
		goto L94
	} else {
		goto L95
	}
L87:
	;
	v280 = v272 - v273
	goto L89
L88:
	;
	v280 = int32(0)
	goto L89
L89:
	;
	if v277 != int32(2147483647) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v284 = v280
	goto L92
L91:
	;
	v284 = int32(0)
	goto L92
L92:
	;
	v286 = base.AtomicRmwCmpxchg32(m, v149, int32(0), v272, v284)
	if v286 != v272 {
		goto L85
	} else {
		goto L93
	}
L93:
	;
	goto L86
L94:
	;
	goto L84
L95:
	;
	v288 = int32(0)
	if base.B2i32(v271 == v288)&base.B2i32(v288 <= v272) != 0 {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	F___wasilibc_futex_wake_wasix(m, v149, v277)
	mBase = m.M
	goto L94
L97:
	;
	goto L41
L98:
	;
	F__Z21sql_print_informationPKcz(m, int32(8510120), v19+int32(16))
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4)))
	if v655 != 0 {
		goto L165
	} else {
		goto L166
	}
L100:
	;
	v851 = v314
	goto L20
L101:
	;
	v325 = int32(0)
	v326 = m.G0
	v328 = v326 - int32(32)
	m.G0 = v328
	v331 = F___pthread_mutex_lock(m, int32(27585124))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 20, 4))) = v325
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 12, 8))) = int64(0)
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585116, 0, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585112, 0, 4)))
	if v337 == v339 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v477 = v339
	v485 = v325
	v492 = int32(0)
	goto L104
L103:
	;
	goto L105
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585116, 0, 4))) = v477
	v505 = v492
	goto L132
L105:
	;
	v342 = v337 - v339
	v344 = v342 >> (uint(int32(3)) % 32)
	if base.Ui32(int32(536870912)) <= base.Ui32(v344) {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 12, 4))) = v349
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 20, 4))) = v342 + v349
	v374 = v342 - int32(8)
	if base.Ui32(v374) < base.Ui32(int32(40)) {
		goto L122
	} else {
		goto L123
	}
L107:
	;
	v351 = int32(m.ExcTag)
	v352 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v328
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 12, 4)))
	if v355 != 0 {
		goto L113
	} else {
		goto L114
	}
L108:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L107
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	v349 = F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m, v344)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L107
	} else {
		goto L112
	}
L111:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L112:
	;
	goto L106
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 16, 4))) = v355
	if v355 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L114:
	;
	goto L115
L115:
	;
	{
		m.ExcTag = uint32(v351)
		m.ExcVals[0] = uint64(v352)
		m.ExcPending = 1
	}
	goto L100
L116:
	;
	goto L115
L117:
	;
	F_dlfree(m, v355)
	mBase = m.M
	goto L116
L118:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v360 == int32(0) {
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v364 = F_malloc_usable_size(m, v355)
	mBase = m.M
	v367 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v364))
	goto L117
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 16, 4))) = v465
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585112, 0, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 12, 4)))
	v477 = v474
	v485 = v465
	v492 = v475
	goto L104
L121:
	;
	v435 = v419
	v442 = v426
	goto L129
L122:
	;
	v419 = v339
	v426 = v349
	goto L121
L123:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v339-v349) {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v380 = int32(3)
	v383 = int32(base.Ui32(v374)>>(uint(v380)%32)) + int32(1)
	v385 = v383 & int32(1073741822)
	v387 = v385 << (uint(v380) % 32)
	v388 = v349 + v387
	v390 = v385
	v391 = v339
	v397 = v349
	goto L125
L125:
	;
	v406 = int32(0)
	base.Simd_p_fx0(m, v391, v397)
	v410 = int32(16)
	v415 = v390 - int32(2)
	if v415 != 0 {
		v390 = v415
		v391 = v391 + v410
		v397 = v397 + v410
		goto L125
	} else {
		goto L127
	}
L126:
	;
	if v385 == v383 {
		v465 = v388
		goto L120
	} else {
		goto L128
	}
L127:
	;
	goto L126
L128:
	;
	v419 = v339 + v387
	v426 = v388
	goto L121
L129:
	;
	v449 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 8))) = v449
	v451 = int32(8)
	v452 = v442 + v451
	v454 = v435 + v451
	if v454 != v337 {
		v435 = v454
		v442 = v452
		goto L129
	} else {
		goto L131
	}
L130:
	;
	v465 = v452
	goto L120
L131:
	;
	goto L130
L132:
	;
	goto L136
L133:
	;
	goto L99
L134:
	;
	goto L133
L135:
	;
	v505 = v505 + int32(8)
	goto L132
L136:
	;
	if v485 == v505 {
		goto L139
	} else {
		goto L140
	}
L137:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585116, 0, 4)))
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585112, 0, 4)))
	v572 = (v567 - v569) >> (uint(int32(3)) % 32)
	if v572 < int32(2) {
		goto L135
	} else {
		goto L158
	}
L138:
	;
	v547 = int32(m.ExcTag)
	v548 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v328
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 12, 4)))
	if v551 != 0 {
		goto L151
	} else {
		goto L152
	}
L139:
	;
	v513 = F___pthread_mutex_unlock(m, int32(27585124))
	mBase = m.M
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 12, 4)))
	if v514 != 0 {
		goto L142
	} else {
		goto L143
	}
L140:
	;
	goto L141
L141:
	;
	v531 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 8)))
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v531)&int32(255)<<(uint(int32(7))%32)+int32(18637568))), 16832, 4)))
	if v539 == v117 {
		goto L135
	} else {
		goto L149
	}
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 16, 4))) = v514
	if v514 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L143:
	;
	goto L144
L144:
	;
	m.G0 = v328 + int32(32)
	goto L134
L145:
	;
	goto L144
L146:
	;
	F_dlfree(m, v514)
	mBase = m.M
	goto L145
L147:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v519 == int32(0) {
		goto L146
	} else {
		goto L148
	}
L148:
	;
	v523 = F_malloc_usable_size(m, v514)
	mBase = m.M
	v526 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v523))
	goto L146
L149:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 24, 8))) = v531
	F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE9push_backB8ne200100ERKy(m, int32(27585112), v328+int32(24))
	mBase = m.M
	v546 = m.ExcPending
	if v546 != 0 {
		goto L138
	} else {
		goto L150
	}
L150:
	;
	goto L137
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 16, 4))) = v551
	if v551 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L152:
	;
	goto L153
L153:
	;
	{
		m.ExcTag = uint32(v547)
		m.ExcVals[0] = uint64(v548)
		m.ExcPending = 1
	}
	goto L100
L154:
	;
	goto L153
L155:
	;
	F_dlfree(m, v551)
	mBase = m.M
	goto L154
L156:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v556 == int32(0) {
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v560 = F_malloc_usable_size(m, v551)
	mBase = m.M
	v563 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v560))
	goto L155
L158:
	;
	v578 = int32(base.Ui32(v572-int32(2)) >> (uint(int32(1)) % 32))
	v581 = v569 + v578<<(uint(int32(3))%32)
	v582 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 8)))
	v584 = v567 - int32(8)
	v585 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 0, 8)))
	if base.Ui64(v582) <= base.Ui64(v585) {
		goto L135
	} else {
		goto L159
	}
L159:
	;
	__phi588 = v581
	__phi589 = v578
	__phi594 = v584
	__phi600 = v582
	v588 = __phi588
	v589 = __phi589
	v594 = __phi594
	v600 = __phi600
	goto L160
L160:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 8))) = v600
	if v589 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 8))) = v585
	goto L135
L162:
	;
	goto L161
L163:
	;
	v606 = int32(1)
	v609 = int32(base.Ui32(v589-v606) >> (uint(v606) % 32))
	v612 = v569 + v609<<(uint(int32(3))%32)
	v613 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 0, 8)))
	if base.Ui64(v585) < base.Ui64(v613) {
		__phi588 = v612
		__phi589 = v609
		__phi594 = v588
		__phi600 = v613
		v588 = __phi588
		v589 = __phi589
		v594 = __phi594
		v600 = __phi600
		goto L160
	} else {
		goto L164
	}
L164:
	;
	goto L162
L165:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
	if v657 != 0 {
		goto L13
	} else {
		goto L168
	}
L166:
	;
	goto L167
L167:
	;
	goto L169
L168:
	;
	goto L167
L169:
	;
	v659 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	goto L170
L170:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 132, 4)))
	if v660 != 0 {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v674 = m.ExcPending
	if v674 != 0 {
		v851 = v314
		goto L20
	} else {
		goto L183
	}
L173:
	;
	v663 = base.AtomicRmwAdd32(m, v117, int32(92), int32(1))
	goto L176
L174:
	;
	goto L175
L175:
	;
	goto L180
L176:
	;
	v665 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	F__Z32fil_space_crypt_close_tablespacePK11fil_space_t(m, v117)
	mBase = m.M
	v667 = m.ExcPending
	if v667 != 0 {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	v670 = base.AtomicRmwSub32(m, v117, int32(92), int32(1))
	goto L172
L178:
	;
	v851 = v314
	goto L20
L179:
	;
	goto L177
L180:
	;
	v672 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	goto L181
L181:
	;
	goto L172
L183:
	;
	goto L184
L184:
	;
	v676 = v19 + int32(32)
	v677 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 688, 4))) = v677
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 160, 4))) = v677
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 12, 4))) = v677
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 20, 4))) = v19 + int32(64)
	v692 = v19 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 176, 4))) = v692
	v695 = v19 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 168, 4))) = v695
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 164, 4))) = v695
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 172, 4))) = v692
	goto L187
L185:
	;
	v699 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 688, 4))) = v699
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 160, 4))) = v699
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 4, 2))) = uint16(v699)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 4))) = v699
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 16, 4))) = v699
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 712, 4))) = v699
	v716 = v19 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 176, 4))) = v716
	v719 = v19 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 168, 4))) = v719
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 164, 4))) = v719
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 172, 4))) = v716
	v723 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 6, 1))))
	v725 = v723 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 6, 1))) = uint8(v725)
	goto L188
L187:
	;
	goto L185
L188:
	;
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, v676, v117)
	mBase = m.M
	v728 = m.ExcPending
	if v728 != 0 {
		v851 = v676
		goto L20
	} else {
		goto L189
	}
L189:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 32, 4)))
	if v729 != 0 {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v117
	goto L192
L191:
	;
	goto L192
L192:
	;
	v731 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 38, 1))))
	if v731&int32(1) == int32(0) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v742 = int32(1)
	v744 = F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm(m, v676, base.I64_extend_i32_u(v729)<<(uint(int64(32))%64)|int64(640), int32(0), v742, v742)
	mBase = m.M
	v745 = m.ExcPending
	if v745 != 0 {
		v851 = v676
		goto L20
	} else {
		goto L196
	}
L194:
	;
	goto L195
L195:
	;
	v760 = F__Z15fsp_header_initP11fil_space_tjP5mtr_t(m, v117, int32(640), v676)
	mBase = m.M
	v761 = m.ExcPending
	if v761 != 0 {
		v851 = v676
		goto L20
	} else {
		goto L197
	}
L196:
	;
	v746 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 1))) = uint8(v746)
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 516, 4))) = v744 - v748 - int32(7)
	v753 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 38, 1))))
	v755 = v753 | int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 38, 1))) = uint8(v755)
	goto L195
L197:
	;
	if v760 == int32(0) {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v765 = int32(18654400)
	goto L201
L199:
	;
	goto L200
L200:
	;
	goto L22
L201:
	;
	if v765 == int32(18670784) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	F__ZN5mtr_t13commit_shrinkER11fil_space_tj(m, v676, v117, int32(640))
	mBase = m.M
	v785 = m.ExcPending
	if v785 != 0 {
		v851 = v676
		goto L20
	} else {
		goto L206
	}
L204:
	;
	goto L205
L205:
	;
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 0, 4)))
	if v117 == v821 {
		goto L212
	} else {
		goto L213
	}
L206:
	;
	v786 = int32(27742568)
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742568, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742568, 0, 4))) = v788 + int32(1)
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585092, 0, 4)))
	if v793 == int32(0) {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v318
	F__Z21sql_print_informationPKcz(m, int32(8511887), v19)
	mBase = m.M
	v808 = m.ExcPending
	if v808 != 0 {
		v851 = v676
		goto L20
	} else {
		goto L210
	}
L208:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 96, 4)))
	if v796 != int32(-1) {
		goto L207
	} else {
		goto L209
	}
L209:
	;
	v800 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27585088, 0, 1))) = uint8(v800)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585092, 0, 4))) = v800
	goto L207
L210:
	;
	v810 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27585152), int32(0), 4))), uint32(v810))
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 32, 4)))
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585156, 0, 4))) = v814 - v816
	F__ZN5mtr_tD2Ev(m, v676)
	mBase = m.M
	v820 = m.ExcPending
	if v820 != 0 {
		v851 = v676
		goto L20
	} else {
		goto L211
	}
L211:
	;
	goto L21
L212:
	;
	v825 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18637568), int32(0), 8)))))
	v828 = F__Z22trx_rseg_header_createP11fil_space_tmyP5mtr_tP7dberr_t(m, v117, v825, v676, v19+int32(28))
	mBase = m.M
	v829 = m.ExcPending
	if v829 != 0 {
		v851 = v676
		goto L20
	} else {
		goto L215
	}
L213:
	;
	goto L214
L214:
	;
	v765 = v765 + int32(128)
	goto L201
L215:
	;
	if v828 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8580789), int32(8705132), int32(737))
	mBase = m.M
	v836 = m.ExcPending
	if v836 != 0 {
		v851 = v676
		goto L20
	} else {
		goto L219
	}
L217:
	;
	goto L218
L218:
	;
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 0, 4)))
	F__ZN10trx_rseg_t6reinitEj(m, v765, v837)
	mBase = m.M
	v839 = m.ExcPending
	if v839 != 0 {
		v851 = v676
		goto L20
	} else {
		goto L220
	}
L219:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L220:
	;
	goto L214
L221:
	;
	goto L19
L222:
	;
	{
		m.ExcTag = uint32(v864)
		m.ExcVals[0] = uint64(v865)
		m.ExcPending = 1
	}
	goto L14
L223:
	;
	goto L227
L224:
	;
	goto L13
L226:
	;
	goto L224
L227:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v898 = int32(1)
	v902 = v897 & int32(2147483647)
	if v902 != v898 {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	if v909 != 0 {
		goto L236
	} else {
		goto L237
	}
L229:
	;
	v905 = v897 - v898
	goto L231
L230:
	;
	v905 = int32(0)
	goto L231
L231:
	;
	if v902 != int32(2147483647) {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v909 = v905
	goto L234
L233:
	;
	v909 = int32(0)
	goto L234
L234:
	;
	v911 = base.AtomicRmwCmpxchg32(m, v149, int32(0), v897, v909)
	if v911 != v897 {
		goto L227
	} else {
		goto L235
	}
L235:
	;
	goto L228
L236:
	;
	goto L226
L237:
	;
	v913 = int32(0)
	if base.B2i32(v896 == v913)&base.B2i32(v913 <= v897) != 0 {
		goto L236
	} else {
		goto L238
	}
L238:
	;
	F___wasilibc_futex_wake_wasix(m, v149, v902)
	mBase = m.M
	goto L236
}
