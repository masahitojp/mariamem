package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___unlock(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if int32(0) <= v3 {
	} else {
		for {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v12 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v8, v8+int32(2147483647))
			if v8 != v12 {
				continue
			} else {
				break
			}
			break
		}
		if v8 == int32(-2147483647) {
		} else {
			F___wasilibc_futex_wake_wasix(m, l0, int32(1))
			mBase = m.M
		}
	}
	return
}
func F___unlockfile(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v4 = l0 + int32(72)
	for {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v8 = int32(0)
		v10 = base.AtomicRmwCmpxchg32(m, v4, v8, v7, v8)
		if v7 != v10 {
			continue
		} else {
			break
		}
		break
	}
	if v7&int32(1073741824) != 0 {
		F___wasilibc_futex_wake_wasix(m, v4, int32(1))
		mBase = m.M
	} else {
	}
	return
}
func F_unpack_dirname(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v464 int64
	_ = v464
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v512 int32
	_ = v512
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v561 int32
	_ = v561
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v579 int32
	_ = v579
	var v583 int64
	_ = v583
	var v598 int32
	_ = v598
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v635 int32
	_ = v635
	var v643 int32
	_ = v643
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v675 int32
	_ = v675
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v687 int64
	_ = v687
	var v689 int32
	_ = v689
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v716 int32
	_ = v716
	var v721 int32
	_ = v721
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v788 int32
	_ = v788
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v829 int64
	_ = v829
	var v831 int32
	_ = v831
	var v837 int32
	_ = v837
	var v839 int64
	_ = v839
	var v847 int32
	_ = v847
	var v850 int32
	_ = v850
	var v861 int32
	_ = v861
	var v870 int32
	_ = v870
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v889 int32
	_ = v889
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v903 int32
	_ = v903
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v912 int32
	_ = v912
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v940 int32
	_ = v940
	var v957 int32
	_ = v957
	var v974 int32
	_ = v974
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v991 int32
	_ = v991
	var v995 int32
	_ = v995
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1017 int32
	_ = v1017
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1089 int32
	_ = v1089
	var v1097 int32
	_ = v1097
	var v1113 int32
	_ = v1113
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1121 int32
	_ = v1121
	var v1123 int32
	_ = v1123
	var v1138 int32
	_ = v1138
	var v1162 int32
	_ = v1162
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1243 int32
	_ = v1243
	var v1267 int32
	_ = v1267
	var v1268 int32
	_ = v1268
	var v1269 int32
	_ = v1269
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1277 int32
	_ = v1277
	var v1280 int32
	_ = v1280
	var v1283 int32
	_ = v1283
	var v1286 int32
	_ = v1286
	var v1299 int32
	_ = v1299
	var v1301 int32
	_ = v1301
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1317 int32
	_ = v1317
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1323 int32
	_ = v1323
	var v1324 int32
	_ = v1324
	var v1328 int32
	_ = v1328
	var v1331 int32
	_ = v1331
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1337 int32
	_ = v1337
	var v1343 int32
	_ = v1343
	var v1345 int32
	_ = v1345
	var v1348 int32
	_ = v1348
	var v1352 int32
	_ = v1352
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1359 int32
	_ = v1359
	var v1360 int32
	_ = v1360
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1367 int32
	_ = v1367
	var v1368 int32
	_ = v1368
	var v1372 int32
	_ = v1372
	var v1375 int32
	_ = v1375
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1383 int32
	_ = v1383
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1391 int32
	_ = v1391
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1399 int32
	_ = v1399
	var v1400 int32
	_ = v1400
	var v1403 int32
	_ = v1403
	var v1410 int32
	_ = v1410
	var v1411 int32
	_ = v1411
	var v1417 int32
	_ = v1417
	var v1418 int32
	_ = v1418
	var v1419 int32
	_ = v1419
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1428 int32
	_ = v1428
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1446 int32
	_ = v1446
	var v1460 int32
	_ = v1460
	var v1465 int32
	_ = v1465
	var v1468 int32
	_ = v1468
	var v1478 int32
	_ = v1478
	var v1479 int32
	_ = v1479
	var v1485 int32
	_ = v1485
	var v1487 int32
	_ = v1487
	var v1491 int32
	_ = v1491
	var v1492 int32
	_ = v1492
	var v1495 int32
	_ = v1495
	var v1497 int32
	_ = v1497
	var v1501 int32
	_ = v1501
	var v1503 int32
	_ = v1503
	var v1504 int32
	_ = v1504
	var v1510 int32
	_ = v1510
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1520 int32
	_ = v1520
	var v1522 int32
	_ = v1522
	var v1529 int32
	_ = v1529
	var v1535 int32
	_ = v1535
	var v1536 int32
	_ = v1536
	var v1537 int32
	_ = v1537
	var v1539 int32
	_ = v1539
	var v1545 int32
	_ = v1545
	var v1546 int32
	_ = v1546
	var v1558 int32
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1562 int32
	_ = v1562
	var v1568 int32
	_ = v1568
	var v1571 int32
	_ = v1571
	var v1575 int32
	_ = v1575
	var v1582 int32
	_ = v1582
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1593 int32
	_ = v1593
	var v1594 int32
	_ = v1594
	var v1607 int32
	_ = v1607
	var v1614 int32
	_ = v1614
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1624 int32
	_ = v1624
	var v1625 int32
	_ = v1625
	var v1626, v1626__h uint64
	_, _ = v1626, v1626__h
	var v1629 int32
	_ = v1629
	var v1634 int32
	_ = v1634
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1641 int32
	_ = v1641
	var v1647 int32
	_ = v1647
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1653 int32
	_ = v1653
	var v1658 int32
	_ = v1658
	var v1659 int32
	_ = v1659
	var v1661 int32
	_ = v1661
	var v1662 int32
	_ = v1662
	var v1665 int32
	_ = v1665
	var v1666 int32
	_ = v1666
	var v1667 int32
	_ = v1667
	var v1671 int32
	_ = v1671
	var v1676 int32
	_ = v1676
	var v1683 int32
	_ = v1683
	var v1684 int32
	_ = v1684
	var v1685 int32
	_ = v1685
	var v1688 int32
	_ = v1688
	var v1692 int32
	_ = v1692
	var v1694 int32
	_ = v1694
	var v1698 int32
	_ = v1698
	var v1700 int32
	_ = v1700
	var v1704 int32
	_ = v1704
	var v1706 int32
	_ = v1706
	var v1708 int32
	_ = v1708
	var v1713 int32
	_ = v1713
	var v1725 int32
	_ = v1725
	var v1739 int32
	_ = v1739
	var v1750 int32
	_ = v1750
	var v1751 int32
	_ = v1751
	var v1752 int32
	_ = v1752
	var v1754 int32
	_ = v1754
	var v1758 int32
	_ = v1758
	var v1759 int32
	_ = v1759
	var v1763 int32
	_ = v1763
	var v1768 int32
	_ = v1768
	var v1770 int32
	_ = v1770
	v24 = m.G0
	v26 = v24 - int32(528)
	m.G0 = v26
	v28 = F_normalize_dirname(m, v26, l1)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v32 != int32(126) {
		v1725 = l0
		v1739 = v26
		goto L3
	} else {
		goto L4
	}
L3:
	;
	goto L324
L4:
	;
	v36 = v26 | int32(1)
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	if v38 == int32(47) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558)), 0, 4)))
	if v1568 == int32(0) {
		v1725 = v1545
		v1739 = v1559
		goto L3
	} else {
		goto L287
	}
L6:
	;
	v1545 = l0
	v1546 = v36
	v1558 = int32(18893928)
	v1559 = v26
	v1562 = v28
	goto L5
L7:
	;
	goto L8
L8:
	;
	v41 = int32(47)
	v42 = F___strchrnul(m, v36, v41)
	mBase = m.M
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if v44 == v41 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v48 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v48 = v42
	goto L12
L11:
	;
	v48 = int32(0)
	goto L12
L12:
	;
	goto L9
L13:
	;
	v51 = F_strlen(m, v36)
	mBase = m.M
	goto L16
L14:
	;
	v53 = v48
	goto L15
L15:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	v55 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v55)
	v57 = m.G0
	v59 = v57 - int32(16)
	m.G0 = v59
	v61 = m.G0
	v63 = v61 - int32(80)
	m.G0 = v63
	v66 = v59 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v55
	v69 = int32(1)
	v71 = v63 + int32(76)
	goto L18
L16:
	;
	v53 = v51 + v36
	goto L15
L17:
	;
	v88 = F_fopen(m, int32(8660191), int32(8660004))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L1
	} else {
		goto L30
	}
L18:
	;
	v75 = m.G1
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(4))), 0, 4)))
	if v71 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L17
L21:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 36, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v79
	goto L23
L22:
	;
	goto L23
L23:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 36, 1))) = uint8(v69)
	goto L20
L24:
	;
	m.G0 = v1510 + int32(80)
	v1529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1522)), 12, 4)))
	m.G0 = v1522 + int32(16)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1504)), 0, 1))) = uint8(v1516)
	v1535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919028, 0, 4)))
	if v1535 != 0 {
		goto L282
	} else {
		goto L283
	}
L25:
	;
	v1501 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1501)), 0, 4))) = v1487
	v1503 = v1478
	v1504 = v1479
	v1510 = v1485
	v1516 = v1491
	v1517 = v1492
	v1520 = v1495
	v1522 = v1497
	goto L24
L26:
	;
	v1460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 76, 4)))
	if base.Ui32(v1460) <= base.Ui32(int32(2)) {
		goto L275
	} else {
		goto L276
	}
L27:
	;
	v1446 = v1430
	goto L26
L28:
	;
	v1428 = F_fclose(m, v1243)
	mBase = m.M
	v1429 = m.ExcPending
	if v1429 != 0 {
		goto L1
	} else {
		goto L273
	}
L29:
	;
	v1419 = m.G1
	v1420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1419)), 0, 4)))
	v1421 = v1420
	goto L28
L30:
	;
	if v88 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	goto L34
L32:
	;
	goto L33
L33:
	;
	v1417 = m.G1
	v1418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1417)), 0, 4)))
	v1446 = v1418
	goto L26
L34:
	;
	v114 = m.G0
	v116 = v114 - int32(16)
	m.G0 = v116
	v118 = int32(1)
	v120 = v116 + int32(12)
	goto L38
L35:
	;
	v554 = F_fclose(m, v88)
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L1
	} else {
		goto L126
	}
L36:
	;
	goto L35
L37:
	;
	v135 = F_getline(m, v88)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L1
	} else {
		goto L45
	}
L38:
	;
	v124 = m.G1
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(4))), 0, 4)))
	if v120 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L37
L41:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 36, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v128
	goto L43
L42:
	;
	goto L43
L43:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 36, 1))) = uint8(v118)
	goto L40
L44:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 4)))
	if base.Ui32(v495) <= base.Ui32(int32(2)) {
		goto L102
	} else {
		goto L103
	}
L45:
	;
	if int32(0) <= v135 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v141 = v135
	goto L49
L47:
	;
	goto L48
L48:
	;
	v433 = m.G1
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 72, 4)))
	if v436 < int32(0) {
		goto L90
	} else {
		goto L91
	}
L49:
	;
	v162 = int32(18919060)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919060, 0, 4)))
	v165 = int32(1)
	v167 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+v141-v165)), 0, 1))) = uint8(v167)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919060, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919032, 0, 4))) = v171
	v175 = int32(58)
	v176 = F___strchrnul(m, v171+v165, v175)
	mBase = m.M
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
	if v178 == v175 {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	goto L48
L51:
	;
	v406 = F_getline(m, v88)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L1
	} else {
		goto L86
	}
L52:
	;
	if v182 == int32(0) {
		goto L51
	} else {
		goto L56
	}
L53:
	;
	v182 = v176
	goto L55
L54:
	;
	v182 = v167
	goto L55
L55:
	;
	goto L52
L56:
	;
	v185 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))) = uint8(v185)
	v189 = v182 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919036, 0, 4))) = v189
	v191 = int32(58)
	v192 = F___strchrnul(m, v189, v191)
	mBase = m.M
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
	if v194 == v191 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v198 == int32(0) {
		goto L51
	} else {
		goto L61
	}
L58:
	;
	v198 = v192
	goto L60
L59:
	;
	v198 = v185
	goto L60
L60:
	;
	goto L57
L61:
	;
	v201 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))) = uint8(v201)
	v205 = v198 + int32(1)
	v206 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 1, 1))))
	v208 = v206 - int32(48)
	if base.Ui32(v208) <= base.Ui32(int32(9)) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v213 = v205
	v216 = v208
	v220 = v201
	goto L65
L63:
	;
	v246 = v205
	v253 = v201
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919040, 0, 4))) = v253
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))))
	if v269 != int32(58) {
		goto L51
	} else {
		goto L68
	}
L65:
	;
	v234 = int32(10)
	v236 = v220*v234 + v216
	v238 = v213 + int32(1)
	v239 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))))
	v241 = v239 - int32(48)
	if base.Ui32(v241) < base.Ui32(v234) {
		v213 = v238
		v216 = v241
		v220 = v236
		goto L65
	} else {
		goto L67
	}
L66:
	;
	v246 = v238
	v253 = v236
	goto L64
L67:
	;
	goto L66
L68:
	;
	v272 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))) = uint8(v272)
	v276 = v246 + int32(1)
	v277 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 1, 1))))
	v279 = v277 - int32(48)
	if base.Ui32(v279) <= base.Ui32(int32(9)) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v284 = v279
	v287 = v272
	v291 = v276
	goto L72
L70:
	;
	v320 = v272
	v324 = v276
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919044, 0, 4))) = v320
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))))
	if v340 != int32(58) {
		goto L51
	} else {
		goto L75
	}
L72:
	;
	v305 = int32(10)
	v307 = v287*v305 + v284
	v309 = v291 + int32(1)
	v310 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))))
	v312 = v310 - int32(48)
	if base.Ui32(v312) < base.Ui32(v305) {
		v284 = v312
		v287 = v307
		v291 = v309
		goto L72
	} else {
		goto L74
	}
L73:
	;
	v320 = v307
	v324 = v309
	goto L71
L74:
	;
	goto L73
L75:
	;
	v343 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))) = uint8(v343)
	v347 = v324 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919048, 0, 4))) = v347
	v349 = int32(58)
	v350 = F___strchrnul(m, v347, v349)
	mBase = m.M
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))))
	if v352 == v349 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v356 == int32(0) {
		goto L51
	} else {
		goto L80
	}
L77:
	;
	v356 = v350
	goto L79
L78:
	;
	v356 = v343
	goto L79
L79:
	;
	goto L76
L80:
	;
	v359 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))) = uint8(v359)
	v363 = v356 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919052, 0, 4))) = v363
	v365 = int32(58)
	v366 = F___strchrnul(m, v363, v365)
	mBase = m.M
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 1))))
	if v368 == v365 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	if v372 == int32(0) {
		goto L51
	} else {
		goto L85
	}
L82:
	;
	v372 = v366
	goto L84
L83:
	;
	v372 = v359
	goto L84
L84:
	;
	goto L81
L85:
	;
	v375 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))) = uint8(v375)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919056, 0, 4))) = v372 + int32(1)
	v474 = int32(18919032)
	v494 = v375
	goto L44
L86:
	;
	if int32(0) <= v406 {
		v141 = v406
		goto L49
	} else {
		goto L87
	}
L87:
	;
	goto L50
L88:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919060, 0, 4)))
	if v453 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L89:
	;
	goto L88
L90:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v445 = v439
	goto L89
L91:
	;
	goto L92
L92:
	;
	v440 = F___lockfile(m, v88)
	mBase = m.M
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	if v440 == int32(0) {
		v445 = v441
		goto L89
	} else {
		goto L93
	}
L93:
	;
	F___unlockfile(m, v88)
	mBase = m.M
	v445 = v441
	goto L89
L94:
	;
	v467 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919060, 0, 4))) = v467
	if int32(base.Ui32(v445)>>(uint(int32(5))%32))&int32(1) != 0 {
		goto L98
	} else {
		goto L99
	}
L95:
	;
	F_dlfree(m, v453)
	mBase = m.M
	goto L94
L96:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v457 == int32(0) {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v461 = F_malloc_usable_size(m, v453)
	mBase = m.M
	v464 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v461))
	goto L95
L98:
	;
	v470 = v451
	goto L100
L99:
	;
	v470 = v467
	goto L100
L100:
	;
	v474 = int32(0)
	v494 = v470
	goto L44
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v474
	if v494 != 0 {
		goto L108
	} else {
		goto L109
	}
L102:
	;
	v500 = m.G1
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+int32(4))), 0, 4)))
	goto L106
L103:
	;
	goto L104
L104:
	;
	goto L101
L106:
	;
	goto L107
L107:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 36, 1))) = uint8(v495)
	goto L104
L108:
	;
	v512 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4))) = v494
	goto L110
L109:
	;
	goto L110
L110:
	;
	m.G0 = v116 + int32(16)
	if v494 != 0 {
		v553 = v494
		goto L36
	} else {
		goto L111
	}
L111:
	;
	v517 = int32(0)
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if v518 == v517 {
		v553 = v517
		goto L36
	} else {
		goto L112
	}
L112:
	;
	if v36 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 4)))
	v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 1))))
	v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if v525 == int32(0) {
		v548 = v524
		v549 = v525
		goto L117
	} else {
		goto L118
	}
L114:
	;
	goto L115
L115:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 8, 4)))
	if v551 != 0 {
		goto L34
	} else {
		goto L125
	}
L116:
	;
	if v549-v548 != 0 {
		goto L34
	} else {
		goto L124
	}
L117:
	;
	goto L116
L118:
	;
	if v524 != v525 {
		v548 = v524
		v549 = v525
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v529 = int32(1)
	v533 = v36 + v529
	v534 = v521 + v529
	goto L120
L120:
	;
	v537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))))
	v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 0, 1))))
	if v538 == int32(0) {
		v548 = v537
		v549 = v538
		goto L117
	} else {
		goto L122
	}
L121:
	;
	v548 = v537
	v549 = v538
	goto L117
L122:
	;
	v541 = int32(1)
	if v537 == v538 {
		v533 = v533 + v541
		v534 = v534 + v541
		goto L120
	} else {
		goto L123
	}
L123:
	;
	goto L121
L124:
	;
	v553 = v517
	goto L36
L125:
	;
	v553 = v517
	goto L36
L126:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if v556 != 0 {
		v1446 = v553
		goto L26
	} else {
		goto L127
	}
L127:
	;
	switch v553 - int32(44) {
	case 0, 10:
		goto L128
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto L129
	default:
		goto L130
	}
L128:
	;
	v579 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63-int32(-64))), 0, 4))) = v579
	v583 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(56))), 0, 8))) = v583
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(48))), 0, 8))) = v583
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 40, 8))) = v583
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 32, 8))) = v583
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 23, 4))) = v579
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 8))) = v583
	v598 = base.B2i32(v36 == v579)
	if v36 == v579 {
		goto L139
	} else {
		goto L140
	}
L129:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 76, 4)))
	if base.Ui32(v561) <= base.Ui32(int32(2)) {
		goto L133
	} else {
		goto L134
	}
L130:
	;
	if v553 == int32(0) {
		goto L128
	} else {
		goto L131
	}
L131:
	;
	goto L129
L132:
	;
	v1478 = l0
	v1479 = v53
	v1485 = v63
	v1487 = v553
	v1491 = v54
	v1492 = v26
	v1495 = v28
	v1497 = v59
	goto L25
L133:
	;
	v566 = m.G1
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566+int32(4))), 0, 4)))
	goto L137
L134:
	;
	goto L135
L135:
	;
	goto L132
L137:
	;
	goto L138
L138:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 36, 1))) = uint8(v561)
	goto L135
L139:
	;
	v606 = int32(0)
	v608 = v63 + int32(26)
	goto L142
L140:
	;
	v643 = v36
	goto L141
L141:
	;
	v662 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4))) = v662
	v665 = v63 + int32(32)
	v667 = v63 + int32(12)
	v668 = m.G0
	v670 = v668 + int32(-64)
	m.G0 = v670
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 56, 4))) = v598
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 52, 4))) = int32(2)
	v675 = int32(256)
	v678 = F_memchr(m, v643, v662, v675)
	mBase = m.M
	if v678 != 0 {
		goto L146
	} else {
		goto L147
	}
L142:
	;
	v628 = v608 - int32(1)
	v629 = int32(10)
	v630 = base.I32_div_u_s(v606, v629)
	v635 = v606 - v630*v629 | int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 1))) = uint8(v635)
	if base.Ui32(int32(9)) < base.Ui32(v606) {
		v606 = v630
		v608 = v628
		goto L142
	} else {
		goto L144
	}
L143:
	;
	v643 = v628
	goto L141
L144:
	;
	goto L143
L145:
	;
	v681 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 60, 4))) = v680 + v681
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 16, 4))) = v643
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 12, 4))) = int32(12)
	v687 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 24, 8))) = v687
	v689 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 8, 4))) = v668 + int32(-12)
	v693 = F_strlen(m, v643)
	mBase = m.M
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 4)))
	v695 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 0, 4))) = v695
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 44, 8))) = v687
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 36, 8))) = int64(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 20, 4))) = v693 + v681
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 32, 4))) = v668 + int32(-56)
	base.MemoryFill(m, v665, v695, int32(36))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 4))) = int32(2)
	v716 = F_socket(m, int32(3), int32(8193), v695)
	mBase = m.M
	if v716 < v695 {
		v1243 = v695
		goto L149
	} else {
		goto L150
	}
L146:
	;
	v680 = v678 - v643
	goto L148
L147:
	;
	v680 = v675
	goto L148
L148:
	;
	goto L145
L149:
	;
	m.G0 = v670 - int32(-64)
	if v1243 == int32(0) {
		goto L220
	} else {
		goto L221
	}
L150:
	;
	v721 = v716
	goto L154
L151:
	;
	v1243 = int32(0)
	goto L149
L152:
	;
	v1213 = F_fclose(m, v743)
	mBase = m.M
	v1214 = m.ExcPending
	if v1214 != 0 {
		goto L1
	} else {
		goto L219
	}
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 4))) = int32(29)
	goto L152
L154:
	;
	v743 = F___fdopen(m, v721, int32(8537406))
	mBase = m.M
	v744 = m.ExcPending
	if v744 != 0 {
		goto L1
	} else {
		goto L156
	}
L155:
	;
	v986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 0, 4)))
	if v986 != 0 {
		goto L209
	} else {
		goto L210
	}
L156:
	;
	if v743 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v747 = F___wrap_close(m, v721)
	mBase = m.M
	goto L151
L158:
	;
	goto L159
L159:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 60, 4)))
	if int32(256) < v748 {
		v1243 = v743
		goto L149
	} else {
		goto L160
	}
L160:
	;
	v753 = F_connect(m, v721, int32(13680294), int32(24))
	mBase = m.M
	if v753 < int32(0) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 4)))
	switch v756 - int32(2) {
	case 0, 12:
		goto L164
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L152
	default:
		goto L165
	}
L162:
	;
	goto L163
L163:
	;
	v762 = m.G0
	v764 = v762 - int32(128)
	m.G0 = v764
	v767 = v668 + int32(-40)
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 8, 4)))
	if v768 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 4))) = v694
	v1243 = v743
	goto L149
L165:
	;
	if v756 != int32(44) {
		goto L152
	} else {
		goto L166
	}
L166:
	;
	goto L164
L167:
	;
	m.G0 = v764 + int32(128)
	if v889 < int32(0) {
		goto L152
	} else {
		goto L194
	}
L168:
	;
	v771 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 4))) = int32(28)
	v889 = int32(-1)
	goto L167
L169:
	;
	goto L170
L170:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 12, 4)))
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 0, 4)))
	if v776 == int32(0) {
		goto L173
	} else {
		goto L174
	}
L171:
	;
	v881 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 0, 4))) = int32(65535)
	v889 = int32(-1)
	goto L167
L172:
	;
	if v875 != 0 {
		goto L191
	} else {
		goto L192
	}
L173:
	;
	v781 = F___wasi_sock_send(m, v721, v768, v775, v764+int32(124))
	mBase = m.M
	v875 = v781
	goto L172
L174:
	;
	goto L175
L175:
	;
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 4, 4)))
	base.MemoryFill(m, v764+int32(14), int32(0), int32(110))
	v788 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 2))))
	if base.Ui32(v782) < base.Ui32(int32(16)) {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	v870 = m.Wasix_32v1.Sock_send_to(m, v721, v768, v775, int32(0), v764+int32(14), v764+int32(124))
	mBase = m.M
	v875 = v870 & int32(65535)
	goto L172
L177:
	;
	if base.Ui32(v782) < base.Ui32(int32(32)) {
		goto L181
	} else {
		goto L182
	}
L178:
	;
	if v788&int32(65535) != int32(1) {
		goto L177
	} else {
		goto L179
	}
L179:
	;
	v795 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 14, 1))) = uint8(v795)
	v797 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 2, 2))))
	v798 = int32(8)
	v804 = (v797<<(uint(v798)%32) | int32(base.Ui32(v797)>>(uint(v798)%32))) & int32(65535)
	goto L180
L180:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 16, 2))) = uint16(v804)
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 18, 4))) = v806
	goto L176
L181:
	;
	if base.Ui32(v782) < base.Ui32(int32(3)) {
		goto L171
	} else {
		goto L185
	}
L182:
	;
	if v788&int32(65535) != int32(2) {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v814 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 14, 1))) = uint8(v814)
	v816 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 2, 2))))
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 4, 4)))
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 24, 4)))
	v819 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 38, 4))) = base.I32_rotr(v818, v819)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 34, 4))) = base.I32_rotr(v817, v819)
	v829 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776+v819)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+int32(26))), 0, 8))) = v829
	v831 = int32(8)
	v837 = (v816<<(uint(v831)%32) | int32(base.Ui32(v816)>>(uint(v831)%32))) & int32(65535)
	goto L184
L184:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 16, 2))) = uint16(v837)
	v839 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 18, 8))) = v839
	goto L176
L185:
	;
	if v788&int32(65535) != int32(3) {
		goto L171
	} else {
		goto L186
	}
L186:
	;
	v847 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 14, 1))) = uint8(v847)
	v850 = v782 - int32(2)
	if base.Ui32(int32(107)) < base.Ui32(v850) {
		goto L171
	} else {
		goto L187
	}
L187:
	;
	if v850 != 0 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	base.MemoryCopy(m, v764+int32(16), v776+int32(2), v850)
	goto L190
L189:
	;
	goto L190
L190:
	;
	v861 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+int32(14)+v782)), 0, 1))) = uint8(v861)
	goto L176
L191:
	;
	v876 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 0, 4))) = v875
	v889 = int32(-1)
	goto L167
L192:
	;
	goto L193
L193:
	;
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 124, 4)))
	v889 = v879
	goto L167
L194:
	;
	v897 = F_fread(m, v665, int32(36), int32(1), v743)
	mBase = m.M
	v898 = m.ExcPending
	if v898 != 0 {
		goto L1
	} else {
		goto L195
	}
L195:
	;
	if v897 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 72, 4)))
	if v903 < int32(0) {
		goto L201
	} else {
		goto L202
	}
L197:
	;
	goto L198
L198:
	;
	goto L155
L199:
	;
	if int32(base.Ui32(v912)>>(uint(int32(5))%32))&int32(1) != 0 {
		goto L152
	} else {
		goto L205
	}
L200:
	;
	goto L199
L201:
	;
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 0, 4)))
	v912 = v906
	goto L200
L202:
	;
	goto L203
L203:
	;
	v907 = F___lockfile(m, v743)
	mBase = m.M
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 0, 4)))
	if v907 == int32(0) {
		v912 = v908
		goto L200
	} else {
		goto L204
	}
L204:
	;
	F___unlockfile(m, v743)
	mBase = m.M
	v912 = v908
	goto L200
L205:
	;
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 0, 4)))
	if v918 != 0 {
		goto L153
	} else {
		goto L206
	}
L206:
	;
	v919 = F_fclose(m, v743)
	mBase = m.M
	v920 = m.ExcPending
	if v920 != 0 {
		goto L1
	} else {
		goto L207
	}
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 0, 4))) = int32(1)
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 52, 4)))
	v924 = int32(24)
	v926 = int32(65280)
	v928 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 52, 4))) = v923<<(uint(v924)%32) | v923&v926<<(uint(v928)%32) | (int32(base.Ui32(v923)>>(uint(v928)%32))&v926 | int32(base.Ui32(v923)>>(uint(v924)%32)))
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 56, 4))) = v940<<(uint(v924)%32) | v940&v926<<(uint(v928)%32) | (int32(base.Ui32(v940)>>(uint(v928)%32))&v926 | int32(base.Ui32(v940)>>(uint(v924)%32)))
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 60, 4))) = v957<<(uint(v924)%32) | v957&v926<<(uint(v928)%32) | (int32(base.Ui32(v957)>>(uint(v928)%32))&v926 | int32(base.Ui32(v957)>>(uint(v924)%32)))
	v974 = int32(0)
	base.MemoryFill(m, v665, v974, int32(36))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 4))) = int32(2)
	v983 = F_socket(m, int32(3), int32(8193), v974)
	mBase = m.M
	if v974 <= v983 {
		v721 = v983
		goto L154
	} else {
		goto L208
	}
L208:
	;
	v1243 = v974
	goto L149
L209:
	;
	v991 = v665
	v995 = int32(0)
	goto L212
L210:
	;
	goto L211
L211:
	;
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 4)))
	if v1162 == int32(2) {
		v1243 = v743
		goto L149
	} else {
		goto L218
	}
L212:
	;
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 0, 4)))
	v1013 = int32(24)
	v1015 = int32(65280)
	v1017 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 0, 4))) = v1012<<(uint(v1013)%32) | v1012&v1015<<(uint(v1017)%32) | (int32(base.Ui32(v1012)>>(uint(v1017)%32))&v1015 | int32(base.Ui32(v1012)>>(uint(v1013)%32)))
	v1029 = int32(4)
	v1030 = v991 + v1029
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 4))) = v1031<<(uint(v1013)%32) | v1031&v1015<<(uint(v1017)%32) | (int32(base.Ui32(v1031)>>(uint(v1017)%32))&v1015 | int32(base.Ui32(v1031)>>(uint(v1013)%32)))
	v1049 = v991 + v1017
	v1050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 0, 4))) = v1050<<(uint(v1013)%32) | v1050&v1015<<(uint(v1017)%32) | (int32(base.Ui32(v1050)>>(uint(v1017)%32))&v1015 | int32(base.Ui32(v1050)>>(uint(v1013)%32)))
	v1068 = v991 + int32(12)
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 0, 4))) = v1069<<(uint(v1013)%32) | v1069&v1015<<(uint(v1017)%32) | (int32(base.Ui32(v1069)>>(uint(v1017)%32))&v1015 | int32(base.Ui32(v1069)>>(uint(v1013)%32)))
	v1089 = v995 + v1029
	if v1089 != v1017 {
		v991 = v991 + int32(16)
		v995 = v1089
		goto L212
	} else {
		goto L214
	}
L213:
	;
	v1097 = v665 + v1089<<(uint(int32(2))%32)
	v1113 = int32(1)
	goto L215
L214:
	;
	goto L213
L215:
	;
	v1118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097)), 0, 4)))
	v1119 = int32(24)
	v1121 = int32(65280)
	v1123 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097)), 0, 4))) = v1118<<(uint(v1119)%32) | v1118&v1121<<(uint(v1123)%32) | (int32(base.Ui32(v1118)>>(uint(v1123)%32))&v1121 | int32(base.Ui32(v1118)>>(uint(v1119)%32)))
	v1138 = v1113 - int32(1)
	if v1138 != 0 {
		v1097 = v1097 + int32(4)
		v1113 = v1138
		goto L215
	} else {
		goto L217
	}
L216:
	;
	goto L211
L217:
	;
	goto L216
L218:
	;
	goto L153
L219:
	;
	goto L151
L220:
	;
	v1267 = m.G1
	v1268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1267)), 0, 4)))
	v1430 = v1268
	goto L27
L221:
	;
	goto L222
L222:
	;
	v1269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 36, 4)))
	if v1269 == int32(0) {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v1421 = int32(0)
	goto L28
L224:
	;
	goto L225
L225:
	;
	v1273 = int32(29)
	v1274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 40, 4)))
	if v1274 == int32(0) {
		v1421 = v1273
		goto L28
	} else {
		goto L226
	}
L226:
	;
	v1277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
	if v1277 == int32(0) {
		v1421 = v1273
		goto L28
	} else {
		goto L227
	}
L227:
	;
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 56, 4)))
	if v1280 == int32(0) {
		v1421 = v1273
		goto L28
	} else {
		goto L228
	}
L228:
	;
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 60, 4)))
	if v1283 == int32(0) {
		v1421 = v1273
		goto L28
	} else {
		goto L229
	}
L229:
	;
	v1286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 64, 4)))
	if v1286 == int32(0) {
		v1421 = v1273
		goto L28
	} else {
		goto L230
	}
L230:
	;
	if base.Ui32(int32(536870910)) < base.Ui32(v1277|v1274|v1280|v1283|v1286) {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	v1421 = int32(48)
	goto L28
L232:
	;
	goto L233
L233:
	;
	v1299 = v1277 + v1274 + v1280 + v1283 + v1286
	v1301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919064, 0, 4)))
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919060, 0, 4)))
	if v1305 != 0 {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v1306 = base.B2i32(base.Ui32(v1299) <= base.Ui32(v1301))
	goto L236
L235:
	;
	v1306 = int32(0)
	goto L236
L236:
	;
	if v1306 == int32(0) {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	v1309 = F___wrap_realloc(m, v1305, v1299)
	mBase = m.M
	v1310 = m.ExcPending
	if v1310 != 0 {
		goto L1
	} else {
		goto L240
	}
L238:
	;
	v1317 = v1305
	goto L239
L239:
	;
	v1319 = F_fread(m, v1317, v1299, int32(1), v1243)
	mBase = m.M
	v1320 = m.ExcPending
	if v1320 != 0 {
		goto L1
	} else {
		goto L242
	}
L240:
	;
	if v1309 == int32(0) {
		goto L29
	} else {
		goto L241
	}
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919064, 0, 4))) = v1299
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919060, 0, 4))) = v1309
	v1317 = v1309
	goto L239
L242:
	;
	if v1319 == int32(0) {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	v1323 = m.G1
	v1324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 0, 4)))
	v1328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1243)), 72, 4)))
	if v1328 < int32(0) {
		goto L248
	} else {
		goto L249
	}
L244:
	;
	goto L245
L245:
	;
	v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919040, 0, 4))) = v1345
	v1348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919044, 0, 4))) = v1348
	v1352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919060, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919032, 0, 4))) = v1352
	v1355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 40, 4)))
	v1356 = v1352 + v1355
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919036, 0, 4))) = v1356
	v1359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
	v1360 = v1356 + v1359
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919048, 0, 4))) = v1360
	v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 56, 4)))
	v1364 = v1360 + v1363
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919052, 0, 4))) = v1364
	v1367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 60, 4)))
	v1368 = v1364 + v1367
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919056, 0, 4))) = v1368
	v1372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1356-int32(1))), 0, 1))))
	if v1372 != 0 {
		v1421 = v1273
		goto L28
	} else {
		goto L255
	}
L246:
	;
	if int32(base.Ui32(v1337)>>(uint(int32(5))%32))&int32(1) != 0 {
		goto L252
	} else {
		goto L253
	}
L247:
	;
	goto L246
L248:
	;
	v1331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1243)), 0, 4)))
	v1337 = v1331
	goto L247
L249:
	;
	goto L250
L250:
	;
	v1332 = F___lockfile(m, v1243)
	mBase = m.M
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1243)), 0, 4)))
	if v1332 == int32(0) {
		v1337 = v1333
		goto L247
	} else {
		goto L251
	}
L251:
	;
	F___unlockfile(m, v1243)
	mBase = m.M
	v1337 = v1333
	goto L247
L252:
	;
	v1343 = v1324
	goto L254
L253:
	;
	v1343 = int32(29)
	goto L254
L254:
	;
	v1421 = v1343
	goto L28
L255:
	;
	v1375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360-int32(1))), 0, 1))))
	if v1375 != 0 {
		v1421 = v1273
		goto L28
	} else {
		goto L256
	}
L256:
	;
	v1378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364-int32(1))), 0, 1))))
	if v1378 != 0 {
		v1421 = v1273
		goto L28
	} else {
		goto L257
	}
L257:
	;
	v1379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 64, 4)))
	v1383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368+v1379-int32(1))), 0, 1))))
	if v1383 != 0 {
		v1421 = v1273
		goto L28
	} else {
		goto L258
	}
L258:
	;
	if v36 != 0 {
		goto L260
	} else {
		goto L261
	}
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = int32(18919032)
	v1421 = v553
	goto L28
L260:
	;
	v1386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1352)), 0, 1))))
	v1387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if v1387 == int32(0) {
		v1410 = v1386
		v1411 = v1387
		goto L264
	} else {
		goto L265
	}
L261:
	;
	goto L262
L262:
	;
	if v1345 != 0 {
		v1421 = v1273
		goto L28
	} else {
		goto L272
	}
L263:
	;
	if v1411-v1410 == int32(0) {
		goto L259
	} else {
		goto L271
	}
L264:
	;
	goto L263
L265:
	;
	if v1386 != v1387 {
		v1410 = v1386
		v1411 = v1387
		goto L264
	} else {
		goto L266
	}
L266:
	;
	v1391 = int32(1)
	v1395 = v36 + v1391
	v1396 = v1352 + v1391
	goto L267
L267:
	;
	v1399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 0, 1))))
	v1400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1395)), 0, 1))))
	if v1400 == int32(0) {
		v1410 = v1399
		v1411 = v1400
		goto L264
	} else {
		goto L269
	}
L268:
	;
	v1410 = v1399
	v1411 = v1400
	goto L264
L269:
	;
	v1403 = int32(1)
	if v1399 == v1400 {
		v1395 = v1395 + v1403
		v1396 = v1396 + v1403
		goto L267
	} else {
		goto L270
	}
L270:
	;
	goto L268
L271:
	;
	v1421 = v1273
	goto L28
L272:
	;
	goto L259
L273:
	;
	v1430 = v1421
	goto L27
L274:
	;
	if v1446 == int32(0) {
		v1503 = l0
		v1504 = v53
		v1510 = v63
		v1516 = v54
		v1517 = v26
		v1520 = v28
		v1522 = v59
		goto L24
	} else {
		goto L281
	}
L275:
	;
	v1465 = m.G1
	v1468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465+int32(4))), 0, 4)))
	goto L279
L276:
	;
	goto L277
L277:
	;
	goto L274
L279:
	;
	goto L280
L280:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1468)), 36, 1))) = uint8(v1460)
	goto L277
L281:
	;
	v1478 = l0
	v1479 = v53
	v1485 = v63
	v1487 = v1446
	v1491 = v54
	v1492 = v26
	v1495 = v28
	v1497 = v59
	goto L25
L282:
	;
	v1536 = F_fclose(m, v1535)
	mBase = m.M
	v1537 = m.ExcPending
	if v1537 != 0 {
		goto L1
	} else {
		goto L285
	}
L283:
	;
	goto L284
L284:
	;
	v1539 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919028, 0, 4))) = v1539
	if v1529 == v1539 {
		v1725 = v1503
		v1739 = v1517
		goto L3
	} else {
		goto L286
	}
L285:
	;
	goto L284
L286:
	;
	v1545 = v1503
	v1546 = v1504
	v1558 = v1529 + int32(20)
	v1559 = v1517
	v1562 = v1520
	goto L5
L287:
	;
	v1571 = F_strlen(m, v1568)
	mBase = m.M
	v1575 = v1559 + v1562 - v1546 + int32(1)
	if base.Ui32(int32(512)) < base.Ui32(v1571+v1575) {
		v1725 = v1545
		v1739 = v1559
		goto L3
	} else {
		goto L288
	}
L288:
	;
	if v1571 != 0 {
		goto L290
	} else {
		goto L291
	}
L289:
	;
	if v1587 == int32(0) {
		v1725 = v1545
		v1739 = v1559
		goto L3
	} else {
		goto L321
	}
L290:
	;
	v1582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1568+v1571-int32(1))), 0, 1))))
	v1587 = v1571 - base.B2i32(v1582 == int32(47))
	goto L292
L291:
	;
	v1587 = int32(0)
	goto L292
L292:
	;
	v1588 = v1587 + v1559
	if base.Ui32(v1588) < base.Ui32(v1546) {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	if v1575 == int32(0) {
		goto L289
	} else {
		goto L296
	}
L294:
	;
	goto L295
L295:
	;
	v1593 = v1575 + v1588
	v1594 = v1546 + v1575
	if v1575 == int32(0) {
		goto L298
	} else {
		goto L299
	}
L296:
	;
	base.MemoryCopy(m, v1588, v1546, v1575)
	goto L289
L297:
	;
	goto L289
L298:
	;
	goto L297
L299:
	;
	if base.Ui32(v1575) < base.Ui32(int32(16)) {
		goto L301
	} else {
		goto L302
	}
L300:
	;
	v1647 = v1641 & int32(3)
	if v1647 != 0 {
		goto L311
	} else {
		goto L312
	}
L301:
	;
	v1636 = v1593
	v1637 = v1594
	v1641 = v1575
	goto L300
L302:
	;
	goto L303
L303:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v1593-v1594) {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v1636 = v1593
	v1637 = v1594
	v1641 = v1575
	goto L300
L305:
	;
	goto L306
L306:
	;
	v1607 = int32(16)
	v1614 = v1575 & int32(-16)
	v1620 = v1594 - v1607
	v1621 = v1593 - v1607
	v1624 = v1614
	goto L307
L307:
	;
	v1625 = int32(0)
	base.Simd_p_fx0(m, v1620, v1621)
	v1629 = int32(16)
	v1634 = v1624 - v1629
	if v1634 != 0 {
		v1620 = v1620 - v1629
		v1621 = v1621 - v1629
		v1624 = v1634
		goto L307
	} else {
		goto L309
	}
L308:
	;
	if v1575 == v1614 {
		goto L298
	} else {
		goto L310
	}
L309:
	;
	goto L308
L310:
	;
	v1636 = v1593 - v1614
	v1637 = v1594 - v1614
	v1641 = v1575 & int32(15)
	goto L300
L311:
	;
	v1650 = v1636
	v1651 = v1637
	v1653 = v1647
	goto L314
L312:
	;
	v1666 = v1636
	v1667 = v1637
	v1671 = v1641
	goto L313
L313:
	;
	if base.Ui32(v1641-int32(1)) < base.Ui32(int32(3)) {
		goto L298
	} else {
		goto L317
	}
L314:
	;
	v1658 = int32(1)
	v1659 = v1650 - v1658
	v1661 = v1651 - v1658
	v1662 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1661)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1659)), 0, 1))) = uint8(v1662)
	v1665 = v1653 - v1658
	if v1665 != 0 {
		v1650 = v1659
		v1651 = v1661
		v1653 = v1665
		goto L314
	} else {
		goto L316
	}
L315:
	;
	v1666 = v1659
	v1667 = v1661
	v1671 = v1641 & int32(-4)
	goto L313
L316:
	;
	goto L315
L317:
	;
	v1676 = int32(4)
	v1683 = v1666 - v1676
	v1684 = v1667 - v1676
	v1685 = v1671
	goto L318
L318:
	;
	v1688 = int32(3)
	v1692 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1684+v1688)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683+v1688)), 0, 1))) = uint8(v1692)
	v1694 = int32(2)
	v1698 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1684+v1694)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683+v1694)), 0, 1))) = uint8(v1698)
	v1700 = int32(1)
	v1704 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1684+v1700)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683+v1700)), 0, 1))) = uint8(v1704)
	v1706 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1684)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683)), 0, 1))) = uint8(v1706)
	v1708 = int32(4)
	v1713 = v1685 - v1708
	if v1713 != 0 {
		v1683 = v1683 - v1708
		v1684 = v1684 - v1708
		v1685 = v1713
		goto L318
	} else {
		goto L320
	}
L319:
	;
	goto L298
L320:
	;
	goto L319
L321:
	;
	base.MemoryCopy(m, v1559, v1568, v1587)
	v1725 = v1545
	v1739 = v1559
	goto L3
L322:
	;
	m.G0 = v1739 + int32(528)
	return v1770 - v1725
L323:
	;
	goto L322
L324:
	;
	v1750 = v1725
	v1751 = v1739
	v1752 = int32(511)
	goto L327
L326:
	;
	v1768 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1759)), 0, 1))) = uint8(v1768)
	v1770 = v1759
	goto L323
L327:
	;
	v1754 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1751)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 1))) = uint8(v1754)
	if v1754 == int32(0) {
		v1770 = v1750
		goto L323
	} else {
		goto L329
	}
L328:
	;
	goto L326
L329:
	;
	v1758 = int32(1)
	v1759 = v1750 + v1758
	v1763 = v1752 - v1758
	if v1763 != 0 {
		v1750 = v1759
		v1751 = v1751 + v1758
		v1752 = v1763
		goto L327
	} else {
		goto L330
	}
L330:
	;
	goto L328
}
func F_used_buffs_urgent_unlock(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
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
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	v7 = int32(27395174)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v12 = v8*int32(1048800) + int32(20053408)
	v13 = F___pthread_mutex_lock(m, v12)
	mBase = m.M
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v15 != v8 {
		v19 = v12
		for {
			v23 = F___pthread_mutex_unlock(m, v19)
			mBase = m.M
			v24 = int32(27395174)
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
			v29 = v25*int32(1048800) + int32(20053408)
			v30 = F___pthread_mutex_lock(m, v29)
			mBase = m.M
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
			if v25 != v32 {
				v19 = v29
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v41 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395520, 0, 1))) = uint8(v41)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004088, 0, 4))) = int32(67108864)
	v46 = int32(19001504)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v50 != int32(3) {
		v53 = int32(2)
	} else {
		v53 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4))) = v53
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v59 = F___pthread_mutex_unlock(m, v56+int32(1048704))
	mBase = m.M
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if base.Ui32(v60) < base.Ui32(v61) {
		v68 = l0 + v60<<(uint(int32(2))%32)
		v69 = v60
		for {
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
			v74 = v72 + int32(1048704)
			v75 = F___pthread_mutex_lock(m, v74)
			mBase = m.M
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 1048688, 4)))
			v78 = v76 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 1048688, 4))) = v78
			if v78 == int32(0) {
				v83 = v72 + int32(1048636)
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
				if v85 == int32(0) {
					v89 = F___private_cond_signal(m, v83, int32(-1))
					mBase = m.M
				} else {
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4)))
					if v90 != 0 {
						v92 = v72 + int32(1048644)
						for {
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
							v99 = base.AtomicRmwCmpxchg32(m, v92, int32(0), v95, v95+int32(1))
							if v95 != v99 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v92, int32(2147483647))
						mBase = m.M
					} else {
					}
				}
			} else {
			}
			v109 = F___pthread_mutex_unlock(m, v74)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = int32(0)
			v115 = v69 + int32(1)
			v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
			if base.Ui32(v115) < base.Ui32(v116) {
				v68 = v68 + int32(4)
				v69 = v115
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v124 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v124)
	return
}
