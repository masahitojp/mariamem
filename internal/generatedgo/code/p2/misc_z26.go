package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v108, v108__h uint64
	_, _ = v108, v108__h
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v126 int64
	_ = v126
	var v128 int64
	_ = v128
	var v131 int64
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int64
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int64
	_ = v226
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v607 int32
	_ = v607
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v679, v679__h uint64
	_, _ = v679, v679__h
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v719, v719__h uint64
	_, _ = v719, v719__h
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v769 float64
	_ = v769
	var v770 float64
	_ = v770
	var v771 float64
	_ = v771
	var v774 int32
	_ = v774
	var v775 float64
	_ = v775
	var v776 float64
	_ = v776
	var v777 float64
	_ = v777
	var v779 int32
	_ = v779
	var v780 float64
	_ = v780
	var v781 float64
	_ = v781
	var v783 float64
	_ = v783
	var v787 float64
	_ = v787
	var v792 float64
	_ = v792
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v799 float64
	_ = v799
	var v803 float64
	_ = v803
	var v809 int32
	_ = v809
	var v811 float64
	_ = v811
	var v814 int32
	_ = v814
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v831 int32
	_ = v831
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v845 int64
	_ = v845
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v855 int32
	_ = v855
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	var v877 int32
	_ = v877
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v901 int64
	_ = v901
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v913 int32
	_ = v913
	var v922 int32
	_ = v922
	var v926 int32
	_ = v926
	var v929 int32
	_ = v929
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v941 int32
	_ = v941
	var v942 int64
	_ = v942
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v952 int32
	_ = v952
	var v955 int32
	_ = v955
	var v965 int32
	_ = v965
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v980 int32
	_ = v980
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1011 int32
	_ = v1011
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1026 int32
	_ = v1026
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1043 int32
	_ = v1043
	var v1045 int32
	_ = v1045
	var v1046 int64
	_ = v1046
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1059 int32
	_ = v1059
	var v1082 int64
	_ = v1082
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1099 int64
	_ = v1099
	var v1111 int32
	_ = v1111
	var v1115 int32
	_ = v1115
	var v1116 int64
	_ = v1116
	var v1119 int32
	_ = v1119
	var v1120 int64
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1150 int32
	_ = v1150
	var v1210 int32
	_ = v1210
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1225 int32
	_ = v1225
	var v1227 int32
	_ = v1227
	var v1230 int32
	_ = v1230
	var v1231 int32
	_ = v1231
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1246 int32
	_ = v1246
	var v1251 int32
	_ = v1251
	var v1256 int32
	_ = v1256
	var v1259 int32
	_ = v1259
	var v1269 int32
	_ = v1269
	var v1272 int32
	_ = v1272
	var v1280 int32
	_ = v1280
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1297 int32
	_ = v1297
	var v1302 int32
	_ = v1302
	var v1305 int32
	_ = v1305
	var v1317 int32
	_ = v1317
	var v1318 int32
	_ = v1318
	var v1320 int32
	_ = v1320
	var v1326 int32
	_ = v1326
	var v1327 int32
	_ = v1327
	var v1328 int32
	_ = v1328
	var v1334 int32
	_ = v1334
	var v1337 int32
	_ = v1337
	var v1340 int32
	_ = v1340
	var v1341 int32
	_ = v1341
	var v1349 int32
	_ = v1349
	var v1352 int32
	_ = v1352
	var v1355 int32
	_ = v1355
	var v1357 int32
	_ = v1357
	var v1360 int32
	_ = v1360
	var v1364 int32
	_ = v1364
	var v1371 int32
	_ = v1371
	var v1372 int32
	_ = v1372
	var v1375 int32
	_ = v1375
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1392 int32
	_ = v1392
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1405 int32
	_ = v1405
	var v1406 int32
	_ = v1406
	var v1409 int32
	_ = v1409
	var v1414 int32
	_ = v1414
	var v1417 int32
	_ = v1417
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1432 int32
	_ = v1432
	var v1438 int32
	_ = v1438
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1446 int32
	_ = v1446
	var v1449 int32
	_ = v1449
	var v1452 int32
	_ = v1452
	var v1453 int32
	_ = v1453
	var v1461 int32
	_ = v1461
	var v1464 int32
	_ = v1464
	var v1467 int32
	_ = v1467
	var v1469 int32
	_ = v1469
	var v1472 int32
	_ = v1472
	var v1477 int32
	_ = v1477
	var v1485 int32
	_ = v1485
	var v1488 int32
	_ = v1488
	var v1497 int32
	_ = v1497
	var v1509 int32
	_ = v1509
	var v1510 int32
	_ = v1510
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1521 int32
	_ = v1521
	var v1524 int32
	_ = v1524
	var v1527 int32
	_ = v1527
	var v1529 int32
	_ = v1529
	var v1532 int32
	_ = v1532
	var v1533 int32
	_ = v1533
	var v1540 int32
	_ = v1540
	var v1543 int32
	_ = v1543
	var v1545 int32
	_ = v1545
	var v1546 int32
	_ = v1546
	var v1548 int32
	_ = v1548
	var v1552 int32
	_ = v1552
	var v1554 int32
	_ = v1554
	var v1555 int32
	_ = v1555
	var v1556 int32
	_ = v1556
	var v1557 int32
	_ = v1557
	var v1559 int32
	_ = v1559
	var v1563 int32
	_ = v1563
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1568 int32
	_ = v1568
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1574 int32
	_ = v1574
	var v1577 int32
	_ = v1577
	var v1581 int32
	_ = v1581
	var v1582 int32
	_ = v1582
	var v1583 int32
	_ = v1583
	var v1586 int32
	_ = v1586
	var v1589 int32
	_ = v1589
	var v1591 int32
	_ = v1591
	var v1599 int32
	_ = v1599
	var v1605 int32
	_ = v1605
	var v1606 int64
	_ = v1606
	var v1609 int32
	_ = v1609
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1619 int32
	_ = v1619
	var v1625 int32
	_ = v1625
	var v1626 int32
	_ = v1626
	var v1628 int32
	_ = v1628
	var v1639 int32
	_ = v1639
	var v1642 int32
	_ = v1642
	var v1656 int32
	_ = v1656
	var v1661 int32
	_ = v1661
	var v1662 int32
	_ = v1662
	var v1664 int32
	_ = v1664
	var v1665 int32
	_ = v1665
	var v1673 int32
	_ = v1673
	var v1675 int32
	_ = v1675
	var v1693 int32
	_ = v1693
	var v1696 int32
	_ = v1696
	var v1710 int32
	_ = v1710
	var v1722 int32
	_ = v1722
	var v1725 int32
	_ = v1725
	var v1726 int32
	_ = v1726
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1730 int32
	_ = v1730
	var v1740 int32
	_ = v1740
	var v1743 int32
	_ = v1743
	var v1745 int32
	_ = v1745
	var v1747 int32
	_ = v1747
	var v1751 int32
	_ = v1751
	var v1752 int32
	_ = v1752
	var v1753 int32
	_ = v1753
	var v1755 int32
	_ = v1755
	var v1756 int32
	_ = v1756
	var v1764 int32
	_ = v1764
	var v1765 int32
	_ = v1765
	var v1767 int32
	_ = v1767
	var v1769 int32
	_ = v1769
	var v1770 int32
	_ = v1770
	var v1771 int32
	_ = v1771
	var v1773 int32
	_ = v1773
	var v1776 int32
	_ = v1776
	var v1777 int32
	_ = v1777
	var v1787 int32
	_ = v1787
	var v1790 int32
	_ = v1790
	var v1792 int32
	_ = v1792
	var v1794 int32
	_ = v1794
	var v1800 int32
	_ = v1800
	var v1806 int32
	_ = v1806
	var v1814 int32
	_ = v1814
	var v1815 int32
	_ = v1815
	var v1826 int32
	_ = v1826
	var v1827 int32
	_ = v1827
	var v1837 int32
	_ = v1837
	var v1838 int32
	_ = v1838
	var v1839 int32
	_ = v1839
	var v1845 int32
	_ = v1845
	var v1848 int32
	_ = v1848
	var v1849 int32
	_ = v1849
	var v1857 int32
	_ = v1857
	var v1859 int32
	_ = v1859
	var v1868 int32
	_ = v1868
	var v1869 int32
	_ = v1869
	var v1879 int32
	_ = v1879
	var v1882 int32
	_ = v1882
	var v1885 int32
	_ = v1885
	var v1893 int32
	_ = v1893
	var v1896 int32
	_ = v1896
	var v1897 int32
	_ = v1897
	var v1905 int32
	_ = v1905
	var v1907 int32
	_ = v1907
	var v1911 int32
	_ = v1911
	var v1922 int32
	_ = v1922
	var v1925 int32
	_ = v1925
	var v1939 int32
	_ = v1939
	var v1947 int32
	_ = v1947
	var v1948 int32
	_ = v1948
	var v1953 int32
	_ = v1953
	var v1955 int64
	_ = v1955
	var v1957 int64
	_ = v1957
	var v1960 int64
	_ = v1960
	var v2020 int32
	_ = v2020
	var v2021 int32
	_ = v2021
	var v2026 int32
	_ = v2026
	var v2049 int32
	_ = v2049
	var v2051 int32
	_ = v2051
	var v2079 int32
	_ = v2079
	var v2089 int32
	_ = v2089
	v4 = int32(0)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 25, 1))))
	if v29&int32(16) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v2089
L2:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 4)))
	if v33 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v51 = v28
	goto L4
L4:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 168, 4)))
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 8)))
	if v55 != int64(-1) {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v34 = int32(40)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v34)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v34)), 0, 4)))
	v41 = v39
	goto L7
L6:
	;
	v41 = int32(0)
	goto L7
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
	v44 = F__Z24lock_test_prdt_page_lockPK5trx_t9page_id_t(m, v41, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v44 == int32(0) {
		v2089 = v4
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v51 = v50
	goto L4
L11:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4)))
	v65 = base.I32_div_u_s(v59*(v60&int32(63)), int32(100))
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(40))), 0, 2))))
	v69 = int32(8)
	v76 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 42, 1))))
	if int32(0) <= v76 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v95 == v96 {
		v2089 = v4
		goto L1
	} else {
		goto L18
	}
L14:
	;
	v79 = int32(-125)
	goto L16
L15:
	;
	v79 = int32(-120)
	goto L16
L16:
	;
	v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(46))), 0, 2))))
	v84 = int32(8)
	if base.Ui32(v65) <= base.Ui32((v68<<(uint(v69)%32)|int32(base.Ui32(v68)>>(uint(v69)%32))+v79-(v83<<(uint(v84)%32)|int32(base.Ui32(v83)>>(uint(v84)%32))))&int32(65535)) {
		v2089 = v4
		goto L1
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	v98 = m.G0
	v100 = v98 - int32(288)
	m.G0 = v100
	v102 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 280, 4))) = v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 272, 4))) = v102
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 264, 8))) = int64(0)
	v108, v108__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v100, int32(248), v108, v108__h)
	base.Simd_p_v128_store(m, v100, int32(232), v108, v108__h)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 168, 4)))
	v119 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567296), int32(0), 4)))))
	if v119&int32(268435456) == v102 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 4)))
	v139 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 224, 4))) = v139
	v144 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v139, int32(100), v139)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L8
	} else {
		goto L22
	}
L20:
	;
	v124 = int32(27563464)
	v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563464, 0, 8)))
	v128 = v126 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563464, 0, 8))) = v128
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563472, 0, 8)))
	if v126 < v131 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563472, 0, 8))) = v128
	goto L19
L22:
	;
	if v144 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v144
	goto L25
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 244, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 228, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 232, 4))) = v114
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 25, 1))))
	if v157&int32(16) != 0 {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v2020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 228, 4)))
	v2021 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2020)), 8, 4)))
	if v2021 != 0 {
		goto L388
	} else {
		goto L389
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 224, 4))) = int32(37)
	goto L26
L28:
	;
	if l1 != 0 {
		goto L62
	} else {
		goto L63
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 236, 4))) = v241 + v298
	goto L56
L30:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 72, 4)))
	v164 = F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t(m, v144, l0, v100+int32(232), v163, l2)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L8
	} else {
		goto L33
	}
L31:
	;
	v236 = v144
	v240 = v115
	goto L32
L32:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 168, 4)))
	v242 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 42, 1))))
	if v242 < int32(0) {
		goto L48
	} else {
		goto L49
	}
L33:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 236, 4)))
	v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2, 2))))
	v169 = v167 - int32(1)
	if v169 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+v169<<(uint(int32(1))%32))), 4, 2))))
	v177 = v173 & int32(16383)
	goto L36
L35:
	;
	v177 = int32(0)
	goto L36
L36:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+v166)), 0, 4)))
	v185 = int32(8)
	v189 = int32(base.Ui32((v179^base.I32_rotr(v179, int32(16)))&int32(-16711936))>>(uint(v185)%32)) ^ base.I32_rotr(v179, v185)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4))) = v189
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	if v189 == v191 {
		v314 = v164
		goto L28
	} else {
		goto L37
	}
L37:
	;
	v194 = v100 + int32(84)
	base.MemoryFill(m, v194, int32(0), int32(140))
	v200 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v194)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L8
	} else {
		goto L38
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 40, 4))) = int32(8923940)
	goto L39
L39:
	;
	v206 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v200, v100+int32(40))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	F__ZN2ib4infoD2Ev(m, v200)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L8
	} else {
		goto L47
	}
L41:
	;
	v225 = int32(m.ExcTag)
	v226 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v100
	F__ZN2ib4infoD2Ev(m, v200)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L8
	} else {
		goto L46
	}
L42:
	;
	v210 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v206, v100+int32(8))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 40, 4))) = int32(8921023)
	v216 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v210, v100+int32(40))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 40, 4))) = uint32(v218)
	v222 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v216, v100+int32(40))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	goto L40
L46:
	;
	{
		m.ExcTag = uint32(v225)
		m.ExcVals[0] = uint64(v226)
		m.ExcPending = 1
	}
	goto L8
L47:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 228, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 244, 4)))
	v236 = v234
	v240 = v235
	goto L32
L48:
	;
	v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 97, 2))))
	if v245 == int32(0) {
		goto L27
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v276 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 99, 2))))
	v277 = int32(8)
	v283 = (v276<<(uint(v277)%32) | int32(base.Ui32(v276)>>(uint(v277)%32))) & int32(65535)
	if base.Ui32(v283) < base.Ui32(int32(116)) {
		goto L27
	} else {
		goto L54
	}
L51:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v252 = int32(8)
	v262 = (v249 - int32(1)) & (v241 + (v245<<(uint(v252)%32)|int32(base.Ui32(v245)>>(uint(v252)%32)))&int32(65535) + int32(99))
	if base.Ui32(v262) < base.Ui32(int32(112)) {
		goto L27
	} else {
		goto L52
	}
L52:
	;
	v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(40))), 0, 2))))
	v268 = int32(8)
	if base.Ui32(v262) <= base.Ui32((v267<<(uint(v268)%32)|int32(base.Ui32(v267)>>(uint(v268)%32)))&int32(65535)) {
		v298 = v262
		goto L29
	} else {
		goto L53
	}
L53:
	;
	goto L27
L54:
	;
	v288 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(40))), 0, 2))))
	v289 = int32(8)
	if base.Ui32((v288<<(uint(v289)%32)|int32(base.Ui32(v288)>>(uint(v289)%32)))&int32(65535)) < base.Ui32(v283) {
		goto L27
	} else {
		goto L55
	}
L55:
	;
	v298 = v283
	goto L29
L56:
	;
	v304 = F__ZL19btr_page_get_parentPtP16mem_block_info_tP9btr_cur_tP5mtr_t(m, int32(0), v236, v100+int32(232), l2)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v304 == int32(0) {
		goto L27
	} else {
		goto L61
	}
L58:
	;
	m.ExcPending = 0
	m.G0 = v100
	F__ZSt9terminatev(m)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L8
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
	v314 = v304
	goto L28
L62:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v320 = int32(0)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v333 = v320 - v332
	v334 = v333 & v319
	v335 = v334 + v332
	v337 = v335 - int32(10)
	v340 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+int32(38))), 0, 2))))
	v341 = int32(8)
	v350 = v337 - (v340<<(uint(v341)%32)|int32(base.Ui32(v340)>>(uint(v341)%32)))&int32(65535)<<(uint(int32(1))%32)
	v351 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 42, 1))))
	if v351 < v320 {
		goto L68
	} else {
		goto L69
	}
L63:
	;
	v616 = int32(0)
	goto L64
L64:
	;
	v617 = int32(16)
	v620 = int32(-16711936)
	v622 = int32(8)
	v626 = int32(base.Ui32((v138^base.I32_rotr(v138, v617))&v620)>>(uint(v622)%32)) ^ base.I32_rotr(v138, v622)
	v636 = int32(base.Ui32((v137^base.I32_rotr(v137, v617))&v620)>>(uint(v622)%32)) ^ base.I32_rotr(v137, v622)
	if v626&v636 == int32(-1) {
		goto L105
	} else {
		goto L106
	}
L65:
	;
	v612 = int32(1)
	if base.Ui32(v607+v612) <= base.Ui32(v612) {
		goto L27
	} else {
		goto L103
	}
L66:
	;
	goto L65
L67:
	;
	v595 = int32(0)
	if v595 < v587 {
		goto L100
	} else {
		goto L101
	}
L68:
	;
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319-int32(5))), 0, 1))))
	if v356&int32(15) == int32(0) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319-int32(6))), 0, 1))))
	if v474&int32(15) == int32(0) {
		goto L86
	} else {
		goto L87
	}
L71:
	;
	v361 = int32(-1)
	v366 = v319
	v369 = v320
	goto L74
L72:
	;
	v412 = v319
	v415 = v320
	goto L73
L73:
	;
	v427 = v335 - int32(10)
	v428 = v415
	v430 = v337
	goto L80
L74:
	;
	v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366-int32(2))), 0, 2))))
	if v379 == int32(0) {
		v607 = v361
		goto L66
	} else {
		goto L76
	}
L75:
	;
	v412 = v404
	v415 = v403
	goto L73
L76:
	;
	v382 = int32(8)
	v390 = (v332 - int32(1)) & (v366 + (v379<<(uint(v382)%32)|int32(base.Ui32(v379)>>(uint(v382)%32)))&int32(65535))
	if base.Ui32(v390) < base.Ui32(int32(112)) {
		v607 = v361
		goto L66
	} else {
		goto L77
	}
L77:
	;
	v393 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+int32(40))), 0, 2))))
	v394 = int32(8)
	if base.Ui32((v393<<(uint(v394)%32)|int32(base.Ui32(v393)>>(uint(v394)%32)))&int32(65535)) < base.Ui32(v390) {
		v607 = v361
		goto L66
	} else {
		goto L78
	}
L78:
	;
	v403 = v369 - int32(1)
	v404 = v390 + v334
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404-int32(5))), 0, 1))))
	if v407&int32(15) == int32(0) {
		v366 = v404
		v369 = v403
		goto L74
	} else {
		goto L79
	}
L79:
	;
	goto L75
L80:
	;
	v436 = int32(-1)
	v437 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 2))))
	v438 = int32(8)
	v444 = (v437<<(uint(v438)%32) | int32(base.Ui32(v437)>>(uint(v438)%32))) & int32(65535)
	if base.Ui32(v444) < base.Ui32(int32(99)) {
		v607 = v436
		goto L66
	} else {
		goto L82
	}
L81:
	;
	v607 = v436
	goto L66
L82:
	;
	v447 = v427 & v333
	v450 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447+int32(40))), 0, 2))))
	v451 = int32(8)
	if base.Ui32((v450<<(uint(v451)%32)|int32(base.Ui32(v450)>>(uint(v451)%32)))&int32(65535)) < base.Ui32(v444) {
		v607 = v436
		goto L66
	} else {
		goto L83
	}
L83:
	;
	v459 = v444 + v447
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459-int32(5))), 0, 1))))
	v465 = v428 + v462&int32(15)
	if v412 == v459 {
		v587 = v465
		goto L67
	} else {
		goto L84
	}
L84:
	;
	v467 = int32(2)
	v470 = v430 - v467
	if base.Ui32(v350) < base.Ui32(v470) {
		v427 = v427 - v467
		v428 = v465
		v430 = v470
		goto L80
	} else {
		goto L85
	}
L85:
	;
	goto L81
L86:
	;
	v481 = int32(-1)
	v482 = v319
	v485 = v320
	goto L89
L87:
	;
	v524 = v319
	v527 = v320
	goto L88
L88:
	;
	v539 = v335 - int32(10)
	v540 = v527
	v542 = v337
	goto L94
L89:
	;
	v495 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482-int32(2))), 0, 2))))
	v496 = int32(8)
	v502 = (v495<<(uint(v496)%32) | int32(base.Ui32(v495)>>(uint(v496)%32))) & int32(65535)
	if base.Ui32(v502) < base.Ui32(int32(116)) {
		v607 = v481
		goto L66
	} else {
		goto L91
	}
L90:
	;
	v524 = v516
	v527 = v515
	goto L88
L91:
	;
	v505 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+int32(40))), 0, 2))))
	v506 = int32(8)
	if base.Ui32((v505<<(uint(v506)%32)|int32(base.Ui32(v505)>>(uint(v506)%32)))&int32(65535)) < base.Ui32(v502) {
		v607 = v481
		goto L66
	} else {
		goto L92
	}
L92:
	;
	v515 = v485 - int32(1)
	v516 = v502 + v334
	v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516-int32(6))), 0, 1))))
	if v519&int32(15) == int32(0) {
		v482 = v516
		v485 = v515
		goto L89
	} else {
		goto L93
	}
L93:
	;
	goto L90
L94:
	;
	v548 = int32(-1)
	v549 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 2))))
	v550 = int32(8)
	v556 = (v549<<(uint(v550)%32) | int32(base.Ui32(v549)>>(uint(v550)%32))) & int32(65535)
	if base.Ui32(v556) < base.Ui32(int32(99)) {
		v607 = v548
		goto L66
	} else {
		goto L96
	}
L95:
	;
	v607 = v548
	goto L66
L96:
	;
	v559 = v539 & v333
	v562 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559+int32(40))), 0, 2))))
	v563 = int32(8)
	if base.Ui32((v562<<(uint(v563)%32)|int32(base.Ui32(v562)>>(uint(v563)%32)))&int32(65535)) < base.Ui32(v556) {
		v607 = v548
		goto L66
	} else {
		goto L97
	}
L97:
	;
	v571 = v556 + v559
	v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571-int32(6))), 0, 1))))
	v577 = v540 + v574&int32(15)
	if v524 == v571 {
		v587 = v577
		goto L67
	} else {
		goto L98
	}
L98:
	;
	v579 = int32(2)
	v582 = v542 - v579
	if base.Ui32(v350) < base.Ui32(v582) {
		v539 = v539 - v579
		v540 = v577
		v542 = v582
		goto L94
	} else {
		goto L99
	}
L99:
	;
	goto L95
L100:
	;
	v598 = v587
	goto L102
L101:
	;
	v598 = v595
	goto L102
L102:
	;
	v607 = v598 - int32(1)
	goto L66
L103:
	;
	v616 = v607
	goto L64
L104:
	;
	if l1 != 0 {
		goto L347
	} else {
		goto L348
	}
L105:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v640 != 0 {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	goto L107
L107:
	;
	v650 = F__ZL23btr_can_merge_with_pageP9btr_cur_tjPP11buf_block_tP5mtr_t(m, l0, v636, v100+int32(280), l2)
	mBase = m.M
	v651 = m.ExcPending
	if v651 != 0 {
		goto L8
	} else {
		goto L113
	}
L108:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 72, 4)))
	v643 = v641
	goto L110
L109:
	;
	v643 = int32(0)
	goto L110
L110:
	;
	v646 = F__Z16btr_lift_page_upP12dict_index_tP11buf_block_tP9que_thr_tP5mtr_tP7dberr_t(m, v114, v115, v643, l2, v100+int32(224))
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L8
	} else {
		goto L111
	}
L111:
	;
	v1693 = v646
	v1696 = v616
	goto L104
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 224, 4))) = int32(1000)
	goto L26
L113:
	;
	if v650 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v660 = int32(12)
	goto L116
L115:
	;
	v655 = F__ZL23btr_can_merge_with_pageP9btr_cur_tjPP11buf_block_tP5mtr_t(m, l0, v626, v100+int32(280), l2)
	mBase = m.M
	v656 = m.ExcPending
	if v656 != 0 {
		goto L8
	} else {
		goto L117
	}
L116:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 280, 4)))
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 168, 4)))
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660+v662)), 0, 4)))
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 168, 4)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 4, 4)))
	if v664 != v666 {
		goto L27
	} else {
		goto L119
	}
L117:
	;
	if v655 == int32(0) {
		goto L112
	} else {
		goto L118
	}
L118:
	;
	v660 = int32(8)
	goto L116
L119:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 172, 4)))
	if v671 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v672 = v661 + int32(172)
	goto L122
L121:
	;
	v672 = int32(0)
	goto L122
L122:
	;
	v674 = v314 + int32(4)
	v676 = v100 + int32(44)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 32, 8))) = int64(0)
	v679, v679__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v676, int32(16), v679, v679__h)
	base.Simd_p_v128_store(m, v676, int32(0), v679, v679__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 40, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 52, 4))) = v661
	if v650 != 0 {
		goto L130
	} else {
		goto L131
	}
L123:
	;
	F__ZN2ib5fatalD2Ev(m, v883)
	mBase = m.M
	v1675 = m.ExcPending
	if v1675 != 0 {
		goto L8
	} else {
		goto L346
	}
L124:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8732964), int32(8703124), int32(3911))
	mBase = m.M
	v1673 = m.ExcPending
	if v1673 != 0 {
		goto L8
	} else {
		goto L345
	}
L125:
	;
	v1656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 25, 1))))
	if v1656&int32(16) != 0 {
		goto L339
	} else {
		goto L340
	}
L126:
	;
	v1517 = base.B2i32(v137 == int32(-1)) & base.B2i32(v727 != int32(0))
	if v1517 != 0 {
		goto L291
	} else {
		goto L292
	}
L127:
	;
	v1509 = F__Z19btr_page_get_fatherP5mtr_tP9btr_cur_t(m, l2, v100+int32(40))
	mBase = m.M
	v1510 = m.ExcPending
	if v1510 != 0 {
		goto L8
	} else {
		goto L289
	}
L128:
	;
	v828 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 42, 1))))
	if int32(0) <= v828 {
		goto L175
	} else {
		goto L176
	}
L129:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 80, 4))) = v747
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 60, 4))) = v749
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 44, 4)))
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 52, 4)))
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 168, 4)))
	v755 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 64, 2))))
	if v755 != 0 {
		goto L145
	} else {
		goto L146
	}
L130:
	;
	v687 = int32(0)
	v689 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 25, 1))))
	if v689&int32(16) == v687 {
		v814 = v687
		v825 = v687
		goto L128
	} else {
		goto L133
	}
L131:
	;
	v727 = v672
	v728 = v662
	v729 = v661
	goto L132
L132:
	;
	v730 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 25, 1))))
	if v730&int32(16) == int32(0) {
		goto L127
	} else {
		goto L142
	}
L133:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 244, 4)))
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 228, 4)))
	v698 = F__Z20rtr_check_same_blockP12dict_index_tP9btr_cur_tP11buf_block_tP16mem_block_info_t(m, v114, v100+int32(40), v696, v697)
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L8
	} else {
		goto L134
	}
L134:
	;
	if v698 != 0 {
		goto L129
	} else {
		goto L135
	}
L135:
	;
	v702 = F__ZL23btr_can_merge_with_pageP9btr_cur_tjPP11buf_block_tP5mtr_t(m, l0, v626, v100+int32(280), l2)
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L8
	} else {
		goto L136
	}
L136:
	;
	if v702 == int32(0) {
		goto L112
	} else {
		goto L137
	}
L137:
	;
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 280, 4)))
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 168, 4)))
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 8, 4)))
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 168, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 4, 4)))
	if v708 != v710 {
		goto L27
	} else {
		goto L138
	}
L138:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 172, 4)))
	if v715 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v716 = v706 + int32(172)
	goto L141
L140:
	;
	v716 = int32(0)
	goto L141
L141:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 32, 8))) = int64(0)
	v719, v719__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v676, int32(16), v719, v719__h)
	base.Simd_p_v128_store(m, v676, int32(0), v719, v719__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 40, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 52, 4))) = v706
	v727 = v716
	v728 = v707
	v729 = v706
	goto L132
L142:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 244, 4)))
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 228, 4)))
	v739 = F__Z20rtr_check_same_blockP12dict_index_tP9btr_cur_tP11buf_block_tP16mem_block_info_t(m, v114, v100+int32(40), v737, v738)
	mBase = m.M
	v740 = m.ExcPending
	if v740 != 0 {
		goto L8
	} else {
		goto L143
	}
L143:
	;
	if v739 == int32(0) {
		goto L112
	} else {
		goto L144
	}
L144:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 80, 4))) = v743
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 60, 4))) = v745
	goto L126
L145:
	;
	v760 = int32(0)
	goto L147
L146:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 32, 4)))
	v760 = v757 & int32(1023)
	goto L147
L147:
	;
	v764 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v751, v114, int32(0), v760, int32(-1), v100+int32(228))
	mBase = m.M
	v765 = m.ExcPending
	if v765 != 0 {
		goto L8
	} else {
		goto L148
	}
L148:
	;
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(232))), 4, 4)))
	v769 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 24, 8)))
	v770 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 16, 8)))
	v771 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 8, 8)))
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(40))), 4, 4)))
	v775 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 24, 8)))
	v776 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 16, 8)))
	v777 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 8, 8)))
	v779 = v100 + int32(8)
	v780 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 8)))
	v781 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 0, 8)))
	if base.F64_lt(v780, v781) != 0 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v783 = v780
	goto L151
L150:
	;
	v783 = v781
	goto L151
L151:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 8))) = v783
	if base.F64_ne(v780, v781) != 0 {
		goto L155
	} else {
		goto L156
	}
L152:
	;
	if base.F64_lt(v769, v775) != 0 {
		goto L172
	} else {
		goto L173
	}
L153:
	;
	if base.F64_gt(v770, v776) != 0 {
		goto L168
	} else {
		goto L169
	}
L154:
	;
	if base.F64_gt(v770, v776) != 0 {
		goto L165
	} else {
		goto L166
	}
L155:
	;
	if base.F64_lt(v771, v777) != 0 {
		goto L158
	} else {
		goto L159
	}
L156:
	;
	goto L157
L157:
	;
	if base.F64_lt(v771, v777) != 0 {
		goto L161
	} else {
		goto L162
	}
L158:
	;
	v787 = v777
	goto L160
L159:
	;
	v787 = v771
	goto L160
L160:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 8, 8))) = v787
	v797 = v100 + int32(24)
	goto L154
L161:
	;
	v792 = v777
	goto L163
L162:
	;
	v792 = v771
	goto L163
L163:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 8, 8))) = v792
	v795 = v100 + int32(24)
	if base.F64_eq(v771, v777) != 0 {
		goto L153
	} else {
		goto L164
	}
L164:
	;
	v797 = v795
	goto L154
L165:
	;
	v799 = v776
	goto L167
L166:
	;
	v799 = v770
	goto L167
L167:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 0, 8))) = v799
	v809 = int32(1)
	goto L152
L168:
	;
	v803 = v776
	goto L170
L169:
	;
	v803 = v770
	goto L170
L170:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 8))) = v803
	if base.F64_ne(v770, v776) != 0 {
		v809 = int32(1)
		goto L152
	} else {
		goto L171
	}
L171:
	;
	v809 = base.F64_ne(v769, v775)
	goto L152
L172:
	;
	v811 = v775
	goto L174
L173:
	;
	v811 = v769
	goto L174
L174:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 24, 8))) = v811
	v814 = v764
	v825 = v809
	goto L128
L175:
	;
	v831 = int32(116)
	goto L177
L176:
	;
	v831 = int32(112)
	goto L177
L177:
	;
	v835 = F__Z24page_copy_rec_list_startP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t(m, v661, v115, v116+v831, v114, l2, v100+int32(224))
	mBase = m.M
	v836 = m.ExcPending
	if v836 != 0 {
		goto L8
	} else {
		goto L178
	}
L178:
	;
	if v835 == int32(0) {
		goto L26
	} else {
		goto L179
	}
L179:
	;
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v115, int32(0))
	mBase = m.M
	v841 = m.ExcPending
	if v841 != 0 {
		goto L8
	} else {
		goto L180
	}
L180:
	;
	v842 = F__Z21btr_level_list_removeRK11buf_block_tRK12dict_index_tP5mtr_t(m, v115, v114, l2)
	mBase = m.M
	v843 = m.ExcPending
	if v843 != 0 {
		goto L8
	} else {
		goto L181
	}
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 224, 4))) = v842
	if v842 != 0 {
		goto L26
	} else {
		goto L182
	}
L182:
	;
	v845 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8)))
	v846 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 25, 1))))
	if v846&int32(16) != 0 {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	if l1 == int32(0) {
		v1639 = v661
		v1642 = v616
		goto L125
	} else {
		goto L249
	}
L184:
	;
	v849 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 2, 2))))
	v851 = v849 - int32(1)
	if v851 != 0 {
		goto L187
	} else {
		goto L188
	}
L185:
	;
	goto L186
L186:
	;
	v932 = F__Z23btr_cur_node_ptr_deleteP9btr_cur_tP5mtr_t(m, v100+int32(232), l2)
	mBase = m.M
	v933 = m.ExcPending
	if v933 != 0 {
		goto L8
	} else {
		goto L209
	}
L187:
	;
	v855 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674+v851<<(uint(int32(1))%32))), 0, 2))))
	v859 = v855 & int32(16383)
	goto L189
L188:
	;
	v859 = int32(0)
	goto L189
L189:
	;
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 236, 4)))
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859+v860)), 0, 4)))
	v868 = int32(8)
	v872 = int32(base.Ui32((v862^base.I32_rotr(v862, int32(16)))&int32(-16711936))>>(uint(v868)%32)) ^ base.I32_rotr(v862, v868)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4))) = v872
	if base.I32_wrap_i64(v845) != v872 {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v877 = v100 + int32(84)
	base.MemoryFill(m, v877, int32(0), int32(140))
	v883 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v877)
	mBase = m.M
	v884 = m.ExcPending
	if v884 != 0 {
		goto L8
	} else {
		goto L193
	}
L191:
	;
	goto L192
L192:
	;
	if v825 != 0 {
		goto L203
	} else {
		goto L204
	}
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 284, 4))) = int32(8920068)
	goto L194
L194:
	;
	v889 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v883, v100+int32(284))
	mBase = m.M
	v890 = m.ExcPending
	if v890 != 0 {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	m.ExcPending = 0
	m.G0 = v100
	F__ZN2ib5fatalD2Ev(m, v883)
	mBase = m.M
	v913 = m.ExcPending
	if v913 != 0 {
		goto L8
	} else {
		goto L201
	}
L197:
	;
	v893 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v889, v100+int32(4))
	mBase = m.M
	v894 = m.ExcPending
	if v894 != 0 {
		goto L196
	} else {
		goto L198
	}
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 284, 4))) = int32(8921022)
	v899 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v893, v100+int32(284))
	mBase = m.M
	v900 = m.ExcPending
	if v900 != 0 {
		goto L196
	} else {
		goto L199
	}
L199:
	;
	v901 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 284, 4))) = uint32(v901)
	v905 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v899, v100+int32(284))
	mBase = m.M
	v906 = m.ExcPending
	if v906 != 0 {
		goto L196
	} else {
		goto L200
	}
L200:
	;
	goto L123
L201:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L202:
	;
	F__ZN10lock_sys_t27prdt_page_free_from_discardE9page_id_tb(m, v845, int32(0))
	mBase = m.M
	v929 = m.ExcPending
	if v929 != 0 {
		goto L8
	} else {
		goto L208
	}
L203:
	;
	F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t(m, v100+int32(40), v814, v100+int32(232), v662, v100+int32(8), int32(0), l2)
	mBase = m.M
	v922 = m.ExcPending
	if v922 != 0 {
		goto L8
	} else {
		goto L206
	}
L204:
	;
	goto L205
L205:
	;
	F__Z19rtr_node_ptr_deleteP9btr_cur_tP5mtr_t(m, v100+int32(232), l2)
	mBase = m.M
	v926 = m.ExcPending
	if v926 != 0 {
		goto L8
	} else {
		goto L207
	}
L206:
	;
	goto L202
L207:
	;
	goto L202
L208:
	;
	goto L183
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 224, 4))) = v932
	if v932 != 0 {
		goto L26
	} else {
		goto L210
	}
L210:
	;
	v935 = m.G0
	v937 = v935 - int32(16)
	m.G0 = v937
	v941 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835-int32(2))), 0, 2))))
	v942 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 0, 8)))
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 168, 4)))
	v944 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 42, 1))))
	if v944 < int32(0) {
		goto L213
	} else {
		goto L214
	}
L211:
	;
	m.G0 = v937 + int32(16)
	goto L183
L212:
	;
	v1011 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1008+(v1005+v943))), 0, 2))))
	v1015 = F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m, v937+int32(8), int32(27585512), v942, v845)
	mBase = m.M
	v1016 = m.ExcPending
	if v1016 != 0 {
		goto L8
	} else {
		goto L221
	}
L213:
	;
	if v941&int32(65535) == int32(0) {
		goto L211
	} else {
		goto L216
	}
L214:
	;
	goto L215
L215:
	;
	v980 = int32(8)
	v986 = v941<<(uint(v980)%32) | int32(base.Ui32(v941&int32(65280))>>(uint(v980)%32))
	v988 = v986 & int32(65535)
	if base.Ui32(v988) < base.Ui32(int32(116)) {
		goto L211
	} else {
		goto L219
	}
L216:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v955 = int32(8)
	v965 = (v952 - int32(1)) & (v835 + (v941<<(uint(v955)%32)|int32(base.Ui32(v941&int32(65280))>>(uint(v955)%32)))&int32(65535))
	if base.Ui32(v965) < base.Ui32(int32(112)) {
		goto L211
	} else {
		goto L217
	}
L217:
	;
	v971 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943+int32(40))), 0, 2))))
	v972 = int32(8)
	if base.Ui32(v965) <= base.Ui32((v971<<(uint(v972)%32)|int32(base.Ui32(v971)>>(uint(v972)%32)))&int32(65535)) {
		v1005 = v965
		v1008 = int32(-4)
		goto L212
	} else {
		goto L218
	}
L218:
	;
	goto L211
L219:
	;
	v993 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943+int32(40))), 0, 2))))
	v994 = int32(8)
	if base.Ui32((v993<<(uint(v994)%32)|int32(base.Ui32(v993)>>(uint(v994)%32)))&int32(65535)) < base.Ui32(v988) {
		goto L211
	} else {
		goto L220
	}
L220:
	;
	v1005 = v986 & int32(65535)
	v1008 = int32(-5)
	goto L212
L221:
	;
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 0, 4)))
	goto L222
L222:
	;
	v1018 = int32(8)
	v1026 = int32(base.Ui32((v1011<<(uint(v1018)%32)|int32(base.Ui32(v1011)>>(uint(v1018)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v1026 != int32(1) {
		goto L225
	} else {
		goto L226
	}
L223:
	;
	v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038)), 0, 4)))
	if v1052 == int32(0) {
		goto L232
	} else {
		goto L233
	}
L224:
	;
	v1045 = int32(m.ExcTag)
	v1046 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v937
	F__ZN14LockMultiGuardD2Ev(m, v1015)
	mBase = m.M
	v1050 = m.ExcPending
	if v1050 != 0 {
		goto L8
	} else {
		goto L231
	}
L225:
	;
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 4)))
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 168, 4)))
	F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m, v1017, v942, v1029, v942, v1030, v1026, int32(1))
	mBase = m.M
	v1033 = m.ExcPending
	if v1033 != 0 {
		goto L224
	} else {
		goto L228
	}
L226:
	;
	goto L227
L227:
	;
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 4, 4)))
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038)), 0, 4)))
	v1040 = int32(1)
	F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm(m, v1017, v661, v942, v1039, v845, v1040, v1040)
	mBase = m.M
	v1043 = m.ExcPending
	if v1043 != 0 {
		goto L224
	} else {
		goto L230
	}
L228:
	;
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 4)))
	F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm(m, v1034, v942, int32(1))
	mBase = m.M
	v1037 = m.ExcPending
	if v1037 != 0 {
		goto L224
	} else {
		goto L229
	}
L229:
	;
	goto L227
L230:
	;
	goto L223
L231:
	;
	{
		m.ExcTag = uint32(v1045)
		m.ExcVals[0] = uint64(v1046)
		m.ExcPending = 1
	}
	goto L8
L232:
	;
	F__ZN14LockMultiGuardD2Ev(m, v1015)
	mBase = m.M
	v1150 = m.ExcPending
	if v1150 != 0 {
		goto L8
	} else {
		goto L248
	}
L233:
	;
	v1059 = v1052
	goto L234
L234:
	;
	v1082 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 40, 8)))
	if v845 == v1082 {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	goto L232
L236:
	;
	v1088 = v1059
	v1089 = v1059
	v1099 = v845
	goto L239
L237:
	;
	goto L238
L238:
	;
	v1121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 16, 4)))
	if v1121 != 0 {
		v1059 = v1121
		goto L234
	} else {
		goto L247
	}
L239:
	;
	v1111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1089)), 16, 4)))
	if v1111 == int32(0) {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v1088, v1038)
	mBase = m.M
	v1115 = m.ExcPending
	if v1115 != 0 {
		goto L8
	} else {
		goto L244
	}
L242:
	;
	goto L243
L243:
	;
	v1116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 40, 8)))
	if v1116 != v1099 {
		v1089 = v1111
		goto L239
	} else {
		goto L245
	}
L244:
	;
	goto L232
L245:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v1088, v1038)
	mBase = m.M
	v1119 = m.ExcPending
	if v1119 != 0 {
		goto L8
	} else {
		goto L246
	}
L246:
	;
	v1120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 40, 8)))
	v1088 = v1111
	v1089 = v1111
	v1099 = v1120
	goto L239
L247:
	;
	goto L235
L248:
	;
	goto L211
L249:
	;
	v1210 = int32(0)
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1223 = v1210 - v1222
	v1224 = v1223 & v835
	v1225 = v1224 + v1222
	v1227 = v1225 - int32(10)
	v1230 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1224+int32(38))), 0, 2))))
	v1231 = int32(8)
	v1240 = v1227 - (v1230<<(uint(v1231)%32)|int32(base.Ui32(v1230)>>(uint(v1231)%32)))&int32(65535)<<(uint(int32(1))%32)
	v1241 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1224)), 42, 1))))
	if v1241 < v1210 {
		goto L253
	} else {
		goto L254
	}
L250:
	;
	if base.Ui32(int32(-2)) <= base.Ui32(v1497-int32(1)) {
		goto L27
	} else {
		goto L288
	}
L251:
	;
	goto L250
L252:
	;
	v1485 = int32(0)
	if v1485 < v1477 {
		goto L285
	} else {
		goto L286
	}
L253:
	;
	v1246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835-int32(5))), 0, 1))))
	if v1246&int32(15) == int32(0) {
		goto L256
	} else {
		goto L257
	}
L254:
	;
	goto L255
L255:
	;
	v1364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835-int32(6))), 0, 1))))
	if v1364&int32(15) == int32(0) {
		goto L271
	} else {
		goto L272
	}
L256:
	;
	v1251 = int32(-1)
	v1256 = v835
	v1259 = v1210
	goto L259
L257:
	;
	v1302 = v835
	v1305 = v1210
	goto L258
L258:
	;
	v1317 = v1225 - int32(10)
	v1318 = v1305
	v1320 = v1227
	goto L265
L259:
	;
	v1269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256-int32(2))), 0, 2))))
	if v1269 == int32(0) {
		v1497 = v1251
		goto L251
	} else {
		goto L261
	}
L260:
	;
	v1302 = v1294
	v1305 = v1293
	goto L258
L261:
	;
	v1272 = int32(8)
	v1280 = (v1222 - int32(1)) & (v1256 + (v1269<<(uint(v1272)%32)|int32(base.Ui32(v1269)>>(uint(v1272)%32)))&int32(65535))
	if base.Ui32(v1280) < base.Ui32(int32(112)) {
		v1497 = v1251
		goto L251
	} else {
		goto L262
	}
L262:
	;
	v1283 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1224+int32(40))), 0, 2))))
	v1284 = int32(8)
	if base.Ui32((v1283<<(uint(v1284)%32)|int32(base.Ui32(v1283)>>(uint(v1284)%32)))&int32(65535)) < base.Ui32(v1280) {
		v1497 = v1251
		goto L251
	} else {
		goto L263
	}
L263:
	;
	v1293 = v1259 - int32(1)
	v1294 = v1280 + v1224
	v1297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294-int32(5))), 0, 1))))
	if v1297&int32(15) == int32(0) {
		v1256 = v1294
		v1259 = v1293
		goto L259
	} else {
		goto L264
	}
L264:
	;
	goto L260
L265:
	;
	v1326 = int32(-1)
	v1327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1320)), 0, 2))))
	v1328 = int32(8)
	v1334 = (v1327<<(uint(v1328)%32) | int32(base.Ui32(v1327)>>(uint(v1328)%32))) & int32(65535)
	if base.Ui32(v1334) < base.Ui32(int32(99)) {
		v1497 = v1326
		goto L251
	} else {
		goto L267
	}
L266:
	;
	v1497 = v1326
	goto L251
L267:
	;
	v1337 = v1317 & v1223
	v1340 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1337+int32(40))), 0, 2))))
	v1341 = int32(8)
	if base.Ui32((v1340<<(uint(v1341)%32)|int32(base.Ui32(v1340)>>(uint(v1341)%32)))&int32(65535)) < base.Ui32(v1334) {
		v1497 = v1326
		goto L251
	} else {
		goto L268
	}
L268:
	;
	v1349 = v1334 + v1337
	v1352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1349-int32(5))), 0, 1))))
	v1355 = v1318 + v1352&int32(15)
	if v1302 == v1349 {
		v1477 = v1355
		goto L252
	} else {
		goto L269
	}
L269:
	;
	v1357 = int32(2)
	v1360 = v1320 - v1357
	if base.Ui32(v1240) < base.Ui32(v1360) {
		v1317 = v1317 - v1357
		v1318 = v1355
		v1320 = v1360
		goto L265
	} else {
		goto L270
	}
L270:
	;
	goto L266
L271:
	;
	v1371 = int32(-1)
	v1372 = v835
	v1375 = v1210
	goto L274
L272:
	;
	v1414 = v835
	v1417 = v1210
	goto L273
L273:
	;
	v1429 = v1225 - int32(10)
	v1430 = v1417
	v1432 = v1227
	goto L279
L274:
	;
	v1385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372-int32(2))), 0, 2))))
	v1386 = int32(8)
	v1392 = (v1385<<(uint(v1386)%32) | int32(base.Ui32(v1385)>>(uint(v1386)%32))) & int32(65535)
	if base.Ui32(v1392) < base.Ui32(int32(116)) {
		v1497 = v1371
		goto L251
	} else {
		goto L276
	}
L275:
	;
	v1414 = v1406
	v1417 = v1405
	goto L273
L276:
	;
	v1395 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1224+int32(40))), 0, 2))))
	v1396 = int32(8)
	if base.Ui32((v1395<<(uint(v1396)%32)|int32(base.Ui32(v1395)>>(uint(v1396)%32)))&int32(65535)) < base.Ui32(v1392) {
		v1497 = v1371
		goto L251
	} else {
		goto L277
	}
L277:
	;
	v1405 = v1375 - int32(1)
	v1406 = v1392 + v1224
	v1409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1406-int32(6))), 0, 1))))
	if v1409&int32(15) == int32(0) {
		v1372 = v1406
		v1375 = v1405
		goto L274
	} else {
		goto L278
	}
L278:
	;
	goto L275
L279:
	;
	v1438 = int32(-1)
	v1439 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 0, 2))))
	v1440 = int32(8)
	v1446 = (v1439<<(uint(v1440)%32) | int32(base.Ui32(v1439)>>(uint(v1440)%32))) & int32(65535)
	if base.Ui32(v1446) < base.Ui32(int32(99)) {
		v1497 = v1438
		goto L251
	} else {
		goto L281
	}
L280:
	;
	v1497 = v1438
	goto L251
L281:
	;
	v1449 = v1429 & v1223
	v1452 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1449+int32(40))), 0, 2))))
	v1453 = int32(8)
	if base.Ui32((v1452<<(uint(v1453)%32)|int32(base.Ui32(v1452)>>(uint(v1453)%32)))&int32(65535)) < base.Ui32(v1446) {
		v1497 = v1438
		goto L251
	} else {
		goto L282
	}
L282:
	;
	v1461 = v1446 + v1449
	v1464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1461-int32(6))), 0, 1))))
	v1467 = v1430 + v1464&int32(15)
	if v1414 == v1461 {
		v1477 = v1467
		goto L252
	} else {
		goto L283
	}
L283:
	;
	v1469 = int32(2)
	v1472 = v1432 - v1469
	if base.Ui32(v1240) < base.Ui32(v1472) {
		v1429 = v1429 - v1469
		v1430 = v1467
		v1432 = v1472
		goto L279
	} else {
		goto L284
	}
L284:
	;
	goto L280
L285:
	;
	v1488 = v1477
	goto L287
L286:
	;
	v1488 = v1485
	goto L287
L287:
	;
	v1497 = v1488 - int32(1)
	goto L251
L288:
	;
	v1639 = v661
	v1642 = v1497 + v616
	goto L125
L289:
	;
	if v1509 == int32(0) {
		goto L112
	} else {
		goto L290
	}
L290:
	;
	goto L126
L291:
	;
	v1518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 8, 4))) = int32(-1)
	v1521 = v1518
	goto L293
L292:
	;
	v1521 = v676
	goto L293
L293:
	;
	v1524 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 42, 1))))
	if int32(0) <= v1524 {
		goto L294
	} else {
		goto L295
	}
L294:
	;
	v1527 = int32(101)
	goto L296
L295:
	;
	v1527 = int32(99)
	goto L296
L296:
	;
	v1529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1532 = F__Z22page_copy_rec_list_endP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t(m, v729, v115, v116+v1527, v1529, l2, v100+int32(84))
	mBase = m.M
	v1533 = m.ExcPending
	if v1533 != 0 {
		goto L8
	} else {
		goto L297
	}
L297:
	;
	if v1532 == int32(0) {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	if v727 != 0 {
		goto L26
	} else {
		goto L301
	}
L299:
	;
	goto L300
L300:
	;
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v115, int32(0))
	mBase = m.M
	v1543 = m.ExcPending
	if v1543 != 0 {
		goto L8
	} else {
		goto L303
	}
L301:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8540163), int32(8703124), int32(3817))
	mBase = m.M
	v1540 = m.ExcPending
	if v1540 != 0 {
		goto L8
	} else {
		goto L302
	}
L302:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L303:
	;
	if v1517 != 0 {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 8, 4))) = v1521
	goto L306
L305:
	;
	goto L306
L306:
	;
	v1545 = F__Z21btr_level_list_removeRK11buf_block_tRK12dict_index_tP5mtr_t(m, v115, v114, l2)
	mBase = m.M
	v1546 = m.ExcPending
	if v1546 != 0 {
		goto L8
	} else {
		goto L307
	}
L307:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 84, 4))) = v1545
	if v1545 != 0 {
		goto L26
	} else {
		goto L308
	}
L308:
	;
	v1548 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 2, 2))))
	v1552 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674+v1548<<(uint(int32(1))%32))), 0, 2))))
	v1554 = v1552 & int32(16383)
	v1555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 236, 4)))
	v1556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 244, 4)))
	v1557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1556)), 172, 4)))
	if v1557 != 0 {
		goto L310
	} else {
		goto L311
	}
L309:
	;
	v1565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 25, 1))))
	if v1565&int32(16) != 0 {
		goto L315
	} else {
		goto L316
	}
L310:
	;
	F__Z23page_zip_write_node_ptrP11buf_block_tPhmmP5mtr_t(m, v1556, v1555, v1554, v626, l2)
	mBase = m.M
	v1559 = m.ExcPending
	if v1559 != 0 {
		goto L8
	} else {
		goto L313
	}
L311:
	;
	goto L312
L312:
	;
	v1563 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l2, v1556, v1555+v1554-int32(4), v626)
	mBase = m.M
	v1564 = m.ExcPending
	if v1564 != 0 {
		goto L8
	} else {
		goto L314
	}
L313:
	;
	goto L309
L314:
	;
	goto L309
L315:
	;
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 44, 4)))
	v1570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 52, 4)))
	v1571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570)), 168, 4)))
	v1572 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1571)), 64, 2))))
	if v1572 != 0 {
		goto L318
	} else {
		goto L319
	}
L316:
	;
	goto L317
L317:
	;
	v1617 = F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m, v100+int32(84), int32(1), v100+int32(40), int32(16), int32(0), l2)
	mBase = m.M
	v1618 = m.ExcPending
	if v1618 != 0 {
		goto L8
	} else {
		goto L332
	}
L318:
	;
	v1577 = int32(0)
	goto L320
L319:
	;
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 32, 4)))
	v1577 = v1574 & int32(1023)
	goto L320
L320:
	;
	v1581 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v1568, v114, int32(0), v1577, int32(-1), v100+int32(228))
	mBase = m.M
	v1582 = m.ExcPending
	if v1582 != 0 {
		goto L8
	} else {
		goto L321
	}
L321:
	;
	v1583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 236, 4)))
	v1586 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 2))))
	if int32(0) <= v1586 {
		goto L323
	} else {
		goto L324
	}
L322:
	;
	v1606 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8)))
	F__ZN10lock_sys_t27prdt_page_free_from_discardE9page_id_tb(m, v1606, int32(0))
	mBase = m.M
	v1609 = m.ExcPending
	if v1609 != 0 {
		goto L8
	} else {
		goto L331
	}
L323:
	;
	v1589 = int32(-6)
	goto L325
L324:
	;
	v1589 = int32(-5)
	goto L325
L325:
	;
	v1591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583+v1589)), 0, 1))))
	if v1591&int32(16) != 0 {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	F__Z24rtr_merge_and_update_mbrP9btr_cur_tS0_PtS1_PhP5mtr_t(m, v100+int32(232), v100+int32(40), v314, v728, l2)
	mBase = m.M
	v1599 = m.ExcPending
	if v1599 != 0 {
		goto L8
	} else {
		goto L329
	}
L327:
	;
	goto L328
L328:
	;
	F__Z24rtr_merge_and_update_mbrP9btr_cur_tS0_PtS1_PhP5mtr_t(m, v100+int32(40), v100+int32(232), v1581, v728, l2)
	mBase = m.M
	v1605 = m.ExcPending
	if v1605 != 0 {
		goto L8
	} else {
		goto L330
	}
L329:
	;
	goto L322
L330:
	;
	goto L322
L331:
	;
	v1639 = v729
	v1642 = v616
	goto L125
L332:
	;
	v1619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 84, 4)))
	if v1619 != 0 {
		goto L124
	} else {
		goto L333
	}
L333:
	;
	if v1617 == int32(0) {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	v1625 = F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t(m, v100+int32(40), int32(0), l2)
	mBase = m.M
	v1626 = m.ExcPending
	if v1626 != 0 {
		goto L8
	} else {
		goto L337
	}
L335:
	;
	goto L336
L336:
	;
	F__Z23lock_update_merge_rightPK11buf_block_tPKhS1_(m, v729, v1532, v115)
	mBase = m.M
	v1628 = m.ExcPending
	if v1628 != 0 {
		goto L8
	} else {
		goto L338
	}
L337:
	;
	goto L336
L338:
	;
	v1639 = v729
	v1642 = v616
	goto L125
L339:
	;
	F__Z22rtr_check_discard_pageP12dict_index_tP9btr_cur_tP11buf_block_t(m, v114, int32(0), v115)
	mBase = m.M
	v1661 = m.ExcPending
	if v1661 != 0 {
		goto L8
	} else {
		goto L342
	}
L340:
	;
	goto L341
L341:
	;
	v1662 = int32(0)
	v1664 = F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb(m, v114, v115, l2, v1662, v1662)
	mBase = m.M
	v1665 = m.ExcPending
	if v1665 != 0 {
		goto L8
	} else {
		goto L343
	}
L342:
	;
	goto L341
L343:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 224, 4))) = v1664
	if v1664 == int32(0) {
		v1693 = v1639
		v1696 = v1642
		goto L104
	} else {
		goto L344
	}
L344:
	;
	goto L26
L345:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L346:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L347:
	;
	v1710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1693)), 168, 4)))
	if v1696 != 0 {
		goto L351
	} else {
		goto L352
	}
L348:
	;
	goto L349
L349:
	;
	v1947 = int32(0)
	v1948 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567296), int32(0), 4)))))
	if v1948&int32(536870912) == v1947 {
		goto L26
	} else {
		goto L386
	}
L350:
	;
	if v1939 == int32(0) {
		goto L27
	} else {
		goto L385
	}
L351:
	;
	v1722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1725 = v1710 + v1722 - int32(10)
	v1726 = int32(0)
	v1727 = v1726 - v1722
	v1728 = v1725 & v1727
	v1729 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1725)), 0, 2))))
	v1730 = int32(8)
	v1740 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1728)), 42, 1))))
	if v1740 < v1726 {
		goto L355
	} else {
		goto L356
	}
L352:
	;
	goto L353
L353:
	;
	v1922 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 42, 1))))
	if int32(0) <= v1922 {
		goto L382
	} else {
		goto L383
	}
L354:
	;
	v1939 = v1911
	goto L350
L355:
	;
	v1743 = int32(-5)
	goto L357
L356:
	;
	v1743 = int32(-6)
	goto L357
L357:
	;
	v1745 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1728+(v1729<<(uint(v1730)%32)|int32(base.Ui32(v1729)>>(uint(v1730)%32)))&int32(65535)+v1743)), 0, 1))))
	v1747 = v1745 & int32(15)
	if base.Ui32(v1696) < base.Ui32(v1747) {
		v1911 = int32(0)
		goto L354
	} else {
		goto L358
	}
L358:
	;
	v1751 = v1696
	v1752 = v1710
	v1753 = v1710
	v1755 = int32(0)
	v1756 = v1747
	goto L359
L359:
	;
	v1764 = int32(2)
	v1765 = v1753 - v1764
	v1767 = v1752 - v1764
	v1769 = v1755 - int32(1)
	v1770 = v1751 - v1756
	v1771 = int32(12)
	v1773 = (v1753 + v1722 - v1771) & v1727
	v1776 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752+v1722-v1771)), 0, 2))))
	v1777 = int32(8)
	v1787 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1773)), 42, 1))))
	if v1787 < int32(0) {
		goto L361
	} else {
		goto L362
	}
L360:
	;
	if v1769 == int32(0) {
		goto L365
	} else {
		goto L366
	}
L361:
	;
	v1790 = int32(-5)
	goto L363
L362:
	;
	v1790 = int32(-6)
	goto L363
L363:
	;
	v1792 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1773+(v1776<<(uint(v1777)%32)|int32(base.Ui32(v1776)>>(uint(v1777)%32)))&int32(65535)+v1790)), 0, 1))))
	v1794 = v1792 & int32(15)
	if base.Ui32(v1794) <= base.Ui32(v1770) {
		v1751 = v1770
		v1752 = v1767
		v1753 = v1765
		v1755 = v1769
		v1756 = v1794
		goto L359
	} else {
		goto L364
	}
L364:
	;
	goto L360
L365:
	;
	v1939 = int32(0)
	goto L350
L366:
	;
	goto L367
L367:
	;
	v1800 = int32(8)
	v1806 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1767+v1722-v1800)), 0, 2))))
	v1814 = (v1765+v1722-v1800)&v1727 + (v1806<<(uint(v1800)%32)|int32(base.Ui32(v1806)>>(uint(v1800)%32)))&int32(65535)
	v1815 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 42, 1))))
	if int32(0) <= v1815 {
		goto L368
	} else {
		goto L369
	}
L368:
	;
	v1826 = v1814
	v1827 = v1751 ^ int32(-1) + v1756
	goto L371
L369:
	;
	goto L370
L370:
	;
	v1868 = v1751 ^ int32(-1) + v1756
	v1869 = v1814
	goto L376
L371:
	;
	v1837 = int32(0)
	v1838 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1826-int32(2))), 0, 2))))
	v1839 = int32(8)
	v1845 = (v1838<<(uint(v1839)%32) | int32(base.Ui32(v1838)>>(uint(v1839)%32))) & int32(65535)
	if base.Ui32(v1845) < base.Ui32(int32(116)) {
		v1911 = v1837
		goto L354
	} else {
		goto L373
	}
L372:
	;
	v1911 = v1857
	goto L354
L373:
	;
	v1848 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710+int32(40))), 0, 2))))
	v1849 = int32(8)
	if base.Ui32((v1848<<(uint(v1849)%32)|int32(base.Ui32(v1848)>>(uint(v1849)%32)))&int32(65535)) < base.Ui32(v1845) {
		v1911 = v1837
		goto L354
	} else {
		goto L374
	}
L374:
	;
	v1857 = v1710 + v1845
	v1859 = v1827 + int32(1)
	if v1859 != 0 {
		v1826 = v1857
		v1827 = v1859
		goto L371
	} else {
		goto L375
	}
L375:
	;
	goto L372
L376:
	;
	v1879 = int32(0)
	v1882 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1869-int32(2))), 0, 2))))
	if v1882 == v1879 {
		v1911 = v1879
		goto L354
	} else {
		goto L378
	}
L377:
	;
	v1911 = v1905
	goto L354
L378:
	;
	v1885 = int32(8)
	v1893 = (v1722 - int32(1)) & (v1869 + (v1882<<(uint(v1885)%32)|int32(base.Ui32(v1882)>>(uint(v1885)%32)))&int32(65535))
	if base.Ui32(v1893) < base.Ui32(int32(112)) {
		v1911 = v1879
		goto L354
	} else {
		goto L379
	}
L379:
	;
	v1896 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710+int32(40))), 0, 2))))
	v1897 = int32(8)
	if base.Ui32((v1896<<(uint(v1897)%32)|int32(base.Ui32(v1896)>>(uint(v1897)%32)))&int32(65535)) < base.Ui32(v1893) {
		v1911 = v1879
		goto L354
	} else {
		goto L380
	}
L380:
	;
	v1905 = v1710 + v1893
	v1907 = v1868 + int32(1)
	if v1907 != 0 {
		v1868 = v1907
		v1869 = v1905
		goto L376
	} else {
		goto L381
	}
L381:
	;
	goto L377
L382:
	;
	v1925 = int32(101)
	goto L384
L383:
	;
	v1925 = int32(99)
	goto L384
L384:
	;
	v1939 = v1710 + v1925
	goto L350
L385:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v1693
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1939
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v114
	goto L349
L386:
	;
	v1953 = int32(27563560)
	v1955 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563560, 0, 8)))
	v1957 = v1955 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563560, 0, 8))) = v1957
	v1960 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563568, 0, 8)))
	if v1955 < v1960 {
		goto L26
	} else {
		goto L387
	}
L387:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27563568, 0, 8))) = v1957
	goto L26
L388:
	;
	v2026 = v2021
	goto L391
L389:
	;
	goto L390
L390:
	;
	v2079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 224, 4)))
	m.G0 = v100 + int32(288)
	v2089 = base.B2i32(v2079 == int32(0))
	goto L1
L391:
	;
	v2049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2026)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v2020, v2026)
	mBase = m.M
	v2051 = m.ExcPending
	if v2051 != 0 {
		goto L8
	} else {
		goto L393
	}
L392:
	;
	goto L390
L393:
	;
	if v2049 != 0 {
		v2026 = v2049
		goto L391
	} else {
		goto L394
	}
L394:
	;
	goto L392
}
func F__Z26field_is_partition_charsetP5Field(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v31 int32
	_ = v31
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 240, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 == int32(254) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 444, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 240, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					if v25 != int32(254) {
						return int32(1)
					} else {
						v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 1))))
						return base.B2i32(v31&int32(16) == int32(0))
					}
				}
			}
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 240, 4)))
			v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				if v13 == int32(15) {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 444, 4)))
					v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 240, 4)))
						v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, l0)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							if v25 != int32(254) {
								return int32(1)
							} else {
								v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 1))))
								return base.B2i32(v31&int32(16) == int32(0))
							}
						}
					}
				} else {
					return int32(0)
				}
			}
		}
	}
}
func F__Z26get_all_items_for_categoryP3THDP5TABLEP5FieldP10SQL_SELECTP4ListI6StringE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v163 int32
	_ = v163
	var v164 int64
	_ = v164
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	v6 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(112)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v6
	goto L2
L1:
	;
	goto L56
L2:
	;
	v22 = int32(0)
	v26 = F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m, v14+int32(8), l0, l1, l3, v22, int32(1), v22, v22)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v163 = int32(m.ExcTag)
	v164 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	goto L50
L5:
	;
	if v26 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	goto L7
L7:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v14+int32(8))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L4
	} else {
		goto L10
	}
L9:
	;
	if v55 != 0 {
		goto L22
	} else {
		goto L23
	}
L10:
	;
	if v42 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 172, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v46)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v14+int32(8))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L4
	} else {
		goto L21
	}
L14:
	;
	if v49 == int32(0) {
		goto L7
	} else {
		goto L15
	}
L15:
	;
	goto L16
L16:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v55 = F_alloc_root(m, v53, int32(24))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L4
	} else {
		goto L20
	}
L19:
	;
	goto L9
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	goto L1
L22:
	;
	v67 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(18519724)
	v71, v71__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v55, int32(4), v71, v71__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 2))) = uint16(v67)
	goto L24
L23:
	;
	goto L24
L24:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v77 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1880, 8))) = v84 & int64(-2147483649)
	goto L32
L26:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 32, 4)))
	v83 = v78
	goto L25
L27:
	;
	goto L28
L28:
	;
	v79 = m.G1
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(372))), 0, 4)))
	goto L29
L29:
	;
	v83 = v82
	goto L25
L30:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1880, 8))) = v84
	goto L42
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v100
	goto L30
L32:
	;
	F__ZN5Field22val_lex_string_strmakeEP11st_mem_root(m, v14+int32(104), l2, v76)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L31
L34:
	;
	v113 = int32(m.ExcTag)
	v114 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1880, 8))) = v84
	{
		m.ExcTag = uint32(v113)
		m.ExcVals[0] = uint64(v114)
		m.ExcPending = 1
	}
	goto L4
L35:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4)))
	if v92 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = int32(0)
	goto L30
L37:
	;
	goto L38
L38:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 444, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L34
	} else {
		goto L39
	}
L39:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 1))))
	if v102 != int32(1) {
		goto L31
	} else {
		goto L40
	}
L40:
	;
	v105 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 1))) = uint8(v105)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	F_my_free(m, v107)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L34
	} else {
		goto L41
	}
L41:
	;
	goto L33
L42:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v129 = F_alloc_root(m, v127, int32(8))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if v129 != 0 {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L4
	} else {
		goto L46
	}
L45:
	;
	goto L43
L46:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = int32(18584248)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = v129
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v143
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v145 + int32(1)
	goto L7
L48:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = int32(0)
	goto L7
L50:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v14+int32(8))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	{
		m.ExcTag = uint32(v163)
		m.ExcVals[0] = uint64(v164)
		m.ExcPending = 1
	}
	goto L54
L52:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L51
L54:
	;
	return
L55:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L56:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v14+int32(8))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	m.G0 = v14 + int32(112)
	return
L58:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L54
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
}
func F__Z26init_lex_with_single_tableP3THDP5TABLEP3LEX(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v75 int32
	_ = v75
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l2
	F__ZN3LEX5startEP3THD(m, l2, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = int32(4229)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 1))) = uint8(v16)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 8))) = int64(0)
		v24 = m.G1
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(372))), 0, 4)))
		v29 = F_thd_alloc(m, v27, int32(20))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v37 = int32(1)
			if v29 == int32(0) {
				v75 = v37
				return v75
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 352, 8)))
				v42 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v42
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8))) = v41
				v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 344, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8))) = v45
				v53 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v10, l0, v29, v42, v42, v42, int32(3), v42, v42)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return int32(0)
				} else {
					if v53 == int32(0) {
						v75 = v37
					} else {
						v57 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 1))) = uint8(v57)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v53
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = v53
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4058, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4058, 4))) = v61 | int32(65536)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 612, 4))) = int32(-1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 440, 8))) = int64(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 613, 1))) = uint8(v57)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 148, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4392, 4))) = v53
						v75 = v57
					}
					return v75
				}
			}
		}
	}
}
func F__Z26join_tab_execution_startupP13st_join_table(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 4)))
	if v7 == int32(0) {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		if v29 == int32(0) {
			v58 = int32(0)
			return v58
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 668, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 108, 4)))
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 49, 1))))
			if v35 != 0 {
				v58 = int32(0)
				return v58
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 820, 4)))
				v39 = F__Z10sub_selectP4JOINP13st_join_tableb(m, v36, v32, int32(0))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					if v39 < int32(0) {
						v63 = v39
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 820, 4))) = v37
						return v63
					} else {
						v44 = F__Z10sub_selectP4JOINP13st_join_tableb(m, v36, v32, int32(1))
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return int32(0)
						} else {
							if v44 < int32(0) {
								v63 = v44
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 820, 4))) = v37
								return v63
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 820, 4))) = v37
								v49 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 49, 1))) = uint8(v49)
								v58 = int32(0)
								return v58
							}
						}
					}
				}
			}
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4)))
		if v10 == int32(0) {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
			if v29 == int32(0) {
				v58 = int32(0)
				return v58
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 668, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 108, 4)))
				v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 49, 1))))
				if v35 != 0 {
					v58 = int32(0)
					return v58
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 820, 4)))
					v39 = F__Z10sub_selectP4JOINP13st_join_tableb(m, v36, v32, int32(0))
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						if v39 < int32(0) {
							v63 = v39
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 820, 4))) = v37
							return v63
						} else {
							v44 = F__Z10sub_selectP4JOINP13st_join_tableb(m, v36, v32, int32(1))
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return int32(0)
							} else {
								if v44 < int32(0) {
									v63 = v44
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 820, 4))) = v37
									return v63
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 820, 4))) = v37
									v49 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 49, 1))) = uint8(v49)
									v58 = int32(0)
									return v58
								}
							}
						}
					}
				}
			}
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4)))
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
			if v14 != 0 {
				v58 = int32(0)
				return v58
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
				v16 = F__ZN4JOIN4execEv(m, v15)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					v20 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v20)
					v22 = int32(-1)
					if v16 != 0 {
						v58 = v22
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 368, 4)))
						v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10448, 1))))
						if v25 == int32(0) {
							v58 = int32(0)
						} else {
							v58 = v22
						}
					}
					return v58
				}
			}
		}
	}
}
func F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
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
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	v8 = m.G0
	v10 = v8 - int32(160)
	m.G0 = v10
	v17 = (l1+int32(7))&int32(-8) + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 152, 4))) = v17
	if l2 != 0 {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
		if base.Ui32(int32(base.Ui32(v20)>>(uint(int32(1))%32))) <= base.Ui32(v17) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 152, 4))) = v20
			v31 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(0))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 168, 4)))
				v34 = v33
				v35 = v20
				v37 = v31
				if v34 == int32(0) {
					v41 = v10 + int32(12)
					base.MemoryFill(m, v41, int32(0), int32(140))
					v47 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v41)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8921096)
						v53 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v47, v10+int32(156))
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZN2ib5fatalD2Ev(m, v47)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v57 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v53, v10+int32(152))
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZN2ib5fatalD2Ev(m, v47)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m, v57, int32(8861934))
								mBase = m.M
								v61 = m.ExcPending
								if v61 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZN2ib5fatalD2Ev(m, v47)
									mBase = m.M
									v67 = m.ExcPending
									if v67 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									F__ZN2ib5fatalD2Ev(m, v47)
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							}
						}
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 8))) = int64(206158430256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4))) = v35
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 44, 4))) = v37
					if l0 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4))) = v35
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v76 + v35
					}
					m.G0 = v10 + int32(160)
					return v34
				}
			}
		} else {
			v25 = F___wrap_malloc(m, v17)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v34 = v25
				v35 = v17
				v37 = int32(0)
				if v34 == int32(0) {
					v41 = v10 + int32(12)
					base.MemoryFill(m, v41, int32(0), int32(140))
					v47 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v41)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8921096)
						v53 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v47, v10+int32(156))
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZN2ib5fatalD2Ev(m, v47)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v57 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v53, v10+int32(152))
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZN2ib5fatalD2Ev(m, v47)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m, v57, int32(8861934))
								mBase = m.M
								v61 = m.ExcPending
								if v61 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZN2ib5fatalD2Ev(m, v47)
									mBase = m.M
									v67 = m.ExcPending
									if v67 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									F__ZN2ib5fatalD2Ev(m, v47)
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							}
						}
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 8))) = int64(206158430256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4))) = v35
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 44, 4))) = v37
					if l0 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4))) = v35
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v76 + v35
					}
					m.G0 = v10 + int32(160)
					return v34
				}
			}
		}
	} else {
		v25 = F___wrap_malloc(m, v17)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v34 = v25
			v35 = v17
			v37 = int32(0)
			if v34 == int32(0) {
				v41 = v10 + int32(12)
				base.MemoryFill(m, v41, int32(0), int32(140))
				v47 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v41)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8921096)
					v53 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v47, v10+int32(156))
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZN2ib5fatalD2Ev(m, v47)
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v57 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v53, v10+int32(152))
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZN2ib5fatalD2Ev(m, v47)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m, v57, int32(8861934))
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZN2ib5fatalD2Ev(m, v47)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F__ZN2ib5fatalD2Ev(m, v47)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						}
					}
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 8))) = int64(206158430256)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4))) = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 44, 4))) = v37
				if l0 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4))) = v35
				} else {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v76 + v35
				}
				m.G0 = v10 + int32(160)
				return v34
			}
		}
	}
}
func F__Z26my_timestamp_binary_lengthj(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	v2 = int32(1)
	return int32(base.Ui32(l0+v2)>>(uint(v2)%32)) + int32(4)
}
func F__Z26srv_get_meta_data_filenameP12dict_table_tPcm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	F__Z31dict_get_and_save_data_dir_pathP12dict_table_t(m, l0)
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
		if v6&int32(64) != 0 {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v10 = v9
		} else {
			v10 = int32(0)
		}
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v15 = F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m, v10, v11, int32(3), base.B2i32(v10 != int32(0)))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			if v15 != 0 {
				v17 = F_strlen(m, v15)
				mBase = m.M
				if base.Ui32(int32(4000)) < base.Ui32(v17) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8568593), int32(8702061), int32(2186))
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v20 = F___stpcpy(m, l1, v15)
					mBase = m.M
					if v15 == int32(0) {
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v24 == int32(0) {
						} else {
							v28 = F_malloc_usable_size(m, v15)
							mBase = m.M
							v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
						}
					}
					F_dlfree(m, v15)
					mBase = m.M
					return
				}
			} else {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8591531), int32(8702061), int32(2184))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
