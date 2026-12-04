package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13MYSQL_BIN_LOG15write_table_mapEP3THDP5TABLE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v156 int64
	_ = v156
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v175 int64
	_ = v175
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int64
	_ = v220
	var v223, v223__h uint64
	_, _ = v223, v223__h
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v497 int64
	_ = v497
	var v506 int32
	_ = v506
	var v513 int32
	_ = v513
	var v516 int64
	_ = v516
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v537 int32
	_ = v537
	var v538 int64
	_ = v538
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v572 int32
	_ = v572
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v601 int32
	_ = v601
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v630 int32
	_ = v630
	var v633 int64
	_ = v633
	var v642 int32
	_ = v642
	var v649 int32
	_ = v649
	var v652 int64
	_ = v652
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v683 int64
	_ = v683
	var v692 int32
	_ = v692
	var v699 int32
	_ = v699
	var v702 int64
	_ = v702
	var v707 int32
	_ = v707
	var v711 int32
	_ = v711
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v722 int32
	_ = v722
	var v723 int64
	_ = v723
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v757 int32
	_ = v757
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v785 int32
	_ = v785
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v817 int64
	_ = v817
	var v826 int32
	_ = v826
	var v833 int32
	_ = v833
	var v836 int64
	_ = v836
	var v841 int32
	_ = v841
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v866 int32
	_ = v866
	var v870 int32
	_ = v870
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v879 int64
	_ = v879
	var v888 int32
	_ = v888
	var v895 int32
	_ = v895
	var v898 int64
	_ = v898
	var v903 int32
	_ = v903
	var v907 int32
	_ = v907
	var v911 int32
	_ = v911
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
	var v927 int64
	_ = v927
	var v930 int32
	_ = v930
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v943 int32
	_ = v943
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v958 int32
	_ = v958
	var v978 int32
	_ = v978
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v998 int32
	_ = v998
	var v1004 int32
	_ = v1004
	var v1007 int64
	_ = v1007
	var v1016 int32
	_ = v1016
	var v1023 int32
	_ = v1023
	var v1026 int64
	_ = v1026
	var v1031 int32
	_ = v1031
	var v1035 int32
	_ = v1035
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1046 int32
	_ = v1046
	var v1059 int32
	_ = v1059
	var v1064 int32
	_ = v1064
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1071 int64
	_ = v1071
	var v1080 int32
	_ = v1080
	var v1087 int32
	_ = v1087
	var v1090 int64
	_ = v1090
	var v1095 int32
	_ = v1095
	var v1099 int32
	_ = v1099
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1107 int32
	_ = v1107
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1140 int32
	_ = v1140
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1147 int32
	_ = v1147
	var v1150 int64
	_ = v1150
	var v1159 int32
	_ = v1159
	var v1166 int32
	_ = v1166
	var v1169 int64
	_ = v1169
	var v1174 int32
	_ = v1174
	var v1178 int32
	_ = v1178
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1203 int32
	_ = v1203
	var v1204 int64
	_ = v1204
	var v1207 int32
	_ = v1207
	var v1210 int32
	_ = v1210
	var v1212 int32
	_ = v1212
	var v1214 int32
	_ = v1214
	var v1220 int32
	_ = v1220
	var v1222 int32
	_ = v1222
	var v1225 int32
	_ = v1225
	var v1228 int32
	_ = v1228
	var v1230 int32
	_ = v1230
	var v1232 int32
	_ = v1232
	var v1238 int32
	_ = v1238
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1245 int32
	_ = v1245
	var v1265 int32
	_ = v1265
	var v1275 int32
	_ = v1275
	var v1276 int32
	_ = v1276
	var v1277 int32
	_ = v1277
	var v1279 int32
	_ = v1279
	var v1281 int32
	_ = v1281
	var v1285 int32
	_ = v1285
	var v1291 int32
	_ = v1291
	var v1294 int64
	_ = v1294
	var v1303 int32
	_ = v1303
	var v1310 int32
	_ = v1310
	var v1313 int64
	_ = v1313
	var v1318 int32
	_ = v1318
	var v1322 int32
	_ = v1322
	var v1326 int32
	_ = v1326
	var v1327 int32
	_ = v1327
	var v1333 int32
	_ = v1333
	var v1346 int32
	_ = v1346
	var v1351 int32
	_ = v1351
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1358 int64
	_ = v1358
	var v1367 int32
	_ = v1367
	var v1374 int32
	_ = v1374
	var v1377 int64
	_ = v1377
	var v1382 int32
	_ = v1382
	var v1386 int32
	_ = v1386
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1394 int32
	_ = v1394
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1399 int32
	_ = v1399
	var v1400 int32
	_ = v1400
	var v1401 int32
	_ = v1401
	var v1423 int32
	_ = v1423
	var v1424 int32
	_ = v1424
	var v1427 int32
	_ = v1427
	var v1431 int32
	_ = v1431
	var v1432 int32
	_ = v1432
	var v1434 int32
	_ = v1434
	var v1437 int64
	_ = v1437
	var v1446 int32
	_ = v1446
	var v1453 int32
	_ = v1453
	var v1456 int64
	_ = v1456
	var v1461 int32
	_ = v1461
	var v1465 int32
	_ = v1465
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1472 int32
	_ = v1472
	var v1490 int32
	_ = v1490
	var v1491 int64
	_ = v1491
	var v1494 int32
	_ = v1494
	var v1497 int32
	_ = v1497
	var v1499 int32
	_ = v1499
	var v1501 int32
	_ = v1501
	var v1507 int32
	_ = v1507
	var v1509 int32
	_ = v1509
	var v1512 int32
	_ = v1512
	var v1515 int32
	_ = v1515
	var v1517 int32
	_ = v1517
	var v1519 int32
	_ = v1519
	var v1525 int32
	_ = v1525
	var v1529 int32
	_ = v1529
	var v1531 int32
	_ = v1531
	var v1533 int32
	_ = v1533
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
	var v1539 int32
	_ = v1539
	var v1542 int32
	_ = v1542
	var v1543 int32
	_ = v1543
	var v1549 int32
	_ = v1549
	var v1558 int32
	_ = v1558
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1568 int32
	_ = v1568
	var v1569 int32
	_ = v1569
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1579 int32
	_ = v1579
	var v1580 int32
	_ = v1580
	var v1581 int32
	_ = v1581
	var v1582 int32
	_ = v1582
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1602 int32
	_ = v1602
	var v1607 int32
	_ = v1607
	var v1623 int32
	_ = v1623
	var v1638 int32
	_ = v1638
	var v1640 int32
	_ = v1640
	var v1641 int32
	_ = v1641
	var v1642 int32
	_ = v1642
	var v1645 int32
	_ = v1645
	var v1649 int32
	_ = v1649
	var v1650 int32
	_ = v1650
	var v1652 int32
	_ = v1652
	var v1655 int64
	_ = v1655
	var v1664 int32
	_ = v1664
	var v1671 int32
	_ = v1671
	var v1674 int64
	_ = v1674
	var v1679 int32
	_ = v1679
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
	var v1694 int32
	_ = v1694
	var v1697 int32
	_ = v1697
	var v1701 int64
	_ = v1701
	var v1703 int64
	_ = v1703
	var v1712 int32
	_ = v1712
	var v1719 int32
	_ = v1719
	var v1722 int64
	_ = v1722
	var v1727 int32
	_ = v1727
	var v1731 int32
	_ = v1731
	var v1735 int32
	_ = v1735
	var v1736 int32
	_ = v1736
	var v1742 int32
	_ = v1742
	var v1757 int32
	_ = v1757
	var v1759 int32
	_ = v1759
	var v1760 int32
	_ = v1760
	var v1761 int32
	_ = v1761
	var v1764 int32
	_ = v1764
	var v1768 int32
	_ = v1768
	var v1769 int32
	_ = v1769
	var v1771 int32
	_ = v1771
	var v1774 int64
	_ = v1774
	var v1783 int32
	_ = v1783
	var v1790 int32
	_ = v1790
	var v1793 int64
	_ = v1793
	var v1798 int32
	_ = v1798
	var v1802 int32
	_ = v1802
	var v1806 int32
	_ = v1806
	var v1807 int32
	_ = v1807
	var v1808 int32
	_ = v1808
	var v1809 int32
	_ = v1809
	var v1813 int32
	_ = v1813
	var v1816 int32
	_ = v1816
	var v1819 int32
	_ = v1819
	var v1820 int64
	_ = v1820
	var v1822 int64
	_ = v1822
	var v1831 int32
	_ = v1831
	var v1838 int32
	_ = v1838
	var v1841 int64
	_ = v1841
	var v1846 int32
	_ = v1846
	var v1850 int32
	_ = v1850
	var v1854 int32
	_ = v1854
	var v1855 int32
	_ = v1855
	var v1856 int32
	_ = v1856
	var v1860 int32
	_ = v1860
	var v1863 int32
	_ = v1863
	var v1864 int32
	_ = v1864
	var v1865 int32
	_ = v1865
	var v1871 int32
	_ = v1871
	var v1872 int32
	_ = v1872
	var v1873 int32
	_ = v1873
	var v1874 int32
	_ = v1874
	var v1875 int32
	_ = v1875
	var v1877 int32
	_ = v1877
	var v1878 int32
	_ = v1878
	var v1879 int32
	_ = v1879
	var v1880 int32
	_ = v1880
	var v1881 int32
	_ = v1881
	var v1882 int32
	_ = v1882
	var v1883 int32
	_ = v1883
	var v1884 int32
	_ = v1884
	var v1888 int64
	_ = v1888
	var v1897 int32
	_ = v1897
	var v1904 int32
	_ = v1904
	var v1907 int64
	_ = v1907
	var v1912 int32
	_ = v1912
	var v1916 int32
	_ = v1916
	var v1920 int32
	_ = v1920
	var v1921 int32
	_ = v1921
	var v1941 int32
	_ = v1941
	var v1942 int64
	_ = v1942
	var v1945 int32
	_ = v1945
	var v1948 int32
	_ = v1948
	var v1950 int32
	_ = v1950
	var v1952 int32
	_ = v1952
	var v1958 int32
	_ = v1958
	var v1964 int32
	_ = v1964
	var v1977 int32
	_ = v1977
	var v1980 int32
	_ = v1980
	var v1982 int32
	_ = v1982
	var v1984 int32
	_ = v1984
	var v1990 int32
	_ = v1990
	var v1995 int32
	_ = v1995
	var v2066 int32
	_ = v2066
	var v2067 int64
	_ = v2067
	var v2073 int32
	_ = v2073
	var v2074 int32
	_ = v2074
	var v2075 int32
	_ = v2075
	var v2077 int32
	_ = v2077
	var v2078 int32
	_ = v2078
	var v2086 int32
	_ = v2086
	var v2090 int32
	_ = v2090
	var v2093 int32
	_ = v2093
	var v2094 int32
	_ = v2094
	var v2097 int32
	_ = v2097
	var v2100 int32
	_ = v2100
	var v2101 int32
	_ = v2101
	var v2102, v2102__h uint64
	_, _ = v2102, v2102__h
	var v2103 int32
	_ = v2103
	var v2113 int32
	_ = v2113
	var v2115 int32
	_ = v2115
	var v2119 int32
	_ = v2119
	var v2120 int32
	_ = v2120
	var v2121 int32
	_ = v2121
	var v2122 int32
	_ = v2122
	var v2123 int32
	_ = v2123
	var v2124 int32
	_ = v2124
	var v2125 int32
	_ = v2125
	var v2126 int32
	_ = v2126
	var v2127 int32
	_ = v2127
	var v2128 int32
	_ = v2128
	var v2137 int32
	_ = v2137
	var v2141 int32
	_ = v2141
	var v2142 int64
	_ = v2142
	var v2145 int32
	_ = v2145
	var v2146 int32
	_ = v2146
	var v2148 int32
	_ = v2148
	var v2151 int32
	_ = v2151
	var v2152 int32
	_ = v2152
	var v2155 int32
	_ = v2155
	var v2156 int32
	_ = v2156
	var v2173 int32
	_ = v2173
	var v2176 int64
	_ = v2176
	var v2177 int64
	_ = v2177
	var v2178 int32
	_ = v2178
	var v2179 int32
	_ = v2179
	var v2184 int32
	_ = v2184
	var v2190 int32
	_ = v2190
	var v2194 int32
	_ = v2194
	var v2197 int32
	_ = v2197
	var v2198 int32
	_ = v2198
	var v2203 int32
	_ = v2203
	var v2206 int32
	_ = v2206
	var v2208 int32
	_ = v2208
	var v2209 int32
	_ = v2209
	v3 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(1232)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 736, 8)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1210, 1))))
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v32 = v25 | base.I32_wrap_i64(int64(base.Ui64(v26&int64(33554432))>>(uint(int64(25))%64)))
	v33 = int32(1)
	v34 = v32 & v33
	v35 = m.G0
	v37 = v35 + int32(-64)
	m.G0 = v37
	v40 = v20 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 52, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 28, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(16752116)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 36, 4))) = v52
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4))) = v54
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7420, 4)))
	if v34 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v59 = int32(2)
	goto L3
L2:
	;
	v59 = v33
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 44, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 4))) = v56
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v63 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4))) = v20 + int32(134)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 64, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(16753004)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 84, 2))) = uint16(v63)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 8))) = int64(4398046511104)
	v81 = base.I32_wrap_i64(int64(base.Ui64(v62)>>(uint(int64(22))%64))) & int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 40, 2))) = uint16(v81)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1112, 4))) = v84
	if v84 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 348, 4)))
	v91 = v89
	goto L6
L5:
	;
	v91 = int32(0)
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1116, 4))) = v91
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1120, 4))) = v94
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 356, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1124, 4))) = v97
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 588, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1156, 8))) = int64(0)
	v103 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1152, 2))) = uint16(v103)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1144, 8))) = v23
	v106 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1136, 4))) = v106
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1128, 4))) = v100
	v109, v109__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v40, int32(1164), v109, v109__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1180, 4))) = v106
	goto L7
L7:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 588, 4)))
	v119 = F_alloc_root(m, v114, v116*int32(24))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v2077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1156, 4)))
	v2078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1156, 4))) = v2077 + v2078
	m.G0 = v37 - int32(-64)
	goto L473
L9:
	;
	v2066 = int32(m.ExcTag)
	v2067 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v37
	F__ZN6StringD2Ev(m, v40-int32(-64))
	mBase = m.M
	v2073 = m.ExcPending
	if v2073 != 0 {
		goto L469
	} else {
		goto L470
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 60, 4))) = v119
	v129 = int32(0)
	goto L12
L11:
	;
	v287 = int32(base.Ui32(v270+int32(7)) >> (uint(int32(3)) % 32))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1156, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1156, 4))) = v287 + v288
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(-48))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4))) = v291 << (uint(int32(1)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4))) = v20 + int32(1208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v20 + int32(1216)
	v303 = F_my_multi_malloc(m, int32(16), v37)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L9
	} else {
		goto L40
	}
L12:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 588, 4)))
	if base.Ui32(v146) <= base.Ui32(v129) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1132, 4))) = v199
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 588, 4)))
	if v230 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L14:
	;
	goto L13
L15:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1116, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1156, 4))) = v148 + v149 + int32(12)
	v155 = v35 + int32(-10)
	v156 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1128, 4))))
	if base.Ui64(v156) <= base.Ui64(int64(250)) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 116, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+v129<<(uint(int32(2))%32))), 0, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 252, 4)))
	m.T0[v213].(func(*base.Module, int32, int32))(m, v35+int32(-36), v211)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L9
	} else {
		goto L33
	}
L18:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1156, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1156, 4))) = v185 + (v184 - (v35 + int32(-10)) + v189)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	if v193 != 0 {
		goto L28
	} else {
		goto L29
	}
L19:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v156)
	v184 = v35 + int32(-9)
	goto L18
L20:
	;
	goto L21
L21:
	;
	if base.Ui64(v156) <= base.Ui64(int64(65535)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 1, 2))) = uint16(v156)
	v165 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v165)
	v184 = v35 + int32(-7)
	goto L18
L23:
	;
	goto L24
L24:
	;
	if base.Ui64(v156) <= base.Ui64(int64(16777215)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 1, 2))) = uint16(v156)
	v172 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v172)
	v175 = int64(base.Ui64(v156) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 3, 1))) = uint8(v175)
	v184 = v35 + int32(-6)
	goto L18
L26:
	;
	goto L27
L27:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 1, 8))) = v156
	v180 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v180)
	v184 = v35 + int32(-1)
	goto L18
L28:
	;
	v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1152, 2))))
	v196 = v194 | int32(16384)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1152, 2))) = uint16(v196)
	goto L30
L29:
	;
	goto L30
L30:
	;
	v199 = F_my_malloc(m, v189, int32(16))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L9
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1136, 4))) = v199
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	if v199 != 0 {
		goto L14
	} else {
		goto L32
	}
L32:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 588, 4)))
	v270 = v204
	goto L11
L33:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 60, 4)))
	v219 = v216 + v129*int32(24)
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 41, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 13, 8))) = v220
	v223, v223__h = base.Simd_p_v128_load(m, v37, int32(28))
	base.Simd_p_v128_store(m, v219, int32(0), v223, v223__h)
	v129 = v129 + int32(1)
	goto L12
L34:
	;
	v270 = int32(0)
	goto L11
L35:
	;
	goto L36
L36:
	;
	v238 = int32(0)
	v240 = int32(19)
	goto L37
L37:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1132, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 60, 4)))
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v240)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+v238)), 0, 1))) = uint8(v257)
	v262 = v238 + int32(1)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 588, 4)))
	if base.Ui32(v262) < base.Ui32(v265) {
		v238 = v262
		v240 = v240 + int32(24)
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v270 = v265
	goto L11
L39:
	;
	goto L38
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1172, 4))) = v303
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1128, 4)))
	v308 = v306 << (uint(int32(1)) % 32)
	if v308 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1160, 4)))
	base.MemoryFill(m, v309, int32(0), v308)
	goto L43
L42:
	;
	goto L43
L43:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 44, 4)))
	v314 = m.T0[v313].(func(*base.Module, int32) int32)(m, v40)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L9
	} else {
		goto L44
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1164, 4))) = v314
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1156, 4)))
	if base.Ui32(v314) < base.Ui32(int32(251)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v322 = int32(1)
	goto L47
L46:
	;
	v322 = int32(3)
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1156, 4))) = v317 + (v314 + v322)
	if v287 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1168, 4)))
	base.MemoryFill(m, v326, int32(0), v287)
	goto L50
L49:
	;
	goto L50
L50:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 588, 4)))
	if v331 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v332 = int32(0)
	v336 = v332
	v337 = v329
	v338 = v332
	v340 = v330
	goto L54
L52:
	;
	goto L53
L53:
	;
	v399 = int32(0)
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397940, 0, 4)))
	if v402 == v399 {
		goto L62
	} else {
		goto L63
	}
L54:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 116, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351+v338)), 0, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 8, 4)))
	if v354 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L53
L56:
	;
	v379 = v336 + int32(1)
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 588, 4)))
	if base.Ui32(v379) < base.Ui32(v380) {
		v336 = v379
		v337 = v374
		v338 = v338 + int32(4)
		v340 = v375
		goto L54
	} else {
		goto L61
	}
L57:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 12, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 484, 4)))
	if v358 == int32(0) {
		v374 = v337
		v375 = v340
		goto L56
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1168, 4)))
	v364 = v361 + int32(base.Ui32(v336)>>(uint(int32(3))%32))
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))))
	v370 = v365 + int32(1)<<(uint(v336&int32(7))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))) = uint8(v370)
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4)))
	v374 = v372
	v375 = v373
	goto L56
L60:
	;
	goto L59
L61:
	;
	goto L55
L62:
	;
	goto L8
L63:
	;
	v405 = m.G0
	v407 = v405 - int32(176)
	m.G0 = v407
	v409 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 28, 4))) = v409
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 12, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 32, 2))) = uint16(v409)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 20, 8))) = int64(549755813888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 16, 4))) = v407 + int32(34)
	goto L65
L64:
	;
	v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 32, 1))))
	if v559 == int32(1) {
		goto L105
	} else {
		goto L106
	}
L65:
	;
	v425 = v399
	v427 = int32(128)
	v428 = v399
	goto L68
L66:
	;
	v557 = v531
	goto L64
L67:
	;
	v537 = int32(m.ExcTag)
	v538 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v407
	v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 32, 1))))
	if v541 == int32(1) {
		goto L97
	} else {
		goto L98
	}
L68:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 588, 4)))
	if base.Ui32(v440) <= base.Ui32(v425) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 16, 4)))
	v484 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 167, 1))) = uint8(v484)
	v487 = v40 - int32(-64)
	v491 = F__ZN6String6appendEPKcm(m, v487, v407+int32(167), v484)
	mBase = m.M
	v492 = m.ExcPending
	if v492 != 0 {
		goto L67
	} else {
		goto L84
	}
L70:
	;
	goto L69
L71:
	;
	if v427&int32(255) != int32(128) {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	goto L73
L73:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 60, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456+v425*int32(24))), 12, 4)))
	switch v460 - int32(1) {
	case 0:
		goto L81
	case 1:
		v479 = v427
		v480 = v428
		goto L79
	default:
		v464 = v428
		goto L80
	}
L74:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 167, 1))) = uint8(v428)
	v452 = F__ZN6String6appendEPKcm(m, v407+int32(12), v407+int32(167), int32(1))
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L67
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 20, 4)))
	if v454 != 0 {
		goto L70
	} else {
		goto L78
	}
L77:
	;
	goto L76
L78:
	;
	v557 = int32(0)
	goto L64
L79:
	;
	v425 = v425 + int32(1)
	v427 = v479
	v428 = v480
	goto L68
L80:
	;
	v468 = int32(base.Ui32(v427)>>(uint(int32(1))%32)) & int32(127)
	if v468 != 0 {
		v479 = v468
		v480 = v464
		goto L79
	} else {
		goto L82
	}
L81:
	;
	v464 = v427 | v428
	goto L80
L82:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 167, 1))) = uint8(v464)
	v475 = F__ZN6String6appendEPKcm(m, v407+int32(12), v407+int32(167), int32(1))
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L67
	} else {
		goto L83
	}
L83:
	;
	v479 = int32(128)
	v480 = int32(0)
	goto L79
L84:
	;
	v494 = v407 + int32(167)
	v497 = base.I64_extend_i32_u(v454)
	if base.Ui64(v497) <= base.Ui64(int64(250)) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v529 = F__ZN6String6appendEPKcm(m, v487, v494, v525-(v407+int32(167)))
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L67
	} else {
		goto L95
	}
L86:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 1))) = uint8(v497)
	v525 = v407 + int32(168)
	goto L85
L87:
	;
	goto L88
L88:
	;
	if base.Ui64(v497) <= base.Ui64(int64(65535)) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 1, 2))) = uint16(v497)
	v506 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 1))) = uint8(v506)
	v525 = v407 + int32(170)
	goto L85
L90:
	;
	goto L91
L91:
	;
	if base.Ui64(v497) <= base.Ui64(int64(16777215)) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 1, 2))) = uint16(v497)
	v513 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 1))) = uint8(v513)
	v516 = int64(base.Ui64(v497) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 3, 1))) = uint8(v516)
	v525 = v407 + int32(171)
	goto L85
L93:
	;
	goto L94
L94:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 1, 8))) = v497
	v521 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 1))) = uint8(v521)
	v525 = v407 + int32(176)
	goto L85
L95:
	;
	v531 = F__ZN6String6appendEPKcm(m, v487, v483, v454)
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L67
	} else {
		goto L96
	}
L96:
	;
	goto L66
L97:
	;
	v544 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 32, 1))) = uint8(v544)
	goto L100
L98:
	;
	goto L99
L99:
	;
	{
		m.ExcTag = uint32(v537)
		m.ExcVals[0] = uint64(v538)
		m.ExcPending = 1
	}
	goto L9
L100:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 16, 4)))
	F_my_free(m, v546)
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	goto L99
L102:
	;
	m.ExcPending = 0
	m.G0 = v407
	F__ZSt9terminatev(m)
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L9
	} else {
		goto L104
	}
L103:
	;
	goto L101
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L105:
	;
	v562 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 32, 1))) = uint8(v562)
	goto L108
L106:
	;
	goto L107
L107:
	;
	m.G0 = v407 + int32(176)
	if v557 != 0 {
		goto L113
	} else {
		goto L114
	}
L108:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 16, 4)))
	F_my_free(m, v564)
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	goto L107
L110:
	;
	m.ExcPending = 0
	m.G0 = v407
	F__ZSt9terminatev(m)
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L9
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 4))) = int32(0)
	goto L62
L114:
	;
	v579 = F__ZN19Table_map_log_event18init_charset_fieldEPFbP16Binlog_type_infoP5FieldENS_28Optional_metadata_field_typeES6_(m, v40, int32(9526), int32(2), int32(3))
	mBase = m.M
	v580 = m.ExcPending
	if v580 != 0 {
		goto L9
	} else {
		goto L115
	}
L115:
	;
	if v579 != 0 {
		goto L113
	} else {
		goto L116
	}
L116:
	;
	v581 = int32(0)
	v582 = m.G0
	v584 = v582 - int32(304)
	m.G0 = v584
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 28, 4))) = v581
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 12, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 32, 2))) = uint16(v581)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 20, 8))) = int64(1099511627776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 16, 4))) = v584 + int32(34)
	goto L118
L117:
	;
	v744 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 32, 1))))
	if v744 == int32(1) {
		goto L163
	} else {
		goto L164
	}
L118:
	;
	v601 = v581
	goto L121
L119:
	;
	v742 = v717
	goto L117
L120:
	;
	v722 = int32(m.ExcTag)
	v723 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v584
	v726 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 32, 1))))
	if v726 == int32(1) {
		goto L155
	} else {
		goto L156
	}
L121:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 0, 4)))
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 588, 4)))
	if base.Ui32(v616) <= base.Ui32(v601) {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 16, 4)))
	v670 = int32(7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 295, 1))) = uint8(v670)
	v673 = v40 - int32(-64)
	v677 = F__ZN6String6appendEPKcm(m, v673, v584+int32(295), int32(1))
	mBase = m.M
	v678 = m.ExcPending
	if v678 != 0 {
		goto L120
	} else {
		goto L142
	}
L123:
	;
	goto L122
L124:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 20, 4)))
	if v618 != 0 {
		goto L123
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 60, 4)))
	v623 = v620 + v601*int32(24)
	v624 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 19, 1))))
	if v624 == int32(255) {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	v742 = int32(0)
	goto L117
L128:
	;
	v630 = v584 + int32(295)
	v633 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 20, 1))))
	if base.Ui64(v633) <= base.Ui64(int64(250)) {
		goto L132
	} else {
		goto L133
	}
L129:
	;
	goto L130
L130:
	;
	v601 = v601 + int32(1)
	goto L121
L131:
	;
	v665 = F__ZN6String6appendEPKcm(m, v584+int32(12), v630, v661-(v584+int32(295)))
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L120
	} else {
		goto L141
	}
L132:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 1))) = uint8(v633)
	v661 = v584 + int32(296)
	goto L131
L133:
	;
	goto L134
L134:
	;
	if base.Ui64(v633) <= base.Ui64(int64(65535)) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 1, 2))) = uint16(v633)
	v642 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 1))) = uint8(v642)
	v661 = v584 + int32(298)
	goto L131
L136:
	;
	goto L137
L137:
	;
	if base.Ui64(v633) <= base.Ui64(int64(16777215)) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 1, 2))) = uint16(v633)
	v649 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 1))) = uint8(v649)
	v652 = int64(base.Ui64(v633) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 3, 1))) = uint8(v652)
	v661 = v584 + int32(299)
	goto L131
L139:
	;
	goto L140
L140:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 1, 8))) = v633
	v657 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 1))) = uint8(v657)
	v661 = v584 + int32(304)
	goto L131
L141:
	;
	goto L130
L142:
	;
	v680 = v584 + int32(295)
	v683 = base.I64_extend_i32_u(v618)
	if base.Ui64(v683) <= base.Ui64(int64(250)) {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	v715 = F__ZN6String6appendEPKcm(m, v673, v680, v711-(v584+int32(295)))
	mBase = m.M
	v716 = m.ExcPending
	if v716 != 0 {
		goto L120
	} else {
		goto L153
	}
L144:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 1))) = uint8(v683)
	v711 = v584 + int32(296)
	goto L143
L145:
	;
	goto L146
L146:
	;
	if base.Ui64(v683) <= base.Ui64(int64(65535)) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 1, 2))) = uint16(v683)
	v692 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 1))) = uint8(v692)
	v711 = v584 + int32(298)
	goto L143
L148:
	;
	goto L149
L149:
	;
	if base.Ui64(v683) <= base.Ui64(int64(16777215)) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 1, 2))) = uint16(v683)
	v699 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 1))) = uint8(v699)
	v702 = int64(base.Ui64(v683) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 3, 1))) = uint8(v702)
	v711 = v584 + int32(299)
	goto L143
L151:
	;
	goto L152
L152:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 1, 8))) = v683
	v707 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 1))) = uint8(v707)
	v711 = v584 + int32(304)
	goto L143
L153:
	;
	v717 = F__ZN6String6appendEPKcm(m, v673, v669, v618)
	mBase = m.M
	v718 = m.ExcPending
	if v718 != 0 {
		goto L120
	} else {
		goto L154
	}
L154:
	;
	goto L119
L155:
	;
	v729 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 32, 1))) = uint8(v729)
	goto L158
L156:
	;
	goto L157
L157:
	;
	{
		m.ExcTag = uint32(v722)
		m.ExcVals[0] = uint64(v723)
		m.ExcPending = 1
	}
	goto L9
L158:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 16, 4)))
	F_my_free(m, v731)
	mBase = m.M
	v733 = m.ExcPending
	if v733 != 0 {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	goto L157
L160:
	;
	m.ExcPending = 0
	m.G0 = v584
	F__ZSt9terminatev(m)
	mBase = m.M
	v739 = m.ExcPending
	if v739 != 0 {
		goto L9
	} else {
		goto L162
	}
L161:
	;
	goto L159
L162:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L163:
	;
	v747 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 32, 1))) = uint8(v747)
	goto L166
L164:
	;
	goto L165
L165:
	;
	m.G0 = v584 + int32(304)
	if v742 != 0 {
		goto L113
	} else {
		goto L171
	}
L166:
	;
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 16, 4)))
	F_my_free(m, v749)
	mBase = m.M
	v751 = m.ExcPending
	if v751 != 0 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	goto L165
L168:
	;
	m.ExcPending = 0
	m.G0 = v584
	F__ZSt9terminatev(m)
	mBase = m.M
	v757 = m.ExcPending
	if v757 != 0 {
		goto L9
	} else {
		goto L170
	}
L169:
	;
	goto L167
L170:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L171:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397940, 0, 4)))
	if v762 != int32(2) {
		goto L62
	} else {
		goto L172
	}
L172:
	;
	v765 = int32(0)
	v766 = m.G0
	v768 = v766 - int32(2096)
	m.G0 = v768
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 28, 4))) = v765
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 12, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 32, 2))) = uint16(v765)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 20, 8))) = int64(8796093022208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 16, 4))) = v768 + int32(34)
	v785 = v765
	goto L173
L173:
	;
	goto L176
L174:
	;
	m.G0 = v768 + int32(2096)
	if v851 != 0 {
		goto L113
	} else {
		goto L221
	}
L175:
	;
	goto L174
L176:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 4)))
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799)), 588, 4)))
	if base.Ui32(v800) <= base.Ui32(v785) {
		goto L179
	} else {
		goto L180
	}
L177:
	;
	v785 = v785 + int32(1)
	goto L173
L178:
	;
	v926 = int32(m.ExcTag)
	v927 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v768
	v930 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 32, 1))))
	if v930 == int32(1) {
		goto L213
	} else {
		goto L214
	}
L179:
	;
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 20, 4)))
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 16, 4)))
	v804 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 2087, 1))) = uint8(v804)
	v807 = v40 - int32(-64)
	v811 = F__ZN6String6appendEPKcm(m, v807, v768+int32(2087), int32(1))
	mBase = m.M
	v812 = m.ExcPending
	if v812 != 0 {
		goto L178
	} else {
		goto L182
	}
L180:
	;
	goto L181
L181:
	;
	v870 = v768 + int32(2087)
	v874 = v785 << (uint(int32(2)) % 32)
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 116, 4)))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874+v875)), 0, 4)))
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 28, 4)))
	v879 = base.I64_extend_i32_u(v878)
	if base.Ui64(v879) <= base.Ui64(int64(250)) {
		goto L202
	} else {
		goto L203
	}
L182:
	;
	v814 = v768 + int32(2087)
	v817 = base.I64_extend_i32_u(v802)
	if base.Ui64(v817) <= base.Ui64(int64(250)) {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	v849 = F__ZN6String6appendEPKcm(m, v807, v814, v845-(v768+int32(2087)))
	mBase = m.M
	v850 = m.ExcPending
	if v850 != 0 {
		goto L178
	} else {
		goto L193
	}
L184:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 0, 1))) = uint8(v817)
	v845 = v768 + int32(2088)
	goto L183
L185:
	;
	goto L186
L186:
	;
	if base.Ui64(v817) <= base.Ui64(int64(65535)) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 1, 2))) = uint16(v817)
	v826 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 0, 1))) = uint8(v826)
	v845 = v768 + int32(2090)
	goto L183
L188:
	;
	goto L189
L189:
	;
	if base.Ui64(v817) <= base.Ui64(int64(16777215)) {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 1, 2))) = uint16(v817)
	v833 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 0, 1))) = uint8(v833)
	v836 = int64(base.Ui64(v817) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 3, 1))) = uint8(v836)
	v845 = v768 + int32(2091)
	goto L183
L191:
	;
	goto L192
L192:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 1, 8))) = v817
	v841 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 0, 1))) = uint8(v841)
	v845 = v768 + int32(2096)
	goto L183
L193:
	;
	v851 = F__ZN6String6appendEPKcm(m, v807, v803, v802)
	mBase = m.M
	v852 = m.ExcPending
	if v852 != 0 {
		goto L178
	} else {
		goto L194
	}
L194:
	;
	v853 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 32, 1))))
	if v853 != int32(1) {
		goto L175
	} else {
		goto L195
	}
L195:
	;
	v856 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 32, 1))) = uint8(v856)
	goto L196
L196:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 16, 4)))
	F_my_free(m, v858)
	mBase = m.M
	v860 = m.ExcPending
	if v860 != 0 {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	m.ExcPending = 0
	m.G0 = v768
	F__ZSt9terminatev(m)
	mBase = m.M
	v866 = m.ExcPending
	if v866 != 0 {
		goto L178
	} else {
		goto L200
	}
L199:
	;
	goto L175
L200:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L201:
	;
	v911 = F__ZN6String6appendEPKcm(m, v768+int32(12), v870, v907-(v768+int32(2087)))
	mBase = m.M
	v912 = m.ExcPending
	if v912 != 0 {
		goto L178
	} else {
		goto L211
	}
L202:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 0, 1))) = uint8(v879)
	v907 = v768 + int32(2088)
	goto L201
L203:
	;
	goto L204
L204:
	;
	if base.Ui64(v879) <= base.Ui64(int64(65535)) {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 1, 2))) = uint16(v879)
	v888 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 0, 1))) = uint8(v888)
	v907 = v768 + int32(2090)
	goto L201
L206:
	;
	goto L207
L207:
	;
	if base.Ui64(v879) <= base.Ui64(int64(16777215)) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 1, 2))) = uint16(v879)
	v895 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 0, 1))) = uint8(v895)
	v898 = int64(base.Ui64(v879) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 3, 1))) = uint8(v898)
	v907 = v768 + int32(2091)
	goto L201
L209:
	;
	goto L210
L210:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 1, 8))) = v879
	v903 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 0, 1))) = uint8(v903)
	v907 = v768 + int32(2096)
	goto L201
L211:
	;
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 116, 4)))
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v916+v874)), 0, 4)))
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 24, 4)))
	v920 = F__ZN6String6appendEPKcm(m, v768+int32(12), v919, v878)
	mBase = m.M
	v921 = m.ExcPending
	if v921 != 0 {
		goto L178
	} else {
		goto L212
	}
L212:
	;
	goto L177
L213:
	;
	v933 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 32, 1))) = uint8(v933)
	goto L216
L214:
	;
	goto L215
L215:
	;
	{
		m.ExcTag = uint32(v926)
		m.ExcVals[0] = uint64(v927)
		m.ExcPending = 1
	}
	goto L9
L216:
	;
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 16, 4)))
	F_my_free(m, v935)
	mBase = m.M
	v937 = m.ExcPending
	if v937 != 0 {
		goto L218
	} else {
		goto L219
	}
L217:
	;
	goto L215
L218:
	;
	m.ExcPending = 0
	m.G0 = v768
	F__ZSt9terminatev(m)
	mBase = m.M
	v943 = m.ExcPending
	if v943 != 0 {
		goto L9
	} else {
		goto L220
	}
L219:
	;
	goto L217
L220:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L221:
	;
	v953 = F__ZN19Table_map_log_event18init_charset_fieldEPFbP16Binlog_type_infoP5FieldENS_28Optional_metadata_field_typeES6_(m, v40, int32(9527), int32(10), int32(11))
	mBase = m.M
	v954 = m.ExcPending
	if v954 != 0 {
		goto L9
	} else {
		goto L222
	}
L222:
	;
	if v953 != 0 {
		goto L113
	} else {
		goto L223
	}
L223:
	;
	v955 = int32(0)
	v956 = m.G0
	v958 = v956 - int32(1072)
	m.G0 = v958
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 28, 4))) = v955
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 12, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 32, 2))) = uint16(v955)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 20, 8))) = int64(4398046511104)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 16, 4))) = v958 + int32(34)
	goto L225
L224:
	;
	v1225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 32, 1))))
	if v1225 == int32(1) {
		goto L284
	} else {
		goto L285
	}
L225:
	;
	v978 = v955
	goto L228
L226:
	;
	v1222 = v1184
	goto L224
L227:
	;
	v1203 = int32(m.ExcTag)
	v1204 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v958
	v1207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 32, 1))))
	if v1207 == int32(1) {
		goto L276
	} else {
		goto L277
	}
L228:
	;
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 4)))
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989)), 588, 4)))
	if base.Ui32(v990) <= base.Ui32(v978) {
		goto L231
	} else {
		goto L232
	}
L229:
	;
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 16, 4)))
	v1137 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 1063, 1))) = uint8(v1137)
	v1140 = v40 - int32(-64)
	v1144 = F__ZN6String6appendEPKcm(m, v1140, v958+int32(1063), int32(1))
	mBase = m.M
	v1145 = m.ExcPending
	if v1145 != 0 {
		goto L227
	} else {
		goto L263
	}
L230:
	;
	goto L229
L231:
	;
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 20, 4)))
	if v992 != 0 {
		goto L230
	} else {
		goto L234
	}
L232:
	;
	goto L233
L233:
	;
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 60, 4)))
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994+v978*int32(24))), 8, 4)))
	if v998 == int32(0) {
		goto L235
	} else {
		goto L236
	}
L234:
	;
	v1222 = int32(0)
	goto L224
L235:
	;
	v978 = v978 + int32(1)
	goto L228
L236:
	;
	v1004 = v958 + int32(1063)
	v1007 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 0, 4))))
	if base.Ui64(v1007) <= base.Ui64(int64(250)) {
		goto L238
	} else {
		goto L239
	}
L237:
	;
	v1039 = F__ZN6String6appendEPKcm(m, v958+int32(12), v1004, v1035-(v958+int32(1063)))
	mBase = m.M
	v1040 = m.ExcPending
	if v1040 != 0 {
		goto L227
	} else {
		goto L247
	}
L238:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 1))) = uint8(v1007)
	v1035 = v958 + int32(1064)
	goto L237
L239:
	;
	goto L240
L240:
	;
	if base.Ui64(v1007) <= base.Ui64(int64(65535)) {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 1, 2))) = uint16(v1007)
	v1016 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 1))) = uint8(v1016)
	v1035 = v958 + int32(1066)
	goto L237
L242:
	;
	goto L243
L243:
	;
	if base.Ui64(v1007) <= base.Ui64(int64(16777215)) {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 1, 2))) = uint16(v1007)
	v1023 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 1))) = uint8(v1023)
	v1026 = int64(base.Ui64(v1007) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 3, 1))) = uint8(v1026)
	v1035 = v958 + int32(1067)
	goto L237
L245:
	;
	goto L246
L246:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 1, 8))) = v1007
	v1031 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 1))) = uint8(v1031)
	v1035 = v958 + int32(1072)
	goto L237
L247:
	;
	v1046 = int32(0)
	goto L248
L248:
	;
	v1059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 0, 4)))
	if base.Ui32(v1059) <= base.Ui32(v1046) {
		goto L235
	} else {
		goto L250
	}
L250:
	;
	v1064 = v958 + int32(1063)
	v1068 = v1046 << (uint(int32(2)) % 32)
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 12, 4)))
	v1071 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068+v1069)), 0, 4))))
	if base.Ui64(v1071) <= base.Ui64(int64(250)) {
		goto L252
	} else {
		goto L253
	}
L251:
	;
	v1103 = F__ZN6String6appendEPKcm(m, v958+int32(12), v1064, v1099-(v958+int32(1063)))
	mBase = m.M
	v1104 = m.ExcPending
	if v1104 != 0 {
		goto L227
	} else {
		goto L261
	}
L252:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 0, 1))) = uint8(v1071)
	v1099 = v958 + int32(1064)
	goto L251
L253:
	;
	goto L254
L254:
	;
	if base.Ui64(v1071) <= base.Ui64(int64(65535)) {
		goto L255
	} else {
		goto L256
	}
L255:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 1, 2))) = uint16(v1071)
	v1080 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 0, 1))) = uint8(v1080)
	v1099 = v958 + int32(1066)
	goto L251
L256:
	;
	goto L257
L257:
	;
	if base.Ui64(v1071) <= base.Ui64(int64(16777215)) {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 1, 2))) = uint16(v1071)
	v1087 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 0, 1))) = uint8(v1087)
	v1090 = int64(base.Ui64(v1071) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 3, 1))) = uint8(v1090)
	v1099 = v958 + int32(1067)
	goto L251
L259:
	;
	goto L260
L260:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 1, 8))) = v1071
	v1095 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 0, 1))) = uint8(v1095)
	v1099 = v958 + int32(1072)
	goto L251
L261:
	;
	v1107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 8, 4)))
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107+v1068)), 0, 4)))
	v1110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 12, 4)))
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110+v1068)), 0, 4)))
	v1113 = F__ZN6String6appendEPKcm(m, v958+int32(12), v1109, v1112)
	mBase = m.M
	v1114 = m.ExcPending
	if v1114 != 0 {
		goto L227
	} else {
		goto L262
	}
L262:
	;
	v1046 = v1046 + int32(1)
	goto L248
L263:
	;
	v1147 = v958 + int32(1063)
	v1150 = base.I64_extend_i32_u(v992)
	if base.Ui64(v1150) <= base.Ui64(int64(250)) {
		goto L265
	} else {
		goto L266
	}
L264:
	;
	v1182 = F__ZN6String6appendEPKcm(m, v1140, v1147, v1178-(v958+int32(1063)))
	mBase = m.M
	v1183 = m.ExcPending
	if v1183 != 0 {
		goto L227
	} else {
		goto L274
	}
L265:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 0, 1))) = uint8(v1150)
	v1178 = v958 + int32(1064)
	goto L264
L266:
	;
	goto L267
L267:
	;
	if base.Ui64(v1150) <= base.Ui64(int64(65535)) {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 1, 2))) = uint16(v1150)
	v1159 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 0, 1))) = uint8(v1159)
	v1178 = v958 + int32(1066)
	goto L264
L269:
	;
	goto L270
L270:
	;
	if base.Ui64(v1150) <= base.Ui64(int64(16777215)) {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 1, 2))) = uint16(v1150)
	v1166 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 0, 1))) = uint8(v1166)
	v1169 = int64(base.Ui64(v1150) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 3, 1))) = uint8(v1169)
	v1178 = v958 + int32(1067)
	goto L264
L272:
	;
	goto L273
L273:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 1, 8))) = v1150
	v1174 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 0, 1))) = uint8(v1174)
	v1178 = v958 + int32(1072)
	goto L264
L274:
	;
	v1184 = F__ZN6String6appendEPKcm(m, v1140, v1136, v992)
	mBase = m.M
	v1185 = m.ExcPending
	if v1185 != 0 {
		goto L227
	} else {
		goto L275
	}
L275:
	;
	goto L226
L276:
	;
	v1210 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 32, 1))) = uint8(v1210)
	goto L279
L277:
	;
	goto L278
L278:
	;
	{
		m.ExcTag = uint32(v1203)
		m.ExcVals[0] = uint64(v1204)
		m.ExcPending = 1
	}
	goto L9
L279:
	;
	v1212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 16, 4)))
	F_my_free(m, v1212)
	mBase = m.M
	v1214 = m.ExcPending
	if v1214 != 0 {
		goto L281
	} else {
		goto L282
	}
L280:
	;
	goto L278
L281:
	;
	m.ExcPending = 0
	m.G0 = v958
	F__ZSt9terminatev(m)
	mBase = m.M
	v1220 = m.ExcPending
	if v1220 != 0 {
		goto L9
	} else {
		goto L283
	}
L282:
	;
	goto L280
L283:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L284:
	;
	v1228 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 32, 1))) = uint8(v1228)
	goto L287
L285:
	;
	goto L286
L286:
	;
	m.G0 = v958 + int32(1072)
	if v1222 != 0 {
		goto L113
	} else {
		goto L292
	}
L287:
	;
	v1230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 16, 4)))
	F_my_free(m, v1230)
	mBase = m.M
	v1232 = m.ExcPending
	if v1232 != 0 {
		goto L289
	} else {
		goto L290
	}
L288:
	;
	goto L286
L289:
	;
	m.ExcPending = 0
	m.G0 = v958
	F__ZSt9terminatev(m)
	mBase = m.M
	v1238 = m.ExcPending
	if v1238 != 0 {
		goto L9
	} else {
		goto L291
	}
L290:
	;
	goto L288
L291:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L292:
	;
	v1242 = int32(0)
	v1243 = m.G0
	v1245 = v1243 - int32(1072)
	m.G0 = v1245
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 28, 4))) = v1242
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 12, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 32, 2))) = uint16(v1242)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 20, 8))) = int64(4398046511104)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 16, 4))) = v1245 + int32(34)
	goto L294
L293:
	;
	v1512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 32, 1))))
	if v1512 == int32(1) {
		goto L353
	} else {
		goto L354
	}
L294:
	;
	v1265 = v1242
	goto L297
L295:
	;
	v1509 = v1471
	goto L293
L296:
	;
	v1490 = int32(m.ExcTag)
	v1491 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1245
	v1494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 32, 1))))
	if v1494 == int32(1) {
		goto L345
	} else {
		goto L346
	}
L297:
	;
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 0, 4)))
	v1277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1276)), 588, 4)))
	if base.Ui32(v1277) <= base.Ui32(v1265) {
		goto L300
	} else {
		goto L301
	}
L298:
	;
	v1423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 16, 4)))
	v1424 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 1063, 1))) = uint8(v1424)
	v1427 = v40 - int32(-64)
	v1431 = F__ZN6String6appendEPKcm(m, v1427, v1245+int32(1063), int32(1))
	mBase = m.M
	v1432 = m.ExcPending
	if v1432 != 0 {
		goto L296
	} else {
		goto L332
	}
L299:
	;
	goto L298
L300:
	;
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 20, 4)))
	if v1279 != 0 {
		goto L299
	} else {
		goto L303
	}
L301:
	;
	goto L302
L302:
	;
	v1281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 60, 4)))
	v1285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1281+v1265*int32(24))), 4, 4)))
	if v1285 == int32(0) {
		goto L304
	} else {
		goto L305
	}
L303:
	;
	v1509 = int32(0)
	goto L293
L304:
	;
	v1265 = v1265 + int32(1)
	goto L297
L305:
	;
	v1291 = v1245 + int32(1063)
	v1294 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 0, 4))))
	if base.Ui64(v1294) <= base.Ui64(int64(250)) {
		goto L307
	} else {
		goto L308
	}
L306:
	;
	v1326 = F__ZN6String6appendEPKcm(m, v1245+int32(12), v1291, v1322-(v1245+int32(1063)))
	mBase = m.M
	v1327 = m.ExcPending
	if v1327 != 0 {
		goto L296
	} else {
		goto L316
	}
L307:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291)), 0, 1))) = uint8(v1294)
	v1322 = v1245 + int32(1064)
	goto L306
L308:
	;
	goto L309
L309:
	;
	if base.Ui64(v1294) <= base.Ui64(int64(65535)) {
		goto L310
	} else {
		goto L311
	}
L310:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291)), 1, 2))) = uint16(v1294)
	v1303 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291)), 0, 1))) = uint8(v1303)
	v1322 = v1245 + int32(1066)
	goto L306
L311:
	;
	goto L312
L312:
	;
	if base.Ui64(v1294) <= base.Ui64(int64(16777215)) {
		goto L313
	} else {
		goto L314
	}
L313:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291)), 1, 2))) = uint16(v1294)
	v1310 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291)), 0, 1))) = uint8(v1310)
	v1313 = int64(base.Ui64(v1294) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291)), 3, 1))) = uint8(v1313)
	v1322 = v1245 + int32(1067)
	goto L306
L314:
	;
	goto L315
L315:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291)), 1, 8))) = v1294
	v1318 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291)), 0, 1))) = uint8(v1318)
	v1322 = v1245 + int32(1072)
	goto L306
L316:
	;
	v1333 = int32(0)
	goto L317
L317:
	;
	v1346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 0, 4)))
	if base.Ui32(v1346) <= base.Ui32(v1333) {
		goto L304
	} else {
		goto L319
	}
L319:
	;
	v1351 = v1245 + int32(1063)
	v1355 = v1333 << (uint(int32(2)) % 32)
	v1356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 12, 4)))
	v1358 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355+v1356)), 0, 4))))
	if base.Ui64(v1358) <= base.Ui64(int64(250)) {
		goto L321
	} else {
		goto L322
	}
L320:
	;
	v1390 = F__ZN6String6appendEPKcm(m, v1245+int32(12), v1351, v1386-(v1245+int32(1063)))
	mBase = m.M
	v1391 = m.ExcPending
	if v1391 != 0 {
		goto L296
	} else {
		goto L330
	}
L321:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 0, 1))) = uint8(v1358)
	v1386 = v1245 + int32(1064)
	goto L320
L322:
	;
	goto L323
L323:
	;
	if base.Ui64(v1358) <= base.Ui64(int64(65535)) {
		goto L324
	} else {
		goto L325
	}
L324:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 1, 2))) = uint16(v1358)
	v1367 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 0, 1))) = uint8(v1367)
	v1386 = v1245 + int32(1066)
	goto L320
L325:
	;
	goto L326
L326:
	;
	if base.Ui64(v1358) <= base.Ui64(int64(16777215)) {
		goto L327
	} else {
		goto L328
	}
L327:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 1, 2))) = uint16(v1358)
	v1374 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 0, 1))) = uint8(v1374)
	v1377 = int64(base.Ui64(v1358) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 3, 1))) = uint8(v1377)
	v1386 = v1245 + int32(1067)
	goto L320
L328:
	;
	goto L329
L329:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 1, 8))) = v1358
	v1382 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 0, 1))) = uint8(v1382)
	v1386 = v1245 + int32(1072)
	goto L320
L330:
	;
	v1394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 8, 4)))
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394+v1355)), 0, 4)))
	v1397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 12, 4)))
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397+v1355)), 0, 4)))
	v1400 = F__ZN6String6appendEPKcm(m, v1245+int32(12), v1396, v1399)
	mBase = m.M
	v1401 = m.ExcPending
	if v1401 != 0 {
		goto L296
	} else {
		goto L331
	}
L331:
	;
	v1333 = v1333 + int32(1)
	goto L317
L332:
	;
	v1434 = v1245 + int32(1063)
	v1437 = base.I64_extend_i32_u(v1279)
	if base.Ui64(v1437) <= base.Ui64(int64(250)) {
		goto L334
	} else {
		goto L335
	}
L333:
	;
	v1469 = F__ZN6String6appendEPKcm(m, v1427, v1434, v1465-(v1245+int32(1063)))
	mBase = m.M
	v1470 = m.ExcPending
	if v1470 != 0 {
		goto L296
	} else {
		goto L343
	}
L334:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 1))) = uint8(v1437)
	v1465 = v1245 + int32(1064)
	goto L333
L335:
	;
	goto L336
L336:
	;
	if base.Ui64(v1437) <= base.Ui64(int64(65535)) {
		goto L337
	} else {
		goto L338
	}
L337:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 1, 2))) = uint16(v1437)
	v1446 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 1))) = uint8(v1446)
	v1465 = v1245 + int32(1066)
	goto L333
L338:
	;
	goto L339
L339:
	;
	if base.Ui64(v1437) <= base.Ui64(int64(16777215)) {
		goto L340
	} else {
		goto L341
	}
L340:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 1, 2))) = uint16(v1437)
	v1453 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 1))) = uint8(v1453)
	v1456 = int64(base.Ui64(v1437) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 3, 1))) = uint8(v1456)
	v1465 = v1245 + int32(1067)
	goto L333
L341:
	;
	goto L342
L342:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 1, 8))) = v1437
	v1461 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 1))) = uint8(v1461)
	v1465 = v1245 + int32(1072)
	goto L333
L343:
	;
	v1471 = F__ZN6String6appendEPKcm(m, v1427, v1423, v1279)
	mBase = m.M
	v1472 = m.ExcPending
	if v1472 != 0 {
		goto L296
	} else {
		goto L344
	}
L344:
	;
	goto L295
L345:
	;
	v1497 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 32, 1))) = uint8(v1497)
	goto L348
L346:
	;
	goto L347
L347:
	;
	{
		m.ExcTag = uint32(v1490)
		m.ExcVals[0] = uint64(v1491)
		m.ExcPending = 1
	}
	goto L9
L348:
	;
	v1499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 16, 4)))
	F_my_free(m, v1499)
	mBase = m.M
	v1501 = m.ExcPending
	if v1501 != 0 {
		goto L350
	} else {
		goto L351
	}
L349:
	;
	goto L347
L350:
	;
	m.ExcPending = 0
	m.G0 = v1245
	F__ZSt9terminatev(m)
	mBase = m.M
	v1507 = m.ExcPending
	if v1507 != 0 {
		goto L9
	} else {
		goto L352
	}
L351:
	;
	goto L349
L352:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L353:
	;
	v1515 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 32, 1))) = uint8(v1515)
	goto L356
L354:
	;
	goto L355
L355:
	;
	m.G0 = v1245 + int32(1072)
	if v1509 != 0 {
		goto L113
	} else {
		goto L361
	}
L356:
	;
	v1517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 16, 4)))
	F_my_free(m, v1517)
	mBase = m.M
	v1519 = m.ExcPending
	if v1519 != 0 {
		goto L358
	} else {
		goto L359
	}
L357:
	;
	goto L355
L358:
	;
	m.ExcPending = 0
	m.G0 = v1245
	F__ZSt9terminatev(m)
	mBase = m.M
	v1525 = m.ExcPending
	if v1525 != 0 {
		goto L9
	} else {
		goto L360
	}
L359:
	;
	goto L357
L360:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L361:
	;
	v1529 = m.G0
	v1531 = v1529 - int32(176)
	m.G0 = v1531
	v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	v1534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1533)), 0, 4)))
	v1535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1534)), 684, 4)))
	if v1535 == int32(64) {
		goto L363
	} else {
		goto L364
	}
L362:
	;
	m.G0 = v1531 + int32(176)
	if v1995 == int32(0) {
		goto L62
	} else {
		goto L468
	}
L363:
	;
	v1995 = int32(0)
	goto L362
L364:
	;
	goto L365
L365:
	;
	v1539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1533)), 112, 4)))
	v1542 = v1539 + v1535*int32(120)
	v1543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 16, 4)))
	if v1543 == int32(0) {
		v1602 = v3
		goto L366
	} else {
		goto L367
	}
L366:
	;
	v1607 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 28, 4))) = v1607
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 12, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 32, 2))) = uint16(v1607)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 20, 8))) = int64(549755813888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 16, 4))) = v1531 + int32(34)
	goto L374
L367:
	;
	v1549 = int32(22)
	v1558 = v3
	goto L368
L368:
	;
	v1564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 72, 4)))
	v1565 = v1564 + v1549
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565-int32(10))), 0, 4)))
	v1569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	v1570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1569)), 116, 4)))
	v1571 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565)), 0, 2))))
	v1577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570+v1571<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v1578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1577)), 0, 4)))
	v1579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 228, 4)))
	v1580 = m.T0[v1579].(func(*base.Module, int32) int32)(m, v1577)
	mBase = m.M
	v1581 = m.ExcPending
	if v1581 != 0 {
		goto L9
	} else {
		goto L370
	}
L369:
	;
	v1602 = v1582
	goto L366
L370:
	;
	v1582 = base.B2i32(v1568 != v1580)
	if v1568 != v1580 {
		v1602 = v1582
		goto L366
	} else {
		goto L371
	}
L371:
	;
	v1587 = v1558 + int32(1)
	v1588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 16, 4)))
	if base.Ui32(v1587) < base.Ui32(v1588) {
		v1549 = v1549 + int32(28)
		v1558 = v1587
		goto L368
	} else {
		goto L372
	}
L372:
	;
	goto L369
L373:
	;
	v1977 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 32, 1))))
	if v1977 != int32(1) {
		v1995 = v1964
		goto L362
	} else {
		goto L462
	}
L374:
	;
	if v1602 == int32(0) {
		goto L377
	} else {
		goto L378
	}
L376:
	;
	v1941 = int32(m.ExcTag)
	v1942 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1531
	v1945 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 32, 1))))
	if v1945 == int32(1) {
		goto L454
	} else {
		goto L455
	}
L377:
	;
	v1623 = int32(0)
	goto L380
L378:
	;
	goto L379
L379:
	;
	v1742 = int32(0)
	goto L409
L380:
	;
	v1638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 16, 4)))
	if base.Ui32(v1638) <= base.Ui32(v1623) {
		goto L382
	} else {
		goto L383
	}
L382:
	;
	v1640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 20, 4)))
	v1641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 16, 4)))
	v1642 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 167, 1))) = uint8(v1642)
	v1645 = v40 - int32(-64)
	v1649 = F__ZN6String6appendEPKcm(m, v1645, v1531+int32(167), int32(1))
	mBase = m.M
	v1650 = m.ExcPending
	if v1650 != 0 {
		goto L376
	} else {
		goto L385
	}
L383:
	;
	goto L384
L384:
	;
	v1694 = v1531 + int32(167)
	v1697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 72, 4)))
	v1701 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1697+v1623*int32(28))), 22, 2))))
	v1703 = v1701 - int64(1)
	if base.Ui64(v1703) <= base.Ui64(int64(250)) {
		goto L399
	} else {
		goto L400
	}
L385:
	;
	v1652 = v1531 + int32(167)
	v1655 = base.I64_extend_i32_u(v1640)
	if base.Ui64(v1655) <= base.Ui64(int64(250)) {
		goto L387
	} else {
		goto L388
	}
L386:
	;
	v1687 = F__ZN6String6appendEPKcm(m, v1645, v1652, v1683-(v1531+int32(167)))
	mBase = m.M
	v1688 = m.ExcPending
	if v1688 != 0 {
		goto L376
	} else {
		goto L396
	}
L387:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 0, 1))) = uint8(v1655)
	v1683 = v1531 + int32(168)
	goto L386
L388:
	;
	goto L389
L389:
	;
	if base.Ui64(v1655) <= base.Ui64(int64(65535)) {
		goto L390
	} else {
		goto L391
	}
L390:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 1, 2))) = uint16(v1655)
	v1664 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 0, 1))) = uint8(v1664)
	v1683 = v1531 + int32(170)
	goto L386
L391:
	;
	goto L392
L392:
	;
	if base.Ui64(v1655) <= base.Ui64(int64(16777215)) {
		goto L393
	} else {
		goto L394
	}
L393:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 1, 2))) = uint16(v1655)
	v1671 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 0, 1))) = uint8(v1671)
	v1674 = int64(base.Ui64(v1655) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 3, 1))) = uint8(v1674)
	v1683 = v1531 + int32(171)
	goto L386
L394:
	;
	goto L395
L395:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 1, 8))) = v1655
	v1679 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 0, 1))) = uint8(v1679)
	v1683 = v1531 + int32(176)
	goto L386
L396:
	;
	v1689 = F__ZN6String6appendEPKcm(m, v1645, v1641, v1640)
	mBase = m.M
	v1690 = m.ExcPending
	if v1690 != 0 {
		goto L376
	} else {
		goto L397
	}
L397:
	;
	v1964 = v1689
	goto L373
L398:
	;
	v1735 = F__ZN6String6appendEPKcm(m, v1531+int32(12), v1694, v1731-(v1531+int32(167)))
	mBase = m.M
	v1736 = m.ExcPending
	if v1736 != 0 {
		goto L376
	} else {
		goto L408
	}
L399:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694)), 0, 1))) = uint8(v1703)
	v1731 = v1531 + int32(168)
	goto L398
L400:
	;
	goto L401
L401:
	;
	if base.Ui64(v1703) <= base.Ui64(int64(65535)) {
		goto L402
	} else {
		goto L403
	}
L402:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694)), 1, 2))) = uint16(v1703)
	v1712 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694)), 0, 1))) = uint8(v1712)
	v1731 = v1531 + int32(170)
	goto L398
L403:
	;
	goto L404
L404:
	;
	if base.Ui64(v1703) <= base.Ui64(int64(16777215)) {
		goto L405
	} else {
		goto L406
	}
L405:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694)), 1, 2))) = uint16(v1703)
	v1719 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694)), 0, 1))) = uint8(v1719)
	v1722 = int64(base.Ui64(v1703) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694)), 3, 1))) = uint8(v1722)
	v1731 = v1531 + int32(171)
	goto L398
L406:
	;
	goto L407
L407:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694)), 1, 8))) = v1703
	v1727 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694)), 0, 1))) = uint8(v1727)
	v1731 = v1531 + int32(176)
	goto L398
L408:
	;
	v1623 = v1623 + int32(1)
	goto L380
L409:
	;
	v1757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 16, 4)))
	if base.Ui32(v1757) <= base.Ui32(v1742) {
		goto L411
	} else {
		goto L412
	}
L411:
	;
	v1759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 20, 4)))
	v1760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 16, 4)))
	v1761 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 167, 1))) = uint8(v1761)
	v1764 = v40 - int32(-64)
	v1768 = F__ZN6String6appendEPKcm(m, v1764, v1531+int32(167), int32(1))
	mBase = m.M
	v1769 = m.ExcPending
	if v1769 != 0 {
		goto L376
	} else {
		goto L414
	}
L412:
	;
	goto L413
L413:
	;
	v1813 = v1531 + int32(167)
	v1816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 72, 4)))
	v1819 = v1816 + v1742*int32(28)
	v1820 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1819)), 22, 2))))
	v1822 = v1820 - int64(1)
	if base.Ui64(v1822) <= base.Ui64(int64(250)) {
		goto L428
	} else {
		goto L429
	}
L414:
	;
	v1771 = v1531 + int32(167)
	v1774 = base.I64_extend_i32_u(v1759)
	if base.Ui64(v1774) <= base.Ui64(int64(250)) {
		goto L416
	} else {
		goto L417
	}
L415:
	;
	v1806 = F__ZN6String6appendEPKcm(m, v1764, v1771, v1802-(v1531+int32(167)))
	mBase = m.M
	v1807 = m.ExcPending
	if v1807 != 0 {
		goto L376
	} else {
		goto L425
	}
L416:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1771)), 0, 1))) = uint8(v1774)
	v1802 = v1531 + int32(168)
	goto L415
L417:
	;
	goto L418
L418:
	;
	if base.Ui64(v1774) <= base.Ui64(int64(65535)) {
		goto L419
	} else {
		goto L420
	}
L419:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1771)), 1, 2))) = uint16(v1774)
	v1783 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1771)), 0, 1))) = uint8(v1783)
	v1802 = v1531 + int32(170)
	goto L415
L420:
	;
	goto L421
L421:
	;
	if base.Ui64(v1774) <= base.Ui64(int64(16777215)) {
		goto L422
	} else {
		goto L423
	}
L422:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1771)), 1, 2))) = uint16(v1774)
	v1790 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1771)), 0, 1))) = uint8(v1790)
	v1793 = int64(base.Ui64(v1774) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1771)), 3, 1))) = uint8(v1793)
	v1802 = v1531 + int32(171)
	goto L415
L423:
	;
	goto L424
L424:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1771)), 1, 8))) = v1774
	v1798 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1771)), 0, 1))) = uint8(v1798)
	v1802 = v1531 + int32(176)
	goto L415
L425:
	;
	v1808 = F__ZN6String6appendEPKcm(m, v1764, v1760, v1759)
	mBase = m.M
	v1809 = m.ExcPending
	if v1809 != 0 {
		goto L376
	} else {
		goto L426
	}
L426:
	;
	v1964 = v1808
	goto L373
L427:
	;
	v1854 = F__ZN6String6appendEPKcm(m, v1531+int32(12), v1813, v1850-(v1531+int32(167)))
	mBase = m.M
	v1855 = m.ExcPending
	if v1855 != 0 {
		goto L376
	} else {
		goto L437
	}
L428:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1813)), 0, 1))) = uint8(v1822)
	v1850 = v1531 + int32(168)
	goto L427
L429:
	;
	goto L430
L430:
	;
	if base.Ui64(v1822) <= base.Ui64(int64(65535)) {
		goto L431
	} else {
		goto L432
	}
L431:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1813)), 1, 2))) = uint16(v1822)
	v1831 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1813)), 0, 1))) = uint8(v1831)
	v1850 = v1531 + int32(170)
	goto L427
L432:
	;
	goto L433
L433:
	;
	if base.Ui64(v1822) <= base.Ui64(int64(16777215)) {
		goto L434
	} else {
		goto L435
	}
L434:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1813)), 1, 2))) = uint16(v1822)
	v1838 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1813)), 0, 1))) = uint8(v1838)
	v1841 = int64(base.Ui64(v1822) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1813)), 3, 1))) = uint8(v1841)
	v1850 = v1531 + int32(171)
	goto L427
L435:
	;
	goto L436
L436:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1813)), 1, 8))) = v1822
	v1846 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1813)), 0, 1))) = uint8(v1846)
	v1850 = v1531 + int32(176)
	goto L427
L437:
	;
	v1856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1819)), 12, 4)))
	v1860 = v1531 + int32(167)
	v1863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	v1864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 116, 4)))
	v1865 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1819)), 22, 2))))
	v1871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1864+v1865<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v1872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1871)), 0, 4)))
	v1873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1872)), 228, 4)))
	v1874 = m.T0[v1873].(func(*base.Module, int32) int32)(m, v1871)
	mBase = m.M
	v1875 = m.ExcPending
	if v1875 != 0 {
		goto L376
	} else {
		goto L438
	}
L438:
	;
	if v1874 != v1856 {
		goto L439
	} else {
		goto L440
	}
L439:
	;
	v1877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1819)), 12, 4)))
	v1878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1819)), 0, 4)))
	v1879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1878)), 0, 4)))
	v1880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 444, 4)))
	v1881 = m.T0[v1880].(func(*base.Module, int32) int32)(m, v1878)
	mBase = m.M
	v1882 = m.ExcPending
	if v1882 != 0 {
		goto L376
	} else {
		goto L442
	}
L440:
	;
	v1888 = int64(0)
	goto L441
L441:
	;
	if base.Ui64(v1888) <= base.Ui64(int64(250)) {
		goto L444
	} else {
		goto L445
	}
L442:
	;
	v1883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1881)), 88, 4)))
	v1884 = base.I32_div_u_s(v1877, v1883)
	v1888 = base.I64_extend_i32_u(v1884)
	goto L441
L443:
	;
	v1920 = F__ZN6String6appendEPKcm(m, v1531+int32(12), v1860, v1916-(v1531+int32(167)))
	mBase = m.M
	v1921 = m.ExcPending
	if v1921 != 0 {
		goto L376
	} else {
		goto L453
	}
L444:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 0, 1))) = uint8(v1888)
	v1916 = v1531 + int32(168)
	goto L443
L445:
	;
	goto L446
L446:
	;
	if base.Ui64(v1888) <= base.Ui64(int64(65535)) {
		goto L447
	} else {
		goto L448
	}
L447:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 1, 2))) = uint16(v1888)
	v1897 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 0, 1))) = uint8(v1897)
	v1916 = v1531 + int32(170)
	goto L443
L448:
	;
	goto L449
L449:
	;
	if base.Ui64(v1888) <= base.Ui64(int64(16777215)) {
		goto L450
	} else {
		goto L451
	}
L450:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 1, 2))) = uint16(v1888)
	v1904 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 0, 1))) = uint8(v1904)
	v1907 = int64(base.Ui64(v1888) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 3, 1))) = uint8(v1907)
	v1916 = v1531 + int32(171)
	goto L443
L451:
	;
	goto L452
L452:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 1, 8))) = v1888
	v1912 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 0, 1))) = uint8(v1912)
	v1916 = v1531 + int32(176)
	goto L443
L453:
	;
	v1742 = v1742 + int32(1)
	goto L409
L454:
	;
	v1948 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 32, 1))) = uint8(v1948)
	goto L457
L455:
	;
	goto L456
L456:
	;
	{
		m.ExcTag = uint32(v1941)
		m.ExcVals[0] = uint64(v1942)
		m.ExcPending = 1
	}
	goto L9
L457:
	;
	v1950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 16, 4)))
	F_my_free(m, v1950)
	mBase = m.M
	v1952 = m.ExcPending
	if v1952 != 0 {
		goto L459
	} else {
		goto L460
	}
L458:
	;
	goto L456
L459:
	;
	m.ExcPending = 0
	m.G0 = v1531
	F__ZSt9terminatev(m)
	mBase = m.M
	v1958 = m.ExcPending
	if v1958 != 0 {
		goto L9
	} else {
		goto L461
	}
L460:
	;
	goto L458
L461:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L462:
	;
	v1980 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 32, 1))) = uint8(v1980)
	goto L463
L463:
	;
	v1982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 16, 4)))
	F_my_free(m, v1982)
	mBase = m.M
	v1984 = m.ExcPending
	if v1984 != 0 {
		goto L465
	} else {
		goto L466
	}
L464:
	;
	v1995 = v1964
	goto L362
L465:
	;
	m.ExcPending = 0
	m.G0 = v1531
	F__ZSt9terminatev(m)
	mBase = m.M
	v1990 = m.ExcPending
	if v1990 != 0 {
		goto L9
	} else {
		goto L467
	}
L466:
	;
	goto L464
L467:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L468:
	;
	goto L113
L469:
	;
	return int32(0)
L470:
	;
	v2074 = F__ZN9Log_eventD2Ev(m, v40)
	mBase = m.M
	v2075 = m.ExcPending
	if v2075 != 0 {
		goto L469
	} else {
		goto L471
	}
L471:
	;
	{
		m.ExcTag = uint32(v2066)
		m.ExcVals[0] = uint64(v2067)
		m.ExcPending = 1
	}
	goto L469
L472:
	;
	v2208 = F__ZN19Table_map_log_eventD2Ev(m, v40)
	mBase = m.M
	v2209 = m.ExcPending
	if v2209 != 0 {
		goto L469
	} else {
		goto L520
	}
L473:
	;
	v2086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471048, 0, 4)))
	v2090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v2086<<(uint(int32(5))%32))), 7552, 4)))
	goto L476
L474:
	;
	v2148 = int32(0)
	if v2094 == v2148 {
		v2194 = v2148
		goto L498
	} else {
		goto L499
	}
L475:
	;
	v2141 = int32(m.ExcTag)
	v2142 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	v2145 = F__ZN19Table_map_log_eventD2Ev(m, v40)
	mBase = m.M
	v2146 = m.ExcPending
	if v2146 != 0 {
		goto L469
	} else {
		goto L496
	}
L476:
	;
	if v34 != 0 {
		goto L477
	} else {
		goto L478
	}
L477:
	;
	v2093 = int32(272)
	goto L479
L478:
	;
	v2093 = int32(8)
	goto L479
L479:
	;
	v2094 = v2090 + v2093
	v2097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 44, 4)))
	if v2097 == int32(3) {
		goto L480
	} else {
		goto L481
	}
L480:
	;
	v2100 = int32(27470768)
	goto L482
L481:
	;
	v2100 = v2094 + int32(232)
	goto L482
L482:
	;
	v2101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2100)), 0, 4)))
	v2102, v2102__h = 0x0, 0x0
	v2103 = int32(4)
	base.Simd_p_v128_store(m, v20, v2103, v2102, v2102__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v2094
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v2094
	if v2101 != int32(255) {
		goto L483
	} else {
		goto L484
	}
L483:
	;
	v2113 = v2103
	goto L485
L484:
	;
	v2113 = int32(0)
	goto L485
L485:
	;
	if v2101 != 0 {
		goto L486
	} else {
		goto L487
	}
L486:
	;
	v2115 = v2113
	goto L488
L487:
	;
	v2115 = int32(0)
	goto L488
L488:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v2115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(9369)
	v2119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v2120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2119)), 4, 4)))
	v2121 = m.T0[v2120].(func(*base.Module, int32, int32) int32)(m, v40, v20)
	mBase = m.M
	v2122 = m.ExcPending
	if v2122 != 0 {
		goto L475
	} else {
		goto L489
	}
L489:
	;
	v2123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v2124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2123)), 20, 4)))
	v2125 = m.T0[v2124].(func(*base.Module, int32) int32)(m, v40)
	mBase = m.M
	v2126 = m.ExcPending
	if v2126 != 0 {
		goto L475
	} else {
		goto L490
	}
L490:
	;
	v2127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	if v2127 != 0 {
		goto L491
	} else {
		goto L492
	}
L491:
	;
	v2128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2127)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2127)), 228, 4))) = v2128 | v2125
	goto L493
L492:
	;
	goto L493
L493:
	;
	if v2121 == int32(0) {
		goto L472
	} else {
		goto L494
	}
L494:
	;
	F__ZN9Event_log15set_write_errorEP3THDb(m, int32(27466696), l0, v32&int32(1))
	mBase = m.M
	v2137 = m.ExcPending
	if v2137 != 0 {
		goto L475
	} else {
		goto L495
	}
L495:
	;
	goto L474
L496:
	;
	{
		m.ExcTag = uint32(v2141)
		m.ExcVals[0] = uint64(v2142)
		m.ExcPending = 1
	}
	goto L469
L497:
	;
	if v2194 == int32(0) {
		goto L472
	} else {
		goto L517
	}
L498:
	;
	goto L497
L499:
	;
	v2151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v2152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2151)), 556, 4)))
	if v2152 != int32(5) {
		goto L500
	} else {
		goto L501
	}
L500:
	;
	v2173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2094)), 224, 4)))
	if v2173 == int32(0) {
		goto L511
	} else {
		goto L512
	}
L501:
	;
	v2155 = int32(1)
	v2156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2151)), 8, 4)))
	if v2156 <= int32(1196) {
		goto L502
	} else {
		goto L503
	}
L502:
	;
	if base.Ui32(v2156-int32(41)) < base.Ui32(int32(2)) {
		v2194 = v2155
		goto L498
	} else {
		goto L505
	}
L503:
	;
	goto L504
L504:
	;
	if v2156 == int32(1197) {
		v2194 = v2155
		goto L498
	} else {
		goto L507
	}
L505:
	;
	if v2156 != int32(1026) {
		goto L500
	} else {
		goto L506
	}
L506:
	;
	v2194 = v2155
	goto L498
L507:
	;
	if v2156 == int32(1598) {
		v2194 = v2155
		goto L498
	} else {
		goto L508
	}
L508:
	;
	if v2156 == int32(1705) {
		v2194 = v2155
		goto L498
	} else {
		goto L509
	}
L509:
	;
	goto L500
L510:
	;
	v2194 = int32(0)
	goto L498
L511:
	;
	v2176 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2094)), 256, 4))))
	v2177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2094)), 0, 8)))
	v2178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2094)), 40, 4)))
	v2179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2094)), 32, 4)))
	if v2176 == v2177+base.I64_extend_i32_s(v2178-v2179) {
		goto L510
	} else {
		goto L514
	}
L512:
	;
	goto L513
L513:
	;
	v2190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2094)), 136, 4)))
	if v2190 != 0 {
		v2194 = int32(1)
		goto L498
	} else {
		goto L516
	}
L514:
	;
	v2184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2094)), 228, 1))))
	if v2184&int32(10) == int32(0) {
		goto L510
	} else {
		goto L515
	}
L515:
	;
	goto L513
L516:
	;
	goto L510
L517:
	;
	v2197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v2198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2197)), 112, 1))))
	if v2198&int32(32) == int32(0) {
		goto L472
	} else {
		goto L518
	}
L518:
	;
	v2203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 492, 4)))
	if v2203 != int32(1) {
		goto L472
	} else {
		goto L519
	}
L519:
	;
	v2206 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2094)), 237, 1))) = uint8(v2206)
	goto L472
L520:
	;
	m.G0 = v20 + int32(1232)
	return v2121
}
func F__ZN13MYSQL_BIN_LOG18start_union_eventsEP3THDx(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10552, 8))) = l1
	v4 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10546, 1))) = uint8(v4)
	v6 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10544, 2))) = uint16(v6)
	return
}
func F__ZN13MYSQL_BIN_LOG20read_state_from_fileEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v179 int32
	_ = v179
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v349 int32
	_ = v349
	var v357 int32
	_ = v357
	var v364 int32
	_ = v364
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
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
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v414 int32
	_ = v414
	var v425 int32
	_ = v425
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v547 int64
	_ = v547
	var v550 int64
	_ = v550
	var v556 int64
	_ = v556
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v590 int32
	_ = v590
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v632 int64
	_ = v632
	var v640 int64
	_ = v640
	var v646 int64
	_ = v646
	var v659 int64
	_ = v659
	var v668 int64
	_ = v668
	var v680 int64
	_ = v680
	var v682 int32
	_ = v682
	var v715 int64
	_ = v715
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v726 int32
	_ = v726
	var v728 int32
	_ = v728
	var v730 int32
	_ = v730
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v756 int32
	_ = v756
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v767 int32
	_ = v767
	var v777 int32
	_ = v777
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v790 int32
	_ = v790
	var v796 int32
	_ = v796
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v816 int32
	_ = v816
	var v821 int32
	_ = v821
	var v834 int32
	_ = v834
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v847 int32
	_ = v847
	var v854 int32
	_ = v854
	var v862 int32
	_ = v862
	var v869 int32
	_ = v869
	var v876 int32
	_ = v876
	var v881 int32
	_ = v881
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v896 int32
	_ = v896
	var v902 int32
	_ = v902
	var v919 int32
	_ = v919
	var v930 int32
	_ = v930
	var v941 int32
	_ = v941
	var v945 int32
	_ = v945
	var v956 int32
	_ = v956
	var v958 int32
	_ = v958
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v975 int32
	_ = v975
	var v979 int32
	_ = v979
	var v984 int32
	_ = v984
	var v986 int32
	_ = v986
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v1005 int32
	_ = v1005
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1013 int32
	_ = v1013
	var v1017 int32
	_ = v1017
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1030 int32
	_ = v1030
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1043 int32
	_ = v1043
	var v1045 int32
	_ = v1045
	var v1052 int64
	_ = v1052
	var v1055 int64
	_ = v1055
	var v1061 int64
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1064 int32
	_ = v1064
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1073 int32
	_ = v1073
	var v1075 int32
	_ = v1075
	var v1081 int32
	_ = v1081
	var v1084 int32
	_ = v1084
	var v1095 int32
	_ = v1095
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1137 int64
	_ = v1137
	var v1145 int64
	_ = v1145
	var v1151 int64
	_ = v1151
	var v1164 int64
	_ = v1164
	var v1173 int64
	_ = v1173
	var v1185 int64
	_ = v1185
	var v1187 int32
	_ = v1187
	var v1220 int64
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1224 int32
	_ = v1224
	var v1226 int32
	_ = v1226
	var v1231 int32
	_ = v1231
	var v1233 int32
	_ = v1233
	var v1235 int32
	_ = v1235
	var v1248 int32
	_ = v1248
	var v1250 int32
	_ = v1250
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1261 int32
	_ = v1261
	var v1267 int32
	_ = v1267
	var v1269 int32
	_ = v1269
	var v1272 int32
	_ = v1272
	var v1282 int32
	_ = v1282
	var v1287 int32
	_ = v1287
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1295 int32
	_ = v1295
	var v1301 int32
	_ = v1301
	var v1313 int32
	_ = v1313
	var v1315 int32
	_ = v1315
	var v1321 int32
	_ = v1321
	var v1326 int32
	_ = v1326
	var v1339 int32
	_ = v1339
	var v1345 int32
	_ = v1345
	var v1347 int32
	_ = v1347
	var v1349 int32
	_ = v1349
	var v1352 int32
	_ = v1352
	var v1359 int32
	_ = v1359
	var v1367 int32
	_ = v1367
	var v1374 int32
	_ = v1374
	var v1381 int32
	_ = v1381
	var v1386 int32
	_ = v1386
	var v1388 int32
	_ = v1388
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
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1401 int32
	_ = v1401
	var v1407 int32
	_ = v1407
	var v1424 int32
	_ = v1424
	var v1435 int32
	_ = v1435
	var v1446 int32
	_ = v1446
	var v1450 int32
	_ = v1450
	var v1461 int32
	_ = v1461
	var v1463 int32
	_ = v1463
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1480 int32
	_ = v1480
	var v1484 int32
	_ = v1484
	var v1489 int32
	_ = v1489
	var v1491 int32
	_ = v1491
	var v1497 int32
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1510 int32
	_ = v1510
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1518 int32
	_ = v1518
	var v1522 int32
	_ = v1522
	var v1530 int32
	_ = v1530
	var v1531 int32
	_ = v1531
	var v1535 int32
	_ = v1535
	var v1540 int32
	_ = v1540
	var v1542 int32
	_ = v1542
	var v1543 int32
	_ = v1543
	var v1548 int32
	_ = v1548
	var v1550 int32
	_ = v1550
	var v1557 int64
	_ = v1557
	var v1560 int64
	_ = v1560
	var v1566 int64
	_ = v1566
	var v1567 int32
	_ = v1567
	var v1569 int32
	_ = v1569
	var v1574 int32
	_ = v1574
	var v1576 int32
	_ = v1576
	var v1578 int32
	_ = v1578
	var v1580 int32
	_ = v1580
	var v1586 int32
	_ = v1586
	var v1589 int32
	_ = v1589
	var v1600 int32
	_ = v1600
	var v1622 int32
	_ = v1622
	var v1623 int32
	_ = v1623
	var v1642 int64
	_ = v1642
	var v1650 int64
	_ = v1650
	var v1656 int64
	_ = v1656
	var v1669 int64
	_ = v1669
	var v1678 int64
	_ = v1678
	var v1690 int64
	_ = v1690
	var v1692 int32
	_ = v1692
	var v1725 int64
	_ = v1725
	var v1726 int32
	_ = v1726
	var v1730 int32
	_ = v1730
	var v1734 int32
	_ = v1734
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1751 int32
	_ = v1751
	var v1758 int32
	_ = v1758
	var v1769 int32
	_ = v1769
	var v1772 int32
	_ = v1772
	var v1773 int32
	_ = v1773
	var v1775 int32
	_ = v1775
	var v1789 int32
	_ = v1789
	var v1790 int32
	_ = v1790
	var v1796 int32
	_ = v1796
	var v1799 int32
	_ = v1799
	v1 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(720)
	m.G0 = v17
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407264, 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129028, 0, 4)))
	v27 = F_fn_format(m, v17+int32(48), v22, v24, int32(8620993), int32(4))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v35 = F_my_open(m, v17+int32(48), int32(67108864), int32(0))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v17 + int32(720)
	return v1799
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v17 + int32(48)
	F__Z15sql_print_errorPKcz(m, int32(8863183), v17)
	mBase = m.M
	v1796 = m.ExcPending
	if v1796 != 0 {
		goto L1
	} else {
		goto L361
	}
L5:
	;
	if v35 < int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v39 = m.G1
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(368))), 0, 4)))
	goto L9
L7:
	;
	goto L8
L8:
	;
	v110 = F_init_io_cache_ext(m, v17+int32(560), v35, int32(4096), int32(1), int64(0), int32(0), int32(48))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L1
	} else {
		goto L24
	}
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v43 != int32(44) {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v47 = F___pthread_mutex_lock(m, int32(27470992))
	mBase = m.M
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470936, 0, 4)))
	if v49 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v51 = v1
	goto L14
L12:
	;
	goto L13
L13:
	;
	F_my_hash_reset(m, int32(27470924))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L1
	} else {
		goto L22
	}
L14:
	;
	v64 = int32(27470924)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470924, 12, 4)))
	if base.Ui32(v51) < base.Ui32(v66) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L13
L16:
	;
	F_my_hash_free(m, v73+int32(4))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L1
	} else {
		goto L20
	}
L17:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470924, 20, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v51*int32(12))), 8, 4)))
	v73 = v72
	goto L19
L18:
	;
	v73 = int32(0)
	goto L19
L19:
	;
	goto L16
L20:
	;
	v79 = v51 + int32(1)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470936, 0, 4)))
	if base.Ui32(v79) < base.Ui32(v81) {
		v51 = v79
		goto L14
	} else {
		goto L21
	}
L21:
	;
	goto L15
L22:
	;
	v101 = F___pthread_mutex_unlock(m, int32(27470992))
	mBase = m.M
	v1799 = int32(2)
	goto L3
L23:
	;
	v1789 = F_my_close(m, v35, int32(0))
	mBase = m.M
	v1790 = m.ExcPending
	if v1790 != 0 {
		goto L1
	} else {
		goto L360
	}
L24:
	;
	if v110 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v17 + int32(48)
	F__Z15sql_print_errorPKcz(m, int32(8863183), v17+int32(32))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L1
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v122 = m.G0
	v124 = v122 - int32(80)
	m.G0 = v124
	v127 = F___pthread_mutex_lock(m, int32(27470992))
	mBase = m.M
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470936, 0, 4)))
	if v129 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v1775 = v110
	goto L23
L29:
	;
	v133 = v1
	goto L32
L30:
	;
	goto L31
L31:
	;
	F_my_hash_reset(m, int32(27470924))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L1
	} else {
		goto L40
	}
L32:
	;
	v144 = int32(27470924)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470924, 12, 4)))
	if base.Ui32(v133) < base.Ui32(v146) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L31
L34:
	;
	F_my_hash_free(m, v153+int32(4))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L1
	} else {
		goto L38
	}
L35:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470924, 20, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v133*int32(12))), 8, 4)))
	v153 = v152
	goto L37
L36:
	;
	v153 = int32(0)
	goto L37
L37:
	;
	goto L34
L38:
	;
	v159 = v133 + int32(1)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470936, 0, 4)))
	if base.Ui32(v159) < base.Ui32(v161) {
		v133 = v159
		goto L32
	} else {
		goto L39
	}
L39:
	;
	goto L33
L40:
	;
	goto L41
L41:
	;
	v197 = F_my_b_gets(m, v17+int32(560), v124+int32(32), int32(44))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L1
	} else {
		goto L44
	}
L42:
	;
	v1758 = F___pthread_mutex_unlock(m, int32(27470992))
	mBase = m.M
	m.G0 = v124 + int32(80)
	if v1751 != 0 {
		goto L355
	} else {
		goto L356
	}
L43:
	;
	goto L42
L44:
	;
	if v197 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v1751 = int32(0)
	goto L43
L46:
	;
	goto L47
L47:
	;
	v203 = v124 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 28, 4))) = v203
	v205 = int32(1)
	v206 = int32(8)
	v207 = v124 + v206
	v208 = m.G0
	v209 = int32(16)
	v210 = v208 - v209
	m.G0 = v210
	v214 = v203 + v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4))) = v214
	v217 = v124 + int32(28)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v219 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4))) = v219
	v223 = v210 + int32(12)
	v225 = v210 + v206
	v238 = m.G0
	v240 = v238 - v209
	if v223 == v219 {
		goto L52
	} else {
		goto L53
	}
L48:
	;
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
	if v716 != 0 {
		v1734 = v205
		goto L146
	} else {
		goto L147
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682)), 0, 4))) = v218
	v715 = int64(0)
	goto L48
L50:
	;
	if v342&int32(255) == int32(45) {
		goto L69
	} else {
		goto L70
	}
L51:
	;
	v335 = v240 + int32(12)
	v337 = v257
	v339 = v259
	v342 = v262
	v349 = v257 + int32(65535)
	goto L50
L52:
	;
	v244 = v240 + int32(12)
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))))
	if v245 == int32(0) {
		v682 = v244
		goto L49
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	if base.Ui32(v282) <= base.Ui32(v218) {
		v316 = v218
		goto L60
	} else {
		goto L61
	}
L55:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v257 = v218
	v259 = v218 + int32(65535)
	v262 = v245
	goto L56
L56:
	;
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+int32(1)+v262&int32(255))), 0, 1))))
	if v272&int32(8) == int32(0) {
		goto L51
	} else {
		goto L58
	}
L57:
	;
	v682 = v244
	goto L49
L58:
	;
	v277 = int32(1)
	v280 = v257 + v277
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 1))))
	if v281 != 0 {
		v257 = v280
		v259 = v259 + v277
		v262 = v281
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	if v316 == v282 {
		v682 = v223
		goto L49
	} else {
		goto L66
	}
L61:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v291 = v218
	goto L62
L62:
	;
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 1))))
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+int32(1)+v303)), 0, 1))))
	if v305&int32(8) == int32(0) {
		v316 = v291
		goto L60
	} else {
		goto L64
	}
L63:
	;
	v316 = v282
	goto L60
L64:
	;
	v311 = v291 + int32(1)
	if v311 != v282 {
		v291 = v311
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))))
	v335 = v223
	v337 = v316
	v339 = v282
	v342 = v329
	v349 = v282
	goto L50
L67:
	;
	if v383&int32(255) == int32(48) {
		goto L82
	} else {
		goto L83
	}
L68:
	;
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 1))))
	v382 = v376
	v383 = v381
	v384 = v378
	v385 = v380
	v386 = v379
	goto L67
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(-1)
	v357 = v337 + int32(1)
	if v357 == v349 {
		v682 = v335
		goto L49
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(0)
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
	if v364 != int32(43) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v376 = v357
	v378 = int32(368547758)
	v379 = int32(8)
	v380 = int32(92233720)
	goto L68
L73:
	;
	v382 = v337
	v383 = v364
	v384 = int32(737095516)
	v385 = int32(184467440)
	v386 = int32(15)
	goto L67
L74:
	;
	goto L75
L75:
	;
	v371 = v337 + int32(1)
	if v371 == v349 {
		v682 = v335
		goto L49
	} else {
		goto L76
	}
L76:
	;
	v376 = v371
	v378 = int32(737095516)
	v379 = int32(15)
	v380 = int32(184467440)
	goto L68
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(34)
	if v342&int32(255) == int32(45) {
		goto L143
	} else {
		goto L144
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v566
	v659 = base.I64_extend_i32_u(v530)*int64(10) + base.I64_extend_i32_u(v487)*int64(10000000000) + base.I64_extend_i32_u(v559)&int64(255)
	if v342&int32(255) == int32(45) {
		goto L139
	} else {
		goto L140
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v533
	v640 = base.I64_extend_i32_u(v530) + base.I64_extend_i32_u(v487)*int64(1000000000)
	if v342&int32(255) == int32(45) {
		goto L136
	} else {
		goto L137
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v613
	if v342&int32(255) == int32(45) {
		goto L133
	} else {
		goto L134
	}
L81:
	;
	if base.Ui32(v349) < base.Ui32(v436) {
		goto L93
	} else {
		goto L94
	}
L82:
	;
	v391 = int32(0)
	if v382+int32(1) == v349 {
		v612 = v391
		v613 = v339
		goto L80
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v425 = v383 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v425&int32(255)) {
		v682 = v335
		goto L49
	} else {
		goto L92
	}
L85:
	;
	v397 = v382 + int32(10)
	goto L86
L86:
	;
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397-int32(9))), 0, 1))))
	if v414 == int32(48) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v436 = v397
	v440 = v391
	v451 = v397 - int32(9)
	goto L81
L88:
	;
	if v397-int32(8) != v349 {
		v397 = v397 + int32(1)
		goto L86
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	goto L87
L91:
	;
	v612 = v391
	v613 = v339
	goto L80
L92:
	;
	v436 = v382 + int32(9)
	v440 = v425 & int32(255)
	v451 = v382 + int32(1)
	goto L81
L93:
	;
	v453 = v349
	goto L95
L94:
	;
	v453 = v436
	goto L95
L95:
	;
	if v451 != v453 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v459 = v440
	v460 = v451
	goto L99
L97:
	;
	v487 = v440
	v488 = v451
	goto L98
L98:
	;
	if v488 == v349 {
		v612 = v487
		v613 = v488
		goto L80
	} else {
		goto L103
	}
L99:
	;
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 1))))
	v474 = (v470 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v474) {
		v612 = v459
		v613 = v460
		goto L80
	} else {
		goto L101
	}
L100:
	;
	v487 = v479
	v488 = v481
	goto L98
L101:
	;
	v479 = v459*int32(10) + v474
	v481 = v460 + int32(1)
	if v481 != v453 {
		v459 = v479
		v460 = v481
		goto L99
	} else {
		goto L102
	}
L102:
	;
	goto L100
L103:
	;
	v500 = v488 + int32(9)
	if base.Ui32(v349) < base.Ui32(v500) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v502 = v349
	goto L106
L105:
	;
	v502 = v500
	goto L106
L106:
	;
	v503 = int32(0)
	v508 = v503
	v512 = v503
	goto L109
L107:
	;
	v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 0, 1))))
	v559 = v557 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v559&int32(255)) {
		goto L79
	} else {
		goto L118
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v538
	v547 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v538-v488)<<(uint(int32(2))%32))), 8966064, 4))))
	v550 = base.I64_extend_i32_u(v540) + v547*base.I64_extend_i32_u(v487)
	if v342&int32(255) == int32(45) {
		goto L115
	} else {
		goto L116
	}
L109:
	;
	v520 = v508 + v488
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 1))))
	v525 = (v521 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v525) {
		v538 = v520
		v540 = v512
		goto L108
	} else {
		goto L111
	}
L110:
	;
	if v349 != v502 {
		goto L107
	} else {
		goto L113
	}
L111:
	;
	v530 = v512*int32(10) + v525
	v532 = v508 + int32(1)
	v533 = v488 + v532
	if v533 != v502 {
		v508 = v532
		v512 = v530
		goto L109
	} else {
		goto L112
	}
L112:
	;
	goto L110
L113:
	;
	if v532 == int32(9) {
		goto L79
	} else {
		goto L114
	}
L114:
	;
	v538 = v533
	v540 = v530
	goto L108
L115:
	;
	v556 = int64(0) - v550
	goto L117
L116:
	;
	v556 = v550
	goto L117
L117:
	;
	v715 = v556
	goto L48
L118:
	;
	v564 = v532 + v488
	v566 = v564 + int32(1)
	if v566 == v349 {
		goto L78
	} else {
		goto L119
	}
L119:
	;
	v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 1))))
	v570 = v568 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v570&int32(255)) {
		goto L78
	} else {
		goto L120
	}
L120:
	;
	v576 = v564 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v576
	if v576 != v349 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	v590 = v570 + v559*int32(10)
	if v487 != v385 {
		goto L128
	} else {
		goto L129
	}
L122:
	;
	v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 1))))
	if base.Ui32((v579-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L77
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	if base.Ui32(v385) < base.Ui32(v487) {
		goto L77
	} else {
		goto L127
	}
L125:
	;
	if base.Ui32(v487) <= base.Ui32(v385) {
		goto L121
	} else {
		goto L126
	}
L126:
	;
	goto L77
L127:
	;
	goto L121
L128:
	;
	v715 = base.I64_extend_i32_u(v530)*int64(100) + base.I64_extend_i32_u(v487)*int64(100000000000) + base.I64_extend_i32_u(v590)&int64(255)
	goto L48
L129:
	;
	if base.Ui32(v384) < base.Ui32(v530) {
		goto L77
	} else {
		goto L130
	}
L130:
	;
	if v530 != v384 {
		goto L128
	} else {
		goto L131
	}
L131:
	;
	if base.Ui32(v386) < base.Ui32(v590&int32(255)) {
		goto L77
	} else {
		goto L132
	}
L132:
	;
	goto L128
L133:
	;
	v632 = base.I64_extend_i32_s(int32(0) - v612)
	goto L135
L134:
	;
	v632 = base.I64_extend_i32_u(v612)
	goto L135
L135:
	;
	v715 = v632
	goto L48
L136:
	;
	v646 = int64(0) - v640
	goto L138
L137:
	;
	v646 = v640
	goto L138
L138:
	;
	v715 = v646
	goto L48
L139:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v659) {
		goto L77
	} else {
		goto L142
	}
L140:
	;
	v668 = v659
	goto L141
L141:
	;
	v715 = v668
	goto L48
L142:
	;
	v668 = int64(0) - v659
	goto L141
L143:
	;
	v680 = int64(-9223372036854775807 - 1)
	goto L145
L144:
	;
	v680 = int64(-1)
	goto L145
L145:
	;
	v715 = v680
	goto L48
L146:
	;
	m.G0 = v210 + int32(16)
	if v1734 != 0 {
		v1751 = v205
		goto L43
	} else {
		goto L352
	}
L147:
	;
	if base.Ui64(int64(4294967295)) < base.Ui64(v715) {
		v1734 = v205
		goto L146
	} else {
		goto L148
	}
L148:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
	if v719 == v214 {
		v1734 = v205
		goto L146
	} else {
		goto L149
	}
L149:
	;
	v721 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 1))))
	if v721 != int32(45) {
		v1734 = v205
		goto L146
	} else {
		goto L150
	}
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4))) = v214
	v726 = v719 + int32(1)
	v728 = v210 + int32(12)
	v730 = v210 + int32(8)
	v743 = m.G0
	v745 = v743 - int32(16)
	if v728 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L151:
	;
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
	if v1221 != 0 {
		v1734 = v205
		goto L146
	} else {
		goto L249
	}
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187)), 0, 4))) = v726
	v1220 = int64(0)
	goto L151
L153:
	;
	if v847&int32(255) == int32(45) {
		goto L172
	} else {
		goto L173
	}
L154:
	;
	v840 = v745 + int32(12)
	v842 = v762
	v844 = v764
	v847 = v767
	v854 = v762 + int32(65535)
	goto L153
L155:
	;
	v749 = v745 + int32(12)
	v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 0, 1))))
	if v750 == int32(0) {
		v1187 = v749
		goto L152
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 4)))
	if base.Ui32(v787) <= base.Ui32(v726) {
		v821 = v726
		goto L163
	} else {
		goto L164
	}
L158:
	;
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v762 = v726
	v764 = v719 + int32(65536)
	v767 = v750
	goto L159
L159:
	;
	v777 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756+int32(1)+v767&int32(255))), 0, 1))))
	if v777&int32(8) == int32(0) {
		goto L154
	} else {
		goto L161
	}
L160:
	;
	v1187 = v749
	goto L152
L161:
	;
	v782 = int32(1)
	v785 = v762 + v782
	v786 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 1))))
	if v786 != 0 {
		v762 = v785
		v764 = v764 + v782
		v767 = v786
		goto L159
	} else {
		goto L162
	}
L162:
	;
	goto L160
L163:
	;
	if v821 == v787 {
		v1187 = v728
		goto L152
	} else {
		goto L169
	}
L164:
	;
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v796 = v726
	goto L165
L165:
	;
	v808 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 0, 1))))
	v810 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790+int32(1)+v808)), 0, 1))))
	if v810&int32(8) == int32(0) {
		v821 = v796
		goto L163
	} else {
		goto L167
	}
L166:
	;
	v821 = v787
	goto L163
L167:
	;
	v816 = v796 + int32(1)
	if v816 != v787 {
		v796 = v816
		goto L165
	} else {
		goto L168
	}
L168:
	;
	goto L166
L169:
	;
	v834 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 0, 1))))
	v840 = v728
	v842 = v821
	v844 = v787
	v847 = v834
	v854 = v787
	goto L153
L170:
	;
	if v888&int32(255) == int32(48) {
		goto L185
	} else {
		goto L186
	}
L171:
	;
	v886 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 0, 1))))
	v887 = v881
	v888 = v886
	v889 = v883
	v890 = v885
	v891 = v884
	goto L170
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 0, 4))) = int32(-1)
	v862 = v842 + int32(1)
	if v862 == v854 {
		v1187 = v840
		goto L152
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 0, 4))) = int32(0)
	v869 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842)), 0, 1))))
	if v869 != int32(43) {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	v881 = v862
	v883 = int32(368547758)
	v884 = int32(8)
	v885 = int32(92233720)
	goto L171
L176:
	;
	v887 = v842
	v888 = v869
	v889 = int32(737095516)
	v890 = int32(184467440)
	v891 = int32(15)
	goto L170
L177:
	;
	goto L178
L178:
	;
	v876 = v842 + int32(1)
	if v876 == v854 {
		v1187 = v840
		goto L152
	} else {
		goto L179
	}
L179:
	;
	v881 = v876
	v883 = int32(737095516)
	v884 = int32(15)
	v885 = int32(184467440)
	goto L171
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 0, 4))) = int32(34)
	if v847&int32(255) == int32(45) {
		goto L246
	} else {
		goto L247
	}
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4))) = v1071
	v1164 = base.I64_extend_i32_u(v1035)*int64(10) + base.I64_extend_i32_u(v992)*int64(10000000000) + base.I64_extend_i32_u(v1064)&int64(255)
	if v847&int32(255) == int32(45) {
		goto L242
	} else {
		goto L243
	}
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4))) = v1038
	v1145 = base.I64_extend_i32_u(v1035) + base.I64_extend_i32_u(v992)*int64(1000000000)
	if v847&int32(255) == int32(45) {
		goto L239
	} else {
		goto L240
	}
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4))) = v1118
	if v847&int32(255) == int32(45) {
		goto L236
	} else {
		goto L237
	}
L184:
	;
	if base.Ui32(v854) < base.Ui32(v941) {
		goto L196
	} else {
		goto L197
	}
L185:
	;
	v896 = int32(0)
	if v887+int32(1) == v854 {
		v1117 = v896
		v1118 = v844
		goto L183
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	v930 = v888 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v930&int32(255)) {
		v1187 = v840
		goto L152
	} else {
		goto L195
	}
L188:
	;
	v902 = v887 + int32(10)
	goto L189
L189:
	;
	v919 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902-int32(9))), 0, 1))))
	if v919 == int32(48) {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	v941 = v902
	v945 = v896
	v956 = v902 - int32(9)
	goto L184
L191:
	;
	if v902-int32(8) != v854 {
		v902 = v902 + int32(1)
		goto L189
	} else {
		goto L194
	}
L192:
	;
	goto L193
L193:
	;
	goto L190
L194:
	;
	v1117 = v896
	v1118 = v844
	goto L183
L195:
	;
	v941 = v887 + int32(9)
	v945 = v930 & int32(255)
	v956 = v887 + int32(1)
	goto L184
L196:
	;
	v958 = v854
	goto L198
L197:
	;
	v958 = v941
	goto L198
L198:
	;
	if v956 != v958 {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v964 = v945
	v965 = v956
	goto L202
L200:
	;
	v992 = v945
	v993 = v956
	goto L201
L201:
	;
	if v993 == v854 {
		v1117 = v992
		v1118 = v993
		goto L183
	} else {
		goto L206
	}
L202:
	;
	v975 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 0, 1))))
	v979 = (v975 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v979) {
		v1117 = v964
		v1118 = v965
		goto L183
	} else {
		goto L204
	}
L203:
	;
	v992 = v984
	v993 = v986
	goto L201
L204:
	;
	v984 = v964*int32(10) + v979
	v986 = v965 + int32(1)
	if v986 != v958 {
		v964 = v984
		v965 = v986
		goto L202
	} else {
		goto L205
	}
L205:
	;
	goto L203
L206:
	;
	v1005 = v993 + int32(9)
	if base.Ui32(v854) < base.Ui32(v1005) {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v1007 = v854
	goto L209
L208:
	;
	v1007 = v1005
	goto L209
L209:
	;
	v1008 = int32(0)
	v1013 = v1008
	v1017 = v1008
	goto L212
L210:
	;
	v1062 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038)), 0, 1))))
	v1064 = v1062 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v1064&int32(255)) {
		goto L182
	} else {
		goto L221
	}
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4))) = v1043
	v1052 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v1043-v993)<<(uint(int32(2))%32))), 8966064, 4))))
	v1055 = base.I64_extend_i32_u(v1045) + v1052*base.I64_extend_i32_u(v992)
	if v847&int32(255) == int32(45) {
		goto L218
	} else {
		goto L219
	}
L212:
	;
	v1025 = v1013 + v993
	v1026 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 0, 1))))
	v1030 = (v1026 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v1030) {
		v1043 = v1025
		v1045 = v1017
		goto L211
	} else {
		goto L214
	}
L213:
	;
	if v854 != v1007 {
		goto L210
	} else {
		goto L216
	}
L214:
	;
	v1035 = v1017*int32(10) + v1030
	v1037 = v1013 + int32(1)
	v1038 = v993 + v1037
	if v1038 != v1007 {
		v1013 = v1037
		v1017 = v1035
		goto L212
	} else {
		goto L215
	}
L215:
	;
	goto L213
L216:
	;
	if v1037 == int32(9) {
		goto L182
	} else {
		goto L217
	}
L217:
	;
	v1043 = v1038
	v1045 = v1035
	goto L211
L218:
	;
	v1061 = int64(0) - v1055
	goto L220
L219:
	;
	v1061 = v1055
	goto L220
L220:
	;
	v1220 = v1061
	goto L151
L221:
	;
	v1069 = v1037 + v993
	v1071 = v1069 + int32(1)
	if v1071 == v854 {
		goto L181
	} else {
		goto L222
	}
L222:
	;
	v1073 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 0, 1))))
	v1075 = v1073 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v1075&int32(255)) {
		goto L181
	} else {
		goto L223
	}
L223:
	;
	v1081 = v1069 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4))) = v1081
	if v1081 != v854 {
		goto L225
	} else {
		goto L226
	}
L224:
	;
	v1095 = v1075 + v1064*int32(10)
	if v992 != v890 {
		goto L231
	} else {
		goto L232
	}
L225:
	;
	v1084 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 0, 1))))
	if base.Ui32((v1084-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L180
	} else {
		goto L228
	}
L226:
	;
	goto L227
L227:
	;
	if base.Ui32(v890) < base.Ui32(v992) {
		goto L180
	} else {
		goto L230
	}
L228:
	;
	if base.Ui32(v992) <= base.Ui32(v890) {
		goto L224
	} else {
		goto L229
	}
L229:
	;
	goto L180
L230:
	;
	goto L224
L231:
	;
	v1220 = base.I64_extend_i32_u(v1035)*int64(100) + base.I64_extend_i32_u(v992)*int64(100000000000) + base.I64_extend_i32_u(v1095)&int64(255)
	goto L151
L232:
	;
	if base.Ui32(v889) < base.Ui32(v1035) {
		goto L180
	} else {
		goto L233
	}
L233:
	;
	if v1035 != v889 {
		goto L231
	} else {
		goto L234
	}
L234:
	;
	if base.Ui32(v891) < base.Ui32(v1095&int32(255)) {
		goto L180
	} else {
		goto L235
	}
L235:
	;
	goto L231
L236:
	;
	v1137 = base.I64_extend_i32_s(int32(0) - v1117)
	goto L238
L237:
	;
	v1137 = base.I64_extend_i32_u(v1117)
	goto L238
L238:
	;
	v1220 = v1137
	goto L151
L239:
	;
	v1151 = int64(0) - v1145
	goto L241
L240:
	;
	v1151 = v1145
	goto L241
L241:
	;
	v1220 = v1151
	goto L151
L242:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v1164) {
		goto L180
	} else {
		goto L245
	}
L243:
	;
	v1173 = v1164
	goto L244
L244:
	;
	v1220 = v1173
	goto L151
L245:
	;
	v1173 = int64(0) - v1164
	goto L244
L246:
	;
	v1185 = int64(-9223372036854775807 - 1)
	goto L248
L247:
	;
	v1185 = int64(-1)
	goto L248
L248:
	;
	v1220 = v1185
	goto L151
L249:
	;
	if base.Ui64(int64(4294967295)) < base.Ui64(v1220) {
		v1734 = v205
		goto L146
	} else {
		goto L250
	}
L250:
	;
	v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
	if v1224 == v214 {
		v1734 = v205
		goto L146
	} else {
		goto L251
	}
L251:
	;
	v1226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1224)), 0, 1))))
	if v1226 != int32(45) {
		v1734 = v205
		goto L146
	} else {
		goto L252
	}
L252:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4))) = v214
	v1231 = v1224 + int32(1)
	v1233 = v210 + int32(12)
	v1235 = v210 + int32(8)
	v1248 = m.G0
	v1250 = v1248 - int32(16)
	if v1233 == int32(0) {
		goto L257
	} else {
		goto L258
	}
L253:
	;
	v1726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
	if v1726 != 0 {
		v1734 = v205
		goto L146
	} else {
		goto L351
	}
L254:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1235)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1692)), 0, 4))) = v1231
	v1725 = int64(0)
	goto L253
L255:
	;
	if v1352&int32(255) == int32(45) {
		goto L274
	} else {
		goto L275
	}
L256:
	;
	v1345 = v1250 + int32(12)
	v1347 = v1267
	v1349 = v1269
	v1352 = v1272
	v1359 = v1267 + int32(65535)
	goto L255
L257:
	;
	v1254 = v1250 + int32(12)
	v1255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 0, 1))))
	if v1255 == int32(0) {
		v1692 = v1254
		goto L254
	} else {
		goto L260
	}
L258:
	;
	goto L259
L259:
	;
	v1292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 0, 4)))
	if base.Ui32(v1292) <= base.Ui32(v1231) {
		v1326 = v1231
		goto L265
	} else {
		goto L266
	}
L260:
	;
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v1267 = v1231
	v1269 = v1224 + int32(65536)
	v1272 = v1255
	goto L261
L261:
	;
	v1282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1261+int32(1)+v1272&int32(255))), 0, 1))))
	if v1282&int32(8) == int32(0) {
		goto L256
	} else {
		goto L263
	}
L262:
	;
	v1692 = v1254
	goto L254
L263:
	;
	v1287 = int32(1)
	v1290 = v1267 + v1287
	v1291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1290)), 0, 1))))
	if v1291 != 0 {
		v1267 = v1290
		v1269 = v1269 + v1287
		v1272 = v1291
		goto L261
	} else {
		goto L264
	}
L264:
	;
	goto L262
L265:
	;
	if v1326 == v1292 {
		v1692 = v1233
		goto L254
	} else {
		goto L271
	}
L266:
	;
	v1295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v1301 = v1231
	goto L267
L267:
	;
	v1313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1301)), 0, 1))))
	v1315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1295+int32(1)+v1313)), 0, 1))))
	if v1315&int32(8) == int32(0) {
		v1326 = v1301
		goto L265
	} else {
		goto L269
	}
L268:
	;
	v1326 = v1292
	goto L265
L269:
	;
	v1321 = v1301 + int32(1)
	if v1321 != v1292 {
		v1301 = v1321
		goto L267
	} else {
		goto L270
	}
L270:
	;
	goto L268
L271:
	;
	v1339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1326)), 0, 1))))
	v1345 = v1233
	v1347 = v1326
	v1349 = v1292
	v1352 = v1339
	v1359 = v1292
	goto L255
L272:
	;
	if v1393&int32(255) == int32(48) {
		goto L287
	} else {
		goto L288
	}
L273:
	;
	v1391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 1))))
	v1392 = v1386
	v1393 = v1391
	v1394 = v1388
	v1395 = v1390
	v1396 = v1389
	goto L272
L274:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1235)), 0, 4))) = int32(-1)
	v1367 = v1347 + int32(1)
	if v1367 == v1359 {
		v1692 = v1345
		goto L254
	} else {
		goto L277
	}
L275:
	;
	goto L276
L276:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1235)), 0, 4))) = int32(0)
	v1374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1347)), 0, 1))))
	if v1374 != int32(43) {
		goto L278
	} else {
		goto L279
	}
L277:
	;
	v1386 = v1367
	v1388 = int32(368547758)
	v1389 = int32(8)
	v1390 = int32(92233720)
	goto L273
L278:
	;
	v1392 = v1347
	v1393 = v1374
	v1394 = int32(737095516)
	v1395 = int32(184467440)
	v1396 = int32(15)
	goto L272
L279:
	;
	goto L280
L280:
	;
	v1381 = v1347 + int32(1)
	if v1381 == v1359 {
		v1692 = v1345
		goto L254
	} else {
		goto L281
	}
L281:
	;
	v1386 = v1381
	v1388 = int32(737095516)
	v1389 = int32(15)
	v1390 = int32(184467440)
	goto L273
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1235)), 0, 4))) = int32(34)
	if v1352&int32(255) == int32(45) {
		goto L348
	} else {
		goto L349
	}
L283:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4))) = v1576
	v1669 = base.I64_extend_i32_u(v1540)*int64(10) + base.I64_extend_i32_u(v1497)*int64(10000000000) + base.I64_extend_i32_u(v1569)&int64(255)
	if v1352&int32(255) == int32(45) {
		goto L344
	} else {
		goto L345
	}
L284:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4))) = v1543
	v1650 = base.I64_extend_i32_u(v1540) + base.I64_extend_i32_u(v1497)*int64(1000000000)
	if v1352&int32(255) == int32(45) {
		goto L341
	} else {
		goto L342
	}
L285:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4))) = v1623
	if v1352&int32(255) == int32(45) {
		goto L338
	} else {
		goto L339
	}
L286:
	;
	if base.Ui32(v1359) < base.Ui32(v1446) {
		goto L298
	} else {
		goto L299
	}
L287:
	;
	v1401 = int32(0)
	if v1392+int32(1) == v1359 {
		v1622 = v1401
		v1623 = v1349
		goto L285
	} else {
		goto L290
	}
L288:
	;
	goto L289
L289:
	;
	v1435 = v1393 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v1435&int32(255)) {
		v1692 = v1345
		goto L254
	} else {
		goto L297
	}
L290:
	;
	v1407 = v1392 + int32(10)
	goto L291
L291:
	;
	v1424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407-int32(9))), 0, 1))))
	if v1424 == int32(48) {
		goto L293
	} else {
		goto L294
	}
L292:
	;
	v1446 = v1407
	v1450 = v1401
	v1461 = v1407 - int32(9)
	goto L286
L293:
	;
	if v1407-int32(8) != v1359 {
		v1407 = v1407 + int32(1)
		goto L291
	} else {
		goto L296
	}
L294:
	;
	goto L295
L295:
	;
	goto L292
L296:
	;
	v1622 = v1401
	v1623 = v1349
	goto L285
L297:
	;
	v1446 = v1392 + int32(9)
	v1450 = v1435 & int32(255)
	v1461 = v1392 + int32(1)
	goto L286
L298:
	;
	v1463 = v1359
	goto L300
L299:
	;
	v1463 = v1446
	goto L300
L300:
	;
	if v1461 != v1463 {
		goto L301
	} else {
		goto L302
	}
L301:
	;
	v1469 = v1450
	v1470 = v1461
	goto L304
L302:
	;
	v1497 = v1450
	v1498 = v1461
	goto L303
L303:
	;
	if v1498 == v1359 {
		v1622 = v1497
		v1623 = v1498
		goto L285
	} else {
		goto L308
	}
L304:
	;
	v1480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470)), 0, 1))))
	v1484 = (v1480 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v1484) {
		v1622 = v1469
		v1623 = v1470
		goto L285
	} else {
		goto L306
	}
L305:
	;
	v1497 = v1489
	v1498 = v1491
	goto L303
L306:
	;
	v1489 = v1469*int32(10) + v1484
	v1491 = v1470 + int32(1)
	if v1491 != v1463 {
		v1469 = v1489
		v1470 = v1491
		goto L304
	} else {
		goto L307
	}
L307:
	;
	goto L305
L308:
	;
	v1510 = v1498 + int32(9)
	if base.Ui32(v1359) < base.Ui32(v1510) {
		goto L309
	} else {
		goto L310
	}
L309:
	;
	v1512 = v1359
	goto L311
L310:
	;
	v1512 = v1510
	goto L311
L311:
	;
	v1513 = int32(0)
	v1518 = v1513
	v1522 = v1513
	goto L314
L312:
	;
	v1567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1543)), 0, 1))))
	v1569 = v1567 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v1569&int32(255)) {
		goto L284
	} else {
		goto L323
	}
L313:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4))) = v1548
	v1557 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v1548-v1498)<<(uint(int32(2))%32))), 8966064, 4))))
	v1560 = base.I64_extend_i32_u(v1550) + v1557*base.I64_extend_i32_u(v1497)
	if v1352&int32(255) == int32(45) {
		goto L320
	} else {
		goto L321
	}
L314:
	;
	v1530 = v1518 + v1498
	v1531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1530)), 0, 1))))
	v1535 = (v1531 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v1535) {
		v1548 = v1530
		v1550 = v1522
		goto L313
	} else {
		goto L316
	}
L315:
	;
	if v1359 != v1512 {
		goto L312
	} else {
		goto L318
	}
L316:
	;
	v1540 = v1522*int32(10) + v1535
	v1542 = v1518 + int32(1)
	v1543 = v1498 + v1542
	if v1543 != v1512 {
		v1518 = v1542
		v1522 = v1540
		goto L314
	} else {
		goto L317
	}
L317:
	;
	goto L315
L318:
	;
	if v1542 == int32(9) {
		goto L284
	} else {
		goto L319
	}
L319:
	;
	v1548 = v1543
	v1550 = v1540
	goto L313
L320:
	;
	v1566 = int64(0) - v1560
	goto L322
L321:
	;
	v1566 = v1560
	goto L322
L322:
	;
	v1725 = v1566
	goto L253
L323:
	;
	v1574 = v1542 + v1498
	v1576 = v1574 + int32(1)
	if v1576 == v1359 {
		goto L283
	} else {
		goto L324
	}
L324:
	;
	v1578 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1576)), 0, 1))))
	v1580 = v1578 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v1580&int32(255)) {
		goto L283
	} else {
		goto L325
	}
L325:
	;
	v1586 = v1574 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4))) = v1586
	if v1586 != v1359 {
		goto L327
	} else {
		goto L328
	}
L326:
	;
	v1600 = v1580 + v1569*int32(10)
	if v1497 != v1395 {
		goto L333
	} else {
		goto L334
	}
L327:
	;
	v1589 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1586)), 0, 1))))
	if base.Ui32((v1589-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L282
	} else {
		goto L330
	}
L328:
	;
	goto L329
L329:
	;
	if base.Ui32(v1395) < base.Ui32(v1497) {
		goto L282
	} else {
		goto L332
	}
L330:
	;
	if base.Ui32(v1497) <= base.Ui32(v1395) {
		goto L326
	} else {
		goto L331
	}
L331:
	;
	goto L282
L332:
	;
	goto L326
L333:
	;
	v1725 = base.I64_extend_i32_u(v1540)*int64(100) + base.I64_extend_i32_u(v1497)*int64(100000000000) + base.I64_extend_i32_u(v1600)&int64(255)
	goto L253
L334:
	;
	if base.Ui32(v1394) < base.Ui32(v1540) {
		goto L282
	} else {
		goto L335
	}
L335:
	;
	if v1540 != v1394 {
		goto L333
	} else {
		goto L336
	}
L336:
	;
	if base.Ui32(v1396) < base.Ui32(v1600&int32(255)) {
		goto L282
	} else {
		goto L337
	}
L337:
	;
	goto L333
L338:
	;
	v1642 = base.I64_extend_i32_s(int32(0) - v1622)
	goto L340
L339:
	;
	v1642 = base.I64_extend_i32_u(v1622)
	goto L340
L340:
	;
	v1725 = v1642
	goto L253
L341:
	;
	v1656 = int64(0) - v1650
	goto L343
L342:
	;
	v1656 = v1650
	goto L343
L343:
	;
	v1725 = v1656
	goto L253
L344:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v1669) {
		goto L282
	} else {
		goto L347
	}
L345:
	;
	v1678 = v1669
	goto L346
L346:
	;
	v1725 = v1678
	goto L253
L347:
	;
	v1678 = int64(0) - v1669
	goto L346
L348:
	;
	v1690 = int64(-9223372036854775807 - 1)
	goto L350
L349:
	;
	v1690 = int64(-1)
	goto L350
L350:
	;
	v1725 = v1690
	goto L253
L351:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 8, 8))) = v1725
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 4, 4))) = uint32(v1220)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4))) = uint32(v715)
	v1730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = v1730
	v1734 = int32(0)
	goto L146
L352:
	;
	v1743 = F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid(m, int32(27470924), v124+int32(8))
	mBase = m.M
	v1744 = m.ExcPending
	if v1744 != 0 {
		goto L1
	} else {
		goto L353
	}
L353:
	;
	if v1743 == int32(0) {
		goto L41
	} else {
		goto L354
	}
L354:
	;
	v1751 = v205
	goto L43
L355:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v17 + int32(48)
	F__Z15sql_print_errorPKcz(m, int32(8863183), v17+int32(16))
	mBase = m.M
	v1769 = m.ExcPending
	if v1769 != 0 {
		goto L1
	} else {
		goto L358
	}
L356:
	;
	goto L357
L357:
	;
	v1772 = F_end_io_cache(m, v17+int32(560))
	mBase = m.M
	v1773 = m.ExcPending
	if v1773 != 0 {
		goto L1
	} else {
		goto L359
	}
L358:
	;
	goto L357
L359:
	;
	v1775 = v1751
	goto L23
L360:
	;
	v1799 = v1775
	goto L3
L361:
	;
	v1799 = int32(1)
	goto L3
}
func F__ZN13MYSQL_BIN_LOG5closeEj(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int64
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int64
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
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
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
	if v11 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	if l1&int32(1) == int32(0) {
		goto L38
	} else {
		goto L39
	}
L4:
	;
	v86 = int32(8)
	if l1&v86 != 0 {
		goto L31
	} else {
		goto L32
	}
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2832, 4)))
	if v15 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if l1&int32(20) != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2832, 4))) = int32(0)
	goto L4
L8:
	;
	F__ZN17Gtid_index_writer5closeEv(m, v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v30 = F___pthread_mutex_lock(m, int32(27469552))
	mBase = m.M
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27472008, 0, 4)))
	if v32 != 0 {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	return
L12:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2832, 4)))
	if v22 == int32(0) {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	m.T0[v26].(func(*base.Module, int32))(m, v22)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L7
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 8))) = int64(8589934592)
	v46 = int32(18560480)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18560480, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18560480, 0, 4))) = v42 + int32(16)
	v53 = int32(27469580)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469580, 0, 4)))
	if v55 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27472008, 0, 4))) = v34
	v42 = v32
	goto L15
L17:
	;
	goto L18
L18:
	;
	v38 = F_my_malloc(m, int32(24), int32(16))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	if v38 == int32(0) {
		goto L7
	} else {
		goto L20
	}
L20:
	;
	v42 = v38
	goto L15
L21:
	;
	v80 = F___pthread_mutex_unlock(m, int32(27469552))
	mBase = m.M
	goto L7
L22:
	;
	v59 = F___private_cond_signal(m, v53, int32(1))
	mBase = m.M
	goto L21
L23:
	;
	goto L24
L24:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469580, 12, 4)))
	if v60 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v62 = int32(27469588)
	goto L28
L26:
	;
	goto L27
L27:
	;
	goto L21
L28:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469588, 0, 4)))
	v69 = base.AtomicRmwCmpxchg32(m, v62, int32(0), v65, v65+int32(1))
	if v65 != v69 {
		goto L28
	} else {
		goto L30
	}
L29:
	;
	F___wasilibc_futex_wake_wasix(m, v62, int32(1))
	mBase = m.M
	goto L27
L30:
	;
	goto L29
L31:
	;
	F__ZN9MYSQL_LOG5closeEj(m, l0+v86, l1)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L11
	} else {
		goto L37
	}
L32:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4)))
	if v90 != int32(2) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4)))
	v95 = F_my_tell(m, v93, int32(0))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L11
	} else {
		goto L34
	}
L34:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4)))
	v98 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v98)
	v105 = F_my_pwrite(m, v97, v9+int32(15), int32(1), int64(21), v98)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L11
	} else {
		goto L35
	}
L35:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4)))
	v108 = int32(0)
	v110 = F_my_seek(m, v107, v95, v108, v108)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L11
	} else {
		goto L36
	}
L36:
	;
	goto L31
L37:
	;
	goto L3
L38:
	;
	v154 = int32(2)
	if l1&v154 != 0 {
		goto L46
	} else {
		goto L47
	}
L39:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 4)))
	if v123 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v128 = F_end_io_cache(m, l0+int32(1368))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L11
	} else {
		goto L41
	}
L41:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 4)))
	v132 = F_my_close(m, v130, int32(0))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L11
	} else {
		goto L42
	}
L42:
	;
	if int32(0) <= v132 {
		goto L38
	} else {
		goto L43
	}
L43:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 769, 1))))
	if v136 != 0 {
		goto L38
	} else {
		goto L44
	}
L44:
	;
	v137 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 769, 1))) = uint8(v137)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406132, 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 60, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l0 + int32(1528)
	v148 = m.G1
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v149
	F__Z15sql_print_errorPKcz(m, v144, v9)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L11
	} else {
		goto L45
	}
L45:
	;
	goto L38
L46:
	;
	v158 = v154
	goto L48
L47:
	;
	v158 = int32(1)
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v158
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	F_my_free(m, v160)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L11
	} else {
		goto L49
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
	m.G0 = v9 + int32(16)
	return
}
func F__ZN13MYSQL_BIN_LOG7recoverEP11st_log_infoPKcP11st_io_cacheP28Format_description_log_eventb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v107 int32
	_ = v107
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
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int64
	_ = v156
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v392 int32
	_ = v392
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int64
	_ = v410
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v521 int32
	_ = v521
	var v537 int32
	_ = v537
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v555 int32
	_ = v555
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v573 int32
	_ = v573
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v599 int32
	_ = v599
	var v608 int32
	_ = v608
	v15 = m.G0
	v17 = v15 - int32(880)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v17 + int32(880)
	return v608
L2:
	;
	F__Z15sql_print_errorPKcz(m, int32(8406945), int32(0))
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		goto L3
	} else {
		goto L146
	}
L3:
	;
	return int32(0)
L4:
	;
	if v21 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414788, 0, 4)))
	v31 = int32(0)
	v39 = F_my_hash_init2(m, v28, v17+int32(816), v31, int32(18521900), int32(2730), v31, int32(8), v31, v31, v31)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v39 != 0 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414788, 0, 4)))
	v45 = int32(0)
	v53 = F_my_hash_init2(m, v42, v17+int32(752), v45, int32(18521900), int32(64), v45, int32(8), v45, v45, v45)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	if v53 != 0 {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414788, 0, 4)))
	v59 = int32(8192)
	F_init_alloc_root(m, v56, v17+int32(716), v59, v59, int32(0))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 2))))
	v66 = v64 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 2))) = uint16(v66)
	if l5 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v72 = F__Z10ha_recoverP7st_hashP11st_mem_root(m, v17+int32(816), v17+int32(716))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L3
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v75 = l1 + int32(8)
	v81 = l3
	v87 = int32(-1)
	v88 = int32(1)
	v90 = int32(0)
	goto L18
L14:
	;
	if v72 != 0 {
		goto L2
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	if int32(0) <= v555 {
		goto L138
	} else {
		goto L139
	}
L17:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 36, 4)))
	m.T0[v543].(func(*base.Module, int32))(m, v125)
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L3
	} else {
		goto L137
	}
L18:
	;
	v107 = v90
	goto L21
L19:
	;
	if v125 == int32(0) {
		v555 = v521
		goto L16
	} else {
		goto L136
	}
L20:
	;
	goto L19
L21:
	;
	v112 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27397944, 0, 1))))
	v113 = m.G1
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(372))), 0, 4)))
	goto L24
L22:
	;
	if v88 == int32(1) {
		goto L84
	} else {
		goto L85
	}
L23:
	;
	goto L22
L24:
	;
	if v116 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 10446, 1))))
	if v120 != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v124 = int32(-1)
	goto L27
L27:
	;
	v125 = F__ZN9Log_event14read_log_eventEP11st_io_cachePiPK28Format_description_log_eventccm(m, v81, v17+int32(24), l4, v112, v124)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L3
	} else {
		goto L31
	}
L28:
	;
	v121 = int32(27398092)
	goto L30
L29:
	;
	v121 = v116 + int32(2136)
	goto L30
L30:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v124 = v122
	goto L27
L31:
	;
	if v125 == int32(0) {
		goto L23
	} else {
		goto L32
	}
L32:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 24, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32) int32)(m, v125)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L3
	} else {
		goto L33
	}
L33:
	;
	if v131 == int32(0) {
		goto L23
	} else {
		goto L34
	}
L34:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4)))
	v137 = m.T0[v136].(func(*base.Module, int32) int32)(m, v125)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L3
	} else {
		goto L42
	}
L35:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 36, 4)))
	m.T0[v260].(func(*base.Module, int32))(m, v125)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L3
	} else {
		goto L80
	}
L36:
	;
	v188 = v17 + int32(192)
	v195 = l2
	v196 = l2 - int32(1)
	goto L57
L37:
	;
	v183 = F__ZN28Format_description_log_event16start_decryptionEP26Start_encryption_log_event(m, l4, v125)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L3
	} else {
		goto L54
	}
L38:
	;
	if l5&base.B2i32(v88 == int32(1)) == int32(0) {
		v258 = v107
		goto L35
	} else {
		goto L51
	}
L39:
	;
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 192, 8)))
	if v156 == int64(0) {
		v258 = v107
		goto L35
	} else {
		goto L46
	}
L40:
	;
	if l5 == int32(0) {
		v258 = v107
		goto L35
	} else {
		goto L43
	}
L41:
	;
	switch v137 - int32(161) {
	case 0:
		goto L38
	default:
		v258 = v107
		goto L35
	case 3:
		goto L37
	}
L42:
	;
	switch v137 - int32(2) {
	case 0:
		goto L39
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		v258 = v107
		goto L35
	case 14:
		goto L40
	default:
		goto L41
	}
L43:
	;
	v150 = F_my_hash_search(m, v17+int32(816), v125+int32(56), int32(8))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L3
	} else {
		goto L44
	}
L44:
	;
	if v150 == int32(0) {
		v258 = v107
		goto L35
	} else {
		goto L45
	}
L45:
	;
	v154 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 1))) = uint8(v154)
	v258 = v107
	goto L35
L46:
	;
	v164 = F_memdup_root(m, v17+int32(716), v125+int32(192), int32(8))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L3
	} else {
		goto L47
	}
L47:
	;
	if v164 == int32(0) {
		v537 = v87
		goto L17
	} else {
		goto L48
	}
L48:
	;
	v170 = F_my_hash_insert(m, v17+int32(752), v164)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L3
	} else {
		goto L49
	}
L49:
	;
	if v170 == int32(0) {
		v258 = v107
		goto L35
	} else {
		goto L50
	}
L50:
	;
	v537 = v87
	goto L17
L51:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 60, 4)))
	if base.Ui32(v176) < base.Ui32(int32(512)) {
		goto L36
	} else {
		goto L52
	}
L52:
	;
	F__Z17sql_print_warningPKcz(m, int32(8853485), int32(0))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L3
	} else {
		goto L53
	}
L53:
	;
	v258 = v107
	goto L35
L54:
	;
	if v183 == int32(0) {
		v258 = v107
		goto L35
	} else {
		goto L55
	}
L55:
	;
	v521 = v87
	goto L20
L56:
	;
	if v203 == int32(0) {
		v224 = v188
		goto L65
	} else {
		goto L66
	}
L57:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))))
	if v198 != int32(47) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v195 = v195 + int32(1)
	v196 = v204
	goto L57
L60:
	;
	if v198 != 0 {
		v204 = v196
		goto L59
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v204 = v195
	goto L59
L63:
	;
	v203 = v196 - l2 + int32(1)
	goto L56
L64:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 56, 4)))
	v230 = int32(511) - v203
	if v230 != 0 {
		goto L73
	} else {
		goto L74
	}
L65:
	;
	goto L64
L66:
	;
	v210 = v188
	v211 = l2
	v212 = v203
	goto L67
L67:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v214)
	if v214 == int32(0) {
		v224 = v210
		goto L65
	} else {
		goto L69
	}
L68:
	;
	v224 = v219
	goto L65
L69:
	;
	v218 = int32(1)
	v219 = v210 + v218
	v223 = v212 - v218
	if v223 != 0 {
		v210 = v219
		v211 = v211 + v218
		v212 = v223
		goto L67
	} else {
		goto L70
	}
L70:
	;
	goto L68
L71:
	;
	v258 = int32(1)
	goto L35
L72:
	;
	goto L71
L73:
	;
	v232 = v224
	v233 = v228
	v234 = v230
	goto L76
L74:
	;
	v246 = v224
	goto L75
L75:
	;
	v250 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))) = uint8(v250)
	goto L72
L76:
	;
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))) = uint8(v236)
	if v236 == int32(0) {
		goto L72
	} else {
		goto L78
	}
L77:
	;
	v246 = v241
	goto L75
L78:
	;
	v240 = int32(1)
	v241 = v232 + v240
	v245 = v234 - v240
	if v245 != 0 {
		v232 = v241
		v233 = v233 + v240
		v234 = v245
		goto L76
	} else {
		goto L79
	}
L79:
	;
	goto L77
L80:
	;
	v107 = v258
	goto L21
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 136, 4))) = int32(0)
	v81 = v17 + int32(32)
	v87 = v331
	v88 = v88 + int32(1)
	v90 = v107
	goto L18
L82:
	;
	v369 = v17 + int32(752)
	v370 = int32(0)
	v371 = m.G0
	v373 = v371 - int32(128)
	m.G0 = v373
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500964, 0, 4)))
	if v376 == v370 {
		v477 = v370
		goto L113
	} else {
		goto L114
	}
L83:
	;
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	if v301 == int32(0) {
		v324 = v300
		v325 = v301
		goto L97
	} else {
		goto L98
	}
L84:
	;
	if v107 == int32(0) {
		v367 = v87
		goto L82
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v283 = F_end_io_cache(m, v17+int32(32))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L3
	} else {
		goto L91
	}
L87:
	;
	v269 = F__ZN13MYSQL_BIN_LOG12find_log_posEP11st_log_infoPKcb(m, l0, l1, v17+int32(192))
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L3
	} else {
		goto L88
	}
L88:
	;
	if v269 == int32(0) {
		v297 = v87
		goto L83
	} else {
		goto L89
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v17 + int32(192)
	F__Z15sql_print_errorPKcz(m, int32(8845569), v17+int32(16))
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L3
	} else {
		goto L90
	}
L90:
	;
	v521 = v87
	goto L20
L91:
	;
	v286 = F_my_close(m, v87, int32(16))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L3
	} else {
		goto L92
	}
L92:
	;
	v288 = int32(-1)
	v289 = F__ZN13MYSQL_BIN_LOG13find_next_logEP11st_log_infob(m, l0, l1)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L3
	} else {
		goto L93
	}
L93:
	;
	if v289 == int32(0) {
		v297 = v288
		goto L83
	} else {
		goto L94
	}
L94:
	;
	F__Z15sql_print_errorPKcz(m, int32(8845644), int32(0))
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L3
	} else {
		goto L95
	}
L95:
	;
	v521 = v288
	goto L20
L96:
	;
	if v325-v324 != 0 {
		goto L104
	} else {
		goto L105
	}
L97:
	;
	goto L96
L98:
	;
	if v300 != v301 {
		v324 = v300
		v325 = v301
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v309 = l1 + int32(9)
	v310 = l2 + int32(1)
	goto L100
L100:
	;
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 1))))
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))))
	if v314 == int32(0) {
		v324 = v313
		v325 = v314
		goto L97
	} else {
		goto L102
	}
L101:
	;
	v324 = v313
	v325 = v314
	goto L97
L102:
	;
	v317 = int32(1)
	if v313 == v314 {
		v309 = v309 + v317
		v310 = v310 + v317
		goto L100
	} else {
		goto L103
	}
L103:
	;
	goto L101
L104:
	;
	v331 = F__Z11open_binlogP11st_io_cachePKcPS2_(m, v17+int32(32), v75, v17+int32(28))
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L3
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	if l5&v107 == int32(0) {
		v367 = v297
		goto L82
	} else {
		goto L110
	}
L107:
	;
	if int32(0) <= v331 {
		goto L81
	} else {
		goto L108
	}
L108:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v335
	F__Z15sql_print_errorPKcz(m, int32(8519084), v17)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L3
	} else {
		goto L109
	}
L109:
	;
	v521 = int32(-1)
	goto L20
L110:
	;
	v344 = m.G0
	v346 = v344 - int32(16)
	m.G0 = v346
	v348 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 12, 4))) = v348
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 8, 4))) = v348
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4))) = v348
	F_my_hash_iterate(m, v17+int32(816), int32(3300), v346+int32(4))
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L3
	} else {
		goto L111
	}
L111:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 12, 4)))
	m.G0 = v346 + int32(16)
	if v361 != 0 {
		v521 = v297
		goto L20
	} else {
		goto L112
	}
L112:
	;
	v367 = v297
	goto L82
L113:
	;
	m.G0 = v373 + int32(128)
	if v477 != 0 {
		v521 = v367
		goto L20
	} else {
		goto L132
	}
L114:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 12, 4)))
	if v379 == int32(0) {
		v477 = v370
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v383 = F___pthread_mutex_lock(m, int32(27500920))
	mBase = m.M
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500964, 0, 4)))
	if v385 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v474 = F___pthread_mutex_unlock(m, int32(27500920))
	mBase = m.M
	v477 = v461
	goto L113
L117:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v456 = F_my_sync(m, v454, int32(16))
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L3
	} else {
		goto L131
	}
L118:
	;
	v392 = int32(1)
	goto L119
L119:
	;
	v405 = F__ZL18read_ddl_log_entryjP16st_ddl_log_entry(m, v392, v373)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L3
	} else {
		goto L121
	}
L120:
	;
	goto L117
L121:
	;
	if v405 != 0 {
		goto L117
	} else {
		goto L122
	}
L122:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 108, 4)))
	if v407 != int32(1) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v435 = v392 + int32(1)
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500964, 0, 4)))
	if base.Ui32(v435) <= base.Ui32(v437) {
		v392 = v435
		goto L119
	} else {
		goto L130
	}
L124:
	;
	v410 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 80, 8)))
	if v410 == int64(0) {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v414 = F_my_hash_search(m, v369, v373+int32(80), int32(8))
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L3
	} else {
		goto L126
	}
L126:
	;
	if v414 == int32(0) {
		goto L123
	} else {
		goto L127
	}
L127:
	;
	v418 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 127, 1))) = uint8(v418)
	v420 = int32(1)
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v431 = F_my_pwrite(m, v422, v373+int32(127), v420, base.I64_extend_i32_u(v427*v392), int32(20))
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L3
	} else {
		goto L128
	}
L128:
	;
	if v431 != 0 {
		v461 = v420
		goto L116
	} else {
		goto L129
	}
L129:
	;
	goto L123
L130:
	;
	goto L120
L131:
	;
	v461 = int32(0)
	goto L116
L132:
	;
	v492 = int32(0)
	F_free_root(m, v17+int32(716), v492)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L3
	} else {
		goto L133
	}
L133:
	;
	F_my_hash_free(m, v17+int32(816))
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L3
	} else {
		goto L134
	}
L134:
	;
	F_my_hash_free(m, v17+int32(752))
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L3
	} else {
		goto L135
	}
L135:
	;
	v608 = v492
	goto L1
L136:
	;
	v537 = v521
	goto L17
L137:
	;
	v555 = v537
	goto L16
L138:
	;
	v564 = F_end_io_cache(m, v17+int32(32))
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L3
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	F_free_root(m, v17+int32(716), int32(0))
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L3
	} else {
		goto L143
	}
L141:
	;
	v567 = F_my_close(m, v555, int32(16))
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L3
	} else {
		goto L142
	}
L142:
	;
	goto L140
L143:
	;
	F_my_hash_free(m, v17+int32(816))
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L3
	} else {
		goto L144
	}
L144:
	;
	F_my_hash_free(m, v17+int32(752))
	mBase = m.M
	v581 = m.ExcPending
	if v581 != 0 {
		goto L3
	} else {
		goto L145
	}
L145:
	;
	goto L2
L146:
	;
	v608 = int32(1)
	goto L1
}
