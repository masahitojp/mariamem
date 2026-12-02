package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ProcessBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v274 int32
	_ = v274
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v356 int32
	_ = v356
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v542 int32
	_ = v542
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v584 int32
	_ = v584
	var v589 int32
	_ = v589
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v611 int32
	_ = v611
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v654 int32
	_ = v654
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v769 int32
	_ = v769
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v795 int32
	_ = v795
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v820 int32
	_ = v820
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v828 int32
	_ = v828
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v859 int32
	_ = v859
	var v862 int32
	_ = v862
	var v868 int32
	_ = v868
	var v878 int32
	_ = v878
	var v882 int32
	_ = v882
	var v888 int32
	_ = v888
	var v892 int32
	_ = v892
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v910 int32
	_ = v910
	var v915 int32
	_ = v915
	var v921 int32
	_ = v921
	var v924 int32
	_ = v924
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v931 int32
	_ = v931
	var v937 int32
	_ = v937
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v956 int32
	_ = v956
	var v968 int32
	_ = v968
	var v970 int32
	_ = v970
	var v980 int32
	_ = v980
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1005 int32
	_ = v1005
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1042 int32
	_ = v1042
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1051 int32
	_ = v1051
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1068 int32
	_ = v1068
	var v1071 int32
	_ = v1071
	var v1073 int32
	_ = v1073
	var v1086 int32
	_ = v1086
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1099 int32
	_ = v1099
	var v1107 int32
	_ = v1107
	var v1109 int32
	_ = v1109
	var v1111 int32
	_ = v1111
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1119 int32
	_ = v1119
	var v1124 int32
	_ = v1124
	var v1128 int32
	_ = v1128
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1141 int32
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1147 int32
	_ = v1147
	var v1151 int32
	_ = v1151
	var v1164 int32
	_ = v1164
	var v1185 int32
	_ = v1185
	var v1202 int32
	_ = v1202
	var v1208 int32
	_ = v1208
	var v1210 int32
	_ = v1210
	var v1215 int32
	_ = v1215
	var v1218 int32
	_ = v1218
	var v1219 int32
	_ = v1219
	var v1222 int32
	_ = v1222
	var v1224 int32
	_ = v1224
	var v1233 int32
	_ = v1233
	var v1238 int32
	_ = v1238
	var v1243 int32
	_ = v1243
	var v1248 int32
	_ = v1248
	var v1274 int32
	_ = v1274
	var v1283 int32
	_ = v1283
	var v1304 int32
	_ = v1304
	var v1321 int32
	_ = v1321
	var v1327 int32
	_ = v1327
	var v1329 int32
	_ = v1329
	var v1334 int32
	_ = v1334
	var v1337 int32
	_ = v1337
	var v1338 int32
	_ = v1338
	var v1341 int32
	_ = v1341
	var v1343 int32
	_ = v1343
	var v1352 int32
	_ = v1352
	var v1357 int32
	_ = v1357
	var v1362 int32
	_ = v1362
	var v1367 int32
	_ = v1367
	var v1391 int32
	_ = v1391
	var v1393 int32
	_ = v1393
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1402 int32
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1411 int32
	_ = v1411
	var v1416 int32
	_ = v1416
	var v1418 int32
	_ = v1418
	var v1422 int32
	_ = v1422
	var v1424 int32
	_ = v1424
	var v1428 int32
	_ = v1428
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1443 int32
	_ = v1443
	var v1446 int32
	_ = v1446
	var v1451 int32
	_ = v1451
	var v1453 int32
	_ = v1453
	var v1457 int32
	_ = v1457
	var v1459 int32
	_ = v1459
	var v1462 int32
	_ = v1462
	var v1468 int32
	_ = v1468
	var v1471 int32
	_ = v1471
	var v1473 int32
	_ = v1473
	var v1477 int32
	_ = v1477
	var v1480 int32
	_ = v1480
	var v1482 int32
	_ = v1482
	var v1483 int32
	_ = v1483
	var v1485 int32
	_ = v1485
	var v1486 int32
	_ = v1486
	var v1487 int32
	_ = v1487
	var v1488 int32
	_ = v1488
	var v1489 int32
	_ = v1489
	var v1494 int32
	_ = v1494
	var v1499 int32
	_ = v1499
	var v1501 int32
	_ = v1501
	var v1505 int32
	_ = v1505
	var v1507 int32
	_ = v1507
	var v1508 int32
	_ = v1508
	var v1509 int32
	_ = v1509
	var v1510 int32
	_ = v1510
	var v1511 int32
	_ = v1511
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1516, v1516__h uint64
	_, _ = v1516, v1516__h
	var v1517 int32
	_ = v1517
	var v1520, v1520__h uint64
	_, _ = v1520, v1520__h
	var v1523 int32
	_ = v1523
	var v1531 int32
	_ = v1531
	var v1535 int32
	_ = v1535
	var v1555 int32
	_ = v1555
	var v1556 int32
	_ = v1556
	var v1562 int32
	_ = v1562
	var v1563, v1563__h uint64
	_, _ = v1563, v1563__h
	var v1567 int32
	_ = v1567
	var v1569 int32
	_ = v1569
	var v1584 int32
	_ = v1584
	var v1590 int32
	_ = v1590
	var v1592 int32
	_ = v1592
	var v1596 int32
	_ = v1596
	var v1598 int32
	_ = v1598
	var v1600 int32
	_ = v1600
	var v1609 int32
	_ = v1609
	var v1611 int32
	_ = v1611
	var v1616 int32
	_ = v1616
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1620 int32
	_ = v1620
	var v1622 int32
	_ = v1622
	var v1624 int32
	_ = v1624
	var v1625 int32
	_ = v1625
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
	var v1655 int32
	_ = v1655
	var v1656 int32
	_ = v1656
	var v1666 int32
	_ = v1666
	var v1667 int32
	_ = v1667
	var v1669 int32
	_ = v1669
	var v1671 int32
	_ = v1671
	var v1672 int32
	_ = v1672
	var v1675 int32
	_ = v1675
	var v1683 int32
	_ = v1683
	var v1685 int32
	_ = v1685
	var v1687 int32
	_ = v1687
	var v1690 int32
	_ = v1690
	var v1693 int32
	_ = v1693
	var v1703 int32
	_ = v1703
	var v1712 int32
	_ = v1712
	var v1713 int32
	_ = v1713
	var v1714 int32
	_ = v1714
	var v1715 int32
	_ = v1715
	var v1720 int32
	_ = v1720
	var v1724 int32
	_ = v1724
	var v1725 int32
	_ = v1725
	var v1726 int32
	_ = v1726
	var v1729 int32
	_ = v1729
	var v1732 int32
	_ = v1732
	var v1733 int32
	_ = v1733
	var v1734 int32
	_ = v1734
	var v1735 int32
	_ = v1735
	var v1736 int32
	_ = v1736
	var v1745 int32
	_ = v1745
	var v1747 int32
	_ = v1747
	var v1748 int32
	_ = v1748
	var v1751 int32
	_ = v1751
	var v1754 int32
	_ = v1754
	var v1770 int32
	_ = v1770
	var v1779 int32
	_ = v1779
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1788 int32
	_ = v1788
	var v1794 int32
	_ = v1794
	var v1796 int32
	_ = v1796
	var v1800 int32
	_ = v1800
	var v1804 int32
	_ = v1804
	var v1807 int32
	_ = v1807
	var v1811 int32
	_ = v1811
	var v1834 int32
	_ = v1834
	var v1839 int32
	_ = v1839
	var v1841 int32
	_ = v1841
	var v1843 int32
	_ = v1843
	var v1845 int32
	_ = v1845
	var v1856 int32
	_ = v1856
	var v1861 int32
	_ = v1861
	var v1862 int32
	_ = v1862
	var v1864 int32
	_ = v1864
	var v1867 int32
	_ = v1867
	var v1872 int32
	_ = v1872
	var v1873 int32
	_ = v1873
	var v1881 int32
	_ = v1881
	var v1888 int32
	_ = v1888
	var v1889 int32
	_ = v1889
	var v1892 int32
	_ = v1892
	var v1893 int32
	_ = v1893
	var v1894 int32
	_ = v1894
	var v1900 int32
	_ = v1900
	var v1903 int32
	_ = v1903
	var v1906 int32
	_ = v1906
	var v1912 int32
	_ = v1912
	var v1914 int32
	_ = v1914
	var v1916 int32
	_ = v1916
	var v1928 int32
	_ = v1928
	var v1931 int32
	_ = v1931
	var v1934 int32
	_ = v1934
	var v1935 int32
	_ = v1935
	var v1938 int32
	_ = v1938
	var v1939 int32
	_ = v1939
	var v1945 int32
	_ = v1945
	var v1951 int32
	_ = v1951
	var v1952 int32
	_ = v1952
	var v1960 int32
	_ = v1960
	var v1970 int32
	_ = v1970
	var v1976 int32
	_ = v1976
	var v1980 int32
	_ = v1980
	var v1982 int32
	_ = v1982
	var v1993 int32
	_ = v1993
	var v1997 int32
	_ = v1997
	var v1998 int32
	_ = v1998
	var v2005 int32
	_ = v2005
	var v2010 int32
	_ = v2010
	var v2011 int32
	_ = v2011
	var v2014 int32
	_ = v2014
	var v2017 int32
	_ = v2017
	var v2019 int32
	_ = v2019
	var v2026 int32
	_ = v2026
	var v2027 int32
	_ = v2027
	var v2034 int32
	_ = v2034
	var v2044 int32
	_ = v2044
	var v2077 int32
	_ = v2077
	var v2080 int32
	_ = v2080
	var v2083 int32
	_ = v2083
	var v2084 int32
	_ = v2084
	var v2086 int32
	_ = v2086
	var v2087 int32
	_ = v2087
	var v2088 int32
	_ = v2088
	var v2089 int32
	_ = v2089
	var v2090 int32
	_ = v2090
	var v2093 int32
	_ = v2093
	var v2094 int32
	_ = v2094
	var v2099 int32
	_ = v2099
	var v2101 int32
	_ = v2101
	var v2105 int32
	_ = v2105
	var v2130 int32
	_ = v2130
	var v2133 int32
	_ = v2133
	var v2134 int32
	_ = v2134
	var v2135 int32
	_ = v2135
	var v2136 int32
	_ = v2136
	var v2139 int32
	_ = v2139
	var v2143 int32
	_ = v2143
	var v2150 int32
	_ = v2150
	var v2155 int32
	_ = v2155
	var v2163 int32
	_ = v2163
	var v2165 int32
	_ = v2165
	var v2166 int32
	_ = v2166
	var v2175 int32
	_ = v2175
	var v2179 int32
	_ = v2179
	var v2181 int32
	_ = v2181
	var v2184 int32
	_ = v2184
	var v2189 int32
	_ = v2189
	var v2194 int32
	_ = v2194
	var v2197 int32
	_ = v2197
	var v2198 int32
	_ = v2198
	var v2200 int32
	_ = v2200
	var v2204 int32
	_ = v2204
	var v2208 int32
	_ = v2208
	var v2211 int32
	_ = v2211
	var v2215 int32
	_ = v2215
	var v2220 int32
	_ = v2220
	var v2222 int32
	_ = v2222
	var v2223 int32
	_ = v2223
	var v2224 int32
	_ = v2224
	var v2229 int32
	_ = v2229
	var v2233 int32
	_ = v2233
	var v2235 int32
	_ = v2235
	var v2238 int32
	_ = v2238
	var v2243 int32
	_ = v2243
	var v2248 int32
	_ = v2248
	var v2251 int32
	_ = v2251
	var v2254 int32
	_ = v2254
	var v2258 int32
	_ = v2258
	var v2260 int32
	_ = v2260
	var v2263 int32
	_ = v2263
	var v2267 int32
	_ = v2267
	var v2272 int32
	_ = v2272
	var v2274 int32
	_ = v2274
	var v2277 int32
	_ = v2277
	var v2281 int32
	_ = v2281
	var v2283 int32
	_ = v2283
	var v2287 int32
	_ = v2287
	var v2289 int32
	_ = v2289
	var v2293 int32
	_ = v2293
	var v2295 int32
	_ = v2295
	var v2299 int32
	_ = v2299
	var v2301 int32
	_ = v2301
	var v2305 int32
	_ = v2305
	var v2309 int32
	_ = v2309
	var v2313 int32
	_ = v2313
	var v2314 int32
	_ = v2314
	var v2316 int32
	_ = v2316
	var v2320 int32
	_ = v2320
	var v2323 int32
	_ = v2323
	var v2326 int32
	_ = v2326
	var v2328 int32
	_ = v2328
	var v2332 int32
	_ = v2332
	var v2339 int32
	_ = v2339
	var v2343 int32
	_ = v2343
	var v2347 int32
	_ = v2347
	var v2351 int32
	_ = v2351
	var v2355 int32
	_ = v2355
	var v2358 int32
	_ = v2358
	var v2362 int32
	_ = v2362
	var v2366 int32
	_ = v2366
	var v2375 int32
	_ = v2375
	var v2379 int32
	_ = v2379
	var v2383 int32
	_ = v2383
	var v2387 int32
	_ = v2387
	var v2391 int32
	_ = v2391
	var v2395 int32
	_ = v2395
	var v2399 int32
	_ = v2399
	var v2403 int32
	_ = v2403
	var v2407 int32
	_ = v2407
	var v2410 int32
	_ = v2410
	var v2414 int32
	_ = v2414
	var v2418 int32
	_ = v2418
	var v2427 int32
	_ = v2427
	var v2431 int32
	_ = v2431
	var v2435 int32
	_ = v2435
	var v2439 int32
	_ = v2439
	var v2443 int32
	_ = v2443
	var v2447 int32
	_ = v2447
	var v2452 int32
	_ = v2452
	var v2456 int32
	_ = v2456
	var v2459 int32
	_ = v2459
	var v2467 int32
	_ = v2467
	var v2471 int32
	_ = v2471
	var v2480 int32
	_ = v2480
	var v2484 int32
	_ = v2484
	var v2488 int32
	_ = v2488
	var v2492 int32
	_ = v2492
	var v2500 int32
	_ = v2500
	var v2511 int32
	_ = v2511
	var v2515 int32
	_ = v2515
	var v2517 int32
	_ = v2517
	var v2518 int32
	_ = v2518
	var v2530 int32
	_ = v2530
	var v2531 int32
	_ = v2531
	var v2532 int32
	_ = v2532
	var v2537 int32
	_ = v2537
	var v2559 int32
	_ = v2559
	var v2560 int32
	_ = v2560
	var v2561 int32
	_ = v2561
	var v2562 int32
	_ = v2562
	var v2564 int32
	_ = v2564
	var v2565 int32
	_ = v2565
	var v2566 int32
	_ = v2566
	var v2567 int32
	_ = v2567
	var v2568 int32
	_ = v2568
	var v2569 int32
	_ = v2569
	var v2570 int32
	_ = v2570
	var v2572 int32
	_ = v2572
	var v2574 int32
	_ = v2574
	var v2580 int32
	_ = v2580
	var v2584 int32
	_ = v2584
	var v2588 int32
	_ = v2588
	var v2606 int32
	_ = v2606
	var v2609 int32
	_ = v2609
	var v2610 int32
	_ = v2610
	var v2611 int32
	_ = v2611
	var v2612 int32
	_ = v2612
	var v2615 int32
	_ = v2615
	var v2619 int32
	_ = v2619
	var v2626 int32
	_ = v2626
	var v2631 int32
	_ = v2631
	var v2639 int32
	_ = v2639
	var v2641 int32
	_ = v2641
	var v2642 int32
	_ = v2642
	var v2651 int32
	_ = v2651
	var v2655 int32
	_ = v2655
	var v2657 int32
	_ = v2657
	var v2660 int32
	_ = v2660
	var v2665 int32
	_ = v2665
	var v2670 int32
	_ = v2670
	var v2673 int32
	_ = v2673
	var v2674 int32
	_ = v2674
	var v2676 int32
	_ = v2676
	var v2680 int32
	_ = v2680
	var v2684 int32
	_ = v2684
	var v2687 int32
	_ = v2687
	var v2691 int32
	_ = v2691
	var v2696 int32
	_ = v2696
	var v2698 int32
	_ = v2698
	var v2699 int32
	_ = v2699
	var v2700 int32
	_ = v2700
	var v2705 int32
	_ = v2705
	var v2709 int32
	_ = v2709
	var v2711 int32
	_ = v2711
	var v2714 int32
	_ = v2714
	var v2719 int32
	_ = v2719
	var v2724 int32
	_ = v2724
	var v2727 int32
	_ = v2727
	var v2730 int32
	_ = v2730
	var v2734 int32
	_ = v2734
	var v2736 int32
	_ = v2736
	var v2739 int32
	_ = v2739
	var v2743 int32
	_ = v2743
	var v2748 int32
	_ = v2748
	var v2750 int32
	_ = v2750
	var v2753 int32
	_ = v2753
	var v2757 int32
	_ = v2757
	var v2759 int32
	_ = v2759
	var v2763 int32
	_ = v2763
	var v2765 int32
	_ = v2765
	var v2769 int32
	_ = v2769
	var v2771 int32
	_ = v2771
	var v2775 int32
	_ = v2775
	var v2777 int32
	_ = v2777
	var v2781 int32
	_ = v2781
	var v2785 int32
	_ = v2785
	var v2789 int32
	_ = v2789
	var v2790 int32
	_ = v2790
	var v2792 int32
	_ = v2792
	var v2796 int32
	_ = v2796
	var v2799 int32
	_ = v2799
	var v2802 int32
	_ = v2802
	var v2804 int32
	_ = v2804
	var v2808 int32
	_ = v2808
	var v2815 int32
	_ = v2815
	var v2819 int32
	_ = v2819
	var v2823 int32
	_ = v2823
	var v2827 int32
	_ = v2827
	var v2831 int32
	_ = v2831
	var v2834 int32
	_ = v2834
	var v2838 int32
	_ = v2838
	var v2842 int32
	_ = v2842
	var v2851 int32
	_ = v2851
	var v2855 int32
	_ = v2855
	var v2859 int32
	_ = v2859
	var v2863 int32
	_ = v2863
	var v2867 int32
	_ = v2867
	var v2871 int32
	_ = v2871
	var v2875 int32
	_ = v2875
	var v2879 int32
	_ = v2879
	var v2883 int32
	_ = v2883
	var v2886 int32
	_ = v2886
	var v2890 int32
	_ = v2890
	var v2894 int32
	_ = v2894
	var v2903 int32
	_ = v2903
	var v2907 int32
	_ = v2907
	var v2911 int32
	_ = v2911
	var v2915 int32
	_ = v2915
	var v2919 int32
	_ = v2919
	var v2923 int32
	_ = v2923
	var v2928 int32
	_ = v2928
	var v2932 int32
	_ = v2932
	var v2935 int32
	_ = v2935
	var v2943 int32
	_ = v2943
	var v2947 int32
	_ = v2947
	var v2956 int32
	_ = v2956
	var v2960 int32
	_ = v2960
	var v2964 int32
	_ = v2964
	var v2968 int32
	_ = v2968
	var v2976 int32
	_ = v2976
	var v2987 int32
	_ = v2987
	var v2991 int32
	_ = v2991
	var v2993 int32
	_ = v2993
	var v2994 int32
	_ = v2994
	var v3006 int32
	_ = v3006
	var v3007 int32
	_ = v3007
	var v3008 int32
	_ = v3008
	var v3013 int32
	_ = v3013
	var v3044 int32
	_ = v3044
	var v3059 int32
	_ = v3059
	var v3069 int32
	_ = v3069
	v11 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(1616)
	m.G0 = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4))) = v11
	if l0 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v33 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v33
	if l0|l5 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v32 = v28
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l5 == int32(0) {
		v32 = v11
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 144, 4)))
	v32 = v31
	goto L1
L6:
	;
	m.G0 = v24 + int32(1616)
	return v3069
L7:
	;
	v39 = v33
	goto L9
L8:
	;
	v39 = int32(-173)
	goto L9
L9:
	;
	if base.Ui32(int32(2)) <= base.Ui32(l3-int32(1)) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v44 = int32(-462)
	goto L12
L11:
	;
	v44 = v39
	goto L12
L12:
	;
	if v44 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v46 = v44
	goto L15
L14:
	;
	v46 = int32(-173)
	goto L15
L15:
	;
	if l4 == int32(6) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v49 = v46
	goto L18
L17:
	;
	v49 = v44
	goto L18
L18:
	;
	if l0 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v50 = v44
	goto L21
L20:
	;
	v50 = v49
	goto L21
L21:
	;
	if v50 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v52 = v50
	goto L24
L23:
	;
	v52 = int32(-173)
	goto L24
L24:
	;
	if l4 == int32(42) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v55 = v52
	goto L27
L26:
	;
	v55 = v50
	goto L27
L27:
	;
	if v55 != 0 {
		v3069 = v55
		goto L6
	} else {
		goto L28
	}
L28:
	;
	base.MemoryFill(m, v24+int32(16), int32(0), int32(140))
	if l0 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 8))) = v61
	goto L31
L30:
	;
	goto L31
L31:
	;
	v63 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v63
	if l3 == int32(1) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if l6 != 0 {
		goto L84
	} else {
		goto L85
	}
L33:
	;
	v74 = F_PemToDer(m, l1, l2, l4, v24+int32(168), v32, v24+int32(16), v24+int32(12))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	v84 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4))) = v84
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1612, 4))) = v84
	v89 = v24 + int32(1612)
	v102 = int32(-140)
	if l1 == v84 {
		v289 = v102
		goto L41
	} else {
		goto L42
	}
L36:
	;
	return int32(0)
L37:
	;
	if v74 == int32(0) {
		v307 = v63
		goto L32
	} else {
		goto L38
	}
L38:
	;
	F_FreeDer(m, v24+int32(168))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L36
	} else {
		goto L39
	}
L39:
	;
	v307 = v74
	goto L32
L40:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1612, 4)))
	v293 = int32(0)
	if v293 <= v289 {
		goto L78
	} else {
		goto L79
	}
L41:
	;
	goto L40
L42:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v107 = v105 + int32(1)
	if base.Ui32(l2) < base.Ui32(v107) {
		v289 = v102
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v105)), 0, 1))))
	if v110 != int32(48) {
		v289 = v102
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v114 = v105 + int32(2)
	if base.Ui32(l2) < base.Ui32(v114) {
		v289 = v102
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v107)), 0, 1))))
	v118 = base.I32_extend8_s(v117)
	if int32(0) <= v118 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if base.Ui32(l2) < base.Ui32(v262+v264) {
		goto L74
	} else {
		goto L75
	}
L47:
	;
	v262 = v117
	v264 = v114
	goto L46
L48:
	;
	goto L49
L49:
	;
	v122 = v117 & int32(127)
	if v118 != int32(-128) {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	if v245 < int32(0) {
		v289 = v102
		goto L41
	} else {
		goto L72
	}
L51:
	;
	v145 = int32(3)
	v146 = v117 & v145
	if base.Ui32(v145) <= base.Ui32(v122-int32(1)) {
		goto L62
	} else {
		goto L63
	}
L52:
	;
	v141 = v105 + int32(3)
	if base.Ui32(l2) < base.Ui32(v141) {
		v289 = v102
		goto L41
	} else {
		goto L60
	}
L53:
	;
	if v122 == int32(1) {
		goto L52
	} else {
		goto L56
	}
L54:
	;
	v135 = v84
	goto L55
L55:
	;
	v136 = v114 + v122
	if base.Ui32(l2) < base.Ui32(v136) {
		v289 = v102
		goto L41
	} else {
		goto L58
	}
L56:
	;
	if base.Ui32(int32(4)) < base.Ui32(v122) {
		v289 = v102
		goto L41
	} else {
		goto L57
	}
L57:
	;
	v135 = int32(1) << (uint(v122<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L55
L58:
	;
	if v122 != 0 {
		v143 = v135
		v144 = v136
		goto L51
	} else {
		goto L59
	}
L59:
	;
	v245 = int32(0)
	v247 = v114
	v250 = v135
	goto L50
L60:
	;
	v143 = int32(128)
	v144 = v141
	goto L51
L61:
	;
	v245 = v231
	v247 = v144
	v250 = v143
	goto L50
L62:
	;
	v153 = v117 & int32(124)
	v156 = v105 + v153 + int32(2)
	v162 = v153
	goto L65
L63:
	;
	v194 = int32(0)
	v196 = v114
	goto L64
L64:
	;
	v204 = l1 + v196
	v209 = v194
	v215 = v146
	goto L69
L65:
	;
	v172 = v162 - int32(4)
	if v172 != 0 {
		v162 = v172
		goto L65
	} else {
		goto L67
	}
L66:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v156-int32(4))), 0, 4)))
	v182 = int32(8)
	v186 = int32(base.Ui32((v176^base.I32_rotr(v176, int32(16)))&int32(-16711936))>>(uint(v182)%32)) ^ base.I32_rotr(v176, v182)
	if v146 == int32(0) {
		v231 = v186
		goto L61
	} else {
		goto L68
	}
L67:
	;
	goto L66
L68:
	;
	v194 = v186
	v196 = v156
	goto L64
L69:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))))
	v221 = v218 | v209<<(uint(int32(8))%32)
	v222 = int32(1)
	v225 = v215 - v222
	if v225 != 0 {
		v204 = v204 + v222
		v209 = v221
		v215 = v225
		goto L69
	} else {
		goto L71
	}
L70:
	;
	v231 = v221
	goto L61
L71:
	;
	goto L70
L72:
	;
	if base.Ui32(v245) < base.Ui32(v250) {
		v289 = v102
		goto L41
	} else {
		goto L73
	}
L73:
	;
	v262 = v245
	v264 = v247
	goto L46
L74:
	;
	v274 = v84
	goto L76
L75:
	;
	v274 = int32(0)
	goto L76
L76:
	;
	if v274 != 0 {
		v289 = v102
		goto L41
	} else {
		goto L77
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(176))), 0, 4))) = v262
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v264
	v289 = v262
	goto L41
L78:
	;
	v296 = v292
	goto L80
L79:
	;
	v296 = v293
	goto L80
L80:
	;
	v297 = v291 + v296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v297
	v299 = int32(-140)
	if l2 < v297 {
		v307 = v299
		goto L32
	} else {
		goto L81
	}
L81:
	;
	if v297 <= int32(0) {
		v307 = v299
		goto L32
	} else {
		goto L82
	}
L82:
	;
	v305 = F_AllocCopyDer(m, v24+int32(168), l1, v297, l4, v32)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L36
	} else {
		goto L83
	}
L83:
	;
	v307 = v305
	goto L32
L84:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v309
	goto L86
L85:
	;
	goto L86
L86:
	;
	if l4 != int32(1) {
		goto L96
	} else {
		goto L97
	}
L87:
	;
	if v3044 != int32(-1) {
		goto L859
	} else {
		goto L860
	}
L88:
	;
	v2077 = int32(1)
	if base.Ui32(v2077) < base.Ui32(l4) {
		v3069 = v2077
		goto L6
	} else {
		goto L624
	}
L89:
	;
	if v2044 != 0 {
		v3044 = v2044
		goto L87
	} else {
		goto L623
	}
L90:
	;
	if v2014|v2017 != 0 {
		v2044 = v2017
		goto L89
	} else {
		goto L617
	}
L91:
	;
	if v1993 == int32(0) {
		goto L613
	} else {
		goto L614
	}
L92:
	;
	v1982 = v1976 & int32(2147483644)
	if v1982 != 0 {
		goto L610
	} else {
		goto L611
	}
L93:
	;
	v1970 = base.AtomicFence(m)
	if base.Ui32(v364) < base.Ui32(int32(4)) {
		v1993 = v364
		v1997 = v376
		v1998 = v24 + int32(176)
		goto L91
	} else {
		goto L609
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 8, 4))) = v376
	goto L93
L95:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v1939) {
		goto L600
	} else {
		goto L601
	}
L96:
	;
	if v307 != 0 {
		v3044 = v307
		goto L87
	} else {
		goto L133
	}
L97:
	;
	if v307 != 0 {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1608, 4))) = v314
	if l5 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v345 = F_ProcessBufferTryDecode(m, l0, l5, v313, v24+int32(1608), v32)
	mBase = m.M
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1608, 4)))
	if l3 == int32(1) {
		v2014 = v346
		v2017 = v345
		goto L90
	} else {
		goto L109
	}
L100:
	;
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 346, 1))))
	if v316 != 0 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	goto L102
L102:
	;
	if l0 == int32(0) {
		goto L99
	} else {
		goto L107
	}
L103:
	;
	F_FreeDer(m, l5+int32(388))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L36
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 400, 4))) = int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 388, 4))) = v313
	v324 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 346, 1))) = uint8(v324)
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 393, 1))))
	v328 = v326 & int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 393, 1))) = uint8(v328)
	goto L99
L106:
	;
	goto L105
L107:
	;
	F_FreeDer(m, l0+int32(88))
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L36
	} else {
		goto L108
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v313
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 93, 1))))
	v341 = v339 & int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 93, 1))) = uint8(v341)
	goto L99
L109:
	;
	v349 = int32(0)
	if base.B2i32(v346 == v349)|base.B2i32(v345 != v349) == v349 {
		v2014 = v346
		v2017 = v345
		goto L90
	} else {
		goto L110
	}
L110:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	if v356 == int32(0) {
		v2014 = v346
		v2017 = v345
		goto L90
	} else {
		goto L111
	}
L111:
	;
	if v346 != 0 {
		v2014 = v346
		v2017 = v345
		goto L90
	} else {
		goto L112
	}
L112:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	v364 = m.T0[v356].(func(*base.Module, int32, int32, int32, int32) int32)(m, v24+int32(176), int32(80), int32(0), v363)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L36
	} else {
		goto L113
	}
L113:
	;
	if v364 < int32(0) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v368 = base.AtomicFence(m)
	v1976 = int32(80)
	v1980 = v364
	goto L92
L115:
	;
	goto L116
L116:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 8, 4)))
	v376 = F_ToTraditionalEnc(m, v370, v371, v24+int32(176), v364, v24+int32(1612))
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L36
	} else {
		goto L117
	}
L117:
	;
	if v376 < int32(0) {
		goto L93
	} else {
		goto L118
	}
L118:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 8, 4)))
	v381 = v380 - v376
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
	v383 = base.AtomicFence(m)
	v384 = v382 + v376
	if v384&int32(3) == int32(0) {
		v1938 = v384
		v1939 = v381
		goto L95
	} else {
		goto L119
	}
L119:
	;
	if v381 == int32(0) {
		goto L94
	} else {
		goto L120
	}
L120:
	;
	v391 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v391)
	v393 = int32(1)
	v394 = v381 - v393
	v396 = v384 + v393
	if v396&int32(3) == v391 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v1938 = v396
	v1939 = v394
	goto L95
L122:
	;
	goto L123
L123:
	;
	if v394 == int32(0) {
		goto L94
	} else {
		goto L124
	}
L124:
	;
	v403 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))) = uint8(v403)
	v405 = int32(2)
	v406 = v381 - v405
	v408 = v384 + v405
	if v408&int32(3) == v403 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v1938 = v408
	v1939 = v406
	goto L95
L126:
	;
	goto L127
L127:
	;
	if v406 == int32(0) {
		goto L94
	} else {
		goto L128
	}
L128:
	;
	v415 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))) = uint8(v415)
	v417 = int32(3)
	v418 = v381 - v417
	v420 = v384 + v417
	if v420&v417 == v415 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v1938 = v420
	v1939 = v418
	goto L95
L130:
	;
	goto L131
L131:
	;
	if v418 == int32(0) {
		goto L94
	} else {
		goto L132
	}
L132:
	;
	v427 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 3, 1))) = uint8(v427)
	v429 = int32(4)
	v1938 = v384 + v429
	v1939 = v381 - v429
	goto L95
L133:
	;
	if l7 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L134:
	;
	if int32(0) <= v1916 {
		v2044 = v1916
		goto L89
	} else {
		goto L593
	}
L135:
	;
	v1513 = v24 + int32(176)
	v1514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1391)), 0, 4)))
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1391)), 8, 4)))
	v1516, v1516__h = 0x0, 0x0
	if v1513 != 0 {
		goto L448
	} else {
		goto L449
	}
L136:
	;
	v1505 = int32(0)
	v1507 = int32(1)
	v1508 = v1501
	v1509 = v1505
	v1510 = int32(-2)
	v1511 = v1505
	goto L135
L137:
	;
	v1501 = int32(1)
	goto L136
L138:
	;
	F_FreeDer(m, v24+int32(168))
	mBase = m.M
	v1499 = m.ExcPending
	if v1499 != 0 {
		goto L36
	} else {
		goto L446
	}
L139:
	;
	v1391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4))) = v1391
	switch l4 {
	case 0:
		goto L406
	default:
		goto L405
	case 6:
		goto L407
	}
L140:
	;
	if l0 != 0 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	if l2 <= v441 {
		goto L139
	} else {
		goto L146
	}
L142:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v440 = v435
	goto L141
L143:
	;
	goto L144
L144:
	;
	v436 = int32(0)
	if l5 == v436 {
		v440 = v436
		goto L141
	} else {
		goto L145
	}
L145:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 144, 4)))
	v440 = v439
	goto L141
L146:
	;
	v443 = l2 - v441
	v445 = v443 + int32(27)
	v449 = base.B2i32(base.Ui32(v443) < base.Ui32(int32(998)))
	if base.Ui32(v443) < base.Ui32(int32(998)) {
		v456 = v24 + int32(176)
		goto L148
	} else {
		goto L149
	}
L147:
	;
	if l6 != 0 {
		goto L294
	} else {
		goto L295
	}
L148:
	;
	v457 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v457
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4))) = v457
	v461 = l1 + v441
	if l3 != int32(1) {
		goto L156
	} else {
		goto L157
	}
L149:
	;
	v450 = F_wolfSSL_Malloc(m, v445)
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L36
	} else {
		goto L150
	}
L150:
	;
	if v450 != 0 {
		v456 = v450
		goto L148
	} else {
		goto L151
	}
L151:
	;
	v1107 = v24 + int32(176)
	v1109 = int32(-125)
	v1111 = v441
	v1114 = v11
	v1115 = v11
	v1119 = int32(1)
	goto L147
L152:
	;
	F_FreeDer(m, v24+int32(172))
	mBase = m.M
	v1099 = m.ExcPending
	if v1099 != 0 {
		goto L36
	} else {
		goto L293
	}
L153:
	;
	v1086 = v441
	v1088 = v1071
	v1089 = int32(0)
	v1090 = v1073
	goto L152
L154:
	;
	v1071 = v1068
	v1073 = int32(0)
	goto L153
L155:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 8, 4)))
	if base.Ui32(v445) < base.Ui32(v703+int32(3)) {
		goto L207
	} else {
		goto L208
	}
L156:
	;
	v464 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1612, 4))) = v464
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1608, 4))) = v464
	v469 = v24 + int32(1608)
	v482 = int32(-140)
	if v461 == v464 {
		v669 = v482
		goto L160
	} else {
		goto L161
	}
L157:
	;
	goto L158
L158:
	;
	v692 = F_PemToDer(m, v461, v443, l4, v24+int32(172), v440, v24+int32(16), int32(0))
	mBase = m.M
	v693 = m.ExcPending
	if v693 != 0 {
		goto L36
	} else {
		goto L204
	}
L159:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1612, 4)))
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1608, 4)))
	v673 = int32(0)
	if v673 <= v669 {
		goto L197
	} else {
		goto L198
	}
L160:
	;
	goto L159
L161:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
	v487 = v485 + int32(1)
	if base.Ui32(v443) < base.Ui32(v487) {
		v669 = v482
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461+v485)), 0, 1))))
	if v490 != int32(48) {
		v669 = v482
		goto L160
	} else {
		goto L163
	}
L163:
	;
	v494 = v485 + int32(2)
	if base.Ui32(v443) < base.Ui32(v494) {
		v669 = v482
		goto L160
	} else {
		goto L164
	}
L164:
	;
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461+v487)), 0, 1))))
	v498 = base.I32_extend8_s(v497)
	if int32(0) <= v498 {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	if base.Ui32(v443) < base.Ui32(v642+v644) {
		goto L193
	} else {
		goto L194
	}
L166:
	;
	v642 = v497
	v644 = v494
	goto L165
L167:
	;
	goto L168
L168:
	;
	v502 = v497 & int32(127)
	if v498 != int32(-128) {
		goto L172
	} else {
		goto L173
	}
L169:
	;
	if v625 < int32(0) {
		v669 = v482
		goto L160
	} else {
		goto L191
	}
L170:
	;
	v525 = int32(3)
	v526 = v497 & v525
	if base.Ui32(v525) <= base.Ui32(v502-int32(1)) {
		goto L181
	} else {
		goto L182
	}
L171:
	;
	v521 = v485 + int32(3)
	if base.Ui32(v443) < base.Ui32(v521) {
		v669 = v482
		goto L160
	} else {
		goto L179
	}
L172:
	;
	if v502 == int32(1) {
		goto L171
	} else {
		goto L175
	}
L173:
	;
	v515 = v464
	goto L174
L174:
	;
	v516 = v494 + v502
	if base.Ui32(v443) < base.Ui32(v516) {
		v669 = v482
		goto L160
	} else {
		goto L177
	}
L175:
	;
	if base.Ui32(int32(4)) < base.Ui32(v502) {
		v669 = v482
		goto L160
	} else {
		goto L176
	}
L176:
	;
	v515 = int32(1) << (uint(v502<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L174
L177:
	;
	if v502 != 0 {
		v523 = v515
		v524 = v516
		goto L170
	} else {
		goto L178
	}
L178:
	;
	v625 = int32(0)
	v627 = v494
	v630 = v515
	goto L169
L179:
	;
	v523 = int32(128)
	v524 = v521
	goto L170
L180:
	;
	v625 = v611
	v627 = v524
	v630 = v523
	goto L169
L181:
	;
	v533 = v497 & int32(124)
	v536 = v485 + v533 + int32(2)
	v542 = v533
	goto L184
L182:
	;
	v574 = int32(0)
	v576 = v494
	goto L183
L183:
	;
	v584 = v461 + v576
	v589 = v574
	v595 = v526
	goto L188
L184:
	;
	v552 = v542 - int32(4)
	if v552 != 0 {
		v542 = v552
		goto L184
	} else {
		goto L186
	}
L185:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461+v536-int32(4))), 0, 4)))
	v562 = int32(8)
	v566 = int32(base.Ui32((v556^base.I32_rotr(v556, int32(16)))&int32(-16711936))>>(uint(v562)%32)) ^ base.I32_rotr(v556, v562)
	if v526 == int32(0) {
		v611 = v566
		goto L180
	} else {
		goto L187
	}
L186:
	;
	goto L185
L187:
	;
	v574 = v566
	v576 = v536
	goto L183
L188:
	;
	v598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 0, 1))))
	v601 = v598 | v589<<(uint(int32(8))%32)
	v602 = int32(1)
	v605 = v595 - v602
	if v605 != 0 {
		v584 = v584 + v602
		v589 = v601
		v595 = v605
		goto L188
	} else {
		goto L190
	}
L189:
	;
	v611 = v601
	goto L180
L190:
	;
	goto L189
L191:
	;
	if base.Ui32(v625) < base.Ui32(v630) {
		v669 = v482
		goto L160
	} else {
		goto L192
	}
L192:
	;
	v642 = v625
	v644 = v627
	goto L165
L193:
	;
	v654 = v464
	goto L195
L194:
	;
	v654 = int32(0)
	goto L195
L195:
	;
	if v654 != 0 {
		v669 = v482
		goto L160
	} else {
		goto L196
	}
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(1612))), 0, 4))) = v642
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4))) = v644
	v669 = v642
	goto L160
L197:
	;
	v676 = v672
	goto L199
L198:
	;
	v676 = v673
	goto L199
L199:
	;
	v677 = v671 + v676
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v677
	v679 = int32(-140)
	if v443 < v677 {
		v1068 = v679
		goto L154
	} else {
		goto L200
	}
L200:
	;
	if v677 <= int32(0) {
		v1068 = v679
		goto L154
	} else {
		goto L201
	}
L201:
	;
	v685 = F_AllocCopyDer(m, v24+int32(172), v461, v677, l4, v440)
	mBase = m.M
	v686 = m.ExcPending
	if v686 != 0 {
		goto L36
	} else {
		goto L202
	}
L202:
	;
	if v685 != 0 {
		v1068 = v685
		goto L154
	} else {
		goto L203
	}
L203:
	;
	goto L155
L204:
	;
	if v692 == int32(0) {
		goto L155
	} else {
		goto L205
	}
L205:
	;
	F_FreeDer(m, v24+int32(172))
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L36
	} else {
		goto L206
	}
L206:
	;
	v1071 = v692
	v1073 = v11
	goto L153
L207:
	;
	v1071 = int32(-132)
	v1073 = int32(0)
	goto L153
L208:
	;
	goto L209
L209:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 2, 1))) = uint8(v703)
	v712 = int32(base.Ui32(v703) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1, 1))) = uint8(v712)
	v715 = int32(base.Ui32(v703) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 1))) = uint8(v715)
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 8, 4)))
	if v717 != 0 {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 4)))
	base.MemoryCopy(m, v456+int32(3), v720, v717)
	goto L212
L211:
	;
	goto L212
L212:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 8, 4)))
	v724 = v722 + int32(3)
	if l4 != int32(6) {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	F_FreeDer(m, v24+int32(172))
	mBase = m.M
	v739 = m.ExcPending
	if v739 != 0 {
		goto L36
	} else {
		goto L217
	}
L214:
	;
	v730 = F_AddCA(m, v709, v24+int32(172), int32(1), l8)
	mBase = m.M
	v731 = m.ExcPending
	if v731 != 0 {
		goto L36
	} else {
		goto L215
	}
L215:
	;
	if v730 == int32(1) {
		goto L213
	} else {
		goto L216
	}
L216:
	;
	v1086 = v441
	v1088 = v730
	v1089 = v724
	v1090 = int32(0)
	goto L152
L217:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	v741 = v740 + v441
	if l2 <= v741 {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v1107 = v456
	v1109 = int32(0)
	v1111 = v741
	v1114 = v724
	v1115 = int32(1)
	v1119 = v449
	goto L147
L219:
	;
	goto L220
L220:
	;
	v759 = v741
	v762 = v724
	v763 = int32(1)
	goto L221
L221:
	;
	v769 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v769
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4))) = v769
	v773 = l2 - v759
	v774 = l1 + v759
	if l3 == int32(1) {
		goto L225
	} else {
		goto L226
	}
L222:
	;
	if l4 == int32(6) {
		v1086 = v759
		v1088 = v1061
		v1089 = v762
		v1090 = v763
		goto L152
	} else {
		goto L291
	}
L223:
	;
	goto L222
L224:
	;
	v1015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 8, 4)))
	v1018 = v762 + int32(3)
	if base.Ui32(v445) < base.Ui32(v1016+v1018) {
		goto L276
	} else {
		goto L277
	}
L225:
	;
	v782 = F_PemToDer(m, v774, v773, l4, v24+int32(172), v440, v24+int32(16), int32(0))
	mBase = m.M
	v783 = m.ExcPending
	if v783 != 0 {
		goto L36
	} else {
		goto L228
	}
L226:
	;
	goto L227
L227:
	;
	v790 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1612, 4))) = v790
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1608, 4))) = v790
	v795 = v24 + int32(1608)
	v808 = int32(-140)
	if v774 == v790 {
		v995 = v808
		goto L232
	} else {
		goto L233
	}
L228:
	;
	if v782 == int32(0) {
		goto L224
	} else {
		goto L229
	}
L229:
	;
	F_FreeDer(m, v24+int32(172))
	mBase = m.M
	v789 = m.ExcPending
	if v789 != 0 {
		goto L36
	} else {
		goto L230
	}
L230:
	;
	v1061 = v782
	goto L223
L231:
	;
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1612, 4)))
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1608, 4)))
	v999 = int32(0)
	if v999 <= v995 {
		goto L269
	} else {
		goto L270
	}
L232:
	;
	goto L231
L233:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 4)))
	v813 = v811 + int32(1)
	if base.Ui32(v773) < base.Ui32(v813) {
		v995 = v808
		goto L232
	} else {
		goto L234
	}
L234:
	;
	v816 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774+v811)), 0, 1))))
	if v816 != int32(48) {
		v995 = v808
		goto L232
	} else {
		goto L235
	}
L235:
	;
	v820 = v811 + int32(2)
	if base.Ui32(v773) < base.Ui32(v820) {
		v995 = v808
		goto L232
	} else {
		goto L236
	}
L236:
	;
	v823 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774+v813)), 0, 1))))
	v824 = base.I32_extend8_s(v823)
	if int32(0) <= v824 {
		goto L238
	} else {
		goto L239
	}
L237:
	;
	if base.Ui32(v773) < base.Ui32(v968+v970) {
		goto L265
	} else {
		goto L266
	}
L238:
	;
	v968 = v823
	v970 = v820
	goto L237
L239:
	;
	goto L240
L240:
	;
	v828 = v823 & int32(127)
	if v824 != int32(-128) {
		goto L244
	} else {
		goto L245
	}
L241:
	;
	if v951 < int32(0) {
		v995 = v808
		goto L232
	} else {
		goto L263
	}
L242:
	;
	v851 = int32(3)
	v852 = v823 & v851
	if base.Ui32(v851) <= base.Ui32(v828-int32(1)) {
		goto L253
	} else {
		goto L254
	}
L243:
	;
	v847 = v811 + int32(3)
	if base.Ui32(v773) < base.Ui32(v847) {
		v995 = v808
		goto L232
	} else {
		goto L251
	}
L244:
	;
	if v828 == int32(1) {
		goto L243
	} else {
		goto L247
	}
L245:
	;
	v841 = v790
	goto L246
L246:
	;
	v842 = v820 + v828
	if base.Ui32(v773) < base.Ui32(v842) {
		v995 = v808
		goto L232
	} else {
		goto L249
	}
L247:
	;
	if base.Ui32(int32(4)) < base.Ui32(v828) {
		v995 = v808
		goto L232
	} else {
		goto L248
	}
L248:
	;
	v841 = int32(1) << (uint(v828<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L246
L249:
	;
	if v828 != 0 {
		v849 = v841
		v850 = v842
		goto L242
	} else {
		goto L250
	}
L250:
	;
	v951 = int32(0)
	v953 = v820
	v956 = v841
	goto L241
L251:
	;
	v849 = int32(128)
	v850 = v847
	goto L242
L252:
	;
	v951 = v937
	v953 = v850
	v956 = v849
	goto L241
L253:
	;
	v859 = v823 & int32(124)
	v862 = v811 + v859 + int32(2)
	v868 = v859
	goto L256
L254:
	;
	v900 = int32(0)
	v902 = v820
	goto L255
L255:
	;
	v910 = v774 + v902
	v915 = v900
	v921 = v852
	goto L260
L256:
	;
	v878 = v868 - int32(4)
	if v878 != 0 {
		v868 = v878
		goto L256
	} else {
		goto L258
	}
L257:
	;
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774+v862-int32(4))), 0, 4)))
	v888 = int32(8)
	v892 = int32(base.Ui32((v882^base.I32_rotr(v882, int32(16)))&int32(-16711936))>>(uint(v888)%32)) ^ base.I32_rotr(v882, v888)
	if v852 == int32(0) {
		v937 = v892
		goto L252
	} else {
		goto L259
	}
L258:
	;
	goto L257
L259:
	;
	v900 = v892
	v902 = v862
	goto L255
L260:
	;
	v924 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 0, 1))))
	v927 = v924 | v915<<(uint(int32(8))%32)
	v928 = int32(1)
	v931 = v921 - v928
	if v931 != 0 {
		v910 = v910 + v928
		v915 = v927
		v921 = v931
		goto L260
	} else {
		goto L262
	}
L261:
	;
	v937 = v927
	goto L252
L262:
	;
	goto L261
L263:
	;
	if base.Ui32(v951) < base.Ui32(v956) {
		v995 = v808
		goto L232
	} else {
		goto L264
	}
L264:
	;
	v968 = v951
	v970 = v953
	goto L237
L265:
	;
	v980 = v790
	goto L267
L266:
	;
	v980 = int32(0)
	goto L267
L267:
	;
	if v980 != 0 {
		v995 = v808
		goto L232
	} else {
		goto L268
	}
L268:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(1612))), 0, 4))) = v968
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 4))) = v970
	v995 = v968
	goto L232
L269:
	;
	v1002 = v998
	goto L271
L270:
	;
	v1002 = v999
	goto L271
L271:
	;
	v1003 = v997 + v1002
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v1003
	v1005 = int32(-140)
	if v773 < v1003 {
		v1086 = v759
		v1088 = v1005
		v1089 = v762
		v1090 = v763
		goto L152
	} else {
		goto L272
	}
L272:
	;
	if v1003 <= int32(0) {
		v1086 = v759
		v1088 = v1005
		v1089 = v762
		v1090 = v763
		goto L152
	} else {
		goto L273
	}
L273:
	;
	v1011 = F_AllocCopyDer(m, v24+int32(172), v774, v1003, l4, v440)
	mBase = m.M
	v1012 = m.ExcPending
	if v1012 != 0 {
		goto L36
	} else {
		goto L274
	}
L274:
	;
	if v1011 != 0 {
		v1061 = v1011
		goto L223
	} else {
		goto L275
	}
L275:
	;
	goto L224
L276:
	;
	v1086 = v759
	v1088 = int32(-132)
	v1089 = v762
	v1090 = v763
	goto L152
L277:
	;
	goto L278
L278:
	;
	v1022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v1023 = v456 + v762
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 2, 1))) = uint8(v1016)
	v1026 = int32(base.Ui32(v1016) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 1, 1))) = uint8(v1026)
	v1029 = int32(base.Ui32(v1016) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 0, 1))) = uint8(v1029)
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 8, 4)))
	if v1031 != 0 {
		goto L279
	} else {
		goto L280
	}
L279:
	;
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 0, 4)))
	base.MemoryCopy(m, v456+v1018, v1033, v1031)
	goto L281
L280:
	;
	goto L281
L281:
	;
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 8, 4)))
	v1036 = v1035 + v1018
	if base.B2i32(l4 == int32(6)) == int32(0) {
		goto L283
	} else {
		goto L284
	}
L282:
	;
	v1056 = v763 + int32(1)
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	v1059 = v1058 + v759
	if v1059 < l2 {
		v759 = v1059
		v762 = v1036
		v763 = v1056
		goto L221
	} else {
		goto L290
	}
L283:
	;
	F_FreeDer(m, v24+int32(172))
	mBase = m.M
	v1042 = m.ExcPending
	if v1042 != 0 {
		goto L36
	} else {
		goto L286
	}
L284:
	;
	goto L285
L285:
	;
	v1046 = F_AddCA(m, v1022, v24+int32(172), int32(1), l8)
	mBase = m.M
	v1047 = m.ExcPending
	if v1047 != 0 {
		goto L36
	} else {
		goto L287
	}
L286:
	;
	goto L282
L287:
	;
	F_FreeDer(m, v24+int32(172))
	mBase = m.M
	v1051 = m.ExcPending
	if v1051 != 0 {
		goto L36
	} else {
		goto L288
	}
L288:
	;
	if v1046 != int32(1) {
		v1107 = v456
		v1109 = v1046
		v1111 = v759
		v1114 = v1036
		v1115 = v763
		v1119 = v449
		goto L147
	} else {
		goto L289
	}
L289:
	;
	goto L282
L290:
	;
	v1107 = v456
	v1109 = int32(0)
	v1111 = v1059
	v1114 = v1036
	v1115 = v1056
	v1119 = v449
	goto L147
L291:
	;
	if v1061 != int32(-162) {
		v1086 = v759
		v1088 = v1061
		v1089 = v762
		v1090 = v763
		goto L152
	} else {
		goto L292
	}
L292:
	;
	v1107 = v456
	v1109 = int32(0)
	v1111 = v759
	v1114 = v762
	v1115 = v763
	v1119 = v449
	goto L147
L293:
	;
	v1107 = v456
	v1109 = v1088
	v1111 = v1086
	v1114 = v1089
	v1115 = v1090
	v1119 = v449
	goto L147
L294:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v1111
	goto L296
L295:
	;
	goto L296
L296:
	;
	if v1109 != 0 {
		v1147 = v1109
		goto L297
	} else {
		goto L298
	}
L297:
	;
	if v1119 == int32(0) {
		goto L313
	} else {
		goto L314
	}
L298:
	;
	if v1114 == int32(0) {
		v1147 = v1109
		goto L297
	} else {
		goto L299
	}
L299:
	;
	if l5 != 0 {
		goto L300
	} else {
		goto L301
	}
L300:
	;
	v1124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 345, 1))))
	if v1124 != 0 {
		goto L303
	} else {
		goto L304
	}
L301:
	;
	goto L302
L302:
	;
	if l0 == int32(0) {
		goto L308
	} else {
		goto L309
	}
L303:
	;
	F_FreeDer(m, l5+int32(404))
	mBase = m.M
	v1128 = m.ExcPending
	if v1128 != 0 {
		goto L36
	} else {
		goto L306
	}
L304:
	;
	goto L305
L305:
	;
	v1131 = F_AllocCopyDer(m, l5+int32(404), v1107, v1114, l4, v440)
	mBase = m.M
	v1132 = m.ExcPending
	if v1132 != 0 {
		goto L36
	} else {
		goto L307
	}
L306:
	;
	goto L305
L307:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 408, 4))) = v1115
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 345, 1))) = uint8(base.B2i32(v1131 == int32(0)))
	v1147 = v1131
	goto L297
L308:
	;
	v1147 = int32(0)
	goto L297
L309:
	;
	goto L310
L310:
	;
	v1141 = l0 + int32(56)
	F_FreeDer(m, v1141)
	mBase = m.M
	v1143 = m.ExcPending
	if v1143 != 0 {
		goto L36
	} else {
		goto L311
	}
L311:
	;
	v1144 = F_AllocCopyDer(m, v1141, v1107, v1114, l4, v440)
	mBase = m.M
	v1145 = m.ExcPending
	if v1145 != 0 {
		goto L36
	} else {
		goto L312
	}
L312:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v1115
	v1147 = v1144
	goto L297
L313:
	;
	F_wolfSSL_Free(m, v1107)
	mBase = m.M
	v1151 = m.ExcPending
	if v1151 != 0 {
		goto L36
	} else {
		goto L316
	}
L314:
	;
	goto L315
L315:
	;
	if v1147 == int32(0) {
		goto L139
	} else {
		goto L317
	}
L316:
	;
	goto L315
L317:
	;
	if v1147 != int32(-162) {
		goto L138
	} else {
		goto L318
	}
L318:
	;
	v1164 = F_wc_LockMutex(m, int32(18995920))
	mBase = m.M
	if v1164 == int32(0) {
		goto L320
	} else {
		goto L321
	}
L319:
	;
	if v1215 == int32(162) {
		goto L343
	} else {
		goto L344
	}
L320:
	;
	goto L326
L321:
	;
	v1215 = int32(-106)
	goto L322
L322:
	;
	goto L319
L323:
	;
	v1210 = F_wc_UnLockMutex(m, int32(18995920))
	mBase = m.M
	v1215 = v1208
	goto L322
L324:
	;
	if v1185 == int32(0) {
		v1208 = int32(-192)
		goto L323
	} else {
		goto L333
	}
L326:
	;
	goto L327
L327:
	;
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995916, 0, 4)))
	goto L324
L333:
	;
	goto L335
L335:
	;
	goto L336
L336:
	;
	goto L338
L338:
	;
	goto L339
L339:
	;
	goto L341
L341:
	;
	goto L342
L342:
	;
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1185)), 172, 4)))
	v1208 = v1202
	goto L323
L343:
	;
	v1218 = int32(150995451)
	goto L345
L344:
	;
	v1218 = v1215
	goto L345
L345:
	;
	v1219 = int32(0)
	if v1219 <= v1215 {
		goto L346
	} else {
		goto L347
	}
L346:
	;
	v1222 = v1218
	goto L348
L347:
	;
	v1222 = v1219
	goto L348
L348:
	;
	v1224 = v1222 & int32(16777215)
	if base.B2i32(base.Ui32(int32(4)) <= base.Ui32(v1224-int32(507)))&base.B2i32(v1224 != int32(162)) != 0 {
		goto L139
	} else {
		goto L349
	}
L349:
	;
	v1233 = int32(0) - v1222
	if base.Ui32(v1222-int32(1000)) < base.Ui32(int32(9)) {
		goto L350
	} else {
		goto L351
	}
L350:
	;
	v1238 = v1233
	goto L352
L351:
	;
	v1238 = v1222
	goto L352
L352:
	;
	if base.Ui32(v1222-int32(97)) < base.Ui32(int32(203)) {
		goto L353
	} else {
		goto L354
	}
L353:
	;
	v1243 = v1233
	goto L355
L354:
	;
	v1243 = v1238
	goto L355
L355:
	;
	if base.Ui32(v1222-int32(301)) < base.Ui32(int32(217)) {
		goto L356
	} else {
		goto L357
	}
L356:
	;
	v1248 = v1233
	goto L358
L357:
	;
	v1248 = v1243
	goto L358
L358:
	;
	if v1248 != int32(507) {
		goto L139
	} else {
		goto L359
	}
L359:
	;
	goto L360
L360:
	;
	F_wc_RemoveErrorNode(m, int32(-1))
	mBase = m.M
	v1274 = m.ExcPending
	if v1274 != 0 {
		goto L36
	} else {
		goto L362
	}
L361:
	;
	goto L139
L362:
	;
	v1283 = F_wc_LockMutex(m, int32(18995920))
	mBase = m.M
	if v1283 == int32(0) {
		goto L364
	} else {
		goto L365
	}
L363:
	;
	if v1334 == int32(162) {
		goto L387
	} else {
		goto L388
	}
L364:
	;
	goto L370
L365:
	;
	v1334 = int32(-106)
	goto L366
L366:
	;
	goto L363
L367:
	;
	v1329 = F_wc_UnLockMutex(m, int32(18995920))
	mBase = m.M
	v1334 = v1327
	goto L366
L368:
	;
	if v1304 == int32(0) {
		v1327 = int32(-192)
		goto L367
	} else {
		goto L377
	}
L370:
	;
	goto L371
L371:
	;
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995916, 0, 4)))
	goto L368
L377:
	;
	goto L379
L379:
	;
	goto L380
L380:
	;
	goto L382
L382:
	;
	goto L383
L383:
	;
	goto L385
L385:
	;
	goto L386
L386:
	;
	v1321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 172, 4)))
	v1327 = v1321
	goto L367
L387:
	;
	v1337 = int32(150995451)
	goto L389
L388:
	;
	v1337 = v1334
	goto L389
L389:
	;
	v1338 = int32(0)
	if v1338 <= v1334 {
		goto L390
	} else {
		goto L391
	}
L390:
	;
	v1341 = v1337
	goto L392
L391:
	;
	v1341 = v1338
	goto L392
L392:
	;
	v1343 = v1341 & int32(16777215)
	if base.B2i32(base.Ui32(int32(4)) <= base.Ui32(v1343-int32(507)))&base.B2i32(v1343 != int32(162)) != 0 {
		goto L139
	} else {
		goto L393
	}
L393:
	;
	v1352 = int32(0) - v1341
	if base.Ui32(v1341-int32(1000)) < base.Ui32(int32(9)) {
		goto L394
	} else {
		goto L395
	}
L394:
	;
	v1357 = v1352
	goto L396
L395:
	;
	v1357 = v1341
	goto L396
L396:
	;
	if base.Ui32(v1341-int32(97)) < base.Ui32(int32(203)) {
		goto L397
	} else {
		goto L398
	}
L397:
	;
	v1362 = v1352
	goto L399
L398:
	;
	v1362 = v1357
	goto L399
L399:
	;
	if base.Ui32(v1341-int32(301)) < base.Ui32(int32(217)) {
		goto L400
	} else {
		goto L401
	}
L400:
	;
	v1367 = v1352
	goto L402
L401:
	;
	v1367 = v1362
	goto L402
L402:
	;
	if v1367 == int32(507) {
		goto L360
	} else {
		goto L403
	}
L403:
	;
	goto L361
L404:
	;
	v1473 = base.B2i32(l4 == int32(0))
	if l4|v1471 != 0 {
		v1914 = v1473
		v1916 = v1471
		goto L134
	} else {
		goto L435
	}
L405:
	;
	F_FreeDer(m, v24+int32(176))
	mBase = m.M
	v1468 = m.ExcPending
	if v1468 != 0 {
		goto L36
	} else {
		goto L434
	}
L406:
	;
	if l5 != 0 {
		goto L412
	} else {
		goto L413
	}
L407:
	;
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v1397 = F_AddCA(m, v1393, v24+int32(176), int32(1), l8)
	mBase = m.M
	v1398 = m.ExcPending
	if v1398 != 0 {
		goto L36
	} else {
		goto L408
	}
L408:
	;
	if v1397 != int32(1) {
		goto L409
	} else {
		goto L410
	}
L409:
	;
	v1402 = v1397
	goto L411
L410:
	;
	v1402 = int32(0)
	goto L411
L411:
	;
	v1471 = v1402
	goto L404
L412:
	;
	v1403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 344, 1))))
	if v1403 != 0 {
		goto L415
	} else {
		goto L416
	}
L413:
	;
	goto L414
L414:
	;
	if l0 == int32(0) {
		goto L137
	} else {
		goto L425
	}
L415:
	;
	F_FreeDer(m, l5+int32(384))
	mBase = m.M
	v1407 = m.ExcPending
	if v1407 != 0 {
		goto L36
	} else {
		goto L418
	}
L416:
	;
	goto L417
L417:
	;
	v1428 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4480, 1))) = uint8(v1428)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 384, 4))) = v1391
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 344, 1))) = uint8(v1428)
	v1471 = int32(0)
	goto L404
L418:
	;
	v1408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4476, 4)))
	if v1408 == int32(0) {
		goto L419
	} else {
		goto L420
	}
L419:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4476, 4))) = int32(0)
	goto L417
L420:
	;
	v1411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 160, 1))))
	if v1411 == int32(0) {
		goto L419
	} else {
		goto L421
	}
L421:
	;
	v1416 = int32(1)
	v1418 = base.AtomicRmwSub32(m, v1408+int32(164), int32(0), v1416)
	if v1418 != v1416 {
		goto L419
	} else {
		goto L422
	}
L422:
	;
	F_FreeX509(m, v1408)
	mBase = m.M
	v1422 = m.ExcPending
	if v1422 != 0 {
		goto L36
	} else {
		goto L423
	}
L423:
	;
	F_wolfSSL_Free(m, v1408)
	mBase = m.M
	v1424 = m.ExcPending
	if v1424 != 0 {
		goto L36
	} else {
		goto L424
	}
L424:
	;
	goto L419
L425:
	;
	F_FreeDer(m, l0+int32(52))
	mBase = m.M
	v1439 = m.ExcPending
	if v1439 != 0 {
		goto L36
	} else {
		goto L426
	}
L426:
	;
	v1440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v1440 == int32(0) {
		goto L427
	} else {
		goto L428
	}
L427:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v1391
	v1462 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v1462
	v1471 = v1462
	goto L404
L428:
	;
	v1443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v1443 == int32(0) {
		goto L427
	} else {
		goto L429
	}
L429:
	;
	v1446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 160, 1))))
	if v1446 == int32(0) {
		goto L427
	} else {
		goto L430
	}
L430:
	;
	v1451 = int32(1)
	v1453 = base.AtomicRmwSub32(m, v1443+int32(164), int32(0), v1451)
	if v1453 != v1451 {
		goto L427
	} else {
		goto L431
	}
L431:
	;
	F_FreeX509(m, v1443)
	mBase = m.M
	v1457 = m.ExcPending
	if v1457 != 0 {
		goto L36
	} else {
		goto L432
	}
L432:
	;
	F_wolfSSL_Free(m, v1443)
	mBase = m.M
	v1459 = m.ExcPending
	if v1459 != 0 {
		goto L36
	} else {
		goto L433
	}
L433:
	;
	goto L427
L434:
	;
	v1471 = int32(-459)
	goto L404
L435:
	;
	if l0 == int32(0) {
		goto L439
	} else {
		goto L440
	}
L436:
	;
	v1488 = int32(0)
	v1489 = base.B2i32(l0 != v1488)
	if l0 == v1488 {
		v1507 = v1487
		v1508 = v1473
		v1509 = v1485
		v1510 = v1486
		v1511 = v1489
		goto L135
	} else {
		goto L444
	}
L437:
	;
	v1483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4484, 4)))
	v1485 = v1482
	v1486 = v1483
	v1487 = int32(0)
	goto L436
L438:
	;
	v1480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 144, 4)))
	v1482 = v1480
	goto L437
L439:
	;
	if l5 != 0 {
		goto L438
	} else {
		goto L442
	}
L440:
	;
	goto L441
L441:
	;
	v1477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if l5 != 0 {
		v1482 = v1477
		goto L437
	} else {
		goto L443
	}
L442:
	;
	v1501 = v1473
	goto L136
L443:
	;
	v1485 = v1477
	v1486 = int32(-2)
	v1487 = int32(1)
	goto L436
L444:
	;
	if v1486 != int32(-2) {
		v1507 = v1487
		v1508 = v1473
		v1509 = v1485
		v1510 = v1486
		v1511 = v1489
		goto L135
	} else {
		goto L445
	}
L445:
	;
	v1494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v1507 = v1487
	v1508 = v1473
	v1509 = v1485
	v1510 = v1494
	v1511 = int32(1)
	goto L135
L446:
	;
	v3044 = v1147
	goto L87
L447:
	;
	v1555 = F_DecodeToKey(m, v24+int32(176), int32(0))
	mBase = m.M
	v1556 = m.ExcPending
	if v1556 != 0 {
		goto L36
	} else {
		goto L452
	}
L448:
	;
	v1517 = int32(0)
	base.MemoryFill(m, v1513, v1517, int32(1420))
	v1520, v1520__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1513, int32(1272), v1520, v1520__h)
	v1523 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 1148, 1))) = uint8(v1523)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 1136, 1))) = uint8(v1523)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 1124, 1))) = uint8(v1523)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 1112, 1))) = uint8(v1523)
	v1531 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 1100, 1))) = uint8(v1531)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 1088, 1))) = uint8(v1523)
	v1535 = int32(127)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 1006, 2))) = uint16(v1535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 856, 4))) = v1509
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 852, 4))) = v1515
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 844, 4))) = v1514
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 477, 1))) = uint8(v1517)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 116, 1))) = uint8(v1523)
	base.Simd_p_v128_store(m, v1513, int32(1256), v1516, v1516__h)
	base.Simd_p_v128_store(m, v1513, int32(1288), v1516, v1516__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 1304, 4))) = v1517
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 1252, 4))) = v1509
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513)), 1276, 4))) = v1510
	goto L450
L449:
	;
	goto L450
L450:
	;
	goto L447
L451:
	;
	F_FreeDecodedCert(m, v24+int32(176))
	mBase = m.M
	v1912 = m.ExcPending
	if v1912 != 0 {
		goto L36
	} else {
		goto L592
	}
L452:
	;
	if v1555 < int32(0) {
		goto L453
	} else {
		goto L454
	}
L453:
	;
	v1906 = int32(-463)
	goto L451
L454:
	;
	goto L455
L455:
	;
	if v1507 == int32(0) {
		goto L456
	} else {
		goto L457
	}
L456:
	;
	v1562 = int32(804)
	v1563, v1563__h = base.Simd_p_v128_load64_zero(m, l5, v1562)
	v1567 = int32(0)
	__sv1, __sv1__h = base.Simd_p_v128_and(v1563, v1563__h, 0xfffffff97fffffff, 0x0)
	base.Simd_p_v128_store64_lane(m, l5, v1562, v1567, __sv1, __sv1__h)
	goto L458
L457:
	;
	goto L458
L458:
	;
	v1569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 200, 4)))
	if v1569 <= int32(1280016918) {
		goto L466
	} else {
		goto L467
	}
L459:
	;
	v1656 = int32(0)
	switch v1654 - int32(2025223203) {
	case 0, 5:
		goto L497
	case 1, 2, 3, 4:
		v1893 = v1656
		v1894 = v1656
		goto L494
	default:
		goto L498
	}
L460:
	;
	v1645 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1612, 4))) = v1645
	if base.B2i32(l0 == v1645)&v1507 != 0 {
		v1906 = int32(-173)
		goto L451
	} else {
		goto L493
	}
L461:
	;
	v1600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 204, 4)))
	switch v1600 - int32(2025223203) {
	case 0, 5:
		goto L486
	case 1, 2, 3, 4:
		goto L483
	default:
		goto L487
	}
L462:
	;
	v1598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v1598
	goto L461
L463:
	;
	v1596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 1028, 4))) = v1596
	goto L461
L464:
	;
	if v1507 == int32(0) {
		goto L463
	} else {
		goto L478
	}
L465:
	;
	if v1507 == int32(0) {
		goto L474
	} else {
		goto L475
	}
L466:
	;
	if v1569 == int32(826901015) {
		goto L465
	} else {
		goto L469
	}
L467:
	;
	goto L468
L468:
	;
	if v1569 == int32(1280016919) {
		goto L465
	} else {
		goto L471
	}
L469:
	;
	if v1569 == int32(1246462487) {
		goto L465
	} else {
		goto L470
	}
L470:
	;
	goto L464
L471:
	;
	if v1569 == int32(2140104148) {
		goto L465
	} else {
		goto L472
	}
L472:
	;
	if v1569 != int32(1296794135) {
		goto L464
	} else {
		goto L473
	}
L473:
	;
	goto L465
L474:
	;
	v1584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 804, 4))) = v1584 | int32(-2147483648)
	goto L463
L475:
	;
	goto L476
L476:
	;
	if l0 == int32(0) {
		goto L460
	} else {
		goto L477
	}
L477:
	;
	v1590 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
	v1592 = v1590 | int32(8192)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v1592)
	goto L462
L478:
	;
	if l0 != 0 {
		goto L462
	} else {
		goto L479
	}
L479:
	;
	goto L460
L480:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1612, 4))) = int32(0)
	v1654 = v1600
	v1655 = v1641
	goto L459
L481:
	;
	if v1507&v1511 != int32(1) {
		goto L460
	} else {
		goto L492
	}
L482:
	;
	v1641 = int32(base.Ui32(v1625^int32(-1))>>(uint(int32(11))%32)) & int32(1)
	goto L480
L483:
	;
	if v1507 != 0 {
		goto L481
	} else {
		goto L491
	}
L484:
	;
	v1620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 804, 4)))
	v1622 = v1620 | int32(268435456)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 804, 4))) = v1622
	v1625 = v1622
	goto L482
L485:
	;
	v1617 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
	v1618 = v1616 | v1617
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v1618)
	goto L481
L486:
	;
	if v1507 == int32(0) {
		goto L484
	} else {
		goto L490
	}
L487:
	;
	if base.B2i32(v1600 != int32(2140104148))&base.B2i32(v1600 != int32(826901527)) != 0 {
		goto L483
	} else {
		goto L488
	}
L488:
	;
	if v1507 != 0 {
		v1616 = int32(2048)
		goto L485
	} else {
		goto L489
	}
L489:
	;
	v1609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 804, 4)))
	v1611 = v1609 | int32(536870912)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 804, 4))) = v1611
	v1625 = v1611
	goto L482
L490:
	;
	v1616 = int32(1024)
	goto L485
L491:
	;
	v1624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 804, 4)))
	v1625 = v1624
	goto L482
L492:
	;
	v1635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 1))))
	v1641 = base.B2i32(v1635&int32(2) == int32(0))
	goto L480
L493:
	;
	v1652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 204, 4)))
	v1654 = v1652
	v1655 = int32(1)
	goto L459
L494:
	;
	if v1507 == int32(0) {
		goto L589
	} else {
		goto L590
	}
L495:
	;
	if v1507 != 0 {
		goto L583
	} else {
		goto L584
	}
L496:
	;
	v1811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1220, 4)))
	if v1811 <= int32(2131000839) {
		goto L554
	} else {
		goto L555
	}
L497:
	;
	v1667 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1608, 4))) = v1667
	v1669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4)))
	v1671 = v24 + int32(1608)
	v1672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 180, 4)))
	v1675 = v24 + int32(1612)
	v1683 = m.G0
	v1685 = v1683 - int32(272)
	m.G0 = v1685
	v1687 = int32(-173)
	if v1671 == v1667 {
		v1770 = v1687
		goto L503
	} else {
		goto L504
	}
L498:
	;
	if v1654 == int32(826901527) {
		goto L496
	} else {
		goto L499
	}
L499:
	;
	if v1654 != int32(2140104148) {
		v1893 = v1656
		v1894 = v1656
		goto L494
	} else {
		goto L500
	}
L500:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1612, 4))) = int32(32)
	v1666 = int32(9)
	if v1655 != 0 {
		goto L495
	} else {
		goto L501
	}
L501:
	;
	v1893 = v1666
	v1894 = v1656
	goto L494
L502:
	;
	if v1655 == int32(0) {
		v1796 = v1770
		goto L534
	} else {
		goto L535
	}
L503:
	;
	m.G0 = v1685 + int32(272)
	goto L502
L504:
	;
	v1690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 0, 4)))
	v1693 = int32(0)
	base.MemoryFill(m, v1685+int32(16), v1693, int32(252))
	if v1669 == v1693 {
		v1770 = v1687
		goto L503
	} else {
		goto L505
	}
L505:
	;
	v1703 = F_GetASN_Items(m, int32(15938552), v1685+int32(184), int32(3), int32(0), v1669, v1671, v1672)
	mBase = m.M
	if v1703 != 0 {
		goto L506
	} else {
		goto L507
	}
L506:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 0, 4))) = v1690
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1685)), 88, 4))) = int32(2)
	v1712 = F_GetASN_Items(m, int32(15938528), v1685+int32(16), int32(9), int32(1), v1669, v1671, v1672)
	mBase = m.M
	v1713 = v1712
	goto L508
L507:
	;
	v1713 = v1667
	goto L508
L508:
	;
	v1714 = int32(2025223203)
	if v1713 != 0 {
		goto L510
	} else {
		goto L511
	}
L509:
	;
	if v1713 != 0 {
		v1747 = v1724
		goto L514
	} else {
		goto L515
	}
L510:
	;
	v1724 = v1713
	v1725 = v1714
	goto L509
L511:
	;
	goto L512
L512:
	;
	v1715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1685)), 97, 1))))
	if v1715 == int32(0) {
		v1724 = v1713
		v1725 = v1714
		goto L509
	} else {
		goto L513
	}
L513:
	;
	v1720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1685)), 92, 4)))
	switch v1720 - int32(2025223203) {
	case 0, 5:
		v1724 = int32(0)
		v1725 = v1720
		goto L509
	default:
		v1770 = int32(-140)
		goto L503
	}
L514:
	;
	if v1747 != 0 {
		v1770 = v1747
		goto L503
	} else {
		goto L519
	}
L515:
	;
	v1726 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1685)), 153, 1))))
	if v1726 == int32(0) {
		v1747 = v1724
		goto L514
	} else {
		goto L516
	}
L516:
	;
	v1729 = int32(-140)
	if v1725 != int32(2025223208) {
		v1770 = v1729
		goto L503
	} else {
		goto L517
	}
L517:
	;
	v1732 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1685)), 125, 1))))
	if v1732 != 0 {
		v1770 = v1729
		goto L503
	} else {
		goto L518
	}
L518:
	;
	v1733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1685)), 128, 4)))
	v1734 = v1669 + v1733
	v1735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1685)), 136, 4)))
	v1736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1685)), 132, 4)))
	v1745 = F_DecodeRsaPssParams(m, v1734, v1735+(v1736-v1734), v1685+int32(12), v1685+int32(8), v1685+int32(4))
	mBase = m.M
	v1747 = v1745
	goto L514
L519:
	;
	v1748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1685)), 224, 4)))
	if base.Ui32(int32(5)) < base.Ui32(v1748) {
		goto L520
	} else {
		goto L521
	}
L520:
	;
	goto L525
L521:
	;
	v1751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 0, 4)))
	if base.Ui32(v1672) <= base.Ui32(v1751) {
		goto L520
	} else {
		goto L522
	}
L522:
	;
	v1754 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669+v1751)), 0, 1))))
	if v1754 != int32(2) {
		goto L520
	} else {
		goto L523
	}
L523:
	;
	v1770 = int32(-143)
	goto L503
L525:
	;
	goto L526
L526:
	;
	if v1675 != 0 {
		goto L527
	} else {
		goto L528
	}
L527:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1675)), 0, 4))) = v1748
	goto L529
L528:
	;
	goto L529
L529:
	;
	goto L531
L531:
	;
	goto L532
L532:
	;
	v1770 = int32(0)
	goto L503
L534:
	;
	if v1507 == int32(0) {
		goto L545
	} else {
		goto L546
	}
L535:
	;
	if v1770 != 0 {
		v1796 = v1770
		goto L534
	} else {
		goto L536
	}
L536:
	;
	v1779 = int32(-409)
	if v1507 != 0 {
		goto L537
	} else {
		goto L538
	}
L537:
	;
	v1784 = l0 + int32(134)
	goto L539
L538:
	;
	v1784 = l5 + int32(842)
	goto L539
L539:
	;
	v1785 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1784)), 0, 2))))
	if v1785 < int32(0) {
		v1796 = v1779
		goto L534
	} else {
		goto L540
	}
L540:
	;
	v1788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1612, 4)))
	if v1788 < v1785 {
		v1796 = v1779
		goto L534
	} else {
		goto L541
	}
L541:
	;
	if base.Ui32(int32(1024)) < base.Ui32(v1788) {
		goto L542
	} else {
		goto L543
	}
L542:
	;
	v1794 = int32(-409)
	goto L544
L543:
	;
	v1794 = int32(0)
	goto L544
L544:
	;
	v1796 = v1794
	goto L534
L545:
	;
	v1800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 204, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 925, 1))) = uint8(base.B2i32(v1800 == int32(2025223208)))
	goto L547
L546:
	;
	goto L547
L547:
	;
	v1804 = int32(1)
	if l0 == int32(0) {
		v1893 = v1804
		v1894 = v1796
		goto L494
	} else {
		goto L548
	}
L548:
	;
	v1807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 204, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))) = uint8(base.B2i32(v1807 == int32(2025223208)))
	v1893 = v1804
	v1894 = v1796
	goto L494
L549:
	;
	v1843 = int32(-170)
	v1845 = v1841 - int32(4)
	if base.Ui32(int32(12)) < base.Ui32(v1845) {
		v1862 = v1843
		goto L571
	} else {
		goto L572
	}
L550:
	;
	goto L565
L551:
	;
	v1834 = int32(18535420)
	goto L550
L552:
	;
	v1834 = int32(18535472)
	goto L550
L553:
	;
	v1841 = int32(-174)
	goto L549
L554:
	;
	if v1811 == int32(0) {
		goto L557
	} else {
		goto L558
	}
L555:
	;
	goto L556
L556:
	;
	switch v1811 - int32(2131000840) {
	case 0:
		goto L552
	case 1:
		goto L551
	case 2:
		v1834 = int32(18535264)
		goto L550
	default:
		goto L553
	}
L557:
	;
	v1841 = int32(-173)
	goto L549
L558:
	;
	goto L559
L559:
	;
	if v1811 != int32(1229554967) {
		goto L560
	} else {
		goto L561
	}
L560:
	;
	if v1811 != int32(1246332183) {
		goto L553
	} else {
		goto L563
	}
L561:
	;
	goto L562
L562:
	;
	v1834 = int32(18535368)
	goto L550
L563:
	;
	v1834 = int32(18535316)
	goto L550
L565:
	;
	goto L566
L566:
	;
	goto L568
L568:
	;
	goto L569
L569:
	;
	v1839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1834)), 4, 4)))
	v1841 = v1839
	goto L549
L570:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1612, 4))) = v1862
	v1864 = int32(3)
	if v1655 == int32(0) {
		v1893 = v1864
		v1894 = v1656
		goto L494
	} else {
		goto L574
	}
L571:
	;
	goto L570
L572:
	;
	if int32(base.Ui32(int32(7177))>>(uint(v1845)%32))&int32(1) == int32(0) {
		v1862 = v1843
		goto L571
	} else {
		goto L573
	}
L573:
	;
	v1856 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1845+int32(15954432))), 0, 1))))
	v1861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1856*int32(52)+int32(18535264))), 0, 4)))
	v1862 = v1861
	goto L571
L574:
	;
	v1867 = int32(-410)
	if v1507 != 0 {
		goto L575
	} else {
		goto L576
	}
L575:
	;
	v1872 = l0 + int32(138)
	goto L577
L576:
	;
	v1872 = l5 + int32(844)
	goto L577
L577:
	;
	v1873 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1872)), 0, 2))))
	if v1873 < int32(0) {
		v1893 = v1864
		v1894 = v1867
		goto L494
	} else {
		goto L578
	}
L578:
	;
	if v1862 < v1873 {
		v1893 = v1864
		v1894 = v1867
		goto L494
	} else {
		goto L579
	}
L579:
	;
	if base.Ui32(int32(66)) < base.Ui32(v1862) {
		goto L580
	} else {
		goto L581
	}
L580:
	;
	v1881 = int32(-410)
	goto L582
L581:
	;
	v1881 = int32(0)
	goto L582
L582:
	;
	v1893 = v1864
	v1894 = v1881
	goto L494
L583:
	;
	v1888 = l0 + int32(138)
	goto L585
L584:
	;
	v1888 = l5 + int32(844)
	goto L585
L585:
	;
	v1889 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 0, 2))))
	if base.Ui32(int32(32)) < base.Ui32(v1889) {
		goto L586
	} else {
		goto L587
	}
L586:
	;
	v1892 = int32(-410)
	goto L588
L587:
	;
	v1892 = int32(0)
	goto L588
L588:
	;
	v1893 = v1666
	v1894 = v1892
	goto L494
L589:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 392, 1))) = uint8(v1893)
	v1900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1612, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 396, 4))) = v1900
	v1906 = v1894
	goto L451
L590:
	;
	goto L591
L591:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v1893)
	v1903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1612, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v1903
	v1906 = v1894
	goto L451
L592:
	;
	v1914 = v1508
	v1916 = v1906
	goto L134
L593:
	;
	if l0 == int32(0) {
		v3044 = v1916
		goto L87
	} else {
		goto L594
	}
L594:
	;
	if base.B2i32(l4 == int32(6))|v1914 == int32(0) {
		v3044 = v1916
		goto L87
	} else {
		goto L595
	}
L595:
	;
	v1928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v1928 == int32(0) {
		v3044 = v1916
		goto L87
	} else {
		goto L596
	}
L596:
	;
	v1931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1928)), 64, 4)))
	if v1931 == int32(0) {
		v3044 = v1916
		goto L87
	} else {
		goto L597
	}
L597:
	;
	v1934 = F_CM_VerifyBuffer_ex(m, v1928, l1, l2, l3, v1916)
	mBase = m.M
	v1935 = m.ExcPending
	if v1935 != 0 {
		goto L36
	} else {
		goto L598
	}
L598:
	;
	if v1934 != int32(1) {
		v3044 = v1934
		goto L87
	} else {
		goto L599
	}
L599:
	;
	goto L88
L600:
	;
	v1945 = v1939 & int32(-4)
	if v1945 != 0 {
		goto L603
	} else {
		goto L604
	}
L601:
	;
	v1951 = v1938
	v1952 = v1939
	goto L602
L602:
	;
	if v1952 == int32(0) {
		goto L606
	} else {
		goto L607
	}
L603:
	;
	base.MemoryFill(m, v1938, int32(0), v1945)
	goto L605
L604:
	;
	goto L605
L605:
	;
	v1951 = v1938 + v1945
	v1952 = v1939 & int32(3)
	goto L602
L606:
	;
	v1960 = base.AtomicFence(m)
	goto L94
L607:
	;
	if v1952 == int32(0) {
		goto L606
	} else {
		goto L608
	}
L608:
	;
	base.MemoryFill(m, v1951, int32(0), v1952)
	goto L606
L609:
	;
	v1976 = v364
	v1980 = v376
	goto L92
L610:
	;
	base.MemoryFill(m, v24+int32(176), int32(0), v1982)
	goto L612
L611:
	;
	goto L612
L612:
	;
	v1993 = v1976 & int32(3)
	v1997 = v1980
	v1998 = v24 + int32(176) + v1982
	goto L91
L613:
	;
	v2005 = base.AtomicFence(m)
	if v1997 < int32(0) {
		v2044 = v1997
		goto L89
	} else {
		goto L616
	}
L614:
	;
	if v1993 == int32(0) {
		goto L613
	} else {
		goto L615
	}
L615:
	;
	base.MemoryFill(m, v1998, int32(0), v1993)
	goto L613
L616:
	;
	v2010 = F_ProcessBufferTryDecode(m, l0, l5, v313, v24+int32(1608), v32)
	mBase = m.M
	v2011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1608, 4)))
	v2014 = v2011
	v2017 = v2010
	goto L90
L617:
	;
	v2019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	if v2019 != 0 {
		goto L618
	} else {
		goto L619
	}
L618:
	;
	F_WOLFSSL_ERROR_LINE(m, int32(512), int32(15927488), int32(1392), int32(8707100), int32(0))
	mBase = m.M
	v2026 = m.ExcPending
	if v2026 != 0 {
		goto L36
	} else {
		goto L621
	}
L619:
	;
	goto L620
L620:
	;
	v2027 = int32(-463)
	F_WOLFSSL_ERROR_LINE(m, v2027, int32(8416966), int32(1395), int32(8707100), int32(0))
	mBase = m.M
	v2034 = m.ExcPending
	if v2034 != 0 {
		goto L36
	} else {
		goto L622
	}
L621:
	;
	goto L620
L622:
	;
	v2044 = v2027
	goto L89
L623:
	;
	goto L88
L624:
	;
	if l5 != 0 {
		goto L625
	} else {
		goto L626
	}
L625:
	;
	v2080 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 805, 1))))
	if v2080&int32(3) != 0 {
		v3069 = v2077
		goto L6
	} else {
		goto L628
	}
L626:
	;
	goto L627
L627:
	;
	if l4 != 0 {
		v3069 = v2077
		goto L6
	} else {
		goto L743
	}
L628:
	;
	v2083 = F_AllocateSuites(m, l5)
	mBase = m.M
	v2084 = m.ExcPending
	if v2084 != 0 {
		goto L36
	} else {
		goto L629
	}
L629:
	;
	if v2083 != 0 {
		goto L630
	} else {
		goto L631
	}
L630:
	;
	v3069 = int32(0)
	goto L6
L631:
	;
	goto L632
L632:
	;
	v2086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 396, 4)))
	v2087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v2088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 804, 4)))
	v2089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 808, 4)))
	v2090 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10, 2))) = uint16(v2090)
	v2093 = v24 + int32(10)
	v2094 = int32(1)
	v2099 = int32(base.Ui32(v2088)>>(uint(int32(30))%32)) & v2094
	v2101 = int32(base.Ui32(v2088) >> (uint(int32(31)) % 32))
	v2105 = int32(base.Ui32(v2088)>>(uint(int32(29))%32)) & v2094
	if v2087 == int32(0) {
		goto L634
	} else {
		goto L635
	}
L633:
	;
	v3069 = v2077
	goto L6
L634:
	;
	goto L633
L635:
	;
	v2130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 348, 1))))
	if v2130&int32(1) != 0 {
		goto L634
	} else {
		goto L636
	}
L636:
	;
	v2133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2093)), 0, 1))))
	v2134 = int32(3)
	v2135 = base.B2i32(v2133 == v2134)
	v2136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2093)), 1, 1))))
	v2139 = v2135 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v2136))
	if base.B2i32(base.Ui32(v2134) < base.Ui32(v2136))&v2135 != 0 {
		goto L638
	} else {
		goto L639
	}
L637:
	;
	v2166 = int32(0)
	v2175 = base.B2i32(v2105 != v2166) & v2139
	if v2175 == v2166 {
		v2194 = v2165
		v2197 = v2166
		goto L644
	} else {
		goto L645
	}
L638:
	;
	v2143 = int32(531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 4, 2))) = uint16(v2143)
	goto L641
L639:
	;
	goto L640
L640:
	;
	v2163 = int32(1)
	v2165 = int32(0)
	goto L637
L641:
	;
	v2150 = int32(275)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 6, 2))) = uint16(v2150)
	goto L643
L643:
	;
	v2155 = int32(787)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+int32(8))), 0, 2))) = uint16(v2155)
	v2163 = int32(1)
	v2165 = int32(6)
	goto L637
L644:
	;
	v2198 = int32(0)
	v2200 = int32(1) & (base.B2i32(v2089&v2094 == v2166) | base.B2i32(int32(base.Ui32(v2088)>>(uint(int32(8))%32))&int32(3) != v2166))
	v2204 = (v2200 | base.B2i32(v2101 != v2198)) & v2139
	if v2204 == v2198 {
		v2220 = v2194
		v2222 = v2166
		goto L649
	} else {
		goto L650
	}
L645:
	;
	v2179 = v2087 + int32(4)
	v2181 = int32(11456)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2179+v2165)), 0, 2))) = uint16(v2181)
	v2184 = v2165 + int32(2)
	if v2163 == int32(0) {
		goto L646
	} else {
		goto L647
	}
L646:
	;
	v2194 = v2184
	v2197 = int32(0)
	goto L644
L647:
	;
	goto L648
L648:
	;
	v2189 = int32(11200)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2184+v2179)), 0, 2))) = uint16(v2189)
	v2194 = v2165 + int32(4)
	v2197 = int32(1)
	goto L644
L649:
	;
	v2223 = v2139 & v2200
	v2224 = int32(0)
	v2229 = v2200 & (base.B2i32(v2099 != v2224) & v2139)
	if v2229 == v2224 {
		v2248 = v2220
		v2251 = v2224
		goto L654
	} else {
		goto L655
	}
L650:
	;
	v2208 = int32(12480)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2194)), 4, 2))) = uint16(v2208)
	v2211 = v2194 + int32(2)
	if v2163 == int32(0) {
		goto L651
	} else {
		goto L652
	}
L651:
	;
	v2220 = v2211
	v2222 = v2166
	goto L649
L652:
	;
	goto L653
L653:
	;
	v2215 = int32(12224)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2211)), 4, 2))) = uint16(v2215)
	v2220 = v2194 + int32(4)
	v2222 = int32(1)
	goto L649
L654:
	;
	v2254 = int32(1) & v2223
	if v2254 == int32(0) {
		v2272 = v2248
		v2274 = v2224
		goto L659
	} else {
		goto L660
	}
L655:
	;
	v2233 = v2087 + int32(4)
	v2235 = int32(40704)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2233+v2220)), 0, 2))) = uint16(v2235)
	v2238 = v2220 + int32(2)
	if v2163 == int32(0) {
		goto L656
	} else {
		goto L657
	}
L656:
	;
	v2248 = v2238
	v2251 = int32(0)
	goto L654
L657:
	;
	goto L658
L658:
	;
	v2243 = int32(40448)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2238+v2233)), 0, 2))) = uint16(v2243)
	v2248 = v2220 + int32(4)
	v2251 = int32(1)
	goto L654
L659:
	;
	if v2175 != 0 {
		goto L664
	} else {
		goto L665
	}
L660:
	;
	v2258 = v2087 + int32(4)
	v2260 = int32(40192)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2258+v2248)), 0, 2))) = uint16(v2260)
	v2263 = v2248 + int32(2)
	if v2163 == int32(0) {
		goto L661
	} else {
		goto L662
	}
L661:
	;
	v2272 = v2263
	v2274 = v2224
	goto L659
L662:
	;
	goto L663
L663:
	;
	v2267 = int32(39936)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2263+v2258)), 0, 2))) = uint16(v2267)
	v2272 = v2248 + int32(4)
	v2274 = int32(1)
	goto L659
L664:
	;
	v2277 = int32(43468)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2272)), 4, 2))) = uint16(v2277)
	v2281 = v2272 + int32(2)
	goto L666
L665:
	;
	v2281 = v2272
	goto L666
L666:
	;
	if v2204 != 0 {
		goto L667
	} else {
		goto L668
	}
L667:
	;
	v2283 = int32(43212)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2281)), 4, 2))) = uint16(v2283)
	v2287 = v2281 + int32(2)
	goto L669
L668:
	;
	v2287 = v2281
	goto L669
L669:
	;
	if v2223 != 0 {
		goto L670
	} else {
		goto L671
	}
L670:
	;
	v2289 = int32(43724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2287)), 4, 2))) = uint16(v2289)
	v2293 = v2287 + int32(2)
	goto L672
L671:
	;
	v2293 = v2287
	goto L672
L672:
	;
	if v2222 != 0 {
		goto L673
	} else {
		goto L674
	}
L673:
	;
	v2295 = int32(10176)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2293)), 4, 2))) = uint16(v2295)
	v2299 = v2293 + int32(2)
	goto L675
L674:
	;
	v2299 = v2293
	goto L675
L675:
	;
	if v2197 != 0 {
		goto L676
	} else {
		goto L677
	}
L676:
	;
	v2301 = int32(9152)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2299)), 4, 2))) = uint16(v2301)
	v2305 = v2299 + int32(2)
	goto L678
L677:
	;
	v2305 = v2299
	goto L678
L678:
	;
	if v2204 != 0 {
		goto L679
	} else {
		goto L680
	}
L679:
	;
	v2309 = int32(10432)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2305)), 4, 2))) = uint16(v2309)
	v2313 = v2305 + int32(2)
	goto L681
L680:
	;
	v2313 = v2305
	goto L681
L681:
	;
	v2314 = base.B2i32(v2136 != int32(0)) & v2135
	if v2175 != 0 {
		goto L682
	} else {
		goto L683
	}
L682:
	;
	v2316 = int32(9408)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2313)), 4, 2))) = uint16(v2316)
	v2320 = v2313 + int32(2)
	goto L684
L683:
	;
	v2320 = v2313
	goto L684
L684:
	;
	v2323 = base.B2i32(v2105 != int32(0)) & v2314
	v2326 = v2323 & int32(1)
	if v2326 != 0 {
		goto L685
	} else {
		goto L686
	}
L685:
	;
	v2328 = int32(2752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2320)), 4, 2))) = uint16(v2328)
	v2332 = v2320 + int32(2)
	goto L687
L686:
	;
	v2332 = v2320
	goto L687
L687:
	;
	goto L689
L688:
	;
	if v2326 != 0 {
		goto L691
	} else {
		goto L692
	}
L689:
	;
	if v2163&v2323 == int32(0) {
		v2343 = v2332
		goto L688
	} else {
		goto L690
	}
L690:
	;
	v2339 = int32(2496)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2332)), 4, 2))) = uint16(v2339)
	v2343 = v2332 + int32(2)
	goto L688
L691:
	;
	v2347 = int32(2240)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2343&int32(65535))), 4, 2))) = uint16(v2347)
	v2351 = v2343 + int32(2)
	goto L693
L692:
	;
	v2351 = v2343
	goto L693
L693:
	;
	v2355 = (v2200 | base.B2i32(v2101 != int32(0))) & v2314
	v2358 = v2355 & int32(1)
	if v2358 != 0 {
		goto L694
	} else {
		goto L695
	}
L694:
	;
	v2362 = int32(5312)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2351&int32(65535))), 4, 2))) = uint16(v2362)
	v2366 = v2351 + int32(2)
	goto L696
L695:
	;
	v2366 = v2351
	goto L696
L696:
	;
	goto L698
L697:
	;
	if v2358 != 0 {
		goto L700
	} else {
		goto L701
	}
L698:
	;
	if v2355&v2163 == int32(0) {
		v2379 = v2366
		goto L697
	} else {
		goto L699
	}
L699:
	;
	v2375 = int32(5056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2366&int32(65535))), 4, 2))) = uint16(v2375)
	v2379 = v2366 + int32(2)
	goto L697
L700:
	;
	v2383 = int32(4800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2379&int32(65535))), 4, 2))) = uint16(v2383)
	v2387 = v2379 + int32(2)
	goto L702
L701:
	;
	v2387 = v2379
	goto L702
L702:
	;
	if v2229 != 0 {
		goto L703
	} else {
		goto L704
	}
L703:
	;
	v2391 = int32(27392)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2387&int32(65535))), 4, 2))) = uint16(v2391)
	v2395 = v2387 + int32(2)
	goto L705
L704:
	;
	v2395 = v2387
	goto L705
L705:
	;
	if v2251 != 0 {
		goto L706
	} else {
		goto L707
	}
L706:
	;
	v2399 = int32(26368)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2395&int32(65535))), 4, 2))) = uint16(v2399)
	v2403 = v2395 + int32(2)
	goto L708
L707:
	;
	v2403 = v2395
	goto L708
L708:
	;
	v2407 = v2200 & (base.B2i32(v2099 != int32(0)) & v2314)
	v2410 = v2407 & int32(1)
	if v2410 != 0 {
		goto L709
	} else {
		goto L710
	}
L709:
	;
	v2414 = int32(14592)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2403&int32(65535))), 4, 2))) = uint16(v2414)
	v2418 = v2403 + int32(2)
	goto L711
L710:
	;
	v2418 = v2403
	goto L711
L711:
	;
	goto L713
L712:
	;
	if v2410 != 0 {
		goto L715
	} else {
		goto L716
	}
L713:
	;
	if v2407&v2163 == int32(0) {
		v2431 = v2418
		goto L712
	} else {
		goto L714
	}
L714:
	;
	v2427 = int32(13056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2418&int32(65535))), 4, 2))) = uint16(v2427)
	v2431 = v2418 + int32(2)
	goto L712
L715:
	;
	v2435 = int32(5632)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2431&int32(65535))), 4, 2))) = uint16(v2435)
	v2439 = v2431 + int32(2)
	goto L717
L716:
	;
	v2439 = v2431
	goto L717
L717:
	;
	if v2254 != 0 {
		goto L718
	} else {
		goto L719
	}
L718:
	;
	v2443 = int32(15616)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2439&int32(65535))), 4, 2))) = uint16(v2443)
	v2447 = v2439 + int32(2)
	goto L720
L719:
	;
	v2447 = v2439
	goto L720
L720:
	;
	if v2274 != 0 {
		goto L721
	} else {
		goto L722
	}
L721:
	;
	v2452 = int32(15360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2447&int32(65535))), 4, 2))) = uint16(v2452)
	v2456 = v2447 + int32(2)
	goto L723
L722:
	;
	v2456 = v2447
	goto L723
L723:
	;
	v2459 = int32(1) & (v2200 & v2314)
	goto L725
L724:
	;
	goto L728
L725:
	;
	if v2459 == int32(0) {
		v2471 = v2456
		goto L724
	} else {
		goto L726
	}
L726:
	;
	v2467 = int32(13568)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2456&int32(65535))), 4, 2))) = uint16(v2467)
	v2471 = v2456 + int32(2)
	goto L724
L727:
	;
	if v2175 != 0 {
		goto L730
	} else {
		goto L731
	}
L728:
	;
	if v2459&v2163 == int32(0) {
		v2484 = v2471
		goto L727
	} else {
		goto L729
	}
L729:
	;
	v2480 = int32(12032)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2471&int32(65535))), 4, 2))) = uint16(v2480)
	v2484 = v2471 + int32(2)
	goto L727
L730:
	;
	v2488 = int32(5324)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2484&int32(65535))), 4, 2))) = uint16(v2488)
	v2492 = v2484 + int32(2)
	goto L732
L731:
	;
	v2492 = v2484
	goto L732
L732:
	;
	if v2204 != 0 {
		goto L733
	} else {
		goto L734
	}
L733:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2492&int32(65535))), 4, 4))) = int32(365695948)
	v2500 = v2492 + int32(4)
	goto L735
L734:
	;
	v2500 = v2492
	goto L735
L735:
	;
	goto L737
L736:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 0, 2))) = uint16(v2515)
	v2517 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 2, 2))))
	if v2517 != 0 {
		goto L634
	} else {
		goto L739
	}
L737:
	;
	if int32(1)&v2200 == int32(0) {
		v2515 = v2500
		goto L736
	} else {
		goto L738
	}
L738:
	;
	v2511 = int32(2560)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087+v2500&int32(65535))), 4, 2))) = uint16(v2511)
	v2515 = v2500 + int32(2)
	goto L736
L739:
	;
	v2518 = int32(1800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 312, 2))) = uint16(v2518)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 304, 8))) = int64(216739047832617734)
	if v2139 != 0 {
		goto L740
	} else {
		goto L741
	}
L740:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 322, 4))) = int32(151520264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 314, 8))) = int64(722833272295917064)
	v2530 = int32(22)
	goto L742
L741:
	;
	v2530 = int32(10)
	goto L742
L742:
	;
	v2531 = v2530 + (v2087 + int32(304))
	v2532 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2531)), 8, 2))) = uint16(v2532)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2531)), 0, 8))) = int64(72903135676662022)
	v2537 = v2530 + int32(10)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 2, 2))) = uint16(v2537)
	goto L634
L743:
	;
	v2559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v2560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2559)), 2, 1))))
	if v2560 != 0 {
		v3069 = v2077
		goto L6
	} else {
		goto L744
	}
L744:
	;
	v2561 = F_AllocateCtxSuites(m, l0)
	mBase = m.M
	v2562 = m.ExcPending
	if v2562 != 0 {
		goto L36
	} else {
		goto L745
	}
L745:
	;
	if v2561 != 0 {
		goto L746
	} else {
		goto L747
	}
L746:
	;
	v3069 = int32(0)
	goto L6
L747:
	;
	goto L748
L748:
	;
	v2564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v2565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v2566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v2567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2566)), 2, 1))))
	v2568 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
	v2569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))))
	v2570 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2566)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 2))) = uint16(v2570)
	v2572 = int32(1)
	v2574 = v24 + int32(8)
	v2580 = int32(base.Ui32(v2568)>>(uint(int32(12))%32)) & v2572
	v2584 = int32(base.Ui32(v2568)>>(uint(int32(13))%32)) & v2572
	v2588 = int32(base.Ui32(v2568)>>(uint(int32(11))%32)) & v2572
	if v2565 == int32(0) {
		goto L750
	} else {
		goto L751
	}
L749:
	;
	v3069 = v2572
	goto L6
L750:
	;
	goto L749
L751:
	;
	v2606 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565)), 348, 1))))
	if v2606&int32(1) != 0 {
		goto L750
	} else {
		goto L752
	}
L752:
	;
	v2609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2574)), 0, 1))))
	v2610 = int32(3)
	v2611 = base.B2i32(v2609 == v2610)
	v2612 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2574)), 1, 1))))
	v2615 = v2611 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v2612))
	if base.B2i32(base.Ui32(v2610) < base.Ui32(v2612))&v2611 != 0 {
		goto L754
	} else {
		goto L755
	}
L753:
	;
	v2642 = int32(0)
	v2651 = base.B2i32(v2588 != v2642) & v2615
	if v2651 == v2642 {
		v2670 = v2641
		v2673 = v2642
		goto L760
	} else {
		goto L761
	}
L754:
	;
	v2619 = int32(531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565)), 4, 2))) = uint16(v2619)
	goto L757
L755:
	;
	goto L756
L756:
	;
	v2639 = int32(1)
	v2641 = int32(0)
	goto L753
L757:
	;
	v2626 = int32(275)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565)), 6, 2))) = uint16(v2626)
	goto L759
L759:
	;
	v2631 = int32(787)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+int32(8))), 0, 2))) = uint16(v2631)
	v2639 = int32(1)
	v2641 = int32(6)
	goto L753
L760:
	;
	v2674 = int32(0)
	v2676 = int32(1) & (base.B2i32(v2569&v2572 == v2642) | base.B2i32(v2567 != v2642))
	v2680 = (v2676 | base.B2i32(v2584 != v2674)) & v2615
	if v2680 == v2674 {
		v2696 = v2670
		v2698 = v2642
		goto L765
	} else {
		goto L766
	}
L761:
	;
	v2655 = v2565 + int32(4)
	v2657 = int32(11456)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2655+v2641)), 0, 2))) = uint16(v2657)
	v2660 = v2641 + int32(2)
	if v2639 == int32(0) {
		goto L762
	} else {
		goto L763
	}
L762:
	;
	v2670 = v2660
	v2673 = int32(0)
	goto L760
L763:
	;
	goto L764
L764:
	;
	v2665 = int32(11200)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2660+v2655)), 0, 2))) = uint16(v2665)
	v2670 = v2641 + int32(4)
	v2673 = int32(1)
	goto L760
L765:
	;
	v2699 = v2615 & v2676
	v2700 = int32(0)
	v2705 = v2676 & (base.B2i32(v2580 != v2700) & v2615)
	if v2705 == v2700 {
		v2724 = v2696
		v2727 = v2700
		goto L770
	} else {
		goto L771
	}
L766:
	;
	v2684 = int32(12480)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2670)), 4, 2))) = uint16(v2684)
	v2687 = v2670 + int32(2)
	if v2639 == int32(0) {
		goto L767
	} else {
		goto L768
	}
L767:
	;
	v2696 = v2687
	v2698 = v2642
	goto L765
L768:
	;
	goto L769
L769:
	;
	v2691 = int32(12224)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2687)), 4, 2))) = uint16(v2691)
	v2696 = v2670 + int32(4)
	v2698 = int32(1)
	goto L765
L770:
	;
	v2730 = int32(1) & v2699
	if v2730 == int32(0) {
		v2748 = v2724
		v2750 = v2700
		goto L775
	} else {
		goto L776
	}
L771:
	;
	v2709 = v2565 + int32(4)
	v2711 = int32(40704)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2709+v2696)), 0, 2))) = uint16(v2711)
	v2714 = v2696 + int32(2)
	if v2639 == int32(0) {
		goto L772
	} else {
		goto L773
	}
L772:
	;
	v2724 = v2714
	v2727 = int32(0)
	goto L770
L773:
	;
	goto L774
L774:
	;
	v2719 = int32(40448)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2714+v2709)), 0, 2))) = uint16(v2719)
	v2724 = v2696 + int32(4)
	v2727 = int32(1)
	goto L770
L775:
	;
	if v2651 != 0 {
		goto L780
	} else {
		goto L781
	}
L776:
	;
	v2734 = v2565 + int32(4)
	v2736 = int32(40192)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2734+v2724)), 0, 2))) = uint16(v2736)
	v2739 = v2724 + int32(2)
	if v2639 == int32(0) {
		goto L777
	} else {
		goto L778
	}
L777:
	;
	v2748 = v2739
	v2750 = v2700
	goto L775
L778:
	;
	goto L779
L779:
	;
	v2743 = int32(39936)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2739+v2734)), 0, 2))) = uint16(v2743)
	v2748 = v2724 + int32(4)
	v2750 = int32(1)
	goto L775
L780:
	;
	v2753 = int32(43468)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2748)), 4, 2))) = uint16(v2753)
	v2757 = v2748 + int32(2)
	goto L782
L781:
	;
	v2757 = v2748
	goto L782
L782:
	;
	if v2680 != 0 {
		goto L783
	} else {
		goto L784
	}
L783:
	;
	v2759 = int32(43212)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2757)), 4, 2))) = uint16(v2759)
	v2763 = v2757 + int32(2)
	goto L785
L784:
	;
	v2763 = v2757
	goto L785
L785:
	;
	if v2699 != 0 {
		goto L786
	} else {
		goto L787
	}
L786:
	;
	v2765 = int32(43724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2763)), 4, 2))) = uint16(v2765)
	v2769 = v2763 + int32(2)
	goto L788
L787:
	;
	v2769 = v2763
	goto L788
L788:
	;
	if v2698 != 0 {
		goto L789
	} else {
		goto L790
	}
L789:
	;
	v2771 = int32(10176)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2769)), 4, 2))) = uint16(v2771)
	v2775 = v2769 + int32(2)
	goto L791
L790:
	;
	v2775 = v2769
	goto L791
L791:
	;
	if v2673 != 0 {
		goto L792
	} else {
		goto L793
	}
L792:
	;
	v2777 = int32(9152)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2775)), 4, 2))) = uint16(v2777)
	v2781 = v2775 + int32(2)
	goto L794
L793:
	;
	v2781 = v2775
	goto L794
L794:
	;
	if v2680 != 0 {
		goto L795
	} else {
		goto L796
	}
L795:
	;
	v2785 = int32(10432)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2781)), 4, 2))) = uint16(v2785)
	v2789 = v2781 + int32(2)
	goto L797
L796:
	;
	v2789 = v2781
	goto L797
L797:
	;
	v2790 = base.B2i32(v2612 != int32(0)) & v2611
	if v2651 != 0 {
		goto L798
	} else {
		goto L799
	}
L798:
	;
	v2792 = int32(9408)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2789)), 4, 2))) = uint16(v2792)
	v2796 = v2789 + int32(2)
	goto L800
L799:
	;
	v2796 = v2789
	goto L800
L800:
	;
	v2799 = base.B2i32(v2588 != int32(0)) & v2790
	v2802 = v2799 & int32(1)
	if v2802 != 0 {
		goto L801
	} else {
		goto L802
	}
L801:
	;
	v2804 = int32(2752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2796)), 4, 2))) = uint16(v2804)
	v2808 = v2796 + int32(2)
	goto L803
L802:
	;
	v2808 = v2796
	goto L803
L803:
	;
	goto L805
L804:
	;
	if v2802 != 0 {
		goto L807
	} else {
		goto L808
	}
L805:
	;
	if v2639&v2799 == int32(0) {
		v2819 = v2808
		goto L804
	} else {
		goto L806
	}
L806:
	;
	v2815 = int32(2496)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2808)), 4, 2))) = uint16(v2815)
	v2819 = v2808 + int32(2)
	goto L804
L807:
	;
	v2823 = int32(2240)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2819&int32(65535))), 4, 2))) = uint16(v2823)
	v2827 = v2819 + int32(2)
	goto L809
L808:
	;
	v2827 = v2819
	goto L809
L809:
	;
	v2831 = (v2676 | base.B2i32(v2584 != int32(0))) & v2790
	v2834 = v2831 & int32(1)
	if v2834 != 0 {
		goto L810
	} else {
		goto L811
	}
L810:
	;
	v2838 = int32(5312)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2827&int32(65535))), 4, 2))) = uint16(v2838)
	v2842 = v2827 + int32(2)
	goto L812
L811:
	;
	v2842 = v2827
	goto L812
L812:
	;
	goto L814
L813:
	;
	if v2834 != 0 {
		goto L816
	} else {
		goto L817
	}
L814:
	;
	if v2831&v2639 == int32(0) {
		v2855 = v2842
		goto L813
	} else {
		goto L815
	}
L815:
	;
	v2851 = int32(5056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2842&int32(65535))), 4, 2))) = uint16(v2851)
	v2855 = v2842 + int32(2)
	goto L813
L816:
	;
	v2859 = int32(4800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2855&int32(65535))), 4, 2))) = uint16(v2859)
	v2863 = v2855 + int32(2)
	goto L818
L817:
	;
	v2863 = v2855
	goto L818
L818:
	;
	if v2705 != 0 {
		goto L819
	} else {
		goto L820
	}
L819:
	;
	v2867 = int32(27392)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2863&int32(65535))), 4, 2))) = uint16(v2867)
	v2871 = v2863 + int32(2)
	goto L821
L820:
	;
	v2871 = v2863
	goto L821
L821:
	;
	if v2727 != 0 {
		goto L822
	} else {
		goto L823
	}
L822:
	;
	v2875 = int32(26368)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2871&int32(65535))), 4, 2))) = uint16(v2875)
	v2879 = v2871 + int32(2)
	goto L824
L823:
	;
	v2879 = v2871
	goto L824
L824:
	;
	v2883 = v2676 & (base.B2i32(v2580 != int32(0)) & v2790)
	v2886 = v2883 & int32(1)
	if v2886 != 0 {
		goto L825
	} else {
		goto L826
	}
L825:
	;
	v2890 = int32(14592)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2879&int32(65535))), 4, 2))) = uint16(v2890)
	v2894 = v2879 + int32(2)
	goto L827
L826:
	;
	v2894 = v2879
	goto L827
L827:
	;
	goto L829
L828:
	;
	if v2886 != 0 {
		goto L831
	} else {
		goto L832
	}
L829:
	;
	if v2883&v2639 == int32(0) {
		v2907 = v2894
		goto L828
	} else {
		goto L830
	}
L830:
	;
	v2903 = int32(13056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2894&int32(65535))), 4, 2))) = uint16(v2903)
	v2907 = v2894 + int32(2)
	goto L828
L831:
	;
	v2911 = int32(5632)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2907&int32(65535))), 4, 2))) = uint16(v2911)
	v2915 = v2907 + int32(2)
	goto L833
L832:
	;
	v2915 = v2907
	goto L833
L833:
	;
	if v2730 != 0 {
		goto L834
	} else {
		goto L835
	}
L834:
	;
	v2919 = int32(15616)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2915&int32(65535))), 4, 2))) = uint16(v2919)
	v2923 = v2915 + int32(2)
	goto L836
L835:
	;
	v2923 = v2915
	goto L836
L836:
	;
	if v2750 != 0 {
		goto L837
	} else {
		goto L838
	}
L837:
	;
	v2928 = int32(15360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2923&int32(65535))), 4, 2))) = uint16(v2928)
	v2932 = v2923 + int32(2)
	goto L839
L838:
	;
	v2932 = v2923
	goto L839
L839:
	;
	v2935 = int32(1) & (v2676 & v2790)
	goto L841
L840:
	;
	goto L844
L841:
	;
	if v2935 == int32(0) {
		v2947 = v2932
		goto L840
	} else {
		goto L842
	}
L842:
	;
	v2943 = int32(13568)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2932&int32(65535))), 4, 2))) = uint16(v2943)
	v2947 = v2932 + int32(2)
	goto L840
L843:
	;
	if v2651 != 0 {
		goto L846
	} else {
		goto L847
	}
L844:
	;
	if v2935&v2639 == int32(0) {
		v2960 = v2947
		goto L843
	} else {
		goto L845
	}
L845:
	;
	v2956 = int32(12032)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2947&int32(65535))), 4, 2))) = uint16(v2956)
	v2960 = v2947 + int32(2)
	goto L843
L846:
	;
	v2964 = int32(5324)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2960&int32(65535))), 4, 2))) = uint16(v2964)
	v2968 = v2960 + int32(2)
	goto L848
L847:
	;
	v2968 = v2960
	goto L848
L848:
	;
	if v2680 != 0 {
		goto L849
	} else {
		goto L850
	}
L849:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2968&int32(65535))), 4, 4))) = int32(365695948)
	v2976 = v2968 + int32(4)
	goto L851
L850:
	;
	v2976 = v2968
	goto L851
L851:
	;
	goto L853
L852:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565)), 0, 2))) = uint16(v2991)
	v2993 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565)), 2, 2))))
	if v2993 != 0 {
		goto L750
	} else {
		goto L855
	}
L853:
	;
	if int32(1)&v2676 == int32(0) {
		v2991 = v2976
		goto L852
	} else {
		goto L854
	}
L854:
	;
	v2987 = int32(2560)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565+v2976&int32(65535))), 4, 2))) = uint16(v2987)
	v2991 = v2976 + int32(2)
	goto L852
L855:
	;
	v2994 = int32(1800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565)), 312, 2))) = uint16(v2994)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565)), 304, 8))) = int64(216739047832617734)
	if v2615 != 0 {
		goto L856
	} else {
		goto L857
	}
L856:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565)), 322, 4))) = int32(151520264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565)), 314, 8))) = int64(722833272295917064)
	v3006 = int32(22)
	goto L858
L857:
	;
	v3006 = int32(10)
	goto L858
L858:
	;
	v3007 = v3006 + (v2565 + int32(304))
	v3008 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3007)), 8, 2))) = uint16(v3008)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3007)), 0, 8))) = int64(72903135676662022)
	v3013 = v3006 + int32(10)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2565)), 2, 2))) = uint16(v3013)
	goto L750
L859:
	;
	v3059 = v3044
	goto L861
L860:
	;
	v3059 = int32(0)
	goto L861
L861:
	;
	v3069 = v3059
	goto L6
}
func F_ProcessPeerCerts(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v512 int32
	_ = v512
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
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v698 int32
	_ = v698
	var v703 int32
	_ = v703
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v767 int32
	_ = v767
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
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
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v817 int32
	_ = v817
	var v820 int32
	_ = v820
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v827 int64
	_ = v827
	var v828 int64
	_ = v828
	var v832 int32
	_ = v832
	var v835 int32
	_ = v835
	var v839 int64
	_ = v839
	var v840 int64
	_ = v840
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v854 int32
	_ = v854
	var v856, v856__h uint64
	_, _ = v856, v856__h
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v914 int32
	_ = v914
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v925 int32
	_ = v925
	var v927 int32
	_ = v927
	var v930 int32
	_ = v930
	var v933 int32
	_ = v933
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v963 int32
	_ = v963
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v982 int32
	_ = v982
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v997 int32
	_ = v997
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1033 int32
	_ = v1033
	var v1042 int32
	_ = v1042
	var v1045 int32
	_ = v1045
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1062 int32
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1070 int32
	_ = v1070
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1089 int32
	_ = v1089
	var v1093 int32
	_ = v1093
	var v1095 int32
	_ = v1095
	var v1097 int32
	_ = v1097
	var v1101 int32
	_ = v1101
	var v1104 int32
	_ = v1104
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1111 int32
	_ = v1111
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1122 int32
	_ = v1122
	var v1125 int32
	_ = v1125
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1134 int32
	_ = v1134
	var v1138 int32
	_ = v1138
	var v1140 int32
	_ = v1140
	var v1141 int32
	_ = v1141
	var v1150 int32
	_ = v1150
	var v1153 int32
	_ = v1153
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1161 int32
	_ = v1161
	var v1163 int32
	_ = v1163
	var v1197 int32
	_ = v1197
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1216 int32
	_ = v1216
	var v1219 int32
	_ = v1219
	var v1221 int32
	_ = v1221
	var v1223 int32
	_ = v1223
	var v1244 int32
	_ = v1244
	var v1254 int32
	_ = v1254
	var v1257 int32
	_ = v1257
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1275 int32
	_ = v1275
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1288 int32
	_ = v1288
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1298 int32
	_ = v1298
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1311 int32
	_ = v1311
	var v1313 int32
	_ = v1313
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1338 int32
	_ = v1338
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1345 int32
	_ = v1345
	var v1347 int32
	_ = v1347
	var v1348 int32
	_ = v1348
	var v1350 int32
	_ = v1350
	var v1351 int32
	_ = v1351
	var v1353 int32
	_ = v1353
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1363 int32
	_ = v1363
	var v1370 int32
	_ = v1370
	var v1372 int32
	_ = v1372
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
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
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1405 int32
	_ = v1405
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1409 int32
	_ = v1409
	var v1410 int32
	_ = v1410
	var v1411 int32
	_ = v1411
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1417 int32
	_ = v1417
	var v1419 int32
	_ = v1419
	var v1421 int32
	_ = v1421
	var v1430 int32
	_ = v1430
	var v1439 int32
	_ = v1439
	var v1444 int32
	_ = v1444
	var v1459 int32
	_ = v1459
	var v1465 int32
	_ = v1465
	var v1466 int32
	_ = v1466
	var v1467 int32
	_ = v1467
	var v1471 int32
	_ = v1471
	var v1472 int32
	_ = v1472
	var v1473 int32
	_ = v1473
	var v1476 int32
	_ = v1476
	var v1479 int32
	_ = v1479
	var v1484 int32
	_ = v1484
	var v1485 int32
	_ = v1485
	var v1486 int32
	_ = v1486
	var v1487 int32
	_ = v1487
	var v1490 int32
	_ = v1490
	var v1495 int32
	_ = v1495
	var v1497 int32
	_ = v1497
	var v1502 int32
	_ = v1502
	var v1503 int32
	_ = v1503
	var v1507 int32
	_ = v1507
	var v1510 int32
	_ = v1510
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1519 int32
	_ = v1519
	var v1524 int32
	_ = v1524
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1528 int32
	_ = v1528
	var v1532 int32
	_ = v1532
	var v1533 int32
	_ = v1533
	var v1534 int32
	_ = v1534
	var v1536 int32
	_ = v1536
	var v1538 int32
	_ = v1538
	var v1539 int32
	_ = v1539
	var v1540 int32
	_ = v1540
	var v1541 int32
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1543 int32
	_ = v1543
	var v1545 int32
	_ = v1545
	var v1552 int32
	_ = v1552
	var v1571 int32
	_ = v1571
	var v1573 int32
	_ = v1573
	var v1574, v1574__h uint64
	_, _ = v1574, v1574__h
	var v1577 int32
	_ = v1577
	var v1578, v1578__h uint64
	_, _ = v1578, v1578__h
	var v1586 int32
	_ = v1586
	var v1589 int32
	_ = v1589
	var v1591 int32
	_ = v1591
	var v1593 int32
	_ = v1593
	var v1596 int32
	_ = v1596
	var v1597 int32
	_ = v1597
	var v1599 int32
	_ = v1599
	var v1602 int32
	_ = v1602
	var v1605 int32
	_ = v1605
	var v1607 int32
	_ = v1607
	var v1609 int32
	_ = v1609
	var v1615 int32
	_ = v1615
	var v1618 int32
	_ = v1618
	var v1619 int32
	_ = v1619
	var v1622 int32
	_ = v1622
	var v1627 int32
	_ = v1627
	var v1630 int32
	_ = v1630
	var v1635 int32
	_ = v1635
	var v1644 int32
	_ = v1644
	var v1651 int32
	_ = v1651
	var v1653 int32
	_ = v1653
	var v1654 int32
	_ = v1654
	var v1659 int32
	_ = v1659
	var v1663 int32
	_ = v1663
	var v1664 int32
	_ = v1664
	var v1666 int32
	_ = v1666
	var v1670 int32
	_ = v1670
	var v1671 int32
	_ = v1671
	var v1672 int32
	_ = v1672
	var v1673 int32
	_ = v1673
	var v1676 int32
	_ = v1676
	var v1677 int32
	_ = v1677
	var v1679 int32
	_ = v1679
	var v1682 int32
	_ = v1682
	var v1683 int32
	_ = v1683
	var v1690 int32
	_ = v1690
	var v1691 int32
	_ = v1691
	var v1694 int32
	_ = v1694
	var v1695 int32
	_ = v1695
	var v1696 int32
	_ = v1696
	var v1699 int32
	_ = v1699
	var v1715 int32
	_ = v1715
	var v1717 int32
	_ = v1717
	var v1722 int32
	_ = v1722
	var v1724 int32
	_ = v1724
	var v1725 int32
	_ = v1725
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1730 int32
	_ = v1730
	var v1733 int32
	_ = v1733
	var v1734 int32
	_ = v1734
	var v1736 int32
	_ = v1736
	var v1737 int32
	_ = v1737
	var v1743 int32
	_ = v1743
	var v1746 int32
	_ = v1746
	var v1757 int32
	_ = v1757
	var v1762 int32
	_ = v1762
	var v1766 int32
	_ = v1766
	var v1773 int32
	_ = v1773
	var v1780 int32
	_ = v1780
	var v1782 int32
	_ = v1782
	var v1785 int32
	_ = v1785
	var v1786 int32
	_ = v1786
	var v1790 int32
	_ = v1790
	var v1791 int32
	_ = v1791
	var v1793 int32
	_ = v1793
	var v1795 int32
	_ = v1795
	var v1798 int32
	_ = v1798
	var v1800 int32
	_ = v1800
	var v1806 int32
	_ = v1806
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 + int32(-64)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v5)
	v20, v20__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v14, int32(24), v20, v20__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = int64(0)
	base.Simd_p_v128_store(m, v14, int32(40), v20, v20__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v5
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v32
	if l0 == v5 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(0)
	v1780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	if v1780 != 0 {
		goto L627
	} else {
		goto L628
	}
L2:
	;
	v1762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v1762 == int32(0) {
		v1773 = v1757
		goto L1
	} else {
		goto L625
	}
L3:
	;
	v66 = int32(0)
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))))
	switch v68 {
	case 0:
		goto L25
	case 1:
		goto L26
	case 2, 3:
		v1644 = v5
		goto L24
	case 4:
		v1659 = v5
		v1663 = v66
		v1664 = v66
		goto L23
	case 5:
		v1743 = v5
		v1746 = v32
		goto L22
	default:
		v1757 = int32(-301)
		goto L2
	}
L4:
	;
	if v39 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v39 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 904, 4)))
	v39 = v38
	goto L4
L8:
	;
	if v44 == int32(0) {
		goto L3
	} else {
		goto L12
	}
L9:
	;
	v44 = int32(0)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v44 = v43
	goto L8
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v47 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v55 = v47
	goto L15
L14:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 328, 4)))
	if v49 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v56 = F_wolfSSL_X509_STORE_set_flags(m, v55, v44)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v52 = v49
	goto L18
L17:
	;
	v52 = v48 + int32(276)
	goto L18
L18:
	;
	v55 = v52
	goto L15
L19:
	;
	return int32(0)
L20:
	;
	if v56 == int32(1) {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v1757 = int32(0)
	goto L2
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1746
	v1757 = v1743
	goto L2
L23:
	;
	v1666 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 846, 1))))
	if v1659 <= v1666+int32(1) {
		goto L583
	} else {
		goto L584
	}
L24:
	;
	v1651 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v1651)
	v1653 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 57, 1))))
	v1654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4)))
	v1659 = v1653
	v1663 = v1644
	v1664 = v1654
	goto L23
L25:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v71&int32(2097152) == int32(0) {
		v107 = v32
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v69 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v69)
	v1644 = v5
	goto L24
L27:
	;
	v111 = F_wolfSSL_Malloc(m, int32(72))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L19
	} else {
		goto L42
	}
L28:
	;
	v76 = int32(-328)
	if l3 == int32(0) {
		v1757 = v76
		goto L2
	} else {
		goto L29
	}
L29:
	;
	v80 = v32 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v80
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v32)), 0, 1))))
	if base.Ui32(l3) <= base.Ui32(v83) {
		v1757 = v76
		goto L2
	} else {
		goto L30
	}
L30:
	;
	v85 = int32(-420)
	v89 = int32(base.Ui32(v71)>>(uint(int32(8))%32)) & int32(3)
	if v83 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v93 = base.B2i32(v89 == int32(1))
	goto L33
L32:
	;
	v93 = int32(0)
	goto L33
L33:
	;
	if v93 != 0 {
		v1757 = v85
		goto L2
	} else {
		goto L34
	}
L34:
	;
	if v89 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if v83 != 0 {
		v1757 = v85
		goto L2
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v99 = v83 + v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v99
	v102 = F_wolfSSL_Malloc(m, int32(72))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L19
	} else {
		goto L40
	}
L38:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
	if v96 == int32(16) {
		v1757 = v85
		goto L2
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v102
	if v102 != 0 {
		v107 = v99
		goto L27
	} else {
		goto L41
	}
L41:
	;
	v1757 = int32(-125)
	goto L2
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v111
	if v111 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v1773 = int32(-125)
	goto L1
L44:
	;
	goto L45
L45:
	;
	base.MemoryFill(m, v111, int32(0), int32(72))
	v121 = v107 + int32(3)
	v122 = v121 - v32
	if base.Ui32(l3) < base.Ui32(v122) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v1757 = int32(-328)
	goto L2
L47:
	;
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v121
	v126 = l1 + v107
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 1, 1))))
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 2, 1))))
	v135 = v127<<(uint(int32(8))%32) | v130<<(uint(int32(16))%32) | v134
	if base.Ui32(int32(18462)) < base.Ui32(v135) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v1757 = int32(-328)
	goto L2
L50:
	;
	goto L51
L51:
	;
	if l3 != v135+v122 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v1757 = int32(-328)
	goto L2
L53:
	;
	goto L54
L54:
	;
	v142 = int32(0)
	if v135 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	v336 = v334 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))) = uint8(v336)
	v339 = F_wolfSSL_Malloc(m, int32(1420))
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L19
	} else {
		goto L104
	}
L56:
	;
	v148 = v121
	v150 = v142
	v151 = v135
	v152 = v142
	goto L59
L57:
	;
	v280 = v142
	v282 = v142
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v282
	if v282 != 0 {
		v329 = v280
		v331 = v282
		goto L55
	} else {
		goto L89
	}
L59:
	;
	if int32(9) <= v152 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v280 = v266
	v282 = v272
	goto L58
L61:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4)))
	if v157 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	v167 = v148 + int32(3)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	v169 = v167 - v168
	if base.Ui32(l3) < base.Ui32(v169) {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4))) = int32(22)
	goto L66
L65:
	;
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v152
	v329 = int32(-368)
	v331 = v152
	goto L55
L67:
	;
	v1757 = int32(-328)
	goto L2
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v167
	v173 = l1 + v148
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 1, 1))))
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 2, 1))))
	v182 = v174<<(uint(int32(8))%32) | v177<<(uint(int32(16))%32) | v181
	if base.Ui32(l3) < base.Ui32(v169+v182) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v1757 = int32(-328)
	goto L2
L71:
	;
	goto L72
L72:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v187 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+v152<<(uint(v187)%32))), 4, 4))) = v182
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v192<<(uint(v187)%32))), 0, 4))) = l1 + v196
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	v200 = v199 + v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v200
	v204 = v151 - v182 - v187
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v205&int32(32) == int32(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v272 = v268 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v272
	if v267 != 0 {
		v148 = v265
		v150 = v266
		v151 = v267
		v152 = v272
		goto L59
	} else {
		goto L88
	}
L74:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v265 = v200
	v266 = v150
	v267 = v204
	v268 = v210
	goto L73
L75:
	;
	goto L76
L76:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	if v211 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v1757 = int32(-328)
	goto L2
L78:
	;
	goto L79
L79:
	;
	v216 = v200 + int32(2)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	v218 = v216 - v217
	if base.Ui32(l3) < base.Ui32(v218) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v1757 = int32(-328)
	goto L2
L81:
	;
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v216
	v222 = l1 + v200
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))))
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(1))), 0, 1))))
	v229 = v223<<(uint(int32(8))%32) | v228
	if base.Ui32(l3) < base.Ui32(v218+v229) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v1757 = int32(-328)
	goto L2
L84:
	;
	goto L85
L85:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v234 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v233<<(uint(v234)%32))), 4, 4))) = v229
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+v239<<(uint(v234)%32))), 0, 4))) = l1 + v243
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	v247 = v246 + v229
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v247
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v253 = v249 + v250<<(uint(v234)%32)
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	v255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 4, 2))))
	v258 = F_TLSX_Parse(m, l0, v254, v255, int32(11), int32(0))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L19
	} else {
		goto L86
	}
L86:
	;
	if v258 < int32(0) {
		v1757 = v258
		goto L2
	} else {
		goto L87
	}
L87:
	;
	v265 = v247
	v266 = v258
	v267 = v204 - v229 - int32(2)
	v268 = v250
	goto L73
L88:
	;
	goto L60
L89:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v290 = v288 & int32(768)
	if v290 != int32(256) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	if v290 != 0 {
		v329 = v280
		v331 = v282
		goto L55
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v312 != int32(3) {
		v329 = v280
		v331 = v282
		goto L55
	} else {
		goto L101
	}
L93:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 810, 1))))
	if v293&int32(16) == int32(0) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	if v288&int32(4096) == int32(0) {
		v329 = v280
		v331 = v282
		goto L55
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v308 = int32(-345)
	F_DoCertFatalAlert(m, l0, v308)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L19
	} else {
		goto L100
	}
L97:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v302 != int32(3) {
		v329 = v280
		v331 = v282
		goto L55
	} else {
		goto L98
	}
L98:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v305) < base.Ui32(int32(3)) {
		v329 = v280
		v331 = v282
		goto L55
	} else {
		goto L99
	}
L99:
	;
	goto L96
L100:
	;
	v329 = v308
	v331 = v282
	goto L55
L101:
	;
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v315) < base.Ui32(int32(3)) {
		v329 = v280
		v331 = v282
		goto L55
	} else {
		goto L102
	}
L102:
	;
	v320 = F_SendAlert(m, l0, int32(2), int32(50))
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L19
	} else {
		goto L103
	}
L103:
	;
	v329 = int32(-345)
	v331 = v282
	goto L55
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v339
	if v339 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v1757 = int32(-125)
	goto L2
L106:
	;
	goto L107
L107:
	;
	v345 = int32(0)
	base.MemoryFill(m, v339, v345, int32(1420))
	v348 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v348)
	if v345 < v331 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v693 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v693)
	if v690 <= int32(0) {
		goto L222
	} else {
		goto L223
	}
L109:
	;
	v354 = int32(0)
	v360 = F_ProcessPeerCertParse(m, l0, v12+int32(-48), v354, v354, v12+int32(-52), v12+int32(-56))
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L19
	} else {
		goto L112
	}
L110:
	;
	v677 = v329
	v679 = v331
	goto L111
L111:
	;
	if v677 != 0 {
		v1757 = v677
		goto L2
	} else {
		goto L221
	}
L112:
	;
	if v360 != 0 {
		v1757 = v360
		goto L2
	} else {
		goto L113
	}
L113:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	if v363 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	F_FreeDecodedCert(m, v362)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L19
	} else {
		goto L120
	}
L115:
	;
	if v362 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v374 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 57, 1))) = uint8(v374)
	goto L114
L117:
	;
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	if v366&int32(4) == int32(0) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 1318, 1))))
	if v371&int32(2) != 0 {
		goto L114
	} else {
		goto L119
	}
L119:
	;
	goto L116
L120:
	;
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	v380 = v378 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))) = uint8(v380)
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	if v382 < int32(2) {
		v690 = v382
		goto L108
	} else {
		goto L121
	}
L121:
	;
	v393 = v382
	goto L122
L122:
	;
	v396 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4))) = v393 - v396
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v413 = F_ProcessPeerCertParse(m, l0, v12+int32(-48), int32(42), int32(base.Ui32(v402^int32(-1))>>(uint(int32(11))%32))&v396, v12+int32(-52), v12+int32(-56))
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L19
	} else {
		goto L128
	}
L123:
	;
	v677 = v656
	v679 = v667
	goto L111
L124:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v551 != 0 {
		goto L173
	} else {
		goto L174
	}
L125:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v488 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L126:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4)))
	if v476 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L127:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v429&int32(8) != 0 {
		goto L133
	} else {
		goto L134
	}
L128:
	;
	if v413 == int32(-366) {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	if v413 == int32(0) {
		goto L127
	} else {
		goto L130
	}
L130:
	;
	v420 = v413 + int32(140)
	if base.Ui32(int32(15)) < base.Ui32(v420) {
		v474 = v413
		goto L126
	} else {
		goto L131
	}
L131:
	;
	if int32(1)<<(uint(v420)%32)&int32(33025) == int32(0) {
		v474 = v413
		goto L126
	} else {
		goto L132
	}
L132:
	;
	v1757 = v413
	goto L2
L133:
	;
	v486 = int32(0)
	goto L125
L134:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 28, 4)))
	switch v433 - int32(2025223203) {
	case 0, 5:
		goto L137
	case 1, 2, 3, 4:
		goto L135
	default:
		goto L138
	}
L135:
	;
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 1316, 1))))
	if v458&int32(16) == int32(0) {
		goto L133
	} else {
		goto L146
	}
L136:
	;
	v450 = int32(-410)
	v451 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 2))))
	if v451 < int32(0) {
		v474 = v450
		goto L126
	} else {
		goto L144
	}
L137:
	;
	v444 = int32(-409)
	v445 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 842, 2))))
	if v445 < int32(0) {
		v474 = v444
		goto L126
	} else {
		goto L142
	}
L138:
	;
	if v433 == int32(826901527) {
		goto L136
	} else {
		goto L139
	}
L139:
	;
	if v433 != int32(2140104148) {
		goto L135
	} else {
		goto L140
	}
L140:
	;
	v441 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 2))))
	if base.Ui32(v441) <= base.Ui32(int32(32)) {
		goto L135
	} else {
		goto L141
	}
L141:
	;
	v474 = int32(-410)
	goto L126
L142:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 4, 4)))
	if base.Ui32(v448) < base.Ui32(v445) {
		v474 = v444
		goto L126
	} else {
		goto L143
	}
L143:
	;
	goto L135
L144:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 4, 4)))
	if base.Ui32(v454) < base.Ui32(v451) {
		v474 = v450
		goto L126
	} else {
		goto L145
	}
L145:
	;
	goto L135
L146:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4)))
	v464 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 57, 1))))
	if v463 <= v464 {
		goto L133
	} else {
		goto L147
	}
L147:
	;
	v467 = v463 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 57, 1))) = uint8(v467)
	goto L133
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4))) = int32(24)
	goto L150
L149:
	;
	goto L150
L150:
	;
	if v474 == int32(0) {
		v486 = v474
		goto L125
	} else {
		goto L151
	}
L151:
	;
	if v474 != int32(-366) {
		v549 = v474
		goto L124
	} else {
		goto L152
	}
L152:
	;
	v486 = v474
	goto L125
L153:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	v540 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 1))))
	if v539 <= v540+int32(1) {
		v549 = int32(0)
		goto L124
	} else {
		goto L170
	}
L154:
	;
	if v486 != 0 {
		v549 = v486
		goto L124
	} else {
		goto L169
	}
L155:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 48, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v517 = F_CheckCertCRL(m, v515, v516)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L19
	} else {
		goto L164
	}
L156:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 328, 4)))
	if v492 != 0 {
		goto L159
	} else {
		goto L160
	}
L157:
	;
	goto L158
L158:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 4, 4)))
	v505 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 116, 1))))
	v506 = int32(3)
	if v505&v506 != v506 {
		goto L154
	} else {
		goto L163
	}
L159:
	;
	v497 = v492 + int32(4)
	goto L161
L160:
	;
	v497 = v491 + int32(104)
	goto L161
L161:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4)))
	v499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 116, 1))))
	v500 = int32(3)
	if v499&v500 == v500 {
		v512 = v497
		goto L155
	} else {
		goto L162
	}
L162:
	;
	goto L154
L163:
	;
	v512 = v488 + int32(4)
	goto L155
L164:
	;
	if v517 != 0 {
		v549 = v517
		goto L124
	} else {
		goto L165
	}
L165:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	if v519 != v520-int32(1) {
		goto L153
	} else {
		goto L166
	}
L166:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v525 = F_ProcessPeerCertsChainCRLCheck(m, l0, v524)
	mBase = m.M
	v526 = m.ExcPending
	if v526 != 0 {
		goto L19
	} else {
		goto L167
	}
L167:
	;
	if v525 == int32(0) {
		goto L153
	} else {
		goto L168
	}
L168:
	;
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	v531 = v529 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))) = uint8(v531)
	v549 = v525
	goto L124
L169:
	;
	goto L153
L170:
	;
	v544 = int32(-368)
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4)))
	if v545 != 0 {
		v549 = v544
		goto L124
	} else {
		goto L171
	}
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4))) = int32(22)
	v549 = v544
	goto L124
L172:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
	v566 = F_DoVerifyCallback(m, v563, l0, v549, v12+int32(-48))
	mBase = m.M
	v567 = m.ExcPending
	if v567 != 0 {
		goto L19
	} else {
		goto L179
	}
L173:
	;
	v562 = v551 + int32(4)
	goto L172
L174:
	;
	goto L175
L175:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 328, 4)))
	if v555 != 0 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v562 = v555 + int32(4)
	goto L172
L177:
	;
	goto L178
L178:
	;
	v562 = v554 + int32(104)
	goto L172
L179:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v568&int32(2048) != 0 {
		goto L186
	} else {
		goto L187
	}
L180:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	F_FreeDecodedCert(m, v658)
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L19
	} else {
		goto L219
	}
L181:
	;
	if v644&int32(2048) == int32(0) {
		goto L212
	} else {
		goto L213
	}
L182:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = int32(0)
	v600 = v593 + v592<<(uint(int32(3))%32)
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 4, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v604 = F_AllocDer(m, v12+int32(-60), v601, int32(6), v603)
	mBase = m.M
	v605 = m.ExcPending
	if v605 != 0 {
		goto L19
	} else {
		goto L195
	}
L183:
	;
	v589 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v589
	v656 = v589
	goto L180
L184:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v581 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 1316, 1))))
	if v581&int32(16) == int32(0) {
		goto L183
	} else {
		goto L193
	}
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v566
	v642 = v566
	v644 = v568
	goto L181
L186:
	;
	if base.Ui32(v566+int32(362)) < base.Ui32(int32(2)) {
		goto L183
	} else {
		goto L189
	}
L187:
	;
	goto L188
L188:
	;
	if v566 == int32(0) {
		goto L184
	} else {
		goto L192
	}
L189:
	;
	if v566 == int32(-179) {
		goto L183
	} else {
		goto L190
	}
L190:
	;
	if v566 != 0 {
		goto L185
	} else {
		goto L191
	}
L191:
	;
	goto L183
L192:
	;
	goto L185
L193:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	if v586 == int32(0) {
		goto L182
	} else {
		goto L194
	}
L194:
	;
	goto L183
L195:
	;
	if v604 < int32(0) {
		v1757 = v604
		goto L2
	} else {
		goto L196
	}
L196:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 4, 4)))
	if v608 != 0 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 4)))
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 0, 4)))
	base.MemoryCopy(m, v610, v611, v608)
	goto L199
L198:
	;
	goto L199
L199:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v614 != 0 {
		goto L201
	} else {
		goto L202
	}
L200:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 0, 4)))
	v632 = F_AddCA(m, v627, v12+int32(-60), int32(2), int32(0))
	mBase = m.M
	v633 = m.ExcPending
	if v633 != 0 {
		goto L19
	} else {
		goto L207
	}
L201:
	;
	v626 = v614 + int32(4)
	goto L200
L202:
	;
	goto L203
L203:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 328, 4)))
	if v618 != 0 {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v623 = v618 + int32(4)
	goto L206
L205:
	;
	v623 = v617 + int32(104)
	goto L206
L206:
	;
	v626 = v623
	goto L200
L207:
	;
	if v632 != int32(1) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v637 = v632
	goto L210
L209:
	;
	v637 = int32(0)
	goto L210
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v637
	if v637 == int32(0) {
		v656 = int32(0)
		goto L180
	} else {
		goto L211
	}
L211:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v642 = v632
	v644 = v641
	goto L181
L212:
	;
	F_DoCertFatalAlert(m, l0, v642)
	mBase = m.M
	v650 = m.ExcPending
	if v650 != 0 {
		goto L19
	} else {
		goto L215
	}
L213:
	;
	goto L214
L214:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4)))
	if v652 != 0 {
		goto L216
	} else {
		goto L217
	}
L215:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = v642
	v1757 = v642
	goto L2
L216:
	;
	v656 = v642
	goto L180
L217:
	;
	goto L218
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = v642
	v656 = int32(0)
	goto L180
L219:
	;
	v661 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	v663 = v661 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))) = uint8(v663)
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	v667 = v665 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v667
	if int32(2) < v665 {
		v393 = v667
		goto L122
	} else {
		goto L220
	}
L220:
	;
	goto L123
L221:
	;
	v690 = v679
	goto L108
L222:
	;
	v1644 = int32(0)
	goto L24
L223:
	;
	goto L224
L224:
	;
	v698 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4))) = v698
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v714 = F_ProcessPeerCertParse(m, l0, v12+int32(-48), v698, int32(base.Ui32(v703^int32(-1))>>(uint(int32(11))%32))&int32(1), v12+int32(-52), v12+int32(-56))
	mBase = m.M
	v715 = m.ExcPending
	if v715 != 0 {
		goto L19
	} else {
		goto L228
	}
L225:
	;
	v802 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	if v802&int32(1) != 0 {
		v865 = v802
		v866 = v800
		goto L266
	} else {
		goto L267
	}
L226:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4)))
	if v759 == int32(0) {
		goto L245
	} else {
		goto L246
	}
L227:
	;
	F_DoCertFatalAlert(m, l0, v714)
	mBase = m.M
	v749 = m.ExcPending
	if v749 != 0 {
		goto L19
	} else {
		goto L241
	}
L228:
	;
	v717 = v714 + int32(140)
	if int32(1)<<(uint(v717)%32)&int32(33025) != 0 {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v725 = base.B2i32(base.Ui32(v717) <= base.Ui32(int32(15)))
	goto L231
L230:
	;
	v725 = int32(0)
	goto L231
L231:
	;
	if v725 != 0 {
		goto L227
	} else {
		goto L232
	}
L232:
	;
	if v714 == int32(-173) {
		goto L227
	} else {
		goto L233
	}
L233:
	;
	if v714 != 0 {
		goto L226
	} else {
		goto L234
	}
L234:
	;
	v728 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v728&int32(3) != 0 {
		goto L235
	} else {
		goto L236
	}
L235:
	;
	v737 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	if v737&int32(2) != 0 {
		goto L238
	} else {
		goto L239
	}
L236:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 40, 4)))
	if v732 == int32(2) {
		goto L235
	} else {
		goto L237
	}
L237:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = int32(-141)
	goto L235
L238:
	;
	v741 = v737 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))) = uint8(v741)
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4)))
	v800 = v743
	goto L225
L239:
	;
	goto L240
L240:
	;
	v745 = v737 & int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))) = uint8(v745)
	v800 = int32(0)
	goto L225
L241:
	;
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4)))
	if v750 == int32(0) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4))) = int32(28)
	goto L244
L243:
	;
	goto L244
L244:
	;
	v755 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	v757 = v755 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))) = uint8(v757)
	v800 = v714
	goto L225
L245:
	;
	if v714 == int32(-151) {
		goto L248
	} else {
		goto L249
	}
L246:
	;
	goto L247
L247:
	;
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v772 != 0 {
		goto L255
	} else {
		goto L256
	}
L248:
	;
	v767 = int32(10)
	goto L250
L249:
	;
	v767 = int32(21)
	goto L250
L250:
	;
	if v714 == int32(-150) {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	v770 = int32(9)
	goto L253
L252:
	;
	v770 = v767
	goto L253
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4))) = v770
	goto L247
L254:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 0, 4)))
	v787 = F_DoVerifyCallback(m, v784, l0, v714, v12+int32(-48))
	mBase = m.M
	v788 = m.ExcPending
	if v788 != 0 {
		goto L19
	} else {
		goto L261
	}
L255:
	;
	v783 = v772 + int32(4)
	goto L254
L256:
	;
	goto L257
L257:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 328, 4)))
	if v776 != 0 {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	v783 = v776 + int32(4)
	goto L254
L259:
	;
	goto L260
L260:
	;
	v783 = v775 + int32(104)
	goto L254
L261:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4))) = v787
	if v787 == int32(0) {
		goto L262
	} else {
		goto L263
	}
L262:
	;
	v800 = int32(0)
	goto L225
L263:
	;
	goto L264
L264:
	;
	v793 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	v795 = v793 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))) = uint8(v795)
	F_DoCertFatalAlert(m, l0, v787)
	mBase = m.M
	v798 = m.ExcPending
	if v798 != 0 {
		goto L19
	} else {
		goto L265
	}
L265:
	;
	v800 = v787
	goto L225
L266:
	;
	if v866 != 0 {
		goto L280
	} else {
		goto L281
	}
L267:
	;
	v805 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v805 == int32(3) {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v808 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(int32(3)) < base.Ui32(v808) {
		v865 = v802
		v866 = v800
		goto L266
	} else {
		goto L271
	}
L269:
	;
	goto L270
L270:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v811 == int32(0) {
		v865 = v802
		v866 = v800
		goto L266
	} else {
		goto L272
	}
L271:
	;
	goto L270
L272:
	;
	v814 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 1))))
	if v814 == int32(0) {
		v865 = v802
		v866 = v800
		goto L266
	} else {
		goto L273
	}
L273:
	;
	v817 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v817 == int32(0) {
		v849 = v802
		v850 = v800
		goto L274
	} else {
		goto L275
	}
L274:
	;
	if v849&int32(1) != 0 {
		v865 = v849
		v866 = v850
		goto L266
	} else {
		goto L279
	}
L275:
	;
	v820 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))))
	if v820 == int32(0) {
		v849 = v802
		v850 = v800
		goto L274
	} else {
		goto L276
	}
L276:
	;
	v823 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 32, 1))))
	if v823 == int32(0) {
		v849 = v802
		v850 = v800
		goto L274
	} else {
		goto L277
	}
L277:
	;
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v827 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 64, 8)))
	v828 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 33, 8)))
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826+int32(80))), 0, 4)))
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811+int32(49))), 0, 4)))
	v839 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 72, 8)))
	v840 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 41, 8)))
	if v827^v828|base.I64_extend_i32_u(v832^v835)|(v839^v840) == int64(0) {
		v849 = v802
		v850 = v800
		goto L274
	} else {
		goto L278
	}
L278:
	;
	v846 = v802 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))) = uint8(v846)
	v849 = v846
	v850 = int32(-391)
	goto L274
L279:
	;
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	base.Simd_p_fx625(m, v854, v811)
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 49, 4))) = v859
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	v862 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 32, 1))) = uint8(v862)
	v864 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	v865 = v864
	v866 = v850
	goto L266
L280:
	;
	v872 = v865 & int32(1)
	goto L282
L281:
	;
	v872 = int32(0)
	goto L282
L282:
	;
	if v872 != 0 {
		v1757 = v866
		goto L2
	} else {
		goto L283
	}
L283:
	;
	v873 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v873)
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	if v875 <= int32(0) {
		goto L285
	} else {
		goto L286
	}
L284:
	;
	v1635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	if v1635&int32(1) == int32(0) {
		v1644 = v1630
		goto L24
	} else {
		goto L580
	}
L285:
	;
	v1630 = v866
	goto L284
L286:
	;
	goto L287
L287:
	;
	if v865&int32(1) != 0 {
		v980 = v866
		goto L288
	} else {
		goto L289
	}
L288:
	;
	v982 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	if v982&int32(1) != 0 {
		goto L334
	} else {
		goto L335
	}
L289:
	;
	if v866 != 0 {
		v980 = v866
		goto L288
	} else {
		goto L290
	}
L290:
	;
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v880 == int32(0) {
		goto L295
	} else {
		goto L296
	}
L291:
	;
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v933 == int32(0) {
		goto L313
	} else {
		goto L314
	}
L292:
	;
	v914 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	v916 = v914 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))) = uint8(v916)
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4)))
	if v918 == int32(0) {
		goto L305
	} else {
		goto L306
	}
L293:
	;
	v930 = int32(0)
	goto L291
L294:
	;
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 0, 4)))
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 48, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v908 = F_CheckCertCRL(m, v906, v907)
	mBase = m.M
	v909 = m.ExcPending
	if v909 != 0 {
		goto L19
	} else {
		goto L303
	}
L295:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 328, 4)))
	if v884 != 0 {
		goto L298
	} else {
		goto L299
	}
L296:
	;
	goto L297
L297:
	;
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 4, 4)))
	v896 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895)), 116, 1))))
	if v896&int32(1) == int32(0) {
		goto L293
	} else {
		goto L302
	}
L298:
	;
	v889 = v884 + int32(4)
	goto L300
L299:
	;
	v889 = v883 + int32(104)
	goto L300
L300:
	;
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 0, 4)))
	v891 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 116, 1))))
	if v891&int32(1) != 0 {
		v903 = v889
		goto L294
	} else {
		goto L301
	}
L301:
	;
	v930 = int32(0)
	goto L291
L302:
	;
	v903 = v880 + int32(4)
	goto L294
L303:
	;
	if v908 != 0 {
		goto L292
	} else {
		goto L304
	}
L304:
	;
	goto L293
L305:
	;
	if v908 == int32(-361) {
		goto L308
	} else {
		goto L309
	}
L306:
	;
	goto L307
L307:
	;
	v927 = int32(-366)
	if v908 != v927 {
		v980 = v908
		goto L288
	} else {
		goto L311
	}
L308:
	;
	v925 = int32(23)
	goto L310
L309:
	;
	v925 = int32(28)
	goto L310
L310:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4))) = v925
	goto L307
L311:
	;
	v930 = v927
	goto L291
L312:
	;
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956)), 0, 4)))
	v958 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 116, 1))))
	if v958&int32(2) == int32(0) {
		goto L323
	} else {
		goto L324
	}
L313:
	;
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 328, 4)))
	if v937 != 0 {
		goto L316
	} else {
		goto L317
	}
L314:
	;
	goto L315
L315:
	;
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v933)), 4, 4)))
	v948 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 116, 1))))
	if v948&int32(1) == int32(0) {
		goto L320
	} else {
		goto L321
	}
L316:
	;
	v942 = v937 + int32(4)
	goto L318
L317:
	;
	v942 = v936 + int32(104)
	goto L318
L318:
	;
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 0, 4)))
	v944 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 116, 1))))
	if v944&int32(1) != 0 {
		v956 = v942
		goto L312
	} else {
		goto L319
	}
L319:
	;
	v980 = v930
	goto L288
L320:
	;
	v980 = v930
	goto L288
L321:
	;
	goto L322
L322:
	;
	v956 = v933 + int32(4)
	goto L312
L323:
	;
	v980 = v930
	goto L288
L324:
	;
	goto L325
L325:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	if v963 != int32(1) {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v980 = v930
	goto L288
L327:
	;
	goto L328
L328:
	;
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 1248, 4)))
	if v967 == int32(0) {
		v980 = v930
		goto L288
	} else {
		goto L329
	}
L329:
	;
	v970 = F_ProcessPeerCertsChainCRLCheck(m, l0, v966)
	mBase = m.M
	v971 = m.ExcPending
	if v971 != 0 {
		goto L19
	} else {
		goto L330
	}
L330:
	;
	if v970 == int32(0) {
		goto L331
	} else {
		goto L332
	}
L331:
	;
	v980 = int32(0)
	goto L288
L332:
	;
	goto L333
L333:
	;
	v975 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	v977 = v975 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))) = uint8(v977)
	v980 = v970
	goto L288
L334:
	;
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 1316, 4)))
	if v1028&int32(67108992) == int32(128) {
		goto L341
	} else {
		goto L342
	}
L335:
	;
	v986 = l0 + int32(1056)
	F_FreeX509(m, v986)
	mBase = m.M
	v988 = m.ExcPending
	if v988 != 0 {
		goto L19
	} else {
		goto L336
	}
L336:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v990 = int32(0)
	base.MemoryFill(m, v986, v990, int32(3420))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4))) = v989
	v997 = int32(1280)
	base.MemoryFill(m, l0+int32(1816), v990, v997)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3096, 4))) = v989
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1808, 4))) = l0 + int32(1820)
	base.MemoryFill(m, l0+int32(3108), v990, v997)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4388, 4))) = v989
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3100, 4))) = l0 + int32(3112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1220))), 0, 4))) = int32(1)
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v1017 = F_CopyDecodedToX509(m, v986, v1016)
	mBase = m.M
	v1018 = m.ExcPending
	if v1018 != 0 {
		goto L19
	} else {
		goto L337
	}
L337:
	;
	if v1017 != int32(-125) {
		goto L334
	} else {
		goto L338
	}
L338:
	;
	v1021 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	v1023 = v1021 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))) = uint8(v1023)
	goto L334
L339:
	;
	if v1028&int32(134217984) == int32(256) {
		goto L358
	} else {
		goto L359
	}
L340:
	;
	v1042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 509, 1))))
	if v1042 == int32(1) {
		goto L347
	} else {
		goto L348
	}
L341:
	;
	v1033 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v1033&int32(8) == int32(0) {
		goto L340
	} else {
		goto L344
	}
L342:
	;
	goto L343
L343:
	;
	if v1028&int32(128) == int32(0) {
		v1063 = v980
		goto L339
	} else {
		goto L345
	}
L344:
	;
	v1063 = v980
	goto L339
L345:
	;
	goto L340
L346:
	;
	v1060 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 1010, 2))))
	if v1060&v1059 != 0 {
		goto L353
	} else {
		goto L354
	}
L347:
	;
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v1045&int32(768) != int32(256) {
		v1063 = v980
		goto L339
	} else {
		goto L350
	}
L348:
	;
	goto L349
L349:
	;
	v1052 = int32(-383)
	v1053 = int32(128)
	v1054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 510, 1))))
	switch v1054 - int32(1) {
	case 0:
		v1058 = v1052
		v1059 = v1053
		goto L346
	default:
		v1063 = v980
		goto L339
	case 2:
		goto L351
	}
L350:
	;
	v1058 = int32(-385)
	v1059 = int32(32)
	goto L346
L351:
	;
	v1057 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 513, 1))))
	if v1057 != 0 {
		v1063 = v980
		goto L339
	} else {
		goto L352
	}
L352:
	;
	v1058 = v1052
	v1059 = v1053
	goto L346
L353:
	;
	v1062 = v980
	goto L355
L354:
	;
	v1062 = v1058
	goto L355
L355:
	;
	v1063 = v1062
	goto L339
L356:
	;
	v1097 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	if v1097&int32(1) != 0 {
		goto L372
	} else {
		goto L373
	}
L357:
	;
	v1081 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 1012, 1))))
	if v1080&int32(768) == int32(256) {
		goto L363
	} else {
		goto L364
	}
L358:
	;
	v1070 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v1070&int32(2048) == int32(0) {
		v1080 = v1070
		goto L357
	} else {
		goto L361
	}
L359:
	;
	goto L360
L360:
	;
	if v1028&int32(256) == int32(0) {
		v1095 = v1063
		goto L356
	} else {
		goto L362
	}
L361:
	;
	v1095 = v1063
	goto L356
L362:
	;
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v1080 = v1079
	goto L357
L363:
	;
	if v1081&int32(3) != 0 {
		goto L366
	} else {
		goto L367
	}
L364:
	;
	goto L365
L365:
	;
	if v1081&int32(5) != 0 {
		goto L369
	} else {
		goto L370
	}
L366:
	;
	v1089 = v1063
	goto L368
L367:
	;
	v1089 = int32(-386)
	goto L368
L368:
	;
	v1095 = v1089
	goto L356
L369:
	;
	v1093 = v1063
	goto L371
L370:
	;
	v1093 = int32(-386)
	goto L371
L371:
	;
	v1095 = v1093
	goto L356
L372:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v1095
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
	if v1101 == int32(0) {
		goto L376
	} else {
		goto L377
	}
L373:
	;
	goto L374
L374:
	;
	v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v1127 = v1125 | int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v1127
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v1129&int32(768) != int32(256) {
		goto L383
	} else {
		goto L384
	}
L375:
	;
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4)))
	if v1122 != 0 {
		v1757 = v1095
		goto L2
	} else {
		goto L382
	}
L376:
	;
	v1119 = F_SendAlert_ex(m, l0, int32(2), int32(42))
	mBase = m.M
	v1120 = m.ExcPending
	if v1120 != 0 {
		goto L19
	} else {
		goto L381
	}
L377:
	;
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
	v1107 = F_SendAlert_ex(m, l0, v1101, v1104)
	mBase = m.M
	v1108 = m.ExcPending
	if v1108 != 0 {
		goto L19
	} else {
		goto L378
	}
L378:
	;
	if v1107 == int32(0) {
		goto L376
	} else {
		goto L379
	}
L379:
	;
	v1111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
	if v1111 == int32(2) {
		goto L375
	} else {
		goto L380
	}
L380:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934634)
	goto L375
L381:
	;
	goto L375
L382:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4))) = int32(28)
	v1757 = v1095
	goto L2
L383:
	;
	if v1129&int32(2048) != 0 {
		v1266 = v1095
		goto L389
	} else {
		goto L390
	}
L384:
	;
	v1134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 510, 1))))
	if v1134 == int32(1) {
		goto L385
	} else {
		goto L386
	}
L385:
	;
	v1138 = v1125 | int32(2097160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v1138
	v1140 = v1138
	goto L387
L386:
	;
	v1140 = v1127
	goto L387
L387:
	;
	v1141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 513, 1))))
	if v1141 == int32(0) {
		goto L383
	} else {
		goto L388
	}
L388:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v1140 | int32(2097152)
	goto L383
L389:
	;
	v1267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 28, 4)))
	switch v1267 - int32(2025223203) {
	case 0, 5:
		goto L444
	case 1, 2, 3, 4:
		v1630 = v1266
		goto L284
	default:
		goto L445
	}
L390:
	;
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	if v1150 == int32(0) {
		v1266 = v1095
		goto L389
	} else {
		goto L391
	}
L391:
	;
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 44, 4)))
	if v1153 != 0 {
		goto L392
	} else {
		goto L393
	}
L392:
	;
	v1155 = F_strlen(m, v1150)
	mBase = m.M
	v1156 = int32(0)
	if v1027 != 0 {
		goto L396
	} else {
		goto L397
	}
L393:
	;
	goto L394
L394:
	;
	v1259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 108, 4)))
	v1260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 112, 4)))
	v1261 = F_strlen(m, v1150)
	mBase = m.M
	v1263 = F_MatchDomainName(m, v1259, v1260, v1150, v1261, int32(0))
	mBase = m.M
	if v1263 != 0 {
		goto L436
	} else {
		goto L437
	}
L395:
	;
	if v1254 != int32(1) {
		goto L433
	} else {
		goto L434
	}
L396:
	;
	v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 44, 4)))
	v1163 = v1161
	goto L398
L397:
	;
	v1163 = int32(0)
	goto L398
L398:
	;
	goto L400
L400:
	;
	goto L401
L401:
	;
	if v1163 == int32(0) {
		goto L402
	} else {
		goto L403
	}
L402:
	;
	v1254 = int32(0)
	goto L395
L403:
	;
	goto L404
L404:
	;
	goto L408
L405:
	;
	v1254 = v1244
	goto L395
L406:
	;
	v1244 = int32(1)
	goto L405
L408:
	;
	goto L409
L409:
	;
	v1197 = v1163
	v1203 = v1156
	goto L421
L421:
	;
	v1205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 4, 4)))
	if v1205 == int32(7) {
		v1221 = v1203
		goto L423
	} else {
		goto L424
	}
L422:
	;
	v1244 = v1221
	goto L405
L423:
	;
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 0, 4)))
	if v1223 != 0 {
		v1197 = v1223
		v1203 = v1221
		goto L421
	} else {
		goto L431
	}
L424:
	;
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 12, 4)))
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 8, 4)))
	v1210 = F_MatchDomainName(m, v1208, v1209, v1150, v1155, v1156)
	mBase = m.M
	if v1210 != 0 {
		goto L406
	} else {
		goto L425
	}
L425:
	;
	if v1208 == int32(0) {
		v1221 = v1203
		goto L423
	} else {
		goto L426
	}
L426:
	;
	if v1209 == int32(0) {
		v1221 = v1203
		goto L423
	} else {
		goto L427
	}
L427:
	;
	v1216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208)), 0, 1))))
	if v1216 == int32(42) {
		goto L428
	} else {
		goto L429
	}
L428:
	;
	v1219 = int32(-1)
	goto L430
L429:
	;
	v1219 = v1203
	goto L430
L430:
	;
	v1221 = v1219
	goto L423
L431:
	;
	goto L422
L433:
	;
	v1257 = int32(-322)
	goto L435
L434:
	;
	v1257 = v1095
	goto L435
L435:
	;
	v1266 = v1257
	goto L389
L436:
	;
	v1264 = v1095
	goto L438
L437:
	;
	v1264 = int32(-322)
	goto L438
L438:
	;
	v1266 = v1264
	goto L389
L439:
	;
	v1622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v1622&int32(768) != int32(256) {
		v1630 = v1619
		goto L284
	} else {
		goto L578
	}
L440:
	;
	v1542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1541)), 0, 4)))
	v1543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1541)), 4, 4)))
	v1545 = int32(-173)
	if base.Ui32(v1543) < base.Ui32(int32(32)) {
		v1602 = v1545
		goto L553
	} else {
		goto L554
	}
L441:
	;
	if v1536 != 0 {
		goto L549
	} else {
		goto L550
	}
L442:
	;
	v1528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1036, 1))))
	if v1528 == int32(0) {
		v1540 = v1276
		v1541 = v1027
		goto L440
	} else {
		goto L547
	}
L443:
	;
	v1387 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v1387
	v1390 = l0 + int32(1020)
	v1391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4)))
	if v1391 == v1387 {
		goto L501
	} else {
		goto L502
	}
L444:
	;
	v1280 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v1280
	v1283 = l0 + int32(920)
	v1284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 920, 4)))
	if v1284 == v1280 {
		goto L452
	} else {
		goto L453
	}
L445:
	;
	if v1267 == int32(826901527) {
		goto L443
	} else {
		goto L446
	}
L446:
	;
	if v1267 != int32(2140104148) {
		v1630 = v1266
		goto L284
	} else {
		goto L447
	}
L447:
	;
	v1275 = l0 + int32(1032)
	v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	if v1276 != 0 {
		goto L442
	} else {
		goto L448
	}
L448:
	;
	v1278 = F_AllocKey(m, l0, int32(70), v1275)
	mBase = m.M
	v1279 = m.ExcPending
	if v1279 != 0 {
		goto L19
	} else {
		goto L449
	}
L449:
	;
	v1536 = v1278
	goto L441
L450:
	;
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 0, 4)))
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 4, 4)))
	v1308 = int32(0)
	v1311 = m.G0
	v1313 = v1311 - int32(16)
	m.G0 = v1313
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 12, 4))) = v1308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 8, 4))) = v1308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 4, 4))) = v1308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 0, 4))) = v1308
	if v1302 == v1308 {
		goto L463
	} else {
		goto L464
	}
L451:
	;
	if v1298 != 0 {
		goto L458
	} else {
		goto L459
	}
L452:
	;
	v1288 = F_AllocKey(m, l0, int32(10), v1283)
	mBase = m.M
	v1289 = m.ExcPending
	if v1289 != 0 {
		goto L19
	} else {
		goto L455
	}
L453:
	;
	goto L454
L454:
	;
	v1290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 924, 1))))
	if v1290 == int32(0) {
		v1302 = v1284
		v1303 = v1027
		goto L450
	} else {
		goto L456
	}
L455:
	;
	v1298 = v1288
	goto L451
L456:
	;
	v1294 = F_ReuseKey(m, l0, int32(10), v1284)
	mBase = m.M
	v1295 = m.ExcPending
	if v1295 != 0 {
		goto L19
	} else {
		goto L457
	}
L457:
	;
	v1296 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 924, 1))) = uint8(v1296)
	v1298 = v1294
	goto L451
L458:
	;
	v1630 = int32(-342)
	goto L284
L459:
	;
	goto L460
L460:
	;
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1283)), 0, 4)))
	v1301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v1302 = v1300
	v1303 = v1301
	goto L450
L461:
	;
	if v1363 != 0 {
		goto L484
	} else {
		goto L485
	}
L462:
	;
	m.G0 = v1313 + int32(16)
	goto L461
L463:
	;
	v1363 = int32(-173)
	goto L462
L464:
	;
	goto L465
L465:
	;
	v1332 = F_wc_RsaPublicKeyDecode_ex(m, v1304, v12+int32(-60), v1307, v1313+int32(12), v1313+int32(4), v1313+int32(8), v1313)
	mBase = m.M
	if v1332 != 0 {
		v1363 = v1332
		goto L462
	} else {
		goto L466
	}
L466:
	;
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 12, 4)))
	if v1333 == int32(0) {
		goto L467
	} else {
		goto L468
	}
L467:
	;
	v1363 = int32(-173)
	goto L462
L468:
	;
	goto L469
L469:
	;
	v1338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 8, 4)))
	if v1338 == int32(0) {
		v1363 = int32(-173)
		goto L462
	} else {
		goto L470
	}
L470:
	;
	v1341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 0, 4)))
	v1342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302)), 16488, 4))) = int32(0)
	v1345 = F_sp_init(m, v1302)
	mBase = m.M
	if v1345 != 0 {
		goto L471
	} else {
		goto L472
	}
L471:
	;
	v1363 = int32(-110)
	goto L462
L472:
	;
	goto L473
L473:
	;
	v1347 = int32(-142)
	v1348 = F_sp_read_unsigned_bin(m, v1302, v1333, v1342)
	mBase = m.M
	if v1348 != 0 {
		goto L475
	} else {
		goto L476
	}
L474:
	;
	F_sp_clear(m, v1358)
	mBase = m.M
	v1363 = v1359
	goto L462
L475:
	;
	v1358 = v1302
	v1359 = v1347
	goto L474
L476:
	;
	goto L477
L477:
	;
	v1350 = v1302 + int32(2060)
	v1351 = F_sp_init(m, v1350)
	mBase = m.M
	if v1351 != 0 {
		goto L478
	} else {
		goto L479
	}
L478:
	;
	v1358 = v1302
	v1359 = int32(-110)
	goto L474
L479:
	;
	goto L480
L480:
	;
	v1353 = F_sp_read_unsigned_bin(m, v1350, v1338, v1341)
	mBase = m.M
	if v1353 == int32(0) {
		goto L481
	} else {
		goto L482
	}
L481:
	;
	v1363 = int32(0)
	goto L462
L482:
	;
	goto L483
L483:
	;
	F_sp_clear(m, v1302)
	mBase = m.M
	v1358 = v1350
	v1359 = v1347
	goto L474
L484:
	;
	v1630 = int32(-342)
	goto L284
L485:
	;
	goto L486
L486:
	;
	v1370 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 924, 1))) = uint8(v1370)
	if v1266 != 0 {
		v1630 = v1266
		goto L284
	} else {
		goto L487
	}
L487:
	;
	v1372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v1372&int32(8) != 0 {
		goto L488
	} else {
		goto L489
	}
L488:
	;
	v1630 = int32(0)
	goto L284
L489:
	;
	goto L490
L490:
	;
	v1377 = int32(0)
	v1378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 920, 4)))
	if v1378 == v1377 {
		goto L492
	} else {
		goto L493
	}
L491:
	;
	v1384 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 842, 2))))
	if v1383 < v1384 {
		goto L495
	} else {
		goto L496
	}
L492:
	;
	v1383 = int32(-173)
	goto L491
L493:
	;
	goto L494
L494:
	;
	v1382 = F_sp_unsigned_bin_size(m, v1378)
	mBase = m.M
	v1383 = v1382
	goto L491
L495:
	;
	v1386 = int32(-409)
	goto L497
L496:
	;
	v1386 = v1377
	goto L497
L497:
	;
	v1630 = v1386
	goto L284
L498:
	;
	v1519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v1519&int32(768) != int32(256) {
		v1630 = v1516
		goto L284
	} else {
		goto L545
	}
L499:
	;
	v1411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1410)), 0, 4)))
	v1413 = v12 + int32(-60)
	v1414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1410)), 4, 4)))
	v1417 = m.G0
	v1419 = v1417 - int32(240)
	m.G0 = v1419
	v1421 = int32(-173)
	if v1411 == int32(0) {
		v1490 = v1421
		goto L511
	} else {
		goto L512
	}
L500:
	;
	if v1405 != 0 {
		goto L507
	} else {
		goto L508
	}
L501:
	;
	v1395 = F_AllocKey(m, l0, int32(37), v1390)
	mBase = m.M
	v1396 = m.ExcPending
	if v1396 != 0 {
		goto L19
	} else {
		goto L504
	}
L502:
	;
	goto L503
L503:
	;
	v1397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1026, 1))))
	if v1397 == int32(0) {
		v1409 = v1391
		v1410 = v1027
		goto L499
	} else {
		goto L505
	}
L504:
	;
	v1405 = v1395
	goto L500
L505:
	;
	v1401 = F_ReuseKey(m, l0, int32(37), v1391)
	mBase = m.M
	v1402 = m.ExcPending
	if v1402 != 0 {
		goto L19
	} else {
		goto L506
	}
L506:
	;
	v1403 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1026, 1))) = uint8(v1403)
	v1405 = v1401
	goto L500
L507:
	;
	v1516 = int32(-342)
	goto L498
L508:
	;
	goto L509
L509:
	;
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390)), 0, 4)))
	v1408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v1409 = v1407
	v1410 = v1408
	goto L499
L510:
	;
	if v1490 != 0 {
		goto L531
	} else {
		goto L532
	}
L511:
	;
	m.G0 = v1419 + int32(240)
	goto L510
L512:
	;
	if v1413 == int32(0) {
		v1490 = v1421
		goto L511
	} else {
		goto L513
	}
L513:
	;
	if v1409 == int32(0) {
		v1490 = v1421
		goto L511
	} else {
		goto L514
	}
L514:
	;
	if v1414 == int32(0) {
		v1490 = v1421
		goto L511
	} else {
		goto L515
	}
L515:
	;
	v1430 = int32(0)
	base.MemoryFill(m, v1419, v1430, int32(168))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1419)), 100, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1419)), 68, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1419)), 64, 4))) = int32(15937998)
	v1439 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1419)), 80, 1))) = uint8(v1439)
	v1444 = F_GetASN_Items(m, int32(15940080), v1419, v1439, int32(1), v1411, v1413, v1414)
	mBase = m.M
	if v1444 == v1430 {
		goto L517
	} else {
		goto L518
	}
L516:
	;
	v1467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466)), 25, 1))))
	if v1467 == int32(0) {
		goto L523
	} else {
		goto L524
	}
L517:
	;
	v1465 = v1419 + int32(140)
	v1466 = v1419 + int32(84)
	goto L516
L518:
	;
	goto L519
L519:
	;
	base.MemoryFill(m, v1419, int32(0), int32(224))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1419)), 128, 4))) = int32(3)
	v1459 = F_GetASN_Items(m, int32(15940048), v1419, int32(8), int32(1), v1411, v1413, v1414)
	mBase = m.M
	if v1459 != 0 {
		goto L520
	} else {
		goto L521
	}
L520:
	;
	v1490 = int32(-140)
	goto L511
L521:
	;
	goto L522
L522:
	;
	v1465 = v1419 + int32(196)
	v1466 = v1419 + int32(112)
	goto L516
L523:
	;
	v1490 = int32(-140)
	goto L511
L524:
	;
	goto L525
L525:
	;
	v1471 = int32(-144)
	v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466)), 20, 4)))
	v1473 = int32(0)
	v1476 = F_wc_ecc_get_oid(m, v1472, v1473, v1419+int32(236))
	mBase = m.M
	if v1476 < v1473 {
		v1490 = v1471
		goto L511
	} else {
		goto L526
	}
L526:
	;
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1419)), 236, 4)))
	if v1479 == int32(0) {
		v1490 = v1471
		goto L511
	} else {
		goto L527
	}
L527:
	;
	v1484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465)), 8, 4)))
	v1485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465)), 12, 4)))
	v1486 = F_wc_ecc_import_x963_ex(m, v1484, v1485, v1409, v1476)
	mBase = m.M
	if v1486 != 0 {
		goto L528
	} else {
		goto L529
	}
L528:
	;
	v1487 = int32(-171)
	goto L530
L529:
	;
	v1487 = int32(0)
	goto L530
L530:
	;
	v1490 = v1487
	goto L511
L531:
	;
	v1516 = int32(-342)
	goto L498
L532:
	;
	goto L533
L533:
	;
	v1495 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1026, 1))) = uint8(v1495)
	if v1266 != 0 {
		v1516 = v1266
		goto L498
	} else {
		goto L534
	}
L534:
	;
	v1497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v1497&int32(8) != 0 {
		goto L535
	} else {
		goto L536
	}
L535:
	;
	v1516 = int32(0)
	goto L498
L536:
	;
	goto L537
L537:
	;
	v1502 = int32(0)
	v1503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4)))
	if v1503 == v1502 {
		v1512 = v1502
		goto L539
	} else {
		goto L540
	}
L538:
	;
	v1513 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 2))))
	if v1512 < v1513 {
		goto L542
	} else {
		goto L543
	}
L539:
	;
	goto L538
L540:
	;
	v1507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1503)), 16, 4)))
	if v1507 == int32(0) {
		v1512 = v1502
		goto L539
	} else {
		goto L541
	}
L541:
	;
	v1510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1507)), 0, 4)))
	v1512 = v1510
	goto L539
L542:
	;
	v1515 = int32(-410)
	goto L544
L543:
	;
	v1515 = v1502
	goto L544
L544:
	;
	v1516 = v1515
	goto L498
L545:
	;
	v1524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4)))
	if v1524 != 0 {
		v1630 = v1516
		goto L284
	} else {
		goto L546
	}
L546:
	;
	v1525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v1526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1525)), 1044, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4))) = v1526
	v1630 = v1516
	goto L284
L547:
	;
	v1532 = F_ReuseKey(m, l0, int32(70), v1276)
	mBase = m.M
	v1533 = m.ExcPending
	if v1533 != 0 {
		goto L19
	} else {
		goto L548
	}
L548:
	;
	v1534 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1036, 1))) = uint8(v1534)
	v1536 = v1532
	goto L441
L549:
	;
	v1619 = int32(-342)
	goto L439
L550:
	;
	goto L551
L551:
	;
	v1538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 0, 4)))
	v1539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v1540 = v1538
	v1541 = v1539
	goto L440
L552:
	;
	if v1605 != 0 {
		goto L568
	} else {
		goto L569
	}
L553:
	;
	v1605 = v1602
	goto L552
L554:
	;
	if v1542 == int32(0) {
		v1602 = v1545
		goto L553
	} else {
		goto L555
	}
L555:
	;
	if v1540 == int32(0) {
		v1602 = v1545
		goto L553
	} else {
		goto L556
	}
L556:
	;
	v1552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 0, 1))))
	if v1543 != int32(33) {
		goto L561
	} else {
		goto L562
	}
L557:
	;
	v1597 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 96, 1))))
	v1599 = v1597 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 96, 1))) = uint8(v1599)
	v1602 = v1596
	goto L553
L558:
	;
	v1589 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 96, 1))))
	v1591 = v1589 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 96, 1))) = uint8(v1591)
	v1593 = F_wc_ed25519_check_key(m, v1540)
	mBase = m.M
	if v1593 != 0 {
		v1596 = v1593
		goto L557
	} else {
		goto L567
	}
L559:
	;
	v1586 = F_ge_compress_key(m, v1540, v1542+int32(1), v1542+int32(33), int32(32))
	mBase = m.M
	if v1586 != 0 {
		v1596 = v1586
		goto L557
	} else {
		goto L566
	}
L560:
	;
	v1573 = int32(16)
	v1577 = int32(0)
	base.Simd_p_fx42(m, v1571, v1540)
	goto L558
L561:
	;
	if base.B2i32(v1552&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v1543)) != 0 {
		goto L559
	} else {
		goto L564
	}
L562:
	;
	if v1552&int32(255) != int32(64) {
		goto L561
	} else {
		goto L563
	}
L563:
	;
	v1571 = v1542 + int32(1)
	goto L560
L564:
	;
	if v1543 != int32(32) {
		v1596 = int32(-173)
		goto L557
	} else {
		goto L565
	}
L565:
	;
	v1571 = v1542
	goto L560
L566:
	;
	goto L558
L567:
	;
	v1605 = int32(0)
	goto L552
L568:
	;
	v1619 = int32(-342)
	goto L439
L569:
	;
	goto L570
L570:
	;
	v1607 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1036, 1))) = uint8(v1607)
	if v1266 != 0 {
		v1619 = v1266
		goto L439
	} else {
		goto L571
	}
L571:
	;
	v1609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v1609&int32(8) != 0 {
		goto L572
	} else {
		goto L573
	}
L572:
	;
	v1619 = int32(0)
	goto L439
L573:
	;
	goto L574
L574:
	;
	v1615 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 2))))
	if int32(32) < v1615 {
		goto L575
	} else {
		goto L576
	}
L575:
	;
	v1618 = int32(-410)
	goto L577
L576:
	;
	v1618 = int32(0)
	goto L577
L577:
	;
	v1619 = v1618
	goto L439
L578:
	;
	v1627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4)))
	if v1627 != 0 {
		v1630 = v1619
		goto L284
	} else {
		goto L579
	}
L579:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4))) = int32(2140235220)
	v1630 = v1619
	goto L284
L580:
	;
	if v1630 != 0 {
		v1757 = v1630
		goto L2
	} else {
		goto L581
	}
L581:
	;
	v1644 = v1630
	goto L24
L582:
	;
	if v1676 != 0 {
		goto L594
	} else {
		goto L595
	}
L583:
	;
	if v1663 != 0 {
		goto L586
	} else {
		goto L587
	}
L584:
	;
	goto L585
L585:
	;
	v1672 = int32(-368)
	v1673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4)))
	if v1673 != 0 {
		v1676 = v1672
		goto L582
	} else {
		goto L592
	}
L586:
	;
	v1670 = v1663
	goto L588
L587:
	;
	v1670 = v1664
	goto L588
L588:
	;
	if v1664 != 0 {
		goto L589
	} else {
		goto L590
	}
L589:
	;
	v1671 = v1670
	goto L591
L590:
	;
	v1671 = v1663
	goto L591
L591:
	;
	v1676 = v1671
	goto L582
L592:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4))) = int32(22)
	v1676 = v1672
	goto L582
L593:
	;
	v1699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v1699&int32(2048) != 0 {
		goto L609
	} else {
		goto L610
	}
L594:
	;
	v1677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	if v1676 == v1677 {
		v1696 = v1676
		goto L593
	} else {
		goto L597
	}
L595:
	;
	goto L596
L596:
	;
	v1679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v1679 != 0 {
		goto L599
	} else {
		goto L600
	}
L597:
	;
	goto L596
L598:
	;
	v1691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1690)), 0, 4)))
	v1694 = F_DoVerifyCallback(m, v1691, l0, v1676, v12+int32(-48))
	mBase = m.M
	v1695 = m.ExcPending
	if v1695 != 0 {
		goto L19
	} else {
		goto L605
	}
L599:
	;
	v1690 = v1679 + int32(4)
	goto L598
L600:
	;
	goto L601
L601:
	;
	v1682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1682)), 328, 4)))
	if v1683 != 0 {
		goto L602
	} else {
		goto L603
	}
L602:
	;
	v1690 = v1683 + int32(4)
	goto L598
L603:
	;
	goto L604
L604:
	;
	v1690 = v1682 + int32(104)
	goto L598
L605:
	;
	v1696 = v1694
	goto L593
L606:
	;
	v1725 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v1725 == int32(0) {
		goto L621
	} else {
		goto L622
	}
L607:
	;
	v1717 = int32(0)
	if v1699&int32(768) != int32(256) {
		v1724 = v1717
		goto L606
	} else {
		goto L619
	}
L608:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v1696
	v1724 = v1696
	goto L606
L609:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v1696+int32(362)) {
		goto L612
	} else {
		goto L613
	}
L610:
	;
	goto L611
L611:
	;
	if v1696 == int32(0) {
		goto L607
	} else {
		goto L617
	}
L612:
	;
	if v1696 == int32(0) {
		goto L607
	} else {
		goto L615
	}
L613:
	;
	goto L614
L614:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
	goto L607
L615:
	;
	if v1696 != int32(-179) {
		goto L608
	} else {
		goto L616
	}
L616:
	;
	goto L614
L617:
	;
	F_DoCertFatalAlert(m, l0, v1696)
	mBase = m.M
	v1715 = m.ExcPending
	if v1715 != 0 {
		goto L19
	} else {
		goto L618
	}
L618:
	;
	goto L608
L619:
	;
	v1722 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v1722)
	v1724 = v1717
	goto L606
L620:
	;
	v1737 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v1737)
	v1743 = v1724
	v1746 = v1736
	goto L22
L621:
	;
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	v1736 = v1728
	goto L620
L622:
	;
	goto L623
L623:
	;
	v1729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	v1730 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))))
	if v1730 == int32(0) {
		v1736 = v1729
		goto L620
	} else {
		goto L624
	}
L624:
	;
	v1733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	v1734 = v1729 + v1733
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v1734
	v1736 = v1734
	goto L620
L625:
	;
	F_wolfSSL_Free(m, v1762)
	mBase = m.M
	v1766 = m.ExcPending
	if v1766 != 0 {
		goto L19
	} else {
		goto L626
	}
L626:
	;
	v1773 = v1757
	goto L1
L627:
	;
	F_wolfSSL_Free(m, v1780)
	mBase = m.M
	v1782 = m.ExcPending
	if v1782 != 0 {
		goto L19
	} else {
		goto L630
	}
L628:
	;
	goto L629
L629:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = int32(0)
	v1785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	if v1785 != 0 {
		goto L631
	} else {
		goto L632
	}
L630:
	;
	goto L629
L631:
	;
	v1786 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	if v1786&int32(4) != 0 {
		goto L635
	} else {
		goto L636
	}
L632:
	;
	goto L633
L633:
	;
	F_FreeKeyExchange(m, l0)
	mBase = m.M
	v1806 = m.ExcPending
	if v1806 != 0 {
		goto L19
	} else {
		goto L641
	}
L634:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = int32(0)
	goto L633
L635:
	;
	F_FreeDecodedCert(m, v1785)
	mBase = m.M
	v1790 = m.ExcPending
	if v1790 != 0 {
		goto L19
	} else {
		goto L638
	}
L636:
	;
	v1798 = v1785
	goto L637
L637:
	;
	F_wolfSSL_Free(m, v1798)
	mBase = m.M
	v1800 = m.ExcPending
	if v1800 != 0 {
		goto L19
	} else {
		goto L640
	}
L638:
	;
	v1791 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))))
	v1793 = v1791 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 58, 1))) = uint8(v1793)
	v1795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	if v1795 == int32(0) {
		goto L634
	} else {
		goto L639
	}
L639:
	;
	v1798 = v1795
	goto L637
L640:
	;
	goto L634
L641:
	;
	m.G0 = v14 - int32(-64)
	return v1773
}
func F_parse_capture_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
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
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v176 int32
	_ = v176
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v315 int32
	_ = v315
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v353 int32
	_ = v353
	var v369 int32
	_ = v369
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v407 int32
	_ = v407
	var __phi407 int32
	_ = __phi407
	var v408 int32
	_ = v408
	var __phi408 int32
	_ = __phi408
	var v411 int32
	_ = v411
	var __phi411 int32
	_ = __phi411
	var v413 int32
	_ = v413
	var __phi413 int32
	_ = __phi413
	var v417 int32
	_ = v417
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v454 int32
	_ = v454
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v481 int32
	_ = v481
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v519 int32
	_ = v519
	var v535 int32
	_ = v535
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v551 int32
	_ = v551
	var v561 int32
	_ = v561
	var v566 int32
	_ = v566
	var v573 int32
	_ = v573
	var v586 int32
	_ = v586
	var v595 int32
	_ = v595
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v618 int32
	_ = v618
	var v623 int32
	_ = v623
	var v648 int32
	_ = v648
	var v653 int32
	_ = v653
	var v660 int32
	_ = v660
	var v670 int32
	_ = v670
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v698 int32
	_ = v698
	var v716 int32
	_ = v716
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v734 int32
	_ = v734
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v780 int32
	_ = v780
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v21) {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v798
	m.G0 = v19 + int32(16)
	return v794
L2:
	;
	v794 = int32(0)
	v798 = v43
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v780
	v794 = int32(0)
	v798 = v156
	goto L1
L4:
	;
	v794 = int32(0)
	v798 = v756
	goto L1
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(217)
	goto L2
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(218)
	v794 = int32(0)
	v798 = v21
	goto L1
L7:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	if v23 != int32(40) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v29 = l3
	v30 = l4
	v36 = v21
	goto L10
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(114)
	goto L4
L10:
	;
	v43 = v36 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 28, 4)))
	v46 = v43 - v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v46
	if base.Ui32(l1) <= base.Ui32(v43) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v760 != int32(41) {
		goto L158
	} else {
		goto L159
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(217)
	goto L2
L13:
	;
	goto L14
L14:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 144, 4)))
	v52 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v52
	v55 = int32(65535)
	if v51 < v52 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v76 = base.B2i32(base.Ui32(l1) <= base.Ui32(v72))
	if base.Ui32(l1) <= base.Ui32(v72) {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v72 = v43
	v73 = int32(0)
	v74 = v52
	v75 = v55
	goto L15
L17:
	;
	goto L18
L18:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	switch v60 - int32(43) {
	case 0:
		goto L20
	default:
		v72 = v43
		v73 = int32(0)
		v74 = v52
		v75 = v55
		goto L15
	case 2:
		goto L19
	}
L19:
	;
	v72 = v36 + int32(2)
	v73 = int32(1)
	v74 = v52
	v75 = v55
	goto L15
L20:
	;
	v67 = int32(1)
	v72 = v36 + int32(2)
	v73 = v67
	v74 = v67
	v75 = int32(65535) - v51
	goto L15
L21:
	;
	if v30 != 0 {
		goto L152
	} else {
		goto L153
	}
L22:
	;
	v187 = v19 + int32(8)
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v188 != int32(60) {
		goto L53
	} else {
		goto L54
	}
L23:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v77-int32(48))&int32(255)) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v84 = int32(0)
	if base.Ui32(l1) <= base.Ui32(v72) {
		v156 = v72
		v157 = v84
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if v73 == int32(0) {
		v176 = v157
		goto L39
	} else {
		goto L40
	}
L26:
	;
	v92 = v72
	v93 = v84
	goto L27
L27:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v101-int32(48))&int32(255)) {
		v156 = v92
		v157 = v93
		goto L25
	} else {
		goto L29
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(161)
	v119 = int32(0)
	v121 = v92 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v121) {
		v794 = v119
		v798 = v121
		goto L1
	} else {
		goto L34
	}
L29:
	;
	v112 = v93*int32(10) + v101 - int32(48)
	if base.Ui32(v112) <= base.Ui32(v75) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v115 = v92 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v115) {
		v156 = v115
		v157 = v112
		goto L25
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L28
L33:
	;
	v92 = v115
	v93 = v112
	goto L27
L34:
	;
	v130 = v121
	goto L35
L35:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v139-int32(48))&int32(255)) {
		v794 = v119
		v798 = v130
		goto L1
	} else {
		goto L37
	}
L36:
	;
	v794 = v119
	v798 = l1
	goto L1
L37:
	;
	v147 = v130 + int32(1)
	if base.Ui32(v147) < base.Ui32(l1) {
		v130 = v147
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v156
	if v176 <= int32(0) {
		goto L50
	} else {
		goto L51
	}
L40:
	;
	if v157 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v780 = int32(126)
	goto L3
L42:
	;
	goto L43
L43:
	;
	if v74 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v176 = v157 + v51
	goto L39
L45:
	;
	goto L46
L46:
	;
	if base.Ui32(v51) < base.Ui32(v157) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v780 = int32(115)
	goto L3
L48:
	;
	goto L49
L49:
	;
	v176 = v51 - v157 + int32(1)
	goto L39
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(115)
	v794 = int32(0)
	v798 = v156
	goto L1
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v176
	v734 = v46
	v739 = int32(-2145845248)
	goto L21
L53:
	;
	if v188 != int32(39) {
		goto L5
	} else {
		goto L56
	}
L54:
	;
	v194 = int32(62)
	goto L55
L55:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v205 = v203 + int32(1)
	if v194 != int32(125) {
		v240 = v205
		goto L58
	} else {
		goto L59
	}
L56:
	;
	v194 = int32(39)
	goto L55
L57:
	;
	if v716 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L58:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))))
	if base.Ui32(l1) <= base.Ui32(v240) {
		goto L65
	} else {
		goto L66
	}
L59:
	;
	if base.Ui32(l1) <= base.Ui32(v205) {
		v240 = v205
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v218 = v205
	goto L61
L61:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))))
	if base.B2i32(v222 != int32(32))&base.B2i32(v222 != int32(9)) != 0 {
		v240 = v218
		goto L58
	} else {
		goto L63
	}
L62:
	;
	v240 = l1
	goto L58
L63:
	;
	v229 = v218 + int32(1)
	if v229 != l1 {
		v218 = v229
		goto L61
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	if v244 != int32(42) {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(4))), 0, 4))) = v240
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(12))), 0, 4))) = v240 - v255
	if l2 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	v250 = int32(162)
	goto L70
L69:
	;
	v250 = int32(160)
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v240
	v716 = int32(0)
	goto L57
L71:
	;
	v623 = v618 - v240
	if int32(129) <= v623 {
		goto L123
	} else {
		goto L124
	}
L72:
	;
	if v244 == int32(42) {
		goto L115
	} else {
		goto L116
	}
L73:
	;
	if v244 == int32(42) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v263 = v240 + int32(1)
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
	if base.Ui32(v264) < base.Ui32(int32(192)) {
		v378 = v264
		v380 = v263
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v378)>>(uint(int32(6))%32))&int32(33554430))), 16104128, 2))))
	v395 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385<<(uint(int32(8))%32)+int32(16121536)+v378&int32(127)<<(uint(int32(1))%32))), 0, 2))))
	v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395*int32(12)+int32(16085360))), 1, 1))))
	if v400 != int32(13) {
		goto L89
	} else {
		goto L90
	}
L76:
	;
	if v264&int32(32) == int32(0) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 1, 1))))
	v378 = v264<<(uint(int32(6))%32)&int32(1984) | v275&int32(63)
	v380 = v240 + int32(2)
	goto L75
L78:
	;
	goto L79
L79:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
	v283 = v281 & int32(63)
	if v264&int32(16) == int32(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 2, 1))))
	v378 = v288&int32(63) | (v264<<(uint(int32(12))%32)&int32(61440) | v283<<(uint(int32(6))%32))
	v380 = v240 + int32(3)
	goto L75
L81:
	;
	goto L82
L82:
	;
	if v264&int32(8) == int32(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 3, 1))))
	v306 = int32(63)
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 2, 1))))
	v378 = v305&v306 | (v264<<(uint(int32(18))%32)&int32(1835008) | v283<<(uint(int32(12))%32) | v315&v306<<(uint(int32(6))%32))
	v380 = v240 + int32(4)
	goto L75
L84:
	;
	goto L85
L85:
	;
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 4, 1))))
	v325 = int32(63)
	v326 = v324 & v325
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 3, 1))))
	v329 = v327 & v325
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 2, 1))))
	v332 = v330 & v325
	if v264&int32(4) == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v378 = v264<<(uint(int32(24))%32)&int32(50331648) | v283<<(uint(int32(18))%32) | v332<<(uint(int32(12))%32) | v329<<(uint(int32(6))%32) | v326
	v380 = v240 + int32(5)
	goto L75
L87:
	;
	goto L88
L88:
	;
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 5, 1))))
	v369 = int32(6)
	v378 = v353&int32(63) | (v264<<(uint(int32(30))%32)&int32(1073741824) | v283<<(uint(int32(24))%32) | v332<<(uint(int32(18))%32) | v329<<(uint(int32(12))%32) | v326<<(uint(v369)%32))
	v380 = v240 + v369
	goto L75
L89:
	;
	__phi407 = v400
	__phi408 = v380
	__phi411 = v240
	__phi413 = v378
	v407 = __phi407
	v408 = __phi408
	v411 = __phi411
	v413 = __phi413
	goto L92
L90:
	;
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v380
	v716 = int32(0)
	goto L57
L92:
	;
	v417 = v407 & int32(255)
	if v417 == int32(13) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	if base.Ui32(l1) <= base.Ui32(v408) {
		goto L98
	} else {
		goto L99
	}
L95:
	;
	if v413 == int32(95) {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417<<(uint(int32(2))%32))), 16073616, 4)))
	if v424 != int32(1) {
		v618 = v411
		goto L71
	} else {
		goto L97
	}
L97:
	;
	goto L94
L98:
	;
	v618 = v408
	goto L71
L99:
	;
	v429 = v408 + int32(1)
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
	if base.Ui32(v430) < base.Ui32(int32(192)) {
		v545 = v430
		v546 = v429
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v551 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v545)>>(uint(int32(6))%32))&int32(33554430))), 16104128, 2))))
	v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551<<(uint(int32(8))%32)+int32(16121536)+v545&int32(127)<<(uint(int32(1))%32))), 0, 2))))
	v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561*int32(12)+int32(16085360))), 1, 1))))
	__phi407 = v566
	__phi408 = v546
	__phi411 = v408
	__phi413 = v545
	v407 = __phi407
	v408 = __phi408
	v411 = __phi411
	v413 = __phi413
	goto L92
L102:
	;
	if v430&int32(32) == int32(0) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 1, 1))))
	v545 = v430<<(uint(int32(6))%32)&int32(1984) | v441&int32(63)
	v546 = v408 + int32(2)
	goto L101
L104:
	;
	goto L105
L105:
	;
	v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 1))))
	v449 = v447 & int32(63)
	if v430&int32(16) == int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 2, 1))))
	v545 = v454&int32(63) | (v430<<(uint(int32(12))%32)&int32(61440) | v449<<(uint(int32(6))%32))
	v546 = v408 + int32(3)
	goto L101
L107:
	;
	goto L108
L108:
	;
	if v430&int32(8) == int32(0) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 3, 1))))
	v472 = int32(63)
	v481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 2, 1))))
	v545 = v471&v472 | (v430<<(uint(int32(18))%32)&int32(1835008) | v449<<(uint(int32(12))%32) | v481&v472<<(uint(int32(6))%32))
	v546 = v408 + int32(4)
	goto L101
L110:
	;
	goto L111
L111:
	;
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 4, 1))))
	v491 = int32(63)
	v492 = v490 & v491
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 3, 1))))
	v495 = v493 & v491
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 2, 1))))
	v498 = v496 & v491
	if v430&int32(4) == int32(0) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v545 = v430<<(uint(int32(24))%32)&int32(50331648) | v449<<(uint(int32(18))%32) | v498<<(uint(int32(12))%32) | v495<<(uint(int32(6))%32) | v492
	v546 = v408 + int32(5)
	goto L101
L113:
	;
	goto L114
L114:
	;
	v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 5, 1))))
	v535 = int32(6)
	v545 = v519&int32(63) | (v430<<(uint(int32(30))%32)&int32(1073741824) | v449<<(uint(int32(24))%32) | v498<<(uint(int32(18))%32) | v495<<(uint(int32(12))%32) | v492<<(uint(v535)%32))
	v546 = v408 + v535
	goto L101
L115:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4)))
	v595 = v240
	goto L118
L116:
	;
	v573 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v573-int32(48))&int32(255)) {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v240 + int32(1)
	v716 = int32(0)
	goto L57
L118:
	;
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 1))))
	v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586+v600)), 0, 1))))
	if v602&int32(16) == int32(0) {
		v618 = v595
		goto L71
	} else {
		goto L120
	}
L119:
	;
	v618 = l1
	goto L71
L120:
	;
	v608 = v595 + int32(1)
	if v608 != l1 {
		v595 = v608
		goto L118
	} else {
		goto L121
	}
L121:
	;
	goto L119
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v618
	v716 = int32(0)
	goto L57
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(148)
	goto L122
L124:
	;
	goto L125
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v623
	if v244 == int32(42) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v618
	v716 = int32(1)
	goto L57
L127:
	;
	goto L128
L128:
	;
	if v618 == v240 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(162)
	goto L122
L130:
	;
	goto L131
L131:
	;
	if v194 != int32(125) {
		v670 = v618
		goto L133
	} else {
		goto L134
	}
L132:
	;
	if v194 != 0 {
		goto L140
	} else {
		goto L141
	}
L133:
	;
	v688 = v670
	goto L132
L134:
	;
	if base.Ui32(l1) <= base.Ui32(v618) {
		v670 = v618
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v648 = v618
	goto L136
L136:
	;
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 0, 1))))
	if base.B2i32(v653 != int32(32))&base.B2i32(v653 != int32(9)) != 0 {
		v670 = v648
		goto L133
	} else {
		goto L138
	}
L137:
	;
	v688 = l1
	goto L132
L138:
	;
	v660 = v648 + int32(1)
	if v660 != l1 {
		v648 = v660
		goto L136
	} else {
		goto L139
	}
L139:
	;
	goto L137
L140:
	;
	if base.Ui32(v688) < base.Ui32(l1) {
		goto L144
	} else {
		goto L145
	}
L141:
	;
	v698 = v688
	goto L142
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v698
	v716 = int32(1)
	goto L57
L143:
	;
	v698 = v688 + int32(1)
	goto L142
L144:
	;
	v690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 1))))
	if v194 == v690 {
		goto L143
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(142)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v688
	v716 = int32(0)
	goto L57
L147:
	;
	goto L146
L148:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v794 = int32(0)
	v798 = v720
	goto L1
L149:
	;
	goto L150
L150:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v734 = v721
	v739 = int32(-2145910784)
	goto L21
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 0, 4))) = v751 | v739
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 4, 4))) = v754
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	if base.Ui32(l1) <= base.Ui32(v756) {
		goto L9
	} else {
		goto L156
	}
L152:
	;
	v740 = v734 - v30
	if base.Ui32(v740) < base.Ui32(int32(65536)) {
		v750 = v29
		v751 = v740
		goto L151
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v734
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(-2146041856)
	v750 = v29 + int32(8)
	v751 = int32(0)
	goto L151
L155:
	;
	goto L154
L156:
	;
	v759 = v750 + int32(8)
	v760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 0, 1))))
	if v760 == int32(44) {
		v29 = v759
		v30 = v734
		v36 = v756
		goto L10
	} else {
		goto L157
	}
L157:
	;
	goto L11
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(124)
	goto L4
L159:
	;
	goto L160
L160:
	;
	v794 = v759
	v798 = v756 + int32(1)
	goto L1
}
func F_parsed_skip(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v95 int32
	_ = v95
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	v3 = int32(0)
	v9 = base.B2i32(l1 == int32(1))
	if v9 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v144
L2:
	;
	v12 = l0
	v14 = v3
	goto L5
L3:
	;
	goto L4
L4:
	;
	v74 = l0
	v75 = int32(0)
	v76 = v3
	goto L30
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v22 = int32(base.Ui32(v20) >> (uint(int32(16)) % 32))
	switch v22 - int32(32768) {
	case 0:
		v144 = int32(0)
		goto L1
	case 1:
		goto L10
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 23, 30, 38, 39, 40, 41, 42, 43, 44:
		goto L11
	case 3:
		goto L14
	default:
		goto L15
	case 10, 13, 14:
		v55 = v12
		v56 = v14
		goto L8
	case 28:
		goto L13
	case 29:
		goto L9
	case 45, 49, 51, 53, 55:
		goto L12
	}
L7:
	;
	v12 = v68 + int32(4)
	v14 = v69
	goto L5
L8:
	;
	v59 = v22 & int32(32767)
	if base.Ui32(int32(72)) < base.Ui32(v59) {
		goto L27
	} else {
		goto L28
	}
L9:
	;
	if v14 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L10:
	;
	if l1|v14 != 0 {
		v55 = v12
		v56 = v14
		goto L8
	} else {
		goto L23
	}
L11:
	;
	v55 = v12
	v56 = v14 + int32(1)
	goto L8
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v55 = v12 + v43<<(uint(int32(2))%32)
	v56 = v14
	goto L8
L13:
	;
	if base.Ui32(v20+int32(2145648625)) < base.Ui32(int32(2)) {
		goto L20
	} else {
		goto L21
	}
L14:
	;
	if base.Ui32(int32(9)) < base.Ui32(v20&int32(65534)) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	if v20 < int32(0) {
		v55 = v12
		v56 = v14
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v68 = v12
	v69 = v14
	goto L7
L17:
	;
	v33 = int32(4)
	goto L19
L18:
	;
	v33 = int32(0)
	goto L19
L19:
	;
	v55 = v12 + v33
	v56 = v14
	goto L8
L20:
	;
	v41 = int32(4)
	goto L22
L21:
	;
	v41 = int32(0)
	goto L22
L22:
	;
	v55 = v12 + v41
	v56 = v14
	goto L8
L23:
	;
	v144 = v12
	goto L1
L24:
	;
	return v12
L25:
	;
	goto L26
L26:
	;
	v55 = v12
	v56 = v14 - int32(1)
	goto L8
L27:
	;
	return int32(0)
L28:
	;
	goto L29
L29:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16204352, 1))))
	v68 = v55 + v64<<(uint(int32(2))%32)
	v69 = v56
	goto L7
L30:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v84 = int32(base.Ui32(v82) >> (uint(int32(16)) % 32))
	switch v84 - int32(32768) {
	case 0:
		v144 = int32(0)
		goto L1
	case 1:
		v121 = v74
		v122 = v75
		v123 = v76
		goto L33
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 23, 30, 38, 39, 40, 41, 42, 43, 44:
		goto L40
	case 3:
		goto L36
	default:
		goto L35
	case 10, 14:
		goto L39
	case 13:
		goto L34
	case 28:
		goto L37
	case 29:
		goto L41
	case 45, 49, 51, 53, 55:
		goto L38
	}
L32:
	;
	v74 = v135 + int32(4)
	v75 = v136
	v76 = v137
	goto L30
L33:
	;
	v126 = v84 & int32(32767)
	if base.Ui32(int32(72)) < base.Ui32(v126) {
		goto L53
	} else {
		goto L54
	}
L34:
	;
	v118 = v75 - int32(1)
	if v118 == int32(0) {
		v144 = v74
		goto L1
	} else {
		goto L52
	}
L35:
	;
	if int32(0) <= v82 {
		v135 = v74
		v136 = v75
		v137 = v76
		goto L32
	} else {
		goto L51
	}
L36:
	;
	if base.Ui32(int32(9)) < base.Ui32(v82&int32(65534)) {
		goto L48
	} else {
		goto L49
	}
L37:
	;
	if base.Ui32(v82+int32(2145648625)) < base.Ui32(int32(2)) {
		goto L45
	} else {
		goto L46
	}
L38:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	v121 = v74 + v95<<(uint(int32(2))%32)
	v122 = v75
	v123 = v76
	goto L33
L39:
	;
	v121 = v74
	v122 = v75 + v9
	v123 = v76
	goto L33
L40:
	;
	v121 = v74
	v122 = v75
	v123 = v76 + int32(1)
	goto L33
L41:
	;
	if v76 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	return v74
L43:
	;
	goto L44
L44:
	;
	v121 = v74
	v122 = v75
	v123 = v76 - int32(1)
	goto L33
L45:
	;
	v105 = int32(4)
	goto L47
L46:
	;
	v105 = int32(0)
	goto L47
L47:
	;
	v121 = v74 + v105
	v122 = v75
	v123 = v76
	goto L33
L48:
	;
	v113 = int32(4)
	goto L50
L49:
	;
	v113 = int32(0)
	goto L50
L50:
	;
	v121 = v74 + v113
	v122 = v75
	v123 = v76
	goto L33
L51:
	;
	v121 = v74
	v122 = v75
	v123 = v76
	goto L33
L52:
	;
	v121 = v74
	v122 = v118
	v123 = v76
	goto L33
L53:
	;
	return int32(0)
L54:
	;
	goto L55
L55:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16204352, 1))))
	v135 = v121 + v131<<(uint(int32(2))%32)
	v136 = v122
	v137 = v123
	goto L32
}
func F_pem_read_data(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v57 int64
	_ = v57
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v295 int32
	_ = v295
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int64
	_ = v311
	var v316 int64
	_ = v316
	var v323 int32
	_ = v323
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v366 int32
	_ = v366
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v446 int32
	_ = v446
	v7 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v7
	if l1 < int32(12) {
		v75 = v7
		v76 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v84 = l1 - int32(5)
	if v84 <= v76 {
		v135 = v7
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v27 = int32(11)
	v38 = v27
	goto L3
L3:
	;
	v46 = l0 + v38
	v48 = v46 - int32(11)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	if v49 != int32(45) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v75 = int32(0)
	v76 = l1 - v27
	goto L1
L5:
	;
	v64 = v38 + int32(1)
	if l1 != v64 {
		v38 = v64
		goto L3
	} else {
		goto L8
	}
L6:
	;
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46-int32(8))), 0, 8)))
	if v52^int64(5135583711884815661)|(v57^int64(2327878627850595629)) != int64(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v75 = v38
	v76 = v38
	goto L1
L8:
	;
	goto L4
L9:
	;
	v143 = F_wolfSSL_Malloc(m, v135+int32(1))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	v97 = l0 + v76
	v98 = v76 - v75
	v100 = l1 - v76 - int32(5)
	goto L11
L11:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	if v107 != int32(45) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v135 = v7
	goto L9
L13:
	;
	v119 = int32(1)
	v124 = v100 - v119
	if v124 != 0 {
		v97 = v97 + v119
		v98 = v98 + v119
		v100 = v124
		goto L11
	} else {
		goto L16
	}
L14:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(4))), 0, 1))))
	if v110^int32(757935405)|(v115^int32(45)) != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v135 = v98
	goto L9
L16:
	;
	goto L12
L17:
	;
	return int32(0)
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
	v148 = int32(-125)
	if v143 == int32(0) {
		v446 = v148
		goto L19
	} else {
		goto L20
	}
L19:
	;
	m.G0 = v19 + int32(16)
	return v446
L20:
	;
	v152 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+v135)), 0, 1))) = uint8(v152)
	if v135 == v152 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v446 = int32(-162)
	goto L19
L22:
	;
	goto L23
L23:
	;
	if v135 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	base.MemoryCopy(m, v157, l0+v75, v135)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v162 = v75 + v135 + int32(5)
	v164 = l1 - int32(1)
	if v162 < v164 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v266 = F_wolfSSL_Malloc(m, v259+int32(1))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L17
	} else {
		goto L45
	}
L28:
	;
	v172 = v162
	goto L32
L29:
	;
	v198 = v162
	v204 = v7
	goto L30
L30:
	;
	if l1-int32(2) <= v198 {
		v259 = v7
		v261 = v204
		goto L27
	} else {
		goto L36
	}
L31:
	;
	v190 = v172 + int32(1)
	v198 = v190
	v204 = v190
	goto L30
L32:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v172)), 0, 1))))
	if v183 == int32(10) {
		goto L31
	} else {
		goto L34
	}
L33:
	;
	v259 = v7
	v261 = v7
	goto L27
L34:
	;
	v187 = v172 + int32(1)
	if v187 < v164 {
		v172 = v187
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v221 = l0 + v198
	v222 = l1 - v198 - int32(2)
	v223 = v204 - v198
	goto L37
L37:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
	if v231 == int32(10) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v243 = int32(0)
	v259 = base.B2i32(v243 < v243-v223) - v223
	v261 = v204
	goto L27
L39:
	;
	goto L38
L40:
	;
	v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 2))))
	if v234 == int32(2570) {
		goto L39
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v237 = int32(1)
	v242 = v222 - v237
	if v242 != 0 {
		v221 = v221 + v237
		v222 = v242
		v223 = v223 - v237
		goto L37
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	v259 = v7
	v261 = v204
	goto L27
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v266
	if v266 == int32(0) {
		v446 = v148
		goto L19
	} else {
		goto L46
	}
L46:
	;
	v271 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+v259)), 0, 1))) = uint8(v271)
	if v271 < v259 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	if v259 != 0 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v283 = v162
	goto L49
L49:
	;
	v285 = l1 - int32(9)
	if v285 <= v283 {
		v332 = v283
		v333 = v271
		goto L54
	} else {
		goto L55
	}
L50:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	base.MemoryCopy(m, v277, l0+v261, v259)
	goto L52
L51:
	;
	goto L52
L52:
	;
	v283 = v259 + v261 + int32(1)
	goto L49
L53:
	;
	v366 = v350
	goto L64
L54:
	;
	if v332 < v84 {
		v350 = v332
		v351 = v333
		goto L53
	} else {
		goto L62
	}
L55:
	;
	v295 = v283 + int32(9)
	goto L56
L56:
	;
	v305 = l0 + v295
	v307 = v305 - int32(9)
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))))
	if v308 != int32(45) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v350 = v285
	v351 = int32(0)
	goto L53
L58:
	;
	v323 = v295 + int32(1)
	if l1 != v323 {
		v295 = v323
		goto L56
	} else {
		goto L61
	}
L59:
	;
	v311 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 8)))
	v316 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305-int32(1))), 0, 1))))
	if v311^int64(4921947503096311085)|(v316^int64(32)) != int64(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v332 = v295
	v333 = v295
	goto L54
L61:
	;
	goto L57
L62:
	;
	v446 = int32(-162)
	goto L19
L63:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v399 = int32(0)
	if v135 == v399 {
		v423 = v399
		goto L72
	} else {
		goto L73
	}
L64:
	;
	v376 = l0 + v366
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 1))))
	if v377 != int32(45) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v446 = int32(-162)
	goto L19
L66:
	;
	v393 = v366 + int32(1)
	if v84 != v393 {
		v366 = v393
		goto L64
	} else {
		goto L70
	}
L67:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4)))
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376+int32(4))), 0, 1))))
	if v380^int32(757935405)|(v385^int32(45)) != 0 {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	if v351+v135 == v366 {
		goto L63
	} else {
		goto L69
	}
L69:
	;
	v446 = int32(-162)
	goto L19
L70:
	;
	goto L65
L71:
	;
	if v423 != 0 {
		v446 = int32(-162)
		goto L19
	} else {
		goto L80
	}
L72:
	;
	goto L71
L73:
	;
	v404 = v397
	v405 = l0 + v351
	v406 = v135
	goto L74
L74:
	;
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 1))))
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 1))))
	if v410 == v411 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v423 = v410 - v411
	goto L72
L76:
	;
	v413 = int32(1)
	v418 = v406 - v413
	if v418 != 0 {
		v404 = v404 + v413
		v405 = v405 + v413
		v406 = v418
		goto L74
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	goto L75
L79:
	;
	v423 = v399
	goto L72
L80:
	;
	v428 = v351 - v283 - int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v428
	v433 = F_Base64_Decode(m, l0+v283, v428, l0, v19+int32(12))
	mBase = m.M
	if v433 != 0 {
		v446 = v433
		goto L19
	} else {
		goto L81
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l0
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v435
	v446 = v433
	goto L19
}
func F_pow(m *base.Module, l0 float64, l1 float64) float64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v44 float64
	_ = v44
	var v52 int64
	_ = v52
	var v69 float64
	_ = v69
	var v71 int64
	_ = v71
	var v77 float64
	_ = v77
	var v88 int32
	_ = v88
	var v95 int64
	_ = v95
	var v99 int64
	_ = v99
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v115 float64
	_ = v115
	var v116 float64
	_ = v116
	var v131 int32
	_ = v131
	var v138 int64
	_ = v138
	var v142 int64
	_ = v142
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 float64
	_ = v158
	var v165 int32
	_ = v165
	var v171 int64
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 float64
	_ = v176
	var v188 float64
	_ = v188
	var v192 float64
	_ = v192
	var v201 int64
	_ = v201
	var v203 int32
	_ = v203
	var v205 int64
	_ = v205
	var v207 float64
	_ = v207
	var v209 int64
	_ = v209
	var v212 int64
	_ = v212
	var v217 float64
	_ = v217
	var v224 int32
	_ = v224
	var v225 float64
	_ = v225
	var v228 float64
	_ = v228
	var v230 float64
	_ = v230
	var v231 float64
	_ = v231
	var v232 float64
	_ = v232
	var v233 int64
	_ = v233
	var v236 float64
	_ = v236
	var v238 float64
	_ = v238
	var v240 float64
	_ = v240
	var v241 float64
	_ = v241
	var v244 float64
	_ = v244
	var v245 float64
	_ = v245
	var v246 float64
	_ = v246
	var v247 float64
	_ = v247
	var v250 float64
	_ = v250
	var v254 float64
	_ = v254
	var v256 float64
	_ = v256
	var v263 float64
	_ = v263
	var v266 float64
	_ = v266
	var v269 float64
	_ = v269
	var v273 float64
	_ = v273
	var v276 float64
	_ = v276
	var v281 float64
	_ = v281
	var v284 float64
	_ = v284
	var v288 float64
	_ = v288
	var v289 float64
	_ = v289
	var v293 float64
	_ = v293
	var v294 float64
	_ = v294
	var v295 int64
	_ = v295
	var v300 int32
	_ = v300
	var v309 float64
	_ = v309
	var v317 float64
	_ = v317
	var v320 float64
	_ = v320
	var v322 int32
	_ = v322
	var v333 float64
	_ = v333
	var v336 float64
	_ = v336
	var v337 float64
	_ = v337
	var v338 float64
	_ = v338
	var v340 float64
	_ = v340
	var v343 float64
	_ = v343
	var v347 float64
	_ = v347
	var v348 float64
	_ = v348
	var v351 float64
	_ = v351
	var v354 float64
	_ = v354
	var v358 float64
	_ = v358
	var v361 float64
	_ = v361
	var v364 int64
	_ = v364
	var v369 int32
	_ = v369
	var v370 float64
	_ = v370
	var v373 float64
	_ = v373
	var v376 int64
	_ = v376
	var v381 int64
	_ = v381
	var v390 float64
	_ = v390
	var v396 int64
	_ = v396
	var v397 float64
	_ = v397
	var v398 float64
	_ = v398
	var v399 float64
	_ = v399
	var v410 float64
	_ = v410
	var v411 float64
	_ = v411
	var v418 float64
	_ = v418
	var v421 float64
	_ = v421
	var v425 float64
	_ = v425
	var v434 float64
	_ = v434
	var v436 float64
	_ = v436
	var v441 float64
	_ = v441
	v6 = int32(0)
	v19 = base.I64_reinterpret_f64(l1)
	v20 = int64(52)
	v23 = int32(2047)
	v24 = base.I32_wrap_i64(int64(base.Ui64(v19)>>(uint(v20)%64))) & v23
	v26 = v24 - int32(1086)
	v29 = base.I64_reinterpret_f64(l0)
	v32 = base.I32_wrap_i64(int64(base.Ui64(v29) >> (uint(v20) % 64)))
	if base.B2i32(base.Ui32(int32(-129)) < base.Ui32(v26))&base.B2i32(base.Ui32(int32(-2046)) <= base.Ui32(v32-v23)) != 0 {
		v201 = v29
		v203 = v6
		v205 = int64(-134217728)
		v207 = base.F64_reinterpret_i64(v19 & v205)
		v209 = v201 - int64(4604531861337669632)
		v212 = v201 - v209&int64(-4503599627370496)
		v217 = base.F64_reinterpret_i64((v212 + int64(2147483648)) & int64(-4294967296))
		v224 = base.I32_wrap_i64(int64(base.Ui64(v209)>>(uint(int64(45))%64))) & int32(127) << (uint(int32(5)) % 32)
		v225 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 15943576, 8)))
		v228 = base.F64_add(base.F64_mul(v217, v225), float64(-1))
		v230 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943520, 0, 8)))
		v231 = base.F64_mul(v228, v230)
		v232 = base.F64_mul(v228, v231)
		v233 = int64(52)
		v236 = base.F64_convert_i32_s(base.I32_wrap_i64(v209 >> (uint(v233) % 64)))
		v238 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943504, 0, 8)))
		v240 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 15943592, 8)))
		v241 = base.F64_add(base.F64_mul(v236, v238), v240)
		v244 = base.F64_mul(v225, base.F64_sub(base.F64_reinterpret_i64(v212), v217))
		v245 = base.F64_add(v228, v244)
		v246 = base.F64_add(v241, v245)
		v247 = base.F64_add(v232, v246)
		v250 = base.F64_mul(v230, v245)
		v254 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943512, 0, 8)))
		v256 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 15943600, 8)))
		v263 = base.F64_mul(v245, v250)
		v266 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943568, 0, 8)))
		v269 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943560, 0, 8)))
		v273 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943552, 0, 8)))
		v276 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943544, 0, 8)))
		v281 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943536, 0, 8)))
		v284 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943528, 0, 8)))
		v288 = base.F64_add(base.F64_add(base.F64_add(v232, base.F64_sub(v246, v247)), base.F64_add(base.F64_mul(v244, base.F64_add(v231, v250)), base.F64_add(base.F64_add(base.F64_mul(v236, v254), v256), base.F64_add(v245, base.F64_sub(v241, v246))))), base.F64_mul(base.F64_mul(v245, v263), base.F64_add(base.F64_mul(v263, base.F64_add(base.F64_mul(v263, base.F64_add(base.F64_mul(v245, v266), v269)), base.F64_add(base.F64_mul(v245, v273), v276))), base.F64_add(base.F64_mul(v245, v281), v284))))
		v289 = base.F64_add(v247, v288)
		v293 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(v289) & v205)
		v294 = base.F64_mul(v207, v293)
		v295 = base.I64_reinterpret_f64(v294)
		v300 = base.I32_wrap_i64(int64(base.Ui64(v295)>>(uint(v233)%64))) & int32(2047)
		if base.Ui32(v300-int32(969)) < base.Ui32(int32(63)) {
			v322 = v300
			v333 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947672, 0, 8)))
			v336 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947680, 0, 8)))
			v337 = base.F64_add(base.F64_mul(v294, v333), v336)
			v338 = base.F64_sub(v337, v336)
			v340 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947696, 0, 8)))
			v343 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947688, 0, 8)))
			v347 = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, v207), v293), base.F64_mul(l1, base.F64_add(base.F64_add(v288, base.F64_sub(v247, v289)), base.F64_sub(v289, v293)))), base.F64_add(base.F64_mul(v338, v340), base.F64_add(base.F64_mul(v338, v343), v294)))
			v348 = base.F64_mul(v347, v347)
			v351 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947728, 0, 8)))
			v354 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947720, 0, 8)))
			v358 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947712, 0, 8)))
			v361 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947704, 0, 8)))
			v364 = base.I64_reinterpret_f64(v337)
			v369 = base.I32_wrap_i64(v364) << (uint(int32(4)) % 32) & int32(2032)
			v370 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 15947784, 8)))
			v373 = base.F64_add(base.F64_mul(base.F64_mul(v348, v348), base.F64_add(base.F64_mul(v347, v351), v354)), base.F64_add(base.F64_mul(v348, base.F64_add(base.F64_mul(v347, v358), v361)), base.F64_add(v370, v347)))
			v376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+int32(15947792))), 0, 8)))
			v381 = v376 + (v364+base.I64_extend_i32_u(v203))<<(uint(int64(45))%64)
			if v322 == int32(0) {
				if v364&int64(2147483648) == int64(0) {
					v390 = base.F64_reinterpret_i64(v381 - int64(4544132024016830464))
					v434 = base.F64_mul(base.F64_add(base.F64_mul(v390, v373), v390), float64(5.486124068793689e+303))
				} else {
					v396 = v381 + int64(4602678819172646912)
					v397 = base.F64_reinterpret_i64(v396)
					v398 = base.F64_mul(v397, v373)
					v399 = base.F64_add(v398, v397)
					if base.F64_lt(base.F64_abs(v399), float64(1)) != 0 {
						if base.F64_lt(v399, float64(0)) != 0 {
							v410 = float64(-1)
						} else {
							v410 = float64(1)
						}
						v411 = base.F64_add(v399, v410)
						v418 = base.F64_sub(base.F64_add(v411, base.F64_add(base.F64_add(v398, base.F64_sub(v397, v399)), base.F64_add(v399, base.F64_sub(v410, v411)))), v410)
						if base.F64_eq(v418, float64(0)) != 0 {
							v421 = base.F64_reinterpret_i64(v396 & int64(-9223372036854775807-1))
						} else {
							v421 = v418
						}
						v425 = v421
					} else {
						v425 = v399
					}
					v434 = base.F64_mul(v425, float64(2.2250738585072014e-308))
				}
				return v434
			} else {
				v436 = base.F64_reinterpret_i64(v381)
				v441 = base.F64_add(base.F64_mul(v436, v373), v436)
				return v441
			}
		} else {
			if base.Ui32(v300) <= base.Ui32(int32(968)) {
				if v203 != 0 {
					v309 = float64(-1)
				} else {
					v309 = float64(1)
				}
				return v309
			} else {
				if base.Ui32(v300) < base.Ui32(int32(1033)) {
					v322 = int32(0)
					v333 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947672, 0, 8)))
					v336 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947680, 0, 8)))
					v337 = base.F64_add(base.F64_mul(v294, v333), v336)
					v338 = base.F64_sub(v337, v336)
					v340 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947696, 0, 8)))
					v343 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947688, 0, 8)))
					v347 = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, v207), v293), base.F64_mul(l1, base.F64_add(base.F64_add(v288, base.F64_sub(v247, v289)), base.F64_sub(v289, v293)))), base.F64_add(base.F64_mul(v338, v340), base.F64_add(base.F64_mul(v338, v343), v294)))
					v348 = base.F64_mul(v347, v347)
					v351 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947728, 0, 8)))
					v354 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947720, 0, 8)))
					v358 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947712, 0, 8)))
					v361 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947704, 0, 8)))
					v364 = base.I64_reinterpret_f64(v337)
					v369 = base.I32_wrap_i64(v364) << (uint(int32(4)) % 32) & int32(2032)
					v370 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 15947784, 8)))
					v373 = base.F64_add(base.F64_mul(base.F64_mul(v348, v348), base.F64_add(base.F64_mul(v347, v351), v354)), base.F64_add(base.F64_mul(v348, base.F64_add(base.F64_mul(v347, v358), v361)), base.F64_add(v370, v347)))
					v376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+int32(15947792))), 0, 8)))
					v381 = v376 + (v364+base.I64_extend_i32_u(v203))<<(uint(int64(45))%64)
					if v322 == int32(0) {
						if v364&int64(2147483648) == int64(0) {
							v390 = base.F64_reinterpret_i64(v381 - int64(4544132024016830464))
							v434 = base.F64_mul(base.F64_add(base.F64_mul(v390, v373), v390), float64(5.486124068793689e+303))
						} else {
							v396 = v381 + int64(4602678819172646912)
							v397 = base.F64_reinterpret_i64(v396)
							v398 = base.F64_mul(v397, v373)
							v399 = base.F64_add(v398, v397)
							if base.F64_lt(base.F64_abs(v399), float64(1)) != 0 {
								if base.F64_lt(v399, float64(0)) != 0 {
									v410 = float64(-1)
								} else {
									v410 = float64(1)
								}
								v411 = base.F64_add(v399, v410)
								v418 = base.F64_sub(base.F64_add(v411, base.F64_add(base.F64_add(v398, base.F64_sub(v397, v399)), base.F64_add(v399, base.F64_sub(v410, v411)))), v410)
								if base.F64_eq(v418, float64(0)) != 0 {
									v421 = base.F64_reinterpret_i64(v396 & int64(-9223372036854775807-1))
								} else {
									v421 = v418
								}
								v425 = v421
							} else {
								v425 = v399
							}
							v434 = base.F64_mul(v425, float64(2.2250738585072014e-308))
						}
						return v434
					} else {
						v436 = base.F64_reinterpret_i64(v381)
						v441 = base.F64_add(base.F64_mul(v436, v373), v436)
						return v441
					}
				} else {
					if v295 < int64(0) {
						v317 = F___math_xflow(m, v203, float64(1.2882297539194267e-231))
						mBase = m.M
						return v317
					} else {
						v320 = F___math_xflow(m, v203, float64(3.105036184601418e+231))
						mBase = m.M
						return v320
					}
				}
			}
		}
	} else {
		v38 = int64(1)
		v39 = v19 << (uint(v38) % 64)
		if base.Ui64(int64(-9007199254740993)) <= base.Ui64(v39-v38) {
			v44 = float64(1)
			if v29 == int64(4607182418800017408) {
				v441 = v44
				return v441
			} else {
				if v39 == int64(0) {
					v441 = v44
					return v441
				} else {
					v52 = v29 << (uint(int64(1)) % 64)
					if base.B2i32(base.Ui64(v39) < base.Ui64(int64(-9007199254740991)))&base.B2i32(base.Ui64(v52) <= base.Ui64(int64(-9007199254740992))) == int32(0) {
						return base.F64_add(l0, l1)
					} else {
						if v52 == int64(9214364837600034816) {
							v441 = v44
							return v441
						} else {
							if base.B2i32(v19 < int64(0))^base.B2i32(base.Ui64(v52) < base.Ui64(int64(9214364837600034816))) != 0 {
								v69 = float64(0)
							} else {
								v69 = base.F64_mul(l1, l1)
							}
							return v69
						}
					}
				}
			}
		} else {
			v71 = int64(1)
			if base.Ui64(int64(-9007199254740993)) <= base.Ui64(v29<<(uint(v71)%64)-v71) {
				v77 = base.F64_mul(l0, l0)
				if v29 < int64(0) {
					v88 = base.I32_wrap_i64(int64(base.Ui64(v19)>>(uint(int64(52))%64))) & int32(2047)
					if base.Ui32(v88) < base.Ui32(int32(1023)) {
						v112 = int32(0)
					} else {
						if base.Ui32(int32(1075)) < base.Ui32(v88) {
							v112 = int32(2)
						} else {
							v95 = int64(1)
							v99 = v95 << (uint(base.I64_extend_i32_u(int32(1075)-v88)) % 64)
							if (v99-v95)&v19 != int64(0) {
								v112 = int32(0)
							} else {
								if v19&v99 == int64(0) {
									v110 = int32(2)
								} else {
									v110 = int32(1)
								}
								v112 = v110
							}
						}
					}
					if v112 == int32(1) {
						v115 = base.F64_neg(v77)
					} else {
						v115 = v77
					}
					v116 = v115
				} else {
					v116 = v77
				}
				if int64(0) <= v19 {
					v441 = v116
					return v441
				} else {
					return base.F64_div(float64(1), v116)
				}
			} else {
				if v29 < int64(0) {
					v131 = base.I32_wrap_i64(int64(base.Ui64(v19)>>(uint(int64(52))%64))) & int32(2047)
					if base.Ui32(v131) < base.Ui32(int32(1023)) {
						v155 = int32(0)
					} else {
						if base.Ui32(int32(1075)) < base.Ui32(v131) {
							v155 = int32(2)
						} else {
							v138 = int64(1)
							v142 = v138 << (uint(base.I64_extend_i32_u(int32(1075)-v131)) % 64)
							if (v142-v138)&v19 != int64(0) {
								v155 = int32(0)
							} else {
								if v19&v142 == int64(0) {
									v153 = int32(2)
								} else {
									v153 = int32(1)
								}
								v155 = v153
							}
						}
					}
					if v155 == int32(0) {
						v158 = base.F64_sub(l0, l0)
						return base.F64_div(v158, v158)
					} else {
						if v155 == int32(1) {
							v165 = int32(262144)
						} else {
							v165 = int32(0)
						}
						v171 = base.I64_reinterpret_f64(l0) & int64(9223372036854775807)
						v172 = v32 & int32(2047)
						v173 = v165
						if base.Ui32(v26) <= base.Ui32(int32(-129)) {
							v176 = float64(1)
							if v171 == int64(4607182418800017408) {
								v441 = v176
								return v441
							} else {
								if base.Ui32(v24) < base.Ui32(int32(958)) {
									v441 = v176
									return v441
								} else {
									if base.B2i32(v19 < int64(0)) != base.B2i32(base.Ui64(int64(4607182418800017408)) < base.Ui64(v171)) {
										v188 = F___math_xflow(m, int32(0), float64(3.105036184601418e+231))
										mBase = m.M
										return v188
									} else {
										v192 = F___math_xflow(m, int32(0), float64(1.2882297539194267e-231))
										mBase = m.M
										return v192
									}
								}
							}
						} else {
							if v172 != 0 {
								v201 = v171
								v203 = v173
							} else {
								v201 = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&int64(9223372036854775807) - int64(234187180623265792)
								v203 = v173
							}
							v205 = int64(-134217728)
							v207 = base.F64_reinterpret_i64(v19 & v205)
							v209 = v201 - int64(4604531861337669632)
							v212 = v201 - v209&int64(-4503599627370496)
							v217 = base.F64_reinterpret_i64((v212 + int64(2147483648)) & int64(-4294967296))
							v224 = base.I32_wrap_i64(int64(base.Ui64(v209)>>(uint(int64(45))%64))) & int32(127) << (uint(int32(5)) % 32)
							v225 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 15943576, 8)))
							v228 = base.F64_add(base.F64_mul(v217, v225), float64(-1))
							v230 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943520, 0, 8)))
							v231 = base.F64_mul(v228, v230)
							v232 = base.F64_mul(v228, v231)
							v233 = int64(52)
							v236 = base.F64_convert_i32_s(base.I32_wrap_i64(v209 >> (uint(v233) % 64)))
							v238 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943504, 0, 8)))
							v240 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 15943592, 8)))
							v241 = base.F64_add(base.F64_mul(v236, v238), v240)
							v244 = base.F64_mul(v225, base.F64_sub(base.F64_reinterpret_i64(v212), v217))
							v245 = base.F64_add(v228, v244)
							v246 = base.F64_add(v241, v245)
							v247 = base.F64_add(v232, v246)
							v250 = base.F64_mul(v230, v245)
							v254 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943512, 0, 8)))
							v256 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 15943600, 8)))
							v263 = base.F64_mul(v245, v250)
							v266 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943568, 0, 8)))
							v269 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943560, 0, 8)))
							v273 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943552, 0, 8)))
							v276 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943544, 0, 8)))
							v281 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943536, 0, 8)))
							v284 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943528, 0, 8)))
							v288 = base.F64_add(base.F64_add(base.F64_add(v232, base.F64_sub(v246, v247)), base.F64_add(base.F64_mul(v244, base.F64_add(v231, v250)), base.F64_add(base.F64_add(base.F64_mul(v236, v254), v256), base.F64_add(v245, base.F64_sub(v241, v246))))), base.F64_mul(base.F64_mul(v245, v263), base.F64_add(base.F64_mul(v263, base.F64_add(base.F64_mul(v263, base.F64_add(base.F64_mul(v245, v266), v269)), base.F64_add(base.F64_mul(v245, v273), v276))), base.F64_add(base.F64_mul(v245, v281), v284))))
							v289 = base.F64_add(v247, v288)
							v293 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(v289) & v205)
							v294 = base.F64_mul(v207, v293)
							v295 = base.I64_reinterpret_f64(v294)
							v300 = base.I32_wrap_i64(int64(base.Ui64(v295)>>(uint(v233)%64))) & int32(2047)
							if base.Ui32(v300-int32(969)) < base.Ui32(int32(63)) {
								v322 = v300
								v333 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947672, 0, 8)))
								v336 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947680, 0, 8)))
								v337 = base.F64_add(base.F64_mul(v294, v333), v336)
								v338 = base.F64_sub(v337, v336)
								v340 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947696, 0, 8)))
								v343 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947688, 0, 8)))
								v347 = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, v207), v293), base.F64_mul(l1, base.F64_add(base.F64_add(v288, base.F64_sub(v247, v289)), base.F64_sub(v289, v293)))), base.F64_add(base.F64_mul(v338, v340), base.F64_add(base.F64_mul(v338, v343), v294)))
								v348 = base.F64_mul(v347, v347)
								v351 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947728, 0, 8)))
								v354 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947720, 0, 8)))
								v358 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947712, 0, 8)))
								v361 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947704, 0, 8)))
								v364 = base.I64_reinterpret_f64(v337)
								v369 = base.I32_wrap_i64(v364) << (uint(int32(4)) % 32) & int32(2032)
								v370 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 15947784, 8)))
								v373 = base.F64_add(base.F64_mul(base.F64_mul(v348, v348), base.F64_add(base.F64_mul(v347, v351), v354)), base.F64_add(base.F64_mul(v348, base.F64_add(base.F64_mul(v347, v358), v361)), base.F64_add(v370, v347)))
								v376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+int32(15947792))), 0, 8)))
								v381 = v376 + (v364+base.I64_extend_i32_u(v203))<<(uint(int64(45))%64)
								if v322 == int32(0) {
									if v364&int64(2147483648) == int64(0) {
										v390 = base.F64_reinterpret_i64(v381 - int64(4544132024016830464))
										v434 = base.F64_mul(base.F64_add(base.F64_mul(v390, v373), v390), float64(5.486124068793689e+303))
									} else {
										v396 = v381 + int64(4602678819172646912)
										v397 = base.F64_reinterpret_i64(v396)
										v398 = base.F64_mul(v397, v373)
										v399 = base.F64_add(v398, v397)
										if base.F64_lt(base.F64_abs(v399), float64(1)) != 0 {
											if base.F64_lt(v399, float64(0)) != 0 {
												v410 = float64(-1)
											} else {
												v410 = float64(1)
											}
											v411 = base.F64_add(v399, v410)
											v418 = base.F64_sub(base.F64_add(v411, base.F64_add(base.F64_add(v398, base.F64_sub(v397, v399)), base.F64_add(v399, base.F64_sub(v410, v411)))), v410)
											if base.F64_eq(v418, float64(0)) != 0 {
												v421 = base.F64_reinterpret_i64(v396 & int64(-9223372036854775807-1))
											} else {
												v421 = v418
											}
											v425 = v421
										} else {
											v425 = v399
										}
										v434 = base.F64_mul(v425, float64(2.2250738585072014e-308))
									}
									return v434
								} else {
									v436 = base.F64_reinterpret_i64(v381)
									v441 = base.F64_add(base.F64_mul(v436, v373), v436)
									return v441
								}
							} else {
								if base.Ui32(v300) <= base.Ui32(int32(968)) {
									if v203 != 0 {
										v309 = float64(-1)
									} else {
										v309 = float64(1)
									}
									return v309
								} else {
									if base.Ui32(v300) < base.Ui32(int32(1033)) {
										v322 = int32(0)
										v333 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947672, 0, 8)))
										v336 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947680, 0, 8)))
										v337 = base.F64_add(base.F64_mul(v294, v333), v336)
										v338 = base.F64_sub(v337, v336)
										v340 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947696, 0, 8)))
										v343 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947688, 0, 8)))
										v347 = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, v207), v293), base.F64_mul(l1, base.F64_add(base.F64_add(v288, base.F64_sub(v247, v289)), base.F64_sub(v289, v293)))), base.F64_add(base.F64_mul(v338, v340), base.F64_add(base.F64_mul(v338, v343), v294)))
										v348 = base.F64_mul(v347, v347)
										v351 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947728, 0, 8)))
										v354 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947720, 0, 8)))
										v358 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947712, 0, 8)))
										v361 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947704, 0, 8)))
										v364 = base.I64_reinterpret_f64(v337)
										v369 = base.I32_wrap_i64(v364) << (uint(int32(4)) % 32) & int32(2032)
										v370 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 15947784, 8)))
										v373 = base.F64_add(base.F64_mul(base.F64_mul(v348, v348), base.F64_add(base.F64_mul(v347, v351), v354)), base.F64_add(base.F64_mul(v348, base.F64_add(base.F64_mul(v347, v358), v361)), base.F64_add(v370, v347)))
										v376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+int32(15947792))), 0, 8)))
										v381 = v376 + (v364+base.I64_extend_i32_u(v203))<<(uint(int64(45))%64)
										if v322 == int32(0) {
											if v364&int64(2147483648) == int64(0) {
												v390 = base.F64_reinterpret_i64(v381 - int64(4544132024016830464))
												v434 = base.F64_mul(base.F64_add(base.F64_mul(v390, v373), v390), float64(5.486124068793689e+303))
											} else {
												v396 = v381 + int64(4602678819172646912)
												v397 = base.F64_reinterpret_i64(v396)
												v398 = base.F64_mul(v397, v373)
												v399 = base.F64_add(v398, v397)
												if base.F64_lt(base.F64_abs(v399), float64(1)) != 0 {
													if base.F64_lt(v399, float64(0)) != 0 {
														v410 = float64(-1)
													} else {
														v410 = float64(1)
													}
													v411 = base.F64_add(v399, v410)
													v418 = base.F64_sub(base.F64_add(v411, base.F64_add(base.F64_add(v398, base.F64_sub(v397, v399)), base.F64_add(v399, base.F64_sub(v410, v411)))), v410)
													if base.F64_eq(v418, float64(0)) != 0 {
														v421 = base.F64_reinterpret_i64(v396 & int64(-9223372036854775807-1))
													} else {
														v421 = v418
													}
													v425 = v421
												} else {
													v425 = v399
												}
												v434 = base.F64_mul(v425, float64(2.2250738585072014e-308))
											}
											return v434
										} else {
											v436 = base.F64_reinterpret_i64(v381)
											v441 = base.F64_add(base.F64_mul(v436, v373), v436)
											return v441
										}
									} else {
										if v295 < int64(0) {
											v317 = F___math_xflow(m, v203, float64(1.2882297539194267e-231))
											mBase = m.M
											return v317
										} else {
											v320 = F___math_xflow(m, v203, float64(3.105036184601418e+231))
											mBase = m.M
											return v320
										}
									}
								}
							}
						}
					}
				} else {
					v171 = v29
					v172 = v32
					v173 = v6
					if base.Ui32(v26) <= base.Ui32(int32(-129)) {
						v176 = float64(1)
						if v171 == int64(4607182418800017408) {
							v441 = v176
							return v441
						} else {
							if base.Ui32(v24) < base.Ui32(int32(958)) {
								v441 = v176
								return v441
							} else {
								if base.B2i32(v19 < int64(0)) != base.B2i32(base.Ui64(int64(4607182418800017408)) < base.Ui64(v171)) {
									v188 = F___math_xflow(m, int32(0), float64(3.105036184601418e+231))
									mBase = m.M
									return v188
								} else {
									v192 = F___math_xflow(m, int32(0), float64(1.2882297539194267e-231))
									mBase = m.M
									return v192
								}
							}
						}
					} else {
						if v172 != 0 {
							v201 = v171
							v203 = v173
						} else {
							v201 = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&int64(9223372036854775807) - int64(234187180623265792)
							v203 = v173
						}
						v205 = int64(-134217728)
						v207 = base.F64_reinterpret_i64(v19 & v205)
						v209 = v201 - int64(4604531861337669632)
						v212 = v201 - v209&int64(-4503599627370496)
						v217 = base.F64_reinterpret_i64((v212 + int64(2147483648)) & int64(-4294967296))
						v224 = base.I32_wrap_i64(int64(base.Ui64(v209)>>(uint(int64(45))%64))) & int32(127) << (uint(int32(5)) % 32)
						v225 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 15943576, 8)))
						v228 = base.F64_add(base.F64_mul(v217, v225), float64(-1))
						v230 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943520, 0, 8)))
						v231 = base.F64_mul(v228, v230)
						v232 = base.F64_mul(v228, v231)
						v233 = int64(52)
						v236 = base.F64_convert_i32_s(base.I32_wrap_i64(v209 >> (uint(v233) % 64)))
						v238 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943504, 0, 8)))
						v240 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 15943592, 8)))
						v241 = base.F64_add(base.F64_mul(v236, v238), v240)
						v244 = base.F64_mul(v225, base.F64_sub(base.F64_reinterpret_i64(v212), v217))
						v245 = base.F64_add(v228, v244)
						v246 = base.F64_add(v241, v245)
						v247 = base.F64_add(v232, v246)
						v250 = base.F64_mul(v230, v245)
						v254 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943512, 0, 8)))
						v256 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 15943600, 8)))
						v263 = base.F64_mul(v245, v250)
						v266 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943568, 0, 8)))
						v269 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943560, 0, 8)))
						v273 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943552, 0, 8)))
						v276 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943544, 0, 8)))
						v281 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943536, 0, 8)))
						v284 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15943528, 0, 8)))
						v288 = base.F64_add(base.F64_add(base.F64_add(v232, base.F64_sub(v246, v247)), base.F64_add(base.F64_mul(v244, base.F64_add(v231, v250)), base.F64_add(base.F64_add(base.F64_mul(v236, v254), v256), base.F64_add(v245, base.F64_sub(v241, v246))))), base.F64_mul(base.F64_mul(v245, v263), base.F64_add(base.F64_mul(v263, base.F64_add(base.F64_mul(v263, base.F64_add(base.F64_mul(v245, v266), v269)), base.F64_add(base.F64_mul(v245, v273), v276))), base.F64_add(base.F64_mul(v245, v281), v284))))
						v289 = base.F64_add(v247, v288)
						v293 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(v289) & v205)
						v294 = base.F64_mul(v207, v293)
						v295 = base.I64_reinterpret_f64(v294)
						v300 = base.I32_wrap_i64(int64(base.Ui64(v295)>>(uint(v233)%64))) & int32(2047)
						if base.Ui32(v300-int32(969)) < base.Ui32(int32(63)) {
							v322 = v300
							v333 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947672, 0, 8)))
							v336 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947680, 0, 8)))
							v337 = base.F64_add(base.F64_mul(v294, v333), v336)
							v338 = base.F64_sub(v337, v336)
							v340 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947696, 0, 8)))
							v343 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947688, 0, 8)))
							v347 = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, v207), v293), base.F64_mul(l1, base.F64_add(base.F64_add(v288, base.F64_sub(v247, v289)), base.F64_sub(v289, v293)))), base.F64_add(base.F64_mul(v338, v340), base.F64_add(base.F64_mul(v338, v343), v294)))
							v348 = base.F64_mul(v347, v347)
							v351 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947728, 0, 8)))
							v354 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947720, 0, 8)))
							v358 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947712, 0, 8)))
							v361 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947704, 0, 8)))
							v364 = base.I64_reinterpret_f64(v337)
							v369 = base.I32_wrap_i64(v364) << (uint(int32(4)) % 32) & int32(2032)
							v370 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 15947784, 8)))
							v373 = base.F64_add(base.F64_mul(base.F64_mul(v348, v348), base.F64_add(base.F64_mul(v347, v351), v354)), base.F64_add(base.F64_mul(v348, base.F64_add(base.F64_mul(v347, v358), v361)), base.F64_add(v370, v347)))
							v376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+int32(15947792))), 0, 8)))
							v381 = v376 + (v364+base.I64_extend_i32_u(v203))<<(uint(int64(45))%64)
							if v322 == int32(0) {
								if v364&int64(2147483648) == int64(0) {
									v390 = base.F64_reinterpret_i64(v381 - int64(4544132024016830464))
									v434 = base.F64_mul(base.F64_add(base.F64_mul(v390, v373), v390), float64(5.486124068793689e+303))
								} else {
									v396 = v381 + int64(4602678819172646912)
									v397 = base.F64_reinterpret_i64(v396)
									v398 = base.F64_mul(v397, v373)
									v399 = base.F64_add(v398, v397)
									if base.F64_lt(base.F64_abs(v399), float64(1)) != 0 {
										if base.F64_lt(v399, float64(0)) != 0 {
											v410 = float64(-1)
										} else {
											v410 = float64(1)
										}
										v411 = base.F64_add(v399, v410)
										v418 = base.F64_sub(base.F64_add(v411, base.F64_add(base.F64_add(v398, base.F64_sub(v397, v399)), base.F64_add(v399, base.F64_sub(v410, v411)))), v410)
										if base.F64_eq(v418, float64(0)) != 0 {
											v421 = base.F64_reinterpret_i64(v396 & int64(-9223372036854775807-1))
										} else {
											v421 = v418
										}
										v425 = v421
									} else {
										v425 = v399
									}
									v434 = base.F64_mul(v425, float64(2.2250738585072014e-308))
								}
								return v434
							} else {
								v436 = base.F64_reinterpret_i64(v381)
								v441 = base.F64_add(base.F64_mul(v436, v373), v436)
								return v441
							}
						} else {
							if base.Ui32(v300) <= base.Ui32(int32(968)) {
								if v203 != 0 {
									v309 = float64(-1)
								} else {
									v309 = float64(1)
								}
								return v309
							} else {
								if base.Ui32(v300) < base.Ui32(int32(1033)) {
									v322 = int32(0)
									v333 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947672, 0, 8)))
									v336 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947680, 0, 8)))
									v337 = base.F64_add(base.F64_mul(v294, v333), v336)
									v338 = base.F64_sub(v337, v336)
									v340 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947696, 0, 8)))
									v343 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947688, 0, 8)))
									v347 = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, v207), v293), base.F64_mul(l1, base.F64_add(base.F64_add(v288, base.F64_sub(v247, v289)), base.F64_sub(v289, v293)))), base.F64_add(base.F64_mul(v338, v340), base.F64_add(base.F64_mul(v338, v343), v294)))
									v348 = base.F64_mul(v347, v347)
									v351 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947728, 0, 8)))
									v354 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947720, 0, 8)))
									v358 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947712, 0, 8)))
									v361 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947704, 0, 8)))
									v364 = base.I64_reinterpret_f64(v337)
									v369 = base.I32_wrap_i64(v364) << (uint(int32(4)) % 32) & int32(2032)
									v370 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 15947784, 8)))
									v373 = base.F64_add(base.F64_mul(base.F64_mul(v348, v348), base.F64_add(base.F64_mul(v347, v351), v354)), base.F64_add(base.F64_mul(v348, base.F64_add(base.F64_mul(v347, v358), v361)), base.F64_add(v370, v347)))
									v376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+int32(15947792))), 0, 8)))
									v381 = v376 + (v364+base.I64_extend_i32_u(v203))<<(uint(int64(45))%64)
									if v322 == int32(0) {
										if v364&int64(2147483648) == int64(0) {
											v390 = base.F64_reinterpret_i64(v381 - int64(4544132024016830464))
											v434 = base.F64_mul(base.F64_add(base.F64_mul(v390, v373), v390), float64(5.486124068793689e+303))
										} else {
											v396 = v381 + int64(4602678819172646912)
											v397 = base.F64_reinterpret_i64(v396)
											v398 = base.F64_mul(v397, v373)
											v399 = base.F64_add(v398, v397)
											if base.F64_lt(base.F64_abs(v399), float64(1)) != 0 {
												if base.F64_lt(v399, float64(0)) != 0 {
													v410 = float64(-1)
												} else {
													v410 = float64(1)
												}
												v411 = base.F64_add(v399, v410)
												v418 = base.F64_sub(base.F64_add(v411, base.F64_add(base.F64_add(v398, base.F64_sub(v397, v399)), base.F64_add(v399, base.F64_sub(v410, v411)))), v410)
												if base.F64_eq(v418, float64(0)) != 0 {
													v421 = base.F64_reinterpret_i64(v396 & int64(-9223372036854775807-1))
												} else {
													v421 = v418
												}
												v425 = v421
											} else {
												v425 = v399
											}
											v434 = base.F64_mul(v425, float64(2.2250738585072014e-308))
										}
										return v434
									} else {
										v436 = base.F64_reinterpret_i64(v381)
										v441 = base.F64_add(base.F64_mul(v436, v373), v436)
										return v441
									}
								} else {
									if v295 < int64(0) {
										v317 = F___math_xflow(m, v203, float64(1.2882297539194267e-231))
										mBase = m.M
										return v317
									} else {
										v320 = F___math_xflow(m, v203, float64(3.105036184601418e+231))
										mBase = m.M
										return v320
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
func F_process_optimizer_costs(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int64
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473056, 0, 4)))
	if v11 == int32(27473060) {
		v38 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return v38
L2:
	;
	if v11 == int32(0) {
		v38 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = v3
	v19 = v11
	goto L4
L4:
	;
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v21
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	v26 = m.T0[l0].(func(*base.Module, int32, int32, int32) int32)(m, v8+int32(8), v25, l1)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v38 = base.B2i32(v30 != int32(0))
	goto L1
L6:
	;
	goto L5
L7:
	;
	return int32(0)
L8:
	;
	v30 = v26 | v18
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	if v31 == int32(27473060) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	if v31 != 0 {
		v18 = v30
		v19 = v31
		goto L4
	} else {
		goto L10
	}
L10:
	;
	goto L6
}
func F_protect_against_repair_crash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int64
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = int32(1)
	v8 = int32(3)
	if l2 != 0 {
		v12 = int32(2)
	} else {
		v12 = v8
	}
	v13 = F__ma_flush_table_files(m, l0, v8, v8, v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v104 = v7
			return v104
		} else {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1534, 1))))
			if v17 != 0 {
				v19 = F__ma_state_info_write(m, v6, int32(7))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					if v19 != 0 {
						v104 = v7
						return v104
					} else {
						v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999193, 0, 1))))
						if v22 == int32(0) {
							v104 = int32(0)
							return v104
						} else {
							v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 992, 1))))
							if v25 == int32(0) {
								v104 = int32(0)
								return v104
							} else {
								v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2812, 1))))
								if v28&int32(4) == int32(0) {
									v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 336, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 336, 4))) = v34 | int32(1026)
									v38 = m.G1
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(368))), 0, 4)))
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1204, 4))) = v43
									v45 = int32(1)
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v46 | v45
									v51 = F__ma_state_info_write(m, v6, int32(5))
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return int32(0)
									} else {
										if v51 != 0 {
											v104 = v45
											return v104
										} else {
											v53 = v45
											v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999328, 0, 4)))
											if v55 == int32(1) {
												v61 = int32(27392998)
												v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
												v66 = v62*int32(1048800) + int32(20051232)
												v67 = F___pthread_mutex_lock(m, v66)
												mBase = m.M
												v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
												if v69 != v62 {
													v72 = v66
													for {
														v74 = F___pthread_mutex_unlock(m, v72)
														mBase = m.M
														v75 = int32(27392998)
														v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
														v80 = v76*int32(1048800) + int32(20051232)
														v81 = F___pthread_mutex_lock(m, v80)
														mBase = m.M
														v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
														if v76 != v83 {
															v72 = v80
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
												v94 = F___pthread_mutex_unlock(m, v91+int32(1048704))
												mBase = m.M
												v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 224, 8)))
												v96 = int32(0)
												v98 = F__ma_update_state_lsns(m, v6, v89, v95, v96, v96)
												mBase = m.M
												v99 = m.ExcPending
												if v99 != 0 {
													return int32(0)
												} else {
													if v98 != 0 {
														v104 = v53
														return v104
													} else {
														v100 = F__ma_sync_table_files(m, l0)
														mBase = m.M
														v101 = m.ExcPending
														if v101 != 0 {
															return int32(0)
														} else {
															if v100 != 0 {
																v104 = v53
															} else {
																v104 = int32(0)
															}
															return v104
														}
													}
												}
											} else {
												v100 = F__ma_sync_table_files(m, l0)
												mBase = m.M
												v101 = m.ExcPending
												if v101 != 0 {
													return int32(0)
												} else {
													if v100 != 0 {
														v104 = v53
													} else {
														v104 = int32(0)
													}
													return v104
												}
											}
										}
									}
								} else {
									v53 = v7
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999328, 0, 4)))
									if v55 == int32(1) {
										v61 = int32(27392998)
										v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
										v66 = v62*int32(1048800) + int32(20051232)
										v67 = F___pthread_mutex_lock(m, v66)
										mBase = m.M
										v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
										if v69 != v62 {
											v72 = v66
											for {
												v74 = F___pthread_mutex_unlock(m, v72)
												mBase = m.M
												v75 = int32(27392998)
												v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
												v80 = v76*int32(1048800) + int32(20051232)
												v81 = F___pthread_mutex_lock(m, v80)
												mBase = m.M
												v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
												if v76 != v83 {
													v72 = v80
													continue
												} else {
													break
												}
												break
											}
										} else {
										}
										v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
										v94 = F___pthread_mutex_unlock(m, v91+int32(1048704))
										mBase = m.M
										v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 224, 8)))
										v96 = int32(0)
										v98 = F__ma_update_state_lsns(m, v6, v89, v95, v96, v96)
										mBase = m.M
										v99 = m.ExcPending
										if v99 != 0 {
											return int32(0)
										} else {
											if v98 != 0 {
												v104 = v53
												return v104
											} else {
												v100 = F__ma_sync_table_files(m, l0)
												mBase = m.M
												v101 = m.ExcPending
												if v101 != 0 {
													return int32(0)
												} else {
													if v100 != 0 {
														v104 = v53
													} else {
														v104 = int32(0)
													}
													return v104
												}
											}
										}
									} else {
										v100 = F__ma_sync_table_files(m, l0)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											if v100 != 0 {
												v104 = v53
											} else {
												v104 = int32(0)
											}
											return v104
										}
									}
								}
							}
						}
					}
				}
			} else {
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999193, 0, 1))))
				if v22 == int32(0) {
					v104 = int32(0)
					return v104
				} else {
					v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 992, 1))))
					if v25 == int32(0) {
						v104 = int32(0)
						return v104
					} else {
						v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2812, 1))))
						if v28&int32(4) == int32(0) {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 336, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 336, 4))) = v34 | int32(1026)
							v38 = m.G1
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(368))), 0, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1204, 4))) = v43
							v45 = int32(1)
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v46 | v45
							v51 = F__ma_state_info_write(m, v6, int32(5))
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								if v51 != 0 {
									v104 = v45
									return v104
								} else {
									v53 = v45
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999328, 0, 4)))
									if v55 == int32(1) {
										v61 = int32(27392998)
										v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
										v66 = v62*int32(1048800) + int32(20051232)
										v67 = F___pthread_mutex_lock(m, v66)
										mBase = m.M
										v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
										if v69 != v62 {
											v72 = v66
											for {
												v74 = F___pthread_mutex_unlock(m, v72)
												mBase = m.M
												v75 = int32(27392998)
												v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
												v80 = v76*int32(1048800) + int32(20051232)
												v81 = F___pthread_mutex_lock(m, v80)
												mBase = m.M
												v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
												if v76 != v83 {
													v72 = v80
													continue
												} else {
													break
												}
												break
											}
										} else {
										}
										v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
										v94 = F___pthread_mutex_unlock(m, v91+int32(1048704))
										mBase = m.M
										v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 224, 8)))
										v96 = int32(0)
										v98 = F__ma_update_state_lsns(m, v6, v89, v95, v96, v96)
										mBase = m.M
										v99 = m.ExcPending
										if v99 != 0 {
											return int32(0)
										} else {
											if v98 != 0 {
												v104 = v53
												return v104
											} else {
												v100 = F__ma_sync_table_files(m, l0)
												mBase = m.M
												v101 = m.ExcPending
												if v101 != 0 {
													return int32(0)
												} else {
													if v100 != 0 {
														v104 = v53
													} else {
														v104 = int32(0)
													}
													return v104
												}
											}
										}
									} else {
										v100 = F__ma_sync_table_files(m, l0)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											if v100 != 0 {
												v104 = v53
											} else {
												v104 = int32(0)
											}
											return v104
										}
									}
								}
							}
						} else {
							v53 = v7
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999328, 0, 4)))
							if v55 == int32(1) {
								v61 = int32(27392998)
								v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
								v66 = v62*int32(1048800) + int32(20051232)
								v67 = F___pthread_mutex_lock(m, v66)
								mBase = m.M
								v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
								if v69 != v62 {
									v72 = v66
									for {
										v74 = F___pthread_mutex_unlock(m, v72)
										mBase = m.M
										v75 = int32(27392998)
										v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
										v80 = v76*int32(1048800) + int32(20051232)
										v81 = F___pthread_mutex_lock(m, v80)
										mBase = m.M
										v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
										if v76 != v83 {
											v72 = v80
											continue
										} else {
											break
										}
										break
									}
								} else {
								}
								v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
								v94 = F___pthread_mutex_unlock(m, v91+int32(1048704))
								mBase = m.M
								v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 224, 8)))
								v96 = int32(0)
								v98 = F__ma_update_state_lsns(m, v6, v89, v95, v96, v96)
								mBase = m.M
								v99 = m.ExcPending
								if v99 != 0 {
									return int32(0)
								} else {
									if v98 != 0 {
										v104 = v53
										return v104
									} else {
										v100 = F__ma_sync_table_files(m, l0)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											if v100 != 0 {
												v104 = v53
											} else {
												v104 = int32(0)
											}
											return v104
										}
									}
								}
							} else {
								v100 = F__ma_sync_table_files(m, l0)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									return int32(0)
								} else {
									if v100 != 0 {
										v104 = v53
									} else {
										v104 = int32(0)
									}
									return v104
								}
							}
						}
					}
				}
			}
		}
	}
}
