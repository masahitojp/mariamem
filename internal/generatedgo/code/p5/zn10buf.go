package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10buf_page_t13read_completeERK10fil_node_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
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
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v70 int32
	_ = v70
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int64
	_ = v236
	var v238 int32
	_ = v238
	var v239, v239__h uint64
	_, _ = v239, v239__h
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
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
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v468 int32
	_ = v468
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v521 int32
	_ = v521
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v561 int64
	_ = v561
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v689 int32
	_ = v689
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v753 int32
	_ = v753
	var v754 int64
	_ = v754
	var v755 int64
	_ = v755
	var v757 int64
	_ = v757
	var v762 int64
	_ = v762
	var v764 int64
	_ = v764
	var v765 int64
	_ = v765
	var v766 int64
	_ = v766
	var v768 int64
	_ = v768
	var v770 int64
	_ = v770
	var v772 int64
	_ = v772
	var v793 int64
	_ = v793
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v818 int32
	_ = v818
	var v823 int64
	_ = v823
	var v831 int32
	_ = v831
	var v842 int32
	_ = v842
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v877 int32
	_ = v877
	var v885 int32
	_ = v885
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v896 int32
	_ = v896
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v923 int32
	_ = v923
	var v928 int32
	_ = v928
	var v934 int32
	_ = v934
	var v938 int32
	_ = v938
	var v941 int32
	_ = v941
	var v947 int32
	_ = v947
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v960 int32
	_ = v960
	var v965 int32
	_ = v965
	var v969 int32
	_ = v969
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v984 int32
	_ = v984
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1022 int64
	_ = v1022
	var v1026 int32
	_ = v1026
	var v1034 int32
	_ = v1034
	var v1064 int32
	_ = v1064
	var v1084 int32
	_ = v1084
	var v1087 int32
	_ = v1087
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1115 int32
	_ = v1115
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1124 int32
	_ = v1124
	var v1126 int32
	_ = v1126
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1152 int32
	_ = v1152
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1158 int32
	_ = v1158
	var v1160 int32
	_ = v1160
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1169 int32
	_ = v1169
	var v1171 int32
	_ = v1171
	var v1173 int32
	_ = v1173
	var v1178 int32
	_ = v1178
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1188 int32
	_ = v1188
	var v1194 int32
	_ = v1194
	var v1196 int32
	_ = v1196
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1215 int32
	_ = v1215
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1224 int32
	_ = v1224
	var v1232 int32
	_ = v1232
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1242 int32
	_ = v1242
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1257 int32
	_ = v1257
	var v1259 int32
	_ = v1259
	var v1265 int32
	_ = v1265
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1276 int32
	_ = v1276
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1282 int32
	_ = v1282
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1296 int32
	_ = v1296
	var v1298 int32
	_ = v1298
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1315 int32
	_ = v1315
	var v1322 int32
	_ = v1322
	var v1327 int32
	_ = v1327
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1336 int32
	_ = v1336
	var v1339 int32
	_ = v1339
	var v1340 int32
	_ = v1340
	var v1350 int32
	_ = v1350
	var v1353 int32
	_ = v1353
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1365 int32
	_ = v1365
	var v1371 int32
	_ = v1371
	var v1377 int32
	_ = v1377
	var v1380 int64
	_ = v1380
	var v1383 int32
	_ = v1383
	var v1384 int32
	_ = v1384
	var v1386 int32
	_ = v1386
	var v1389 int32
	_ = v1389
	var v1391 int32
	_ = v1391
	var v1396 int32
	_ = v1396
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1404 int32
	_ = v1404
	var v1410 int32
	_ = v1410
	var v1412 int32
	_ = v1412
	var v1418 int64
	_ = v1418
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1423 int32
	_ = v1423
	var v1428 int32
	_ = v1428
	var v1429 int32
	_ = v1429
	var v1433 int32
	_ = v1433
	var v1443 int32
	_ = v1443
	var v1444 int32
	_ = v1444
	var v1450 int32
	_ = v1450
	var v1456 int32
	_ = v1456
	var v1457 int32
	_ = v1457
	var v1465 int32
	_ = v1465
	var v1466 int32
	_ = v1466
	var v1467 int32
	_ = v1467
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1477 int32
	_ = v1477
	var v1479 int32
	_ = v1479
	var v1482 int64
	_ = v1482
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1495 int64
	_ = v1495
	var v1497 int64
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1500 int32
	_ = v1500
	var v1503 int32
	_ = v1503
	var v1507 int32
	_ = v1507
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1527 int32
	_ = v1527
	var v1535 int32
	_ = v1535
	var v1536 int32
	_ = v1536
	var v1543 int64
	_ = v1543
	var v1545 int64
	_ = v1545
	var v1549 int32
	_ = v1549
	var v1555 int32
	_ = v1555
	var v1565 int64
	_ = v1565
	var v1567 int64
	_ = v1567
	var v1568 int64
	_ = v1568
	var v1570 int64
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1574 int64
	_ = v1574
	var v1576 int32
	_ = v1576
	var v1581 int32
	_ = v1581
	var v1582 int32
	_ = v1582
	var v1584 int32
	_ = v1584
	var v1585 int32
	_ = v1585
	var v1586 int32
	_ = v1586
	var v1587 int32
	_ = v1587
	var v1597 int32
	_ = v1597
	var v1598 int32
	_ = v1598
	var v1601 int32
	_ = v1601
	var v1603 int32
	_ = v1603
	var v1605 int32
	_ = v1605
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1614 int32
	_ = v1614
	var v1619 int32
	_ = v1619
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1629 int32
	_ = v1629
	var v1630 int32
	_ = v1630
	var v1633 int64
	_ = v1633
	var v1634 int32
	_ = v1634
	var v1635 int32
	_ = v1635
	var v1640 int32
	_ = v1640
	var v1641 int32
	_ = v1641
	var v1643 int32
	_ = v1643
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1646 int32
	_ = v1646
	var v1656 int32
	_ = v1656
	var v1657 int32
	_ = v1657
	var v1660 int32
	_ = v1660
	var v1662 int32
	_ = v1662
	var v1664 int32
	_ = v1664
	var v1665 int32
	_ = v1665
	var v1666 int32
	_ = v1666
	var v1673 int32
	_ = v1673
	var v1678 int32
	_ = v1678
	var v1679 int32
	_ = v1679
	var v1680 int32
	_ = v1680
	var v1681 int32
	_ = v1681
	var v1688 int32
	_ = v1688
	var v1689 int32
	_ = v1689
	var v1697 int64
	_ = v1697
	var v1706 int32
	_ = v1706
	var v1713 int64
	_ = v1713
	var v1715 int32
	_ = v1715
	var v1721 int32
	_ = v1721
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1730 int32
	_ = v1730
	var v1731 int32
	_ = v1731
	var v1732 int32
	_ = v1732
	var v1733 int32
	_ = v1733
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1747 int32
	_ = v1747
	var v1749 int32
	_ = v1749
	var v1751 int32
	_ = v1751
	var v1752 int32
	_ = v1752
	var v1753 int32
	_ = v1753
	var v1760 int32
	_ = v1760
	var v1765 int32
	_ = v1765
	var v1766 int32
	_ = v1766
	var v1767 int32
	_ = v1767
	var v1768 int32
	_ = v1768
	var v1773 int64
	_ = v1773
	var v1775 int32
	_ = v1775
	var v1778 int32
	_ = v1778
	var v1779 int32
	_ = v1779
	var v1787 int64
	_ = v1787
	var v1789 int32
	_ = v1789
	var v1795 int32
	_ = v1795
	var v1797 int32
	_ = v1797
	var v1798 int32
	_ = v1798
	var v1803 int32
	_ = v1803
	var v1804 int32
	_ = v1804
	var v1806 int32
	_ = v1806
	var v1807 int32
	_ = v1807
	var v1808 int32
	_ = v1808
	var v1809 int32
	_ = v1809
	var v1819 int32
	_ = v1819
	var v1820 int32
	_ = v1820
	var v1823 int32
	_ = v1823
	var v1825 int32
	_ = v1825
	var v1827 int32
	_ = v1827
	var v1828 int32
	_ = v1828
	var v1829 int32
	_ = v1829
	var v1836 int32
	_ = v1836
	var v1841 int32
	_ = v1841
	var v1842 int32
	_ = v1842
	var v1843 int32
	_ = v1843
	var v1844 int32
	_ = v1844
	var v1851 int32
	_ = v1851
	var v1852 int32
	_ = v1852
	var v1860 int64
	_ = v1860
	var v1870 int32
	_ = v1870
	var v1872 int32
	_ = v1872
	var v1873 int32
	_ = v1873
	var v1876 int32
	_ = v1876
	var v1878 int32
	_ = v1878
	var v1880 int32
	_ = v1880
	var v1883 int32
	_ = v1883
	var v1886 int32
	_ = v1886
	var v1890 int32
	_ = v1890
	var v1894 int32
	_ = v1894
	var v1897 int64
	_ = v1897
	var v1899 int32
	_ = v1899
	var v1901 int32
	_ = v1901
	var v1903 int32
	_ = v1903
	var v1905 int32
	_ = v1905
	var v1907 int32
	_ = v1907
	var v1909 int32
	_ = v1909
	var v1917 int32
	_ = v1917
	var v1921 int32
	_ = v1921
	var v1926 int32
	_ = v1926
	var v1927 int32
	_ = v1927
	var v1939 int32
	_ = v1939
	var v1940 int32
	_ = v1940
	var v1941 int32
	_ = v1941
	var v1949 int32
	_ = v1949
	var v1950 int32
	_ = v1950
	var v1952 int32
	_ = v1952
	var v1957 int32
	_ = v1957
	var v1960 int32
	_ = v1960
	var v1966 int32
	_ = v1966
	var v1972 int64
	_ = v1972
	var v1974 int64
	_ = v1974
	var v1977 int64
	_ = v1977
	var v1984 int32
	_ = v1984
	var v1996 int64
	_ = v1996
	var v1998 int64
	_ = v1998
	var v1999 int64
	_ = v1999
	var v2001 int64
	_ = v2001
	var v2002 int32
	_ = v2002
	var v2003 int32
	_ = v2003
	var v2005 int64
	_ = v2005
	var v2007 int32
	_ = v2007
	var v2012 int32
	_ = v2012
	var v2013 int32
	_ = v2013
	var v2014 int32
	_ = v2014
	var v2015 int32
	_ = v2015
	var v2017 int32
	_ = v2017
	var v2018 int32
	_ = v2018
	var v2029 int32
	_ = v2029
	var v2030 int32
	_ = v2030
	var v2035 int32
	_ = v2035
	var v2037 int32
	_ = v2037
	var v2039 int32
	_ = v2039
	var v2040 int32
	_ = v2040
	var v2047 int32
	_ = v2047
	var v2048 int32
	_ = v2048
	var v2053 int32
	_ = v2053
	var v2054 int32
	_ = v2054
	var v2055 int32
	_ = v2055
	var v2056 int32
	_ = v2056
	var v2064 int32
	_ = v2064
	var v2065 int32
	_ = v2065
	var v2066 int64
	_ = v2066
	var v2067 int32
	_ = v2067
	var v2069 int32
	_ = v2069
	var v2070 int32
	_ = v2070
	var v2075 int32
	_ = v2075
	var v2076 int32
	_ = v2076
	var v2077 int32
	_ = v2077
	var v2078 int32
	_ = v2078
	var v2080 int32
	_ = v2080
	var v2081 int32
	_ = v2081
	var v2092 int32
	_ = v2092
	var v2093 int32
	_ = v2093
	var v2098 int32
	_ = v2098
	var v2100 int32
	_ = v2100
	var v2102 int32
	_ = v2102
	var v2103 int32
	_ = v2103
	var v2110 int32
	_ = v2110
	var v2111 int32
	_ = v2111
	var v2116 int32
	_ = v2116
	var v2117 int32
	_ = v2117
	var v2118 int32
	_ = v2118
	var v2119 int32
	_ = v2119
	var v2126 int32
	_ = v2126
	var v2127 int32
	_ = v2127
	var v2133 int64
	_ = v2133
	var v2144 int32
	_ = v2144
	var v2151 int64
	_ = v2151
	var v2155 int32
	_ = v2155
	var v2163 int32
	_ = v2163
	var v2164 int32
	_ = v2164
	var v2165 int32
	_ = v2165
	var v2167 int32
	_ = v2167
	var v2168 int32
	_ = v2168
	var v2170 int32
	_ = v2170
	var v2171 int32
	_ = v2171
	var v2181 int32
	_ = v2181
	var v2183 int32
	_ = v2183
	var v2184 int32
	_ = v2184
	var v2189 int32
	_ = v2189
	var v2191 int32
	_ = v2191
	var v2193 int32
	_ = v2193
	var v2194 int32
	_ = v2194
	var v2203 int32
	_ = v2203
	var v2204 int32
	_ = v2204
	var v2209 int32
	_ = v2209
	var v2210 int32
	_ = v2210
	var v2211 int32
	_ = v2211
	var v2212 int32
	_ = v2212
	var v2217 int64
	_ = v2217
	var v2220 int32
	_ = v2220
	var v2223 int32
	_ = v2223
	var v2224 int32
	_ = v2224
	var v2230 int64
	_ = v2230
	var v2234 int32
	_ = v2234
	var v2239 int32
	_ = v2239
	var v2240 int32
	_ = v2240
	var v2245 int32
	_ = v2245
	var v2246 int32
	_ = v2246
	var v2247 int32
	_ = v2247
	var v2248 int32
	_ = v2248
	var v2250 int32
	_ = v2250
	var v2251 int32
	_ = v2251
	var v2262 int32
	_ = v2262
	var v2263 int32
	_ = v2263
	var v2268 int32
	_ = v2268
	var v2270 int32
	_ = v2270
	var v2272 int32
	_ = v2272
	var v2273 int32
	_ = v2273
	var v2280 int32
	_ = v2280
	var v2281 int32
	_ = v2281
	var v2286 int32
	_ = v2286
	var v2287 int32
	_ = v2287
	var v2288 int32
	_ = v2288
	var v2289 int32
	_ = v2289
	var v2296 int32
	_ = v2296
	var v2297 int32
	_ = v2297
	var v2303 int64
	_ = v2303
	var v2327 int32
	_ = v2327
	var v2329 int32
	_ = v2329
	var v2330 int32
	_ = v2330
	var v2334 int32
	_ = v2334
	var v2336 int32
	_ = v2336
	var v2344 int32
	_ = v2344
	var v2346 int32
	_ = v2346
	var v2355 int32
	_ = v2355
	var v2359 int32
	_ = v2359
	var v2363 int32
	_ = v2363
	var v2366 int64
	_ = v2366
	var v2368 int32
	_ = v2368
	var v2370 int32
	_ = v2370
	var v2375 int32
	_ = v2375
	var v2377 int32
	_ = v2377
	var v2378 int32
	_ = v2378
	var v2379 int32
	_ = v2379
	var v2380 int32
	_ = v2380
	var v2382 int32
	_ = v2382
	var v2384 int32
	_ = v2384
	var v2389 int32
	_ = v2389
	var v2395 int32
	_ = v2395
	var v2398 int32
	_ = v2398
	var v2401 int32
	_ = v2401
	var v2410 int64
	_ = v2410
	var v2418 int32
	_ = v2418
	var v2422 int32
	_ = v2422
	var v2429 int32
	_ = v2429
	var v2430 int32
	_ = v2430
	var v2436 int32
	_ = v2436
	var v2442 int32
	_ = v2442
	var v2443 int32
	_ = v2443
	var v2451 int32
	_ = v2451
	var v2452 int32
	_ = v2452
	var v2464 int32
	_ = v2464
	var v2476 int32
	_ = v2476
	var v2477 int32
	_ = v2477
	var v2478 int32
	_ = v2478
	var v2479 int32
	_ = v2479
	var v2485 int32
	_ = v2485
	var v2494 int32
	_ = v2494
	var v2495 int32
	_ = v2495
	var v2499 int32
	_ = v2499
	var v2502 int32
	_ = v2502
	var v2503 int32
	_ = v2503
	var v2505 int32
	_ = v2505
	var v2507 int32
	_ = v2507
	var v2528 int32
	_ = v2528
	var v2553 int32
	_ = v2553
	var v2554 int32
	_ = v2554
	var v2584 int32
	_ = v2584
	var v2585 int32
	_ = v2585
	var v2586 int32
	_ = v2586
	var v2594 int32
	_ = v2594
	var v2597 int32
	_ = v2597
	var v2599 int32
	_ = v2599
	var v2602 int32
	_ = v2602
	var v2603 int32
	_ = v2603
	var v2605 int32
	_ = v2605
	var v2608 int32
	_ = v2608
	var v2609 int32
	_ = v2609
	var v2615 int32
	_ = v2615
	var v2625 int32
	_ = v2625
	var v2645 int32
	_ = v2645
	var v2650 int32
	_ = v2650
	var v2668 int32
	_ = v2668
	var v2671 int32
	_ = v2671
	var v2674 int32
	_ = v2674
	var v2677 int32
	_ = v2677
	var v2684 int32
	_ = v2684
	var v2687 int32
	_ = v2687
	var v2688 int32
	_ = v2688
	var v2691 int32
	_ = v2691
	var v2693 int32
	_ = v2693
	var v2703 int32
	_ = v2703
	var v2708 int32
	_ = v2708
	var v2738 int32
	_ = v2738
	var v2742 int32
	_ = v2742
	var v2743 int32
	_ = v2743
	var v2744 int32
	_ = v2744
	var v2747 int32
	_ = v2747
	var v2748 int32
	_ = v2748
	var v2752 int32
	_ = v2752
	var v2757 int32
	_ = v2757
	var v2761 int32
	_ = v2761
	var v2765 int32
	_ = v2765
	var v2769 int32
	_ = v2769
	var v2792 int32
	_ = v2792
	var v2793 int32
	_ = v2793
	var v2794 int32
	_ = v2794
	var v2799 int32
	_ = v2799
	var v2817 int32
	_ = v2817
	var v2818 int32
	_ = v2818
	var v2824 int32
	_ = v2824
	var v2844 int32
	_ = v2844
	var v2845 int32
	_ = v2845
	var v2846 int32
	_ = v2846
	var v2847 int32
	_ = v2847
	var v2854 int32
	_ = v2854
	var v2879 int32
	_ = v2879
	var v2881 int32
	_ = v2881
	var v2887 int32
	_ = v2887
	var v2907 int32
	_ = v2907
	var v2914 int32
	_ = v2914
	var v2915 int32
	_ = v2915
	var v2916 int32
	_ = v2916
	var v2917 int32
	_ = v2917
	var v2918 int32
	_ = v2918
	var v2924 int32
	_ = v2924
	var v2934 int32
	_ = v2934
	var v2970 int32
	_ = v2970
	var v2974 int32
	_ = v2974
	var v2975 int64
	_ = v2975
	var v2977 int64
	_ = v2977
	var v2979 int64
	_ = v2979
	var v2982 int32
	_ = v2982
	var v2984 int32
	_ = v2984
	var v2987 int32
	_ = v2987
	var v2994 int32
	_ = v2994
	var v2996 int32
	_ = v2996
	var v3002 int32
	_ = v3002
	var v3006 int32
	_ = v3006
	var v3009 int32
	_ = v3009
	v25 = m.G0
	v27 = v25 - int32(208)
	m.G0 = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v29 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v31 = v29
	goto L3
L2:
	;
	v31 = v30
	goto L3
L3:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 192, 4)))
	v35 = v33 & int32(16)
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v33&int32(65536) == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 8))) = v36
	goto L15
L5:
	;
	v41 = int32(0)
	if int32(base.Ui32(v33)>>(uint(int32(4))%32))&base.B2i32(v33&int32(224) != v41) == v41 {
		v60 = v41
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 2))))
	if v35 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L7
L9:
	;
	v58 = int32(base.Ui32(v51&int32(128)) >> (uint(int32(7)) % 32))
	goto L11
L10:
	;
	v58 = base.B2i32(v51 == int32(12934))
	goto L11
L11:
	;
	v60 = v58
	goto L4
L12:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L13:
	;
	m.G0 = v3009 + int32(208)
	return v3006
L14:
	;
	v2907 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569464), int32(0), 4)))))
	if v2907&int32(65536) != 0 {
		goto L592
	} else {
		goto L593
	}
L15:
	;
	if base.I32_wrap_i64(v36) == int32(0) {
		goto L25
	} else {
		goto L26
	}
L16:
	;
	if v2846 != 0 {
		v2881 = v2793
		v2887 = v2799
		goto L14
	} else {
		goto L591
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v2854
	F__ZSt9terminatev(m)
	mBase = m.M
	v2879 = m.ExcPending
	if v2879 != 0 {
		goto L589
	} else {
		goto L590
	}
L18:
	;
	v2845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2794)), 0, 4)))
	v2846 = F__Z17recv_recover_pageP11fil_space_tP10buf_page_t(m, v2845, v2793)
	mBase = m.M
	v2847 = m.ExcPending
	if v2847 != 0 {
		v2854 = v2799
		goto L17
	} else {
		goto L588
	}
L19:
	;
	v2844 = base.AtomicRmwSub32(m, v2818, int32(180), int32(1073741824))
	v2881 = v2818
	v2887 = v2824
	goto L14
L20:
	;
	v2817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2793)), 168, 4)))
	if v2817 != 0 {
		goto L18
	} else {
		goto L587
	}
L21:
	;
	if l2 == int32(0) {
		goto L262
	} else {
		goto L263
	}
L22:
	;
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v1115 == int32(0) {
		v1120 = l0
		v1121 = l1
		v1124 = v1094
		v1126 = v27
		goto L21
	} else {
		goto L260
	}
L23:
	;
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v1084 == int32(0) {
		v1120 = l0
		v1121 = l1
		v1124 = v1064
		v1126 = v27
		goto L21
	} else {
		goto L258
	}
L24:
	;
	v1064 = int32(63)
	goto L23
L25:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 34, 4)))
	v754 = base.I64_extend_i32_u(v753)
	v755 = int64(56)
	v757 = int64(65280)
	v762 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))))
	v764 = v762 << (uint(int64(32)) % 64)
	v765 = v764 | v754
	v766 = int64(16711680)
	v768 = int64(24)
	v770 = int64(4278190080)
	v772 = int64(8)
	v793 = v754<<(uint(v755)%64) | v754&v757<<(uint(int64(40))%64) | (v765&v766<<(uint(v768)%64) | v765&v770<<(uint(v772)%64)) | (v762<<(uint(v768)%64)&v770 | v762<<(uint(v772)%64)&v766 | (int64(base.Ui64(v762)>>(uint(v772)%64))&v757 | int64(base.Ui64(v764)>>(uint(v755)%64))))
	if v36 != v793 {
		goto L188
	} else {
		goto L189
	}
L26:
	;
	if v36&int64(-4294967296) != int64(-8589934592) {
		goto L35
	} else {
		goto L36
	}
L27:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 4, 4)))
	v722 = F__Z19fil_page_decompressPhS_j(m, v721, v31, v33)
	mBase = m.M
	v723 = m.ExcPending
	if v723 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L182
	}
L28:
	;
	if v35 != 0 {
		goto L150
	} else {
		goto L151
	}
L29:
	;
	v521 = v27 - int32(-64)
	base.MemoryFill(m, v521, int32(0), int32(140))
	v527 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v521)
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L138
	}
L30:
	;
	goto L103
L31:
	;
	if v329 == int32(0) {
		goto L29
	} else {
		goto L102
	}
L32:
	;
	v344 = F__Z21buf_page_is_corruptedbPKhj(m, int32(1), v31, v33)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L100
	}
L33:
	;
	v340 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 2))))
	if v340 == int32(6546) {
		goto L28
	} else {
		goto L99
	}
L34:
	;
	v337 = int32(0)
	base.AtomicStore32_8(m, v106, v337, v337)
	goto L24
L35:
	;
	if v35 != 0 {
		goto L84
	} else {
		goto L85
	}
L36:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744976, 0, 1))))
	if v70 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	goto L38
L38:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742988, 0, 4)))
	if v98 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(4))), 0, 4)))
	if v173 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L40:
	;
	goto L39
L41:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742992, 0, 4)))
	v106 = v102
	v107 = v98 << (uint(int32(4)) % 32)
	goto L44
L42:
	;
	goto L43
L43:
	;
	F__ZN11buf_dblwr_t21flush_buffered_writesEv(m)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L51
	}
L44:
	;
	v127 = int32(0)
	v128 = base.AtomicLoad32_8u(m, v106, v127)
	if v128 == v127 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L43
L46:
	;
	v131 = int32(1)
	v132 = int32(0)
	v133 = base.AtomicRmwXchg32_8u(m, v106, v132, v131)
	if v133&v131 == v132 {
		goto L40
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v138 = int32(16)
	v141 = v107 - v138
	if v141 != 0 {
		v106 = v106 + v138
		v107 = v141
		goto L44
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	goto L45
L51:
	;
	F__Z35os_aio_wait_until_no_pending_writesb(m, int32(1))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L52
	}
L52:
	;
	goto L38
L53:
	;
	goto L57
L54:
	;
	v201 = v173
	goto L55
L55:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619568, 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v207 = int32(0)
	if v206 == v207 {
		v231 = v207
		goto L68
	} else {
		goto L69
	}
L56:
	;
	v201 = v185
	goto L55
L57:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v180 = F___wrap_posix_memalign(m, v27-int32(-64), v179, v179)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L66
	}
L60:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 4)))
	if v180 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v186 = int32(0)
	goto L63
L62:
	;
	v186 = v185
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(4))), 0, 4))) = v186
	if v186 != 0 {
		goto L56
	} else {
		goto L64
	}
L64:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8609017), int32(8595155), int32(441))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L59
	} else {
		goto L65
	}
L65:
	;
	goto L12
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L67:
	;
	if v231 != 0 {
		goto L76
	} else {
		goto L77
	}
L68:
	;
	goto L67
L69:
	;
	v212 = v31
	v213 = v204
	v214 = v206
	goto L70
L70:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))))
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))))
	if v218 == v219 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v231 = v218 - v219
	goto L68
L72:
	;
	v221 = int32(1)
	v226 = v214 - v221
	if v226 != 0 {
		v212 = v212 + v221
		v213 = v213 + v221
		v214 = v226
		goto L70
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	goto L71
L75:
	;
	v231 = v207
	goto L68
L76:
	;
	v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 24, 2))) = uint16(v234)
	v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 16, 8))) = v236
	v238 = int32(0)
	base.Simd_p_fx0(m, v31, v201)
	v242 = int32(26)
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v256 = int32(8)
	v264 = F__Z21log_tmp_block_encryptPKhmPhyb(m, v31+v242, v245-int32(30), v201+v242, base.I64_extend_i32_u((int32(base.Ui32((v250^base.I32_rotr(v250, int32(16)))&int32(-16711936))>>(uint(v256)%32))^base.I32_rotr(v250, v256))*v245), v238)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v291 = int32(0)
	base.AtomicStore32_8(m, v106, v291, v291)
	goto L25
L79:
	;
	if v264 == int32(0) {
		goto L34
	} else {
		goto L80
	}
L80:
	;
	v268 = int32(27621280)
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v271 = int32(4)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+v31-v271)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+v269-v271)), 0, 4))) = v276
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v279 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	base.MemoryCopy(m, v31, v201, v279)
	goto L83
L82:
	;
	goto L83
L83:
	;
	v282 = int32(1)
	v284 = base.AtomicRmwAdd32(m, int32(49216), int32(27621376), v282)
	v288 = base.AtomicRmwAdd32(m, int32(27728000), int32(0), v282)
	goto L78
L84:
	;
	v296 = v31
	goto L86
L85:
	;
	v296 = v31 + int32(26)
	goto L86
L86:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
	v303 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 4))) = int32(base.Ui32((v297^base.I32_rotr(v297, int32(16)))&int32(-16711936))>>(uint(v303)%32)) ^ base.I32_rotr(v297, v303)
	v311 = int32(0)
	if v60^int32(1)|base.B2i32(v297 != v311) == v311 {
		goto L28
	} else {
		goto L87
	}
L87:
	;
	if v297 == int32(0) {
		goto L33
	} else {
		goto L88
	}
L88:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 132, 4)))
	if v318 == int32(0) {
		goto L33
	} else {
		goto L89
	}
L89:
	;
	if v35 != 0 {
		goto L32
	} else {
		goto L90
	}
L90:
	;
	goto L91
L91:
	;
	v325 = int32(base.Ui32(v33)>>(uint(int32(1))%32)) & int32(7)
	if v325 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L98
	}
L94:
	;
	v328 = int32(512) << (uint(v325) % 32)
	goto L96
L95:
	;
	v328 = int32(0)
	goto L96
L96:
	;
	v329 = F__Z31fil_space_verify_crypt_checksumPKhm(m, v31, v328)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L93
	} else {
		goto L97
	}
L97:
	;
	goto L31
L98:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L99:
	;
	goto L25
L100:
	;
	if v344 != 0 {
		goto L29
	} else {
		goto L101
	}
L101:
	;
	goto L30
L102:
	;
	goto L30
L103:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742988, 0, 4)))
	if v374 != 0 {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+int32(4))), 0, 4)))
	if v449 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L105:
	;
	goto L104
L106:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742992, 0, 4)))
	v382 = v378
	v383 = v374 << (uint(int32(4)) % 32)
	goto L109
L107:
	;
	goto L108
L108:
	;
	F__ZN11buf_dblwr_t21flush_buffered_writesEv(m)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L116
	}
L109:
	;
	v403 = int32(0)
	v404 = base.AtomicLoad32_8u(m, v382, v403)
	if v404 == v403 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	goto L108
L111:
	;
	v407 = int32(1)
	v408 = int32(0)
	v409 = base.AtomicRmwXchg32_8u(m, v382, v408, v407)
	if v409&v407 == v408 {
		goto L105
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	v414 = int32(16)
	v417 = v383 - v414
	if v417 != 0 {
		v382 = v382 + v414
		v383 = v417
		goto L109
	} else {
		goto L115
	}
L114:
	;
	goto L113
L115:
	;
	goto L110
L116:
	;
	F__Z35os_aio_wait_until_no_pending_writesb(m, int32(1))
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L117
	}
L117:
	;
	goto L103
L118:
	;
	goto L122
L119:
	;
	v477 = v449
	goto L120
L120:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v480 = F__Z17fil_space_decryptPK11fil_space_tPhS2_(m, v479, v477, v31)
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L132
	}
L121:
	;
	v477 = v461
	goto L120
L122:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v456 = F___wrap_posix_memalign(m, v27-int32(-64), v455, v455)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L131
	}
L125:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 4)))
	if v456 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v462 = int32(0)
	goto L128
L127:
	;
	v462 = v461
	goto L128
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+int32(4))), 0, 4))) = v462
	if v462 != 0 {
		goto L121
	} else {
		goto L129
	}
L129:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8609017), int32(8595155), int32(441))
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L124
	} else {
		goto L130
	}
L130:
	;
	goto L12
L131:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L132:
	;
	if v480 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v484 = int32(0)
	base.AtomicStore32_8(m, v382, v484, v484)
	goto L29
L134:
	;
	goto L135
L135:
	;
	if base.B2i32(v35 != int32(0))&v60 != 0 {
		v700 = v382
		goto L27
	} else {
		goto L136
	}
L136:
	;
	v490 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 2))))
	if v490 == int32(6546) {
		v700 = v382
		goto L27
	} else {
		goto L137
	}
L137:
	;
	v493 = int32(0)
	base.AtomicStore32_8(m, v382, v493, v493)
	goto L25
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 204, 4))) = int32(8925701)
	goto L139
L139:
	;
	v533 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v527, v27+int32(204))
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	F__ZN2ib5errorD2Ev(m, v527)
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L149
	}
L141:
	;
	v560 = int32(m.ExcTag)
	v561 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	F__ZN2ib5errorD2Ev(m, v527)
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L148
	}
L142:
	;
	v537 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v533, v27+int32(56))
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 204, 4))) = int32(8923466)
	v543 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v537, v27+int32(204))
	mBase = m.M
	v544 = m.ExcPending
	if v544 != 0 {
		goto L141
	} else {
		goto L144
	}
L144:
	;
	v547 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v543, l1+int32(4))
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L141
	} else {
		goto L145
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 204, 4))) = int32(8801925)
	v553 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v547, v27+int32(204))
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L141
	} else {
		goto L146
	}
L146:
	;
	v557 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v553, v27+int32(52))
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		goto L141
	} else {
		goto L147
	}
L147:
	;
	goto L140
L148:
	;
	{
		m.ExcTag = uint32(v560)
		m.ExcVals[0] = uint64(v561)
		m.ExcPending = 1
	}
	v2854 = v27
	goto L17
L149:
	;
	goto L24
L150:
	;
	v570 = F__Z21buf_page_is_corruptedbPKhj(m, int32(1), v31, v33)
	mBase = m.M
	v571 = m.ExcPending
	if v571 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	goto L155
L153:
	;
	if v570 != 0 {
		goto L24
	} else {
		goto L154
	}
L154:
	;
	goto L152
L155:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742988, 0, 4)))
	if v597 != 0 {
		goto L158
	} else {
		goto L159
	}
L156:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605+int32(4))), 0, 4)))
	if v672 != 0 {
		v700 = v605
		goto L27
	} else {
		goto L170
	}
L157:
	;
	goto L156
L158:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742992, 0, 4)))
	v605 = v601
	v606 = v597 << (uint(int32(4)) % 32)
	goto L161
L159:
	;
	goto L160
L160:
	;
	F__ZN11buf_dblwr_t21flush_buffered_writesEv(m)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L168
	}
L161:
	;
	v626 = int32(0)
	v627 = base.AtomicLoad32_8u(m, v605, v626)
	if v627 == v626 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	goto L160
L163:
	;
	v630 = int32(1)
	v631 = int32(0)
	v632 = base.AtomicRmwXchg32_8u(m, v605, v631, v630)
	if v632&v630 == v631 {
		goto L157
	} else {
		goto L166
	}
L164:
	;
	goto L165
L165:
	;
	v637 = int32(16)
	v640 = v606 - v637
	if v640 != 0 {
		v605 = v605 + v637
		v606 = v640
		goto L161
	} else {
		goto L167
	}
L166:
	;
	goto L165
L167:
	;
	goto L162
L168:
	;
	F__Z35os_aio_wait_until_no_pending_writesb(m, int32(1))
	mBase = m.M
	v669 = m.ExcPending
	if v669 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L169
	}
L169:
	;
	goto L155
L170:
	;
	goto L172
L171:
	;
	v700 = v605
	goto L27
L172:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v677 = F___wrap_posix_memalign(m, v27-int32(-64), v676, v676)
	mBase = m.M
	v678 = m.ExcPending
	if v678 != 0 {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v696 = m.ExcPending
	if v696 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L181
	}
L175:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 4)))
	if v677 != 0 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v683 = int32(0)
	goto L178
L177:
	;
	v683 = v682
	goto L178
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605+int32(4))), 0, 4))) = v683
	if v683 != 0 {
		goto L171
	} else {
		goto L179
	}
L179:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8609017), int32(8595155), int32(441))
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L174
	} else {
		goto L180
	}
L180:
	;
	goto L12
L181:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L182:
	;
	v724 = int32(0)
	base.AtomicStore32_8(m, v700, v724, v724)
	if v722 == v724 {
		goto L24
	} else {
		goto L183
	}
L183:
	;
	goto L25
L184:
	;
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 192, 4)))
	v869 = v867 & int32(16)
	if v869 != 0 {
		goto L205
	} else {
		goto L206
	}
L185:
	;
	if v806 == int32(0) {
		v863 = v807
		goto L184
	} else {
		goto L199
	}
L186:
	;
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(48))), 0, 4))) = uint32(v36)
	v823 = int64(base.Ui64(v36) >> (uint(int64(32)) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 44, 4))) = uint32(v823)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 4))) = uint32(v793)
	v831 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4))) = int32(base.Ui32((v753^base.I32_rotr(v753, int32(16)))&int32(-16711936))>>(uint(v831)%32)) ^ base.I32_rotr(v753, v831)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4))) = v818
	F__Z15sql_print_errorPKcz(m, int32(8714509), v27+int32(32))
	mBase = m.M
	v842 = m.ExcPending
	if v842 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L198
	}
L187:
	;
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v808 == int32(0) {
		goto L186
	} else {
		goto L195
	}
L188:
	;
	if v765 == int64(0) {
		v1120 = l0
		v1121 = l1
		v1124 = int32(1000)
		v1126 = v27
		goto L21
	} else {
		goto L191
	}
L189:
	;
	goto L190
L190:
	;
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v807 != 0 {
		goto L185
	} else {
		goto L194
	}
L191:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v799 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 192, 1))))
	if v799&int32(16) != 0 {
		goto L187
	} else {
		goto L192
	}
L192:
	;
	if v793&int64(4294967295) != v36 {
		goto L186
	} else {
		goto L193
	}
L193:
	;
	goto L190
L194:
	;
	v863 = v806
	goto L184
L195:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 132, 4)))
	if v811 == int32(0) {
		goto L186
	} else {
		goto L196
	}
L196:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 84, 4)))
	if v815 != 0 {
		v1120 = l0
		v1121 = l1
		v1124 = int32(63)
		v1126 = v27
		goto L21
	} else {
		goto L197
	}
L197:
	;
	goto L186
L198:
	;
	v1120 = l0
	v1121 = l1
	v1124 = int32(1000)
	v1126 = v27
	goto L21
L199:
	;
	v846 = int32(0)
	v849 = base.AtomicRmwAdd32(m, v846, int32(18742316), int32(1))
	v851 = F__Z18buf_zip_decompressP11buf_block_tb(m, l0, v846)
	mBase = m.M
	v852 = m.ExcPending
	if v852 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L200
	}
L200:
	;
	v853 = int32(0)
	v856 = base.AtomicRmwSub32(m, v853, int32(18742316), int32(1))
	if v851 == v853 {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v1093 = v859
	v1094 = int32(106)
	goto L22
L202:
	;
	goto L203
L203:
	;
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v861 != 0 {
		v863 = v861
		goto L184
	} else {
		goto L204
	}
L204:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v863 = v862
	goto L184
L205:
	;
	v870 = v863
	goto L207
L206:
	;
	v870 = v863 + int32(26)
	goto L207
L207:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 0, 4)))
	v877 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 204, 4))) = int32(base.Ui32((v871^base.I32_rotr(v871, int32(16)))&int32(-16711936))>>(uint(v877)%32)) ^ base.I32_rotr(v871, v877)
	if v869 != 0 {
		goto L212
	} else {
		goto L213
	}
L208:
	;
	F__ZN2ib5errorD2Ev(m, v990)
	mBase = m.M
	v1034 = m.ExcPending
	if v1034 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L257
	}
L209:
	;
	if l2 == int32(0) {
		v2818 = l0
		v2824 = v27
		goto L19
	} else {
		goto L256
	}
L210:
	;
	v973 = F__Z21buf_page_is_corruptedbPKhj(m, int32(1), v863, v867)
	mBase = m.M
	v974 = m.ExcPending
	if v974 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L242
	}
L211:
	;
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 84, 4)))
	v969 = base.B2i32(v965 != int32(0))
	goto L210
L212:
	;
	if v869 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L213:
	;
	if v871 == int32(0) {
		goto L212
	} else {
		goto L214
	}
L214:
	;
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 132, 4)))
	if v885 != 0 {
		goto L211
	} else {
		goto L215
	}
L215:
	;
	v969 = int32(0)
	goto L210
L216:
	;
	v969 = int32(0)
	goto L210
L217:
	;
	goto L218
L218:
	;
	v890 = int32(0)
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619568, 0, 4)))
	v896 = v867&int32(15) - int32(3)
	if base.Ui32(v896) <= base.Ui32(int32(4)) {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896<<(uint(int32(2))%32))), 16877168, 4)))
	v903 = v901
	goto L221
L220:
	;
	v903 = int32(0)
	goto L221
L221:
	;
	v904 = int32(0)
	if v903 == v904 {
		v928 = v904
		goto L223
	} else {
		goto L224
	}
L222:
	;
	if v928 == int32(0) {
		v969 = v890
		goto L210
	} else {
		goto L231
	}
L223:
	;
	goto L222
L224:
	;
	v909 = v863
	v910 = v892
	v911 = v903
	goto L225
L225:
	;
	v915 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 0, 1))))
	v916 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 0, 1))))
	if v915 == v916 {
		goto L227
	} else {
		goto L228
	}
L226:
	;
	v928 = v915 - v916
	goto L223
L227:
	;
	v918 = int32(1)
	v923 = v911 - v918
	if v923 != 0 {
		v909 = v909 + v918
		v910 = v910 + v918
		v911 = v923
		goto L225
	} else {
		goto L230
	}
L228:
	;
	goto L229
L229:
	;
	goto L226
L230:
	;
	v928 = v904
	goto L223
L231:
	;
	v934 = v867 & int32(65760)
	if v871|v934 == int32(0) {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 32, 4)))
	if v938 != int32(-2) {
		v969 = v890
		goto L210
	} else {
		goto L235
	}
L233:
	;
	goto L234
L234:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 34, 4)))
	v947 = int32(8)
	v951 = int32(base.Ui32((v941^base.I32_rotr(v941, int32(16)))&int32(-16711936))>>(uint(v947)%32)) ^ base.I32_rotr(v941, v947)
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v934 != 0 {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	goto L234
L236:
	;
	if v951 == v952 {
		goto L209
	} else {
		goto L240
	}
L237:
	;
	if v951 != v952 {
		goto L236
	} else {
		goto L238
	}
L238:
	;
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 20, 4)))
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863+v956-int32(8))), 0, 4)))
	if v954 == v960 {
		goto L209
	} else {
		goto L239
	}
L239:
	;
	v1064 = int32(106)
	goto L23
L240:
	;
	v1064 = int32(106)
	goto L23
L241:
	;
	v977 = int32(106)
	if v969 == int32(0) {
		v1064 = v977
		goto L23
	} else {
		goto L243
	}
L242:
	;
	switch v973 + int32(1) {
	case 0:
		v1064 = int32(37)
		goto L23
	default:
		goto L209
	case 2:
		goto L241
	}
L243:
	;
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v980 == int32(0) {
		v1064 = v977
		goto L23
	} else {
		goto L244
	}
L244:
	;
	v984 = v27 - int32(-64)
	base.MemoryFill(m, v984, int32(0), int32(140))
	v990 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v984)
	mBase = m.M
	v991 = m.ExcPending
	if v991 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L245
	}
L245:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 4))) = int32(8925667)
	goto L246
L246:
	;
	v996 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v990, v27+int32(56))
	mBase = m.M
	v997 = m.ExcPending
	if v997 != 0 {
		goto L248
	} else {
		goto L249
	}
L248:
	;
	v1021 = int32(m.ExcTag)
	v1022 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	F__ZN2ib5errorD2Ev(m, v990)
	mBase = m.M
	v1026 = m.ExcPending
	if v1026 != 0 {
		v2854 = v27
		goto L17
	} else {
		goto L255
	}
L249:
	;
	v998 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v996, l0)
	mBase = m.M
	v999 = m.ExcPending
	if v999 != 0 {
		goto L248
	} else {
		goto L250
	}
L250:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 4))) = int32(8912047)
	v1004 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v998, v27+int32(56))
	mBase = m.M
	v1005 = m.ExcPending
	if v1005 != 0 {
		goto L248
	} else {
		goto L251
	}
L251:
	;
	v1008 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1004, l1+int32(4))
	mBase = m.M
	v1009 = m.ExcPending
	if v1009 != 0 {
		goto L248
	} else {
		goto L252
	}
L252:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 4))) = int32(8801889)
	v1014 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1008, v27+int32(56))
	mBase = m.M
	v1015 = m.ExcPending
	if v1015 != 0 {
		goto L248
	} else {
		goto L253
	}
L253:
	;
	v1018 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v1014, v27+int32(204))
	mBase = m.M
	v1019 = m.ExcPending
	if v1019 != 0 {
		goto L248
	} else {
		goto L254
	}
L254:
	;
	goto L208
L255:
	;
	{
		m.ExcTag = uint32(v1021)
		m.ExcVals[0] = uint64(v1022)
		m.ExcPending = 1
	}
	v2854 = v27
	goto L17
L256:
	;
	v2793 = l0
	v2794 = l1
	v2799 = v27
	goto L20
L257:
	;
	goto L24
L258:
	;
	v1087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v1087 == int32(0) {
		v1120 = l0
		v1121 = l1
		v1124 = v1064
		v1126 = v27
		goto L21
	} else {
		goto L259
	}
L259:
	;
	v1093 = v1087
	v1094 = v1064
	goto L22
L260:
	;
	base.MemoryFill(m, v1093, int32(0), v1115)
	v1120 = l0
	v1121 = l1
	v1124 = v1094
	v1126 = v27
	goto L21
L261:
	;
	F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m, v1120, int32(-2147483647))
	mBase = m.M
	v2792 = m.ExcPending
	if v2792 != 0 {
		v2854 = v1126
		goto L17
	} else {
		goto L586
	}
L262:
	;
	if v1124 == int32(1000) {
		v2769 = int32(106)
		goto L261
	} else {
		goto L549
	}
L263:
	;
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 4)))
	v1147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 192, 1))))
	if v1147&int32(16) == int32(0) {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v2553 = F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m, v36, v1121)
	mBase = m.M
	v2554 = m.ExcPending
	if v2554 != 0 {
		v2854 = v1126
		goto L17
	} else {
		goto L547
	}
L265:
	;
	v1152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 132, 4)))
	if v1152 == int32(0) {
		goto L264
	} else {
		goto L266
	}
L266:
	;
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 0, 4)))
	v1156 = int32(0)
	v1158 = m.G0
	v1160 = v1158 - int32(48)
	m.G0 = v1160
	goto L268
L267:
	;
	if v2464 != 0 {
		v2793 = v1120
		v2794 = v1121
		v2799 = v1126
		goto L20
	} else {
		goto L546
	}
L268:
	;
	v1163 = F___pthread_mutex_lock(m, int32(18739328))
	mBase = m.M
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 4)))
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1164)), 132, 4)))
	if v1165 != 0 {
		goto L271
	} else {
		goto L272
	}
L270:
	;
	m.ExcPending = 0
	m.G0 = v1160
	F__ZSt9terminatev(m)
	mBase = m.M
	v2528 = m.ExcPending
	if v2528 != 0 {
		v2854 = v1126
		goto L17
	} else {
		goto L545
	}
L271:
	;
	v1166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1165)), 96, 4)))
	v1169 = base.B2i32(v1166 != int32(2))
	goto L273
L272:
	;
	v1169 = v1156
	goto L273
L273:
	;
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741492, 0, 4)))
	v1173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741504, 0, 4)))
	v1178 = v1171 + int32(base.Ui32(v1173)>>(uint(int32(8))%32))&int32(16777212)
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741496, 0, 4)))
	if v1171 != v1180 {
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1178)), 0, 4)))
	v1188 = v1182 + v1173&int32(1023)<<(uint(int32(2))%32)
	goto L276
L275:
	;
	v1188 = v1156
	goto L276
L276:
	;
	v1194 = v1188
	v1196 = v1178
	v1198 = v1171
	v1199 = v1180
	goto L277
L277:
	;
	if v1198 != v1199 {
		goto L281
	} else {
		goto L282
	}
L279:
	;
	v2494 = v1194 + int32(4)
	v2495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196)), 0, 4)))
	if v2494-v2495 == int32(4096) {
		goto L542
	} else {
		goto L543
	}
L280:
	;
	v2476 = F___pthread_mutex_unlock(m, int32(18739328))
	mBase = m.M
	if v2464 != 0 {
		goto L538
	} else {
		goto L539
	}
L281:
	;
	v1215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741508, 0, 4)))
	v1217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741504, 0, 4)))
	v1218 = v1215 + v1217
	v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198+int32(base.Ui32(v1218)>>(uint(int32(8))%32))&int32(16777212))), 0, 4)))
	v1232 = v1224 + v1218&int32(1023)<<(uint(int32(2))%32)
	goto L283
L282:
	;
	v1232 = int32(0)
	goto L283
L283:
	;
	if v1232 == v1194 {
		goto L284
	} else {
		goto L285
	}
L284:
	;
	v2464 = int32(0)
	goto L280
L285:
	;
	goto L286
L286:
	;
	v1235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1194)), 0, 4)))
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1235)), 4, 4)))
	v1242 = int32(8)
	if int32(base.Ui32((v1236^base.I32_rotr(v1236, int32(16)))&int32(-16711936))>>(uint(v1242)%32))^base.I32_rotr(v1236, v1242) != v1155 {
		goto L279
	} else {
		goto L287
	}
L287:
	;
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 4)))
	v1250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 192, 4)))
	v1251 = F__Z21buf_page_is_corruptedbPKhj(m, int32(1), v1235, v1250)
	mBase = m.M
	v1252 = m.ExcPending
	if v1252 != 0 {
		goto L270
	} else {
		goto L288
	}
L288:
	;
	if v1251 != 0 {
		goto L279
	} else {
		goto L289
	}
L289:
	;
	v1253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1194)), 0, 4)))
	if v1169 != 0 {
		goto L290
	} else {
		goto L291
	}
L290:
	;
	v1254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1253)), 0, 4)))
	if v1254 == int32(0) {
		goto L279
	} else {
		goto L293
	}
L291:
	;
	goto L292
L292:
	;
	v1257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 4)))
	v1259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1257)), 192, 4)))
	if v1259&int32(16) != 0 {
		goto L295
	} else {
		goto L296
	}
L293:
	;
	goto L292
L294:
	;
	if v1282 != 0 {
		goto L304
	} else {
		goto L305
	}
L295:
	;
	v1265 = v1259&int32(15) - int32(3)
	if base.Ui32(v1265) < base.Ui32(int32(5)) {
		goto L298
	} else {
		goto L299
	}
L296:
	;
	goto L297
L297:
	;
	v1276 = int32(base.Ui32(v1259)>>(uint(int32(1))%32)) & int32(7)
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v1276 != 0 {
		goto L301
	} else {
		goto L302
	}
L298:
	;
	v1270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265<<(uint(int32(2))%32))), 16876320, 4)))
	v1271 = v1270
	goto L300
L299:
	;
	v1271 = int32(0)
	goto L300
L300:
	;
	v1282 = v1271
	goto L294
L301:
	;
	v1280 = int32(512) << (uint(v1276) % 32)
	goto L303
L302:
	;
	v1280 = v1279
	goto L303
L303:
	;
	v1282 = v1280
	goto L294
L304:
	;
	base.MemoryCopy(m, v31, v1253, v1282)
	goto L306
L305:
	;
	goto L306
L306:
	;
	v1285 = F__ZN10buf_pool_t8io_buf_t7reserveEb(m, int32(0))
	mBase = m.M
	v1286 = m.ExcPending
	if v1286 != 0 {
		goto L270
	} else {
		goto L307
	}
L307:
	;
	if v1285 == int32(0) {
		goto L308
	} else {
		goto L309
	}
L308:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8443974), int32(8701763), int32(5067))
	mBase = m.M
	v1293 = m.ExcPending
	if v1293 != 0 {
		goto L270
	} else {
		goto L311
	}
L309:
	;
	goto L310
L310:
	;
	v1294 = m.G0
	v1296 = v1294 - int32(16)
	m.G0 = v1296
	v1298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 4, 4)))
	if v1298 == int32(0) {
		goto L312
	} else {
		goto L313
	}
L311:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L312:
	;
	goto L316
L313:
	;
	goto L314
L314:
	;
	m.G0 = v1296 + int32(16)
	v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 4)))
	if v1169 == int32(0) {
		goto L328
	} else {
		goto L329
	}
L315:
	;
	goto L314
L316:
	;
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1305 = F___wrap_posix_memalign(m, v1296+int32(12), v1304, v1304)
	mBase = m.M
	v1306 = m.ExcPending
	if v1306 != 0 {
		goto L318
	} else {
		goto L319
	}
L318:
	;
	m.ExcPending = 0
	m.G0 = v1296
	F__ZSt9terminatev(m)
	mBase = m.M
	v1322 = m.ExcPending
	if v1322 != 0 {
		goto L270
	} else {
		goto L325
	}
L319:
	;
	v1308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1296)), 12, 4)))
	if v1305 != 0 {
		goto L320
	} else {
		goto L321
	}
L320:
	;
	v1309 = int32(0)
	goto L322
L321:
	;
	v1309 = v1308
	goto L322
L322:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 4, 4))) = v1309
	if v1309 != 0 {
		goto L315
	} else {
		goto L323
	}
L323:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8609017), int32(8595155), int32(441))
	mBase = m.M
	v1315 = m.ExcPending
	if v1315 != 0 {
		goto L318
	} else {
		goto L324
	}
L324:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L325:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L326:
	;
	v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 4)))
	v1364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 32, 4)))
	v1365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 34, 4)))
	v1371 = int32(8)
	if v1364 != int32(base.Ui32((v1365^base.I32_rotr(v1365, int32(16)))&int32(-16711936))>>(uint(v1371)%32))^base.I32_rotr(v1365, v1371) {
		goto L279
	} else {
		goto L339
	}
L327:
	;
	v1354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 4, 4)))
	v1355 = F__Z19fil_page_decompressPhS_j(m, v1354, v31, v1353)
	mBase = m.M
	v1356 = m.ExcPending
	if v1356 != 0 {
		goto L270
	} else {
		goto L337
	}
L328:
	;
	v1330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1327)), 192, 4)))
	v1353 = v1330
	goto L327
L329:
	;
	goto L330
L330:
	;
	v1331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 4, 4)))
	v1332 = F__Z17fil_space_decryptPK11fil_space_tPhS2_(m, v1327, v1331, v31)
	mBase = m.M
	v1333 = m.ExcPending
	if v1333 != 0 {
		goto L270
	} else {
		goto L331
	}
L331:
	;
	if v1332 == int32(0) {
		goto L332
	} else {
		goto L333
	}
L332:
	;
	v1336 = int32(0)
	base.AtomicStore32_8(m, v1285, v1336, v1336)
	goto L279
L333:
	;
	goto L334
L334:
	;
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 4)))
	v1340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1339)), 192, 4)))
	if v1340&int32(65536) != 0 {
		v1353 = v1340
		goto L327
	} else {
		goto L335
	}
L335:
	;
	if int32(base.Ui32(v1340)>>(uint(int32(4))%32))&base.B2i32(v1340&int32(224) != int32(0)) != 0 {
		v1353 = v1340
		goto L327
	} else {
		goto L336
	}
L336:
	;
	v1350 = int32(0)
	base.AtomicStore32_8(m, v1285, v1350, v1350)
	goto L326
L337:
	;
	v1357 = int32(0)
	base.AtomicStore32_8(m, v1285, v1357, v1357)
	if v1355 == v1357 {
		goto L279
	} else {
		goto L338
	}
L338:
	;
	goto L326
L339:
	;
	v1377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1194)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 44, 4))) = v1194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 40, 4))) = v1196
	v1380 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 24, 8))) = v1380
	v1383 = v1160 + int32(32)
	v1384 = m.G0
	v1386 = v1384 - int32(96)
	m.G0 = v1386
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741492, 0, 4)))
	v1391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741504, 0, 4)))
	v1396 = v1389 + int32(base.Ui32(v1391)>>(uint(int32(8))%32))&int32(16777212)
	v1398 = v1160 + int32(24)
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 4, 4)))
	v1401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741496, 0, 4)))
	v1402 = base.B2i32(v1401 == v1389)
	if v1401 == v1389 {
		goto L343
	} else {
		goto L344
	}
L340:
	;
	v2395 = v2380 + int32(base.Ui32(v2382)>>(uint(int32(8))%32))&int32(16777212)
	v2398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741496, 0, 4)))
	if v2380 == v2398 {
		goto L528
	} else {
		goto L529
	}
L341:
	;
	v1917 = (v1467 - v1466) >> (uint(int32(2)) % 32)
	if int32(0) <= v1917 {
		goto L440
	} else {
		goto L441
	}
L342:
	;
	v1503 = (v1492 - v1498) >> (uint(int32(2)) % 32)
	if int32(0) <= v1503 {
		goto L359
	} else {
		goto L360
	}
L343:
	;
	v1410 = int32(0)
	goto L345
L344:
	;
	v1404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 0, 4)))
	v1410 = v1404 + v1391&int32(1023)<<(uint(int32(2))%32)
	goto L345
L345:
	;
	if v1399 == v1410 {
		goto L346
	} else {
		goto L347
	}
L346:
	;
	v1412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 0, 4)))
	v1418 = base.I64_extend_i32_u(v1396) | base.I64_extend_i32_u(v1410)<<(uint(int64(32))%64)
	v1492 = v1410
	v1493 = v1396
	v1494 = int32(0)
	v1495 = v1418
	v1497 = v1418
	v1498 = v1412
	v1500 = int32(1)
	goto L342
L347:
	;
	goto L348
L348:
	;
	v1420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 0, 4)))
	v1421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 0, 4)))
	v1423 = int32(2)
	v1428 = (v1399-v1421)>>(uint(v1423)%32) + (v1420-v1396)<<(uint(int32(8))%32)
	v1429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 0, 4)))
	v1433 = v1428 - (v1410-v1429)>>(uint(v1423)%32)
	if v1433 == int32(0) {
		goto L350
	} else {
		goto L351
	}
L349:
	;
	v1482 = int64(32)
	v1492 = v1475
	v1493 = v1476
	v1494 = v1479
	v1495 = base.I64_extend_i32_u(v1476) | base.I64_extend_i32_u(v1475)<<(uint(v1482)%64)
	v1497 = base.I64_extend_i32_u(v1396) | base.I64_extend_i32_u(v1410)<<(uint(v1482)%64)
	v1498 = v1477
	v1500 = base.B2i32(v1433 == int32(0))
	goto L342
L350:
	;
	v1475 = v1410
	v1476 = v1396
	v1477 = v1429
	v1479 = int32(0)
	goto L349
L351:
	;
	goto L352
L352:
	;
	if int32(0) < v1428 {
		goto L354
	} else {
		goto L355
	}
L353:
	;
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741508, 0, 4)))
	v1470 = int32(1)
	if base.Ui32(int32(base.Ui32(v1469-v1470)>>(uint(v1470)%32))) < base.Ui32(v1433) {
		goto L341
	} else {
		goto L357
	}
L354:
	;
	v1443 = v1396 + int32(base.Ui32(v1428)>>(uint(int32(8))%32))&int32(16777212)
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 0, 4)))
	v1465 = v1443
	v1466 = v1444
	v1467 = v1444 + v1428&int32(1023)<<(uint(int32(2))%32)
	goto L353
L355:
	;
	goto L356
L356:
	;
	v1450 = int32(1023)
	v1456 = v1396 - int32(base.Ui32(v1450-v1428)>>(uint(int32(8))%32))&int32(16777212)
	v1457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1456)), 0, 4)))
	v1465 = v1456
	v1466 = v1457
	v1467 = v1457 + (v1428-int32(1024))&v1450<<(uint(int32(2))%32)
	goto L353
L357:
	;
	v1475 = v1467
	v1476 = v1465
	v1477 = v1466
	v1479 = v1433
	goto L349
L358:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 88, 8))) = v1497
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 24, 8))) = v1497
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 16, 8))) = v1495
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 80, 8))) = v1495
	v1543 = int64(32)
	v1545 = base.I64_extend_i32_u(v1535) | base.I64_extend_i32_u(v1536)<<(uint(v1543)%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 48, 8))) = v1545
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 8, 8))) = v1545
	v1549 = v1386 - int32(-64)
	v1555 = v1386 + int32(8)
	v1565 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386+int32(16))), 0, 8)))
	v1567 = int64(base.Ui64(v1565) >> (uint(v1543) % 64))
	v1568 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386+int32(24))), 0, 8)))
	v1570 = int64(base.Ui64(v1568) >> (uint(v1543) % 64))
	v1571 = base.I32_wrap_i64(v1568)
	v1572 = base.I32_wrap_i64(v1565)
	if v1571 == v1572 {
		goto L364
	} else {
		goto L365
	}
L359:
	;
	v1507 = v1503 + int32(1)
	v1512 = v1493 + int32(base.Ui32(v1507)>>(uint(int32(8))%32))&int32(16777212)
	v1513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1512)), 0, 4)))
	v1535 = v1512
	v1536 = v1513 + v1507&int32(1023)<<(uint(int32(2))%32)
	goto L358
L360:
	;
	goto L361
L361:
	;
	v1525 = v1493 - int32(base.Ui32(int32(1022)-v1503)>>(uint(int32(8))%32))&int32(16777212)
	v1526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1525)), 0, 4)))
	v1527 = int32(1023)
	v1535 = v1525
	v1536 = v1526 + (v1503-v1527)&v1527<<(uint(int32(2))%32)
	goto L358
L362:
	;
	v1870 = int32(18741508)
	v1872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741508, 0, 4)))
	v1873 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741508, 0, 4))) = v1872 - v1873
	v1876 = int32(18741504)
	v1878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741504, 0, 4)))
	v1880 = v1878 + v1873
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741504, 0, 4))) = v1880
	v1883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741492, 0, 4)))
	if base.Ui32(v1880) < base.Ui32(int32(2048)) {
		v2380 = v1883
		v2382 = v1880
		v2384 = v1494
		v2389 = v1500
		goto L340
	} else {
		goto L434
	}
L363:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 8, 8))) = v1860
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 0, 8))) = v1565
	goto L362
L364:
	;
	v1574 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1555)), 0, 8)))
	if v1567 == v1570 {
		v1860 = v1574
		goto L363
	} else {
		goto L367
	}
L365:
	;
	goto L366
L366:
	;
	v1633 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1555)), 0, 8)))
	v1634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1572)), 0, 4)))
	v1635 = base.I32_wrap_i64(v1567)
	if v1634 != v1635 {
		goto L382
	} else {
		goto L383
	}
L367:
	;
	v1576 = base.I32_wrap_i64(v1570)
	v1581 = base.I32_wrap_i64(v1574)
	v1582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1581)), 0, 4)))
	v1584 = v1582
	v1585 = base.I32_wrap_i64(v1567)
	v1586 = base.I32_wrap_i64(int64(base.Ui64(v1574) >> (uint(int64(32)) % 64)))
	v1587 = v1581
	goto L368
L368:
	;
	v1597 = int32(2)
	v1598 = (v1585 - v1576) >> (uint(v1597) % 32)
	v1601 = (v1586 - v1584) >> (uint(v1597) % 32)
	if v1598 < v1601 {
		goto L370
	} else {
		goto L371
	}
L370:
	;
	v1603 = v1598
	goto L372
L371:
	;
	v1603 = v1601
	goto L372
L372:
	;
	v1605 = v1603 << (uint(int32(2)) % 32)
	v1606 = v1586 - v1605
	v1607 = v1585 - v1605
	if v1605 == int32(0) {
		goto L373
	} else {
		goto L374
	}
L373:
	;
	if v1607 == v1576 {
		goto L376
	} else {
		goto L377
	}
L374:
	;
	if v1605 == int32(0) {
		goto L373
	} else {
		goto L375
	}
L375:
	;
	base.MemoryCopy(m, v1606, v1607, v1605)
	goto L373
L376:
	;
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1587)), 0, 4)))
	if v1614+int32(4096) == v1606 {
		goto L379
	} else {
		goto L380
	}
L377:
	;
	v1629 = v1587 - int32(4)
	v1630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1629)), 0, 4)))
	v1584 = v1630
	v1585 = v1607
	v1586 = v1630 + int32(4096)
	v1587 = v1629
	goto L368
L379:
	;
	v1619 = v1587 + int32(4)
	v1620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1619)), 0, 4)))
	v1621 = v1620
	v1622 = v1619
	goto L381
L380:
	;
	v1621 = v1606
	v1622 = v1587
	goto L381
L381:
	;
	v1860 = base.I64_extend_i32_u(v1622) | base.I64_extend_i32_u(v1621)<<(uint(int64(32))%64)
	goto L363
L382:
	;
	v1640 = base.I32_wrap_i64(v1633)
	v1641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1640)), 0, 4)))
	v1643 = v1641
	v1644 = v1635
	v1645 = base.I32_wrap_i64(int64(base.Ui64(v1633) >> (uint(int64(32)) % 64)))
	v1646 = v1640
	goto L385
L383:
	;
	v1697 = v1633
	goto L384
L384:
	;
	v1706 = v1572 - int32(4)
	if v1571 != v1706 {
		goto L399
	} else {
		goto L400
	}
L385:
	;
	v1656 = int32(2)
	v1657 = (v1644 - v1634) >> (uint(v1656) % 32)
	v1660 = (v1645 - v1643) >> (uint(v1656) % 32)
	if v1657 < v1660 {
		goto L387
	} else {
		goto L388
	}
L386:
	;
	v1697 = base.I64_extend_i32_u(v1681) | base.I64_extend_i32_u(v1680)<<(uint(int64(32))%64)
	goto L384
L387:
	;
	v1662 = v1657
	goto L389
L388:
	;
	v1662 = v1660
	goto L389
L389:
	;
	v1664 = v1662 << (uint(int32(2)) % 32)
	v1665 = v1645 - v1664
	v1666 = v1644 - v1664
	if v1664 == int32(0) {
		goto L390
	} else {
		goto L391
	}
L390:
	;
	if v1666 == v1634 {
		goto L393
	} else {
		goto L394
	}
L391:
	;
	if v1664 == int32(0) {
		goto L390
	} else {
		goto L392
	}
L392:
	;
	base.MemoryCopy(m, v1665, v1666, v1664)
	goto L390
L393:
	;
	v1673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1646)), 0, 4)))
	if v1673+int32(4096) == v1665 {
		goto L396
	} else {
		goto L397
	}
L394:
	;
	v1688 = v1646 - int32(4)
	v1689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688)), 0, 4)))
	v1643 = v1689
	v1644 = v1666
	v1645 = v1689 + int32(4096)
	v1646 = v1688
	goto L385
L395:
	;
	goto L386
L396:
	;
	v1678 = v1646 + int32(4)
	v1679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1678)), 0, 4)))
	v1680 = v1679
	v1681 = v1678
	goto L398
L397:
	;
	v1680 = v1665
	v1681 = v1646
	goto L398
L398:
	;
	goto L395
L399:
	;
	v1713 = v1697
	v1715 = v1706
	goto L402
L400:
	;
	v1787 = v1697
	v1789 = v1706
	goto L401
L401:
	;
	v1795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1789)), 0, 4)))
	v1797 = v1795 + int32(4096)
	v1798 = base.I32_wrap_i64(v1570)
	if v1797 == v1798 {
		v1860 = v1787
		goto L363
	} else {
		goto L419
	}
L402:
	;
	v1721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1715)), 0, 4)))
	v1727 = base.I32_wrap_i64(v1713)
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 0, 4)))
	v1730 = v1728
	v1731 = v1721 + int32(4096)
	v1732 = base.I32_wrap_i64(int64(base.Ui64(v1713) >> (uint(int64(32)) % 64)))
	v1733 = v1727
	goto L404
L403:
	;
	v1787 = v1773
	v1789 = v1775
	goto L401
L404:
	;
	v1743 = int32(2)
	v1744 = (v1731 - v1721) >> (uint(v1743) % 32)
	v1747 = (v1732 - v1730) >> (uint(v1743) % 32)
	if v1744 < v1747 {
		goto L406
	} else {
		goto L407
	}
L405:
	;
	goto L403
L406:
	;
	v1749 = v1744
	goto L408
L407:
	;
	v1749 = v1747
	goto L408
L408:
	;
	v1751 = v1749 << (uint(int32(2)) % 32)
	v1752 = v1732 - v1751
	v1753 = v1731 - v1751
	if v1751 == int32(0) {
		goto L409
	} else {
		goto L410
	}
L409:
	;
	if v1753 == v1721 {
		goto L412
	} else {
		goto L413
	}
L410:
	;
	if v1751 == int32(0) {
		goto L409
	} else {
		goto L411
	}
L411:
	;
	base.MemoryCopy(m, v1752, v1753, v1751)
	goto L409
L412:
	;
	v1760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 0, 4)))
	if v1760+int32(4096) == v1752 {
		goto L415
	} else {
		goto L416
	}
L413:
	;
	v1778 = v1733 - int32(4)
	v1779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1778)), 0, 4)))
	v1730 = v1779
	v1731 = v1753
	v1732 = v1779 + int32(4096)
	v1733 = v1778
	goto L404
L414:
	;
	goto L405
L415:
	;
	v1765 = v1733 + int32(4)
	v1766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1765)), 0, 4)))
	v1767 = v1766
	v1768 = v1765
	goto L417
L416:
	;
	v1767 = v1752
	v1768 = v1733
	goto L417
L417:
	;
	v1773 = base.I64_extend_i32_u(v1768) | base.I64_extend_i32_u(v1767)<<(uint(int64(32))%64)
	v1775 = v1715 - int32(4)
	if v1775 != v1571 {
		v1713 = v1773
		v1715 = v1775
		goto L402
	} else {
		goto L418
	}
L418:
	;
	goto L414
L419:
	;
	v1803 = base.I32_wrap_i64(v1787)
	v1804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1803)), 0, 4)))
	v1806 = v1804
	v1807 = v1797
	v1808 = base.I32_wrap_i64(int64(base.Ui64(v1787) >> (uint(int64(32)) % 64)))
	v1809 = v1803
	goto L420
L420:
	;
	v1819 = int32(2)
	v1820 = (v1807 - v1798) >> (uint(v1819) % 32)
	v1823 = (v1808 - v1806) >> (uint(v1819) % 32)
	if v1820 < v1823 {
		goto L422
	} else {
		goto L423
	}
L421:
	;
	v1860 = base.I64_extend_i32_u(v1844) | base.I64_extend_i32_u(v1843)<<(uint(int64(32))%64)
	goto L363
L422:
	;
	v1825 = v1820
	goto L424
L423:
	;
	v1825 = v1823
	goto L424
L424:
	;
	v1827 = v1825 << (uint(int32(2)) % 32)
	v1828 = v1808 - v1827
	v1829 = v1807 - v1827
	if v1827 == int32(0) {
		goto L425
	} else {
		goto L426
	}
L425:
	;
	if v1829 == v1798 {
		goto L428
	} else {
		goto L429
	}
L426:
	;
	if v1827 == int32(0) {
		goto L425
	} else {
		goto L427
	}
L427:
	;
	base.MemoryCopy(m, v1828, v1829, v1827)
	goto L425
L428:
	;
	v1836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 0, 4)))
	if v1836+int32(4096) == v1828 {
		goto L431
	} else {
		goto L432
	}
L429:
	;
	v1851 = v1809 - int32(4)
	v1852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1851)), 0, 4)))
	v1806 = v1852
	v1807 = v1829
	v1808 = v1852 + int32(4096)
	v1809 = v1851
	goto L420
L430:
	;
	goto L421
L431:
	;
	v1841 = v1809 + int32(4)
	v1842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 0, 4)))
	v1843 = v1842
	v1844 = v1841
	goto L433
L432:
	;
	v1843 = v1828
	v1844 = v1809
	goto L433
L433:
	;
	goto L430
L434:
	;
	v1886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1883)), 0, 4)))
	if v1886 == int32(0) {
		goto L436
	} else {
		goto L437
	}
L435:
	;
	v1899 = int32(18741492)
	v1901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741492, 0, 4)))
	v1903 = v1901 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741492, 0, 4))) = v1903
	v1905 = int32(18741504)
	v1907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741504, 0, 4)))
	v1909 = v1907 - int32(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741504, 0, 4))) = v1909
	v2380 = v1903
	v2382 = v1909
	v2384 = v1494
	v2389 = v1500
	goto L340
L436:
	;
	F_dlfree(m, v1886)
	mBase = m.M
	goto L435
L437:
	;
	v1890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1890 == int32(0) {
		goto L436
	} else {
		goto L438
	}
L438:
	;
	v1894 = F_malloc_usable_size(m, v1886)
	mBase = m.M
	v1897 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1894))
	goto L436
L439:
	;
	v1952 = v1391 + v1469
	v1957 = v1389 + int32(base.Ui32(v1952)>>(uint(int32(8))%32))&int32(16777212)
	if v1401 == v1389 {
		goto L443
	} else {
		goto L444
	}
L440:
	;
	v1921 = v1917 + int32(1)
	v1926 = v1465 + int32(base.Ui32(v1921)>>(uint(int32(8))%32))&int32(16777212)
	v1927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1926)), 0, 4)))
	v1949 = v1926
	v1950 = v1927 + v1921&int32(1023)<<(uint(int32(2))%32)
	goto L439
L441:
	;
	goto L442
L442:
	;
	v1939 = v1465 - int32(base.Ui32(int32(1022)-v1917)>>(uint(int32(8))%32))&int32(16777212)
	v1940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1939)), 0, 4)))
	v1941 = int32(1023)
	v1949 = v1939
	v1950 = v1940 + (v1917-v1941)&v1941<<(uint(int32(2))%32)
	goto L439
L443:
	;
	v1966 = int32(0)
	goto L445
L444:
	;
	v1960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 0, 4)))
	v1966 = v1960 + v1952&int32(1023)<<(uint(int32(2))%32)
	goto L445
L445:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 92, 4))) = v1966
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 88, 4))) = v1957
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 80, 8))) = base.I64_extend_i32_u(v1467)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v1465)
	v1972 = int64(32)
	v1974 = base.I64_extend_i32_u(v1949) | base.I64_extend_i32_u(v1950)<<(uint(v1972)%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 64, 8))) = v1974
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 40, 8))) = v1974
	v1977 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 32, 8))) = v1977
	v1984 = v1386 + int32(80)
	v1996 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386+int32(32))), 0, 8)))
	v1998 = int64(base.Ui64(v1996) >> (uint(v1972) % 64))
	v1999 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386+int32(40))), 0, 8)))
	v2001 = int64(base.Ui64(v1999) >> (uint(v1972) % 64))
	v2002 = base.I32_wrap_i64(v1999)
	v2003 = base.I32_wrap_i64(v1996)
	if v2002 == v2003 {
		goto L448
	} else {
		goto L449
	}
L446:
	;
	v2327 = int32(18741508)
	v2329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741508, 0, 4)))
	v2330 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741508, 0, 4))) = v2329 - v2330
	v2334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741496, 0, 4)))
	v2336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741492, 0, 4)))
	if v2336 != v2334 {
		goto L518
	} else {
		goto L519
	}
L447:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 0, 8))) = v2303
	goto L446
L448:
	;
	v2005 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 0, 8)))
	if v1998 == v2001 {
		v2303 = v2005
		goto L447
	} else {
		goto L451
	}
L449:
	;
	goto L450
L450:
	;
	v2066 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 0, 8)))
	v2067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2002)), 0, 4)))
	v2069 = v2067 + int32(4096)
	v2070 = base.I32_wrap_i64(v2001)
	if v2069 != v2070 {
		goto L466
	} else {
		goto L467
	}
L451:
	;
	v2007 = base.I32_wrap_i64(v1998)
	v2012 = base.I32_wrap_i64(v2005)
	v2013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2012)), 0, 4)))
	v2014 = v2013
	v2015 = base.I32_wrap_i64(v2001)
	v2017 = v2012
	v2018 = base.I32_wrap_i64(int64(base.Ui64(v2005) >> (uint(int64(32)) % 64)))
	goto L452
L452:
	;
	v2029 = int32(2)
	v2030 = (v2007 - v2015) >> (uint(v2029) % 32)
	v2035 = (v2014 - v2018 + int32(4096)) >> (uint(v2029) % 32)
	if v2030 < v2035 {
		goto L454
	} else {
		goto L455
	}
L454:
	;
	v2037 = v2030
	goto L456
L455:
	;
	v2037 = v2035
	goto L456
L456:
	;
	v2039 = v2037 << (uint(int32(2)) % 32)
	v2040 = v2015 + v2039
	if v2037 == int32(0) {
		goto L457
	} else {
		goto L458
	}
L457:
	;
	if v2040 == v2007 {
		goto L460
	} else {
		goto L461
	}
L458:
	;
	if v2039 == int32(0) {
		goto L457
	} else {
		goto L459
	}
L459:
	;
	base.MemoryCopy(m, v2018, v2015, v2039)
	goto L457
L460:
	;
	v2047 = v2018 + v2039
	v2048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2017)), 0, 4)))
	if v2047 == v2048+int32(4096) {
		goto L463
	} else {
		goto L464
	}
L461:
	;
	v2064 = v2017 + int32(4)
	v2065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2064)), 0, 4)))
	v2014 = v2065
	v2015 = v2040
	v2017 = v2064
	v2018 = v2065
	goto L452
L463:
	;
	v2053 = v2017 + int32(4)
	v2054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2053)), 0, 4)))
	v2055 = v2054
	v2056 = v2053
	goto L465
L464:
	;
	v2055 = v2047
	v2056 = v2017
	goto L465
L465:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 0, 8))) = base.I64_extend_i32_u(v2056) | base.I64_extend_i32_u(v2055)<<(uint(int64(32))%64)
	goto L446
L466:
	;
	v2075 = base.I32_wrap_i64(v2066)
	v2076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2075)), 0, 4)))
	v2077 = v2076
	v2078 = v2070
	v2080 = v2075
	v2081 = base.I32_wrap_i64(int64(base.Ui64(v2066) >> (uint(int64(32)) % 64)))
	goto L469
L467:
	;
	v2133 = v2066
	goto L468
L468:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 0, 8))) = v2133
	v2144 = v2002 + int32(4)
	if v2003 != v2144 {
		goto L483
	} else {
		goto L484
	}
L469:
	;
	v2092 = int32(2)
	v2093 = (v2069 - v2078) >> (uint(v2092) % 32)
	v2098 = (v2077 - v2081 + int32(4096)) >> (uint(v2092) % 32)
	if v2093 < v2098 {
		goto L471
	} else {
		goto L472
	}
L470:
	;
	v2133 = base.I64_extend_i32_u(v2119) | base.I64_extend_i32_u(v2118)<<(uint(int64(32))%64)
	goto L468
L471:
	;
	v2100 = v2093
	goto L473
L472:
	;
	v2100 = v2098
	goto L473
L473:
	;
	v2102 = v2100 << (uint(int32(2)) % 32)
	v2103 = v2078 + v2102
	if v2100 == int32(0) {
		goto L474
	} else {
		goto L475
	}
L474:
	;
	if v2103 == v2069 {
		goto L477
	} else {
		goto L478
	}
L475:
	;
	if v2102 == int32(0) {
		goto L474
	} else {
		goto L476
	}
L476:
	;
	base.MemoryCopy(m, v2081, v2078, v2102)
	goto L474
L477:
	;
	v2110 = v2081 + v2102
	v2111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 0, 4)))
	if v2110 == v2111+int32(4096) {
		goto L480
	} else {
		goto L481
	}
L478:
	;
	v2126 = v2080 + int32(4)
	v2127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2126)), 0, 4)))
	v2077 = v2127
	v2078 = v2103
	v2080 = v2126
	v2081 = v2127
	goto L469
L479:
	;
	goto L470
L480:
	;
	v2116 = v2080 + int32(4)
	v2117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2116)), 0, 4)))
	v2118 = v2117
	v2119 = v2116
	goto L482
L481:
	;
	v2118 = v2110
	v2119 = v2080
	goto L482
L482:
	;
	goto L479
L483:
	;
	v2151 = v2133
	v2155 = v2144
	goto L486
L484:
	;
	v2230 = v2133
	v2234 = v2144
	goto L485
L485:
	;
	v2239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2234)), 0, 4)))
	v2240 = base.I32_wrap_i64(v1998)
	if v2239 == v2240 {
		v2303 = v2230
		goto L447
	} else {
		goto L503
	}
L486:
	;
	v2163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2155)), 0, 4)))
	v2164 = base.I32_wrap_i64(v2151)
	v2165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2164)), 0, 4)))
	v2167 = v2165
	v2168 = int32(0)
	v2170 = v2164
	v2171 = base.I32_wrap_i64(int64(base.Ui64(v2151) >> (uint(int64(32)) % 64)))
	goto L488
L487:
	;
	v2230 = v2217
	v2234 = v2220
	goto L485
L488:
	;
	v2181 = int32(4096)
	v2183 = int32(2)
	v2184 = (v2181 - v2168) >> (uint(v2183) % 32)
	v2189 = (v2167 - v2171 + v2181) >> (uint(v2183) % 32)
	if v2184 < v2189 {
		goto L490
	} else {
		goto L491
	}
L489:
	;
	goto L487
L490:
	;
	v2191 = v2184
	goto L492
L491:
	;
	v2191 = v2189
	goto L492
L492:
	;
	v2193 = v2191 << (uint(int32(2)) % 32)
	v2194 = v2193 + v2168
	if v2191 == int32(0) {
		goto L493
	} else {
		goto L494
	}
L493:
	;
	if v2194 == int32(4096) {
		goto L496
	} else {
		goto L497
	}
L494:
	;
	if v2193 == int32(0) {
		goto L493
	} else {
		goto L495
	}
L495:
	;
	base.MemoryCopy(m, v2171, v2168+v2163, v2193)
	goto L493
L496:
	;
	v2203 = v2171 + v2193
	v2204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2170)), 0, 4)))
	if v2203 == v2204+int32(4096) {
		goto L499
	} else {
		goto L500
	}
L497:
	;
	v2223 = v2170 + int32(4)
	v2224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2223)), 0, 4)))
	v2167 = v2224
	v2168 = v2194
	v2170 = v2223
	v2171 = v2224
	goto L488
L498:
	;
	goto L489
L499:
	;
	v2209 = v2170 + int32(4)
	v2210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2209)), 0, 4)))
	v2211 = v2210
	v2212 = v2209
	goto L501
L500:
	;
	v2211 = v2203
	v2212 = v2170
	goto L501
L501:
	;
	v2217 = base.I64_extend_i32_u(v2212) | base.I64_extend_i32_u(v2211)<<(uint(int64(32))%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 0, 8))) = v2217
	v2220 = v2155 + int32(4)
	if v2220 != v2003 {
		v2151 = v2217
		v2155 = v2220
		goto L486
	} else {
		goto L502
	}
L502:
	;
	goto L498
L503:
	;
	v2245 = base.I32_wrap_i64(v2230)
	v2246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2245)), 0, 4)))
	v2247 = v2246
	v2248 = v2239
	v2250 = v2245
	v2251 = base.I32_wrap_i64(int64(base.Ui64(v2230) >> (uint(int64(32)) % 64)))
	goto L504
L504:
	;
	v2262 = int32(2)
	v2263 = (v2240 - v2248) >> (uint(v2262) % 32)
	v2268 = (v2247 - v2251 + int32(4096)) >> (uint(v2262) % 32)
	if v2263 < v2268 {
		goto L506
	} else {
		goto L507
	}
L505:
	;
	v2303 = base.I64_extend_i32_u(v2289) | base.I64_extend_i32_u(v2288)<<(uint(int64(32))%64)
	goto L447
L506:
	;
	v2270 = v2263
	goto L508
L507:
	;
	v2270 = v2268
	goto L508
L508:
	;
	v2272 = v2270 << (uint(int32(2)) % 32)
	v2273 = v2248 + v2272
	if v2270 == int32(0) {
		goto L509
	} else {
		goto L510
	}
L509:
	;
	if v2273 == v2240 {
		goto L512
	} else {
		goto L513
	}
L510:
	;
	if v2272 == int32(0) {
		goto L509
	} else {
		goto L511
	}
L511:
	;
	base.MemoryCopy(m, v2251, v2248, v2272)
	goto L509
L512:
	;
	v2280 = v2251 + v2272
	v2281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2250)), 0, 4)))
	if v2280 == v2281+int32(4096) {
		goto L515
	} else {
		goto L516
	}
L513:
	;
	v2296 = v2250 + int32(4)
	v2297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2296)), 0, 4)))
	v2247 = v2297
	v2248 = v2273
	v2250 = v2296
	v2251 = v2297
	goto L504
L514:
	;
	goto L505
L515:
	;
	v2286 = v2250 + int32(4)
	v2287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2286)), 0, 4)))
	v2288 = v2287
	v2289 = v2286
	goto L517
L516:
	;
	v2288 = v2280
	v2289 = v2250
	goto L517
L517:
	;
	goto L514
L518:
	;
	v2344 = (v2334-v2336)<<(uint(int32(8))%32) - v2330
	goto L520
L519:
	;
	v2344 = int32(0)
	goto L520
L520:
	;
	v2346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741504, 0, 4)))
	if base.Ui32(int32(2048)) <= base.Ui32(v2344-(v2329+v2346)+int32(1)) {
		goto L521
	} else {
		goto L522
	}
L521:
	;
	v2355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2334-int32(4))), 0, 4)))
	if v2355 == int32(0) {
		goto L525
	} else {
		goto L526
	}
L522:
	;
	v2378 = v2336
	v2379 = v2346
	goto L523
L523:
	;
	v2380 = v2378
	v2382 = v2379
	v2384 = v1433
	v2389 = int32(0)
	goto L340
L524:
	;
	v2368 = int32(18741496)
	v2370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741496, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741496, 0, 4))) = v2370 - int32(4)
	v2375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741504, 0, 4)))
	v2377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741492, 0, 4)))
	v2378 = v2377
	v2379 = v2375
	goto L523
L525:
	;
	F_dlfree(m, v2355)
	mBase = m.M
	goto L524
L526:
	;
	v2359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2359 == int32(0) {
		goto L525
	} else {
		goto L527
	}
L527:
	;
	v2363 = F_malloc_usable_size(m, v2355)
	mBase = m.M
	v2366 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2363))
	goto L525
L528:
	;
	v2410 = int64(0)
	goto L530
L529:
	;
	v2401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2395)), 0, 4)))
	v2410 = base.I64_extend_i32_u(v2401+v2382&int32(1023)<<(uint(int32(2))%32)) << (uint(int64(32)) % 64)
	goto L530
L530:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 0, 8))) = base.I64_extend_i32_u(v2395) | v2410
	if v2389 == int32(0) {
		goto L531
	} else {
		goto L532
	}
L531:
	;
	v2418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2395)), 0, 4)))
	v2422 = (base.I32_wrap_i64(int64(base.Ui64(v2410)>>(uint(int64(32))%64)))-v2418)>>(uint(int32(2))%32) + v2384
	if int32(0) < v2422 {
		goto L535
	} else {
		goto L536
	}
L532:
	;
	goto L533
L533:
	;
	m.G0 = v1386 + int32(96)
	v2464 = v1377
	goto L280
L534:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 4, 4))) = v2452
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 0, 4))) = v2451
	goto L533
L535:
	;
	v2429 = v2395 + int32(base.Ui32(v2422)>>(uint(int32(8))%32))&int32(16777212)
	v2430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2429)), 0, 4)))
	v2451 = v2429
	v2452 = v2430 + v2422&int32(1023)<<(uint(int32(2))%32)
	goto L534
L536:
	;
	goto L537
L537:
	;
	v2436 = int32(1023)
	v2442 = v2395 - int32(base.Ui32(v2436-v2422)>>(uint(int32(8))%32))&int32(16777212)
	v2443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2442)), 0, 4)))
	v2451 = v2442
	v2452 = v2443 + (v2422-int32(1024))&v2436<<(uint(int32(2))%32)
	goto L534
L538:
	;
	v2477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 4)))
	v2478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2477)), 32, 4)))
	v2479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 8, 4))) = v2479
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 4, 4))) = v1155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 0, 4))) = v2478
	F__Z21sql_print_informationPKcz(m, int32(8839903), v1160)
	mBase = m.M
	v2485 = m.ExcPending
	if v2485 != 0 {
		goto L270
	} else {
		goto L541
	}
L539:
	;
	goto L540
L540:
	;
	m.G0 = v1160 + int32(48)
	goto L267
L541:
	;
	goto L540
L542:
	;
	v2499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196)), 4, 4)))
	v2502 = v2499
	v2503 = v1196 + int32(4)
	goto L544
L543:
	;
	v2502 = v2494
	v2503 = v1196
	goto L544
L544:
	;
	v2505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741496, 0, 4)))
	v2507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741492, 0, 4)))
	v1194 = v2502
	v1196 = v2503
	v1198 = v2507
	v1199 = v2505
	goto L277
L545:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L546:
	;
	goto L264
L547:
	;
	if v2553 == int32(0) {
		goto L262
	} else {
		goto L548
	}
L548:
	;
	v2769 = v1124
	goto L261
L549:
	;
	v2584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 4, 4)))
	v2585 = F__Z9ut_strerr7dberr_t(m, v1124)
	mBase = m.M
	v2586 = m.ExcPending
	if v2586 != 0 {
		v2854 = v1126
		goto L17
	} else {
		goto L550
	}
L550:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 24, 4))) = v2585
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 20, 4))) = v2584
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 16, 4))) = uint32(v36)
	F__Z15sql_print_errorPKcz(m, int32(8517445), v1126+int32(16))
	mBase = m.M
	v2594 = m.ExcPending
	if v2594 != 0 {
		v2854 = v1126
		goto L17
	} else {
		goto L551
	}
L551:
	;
	v2597 = base.AtomicLoad32_16u(m, v1120, int32(178))
	v2599 = v2597 & int32(7)
	if v2599 != 0 {
		goto L552
	} else {
		goto L553
	}
L552:
	;
	v2602 = int32(512) << (uint(v2599) % 32)
	goto L554
L553:
	;
	v2602 = int32(0)
	goto L554
L554:
	;
	v2603 = m.G0
	v2605 = v2603 - int32(96)
	m.G0 = v2605
	v2608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v2602 != 0 {
		goto L555
	} else {
		goto L556
	}
L555:
	;
	v2609 = v2602
	goto L557
L556:
	;
	v2609 = v2608
	goto L557
L557:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2605)), 16, 4))) = v2609
	goto L558
L558:
	;
	F__Z21sql_print_informationPKcz(m, int32(8809065), v2605+int32(16))
	mBase = m.M
	v2615 = m.ExcPending
	if v2615 != 0 {
		goto L560
	} else {
		goto L561
	}
L559:
	;
	m.G0 = v2605 + int32(96)
	v2742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 4)))
	v2743 = F__ZNK11fil_space_t13set_corruptedEv(m, v2742)
	mBase = m.M
	v2744 = m.ExcPending
	if v2744 != 0 {
		v2854 = v1126
		goto L17
	} else {
		goto L577
	}
L560:
	;
	m.ExcPending = 0
	m.G0 = v2605
	F__ZSt9terminatev(m)
	mBase = m.M
	v2738 = m.ExcPending
	if v2738 != 0 {
		v2854 = v1126
		goto L17
	} else {
		goto L576
	}
L561:
	;
	v2625 = v31
	goto L562
L562:
	;
	v2645 = int32(0)
	v2650 = v2625
	goto L564
L563:
	;
	F__Z21sql_print_informationPKcz(m, int32(8539302), int32(0))
	mBase = m.M
	v2708 = m.ExcPending
	if v2708 != 0 {
		goto L560
	} else {
		goto L575
	}
L564:
	;
	v2668 = v2605 + int32(32) + v2645
	v2671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2650)), 0, 1))))
	if base.Ui32(v2671) < base.Ui32(int32(160)) {
		goto L566
	} else {
		goto L567
	}
L565:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2605)), 0, 4))) = int32(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2605)), 4, 4))) = v2605 + int32(32)
	F__Z21sql_print_informationPKcz(m, int32(8505372), v2605)
	mBase = m.M
	v2703 = m.ExcPending
	if v2703 != 0 {
		goto L560
	} else {
		goto L573
	}
L566:
	;
	v2674 = int32(48)
	goto L568
L567:
	;
	v2674 = int32(87)
	goto L568
L568:
	;
	v2677 = v2674 + int32(base.Ui32(v2671)>>(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2668)), 0, 1))) = uint8(v2677)
	v2684 = v2671 & int32(15)
	if base.Ui32(v2684) < base.Ui32(int32(10)) {
		goto L569
	} else {
		goto L570
	}
L569:
	;
	v2687 = int32(48)
	goto L571
L570:
	;
	v2687 = int32(87)
	goto L571
L571:
	;
	v2688 = v2687 + v2684
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2668+int32(1))), 0, 1))) = uint8(v2688)
	v2691 = v2650 + int32(1)
	v2693 = v2645 + int32(2)
	if v2693 != int32(64) {
		v2645 = v2693
		v2650 = v2691
		goto L564
	} else {
		goto L572
	}
L572:
	;
	goto L565
L573:
	;
	if v2609+v31 != v2691 {
		v2625 = v2691
		goto L562
	} else {
		goto L574
	}
L574:
	;
	goto L563
L575:
	;
	goto L559
L576:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L577:
	;
	if v2743 == int32(0) {
		goto L578
	} else {
		goto L579
	}
L578:
	;
	v2769 = v1124
	goto L261
L579:
	;
	goto L580
L580:
	;
	v2747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 4)))
	v2748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2747)), 32, 4)))
	switch v2748 + int32(2) {
	case 0, 2:
		v2769 = v1124
		goto L261
	default:
		goto L581
	}
L581:
	;
	v2752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4)))
	if base.Ui32(v2748) <= base.Ui32(v2752-int32(1)) {
		goto L582
	} else {
		goto L583
	}
L582:
	;
	v2761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756532, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 0, 4))) = v2761
	F__Z21sql_print_informationPKcz(m, int32(8517755), v1126)
	mBase = m.M
	v2765 = m.ExcPending
	if v2765 != 0 {
		v2854 = v1126
		goto L17
	} else {
		goto L585
	}
L583:
	;
	v2757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4)))
	if base.Ui32(v2757+v2752) <= base.Ui32(v2748) {
		goto L582
	} else {
		goto L584
	}
L584:
	;
	v2769 = v1124
	goto L261
L585:
	;
	v2769 = v1124
	goto L261
L586:
	;
	v3006 = v2769
	v3009 = v1126
	goto L13
L587:
	;
	v2818 = v2793
	v2824 = v2799
	goto L19
L588:
	;
	goto L16
L589:
	;
	return int32(0)
L590:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L591:
	;
	v3006 = int32(106)
	v3009 = v2799
	goto L13
L592:
	;
	v2914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2881)), 172, 4)))
	v2915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2881)), 168, 4)))
	if v2914 != 0 {
		goto L609
	} else {
		goto L610
	}
L593:
	;
	goto L594
L594:
	;
	v2982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2881)), 160, 4)))
	v2984 = v2982 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2881)), 160, 4))) = v2984
	if v2984 != 0 {
		goto L653
	} else {
		goto L654
	}
L595:
	;
	goto L594
L596:
	;
	v2974 = v2970*int32(96) + int32(27550640)
	v2975 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2974)), 24, 8)))
	v2977 = v2975 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2974)), 24, 8))) = v2977
	v2979 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2974)), 32, 8)))
	if v2979 <= v2975 {
		goto L650
	} else {
		goto L651
	}
L597:
	;
	goto L647
L598:
	;
	goto L644
L599:
	;
	goto L641
L600:
	;
	goto L638
L601:
	;
	goto L635
L602:
	;
	goto L632
L603:
	;
	goto L629
L604:
	;
	goto L626
L605:
	;
	goto L623
L606:
	;
	goto L620
L607:
	;
	goto L613
L608:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v2924-int32(17854)) {
		goto L597
	} else {
		goto L612
	}
L609:
	;
	v2916 = v2914
	goto L611
L610:
	;
	v2916 = v2915
	goto L611
L611:
	;
	v2917 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2916)), 24, 2))))
	v2918 = int32(8)
	v2924 = (v2917<<(uint(v2918)%32) | int32(base.Ui32(v2917)>>(uint(v2918)%32))) & int32(65535)
	switch v2924 - int32(2) {
	case 0:
		goto L606
	case 1:
		goto L605
	case 2, 3, 11, 12, 13, 14, 15:
		goto L597
	case 4:
		goto L604
	case 5:
		goto L603
	case 6:
		goto L602
	case 7:
		goto L601
	case 8:
		goto L600
	case 9:
		goto L599
	case 10:
		goto L598
	case 16:
		goto L607
	default:
		goto L608
	}
L612:
	;
	goto L607
L613:
	;
	goto L615
L615:
	;
	v2934 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2916)), 64, 2))))
	if v2934 == int32(0) {
		v2970 = int32(81)
		goto L596
	} else {
		goto L616
	}
L616:
	;
	goto L617
L617:
	;
	goto L619
L619:
	;
	v2970 = int32(82)
	goto L596
L620:
	;
	goto L622
L622:
	;
	v2970 = int32(83)
	goto L596
L623:
	;
	goto L625
L625:
	;
	v2970 = int32(84)
	goto L596
L626:
	;
	goto L628
L628:
	;
	v2970 = int32(85)
	goto L596
L629:
	;
	goto L631
L631:
	;
	v2970 = int32(86)
	goto L596
L632:
	;
	goto L634
L634:
	;
	v2970 = int32(87)
	goto L596
L635:
	;
	goto L637
L637:
	;
	v2970 = int32(88)
	goto L596
L638:
	;
	goto L640
L640:
	;
	v2970 = int32(89)
	goto L596
L641:
	;
	goto L643
L643:
	;
	v2970 = int32(90)
	goto L596
L644:
	;
	goto L646
L646:
	;
	v2970 = int32(91)
	goto L596
L647:
	;
	goto L649
L649:
	;
	v2970 = int32(92)
	goto L596
L650:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2974)), 32, 8))) = v2977
	goto L652
L651:
	;
	goto L652
L652:
	;
	goto L595
L653:
	;
	v3006 = int32(0)
	v3009 = v2887
	goto L13
L654:
	;
	goto L655
L655:
	;
	v2987 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v2881, int32(164), 4))), uint32(v2987))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v2881, int32(156), 4))), uint32(v2987))
	v2994 = int32(3)
	v2996 = base.AtomicRmwSub32(m, v2881, int32(32), v2994)
	if v2996 == v2994 {
		v3006 = v2987
		v3009 = v2887
		goto L13
	} else {
		goto L656
	}
L656:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v2881+int32(32))
	mBase = m.M
	v3002 = m.ExcPending
	if v3002 != 0 {
		goto L589
	} else {
		goto L657
	}
L657:
	;
	v3006 = v2987
	v3009 = v2887
	goto L13
}
func F__ZN10buf_pool_t15page_hash_table6appendERNS_10hash_chainEP10buf_page_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	v5 = l0
	for {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		if v9 != 0 {
			v5 = v9 + int32(8)
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = l1
	return
}
func F__ZN10buf_pool_t23get_oldest_modificationEy(m *base.Module, l0 int64) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int64
	_ = v10
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int64
	_ = v24
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4)))
	if v5 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v24
L2:
	;
	v7 = v5
	goto L5
L3:
	;
	goto L4
L4:
	;
	v24 = l0
	goto L1
L5:
	;
	v10 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v7, int32(16), 8)))))
	if v10 != int64(1) {
		v24 = v10
		goto L1
	} else {
		goto L7
	}
L6:
	;
	goto L4
L7:
	;
	F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m, v7)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int64(0)
L9:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4)))
	if v18 != 0 {
		v7 = v18
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
}
