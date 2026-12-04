package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL23binlog_recover_hash_keyPKvPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v7 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4 + v5 + v7
	return l0 + v7
}
func F__ZL23field_conv_incompatibleP5FieldS0_(m *base.Module, l0 int32, l1 int32) int32 {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 28, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZL23fix_qcache_min_res_unitP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	v4 = int32(18547168)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18547168, 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407692, 0, 4)))
	if base.Ui32(v6) < base.Ui32(v10) {
		v16 = (v10 + int32(7)) & int32(-8)
	} else {
		v16 = v6
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407696, 0, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18547168, 0, 4))) = v16
	return int32(0)
}
func F__ZL23handle_instant_metadataP12dict_table_tRK10row_import(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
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
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int64
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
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
	var v217 int32
	_ = v217
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v260 int32
	_ = v260
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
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
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v381 int64
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v437 int32
	_ = v437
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
	var v454 int32
	_ = v454
	var v455 int64
	_ = v455
	var v458 int64
	_ = v458
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v471 int64
	_ = v471
	var v473 int32
	_ = v473
	var v474 int64
	_ = v474
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v494 int32
	_ = v494
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v630 int32
	_ = v630
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v701 int32
	_ = v701
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v716 int32
	_ = v716
	var v729 int32
	_ = v729
	var v736 int32
	_ = v736
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v751 int32
	_ = v751
	var v763 int32
	_ = v763
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v779, v779__h uint64
	_, _ = v779, v779__h
	var v788 int32
	_ = v788
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v821 int32
	_ = v821
	var v831, v831__h uint64
	_, _ = v831, v831__h
	var v835 int32
	_ = v835
	var v838, v838__h uint64
	_, _ = v838, v838__h
	var v843 int32
	_ = v843
	var v850 int32
	_ = v850
	var v852 int32
	_ = v852
	var v874 int32
	_ = v874
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v894 int32
	_ = v894
	var v897 int32
	_ = v897
	var v901 int32
	_ = v901
	var v905 int32
	_ = v905
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v923 int32
	_ = v923
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v946 int32
	_ = v946
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v968 int32
	_ = v968
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v987 int32
	_ = v987
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1021 int32
	_ = v1021
	var v1025 int32
	_ = v1025
	var v1033 int32
	_ = v1033
	var v1053 int32
	_ = v1053
	var v1057 int32
	_ = v1057
	var v1062 int32
	_ = v1062
	var v1067 int32
	_ = v1067
	var v1104 int32
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1106 int32
	_ = v1106
	var v1129 int32
	_ = v1129
	var v1130 int64
	_ = v1130
	var v1136 int32
	_ = v1136
	var v1140 int32
	_ = v1140
	var v1143 int64
	_ = v1143
	var v1150 int32
	_ = v1150
	var v1151 int32
	_ = v1151
	var v1154 int32
	_ = v1154
	var v1157 int32
	_ = v1157
	var v1162 int32
	_ = v1162
	var v1180 int32
	_ = v1180
	var v1184 int32
	_ = v1184
	var v1187 int64
	_ = v1187
	var v1191 int32
	_ = v1191
	var v1196 int32
	_ = v1196
	var v1234 int32
	_ = v1234
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1260 int32
	_ = v1260
	var v1264 int32
	_ = v1264
	var v1267 int32
	_ = v1267
	var v1271 int32
	_ = v1271
	var v1278 int32
	_ = v1278
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1285 int32
	_ = v1285
	var v1297 int32
	_ = v1297
	var v1309 int64
	_ = v1309
	var v1314 int32
	_ = v1314
	var v1315 int32
	_ = v1315
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1360 int32
	_ = v1360
	var v1361 int32
	_ = v1361
	var v1364 int32
	_ = v1364
	var v1368 int32
	_ = v1368
	var v1371 int32
	_ = v1371
	var v1372 int32
	_ = v1372
	var v1375 int32
	_ = v1375
	var v1376 int32
	_ = v1376
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1387 int32
	_ = v1387
	var v1390 int32
	_ = v1390
	var v1393 int32
	_ = v1393
	var v1394 int32
	_ = v1394
	var v1399 int32
	_ = v1399
	var v1403 int32
	_ = v1403
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1413 int32
	_ = v1413
	var v1416 int32
	_ = v1416
	var v1417 int32
	_ = v1417
	var v1418 int32
	_ = v1418
	var v1419 int32
	_ = v1419
	var v1423 int32
	_ = v1423
	var v1424 int64
	_ = v1424
	var v1426 int32
	_ = v1426
	var v1427 int64
	_ = v1427
	var v1429 int32
	_ = v1429
	var v1431 int32
	_ = v1431
	var v1434 int32
	_ = v1434
	var v1438 int64
	_ = v1438
	var v1439 int64
	_ = v1439
	var v1445 int32
	_ = v1445
	var v1446 int32
	_ = v1446
	var v1447 int32
	_ = v1447
	var v1448 int32
	_ = v1448
	var v1449 int32
	_ = v1449
	var v1452 int32
	_ = v1452
	var v1459 int32
	_ = v1459
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1464 int32
	_ = v1464
	var v1465 int32
	_ = v1465
	var v1466 int32
	_ = v1466
	var v1467 int32
	_ = v1467
	var v1471 int32
	_ = v1471
	var v1474 int32
	_ = v1474
	var v1484 int32
	_ = v1484
	var v1508 int32
	_ = v1508
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1520 int32
	_ = v1520
	var v1521 int32
	_ = v1521
	var v1522 int32
	_ = v1522
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1531 int32
	_ = v1531
	var v1532 int32
	_ = v1532
	var v1534 int32
	_ = v1534
	var v1535 int64
	_ = v1535
	var v1539 int32
	_ = v1539
	var v1542 int32
	_ = v1542
	var v1546 int32
	_ = v1546
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1558 int32
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1560 int32
	_ = v1560
	var v1563 int32
	_ = v1563
	var v1564 int32
	_ = v1564
	var v1569 int32
	_ = v1569
	var v1570 int32
	_ = v1570
	var v1572 int32
	_ = v1572
	var v1573 int64
	_ = v1573
	var v1577 int32
	_ = v1577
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
	var v1596 int32
	_ = v1596
	var v1597 int32
	_ = v1597
	var v1600 int32
	_ = v1600
	var v1601 int32
	_ = v1601
	var v1602 int64
	_ = v1602
	var v1608 int32
	_ = v1608
	var v1616 int32
	_ = v1616
	var v1618 int32
	_ = v1618
	var v1621 int32
	_ = v1621
	var v1624 int32
	_ = v1624
	var v1626 int32
	_ = v1626
	var v1627 int32
	_ = v1627
	var v1628 int32
	_ = v1628
	var v1631 int32
	_ = v1631
	var v1632 int32
	_ = v1632
	var v1633 int64
	_ = v1633
	var v1639 int32
	_ = v1639
	var v1643 int32
	_ = v1643
	var v1646 int64
	_ = v1646
	var v1652 int32
	_ = v1652
	var v1655 int32
	_ = v1655
	var v1660 int32
	_ = v1660
	var v1663 int32
	_ = v1663
	var v1665 int32
	_ = v1665
	var v1666 int32
	_ = v1666
	var v1670 int32
	_ = v1670
	var v1671 int32
	_ = v1671
	var v1672 int64
	_ = v1672
	var v1678 int32
	_ = v1678
	var v1682 int32
	_ = v1682
	var v1685 int64
	_ = v1685
	var v1691 int32
	_ = v1691
	var v1694 int32
	_ = v1694
	var v1699 int32
	_ = v1699
	var v1704 int32
	_ = v1704
	var v1705 int32
	_ = v1705
	var v1709 int32
	_ = v1709
	var v1710 int32
	_ = v1710
	var v1711 int64
	_ = v1711
	var v1717 int32
	_ = v1717
	var v1721 int32
	_ = v1721
	var v1724 int64
	_ = v1724
	var v1730 int32
	_ = v1730
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1748 int32
	_ = v1748
	var v1749 int32
	_ = v1749
	var v1750 int64
	_ = v1750
	var v1753 int32
	_ = v1753
	var v1755 int32
	_ = v1755
	var v1756 int32
	_ = v1756
	var v1759 int32
	_ = v1759
	var v1760 int32
	_ = v1760
	var v1764 int32
	_ = v1764
	var v1770 int32
	_ = v1770
	var v1774 int32
	_ = v1774
	var v1797 int32
	_ = v1797
	var v1798 int32
	_ = v1798
	var v1800 int32
	_ = v1800
	var v1827 int32
	_ = v1827
	var v1828 int32
	_ = v1828
	var v1831 int32
	_ = v1831
	var v1833 int32
	_ = v1833
	var v1836 int32
	_ = v1836
	var v1839 int32
	_ = v1839
	var v1841 int32
	_ = v1841
	var v1842 int32
	_ = v1842
	var v1843 int32
	_ = v1843
	var v1846 int32
	_ = v1846
	var v1850 int32
	_ = v1850
	var v1853 int32
	_ = v1853
	var v1854 int32
	_ = v1854
	var v1857 int32
	_ = v1857
	var v1859 int32
	_ = v1859
	var v1862 int32
	_ = v1862
	var v1865 int32
	_ = v1865
	var v1867 int32
	_ = v1867
	var v1868 int32
	_ = v1868
	var v1869 int32
	_ = v1869
	var v1872 int32
	_ = v1872
	var v1876 int32
	_ = v1876
	var v1880 int32
	_ = v1880
	var v1883 int64
	_ = v1883
	var v1888 int32
	_ = v1888
	var v1892 int32
	_ = v1892
	var v1895 int64
	_ = v1895
	var v1899 int32
	_ = v1899
	var v1900 int32
	_ = v1900
	var v1903 int32
	_ = v1903
	var v1908 int32
	_ = v1908
	var v1913 int32
	_ = v1913
	var v1914 int32
	_ = v1914
	var v1918 int32
	_ = v1918
	var v1922 int32
	_ = v1922
	var v1926 int32
	_ = v1926
	var v1929 int64
	_ = v1929
	var v1931 int32
	_ = v1931
	var v1934 int32
	_ = v1934
	var v1935 int32
	_ = v1935
	var v1939 int32
	_ = v1939
	var v1945 int32
	_ = v1945
	var v1948 int32
	_ = v1948
	var v1949 int32
	_ = v1949
	var v1962 int32
	_ = v1962
	var v1963 int32
	_ = v1963
	var v1967 int32
	_ = v1967
	var v1972 int32
	_ = v1972
	var v1974 int32
	_ = v1974
	var v1981 int32
	_ = v1981
	var v1986 int32
	_ = v1986
	var v1988 int32
	_ = v1988
	var v1995 int32
	_ = v1995
	var v2008 int32
	_ = v2008
	var v2009 int32
	_ = v2009
	var v2013 int32
	_ = v2013
	var v2014 int32
	_ = v2014
	var v2015 int64
	_ = v2015
	var v2021 int32
	_ = v2021
	var v2025 int32
	_ = v2025
	var v2028 int64
	_ = v2028
	var v2034 int32
	_ = v2034
	var v2047 int32
	_ = v2047
	var v2053 int32
	_ = v2053
	var v2054 int64
	_ = v2054
	var v2058 int32
	_ = v2058
	var v2059 int32
	_ = v2059
	var v2062 int32
	_ = v2062
	var v2063 int32
	_ = v2063
	var v2064 int32
	_ = v2064
	var v2065 int32
	_ = v2065
	var v2066 int32
	_ = v2066
	var v2072 int32
	_ = v2072
	var v2077 int32
	_ = v2077
	var v2081 int32
	_ = v2081
	var v2084 int64
	_ = v2084
	var v2089 int32
	_ = v2089
	var v2090 int32
	_ = v2090
	var v2103 int32
	_ = v2103
	var v2104 int32
	_ = v2104
	var v2112 int32
	_ = v2112
	var v2116 int32
	_ = v2116
	var v2119 int64
	_ = v2119
	var v2123 int32
	_ = v2123
	var v2124 int32
	_ = v2124
	var v2137 int32
	_ = v2137
	var v2143 int32
	_ = v2143
	var v2146 int32
	_ = v2146
	var v2147 int32
	_ = v2147
	var v2148 int32
	_ = v2148
	var v2149 int32
	_ = v2149
	var v2155 int32
	_ = v2155
	var v2158 int32
	_ = v2158
	var v2159 int32
	_ = v2159
	var v2172 int32
	_ = v2172
	var v2181 int32
	_ = v2181
	var v2185 int32
	_ = v2185
	var v2188 int64
	_ = v2188
	var v2192 int32
	_ = v2192
	var v2193 int32
	_ = v2193
	v3 = int32(0)
	v23 = m.G0
	v25 = v23 - int32(208)
	m.G0 = v25
	F__Z31dict_get_and_save_data_dir_pathP12dict_table_t(m, l0)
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
	goto L7
L3:
	;
	m.G0 = v2193 + int32(208)
	return v2192
L4:
	;
	if v2172 == int32(0) {
		goto L490
	} else {
		goto L491
	}
L5:
	;
	v2143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2124)), 192, 1))))
	if v2143 != int32(1) {
		v2158 = v2123
		v2159 = v2124
		v2172 = v2137
		goto L4
	} else {
		goto L483
	}
L6:
	;
	if v2104 == int32(0) {
		goto L480
	} else {
		goto L481
	}
L7:
	;
	goto L10
L8:
	;
	v2089 = v1988
	v2090 = v25
	v2103 = v49
	v2104 = v83
	goto L6
L9:
	;
	v2053 = int32(m.ExcTag)
	v2054 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v2034
	v2058 = v2034 + int32(188)
	v2059 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2058)), 4, 1))))
	if v2059 == int32(1) {
		goto L467
	} else {
		goto L468
	}
L10:
	;
	goto L20
L11:
	;
	goto L8
L12:
	;
	v2014 = int32(m.ExcTag)
	v2015 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1995
	if v2013 != 0 {
		goto L460
	} else {
		goto L461
	}
L13:
	;
	v1972 = m.G0
	v1974 = v1972 - int32(16)
	m.G0 = v1974
	if v103&int32(24576) != 0 {
		goto L455
	} else {
		goto L456
	}
L14:
	;
	if v1967 != 0 {
		v2089 = v1948
		v2090 = v1949
		v2103 = v1962
		v2104 = v1963
		goto L6
	} else {
		goto L453
	}
L15:
	;
	if v1903 != 0 {
		goto L439
	} else {
		goto L440
	}
L16:
	;
	if v1859 != 0 {
		goto L428
	} else {
		goto L429
	}
L17:
	;
	F__ZN6detail10scope_exitIZL23handle_instant_metadataP12dict_table_tRK10row_importE3_x24_3ED2Ev(m, v1828+int32(164))
	mBase = m.M
	v1850 = m.ExcPending
	if v1850 != 0 {
		v1995 = v1828
		v2008 = v1841
		v2009 = v1842
		v2013 = v1846
		goto L12
	} else {
		goto L427
	}
L18:
	;
	v1827 = int32(37)
	v1828 = v25
	v1831 = v301
	v1833 = v346
	v1836 = v300
	v1839 = v326
	v1841 = v49
	v1842 = v83
	v1843 = v345
	v1846 = v84
	goto L17
L19:
	;
	v1797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16, 4)))
	v1798 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1797)), 48, 2))))
	v1800 = v1798 | int32(2048)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1797)), 48, 2))) = uint16(v1800)
	goto L18
L20:
	;
	goto L23
L21:
	;
	F__ZN2ib5errorD2Ev(m, v1552)
	mBase = m.M
	v1774 = m.ExcPending
	if v1774 != 0 {
		v1995 = v25
		v2008 = v49
		v2009 = v83
		v2013 = v84
		goto L12
	} else {
		goto L426
	}
L22:
	;
	v1749 = int32(m.ExcTag)
	v1750 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1730
	v1753 = m.G0
	v1755 = v1730 + int32(176)
	v1756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1755)), 4, 1))))
	if v1756 != int32(1) {
		goto L418
	} else {
		goto L419
	}
L23:
	;
	goto L26
L24:
	;
	goto L21
L25:
	;
	v1710 = int32(m.ExcTag)
	v1711 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1691
	if v1694 != 0 {
		goto L411
	} else {
		goto L412
	}
L26:
	;
	goto L29
L27:
	;
	goto L24
L28:
	;
	v1671 = int32(m.ExcTag)
	v1672 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1652
	if v1663 == int32(0) {
		goto L408
	} else {
		goto L409
	}
L29:
	;
	goto L32
L30:
	;
	goto L27
L31:
	;
	v1632 = int32(m.ExcTag)
	v1633 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v25
	if v1618 != 0 {
		goto L400
	} else {
		goto L401
	}
L32:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
	if v31&int32(64) != 0 {
		goto L43
	} else {
		goto L44
	}
L33:
	;
	goto L30
L34:
	;
	v1601 = int32(m.ExcTag)
	v1602 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v25
	F__ZN6detail10scope_exitIZL23handle_instant_metadataP12dict_table_tRK10row_importE3_x24_3ED2Ev(m, v25+int32(164))
	mBase = m.M
	v1608 = m.ExcPending
	if v1608 != 0 {
		v1616 = v1585
		v1618 = v1587
		v1621 = v1590
		v1624 = v1593
		v1626 = v1595
		v1627 = v1596
		v1628 = v1597
		v1631 = v1600
		goto L31
	} else {
		goto L399
	}
L35:
	;
	v1546 = v25 + int32(24)
	base.MemoryFill(m, v1546, int32(0), int32(140))
	v1552 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1546)
	mBase = m.M
	v1553 = m.ExcPending
	if v1553 != 0 {
		v1585 = v301
		v1587 = v346
		v1590 = v300
		v1593 = v326
		v1595 = v49
		v1596 = v83
		v1597 = v345
		v1600 = v84
		goto L34
	} else {
		goto L391
	}
L36:
	;
	v1508 = v25 + int32(24)
	base.MemoryFill(m, v1508, int32(0), int32(140))
	v1514 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1508)
	mBase = m.M
	v1515 = m.ExcPending
	if v1515 != 0 {
		v1585 = v301
		v1587 = v346
		v1590 = v300
		v1593 = v326
		v1595 = v49
		v1596 = v83
		v1597 = v345
		v1600 = v84
		goto L34
	} else {
		goto L382
	}
L37:
	;
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 32, 4)))
	v1242 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v696, v374, int32(0), int32(base.Ui32(v1234)>>(uint(int32(20))%32))&int32(1023), int32(-1), v25+int32(172))
	mBase = m.M
	v1243 = m.ExcPending
	if v1243 != 0 {
		v1585 = v301
		v1587 = v346
		v1590 = v300
		v1593 = v326
		v1595 = v49
		v1596 = v83
		v1597 = v345
		v1600 = v84
		goto L34
	} else {
		goto L339
	}
L38:
	;
	switch v1196 {
	case 0:
		goto L37
	default:
		v1827 = v1191
		v1828 = v25
		v1831 = v301
		v1833 = v346
		v1836 = v300
		v1839 = v326
		v1841 = v49
		v1842 = v83
		v1843 = v345
		v1846 = v84
		goto L17
	case 15:
		goto L36
	}
L39:
	;
	if v979 == int32(0) {
		goto L336
	} else {
		goto L337
	}
L40:
	;
	v1151 = int32(0)
	if v1105 != 0 {
		goto L332
	} else {
		goto L333
	}
L41:
	;
	goto L328
L42:
	;
	if v49 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L43:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v34 == int32(0) {
		goto L41
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v42 = int32(0)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v46 = F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m, v42, v43, int32(1), v42)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		v1585 = v3
		v1587 = v3
		v1590 = v3
		v1593 = v3
		v1595 = v3
		v1596 = v3
		v1597 = v3
		v1600 = v3
		goto L34
	} else {
		goto L48
	}
L46:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v38 = int32(1)
	v40 = F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m, v34, v37, v38, v38)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		v1585 = v3
		v1587 = v3
		v1590 = v3
		v1593 = v3
		v1595 = v34
		v1596 = v3
		v1597 = v3
		v1600 = v3
		goto L34
	} else {
		goto L47
	}
L47:
	;
	v49 = v40
	goto L42
L48:
	;
	v49 = v46
	goto L42
L49:
	;
	v2192 = int32(13)
	v2193 = v25
	goto L3
L50:
	;
	goto L51
L51:
	;
	v57 = F__Z44os_file_create_simple_no_error_handling_funcPKc16os_file_create_tmbPb(m, v49, int32(444), int32(0), v25+int32(203))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		v1585 = v3
		v1587 = v3
		v1590 = v3
		v1593 = v3
		v1595 = v49
		v1596 = v3
		v1597 = v3
		v1600 = v3
		goto L34
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 196, 4))) = v57
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 203, 1))))
	if v60 != int32(1) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v2158 = int32(100)
	v2159 = v25
	v2172 = v49
	goto L4
L54:
	;
	goto L55
L55:
	;
	v64 = F__Z16os_file_get_sizei(m, v57)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		v1585 = v3
		v1587 = v3
		v1590 = v3
		v1593 = v3
		v1595 = v49
		v1596 = v3
		v1597 = v3
		v1600 = v3
		goto L34
	} else {
		goto L56
	}
L56:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if base.Ui64(v64) < base.Ui64(base.I64_extend_i32_u(v67)) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v2158 = int32(37)
	v2159 = v25
	v2172 = v49
	goto L4
L58:
	;
	goto L59
L59:
	;
	v71 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 192, 1))) = uint8(v71)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 188, 4))) = v25 + int32(196)
	goto L60
L60:
	;
	v78 = F___wrap_posix_memalign(m, v25+int32(24), v67, v67)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 196, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
	if v78 != 0 {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	v2034 = v25
	v2047 = v49
	goto L9
L63:
	;
	goto L61
L64:
	;
	v84 = int32(0)
	goto L66
L65:
	;
	v84 = v83
	goto L66
L66:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v89 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16859424), v81, v84, int64(0), v87, int32(0))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		v1585 = v3
		v1587 = v3
		v1590 = v3
		v1593 = v3
		v1595 = v49
		v1596 = v83
		v1597 = v3
		v1600 = v84
		goto L34
	} else {
		goto L67
	}
L67:
	;
	if v89 != 0 {
		v1948 = v89
		v1949 = v25
		v1962 = v49
		v1963 = v83
		v1967 = v84
		goto L14
	} else {
		goto L68
	}
L68:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(54))), 0, 4)))
	v94 = int32(16)
	v99 = int32(8)
	v103 = int32(base.Ui32((v93^base.I32_rotr(v93, v94))&int32(-16711936))>>(uint(v99)%32)) ^ base.I32_rotr(v93, v99)
	if v103&v94 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))))
	if v207 != 0 {
		goto L113
	} else {
		goto L114
	}
L70:
	;
	if v93 != int32(-1) {
		v203 = v103
		goto L69
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	if v93 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L13
L74:
	;
	v203 = int32(0)
	goto L69
L75:
	;
	goto L76
L76:
	;
	v112 = v103 & int32(33)
	if v103&int32(-67584) != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	if base.Ui32(int32(262143)) < base.Ui32(v103) {
		goto L13
	} else {
		goto L95
	}
L78:
	;
	if v112 == int32(32) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v120 = int32(base.Ui32(v103)>>(uint(int32(6))%32)) & int32(15)
	if int32(1)<<(uint(v120)%32)&int32(38) != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v128 = base.B2i32(base.Ui32(v120) <= base.Ui32(int32(5)))
	goto L82
L81:
	;
	v128 = int32(0)
	goto L82
L82:
	;
	if v128 != 0 {
		goto L77
	} else {
		goto L83
	}
L83:
	;
	if v103&int32(512) != 0 {
		goto L77
	} else {
		goto L84
	}
L84:
	;
	v134 = int32(base.Ui32(v103)>>(uint(int32(1))%32)) & int32(7)
	if v134 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	if v112 != int32(33) {
		goto L77
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	if v120 == int32(0) {
		v203 = v103
		goto L69
	} else {
		goto L93
	}
L88:
	;
	if v120 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v138 = v120
	goto L91
L90:
	;
	v138 = int32(5)
	goto L91
L91:
	;
	if base.Ui32(v138) < base.Ui32(v134) {
		goto L77
	} else {
		goto L92
	}
L92:
	;
	goto L87
L93:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v143 != int32(16384) {
		v203 = v103
		goto L69
	} else {
		goto L94
	}
L94:
	;
	goto L77
L95:
	;
	if v112 == int32(32) {
		goto L13
	} else {
		goto L96
	}
L96:
	;
	v152 = int32(6144)
	if v103&v152 == v152 {
		goto L13
	} else {
		goto L97
	}
L97:
	;
	v157 = int32(base.Ui32(v103) >> (uint(int32(6)) % 32))
	v161 = int32(base.Ui32(v103)>>(uint(int32(7))%32)) & int32(15)
	if (v157^base.B2i32(v161 != int32(0)))&int32(1) != 0 {
		goto L13
	} else {
		goto L98
	}
L98:
	;
	if base.Ui32(int32(9)) < base.Ui32(v161) {
		goto L13
	} else {
		goto L99
	}
L99:
	;
	v172 = int32(base.Ui32(v103)>>(uint(int32(13))%32)) & int32(15)
	if int32(1)<<(uint(v172)%32)&int32(38) != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v180 = base.B2i32(base.Ui32(v172) <= base.Ui32(int32(5)))
	goto L102
L101:
	;
	v180 = int32(0)
	goto L102
L102:
	;
	if v180 != 0 {
		goto L13
	} else {
		goto L103
	}
L103:
	;
	if v103&int32(65536) != 0 {
		goto L13
	} else {
		goto L104
	}
L104:
	;
	v186 = int32(base.Ui32(v103)>>(uint(int32(1))%32)) & int32(7)
	if v186 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	if v112 != int32(33) {
		goto L13
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v203 = v157<<(uint(int32(16))%32)&int32(65536) | (v103&int32(47) | v172<<(uint(int32(6))%32))
	goto L69
L108:
	;
	if v172 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v190 = v172
	goto L111
L110:
	;
	v190 = int32(5)
	goto L111
L111:
	;
	if base.Ui32(v190) < base.Ui32(v186) {
		goto L13
	} else {
		goto L112
	}
L112:
	;
	goto L107
L113:
	;
	if v203&int32(16) != 0 {
		goto L143
	} else {
		goto L144
	}
L114:
	;
	goto L115
L115:
	;
	v208 = m.G1
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+int32(372))), 0, 4)))
	goto L118
L116:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 36, 4)))
	v215 = v213 & int32(16383)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v217 = v215 ^ v216
	if v217&int32(-65) == int32(0) {
		goto L113
	} else {
		goto L119
	}
L118:
	;
	goto L116
L119:
	;
	if v217&int32(30) == int32(0) {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v216
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v215
	goto L138
L121:
	;
	if v216&int32(1) != 0 {
		goto L132
	} else {
		goto L133
	}
L122:
	;
	v226 = int32(30)
	v227 = v216 & v226
	if v213&v226 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	switch v227 {
	case 0:
		goto L121
	default:
		goto L126
	case 2:
		v250 = int32(8819344)
		goto L120
	case 4:
		goto L130
	case 6:
		goto L129
	case 8:
		goto L128
	case 10:
		goto L127
	}
L124:
	;
	goto L125
L125:
	;
	if v227 == int32(0) {
		goto L121
	} else {
		goto L131
	}
L126:
	;
	v250 = int32(8770950)
	goto L120
L127:
	;
	v250 = int32(8812646)
	goto L120
L128:
	;
	v250 = int32(8810045)
	goto L120
L129:
	;
	v250 = int32(8814070)
	goto L120
L130:
	;
	v250 = int32(8817449)
	goto L120
L131:
	;
	v250 = int32(8791217)
	goto L120
L132:
	;
	v246 = int32(8730722)
	goto L134
L133:
	;
	v246 = int32(8728136)
	goto L134
L134:
	;
	if v216&int32(32) != 0 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v249 = int32(8795882)
	goto L137
L136:
	;
	v249 = v246
	goto L137
L137:
	;
	v250 = v249
	goto L120
L138:
	;
	F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v211, int32(2), int32(1808), int32(8508018), v25)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	v2089 = int32(11)
	v2090 = v25
	v2103 = v49
	v2104 = v83
	goto L6
L140:
	;
	v1995 = v25
	v2008 = v49
	v2009 = v83
	v2013 = v84
	goto L12
L141:
	;
	goto L139
L142:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 34, 4)))
	goto L146
L143:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v280 = int32(0)
	v281 = v279
	goto L142
L144:
	;
	v271 = int32(base.Ui32(v203)>>(uint(int32(1))%32)) & int32(7)
	if v271 == int32(0) {
		goto L143
	} else {
		goto L145
	}
L145:
	;
	v275 = int32(512) << (uint(v271) % 32)
	v280 = v275
	v281 = v275
	goto L142
L146:
	;
	v283 = F__Z25fil_space_read_crypt_datamPKh(m, v280, v83)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 184, 4))) = v283
	v286 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 180, 1))) = uint8(v286)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 176, 4))) = v25 + int32(184)
	goto L150
L148:
	;
	v1995 = v25
	v2008 = v49
	v2009 = v83
	v2013 = v84
	goto L12
L149:
	;
	goto L147
L150:
	;
	v293 = int32(65536)
	v295 = F___wrap_posix_memalign(m, v25+int32(24), v293, v293)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 196, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
	if v295 != 0 {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	v1730 = v25
	v1743 = v49
	v1744 = v83
	v1748 = v84
	goto L22
L153:
	;
	goto L151
L154:
	;
	v301 = int32(0)
	goto L156
L155:
	;
	v301 = v300
	goto L156
L156:
	;
	v306 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16859424), v298, v301, base.I64_extend_i32_u(v281*int32(3)), v281, int32(0))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		v1585 = v301
		v1587 = v282
		v1590 = v300
		v1593 = v3
		v1595 = v49
		v1596 = v83
		v1597 = v3
		v1600 = v84
		goto L34
	} else {
		goto L157
	}
L157:
	;
	if v306 != 0 {
		v1899 = v306
		v1900 = v25
		v1903 = v301
		v1908 = v300
		v1913 = v49
		v1914 = v83
		v1918 = v84
		goto L15
	} else {
		goto L158
	}
L158:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622368, 0, 4)))
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 8, 1))))
	if v313 != 0 {
		v323 = int32(131072)
		goto L159
	} else {
		goto L160
	}
L159:
	;
	goto L166
L160:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622432, 0, 4)))
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16, 1))))
	if v317 != int32(1) {
		v323 = int32(0)
		goto L159
	} else {
		goto L161
	}
L161:
	;
	goto L162
L162:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4)))
	v321 = m.T0[v320].(func(*base.Module, int32) int32)(m, v309)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	v323 = v321
	goto L159
L164:
	;
	v1691 = v25
	v1694 = v301
	v1699 = v300
	v1704 = v49
	v1705 = v83
	v1709 = v84
	goto L25
L165:
	;
	goto L163
L166:
	;
	v326 = F__Znwm(m, v323+v309)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	goto L170
L168:
	;
	v1691 = v25
	v1694 = v301
	v1699 = v300
	v1704 = v49
	v1705 = v83
	v1709 = v84
	goto L25
L169:
	;
	goto L167
L170:
	;
	v331 = F___wrap_posix_memalign(m, v25+int32(24), int32(64), v281)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	goto L174
L172:
	;
	v1652 = v25
	v1655 = v301
	v1660 = v300
	v1663 = v326
	v1665 = v49
	v1666 = v83
	v1670 = v84
	goto L28
L173:
	;
	goto L171
L174:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 184, 4)))
	v339 = int32(8)
	v343 = int32(base.Ui32((v282^base.I32_rotr(v282, int32(16)))&int32(-16711936))>>(uint(v339)%32)) ^ base.I32_rotr(v282, v339)
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
	if v331 != 0 {
		goto L177
	} else {
		goto L178
	}
L175:
	;
	if v347 != 0 {
		v1853 = v347
		v1854 = v25
		v1857 = v301
		v1859 = v346
		v1862 = v300
		v1865 = v326
		v1867 = v49
		v1868 = v83
		v1869 = v345
		v1872 = v84
		goto L16
	} else {
		goto L181
	}
L176:
	;
	v1616 = v301
	v1618 = v346
	v1621 = v300
	v1624 = v326
	v1626 = v49
	v1627 = v83
	v1628 = v345
	v1631 = v84
	goto L31
L177:
	;
	v346 = int32(0)
	goto L179
L178:
	;
	v346 = v345
	goto L179
L179:
	;
	v347 = F__ZL18decrypt_decompressP17fil_space_crypt_tjN3st_4spanIhEEjPhS4_(m, v333, v203, v301, v281, v343, v326, v346)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L176
	} else {
		goto L180
	}
L180:
	;
	goto L175
L181:
	;
	v349 = int32(0)
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v350&int32(30) != 0 {
		v1853 = v349
		v1854 = v25
		v1857 = v301
		v1859 = v346
		v1862 = v300
		v1865 = v326
		v1867 = v49
		v1868 = v83
		v1869 = v345
		v1872 = v84
		goto L16
	} else {
		goto L182
	}
L182:
	;
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 42, 1))))
	v356 = int32(0)
	if (base.B2i32(v356 <= v353<<(uint(int32(24))%32))^v350)&int32(1) == v356 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	goto L186
L184:
	;
	goto L185
L185:
	;
	goto L194
L186:
	;
	v363 = m.G1
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+int32(372))), 0, 4)))
	goto L189
L187:
	;
	goto L190
L189:
	;
	goto L187
L190:
	;
	F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v366, int32(2), int32(1808), int32(8593275), int32(0))
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	v1853 = int32(37)
	v1854 = v25
	v1857 = v301
	v1859 = v346
	v1862 = v300
	v1865 = v326
	v1867 = v49
	v1868 = v83
	v1869 = v345
	v1872 = v84
	goto L16
L192:
	;
	v1616 = v301
	v1618 = v346
	v1621 = v300
	v1624 = v326
	v1626 = v49
	v1627 = v83
	v1628 = v345
	v1631 = v84
	goto L31
L193:
	;
	goto L191
L194:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v380 = int32(1)
	v381 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 8, 8)))
	if v381 != int64(-1) {
		v494 = v380
		goto L198
	} else {
		goto L199
	}
L195:
	;
	if v503 != 0 {
		goto L222
	} else {
		goto L223
	}
L197:
	;
	goto L195
L198:
	;
	v503 = v494
	goto L197
L199:
	;
	v384 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 24, 2))))
	v385 = int32(8)
	v391 = (v384<<(uint(v385)%32) | int32(base.Ui32(v384)>>(uint(v385)%32))) & int32(65535)
	if v391 != int32(18) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	if v391 != int32(17855) {
		v494 = v380
		goto L198
	} else {
		goto L203
	}
L201:
	;
	goto L202
L202:
	;
	v417 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(50))), 0, 2))))
	v418 = int32(8)
	v424 = (v417<<(uint(v418)%32) | int32(base.Ui32(v417)>>(uint(v418)%32))) & int32(65535)
	if base.Ui32(int32(8191)) < base.Ui32(v424) {
		v494 = v380
		goto L198
	} else {
		goto L208
	}
L203:
	;
	v396 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 42, 1))))
	if v396 < int32(0) {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v401 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(50))), 0, 2))))
	if v401&int32(63743) != 0 {
		v494 = v380
		goto L198
	} else {
		goto L207
	}
L205:
	;
	goto L206
L206:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 32, 4)))
	v412 = int32(base.Ui32(int32(base.Ui32(v404)>>(uint(int32(10))%32))&int32(1023)+int32(7)) >> (uint(int32(3)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 36, 1))) = uint8(v412)
	v503 = int32(0)
	goto L197
L207:
	;
	goto L206
L208:
	;
	v428 = int32(base.Ui32(v424) >> (uint(int32(3)) % 32))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 28, 4)))
	if base.Ui32(v428) < base.Ui32(int32(base.Ui32(v429)>>(uint(int32(10))%32))&int32(1023)+int32(2)) {
		v494 = v380
		goto L198
	} else {
		goto L209
	}
L209:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 32, 4))) = v437&int32(-1072693249) | v428<<(uint(int32(20))%32)
	v446 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 42, 1))))
	v448 = base.B2i32(int32(0) <= v446)
	if int32(0) <= v446 {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v449 = int32(116)
	goto L212
L211:
	;
	v449 = int32(112)
	goto L212
L212:
	;
	v450 = v300 + v449
	if int32(0) <= v446 {
		goto L214
	} else {
		goto L215
	}
L213:
	;
	v471 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 8)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619568, 0, 4)))
	v474 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 8)))
	if v471 != v474 {
		v494 = v380
		goto L198
	} else {
		goto L220
	}
L214:
	;
	v453 = int32(101)
	goto L216
L215:
	;
	v453 = int32(99)
	goto L216
L216:
	;
	v454 = v300 + v453
	v455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 8)))
	if v455 != int64(30809885241667177) {
		goto L213
	} else {
		goto L217
	}
L217:
	;
	v458 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 8)))
	if v458 != int64(7887330604888388979) {
		goto L213
	} else {
		goto L218
	}
L218:
	;
	if base.Ui32(v437&int32(1023)) < base.Ui32(v428) {
		v494 = v380
		goto L198
	} else {
		goto L219
	}
L219:
	;
	v464 = F__ZNK12dict_index_t14get_n_nullableEm(m, v374, v428)
	mBase = m.M
	v468 = int32(base.Ui32(v464+int32(7)) >> (uint(int32(3)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 36, 1))) = uint8(v468)
	v503 = int32(0)
	goto L197
L220:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4)))
	v479 = int32(3)
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450+v479)), 0, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473+v479)), 0, 4)))
	if v476^v477|(v481^v484) != 0 {
		v494 = v380
		goto L198
	} else {
		goto L221
	}
L221:
	;
	v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 7, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 36, 1))) = uint8(v487)
	v494 = base.B2i32(base.Ui32(int32(128)) < base.Ui32(v487))
	goto L198
L222:
	;
	v1853 = int32(37)
	v1854 = v25
	v1857 = v301
	v1859 = v346
	v1862 = v300
	v1865 = v326
	v1867 = v49
	v1868 = v83
	v1869 = v345
	v1872 = v84
	goto L16
L223:
	;
	goto L224
L224:
	;
	v505 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 24, 2))))
	if v505 == int32(48965) {
		v1853 = v349
		v1854 = v25
		v1857 = v301
		v1859 = v346
		v1862 = v300
		v1865 = v326
		v1867 = v49
		v1868 = v83
		v1869 = v345
		v1872 = v84
		goto L16
	} else {
		goto L225
	}
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 172, 4))) = int32(0)
	v510 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 1))) = uint8(v510)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 164, 4))) = v25 + int32(172)
	goto L226
L226:
	;
	v540 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 42, 1))))
	if int32(0) <= v540 {
		goto L229
	} else {
		goto L230
	}
L227:
	;
	v645 = int32(0)
	v653 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544-int32(2))), 0, 2))))
	v654 = int32(8)
	v660 = (v653<<(uint(v654)%32) | int32(base.Ui32(v653)>>(uint(v654)%32))) & int32(65535)
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v666 = (v645 - v664) & v544
	v667 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 42, 1))))
	if v667 < v645 {
		goto L254
	} else {
		goto L255
	}
L228:
	;
	goto L227
L229:
	;
	v543 = int32(101)
	goto L231
L230:
	;
	v543 = int32(99)
	goto L231
L231:
	;
	v544 = v300 + v543
	v545 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 64, 2))))
	if v545 == int32(0) {
		goto L228
	} else {
		goto L232
	}
L232:
	;
	v548 = int32(0)
	v556 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544-int32(2))), 0, 2))))
	v557 = int32(8)
	v563 = (v556<<(uint(v557)%32) | int32(base.Ui32(v556)>>(uint(v557)%32))) & int32(65535)
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v569 = (v548 - v567) & v544
	v570 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 42, 1))))
	if v570 < v548 {
		goto L235
	} else {
		goto L236
	}
L233:
	;
	if v599 == int32(0) {
		goto L18
	} else {
		goto L243
	}
L234:
	;
	goto L233
L235:
	;
	if v556 == int32(0) {
		v599 = v548
		goto L234
	} else {
		goto L238
	}
L236:
	;
	v580 = v563
	v581 = int32(116)
	goto L237
L237:
	;
	if base.Ui32(v580) < base.Ui32(v581) {
		v599 = v548
		goto L234
	} else {
		goto L239
	}
L238:
	;
	v580 = (v567 - int32(1)) & (v544 + v563)
	v581 = int32(112)
	goto L237
L239:
	;
	v587 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569+int32(40))), 0, 2))))
	v588 = int32(8)
	if base.Ui32(v580) <= base.Ui32((v587<<(uint(v588)%32)|int32(base.Ui32(v587)>>(uint(v588)%32)))&int32(65535)) {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	v596 = v580 + v569
	goto L242
L241:
	;
	v596 = int32(0)
	goto L242
L242:
	;
	v599 = v596
	goto L234
L243:
	;
	v603 = int32(0)
	v608 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v599, v374, v603, v603, int32(-1), v25+int32(172))
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		v1585 = v301
		v1587 = v346
		v1590 = v300
		v1593 = v326
		v1595 = v49
		v1596 = v83
		v1597 = v345
		v1600 = v84
		goto L34
	} else {
		goto L244
	}
L244:
	;
	v610 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 2, 2))))
	v612 = v610 - int32(1)
	if v612 != 0 {
		goto L245
	} else {
		goto L246
	}
L245:
	;
	v616 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608+v612<<(uint(int32(1))%32))), 4, 2))))
	v620 = v616 & int32(16383)
	goto L247
L246:
	;
	v620 = int32(0)
	goto L247
L247:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 196, 4)))
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599+v620)), 0, 4)))
	v630 = int32(8)
	v638 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16859424), v622, v300, base.I64_extend_i32_u(int32(base.Ui32((v624^base.I32_rotr(v624, int32(16)))&int32(-16711936))>>(uint(v630)%32))^base.I32_rotr(v624, v630))*base.I64_extend_i32_u(v281), v281, int32(0))
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		v1585 = v301
		v1587 = v346
		v1590 = v300
		v1593 = v326
		v1595 = v49
		v1596 = v83
		v1597 = v345
		v1600 = v84
		goto L34
	} else {
		goto L248
	}
L248:
	;
	if v638 != 0 {
		v1827 = v638
		v1828 = v25
		v1831 = v301
		v1833 = v346
		v1836 = v300
		v1839 = v326
		v1841 = v49
		v1842 = v83
		v1843 = v345
		v1846 = v84
		goto L17
	} else {
		goto L249
	}
L249:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 184, 4)))
	v641 = F__ZL18decrypt_decompressP17fil_space_crypt_tjN3st_4spanIhEEjPhS4_(m, v640, v203, v300, v281, v343, v326, v346)
	mBase = m.M
	v642 = m.ExcPending
	if v642 != 0 {
		v1585 = v301
		v1587 = v346
		v1590 = v300
		v1593 = v326
		v1595 = v49
		v1596 = v83
		v1597 = v345
		v1600 = v84
		goto L34
	} else {
		goto L250
	}
L250:
	;
	if v641 == int32(0) {
		goto L226
	} else {
		goto L251
	}
L251:
	;
	v1827 = v641
	v1828 = v25
	v1831 = v301
	v1833 = v346
	v1836 = v300
	v1839 = v326
	v1841 = v49
	v1842 = v83
	v1843 = v345
	v1846 = v84
	goto L17
L252:
	;
	if v696 == int32(0) {
		goto L35
	} else {
		goto L262
	}
L253:
	;
	goto L252
L254:
	;
	if v653 == int32(0) {
		v696 = v645
		goto L253
	} else {
		goto L257
	}
L255:
	;
	v677 = v660
	v678 = int32(116)
	goto L256
L256:
	;
	if base.Ui32(v677) < base.Ui32(v678) {
		v696 = v645
		goto L253
	} else {
		goto L258
	}
L257:
	;
	v677 = (v664 - int32(1)) & (v544 + v660)
	v678 = int32(112)
	goto L256
L258:
	;
	v684 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666+int32(40))), 0, 2))))
	v685 = int32(8)
	if base.Ui32(v677) <= base.Ui32((v684<<(uint(v685)%32)|int32(base.Ui32(v684)>>(uint(v685)%32)))&int32(65535)) {
		goto L259
	} else {
		goto L260
	}
L259:
	;
	v693 = v677 + v666
	goto L261
L260:
	;
	v693 = int32(0)
	goto L261
L261:
	;
	v696 = v693
	goto L253
L262:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v696&(v701-int32(1))&int32(65531) == int32(112) {
		goto L35
	} else {
		goto L263
	}
L263:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 36, 4)))
	v716 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696+v710&int32(1)-int32(6))), 0, 1))))
	if v716&int32(16) == int32(0) {
		goto L35
	} else {
		goto L264
	}
L264:
	;
	if v716&int32(208) != int32(16) {
		goto L36
	} else {
		goto L265
	}
L265:
	;
	if v710&int32(1) != 0 {
		goto L266
	} else {
		goto L267
	}
L266:
	;
	v729 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696-int32(3))), 0, 1))))
	if v729&int32(7) != int32(4) {
		goto L36
	} else {
		goto L269
	}
L267:
	;
	goto L268
L268:
	;
	if base.Ui32(v716) < base.Ui32(int32(32)) {
		goto L37
	} else {
		goto L270
	}
L269:
	;
	goto L268
L270:
	;
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 24, 4)))
	v740 = int32(base.Ui32(v736)>>(uint(int32(14))%32)) & int32(4095)
	if v740 != 0 {
		v946 = v740
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v963 = v946 + v696
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 25, 4)))
	if v964 != 0 {
		goto L36
	} else {
		goto L293
	}
L272:
	;
	if v710&int32(1) != 0 {
		goto L273
	} else {
		goto L274
	}
L273:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 28, 4)))
	v745 = int32(base.Ui32(v743) >> (uint(int32(10)) % 32))
	v747 = v745 & int32(1023)
	if v747 == int32(0) {
		goto L276
	} else {
		goto L277
	}
L274:
	;
	goto L275
L275:
	;
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 28, 4)))
	v913 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696-int32(3))), 0, 1))))
	if v913&int32(1) != 0 {
		goto L290
	} else {
		goto L291
	}
L276:
	;
	v946 = int32(0)
	goto L271
L277:
	;
	goto L278
L278:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 40, 4)))
	if base.Ui32(v747) < base.Ui32(int32(4)) {
		goto L280
	} else {
		goto L281
	}
L279:
	;
	v874 = v852*int32(12) + v751 - int32(4)
	v877 = v850
	v879 = v852
	goto L287
L280:
	;
	v850 = int32(0)
	v852 = v747
	goto L279
L281:
	;
	goto L282
L282:
	;
	v763 = v745 & int32(1020)
	v766 = v747*int32(12) + v751 - int32(40)
	v769 = v763
	v779, v779__h = 0x0, 0x0
	goto L283
L283:
	;
	v788 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766+int32(36))), 0, 2))))
	v791 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766+int32(38))), 0, 1))))
	v792 = int32(16)
	v798 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766+int32(24))), 0, 2))))
	v801 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766+int32(26))), 0, 1))))
	v807 = int32(12)
	v809 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766+v807)), 0, 2))))
	v812 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766+int32(14))), 0, 1))))
	v816 = int32(2)
	v818 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 0, 2))))
	v821 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766+v816)), 0, 1))))
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(v788 | v791<<(uint(v792)%32))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, int32(1), v798|v801<<(uint(v792)%32))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v816, v809|v812<<(uint(v792)%32))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, int32(3), v818|v821<<(uint(v792)%32))
	v831, v831__h = base.Simd_p_fx327(m, v779, v779__h, __sv1, __sv1__h, 0x3ff000003ff, 0x3ff000003ff)
	v835 = v769 - int32(4)
	if v835 != 0 {
		v766 = v766 - int32(48)
		v769 = v835
		v779, v779__h = v831, v831__h
		goto L283
	} else {
		goto L285
	}
L284:
	;
	v838, v838__h = base.Simd_p_fx96(m, v831, v831__h)
	__sv5, __sv5__h = base.Simd_p_fx97(m, v838, v838__h)
	v843 = base.Simd_p_i32x4_extract_lane(__sv5, __sv5__h, int32(0))
	if v763 == v747 {
		v946 = v843
		goto L271
	} else {
		goto L286
	}
L285:
	;
	goto L284
L286:
	;
	v850 = v843
	v852 = v745 & int32(3)
	goto L279
L287:
	;
	v894 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874)), 0, 2))))
	v897 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874+int32(2))), 0, 1))))
	v901 = int32(12)
	v905 = v877 + int32(base.Ui32(v894|v897<<(uint(int32(16))%32))>>(uint(v901)%32))&int32(1023)
	v909 = v879 - int32(1)
	if v909 != 0 {
		v874 = v874 - v901
		v877 = v905
		v879 = v909
		goto L287
	} else {
		goto L289
	}
L288:
	;
	v946 = v905
	goto L271
L289:
	;
	goto L288
L290:
	;
	v923 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696-int32(base.Ui32(v910)>>(uint(int32(10))%32))&int32(1023)-int32(6))), 0, 1))))
	v946 = v923 & int32(127)
	goto L271
L291:
	;
	goto L292
L292:
	;
	v933 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696-int32(base.Ui32(v910)>>(uint(int32(9))%32))&int32(2046)-int32(6))), 0, 2))))
	v934 = int32(8)
	v946 = (v933<<(uint(v934)%32) | int32(base.Ui32(v933)>>(uint(v934)%32))) & int32(32767)
	goto L271
L293:
	;
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 29, 4)))
	if v965 == int32(0) {
		goto L36
	} else {
		goto L294
	}
L294:
	;
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 21, 4)))
	if v968 != int32(637534208) {
		goto L36
	} else {
		goto L295
	}
L295:
	;
	v973 = F___wrap_posix_memalign(m, v25+int32(24), v281, v281)
	mBase = m.M
	v974 = m.ExcPending
	if v974 != 0 {
		v1585 = v301
		v1587 = v346
		v1590 = v300
		v1593 = v326
		v1595 = v49
		v1596 = v83
		v1597 = v345
		v1600 = v84
		goto L34
	} else {
		goto L296
	}
L296:
	;
	v975 = int32(1)
	goto L297
L297:
	;
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 196, 4)))
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
	if v973 != 0 {
		goto L302
	} else {
		goto L303
	}
L299:
	;
	v1129 = int32(m.ExcTag)
	v1130 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v25
	if v980 != 0 {
		goto L321
	} else {
		goto L322
	}
L300:
	;
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16, 4)))
	v1105 = F__ZN12dict_table_t19deserialise_columnsEPKhm(m, v1104, v1011)
	mBase = m.M
	v1106 = m.ExcPending
	if v1106 != 0 {
		goto L299
	} else {
		goto L320
	}
L301:
	;
	if v980 != 0 {
		v1157 = v1062
		v1162 = v1067
		goto L39
	} else {
		goto L319
	}
L302:
	;
	v980 = int32(0)
	goto L304
L303:
	;
	v980 = v979
	goto L304
L304:
	;
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 17, 4)))
	v987 = int32(8)
	v995 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16859424), v977, v980, base.I64_extend_i32_u((int32(base.Ui32((v981^base.I32_rotr(v981, int32(16)))&int32(-16711936))>>(uint(v987)%32))^base.I32_rotr(v981, v987))*v281), v281, int32(0))
	mBase = m.M
	v996 = m.ExcPending
	if v996 != 0 {
		goto L299
	} else {
		goto L305
	}
L305:
	;
	if v995 != 0 {
		v1062 = v995
		v1067 = v975
		goto L301
	} else {
		goto L306
	}
L306:
	;
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 184, 4)))
	v998 = F__ZL18decrypt_decompressP17fil_space_crypt_tjN3st_4spanIhEEjPhS4_(m, v997, v203, v980, v281, v343, v326, v346)
	mBase = m.M
	v999 = m.ExcPending
	if v999 != 0 {
		goto L299
	} else {
		goto L307
	}
L307:
	;
	if v998 != 0 {
		v1062 = v998
		v1067 = v975
		goto L301
	} else {
		goto L308
	}
L308:
	;
	v1000 = int32(15)
	v1001 = int32(0)
	v1002 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979)), 24, 2))))
	if v1002 != int32(2560) {
		v1157 = v1001
		v1162 = v1000
		goto L39
	} else {
		goto L309
	}
L309:
	;
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979)), 42, 4)))
	if v1005 != int32(-1) {
		v1157 = v1001
		v1162 = v1000
		goto L39
	} else {
		goto L310
	}
L310:
	;
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979)), 38, 4)))
	if v1008 != v965 {
		v1157 = v1001
		v1162 = v1000
		goto L39
	} else {
		goto L311
	}
L311:
	;
	v1010 = int32(46)
	v1011 = v980 + v1010
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1015 = v1013 - int32(12)
	v1021 = int32(8)
	v1025 = int32(base.Ui32((v965^base.I32_rotr(v965, int32(16)))&int32(-16711936))>>(uint(v1021)%32)) ^ base.I32_rotr(v965, v1021)
	if v1015 <= v1025+v1010 {
		goto L300
	} else {
		goto L312
	}
L312:
	;
	v1033 = v1011 + v1025
	goto L313
L313:
	;
	v1053 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 0, 1))))
	if v1053 == int32(0) {
		goto L315
	} else {
		goto L316
	}
L314:
	;
	v1062 = int32(0)
	v1067 = v1000
	goto L301
L315:
	;
	v1057 = v1033 + int32(1)
	if base.Ui32(v1057) < base.Ui32(v1015+v980) {
		v1033 = v1057
		goto L313
	} else {
		goto L318
	}
L316:
	;
	goto L317
L317:
	;
	goto L314
L318:
	;
	goto L300
L319:
	;
	v1191 = v1062
	v1196 = v1067
	goto L38
L320:
	;
	goto L40
L321:
	;
	if v979 == int32(0) {
		goto L325
	} else {
		goto L326
	}
L322:
	;
	goto L323
L323:
	;
	{
		m.ExcTag = uint32(v1129)
		m.ExcVals[0] = uint64(v1130)
		m.ExcPending = 1
	}
	v1585 = v301
	v1587 = v346
	v1590 = v300
	v1593 = v326
	v1595 = v49
	v1596 = v83
	v1597 = v345
	v1600 = v84
	goto L34
L324:
	;
	goto L323
L325:
	;
	F_dlfree(m, v979)
	mBase = m.M
	goto L324
L326:
	;
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1136 == int32(0) {
		goto L325
	} else {
		goto L327
	}
L327:
	;
	v1140 = F_malloc_usable_size(m, v979)
	mBase = m.M
	v1143 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1140))
	goto L325
L328:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8590678), int32(8702168), int32(3365))
	mBase = m.M
	v1150 = m.ExcPending
	if v1150 != 0 {
		goto L330
	} else {
		goto L331
	}
L329:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L330:
	;
	v1585 = v3
	v1587 = v3
	v1590 = v3
	v1593 = v3
	v1595 = v34
	v1596 = v3
	v1597 = v3
	v1600 = v3
	goto L34
L331:
	;
	goto L329
L332:
	;
	v1154 = int32(15)
	goto L334
L333:
	;
	v1154 = v1151
	goto L334
L334:
	;
	v1157 = v1151
	v1162 = v1154
	goto L39
L335:
	;
	v1191 = v1157
	v1196 = v1162
	goto L38
L336:
	;
	F_dlfree(m, v979)
	mBase = m.M
	goto L335
L337:
	;
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1180 == int32(0) {
		goto L336
	} else {
		goto L338
	}
L338:
	;
	v1184 = F_malloc_usable_size(m, v979)
	mBase = m.M
	v1187 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1184))
	goto L336
L339:
	;
	v1244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242)), 5, 1))))
	if v1244&int32(32) != 0 {
		goto L36
	} else {
		goto L340
	}
L340:
	;
	v1247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242)), 2, 2))))
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 32, 4)))
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16, 4)))
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251)), 64, 4)))
	if base.Ui32(v1248&int32(1023)+base.B2i32(v1252 != int32(0))) < base.Ui32(v1247) {
		goto L341
	} else {
		goto L342
	}
L341:
	;
	v1257 = F__Z11current_trxv(m)
	mBase = m.M
	v1258 = m.ExcPending
	if v1258 != 0 {
		v1585 = v301
		v1587 = v346
		v1590 = v300
		v1593 = v326
		v1595 = v49
		v1596 = v83
		v1597 = v345
		v1600 = v84
		goto L34
	} else {
		goto L344
	}
L342:
	;
	v1319 = v1248
	goto L343
L343:
	;
	v1330 = v1319
	v1331 = int32(base.Ui32(v1319)>>(uint(int32(20))%32)) & int32(1023)
	goto L354
L344:
	;
	v1260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 24, 4)))
	v1264 = int32(base.Ui32(v1260)>>(uint(int32(14))%32)) & int32(4095)
	if v1264 != 0 {
		v1282 = v1264
		goto L346
	} else {
		goto L347
	}
L345:
	;
	if v1309 == int64(0) {
		goto L36
	} else {
		goto L351
	}
L346:
	;
	v1283 = v696 + v1282
	v1284 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1283)), 0, 2))))
	v1285 = int32(8)
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1283+int32(2))), 0, 4)))
	v1309 = base.I64_extend_i32_u(v1284<<(uint(v1285)%32)|int32(base.Ui32(v1284)>>(uint(v1285)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v1297^base.I32_rotr(v1297, int32(16)))&int32(-16711936))>>(uint(v1285)%32))^base.I32_rotr(v1297, v1285))
	goto L345
L347:
	;
	v1267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374+int32(28))), 0, 4)))
	v1271 = int32(base.Ui32(v1267)>>(uint(int32(10))%32)) & int32(1023)
	if v1271 == int32(0) {
		goto L348
	} else {
		goto L349
	}
L348:
	;
	v1282 = int32(0)
	goto L346
L349:
	;
	goto L350
L350:
	;
	v1278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242+v1271<<(uint(int32(1))%32))), 4, 2))))
	v1282 = v1278 & int32(16383)
	goto L346
L351:
	;
	v1314 = F__ZN13rw_trx_hash_t4findEP5trx_tyb(m, int32(18672960), v1257, v1309, int32(0))
	mBase = m.M
	v1315 = m.ExcPending
	if v1315 != 0 {
		v1585 = v301
		v1587 = v346
		v1590 = v300
		v1593 = v326
		v1595 = v49
		v1596 = v83
		v1597 = v345
		v1600 = v84
		goto L34
	} else {
		goto L352
	}
L352:
	;
	if v1314 == int32(0) {
		goto L36
	} else {
		goto L353
	}
L353:
	;
	v1318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 32, 4)))
	v1319 = v1318
	goto L343
L354:
	;
	if base.Ui32(v1330&int32(1023)) <= base.Ui32(v1331) {
		goto L356
	} else {
		goto L357
	}
L356:
	;
	v1827 = int32(0)
	v1828 = v25
	v1831 = v301
	v1833 = v346
	v1836 = v300
	v1839 = v326
	v1841 = v49
	v1842 = v83
	v1843 = v345
	v1846 = v84
	goto L17
L357:
	;
	goto L358
L358:
	;
	v1355 = int32(0)
	v1356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 40, 4)))
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16, 4)))
	v1361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 64, 4)))
	v1364 = v1331 + base.B2i32(v1361 != v1355)
	if v1364 != 0 {
		goto L359
	} else {
		goto L360
	}
L359:
	;
	v1368 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242+int32(4)+v1364<<(uint(int32(1))%32))), 0, 2))))
	v1371 = v1368 & int32(16383)
	goto L361
L360:
	;
	v1371 = v1355
	goto L361
L361:
	;
	v1372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1356+v1331*int32(12))), 0, 4)))
	v1375 = v1242 + int32(6) + v1364<<(uint(int32(1))%32)
	v1376 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1375)), 0, 2))))
	v1377 = int32(49152)
	v1378 = v1376 & v1377
	if v1378 != v1377 {
		goto L369
	} else {
		goto L370
	}
L362:
	;
	v1484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 32, 4)))
	v1330 = v1484
	v1331 = v1331 + int32(1)
	goto L354
L363:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1471)), 0, 4))) = v1474
	goto L362
L364:
	;
	v1464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16, 4)))
	v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1464)), 20, 4)))
	v1466 = F__Z12mem_heap_dupP16mem_block_info_tPKvm(m, v1465, v1463, v1461)
	mBase = m.M
	v1467 = m.ExcPending
	if v1467 != 0 {
		v1585 = v301
		v1587 = v346
		v1590 = v300
		v1593 = v326
		v1595 = v49
		v1596 = v83
		v1597 = v345
		v1600 = v84
		goto L34
	} else {
		goto L381
	}
L365:
	;
	v1459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619568, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390)), 0, 4))) = v1459
	goto L362
L366:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 0, 4))) = int32(-2)
	goto L36
L367:
	;
	v1423 = v1371 + v696 + v1416 - int32(20)
	v1424 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 8)))
	v1426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619568, 0, 4)))
	v1427 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 0, 8)))
	v1429 = int32(16)
	v1431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423+v1429)), 0, 4)))
	v1434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426+v1429)), 0, 4)))
	v1438 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 8, 8)))
	v1439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 8, 8)))
	if v1424^v1427|base.I64_extend_i32_u(v1431^v1434)|(v1438^v1439) == int64(0) {
		v1452 = v1417
		goto L366
	} else {
		goto L379
	}
L368:
	;
	v1413 = v1372 + int32(16)
	if base.Ui32(v1387) < base.Ui32(int32(20)) {
		v1452 = v1413
		goto L366
	} else {
		goto L378
	}
L369:
	;
	if v1378 == int32(32768) {
		goto L372
	} else {
		goto L373
	}
L370:
	;
	goto L371
L371:
	;
	v1399 = int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 16, 4))) = v1399
	v1403 = v1372 + int32(12)
	v1404 = v1371 + v696
	v1405 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1375)), 0, 2))))
	if v1405&int32(49152) != int32(16384) {
		v1461 = v1399
		v1462 = v1403
		v1463 = v1404
		goto L364
	} else {
		goto L377
	}
L372:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 16, 4))) = int32(-1)
	goto L362
L373:
	;
	goto L374
L374:
	;
	v1387 = v1376&int32(16383) - v1371
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 16, 4))) = v1387
	v1390 = v1372 + int32(12)
	switch v1387 + int32(1) {
	case 0:
		goto L362
	case 1:
		goto L365
	default:
		goto L375
	}
L375:
	;
	v1393 = v1371 + v696
	v1394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1375)), 0, 2))))
	if v1394&int32(49152) == int32(16384) {
		goto L368
	} else {
		goto L376
	}
L376:
	;
	v1461 = v1387
	v1462 = v1390
	v1463 = v1393
	goto L364
L377:
	;
	v1416 = v1399
	v1417 = v1372 + int32(16)
	v1418 = v1403
	v1419 = v1404
	goto L367
L378:
	;
	v1416 = v1387
	v1417 = v1413
	v1418 = v1390
	v1419 = v1393
	goto L367
L379:
	;
	v1445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16, 4)))
	v1447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1446)), 20, 4)))
	v1448 = F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t(m, v1417, v1419, v1445, v1416, v1447)
	mBase = m.M
	v1449 = m.ExcPending
	if v1449 != 0 {
		v1585 = v301
		v1587 = v346
		v1590 = v300
		v1593 = v326
		v1595 = v49
		v1596 = v83
		v1597 = v345
		v1600 = v84
		goto L34
	} else {
		goto L380
	}
L380:
	;
	v1471 = v1418
	v1474 = v1448
	goto L363
L381:
	;
	v1471 = v1462
	v1474 = v1466
	goto L363
L382:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 204, 4))) = int32(8925465)
	goto L383
L383:
	;
	v1520 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1514, v25+int32(204))
	mBase = m.M
	v1521 = m.ExcPending
	if v1521 != 0 {
		goto L385
	} else {
		goto L386
	}
L384:
	;
	F__ZN2ib5errorD2Ev(m, v1514)
	mBase = m.M
	v1542 = m.ExcPending
	if v1542 != 0 {
		v1585 = v301
		v1587 = v346
		v1590 = v300
		v1593 = v326
		v1595 = v49
		v1596 = v83
		v1597 = v345
		v1600 = v84
		goto L34
	} else {
		goto L390
	}
L385:
	;
	v1534 = int32(m.ExcTag)
	v1535 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v25
	F__ZN2ib5errorD2Ev(m, v1514)
	mBase = m.M
	v1539 = m.ExcPending
	if v1539 != 0 {
		v1585 = v301
		v1587 = v346
		v1590 = v300
		v1593 = v326
		v1595 = v49
		v1596 = v83
		v1597 = v345
		v1600 = v84
		goto L34
	} else {
		goto L389
	}
L386:
	;
	v1522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16, 4)))
	v1525 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v1520, v1522+int32(12))
	mBase = m.M
	v1526 = m.ExcPending
	if v1526 != 0 {
		goto L385
	} else {
		goto L387
	}
L387:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 204, 4))) = int32(8709475)
	v1531 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1525, v25+int32(204))
	mBase = m.M
	v1532 = m.ExcPending
	if v1532 != 0 {
		goto L385
	} else {
		goto L388
	}
L388:
	;
	goto L384
L389:
	;
	{
		m.ExcTag = uint32(v1534)
		m.ExcVals[0] = uint64(v1535)
		m.ExcPending = 1
	}
	v1585 = v301
	v1587 = v346
	v1590 = v300
	v1593 = v326
	v1595 = v49
	v1596 = v83
	v1597 = v345
	v1600 = v84
	goto L34
L390:
	;
	goto L19
L391:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 204, 4))) = int32(8925465)
	goto L392
L392:
	;
	v1558 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1552, v25+int32(204))
	mBase = m.M
	v1559 = m.ExcPending
	if v1559 != 0 {
		goto L394
	} else {
		goto L395
	}
L393:
	;
	goto L33
L394:
	;
	v1572 = int32(m.ExcTag)
	v1573 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v25
	F__ZN2ib5errorD2Ev(m, v1552)
	mBase = m.M
	v1577 = m.ExcPending
	if v1577 != 0 {
		v1585 = v301
		v1587 = v346
		v1590 = v300
		v1593 = v326
		v1595 = v49
		v1596 = v83
		v1597 = v345
		v1600 = v84
		goto L34
	} else {
		goto L398
	}
L395:
	;
	v1560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16, 4)))
	v1563 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v1558, v1560+int32(12))
	mBase = m.M
	v1564 = m.ExcPending
	if v1564 != 0 {
		goto L394
	} else {
		goto L396
	}
L396:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 204, 4))) = int32(8709440)
	v1569 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1563, v25+int32(204))
	mBase = m.M
	v1570 = m.ExcPending
	if v1570 != 0 {
		goto L394
	} else {
		goto L397
	}
L397:
	;
	goto L393
L398:
	;
	{
		m.ExcTag = uint32(v1572)
		m.ExcVals[0] = uint64(v1573)
		m.ExcPending = 1
	}
	v1585 = v301
	v1587 = v346
	v1590 = v300
	v1593 = v326
	v1595 = v49
	v1596 = v83
	v1597 = v345
	v1600 = v84
	goto L34
L399:
	;
	{
		m.ExcTag = uint32(v1601)
		m.ExcVals[0] = uint64(v1602)
		m.ExcPending = 1
	}
	v1616 = v1585
	v1618 = v1587
	v1621 = v1590
	v1624 = v1593
	v1626 = v1595
	v1627 = v1596
	v1628 = v1597
	v1631 = v1600
	goto L31
L400:
	;
	if v1628 == int32(0) {
		goto L404
	} else {
		goto L405
	}
L401:
	;
	goto L402
L402:
	;
	{
		m.ExcTag = uint32(v1632)
		m.ExcVals[0] = uint64(v1633)
		m.ExcPending = 1
	}
	v1652 = v25
	v1655 = v1616
	v1660 = v1621
	v1663 = v1624
	v1665 = v1626
	v1666 = v1627
	v1670 = v1631
	goto L28
L403:
	;
	goto L402
L404:
	;
	F_dlfree(m, v1628)
	mBase = m.M
	goto L403
L405:
	;
	v1639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1639 == int32(0) {
		goto L404
	} else {
		goto L406
	}
L406:
	;
	v1643 = F_malloc_usable_size(m, v1628)
	mBase = m.M
	v1646 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1643))
	goto L404
L407:
	;
	{
		m.ExcTag = uint32(v1671)
		m.ExcVals[0] = uint64(v1672)
		m.ExcPending = 1
	}
	v1691 = v1652
	v1694 = v1655
	v1699 = v1660
	v1704 = v1665
	v1705 = v1666
	v1709 = v1670
	goto L25
L408:
	;
	F_dlfree(m, v1663)
	mBase = m.M
	goto L407
L409:
	;
	v1678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1678 == int32(0) {
		goto L408
	} else {
		goto L410
	}
L410:
	;
	v1682 = F_malloc_usable_size(m, v1663)
	mBase = m.M
	v1685 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1682))
	goto L408
L411:
	;
	if v1699 == int32(0) {
		goto L415
	} else {
		goto L416
	}
L412:
	;
	goto L413
L413:
	;
	{
		m.ExcTag = uint32(v1710)
		m.ExcVals[0] = uint64(v1711)
		m.ExcPending = 1
	}
	v1730 = v1691
	v1743 = v1704
	v1744 = v1705
	v1748 = v1709
	goto L22
L414:
	;
	goto L413
L415:
	;
	F_dlfree(m, v1699)
	mBase = m.M
	goto L414
L416:
	;
	v1717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1717 == int32(0) {
		goto L415
	} else {
		goto L417
	}
L417:
	;
	v1721 = F_malloc_usable_size(m, v1699)
	mBase = m.M
	v1724 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1721))
	goto L415
L418:
	;
	{
		m.ExcTag = uint32(v1749)
		m.ExcVals[0] = uint64(v1750)
		m.ExcPending = 1
	}
	v1995 = v1730
	v2008 = v1743
	v2009 = v1744
	v2013 = v1748
	goto L12
L419:
	;
	v1759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1755)), 0, 4)))
	v1760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1759)), 0, 4)))
	if v1760 == int32(0) {
		goto L418
	} else {
		goto L420
	}
L420:
	;
	goto L421
L421:
	;
	F__Z28fil_space_destroy_crypt_dataPP17fil_space_crypt_t(m, v1759)
	mBase = m.M
	v1764 = m.ExcPending
	if v1764 != 0 {
		goto L423
	} else {
		goto L424
	}
L422:
	;
	goto L418
L423:
	;
	m.ExcPending = 0
	m.G0 = v1753
	F__ZSt9terminatev(m)
	mBase = m.M
	v1770 = m.ExcPending
	if v1770 != 0 {
		v1995 = v1730
		v2008 = v1743
		v2009 = v1744
		v2013 = v1748
		goto L12
	} else {
		goto L425
	}
L424:
	;
	goto L422
L425:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L426:
	;
	goto L19
L427:
	;
	v1853 = v1827
	v1854 = v1828
	v1857 = v1831
	v1859 = v1833
	v1862 = v1836
	v1865 = v1839
	v1867 = v1841
	v1868 = v1842
	v1869 = v1843
	v1872 = v1846
	goto L16
L428:
	;
	if v1869 == int32(0) {
		goto L432
	} else {
		goto L433
	}
L429:
	;
	goto L430
L430:
	;
	if v1865 == int32(0) {
		goto L436
	} else {
		goto L437
	}
L431:
	;
	goto L430
L432:
	;
	F_dlfree(m, v1869)
	mBase = m.M
	goto L431
L433:
	;
	v1876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1876 == int32(0) {
		goto L432
	} else {
		goto L434
	}
L434:
	;
	v1880 = F_malloc_usable_size(m, v1869)
	mBase = m.M
	v1883 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1880))
	goto L432
L435:
	;
	v1899 = v1853
	v1900 = v1854
	v1903 = v1857
	v1908 = v1862
	v1913 = v1867
	v1914 = v1868
	v1918 = v1872
	goto L15
L436:
	;
	F_dlfree(m, v1865)
	mBase = m.M
	goto L435
L437:
	;
	v1888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1888 == int32(0) {
		goto L436
	} else {
		goto L438
	}
L438:
	;
	v1892 = F_malloc_usable_size(m, v1865)
	mBase = m.M
	v1895 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1892))
	goto L436
L439:
	;
	if v1908 == int32(0) {
		goto L443
	} else {
		goto L444
	}
L440:
	;
	goto L441
L441:
	;
	v1931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1900)), 180, 1))))
	if v1931 != int32(1) {
		v1948 = v1899
		v1949 = v1900
		v1962 = v1913
		v1963 = v1914
		v1967 = v1918
		goto L14
	} else {
		goto L446
	}
L442:
	;
	goto L441
L443:
	;
	F_dlfree(m, v1908)
	mBase = m.M
	goto L442
L444:
	;
	v1922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1922 == int32(0) {
		goto L443
	} else {
		goto L445
	}
L445:
	;
	v1926 = F_malloc_usable_size(m, v1908)
	mBase = m.M
	v1929 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1926))
	goto L443
L446:
	;
	v1934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1900)), 176, 4)))
	v1935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1934)), 0, 4)))
	if v1935 == int32(0) {
		v1948 = v1899
		v1949 = v1900
		v1962 = v1913
		v1963 = v1914
		v1967 = v1918
		goto L14
	} else {
		goto L447
	}
L447:
	;
	goto L448
L448:
	;
	F__Z28fil_space_destroy_crypt_dataPP17fil_space_crypt_t(m, v1934)
	mBase = m.M
	v1939 = m.ExcPending
	if v1939 != 0 {
		goto L450
	} else {
		goto L451
	}
L449:
	;
	v1948 = v1899
	v1949 = v1900
	v1962 = v1913
	v1963 = v1914
	v1967 = v1918
	goto L14
L450:
	;
	m.ExcPending = 0
	m.G0 = v1900
	F__ZSt9terminatev(m)
	mBase = m.M
	v1945 = m.ExcPending
	if v1945 != 0 {
		v1995 = v1900
		v2008 = v1913
		v2009 = v1914
		v2013 = v1918
		goto L12
	} else {
		goto L452
	}
L451:
	;
	goto L449
L452:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L453:
	;
	v2123 = v1948
	v2124 = v1949
	v2137 = v1962
	goto L5
L454:
	;
	m.G0 = v1974 + int32(16)
	goto L11
L455:
	;
	F__Z15sql_print_errorPKcz(m, int32(8659598), int32(0))
	mBase = m.M
	v1981 = m.ExcPending
	if v1981 != 0 {
		v1995 = v25
		v2008 = v49
		v2009 = v83
		v2013 = v84
		goto L12
	} else {
		goto L458
	}
L456:
	;
	goto L457
L457:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1974)), 0, 4))) = v103
	F__Z15sql_print_errorPKcz(m, int32(8421882), v1974)
	mBase = m.M
	v1986 = m.ExcPending
	if v1986 != 0 {
		v1995 = v25
		v2008 = v49
		v2009 = v83
		v2013 = v84
		goto L12
	} else {
		goto L459
	}
L458:
	;
	v1988 = int32(45)
	goto L454
L459:
	;
	v1988 = int32(37)
	goto L454
L460:
	;
	if v2009 == int32(0) {
		goto L464
	} else {
		goto L465
	}
L461:
	;
	goto L462
L462:
	;
	{
		m.ExcTag = uint32(v2014)
		m.ExcVals[0] = uint64(v2015)
		m.ExcPending = 1
	}
	v2034 = v1995
	v2047 = v2008
	goto L9
L463:
	;
	goto L462
L464:
	;
	F_dlfree(m, v2009)
	mBase = m.M
	goto L463
L465:
	;
	v2021 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2021 == int32(0) {
		goto L464
	} else {
		goto L466
	}
L466:
	;
	v2025 = F_malloc_usable_size(m, v2009)
	mBase = m.M
	v2028 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2025))
	goto L464
L467:
	;
	v2062 = m.G0
	goto L470
L468:
	;
	goto L469
L469:
	;
	if v2047 == int32(0) {
		goto L476
	} else {
		goto L477
	}
L470:
	;
	v2063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2058)), 0, 4)))
	v2064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2063)), 0, 4)))
	v2065 = F__Z18os_file_close_funci(m, v2064)
	mBase = m.M
	v2066 = m.ExcPending
	if v2066 != 0 {
		goto L472
	} else {
		goto L473
	}
L471:
	;
	goto L469
L472:
	;
	m.ExcPending = 0
	m.G0 = v2062
	F__ZSt9terminatev(m)
	mBase = m.M
	v2072 = m.ExcPending
	if v2072 != 0 {
		goto L1
	} else {
		goto L474
	}
L473:
	;
	goto L471
L474:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L475:
	;
	{
		m.ExcTag = uint32(v2053)
		m.ExcVals[0] = uint64(v2054)
		m.ExcPending = 1
	}
	goto L1
L476:
	;
	F_dlfree(m, v2047)
	mBase = m.M
	goto L475
L477:
	;
	v2077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2077 == int32(0) {
		goto L476
	} else {
		goto L478
	}
L478:
	;
	v2081 = F_malloc_usable_size(m, v2047)
	mBase = m.M
	v2084 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2081))
	goto L476
L479:
	;
	v2123 = v2089
	v2124 = v2090
	v2137 = v2103
	goto L5
L480:
	;
	F_dlfree(m, v2104)
	mBase = m.M
	goto L479
L481:
	;
	v2112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2112 == int32(0) {
		goto L480
	} else {
		goto L482
	}
L482:
	;
	v2116 = F_malloc_usable_size(m, v2104)
	mBase = m.M
	v2119 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2116))
	goto L480
L483:
	;
	goto L484
L484:
	;
	v2146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2124)), 188, 4)))
	v2147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2146)), 0, 4)))
	v2148 = F__Z18os_file_close_funci(m, v2147)
	mBase = m.M
	v2149 = m.ExcPending
	if v2149 != 0 {
		goto L486
	} else {
		goto L487
	}
L485:
	;
	v2158 = v2123
	v2159 = v2124
	v2172 = v2137
	goto L4
L486:
	;
	m.ExcPending = 0
	m.G0 = v2124
	F__ZSt9terminatev(m)
	mBase = m.M
	v2155 = m.ExcPending
	if v2155 != 0 {
		goto L1
	} else {
		goto L488
	}
L487:
	;
	goto L485
L488:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L489:
	;
	v2192 = v2158
	v2193 = v2159
	goto L3
L490:
	;
	F_dlfree(m, v2172)
	mBase = m.M
	goto L489
L491:
	;
	v2181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2181 == int32(0) {
		goto L490
	} else {
		goto L492
	}
L492:
	;
	v2185 = F_malloc_usable_size(m, v2172)
	mBase = m.M
	v2188 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2185))
	goto L490
}
func F__ZL23innobase_commit_orderedP3THDb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int64
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int64
	_ = v36
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	v3 = F__ZL16check_trx_existsP3THD(m, l0)
	mBase = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(1433))), 0, 1))))
		if v7 == int32(0) {
			v11 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3, int32(112), 4)))))
			if int32(1) < v11 {
				return
			} else {
				v14 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1434, 1))) = uint8(v14)
				v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 72, 8)))
				if v16 != int64(0) {
					v20 = v3 + int32(1480)
					v22 = v3 + int32(1476)
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397790, 0, 1))))
					if v24 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = int64(0)
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
						if v28 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = int64(0)
						} else {
							v30 = F_thd_get_ha_data(m, l0, int32(27471048))
							mBase = m.M
							if v30 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = int64(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v30 + int32(680)
								v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1192, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v36
							}
						}
					}
					v44 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1436, 1))) = uint8(v44)
				} else {
				}
				F__Z20trx_commit_for_mysqlP5trx_t(m, v3)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return
				} else {
					v48 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1436, 1))) = uint8(v48)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1476, 4))) = v48
					return
				}
			}
		} else {
			v14 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1434, 1))) = uint8(v14)
			v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 72, 8)))
			if v16 != int64(0) {
				v20 = v3 + int32(1480)
				v22 = v3 + int32(1476)
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397790, 0, 1))))
				if v24 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = int64(0)
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
					if v28 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = int64(0)
					} else {
						v30 = F_thd_get_ha_data(m, l0, int32(27471048))
						mBase = m.M
						if v30 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = int64(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v30 + int32(680)
							v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1192, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v36
						}
					}
				}
				v44 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1436, 1))) = uint8(v44)
			} else {
			}
			F__Z20trx_commit_for_mysqlP5trx_t(m, v3)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return
			} else {
				v48 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1436, 1))) = uint8(v48)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1476, 4))) = v48
				return
			}
		}
	}
}
func F__ZL23innobase_create_handlerP10handlertonP11TABLE_SHAREP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int64
	_ = v22
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v109 int32
	_ = v109
	v4, v4__h = 0x0, 0x0
	v6 = m.G0
	v8 = F_alloc_root(m, l2, int32(1624))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 136, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 124, 4))) = v18
			v22 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4))) = v8
			base.MemoryFill(m, v8+int32(144), v18, int32(68))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 232, 8))) = v22
			v40, v40__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v8, int32(216), v40, v40__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 368, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 352, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 332, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 252, 8))) = v22
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 248, 1))) = uint8(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 240, 8))) = int64(8192)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 372, 1))) = uint8(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1064, 8))) = v22
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 392, 8))) = int64(34359738432)
			v61, v61__h = 0xffffffffffffffff, 0x4000000040
			base.Simd_p_v128_store(m, v8, int32(376), v61, v61__h)
			base.Simd_p_v128_store(m, v8, int32(400), v4, v4__h)
			base.Simd_p_v128_store(m, v8, int32(416), v4, v4__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1080, 1))) = uint8(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1084, 4))) = v18
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1088, 1))) = uint8(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1072, 8))) = int64(64)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1120, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1112, 8))) = v22
			base.Simd_p_v128_store(m, v8, int32(1096), v4, v4__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1136, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1144, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1152, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1128, 8))) = v22
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1212, 8))) = int64(2)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1208, 2))) = uint16(v18)
			base.MemoryFill(m, v8+int32(432), v18, int32(632))
			base.Simd_p_v128_store(m, v8, int32(1224), v4, v4__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1620, 1))) = uint8(v18)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1612, 1))) = uint8(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1600, 8))) = int64(2954625805287916766)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1580, 8))) = v22
			v109 = int32(16002992)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1528, 4))) = v109
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1488, 4))) = int32(16003112)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1448, 4))) = v109
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1416, 4))) = int32(16945356)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1300, 4))) = int32(16945500)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1268, 4))) = int32(16945588)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1252, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1240, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16879396)
		} else {
		}
		return v8
	}
}
func F__ZL23innodb_sys_columns_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12610)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18752848)
	return int32(0)
}
func F__ZL23my_xpath_parse_PathExprP11my_xpath_st(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int64
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int64
	_ = v96
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v126 int64
	_ = v126
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int64
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int64
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int64
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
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
	var v231 int64
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int64
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int64
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v314 int32
	_ = v314
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v341 int32
	_ = v341
	var v348, v348__h uint64
	_, _ = v348, v348__h
	var v355 int32
	_ = v355
	var v361 int32
	_ = v361
	var v364 int64
	_ = v364
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v391 int64
	_ = v391
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int64
	_ = v424
	var v426 int32
	_ = v426
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v451 int64
	_ = v451
	var v460 int32
	_ = v460
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v472 int64
	_ = v472
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v494 int64
	_ = v494
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v509 int64
	_ = v509
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v523 int32
	_ = v523
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v546 int64
	_ = v546
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v568 int32
	_ = v568
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v580 int64
	_ = v580
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int64
	_ = v596
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v624 int32
	_ = v624
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v640 int64
	_ = v640
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v652 int64
	_ = v652
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v723 int64
	_ = v723
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v728 int32
	_ = v728
	var v730 int32
	_ = v730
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
	var v740 int32
	_ = v740
	var v742 int64
	_ = v742
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v753 int64
	_ = v753
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v780 int64
	_ = v780
	var v790 int32
	_ = v790
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v800 int32
	_ = v800
	var v810 int64
	_ = v810
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v848 int32
	_ = v848
	v11 = m.G0
	v13 = v11 - int32(1056)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v15 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v18
	goto L3
L2:
	;
	goto L3
L3:
	;
	v20 = F__ZL35my_xpath_parse_RelativeLocationPathP11my_xpath_st(m, l0)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v13 + int32(1056)
	return v848
L5:
	;
	return int32(0)
L6:
	;
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v24
	v848 = int32(1)
	goto L4
L8:
	;
	goto L9
L9:
	;
	v29 = l0 + int32(20)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v30 == int32(47) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v172 = F__Z19check_stack_overrunP3THDlPh(m, v170, int32(16000))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L5
	} else {
		goto L35
	}
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v41
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v45, v46)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L16
	}
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v33 == int32(0) {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v36
	v168 = l0 + int32(56)
	goto L10
L15:
	;
	goto L14
L16:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v51 != int32(47) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v848 = int32(1)
	goto L4
L18:
	;
	if v68 != 0 {
		goto L30
	} else {
		goto L31
	}
L19:
	;
	v76 = F__ZL35my_xpath_parse_RelativeLocationPathP11my_xpath_st(m, l0)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L5
	} else {
		goto L28
	}
L20:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v54 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v56 = l0 + int32(32)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = v57
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v61, v62)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	goto L23
L23:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 4)))
	v68 = F_alloc_root(m, v66, int32(800))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L5
	} else {
		goto L27
	}
L26:
	;
	goto L18
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v78
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v81 == int32(0) {
		goto L17
	} else {
		goto L29
	}
L29:
	;
	v168 = l0 + int32(56)
	goto L10
L30:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v89 = F__ZN4ItemC2EP3THD(m, v68, v88)
	mBase = m.M
	v90 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 96, 4))) = v90
	v92 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 80, 4))) = v92
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 112, 1))) = uint8(v90)
	v96 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 104, 8))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 88, 4))) = v87
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 120, 8))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 84, 4))) = v89 + int32(88)
	v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 68, 2))))
	v108 = v106 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 68, 2))) = uint16(v108)
	v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 70, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 140, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 128, 4))) = v89 + int32(146)
	v116 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 2))) = uint16(v116)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 70, 2))) = uint16(v110)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 144, 2))) = uint16(v92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 352, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 340, 4))) = v89 + int32(358)
	v126 = int64(824633720832)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 132, 8))) = v126
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 356, 2))) = uint16(v92)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 584, 8))) = int64(192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 576, 4))) = v89 + int32(594)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 572, 4))) = v86
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 344, 8))) = v126
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 592, 2))) = uint16(v92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 792, 4))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 788, 4))) = int32(8865624)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 580, 4))) = v92
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 796, 1))) = uint8(v90)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = int32(16698320)
	goto L32
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v68
	v154 = F__ZL35my_xpath_parse_RelativeLocationPathP11my_xpath_st(m, l0)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L5
	} else {
		goto L33
	}
L33:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v156
	if v154 != 0 {
		goto L17
	} else {
		goto L34
	}
L34:
	;
	v168 = l0 + int32(56)
	goto L10
L35:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v172 != 0 {
		v204 = v174
		goto L38
	} else {
		goto L39
	}
L36:
	;
	v716 = int32(1)
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v717 != int32(47) {
		v848 = v716
		goto L4
	} else {
		goto L187
	}
L37:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	switch v466 - int32(100) {
	case 0:
		goto L112
	default:
		goto L113
	case 15:
		goto L114
	}
L38:
	;
	if v204 != int32(36) {
		goto L37
	} else {
		goto L48
	}
L39:
	;
	if v174 != int32(40) {
		v204 = v174
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v177 != 0 {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v178
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v180
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v182, v183)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L5
	} else {
		goto L42
	}
L42:
	;
	v186 = F__ZL21my_xpath_parse_OrExprP11my_xpath_st(m, l0)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L5
	} else {
		goto L43
	}
L43:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v186 == int32(0) {
		v204 = v188
		goto L38
	} else {
		goto L44
	}
L44:
	;
	if v188 != int32(41) {
		v204 = v188
		goto L38
	} else {
		goto L45
	}
L45:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v193 != 0 {
		goto L37
	} else {
		goto L46
	}
L46:
	;
	v195 = l0 + int32(32)
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))) = v196
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 8))) = v198
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v200, v201)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L5
	} else {
		goto L47
	}
L47:
	;
	goto L36
L48:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v208 != 0 {
		goto L37
	} else {
		goto L49
	}
L49:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v210
	v212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v212
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v214, v215)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L5
	} else {
		goto L50
	}
L50:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v218 == int32(0) {
		goto L37
	} else {
		goto L51
	}
L51:
	;
	v222 = l0 + int32(32)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v223 != int32(105) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	if v460 != 0 {
		goto L36
	} else {
		goto L106
	}
L53:
	;
	if v256 != 0 {
		goto L99
	} else {
		goto L100
	}
L54:
	;
	if v223 != int32(64) {
		goto L37
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v264 != 0 {
		goto L37
	} else {
		goto L68
	}
L57:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v228 != 0 {
		goto L37
	} else {
		goto L58
	}
L58:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 8, 4))) = v229
	v231 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 8))) = v231
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v233, v234)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L5
	} else {
		goto L59
	}
L59:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v237 != int32(105) {
		goto L37
	} else {
		goto L60
	}
L60:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v240 != 0 {
		goto L37
	} else {
		goto L61
	}
L61:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 8, 4))) = v241
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 8))) = v243
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v245, v246)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L5
	} else {
		goto L62
	}
L62:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v249
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v251 - v249
	goto L63
L63:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 20, 4)))
	v256 = F_alloc_root(m, v254, int32(160))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L5
	} else {
		goto L67
	}
L66:
	;
	goto L53
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L68:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 8, 4))) = v265
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 8))) = v267
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v269, v270)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L5
	} else {
		goto L69
	}
L69:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v273
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v275 - v273
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 48, 4)))
	if v278 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	v460 = v420
	goto L52
L71:
	;
	if v293 != 0 {
		goto L86
	} else {
		goto L87
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v305 = v304 - v218
	if base.Ui32(v305) <= base.Ui32(int32(32)) {
		goto L81
	} else {
		goto L82
	}
L73:
	;
	v287 = F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler(m, v278, v13+int32(32), v13+int32(28), v13+int32(24))
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L5
	} else {
		goto L74
	}
L74:
	;
	if v287 == int32(0) {
		goto L72
	} else {
		goto L75
	}
L75:
	;
	goto L76
L76:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 20, 4)))
	v293 = F_alloc_root(m, v291, int32(128))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L5
	} else {
		goto L80
	}
L79:
	;
	goto L71
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v218
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v305
	F_my_printf_error(m, int32(1105), int32(8904004), int32(0), v13)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L5
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v218
	F_my_printf_error(m, int32(1105), int32(8910713), int32(0), v13+int32(16))
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L5
	} else {
		goto L85
	}
L84:
	;
	goto L70
L85:
	;
	goto L70
L86:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	v324 = int32(32)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 12, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 24, 4)))
	v328 = int32(0)
	v332 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 12, 4))) = v332
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 10, 1))) = uint8(v328)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 8, 2))) = uint16(v328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = v328
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = int32(16260496)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 28, 4))) = v332
	v348, v348__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v293, v324, v348, v348__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 48, 2))) = uint16(v328)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 68, 8))) = int64(-72057594037927932)
	v355 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 76, 1))) = uint8(v355)
	if v341&int32(4096) != 0 {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v293
	goto L70
L89:
	;
	goto L88
L90:
	;
	v361 = int32(223)
	goto L92
L91:
	;
	v361 = int32(255)
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 20, 4))) = v361
	v364 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 60, 8))) = v364
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 52, 8))) = v364
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 24, 4))) = v367
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 16, 4))) = v293
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 48, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 2320, 4)))
	if v371 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v383 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 80, 4))) = v383
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = int32(16262224)
	v387 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 68, 2))))
	v389 = v387 & int32(-5)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 68, 2))) = uint16(v389)
	v391 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v324)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 112, 4))) = v327
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 108, 1))) = uint8(v383)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 104, 4))) = v328
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 100, 4))) = v328
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 84, 8))) = v391
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
	if v327 == v401 {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 560, 4)))
	v375 = int32(1)
	if base.Ui32(v375) < base.Ui32(v374-v375) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 512, 4))) = v379 + int32(1)
	goto L93
L96:
	;
	v403 = int32(17)
	goto L98
L97:
	;
	v403 = int32(4)
	goto L98
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 124, 4))) = v403
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 120, 4))) = v326
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 116, 4))) = v323
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 96, 4))) = int32(16264000)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 92, 4))) = int32(16263964)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = int32(16263088)
	v414 = v389 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 68, 2))) = uint16(v414)
	goto L89
L99:
	;
	v421 = F__ZN4ItemC2EP3THD(m, v256, v209)
	mBase = m.M
	v422 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 112, 1))) = uint8(v422)
	v424 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 104, 8))) = v424
	v426 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 96, 4))) = v426
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 80, 8))) = v424
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 120, 8))) = v424
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4))) = int32(16362360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 70, 2))) = uint16(v426)
	v436 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 68, 2))))
	v438 = v436 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 68, 2))) = uint16(v438)
	goto L102
L100:
	;
	goto L101
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v256
	v460 = v256
	goto L52
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+int32(128))), 0, 4))) = int32(18769848)
	goto L105
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 140, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 132, 8))) = int64(0)
	v451 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 144, 8))) = v451
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4))) = int32(16419344)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 152, 4))) = int32(16420236)
	goto L101
L105:
	;
	goto L103
L106:
	;
	goto L37
L107:
	;
	if v481 != 0 {
		goto L183
	} else {
		goto L184
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v690
	goto L36
L109:
	;
	v680 = int32(0)
	if v617 == v680 {
		v690 = v680
		goto L108
	} else {
		goto L178
	}
L110:
	;
	v637 = l0 + int32(32)
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 8, 4))) = v638
	v640 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 0, 8))) = v640
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v642, v643)
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L5
	} else {
		goto L162
	}
L111:
	;
	v848 = int32(0)
	goto L4
L112:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v593 != 0 {
		goto L111
	} else {
		goto L150
	}
L113:
	;
	if v466 != int32(71) {
		goto L111
	} else {
		goto L122
	}
L114:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v469 != 0 {
		goto L111
	} else {
		goto L115
	}
L115:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v470
	v472 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v472
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v474, v475)
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L5
	} else {
		goto L116
	}
L116:
	;
	goto L117
L117:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 20, 4)))
	v481 = F_alloc_root(m, v479, int32(84))
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L5
	} else {
		goto L121
	}
L120:
	;
	goto L107
L121:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L122:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v491 != 0 {
		goto L111
	} else {
		goto L123
	}
L123:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v492
	v494 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v494
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v496, v497)
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L5
	} else {
		goto L124
	}
L124:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v500 != int32(40) {
		goto L111
	} else {
		goto L125
	}
L125:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v503 != 0 {
		goto L111
	} else {
		goto L126
	}
L126:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v506 = l0 + int32(32)
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4))) = v507
	v509 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 8))) = v509
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v511, v512)
	mBase = m.M
	v514 = m.ExcPending
	if v514 != 0 {
		goto L5
	} else {
		goto L127
	}
L127:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 12, 4)))
	if v515 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v574 != int32(41) {
		goto L111
	} else {
		goto L145
	}
L129:
	;
	v568 = int32(0)
	goto L128
L130:
	;
	goto L131
L131:
	;
	v523 = v13 + int32(32)
	v528 = int32(0)
	goto L133
L132:
	;
	v561 = v528 + int32(1)
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 8, 4)))
	if base.Ui32(v561) < base.Ui32(v562) {
		goto L111
	} else {
		goto L144
	}
L133:
	;
	v532 = F__ZL21my_xpath_parse_OrExprP11my_xpath_st(m, l0)
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L5
	} else {
		goto L135
	}
L134:
	;
	v568 = v528 + int32(1)
	goto L128
L135:
	;
	if v532 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 8, 4)))
	if base.Ui32(v536) <= base.Ui32(v528) {
		v568 = v528
		goto L128
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 4))) = v538
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v540 != int32(44) {
		goto L132
	} else {
		goto L140
	}
L139:
	;
	goto L111
L140:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v543 != 0 {
		goto L132
	} else {
		goto L141
	}
L141:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4))) = v544
	v546 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 8))) = v546
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v548, v549)
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L5
	} else {
		goto L142
	}
L142:
	;
	v555 = v528 + int32(1)
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 12, 4)))
	if base.Ui32(v555) < base.Ui32(v556) {
		v523 = v523 + int32(4)
		v528 = v555
		goto L133
	} else {
		goto L143
	}
L143:
	;
	goto L134
L144:
	;
	v568 = v561
	goto L128
L145:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v577 != 0 {
		goto L111
	} else {
		goto L146
	}
L146:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4))) = v578
	v580 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 8))) = v580
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v582, v583)
	mBase = m.M
	v585 = m.ExcPending
	if v585 != 0 {
		goto L5
	} else {
		goto L147
	}
L147:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 16, 4)))
	v589 = m.T0[v588].(func(*base.Module, int32, int32, int32) int32)(m, l0, v13+int32(32), v568)
	mBase = m.M
	v590 = m.ExcPending
	if v590 != 0 {
		goto L5
	} else {
		goto L148
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v589
	if v589 != 0 {
		goto L36
	} else {
		goto L149
	}
L149:
	;
	v848 = int32(0)
	goto L4
L150:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v594
	v596 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v596
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v598, v599)
	mBase = m.M
	v601 = m.ExcPending
	if v601 != 0 {
		goto L5
	} else {
		goto L151
	}
L151:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v604 == int32(46) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v607 == int32(0) {
		goto L110
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 20, 4)))
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v612 = v611 - v603
	v613 = F_strmake_root(m, v610, v603, v612)
	mBase = m.M
	v614 = m.ExcPending
	if v614 != 0 {
		goto L5
	} else {
		goto L156
	}
L155:
	;
	goto L154
L156:
	;
	goto L157
L157:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 20, 4)))
	v617 = F_alloc_root(m, v615, int32(96))
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		goto L5
	} else {
		goto L161
	}
L160:
	;
	goto L109
L161:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L162:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v646 != int32(100) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 20, 4)))
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v660 = v659 - v603
	v661 = F_strmake_root(m, v658, v603, v660)
	mBase = m.M
	v662 = m.ExcPending
	if v662 != 0 {
		goto L5
	} else {
		goto L167
	}
L164:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v649 != 0 {
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 8, 4))) = v650
	v652 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 0, 8))) = v652
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v654, v655)
	mBase = m.M
	v657 = m.ExcPending
	if v657 != 0 {
		goto L5
	} else {
		goto L166
	}
L166:
	;
	goto L163
L167:
	;
	goto L168
L168:
	;
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 20, 4)))
	v665 = F_alloc_root(m, v663, int32(96))
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	v673 = int32(0)
	if v665 == v673 {
		v690 = v673
		goto L108
	} else {
		goto L173
	}
L170:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v672 = m.ExcPending
	if v672 != 0 {
		goto L5
	} else {
		goto L172
	}
L171:
	;
	goto L169
L172:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L173:
	;
	if v661 != 0 {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v677 = v660
	goto L176
L175:
	;
	v677 = int32(0)
	goto L176
L176:
	;
	v678 = F__ZN10Item_floatC2EP3THDPKcm(m, v665, v602, v661, v677)
	mBase = m.M
	v679 = m.ExcPending
	if v679 != 0 {
		goto L5
	} else {
		goto L177
	}
L177:
	;
	v690 = v678
	goto L108
L178:
	;
	if v613 != 0 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v684 = v612
	goto L181
L180:
	;
	v684 = int32(0)
	goto L181
L181:
	;
	v685 = F__ZN8Item_intC2EP3THDPKcm(m, v617, v602, v613, v684)
	mBase = m.M
	v686 = m.ExcPending
	if v686 != 0 {
		goto L5
	} else {
		goto L182
	}
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v685
	goto L36
L183:
	;
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v702 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v481, v693, v694+int32(1), v697-v694-int32(2), v701)
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L5
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v481
	goto L36
L186:
	;
	goto L185
L187:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v720 != 0 {
		v848 = v716
		goto L4
	} else {
		goto L188
	}
L188:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v721
	v723 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v723
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v725, v726)
	mBase = m.M
	v728 = m.ExcPending
	if v728 != 0 {
		goto L5
	} else {
		goto L189
	}
L189:
	;
	v730 = l0 + int32(32)
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 4)))
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 96, 4)))
	v734 = m.T0[v733].(func(*base.Module, int32) int32)(m, v731)
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L5
	} else {
		goto L190
	}
L190:
	;
	if v734 != int32(18557948) {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(1)
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = v740
	v742 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8))) = v742
	v848 = int32(0)
	goto L4
L192:
	;
	goto L193
L193:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v745
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v747 != int32(47) {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v842 = F__ZL35my_xpath_parse_RelativeLocationPathP11my_xpath_st(m, l0)
	mBase = m.M
	v843 = m.ExcPending
	if v843 != 0 {
		goto L5
	} else {
		goto L206
	}
L195:
	;
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v750 != 0 {
		goto L194
	} else {
		goto L196
	}
L196:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 8, 4))) = v751
	v753 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 0, 8))) = v753
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v29, v755, v756)
	mBase = m.M
	v758 = m.ExcPending
	if v758 != 0 {
		goto L5
	} else {
		goto L197
	}
L197:
	;
	goto L198
L198:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 20, 4)))
	v762 = F_alloc_root(m, v760, int32(800))
	mBase = m.M
	v763 = m.ExcPending
	if v763 != 0 {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	if v762 != 0 {
		goto L203
	} else {
		goto L204
	}
L200:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v769 = m.ExcPending
	if v769 != 0 {
		goto L5
	} else {
		goto L202
	}
L201:
	;
	goto L199
L202:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L203:
	;
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v773 = F__ZN4ItemC2EP3THD(m, v762, v772)
	mBase = m.M
	v774 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 96, 4))) = v774
	v776 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 80, 4))) = v776
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 112, 1))) = uint8(v774)
	v780 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 104, 8))) = v780
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 88, 4))) = v771
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 120, 8))) = v780
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 84, 4))) = v773 + int32(88)
	v790 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 68, 2))))
	v792 = v790 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 68, 2))) = uint16(v792)
	v794 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 70, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 140, 4))) = v776
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 128, 4))) = v773 + int32(146)
	v800 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 8, 2))) = uint16(v800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 70, 2))) = uint16(v794)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 144, 2))) = uint16(v776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 352, 4))) = v776
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 340, 4))) = v773 + int32(358)
	v810 = int64(824633720832)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 132, 8))) = v810
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 356, 2))) = uint16(v776)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 584, 8))) = int64(192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 576, 4))) = v773 + int32(594)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 572, 4))) = v770
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 344, 8))) = v810
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 592, 2))) = uint16(v776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 792, 4))) = v774
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 788, 4))) = int32(8865624)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 580, 4))) = v776
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 796, 1))) = uint8(v774)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 0, 4))) = int32(16698320)
	goto L205
L204:
	;
	goto L205
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v762
	goto L194
L206:
	;
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v844
	v848 = v842
	goto L4
}
