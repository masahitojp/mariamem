package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z18fts_optimize_tableP12dict_table_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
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
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int64
	_ = v152
	var v157 int64
	_ = v157
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v233 int32
	_ = v233
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v315 int64
	_ = v315
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int64
	_ = v414
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int64
	_ = v452
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v507 int32
	_ = v507
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v786 int32
	_ = v786
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v802 int64
	_ = v802
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v833 int32
	_ = v833
	var v834 int64
	_ = v834
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v848 int64
	_ = v848
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v863 int32
	_ = v863
	var v867 int32
	_ = v867
	var v870 int64
	_ = v870
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v903 int32
	_ = v903
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v927 int32
	_ = v927
	var v928, v928__h uint64
	_, _ = v928, v928__h
	var v937 int32
	_ = v937
	var v940 int32
	_ = v940
	var v943 int32
	_ = v943
	var v945 int32
	_ = v945
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v952 int32
	_ = v952
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v961 int32
	_ = v961
	var v968 int32
	_ = v968
	var v971 int32
	_ = v971
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v992 int32
	_ = v992
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1010 int32
	_ = v1010
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1022 int32
	_ = v1022
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1031 int32
	_ = v1031
	var v1034, v1034__h uint64
	_, _ = v1034, v1034__h
	var v1045 int64
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1051 int32
	_ = v1051
	var v1054 int32
	_ = v1054
	var v1057 int32
	_ = v1057
	var v1060, v1060__h uint64
	_, _ = v1060, v1060__h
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
	var v1081 int32
	_ = v1081
	var v1085 int32
	_ = v1085
	var v1124 int32
	_ = v1124
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1130 int32
	_ = v1130
	var v1132 int32
	_ = v1132
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1137 int32
	_ = v1137
	var v1142 int32
	_ = v1142
	var v1147 int32
	_ = v1147
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1151 int32
	_ = v1151
	var v1154 int32
	_ = v1154
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1169 int32
	_ = v1169
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1225 int32
	_ = v1225
	var v1226 int32
	_ = v1226
	var v1229, v1229__h uint64
	_, _ = v1229, v1229__h
	var v1236 int32
	_ = v1236
	var v1240 int32
	_ = v1240
	var v1243 int32
	_ = v1243
	var v1246 int32
	_ = v1246
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1262 int32
	_ = v1262
	var v1263 int32
	_ = v1263
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1308 int32
	_ = v1308
	var v1309 int64
	_ = v1309
	var v1312 int32
	_ = v1312
	var v1313 int32
	_ = v1313
	var v1317 int32
	_ = v1317
	var v1356 int32
	_ = v1356
	var v1362 int32
	_ = v1362
	var v1363 int32
	_ = v1363
	var v1366 int32
	_ = v1366
	var v1367 int32
	_ = v1367
	var v1368 int32
	_ = v1368
	var v1369 int32
	_ = v1369
	var v1372 int32
	_ = v1372
	var v1373 int32
	_ = v1373
	var v1375 int32
	_ = v1375
	var v1376 int64
	_ = v1376
	var v1380 int32
	_ = v1380
	var v1383 int32
	_ = v1383
	var v1425 int32
	_ = v1425
	var v1431 int32
	_ = v1431
	var v1432 int32
	_ = v1432
	var v1435 int32
	_ = v1435
	var v1436 int32
	_ = v1436
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1441 int32
	_ = v1441
	var v1442 int64
	_ = v1442
	var v1446 int32
	_ = v1446
	var v1449 int32
	_ = v1449
	var v1454 int32
	_ = v1454
	var v1457 int32
	_ = v1457
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1498 int32
	_ = v1498
	var v1504 int32
	_ = v1504
	var v1505 int32
	_ = v1505
	var v1508 int32
	_ = v1508
	var v1509 int32
	_ = v1509
	var v1510 int32
	_ = v1510
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1515 int32
	_ = v1515
	var v1518 int32
	_ = v1518
	var v1524 int32
	_ = v1524
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1567 int32
	_ = v1567
	var v1568 int32
	_ = v1568
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1575 int32
	_ = v1575
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1579 int32
	_ = v1579
	var v1585 int32
	_ = v1585
	var v1589 int32
	_ = v1589
	var v1591 int32
	_ = v1591
	var v1594 int32
	_ = v1594
	var v1596 int32
	_ = v1596
	var v1597 int32
	_ = v1597
	var v1603 int32
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1606 int32
	_ = v1606
	var v1608 int32
	_ = v1608
	var v1611, v1611__h uint64
	_, _ = v1611, v1611__h
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1663 int32
	_ = v1663
	var v1664 int32
	_ = v1664
	var v1667 int32
	_ = v1667
	var v1669 int32
	_ = v1669
	var v1672 int32
	_ = v1672
	var v1673 int32
	_ = v1673
	var v1674 int32
	_ = v1674
	var v1677 int32
	_ = v1677
	var v1678 int32
	_ = v1678
	var v1681 int32
	_ = v1681
	var v1684 int32
	_ = v1684
	var v1685 int32
	_ = v1685
	var v1693 int32
	_ = v1693
	var v1696 int32
	_ = v1696
	var v1697 int32
	_ = v1697
	var v1704 int32
	_ = v1704
	var v1705 int32
	_ = v1705
	var v1706 int32
	_ = v1706
	var v1712 int32
	_ = v1712
	var v1713 int32
	_ = v1713
	var v1715 int32
	_ = v1715
	var v1722 int32
	_ = v1722
	var v1724 int32
	_ = v1724
	var v1729 int64
	_ = v1729
	var v1732 int32
	_ = v1732
	var v1733 int64
	_ = v1733
	var v1735 int64
	_ = v1735
	var v1743 int32
	_ = v1743
	var v1747 int32
	_ = v1747
	var v1748 int32
	_ = v1748
	var v1762 int32
	_ = v1762
	var v1764 int32
	_ = v1764
	var v1766 int32
	_ = v1766
	var v1773 int32
	_ = v1773
	var v1774 int32
	_ = v1774
	var v1778 int32
	_ = v1778
	var v1779 int32
	_ = v1779
	var v1780 int64
	_ = v1780
	var v1784 int32
	_ = v1784
	var v1787 int32
	_ = v1787
	var v1790 int32
	_ = v1790
	var v1791 int32
	_ = v1791
	var v1792 int32
	_ = v1792
	var v1793 int32
	_ = v1793
	var v1794 int32
	_ = v1794
	var v1801 int32
	_ = v1801
	var v1802 int32
	_ = v1802
	var v1805 int32
	_ = v1805
	var v1808 int32
	_ = v1808
	var v1813 int32
	_ = v1813
	var v1814 int32
	_ = v1814
	var v1828 int32
	_ = v1828
	var v1830 int32
	_ = v1830
	var v1832 int32
	_ = v1832
	var v1835 int32
	_ = v1835
	var v1839 int32
	_ = v1839
	var v1840 int32
	_ = v1840
	var v1841 int32
	_ = v1841
	var v1844 int32
	_ = v1844
	var v1845 int32
	_ = v1845
	var v1846 int64
	_ = v1846
	var v1847 int32
	_ = v1847
	var v1848 int32
	_ = v1848
	var v1850 int32
	_ = v1850
	var v1851 int32
	_ = v1851
	var v1852 int32
	_ = v1852
	var v1854 int32
	_ = v1854
	var v1855 int32
	_ = v1855
	var v1856 int32
	_ = v1856
	var v1858 int32
	_ = v1858
	var v1859 int32
	_ = v1859
	var v1860 int32
	_ = v1860
	var v1862 int32
	_ = v1862
	var v1863 int32
	_ = v1863
	var v1864 int32
	_ = v1864
	var v1866 int32
	_ = v1866
	var v1867 int32
	_ = v1867
	var v1873 int32
	_ = v1873
	var v1874 int64
	_ = v1874
	var v1875 int32
	_ = v1875
	var v1880 int64
	_ = v1880
	var v1884 int32
	_ = v1884
	var v1885 int32
	_ = v1885
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1929 int32
	_ = v1929
	var v1933 int64
	_ = v1933
	var v1940 int32
	_ = v1940
	var v1941 int32
	_ = v1941
	var v1943 int32
	_ = v1943
	var v1944 int32
	_ = v1944
	var v1988 int64
	_ = v1988
	var v1994 int32
	_ = v1994
	var v2002 int32
	_ = v2002
	var v2036 int32
	_ = v2036
	var v2038 int32
	_ = v2038
	var v2053 int32
	_ = v2053
	var v2086 int32
	_ = v2086
	var v2087 int64
	_ = v2087
	var v2091 int32
	_ = v2091
	var v2098 int32
	_ = v2098
	var v2135 int64
	_ = v2135
	var v2137 int32
	_ = v2137
	var v2145 int32
	_ = v2145
	var v2178 int32
	_ = v2178
	var v2181 int32
	_ = v2181
	var v2182 int32
	_ = v2182
	var v2184 int32
	_ = v2184
	var v2189 int32
	_ = v2189
	var v2190 int32
	_ = v2190
	var v2191 int32
	_ = v2191
	var v2194 int32
	_ = v2194
	var v2196 int32
	_ = v2196
	var v2197 int64
	_ = v2197
	var v2201 int32
	_ = v2201
	var v2202 int32
	_ = v2202
	var v2205 int32
	_ = v2205
	var v2207 int32
	_ = v2207
	var v2209 int32
	_ = v2209
	var v2210 int32
	_ = v2210
	var v2211 int32
	_ = v2211
	var v2212 int32
	_ = v2212
	var v2213 int32
	_ = v2213
	var v2216 int32
	_ = v2216
	var v2217 int32
	_ = v2217
	var v2218 int32
	_ = v2218
	var v2219 int32
	_ = v2219
	var v2220 int32
	_ = v2220
	var v2221 int32
	_ = v2221
	var v2222 int32
	_ = v2222
	var v2223 int64
	_ = v2223
	var v2224 int32
	_ = v2224
	var v2225 int32
	_ = v2225
	var v2227 int32
	_ = v2227
	var v2228 int32
	_ = v2228
	var v2230 int32
	_ = v2230
	var v2231 int32
	_ = v2231
	var v2233 int32
	_ = v2233
	var v2234 int64
	_ = v2234
	var v2235 int64
	_ = v2235
	var v2237 int32
	_ = v2237
	var v2238 int32
	_ = v2238
	var v2241 int32
	_ = v2241
	var v2242 int32
	_ = v2242
	var v2243 int32
	_ = v2243
	var v2247 int32
	_ = v2247
	var v2248 int32
	_ = v2248
	var v2250 int32
	_ = v2250
	var v2253, v2253__h uint64
	_, _ = v2253, v2253__h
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
	var v2271 int32
	_ = v2271
	var v2276 int32
	_ = v2276
	var v2279 int64
	_ = v2279
	var v2280 int32
	_ = v2280
	var v2282 int32
	_ = v2282
	var v2286 int32
	_ = v2286
	var v2311 int32
	_ = v2311
	var v2319 int64
	_ = v2319
	var v2352 int32
	_ = v2352
	var v2355 int64
	_ = v2355
	var v2356 int64
	_ = v2356
	var v2360 int32
	_ = v2360
	var v2363 int64
	_ = v2363
	var v2366 int32
	_ = v2366
	var v2368 int32
	_ = v2368
	var v2369 int32
	_ = v2369
	var v2372 int64
	_ = v2372
	var v2373 int64
	_ = v2373
	var v2374 int32
	_ = v2374
	var v2378 int64
	_ = v2378
	var v2380 int64
	_ = v2380
	var v2382 int32
	_ = v2382
	var v2386 int64
	_ = v2386
	var v2389 int32
	_ = v2389
	var v2391 int32
	_ = v2391
	var v2393 int32
	_ = v2393
	var v2395 int32
	_ = v2395
	var v2396 int32
	_ = v2396
	var v2399 int32
	_ = v2399
	var v2406 int32
	_ = v2406
	var v2439 int64
	_ = v2439
	var v2441 int32
	_ = v2441
	var v2449 int32
	_ = v2449
	var v2455 int32
	_ = v2455
	var v2465 int32
	_ = v2465
	var v2468 int64
	_ = v2468
	var v2498 int64
	_ = v2498
	var v2500 int64
	_ = v2500
	var v2507 int64
	_ = v2507
	var v2508 int64
	_ = v2508
	var v2510 int64
	_ = v2510
	var v2523 int32
	_ = v2523
	var v2524 int32
	_ = v2524
	var v2525 int32
	_ = v2525
	var v2528 int32
	_ = v2528
	var v2529 int32
	_ = v2529
	var v2569 int32
	_ = v2569
	var v2573 int32
	_ = v2573
	var v2614 int32
	_ = v2614
	var v2615 int32
	_ = v2615
	var v2618 int32
	_ = v2618
	var v2658 int32
	_ = v2658
	var v2663 int32
	_ = v2663
	var v2664 int32
	_ = v2664
	var v2706 int32
	_ = v2706
	var v2707 int32
	_ = v2707
	var v2710 int32
	_ = v2710
	var v2712 int32
	_ = v2712
	var v2715 int32
	_ = v2715
	var v2716 int32
	_ = v2716
	var v2717 int32
	_ = v2717
	var v2723 int32
	_ = v2723
	var v2724 int32
	_ = v2724
	var v2726 int32
	_ = v2726
	var v2727 int32
	_ = v2727
	var v2728 int32
	_ = v2728
	var v2729 int32
	_ = v2729
	var v2734 int32
	_ = v2734
	var v2738 int32
	_ = v2738
	var v2741 int64
	_ = v2741
	var v2743 int32
	_ = v2743
	var v2745 int32
	_ = v2745
	var v2749 int32
	_ = v2749
	var v2750 int32
	_ = v2750
	var v2751 int32
	_ = v2751
	var v2754 int32
	_ = v2754
	var v2755 int32
	_ = v2755
	var v2774 int32
	_ = v2774
	var v2778 int32
	_ = v2778
	var v2783 int32
	_ = v2783
	var v2787 int32
	_ = v2787
	var v2792 int32
	_ = v2792
	var v2796 int32
	_ = v2796
	var v2801 int32
	_ = v2801
	var v2805 int32
	_ = v2805
	var v2810 int32
	_ = v2810
	var v2814 int32
	_ = v2814
	var v2819 int32
	_ = v2819
	var v2823 int32
	_ = v2823
	var v2828 int32
	_ = v2828
	var v2832 int32
	_ = v2832
	var v2837 int32
	_ = v2837
	var v2841 int32
	_ = v2841
	var v2846 int32
	_ = v2846
	var v2850 int32
	_ = v2850
	var v2853 int32
	_ = v2853
	var v2859 int32
	_ = v2859
	var v2865 int32
	_ = v2865
	var v2867 int32
	_ = v2867
	var v2869 int32
	_ = v2869
	var v2874 int32
	_ = v2874
	var v2875 int32
	_ = v2875
	var v2880 int32
	_ = v2880
	var v2885 int32
	_ = v2885
	var v2893 int32
	_ = v2893
	var v2896 int64
	_ = v2896
	var v2926 int32
	_ = v2926
	var v2936 int32
	_ = v2936
	var v2972 int32
	_ = v2972
	var v2973 int32
	_ = v2973
	var v2976 int32
	_ = v2976
	var v2977 int32
	_ = v2977
	var v3023 int32
	_ = v3023
	var v3028 int32
	_ = v3028
	var v3031 int64
	_ = v3031
	var v3032 int32
	_ = v3032
	var v3034 int32
	_ = v3034
	var v3038 int32
	_ = v3038
	var v3061 int32
	_ = v3061
	var v3067 int32
	_ = v3067
	var v3072 int32
	_ = v3072
	var v3075 int64
	_ = v3075
	var v3078 int32
	_ = v3078
	var v3082 int32
	_ = v3082
	var v3105 int64
	_ = v3105
	var v3109 int32
	_ = v3109
	var v3114 int32
	_ = v3114
	var v3117 int64
	_ = v3117
	var v3120 int32
	_ = v3120
	var v3124 int32
	_ = v3124
	var v3150 int32
	_ = v3150
	var v3152 int32
	_ = v3152
	var v3153 int32
	_ = v3153
	var v3154 int32
	_ = v3154
	var v3157 int32
	_ = v3157
	var v3160 int64
	_ = v3160
	var v3163 int32
	_ = v3163
	var v3164 int32
	_ = v3164
	var v3165 int32
	_ = v3165
	var v3167 int32
	_ = v3167
	var v3168 int32
	_ = v3168
	var v3170 int32
	_ = v3170
	var v3172 int32
	_ = v3172
	var v3173 int32
	_ = v3173
	var v3175 int32
	_ = v3175
	var v3176 int32
	_ = v3176
	var v3179 int32
	_ = v3179
	var v3180 int32
	_ = v3180
	var v3181 int32
	_ = v3181
	var v3182 int32
	_ = v3182
	var v3183 int32
	_ = v3183
	var v3184 int32
	_ = v3184
	var v3185 int32
	_ = v3185
	var v3186 int64
	_ = v3186
	var v3187 int32
	_ = v3187
	var v3188 int32
	_ = v3188
	var v3195 int32
	_ = v3195
	var v3199 int32
	_ = v3199
	var v3202 int64
	_ = v3202
	var v3204 int32
	_ = v3204
	var v3206 int64
	_ = v3206
	var v3212 int32
	_ = v3212
	var v3213 int64
	_ = v3213
	var v3214 int32
	_ = v3214
	var v3216 int32
	_ = v3216
	var v3219 int32
	_ = v3219
	var v3221 int32
	_ = v3221
	var v3222 int32
	_ = v3222
	var v3226 int32
	_ = v3226
	var v3227 int32
	_ = v3227
	var v3237 int32
	_ = v3237
	var v3238 int32
	_ = v3238
	var v3241 int32
	_ = v3241
	var v3243 int32
	_ = v3243
	var v3245 int32
	_ = v3245
	var v3248 int32
	_ = v3248
	var v3252 int32
	_ = v3252
	var v3253 int32
	_ = v3253
	var v3254 int32
	_ = v3254
	var v3255 int32
	_ = v3255
	var v3257 int32
	_ = v3257
	var v3258 int32
	_ = v3258
	var v3259 int64
	_ = v3259
	var v3260 int32
	_ = v3260
	var v3261 int32
	_ = v3261
	var v3263 int32
	_ = v3263
	var v3264 int32
	_ = v3264
	var v3266 int32
	_ = v3266
	var v3267 int32
	_ = v3267
	var v3269 int32
	_ = v3269
	var v3270 int32
	_ = v3270
	var v3271 int32
	_ = v3271
	var v3272 int32
	_ = v3272
	var v3273 int32
	_ = v3273
	var v3286 int32
	_ = v3286
	var v3291 int32
	_ = v3291
	var v3296 int32
	_ = v3296
	var v3301 int32
	_ = v3301
	var v3306 int32
	_ = v3306
	var v3311 int32
	_ = v3311
	var v3316 int32
	_ = v3316
	var v3321 int32
	_ = v3321
	var v3325 int32
	_ = v3325
	var v3327 int32
	_ = v3327
	var v3328, v3328__h uint64
	_, _ = v3328, v3328__h
	var v3333, v3333__h uint64
	_, _ = v3333, v3333__h
	var v3336 int32
	_ = v3336
	var v3344 int32
	_ = v3344
	var v3345 int32
	_ = v3345
	var v3346 int32
	_ = v3346
	var v3347 int32
	_ = v3347
	var v3348 int32
	_ = v3348
	var v3349 int32
	_ = v3349
	var v3351 int32
	_ = v3351
	var v3352 int32
	_ = v3352
	var v3354 int32
	_ = v3354
	var v3355 int32
	_ = v3355
	var v3356 int32
	_ = v3356
	var v3358 int32
	_ = v3358
	var v3364 int32
	_ = v3364
	var v3369 int32
	_ = v3369
	var v3373 int32
	_ = v3373
	var v3411 int32
	_ = v3411
	var v3416 int32
	_ = v3416
	var v3458 int32
	_ = v3458
	var v3464 int32
	_ = v3464
	var v3469 int32
	_ = v3469
	var v3471 int32
	_ = v3471
	var v3472 int32
	_ = v3472
	var v3473 int32
	_ = v3473
	var v3474 int32
	_ = v3474
	var v3476 int32
	_ = v3476
	var v3482 int32
	_ = v3482
	var v3483 int32
	_ = v3483
	var v3488 int32
	_ = v3488
	var v3489 int32
	_ = v3489
	var v3490 int32
	_ = v3490
	var v3491 int32
	_ = v3491
	var v3496 int32
	_ = v3496
	var v3497 int32
	_ = v3497
	var v3499 int32
	_ = v3499
	var v3500 int64
	_ = v3500
	var v3504 int32
	_ = v3504
	var v3507 int32
	_ = v3507
	var v3511 int32
	_ = v3511
	var v3512 int32
	_ = v3512
	var v3515 int32
	_ = v3515
	var v3516 int32
	_ = v3516
	var v3521 int32
	_ = v3521
	var v3522 int32
	_ = v3522
	var v3525 int32
	_ = v3525
	var v3560 int32
	_ = v3560
	var v3561 int32
	_ = v3561
	var v3563 int32
	_ = v3563
	var v3564 int32
	_ = v3564
	var v3571 int32
	_ = v3571
	var v3572 int32
	_ = v3572
	var v3576 int32
	_ = v3576
	var v3582 int32
	_ = v3582
	var v3583 int32
	_ = v3583
	var v3588 int32
	_ = v3588
	var v3589 int32
	_ = v3589
	var v3590 int32
	_ = v3590
	var v3591 int32
	_ = v3591
	var v3596 int32
	_ = v3596
	var v3597 int32
	_ = v3597
	var v3599 int32
	_ = v3599
	var v3600 int64
	_ = v3600
	var v3604 int32
	_ = v3604
	var v3607 int32
	_ = v3607
	var v3608 int32
	_ = v3608
	var v3611 int32
	_ = v3611
	var v3615 int32
	_ = v3615
	var v3619 int32
	_ = v3619
	var v3622 int64
	_ = v3622
	var v3628 int32
	_ = v3628
	var v3629 int32
	_ = v3629
	var v3630 int32
	_ = v3630
	var v3633 int32
	_ = v3633
	var v3635 int32
	_ = v3635
	var v3639 int32
	_ = v3639
	var v3642 int32
	_ = v3642
	var v3682 int32
	_ = v3682
	var v3683 int32
	_ = v3683
	var v3684 int32
	_ = v3684
	var v3685 int32
	_ = v3685
	var v3686 int32
	_ = v3686
	var v3687 int32
	_ = v3687
	var v3688 int32
	_ = v3688
	var v3689 int32
	_ = v3689
	var v3729 int32
	_ = v3729
	var v3731 int32
	_ = v3731
	var v3775 int32
	_ = v3775
	var v3777 int32
	_ = v3777
	var v3782 int64
	_ = v3782
	var v3785 int32
	_ = v3785
	var v3786 int64
	_ = v3786
	var v3788 int64
	_ = v3788
	var v3794 int32
	_ = v3794
	var v3798 int32
	_ = v3798
	var v3809 int32
	_ = v3809
	var v3815 int32
	_ = v3815
	var v3816 int32
	_ = v3816
	var v3830 int32
	_ = v3830
	var v3832 int32
	_ = v3832
	var v3834 int32
	_ = v3834
	var v3841 int32
	_ = v3841
	var v3842 int32
	_ = v3842
	var v3846 int32
	_ = v3846
	var v3847 int32
	_ = v3847
	var v3848 int64
	_ = v3848
	var v3849 int32
	_ = v3849
	var v3852 int32
	_ = v3852
	var v3854 int32
	_ = v3854
	var v3855 int32
	_ = v3855
	var v3859 int32
	_ = v3859
	var v3860 int32
	_ = v3860
	var v3874 int32
	_ = v3874
	var v3876 int32
	_ = v3876
	var v3878 int32
	_ = v3878
	var v3885 int32
	_ = v3885
	var v3886 int32
	_ = v3886
	var v3890 int32
	_ = v3890
	var v3891 int32
	_ = v3891
	var v3892 int64
	_ = v3892
	var v3893 int32
	_ = v3893
	var v3896 int32
	_ = v3896
	var v3899 int32
	_ = v3899
	var v3900 int32
	_ = v3900
	var v3903 int32
	_ = v3903
	var v3904 int32
	_ = v3904
	var v3907 int32
	_ = v3907
	var v3908 int32
	_ = v3908
	var v3909 int32
	_ = v3909
	var v3910 int32
	_ = v3910
	var v3912 int32
	_ = v3912
	var v3916 int32
	_ = v3916
	var v3919 int32
	_ = v3919
	var v3921 int32
	_ = v3921
	var v3922 int32
	_ = v3922
	var v3925 int32
	_ = v3925
	var v3926 int32
	_ = v3926
	var v3927 int32
	_ = v3927
	var v3941 int32
	_ = v3941
	var v3943 int32
	_ = v3943
	var v3945 int32
	_ = v3945
	var v3952 int32
	_ = v3952
	var v3953 int32
	_ = v3953
	var v3954 int32
	_ = v3954
	var v3957 int32
	_ = v3957
	var v3958 int32
	_ = v3958
	var v3959 int64
	_ = v3959
	var v3963 int32
	_ = v3963
	var v3969 int32
	_ = v3969
	var v3975 int32
	_ = v3975
	var v3976 int32
	_ = v3976
	var v3981 int32
	_ = v3981
	var v3982 int32
	_ = v3982
	var v3983 int32
	_ = v3983
	var v3984 int64
	_ = v3984
	var v3987 int32
	_ = v3987
	var v3988 int32
	_ = v3988
	var v3991 int32
	_ = v3991
	var v3997 int32
	_ = v3997
	var v3998 int32
	_ = v3998
	var v4003 int32
	_ = v4003
	var v4004 int32
	_ = v4004
	var v4005 int32
	_ = v4005
	var v4006 int64
	_ = v4006
	var v4009 int32
	_ = v4009
	var v4010 int32
	_ = v4010
	var v4016 int32
	_ = v4016
	var v4020 int32
	_ = v4020
	var v4021 int32
	_ = v4021
	var v4035 int32
	_ = v4035
	var v4037 int32
	_ = v4037
	var v4039 int32
	_ = v4039
	var v4046 int32
	_ = v4046
	var v4051 int32
	_ = v4051
	var v4052 int32
	_ = v4052
	var v4059 int32
	_ = v4059
	var v4060 int32
	_ = v4060
	var v4061 int32
	_ = v4061
	var v4062 int32
	_ = v4062
	var v4069 int32
	_ = v4069
	var v4070 int32
	_ = v4070
	var v4084 int32
	_ = v4084
	var v4086 int32
	_ = v4086
	var v4088 int32
	_ = v4088
	var v4095 int32
	_ = v4095
	var v4096 int32
	_ = v4096
	var v4100 int32
	_ = v4100
	var v4101 int32
	_ = v4101
	var v4102 int64
	_ = v4102
	var v4106 int32
	_ = v4106
	var v4112 int32
	_ = v4112
	var v4113 int32
	_ = v4113
	var v4127 int32
	_ = v4127
	var v4129 int32
	_ = v4129
	var v4131 int32
	_ = v4131
	var v4138 int32
	_ = v4138
	var v4143 int32
	_ = v4143
	var v4144 int32
	_ = v4144
	var v4149 int32
	_ = v4149
	var v4153 int32
	_ = v4153
	var v4157 int32
	_ = v4157
	var v4158 int32
	_ = v4158
	var v4172 int32
	_ = v4172
	var v4174 int32
	_ = v4174
	var v4176 int32
	_ = v4176
	var v4183 int32
	_ = v4183
	var v4188 int32
	_ = v4188
	var v4189 int32
	_ = v4189
	var v4195 int32
	_ = v4195
	var v4196 int32
	_ = v4196
	var v4197 int32
	_ = v4197
	var v4198 int32
	_ = v4198
	var v4207 int32
	_ = v4207
	var v4208 int32
	_ = v4208
	var v4212 int32
	_ = v4212
	var v4218 int32
	_ = v4218
	var v4219 int32
	_ = v4219
	var v4222 int32
	_ = v4222
	var v4223 int32
	_ = v4223
	var v4224 int32
	_ = v4224
	var v4225 int32
	_ = v4225
	var v4228 int32
	_ = v4228
	var v4229 int32
	_ = v4229
	var v4231 int32
	_ = v4231
	var v4232 int64
	_ = v4232
	var v4236 int32
	_ = v4236
	var v4242 int32
	_ = v4242
	var v4247 int32
	_ = v4247
	var v4252 int32
	_ = v4252
	var v4257 int32
	_ = v4257
	var v4262 int32
	_ = v4262
	var v4263 int32
	_ = v4263
	var v4264 int32
	_ = v4264
	var v4265 int32
	_ = v4265
	var v4270 int32
	_ = v4270
	var v4275 int32
	_ = v4275
	var v4280 int32
	_ = v4280
	var v4285 int32
	_ = v4285
	var v4290 int32
	_ = v4290
	var v4291 int32
	_ = v4291
	var v4297 int32
	_ = v4297
	var v4300 int32
	_ = v4300
	var v4301 int32
	_ = v4301
	var v4302 int32
	_ = v4302
	var v4316 int32
	_ = v4316
	var v4318 int32
	_ = v4318
	var v4327 int32
	_ = v4327
	var v4332 int32
	_ = v4332
	var v4333 int32
	_ = v4333
	var v4339 int32
	_ = v4339
	var v4340 int32
	_ = v4340
	var v4343 int32
	_ = v4343
	var v4348 int32
	_ = v4348
	var v4349 int32
	_ = v4349
	var v4379 int32
	_ = v4379
	var v4385 int32
	_ = v4385
	var v4387 int32
	_ = v4387
	var v4391 int32
	_ = v4391
	var v4392 int32
	_ = v4392
	var v4422 int32
	_ = v4422
	var v4428 int32
	_ = v4428
	var v4429 int32
	_ = v4429
	var v4430 int32
	_ = v4430
	var v4433 int32
	_ = v4433
	var v4435 int32
	_ = v4435
	var v4436 int32
	_ = v4436
	var v4439 int32
	_ = v4439
	var v4443 int32
	_ = v4443
	var v4445 int32
	_ = v4445
	var v4447 int32
	_ = v4447
	var v4448 int32
	_ = v4448
	var v4449 int32
	_ = v4449
	var v4450 int32
	_ = v4450
	var v4453 int32
	_ = v4453
	var v4454 int32
	_ = v4454
	var v4455 int64
	_ = v4455
	var v4456 int64
	_ = v4456
	var v4458 int64
	_ = v4458
	var v4460 int64
	_ = v4460
	var v4463 int64
	_ = v4463
	var v4465 int64
	_ = v4465
	var v4467 int64
	_ = v4467
	var v4469 int64
	_ = v4469
	var v4496 int32
	_ = v4496
	var v4501 int32
	_ = v4501
	var v4503 int32
	_ = v4503
	var v4506 int32
	_ = v4506
	var v4511 int32
	_ = v4511
	var v4513 int32
	_ = v4513
	var v4517 int32
	_ = v4517
	var v4519 int32
	_ = v4519
	var v4525 int32
	_ = v4525
	var v4527 int32
	_ = v4527
	var v4531 int32
	_ = v4531
	var v4534 int32
	_ = v4534
	var v4535 int32
	_ = v4535
	var v4536 int32
	_ = v4536
	var v4537 int32
	_ = v4537
	var v4540 int32
	_ = v4540
	var v4543 int32
	_ = v4543
	var v4548 int32
	_ = v4548
	var v4583 int32
	_ = v4583
	var v4584 int32
	_ = v4584
	var v4587 int64
	_ = v4587
	var v4588 int64
	_ = v4588
	var v4590 int64
	_ = v4590
	var v4592 int64
	_ = v4592
	var v4595 int64
	_ = v4595
	var v4597 int64
	_ = v4597
	var v4599 int64
	_ = v4599
	var v4601 int64
	_ = v4601
	var v4628 int32
	_ = v4628
	var v4633 int32
	_ = v4633
	var v4634 int32
	_ = v4634
	var v4635 int32
	_ = v4635
	var v4636 int32
	_ = v4636
	var v4638 int32
	_ = v4638
	var v4639 int32
	_ = v4639
	var v4640 int32
	_ = v4640
	var v4643 int32
	_ = v4643
	var v4645 int32
	_ = v4645
	var v4647 int32
	_ = v4647
	var v4648 int32
	_ = v4648
	var v4650 int32
	_ = v4650
	var v4692 int32
	_ = v4692
	var v4693 int32
	_ = v4693
	var v4694 int32
	_ = v4694
	var v4696 int32
	_ = v4696
	var v4702 int32
	_ = v4702
	var v4704 int32
	_ = v4704
	var v4708 int32
	_ = v4708
	var v4710 int32
	_ = v4710
	var v4716 int32
	_ = v4716
	var v4718 int32
	_ = v4718
	var v4722 int32
	_ = v4722
	var v4725 int32
	_ = v4725
	var v4726 int32
	_ = v4726
	var v4727 int32
	_ = v4727
	var v4728 int32
	_ = v4728
	var v4729 int32
	_ = v4729
	var v4731 int32
	_ = v4731
	var v4732 int32
	_ = v4732
	var v4734 int32
	_ = v4734
	var v4740 int32
	_ = v4740
	var v4741 int32
	_ = v4741
	var v4781 int32
	_ = v4781
	var v4783 int32
	_ = v4783
	var v4784 int32
	_ = v4784
	var v4785 int32
	_ = v4785
	var v4828 int32
	_ = v4828
	var v4830 int32
	_ = v4830
	var v4831 int32
	_ = v4831
	var v4834 int32
	_ = v4834
	var v4835 int32
	_ = v4835
	var v4836 int32
	_ = v4836
	var v4872 int32
	_ = v4872
	var v4873 int32
	_ = v4873
	var v4874 int32
	_ = v4874
	var v4876 int32
	_ = v4876
	var v4877 int32
	_ = v4877
	var v4879 int32
	_ = v4879
	var v4882 int32
	_ = v4882
	var v4883 int32
	_ = v4883
	var v4884 int32
	_ = v4884
	var v4885 int32
	_ = v4885
	var v4886 int32
	_ = v4886
	var v4926 int32
	_ = v4926
	var v4928 int32
	_ = v4928
	var v4969 int32
	_ = v4969
	var v4971 int32
	_ = v4971
	var v4974 int32
	_ = v4974
	var v4976 int32
	_ = v4976
	var v4979 int32
	_ = v4979
	var v4981 int32
	_ = v4981
	var v4984 int32
	_ = v4984
	var v4986 int32
	_ = v4986
	var v4989 int32
	_ = v4989
	var v4993 int32
	_ = v4993
	var v4997 int32
	_ = v4997
	var v5000 int64
	_ = v5000
	var v5002 int32
	_ = v5002
	var v5005 int32
	_ = v5005
	var v5045 int32
	_ = v5045
	var v5047 int32
	_ = v5047
	var v5050 int32
	_ = v5050
	var v5051 int32
	_ = v5051
	v41 = m.G0
	v43 = v41 - int32(2656)
	m.G0 = v43
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v47 != 0 {
		v5050 = int32(54)
		v5051 = v43
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v5051 + int32(2656)
	return v5050
L2:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v49 = int32(0)
	v52 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v49, int32(128), v49)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(36))), 0, 4)))
	v73 = v71 + int32(152)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(24))), 0, 4)))
	if base.Ui32(v76) < base.Ui32(v73) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	return int32(0)
L5:
	;
	if v52 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v68 = v59
	goto L3
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v52
	v68 = v52
	goto L3
L9:
	;
	v79 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v52, int32(152))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L4
	} else {
		goto L12
	}
L10:
	;
	v86 = v68
	v87 = v73
	v88 = v71
	goto L11
L11:
	;
	v89 = int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v89)), 0, 4))) = v87
	v92 = int32(0)
	v93 = v86 + v88
	base.MemoryFill(m, v93, v92, int32(152))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(24))), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v89)), 0, 4)))
	v105 = v103 + int32(16)
	if base.Ui32(v100) < base.Ui32(v105) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4)))
	v86 = v79
	v87 = v83 + int32(152)
	v88 = v83
	goto L11
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4))) = int32(12388)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4))) = int32(12389)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = int32(12390)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4))) = v125
	v136 = F__Z18fts_doc_ids_createv(m)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L4
	} else {
		goto L19
	}
L14:
	;
	v108 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v52, int32(16))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L4
	} else {
		goto L17
	}
L15:
	;
	v117 = v97
	v118 = v103
	v119 = v105
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(36))), 0, 4))) = v119
	v125 = v117 + v118
	goto L13
L17:
	;
	if v108 == int32(0) {
		v125 = v92
		goto L13
	} else {
		goto L18
	}
L18:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(36))), 0, 4)))
	v117 = v108
	v118 = v114
	v119 = v114 + int32(16)
	goto L16
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 104, 4))) = v136
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	v142 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v139, int32(20), int32(256))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 96, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 116, 4))) = v142
	v146 = F__Z10trx_createv(m)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v146
	F__Z22trx_start_internal_lowP5trx_tb(m, v146, int32(1))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L4
	} else {
		goto L22
	}
L22:
	;
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 84, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 56, 4))) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 64, 8))) = v152
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 44, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 24, 8))) = v157
	v163 = v93 + int32(56)
	v166 = F__Z16fts_get_table_idPK11fts_table_tPc(m, v163, v43+int32(1984))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	goto L24
L24:
	;
	v168 = int32(18739648)
	v171 = F___pthread_rwlock_tryrdlock(m, v168)
	mBase = m.M
	if v171 != int32(10) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v243 = int32(47)
	v244 = F___strchrnul(m, v242, v243)
	mBase = m.M
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))))
	if v246 == v243 {
		goto L53
	} else {
		goto L54
	}
L27:
	;
	goto L25
L28:
	;
	goto L27
L29:
	;
	v176 = int32(-100)
	goto L30
L30:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v178 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v191 = F___pthread_rwlock_tryrdlock(m, v168)
	mBase = m.M
	if v191 != int32(10) {
		goto L28
	} else {
		goto L38
	}
L32:
	;
	goto L31
L33:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v181 != 0 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v182 = base.AtomicFence(m)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v183 == int32(0) {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v186 != 0 {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v187 = base.AtomicFence(m)
	v189 = v176 + int32(2)
	if v189 != 0 {
		v176 = v189
		goto L30
	} else {
		goto L37
	}
L37:
	;
	goto L32
L38:
	;
	goto L39
L39:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v198 = int32(2147483647)
	if v197&v198 != v198 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L28
L41:
	;
	v233 = F___pthread_rwlock_tryrdlock(m, v168)
	mBase = m.M
	if v233 == int32(10) {
		goto L39
	} else {
		goto L51
	}
L42:
	;
	goto L43
L43:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v209 = base.AtomicRmwCmpxchg32(m, v168, int32(4), v205, v205+int32(1))
	if v205 != v209 {
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v211 = int32(-1)
	v213 = base.AtomicRmwCmpxchg32(m, v168, int32(0), v197, v211)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 8, 4)))
	v216 = F___timedwait(m, v168, v211)
	mBase = m.M
	goto L46
L45:
	;
	goto L44
L46:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v224 = base.AtomicRmwCmpxchg32(m, v168, int32(4), v220, v220-int32(1))
	if v220 != v224 {
		goto L46
	} else {
		goto L48
	}
L47:
	;
	if v216 == int32(0) {
		goto L41
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	if v216 != int32(27) {
		goto L28
	} else {
		goto L50
	}
L50:
	;
	goto L41
L51:
	;
	goto L40
L52:
	;
	if v250 != 0 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	v250 = v244
	goto L55
L54:
	;
	v250 = int32(0)
	goto L55
L55:
	;
	goto L52
L56:
	;
	v253 = v250 - v242
	goto L58
L57:
	;
	v253 = int32(0)
	goto L58
L58:
	;
	v257 = F___wrap_malloc(m, v166+v253+int32(6))
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L4
	} else {
		goto L59
	}
L59:
	;
	v260 = v253 + int32(1)
	if v260 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	base.MemoryCopy(m, v257, v261, v260)
	goto L62
L61:
	;
	goto L62
L62:
	;
	goto L63
L63:
	;
	v263 = int32(18739648)
	goto L67
L64:
	;
	v299 = v257 + v260
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4))) = int32(1599296582)
	v303 = v166 + int32(1)
	if v303 != 0 {
		goto L79
	} else {
		goto L80
	}
L66:
	;
	goto L64
L67:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v275 = int32(1)
	v279 = v274 & int32(2147483647)
	if v279 != v275 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v286 != 0 {
		goto L76
	} else {
		goto L77
	}
L69:
	;
	v282 = v274 - v275
	goto L71
L70:
	;
	v282 = int32(0)
	goto L71
L71:
	;
	if v279 != int32(2147483647) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v286 = v282
	goto L74
L73:
	;
	v286 = int32(0)
	goto L74
L74:
	;
	v288 = base.AtomicRmwCmpxchg32(m, v263, int32(0), v274, v286)
	if v288 != v274 {
		goto L67
	} else {
		goto L75
	}
L75:
	;
	goto L68
L76:
	;
	goto L66
L77:
	;
	v290 = int32(0)
	if base.B2i32(v273 == v290)&base.B2i32(v290 <= v274) != 0 {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	F___wasilibc_futex_wake_wasix(m, v263, v279)
	mBase = m.M
	goto L76
L79:
	;
	base.MemoryCopy(m, v299+int32(4), v43+int32(1984), v303)
	goto L81
L80:
	;
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4))) = v257
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1984, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2008, 4))) = int32(8789872)
	v315 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2012, 4))) = v310
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1992, 8))) = v315
	v319 = v43 + int32(1984)
	v320 = m.G0
	v322 = v320 - int32(816)
	m.G0 = v322
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 808, 4))) = int32(0)
	v326 = F__Z10trx_createv(m)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L4
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 1428, 4))) = int32(8444599)
	v330 = F__Z16pars_info_createv(m)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L4
	} else {
		goto L83
	}
L83:
	;
	F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m, v330, int32(8699049), int32(12411), v322+int32(808))
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L4
	} else {
		goto L84
	}
L84:
	;
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v319, v322+int32(144), int32(0))
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L4
	} else {
		goto L85
	}
L85:
	;
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v330, int32(8637282), v322+int32(144))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L4
	} else {
		goto L86
	}
L86:
	;
	v349 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, v319, v330, int32(8803441))
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L4
	} else {
		goto L88
	}
L87:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v349)
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L4
	} else {
		goto L120
	}
L88:
	;
	v351 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v326, v349)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L4
	} else {
		goto L89
	}
L89:
	;
	if v351 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v354 = v351
	goto L93
L91:
	;
	goto L92
L92:
	;
	F__Z20trx_commit_for_mysqlP5trx_t(m, v326)
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L4
	} else {
		goto L119
	}
L93:
	;
	v394 = F__ZN5trx_t8rollbackEPKy(m, v326, int32(0))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L4
	} else {
		goto L95
	}
L94:
	;
	goto L92
L95:
	;
	if v354 == int32(33) {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v460 = F__ZN2ib4warnD2Ev(m, v405)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L4
	} else {
		goto L116
	}
L97:
	;
	v399 = v322 + int32(4)
	base.MemoryFill(m, v399, int32(0), int32(140))
	v405 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v399)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L4
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v421 = v322 + int32(4)
	base.MemoryFill(m, v421, int32(0), int32(140))
	v427 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v421)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L4
	} else {
		goto L106
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 812, 4))) = int32(8913738)
	goto L101
L101:
	;
	v411 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v405, v322+int32(812))
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v413 = int32(m.ExcTag)
	v414 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v322
	v417 = F__ZN2ib4warnD2Ev(m, v405)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L4
	} else {
		goto L105
	}
L104:
	;
	goto L96
L105:
	;
	{
		m.ExcTag = uint32(v413)
		m.ExcVals[0] = uint64(v414)
		m.ExcPending = 1
	}
	goto L4
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 812, 4))) = int32(8896120)
	goto L107
L107:
	;
	v433 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v427, v322+int32(812))
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	F__ZN2ib5errorD2Ev(m, v427)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L4
	} else {
		goto L115
	}
L109:
	;
	v451 = int32(m.ExcTag)
	v452 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v322
	F__ZN2ib5errorD2Ev(m, v427)
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L4
	} else {
		goto L114
	}
L110:
	;
	v435 = F__ZN2ib6loggerlsE7dberr_t(m, v433, v354)
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 812, 4))) = int32(8923653)
	v441 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v435, v322+int32(812))
	mBase = m.M
	v442 = m.ExcPending
	if v442 != 0 {
		goto L109
	} else {
		goto L112
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 812, 4))) = v322 + int32(144)
	v448 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v441, v322+int32(812))
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L109
	} else {
		goto L113
	}
L113:
	;
	goto L108
L114:
	;
	{
		m.ExcTag = uint32(v451)
		m.ExcVals[0] = uint64(v452)
		m.ExcPending = 1
	}
	goto L4
L115:
	;
	goto L87
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 1496, 4))) = int32(0)
	v464 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v326, v349)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L4
	} else {
		goto L117
	}
L117:
	;
	if v464 != 0 {
		v354 = v464
		goto L93
	} else {
		goto L118
	}
L118:
	;
	goto L94
L119:
	;
	goto L87
L120:
	;
	F__ZN5trx_t4freeEv(m, v326)
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L4
	} else {
		goto L121
	}
L121:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 808, 4)))
	m.G0 = v322 + int32(816)
	if v552 != 0 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v4872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4836)), 4, 4)))
	v4873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4872)), 12, 4)))
	v4874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4836)), 0, 4)))
	F__Z20trx_commit_for_mysqlP5trx_t(m, v4874)
	mBase = m.M
	v4876 = m.ExcPending
	if v4876 != 0 {
		goto L4
	} else {
		goto L776
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 4))) = int32(8789872)
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 104, 4)))
	v639 = F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t(m, v637, v163, v638)
	mBase = m.M
	v640 = m.ExcPending
	if v640 != 0 {
		goto L4
	} else {
		goto L144
	}
L124:
	;
	v556 = F__Z16pars_info_createv(m)
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L4
	} else {
		goto L125
	}
L125:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637424, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 4))) = v559
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v163, v43+int32(1984), int32(0))
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L4
	} else {
		goto L126
	}
L126:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637424, 0, 4)))
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v556, v567, v43+int32(1984))
	mBase = m.M
	v571 = m.ExcPending
	if v571 != 0 {
		goto L4
	} else {
		goto L127
	}
L127:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637436, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 4))) = v573
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v163, v43+int32(1312), int32(0))
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L4
	} else {
		goto L128
	}
L128:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637436, 0, 4)))
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v556, v581, v43+int32(1312))
	mBase = m.M
	v585 = m.ExcPending
	if v585 != 0 {
		goto L4
	} else {
		goto L129
	}
L129:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637428, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 4))) = v587
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v163, v43+int32(656), int32(0))
	mBase = m.M
	v593 = m.ExcPending
	if v593 != 0 {
		goto L4
	} else {
		goto L130
	}
L130:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637428, 0, 4)))
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v556, v595, v43+int32(656))
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		goto L4
	} else {
		goto L131
	}
L131:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637440, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 4))) = v601
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v163, v43, int32(0))
	mBase = m.M
	v605 = m.ExcPending
	if v605 != 0 {
		goto L4
	} else {
		goto L132
	}
L132:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637440, 0, 4)))
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v556, v607, v43)
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		goto L4
	} else {
		goto L133
	}
L133:
	;
	v612 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, int32(0), v556, int32(8938791))
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		goto L4
	} else {
		goto L134
	}
L134:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v615 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v614, v612)
	mBase = m.M
	v616 = m.ExcPending
	if v616 != 0 {
		goto L4
	} else {
		goto L135
	}
L135:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v612)
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L4
	} else {
		goto L136
	}
L136:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	if v615 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	F__Z20trx_commit_for_mysqlP5trx_t(m, v619)
	mBase = m.M
	v623 = m.ExcPending
	if v623 != 0 {
		goto L4
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v627 = F__ZN5trx_t8rollbackEPKy(m, v619, int32(0))
	mBase = m.M
	v628 = m.ExcPending
	if v628 != 0 {
		goto L4
	} else {
		goto L141
	}
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 144, 4))) = int32(1)
	goto L123
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 144, 4))) = int32(1)
	if v615 != int32(17) {
		v4834 = v615
		v4835 = v43
		v4836 = v93
		goto L122
	} else {
		goto L142
	}
L142:
	;
	goto L123
L143:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	F__Z20trx_commit_for_mysqlP5trx_t(m, v741)
	mBase = m.M
	v743 = m.ExcPending
	if v743 != 0 {
		goto L4
	} else {
		goto L157
	}
L144:
	;
	if v639 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 4))) = int32(8782366)
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 104, 4)))
	v647 = F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t(m, v645, v163, v646)
	mBase = m.M
	v648 = m.ExcPending
	if v648 != 0 {
		goto L4
	} else {
		goto L148
	}
L146:
	;
	v651 = v639
	goto L147
L147:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 104, 4)))
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 4, 4)))
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 12, 4)))
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 8, 4)))
	if v655 != 0 {
		goto L150
	} else {
		goto L151
	}
L148:
	;
	if v647 == int32(0) {
		goto L143
	} else {
		goto L149
	}
L149:
	;
	v651 = v647
	goto L147
L150:
	;
	v656 = v655
	goto L153
L151:
	;
	goto L152
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 104, 4))) = int32(0)
	v4834 = v651
	v4835 = v43
	v4836 = v93
	goto L122
L153:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v654, v656)
	mBase = m.M
	v698 = m.ExcPending
	if v698 != 0 {
		goto L4
	} else {
		goto L155
	}
L154:
	;
	goto L152
L155:
	;
	if v696 != 0 {
		v656 = v696
		goto L153
	} else {
		goto L156
	}
L156:
	;
	goto L154
L157:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 104, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4)))
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745+int32(8))), 0, 4)))
	if v748 != 0 {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	v4828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4302)), 0, 4)))
	v4830 = F__ZN5trx_t8rollbackEPKy(m, v4828, int32(0))
	mBase = m.M
	v4831 = m.ExcPending
	if v4831 != 0 {
		goto L4
	} else {
		goto L775
	}
L159:
	;
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 96, 4)))
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 340, 4)))
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 16, 4)))
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751+int32(8))), 0, 4)))
	if v754 != 0 {
		goto L162
	} else {
		goto L163
	}
L160:
	;
	v4391 = v43
	v4392 = v93
	v4422 = v48
	goto L161
L161:
	;
	v4428 = int32(0)
	v4429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4392)), 140, 4)))
	v4430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4422)), 16, 4)))
	v4433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4430+int32(8))), 0, 4)))
	if v4429 != v4433 {
		v4834 = v4428
		v4835 = v4391
		v4836 = v4392
		goto L122
	} else {
		goto L735
	}
L162:
	;
	v757 = v751
	v760 = v43
	v761 = v93
	v775 = v163
	v777 = v93 + int32(16)
	v786 = int32(0)
	v791 = v48
	v792 = v750
	goto L165
L163:
	;
	v4348 = v43
	v4349 = v93
	v4379 = v48
	goto L164
L164:
	;
	v4385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4349)), 0, 4)))
	F__Z20trx_commit_for_mysqlP5trx_t(m, v4385)
	mBase = m.M
	v4387 = m.ExcPending
	if v4387 != 0 {
		goto L4
	} else {
		goto L734
	}
L165:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 4, 4)))
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 16, 4)))
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797+v798*v786)), 0, 4)))
	v802 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 32, 8))) = v802
	v804 = F__Z21fts_index_get_charsetP12dict_index_t(m, v801)
	mBase = m.M
	v805 = m.ExcPending
	if v805 != 0 {
		goto L4
	} else {
		goto L167
	}
L166:
	;
	if v4300 != 0 {
		goto L158
	} else {
		goto L733
	}
L167:
	;
	v806 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 112, 4))) = v806
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 48, 4))) = v804
	v809 = int32(336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1972, 4))) = v809
	v812 = v760 + int32(1312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1968, 4))) = v812
	base.MemoryFill(m, v812, v806, v809)
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 144, 4)))
	if v819 == v806 {
		goto L170
	} else {
		goto L171
	}
L168:
	;
	v4339 = v4327 + int32(1)
	v4340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4333)), 16, 4)))
	v4343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4340+int32(8))), 0, 4)))
	if base.Ui32(v4339) < base.Ui32(v4343) {
		v757 = v4340
		v760 = v4301
		v761 = v4302
		v775 = v4316
		v777 = v4318
		v786 = v4339
		v791 = v4332
		v792 = v4333
		goto L165
	} else {
		goto L732
	}
L169:
	;
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 4, 4)))
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 12, 4)))
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895)), 1428, 4))) = int32(8499158)
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27568036, 0, 4)))
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 120, 4)))
	if v900 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L170:
	;
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 4)))
	v825 = m.G0
	v827 = v825 - int32(48)
	m.G0 = v827
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 32, 4))) = int32(8768171)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 8, 4))) = int32(1)
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 16, 4)))
	v834 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 36, 4))) = v833
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 16, 8))) = v834
	v838 = F_strlen(m, int32(8660550))
	mBase = m.M
	v841 = F___wrap_malloc(m, v838+int32(50))
	mBase = m.M
	v842 = m.ExcPending
	if v842 != 0 {
		goto L4
	} else {
		goto L173
	}
L171:
	;
	goto L172
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1972, 4))) = int32(0)
	goto L169
L173:
	;
	v844 = F___stpcpy(m, v841, int32(8660550))
	mBase = m.M
	goto L174
L174:
	;
	v845 = v841 + v838
	v846 = int32(95)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845)), 0, 1))) = uint8(v846)
	v848 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 8))) = v848
	v854 = F_snprintf(m, v845+int32(1), int32(49), int32(8418975), v827)
	mBase = m.M
	v855 = m.ExcPending
	if v855 != 0 {
		goto L4
	} else {
		goto L175
	}
L175:
	;
	v858 = F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t(m, v822, v827+int32(8), v841, v760+int32(1968))
	mBase = m.M
	v859 = m.ExcPending
	if v859 != 0 {
		goto L4
	} else {
		goto L176
	}
L176:
	;
	if v841 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	m.G0 = v827 + int32(48)
	if v858 == int32(0) {
		goto L169
	} else {
		goto L181
	}
L178:
	;
	F_dlfree(m, v841)
	mBase = m.M
	goto L177
L179:
	;
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v863 == int32(0) {
		goto L178
	} else {
		goto L180
	}
L180:
	;
	v867 = F_malloc_usable_size(m, v841)
	mBase = m.M
	v870 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v867))
	goto L178
L181:
	;
	if v858 != int32(1500) {
		v4300 = v858
		v4301 = v760
		v4302 = v761
		v4316 = v775
		v4318 = v777
		v4327 = v786
		v4332 = v791
		v4333 = v792
		goto L168
	} else {
		goto L182
	}
L182:
	;
	goto L172
L183:
	;
	v1075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 48, 4)))
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1968, 4)))
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1972, 4)))
	v1078 = F__ZL16fts_select_indexPK15charset_info_stPKhm(m, v1075, v1076, v1077)
	mBase = m.M
	v1079 = m.ExcPending
	if v1079 != 0 {
		goto L4
	} else {
		goto L204
	}
L184:
	;
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 8, 4)))
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903+int32(24))), 0, 4)))
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903+int32(36))), 0, 4)))
	v911 = v909 + int32(48)
	if base.Ui32(v906) < base.Ui32(v911) {
		goto L187
	} else {
		goto L188
	}
L185:
	;
	goto L186
L186:
	;
	v1045 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 20, 8))) = v1045
	v1047 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 36, 4))) = v1047
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 0, 8))) = v1045
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 32, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1051)), 0, 1))) = uint8(v1047)
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 8, 4))) = v1047
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 28, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 48, 8))) = v1045
	v1060, v1060__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1057, int32(32), v1060, v1060__h)
	base.Simd_p_v128_store(m, v1057, int32(16), v1060, v1060__h)
	base.Simd_p_v128_store(m, v1057, v1047, v1060, v1060__h)
	goto L183
L187:
	;
	v914 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v894, int32(48))
	mBase = m.M
	v915 = m.ExcPending
	if v915 != 0 {
		goto L4
	} else {
		goto L190
	}
L188:
	;
	v921 = v903
	v922 = v911
	v923 = v909
	goto L189
L189:
	;
	v924 = int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921+v924)), 0, 4))) = v922
	v927 = v921 + v923
	v928, v928__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v927, int32(32), v928, v928__h)
	base.Simd_p_v128_store(m, v927, int32(16), v928, v928__h)
	base.Simd_p_v128_store(m, v927, int32(0), v928, v928__h)
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 8, 4)))
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937+int32(24))), 0, 4)))
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937+v924)), 0, 4)))
	v945 = v943 + int32(344)
	if base.Ui32(v940) < base.Ui32(v945) {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914+int32(36))), 0, 4)))
	v921 = v914
	v922 = v918 + int32(48)
	v923 = v918
	goto L189
L191:
	;
	v948 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v894, int32(337))
	mBase = m.M
	v949 = m.ExcPending
	if v949 != 0 {
		goto L4
	} else {
		goto L194
	}
L192:
	;
	v955 = v943
	v956 = v937
	v957 = v945
	goto L193
L193:
	;
	v958 = int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956+v958)), 0, 4))) = v957
	v961 = v955 + v956
	base.MemoryFill(m, v961, int32(0), int32(337))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 8, 4))) = int32(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 32, 4))) = v961
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 8, 4)))
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968+int32(24))), 0, 4)))
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968+v958)), 0, 4)))
	v976 = v974 + int32(16)
	if base.Ui32(v971) < base.Ui32(v976) {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v948+int32(36))), 0, 4)))
	v955 = v952
	v956 = v948
	v957 = v952 + int32(344)
	goto L193
L195:
	;
	v979 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v894, int32(16))
	mBase = m.M
	v980 = m.ExcPending
	if v980 != 0 {
		goto L4
	} else {
		goto L198
	}
L196:
	;
	v986 = v974
	v987 = v968
	v988 = v976
	goto L197
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987+int32(36))), 0, 4))) = v988
	v992 = v986 + v987
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 4, 4))) = int32(12388)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 12, 4))) = v894
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 8, 4))) = int32(12389)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 4))) = int32(12390)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 16, 4))) = v992
	v1003 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v992, int32(4), int32(128))
	mBase = m.M
	v1004 = m.ExcPending
	if v1004 != 0 {
		goto L4
	} else {
		goto L199
	}
L198:
	;
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979+int32(36))), 0, 4)))
	v986 = v983
	v987 = v979
	v988 = v983 + int32(16)
	goto L197
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 44, 4))) = v899
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 12, 4))) = v1003
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 8, 4)))
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1007+int32(24))), 0, 4)))
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1007+int32(36))), 0, 4)))
	v1015 = v1013 + int32(56)
	if base.Ui32(v1010) < base.Ui32(v1015) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v1018 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v894, int32(56))
	mBase = m.M
	v1019 = m.ExcPending
	if v1019 != 0 {
		goto L4
	} else {
		goto L203
	}
L201:
	;
	v1025 = v1013
	v1026 = v1007
	v1027 = v1015
	goto L202
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026+int32(36))), 0, 4))) = v1027
	v1031 = v1025 + v1026
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1031)), 48, 8))) = int64(0)
	v1034, v1034__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1031, int32(32), v1034, v1034__h)
	base.Simd_p_v128_store(m, v1031, int32(16), v1034, v1034__h)
	base.Simd_p_v128_store(m, v1031, int32(0), v1034, v1034__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 28, 4))) = v1031
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 120, 4))) = v927
	goto L183
L203:
	;
	v1022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1018+int32(36))), 0, 4)))
	v1025 = v1022
	v1026 = v1018
	v1027 = v1022 + int32(56)
	goto L202
L204:
	;
	v1081 = v1078
	v1085 = int32(0)
	goto L205
L205:
	;
	v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081<<(uint(int32(3))%32)+int32(16857488))), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 40, 4))) = v1124
	v1126 = F__Z16pars_info_createv(m)
	mBase = m.M
	v1127 = m.ExcPending
	if v1127 != 0 {
		goto L4
	} else {
		goto L207
	}
L206:
	;
	if v1454 == int32(0) {
		goto L281
	} else {
		goto L282
	}
L207:
	;
	v1130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 120, 4)))
	F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m, v1126, int32(8699049), int32(12391), v1130)
	mBase = m.M
	v1132 = m.ExcPending
	if v1132 != 0 {
		goto L4
	} else {
		goto L208
	}
L208:
	;
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1968, 4)))
	v1135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1972, 4)))
	F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m, v1126, int32(8660565), v1134, v1135)
	mBase = m.M
	v1137 = m.ExcPending
	if v1137 != 0 {
		goto L4
	} else {
		goto L209
	}
L209:
	;
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v777, v760+int32(1984), int32(0))
	mBase = m.M
	v1142 = m.ExcPending
	if v1142 != 0 {
		goto L4
	} else {
		goto L210
	}
L210:
	;
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v1126, int32(8637282), v760+int32(1984))
	mBase = m.M
	v1147 = m.ExcPending
	if v1147 != 0 {
		goto L4
	} else {
		goto L211
	}
L211:
	;
	v1149 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, v777, v1126, int32(8803903))
	mBase = m.M
	v1150 = m.ExcPending
	if v1150 != 0 {
		goto L4
	} else {
		goto L212
	}
L212:
	;
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 120, 4)))
	if v1085 == int32(0) {
		goto L215
	} else {
		goto L216
	}
L213:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v1149)
	mBase = m.M
	v1493 = m.ExcPending
	if v1493 != 0 {
		goto L4
	} else {
		goto L269
	}
L214:
	;
	v1425 = v760 + int32(656)
	base.MemoryFill(m, v1425, int32(0), int32(140))
	v1431 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1425)
	mBase = m.M
	v1432 = m.ExcPending
	if v1432 != 0 {
		goto L4
	} else {
		goto L261
	}
L215:
	;
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 28, 4)))
	v1156 = F_deflateInit_(m, v1154, int32(9))
	mBase = m.M
	v1157 = m.ExcPending
	if v1157 != 0 {
		goto L4
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	v1160 = int32(1)
	v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 4)))
	v1162 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v1161, v1149)
	mBase = m.M
	v1163 = m.ExcPending
	if v1163 != 0 {
		goto L4
	} else {
		goto L220
	}
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 2652, 4))) = v1156
	if v1156 != 0 {
		goto L214
	} else {
		goto L219
	}
L219:
	;
	goto L217
L220:
	;
	if v1162 == int32(0) {
		v1454 = v1162
		v1457 = v1160
		goto L213
	} else {
		goto L221
	}
L221:
	;
	if v1162 == int32(33) {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v1169 = v760 + int32(656)
	base.MemoryFill(m, v1169, int32(0), int32(140))
	v1175 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1169)
	mBase = m.M
	v1176 = m.ExcPending
	if v1176 != 0 {
		goto L4
	} else {
		goto L225
	}
L223:
	;
	v1317 = v1162
	goto L224
L224:
	;
	v1356 = v760 + int32(656)
	base.MemoryFill(m, v1356, int32(0), int32(140))
	v1362 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1356)
	mBase = m.M
	v1363 = m.ExcPending
	if v1363 != 0 {
		goto L4
	} else {
		goto L252
	}
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 0, 4))) = int32(8913554)
	goto L227
L226:
	;
	v1317 = v1253
	goto L224
L227:
	;
	v1179 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1175, v760)
	mBase = m.M
	v1180 = m.ExcPending
	if v1180 != 0 {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v1308 = int32(m.ExcTag)
	v1309 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v760
	v1312 = F__ZN2ib4warnD2Ev(m, v1175)
	mBase = m.M
	v1313 = m.ExcPending
	if v1313 != 0 {
		goto L4
	} else {
		goto L251
	}
L230:
	;
	goto L231
L231:
	;
	v1221 = F__ZN2ib4warnD2Ev(m, v1175)
	mBase = m.M
	v1222 = m.ExcPending
	if v1222 != 0 {
		goto L229
	} else {
		goto L233
	}
L233:
	;
	goto L234
L234:
	;
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 28, 4)))
	v1224 = F_deflateEnd(m, v1223)
	mBase = m.M
	v1225 = m.ExcPending
	if v1225 != 0 {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 2652, 4))) = v1248
	if v1248 != 0 {
		goto L214
	} else {
		goto L239
	}
L236:
	;
	goto L229
L237:
	;
	v1226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 28, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 48, 8))) = int64(0)
	v1229, v1229__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1226, int32(32), v1229, v1229__h)
	base.Simd_p_v128_store(m, v1226, int32(16), v1229, v1229__h)
	v1236 = int32(0)
	base.Simd_p_v128_store(m, v1226, v1236, v1229, v1229__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 36, 4))) = v1236
	v1240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 32, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 0, 1))) = uint8(v1236)
	v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1243)), 1496, 4))) = v1236
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 28, 4)))
	v1248 = F_deflateInit_(m, v1246, int32(9))
	mBase = m.M
	v1249 = m.ExcPending
	if v1249 != 0 {
		goto L236
	} else {
		goto L238
	}
L238:
	;
	goto L235
L239:
	;
	goto L240
L240:
	;
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 4)))
	v1253 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v1252, v1149)
	mBase = m.M
	v1254 = m.ExcPending
	if v1254 != 0 {
		goto L242
	} else {
		goto L243
	}
L241:
	;
	if v1253 == int32(0) {
		v1454 = v1253
		v1457 = v1160
		goto L213
	} else {
		goto L244
	}
L242:
	;
	goto L229
L243:
	;
	goto L241
L244:
	;
	if v1253 != int32(33) {
		goto L226
	} else {
		goto L245
	}
L245:
	;
	base.MemoryFill(m, v1221, int32(0), int32(140))
	goto L246
L246:
	;
	v1262 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1221)
	mBase = m.M
	v1263 = m.ExcPending
	if v1263 != 0 {
		goto L248
	} else {
		goto L249
	}
L247:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 0, 4))) = int32(8913554)
	v1266 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1262, v760)
	mBase = m.M
	v1267 = m.ExcPending
	if v1267 != 0 {
		goto L229
	} else {
		goto L250
	}
L248:
	;
	goto L229
L249:
	;
	goto L247
L250:
	;
	goto L231
L251:
	;
	{
		m.ExcTag = uint32(v1308)
		m.ExcVals[0] = uint64(v1309)
		m.ExcPending = 1
	}
	goto L4
L252:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 0, 4))) = int32(8896120)
	goto L253
L253:
	;
	v1366 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1362, v760)
	mBase = m.M
	v1367 = m.ExcPending
	if v1367 != 0 {
		goto L255
	} else {
		goto L256
	}
L254:
	;
	F__ZN2ib5errorD2Ev(m, v1362)
	mBase = m.M
	v1383 = m.ExcPending
	if v1383 != 0 {
		goto L4
	} else {
		goto L260
	}
L255:
	;
	v1375 = int32(m.ExcTag)
	v1376 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v760
	F__ZN2ib5errorD2Ev(m, v1362)
	mBase = m.M
	v1380 = m.ExcPending
	if v1380 != 0 {
		goto L4
	} else {
		goto L259
	}
L256:
	;
	v1368 = F__ZN2ib6loggerlsE7dberr_t(m, v1366, v1317)
	mBase = m.M
	v1369 = m.ExcPending
	if v1369 != 0 {
		goto L255
	} else {
		goto L257
	}
L257:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 0, 4))) = int32(8830259)
	v1372 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1368, v760)
	mBase = m.M
	v1373 = m.ExcPending
	if v1373 != 0 {
		goto L255
	} else {
		goto L258
	}
L258:
	;
	goto L254
L259:
	;
	{
		m.ExcTag = uint32(v1375)
		m.ExcVals[0] = uint64(v1376)
		m.ExcPending = 1
	}
	goto L4
L260:
	;
	v1454 = v1317
	v1457 = v1160
	goto L213
L261:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 0, 4))) = int32(8928068)
	goto L262
L262:
	;
	v1435 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1431, v760)
	mBase = m.M
	v1436 = m.ExcPending
	if v1436 != 0 {
		goto L264
	} else {
		goto L265
	}
L263:
	;
	F__ZN2ib5errorD2Ev(m, v1431)
	mBase = m.M
	v1449 = m.ExcPending
	if v1449 != 0 {
		goto L4
	} else {
		goto L268
	}
L264:
	;
	v1441 = int32(m.ExcTag)
	v1442 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v760
	F__ZN2ib5errorD2Ev(m, v1431)
	mBase = m.M
	v1446 = m.ExcPending
	if v1446 != 0 {
		goto L4
	} else {
		goto L267
	}
L265:
	;
	v1439 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v1435, v760+int32(2652))
	mBase = m.M
	v1440 = m.ExcPending
	if v1440 != 0 {
		goto L264
	} else {
		goto L266
	}
L266:
	;
	goto L263
L267:
	;
	{
		m.ExcTag = uint32(v1441)
		m.ExcVals[0] = uint64(v1442)
		m.ExcPending = 1
	}
	goto L4
L268:
	;
	v1454 = int32(11)
	v1457 = int32(0)
	goto L213
L269:
	;
	v1494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 120, 4)))
	v1495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1494)), 4, 4)))
	if base.Ui32(v1495) < base.Ui32(v899) {
		goto L270
	} else {
		goto L271
	}
L270:
	;
	v1498 = v1081 + int32(1)
	if v1498 != int32(6) {
		v1081 = v1498
		v1085 = v1457
		goto L205
	} else {
		goto L273
	}
L271:
	;
	goto L272
L272:
	;
	goto L206
L273:
	;
	goto L272
L274:
	;
	F__ZN2ib5errorD2Ev(m, v4218)
	mBase = m.M
	v4297 = m.ExcPending
	if v4297 != 0 {
		goto L4
	} else {
		goto L731
	}
L275:
	;
	v4291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4158)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4158)), 140, 4))) = v4291 + int32(1)
	v4300 = int32(0)
	v4301 = v4157
	v4302 = v4158
	v4316 = v4172
	v4318 = v4174
	v4327 = v4183
	v4332 = v4188
	v4333 = v4189
	goto L168
L276:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823405), int32(8702202), int32(935))
	mBase = m.M
	v4290 = m.ExcPending
	if v4290 != 0 {
		goto L4
	} else {
		goto L730
	}
L277:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759867), int32(8702202), int32(780))
	mBase = m.M
	v4285 = m.ExcPending
	if v4285 != 0 {
		goto L4
	} else {
		goto L729
	}
L278:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822985), int32(8702202), int32(784))
	mBase = m.M
	v4280 = m.ExcPending
	if v4280 != 0 {
		goto L4
	} else {
		goto L728
	}
L279:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823129), int32(8702202), int32(791))
	mBase = m.M
	v4275 = m.ExcPending
	if v4275 != 0 {
		goto L4
	} else {
		goto L727
	}
L280:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8763247), int32(8702202), int32(807))
	mBase = m.M
	v4270 = m.ExcPending
	if v4270 != 0 {
		goto L4
	} else {
		goto L726
	}
L281:
	;
	v1504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 0, 4)))
	if v1504 != 0 {
		goto L285
	} else {
		goto L286
	}
L282:
	;
	goto L283
L283:
	;
	v4263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 28, 4)))
	v4264 = F_deflateEnd(m, v4263)
	mBase = m.M
	v4265 = m.ExcPending
	if v4265 != 0 {
		goto L4
	} else {
		goto L725
	}
L284:
	;
	v1663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 120, 4)))
	v1664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1663)), 4, 4)))
	if v1664 == int32(0) {
		goto L311
	} else {
		goto L312
	}
L285:
	;
	v1620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 28, 4)))
	v1621 = F_deflateEnd(m, v1620)
	mBase = m.M
	v1622 = m.ExcPending
	if v1622 != 0 {
		goto L4
	} else {
		goto L310
	}
L286:
	;
	v1505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 4, 4)))
	if v1505 == int32(0) {
		goto L285
	} else {
		goto L287
	}
L287:
	;
	v1508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 28, 4)))
	v1509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 4, 4)))
	if v1509 != 0 {
		goto L276
	} else {
		goto L288
	}
L288:
	;
	v1510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 0, 4)))
	if v1510 != 0 {
		goto L277
	} else {
		goto L289
	}
L289:
	;
	v1512 = F_deflate(m, v1508, int32(4))
	mBase = m.M
	v1513 = m.ExcPending
	if v1513 != 0 {
		goto L4
	} else {
		goto L290
	}
L290:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 0, 4))) = v1512
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 12, 4)))
	v1518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1515+int32(8))), 0, 4)))
	if v1518 == int32(0) {
		goto L278
	} else {
		goto L291
	}
L291:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 24, 4))) = v1518 - int32(1)
	v1524 = v1512
	goto L293
L292:
	;
	v1604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 28, 4)))
	v1605 = F_deflateEnd(m, v1604)
	mBase = m.M
	v1606 = m.ExcPending
	if v1606 != 0 {
		goto L4
	} else {
		goto L308
	}
L293:
	;
	switch v1524 {
	case 0:
		goto L296
	case 1:
		goto L292
	default:
		goto L295
	}
L294:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8785866), int32(8702202), int32(804))
	mBase = m.M
	v1603 = m.ExcPending
	if v1603 != 0 {
		goto L4
	} else {
		goto L307
	}
L295:
	;
	goto L294
L296:
	;
	v1564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 28, 4)))
	v1565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 16, 4)))
	if v1565 != 0 {
		goto L279
	} else {
		goto L297
	}
L297:
	;
	v1567 = F___wrap_malloc(m, int32(337))
	mBase = m.M
	v1568 = m.ExcPending
	if v1568 != 0 {
		goto L4
	} else {
		goto L298
	}
L298:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1984, 4))) = v1567
	v1570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 12, 4)))
	v1571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570)), 8, 4)))
	v1572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570)), 12, 4)))
	if base.Ui32(v1572) <= base.Ui32(v1571) {
		goto L299
	} else {
		goto L300
	}
L299:
	;
	F__Z16ib_vector_resizeP11ib_vector_t(m, v1570)
	mBase = m.M
	v1575 = m.ExcPending
	if v1575 != 0 {
		goto L4
	} else {
		goto L302
	}
L300:
	;
	v1577 = v1571
	goto L301
L301:
	;
	v1578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570)), 16, 4)))
	if v1578 != 0 {
		goto L303
	} else {
		goto L304
	}
L302:
	;
	v1576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570)), 8, 4)))
	v1577 = v1576
	goto L301
L303:
	;
	v1579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570)), 4, 4)))
	base.MemoryCopy(m, v1579+v1578*v1577, v760+int32(1984), v1578)
	goto L305
L304:
	;
	goto L305
L305:
	;
	v1585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570)), 8, 4))) = v1585 + int32(1)
	v1589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1589)), 12, 4))) = v1567
	v1591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1591)), 16, 4))) = int32(336)
	v1594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 28, 4)))
	v1596 = F_deflate(m, v1594, int32(4))
	mBase = m.M
	v1597 = m.ExcPending
	if v1597 != 0 {
		goto L4
	} else {
		goto L306
	}
L306:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 0, 4))) = v1596
	v1524 = v1596
	goto L293
L307:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L308:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 0, 4))) = v1605
	if v1605 != 0 {
		goto L280
	} else {
		goto L309
	}
L309:
	;
	v1608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 28, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1608)), 48, 8))) = int64(0)
	v1611, v1611__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1608, int32(32), v1611, v1611__h)
	base.Simd_p_v128_store(m, v1608, int32(16), v1611, v1611__h)
	base.Simd_p_v128_store(m, v1608, int32(0), v1611, v1611__h)
	goto L284
L310:
	;
	goto L284
L311:
	;
	v1667 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1972, 4))) = v1667
	v1669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1968, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669)), 0, 1))) = uint8(v1667)
	v1672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 120, 4)))
	v1673 = v1672
	goto L313
L312:
	;
	v1673 = v1663
	goto L313
L313:
	;
	v1674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1673)), 20, 4)))
	if v1674 == int32(0) {
		goto L314
	} else {
		goto L315
	}
L314:
	;
	v1677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1673)), 28, 4)))
	v1678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1677)), 8, 4)))
	if v1678 == int32(0) {
		goto L317
	} else {
		goto L318
	}
L315:
	;
	goto L316
L316:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823263), int32(8702202), int32(1945))
	mBase = m.M
	v4262 = m.ExcPending
	if v4262 != 0 {
		goto L4
	} else {
		goto L724
	}
L317:
	;
	v1681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1677)), 20, 4)))
	if v1681 == int32(0) {
		goto L320
	} else {
		goto L321
	}
L318:
	;
	goto L319
L319:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823428), int32(8702202), int32(1946))
	mBase = m.M
	v4257 = m.ExcPending
	if v4257 != 0 {
		goto L4
	} else {
		goto L723
	}
L320:
	;
	v1684 = F_inflateInit_(m, v1677)
	mBase = m.M
	v1685 = m.ExcPending
	if v1685 != 0 {
		goto L4
	} else {
		goto L323
	}
L321:
	;
	goto L322
L322:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823200), int32(8702202), int32(1947))
	mBase = m.M
	v4252 = m.ExcPending
	if v4252 != 0 {
		goto L4
	} else {
		goto L722
	}
L323:
	;
	if v1684 == int32(0) {
		goto L324
	} else {
		goto L325
	}
L324:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1972, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1968, 4))) = v760 + int32(1312)
	v1693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 120, 4)))
	v1696 = F__ZL17fts_zip_read_wordP9fts_zip_tP12fts_string_t(m, v1693, v760+int32(1968))
	mBase = m.M
	v1697 = m.ExcPending
	if v1697 != 0 {
		goto L4
	} else {
		goto L329
	}
L325:
	;
	goto L326
L326:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8763279), int32(8702202), int32(1950))
	mBase = m.M
	v4247 = m.ExcPending
	if v4247 != 0 {
		goto L4
	} else {
		goto L721
	}
L327:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8632287), int32(8702202), int32(1743))
	mBase = m.M
	v4242 = m.ExcPending
	if v4242 != 0 {
		goto L4
	} else {
		goto L720
	}
L328:
	;
	v4195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4158)), 120, 4)))
	v4196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4195)), 4, 4)))
	if v4196 != 0 {
		v4300 = int32(0)
		v4301 = v4157
		v4302 = v4158
		v4316 = v4172
		v4318 = v4174
		v4327 = v4183
		v4332 = v4188
		v4333 = v4189
		goto L168
	} else {
		goto L709
	}
L329:
	;
	if v1696 == int32(0) {
		goto L330
	} else {
		goto L331
	}
L330:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 112, 4))) = int32(1)
	v4157 = v760
	v4158 = v761
	v4172 = v775
	v4174 = v777
	v4176 = v801
	v4183 = v786
	v4188 = v791
	v4189 = v792
	goto L328
L331:
	;
	goto L332
L332:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1980, 4))) = int32(0)
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 112, 4)))
	if v1704 != 0 {
		goto L327
	} else {
		goto L333
	}
L333:
	;
	v1705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 48, 4)))
	v1706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1984, 4))) = int32(0)
	v1712 = F__Z20fts_config_get_ulintP5trx_tP11fts_table_tPKcPm(m, v1706, v775, int32(8450256), v760+int32(1984))
	mBase = m.M
	v1713 = m.ExcPending
	if v1713 != 0 {
		goto L4
	} else {
		goto L334
	}
L334:
	;
	v1715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 1984, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27568112, 0, 4))) = v1715 * int32(1000)
	v1722 = m.G0
	v1724 = v1722 - int32(16)
	m.G0 = v1724
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1724)), 8, 8))) = int64(0)
	v1729 = int64(1000000000)
	v1732 = F___wasi_clock_time_get(m, int32(0), v1729, v1724+int32(8))
	mBase = m.M
	v1733 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1724)), 8, 8)))
	v1735 = base.I64_div_u_s(v1733, v1729)
	goto L337
L335:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 4, 4))) = int32(12392)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 0, 4))) = v761
	v1743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 112, 4)))
	if v1743 != 0 {
		v4157 = v760
		v4158 = v761
		v4172 = v775
		v4174 = v777
		v4176 = v801
		v4183 = v786
		v4188 = v791
		v4189 = v792
		goto L328
	} else {
		goto L339
	}
L337:
	;
	goto L338
L338:
	;
	m.G0 = v1724 + int32(16)
	goto L335
L339:
	;
	v1747 = v760
	v1748 = v761
	v1762 = v775
	v1764 = v777
	v1766 = v801
	v1773 = v786
	v1774 = v1705
	v1778 = v791
	v1779 = v792
	v1780 = v1735
	goto L340
L340:
	;
	v1784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1748)), 116, 4)))
	v1787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1784+int32(8))), 0, 4)))
	if v1787 == int32(0) {
		goto L348
	} else {
		goto L349
	}
L341:
	;
	v4149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4112)), 1980, 4)))
	if v4149 == int32(0) {
		v4157 = v4112
		v4158 = v4113
		v4172 = v4127
		v4174 = v4129
		v4176 = v4131
		v4183 = v4138
		v4188 = v4143
		v4189 = v4144
		goto L328
	} else {
		goto L707
	}
L342:
	;
	goto L341
L343:
	;
	v4106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4070)), 112, 4)))
	if v4106 == int32(0) {
		v1747 = v4069
		v1748 = v4070
		v1762 = v4084
		v1764 = v4086
		v1766 = v4088
		v1773 = v4095
		v1774 = v4096
		v1778 = v4100
		v1779 = v4101
		v1780 = v4102
		goto L340
	} else {
		goto L706
	}
L344:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3954)), 1496, 4))) = int32(0)
	v4069 = v3926
	v4070 = v3927
	v4084 = v3941
	v4086 = v3943
	v4088 = v3945
	v4095 = v3952
	v4096 = v3953
	v4100 = v3957
	v4101 = v3958
	v4102 = v3959
	goto L343
L345:
	;
	v4061 = F__ZN2ib4warnD2Ev(m, v3975)
	mBase = m.M
	v4062 = m.ExcPending
	if v4062 != 0 {
		goto L4
	} else {
		goto L705
	}
L346:
	;
	v4059 = F__ZN2ib4warnD2Ev(m, v3997)
	mBase = m.M
	v4060 = m.ExcPending
	if v4060 != 0 {
		goto L4
	} else {
		goto L704
	}
L347:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4021)), 112, 4))) = int32(1)
	v4112 = v4020
	v4113 = v4021
	v4127 = v4035
	v4129 = v4037
	v4131 = v4039
	v4138 = v4046
	v4143 = v4051
	v4144 = v4052
	goto L342
L348:
	;
	v1790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1748)), 0, 4)))
	v1791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1747)), 1968, 4)))
	v1792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1747)), 1972, 4)))
	v1793 = F__ZL16fts_select_indexPK15charset_info_stPKhm(m, v1774, v1791, v1792)
	mBase = m.M
	v1794 = m.ExcPending
	if v1794 != 0 {
		goto L4
	} else {
		goto L351
	}
L349:
	;
	goto L350
L350:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823843), int32(8702202), int32(1760))
	mBase = m.M
	v4016 = m.ExcPending
	if v4016 != 0 {
		goto L4
	} else {
		goto L703
	}
L351:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1747)), 8, 4))) = int32(0)
	v1801 = F__Z21fts_index_fetch_nodesP5trx_tPP10que_fork_tP11fts_table_tPK12fts_string_tP11fts_fetch_t(m, v1790, v1747+int32(1980), v1764, v1747+int32(1968), v1747)
	mBase = m.M
	v1802 = m.ExcPending
	if v1802 != 0 {
		goto L4
	} else {
		goto L352
	}
L352:
	;
	if v1801 == int32(0) {
		goto L353
	} else {
		goto L354
	}
L353:
	;
	v1805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1748)), 116, 4)))
	v1808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1805+int32(8))), 0, 4)))
	if v1808 != 0 {
		goto L357
	} else {
		goto L358
	}
L354:
	;
	v3925 = v1801
	v3926 = v1747
	v3927 = v1748
	v3941 = v1762
	v3943 = v1764
	v3945 = v1766
	v3952 = v1773
	v3953 = v1774
	v3954 = v1790
	v3957 = v1778
	v3958 = v1779
	v3959 = v1780
	goto L355
L355:
	;
	v3963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3927)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3963)), 8, 4))) = int32(0)
	switch v3925 - int32(16) {
	case 0:
		goto L689
	default:
		v4020 = v3926
		v4021 = v3927
		v4035 = v3941
		v4037 = v3943
		v4039 = v3945
		v4046 = v3952
		v4051 = v3957
		v4052 = v3958
		goto L347
	case 17:
		goto L690
	}
L356:
	;
	v3919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3227)), 0, 4)))
	v3921 = F__ZN5trx_t8rollbackEPKy(m, v3919, int32(0))
	mBase = m.M
	v3922 = m.ExcPending
	if v3922 != 0 {
		goto L4
	} else {
		goto L688
	}
L357:
	;
	v1813 = v1747
	v1814 = v1748
	v1828 = v1762
	v1830 = v1764
	v1832 = v1766
	v1835 = int32(0)
	v1839 = v1773
	v1840 = v1774
	v1841 = v1790
	v1844 = v1778
	v1845 = v1779
	v1846 = v1780
	v1847 = v1793
	v1848 = v1808
	goto L361
L358:
	;
	v3859 = v1747
	v3860 = v1748
	v3874 = v1762
	v3876 = v1764
	v3878 = v1766
	v3885 = v1773
	v3886 = v1774
	v3890 = v1778
	v3891 = v1779
	v3892 = v1780
	v3893 = v1793
	v3896 = v1805
	goto L359
L359:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3896)), 8, 4))) = int32(0)
	v3899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3860)), 112, 4)))
	if v3899 != 0 {
		v4112 = v3859
		v4113 = v3860
		v4127 = v3874
		v4129 = v3876
		v4131 = v3878
		v4138 = v3885
		v4143 = v3890
		v4144 = v3891
		goto L342
	} else {
		goto L681
	}
L360:
	;
	v3852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3816)), 0, 4)))
	F__Z20trx_commit_for_mysqlP5trx_t(m, v3852)
	mBase = m.M
	v3854 = m.ExcPending
	if v3854 != 0 {
		goto L4
	} else {
		goto L680
	}
L361:
	;
	v1850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1814)), 112, 4)))
	if v1850 != 0 {
		v3815 = v1813
		v3816 = v1814
		v3830 = v1828
		v3832 = v1830
		v3834 = v1832
		v3841 = v1839
		v3842 = v1840
		v3846 = v1844
		v3847 = v1845
		v3848 = v1846
		v3849 = v1847
		goto L360
	} else {
		goto L363
	}
L362:
	;
	if v3685 != 0 {
		goto L356
	} else {
		goto L679
	}
L363:
	;
	v1851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1814)), 116, 4)))
	v1852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1851)), 8, 4)))
	if base.Ui32(v1835) < base.Ui32(v1852) {
		goto L368
	} else {
		goto L369
	}
L364:
	;
	v3458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3416<<(uint(int32(3))%32)+int32(16857488))), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3227)), 40, 4))) = v3458
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v3243, v3226+int32(1984), int32(0))
	mBase = m.M
	v3464 = m.ExcPending
	if v3464 != 0 {
		goto L4
	} else {
		goto L615
	}
L365:
	;
	v3355 = F__Z17innobase_strnxfrmPK15charset_info_stPKhm(m, v3272, v3271, v3270)
	mBase = m.M
	v3356 = m.ExcPending
	if v3356 != 0 {
		goto L4
	} else {
		goto L604
	}
L366:
	;
	v3325 = v3226 + int32(1984)
	v3327 = int32(0)
	base.Simd_p_fx328(m, v3325)
	goto L599
L367:
	;
	switch v3273 - int32(95) {
	case 0, 2:
		goto L366
	default:
		goto L365
	}
L368:
	;
	v1854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1814)), 0, 4)))
	v1855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1851)), 4, 4)))
	v1856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1851)), 16, 4)))
	v1858 = v1855 + v1856*v1835
	v1859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 12, 4)))
	v1860 = int32(8)
	v1862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1859+v1860)), 0, 4)))
	v1863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1814)), 104, 4)))
	v1864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 0, 4)))
	v1866 = v1864 + v1860
	v1867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 0, 4)))
	if v1867 == int32(0) {
		goto L375
	} else {
		goto L376
	}
L369:
	;
	goto L370
L370:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8675994), int32(8574831), int32(130))
	mBase = m.M
	v3321 = m.ExcPending
	if v3321 != 0 {
		goto L4
	} else {
		goto L598
	}
L371:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8675994), int32(8574831), int32(130))
	mBase = m.M
	v3316 = m.ExcPending
	if v3316 != 0 {
		goto L4
	} else {
		goto L597
	}
L372:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8666889), int32(8702202), int32(1355))
	mBase = m.M
	v3311 = m.ExcPending
	if v3311 != 0 {
		goto L4
	} else {
		goto L596
	}
L373:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8819427), int32(8702202), int32(1113))
	mBase = m.M
	v3306 = m.ExcPending
	if v3306 != 0 {
		goto L4
	} else {
		goto L595
	}
L374:
	;
	v2178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 16, 4)))
	v2181 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v2178, int32(40), int32(128))
	mBase = m.M
	v2182 = m.ExcPending
	if v2182 != 0 {
		goto L4
	} else {
		goto L414
	}
L375:
	;
	v2145 = int32(-1)
	goto L374
L376:
	;
	goto L377
L377:
	;
	if v1862 == int32(0) {
		goto L371
	} else {
		goto L378
	}
L378:
	;
	v1873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1859)), 4, 4)))
	v1874 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1873)), 0, 8)))
	v1875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1859)), 16, 4)))
	v1880 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1873+v1875*(v1862-int32(1)))), 8, 8)))
	if base.Ui64(v1880) < base.Ui64(v1874) {
		goto L372
	} else {
		goto L379
	}
L379:
	;
	v1884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1864+int32(4))), 0, 4)))
	v1885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1814)), 108, 4)))
	if v1867 <= v1885 {
		goto L384
	} else {
		goto L385
	}
L380:
	;
	if v1867 <= v2091 {
		v2145 = v2098
		goto L374
	} else {
		goto L410
	}
L381:
	;
	v2086 = int32(1)
	v2087 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1884)), 0, 8)))
	if base.Ui64(v1880) < base.Ui64(v2087) {
		v2091 = v2086
		v2098 = v2053
		goto L380
	} else {
		goto L408
	}
L382:
	;
	v2036 = v2002 >> (uint(int32(31)) % 32)
	v2038 = v2002 ^ v2036 - v2036
	if v1867+int32(1) < v2038 {
		goto L373
	} else {
		goto L405
	}
L383:
	;
	if v1943 != v1944 {
		goto L395
	} else {
		goto L396
	}
L384:
	;
	v1943 = v1885
	v1944 = v1867
	goto L383
L385:
	;
	goto L386
L386:
	;
	v1887 = v1885
	v1888 = v1867
	goto L387
L387:
	;
	v1929 = (v1887 + v1888) >> (uint(int32(1)) % 32)
	v1933 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1884+v1929<<(uint(int32(3))%32))), 0, 8)))
	if base.Ui64(v1933) < base.Ui64(v1874) {
		goto L390
	} else {
		goto L391
	}
L388:
	;
	v1943 = v1940
	v1944 = v1941
	goto L383
L389:
	;
	if v1940 < v1941 {
		v1887 = v1940
		v1888 = v1941
		goto L387
	} else {
		goto L394
	}
L390:
	;
	v1940 = v1929 + int32(1)
	v1941 = v1888
	goto L389
L391:
	;
	goto L392
L392:
	;
	if base.Ui64(v1933) <= base.Ui64(v1874) {
		v2002 = v1929
		goto L382
	} else {
		goto L393
	}
L393:
	;
	v1940 = v1887
	v1941 = v1929 - int32(1)
	goto L389
L394:
	;
	goto L388
L395:
	;
	if v1943 != 0 {
		goto L402
	} else {
		goto L403
	}
L396:
	;
	if v1867 <= v1943 {
		goto L395
	} else {
		goto L397
	}
L397:
	;
	v1988 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1884+v1944<<(uint(int32(3))%32))), 0, 8)))
	if v1988 == v1874 {
		goto L398
	} else {
		goto L399
	}
L398:
	;
	v2002 = v1944
	goto L382
L399:
	;
	goto L400
L400:
	;
	if v1944 != 0 {
		goto L395
	} else {
		goto L401
	}
L401:
	;
	v2053 = int32(-1)
	goto L381
L402:
	;
	v1994 = int32(0) - v1943
	goto L404
L403:
	;
	v1994 = int32(-1)
	goto L404
L404:
	;
	v2002 = v1994
	goto L382
L405:
	;
	if int32(0) <= v2002 {
		v2145 = v2002
		goto L374
	} else {
		goto L406
	}
L406:
	;
	if v2038 != int32(1) {
		v2091 = v2038
		v2098 = v2002
		goto L380
	} else {
		goto L407
	}
L407:
	;
	v2053 = v2002
	goto L381
L408:
	;
	if base.Ui64(v2087) <= base.Ui64(v1874) {
		v2091 = v2086
		v2098 = v2053
		goto L380
	} else {
		goto L409
	}
L409:
	;
	v2145 = int32(0)
	goto L374
L410:
	;
	v2135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1884+v2091<<(uint(int32(3))%32))), 0, 8)))
	if base.Ui64(v1880) < base.Ui64(v2135) {
		goto L411
	} else {
		goto L412
	}
L411:
	;
	v2137 = v2098
	goto L413
L412:
	;
	v2137 = v2091
	goto L413
L413:
	;
	v2145 = v2137
	goto L374
L414:
	;
	if v1862 != 0 {
		goto L419
	} else {
		goto L420
	}
L415:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8675994), int32(8574831), int32(130))
	mBase = m.M
	v3301 = m.ExcPending
	if v3301 != 0 {
		goto L4
	} else {
		goto L594
	}
L416:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8610364), int32(8702202), int32(1415))
	mBase = m.M
	v3296 = m.ExcPending
	if v3296 != 0 {
		goto L4
	} else {
		goto L593
	}
L417:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760334), int32(8702202), int32(1409))
	mBase = m.M
	v3291 = m.ExcPending
	if v3291 != 0 {
		goto L4
	} else {
		goto L592
	}
L418:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8667313), int32(8702202), int32(1316))
	mBase = m.M
	v3286 = m.ExcPending
	if v3286 != 0 {
		goto L4
	} else {
		goto L591
	}
L419:
	;
	v2184 = int32(0)
	v2189 = v2184
	v2190 = v1813
	v2191 = v1814
	v2194 = v2145
	v2196 = v2184
	v2197 = int64(0)
	v2201 = v2181
	v2202 = v1858
	v2205 = v1828
	v2207 = v1830
	v2209 = v1832
	v2210 = v1864
	v2211 = v2184
	v2212 = v1835
	v2213 = v1862
	v2216 = v1839
	v2217 = v1840
	v2218 = v1841
	v2219 = v1854
	v2220 = v1866
	v2221 = v1844
	v2222 = v1845
	v2223 = v1846
	v2224 = v1847
	v2225 = v1848
	goto L422
L420:
	;
	v3226 = v1813
	v3227 = v1814
	v3237 = v2181
	v3238 = v1858
	v3241 = v1828
	v3243 = v1830
	v3245 = v1832
	v3248 = v1835
	v3252 = v1839
	v3253 = v1840
	v3254 = v1841
	v3255 = v1854
	v3257 = v1844
	v3258 = v1845
	v3259 = v1846
	v3260 = v1847
	v3261 = v1848
	goto L421
L421:
	;
	v3263 = F__Z16pars_info_createv(m)
	mBase = m.M
	v3264 = m.ExcPending
	if v3264 != 0 {
		goto L4
	} else {
		goto L587
	}
L422:
	;
	v2227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2202)), 12, 4)))
	v2228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2227)), 8, 4)))
	if base.Ui32(v2228) <= base.Ui32(v2211) {
		goto L415
	} else {
		goto L424
	}
L423:
	;
	v3226 = v3153
	v3227 = v3154
	v3237 = v3164
	v3238 = v3165
	v3241 = v3168
	v3243 = v3170
	v3245 = v3172
	v3248 = v3175
	v3252 = v3179
	v3253 = v3180
	v3254 = v3181
	v3255 = v3182
	v3257 = v3184
	v3258 = v3185
	v3259 = v3186
	v3260 = v3187
	v3261 = v3188
	goto L421
L424:
	;
	v2230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2227)), 4, 4)))
	v2231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2227)), 16, 4)))
	v2233 = v2230 + v2231*v2211
	if v2196 != 0 {
		goto L426
	} else {
		goto L427
	}
L425:
	;
	v2261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2233)), 24, 4)))
	v2262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2233)), 16, 4)))
	if v2189 != 0 {
		goto L437
	} else {
		goto L438
	}
L426:
	;
	v2234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2196)), 8, 8)))
	v2235 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2233)), 0, 8)))
	if base.Ui64(v2234) <= base.Ui64(v2235) {
		v2260 = v2196
		goto L425
	} else {
		goto L429
	}
L427:
	;
	goto L428
L428:
	;
	v2237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2201)), 8, 4)))
	v2238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2201)), 12, 4)))
	if base.Ui32(v2238) <= base.Ui32(v2237) {
		goto L430
	} else {
		goto L431
	}
L429:
	;
	goto L428
L430:
	;
	F__Z16ib_vector_resizeP11ib_vector_t(m, v2201)
	mBase = m.M
	v2241 = m.ExcPending
	if v2241 != 0 {
		goto L4
	} else {
		goto L433
	}
L431:
	;
	v2243 = v2237
	goto L432
L432:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2201)), 8, 4))) = v2243 + int32(1)
	v2247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2201)), 4, 4)))
	v2248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2201)), 16, 4)))
	v2250 = v2247 + v2248*v2243
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2250)), 32, 8))) = int64(0)
	v2253, v2253__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v2250, int32(16), v2253, v2253__h)
	base.Simd_p_v128_store(m, v2250, int32(0), v2253, v2253__h)
	v2260 = v2250
	goto L425
L433:
	;
	v2242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2201)), 8, 4)))
	v2243 = v2242
	goto L432
L434:
	;
	if base.Ui32(v3167) < base.Ui32(v3150) {
		goto L416
	} else {
		goto L572
	}
L435:
	;
	if v3109 == int32(0) {
		goto L417
	} else {
		goto L571
	}
L436:
	;
	v3105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2233)), 8, 8)))
	if v3075 != v3105 {
		goto L418
	} else {
		goto L570
	}
L437:
	;
	v2263 = v2189
	goto L439
L438:
	;
	v2263 = v2262
	goto L439
L439:
	;
	if base.Ui32(v2261) <= base.Ui32(v2263-v2262) {
		v3067 = v2263
		v3072 = v2194
		v3075 = v2197
		v3078 = v2262
		v3082 = v2261
		goto L436
	} else {
		goto L440
	}
L440:
	;
	v2266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 24, 4)))
	if base.Ui32(int32(65535)) < base.Ui32(v2266) {
		v3109 = v2263
		v3114 = v2194
		v3117 = v2197
		v3120 = v2262
		v3124 = v2261
		goto L435
	} else {
		goto L441
	}
L441:
	;
	v2271 = v2263
	v2276 = v2194
	v2279 = v2197
	v2280 = v2266
	v2282 = v2262
	v2286 = v2261
	goto L442
L442:
	;
	v2311 = int32(0)
	v2319 = int64(0)
	goto L444
L443:
	;
	v3150 = v3061
	v3152 = v3023
	v3153 = v2190
	v3154 = v2191
	v3157 = v3028
	v3160 = v3031
	v3163 = v3034
	v3164 = v2201
	v3165 = v2202
	v3167 = v3038
	v3168 = v2205
	v3170 = v2207
	v3172 = v2209
	v3173 = v2210
	v3175 = v2212
	v3176 = v2213
	v3179 = v2216
	v3180 = v2217
	v3181 = v2218
	v3182 = v2219
	v3183 = v2220
	v3184 = v2221
	v3185 = v2222
	v3186 = v2223
	v3187 = v2224
	v3188 = v2225
	goto L434
L444:
	;
	v2352 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2311+v2271)), 0, 1))))
	v2355 = base.I64_extend_i32_u(v2352 & int32(127))
	v2356 = v2319 | v2355
	v2360 = v2311 + int32(1)
	if int32(0) <= v2352 {
		v2311 = v2360
		v2319 = v2356 << (uint(int64(7)) % 64)
		goto L444
	} else {
		goto L446
	}
L445:
	;
	v2363 = int64(0)
	if v2276 < int32(0) {
		v2373 = v2363
		goto L447
	} else {
		goto L448
	}
L446:
	;
	goto L445
L447:
	;
	v2374 = v2271 + v2360
	if v2374 != v2282 {
		goto L455
	} else {
		goto L456
	}
L448:
	;
	v2366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2220)), 0, 4)))
	if v2366 <= v2276 {
		v2373 = v2363
		goto L447
	} else {
		goto L449
	}
L449:
	;
	v2368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2210)), 4, 4)))
	v2369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2210)), 16, 4)))
	v2372 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2368+v2369*v2276)), 0, 8)))
	v2373 = v2372
	goto L447
L450:
	;
	v3061 = v3023 - v3034
	if base.Ui32(v3038) <= base.Ui32(v3061) {
		v3067 = v3023
		v3072 = v3028
		v3075 = v3031
		v3078 = v3034
		v3082 = v3038
		goto L436
	} else {
		goto L568
	}
L451:
	;
	v2926 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2374)), 0, 1))))
	if v2926 == int32(0) {
		goto L561
	} else {
		goto L562
	}
L452:
	;
	v2498 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 8, 8)))
	v2500 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 0, 8)))
	if v2500 == int64(0) {
		goto L485
	} else {
		goto L486
	}
L453:
	;
	v2465 = v2276 + int32(1)
	v2468 = v2386
	goto L452
L454:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8667215), int32(8702202), int32(1274))
	mBase = m.M
	v2455 = m.ExcPending
	if v2455 != 0 {
		goto L4
	} else {
		goto L481
	}
L455:
	;
	v2380 = v2279 + v2356
	v2382 = base.B2i32(v2373 == int64(0))
	if v2373 == int64(0) {
		goto L459
	} else {
		goto L460
	}
L456:
	;
	if v2279 != int64(0) {
		goto L455
	} else {
		goto L457
	}
L457:
	;
	v2378 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2233)), 0, 8)))
	if v2356 != v2378 {
		goto L454
	} else {
		goto L458
	}
L458:
	;
	goto L455
L459:
	;
	if v2373 == int64(0) {
		goto L462
	} else {
		goto L463
	}
L460:
	;
	if v2373 != v2380 {
		goto L459
	} else {
		goto L461
	}
L461:
	;
	v2893 = v2276
	v2896 = v2373
	goto L451
L462:
	;
	v2465 = v2276
	v2468 = v2380
	goto L452
L463:
	;
	goto L464
L464:
	;
	if base.Ui64(v2380) <= base.Ui64(v2373) {
		goto L465
	} else {
		goto L466
	}
L465:
	;
	v2465 = v2276
	v2468 = v2380
	goto L452
L466:
	;
	goto L467
L467:
	;
	v2386 = v2279 + v2319 + v2355
	if v2276 < int32(-1) {
		goto L453
	} else {
		goto L468
	}
L468:
	;
	v2389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2220)), 0, 4)))
	v2391 = v2276 + int32(1)
	if v2391 < v2389 {
		goto L469
	} else {
		goto L470
	}
L469:
	;
	v2393 = v2389
	goto L471
L470:
	;
	v2393 = v2391
	goto L471
L471:
	;
	if v2389 <= v2391 {
		goto L472
	} else {
		goto L473
	}
L472:
	;
	v2465 = v2393
	v2468 = v2386
	goto L452
L473:
	;
	goto L474
L474:
	;
	v2395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2210)), 4, 4)))
	v2396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2210)), 16, 4)))
	v2399 = v2395 + v2396*v2391
	v2406 = v2391
	goto L475
L475:
	;
	v2439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2399)), 0, 8)))
	v2441 = base.B2i32(v2439 == int64(0))
	if base.B2i32(v2441 == int32(0))&base.B2i32(v2439 == v2386) != 0 {
		v2893 = v2406
		v2896 = v2386
		goto L451
	} else {
		goto L477
	}
L476:
	;
	v2465 = v2393
	v2468 = v2386
	goto L452
L477:
	;
	if v2439 == int64(0) {
		v2465 = v2406
		v2468 = v2386
		goto L452
	} else {
		goto L478
	}
L478:
	;
	if base.Ui64(v2386) <= base.Ui64(v2439) {
		v2465 = v2406
		v2468 = v2386
		goto L452
	} else {
		goto L479
	}
L479:
	;
	v2449 = v2406 + int32(1)
	if v2449 < v2389 {
		v2399 = v2399 + v2396
		v2406 = v2449
		goto L475
	} else {
		goto L480
	}
L480:
	;
	goto L476
L481:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L482:
	;
	v2706 = v2664 - v2271 + int32(1)
	v2707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 16, 4)))
	if v2707 == int32(0) {
		goto L510
	} else {
		goto L511
	}
L483:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823607), int32(8702202), int32(1155))
	mBase = m.M
	v2663 = m.ExcPending
	if v2663 != 0 {
		goto L4
	} else {
		goto L505
	}
L484:
	;
	v2525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2374)), 0, 1))))
	if v2525 == int32(0) {
		v2664 = v2374
		goto L482
	} else {
		goto L495
	}
L485:
	;
	if v2498 != int64(0) {
		goto L483
	} else {
		goto L488
	}
L486:
	;
	v2507 = v2498
	goto L487
L487:
	;
	v2508 = v2468 - v2507
	v2510 = v2508 & int64(4294967295)
	if base.Ui64(v2510) < base.Ui64(int64(128)) {
		v2524 = int32(1)
		goto L484
	} else {
		goto L489
	}
L488:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 0, 8))) = v2468
	v2507 = int64(0)
	goto L487
L489:
	;
	if base.Ui64(v2510) < base.Ui64(int64(16384)) {
		v2524 = int32(2)
		goto L484
	} else {
		goto L490
	}
L490:
	;
	if base.Ui64(v2510) < base.Ui64(int64(2097152)) {
		v2524 = int32(3)
		goto L484
	} else {
		goto L491
	}
L491:
	;
	if base.Ui64(v2510) < base.Ui64(int64(268435456)) {
		goto L492
	} else {
		goto L493
	}
L492:
	;
	v2523 = int32(4)
	goto L494
L493:
	;
	v2523 = int32(5)
	goto L494
L494:
	;
	v2524 = v2523
	goto L484
L495:
	;
	v2528 = v2374
	v2529 = v2525
	goto L496
L496:
	;
	v2569 = v2528 + int32(1)
	if int32(0) <= base.I32_extend8_s(v2529) {
		goto L498
	} else {
		goto L499
	}
L497:
	;
	v2664 = v2618
	goto L482
L498:
	;
	v2573 = v2569
	goto L501
L499:
	;
	v2618 = v2569
	goto L500
L500:
	;
	v2658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2618)), 0, 1))))
	if v2658 != 0 {
		v2528 = v2618
		v2529 = v2658
		goto L496
	} else {
		goto L504
	}
L501:
	;
	v2614 = v2573 + int32(1)
	v2615 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2573)), 0, 1))))
	if int32(0) <= v2615 {
		v2573 = v2614
		goto L501
	} else {
		goto L503
	}
L502:
	;
	v2618 = v2614
	goto L500
L503:
	;
	goto L502
L504:
	;
	goto L497
L505:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L506:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8698736), int32(8702202), int32(1220))
	mBase = m.M
	v2885 = m.ExcPending
	if v2885 != 0 {
		goto L4
	} else {
		goto L559
	}
L507:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823515), int32(8702202), int32(1184))
	mBase = m.M
	v2880 = m.ExcPending
	if v2880 != 0 {
		goto L4
	} else {
		goto L558
	}
L508:
	;
	v2754 = v2706 - v2360
	v2755 = v2750 + v2751
	if base.Ui64(int64(128)) <= base.Ui64(v2508) {
		goto L527
	} else {
		goto L528
	}
L509:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 28, 4))) = v2745
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 16, 4))) = v2743
	v2749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 24, 4)))
	v2750 = v2743
	v2751 = v2749
	goto L508
L510:
	;
	if v2280 != 0 {
		goto L507
	} else {
		goto L513
	}
L511:
	;
	goto L512
L512:
	;
	v2723 = v2664 + v2524 + (v2280 - v2271) - v2360 + int32(1)
	v2724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 28, 4)))
	if base.Ui32(v2723) <= base.Ui32(v2724) {
		v2750 = v2707
		v2751 = v2280
		goto L508
	} else {
		goto L518
	}
L513:
	;
	v2710 = int32(65536)
	v2712 = v2706 + v2524 - v2360
	if base.Ui32(v2712) <= base.Ui32(v2710) {
		goto L514
	} else {
		goto L515
	}
L514:
	;
	v2715 = v2710
	goto L516
L515:
	;
	v2715 = v2712
	goto L516
L516:
	;
	v2716 = F___wrap_malloc(m, v2715)
	mBase = m.M
	v2717 = m.ExcPending
	if v2717 != 0 {
		goto L4
	} else {
		goto L517
	}
L517:
	;
	v2743 = v2716
	v2745 = v2715
	goto L509
L518:
	;
	v2726 = F___wrap_malloc(m, v2723)
	mBase = m.M
	v2727 = m.ExcPending
	if v2727 != 0 {
		goto L4
	} else {
		goto L519
	}
L519:
	;
	v2728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 16, 4)))
	v2729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 24, 4)))
	if v2729 != 0 {
		goto L520
	} else {
		goto L521
	}
L520:
	;
	base.MemoryCopy(m, v2726, v2728, v2729)
	goto L522
L521:
	;
	goto L522
L522:
	;
	if v2728 == int32(0) {
		goto L524
	} else {
		goto L525
	}
L523:
	;
	v2743 = v2726
	v2745 = v2723
	goto L509
L524:
	;
	F_dlfree(m, v2728)
	mBase = m.M
	goto L523
L525:
	;
	v2734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v2734 == int32(0) {
		goto L524
	} else {
		goto L526
	}
L526:
	;
	v2738 = F_malloc_usable_size(m, v2728)
	mBase = m.M
	v2741 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v2738))
	goto L524
L527:
	;
	if base.Ui64(int64(16384)) <= base.Ui64(v2508) {
		goto L530
	} else {
		goto L531
	}
L528:
	;
	v2850 = v2755
	goto L529
L529:
	;
	v2853 = base.I32_wrap_i64(v2508) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2850)), 0, 1))) = uint8(v2853)
	if v2754 != 0 {
		goto L554
	} else {
		goto L555
	}
L530:
	;
	if base.Ui64(int64(2097152)) <= base.Ui64(v2508) {
		goto L533
	} else {
		goto L534
	}
L531:
	;
	v2841 = v2755
	goto L532
L532:
	;
	v2846 = int32(base.Ui32(base.I32_wrap_i64(v2508))>>(uint(int32(7))%32)) & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2841)), 0, 1))) = uint8(v2846)
	v2850 = v2841 + int32(1)
	goto L529
L533:
	;
	if base.Ui64(int64(268435456)) <= base.Ui64(v2508) {
		goto L536
	} else {
		goto L537
	}
L534:
	;
	v2832 = v2755
	goto L535
L535:
	;
	v2837 = int32(base.Ui32(base.I32_wrap_i64(v2508))>>(uint(int32(14))%32)) & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2832)), 0, 1))) = uint8(v2837)
	v2841 = v2832 + int32(1)
	goto L532
L536:
	;
	if base.Ui64(int64(34359738368)) <= base.Ui64(v2508) {
		goto L539
	} else {
		goto L540
	}
L537:
	;
	v2823 = v2755
	goto L538
L538:
	;
	v2828 = int32(base.Ui32(base.I32_wrap_i64(v2508))>>(uint(int32(21))%32)) & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2823)), 0, 1))) = uint8(v2828)
	v2832 = v2823 + int32(1)
	goto L535
L539:
	;
	if base.Ui64(int64(4398046511104)) <= base.Ui64(v2508) {
		goto L542
	} else {
		goto L543
	}
L540:
	;
	v2814 = v2755
	goto L541
L541:
	;
	v2819 = base.I32_wrap_i64(int64(base.Ui64(v2508)>>(uint(int64(28))%64))) & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2814)), 0, 1))) = uint8(v2819)
	v2823 = v2814 + int32(1)
	goto L538
L542:
	;
	if base.Ui64(int64(562949953421312)) <= base.Ui64(v2508) {
		goto L545
	} else {
		goto L546
	}
L543:
	;
	v2805 = v2755
	goto L544
L544:
	;
	v2810 = base.I32_wrap_i64(int64(base.Ui64(v2508)>>(uint(int64(35))%64))) & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2805)), 0, 1))) = uint8(v2810)
	v2814 = v2805 + int32(1)
	goto L541
L545:
	;
	if base.Ui64(int64(72057594037927936)) <= base.Ui64(v2508) {
		goto L548
	} else {
		goto L549
	}
L546:
	;
	v2796 = v2755
	goto L547
L547:
	;
	v2801 = base.I32_wrap_i64(int64(base.Ui64(v2508)>>(uint(int64(42))%64))) & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2796)), 0, 1))) = uint8(v2801)
	v2805 = v2796 + int32(1)
	goto L544
L548:
	;
	if v2508 < int64(0) {
		goto L551
	} else {
		goto L552
	}
L549:
	;
	v2787 = v2755
	goto L550
L550:
	;
	v2792 = base.I32_wrap_i64(int64(base.Ui64(v2508)>>(uint(int64(49))%64))) & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2787)), 0, 1))) = uint8(v2792)
	v2796 = v2787 + int32(1)
	goto L547
L551:
	;
	v2774 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2755)), 0, 1))) = uint8(v2774)
	v2778 = v2755 + v2774
	goto L553
L552:
	;
	v2778 = v2755
	goto L553
L553:
	;
	v2783 = base.I32_wrap_i64(int64(base.Ui64(v2508)>>(uint(int64(56))%64))) & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2778)), 0, 1))) = uint8(v2783)
	v2787 = v2778 + int32(1)
	goto L550
L554:
	;
	base.MemoryCopy(m, v2850+int32(1), v2374, v2754)
	goto L556
L555:
	;
	goto L556
L556:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 8, 8))) = v2468
	v2859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 24, 4)))
	v2865 = v2524 + v2859 + v2664 - v2271 - v2360 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 24, 4))) = v2865
	v2867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 28, 4)))
	if base.Ui32(v2867) < base.Ui32(v2865) {
		goto L506
	} else {
		goto L557
	}
L557:
	;
	v2869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 20, 4))) = v2869 + int32(1)
	v2874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2233)), 24, 4)))
	v2875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2233)), 16, 4)))
	v3023 = v2374 + v2754
	v3028 = v2465
	v3031 = v2468
	v3032 = v2865
	v3034 = v2875
	v3038 = v2874
	goto L450
L558:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L559:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L560:
	;
	v3023 = v2977 + int32(2)
	v3028 = v2893 + int32(1)
	v3031 = v2896
	v3032 = v2280
	v3034 = v2282
	v3038 = v2286
	goto L450
L561:
	;
	v2977 = v2374 - int32(1)
	goto L560
L562:
	;
	goto L563
L563:
	;
	v2936 = v2374
	goto L564
L564:
	;
	v2972 = v2936 + int32(1)
	v2973 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2936)), 0, 1))))
	if int32(0) <= v2973 {
		v2936 = v2972
		goto L564
	} else {
		goto L566
	}
L565:
	;
	v2977 = v2936
	goto L560
L566:
	;
	v2976 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2972)), 0, 1))))
	if v2976 != 0 {
		v2936 = v2972
		goto L564
	} else {
		goto L567
	}
L567:
	;
	goto L565
L568:
	;
	if base.Ui32(v3032) <= base.Ui32(int32(65535)) {
		v2271 = v3023
		v2276 = v3028
		v2279 = v3031
		v2280 = v3032
		v2282 = v3034
		v2286 = v3038
		goto L442
	} else {
		goto L569
	}
L569:
	;
	goto L443
L570:
	;
	v3109 = v3067
	v3114 = v3072
	v3117 = v3075
	v3120 = v3078
	v3124 = v3082
	goto L435
L571:
	;
	v3150 = v3109 - v3120
	v3152 = v3109
	v3153 = v2190
	v3154 = v2191
	v3157 = v3114
	v3160 = v3117
	v3163 = v3120
	v3164 = v2201
	v3165 = v2202
	v3167 = v3124
	v3168 = v2205
	v3170 = v2207
	v3172 = v2209
	v3173 = v2210
	v3175 = v2212
	v3176 = v2213
	v3179 = v2216
	v3180 = v2217
	v3181 = v2218
	v3182 = v2219
	v3183 = v2220
	v3184 = v2221
	v3185 = v2222
	v3186 = v2223
	v3187 = v2224
	v3188 = v2225
	goto L434
L572:
	;
	if v3150 == v3167 {
		goto L573
	} else {
		goto L574
	}
L573:
	;
	if v3163 == int32(0) {
		goto L577
	} else {
		goto L578
	}
L574:
	;
	v3212 = v3152
	v3213 = v3160
	v3214 = v2211
	goto L575
L575:
	;
	v3216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 24, 4)))
	if base.Ui32(v3216) < base.Ui32(int32(65536)) {
		goto L580
	} else {
		goto L581
	}
L576:
	;
	v3204 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2233)), 16, 4))) = v3204
	v3206 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2233)), 24, 8))) = v3206
	v3212 = v3204
	v3213 = v3206
	v3214 = v2211 + int32(1)
	goto L575
L577:
	;
	F_dlfree(m, v3163)
	mBase = m.M
	goto L576
L578:
	;
	v3195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v3195 == int32(0) {
		goto L577
	} else {
		goto L579
	}
L579:
	;
	v3199 = F_malloc_usable_size(m, v3163)
	mBase = m.M
	v3202 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v3199))
	goto L577
L580:
	;
	v3219 = v2260
	goto L582
L581:
	;
	v3219 = int32(0)
	goto L582
L582:
	;
	v3221 = base.B2i32(base.Ui32(v3214) < base.Ui32(v3176))
	if base.Ui32(v3214) < base.Ui32(v3176) {
		goto L583
	} else {
		goto L584
	}
L583:
	;
	v3222 = v3219
	goto L585
L584:
	;
	v3222 = int32(0)
	goto L585
L585:
	;
	if base.Ui32(v3214) < base.Ui32(v3176) {
		v2189 = v3212
		v2190 = v3153
		v2191 = v3154
		v2194 = v3157
		v2196 = v3222
		v2197 = v3213
		v2201 = v3164
		v2202 = v3165
		v2205 = v3168
		v2207 = v3170
		v2209 = v3172
		v2210 = v3173
		v2211 = v3214
		v2212 = v3175
		v2213 = v3176
		v2216 = v3179
		v2217 = v3180
		v2218 = v3181
		v2219 = v3182
		v2220 = v3183
		v2221 = v3184
		v2222 = v3185
		v2223 = v3186
		v2224 = v3187
		v2225 = v3188
		goto L422
	} else {
		goto L586
	}
L586:
	;
	goto L423
L587:
	;
	v3266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3238)), 0, 4)))
	v3267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3238)), 4, 4)))
	F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m, v3263, int32(8660565), v3266, v3267)
	mBase = m.M
	v3269 = m.ExcPending
	if v3269 != 0 {
		goto L4
	} else {
		goto L588
	}
L588:
	;
	v3270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3238)), 4, 4)))
	v3271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3238)), 0, 4)))
	v3272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3227)), 48, 4)))
	v3273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3272)), 0, 4)))
	if base.Ui32(int32(28)) < base.Ui32(v3273) {
		goto L367
	} else {
		goto L589
	}
L589:
	;
	if int32(1)<<(uint(v3273)%32)&int32(285749250) == int32(0) {
		goto L367
	} else {
		goto L590
	}
L590:
	;
	goto L366
L591:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L592:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L593:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L594:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L595:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L596:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L597:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L598:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L599:
	;
	v3336 = int32(0)
	if v3271 == v3336 {
		v3416 = v3336
		goto L364
	} else {
		goto L600
	}
L600:
	;
	if v3270 == int32(0) {
		v3416 = v3336
		goto L364
	} else {
		goto L601
	}
L601:
	;
	v3344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3272)), 104, 4)))
	v3345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3344)), 88, 4)))
	v3346 = m.T0[v3345].(func(*base.Module, int32, int32, int32) int32)(m, v3272, v3271, v3271+v3270)
	mBase = m.M
	v3347 = m.ExcPending
	if v3347 != 0 {
		goto L4
	} else {
		goto L602
	}
L602:
	;
	v3348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3272)), 108, 4)))
	v3349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3348)), 36, 4)))
	m.T0[v3349].(func(*base.Module, int32, int32, int32, int32))(m, v3226+int32(1984), v3272, v3271, v3346)
	mBase = m.M
	v3351 = m.ExcPending
	if v3351 != 0 {
		goto L4
	} else {
		goto L603
	}
L603:
	;
	v3352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3226)), 1984, 4)))
	v3354 = base.I32_rem_u_s(v3352, int32(6))
	v3416 = v3354
	goto L364
L604:
	;
	v3358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857488, 0, 4)))
	if v3358 == int32(0) {
		goto L605
	} else {
		goto L606
	}
L605:
	;
	v3416 = int32(-1)
	goto L364
L606:
	;
	goto L607
L607:
	;
	v3364 = v3358
	v3369 = int32(16857496)
	v3373 = int32(0)
	goto L608
L608:
	;
	if v3364 == v3355 {
		v3416 = v3373
		goto L364
	} else {
		goto L610
	}
L609:
	;
	v3416 = v3373
	goto L364
L610:
	;
	if base.Ui32(v3355) < base.Ui32(v3364) {
		goto L611
	} else {
		goto L612
	}
L611:
	;
	v3416 = v3373 - base.B2i32(v3373 != int32(0))
	goto L364
L612:
	;
	goto L613
L613:
	;
	v3411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3369)), 0, 4)))
	if v3411 != 0 {
		v3364 = v3411
		v3369 = v3369 + int32(8)
		v3373 = v3373 + int32(1)
		goto L608
	} else {
		goto L614
	}
L614:
	;
	goto L609
L615:
	;
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v3263, int32(8637282), v3226+int32(1984))
	mBase = m.M
	v3469 = m.ExcPending
	if v3469 != 0 {
		goto L4
	} else {
		goto L616
	}
L616:
	;
	v3471 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, v3243, v3263, int32(8802312))
	mBase = m.M
	v3472 = m.ExcPending
	if v3472 != 0 {
		goto L4
	} else {
		goto L617
	}
L617:
	;
	v3473 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v3255, v3471)
	mBase = m.M
	v3474 = m.ExcPending
	if v3474 != 0 {
		goto L4
	} else {
		goto L618
	}
L618:
	;
	if v3473 != 0 {
		goto L619
	} else {
		goto L620
	}
L619:
	;
	v3476 = v3226 + int32(656)
	base.MemoryFill(m, v3476, int32(0), int32(140))
	v3482 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v3476)
	mBase = m.M
	v3483 = m.ExcPending
	if v3483 != 0 {
		goto L4
	} else {
		goto L622
	}
L620:
	;
	goto L621
L621:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v3471)
	mBase = m.M
	v3511 = m.ExcPending
	if v3511 != 0 {
		goto L4
	} else {
		goto L631
	}
L622:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3226)), 2652, 4))) = int32(8896120)
	goto L623
L623:
	;
	v3488 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v3482, v3226+int32(2652))
	mBase = m.M
	v3489 = m.ExcPending
	if v3489 != 0 {
		goto L625
	} else {
		goto L626
	}
L624:
	;
	F__ZN2ib5errorD2Ev(m, v3482)
	mBase = m.M
	v3507 = m.ExcPending
	if v3507 != 0 {
		goto L4
	} else {
		goto L630
	}
L625:
	;
	v3499 = int32(m.ExcTag)
	v3500 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3226
	F__ZN2ib5errorD2Ev(m, v3482)
	mBase = m.M
	v3504 = m.ExcPending
	if v3504 != 0 {
		goto L4
	} else {
		goto L629
	}
L626:
	;
	v3490 = F__ZN2ib6loggerlsE7dberr_t(m, v3488, v3473)
	mBase = m.M
	v3491 = m.ExcPending
	if v3491 != 0 {
		goto L625
	} else {
		goto L627
	}
L627:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3226)), 2652, 4))) = int32(8828138)
	v3496 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v3490, v3226+int32(2652))
	mBase = m.M
	v3497 = m.ExcPending
	if v3497 != 0 {
		goto L625
	} else {
		goto L628
	}
L628:
	;
	goto L624
L629:
	;
	{
		m.ExcTag = uint32(v3499)
		m.ExcVals[0] = uint64(v3500)
		m.ExcPending = 1
	}
	goto L4
L630:
	;
	goto L621
L631:
	;
	v3512 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3226)), 2648, 4))) = v3512
	v3515 = v3237 + int32(8)
	v3516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3515)), 0, 4)))
	if v3516 == v3512 {
		v3642 = v3473
		goto L632
	} else {
		goto L633
	}
L632:
	;
	if v3642 == int32(0) {
		goto L660
	} else {
		goto L661
	}
L633:
	;
	v3521 = int32(0)
	v3522 = v3473
	v3525 = v3516
	goto L634
L634:
	;
	v3560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3237)), 4, 4)))
	v3561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3237)), 16, 4)))
	v3563 = v3560 + v3561*v3521
	if v3522 != 0 {
		v3608 = v3522
		goto L637
	} else {
		goto L638
	}
L635:
	;
	v3635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3226)), 2648, 4)))
	if v3635 == int32(0) {
		v3642 = v3629
		goto L632
	} else {
		goto L658
	}
L636:
	;
	v3633 = v3521 + int32(1)
	if base.Ui32(v3633) < base.Ui32(v3630) {
		v3521 = v3633
		v3522 = v3629
		v3525 = v3630
		goto L634
	} else {
		goto L657
	}
L637:
	;
	v3611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3563)), 16, 4)))
	if v3611 == int32(0) {
		goto L654
	} else {
		goto L655
	}
L638:
	;
	v3564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3563)), 16, 4)))
	if v3564 == int32(0) {
		goto L639
	} else {
		goto L640
	}
L639:
	;
	v3629 = int32(0)
	v3630 = v3525
	goto L636
L640:
	;
	goto L641
L641:
	;
	v3571 = F__Z14fts_write_nodeP5trx_tPP10que_fork_tP11fts_table_tP12fts_string_tP10fts_node_t(m, v3255, v3226+int32(2648), v3243, v3238, v3563)
	mBase = m.M
	v3572 = m.ExcPending
	if v3572 != 0 {
		goto L4
	} else {
		goto L642
	}
L642:
	;
	if v3571 == int32(0) {
		v3608 = int32(0)
		goto L637
	} else {
		goto L643
	}
L643:
	;
	v3576 = v3226 + int32(656)
	base.MemoryFill(m, v3576, int32(0), int32(140))
	v3582 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v3576)
	mBase = m.M
	v3583 = m.ExcPending
	if v3583 != 0 {
		goto L4
	} else {
		goto L644
	}
L644:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3226)), 2652, 4))) = int32(8896120)
	goto L645
L645:
	;
	v3588 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v3582, v3226+int32(2652))
	mBase = m.M
	v3589 = m.ExcPending
	if v3589 != 0 {
		goto L647
	} else {
		goto L648
	}
L646:
	;
	F__ZN2ib5errorD2Ev(m, v3582)
	mBase = m.M
	v3607 = m.ExcPending
	if v3607 != 0 {
		goto L4
	} else {
		goto L652
	}
L647:
	;
	v3599 = int32(m.ExcTag)
	v3600 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3226
	F__ZN2ib5errorD2Ev(m, v3582)
	mBase = m.M
	v3604 = m.ExcPending
	if v3604 != 0 {
		goto L4
	} else {
		goto L651
	}
L648:
	;
	v3590 = F__ZN2ib6loggerlsE7dberr_t(m, v3588, v3571)
	mBase = m.M
	v3591 = m.ExcPending
	if v3591 != 0 {
		goto L647
	} else {
		goto L649
	}
L649:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3226)), 2652, 4))) = int32(8828081)
	v3596 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v3590, v3226+int32(2652))
	mBase = m.M
	v3597 = m.ExcPending
	if v3597 != 0 {
		goto L647
	} else {
		goto L650
	}
L650:
	;
	goto L646
L651:
	;
	{
		m.ExcTag = uint32(v3599)
		m.ExcVals[0] = uint64(v3600)
		m.ExcPending = 1
	}
	goto L4
L652:
	;
	v3608 = v3571
	goto L637
L653:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3563)), 16, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3563)), 24, 8))) = int64(0)
	v3628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3515)), 0, 4)))
	v3629 = v3608
	v3630 = v3628
	goto L636
L654:
	;
	F_dlfree(m, v3611)
	mBase = m.M
	goto L653
L655:
	;
	v3615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v3615 == int32(0) {
		goto L654
	} else {
		goto L656
	}
L656:
	;
	v3619 = F_malloc_usable_size(m, v3611)
	mBase = m.M
	v3622 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v3619))
	goto L654
L657:
	;
	goto L635
L658:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v3635)
	mBase = m.M
	v3639 = m.ExcPending
	if v3639 != 0 {
		goto L4
	} else {
		goto L659
	}
L659:
	;
	v3642 = v3629
	goto L632
L660:
	;
	v3682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3227)), 0, 4)))
	v3683 = F__Z26fts_config_set_index_valueP5trx_tP12dict_index_tPKcP12fts_string_t(m, v3682, v3245, v3238)
	mBase = m.M
	v3684 = m.ExcPending
	if v3684 != 0 {
		goto L4
	} else {
		goto L663
	}
L661:
	;
	v3685 = v3642
	goto L662
L662:
	;
	v3686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3238)), 16, 4)))
	v3687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3686)), 12, 4)))
	v3688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3687)), 8, 4)))
	if v3688 != 0 {
		goto L664
	} else {
		goto L665
	}
L663:
	;
	v3685 = v3683
	goto L662
L664:
	;
	v3689 = v3688
	goto L667
L665:
	;
	goto L666
L666:
	;
	v3775 = m.G0
	v3777 = v3775 - int32(16)
	m.G0 = v3777
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3777)), 8, 8))) = int64(0)
	v3782 = int64(1000000000)
	v3785 = F___wasi_clock_time_get(m, int32(0), v3782, v3777+int32(8))
	mBase = m.M
	v3786 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3777)), 8, 8)))
	v3788 = base.I64_div_u_s(v3786, v3782)
	goto L673
L667:
	;
	v3729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3689)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v3687, v3689)
	mBase = m.M
	v3731 = m.ExcPending
	if v3731 != 0 {
		goto L4
	} else {
		goto L669
	}
L668:
	;
	goto L666
L669:
	;
	if v3729 != 0 {
		v3689 = v3729
		goto L667
	} else {
		goto L670
	}
L670:
	;
	goto L668
L671:
	;
	v3794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27568112, 0, 4)))
	if v3794 == int32(0) {
		goto L675
	} else {
		goto L676
	}
L673:
	;
	goto L674
L674:
	;
	m.G0 = v3777 + int32(16)
	goto L671
L675:
	;
	v3809 = v3248 + int32(1)
	if base.B2i32(v3685 == int32(0))&base.B2i32(base.Ui32(v3809) < base.Ui32(v3261)) != 0 {
		v1813 = v3226
		v1814 = v3227
		v1828 = v3241
		v1830 = v3243
		v1832 = v3245
		v1835 = v3809
		v1839 = v3252
		v1840 = v3253
		v1841 = v3254
		v1844 = v3257
		v1845 = v3258
		v1846 = v3259
		v1847 = v3260
		v1848 = v3261
		goto L361
	} else {
		goto L678
	}
L676:
	;
	v3798 = base.I32_wrap_i64(v3788 - v3259)
	if base.B2i32(int32(0) <= v3798)&base.B2i32(base.Ui32(v3798) <= base.Ui32(v3794)) != 0 {
		goto L675
	} else {
		goto L677
	}
L677:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3227)), 112, 4))) = int32(1)
	goto L675
L678:
	;
	goto L362
L679:
	;
	v3815 = v3226
	v3816 = v3227
	v3830 = v3241
	v3832 = v3243
	v3834 = v3245
	v3841 = v3252
	v3842 = v3253
	v3846 = v3257
	v3847 = v3258
	v3848 = v3259
	v3849 = v3260
	goto L360
L680:
	;
	v3855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3816)), 116, 4)))
	v3859 = v3815
	v3860 = v3816
	v3874 = v3830
	v3876 = v3832
	v3878 = v3834
	v3885 = v3841
	v3886 = v3842
	v3890 = v3846
	v3891 = v3847
	v3892 = v3848
	v3893 = v3849
	v3896 = v3855
	goto L359
L681:
	;
	v3900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3860)), 120, 4)))
	v3903 = F__ZL17fts_zip_read_wordP9fts_zip_tP12fts_string_t(m, v3900, v3859+int32(1968))
	mBase = m.M
	v3904 = m.ExcPending
	if v3904 != 0 {
		goto L4
	} else {
		goto L682
	}
L682:
	;
	if v3903 == int32(0) {
		v4020 = v3859
		v4021 = v3860
		v4035 = v3874
		v4037 = v3876
		v4039 = v3878
		v4046 = v3885
		v4051 = v3890
		v4052 = v3891
		goto L347
	} else {
		goto L683
	}
L683:
	;
	v3907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3859)), 1968, 4)))
	v3908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3859)), 1972, 4)))
	v3909 = F__ZL16fts_select_indexPK15charset_info_stPKhm(m, v3886, v3907, v3908)
	mBase = m.M
	v3910 = m.ExcPending
	if v3910 != 0 {
		goto L4
	} else {
		goto L684
	}
L684:
	;
	if v3909 == v3893 {
		v4069 = v3859
		v4070 = v3860
		v4084 = v3874
		v4086 = v3876
		v4088 = v3878
		v4095 = v3885
		v4096 = v3886
		v4100 = v3890
		v4101 = v3891
		v4102 = v3892
		goto L343
	} else {
		goto L685
	}
L685:
	;
	v3912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3859)), 1980, 4)))
	if v3912 == int32(0) {
		v4069 = v3859
		v4070 = v3860
		v4084 = v3874
		v4086 = v3876
		v4088 = v3878
		v4095 = v3885
		v4096 = v3886
		v4100 = v3890
		v4101 = v3891
		v4102 = v3892
		goto L343
	} else {
		goto L686
	}
L686:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v3912)
	mBase = m.M
	v3916 = m.ExcPending
	if v3916 != 0 {
		goto L4
	} else {
		goto L687
	}
L687:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3859)), 1980, 4))) = int32(0)
	v4069 = v3859
	v4070 = v3860
	v4084 = v3874
	v4086 = v3876
	v4088 = v3878
	v4095 = v3885
	v4096 = v3886
	v4100 = v3890
	v4101 = v3891
	v4102 = v3892
	goto L343
L688:
	;
	v3925 = v3685
	v3926 = v3226
	v3927 = v3227
	v3941 = v3241
	v3943 = v3243
	v3945 = v3245
	v3952 = v3252
	v3953 = v3253
	v3954 = v3254
	v3957 = v3257
	v3958 = v3258
	v3959 = v3259
	goto L355
L689:
	;
	v3991 = v3926 + int32(1984)
	base.MemoryFill(m, v3991, int32(0), int32(140))
	v3997 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v3991)
	mBase = m.M
	v3998 = m.ExcPending
	if v3998 != 0 {
		goto L4
	} else {
		goto L697
	}
L690:
	;
	v3969 = v3926 + int32(1984)
	base.MemoryFill(m, v3969, int32(0), int32(140))
	v3975 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v3969)
	mBase = m.M
	v3976 = m.ExcPending
	if v3976 != 0 {
		goto L4
	} else {
		goto L691
	}
L691:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3926)), 656, 4))) = int32(8913600)
	goto L692
L692:
	;
	v3981 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v3975, v3926+int32(656))
	mBase = m.M
	v3982 = m.ExcPending
	if v3982 != 0 {
		goto L694
	} else {
		goto L695
	}
L694:
	;
	v3983 = int32(m.ExcTag)
	v3984 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3926
	v3987 = F__ZN2ib4warnD2Ev(m, v3975)
	mBase = m.M
	v3988 = m.ExcPending
	if v3988 != 0 {
		goto L4
	} else {
		goto L696
	}
L695:
	;
	goto L345
L696:
	;
	{
		m.ExcTag = uint32(v3983)
		m.ExcVals[0] = uint64(v3984)
		m.ExcPending = 1
	}
	goto L4
L697:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3926)), 656, 4))) = int32(8913645)
	goto L698
L698:
	;
	v4003 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v3997, v3926+int32(656))
	mBase = m.M
	v4004 = m.ExcPending
	if v4004 != 0 {
		goto L700
	} else {
		goto L701
	}
L700:
	;
	v4005 = int32(m.ExcTag)
	v4006 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3926
	v4009 = F__ZN2ib4warnD2Ev(m, v3997)
	mBase = m.M
	v4010 = m.ExcPending
	if v4010 != 0 {
		goto L4
	} else {
		goto L702
	}
L701:
	;
	goto L346
L702:
	;
	{
		m.ExcTag = uint32(v4005)
		m.ExcVals[0] = uint64(v4006)
		m.ExcPending = 1
	}
	goto L4
L703:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L704:
	;
	goto L344
L705:
	;
	goto L344
L706:
	;
	v4112 = v4069
	v4113 = v4070
	v4127 = v4084
	v4129 = v4086
	v4131 = v4088
	v4138 = v4095
	v4143 = v4100
	v4144 = v4101
	goto L342
L707:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v4149)
	mBase = m.M
	v4153 = m.ExcPending
	if v4153 != 0 {
		goto L4
	} else {
		goto L708
	}
L708:
	;
	v4157 = v4112
	v4158 = v4113
	v4172 = v4127
	v4174 = v4129
	v4176 = v4131
	v4183 = v4138
	v4188 = v4143
	v4189 = v4144
	goto L328
L709:
	;
	v4197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4158)), 0, 4)))
	v4198 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4157)), 660, 4))) = v4198
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4157)), 2652, 1))) = uint8(v4198)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4157)), 656, 4))) = v4157 + int32(2652)
	v4207 = F__Z26fts_config_set_index_valueP5trx_tP12dict_index_tPKcP12fts_string_t(m, v4197, v4176, v4157+int32(656))
	mBase = m.M
	v4208 = m.ExcPending
	if v4208 != 0 {
		goto L4
	} else {
		goto L710
	}
L710:
	;
	if v4207 == int32(0) {
		goto L275
	} else {
		goto L711
	}
L711:
	;
	v4212 = v4157 + int32(1984)
	base.MemoryFill(m, v4212, int32(0), int32(140))
	v4218 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v4212)
	mBase = m.M
	v4219 = m.ExcPending
	if v4219 != 0 {
		goto L4
	} else {
		goto L712
	}
L712:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4157)), 0, 4))) = int32(8896120)
	goto L713
L713:
	;
	v4222 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v4218, v4157)
	mBase = m.M
	v4223 = m.ExcPending
	if v4223 != 0 {
		goto L715
	} else {
		goto L716
	}
L715:
	;
	v4231 = int32(m.ExcTag)
	v4232 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v4157
	F__ZN2ib5errorD2Ev(m, v4218)
	mBase = m.M
	v4236 = m.ExcPending
	if v4236 != 0 {
		goto L4
	} else {
		goto L719
	}
L716:
	;
	v4224 = F__ZN2ib6loggerlsE7dberr_t(m, v4222, v4207)
	mBase = m.M
	v4225 = m.ExcPending
	if v4225 != 0 {
		goto L715
	} else {
		goto L717
	}
L717:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4157)), 0, 4))) = int32(8914103)
	v4228 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v4224, v4157)
	mBase = m.M
	v4229 = m.ExcPending
	if v4229 != 0 {
		goto L715
	} else {
		goto L718
	}
L718:
	;
	goto L274
L719:
	;
	{
		m.ExcTag = uint32(v4231)
		m.ExcVals[0] = uint64(v4232)
		m.ExcPending = 1
	}
	goto L4
L720:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L721:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L722:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L723:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L724:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L725:
	;
	v4300 = v1454
	v4301 = v760
	v4302 = v761
	v4316 = v775
	v4318 = v777
	v4327 = v786
	v4332 = v791
	v4333 = v792
	goto L168
L726:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L727:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L728:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L729:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L730:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L731:
	;
	v4300 = v4207
	v4301 = v4157
	v4302 = v4158
	v4316 = v4172
	v4318 = v4174
	v4327 = v4183
	v4332 = v4188
	v4333 = v4189
	goto L168
L732:
	;
	goto L166
L733:
	;
	v4348 = v4301
	v4349 = v4302
	v4379 = v4332
	goto L164
L734:
	;
	v4391 = v4348
	v4392 = v4349
	v4422 = v4379
	goto L161
L735:
	;
	v4435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4392)), 104, 4)))
	v4436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4435)), 0, 4)))
	v4439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4436+int32(8))), 0, 4)))
	if v4439 == int32(0) {
		v4834 = v4428
		v4835 = v4391
		v4836 = v4392
		goto L122
	} else {
		goto L736
	}
L736:
	;
	v4443 = m.G0
	v4445 = v4443 - int32(1328)
	m.G0 = v4445
	v4447 = F__Z16pars_info_createv(m)
	mBase = m.M
	v4448 = m.ExcPending
	if v4448 != 0 {
		goto L4
	} else {
		goto L737
	}
L737:
	;
	v4449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4392)), 104, 4)))
	v4450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4449)), 0, 4)))
	v4453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4450+int32(8))), 0, 4)))
	if v4453 != 0 {
		goto L740
	} else {
		goto L741
	}
L738:
	;
	m.G0 = v4445 + int32(1328)
	v4834 = v4785
	v4835 = v4391
	v4836 = v4392
	goto L122
L739:
	;
	v4781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4392)), 0, 4)))
	v4783 = F__ZN5trx_t8rollbackEPKy(m, v4781, int32(0))
	mBase = m.M
	v4784 = m.ExcPending
	if v4784 != 0 {
		goto L4
	} else {
		goto L774
	}
L740:
	;
	v4454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4450)), 4, 4)))
	v4455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4454)), 0, 8)))
	v4456 = int64(56)
	v4458 = int64(65280)
	v4460 = int64(40)
	v4463 = int64(16711680)
	v4465 = int64(24)
	v4467 = int64(4278190080)
	v4469 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4445)), 8, 8))) = v4455<<(uint(v4456)%64) | v4455&v4458<<(uint(v4460)%64) | (v4455&v4463<<(uint(v4465)%64) | v4455&v4467<<(uint(v4469)%64)) | (int64(base.Ui64(v4455)>>(uint(v4469)%64))&v4467 | int64(base.Ui64(v4455)>>(uint(v4465)%64))&v4463 | (int64(base.Ui64(v4455)>>(uint(v4460)%64))&v4458 | int64(base.Ui64(v4455)>>(uint(v4456)%64))))
	F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy(m, v4447, int32(8817033), v4445+int32(8))
	mBase = m.M
	v4496 = m.ExcPending
	if v4496 != 0 {
		goto L4
	} else {
		goto L743
	}
L741:
	;
	goto L742
L742:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823046), int32(8702202), int32(2000))
	mBase = m.M
	v4740 = m.ExcPending
	if v4740 != 0 {
		goto L4
	} else {
		goto L773
	}
L743:
	;
	F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy(m, v4447, int32(8815268), v4445+int32(8))
	mBase = m.M
	v4501 = m.ExcPending
	if v4501 != 0 {
		goto L4
	} else {
		goto L744
	}
L744:
	;
	v4503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637436, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4392)), 80, 4))) = v4503
	v4506 = v4392 + int32(56)
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v4506, v4445+int32(672), int32(0))
	mBase = m.M
	v4511 = m.ExcPending
	if v4511 != 0 {
		goto L4
	} else {
		goto L745
	}
L745:
	;
	v4513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637436, 0, 4)))
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v4447, v4513, v4445+int32(672))
	mBase = m.M
	v4517 = m.ExcPending
	if v4517 != 0 {
		goto L4
	} else {
		goto L746
	}
L746:
	;
	v4519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637440, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4392)), 80, 4))) = v4519
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v4506, v4445+int32(16), int32(0))
	mBase = m.M
	v4525 = m.ExcPending
	if v4525 != 0 {
		goto L4
	} else {
		goto L747
	}
L747:
	;
	v4527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637440, 0, 4)))
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v4447, v4527, v4445+int32(16))
	mBase = m.M
	v4531 = m.ExcPending
	if v4531 != 0 {
		goto L4
	} else {
		goto L748
	}
L748:
	;
	v4534 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, int32(0), v4447, int32(8945165))
	mBase = m.M
	v4535 = m.ExcPending
	if v4535 != 0 {
		goto L4
	} else {
		goto L749
	}
L749:
	;
	v4536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4392)), 104, 4)))
	v4537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4536)), 0, 4)))
	v4540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4537+int32(8))), 0, 4)))
	if v4540 == int32(0) {
		goto L750
	} else {
		goto L751
	}
L750:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v4534)
	mBase = m.M
	v4692 = m.ExcPending
	if v4692 != 0 {
		goto L4
	} else {
		goto L762
	}
L751:
	;
	v4543 = v4537
	v4548 = int32(0)
	goto L752
L752:
	;
	v4583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4543)), 4, 4)))
	v4584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4543)), 16, 4)))
	v4587 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4583+v4584*v4548)), 0, 8)))
	v4588 = int64(56)
	v4590 = int64(65280)
	v4592 = int64(40)
	v4595 = int64(16711680)
	v4597 = int64(24)
	v4599 = int64(4278190080)
	v4601 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4445)), 8, 8))) = v4587<<(uint(v4588)%64) | v4587&v4590<<(uint(v4592)%64) | (v4587&v4595<<(uint(v4597)%64) | v4587&v4599<<(uint(v4601)%64)) | (int64(base.Ui64(v4587)>>(uint(v4601)%64))&v4599 | int64(base.Ui64(v4587)>>(uint(v4597)%64))&v4595 | (int64(base.Ui64(v4587)>>(uint(v4592)%64))&v4590 | int64(base.Ui64(v4587)>>(uint(v4588)%64))))
	F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy(m, v4447, int32(8817033), v4445+int32(8))
	mBase = m.M
	v4628 = m.ExcPending
	if v4628 != 0 {
		goto L4
	} else {
		goto L755
	}
L753:
	;
	v4645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4392)), 0, 4)))
	v4647 = F__ZN5trx_t8rollbackEPKy(m, v4645, int32(0))
	mBase = m.M
	v4648 = m.ExcPending
	if v4648 != 0 {
		goto L4
	} else {
		goto L760
	}
L754:
	;
	goto L753
L755:
	;
	F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy(m, v4447, int32(8815268), v4445+int32(8))
	mBase = m.M
	v4633 = m.ExcPending
	if v4633 != 0 {
		goto L4
	} else {
		goto L756
	}
L756:
	;
	v4634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4392)), 0, 4)))
	v4635 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v4634, v4534)
	mBase = m.M
	v4636 = m.ExcPending
	if v4636 != 0 {
		goto L4
	} else {
		goto L757
	}
L757:
	;
	if v4635 != 0 {
		goto L754
	} else {
		goto L758
	}
L758:
	;
	v4638 = v4548 + int32(1)
	v4639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4392)), 104, 4)))
	v4640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4639)), 0, 4)))
	v4643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4640+int32(8))), 0, 4)))
	if base.Ui32(v4638) < base.Ui32(v4643) {
		v4543 = v4640
		v4548 = v4638
		goto L752
	} else {
		goto L759
	}
L759:
	;
	goto L750
L760:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v4534)
	mBase = m.M
	v4650 = m.ExcPending
	if v4650 != 0 {
		goto L4
	} else {
		goto L761
	}
L761:
	;
	v4741 = v4635
	goto L739
L762:
	;
	v4693 = F__Z16pars_info_createv(m)
	mBase = m.M
	v4694 = m.ExcPending
	if v4694 != 0 {
		goto L4
	} else {
		goto L763
	}
L763:
	;
	v4696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637424, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4392)), 80, 4))) = v4696
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v4506, v4445+int32(672), int32(0))
	mBase = m.M
	v4702 = m.ExcPending
	if v4702 != 0 {
		goto L4
	} else {
		goto L764
	}
L764:
	;
	v4704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637424, 0, 4)))
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v4693, v4704, v4445+int32(672))
	mBase = m.M
	v4708 = m.ExcPending
	if v4708 != 0 {
		goto L4
	} else {
		goto L765
	}
L765:
	;
	v4710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637428, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4392)), 80, 4))) = v4710
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v4506, v4445+int32(16), int32(0))
	mBase = m.M
	v4716 = m.ExcPending
	if v4716 != 0 {
		goto L4
	} else {
		goto L766
	}
L766:
	;
	v4718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637428, 0, 4)))
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v4693, v4718, v4445+int32(16))
	mBase = m.M
	v4722 = m.ExcPending
	if v4722 != 0 {
		goto L4
	} else {
		goto L767
	}
L767:
	;
	v4725 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, int32(0), v4693, int32(8938721))
	mBase = m.M
	v4726 = m.ExcPending
	if v4726 != 0 {
		goto L4
	} else {
		goto L768
	}
L768:
	;
	v4727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4392)), 0, 4)))
	v4728 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v4727, v4725)
	mBase = m.M
	v4729 = m.ExcPending
	if v4729 != 0 {
		goto L4
	} else {
		goto L769
	}
L769:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v4725)
	mBase = m.M
	v4731 = m.ExcPending
	if v4731 != 0 {
		goto L4
	} else {
		goto L770
	}
L770:
	;
	if v4728 != 0 {
		v4741 = v4728
		goto L739
	} else {
		goto L771
	}
L771:
	;
	v4732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4392)), 0, 4)))
	F__Z20trx_commit_for_mysqlP5trx_t(m, v4732)
	mBase = m.M
	v4734 = m.ExcPending
	if v4734 != 0 {
		goto L4
	} else {
		goto L772
	}
L772:
	;
	v4785 = int32(0)
	goto L738
L773:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L774:
	;
	v4785 = v4741
	goto L738
L775:
	;
	v4834 = v4300
	v4835 = v4301
	v4836 = v4302
	goto L122
L776:
	;
	v4877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4836)), 0, 4)))
	F__ZN5trx_t4freeEv(m, v4877)
	mBase = m.M
	v4879 = m.ExcPending
	if v4879 != 0 {
		goto L4
	} else {
		goto L777
	}
L777:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4836)), 0, 4))) = int32(0)
	v4882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4836)), 104, 4)))
	v4883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4882)), 4, 4)))
	v4884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4883)), 12, 4)))
	v4885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4884)), 8, 4)))
	if v4885 != 0 {
		goto L778
	} else {
		goto L779
	}
L778:
	;
	v4886 = v4885
	goto L781
L779:
	;
	goto L780
L780:
	;
	v4969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4836)), 132, 4)))
	if v4969 != 0 {
		goto L785
	} else {
		goto L786
	}
L781:
	;
	v4926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4886)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v4884, v4886)
	mBase = m.M
	v4928 = m.ExcPending
	if v4928 != 0 {
		goto L4
	} else {
		goto L783
	}
L782:
	;
	goto L780
L783:
	;
	if v4926 != 0 {
		v4886 = v4926
		goto L781
	} else {
		goto L784
	}
L784:
	;
	goto L782
L785:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v4969)
	mBase = m.M
	v4971 = m.ExcPending
	if v4971 != 0 {
		goto L4
	} else {
		goto L788
	}
L786:
	;
	goto L787
L787:
	;
	v4974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4836)), 128, 4)))
	if v4974 != 0 {
		goto L789
	} else {
		goto L790
	}
L788:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4836)), 132, 4))) = int32(0)
	goto L787
L789:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v4974)
	mBase = m.M
	v4976 = m.ExcPending
	if v4976 != 0 {
		goto L4
	} else {
		goto L792
	}
L790:
	;
	goto L791
L791:
	;
	v4979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4836)), 124, 4)))
	if v4979 != 0 {
		goto L793
	} else {
		goto L794
	}
L792:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4836)), 128, 4))) = int32(0)
	goto L791
L793:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v4979)
	mBase = m.M
	v4981 = m.ExcPending
	if v4981 != 0 {
		goto L4
	} else {
		goto L796
	}
L794:
	;
	goto L795
L795:
	;
	v4984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4836)), 136, 4)))
	if v4984 != 0 {
		goto L797
	} else {
		goto L798
	}
L796:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4836)), 124, 4))) = int32(0)
	goto L795
L797:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v4984)
	mBase = m.M
	v4986 = m.ExcPending
	if v4986 != 0 {
		goto L4
	} else {
		goto L800
	}
L798:
	;
	goto L799
L799:
	;
	v4989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4836)), 8, 4)))
	if v4989 == int32(0) {
		goto L802
	} else {
		goto L803
	}
L800:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4836)), 136, 4))) = int32(0)
	goto L799
L801:
	;
	v5002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4873)), 8, 4)))
	if v5002 == int32(0) {
		v5050 = v4834
		v5051 = v4835
		goto L1
	} else {
		goto L805
	}
L802:
	;
	F_dlfree(m, v4989)
	mBase = m.M
	goto L801
L803:
	;
	v4993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v4993 == int32(0) {
		goto L802
	} else {
		goto L804
	}
L804:
	;
	v4997 = F_malloc_usable_size(m, v4989)
	mBase = m.M
	v5000 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v4997))
	goto L802
L805:
	;
	v5005 = v5002
	goto L806
L806:
	;
	v5045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5005)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v4873, v5005)
	mBase = m.M
	v5047 = m.ExcPending
	if v5047 != 0 {
		goto L4
	} else {
		goto L808
	}
L807:
	;
	v5050 = v4834
	v5051 = v4835
	goto L1
L808:
	;
	if v5045 != 0 {
		v5005 = v5045
		goto L806
	} else {
		goto L809
	}
L809:
	;
	goto L807
}
