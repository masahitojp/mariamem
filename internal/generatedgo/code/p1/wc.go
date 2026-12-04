package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_AesCtrEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v256 int32
	_ = v256
	var v257, v257__h uint64
	_, _ = v257, v257__h
	var v259, v259__h uint64
	_, _ = v259, v259__h
	var v260, v260__h uint64
	_, _ = v260, v260__h
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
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
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v425 int32
	_ = v425
	var v439 int32
	_ = v439
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v461 int32
	_ = v461
	var v462, v462__h uint64
	_, _ = v462, v462__h
	var v464, v464__h uint64
	_, _ = v464, v464__h
	var v465, v465__h uint64
	_, _ = v465, v465__h
	var v468 int32
	_ = v468
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v498 int32
	_ = v498
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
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
	var v530 int32
	_ = v530
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v610 int32
	_ = v610
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v643 int32
	_ = v643
	var v649 int32
	_ = v649
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v668 int32
	_ = v668
	var v669, v669__h uint64
	_, _ = v669, v669__h
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v791 int32
	_ = v791
	var v796 int32
	_ = v796
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v818 int32
	_ = v818
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v849 int32
	_ = v849
	var v856 int32
	_ = v856
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v873 int32
	_ = v873
	var v884 int32
	_ = v884
	var v885, v885__h uint64
	_, _ = v885, v885__h
	var v887, v887__h uint64
	_, _ = v887, v887__h
	var v888, v888__h uint64
	_, _ = v888, v888__h
	var v891 int32
	_ = v891
	var v896 int32
	_ = v896
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v941 int32
	_ = v941
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v953 int32
	_ = v953
	var v958 int32
	_ = v958
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v967 int32
	_ = v967
	var v972 int32
	_ = v972
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v986 int32
	_ = v986
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1016 int32
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1025 int32
	_ = v1025
	var v1031 int32
	_ = v1031
	var v1034 int32
	_ = v1034
	var v1036 int32
	_ = v1036
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1042 int32
	_ = v1042
	var v1048 int32
	_ = v1048
	var v1051 int32
	_ = v1051
	var v1059 int32
	_ = v1059
	var v1060, v1060__h uint64
	_, _ = v1060, v1060__h
	var v1062, v1062__h uint64
	_, _ = v1062, v1062__h
	var v1063, v1063__h uint64
	_, _ = v1063, v1063__h
	var v1066 int32
	_ = v1066
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1087 int32
	_ = v1087
	var v1089 int32
	_ = v1089
	var v1096 int32
	_ = v1096
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1103 int32
	_ = v1103
	var v1116 int32
	_ = v1116
	var v1117, v1117__h uint64
	_, _ = v1117, v1117__h
	var v1119, v1119__h uint64
	_, _ = v1119, v1119__h
	var v1120, v1120__h uint64
	_, _ = v1120, v1120__h
	var v1123 int32
	_ = v1123
	var v1124, v1124__h uint64
	_, _ = v1124, v1124__h
	var v1126, v1126__h uint64
	_, _ = v1126, v1126__h
	var v1127, v1127__h uint64
	_, _ = v1127, v1127__h
	var v1130 int32
	_ = v1130
	var v1131, v1131__h uint64
	_, _ = v1131, v1131__h
	var v1133, v1133__h uint64
	_, _ = v1133, v1133__h
	var v1134, v1134__h uint64
	_, _ = v1134, v1134__h
	var v1138, v1138__h uint64
	_, _ = v1138, v1138__h
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1149 int32
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1156 int32
	_ = v1156
	var v1158 int32
	_ = v1158
	var v1163 int32
	_ = v1163
	var v1165 int32
	_ = v1165
	var v1170 int32
	_ = v1170
	var v1172 int32
	_ = v1172
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1184 int32
	_ = v1184
	var v1186 int32
	_ = v1186
	var v1191 int32
	_ = v1191
	var v1193 int32
	_ = v1193
	var v1198 int32
	_ = v1198
	var v1200 int32
	_ = v1200
	var v1205 int32
	_ = v1205
	var v1207 int32
	_ = v1207
	var v1212 int32
	_ = v1212
	var v1214 int32
	_ = v1214
	var v1219 int32
	_ = v1219
	var v1221 int32
	_ = v1221
	var v1226 int32
	_ = v1226
	var v1228 int32
	_ = v1228
	var v1233 int32
	_ = v1233
	var v1235 int32
	_ = v1235
	var v1240 int32
	_ = v1240
	var v1242 int32
	_ = v1242
	var v1247 int32
	_ = v1247
	var v1249 int32
	_ = v1249
	var v1252 int32
	_ = v1252
	var v1255 int32
	_ = v1255
	var v1258 int32
	_ = v1258
	var v1260 int32
	_ = v1260
	var v1262 int32
	_ = v1262
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1268 int32
	_ = v1268
	var v1269 int32
	_ = v1269
	var v1277 int32
	_ = v1277
	var v1280 int32
	_ = v1280
	var v1281 int32
	_ = v1281
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1294 int32
	_ = v1294
	var v1296 int32
	_ = v1296
	var v1303 int32
	_ = v1303
	var v1305 int32
	_ = v1305
	var v1321 int32
	_ = v1321
	var v1323 int32
	_ = v1323
	var v1335 int32
	_ = v1335
	var v1336 int32
	_ = v1336
	var v1339 int32
	_ = v1339
	var v1340 int32
	_ = v1340
	var v1342 int32
	_ = v1342
	var v1348 int32
	_ = v1348
	var v1350 int32
	_ = v1350
	var v1369 int32
	_ = v1369
	var v1372 int32
	_ = v1372
	var v1374 int32
	_ = v1374
	var v1381 int32
	_ = v1381
	var v1391 int32
	_ = v1391
	var v1394 int32
	_ = v1394
	var v1396 int32
	_ = v1396
	var v1412 int32
	_ = v1412
	var v1416 int32
	_ = v1416
	var v1422 int32
	_ = v1422
	var v1425 int32
	_ = v1425
	var v1433 int32
	_ = v1433
	var v1434, v1434__h uint64
	_, _ = v1434, v1434__h
	var v1436, v1436__h uint64
	_, _ = v1436, v1436__h
	var v1437, v1437__h uint64
	_, _ = v1437, v1437__h
	var v1440 int32
	_ = v1440
	var v1445 int32
	_ = v1445
	var v1449 int32
	_ = v1449
	var v1451 int32
	_ = v1451
	var v1453 int32
	_ = v1453
	var v1468 int32
	_ = v1468
	var v1475 int32
	_ = v1475
	var v1477 int32
	_ = v1477
	var v1478 int32
	_ = v1478
	var v1489 int32
	_ = v1489
	var v1490 int32
	_ = v1490
	var v1491 int32
	_ = v1491
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1496 int32
	_ = v1496
	var v1498 int32
	_ = v1498
	var v1501 int32
	_ = v1501
	var v1503 int32
	_ = v1503
	var v1505 int32
	_ = v1505
	var v1521 int32
	_ = v1521
	var v1523 int32
	_ = v1523
	var v1525 int32
	_ = v1525
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1539 int32
	_ = v1539
	var v1541 int32
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1543 int32
	_ = v1543
	var v1546 int32
	_ = v1546
	var v1547 int32
	_ = v1547
	var v1549 int32
	_ = v1549
	var v1550 int32
	_ = v1550
	var v1551 int32
	_ = v1551
	var v1554 int32
	_ = v1554
	var v1555 int32
	_ = v1555
	var v1557 int32
	_ = v1557
	var v1558 int32
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1562 int32
	_ = v1562
	var v1563 int32
	_ = v1563
	var v1565 int32
	_ = v1565
	var v1570 int32
	_ = v1570
	var v1590 int32
	_ = v1590
	var v1600 int32
	_ = v1600
	var v1604 int32
	_ = v1604
	var v1606 int32
	_ = v1606
	var v1613 int32
	_ = v1613
	var v1614 int32
	_ = v1614
	var v1618 int32
	_ = v1618
	var v1622 int32
	_ = v1622
	var v1624 int32
	_ = v1624
	var v1629 int32
	_ = v1629
	var v1631 int32
	_ = v1631
	var v1636 int32
	_ = v1636
	var v1638 int32
	_ = v1638
	var v1643 int32
	_ = v1643
	var v1645 int32
	_ = v1645
	var v1650 int32
	_ = v1650
	var v1652 int32
	_ = v1652
	var v1657 int32
	_ = v1657
	var v1659 int32
	_ = v1659
	var v1664 int32
	_ = v1664
	var v1666 int32
	_ = v1666
	var v1671 int32
	_ = v1671
	var v1673 int32
	_ = v1673
	var v1678 int32
	_ = v1678
	var v1680 int32
	_ = v1680
	var v1685 int32
	_ = v1685
	var v1687 int32
	_ = v1687
	var v1692 int32
	_ = v1692
	var v1694 int32
	_ = v1694
	var v1699 int32
	_ = v1699
	var v1701 int32
	_ = v1701
	var v1706 int32
	_ = v1706
	var v1708 int32
	_ = v1708
	var v1713 int32
	_ = v1713
	var v1715 int32
	_ = v1715
	var v1720 int32
	_ = v1720
	var v1722 int32
	_ = v1722
	var v1727 int32
	_ = v1727
	var v1729 int32
	_ = v1729
	var v1734 int32
	_ = v1734
	var v1736 int32
	_ = v1736
	var v1754 int32
	_ = v1754
	var v1756 int32
	_ = v1756
	var v1758 int32
	_ = v1758
	var v1759 int32
	_ = v1759
	var v1770 int32
	_ = v1770
	var v1773 int32
	_ = v1773
	var v1775 int32
	_ = v1775
	var v1777 int32
	_ = v1777
	var v1778 int32
	_ = v1778
	var v1779 int32
	_ = v1779
	var v1780 int32
	_ = v1780
	var v1785 int32
	_ = v1785
	var v1786 int32
	_ = v1786
	var v1790 int32
	_ = v1790
	var v1791 int32
	_ = v1791
	var v1799 int32
	_ = v1799
	var v1800, v1800__h uint64
	_, _ = v1800, v1800__h
	var v1802, v1802__h uint64
	_, _ = v1802, v1802__h
	var v1803, v1803__h uint64
	_, _ = v1803, v1803__h
	var v1806 int32
	_ = v1806
	var v1813 int32
	_ = v1813
	var v1824 int32
	_ = v1824
	var v1826 int32
	_ = v1826
	var v1828 int32
	_ = v1828
	var v1829 int32
	_ = v1829
	var v1838 int32
	_ = v1838
	var v1841 int32
	_ = v1841
	var v1843 int32
	_ = v1843
	var v1845 int32
	_ = v1845
	var v1846 int32
	_ = v1846
	var v1847 int32
	_ = v1847
	var v1848 int32
	_ = v1848
	var v1853 int32
	_ = v1853
	var v1854 int32
	_ = v1854
	var v1858 int32
	_ = v1858
	var v1859 int32
	_ = v1859
	var v1867 int32
	_ = v1867
	var v1868, v1868__h uint64
	_, _ = v1868, v1868__h
	var v1870, v1870__h uint64
	_, _ = v1870, v1870__h
	var v1871, v1871__h uint64
	_, _ = v1871, v1871__h
	var v1874 int32
	_ = v1874
	var v1881 int32
	_ = v1881
	var v1891 int32
	_ = v1891
	var v1901 int32
	_ = v1901
	var v1903 int32
	_ = v1903
	var v1910 int32
	_ = v1910
	var v1911 int32
	_ = v1911
	var v1921 int32
	_ = v1921
	var v1928 int32
	_ = v1928
	var v1929 int32
	_ = v1929
	var v1939 int32
	_ = v1939
	var v1940 int32
	_ = v1940
	var v1943 int32
	_ = v1943
	var v1944 int32
	_ = v1944
	var v1946 int32
	_ = v1946
	var v1948 int32
	_ = v1948
	var v1950 int32
	_ = v1950
	var v1957 int32
	_ = v1957
	var v1958 int32
	_ = v1958
	var v1968 int32
	_ = v1968
	var v1975 int32
	_ = v1975
	var v1976 int32
	_ = v1976
	var v1986 int32
	_ = v1986
	var v1987 int32
	_ = v1987
	var v1990 int32
	_ = v1990
	var v1991 int32
	_ = v1991
	var v1993 int32
	_ = v1993
	var v1995 int32
	_ = v1995
	var v1997 int32
	_ = v1997
	var v2004 int32
	_ = v2004
	var v2005 int32
	_ = v2005
	var v2016 int32
	_ = v2016
	var v2018 int32
	_ = v2018
	var v2025 int32
	_ = v2025
	var v2026 int32
	_ = v2026
	var v2029 int32
	_ = v2029
	var v2047 int32
	_ = v2047
	var v2051 int32
	_ = v2051
	var v2058 int32
	_ = v2058
	var v2059 int32
	_ = v2059
	var v2061 int32
	_ = v2061
	var v2069 int32
	_ = v2069
	var v2070, v2070__h uint64
	_, _ = v2070, v2070__h
	var v2072, v2072__h uint64
	_, _ = v2072, v2072__h
	var v2073, v2073__h uint64
	_, _ = v2073, v2073__h
	var v2076 int32
	_ = v2076
	var v2083 int32
	_ = v2083
	var v2090 int32
	_ = v2090
	var v2091 int32
	_ = v2091
	var v2092 int32
	_ = v2092
	var v2095 int32
	_ = v2095
	var v2107 int32
	_ = v2107
	var v2110 int32
	_ = v2110
	var v2114 int32
	_ = v2114
	var v2115 int32
	_ = v2115
	var v2116 int32
	_ = v2116
	var v2128 int32
	_ = v2128
	var v2129 int32
	_ = v2129
	var v2130 int32
	_ = v2130
	var v2132 int32
	_ = v2132
	var v2133 int32
	_ = v2133
	var v2135 int32
	_ = v2135
	var v2137 int32
	_ = v2137
	var v2139 int32
	_ = v2139
	var v2144 int32
	_ = v2144
	var v2145 int32
	_ = v2145
	var v2146 int32
	_ = v2146
	var v2149 int32
	_ = v2149
	var v2158 int32
	_ = v2158
	var v2165 int32
	_ = v2165
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2170 int32
	_ = v2170
	var v2179 int32
	_ = v2179
	var v2180 int32
	_ = v2180
	var v2181 int32
	_ = v2181
	var v2183 int32
	_ = v2183
	var v2187 int32
	_ = v2187
	var v2190 int32
	_ = v2190
	var v2191 int32
	_ = v2191
	var v2193 int32
	_ = v2193
	var v2197 int32
	_ = v2197
	var v2200 int32
	_ = v2200
	var v2201 int32
	_ = v2201
	var v2203 int32
	_ = v2203
	var v2207 int32
	_ = v2207
	var v2210 int32
	_ = v2210
	var v2211 int32
	_ = v2211
	var v2213 int32
	_ = v2213
	var v2220 int32
	_ = v2220
	var v2229 int32
	_ = v2229
	v5 = int32(0)
	v17, v17__h = 0x0, 0x0
	v19 = m.G0
	v21 = v19 - int32(48)
	m.G0 = v21
	base.Simd_p_v128_store(m, v21, int32(16), v17, v17__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v5
	v28 = int32(-173)
	if l0 == v5 {
		v2229 = v28
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v21 + int32(48)
	return v2229
L2:
	;
	if l1 == int32(0) {
		v2229 = v28
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v2229 = v28
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if base.Ui32(l3) <= base.Ui32(v37) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v39 = int32(-1)
	goto L7
L6:
	;
	v39 = int32(0)
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4))) = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
	v47 = v41&l3 | v37&(v43^int32(-1))
	v48 = l0 - v37
	v50 = v48 + int32(280)
	if (v50|(l1|l2))&int32(3) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v629 - v47
	v632 = l2 + v47
	v633 = l1 + v47
	v635 = l3 - v47
	if base.B2i32(l1 != l2)&base.B2i32(base.Ui32(int32(15)) < base.Ui32(v635)) == int32(0) {
		goto L101
	} else {
		goto L102
	}
L9:
	;
	if v425 == int32(0) {
		goto L8
	} else {
		goto L64
	}
L10:
	;
	v415 = v395
	v416 = v396
	v418 = v398
	v425 = v47 & int32(3)
	goto L9
L11:
	;
	v366 = v348
	v367 = v349
	v369 = v351
	goto L61
L12:
	;
	v348 = l1
	v349 = l2
	v351 = v50
	goto L11
L13:
	;
	if base.Ui32(v47) < base.Ui32(int32(4)) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v125 = int32(3)
	v126 = l2 & v125
	if v126 != l1&v125 {
		goto L29
	} else {
		goto L30
	}
L16:
	;
	v395 = l1
	v396 = l2
	v398 = v50
	goto L10
L17:
	;
	goto L18
L18:
	;
	v63 = l2 + v47&int32(-4)
	v65 = l2 + int32(4)
	if base.Ui32(v65) < base.Ui32(v63) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v67 = v63
	goto L21
L20:
	;
	v67 = v65
	goto L21
L21:
	;
	v68 = l2 ^ int32(-1) + v67
	if base.Ui32(v68) < base.Ui32(int32(44)) {
		goto L12
	} else {
		goto L22
	}
L22:
	;
	if base.Ui32(int32(-16)) < base.Ui32(l2-l1) {
		goto L12
	} else {
		goto L23
	}
L23:
	;
	if base.Ui32(l1+v37-l0-int32(281)) < base.Ui32(int32(15)) {
		goto L12
	} else {
		goto L24
	}
L24:
	;
	v80 = int32(2)
	v83 = int32(base.Ui32(v68)>>(uint(v80)%32)) + int32(1)
	v85 = v83 & int32(2147483644)
	v87 = v85 << (uint(v80) % 32)
	v88 = l2 + v87
	v89 = v50 + v87
	v90 = l1 + v87
	v95 = v50
	v96 = l1
	v98 = l2
	v101 = v85
	goto L25
L25:
	;
	v109 = int32(0)
	base.Simd_p_fx230(m, v95, v98, v96)
	v116 = int32(16)
	v123 = v101 - int32(4)
	if v123 != 0 {
		v95 = v95 + v116
		v96 = v96 + v116
		v98 = v98 + v116
		v101 = v123
		goto L25
	} else {
		goto L27
	}
L26:
	;
	if v85 == v83 {
		v395 = v90
		v396 = v88
		v398 = v89
		goto L10
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	v348 = v90
	v349 = v88
	v351 = v89
	goto L11
L29:
	;
	v415 = l1
	v416 = l2
	v418 = v50
	v425 = v47
	goto L9
L30:
	;
	v131 = v50 & int32(3)
	if v126 != v131 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	if v131 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if base.Ui32(v206) < base.Ui32(int32(4)) {
		goto L43
	} else {
		goto L44
	}
L33:
	;
	v203 = l1
	v204 = l2
	v205 = v50
	v206 = v47
	goto L32
L34:
	;
	if v47 == int32(0) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v139 = v137 ^ v138
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v139)
	v141 = int32(1)
	v142 = v47 - v141
	v144 = l1 + v141
	v146 = v48 + int32(281)
	v148 = l2 + v141
	if v148&int32(3) == int32(0) {
		v203 = v144
		v204 = v148
		v205 = v146
		v206 = v142
		goto L32
	} else {
		goto L36
	}
L36:
	;
	if v142 == int32(0) {
		v203 = v144
		v204 = v148
		v205 = v146
		v206 = v142
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v157 = v155 ^ v156
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v157)
	v159 = int32(2)
	v160 = v47 - v159
	v162 = l1 + v159
	v164 = v48 + int32(282)
	v166 = l2 + v159
	if v166&int32(3) == int32(0) {
		v203 = v162
		v204 = v166
		v205 = v164
		v206 = v160
		goto L32
	} else {
		goto L38
	}
L38:
	;
	if v160 == int32(0) {
		v203 = v162
		v204 = v166
		v205 = v164
		v206 = v160
		goto L32
	} else {
		goto L39
	}
L39:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 1))))
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	v175 = v173 ^ v174
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v175)
	v177 = int32(3)
	v178 = v47 - v177
	v180 = l1 + v177
	v182 = v48 + int32(283)
	v184 = l2 + v177
	if v184&v177 == int32(0) {
		v203 = v180
		v204 = v184
		v205 = v182
		v206 = v178
		goto L32
	} else {
		goto L40
	}
L40:
	;
	if v178 == int32(0) {
		v203 = v180
		v204 = v184
		v205 = v182
		v206 = v178
		goto L32
	} else {
		goto L41
	}
L41:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3, 1))))
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	v193 = v191 ^ v192
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v193)
	v195 = int32(4)
	v203 = l1 + v195
	v204 = l2 + v195
	v205 = v48 + int32(284)
	v206 = v47 - v195
	goto L32
L42:
	;
	v415 = v327
	v416 = v328
	v418 = v330
	v425 = v206 & int32(3)
	goto L9
L43:
	;
	v327 = v203
	v328 = v204
	v330 = v205
	goto L42
L44:
	;
	goto L45
L45:
	;
	v213 = v204 + v206&int32(-4)
	v215 = v204 + int32(4)
	if base.Ui32(v215) < base.Ui32(v213) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v298 = v280
	v299 = v281
	v301 = v283
	goto L58
L47:
	;
	v280 = v203
	v281 = v204
	v283 = v205
	goto L46
L48:
	;
	v217 = v213
	goto L50
L49:
	;
	v217 = v215
	goto L50
L50:
	;
	v218 = v204 ^ int32(-1) + v217
	if base.Ui32(v218) < base.Ui32(int32(28)) {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v204-v203) {
		goto L47
	} else {
		goto L52
	}
L52:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v205-v203) {
		goto L47
	} else {
		goto L53
	}
L53:
	;
	v227 = int32(2)
	v230 = int32(base.Ui32(v218)>>(uint(v227)%32)) + int32(1)
	v232 = v230 & int32(2147483644)
	v234 = v232 << (uint(v227) % 32)
	v235 = v204 + v234
	v236 = v205 + v234
	v237 = v203 + v234
	v243 = v203
	v244 = v204
	v245 = v205
	v248 = v232
	goto L54
L54:
	;
	v256 = int32(0)
	base.Simd_p_fx230(m, v245, v244, v243)
	v263 = int32(16)
	v270 = v248 - int32(4)
	if v270 != 0 {
		v243 = v243 + v263
		v244 = v244 + v263
		v245 = v245 + v263
		v248 = v270
		goto L54
	} else {
		goto L56
	}
L55:
	;
	if v232 == v230 {
		v327 = v237
		v328 = v235
		v330 = v236
		goto L42
	} else {
		goto L57
	}
L56:
	;
	goto L55
L57:
	;
	v280 = v237
	v281 = v235
	v283 = v236
	goto L46
L58:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4))) = v308 ^ v309
	v312 = int32(4)
	v313 = v298 + v312
	v315 = v301 + v312
	v317 = v299 + v312
	if base.Ui32(v317) < base.Ui32(v213) {
		v298 = v313
		v299 = v317
		v301 = v315
		goto L58
	} else {
		goto L60
	}
L59:
	;
	v327 = v313
	v328 = v317
	v330 = v315
	goto L42
L60:
	;
	goto L59
L61:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v376 ^ v377
	v380 = int32(4)
	v381 = v366 + v380
	v383 = v369 + v380
	v385 = v367 + v380
	if base.Ui32(v385) < base.Ui32(v63) {
		v366 = v381
		v367 = v385
		v369 = v383
		goto L61
	} else {
		goto L63
	}
L62:
	;
	v395 = v381
	v396 = v385
	v398 = v383
	goto L10
L63:
	;
	goto L62
L64:
	;
	if base.Ui32(v425) < base.Ui32(int32(16)) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v498 = v484 & int32(3)
	if v498 != 0 {
		goto L74
	} else {
		goto L75
	}
L66:
	;
	v481 = v418
	v482 = v415
	v483 = v416
	v484 = v425
	goto L65
L67:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v416-v415) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v418-v415) {
		goto L66
	} else {
		goto L69
	}
L69:
	;
	v439 = v425 & int32(-16)
	v451 = v415
	v452 = v416
	v453 = v439
	v454 = v418
	goto L70
L70:
	;
	v461 = int32(0)
	base.Simd_p_fx230(m, v454, v452, v451)
	v468 = int32(16)
	v475 = v453 - v468
	if v475 != 0 {
		v451 = v451 + v468
		v452 = v452 + v468
		v453 = v475
		v454 = v454 + v468
		goto L70
	} else {
		goto L72
	}
L71:
	;
	if v425 == v439 {
		goto L8
	} else {
		goto L73
	}
L72:
	;
	goto L71
L73:
	;
	v481 = v418 + v439
	v482 = v415 + v439
	v483 = v416 + v439
	v484 = v425 & int32(15)
	goto L65
L74:
	;
	v505 = v481
	v506 = v482
	v507 = v483
	v509 = v498
	goto L77
L75:
	;
	v535 = v481
	v536 = v482
	v537 = v483
	v538 = v484
	goto L76
L76:
	;
	if base.Ui32(v484-int32(1)) < base.Ui32(int32(3)) {
		goto L8
	} else {
		goto L80
	}
L77:
	;
	v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 1))))
	v520 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 1))))
	v521 = v519 ^ v520
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 1))) = uint8(v521)
	v523 = int32(1)
	v524 = v506 + v523
	v526 = v505 + v523
	v528 = v507 + v523
	v530 = v509 - v523
	if v530 != 0 {
		v505 = v526
		v506 = v524
		v507 = v528
		v509 = v530
		goto L77
	} else {
		goto L79
	}
L78:
	;
	v535 = v526
	v536 = v524
	v537 = v528
	v538 = v484 & int32(-4)
	goto L76
L79:
	;
	goto L78
L80:
	;
	v555 = v535
	v556 = v536
	v557 = v537
	v558 = v538
	goto L81
L81:
	;
	v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 1))))
	v570 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 1))))
	v571 = v569 ^ v570
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 1))) = uint8(v571)
	v573 = int32(1)
	v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555+v573)), 0, 1))))
	v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557+v573)), 0, 1))))
	v581 = v577 ^ v580
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556+v573)), 0, 1))) = uint8(v581)
	v583 = int32(2)
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555+v583)), 0, 1))))
	v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557+v583)), 0, 1))))
	v591 = v587 ^ v590
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556+v583)), 0, 1))) = uint8(v591)
	v593 = int32(3)
	v597 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555+v593)), 0, 1))))
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557+v593)), 0, 1))))
	v601 = v597 ^ v600
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556+v593)), 0, 1))) = uint8(v601)
	v603 = int32(4)
	v610 = v558 - v603
	if v610 != 0 {
		v555 = v555 + v603
		v556 = v556 + v603
		v557 = v557 + v603
		v558 = v610
		goto L81
	} else {
		goto L83
	}
L82:
	;
	goto L8
L83:
	;
	goto L82
L84:
	;
	if base.Ui32(v2029) < base.Ui32(int32(16)) {
		goto L290
	} else {
		goto L291
	}
L85:
	;
	v2016 = v1606 & int32(3)
	if v2016 != 0 {
		v2018 = v1997
		v2025 = v2004
		v2026 = v2005
		v2029 = v2016
		goto L84
	} else {
		goto L288
	}
L86:
	;
	v1968 = v1950
	v1975 = v1957
	v1976 = v1958
	goto L285
L87:
	;
	v1950 = v1600
	v1957 = v1624
	v1958 = v1604
	goto L86
L88:
	;
	v1921 = v1903
	v1928 = v1910
	v1929 = v1911
	goto L282
L89:
	;
	v1903 = v1600
	v1910 = v1624
	v1911 = v1604
	goto L88
L90:
	;
	v2229 = int32(0)
	goto L1
L91:
	;
	v1901 = base.AtomicFence(m)
	v2229 = v1891
	goto L1
L92:
	;
	v1613 = int32(-226)
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v1614) {
		v1891 = v1613
		goto L91
	} else {
		goto L233
	}
L93:
	;
	v1590 = v635 & int32(15)
	if v1590 == int32(0) {
		goto L90
	} else {
		goto L232
	}
L94:
	;
	if base.Ui32(v1396) < base.Ui32(int32(16)) {
		goto L215
	} else {
		goto L216
	}
L95:
	;
	v1381 = v1374 & int32(3)
	if v1381 == int32(0) {
		goto L93
	} else {
		goto L213
	}
L96:
	;
	v1369 = v1348
	v1372 = v1350
	v1374 = v1011
	goto L95
L97:
	;
	v1321 = v1303
	v1323 = v1305
	goto L210
L98:
	;
	v1303 = v1009
	v1305 = v1010
	goto L97
L99:
	;
	v1291 = base.AtomicFence(m)
	base.Simd_p_v128_store(m, v21, int32(16), v17, v17__h)
	v1294 = base.AtomicFence(m)
	if v1282 != 0 {
		goto L205
	} else {
		goto L206
	}
L100:
	;
	v1074 = l0 + int32(248)
	v1075 = l2 + v47
	v1082 = v1075
	v1083 = v633
	v1087 = v632
	v1089 = v635
	goto L174
L101:
	;
	if base.Ui32(int32(16)) <= base.Ui32(v635) {
		goto L100
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v649 = l0 + int32(248)
	v654 = v633
	v656 = int32(base.Ui32(v635) >> (uint(int32(4)) % 32))
	goto L105
L104:
	;
	v643 = int32(0)
	v1277 = v633
	v1280 = v643
	v1281 = v632
	v1282 = int32(1)
	v1283 = v635
	v1290 = v643
	goto L99
L105:
	;
	v668 = int32(0)
	base.Simd_p_fx0(m, v649, v654)
	v673 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 15, 1))))
	v675 = v673 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 15, 1))) = uint8(v675)
	if v675&int32(255) == v675 {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	v787 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4))) = v787
	v791 = v635 & int32(-16)
	v796 = v787
	goto L125
L107:
	;
	v786 = v656 - int32(1)
	if v786 != 0 {
		v654 = v654 + int32(16)
		v656 = v786
		goto L105
	} else {
		goto L124
	}
L108:
	;
	goto L107
L109:
	;
	v680 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 14, 1))))
	v682 = v680 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 14, 1))) = uint8(v682)
	if v682&int32(255) == v682 {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v687 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 13, 1))))
	v689 = v687 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 13, 1))) = uint8(v689)
	if v689&int32(255) == v689 {
		goto L108
	} else {
		goto L111
	}
L111:
	;
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 12, 1))))
	v696 = v694 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 12, 1))) = uint8(v696)
	if v696&int32(255) == v696 {
		goto L108
	} else {
		goto L112
	}
L112:
	;
	v701 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 11, 1))))
	v703 = v701 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 11, 1))) = uint8(v703)
	if v703&int32(255) == v703 {
		goto L108
	} else {
		goto L113
	}
L113:
	;
	v708 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 10, 1))))
	v710 = v708 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 10, 1))) = uint8(v710)
	if v710&int32(255) == v710 {
		goto L108
	} else {
		goto L114
	}
L114:
	;
	v715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 9, 1))))
	v717 = v715 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 9, 1))) = uint8(v717)
	if v717&int32(255) == v717 {
		goto L108
	} else {
		goto L115
	}
L115:
	;
	v722 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 8, 1))))
	v724 = v722 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 8, 1))) = uint8(v724)
	if v724&int32(255) == v724 {
		goto L108
	} else {
		goto L116
	}
L116:
	;
	v729 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 7, 1))))
	v731 = v729 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 7, 1))) = uint8(v731)
	if v731&int32(255) == v731 {
		goto L108
	} else {
		goto L117
	}
L117:
	;
	v736 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 6, 1))))
	v738 = v736 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 6, 1))) = uint8(v738)
	if v738&int32(255) == v738 {
		goto L108
	} else {
		goto L118
	}
L118:
	;
	v743 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 5, 1))))
	v745 = v743 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 5, 1))) = uint8(v745)
	if v745&int32(255) == v745 {
		goto L108
	} else {
		goto L119
	}
L119:
	;
	v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 4, 1))))
	v752 = v750 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 4, 1))) = uint8(v752)
	if v752&int32(255) == v752 {
		goto L108
	} else {
		goto L120
	}
L120:
	;
	v757 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 3, 1))))
	v759 = v757 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 3, 1))) = uint8(v759)
	if v759&int32(255) == v759 {
		goto L108
	} else {
		goto L121
	}
L121:
	;
	v764 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 2, 1))))
	v766 = v764 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 2, 1))) = uint8(v766)
	if v766&int32(255) == v766 {
		goto L108
	} else {
		goto L122
	}
L122:
	;
	v771 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 1, 1))))
	v773 = v771 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 1, 1))) = uint8(v773)
	if v773&int32(255) == v773 {
		goto L108
	} else {
		goto L123
	}
L123:
	;
	v778 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 0, 1))))
	v780 = v778 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 0, 1))) = uint8(v780)
	goto L108
L124:
	;
	goto L106
L125:
	;
	v810 = v796 + v633
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	F_AesEncrypt_C(m, l0, v810, v810, int32(base.Ui32(v811)>>(uint(int32(1))%32)), v21+int32(44))
	mBase = m.M
	v818 = v796 + int32(16)
	if base.Ui32(v818) < base.Ui32(v791) {
		v796 = v818
		goto L125
	} else {
		goto L127
	}
L126:
	;
	if (v633|v632)&int32(3) == int32(0) {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	goto L126
L128:
	;
	v827 = v791 + v632
	v829 = v632 + int32(4)
	if base.Ui32(v829) < base.Ui32(v827) {
		goto L132
	} else {
		goto L133
	}
L129:
	;
	goto L130
L130:
	;
	if (v633^v632)&int32(3) != 0 {
		v1391 = v633
		v1394 = v632
		v1396 = v791
		goto L94
	} else {
		goto L150
	}
L131:
	;
	v920 = v902
	v922 = v904
	goto L147
L132:
	;
	v831 = v827
	goto L134
L133:
	;
	v831 = v829
	goto L134
L134:
	;
	v832 = v632 ^ int32(-1) + v831
	if base.Ui32(v832) < base.Ui32(int32(92)) {
		v902 = v633
		v904 = v632
		goto L131
	} else {
		goto L135
	}
L135:
	;
	v837 = l2 + v47
	v838 = v837 + v791
	v840 = v837 + int32(4)
	if base.Ui32(v840) < base.Ui32(v838) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v842 = v838
	goto L138
L137:
	;
	v842 = v840
	goto L138
L138:
	;
	v849 = v47 + (v47^int32(-1)+v842-l2)&int32(-4) + int32(4)
	if base.Ui32(v633) < base.Ui32(l2+v849) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	if base.Ui32(v632) < base.Ui32(l1+v849) {
		v902 = v633
		v904 = v632
		goto L131
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	v856 = int32(2)
	v859 = int32(base.Ui32(v832)>>(uint(v856)%32)) + int32(1)
	v861 = v859 & int32(2147483644)
	v863 = v861 << (uint(v856) % 32)
	v867 = v861
	v868 = v632
	v873 = v633
	goto L143
L142:
	;
	goto L141
L143:
	;
	v884 = int32(0)
	base.Simd_p_fx40(m, v873, v868)
	v891 = int32(16)
	v896 = v867 - int32(4)
	if v896 != 0 {
		v867 = v896
		v868 = v868 + v891
		v873 = v873 + v891
		goto L143
	} else {
		goto L145
	}
L144:
	;
	if v859 == v861 {
		goto L93
	} else {
		goto L146
	}
L145:
	;
	goto L144
L146:
	;
	v902 = v863 + v633
	v904 = v632 + v863
	goto L131
L147:
	;
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920)), 0, 4)))
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v922)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920)), 0, 4))) = v934 ^ v935
	v938 = int32(4)
	v941 = v922 + v938
	if base.Ui32(v941) < base.Ui32(v827) {
		v920 = v920 + v938
		v922 = v941
		goto L147
	} else {
		goto L149
	}
L148:
	;
	goto L93
L149:
	;
	goto L148
L150:
	;
	if v633&int32(3) != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v948 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 1))))
	v949 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 1))))
	v950 = v948 ^ v949
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 1))) = uint8(v950)
	v953 = v633 + int32(1)
	if v953&int32(3) == int32(0) {
		goto L155
	} else {
		goto L156
	}
L152:
	;
	v1009 = v633
	v1010 = v632
	v1011 = v791
	v1012 = v791 + v632
	goto L153
L153:
	;
	v1016 = v1010 + int32(4)
	if base.Ui32(v1016) < base.Ui32(v1012) {
		goto L165
	} else {
		goto L166
	}
L154:
	;
	if base.Ui32(v1001) < base.Ui32(int32(4)) {
		v1369 = v1000
		v1372 = v1002
		v1374 = v1001
		goto L95
	} else {
		goto L164
	}
L155:
	;
	v958 = int32(1)
	v1000 = v953
	v1001 = v791 - v958
	v1002 = v632 + v958
	goto L154
L156:
	;
	goto L157
L157:
	;
	v962 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 1, 1))))
	v963 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 1, 1))))
	v964 = v962 ^ v963
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 1, 1))) = uint8(v964)
	v967 = v633 + int32(2)
	if v967&int32(3) == int32(0) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v972 = int32(2)
	v1000 = v967
	v1001 = v791 - v972
	v1002 = v632 + v972
	goto L154
L159:
	;
	goto L160
L160:
	;
	v976 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 2, 1))))
	v977 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 2, 1))))
	v978 = v976 ^ v977
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 2, 1))) = uint8(v978)
	v980 = int32(3)
	v981 = v633 + v980
	if v981&v980 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v986 = int32(3)
	v1000 = v981
	v1001 = v791 - v986
	v1002 = v632 + v986
	goto L154
L162:
	;
	goto L163
L163:
	;
	v990 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 3, 1))))
	v991 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 3, 1))))
	v992 = v990 ^ v991
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 3, 1))) = uint8(v992)
	v994 = int32(4)
	v1000 = v633 + v994
	v1001 = v791 - v994
	v1002 = v632 + v994
	goto L154
L164:
	;
	v1009 = v1000
	v1010 = v1002
	v1011 = v1001
	v1012 = v1002 + v1001&int32(-4)
	goto L153
L165:
	;
	v1018 = v1012
	goto L167
L166:
	;
	v1018 = v1016
	goto L167
L167:
	;
	v1019 = v1010 ^ int32(-1) + v1018
	if base.Ui32(v1019) < base.Ui32(int32(76)) {
		goto L98
	} else {
		goto L168
	}
L168:
	;
	v1025 = v1019&int32(-4) + int32(4)
	if base.B2i32(base.Ui32(v1009) < base.Ui32(v1010+v1025))&base.B2i32(base.Ui32(v1010) < base.Ui32(v1025+v1009)) != 0 {
		goto L98
	} else {
		goto L169
	}
L169:
	;
	v1031 = int32(2)
	v1034 = int32(base.Ui32(v1019)>>(uint(v1031)%32)) + int32(1)
	v1036 = v1034 & int32(2147483644)
	v1038 = v1036 << (uint(v1031) % 32)
	v1039 = v1010 + v1038
	v1040 = v1038 + v1009
	v1042 = v1036
	v1048 = v1009
	v1051 = v1010
	goto L170
L170:
	;
	v1059 = int32(0)
	base.Simd_p_fx40(m, v1048, v1051)
	v1066 = int32(16)
	v1071 = v1042 - int32(4)
	if v1071 != 0 {
		v1042 = v1071
		v1048 = v1048 + v1066
		v1051 = v1051 + v1066
		goto L170
	} else {
		goto L172
	}
L171:
	;
	if v1036 == v1034 {
		v1348 = v1040
		v1350 = v1039
		goto L96
	} else {
		goto L173
	}
L172:
	;
	goto L171
L173:
	;
	v1303 = v1040
	v1305 = v1039
	goto L97
L174:
	;
	v1096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	v1100 = int32(base.Ui32(v1096) >> (uint(int32(1)) % 32))
	v1101 = int32(0)
	v1103 = base.B2i32(base.Ui32(v1096) < base.Ui32(int32(16))) & base.B2i32(v1100 != v1101)
	if v1103 == v1101 {
		goto L177
	} else {
		goto L178
	}
L175:
	;
	v1277 = v1266
	v1280 = v1267
	v1281 = v1268
	v1282 = v1103
	v1283 = v1269
	v1290 = v1103 ^ int32(1)
	goto L99
L176:
	;
	goto L175
L177:
	;
	v1266 = v1083
	v1267 = int32(-226)
	v1268 = v1087
	v1269 = v1089
	goto L176
L178:
	;
	goto L179
L179:
	;
	F_AesEncrypt_C(m, l0, v1074, v21+int32(16), v1100, v21+int32(12))
	mBase = m.M
	if v1082&int32(3) == int32(0) {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	base.Simd_p_fx231(m, v21, v1083)
	v1142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 15, 1))))
	v1144 = v1142 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 15, 1))) = uint8(v1144)
	if v1144&int32(255) == v1144 {
		goto L188
	} else {
		goto L189
	}
L181:
	;
	v1116 = int32(16)
	base.Simd_p_fx232(m, v21, v1087)
	goto L180
L182:
	;
	goto L183
L183:
	;
	if v1075&int32(3) != 0 {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v1123 = int32(16)
	base.Simd_p_fx232(m, v21, v1087)
	goto L180
L185:
	;
	goto L186
L186:
	;
	v1130 = int32(16)
	base.Simd_p_fx232(m, v21, v1087)
	goto L180
L187:
	;
	v1252 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v1252
	v1255 = int32(16)
	v1258 = v1087 + v1255
	v1260 = v1083 + v1255
	v1262 = v1089 - v1255
	if base.Ui32(int32(15)) < base.Ui32(v1262) {
		v1082 = v1082 + v1255
		v1083 = v1260
		v1087 = v1258
		v1089 = v1262
		goto L174
	} else {
		goto L204
	}
L188:
	;
	goto L187
L189:
	;
	v1149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 14, 1))))
	v1151 = v1149 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 14, 1))) = uint8(v1151)
	if v1151&int32(255) == v1151 {
		goto L188
	} else {
		goto L190
	}
L190:
	;
	v1156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 13, 1))))
	v1158 = v1156 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 13, 1))) = uint8(v1158)
	if v1158&int32(255) == v1158 {
		goto L188
	} else {
		goto L191
	}
L191:
	;
	v1163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 12, 1))))
	v1165 = v1163 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 12, 1))) = uint8(v1165)
	if v1165&int32(255) == v1165 {
		goto L188
	} else {
		goto L192
	}
L192:
	;
	v1170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 11, 1))))
	v1172 = v1170 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 11, 1))) = uint8(v1172)
	if v1172&int32(255) == v1172 {
		goto L188
	} else {
		goto L193
	}
L193:
	;
	v1177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 10, 1))))
	v1179 = v1177 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 10, 1))) = uint8(v1179)
	if v1179&int32(255) == v1179 {
		goto L188
	} else {
		goto L194
	}
L194:
	;
	v1184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 9, 1))))
	v1186 = v1184 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 9, 1))) = uint8(v1186)
	if v1186&int32(255) == v1186 {
		goto L188
	} else {
		goto L195
	}
L195:
	;
	v1191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 8, 1))))
	v1193 = v1191 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 8, 1))) = uint8(v1193)
	if v1193&int32(255) == v1193 {
		goto L188
	} else {
		goto L196
	}
L196:
	;
	v1198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 7, 1))))
	v1200 = v1198 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 7, 1))) = uint8(v1200)
	if v1200&int32(255) == v1200 {
		goto L188
	} else {
		goto L197
	}
L197:
	;
	v1205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 6, 1))))
	v1207 = v1205 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 6, 1))) = uint8(v1207)
	if v1207&int32(255) == v1207 {
		goto L188
	} else {
		goto L198
	}
L198:
	;
	v1212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 5, 1))))
	v1214 = v1212 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 5, 1))) = uint8(v1214)
	if v1214&int32(255) == v1214 {
		goto L188
	} else {
		goto L199
	}
L199:
	;
	v1219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 4, 1))))
	v1221 = v1219 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 4, 1))) = uint8(v1221)
	if v1221&int32(255) == v1221 {
		goto L188
	} else {
		goto L200
	}
L200:
	;
	v1226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 3, 1))))
	v1228 = v1226 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 3, 1))) = uint8(v1228)
	if v1228&int32(255) == v1228 {
		goto L188
	} else {
		goto L201
	}
L201:
	;
	v1233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 2, 1))))
	v1235 = v1233 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 2, 1))) = uint8(v1235)
	if v1235&int32(255) == v1235 {
		goto L188
	} else {
		goto L202
	}
L202:
	;
	v1240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 1, 1))))
	v1242 = v1240 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 1, 1))) = uint8(v1242)
	if v1242&int32(255) == v1242 {
		goto L188
	} else {
		goto L203
	}
L203:
	;
	v1247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 0, 1))))
	v1249 = v1247 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 0, 1))) = uint8(v1249)
	goto L188
L204:
	;
	v1266 = v1260
	v1267 = v1252
	v1268 = v1258
	v1269 = v1262
	goto L176
L205:
	;
	v1296 = v1283
	goto L207
L206:
	;
	v1296 = int32(0)
	goto L207
L207:
	;
	if v1296 != 0 {
		v1600 = v1277
		v1604 = v1281
		v1606 = v1283
		goto L92
	} else {
		goto L208
	}
L208:
	;
	if v1290 != 0 {
		v1891 = v1280
		goto L91
	} else {
		goto L209
	}
L209:
	;
	v2229 = int32(0)
	goto L1
L210:
	;
	v1335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321)), 0, 4)))
	v1336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321)), 0, 4))) = v1335 ^ v1336
	v1339 = int32(4)
	v1340 = v1321 + v1339
	v1342 = v1323 + v1339
	if base.Ui32(v1342) < base.Ui32(v1012) {
		v1321 = v1340
		v1323 = v1342
		goto L210
	} else {
		goto L212
	}
L211:
	;
	v1348 = v1340
	v1350 = v1342
	goto L96
L212:
	;
	goto L211
L213:
	;
	v1391 = v1369
	v1394 = v1372
	v1396 = v1381
	goto L94
L214:
	;
	v1468 = v1449 & int32(3)
	if v1468 != 0 {
		goto L222
	} else {
		goto L223
	}
L215:
	;
	v1449 = v1396
	v1451 = v1391
	v1453 = v1394
	goto L214
L216:
	;
	if base.B2i32(base.Ui32(v1394) < base.Ui32(v1391+v1396))&base.B2i32(base.Ui32(v1391) < base.Ui32(v1394+v1396)) != 0 {
		goto L215
	} else {
		goto L217
	}
L217:
	;
	v1412 = v1396 & int32(-16)
	v1416 = v1412
	v1422 = v1391
	v1425 = v1394
	goto L218
L218:
	;
	v1433 = int32(0)
	base.Simd_p_fx40(m, v1422, v1425)
	v1440 = int32(16)
	v1445 = v1416 - v1440
	if v1445 != 0 {
		v1416 = v1445
		v1422 = v1422 + v1440
		v1425 = v1425 + v1440
		goto L218
	} else {
		goto L220
	}
L219:
	;
	if v1412 == v1396 {
		goto L93
	} else {
		goto L221
	}
L220:
	;
	goto L219
L221:
	;
	v1449 = v1396 & int32(3)
	v1451 = v1391 + v1412
	v1453 = v1412 + v1394
	goto L214
L222:
	;
	v1475 = v1451
	v1477 = v1453
	v1478 = v1468
	goto L225
L223:
	;
	v1501 = v1449
	v1503 = v1451
	v1505 = v1453
	goto L224
L224:
	;
	if base.Ui32(v1449-int32(1)) < base.Ui32(int32(3)) {
		goto L93
	} else {
		goto L228
	}
L225:
	;
	v1489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1475)), 0, 1))))
	v1490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1477)), 0, 1))))
	v1491 = v1489 ^ v1490
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1475)), 0, 1))) = uint8(v1491)
	v1493 = int32(1)
	v1494 = v1475 + v1493
	v1496 = v1477 + v1493
	v1498 = v1478 - v1493
	if v1498 != 0 {
		v1475 = v1494
		v1477 = v1496
		v1478 = v1498
		goto L225
	} else {
		goto L227
	}
L226:
	;
	v1501 = v1449 & int32(-4)
	v1503 = v1494
	v1505 = v1496
	goto L224
L227:
	;
	goto L226
L228:
	;
	v1521 = v1501
	v1523 = v1503
	v1525 = v1505
	goto L229
L229:
	;
	v1537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 0, 1))))
	v1538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1525)), 0, 1))))
	v1539 = v1537 ^ v1538
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 0, 1))) = uint8(v1539)
	v1541 = int32(1)
	v1542 = v1523 + v1541
	v1543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 0, 1))))
	v1546 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1525+v1541)), 0, 1))))
	v1547 = v1543 ^ v1546
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 0, 1))) = uint8(v1547)
	v1549 = int32(2)
	v1550 = v1523 + v1549
	v1551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1550)), 0, 1))))
	v1554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1525+v1549)), 0, 1))))
	v1555 = v1551 ^ v1554
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1550)), 0, 1))) = uint8(v1555)
	v1557 = int32(3)
	v1558 = v1523 + v1557
	v1559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558)), 0, 1))))
	v1562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1525+v1557)), 0, 1))))
	v1563 = v1559 ^ v1562
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558)), 0, 1))) = uint8(v1563)
	v1565 = int32(4)
	v1570 = v1521 - v1565
	if v1570 != 0 {
		v1521 = v1570
		v1523 = v1523 + v1565
		v1525 = v1525 + v1565
		goto L229
	} else {
		goto L231
	}
L230:
	;
	goto L93
L231:
	;
	goto L230
L232:
	;
	v1600 = v633 + v791
	v1604 = v791 + v632
	v1606 = v1590
	goto L92
L233:
	;
	v1618 = int32(base.Ui32(v1614) >> (uint(int32(1)) % 32))
	if v1618 == int32(0) {
		v1891 = v1613
		goto L91
	} else {
		goto L234
	}
L234:
	;
	v1622 = l0 + int32(248)
	v1624 = l0 + int32(264)
	F_AesEncrypt_C(m, l0, v1622, v1624, v1618, v21+int32(12))
	mBase = m.M
	v1629 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 15, 1))))
	v1631 = v1629 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 15, 1))) = uint8(v1631)
	if v1631&int32(255) == v1631 {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = int32(16) - v1606
	if (v1624|v1604|v1600)&int32(3) == int32(0) {
		goto L254
	} else {
		goto L255
	}
L236:
	;
	goto L235
L237:
	;
	v1636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 14, 1))))
	v1638 = v1636 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 14, 1))) = uint8(v1638)
	if v1638&int32(255) == v1638 {
		goto L236
	} else {
		goto L238
	}
L238:
	;
	v1643 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 13, 1))))
	v1645 = v1643 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 13, 1))) = uint8(v1645)
	if v1645&int32(255) == v1645 {
		goto L236
	} else {
		goto L239
	}
L239:
	;
	v1650 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 12, 1))))
	v1652 = v1650 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 12, 1))) = uint8(v1652)
	if v1652&int32(255) == v1652 {
		goto L236
	} else {
		goto L240
	}
L240:
	;
	v1657 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 11, 1))))
	v1659 = v1657 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 11, 1))) = uint8(v1659)
	if v1659&int32(255) == v1659 {
		goto L236
	} else {
		goto L241
	}
L241:
	;
	v1664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 10, 1))))
	v1666 = v1664 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 10, 1))) = uint8(v1666)
	if v1666&int32(255) == v1666 {
		goto L236
	} else {
		goto L242
	}
L242:
	;
	v1671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 9, 1))))
	v1673 = v1671 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 9, 1))) = uint8(v1673)
	if v1673&int32(255) == v1673 {
		goto L236
	} else {
		goto L243
	}
L243:
	;
	v1678 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 8, 1))))
	v1680 = v1678 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 8, 1))) = uint8(v1680)
	if v1680&int32(255) == v1680 {
		goto L236
	} else {
		goto L244
	}
L244:
	;
	v1685 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 7, 1))))
	v1687 = v1685 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 7, 1))) = uint8(v1687)
	if v1687&int32(255) == v1687 {
		goto L236
	} else {
		goto L245
	}
L245:
	;
	v1692 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 6, 1))))
	v1694 = v1692 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 6, 1))) = uint8(v1694)
	if v1694&int32(255) == v1694 {
		goto L236
	} else {
		goto L246
	}
L246:
	;
	v1699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 5, 1))))
	v1701 = v1699 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 5, 1))) = uint8(v1701)
	if v1701&int32(255) == v1701 {
		goto L236
	} else {
		goto L247
	}
L247:
	;
	v1706 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 4, 1))))
	v1708 = v1706 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 4, 1))) = uint8(v1708)
	if v1708&int32(255) == v1708 {
		goto L236
	} else {
		goto L248
	}
L248:
	;
	v1713 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 3, 1))))
	v1715 = v1713 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 3, 1))) = uint8(v1715)
	if v1715&int32(255) == v1715 {
		goto L236
	} else {
		goto L249
	}
L249:
	;
	v1720 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 2, 1))))
	v1722 = v1720 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 2, 1))) = uint8(v1722)
	if v1722&int32(255) == v1722 {
		goto L236
	} else {
		goto L250
	}
L250:
	;
	v1727 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 1, 1))))
	v1729 = v1727 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 1, 1))) = uint8(v1729)
	if v1729&int32(255) == v1729 {
		goto L236
	} else {
		goto L251
	}
L251:
	;
	v1734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 0, 1))))
	v1736 = v1734 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 0, 1))) = uint8(v1736)
	goto L236
L252:
	;
	v1824 = v1604 + v1606&int32(-4)
	v1826 = v1604 + int32(4)
	if base.Ui32(v1826) < base.Ui32(v1824) {
		goto L272
	} else {
		goto L273
	}
L253:
	;
	v1997 = v1600
	v2004 = v1624
	v2005 = v1604
	goto L85
L254:
	;
	if base.Ui32(v1606) < base.Ui32(int32(4)) {
		goto L253
	} else {
		goto L257
	}
L255:
	;
	goto L256
L256:
	;
	if (v1600|v1604)&int32(3) != 0 {
		goto L268
	} else {
		goto L269
	}
L257:
	;
	v1754 = v1604 + v1606&int32(-4)
	v1756 = v1604 + int32(4)
	if base.Ui32(v1756) < base.Ui32(v1754) {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	v1758 = v1754
	goto L260
L259:
	;
	v1758 = v1756
	goto L260
L260:
	;
	v1759 = v1604 ^ int32(-1) + v1758
	if base.Ui32(v1759) < base.Ui32(int32(44)) {
		goto L87
	} else {
		goto L261
	}
L261:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v1604-v1600) {
		goto L87
	} else {
		goto L262
	}
L262:
	;
	if base.Ui32(v1600-l0-int32(265)) < base.Ui32(int32(15)) {
		goto L87
	} else {
		goto L263
	}
L263:
	;
	v1770 = int32(2)
	v1773 = int32(base.Ui32(v1759)>>(uint(v1770)%32)) + int32(1)
	v1775 = v1773 & int32(2147483644)
	v1777 = v1775 << (uint(v1770) % 32)
	v1778 = v1604 + v1777
	v1779 = v1777 + v1624
	v1780 = v1777 + v1600
	v1785 = v1624
	v1786 = v1600
	v1790 = v1604
	v1791 = v1775
	goto L264
L264:
	;
	v1799 = int32(0)
	base.Simd_p_fx230(m, v1785, v1790, v1786)
	v1806 = int32(16)
	v1813 = v1791 - int32(4)
	if v1813 != 0 {
		v1785 = v1785 + v1806
		v1786 = v1786 + v1806
		v1790 = v1790 + v1806
		v1791 = v1813
		goto L264
	} else {
		goto L266
	}
L265:
	;
	if v1773 == v1775 {
		v1997 = v1780
		v2004 = v1779
		v2005 = v1778
		goto L85
	} else {
		goto L267
	}
L266:
	;
	goto L265
L267:
	;
	v1950 = v1780
	v1957 = v1779
	v1958 = v1778
	goto L86
L268:
	;
	v2018 = v1600
	v2025 = v1624
	v2026 = v1604
	v2029 = v1606
	goto L84
L269:
	;
	goto L270
L270:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v1606) {
		goto L252
	} else {
		goto L271
	}
L271:
	;
	goto L253
L272:
	;
	v1828 = v1824
	goto L274
L273:
	;
	v1828 = v1826
	goto L274
L274:
	;
	v1829 = v1604 ^ int32(-1) + v1828
	if base.Ui32(v1829) < base.Ui32(int32(28)) {
		goto L89
	} else {
		goto L275
	}
L275:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v1604-v1600) {
		goto L89
	} else {
		goto L276
	}
L276:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v1624-v1600) {
		goto L89
	} else {
		goto L277
	}
L277:
	;
	v1838 = int32(2)
	v1841 = int32(base.Ui32(v1829)>>(uint(v1838)%32)) + int32(1)
	v1843 = v1841 & int32(2147483644)
	v1845 = v1843 << (uint(v1838) % 32)
	v1846 = v1604 + v1845
	v1847 = v1845 + v1624
	v1848 = v1845 + v1600
	v1853 = v1624
	v1854 = v1600
	v1858 = v1604
	v1859 = v1843
	goto L278
L278:
	;
	v1867 = int32(0)
	base.Simd_p_fx230(m, v1853, v1858, v1854)
	v1874 = int32(16)
	v1881 = v1859 - int32(4)
	if v1881 != 0 {
		v1853 = v1853 + v1874
		v1854 = v1854 + v1874
		v1858 = v1858 + v1874
		v1859 = v1881
		goto L278
	} else {
		goto L280
	}
L279:
	;
	if v1841 == v1843 {
		v1997 = v1848
		v2004 = v1847
		v2005 = v1846
		goto L85
	} else {
		goto L281
	}
L280:
	;
	goto L279
L281:
	;
	v1903 = v1848
	v1910 = v1847
	v1911 = v1846
	goto L88
L282:
	;
	v1939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1928)), 0, 4)))
	v1940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1929)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1921)), 0, 4))) = v1939 ^ v1940
	v1943 = int32(4)
	v1944 = v1921 + v1943
	v1946 = v1928 + v1943
	v1948 = v1929 + v1943
	if base.Ui32(v1948) < base.Ui32(v1824) {
		v1921 = v1944
		v1928 = v1946
		v1929 = v1948
		goto L282
	} else {
		goto L284
	}
L283:
	;
	v1997 = v1944
	v2004 = v1946
	v2005 = v1948
	goto L85
L284:
	;
	goto L283
L285:
	;
	v1986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1975)), 0, 4)))
	v1987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1968)), 0, 4))) = v1986 ^ v1987
	v1990 = int32(4)
	v1991 = v1968 + v1990
	v1993 = v1975 + v1990
	v1995 = v1976 + v1990
	if base.Ui32(v1995) < base.Ui32(v1754) {
		v1968 = v1991
		v1975 = v1993
		v1976 = v1995
		goto L285
	} else {
		goto L287
	}
L286:
	;
	v1997 = v1991
	v2004 = v1993
	v2005 = v1995
	goto L85
L287:
	;
	goto L286
L288:
	;
	v2229 = int32(0)
	goto L1
L289:
	;
	v2107 = v2095 & int32(3)
	if v2107 != 0 {
		goto L298
	} else {
		goto L299
	}
L290:
	;
	v2090 = v2025
	v2091 = v2018
	v2092 = v2026
	v2095 = v2029
	goto L289
L291:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v2026-v2018) {
		goto L290
	} else {
		goto L292
	}
L292:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v2025-v2018) {
		goto L290
	} else {
		goto L293
	}
L293:
	;
	v2047 = v2029 & int32(-16)
	v2051 = v2018
	v2058 = v2025
	v2059 = v2026
	v2061 = v2047
	goto L294
L294:
	;
	v2069 = int32(0)
	base.Simd_p_fx230(m, v2058, v2059, v2051)
	v2076 = int32(16)
	v2083 = v2061 - v2076
	if v2083 != 0 {
		v2051 = v2051 + v2076
		v2058 = v2058 + v2076
		v2059 = v2059 + v2076
		v2061 = v2083
		goto L294
	} else {
		goto L296
	}
L295:
	;
	if v2047 != v2029 {
		v2090 = v2047 + v2025
		v2091 = v2018 + v2047
		v2092 = v2047 + v2026
		v2095 = v2029 & int32(15)
		goto L289
	} else {
		goto L297
	}
L296:
	;
	goto L295
L297:
	;
	v2229 = int32(0)
	goto L1
L298:
	;
	v2110 = v2107
	v2114 = v2090
	v2115 = v2091
	v2116 = v2092
	goto L301
L299:
	;
	v2144 = v2090
	v2145 = v2091
	v2146 = v2092
	v2149 = v2095
	goto L300
L300:
	;
	v2158 = int32(0)
	if base.Ui32(v2095-int32(1)) < base.Ui32(int32(3)) {
		v2229 = v2158
		goto L1
	} else {
		goto L304
	}
L301:
	;
	v2128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 0, 1))))
	v2129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2116)), 0, 1))))
	v2130 = v2128 ^ v2129
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2115)), 0, 1))) = uint8(v2130)
	v2132 = int32(1)
	v2133 = v2115 + v2132
	v2135 = v2114 + v2132
	v2137 = v2116 + v2132
	v2139 = v2110 - v2132
	if v2139 != 0 {
		v2110 = v2139
		v2114 = v2135
		v2115 = v2133
		v2116 = v2137
		goto L301
	} else {
		goto L303
	}
L302:
	;
	v2144 = v2135
	v2145 = v2133
	v2146 = v2137
	v2149 = v2095 & int32(-4)
	goto L300
L303:
	;
	goto L302
L304:
	;
	v2165 = v2144
	v2166 = v2145
	v2167 = v2146
	v2170 = v2149
	goto L305
L305:
	;
	v2179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2165)), 0, 1))))
	v2180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2167)), 0, 1))))
	v2181 = v2179 ^ v2180
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166)), 0, 1))) = uint8(v2181)
	v2183 = int32(1)
	v2187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2165+v2183)), 0, 1))))
	v2190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2167+v2183)), 0, 1))))
	v2191 = v2187 ^ v2190
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166+v2183)), 0, 1))) = uint8(v2191)
	v2193 = int32(2)
	v2197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2165+v2193)), 0, 1))))
	v2200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2167+v2193)), 0, 1))))
	v2201 = v2197 ^ v2200
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166+v2193)), 0, 1))) = uint8(v2201)
	v2203 = int32(3)
	v2207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2165+v2203)), 0, 1))))
	v2210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2167+v2203)), 0, 1))))
	v2211 = v2207 ^ v2210
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166+v2203)), 0, 1))) = uint8(v2211)
	v2213 = int32(4)
	v2220 = v2170 - v2213
	if v2220 != 0 {
		v2165 = v2165 + v2213
		v2166 = v2166 + v2213
		v2167 = v2167 + v2213
		v2170 = v2220
		goto L305
	} else {
		goto L307
	}
L306:
	;
	v2229 = v2158
	goto L1
L307:
	;
	goto L306
}
func F_wc_AesDecryptDirect(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v10 = int32(-226)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
		if base.Ui32(int32(15)) < base.Ui32(v11) {
			v22 = v10
		} else {
			v15 = int32(base.Ui32(v11) >> (uint(int32(1)) % 32))
			if v15 == int32(0) {
				v22 = v10
			} else {
				F_AesDecrypt_C(m, l0, l2, l1, v15, int32(18998072))
				mBase = m.M
				v22 = int32(0)
			}
		}
		return v22
	}
}
func F_wc_AesEcbDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v52 int32
	_ = v52
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(-173)
	if l0 == int32(0) {
		v52 = v11
	} else {
		if l1 == int32(0) {
			v52 = v11
		} else {
			if l2 == int32(0) {
				v52 = v11
			} else {
				if l3&int32(15) != 0 {
					v52 = int32(-279)
				} else {
					v21 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v21
					if l3 != 0 {
						v28 = v21
						for {
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
							F_AesDecrypt_C(m, l0, l2+v28, l1+v28, int32(base.Ui32(v32)>>(uint(int32(1))%32)), v9+int32(12))
							mBase = m.M
							v39 = v28 + int32(16)
							if base.Ui32(v39) < base.Ui32(l3) {
								v28 = v39
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					v52 = int32(0)
				}
			}
		}
	}
	m.G0 = v9 + int32(16)
	return v52
}
func F_wc_AesGcmDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int64
	_ = v59
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int64
	_ = v78
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v90 int64
	_ = v90
	var v92 int64
	_ = v92
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
	var v149 int64
	_ = v149
	var v152 int64
	_ = v152
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int64
	_ = v612
	var v613 int64
	_ = v613
	var v614 int64
	_ = v614
	var v616 int64
	_ = v616
	var v618 int64
	_ = v618
	var v619 int64
	_ = v619
	var v622 int64
	_ = v622
	var v624 int64
	_ = v624
	var v625 int64
	_ = v625
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v636 int64
	_ = v636
	var v637 int64
	_ = v637
	var v649 int64
	_ = v649
	var v650 int64
	_ = v650
	var v652 int64
	_ = v652
	var v654 int64
	_ = v654
	var v657 int64
	_ = v657
	var v659 int64
	_ = v659
	var v661 int64
	_ = v661
	var v663 int64
	_ = v663
	var v684 int64
	_ = v684
	var v687 int64
	_ = v687
	var v722 int64
	_ = v722
	var v726 int64
	_ = v726
	var v735 int64
	_ = v735
	var v736 int64
	_ = v736
	var v737 int64
	_ = v737
	var v738 int64
	_ = v738
	var v739 int64
	_ = v739
	var v740 int32
	_ = v740
	var v749 int64
	_ = v749
	var v751 int64
	_ = v751
	var v753 int64
	_ = v753
	var v762 int64
	_ = v762
	var v764 int64
	_ = v764
	var v766 int64
	_ = v766
	var v768 int64
	_ = v768
	var v772 int32
	_ = v772
	var v781 int64
	_ = v781
	var __phi781 int64
	_ = __phi781
	var v782 int64
	_ = v782
	var __phi782 int64
	_ = __phi782
	var v783 int64
	_ = v783
	var __phi783 int64
	_ = __phi783
	var v784 int64
	_ = v784
	var __phi784 int64
	_ = __phi784
	var v785 int64
	_ = v785
	var __phi785 int64
	_ = __phi785
	var v786 int32
	_ = v786
	var __phi786 int32
	_ = __phi786
	var v795 int64
	_ = v795
	var v798 int64
	_ = v798
	var v800 int64
	_ = v800
	var v802 int64
	_ = v802
	var v803 int64
	_ = v803
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v822 int32
	_ = v822
	var v826 int32
	_ = v826
	var v831 int64
	_ = v831
	var v832 int64
	_ = v832
	var v847 int32
	_ = v847
	var v852 int64
	_ = v852
	var v853 int64
	_ = v853
	var v855 int64
	_ = v855
	var v857 int64
	_ = v857
	var v860 int64
	_ = v860
	var v862 int64
	_ = v862
	var v864 int64
	_ = v864
	var v866 int64
	_ = v866
	var v889 int64
	_ = v889
	var v927 int64
	_ = v927
	var v936 int64
	_ = v936
	var v937 int64
	_ = v937
	var v938 int64
	_ = v938
	var v939 int64
	_ = v939
	var v940 int64
	_ = v940
	var v941 int32
	_ = v941
	var v950 int64
	_ = v950
	var v952 int64
	_ = v952
	var v954 int64
	_ = v954
	var v963 int64
	_ = v963
	var v965 int64
	_ = v965
	var v967 int64
	_ = v967
	var v969 int64
	_ = v969
	var v973 int32
	_ = v973
	var v982 int64
	_ = v982
	var __phi982 int64
	_ = __phi982
	var v983 int64
	_ = v983
	var __phi983 int64
	_ = __phi983
	var v984 int64
	_ = v984
	var __phi984 int64
	_ = __phi984
	var v985 int64
	_ = v985
	var __phi985 int64
	_ = __phi985
	var v986 int64
	_ = v986
	var __phi986 int64
	_ = __phi986
	var v987 int32
	_ = v987
	var __phi987 int32
	_ = __phi987
	var v996 int64
	_ = v996
	var v999 int64
	_ = v999
	var v1001 int64
	_ = v1001
	var v1003 int64
	_ = v1003
	var v1004 int64
	_ = v1004
	var v1019 int32
	_ = v1019
	var v1028 int64
	_ = v1028
	var v1029 int64
	_ = v1029
	var v1039 int32
	_ = v1039
	var v1045 int32
	_ = v1045
	var v1051 int64
	_ = v1051
	var v1060 int64
	_ = v1060
	var v1061 int64
	_ = v1061
	var v1062 int64
	_ = v1062
	var v1063 int64
	_ = v1063
	var v1065 int32
	_ = v1065
	var v1070 int64
	_ = v1070
	var v1074 int64
	_ = v1074
	var v1076 int64
	_ = v1076
	var v1078 int64
	_ = v1078
	var v1087 int64
	_ = v1087
	var v1089 int64
	_ = v1089
	var v1091 int64
	_ = v1091
	var v1093 int64
	_ = v1093
	var v1097 int32
	_ = v1097
	var v1106 int64
	_ = v1106
	var __phi1106 int64
	_ = __phi1106
	var v1107 int64
	_ = v1107
	var __phi1107 int64
	_ = __phi1107
	var v1108 int64
	_ = v1108
	var __phi1108 int64
	_ = __phi1108
	var v1109 int64
	_ = v1109
	var __phi1109 int64
	_ = __phi1109
	var v1111 int32
	_ = v1111
	var __phi1111 int32
	_ = __phi1111
	var v1115 int64
	_ = v1115
	var __phi1115 int64
	_ = __phi1115
	var v1120 int64
	_ = v1120
	var v1123 int64
	_ = v1123
	var v1125 int64
	_ = v1125
	var v1127 int64
	_ = v1127
	var v1128 int64
	_ = v1128
	var v1143 int32
	_ = v1143
	var v1144 int64
	_ = v1144
	var v1146 int64
	_ = v1146
	var v1148 int64
	_ = v1148
	var v1151 int64
	_ = v1151
	var v1153 int64
	_ = v1153
	var v1155 int64
	_ = v1155
	var v1157 int64
	_ = v1157
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1249 int64
	_ = v1249
	var v1263 int32
	_ = v1263
	var v1265 int32
	_ = v1265
	var v1268 int64
	_ = v1268
	var v1269 int64
	_ = v1269
	var v1271 int64
	_ = v1271
	var v1273 int64
	_ = v1273
	var v1276 int64
	_ = v1276
	var v1278 int64
	_ = v1278
	var v1280 int64
	_ = v1280
	var v1282 int64
	_ = v1282
	var v1303 int64
	_ = v1303
	var v1304 int64
	_ = v1304
	var v1339 int64
	_ = v1339
	var v1343 int64
	_ = v1343
	var v1347 int32
	_ = v1347
	var v1349 int32
	_ = v1349
	var v1353 int32
	_ = v1353
	var v1360 int64
	_ = v1360
	var v1361 int64
	_ = v1361
	var v1371 int32
	_ = v1371
	var v1373 int64
	_ = v1373
	var v1374 int64
	_ = v1374
	var v1376 int64
	_ = v1376
	var v1378 int64
	_ = v1378
	var v1381 int64
	_ = v1381
	var v1383 int64
	_ = v1383
	var v1385 int64
	_ = v1385
	var v1387 int64
	_ = v1387
	var v1408 int64
	_ = v1408
	var v1411 int64
	_ = v1411
	var v1446 int64
	_ = v1446
	var v1450 int64
	_ = v1450
	var v1459 int64
	_ = v1459
	var v1460 int64
	_ = v1460
	var v1461 int64
	_ = v1461
	var v1462 int64
	_ = v1462
	var v1463 int64
	_ = v1463
	var v1464 int32
	_ = v1464
	var v1473 int64
	_ = v1473
	var v1475 int64
	_ = v1475
	var v1477 int64
	_ = v1477
	var v1486 int64
	_ = v1486
	var v1488 int64
	_ = v1488
	var v1490 int64
	_ = v1490
	var v1492 int64
	_ = v1492
	var v1496 int32
	_ = v1496
	var v1505 int64
	_ = v1505
	var __phi1505 int64
	_ = __phi1505
	var v1506 int64
	_ = v1506
	var __phi1506 int64
	_ = __phi1506
	var v1507 int64
	_ = v1507
	var __phi1507 int64
	_ = __phi1507
	var v1508 int64
	_ = v1508
	var __phi1508 int64
	_ = __phi1508
	var v1509 int64
	_ = v1509
	var __phi1509 int64
	_ = __phi1509
	var v1510 int32
	_ = v1510
	var __phi1510 int32
	_ = __phi1510
	var v1519 int64
	_ = v1519
	var v1522 int64
	_ = v1522
	var v1524 int64
	_ = v1524
	var v1526 int64
	_ = v1526
	var v1527 int64
	_ = v1527
	var v1542 int32
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1546 int32
	_ = v1546
	var v1548 int32
	_ = v1548
	var v1555 int64
	_ = v1555
	var v1556 int64
	_ = v1556
	var v1570 int32
	_ = v1570
	var v1575 int64
	_ = v1575
	var v1576 int64
	_ = v1576
	var v1578 int64
	_ = v1578
	var v1580 int64
	_ = v1580
	var v1583 int64
	_ = v1583
	var v1585 int64
	_ = v1585
	var v1587 int64
	_ = v1587
	var v1589 int64
	_ = v1589
	var v1612 int64
	_ = v1612
	var v1650 int64
	_ = v1650
	var v1659 int64
	_ = v1659
	var v1660 int64
	_ = v1660
	var v1661 int64
	_ = v1661
	var v1662 int64
	_ = v1662
	var v1663 int64
	_ = v1663
	var v1664 int32
	_ = v1664
	var v1673 int64
	_ = v1673
	var v1675 int64
	_ = v1675
	var v1677 int64
	_ = v1677
	var v1686 int64
	_ = v1686
	var v1688 int64
	_ = v1688
	var v1690 int64
	_ = v1690
	var v1692 int64
	_ = v1692
	var v1696 int32
	_ = v1696
	var v1705 int64
	_ = v1705
	var __phi1705 int64
	_ = __phi1705
	var v1706 int64
	_ = v1706
	var __phi1706 int64
	_ = __phi1706
	var v1707 int64
	_ = v1707
	var __phi1707 int64
	_ = __phi1707
	var v1708 int64
	_ = v1708
	var __phi1708 int64
	_ = __phi1708
	var v1709 int64
	_ = v1709
	var __phi1709 int64
	_ = __phi1709
	var v1710 int32
	_ = v1710
	var __phi1710 int32
	_ = __phi1710
	var v1719 int64
	_ = v1719
	var v1722 int64
	_ = v1722
	var v1724 int64
	_ = v1724
	var v1726 int64
	_ = v1726
	var v1727 int64
	_ = v1727
	var v1742 int32
	_ = v1742
	var v1752 int64
	_ = v1752
	var v1753 int64
	_ = v1753
	var v1767 int64
	_ = v1767
	var v1768 int64
	_ = v1768
	var v1771 int64
	_ = v1771
	var v1781 int64
	_ = v1781
	var v1782 int64
	_ = v1782
	var v1795 int32
	_ = v1795
	var v1798 int32
	_ = v1798
	var v1800 int32
	_ = v1800
	var v1801 int32
	_ = v1801
	var v1802 int64
	_ = v1802
	var v1803 int64
	_ = v1803
	var v1804 int64
	_ = v1804
	var v1806 int64
	_ = v1806
	var v1808 int64
	_ = v1808
	var v1809 int64
	_ = v1809
	var v1812 int64
	_ = v1812
	var v1814 int64
	_ = v1814
	var v1815 int64
	_ = v1815
	var v1817 int32
	_ = v1817
	var v1819 int32
	_ = v1819
	var v1821 int32
	_ = v1821
	var v1826 int64
	_ = v1826
	var v1827 int64
	_ = v1827
	var v1839 int64
	_ = v1839
	var v1840 int64
	_ = v1840
	var v1842 int64
	_ = v1842
	var v1844 int64
	_ = v1844
	var v1847 int64
	_ = v1847
	var v1849 int64
	_ = v1849
	var v1851 int64
	_ = v1851
	var v1853 int64
	_ = v1853
	var v1874 int64
	_ = v1874
	var v1877 int64
	_ = v1877
	var v1912 int64
	_ = v1912
	var v1916 int64
	_ = v1916
	var v1925 int64
	_ = v1925
	var v1926 int64
	_ = v1926
	var v1927 int64
	_ = v1927
	var v1928 int64
	_ = v1928
	var v1929 int64
	_ = v1929
	var v1930 int32
	_ = v1930
	var v1939 int64
	_ = v1939
	var v1941 int64
	_ = v1941
	var v1943 int64
	_ = v1943
	var v1952 int64
	_ = v1952
	var v1954 int64
	_ = v1954
	var v1956 int64
	_ = v1956
	var v1958 int64
	_ = v1958
	var v1962 int32
	_ = v1962
	var v1971 int64
	_ = v1971
	var __phi1971 int64
	_ = __phi1971
	var v1972 int64
	_ = v1972
	var __phi1972 int64
	_ = __phi1972
	var v1973 int64
	_ = v1973
	var __phi1973 int64
	_ = __phi1973
	var v1974 int64
	_ = v1974
	var __phi1974 int64
	_ = __phi1974
	var v1975 int64
	_ = v1975
	var __phi1975 int64
	_ = __phi1975
	var v1976 int32
	_ = v1976
	var __phi1976 int32
	_ = __phi1976
	var v1985 int64
	_ = v1985
	var v1988 int64
	_ = v1988
	var v1990 int64
	_ = v1990
	var v1992 int64
	_ = v1992
	var v1993 int64
	_ = v1993
	var v2008 int32
	_ = v2008
	var v2010 int32
	_ = v2010
	var v2012 int32
	_ = v2012
	var v2016 int32
	_ = v2016
	var v2021 int64
	_ = v2021
	var v2022 int64
	_ = v2022
	var v2037 int32
	_ = v2037
	var v2042 int64
	_ = v2042
	var v2043 int64
	_ = v2043
	var v2045 int64
	_ = v2045
	var v2047 int64
	_ = v2047
	var v2050 int64
	_ = v2050
	var v2052 int64
	_ = v2052
	var v2054 int64
	_ = v2054
	var v2056 int64
	_ = v2056
	var v2079 int64
	_ = v2079
	var v2117 int64
	_ = v2117
	var v2126 int64
	_ = v2126
	var v2127 int64
	_ = v2127
	var v2128 int64
	_ = v2128
	var v2129 int64
	_ = v2129
	var v2130 int64
	_ = v2130
	var v2131 int32
	_ = v2131
	var v2140 int64
	_ = v2140
	var v2142 int64
	_ = v2142
	var v2144 int64
	_ = v2144
	var v2153 int64
	_ = v2153
	var v2155 int64
	_ = v2155
	var v2157 int64
	_ = v2157
	var v2159 int64
	_ = v2159
	var v2163 int32
	_ = v2163
	var v2172 int64
	_ = v2172
	var __phi2172 int64
	_ = __phi2172
	var v2173 int64
	_ = v2173
	var __phi2173 int64
	_ = __phi2173
	var v2174 int64
	_ = v2174
	var __phi2174 int64
	_ = __phi2174
	var v2175 int64
	_ = v2175
	var __phi2175 int64
	_ = __phi2175
	var v2176 int64
	_ = v2176
	var __phi2176 int64
	_ = __phi2176
	var v2177 int32
	_ = v2177
	var __phi2177 int32
	_ = __phi2177
	var v2186 int64
	_ = v2186
	var v2189 int64
	_ = v2189
	var v2191 int64
	_ = v2191
	var v2193 int64
	_ = v2193
	var v2194 int64
	_ = v2194
	var v2209 int32
	_ = v2209
	var v2218 int64
	_ = v2218
	var v2219 int64
	_ = v2219
	var v2229 int32
	_ = v2229
	var v2235 int32
	_ = v2235
	var v2241 int64
	_ = v2241
	var v2250 int64
	_ = v2250
	var v2251 int64
	_ = v2251
	var v2252 int64
	_ = v2252
	var v2253 int64
	_ = v2253
	var v2255 int32
	_ = v2255
	var v2260 int64
	_ = v2260
	var v2264 int64
	_ = v2264
	var v2266 int64
	_ = v2266
	var v2268 int64
	_ = v2268
	var v2277 int64
	_ = v2277
	var v2279 int64
	_ = v2279
	var v2281 int64
	_ = v2281
	var v2283 int64
	_ = v2283
	var v2287 int32
	_ = v2287
	var v2296 int64
	_ = v2296
	var __phi2296 int64
	_ = __phi2296
	var v2297 int64
	_ = v2297
	var __phi2297 int64
	_ = __phi2297
	var v2298 int64
	_ = v2298
	var __phi2298 int64
	_ = __phi2298
	var v2299 int64
	_ = v2299
	var __phi2299 int64
	_ = __phi2299
	var v2301 int32
	_ = v2301
	var __phi2301 int32
	_ = __phi2301
	var v2305 int64
	_ = v2305
	var __phi2305 int64
	_ = __phi2305
	var v2310 int64
	_ = v2310
	var v2313 int64
	_ = v2313
	var v2315 int64
	_ = v2315
	var v2317 int64
	_ = v2317
	var v2318 int64
	_ = v2318
	var v2333 int32
	_ = v2333
	var v2334 int64
	_ = v2334
	var v2336 int64
	_ = v2336
	var v2338 int64
	_ = v2338
	var v2341 int64
	_ = v2341
	var v2343 int64
	_ = v2343
	var v2345 int64
	_ = v2345
	var v2347 int64
	_ = v2347
	var v2432 int32
	_ = v2432
	var v2433 int32
	_ = v2433
	var v2437 int32
	_ = v2437
	var v2442 int32
	_ = v2442
	var v2446 int32
	_ = v2446
	var v2447, v2447__h uint64
	_, _ = v2447, v2447__h
	var v2449, v2449__h uint64
	_, _ = v2449, v2449__h
	var v2450, v2450__h uint64
	_, _ = v2450, v2450__h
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
	var v2466 int32
	_ = v2466
	var v2471 int32
	_ = v2471
	var v2472 int32
	_ = v2472
	var v2475 int32
	_ = v2475
	var v2476 int32
	_ = v2476
	var v2478 int32
	_ = v2478
	var v2479 int32
	_ = v2479
	var v2486 int32
	_ = v2486
	var v2489 int32
	_ = v2489
	var v2494 int32
	_ = v2494
	var v2497 int32
	_ = v2497
	var v2502 int32
	_ = v2502
	var v2505 int32
	_ = v2505
	var v2507 int32
	_ = v2507
	var v2512 int32
	_ = v2512
	var v2515 int32
	_ = v2515
	var v2516 int32
	_ = v2516
	var v2517 int32
	_ = v2517
	var v2519, v2519__h uint64
	_, _ = v2519, v2519__h
	var v2523 int32
	_ = v2523
	var v2525 int32
	_ = v2525
	var v2527 int32
	_ = v2527
	var v2530 int32
	_ = v2530
	var v2539 int32
	_ = v2539
	var v2554 int32
	_ = v2554
	var v2555 int32
	_ = v2555
	var v2562 int32
	_ = v2562
	var v2592 int32
	_ = v2592
	var v2594 int32
	_ = v2594
	var v2596 int32
	_ = v2596
	var v2597 int32
	_ = v2597
	var v2603 int32
	_ = v2603
	var v2609 int32
	_ = v2609
	var v2612 int32
	_ = v2612
	var v2614 int32
	_ = v2614
	var v2616 int32
	_ = v2616
	var v2620 int32
	_ = v2620
	var v2630 int32
	_ = v2630
	var v2633 int32
	_ = v2633
	var v2638 int32
	_ = v2638
	var v2639, v2639__h uint64
	_, _ = v2639, v2639__h
	var v2641, v2641__h uint64
	_, _ = v2641, v2641__h
	var v2642, v2642__h uint64
	_, _ = v2642, v2642__h
	var v2645 int32
	_ = v2645
	var v2650 int32
	_ = v2650
	var v2661 int32
	_ = v2661
	var v2662 int32
	_ = v2662
	var v2663 int32
	_ = v2663
	var v2666 int32
	_ = v2666
	var v2671 int32
	_ = v2671
	var v2675 int32
	_ = v2675
	var v2676 int32
	_ = v2676
	var v2677 int32
	_ = v2677
	var v2680 int32
	_ = v2680
	var v2685 int32
	_ = v2685
	var v2689 int32
	_ = v2689
	var v2690 int32
	_ = v2690
	var v2691 int32
	_ = v2691
	var v2693 int32
	_ = v2693
	var v2694 int32
	_ = v2694
	var v2699 int32
	_ = v2699
	var v2703 int32
	_ = v2703
	var v2704 int32
	_ = v2704
	var v2705 int32
	_ = v2705
	var v2707 int32
	_ = v2707
	var v2713 int32
	_ = v2713
	var v2714 int32
	_ = v2714
	var v2715 int32
	_ = v2715
	var v2716 int32
	_ = v2716
	var v2725 int32
	_ = v2725
	var v2726 int32
	_ = v2726
	var v2728 int32
	_ = v2728
	var v2729 int32
	_ = v2729
	var v2730 int32
	_ = v2730
	var v2731 int32
	_ = v2731
	var v2736 int32
	_ = v2736
	var v2739 int32
	_ = v2739
	var v2744 int32
	_ = v2744
	var v2747 int32
	_ = v2747
	var v2752 int32
	_ = v2752
	var v2755 int32
	_ = v2755
	var v2757 int32
	_ = v2757
	var v2762 int32
	_ = v2762
	var v2765 int32
	_ = v2765
	var v2766 int32
	_ = v2766
	var v2767 int32
	_ = v2767
	var v2768 int32
	_ = v2768
	var v2772 int32
	_ = v2772
	var v2781 int32
	_ = v2781
	var v2782 int32
	_ = v2782
	var v2786 int32
	_ = v2786
	var v2787 int32
	_ = v2787
	var v2788 int32
	_ = v2788
	var v2790 int32
	_ = v2790
	var v2794 int32
	_ = v2794
	var v2795 int32
	_ = v2795
	var v2796 int32
	_ = v2796
	var v2798 int32
	_ = v2798
	var v2802 int32
	_ = v2802
	var v2803 int32
	_ = v2803
	var v2804 int32
	_ = v2804
	var v2806 int32
	_ = v2806
	var v2810 int32
	_ = v2810
	var v2811 int32
	_ = v2811
	var v2812 int32
	_ = v2812
	var v2814 int32
	_ = v2814
	var v2818 int32
	_ = v2818
	var v2819 int32
	_ = v2819
	var v2820 int32
	_ = v2820
	var v2822 int32
	_ = v2822
	var v2826 int32
	_ = v2826
	var v2827 int32
	_ = v2827
	var v2828 int32
	_ = v2828
	var v2830 int32
	_ = v2830
	var v2834 int32
	_ = v2834
	var v2835 int32
	_ = v2835
	var v2836 int32
	_ = v2836
	var v2838 int32
	_ = v2838
	var v2842 int32
	_ = v2842
	var v2843 int32
	_ = v2843
	var v2844 int32
	_ = v2844
	var v2846 int32
	_ = v2846
	var v2850 int32
	_ = v2850
	var v2851 int32
	_ = v2851
	var v2852 int32
	_ = v2852
	var v2854 int32
	_ = v2854
	var v2858 int32
	_ = v2858
	var v2859 int32
	_ = v2859
	var v2860 int32
	_ = v2860
	var v2862 int32
	_ = v2862
	var v2866 int32
	_ = v2866
	var v2867 int32
	_ = v2867
	var v2868 int32
	_ = v2868
	var v2870 int32
	_ = v2870
	var v2874 int32
	_ = v2874
	var v2875 int32
	_ = v2875
	var v2876 int32
	_ = v2876
	var v2878 int32
	_ = v2878
	var v2882 int32
	_ = v2882
	var v2883 int32
	_ = v2883
	var v2884 int32
	_ = v2884
	var v2886 int32
	_ = v2886
	var v2890 int32
	_ = v2890
	var v2891 int32
	_ = v2891
	var v2892 int32
	_ = v2892
	var v2894 int32
	_ = v2894
	var v2898 int32
	_ = v2898
	var v2899 int32
	_ = v2899
	var v2900 int32
	_ = v2900
	var v2902 int32
	_ = v2902
	var v2906 int32
	_ = v2906
	var v2907 int32
	_ = v2907
	var v2908 int32
	_ = v2908
	var v2910 int32
	_ = v2910
	var v2911 int32
	_ = v2911
	var v2914 int32
	_ = v2914
	var v2918 int32
	_ = v2918
	var v2919 int32
	_ = v2919
	var v2922 int32
	_ = v2922
	var v2926 int32
	_ = v2926
	var v2927 int32
	_ = v2927
	var v2930 int32
	_ = v2930
	var v2934 int32
	_ = v2934
	var v2935 int32
	_ = v2935
	var v2939 int32
	_ = v2939
	var v2941 int32
	_ = v2941
	var v2944 int32
	_ = v2944
	var v2945 int32
	_ = v2945
	var v2946 int32
	_ = v2946
	var v2951 int32
	_ = v2951
	var v2953 int32
	_ = v2953
	var v2955 int32
	_ = v2955
	var v2957 int32
	_ = v2957
	var v2958 int32
	_ = v2958
	var v2962 int32
	_ = v2962
	var v2964 int32
	_ = v2964
	var v2969 int32
	_ = v2969
	var v2975 int32
	_ = v2975
	var v2978 int32
	_ = v2978
	var v2980 int32
	_ = v2980
	var v2982 int32
	_ = v2982
	var v2983 int32
	_ = v2983
	var v2984 int32
	_ = v2984
	var v2989 int32
	_ = v2989
	var v2994 int32
	_ = v2994
	var v2999 int32
	_ = v2999
	var v3004 int32
	_ = v3004
	var v3005, v3005__h uint64
	_, _ = v3005, v3005__h
	var v3007, v3007__h uint64
	_, _ = v3007, v3007__h
	var v3008, v3008__h uint64
	_, _ = v3008, v3008__h
	var v3011 int32
	_ = v3011
	var v3016 int32
	_ = v3016
	var v3021 int32
	_ = v3021
	var v3028 int32
	_ = v3028
	var v3040 int32
	_ = v3040
	var v3047 int32
	_ = v3047
	var v3058 int32
	_ = v3058
	var v3059 int32
	_ = v3059
	var v3062 int32
	_ = v3062
	var v3063 int32
	_ = v3063
	var v3065 int32
	_ = v3065
	var v3068 int32
	_ = v3068
	var v3075 int32
	_ = v3075
	var v3089 int32
	_ = v3089
	var v3096 int32
	_ = v3096
	var v3107 int32
	_ = v3107
	var v3120 int32
	_ = v3120
	var v3124 int32
	_ = v3124
	var v3131 int32
	_ = v3131
	var v3137 int32
	_ = v3137
	var v3142 int32
	_ = v3142
	var v3143, v3143__h uint64
	_, _ = v3143, v3143__h
	var v3145, v3145__h uint64
	_, _ = v3145, v3145__h
	var v3146, v3146__h uint64
	_, _ = v3146, v3146__h
	var v3149 int32
	_ = v3149
	var v3154 int32
	_ = v3154
	var v3160 int32
	_ = v3160
	var v3165 int32
	_ = v3165
	var v3167 int32
	_ = v3167
	var v3178 int32
	_ = v3178
	var v3182 int32
	_ = v3182
	var v3185 int32
	_ = v3185
	var v3190 int32
	_ = v3190
	var v3200 int32
	_ = v3200
	var v3201 int32
	_ = v3201
	var v3202 int32
	_ = v3202
	var v3204 int32
	_ = v3204
	var v3205 int32
	_ = v3205
	var v3207 int32
	_ = v3207
	var v3209 int32
	_ = v3209
	var v3214 int32
	_ = v3214
	var v3219 int32
	_ = v3219
	var v3221 int32
	_ = v3221
	var v3235 int32
	_ = v3235
	var v3240 int32
	_ = v3240
	var v3242 int32
	_ = v3242
	var v3250 int32
	_ = v3250
	var v3251 int32
	_ = v3251
	var v3252 int32
	_ = v3252
	var v3254 int32
	_ = v3254
	var v3255 int32
	_ = v3255
	var v3256 int32
	_ = v3256
	var v3259 int32
	_ = v3259
	var v3260 int32
	_ = v3260
	var v3262 int32
	_ = v3262
	var v3263 int32
	_ = v3263
	var v3264 int32
	_ = v3264
	var v3267 int32
	_ = v3267
	var v3268 int32
	_ = v3268
	var v3270 int32
	_ = v3270
	var v3271 int32
	_ = v3271
	var v3272 int32
	_ = v3272
	var v3275 int32
	_ = v3275
	var v3276 int32
	_ = v3276
	var v3278 int32
	_ = v3278
	var v3283 int32
	_ = v3283
	var v3289 int32
	_ = v3289
	var v3294 int32
	_ = v3294
	var v3308 int32
	_ = v3308
	var v3313 int32
	_ = v3313
	var v3323 int32
	_ = v3323
	var v3324 int32
	_ = v3324
	var v3327 int32
	_ = v3327
	var v3330 int32
	_ = v3330
	var v3354 int32
	_ = v3354
	var v3357 int32
	_ = v3357
	var v3372 int32
	_ = v3372
	var v3375 int32
	_ = v3375
	var v3377 int32
	_ = v3377
	var v3382 int32
	_ = v3382
	var v3384 int32
	_ = v3384
	var v3389 int32
	_ = v3389
	var v3391 int32
	_ = v3391
	var v3396 int32
	_ = v3396
	var v3398 int32
	_ = v3398
	var v3401 int32
	_ = v3401
	var v3405 int32
	_ = v3405
	var v3411 int32
	_ = v3411
	var v3423 int32
	_ = v3423
	var v3426 int32
	_ = v3426
	var v3428 int32
	_ = v3428
	var v3430 int32
	_ = v3430
	var v3432 int32
	_ = v3432
	var v3433 int32
	_ = v3433
	var v3439 int32
	_ = v3439
	var v3441 int32
	_ = v3441
	var v3446 int32
	_ = v3446
	var v3453 int32
	_ = v3453
	var v3456 int32
	_ = v3456
	var v3458 int32
	_ = v3458
	var v3460 int32
	_ = v3460
	var v3461 int32
	_ = v3461
	var v3463 int32
	_ = v3463
	var v3464 int32
	_ = v3464
	var v3468 int32
	_ = v3468
	var v3469 int32
	_ = v3469
	var v3482 int32
	_ = v3482
	var v3486 int32
	_ = v3486
	var v3487, v3487__h uint64
	_, _ = v3487, v3487__h
	var v3489, v3489__h uint64
	_, _ = v3489, v3489__h
	var v3490, v3490__h uint64
	_, _ = v3490, v3490__h
	var v3493 int32
	_ = v3493
	var v3498 int32
	_ = v3498
	var v3500 int32
	_ = v3500
	var v3504 int32
	_ = v3504
	var v3519 int32
	_ = v3519
	var v3523 int32
	_ = v3523
	var v3538 int32
	_ = v3538
	var v3539 int32
	_ = v3539
	var v3542 int32
	_ = v3542
	var v3543 int32
	_ = v3543
	var v3545 int32
	_ = v3545
	var v3547 int32
	_ = v3547
	var v3551 int32
	_ = v3551
	var v3567 int32
	_ = v3567
	var v3570 int32
	_ = v3570
	var v3574 int32
	_ = v3574
	var v3579 int32
	_ = v3579
	var v3596 int64
	_ = v3596
	var v3597 int64
	_ = v3597
	var v3601 int32
	_ = v3601
	var v3607 int32
	_ = v3607
	var v3609 int32
	_ = v3609
	var v3610 int32
	_ = v3610
	var v3614 int32
	_ = v3614
	var v3617 int32
	_ = v3617
	var v3618 int32
	_ = v3618
	var v3621 int32
	_ = v3621
	var v3636 int32
	_ = v3636
	var v3637 int32
	_ = v3637
	var v3638 int32
	_ = v3638
	var v3640 int32
	_ = v3640
	var v3641 int32
	_ = v3641
	var v3643 int32
	_ = v3643
	var v3645 int32
	_ = v3645
	var v3646 int32
	_ = v3646
	var v3650 int32
	_ = v3650
	var v3655 int32
	_ = v3655
	var v3667 int32
	_ = v3667
	var v3671 int32
	_ = v3671
	var v3676 int32
	_ = v3676
	var v3686 int32
	_ = v3686
	var v3687 int32
	_ = v3687
	var v3688 int32
	_ = v3688
	var v3690 int32
	_ = v3690
	var v3691 int32
	_ = v3691
	var v3692 int32
	_ = v3692
	var v3695 int32
	_ = v3695
	var v3696 int32
	_ = v3696
	var v3698 int32
	_ = v3698
	var v3699 int32
	_ = v3699
	var v3700 int32
	_ = v3700
	var v3703 int32
	_ = v3703
	var v3704 int32
	_ = v3704
	var v3706 int32
	_ = v3706
	var v3707 int32
	_ = v3707
	var v3708 int32
	_ = v3708
	var v3711 int32
	_ = v3711
	var v3712 int32
	_ = v3712
	var v3714 int32
	_ = v3714
	var v3719 int32
	_ = v3719
	var v3763 int32
	_ = v3763
	var v3770 int32
	_ = v3770
	var v3771 int32
	_ = v3771
	var v3775 int32
	_ = v3775
	var v3776 int32
	_ = v3776
	var v3788, v3788__h uint64
	_, _ = v3788, v3788__h
	var v3790 int32
	_ = v3790
	var v3791 int32
	_ = v3791
	var v3796, v3796__h uint64
	_, _ = v3796, v3796__h
	var v3797 int32
	_ = v3797
	var v3802 int32
	_ = v3802
	var v3805, v3805__h uint64
	_, _ = v3805, v3805__h
	var v3810 int32
	_ = v3810
	var v3817 int32
	_ = v3817
	var v3821 int32
	_ = v3821
	var v3836 int32
	_ = v3836
	var v3837 int32
	_ = v3837
	var v3840 int32
	_ = v3840
	var v3841 int32
	_ = v3841
	var v3855 int32
	_ = v3855
	var v3856 int32
	_ = v3856
	var v3858 int32
	_ = v3858
	var v3859 int32
	_ = v3859
	var v3864 int32
	_ = v3864
	var v3870 int32
	_ = v3870
	var v3886 int32
	_ = v3886
	var v3887 int32
	_ = v3887
	var v3890 int32
	_ = v3890
	var v3892 int32
	_ = v3892
	var v3893 int32
	_ = v3893
	var v3911 int32
	_ = v3911
	v11 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(80)
	m.G0 = v22
	v24 = int32(-173)
	if l0 == v11 {
		v3911 = v24
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v22 + int32(80)
	return v3911
L2:
	;
	if l4 == int32(0) {
		v3911 = v24
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l3 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	if l1 == int32(0) {
		v3911 = v24
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if l6 == int32(0) {
		v3911 = v24
		goto L1
	} else {
		goto L9
	}
L7:
	;
	if l2 == int32(0) {
		v3911 = v24
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	if l5 == int32(0) {
		v3911 = v24
		goto L1
	} else {
		goto L10
	}
L10:
	;
	if base.Ui32(l7-int32(17)) < base.Ui32(int32(-5)) {
		v3911 = v24
		goto L1
	} else {
		goto L11
	}
L11:
	;
	if l5 == int32(12) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v1245 = l0 + int32(292)
	v1246 = int32(32)
	v1249 = int64(0)
	v1263 = m.G0
	v1265 = v1263 - v1246
	if v1245 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 76, 4))) = int32(16777216)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4))) = v45
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 8))) = v47
	goto L12
L14:
	;
	goto L15
L15:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v50 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v50
	v53 = l0 + int32(292)
	v59 = int64(0)
	v73 = m.G0
	v75 = v73 - int32(32)
	if v53 == v50 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v49
	goto L12
L17:
	;
	goto L16
L18:
	;
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 8)))
	v79 = int64(56)
	v81 = int64(65280)
	v83 = int64(40)
	v86 = int64(16711680)
	v88 = int64(24)
	v90 = int64(4278190080)
	v92 = int64(8)
	v113 = v78<<(uint(v79)%64) | v78&v81<<(uint(v83)%64) | (v78&v86<<(uint(v88)%64) | v78&v90<<(uint(v92)%64)) | (int64(base.Ui64(v78)>>(uint(v92)%64))&v90 | int64(base.Ui64(v78)>>(uint(v88)%64))&v86 | (int64(base.Ui64(v78)>>(uint(v83)%64))&v81 | int64(base.Ui64(v78)>>(uint(v79)%64))))
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
	v149 = v114<<(uint(v79)%64) | v114&v81<<(uint(v83)%64) | (v114&v86<<(uint(v88)%64) | v114&v90<<(uint(v92)%64)) | (int64(base.Ui64(v114)>>(uint(v92)%64))&v90 | int64(base.Ui64(v114)>>(uint(v88)%64))&v86 | (int64(base.Ui64(v114)>>(uint(v83)%64))&v81 | int64(base.Ui64(v114)>>(uint(v79)%64))))
	goto L20
L19:
	;
	if l5 != 0 {
		goto L53
	} else {
		goto L54
	}
L20:
	;
	v152 = int64(0)
	goto L19
L52:
	;
	if v1039 != 0 {
		goto L87
	} else {
		goto L88
	}
L53:
	;
	v605 = l4
	goto L55
L54:
	;
	v605 = int32(0)
	goto L55
L55:
	;
	if v605 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 32, 4)))
	v1028 = v59
	v1029 = v152
	v1039 = v608
	goto L52
L57:
	;
	goto L58
L58:
	;
	v610 = int32(base.Ui32(l5) >> (uint(int32(4)) % 32))
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 32, 4)))
	if v611 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v612 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 4))))
	v613 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4))))
	v614 = int64(32)
	v616 = v612 | v613<<(uint(v614)%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 8))) = v616
	v618 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 28, 4))))
	v619 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 24, 4))))
	v622 = v618 | v619<<(uint(v614)%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 24, 8))) = v622
	v624 = v622
	v625 = v616
	goto L61
L60:
	;
	v624 = v59
	v625 = v152
	goto L61
L61:
	;
	v627 = l5 & int32(15)
	if v610 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v629 = v610
	v631 = l4
	v636 = v624
	v637 = v625
	goto L65
L63:
	;
	v826 = l4
	v831 = v624
	v832 = v625
	goto L64
L64:
	;
	if v627 == int32(0) {
		v1028 = v831
		v1029 = v832
		v1039 = v611
		goto L52
	} else {
		goto L74
	}
L65:
	;
	v649 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 8, 8)))
	v650 = int64(56)
	v652 = int64(65280)
	v654 = int64(40)
	v657 = int64(16711680)
	v659 = int64(24)
	v661 = int64(4278190080)
	v663 = int64(8)
	v684 = v649<<(uint(v650)%64) | v649&v652<<(uint(v654)%64) | (v649&v657<<(uint(v659)%64) | v649&v661<<(uint(v663)%64)) | (int64(base.Ui64(v649)>>(uint(v663)%64))&v661 | int64(base.Ui64(v649)>>(uint(v659)%64))&v657 | (int64(base.Ui64(v649)>>(uint(v654)%64))&v652 | int64(base.Ui64(v649)>>(uint(v650)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 8))) = v684
	v687 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 0, 8)))
	v722 = v687<<(uint(v650)%64) | v687&v652<<(uint(v654)%64) | (v687&v657<<(uint(v659)%64) | v687&v661<<(uint(v663)%64)) | (int64(base.Ui64(v687)>>(uint(v663)%64))&v661 | int64(base.Ui64(v687)>>(uint(v659)%64))&v657 | (int64(base.Ui64(v687)>>(uint(v654)%64))&v652 | int64(base.Ui64(v687)>>(uint(v650)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8))) = v722
	v726 = int64(0)
	v735 = v684 ^ v636
	v736 = v726
	v737 = v726
	v738 = v722 ^ v637
	v739 = v149
	v740 = int32(64)
	goto L67
L66:
	;
	v826 = v820
	v831 = v800
	v832 = v802
	goto L64
L67:
	;
	v749 = int64(63)
	v751 = int64(1)
	v753 = v738<<(uint(v749)%64) | int64(base.Ui64(v735)>>(uint(v751)%64))
	v762 = (int64(0)-v735&v751)&int64(-2233785415175766016) ^ int64(base.Ui64(v738)>>(uint(v751)%64))
	v764 = v739 >> (uint(v749) % 64)
	v766 = v735&v764 ^ v736
	v768 = v738&v764 ^ v737
	v772 = v740 - int32(1)
	if v772 != 0 {
		v735 = v753
		v736 = v766
		v737 = v768
		v738 = v762
		v739 = v739 << (uint(v751) % 64)
		v740 = v772
		goto L67
	} else {
		goto L69
	}
L68:
	;
	__phi781 = v753
	__phi782 = v766
	__phi783 = v768
	__phi784 = v762
	__phi785 = v113
	__phi786 = int32(64)
	v781 = __phi781
	v782 = __phi782
	v783 = __phi783
	v784 = __phi784
	v785 = __phi785
	v786 = __phi786
	goto L70
L69:
	;
	goto L68
L70:
	;
	v795 = int64(63)
	v798 = v785 >> (uint(v795) % 64)
	v800 = v781&v798 ^ v782
	v802 = v784&v798 ^ v783
	v803 = int64(1)
	v818 = v786 - int32(1)
	if v818 != 0 {
		__phi781 = v784<<(uint(v795)%64) | int64(base.Ui64(v781)>>(uint(v803)%64))
		__phi782 = v800
		__phi783 = v802
		__phi784 = (int64(0)-v781&v803)&int64(-2233785415175766016) ^ int64(base.Ui64(v784)>>(uint(v803)%64))
		__phi785 = v785 << (uint(v803) % 64)
		__phi786 = v818
		v781 = __phi781
		v782 = __phi782
		v783 = __phi783
		v784 = __phi784
		v785 = __phi785
		v786 = __phi786
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v820 = v631 + int32(16)
	v822 = v629 - int32(1)
	if v822 != 0 {
		v629 = v822
		v631 = v820
		v636 = v800
		v637 = v802
		goto L65
	} else {
		goto L73
	}
L72:
	;
	goto L71
L73:
	;
	goto L66
L74:
	;
	v847 = int32(16) - v627
	if v847 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	base.MemoryFill(m, v627|v75, int32(0), v847)
	goto L77
L76:
	;
	goto L77
L77:
	;
	if v627 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	base.MemoryCopy(m, v75, v826, v627)
	goto L80
L79:
	;
	goto L80
L80:
	;
	v852 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 8)))
	v853 = int64(56)
	v855 = int64(65280)
	v857 = int64(40)
	v860 = int64(16711680)
	v862 = int64(24)
	v864 = int64(4278190080)
	v866 = int64(8)
	v889 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
	v927 = int64(0)
	v936 = v831 ^ (v852<<(uint(v853)%64) | v852&v855<<(uint(v857)%64) | (v852&v860<<(uint(v862)%64) | v852&v864<<(uint(v866)%64)) | (int64(base.Ui64(v852)>>(uint(v866)%64))&v864 | int64(base.Ui64(v852)>>(uint(v862)%64))&v860 | (int64(base.Ui64(v852)>>(uint(v857)%64))&v855 | int64(base.Ui64(v852)>>(uint(v853)%64)))))
	v937 = v927
	v938 = v927
	v939 = v832 ^ (v889<<(uint(v853)%64) | v889&v855<<(uint(v857)%64) | (v889&v860<<(uint(v862)%64) | v889&v864<<(uint(v866)%64)) | (int64(base.Ui64(v889)>>(uint(v866)%64))&v864 | int64(base.Ui64(v889)>>(uint(v862)%64))&v860 | (int64(base.Ui64(v889)>>(uint(v857)%64))&v855 | int64(base.Ui64(v889)>>(uint(v853)%64)))))
	v940 = v149
	v941 = int32(64)
	goto L81
L81:
	;
	v950 = int64(63)
	v952 = int64(1)
	v954 = v939<<(uint(v950)%64) | int64(base.Ui64(v936)>>(uint(v952)%64))
	v963 = (int64(0)-v936&v952)&int64(-2233785415175766016) ^ int64(base.Ui64(v939)>>(uint(v952)%64))
	v965 = v940 >> (uint(v950) % 64)
	v967 = v936&v965 ^ v937
	v969 = v939&v965 ^ v938
	v973 = v941 - int32(1)
	if v973 != 0 {
		v936 = v954
		v937 = v967
		v938 = v969
		v939 = v963
		v940 = v940 << (uint(v952) % 64)
		v941 = v973
		goto L81
	} else {
		goto L83
	}
L82:
	;
	__phi982 = v954
	__phi983 = v967
	__phi984 = v969
	__phi985 = v963
	__phi986 = v113
	__phi987 = int32(64)
	v982 = __phi982
	v983 = __phi983
	v984 = __phi984
	v985 = __phi985
	v986 = __phi986
	v987 = __phi987
	goto L84
L83:
	;
	goto L82
L84:
	;
	v996 = int64(63)
	v999 = v986 >> (uint(v996) % 64)
	v1001 = v982&v999 ^ v983
	v1003 = v985&v999 ^ v984
	v1004 = int64(1)
	v1019 = v987 - int32(1)
	if v1019 != 0 {
		__phi982 = v985<<(uint(v996)%64) | int64(base.Ui64(v982)>>(uint(v1004)%64))
		__phi983 = v1001
		__phi984 = v1003
		__phi985 = (int64(0)-v982&v1004)&int64(-2233785415175766016) ^ int64(base.Ui64(v985)>>(uint(v1004)%64))
		__phi986 = v986 << (uint(v1004) % 64)
		__phi987 = v1019
		v982 = __phi982
		v983 = __phi983
		v984 = __phi984
		v985 = __phi985
		v986 = __phi986
		v987 = __phi987
		goto L84
	} else {
		goto L86
	}
L85:
	;
	v1028 = v1001
	v1029 = v1003
	v1039 = v611
	goto L52
L86:
	;
	goto L85
L87:
	;
	v1045 = v1039
	goto L89
L88:
	;
	v1045 = v50
	goto L89
L89:
	;
	v1051 = int64(0)
	v1060 = v1051
	v1061 = v1028 ^ base.I64_extend_i32_u(l5)<<(uint(int64(3))%64)
	v1062 = base.I64_extend_i32_u(v1045)<<(uint(int64(3))%64) ^ v1029
	v1063 = v1051
	v1065 = int32(64)
	v1070 = v149
	goto L90
L90:
	;
	v1074 = int64(63)
	v1076 = int64(1)
	v1078 = v1062<<(uint(v1074)%64) | int64(base.Ui64(v1061)>>(uint(v1076)%64))
	v1087 = (int64(0)-v1061&v1076)&int64(-2233785415175766016) ^ int64(base.Ui64(v1062)>>(uint(v1076)%64))
	v1089 = v1070 >> (uint(v1074) % 64)
	v1091 = v1061&v1089 ^ v1063
	v1093 = v1062&v1089 ^ v1060
	v1097 = v1065 - int32(1)
	if v1097 != 0 {
		v1060 = v1093
		v1061 = v1078
		v1062 = v1087
		v1063 = v1091
		v1065 = v1097
		v1070 = v1070 << (uint(v1076) % 64)
		goto L90
	} else {
		goto L92
	}
L91:
	;
	__phi1106 = v1093
	__phi1107 = v1078
	__phi1108 = v1087
	__phi1109 = v1091
	__phi1111 = int32(64)
	__phi1115 = v113
	v1106 = __phi1106
	v1107 = __phi1107
	v1108 = __phi1108
	v1109 = __phi1109
	v1111 = __phi1111
	v1115 = __phi1115
	goto L93
L92:
	;
	goto L91
L93:
	;
	v1120 = int64(63)
	v1123 = v1115 >> (uint(v1120) % 64)
	v1125 = v1107&v1123 ^ v1109
	v1127 = v1108&v1123 ^ v1106
	v1128 = int64(1)
	v1143 = v1111 - int32(1)
	if v1143 != 0 {
		__phi1106 = v1127
		__phi1107 = v1108<<(uint(v1120)%64) | int64(base.Ui64(v1107)>>(uint(v1128)%64))
		__phi1108 = (int64(0)-v1107&v1128)&int64(-2233785415175766016) ^ int64(base.Ui64(v1108)>>(uint(v1128)%64))
		__phi1109 = v1125
		__phi1111 = v1143
		__phi1115 = v1115 << (uint(v1128) % 64)
		v1106 = __phi1106
		v1107 = __phi1107
		v1108 = __phi1108
		v1109 = __phi1109
		v1111 = __phi1111
		v1115 = __phi1115
		goto L93
	} else {
		goto L95
	}
L94:
	;
	v1144 = int64(56)
	v1146 = int64(65280)
	v1148 = int64(40)
	v1151 = int64(16711680)
	v1153 = int64(24)
	v1155 = int64(4278190080)
	v1157 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 24, 8))) = v1125<<(uint(v1144)%64) | v1125&v1146<<(uint(v1148)%64) | (v1125&v1151<<(uint(v1153)%64) | v1125&v1155<<(uint(v1157)%64)) | (int64(base.Ui64(v1125)>>(uint(v1157)%64))&v1155 | int64(base.Ui64(v1125)>>(uint(v1153)%64))&v1151 | (int64(base.Ui64(v1125)>>(uint(v1148)%64))&v1146 | int64(base.Ui64(v1125)>>(uint(v1144)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 8))) = v1127<<(uint(v1144)%64) | v1127&v1146<<(uint(v1148)%64) | (v1127&v1151<<(uint(v1153)%64) | v1127&v1155<<(uint(v1157)%64)) | (int64(base.Ui64(v1127)>>(uint(v1157)%64))&v1155 | int64(base.Ui64(v1127)>>(uint(v1153)%64))&v1151 | (int64(base.Ui64(v1127)>>(uint(v1148)%64))&v1146 | int64(base.Ui64(v1127)>>(uint(v1144)%64))))
	goto L96
L95:
	;
	goto L94
L96:
	;
	base.MemoryCopy(m, v22-int32(-64), v75+int32(16), int32(16))
	goto L17
L97:
	;
	v2432 = int32(-226)
	v2433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v2433) {
		v3911 = v2432
		goto L1
	} else {
		goto L178
	}
L98:
	;
	goto L97
L99:
	;
	v1268 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 8, 8)))
	v1269 = int64(56)
	v1271 = int64(65280)
	v1273 = int64(40)
	v1276 = int64(16711680)
	v1278 = int64(24)
	v1280 = int64(4278190080)
	v1282 = int64(8)
	v1303 = v1268<<(uint(v1269)%64) | v1268&v1271<<(uint(v1273)%64) | (v1268&v1276<<(uint(v1278)%64) | v1268&v1280<<(uint(v1282)%64)) | (int64(base.Ui64(v1268)>>(uint(v1282)%64))&v1280 | int64(base.Ui64(v1268)>>(uint(v1278)%64))&v1276 | (int64(base.Ui64(v1268)>>(uint(v1273)%64))&v1271 | int64(base.Ui64(v1268)>>(uint(v1269)%64))))
	v1304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 0, 8)))
	v1339 = v1304<<(uint(v1269)%64) | v1304&v1271<<(uint(v1273)%64) | (v1304&v1276<<(uint(v1278)%64) | v1304&v1280<<(uint(v1282)%64)) | (int64(base.Ui64(v1304)>>(uint(v1282)%64))&v1280 | int64(base.Ui64(v1304)>>(uint(v1278)%64))&v1276 | (int64(base.Ui64(v1304)>>(uint(v1273)%64))&v1271 | int64(base.Ui64(v1304)>>(uint(v1269)%64))))
	if l8 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	if l3 != 0 {
		goto L134
	} else {
		goto L135
	}
L101:
	;
	v1781 = v1249
	v1782 = int64(0)
	goto L100
L102:
	;
	goto L103
L103:
	;
	v1343 = int64(0)
	if l9 == int32(0) {
		v1781 = v1249
		v1782 = v1343
		goto L100
	} else {
		goto L104
	}
L104:
	;
	v1347 = l9 & int32(15)
	v1349 = int32(base.Ui32(l9) >> (uint(int32(4)) % 32))
	if v1349 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 16, 8))) = v1556
	if v1347 != 0 {
		goto L118
	} else {
		goto L119
	}
L106:
	;
	v1548 = l8
	v1555 = v1249
	v1556 = v1343
	goto L105
L107:
	;
	goto L108
L108:
	;
	v1353 = l8
	v1360 = v1249
	v1361 = v1343
	v1371 = v1349
	goto L109
L109:
	;
	v1373 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353)), 8, 8)))
	v1374 = int64(56)
	v1376 = int64(65280)
	v1378 = int64(40)
	v1381 = int64(16711680)
	v1383 = int64(24)
	v1385 = int64(4278190080)
	v1387 = int64(8)
	v1408 = v1373<<(uint(v1374)%64) | v1373&v1376<<(uint(v1378)%64) | (v1373&v1381<<(uint(v1383)%64) | v1373&v1385<<(uint(v1387)%64)) | (int64(base.Ui64(v1373)>>(uint(v1387)%64))&v1385 | int64(base.Ui64(v1373)>>(uint(v1383)%64))&v1381 | (int64(base.Ui64(v1373)>>(uint(v1378)%64))&v1376 | int64(base.Ui64(v1373)>>(uint(v1374)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 8, 8))) = v1408
	v1411 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353)), 0, 8)))
	v1446 = v1411<<(uint(v1374)%64) | v1411&v1376<<(uint(v1378)%64) | (v1411&v1381<<(uint(v1383)%64) | v1411&v1385<<(uint(v1387)%64)) | (int64(base.Ui64(v1411)>>(uint(v1387)%64))&v1385 | int64(base.Ui64(v1411)>>(uint(v1383)%64))&v1381 | (int64(base.Ui64(v1411)>>(uint(v1378)%64))&v1376 | int64(base.Ui64(v1411)>>(uint(v1374)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 0, 8))) = v1446
	v1450 = int64(0)
	v1459 = v1408 ^ v1360
	v1460 = v1450
	v1461 = v1450
	v1462 = v1446 ^ v1361
	v1463 = v1339
	v1464 = int32(64)
	goto L111
L110:
	;
	v1548 = v1544
	v1555 = v1524
	v1556 = v1526
	goto L105
L111:
	;
	v1473 = int64(63)
	v1475 = int64(1)
	v1477 = v1462<<(uint(v1473)%64) | int64(base.Ui64(v1459)>>(uint(v1475)%64))
	v1486 = (int64(0)-v1459&v1475)&int64(-2233785415175766016) ^ int64(base.Ui64(v1462)>>(uint(v1475)%64))
	v1488 = v1463 >> (uint(v1473) % 64)
	v1490 = v1459&v1488 ^ v1460
	v1492 = v1462&v1488 ^ v1461
	v1496 = v1464 - int32(1)
	if v1496 != 0 {
		v1459 = v1477
		v1460 = v1490
		v1461 = v1492
		v1462 = v1486
		v1463 = v1463 << (uint(v1475) % 64)
		v1464 = v1496
		goto L111
	} else {
		goto L113
	}
L112:
	;
	__phi1505 = v1477
	__phi1506 = v1490
	__phi1507 = v1492
	__phi1508 = v1486
	__phi1509 = v1303
	__phi1510 = int32(64)
	v1505 = __phi1505
	v1506 = __phi1506
	v1507 = __phi1507
	v1508 = __phi1508
	v1509 = __phi1509
	v1510 = __phi1510
	goto L114
L113:
	;
	goto L112
L114:
	;
	v1519 = int64(63)
	v1522 = v1509 >> (uint(v1519) % 64)
	v1524 = v1505&v1522 ^ v1506
	v1526 = v1508&v1522 ^ v1507
	v1527 = int64(1)
	v1542 = v1510 - int32(1)
	if v1542 != 0 {
		__phi1505 = v1508<<(uint(v1519)%64) | int64(base.Ui64(v1505)>>(uint(v1527)%64))
		__phi1506 = v1524
		__phi1507 = v1526
		__phi1508 = (int64(0)-v1505&v1527)&int64(-2233785415175766016) ^ int64(base.Ui64(v1508)>>(uint(v1527)%64))
		__phi1509 = v1509 << (uint(v1527) % 64)
		__phi1510 = v1542
		v1505 = __phi1505
		v1506 = __phi1506
		v1507 = __phi1507
		v1508 = __phi1508
		v1509 = __phi1509
		v1510 = __phi1510
		goto L114
	} else {
		goto L116
	}
L115:
	;
	v1544 = v1353 + int32(16)
	v1546 = v1371 - int32(1)
	if v1546 != 0 {
		v1353 = v1544
		v1360 = v1524
		v1361 = v1526
		v1371 = v1546
		goto L109
	} else {
		goto L117
	}
L116:
	;
	goto L115
L117:
	;
	goto L110
L118:
	;
	v1570 = int32(16) - v1347
	if v1570 != 0 {
		goto L121
	} else {
		goto L122
	}
L119:
	;
	v1752 = v1555
	v1753 = v1556
	goto L120
L120:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 28, 4))) = uint32(v1752)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 20, 4))) = uint32(v1753)
	v1767 = int64(32)
	v1768 = int64(base.Ui64(v1752) >> (uint(v1767) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 24, 4))) = uint32(v1768)
	v1771 = int64(base.Ui64(v1753) >> (uint(v1767) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 16, 4))) = uint32(v1771)
	v1781 = v1752
	v1782 = v1753
	goto L100
L121:
	;
	base.MemoryFill(m, v1265|v1347, int32(0), v1570)
	goto L123
L122:
	;
	goto L123
L123:
	;
	if v1347 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	base.MemoryCopy(m, v1265, v1548, v1347)
	goto L126
L125:
	;
	goto L126
L126:
	;
	v1575 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 8, 8)))
	v1576 = int64(56)
	v1578 = int64(65280)
	v1580 = int64(40)
	v1583 = int64(16711680)
	v1585 = int64(24)
	v1587 = int64(4278190080)
	v1589 = int64(8)
	v1612 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 0, 8)))
	v1650 = int64(0)
	v1659 = v1555 ^ (v1575<<(uint(v1576)%64) | v1575&v1578<<(uint(v1580)%64) | (v1575&v1583<<(uint(v1585)%64) | v1575&v1587<<(uint(v1589)%64)) | (int64(base.Ui64(v1575)>>(uint(v1589)%64))&v1587 | int64(base.Ui64(v1575)>>(uint(v1585)%64))&v1583 | (int64(base.Ui64(v1575)>>(uint(v1580)%64))&v1578 | int64(base.Ui64(v1575)>>(uint(v1576)%64)))))
	v1660 = v1650
	v1661 = v1650
	v1662 = v1556 ^ (v1612<<(uint(v1576)%64) | v1612&v1578<<(uint(v1580)%64) | (v1612&v1583<<(uint(v1585)%64) | v1612&v1587<<(uint(v1589)%64)) | (int64(base.Ui64(v1612)>>(uint(v1589)%64))&v1587 | int64(base.Ui64(v1612)>>(uint(v1585)%64))&v1583 | (int64(base.Ui64(v1612)>>(uint(v1580)%64))&v1578 | int64(base.Ui64(v1612)>>(uint(v1576)%64)))))
	v1663 = v1339
	v1664 = int32(64)
	goto L127
L127:
	;
	v1673 = int64(63)
	v1675 = int64(1)
	v1677 = v1662<<(uint(v1673)%64) | int64(base.Ui64(v1659)>>(uint(v1675)%64))
	v1686 = (int64(0)-v1659&v1675)&int64(-2233785415175766016) ^ int64(base.Ui64(v1662)>>(uint(v1675)%64))
	v1688 = v1663 >> (uint(v1673) % 64)
	v1690 = v1659&v1688 ^ v1660
	v1692 = v1662&v1688 ^ v1661
	v1696 = v1664 - int32(1)
	if v1696 != 0 {
		v1659 = v1677
		v1660 = v1690
		v1661 = v1692
		v1662 = v1686
		v1663 = v1663 << (uint(v1675) % 64)
		v1664 = v1696
		goto L127
	} else {
		goto L129
	}
L128:
	;
	__phi1705 = v1677
	__phi1706 = v1690
	__phi1707 = v1692
	__phi1708 = v1686
	__phi1709 = v1303
	__phi1710 = int32(64)
	v1705 = __phi1705
	v1706 = __phi1706
	v1707 = __phi1707
	v1708 = __phi1708
	v1709 = __phi1709
	v1710 = __phi1710
	goto L130
L129:
	;
	goto L128
L130:
	;
	v1719 = int64(63)
	v1722 = v1709 >> (uint(v1719) % 64)
	v1724 = v1705&v1722 ^ v1706
	v1726 = v1708&v1722 ^ v1707
	v1727 = int64(1)
	v1742 = v1710 - int32(1)
	if v1742 != 0 {
		__phi1705 = v1708<<(uint(v1719)%64) | int64(base.Ui64(v1705)>>(uint(v1727)%64))
		__phi1706 = v1724
		__phi1707 = v1726
		__phi1708 = (int64(0)-v1705&v1727)&int64(-2233785415175766016) ^ int64(base.Ui64(v1708)>>(uint(v1727)%64))
		__phi1709 = v1709 << (uint(v1727) % 64)
		__phi1710 = v1742
		v1705 = __phi1705
		v1706 = __phi1706
		v1707 = __phi1707
		v1708 = __phi1708
		v1709 = __phi1709
		v1710 = __phi1710
		goto L130
	} else {
		goto L132
	}
L131:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 16, 8))) = v1726
	v1752 = v1724
	v1753 = v1726
	goto L120
L132:
	;
	goto L131
L133:
	;
	if v2229 != 0 {
		goto L168
	} else {
		goto L169
	}
L134:
	;
	v1795 = l2
	goto L136
L135:
	;
	v1795 = int32(0)
	goto L136
L136:
	;
	if v1795 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v1798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 32, 4)))
	v2218 = v1781
	v2219 = v1782
	v2229 = v1798
	goto L133
L138:
	;
	goto L139
L139:
	;
	v1800 = int32(base.Ui32(l3) >> (uint(int32(4)) % 32))
	v1801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 32, 4)))
	if v1801 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v1802 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 20, 4))))
	v1803 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 16, 4))))
	v1804 = int64(32)
	v1806 = v1802 | v1803<<(uint(v1804)%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 16, 8))) = v1806
	v1808 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 28, 4))))
	v1809 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 24, 4))))
	v1812 = v1808 | v1809<<(uint(v1804)%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 24, 8))) = v1812
	v1814 = v1812
	v1815 = v1806
	goto L142
L141:
	;
	v1814 = v1781
	v1815 = v1782
	goto L142
L142:
	;
	v1817 = l3 & int32(15)
	if v1800 != 0 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v1819 = v1800
	v1821 = l2
	v1826 = v1814
	v1827 = v1815
	goto L146
L144:
	;
	v2016 = l2
	v2021 = v1814
	v2022 = v1815
	goto L145
L145:
	;
	if v1817 == int32(0) {
		v2218 = v2021
		v2219 = v2022
		v2229 = v1801
		goto L133
	} else {
		goto L155
	}
L146:
	;
	v1839 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1821)), 8, 8)))
	v1840 = int64(56)
	v1842 = int64(65280)
	v1844 = int64(40)
	v1847 = int64(16711680)
	v1849 = int64(24)
	v1851 = int64(4278190080)
	v1853 = int64(8)
	v1874 = v1839<<(uint(v1840)%64) | v1839&v1842<<(uint(v1844)%64) | (v1839&v1847<<(uint(v1849)%64) | v1839&v1851<<(uint(v1853)%64)) | (int64(base.Ui64(v1839)>>(uint(v1853)%64))&v1851 | int64(base.Ui64(v1839)>>(uint(v1849)%64))&v1847 | (int64(base.Ui64(v1839)>>(uint(v1844)%64))&v1842 | int64(base.Ui64(v1839)>>(uint(v1840)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 8, 8))) = v1874
	v1877 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1821)), 0, 8)))
	v1912 = v1877<<(uint(v1840)%64) | v1877&v1842<<(uint(v1844)%64) | (v1877&v1847<<(uint(v1849)%64) | v1877&v1851<<(uint(v1853)%64)) | (int64(base.Ui64(v1877)>>(uint(v1853)%64))&v1851 | int64(base.Ui64(v1877)>>(uint(v1849)%64))&v1847 | (int64(base.Ui64(v1877)>>(uint(v1844)%64))&v1842 | int64(base.Ui64(v1877)>>(uint(v1840)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 0, 8))) = v1912
	v1916 = int64(0)
	v1925 = v1874 ^ v1826
	v1926 = v1916
	v1927 = v1916
	v1928 = v1912 ^ v1827
	v1929 = v1339
	v1930 = int32(64)
	goto L148
L147:
	;
	v2016 = v2010
	v2021 = v1990
	v2022 = v1992
	goto L145
L148:
	;
	v1939 = int64(63)
	v1941 = int64(1)
	v1943 = v1928<<(uint(v1939)%64) | int64(base.Ui64(v1925)>>(uint(v1941)%64))
	v1952 = (int64(0)-v1925&v1941)&int64(-2233785415175766016) ^ int64(base.Ui64(v1928)>>(uint(v1941)%64))
	v1954 = v1929 >> (uint(v1939) % 64)
	v1956 = v1925&v1954 ^ v1926
	v1958 = v1928&v1954 ^ v1927
	v1962 = v1930 - int32(1)
	if v1962 != 0 {
		v1925 = v1943
		v1926 = v1956
		v1927 = v1958
		v1928 = v1952
		v1929 = v1929 << (uint(v1941) % 64)
		v1930 = v1962
		goto L148
	} else {
		goto L150
	}
L149:
	;
	__phi1971 = v1943
	__phi1972 = v1956
	__phi1973 = v1958
	__phi1974 = v1952
	__phi1975 = v1303
	__phi1976 = int32(64)
	v1971 = __phi1971
	v1972 = __phi1972
	v1973 = __phi1973
	v1974 = __phi1974
	v1975 = __phi1975
	v1976 = __phi1976
	goto L151
L150:
	;
	goto L149
L151:
	;
	v1985 = int64(63)
	v1988 = v1975 >> (uint(v1985) % 64)
	v1990 = v1971&v1988 ^ v1972
	v1992 = v1974&v1988 ^ v1973
	v1993 = int64(1)
	v2008 = v1976 - int32(1)
	if v2008 != 0 {
		__phi1971 = v1974<<(uint(v1985)%64) | int64(base.Ui64(v1971)>>(uint(v1993)%64))
		__phi1972 = v1990
		__phi1973 = v1992
		__phi1974 = (int64(0)-v1971&v1993)&int64(-2233785415175766016) ^ int64(base.Ui64(v1974)>>(uint(v1993)%64))
		__phi1975 = v1975 << (uint(v1993) % 64)
		__phi1976 = v2008
		v1971 = __phi1971
		v1972 = __phi1972
		v1973 = __phi1973
		v1974 = __phi1974
		v1975 = __phi1975
		v1976 = __phi1976
		goto L151
	} else {
		goto L153
	}
L152:
	;
	v2010 = v1821 + int32(16)
	v2012 = v1819 - int32(1)
	if v2012 != 0 {
		v1819 = v2012
		v1821 = v2010
		v1826 = v1990
		v1827 = v1992
		goto L146
	} else {
		goto L154
	}
L153:
	;
	goto L152
L154:
	;
	goto L147
L155:
	;
	v2037 = int32(16) - v1817
	if v2037 != 0 {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	base.MemoryFill(m, v1817|v1265, int32(0), v2037)
	goto L158
L157:
	;
	goto L158
L158:
	;
	if v1817 != 0 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	base.MemoryCopy(m, v1265, v2016, v1817)
	goto L161
L160:
	;
	goto L161
L161:
	;
	v2042 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 8, 8)))
	v2043 = int64(56)
	v2045 = int64(65280)
	v2047 = int64(40)
	v2050 = int64(16711680)
	v2052 = int64(24)
	v2054 = int64(4278190080)
	v2056 = int64(8)
	v2079 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 0, 8)))
	v2117 = int64(0)
	v2126 = v2021 ^ (v2042<<(uint(v2043)%64) | v2042&v2045<<(uint(v2047)%64) | (v2042&v2050<<(uint(v2052)%64) | v2042&v2054<<(uint(v2056)%64)) | (int64(base.Ui64(v2042)>>(uint(v2056)%64))&v2054 | int64(base.Ui64(v2042)>>(uint(v2052)%64))&v2050 | (int64(base.Ui64(v2042)>>(uint(v2047)%64))&v2045 | int64(base.Ui64(v2042)>>(uint(v2043)%64)))))
	v2127 = v2117
	v2128 = v2117
	v2129 = v2022 ^ (v2079<<(uint(v2043)%64) | v2079&v2045<<(uint(v2047)%64) | (v2079&v2050<<(uint(v2052)%64) | v2079&v2054<<(uint(v2056)%64)) | (int64(base.Ui64(v2079)>>(uint(v2056)%64))&v2054 | int64(base.Ui64(v2079)>>(uint(v2052)%64))&v2050 | (int64(base.Ui64(v2079)>>(uint(v2047)%64))&v2045 | int64(base.Ui64(v2079)>>(uint(v2043)%64)))))
	v2130 = v1339
	v2131 = int32(64)
	goto L162
L162:
	;
	v2140 = int64(63)
	v2142 = int64(1)
	v2144 = v2129<<(uint(v2140)%64) | int64(base.Ui64(v2126)>>(uint(v2142)%64))
	v2153 = (int64(0)-v2126&v2142)&int64(-2233785415175766016) ^ int64(base.Ui64(v2129)>>(uint(v2142)%64))
	v2155 = v2130 >> (uint(v2140) % 64)
	v2157 = v2126&v2155 ^ v2127
	v2159 = v2129&v2155 ^ v2128
	v2163 = v2131 - int32(1)
	if v2163 != 0 {
		v2126 = v2144
		v2127 = v2157
		v2128 = v2159
		v2129 = v2153
		v2130 = v2130 << (uint(v2142) % 64)
		v2131 = v2163
		goto L162
	} else {
		goto L164
	}
L163:
	;
	__phi2172 = v2144
	__phi2173 = v2157
	__phi2174 = v2159
	__phi2175 = v2153
	__phi2176 = v1303
	__phi2177 = int32(64)
	v2172 = __phi2172
	v2173 = __phi2173
	v2174 = __phi2174
	v2175 = __phi2175
	v2176 = __phi2176
	v2177 = __phi2177
	goto L165
L164:
	;
	goto L163
L165:
	;
	v2186 = int64(63)
	v2189 = v2176 >> (uint(v2186) % 64)
	v2191 = v2172&v2189 ^ v2173
	v2193 = v2175&v2189 ^ v2174
	v2194 = int64(1)
	v2209 = v2177 - int32(1)
	if v2209 != 0 {
		__phi2172 = v2175<<(uint(v2186)%64) | int64(base.Ui64(v2172)>>(uint(v2194)%64))
		__phi2173 = v2191
		__phi2174 = v2193
		__phi2175 = (int64(0)-v2172&v2194)&int64(-2233785415175766016) ^ int64(base.Ui64(v2175)>>(uint(v2194)%64))
		__phi2176 = v2176 << (uint(v2194) % 64)
		__phi2177 = v2209
		v2172 = __phi2172
		v2173 = __phi2173
		v2174 = __phi2174
		v2175 = __phi2175
		v2176 = __phi2176
		v2177 = __phi2177
		goto L165
	} else {
		goto L167
	}
L166:
	;
	v2218 = v2191
	v2219 = v2193
	v2229 = v1801
	goto L133
L167:
	;
	goto L166
L168:
	;
	v2235 = v2229
	goto L170
L169:
	;
	v2235 = l9
	goto L170
L170:
	;
	v2241 = int64(0)
	v2250 = v2241
	v2251 = v2218 ^ base.I64_extend_i32_u(l3)<<(uint(int64(3))%64)
	v2252 = base.I64_extend_i32_u(v2235)<<(uint(int64(3))%64) ^ v2219
	v2253 = v2241
	v2255 = int32(64)
	v2260 = v1339
	goto L171
L171:
	;
	v2264 = int64(63)
	v2266 = int64(1)
	v2268 = v2252<<(uint(v2264)%64) | int64(base.Ui64(v2251)>>(uint(v2266)%64))
	v2277 = (int64(0)-v2251&v2266)&int64(-2233785415175766016) ^ int64(base.Ui64(v2252)>>(uint(v2266)%64))
	v2279 = v2260 >> (uint(v2264) % 64)
	v2281 = v2251&v2279 ^ v2253
	v2283 = v2252&v2279 ^ v2250
	v2287 = v2255 - int32(1)
	if v2287 != 0 {
		v2250 = v2283
		v2251 = v2268
		v2252 = v2277
		v2253 = v2281
		v2255 = v2287
		v2260 = v2260 << (uint(v2266) % 64)
		goto L171
	} else {
		goto L173
	}
L172:
	;
	__phi2296 = v2283
	__phi2297 = v2268
	__phi2298 = v2277
	__phi2299 = v2281
	__phi2301 = int32(64)
	__phi2305 = v1303
	v2296 = __phi2296
	v2297 = __phi2297
	v2298 = __phi2298
	v2299 = __phi2299
	v2301 = __phi2301
	v2305 = __phi2305
	goto L174
L173:
	;
	goto L172
L174:
	;
	v2310 = int64(63)
	v2313 = v2305 >> (uint(v2310) % 64)
	v2315 = v2297&v2313 ^ v2299
	v2317 = v2298&v2313 ^ v2296
	v2318 = int64(1)
	v2333 = v2301 - int32(1)
	if v2333 != 0 {
		__phi2296 = v2317
		__phi2297 = v2298<<(uint(v2310)%64) | int64(base.Ui64(v2297)>>(uint(v2318)%64))
		__phi2298 = (int64(0)-v2297&v2318)&int64(-2233785415175766016) ^ int64(base.Ui64(v2298)>>(uint(v2318)%64))
		__phi2299 = v2315
		__phi2301 = v2333
		__phi2305 = v2305 << (uint(v2318) % 64)
		v2296 = __phi2296
		v2297 = __phi2297
		v2298 = __phi2298
		v2299 = __phi2299
		v2301 = __phi2301
		v2305 = __phi2305
		goto L174
	} else {
		goto L176
	}
L175:
	;
	v2334 = int64(56)
	v2336 = int64(65280)
	v2338 = int64(40)
	v2341 = int64(16711680)
	v2343 = int64(24)
	v2345 = int64(4278190080)
	v2347 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 24, 8))) = v2315<<(uint(v2334)%64) | v2315&v2336<<(uint(v2338)%64) | (v2315&v2341<<(uint(v2343)%64) | v2315&v2345<<(uint(v2347)%64)) | (int64(base.Ui64(v2315)>>(uint(v2347)%64))&v2345 | int64(base.Ui64(v2315)>>(uint(v2343)%64))&v2341 | (int64(base.Ui64(v2315)>>(uint(v2338)%64))&v2336 | int64(base.Ui64(v2315)>>(uint(v2334)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 16, 8))) = v2317<<(uint(v2334)%64) | v2317&v2336<<(uint(v2338)%64) | (v2317&v2341<<(uint(v2343)%64) | v2317&v2345<<(uint(v2347)%64)) | (int64(base.Ui64(v2317)>>(uint(v2347)%64))&v2345 | int64(base.Ui64(v2317)>>(uint(v2343)%64))&v2341 | (int64(base.Ui64(v2317)>>(uint(v2338)%64))&v2336 | int64(base.Ui64(v2317)>>(uint(v2334)%64))))
	goto L177
L176:
	;
	goto L175
L177:
	;
	base.MemoryCopy(m, v22+v1246, v1265+int32(16), int32(16))
	goto L98
L178:
	;
	v2437 = int32(base.Ui32(v2433) >> (uint(int32(1)) % 32))
	if v2437 == int32(0) {
		v3911 = v2432
		goto L1
	} else {
		goto L179
	}
L179:
	;
	v2442 = int32(16)
	F_AesEncrypt_C(m, l0, v22-int32(-64), v22+v2442, v2437, int32(18998072))
	mBase = m.M
	v2446 = int32(32)
	base.Simd_p_fx233(m, v22)
	if l1 == int32(0) {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = l9
	goto L182
L181:
	;
	goto L182
L182:
	;
	v2459 = int32(base.Ui32(l3) >> (uint(int32(4)) % 32))
	if v2459 != 0 {
		goto L191
	} else {
		goto L192
	}
L183:
	;
	v3372 = l3 & int32(15)
	if v3372 == int32(0) {
		goto L294
	} else {
		goto L295
	}
L184:
	;
	v3354 = l2 + v2527
	v3357 = v2523
	goto L183
L185:
	;
	v3308 = v3289
	v3313 = v3294
	goto L291
L186:
	;
	v3289 = l1
	v3294 = l2
	goto L185
L187:
	;
	if v3107 == int32(0) {
		goto L184
	} else {
		goto L272
	}
L188:
	;
	if base.Ui32(v2945) < base.Ui32(int32(4)) {
		goto L252
	} else {
		goto L253
	}
L189:
	;
	v2944 = l1
	v2945 = v2527
	v2946 = l2
	goto L188
L190:
	;
	v2713 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 76, 1))))
	v2714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 77, 1))))
	v2715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 78, 1))))
	v2716 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 79, 1))))
	v2725 = v2716
	v2726 = v2459
	v2728 = v2715
	v2729 = v11
	v2730 = v2713
	v2731 = v2714
	goto L238
L191:
	;
	v2460 = base.B2i32(l1 != l2)
	goto L193
L192:
	;
	v2460 = int32(0)
	goto L193
L193:
	;
	if v2460 == int32(0) {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	if v2459 != 0 {
		goto L190
	} else {
		goto L197
	}
L195:
	;
	goto L196
L196:
	;
	v2463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 76, 1))))
	v2464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 77, 1))))
	v2465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 78, 1))))
	v2466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 79, 1))))
	v2471 = v2466
	v2472 = l1
	v2475 = v2465
	v2476 = v2459
	v2478 = v2463
	v2479 = v2464
	goto L198
L197:
	;
	v3354 = l2
	v3357 = l1
	goto L183
L198:
	;
	v2486 = int32(255)
	v2489 = v2471&v2486 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 79, 1))) = uint8(v2489)
	if v2489&v2486 == v2489 {
		v2515 = v2475
		v2516 = v2478
		v2517 = v2479
		goto L200
	} else {
		goto L201
	}
L199:
	;
	v2527 = l3 & int32(-16)
	if l1 == int32(0) {
		goto L205
	} else {
		goto L206
	}
L200:
	;
	base.Simd_p_fx234(m, v22, v2472)
	v2523 = v2472 + int32(16)
	v2525 = v2476 - int32(1)
	if v2525 != 0 {
		v2471 = v2489
		v2472 = v2523
		v2475 = v2515
		v2476 = v2525
		v2478 = v2516
		v2479 = v2517
		goto L198
	} else {
		goto L204
	}
L201:
	;
	v2494 = int32(255)
	v2497 = v2475&v2494 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 78, 1))) = uint8(v2497)
	if v2497&v2494 == v2497 {
		v2515 = v2497
		v2516 = v2478
		v2517 = v2479
		goto L200
	} else {
		goto L202
	}
L202:
	;
	v2502 = int32(255)
	v2505 = v2479&v2502 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 77, 1))) = uint8(v2505)
	v2507 = int32(0)
	if v2505&v2502 == v2505 {
		v2515 = v2507
		v2516 = v2478
		v2517 = v2505
		goto L200
	} else {
		goto L203
	}
L203:
	;
	v2512 = v2478 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 76, 1))) = uint8(v2512)
	v2515 = v2507
	v2516 = v2512
	v2517 = int32(0)
	goto L200
L204:
	;
	goto L199
L205:
	;
	if (l1|l2)&int32(3) == int32(0) {
		goto L211
	} else {
		goto L212
	}
L206:
	;
	v2530 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4))) = v2530
	if v2527 == v2530 {
		goto L205
	} else {
		goto L207
	}
L207:
	;
	v2539 = v2530
	goto L208
L208:
	;
	v2554 = l1 + v2539
	v2555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	F_AesEncrypt_C(m, l0, v2554, v2554, int32(base.Ui32(v2555)>>(uint(int32(1))%32)), v22+int32(48))
	mBase = m.M
	v2562 = v2539 + int32(16)
	if base.Ui32(v2562) < base.Ui32(v2527) {
		v2539 = v2562
		goto L208
	} else {
		goto L210
	}
L209:
	;
	goto L205
L210:
	;
	goto L209
L211:
	;
	if v2527 == int32(0) {
		goto L184
	} else {
		goto L214
	}
L212:
	;
	goto L213
L213:
	;
	if (l1^l2)&int32(3) != 0 {
		goto L224
	} else {
		goto L225
	}
L214:
	;
	v2592 = l2 + v2527
	v2594 = l2 + int32(4)
	if base.Ui32(v2594) < base.Ui32(v2592) {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v2596 = v2592
	goto L217
L216:
	;
	v2596 = v2594
	goto L217
L217:
	;
	v2597 = l2 ^ int32(-1) + v2596
	if base.Ui32(v2597) < base.Ui32(int32(76)) {
		goto L186
	} else {
		goto L218
	}
L218:
	;
	v2603 = v2597&int32(-4) + int32(4)
	if base.B2i32(base.Ui32(l1) < base.Ui32(l2+v2603))&base.B2i32(base.Ui32(l2) < base.Ui32(l1+v2603)) != 0 {
		goto L186
	} else {
		goto L219
	}
L219:
	;
	v2609 = int32(2)
	v2612 = int32(base.Ui32(v2597)>>(uint(v2609)%32)) + int32(1)
	v2614 = v2612 & int32(2147483644)
	v2616 = v2614 << (uint(v2609) % 32)
	v2620 = l1
	v2630 = l2
	v2633 = v2614
	goto L220
L220:
	;
	v2638 = int32(0)
	base.Simd_p_fx40(m, v2620, v2630)
	v2645 = int32(16)
	v2650 = v2633 - int32(4)
	if v2650 != 0 {
		v2620 = v2620 + v2645
		v2630 = v2630 + v2645
		v2633 = v2650
		goto L220
	} else {
		goto L222
	}
L221:
	;
	if v2614 == v2612 {
		goto L184
	} else {
		goto L223
	}
L222:
	;
	goto L221
L223:
	;
	v3289 = l1 + v2616
	v3294 = l2 + v2616
	goto L185
L224:
	;
	v3089 = l1
	v3096 = l2
	v3107 = v2527
	goto L187
L225:
	;
	goto L226
L226:
	;
	if l1&int32(3) == int32(0) {
		goto L189
	} else {
		goto L227
	}
L227:
	;
	if v2527 == int32(0) {
		goto L189
	} else {
		goto L228
	}
L228:
	;
	v2661 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v2662 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v2663 = v2661 ^ v2662
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v2663)
	v2666 = l1 + int32(1)
	if v2666&int32(3) == int32(0) {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v2671 = int32(1)
	v2944 = v2666
	v2945 = v2527 - v2671
	v2946 = l2 + v2671
	goto L188
L230:
	;
	goto L231
L231:
	;
	v2675 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v2676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v2677 = v2675 ^ v2676
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v2677)
	v2680 = l1 + int32(2)
	if v2680&int32(3) == int32(0) {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v2685 = int32(2)
	v2944 = v2680
	v2945 = v2527 - v2685
	v2946 = l2 + v2685
	goto L188
L233:
	;
	goto L234
L234:
	;
	v2689 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v2690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	v2691 = v2689 ^ v2690
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v2691)
	v2693 = int32(3)
	v2694 = l1 + v2693
	if v2694&v2693 == int32(0) {
		goto L235
	} else {
		goto L236
	}
L235:
	;
	v2699 = int32(3)
	v2944 = v2694
	v2945 = v2527 - v2699
	v2946 = l2 + v2699
	goto L188
L236:
	;
	goto L237
L237:
	;
	v2703 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	v2704 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	v2705 = v2703 ^ v2704
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v2705)
	v2707 = int32(4)
	v2944 = l1 + v2707
	v2945 = v2527 - v2707
	v2946 = l2 + v2707
	goto L188
L238:
	;
	v2736 = int32(255)
	v2739 = v2725&v2736 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 79, 1))) = uint8(v2739)
	if v2739&v2736 == v2739 {
		v2765 = v2728
		v2766 = v2730
		v2767 = v2731
		goto L240
	} else {
		goto L241
	}
L239:
	;
	v3354 = l2 + v2939
	v3357 = l1 + v2939
	goto L183
L240:
	;
	v2768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v2768) {
		v3911 = v2432
		goto L1
	} else {
		goto L244
	}
L241:
	;
	v2744 = int32(255)
	v2747 = v2728&v2744 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 78, 1))) = uint8(v2747)
	if v2747&v2744 == v2747 {
		v2765 = v2747
		v2766 = v2730
		v2767 = v2731
		goto L240
	} else {
		goto L242
	}
L242:
	;
	v2752 = int32(255)
	v2755 = v2731&v2752 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 77, 1))) = uint8(v2755)
	v2757 = int32(0)
	if v2755&v2752 == v2755 {
		v2765 = v2757
		v2766 = v2730
		v2767 = v2755
		goto L240
	} else {
		goto L243
	}
L243:
	;
	v2762 = v2730 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 76, 1))) = uint8(v2762)
	v2765 = v2757
	v2766 = v2762
	v2767 = int32(0)
	goto L240
L244:
	;
	v2772 = int32(base.Ui32(v2768) >> (uint(int32(1)) % 32))
	if v2772 == int32(0) {
		v3911 = v2432
		goto L1
	} else {
		goto L245
	}
L245:
	;
	F_AesEncrypt_C(m, l0, v22-int32(-64), v22+int32(48), v2772, int32(18998072))
	mBase = m.M
	v2781 = l2 + v2729
	v2782 = l1 + v2729
	if (v2781|v2782)&int32(3) != 0 {
		goto L247
	} else {
		goto L248
	}
L246:
	;
	v2939 = v2729 + int32(16)
	v2941 = v2726 - int32(1)
	if v2941 != 0 {
		v2725 = v2739
		v2726 = v2941
		v2728 = v2765
		v2729 = v2939
		v2730 = v2766
		v2731 = v2767
		goto L238
	} else {
		goto L250
	}
L247:
	;
	v2786 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781)), 0, 1))))
	v2787 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 1))))
	v2788 = v2786 ^ v2787
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782)), 0, 1))) = uint8(v2788)
	v2790 = int32(1)
	v2794 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2790)), 0, 1))))
	v2795 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 49, 1))))
	v2796 = v2794 ^ v2795
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2790)), 0, 1))) = uint8(v2796)
	v2798 = int32(2)
	v2802 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2798)), 0, 1))))
	v2803 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 50, 1))))
	v2804 = v2802 ^ v2803
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2798)), 0, 1))) = uint8(v2804)
	v2806 = int32(3)
	v2810 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2806)), 0, 1))))
	v2811 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 51, 1))))
	v2812 = v2810 ^ v2811
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2806)), 0, 1))) = uint8(v2812)
	v2814 = int32(4)
	v2818 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2814)), 0, 1))))
	v2819 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 1))))
	v2820 = v2818 ^ v2819
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2814)), 0, 1))) = uint8(v2820)
	v2822 = int32(5)
	v2826 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2822)), 0, 1))))
	v2827 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 53, 1))))
	v2828 = v2826 ^ v2827
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2822)), 0, 1))) = uint8(v2828)
	v2830 = int32(6)
	v2834 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2830)), 0, 1))))
	v2835 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 54, 1))))
	v2836 = v2834 ^ v2835
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2830)), 0, 1))) = uint8(v2836)
	v2838 = int32(7)
	v2842 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2838)), 0, 1))))
	v2843 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 55, 1))))
	v2844 = v2842 ^ v2843
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2838)), 0, 1))) = uint8(v2844)
	v2846 = int32(8)
	v2850 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2846)), 0, 1))))
	v2851 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 1))))
	v2852 = v2850 ^ v2851
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2846)), 0, 1))) = uint8(v2852)
	v2854 = int32(9)
	v2858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2854)), 0, 1))))
	v2859 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 57, 1))))
	v2860 = v2858 ^ v2859
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2854)), 0, 1))) = uint8(v2860)
	v2862 = int32(10)
	v2866 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2862)), 0, 1))))
	v2867 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 58, 1))))
	v2868 = v2866 ^ v2867
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2862)), 0, 1))) = uint8(v2868)
	v2870 = int32(11)
	v2874 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2870)), 0, 1))))
	v2875 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 59, 1))))
	v2876 = v2874 ^ v2875
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2870)), 0, 1))) = uint8(v2876)
	v2878 = int32(12)
	v2882 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2878)), 0, 1))))
	v2883 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 1))))
	v2884 = v2882 ^ v2883
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2878)), 0, 1))) = uint8(v2884)
	v2886 = int32(13)
	v2890 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2886)), 0, 1))))
	v2891 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 61, 1))))
	v2892 = v2890 ^ v2891
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2886)), 0, 1))) = uint8(v2892)
	v2894 = int32(14)
	v2898 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2894)), 0, 1))))
	v2899 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 62, 1))))
	v2900 = v2898 ^ v2899
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2894)), 0, 1))) = uint8(v2900)
	v2902 = int32(15)
	v2906 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2902)), 0, 1))))
	v2907 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 63, 1))))
	v2908 = v2906 ^ v2907
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2902)), 0, 1))) = uint8(v2908)
	goto L246
L248:
	;
	goto L249
L249:
	;
	v2910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781)), 0, 4)))
	v2911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782)), 0, 4))) = v2910 ^ v2911
	v2914 = int32(4)
	v2918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2914)), 0, 4)))
	v2919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2914)), 0, 4))) = v2918 ^ v2919
	v2922 = int32(8)
	v2926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2922)), 0, 4)))
	v2927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2922)), 0, 4))) = v2926 ^ v2927
	v2930 = int32(12)
	v2934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2781+v2930)), 0, 4)))
	v2935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2782+v2930)), 0, 4))) = v2934 ^ v2935
	goto L246
L250:
	;
	goto L239
L251:
	;
	v3089 = v3068
	v3096 = v3075
	v3107 = v2945 & int32(3)
	goto L187
L252:
	;
	v3068 = v2944
	v3075 = v2946
	goto L251
L253:
	;
	goto L254
L254:
	;
	v2951 = v2946 + v2945&int32(-4)
	v2953 = v2946 + int32(4)
	if base.Ui32(v2953) < base.Ui32(v2951) {
		goto L257
	} else {
		goto L258
	}
L255:
	;
	v3040 = v3021
	v3047 = v3028
	goto L269
L256:
	;
	v3021 = v2944
	v3028 = v2946
	goto L255
L257:
	;
	v2955 = v2951
	goto L259
L258:
	;
	v2955 = v2953
	goto L259
L259:
	;
	v2957 = v2946 ^ int32(-1)
	v2958 = v2955 + v2957
	if base.Ui32(v2958) < base.Ui32(int32(76)) {
		goto L256
	} else {
		goto L260
	}
L260:
	;
	v2962 = v2946 + int32(4)
	if base.Ui32(v2962) < base.Ui32(v2951) {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	v2964 = v2951
	goto L263
L262:
	;
	v2964 = v2962
	goto L263
L263:
	;
	v2969 = (v2964+v2957)&int32(-4) + int32(4)
	if base.B2i32(base.Ui32(v2944) < base.Ui32(v2946+v2969))&base.B2i32(base.Ui32(v2946) < base.Ui32(v2969+v2944)) != 0 {
		goto L256
	} else {
		goto L264
	}
L264:
	;
	v2975 = int32(2)
	v2978 = int32(base.Ui32(v2958)>>(uint(v2975)%32)) + int32(1)
	v2980 = v2978 & int32(2147483644)
	v2982 = v2980 << (uint(v2975) % 32)
	v2983 = v2946 + v2982
	v2984 = v2982 + v2944
	v2989 = v2944
	v2994 = v2946
	v2999 = v2980
	goto L265
L265:
	;
	v3004 = int32(0)
	base.Simd_p_fx40(m, v2989, v2994)
	v3011 = int32(16)
	v3016 = v2999 - int32(4)
	if v3016 != 0 {
		v2989 = v2989 + v3011
		v2994 = v2994 + v3011
		v2999 = v3016
		goto L265
	} else {
		goto L267
	}
L266:
	;
	if v2980 == v2978 {
		v3068 = v2984
		v3075 = v2983
		goto L251
	} else {
		goto L268
	}
L267:
	;
	goto L266
L268:
	;
	v3021 = v2984
	v3028 = v2983
	goto L255
L269:
	;
	v3058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3040)), 0, 4)))
	v3059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3047)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3040)), 0, 4))) = v3058 ^ v3059
	v3062 = int32(4)
	v3063 = v3040 + v3062
	v3065 = v3047 + v3062
	if base.Ui32(v3065) < base.Ui32(v2951) {
		v3040 = v3063
		v3047 = v3065
		goto L269
	} else {
		goto L271
	}
L270:
	;
	v3068 = v3063
	v3075 = v3065
	goto L251
L271:
	;
	goto L270
L272:
	;
	if base.Ui32(v3107) < base.Ui32(int32(16)) {
		goto L274
	} else {
		goto L275
	}
L273:
	;
	v3178 = v3167 & int32(3)
	if v3178 != 0 {
		goto L281
	} else {
		goto L282
	}
L274:
	;
	v3160 = v3089
	v3165 = v3096
	v3167 = v3107
	goto L273
L275:
	;
	if base.B2i32(base.Ui32(v3096) < base.Ui32(v3089+v3107))&base.B2i32(base.Ui32(v3089) < base.Ui32(v3096+v3107)) != 0 {
		goto L274
	} else {
		goto L276
	}
L276:
	;
	v3120 = v3107 & int32(-16)
	v3124 = v3089
	v3131 = v3096
	v3137 = v3120
	goto L277
L277:
	;
	v3142 = int32(0)
	base.Simd_p_fx40(m, v3124, v3131)
	v3149 = int32(16)
	v3154 = v3137 - v3149
	if v3154 != 0 {
		v3124 = v3124 + v3149
		v3131 = v3131 + v3149
		v3137 = v3154
		goto L277
	} else {
		goto L279
	}
L278:
	;
	if v3107 == v3120 {
		goto L184
	} else {
		goto L280
	}
L279:
	;
	goto L278
L280:
	;
	v3160 = v3089 + v3120
	v3165 = v3096 + v3120
	v3167 = v3107 & int32(3)
	goto L273
L281:
	;
	v3182 = v3178
	v3185 = v3160
	v3190 = v3165
	goto L284
L282:
	;
	v3214 = v3160
	v3219 = v3165
	v3221 = v3167
	goto L283
L283:
	;
	if base.Ui32(v3167-int32(1)) < base.Ui32(int32(3)) {
		goto L184
	} else {
		goto L287
	}
L284:
	;
	v3200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3185)), 0, 1))))
	v3201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3190)), 0, 1))))
	v3202 = v3200 ^ v3201
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3185)), 0, 1))) = uint8(v3202)
	v3204 = int32(1)
	v3205 = v3185 + v3204
	v3207 = v3190 + v3204
	v3209 = v3182 - v3204
	if v3209 != 0 {
		v3182 = v3209
		v3185 = v3205
		v3190 = v3207
		goto L284
	} else {
		goto L286
	}
L285:
	;
	v3214 = v3205
	v3219 = v3207
	v3221 = v3167 & int32(-4)
	goto L283
L286:
	;
	goto L285
L287:
	;
	v3235 = v3214
	v3240 = v3219
	v3242 = v3221
	goto L288
L288:
	;
	v3250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3235)), 0, 1))))
	v3251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3240)), 0, 1))))
	v3252 = v3250 ^ v3251
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3235)), 0, 1))) = uint8(v3252)
	v3254 = int32(1)
	v3255 = v3235 + v3254
	v3256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3255)), 0, 1))))
	v3259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3240+v3254)), 0, 1))))
	v3260 = v3256 ^ v3259
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3255)), 0, 1))) = uint8(v3260)
	v3262 = int32(2)
	v3263 = v3235 + v3262
	v3264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3263)), 0, 1))))
	v3267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3240+v3262)), 0, 1))))
	v3268 = v3264 ^ v3267
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3263)), 0, 1))) = uint8(v3268)
	v3270 = int32(3)
	v3271 = v3235 + v3270
	v3272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3271)), 0, 1))))
	v3275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3240+v3270)), 0, 1))))
	v3276 = v3272 ^ v3275
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3271)), 0, 1))) = uint8(v3276)
	v3278 = int32(4)
	v3283 = v3242 - v3278
	if v3283 != 0 {
		v3235 = v3235 + v3278
		v3240 = v3240 + v3278
		v3242 = v3283
		goto L288
	} else {
		goto L290
	}
L289:
	;
	goto L184
L290:
	;
	goto L289
L291:
	;
	v3323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3308)), 0, 4)))
	v3324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3313)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3308)), 0, 4))) = v3323 ^ v3324
	v3327 = int32(4)
	v3330 = v3313 + v3327
	if base.Ui32(v3330) < base.Ui32(v2592) {
		v3308 = v3308 + v3327
		v3313 = v3330
		goto L291
	} else {
		goto L293
	}
L292:
	;
	goto L184
L293:
	;
	goto L292
L294:
	;
	v3763 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(l7) {
		goto L348
	} else {
		goto L349
	}
L295:
	;
	v3375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 79, 1))))
	v3377 = v3375 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 79, 1))) = uint8(v3377)
	if v3377&int32(255) == v3377 {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	v3401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v3401) {
		v3911 = v2432
		goto L1
	} else {
		goto L300
	}
L297:
	;
	v3382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 78, 1))))
	v3384 = v3382 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 78, 1))) = uint8(v3384)
	if v3384&int32(255) == v3384 {
		goto L296
	} else {
		goto L298
	}
L298:
	;
	v3389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 77, 1))))
	v3391 = v3389 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 77, 1))) = uint8(v3391)
	if v3391&int32(255) == v3391 {
		goto L296
	} else {
		goto L299
	}
L299:
	;
	v3396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 76, 1))))
	v3398 = v3396 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 76, 1))) = uint8(v3398)
	goto L296
L300:
	;
	v3405 = int32(base.Ui32(v3401) >> (uint(int32(1)) % 32))
	if v3405 == int32(0) {
		v3911 = v2432
		goto L1
	} else {
		goto L301
	}
L301:
	;
	v3411 = v22 + int32(48)
	F_AesEncrypt_C(m, l0, v22-int32(-64), v3411, v3405, int32(18998072))
	mBase = m.M
	if v3354&int32(3) != 0 {
		goto L304
	} else {
		goto L305
	}
L302:
	;
	if v3372 == int32(0) {
		goto L294
	} else {
		goto L346
	}
L303:
	;
	if base.Ui32(v3579) < base.Ui32(int32(8)) {
		v3607 = v3570
		v3609 = v3574
		v3610 = v3579
		goto L332
	} else {
		goto L333
	}
L304:
	;
	v3570 = v3354
	v3574 = v3411
	v3579 = v3372
	goto L303
L305:
	;
	goto L306
L306:
	;
	if base.Ui32(v3372) < base.Ui32(int32(4)) {
		goto L308
	} else {
		goto L309
	}
L307:
	;
	v3567 = l3 & int32(3)
	if v3567 == int32(0) {
		goto L302
	} else {
		goto L331
	}
L308:
	;
	v3547 = v3354
	v3551 = v22 + int32(48)
	goto L307
L309:
	;
	goto L310
L310:
	;
	v3423 = v22 + int32(48)
	v3426 = v3354 + l3&int32(12)
	v3428 = v3354 + int32(4)
	if base.Ui32(v3428) < base.Ui32(v3426) {
		goto L312
	} else {
		goto L313
	}
L311:
	;
	v3519 = v3500
	v3523 = v3504
	goto L328
L312:
	;
	v3430 = v3426
	goto L314
L313:
	;
	v3430 = v3428
	goto L314
L314:
	;
	v3432 = v3354 ^ int32(-1)
	v3433 = v3430 + v3432
	if base.Ui32(v3433) < base.Ui32(int32(76)) {
		goto L315
	} else {
		goto L316
	}
L315:
	;
	v3500 = v3354
	v3504 = v3423
	goto L311
L316:
	;
	goto L317
L317:
	;
	v3439 = v3354 + int32(4)
	if base.Ui32(v3439) < base.Ui32(v3426) {
		goto L319
	} else {
		goto L320
	}
L318:
	;
	v3453 = int32(2)
	v3456 = int32(base.Ui32(v3433)>>(uint(v3453)%32)) + int32(1)
	v3458 = v3456 & int32(2147483644)
	v3460 = v3458 << (uint(v3453) % 32)
	v3461 = v3354 + v3460
	v3463 = v22 + int32(48)
	v3464 = v3463 + v3460
	v3468 = v3463
	v3469 = v3354
	v3482 = v3458
	goto L324
L319:
	;
	v3441 = v3426
	goto L321
L320:
	;
	v3441 = v3439
	goto L321
L321:
	;
	v3446 = (v3441+v3432)&int32(-4) + int32(4)
	if base.Ui32(v3354+v3446) <= base.Ui32(v22+int32(48)) {
		goto L318
	} else {
		goto L322
	}
L322:
	;
	if base.Ui32(v22+int32(48)+v3446) <= base.Ui32(v3354) {
		goto L318
	} else {
		goto L323
	}
L323:
	;
	v3500 = v3354
	v3504 = v3423
	goto L311
L324:
	;
	v3486 = int32(0)
	base.Simd_p_fx40(m, v3468, v3469)
	v3493 = int32(16)
	v3498 = v3482 - int32(4)
	if v3498 != 0 {
		v3468 = v3468 + v3493
		v3469 = v3469 + v3493
		v3482 = v3498
		goto L324
	} else {
		goto L326
	}
L325:
	;
	if v3456 == v3458 {
		v3547 = v3461
		v3551 = v3464
		goto L307
	} else {
		goto L327
	}
L326:
	;
	goto L325
L327:
	;
	v3500 = v3461
	v3504 = v3464
	goto L311
L328:
	;
	v3538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3523)), 0, 4)))
	v3539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3519)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3523)), 0, 4))) = v3538 ^ v3539
	v3542 = int32(4)
	v3543 = v3523 + v3542
	v3545 = v3519 + v3542
	if base.Ui32(v3545) < base.Ui32(v3426) {
		v3519 = v3545
		v3523 = v3543
		goto L328
	} else {
		goto L330
	}
L329:
	;
	v3547 = v3545
	v3551 = v3543
	goto L307
L330:
	;
	goto L329
L331:
	;
	v3570 = v3547
	v3574 = v3551
	v3579 = v3567
	goto L303
L332:
	;
	v3614 = v3610 & int32(3)
	if v3614 != 0 {
		goto L336
	} else {
		goto L337
	}
L333:
	;
	if base.B2i32(base.Ui32(v3570) < base.Ui32(v3574+v3579))&base.B2i32(base.Ui32(v3574) < base.Ui32(v3570+v3579)) != 0 {
		v3607 = v3570
		v3609 = v3574
		v3610 = v3579
		goto L332
	} else {
		goto L334
	}
L334:
	;
	v3596 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3574)), 0, 8)))
	v3597 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3570)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3574)), 0, 8))) = v3596 ^ v3597
	v3601 = v3579 & int32(8)
	if v3579 == v3601 {
		goto L302
	} else {
		goto L335
	}
L335:
	;
	v3607 = v3570 + v3601
	v3609 = v3601 + v3574
	v3610 = v3579 & int32(7)
	goto L332
L336:
	;
	v3617 = v3607
	v3618 = v3614
	v3621 = v3609
	goto L339
L337:
	;
	v3646 = v3607
	v3650 = v3609
	v3655 = v3610
	goto L338
L338:
	;
	if base.Ui32(v3610-int32(1)) < base.Ui32(int32(3)) {
		goto L302
	} else {
		goto L342
	}
L339:
	;
	v3636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3621)), 0, 1))))
	v3637 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3617)), 0, 1))))
	v3638 = v3636 ^ v3637
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3621)), 0, 1))) = uint8(v3638)
	v3640 = int32(1)
	v3641 = v3621 + v3640
	v3643 = v3617 + v3640
	v3645 = v3618 - v3640
	if v3645 != 0 {
		v3617 = v3643
		v3618 = v3645
		v3621 = v3641
		goto L339
	} else {
		goto L341
	}
L340:
	;
	v3646 = v3643
	v3650 = v3641
	v3655 = v3610 & int32(12)
	goto L338
L341:
	;
	goto L340
L342:
	;
	v3667 = v3646
	v3671 = v3650
	v3676 = v3655
	goto L343
L343:
	;
	v3686 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3671)), 0, 1))))
	v3687 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3667)), 0, 1))))
	v3688 = v3686 ^ v3687
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3671)), 0, 1))) = uint8(v3688)
	v3690 = int32(1)
	v3691 = v3671 + v3690
	v3692 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3691)), 0, 1))))
	v3695 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3667+v3690)), 0, 1))))
	v3696 = v3692 ^ v3695
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3691)), 0, 1))) = uint8(v3696)
	v3698 = int32(2)
	v3699 = v3671 + v3698
	v3700 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3699)), 0, 1))))
	v3703 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3667+v3698)), 0, 1))))
	v3704 = v3700 ^ v3703
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3699)), 0, 1))) = uint8(v3704)
	v3706 = int32(3)
	v3707 = v3671 + v3706
	v3708 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3707)), 0, 1))))
	v3711 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3667+v3706)), 0, 1))))
	v3712 = v3708 ^ v3711
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3707)), 0, 1))) = uint8(v3712)
	v3714 = int32(4)
	v3719 = v3676 - v3714
	if v3719 != 0 {
		v3667 = v3667 + v3714
		v3671 = v3671 + v3714
		v3676 = v3719
		goto L343
	} else {
		goto L345
	}
L344:
	;
	goto L302
L345:
	;
	goto L344
L346:
	;
	base.MemoryCopy(m, v3357, v22+int32(48), v3372)
	goto L294
L347:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v3870
	v3886 = int32(0)
	v3887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if v3886 < v3887 {
		goto L358
	} else {
		goto L359
	}
L348:
	;
	v3770 = l7 & int32(28)
	v3771 = l6
	v3775 = v22 + int32(32)
	v3776 = v3770
	v3788, v3788__h = 0x0, 0x0
	goto L351
L349:
	;
	v3817 = v3763
	v3821 = v3763
	goto L350
L350:
	;
	v3836 = v22 + int32(32) + v3821
	v3837 = l7 - v3821
	v3840 = l6 + v3821
	v3841 = v3817
	goto L355
L351:
	;
	v3790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3775)), 0, 4)))
	v3791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3771)), 0, 4)))
	v3796, v3796__h = base.Simd_p_fx235(m, v3790^v3791, v3788, v3788__h)
	v3797 = int32(4)
	v3802 = v3776 - v3797
	if v3802 != 0 {
		v3771 = v3771 + v3797
		v3775 = v3775 + v3797
		v3776 = v3802
		v3788, v3788__h = v3796, v3796__h
		goto L351
	} else {
		goto L353
	}
L352:
	;
	v3805, v3805__h = base.Simd_p_fx236(m, v3796, v3796__h)
	__sv1, __sv1__h = base.Simd_p_fx222(m, v3805, v3805__h)
	v3810 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if l7 == v3770 {
		v3870 = v3810
		goto L347
	} else {
		goto L354
	}
L353:
	;
	goto L352
L354:
	;
	v3817 = v3810
	v3821 = v3770
	goto L350
L355:
	;
	v3855 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3836)), 0, 1))))
	v3856 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3840)), 0, 1))))
	v3858 = v3841 | (v3855 ^ v3856)
	v3859 = int32(1)
	v3864 = v3837 - v3859
	if v3864 != 0 {
		v3836 = v3836 + v3859
		v3837 = v3864
		v3840 = v3840 + v3859
		v3841 = v3858
		goto L355
	} else {
		goto L357
	}
L356:
	;
	v3870 = v3858
	goto L347
L357:
	;
	goto L356
L358:
	;
	v3890 = int32(-1)
	goto L360
L359:
	;
	v3890 = v3886
	goto L360
L360:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v3890
	v3892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v3893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v3911 = v3893 & int32(-180)
	goto L1
}
func F_wc_AesGcmSetIV(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	v7 = int32(-173)
	if l0 == int32(0) {
		v51 = v7
		return v51
	} else {
		if l4 == int32(0) {
			v51 = v7
			return v51
		} else {
			if base.Ui32(int32(16)) < base.Ui32(l1) {
				v51 = v7
				return v51
			} else {
				if int32(1)<<(uint(l1)%32)&int32(69888) == int32(0) {
					v51 = v7
					return v51
				} else {
					if l3 != 0 {
						v21 = l2
					} else {
						v21 = int32(1)
					}
					if v21 == int32(0) {
						v51 = v7
						return v51
					} else {
						if l3 != int32(4) {
							v27 = l2
						} else {
							v27 = int32(0)
						}
						if v27 != 0 {
							v51 = v7
							return v51
						} else {
							v29 = l0 + int32(248)
							if l3 == int32(0) {
							} else {
								if l3 == int32(0) {
								} else {
									base.MemoryCopy(m, v29, l2, l3)
								}
							}
							v37 = F_wc_RNG_GenerateBlock(m, l4, l3+v29, l1-l3)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return int32(0)
							} else {
								if v37 != 0 {
									v51 = v37
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = l1
									v42 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v42
									if l1 != int32(12) {
										v49 = int32(-1)
									} else {
										v49 = v42
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v49
									v51 = v42
								}
								return v51
							}
						}
					}
				}
			}
		}
	}
}
func F_wc_AesInit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = int32(0)
		base.MemoryFill(m, l0, v8, int32(332))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = l1
		return v8
	}
}
func F_wc_AllocDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_AllocDer(m, l0, l1, l2, l3)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wc_ChaCha20Poly1305_CheckTag(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v4 = int32(-173)
	if l0 == int32(0) {
		v18 = v4
	} else {
		if l1 == int32(0) {
			v18 = v4
		} else {
			v10 = int32(0)
			v12, v12__h = base.Simd_p_v128_load(m, l1, v10)
			v14, v14__h = base.Simd_p_v128_load(m, l0, v10)
			__sv1, __sv1__h = base.Simd_p_i8x16_ne(v12, v12__h, v14, v14__h)
			if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
				v17 = int32(-213)
			} else {
				v17 = v10
			}
			v18 = v17
		}
	}
	return v18
}
func F_wc_ChaCha20Poly1305_Final(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int64
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	v5 = int32(-173)
	if l0 == int32(0) {
		v109 = v5
	} else {
		if l1 == int32(0) {
			v109 = v5
		} else {
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
			if v11&int32(254) != int32(2) {
				v109 = int32(-192)
			} else {
				if v11 == int32(2) {
					v19 = l0 + int32(68)
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					v22 = m.G0
					v24 = v22 - int32(16)
					m.G0 = v24
					if v19 == int32(0) {
						v45 = int32(-173)
					} else {
						v29 = int32(0)
						if v20 == v29 {
							v45 = v29
						} else {
							v32 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7, 8))) = v32
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8))) = v32
							v36 = int32(0)
							v40 = (v36 - v20) & int32(15)
							if v40 == v36 {
								v45 = v36
							} else {
								v43 = F_wc_Poly1305Update(m, v19, v24, v40)
								mBase = m.M
								v45 = v43
							}
						}
					}
					m.G0 = v24 + int32(16)
					if v45 != 0 {
						v102 = v45
					} else {
						v51 = l0 + int32(68)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						v54 = m.G0
						v56 = v54 - int32(16)
						m.G0 = v56
						if v51 == int32(0) {
							v77 = int32(-173)
						} else {
							v61 = int32(0)
							if v52 == v61 {
								v77 = v61
							} else {
								v64 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7, 8))) = v64
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v64
								v68 = int32(0)
								v72 = (v68 - v52) & int32(15)
								if v72 == v68 {
									v77 = v68
								} else {
									v75 = F_wc_Poly1305Update(m, v51, v56, v72)
									mBase = m.M
									v77 = v75
								}
							}
						}
						m.G0 = v56 + int32(16)
						if v77 != 0 {
							v102 = v77
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
							v84 = m.G0
							v86 = v84 - int32(16)
							m.G0 = v86
							if v51 != 0 {
								v88 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4))) = v88
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v82
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = v88
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = v81
								v95 = F_wc_Poly1305Update(m, v51, v86, int32(16))
								mBase = m.M
								v97 = v95
							} else {
								v97 = int32(-173)
							}
							m.G0 = v86 + int32(16)
							if v97 != 0 {
								v102 = v97
							} else {
								v101 = F_wc_Poly1305Final(m, v51, l1)
								mBase = m.M
								v102 = v101
							}
						}
					}
				} else {
					v51 = l0 + int32(68)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
					v54 = m.G0
					v56 = v54 - int32(16)
					m.G0 = v56
					if v51 == int32(0) {
						v77 = int32(-173)
					} else {
						v61 = int32(0)
						if v52 == v61 {
							v77 = v61
						} else {
							v64 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7, 8))) = v64
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v64
							v68 = int32(0)
							v72 = (v68 - v52) & int32(15)
							if v72 == v68 {
								v77 = v68
							} else {
								v75 = F_wc_Poly1305Update(m, v51, v56, v72)
								mBase = m.M
								v77 = v75
							}
						}
					}
					m.G0 = v56 + int32(16)
					if v77 != 0 {
						v102 = v77
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						v84 = m.G0
						v86 = v84 - int32(16)
						m.G0 = v86
						if v51 != 0 {
							v88 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4))) = v88
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v82
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = v88
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = v81
							v95 = F_wc_Poly1305Update(m, v51, v86, int32(16))
							mBase = m.M
							v97 = v95
						} else {
							v97 = int32(-173)
						}
						m.G0 = v86 + int32(16)
						if v97 != 0 {
							v102 = v97
						} else {
							v101 = F_wc_Poly1305Final(m, v51, l1)
							mBase = m.M
							v102 = v101
						}
					}
				}
				v104 = base.AtomicFence(m)
				base.MemoryFill(m, l0, int32(0), int32(160))
				v108 = base.AtomicFence(m)
				v109 = v102
			}
		}
	}
	return v109
}
func F_wc_CheckCertSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v5 = int32(0)
	v8 = F_CheckCertSignature_ex(m, l0, l1, l2, l3, v5, v5, v5)
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F_wc_DhSetKey_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v8 = int32(0)
	v10 = F__DhSetKey(m, l0, l1, l2, l3, l4, l5, l6, v8, v8)
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_wc_DhSetNamedKey(m *base.Module, l0 int32, l1 int32) int32 {
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	if l1 == int32(256) {
		v10 = int32(1)
		v11 = int32(0)
		v15 = F__DhSetKey(m, l0, int32(15956208), int32(256), int32(15956464), v10, v11, v11, v10, v11)
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v19 = v15
			return v19
		}
	} else {
		v19 = int32(-173)
		return v19
	}
}
func F_wc_ERR_print_errors_cb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v48 int32
	_ = v48
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v11 = F___pthread_mutex_lock(m, int32(18998096))
	mBase = m.M
	goto L4
L3:
	;
	if v11 != 0 {
		goto L1
	} else {
		goto L7
	}
L4:
	;
	goto L6
L6:
	;
	goto L3
L7:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4)))
	if v14 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v17 = v14
	goto L11
L9:
	;
	goto L10
L10:
	;
	v34 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998080, 0, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4))) = v34
	v48 = F___pthread_mutex_unlock(m, int32(18998096))
	mBase = m.M
	goto L18
L11:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v22 = v17 + int32(12)
	v23 = F_strlen(m, v22)
	mBase = m.M
	v24 = m.T0[l0].(func(*base.Module, int32, int32, int32) int32)(m, v22, v23, l1)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return
L14:
	;
	F_wolfSSL_Free(m, v17)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v20 != 0 {
		v17 = v20
		goto L11
	} else {
		goto L16
	}
L16:
	;
	goto L12
L17:
	;
	goto L1
L18:
	;
	goto L20
L20:
	;
	goto L17
}
func F_wc_ERR_remove_state(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	v3 = int32(-106)
	v7 = F___pthread_mutex_lock(m, int32(18998096))
	mBase = m.M
	if v7 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v8 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v8 = v3
	goto L4
L3:
	;
	v8 = int32(0)
	goto L4
L4:
	;
	goto L1
L5:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4)))
	if v12 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v40 = v3
	goto L7
L7:
	;
	return v40
L8:
	;
	v13 = v12
	goto L11
L9:
	;
	goto L10
L10:
	;
	v22 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998080, 0, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4))) = v22
	v38 = F___pthread_mutex_unlock(m, int32(18998096))
	mBase = m.M
	goto L17
L11:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	F_wolfSSL_Free(m, v13)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	if v15 != 0 {
		v13 = v15
		goto L11
	} else {
		goto L15
	}
L15:
	;
	goto L12
L16:
	;
	v40 = v22
	goto L7
L17:
	;
	goto L19
L19:
	;
	goto L16
}
func F_wc_EccKeyToDer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v5 = m.G0
	v6 = int32(16)
	v7 = v5 - v6
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	v12 = int32(1)
	v14 = F_wc_BuildEccKeyDer(m, l0, l1, v7+int32(12), v12, v12)
	mBase = m.M
	m.G0 = v7 + v6
	return v14
}
func F_wc_EccPrivateKeyDecode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(256)
	m.G0 = v10
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v5
	v30 = v10 + int32(4)
	v33 = m.G0
	v35 = v33 - int32(288)
	m.G0 = v35
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 31, 1))) = uint8(v5)
	v39 = int32(-173)
	if l0 == v5 {
		v146 = v39
	} else {
		if l1 == int32(0) {
			v146 = v39
		} else {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))) = v44
			v47 = v35 + int32(32)
			v48 = int32(0)
			base.MemoryFill(m, v47, v48, int32(252))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 160, 4))) = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 132, 4))) = int32(2)
			v55 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 1))) = uint8(v55)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 68, 4))) = v35 + int32(31)
			v67 = F_GetASN_Items(m, int32(15940496), v47, int32(9), v55, l0, v35+int32(24), l3)
			mBase = m.M
			v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 31, 1))))
			if base.Ui32(v55) < base.Ui32(v70) {
				v73 = int32(-140)
			} else {
				v73 = v48
			}
			if v67 != 0 {
				v74 = v67
			} else {
				v74 = v73
			}
			if v74 != 0 {
				v146 = v74
			} else {
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 136, 4)))
				if v67 != 0 {
					v77 = int32(9)
				} else {
					v77 = v76
				}
				if v77 <= int32(2058777634) {
					switch v77 - int32(2025223203) {
					case 0:
						v91 = int32(-140)
						v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 197, 1))))
						if v92 == int32(0) {
							v146 = v91
						} else {
							v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 169, 1))))
							if v95 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 4))) = v77
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v140 - l0
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
								v146 = v143
							} else {
								v146 = v91
							}
						}
					case 1, 2, 3, 4:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 4))) = v77
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v140 - l0
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
						v146 = v143
					case 5:
						v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 225, 1))))
						if v99 == int32(0) {
							v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 197, 1))))
							if v104 != 0 {
								v105 = int32(-140)
							} else {
								v105 = int32(0)
							}
							if v105 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 4))) = v77
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v140 - l0
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
								v146 = v143
							} else {
								v146 = v105
							}
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 200, 4)))
							v109 = l0 + v108
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 208, 4)))
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 204, 4)))
							v120 = F_DecodeRsaPssParams(m, v109, v110+(v111-v109), v35+int32(20), v35+int32(16), v35+int32(12))
							mBase = m.M
							if v120 != 0 {
								v146 = int32(-140)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 4))) = v77
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v140 - l0
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
								v146 = v143
							}
						}
					default:
						if v77 != int32(826901527) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 4))) = v77
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v140 - l0
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
							v146 = v143
						} else {
							v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 197, 1))))
							if v125 != 0 {
								v126 = int32(-140)
							} else {
								v126 = int32(0)
							}
							if v30 != 0 {
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 164, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v127
							} else {
							}
							if v126 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 4))) = v77
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v140 - l0
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
								v146 = v143
							} else {
								v146 = v126
							}
						}
					}
				} else {
					if v77 == int32(2058777635) {
						v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 197, 1))))
						v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 169, 1))))
						if v131|v132 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 4))) = v77
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v140 - l0
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
							v146 = v143
						} else {
							v146 = int32(-140)
						}
					} else {
						if v77 != int32(2140104148) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 4))) = v77
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v140 - l0
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
							v146 = v143
						} else {
							v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 197, 1))))
							v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 169, 1))))
							if v86|v87 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 4))) = v77
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v140 - l0
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
								v146 = v143
							} else {
								v146 = int32(-140)
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v35 + int32(288)
	if int32(0) <= v146 {
		v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
		if v152 <= int32(2131000839) {
			if v152 == int32(0) {
				v182 = int32(-173)
			} else {
				if v152 != int32(1229554967) {
					if v152 != int32(1246332183) {
						v182 = int32(-174)
					} else {
						v175 = int32(18537492)
						v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
						v182 = v180
					}
				} else {
					v175 = int32(18537544)
					v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
					v182 = v180
				}
			}
		} else {
			switch v152 - int32(2131000840) {
			case 0:
				v175 = int32(18537648)
				v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
				v182 = v180
			case 1:
				v175 = int32(18537596)
				v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
				v182 = v180
			case 2:
				v175 = int32(18537440)
				v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
				v182 = v180
			default:
				v182 = int32(-174)
			}
		}
		v183 = v182
	} else {
		v183 = v5
	}
	if base.B2i32(l0 != v5)&base.B2i32(l1 != v5)&base.B2i32(l2 != v5)&base.B2i32(l3 != v5) == int32(0) {
		v370 = int32(-173)
	} else {
		v188 = v10 + int32(16)
		base.MemoryFill(m, v188, int32(0), int32(224))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 144, 4))) = int32(3)
		v194 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 1))) = uint8(v194)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = v10 + int32(15)
		v204 = F_GetASN_Items(m, int32(15942176), v188, int32(8), v194, l0, l1, l3)
		mBase = m.M
		v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))))
		if v206 != v194 {
			v209 = int32(-140)
		} else {
			v209 = v204
		}
		if v204 != 0 {
			v210 = v204
		} else {
			v210 = v209
		}
		if v210 != 0 {
			if v210 != 0 {
				v370 = v210
			} else {
				v255 = v183
				v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4)))
				v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4)))
				v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 220, 4)))
				v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 224, 4)))
				v262 = m.G0
				v264 = v262 - int32(16)
				m.G0 = v264
				v266 = int32(-173)
				if v256 == int32(0) {
					v366 = v266
				} else {
					if l2 == int32(0) {
						v366 = v266
					} else {
						if v258 != 0 {
							v271 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 12, 4))) = v271
							v274 = F_wc_ecc_import_x963_ex2(m, v258, v259, l2, v255, int32(1))
							mBase = m.M
							if v274 < v271 {
								v279 = F_wc_EccPublicKeyDecode(m, v258, v264+int32(12), l2, v259)
								mBase = m.M
								v280 = v279
							} else {
								v280 = v274
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
							v360 = v280
						} else {
							v283 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v283
							if v283 < v257 {
								if int32(66) < v257 {
									v355 = int32(-170)
								} else {
									v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									if v292 != int32(-1) {
										v295 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v295
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v295
										if v295 < v255 {
											v302 = int32(-172)
											v304 = v255 - int32(4)
											if base.Ui32(int32(12)) < base.Ui32(v304) {
												v355 = v302
											} else {
												if int32(base.Ui32(int32(7177))>>(uint(v304)%32))&int32(1) == int32(0) {
													v355 = v302
												} else {
													v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304<<(uint(int32(2))%32)+int32(18537752))), 0, 4)))
													v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(15956560))), 0, 1))))
													v345 = v317
													v346 = v320
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v345
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v346
													v355 = int32(0)
												}
											}
										} else {
											if v257 < int32(29) {
												v345 = int32(18537440)
												v346 = v295
											} else {
												if base.Ui32(v257) < base.Ui32(int32(31)) {
													v345 = int32(18537492)
													v346 = int32(1)
												} else {
													if base.Ui32(v257) < base.Ui32(int32(33)) {
														v345 = int32(18537544)
														v346 = int32(2)
													} else {
														v339 = base.B2i32(base.Ui32(int32(48)) < base.Ui32(v257))
														if base.Ui32(int32(48)) < base.Ui32(v257) {
															v340 = int32(18537648)
														} else {
															v340 = int32(18537596)
														}
														if base.Ui32(int32(48)) < base.Ui32(v257) {
															v343 = int32(4)
														} else {
															v343 = int32(3)
														}
														v345 = v340
														v346 = v343
													}
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v345
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v346
											v355 = int32(0)
										}
									} else {
										v355 = int32(0)
									}
								}
							} else {
								if int32(0) <= v255 {
									if int32(66) < v257 {
										v355 = int32(-170)
									} else {
										v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										if v292 != int32(-1) {
											v295 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v295
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v295
											if v295 < v255 {
												v302 = int32(-172)
												v304 = v255 - int32(4)
												if base.Ui32(int32(12)) < base.Ui32(v304) {
													v355 = v302
												} else {
													if int32(base.Ui32(int32(7177))>>(uint(v304)%32))&int32(1) == int32(0) {
														v355 = v302
													} else {
														v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304<<(uint(int32(2))%32)+int32(18537752))), 0, 4)))
														v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(15956560))), 0, 1))))
														v345 = v317
														v346 = v320
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v345
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v346
														v355 = int32(0)
													}
												}
											} else {
												if v257 < int32(29) {
													v345 = int32(18537440)
													v346 = v295
												} else {
													if base.Ui32(v257) < base.Ui32(int32(31)) {
														v345 = int32(18537492)
														v346 = int32(1)
													} else {
														if base.Ui32(v257) < base.Ui32(int32(33)) {
															v345 = int32(18537544)
															v346 = int32(2)
														} else {
															v339 = base.B2i32(base.Ui32(int32(48)) < base.Ui32(v257))
															if base.Ui32(int32(48)) < base.Ui32(v257) {
																v340 = int32(18537648)
															} else {
																v340 = int32(18537596)
															}
															if base.Ui32(int32(48)) < base.Ui32(v257) {
																v343 = int32(4)
															} else {
																v343 = int32(3)
															}
															v345 = v340
															v346 = v343
														}
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v345
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v346
												v355 = int32(0)
											}
										} else {
											v355 = int32(0)
										}
									}
								} else {
									v355 = v266
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(3)
							v360 = v355
						}
						if v360 != 0 {
							v366 = v360
						} else {
							v363 = F_sp_read_unsigned_bin(m, l2+int32(6208), v256, v257)
							mBase = m.M
							v366 = v363
						}
					}
				}
				m.G0 = v264 + int32(16)
				v370 = v366
			}
		} else {
			v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 125, 1))))
			if v211 == int32(0) {
				if v210 != 0 {
					v370 = v210
				} else {
					v255 = v183
					v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4)))
					v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4)))
					v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 220, 4)))
					v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 224, 4)))
					v262 = m.G0
					v264 = v262 - int32(16)
					m.G0 = v264
					v266 = int32(-173)
					if v256 == int32(0) {
						v366 = v266
					} else {
						if l2 == int32(0) {
							v366 = v266
						} else {
							if v258 != 0 {
								v271 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 12, 4))) = v271
								v274 = F_wc_ecc_import_x963_ex2(m, v258, v259, l2, v255, int32(1))
								mBase = m.M
								if v274 < v271 {
									v279 = F_wc_EccPublicKeyDecode(m, v258, v264+int32(12), l2, v259)
									mBase = m.M
									v280 = v279
								} else {
									v280 = v274
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
								v360 = v280
							} else {
								v283 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v283
								if v283 < v257 {
									if int32(66) < v257 {
										v355 = int32(-170)
									} else {
										v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										if v292 != int32(-1) {
											v295 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v295
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v295
											if v295 < v255 {
												v302 = int32(-172)
												v304 = v255 - int32(4)
												if base.Ui32(int32(12)) < base.Ui32(v304) {
													v355 = v302
												} else {
													if int32(base.Ui32(int32(7177))>>(uint(v304)%32))&int32(1) == int32(0) {
														v355 = v302
													} else {
														v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304<<(uint(int32(2))%32)+int32(18537752))), 0, 4)))
														v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(15956560))), 0, 1))))
														v345 = v317
														v346 = v320
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v345
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v346
														v355 = int32(0)
													}
												}
											} else {
												if v257 < int32(29) {
													v345 = int32(18537440)
													v346 = v295
												} else {
													if base.Ui32(v257) < base.Ui32(int32(31)) {
														v345 = int32(18537492)
														v346 = int32(1)
													} else {
														if base.Ui32(v257) < base.Ui32(int32(33)) {
															v345 = int32(18537544)
															v346 = int32(2)
														} else {
															v339 = base.B2i32(base.Ui32(int32(48)) < base.Ui32(v257))
															if base.Ui32(int32(48)) < base.Ui32(v257) {
																v340 = int32(18537648)
															} else {
																v340 = int32(18537596)
															}
															if base.Ui32(int32(48)) < base.Ui32(v257) {
																v343 = int32(4)
															} else {
																v343 = int32(3)
															}
															v345 = v340
															v346 = v343
														}
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v345
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v346
												v355 = int32(0)
											}
										} else {
											v355 = int32(0)
										}
									}
								} else {
									if int32(0) <= v255 {
										if int32(66) < v257 {
											v355 = int32(-170)
										} else {
											v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											if v292 != int32(-1) {
												v295 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v295
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v295
												if v295 < v255 {
													v302 = int32(-172)
													v304 = v255 - int32(4)
													if base.Ui32(int32(12)) < base.Ui32(v304) {
														v355 = v302
													} else {
														if int32(base.Ui32(int32(7177))>>(uint(v304)%32))&int32(1) == int32(0) {
															v355 = v302
														} else {
															v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304<<(uint(int32(2))%32)+int32(18537752))), 0, 4)))
															v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(15956560))), 0, 1))))
															v345 = v317
															v346 = v320
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v345
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v346
															v355 = int32(0)
														}
													}
												} else {
													if v257 < int32(29) {
														v345 = int32(18537440)
														v346 = v295
													} else {
														if base.Ui32(v257) < base.Ui32(int32(31)) {
															v345 = int32(18537492)
															v346 = int32(1)
														} else {
															if base.Ui32(v257) < base.Ui32(int32(33)) {
																v345 = int32(18537544)
																v346 = int32(2)
															} else {
																v339 = base.B2i32(base.Ui32(int32(48)) < base.Ui32(v257))
																if base.Ui32(int32(48)) < base.Ui32(v257) {
																	v340 = int32(18537648)
																} else {
																	v340 = int32(18537596)
																}
																if base.Ui32(int32(48)) < base.Ui32(v257) {
																	v343 = int32(4)
																} else {
																	v343 = int32(3)
																}
																v345 = v340
																v346 = v343
															}
														}
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v345
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v346
													v355 = int32(0)
												}
											} else {
												v355 = int32(0)
											}
										}
									} else {
										v355 = v266
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(3)
								v360 = v355
							}
							if v360 != 0 {
								v366 = v360
							} else {
								v363 = F_sp_read_unsigned_bin(m, l2+int32(6208), v256, v257)
								mBase = m.M
								v366 = v363
							}
						}
					}
					m.G0 = v264 + int32(16)
					v370 = v366
				}
			} else {
				v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 153, 1))))
				if v214 == int32(0) {
					v370 = int32(-140)
				} else {
					v218 = int32(-172)
					v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 148, 4)))
					v222 = v10 + int32(252)
					if v219 <= int32(2131000839) {
						if v219 == int32(0) {
							v250 = int32(-173)
						} else {
							if v219 != int32(1229554967) {
								if v219 != int32(1246332183) {
									v250 = int32(-174)
								} else {
									v243 = int32(18537492)
									if v222 != 0 {
										v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 40, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = v244
									} else {
									}
									v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4)))
									v250 = v248
								}
							} else {
								v243 = int32(18537544)
								if v222 != 0 {
									v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 40, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = v244
								} else {
								}
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4)))
								v250 = v248
							}
						}
					} else {
						switch v219 - int32(2131000840) {
						case 0:
							v243 = int32(18537648)
							if v222 != 0 {
								v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 40, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = v244
							} else {
							}
							v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4)))
							v250 = v248
						case 1:
							v243 = int32(18537596)
							if v222 != 0 {
								v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 40, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = v244
							} else {
							}
							v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4)))
							v250 = v248
						case 2:
							v243 = int32(18537440)
							if v222 != 0 {
								v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 40, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = v244
							} else {
							}
							v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4)))
							v250 = v248
						default:
							v250 = int32(-174)
						}
					}
					if v250 < int32(0) {
						v370 = v218
					} else {
						v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 252, 4)))
						if v253 != 0 {
							v255 = v250
							v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4)))
							v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4)))
							v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 220, 4)))
							v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 224, 4)))
							v262 = m.G0
							v264 = v262 - int32(16)
							m.G0 = v264
							v266 = int32(-173)
							if v256 == int32(0) {
								v366 = v266
							} else {
								if l2 == int32(0) {
									v366 = v266
								} else {
									if v258 != 0 {
										v271 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 12, 4))) = v271
										v274 = F_wc_ecc_import_x963_ex2(m, v258, v259, l2, v255, int32(1))
										mBase = m.M
										if v274 < v271 {
											v279 = F_wc_EccPublicKeyDecode(m, v258, v264+int32(12), l2, v259)
											mBase = m.M
											v280 = v279
										} else {
											v280 = v274
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
										v360 = v280
									} else {
										v283 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v283
										if v283 < v257 {
											if int32(66) < v257 {
												v355 = int32(-170)
											} else {
												v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
												if v292 != int32(-1) {
													v295 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v295
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v295
													if v295 < v255 {
														v302 = int32(-172)
														v304 = v255 - int32(4)
														if base.Ui32(int32(12)) < base.Ui32(v304) {
															v355 = v302
														} else {
															if int32(base.Ui32(int32(7177))>>(uint(v304)%32))&int32(1) == int32(0) {
																v355 = v302
															} else {
																v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304<<(uint(int32(2))%32)+int32(18537752))), 0, 4)))
																v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(15956560))), 0, 1))))
																v345 = v317
																v346 = v320
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v345
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v346
																v355 = int32(0)
															}
														}
													} else {
														if v257 < int32(29) {
															v345 = int32(18537440)
															v346 = v295
														} else {
															if base.Ui32(v257) < base.Ui32(int32(31)) {
																v345 = int32(18537492)
																v346 = int32(1)
															} else {
																if base.Ui32(v257) < base.Ui32(int32(33)) {
																	v345 = int32(18537544)
																	v346 = int32(2)
																} else {
																	v339 = base.B2i32(base.Ui32(int32(48)) < base.Ui32(v257))
																	if base.Ui32(int32(48)) < base.Ui32(v257) {
																		v340 = int32(18537648)
																	} else {
																		v340 = int32(18537596)
																	}
																	if base.Ui32(int32(48)) < base.Ui32(v257) {
																		v343 = int32(4)
																	} else {
																		v343 = int32(3)
																	}
																	v345 = v340
																	v346 = v343
																}
															}
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v345
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v346
														v355 = int32(0)
													}
												} else {
													v355 = int32(0)
												}
											}
										} else {
											if int32(0) <= v255 {
												if int32(66) < v257 {
													v355 = int32(-170)
												} else {
													v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
													if v292 != int32(-1) {
														v295 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v295
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v295
														if v295 < v255 {
															v302 = int32(-172)
															v304 = v255 - int32(4)
															if base.Ui32(int32(12)) < base.Ui32(v304) {
																v355 = v302
															} else {
																if int32(base.Ui32(int32(7177))>>(uint(v304)%32))&int32(1) == int32(0) {
																	v355 = v302
																} else {
																	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304<<(uint(int32(2))%32)+int32(18537752))), 0, 4)))
																	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(15956560))), 0, 1))))
																	v345 = v317
																	v346 = v320
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v345
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v346
																	v355 = int32(0)
																}
															}
														} else {
															if v257 < int32(29) {
																v345 = int32(18537440)
																v346 = v295
															} else {
																if base.Ui32(v257) < base.Ui32(int32(31)) {
																	v345 = int32(18537492)
																	v346 = int32(1)
																} else {
																	if base.Ui32(v257) < base.Ui32(int32(33)) {
																		v345 = int32(18537544)
																		v346 = int32(2)
																	} else {
																		v339 = base.B2i32(base.Ui32(int32(48)) < base.Ui32(v257))
																		if base.Ui32(int32(48)) < base.Ui32(v257) {
																			v340 = int32(18537648)
																		} else {
																			v340 = int32(18537596)
																		}
																		if base.Ui32(int32(48)) < base.Ui32(v257) {
																			v343 = int32(4)
																		} else {
																			v343 = int32(3)
																		}
																		v345 = v340
																		v346 = v343
																	}
																}
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v345
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v346
															v355 = int32(0)
														}
													} else {
														v355 = int32(0)
													}
												}
											} else {
												v355 = v266
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(3)
										v360 = v355
									}
									if v360 != 0 {
										v366 = v360
									} else {
										v363 = F_sp_read_unsigned_bin(m, l2+int32(6208), v256, v257)
										mBase = m.M
										v366 = v363
									}
								}
							}
							m.G0 = v264 + int32(16)
							v370 = v366
						} else {
							v370 = v218
						}
					}
				}
			}
		}
	}
	m.G0 = v10 + int32(256)
	return v370
}
func F_wc_Ed25519PrivateKeyDecode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v23 int32
	_ = v23
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v77 int32
	_ = v77
	var v79, v79__h uint64
	_, _ = v79, v79__h
	var v80 int32
	_ = v80
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v91 int32
	_ = v91
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114, v114__h uint64
	_, _ = v114, v114__h
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	v8 = m.G0
	v10 = v8 - int32(144)
	m.G0 = v10
	v12 = int32(-173)
	if l0 == int32(0) {
		v131 = v12
	} else {
		if l1 == int32(0) {
			v131 = v12
		} else {
			if l2 == int32(0) {
				v131 = v12
			} else {
				if l3 == int32(0) {
					v131 = v12
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(2140104148)
					v23 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 136, 4))) = v23
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4))) = v23
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 128, 4))) = v23
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 124, 4))) = v23
					v43 = F_DecodeAsymKey_Assign(m, l0, l1, l3, v23, v23, v10+int32(136), v10+int32(128), v10+int32(132), v10+int32(124), v10+int32(140))
					mBase = m.M
					if v43 != 0 {
						v131 = v43
					} else {
						v44 = int32(32)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 128, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 124, 4)))
						v51 = base.B2i32(base.Ui32(v45) < base.Ui32(int32(33))) & base.B2i32(base.Ui32(v48) < base.Ui32(int32(66)))
						if v51 == int32(0) {
							v62 = v44
							v63 = v51
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 136, 4)))
							if v54 == int32(0) {
								v62 = v44
								v63 = v51
							} else {
								if v45 != 0 {
									base.MemoryCopy(m, v10+int32(80), v54, v45)
								} else {
								}
								v62 = v45
								v63 = int32(1)
							}
						}
						if v63 == int32(0) {
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4)))
							if v66 == int32(0) {
							} else {
								if v48 == int32(0) {
								} else {
									base.MemoryCopy(m, v10, v66, v48)
								}
							}
						}
						if v63 != 0 {
							if v51 != 0 {
								if v48 != 0 {
									v123 = v48
									v127 = F_wc_ed25519_import_private_key_ex(m, v10+int32(80), v62, v10, v123, l2, int32(0))
									mBase = m.M
									v131 = v127
								} else {
									v77 = v10 + int32(80)
									v79, v79__h = 0x0, 0x0
									v80 = int32(-173)
									if v62 != int32(32) {
										v122 = v80
									} else {
										if v77 == int32(0) {
											v122 = v80
										} else {
											if l2 == int32(0) {
												v122 = v80
											} else {
												v91 = int32(0)
												base.Simd_p_fx237(m, v77, l2)
												v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
												v97 = v95 | int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v97)
												if v95&int32(2) == v91 {
													v122 = v91
												} else {
													v104 = F_wc_ed25519_check_key(m, l2)
													mBase = m.M
													if v104 == int32(0) {
														v122 = v91
													} else {
														v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
														v109 = v107 & int32(254)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v109)
														v111 = base.AtomicFence(m)
														v113 = l2 + int32(32)
														v114, v114__h = 0x0, 0x0
														base.Simd_p_v128_store(m, v113, int32(16), v114, v114__h)
														base.Simd_p_v128_store(m, v113, int32(0), v79, v79__h)
														v119 = base.AtomicFence(m)
														v122 = v104
													}
												}
											}
										}
									}
									v131 = v122
								}
							} else {
								v131 = int32(-132)
							}
						} else {
							if v51 != 0 {
								v123 = int32(65)
								v127 = F_wc_ed25519_import_private_key_ex(m, v10+int32(80), v62, v10, v123, l2, int32(0))
								mBase = m.M
								v131 = v127
							} else {
								v131 = int32(-132)
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v10 + int32(144)
	return v131
}
func F_wc_Ed25519PrivateKeyToDer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	v6 = m.G0
	v8 = v6 - int32(256)
	m.G0 = v8
	if l0 == int32(0) {
		v82 = int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(0)
		if l1 != 0 {
			if l2 == int32(0) {
				v82 = int32(-132)
			} else {
				v19 = v8 + int32(16)
				v20 = int32(0)
				base.MemoryFill(m, v19, v20, int32(240))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 4))) = int32(3)
				v25 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v25)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 253, 1))) = uint8(v25)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 233, 1))) = uint8(v25)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 213, 1))) = uint8(v25)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 193, 1))) = uint8(v25)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 173, 1))) = uint8(v25)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 153, 1))) = uint8(v25)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4))) = int32(32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 84, 4))) = int32(15940133)
				v46 = int32(12)
				v49 = F_SizeASN_Items(m, int32(15942240), v19, v46, v8+v46)
				mBase = m.M
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				if base.Ui32(l2) < base.Ui32(v52) {
					v54 = int32(-173)
				} else {
					v54 = v20
				}
				if v49 != 0 {
					v55 = v49
				} else {
					v55 = v54
				}
				if l1 != 0 {
					v56 = v55
				} else {
					v56 = v49
				}
				if l1 == int32(0) {
				} else {
					if v56 != 0 {
					} else {
						v60 = int32(16)
						v63 = F_SetASN_Items(m, int32(15942240), v8+v60, int32(12), l1)
						mBase = m.M
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 124, 4)))
						v66 = l0 + int32(32)
						v67 = int32(0)
						v68, v68__h, v72, v72__h = base.Simd_p_fx51(m, v66, v67, v64, v60)
					}
				}
				if v56 != 0 {
					v77 = v56
				} else {
					v77 = v52
				}
				v82 = v77
			}
		} else {
			v19 = v8 + int32(16)
			v20 = int32(0)
			base.MemoryFill(m, v19, v20, int32(240))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 4))) = int32(3)
			v25 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v25)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 253, 1))) = uint8(v25)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 233, 1))) = uint8(v25)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 213, 1))) = uint8(v25)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 193, 1))) = uint8(v25)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 173, 1))) = uint8(v25)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 153, 1))) = uint8(v25)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4))) = int32(32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 84, 4))) = int32(15940133)
			v46 = int32(12)
			v49 = F_SizeASN_Items(m, int32(15942240), v19, v46, v8+v46)
			mBase = m.M
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			if base.Ui32(l2) < base.Ui32(v52) {
				v54 = int32(-173)
			} else {
				v54 = v20
			}
			if v49 != 0 {
				v55 = v49
			} else {
				v55 = v54
			}
			if l1 != 0 {
				v56 = v55
			} else {
				v56 = v49
			}
			if l1 == int32(0) {
			} else {
				if v56 != 0 {
				} else {
					v60 = int32(16)
					v63 = F_SetASN_Items(m, int32(15942240), v8+v60, int32(12), l1)
					mBase = m.M
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 124, 4)))
					v66 = l0 + int32(32)
					v67 = int32(0)
					v68, v68__h, v72, v72__h = base.Simd_p_fx51(m, v66, v67, v64, v60)
				}
			}
			if v56 != 0 {
				v77 = v56
			} else {
				v77 = v52
			}
			v82 = v77
		}
	}
	m.G0 = v8 + int32(256)
	return v82
}
func F_wc_Ed25519PublicKeyDecode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170, v170__h uint64
	_, _ = v170, v170__h
	var v173 int32
	_ = v173
	var v174, v174__h uint64
	_, _ = v174, v174__h
	var v182 int32
	_ = v182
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
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	v7 = m.G0
	v9 = v7 - int32(80)
	m.G0 = v9
	v11 = int32(-173)
	if l0 == int32(0) {
		v204 = v11
	} else {
		if l1 == int32(0) {
			v204 = v11
		} else {
			if l2 == int32(0) {
				v204 = v11
			} else {
				if l3 == int32(0) {
					v204 = v11
				} else {
					v20 = int32(0)
					base.MemoryFill(m, v9, v20, int32(65))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = int32(2140104148)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v20
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v20
					v30 = v9 + int32(72)
					v32 = v9 + int32(68)
					v34 = v9 + int32(76)
					v40 = m.G0
					v42 = v40 - int32(112)
					m.G0 = v42
					v44 = int32(-173)
					if v34 == v20 {
						v119 = v44
					} else {
						if v32 == int32(0) {
							v119 = v44
						} else {
							if v30 == int32(0) {
								v119 = v44
							} else {
								if l1 == int32(0) {
									v119 = v44
								} else {
									if l0 == int32(0) {
										v119 = v44
									} else {
										if l3 == int32(0) {
											v119 = v44
										} else {
											v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											base.MemoryFill(m, v42, int32(0), int32(112))
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
											if v61 <= int32(2058777634) {
												switch v61 - int32(2025223203) {
												case 0:
													v83 = int32(15940108)
													v85 = v83
													v86 = int32(9)
												case 1, 2, 3, 4:
													v85 = v20
													v86 = v20
												case 5:
													v83 = int32(15940117)
													v85 = v83
													v86 = int32(9)
												default:
													if v61 != int32(826901527) {
														v85 = v20
														v86 = v20
													} else {
														v85 = int32(15940126)
														v86 = int32(7)
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 4))) = v86
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 4))) = v85
												v89 = int32(6)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 1))) = uint8(v89)
											} else {
												if v61 == int32(2058777635) {
													v83 = int32(15940136)
													v85 = v83
													v86 = int32(9)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 4))) = v86
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 4))) = v85
													v89 = int32(6)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 1))) = uint8(v89)
												} else {
													if v61 == int32(2140104148) {
														v85 = int32(15940133)
														v86 = int32(3)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 4))) = v86
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 4))) = v85
														v89 = int32(6)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 1))) = uint8(v89)
													} else {
														if v61 != int32(2147483647) {
															v85 = v20
															v86 = v20
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 4))) = v86
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 4))) = v85
															v89 = int32(6)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 1))) = uint8(v89)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 72, 4))) = int32(2)
														}
													}
												}
											}
											v96 = F_GetASN_Items(m, int32(15940720), v42, int32(4), int32(1), l0, l1, l3)
											mBase = m.M
											v97 = int32(-140)
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if v98 != l3 {
												v119 = v97
											} else {
												if v96 != 0 {
													v119 = v97
												} else {
													v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
													if v101 == int32(2147483647) {
														v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 76, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v104
													} else {
													}
													v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
													v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
													if v106+v107-(v109+l0) != l3-v57 {
														v119 = v97
													} else {
														v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 96, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v113
														v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 92, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v115
														v119 = int32(0)
													}
												}
											}
										}
									}
								}
							}
						}
					}
					m.G0 = v42 + int32(112)
					if v119 != 0 {
						v204 = v119
					} else {
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4)))
						if base.Ui32(int32(65)) < base.Ui32(v126) {
							v134 = int32(65)
							if base.Ui32(v134) < base.Ui32(v126) {
								v204 = int32(-132)
							} else {
								v138 = v134
								v141 = int32(-173)
								if base.Ui32(v138) < base.Ui32(int32(32)) {
									v198 = v141
									v201 = v198
								} else {
									if v9 == int32(0) {
										v198 = v141
										v201 = v198
									} else {
										if l2 == int32(0) {
											v198 = v141
											v201 = v198
										} else {
											v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
											if v138 != int32(33) {
												if base.B2i32(v148&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v138)) != 0 {
													v182 = F_ge_compress_key(m, l2, v9+int32(1), v9+int32(33), int32(32))
													mBase = m.M
													if v182 != 0 {
														v192 = v182
														v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
														v195 = v193 & int32(253)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
														v198 = v192
														v201 = v198
													} else {
														v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
														v187 = v185 | int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
														v189 = F_wc_ed25519_check_key(m, l2)
														mBase = m.M
														if v189 != 0 {
															v192 = v189
															v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v195 = v193 & int32(253)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
															v198 = v192
															v201 = v198
														} else {
															v201 = int32(0)
														}
													}
												} else {
													if v138 != int32(32) {
														v192 = int32(-173)
														v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
														v195 = v193 & int32(253)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
														v198 = v192
														v201 = v198
													} else {
														v167 = v9
														v169 = int32(16)
														v173 = int32(0)
														v170, v170__h, v174, v174__h = base.Simd_p_fx51(m, v167, v169, l2, v173)
														v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
														v187 = v185 | int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
														v189 = F_wc_ed25519_check_key(m, l2)
														mBase = m.M
														if v189 != 0 {
															v192 = v189
															v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v195 = v193 & int32(253)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
															v198 = v192
															v201 = v198
														} else {
															v201 = int32(0)
														}
													}
												}
											} else {
												if v148&int32(255) != int32(64) {
													if base.B2i32(v148&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v138)) != 0 {
														v182 = F_ge_compress_key(m, l2, v9+int32(1), v9+int32(33), int32(32))
														mBase = m.M
														if v182 != 0 {
															v192 = v182
															v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v195 = v193 & int32(253)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
															v198 = v192
															v201 = v198
														} else {
															v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v187 = v185 | int32(2)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
															v189 = F_wc_ed25519_check_key(m, l2)
															mBase = m.M
															if v189 != 0 {
																v192 = v189
																v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
																v195 = v193 & int32(253)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
																v198 = v192
																v201 = v198
															} else {
																v201 = int32(0)
															}
														}
													} else {
														if v138 != int32(32) {
															v192 = int32(-173)
															v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v195 = v193 & int32(253)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
															v198 = v192
															v201 = v198
														} else {
															v167 = v9
															v169 = int32(16)
															v173 = int32(0)
															v170, v170__h, v174, v174__h = base.Simd_p_fx51(m, v167, v169, l2, v173)
															v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v187 = v185 | int32(2)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
															v189 = F_wc_ed25519_check_key(m, l2)
															mBase = m.M
															if v189 != 0 {
																v192 = v189
																v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
																v195 = v193 & int32(253)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
																v198 = v192
																v201 = v198
															} else {
																v201 = int32(0)
															}
														}
													}
												} else {
													v167 = v9 + int32(1)
													v169 = int32(16)
													v173 = int32(0)
													v170, v170__h, v174, v174__h = base.Simd_p_fx51(m, v167, v169, l2, v173)
													v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
													v187 = v185 | int32(2)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
													v189 = F_wc_ed25519_check_key(m, l2)
													mBase = m.M
													if v189 != 0 {
														v192 = v189
														v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
														v195 = v193 & int32(253)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
														v198 = v192
														v201 = v198
													} else {
														v201 = int32(0)
													}
												}
											}
										}
									}
								}
								v204 = v201
							}
						} else {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
							if v129 == int32(0) {
								v134 = int32(65)
								if base.Ui32(v134) < base.Ui32(v126) {
									v204 = int32(-132)
								} else {
									v138 = v134
									v141 = int32(-173)
									if base.Ui32(v138) < base.Ui32(int32(32)) {
										v198 = v141
										v201 = v198
									} else {
										if v9 == int32(0) {
											v198 = v141
											v201 = v198
										} else {
											if l2 == int32(0) {
												v198 = v141
												v201 = v198
											} else {
												v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
												if v138 != int32(33) {
													if base.B2i32(v148&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v138)) != 0 {
														v182 = F_ge_compress_key(m, l2, v9+int32(1), v9+int32(33), int32(32))
														mBase = m.M
														if v182 != 0 {
															v192 = v182
															v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v195 = v193 & int32(253)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
															v198 = v192
															v201 = v198
														} else {
															v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v187 = v185 | int32(2)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
															v189 = F_wc_ed25519_check_key(m, l2)
															mBase = m.M
															if v189 != 0 {
																v192 = v189
																v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
																v195 = v193 & int32(253)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
																v198 = v192
																v201 = v198
															} else {
																v201 = int32(0)
															}
														}
													} else {
														if v138 != int32(32) {
															v192 = int32(-173)
															v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v195 = v193 & int32(253)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
															v198 = v192
															v201 = v198
														} else {
															v167 = v9
															v169 = int32(16)
															v173 = int32(0)
															v170, v170__h, v174, v174__h = base.Simd_p_fx51(m, v167, v169, l2, v173)
															v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v187 = v185 | int32(2)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
															v189 = F_wc_ed25519_check_key(m, l2)
															mBase = m.M
															if v189 != 0 {
																v192 = v189
																v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
																v195 = v193 & int32(253)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
																v198 = v192
																v201 = v198
															} else {
																v201 = int32(0)
															}
														}
													}
												} else {
													if v148&int32(255) != int32(64) {
														if base.B2i32(v148&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v138)) != 0 {
															v182 = F_ge_compress_key(m, l2, v9+int32(1), v9+int32(33), int32(32))
															mBase = m.M
															if v182 != 0 {
																v192 = v182
																v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
																v195 = v193 & int32(253)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
																v198 = v192
																v201 = v198
															} else {
																v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
																v187 = v185 | int32(2)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
																v189 = F_wc_ed25519_check_key(m, l2)
																mBase = m.M
																if v189 != 0 {
																	v192 = v189
																	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
																	v195 = v193 & int32(253)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
																	v198 = v192
																	v201 = v198
																} else {
																	v201 = int32(0)
																}
															}
														} else {
															if v138 != int32(32) {
																v192 = int32(-173)
																v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
																v195 = v193 & int32(253)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
																v198 = v192
																v201 = v198
															} else {
																v167 = v9
																v169 = int32(16)
																v173 = int32(0)
																v170, v170__h, v174, v174__h = base.Simd_p_fx51(m, v167, v169, l2, v173)
																v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
																v187 = v185 | int32(2)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
																v189 = F_wc_ed25519_check_key(m, l2)
																mBase = m.M
																if v189 != 0 {
																	v192 = v189
																	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
																	v195 = v193 & int32(253)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
																	v198 = v192
																	v201 = v198
																} else {
																	v201 = int32(0)
																}
															}
														}
													} else {
														v167 = v9 + int32(1)
														v169 = int32(16)
														v173 = int32(0)
														v170, v170__h, v174, v174__h = base.Simd_p_fx51(m, v167, v169, l2, v173)
														v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
														v187 = v185 | int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
														v189 = F_wc_ed25519_check_key(m, l2)
														mBase = m.M
														if v189 != 0 {
															v192 = v189
															v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v195 = v193 & int32(253)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
															v198 = v192
															v201 = v198
														} else {
															v201 = int32(0)
														}
													}
												}
											}
										}
									}
									v204 = v201
								}
							} else {
								if v126 != 0 {
									base.MemoryCopy(m, v9, v129, v126)
								} else {
								}
								v138 = v126
								v141 = int32(-173)
								if base.Ui32(v138) < base.Ui32(int32(32)) {
									v198 = v141
									v201 = v198
								} else {
									if v9 == int32(0) {
										v198 = v141
										v201 = v198
									} else {
										if l2 == int32(0) {
											v198 = v141
											v201 = v198
										} else {
											v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
											if v138 != int32(33) {
												if base.B2i32(v148&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v138)) != 0 {
													v182 = F_ge_compress_key(m, l2, v9+int32(1), v9+int32(33), int32(32))
													mBase = m.M
													if v182 != 0 {
														v192 = v182
														v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
														v195 = v193 & int32(253)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
														v198 = v192
														v201 = v198
													} else {
														v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
														v187 = v185 | int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
														v189 = F_wc_ed25519_check_key(m, l2)
														mBase = m.M
														if v189 != 0 {
															v192 = v189
															v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v195 = v193 & int32(253)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
															v198 = v192
															v201 = v198
														} else {
															v201 = int32(0)
														}
													}
												} else {
													if v138 != int32(32) {
														v192 = int32(-173)
														v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
														v195 = v193 & int32(253)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
														v198 = v192
														v201 = v198
													} else {
														v167 = v9
														v169 = int32(16)
														v173 = int32(0)
														v170, v170__h, v174, v174__h = base.Simd_p_fx51(m, v167, v169, l2, v173)
														v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
														v187 = v185 | int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
														v189 = F_wc_ed25519_check_key(m, l2)
														mBase = m.M
														if v189 != 0 {
															v192 = v189
															v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v195 = v193 & int32(253)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
															v198 = v192
															v201 = v198
														} else {
															v201 = int32(0)
														}
													}
												}
											} else {
												if v148&int32(255) != int32(64) {
													if base.B2i32(v148&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v138)) != 0 {
														v182 = F_ge_compress_key(m, l2, v9+int32(1), v9+int32(33), int32(32))
														mBase = m.M
														if v182 != 0 {
															v192 = v182
															v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v195 = v193 & int32(253)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
															v198 = v192
															v201 = v198
														} else {
															v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v187 = v185 | int32(2)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
															v189 = F_wc_ed25519_check_key(m, l2)
															mBase = m.M
															if v189 != 0 {
																v192 = v189
																v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
																v195 = v193 & int32(253)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
																v198 = v192
																v201 = v198
															} else {
																v201 = int32(0)
															}
														}
													} else {
														if v138 != int32(32) {
															v192 = int32(-173)
															v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v195 = v193 & int32(253)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
															v198 = v192
															v201 = v198
														} else {
															v167 = v9
															v169 = int32(16)
															v173 = int32(0)
															v170, v170__h, v174, v174__h = base.Simd_p_fx51(m, v167, v169, l2, v173)
															v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
															v187 = v185 | int32(2)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
															v189 = F_wc_ed25519_check_key(m, l2)
															mBase = m.M
															if v189 != 0 {
																v192 = v189
																v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
																v195 = v193 & int32(253)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
																v198 = v192
																v201 = v198
															} else {
																v201 = int32(0)
															}
														}
													}
												} else {
													v167 = v9 + int32(1)
													v169 = int32(16)
													v173 = int32(0)
													v170, v170__h, v174, v174__h = base.Simd_p_fx51(m, v167, v169, l2, v173)
													v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
													v187 = v185 | int32(2)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v187)
													v189 = F_wc_ed25519_check_key(m, l2)
													mBase = m.M
													if v189 != 0 {
														v192 = v189
														v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
														v195 = v193 & int32(253)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v195)
														v198 = v192
														v201 = v198
													} else {
														v201 = int32(0)
													}
												}
											}
										}
									}
								}
								v204 = v201
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v9 + int32(80)
	return v204
}
func F_wc_GetDateAsCalendarTime(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	v5 = int32(0)
	v6 = m.G0
	v7 = int32(16)
	v8 = v6 - v7
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v5
	v14 = F_ExtractDate(m, l0, l2, l3, v8+int32(12), l1)
	mBase = m.M
	m.G0 = v8 + v7
	if v14 != 0 {
		v20 = v5
	} else {
		v20 = int32(-153)
	}
	return v20
}
func F_wc_GetDecodedCertIssuer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v6 = int32(-173)
	if l0 == int32(0) {
		v24 = v6
	} else {
		if l2 == int32(0) {
			v24 = v6
		} else {
			v12 = l0 + int32(117)
			v13 = F_strlen(m, v12)
			mBase = m.M
			if l1 != 0 {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if base.Ui32(v15) < base.Ui32(v13) {
					v24 = int32(-132)
				} else {
					if v13 != 0 {
						base.MemoryCopy(m, l1, v12, v13)
					} else {
					}
					v21 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v13
					v24 = v21
				}
			} else {
				v21 = int32(-202)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v13
				v24 = v21
			}
		}
	}
	return v24
}
func F_wc_GetDecodedCertSubject(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v6 = int32(-173)
	if l0 == int32(0) {
		v24 = v6
	} else {
		if l2 == int32(0) {
			v24 = v6
		} else {
			v12 = l0 + int32(477)
			v13 = F_strlen(m, v12)
			mBase = m.M
			if l1 != 0 {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if base.Ui32(v15) < base.Ui32(v13) {
					v24 = int32(-132)
				} else {
					if v13 != 0 {
						base.MemoryCopy(m, l1, v12, v13)
					} else {
					}
					v21 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v13
					v24 = v21
				}
			} else {
				v21 = int32(-202)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v13
				v24 = v21
			}
		}
	}
	return v24
}
func F_wc_HmacFree(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	if l0 != 0 {
		v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
		switch v2 - int32(5) {
		case 0:
			if l0 != 0 {
				v7 = base.AtomicFence(m)
				v9 = l0 & int32(3)
				if v9 == int32(0) {
					base.MemoryFill(m, l0, int32(0), int32(112))
				} else {
					v16 = int32(4) - v9
					if v16 != 0 {
						base.MemoryFill(m, l0, int32(0), v16)
					} else {
					}
					v19 = l0 + v16
					v20 = int32(0)
					base.MemoryFill(m, v19, v20, int32(108))
					if v9 == v20 {
					} else {
						if v9 == int32(0) {
						} else {
							base.MemoryFill(m, v19+int32(108), int32(0), v9)
						}
					}
				}
				v33 = base.AtomicFence(m)
			} else {
			}
		case 1:
			if l0 != 0 {
				v39 = base.AtomicFence(m)
				v41 = l0 & int32(3)
				if v41 == int32(0) {
					base.MemoryFill(m, l0, int32(0), int32(112))
				} else {
					v48 = int32(4) - v41
					if v48 != 0 {
						base.MemoryFill(m, l0, int32(0), v48)
					} else {
					}
					v51 = l0 + v48
					v52 = int32(0)
					base.MemoryFill(m, v51, v52, int32(108))
					if v41 == v52 {
					} else {
						if v41 == int32(0) {
						} else {
							base.MemoryFill(m, v51+int32(108), int32(0), v41)
						}
					}
				}
				v65 = base.AtomicFence(m)
			} else {
			}
		case 2:
			if l0 != 0 {
				v71 = base.AtomicFence(m)
				v73 = l0 & int32(3)
				if v73 == int32(0) {
					base.MemoryFill(m, l0, int32(0), int32(224))
				} else {
					v80 = int32(4) - v73
					if v80 != 0 {
						base.MemoryFill(m, l0, int32(0), v80)
					} else {
					}
					v83 = l0 + v80
					v84 = int32(0)
					base.MemoryFill(m, v83, v84, int32(220))
					if v73 == v84 {
					} else {
						if v73 == int32(0) {
						} else {
							base.MemoryFill(m, v83+int32(220), int32(0), v73)
						}
					}
				}
				v97 = base.AtomicFence(m)
			} else {
			}
		case 3:
			if l0 != 0 {
				v103 = base.AtomicFence(m)
				v105 = l0 & int32(3)
				if v105 == int32(0) {
					base.MemoryFill(m, l0, int32(0), int32(224))
				} else {
					v112 = int32(4) - v105
					if v112 != 0 {
						base.MemoryFill(m, l0, int32(0), v112)
					} else {
					}
					v115 = l0 + v112
					v116 = int32(0)
					base.MemoryFill(m, v115, v116, int32(220))
					if v105 == v116 {
					} else {
						if v105 == int32(0) {
						} else {
							base.MemoryFill(m, v115+int32(220), int32(0), v105)
						}
					}
				}
				v129 = base.AtomicFence(m)
			} else {
			}
		default:
		}
		v133 = base.AtomicFence(m)
		base.MemoryFill(m, l0, int32(0), int32(552))
		v137 = base.AtomicFence(m)
	} else {
	}
	return
}
func F_wc_HmacSizeByType(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v5 = l0 - int32(3)
	if base.Ui32(v5) <= base.Ui32(int32(5)) {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(15988472))), 0, 1))))
		v11 = v10
	} else {
		v11 = int32(-173)
	}
	return v11
}
func F_wc_InitRng_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = int32(0)
	v6 = F__InitRng(m, l0, v4, v4, l1)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wc_InitSha512_1(m *base.Module, l0 int32) int32 {
	var v8 int32
	_ = v8
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = int32(0)
		base.MemoryFill(m, l0-int32(-64), v8, int32(160))
		v11, v11__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
		base.Simd_p_v128_store(m, l0, int32(48), v11, v11__h)
		v14, v14__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
		base.Simd_p_v128_store(m, l0, int32(32), v14, v14__h)
		v17, v17__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
		base.Simd_p_v128_store(m, l0, int32(16), v17, v17__h)
		v20, v20__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
		base.Simd_p_v128_store(m, l0, v8, v20, v20__h)
		v23, v23__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(200), v23, v23__h)
		return v8
	}
}
func F_wc_KeyPemToDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(144)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = v6
	v14 = int32(-173)
	if l0 == v6 {
		v149 = v14
		m.G0 = v10 + int32(144)
		return v149
	} else {
		v17 = int32(0)
		if l3 <= v17 {
			v20 = l2
		} else {
			v20 = v17
		}
		if v20 != 0 {
			v149 = v14
			m.G0 = v10 + int32(144)
			return v149
		} else {
			v21 = int32(0)
			v22 = int32(140)
			base.MemoryFill(m, v10, v21, v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l4
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(747)
			v32 = F_PemToDer(m, l0, l1, int32(1), v10+v22, v21, v10, v21)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4)))
				if v32 < int32(0) {
					if v36 == int32(0) {
						v149 = v32
						m.G0 = v10 + int32(144)
						return v149
					} else {
						v52 = v32
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
						v54 = int32(1)
						if base.Ui32(v54) < base.Ui32(v53-v54) {
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							if v58 == int32(0) {
							} else {
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
								v62 = base.AtomicFence(m)
								if v58&int32(3) == int32(0) {
									v112 = v61
									v113 = v58
									if base.Ui32(int32(4)) <= base.Ui32(v112) {
										v118 = v112 & int32(-4)
										if v118 != 0 {
											base.MemoryFill(m, v113, int32(0), v118)
										} else {
										}
										v124 = v112 & int32(3)
										v125 = v113 + v118
									} else {
										v124 = v112
										v125 = v113
									}
									if v124 == int32(0) {
									} else {
										if v124 == int32(0) {
										} else {
											base.MemoryFill(m, v125, int32(0), v124)
										}
									}
									v133 = base.AtomicFence(m)
								} else {
									if v61 == int32(0) {
									} else {
										v69 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v69)
										v71 = int32(1)
										v72 = v61 - v71
										v74 = v58 + v71
										if v74&int32(3) == v69 {
											v112 = v72
											v113 = v74
											if base.Ui32(int32(4)) <= base.Ui32(v112) {
												v118 = v112 & int32(-4)
												if v118 != 0 {
													base.MemoryFill(m, v113, int32(0), v118)
												} else {
												}
												v124 = v112 & int32(3)
												v125 = v113 + v118
											} else {
												v124 = v112
												v125 = v113
											}
											if v124 == int32(0) {
											} else {
												if v124 == int32(0) {
												} else {
													base.MemoryFill(m, v125, int32(0), v124)
												}
											}
											v133 = base.AtomicFence(m)
										} else {
											if v72 == int32(0) {
											} else {
												v81 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 1))) = uint8(v81)
												v83 = int32(2)
												v84 = v61 - v83
												v86 = v58 + v83
												if v86&int32(3) == v81 {
													v112 = v84
													v113 = v86
													if base.Ui32(int32(4)) <= base.Ui32(v112) {
														v118 = v112 & int32(-4)
														if v118 != 0 {
															base.MemoryFill(m, v113, int32(0), v118)
														} else {
														}
														v124 = v112 & int32(3)
														v125 = v113 + v118
													} else {
														v124 = v112
														v125 = v113
													}
													if v124 == int32(0) {
													} else {
														if v124 == int32(0) {
														} else {
															base.MemoryFill(m, v125, int32(0), v124)
														}
													}
													v133 = base.AtomicFence(m)
												} else {
													if v84 == int32(0) {
													} else {
														v93 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 2, 1))) = uint8(v93)
														v95 = int32(3)
														v96 = v61 - v95
														v98 = v58 + v95
														if v98&v95 == v93 {
															v112 = v96
															v113 = v98
															if base.Ui32(int32(4)) <= base.Ui32(v112) {
																v118 = v112 & int32(-4)
																if v118 != 0 {
																	base.MemoryFill(m, v113, int32(0), v118)
																} else {
																}
																v124 = v112 & int32(3)
																v125 = v113 + v118
															} else {
																v124 = v112
																v125 = v113
															}
															if v124 == int32(0) {
															} else {
																if v124 == int32(0) {
																} else {
																	base.MemoryFill(m, v125, int32(0), v124)
																}
															}
															v133 = base.AtomicFence(m)
														} else {
															if v96 == int32(0) {
															} else {
																v105 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 3, 1))) = uint8(v105)
																v107 = int32(4)
																v112 = v61 - v107
																v113 = v58 + v107
																if base.Ui32(int32(4)) <= base.Ui32(v112) {
																	v118 = v112 & int32(-4)
																	if v118 != 0 {
																		base.MemoryFill(m, v113, int32(0), v118)
																	} else {
																	}
																	v124 = v112 & int32(3)
																	v125 = v113 + v118
																} else {
																	v124 = v112
																	v125 = v113
																}
																if v124 == int32(0) {
																} else {
																	if v124 == int32(0) {
																	} else {
																		base.MemoryFill(m, v125, int32(0), v124)
																	}
																}
																v133 = base.AtomicFence(m)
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
						v138 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = v138
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v138
						F_wolfSSL_Free(m, v36)
						mBase = m.M
						v143 = m.ExcPending
						if v143 != 0 {
							return int32(0)
						} else {
							v149 = v52
							m.G0 = v10 + int32(144)
							return v149
						}
					}
				} else {
					if v36 == int32(0) {
						if v36 == int32(0) {
							v149 = v32
							m.G0 = v10 + int32(144)
							return v149
						} else {
							v52 = v32
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
							v54 = int32(1)
							if base.Ui32(v54) < base.Ui32(v53-v54) {
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
								if v58 == int32(0) {
								} else {
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
									v62 = base.AtomicFence(m)
									if v58&int32(3) == int32(0) {
										v112 = v61
										v113 = v58
										if base.Ui32(int32(4)) <= base.Ui32(v112) {
											v118 = v112 & int32(-4)
											if v118 != 0 {
												base.MemoryFill(m, v113, int32(0), v118)
											} else {
											}
											v124 = v112 & int32(3)
											v125 = v113 + v118
										} else {
											v124 = v112
											v125 = v113
										}
										if v124 == int32(0) {
										} else {
											if v124 == int32(0) {
											} else {
												base.MemoryFill(m, v125, int32(0), v124)
											}
										}
										v133 = base.AtomicFence(m)
									} else {
										if v61 == int32(0) {
										} else {
											v69 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v69)
											v71 = int32(1)
											v72 = v61 - v71
											v74 = v58 + v71
											if v74&int32(3) == v69 {
												v112 = v72
												v113 = v74
												if base.Ui32(int32(4)) <= base.Ui32(v112) {
													v118 = v112 & int32(-4)
													if v118 != 0 {
														base.MemoryFill(m, v113, int32(0), v118)
													} else {
													}
													v124 = v112 & int32(3)
													v125 = v113 + v118
												} else {
													v124 = v112
													v125 = v113
												}
												if v124 == int32(0) {
												} else {
													if v124 == int32(0) {
													} else {
														base.MemoryFill(m, v125, int32(0), v124)
													}
												}
												v133 = base.AtomicFence(m)
											} else {
												if v72 == int32(0) {
												} else {
													v81 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 1))) = uint8(v81)
													v83 = int32(2)
													v84 = v61 - v83
													v86 = v58 + v83
													if v86&int32(3) == v81 {
														v112 = v84
														v113 = v86
														if base.Ui32(int32(4)) <= base.Ui32(v112) {
															v118 = v112 & int32(-4)
															if v118 != 0 {
																base.MemoryFill(m, v113, int32(0), v118)
															} else {
															}
															v124 = v112 & int32(3)
															v125 = v113 + v118
														} else {
															v124 = v112
															v125 = v113
														}
														if v124 == int32(0) {
														} else {
															if v124 == int32(0) {
															} else {
																base.MemoryFill(m, v125, int32(0), v124)
															}
														}
														v133 = base.AtomicFence(m)
													} else {
														if v84 == int32(0) {
														} else {
															v93 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 2, 1))) = uint8(v93)
															v95 = int32(3)
															v96 = v61 - v95
															v98 = v58 + v95
															if v98&v95 == v93 {
																v112 = v96
																v113 = v98
																if base.Ui32(int32(4)) <= base.Ui32(v112) {
																	v118 = v112 & int32(-4)
																	if v118 != 0 {
																		base.MemoryFill(m, v113, int32(0), v118)
																	} else {
																	}
																	v124 = v112 & int32(3)
																	v125 = v113 + v118
																} else {
																	v124 = v112
																	v125 = v113
																}
																if v124 == int32(0) {
																} else {
																	if v124 == int32(0) {
																	} else {
																		base.MemoryFill(m, v125, int32(0), v124)
																	}
																}
																v133 = base.AtomicFence(m)
															} else {
																if v96 == int32(0) {
																} else {
																	v105 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 3, 1))) = uint8(v105)
																	v107 = int32(4)
																	v112 = v61 - v107
																	v113 = v58 + v107
																	if base.Ui32(int32(4)) <= base.Ui32(v112) {
																		v118 = v112 & int32(-4)
																		if v118 != 0 {
																			base.MemoryFill(m, v113, int32(0), v118)
																		} else {
																		}
																		v124 = v112 & int32(3)
																		v125 = v113 + v118
																	} else {
																		v124 = v112
																		v125 = v113
																	}
																	if v124 == int32(0) {
																	} else {
																		if v124 == int32(0) {
																		} else {
																			base.MemoryFill(m, v125, int32(0), v124)
																		}
																	}
																	v133 = base.AtomicFence(m)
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
							v138 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = v138
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v138
							F_wolfSSL_Free(m, v36)
							mBase = m.M
							v143 = m.ExcPending
							if v143 != 0 {
								return int32(0)
							} else {
								v149 = v52
								m.G0 = v10 + int32(144)
								return v149
							}
						}
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
						if l2 == int32(0) {
							v52 = v41
						} else {
							if base.Ui32(l3) < base.Ui32(v41) {
								v52 = int32(-173)
							} else {
								if v41 != 0 {
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
									base.MemoryCopy(m, l2, v46, v41)
								} else {
								}
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
								v52 = v48
							}
						}
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
						v54 = int32(1)
						if base.Ui32(v54) < base.Ui32(v53-v54) {
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							if v58 == int32(0) {
							} else {
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
								v62 = base.AtomicFence(m)
								if v58&int32(3) == int32(0) {
									v112 = v61
									v113 = v58
									if base.Ui32(int32(4)) <= base.Ui32(v112) {
										v118 = v112 & int32(-4)
										if v118 != 0 {
											base.MemoryFill(m, v113, int32(0), v118)
										} else {
										}
										v124 = v112 & int32(3)
										v125 = v113 + v118
									} else {
										v124 = v112
										v125 = v113
									}
									if v124 == int32(0) {
									} else {
										if v124 == int32(0) {
										} else {
											base.MemoryFill(m, v125, int32(0), v124)
										}
									}
									v133 = base.AtomicFence(m)
								} else {
									if v61 == int32(0) {
									} else {
										v69 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v69)
										v71 = int32(1)
										v72 = v61 - v71
										v74 = v58 + v71
										if v74&int32(3) == v69 {
											v112 = v72
											v113 = v74
											if base.Ui32(int32(4)) <= base.Ui32(v112) {
												v118 = v112 & int32(-4)
												if v118 != 0 {
													base.MemoryFill(m, v113, int32(0), v118)
												} else {
												}
												v124 = v112 & int32(3)
												v125 = v113 + v118
											} else {
												v124 = v112
												v125 = v113
											}
											if v124 == int32(0) {
											} else {
												if v124 == int32(0) {
												} else {
													base.MemoryFill(m, v125, int32(0), v124)
												}
											}
											v133 = base.AtomicFence(m)
										} else {
											if v72 == int32(0) {
											} else {
												v81 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 1))) = uint8(v81)
												v83 = int32(2)
												v84 = v61 - v83
												v86 = v58 + v83
												if v86&int32(3) == v81 {
													v112 = v84
													v113 = v86
													if base.Ui32(int32(4)) <= base.Ui32(v112) {
														v118 = v112 & int32(-4)
														if v118 != 0 {
															base.MemoryFill(m, v113, int32(0), v118)
														} else {
														}
														v124 = v112 & int32(3)
														v125 = v113 + v118
													} else {
														v124 = v112
														v125 = v113
													}
													if v124 == int32(0) {
													} else {
														if v124 == int32(0) {
														} else {
															base.MemoryFill(m, v125, int32(0), v124)
														}
													}
													v133 = base.AtomicFence(m)
												} else {
													if v84 == int32(0) {
													} else {
														v93 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 2, 1))) = uint8(v93)
														v95 = int32(3)
														v96 = v61 - v95
														v98 = v58 + v95
														if v98&v95 == v93 {
															v112 = v96
															v113 = v98
															if base.Ui32(int32(4)) <= base.Ui32(v112) {
																v118 = v112 & int32(-4)
																if v118 != 0 {
																	base.MemoryFill(m, v113, int32(0), v118)
																} else {
																}
																v124 = v112 & int32(3)
																v125 = v113 + v118
															} else {
																v124 = v112
																v125 = v113
															}
															if v124 == int32(0) {
															} else {
																if v124 == int32(0) {
																} else {
																	base.MemoryFill(m, v125, int32(0), v124)
																}
															}
															v133 = base.AtomicFence(m)
														} else {
															if v96 == int32(0) {
															} else {
																v105 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 3, 1))) = uint8(v105)
																v107 = int32(4)
																v112 = v61 - v107
																v113 = v58 + v107
																if base.Ui32(int32(4)) <= base.Ui32(v112) {
																	v118 = v112 & int32(-4)
																	if v118 != 0 {
																		base.MemoryFill(m, v113, int32(0), v118)
																	} else {
																	}
																	v124 = v112 & int32(3)
																	v125 = v113 + v118
																} else {
																	v124 = v112
																	v125 = v113
																}
																if v124 == int32(0) {
																} else {
																	if v124 == int32(0) {
																	} else {
																		base.MemoryFill(m, v125, int32(0), v124)
																	}
																}
																v133 = base.AtomicFence(m)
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
						v138 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = v138
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v138
						F_wolfSSL_Free(m, v36)
						mBase = m.M
						v143 = m.ExcPending
						if v143 != 0 {
							return int32(0)
						} else {
							v149 = v52
							m.G0 = v10 + int32(144)
							return v149
						}
					}
				}
			}
		}
	}
}
func F_wc_LoggingCleanup(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v40 int32
	_ = v40
	v6 = F___pthread_mutex_lock(m, int32(18998096))
	mBase = m.M
	if v6 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v7 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v7 = int32(-106)
	goto L4
L3:
	;
	v7 = int32(0)
	goto L4
L4:
	;
	goto L1
L5:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4)))
	if v11 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	return int32(0)
L8:
	;
	v12 = v11
	goto L11
L9:
	;
	goto L10
L10:
	;
	v22 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998080, 0, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998088, 0, 4))) = v22
	v40 = F___pthread_mutex_unlock(m, int32(18998096))
	mBase = m.M
	goto L17
L11:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	F_wolfSSL_Free(m, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	if v14 != 0 {
		v12 = v14
		goto L11
	} else {
		goto L15
	}
L15:
	;
	goto L12
L16:
	;
	goto L7
L17:
	;
	goto L19
L19:
	;
	goto L16
}
func F_wc_Md5Copy(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	v4 = int32(-173)
	if l0 == int32(0) {
		v12 = v4
	} else {
		if l1 == int32(0) {
			v12 = v4
		} else {
			base.MemoryCopy(m, l1, l0, int32(96))
			v12 = int32(0)
		}
	}
	return v12
}
func F_wc_Md5Hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v103, v103__h uint64
	_, _ = v103, v103__h
	var v106 int32
	_ = v106
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v110 int32
	_ = v110
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v114 int32
	_ = v114
	var v115, v115__h uint64
	_, _ = v115, v115__h
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212, v212__h uint64
	_, _ = v212, v212__h
	var v213 int32
	_ = v213
	var v219, v219__h uint64
	_, _ = v219, v219__h
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(96)
	m.G0 = v8
	if v8 == v4 {
		v24 = int32(-173)
	} else {
		v15, v15__h = 0xefcdab8967452301, 0x1032547698badcfe
		base.Simd_p_v128_store(m, v8, int32(76), v15, v15__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 92, 4))) = v4
		v19 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v19
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = int64(0)
		v24 = v19
	}
	if v24 == int32(0) {
		v32 = m.G0
		v34 = v32 - int32(16)
		m.G0 = v34
		v36 = int32(-173)
		if v8 == int32(0) {
			v144 = v36
		} else {
			if l1 != 0 {
				v40 = l0
			} else {
				v40 = int32(1)
			}
			if v40 == int32(0) {
				v144 = v36
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				if base.Ui32(int32(63)) < base.Ui32(v44) {
					v144 = int32(-132)
				} else {
					v47 = int32(0)
					if l0|l1 == v47 {
						v144 = v47
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						v52 = v51 + l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v52
						if base.Ui32(v52) < base.Ui32(v51) {
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v55 + int32(1)
						} else {
						}
						v60 = v8 + int32(12)
						if v44 == int32(0) {
							v88 = l0
							v89 = l1
						} else {
							v66 = int32(64) - v44
							if base.Ui32(v66) <= base.Ui32(l1) {
								v68 = int32(-1)
							} else {
								v68 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = v68
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
							v76 = v70&v66 | l1&(v72^int32(-1))
							if v76 != 0 {
								base.MemoryCopy(m, v60+v44, l0, v76)
							} else {
							}
							v79 = v76 + v44
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v79
							v81 = l1 - v76
							v82 = l0 + v76
							if v79 != int32(64) {
								v88 = v82
								v89 = v81
							} else {
								F_Transform_1(m, v8, v60)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(0)
								v88 = v82
								v89 = v81
							}
						}
						if base.Ui32(int32(64)) <= base.Ui32(v89) {
							v95 = v88
							v96 = v89
							for {
								v102 = int32(48)
								v106 = int32(32)
								v110 = int32(16)
								v114 = int32(0)
								base.Simd_p_fx23(m, v95, v60)
								F_Transform_1(m, v8, v60)
								mBase = m.M
								v119 = int32(-64)
								v120 = v95 - v119
								v122 = v96 + v119
								if base.Ui32(int32(63)) < base.Ui32(v122) {
									v95 = v120
									v96 = v122
									continue
								} else {
									break
								}
								break
							}
							v126 = v120
							v127 = v122
						} else {
							v126 = v88
							v127 = v89
						}
						if v127 == int32(0) {
							v144 = v47
						} else {
							if v127 != 0 {
								base.MemoryCopy(m, v60, v126, v127)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v127
							v144 = v47
						}
					}
				}
			}
		}
		m.G0 = v34 + int32(16)
		if v144 == int32(0) {
			v154 = int32(-173)
			if v8 == int32(0) {
				v224 = v154
			} else {
				if l2 == int32(0) {
					v224 = v154
				} else {
					v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
					if base.Ui32(int32(63)) < base.Ui32(v160) {
						v224 = int32(-132)
					} else {
						v164 = v8 + int32(12)
						v166 = int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+v160)), 0, 1))) = uint8(v166)
						v169 = v160 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v169
						if base.Ui32(int32(56)) <= base.Ui32(v160) {
							if v160 == int32(63) {
							} else {
								v176 = v160 ^ int32(63)
								if v176 == int32(0) {
								} else {
									base.MemoryFill(m, v169+v164, int32(0), v176)
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(64)
							F_Transform_1(m, v8, v164)
							mBase = m.M
							v186 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v186
							v189 = v186
						} else {
							v189 = v169
						}
						v193 = int32(56) - v189
						if v193 != 0 {
							base.MemoryFill(m, v189+v164, int32(0), v193)
						} else {
						}
						v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						v198 = int32(3)
						v199 = v197 << (uint(v198) % 32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = v199
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v199
						v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						v207 = v202<<(uint(v198)%32) | int32(base.Ui32(v197)>>(uint(int32(29))%32))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v207
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 4))) = v207
						F_Transform_1(m, v8, v164)
						mBase = m.M
						v211 = int32(76)
						v213 = int32(0)
						base.Simd_p_fx24(m, v8, l2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v213
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = int64(0)
						v219, v219__h = 0xefcdab8967452301, 0x1032547698badcfe
						base.Simd_p_v128_store(m, v8, v211, v219, v219__h)
						v224 = int32(0)
					}
				}
			}
			v226 = v224
		} else {
			v226 = v144
		}
		v227 = v226
	} else {
		v227 = v24
	}
	m.G0 = v8 + int32(96)
	return v227
}
func F_wc_Md5Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v105 int32
	_ = v105
	var v106, v106__h uint64
	_, _ = v106, v106__h
	var v109 int32
	_ = v109
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v113 int32
	_ = v113
	var v114, v114__h uint64
	_, _ = v114, v114__h
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211, v211__h uint64
	_, _ = v211, v211__h
	var v212 int32
	_ = v212
	var v218, v218__h uint64
	_, _ = v218, v218__h
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	v7 = m.G0
	v9 = v7 - int32(96)
	m.G0 = v9
	if v9 == int32(0) {
		v23 = int32(-173)
	} else {
		v14, v14__h = 0xefcdab8967452301, 0x1032547698badcfe
		base.Simd_p_v128_store(m, v9, int32(76), v14, v14__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = l3
		v18 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v18
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = int64(0)
		v23 = v18
	}
	if v23 == int32(0) {
		v31 = m.G0
		v33 = v31 - int32(16)
		m.G0 = v33
		v35 = int32(-173)
		if v9 == int32(0) {
			v143 = v35
		} else {
			if l1 != 0 {
				v39 = l0
			} else {
				v39 = int32(1)
			}
			if v39 == int32(0) {
				v143 = v35
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
				if base.Ui32(int32(63)) < base.Ui32(v43) {
					v143 = int32(-132)
				} else {
					v46 = int32(0)
					if l0|l1 == v46 {
						v143 = v46
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						v51 = v50 + l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v51
						if base.Ui32(v51) < base.Ui32(v50) {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v54 + int32(1)
						} else {
						}
						v59 = v9 + int32(12)
						if v43 == int32(0) {
							v87 = l0
							v88 = l1
						} else {
							v65 = int32(64) - v43
							if base.Ui32(v65) <= base.Ui32(l1) {
								v67 = int32(-1)
							} else {
								v67 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v67
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
							v75 = v69&v65 | l1&(v71^int32(-1))
							if v75 != 0 {
								base.MemoryCopy(m, v59+v43, l0, v75)
							} else {
							}
							v78 = v75 + v43
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v78
							v80 = l1 - v75
							v81 = l0 + v75
							if v78 != int32(64) {
								v87 = v81
								v88 = v80
							} else {
								F_Transform_1(m, v9, v59)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(0)
								v87 = v81
								v88 = v80
							}
						}
						if base.Ui32(int32(64)) <= base.Ui32(v88) {
							v94 = v87
							v95 = v88
							for {
								v101 = int32(48)
								v105 = int32(32)
								v109 = int32(16)
								v113 = int32(0)
								base.Simd_p_fx23(m, v94, v59)
								F_Transform_1(m, v9, v59)
								mBase = m.M
								v118 = int32(-64)
								v119 = v94 - v118
								v121 = v95 + v118
								if base.Ui32(int32(63)) < base.Ui32(v121) {
									v94 = v119
									v95 = v121
									continue
								} else {
									break
								}
								break
							}
							v125 = v119
							v126 = v121
						} else {
							v125 = v87
							v126 = v88
						}
						if v126 == int32(0) {
							v143 = v46
						} else {
							if v126 != 0 {
								base.MemoryCopy(m, v59, v125, v126)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v126
							v143 = v46
						}
					}
				}
			}
		}
		m.G0 = v33 + int32(16)
		if v143 == int32(0) {
			v153 = int32(-173)
			if v9 == int32(0) {
				v223 = v153
			} else {
				if l2 == int32(0) {
					v223 = v153
				} else {
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
					if base.Ui32(int32(63)) < base.Ui32(v159) {
						v223 = int32(-132)
					} else {
						v163 = v9 + int32(12)
						v165 = int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+v159)), 0, 1))) = uint8(v165)
						v168 = v159 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v168
						if base.Ui32(int32(56)) <= base.Ui32(v159) {
							if v159 == int32(63) {
							} else {
								v175 = v159 ^ int32(63)
								if v175 == int32(0) {
								} else {
									base.MemoryFill(m, v168+v163, int32(0), v175)
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(64)
							F_Transform_1(m, v9, v163)
							mBase = m.M
							v185 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v185
							v188 = v185
						} else {
							v188 = v168
						}
						v192 = int32(56) - v188
						if v192 != 0 {
							base.MemoryFill(m, v188+v163, int32(0), v192)
						} else {
						}
						v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						v197 = int32(3)
						v198 = v196 << (uint(v197) % 32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v198
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v198
						v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
						v206 = v201<<(uint(v197)%32) | int32(base.Ui32(v196)>>(uint(int32(29))%32))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v206
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v206
						F_Transform_1(m, v9, v163)
						mBase = m.M
						v210 = int32(76)
						v212 = int32(0)
						base.Simd_p_fx24(m, v9, l2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v212
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = int64(0)
						v218, v218__h = 0xefcdab8967452301, 0x1032547698badcfe
						base.Simd_p_v128_store(m, v9, v210, v218, v218__h)
						v223 = int32(0)
					}
				}
			}
			v225 = v223
		} else {
			v225 = v143
		}
		v226 = v225
	} else {
		v226 = v23
	}
	m.G0 = v9 + int32(96)
	return v226
}
func F_wc_PRF_TLSv1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101, v101__h uint64
	_, _ = v101, v101__h
	var v103, v103__h uint64
	_, _ = v103, v103__h
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v215, v215__h uint64
	_, _ = v215, v215__h
	var v217, v217__h uint64
	_, _ = v217, v217__h
	var v218, v218__h uint64
	_, _ = v218, v218__h
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v374 int32
	_ = v374
	var v386 int32
	_ = v386
	v15 = m.G0
	v17 = v15 - int32(352)
	m.G0 = v17
	v19 = int32(-132)
	v21 = l3 + int32(1)
	if base.Ui32(int32(521)) < base.Ui32(v21) {
		v386 = v19
	} else {
		if base.Ui32(int32(224)) < base.Ui32(l1) {
			v386 = v19
		} else {
			v26 = l5 + l7
			if base.Ui32(int32(128)) < base.Ui32(v26) {
				v386 = v19
			} else {
				if l5 != 0 {
					base.MemoryCopy(m, v17, l4, l5)
				} else {
				}
				v31 = int32(base.Ui32(v21) >> (uint(int32(1)) % 32))
				if l7 != 0 {
					base.MemoryCopy(m, l5+v17, l6, l7)
				} else {
				}
				v35 = F_wc_PRF(m, l0, l1, l2, v31, v17, v26, int32(1), l8, l9)
				mBase = m.M
				if v35 != 0 {
					v386 = v35
				} else {
					v43 = F_wc_PRF(m, v17+int32(128), l1, l2+v31-l3&int32(1), v31, v17, v26, int32(2), l8, l9)
					mBase = m.M
					if v43 != 0 {
						v386 = v43
					} else {
						if l0&int32(3) != 0 {
							v175 = l0
							v177 = v17 + int32(128)
							v184 = l1
						} else {
							if base.Ui32(l1) < base.Ui32(int32(4)) {
								v159 = l0
								v161 = v17 + int32(128)
							} else {
								v53 = v17 + int32(128)
								v59 = l1 & int32(252)
								v62 = v59 + v53
								v66 = v53 | int32(4)
								if base.Ui32(v66) < base.Ui32(v62) {
									v68 = v62
								} else {
									v68 = v66
								}
								v69 = v53 ^ int32(-1) + v68
								if base.Ui32(v69) < base.Ui32(int32(12)) {
									v119 = l0
									v121 = v53
									v136 = v119
									v138 = v121
									for {
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4))) = v145 ^ v146
										v149 = int32(4)
										v150 = v136 + v149
										v152 = v138 + v149
										if base.Ui32(v152) < base.Ui32(v17+int32(128)+v59) {
											v136 = v150
											v138 = v152
											continue
										} else {
											break
										}
										break
									}
									v159 = v150
									v161 = v152
								} else {
									v72 = int32(2)
									v75 = int32(base.Ui32(v69)>>(uint(v72)%32)) + int32(1)
									v77 = v75 & int32(2147483644)
									v79 = v77 << (uint(v72) % 32)
									v80 = l0 + v79
									v82 = v17 + int32(128)
									v83 = v82 + v79
									v86 = l0
									v89 = v77
									v96 = v82
									for {
										v100 = int32(0)
										base.Simd_p_fx40(m, v86, v96)
										v107 = int32(16)
										v112 = v89 - int32(4)
										if v112 != 0 {
											v86 = v86 + v107
											v89 = v112
											v96 = v96 + v107
											continue
										} else {
											break
										}
										break
									}
									if v75 == v77 {
										v159 = v80
										v161 = v83
									} else {
										v119 = v80
										v121 = v83
										v136 = v119
										v138 = v121
										for {
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4))) = v145 ^ v146
											v149 = int32(4)
											v150 = v136 + v149
											v152 = v138 + v149
											if base.Ui32(v152) < base.Ui32(v17+int32(128)+v59) {
												v136 = v150
												v138 = v152
												continue
											} else {
												break
											}
											break
										}
										v159 = v150
										v161 = v152
									}
								}
							}
							v175 = v159
							v177 = v161
							v184 = l1 & int32(3)
						}
						if v184 == int32(0) {
						} else {
							if base.Ui32(v184) < base.Ui32(int32(16)) {
								v228 = v184
								v231 = v177
								v238 = v175
								v245 = v228 & int32(3)
								if v245 != 0 {
									v251 = v231
									v253 = v245
									v258 = v238
									for {
										v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
										v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))))
										v264 = v262 ^ v263
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))) = uint8(v264)
										v266 = int32(1)
										v267 = v258 + v266
										v269 = v251 + v266
										v271 = v253 - v266
										if v271 != 0 {
											v251 = v269
											v253 = v271
											v258 = v267
											continue
										} else {
											break
										}
										break
									}
									v272 = v228 & int32(-4)
									v275 = v269
									v282 = v267
								} else {
									v272 = v228
									v275 = v231
									v282 = v238
								}
								if base.Ui32(v228-int32(1)) < base.Ui32(int32(3)) {
								} else {
									v288 = v272
									v291 = v275
									v298 = v282
									for {
										v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))))
										v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 1))))
										v304 = v302 ^ v303
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))) = uint8(v304)
										v306 = int32(1)
										v307 = v298 + v306
										v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))))
										v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v306)), 0, 1))))
										v312 = v308 ^ v311
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))) = uint8(v312)
										v314 = int32(2)
										v315 = v298 + v314
										v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))))
										v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v314)), 0, 1))))
										v320 = v316 ^ v319
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))) = uint8(v320)
										v322 = int32(3)
										v323 = v298 + v322
										v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))))
										v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v322)), 0, 1))))
										v328 = v324 ^ v327
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))) = uint8(v328)
										v330 = int32(4)
										v335 = v288 - v330
										if v335 != 0 {
											v288 = v335
											v291 = v291 + v330
											v298 = v298 + v330
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								if base.B2i32(base.Ui32(v177) < base.Ui32(v175+v184))&base.B2i32(base.Ui32(v175) < base.Ui32(v177+v184)) != 0 {
									v228 = v184
									v231 = v177
									v238 = v175
									v245 = v228 & int32(3)
									if v245 != 0 {
										v251 = v231
										v253 = v245
										v258 = v238
										for {
											v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
											v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))))
											v264 = v262 ^ v263
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))) = uint8(v264)
											v266 = int32(1)
											v267 = v258 + v266
											v269 = v251 + v266
											v271 = v253 - v266
											if v271 != 0 {
												v251 = v269
												v253 = v271
												v258 = v267
												continue
											} else {
												break
											}
											break
										}
										v272 = v228 & int32(-4)
										v275 = v269
										v282 = v267
									} else {
										v272 = v228
										v275 = v231
										v282 = v238
									}
									if base.Ui32(v228-int32(1)) < base.Ui32(int32(3)) {
									} else {
										v288 = v272
										v291 = v275
										v298 = v282
										for {
											v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))))
											v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 1))))
											v304 = v302 ^ v303
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))) = uint8(v304)
											v306 = int32(1)
											v307 = v298 + v306
											v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))))
											v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v306)), 0, 1))))
											v312 = v308 ^ v311
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))) = uint8(v312)
											v314 = int32(2)
											v315 = v298 + v314
											v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))))
											v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v314)), 0, 1))))
											v320 = v316 ^ v319
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))) = uint8(v320)
											v322 = int32(3)
											v323 = v298 + v322
											v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))))
											v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v322)), 0, 1))))
											v328 = v324 ^ v327
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))) = uint8(v328)
											v330 = int32(4)
											v335 = v288 - v330
											if v335 != 0 {
												v288 = v335
												v291 = v291 + v330
												v298 = v298 + v330
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									v197 = v184 & int32(240)
									v205 = v175
									v207 = v177
									v209 = v197
									for {
										v214 = int32(0)
										base.Simd_p_fx40(m, v205, v207)
										v221 = int32(16)
										v226 = v209 - v221
										if v226 != 0 {
											v205 = v205 + v221
											v207 = v207 + v221
											v209 = v226
											continue
										} else {
											break
										}
										break
									}
									if v197 == v184 {
									} else {
										v228 = v184 & int32(15)
										v231 = v197 + v177
										v238 = v175 + v197
										v245 = v228 & int32(3)
										if v245 != 0 {
											v251 = v231
											v253 = v245
											v258 = v238
											for {
												v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
												v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))))
												v264 = v262 ^ v263
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))) = uint8(v264)
												v266 = int32(1)
												v267 = v258 + v266
												v269 = v251 + v266
												v271 = v253 - v266
												if v271 != 0 {
													v251 = v269
													v253 = v271
													v258 = v267
													continue
												} else {
													break
												}
												break
											}
											v272 = v228 & int32(-4)
											v275 = v269
											v282 = v267
										} else {
											v272 = v228
											v275 = v231
											v282 = v238
										}
										if base.Ui32(v228-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v288 = v272
											v291 = v275
											v298 = v282
											for {
												v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))))
												v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 1))))
												v304 = v302 ^ v303
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))) = uint8(v304)
												v306 = int32(1)
												v307 = v298 + v306
												v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))))
												v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v306)), 0, 1))))
												v312 = v308 ^ v311
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))) = uint8(v312)
												v314 = int32(2)
												v315 = v298 + v314
												v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))))
												v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v314)), 0, 1))))
												v320 = v316 ^ v319
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))) = uint8(v320)
												v322 = int32(3)
												v323 = v298 + v322
												v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))))
												v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v322)), 0, 1))))
												v328 = v324 ^ v327
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))) = uint8(v328)
												v330 = int32(4)
												v335 = v288 - v330
												if v335 != 0 {
													v288 = v335
													v291 = v291 + v330
													v298 = v298 + v330
													continue
												} else {
													break
												}
												break
											}
										}
									}
								}
							}
						}
						v350 = base.AtomicFence(m)
						if base.Ui32(int32(4)) <= base.Ui32(l1) {
							v356 = l1 & int32(252)
							if v356 != 0 {
								base.MemoryFill(m, v17+int32(128), int32(0), v356)
							} else {
							}
							v366 = l1 & int32(3)
							v367 = v17 + int32(128) + v356
						} else {
							v366 = l1
							v367 = v17 + int32(128)
						}
						if v366 == int32(0) {
						} else {
							if v366 == int32(0) {
							} else {
								base.MemoryFill(m, v367, int32(0), v366)
							}
						}
						v374 = base.AtomicFence(m)
						v386 = int32(0)
					}
				}
			}
		}
	}
	m.G0 = v17 + int32(352)
	return v386
}
func F_wc_ReadDirClose(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	if l0 == int32(0) {
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v5 == int32(0) {
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
			F___wrap_free(m, v10)
			mBase = m.M
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4)))
			F___wrap_free(m, v12)
			mBase = m.M
			F___wrap_free(m, v5)
			mBase = m.M
			v15 = F___wrap_close(m, v9)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
		}
	}
	return
}
func F_wc_ReadDirNext(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v64 int32
	_ = v64
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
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
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v458 int32
	_ = v458
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v618 int32
	_ = v618
	var v622 int32
	_ = v622
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v661 int32
	_ = v661
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v679 int32
	_ = v679
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v697 int32
	_ = v697
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v715 int32
	_ = v715
	var v724 int32
	_ = v724
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v735 int32
	_ = v735
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v791 int32
	_ = v791
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
	var v804 int32
	_ = v804
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v827 int32
	_ = v827
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v858 int32
	_ = v858
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v877 int32
	_ = v877
	var v884 int32
	_ = v884
	var v910 int32
	_ = v910
	var v918 int32
	_ = v918
	v14 = m.G0
	v16 = v14 - int32(416)
	m.G0 = v16
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v20 = int32(-173)
	if l0 == int32(0) {
		v884 = v20
		goto L4
	} else {
		goto L5
	}
L4:
	;
	m.G0 = v16 + int32(416)
	return v884
L5:
	;
	if l1 == int32(0) {
		v884 = v20
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v26 = l0 + int32(152)
	base.MemoryFill(m, v26, int32(0), int32(261))
	v30 = F_strlen(m, l1)
	mBase = m.M
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v32 = F_readdir(m, v31)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v32
	if v32 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v867 == int32(0) {
		v884 = v858
		goto L4
	} else {
		goto L240
	}
L10:
	;
	v858 = int32(-1)
	goto L9
L11:
	;
	goto L12
L12:
	;
	v40 = int32(1)
	v41 = v30 + v40
	v42 = v30 + v26
	v44 = v42 + v40
	v46 = v16 + int32(8)
	if l2 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v884 = int32(0)
	goto L4
L14:
	;
	v52 = v32
	goto L17
L15:
	;
	goto L16
L16:
	;
	v446 = v32
	goto L128
L17:
	;
	v64 = F_strlen(m, v52+int32(9))
	mBase = m.M
	if int32(258) < v64+v30 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v858 = int32(-244)
	goto L9
L20:
	;
	goto L21
L21:
	;
	if (v26^l1)&int32(3) != 0 {
		goto L27
	} else {
		goto L28
	}
L22:
	;
	v244 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v244)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v248 = v246 + int32(9)
	v250 = v64 + int32(1)
	if (v44^v248)&int32(3) != 0 {
		goto L76
	} else {
		goto L77
	}
L23:
	;
	if v235 != 0 {
		goto L68
	} else {
		goto L69
	}
L24:
	;
	v235 = int32(0)
	v237 = v228
	goto L23
L25:
	;
	v209 = v201
	v210 = v202
	v211 = v203
	goto L62
L26:
	;
	if v191 == int32(0) {
		v228 = v192
		goto L24
	} else {
		goto L61
	}
L27:
	;
	v191 = v41
	v192 = v26
	v193 = l1
	goto L26
L28:
	;
	goto L29
L29:
	;
	v77 = int32(0)
	v78 = base.B2i32(v41 != v77)
	if l1&int32(3) == v77 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v155 == int32(0) {
		v228 = v153
		goto L24
	} else {
		goto L52
	}
L31:
	;
	v152 = v41
	v153 = v26
	v154 = l1
	v155 = v78
	goto L30
L32:
	;
	goto L33
L33:
	;
	if v41 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v152 = v41
	v153 = v26
	v154 = l1
	v155 = v78
	goto L30
L35:
	;
	goto L36
L36:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v85)
	if v85 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v235 = v41
	v237 = v26
	goto L23
L38:
	;
	goto L39
L39:
	;
	v89 = int32(1)
	v90 = l0 + int32(153)
	v92 = v41 - v89
	v93 = int32(0)
	v96 = l1 + v89
	if v96&int32(3) == v93 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v152 = v92
	v153 = v90
	v154 = v96
	v155 = base.B2i32(v92 != v93)
	goto L30
L41:
	;
	if v92 == int32(0) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v103)
	if v103 == int32(0) {
		v235 = v92
		v237 = v90
		goto L23
	} else {
		goto L43
	}
L43:
	;
	v107 = int32(2)
	v108 = l0 + int32(154)
	v110 = v41 - v107
	v111 = int32(0)
	v114 = l1 + v107
	if v114&int32(3) == v111 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v152 = v110
	v153 = v108
	v154 = v114
	v155 = base.B2i32(v110 != v111)
	goto L30
L45:
	;
	if v110 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))) = uint8(v121)
	if v121 == int32(0) {
		v235 = v110
		v237 = v108
		goto L23
	} else {
		goto L47
	}
L47:
	;
	v125 = int32(3)
	v126 = l0 + int32(155)
	v128 = v41 - v125
	v129 = int32(0)
	v132 = l1 + v125
	if v132&v125 == v129 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v152 = v128
	v153 = v126
	v154 = v132
	v155 = base.B2i32(v128 != v129)
	goto L30
L49:
	;
	if v128 == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v139)
	if v139 == int32(0) {
		v235 = v128
		v237 = v126
		goto L23
	} else {
		goto L51
	}
L51:
	;
	v143 = int32(4)
	v148 = v41 - v143
	v152 = v148
	v153 = l0 + int32(156)
	v154 = l1 + v143
	v155 = base.B2i32(v148 != int32(0))
	goto L30
L52:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	if v159 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v235 = v152
	v237 = v153
	goto L23
L54:
	;
	goto L55
L55:
	;
	if base.Ui32(v152) < base.Ui32(int32(4)) {
		v191 = v152
		v192 = v153
		v193 = v154
		goto L26
	} else {
		goto L56
	}
L56:
	;
	v166 = v152
	v167 = v153
	v168 = v154
	goto L57
L57:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	v176 = int32(-2139062144)
	if (int32(16843008)-v173|v173)&v176 != v176 {
		v201 = v166
		v202 = v167
		v203 = v168
		goto L25
	} else {
		goto L59
	}
L58:
	;
	v191 = v186
	v192 = v182
	v193 = v184
	goto L26
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = v173
	v181 = int32(4)
	v182 = v167 + v181
	v184 = v168 + v181
	v186 = v166 - v181
	if base.Ui32(int32(3)) < base.Ui32(v186) {
		v166 = v186
		v167 = v182
		v168 = v184
		goto L57
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	v201 = v191
	v202 = v192
	v203 = v193
	goto L25
L62:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v215)
	if v215 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v228 = v220
	goto L24
L64:
	;
	v235 = v209
	v237 = v210
	goto L23
L65:
	;
	goto L66
L66:
	;
	v219 = int32(1)
	v220 = v210 + v219
	v224 = v209 - v219
	if v224 != 0 {
		v209 = v224
		v210 = v220
		v211 = v211 + v219
		goto L62
	} else {
		goto L67
	}
L67:
	;
	goto L63
L68:
	;
	base.MemoryFill(m, v237, int32(0), v235)
	goto L70
L69:
	;
	goto L70
L70:
	;
	goto L22
L71:
	;
	base.MemoryFill(m, v16, int32(0), int32(416))
	v429 = F_stat(m, v26, v46)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L7
	} else {
		goto L121
	}
L72:
	;
	if v417 != 0 {
		goto L117
	} else {
		goto L118
	}
L73:
	;
	v417 = int32(0)
	v419 = v410
	goto L72
L74:
	;
	v391 = v383
	v392 = v384
	v393 = v385
	goto L111
L75:
	;
	if v373 == int32(0) {
		v410 = v374
		goto L73
	} else {
		goto L110
	}
L76:
	;
	v373 = v250
	v374 = v44
	v375 = v248
	goto L75
L77:
	;
	goto L78
L78:
	;
	v259 = int32(0)
	v260 = base.B2i32(v250 != v259)
	if v248&int32(3) == v259 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	if v337 == int32(0) {
		v410 = v335
		goto L73
	} else {
		goto L101
	}
L80:
	;
	v334 = v250
	v335 = v44
	v336 = v248
	v337 = v260
	goto L79
L81:
	;
	goto L82
L82:
	;
	if v250 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v334 = v250
	v335 = v44
	v336 = v248
	v337 = v260
	goto L79
L84:
	;
	goto L85
L85:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v267)
	if v267 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v417 = v250
	v419 = v44
	goto L72
L87:
	;
	goto L88
L88:
	;
	v272 = v42 + int32(2)
	v274 = v250 - int32(1)
	v275 = int32(0)
	v278 = v246 + int32(10)
	if v278&int32(3) == v275 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v334 = v274
	v335 = v272
	v336 = v278
	v337 = base.B2i32(v274 != v275)
	goto L79
L90:
	;
	if v274 == int32(0) {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))) = uint8(v285)
	if v285 == int32(0) {
		v417 = v274
		v419 = v272
		goto L72
	} else {
		goto L92
	}
L92:
	;
	v910 = int32(3)
	v290 = v42 + v910
	v292 = v250 - int32(2)
	v293 = int32(0)
	v296 = v246 + int32(11)
	if v296&v910 == v293 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v334 = v292
	v335 = v290
	v336 = v296
	v337 = base.B2i32(v292 != v293)
	goto L79
L94:
	;
	if v292 == int32(0) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 1))) = uint8(v303)
	if v303 == int32(0) {
		v417 = v292
		v419 = v290
		goto L72
	} else {
		goto L96
	}
L96:
	;
	v307 = int32(3)
	v308 = v42 + int32(4)
	v310 = v250 - v307
	v311 = int32(0)
	v314 = v246 + int32(12)
	if v314&v307 == v311 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v334 = v310
	v335 = v308
	v336 = v314
	v337 = base.B2i32(v310 != v311)
	goto L79
L98:
	;
	if v310 == int32(0) {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 1))) = uint8(v321)
	if v321 == int32(0) {
		v417 = v310
		v419 = v308
		goto L72
	} else {
		goto L100
	}
L100:
	;
	v330 = v250 - int32(4)
	v334 = v330
	v335 = v42 + int32(5)
	v336 = v246 + int32(13)
	v337 = base.B2i32(v330 != int32(0))
	goto L79
L101:
	;
	v341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 1))))
	if v341 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v417 = v334
	v419 = v335
	goto L72
L103:
	;
	goto L104
L104:
	;
	if base.Ui32(v334) < base.Ui32(int32(4)) {
		v373 = v334
		v374 = v335
		v375 = v336
		goto L75
	} else {
		goto L105
	}
L105:
	;
	v348 = v334
	v349 = v335
	v350 = v336
	goto L106
L106:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4)))
	v358 = int32(-2139062144)
	if (int32(16843008)-v355|v355)&v358 != v358 {
		v383 = v348
		v384 = v349
		v385 = v350
		goto L74
	} else {
		goto L108
	}
L107:
	;
	v373 = v368
	v374 = v364
	v375 = v366
	goto L75
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4))) = v355
	v363 = int32(4)
	v364 = v349 + v363
	v366 = v350 + v363
	v368 = v348 - v363
	if base.Ui32(int32(3)) < base.Ui32(v368) {
		v348 = v368
		v349 = v364
		v350 = v366
		goto L106
	} else {
		goto L109
	}
L109:
	;
	goto L107
L110:
	;
	v383 = v373
	v384 = v374
	v385 = v375
	goto L74
L111:
	;
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 1))) = uint8(v397)
	if v397 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v410 = v402
	goto L73
L113:
	;
	v417 = v391
	v419 = v392
	goto L72
L114:
	;
	goto L115
L115:
	;
	v401 = int32(1)
	v402 = v392 + v401
	v406 = v391 - v401
	if v406 != 0 {
		v391 = v406
		v392 = v402
		v393 = v393 + v401
		goto L111
	} else {
		goto L116
	}
L116:
	;
	goto L112
L117:
	;
	base.MemoryFill(m, v419, int32(0), v417)
	goto L119
L118:
	;
	goto L119
L119:
	;
	goto L71
L120:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v440 = F_readdir(m, v439)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L7
	} else {
		goto L126
	}
L121:
	;
	if v429 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v438 = int32(-244)
	goto L120
L123:
	;
	goto L124
L124:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	if v433&int32(57344) == int32(32768) {
		goto L13
	} else {
		goto L125
	}
L125:
	;
	v438 = int32(-1)
	goto L120
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v440
	if v440 != 0 {
		v52 = v440
		goto L17
	} else {
		goto L127
	}
L127:
	;
	v858 = v438
	goto L9
L128:
	;
	v458 = F_strlen(m, v446+int32(9))
	mBase = m.M
	if int32(258) < v458+v30 {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v26
	goto L13
L130:
	;
	v858 = int32(-244)
	goto L9
L131:
	;
	goto L132
L132:
	;
	if (v26^l1)&int32(3) != 0 {
		goto L138
	} else {
		goto L139
	}
L133:
	;
	v638 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v638)
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v642 = v640 + int32(9)
	v644 = v458 + int32(1)
	if (v44^v642)&int32(3) != 0 {
		goto L187
	} else {
		goto L188
	}
L134:
	;
	if v629 != 0 {
		goto L179
	} else {
		goto L180
	}
L135:
	;
	v629 = int32(0)
	v631 = v622
	goto L134
L136:
	;
	v603 = v595
	v604 = v596
	v605 = v597
	goto L173
L137:
	;
	if v585 == int32(0) {
		v622 = v586
		goto L135
	} else {
		goto L172
	}
L138:
	;
	v585 = v41
	v586 = v26
	v587 = l1
	goto L137
L139:
	;
	goto L140
L140:
	;
	v471 = int32(0)
	v472 = base.B2i32(v41 != v471)
	if l1&int32(3) == v471 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	if v549 == int32(0) {
		v622 = v547
		goto L135
	} else {
		goto L163
	}
L142:
	;
	v546 = v41
	v547 = v26
	v548 = l1
	v549 = v472
	goto L141
L143:
	;
	goto L144
L144:
	;
	if v41 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v546 = v41
	v547 = v26
	v548 = l1
	v549 = v472
	goto L141
L146:
	;
	goto L147
L147:
	;
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v479)
	if v479 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v629 = v41
	v631 = v26
	goto L134
L149:
	;
	goto L150
L150:
	;
	v483 = int32(1)
	v484 = l0 + int32(153)
	v486 = v41 - v483
	v487 = int32(0)
	v490 = l1 + v483
	if v490&int32(3) == v487 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v546 = v486
	v547 = v484
	v548 = v490
	v549 = base.B2i32(v486 != v487)
	goto L141
L152:
	;
	if v486 == int32(0) {
		goto L151
	} else {
		goto L153
	}
L153:
	;
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 1))) = uint8(v497)
	if v497 == int32(0) {
		v629 = v486
		v631 = v484
		goto L134
	} else {
		goto L154
	}
L154:
	;
	v501 = int32(2)
	v502 = l0 + int32(154)
	v504 = v41 - v501
	v505 = int32(0)
	v508 = l1 + v501
	if v508&int32(3) == v505 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v546 = v504
	v547 = v502
	v548 = v508
	v549 = base.B2i32(v504 != v505)
	goto L141
L156:
	;
	if v504 == int32(0) {
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 1))) = uint8(v515)
	if v515 == int32(0) {
		v629 = v504
		v631 = v502
		goto L134
	} else {
		goto L158
	}
L158:
	;
	v519 = int32(3)
	v520 = l0 + int32(155)
	v522 = v41 - v519
	v523 = int32(0)
	v526 = l1 + v519
	if v526&v519 == v523 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v546 = v522
	v547 = v520
	v548 = v526
	v549 = base.B2i32(v522 != v523)
	goto L141
L160:
	;
	if v522 == int32(0) {
		goto L159
	} else {
		goto L161
	}
L161:
	;
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 1))) = uint8(v533)
	if v533 == int32(0) {
		v629 = v522
		v631 = v520
		goto L134
	} else {
		goto L162
	}
L162:
	;
	v537 = int32(4)
	v542 = v41 - v537
	v546 = v542
	v547 = l0 + int32(156)
	v548 = l1 + v537
	v549 = base.B2i32(v542 != int32(0))
	goto L141
L163:
	;
	v553 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 1))))
	if v553 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v629 = v546
	v631 = v547
	goto L134
L165:
	;
	goto L166
L166:
	;
	if base.Ui32(v546) < base.Ui32(int32(4)) {
		v585 = v546
		v586 = v547
		v587 = v548
		goto L137
	} else {
		goto L167
	}
L167:
	;
	v560 = v546
	v561 = v547
	v562 = v548
	goto L168
L168:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
	v570 = int32(-2139062144)
	if (int32(16843008)-v567|v567)&v570 != v570 {
		v595 = v560
		v596 = v561
		v597 = v562
		goto L136
	} else {
		goto L170
	}
L169:
	;
	v585 = v580
	v586 = v576
	v587 = v578
	goto L137
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 4))) = v567
	v575 = int32(4)
	v576 = v561 + v575
	v578 = v562 + v575
	v580 = v560 - v575
	if base.Ui32(int32(3)) < base.Ui32(v580) {
		v560 = v580
		v561 = v576
		v562 = v578
		goto L168
	} else {
		goto L171
	}
L171:
	;
	goto L169
L172:
	;
	v595 = v585
	v596 = v586
	v597 = v587
	goto L136
L173:
	;
	v609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 1))) = uint8(v609)
	if v609 == int32(0) {
		goto L175
	} else {
		goto L176
	}
L174:
	;
	v622 = v614
	goto L135
L175:
	;
	v629 = v603
	v631 = v604
	goto L134
L176:
	;
	goto L177
L177:
	;
	v613 = int32(1)
	v614 = v604 + v613
	v618 = v603 - v613
	if v618 != 0 {
		v603 = v618
		v604 = v614
		v605 = v605 + v613
		goto L173
	} else {
		goto L178
	}
L178:
	;
	goto L174
L179:
	;
	base.MemoryFill(m, v631, int32(0), v629)
	goto L181
L180:
	;
	goto L181
L181:
	;
	goto L133
L182:
	;
	base.MemoryFill(m, v16, int32(0), int32(416))
	v823 = F_stat(m, v26, v46)
	mBase = m.M
	v824 = m.ExcPending
	if v824 != 0 {
		goto L7
	} else {
		goto L233
	}
L183:
	;
	if v811 != 0 {
		goto L228
	} else {
		goto L229
	}
L184:
	;
	v811 = int32(0)
	v813 = v804
	goto L183
L185:
	;
	v785 = v777
	v786 = v778
	v787 = v779
	goto L222
L186:
	;
	if v767 == int32(0) {
		v804 = v768
		goto L184
	} else {
		goto L221
	}
L187:
	;
	v767 = v644
	v768 = v44
	v769 = v642
	goto L186
L188:
	;
	goto L189
L189:
	;
	v653 = int32(0)
	v654 = base.B2i32(v644 != v653)
	if v642&int32(3) == v653 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	if v731 == int32(0) {
		v804 = v729
		goto L184
	} else {
		goto L212
	}
L191:
	;
	v728 = v644
	v729 = v44
	v730 = v642
	v731 = v654
	goto L190
L192:
	;
	goto L193
L193:
	;
	if v644 == int32(0) {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v728 = v644
	v729 = v44
	v730 = v642
	v731 = v654
	goto L190
L195:
	;
	goto L196
L196:
	;
	v661 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v661)
	if v661 == int32(0) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v811 = v644
	v813 = v44
	goto L183
L198:
	;
	goto L199
L199:
	;
	v666 = v42 + int32(2)
	v668 = v644 - int32(1)
	v669 = int32(0)
	v672 = v640 + int32(10)
	if v672&int32(3) == v669 {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v728 = v668
	v729 = v666
	v730 = v672
	v731 = base.B2i32(v668 != v669)
	goto L190
L201:
	;
	if v668 == int32(0) {
		goto L200
	} else {
		goto L202
	}
L202:
	;
	v679 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 1))) = uint8(v679)
	if v679 == int32(0) {
		v811 = v668
		v813 = v666
		goto L183
	} else {
		goto L203
	}
L203:
	;
	v918 = int32(3)
	v684 = v42 + v918
	v686 = v644 - int32(2)
	v687 = int32(0)
	v690 = v640 + int32(11)
	if v690&v918 == v687 {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v728 = v686
	v729 = v684
	v730 = v690
	v731 = base.B2i32(v686 != v687)
	goto L190
L205:
	;
	if v686 == int32(0) {
		goto L204
	} else {
		goto L206
	}
L206:
	;
	v697 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 0, 1))) = uint8(v697)
	if v697 == int32(0) {
		v811 = v686
		v813 = v684
		goto L183
	} else {
		goto L207
	}
L207:
	;
	v701 = int32(3)
	v702 = v42 + int32(4)
	v704 = v644 - v701
	v705 = int32(0)
	v708 = v640 + int32(12)
	if v708&v701 == v705 {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v728 = v704
	v729 = v702
	v730 = v708
	v731 = base.B2i32(v704 != v705)
	goto L190
L209:
	;
	if v704 == int32(0) {
		goto L208
	} else {
		goto L210
	}
L210:
	;
	v715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 1))) = uint8(v715)
	if v715 == int32(0) {
		v811 = v704
		v813 = v702
		goto L183
	} else {
		goto L211
	}
L211:
	;
	v724 = v644 - int32(4)
	v728 = v724
	v729 = v42 + int32(5)
	v730 = v640 + int32(13)
	v731 = base.B2i32(v724 != int32(0))
	goto L190
L212:
	;
	v735 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 0, 1))))
	if v735 == int32(0) {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v811 = v728
	v813 = v729
	goto L183
L214:
	;
	goto L215
L215:
	;
	if base.Ui32(v728) < base.Ui32(int32(4)) {
		v767 = v728
		v768 = v729
		v769 = v730
		goto L186
	} else {
		goto L216
	}
L216:
	;
	v742 = v728
	v743 = v729
	v744 = v730
	goto L217
L217:
	;
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4)))
	v752 = int32(-2139062144)
	if (int32(16843008)-v749|v749)&v752 != v752 {
		v777 = v742
		v778 = v743
		v779 = v744
		goto L185
	} else {
		goto L219
	}
L218:
	;
	v767 = v762
	v768 = v758
	v769 = v760
	goto L186
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 0, 4))) = v749
	v757 = int32(4)
	v758 = v743 + v757
	v760 = v744 + v757
	v762 = v742 - v757
	if base.Ui32(int32(3)) < base.Ui32(v762) {
		v742 = v762
		v743 = v758
		v744 = v760
		goto L217
	} else {
		goto L220
	}
L220:
	;
	goto L218
L221:
	;
	v777 = v767
	v778 = v768
	v779 = v769
	goto L185
L222:
	;
	v791 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 0, 1))) = uint8(v791)
	if v791 == int32(0) {
		goto L224
	} else {
		goto L225
	}
L223:
	;
	v804 = v796
	goto L184
L224:
	;
	v811 = v785
	v813 = v786
	goto L183
L225:
	;
	goto L226
L226:
	;
	v795 = int32(1)
	v796 = v786 + v795
	v800 = v785 - v795
	if v800 != 0 {
		v785 = v800
		v786 = v796
		v787 = v787 + v795
		goto L222
	} else {
		goto L227
	}
L227:
	;
	goto L223
L228:
	;
	base.MemoryFill(m, v813, int32(0), v811)
	goto L230
L229:
	;
	goto L230
L230:
	;
	goto L182
L231:
	;
	goto L129
L232:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v834 = F_readdir(m, v833)
	mBase = m.M
	v835 = m.ExcPending
	if v835 != 0 {
		goto L7
	} else {
		goto L238
	}
L233:
	;
	if v823 != 0 {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v832 = int32(-244)
	goto L232
L235:
	;
	goto L236
L236:
	;
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	if v827&int32(57344) == int32(32768) {
		goto L231
	} else {
		goto L237
	}
L237:
	;
	v832 = int32(-1)
	goto L232
L238:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v834
	if v834 == int32(0) {
		v858 = v832
		goto L9
	} else {
		goto L239
	}
L239:
	;
	v446 = v834
	goto L128
L240:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 0, 4)))
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 16, 4)))
	F___wrap_free(m, v872)
	mBase = m.M
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 32, 4)))
	F___wrap_free(m, v874)
	mBase = m.M
	F___wrap_free(m, v867)
	mBase = m.M
	v877 = F___wrap_close(m, v871)
	mBase = m.M
	goto L241
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v884 = v858
	goto L4
}
func F_wc_RsaPrivateDecryptInline(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	if l3 == int32(0) {
		return int32(-173)
	} else {
		v11 = int32(0)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16500, 4)))
		v18 = F_RsaPrivateDecryptEx(m, l0, l1, l0, l1, l2, l3, int32(3), int32(2), v11, v11, v11, v11, v11, v11, v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			return v18
		}
	}
}
func F_wc_SetLoggingHeap(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v7 = F___pthread_mutex_lock(m, int32(18998096))
	mBase = m.M
	if v7 != 0 {
		v17 = int32(-106)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998120, 0, 4))) = l0
		v14 = F___pthread_mutex_unlock(m, int32(18998096))
		mBase = m.M
		v17 = int32(0)
	}
	return v17
}
func F_wc_Sha256GetHash(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v44 int64
	_ = v44
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v70 int64
	_ = v70
	var v72 int32
	_ = v72
	var v84 int32
	_ = v84
	var v96 int32
	_ = v96
	var v108 int32
	_ = v108
	var v121, v121__h uint64
	_, _ = v121, v121__h
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	v5 = m.G0
	v7 = v5 - int32(112)
	m.G0 = v7
	v9 = int32(-173)
	if l0 == int32(0) {
		v127 = v9
	} else {
		if l1 == int32(0) {
			v127 = v9
		} else {
			v14 = base.AtomicFence(m)
			base.MemoryCopy(m, v7, l0, int32(112))
			v17 = F_Sha256Final(m, v7)
			mBase = m.M
			if v17 == int32(0) {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
				v21 = int32(16)
				v24 = int32(-16711936)
				v26 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(base.Ui32((v20^base.I32_rotr(v20, v21))&v24)>>(uint(v26)%32)) ^ base.I32_rotr(v20, v26)
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(base.Ui32((v32^base.I32_rotr(v32, v21))&v24)>>(uint(v26)%32)) ^ base.I32_rotr(v32, v26)
				v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v44
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(base.Ui32((v46^base.I32_rotr(v46, v21))&v24)>>(uint(v26)%32)) ^ base.I32_rotr(v46, v26)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(base.Ui32((v58^base.I32_rotr(v58, v21))&v24)>>(uint(v26)%32)) ^ base.I32_rotr(v58, v26)
				v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v70
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(base.Ui32((v72^base.I32_rotr(v72, v21))&v24)>>(uint(v26)%32)) ^ base.I32_rotr(v72, v26)
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = int32(base.Ui32((v84^base.I32_rotr(v84, v21))&v24)>>(uint(v26)%32)) ^ base.I32_rotr(v84, v26)
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = int32(base.Ui32((v96^base.I32_rotr(v96, v21))&v24)>>(uint(v26)%32)) ^ base.I32_rotr(v96, v26)
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = int32(base.Ui32((v108^base.I32_rotr(v108, v21))&v24)>>(uint(v26)%32)) ^ base.I32_rotr(v108, v26)
				base.Simd_p_fx145(m, v7, l1)
			} else {
			}
			v125 = base.AtomicFence(m)
			v127 = v17
		}
	}
	m.G0 = v7 + int32(112)
	return v127
}
func F_wc_Sha512Final(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14 int32
	_ = v14
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18 int32
	_ = v18
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22 int32
	_ = v22
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v44 int32
	_ = v44
	v4 = int32(-173)
	if l0 == int32(0) {
		v44 = v4
	} else {
		if l1 == int32(0) {
			v44 = v4
		} else {
			v9 = F_Sha512Final(m, l0)
			mBase = m.M
			if v9 != 0 {
				v44 = v9
			} else {
				v10 = int32(48)
				v14 = int32(32)
				v18 = int32(16)
				v22 = int32(0)
				v26, v26__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
				v29, v29__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
				v32, v32__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
				v35, v35__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
				base.Simd_p_fx122(m, l0, l1, v26, v26__h, v29, v29__h, v32, v32__h, v35, v35__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v22
				v41, v41__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(200), v41, v41__h)
				v44 = v22
			}
		}
	}
	return v44
}
func F_wc_Sha512GetHash(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v24 int32
	_ = v24
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28 int32
	_ = v28
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	v5 = m.G0
	v7 = v5 - int32(224)
	m.G0 = v7
	v9 = int32(-173)
	if l0 == int32(0) {
		v37 = v9
	} else {
		if l1 == int32(0) {
			v37 = v9
		} else {
			v14 = base.AtomicFence(m)
			base.MemoryCopy(m, v7, l0, int32(224))
			v17 = F_Sha512Final(m, v7)
			if v17 == int32(0) {
				v20 = int32(48)
				v24 = int32(32)
				v28 = int32(16)
				v32 = int32(0)
				base.Simd_p_fx23(m, v7, l1)
			} else {
			}
			v36 = base.AtomicFence(m)
			v37 = v17
		}
	}
	m.G0 = v7 + int32(224)
	return v37
}
func F_wc_Sha512Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int32
	_ = v57
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v61 int32
	_ = v61
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	v7 = m.G0
	v9 = v7 - int32(224)
	m.G0 = v9
	if v9 == int32(0) {
		v36 = int32(-173)
	} else {
		v16 = int32(0)
		base.MemoryFill(m, v9-int32(-64), v16, int32(160))
		v19, v19__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
		base.Simd_p_v128_store(m, v9, int32(48), v19, v19__h)
		v22, v22__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
		base.Simd_p_v128_store(m, v9, int32(32), v22, v22__h)
		v25, v25__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
		base.Simd_p_v128_store(m, v9, int32(16), v25, v25__h)
		v28, v28__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
		base.Simd_p_v128_store(m, v9, v16, v28, v28__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 216, 4))) = l3
		v32, v32__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v9, int32(200), v32, v32__h)
		v36 = v16
	}
	if v36 == int32(0) {
		v39 = F_wc_Sha512Update(m, v9, l0, l1)
		mBase = m.M
		if v39 == int32(0) {
			v43 = int32(-173)
			if v9 == int32(0) {
				v83 = v43
			} else {
				if l2 == int32(0) {
					v83 = v43
				} else {
					v48 = F_Sha512Final(m, v9)
					mBase = m.M
					if v48 != 0 {
						v83 = v48
					} else {
						v49 = int32(48)
						v53 = int32(32)
						v57 = int32(16)
						v61 = int32(0)
						v65, v65__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
						v68, v68__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
						v71, v71__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
						v74, v74__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
						base.Simd_p_fx122(m, v9, l2, v65, v65__h, v68, v68__h, v71, v71__h, v74, v74__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 4))) = v61
						v80, v80__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v9, int32(200), v80, v80__h)
						v83 = v61
					}
				}
			}
			v84 = v83
		} else {
			v84 = v39
		}
		if v9 != 0 {
			v87 = base.AtomicFence(m)
			v89 = v9 & int32(3)
			if v89 == int32(0) {
				base.MemoryFill(m, v9, int32(0), int32(224))
			} else {
				v96 = int32(4) - v89
				if v96 != 0 {
					base.MemoryFill(m, v9, int32(0), v96)
				} else {
				}
				v99 = v9 + v96
				v100 = int32(0)
				base.MemoryFill(m, v99, v100, int32(220))
				if v89 == v100 {
				} else {
					if v89 == int32(0) {
					} else {
						base.MemoryFill(m, v99+int32(220), int32(0), v89)
					}
				}
			}
			v113 = base.AtomicFence(m)
		} else {
		}
		v117 = v84
	} else {
		v117 = v36
	}
	m.G0 = v9 + int32(224)
	return v117
}
func F_wc_ShaFinal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v86 int32
	_ = v86
	var v98 int32
	_ = v98
	var v110 int32
	_ = v110
	var v122 int32
	_ = v122
	var v134 int32
	_ = v134
	var v146 int32
	_ = v146
	var v158 int32
	_ = v158
	var v170 int32
	_ = v170
	var v182 int32
	_ = v182
	var v194 int32
	_ = v194
	var v206 int32
	_ = v206
	var v218 int32
	_ = v218
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v490 int32
	_ = v490
	var v495 int32
	_ = v495
	var v500 int32
	_ = v500
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v528 int32
	_ = v528
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v544 int32
	_ = v544
	var v549 int32
	_ = v549
	var v555 int32
	_ = v555
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v598 int32
	_ = v598
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v650 int32
	_ = v650
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v673 int32
	_ = v673
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v710 int32
	_ = v710
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v719 int32
	_ = v719
	var v733 int32
	_ = v733
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v770 int32
	_ = v770
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v779 int32
	_ = v779
	var v793 int32
	_ = v793
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v820 int32
	_ = v820
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v840 int32
	_ = v840
	var v852 int32
	_ = v852
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v877 int32
	_ = v877
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v896 int32
	_ = v896
	var v907 int32
	_ = v907
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v918 int32
	_ = v918
	var v920 int32
	_ = v920
	var v932 int32
	_ = v932
	var v937 int32
	_ = v937
	var v939 int32
	_ = v939
	var v941 int32
	_ = v941
	var v951 int32
	_ = v951
	var v962 int32
	_ = v962
	var v967 int32
	_ = v967
	var v969 int32
	_ = v969
	var v973 int32
	_ = v973
	var v975 int32
	_ = v975
	var v987 int32
	_ = v987
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v1006 int32
	_ = v1006
	var v1017 int32
	_ = v1017
	var v1022 int32
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1027 int32
	_ = v1027
	var v1037 int32
	_ = v1037
	var v1039 int32
	_ = v1039
	var v1051 int32
	_ = v1051
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1074 int32
	_ = v1074
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1084 int32
	_ = v1084
	var v1096 int32
	_ = v1096
	var v1099 int32
	_ = v1099
	var v1114 int32
	_ = v1114
	var v1119 int32
	_ = v1119
	var v1121 int32
	_ = v1121
	var v1124 int32
	_ = v1124
	var v1139 int32
	_ = v1139
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1149 int32
	_ = v1149
	var v1161 int32
	_ = v1161
	var v1164 int32
	_ = v1164
	var v1179 int32
	_ = v1179
	var v1184 int32
	_ = v1184
	var v1186 int32
	_ = v1186
	var v1189 int32
	_ = v1189
	var v1204 int32
	_ = v1204
	var v1209 int32
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1214 int32
	_ = v1214
	var v1226 int32
	_ = v1226
	var v1229 int32
	_ = v1229
	var v1244 int32
	_ = v1244
	var v1249 int32
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1254 int32
	_ = v1254
	var v1269 int32
	_ = v1269
	var v1274 int32
	_ = v1274
	var v1276 int32
	_ = v1276
	var v1280 int32
	_ = v1280
	var v1282 int32
	_ = v1282
	var v1298 int32
	_ = v1298
	var v1303 int32
	_ = v1303
	var v1305 int32
	_ = v1305
	var v1307 int32
	_ = v1307
	var v1319 int32
	_ = v1319
	var v1332 int32
	_ = v1332
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1339 int32
	_ = v1339
	var v1343 int32
	_ = v1343
	var v1345 int32
	_ = v1345
	var v1357 int32
	_ = v1357
	var v1362 int32
	_ = v1362
	var v1364 int32
	_ = v1364
	var v1366 int32
	_ = v1366
	var v1376 int32
	_ = v1376
	var v1387 int32
	_ = v1387
	var v1392 int32
	_ = v1392
	var v1394 int32
	_ = v1394
	var v1398 int32
	_ = v1398
	var v1400 int32
	_ = v1400
	var v1412 int32
	_ = v1412
	var v1417 int32
	_ = v1417
	var v1419 int32
	_ = v1419
	var v1421 int32
	_ = v1421
	var v1427 int32
	_ = v1427
	var v1436 int32
	_ = v1436
	var v1447 int32
	_ = v1447
	var v1452 int32
	_ = v1452
	var v1454 int32
	_ = v1454
	var v1458 int32
	_ = v1458
	var v1460 int32
	_ = v1460
	var v1468 int32
	_ = v1468
	var v1477 int32
	_ = v1477
	var v1482 int32
	_ = v1482
	var v1484 int32
	_ = v1484
	var v1486 int32
	_ = v1486
	var v1492 int32
	_ = v1492
	var v1501 int32
	_ = v1501
	var v1508 int32
	_ = v1508
	var v1517 int32
	_ = v1517
	var v1522 int32
	_ = v1522
	var v1524 int32
	_ = v1524
	var v1531 int32
	_ = v1531
	var v1534 int32
	_ = v1534
	var v1542 int32
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1554 int32
	_ = v1554
	var v1562 int32
	_ = v1562
	var v1580 int32
	_ = v1580
	var v1599 int32
	_ = v1599
	var v1603 int32
	_ = v1603
	var v1606 int32
	_ = v1606
	var v1610 int32
	_ = v1610
	var v1611 int32
	_ = v1611
	var v1614 int32
	_ = v1614
	var v1616 int32
	_ = v1616
	var v1622 int32
	_ = v1622
	var v1634 int32
	_ = v1634
	var v1646 int32
	_ = v1646
	var v1658 int32
	_ = v1658
	var v1670 int32
	_ = v1670
	var v1682 int32
	_ = v1682
	var v1694 int32
	_ = v1694
	var v1706 int32
	_ = v1706
	var v1718 int32
	_ = v1718
	var v1730 int32
	_ = v1730
	var v1742 int32
	_ = v1742
	var v1754 int32
	_ = v1754
	var v1766 int32
	_ = v1766
	var v1778 int32
	_ = v1778
	var v1779 int32
	_ = v1779
	var v1781 int32
	_ = v1781
	var v1784 int32
	_ = v1784
	var v1787 int32
	_ = v1787
	var v1869 int32
	_ = v1869
	var v1870 int32
	_ = v1870
	var v1871 int32
	_ = v1871
	var v1872 int32
	_ = v1872
	var v1876 int32
	_ = v1876
	var v1877 int32
	_ = v1877
	var v1878 int32
	_ = v1878
	var v1879 int32
	_ = v1879
	var v1880 int32
	_ = v1880
	var v1885 int32
	_ = v1885
	var v1886 int32
	_ = v1886
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1893 int32
	_ = v1893
	var v1895 int32
	_ = v1895
	var v1900 int32
	_ = v1900
	var v1905 int32
	_ = v1905
	var v1907 int32
	_ = v1907
	var v1910 int32
	_ = v1910
	var v1911 int32
	_ = v1911
	var v1916 int32
	_ = v1916
	var v1917 int32
	_ = v1917
	var v1922 int32
	_ = v1922
	var v1925 int32
	_ = v1925
	var v1930 int32
	_ = v1930
	var v1935 int32
	_ = v1935
	var v1938 int32
	_ = v1938
	var v1939 int32
	_ = v1939
	var v1944 int32
	_ = v1944
	var v1949 int32
	_ = v1949
	var v1956 int32
	_ = v1956
	var v1959 int32
	_ = v1959
	var v1965 int32
	_ = v1965
	var v1970 int32
	_ = v1970
	var v1976 int32
	_ = v1976
	var v1981 int32
	_ = v1981
	var v1986 int32
	_ = v1986
	var v1991 int32
	_ = v1991
	var v1996 int32
	_ = v1996
	var v2001 int32
	_ = v2001
	var v2006 int32
	_ = v2006
	var v2009 int32
	_ = v2009
	var v2014 int32
	_ = v2014
	var v2019 int32
	_ = v2019
	var v2026 int32
	_ = v2026
	var v2029 int32
	_ = v2029
	var v2035 int32
	_ = v2035
	var v2040 int32
	_ = v2040
	var v2046 int32
	_ = v2046
	var v2051 int32
	_ = v2051
	var v2056 int32
	_ = v2056
	var v2061 int32
	_ = v2061
	var v2066 int32
	_ = v2066
	var v2071 int32
	_ = v2071
	var v2076 int32
	_ = v2076
	var v2079 int32
	_ = v2079
	var v2084 int32
	_ = v2084
	var v2089 int32
	_ = v2089
	var v2096 int32
	_ = v2096
	var v2099 int32
	_ = v2099
	var v2105 int32
	_ = v2105
	var v2110 int32
	_ = v2110
	var v2116 int32
	_ = v2116
	var v2121 int32
	_ = v2121
	var v2126 int32
	_ = v2126
	var v2131 int32
	_ = v2131
	var v2136 int32
	_ = v2136
	var v2141 int32
	_ = v2141
	var v2146 int32
	_ = v2146
	var v2149 int32
	_ = v2149
	var v2154 int32
	_ = v2154
	var v2159 int32
	_ = v2159
	var v2164 int32
	_ = v2164
	var v2165 int32
	_ = v2165
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2171 int32
	_ = v2171
	var v2172 int32
	_ = v2172
	var v2173 int32
	_ = v2173
	var v2178 int32
	_ = v2178
	var v2179 int32
	_ = v2179
	var v2180 int32
	_ = v2180
	var v2181 int32
	_ = v2181
	var v2184 int32
	_ = v2184
	var v2195 int32
	_ = v2195
	var v2197 int32
	_ = v2197
	var v2211 int32
	_ = v2211
	var v2216 int32
	_ = v2216
	var v2218 int32
	_ = v2218
	var v2220 int32
	_ = v2220
	var v2234 int32
	_ = v2234
	var v2239 int32
	_ = v2239
	var v2241 int32
	_ = v2241
	var v2244 int32
	_ = v2244
	var v2255 int32
	_ = v2255
	var v2257 int32
	_ = v2257
	var v2271 int32
	_ = v2271
	var v2276 int32
	_ = v2276
	var v2278 int32
	_ = v2278
	var v2280 int32
	_ = v2280
	var v2294 int32
	_ = v2294
	var v2299 int32
	_ = v2299
	var v2301 int32
	_ = v2301
	var v2304 int32
	_ = v2304
	var v2315 int32
	_ = v2315
	var v2317 int32
	_ = v2317
	var v2331 int32
	_ = v2331
	var v2336 int32
	_ = v2336
	var v2338 int32
	_ = v2338
	var v2340 int32
	_ = v2340
	var v2354 int32
	_ = v2354
	var v2359 int32
	_ = v2359
	var v2361 int32
	_ = v2361
	var v2365 int32
	_ = v2365
	var v2367 int32
	_ = v2367
	var v2381 int32
	_ = v2381
	var v2386 int32
	_ = v2386
	var v2388 int32
	_ = v2388
	var v2390 int32
	_ = v2390
	var v2401 int32
	_ = v2401
	var v2413 int32
	_ = v2413
	var v2417 int32
	_ = v2417
	var v2418 int32
	_ = v2418
	var v2420 int32
	_ = v2420
	var v2424 int32
	_ = v2424
	var v2426 int32
	_ = v2426
	var v2438 int32
	_ = v2438
	var v2443 int32
	_ = v2443
	var v2445 int32
	_ = v2445
	var v2447 int32
	_ = v2447
	var v2457 int32
	_ = v2457
	var v2468 int32
	_ = v2468
	var v2473 int32
	_ = v2473
	var v2475 int32
	_ = v2475
	var v2479 int32
	_ = v2479
	var v2481 int32
	_ = v2481
	var v2493 int32
	_ = v2493
	var v2498 int32
	_ = v2498
	var v2500 int32
	_ = v2500
	var v2502 int32
	_ = v2502
	var v2512 int32
	_ = v2512
	var v2523 int32
	_ = v2523
	var v2528 int32
	_ = v2528
	var v2530 int32
	_ = v2530
	var v2534 int32
	_ = v2534
	var v2536 int32
	_ = v2536
	var v2548 int32
	_ = v2548
	var v2553 int32
	_ = v2553
	var v2555 int32
	_ = v2555
	var v2557 int32
	_ = v2557
	var v2567 int32
	_ = v2567
	var v2578 int32
	_ = v2578
	var v2583 int32
	_ = v2583
	var v2585 int32
	_ = v2585
	var v2588 int32
	_ = v2588
	var v2598 int32
	_ = v2598
	var v2600 int32
	_ = v2600
	var v2612 int32
	_ = v2612
	var v2617 int32
	_ = v2617
	var v2619 int32
	_ = v2619
	var v2622 int32
	_ = v2622
	var v2635 int32
	_ = v2635
	var v2639 int32
	_ = v2639
	var v2640 int32
	_ = v2640
	var v2642 int32
	_ = v2642
	var v2645 int32
	_ = v2645
	var v2657 int32
	_ = v2657
	var v2660 int32
	_ = v2660
	var v2675 int32
	_ = v2675
	var v2680 int32
	_ = v2680
	var v2682 int32
	_ = v2682
	var v2685 int32
	_ = v2685
	var v2700 int32
	_ = v2700
	var v2705 int32
	_ = v2705
	var v2707 int32
	_ = v2707
	var v2710 int32
	_ = v2710
	var v2722 int32
	_ = v2722
	var v2725 int32
	_ = v2725
	var v2740 int32
	_ = v2740
	var v2745 int32
	_ = v2745
	var v2747 int32
	_ = v2747
	var v2750 int32
	_ = v2750
	var v2765 int32
	_ = v2765
	var v2770 int32
	_ = v2770
	var v2772 int32
	_ = v2772
	var v2775 int32
	_ = v2775
	var v2787 int32
	_ = v2787
	var v2790 int32
	_ = v2790
	var v2805 int32
	_ = v2805
	var v2810 int32
	_ = v2810
	var v2812 int32
	_ = v2812
	var v2815 int32
	_ = v2815
	var v2830 int32
	_ = v2830
	var v2835 int32
	_ = v2835
	var v2837 int32
	_ = v2837
	var v2841 int32
	_ = v2841
	var v2843 int32
	_ = v2843
	var v2859 int32
	_ = v2859
	var v2864 int32
	_ = v2864
	var v2866 int32
	_ = v2866
	var v2868 int32
	_ = v2868
	var v2880 int32
	_ = v2880
	var v2893 int32
	_ = v2893
	var v2897 int32
	_ = v2897
	var v2898 int32
	_ = v2898
	var v2900 int32
	_ = v2900
	var v2904 int32
	_ = v2904
	var v2906 int32
	_ = v2906
	var v2918 int32
	_ = v2918
	var v2923 int32
	_ = v2923
	var v2925 int32
	_ = v2925
	var v2927 int32
	_ = v2927
	var v2937 int32
	_ = v2937
	var v2948 int32
	_ = v2948
	var v2953 int32
	_ = v2953
	var v2955 int32
	_ = v2955
	var v2959 int32
	_ = v2959
	var v2961 int32
	_ = v2961
	var v2973 int32
	_ = v2973
	var v2978 int32
	_ = v2978
	var v2980 int32
	_ = v2980
	var v2982 int32
	_ = v2982
	var v2988 int32
	_ = v2988
	var v2997 int32
	_ = v2997
	var v3008 int32
	_ = v3008
	var v3013 int32
	_ = v3013
	var v3015 int32
	_ = v3015
	var v3019 int32
	_ = v3019
	var v3021 int32
	_ = v3021
	var v3029 int32
	_ = v3029
	var v3038 int32
	_ = v3038
	var v3043 int32
	_ = v3043
	var v3045 int32
	_ = v3045
	var v3047 int32
	_ = v3047
	var v3053 int32
	_ = v3053
	var v3062 int32
	_ = v3062
	var v3069 int32
	_ = v3069
	var v3078 int32
	_ = v3078
	var v3083 int32
	_ = v3083
	var v3085 int32
	_ = v3085
	var v3092 int32
	_ = v3092
	var v3095 int32
	_ = v3095
	var v3103 int32
	_ = v3103
	var v3105 int32
	_ = v3105
	var v3115 int32
	_ = v3115
	var v3123 int32
	_ = v3123
	var v3141 int32
	_ = v3141
	var v3160 int32
	_ = v3160
	var v3161 int32
	_ = v3161
	var v3164 int32
	_ = v3164
	var v3166 int32
	_ = v3166
	var v3172 int32
	_ = v3172
	var v3184 int32
	_ = v3184
	var v3196 int32
	_ = v3196
	var v3208 int32
	_ = v3208
	var v3218 int32
	_ = v3218
	var v3221 int32
	_ = v3221
	var v3222, v3222__h uint64
	_, _ = v3222, v3222__h
	var v3223 int32
	_ = v3223
	var v3227, v3227__h uint64
	_, _ = v3227, v3227__h
	var v3234 int32
	_ = v3234
	v7 = int32(-173)
	if l0 == int32(0) {
		v3234 = v7
	} else {
		if l1 == int32(0) {
			v3234 = v7
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if base.Ui32(int32(63)) < base.Ui32(v13) {
				v3234 = int32(-192)
			} else {
				v17 = l0 + int32(12)
				v19 = int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v13)), 0, 1))) = uint8(v19)
				v22 = v13 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v22
				if base.Ui32(int32(56)) <= base.Ui32(v13) {
					if v13 == int32(63) {
					} else {
						v29 = v13 ^ int32(63)
						if v29 == int32(0) {
						} else {
							base.MemoryFill(m, v22+v17, int32(0), v29)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(64)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v39 = int32(16)
					v42 = int32(-16711936)
					v44 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v38^base.I32_rotr(v38, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v38, v44)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v50^base.I32_rotr(v50, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v50, v44)
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v62^base.I32_rotr(v62, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v62, v44)
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(base.Ui32((v74^base.I32_rotr(v74, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v74, v44)
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32((v86^base.I32_rotr(v86, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v86, v44)
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(base.Ui32((v98^base.I32_rotr(v98, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v98, v44)
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(base.Ui32((v110^base.I32_rotr(v110, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v110, v44)
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(base.Ui32((v122^base.I32_rotr(v122, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v122, v44)
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(base.Ui32((v134^base.I32_rotr(v134, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v134, v44)
					v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(base.Ui32((v146^base.I32_rotr(v146, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v146, v44)
					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(base.Ui32((v158^base.I32_rotr(v158, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v158, v44)
					v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(base.Ui32((v170^base.I32_rotr(v170, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v170, v44)
					v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(base.Ui32((v182^base.I32_rotr(v182, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v182, v44)
					v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(base.Ui32((v194^base.I32_rotr(v194, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v194, v44)
					v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(base.Ui32((v206^base.I32_rotr(v206, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v206, v44)
					v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(base.Ui32((v218^base.I32_rotr(v218, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v218, v44)
					v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
					v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
					v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
					v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
					v315 = int32(1)
					v316 = base.I32_rotl(v308^(v309^(v310^v311)), v315)
					v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4)))
					v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
					v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
					v324 = base.I32_rotl(v316^(v317^(v318^v319)), v315)
					v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4)))
					v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
					v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
					v332 = base.I32_rotl(v325^(v326^(v319^v327)), v315)
					v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
					v339 = base.I32_rotl(v309^v334^v325^v324, v315)
					v344 = base.I32_rotl(v339^(v317^v326^v332), v315)
					v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
					v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
					v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
					v355 = base.I32_rotl(v349^(v350^v310^v346), v315)
					v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
					v361 = base.I32_rotl(v355^(v356^v318^v308), v315)
					v364 = base.I32_rotl(v346^v309^v316^v361, v315)
					v369 = base.I32_rotl(v364^(v308^v317^v324), v315)
					v374 = base.I32_rotl(v369^(v316^v325^v339), v315)
					v377 = base.I32_rotl(v324^v332^v344^v374, v315)
					v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
					v383 = base.I32_rotl(v378^(v334^v350)^v332, v315)
					v388 = base.I32_rotl(v383^(v326^v356^v349), v315)
					v395 = base.I32_rotl(v325^v378^v383^v344, v315)
					v398 = base.I32_rotl(v388^(v332^v349)^v395, v315)
					v404 = base.I32_rotl(v383^v339^v395^v377, v315)
					v409 = base.I32_rotl(v404^(v344^v388^v398), v315)
					v415 = base.I32_rotl(v346^v378^v355^v388, v315)
					v420 = base.I32_rotl(v415^(v308^v349^v361), v315)
					v425 = base.I32_rotl(v420^(v316^v355^v364), v315)
					v430 = base.I32_rotl(v425^(v324^v361^v369), v315)
					v435 = base.I32_rotl(v430^(v339^v364^v374), v315)
					v440 = base.I32_rotl(v435^(v344^v369^v377), v315)
					v445 = base.I32_rotl(v440^(v374^v395^v404), v315)
					v448 = base.I32_rotl(v377^v398^v409^v445, v315)
					v453 = base.I32_rotl(v383^v355^v415^v398, v315)
					v458 = base.I32_rotl(v453^(v361^v388^v420), v315)
					v465 = base.I32_rotl(v395^v415^v453^v409, v315)
					v468 = base.I32_rotl(v458^(v398^v420)^v465, v315)
					v474 = base.I32_rotl(v404^v453^v465^v448, v315)
					v479 = base.I32_rotl(v474^(v409^v458^v468), v315)
					v485 = base.I32_rotl(v364^v415^v425^v458, v315)
					v490 = base.I32_rotl(v485^(v369^v420^v430), v315)
					v495 = base.I32_rotl(v490^(v374^v425^v435), v315)
					v500 = base.I32_rotl(v495^(v377^v430^v440), v315)
					v505 = base.I32_rotl(v500^(v404^v435^v445), v315)
					v510 = base.I32_rotl(v505^(v409^v440^v448), v315)
					v515 = base.I32_rotl(v510^(v445^v465^v474), v315)
					v518 = base.I32_rotl(v448^v468^v479^v515, v315)
					v523 = base.I32_rotl(v425^v453^v485^v468, v315)
					v528 = base.I32_rotl(v523^(v430^v458^v490), v315)
					v535 = base.I32_rotl(v465^v485^v523^v479, v315)
					v538 = base.I32_rotl(v528^(v468^v490)^v535, v315)
					v544 = base.I32_rotl(v474^v523^v535^v518, v315)
					v549 = base.I32_rotl(v544^(v479^v528^v538), v315)
					v555 = base.I32_rotl(v435^v485^v495^v528, v315)
					v560 = base.I32_rotl(v555^(v440^v490^v500), v315)
					v565 = base.I32_rotl(v560^(v445^v495^v505), v315)
					v570 = base.I32_rotl(v565^(v448^v500^v510), v315)
					v575 = base.I32_rotl(v570^(v474^v505^v515), v315)
					v580 = base.I32_rotl(v575^(v479^v510^v518), v315)
					v585 = base.I32_rotl(v580^(v515^v535^v544), v315)
					v588 = base.I32_rotl(v518^v538^v549^v585, v315)
					v593 = base.I32_rotl(v495^v523^v555^v538, v315)
					v598 = base.I32_rotl(v593^(v535^v555)^v549, v315)
					v603 = base.I32_rotl(v500^v528^v560^v593, v315)
					v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
					v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
					v606 = int32(5)
					v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
					v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
					v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v617 = int32(1518500249)
					v618 = v604 + base.I32_rotl(v605, v606) + v311 + (v610&(v611^v612) ^ v611) + v617
					v619 = int32(30)
					v620 = base.I32_rotl(v618, v619)
					v623 = base.I32_rotl(v610, v619)
					v634 = v611 + ((v623^v612)&v605 ^ v612) + v327 + base.I32_rotl(v618, v606) + v617
					v636 = base.I32_rotl(v605, v619)
					v650 = v310 + v612 + (v618&(v623^v636) ^ v623) + base.I32_rotl(v634, v606) + v617
					v655 = v623 + v319 + (v634&(v620^v636) ^ v636) + base.I32_rotl(v650, v606) + v617
					v657 = base.I32_rotl(v650, v619)
					v659 = base.I32_rotl(v634, v619)
					v673 = v636 + v350 + (v650&(v620^v659) ^ v620) + base.I32_rotl(v655, v606) + v617
					v678 = v318 + v620 + (v655&(v657^v659) ^ v659) + base.I32_rotl(v673, v606) + v617
					v680 = base.I32_rotl(v678, v619)
					v683 = base.I32_rotl(v655, v619)
					v694 = v659 + v334 + (v673&(v657^v683) ^ v657) + base.I32_rotl(v678, v606) + v617
					v696 = base.I32_rotl(v673, v619)
					v710 = v657 + v356 + (v678&(v696^v683) ^ v683) + base.I32_rotl(v694, v606) + v617
					v715 = v309 + v683 + (v694&(v680^v696) ^ v696) + base.I32_rotl(v710, v606) + v617
					v717 = base.I32_rotl(v710, v619)
					v719 = base.I32_rotl(v694, v619)
					v733 = v696 + v326 + (v710&(v719^v680) ^ v680) + base.I32_rotl(v715, v606) + v617
					v738 = v346 + v680 + (v715&(v717^v719) ^ v719) + base.I32_rotl(v733, v606) + v617
					v740 = base.I32_rotl(v738, v619)
					v743 = base.I32_rotl(v715, v619)
					v754 = v719 + v317 + (v733&(v743^v717) ^ v717) + base.I32_rotl(v738, v606) + v617
					v756 = base.I32_rotl(v733, v619)
					v770 = v717 + v378 + (v738&(v756^v743) ^ v743) + base.I32_rotl(v754, v606) + v617
					v775 = v308 + v743 + (v754&(v740^v756) ^ v756) + base.I32_rotl(v770, v606) + v617
					v777 = base.I32_rotl(v770, v619)
					v779 = base.I32_rotl(v754, v619)
					v793 = v756 + v325 + (v770&(v740^v779) ^ v740) + base.I32_rotl(v775, v606) + v617
					v798 = v349 + v740 + (v775&(v777^v779) ^ v779) + base.I32_rotl(v793, v606) + v617
					v800 = base.I32_rotl(v798, v619)
					v804 = base.I32_rotl(v793, v619)
					v806 = base.I32_rotl(v775, v619)
					v820 = v316 + v779 + (v793&(v806^v777) ^ v777) + base.I32_rotl(v798, v606) + v617
					v825 = v332 + v777 + (v798&(v804^v806) ^ v806) + base.I32_rotl(v820, v606) + v617
					v827 = base.I32_rotl(v825, v619)
					v829 = base.I32_rotl(v820, v619)
					v840 = v806 + v355 + (v820&(v804^v800) ^ v804) + base.I32_rotl(v825, v606) + v617
					v852 = v804 + v324 + (v825&(v800^v829) ^ v800) + base.I32_rotl(v840, v606) + v617
					v856 = int32(1859775393)
					v857 = v383 + v800 + (v827 ^ v829 ^ v840) + base.I32_rotl(v852, v606) + v856
					v859 = base.I32_rotl(v857, v619)
					v863 = base.I32_rotl(v852, v619)
					v865 = base.I32_rotl(v840, v619)
					v877 = v829 + v361 + (v865 ^ v827 ^ v852) + base.I32_rotl(v857, v606) + v856
					v882 = v339 + v827 + (v863 ^ v865 ^ v857) + base.I32_rotl(v877, v606) + v856
					v884 = base.I32_rotl(v882, v619)
					v886 = base.I32_rotl(v877, v619)
					v896 = v865 + v388 + (v863 ^ v859 ^ v877) + base.I32_rotl(v882, v606) + v856
					v907 = v863 + v364 + (v859 ^ v886 ^ v882) + base.I32_rotl(v896, v606) + v856
					v912 = v344 + v859 + (v884 ^ v886 ^ v896) + base.I32_rotl(v907, v606) + v856
					v914 = base.I32_rotl(v912, v619)
					v918 = base.I32_rotl(v907, v619)
					v920 = base.I32_rotl(v896, v619)
					v932 = v886 + v415 + (v920 ^ v884 ^ v907) + base.I32_rotl(v912, v606) + v856
					v937 = v884 + v369 + (v918 ^ v920 ^ v912) + base.I32_rotl(v932, v606) + v856
					v939 = base.I32_rotl(v937, v619)
					v941 = base.I32_rotl(v932, v619)
					v951 = v920 + v395 + (v918 ^ v914 ^ v932) + base.I32_rotl(v937, v606) + v856
					v962 = v918 + v420 + (v914 ^ v941 ^ v937) + base.I32_rotl(v951, v606) + v856
					v967 = v374 + v914 + (v939 ^ v941 ^ v951) + base.I32_rotl(v962, v606) + v856
					v969 = base.I32_rotl(v967, v619)
					v973 = base.I32_rotl(v962, v619)
					v975 = base.I32_rotl(v951, v619)
					v987 = v941 + v398 + (v975 ^ v939 ^ v962) + base.I32_rotl(v967, v606) + v856
					v992 = v939 + v425 + (v973 ^ v975 ^ v967) + base.I32_rotl(v987, v606) + v856
					v994 = base.I32_rotl(v992, v619)
					v996 = base.I32_rotl(v987, v619)
					v1006 = v975 + v377 + (v973 ^ v969 ^ v987) + base.I32_rotl(v992, v606) + v856
					v1017 = v973 + v453 + (v969 ^ v996 ^ v992) + base.I32_rotl(v1006, v606) + v856
					v1022 = v430 + v969 + (v994 ^ v996 ^ v1006) + base.I32_rotl(v1017, v606) + v856
					v1024 = base.I32_rotl(v1022, v619)
					v1027 = base.I32_rotl(v1006, v619)
					v1037 = v996 + v404 + (v1027 ^ v994 ^ v1017) + base.I32_rotl(v1022, v606) + v856
					v1039 = base.I32_rotl(v1017, v619)
					v1051 = v994 + v458 + (v1027 ^ v1039 ^ v1022) + base.I32_rotl(v1037, v606) + v856
					v1056 = v435 + v1027 + (v1037 ^ (v1024 ^ v1039)) + base.I32_rotl(v1051, v606) + v856
					v1058 = base.I32_rotl(v1051, v619)
					v1061 = base.I32_rotl(v1037, v619)
					v1074 = v1039 + v409 + (v1061 ^ v1024 ^ v1051) + base.I32_rotl(v1056, v606) + v856
					v1078 = int32(1894007588)
					v1079 = v485 + v1024 + ((v1056|v1058)&v1061 | v1056&v1058) + base.I32_rotl(v1074, v606) - v1078
					v1081 = base.I32_rotl(v1079, v619)
					v1084 = base.I32_rotl(v1056, v619)
					v1096 = v1061 + v440 + ((v1084|v1074)&v1058 | v1084&v1074) + base.I32_rotl(v1079, v606) - v1078
					v1099 = base.I32_rotl(v1074, v619)
					v1114 = v1058 + v465 + ((v1099|v1079)&v1084 | v1099&v1079) + base.I32_rotl(v1096, v606) - v1078
					v1119 = v490 + v1084 + ((v1096|v1081)&v1099 | v1096&v1081) + base.I32_rotl(v1114, v606) - v1078
					v1121 = base.I32_rotl(v1114, v619)
					v1124 = base.I32_rotl(v1096, v619)
					v1139 = v1099 + v445 + ((v1114|v1124)&v1081 | v1114&v1124) + base.I32_rotl(v1119, v606) - v1078
					v1144 = v468 + v1081 + ((v1119|v1121)&v1124 | v1119&v1121) + base.I32_rotl(v1139, v606) - v1078
					v1146 = base.I32_rotl(v1144, v619)
					v1149 = base.I32_rotl(v1119, v619)
					v1161 = v1124 + v495 + ((v1139|v1149)&v1121 | v1139&v1149) + base.I32_rotl(v1144, v606) - v1078
					v1164 = base.I32_rotl(v1139, v619)
					v1179 = v1121 + v448 + ((v1164|v1144)&v1149 | v1164&v1144) + base.I32_rotl(v1161, v606) - v1078
					v1184 = v523 + v1149 + ((v1161|v1146)&v1164 | v1161&v1146) + base.I32_rotl(v1179, v606) - v1078
					v1186 = base.I32_rotl(v1179, v619)
					v1189 = base.I32_rotl(v1161, v619)
					v1204 = v1164 + v500 + ((v1179|v1189)&v1146 | v1179&v1189) + base.I32_rotl(v1184, v606) - v1078
					v1209 = v474 + v1146 + ((v1184|v1186)&v1189 | v1184&v1186) + base.I32_rotl(v1204, v606) - v1078
					v1211 = base.I32_rotl(v1209, v619)
					v1214 = base.I32_rotl(v1184, v619)
					v1226 = v1189 + v528 + ((v1204|v1214)&v1186 | v1204&v1214) + base.I32_rotl(v1209, v606) - v1078
					v1229 = base.I32_rotl(v1204, v619)
					v1244 = v1186 + v505 + ((v1229|v1209)&v1214 | v1229&v1209) + base.I32_rotl(v1226, v606) - v1078
					v1249 = v479 + v1214 + ((v1226|v1211)&v1229 | v1226&v1211) + base.I32_rotl(v1244, v606) - v1078
					v1251 = base.I32_rotl(v1244, v619)
					v1254 = base.I32_rotl(v1226, v619)
					v1269 = v1229 + v555 + ((v1244|v1254)&v1211 | v1244&v1254) + base.I32_rotl(v1249, v606) - v1078
					v1274 = v510 + v1211 + ((v1249|v1251)&v1254 | v1249&v1251) + base.I32_rotl(v1269, v606) - v1078
					v1276 = base.I32_rotl(v1274, v619)
					v1280 = base.I32_rotl(v1249, v619)
					v1282 = base.I32_rotl(v1269, v619)
					v1298 = v1254 + v535 + ((v1269|v1280)&v1251 | v1269&v1280) + base.I32_rotl(v1274, v606) - v1078
					v1303 = v1251 + v560 + (v1280&(v1274|v1282) | v1274&v1282) + base.I32_rotl(v1298, v606) - v1078
					v1305 = base.I32_rotl(v1303, v619)
					v1307 = base.I32_rotl(v1298, v619)
					v1319 = v1280 + v515 + ((v1298|v1276)&v1282 | v1298&v1276) + base.I32_rotl(v1303, v606) - v1078
					v1332 = v1282 + v538 + ((v1303|v1307)&v1276 | v1303&v1307) + base.I32_rotl(v1319, v606) - v1078
					v1336 = int32(899497514)
					v1337 = v565 + v1276 + (v1305 ^ v1307 ^ v1319) + base.I32_rotl(v1332, v606) - v1336
					v1339 = base.I32_rotl(v1337, v619)
					v1343 = base.I32_rotl(v1332, v619)
					v1345 = base.I32_rotl(v1319, v619)
					v1357 = v1307 + v518 + (v1345 ^ v1305 ^ v1332) + base.I32_rotl(v1337, v606) - v1336
					v1362 = v1305 + v593 + (v1343 ^ v1345 ^ v1337) + base.I32_rotl(v1357, v606) - v1336
					v1364 = base.I32_rotl(v1362, v619)
					v1366 = base.I32_rotl(v1357, v619)
					v1376 = v1345 + v570 + (v1339 ^ v1343 ^ v1357) + base.I32_rotl(v1362, v606) - v1336
					v1387 = v1343 + v544 + (v1366 ^ v1339 ^ v1362) + base.I32_rotl(v1376, v606) - v1336
					v1392 = v603 + v1339 + (v1364 ^ v1366 ^ v1376) + base.I32_rotl(v1387, v606) - v1336
					v1394 = base.I32_rotl(v1392, v619)
					v1398 = base.I32_rotl(v1387, v619)
					v1400 = base.I32_rotl(v1376, v619)
					v1412 = v1366 + v575 + (v1400 ^ v1364 ^ v1387) + base.I32_rotl(v1392, v606) - v1336
					v1417 = v1364 + v549 + (v1398 ^ v1400 ^ v1392) + base.I32_rotl(v1412, v606) - v1336
					v1419 = base.I32_rotl(v1417, v619)
					v1421 = base.I32_rotl(v1412, v619)
					v1427 = base.I32_rotl(v505^v555^v565^v603, v315)
					v1436 = v1427 + v1400 + (v1394 ^ v1398 ^ v1412) + base.I32_rotl(v1417, v606) - v1336
					v1447 = v1398 + v580 + (v1421 ^ v1394 ^ v1417) + base.I32_rotl(v1436, v606) - v1336
					v1452 = v598 + v1394 + (v1419 ^ v1421 ^ v1436) + base.I32_rotl(v1447, v606) - v1336
					v1454 = base.I32_rotl(v1452, v619)
					v1458 = base.I32_rotl(v1447, v619)
					v1460 = base.I32_rotl(v1436, v619)
					v1468 = base.I32_rotl(v510^v560^v570^v1427, v315)
					v1477 = v1468 + v1421 + (v1460 ^ v1419 ^ v1447) + base.I32_rotl(v1452, v606) - v1336
					v1482 = v1419 + v585 + (v1458 ^ v1460 ^ v1452) + base.I32_rotl(v1477, v606) - v1336
					v1484 = base.I32_rotl(v1482, v619)
					v1486 = base.I32_rotl(v1477, v619)
					v1492 = base.I32_rotl(v538^v560^v603^v598, v315)
					v1501 = v1492 + v1460 + (v1454 ^ v1458 ^ v1477) + base.I32_rotl(v1482, v606) - v1336
					v1508 = base.I32_rotl(v515^v565^v575^v1468, v315)
					v1517 = v1508 + v1458 + (v1486 ^ v1454 ^ v1482) + base.I32_rotl(v1501, v606) - v1336
					v1522 = v588 + v1454 + (v1484 ^ v1486 ^ v1501) + base.I32_rotl(v1517, v606) - v1336
					v1524 = base.I32_rotl(v1522, v619)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v1524 + v604
					v1531 = base.I32_rotl(v565^v593^v1427^v1492, v315)
					v1534 = base.I32_rotl(v1501, v619)
					v1542 = v1531 + v1486 + (v1534 ^ v1484 ^ v1517) + base.I32_rotl(v1522, v606) - v1336
					v1544 = base.I32_rotl(v1542, v619)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v611 + v1544
					v1554 = base.I32_rotl(v1517, v619)
					v1562 = base.I32_rotl(v518^v570^v580^v1508, v315) + v1484 + (v1554 ^ v1534 ^ v1522) + base.I32_rotl(v1542, v606) - v1336
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v612 + base.I32_rotl(v1562, v619)
					v1580 = base.I32_rotl(v593^v544^v598^v588, v315) + v1534 + (v1554 ^ v1524 ^ v1542) + base.I32_rotl(v1562, v606) - v1336
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v610 + v1580
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v605 + base.I32_rotl(v570^v603^v1468^v1531, v315) + v1554 + (v1524 ^ v1544 ^ v1562) + base.I32_rotl(v1580, v606) - v1336
					v1599 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1599
					v1603 = v1599
				} else {
					v1603 = v22
				}
				v1606 = int32(56) - v1603
				if v1606 != 0 {
					base.MemoryFill(m, v1603+v17, int32(0), v1606)
				} else {
				}
				v1610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v1611 = int32(16)
				v1614 = int32(-16711936)
				v1616 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v1610^base.I32_rotr(v1610, v1611))&v1614)>>(uint(v1616)%32)) ^ base.I32_rotr(v1610, v1616)
				v1622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v1622^base.I32_rotr(v1622, v1611))&v1614)>>(uint(v1616)%32)) ^ base.I32_rotr(v1622, v1616)
				v1634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v1634^base.I32_rotr(v1634, v1611))&v1614)>>(uint(v1616)%32)) ^ base.I32_rotr(v1634, v1616)
				v1646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(base.Ui32((v1646^base.I32_rotr(v1646, v1611))&v1614)>>(uint(v1616)%32)) ^ base.I32_rotr(v1646, v1616)
				v1658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32((v1658^base.I32_rotr(v1658, v1611))&v1614)>>(uint(v1616)%32)) ^ base.I32_rotr(v1658, v1616)
				v1670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(base.Ui32((v1670^base.I32_rotr(v1670, v1611))&v1614)>>(uint(v1616)%32)) ^ base.I32_rotr(v1670, v1616)
				v1682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(base.Ui32((v1682^base.I32_rotr(v1682, v1611))&v1614)>>(uint(v1616)%32)) ^ base.I32_rotr(v1682, v1616)
				v1694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(base.Ui32((v1694^base.I32_rotr(v1694, v1611))&v1614)>>(uint(v1616)%32)) ^ base.I32_rotr(v1694, v1616)
				v1706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(base.Ui32((v1706^base.I32_rotr(v1706, v1611))&v1614)>>(uint(v1616)%32)) ^ base.I32_rotr(v1706, v1616)
				v1718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(base.Ui32((v1718^base.I32_rotr(v1718, v1611))&v1614)>>(uint(v1616)%32)) ^ base.I32_rotr(v1718, v1616)
				v1730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(base.Ui32((v1730^base.I32_rotr(v1730, v1611))&v1614)>>(uint(v1616)%32)) ^ base.I32_rotr(v1730, v1616)
				v1742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(base.Ui32((v1742^base.I32_rotr(v1742, v1611))&v1614)>>(uint(v1616)%32)) ^ base.I32_rotr(v1742, v1616)
				v1754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(base.Ui32((v1754^base.I32_rotr(v1754, v1611))&v1614)>>(uint(v1616)%32)) ^ base.I32_rotr(v1754, v1616)
				v1766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(base.Ui32((v1766^base.I32_rotr(v1766, v1611))&v1614)>>(uint(v1616)%32)) ^ base.I32_rotr(v1766, v1616)
				v1778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v1779 = int32(3)
				v1781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v1784 = v1778<<(uint(v1779)%32) | int32(base.Ui32(v1781)>>(uint(int32(29))%32))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v1784
				v1787 = v1781 << (uint(v1779) % 32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v1787
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v1784
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1787
				v1869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
				v1870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
				v1871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
				v1872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v1876 = int32(1)
				v1877 = base.I32_rotl(v1869^(v1870^(v1871^v1872)), v1876)
				v1878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4)))
				v1879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
				v1880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
				v1885 = base.I32_rotl(v1877^(v1878^(v1879^v1880)), v1876)
				v1886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4)))
				v1887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
				v1888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
				v1893 = base.I32_rotl(v1886^(v1887^(v1880^v1888)), v1876)
				v1895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
				v1900 = base.I32_rotl(v1870^v1895^v1886^v1885, v1876)
				v1905 = base.I32_rotl(v1900^(v1878^v1887^v1893), v1876)
				v1907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
				v1910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
				v1911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
				v1916 = base.I32_rotl(v1910^(v1911^v1871^v1907), v1876)
				v1917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
				v1922 = base.I32_rotl(v1916^(v1917^v1879^v1869), v1876)
				v1925 = base.I32_rotl(v1907^v1870^v1877^v1922, v1876)
				v1930 = base.I32_rotl(v1925^(v1869^v1878^v1885), v1876)
				v1935 = base.I32_rotl(v1930^(v1877^v1886^v1900), v1876)
				v1938 = base.I32_rotl(v1885^v1893^v1905^v1935, v1876)
				v1939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
				v1944 = base.I32_rotl(v1939^(v1895^v1911)^v1893, v1876)
				v1949 = base.I32_rotl(v1944^(v1887^v1917^v1910), v1876)
				v1956 = base.I32_rotl(v1886^v1939^v1944^v1905, v1876)
				v1959 = base.I32_rotl(v1949^(v1893^v1910)^v1956, v1876)
				v1965 = base.I32_rotl(v1944^v1900^v1956^v1938, v1876)
				v1970 = base.I32_rotl(v1965^(v1905^v1949^v1959), v1876)
				v1976 = base.I32_rotl(v1907^v1939^v1916^v1949, v1876)
				v1981 = base.I32_rotl(v1976^(v1869^v1910^v1922), v1876)
				v1986 = base.I32_rotl(v1981^(v1877^v1916^v1925), v1876)
				v1991 = base.I32_rotl(v1986^(v1885^v1922^v1930), v1876)
				v1996 = base.I32_rotl(v1991^(v1900^v1925^v1935), v1876)
				v2001 = base.I32_rotl(v1996^(v1905^v1930^v1938), v1876)
				v2006 = base.I32_rotl(v2001^(v1935^v1956^v1965), v1876)
				v2009 = base.I32_rotl(v1938^v1959^v1970^v2006, v1876)
				v2014 = base.I32_rotl(v1944^v1916^v1976^v1959, v1876)
				v2019 = base.I32_rotl(v2014^(v1922^v1949^v1981), v1876)
				v2026 = base.I32_rotl(v1956^v1976^v2014^v1970, v1876)
				v2029 = base.I32_rotl(v2019^(v1959^v1981)^v2026, v1876)
				v2035 = base.I32_rotl(v1965^v2014^v2026^v2009, v1876)
				v2040 = base.I32_rotl(v2035^(v1970^v2019^v2029), v1876)
				v2046 = base.I32_rotl(v1925^v1976^v1986^v2019, v1876)
				v2051 = base.I32_rotl(v2046^(v1930^v1981^v1991), v1876)
				v2056 = base.I32_rotl(v2051^(v1935^v1986^v1996), v1876)
				v2061 = base.I32_rotl(v2056^(v1938^v1991^v2001), v1876)
				v2066 = base.I32_rotl(v2061^(v1965^v1996^v2006), v1876)
				v2071 = base.I32_rotl(v2066^(v1970^v2001^v2009), v1876)
				v2076 = base.I32_rotl(v2071^(v2006^v2026^v2035), v1876)
				v2079 = base.I32_rotl(v2009^v2029^v2040^v2076, v1876)
				v2084 = base.I32_rotl(v1986^v2014^v2046^v2029, v1876)
				v2089 = base.I32_rotl(v2084^(v1991^v2019^v2051), v1876)
				v2096 = base.I32_rotl(v2026^v2046^v2084^v2040, v1876)
				v2099 = base.I32_rotl(v2089^(v2029^v2051)^v2096, v1876)
				v2105 = base.I32_rotl(v2035^v2084^v2096^v2079, v1876)
				v2110 = base.I32_rotl(v2105^(v2040^v2089^v2099), v1876)
				v2116 = base.I32_rotl(v1996^v2046^v2056^v2089, v1876)
				v2121 = base.I32_rotl(v2116^(v2001^v2051^v2061), v1876)
				v2126 = base.I32_rotl(v2121^(v2006^v2056^v2066), v1876)
				v2131 = base.I32_rotl(v2126^(v2009^v2061^v2071), v1876)
				v2136 = base.I32_rotl(v2131^(v2035^v2066^v2076), v1876)
				v2141 = base.I32_rotl(v2136^(v2040^v2071^v2079), v1876)
				v2146 = base.I32_rotl(v2141^(v2076^v2096^v2105), v1876)
				v2149 = base.I32_rotl(v2079^v2099^v2110^v2146, v1876)
				v2154 = base.I32_rotl(v2056^v2084^v2116^v2099, v1876)
				v2159 = base.I32_rotl(v2154^(v2096^v2116)^v2110, v1876)
				v2164 = base.I32_rotl(v2061^v2089^v2121^v2154, v1876)
				v2165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				v2166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
				v2167 = int32(5)
				v2171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				v2172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
				v2173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v2178 = int32(1518500249)
				v2179 = v2165 + base.I32_rotl(v2166, v2167) + v1872 + (v2171&(v2172^v2173) ^ v2172) + v2178
				v2180 = int32(30)
				v2181 = base.I32_rotl(v2179, v2180)
				v2184 = base.I32_rotl(v2171, v2180)
				v2195 = v2172 + ((v2184^v2173)&v2166 ^ v2173) + v1888 + base.I32_rotl(v2179, v2167) + v2178
				v2197 = base.I32_rotl(v2166, v2180)
				v2211 = v1871 + v2173 + (v2179&(v2184^v2197) ^ v2184) + base.I32_rotl(v2195, v2167) + v2178
				v2216 = v2184 + v1880 + (v2195&(v2181^v2197) ^ v2197) + base.I32_rotl(v2211, v2167) + v2178
				v2218 = base.I32_rotl(v2211, v2180)
				v2220 = base.I32_rotl(v2195, v2180)
				v2234 = v2197 + v1911 + (v2211&(v2181^v2220) ^ v2181) + base.I32_rotl(v2216, v2167) + v2178
				v2239 = v1879 + v2181 + (v2216&(v2218^v2220) ^ v2220) + base.I32_rotl(v2234, v2167) + v2178
				v2241 = base.I32_rotl(v2239, v2180)
				v2244 = base.I32_rotl(v2216, v2180)
				v2255 = v2220 + v1895 + (v2234&(v2218^v2244) ^ v2218) + base.I32_rotl(v2239, v2167) + v2178
				v2257 = base.I32_rotl(v2234, v2180)
				v2271 = v2218 + v1917 + (v2239&(v2257^v2244) ^ v2244) + base.I32_rotl(v2255, v2167) + v2178
				v2276 = v1870 + v2244 + (v2255&(v2241^v2257) ^ v2257) + base.I32_rotl(v2271, v2167) + v2178
				v2278 = base.I32_rotl(v2271, v2180)
				v2280 = base.I32_rotl(v2255, v2180)
				v2294 = v2257 + v1887 + (v2271&(v2280^v2241) ^ v2241) + base.I32_rotl(v2276, v2167) + v2178
				v2299 = v1907 + v2241 + (v2276&(v2278^v2280) ^ v2280) + base.I32_rotl(v2294, v2167) + v2178
				v2301 = base.I32_rotl(v2299, v2180)
				v2304 = base.I32_rotl(v2276, v2180)
				v2315 = v2280 + v1878 + (v2294&(v2304^v2278) ^ v2278) + base.I32_rotl(v2299, v2167) + v2178
				v2317 = base.I32_rotl(v2294, v2180)
				v2331 = v2278 + v1939 + (v2299&(v2317^v2304) ^ v2304) + base.I32_rotl(v2315, v2167) + v2178
				v2336 = v1869 + v2304 + (v2315&(v2301^v2317) ^ v2317) + base.I32_rotl(v2331, v2167) + v2178
				v2338 = base.I32_rotl(v2331, v2180)
				v2340 = base.I32_rotl(v2315, v2180)
				v2354 = v2317 + v1886 + (v2331&(v2301^v2340) ^ v2301) + base.I32_rotl(v2336, v2167) + v2178
				v2359 = v1910 + v2301 + (v2336&(v2338^v2340) ^ v2340) + base.I32_rotl(v2354, v2167) + v2178
				v2361 = base.I32_rotl(v2359, v2180)
				v2365 = base.I32_rotl(v2354, v2180)
				v2367 = base.I32_rotl(v2336, v2180)
				v2381 = v1877 + v2340 + (v2354&(v2367^v2338) ^ v2338) + base.I32_rotl(v2359, v2167) + v2178
				v2386 = v1893 + v2338 + (v2359&(v2365^v2367) ^ v2367) + base.I32_rotl(v2381, v2167) + v2178
				v2388 = base.I32_rotl(v2386, v2180)
				v2390 = base.I32_rotl(v2381, v2180)
				v2401 = v2367 + v1916 + (v2381&(v2365^v2361) ^ v2365) + base.I32_rotl(v2386, v2167) + v2178
				v2413 = v2365 + v1885 + (v2386&(v2361^v2390) ^ v2361) + base.I32_rotl(v2401, v2167) + v2178
				v2417 = int32(1859775393)
				v2418 = v1944 + v2361 + (v2388 ^ v2390 ^ v2401) + base.I32_rotl(v2413, v2167) + v2417
				v2420 = base.I32_rotl(v2418, v2180)
				v2424 = base.I32_rotl(v2413, v2180)
				v2426 = base.I32_rotl(v2401, v2180)
				v2438 = v2390 + v1922 + (v2426 ^ v2388 ^ v2413) + base.I32_rotl(v2418, v2167) + v2417
				v2443 = v1900 + v2388 + (v2424 ^ v2426 ^ v2418) + base.I32_rotl(v2438, v2167) + v2417
				v2445 = base.I32_rotl(v2443, v2180)
				v2447 = base.I32_rotl(v2438, v2180)
				v2457 = v2426 + v1949 + (v2424 ^ v2420 ^ v2438) + base.I32_rotl(v2443, v2167) + v2417
				v2468 = v2424 + v1925 + (v2420 ^ v2447 ^ v2443) + base.I32_rotl(v2457, v2167) + v2417
				v2473 = v1905 + v2420 + (v2445 ^ v2447 ^ v2457) + base.I32_rotl(v2468, v2167) + v2417
				v2475 = base.I32_rotl(v2473, v2180)
				v2479 = base.I32_rotl(v2468, v2180)
				v2481 = base.I32_rotl(v2457, v2180)
				v2493 = v2447 + v1976 + (v2481 ^ v2445 ^ v2468) + base.I32_rotl(v2473, v2167) + v2417
				v2498 = v2445 + v1930 + (v2479 ^ v2481 ^ v2473) + base.I32_rotl(v2493, v2167) + v2417
				v2500 = base.I32_rotl(v2498, v2180)
				v2502 = base.I32_rotl(v2493, v2180)
				v2512 = v2481 + v1956 + (v2479 ^ v2475 ^ v2493) + base.I32_rotl(v2498, v2167) + v2417
				v2523 = v2479 + v1981 + (v2475 ^ v2502 ^ v2498) + base.I32_rotl(v2512, v2167) + v2417
				v2528 = v1935 + v2475 + (v2500 ^ v2502 ^ v2512) + base.I32_rotl(v2523, v2167) + v2417
				v2530 = base.I32_rotl(v2528, v2180)
				v2534 = base.I32_rotl(v2523, v2180)
				v2536 = base.I32_rotl(v2512, v2180)
				v2548 = v2502 + v1959 + (v2536 ^ v2500 ^ v2523) + base.I32_rotl(v2528, v2167) + v2417
				v2553 = v2500 + v1986 + (v2534 ^ v2536 ^ v2528) + base.I32_rotl(v2548, v2167) + v2417
				v2555 = base.I32_rotl(v2553, v2180)
				v2557 = base.I32_rotl(v2548, v2180)
				v2567 = v2536 + v1938 + (v2534 ^ v2530 ^ v2548) + base.I32_rotl(v2553, v2167) + v2417
				v2578 = v2534 + v2014 + (v2530 ^ v2557 ^ v2553) + base.I32_rotl(v2567, v2167) + v2417
				v2583 = v1991 + v2530 + (v2555 ^ v2557 ^ v2567) + base.I32_rotl(v2578, v2167) + v2417
				v2585 = base.I32_rotl(v2583, v2180)
				v2588 = base.I32_rotl(v2567, v2180)
				v2598 = v2557 + v1965 + (v2588 ^ v2555 ^ v2578) + base.I32_rotl(v2583, v2167) + v2417
				v2600 = base.I32_rotl(v2578, v2180)
				v2612 = v2555 + v2019 + (v2588 ^ v2600 ^ v2583) + base.I32_rotl(v2598, v2167) + v2417
				v2617 = v1996 + v2588 + (v2598 ^ (v2585 ^ v2600)) + base.I32_rotl(v2612, v2167) + v2417
				v2619 = base.I32_rotl(v2612, v2180)
				v2622 = base.I32_rotl(v2598, v2180)
				v2635 = v2600 + v1970 + (v2622 ^ v2585 ^ v2612) + base.I32_rotl(v2617, v2167) + v2417
				v2639 = int32(1894007588)
				v2640 = v2046 + v2585 + ((v2617|v2619)&v2622 | v2617&v2619) + base.I32_rotl(v2635, v2167) - v2639
				v2642 = base.I32_rotl(v2640, v2180)
				v2645 = base.I32_rotl(v2617, v2180)
				v2657 = v2622 + v2001 + ((v2645|v2635)&v2619 | v2645&v2635) + base.I32_rotl(v2640, v2167) - v2639
				v2660 = base.I32_rotl(v2635, v2180)
				v2675 = v2619 + v2026 + ((v2660|v2640)&v2645 | v2660&v2640) + base.I32_rotl(v2657, v2167) - v2639
				v2680 = v2051 + v2645 + ((v2657|v2642)&v2660 | v2657&v2642) + base.I32_rotl(v2675, v2167) - v2639
				v2682 = base.I32_rotl(v2675, v2180)
				v2685 = base.I32_rotl(v2657, v2180)
				v2700 = v2660 + v2006 + ((v2675|v2685)&v2642 | v2675&v2685) + base.I32_rotl(v2680, v2167) - v2639
				v2705 = v2029 + v2642 + ((v2680|v2682)&v2685 | v2680&v2682) + base.I32_rotl(v2700, v2167) - v2639
				v2707 = base.I32_rotl(v2705, v2180)
				v2710 = base.I32_rotl(v2680, v2180)
				v2722 = v2685 + v2056 + ((v2700|v2710)&v2682 | v2700&v2710) + base.I32_rotl(v2705, v2167) - v2639
				v2725 = base.I32_rotl(v2700, v2180)
				v2740 = v2682 + v2009 + ((v2725|v2705)&v2710 | v2725&v2705) + base.I32_rotl(v2722, v2167) - v2639
				v2745 = v2084 + v2710 + ((v2722|v2707)&v2725 | v2722&v2707) + base.I32_rotl(v2740, v2167) - v2639
				v2747 = base.I32_rotl(v2740, v2180)
				v2750 = base.I32_rotl(v2722, v2180)
				v2765 = v2725 + v2061 + ((v2740|v2750)&v2707 | v2740&v2750) + base.I32_rotl(v2745, v2167) - v2639
				v2770 = v2035 + v2707 + ((v2745|v2747)&v2750 | v2745&v2747) + base.I32_rotl(v2765, v2167) - v2639
				v2772 = base.I32_rotl(v2770, v2180)
				v2775 = base.I32_rotl(v2745, v2180)
				v2787 = v2750 + v2089 + ((v2765|v2775)&v2747 | v2765&v2775) + base.I32_rotl(v2770, v2167) - v2639
				v2790 = base.I32_rotl(v2765, v2180)
				v2805 = v2747 + v2066 + ((v2790|v2770)&v2775 | v2790&v2770) + base.I32_rotl(v2787, v2167) - v2639
				v2810 = v2040 + v2775 + ((v2787|v2772)&v2790 | v2787&v2772) + base.I32_rotl(v2805, v2167) - v2639
				v2812 = base.I32_rotl(v2805, v2180)
				v2815 = base.I32_rotl(v2787, v2180)
				v2830 = v2790 + v2116 + ((v2805|v2815)&v2772 | v2805&v2815) + base.I32_rotl(v2810, v2167) - v2639
				v2835 = v2071 + v2772 + ((v2810|v2812)&v2815 | v2810&v2812) + base.I32_rotl(v2830, v2167) - v2639
				v2837 = base.I32_rotl(v2835, v2180)
				v2841 = base.I32_rotl(v2810, v2180)
				v2843 = base.I32_rotl(v2830, v2180)
				v2859 = v2815 + v2096 + ((v2830|v2841)&v2812 | v2830&v2841) + base.I32_rotl(v2835, v2167) - v2639
				v2864 = v2812 + v2121 + (v2841&(v2835|v2843) | v2835&v2843) + base.I32_rotl(v2859, v2167) - v2639
				v2866 = base.I32_rotl(v2864, v2180)
				v2868 = base.I32_rotl(v2859, v2180)
				v2880 = v2841 + v2076 + ((v2859|v2837)&v2843 | v2859&v2837) + base.I32_rotl(v2864, v2167) - v2639
				v2893 = v2843 + v2099 + ((v2864|v2868)&v2837 | v2864&v2868) + base.I32_rotl(v2880, v2167) - v2639
				v2897 = int32(899497514)
				v2898 = v2126 + v2837 + (v2866 ^ v2868 ^ v2880) + base.I32_rotl(v2893, v2167) - v2897
				v2900 = base.I32_rotl(v2898, v2180)
				v2904 = base.I32_rotl(v2893, v2180)
				v2906 = base.I32_rotl(v2880, v2180)
				v2918 = v2868 + v2079 + (v2906 ^ v2866 ^ v2893) + base.I32_rotl(v2898, v2167) - v2897
				v2923 = v2866 + v2154 + (v2904 ^ v2906 ^ v2898) + base.I32_rotl(v2918, v2167) - v2897
				v2925 = base.I32_rotl(v2923, v2180)
				v2927 = base.I32_rotl(v2918, v2180)
				v2937 = v2906 + v2131 + (v2900 ^ v2904 ^ v2918) + base.I32_rotl(v2923, v2167) - v2897
				v2948 = v2904 + v2105 + (v2927 ^ v2900 ^ v2923) + base.I32_rotl(v2937, v2167) - v2897
				v2953 = v2164 + v2900 + (v2925 ^ v2927 ^ v2937) + base.I32_rotl(v2948, v2167) - v2897
				v2955 = base.I32_rotl(v2953, v2180)
				v2959 = base.I32_rotl(v2948, v2180)
				v2961 = base.I32_rotl(v2937, v2180)
				v2973 = v2927 + v2136 + (v2961 ^ v2925 ^ v2948) + base.I32_rotl(v2953, v2167) - v2897
				v2978 = v2925 + v2110 + (v2959 ^ v2961 ^ v2953) + base.I32_rotl(v2973, v2167) - v2897
				v2980 = base.I32_rotl(v2978, v2180)
				v2982 = base.I32_rotl(v2973, v2180)
				v2988 = base.I32_rotl(v2066^v2116^v2126^v2164, v1876)
				v2997 = v2988 + v2961 + (v2955 ^ v2959 ^ v2973) + base.I32_rotl(v2978, v2167) - v2897
				v3008 = v2959 + v2141 + (v2982 ^ v2955 ^ v2978) + base.I32_rotl(v2997, v2167) - v2897
				v3013 = v2159 + v2955 + (v2980 ^ v2982 ^ v2997) + base.I32_rotl(v3008, v2167) - v2897
				v3015 = base.I32_rotl(v3013, v2180)
				v3019 = base.I32_rotl(v3008, v2180)
				v3021 = base.I32_rotl(v2997, v2180)
				v3029 = base.I32_rotl(v2071^v2121^v2131^v2988, v1876)
				v3038 = v3029 + v2982 + (v3021 ^ v2980 ^ v3008) + base.I32_rotl(v3013, v2167) - v2897
				v3043 = v2980 + v2146 + (v3019 ^ v3021 ^ v3013) + base.I32_rotl(v3038, v2167) - v2897
				v3045 = base.I32_rotl(v3043, v2180)
				v3047 = base.I32_rotl(v3038, v2180)
				v3053 = base.I32_rotl(v2099^v2121^v2164^v2159, v1876)
				v3062 = v3053 + v3021 + (v3015 ^ v3019 ^ v3038) + base.I32_rotl(v3043, v2167) - v2897
				v3069 = base.I32_rotl(v2076^v2126^v2136^v3029, v1876)
				v3078 = v3069 + v3019 + (v3047 ^ v3015 ^ v3043) + base.I32_rotl(v3062, v2167) - v2897
				v3083 = v2149 + v3015 + (v3045 ^ v3047 ^ v3062) + base.I32_rotl(v3078, v2167) - v2897
				v3085 = base.I32_rotl(v3083, v2180)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v3085 + v2165
				v3092 = base.I32_rotl(v2126^v2154^v2988^v3053, v1876)
				v3095 = base.I32_rotl(v3062, v2180)
				v3103 = v3092 + v3047 + (v3095 ^ v3045 ^ v3078) + base.I32_rotl(v3083, v2167) - v2897
				v3105 = base.I32_rotl(v3103, v2180)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v2172 + v3105
				v3115 = base.I32_rotl(v3078, v2180)
				v3123 = base.I32_rotl(v2079^v2131^v2141^v3069, v1876) + v3045 + (v3115 ^ v3095 ^ v3083) + base.I32_rotl(v3103, v2167) - v2897
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v2173 + base.I32_rotl(v3123, v2180)
				v3141 = base.I32_rotl(v2154^v2105^v2159^v2149, v1876) + v3095 + (v3115 ^ v3085 ^ v3103) + base.I32_rotl(v3123, v2167) - v2897
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v2171 + v3141
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v2166 + base.I32_rotl(v2131^v2164^v3029^v3092, v1876) + v3115 + (v3085 ^ v3105 ^ v3123) + base.I32_rotl(v3141, v2167) - v2897
				v3160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
				v3161 = int32(16)
				v3164 = int32(-16711936)
				v3166 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(base.Ui32((v3160^base.I32_rotr(v3160, v3161))&v3164)>>(uint(v3166)%32)) ^ base.I32_rotr(v3160, v3166)
				v3172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(base.Ui32((v3172^base.I32_rotr(v3172, v3161))&v3164)>>(uint(v3166)%32)) ^ base.I32_rotr(v3172, v3166)
				v3184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(base.Ui32((v3184^base.I32_rotr(v3184, v3161))&v3164)>>(uint(v3166)%32)) ^ base.I32_rotr(v3184, v3166)
				v3196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(base.Ui32((v3196^base.I32_rotr(v3196, v3161))&v3164)>>(uint(v3166)%32)) ^ base.I32_rotr(v3196, v3166)
				v3208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				v3218 = int32(base.Ui32((v3208^base.I32_rotr(v3208, v3161))&v3164)>>(uint(v3166)%32)) ^ base.I32_rotr(v3208, v3166)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v3218
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v3218
				v3221 = int32(76)
				v3223 = int32(0)
				base.Simd_p_fx24(m, l0, l1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(-1009589776)
				v3227, v3227__h = 0xefcdab8967452301, 0x1032547698badcfe
				base.Simd_p_v128_store(m, l0, v3221, v3227, v3227__h)
				base.MemoryFill(m, l0, v3223, v3221)
				v3234 = int32(0)
			}
		}
	}
	return v3234
}
func F_wc_ShaFinalRaw(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v74 int32
	_ = v74
	v7 = int32(-173)
	if l0 == int32(0) {
		v74 = v7
	} else {
		if l1 == int32(0) {
			v74 = v7
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			v17 = int32(16)
			v20 = int32(-16711936)
			v22 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(base.Ui32((v16^base.I32_rotr(v16, v17))&v20)>>(uint(v22)%32)) ^ base.I32_rotr(v16, v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(base.Ui32((v15^base.I32_rotr(v15, v17))&v20)>>(uint(v22)%32)) ^ base.I32_rotr(v15, v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(base.Ui32((v14^base.I32_rotr(v14, v17))&v20)>>(uint(v22)%32)) ^ base.I32_rotr(v14, v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(base.Ui32((v13^base.I32_rotr(v13, v17))&v20)>>(uint(v22)%32)) ^ base.I32_rotr(v13, v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(base.Ui32((v12^base.I32_rotr(v12, v17))&v20)>>(uint(v22)%32)) ^ base.I32_rotr(v12, v22)
			v74 = int32(0)
		}
	}
	return v74
}
func F_wc_SignCert_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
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
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	v8 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	switch l4 - int32(12) {
	case 0:
		v22 = int32(0)
		v23 = l5
		v24 = v22
		v25 = v23
		v26 = v8
	case 1:
		v24 = l5
		v25 = v8
		v26 = v8
	default:
		v20 = int32(0)
		v22 = v20
		v23 = v20
		v24 = v22
		v25 = v23
		v26 = v8
	case 7:
		v24 = int32(0)
		v25 = v8
		v26 = l5
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = int64(0)
	v29, v29__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v14, int32(8), v29, v29__h)
	if l0 < int32(0) {
		v64 = l0
		m.G0 = v14 + int32(32)
		return v64
	} else {
		v35 = F_wolfSSL_Malloc(m, int32(1024))
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v35
			if v35 == int32(0) {
				v64 = int32(-125)
				m.G0 = v14 + int32(32)
				return v64
			} else {
				v45 = F_MakeSignature(m, v14+int32(4), l2, l0, v35, v24, v25, v26, l6, l1)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					if v45 < int32(0) {
						v56 = v45
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
						v58 = v56
						v59 = v57
					} else {
						if l3 < l0+v45+int32(12) {
							v56 = int32(-132)
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
							v58 = v56
							v59 = v57
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
							v55 = F_AddSignature(m, l2, l0, v54, v45, l1)
							mBase = m.M
							v58 = v55
							v59 = v54
						}
					}
					if v59 == int32(0) {
						v64 = v58
						m.G0 = v14 + int32(32)
						return v64
					} else {
						F_wolfSSL_Free(m, v59)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							v64 = v58
							m.G0 = v14 + int32(32)
							return v64
						}
					}
				}
			}
		}
	}
}
func F_wc_d2i_PKCS12_fp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v40 int32
	_ = v40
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
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v3
	if l1 == v3 {
		v61 = int32(-173)
		m.G0 = v7 + int32(16)
		return v61
	} else {
		v21 = F_wc_FileLoad(m, l0, v7+int32(12), v7+int32(8), int32(0))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v54 = v21
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				if v56 == int32(0) {
					v61 = v54
					m.G0 = v7 + int32(16)
					return v61
				} else {
					F_wolfSSL_Free(m, v56)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return int32(0)
					} else {
						v61 = v54
						m.G0 = v7 + int32(16)
						return v61
					}
				}
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				if v25 == int32(0) {
					v29 = F_wolfSSL_Malloc(m, int32(20))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int32(0)
					} else {
						if v29 == int32(0) {
							v54 = int32(-125)
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
							if v56 == int32(0) {
								v61 = v54
								m.G0 = v7 + int32(16)
								return v61
							} else {
								F_wolfSSL_Free(m, v56)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									return int32(0)
								} else {
									v61 = v54
									m.G0 = v7 + int32(16)
									return v61
								}
							}
						} else {
							v34 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v34
							v36, v36__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v29, v34, v36, v36__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v29
							v40 = v29
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
							v43 = F_wc_d2i_PKCS12(m, v41, v42, v40)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								if v25 != 0 {
									v54 = v43
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
									if v56 == int32(0) {
										v61 = v54
										m.G0 = v7 + int32(16)
										return v61
									} else {
										F_wolfSSL_Free(m, v56)
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											return int32(0)
										} else {
											v61 = v54
											m.G0 = v7 + int32(16)
											return v61
										}
									}
								} else {
									if v43 == int32(0) {
										v54 = v43
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
										if v56 == int32(0) {
											v61 = v54
											m.G0 = v7 + int32(16)
											return v61
										} else {
											F_wolfSSL_Free(m, v56)
											mBase = m.M
											v60 = m.ExcPending
											if v60 != 0 {
												return int32(0)
											} else {
												v61 = v54
												m.G0 = v7 + int32(16)
												return v61
											}
										}
									} else {
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v47 == int32(0) {
											v54 = v43
											v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
											if v56 == int32(0) {
												v61 = v54
												m.G0 = v7 + int32(16)
												return v61
											} else {
												F_wolfSSL_Free(m, v56)
												mBase = m.M
												v60 = m.ExcPending
												if v60 != 0 {
													return int32(0)
												} else {
													v61 = v54
													m.G0 = v7 + int32(16)
													return v61
												}
											}
										} else {
											F_wc_PKCS12_free(m, v47)
											mBase = m.M
											v51 = m.ExcPending
											if v51 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
												v54 = v43
												v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
												if v56 == int32(0) {
													v61 = v54
													m.G0 = v7 + int32(16)
													return v61
												} else {
													F_wolfSSL_Free(m, v56)
													mBase = m.M
													v60 = m.ExcPending
													if v60 != 0 {
														return int32(0)
													} else {
														v61 = v54
														m.G0 = v7 + int32(16)
														return v61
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
					v40 = v25
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
					v43 = F_wc_d2i_PKCS12(m, v41, v42, v40)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						if v25 != 0 {
							v54 = v43
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
							if v56 == int32(0) {
								v61 = v54
								m.G0 = v7 + int32(16)
								return v61
							} else {
								F_wolfSSL_Free(m, v56)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									return int32(0)
								} else {
									v61 = v54
									m.G0 = v7 + int32(16)
									return v61
								}
							}
						} else {
							if v43 == int32(0) {
								v54 = v43
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
								if v56 == int32(0) {
									v61 = v54
									m.G0 = v7 + int32(16)
									return v61
								} else {
									F_wolfSSL_Free(m, v56)
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return int32(0)
									} else {
										v61 = v54
										m.G0 = v7 + int32(16)
										return v61
									}
								}
							} else {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v47 == int32(0) {
									v54 = v43
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
									if v56 == int32(0) {
										v61 = v54
										m.G0 = v7 + int32(16)
										return v61
									} else {
										F_wolfSSL_Free(m, v56)
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											return int32(0)
										} else {
											v61 = v54
											m.G0 = v7 + int32(16)
											return v61
										}
									}
								} else {
									F_wc_PKCS12_free(m, v47)
									mBase = m.M
									v51 = m.ExcPending
									if v51 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
										v54 = v43
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
										if v56 == int32(0) {
											v61 = v54
											m.G0 = v7 + int32(16)
											return v61
										} else {
											F_wolfSSL_Free(m, v56)
											mBase = m.M
											v60 = m.ExcPending
											if v60 != 0 {
												return int32(0)
											} else {
												v61 = v54
												m.G0 = v7 + int32(16)
												return v61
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
}
