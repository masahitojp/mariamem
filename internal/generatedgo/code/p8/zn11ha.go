package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11ha_innobase10index_initEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN11ha_innobase19change_active_indexEj(m, l0, l1)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZN11ha_innobase10index_lastEPh(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v4 = int32(0)
	v7 = F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function(m, l0, l1, v4, v4, int32(4))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 == int32(120) {
			v13 = int32(137)
		} else {
			v13 = v7
		}
		return v13
	}
}
func F__ZN11ha_innobase12delete_tableEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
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
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v299 int64
	_ = v299
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v311 int64
	_ = v311
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v466 int64
	_ = v466
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v483 int64
	_ = v483
	var v486 int32
	_ = v486
	var v490 int32
	_ = v490
	var v494 int32
	_ = v494
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v555, v555__h uint64
	_, _ = v555, v555__h
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v641 int64
	_ = v641
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v660 int64
	_ = v660
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v680 int32
	_ = v680
	var v683 int64
	_ = v683
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v757 int64
	_ = v757
	var v761 int64
	_ = v761
	var v765 int64
	_ = v765
	var v767 int32
	_ = v767
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v851 int64
	_ = v851
	var v855 int64
	_ = v855
	var v859 int64
	_ = v859
	var v861 int32
	_ = v861
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v888 int32
	_ = v888
	var v892 int32
	_ = v892
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v916 int32
	_ = v916
	var v919 int32
	_ = v919
	var v923 int32
	_ = v923
	var v925 int32
	_ = v925
	var v927 int32
	_ = v927
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v945 int64
	_ = v945
	var v949 int64
	_ = v949
	var v953 int64
	_ = v953
	var v955 int32
	_ = v955
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v966 int32
	_ = v966
	var v969 int32
	_ = v969
	var v982 int32
	_ = v982
	var v986 int32
	_ = v986
	var v989 int32
	_ = v989
	var v991 int32
	_ = v991
	var v994 int32
	_ = v994
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1010 int32
	_ = v1010
	var v1013 int32
	_ = v1013
	var v1017 int32
	_ = v1017
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1039 int64
	_ = v1039
	var v1043 int64
	_ = v1043
	var v1047 int64
	_ = v1047
	var v1049 int32
	_ = v1049
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1060 int32
	_ = v1060
	var v1063 int32
	_ = v1063
	var v1076 int32
	_ = v1076
	var v1080 int32
	_ = v1080
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1088 int32
	_ = v1088
	var v1098 int32
	_ = v1098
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
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1129 int32
	_ = v1129
	var v1131 int32
	_ = v1131
	var v1133 int64
	_ = v1133
	var v1137 int64
	_ = v1137
	var v1141 int64
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1154 int32
	_ = v1154
	var v1157 int32
	_ = v1157
	var v1170 int32
	_ = v1170
	var v1174 int32
	_ = v1174
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1198 int32
	_ = v1198
	var v1201 int32
	_ = v1201
	var v1205 int32
	_ = v1205
	var v1207 int32
	_ = v1207
	var v1209 int32
	_ = v1209
	var v1223 int32
	_ = v1223
	var v1225 int32
	_ = v1225
	var v1227 int64
	_ = v1227
	var v1231 int64
	_ = v1231
	var v1235 int64
	_ = v1235
	var v1237 int32
	_ = v1237
	var v1243 int32
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1248 int32
	_ = v1248
	var v1251 int32
	_ = v1251
	var v1264 int32
	_ = v1264
	var v1268 int32
	_ = v1268
	var v1271 int32
	_ = v1271
	var v1273 int32
	_ = v1273
	var v1276 int32
	_ = v1276
	var v1286 int32
	_ = v1286
	var v1287 int32
	_ = v1287
	var v1288 int32
	_ = v1288
	var v1292 int32
	_ = v1292
	var v1295 int32
	_ = v1295
	var v1299 int32
	_ = v1299
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1317 int32
	_ = v1317
	var v1319 int32
	_ = v1319
	var v1321 int64
	_ = v1321
	var v1325 int64
	_ = v1325
	var v1329 int64
	_ = v1329
	var v1331 int32
	_ = v1331
	var v1337 int32
	_ = v1337
	var v1338 int32
	_ = v1338
	var v1342 int32
	_ = v1342
	var v1345 int32
	_ = v1345
	var v1358 int32
	_ = v1358
	var v1362 int32
	_ = v1362
	var v1365 int32
	_ = v1365
	var v1367 int32
	_ = v1367
	var v1370 int32
	_ = v1370
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1386 int32
	_ = v1386
	var v1389 int32
	_ = v1389
	var v1393 int32
	_ = v1393
	var v1395 int32
	_ = v1395
	var v1397 int32
	_ = v1397
	var v1411 int32
	_ = v1411
	var v1413 int32
	_ = v1413
	var v1415 int64
	_ = v1415
	var v1419 int64
	_ = v1419
	var v1423 int64
	_ = v1423
	var v1425 int32
	_ = v1425
	var v1431 int32
	_ = v1431
	var v1432 int32
	_ = v1432
	var v1436 int32
	_ = v1436
	var v1439 int32
	_ = v1439
	var v1452 int32
	_ = v1452
	var v1456 int32
	_ = v1456
	var v1459 int32
	_ = v1459
	var v1461 int32
	_ = v1461
	var v1464 int32
	_ = v1464
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1480 int32
	_ = v1480
	var v1483 int32
	_ = v1483
	var v1487 int32
	_ = v1487
	var v1489 int32
	_ = v1489
	var v1491 int32
	_ = v1491
	var v1505 int32
	_ = v1505
	var v1507 int32
	_ = v1507
	var v1509 int64
	_ = v1509
	var v1513 int64
	_ = v1513
	var v1517 int64
	_ = v1517
	var v1519 int32
	_ = v1519
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1530 int32
	_ = v1530
	var v1533 int32
	_ = v1533
	var v1546 int32
	_ = v1546
	var v1550 int32
	_ = v1550
	var v1553 int32
	_ = v1553
	var v1555 int32
	_ = v1555
	var v1558 int32
	_ = v1558
	var v1568 int32
	_ = v1568
	var v1569 int32
	_ = v1569
	var v1570 int32
	_ = v1570
	var v1574 int32
	_ = v1574
	var v1577 int32
	_ = v1577
	var v1581 int32
	_ = v1581
	var v1583 int32
	_ = v1583
	var v1585 int32
	_ = v1585
	var v1599 int32
	_ = v1599
	var v1601 int32
	_ = v1601
	var v1603 int64
	_ = v1603
	var v1607 int64
	_ = v1607
	var v1611 int64
	_ = v1611
	var v1613 int32
	_ = v1613
	var v1619 int32
	_ = v1619
	var v1620 int32
	_ = v1620
	var v1624 int32
	_ = v1624
	var v1627 int32
	_ = v1627
	var v1640 int32
	_ = v1640
	var v1644 int32
	_ = v1644
	var v1647 int32
	_ = v1647
	var v1649 int32
	_ = v1649
	var v1652 int32
	_ = v1652
	var v1662 int32
	_ = v1662
	var v1663 int32
	_ = v1663
	var v1664 int32
	_ = v1664
	var v1668 int32
	_ = v1668
	var v1671 int32
	_ = v1671
	var v1675 int32
	_ = v1675
	var v1677 int32
	_ = v1677
	var v1679 int32
	_ = v1679
	var v1693 int32
	_ = v1693
	var v1695 int32
	_ = v1695
	var v1697 int64
	_ = v1697
	var v1701 int64
	_ = v1701
	var v1705 int64
	_ = v1705
	var v1707 int32
	_ = v1707
	var v1713 int32
	_ = v1713
	var v1714 int32
	_ = v1714
	var v1718 int32
	_ = v1718
	var v1721 int32
	_ = v1721
	var v1734 int32
	_ = v1734
	var v1738 int32
	_ = v1738
	var v1741 int32
	_ = v1741
	var v1743 int32
	_ = v1743
	var v1746 int32
	_ = v1746
	var v1756 int32
	_ = v1756
	var v1757 int32
	_ = v1757
	var v1758 int32
	_ = v1758
	var v1762 int32
	_ = v1762
	var v1765 int32
	_ = v1765
	var v1769 int32
	_ = v1769
	var v1771 int32
	_ = v1771
	var v1773 int32
	_ = v1773
	var v1787 int32
	_ = v1787
	var v1789 int32
	_ = v1789
	var v1791 int64
	_ = v1791
	var v1795 int64
	_ = v1795
	var v1799 int64
	_ = v1799
	var v1801 int32
	_ = v1801
	var v1807 int32
	_ = v1807
	var v1808 int32
	_ = v1808
	var v1812 int32
	_ = v1812
	var v1815 int32
	_ = v1815
	var v1828 int32
	_ = v1828
	var v1832 int32
	_ = v1832
	var v1835 int32
	_ = v1835
	var v1837 int32
	_ = v1837
	var v1840 int32
	_ = v1840
	var v1850 int32
	_ = v1850
	var v1851 int32
	_ = v1851
	var v1852 int32
	_ = v1852
	var v1856 int32
	_ = v1856
	var v1859 int32
	_ = v1859
	var v1863 int32
	_ = v1863
	var v1865 int32
	_ = v1865
	var v1867 int32
	_ = v1867
	var v1881 int32
	_ = v1881
	var v1883 int32
	_ = v1883
	var v1885 int64
	_ = v1885
	var v1889 int64
	_ = v1889
	var v1893 int64
	_ = v1893
	var v1895 int32
	_ = v1895
	var v1901 int32
	_ = v1901
	var v1902 int32
	_ = v1902
	var v1906 int32
	_ = v1906
	var v1909 int32
	_ = v1909
	var v1922 int32
	_ = v1922
	var v1926 int32
	_ = v1926
	var v1929 int32
	_ = v1929
	var v1931 int32
	_ = v1931
	var v1934 int32
	_ = v1934
	var v1944 int32
	_ = v1944
	var v1945 int32
	_ = v1945
	var v1946 int32
	_ = v1946
	var v1950 int32
	_ = v1950
	var v1953 int32
	_ = v1953
	var v1957 int32
	_ = v1957
	var v1959 int32
	_ = v1959
	var v1961 int32
	_ = v1961
	var v1975 int32
	_ = v1975
	var v1977 int32
	_ = v1977
	var v1979 int64
	_ = v1979
	var v1983 int64
	_ = v1983
	var v1987 int64
	_ = v1987
	var v1989 int32
	_ = v1989
	var v1995 int32
	_ = v1995
	var v1996 int32
	_ = v1996
	var v2000 int32
	_ = v2000
	var v2003 int32
	_ = v2003
	var v2016 int32
	_ = v2016
	var v2020 int32
	_ = v2020
	var v2023 int32
	_ = v2023
	var v2025 int32
	_ = v2025
	var v2028 int32
	_ = v2028
	var v2038 int32
	_ = v2038
	var v2039 int32
	_ = v2039
	var v2040 int32
	_ = v2040
	var v2044 int32
	_ = v2044
	var v2047 int32
	_ = v2047
	var v2051 int32
	_ = v2051
	var v2053 int32
	_ = v2053
	var v2055 int32
	_ = v2055
	var v2067 int32
	_ = v2067
	var v2069 int32
	_ = v2069
	var v2073 int32
	_ = v2073
	var v2076 int32
	_ = v2076
	var v2077 int32
	_ = v2077
	var v2079 int32
	_ = v2079
	var v2080 int32
	_ = v2080
	var v2084 int32
	_ = v2084
	var v2088 int32
	_ = v2088
	var v2089 int32
	_ = v2089
	var v2094 int32
	_ = v2094
	var v2096 int32
	_ = v2096
	var v2099 int32
	_ = v2099
	var v2103 int32
	_ = v2103
	var v2106 int32
	_ = v2106
	var v2109 int32
	_ = v2109
	var v2110 int32
	_ = v2110
	var v2112 int32
	_ = v2112
	var v2114 int32
	_ = v2114
	var v2116 int32
	_ = v2116
	var v2117 int32
	_ = v2117
	var v2118 int32
	_ = v2118
	var v2121 int32
	_ = v2121
	var v2124 int32
	_ = v2124
	var v2131 int32
	_ = v2131
	var v2132 int32
	_ = v2132
	var v2133 int32
	_ = v2133
	var v2134 int32
	_ = v2134
	var v2135 int32
	_ = v2135
	var v2143 int32
	_ = v2143
	var v2144 int32
	_ = v2144
	var v2146 int32
	_ = v2146
	var v2156 int32
	_ = v2156
	var v2157 int32
	_ = v2157
	var v2158 int32
	_ = v2158
	var v2162 int32
	_ = v2162
	var v2165 int32
	_ = v2165
	var v2169 int32
	_ = v2169
	var v2171 int32
	_ = v2171
	var v2173 int32
	_ = v2173
	var v2187 int32
	_ = v2187
	var v2188 int32
	_ = v2188
	var v2189 int32
	_ = v2189
	var v2190 int32
	_ = v2190
	var v2202 int64
	_ = v2202
	var v2206 int32
	_ = v2206
	var v2211 int32
	_ = v2211
	var v2216 int32
	_ = v2216
	var v2217 int32
	_ = v2217
	var v2219 int32
	_ = v2219
	var v2223 int32
	_ = v2223
	var v2227 int32
	_ = v2227
	var v2230 int64
	_ = v2230
	var v2233 int32
	_ = v2233
	var v2234 int32
	_ = v2234
	var v2235 int32
	_ = v2235
	var v2249 int32
	_ = v2249
	var v2250 int64
	_ = v2250
	var v2253 int32
	_ = v2253
	var v2255 int32
	_ = v2255
	var v2259 int32
	_ = v2259
	var v2263 int32
	_ = v2263
	var v2266 int64
	_ = v2266
	var v2269 int32
	_ = v2269
	var v2270 int32
	_ = v2270
	var v2274 int32
	_ = v2274
	var v2275 int32
	_ = v2275
	var v2285 int32
	_ = v2285
	var v2286 int32
	_ = v2286
	var v2291 int32
	_ = v2291
	var v2292 int32
	_ = v2292
	var v2295 int32
	_ = v2295
	var v2296 int32
	_ = v2296
	var v2301 int32
	_ = v2301
	var v2302 int32
	_ = v2302
	var v2303 int32
	_ = v2303
	var v2304 int32
	_ = v2304
	var v2306 int32
	_ = v2306
	var v2307 int64
	_ = v2307
	var v2311 int32
	_ = v2311
	var v2314 int32
	_ = v2314
	var v2323 int32
	_ = v2323
	var v2325 int32
	_ = v2325
	var v2327 int64
	_ = v2327
	var v2331 int64
	_ = v2331
	var v2335 int64
	_ = v2335
	var v2337 int32
	_ = v2337
	var v2343 int32
	_ = v2343
	var v2344 int32
	_ = v2344
	var v2348 int32
	_ = v2348
	var v2351 int32
	_ = v2351
	var v2364 int32
	_ = v2364
	var v2368 int32
	_ = v2368
	var v2386 int32
	_ = v2386
	var v2388 int32
	_ = v2388
	var v2389 int32
	_ = v2389
	var v2394 int32
	_ = v2394
	var v2395 int32
	_ = v2395
	var v2398 int32
	_ = v2398
	var v2399 int32
	_ = v2399
	var v2400 int32
	_ = v2400
	var v2401 int32
	_ = v2401
	var v2405 int32
	_ = v2405
	var v2411 int32
	_ = v2411
	var v2412 int32
	_ = v2412
	var v2414 int32
	_ = v2414
	var v2424 int32
	_ = v2424
	var v2425 int32
	_ = v2425
	var v2426 int32
	_ = v2426
	var v2430 int32
	_ = v2430
	var v2433 int32
	_ = v2433
	var v2437 int32
	_ = v2437
	var v2439 int32
	_ = v2439
	var v2441 int32
	_ = v2441
	var v2452 int32
	_ = v2452
	var v2458 int32
	_ = v2458
	var v2459 int32
	_ = v2459
	var v2461 int32
	_ = v2461
	var v2462 int32
	_ = v2462
	var v2464 int32
	_ = v2464
	var v2468 int32
	_ = v2468
	var v2469 int32
	_ = v2469
	var v2470 int32
	_ = v2470
	var v2480 int32
	_ = v2480
	var v2481 int32
	_ = v2481
	var v2482 int32
	_ = v2482
	var v2485 int32
	_ = v2485
	var v2487 int32
	_ = v2487
	var v2489 int32
	_ = v2489
	var v2491 int32
	_ = v2491
	var v2495 int32
	_ = v2495
	var v2505 int32
	_ = v2505
	var v2506 int32
	_ = v2506
	var v2512 int32
	_ = v2512
	var v2519 int32
	_ = v2519
	var v2521 int32
	_ = v2521
	var v2531 int32
	_ = v2531
	var v2534 int32
	_ = v2534
	var v2544 int32
	_ = v2544
	var v2545 int32
	_ = v2545
	var v2551 int32
	_ = v2551
	var v2556 int32
	_ = v2556
	var v2559 int32
	_ = v2559
	var v2565 int32
	_ = v2565
	var v2566 int32
	_ = v2566
	var v2571 int32
	_ = v2571
	var v2573 int32
	_ = v2573
	var v2577 int32
	_ = v2577
	var v2582 int32
	_ = v2582
	var v2583 int32
	_ = v2583
	var v2584 int32
	_ = v2584
	var v2588 int32
	_ = v2588
	var v2589 int32
	_ = v2589
	var v2594 int32
	_ = v2594
	var v2595 int32
	_ = v2595
	var v2597 int32
	_ = v2597
	var v2598 int32
	_ = v2598
	var v2599 int32
	_ = v2599
	var v2600 int32
	_ = v2600
	var v2601 int32
	_ = v2601
	var v2603 int32
	_ = v2603
	var v2605 int32
	_ = v2605
	var v2609 int32
	_ = v2609
	var v2612 int32
	_ = v2612
	var v2615 int32
	_ = v2615
	var v2618 int32
	_ = v2618
	var v2619 int32
	_ = v2619
	var v2627 int32
	_ = v2627
	var v2630 int32
	_ = v2630
	var v2635 int32
	_ = v2635
	var v2636 int32
	_ = v2636
	var v2637 int32
	_ = v2637
	var v2643 int32
	_ = v2643
	var v2645 int32
	_ = v2645
	var v2647 int32
	_ = v2647
	var v2648 int32
	_ = v2648
	var v2649 int32
	_ = v2649
	var v2652 int32
	_ = v2652
	var v2654 int32
	_ = v2654
	var v2660 int32
	_ = v2660
	var v2662 int32
	_ = v2662
	var v2663 int32
	_ = v2663
	var v2664 int32
	_ = v2664
	var v2667 int32
	_ = v2667
	var v2669 int32
	_ = v2669
	var v2670 int32
	_ = v2670
	var v2673 int32
	_ = v2673
	var v2674 int32
	_ = v2674
	var v2677 int32
	_ = v2677
	var v2679 int32
	_ = v2679
	var v2681 int32
	_ = v2681
	var v2682 int32
	_ = v2682
	var v2684 int32
	_ = v2684
	var v2687 int32
	_ = v2687
	var v2688 int32
	_ = v2688
	var v2692 int32
	_ = v2692
	var v2694 int32
	_ = v2694
	var v2696 int32
	_ = v2696
	var v2697 int32
	_ = v2697
	var v2700 int32
	_ = v2700
	var v2702 int32
	_ = v2702
	var v2710 int32
	_ = v2710
	var v2711 int32
	_ = v2711
	var v2712 int32
	_ = v2712
	var v2714 int32
	_ = v2714
	var v2716 int32
	_ = v2716
	var v2719 int32
	_ = v2719
	var v2720 int32
	_ = v2720
	var v2721 int32
	_ = v2721
	var v2724 int32
	_ = v2724
	var v2726 int32
	_ = v2726
	var v2736 int32
	_ = v2736
	var v2738 int32
	_ = v2738
	var v2740 int32
	_ = v2740
	var v2741 int32
	_ = v2741
	var v2742 int32
	_ = v2742
	var v2745 int32
	_ = v2745
	var v2747 int32
	_ = v2747
	var v2753 int32
	_ = v2753
	var v2755 int32
	_ = v2755
	var v2756 int32
	_ = v2756
	var v2757 int32
	_ = v2757
	var v2760 int32
	_ = v2760
	var v2762 int32
	_ = v2762
	var v2765 int32
	_ = v2765
	var v2768 int32
	_ = v2768
	var v2769 int32
	_ = v2769
	var v2772 int32
	_ = v2772
	var v2774 int32
	_ = v2774
	var v2775 int32
	_ = v2775
	var v2780 int32
	_ = v2780
	var v2782 int32
	_ = v2782
	var v2785 int32
	_ = v2785
	var v2786 int32
	_ = v2786
	var v2787 int32
	_ = v2787
	var v2789 int32
	_ = v2789
	var v2791 int32
	_ = v2791
	var v2792 int32
	_ = v2792
	var v2795 int32
	_ = v2795
	var v2797 int32
	_ = v2797
	var v2805 int32
	_ = v2805
	var v2806 int32
	_ = v2806
	var v2807 int32
	_ = v2807
	var v2809 int32
	_ = v2809
	var v2811 int32
	_ = v2811
	var v2814 int32
	_ = v2814
	var v2815 int32
	_ = v2815
	var v2816 int32
	_ = v2816
	var v2819 int32
	_ = v2819
	var v2821 int32
	_ = v2821
	var v2827 int32
	_ = v2827
	var v2830 int32
	_ = v2830
	var v2832 int32
	_ = v2832
	var v2835 int32
	_ = v2835
	var v2837 int32
	_ = v2837
	var v2839 int32
	_ = v2839
	var v2840 int32
	_ = v2840
	var v2853 int32
	_ = v2853
	var v2857 int32
	_ = v2857
	var v2860 int64
	_ = v2860
	var v2874 int32
	_ = v2874
	var v2877 int32
	_ = v2877
	var v2881 int32
	_ = v2881
	var v2887 int32
	_ = v2887
	var v2888 int32
	_ = v2888
	var v2892 int32
	_ = v2892
	var v2893 int32
	_ = v2893
	var v2903 int32
	_ = v2903
	var v2904 int32
	_ = v2904
	var v2905 int32
	_ = v2905
	var v2909 int32
	_ = v2909
	var v2912 int32
	_ = v2912
	var v2916 int32
	_ = v2916
	var v2918 int32
	_ = v2918
	var v2920 int32
	_ = v2920
	var v2931 int32
	_ = v2931
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(560)
	m.G0 = v14
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621234, 0, 1))))
	if v17 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(560)
	return v2931
L2:
	;
	v2931 = int32(165)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v19 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v26 = F__ZL16check_trx_existsP3THD(m, v23)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
	if v20 != 0 {
		v23 = v20
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v22 = F__current_thd(m)
	mBase = m.M
	v23 = v22
	goto L6
L10:
	;
	goto L9
L11:
	;
	return int32(0)
L12:
	;
	v33 = F__Z20normalize_table_namePcmPKc(m, v14+int32(32), int32(512), l1)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v14 + int32(32)
	goto L14
L14:
	;
	v41 = int32(0)
	v45 = base.AtomicRmwCmpxchg32(m, int32(18741824), v41, v41, int32(2147483647))
	goto L18
L15:
	;
	if v45 != 0 {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	goto L15
L18:
	;
	goto L20
L20:
	;
	goto L17
L21:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L11
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v55 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, v14+int32(8), int32(31))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L11
	} else {
		goto L29
	}
L24:
	;
	goto L23
L25:
	;
	v2931 = int32(155)
	goto L1
L26:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 37, 1))))
	if v148&int32(64) != 0 {
		goto L63
	} else {
		goto L64
	}
L27:
	;
	goto L46
L28:
	;
	if v109 != 0 {
		goto L26
	} else {
		goto L45
	}
L29:
	;
	if v55 != 0 {
		v109 = v55
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v58 != int32(1) {
		v109 = v55
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v64 = F_strchr(m, v14+int32(32), int32(35))
	mBase = m.M
	if v64 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v81 == int32(0) {
		goto L27
	} else {
		goto L42
	}
L33:
	;
	v65 = v64
	goto L36
L34:
	;
	goto L35
L35:
	;
	v81 = int32(0)
	goto L32
L36:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1, 1))))
	if v66|int32(32) != int32(112) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L35
L38:
	;
	v77 = F_strchr(m, v65+int32(1), int32(35))
	mBase = m.M
	if v77 != 0 {
		v65 = v77
		goto L36
	} else {
		goto L41
	}
L39:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 1))))
	if v71 != int32(35) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v81 = v65
	goto L32
L41:
	;
	goto L37
L42:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v86 = F_strlen(m, l1)
	mBase = m.M
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 104, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 36, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v85, l1, v86, v14+int32(32), int32(511))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L11
	} else {
		goto L43
	}
L43:
	;
	v95 = v14 + int32(32)
	v97 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v95)), 0, 1))) = uint8(v97)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v95
	v106 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, v14+int32(8), int32(31))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L11
	} else {
		goto L44
	}
L44:
	;
	v109 = v106
	goto L28
L45:
	;
	goto L27
L46:
	;
	v112 = int32(18741824)
	goto L50
L49:
	;
	goto L25
L50:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v124 = int32(1)
	v128 = v123 & int32(2147483647)
	if v128 != v124 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if v135 != 0 {
		goto L59
	} else {
		goto L60
	}
L52:
	;
	v131 = v123 - v124
	goto L54
L53:
	;
	v131 = int32(0)
	goto L54
L54:
	;
	if v128 != int32(2147483647) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v135 = v131
	goto L57
L56:
	;
	v135 = int32(0)
	goto L57
L57:
	;
	v137 = base.AtomicRmwCmpxchg32(m, v112, int32(0), v123, v135)
	if v137 != v123 {
		goto L50
	} else {
		goto L58
	}
L58:
	;
	goto L51
L59:
	;
	goto L49
L60:
	;
	v139 = int32(0)
	if base.B2i32(v122 == v139)&base.B2i32(v139 <= v123) != 0 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	F___wasilibc_futex_wake_wasix(m, v112, v128)
	mBase = m.M
	goto L59
L62:
	;
	v2464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1756, 4)))
	if v2464 == int32(0) {
		goto L1006
	} else {
		goto L1007
	}
L63:
	;
	goto L66
L64:
	;
	goto L65
L65:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1432, 1))))
	if v187&int32(8) == int32(0) {
		goto L83
	} else {
		goto L84
	}
L66:
	;
	v151 = int32(18741824)
	goto L70
L69:
	;
	goto L62
L70:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v163 = int32(1)
	v167 = v162 & int32(2147483647)
	if v167 != v163 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	if v174 != 0 {
		goto L79
	} else {
		goto L80
	}
L72:
	;
	v170 = v162 - v163
	goto L74
L73:
	;
	v170 = int32(0)
	goto L74
L74:
	;
	if v167 != int32(2147483647) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v174 = v170
	goto L77
L76:
	;
	v174 = int32(0)
	goto L77
L77:
	;
	v176 = base.AtomicRmwCmpxchg32(m, v151, int32(0), v162, v174)
	if v176 != v162 {
		goto L70
	} else {
		goto L78
	}
L78:
	;
	goto L71
L79:
	;
	goto L69
L80:
	;
	v178 = int32(0)
	if base.B2i32(v161 == v178)&base.B2i32(v178 <= v162) != 0 {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	F___wasilibc_futex_wake_wasix(m, v151, v167)
	mBase = m.M
	goto L79
L82:
	;
	v2931 = int32(152)
	goto L1
L83:
	;
	v234 = base.AtomicRmwAdd32(m, v109, int32(352), int32(1))
	goto L103
L84:
	;
	v192 = F__ZL27delete_table_check_foreignsRK12dict_table_t16enum_sql_command(m, v109, v25)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L11
	} else {
		goto L85
	}
L85:
	;
	if v192 == int32(0) {
		goto L83
	} else {
		goto L86
	}
L86:
	;
	goto L87
L87:
	;
	v196 = int32(18741824)
	goto L91
L90:
	;
	goto L82
L91:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v208 = int32(1)
	v212 = v207 & int32(2147483647)
	if v212 != v208 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	if v219 != 0 {
		goto L100
	} else {
		goto L101
	}
L93:
	;
	v215 = v207 - v208
	goto L95
L94:
	;
	v215 = int32(0)
	goto L95
L95:
	;
	if v212 != int32(2147483647) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v219 = v215
	goto L98
L97:
	;
	v219 = int32(0)
	goto L98
L98:
	;
	v221 = base.AtomicRmwCmpxchg32(m, v196, int32(0), v207, v219)
	if v221 != v207 {
		goto L91
	} else {
		goto L99
	}
L99:
	;
	goto L92
L100:
	;
	goto L90
L101:
	;
	v223 = int32(0)
	if base.B2i32(v206 == v223)&base.B2i32(v223 <= v207) != 0 {
		goto L100
	} else {
		goto L102
	}
L102:
	;
	F___wasilibc_futex_wake_wasix(m, v196, v212)
	mBase = m.M
	goto L100
L103:
	;
	v235 = int32(18741824)
	goto L107
L104:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1300, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1304, 4)))
	if v271 == v272 {
		goto L121
	} else {
		goto L122
	}
L106:
	;
	goto L104
L107:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v247 = int32(1)
	v251 = v246 & int32(2147483647)
	if v251 != v247 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	if v258 != 0 {
		goto L116
	} else {
		goto L117
	}
L109:
	;
	v254 = v246 - v247
	goto L111
L110:
	;
	v254 = int32(0)
	goto L111
L111:
	;
	if v251 != int32(2147483647) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v258 = v254
	goto L114
L113:
	;
	v258 = int32(0)
	goto L114
L114:
	;
	v260 = base.AtomicRmwCmpxchg32(m, v235, int32(0), v246, v258)
	if v260 != v246 {
		goto L107
	} else {
		goto L115
	}
L115:
	;
	goto L108
L116:
	;
	goto L106
L117:
	;
	v262 = int32(0)
	if base.B2i32(v245 == v262)&base.B2i32(v262 <= v246) != 0 {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	F___wasilibc_futex_wake_wasix(m, v235, v251)
	mBase = m.M
	goto L116
L119:
	;
	if v25 != int32(3) {
		v552 = v3
		goto L164
	} else {
		goto L165
	}
L120:
	;
	v377 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v109, v373, int32(3), int32(0))
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L11
	} else {
		goto L156
	}
L121:
	;
	v285 = F__Z10trx_createv(m)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L11
	} else {
		goto L125
	}
L122:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1464, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 48, 4)))
	goto L123
L123:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+int32(3528))), 0, 1))))
	if v278&int32(128) == int32(0) {
		goto L121
	} else {
		goto L124
	}
L124:
	;
	v283 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1438, 1))) = uint8(v283)
	v373 = v26
	goto L120
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 1464, 4))) = v23
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755724, 0, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755744, 0, 4)))
	v292 = m.T0[v291].(func(*base.Module, int32, int32) int32)(m, v23, v289)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L11
	} else {
		goto L126
	}
L126:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 1432, 1))))
	v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1904, 8)))
	if v299&int64(67108864) == int64(0) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v304 = int32(8)
	goto L129
L128:
	;
	v304 = int32(0)
	goto L129
L129:
	;
	v305 = v294&int32(-9) | v304
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 1432, 1))) = uint8(v305)
	v311 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1904, 8)))
	if v311&int64(134217728) == int64(0) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v316 = int32(16)
	goto L132
L131:
	;
	v316 = int32(0)
	goto L132
L132:
	;
	v317 = v305&int32(239) | v316
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 1432, 1))) = uint8(v317)
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756564, 0, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756572, 0, 4)))
	v323 = m.T0[v322].(func(*base.Module, int32, int32) int32)(m, v23, v320)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L11
	} else {
		goto L133
	}
L133:
	;
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 1432, 1))))
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))))
	v333 = v325&int32(251) | v328<<(uint(int32(2))%32)&int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 1432, 1))) = uint8(v333)
	F__Z21trx_start_for_ddl_lowP5trx_t(m, v285)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L11
	} else {
		goto L134
	}
L134:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v339 = F_strstr(m, v337, int32(8573973))
	mBase = m.M
	if v339 != 0 {
		v373 = v285
		goto L120
	} else {
		goto L135
	}
L135:
	;
	v340 = int32(47)
	v341 = F___strchrnul(m, v337, v340)
	mBase = m.M
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 1))))
	if v343 == v340 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	if v347 != 0 {
		goto L140
	} else {
		goto L141
	}
L137:
	;
	v347 = v341
	goto L139
L138:
	;
	v347 = int32(0)
	goto L139
L139:
	;
	goto L136
L140:
	;
	v351 = v347 + int32(1)
	goto L142
L141:
	;
	v351 = int32(0)
	goto L142
L142:
	;
	v353 = F_strchr(m, v351, int32(35))
	mBase = m.M
	if v353 != 0 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	if v370 != 0 {
		v373 = v285
		goto L120
	} else {
		goto L153
	}
L144:
	;
	v354 = v353
	goto L147
L145:
	;
	goto L146
L146:
	;
	v370 = int32(0)
	goto L143
L147:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 1, 1))))
	if v355|int32(32) != int32(112) {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	goto L146
L149:
	;
	v366 = F_strchr(m, v354+int32(1), int32(35))
	mBase = m.M
	if v366 != 0 {
		v354 = v366
		goto L147
	} else {
		goto L152
	}
L150:
	;
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 2, 1))))
	if v360 != int32(35) {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	v370 = v354
	goto L143
L152:
	;
	goto L148
L153:
	;
	v371 = F__Z19lock_table_childrenP12dict_table_tP5trx_t(m, v109, v285)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L11
	} else {
		goto L154
	}
L154:
	;
	if v371 != 0 {
		v393 = v285
		v394 = v371
		v395 = v3
		goto L119
	} else {
		goto L155
	}
L155:
	;
	v373 = v285
	goto L120
L156:
	;
	if v377 != 0 {
		v393 = v373
		v394 = v377
		v395 = v3
		goto L119
	} else {
		goto L157
	}
L157:
	;
	v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 37, 2))))
	if v379&int32(384) == int32(0) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v393 = v373
	v394 = int32(0)
	v395 = v3
	goto L119
L159:
	;
	goto L160
L160:
	;
	F__Z25fts_optimize_remove_tableP12dict_table_t(m, v109)
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L11
	} else {
		goto L161
	}
L161:
	;
	F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb(m, v109, int32(0))
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L11
	} else {
		goto L162
	}
L162:
	;
	v391 = F__Z15fts_lock_tablesP5trx_tRK12dict_table_t(m, v373, v109)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L11
	} else {
		goto L163
	}
L163:
	;
	v393 = v373
	v394 = v391
	v395 = int32(1)
	goto L119
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = int32(0)
	v555, v555__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v14, int32(8), v555, v555__h)
	v558 = int32(1)
	if v394 != 0 {
		v691 = v394
		v692 = v558
		goto L220
	} else {
		goto L221
	}
L165:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v399 = int32(47)
	v400 = F___strchrnul(m, v398, v399)
	mBase = m.M
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 1))))
	if v402 == v399 {
		goto L167
	} else {
		goto L168
	}
L166:
	;
	if v406 != 0 {
		goto L170
	} else {
		goto L171
	}
L167:
	;
	v406 = v400
	goto L169
L168:
	;
	v406 = int32(0)
	goto L169
L169:
	;
	goto L166
L170:
	;
	v410 = v406 + int32(1)
	goto L172
L171:
	;
	v410 = int32(0)
	goto L172
L172:
	;
	v412 = F_strchr(m, v410, int32(35))
	mBase = m.M
	if v412 != 0 {
		goto L174
	} else {
		goto L175
	}
L173:
	;
	if v429 == int32(0) {
		v552 = v3
		goto L164
	} else {
		goto L183
	}
L174:
	;
	v413 = v412
	goto L177
L175:
	;
	goto L176
L176:
	;
	v429 = int32(0)
	goto L173
L177:
	;
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 1, 1))))
	if v414|int32(32) != int32(112) {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	goto L176
L179:
	;
	v425 = F_strchr(m, v413+int32(1), int32(35))
	mBase = m.M
	if v425 != 0 {
		v413 = v425
		goto L177
	} else {
		goto L182
	}
L180:
	;
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 2, 1))))
	if v419 != int32(35) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v429 = v413
	goto L173
L182:
	;
	goto L178
L183:
	;
	if v395 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v435 = m.G0
	v437 = v435 - int32(16)
	m.G0 = v437
	v440 = int32(1)
	v442 = base.AtomicRmwAdd32(m, int32(27587008), int32(80), v440)
	v445 = base.AtomicLoad32_8u(m, int32(27587083), int32(0))
	if v445 == v440 {
		goto L188
	} else {
		goto L189
	}
L185:
	;
	goto L186
L186:
	;
	v461 = int32(1)
	v463 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(216), 4)))))
	if v463&int32(4) != 0 {
		v552 = v461
		goto L164
	} else {
		goto L194
	}
L187:
	;
	goto L186
L188:
	;
	goto L191
L189:
	;
	goto L190
L190:
	;
	m.G0 = v437 + int32(16)
	goto L187
L191:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 8, 8))) = int64(1000000000)
	F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE(m, v437+int32(8))
	mBase = m.M
	v456 = base.AtomicLoad32_8u(m, int32(27587083), int32(0))
	if v456 != 0 {
		goto L191
	} else {
		goto L193
	}
L192:
	;
	goto L190
L193:
	;
	goto L192
L194:
	;
	v466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
	v472 = F___pthread_mutex_lock(m, int32(27569548))
	mBase = m.M
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569536, 0, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569540, 0, 4)))
	if v474 == v476 {
		v490 = v474
		goto L196
	} else {
		goto L197
	}
L195:
	;
	v552 = v461
	goto L164
L196:
	;
	if v490 == v476 {
		goto L202
	} else {
		goto L203
	}
L197:
	;
	v480 = v474
	goto L198
L198:
	;
	v483 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 8)))
	if v483 == v466 {
		v490 = v480
		goto L196
	} else {
		goto L200
	}
L199:
	;
	v490 = v486
	goto L196
L200:
	;
	v486 = v480 + int32(16)
	if v486 != v476 {
		v480 = v486
		goto L198
	} else {
		goto L201
	}
L201:
	;
	goto L199
L202:
	;
	v550 = F___pthread_mutex_unlock(m, int32(27569548))
	mBase = m.M
	goto L195
L203:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 8, 4)))
	switch v494 {
	case 0:
		goto L204
	case 1:
		goto L205
	default:
		goto L202
	}
L204:
	;
	v535 = v490 + int32(16)
	v536 = v476 - v535
	if v476 == v535 {
		goto L217
	} else {
		goto L218
	}
L205:
	;
	goto L204
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569540, 0, 4))) = v536 + v490
	goto L202
L218:
	;
	if v536 == int32(0) {
		goto L217
	} else {
		goto L219
	}
L219:
	;
	base.MemoryCopy(m, v490, v535, v536)
	goto L217
L220:
	;
	goto L270
L221:
	;
	v560 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(216), 4)))))
	if v560&int32(2) == int32(0) {
		goto L223
	} else {
		goto L224
	}
L222:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 28, 4)))
	if v615 != 0 {
		goto L245
	} else {
		goto L246
	}
L223:
	;
	if v560&int32(4) != 0 {
		v613 = v558
		goto L222
	} else {
		goto L226
	}
L224:
	;
	goto L225
L225:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v573 = F_strcmp(m, v571, int32(8464872))
	mBase = m.M
	if v573 == int32(0) {
		goto L229
	} else {
		goto L230
	}
L226:
	;
	v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744924, 0, 1))))
	if v568 == int32(0) {
		v613 = v558
		goto L222
	} else {
		goto L227
	}
L227:
	;
	goto L225
L228:
	;
	if v581 != 0 {
		v613 = v558
		goto L222
	} else {
		goto L232
	}
L229:
	;
	v581 = int32(1)
	goto L228
L230:
	;
	goto L231
L231:
	;
	v578 = F_strcmp(m, v571, int32(8464794))
	mBase = m.M
	v581 = base.B2i32(v578 == int32(0))
	goto L228
L232:
	;
	v584 = F__ZN10dict_stats4openEP3THD(m, v14+int32(8), v23)
	mBase = m.M
	v585 = m.ExcPending
	if v585 != 0 {
		goto L11
	} else {
		goto L233
	}
L233:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v588 = F_strstr(m, v586, int32(8573973))
	mBase = m.M
	if v584 != 0 {
		v613 = v558
		goto L222
	} else {
		goto L234
	}
L234:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v592 = base.B2i32(v588 != int32(0))
	v593 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v589, v393, int32(3), v592)
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L11
	} else {
		goto L235
	}
L235:
	;
	if v593 == int32(0) {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v599 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v597, v393, int32(3), v592)
	mBase = m.M
	v600 = m.ExcPending
	if v600 != 0 {
		goto L11
	} else {
		goto L239
	}
L237:
	;
	v601 = v593
	goto L238
L238:
	;
	if v588 == int32(0) {
		goto L240
	} else {
		goto L241
	}
L239:
	;
	v601 = v599
	goto L238
L240:
	;
	v610 = int32(0)
	if v601 != 0 {
		v691 = v601
		v692 = v610
		goto L220
	} else {
		goto L244
	}
L241:
	;
	if v601 == int32(0) {
		goto L240
	} else {
		goto L242
	}
L242:
	;
	F__ZN10dict_stats5closeEv(m, v14+int32(8))
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		goto L11
	} else {
		goto L243
	}
L243:
	;
	v613 = v558
	goto L222
L244:
	;
	v613 = v610
	goto L222
L245:
	;
	v688 = F__Z15lock_sys_tablesP5trx_t(m, v393)
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L11
	} else {
		goto L269
	}
L246:
	;
	v617 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 36, 1))))
	if v617&int32(64) != 0 {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 4)))
	v621 = v620
	goto L249
L248:
	;
	v621 = int32(0)
	goto L249
L249:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v625 = base.B2i32(v621 != int32(0))
	v626 = F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m, v621, v622, int32(3), v625)
	mBase = m.M
	v627 = m.ExcPending
	if v627 != 0 {
		goto L11
	} else {
		goto L250
	}
L250:
	;
	v629 = F__Z29os_file_delete_if_exists_funcPKcPb(m, v626, int32(0))
	mBase = m.M
	v630 = m.ExcPending
	if v630 != 0 {
		goto L11
	} else {
		goto L251
	}
L251:
	;
	if v626 == int32(0) {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v645 = F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m, v621, v643, int32(1), v625)
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L11
	} else {
		goto L256
	}
L253:
	;
	F_dlfree(m, v626)
	mBase = m.M
	goto L252
L254:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v634 == int32(0) {
		goto L253
	} else {
		goto L255
	}
L255:
	;
	v638 = F_malloc_usable_size(m, v626)
	mBase = m.M
	v641 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v638))
	goto L253
L256:
	;
	v648 = F__Z29os_file_delete_if_exists_funcPKcPb(m, v645, int32(0))
	mBase = m.M
	v649 = m.ExcPending
	if v649 != 0 {
		goto L11
	} else {
		goto L257
	}
L257:
	;
	if v645 == int32(0) {
		goto L259
	} else {
		goto L260
	}
L258:
	;
	if v621 == int32(0) {
		goto L245
	} else {
		goto L262
	}
L259:
	;
	F_dlfree(m, v645)
	mBase = m.M
	goto L258
L260:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v653 == int32(0) {
		goto L259
	} else {
		goto L261
	}
L261:
	;
	v657 = F_malloc_usable_size(m, v645)
	mBase = m.M
	v660 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v657))
	goto L259
L262:
	;
	v664 = int32(0)
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v668 = F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m, v664, v665, int32(2), v664)
	mBase = m.M
	v669 = m.ExcPending
	if v669 != 0 {
		goto L11
	} else {
		goto L263
	}
L263:
	;
	v671 = F__Z29os_file_delete_if_exists_funcPKcPb(m, v668, int32(0))
	mBase = m.M
	v672 = m.ExcPending
	if v672 != 0 {
		goto L11
	} else {
		goto L264
	}
L264:
	;
	if v668 == int32(0) {
		goto L266
	} else {
		goto L267
	}
L265:
	;
	goto L245
L266:
	;
	F_dlfree(m, v668)
	mBase = m.M
	goto L265
L267:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v676 == int32(0) {
		goto L266
	} else {
		goto L268
	}
L268:
	;
	v680 = F_malloc_usable_size(m, v668)
	mBase = m.M
	v683 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v680))
	goto L266
L269:
	;
	v691 = v688
	v692 = v613
	goto L220
L270:
	;
	v696 = int32(0)
	v700 = base.AtomicRmwCmpxchg32(m, int32(18741824), v696, v696, int32(2147483647))
	goto L274
L271:
	;
	if v700 != 0 {
		goto L277
	} else {
		goto L278
	}
L273:
	;
	goto L271
L274:
	;
	goto L276
L276:
	;
	goto L273
L277:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v706 = m.ExcPending
	if v706 != 0 {
		goto L11
	} else {
		goto L280
	}
L278:
	;
	goto L279
L279:
	;
	v709 = base.AtomicRmwSub32(m, v109, int32(352), int32(1))
	goto L283
L280:
	;
	goto L279
L281:
	;
	if v395 != 0 {
		goto L976
	} else {
		goto L977
	}
L282:
	;
	v2398 = F__ZN5trx_t8rollbackEPKy(m, v393, int32(0))
	mBase = m.M
	v2399 = m.ExcPending
	if v2399 != 0 {
		goto L11
	} else {
		goto L973
	}
L283:
	;
	if v691 != 0 {
		goto L289
	} else {
		goto L290
	}
L284:
	;
	if v2368 != 0 {
		goto L969
	} else {
		goto L970
	}
L285:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v2386 = m.ExcPending
	if v2386 != 0 {
		goto L11
	} else {
		goto L968
	}
L286:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L951
L287:
	;
	v2274 = F__ZN5trx_t8rollbackEPKy(m, v393, int32(0))
	mBase = m.M
	v2275 = m.ExcPending
	if v2275 != 0 {
		goto L285
	} else {
		goto L933
	}
L288:
	;
	v2079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 36, 4)))
	v2080 = int32(12288)
	if v2079&v2080 != v2080 {
		goto L843
	} else {
		goto L844
	}
L289:
	;
	v2073 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 1439, 1))) = uint8(v2073)
	v2076 = v393 + int32(1439)
	if v691 != 0 {
		v2269 = v2076
		v2270 = v691
		goto L287
	} else {
		goto L842
	}
L290:
	;
	if v709 == int32(1) {
		goto L289
	} else {
		goto L291
	}
L291:
	;
	goto L293
L292:
	;
	v2069 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 1439, 1))) = uint8(v2069)
	v2077 = v393 + int32(1439)
	goto L288
L293:
	;
	v712 = int32(18741824)
	goto L297
L295:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v2067 = m.ExcPending
	if v2067 != 0 {
		goto L285
	} else {
		goto L841
	}
L296:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L309
L297:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v724 = int32(1)
	v728 = v723 & int32(2147483647)
	if v728 != v724 {
		goto L299
	} else {
		goto L300
	}
L298:
	;
	if v735 != 0 {
		goto L306
	} else {
		goto L307
	}
L299:
	;
	v731 = v723 - v724
	goto L301
L300:
	;
	v731 = int32(0)
	goto L301
L301:
	;
	if v728 != int32(2147483647) {
		goto L302
	} else {
		goto L303
	}
L302:
	;
	v735 = v731
	goto L304
L303:
	;
	v735 = int32(0)
	goto L304
L304:
	;
	v737 = base.AtomicRmwCmpxchg32(m, v712, int32(0), v723, v735)
	if v737 != v723 {
		goto L297
	} else {
		goto L305
	}
L305:
	;
	goto L298
L306:
	;
	goto L296
L307:
	;
	v739 = int32(0)
	if base.B2i32(v722 == v739)&base.B2i32(v739 <= v723) != 0 {
		goto L306
	} else {
		goto L308
	}
L308:
	;
	F___wasilibc_futex_wake_wasix(m, v712, v728)
	mBase = m.M
	goto L306
L309:
	;
	v753 = m.G0
	v755 = v753 - int32(16)
	m.G0 = v755
	v757 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v757 <= int64(0) {
		goto L313
	} else {
		goto L314
	}
L310:
	;
	goto L322
L312:
	;
	goto L310
L313:
	;
	m.G0 = v755 + int32(16)
	goto L312
L314:
	;
	v761 = base.I64_div_u_s(v757, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 0, 8))) = v761
	v765 = v761*int64(3294967296) + v757
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 8, 4))) = uint32(v765)
	v767 = m.G1
	goto L315
L315:
	;
	v773 = F_clock_nanosleep(m, v755)
	mBase = m.M
	if v773 != 0 {
		goto L317
	} else {
		goto L318
	}
L316:
	;
	goto L313
L317:
	;
	v774 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 4))) = v773
	v778 = int32(-1)
	goto L319
L318:
	;
	v778 = int32(0)
	goto L319
L319:
	;
	if v778 != int32(-1) {
		goto L313
	} else {
		goto L320
	}
L320:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 0, 4)))
	if v781 == int32(27) {
		goto L315
	} else {
		goto L321
	}
L321:
	;
	goto L316
L322:
	;
	v794 = int32(0)
	v798 = base.AtomicRmwCmpxchg32(m, int32(18741824), v794, v794, int32(2147483647))
	goto L326
L323:
	;
	if v798 != 0 {
		goto L329
	} else {
		goto L330
	}
L325:
	;
	goto L323
L326:
	;
	goto L328
L328:
	;
	goto L325
L329:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v801 = m.ExcPending
	if v801 != 0 {
		goto L295
	} else {
		goto L332
	}
L330:
	;
	goto L331
L331:
	;
	v803 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(352), 4)))))
	if v803 == int32(0) {
		goto L292
	} else {
		goto L333
	}
L332:
	;
	goto L331
L333:
	;
	v806 = int32(18741824)
	goto L335
L334:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L347
L335:
	;
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v818 = int32(1)
	v822 = v817 & int32(2147483647)
	if v822 != v818 {
		goto L337
	} else {
		goto L338
	}
L336:
	;
	if v829 != 0 {
		goto L344
	} else {
		goto L345
	}
L337:
	;
	v825 = v817 - v818
	goto L339
L338:
	;
	v825 = int32(0)
	goto L339
L339:
	;
	if v822 != int32(2147483647) {
		goto L340
	} else {
		goto L341
	}
L340:
	;
	v829 = v825
	goto L342
L341:
	;
	v829 = int32(0)
	goto L342
L342:
	;
	v831 = base.AtomicRmwCmpxchg32(m, v806, int32(0), v817, v829)
	if v831 != v817 {
		goto L335
	} else {
		goto L343
	}
L343:
	;
	goto L336
L344:
	;
	goto L334
L345:
	;
	v833 = int32(0)
	if base.B2i32(v816 == v833)&base.B2i32(v833 <= v817) != 0 {
		goto L344
	} else {
		goto L346
	}
L346:
	;
	F___wasilibc_futex_wake_wasix(m, v806, v822)
	mBase = m.M
	goto L344
L347:
	;
	v847 = m.G0
	v849 = v847 - int32(16)
	m.G0 = v849
	v851 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v851 <= int64(0) {
		goto L351
	} else {
		goto L352
	}
L348:
	;
	goto L360
L350:
	;
	goto L348
L351:
	;
	m.G0 = v849 + int32(16)
	goto L350
L352:
	;
	v855 = base.I64_div_u_s(v851, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 8))) = v855
	v859 = v855*int64(3294967296) + v851
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 8, 4))) = uint32(v859)
	v861 = m.G1
	goto L353
L353:
	;
	v867 = F_clock_nanosleep(m, v849)
	mBase = m.M
	if v867 != 0 {
		goto L355
	} else {
		goto L356
	}
L354:
	;
	goto L351
L355:
	;
	v868 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 0, 4))) = v867
	v872 = int32(-1)
	goto L357
L356:
	;
	v872 = int32(0)
	goto L357
L357:
	;
	if v872 != int32(-1) {
		goto L351
	} else {
		goto L358
	}
L358:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 0, 4)))
	if v875 == int32(27) {
		goto L353
	} else {
		goto L359
	}
L359:
	;
	goto L354
L360:
	;
	v888 = int32(0)
	v892 = base.AtomicRmwCmpxchg32(m, int32(18741824), v888, v888, int32(2147483647))
	goto L364
L361:
	;
	if v892 != 0 {
		goto L367
	} else {
		goto L368
	}
L363:
	;
	goto L361
L364:
	;
	goto L366
L366:
	;
	goto L363
L367:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v895 = m.ExcPending
	if v895 != 0 {
		goto L295
	} else {
		goto L370
	}
L368:
	;
	goto L369
L369:
	;
	v897 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(352), 4)))))
	if v897 == int32(0) {
		goto L292
	} else {
		goto L371
	}
L370:
	;
	goto L369
L371:
	;
	v900 = int32(18741824)
	goto L373
L372:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L385
L373:
	;
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v912 = int32(1)
	v916 = v911 & int32(2147483647)
	if v916 != v912 {
		goto L375
	} else {
		goto L376
	}
L374:
	;
	if v923 != 0 {
		goto L382
	} else {
		goto L383
	}
L375:
	;
	v919 = v911 - v912
	goto L377
L376:
	;
	v919 = int32(0)
	goto L377
L377:
	;
	if v916 != int32(2147483647) {
		goto L378
	} else {
		goto L379
	}
L378:
	;
	v923 = v919
	goto L380
L379:
	;
	v923 = int32(0)
	goto L380
L380:
	;
	v925 = base.AtomicRmwCmpxchg32(m, v900, int32(0), v911, v923)
	if v925 != v911 {
		goto L373
	} else {
		goto L381
	}
L381:
	;
	goto L374
L382:
	;
	goto L372
L383:
	;
	v927 = int32(0)
	if base.B2i32(v910 == v927)&base.B2i32(v927 <= v911) != 0 {
		goto L382
	} else {
		goto L384
	}
L384:
	;
	F___wasilibc_futex_wake_wasix(m, v900, v916)
	mBase = m.M
	goto L382
L385:
	;
	v941 = m.G0
	v943 = v941 - int32(16)
	m.G0 = v943
	v945 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v945 <= int64(0) {
		goto L389
	} else {
		goto L390
	}
L386:
	;
	goto L398
L388:
	;
	goto L386
L389:
	;
	m.G0 = v943 + int32(16)
	goto L388
L390:
	;
	v949 = base.I64_div_u_s(v945, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 0, 8))) = v949
	v953 = v949*int64(3294967296) + v945
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 8, 4))) = uint32(v953)
	v955 = m.G1
	goto L391
L391:
	;
	v961 = F_clock_nanosleep(m, v943)
	mBase = m.M
	if v961 != 0 {
		goto L393
	} else {
		goto L394
	}
L392:
	;
	goto L389
L393:
	;
	v962 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962)), 0, 4))) = v961
	v966 = int32(-1)
	goto L395
L394:
	;
	v966 = int32(0)
	goto L395
L395:
	;
	if v966 != int32(-1) {
		goto L389
	} else {
		goto L396
	}
L396:
	;
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 0, 4)))
	if v969 == int32(27) {
		goto L391
	} else {
		goto L397
	}
L397:
	;
	goto L392
L398:
	;
	v982 = int32(0)
	v986 = base.AtomicRmwCmpxchg32(m, int32(18741824), v982, v982, int32(2147483647))
	goto L402
L399:
	;
	if v986 != 0 {
		goto L405
	} else {
		goto L406
	}
L401:
	;
	goto L399
L402:
	;
	goto L404
L404:
	;
	goto L401
L405:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v989 = m.ExcPending
	if v989 != 0 {
		goto L295
	} else {
		goto L408
	}
L406:
	;
	goto L407
L407:
	;
	v991 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(352), 4)))))
	if v991 == int32(0) {
		goto L292
	} else {
		goto L409
	}
L408:
	;
	goto L407
L409:
	;
	v994 = int32(18741824)
	goto L411
L410:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L423
L411:
	;
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1006 = int32(1)
	v1010 = v1005 & int32(2147483647)
	if v1010 != v1006 {
		goto L413
	} else {
		goto L414
	}
L412:
	;
	if v1017 != 0 {
		goto L420
	} else {
		goto L421
	}
L413:
	;
	v1013 = v1005 - v1006
	goto L415
L414:
	;
	v1013 = int32(0)
	goto L415
L415:
	;
	if v1010 != int32(2147483647) {
		goto L416
	} else {
		goto L417
	}
L416:
	;
	v1017 = v1013
	goto L418
L417:
	;
	v1017 = int32(0)
	goto L418
L418:
	;
	v1019 = base.AtomicRmwCmpxchg32(m, v994, int32(0), v1005, v1017)
	if v1019 != v1005 {
		goto L411
	} else {
		goto L419
	}
L419:
	;
	goto L412
L420:
	;
	goto L410
L421:
	;
	v1021 = int32(0)
	if base.B2i32(v1004 == v1021)&base.B2i32(v1021 <= v1005) != 0 {
		goto L420
	} else {
		goto L422
	}
L422:
	;
	F___wasilibc_futex_wake_wasix(m, v994, v1010)
	mBase = m.M
	goto L420
L423:
	;
	v1035 = m.G0
	v1037 = v1035 - int32(16)
	m.G0 = v1037
	v1039 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v1039 <= int64(0) {
		goto L427
	} else {
		goto L428
	}
L424:
	;
	goto L436
L426:
	;
	goto L424
L427:
	;
	m.G0 = v1037 + int32(16)
	goto L426
L428:
	;
	v1043 = base.I64_div_u_s(v1039, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037)), 0, 8))) = v1043
	v1047 = v1043*int64(3294967296) + v1039
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037)), 8, 4))) = uint32(v1047)
	v1049 = m.G1
	goto L429
L429:
	;
	v1055 = F_clock_nanosleep(m, v1037)
	mBase = m.M
	if v1055 != 0 {
		goto L431
	} else {
		goto L432
	}
L430:
	;
	goto L427
L431:
	;
	v1056 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 0, 4))) = v1055
	v1060 = int32(-1)
	goto L433
L432:
	;
	v1060 = int32(0)
	goto L433
L433:
	;
	if v1060 != int32(-1) {
		goto L427
	} else {
		goto L434
	}
L434:
	;
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 0, 4)))
	if v1063 == int32(27) {
		goto L429
	} else {
		goto L435
	}
L435:
	;
	goto L430
L436:
	;
	v1076 = int32(0)
	v1080 = base.AtomicRmwCmpxchg32(m, int32(18741824), v1076, v1076, int32(2147483647))
	goto L440
L437:
	;
	if v1080 != 0 {
		goto L443
	} else {
		goto L444
	}
L439:
	;
	goto L437
L440:
	;
	goto L442
L442:
	;
	goto L439
L443:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v1083 = m.ExcPending
	if v1083 != 0 {
		goto L295
	} else {
		goto L446
	}
L444:
	;
	goto L445
L445:
	;
	v1085 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(352), 4)))))
	if v1085 == int32(0) {
		goto L292
	} else {
		goto L447
	}
L446:
	;
	goto L445
L447:
	;
	v1088 = int32(18741824)
	goto L449
L448:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L461
L449:
	;
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1100 = int32(1)
	v1104 = v1099 & int32(2147483647)
	if v1104 != v1100 {
		goto L451
	} else {
		goto L452
	}
L450:
	;
	if v1111 != 0 {
		goto L458
	} else {
		goto L459
	}
L451:
	;
	v1107 = v1099 - v1100
	goto L453
L452:
	;
	v1107 = int32(0)
	goto L453
L453:
	;
	if v1104 != int32(2147483647) {
		goto L454
	} else {
		goto L455
	}
L454:
	;
	v1111 = v1107
	goto L456
L455:
	;
	v1111 = int32(0)
	goto L456
L456:
	;
	v1113 = base.AtomicRmwCmpxchg32(m, v1088, int32(0), v1099, v1111)
	if v1113 != v1099 {
		goto L449
	} else {
		goto L457
	}
L457:
	;
	goto L450
L458:
	;
	goto L448
L459:
	;
	v1115 = int32(0)
	if base.B2i32(v1098 == v1115)&base.B2i32(v1115 <= v1099) != 0 {
		goto L458
	} else {
		goto L460
	}
L460:
	;
	F___wasilibc_futex_wake_wasix(m, v1088, v1104)
	mBase = m.M
	goto L458
L461:
	;
	v1129 = m.G0
	v1131 = v1129 - int32(16)
	m.G0 = v1131
	v1133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v1133 <= int64(0) {
		goto L465
	} else {
		goto L466
	}
L462:
	;
	goto L474
L464:
	;
	goto L462
L465:
	;
	m.G0 = v1131 + int32(16)
	goto L464
L466:
	;
	v1137 = base.I64_div_u_s(v1133, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131)), 0, 8))) = v1137
	v1141 = v1137*int64(3294967296) + v1133
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131)), 8, 4))) = uint32(v1141)
	v1143 = m.G1
	goto L467
L467:
	;
	v1149 = F_clock_nanosleep(m, v1131)
	mBase = m.M
	if v1149 != 0 {
		goto L469
	} else {
		goto L470
	}
L468:
	;
	goto L465
L469:
	;
	v1150 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1150)), 0, 4))) = v1149
	v1154 = int32(-1)
	goto L471
L470:
	;
	v1154 = int32(0)
	goto L471
L471:
	;
	if v1154 != int32(-1) {
		goto L465
	} else {
		goto L472
	}
L472:
	;
	v1157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 0, 4)))
	if v1157 == int32(27) {
		goto L467
	} else {
		goto L473
	}
L473:
	;
	goto L468
L474:
	;
	v1170 = int32(0)
	v1174 = base.AtomicRmwCmpxchg32(m, int32(18741824), v1170, v1170, int32(2147483647))
	goto L478
L475:
	;
	if v1174 != 0 {
		goto L481
	} else {
		goto L482
	}
L477:
	;
	goto L475
L478:
	;
	goto L480
L480:
	;
	goto L477
L481:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v1177 = m.ExcPending
	if v1177 != 0 {
		goto L295
	} else {
		goto L484
	}
L482:
	;
	goto L483
L483:
	;
	v1179 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(352), 4)))))
	if v1179 == int32(0) {
		goto L292
	} else {
		goto L485
	}
L484:
	;
	goto L483
L485:
	;
	v1182 = int32(18741824)
	goto L487
L486:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L499
L487:
	;
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1194 = int32(1)
	v1198 = v1193 & int32(2147483647)
	if v1198 != v1194 {
		goto L489
	} else {
		goto L490
	}
L488:
	;
	if v1205 != 0 {
		goto L496
	} else {
		goto L497
	}
L489:
	;
	v1201 = v1193 - v1194
	goto L491
L490:
	;
	v1201 = int32(0)
	goto L491
L491:
	;
	if v1198 != int32(2147483647) {
		goto L492
	} else {
		goto L493
	}
L492:
	;
	v1205 = v1201
	goto L494
L493:
	;
	v1205 = int32(0)
	goto L494
L494:
	;
	v1207 = base.AtomicRmwCmpxchg32(m, v1182, int32(0), v1193, v1205)
	if v1207 != v1193 {
		goto L487
	} else {
		goto L495
	}
L495:
	;
	goto L488
L496:
	;
	goto L486
L497:
	;
	v1209 = int32(0)
	if base.B2i32(v1192 == v1209)&base.B2i32(v1209 <= v1193) != 0 {
		goto L496
	} else {
		goto L498
	}
L498:
	;
	F___wasilibc_futex_wake_wasix(m, v1182, v1198)
	mBase = m.M
	goto L496
L499:
	;
	v1223 = m.G0
	v1225 = v1223 - int32(16)
	m.G0 = v1225
	v1227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v1227 <= int64(0) {
		goto L503
	} else {
		goto L504
	}
L500:
	;
	goto L512
L502:
	;
	goto L500
L503:
	;
	m.G0 = v1225 + int32(16)
	goto L502
L504:
	;
	v1231 = base.I64_div_u_s(v1227, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1225)), 0, 8))) = v1231
	v1235 = v1231*int64(3294967296) + v1227
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1225)), 8, 4))) = uint32(v1235)
	v1237 = m.G1
	goto L505
L505:
	;
	v1243 = F_clock_nanosleep(m, v1225)
	mBase = m.M
	if v1243 != 0 {
		goto L507
	} else {
		goto L508
	}
L506:
	;
	goto L503
L507:
	;
	v1244 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1244)), 0, 4))) = v1243
	v1248 = int32(-1)
	goto L509
L508:
	;
	v1248 = int32(0)
	goto L509
L509:
	;
	if v1248 != int32(-1) {
		goto L503
	} else {
		goto L510
	}
L510:
	;
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 0, 4)))
	if v1251 == int32(27) {
		goto L505
	} else {
		goto L511
	}
L511:
	;
	goto L506
L512:
	;
	v1264 = int32(0)
	v1268 = base.AtomicRmwCmpxchg32(m, int32(18741824), v1264, v1264, int32(2147483647))
	goto L516
L513:
	;
	if v1268 != 0 {
		goto L519
	} else {
		goto L520
	}
L515:
	;
	goto L513
L516:
	;
	goto L518
L518:
	;
	goto L515
L519:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v1271 = m.ExcPending
	if v1271 != 0 {
		goto L295
	} else {
		goto L522
	}
L520:
	;
	goto L521
L521:
	;
	v1273 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(352), 4)))))
	if v1273 == int32(0) {
		goto L292
	} else {
		goto L523
	}
L522:
	;
	goto L521
L523:
	;
	v1276 = int32(18741824)
	goto L525
L524:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L537
L525:
	;
	v1286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1288 = int32(1)
	v1292 = v1287 & int32(2147483647)
	if v1292 != v1288 {
		goto L527
	} else {
		goto L528
	}
L526:
	;
	if v1299 != 0 {
		goto L534
	} else {
		goto L535
	}
L527:
	;
	v1295 = v1287 - v1288
	goto L529
L528:
	;
	v1295 = int32(0)
	goto L529
L529:
	;
	if v1292 != int32(2147483647) {
		goto L530
	} else {
		goto L531
	}
L530:
	;
	v1299 = v1295
	goto L532
L531:
	;
	v1299 = int32(0)
	goto L532
L532:
	;
	v1301 = base.AtomicRmwCmpxchg32(m, v1276, int32(0), v1287, v1299)
	if v1301 != v1287 {
		goto L525
	} else {
		goto L533
	}
L533:
	;
	goto L526
L534:
	;
	goto L524
L535:
	;
	v1303 = int32(0)
	if base.B2i32(v1286 == v1303)&base.B2i32(v1303 <= v1287) != 0 {
		goto L534
	} else {
		goto L536
	}
L536:
	;
	F___wasilibc_futex_wake_wasix(m, v1276, v1292)
	mBase = m.M
	goto L534
L537:
	;
	v1317 = m.G0
	v1319 = v1317 - int32(16)
	m.G0 = v1319
	v1321 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v1321 <= int64(0) {
		goto L541
	} else {
		goto L542
	}
L538:
	;
	goto L550
L540:
	;
	goto L538
L541:
	;
	m.G0 = v1319 + int32(16)
	goto L540
L542:
	;
	v1325 = base.I64_div_u_s(v1321, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 0, 8))) = v1325
	v1329 = v1325*int64(3294967296) + v1321
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 8, 4))) = uint32(v1329)
	v1331 = m.G1
	goto L543
L543:
	;
	v1337 = F_clock_nanosleep(m, v1319)
	mBase = m.M
	if v1337 != 0 {
		goto L545
	} else {
		goto L546
	}
L544:
	;
	goto L541
L545:
	;
	v1338 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1338)), 0, 4))) = v1337
	v1342 = int32(-1)
	goto L547
L546:
	;
	v1342 = int32(0)
	goto L547
L547:
	;
	if v1342 != int32(-1) {
		goto L541
	} else {
		goto L548
	}
L548:
	;
	v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331)), 0, 4)))
	if v1345 == int32(27) {
		goto L543
	} else {
		goto L549
	}
L549:
	;
	goto L544
L550:
	;
	v1358 = int32(0)
	v1362 = base.AtomicRmwCmpxchg32(m, int32(18741824), v1358, v1358, int32(2147483647))
	goto L554
L551:
	;
	if v1362 != 0 {
		goto L557
	} else {
		goto L558
	}
L553:
	;
	goto L551
L554:
	;
	goto L556
L556:
	;
	goto L553
L557:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v1365 = m.ExcPending
	if v1365 != 0 {
		goto L295
	} else {
		goto L560
	}
L558:
	;
	goto L559
L559:
	;
	v1367 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(352), 4)))))
	if v1367 == int32(0) {
		goto L292
	} else {
		goto L561
	}
L560:
	;
	goto L559
L561:
	;
	v1370 = int32(18741824)
	goto L563
L562:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L575
L563:
	;
	v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1382 = int32(1)
	v1386 = v1381 & int32(2147483647)
	if v1386 != v1382 {
		goto L565
	} else {
		goto L566
	}
L564:
	;
	if v1393 != 0 {
		goto L572
	} else {
		goto L573
	}
L565:
	;
	v1389 = v1381 - v1382
	goto L567
L566:
	;
	v1389 = int32(0)
	goto L567
L567:
	;
	if v1386 != int32(2147483647) {
		goto L568
	} else {
		goto L569
	}
L568:
	;
	v1393 = v1389
	goto L570
L569:
	;
	v1393 = int32(0)
	goto L570
L570:
	;
	v1395 = base.AtomicRmwCmpxchg32(m, v1370, int32(0), v1381, v1393)
	if v1395 != v1381 {
		goto L563
	} else {
		goto L571
	}
L571:
	;
	goto L564
L572:
	;
	goto L562
L573:
	;
	v1397 = int32(0)
	if base.B2i32(v1380 == v1397)&base.B2i32(v1397 <= v1381) != 0 {
		goto L572
	} else {
		goto L574
	}
L574:
	;
	F___wasilibc_futex_wake_wasix(m, v1370, v1386)
	mBase = m.M
	goto L572
L575:
	;
	v1411 = m.G0
	v1413 = v1411 - int32(16)
	m.G0 = v1413
	v1415 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v1415 <= int64(0) {
		goto L579
	} else {
		goto L580
	}
L576:
	;
	goto L588
L578:
	;
	goto L576
L579:
	;
	m.G0 = v1413 + int32(16)
	goto L578
L580:
	;
	v1419 = base.I64_div_u_s(v1415, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1413)), 0, 8))) = v1419
	v1423 = v1419*int64(3294967296) + v1415
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1413)), 8, 4))) = uint32(v1423)
	v1425 = m.G1
	goto L581
L581:
	;
	v1431 = F_clock_nanosleep(m, v1413)
	mBase = m.M
	if v1431 != 0 {
		goto L583
	} else {
		goto L584
	}
L582:
	;
	goto L579
L583:
	;
	v1432 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 0, 4))) = v1431
	v1436 = int32(-1)
	goto L585
L584:
	;
	v1436 = int32(0)
	goto L585
L585:
	;
	if v1436 != int32(-1) {
		goto L579
	} else {
		goto L586
	}
L586:
	;
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1425)), 0, 4)))
	if v1439 == int32(27) {
		goto L581
	} else {
		goto L587
	}
L587:
	;
	goto L582
L588:
	;
	v1452 = int32(0)
	v1456 = base.AtomicRmwCmpxchg32(m, int32(18741824), v1452, v1452, int32(2147483647))
	goto L592
L589:
	;
	if v1456 != 0 {
		goto L595
	} else {
		goto L596
	}
L591:
	;
	goto L589
L592:
	;
	goto L594
L594:
	;
	goto L591
L595:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v1459 = m.ExcPending
	if v1459 != 0 {
		goto L295
	} else {
		goto L598
	}
L596:
	;
	goto L597
L597:
	;
	v1461 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(352), 4)))))
	if v1461 == int32(0) {
		goto L292
	} else {
		goto L599
	}
L598:
	;
	goto L597
L599:
	;
	v1464 = int32(18741824)
	goto L601
L600:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L613
L601:
	;
	v1474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1476 = int32(1)
	v1480 = v1475 & int32(2147483647)
	if v1480 != v1476 {
		goto L603
	} else {
		goto L604
	}
L602:
	;
	if v1487 != 0 {
		goto L610
	} else {
		goto L611
	}
L603:
	;
	v1483 = v1475 - v1476
	goto L605
L604:
	;
	v1483 = int32(0)
	goto L605
L605:
	;
	if v1480 != int32(2147483647) {
		goto L606
	} else {
		goto L607
	}
L606:
	;
	v1487 = v1483
	goto L608
L607:
	;
	v1487 = int32(0)
	goto L608
L608:
	;
	v1489 = base.AtomicRmwCmpxchg32(m, v1464, int32(0), v1475, v1487)
	if v1489 != v1475 {
		goto L601
	} else {
		goto L609
	}
L609:
	;
	goto L602
L610:
	;
	goto L600
L611:
	;
	v1491 = int32(0)
	if base.B2i32(v1474 == v1491)&base.B2i32(v1491 <= v1475) != 0 {
		goto L610
	} else {
		goto L612
	}
L612:
	;
	F___wasilibc_futex_wake_wasix(m, v1464, v1480)
	mBase = m.M
	goto L610
L613:
	;
	v1505 = m.G0
	v1507 = v1505 - int32(16)
	m.G0 = v1507
	v1509 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v1509 <= int64(0) {
		goto L617
	} else {
		goto L618
	}
L614:
	;
	goto L626
L616:
	;
	goto L614
L617:
	;
	m.G0 = v1507 + int32(16)
	goto L616
L618:
	;
	v1513 = base.I64_div_u_s(v1509, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1507)), 0, 8))) = v1513
	v1517 = v1513*int64(3294967296) + v1509
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1507)), 8, 4))) = uint32(v1517)
	v1519 = m.G1
	goto L619
L619:
	;
	v1525 = F_clock_nanosleep(m, v1507)
	mBase = m.M
	if v1525 != 0 {
		goto L621
	} else {
		goto L622
	}
L620:
	;
	goto L617
L621:
	;
	v1526 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1526)), 0, 4))) = v1525
	v1530 = int32(-1)
	goto L623
L622:
	;
	v1530 = int32(0)
	goto L623
L623:
	;
	if v1530 != int32(-1) {
		goto L617
	} else {
		goto L624
	}
L624:
	;
	v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1519)), 0, 4)))
	if v1533 == int32(27) {
		goto L619
	} else {
		goto L625
	}
L625:
	;
	goto L620
L626:
	;
	v1546 = int32(0)
	v1550 = base.AtomicRmwCmpxchg32(m, int32(18741824), v1546, v1546, int32(2147483647))
	goto L630
L627:
	;
	if v1550 != 0 {
		goto L633
	} else {
		goto L634
	}
L629:
	;
	goto L627
L630:
	;
	goto L632
L632:
	;
	goto L629
L633:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v1553 = m.ExcPending
	if v1553 != 0 {
		goto L295
	} else {
		goto L636
	}
L634:
	;
	goto L635
L635:
	;
	v1555 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(352), 4)))))
	if v1555 == int32(0) {
		goto L292
	} else {
		goto L637
	}
L636:
	;
	goto L635
L637:
	;
	v1558 = int32(18741824)
	goto L639
L638:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L651
L639:
	;
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1570 = int32(1)
	v1574 = v1569 & int32(2147483647)
	if v1574 != v1570 {
		goto L641
	} else {
		goto L642
	}
L640:
	;
	if v1581 != 0 {
		goto L648
	} else {
		goto L649
	}
L641:
	;
	v1577 = v1569 - v1570
	goto L643
L642:
	;
	v1577 = int32(0)
	goto L643
L643:
	;
	if v1574 != int32(2147483647) {
		goto L644
	} else {
		goto L645
	}
L644:
	;
	v1581 = v1577
	goto L646
L645:
	;
	v1581 = int32(0)
	goto L646
L646:
	;
	v1583 = base.AtomicRmwCmpxchg32(m, v1558, int32(0), v1569, v1581)
	if v1583 != v1569 {
		goto L639
	} else {
		goto L647
	}
L647:
	;
	goto L640
L648:
	;
	goto L638
L649:
	;
	v1585 = int32(0)
	if base.B2i32(v1568 == v1585)&base.B2i32(v1585 <= v1569) != 0 {
		goto L648
	} else {
		goto L650
	}
L650:
	;
	F___wasilibc_futex_wake_wasix(m, v1558, v1574)
	mBase = m.M
	goto L648
L651:
	;
	v1599 = m.G0
	v1601 = v1599 - int32(16)
	m.G0 = v1601
	v1603 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v1603 <= int64(0) {
		goto L655
	} else {
		goto L656
	}
L652:
	;
	goto L664
L654:
	;
	goto L652
L655:
	;
	m.G0 = v1601 + int32(16)
	goto L654
L656:
	;
	v1607 = base.I64_div_u_s(v1603, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601)), 0, 8))) = v1607
	v1611 = v1607*int64(3294967296) + v1603
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601)), 8, 4))) = uint32(v1611)
	v1613 = m.G1
	goto L657
L657:
	;
	v1619 = F_clock_nanosleep(m, v1601)
	mBase = m.M
	if v1619 != 0 {
		goto L659
	} else {
		goto L660
	}
L658:
	;
	goto L655
L659:
	;
	v1620 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1620)), 0, 4))) = v1619
	v1624 = int32(-1)
	goto L661
L660:
	;
	v1624 = int32(0)
	goto L661
L661:
	;
	if v1624 != int32(-1) {
		goto L655
	} else {
		goto L662
	}
L662:
	;
	v1627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1613)), 0, 4)))
	if v1627 == int32(27) {
		goto L657
	} else {
		goto L663
	}
L663:
	;
	goto L658
L664:
	;
	v1640 = int32(0)
	v1644 = base.AtomicRmwCmpxchg32(m, int32(18741824), v1640, v1640, int32(2147483647))
	goto L668
L665:
	;
	if v1644 != 0 {
		goto L671
	} else {
		goto L672
	}
L667:
	;
	goto L665
L668:
	;
	goto L670
L670:
	;
	goto L667
L671:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v1647 = m.ExcPending
	if v1647 != 0 {
		goto L295
	} else {
		goto L674
	}
L672:
	;
	goto L673
L673:
	;
	v1649 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(352), 4)))))
	if v1649 == int32(0) {
		goto L292
	} else {
		goto L675
	}
L674:
	;
	goto L673
L675:
	;
	v1652 = int32(18741824)
	goto L677
L676:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L689
L677:
	;
	v1662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1664 = int32(1)
	v1668 = v1663 & int32(2147483647)
	if v1668 != v1664 {
		goto L679
	} else {
		goto L680
	}
L678:
	;
	if v1675 != 0 {
		goto L686
	} else {
		goto L687
	}
L679:
	;
	v1671 = v1663 - v1664
	goto L681
L680:
	;
	v1671 = int32(0)
	goto L681
L681:
	;
	if v1668 != int32(2147483647) {
		goto L682
	} else {
		goto L683
	}
L682:
	;
	v1675 = v1671
	goto L684
L683:
	;
	v1675 = int32(0)
	goto L684
L684:
	;
	v1677 = base.AtomicRmwCmpxchg32(m, v1652, int32(0), v1663, v1675)
	if v1677 != v1663 {
		goto L677
	} else {
		goto L685
	}
L685:
	;
	goto L678
L686:
	;
	goto L676
L687:
	;
	v1679 = int32(0)
	if base.B2i32(v1662 == v1679)&base.B2i32(v1679 <= v1663) != 0 {
		goto L686
	} else {
		goto L688
	}
L688:
	;
	F___wasilibc_futex_wake_wasix(m, v1652, v1668)
	mBase = m.M
	goto L686
L689:
	;
	v1693 = m.G0
	v1695 = v1693 - int32(16)
	m.G0 = v1695
	v1697 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v1697 <= int64(0) {
		goto L693
	} else {
		goto L694
	}
L690:
	;
	goto L702
L692:
	;
	goto L690
L693:
	;
	m.G0 = v1695 + int32(16)
	goto L692
L694:
	;
	v1701 = base.I64_div_u_s(v1697, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1695)), 0, 8))) = v1701
	v1705 = v1701*int64(3294967296) + v1697
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1695)), 8, 4))) = uint32(v1705)
	v1707 = m.G1
	goto L695
L695:
	;
	v1713 = F_clock_nanosleep(m, v1695)
	mBase = m.M
	if v1713 != 0 {
		goto L697
	} else {
		goto L698
	}
L696:
	;
	goto L693
L697:
	;
	v1714 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1714)), 0, 4))) = v1713
	v1718 = int32(-1)
	goto L699
L698:
	;
	v1718 = int32(0)
	goto L699
L699:
	;
	if v1718 != int32(-1) {
		goto L693
	} else {
		goto L700
	}
L700:
	;
	v1721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1707)), 0, 4)))
	if v1721 == int32(27) {
		goto L695
	} else {
		goto L701
	}
L701:
	;
	goto L696
L702:
	;
	v1734 = int32(0)
	v1738 = base.AtomicRmwCmpxchg32(m, int32(18741824), v1734, v1734, int32(2147483647))
	goto L706
L703:
	;
	if v1738 != 0 {
		goto L709
	} else {
		goto L710
	}
L705:
	;
	goto L703
L706:
	;
	goto L708
L708:
	;
	goto L705
L709:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v1741 = m.ExcPending
	if v1741 != 0 {
		goto L295
	} else {
		goto L712
	}
L710:
	;
	goto L711
L711:
	;
	v1743 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(352), 4)))))
	if v1743 == int32(0) {
		goto L292
	} else {
		goto L713
	}
L712:
	;
	goto L711
L713:
	;
	v1746 = int32(18741824)
	goto L715
L714:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L727
L715:
	;
	v1756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1758 = int32(1)
	v1762 = v1757 & int32(2147483647)
	if v1762 != v1758 {
		goto L717
	} else {
		goto L718
	}
L716:
	;
	if v1769 != 0 {
		goto L724
	} else {
		goto L725
	}
L717:
	;
	v1765 = v1757 - v1758
	goto L719
L718:
	;
	v1765 = int32(0)
	goto L719
L719:
	;
	if v1762 != int32(2147483647) {
		goto L720
	} else {
		goto L721
	}
L720:
	;
	v1769 = v1765
	goto L722
L721:
	;
	v1769 = int32(0)
	goto L722
L722:
	;
	v1771 = base.AtomicRmwCmpxchg32(m, v1746, int32(0), v1757, v1769)
	if v1771 != v1757 {
		goto L715
	} else {
		goto L723
	}
L723:
	;
	goto L716
L724:
	;
	goto L714
L725:
	;
	v1773 = int32(0)
	if base.B2i32(v1756 == v1773)&base.B2i32(v1773 <= v1757) != 0 {
		goto L724
	} else {
		goto L726
	}
L726:
	;
	F___wasilibc_futex_wake_wasix(m, v1746, v1762)
	mBase = m.M
	goto L724
L727:
	;
	v1787 = m.G0
	v1789 = v1787 - int32(16)
	m.G0 = v1789
	v1791 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v1791 <= int64(0) {
		goto L731
	} else {
		goto L732
	}
L728:
	;
	goto L740
L730:
	;
	goto L728
L731:
	;
	m.G0 = v1789 + int32(16)
	goto L730
L732:
	;
	v1795 = base.I64_div_u_s(v1791, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1789)), 0, 8))) = v1795
	v1799 = v1795*int64(3294967296) + v1791
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1789)), 8, 4))) = uint32(v1799)
	v1801 = m.G1
	goto L733
L733:
	;
	v1807 = F_clock_nanosleep(m, v1789)
	mBase = m.M
	if v1807 != 0 {
		goto L735
	} else {
		goto L736
	}
L734:
	;
	goto L731
L735:
	;
	v1808 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1808)), 0, 4))) = v1807
	v1812 = int32(-1)
	goto L737
L736:
	;
	v1812 = int32(0)
	goto L737
L737:
	;
	if v1812 != int32(-1) {
		goto L731
	} else {
		goto L738
	}
L738:
	;
	v1815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1801)), 0, 4)))
	if v1815 == int32(27) {
		goto L733
	} else {
		goto L739
	}
L739:
	;
	goto L734
L740:
	;
	v1828 = int32(0)
	v1832 = base.AtomicRmwCmpxchg32(m, int32(18741824), v1828, v1828, int32(2147483647))
	goto L744
L741:
	;
	if v1832 != 0 {
		goto L747
	} else {
		goto L748
	}
L743:
	;
	goto L741
L744:
	;
	goto L746
L746:
	;
	goto L743
L747:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v1835 = m.ExcPending
	if v1835 != 0 {
		goto L295
	} else {
		goto L750
	}
L748:
	;
	goto L749
L749:
	;
	v1837 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(352), 4)))))
	if v1837 == int32(0) {
		goto L292
	} else {
		goto L751
	}
L750:
	;
	goto L749
L751:
	;
	v1840 = int32(18741824)
	goto L753
L752:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L765
L753:
	;
	v1850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1852 = int32(1)
	v1856 = v1851 & int32(2147483647)
	if v1856 != v1852 {
		goto L755
	} else {
		goto L756
	}
L754:
	;
	if v1863 != 0 {
		goto L762
	} else {
		goto L763
	}
L755:
	;
	v1859 = v1851 - v1852
	goto L757
L756:
	;
	v1859 = int32(0)
	goto L757
L757:
	;
	if v1856 != int32(2147483647) {
		goto L758
	} else {
		goto L759
	}
L758:
	;
	v1863 = v1859
	goto L760
L759:
	;
	v1863 = int32(0)
	goto L760
L760:
	;
	v1865 = base.AtomicRmwCmpxchg32(m, v1840, int32(0), v1851, v1863)
	if v1865 != v1851 {
		goto L753
	} else {
		goto L761
	}
L761:
	;
	goto L754
L762:
	;
	goto L752
L763:
	;
	v1867 = int32(0)
	if base.B2i32(v1850 == v1867)&base.B2i32(v1867 <= v1851) != 0 {
		goto L762
	} else {
		goto L764
	}
L764:
	;
	F___wasilibc_futex_wake_wasix(m, v1840, v1856)
	mBase = m.M
	goto L762
L765:
	;
	v1881 = m.G0
	v1883 = v1881 - int32(16)
	m.G0 = v1883
	v1885 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v1885 <= int64(0) {
		goto L769
	} else {
		goto L770
	}
L766:
	;
	goto L778
L768:
	;
	goto L766
L769:
	;
	m.G0 = v1883 + int32(16)
	goto L768
L770:
	;
	v1889 = base.I64_div_u_s(v1885, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1883)), 0, 8))) = v1889
	v1893 = v1889*int64(3294967296) + v1885
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1883)), 8, 4))) = uint32(v1893)
	v1895 = m.G1
	goto L771
L771:
	;
	v1901 = F_clock_nanosleep(m, v1883)
	mBase = m.M
	if v1901 != 0 {
		goto L773
	} else {
		goto L774
	}
L772:
	;
	goto L769
L773:
	;
	v1902 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1902)), 0, 4))) = v1901
	v1906 = int32(-1)
	goto L775
L774:
	;
	v1906 = int32(0)
	goto L775
L775:
	;
	if v1906 != int32(-1) {
		goto L769
	} else {
		goto L776
	}
L776:
	;
	v1909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1895)), 0, 4)))
	if v1909 == int32(27) {
		goto L771
	} else {
		goto L777
	}
L777:
	;
	goto L772
L778:
	;
	v1922 = int32(0)
	v1926 = base.AtomicRmwCmpxchg32(m, int32(18741824), v1922, v1922, int32(2147483647))
	goto L782
L779:
	;
	if v1926 != 0 {
		goto L785
	} else {
		goto L786
	}
L781:
	;
	goto L779
L782:
	;
	goto L784
L784:
	;
	goto L781
L785:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v1929 = m.ExcPending
	if v1929 != 0 {
		goto L295
	} else {
		goto L788
	}
L786:
	;
	goto L787
L787:
	;
	v1931 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(352), 4)))))
	if v1931 == int32(0) {
		goto L292
	} else {
		goto L789
	}
L788:
	;
	goto L787
L789:
	;
	v1934 = int32(18741824)
	goto L791
L790:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(50000000)
	goto L803
L791:
	;
	v1944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1946 = int32(1)
	v1950 = v1945 & int32(2147483647)
	if v1950 != v1946 {
		goto L793
	} else {
		goto L794
	}
L792:
	;
	if v1957 != 0 {
		goto L800
	} else {
		goto L801
	}
L793:
	;
	v1953 = v1945 - v1946
	goto L795
L794:
	;
	v1953 = int32(0)
	goto L795
L795:
	;
	if v1950 != int32(2147483647) {
		goto L796
	} else {
		goto L797
	}
L796:
	;
	v1957 = v1953
	goto L798
L797:
	;
	v1957 = int32(0)
	goto L798
L798:
	;
	v1959 = base.AtomicRmwCmpxchg32(m, v1934, int32(0), v1945, v1957)
	if v1959 != v1945 {
		goto L791
	} else {
		goto L799
	}
L799:
	;
	goto L792
L800:
	;
	goto L790
L801:
	;
	v1961 = int32(0)
	if base.B2i32(v1944 == v1961)&base.B2i32(v1961 <= v1945) != 0 {
		goto L800
	} else {
		goto L802
	}
L802:
	;
	F___wasilibc_futex_wake_wasix(m, v1934, v1950)
	mBase = m.M
	goto L800
L803:
	;
	v1975 = m.G0
	v1977 = v1975 - int32(16)
	m.G0 = v1977
	v1979 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v1979 <= int64(0) {
		goto L807
	} else {
		goto L808
	}
L804:
	;
	goto L816
L806:
	;
	goto L804
L807:
	;
	m.G0 = v1977 + int32(16)
	goto L806
L808:
	;
	v1983 = base.I64_div_u_s(v1979, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1977)), 0, 8))) = v1983
	v1987 = v1983*int64(3294967296) + v1979
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1977)), 8, 4))) = uint32(v1987)
	v1989 = m.G1
	goto L809
L809:
	;
	v1995 = F_clock_nanosleep(m, v1977)
	mBase = m.M
	if v1995 != 0 {
		goto L811
	} else {
		goto L812
	}
L810:
	;
	goto L807
L811:
	;
	v1996 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1996)), 0, 4))) = v1995
	v2000 = int32(-1)
	goto L813
L812:
	;
	v2000 = int32(0)
	goto L813
L813:
	;
	if v2000 != int32(-1) {
		goto L807
	} else {
		goto L814
	}
L814:
	;
	v2003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1989)), 0, 4)))
	if v2003 == int32(27) {
		goto L809
	} else {
		goto L815
	}
L815:
	;
	goto L810
L816:
	;
	v2016 = int32(0)
	v2020 = base.AtomicRmwCmpxchg32(m, int32(18741824), v2016, v2016, int32(2147483647))
	goto L820
L817:
	;
	if v2020 != 0 {
		goto L823
	} else {
		goto L824
	}
L819:
	;
	goto L817
L820:
	;
	goto L822
L822:
	;
	goto L819
L823:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v2023 = m.ExcPending
	if v2023 != 0 {
		goto L295
	} else {
		goto L826
	}
L824:
	;
	goto L825
L825:
	;
	v2025 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v109, int32(352), 4)))))
	if v2025 == int32(0) {
		goto L292
	} else {
		goto L827
	}
L826:
	;
	goto L825
L827:
	;
	v2028 = int32(18741824)
	goto L829
L828:
	;
	goto L286
L829:
	;
	v2038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v2039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v2040 = int32(1)
	v2044 = v2039 & int32(2147483647)
	if v2044 != v2040 {
		goto L831
	} else {
		goto L832
	}
L830:
	;
	if v2051 != 0 {
		goto L838
	} else {
		goto L839
	}
L831:
	;
	v2047 = v2039 - v2040
	goto L833
L832:
	;
	v2047 = int32(0)
	goto L833
L833:
	;
	if v2044 != int32(2147483647) {
		goto L834
	} else {
		goto L835
	}
L834:
	;
	v2051 = v2047
	goto L836
L835:
	;
	v2051 = int32(0)
	goto L836
L836:
	;
	v2053 = base.AtomicRmwCmpxchg32(m, v2028, int32(0), v2039, v2051)
	if v2053 != v2039 {
		goto L829
	} else {
		goto L837
	}
L837:
	;
	goto L830
L838:
	;
	goto L828
L839:
	;
	v2055 = int32(0)
	if base.B2i32(v2038 == v2055)&base.B2i32(v2055 <= v2039) != 0 {
		goto L838
	} else {
		goto L840
	}
L840:
	;
	F___wasilibc_futex_wake_wasix(m, v2028, v2044)
	mBase = m.M
	goto L838
L841:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L842:
	;
	v2077 = v2076
	goto L288
L843:
	;
	v2084 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 1432, 1))))
	if v2084&int32(8) != 0 {
		goto L846
	} else {
		goto L847
	}
L844:
	;
	v2121 = int32(0)
	goto L845
L845:
	;
	v2124 = int32(0)
	if v692|base.B2i32(v2121 != v2124) == v2124 {
		goto L865
	} else {
		goto L866
	}
L846:
	;
	goto L849
L847:
	;
	goto L848
L848:
	;
	goto L854
L849:
	;
	v2088 = F__ZL27delete_table_check_foreignsRK12dict_table_t16enum_sql_command(m, v109, v25)
	mBase = m.M
	v2089 = m.ExcPending
	if v2089 != 0 {
		goto L851
	} else {
		goto L852
	}
L850:
	;
	if v2088 != 0 {
		v2394 = v2077
		v2395 = int32(38)
		goto L282
	} else {
		goto L853
	}
L851:
	;
	goto L285
L852:
	;
	goto L850
L853:
	;
	goto L848
L854:
	;
	v2094 = int32(0)
	v2096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741888, 0, 4)))
	if v2096 == v2094 {
		v2118 = v2094
		goto L857
	} else {
		goto L858
	}
L855:
	;
	v2121 = v2118
	goto L845
L856:
	;
	goto L285
L857:
	;
	goto L855
L858:
	;
	v2099 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2096)), 49, 1))))
	if v2099&int32(8) != 0 {
		v2118 = v2094
		goto L857
	} else {
		goto L859
	}
L859:
	;
	v2103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741892, 0, 4)))
	if v2103 == int32(0) {
		v2118 = v2094
		goto L857
	} else {
		goto L860
	}
L860:
	;
	v2106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2103)), 49, 1))))
	if v2106&int32(8) != 0 {
		v2118 = v2094
		goto L857
	} else {
		goto L861
	}
L861:
	;
	v2109 = F__Z16pars_info_createv(m)
	mBase = m.M
	v2110 = m.ExcPending
	if v2110 != 0 {
		goto L856
	} else {
		goto L862
	}
L862:
	;
	v2112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(12))), 0, 4)))
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v2109, int32(8637849), v2112)
	mBase = m.M
	v2114 = m.ExcPending
	if v2114 != 0 {
		goto L856
	} else {
		goto L863
	}
L863:
	;
	v2116 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v2109, int32(8941576), v393)
	mBase = m.M
	v2117 = m.ExcPending
	if v2117 != 0 {
		goto L856
	} else {
		goto L864
	}
L864:
	;
	v2118 = v2116
	goto L857
L865:
	;
	goto L868
L866:
	;
	v2133 = v2121
	goto L867
L867:
	;
	if v2133 != 0 {
		v2269 = v2077
		v2270 = v2133
		goto L287
	} else {
		goto L872
	}
L868:
	;
	v2131 = F__ZN5trx_t21drop_table_statisticsERK12table_name_t(m, v393, v109+int32(12))
	mBase = m.M
	v2132 = m.ExcPending
	if v2132 != 0 {
		goto L870
	} else {
		goto L871
	}
L869:
	;
	v2133 = v2131
	goto L867
L870:
	;
	goto L285
L871:
	;
	goto L869
L872:
	;
	goto L873
L873:
	;
	v2134 = F__ZN5trx_t10drop_tableERK12dict_table_t(m, v393, v109)
	mBase = m.M
	v2135 = m.ExcPending
	if v2135 != 0 {
		goto L875
	} else {
		goto L876
	}
L874:
	;
	if v2134 != 0 {
		v2269 = v2077
		v2270 = v2134
		goto L287
	} else {
		goto L877
	}
L875:
	;
	goto L285
L876:
	;
	goto L874
L877:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(0)
	goto L878
L878:
	;
	F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE(m, v393, v14+int32(32))
	mBase = m.M
	v2143 = m.ExcPending
	if v2143 != 0 {
		goto L880
	} else {
		goto L881
	}
L880:
	;
	v2249 = int32(m.ExcTag)
	v2250 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v2253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	if v2253 != 0 {
		goto L923
	} else {
		goto L924
	}
L881:
	;
	v2144 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2077)), 0, 1))) = uint8(v2144)
	goto L882
L882:
	;
	v2146 = int32(18741824)
	goto L886
L883:
	;
	if v692 == int32(0) {
		goto L898
	} else {
		goto L899
	}
L885:
	;
	goto L883
L886:
	;
	v2156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v2157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v2158 = int32(1)
	v2162 = v2157 & int32(2147483647)
	if v2162 != v2158 {
		goto L888
	} else {
		goto L889
	}
L887:
	;
	if v2169 != 0 {
		goto L895
	} else {
		goto L896
	}
L888:
	;
	v2165 = v2157 - v2158
	goto L890
L889:
	;
	v2165 = int32(0)
	goto L890
L890:
	;
	if v2162 != int32(2147483647) {
		goto L891
	} else {
		goto L892
	}
L891:
	;
	v2169 = v2165
	goto L893
L892:
	;
	v2169 = int32(0)
	goto L893
L893:
	;
	v2171 = base.AtomicRmwCmpxchg32(m, v2146, int32(0), v2157, v2169)
	if v2171 != v2157 {
		goto L886
	} else {
		goto L894
	}
L894:
	;
	goto L887
L895:
	;
	goto L885
L896:
	;
	v2173 = int32(0)
	if base.B2i32(v2156 == v2173)&base.B2i32(v2173 <= v2157) != 0 {
		goto L895
	} else {
		goto L897
	}
L897:
	;
	F___wasilibc_futex_wake_wasix(m, v2146, v2162)
	mBase = m.M
	goto L895
L898:
	;
	F__ZN10dict_stats5closeEv(m, v14+int32(8))
	mBase = m.M
	v2187 = m.ExcPending
	if v2187 != 0 {
		goto L880
	} else {
		goto L901
	}
L899:
	;
	goto L900
L900:
	;
	v2188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v2189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	v2190 = v2189
	goto L902
L901:
	;
	goto L900
L902:
	;
	if v2190 == v2188 {
		goto L904
	} else {
		goto L905
	}
L904:
	;
	v2202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 1456, 8)))
	F__Z15log_write_up_toybPK19completion_callback(m, v2202, int32(1), int32(0))
	mBase = m.M
	v2206 = m.ExcPending
	if v2206 != 0 {
		goto L880
	} else {
		goto L907
	}
L905:
	;
	goto L906
L906:
	;
	v2233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2190)), 0, 4)))
	v2234 = F__Z18os_file_close_funci(m, v2233)
	mBase = m.M
	v2235 = m.ExcPending
	if v2235 != 0 {
		goto L880
	} else {
		goto L922
	}
L907:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 1456, 8))) = int64(0)
	if v393 != v26 {
		goto L908
	} else {
		goto L909
	}
L908:
	;
	F__ZN5trx_t4freeEv(m, v393)
	mBase = m.M
	v2211 = m.ExcPending
	if v2211 != 0 {
		goto L880
	} else {
		goto L911
	}
L909:
	;
	goto L910
L910:
	;
	if v395|v552 != 0 {
		goto L912
	} else {
		goto L913
	}
L911:
	;
	goto L910
L912:
	;
	v2216 = base.AtomicRmwSub32(m, int32(80), int32(27587008), int32(1))
	goto L914
L913:
	;
	goto L914
L914:
	;
	v2217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	if v2217 != 0 {
		goto L915
	} else {
		goto L916
	}
L915:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v2217
	v2219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	if v2217 == int32(0) {
		goto L919
	} else {
		goto L920
	}
L916:
	;
	goto L917
L917:
	;
	v2931 = int32(0)
	goto L1
L918:
	;
	goto L917
L919:
	;
	F_dlfree(m, v2217)
	mBase = m.M
	goto L918
L920:
	;
	v2223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2223 == int32(0) {
		goto L919
	} else {
		goto L921
	}
L921:
	;
	v2227 = F_malloc_usable_size(m, v2217)
	mBase = m.M
	v2230 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2227))
	goto L919
L922:
	;
	v2190 = v2190 + int32(4)
	goto L902
L923:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v2253
	v2255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	if v2253 == int32(0) {
		goto L927
	} else {
		goto L928
	}
L924:
	;
	goto L925
L925:
	;
	goto L930
L926:
	;
	goto L925
L927:
	;
	F_dlfree(m, v2253)
	mBase = m.M
	goto L926
L928:
	;
	v2259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2259 == int32(0) {
		goto L927
	} else {
		goto L929
	}
L929:
	;
	v2263 = F_malloc_usable_size(m, v2253)
	mBase = m.M
	v2266 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2263))
	goto L927
L930:
	;
	{
		m.ExcTag = uint32(v2249)
		m.ExcVals[0] = uint64(v2250)
		m.ExcPending = 1
	}
	goto L932
L932:
	;
	goto L285
L933:
	;
	switch v2270 - int32(33) {
	case 0, 5:
		v2400 = v2269
		v2401 = v2270
		goto L281
	default:
		goto L934
	}
L934:
	;
	base.MemoryFill(m, v14+int32(32), int32(0), int32(140))
	goto L935
L935:
	;
	v2285 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v14+int32(32))
	mBase = m.M
	v2286 = m.ExcPending
	if v2286 != 0 {
		goto L937
	} else {
		goto L938
	}
L936:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 556, 4))) = int32(8927833)
	goto L939
L937:
	;
	goto L285
L938:
	;
	goto L936
L939:
	;
	v2291 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2285, v14+int32(556))
	mBase = m.M
	v2292 = m.ExcPending
	if v2292 != 0 {
		goto L941
	} else {
		goto L942
	}
L940:
	;
	F__ZN2ib5errorD2Ev(m, v2285)
	mBase = m.M
	v2314 = m.ExcPending
	if v2314 != 0 {
		goto L285
	} else {
		goto L950
	}
L941:
	;
	v2306 = int32(m.ExcTag)
	v2307 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN2ib5errorD2Ev(m, v2285)
	mBase = m.M
	v2311 = m.ExcPending
	if v2311 != 0 {
		goto L285
	} else {
		goto L946
	}
L942:
	;
	v2295 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v2291, v109+int32(12))
	mBase = m.M
	v2296 = m.ExcPending
	if v2296 != 0 {
		goto L941
	} else {
		goto L943
	}
L943:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 556, 4))) = int32(8929880)
	v2301 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2295, v14+int32(556))
	mBase = m.M
	v2302 = m.ExcPending
	if v2302 != 0 {
		goto L941
	} else {
		goto L944
	}
L944:
	;
	v2303 = F__ZN2ib6loggerlsE7dberr_t(m, v2301, v2270)
	mBase = m.M
	v2304 = m.ExcPending
	if v2304 != 0 {
		goto L941
	} else {
		goto L945
	}
L945:
	;
	goto L940
L946:
	;
	goto L947
L947:
	;
	{
		m.ExcTag = uint32(v2306)
		m.ExcVals[0] = uint64(v2307)
		m.ExcPending = 1
	}
	goto L949
L949:
	;
	goto L285
L950:
	;
	v2400 = v2269
	v2401 = v2270
	goto L281
L951:
	;
	v2323 = m.G0
	v2325 = v2323 - int32(16)
	m.G0 = v2325
	v2327 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 8)))
	if v2327 <= int64(0) {
		goto L955
	} else {
		goto L956
	}
L952:
	;
	v2364 = int32(0)
	v2368 = base.AtomicRmwCmpxchg32(m, int32(18741824), v2364, v2364, int32(2147483647))
	goto L965
L954:
	;
	goto L952
L955:
	;
	m.G0 = v2325 + int32(16)
	goto L954
L956:
	;
	v2331 = base.I64_div_u_s(v2327, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2325)), 0, 8))) = v2331
	v2335 = v2331*int64(3294967296) + v2327
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2325)), 8, 4))) = uint32(v2335)
	v2337 = m.G1
	goto L957
L957:
	;
	v2343 = F_clock_nanosleep(m, v2325)
	mBase = m.M
	if v2343 != 0 {
		goto L959
	} else {
		goto L960
	}
L958:
	;
	goto L955
L959:
	;
	v2344 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2344)), 0, 4))) = v2343
	v2348 = int32(-1)
	goto L961
L960:
	;
	v2348 = int32(0)
	goto L961
L961:
	;
	if v2348 != int32(-1) {
		goto L955
	} else {
		goto L962
	}
L962:
	;
	v2351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2337)), 0, 4)))
	if v2351 == int32(27) {
		goto L957
	} else {
		goto L963
	}
L963:
	;
	goto L958
L964:
	;
	goto L284
L965:
	;
	goto L967
L967:
	;
	goto L964
L968:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L969:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v2388 = m.ExcPending
	if v2388 != 0 {
		goto L11
	} else {
		goto L972
	}
L970:
	;
	goto L971
L971:
	;
	v2389 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 1439, 1))) = uint8(v2389)
	v2394 = v393 + int32(1439)
	v2395 = int32(33)
	goto L282
L972:
	;
	goto L971
L973:
	;
	v2400 = v2394
	v2401 = v2395
	goto L281
L974:
	;
	v2412 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2400)), 0, 1))) = uint8(v2412)
	goto L981
L975:
	;
	v2411 = base.AtomicRmwSub32(m, int32(80), int32(27587008), int32(1))
	goto L974
L976:
	;
	F__Z22fts_optimize_add_tableP12dict_table_t(m, v109)
	mBase = m.M
	v2405 = m.ExcPending
	if v2405 != 0 {
		goto L11
	} else {
		goto L979
	}
L977:
	;
	goto L978
L978:
	;
	if v552 == int32(0) {
		goto L974
	} else {
		goto L980
	}
L979:
	;
	goto L975
L980:
	;
	goto L975
L981:
	;
	v2414 = int32(18741824)
	goto L985
L982:
	;
	if v393 != v26 {
		goto L997
	} else {
		goto L998
	}
L984:
	;
	goto L982
L985:
	;
	v2424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v2425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v2426 = int32(1)
	v2430 = v2425 & int32(2147483647)
	if v2430 != v2426 {
		goto L987
	} else {
		goto L988
	}
L986:
	;
	if v2437 != 0 {
		goto L994
	} else {
		goto L995
	}
L987:
	;
	v2433 = v2425 - v2426
	goto L989
L988:
	;
	v2433 = int32(0)
	goto L989
L989:
	;
	if v2430 != int32(2147483647) {
		goto L990
	} else {
		goto L991
	}
L990:
	;
	v2437 = v2433
	goto L992
L991:
	;
	v2437 = int32(0)
	goto L992
L992:
	;
	v2439 = base.AtomicRmwCmpxchg32(m, v2414, int32(0), v2425, v2437)
	if v2439 != v2425 {
		goto L985
	} else {
		goto L993
	}
L993:
	;
	goto L986
L994:
	;
	goto L984
L995:
	;
	v2441 = int32(0)
	if base.B2i32(v2424 == v2441)&base.B2i32(v2441 <= v2425) != 0 {
		goto L994
	} else {
		goto L996
	}
L996:
	;
	F___wasilibc_futex_wake_wasix(m, v2414, v2430)
	mBase = m.M
	goto L994
L997:
	;
	F__ZN5trx_t4freeEv(m, v393)
	mBase = m.M
	v2452 = m.ExcPending
	if v2452 != 0 {
		goto L11
	} else {
		goto L1000
	}
L998:
	;
	goto L999
L999:
	;
	if v692 == int32(0) {
		goto L1001
	} else {
		goto L1002
	}
L1000:
	;
	goto L999
L1001:
	;
	F__ZN10dict_stats5closeEv(m, v14+int32(8))
	mBase = m.M
	v2458 = m.ExcPending
	if v2458 != 0 {
		goto L11
	} else {
		goto L1004
	}
L1002:
	;
	goto L1003
L1003:
	;
	v2459 = int32(0)
	v2461 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v2401, v2459, v2459)
	mBase = m.M
	v2462 = m.ExcPending
	if v2462 != 0 {
		goto L11
	} else {
		goto L1005
	}
L1004:
	;
	goto L1003
L1005:
	;
	v2931 = v2461
	goto L1
L1006:
	;
	F__Z24btr_drop_temporary_tableP5trx_tRK12dict_table_t(m, v26, v109)
	mBase = m.M
	v2874 = m.ExcPending
	if v2874 != 0 {
		goto L11
	} else {
		goto L1170
	}
L1007:
	;
	v2468 = v26 + int32(1756)
	v2469 = v2468
	v2470 = v2464
	goto L1008
L1008:
	;
	v2480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2470)), 16, 4)))
	v2481 = base.B2i32(base.Ui32(v2480) < base.Ui32(v109))
	if base.Ui32(v2480) < base.Ui32(v109) {
		goto L1010
	} else {
		goto L1011
	}
L1009:
	;
	if v2482 == v2468 {
		goto L1006
	} else {
		goto L1017
	}
L1010:
	;
	v2482 = v2469
	goto L1012
L1011:
	;
	v2482 = v2470
	goto L1012
L1012:
	;
	if base.Ui32(v2480) < base.Ui32(v109) {
		goto L1013
	} else {
		goto L1014
	}
L1013:
	;
	v2485 = int32(4)
	goto L1015
L1014:
	;
	v2485 = int32(0)
	goto L1015
L1015:
	;
	v2487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2470+v2485)), 0, 4)))
	if v2487 != 0 {
		v2469 = v2482
		v2470 = v2487
		goto L1008
	} else {
		goto L1016
	}
L1016:
	;
	goto L1009
L1017:
	;
	v2489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2482)), 16, 4)))
	if base.Ui32(v109) < base.Ui32(v2489) {
		goto L1006
	} else {
		goto L1018
	}
L1018:
	;
	v2491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2482)), 4, 4)))
	if v2491 == int32(0) {
		goto L1020
	} else {
		goto L1021
	}
L1019:
	;
	v2531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1752, 4)))
	if v2482 == v2531 {
		goto L1029
	} else {
		goto L1030
	}
L1020:
	;
	v2495 = v2482
	goto L1023
L1021:
	;
	goto L1022
L1022:
	;
	v2512 = v2491
	goto L1026
L1023:
	;
	v2505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2495)), 8, 4)))
	v2506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2505)), 0, 4)))
	if v2495 != v2506 {
		v2495 = v2505
		goto L1023
	} else {
		goto L1025
	}
L1024:
	;
	v2521 = v2505
	goto L1019
L1025:
	;
	goto L1024
L1026:
	;
	v2519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2512)), 0, 4)))
	if v2519 != 0 {
		v2512 = v2519
		goto L1026
	} else {
		goto L1028
	}
L1027:
	;
	v2521 = v2512
	goto L1019
L1028:
	;
	goto L1027
L1029:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1752, 4))) = v2521
	goto L1031
L1030:
	;
	goto L1031
L1031:
	;
	v2534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1760, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1760, 4))) = v2534 - int32(1)
	v2544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2482)), 0, 4)))
	if v2544 != 0 {
		goto L1035
	} else {
		goto L1036
	}
L1032:
	;
	if v2482 == int32(0) {
		goto L1167
	} else {
		goto L1168
	}
L1033:
	;
	v2589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2583)), 0, 4)))
	if v2589 == v2582 {
		goto L1044
	} else {
		goto L1045
	}
L1034:
	;
	v2577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2571)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2573)), 8, 4))) = v2577
	v2582 = v2571
	v2583 = v2577
	v2584 = v2573
	v2588 = int32(0)
	goto L1033
L1035:
	;
	v2545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2482)), 4, 4)))
	if v2545 == int32(0) {
		v2571 = v2482
		v2573 = v2544
		goto L1034
	} else {
		goto L1038
	}
L1036:
	;
	v2559 = v2482
	goto L1037
L1037:
	;
	v2565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2559)), 4, 4)))
	if v2565 != 0 {
		v2571 = v2559
		v2573 = v2565
		goto L1034
	} else {
		goto L1042
	}
L1038:
	;
	v2551 = v2545
	goto L1039
L1039:
	;
	v2556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2551)), 0, 4)))
	if v2556 != 0 {
		v2551 = v2556
		goto L1039
	} else {
		goto L1041
	}
L1040:
	;
	v2559 = v2551
	goto L1037
L1041:
	;
	goto L1040
L1042:
	;
	v2566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2559)), 8, 4)))
	v2582 = v2559
	v2583 = v2566
	v2584 = int32(0)
	v2588 = int32(1)
	goto L1033
L1043:
	;
	v2601 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2582)), 12, 1))))
	if v2482 != v2582 {
		goto L1050
	} else {
		goto L1051
	}
L1044:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2583)), 0, 4))) = v2584
	if v2464 == v2582 {
		goto L1047
	} else {
		goto L1048
	}
L1045:
	;
	goto L1046
L1046:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2583)), 4, 4))) = v2584
	v2597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2582)), 8, 4)))
	v2598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2597)), 0, 4)))
	v2599 = v2464
	v2600 = v2598
	goto L1043
L1047:
	;
	v2599 = v2584
	v2600 = int32(0)
	goto L1043
L1048:
	;
	goto L1049
L1049:
	;
	v2594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2582)), 8, 4)))
	v2595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2594)), 4, 4)))
	v2599 = v2464
	v2600 = v2595
	goto L1043
L1050:
	;
	v2603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2482)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2582)), 8, 4))) = v2603
	v2605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2603)), 0, 4)))
	if v2605 == v2482 {
		goto L1054
	} else {
		goto L1055
	}
L1051:
	;
	v2619 = v2599
	goto L1052
L1052:
	;
	if v2619 == int32(0) {
		goto L1063
	} else {
		goto L1064
	}
L1053:
	;
	v2609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2482)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2582)), 0, 4))) = v2609
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 8, 4))) = v2582
	v2612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2482)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2582)), 4, 4))) = v2612
	if v2612 != 0 {
		goto L1057
	} else {
		goto L1058
	}
L1054:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2603)), 0, 4))) = v2582
	goto L1053
L1055:
	;
	goto L1056
L1056:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2603)), 4, 4))) = v2582
	goto L1053
L1057:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2612)), 8, 4))) = v2582
	goto L1059
L1058:
	;
	goto L1059
L1059:
	;
	v2615 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2482)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2582)), 12, 1))) = uint8(v2615)
	if v2599 == v2482 {
		goto L1060
	} else {
		goto L1061
	}
L1060:
	;
	v2618 = v2582
	goto L1062
L1061:
	;
	v2618 = v2599
	goto L1062
L1062:
	;
	v2619 = v2618
	goto L1052
L1063:
	;
	goto L1032
L1064:
	;
	if v2601&int32(1) == int32(0) {
		goto L1063
	} else {
		goto L1065
	}
L1065:
	;
	if v2588 != 0 {
		goto L1066
	} else {
		goto L1067
	}
L1066:
	;
	v2627 = v2619
	v2630 = v2600
	goto L1069
L1067:
	;
	goto L1068
L1068:
	;
	v2840 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2584)), 12, 1))) = uint8(v2840)
	goto L1063
L1069:
	;
	v2635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2630)), 12, 1))))
	v2636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2630)), 8, 4)))
	v2637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2636)), 0, 4)))
	if v2637 != v2630 {
		goto L1072
	} else {
		goto L1073
	}
L1071:
	;
	v2832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2830)), 8, 4)))
	v2835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2832)), 0, 4)))
	if v2830 == v2835 {
		goto L1163
	} else {
		goto L1164
	}
L1072:
	;
	if v2635&int32(1) == int32(0) {
		goto L1075
	} else {
		goto L1076
	}
L1073:
	;
	goto L1074
L1074:
	;
	if v2635&int32(1) == int32(0) {
		goto L1120
	} else {
		goto L1121
	}
L1075:
	;
	v2643 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2630)), 12, 1))) = uint8(v2643)
	v2645 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2636)), 12, 1))) = uint8(v2645)
	v2647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2630)), 8, 4)))
	v2648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2647)), 4, 4)))
	v2649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2648)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2647)), 4, 4))) = v2649
	if v2649 != 0 {
		goto L1078
	} else {
		goto L1079
	}
L1076:
	;
	v2664 = v2627
	v2667 = v2630
	goto L1077
L1077:
	;
	v2669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2667)), 0, 4)))
	if v2669 != 0 {
		goto L1092
	} else {
		goto L1093
	}
L1078:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2649)), 8, 4))) = v2647
	goto L1080
L1079:
	;
	goto L1080
L1080:
	;
	v2652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2647)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2648)), 8, 4))) = v2652
	v2654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2652)), 0, 4)))
	if v2654 == v2647 {
		goto L1082
	} else {
		goto L1083
	}
L1081:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2648)), 0, 4))) = v2647
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2647)), 8, 4))) = v2648
	v2660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2630)), 0, 4)))
	if v2627 == v2660 {
		goto L1085
	} else {
		goto L1086
	}
L1082:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2652)), 0, 4))) = v2648
	goto L1081
L1083:
	;
	goto L1084
L1084:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2652)), 4, 4))) = v2648
	goto L1081
L1085:
	;
	v2662 = v2630
	goto L1087
L1086:
	;
	v2662 = v2627
	goto L1087
L1087:
	;
	v2663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2660)), 4, 4)))
	v2664 = v2662
	v2667 = v2663
	goto L1077
L1088:
	;
	v2711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 8, 4)))
	v2712 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2711)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 12, 1))) = uint8(v2712)
	v2714 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2711)), 12, 1))) = uint8(v2714)
	v2716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2716)), 12, 1))) = uint8(v2714)
	v2719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 8, 4)))
	v2720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2719)), 4, 4)))
	v2721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2720)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2719)), 4, 4))) = v2721
	if v2721 != 0 {
		goto L1113
	} else {
		goto L1114
	}
L1089:
	;
	v2692 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2669)), 12, 1))) = uint8(v2692)
	v2694 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2667)), 12, 1))) = uint8(v2694)
	v2696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2667)), 0, 4)))
	v2697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2696)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2667)), 0, 4))) = v2697
	if v2697 != 0 {
		goto L1106
	} else {
		goto L1107
	}
L1090:
	;
	v2688 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2687)), 12, 1))))
	if v2688 == int32(1) {
		goto L1089
	} else {
		goto L1105
	}
L1091:
	;
	v2684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2667)), 4, 4)))
	if v2684 == int32(0) {
		goto L1089
	} else {
		goto L1104
	}
L1092:
	;
	v2670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2669)), 12, 1))))
	if v2670 != int32(1) {
		goto L1091
	} else {
		goto L1095
	}
L1093:
	;
	goto L1094
L1094:
	;
	v2673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2667)), 4, 4)))
	if v2673 != 0 {
		goto L1096
	} else {
		goto L1097
	}
L1095:
	;
	goto L1094
L1096:
	;
	v2674 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2673)), 12, 1))))
	if v2674 != int32(1) {
		v2687 = v2673
		goto L1090
	} else {
		goto L1099
	}
L1097:
	;
	goto L1098
L1098:
	;
	v2677 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2667)), 12, 1))) = uint8(v2677)
	v2679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2667)), 8, 4)))
	if v2664 != v2679 {
		goto L1100
	} else {
		goto L1101
	}
L1099:
	;
	goto L1098
L1100:
	;
	v2681 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2679)), 12, 1))))
	if v2681 != 0 {
		v2827 = v2664
		v2830 = v2679
		goto L1071
	} else {
		goto L1103
	}
L1101:
	;
	goto L1102
L1102:
	;
	v2682 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2679)), 12, 1))) = uint8(v2682)
	goto L1032
L1103:
	;
	goto L1102
L1104:
	;
	v2687 = v2684
	goto L1090
L1105:
	;
	v2710 = v2667
	goto L1088
L1106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2697)), 8, 4))) = v2667
	goto L1108
L1107:
	;
	goto L1108
L1108:
	;
	v2700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2667)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2696)), 8, 4))) = v2700
	v2702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2700)), 0, 4)))
	if v2702 == v2667 {
		goto L1110
	} else {
		goto L1111
	}
L1109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2696)), 4, 4))) = v2667
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2667)), 8, 4))) = v2696
	v2710 = v2696
	goto L1088
L1110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2700)), 0, 4))) = v2696
	goto L1109
L1111:
	;
	goto L1112
L1112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2700)), 4, 4))) = v2696
	goto L1109
L1113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2721)), 8, 4))) = v2719
	goto L1115
L1114:
	;
	goto L1115
L1115:
	;
	v2724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2719)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2720)), 8, 4))) = v2724
	v2726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2724)), 0, 4)))
	if v2726 == v2719 {
		goto L1117
	} else {
		goto L1118
	}
L1116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2720)), 0, 4))) = v2719
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2719)), 8, 4))) = v2720
	goto L1032
L1117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2724)), 0, 4))) = v2720
	goto L1116
L1118:
	;
	goto L1119
L1119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2724)), 4, 4))) = v2720
	goto L1116
L1120:
	;
	v2736 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2630)), 12, 1))) = uint8(v2736)
	v2738 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2636)), 12, 1))) = uint8(v2738)
	v2740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2630)), 8, 4)))
	v2741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2740)), 0, 4)))
	v2742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2741)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2740)), 0, 4))) = v2742
	if v2742 != 0 {
		goto L1123
	} else {
		goto L1124
	}
L1121:
	;
	v2757 = v2627
	v2760 = v2630
	goto L1122
L1122:
	;
	v2762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2760)), 0, 4)))
	if v2762 == int32(0) {
		goto L1134
	} else {
		goto L1135
	}
L1123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2742)), 8, 4))) = v2740
	goto L1125
L1124:
	;
	goto L1125
L1125:
	;
	v2745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2740)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2741)), 8, 4))) = v2745
	v2747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2745)), 0, 4)))
	if v2747 == v2740 {
		goto L1127
	} else {
		goto L1128
	}
L1126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2741)), 4, 4))) = v2740
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2740)), 8, 4))) = v2741
	v2753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2630)), 4, 4)))
	if v2627 == v2753 {
		goto L1130
	} else {
		goto L1131
	}
L1127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2745)), 0, 4))) = v2741
	goto L1126
L1128:
	;
	goto L1129
L1129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2745)), 4, 4))) = v2741
	goto L1126
L1130:
	;
	v2755 = v2630
	goto L1132
L1131:
	;
	v2755 = v2627
	goto L1132
L1132:
	;
	v2756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2753)), 0, 4)))
	v2757 = v2755
	v2760 = v2756
	goto L1122
L1133:
	;
	v2806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2805)), 8, 4)))
	v2807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2806)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2805)), 12, 1))) = uint8(v2807)
	v2809 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2806)), 12, 1))) = uint8(v2809)
	v2811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2805)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2811)), 12, 1))) = uint8(v2809)
	v2814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2805)), 8, 4)))
	v2815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2814)), 0, 4)))
	v2816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2815)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2814)), 0, 4))) = v2816
	if v2816 != 0 {
		goto L1156
	} else {
		goto L1157
	}
L1134:
	;
	v2768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2760)), 4, 4)))
	if v2768 != 0 {
		goto L1138
	} else {
		goto L1139
	}
L1135:
	;
	v2765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2762)), 12, 1))))
	if v2765 == int32(1) {
		goto L1134
	} else {
		goto L1136
	}
L1136:
	;
	v2805 = v2760
	goto L1133
L1137:
	;
	if v2762 != 0 {
		goto L1143
	} else {
		goto L1144
	}
L1138:
	;
	v2769 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2768)), 12, 1))))
	if v2769 != int32(1) {
		goto L1137
	} else {
		goto L1141
	}
L1139:
	;
	goto L1140
L1140:
	;
	v2772 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2760)), 12, 1))) = uint8(v2772)
	v2774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2760)), 8, 4)))
	v2775 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2774)), 12, 1))))
	if base.B2i32(v2775 == int32(1))&base.B2i32(v2757 != v2774) != 0 {
		v2827 = v2757
		v2830 = v2774
		goto L1071
	} else {
		goto L1142
	}
L1141:
	;
	goto L1140
L1142:
	;
	v2780 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2774)), 12, 1))) = uint8(v2780)
	goto L1032
L1143:
	;
	v2782 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2762)), 12, 1))))
	if v2782 != int32(1) {
		goto L1146
	} else {
		goto L1147
	}
L1144:
	;
	v2786 = v2768
	goto L1145
L1145:
	;
	v2787 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2786)), 12, 1))) = uint8(v2787)
	v2789 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2760)), 12, 1))) = uint8(v2789)
	v2791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2760)), 4, 4)))
	v2792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2791)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2760)), 4, 4))) = v2792
	if v2792 != 0 {
		goto L1149
	} else {
		goto L1150
	}
L1146:
	;
	v2805 = v2760
	goto L1133
L1147:
	;
	goto L1148
L1148:
	;
	v2785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2760)), 4, 4)))
	v2786 = v2785
	goto L1145
L1149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2792)), 8, 4))) = v2760
	goto L1151
L1150:
	;
	goto L1151
L1151:
	;
	v2795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2760)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2791)), 8, 4))) = v2795
	v2797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2795)), 0, 4)))
	if v2797 == v2760 {
		goto L1153
	} else {
		goto L1154
	}
L1152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2791)), 0, 4))) = v2760
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2760)), 8, 4))) = v2791
	v2805 = v2791
	goto L1133
L1153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2795)), 0, 4))) = v2791
	goto L1152
L1154:
	;
	goto L1155
L1155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2795)), 4, 4))) = v2791
	goto L1152
L1156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2816)), 8, 4))) = v2814
	goto L1158
L1157:
	;
	goto L1158
L1158:
	;
	v2819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2814)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2815)), 8, 4))) = v2819
	v2821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2819)), 0, 4)))
	if v2821 == v2814 {
		goto L1160
	} else {
		goto L1161
	}
L1159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2815)), 4, 4))) = v2814
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2814)), 8, 4))) = v2815
	goto L1032
L1160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2819)), 0, 4))) = v2815
	goto L1159
L1161:
	;
	goto L1162
L1162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2819)), 4, 4))) = v2815
	goto L1159
L1163:
	;
	v2837 = int32(4)
	goto L1165
L1164:
	;
	v2837 = int32(0)
	goto L1165
L1165:
	;
	v2839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2832+v2837)), 0, 4)))
	v2627 = v2827
	v2630 = v2839
	goto L1069
L1166:
	;
	goto L1006
L1167:
	;
	F_dlfree(m, v2482)
	mBase = m.M
	goto L1166
L1168:
	;
	v2853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2853 == int32(0) {
		goto L1167
	} else {
		goto L1169
	}
L1169:
	;
	v2857 = F_malloc_usable_size(m, v2482)
	mBase = m.M
	v2860 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2857))
	goto L1167
L1170:
	;
	goto L1171
L1171:
	;
	v2877 = int32(0)
	v2881 = base.AtomicRmwCmpxchg32(m, int32(18741824), v2877, v2877, int32(2147483647))
	goto L1175
L1172:
	;
	if v2881 != 0 {
		goto L1178
	} else {
		goto L1179
	}
L1174:
	;
	goto L1172
L1175:
	;
	goto L1177
L1177:
	;
	goto L1174
L1178:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v2887 = m.ExcPending
	if v2887 != 0 {
		goto L11
	} else {
		goto L1181
	}
L1179:
	;
	goto L1180
L1180:
	;
	v2888 = int32(0)
	F__ZN10dict_sys_t6removeEP12dict_table_tbb(m, v109, v2888, v2888)
	mBase = m.M
	v2892 = m.ExcPending
	if v2892 != 0 {
		goto L11
	} else {
		goto L1182
	}
L1181:
	;
	goto L1180
L1182:
	;
	goto L1183
L1183:
	;
	v2893 = int32(18741824)
	goto L1187
L1186:
	;
	v2931 = v2888
	goto L1
L1187:
	;
	v2903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v2904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v2905 = int32(1)
	v2909 = v2904 & int32(2147483647)
	if v2909 != v2905 {
		goto L1189
	} else {
		goto L1190
	}
L1188:
	;
	if v2916 != 0 {
		goto L1196
	} else {
		goto L1197
	}
L1189:
	;
	v2912 = v2904 - v2905
	goto L1191
L1190:
	;
	v2912 = int32(0)
	goto L1191
L1191:
	;
	if v2909 != int32(2147483647) {
		goto L1192
	} else {
		goto L1193
	}
L1192:
	;
	v2916 = v2912
	goto L1194
L1193:
	;
	v2916 = int32(0)
	goto L1194
L1194:
	;
	v2918 = base.AtomicRmwCmpxchg32(m, v2893, int32(0), v2904, v2916)
	if v2918 != v2904 {
		goto L1187
	} else {
		goto L1195
	}
L1195:
	;
	goto L1188
L1196:
	;
	goto L1186
L1197:
	;
	v2920 = int32(0)
	if base.B2i32(v2903 == v2920)&base.B2i32(v2920 <= v2904) != 0 {
		goto L1196
	} else {
		goto L1198
	}
L1198:
	;
	F___wasilibc_futex_wake_wasix(m, v2893, v2909)
	mBase = m.M
	goto L1196
}
func F__ZN11ha_innobase15index_next_sameEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1616, 4)))
	v7 = F__ZN11ha_innobase13general_fetchEPhjj(m, l0, l1, int32(1), v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN11ha_innobase21multi_range_read_infoEjjjjPjS0_P13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int64
	_ = v14
	var v17 int32
	_ = v17
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4))) = l0
	v14 = F__ZN10DsMrr_impl10dsmrr_infoEjjjjPjS0_P13Cost_estimate(m, l0+int32(1240), l1, l2, l3, l5, l6, l7)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int64(0)
	} else {
		return v14
	}
}
func F__ZN11ha_innobase4infoEj(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN11ha_innobase8info_lowEjb(m, l0, l1, int32(0))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZN11ha_innobase6createEPKcP5TABLEP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621233, 0, 1))))
	v7 = int32(0)
	v10 = F__ZN11ha_innobase6createEPKcP5TABLEP14HA_CREATE_INFObP5trx_t(m, l0, l1, l2, l3, base.B2i32(v6 != v7), v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F__ZN11ha_innobase7rnd_endEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = int32(64)
	v4 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1621, 1))) = uint8(v4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 1))) = uint8(v4)
	F__ZN10DsMrr_impl11dsmrr_closeEv(m, l0+int32(1240))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
func F__ZN11ha_sequence10rebind_psiEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
	m.T0[v4].(func(*base.Module, int32))(m, v2)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		return
	}
}
func F__ZN11ha_sequence11engine_nameEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 112, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4<<(uint(int32(2))%32))), 27460256, 4)))
	return v7
}
func F__ZN11ha_sequence16check_and_repairEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 764, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, v3, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN11ha_sequence5checkEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int64
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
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
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v138 int64
	_ = v138
	var v139 int64
	_ = v139
	var v174 int32
	_ = v174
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
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 716, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32, int32) int32)(m, v15, l1, l2)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v189
L2:
	;
	return int32(0)
L3:
	;
	if v18 != 0 {
		v189 = v18
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 700, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int64)(m, v22)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	if v25&int64(8192) != int64(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 164, 4)))
	if v109 != 0 {
		goto L34
	} else {
		goto L35
	}
L7:
	;
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 192, 8)))
	if base.Ui64(int64(2)) <= base.Ui64(v32) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v50 = int32(-2)
	v52 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v27, int32(1))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L2
	} else {
		goto L16
	}
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 868, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(1), int32(4217), v39)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L2
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	if v32 != int64(0) {
		goto L6
	} else {
		goto L14
	}
L13:
	;
	goto L6
L14:
	;
	v45 = int32(0)
	F_my_error(m, int32(4216), v45, v45)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L2
	} else {
		goto L15
	}
L15:
	;
	v189 = int32(-3)
	goto L1
L16:
	;
	if v52 != 0 {
		v189 = v50
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 36, 4)))
	v57 = F__ZN7handler11ha_rnd_nextEPh(m, v54, v56)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	if v57 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v60 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 352, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 404, 4))) = v60
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 644, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, v59)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L2
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 36, 4)))
	v84 = F__ZN7handler11ha_rnd_nextEPh(m, v59, v83)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L2
	} else {
		goto L28
	}
L22:
	;
	if v57 == int32(137) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v71 = int32(0)
	F_my_error(m, int32(4216), v71, v71)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L2
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 40, 4)))
	m.T0[v79].(func(*base.Module, int32, int32, int32))(m, v76, v57, int32(0))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L2
	} else {
		goto L27
	}
L26:
	;
	v189 = int32(-3)
	goto L1
L27:
	;
	v189 = v50
	goto L1
L28:
	;
	if v84 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 868, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(1), int32(4217), v92)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L2
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v96 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 352, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 404, 4))) = v96
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 644, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v95)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L2
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	goto L6
L34:
	;
	v119 = v108
	goto L36
L35:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v112 = F__ZN8SEQUENCE18read_stored_valuesEP5TABLE(m, v108, v111)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L2
	} else {
		goto L37
	}
L36:
	;
	v120 = int32(0)
	v122 = F__ZN19sequence_definition16check_and_adjustEP3THDbb(m, v119, l1, v120, v120)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L2
	} else {
		goto L39
	}
L37:
	;
	if v112 != 0 {
		v189 = int32(-2)
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 164, 4))) = int32(3)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	v119 = v117
	goto L36
L39:
	;
	if v122 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 40, 4)))
	m.T0[v127].(func(*base.Module, int32, int32, int32))(m, l0, int32(195), int32(0))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L2
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 160, 1))))
	if v132 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v189 = int32(-3)
	goto L1
L44:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 12, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 336, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 344, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v179
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(4084), v176, v13)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L2
	} else {
		goto L62
	}
L45:
	;
	v133 = int32(0)
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 128, 1))))
	if v134 != 0 {
		v189 = v133
		goto L1
	} else {
		goto L46
	}
L46:
	;
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 16, 8)))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 140, 1))))
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 8)))
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 152, 8)))
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 144, 8)))
	if v139 <= int64(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	if base.Ui64(v138) <= base.Ui64(v137-int64(1)) {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	if base.Ui64(v135+int64(1)) <= base.Ui64(v138) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	if v136&int32(1) != 0 {
		v189 = v133
		goto L1
	} else {
		goto L50
	}
L50:
	;
	goto L47
L51:
	;
	if v139 <= int64(0) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	if int64(0) < v139 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	if v136&int32(1) != 0 {
		v189 = v133
		goto L1
	} else {
		goto L54
	}
L54:
	;
	goto L51
L55:
	;
	if int64(0) < v139 {
		goto L44
	} else {
		goto L59
	}
L56:
	;
	if v135 < v138 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	if v136&int32(1) == int32(0) {
		v189 = v133
		goto L1
	} else {
		goto L58
	}
L58:
	;
	goto L55
L59:
	;
	if v138 < v137 {
		goto L44
	} else {
		goto L60
	}
L60:
	;
	if v136&int32(1) == int32(0) {
		v189 = v133
		goto L1
	} else {
		goto L61
	}
L61:
	;
	goto L44
L62:
	;
	v189 = int32(0)
	goto L1
}
func F__ZN11ha_sequence5closeEv(m *base.Module, l0 int32) int32 {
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 228, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN11ha_sequenceD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16071944)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
		m.T0[v6].(func(*base.Module, int32))(m, v4)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
