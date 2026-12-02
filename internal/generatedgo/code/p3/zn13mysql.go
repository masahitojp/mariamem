package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13MYSQL_BIN_LOG17is_query_in_unionEP3THDx(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int64
	_ = v6
	var v9 int32
	_ = v9
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10544, 1))))
	if v3 == int32(1) {
		v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10552, 8)))
		v9 = base.B2i32(v6 <= l1)
	} else {
		v9 = int32(0)
	}
	return v9
}
func F__ZN13MYSQL_BIN_LOG4openEPKcS1_m10cache_typembbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v121 int32
	_ = v121
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int64
	_ = v184
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int64
	_ = v193
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int64
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int64
	_ = v275
	var v286 int32
	_ = v286
	var v299 int64
	_ = v299
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int64
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v339 int64
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v354 int64
	_ = v354
	var v360 int64
	_ = v360
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v385 int64
	_ = v385
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int64
	_ = v397
	var v408 int32
	_ = v408
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v494 int32
	_ = v494
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v605, v605__h uint64
	_, _ = v605, v605__h
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v628 int32
	_ = v628
	var v640 int32
	_ = v640
	var v667 int32
	_ = v667
	var v692 int32
	_ = v692
	var v693 int64
	_ = v693
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v750 int64
	_ = v750
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v758 int32
	_ = v758
	var v760 int64
	_ = v760
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v771 int64
	_ = v771
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v814 int32
	_ = v814
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v848 int32
	_ = v848
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v901 int32
	_ = v901
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v922 int32
	_ = v922
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v940 int32
	_ = v940
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v956 int32
	_ = v956
	var v960 int32
	_ = v960
	var v962 int32
	_ = v962
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v973 int32
	_ = v973
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v997 int32
	_ = v997
	var v998, v998__h uint64
	_, _ = v998, v998__h
	var v1003 int32
	_ = v1003
	var v1006 int32
	_ = v1006
	var v1011 int32
	_ = v1011
	var v1021 int32
	_ = v1021
	var v1049 int32
	_ = v1049
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1062 int32
	_ = v1062
	var v1065 int32
	_ = v1065
	var v1066 int64
	_ = v1066
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1079 int32
	_ = v1079
	var v1080 int64
	_ = v1080
	var v1086 int32
	_ = v1086
	var v1090 int32
	_ = v1090
	var v1093 int64
	_ = v1093
	var v1097 int32
	_ = v1097
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1113 int32
	_ = v1113
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1133 int32
	_ = v1133
	var v1138 int32
	_ = v1138
	var v1139 int64
	_ = v1139
	var v1145 int32
	_ = v1145
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1151 int64
	_ = v1151
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1157 int32
	_ = v1157
	var v1163 int32
	_ = v1163
	var v1168 int32
	_ = v1168
	var v1169 int64
	_ = v1169
	var v1173 int32
	_ = v1173
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1192 int32
	_ = v1192
	var v1212 int32
	_ = v1212
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1236 int32
	_ = v1236
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1250 int32
	_ = v1250
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1265 int32
	_ = v1265
	var v1268 int32
	_ = v1268
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1272 int32
	_ = v1272
	var v1273 int64
	_ = v1273
	var v1276 int32
	_ = v1276
	var v1277 int32
	_ = v1277
	var v1284 int32
	_ = v1284
	var v1303 int32
	_ = v1303
	var v1304 int64
	_ = v1304
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1312 int64
	_ = v1312
	var v1313 int64
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1322 int32
	_ = v1322
	var v1323 int32
	_ = v1323
	var v1346 int32
	_ = v1346
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1351 int32
	_ = v1351
	var v1357 int32
	_ = v1357
	var v1360 int32
	_ = v1360
	var v1363 int32
	_ = v1363
	var v1369 int32
	_ = v1369
	var v1375 int32
	_ = v1375
	var v1381 int32
	_ = v1381
	var v1402 int32
	_ = v1402
	var v1405 int32
	_ = v1405
	var v1410 int32
	_ = v1410
	var v1411 int32
	_ = v1411
	var v1413 int32
	_ = v1413
	var v1415 int32
	_ = v1415
	var v1416 int32
	_ = v1416
	var v1418 int32
	_ = v1418
	var v1419 int32
	_ = v1419
	var v1420 int64
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1422 int64
	_ = v1422
	var v1428 int32
	_ = v1428
	var v1431 int32
	_ = v1431
	var v1433 int32
	_ = v1433
	var v1434 int32
	_ = v1434
	var v1435 int64
	_ = v1435
	var v1436 int32
	_ = v1436
	var v1438 int32
	_ = v1438
	var v1440 int32
	_ = v1440
	var v1445 int32
	_ = v1445
	var v1448 int32
	_ = v1448
	var v1449 int32
	_ = v1449
	var v1451 int32
	_ = v1451
	var v1453 int32
	_ = v1453
	var v1457 int32
	_ = v1457
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1466 int32
	_ = v1466
	var v1467 int32
	_ = v1467
	var v1471 int32
	_ = v1471
	var v1473 int32
	_ = v1473
	var v1476 int32
	_ = v1476
	var v1479 int32
	_ = v1479
	var v1480 int32
	_ = v1480
	var v1485 int32
	_ = v1485
	var v1488 int32
	_ = v1488
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1498 int64
	_ = v1498
	var v1504 int32
	_ = v1504
	var v1505 int32
	_ = v1505
	var v1509 int64
	_ = v1509
	var v1517 int32
	_ = v1517
	var v1541 int32
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1548 int32
	_ = v1548
	var v1549 int32
	_ = v1549
	var v1551 int64
	_ = v1551
	var v1552 int32
	_ = v1552
	var v1556 int32
	_ = v1556
	var v1557 int32
	_ = v1557
	var v1582 int32
	_ = v1582
	var v1584 int32
	_ = v1584
	var v1585 int32
	_ = v1585
	var v1611 int32
	_ = v1611
	var v1612 int32
	_ = v1612
	var v1638 int32
	_ = v1638
	var v1640 int32
	_ = v1640
	var v1641 int32
	_ = v1641
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1649 int32
	_ = v1649
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1655 int32
	_ = v1655
	var v1659 int32
	_ = v1659
	var v1660 int32
	_ = v1660
	var v1664 int32
	_ = v1664
	var v1665 int32
	_ = v1665
	var v1666 int32
	_ = v1666
	var v1667 int32
	_ = v1667
	var v1669 int32
	_ = v1669
	var v1670 int32
	_ = v1670
	var v1673 int32
	_ = v1673
	var v1674 int32
	_ = v1674
	var v1675 int32
	_ = v1675
	var v1676 int32
	_ = v1676
	var v1677 int32
	_ = v1677
	var v1681 int32
	_ = v1681
	var v1682 int32
	_ = v1682
	var v1683 int32
	_ = v1683
	var v1684 int32
	_ = v1684
	var v1686 int32
	_ = v1686
	var v1687 int32
	_ = v1687
	var v1691 int32
	_ = v1691
	var v1693 int32
	_ = v1693
	var v1696 int32
	_ = v1696
	var v1699 int32
	_ = v1699
	var v1700 int32
	_ = v1700
	var v1705 int32
	_ = v1705
	var v1708 int32
	_ = v1708
	var v1713 int32
	_ = v1713
	var v1714 int32
	_ = v1714
	var v1721 int32
	_ = v1721
	var v1723 int32
	_ = v1723
	var v1731 int32
	_ = v1731
	var v1778 int32
	_ = v1778
	var v1779 int32
	_ = v1779
	var v1780 int32
	_ = v1780
	var v1782 int32
	_ = v1782
	var v1783 int32
	_ = v1783
	var v1784 int32
	_ = v1784
	var v1789 int64
	_ = v1789
	var v1794 int32
	_ = v1794
	var v1796 int32
	_ = v1796
	var v1801 int32
	_ = v1801
	var v1802 int32
	_ = v1802
	var v1805 int32
	_ = v1805
	var v1806 int32
	_ = v1806
	var v1823 int32
	_ = v1823
	var v1828 int32
	_ = v1828
	var v1830 int32
	_ = v1830
	var v1834 int32
	_ = v1834
	var v1841 int32
	_ = v1841
	var v1846 int32
	_ = v1846
	var v1848 int32
	_ = v1848
	var v1852 int32
	_ = v1852
	var v1859 int32
	_ = v1859
	var v1864 int32
	_ = v1864
	var v1866 int32
	_ = v1866
	var v1870 int32
	_ = v1870
	var v1877 int32
	_ = v1877
	var v1890 int32
	_ = v1890
	var v1891 int32
	_ = v1891
	var v1892 int32
	_ = v1892
	var v1893 int32
	_ = v1893
	var v1897 int32
	_ = v1897
	var v1904 int32
	_ = v1904
	var v1905 int32
	_ = v1905
	var v1906 int32
	_ = v1906
	var v1911 int32
	_ = v1911
	var v1914 int32
	_ = v1914
	var v1919 int32
	_ = v1919
	var v1920 int32
	_ = v1920
	var v1922 int32
	_ = v1922
	var v1924 int32
	_ = v1924
	var v1929 int32
	_ = v1929
	var v1930 int32
	_ = v1930
	var v1931 int32
	_ = v1931
	var v1939 int32
	_ = v1939
	var v1940 int32
	_ = v1940
	var v1941 int32
	_ = v1941
	var v1947 int32
	_ = v1947
	var v1948 int32
	_ = v1948
	var v1949 int32
	_ = v1949
	var v1953 int32
	_ = v1953
	var v1957 int32
	_ = v1957
	var v1958 int32
	_ = v1958
	var v1962 int32
	_ = v1962
	var v1966 int32
	_ = v1966
	var v1973 int32
	_ = v1973
	var v1975 int32
	_ = v1975
	var v1982 int32
	_ = v1982
	var v1985 int32
	_ = v1985
	var v1987 int32
	_ = v1987
	var v1991 int32
	_ = v1991
	var v1992 int32
	_ = v1992
	var v1994 int32
	_ = v1994
	var v1997 int32
	_ = v1997
	var v2001 int32
	_ = v2001
	var v2011 int32
	_ = v2011
	var v2013 int32
	_ = v2013
	var v2018 int32
	_ = v2018
	var v2019 int32
	_ = v2019
	var v2020 int32
	_ = v2020
	var v2022 int32
	_ = v2022
	var v2026 int32
	_ = v2026
	var v2027 int32
	_ = v2027
	var v2031 int32
	_ = v2031
	var v2036 int32
	_ = v2036
	var v2044 int32
	_ = v2044
	var v2050 int32
	_ = v2050
	var v2052 int64
	_ = v2052
	var v2053 int32
	_ = v2053
	var v2055 int32
	_ = v2055
	var v2056 int32
	_ = v2056
	var v2057 int32
	_ = v2057
	var v2058 int32
	_ = v2058
	var v2059 int32
	_ = v2059
	var v2060 int32
	_ = v2060
	var v2061 int32
	_ = v2061
	var v2065 int32
	_ = v2065
	var v2067 int32
	_ = v2067
	var v2073 int32
	_ = v2073
	var v2074 int32
	_ = v2074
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
	var v2084 int32
	_ = v2084
	var v2086 int32
	_ = v2086
	var v2087 int32
	_ = v2087
	var v2088 int32
	_ = v2088
	var v2090 int32
	_ = v2090
	var v2093 int32
	_ = v2093
	var v2095 int32
	_ = v2095
	var v2100 int32
	_ = v2100
	var v2123 int32
	_ = v2123
	var v2124 int32
	_ = v2124
	var v2125 int32
	_ = v2125
	var v2127 int32
	_ = v2127
	var v2131 int32
	_ = v2131
	var v2132 int32
	_ = v2132
	var v2134 int32
	_ = v2134
	var v2135 int32
	_ = v2135
	var v2162 int32
	_ = v2162
	var v2164 int32
	_ = v2164
	var v2168 int32
	_ = v2168
	var v2169 int32
	_ = v2169
	var v2171 int32
	_ = v2171
	var v2174 int32
	_ = v2174
	var v2178 int32
	_ = v2178
	var v2188 int32
	_ = v2188
	var v2191 int32
	_ = v2191
	var v2196 int32
	_ = v2196
	var v2197 int32
	_ = v2197
	var v2201 int32
	_ = v2201
	var v2203 int32
	_ = v2203
	var v2206 int32
	_ = v2206
	var v2207 int32
	_ = v2207
	var v2211 int32
	_ = v2211
	var v2212 int32
	_ = v2212
	var v2213 int32
	_ = v2213
	var v2239 int32
	_ = v2239
	var v2242 int32
	_ = v2242
	var v2245 int32
	_ = v2245
	var v2250 int32
	_ = v2250
	var v2252 int32
	_ = v2252
	var v2256 int32
	_ = v2256
	var v2257 int32
	_ = v2257
	var v2259 int32
	_ = v2259
	var v2262 int32
	_ = v2262
	var v2266 int32
	_ = v2266
	var v2279 int32
	_ = v2279
	var v2300 int32
	_ = v2300
	var v2301 int32
	_ = v2301
	var v2303 int32
	_ = v2303
	var v2304 int32
	_ = v2304
	var v2308 int32
	_ = v2308
	var v2309 int32
	_ = v2309
	var v2310 int32
	_ = v2310
	var v2312 int32
	_ = v2312
	var v2313 int32
	_ = v2313
	var v2316 int32
	_ = v2316
	var v2327 int32
	_ = v2327
	v6 = l5
	v25 = m.G0
	v27 = v25 - int32(656)
	m.G0 = v27
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
	if v29 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v27 + int32(656)
	return v2327
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 936, 4))) = int32(2)
	v150 = l0 + int32(44)
	v152 = l0 + int32(8)
	if l2 != 0 {
		goto L25
	} else {
		goto L26
	}
L3:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2845, 1))))
	if v30 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v33 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2845, 1))) = uint8(v33)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405088, 0, 4)))
	v39 = F__ZN13MYSQL_BIN_LOG18do_binlog_recoveryEPKcb(m, l0, v37, int32(0))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27468956, 0, 1))))
	if v45 != 0 {
		goto L2
	} else {
		goto L10
	}
L7:
	;
	return int32(0)
L8:
	;
	if v39 != 0 {
		v2327 = v33
		goto L1
	} else {
		goto L9
	}
L9:
	;
	goto L6
L10:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27468957, 0, 1))))
	if v47&int32(1) != 0 {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	v55 = F___wrap_pthread_create(m, v27+int32(144), int32(27404924), int32(9372), int32(0))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	if v55 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v2327 = int32(1)
	goto L1
L14:
	;
	goto L15
L15:
	;
	v59 = F___pthread_mutex_lock(m, int32(27467376))
	mBase = m.M
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27468956, 0, 1))))
	if v61 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	goto L19
L17:
	;
	goto L18
L18:
	;
	v121 = F___pthread_mutex_unlock(m, int32(27467376))
	mBase = m.M
	goto L2
L19:
	;
	v91 = F___pthread_cond_timedwait(m, int32(27467456), int32(27467376), int32(0))
	mBase = m.M
	goto L21
L20:
	;
	goto L18
L21:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27468956, 0, 1))))
	if v93 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v2300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v2300 != 0 {
		goto L570
	} else {
		goto L571
	}
L24:
	;
	v171 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 769, 1))) = uint8(v171)
	v174 = F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type(m, v152, l1, v171, l3)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L7
	} else {
		goto L33
	}
L25:
	;
	v153 = F___stpcpy(m, v150, l2)
	mBase = m.M
	goto L28
L26:
	;
	goto L27
L27:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4)))
	v158 = m.T0[v157].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v152, v150, int32(512), l1, int32(0))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L7
	} else {
		goto L29
	}
L28:
	;
	goto L24
L29:
	;
	if v158 == int32(0) {
		goto L24
	} else {
		goto L30
	}
L30:
	;
	v162 = int32(0)
	F__Z15sql_print_errorPKcz(m, int32(8847765), v162)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L7
	} else {
		goto L31
	}
L31:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
	if v167 == int32(0) {
		v2279 = v162
		goto L23
	} else {
		goto L32
	}
L32:
	;
	v2327 = int32(1)
	goto L1
L33:
	;
	if v174 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v2327 = int32(1)
	goto L1
L35:
	;
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2712, 4))) = l4
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2724, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2724, 4))) = v178 + int32(1)
	v183 = l0 + int32(776)
	v184 = F_my_b_filelength(m, v183)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L7
	} else {
		goto L37
	}
L37:
	;
	if v184 == int64(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v191 = F_my_b_safe_write(m, v183, int32(8563914), int32(4))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L7
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
	if v198 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	if v191 != 0 {
		v2279 = int32(0)
		goto L23
	} else {
		goto L42
	}
L42:
	;
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 8))) = v193 + int64(4)
	goto L40
L43:
	;
	v214 = int32(0)
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27400588, 0, 1))))
	v219 = m.G0
	v221 = v219 - int32(288)
	m.G0 = v221
	v225 = F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg(m, v221+int32(88), v213)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L7
	} else {
		goto L51
	}
L44:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
	v213 = v202
	goto L43
L45:
	;
	goto L46
L46:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3008, 4)))
	if v203 != int32(255) {
		v213 = v203
		goto L43
	} else {
		goto L47
	}
L47:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18544896, 0, 1))))
	if v210 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v211 = v207
	goto L50
L49:
	;
	v211 = int32(0)
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3008, 4))) = v211
	v213 = v211
	goto L43
L51:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 936, 4)))
	if v227 == int32(2) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v230 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 40, 2))))
	v232 = v230 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 40, 2))) = uint16(v232)
	goto L54
L53:
	;
	goto L54
L54:
	;
	if v198 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 40, 2))))
	v236 = v234 | int32(64)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 40, 2))) = uint16(v236)
	goto L57
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 940, 4))) = int32(0)
	v240 = int64(-1)
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 120, 1))))
	if v241 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(16749940)
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 16, 4)))
	if v364 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L59:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 116, 1))) = uint8(v6)
	goto L66
L60:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 121, 1))))
	if v242 != 0 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 122, 1))))
	if v243 == int32(0) {
		v360 = v240
		goto L58
	} else {
		goto L62
	}
L62:
	;
	goto L59
L63:
	;
	v354 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 32, 4))))
	v360 = v354
	goto L58
L64:
	;
	v347 = F__ZN9Log_eventD2Ev(m, v271)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L7
	} else {
		goto L89
	}
L65:
	;
	v345 = F__ZN9Log_eventD2Ev(m, v271)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L7
	} else {
		goto L88
	}
L66:
	;
	v249 = l0 + int32(776)
	v250 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, v152, v225, v213, int32(0), v249)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v338 = int32(m.ExcTag)
	v339 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v221
	v342 = F__ZN9Log_eventD2Ev(m, v225)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L7
	} else {
		goto L87
	}
L69:
	;
	if v250 != 0 {
		v360 = v240
		goto L58
	} else {
		goto L70
	}
L70:
	;
	if base.B2i32(v216 != v214) == int32(0) {
		goto L63
	} else {
		goto L71
	}
L71:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749904, 0, 4)))
	v257 = m.T0[v256].(func(*base.Module, int32) int32)(m, int32(1))
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L68
	} else {
		goto L74
	}
L72:
	;
	v266 = l0 + int32(996)
	v268 = F_my_random_bytes(m, v266, int32(12))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L68
	} else {
		goto L76
	}
L73:
	;
	F__Z15sql_print_errorPKcz(m, int32(8481131), int32(0))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L68
	} else {
		goto L75
	}
L74:
	;
	switch v257 + int32(1) {
	case 0:
		goto L73
	case 1:
		goto L63
	default:
		goto L72
	}
L75:
	;
	v360 = v240
	goto L58
L76:
	;
	if v268 != 0 {
		v360 = v240
		goto L58
	} else {
		goto L77
	}
L77:
	;
	v271 = v221 + int32(8)
	v272 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 52, 4))) = v272
	v275 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 44, 8))) = v275
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 40, 2))) = uint16(v272)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 28, 4))) = v272
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 16, 4))) = v272
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4))) = int32(16749940)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401232, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 20, 8))) = v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 36, 4))) = v286
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 8))) = v275
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 60, 4))) = v257
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 56, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4))) = int32(16750320)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 44, 4))) = int32(3)
	v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 64, 8))) = v299
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 72, 4))) = v301
	goto L79
L79:
	;
	v304 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, v152, v271, v213, int32(0), v249)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v327 = int32(m.ExcTag)
	v328 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v221
	v331 = F__ZN9Log_eventD2Ev(m, v271)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L68
	} else {
		goto L86
	}
L82:
	;
	if v304 != 0 {
		goto L65
	} else {
		goto L83
	}
L83:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 940, 4))) = v306
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749912, 0, 4)))
	v311 = m.T0[v310].(func(*base.Module, int32, int32) int32)(m, int32(1), v257)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L81
	} else {
		goto L84
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 948, 4))) = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 944, 4))) = v257
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 952, 4))) = v311
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749908, 0, 4)))
	v324 = m.T0[v323].(func(*base.Module, int32, int32, int32, int32) int32)(m, int32(1), v257, l0+int32(964), l0+int32(956))
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L81
	} else {
		goto L85
	}
L85:
	;
	goto L64
L86:
	;
	{
		m.ExcTag = uint32(v327)
		m.ExcVals[0] = uint64(v328)
		m.ExcPending = 1
	}
	goto L68
L87:
	;
	{
		m.ExcTag = uint32(v338)
		m.ExcVals[0] = uint64(v339)
		m.ExcPending = 1
	}
	goto L7
L88:
	;
	v360 = v240
	goto L58
L89:
	;
	if v324 != 0 {
		v360 = v240
		goto L58
	} else {
		goto L90
	}
L90:
	;
	goto L63
L91:
	;
	m.G0 = v221 + int32(288)
	if v360 == int64(-1) {
		v2279 = v214
		goto L23
	} else {
		goto L99
	}
L92:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 42, 1))))
	if v367&int32(1) == int32(0) {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	goto L94
L94:
	;
	F_my_free(m, v364)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	goto L91
L96:
	;
	m.ExcPending = 0
	m.G0 = v221
	F__ZSt9terminatev(m)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L7
	} else {
		goto L98
	}
L97:
	;
	goto L95
L98:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L99:
	;
	v385 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 8))) = v385 + v360
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
	if v388 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	goto L104
L101:
	;
	v1381 = v214
	goto L102
L102:
	;
	v1402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3016, 4)))
	if v1402 == int32(0) {
		goto L361
	} else {
		goto L362
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = int32(16750484)
	goto L346
L104:
	;
	goto L107
L105:
	;
	if v1270 == int32(0) {
		goto L342
	} else {
		goto L343
	}
L106:
	;
	v1303 = int32(m.ExcTag)
	v1304 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v1307 = F__ZN19Gtid_list_log_eventD2Ev(m, v1284)
	mBase = m.M
	v1308 = m.ExcPending
	if v1308 != 0 {
		goto L7
	} else {
		goto L341
	}
L107:
	;
	v392 = m.G0
	v394 = v27 + int32(72)
	v395 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 52, 4))) = v395
	v397 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 44, 8))) = v397
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 40, 2))) = uint16(v395)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 28, 4))) = v395
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 16, 4))) = v395
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = int32(16749940)
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401232, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 20, 8))) = v397
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 36, 4))) = v408
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 8))) = v397
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = int32(16750484)
	goto L111
L108:
	;
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 44, 4)))
	if v726 == int32(3) {
		goto L159
	} else {
		goto L160
	}
L109:
	;
	v1284 = v494
	goto L106
L110:
	;
	goto L108
L111:
	;
	v416 = int32(0)
	v419 = F___pthread_mutex_lock(m, int32(27468816))
	mBase = m.M
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468760, 0, 4)))
	if v421 == v416 {
		goto L115
	} else {
		goto L116
	}
L112:
	;
	goto L110
L113:
	;
	v692 = int32(m.ExcTag)
	v693 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v392
	v696 = F__ZN9Log_eventD2Ev(m, v394)
	mBase = m.M
	v697 = m.ExcPending
	if v697 != 0 {
		goto L109
	} else {
		goto L158
	}
L114:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 64, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 60, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 56, 4))) = v494
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 44, 4))) = int32(3)
	if base.Ui32(int32(268435455)) < base.Ui32(v494) {
		goto L110
	} else {
		goto L125
	}
L115:
	;
	v425 = F___pthread_mutex_unlock(m, int32(27468816))
	mBase = m.M
	v494 = int32(0)
	goto L114
L116:
	;
	goto L117
L117:
	;
	v432 = v416
	v435 = v416
	goto L118
L118:
	;
	v451 = int32(27468748)
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468748, 12, 4)))
	if base.Ui32(v435) < base.Ui32(v453) {
		goto L121
	} else {
		goto L122
	}
L119:
	;
	v469 = F___pthread_mutex_unlock(m, int32(27468816))
	mBase = m.M
	v494 = v462
	goto L114
L120:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 16, 4)))
	v462 = v461 + v432
	v464 = v435 + int32(1)
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468760, 0, 4)))
	if base.Ui32(v464) < base.Ui32(v466) {
		v432 = v462
		v435 = v464
		goto L118
	} else {
		goto L124
	}
L121:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468748, 20, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455+v435*int32(12))), 8, 4)))
	v460 = v459
	goto L123
L122:
	;
	v460 = int32(0)
	goto L123
L123:
	;
	goto L120
L124:
	;
	goto L119
L125:
	;
	v510 = F_my_malloc(m, base.B2i32(v494 == int32(0))|v494<<(uint(int32(4))%32), int32(16))
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L113
	} else {
		goto L126
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 64, 4))) = v510
	if v510 == int32(0) {
		goto L110
	} else {
		goto L127
	}
L127:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 56, 4)))
	v516 = int32(0)
	v519 = F___pthread_mutex_lock(m, int32(27468816))
	mBase = m.M
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468760, 0, 4)))
	if v521 != 0 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	goto L112
L129:
	;
	v535 = v516
	v538 = v516
	goto L132
L130:
	;
	goto L131
L131:
	;
	v667 = F___pthread_mutex_unlock(m, int32(27468816))
	mBase = m.M
	goto L128
L132:
	;
	v546 = int32(27468748)
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468748, 12, 4)))
	if base.Ui32(v538) < base.Ui32(v548) {
		goto L135
	} else {
		goto L136
	}
L133:
	;
	goto L131
L134:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 68, 4)))
	if v556 != 0 {
		goto L138
	} else {
		goto L139
	}
L135:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468748, 20, 4)))
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550+v538*int32(12))), 8, 4)))
	v555 = v554
	goto L137
L136:
	;
	v555 = int32(0)
	goto L137
L137:
	;
	goto L134
L138:
	;
	v558 = v555 + int32(4)
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 16, 4)))
	v569 = int32(0)
	v574 = v535
	goto L141
L139:
	;
	v628 = v535
	goto L140
L140:
	;
	v640 = v538 + int32(1)
	if v640 != v521 {
		v535 = v628
		v538 = v640
		goto L132
	} else {
		goto L157
	}
L141:
	;
	if base.Ui32(v569) < base.Ui32(v559) {
		goto L145
	} else {
		goto L146
	}
L142:
	;
	v628 = v610
	goto L140
L143:
	;
	v613 = v569 + int32(1)
	if base.Ui32(v613) <= base.Ui32(v559) {
		v569 = v613
		v574 = v610
		goto L141
	} else {
		goto L156
	}
L144:
	;
	if base.Ui32(v515) <= base.Ui32(v574) {
		goto L153
	} else {
		goto L154
	}
L145:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 12, 4)))
	if base.Ui32(v569) < base.Ui32(v587) {
		goto L149
	} else {
		goto L150
	}
L146:
	;
	goto L147
L147:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 68, 4)))
	v597 = v596
	goto L144
L148:
	;
	if v594 != v556 {
		v597 = v594
		goto L144
	} else {
		goto L152
	}
L149:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 20, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589+v569*int32(12))), 8, 4)))
	v594 = v593
	goto L151
L150:
	;
	v594 = int32(0)
	goto L151
L151:
	;
	goto L148
L152:
	;
	v610 = v574
	goto L143
L153:
	;
	v600 = F___pthread_mutex_unlock(m, int32(27468816))
	mBase = m.M
	goto L128
L154:
	;
	goto L155
L155:
	;
	v604 = int32(0)
	base.Simd_p_fx462(m, v597, v510, v574)
	v610 = v574 + int32(1)
	goto L143
L156:
	;
	goto L142
L157:
	;
	goto L133
L158:
	;
	{
		m.ExcTag = uint32(v692)
		m.ExcVals[0] = uint64(v693)
		m.ExcPending = 1
	}
	goto L109
L159:
	;
	v729 = v724
	goto L161
L160:
	;
	v729 = int32(0)
	goto L161
L161:
	;
	v731 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, v152, v394, v729, int32(0), v183)
	mBase = m.M
	v732 = m.ExcPending
	if v732 != 0 {
		v1284 = v394
		goto L106
	} else {
		goto L162
	}
L162:
	;
	if v731 != 0 {
		v1322 = int32(0)
		v1323 = v214
		goto L103
	} else {
		goto L163
	}
L163:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2832, 4)))
	if v733 != 0 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	goto L167
L165:
	;
	goto L166
L166:
	;
	v740 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18544887, 0, 1))))
	if v740 != 0 {
		goto L171
	} else {
		goto L172
	}
L167:
	;
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733)), 0, 4)))
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 8, 4)))
	m.T0[v735].(func(*base.Module, int32))(m, v733)
	mBase = m.M
	v737 = m.ExcPending
	if v737 != 0 {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	goto L166
L169:
	;
	v1284 = v394
	goto L106
L170:
	;
	goto L168
L171:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4)))
	if v743 == int32(2) {
		goto L174
	} else {
		goto L175
	}
L172:
	;
	v1097 = int32(0)
	goto L173
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2832, 4))) = v1097
	v1110 = v150
	v1111 = v150 - int32(1)
	goto L274
L174:
	;
	v746 = int32(40)
	goto L176
L175:
	;
	v746 = int32(16)
	goto L176
L176:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+v746)), 0, 4)))
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v750 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 8)))
	v752 = F__Znwm(m, int32(648))
	mBase = m.M
	v753 = m.ExcPending
	if v753 != 0 {
		v1284 = v394
		goto L106
	} else {
		goto L177
	}
L177:
	;
	goto L178
L178:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544888, 0, 4)))
	v760 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18544892, 0, 4))))
	v761 = m.G0
	v763 = v761 - int32(16)
	m.G0 = v763
	v765 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 642, 1))) = uint8(v765)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 640, 2))) = uint16(v765)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 632, 8))) = int64(-4294967296)
	v771 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 624, 8))) = v771
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 616, 4))) = v765
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 608, 1))) = uint8(v765)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 536, 8))) = v760
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 0, 4))) = int32(16948680)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 4, 8))) = v771
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 12, 4))) = v758
	goto L182
L179:
	;
	v1097 = v752
	goto L173
L180:
	;
	v1079 = int32(m.ExcTag)
	v1080 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	if v752 == int32(0) {
		goto L270
	} else {
		goto L271
	}
L181:
	;
	m.G0 = v763 + int32(16)
	goto L179
L182:
	;
	v784 = v752 + int32(544)
	F__ZN21rpl_binlog_state_base4initEv(m, v784)
	mBase = m.M
	v786 = m.ExcPending
	if v786 != 0 {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	goto L181
L184:
	;
	v1065 = int32(m.ExcTag)
	v1066 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v763
	F__ZN21rpl_binlog_state_baseD2Ev(m, v784)
	mBase = m.M
	v1070 = m.ExcPending
	if v1070 != 0 {
		goto L180
	} else {
		goto L267
	}
L185:
	;
	v788 = F__ZN17Gtid_index_writer22alloc_level_if_missingEj(m, v752, int32(0))
	mBase = m.M
	v789 = m.ExcPending
	if v789 != 0 {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	if v788 != 0 {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 0, 4)))
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 0, 4)))
	v793 = m.T0[v792].(func(*base.Module, int32, int32) int32)(m, v752, int32(8437860))
	mBase = m.M
	v794 = m.ExcPending
	if v794 != 0 {
		goto L184
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	v796 = F___pthread_mutex_lock(m, int32(27749188))
	mBase = m.M
	v798 = v752 + int32(16)
	goto L193
L190:
	;
	goto L181
L191:
	;
	v828 = v798 - v821 + int32(515)
	if v828 != 0 {
		goto L202
	} else {
		goto L203
	}
L192:
	;
	goto L191
L193:
	;
	v801 = v798
	v802 = v150
	v803 = int32(515)
	goto L196
L195:
	;
	v819 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 0, 1))) = uint8(v819)
	v821 = v810
	goto L192
L196:
	;
	v805 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 0, 1))) = uint8(v805)
	if v805 == int32(0) {
		v821 = v801
		goto L192
	} else {
		goto L198
	}
L197:
	;
	goto L195
L198:
	;
	v809 = int32(1)
	v810 = v801 + v809
	v814 = v803 - v809
	if v814 != 0 {
		v801 = v810
		v802 = v802 + v809
		v803 = v814
		goto L196
	} else {
		goto L199
	}
L199:
	;
	goto L197
L200:
	;
	v854 = int32(0)
	v857 = F_my_create(m, v798, v854, int32(268484608), v854)
	mBase = m.M
	v858 = m.ExcPending
	if v858 != 0 {
		goto L184
	} else {
		goto L209
	}
L201:
	;
	goto L200
L202:
	;
	v830 = v821
	v831 = int32(8421242)
	v832 = v828
	goto L205
L203:
	;
	v844 = v821
	goto L204
L204:
	;
	v848 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 0, 1))) = uint8(v848)
	goto L201
L205:
	;
	v834 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 0, 1))) = uint8(v834)
	if v834 == int32(0) {
		goto L201
	} else {
		goto L207
	}
L206:
	;
	v844 = v839
	goto L204
L207:
	;
	v838 = int32(1)
	v839 = v830 + v838
	v843 = v832 - v838
	if v843 != 0 {
		v830 = v839
		v831 = v831 + v838
		v832 = v843
		goto L205
	} else {
		goto L208
	}
L208:
	;
	goto L206
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 636, 4))) = v857
	if int32(0) <= v857 {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	v1062 = F___pthread_mutex_unlock(m, int32(27749188))
	mBase = m.M
	goto L183
L211:
	;
	v898 = int32(27468748)
	v899 = int32(0)
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468748, 12, 4)))
	if v901 == v899 {
		goto L225
	} else {
		goto L226
	}
L212:
	;
	v862 = m.G1
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862+int32(368))), 0, 4)))
	goto L214
L213:
	;
	if int32(0) <= v889 {
		goto L211
	} else {
		goto L222
	}
L214:
	;
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 0, 4)))
	if v866 == int32(20) {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 0, 4))) = v798
	F__Z21sql_print_informationPKcz(m, int32(8601920), v763)
	mBase = m.M
	v872 = m.ExcPending
	if v872 != 0 {
		goto L184
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 636, 4)))
	v889 = v888
	goto L213
L218:
	;
	v873 = m.G1
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873+int32(368))), 0, 4)))
	goto L219
L219:
	;
	v877 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 0, 4))) = v877
	v880 = F_my_delete(m, v798, v877)
	mBase = m.M
	v881 = m.ExcPending
	if v881 != 0 {
		goto L184
	} else {
		goto L220
	}
L220:
	;
	v882 = int32(0)
	v885 = F_my_create(m, v798, v882, int32(268484608), v882)
	mBase = m.M
	v886 = m.ExcPending
	if v886 != 0 {
		goto L184
	} else {
		goto L221
	}
L221:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 636, 4))) = v885
	v889 = v885
	goto L213
L222:
	;
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 0, 4)))
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 0, 4)))
	v895 = m.T0[v894].(func(*base.Module, int32, int32) int32)(m, v752, int32(8601848))
	mBase = m.M
	v896 = m.ExcPending
	if v896 != 0 {
		goto L184
	} else {
		goto L223
	}
L223:
	;
	goto L210
L224:
	;
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 8, 4)))
	if base.Ui32(v919) < base.Ui32(v918) {
		goto L233
	} else {
		goto L234
	}
L225:
	;
	v918 = int32(0)
	goto L224
L226:
	;
	goto L227
L227:
	;
	v906 = v899
	v907 = v899
	goto L228
L228:
	;
	v908 = F_my_hash_element(m, v898, v907)
	mBase = m.M
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 16, 4)))
	v910 = v909 + v906
	v912 = v907 + int32(1)
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468748, 12, 4)))
	if base.Ui32(v912) < base.Ui32(v913) {
		v906 = v910
		v907 = v912
		goto L228
	} else {
		goto L230
	}
L229:
	;
	v918 = v910
	goto L224
L230:
	;
	goto L229
L231:
	;
	F__ZN17Gtid_index_writer12write_recordEjPK8rpl_gtidj(m, v752, base.I32_wrap_i64(v750)-v749+v748, v1049, v918)
	mBase = m.M
	v1051 = m.ExcPending
	if v1051 != 0 {
		goto L184
	} else {
		goto L266
	}
L232:
	;
	v946 = int32(27468748)
	v947 = int32(0)
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468748, 12, 4)))
	if v956 != 0 {
		goto L245
	} else {
		goto L246
	}
L233:
	;
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412608, 0, 4)))
	v926 = F_my_malloc(m, v918<<(uint(int32(4))%32), int32(0))
	mBase = m.M
	v927 = m.ExcPending
	if v927 != 0 {
		goto L184
	} else {
		goto L236
	}
L234:
	;
	goto L235
L235:
	;
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 4, 4)))
	if v918 == int32(0) {
		v1049 = v940
		goto L231
	} else {
		goto L242
	}
L236:
	;
	if v926 == int32(0) {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 0, 4)))
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v931)), 0, 4)))
	v933 = m.T0[v932].(func(*base.Module, int32, int32) int32)(m, v752, int32(8438100))
	mBase = m.M
	v934 = m.ExcPending
	if v934 != 0 {
		goto L184
	} else {
		goto L240
	}
L238:
	;
	goto L239
L239:
	;
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 4, 4)))
	F_my_free(m, v935)
	mBase = m.M
	v937 = m.ExcPending
	if v937 != 0 {
		goto L184
	} else {
		goto L241
	}
L240:
	;
	goto L210
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 8, 4))) = v918
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 4, 4))) = v926
	v945 = v926
	goto L232
L242:
	;
	if v940 == int32(0) {
		goto L210
	} else {
		goto L243
	}
L243:
	;
	v945 = v940
	goto L232
L244:
	;
	v1049 = v945
	goto L231
L245:
	;
	v960 = v947
	v962 = v947
	goto L248
L246:
	;
	goto L247
L247:
	;
	goto L244
L248:
	;
	v969 = F_my_hash_element(m, v946, v962)
	mBase = m.M
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 68, 4)))
	if v970 != 0 {
		goto L250
	} else {
		goto L251
	}
L249:
	;
	goto L247
L250:
	;
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 16, 4)))
	v978 = v960
	v979 = int32(0)
	goto L253
L251:
	;
	v1011 = v960
	goto L252
L252:
	;
	v1021 = v962 + int32(1)
	if v1021 != v956 {
		v960 = v1011
		v962 = v1021
		goto L248
	} else {
		goto L265
	}
L253:
	;
	if base.Ui32(v979) < base.Ui32(v973) {
		goto L257
	} else {
		goto L258
	}
L254:
	;
	v1011 = v1003
	goto L252
L255:
	;
	v1006 = v979 + int32(1)
	if base.Ui32(v1006) <= base.Ui32(v973) {
		v978 = v1003
		v979 = v1006
		goto L253
	} else {
		goto L264
	}
L256:
	;
	if base.Ui32(v918) <= base.Ui32(v978) {
		goto L261
	} else {
		goto L262
	}
L257:
	;
	v988 = F_my_hash_element(m, v969+int32(4), v979)
	mBase = m.M
	if v988 != v970 {
		v991 = v988
		goto L256
	} else {
		goto L260
	}
L258:
	;
	goto L259
L259:
	;
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 68, 4)))
	v991 = v990
	goto L256
L260:
	;
	v1003 = v978
	goto L255
L261:
	;
	goto L244
L262:
	;
	goto L263
L263:
	;
	v997 = int32(0)
	base.Simd_p_fx462(m, v991, v945, v978)
	v1003 = v978 + int32(1)
	goto L255
L264:
	;
	goto L254
L265:
	;
	goto L249
L266:
	;
	v1052 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 642, 1))) = uint8(v1052)
	v1054 = int32(27749184)
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749184, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 612, 4))) = v1055
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749184, 0, 4))) = v752
	goto L210
L267:
	;
	v1071 = F__ZN15Gtid_index_baseD2Ev(m, v752)
	mBase = m.M
	v1072 = m.ExcPending
	if v1072 != 0 {
		goto L180
	} else {
		goto L268
	}
L268:
	;
	{
		m.ExcTag = uint32(v1065)
		m.ExcVals[0] = uint64(v1066)
		m.ExcPending = 1
	}
	goto L180
L269:
	;
	{
		m.ExcTag = uint32(v1079)
		m.ExcVals[0] = uint64(v1080)
		m.ExcPending = 1
	}
	v1284 = v394
	goto L106
L270:
	;
	F_dlfree(m, v752)
	mBase = m.M
	goto L269
L271:
	;
	v1086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1086 == int32(0) {
		goto L270
	} else {
		goto L272
	}
L272:
	;
	v1090 = F_malloc_usable_size(m, v752)
	mBase = m.M
	v1093 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1090))
	goto L270
L273:
	;
	v1122 = F_strlen(m, v150)
	mBase = m.M
	goto L281
L274:
	;
	v1113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 1))))
	if v1113 != int32(47) {
		goto L277
	} else {
		goto L278
	}
L276:
	;
	v1110 = v1110 + int32(1)
	v1111 = v1119
	goto L274
L277:
	;
	if v1113 != 0 {
		v1119 = v1111
		goto L276
	} else {
		goto L280
	}
L278:
	;
	goto L279
L279:
	;
	v1119 = v1110
	goto L276
L280:
	;
	v1118 = v1111 - v150 + int32(1)
	goto L273
L281:
	;
	v1126 = F_my_malloc(m, int32(28), int32(4120))
	mBase = m.M
	v1127 = m.ExcPending
	if v1127 != 0 {
		goto L283
	} else {
		goto L284
	}
L282:
	;
	if v1126 == int32(0) {
		goto L286
	} else {
		goto L287
	}
L283:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1133 = m.ExcPending
	if v1133 != 0 {
		v1284 = v394
		goto L106
	} else {
		goto L285
	}
L284:
	;
	goto L282
L285:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L286:
	;
	v1322 = int32(0)
	v1323 = int32(0)
	goto L103
L287:
	;
	goto L288
L288:
	;
	goto L289
L289:
	;
	v1138 = m.G0
	v1139 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 20, 8))) = v1139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 0, 4))) = int32(16750416)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 4, 8))) = v1139
	v1145 = v1122 - v1118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 16, 4))) = v1145
	goto L292
L290:
	;
	v1182 = l0 + int32(1168)
	v1183 = F___pthread_mutex_lock(m, v1182)
	mBase = m.M
	v1192 = l0 + int32(2848)
	goto L310
L291:
	;
	v1168 = int32(m.ExcTag)
	v1169 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	goto L305
L292:
	;
	v1148 = F_my_malloc(m, v1145, int32(32))
	mBase = m.M
	v1149 = m.ExcPending
	if v1149 != 0 {
		goto L294
	} else {
		goto L295
	}
L293:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 12, 4))) = v1148
	if v1148 == int32(0) {
		goto L302
	} else {
		goto L303
	}
L294:
	;
	v1150 = int32(m.ExcTag)
	v1151 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1138
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 8, 4)))
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 4, 4)))
	if v1155 != 0 {
		goto L296
	} else {
		goto L297
	}
L295:
	;
	goto L293
L296:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 0, 4))) = v1154
	goto L298
L297:
	;
	goto L298
L298:
	;
	if v1154 != 0 {
		goto L299
	} else {
		goto L300
	}
L299:
	;
	v1157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 4, 4))) = v1157
	goto L301
L300:
	;
	goto L301
L301:
	;
	{
		m.ExcTag = uint32(v1150)
		m.ExcVals[0] = uint64(v1151)
		m.ExcPending = 1
	}
	goto L291
L302:
	;
	goto L290
L303:
	;
	v1163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 16, 4)))
	if v1163 == int32(0) {
		goto L302
	} else {
		goto L304
	}
L304:
	;
	base.MemoryCopy(m, v1148, v1118+v150, v1163)
	goto L302
L305:
	;
	F_my_free(m, v1126)
	mBase = m.M
	v1173 = m.ExcPending
	if v1173 != 0 {
		goto L307
	} else {
		goto L308
	}
L306:
	;
	{
		m.ExcTag = uint32(v1168)
		m.ExcVals[0] = uint64(v1169)
		m.ExcPending = 1
	}
	v1284 = v394
	goto L106
L307:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1179 = m.ExcPending
	if v1179 != 0 {
		v1284 = v394
		goto L106
	} else {
		goto L309
	}
L308:
	;
	goto L306
L309:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L310:
	;
	v1212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 0, 4)))
	if l0+int32(2852) == v1212 {
		goto L313
	} else {
		goto L314
	}
L311:
	;
	v1223 = F___pthread_mutex_unlock(m, v1182)
	mBase = m.M
	v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 12, 4)))
	if v1224 == int32(0) {
		goto L320
	} else {
		goto L321
	}
L312:
	;
	goto L311
L313:
	;
	v1221 = v1126
	goto L312
L314:
	;
	goto L315
L315:
	;
	if v1212 == int32(0) {
		goto L316
	} else {
		goto L317
	}
L316:
	;
	v1221 = v1126
	goto L312
L317:
	;
	goto L318
L318:
	;
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 24, 4)))
	if v1218 == int32(0) {
		v1192 = v1212 + int32(8)
		goto L310
	} else {
		goto L319
	}
L319:
	;
	v1221 = v1212
	goto L312
L320:
	;
	v1322 = int32(0)
	v1323 = v1126
	goto L103
L321:
	;
	goto L322
L322:
	;
	v1229 = v27 + int32(144)
	v1230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 16, 4)))
	if v1230 != 0 {
		goto L325
	} else {
		goto L326
	}
L323:
	;
	v1260 = F__ZN27Binlog_checkpoint_log_eventC2EPKcj(m, v27+int32(8), v27+int32(144), v1145)
	mBase = m.M
	v1261 = m.ExcPending
	if v1261 != 0 {
		v1284 = v394
		goto L106
	} else {
		goto L332
	}
L324:
	;
	goto L323
L325:
	;
	v1232 = v1229
	v1233 = v1224
	v1234 = v1230
	goto L328
L326:
	;
	v1246 = v1229
	goto L327
L327:
	;
	v1250 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246)), 0, 1))) = uint8(v1250)
	goto L324
L328:
	;
	v1236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1232)), 0, 1))) = uint8(v1236)
	if v1236 == int32(0) {
		goto L324
	} else {
		goto L330
	}
L329:
	;
	v1246 = v1241
	goto L327
L330:
	;
	v1240 = int32(1)
	v1241 = v1232 + v1240
	v1245 = v1234 - v1240
	if v1245 != 0 {
		v1232 = v1241
		v1233 = v1233 + v1240
		v1234 = v1245
		goto L328
	} else {
		goto L331
	}
L331:
	;
	goto L329
L332:
	;
	goto L333
L333:
	;
	v1263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 44, 4)))
	if v1265 == int32(3) {
		goto L336
	} else {
		goto L337
	}
L334:
	;
	goto L105
L335:
	;
	v1272 = int32(m.ExcTag)
	v1273 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v1276 = F__ZN27Binlog_checkpoint_log_eventD2Ev(m, v1260)
	mBase = m.M
	v1277 = m.ExcPending
	if v1277 != 0 {
		v1284 = v394
		goto L106
	} else {
		goto L340
	}
L336:
	;
	v1268 = v1263
	goto L338
L337:
	;
	v1268 = int32(0)
	goto L338
L338:
	;
	v1270 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, v152, v1260, v1268, int32(0), v183)
	mBase = m.M
	v1271 = m.ExcPending
	if v1271 != 0 {
		goto L335
	} else {
		goto L339
	}
L339:
	;
	goto L334
L340:
	;
	{
		m.ExcTag = uint32(v1272)
		m.ExcVals[0] = uint64(v1273)
		m.ExcPending = 1
	}
	v1284 = v394
	goto L106
L341:
	;
	{
		m.ExcTag = uint32(v1303)
		m.ExcVals[0] = uint64(v1304)
		m.ExcPending = 1
	}
	goto L7
L342:
	;
	v1312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 8)))
	v1313 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 8))) = v1312 + v1313
	goto L344
L343:
	;
	goto L344
L344:
	;
	v1316 = F__ZN27Binlog_checkpoint_log_eventD2Ev(m, v1260)
	mBase = m.M
	v1317 = m.ExcPending
	if v1317 != 0 {
		goto L7
	} else {
		goto L345
	}
L345:
	;
	v1322 = v1270 ^ int32(1)
	v1323 = v1126
	goto L103
L346:
	;
	v1346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 64, 4)))
	F_my_free(m, v1346)
	mBase = m.M
	v1348 = m.ExcPending
	if v1348 != 0 {
		goto L348
	} else {
		goto L349
	}
L347:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = int32(16749940)
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 16, 4)))
	if v1360 == int32(0) {
		goto L352
	} else {
		goto L353
	}
L348:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1357 = m.ExcPending
	if v1357 != 0 {
		goto L7
	} else {
		goto L351
	}
L349:
	;
	v1349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 68, 4)))
	F_my_free(m, v1349)
	mBase = m.M
	v1351 = m.ExcPending
	if v1351 != 0 {
		goto L348
	} else {
		goto L350
	}
L350:
	;
	goto L347
L351:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L352:
	;
	if v1322 == int32(0) {
		v2279 = v1323
		goto L23
	} else {
		goto L360
	}
L353:
	;
	v1363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 42, 1))))
	if v1363&int32(1) == int32(0) {
		goto L352
	} else {
		goto L354
	}
L354:
	;
	goto L355
L355:
	;
	F_my_free(m, v1360)
	mBase = m.M
	v1369 = m.ExcPending
	if v1369 != 0 {
		goto L357
	} else {
		goto L358
	}
L356:
	;
	goto L352
L357:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1375 = m.ExcPending
	if v1375 != 0 {
		goto L7
	} else {
		goto L359
	}
L358:
	;
	goto L356
L359:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L360:
	;
	v1381 = v1323
	goto L102
L361:
	;
	v1428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4)))
	if v1428 == int32(2) {
		goto L366
	} else {
		goto L367
	}
L362:
	;
	v1405 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1402)), 64, 2))))
	if base.Ui32(v1405) < base.Ui32(int32(4)) {
		goto L361
	} else {
		goto L363
	}
L363:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1402)), 56, 8))) = int64(0)
	v1410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3016, 4)))
	v1411 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1410)), 40, 2))))
	v1413 = v1411 | int32(32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1410)), 40, 2))) = uint16(v1413)
	v1415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3016, 4)))
	v1416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1415)), 132, 4)))
	v1418 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, v152, v1415, v1416, int32(0), v183)
	mBase = m.M
	v1419 = m.ExcPending
	if v1419 != 0 {
		goto L7
	} else {
		goto L364
	}
L364:
	;
	if v1418 != 0 {
		v2279 = v1381
		goto L23
	} else {
		goto L365
	}
L365:
	;
	v1420 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 8)))
	v1421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3016, 4)))
	v1422 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1421)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 8))) = v1420 + v1422
	goto L361
L366:
	;
	v1431 = int32(40)
	goto L368
L367:
	;
	v1431 = int32(16)
	goto L368
L368:
	;
	v1433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+v1431)), 0, 4)))
	v1434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v1435 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 8)))
	if l6 != 0 {
		goto L369
	} else {
		goto L370
	}
L369:
	;
	v1436 = int32(0)
	v1438 = m.G0
	v1440 = v1438 - int32(4128)
	m.G0 = v1440
	v1445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465392, 0, 4)))
	if v1445 == int32(2) {
		goto L373
	} else {
		goto L374
	}
L370:
	;
	goto L371
L371:
	;
	v1778 = F_my_b_flush_io_cache(m, v183, int32(1))
	mBase = m.M
	v1779 = m.ExcPending
	if v1779 != 0 {
		goto L7
	} else {
		goto L434
	}
L372:
	;
	m.G0 = v1440 + int32(4128)
	if v1731 != 0 {
		v2279 = v1381
		goto L23
	} else {
		goto L433
	}
L373:
	;
	v1448 = int32(40)
	goto L375
L374:
	;
	v1448 = int32(16)
	goto L375
L375:
	;
	v1449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448)), 27465288, 4)))
	v1451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 4)))
	v1453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465316, 0, 4)))
	v1457 = v1449 + (v1451 - v1453) + int32(211)
	v1459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468736, 0, 4)))
	v1460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1459)), 256, 4)))
	if base.Ui32(v1460) < base.Ui32(v1457) {
		goto L376
	} else {
		goto L377
	}
L376:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1440)), 4, 4))) = v1460
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1440)), 0, 4))) = v1457
	F__Z21sql_print_informationPKcz(m, int32(8852156), v1440)
	mBase = m.M
	v1466 = m.ExcPending
	if v1466 != 0 {
		goto L7
	} else {
		goto L379
	}
L377:
	;
	goto L378
L378:
	;
	v1467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1459)), 124, 4)))
	v1471 = int32(8749509)
	v1473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126864, 0, 4)))
	if base.Ui32(v1473) <= base.Ui32(v1467) {
		v1488 = v1471
		goto L381
	} else {
		goto L382
	}
L379:
	;
	v1731 = v1436
	goto L372
L380:
	;
	v1493 = F_my_open(m, v1488, int32(1342177280), int32(16))
	mBase = m.M
	v1494 = m.ExcPending
	if v1494 != 0 {
		goto L7
	} else {
		goto L388
	}
L381:
	;
	goto L380
L382:
	;
	v1476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126868, 0, 4)))
	v1479 = v1476 + v1467<<(uint(int32(3))%32)
	v1480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 0, 4)))
	if v1480 == int32(0) {
		v1488 = v1471
		goto L381
	} else {
		goto L383
	}
L383:
	;
	if int32(0) <= v1467 {
		goto L384
	} else {
		goto L385
	}
L384:
	;
	v1485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 4, 4)))
	if v1485 != 0 {
		v1488 = v1480
		goto L381
	} else {
		goto L387
	}
L385:
	;
	goto L386
L386:
	;
	v1488 = int32(8792933)
	goto L381
L387:
	;
	goto L386
L388:
	;
	if v1493 == int32(-1) {
		v1731 = v1436
		goto L372
	} else {
		goto L389
	}
L389:
	;
	v1498 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
	if v1498 != int64(0) {
		goto L390
	} else {
		goto L391
	}
L390:
	;
	v1504 = F_my_open(m, int32(27464556), int32(67108864), int32(16))
	mBase = m.M
	v1505 = m.ExcPending
	if v1505 != 0 {
		goto L7
	} else {
		goto L394
	}
L391:
	;
	goto L392
L392:
	;
	v1638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465412, 0, 4)))
	v1640 = F_my_close(m, v1638, int32(0))
	mBase = m.M
	v1641 = m.ExcPending
	if v1641 != 0 {
		goto L7
	} else {
		goto L410
	}
L393:
	;
	v1611 = F_my_close(m, v1504, int32(0))
	mBase = m.M
	v1612 = m.ExcPending
	if v1612 != 0 {
		goto L7
	} else {
		goto L409
	}
L394:
	;
	if v1504 != int32(-1) {
		goto L395
	} else {
		goto L396
	}
L395:
	;
	v1509 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
	if v1509 == int64(0) {
		goto L393
	} else {
		goto L398
	}
L396:
	;
	goto L397
L397:
	;
	v1582 = int32(0)
	v1584 = F_my_close(m, v1493, v1582)
	mBase = m.M
	v1585 = m.ExcPending
	if v1585 != 0 {
		goto L7
	} else {
		goto L408
	}
L398:
	;
	v1517 = int32(0)
	goto L399
L399:
	;
	v1541 = F_my_read(m, v1504, v1440+int32(32), int32(4096), int32(16))
	mBase = m.M
	v1542 = m.ExcPending
	if v1542 != 0 {
		goto L7
	} else {
		goto L402
	}
L400:
	;
	v1556 = F_my_close(m, v1504, int32(0))
	mBase = m.M
	v1557 = m.ExcPending
	if v1557 != 0 {
		goto L7
	} else {
		goto L407
	}
L401:
	;
	goto L400
L402:
	;
	if v1541 < int32(0) {
		goto L401
	} else {
		goto L403
	}
L403:
	;
	v1548 = F_my_write(m, v1493, v1440+int32(32), v1541, int32(52))
	mBase = m.M
	v1549 = m.ExcPending
	if v1549 != 0 {
		goto L7
	} else {
		goto L404
	}
L404:
	;
	if v1548 != 0 {
		goto L401
	} else {
		goto L405
	}
L405:
	;
	v1551 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
	v1552 = v1517 + v1541
	if base.Ui64(base.I64_extend_i32_u(v1552)) < base.Ui64(v1551) {
		v1517 = v1552
		goto L399
	} else {
		goto L406
	}
L406:
	;
	goto L393
L407:
	;
	goto L397
L408:
	;
	v1731 = v1582
	goto L372
L409:
	;
	goto L392
L410:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465412, 0, 4))) = v1493
	v1646 = F_my_delete(m, int32(27464556), int32(0))
	mBase = m.M
	v1647 = m.ExcPending
	if v1647 != 0 {
		goto L7
	} else {
		goto L411
	}
L411:
	;
	v1649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468732, 0, 4)))
	v1650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1649)), 4, 4)))
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1650)), 9936, 4)))
	v1652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1651)), 40, 4)))
	if v1652 != 0 {
		goto L412
	} else {
		goto L413
	}
L412:
	;
	v1655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1651+int32(40))), 0, 4)))
	if v1655 == int32(0) {
		goto L416
	} else {
		goto L417
	}
L413:
	;
	v1665 = v1649
	v1666 = v1436
	goto L414
L414:
	;
	v1667 = int32(1)
	v1669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1665)), 8, 4)))
	v1670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669)), 1213, 1))))
	v1673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1665)), 12, 4)))
	v1674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1673)), 0, 4)))
	v1675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1674)), 16, 4)))
	v1676 = m.T0[v1675].(func(*base.Module, int32) int32)(m, v1673)
	mBase = m.M
	v1677 = m.ExcPending
	if v1677 != 0 {
		goto L7
	} else {
		goto L419
	}
L415:
	;
	v1664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468732, 0, 4)))
	v1665 = v1664
	v1666 = base.B2i32(v1660 == int32(2))
	goto L414
L416:
	;
	v1660 = int32(4)
	goto L415
L417:
	;
	goto L418
L418:
	;
	v1659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1655)), 8, 4)))
	v1660 = v1659
	goto L415
L419:
	;
	v1681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468732, 0, 4)))
	v1682 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1681)), 40, 1))))
	v1683 = F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb(m, v1650, int32(0), v1666, v1670, int64(0), v1667, base.B2i32(v1676 == int32(16)), v1682)
	mBase = m.M
	v1684 = m.ExcPending
	if v1684 != 0 {
		goto L7
	} else {
		goto L420
	}
L420:
	;
	if v1683 != 0 {
		v1731 = v1667
		goto L372
	} else {
		goto L421
	}
L421:
	;
	v1686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468736, 0, 4)))
	v1687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1686)), 124, 4)))
	v1691 = int32(8749509)
	v1693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126864, 0, 4)))
	if base.Ui32(v1693) <= base.Ui32(v1687) {
		v1708 = v1691
		goto L423
	} else {
		goto L424
	}
L422:
	;
	v1713 = F_my_rename(m, v1708, int32(27464556), int32(16))
	mBase = m.M
	v1714 = m.ExcPending
	if v1714 != 0 {
		goto L7
	} else {
		goto L430
	}
L423:
	;
	goto L422
L424:
	;
	v1696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126868, 0, 4)))
	v1699 = v1696 + v1687<<(uint(int32(3))%32)
	v1700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1699)), 0, 4)))
	if v1700 == int32(0) {
		v1708 = v1691
		goto L423
	} else {
		goto L425
	}
L425:
	;
	if int32(0) <= v1687 {
		goto L426
	} else {
		goto L427
	}
L426:
	;
	v1705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1699)), 4, 4)))
	if v1705 != 0 {
		v1708 = v1700
		goto L423
	} else {
		goto L429
	}
L427:
	;
	goto L428
L428:
	;
	v1708 = int32(8792933)
	goto L423
L429:
	;
	goto L428
L430:
	;
	if v1713 != 0 {
		v1731 = v1667
		goto L372
	} else {
		goto L431
	}
L431:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1440)), 16, 4))) = int32(27464556)
	F__Z21sql_print_informationPKcz(m, int32(8510044), v1440+int32(16))
	mBase = m.M
	v1721 = m.ExcPending
	if v1721 != 0 {
		goto L7
	} else {
		goto L432
	}
L432:
	;
	v1723 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27468740, 0, 1))) = uint8(v1723)
	v1731 = int32(0)
	goto L372
L433:
	;
	goto L371
L434:
	;
	if v1778 != 0 {
		v2279 = v1381
		goto L23
	} else {
		goto L435
	}
L435:
	;
	v1780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4)))
	v1782 = F_my_sync(m, v1780, int32(16))
	mBase = m.M
	v1783 = m.ExcPending
	if v1783 != 0 {
		goto L7
	} else {
		goto L436
	}
L436:
	;
	if v1782 != 0 {
		v2279 = v1381
		goto L23
	} else {
		goto L437
	}
L437:
	;
	v1784 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
	if v1784 == int32(0) {
		goto L438
	} else {
		goto L439
	}
L438:
	;
	v1789 = v1435 + base.I64_extend_i32_s(v1433-v1434)
	v1794 = (base.I32_wrap_i64(v1789) + int32(4306)) & int32(-4096)
	v1796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468744, 0, 4)))
	if v1794 != v1796 {
		goto L441
	} else {
		goto L442
	}
L439:
	;
	goto L440
L440:
	;
	if v184 == int64(0) {
		goto L512
	} else {
		goto L513
	}
L441:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468744, 0, 4))) = v1794
	goto L443
L442:
	;
	goto L443
L443:
	;
	v1801 = l0 + int32(1008)
	v1802 = F___pthread_mutex_lock(m, v1801)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3560, 8))) = v1789
	v1805 = l0 + int32(3568)
	v1806 = int32(512)
	if (v1805^v150)&int32(3) != 0 {
		goto L449
	} else {
		goto L450
	}
L444:
	;
	v1982 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4079, 1))) = uint8(v1982)
	v1985 = l0 + int32(1300)
	v1987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1985)), 0, 4)))
	if v1987 == v1982 {
		goto L494
	} else {
		goto L495
	}
L445:
	;
	if v1973 != 0 {
		goto L490
	} else {
		goto L491
	}
L446:
	;
	v1973 = int32(0)
	v1975 = v1966
	goto L445
L447:
	;
	v1947 = v1939
	v1948 = v1940
	v1949 = v1941
	goto L484
L448:
	;
	if v1929 == int32(0) {
		v1966 = v1930
		goto L446
	} else {
		goto L483
	}
L449:
	;
	v1929 = v1806
	v1930 = v1805
	v1931 = v150
	goto L448
L450:
	;
	goto L451
L451:
	;
	if v150&int32(3) == int32(0) {
		goto L453
	} else {
		goto L454
	}
L452:
	;
	if v1893 == int32(0) {
		v1966 = v1891
		goto L446
	} else {
		goto L474
	}
L453:
	;
	v1890 = v1806
	v1891 = v1805
	v1892 = v150
	v1893 = int32(1)
	goto L452
L454:
	;
	goto L455
L455:
	;
	goto L457
L457:
	;
	goto L458
L458:
	;
	v1823 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1805)), 0, 1))) = uint8(v1823)
	if v1823 == int32(0) {
		goto L459
	} else {
		goto L460
	}
L459:
	;
	v1973 = v1806
	v1975 = v1805
	goto L445
L460:
	;
	goto L461
L461:
	;
	v1828 = l0 + int32(3569)
	v1830 = int32(511)
	v1834 = l0 + int32(45)
	if v1834&int32(3) == int32(0) {
		goto L462
	} else {
		goto L463
	}
L462:
	;
	v1890 = v1830
	v1891 = v1828
	v1892 = v1834
	v1893 = int32(1)
	goto L452
L463:
	;
	goto L464
L464:
	;
	v1841 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1834)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 0, 1))) = uint8(v1841)
	if v1841 == int32(0) {
		v1973 = v1830
		v1975 = v1828
		goto L445
	} else {
		goto L465
	}
L465:
	;
	v1846 = l0 + int32(3570)
	v1848 = int32(510)
	v1852 = l0 + int32(46)
	if v1852&int32(3) == int32(0) {
		goto L466
	} else {
		goto L467
	}
L466:
	;
	v1890 = v1848
	v1891 = v1846
	v1892 = v1852
	v1893 = int32(1)
	goto L452
L467:
	;
	goto L468
L468:
	;
	v1859 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 0, 1))) = uint8(v1859)
	if v1859 == int32(0) {
		v1973 = v1848
		v1975 = v1846
		goto L445
	} else {
		goto L469
	}
L469:
	;
	v1864 = l0 + int32(3571)
	v1866 = int32(509)
	v1870 = l0 + int32(47)
	if v1870&int32(3) == int32(0) {
		goto L470
	} else {
		goto L471
	}
L470:
	;
	v1890 = v1866
	v1891 = v1864
	v1892 = v1870
	v1893 = int32(1)
	goto L452
L471:
	;
	goto L472
L472:
	;
	v1877 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1870)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1864)), 0, 1))) = uint8(v1877)
	if v1877 == int32(0) {
		v1973 = v1866
		v1975 = v1864
		goto L445
	} else {
		goto L473
	}
L473:
	;
	v1890 = int32(508)
	v1891 = l0 + int32(3572)
	v1892 = l0 + int32(48)
	v1893 = int32(1)
	goto L452
L474:
	;
	v1897 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1892)), 0, 1))))
	if v1897 == int32(0) {
		goto L475
	} else {
		goto L476
	}
L475:
	;
	v1973 = v1890
	v1975 = v1891
	goto L445
L476:
	;
	goto L477
L477:
	;
	if base.Ui32(v1890) < base.Ui32(int32(4)) {
		v1929 = v1890
		v1930 = v1891
		v1931 = v1892
		goto L448
	} else {
		goto L478
	}
L478:
	;
	v1904 = v1890
	v1905 = v1891
	v1906 = v1892
	goto L479
L479:
	;
	v1911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 0, 4)))
	v1914 = int32(-2139062144)
	if (int32(16843008)-v1911|v1911)&v1914 != v1914 {
		v1939 = v1904
		v1940 = v1905
		v1941 = v1906
		goto L447
	} else {
		goto L481
	}
L480:
	;
	v1929 = v1924
	v1930 = v1920
	v1931 = v1922
	goto L448
L481:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1905)), 0, 4))) = v1911
	v1919 = int32(4)
	v1920 = v1905 + v1919
	v1922 = v1906 + v1919
	v1924 = v1904 - v1919
	if base.Ui32(int32(3)) < base.Ui32(v1924) {
		v1904 = v1924
		v1905 = v1920
		v1906 = v1922
		goto L479
	} else {
		goto L482
	}
L482:
	;
	goto L480
L483:
	;
	v1939 = v1929
	v1940 = v1930
	v1941 = v1931
	goto L447
L484:
	;
	v1953 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1949)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1948)), 0, 1))) = uint8(v1953)
	if v1953 == int32(0) {
		goto L486
	} else {
		goto L487
	}
L485:
	;
	v1966 = v1958
	goto L446
L486:
	;
	v1973 = v1947
	v1975 = v1948
	goto L445
L487:
	;
	goto L488
L488:
	;
	v1957 = int32(1)
	v1958 = v1948 + v1957
	v1962 = v1947 - v1957
	if v1962 != 0 {
		v1947 = v1962
		v1948 = v1958
		v1949 = v1949 + v1957
		goto L484
	} else {
		goto L489
	}
L489:
	;
	goto L485
L490:
	;
	base.MemoryFill(m, v1975, int32(0), v1973)
	goto L492
L491:
	;
	goto L492
L492:
	;
	goto L444
L493:
	;
	v2011 = F___pthread_mutex_unlock(m, v1801)
	mBase = m.M
	v2013 = F___pthread_mutex_lock(m, int32(27468704))
	mBase = m.M
	goto L505
L494:
	;
	v1991 = F___private_cond_signal(m, v1985, int32(-1))
	mBase = m.M
	goto L493
L495:
	;
	goto L496
L496:
	;
	v1992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1985)), 12, 4)))
	if v1992 != 0 {
		goto L497
	} else {
		goto L498
	}
L497:
	;
	v1994 = l0 + int32(1308)
	goto L500
L498:
	;
	goto L499
L499:
	;
	goto L493
L500:
	;
	v1997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1994)), 0, 4)))
	v2001 = base.AtomicRmwCmpxchg32(m, v1994, int32(0), v1997, v1997+int32(1))
	if v1997 != v2001 {
		goto L500
	} else {
		goto L502
	}
L501:
	;
	F___wasilibc_futex_wake_wasix(m, v1994, int32(2147483647))
	mBase = m.M
	goto L499
L502:
	;
	goto L501
L503:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3536, 8))) = v1789
	v2044 = F___pthread_mutex_unlock(m, int32(27468704))
	mBase = m.M
	goto L440
L504:
	;
	goto L503
L505:
	;
	v2018 = l0 + int32(3020)
	v2019 = v150
	v2020 = int32(511)
	goto L508
L507:
	;
	v2036 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2027)), 0, 1))) = uint8(v2036)
	goto L504
L508:
	;
	v2022 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2019)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2018)), 0, 1))) = uint8(v2022)
	if v2022 == int32(0) {
		goto L504
	} else {
		goto L510
	}
L509:
	;
	goto L507
L510:
	;
	v2026 = int32(1)
	v2027 = v2018 + v2026
	v2031 = v2020 - v2026
	if v2031 != 0 {
		v2018 = v2027
		v2019 = v2019 + v2026
		v2020 = v2031
		goto L508
	} else {
		goto L511
	}
L511:
	;
	goto L509
L512:
	;
	v2050 = l0 + int32(1368)
	v2052 = F_my_b_filelength(m, v2050)
	mBase = m.M
	v2053 = m.ExcPending
	if v2053 != 0 {
		goto L7
	} else {
		goto L515
	}
L513:
	;
	goto L514
L514:
	;
	v2084 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
	if v2084 != 0 {
		goto L529
	} else {
		goto L530
	}
L515:
	;
	v2055 = F_reinit_io_cache(m, v2050, int32(2), v2052, int32(0))
	mBase = m.M
	v2056 = m.ExcPending
	if v2056 != 0 {
		goto L7
	} else {
		goto L516
	}
L516:
	;
	v2057 = F_strlen(m, v150)
	mBase = m.M
	v2058 = F__ZL10my_b_writeP11st_io_cachePKhm(m, v2050, v150, v2057)
	mBase = m.M
	v2059 = m.ExcPending
	if v2059 != 0 {
		goto L7
	} else {
		goto L517
	}
L517:
	;
	if v2058 != 0 {
		v2279 = v1381
		goto L23
	} else {
		goto L518
	}
L518:
	;
	v2060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
	v2061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1408, 4)))
	if base.Ui32(v2061+int32(1)) <= base.Ui32(v2060) {
		goto L520
	} else {
		goto L521
	}
L519:
	;
	v2076 = F_my_b_flush_io_cache(m, v2050, int32(1))
	mBase = m.M
	v2077 = m.ExcPending
	if v2077 != 0 {
		goto L7
	} else {
		goto L525
	}
L520:
	;
	v2065 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2061)), 0, 1))) = uint8(v2065)
	v2067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1408, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1408, 4))) = v2067 + int32(1)
	goto L519
L521:
	;
	goto L522
L522:
	;
	v2073 = F__my_b_write(m, v2050, int32(8951472), int32(1))
	mBase = m.M
	v2074 = m.ExcPending
	if v2074 != 0 {
		goto L7
	} else {
		goto L523
	}
L523:
	;
	if v2073 != 0 {
		v2279 = v1381
		goto L23
	} else {
		goto L524
	}
L524:
	;
	goto L519
L525:
	;
	if v2076 != 0 {
		v2279 = v1381
		goto L23
	} else {
		goto L526
	}
L526:
	;
	v2078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 4)))
	v2080 = F_my_sync(m, v2078, int32(16))
	mBase = m.M
	v2081 = m.ExcPending
	if v2081 != 0 {
		goto L7
	} else {
		goto L527
	}
L527:
	;
	if v2080 != 0 {
		v2279 = v1381
		goto L23
	} else {
		goto L528
	}
L528:
	;
	goto L514
L529:
	;
	v2239 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v2239
	v2242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
	if v2242 != int32(1) {
		v2327 = v2239
		goto L1
	} else {
		goto L559
	}
L530:
	;
	v2086 = l0 + int32(1168)
	v2087 = F___pthread_mutex_lock(m, v2086)
	mBase = m.M
	v2088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3544, 4)))
	v2090 = v2088 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3544, 4))) = v2090
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381)), 20, 4))) = v2090
	v2093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2848, 4)))
	v2095 = l0 + int32(2852)
	if v2093 == v2095 {
		goto L531
	} else {
		goto L532
	}
L531:
	;
	v2162 = l0 + int32(1196)
	v2164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2162)), 0, 4)))
	if v2164 == int32(0) {
		goto L547
	} else {
		goto L548
	}
L532:
	;
	if v2093 == int32(0) {
		goto L531
	} else {
		goto L533
	}
L533:
	;
	v2100 = v2093
	goto L534
L534:
	;
	v2123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2100)), 24, 4)))
	if v2123 != 0 {
		goto L531
	} else {
		goto L536
	}
L535:
	;
	goto L531
L536:
	;
	v2124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2100)), 8, 4)))
	v2125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2100)), 4, 4)))
	if v2125 != 0 {
		goto L537
	} else {
		goto L538
	}
L537:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2125)), 0, 4))) = v2124
	goto L539
L538:
	;
	goto L539
L539:
	;
	if v2124 != 0 {
		goto L540
	} else {
		goto L541
	}
L540:
	;
	v2127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2100)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2124)), 4, 4))) = v2127
	goto L542
L541:
	;
	goto L542
L542:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2100)), 4, 8))) = int64(0)
	v2131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2100)), 0, 4)))
	v2132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2131)), 4, 4)))
	m.T0[v2132].(func(*base.Module, int32))(m, v2100)
	mBase = m.M
	v2134 = m.ExcPending
	if v2134 != 0 {
		goto L7
	} else {
		goto L543
	}
L543:
	;
	v2135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2848, 4)))
	if v2135 == v2095 {
		goto L531
	} else {
		goto L544
	}
L544:
	;
	if v2135 != 0 {
		v2100 = v2135
		goto L534
	} else {
		goto L545
	}
L545:
	;
	goto L535
L546:
	;
	v2188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2856, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2188)), 0, 4))) = v1381
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381)), 8, 4))) = v2095
	v2191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2856, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381)), 4, 4))) = v2191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2856, 4))) = v1381 + int32(8)
	v2196 = F___pthread_mutex_unlock(m, v2086)
	mBase = m.M
	v2197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2844, 1))))
	if v2197 != 0 {
		goto L529
	} else {
		goto L556
	}
L547:
	;
	v2168 = F___private_cond_signal(m, v2162, int32(-1))
	mBase = m.M
	goto L546
L548:
	;
	goto L549
L549:
	;
	v2169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2162)), 12, 4)))
	if v2169 != 0 {
		goto L550
	} else {
		goto L551
	}
L550:
	;
	v2171 = l0 + int32(1204)
	goto L553
L551:
	;
	goto L552
L552:
	;
	goto L546
L553:
	;
	v2174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2171)), 0, 4)))
	v2178 = base.AtomicRmwCmpxchg32(m, v2171, int32(0), v2174, v2174+int32(1))
	if v2174 != v2178 {
		goto L553
	} else {
		goto L555
	}
L554:
	;
	F___wasilibc_futex_wake_wasix(m, v2171, int32(2147483647))
	mBase = m.M
	goto L552
L555:
	;
	goto L554
L556:
	;
	v2201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405088, 0, 4)))
	v2203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126852, 0, 4)))
	v2206 = F_fn_format(m, v27+int32(144), v2201, v2203, int32(8620974), int32(4))
	mBase = m.M
	v2207 = m.ExcPending
	if v2207 != 0 {
		goto L7
	} else {
		goto L557
	}
L557:
	;
	v2211 = F_my_delete(m, v27+int32(144), int32(32768))
	mBase = m.M
	v2212 = m.ExcPending
	if v2212 != 0 {
		goto L7
	} else {
		goto L558
	}
L558:
	;
	v2213 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2844, 1))) = uint8(v2213)
	goto L529
L559:
	;
	v2245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3000, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3000, 4))) = v2245 + int32(1)
	v2250 = l0 + int32(1248)
	v2252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2250)), 0, 4)))
	if v2252 == int32(0) {
		goto L561
	} else {
		goto L562
	}
L560:
	;
	v2327 = v2239
	goto L1
L561:
	;
	v2256 = F___private_cond_signal(m, v2250, int32(-1))
	mBase = m.M
	goto L560
L562:
	;
	goto L563
L563:
	;
	v2257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2250)), 12, 4)))
	if v2257 != 0 {
		goto L564
	} else {
		goto L565
	}
L564:
	;
	v2259 = l0 + int32(1256)
	goto L567
L565:
	;
	goto L566
L566:
	;
	goto L560
L567:
	;
	v2262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2259)), 0, 4)))
	v2266 = base.AtomicRmwCmpxchg32(m, v2259, int32(0), v2262, v2262+int32(1))
	if v2262 != v2266 {
		goto L567
	} else {
		goto L569
	}
L568:
	;
	F___wasilibc_futex_wake_wasix(m, v2259, int32(2147483647))
	mBase = m.M
	goto L566
L569:
	;
	goto L568
L570:
	;
	v2301 = v2300
	goto L572
L571:
	;
	v2301 = l1
	goto L572
L572:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v2301
	v2303 = m.G1
	v2304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v2304
	F__Z15sql_print_errorPKcz(m, int32(8830373), v27)
	mBase = m.M
	v2308 = m.ExcPending
	if v2308 != 0 {
		goto L7
	} else {
		goto L573
	}
L573:
	;
	if v2279 != 0 {
		goto L574
	} else {
		goto L575
	}
L574:
	;
	v2309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 0, 4)))
	v2310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2309)), 4, 4)))
	m.T0[v2310].(func(*base.Module, int32))(m, v2279)
	mBase = m.M
	v2312 = m.ExcPending
	if v2312 != 0 {
		goto L7
	} else {
		goto L577
	}
L575:
	;
	goto L576
L576:
	;
	v2313 = int32(1)
	F__ZN13MYSQL_BIN_LOG5closeEj(m, l0, v2313)
	mBase = m.M
	v2316 = m.ExcPending
	if v2316 != 0 {
		goto L7
	} else {
		goto L578
	}
L577:
	;
	goto L576
L578:
	;
	v2327 = v2313
	goto L1
}
