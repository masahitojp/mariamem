package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_AddErrorNode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	v7 = int32(-125)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995904, 0, 4)))
	if int32(99) < v9 {
		v91 = v7
		return v91
	} else {
		v13 = F_wolfSSL_Malloc(m, int32(180))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 == int32(0) {
				v91 = v7
				return v91
			} else {
				v21 = int32(0)
				base.MemoryFill(m, v13+int32(4), v21, int32(176))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995944, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v25
				v27 = F_strlen(m, l2)
				mBase = m.M
				if v27 <= v21 {
				} else {
					v30 = int32(79)
					if base.Ui32(v30) <= base.Ui32(v27) {
						v33 = v30
					} else {
						v33 = v27
					}
					if v33 == int32(0) {
					} else {
						base.MemoryCopy(m, v13+int32(12), l2, v33)
					}
				}
				v40 = F_strlen(m, l3)
				mBase = m.M
				if v40 <= int32(0) {
				} else {
					v43 = int32(79)
					if base.Ui32(v43) <= base.Ui32(v40) {
						v46 = v43
					} else {
						v46 = v40
					}
					if v46 == int32(0) {
					} else {
						base.MemoryCopy(m, v13+int32(92), l3, v46)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 176, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 4))) = l0
				v55 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 171, 1))) = uint8(v55)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 91, 1))) = uint8(v55)
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995916, 0, 4)))
				if v60 == v55 {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995908, 0, 4)))
					if v64 != 0 {
						F_wolfSSL_Free(m, v13)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							v84 = int32(18995904)
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995904, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995904, 0, 4))) = v85 + int32(1)
							v91 = int32(0)
							return v91
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995916, 0, 4))) = v13
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995908, 0, 4))) = v13
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995912, 0, 4))) = v13
						v84 = int32(18995904)
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995904, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995904, 0, 4))) = v85 + int32(1)
						v91 = int32(0)
						return v91
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v13
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995916, 0, 4))) = v13
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v60
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995912, 0, 4)))
					if v80 != 0 {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995912, 0, 4))) = v13
					}
					v84 = int32(18995904)
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995904, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995904, 0, 4))) = v85 + int32(1)
					v91 = int32(0)
					return v91
				}
			}
		}
	}
}
func F_wc_AesGcmEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v63 int64
	_ = v63
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v90 int64
	_ = v90
	var v92 int64
	_ = v92
	var v94 int64
	_ = v94
	var v96 int64
	_ = v96
	var v117 int64
	_ = v117
	var v118 int64
	_ = v118
	var v153 int64
	_ = v153
	var v156 int64
	_ = v156
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int64
	_ = v616
	var v617 int64
	_ = v617
	var v618 int64
	_ = v618
	var v620 int64
	_ = v620
	var v622 int64
	_ = v622
	var v623 int64
	_ = v623
	var v626 int64
	_ = v626
	var v628 int64
	_ = v628
	var v629 int64
	_ = v629
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v640 int64
	_ = v640
	var v641 int64
	_ = v641
	var v653 int64
	_ = v653
	var v654 int64
	_ = v654
	var v656 int64
	_ = v656
	var v658 int64
	_ = v658
	var v661 int64
	_ = v661
	var v663 int64
	_ = v663
	var v665 int64
	_ = v665
	var v667 int64
	_ = v667
	var v688 int64
	_ = v688
	var v691 int64
	_ = v691
	var v726 int64
	_ = v726
	var v730 int64
	_ = v730
	var v739 int64
	_ = v739
	var v740 int64
	_ = v740
	var v741 int64
	_ = v741
	var v742 int64
	_ = v742
	var v743 int64
	_ = v743
	var v744 int32
	_ = v744
	var v753 int64
	_ = v753
	var v755 int64
	_ = v755
	var v757 int64
	_ = v757
	var v766 int64
	_ = v766
	var v768 int64
	_ = v768
	var v770 int64
	_ = v770
	var v772 int64
	_ = v772
	var v776 int32
	_ = v776
	var v785 int64
	_ = v785
	var __phi785 int64
	_ = __phi785
	var v786 int64
	_ = v786
	var __phi786 int64
	_ = __phi786
	var v787 int64
	_ = v787
	var __phi787 int64
	_ = __phi787
	var v788 int64
	_ = v788
	var __phi788 int64
	_ = __phi788
	var v789 int64
	_ = v789
	var __phi789 int64
	_ = __phi789
	var v790 int32
	_ = v790
	var __phi790 int32
	_ = __phi790
	var v799 int64
	_ = v799
	var v802 int64
	_ = v802
	var v804 int64
	_ = v804
	var v806 int64
	_ = v806
	var v807 int64
	_ = v807
	var v822 int32
	_ = v822
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v830 int32
	_ = v830
	var v835 int64
	_ = v835
	var v836 int64
	_ = v836
	var v851 int32
	_ = v851
	var v856 int64
	_ = v856
	var v857 int64
	_ = v857
	var v859 int64
	_ = v859
	var v861 int64
	_ = v861
	var v864 int64
	_ = v864
	var v866 int64
	_ = v866
	var v868 int64
	_ = v868
	var v870 int64
	_ = v870
	var v893 int64
	_ = v893
	var v931 int64
	_ = v931
	var v940 int64
	_ = v940
	var v941 int64
	_ = v941
	var v942 int64
	_ = v942
	var v943 int64
	_ = v943
	var v944 int64
	_ = v944
	var v945 int32
	_ = v945
	var v954 int64
	_ = v954
	var v956 int64
	_ = v956
	var v958 int64
	_ = v958
	var v967 int64
	_ = v967
	var v969 int64
	_ = v969
	var v971 int64
	_ = v971
	var v973 int64
	_ = v973
	var v977 int32
	_ = v977
	var v986 int64
	_ = v986
	var __phi986 int64
	_ = __phi986
	var v987 int64
	_ = v987
	var __phi987 int64
	_ = __phi987
	var v988 int64
	_ = v988
	var __phi988 int64
	_ = __phi988
	var v989 int64
	_ = v989
	var __phi989 int64
	_ = __phi989
	var v990 int64
	_ = v990
	var __phi990 int64
	_ = __phi990
	var v991 int32
	_ = v991
	var __phi991 int32
	_ = __phi991
	var v1000 int64
	_ = v1000
	var v1003 int64
	_ = v1003
	var v1005 int64
	_ = v1005
	var v1007 int64
	_ = v1007
	var v1008 int64
	_ = v1008
	var v1023 int32
	_ = v1023
	var v1032 int64
	_ = v1032
	var v1033 int64
	_ = v1033
	var v1043 int32
	_ = v1043
	var v1049 int32
	_ = v1049
	var v1055 int64
	_ = v1055
	var v1064 int64
	_ = v1064
	var v1065 int64
	_ = v1065
	var v1066 int64
	_ = v1066
	var v1067 int64
	_ = v1067
	var v1069 int32
	_ = v1069
	var v1074 int64
	_ = v1074
	var v1078 int64
	_ = v1078
	var v1080 int64
	_ = v1080
	var v1082 int64
	_ = v1082
	var v1091 int64
	_ = v1091
	var v1093 int64
	_ = v1093
	var v1095 int64
	_ = v1095
	var v1097 int64
	_ = v1097
	var v1101 int32
	_ = v1101
	var v1110 int64
	_ = v1110
	var __phi1110 int64
	_ = __phi1110
	var v1111 int64
	_ = v1111
	var __phi1111 int64
	_ = __phi1111
	var v1112 int64
	_ = v1112
	var __phi1112 int64
	_ = __phi1112
	var v1113 int64
	_ = v1113
	var __phi1113 int64
	_ = __phi1113
	var v1115 int32
	_ = v1115
	var __phi1115 int32
	_ = __phi1115
	var v1119 int64
	_ = v1119
	var __phi1119 int64
	_ = __phi1119
	var v1124 int64
	_ = v1124
	var v1127 int64
	_ = v1127
	var v1129 int64
	_ = v1129
	var v1131 int64
	_ = v1131
	var v1132 int64
	_ = v1132
	var v1147 int32
	_ = v1147
	var v1148 int64
	_ = v1148
	var v1150 int64
	_ = v1150
	var v1152 int64
	_ = v1152
	var v1155 int64
	_ = v1155
	var v1157 int64
	_ = v1157
	var v1159 int64
	_ = v1159
	var v1161 int64
	_ = v1161
	var v1249, v1249__h uint64
	_, _ = v1249, v1249__h
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1269 int32
	_ = v1269
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1282 int32
	_ = v1282
	var v1285 int32
	_ = v1285
	var v1288 int32
	_ = v1288
	var v1293 int32
	_ = v1293
	var v1296 int32
	_ = v1296
	var v1301 int32
	_ = v1301
	var v1304 int32
	_ = v1304
	var v1306 int32
	_ = v1306
	var v1311 int32
	_ = v1311
	var v1314 int32
	_ = v1314
	var v1315 int32
	_ = v1315
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1318 int32
	_ = v1318
	var v1322 int32
	_ = v1322
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1337 int32
	_ = v1337
	var v1338 int32
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1341 int32
	_ = v1341
	var v1345 int32
	_ = v1345
	var v1346 int32
	_ = v1346
	var v1347 int32
	_ = v1347
	var v1349 int32
	_ = v1349
	var v1353 int32
	_ = v1353
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1357 int32
	_ = v1357
	var v1361 int32
	_ = v1361
	var v1362 int32
	_ = v1362
	var v1363 int32
	_ = v1363
	var v1365 int32
	_ = v1365
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1371 int32
	_ = v1371
	var v1373 int32
	_ = v1373
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1381 int32
	_ = v1381
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1389 int32
	_ = v1389
	var v1393 int32
	_ = v1393
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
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
	var v1409 int32
	_ = v1409
	var v1410 int32
	_ = v1410
	var v1411 int32
	_ = v1411
	var v1413 int32
	_ = v1413
	var v1417 int32
	_ = v1417
	var v1418 int32
	_ = v1418
	var v1419 int32
	_ = v1419
	var v1421 int32
	_ = v1421
	var v1425 int32
	_ = v1425
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1429 int32
	_ = v1429
	var v1433 int32
	_ = v1433
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1437 int32
	_ = v1437
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1445 int32
	_ = v1445
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1451 int32
	_ = v1451
	var v1453 int32
	_ = v1453
	var v1457 int32
	_ = v1457
	var v1458 int32
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1465 int32
	_ = v1465
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1473 int32
	_ = v1473
	var v1477 int32
	_ = v1477
	var v1478 int32
	_ = v1478
	var v1481 int32
	_ = v1481
	var v1485 int32
	_ = v1485
	var v1486 int32
	_ = v1486
	var v1490 int32
	_ = v1490
	var v1492 int32
	_ = v1492
	var v1495 int32
	_ = v1495
	var v1496 int32
	_ = v1496
	var v1497 int32
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1503 int32
	_ = v1503
	var v1504 int32
	_ = v1504
	var v1509 int32
	_ = v1509
	var v1510 int32
	_ = v1510
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1519 int32
	_ = v1519
	var v1522 int32
	_ = v1522
	var v1527 int32
	_ = v1527
	var v1530 int32
	_ = v1530
	var v1535 int32
	_ = v1535
	var v1538 int32
	_ = v1538
	var v1540 int32
	_ = v1540
	var v1545 int32
	_ = v1545
	var v1548 int32
	_ = v1548
	var v1549 int32
	_ = v1549
	var v1550 int32
	_ = v1550
	var v1552, v1552__h uint64
	_, _ = v1552, v1552__h
	var v1556 int32
	_ = v1556
	var v1558 int32
	_ = v1558
	var v1560 int32
	_ = v1560
	var v1563 int32
	_ = v1563
	var v1578 int32
	_ = v1578
	var v1588 int32
	_ = v1588
	var v1589 int32
	_ = v1589
	var v1596 int32
	_ = v1596
	var v1627 int32
	_ = v1627
	var v1629 int32
	_ = v1629
	var v1631 int32
	_ = v1631
	var v1632 int32
	_ = v1632
	var v1638 int32
	_ = v1638
	var v1644 int32
	_ = v1644
	var v1647 int32
	_ = v1647
	var v1649 int32
	_ = v1649
	var v1651 int32
	_ = v1651
	var v1665 int32
	_ = v1665
	var v1669 int32
	_ = v1669
	var v1671 int32
	_ = v1671
	var v1674 int32
	_ = v1674
	var v1675, v1675__h uint64
	_, _ = v1675, v1675__h
	var v1677, v1677__h uint64
	_, _ = v1677, v1677__h
	var v1678, v1678__h uint64
	_, _ = v1678, v1678__h
	var v1681 int32
	_ = v1681
	var v1686 int32
	_ = v1686
	var v1692 int32
	_ = v1692
	var v1698 int32
	_ = v1698
	var v1712 int32
	_ = v1712
	var v1718 int32
	_ = v1718
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1732 int32
	_ = v1732
	var v1735 int32
	_ = v1735
	var v1748 int32
	_ = v1748
	var v1749 int32
	_ = v1749
	var v1750 int32
	_ = v1750
	var v1753 int32
	_ = v1753
	var v1758 int32
	_ = v1758
	var v1762 int32
	_ = v1762
	var v1763 int32
	_ = v1763
	var v1764 int32
	_ = v1764
	var v1767 int32
	_ = v1767
	var v1772 int32
	_ = v1772
	var v1776 int32
	_ = v1776
	var v1777 int32
	_ = v1777
	var v1778 int32
	_ = v1778
	var v1780 int32
	_ = v1780
	var v1781 int32
	_ = v1781
	var v1786 int32
	_ = v1786
	var v1790 int32
	_ = v1790
	var v1791 int32
	_ = v1791
	var v1792 int32
	_ = v1792
	var v1794 int32
	_ = v1794
	var v1800 int32
	_ = v1800
	var v1801 int32
	_ = v1801
	var v1802 int32
	_ = v1802
	var v1807 int32
	_ = v1807
	var v1809 int32
	_ = v1809
	var v1811 int32
	_ = v1811
	var v1813 int32
	_ = v1813
	var v1814 int32
	_ = v1814
	var v1818 int32
	_ = v1818
	var v1820 int32
	_ = v1820
	var v1825 int32
	_ = v1825
	var v1831 int32
	_ = v1831
	var v1834 int32
	_ = v1834
	var v1836 int32
	_ = v1836
	var v1838 int32
	_ = v1838
	var v1839 int32
	_ = v1839
	var v1840 int32
	_ = v1840
	var v1845 int32
	_ = v1845
	var v1851 int32
	_ = v1851
	var v1858 int32
	_ = v1858
	var v1861 int32
	_ = v1861
	var v1862, v1862__h uint64
	_, _ = v1862, v1862__h
	var v1864, v1864__h uint64
	_, _ = v1864, v1864__h
	var v1865, v1865__h uint64
	_, _ = v1865, v1865__h
	var v1868 int32
	_ = v1868
	var v1873 int32
	_ = v1873
	var v1888 int32
	_ = v1888
	var v1890 int32
	_ = v1890
	var v1908 int32
	_ = v1908
	var v1910 int32
	_ = v1910
	var v1917 int32
	_ = v1917
	var v1918 int32
	_ = v1918
	var v1921 int32
	_ = v1921
	var v1922 int32
	_ = v1922
	var v1924 int32
	_ = v1924
	var v1937 int32
	_ = v1937
	var v1939 int32
	_ = v1939
	var v1959 int32
	_ = v1959
	var v1961 int32
	_ = v1961
	var v1964 int32
	_ = v1964
	var v1980 int32
	_ = v1980
	var v1994 int32
	_ = v1994
	var v1996 int32
	_ = v1996
	var v2000 int32
	_ = v2000
	var v2003 int32
	_ = v2003
	var v2004, v2004__h uint64
	_, _ = v2004, v2004__h
	var v2006, v2006__h uint64
	_, _ = v2006, v2006__h
	var v2007, v2007__h uint64
	_, _ = v2007, v2007__h
	var v2010 int32
	_ = v2010
	var v2015 int32
	_ = v2015
	var v2021 int32
	_ = v2021
	var v2027 int32
	_ = v2027
	var v2032 int32
	_ = v2032
	var v2040 int32
	_ = v2040
	var v2047 int32
	_ = v2047
	var v2053 int32
	_ = v2053
	var v2054 int32
	_ = v2054
	var v2063 int32
	_ = v2063
	var v2064 int32
	_ = v2064
	var v2065 int32
	_ = v2065
	var v2067 int32
	_ = v2067
	var v2068 int32
	_ = v2068
	var v2070 int32
	_ = v2070
	var v2072 int32
	_ = v2072
	var v2077 int32
	_ = v2077
	var v2083 int32
	_ = v2083
	var v2088 int32
	_ = v2088
	var v2099 int32
	_ = v2099
	var v2105 int32
	_ = v2105
	var v2110 int32
	_ = v2110
	var v2115 int32
	_ = v2115
	var v2116 int32
	_ = v2116
	var v2117 int32
	_ = v2117
	var v2119 int32
	_ = v2119
	var v2120 int32
	_ = v2120
	var v2121 int32
	_ = v2121
	var v2124 int32
	_ = v2124
	var v2125 int32
	_ = v2125
	var v2127 int32
	_ = v2127
	var v2128 int32
	_ = v2128
	var v2129 int32
	_ = v2129
	var v2132 int32
	_ = v2132
	var v2133 int32
	_ = v2133
	var v2135 int32
	_ = v2135
	var v2136 int32
	_ = v2136
	var v2137 int32
	_ = v2137
	var v2140 int32
	_ = v2140
	var v2141 int32
	_ = v2141
	var v2143 int32
	_ = v2143
	var v2148 int32
	_ = v2148
	var v2175 int32
	_ = v2175
	var v2190 int32
	_ = v2190
	var v2192 int32
	_ = v2192
	var v2195 int32
	_ = v2195
	var v2197 int32
	_ = v2197
	var v2202 int32
	_ = v2202
	var v2204 int32
	_ = v2204
	var v2209 int32
	_ = v2209
	var v2211 int32
	_ = v2211
	var v2216 int32
	_ = v2216
	var v2218 int32
	_ = v2218
	var v2221 int32
	_ = v2221
	var v2222 int32
	_ = v2222
	var v2226 int32
	_ = v2226
	var v2232 int32
	_ = v2232
	var v2246 int32
	_ = v2246
	var v2252 int32
	_ = v2252
	var v2255 int32
	_ = v2255
	var v2259 int32
	_ = v2259
	var v2261 int32
	_ = v2261
	var v2262 int32
	_ = v2262
	var v2273 int32
	_ = v2273
	var v2276 int32
	_ = v2276
	var v2278 int32
	_ = v2278
	var v2280 int32
	_ = v2280
	var v2281 int32
	_ = v2281
	var v2282 int32
	_ = v2282
	var v2284 int32
	_ = v2284
	var v2285 int32
	_ = v2285
	var v2293 int32
	_ = v2293
	var v2301 int32
	_ = v2301
	var v2302 int32
	_ = v2302
	var v2303 int32
	_ = v2303
	var v2308 int32
	_ = v2308
	var v2309, v2309__h uint64
	_, _ = v2309, v2309__h
	var v2311, v2311__h uint64
	_, _ = v2311, v2311__h
	var v2312, v2312__h uint64
	_, _ = v2312, v2312__h
	var v2315 int32
	_ = v2315
	var v2322 int32
	_ = v2322
	var v2328 int32
	_ = v2328
	var v2334 int32
	_ = v2334
	var v2335 int32
	_ = v2335
	var v2351 int32
	_ = v2351
	var v2357 int32
	_ = v2357
	var v2358 int32
	_ = v2358
	var v2367 int32
	_ = v2367
	var v2368 int32
	_ = v2368
	var v2371 int32
	_ = v2371
	var v2372 int32
	_ = v2372
	var v2374 int32
	_ = v2374
	var v2376 int32
	_ = v2376
	var v2382 int32
	_ = v2382
	var v2388 int32
	_ = v2388
	var v2389 int32
	_ = v2389
	var v2399 int32
	_ = v2399
	var v2406 int32
	_ = v2406
	var v2412 int32
	_ = v2412
	var v2413 int32
	_ = v2413
	var v2415 int32
	_ = v2415
	var v2430 int64
	_ = v2430
	var v2431 int64
	_ = v2431
	var v2435 int32
	_ = v2435
	var v2442 int32
	_ = v2442
	var v2444 int32
	_ = v2444
	var v2445 int32
	_ = v2445
	var v2446 int32
	_ = v2446
	var v2450 int32
	_ = v2450
	var v2457 int32
	_ = v2457
	var v2458 int32
	_ = v2458
	var v2463 int32
	_ = v2463
	var v2464 int32
	_ = v2464
	var v2473 int32
	_ = v2473
	var v2474 int32
	_ = v2474
	var v2475 int32
	_ = v2475
	var v2477 int32
	_ = v2477
	var v2478 int32
	_ = v2478
	var v2480 int32
	_ = v2480
	var v2482 int32
	_ = v2482
	var v2484 int32
	_ = v2484
	var v2489 int32
	_ = v2489
	var v2495 int32
	_ = v2495
	var v2496 int32
	_ = v2496
	var v2498 int32
	_ = v2498
	var v2511 int32
	_ = v2511
	var v2517 int32
	_ = v2517
	var v2518 int32
	_ = v2518
	var v2520 int32
	_ = v2520
	var v2527 int32
	_ = v2527
	var v2528 int32
	_ = v2528
	var v2529 int32
	_ = v2529
	var v2531 int32
	_ = v2531
	var v2535 int32
	_ = v2535
	var v2538 int32
	_ = v2538
	var v2539 int32
	_ = v2539
	var v2541 int32
	_ = v2541
	var v2545 int32
	_ = v2545
	var v2548 int32
	_ = v2548
	var v2549 int32
	_ = v2549
	var v2551 int32
	_ = v2551
	var v2555 int32
	_ = v2555
	var v2558 int32
	_ = v2558
	var v2559 int32
	_ = v2559
	var v2561 int32
	_ = v2561
	var v2568 int32
	_ = v2568
	var v2592 int32
	_ = v2592
	var v2593 int64
	_ = v2593
	var v2607 int32
	_ = v2607
	var v2609 int32
	_ = v2609
	var v2612 int64
	_ = v2612
	var v2613 int64
	_ = v2613
	var v2615 int64
	_ = v2615
	var v2617 int64
	_ = v2617
	var v2620 int64
	_ = v2620
	var v2622 int64
	_ = v2622
	var v2624 int64
	_ = v2624
	var v2626 int64
	_ = v2626
	var v2647 int64
	_ = v2647
	var v2648 int64
	_ = v2648
	var v2683 int64
	_ = v2683
	var v2687 int64
	_ = v2687
	var v2691 int32
	_ = v2691
	var v2693 int32
	_ = v2693
	var v2697 int32
	_ = v2697
	var v2704 int64
	_ = v2704
	var v2705 int64
	_ = v2705
	var v2715 int32
	_ = v2715
	var v2717 int64
	_ = v2717
	var v2718 int64
	_ = v2718
	var v2720 int64
	_ = v2720
	var v2722 int64
	_ = v2722
	var v2725 int64
	_ = v2725
	var v2727 int64
	_ = v2727
	var v2729 int64
	_ = v2729
	var v2731 int64
	_ = v2731
	var v2752 int64
	_ = v2752
	var v2755 int64
	_ = v2755
	var v2790 int64
	_ = v2790
	var v2794 int64
	_ = v2794
	var v2803 int64
	_ = v2803
	var v2804 int64
	_ = v2804
	var v2805 int64
	_ = v2805
	var v2806 int64
	_ = v2806
	var v2807 int64
	_ = v2807
	var v2808 int32
	_ = v2808
	var v2817 int64
	_ = v2817
	var v2819 int64
	_ = v2819
	var v2821 int64
	_ = v2821
	var v2830 int64
	_ = v2830
	var v2832 int64
	_ = v2832
	var v2834 int64
	_ = v2834
	var v2836 int64
	_ = v2836
	var v2840 int32
	_ = v2840
	var v2849 int64
	_ = v2849
	var __phi2849 int64
	_ = __phi2849
	var v2850 int64
	_ = v2850
	var __phi2850 int64
	_ = __phi2850
	var v2851 int64
	_ = v2851
	var __phi2851 int64
	_ = __phi2851
	var v2852 int64
	_ = v2852
	var __phi2852 int64
	_ = __phi2852
	var v2853 int64
	_ = v2853
	var __phi2853 int64
	_ = __phi2853
	var v2854 int32
	_ = v2854
	var __phi2854 int32
	_ = __phi2854
	var v2863 int64
	_ = v2863
	var v2866 int64
	_ = v2866
	var v2868 int64
	_ = v2868
	var v2870 int64
	_ = v2870
	var v2871 int64
	_ = v2871
	var v2886 int32
	_ = v2886
	var v2888 int32
	_ = v2888
	var v2890 int32
	_ = v2890
	var v2892 int32
	_ = v2892
	var v2899 int64
	_ = v2899
	var v2900 int64
	_ = v2900
	var v2914 int32
	_ = v2914
	var v2919 int64
	_ = v2919
	var v2920 int64
	_ = v2920
	var v2922 int64
	_ = v2922
	var v2924 int64
	_ = v2924
	var v2927 int64
	_ = v2927
	var v2929 int64
	_ = v2929
	var v2931 int64
	_ = v2931
	var v2933 int64
	_ = v2933
	var v2956 int64
	_ = v2956
	var v2994 int64
	_ = v2994
	var v3003 int64
	_ = v3003
	var v3004 int64
	_ = v3004
	var v3005 int64
	_ = v3005
	var v3006 int64
	_ = v3006
	var v3007 int64
	_ = v3007
	var v3008 int32
	_ = v3008
	var v3017 int64
	_ = v3017
	var v3019 int64
	_ = v3019
	var v3021 int64
	_ = v3021
	var v3030 int64
	_ = v3030
	var v3032 int64
	_ = v3032
	var v3034 int64
	_ = v3034
	var v3036 int64
	_ = v3036
	var v3040 int32
	_ = v3040
	var v3049 int64
	_ = v3049
	var __phi3049 int64
	_ = __phi3049
	var v3050 int64
	_ = v3050
	var __phi3050 int64
	_ = __phi3050
	var v3051 int64
	_ = v3051
	var __phi3051 int64
	_ = __phi3051
	var v3052 int64
	_ = v3052
	var __phi3052 int64
	_ = __phi3052
	var v3053 int64
	_ = v3053
	var __phi3053 int64
	_ = __phi3053
	var v3054 int32
	_ = v3054
	var __phi3054 int32
	_ = __phi3054
	var v3063 int64
	_ = v3063
	var v3066 int64
	_ = v3066
	var v3068 int64
	_ = v3068
	var v3070 int64
	_ = v3070
	var v3071 int64
	_ = v3071
	var v3086 int32
	_ = v3086
	var v3096 int64
	_ = v3096
	var v3097 int64
	_ = v3097
	var v3111 int64
	_ = v3111
	var v3112 int64
	_ = v3112
	var v3115 int64
	_ = v3115
	var v3125 int64
	_ = v3125
	var v3126 int64
	_ = v3126
	var v3139 int32
	_ = v3139
	var v3142 int32
	_ = v3142
	var v3144 int32
	_ = v3144
	var v3145 int32
	_ = v3145
	var v3146 int64
	_ = v3146
	var v3147 int64
	_ = v3147
	var v3148 int64
	_ = v3148
	var v3150 int64
	_ = v3150
	var v3152 int64
	_ = v3152
	var v3153 int64
	_ = v3153
	var v3156 int64
	_ = v3156
	var v3158 int64
	_ = v3158
	var v3159 int64
	_ = v3159
	var v3161 int32
	_ = v3161
	var v3163 int32
	_ = v3163
	var v3165 int32
	_ = v3165
	var v3170 int64
	_ = v3170
	var v3171 int64
	_ = v3171
	var v3183 int64
	_ = v3183
	var v3184 int64
	_ = v3184
	var v3186 int64
	_ = v3186
	var v3188 int64
	_ = v3188
	var v3191 int64
	_ = v3191
	var v3193 int64
	_ = v3193
	var v3195 int64
	_ = v3195
	var v3197 int64
	_ = v3197
	var v3218 int64
	_ = v3218
	var v3221 int64
	_ = v3221
	var v3256 int64
	_ = v3256
	var v3260 int64
	_ = v3260
	var v3269 int64
	_ = v3269
	var v3270 int64
	_ = v3270
	var v3271 int64
	_ = v3271
	var v3272 int64
	_ = v3272
	var v3273 int64
	_ = v3273
	var v3274 int32
	_ = v3274
	var v3283 int64
	_ = v3283
	var v3285 int64
	_ = v3285
	var v3287 int64
	_ = v3287
	var v3296 int64
	_ = v3296
	var v3298 int64
	_ = v3298
	var v3300 int64
	_ = v3300
	var v3302 int64
	_ = v3302
	var v3306 int32
	_ = v3306
	var v3315 int64
	_ = v3315
	var __phi3315 int64
	_ = __phi3315
	var v3316 int64
	_ = v3316
	var __phi3316 int64
	_ = __phi3316
	var v3317 int64
	_ = v3317
	var __phi3317 int64
	_ = __phi3317
	var v3318 int64
	_ = v3318
	var __phi3318 int64
	_ = __phi3318
	var v3319 int64
	_ = v3319
	var __phi3319 int64
	_ = __phi3319
	var v3320 int32
	_ = v3320
	var __phi3320 int32
	_ = __phi3320
	var v3329 int64
	_ = v3329
	var v3332 int64
	_ = v3332
	var v3334 int64
	_ = v3334
	var v3336 int64
	_ = v3336
	var v3337 int64
	_ = v3337
	var v3352 int32
	_ = v3352
	var v3354 int32
	_ = v3354
	var v3356 int32
	_ = v3356
	var v3360 int32
	_ = v3360
	var v3365 int64
	_ = v3365
	var v3366 int64
	_ = v3366
	var v3381 int32
	_ = v3381
	var v3386 int64
	_ = v3386
	var v3387 int64
	_ = v3387
	var v3389 int64
	_ = v3389
	var v3391 int64
	_ = v3391
	var v3394 int64
	_ = v3394
	var v3396 int64
	_ = v3396
	var v3398 int64
	_ = v3398
	var v3400 int64
	_ = v3400
	var v3423 int64
	_ = v3423
	var v3461 int64
	_ = v3461
	var v3470 int64
	_ = v3470
	var v3471 int64
	_ = v3471
	var v3472 int64
	_ = v3472
	var v3473 int64
	_ = v3473
	var v3474 int64
	_ = v3474
	var v3475 int32
	_ = v3475
	var v3484 int64
	_ = v3484
	var v3486 int64
	_ = v3486
	var v3488 int64
	_ = v3488
	var v3497 int64
	_ = v3497
	var v3499 int64
	_ = v3499
	var v3501 int64
	_ = v3501
	var v3503 int64
	_ = v3503
	var v3507 int32
	_ = v3507
	var v3516 int64
	_ = v3516
	var __phi3516 int64
	_ = __phi3516
	var v3517 int64
	_ = v3517
	var __phi3517 int64
	_ = __phi3517
	var v3518 int64
	_ = v3518
	var __phi3518 int64
	_ = __phi3518
	var v3519 int64
	_ = v3519
	var __phi3519 int64
	_ = __phi3519
	var v3520 int64
	_ = v3520
	var __phi3520 int64
	_ = __phi3520
	var v3521 int32
	_ = v3521
	var __phi3521 int32
	_ = __phi3521
	var v3530 int64
	_ = v3530
	var v3533 int64
	_ = v3533
	var v3535 int64
	_ = v3535
	var v3537 int64
	_ = v3537
	var v3538 int64
	_ = v3538
	var v3553 int32
	_ = v3553
	var v3562 int64
	_ = v3562
	var v3563 int64
	_ = v3563
	var v3573 int32
	_ = v3573
	var v3579 int32
	_ = v3579
	var v3585 int64
	_ = v3585
	var v3594 int64
	_ = v3594
	var v3595 int64
	_ = v3595
	var v3596 int64
	_ = v3596
	var v3597 int64
	_ = v3597
	var v3599 int32
	_ = v3599
	var v3604 int64
	_ = v3604
	var v3608 int64
	_ = v3608
	var v3610 int64
	_ = v3610
	var v3612 int64
	_ = v3612
	var v3621 int64
	_ = v3621
	var v3623 int64
	_ = v3623
	var v3625 int64
	_ = v3625
	var v3627 int64
	_ = v3627
	var v3631 int32
	_ = v3631
	var v3640 int64
	_ = v3640
	var __phi3640 int64
	_ = __phi3640
	var v3641 int64
	_ = v3641
	var __phi3641 int64
	_ = __phi3641
	var v3642 int64
	_ = v3642
	var __phi3642 int64
	_ = __phi3642
	var v3643 int64
	_ = v3643
	var __phi3643 int64
	_ = __phi3643
	var v3645 int32
	_ = v3645
	var __phi3645 int32
	_ = __phi3645
	var v3649 int64
	_ = v3649
	var __phi3649 int64
	_ = __phi3649
	var v3654 int64
	_ = v3654
	var v3657 int64
	_ = v3657
	var v3659 int64
	_ = v3659
	var v3661 int64
	_ = v3661
	var v3662 int64
	_ = v3662
	var v3677 int32
	_ = v3677
	var v3678 int64
	_ = v3678
	var v3680 int64
	_ = v3680
	var v3682 int64
	_ = v3682
	var v3685 int64
	_ = v3685
	var v3687 int64
	_ = v3687
	var v3689 int64
	_ = v3689
	var v3691 int64
	_ = v3691
	var v3776 int32
	_ = v3776
	var v3777 int32
	_ = v3777
	var v3781 int32
	_ = v3781
	var v3787 int32
	_ = v3787
	var v3796 int32
	_ = v3796
	var v3805 int32
	_ = v3805
	var v3809 int32
	_ = v3809
	var v3811 int32
	_ = v3811
	var v3812 int32
	_ = v3812
	var v3815 int32
	_ = v3815
	var v3818 int32
	_ = v3818
	var v3820 int32
	_ = v3820
	var v3822 int32
	_ = v3822
	var v3823 int32
	_ = v3823
	var v3825 int32
	_ = v3825
	var v3826 int32
	_ = v3826
	var v3834 int32
	_ = v3834
	var v3835 int32
	_ = v3835
	var v3839 int32
	_ = v3839
	var v3849 int32
	_ = v3849
	var v3850, v3850__h uint64
	_, _ = v3850, v3850__h
	var v3852, v3852__h uint64
	_, _ = v3852, v3852__h
	var v3853, v3853__h uint64
	_, _ = v3853, v3853__h
	var v3856 int32
	_ = v3856
	var v3861 int32
	_ = v3861
	var v3867 int32
	_ = v3867
	var v3874 int32
	_ = v3874
	var v3887 int32
	_ = v3887
	var v3894 int32
	_ = v3894
	var v3903 int32
	_ = v3903
	var v3904 int32
	_ = v3904
	var v3907 int32
	_ = v3907
	var v3908 int32
	_ = v3908
	var v3910 int32
	_ = v3910
	var v3916 int32
	_ = v3916
	var v3923 int32
	_ = v3923
	var v3933 int32
	_ = v3933
	var v3940 int32
	_ = v3940
	var v3943 int32
	_ = v3943
	var v3947 int32
	_ = v3947
	var v3966 int32
	_ = v3966
	var v3973 int32
	_ = v3973
	var v3980 int32
	_ = v3980
	var v3982 int32
	_ = v3982
	var v3989 int32
	_ = v3989
	var v3990, v3990__h uint64
	_, _ = v3990, v3990__h
	var v3992, v3992__h uint64
	_, _ = v3992, v3992__h
	var v3993, v3993__h uint64
	_, _ = v3993, v3993__h
	var v3996 int32
	_ = v3996
	var v4001 int32
	_ = v4001
	var v4004 int32
	_ = v4004
	var v4008 int32
	_ = v4008
	var v4013 int32
	_ = v4013
	var v4026 int32
	_ = v4026
	var v4033 int32
	_ = v4033
	var v4034 int32
	_ = v4034
	var v4039 int32
	_ = v4039
	var v4049 int32
	_ = v4049
	var v4050 int32
	_ = v4050
	var v4051 int32
	_ = v4051
	var v4053 int32
	_ = v4053
	var v4054 int32
	_ = v4054
	var v4056 int32
	_ = v4056
	var v4058 int32
	_ = v4058
	var v4060 int32
	_ = v4060
	var v4064 int32
	_ = v4064
	var v4069 int32
	_ = v4069
	var v4082 int32
	_ = v4082
	var v4086 int32
	_ = v4086
	var v4091 int32
	_ = v4091
	var v4101 int32
	_ = v4101
	var v4102 int32
	_ = v4102
	var v4103 int32
	_ = v4103
	var v4105 int32
	_ = v4105
	var v4106 int32
	_ = v4106
	var v4107 int32
	_ = v4107
	var v4110 int32
	_ = v4110
	var v4111 int32
	_ = v4111
	var v4113 int32
	_ = v4113
	var v4114 int32
	_ = v4114
	var v4115 int32
	_ = v4115
	var v4118 int32
	_ = v4118
	var v4119 int32
	_ = v4119
	var v4121 int32
	_ = v4121
	var v4122 int32
	_ = v4122
	var v4123 int32
	_ = v4123
	var v4126 int32
	_ = v4126
	var v4127 int32
	_ = v4127
	var v4129 int32
	_ = v4129
	var v4134 int32
	_ = v4134
	var v4187 int32
	_ = v4187
	v11 = int32(0)
	v21 = m.G0
	v23 = v21 + int32(-64)
	m.G0 = v23
	v25 = int32(-173)
	if l5 == v11 {
		v4187 = v25
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v23 - int32(-64)
	return v4187
L2:
	;
	if l0 == int32(0) {
		v4187 = v25
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(int32(16)) < base.Ui32(l7) {
		v4187 = v25
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l7 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v33 = l6
	goto L7
L6:
	;
	v33 = int32(1)
	goto L7
L7:
	;
	if v33 == int32(0) {
		v4187 = v25
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if base.Ui32(l7) < base.Ui32(int32(12)) {
		v4187 = v25
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v38 = int32(0)
	if base.B2i32(l8 == v38)&base.B2i32(l9 != v38) != 0 {
		v4187 = v25
		goto L1
	} else {
		goto L10
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = int32(0)
	if l5 == int32(12) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	base.Simd_p_fx633(m, v23)
	v1255 = int32(base.Ui32(l3) >> (uint(int32(4)) % 32))
	if v1255 != 0 {
		goto L97
	} else {
		goto L98
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4))) = int32(16777216)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4))) = v49
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 8))) = v51
	goto L11
L13:
	;
	goto L14
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v54 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v54
	v57 = l0 + int32(292)
	v63 = int64(0)
	v77 = m.G0
	v79 = v77 - int32(32)
	if v57 == v54 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v53
	goto L11
L16:
	;
	goto L15
L17:
	;
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 8)))
	v83 = int64(56)
	v85 = int64(65280)
	v87 = int64(40)
	v90 = int64(16711680)
	v92 = int64(24)
	v94 = int64(4278190080)
	v96 = int64(8)
	v117 = v82<<(uint(v83)%64) | v82&v85<<(uint(v87)%64) | (v82&v90<<(uint(v92)%64) | v82&v94<<(uint(v96)%64)) | (int64(base.Ui64(v82)>>(uint(v96)%64))&v94 | int64(base.Ui64(v82)>>(uint(v92)%64))&v90 | (int64(base.Ui64(v82)>>(uint(v87)%64))&v85 | int64(base.Ui64(v82)>>(uint(v83)%64))))
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
	v153 = v118<<(uint(v83)%64) | v118&v85<<(uint(v87)%64) | (v118&v90<<(uint(v92)%64) | v118&v94<<(uint(v96)%64)) | (int64(base.Ui64(v118)>>(uint(v96)%64))&v94 | int64(base.Ui64(v118)>>(uint(v92)%64))&v90 | (int64(base.Ui64(v118)>>(uint(v87)%64))&v85 | int64(base.Ui64(v118)>>(uint(v83)%64))))
	goto L19
L18:
	;
	if l5 != 0 {
		goto L52
	} else {
		goto L53
	}
L19:
	;
	v156 = int64(0)
	goto L18
L51:
	;
	if v1043 != 0 {
		goto L86
	} else {
		goto L87
	}
L52:
	;
	v609 = l4
	goto L54
L53:
	;
	v609 = int32(0)
	goto L54
L54:
	;
	if v609 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
	v1032 = v63
	v1033 = v156
	v1043 = v612
	goto L51
L56:
	;
	goto L57
L57:
	;
	v614 = int32(base.Ui32(l5) >> (uint(int32(4)) % 32))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
	if v615 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v616 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4))))
	v617 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4))))
	v618 = int64(32)
	v620 = v616 | v617<<(uint(v618)%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 8))) = v620
	v622 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 28, 4))))
	v623 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4))))
	v626 = v622 | v623<<(uint(v618)%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 24, 8))) = v626
	v628 = v626
	v629 = v620
	goto L60
L59:
	;
	v628 = v63
	v629 = v156
	goto L60
L60:
	;
	v631 = l5 & int32(15)
	if v614 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v633 = v614
	v635 = l4
	v640 = v628
	v641 = v629
	goto L64
L62:
	;
	v830 = l4
	v835 = v628
	v836 = v629
	goto L63
L63:
	;
	if v631 == int32(0) {
		v1032 = v835
		v1033 = v836
		v1043 = v615
		goto L51
	} else {
		goto L73
	}
L64:
	;
	v653 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 8, 8)))
	v654 = int64(56)
	v656 = int64(65280)
	v658 = int64(40)
	v661 = int64(16711680)
	v663 = int64(24)
	v665 = int64(4278190080)
	v667 = int64(8)
	v688 = v653<<(uint(v654)%64) | v653&v656<<(uint(v658)%64) | (v653&v661<<(uint(v663)%64) | v653&v665<<(uint(v667)%64)) | (int64(base.Ui64(v653)>>(uint(v667)%64))&v665 | int64(base.Ui64(v653)>>(uint(v663)%64))&v661 | (int64(base.Ui64(v653)>>(uint(v658)%64))&v656 | int64(base.Ui64(v653)>>(uint(v654)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 8))) = v688
	v691 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 0, 8)))
	v726 = v691<<(uint(v654)%64) | v691&v656<<(uint(v658)%64) | (v691&v661<<(uint(v663)%64) | v691&v665<<(uint(v667)%64)) | (int64(base.Ui64(v691)>>(uint(v667)%64))&v665 | int64(base.Ui64(v691)>>(uint(v663)%64))&v661 | (int64(base.Ui64(v691)>>(uint(v658)%64))&v656 | int64(base.Ui64(v691)>>(uint(v654)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8))) = v726
	v730 = int64(0)
	v739 = v688 ^ v640
	v740 = v730
	v741 = v730
	v742 = v726 ^ v641
	v743 = v153
	v744 = int32(64)
	goto L66
L65:
	;
	v830 = v824
	v835 = v804
	v836 = v806
	goto L63
L66:
	;
	v753 = int64(63)
	v755 = int64(1)
	v757 = v742<<(uint(v753)%64) | int64(base.Ui64(v739)>>(uint(v755)%64))
	v766 = (int64(0)-v739&v755)&int64(-2233785415175766016) ^ int64(base.Ui64(v742)>>(uint(v755)%64))
	v768 = v743 >> (uint(v753) % 64)
	v770 = v739&v768 ^ v740
	v772 = v742&v768 ^ v741
	v776 = v744 - int32(1)
	if v776 != 0 {
		v739 = v757
		v740 = v770
		v741 = v772
		v742 = v766
		v743 = v743 << (uint(v755) % 64)
		v744 = v776
		goto L66
	} else {
		goto L68
	}
L67:
	;
	__phi785 = v757
	__phi786 = v770
	__phi787 = v772
	__phi788 = v766
	__phi789 = v117
	__phi790 = int32(64)
	v785 = __phi785
	v786 = __phi786
	v787 = __phi787
	v788 = __phi788
	v789 = __phi789
	v790 = __phi790
	goto L69
L68:
	;
	goto L67
L69:
	;
	v799 = int64(63)
	v802 = v789 >> (uint(v799) % 64)
	v804 = v785&v802 ^ v786
	v806 = v788&v802 ^ v787
	v807 = int64(1)
	v822 = v790 - int32(1)
	if v822 != 0 {
		__phi785 = v788<<(uint(v799)%64) | int64(base.Ui64(v785)>>(uint(v807)%64))
		__phi786 = v804
		__phi787 = v806
		__phi788 = (int64(0)-v785&v807)&int64(-2233785415175766016) ^ int64(base.Ui64(v788)>>(uint(v807)%64))
		__phi789 = v789 << (uint(v807) % 64)
		__phi790 = v822
		v785 = __phi785
		v786 = __phi786
		v787 = __phi787
		v788 = __phi788
		v789 = __phi789
		v790 = __phi790
		goto L69
	} else {
		goto L71
	}
L70:
	;
	v824 = v635 + int32(16)
	v826 = v633 - int32(1)
	if v826 != 0 {
		v633 = v826
		v635 = v824
		v640 = v804
		v641 = v806
		goto L64
	} else {
		goto L72
	}
L71:
	;
	goto L70
L72:
	;
	goto L65
L73:
	;
	v851 = int32(16) - v631
	if v851 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	base.MemoryFill(m, v631|v79, int32(0), v851)
	goto L76
L75:
	;
	goto L76
L76:
	;
	if v631 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	base.MemoryCopy(m, v79, v830, v631)
	goto L79
L78:
	;
	goto L79
L79:
	;
	v856 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 8)))
	v857 = int64(56)
	v859 = int64(65280)
	v861 = int64(40)
	v864 = int64(16711680)
	v866 = int64(24)
	v868 = int64(4278190080)
	v870 = int64(8)
	v893 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8)))
	v931 = int64(0)
	v940 = v835 ^ (v856<<(uint(v857)%64) | v856&v859<<(uint(v861)%64) | (v856&v864<<(uint(v866)%64) | v856&v868<<(uint(v870)%64)) | (int64(base.Ui64(v856)>>(uint(v870)%64))&v868 | int64(base.Ui64(v856)>>(uint(v866)%64))&v864 | (int64(base.Ui64(v856)>>(uint(v861)%64))&v859 | int64(base.Ui64(v856)>>(uint(v857)%64)))))
	v941 = v931
	v942 = v931
	v943 = v836 ^ (v893<<(uint(v857)%64) | v893&v859<<(uint(v861)%64) | (v893&v864<<(uint(v866)%64) | v893&v868<<(uint(v870)%64)) | (int64(base.Ui64(v893)>>(uint(v870)%64))&v868 | int64(base.Ui64(v893)>>(uint(v866)%64))&v864 | (int64(base.Ui64(v893)>>(uint(v861)%64))&v859 | int64(base.Ui64(v893)>>(uint(v857)%64)))))
	v944 = v153
	v945 = int32(64)
	goto L80
L80:
	;
	v954 = int64(63)
	v956 = int64(1)
	v958 = v943<<(uint(v954)%64) | int64(base.Ui64(v940)>>(uint(v956)%64))
	v967 = (int64(0)-v940&v956)&int64(-2233785415175766016) ^ int64(base.Ui64(v943)>>(uint(v956)%64))
	v969 = v944 >> (uint(v954) % 64)
	v971 = v940&v969 ^ v941
	v973 = v943&v969 ^ v942
	v977 = v945 - int32(1)
	if v977 != 0 {
		v940 = v958
		v941 = v971
		v942 = v973
		v943 = v967
		v944 = v944 << (uint(v956) % 64)
		v945 = v977
		goto L80
	} else {
		goto L82
	}
L81:
	;
	__phi986 = v958
	__phi987 = v971
	__phi988 = v973
	__phi989 = v967
	__phi990 = v117
	__phi991 = int32(64)
	v986 = __phi986
	v987 = __phi987
	v988 = __phi988
	v989 = __phi989
	v990 = __phi990
	v991 = __phi991
	goto L83
L82:
	;
	goto L81
L83:
	;
	v1000 = int64(63)
	v1003 = v990 >> (uint(v1000) % 64)
	v1005 = v986&v1003 ^ v987
	v1007 = v989&v1003 ^ v988
	v1008 = int64(1)
	v1023 = v991 - int32(1)
	if v1023 != 0 {
		__phi986 = v989<<(uint(v1000)%64) | int64(base.Ui64(v986)>>(uint(v1008)%64))
		__phi987 = v1005
		__phi988 = v1007
		__phi989 = (int64(0)-v986&v1008)&int64(-2233785415175766016) ^ int64(base.Ui64(v989)>>(uint(v1008)%64))
		__phi990 = v990 << (uint(v1008) % 64)
		__phi991 = v1023
		v986 = __phi986
		v987 = __phi987
		v988 = __phi988
		v989 = __phi989
		v990 = __phi990
		v991 = __phi991
		goto L83
	} else {
		goto L85
	}
L84:
	;
	v1032 = v1005
	v1033 = v1007
	v1043 = v615
	goto L51
L85:
	;
	goto L84
L86:
	;
	v1049 = v1043
	goto L88
L87:
	;
	v1049 = v54
	goto L88
L88:
	;
	v1055 = int64(0)
	v1064 = v1055
	v1065 = v1032 ^ base.I64_extend_i32_u(l5)<<(uint(int64(3))%64)
	v1066 = base.I64_extend_i32_u(v1049)<<(uint(int64(3))%64) ^ v1033
	v1067 = v1055
	v1069 = int32(64)
	v1074 = v153
	goto L89
L89:
	;
	v1078 = int64(63)
	v1080 = int64(1)
	v1082 = v1066<<(uint(v1078)%64) | int64(base.Ui64(v1065)>>(uint(v1080)%64))
	v1091 = (int64(0)-v1065&v1080)&int64(-2233785415175766016) ^ int64(base.Ui64(v1066)>>(uint(v1080)%64))
	v1093 = v1074 >> (uint(v1078) % 64)
	v1095 = v1065&v1093 ^ v1067
	v1097 = v1066&v1093 ^ v1064
	v1101 = v1069 - int32(1)
	if v1101 != 0 {
		v1064 = v1097
		v1065 = v1082
		v1066 = v1091
		v1067 = v1095
		v1069 = v1101
		v1074 = v1074 << (uint(v1080) % 64)
		goto L89
	} else {
		goto L91
	}
L90:
	;
	__phi1110 = v1097
	__phi1111 = v1082
	__phi1112 = v1091
	__phi1113 = v1095
	__phi1115 = int32(64)
	__phi1119 = v117
	v1110 = __phi1110
	v1111 = __phi1111
	v1112 = __phi1112
	v1113 = __phi1113
	v1115 = __phi1115
	v1119 = __phi1119
	goto L92
L91:
	;
	goto L90
L92:
	;
	v1124 = int64(63)
	v1127 = v1119 >> (uint(v1124) % 64)
	v1129 = v1111&v1127 ^ v1113
	v1131 = v1112&v1127 ^ v1110
	v1132 = int64(1)
	v1147 = v1115 - int32(1)
	if v1147 != 0 {
		__phi1110 = v1131
		__phi1111 = v1112<<(uint(v1124)%64) | int64(base.Ui64(v1111)>>(uint(v1132)%64))
		__phi1112 = (int64(0)-v1111&v1132)&int64(-2233785415175766016) ^ int64(base.Ui64(v1112)>>(uint(v1132)%64))
		__phi1113 = v1129
		__phi1115 = v1147
		__phi1119 = v1119 << (uint(v1132) % 64)
		v1110 = __phi1110
		v1111 = __phi1111
		v1112 = __phi1112
		v1113 = __phi1113
		v1115 = __phi1115
		v1119 = __phi1119
		goto L92
	} else {
		goto L94
	}
L93:
	;
	v1148 = int64(56)
	v1150 = int64(65280)
	v1152 = int64(40)
	v1155 = int64(16711680)
	v1157 = int64(24)
	v1159 = int64(4278190080)
	v1161 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 24, 8))) = v1129<<(uint(v1148)%64) | v1129&v1150<<(uint(v1152)%64) | (v1129&v1155<<(uint(v1157)%64) | v1129&v1159<<(uint(v1161)%64)) | (int64(base.Ui64(v1129)>>(uint(v1161)%64))&v1159 | int64(base.Ui64(v1129)>>(uint(v1157)%64))&v1155 | (int64(base.Ui64(v1129)>>(uint(v1152)%64))&v1150 | int64(base.Ui64(v1129)>>(uint(v1148)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 8))) = v1131<<(uint(v1148)%64) | v1131&v1150<<(uint(v1152)%64) | (v1131&v1155<<(uint(v1157)%64) | v1131&v1159<<(uint(v1161)%64)) | (int64(base.Ui64(v1131)>>(uint(v1161)%64))&v1159 | int64(base.Ui64(v1131)>>(uint(v1157)%64))&v1155 | (int64(base.Ui64(v1131)>>(uint(v1152)%64))&v1150 | int64(base.Ui64(v1131)>>(uint(v1148)%64))))
	goto L95
L94:
	;
	goto L93
L95:
	;
	base.MemoryCopy(m, v21+int32(-16), v79+int32(16), int32(16))
	goto L16
L96:
	;
	v2192 = l3 & int32(15)
	if v2192 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L97:
	;
	v1256 = base.B2i32(l1 != l2)
	goto L99
L98:
	;
	v1256 = int32(0)
	goto L99
L99:
	;
	if v1256 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	if v1255 == int32(0) {
		v2175 = l1
		v2190 = l2
		goto L96
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v1495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 1))))
	v1496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 61, 1))))
	v1497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 62, 1))))
	v1498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 63, 1))))
	v1503 = v1255
	v1504 = l1
	v1509 = v1498
	v1510 = v1497
	v1512 = v1496
	v1513 = v1495
	goto L117
L103:
	;
	v1261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 1))))
	v1262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 61, 1))))
	v1263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 62, 1))))
	v1264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 63, 1))))
	v1269 = v1255
	v1276 = v1264
	v1278 = v11
	v1279 = v1263
	v1280 = v1262
	v1282 = v1261
	goto L104
L104:
	;
	v1285 = int32(255)
	v1288 = v1276&v1285 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 63, 1))) = uint8(v1288)
	if v1288&v1285 == v1288 {
		v1314 = v1279
		v1315 = v1280
		v1316 = v1282
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v2175 = l1 + v1490
	v2190 = l2 + v1490
	goto L96
L106:
	;
	v1317 = int32(-226)
	v1318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v1318) {
		v4187 = v1317
		goto L1
	} else {
		goto L110
	}
L107:
	;
	v1293 = int32(255)
	v1296 = v1279&v1293 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 62, 1))) = uint8(v1296)
	if v1296&v1293 == v1296 {
		v1314 = v1296
		v1315 = v1280
		v1316 = v1282
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v1301 = int32(255)
	v1304 = v1280&v1301 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 61, 1))) = uint8(v1304)
	v1306 = int32(0)
	if v1304&v1301 == v1304 {
		v1314 = v1306
		v1315 = v1304
		v1316 = v1282
		goto L106
	} else {
		goto L109
	}
L109:
	;
	v1311 = v1282 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 1))) = uint8(v1311)
	v1314 = v1306
	v1315 = int32(0)
	v1316 = v1311
	goto L106
L110:
	;
	v1322 = int32(base.Ui32(v1318) >> (uint(int32(1)) % 32))
	if v1322 == int32(0) {
		v4187 = v1317
		goto L1
	} else {
		goto L111
	}
L111:
	;
	F_AesEncrypt_C(m, l0, v21+int32(-16), v21+int32(-48), v1322, v21+int32(-52))
	mBase = m.M
	v1332 = l2 + v1278
	v1333 = l1 + v1278
	if (v1332|v1333)&int32(3) != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v1490 = v1278 + int32(16)
	v1492 = v1269 - int32(1)
	if v1492 != 0 {
		v1269 = v1492
		v1276 = v1288
		v1278 = v1490
		v1279 = v1314
		v1280 = v1315
		v1282 = v1316
		goto L104
	} else {
		goto L116
	}
L113:
	;
	v1337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332)), 0, 1))))
	v1338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 1))))
	v1339 = v1337 ^ v1338
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 1))) = uint8(v1339)
	v1341 = int32(1)
	v1345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1341)), 0, 1))))
	v1346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 17, 1))))
	v1347 = v1345 ^ v1346
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1341)), 0, 1))) = uint8(v1347)
	v1349 = int32(2)
	v1353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1349)), 0, 1))))
	v1354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 18, 1))))
	v1355 = v1353 ^ v1354
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1349)), 0, 1))) = uint8(v1355)
	v1357 = int32(3)
	v1361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1357)), 0, 1))))
	v1362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 19, 1))))
	v1363 = v1361 ^ v1362
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1357)), 0, 1))) = uint8(v1363)
	v1365 = int32(4)
	v1369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1365)), 0, 1))))
	v1370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 1))))
	v1371 = v1369 ^ v1370
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1365)), 0, 1))) = uint8(v1371)
	v1373 = int32(5)
	v1377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1373)), 0, 1))))
	v1378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 21, 1))))
	v1379 = v1377 ^ v1378
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1373)), 0, 1))) = uint8(v1379)
	v1381 = int32(6)
	v1385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1381)), 0, 1))))
	v1386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 22, 1))))
	v1387 = v1385 ^ v1386
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1381)), 0, 1))) = uint8(v1387)
	v1389 = int32(7)
	v1393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1389)), 0, 1))))
	v1394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 23, 1))))
	v1395 = v1393 ^ v1394
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1389)), 0, 1))) = uint8(v1395)
	v1397 = int32(8)
	v1401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1397)), 0, 1))))
	v1402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 1))))
	v1403 = v1401 ^ v1402
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1397)), 0, 1))) = uint8(v1403)
	v1405 = int32(9)
	v1409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1405)), 0, 1))))
	v1410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 25, 1))))
	v1411 = v1409 ^ v1410
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1405)), 0, 1))) = uint8(v1411)
	v1413 = int32(10)
	v1417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1413)), 0, 1))))
	v1418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 26, 1))))
	v1419 = v1417 ^ v1418
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1413)), 0, 1))) = uint8(v1419)
	v1421 = int32(11)
	v1425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1421)), 0, 1))))
	v1426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 27, 1))))
	v1427 = v1425 ^ v1426
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1421)), 0, 1))) = uint8(v1427)
	v1429 = int32(12)
	v1433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1429)), 0, 1))))
	v1434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 1))))
	v1435 = v1433 ^ v1434
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1429)), 0, 1))) = uint8(v1435)
	v1437 = int32(13)
	v1441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1437)), 0, 1))))
	v1442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 29, 1))))
	v1443 = v1441 ^ v1442
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1437)), 0, 1))) = uint8(v1443)
	v1445 = int32(14)
	v1449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1445)), 0, 1))))
	v1450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 30, 1))))
	v1451 = v1449 ^ v1450
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1445)), 0, 1))) = uint8(v1451)
	v1453 = int32(15)
	v1457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1453)), 0, 1))))
	v1458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 31, 1))))
	v1459 = v1457 ^ v1458
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1453)), 0, 1))) = uint8(v1459)
	goto L112
L114:
	;
	goto L115
L115:
	;
	v1461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332)), 0, 4)))
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 4))) = v1461 ^ v1462
	v1465 = int32(4)
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1465)), 0, 4)))
	v1470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1465)), 0, 4))) = v1469 ^ v1470
	v1473 = int32(8)
	v1477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1473)), 0, 4)))
	v1478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1473)), 0, 4))) = v1477 ^ v1478
	v1481 = int32(12)
	v1485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332+v1481)), 0, 4)))
	v1486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+v1481)), 0, 4))) = v1485 ^ v1486
	goto L112
L116:
	;
	goto L105
L117:
	;
	v1519 = int32(255)
	v1522 = v1509&v1519 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 63, 1))) = uint8(v1522)
	if v1522&v1519 == v1522 {
		v1548 = v1510
		v1549 = v1512
		v1550 = v1513
		goto L119
	} else {
		goto L120
	}
L118:
	;
	v1560 = l3 & int32(-16)
	if l1 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L119:
	;
	base.Simd_p_fx634(m, v23, v1504)
	v1556 = v1504 + int32(16)
	v1558 = v1503 - int32(1)
	if v1558 != 0 {
		v1503 = v1558
		v1504 = v1556
		v1509 = v1522
		v1510 = v1548
		v1512 = v1549
		v1513 = v1550
		goto L117
	} else {
		goto L123
	}
L120:
	;
	v1527 = int32(255)
	v1530 = v1510&v1527 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 62, 1))) = uint8(v1530)
	if v1530&v1527 == v1530 {
		v1548 = v1530
		v1549 = v1512
		v1550 = v1513
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v1535 = int32(255)
	v1538 = v1512&v1535 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 61, 1))) = uint8(v1538)
	v1540 = int32(0)
	if v1538&v1535 == v1538 {
		v1548 = v1540
		v1549 = v1538
		v1550 = v1513
		goto L119
	} else {
		goto L122
	}
L122:
	;
	v1545 = v1513 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 1))) = uint8(v1545)
	v1548 = v1540
	v1549 = int32(0)
	v1550 = v1545
	goto L119
L123:
	;
	goto L118
L124:
	;
	if (l1|l2)&int32(3) == int32(0) {
		goto L131
	} else {
		goto L132
	}
L125:
	;
	v1563 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v1563
	if v1560 == v1563 {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v1578 = v1563
	goto L127
L127:
	;
	v1588 = l1 + v1578
	v1589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	F_AesEncrypt_C(m, l0, v1588, v1588, int32(base.Ui32(v1589)>>(uint(int32(1))%32)), v21+int32(-48))
	mBase = m.M
	v1596 = v1578 + int32(16)
	if base.Ui32(v1596) < base.Ui32(v1560) {
		v1578 = v1596
		goto L127
	} else {
		goto L129
	}
L128:
	;
	goto L124
L129:
	;
	goto L128
L130:
	;
	v2175 = v1556
	v2190 = l2 + v1560
	goto L96
L131:
	;
	if v1560 == int32(0) {
		goto L130
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	if (l1^l2)&int32(3) == int32(0) {
		goto L148
	} else {
		goto L149
	}
L134:
	;
	v1627 = l2 + v1560
	v1629 = l2 + int32(4)
	if base.Ui32(v1629) < base.Ui32(v1627) {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v1712 = v1692
	v1718 = v1698
	goto L145
L136:
	;
	v1631 = v1627
	goto L138
L137:
	;
	v1631 = v1629
	goto L138
L138:
	;
	v1632 = l2 ^ int32(-1) + v1631
	if base.Ui32(v1632) < base.Ui32(int32(76)) {
		v1692 = l2
		v1698 = l1
		goto L135
	} else {
		goto L139
	}
L139:
	;
	v1638 = v1632&int32(-4) + int32(4)
	if base.B2i32(base.Ui32(l1) < base.Ui32(l2+v1638))&base.B2i32(base.Ui32(l2) < base.Ui32(l1+v1638)) != 0 {
		v1692 = l2
		v1698 = l1
		goto L135
	} else {
		goto L140
	}
L140:
	;
	v1644 = int32(2)
	v1647 = int32(base.Ui32(v1632)>>(uint(v1644)%32)) + int32(1)
	v1649 = v1647 & int32(2147483644)
	v1651 = v1649 << (uint(v1644) % 32)
	v1665 = l1
	v1669 = l2
	v1671 = v1649
	goto L141
L141:
	;
	v1674 = int32(0)
	base.Simd_p_fx40(m, v1665, v1669)
	v1681 = int32(16)
	v1686 = v1671 - int32(4)
	if v1686 != 0 {
		v1665 = v1665 + v1681
		v1669 = v1669 + v1681
		v1671 = v1686
		goto L141
	} else {
		goto L143
	}
L142:
	;
	if v1649 == v1647 {
		goto L130
	} else {
		goto L144
	}
L143:
	;
	goto L142
L144:
	;
	v1692 = l2 + v1651
	v1698 = l1 + v1651
	goto L135
L145:
	;
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1718)), 0, 4)))
	v1729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1712)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1718)), 0, 4))) = v1728 ^ v1729
	v1732 = int32(4)
	v1735 = v1712 + v1732
	if base.Ui32(v1735) < base.Ui32(v1627) {
		v1712 = v1735
		v1718 = v1718 + v1732
		goto L145
	} else {
		goto L147
	}
L146:
	;
	goto L130
L147:
	;
	goto L146
L148:
	;
	if l1&int32(3) == int32(0) {
		v1800 = l2
		v1801 = l1
		v1802 = v1560
		goto L152
	} else {
		goto L153
	}
L149:
	;
	v1959 = l1
	v1961 = l2
	v1964 = v1560
	goto L150
L150:
	;
	if v1964 == int32(0) {
		goto L130
	} else {
		goto L184
	}
L151:
	;
	v1959 = v1937
	v1961 = v1939
	v1964 = v1802 & int32(3)
	goto L150
L152:
	;
	if base.Ui32(v1802) < base.Ui32(int32(4)) {
		goto L164
	} else {
		goto L165
	}
L153:
	;
	if v1560 == int32(0) {
		v1800 = l2
		v1801 = l1
		v1802 = v1560
		goto L152
	} else {
		goto L154
	}
L154:
	;
	v1748 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v1749 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v1750 = v1748 ^ v1749
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v1750)
	v1753 = l1 + int32(1)
	if v1753&int32(3) == int32(0) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v1758 = int32(1)
	v1800 = l2 + v1758
	v1801 = v1753
	v1802 = v1560 - v1758
	goto L152
L156:
	;
	goto L157
L157:
	;
	v1762 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v1763 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v1764 = v1762 ^ v1763
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v1764)
	v1767 = l1 + int32(2)
	if v1767&int32(3) == int32(0) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v1772 = int32(2)
	v1800 = l2 + v1772
	v1801 = v1767
	v1802 = v1560 - v1772
	goto L152
L159:
	;
	goto L160
L160:
	;
	v1776 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v1777 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	v1778 = v1776 ^ v1777
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v1778)
	v1780 = int32(3)
	v1781 = l1 + v1780
	if v1781&v1780 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v1786 = int32(3)
	v1800 = l2 + v1786
	v1801 = v1781
	v1802 = v1560 - v1786
	goto L152
L162:
	;
	goto L163
L163:
	;
	v1790 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	v1791 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	v1792 = v1790 ^ v1791
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v1792)
	v1794 = int32(4)
	v1800 = l2 + v1794
	v1801 = l1 + v1794
	v1802 = v1560 - v1794
	goto L152
L164:
	;
	v1937 = v1801
	v1939 = v1800
	goto L151
L165:
	;
	goto L166
L166:
	;
	v1807 = v1800 + v1802&int32(-4)
	v1809 = v1800 + int32(4)
	if base.Ui32(v1809) < base.Ui32(v1807) {
		goto L169
	} else {
		goto L170
	}
L167:
	;
	v1908 = v1888
	v1910 = v1890
	goto L181
L168:
	;
	v1888 = v1801
	v1890 = v1800
	goto L167
L169:
	;
	v1811 = v1807
	goto L171
L170:
	;
	v1811 = v1809
	goto L171
L171:
	;
	v1813 = v1800 ^ int32(-1)
	v1814 = v1811 + v1813
	if base.Ui32(v1814) < base.Ui32(int32(76)) {
		goto L168
	} else {
		goto L172
	}
L172:
	;
	v1818 = v1800 + int32(4)
	if base.Ui32(v1818) < base.Ui32(v1807) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v1820 = v1807
	goto L175
L174:
	;
	v1820 = v1818
	goto L175
L175:
	;
	v1825 = (v1820+v1813)&int32(-4) + int32(4)
	if base.B2i32(base.Ui32(v1801) < base.Ui32(v1800+v1825))&base.B2i32(base.Ui32(v1800) < base.Ui32(v1801+v1825)) != 0 {
		goto L168
	} else {
		goto L176
	}
L176:
	;
	v1831 = int32(2)
	v1834 = int32(base.Ui32(v1814)>>(uint(v1831)%32)) + int32(1)
	v1836 = v1834 & int32(2147483644)
	v1838 = v1836 << (uint(v1831) % 32)
	v1839 = v1800 + v1838
	v1840 = v1801 + v1838
	v1845 = v1800
	v1851 = v1801
	v1858 = v1836
	goto L177
L177:
	;
	v1861 = int32(0)
	base.Simd_p_fx40(m, v1851, v1845)
	v1868 = int32(16)
	v1873 = v1858 - int32(4)
	if v1873 != 0 {
		v1845 = v1845 + v1868
		v1851 = v1851 + v1868
		v1858 = v1873
		goto L177
	} else {
		goto L179
	}
L178:
	;
	if v1836 == v1834 {
		v1937 = v1840
		v1939 = v1839
		goto L151
	} else {
		goto L180
	}
L179:
	;
	goto L178
L180:
	;
	v1888 = v1840
	v1890 = v1839
	goto L167
L181:
	;
	v1917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 0, 4)))
	v1918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1910)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 0, 4))) = v1917 ^ v1918
	v1921 = int32(4)
	v1922 = v1908 + v1921
	v1924 = v1910 + v1921
	if base.Ui32(v1924) < base.Ui32(v1807) {
		v1908 = v1922
		v1910 = v1924
		goto L181
	} else {
		goto L183
	}
L182:
	;
	v1937 = v1922
	v1939 = v1924
	goto L151
L183:
	;
	goto L182
L184:
	;
	if base.Ui32(v1964) < base.Ui32(int32(16)) {
		goto L186
	} else {
		goto L187
	}
L185:
	;
	v2040 = v2032 & int32(3)
	if v2040 != 0 {
		goto L193
	} else {
		goto L194
	}
L186:
	;
	v2021 = v1961
	v2027 = v1959
	v2032 = v1964
	goto L185
L187:
	;
	if base.B2i32(base.Ui32(v1961) < base.Ui32(v1959+v1964))&base.B2i32(base.Ui32(v1959) < base.Ui32(v1961+v1964)) != 0 {
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v1980 = v1964 & int32(-16)
	v1994 = v1959
	v1996 = v1961
	v2000 = v1980
	goto L189
L189:
	;
	v2003 = int32(0)
	base.Simd_p_fx40(m, v1994, v1996)
	v2010 = int32(16)
	v2015 = v2000 - v2010
	if v2015 != 0 {
		v1994 = v1994 + v2010
		v1996 = v1996 + v2010
		v2000 = v2015
		goto L189
	} else {
		goto L191
	}
L190:
	;
	if v1964 == v1980 {
		goto L130
	} else {
		goto L192
	}
L191:
	;
	goto L190
L192:
	;
	v2021 = v1961 + v1980
	v2027 = v1959 + v1980
	v2032 = v1964 & int32(3)
	goto L185
L193:
	;
	v2047 = v2021
	v2053 = v2027
	v2054 = v2040
	goto L196
L194:
	;
	v2077 = v2021
	v2083 = v2027
	v2088 = v2032
	goto L195
L195:
	;
	if base.Ui32(v2032-int32(1)) < base.Ui32(int32(3)) {
		goto L130
	} else {
		goto L199
	}
L196:
	;
	v2063 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2053)), 0, 1))))
	v2064 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2047)), 0, 1))))
	v2065 = v2063 ^ v2064
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2053)), 0, 1))) = uint8(v2065)
	v2067 = int32(1)
	v2068 = v2053 + v2067
	v2070 = v2047 + v2067
	v2072 = v2054 - v2067
	if v2072 != 0 {
		v2047 = v2070
		v2053 = v2068
		v2054 = v2072
		goto L196
	} else {
		goto L198
	}
L197:
	;
	v2077 = v2070
	v2083 = v2068
	v2088 = v2032 & int32(-4)
	goto L195
L198:
	;
	goto L197
L199:
	;
	v2099 = v2077
	v2105 = v2083
	v2110 = v2088
	goto L200
L200:
	;
	v2115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2105)), 0, 1))))
	v2116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2099)), 0, 1))))
	v2117 = v2115 ^ v2116
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2105)), 0, 1))) = uint8(v2117)
	v2119 = int32(1)
	v2120 = v2105 + v2119
	v2121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2120)), 0, 1))))
	v2124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2099+v2119)), 0, 1))))
	v2125 = v2121 ^ v2124
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2120)), 0, 1))) = uint8(v2125)
	v2127 = int32(2)
	v2128 = v2105 + v2127
	v2129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2128)), 0, 1))))
	v2132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2099+v2127)), 0, 1))))
	v2133 = v2129 ^ v2132
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2128)), 0, 1))) = uint8(v2133)
	v2135 = int32(3)
	v2136 = v2105 + v2135
	v2137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2136)), 0, 1))))
	v2140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2099+v2135)), 0, 1))))
	v2141 = v2137 ^ v2140
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2136)), 0, 1))) = uint8(v2141)
	v2143 = int32(4)
	v2148 = v2110 - v2143
	if v2148 != 0 {
		v2099 = v2099 + v2143
		v2105 = v2105 + v2143
		v2110 = v2148
		goto L200
	} else {
		goto L202
	}
L201:
	;
	goto L130
L202:
	;
	goto L201
L203:
	;
	if l6 == int32(0) {
		goto L250
	} else {
		goto L251
	}
L204:
	;
	v2195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 63, 1))))
	v2197 = v2195 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 63, 1))) = uint8(v2197)
	if v2197&int32(255) == v2197 {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v2221 = int32(-226)
	v2222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v2222) {
		v4187 = v2221
		goto L1
	} else {
		goto L209
	}
L206:
	;
	v2202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 62, 1))))
	v2204 = v2202 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 62, 1))) = uint8(v2204)
	if v2204&int32(255) == v2204 {
		goto L205
	} else {
		goto L207
	}
L207:
	;
	v2209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 61, 1))))
	v2211 = v2209 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 61, 1))) = uint8(v2211)
	if v2211&int32(255) == v2211 {
		goto L205
	} else {
		goto L208
	}
L208:
	;
	v2216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 1))))
	v2218 = v2216 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 1))) = uint8(v2218)
	goto L205
L209:
	;
	v2226 = int32(base.Ui32(v2222) >> (uint(int32(1)) % 32))
	if v2226 == int32(0) {
		v4187 = v2221
		goto L1
	} else {
		goto L210
	}
L210:
	;
	v2232 = v21 + int32(-48)
	F_AesEncrypt_C(m, l0, v21+int32(-16), v2232, v2226, v21+int32(-52))
	mBase = m.M
	if (v2175|v2190)&int32(3) != 0 {
		goto L212
	} else {
		goto L213
	}
L211:
	;
	if base.Ui32(v2415) < base.Ui32(int32(8)) {
		v2442 = v2406
		v2444 = v2412
		v2445 = v2413
		v2446 = v2415
		goto L235
	} else {
		goto L236
	}
L212:
	;
	v2406 = v2175
	v2412 = v2232
	v2413 = v2190
	v2415 = v2192
	goto L211
L213:
	;
	goto L214
L214:
	;
	if base.Ui32(v2192) < base.Ui32(int32(4)) {
		goto L216
	} else {
		goto L217
	}
L215:
	;
	v2399 = l3 & int32(3)
	if v2399 == int32(0) {
		goto L203
	} else {
		goto L234
	}
L216:
	;
	v2382 = v2175
	v2388 = v21 + int32(-48)
	v2389 = v2190
	goto L215
L217:
	;
	goto L218
L218:
	;
	v2246 = v21 + int32(-48)
	v2252 = l3 & int32(12)
	v2255 = v2252 | v2246
	v2259 = v2246 | int32(4)
	if base.Ui32(v2259) < base.Ui32(v2255) {
		goto L221
	} else {
		goto L222
	}
L219:
	;
	v2351 = v2328
	v2357 = v2334
	v2358 = v2335
	goto L231
L220:
	;
	v2328 = v2175
	v2334 = v2246
	v2335 = v2190
	goto L219
L221:
	;
	v2261 = v2255
	goto L223
L222:
	;
	v2261 = v2259
	goto L223
L223:
	;
	v2262 = v2246 ^ int32(-1) + v2261
	if base.Ui32(v2262) < base.Ui32(int32(28)) {
		goto L220
	} else {
		goto L224
	}
L224:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v21+int32(-48)-v2175) {
		goto L220
	} else {
		goto L225
	}
L225:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v2190-v2175) {
		goto L220
	} else {
		goto L226
	}
L226:
	;
	v2273 = int32(2)
	v2276 = int32(base.Ui32(v2262)>>(uint(v2273)%32)) + int32(1)
	v2278 = v2276 & int32(2147483644)
	v2280 = v2278 << (uint(v2273) % 32)
	v2281 = v2190 + v2280
	v2282 = v2175 + v2280
	v2284 = v21 + int32(-48)
	v2285 = v2284 + v2280
	v2293 = v2175
	v2301 = v2284
	v2302 = v2190
	v2303 = v2278
	goto L227
L227:
	;
	v2308 = int32(0)
	base.Simd_p_fx230(m, v2302, v2301, v2293)
	v2315 = int32(16)
	v2322 = v2303 - int32(4)
	if v2322 != 0 {
		v2293 = v2293 + v2315
		v2301 = v2301 + v2315
		v2302 = v2302 + v2315
		v2303 = v2322
		goto L227
	} else {
		goto L229
	}
L228:
	;
	if v2278 == v2276 {
		v2382 = v2282
		v2388 = v2285
		v2389 = v2281
		goto L215
	} else {
		goto L230
	}
L229:
	;
	goto L228
L230:
	;
	v2328 = v2282
	v2334 = v2285
	v2335 = v2281
	goto L219
L231:
	;
	v2367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2358)), 0, 4)))
	v2368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2357)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2351)), 0, 4))) = v2367 ^ v2368
	v2371 = int32(4)
	v2372 = v2351 + v2371
	v2374 = v2358 + v2371
	v2376 = v2357 + v2371
	if base.Ui32(v2376) < base.Ui32(v21+int32(-48)|v2252) {
		v2351 = v2372
		v2357 = v2376
		v2358 = v2374
		goto L231
	} else {
		goto L233
	}
L232:
	;
	v2382 = v2372
	v2388 = v2376
	v2389 = v2374
	goto L215
L233:
	;
	goto L232
L234:
	;
	v2406 = v2382
	v2412 = v2388
	v2413 = v2389
	v2415 = v2399
	goto L211
L235:
	;
	v2450 = v2446 & int32(3)
	if v2450 != 0 {
		goto L240
	} else {
		goto L241
	}
L236:
	;
	if base.Ui32(int32(-8)) < base.Ui32(v2412-v2406) {
		v2442 = v2406
		v2444 = v2412
		v2445 = v2413
		v2446 = v2415
		goto L235
	} else {
		goto L237
	}
L237:
	;
	if base.Ui32(int32(-8)) < base.Ui32(v2413-v2406) {
		v2442 = v2406
		v2444 = v2412
		v2445 = v2413
		v2446 = v2415
		goto L235
	} else {
		goto L238
	}
L238:
	;
	v2430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2413)), 0, 8)))
	v2431 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2412)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2406)), 0, 8))) = v2430 ^ v2431
	v2435 = v2415 & int32(8)
	if v2415 == v2435 {
		goto L203
	} else {
		goto L239
	}
L239:
	;
	v2442 = v2406 + v2435
	v2444 = v2435 + v2412
	v2445 = v2435 + v2413
	v2446 = v2415 & int32(7)
	goto L235
L240:
	;
	v2457 = v2442
	v2458 = v2450
	v2463 = v2444
	v2464 = v2445
	goto L243
L241:
	;
	v2489 = v2442
	v2495 = v2444
	v2496 = v2445
	v2498 = v2446
	goto L242
L242:
	;
	if base.Ui32(v2446-int32(1)) < base.Ui32(int32(3)) {
		goto L203
	} else {
		goto L246
	}
L243:
	;
	v2473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2464)), 0, 1))))
	v2474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2463)), 0, 1))))
	v2475 = v2473 ^ v2474
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2457)), 0, 1))) = uint8(v2475)
	v2477 = int32(1)
	v2478 = v2457 + v2477
	v2480 = v2464 + v2477
	v2482 = v2463 + v2477
	v2484 = v2458 - v2477
	if v2484 != 0 {
		v2457 = v2478
		v2458 = v2484
		v2463 = v2482
		v2464 = v2480
		goto L243
	} else {
		goto L245
	}
L244:
	;
	v2489 = v2478
	v2495 = v2482
	v2496 = v2480
	v2498 = v2446 & int32(12)
	goto L242
L245:
	;
	goto L244
L246:
	;
	v2511 = v2489
	v2517 = v2495
	v2518 = v2496
	v2520 = v2498
	goto L247
L247:
	;
	v2527 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2518)), 0, 1))))
	v2528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2517)), 0, 1))))
	v2529 = v2527 ^ v2528
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2511)), 0, 1))) = uint8(v2529)
	v2531 = int32(1)
	v2535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2518+v2531)), 0, 1))))
	v2538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2517+v2531)), 0, 1))))
	v2539 = v2535 ^ v2538
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2511+v2531)), 0, 1))) = uint8(v2539)
	v2541 = int32(2)
	v2545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2518+v2541)), 0, 1))))
	v2548 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2517+v2541)), 0, 1))))
	v2549 = v2545 ^ v2548
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2511+v2541)), 0, 1))) = uint8(v2549)
	v2551 = int32(3)
	v2555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2518+v2551)), 0, 1))))
	v2558 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2517+v2551)), 0, 1))))
	v2559 = v2555 ^ v2558
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2511+v2551)), 0, 1))) = uint8(v2559)
	v2561 = int32(4)
	v2568 = v2520 - v2561
	if v2568 != 0 {
		v2511 = v2511 + v2561
		v2517 = v2517 + v2561
		v2518 = v2518 + v2561
		v2520 = v2568
		goto L247
	} else {
		goto L249
	}
L248:
	;
	goto L203
L249:
	;
	goto L248
L250:
	;
	v4187 = int32(0)
	goto L1
L251:
	;
	v2592 = l0 + int32(292)
	v2593 = int64(0)
	v2607 = m.G0
	v2609 = v2607 - int32(32)
	if v2592 == int32(0) {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	v3776 = int32(-226)
	v3777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v3777) {
		v4187 = v3776
		goto L1
	} else {
		goto L333
	}
L253:
	;
	goto L252
L254:
	;
	v2612 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2592)), 8, 8)))
	v2613 = int64(56)
	v2615 = int64(65280)
	v2617 = int64(40)
	v2620 = int64(16711680)
	v2622 = int64(24)
	v2624 = int64(4278190080)
	v2626 = int64(8)
	v2647 = v2612<<(uint(v2613)%64) | v2612&v2615<<(uint(v2617)%64) | (v2612&v2620<<(uint(v2622)%64) | v2612&v2624<<(uint(v2626)%64)) | (int64(base.Ui64(v2612)>>(uint(v2626)%64))&v2624 | int64(base.Ui64(v2612)>>(uint(v2622)%64))&v2620 | (int64(base.Ui64(v2612)>>(uint(v2617)%64))&v2615 | int64(base.Ui64(v2612)>>(uint(v2613)%64))))
	v2648 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2592)), 0, 8)))
	v2683 = v2648<<(uint(v2613)%64) | v2648&v2615<<(uint(v2617)%64) | (v2648&v2620<<(uint(v2622)%64) | v2648&v2624<<(uint(v2626)%64)) | (int64(base.Ui64(v2648)>>(uint(v2626)%64))&v2624 | int64(base.Ui64(v2648)>>(uint(v2622)%64))&v2620 | (int64(base.Ui64(v2648)>>(uint(v2617)%64))&v2615 | int64(base.Ui64(v2648)>>(uint(v2613)%64))))
	if l8 == int32(0) {
		goto L256
	} else {
		goto L257
	}
L255:
	;
	if l3 != 0 {
		goto L289
	} else {
		goto L290
	}
L256:
	;
	v3125 = v2593
	v3126 = int64(0)
	goto L255
L257:
	;
	goto L258
L258:
	;
	v2687 = int64(0)
	if l9 == int32(0) {
		v3125 = v2593
		v3126 = v2687
		goto L255
	} else {
		goto L259
	}
L259:
	;
	v2691 = l9 & int32(15)
	v2693 = int32(base.Ui32(l9) >> (uint(int32(4)) % 32))
	if v2693 == int32(0) {
		goto L261
	} else {
		goto L262
	}
L260:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 16, 8))) = v2900
	if v2691 != 0 {
		goto L273
	} else {
		goto L274
	}
L261:
	;
	v2892 = l8
	v2899 = v2593
	v2900 = v2687
	goto L260
L262:
	;
	goto L263
L263:
	;
	v2697 = l8
	v2704 = v2593
	v2705 = v2687
	v2715 = v2693
	goto L264
L264:
	;
	v2717 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2697)), 8, 8)))
	v2718 = int64(56)
	v2720 = int64(65280)
	v2722 = int64(40)
	v2725 = int64(16711680)
	v2727 = int64(24)
	v2729 = int64(4278190080)
	v2731 = int64(8)
	v2752 = v2717<<(uint(v2718)%64) | v2717&v2720<<(uint(v2722)%64) | (v2717&v2725<<(uint(v2727)%64) | v2717&v2729<<(uint(v2731)%64)) | (int64(base.Ui64(v2717)>>(uint(v2731)%64))&v2729 | int64(base.Ui64(v2717)>>(uint(v2727)%64))&v2725 | (int64(base.Ui64(v2717)>>(uint(v2722)%64))&v2720 | int64(base.Ui64(v2717)>>(uint(v2718)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 8, 8))) = v2752
	v2755 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2697)), 0, 8)))
	v2790 = v2755<<(uint(v2718)%64) | v2755&v2720<<(uint(v2722)%64) | (v2755&v2725<<(uint(v2727)%64) | v2755&v2729<<(uint(v2731)%64)) | (int64(base.Ui64(v2755)>>(uint(v2731)%64))&v2729 | int64(base.Ui64(v2755)>>(uint(v2727)%64))&v2725 | (int64(base.Ui64(v2755)>>(uint(v2722)%64))&v2720 | int64(base.Ui64(v2755)>>(uint(v2718)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 0, 8))) = v2790
	v2794 = int64(0)
	v2803 = v2752 ^ v2704
	v2804 = v2794
	v2805 = v2794
	v2806 = v2790 ^ v2705
	v2807 = v2683
	v2808 = int32(64)
	goto L266
L265:
	;
	v2892 = v2888
	v2899 = v2868
	v2900 = v2870
	goto L260
L266:
	;
	v2817 = int64(63)
	v2819 = int64(1)
	v2821 = v2806<<(uint(v2817)%64) | int64(base.Ui64(v2803)>>(uint(v2819)%64))
	v2830 = (int64(0)-v2803&v2819)&int64(-2233785415175766016) ^ int64(base.Ui64(v2806)>>(uint(v2819)%64))
	v2832 = v2807 >> (uint(v2817) % 64)
	v2834 = v2803&v2832 ^ v2804
	v2836 = v2806&v2832 ^ v2805
	v2840 = v2808 - int32(1)
	if v2840 != 0 {
		v2803 = v2821
		v2804 = v2834
		v2805 = v2836
		v2806 = v2830
		v2807 = v2807 << (uint(v2819) % 64)
		v2808 = v2840
		goto L266
	} else {
		goto L268
	}
L267:
	;
	__phi2849 = v2821
	__phi2850 = v2834
	__phi2851 = v2836
	__phi2852 = v2830
	__phi2853 = v2647
	__phi2854 = int32(64)
	v2849 = __phi2849
	v2850 = __phi2850
	v2851 = __phi2851
	v2852 = __phi2852
	v2853 = __phi2853
	v2854 = __phi2854
	goto L269
L268:
	;
	goto L267
L269:
	;
	v2863 = int64(63)
	v2866 = v2853 >> (uint(v2863) % 64)
	v2868 = v2849&v2866 ^ v2850
	v2870 = v2852&v2866 ^ v2851
	v2871 = int64(1)
	v2886 = v2854 - int32(1)
	if v2886 != 0 {
		__phi2849 = v2852<<(uint(v2863)%64) | int64(base.Ui64(v2849)>>(uint(v2871)%64))
		__phi2850 = v2868
		__phi2851 = v2870
		__phi2852 = (int64(0)-v2849&v2871)&int64(-2233785415175766016) ^ int64(base.Ui64(v2852)>>(uint(v2871)%64))
		__phi2853 = v2853 << (uint(v2871) % 64)
		__phi2854 = v2886
		v2849 = __phi2849
		v2850 = __phi2850
		v2851 = __phi2851
		v2852 = __phi2852
		v2853 = __phi2853
		v2854 = __phi2854
		goto L269
	} else {
		goto L271
	}
L270:
	;
	v2888 = v2697 + int32(16)
	v2890 = v2715 - int32(1)
	if v2890 != 0 {
		v2697 = v2888
		v2704 = v2868
		v2705 = v2870
		v2715 = v2890
		goto L264
	} else {
		goto L272
	}
L271:
	;
	goto L270
L272:
	;
	goto L265
L273:
	;
	v2914 = int32(16) - v2691
	if v2914 != 0 {
		goto L276
	} else {
		goto L277
	}
L274:
	;
	v3096 = v2899
	v3097 = v2900
	goto L275
L275:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2592)), 28, 4))) = uint32(v3096)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2592)), 20, 4))) = uint32(v3097)
	v3111 = int64(32)
	v3112 = int64(base.Ui64(v3096) >> (uint(v3111) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2592)), 24, 4))) = uint32(v3112)
	v3115 = int64(base.Ui64(v3097) >> (uint(v3111) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2592)), 16, 4))) = uint32(v3115)
	v3125 = v3096
	v3126 = v3097
	goto L255
L276:
	;
	base.MemoryFill(m, v2609|v2691, int32(0), v2914)
	goto L278
L277:
	;
	goto L278
L278:
	;
	if v2691 != 0 {
		goto L279
	} else {
		goto L280
	}
L279:
	;
	base.MemoryCopy(m, v2609, v2892, v2691)
	goto L281
L280:
	;
	goto L281
L281:
	;
	v2919 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 8, 8)))
	v2920 = int64(56)
	v2922 = int64(65280)
	v2924 = int64(40)
	v2927 = int64(16711680)
	v2929 = int64(24)
	v2931 = int64(4278190080)
	v2933 = int64(8)
	v2956 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 0, 8)))
	v2994 = int64(0)
	v3003 = v2899 ^ (v2919<<(uint(v2920)%64) | v2919&v2922<<(uint(v2924)%64) | (v2919&v2927<<(uint(v2929)%64) | v2919&v2931<<(uint(v2933)%64)) | (int64(base.Ui64(v2919)>>(uint(v2933)%64))&v2931 | int64(base.Ui64(v2919)>>(uint(v2929)%64))&v2927 | (int64(base.Ui64(v2919)>>(uint(v2924)%64))&v2922 | int64(base.Ui64(v2919)>>(uint(v2920)%64)))))
	v3004 = v2994
	v3005 = v2994
	v3006 = v2900 ^ (v2956<<(uint(v2920)%64) | v2956&v2922<<(uint(v2924)%64) | (v2956&v2927<<(uint(v2929)%64) | v2956&v2931<<(uint(v2933)%64)) | (int64(base.Ui64(v2956)>>(uint(v2933)%64))&v2931 | int64(base.Ui64(v2956)>>(uint(v2929)%64))&v2927 | (int64(base.Ui64(v2956)>>(uint(v2924)%64))&v2922 | int64(base.Ui64(v2956)>>(uint(v2920)%64)))))
	v3007 = v2683
	v3008 = int32(64)
	goto L282
L282:
	;
	v3017 = int64(63)
	v3019 = int64(1)
	v3021 = v3006<<(uint(v3017)%64) | int64(base.Ui64(v3003)>>(uint(v3019)%64))
	v3030 = (int64(0)-v3003&v3019)&int64(-2233785415175766016) ^ int64(base.Ui64(v3006)>>(uint(v3019)%64))
	v3032 = v3007 >> (uint(v3017) % 64)
	v3034 = v3003&v3032 ^ v3004
	v3036 = v3006&v3032 ^ v3005
	v3040 = v3008 - int32(1)
	if v3040 != 0 {
		v3003 = v3021
		v3004 = v3034
		v3005 = v3036
		v3006 = v3030
		v3007 = v3007 << (uint(v3019) % 64)
		v3008 = v3040
		goto L282
	} else {
		goto L284
	}
L283:
	;
	__phi3049 = v3021
	__phi3050 = v3034
	__phi3051 = v3036
	__phi3052 = v3030
	__phi3053 = v2647
	__phi3054 = int32(64)
	v3049 = __phi3049
	v3050 = __phi3050
	v3051 = __phi3051
	v3052 = __phi3052
	v3053 = __phi3053
	v3054 = __phi3054
	goto L285
L284:
	;
	goto L283
L285:
	;
	v3063 = int64(63)
	v3066 = v3053 >> (uint(v3063) % 64)
	v3068 = v3049&v3066 ^ v3050
	v3070 = v3052&v3066 ^ v3051
	v3071 = int64(1)
	v3086 = v3054 - int32(1)
	if v3086 != 0 {
		__phi3049 = v3052<<(uint(v3063)%64) | int64(base.Ui64(v3049)>>(uint(v3071)%64))
		__phi3050 = v3068
		__phi3051 = v3070
		__phi3052 = (int64(0)-v3049&v3071)&int64(-2233785415175766016) ^ int64(base.Ui64(v3052)>>(uint(v3071)%64))
		__phi3053 = v3053 << (uint(v3071) % 64)
		__phi3054 = v3086
		v3049 = __phi3049
		v3050 = __phi3050
		v3051 = __phi3051
		v3052 = __phi3052
		v3053 = __phi3053
		v3054 = __phi3054
		goto L285
	} else {
		goto L287
	}
L286:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 16, 8))) = v3070
	v3096 = v3068
	v3097 = v3070
	goto L275
L287:
	;
	goto L286
L288:
	;
	if v3573 != 0 {
		goto L323
	} else {
		goto L324
	}
L289:
	;
	v3139 = l1
	goto L291
L290:
	;
	v3139 = int32(0)
	goto L291
L291:
	;
	if v3139 == int32(0) {
		goto L292
	} else {
		goto L293
	}
L292:
	;
	v3142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2592)), 32, 4)))
	v3562 = v3125
	v3563 = v3126
	v3573 = v3142
	goto L288
L293:
	;
	goto L294
L294:
	;
	v3144 = int32(base.Ui32(l3) >> (uint(int32(4)) % 32))
	v3145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2592)), 32, 4)))
	if v3145 != 0 {
		goto L295
	} else {
		goto L296
	}
L295:
	;
	v3146 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2592)), 20, 4))))
	v3147 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2592)), 16, 4))))
	v3148 = int64(32)
	v3150 = v3146 | v3147<<(uint(v3148)%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 16, 8))) = v3150
	v3152 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2592)), 28, 4))))
	v3153 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2592)), 24, 4))))
	v3156 = v3152 | v3153<<(uint(v3148)%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 24, 8))) = v3156
	v3158 = v3156
	v3159 = v3150
	goto L297
L296:
	;
	v3158 = v3125
	v3159 = v3126
	goto L297
L297:
	;
	v3161 = l3 & int32(15)
	if v3144 != 0 {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v3163 = v3144
	v3165 = l1
	v3170 = v3158
	v3171 = v3159
	goto L301
L299:
	;
	v3360 = l1
	v3365 = v3158
	v3366 = v3159
	goto L300
L300:
	;
	if v3161 == int32(0) {
		v3562 = v3365
		v3563 = v3366
		v3573 = v3145
		goto L288
	} else {
		goto L310
	}
L301:
	;
	v3183 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3165)), 8, 8)))
	v3184 = int64(56)
	v3186 = int64(65280)
	v3188 = int64(40)
	v3191 = int64(16711680)
	v3193 = int64(24)
	v3195 = int64(4278190080)
	v3197 = int64(8)
	v3218 = v3183<<(uint(v3184)%64) | v3183&v3186<<(uint(v3188)%64) | (v3183&v3191<<(uint(v3193)%64) | v3183&v3195<<(uint(v3197)%64)) | (int64(base.Ui64(v3183)>>(uint(v3197)%64))&v3195 | int64(base.Ui64(v3183)>>(uint(v3193)%64))&v3191 | (int64(base.Ui64(v3183)>>(uint(v3188)%64))&v3186 | int64(base.Ui64(v3183)>>(uint(v3184)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 8, 8))) = v3218
	v3221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3165)), 0, 8)))
	v3256 = v3221<<(uint(v3184)%64) | v3221&v3186<<(uint(v3188)%64) | (v3221&v3191<<(uint(v3193)%64) | v3221&v3195<<(uint(v3197)%64)) | (int64(base.Ui64(v3221)>>(uint(v3197)%64))&v3195 | int64(base.Ui64(v3221)>>(uint(v3193)%64))&v3191 | (int64(base.Ui64(v3221)>>(uint(v3188)%64))&v3186 | int64(base.Ui64(v3221)>>(uint(v3184)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 0, 8))) = v3256
	v3260 = int64(0)
	v3269 = v3218 ^ v3170
	v3270 = v3260
	v3271 = v3260
	v3272 = v3256 ^ v3171
	v3273 = v2683
	v3274 = int32(64)
	goto L303
L302:
	;
	v3360 = v3354
	v3365 = v3334
	v3366 = v3336
	goto L300
L303:
	;
	v3283 = int64(63)
	v3285 = int64(1)
	v3287 = v3272<<(uint(v3283)%64) | int64(base.Ui64(v3269)>>(uint(v3285)%64))
	v3296 = (int64(0)-v3269&v3285)&int64(-2233785415175766016) ^ int64(base.Ui64(v3272)>>(uint(v3285)%64))
	v3298 = v3273 >> (uint(v3283) % 64)
	v3300 = v3269&v3298 ^ v3270
	v3302 = v3272&v3298 ^ v3271
	v3306 = v3274 - int32(1)
	if v3306 != 0 {
		v3269 = v3287
		v3270 = v3300
		v3271 = v3302
		v3272 = v3296
		v3273 = v3273 << (uint(v3285) % 64)
		v3274 = v3306
		goto L303
	} else {
		goto L305
	}
L304:
	;
	__phi3315 = v3287
	__phi3316 = v3300
	__phi3317 = v3302
	__phi3318 = v3296
	__phi3319 = v2647
	__phi3320 = int32(64)
	v3315 = __phi3315
	v3316 = __phi3316
	v3317 = __phi3317
	v3318 = __phi3318
	v3319 = __phi3319
	v3320 = __phi3320
	goto L306
L305:
	;
	goto L304
L306:
	;
	v3329 = int64(63)
	v3332 = v3319 >> (uint(v3329) % 64)
	v3334 = v3315&v3332 ^ v3316
	v3336 = v3318&v3332 ^ v3317
	v3337 = int64(1)
	v3352 = v3320 - int32(1)
	if v3352 != 0 {
		__phi3315 = v3318<<(uint(v3329)%64) | int64(base.Ui64(v3315)>>(uint(v3337)%64))
		__phi3316 = v3334
		__phi3317 = v3336
		__phi3318 = (int64(0)-v3315&v3337)&int64(-2233785415175766016) ^ int64(base.Ui64(v3318)>>(uint(v3337)%64))
		__phi3319 = v3319 << (uint(v3337) % 64)
		__phi3320 = v3352
		v3315 = __phi3315
		v3316 = __phi3316
		v3317 = __phi3317
		v3318 = __phi3318
		v3319 = __phi3319
		v3320 = __phi3320
		goto L306
	} else {
		goto L308
	}
L307:
	;
	v3354 = v3165 + int32(16)
	v3356 = v3163 - int32(1)
	if v3356 != 0 {
		v3163 = v3356
		v3165 = v3354
		v3170 = v3334
		v3171 = v3336
		goto L301
	} else {
		goto L309
	}
L308:
	;
	goto L307
L309:
	;
	goto L302
L310:
	;
	v3381 = int32(16) - v3161
	if v3381 != 0 {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	base.MemoryFill(m, v3161|v2609, int32(0), v3381)
	goto L313
L312:
	;
	goto L313
L313:
	;
	if v3161 != 0 {
		goto L314
	} else {
		goto L315
	}
L314:
	;
	base.MemoryCopy(m, v2609, v3360, v3161)
	goto L316
L315:
	;
	goto L316
L316:
	;
	v3386 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 8, 8)))
	v3387 = int64(56)
	v3389 = int64(65280)
	v3391 = int64(40)
	v3394 = int64(16711680)
	v3396 = int64(24)
	v3398 = int64(4278190080)
	v3400 = int64(8)
	v3423 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 0, 8)))
	v3461 = int64(0)
	v3470 = v3365 ^ (v3386<<(uint(v3387)%64) | v3386&v3389<<(uint(v3391)%64) | (v3386&v3394<<(uint(v3396)%64) | v3386&v3398<<(uint(v3400)%64)) | (int64(base.Ui64(v3386)>>(uint(v3400)%64))&v3398 | int64(base.Ui64(v3386)>>(uint(v3396)%64))&v3394 | (int64(base.Ui64(v3386)>>(uint(v3391)%64))&v3389 | int64(base.Ui64(v3386)>>(uint(v3387)%64)))))
	v3471 = v3461
	v3472 = v3461
	v3473 = v3366 ^ (v3423<<(uint(v3387)%64) | v3423&v3389<<(uint(v3391)%64) | (v3423&v3394<<(uint(v3396)%64) | v3423&v3398<<(uint(v3400)%64)) | (int64(base.Ui64(v3423)>>(uint(v3400)%64))&v3398 | int64(base.Ui64(v3423)>>(uint(v3396)%64))&v3394 | (int64(base.Ui64(v3423)>>(uint(v3391)%64))&v3389 | int64(base.Ui64(v3423)>>(uint(v3387)%64)))))
	v3474 = v2683
	v3475 = int32(64)
	goto L317
L317:
	;
	v3484 = int64(63)
	v3486 = int64(1)
	v3488 = v3473<<(uint(v3484)%64) | int64(base.Ui64(v3470)>>(uint(v3486)%64))
	v3497 = (int64(0)-v3470&v3486)&int64(-2233785415175766016) ^ int64(base.Ui64(v3473)>>(uint(v3486)%64))
	v3499 = v3474 >> (uint(v3484) % 64)
	v3501 = v3470&v3499 ^ v3471
	v3503 = v3473&v3499 ^ v3472
	v3507 = v3475 - int32(1)
	if v3507 != 0 {
		v3470 = v3488
		v3471 = v3501
		v3472 = v3503
		v3473 = v3497
		v3474 = v3474 << (uint(v3486) % 64)
		v3475 = v3507
		goto L317
	} else {
		goto L319
	}
L318:
	;
	__phi3516 = v3488
	__phi3517 = v3501
	__phi3518 = v3503
	__phi3519 = v3497
	__phi3520 = v2647
	__phi3521 = int32(64)
	v3516 = __phi3516
	v3517 = __phi3517
	v3518 = __phi3518
	v3519 = __phi3519
	v3520 = __phi3520
	v3521 = __phi3521
	goto L320
L319:
	;
	goto L318
L320:
	;
	v3530 = int64(63)
	v3533 = v3520 >> (uint(v3530) % 64)
	v3535 = v3516&v3533 ^ v3517
	v3537 = v3519&v3533 ^ v3518
	v3538 = int64(1)
	v3553 = v3521 - int32(1)
	if v3553 != 0 {
		__phi3516 = v3519<<(uint(v3530)%64) | int64(base.Ui64(v3516)>>(uint(v3538)%64))
		__phi3517 = v3535
		__phi3518 = v3537
		__phi3519 = (int64(0)-v3516&v3538)&int64(-2233785415175766016) ^ int64(base.Ui64(v3519)>>(uint(v3538)%64))
		__phi3520 = v3520 << (uint(v3538) % 64)
		__phi3521 = v3553
		v3516 = __phi3516
		v3517 = __phi3517
		v3518 = __phi3518
		v3519 = __phi3519
		v3520 = __phi3520
		v3521 = __phi3521
		goto L320
	} else {
		goto L322
	}
L321:
	;
	v3562 = v3535
	v3563 = v3537
	v3573 = v3145
	goto L288
L322:
	;
	goto L321
L323:
	;
	v3579 = v3573
	goto L325
L324:
	;
	v3579 = l9
	goto L325
L325:
	;
	v3585 = int64(0)
	v3594 = v3585
	v3595 = v3562 ^ base.I64_extend_i32_u(l3)<<(uint(int64(3))%64)
	v3596 = base.I64_extend_i32_u(v3579)<<(uint(int64(3))%64) ^ v3563
	v3597 = v3585
	v3599 = int32(64)
	v3604 = v2683
	goto L326
L326:
	;
	v3608 = int64(63)
	v3610 = int64(1)
	v3612 = v3596<<(uint(v3608)%64) | int64(base.Ui64(v3595)>>(uint(v3610)%64))
	v3621 = (int64(0)-v3595&v3610)&int64(-2233785415175766016) ^ int64(base.Ui64(v3596)>>(uint(v3610)%64))
	v3623 = v3604 >> (uint(v3608) % 64)
	v3625 = v3595&v3623 ^ v3597
	v3627 = v3596&v3623 ^ v3594
	v3631 = v3599 - int32(1)
	if v3631 != 0 {
		v3594 = v3627
		v3595 = v3612
		v3596 = v3621
		v3597 = v3625
		v3599 = v3631
		v3604 = v3604 << (uint(v3610) % 64)
		goto L326
	} else {
		goto L328
	}
L327:
	;
	__phi3640 = v3627
	__phi3641 = v3612
	__phi3642 = v3621
	__phi3643 = v3625
	__phi3645 = int32(64)
	__phi3649 = v2647
	v3640 = __phi3640
	v3641 = __phi3641
	v3642 = __phi3642
	v3643 = __phi3643
	v3645 = __phi3645
	v3649 = __phi3649
	goto L329
L328:
	;
	goto L327
L329:
	;
	v3654 = int64(63)
	v3657 = v3649 >> (uint(v3654) % 64)
	v3659 = v3641&v3657 ^ v3643
	v3661 = v3642&v3657 ^ v3640
	v3662 = int64(1)
	v3677 = v3645 - int32(1)
	if v3677 != 0 {
		__phi3640 = v3661
		__phi3641 = v3642<<(uint(v3654)%64) | int64(base.Ui64(v3641)>>(uint(v3662)%64))
		__phi3642 = (int64(0)-v3641&v3662)&int64(-2233785415175766016) ^ int64(base.Ui64(v3642)>>(uint(v3662)%64))
		__phi3643 = v3659
		__phi3645 = v3677
		__phi3649 = v3649 << (uint(v3662) % 64)
		v3640 = __phi3640
		v3641 = __phi3641
		v3642 = __phi3642
		v3643 = __phi3643
		v3645 = __phi3645
		v3649 = __phi3649
		goto L329
	} else {
		goto L331
	}
L330:
	;
	v3678 = int64(56)
	v3680 = int64(65280)
	v3682 = int64(40)
	v3685 = int64(16711680)
	v3687 = int64(24)
	v3689 = int64(4278190080)
	v3691 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 24, 8))) = v3659<<(uint(v3678)%64) | v3659&v3680<<(uint(v3682)%64) | (v3659&v3685<<(uint(v3687)%64) | v3659&v3689<<(uint(v3691)%64)) | (int64(base.Ui64(v3659)>>(uint(v3691)%64))&v3689 | int64(base.Ui64(v3659)>>(uint(v3687)%64))&v3685 | (int64(base.Ui64(v3659)>>(uint(v3682)%64))&v3680 | int64(base.Ui64(v3659)>>(uint(v3678)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 16, 8))) = v3661<<(uint(v3678)%64) | v3661&v3680<<(uint(v3682)%64) | (v3661&v3685<<(uint(v3687)%64) | v3661&v3689<<(uint(v3691)%64)) | (int64(base.Ui64(v3661)>>(uint(v3691)%64))&v3689 | int64(base.Ui64(v3661)>>(uint(v3687)%64))&v3685 | (int64(base.Ui64(v3661)>>(uint(v3682)%64))&v3680 | int64(base.Ui64(v3661)>>(uint(v3678)%64))))
	if l7 == int32(0) {
		goto L253
	} else {
		goto L332
	}
L331:
	;
	goto L330
L332:
	;
	base.MemoryCopy(m, l6, v2609+int32(16), l7)
	goto L253
L333:
	;
	v3781 = int32(base.Ui32(v3777) >> (uint(int32(1)) % 32))
	if v3781 == int32(0) {
		v4187 = v3776
		goto L1
	} else {
		goto L334
	}
L334:
	;
	v3787 = v21 + int32(-48)
	F_AesEncrypt_C(m, l0, v21+int32(-32), v3787, v3781, v21+int32(-52))
	mBase = m.M
	if l6&int32(3) != 0 {
		goto L337
	} else {
		goto L338
	}
L335:
	;
	if l2 != 0 {
		goto L250
	} else {
		goto L374
	}
L336:
	;
	if base.Ui32(v3943) < base.Ui32(int32(16)) {
		goto L357
	} else {
		goto L358
	}
L337:
	;
	v3940 = l6
	v3943 = l7
	v3947 = v3787
	goto L336
L338:
	;
	goto L339
L339:
	;
	v3796 = v21 + int32(-48)
	v3805 = v3796 + l7&int32(28)
	v3809 = v3796 | int32(4)
	if base.Ui32(v3809) < base.Ui32(v3805) {
		goto L342
	} else {
		goto L343
	}
L340:
	;
	v3933 = l7 & int32(3)
	if v3933 == int32(0) {
		goto L335
	} else {
		goto L355
	}
L341:
	;
	v3887 = v3867
	v3894 = v3874
	goto L352
L342:
	;
	v3811 = v3805
	goto L344
L343:
	;
	v3811 = v3809
	goto L344
L344:
	;
	v3812 = v3796 ^ int32(-1) + v3811
	if base.Ui32(v3812) < base.Ui32(int32(12)) {
		goto L345
	} else {
		goto L346
	}
L345:
	;
	v3867 = l6
	v3874 = v3796
	goto L341
L346:
	;
	goto L347
L347:
	;
	v3815 = int32(2)
	v3818 = int32(base.Ui32(v3812)>>(uint(v3815)%32)) + int32(1)
	v3820 = v3818 & int32(2147483644)
	v3822 = v3820 << (uint(v3815) % 32)
	v3823 = l6 + v3822
	v3825 = v21 + int32(-48)
	v3826 = v3825 + v3822
	v3834 = v3820
	v3835 = l6
	v3839 = v3825
	goto L348
L348:
	;
	v3849 = int32(0)
	base.Simd_p_fx40(m, v3835, v3839)
	v3856 = int32(16)
	v3861 = v3834 - int32(4)
	if v3861 != 0 {
		v3834 = v3861
		v3835 = v3835 + v3856
		v3839 = v3839 + v3856
		goto L348
	} else {
		goto L350
	}
L349:
	;
	if v3820 == v3818 {
		v3916 = v3823
		v3923 = v3826
		goto L340
	} else {
		goto L351
	}
L350:
	;
	goto L349
L351:
	;
	v3867 = v3823
	v3874 = v3826
	goto L341
L352:
	;
	v3903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3887)), 0, 4)))
	v3904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3894)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3887)), 0, 4))) = v3903 ^ v3904
	v3907 = int32(4)
	v3908 = v3887 + v3907
	v3910 = v3894 + v3907
	if base.Ui32(v3910) < base.Ui32(v3805) {
		v3887 = v3908
		v3894 = v3910
		goto L352
	} else {
		goto L354
	}
L353:
	;
	v3916 = v3908
	v3923 = v3910
	goto L340
L354:
	;
	goto L353
L355:
	;
	v3940 = v3916
	v3943 = v3933
	v3947 = v3923
	goto L336
L356:
	;
	v4026 = v4004 & int32(3)
	if v4026 != 0 {
		goto L364
	} else {
		goto L365
	}
L357:
	;
	v4004 = v3943
	v4008 = v3947
	v4013 = v3940
	goto L356
L358:
	;
	if base.B2i32(base.Ui32(v3947) < base.Ui32(v3940+v3943))&base.B2i32(base.Ui32(v3940) < base.Ui32(v3943+v3947)) != 0 {
		goto L357
	} else {
		goto L359
	}
L359:
	;
	v3966 = v3943 & int32(-16)
	v3973 = v3940
	v3980 = v3947
	v3982 = v3966
	goto L360
L360:
	;
	v3989 = int32(0)
	base.Simd_p_fx40(m, v3973, v3980)
	v3996 = int32(16)
	v4001 = v3982 - v3996
	if v4001 != 0 {
		v3973 = v3973 + v3996
		v3980 = v3980 + v3996
		v3982 = v4001
		goto L360
	} else {
		goto L362
	}
L361:
	;
	if v3966 == v3943 {
		goto L335
	} else {
		goto L363
	}
L362:
	;
	goto L361
L363:
	;
	v4004 = v3943 & int32(15)
	v4008 = v3966 + v3947
	v4013 = v3940 + v3966
	goto L356
L364:
	;
	v4033 = v4026
	v4034 = v4008
	v4039 = v4013
	goto L367
L365:
	;
	v4060 = v4004
	v4064 = v4008
	v4069 = v4013
	goto L366
L366:
	;
	if base.Ui32(v4004-int32(1)) < base.Ui32(int32(3)) {
		goto L335
	} else {
		goto L370
	}
L367:
	;
	v4049 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4039)), 0, 1))))
	v4050 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4034)), 0, 1))))
	v4051 = v4049 ^ v4050
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4039)), 0, 1))) = uint8(v4051)
	v4053 = int32(1)
	v4054 = v4039 + v4053
	v4056 = v4034 + v4053
	v4058 = v4033 - v4053
	if v4058 != 0 {
		v4033 = v4058
		v4034 = v4056
		v4039 = v4054
		goto L367
	} else {
		goto L369
	}
L368:
	;
	v4060 = v4004 & int32(-4)
	v4064 = v4056
	v4069 = v4054
	goto L366
L369:
	;
	goto L368
L370:
	;
	v4082 = v4060
	v4086 = v4064
	v4091 = v4069
	goto L371
L371:
	;
	v4101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4091)), 0, 1))))
	v4102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4086)), 0, 1))))
	v4103 = v4101 ^ v4102
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4091)), 0, 1))) = uint8(v4103)
	v4105 = int32(1)
	v4106 = v4091 + v4105
	v4107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4106)), 0, 1))))
	v4110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4086+v4105)), 0, 1))))
	v4111 = v4107 ^ v4110
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4106)), 0, 1))) = uint8(v4111)
	v4113 = int32(2)
	v4114 = v4091 + v4113
	v4115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4114)), 0, 1))))
	v4118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4086+v4113)), 0, 1))))
	v4119 = v4115 ^ v4118
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4114)), 0, 1))) = uint8(v4119)
	v4121 = int32(3)
	v4122 = v4091 + v4121
	v4123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4122)), 0, 1))))
	v4126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4086+v4121)), 0, 1))))
	v4127 = v4123 ^ v4126
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4122)), 0, 1))) = uint8(v4127)
	v4129 = int32(4)
	v4134 = v4082 - v4129
	if v4134 != 0 {
		v4082 = v4134
		v4086 = v4086 + v4129
		v4091 = v4091 + v4129
		goto L371
	} else {
		goto L373
	}
L372:
	;
	goto L335
L373:
	;
	goto L372
L374:
	;
	if l3 != 0 {
		goto L250
	} else {
		goto L375
	}
L375:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = l9
	goto L250
}
func F_wc_AesNew(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	v5 = F_wolfSSL_Malloc(m, int32(336))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			v9 = int32(0)
			base.MemoryFill(m, v5, v9, int32(332))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 332, 4))) = l0
			v15 = v9
		} else {
			v15 = int32(-125)
		}
		if l2 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v15
		} else {
		}
		return v5
	}
}
func F_wc_AesSetIV(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v17 int32
	_ = v17
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v9 = l0 + int32(248)
		if l1 != 0 {
			v10 = int32(0)
			base.Simd_p_fx0(m, l1, v9)
		} else {
			v14, v14__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v9, int32(0), v14, v14__h)
		}
		v17 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v17
		return v17
	}
}
func F_wc_AesSetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	var v79, v79__h uint64
	_, _ = v79, v79__h
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v87 int32
	_ = v87
	var v97 int32
	_ = v97
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v182, v182__h uint64
	_, _ = v182, v182__h
	var v184, v184__h uint64
	_, _ = v184, v184__h
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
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
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v335 int32
	_ = v335
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v378 int32
	_ = v378
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v421 int32
	_ = v421
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v464 int32
	_ = v464
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v493 int32
	_ = v493
	var v499 int32
	_ = v499
	var v507 int32
	_ = v507
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v536 int32
	_ = v536
	var v542 int32
	_ = v542
	var v550 int32
	_ = v550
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
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v593 int32
	_ = v593
	var v602 int32
	_ = v602
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v622 int32
	_ = v622
	var v628 int32
	_ = v628
	var v636 int32
	_ = v636
	var v645 int32
	_ = v645
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v676 int32
	_ = v676
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v706 int32
	_ = v706
	var v715 int32
	_ = v715
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v771 int32
	_ = v771
	var v780 int32
	_ = v780
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v878 int32
	_ = v878
	var v884 int32
	_ = v884
	var v892 int32
	_ = v892
	var v901 int32
	_ = v901
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v918 int32
	_ = v918
	var v925 int32
	_ = v925
	var v931 int32
	_ = v931
	var v939 int32
	_ = v939
	var v948 int32
	_ = v948
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v963 int32
	_ = v963
	var v972 int32
	_ = v972
	var v978 int32
	_ = v978
	var v986 int32
	_ = v986
	var v995 int32
	_ = v995
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1019 int32
	_ = v1019
	var v1025 int32
	_ = v1025
	var v1033 int32
	_ = v1033
	var v1042 int32
	_ = v1042
	var v1047 int32
	_ = v1047
	var v1049 int32
	_ = v1049
	var v1051 int32
	_ = v1051
	var v1053 int32
	_ = v1053
	var v1055 int32
	_ = v1055
	var v1066 int32
	_ = v1066
	var v1072 int32
	_ = v1072
	var v1080 int32
	_ = v1080
	var v1089 int32
	_ = v1089
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1098 int32
	_ = v1098
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1106 int32
	_ = v1106
	var v1113 int32
	_ = v1113
	var v1119 int32
	_ = v1119
	var v1127 int32
	_ = v1127
	var v1136 int32
	_ = v1136
	var v1141 int32
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1147 int32
	_ = v1147
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1173 int32
	_ = v1173
	var v1177 int32
	_ = v1177
	var v1180 int32
	_ = v1180
	var v1183 int32
	_ = v1183
	var v1191 int32
	_ = v1191
	var v1200 int32
	_ = v1200
	var v1209 int32
	_ = v1209
	var v1212 int32
	_ = v1212
	var v1218 int32
	_ = v1218
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1243 int32
	_ = v1243
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1266 int32
	_ = v1266
	var v1267, v1267__h uint64
	_, _ = v1267, v1267__h
	var v1269, v1269__h uint64
	_, _ = v1269, v1269__h
	var v1274 int32
	_ = v1274
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1310 int32
	_ = v1310
	var v1312 int32
	_ = v1312
	var v1322 int32
	_ = v1322
	var v1323 int32
	_ = v1323
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1327 int32
	_ = v1327
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1334 int32
	_ = v1334
	var v1335 int32
	_ = v1335
	var v1336 int32
	_ = v1336
	var v1341 int32
	_ = v1341
	var v1345 int32
	_ = v1345
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1354 int32
	_ = v1354
	var v1358 int32
	_ = v1358
	var v1361 int32
	_ = v1361
	var v1362 int32
	_ = v1362
	var v1367 int32
	_ = v1367
	var v1371 int32
	_ = v1371
	var v1375 int32
	_ = v1375
	var v1376 int32
	_ = v1376
	var v1382 int32
	_ = v1382
	var v1386 int32
	_ = v1386
	var v1392 int32
	_ = v1392
	var v1396 int32
	_ = v1396
	var v1403 int32
	_ = v1403
	var v1407 int32
	_ = v1407
	var v1414 int32
	_ = v1414
	var v1418 int32
	_ = v1418
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1429 int32
	_ = v1429
	var v1433 int32
	_ = v1433
	var v1439 int32
	_ = v1439
	var v1443 int32
	_ = v1443
	var v1450 int32
	_ = v1450
	var v1454 int32
	_ = v1454
	var v1461 int32
	_ = v1461
	var v1465 int32
	_ = v1465
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1476 int32
	_ = v1476
	var v1480 int32
	_ = v1480
	var v1486 int32
	_ = v1486
	var v1490 int32
	_ = v1490
	var v1497 int32
	_ = v1497
	var v1501 int32
	_ = v1501
	var v1508 int32
	_ = v1508
	var v1512 int32
	_ = v1512
	var v1518 int32
	_ = v1518
	var v1519 int32
	_ = v1519
	var v1530 int32
	_ = v1530
	var v1537 int32
	_ = v1537
	v7 = int32(-173)
	if l0 == int32(0) {
		v1537 = v7
	} else {
		if base.Ui32(int32(240)) < base.Ui32(l2) {
			v1537 = v7
		} else {
			v21, v21__h = 0x0, 0x0
			v23 = int32(-173)
			v24 = int32(16)
			v25 = l2 - v24
			if base.Ui32(v24) < base.Ui32(v25) {
				v1530 = v23
			} else {
				if int32(1)<<(uint(v25)%32)&int32(65793) == int32(0) {
					v1530 = v23
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = int32(0)
					v38 = int32(base.Ui32(l2) >> (uint(int32(2)) % 32))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v38 + int32(6)
					v43 = l0 + int32(248)
					if l3 != 0 {
						v44 = int32(0)
						base.Simd_p_fx0(m, l3, v43)
					} else {
						v48, v48__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v43, int32(0), v48, v48__h)
					}
					v51 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v51
					v54 = base.B2i32(l2 == v51)
					if v54 == v51 {
						base.MemoryCopy(m, l0, l1, l2)
					} else {
					}
					if v38 != 0 {
						if base.Ui32(int32(16)) <= base.Ui32(l2) {
							v61 = v38 & int32(60)
							v65 = l0
							v68 = v61
							for {
								v78 = int32(0)
								base.Simd_p_fx41(m, v65, v21, v21__h)
								v87 = v68 - int32(4)
								if v87 != 0 {
									v65 = v65 + int32(16)
									v68 = v87
									continue
								} else {
									break
								}
								break
							}
							if v38 == v61 {
							} else {
								v97 = v61
								v112 = l0 + v97<<(uint(int32(2))%32)
								v116 = v38 - v97
								for {
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
									v131 = int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = int32(base.Ui32((v125^base.I32_rotr(v125, int32(16)))&int32(-16711936))>>(uint(v131)%32)) ^ base.I32_rotr(v125, v131)
									v140 = v116 - int32(1)
									if v140 != 0 {
										v112 = v112 + int32(4)
										v116 = v140
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v97 = int32(0)
							v112 = l0 + v97<<(uint(int32(2))%32)
							v116 = v38 - v97
							for {
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
								v131 = int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = int32(base.Ui32((v125^base.I32_rotr(v125, int32(16)))&int32(-16711936))>>(uint(v131)%32)) ^ base.I32_rotr(v125, v131)
								v140 = v116 - int32(1)
								if v140 != 0 {
									v112 = v112 + int32(4)
									v116 = v140
									continue
								} else {
									break
								}
								break
							}
						}
						if v54 == int32(0) {
							base.MemoryCopy(m, l0, l1, l2)
						} else {
						}
						if base.Ui32(int32(16)) <= base.Ui32(l2) {
							v164 = v38 & int32(60)
							v168 = l0
							v171 = v164
							for {
								v181 = int32(0)
								base.Simd_p_fx41(m, v168, v21, v21__h)
								v190 = v171 - int32(4)
								if v190 != 0 {
									v168 = v168 + int32(16)
									v171 = v190
									continue
								} else {
									break
								}
								break
							}
							if v164 == v38 {
							} else {
								v193 = v164
								v215 = l0 + v193<<(uint(int32(2))%32)
								v219 = v38 - v193
								for {
									v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
									v234 = int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4))) = int32(base.Ui32((v228^base.I32_rotr(v228, int32(16)))&int32(-16711936))>>(uint(v234)%32)) ^ base.I32_rotr(v228, v234)
									v243 = v219 - int32(1)
									if v243 != 0 {
										v215 = v215 + int32(4)
										v219 = v243
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v193 = int32(0)
							v215 = l0 + v193<<(uint(int32(2))%32)
							v219 = v38 - v193
							for {
								v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
								v234 = int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4))) = int32(base.Ui32((v228^base.I32_rotr(v228, int32(16)))&int32(-16711936))>>(uint(v234)%32)) ^ base.I32_rotr(v228, v234)
								v243 = v219 - int32(1)
								if v243 != 0 {
									v215 = v215 + int32(4)
									v219 = v243
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						if l2 == v51 {
						} else {
							base.MemoryCopy(m, l0, l1, l2)
						}
					}
					switch l2 - int32(16) {
					case 0:
						v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v264 = int32(15929008)
						v265 = int32(15931056)
						v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v267 = int32(14)
						v269 = int32(1020)
						v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(base.Ui32(v266)>>(uint(v267)%32))&v269)), 3, 1))))
						v273 = int32(24)
						v277 = int32(15932080)
						v278 = int32(6)
						v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(base.Ui32(v266)>>(uint(v278)%32))&v269)), 2, 1))))
						v284 = int32(16)
						v287 = int32(255)
						v289 = int32(2)
						v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v266&v287<<(uint(v289)%32))), 1, 1))))
						v293 = int32(8)
						v297 = int32(15930032)
						v298 = int32(22)
						v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(base.Ui32(v266)>>(uint(v298)%32))&v269)), 0, 1))))
						v304 = v263 ^ v272<<(uint(v273)%32) ^ v283<<(uint(v284)%32) ^ v292<<(uint(v293)%32) ^ v303
						v306 = v304 ^ int32(16777216)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v306
						v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v309 = v306 ^ v308
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v309
						v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v312 = v311 ^ v309
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v312
						v314 = v266 ^ v312
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v314
						v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(base.Ui32(v314)>>(uint(v298)%32))&v269)), 0, 1))))
						v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(base.Ui32(v314)>>(uint(v278)%32))&v269)), 2, 1))))
						v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(base.Ui32(v314)>>(uint(v267)%32))&v269)), 3, 1))))
						v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v314&v287<<(uint(v289)%32))), 1, 1))))
						v349 = v304 ^ (v321 | (v327<<(uint(v284)%32) | v335<<(uint(v273)%32) | v344<<(uint(v293)%32)))
						v351 = v349 ^ int32(50331648)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v351
						v353 = v351 ^ v311
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v353
						v355 = v309 ^ v351
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v355
						v357 = v314 ^ v353
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v357
						v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(base.Ui32(v357)>>(uint(v298)%32))&v269)), 0, 1))))
						v370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(base.Ui32(v357)>>(uint(v278)%32))&v269)), 2, 1))))
						v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(base.Ui32(v357)>>(uint(v267)%32))&v269)), 3, 1))))
						v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v357&v287<<(uint(v289)%32))), 1, 1))))
						v392 = v349 ^ (v364 | (v370<<(uint(v284)%32) | v378<<(uint(v273)%32) | v387<<(uint(v293)%32)))
						v394 = v392 ^ int32(117440512)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v394
						v396 = v394 ^ v355
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v396
						v398 = v396 ^ v314
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v398
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v396 ^ v353
						v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(base.Ui32(v398)>>(uint(v298)%32))&v269)), 0, 1))))
						v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(base.Ui32(v398)>>(uint(v278)%32))&v269)), 2, 1))))
						v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(base.Ui32(v398)>>(uint(v267)%32))&v269)), 3, 1))))
						v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v398&v287<<(uint(v289)%32))), 1, 1))))
						v435 = v392 ^ (v407 | (v413<<(uint(v284)%32) | v421<<(uint(v273)%32) | v430<<(uint(v293)%32)))
						v437 = v435 ^ int32(251658240)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v437
						v439 = v353 ^ v437
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v439
						v441 = v396 ^ v437
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v441
						v443 = v398 ^ v439
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v443
						v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(base.Ui32(v443)>>(uint(v298)%32))&v269)), 0, 1))))
						v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(base.Ui32(v443)>>(uint(v278)%32))&v269)), 2, 1))))
						v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(base.Ui32(v443)>>(uint(v267)%32))&v269)), 3, 1))))
						v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v443&v287<<(uint(v289)%32))), 1, 1))))
						v478 = v435 ^ (v450 | (v456<<(uint(v284)%32) | v464<<(uint(v273)%32) | v473<<(uint(v293)%32)))
						v480 = v478 ^ int32(520093696)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v480
						v482 = v480 ^ v441
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v482
						v484 = v482 ^ v398
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v484
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v482 ^ v439
						v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(base.Ui32(v484)>>(uint(v298)%32))&v269)), 0, 1))))
						v499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(base.Ui32(v484)>>(uint(v278)%32))&v269)), 2, 1))))
						v507 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(base.Ui32(v484)>>(uint(v267)%32))&v269)), 3, 1))))
						v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v484&v287<<(uint(v289)%32))), 1, 1))))
						v521 = v478 ^ (v493 | (v499<<(uint(v284)%32) | v507<<(uint(v273)%32) | v516<<(uint(v293)%32)))
						v523 = v521 ^ int32(1056964608)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v523
						v525 = v439 ^ v523
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v525
						v527 = v482 ^ v523
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v527
						v529 = v484 ^ v525
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v529
						v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(base.Ui32(v529)>>(uint(v298)%32))&v269)), 0, 1))))
						v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(base.Ui32(v529)>>(uint(v278)%32))&v269)), 2, 1))))
						v550 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(base.Ui32(v529)>>(uint(v267)%32))&v269)), 3, 1))))
						v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v529&v287<<(uint(v289)%32))), 1, 1))))
						v564 = v521 ^ (v536 | (v542<<(uint(v284)%32) | v550<<(uint(v273)%32) | v559<<(uint(v293)%32)))
						v566 = v564 ^ int32(2130706432)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v566
						v568 = v566 ^ v527
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v568
						v570 = v484 ^ v568
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v570
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v525 ^ v568
						v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(base.Ui32(v570)>>(uint(v298)%32))&v269)), 0, 1))))
						v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(base.Ui32(v570)>>(uint(v278)%32))&v269)), 2, 1))))
						v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(base.Ui32(v570)>>(uint(v267)%32))&v269)), 3, 1))))
						v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v570&v287<<(uint(v289)%32))), 1, 1))))
						v607 = v564 ^ (v579 | (v585<<(uint(v284)%32) | v593<<(uint(v273)%32) | v602<<(uint(v293)%32)))
						v609 = v607 ^ int32(-16777216)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v609
						v611 = v525 ^ v609
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v611
						v613 = v568 ^ v609
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v613
						v615 = v570 ^ v611
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v615
						v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(base.Ui32(v615)>>(uint(v298)%32))&v269)), 0, 1))))
						v628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(base.Ui32(v615)>>(uint(v278)%32))&v269)), 2, 1))))
						v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(base.Ui32(v615)>>(uint(v267)%32))&v269)), 3, 1))))
						v645 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v615&v287<<(uint(v289)%32))), 1, 1))))
						v650 = v607 ^ (v622 | (v628<<(uint(v284)%32) | v636<<(uint(v273)%32) | v645<<(uint(v293)%32)))
						v652 = v650 ^ int32(-469762048)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v652
						v654 = v652 ^ v613
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v654
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v611 ^ v654
						v663 = v570 ^ v654
						v1161 = v663
						v1162 = v663
						v1163 = v611
						v1164 = v654
						v1166 = int32(172)
						v1167 = v650
						v1168 = int32(168)
						v1169 = int32(164)
						v1170 = int32(156)
						v1171 = int32(-771751936)
						v1173 = int32(160)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1170)), 0, 4))) = v1162
						v1177 = int32(15929008)
						v1180 = int32(1020)
						v1183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177+int32(base.Ui32(v1162)>>(uint(int32(6))%32))&v1180)), 3074, 1))))
						v1191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177+int32(base.Ui32(v1162)>>(uint(int32(14))%32))&v1180)), 2051, 1))))
						v1200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177+v1162&int32(255)<<(uint(int32(2))%32))), 1, 1))))
						v1209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177+int32(base.Ui32(v1162)>>(uint(int32(22))%32))&v1180)), 1024, 1))))
						v1212 = v1167 ^ (v1183<<(uint(int32(16))%32) | v1191<<(uint(int32(24))%32) | v1200<<(uint(int32(8))%32) | v1209) ^ v1171
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1173)), 0, 4))) = v1212
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1169)), 0, 4))) = v1212 ^ v1164
						v1218 = v1212 ^ v1163
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1168)), 0, 4))) = v1218
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1166)), 0, 4))) = v1161 ^ v1218
					default:
					case 8:
						v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v815 = int32(15929008)
						v816 = int32(15931056)
						v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v818 = int32(14)
						v820 = int32(1020)
						v823 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816+int32(base.Ui32(v817)>>(uint(v818)%32))&v820)), 3, 1))))
						v824 = int32(24)
						v828 = int32(15932080)
						v829 = int32(6)
						v834 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828+int32(base.Ui32(v817)>>(uint(v829)%32))&v820)), 2, 1))))
						v835 = int32(16)
						v838 = int32(255)
						v840 = int32(2)
						v843 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815+v817&v838<<(uint(v840)%32))), 1, 1))))
						v844 = int32(8)
						v848 = int32(15930032)
						v849 = int32(22)
						v854 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848+int32(base.Ui32(v817)>>(uint(v849)%32))&v820)), 0, 1))))
						v855 = v814 ^ v823<<(uint(v824)%32) ^ v834<<(uint(v835)%32) ^ v843<<(uint(v844)%32) ^ v854
						v857 = v855 ^ int32(16777216)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v857
						v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v860 = v857 ^ v859
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v860
						v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v863 = v862 ^ v860
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v863
						v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v866 = v865 ^ v863
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v866
						v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v869 = v868 ^ v866
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v869
						v871 = v817 ^ v869
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v871
						v878 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848+int32(base.Ui32(v871)>>(uint(v849)%32))&v820)), 0, 1))))
						v884 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828+int32(base.Ui32(v871)>>(uint(v829)%32))&v820)), 2, 1))))
						v892 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816+int32(base.Ui32(v871)>>(uint(v818)%32))&v820)), 3, 1))))
						v901 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815+v871&v838<<(uint(v840)%32))), 1, 1))))
						v906 = v855 ^ (v878 | (v884<<(uint(v835)%32) | v892<<(uint(v824)%32) | v901<<(uint(v844)%32)))
						v908 = v906 ^ int32(50331648)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v908
						v910 = v908 ^ v862
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v910
						v912 = v860 ^ v908
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v912
						v914 = v910 ^ v868
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v914
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v910 ^ v866
						v918 = v871 ^ v914
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v918
						v925 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848+int32(base.Ui32(v918)>>(uint(v849)%32))&v820)), 0, 1))))
						v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828+int32(base.Ui32(v918)>>(uint(v829)%32))&v820)), 2, 1))))
						v939 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816+int32(base.Ui32(v918)>>(uint(v818)%32))&v820)), 3, 1))))
						v948 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815+v918&v838<<(uint(v840)%32))), 1, 1))))
						v953 = v906 ^ (v925 | (v931<<(uint(v835)%32) | v939<<(uint(v824)%32) | v948<<(uint(v844)%32)))
						v955 = v953 ^ int32(117440512)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v955
						v957 = v955 ^ v912
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v957
						v959 = v866 ^ v957
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v959
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v910 ^ v957
						v963 = v871 ^ v959
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v963
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v959 ^ v914
						v972 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848+int32(base.Ui32(v963)>>(uint(v849)%32))&v820)), 0, 1))))
						v978 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828+int32(base.Ui32(v963)>>(uint(v829)%32))&v820)), 2, 1))))
						v986 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816+int32(base.Ui32(v963)>>(uint(v818)%32))&v820)), 3, 1))))
						v995 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815+v963&v838<<(uint(v840)%32))), 1, 1))))
						v1000 = v953 ^ (v972 | (v978<<(uint(v835)%32) | v986<<(uint(v824)%32) | v995<<(uint(v844)%32)))
						v1002 = v1000 ^ int32(251658240)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v1002
						v1004 = v1002 ^ v868
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v1004
						v1006 = v910 ^ v1002
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v1006
						v1008 = v957 ^ v1002
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v1008
						v1010 = v963 ^ v1004
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v1010
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v959 ^ v1006
						v1019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848+int32(base.Ui32(v1010)>>(uint(v849)%32))&v820)), 0, 1))))
						v1025 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828+int32(base.Ui32(v1010)>>(uint(v829)%32))&v820)), 2, 1))))
						v1033 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816+int32(base.Ui32(v1010)>>(uint(v818)%32))&v820)), 3, 1))))
						v1042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815+v1010&v838<<(uint(v840)%32))), 1, 1))))
						v1047 = v1000 ^ (v1019 | (v1025<<(uint(v835)%32) | v1033<<(uint(v824)%32) | v1042<<(uint(v844)%32)))
						v1049 = v1047 ^ int32(520093696)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v1049
						v1051 = v1008 ^ v1049
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v1051
						v1053 = v871 ^ v1051
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v1053
						v1055 = v959 ^ v1051
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v1055
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v1051 ^ v1006
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v1055 ^ v1004
						v1066 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848+int32(base.Ui32(v1053)>>(uint(v849)%32))&v820)), 0, 1))))
						v1072 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828+int32(base.Ui32(v1053)>>(uint(v829)%32))&v820)), 2, 1))))
						v1080 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816+int32(base.Ui32(v1053)>>(uint(v818)%32))&v820)), 3, 1))))
						v1089 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815+v1053&v838<<(uint(v840)%32))), 1, 1))))
						v1094 = v1047 ^ (v1066 | (v1072<<(uint(v835)%32) | v1080<<(uint(v824)%32) | v1089<<(uint(v844)%32)))
						v1096 = v1094 ^ int32(1056964608)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v1096
						v1098 = v1096 ^ v1006
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v1098
						v1100 = v1096 ^ v1051
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v1100
						v1102 = v1098 ^ v1004
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v1102
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v1098 ^ v1055
						v1106 = v1053 ^ v1102
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v1106
						v1113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848+int32(base.Ui32(v1106)>>(uint(v849)%32))&v820)), 0, 1))))
						v1119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828+int32(base.Ui32(v1106)>>(uint(v829)%32))&v820)), 2, 1))))
						v1127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816+int32(base.Ui32(v1106)>>(uint(v818)%32))&v820)), 3, 1))))
						v1136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815+v1106&v838<<(uint(v840)%32))), 1, 1))))
						v1141 = v1094 ^ (v1113 | (v1119<<(uint(v835)%32) | v1127<<(uint(v824)%32) | v1136<<(uint(v844)%32)))
						v1143 = v1141 ^ int32(2130706432)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v1143
						v1145 = v1143 ^ v1100
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v1145
						v1147 = v1145 ^ v1055
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v1147
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v1098 ^ v1145
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v1147 ^ v1102
						v1161 = v1147
						v1162 = v1147 ^ v1053
						v1163 = v1098
						v1164 = v1145
						v1166 = int32(204)
						v1167 = v1141
						v1168 = int32(200)
						v1169 = int32(196)
						v1170 = int32(188)
						v1171 = int32(-16777216)
						v1173 = int32(192)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1170)), 0, 4))) = v1162
						v1177 = int32(15929008)
						v1180 = int32(1020)
						v1183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177+int32(base.Ui32(v1162)>>(uint(int32(6))%32))&v1180)), 3074, 1))))
						v1191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177+int32(base.Ui32(v1162)>>(uint(int32(14))%32))&v1180)), 2051, 1))))
						v1200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177+v1162&int32(255)<<(uint(int32(2))%32))), 1, 1))))
						v1209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177+int32(base.Ui32(v1162)>>(uint(int32(22))%32))&v1180)), 1024, 1))))
						v1212 = v1167 ^ (v1183<<(uint(int32(16))%32) | v1191<<(uint(int32(24))%32) | v1200<<(uint(int32(8))%32) | v1209) ^ v1171
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1173)), 0, 4))) = v1212
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1169)), 0, 4))) = v1212 ^ v1164
						v1218 = v1212 ^ v1163
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1168)), 0, 4))) = v1218
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1166)), 0, 4))) = v1161 ^ v1218
					case 16:
						v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v669 = v666
						v670 = int32(-192)
						v676 = int32(15933104)
						for {
							v684 = l0 + v670
							v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 4)))
							v688 = int32(15929008)
							v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(220))), 0, 4)))
							v694 = int32(1020)
							v697 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688+int32(base.Ui32(v691)>>(uint(int32(14))%32))&v694)), 2051, 1))))
							v706 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688+int32(base.Ui32(v691)>>(uint(int32(6))%32))&v694)), 3074, 1))))
							v715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688+v691&int32(255)<<(uint(int32(2))%32))), 1, 1))))
							v724 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688+int32(base.Ui32(v691)>>(uint(int32(22))%32))&v694)), 1024, 1))))
							v726 = v687 ^ (v697<<(uint(int32(24))%32) ^ v669 ^ v706<<(uint(int32(16))%32) ^ v715<<(uint(int32(8))%32) ^ v724)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(224))), 0, 4))) = v726
							v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(196))), 0, 4)))
							v733 = v732 ^ v726
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(228))), 0, 4))) = v733
							v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(200))), 0, 4)))
							v740 = v739 ^ v733
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(232))), 0, 4))) = v740
							v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(204))), 0, 4)))
							v747 = v746 ^ v740
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(236))), 0, 4))) = v747
							if v670 == int32(0) {
								break
							} else {
								v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(208))), 0, 4)))
								v756 = int32(15929008)
								v759 = int32(1020)
								v762 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756+int32(base.Ui32(v747)>>(uint(int32(22))%32))&v759)), 2051, 1))))
								v771 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756+int32(base.Ui32(v747)>>(uint(int32(14))%32))&v759)), 3074, 1))))
								v780 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756+int32(base.Ui32(v747)>>(uint(int32(6))%32))&v759)), 1, 1))))
								v789 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756+v747&int32(255)<<(uint(int32(2))%32))), 1024, 1))))
								v790 = v755 ^ v762<<(uint(int32(24))%32) ^ v771<<(uint(int32(16))%32) ^ v780<<(uint(int32(8))%32) ^ v789
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(240))), 0, 4))) = v790
								v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(212))), 0, 4)))
								v797 = v796 ^ v790
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(244))), 0, 4))) = v797
								v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(216))), 0, 4)))
								v804 = v803 ^ v797
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(248))), 0, 4))) = v804
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+int32(252))), 0, 4))) = v691 ^ v804
								v669 = v726
								v670 = v670 + int32(32)
								v676 = v676 + int32(4)
								continue
							}
							break
						}
					}
					v1239 = base.AtomicFence(m)
					v1240 = int32(0)
					if l4 != int32(1) {
						v1530 = v1240
					} else {
						v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
						v1245 = v1243 << (uint(int32(2)) % 32)
						if v1245 != 0 {
							v1246 = int32(4)
							v1252 = v1245
							v1253 = l0 + v1243<<(uint(v1246)%32)
							v1256 = l0
							v1257 = v1246
							for {
								v1266 = int32(0)
								base.Simd_p_fx8(m, v1256, v1253)
								v1274 = int32(16)
								v1278 = int32(4)
								v1279 = v1252 - v1278
								if base.Ui32(v1257) < base.Ui32(v1279) {
									v1252 = v1279
									v1253 = v1253 - v1274
									v1256 = v1256 + v1274
									v1257 = v1257 + v1278
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						v1299 = base.AtomicFence(m)
						v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
						if base.Ui32(v1300) < base.Ui32(int32(2)) {
							v1530 = v1240
						} else {
							v1310 = int32(1)
							v1312 = l0 + int32(28)
							for {
								v1322 = int32(15934176)
								v1323 = int32(15930032)
								v1324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1312)), 0, 4)))
								v1325 = int32(14)
								v1327 = int32(1020)
								v1330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+int32(base.Ui32(v1324)>>(uint(v1325)%32))&v1327)), 0, 1))))
								v1331 = int32(2)
								v1334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322+v1330<<(uint(v1331)%32))), 0, 4)))
								v1335 = int32(15933152)
								v1336 = int32(22)
								v1341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+int32(base.Ui32(v1324)>>(uint(v1336)%32))&v1327)), 0, 1))))
								v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1335+v1341<<(uint(v1331)%32))), 0, 4)))
								v1348 = int32(15935200)
								v1349 = int32(6)
								v1354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+int32(base.Ui32(v1324)>>(uint(v1349)%32))&v1327)), 0, 1))))
								v1358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1348+v1354<<(uint(v1331)%32))), 0, 4)))
								v1361 = int32(15936224)
								v1362 = int32(255)
								v1367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+v1324&v1362<<(uint(v1331)%32))), 0, 1))))
								v1371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1361+v1367<<(uint(v1331)%32))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1312)), 0, 4))) = v1334 ^ v1345 ^ v1358 ^ v1371
								v1375 = v1312 - int32(12)
								v1376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1375)), 0, 4)))
								v1382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+int32(base.Ui32(v1376)>>(uint(v1325)%32))&v1327)), 0, 1))))
								v1386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322+v1382<<(uint(v1331)%32))), 0, 4)))
								v1392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+int32(base.Ui32(v1376)>>(uint(v1336)%32))&v1327)), 0, 1))))
								v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1335+v1392<<(uint(v1331)%32))), 0, 4)))
								v1403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+int32(base.Ui32(v1376)>>(uint(v1349)%32))&v1327)), 0, 1))))
								v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1348+v1403<<(uint(v1331)%32))), 0, 4)))
								v1414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+v1376&v1362<<(uint(v1331)%32))), 0, 1))))
								v1418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1361+v1414<<(uint(v1331)%32))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1375)), 0, 4))) = v1386 ^ v1396 ^ v1407 ^ v1418
								v1422 = v1312 - int32(8)
								v1423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 0, 4)))
								v1429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+int32(base.Ui32(v1423)>>(uint(v1325)%32))&v1327)), 0, 1))))
								v1433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322+v1429<<(uint(v1331)%32))), 0, 4)))
								v1439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+int32(base.Ui32(v1423)>>(uint(v1336)%32))&v1327)), 0, 1))))
								v1443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1335+v1439<<(uint(v1331)%32))), 0, 4)))
								v1450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+int32(base.Ui32(v1423)>>(uint(v1349)%32))&v1327)), 0, 1))))
								v1454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1348+v1450<<(uint(v1331)%32))), 0, 4)))
								v1461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+v1423&v1362<<(uint(v1331)%32))), 0, 1))))
								v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1361+v1461<<(uint(v1331)%32))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 0, 4))) = v1433 ^ v1443 ^ v1454 ^ v1465
								v1469 = v1312 - int32(4)
								v1470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469)), 0, 4)))
								v1476 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+int32(base.Ui32(v1470)>>(uint(v1325)%32))&v1327)), 0, 1))))
								v1480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322+v1476<<(uint(v1331)%32))), 0, 4)))
								v1486 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+int32(base.Ui32(v1470)>>(uint(v1336)%32))&v1327)), 0, 1))))
								v1490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1335+v1486<<(uint(v1331)%32))), 0, 4)))
								v1497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+int32(base.Ui32(v1470)>>(uint(v1349)%32))&v1327)), 0, 1))))
								v1501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1348+v1497<<(uint(v1331)%32))), 0, 4)))
								v1508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323+v1470&v1362<<(uint(v1331)%32))), 0, 1))))
								v1512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1361+v1508<<(uint(v1331)%32))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469)), 0, 4))) = v1480 ^ v1490 ^ v1501 ^ v1512
								v1518 = v1310 + int32(1)
								v1519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
								if base.Ui32(v1518) < base.Ui32(v1519) {
									v1310 = v1518
									v1312 = v1312 + int32(16)
									continue
								} else {
									break
								}
								break
							}
							v1530 = v1240
						}
					}
				}
			}
			v1537 = v1530
		}
	}
	return v1537
}
func F_wc_CheckPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v63 int32
	_ = v63
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163, v163__h uint64
	_, _ = v163, v163__h
	var v166 int32
	_ = v166
	var v167, v167__h uint64
	_, _ = v167, v167__h
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v543 int32
	_ = v543
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v600 int32
	_ = v600
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v637 int32
	_ = v637
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v675 int32
	_ = v675
	var v680 int32
	_ = v680
	var v694 int32
	_ = v694
	var v702 int32
	_ = v702
	var v706 int32
	_ = v706
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v738 int32
	_ = v738
	var v751 int32
	_ = v751
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v788 int32
	_ = v788
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v800 int32
	_ = v800
	var v806 int32
	_ = v806
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v835 int32
	_ = v835
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v856 int32
	_ = v856
	var v859 int32
	_ = v859
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v872 int32
	_ = v872
	var v876 int32
	_ = v876
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v904 int32
	_ = v904
	var v909 int32
	_ = v909
	var v922 int32
	_ = v922
	var v926 int32
	_ = v926
	var v929 int32
	_ = v929
	var v933 int32
	_ = v933
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v948 int32
	_ = v948
	var v955 int32
	_ = v955
	var v958 int32
	_ = v958
	var v960 int32
	_ = v960
	var v967 int32
	_ = v967
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v984 int32
	_ = v984
	var v991 int32
	_ = v991
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v1004 int32
	_ = v1004
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1019 int32
	_ = v1019
	var v1024 int32
	_ = v1024
	var v1040 int32
	_ = v1040
	v9 = m.G0
	v11 = v9 - int32(33040)
	m.G0 = v11
	v13 = int32(-173)
	if l0 == int32(0) {
		v1040 = v13
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(33040)
	return v1040
L2:
	;
	if l2 == int32(0) {
		v1040 = v13
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = int32(0)
	switch l4 - int32(2025223203) {
	case 0, 5:
		goto L5
	case 1, 2, 3, 4:
		v1040 = v18
		goto L1
	default:
		goto L6
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(66)
	v730 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v730
	v733 = v11 + int32(16528)
	if v733 == v730 {
		goto L202
	} else {
		goto L203
	}
L5:
	;
	v237 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v237
	v240 = v11 + int32(16528)
	if v240 == v237 {
		goto L77
	} else {
		goto L78
	}
L6:
	;
	if l4 == int32(826901527) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	if l4 != int32(2140104148) {
		v1040 = v18
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v25 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v25
	v28 = v11 + int32(16528)
	if v28 == v25 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v38 < int32(0) {
		v1040 = v38
		goto L1
	} else {
		goto L13
	}
L10:
	;
	v38 = int32(-173)
	goto L9
L11:
	;
	goto L12
L12:
	;
	v33 = int32(0)
	base.MemoryFill(m, v28, v33, int32(100))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 100, 4))) = l5
	v38 = v33
	goto L9
L13:
	;
	v42 = v11 + int32(16)
	v44 = v11 + int32(16528)
	v48 = m.G0
	v50 = v48 - int32(144)
	m.G0 = v50
	v52 = int32(-173)
	if l0 == int32(0) {
		v126 = v52
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v204 = v11 + int32(16528)
	if v204 != 0 {
		goto L64
	} else {
		goto L65
	}
L15:
	;
	if v126 != 0 {
		v202 = v126
		goto L14
	} else {
		goto L42
	}
L16:
	;
	m.G0 = v50 + int32(144)
	goto L15
L17:
	;
	if v42 == int32(0) {
		v126 = v52
		goto L16
	} else {
		goto L18
	}
L18:
	;
	if v44 == int32(0) {
		v126 = v52
		goto L16
	} else {
		goto L19
	}
L19:
	;
	if l1 == int32(0) {
		v126 = v52
		goto L16
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 140, 4))) = int32(2140104148)
	v63 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 136, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 132, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 128, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 124, 4))) = v63
	v83 = F_DecodeAsymKey_Assign(m, l0, v42, l1, v63, v63, v50+int32(136), v50+int32(128), v50+int32(132), v50+int32(124), v50+int32(140))
	mBase = m.M
	if v83 != 0 {
		v126 = v83
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v84 = int32(32)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 128, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 124, 4)))
	v91 = base.B2i32(base.Ui32(v85) < base.Ui32(int32(33))) & base.B2i32(base.Ui32(v88) < base.Ui32(int32(66)))
	if v91 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	if v103 != 0 {
		goto L36
	} else {
		goto L37
	}
L23:
	;
	if v103 == int32(0) {
		goto L22
	} else {
		goto L31
	}
L24:
	;
	v102 = v84
	v103 = v91
	goto L23
L25:
	;
	goto L26
L26:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 136, 4)))
	if v94 == int32(0) {
		v102 = v84
		v103 = v91
		goto L23
	} else {
		goto L27
	}
L27:
	;
	if v85 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	base.MemoryCopy(m, v50+int32(80), v94, v85)
	goto L30
L29:
	;
	goto L30
L30:
	;
	v102 = v85
	v103 = int32(1)
	goto L23
L31:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 132, 4)))
	if v106 == int32(0) {
		goto L22
	} else {
		goto L32
	}
L32:
	;
	if v88 == int32(0) {
		goto L22
	} else {
		goto L33
	}
L33:
	;
	base.MemoryCopy(m, v50, v106, v88)
	goto L22
L34:
	;
	v122 = F_wc_ed25519_import_private_key(m, v50+int32(80), v102, v50, v119, v44)
	mBase = m.M
	v126 = v122
	goto L16
L35:
	;
	if v88 != 0 {
		v119 = v88
		goto L34
	} else {
		goto L41
	}
L36:
	;
	if v91 != 0 {
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	if v91 != 0 {
		v119 = int32(65)
		goto L34
	} else {
		goto L40
	}
L39:
	;
	v126 = int32(-132)
	goto L16
L40:
	;
	v126 = int32(-132)
	goto L16
L41:
	;
	v118 = F_wc_ed25519_import_private_only(m, v50+int32(80), v102, v44)
	mBase = m.M
	v126 = v118
	goto L16
L42:
	;
	v132 = v11 + int32(16528)
	v134 = int32(-173)
	if base.Ui32(l3) < base.Ui32(int32(32)) {
		v191 = v134
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if v194 != 0 {
		v202 = v194
		goto L14
	} else {
		goto L59
	}
L44:
	;
	v194 = v191
	goto L43
L45:
	;
	if l2 == int32(0) {
		v191 = v134
		goto L44
	} else {
		goto L46
	}
L46:
	;
	if v132 == int32(0) {
		v191 = v134
		goto L44
	} else {
		goto L47
	}
L47:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if l3 != int32(33) {
		goto L52
	} else {
		goto L53
	}
L48:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 96, 1))))
	v188 = v186 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 96, 1))) = uint8(v188)
	v191 = v185
	goto L44
L49:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 96, 1))))
	v180 = v178 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 96, 1))) = uint8(v180)
	v182 = F_wc_ed25519_check_key(m, v132)
	mBase = m.M
	if v182 != 0 {
		v185 = v182
		goto L48
	} else {
		goto L58
	}
L50:
	;
	v175 = F_ge_compress_key(m, v132, l2+int32(1), l2+int32(33), int32(32))
	mBase = m.M
	if v175 != 0 {
		v185 = v175
		goto L48
	} else {
		goto L57
	}
L51:
	;
	v162 = int32(16)
	v166 = int32(0)
	base.Simd_p_fx42(m, v160, v132)
	goto L49
L52:
	;
	if base.B2i32(v141&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(l3)) != 0 {
		goto L50
	} else {
		goto L55
	}
L53:
	;
	if v141&int32(255) != int32(64) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v160 = l2 + int32(1)
	goto L51
L55:
	;
	if l3 != int32(32) {
		v185 = int32(-173)
		goto L48
	} else {
		goto L56
	}
L56:
	;
	v160 = l2
	goto L51
L57:
	;
	goto L49
L58:
	;
	v194 = int32(0)
	goto L43
L59:
	;
	v195 = int32(1)
	v198 = F_wc_ed25519_check_key(m, v11+int32(16528))
	mBase = m.M
	if base.Ui32(v198) <= base.Ui32(v195) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v201 = v195
	goto L62
L61:
	;
	v201 = v198
	goto L62
L62:
	;
	v202 = v201
	goto L14
L63:
	;
	v1040 = v202
	goto L1
L64:
	;
	v207 = base.AtomicFence(m)
	v209 = v204 & int32(3)
	if v209 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	goto L66
L66:
	;
	goto L63
L67:
	;
	v233 = base.AtomicFence(m)
	goto L66
L68:
	;
	base.MemoryFill(m, v204, int32(0), int32(104))
	goto L67
L69:
	;
	goto L70
L70:
	;
	v216 = int32(4) - v209
	if v216 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	base.MemoryFill(m, v204, int32(0), v216)
	goto L73
L72:
	;
	goto L73
L73:
	;
	v219 = v204 + v216
	v220 = int32(0)
	base.MemoryFill(m, v219, v220, int32(100))
	if v209 == v220 {
		goto L67
	} else {
		goto L74
	}
L74:
	;
	if v209 == int32(0) {
		goto L67
	} else {
		goto L75
	}
L75:
	;
	base.MemoryFill(m, v219+int32(100), int32(0), v209)
	goto L67
L76:
	;
	if v282 < int32(0) {
		v1040 = v282
		goto L1
	} else {
		goto L83
	}
L77:
	;
	v282 = int32(-173)
	goto L76
L78:
	;
	goto L79
L79:
	;
	v246 = int32(0)
	base.MemoryFill(m, v240, v246, int32(16508))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16480, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16488, 4))) = int32(-1)
	v253 = v11 + int32(18588)
	v258 = F_sp_init_multi(m, v240, v253, v246, v246, v246, v246)
	mBase = m.M
	if v258 != 0 {
		v277 = v258
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v282 = v277
	goto L76
L81:
	;
	v259 = int32(0)
	v272 = F_sp_init_multi(m, v11+int32(20648), v11+int32(22708), v11+int32(24768), v11+int32(26828), v11+int32(28888), v11+int32(30948))
	mBase = m.M
	if v272 == v259 {
		v277 = v259
		goto L80
	} else {
		goto L82
	}
L82:
	;
	F_sp_clear(m, v240)
	mBase = m.M
	F_sp_clear(m, v253)
	mBase = m.M
	v277 = v272
	goto L80
L83:
	;
	v286 = v11 + int32(16)
	if v286 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	if v328 < int32(0) {
		goto L91
	} else {
		goto L92
	}
L85:
	;
	v328 = int32(-173)
	goto L84
L86:
	;
	goto L87
L87:
	;
	v292 = int32(0)
	base.MemoryFill(m, v286, v292, int32(16508))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 16480, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 16488, 4))) = int32(-1)
	v299 = v11 + int32(2076)
	v304 = F_sp_init_multi(m, v286, v299, v292, v292, v292, v292)
	mBase = m.M
	if v304 != 0 {
		v323 = v304
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v328 = v323
	goto L84
L89:
	;
	v305 = int32(0)
	v318 = F_sp_init_multi(m, v11+int32(4136), v11+int32(6196), v11+int32(8256), v11+int32(10316), v11+int32(12376), v11+int32(14436))
	mBase = m.M
	if v318 == v305 {
		v323 = v305
		goto L88
	} else {
		goto L90
	}
L90:
	;
	F_sp_clear(m, v286)
	mBase = m.M
	F_sp_clear(m, v299)
	mBase = m.M
	v323 = v318
	goto L88
L91:
	;
	v333 = F_wc_FreeRsaKey(m, v11+int32(16528))
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	goto L93
L93:
	;
	v338 = v11 + int32(12)
	v340 = v11 + int32(16528)
	v343 = m.G0
	v345 = v343 - int32(304)
	m.G0 = v345
	v347 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 15, 1))) = uint8(v347)
	if l0 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L94:
	;
	return int32(0)
L95:
	;
	v1040 = v328
	goto L1
L96:
	;
	v722 = F_wc_FreeRsaKey(m, v11+int32(16))
	mBase = m.M
	v723 = m.ExcPending
	if v723 != 0 {
		goto L94
	} else {
		goto L199
	}
L97:
	;
	if v444 != 0 {
		v719 = v444
		goto L96
	} else {
		goto L118
	}
L98:
	;
	if v439&int32(1) != 0 {
		goto L106
	} else {
		goto L107
	}
L99:
	;
	v430 = int32(0)
	base.MemoryFill(m, v345+int32(16), v430, int32(280))
	v437 = int32(-173)
	v438 = base.B2i32(v340 != v430)
	v439 = int32(1)
	goto L98
L100:
	;
	if v338 == int32(0) {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	if v340 == int32(0) {
		goto L99
	} else {
		goto L102
	}
L102:
	;
	v357 = int32(0)
	v358 = F_ToTraditionalInline_ex2(m, l0, v338, l1, v345+int32(8), v357)
	mBase = m.M
	base.MemoryFill(m, v345+int32(16), v357, int32(280))
	v364 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 68, 1))) = uint8(v364)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 52, 4))) = v345 + int32(15)
	if v340 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v369 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 96, 1))) = uint8(v369)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 124, 1))) = uint8(v369)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 152, 1))) = uint8(v369)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 180, 1))) = uint8(v369)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 208, 1))) = uint8(v369)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 236, 1))) = uint8(v369)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 264, 1))) = uint8(v369)
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 80, 4))) = v340 + v384
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534436, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 108, 4))) = v340 + v388
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534440, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 136, 4))) = v340 + v392
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534444, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 164, 4))) = v340 + v396
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534448, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 192, 4))) = v340 + v400
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534452, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 220, 4))) = v340 + v404
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 292, 1))) = uint8(v369)
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534456, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 248, 4))) = v340 + v410
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534460, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 276, 4))) = v340 + v414
	goto L105
L104:
	;
	goto L105
L105:
	;
	v423 = int32(1)
	v424 = F_GetASN_Items(m, int32(15939904), v345+int32(16), int32(10), v423, l0, v338, l1)
	mBase = m.M
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 15, 1))))
	v437 = v424
	v438 = base.B2i32(v340 != int32(0))
	v439 = base.B2i32(base.Ui32(v423) < base.Ui32(v425))
	goto L98
L106:
	;
	v443 = int32(-140)
	goto L108
L107:
	;
	v443 = v437
	goto L108
L108:
	;
	if v437 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v444 = v437
	goto L111
L110:
	;
	v444 = v443
	goto L111
L111:
	;
	if v438 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	m.G0 = v345 + int32(304)
	goto L97
L113:
	;
	if v444 != 0 {
		goto L112
	} else {
		goto L116
	}
L114:
	;
	if v444 != 0 {
		goto L113
	} else {
		goto L115
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 16488, 4))) = int32(1)
	goto L112
L116:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v450
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 100, 4)))
	v455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v452-v450))), 0, 1))))
	if v455 != 0 {
		goto L112
	} else {
		goto L117
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v450 - int32(1)
	goto L112
L118:
	;
	v464 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v464
	v468 = int32(16)
	v469 = v11 + v468
	v473 = m.G0
	v475 = v473 - v468
	m.G0 = v475
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 12, 4))) = v464
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 8, 4))) = v464
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 4, 4))) = v464
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 4))) = v464
	if v469 == v464 {
		goto L121
	} else {
		goto L122
	}
L119:
	;
	if v525 != 0 {
		v719 = v525
		goto L96
	} else {
		goto L142
	}
L120:
	;
	m.G0 = v475 + int32(16)
	goto L119
L121:
	;
	v525 = int32(-173)
	goto L120
L122:
	;
	goto L123
L123:
	;
	v494 = F_wc_RsaPublicKeyDecode_ex(m, l2, v11+int32(12), l3, v475+int32(12), v475+int32(4), v475+int32(8), v475)
	mBase = m.M
	if v494 != 0 {
		v525 = v494
		goto L120
	} else {
		goto L124
	}
L124:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 12, 4)))
	if v495 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v525 = int32(-173)
	goto L120
L126:
	;
	goto L127
L127:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 8, 4)))
	if v500 == int32(0) {
		v525 = int32(-173)
		goto L120
	} else {
		goto L128
	}
L128:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 16488, 4))) = int32(0)
	v507 = F_sp_init(m, v469)
	mBase = m.M
	if v507 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v525 = int32(-110)
	goto L120
L130:
	;
	goto L131
L131:
	;
	v509 = int32(-142)
	v510 = F_sp_read_unsigned_bin(m, v469, v495, v504)
	mBase = m.M
	if v510 != 0 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	F_sp_clear(m, v520)
	mBase = m.M
	v525 = v521
	goto L120
L133:
	;
	v520 = v469
	v521 = v509
	goto L132
L134:
	;
	goto L135
L135:
	;
	v512 = v11 + int32(2076)
	v513 = F_sp_init(m, v512)
	mBase = m.M
	if v513 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v520 = v469
	v521 = int32(-110)
	goto L132
L137:
	;
	goto L138
L138:
	;
	v515 = F_sp_read_unsigned_bin(m, v512, v500, v503)
	mBase = m.M
	if v515 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v525 = int32(0)
	goto L120
L140:
	;
	goto L141
L141:
	;
	F_sp_clear(m, v469)
	mBase = m.M
	v520 = v512
	v521 = v509
	goto L132
L142:
	;
	v533 = v11 + int32(16528)
	v535 = v11 + int32(16)
	if v533 == v535 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	if v623 != 0 {
		v719 = int32(-120)
		goto L96
	} else {
		goto L169
	}
L144:
	;
	v623 = int32(0)
	goto L143
L145:
	;
	goto L146
L146:
	;
	v543 = int32(-1)
	if v533 == int32(0) {
		v612 = v543
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v623 = v612
	goto L143
L148:
	;
	if v535 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v623 = int32(1)
	goto L143
L150:
	;
	goto L151
L151:
	;
	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 4, 1))))
	v550 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 4, 1))))
	if base.Ui32(v550) < base.Ui32(v549) {
		v612 = v543
		goto L147
	} else {
		goto L152
	}
L152:
	;
	v552 = int32(1)
	if base.Ui32(v549) < base.Ui32(v550) {
		v612 = v552
		goto L147
	} else {
		goto L153
	}
L153:
	;
	v554 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 0, 2))))
	v555 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 2))))
	if base.Ui32(v555) < base.Ui32(v554) {
		v600 = v552
		goto L154
	} else {
		goto L155
	}
L154:
	;
	if v549 == int32(1) {
		goto L166
	} else {
		goto L167
	}
L155:
	;
	if base.Ui32(v554) < base.Ui32(v555) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v600 = int32(-1)
	goto L154
L157:
	;
	v558 = int32(0)
	if v554 == v558 {
		v600 = v558
		goto L154
	} else {
		goto L158
	}
L158:
	;
	v566 = v554<<(uint(int32(2))%32) + int32(4)
	v569 = v533 + v566
	v570 = v535 + v566
	v575 = v554 + int32(1)
	goto L159
L159:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 4)))
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4)))
	if base.Ui32(v577) < base.Ui32(v576) {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	v600 = v558
	goto L154
L161:
	;
	v600 = int32(1)
	goto L154
L162:
	;
	goto L163
L163:
	;
	if base.Ui32(v576) < base.Ui32(v577) {
		goto L156
	} else {
		goto L164
	}
L164:
	;
	v581 = int32(4)
	v586 = v575 - int32(1)
	if int32(2) <= v586 {
		v569 = v569 - v581
		v570 = v570 - v581
		v575 = v586
		goto L159
	} else {
		goto L165
	}
L165:
	;
	goto L160
L166:
	;
	v608 = int32(0) - v600
	goto L168
L167:
	;
	v608 = v600
	goto L168
L168:
	;
	v612 = v608
	goto L147
L169:
	;
	v627 = v11 + int32(18588)
	v629 = v11 + int32(2076)
	if v627 == v629 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	if v717 != 0 {
		goto L196
	} else {
		goto L197
	}
L171:
	;
	v717 = int32(0)
	goto L170
L172:
	;
	goto L173
L173:
	;
	v637 = int32(-1)
	if v627 == int32(0) {
		v706 = v637
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v717 = v706
	goto L170
L175:
	;
	if v629 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v717 = int32(1)
	goto L170
L177:
	;
	goto L178
L178:
	;
	v643 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627)), 4, 1))))
	v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 4, 1))))
	if base.Ui32(v644) < base.Ui32(v643) {
		v706 = v637
		goto L174
	} else {
		goto L179
	}
L179:
	;
	v646 = int32(1)
	if base.Ui32(v643) < base.Ui32(v644) {
		v706 = v646
		goto L174
	} else {
		goto L180
	}
L180:
	;
	v648 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627)), 0, 2))))
	v649 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 0, 2))))
	if base.Ui32(v649) < base.Ui32(v648) {
		v694 = v646
		goto L181
	} else {
		goto L182
	}
L181:
	;
	if v643 == int32(1) {
		goto L193
	} else {
		goto L194
	}
L182:
	;
	if base.Ui32(v648) < base.Ui32(v649) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v694 = int32(-1)
	goto L181
L184:
	;
	v652 = int32(0)
	if v648 == v652 {
		v694 = v652
		goto L181
	} else {
		goto L185
	}
L185:
	;
	v660 = v648<<(uint(int32(2))%32) + int32(4)
	v663 = v627 + v660
	v664 = v629 + v660
	v669 = v648 + int32(1)
	goto L186
L186:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 4)))
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 4)))
	if base.Ui32(v671) < base.Ui32(v670) {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	v694 = v652
	goto L181
L188:
	;
	v694 = int32(1)
	goto L181
L189:
	;
	goto L190
L190:
	;
	if base.Ui32(v670) < base.Ui32(v671) {
		goto L183
	} else {
		goto L191
	}
L191:
	;
	v675 = int32(4)
	v680 = v669 - int32(1)
	if int32(2) <= v680 {
		v663 = v663 - v675
		v664 = v664 - v675
		v669 = v680
		goto L186
	} else {
		goto L192
	}
L192:
	;
	goto L187
L193:
	;
	v702 = int32(0) - v694
	goto L195
L194:
	;
	v702 = v694
	goto L195
L195:
	;
	v706 = v702
	goto L174
L196:
	;
	v718 = int32(-120)
	goto L198
L197:
	;
	v718 = int32(1)
	goto L198
L198:
	;
	v719 = v718
	goto L96
L199:
	;
	v726 = F_wc_FreeRsaKey(m, v11+int32(16528))
	mBase = m.M
	v727 = m.ExcPending
	if v727 != 0 {
		goto L94
	} else {
		goto L200
	}
L200:
	;
	v1040 = v719
	goto L1
L201:
	;
	if v755 < int32(0) {
		v1040 = v755
		goto L1
	} else {
		goto L208
	}
L202:
	;
	v755 = int32(-173)
	goto L201
L203:
	;
	goto L204
L204:
	;
	v738 = int32(0)
	base.MemoryFill(m, v733, v738, int32(8272))
	v751 = F_sp_init_multi(m, v11+int32(22736), v11+int32(16552), v11+int32(18612), v11+int32(20672), v738, v738)
	mBase = m.M
	if v751 != 0 {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v755 = int32(-125)
	goto L201
L206:
	;
	goto L207
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733)), 20, 4))) = l5
	v755 = int32(0)
	goto L201
L208:
	;
	v758 = int32(8)
	v759 = v11 + v758
	v761 = v11 + int32(16528)
	v762 = int32(0)
	v765 = m.G0
	v767 = v765 - int32(256)
	m.G0 = v767
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 15, 1))) = uint8(v762)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 4, 4))) = v762
	v788 = F_ToTraditionalInline_ex2(m, l0, v759, l1, v767+v758, v767+int32(4))
	mBase = m.M
	if v762 <= v788 {
		goto L211
	} else {
		goto L212
	}
L209:
	;
	if v11+int32(16528) != 0 {
		goto L290
	} else {
		goto L291
	}
L210:
	;
	if v846 != 0 {
		v1024 = v846
		goto L209
	} else {
		goto L234
	}
L211:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 4, 4)))
	v792 = int32(0)
	v794 = F_wc_ecc_get_oid(m, v791, v792, v792)
	mBase = m.M
	v795 = v794
	goto L213
L212:
	;
	v795 = v762
	goto L213
L213:
	;
	if base.B2i32(l0 != v762)&base.B2i32(v759 != v762)&base.B2i32(v761 != v762)&base.B2i32(l1 != v762) == int32(0) {
		goto L215
	} else {
		goto L216
	}
L214:
	;
	m.G0 = v767 + int32(256)
	goto L210
L215:
	;
	v846 = int32(-173)
	goto L214
L216:
	;
	goto L217
L217:
	;
	v800 = v767 + int32(16)
	base.MemoryFill(m, v800, int32(0), int32(224))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 144, 4))) = int32(3)
	v806 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 68, 1))) = uint8(v806)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 52, 4))) = v767 + int32(15)
	v816 = F_GetASN_Items(m, int32(15940048), v800, int32(8), v806, l0, v759, l1)
	mBase = m.M
	v818 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 15, 1))))
	if v818 != v806 {
		goto L220
	} else {
		goto L221
	}
L218:
	;
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 80, 4)))
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 84, 4)))
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 220, 4)))
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 224, 4)))
	v845 = F_wc_ecc_import_private_key_ex(m, v841, v842, v843, v844, v761, v840)
	mBase = m.M
	v846 = v845
	goto L214
L219:
	;
	if v822 != 0 {
		v846 = v822
		goto L214
	} else {
		goto L233
	}
L220:
	;
	v821 = int32(-140)
	goto L222
L221:
	;
	v821 = v816
	goto L222
L222:
	;
	if v816 != 0 {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v822 = v816
	goto L225
L224:
	;
	v822 = v821
	goto L225
L225:
	;
	if v822 != 0 {
		goto L219
	} else {
		goto L226
	}
L226:
	;
	v823 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 125, 1))))
	if v823 == int32(0) {
		goto L219
	} else {
		goto L227
	}
L227:
	;
	v826 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 153, 1))))
	if v826 == int32(0) {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v846 = int32(-140)
	goto L214
L229:
	;
	goto L230
L230:
	;
	v830 = int32(-172)
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 148, 4)))
	v832 = int32(0)
	v835 = F_wc_ecc_get_oid(m, v831, v832, v767+int32(252))
	mBase = m.M
	if v835 < v832 {
		v846 = v830
		goto L214
	} else {
		goto L231
	}
L231:
	;
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 252, 4)))
	if v838 != 0 {
		v840 = v835
		goto L218
	} else {
		goto L232
	}
L232:
	;
	v846 = v830
	goto L214
L233:
	;
	v840 = v795
	goto L218
L234:
	;
	v852 = v11 + int32(16528)
	v854 = v11 + int32(16)
	v856 = v11 + int32(12)
	v859 = int32(-173)
	if v852 == int32(0) {
		v886 = v859
		goto L236
	} else {
		goto L237
	}
L235:
	;
	if v886 != 0 {
		v1024 = v886
		goto L209
	} else {
		goto L243
	}
L236:
	;
	goto L235
L237:
	;
	if v854 == int32(0) {
		v886 = v859
		goto L236
	} else {
		goto L238
	}
L238:
	;
	if v856 == int32(0) {
		v886 = v859
		goto L236
	} else {
		goto L239
	}
L239:
	;
	v866 = int32(-170)
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 4, 4)))
	if base.Ui32(v867-int32(5)) < base.Ui32(int32(-6)) {
		v886 = v866
		goto L236
	} else {
		goto L240
	}
L240:
	;
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 16, 4)))
	if v872 == int32(0) {
		v886 = v866
		goto L236
	} else {
		goto L241
	}
L241:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 0, 4)))
	if v876&int32(-2) != int32(2) {
		v886 = int32(-173)
		goto L236
	} else {
		goto L242
	}
L242:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 0, 4)))
	v885 = F_wc_export_int(m, v11+int32(22736), v854, v856, v883, int32(2))
	mBase = m.M
	v886 = v885
	goto L236
L243:
	;
	if v11+int32(16528) != 0 {
		goto L245
	} else {
		goto L246
	}
L244:
	;
	v904 = v11 + int32(16528)
	if v904 == int32(0) {
		goto L250
	} else {
		goto L251
	}
L245:
	;
	F_sp_clear(m, v11+int32(16552))
	mBase = m.M
	F_sp_clear(m, v11+int32(18612))
	mBase = m.M
	F_sp_clear(m, v11+int32(20672))
	mBase = m.M
	F_sp_forcezero(m, v11+int32(22736))
	mBase = m.M
	goto L247
L246:
	;
	goto L247
L247:
	;
	goto L244
L248:
	;
	v944 = v11 + int32(16)
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v948 = base.AtomicFence(m)
	if v944&int32(3) == int32(0) {
		v997 = v944
		v998 = v945
		goto L265
	} else {
		goto L266
	}
L249:
	;
	if v926 != 0 {
		v942 = v926
		goto L248
	} else {
		goto L256
	}
L250:
	;
	v926 = int32(-173)
	goto L249
L251:
	;
	goto L252
L252:
	;
	v909 = int32(0)
	base.MemoryFill(m, v904, v909, int32(8272))
	v922 = F_sp_init_multi(m, v11+int32(22736), v11+int32(16552), v11+int32(18612), v11+int32(20672), v909, v909)
	mBase = m.M
	if v922 != 0 {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v926 = int32(-125)
	goto L249
L254:
	;
	goto L255
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 20, 4))) = l5
	v926 = int32(0)
	goto L249
L256:
	;
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v933 = F_wc_ecc_import_private_key_ex(m, v11+int32(16), v929, l2, l3, v11+int32(16528), int32(0))
	mBase = m.M
	goto L257
L257:
	;
	if v933 != 0 {
		v942 = v933
		goto L248
	} else {
		goto L258
	}
L258:
	;
	v937 = F_wc_ecc_check_key(m, v11+int32(16528))
	mBase = m.M
	v938 = m.ExcPending
	if v938 != 0 {
		goto L94
	} else {
		goto L259
	}
L259:
	;
	if base.Ui32(v937) <= base.Ui32(int32(1)) {
		goto L260
	} else {
		goto L261
	}
L260:
	;
	v941 = int32(1)
	goto L262
L261:
	;
	v941 = v937
	goto L262
L262:
	;
	v942 = v941
	goto L248
L263:
	;
	v1024 = v942
	goto L209
L264:
	;
	goto L263
L265:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v998) {
		goto L280
	} else {
		goto L281
	}
L266:
	;
	if v945 == int32(0) {
		goto L264
	} else {
		goto L267
	}
L267:
	;
	v955 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 0, 1))) = uint8(v955)
	v958 = v945 - int32(1)
	v960 = v11 + int32(17)
	if v960&int32(3) == v955 {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v997 = v960
	v998 = v958
	goto L265
L269:
	;
	goto L270
L270:
	;
	if v958 == int32(0) {
		goto L264
	} else {
		goto L271
	}
L271:
	;
	v967 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 1, 1))) = uint8(v967)
	v970 = v945 - int32(2)
	v972 = v11 + int32(18)
	if v972&int32(3) == v967 {
		goto L272
	} else {
		goto L273
	}
L272:
	;
	v997 = v972
	v998 = v970
	goto L265
L273:
	;
	goto L274
L274:
	;
	if v970 == int32(0) {
		goto L264
	} else {
		goto L275
	}
L275:
	;
	v979 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 2, 1))) = uint8(v979)
	v981 = int32(3)
	v982 = v945 - v981
	v984 = v11 + int32(19)
	if v984&v981 == v979 {
		goto L276
	} else {
		goto L277
	}
L276:
	;
	v997 = v984
	v998 = v982
	goto L265
L277:
	;
	goto L278
L278:
	;
	if v982 == int32(0) {
		goto L264
	} else {
		goto L279
	}
L279:
	;
	v991 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 3, 1))) = uint8(v991)
	v997 = v11 + int32(20)
	v998 = v945 - int32(4)
	goto L265
L280:
	;
	v1004 = v998 & int32(-4)
	if v1004 != 0 {
		goto L283
	} else {
		goto L284
	}
L281:
	;
	v1010 = v997
	v1011 = v998
	goto L282
L282:
	;
	if v1011 == int32(0) {
		goto L286
	} else {
		goto L287
	}
L283:
	;
	base.MemoryFill(m, v997, int32(0), v1004)
	goto L285
L284:
	;
	goto L285
L285:
	;
	v1010 = v997 + v1004
	v1011 = v998 & int32(3)
	goto L282
L286:
	;
	v1019 = base.AtomicFence(m)
	goto L264
L287:
	;
	if v1011 == int32(0) {
		goto L286
	} else {
		goto L288
	}
L288:
	;
	base.MemoryFill(m, v1010, int32(0), v1011)
	goto L286
L289:
	;
	v1040 = v1024
	goto L1
L290:
	;
	F_sp_clear(m, v11+int32(16552))
	mBase = m.M
	F_sp_clear(m, v11+int32(18612))
	mBase = m.M
	F_sp_clear(m, v11+int32(20672))
	mBase = m.M
	F_sp_forcezero(m, v11+int32(22736))
	mBase = m.M
	goto L292
L291:
	;
	goto L292
L292:
	;
	goto L289
}
func F_wc_Des3_CbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v69 int32
	_ = v69
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v197 int32
	_ = v197
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v200, v200__h uint64
	_, _ = v200, v200__h
	var v201, v201__h uint64
	_, _ = v201, v201__h
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v324 int64
	_ = v324
	var v325 int64
	_ = v325
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v504 int32
	_ = v504
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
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
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v620 int32
	_ = v620
	var v635 int64
	_ = v635
	var v637 int32
	_ = v637
	var v642 int32
	_ = v642
	var v657 int32
	_ = v657
	v24 = int32(-173)
	if l0 == int32(0) {
		v657 = v24
	} else {
		if l1 == int32(0) {
			v657 = v24
		} else {
			if l2 == int32(0) {
				v657 = v24
			} else {
				v31 = int32(0)
				v33 = int32(base.Ui32(l3) >> (uint(int32(3)) % 32))
				if v33 == v31 {
					v657 = v31
				} else {
					v39 = l0 + int32(387)
					v40 = int32(3)
					v43 = l0 + int32(386)
					v47 = l0 + int32(385)
					v51 = l0 + int32(384)
					v55 = l1
					v56 = l2
					v69 = v33
					for {
						if (v56|v51)&int32(3) == int32(0) {
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4))) = v82 ^ v83
							v87 = l0 + int32(388)
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v88 ^ v89
						} else {
							if (v51^v56)&int32(3) == int32(0) {
								if v51&v40 == int32(0) {
									v100 = int32(8)
									v142 = v51
									v143 = v56
									v144 = v100
									v145 = v56 + v100
								} else {
									v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
									v105 = v103 ^ v104
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v105)
									if v47&v40 == int32(0) {
										v137 = v56 + int32(1)
										v138 = int32(7)
										v139 = v47
									} else {
										v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
										v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
										v114 = v112 ^ v113
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v114)
										if v43&v40 == int32(0) {
											v137 = v56 + int32(2)
											v138 = int32(6)
											v139 = v43
										} else {
											v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
											v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 2, 1))))
											v123 = v121 ^ v122
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v123)
											if v39&v40 == int32(0) {
												v137 = v56 + int32(3)
												v138 = int32(5)
												v139 = v39
											} else {
												v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
												v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 3, 1))))
												v132 = v130 ^ v131
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v132)
												v134 = int32(4)
												v137 = v56 + v134
												v138 = v134
												v139 = l0 + int32(388)
											}
										}
									}
									v142 = v139
									v143 = v137
									v144 = v138
									v145 = v137 + int32(4)
								}
								v149 = v143 + int32(4)
								if base.Ui32(v149) < base.Ui32(v145) {
									v151 = v145
								} else {
									v151 = v149
								}
								v152 = v143 ^ int32(-1) + v151
								if base.Ui32(v152) < base.Ui32(int32(28)) {
									v215 = v142
									v216 = v143
									v238 = v215
									v239 = v216
									for {
										v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
										v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = v258 ^ v259
										v262 = int32(4)
										v263 = v238 + v262
										v265 = v239 + v262
										if base.Ui32(v265) < base.Ui32(v145) {
											v238 = v263
											v239 = v265
											continue
										} else {
											break
										}
										break
									}
									v270 = v263
									v271 = v265
								} else {
									v156 = v152 & int32(-4)
									if base.B2i32(base.Ui32(v142) < base.Ui32(v149+v156))&base.B2i32(base.Ui32(v143) < base.Ui32(v142+v156+int32(4))) != 0 {
										v215 = v142
										v216 = v143
										v238 = v215
										v239 = v216
										for {
											v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
											v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = v258 ^ v259
											v262 = int32(4)
											v263 = v238 + v262
											v265 = v239 + v262
											if base.Ui32(v265) < base.Ui32(v145) {
												v238 = v263
												v239 = v265
												continue
											} else {
												break
											}
											break
										}
										v270 = v263
										v271 = v265
									} else {
										v164 = int32(2)
										v167 = int32(base.Ui32(v152)>>(uint(v164)%32)) + int32(1)
										v169 = v167 & int32(2147483644)
										v171 = v169 << (uint(v164) % 32)
										v172 = v143 + v171
										v173 = v171 + v142
										v179 = v142
										v181 = v143
										v184 = v169
										for {
											v197 = int32(0)
											base.Simd_p_fx40(m, v179, v181)
											v204 = int32(16)
											v209 = v184 - int32(4)
											if v209 != 0 {
												v179 = v179 + v204
												v181 = v181 + v204
												v184 = v209
												continue
											} else {
												break
											}
											break
										}
										if v169 == v167 {
											v270 = v173
											v271 = v172
										} else {
											v215 = v173
											v216 = v172
											v238 = v215
											v239 = v216
											for {
												v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
												v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = v258 ^ v259
												v262 = int32(4)
												v263 = v238 + v262
												v265 = v239 + v262
												if base.Ui32(v265) < base.Ui32(v145) {
													v238 = v263
													v239 = v265
													continue
												} else {
													break
												}
												break
											}
											v270 = v263
											v271 = v265
										}
									}
								}
								v291 = v144 & int32(3)
								if v291 == int32(0) {
								} else {
									v297 = v270
									v298 = v271
									v300 = v291
									if base.Ui32(v300) < base.Ui32(int32(8)) {
										v335 = v297
										v336 = v298
										v338 = v300
										v342 = v338 & int32(3)
										if v342 != 0 {
											v348 = v335
											v349 = v336
											v350 = v342
											for {
												v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))))
												v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
												v370 = v368 ^ v369
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))) = uint8(v370)
												v372 = int32(1)
												v373 = v348 + v372
												v375 = v349 + v372
												v377 = v350 - v372
												if v377 != 0 {
													v348 = v373
													v349 = v375
													v350 = v377
													continue
												} else {
													break
												}
												break
											}
											v381 = v373
											v382 = v375
											v384 = v338 & int32(12)
										} else {
											v381 = v335
											v382 = v336
											v384 = v338
										}
										if base.Ui32(v338-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v406 = v381
											v407 = v382
											v409 = v384
											for {
												v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
												v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))))
												v428 = v426 ^ v427
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))) = uint8(v428)
												v430 = int32(1)
												v431 = v406 + v430
												v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))))
												v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v430)), 0, 1))))
												v436 = v432 ^ v435
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))) = uint8(v436)
												v438 = int32(2)
												v439 = v406 + v438
												v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))))
												v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v438)), 0, 1))))
												v444 = v440 ^ v443
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))) = uint8(v444)
												v446 = int32(3)
												v447 = v406 + v446
												v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))))
												v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v446)), 0, 1))))
												v452 = v448 ^ v451
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))) = uint8(v452)
												v454 = int32(4)
												v459 = v409 - v454
												if v459 != 0 {
													v406 = v406 + v454
													v407 = v407 + v454
													v409 = v459
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										if base.B2i32(base.Ui32(v298) < base.Ui32(v297+v300))&base.B2i32(base.Ui32(v297) < base.Ui32(v298+v300)) != 0 {
											v335 = v297
											v336 = v298
											v338 = v300
											v342 = v338 & int32(3)
											if v342 != 0 {
												v348 = v335
												v349 = v336
												v350 = v342
												for {
													v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))))
													v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
													v370 = v368 ^ v369
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))) = uint8(v370)
													v372 = int32(1)
													v373 = v348 + v372
													v375 = v349 + v372
													v377 = v350 - v372
													if v377 != 0 {
														v348 = v373
														v349 = v375
														v350 = v377
														continue
													} else {
														break
													}
													break
												}
												v381 = v373
												v382 = v375
												v384 = v338 & int32(12)
											} else {
												v381 = v335
												v382 = v336
												v384 = v338
											}
											if base.Ui32(v338-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v406 = v381
												v407 = v382
												v409 = v384
												for {
													v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
													v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))))
													v428 = v426 ^ v427
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))) = uint8(v428)
													v430 = int32(1)
													v431 = v406 + v430
													v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))))
													v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v430)), 0, 1))))
													v436 = v432 ^ v435
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))) = uint8(v436)
													v438 = int32(2)
													v439 = v406 + v438
													v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))))
													v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v438)), 0, 1))))
													v444 = v440 ^ v443
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))) = uint8(v444)
													v446 = int32(3)
													v447 = v406 + v446
													v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))))
													v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v446)), 0, 1))))
													v452 = v448 ^ v451
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))) = uint8(v452)
													v454 = int32(4)
													v459 = v409 - v454
													if v459 != 0 {
														v406 = v406 + v454
														v407 = v407 + v454
														v409 = v459
														continue
													} else {
														break
													}
													break
												}
											}
										} else {
											v324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 8)))
											v325 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 8))) = v324 ^ v325
											v329 = v300 & int32(8)
											if v300 == v329 {
											} else {
												v335 = v297 + v329
												v336 = v298 + v329
												v338 = v300 & int32(3)
												v342 = v338 & int32(3)
												if v342 != 0 {
													v348 = v335
													v349 = v336
													v350 = v342
													for {
														v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))))
														v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
														v370 = v368 ^ v369
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))) = uint8(v370)
														v372 = int32(1)
														v373 = v348 + v372
														v375 = v349 + v372
														v377 = v350 - v372
														if v377 != 0 {
															v348 = v373
															v349 = v375
															v350 = v377
															continue
														} else {
															break
														}
														break
													}
													v381 = v373
													v382 = v375
													v384 = v338 & int32(12)
												} else {
													v381 = v335
													v382 = v336
													v384 = v338
												}
												if base.Ui32(v338-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v406 = v381
													v407 = v382
													v409 = v384
													for {
														v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
														v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))))
														v428 = v426 ^ v427
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))) = uint8(v428)
														v430 = int32(1)
														v431 = v406 + v430
														v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))))
														v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v430)), 0, 1))))
														v436 = v432 ^ v435
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))) = uint8(v436)
														v438 = int32(2)
														v439 = v406 + v438
														v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))))
														v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v438)), 0, 1))))
														v444 = v440 ^ v443
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))) = uint8(v444)
														v446 = int32(3)
														v447 = v406 + v446
														v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))))
														v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v446)), 0, 1))))
														v452 = v448 ^ v451
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))) = uint8(v452)
														v454 = int32(4)
														v459 = v409 - v454
														if v459 != 0 {
															v406 = v406 + v454
															v407 = v407 + v454
															v409 = v459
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
							} else {
								v297 = v51
								v298 = v56
								v300 = int32(8)
								if base.Ui32(v300) < base.Ui32(int32(8)) {
									v335 = v297
									v336 = v298
									v338 = v300
									v342 = v338 & int32(3)
									if v342 != 0 {
										v348 = v335
										v349 = v336
										v350 = v342
										for {
											v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))))
											v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
											v370 = v368 ^ v369
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))) = uint8(v370)
											v372 = int32(1)
											v373 = v348 + v372
											v375 = v349 + v372
											v377 = v350 - v372
											if v377 != 0 {
												v348 = v373
												v349 = v375
												v350 = v377
												continue
											} else {
												break
											}
											break
										}
										v381 = v373
										v382 = v375
										v384 = v338 & int32(12)
									} else {
										v381 = v335
										v382 = v336
										v384 = v338
									}
									if base.Ui32(v338-int32(1)) < base.Ui32(int32(3)) {
									} else {
										v406 = v381
										v407 = v382
										v409 = v384
										for {
											v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
											v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))))
											v428 = v426 ^ v427
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))) = uint8(v428)
											v430 = int32(1)
											v431 = v406 + v430
											v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))))
											v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v430)), 0, 1))))
											v436 = v432 ^ v435
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))) = uint8(v436)
											v438 = int32(2)
											v439 = v406 + v438
											v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))))
											v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v438)), 0, 1))))
											v444 = v440 ^ v443
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))) = uint8(v444)
											v446 = int32(3)
											v447 = v406 + v446
											v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))))
											v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v446)), 0, 1))))
											v452 = v448 ^ v451
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))) = uint8(v452)
											v454 = int32(4)
											v459 = v409 - v454
											if v459 != 0 {
												v406 = v406 + v454
												v407 = v407 + v454
												v409 = v459
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									if base.B2i32(base.Ui32(v298) < base.Ui32(v297+v300))&base.B2i32(base.Ui32(v297) < base.Ui32(v298+v300)) != 0 {
										v335 = v297
										v336 = v298
										v338 = v300
										v342 = v338 & int32(3)
										if v342 != 0 {
											v348 = v335
											v349 = v336
											v350 = v342
											for {
												v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))))
												v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
												v370 = v368 ^ v369
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))) = uint8(v370)
												v372 = int32(1)
												v373 = v348 + v372
												v375 = v349 + v372
												v377 = v350 - v372
												if v377 != 0 {
													v348 = v373
													v349 = v375
													v350 = v377
													continue
												} else {
													break
												}
												break
											}
											v381 = v373
											v382 = v375
											v384 = v338 & int32(12)
										} else {
											v381 = v335
											v382 = v336
											v384 = v338
										}
										if base.Ui32(v338-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v406 = v381
											v407 = v382
											v409 = v384
											for {
												v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
												v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))))
												v428 = v426 ^ v427
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))) = uint8(v428)
												v430 = int32(1)
												v431 = v406 + v430
												v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))))
												v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v430)), 0, 1))))
												v436 = v432 ^ v435
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))) = uint8(v436)
												v438 = int32(2)
												v439 = v406 + v438
												v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))))
												v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v438)), 0, 1))))
												v444 = v440 ^ v443
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))) = uint8(v444)
												v446 = int32(3)
												v447 = v406 + v446
												v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))))
												v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v446)), 0, 1))))
												v452 = v448 ^ v451
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))) = uint8(v452)
												v454 = int32(4)
												v459 = v409 - v454
												if v459 != 0 {
													v406 = v406 + v454
													v407 = v407 + v454
													v409 = v459
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										v324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 8)))
										v325 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 8))) = v324 ^ v325
										v329 = v300 & int32(8)
										if v300 == v329 {
										} else {
											v335 = v297 + v329
											v336 = v298 + v329
											v338 = v300 & int32(3)
											v342 = v338 & int32(3)
											if v342 != 0 {
												v348 = v335
												v349 = v336
												v350 = v342
												for {
													v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))))
													v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
													v370 = v368 ^ v369
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))) = uint8(v370)
													v372 = int32(1)
													v373 = v348 + v372
													v375 = v349 + v372
													v377 = v350 - v372
													if v377 != 0 {
														v348 = v373
														v349 = v375
														v350 = v377
														continue
													} else {
														break
													}
													break
												}
												v381 = v373
												v382 = v375
												v384 = v338 & int32(12)
											} else {
												v381 = v335
												v382 = v336
												v384 = v338
											}
											if base.Ui32(v338-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v406 = v381
												v407 = v382
												v409 = v384
												for {
													v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
													v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))))
													v428 = v426 ^ v427
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))) = uint8(v428)
													v430 = int32(1)
													v431 = v406 + v430
													v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))))
													v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v430)), 0, 1))))
													v436 = v432 ^ v435
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))) = uint8(v436)
													v438 = int32(2)
													v439 = v406 + v438
													v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))))
													v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v438)), 0, 1))))
													v444 = v440 ^ v443
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))) = uint8(v444)
													v446 = int32(3)
													v447 = v406 + v446
													v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))))
													v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v446)), 0, 1))))
													v452 = v448 ^ v451
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))) = uint8(v452)
													v454 = int32(4)
													v459 = v409 - v454
													if v459 != 0 {
														v406 = v406 + v454
														v407 = v407 + v454
														v409 = v459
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
						}
						v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
						v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(388))), 0, 4)))
						v489 = m.G0
						v490 = int32(16)
						v491 = v489 - v490
						m.G0 = v491
						v496 = int32(-16711936)
						v498 = int32(8)
						v504 = base.I32_rotl(int32(base.Ui32((v486^base.I32_rotr(v486, v490))&v496)>>(uint(v498)%32))^base.I32_rotr(v486, v498), int32(4))
						v514 = int32(base.Ui32((v483^base.I32_rotr(v483, v490))&v496)>>(uint(v498)%32)) ^ base.I32_rotr(v483, v498)
						v516 = int32(-252645136)
						v517 = (v504 ^ v514) & v516
						v519 = int32(12)
						v520 = base.I32_rotl(v517^v504, v519)
						v521 = v514 ^ v517
						v523 = int32(-65536)
						v524 = (v520 ^ v521) & v523
						v527 = base.I32_rotl(v524^v520, int32(14))
						v528 = v521 ^ v524
						v530 = int32(858993459)
						v531 = (v527 ^ v528) & v530
						v534 = base.I32_rotl(v531^v527, int32(26))
						v535 = v528 ^ v531
						v537 = int32(16711935)
						v538 = (v534 ^ v535) & v537
						v541 = base.I32_rotl(v538^v534, int32(9))
						v542 = v535 ^ v538
						v544 = int32(-1431655766)
						v545 = (v541 ^ v542) & v544
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 8, 4))) = v545 ^ v541
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 12, 4))) = base.I32_rotl(v542^v545, int32(1))
						v553 = v491 + v519
						v555 = v491 + v498
						F_DesRawProcessBlock(m, v553, v555, l0)
						mBase = m.M
						F_DesRawProcessBlock(m, v555, v553, l0+int32(128))
						mBase = m.M
						F_DesRawProcessBlock(m, v553, v555, l0+int32(256))
						mBase = m.M
						v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 12, 4)))
						v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 8, 4)))
						v574 = base.I32_rotl(v572, int32(31))
						v577 = (v571 ^ v574) & v544
						v580 = base.I32_rotl(v577^v571, int32(23))
						v581 = v577 ^ v574
						v584 = (v580 ^ v581) & v537
						v587 = base.I32_rotl(v584^v580, int32(6))
						v588 = v584 ^ v581
						v591 = (v587 ^ v588) & v530
						v594 = base.I32_rotl(v591^v587, int32(18))
						v595 = v591 ^ v588
						v598 = (v594 ^ v595) & v523
						v600 = int32(20)
						v601 = base.I32_rotl(v598^v594, v600)
						v602 = v598 ^ v595
						v605 = (v601 ^ v602) & v516
						v606 = v605 ^ v601
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = int32(base.Ui32((base.I32_rotl(v606, int32(28))^base.I32_rotr(v606, v600))&v496)>>(uint(v498)%32)) ^ base.I32_rotr(v606, v519)
						v620 = v605 ^ v602
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(base.Ui32((v620^base.I32_rotr(v620, v490))&v496)>>(uint(v498)%32)) ^ base.I32_rotr(v620, v498)
						m.G0 = v491 + v490
						v635 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8))) = v635
						v637 = int32(8)
						v642 = v69 - int32(1)
						if v642 != 0 {
							v55 = v55 + v637
							v56 = v56 + v637
							v69 = v642
							continue
						} else {
							break
						}
						break
					}
					v657 = v31
				}
			}
		}
	}
	return v657
}
func F_wc_Des_CbcDecryptWithKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	v8 = m.G0
	v10 = v8 - int32(144)
	m.G0 = v10
	v12 = int32(-173)
	if l0 == int32(0) {
		v36 = v12
	} else {
		if l1 == int32(0) {
			v36 = v12
		} else {
			if l3 == int32(0) {
				v36 = v12
			} else {
				if v10 == int32(0) {
					if v10 == int32(0) {
					} else {
						v28 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v28
					}
				} else {
					if l4 == int32(0) {
						if v10 == int32(0) {
						} else {
							v28 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v28
						}
					} else {
						v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
						v28 = v25
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v28
					}
				}
				F_DesSetKey(m, l3, int32(1), v10+int32(16))
				mBase = m.M
				v35 = F_wc_Des_CbcDecrypt(m, v10, l0, l1, l2)
				mBase = m.M
				v36 = v35
			}
		}
	}
	m.G0 = v10 + int32(144)
	return v36
}
func F_wc_Des_SetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v10 int64
	_ = v10
	var v13 int64
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v79, v79__h uint64
	_, _ = v79, v79__h
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v127 int32
	_ = v127
	var v142 int32
	_ = v142
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v279 int32
	_ = v279
	var v284 int64
	_ = v284
	var v285 int64
	_ = v285
	var v288 int64
	_ = v288
	var v289 int64
	_ = v289
	var v292 int64
	_ = v292
	var v293 int64
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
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
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	if l0 == int32(0) {
		if l0 == int32(0) {
		} else {
			v13 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v13
		}
	} else {
		if l2 == int32(0) {
			if l0 == int32(0) {
			} else {
				v13 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v13
			}
		} else {
			v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			v13 = v10
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v13
		}
	}
	v17 = l0 + int32(16)
	v18 = int32(0)
	v29 = m.G0
	v31 = v29 - int32(128)
	v36 = v18
	for {
		v47 = int32(15941360)
		v50 = int32(0)
		v55, v55__h, v57, v57__h = base.Simd_p_fx46(m, v36, 0xffffffffffffffff, 0xffffffffffffffff, 0x700000007, 0x700000007)
		v58 = int32(3)
		v60 = int32(2)
		v68 = int32(1)
		v88, v88__h, v90, v90__h = base.Simd_p_fx47(m, v47+base.Simd_p_i32x4_extract_lane(v57, v57__h, v50)<<(uint(v60)%32), v47+base.Simd_p_i32x4_extract_lane(v57, v57__h, v68)<<(uint(v60)%32), v47+base.Simd_p_i32x4_extract_lane(v57, v57__h, v60)<<(uint(v60)%32), v47+base.Simd_p_i32x4_extract_lane(v57, v57__h, v58)<<(uint(v60)%32), v55, v55__h)
		v104, v104__h = base.Simd_p_v128_load8_splat(m, l1+base.Simd_p_i32x4_extract_lane(v90, v90__h, v50), v50)
		v107, v107__h = base.Simd_p_v128_load8_lane(m, l1+base.Simd_p_i32x4_extract_lane(v90, v90__h, v68), v50, v68, v104, v104__h)
		v110, v110__h = base.Simd_p_v128_load8_lane(m, l1+base.Simd_p_i32x4_extract_lane(v90, v90__h, v60), v50, v60, v107, v107__h)
		v113, v113__h = base.Simd_p_v128_load8_lane(m, l1+base.Simd_p_i32x4_extract_lane(v90, v90__h, v58), v50, v58, v110, v110__h)
		__sv1, __sv1__h = base.Simd_p_fx48(m, v88, v88__h, v113, v113__h, 0x0, 0x0, v90, v90__h, 0x101010101010101, 0x101010101010101)
		base.Simd_p_v128_store32_lane(m, v31+v36, v50, v50, __sv1, __sv1__h)
		v127 = v36 + int32(4)
		if v127 != int32(56) {
			v36 = v127
			continue
		} else {
			break
		}
		break
	}
	v142 = v18
	for {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 8))) = int64(0)
		v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(15941392))), 0, 1))))
		v154 = int32(0)
		for {
			v168 = v154 + v31
			v169 = int32(56)
			v171 = v154 + v152
			v172 = int32(28)
			if base.Ui32(v154) < base.Ui32(v172) {
				v178 = v172
			} else {
				v178 = v169
			}
			if base.Ui32(v171) < base.Ui32(v178) {
				v180 = v171
			} else {
				v180 = v171 - v172
			}
			v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v180)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v169)), 0, 1))) = uint8(v182)
			v187 = v171 + int32(1)
			if base.Ui32(v187) < base.Ui32(v178) {
				v191 = v187
			} else {
				v191 = v171 - int32(27)
			}
			v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v191)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(57))), 0, 1))) = uint8(v193)
			v196 = v154 + int32(2)
			if v196 != int32(56) {
				v154 = v196
				continue
			} else {
				break
			}
			break
		}
		v200 = int32(0)
		for {
			v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(15941408))), 0, 1))))
			v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(56)+v216-int32(1))), 0, 1))))
			if v220 != 0 {
				v221 = int32(255)
				v223 = int32(6)
				v224 = base.I32_div_u_s(v200&v221, v223)
				v225 = v31 + int32(112) + v224
				v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
				v232 = int32(2)
				v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v200-v224*v223)&v221<<(uint(v232)%32)+int32(15941360))), 0, 4)))
				v239 = v226 | int32(base.Ui32(v236)>>(uint(v232)%32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))) = uint8(v239)
			} else {
			}
			v244 = v200 + int32(1)
			if v244 != int32(48) {
				v200 = v244
				continue
			} else {
				break
			}
			break
		}
		v249 = v17 + v142<<(uint(int32(3))%32)
		v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 118, 1))))
		v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 114, 1))))
		v252 = int32(16)
		v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 1))))
		v255 = int32(24)
		v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 116, 1))))
		v259 = int32(8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = v250 | (v251<<(uint(v252)%32) | v254<<(uint(v255)%32) | v258<<(uint(v259)%32))
		v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 119, 1))))
		v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 115, 1))))
		v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 113, 1))))
		v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 117, 1))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4))) = v264 | (v265<<(uint(v252)%32) | v268<<(uint(v255)%32) | v272<<(uint(v259)%32))
		v279 = v142 + int32(1)
		if v279 != v252 {
			v142 = v279
			continue
		} else {
			break
		}
		break
	}
	if l3 == int32(1) {
		v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
		v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = v285
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8))) = v284
		v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
		v289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v289
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 8))) = v288
		v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8)))
		v293 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = v293
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 8))) = v292
		v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4)))
		v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4))) = v297
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = v296
		v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 100, 4)))
		v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 100, 4))) = v301
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = v300
		v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4)))
		v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4))) = v305
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v304
		v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 4)))
		v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 4))) = v309
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = v308
		v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4)))
		v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = v313
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v312
		v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4)))
		v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4))) = v317
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4))) = v316
		v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 4)))
		v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 4))) = v321
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4))) = v320
		v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 76, 4)))
		v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 76, 4))) = v325
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4))) = v324
		v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 64, 4)))
		v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 64, 4))) = v329
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4))) = v328
		v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4)))
		v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4))) = v333
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4))) = v332
	} else {
	}
	return int32(0)
}
func F_wc_DhCheckPrivKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	v8 = m.G0
	v10 = v8 - int32(4128)
	m.G0 = v10
	v12 = int32(-173)
	if l0 == int32(0) {
		v70 = v12
	} else {
		if l1 == int32(0) {
			v70 = v12
		} else {
			v20 = int32(0)
			v24 = F_sp_init_multi(m, v10+int32(2064), v10, v20, v20, v20, v20)
			mBase = m.M
			if v24 != 0 {
				v70 = int32(-110)
			} else {
				v28 = F_sp_read_unsigned_bin(m, v10+int32(2064), l1, l2)
				mBase = m.M
				if v28 != 0 {
					v65 = int32(-111)
				} else {
					v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
					if v30 == int32(0) {
						v39 = int32(0)
						v43 = F_sp_cmp_d(m, v10+int32(2064), v39)
						mBase = m.M
						if v43 == v39 {
							v65 = int32(-120)
						} else {
							v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
							if v47 == int32(0) {
								v65 = v39
							} else {
								v52 = F_sp_copy(m, l0+int32(4120), v10)
								mBase = m.M
								if v52 != 0 {
									v65 = int32(-110)
								} else {
									v55 = F_sp_sub_d(m, v10, int32(1), v10)
									mBase = m.M
									if v55 != 0 {
										v65 = int32(-114)
									} else {
										v61 = F_sp_cmp(m, v10+int32(2064), v10)
										mBase = m.M
										if v61 == int32(1) {
											v64 = int32(-263)
										} else {
											v64 = int32(0)
										}
										v65 = v64
									}
								}
							}
						}
					} else {
						v35 = F_sp_copy(m, l0+int32(4120), v10)
						mBase = m.M
						if v35 == int32(0) {
							v39 = int32(0)
							v43 = F_sp_cmp_d(m, v10+int32(2064), v39)
							mBase = m.M
							if v43 == v39 {
								v65 = int32(-120)
							} else {
								v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
								if v47 == int32(0) {
									v65 = v39
								} else {
									v52 = F_sp_copy(m, l0+int32(4120), v10)
									mBase = m.M
									if v52 != 0 {
										v65 = int32(-110)
									} else {
										v55 = F_sp_sub_d(m, v10, int32(1), v10)
										mBase = m.M
										if v55 != 0 {
											v65 = int32(-114)
										} else {
											v61 = F_sp_cmp(m, v10+int32(2064), v10)
											mBase = m.M
											if v61 == int32(1) {
												v64 = int32(-263)
											} else {
												v64 = int32(0)
											}
											v65 = v64
										}
									}
								}
							}
						} else {
							v65 = int32(-110)
						}
					}
				}
				F_sp_forcezero(m, v10+int32(2064))
				mBase = m.M
				F_sp_clear(m, v10)
				mBase = m.M
				v70 = v65
			}
		}
	}
	m.G0 = v10 + int32(4128)
	return v70
}
func F_wc_DhCheckPubKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v107 int32
	_ = v107
	var v117 int32
	_ = v117
	v9 = m.G0
	v11 = v9 - int32(6192)
	m.G0 = v11
	v13 = int32(-173)
	if l0 == int32(0) {
		v117 = v13
	} else {
		if l1 == int32(0) {
			v117 = v13
		} else {
			v23 = int32(0)
			v26 = F_sp_init_multi(m, v11+int32(4128), v11+int32(2064), v11, v23, v23, v23)
			mBase = m.M
			if v26 != 0 {
				v117 = int32(-110)
			} else {
				v29 = F_sp_read_unsigned_bin(m, v11+int32(4128), l1, l2)
				mBase = m.M
				v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
				if v36 != 0 {
					v39 = F_sp_copy(m, l0+int32(4120), v11)
					mBase = m.M
					if v39|v29 == int32(0) {
						v53 = F_sp_cmp_d(m, v11+int32(4128), int32(2))
						mBase = m.M
						if v53 == int32(-1) {
							v107 = int32(-120)
						} else {
							v59 = F_sp_copy(m, l0, v11+int32(2064))
							mBase = m.M
							if v59 != 0 {
								v107 = int32(-110)
							} else {
								v62 = v11 + int32(2064)
								v66 = F_sp_sub_d(m, v62, int32(2), v62)
								mBase = m.M
								if v66 != 0 {
									v107 = int32(-114)
								} else {
									v74 = F_sp_cmp(m, v11+int32(4128), v11+int32(2064))
									mBase = m.M
									if v74 == int32(1) {
										v77 = int32(-120)
									} else {
										v77 = int32(0)
									}
									v79 = v77
									if v79|int32(1) != 0 {
										v107 = v79
									} else {
										v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
										if v81 != 0 {
											v87 = F_sp_copy(m, l0, v11+int32(2064))
											mBase = m.M
											if v87 != 0 {
												v88 = int32(-110)
											} else {
												v88 = int32(0)
											}
											v107 = v88
										} else {
											v107 = int32(0)
										}
									}
								}
							}
						}
					} else {
						if v29 != 0 {
							v46 = int32(-111)
						} else {
							v46 = int32(0)
						}
						if v39 != 0 {
							v47 = int32(-110)
						} else {
							v47 = v46
						}
						v79 = v47
						if v79|int32(1) != 0 {
							v107 = v79
						} else {
							v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
							if v81 != 0 {
								v87 = F_sp_copy(m, l0, v11+int32(2064))
								mBase = m.M
								if v87 != 0 {
									v88 = int32(-110)
								} else {
									v88 = int32(0)
								}
								v107 = v88
							} else {
								v107 = int32(0)
							}
						}
					}
				} else {
					if v29 != 0 {
						v79 = int32(-111)
						if v79|int32(1) != 0 {
							v107 = v79
						} else {
							v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
							if v81 != 0 {
								v87 = F_sp_copy(m, l0, v11+int32(2064))
								mBase = m.M
								if v87 != 0 {
									v88 = int32(-110)
								} else {
									v88 = int32(0)
								}
								v107 = v88
							} else {
								v107 = int32(0)
							}
						}
					} else {
						v53 = F_sp_cmp_d(m, v11+int32(4128), int32(2))
						mBase = m.M
						if v53 == int32(-1) {
							v107 = int32(-120)
						} else {
							v59 = F_sp_copy(m, l0, v11+int32(2064))
							mBase = m.M
							if v59 != 0 {
								v107 = int32(-110)
							} else {
								v62 = v11 + int32(2064)
								v66 = F_sp_sub_d(m, v62, int32(2), v62)
								mBase = m.M
								if v66 != 0 {
									v107 = int32(-114)
								} else {
									v74 = F_sp_cmp(m, v11+int32(4128), v11+int32(2064))
									mBase = m.M
									if v74 == int32(1) {
										v77 = int32(-120)
									} else {
										v77 = int32(0)
									}
									v79 = v77
									if v79|int32(1) != 0 {
										v107 = v79
									} else {
										v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
										if v81 != 0 {
											v87 = F_sp_copy(m, l0, v11+int32(2064))
											mBase = m.M
											if v87 != 0 {
												v88 = int32(-110)
											} else {
												v88 = int32(0)
											}
											v107 = v88
										} else {
											v107 = int32(0)
										}
									}
								}
							}
						}
					}
				}
				F_sp_clear(m, v11+int32(4128))
				mBase = m.M
				F_sp_clear(m, v11+int32(2064))
				mBase = m.M
				F_sp_clear(m, v11)
				mBase = m.M
				v117 = v107
			}
		}
	}
	m.G0 = v11 + int32(6192)
	return v117
}
func F_wc_DhCheckPubValue(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	v5 = int32(0)
	v8 = int32(-98)
	if l3 == v5 {
		v106 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v106
L2:
	;
	v15 = v5
	goto L3
L3:
	;
	v18 = l2 + v15
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v19 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if l3 == v15 {
		v106 = v8
		goto L1
	} else {
		goto L9
	}
L5:
	;
	v23 = v15 + int32(1)
	if l3 != v23 {
		v15 = v23
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v106 = v8
	goto L1
L9:
	;
	if v15 == l3-int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v29 == int32(1) {
		v106 = v8
		goto L1
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	if v15 == l3-l1 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	goto L12
L14:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v86+v15)), 0, 1))))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v86)), 0, 1))))
	if base.Ui32(v96) < base.Ui32(v94) {
		goto L31
	} else {
		goto L32
	}
L15:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+l2+v15)), 0, 1))))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v36)), 0, 1))))
	if v76 == v78 {
		v106 = v8
		goto L1
	} else {
		goto L29
	}
L16:
	;
	if v36 != v62 {
		v86 = v62
		goto L14
	} else {
		goto L28
	}
L17:
	;
	v34 = int32(0)
	v36 = l1 - int32(1)
	if v36 == v34 {
		v62 = v34
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if base.Ui32(l1) < base.Ui32(l3-v15) {
		goto L25
	} else {
		goto L26
	}
L20:
	;
	v42 = v34
	goto L21
L21:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v18)), 0, 1))))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v42)), 0, 1))))
	if v47 != v49 {
		v62 = v42
		goto L16
	} else {
		goto L23
	}
L22:
	;
	v70 = v36
	goto L15
L23:
	;
	v52 = v42 + int32(1)
	if v36 != v52 {
		v42 = v52
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v58 = int32(-98)
	goto L27
L26:
	;
	v58 = int32(0)
	goto L27
L27:
	;
	v106 = v58
	goto L1
L28:
	;
	v70 = v62
	goto L15
L29:
	;
	if v78-int32(1) == v76 {
		v106 = v8
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v86 = v70
	goto L14
L31:
	;
	v98 = int32(-98)
	goto L33
L32:
	;
	v98 = int32(0)
	goto L33
L33:
	;
	return v98
}
func F_wc_DhParamsLoad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v31 int32
	_ = v31
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	v7 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(128)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v7
	base.MemoryFill(m, v11+int32(16), v7, int32(112))
	v20 = int32(-173)
	if l0 == v7 {
		v47 = v20
	} else {
		if l2 == int32(0) {
			v47 = v20
		} else {
			if l3 == int32(0) {
				v47 = v20
			} else {
				if l4 == int32(0) {
					v47 = v20
				} else {
					if l5 == int32(0) {
						v47 = v20
					} else {
						v31 = int32(5)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 1))) = uint8(v31)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = l2
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 1))) = uint8(v31)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = l5
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = l4
						v46 = F_GetASN_Items(m, int32(15938576), v11+int32(16), int32(4), int32(1), l0, v11+int32(12), l1)
						mBase = m.M
						v47 = v46
					}
				}
			}
		}
	}
	m.G0 = v11 + int32(128)
	return v47
}
func F_wc_EccKeyDerSize(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	v3 = int32(0)
	v4 = m.G0
	v5 = int32(16)
	v6 = v4 - v5
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v3
	v14 = F_wc_BuildEccKeyDer(m, l0, v3, v6+int32(12), l1, int32(1))
	mBase = m.M
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
	m.G0 = v6 + v5
	if v14 == int32(-202) {
		v21 = v15
	} else {
		v21 = v14
	}
	return v21
}
func F_wc_EncodeNameCanonical(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	v4 = l3
	v6 = l2 & int32(255)
	v8 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(112)
	m.G0 = v14
	v16 = int32(8951513)
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8951513, 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 14, 1))) = uint8(v17)
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8951513, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 2))) = uint16(v19)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v8
	v23 = int32(-173)
	if l0 == v8 {
		v78 = v23
		v79 = v8
	} else {
		if l1 == int32(0) {
			v78 = v23
			v79 = v8
		} else {
			v30 = int32(0)
			base.MemoryFill(m, v14+int32(32), v30, int32(80))
			v34 = F_strlen(m, l1)
			mBase = m.M
			base.Simd_p_fx379(m, v14)
			switch v4 - int32(18) {
			case 0:
				v60 = v6
				v61 = int32(10)
				v62 = int32(15940441)
			case 1:
				v60 = v6
				v61 = int32(10)
				v62 = int32(15940471)
			case 2:
				v60 = v6
				v61 = int32(10)
				v62 = int32(15940461)
			case 3, 4, 5, 6:
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 14, 1))) = uint8(v4)
				v60 = v6
				v61 = int32(3)
				v62 = v14 + int32(12)
			case 7:
				v60 = v6
				v61 = int32(10)
				v62 = int32(15940451)
			default:
				if v4 != int32(152) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 14, 1))) = uint8(v4)
					v60 = v6
					v61 = int32(3)
					v62 = v14 + int32(12)
				} else {
					v60 = int32(12)
					v61 = int32(9)
					v62 = int32(15940432)
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4))) = v34
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 100, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4))) = v61
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4))) = v62
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 29, 1))) = uint8(v60)
			v75 = F_SizeASN_Items(m, v14+int32(16), v14+int32(32), int32(4), v14+int32(8))
			mBase = m.M
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
			v78 = v75
			v79 = v76
		}
	}
	if base.Ui32(int32(128)) < base.Ui32(v79) {
		v84 = int32(-132)
	} else {
		v84 = v78
	}
	if v78 != 0 {
		v85 = v78
	} else {
		v85 = v84
	}
	if v85 == int32(0) {
		v88 = int32(16)
		v95 = F_SetASN_Items(m, v14+v88, v14+int32(32), int32(4), l0+v88)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v79
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v4
		v100 = v79
	} else {
		v100 = v85
	}
	m.G0 = v14 + int32(112)
	return v100
}
func F_wc_EncryptPKCS8Key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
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
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v335 int32
	_ = v335
	var v365 int32
	_ = v365
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v451 int32
	_ = v451
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v535 int32
	_ = v535
	var v542 int32
	_ = v542
	var v568 int32
	_ = v568
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v596 int32
	_ = v596
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v661 int32
	_ = v661
	var v668 int32
	_ = v668
	var v694 int32
	_ = v694
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v722 int32
	_ = v722
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v764 int32
	_ = v764
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v788 int32
	_ = v788
	var v795 int32
	_ = v795
	var v828 int32
	_ = v828
	var v834 int32
	_ = v834
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v842 int32
	_ = v842
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v912 int32
	_ = v912
	var v915 int32
	_ = v915
	var v948 int32
	_ = v948
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v969 int32
	_ = v969
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1003 int32
	_ = v1003
	var v1007 int32
	_ = v1007
	var v1008 int64
	_ = v1008
	var v1012 int32
	_ = v1012
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1074 int32
	_ = v1074
	var v1087 int32
	_ = v1087
	var v1091 int32
	_ = v1091
	var v1115 int32
	_ = v1115
	var v1117 int32
	_ = v1117
	var v1123 int32
	_ = v1123
	var v1126 int32
	_ = v1126
	var v1128 int32
	_ = v1128
	var v1145 int32
	_ = v1145
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1191 int32
	_ = v1191
	var v1201 int32
	_ = v1201
	var v1204 int32
	_ = v1204
	var v1234 int32
	_ = v1234
	var v1240 int32
	_ = v1240
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1245 int32
	_ = v1245
	var v1258 int32
	_ = v1258
	var v1285 int32
	_ = v1285
	var v1288 int32
	_ = v1288
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1312 int32
	_ = v1312
	var v1315 int32
	_ = v1315
	var v1317 int32
	_ = v1317
	var v1320 int32
	_ = v1320
	var v1321 int32
	_ = v1321
	var v1327 int32
	_ = v1327
	var v1331 int32
	_ = v1331
	var v1332, v1332__h uint64
	_, _ = v1332, v1332__h
	var v1334, v1334__h uint64
	_, _ = v1334, v1334__h
	var v1335 int32
	_ = v1335
	var v1337, v1337__h uint64
	_, _ = v1337, v1337__h
	var v1339, v1339__h uint64
	_, _ = v1339, v1339__h
	var v1349 int32
	_ = v1349
	var v1351 int32
	_ = v1351
	var v1356 int32
	_ = v1356
	var v1362 int32
	_ = v1362
	var v1369 int32
	_ = v1369
	var v1375 int32
	_ = v1375
	var v1382 int32
	_ = v1382
	var v1388 int32
	_ = v1388
	var v1391, v1391__h uint64
	_, _ = v1391, v1391__h
	var v1393, v1393__h uint64
	_, _ = v1393, v1393__h
	var v1405 int32
	_ = v1405
	var v1407 int32
	_ = v1407
	var v1418 int32
	_ = v1418
	var v1431 int32
	_ = v1431
	var v1433 int32
	_ = v1433
	var v1442 int32
	_ = v1442
	var v1446 int32
	_ = v1446
	var v1448 int32
	_ = v1448
	var v1453 int32
	_ = v1453
	var v1460 int32
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1464 int32
	_ = v1464
	var v1471 int32
	_ = v1471
	var v1474 int32
	_ = v1474
	var v1478 int32
	_ = v1478
	var v1480 int32
	_ = v1480
	var v1482 int32
	_ = v1482
	var v1489 int32
	_ = v1489
	var v1492 int32
	_ = v1492
	var v1495 int32
	_ = v1495
	var v1496 int32
	_ = v1496
	var v1498 int32
	_ = v1498
	var v1501 int32
	_ = v1501
	var v1505 int32
	_ = v1505
	var v1508 int32
	_ = v1508
	var v1509 int32
	_ = v1509
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1528 int32
	_ = v1528
	var v1541 int32
	_ = v1541
	var v1545 int32
	_ = v1545
	var v1569 int32
	_ = v1569
	var v1571 int32
	_ = v1571
	var v1577 int32
	_ = v1577
	var v1580 int32
	_ = v1580
	var v1582 int32
	_ = v1582
	var v1595 int32
	_ = v1595
	var v1640 int32
	_ = v1640
	v12 = l11
	v16 = int32(0)
	v38 = m.G0
	v40 = v38 - int32(128)
	m.G0 = v40
	v42 = int32(-173)
	if l0 == v16 {
		v1640 = v42
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v40 + int32(128)
	return v1640
L2:
	;
	if l3 == int32(0) {
		v1640 = v42
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l4 == int32(0) {
		v1640 = v42
		goto L1
	} else {
		goto L4
	}
L4:
	;
	switch l6 - int32(1) {
	case 0:
		goto L9
	default:
		v1640 = int32(-154)
		goto L1
	case 4:
		goto L8
	}
L5:
	;
	if v12 == int32(0) {
		v134 = int32(1)
		goto L31
	} else {
		goto L32
	}
L6:
	;
	v74 = int32(8)
	v76 = int32(0)
	v80 = base.B2i32(l9 == v76) | base.B2i32(l10 == v76)
	if v80 != 0 {
		goto L17
	} else {
		goto L18
	}
L7:
	;
	v65 = int32(8)
	v67 = int32(0)
	v71 = base.B2i32(l9 == v67) | base.B2i32(l10 == v67)
	if v71 != 0 {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	v57 = int32(5)
	v58 = int32(-133)
	switch l7 - int32(3) {
	case 0:
		v63 = v16
		v64 = v57
		goto L7
	default:
		v1640 = v58
		goto L1
	case 7:
		goto L13
	case 10:
		goto L6
	}
L9:
	;
	v52 = int32(3)
	if l7 == v52 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v63 = v52
	v64 = int32(12)
	goto L7
L11:
	;
	goto L12
L12:
	;
	v1640 = int32(-133)
	goto L1
L13:
	;
	v63 = int32(2)
	v64 = v57
	goto L7
L14:
	;
	v72 = v65
	goto L16
L15:
	;
	v72 = l10
	goto L16
L16:
	;
	v112 = v72
	v113 = v63
	v114 = v65
	v115 = v16
	v116 = v16
	v117 = v64
	v118 = v71
	v119 = int32(0)
	goto L5
L17:
	;
	v81 = v74
	goto L19
L18:
	;
	v81 = l10
	goto L19
L19:
	;
	v83 = int32(1)
	v84 = int32(6)
	if l8 <= int32(2142468815) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v112 = v81
	v113 = v106
	v114 = int32(16)
	v115 = v107
	v116 = v83
	v117 = v84
	v118 = v80
	v119 = int32(9)
	goto L5
L21:
	;
	if l8 != int32(2097410348) {
		v1640 = v58
		goto L1
	} else {
		goto L30
	}
L22:
	;
	if l8 != int32(21728221) {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	if l8 != int32(2142468816) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v112 = v81
	v113 = int32(3)
	v114 = v74
	v115 = int32(15938076)
	v116 = v83
	v117 = v84
	v118 = v80
	v119 = int32(8)
	goto L5
L26:
	;
	if l8 != int32(2142468856) {
		v1640 = v58
		goto L1
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v106 = int32(4)
	v107 = int32(15938035)
	goto L20
L29:
	;
	v106 = int32(5)
	v107 = int32(15938017)
	goto L20
L30:
	;
	v112 = v81
	v113 = int32(2)
	v114 = v74
	v115 = int32(15938071)
	v116 = v83
	v117 = v84
	v118 = v80
	v119 = int32(5)
	goto L5
L31:
	;
	v135 = int32(3)
	if int32(base.Ui32(v12)>>(uint(v134<<(uint(v135)%32)-int32(1))%32)) != 0 {
		goto L38
	} else {
		goto L39
	}
L32:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v12) {
		v134 = int32(4)
		goto L31
	} else {
		goto L33
	}
L33:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v12) {
		v134 = int32(3)
		goto L31
	} else {
		goto L34
	}
L34:
	;
	if base.Ui32(v12) < base.Ui32(int32(256)) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v133 = int32(1)
	goto L37
L36:
	;
	v133 = int32(2)
	goto L37
L37:
	;
	v134 = v133
	goto L31
L38:
	;
	v142 = v135
	goto L40
L39:
	;
	v142 = int32(2)
	goto L40
L40:
	;
	v146 = v112 + (v134 + v142) + int32(2)
	if v116 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v214 = v114 - int32(1)
	v217 = (v114 - v214&l1) & v214
	v218 = v217 + l1
	if base.Ui32(int32(128)) <= base.Ui32(v218) {
		goto L61
	} else {
		goto L62
	}
L42:
	;
	if base.Ui32(v113) <= base.Ui32(int32(3)) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	if l12 <= int32(0) {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113<<(uint(int32(2))%32)+int32(18534848))), 0, 4)))
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(15941004))), 0, 1))))
	v159 = v158
	v160 = v155
	goto L47
L46:
	;
	v159 = v16
	v160 = v16
	goto L47
L47:
	;
	v203 = v146
	v206 = v159
	v207 = v16
	v208 = v16
	v209 = v16
	v210 = v160
	v211 = v16
	v212 = v146 + v159 + int32(4)
	goto L41
L48:
	;
	v188 = F_wc_RNG_GenerateBlock(m, l13, v40, v114)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L55
	} else {
		goto L56
	}
L49:
	;
	v183 = v146
	v185 = v16
	v186 = v16
	goto L48
L50:
	;
	goto L51
L51:
	;
	v169 = base.I32_rotl(l12-int32(206212061), int32(8))
	if base.Ui32(v169) <= base.Ui32(int32(3)) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169<<(uint(int32(2))%32)+int32(18534864))), 0, 4)))
	v178 = int32(8)
	v179 = v176
	goto L54
L53:
	;
	v178 = v16
	v179 = v16
	goto L54
L54:
	;
	v183 = v146 + v178 + int32(4)
	v185 = v178
	v186 = v179
	goto L48
L55:
	;
	return int32(0)
L56:
	;
	if v188 != 0 {
		v1640 = v188
		goto L1
	} else {
		goto L57
	}
L57:
	;
	v199 = v114 + v119 + int32(4)
	v203 = v183
	v206 = int32(9)
	v207 = v185
	v208 = v183 + int32(13)
	v209 = v186
	v210 = int32(15938253)
	v211 = v199
	v212 = v199 + v183 + int32(30)
	goto L41
L58:
	;
	v365 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v365)
	if base.Ui32(v335) <= base.Ui32(int32(127)) {
		goto L91
	} else {
		goto L92
	}
L59:
	;
	v287 = v274
	v291 = l2 + int32(2)
	goto L87
L60:
	;
	if base.Ui32(v253) < base.Ui32(int32(128)) {
		v269 = int32(2)
		goto L80
	} else {
		goto L81
	}
L61:
	;
	if base.Ui32(v218) <= base.Ui32(int32(16777215)) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	v252 = v218 + v212 + int32(4)
	if l2 != 0 {
		v335 = v252
		goto L58
	} else {
		goto L79
	}
L64:
	;
	v223 = int32(3)
	if base.Ui32(v218) < base.Ui32(int32(256)) {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L66
L66:
	;
	v248 = v218 + v212 + int32(8)
	if l2 != 0 {
		v273 = v248
		v274 = int32(4)
		goto L59
	} else {
		goto L78
	}
L67:
	;
	v230 = int32(2)
	goto L69
L68:
	;
	v230 = v223
	goto L69
L69:
	;
	if base.Ui32(int32(65536)) <= base.Ui32(v218) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v233 = int32(4)
	goto L72
L71:
	;
	v233 = v230
	goto L72
L72:
	;
	v236 = v218 + v212 + v233 + int32(3)
	if l2 == int32(0) {
		v253 = v236
		goto L60
	} else {
		goto L73
	}
L73:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v218) {
		v273 = v236
		v274 = v223
		goto L59
	} else {
		goto L74
	}
L74:
	;
	if base.Ui32(v218) < base.Ui32(int32(256)) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v245 = int32(1)
	goto L77
L76:
	;
	v245 = int32(2)
	goto L77
L77:
	;
	v273 = v236
	v274 = v245
	goto L59
L78:
	;
	v253 = v248
	goto L60
L79:
	;
	v253 = v252
	goto L60
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v269 + v253
	v1640 = int32(-202)
	goto L1
L81:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v253) {
		v269 = int32(6)
		goto L80
	} else {
		goto L82
	}
L82:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v253) {
		v269 = int32(5)
		goto L80
	} else {
		goto L83
	}
L83:
	;
	if base.Ui32(v253) < base.Ui32(int32(256)) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v268 = int32(3)
	goto L86
L85:
	;
	v268 = int32(4)
	goto L86
L86:
	;
	v269 = v268
	goto L80
L87:
	;
	v314 = int32(255)
	v320 = int32(base.Ui32(v218) >> (uint(v287&v314<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 1))) = uint8(v320)
	v322 = int32(1)
	v325 = v287 - v322
	if v325&v314 != 0 {
		v287 = v325
		v291 = v291 + v322
		goto L87
	} else {
		goto L89
	}
L88:
	;
	v335 = v273
	goto L58
L89:
	;
	goto L88
L90:
	;
	v479 = v451 + int32(1)
	v482 = v479 + (l2 + (v335 - v218))
	if l1 != 0 {
		goto L103
	} else {
		goto L104
	}
L91:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v335)
	v451 = int32(1)
	goto L90
L92:
	;
	goto L93
L93:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v335) {
		v382 = int32(4)
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v384 = v382 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v384)
	v397 = int32(1)
	v401 = v382
	goto L100
L95:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v335) {
		v382 = int32(3)
		goto L94
	} else {
		goto L96
	}
L96:
	;
	if base.Ui32(v335) < base.Ui32(int32(256)) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v381 = int32(1)
	goto L99
L98:
	;
	v381 = int32(2)
	goto L99
L99:
	;
	v382 = v381
	goto L94
L100:
	;
	v425 = int32(1)
	v427 = int32(255)
	v433 = int32(base.Ui32(v335) >> (uint(v401&v427<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v397+v425)), 0, 1))) = uint8(v433)
	v436 = v397 + v425
	v438 = v401 - v425
	if v438&v427 != 0 {
		v397 = v436
		v401 = v438
		goto L100
	} else {
		goto L102
	}
L101:
	;
	v451 = v436
	goto L90
L102:
	;
	goto L101
L103:
	;
	base.MemoryCopy(m, v482, l0, l1)
	goto L105
L104:
	;
	goto L105
L105:
	;
	if v217 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	if v118 != 0 {
		goto L111
	} else {
		goto L112
	}
L107:
	;
	v490 = l1
	goto L106
L108:
	;
	goto L109
L109:
	;
	if v217 == int32(0) {
		v490 = v218
		goto L106
	} else {
		goto L110
	}
L110:
	;
	base.MemoryFill(m, l1+v482, v217, v217)
	v490 = v218
	goto L106
L111:
	;
	v493 = F_wc_RNG_GenerateBlock(m, l13, v40-int32(-64), v112)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L55
	} else {
		goto L114
	}
L112:
	;
	v497 = l9
	goto L113
L113:
	;
	v500 = F_wc_CryptKey(m, l4, l5, v497, v112, v12, v113, v482, v490, v117, v40, int32(1), l12)
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L55
	} else {
		goto L116
	}
L114:
	;
	if v493 != 0 {
		v1640 = v493
		goto L1
	} else {
		goto L115
	}
L115:
	;
	v497 = v40 - int32(-64)
	goto L113
L116:
	;
	if v500 != 0 {
		v1640 = v500
		goto L1
	} else {
		goto L117
	}
L117:
	;
	v502 = l2 + v479
	v503 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 1))) = uint8(v503)
	if v116 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	v1054 = l2 + v1053
	v1055 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 0, 1))) = uint8(v1055)
	if base.Ui32(v203) <= base.Ui32(int32(127)) {
		goto L181
	} else {
		goto L182
	}
L119:
	;
	if base.Ui32(v212) <= base.Ui32(int32(127)) {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	goto L121
L121:
	;
	if base.Ui32(v212) <= base.Ui32(int32(127)) {
		goto L139
	} else {
		goto L140
	}
L122:
	;
	v619 = v451 + v596
	v620 = v619 + l2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620+int32(3))), 0, 1))) = uint8(v206)
	v626 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620+int32(2))), 0, 1))) = uint8(v626)
	v629 = v619 + int32(4)
	if v206 != 0 {
		goto L135
	} else {
		goto L136
	}
L123:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 1))) = uint8(v212)
	v596 = int32(1)
	goto L122
L124:
	;
	goto L125
L125:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v212) {
		v522 = int32(4)
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v524 = v522 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 1))) = uint8(v524)
	v535 = v522
	v542 = int32(1)
	goto L132
L127:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v212) {
		v522 = int32(3)
		goto L126
	} else {
		goto L128
	}
L128:
	;
	if base.Ui32(v212) < base.Ui32(int32(256)) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v521 = int32(1)
	goto L131
L130:
	;
	v521 = int32(2)
	goto L131
L131:
	;
	v522 = v521
	goto L126
L132:
	;
	v568 = int32(255)
	v574 = int32(base.Ui32(v212) >> (uint(v535&v568<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v451+v542+int32(2))), 0, 1))) = uint8(v574)
	v576 = int32(1)
	v577 = v542 + v576
	v579 = v535 - v576
	if v579&v568 != 0 {
		v535 = v579
		v542 = v577
		goto L132
	} else {
		goto L134
	}
L133:
	;
	v596 = v577
	goto L122
L134:
	;
	goto L133
L135:
	;
	base.MemoryCopy(m, l2+v629, v210, v206)
	goto L137
L136:
	;
	goto L137
L137:
	;
	v1053 = v629 + v206
	goto L118
L138:
	;
	v745 = v451 + v722
	v746 = v745 + l2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746+int32(3))), 0, 1))) = uint8(v206)
	v752 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746+int32(2))), 0, 1))) = uint8(v752)
	v755 = v745 + int32(4)
	if v206 != 0 {
		goto L151
	} else {
		goto L152
	}
L139:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 1))) = uint8(v212)
	v722 = int32(1)
	goto L138
L140:
	;
	goto L141
L141:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v212) {
		v648 = int32(4)
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v650 = v648 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 1))) = uint8(v650)
	v661 = v648
	v668 = int32(1)
	goto L148
L143:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v212) {
		v648 = int32(3)
		goto L142
	} else {
		goto L144
	}
L144:
	;
	if base.Ui32(v212) < base.Ui32(int32(256)) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v647 = int32(1)
	goto L147
L146:
	;
	v647 = int32(2)
	goto L147
L147:
	;
	v648 = v647
	goto L142
L148:
	;
	v694 = int32(255)
	v700 = int32(base.Ui32(v212) >> (uint(v661&v694<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v451+v668+int32(2))), 0, 1))) = uint8(v700)
	v702 = int32(1)
	v703 = v668 + v702
	v705 = v661 - v702
	if v705&v694 != 0 {
		v661 = v705
		v668 = v703
		goto L148
	} else {
		goto L150
	}
L149:
	;
	v722 = v703
	goto L138
L150:
	;
	goto L149
L151:
	;
	base.MemoryCopy(m, l2+v755, v210, v206)
	goto L153
L152:
	;
	goto L153
L153:
	;
	v758 = v755 + v206
	v759 = l2 + v758
	v760 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 1))) = uint8(v760)
	v764 = v208 + v211 + int32(4)
	if base.Ui32(v764) <= base.Ui32(int32(127)) {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	v879 = int32(1)
	v882 = v842 + v758 + v879
	v883 = l2 + v882
	v884 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 0, 1))) = uint8(v884)
	if base.Ui32(v208) <= base.Ui32(int32(127)) {
		goto L168
	} else {
		goto L169
	}
L155:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 1, 1))) = uint8(v764)
	v842 = int32(1)
	goto L154
L156:
	;
	goto L157
L157:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v764) {
		v780 = int32(4)
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v782 = v780 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 1, 1))) = uint8(v782)
	v788 = int32(1)
	v795 = v780
	goto L164
L159:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v764) {
		v780 = int32(3)
		goto L158
	} else {
		goto L160
	}
L160:
	;
	if base.Ui32(v764) < base.Ui32(int32(256)) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v779 = int32(1)
	goto L163
L162:
	;
	v779 = int32(2)
	goto L163
L163:
	;
	v780 = v779
	goto L158
L164:
	;
	v828 = int32(255)
	v834 = int32(base.Ui32(v764) >> (uint(v795&v828<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788+(l2+(v451+v206+v722))+int32(5))), 0, 1))) = uint8(v834)
	v836 = int32(1)
	v837 = v788 + v836
	v839 = v795 - v836
	if v839&v828 != 0 {
		v788 = v837
		v795 = v839
		goto L164
	} else {
		goto L166
	}
L165:
	;
	v842 = v837
	goto L154
L166:
	;
	goto L165
L167:
	;
	v999 = v882 + v969
	v1000 = v999 + l2
	v1003 = int32(2310)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000+int32(1))), 0, 2))) = uint16(v1003)
	v1007 = int32(15938216)
	v1008 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15938216, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000+int32(3))), 0, 8))) = v1008
	v1012 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15938216, 8, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000+int32(11))), 0, 1))) = uint8(v1012)
	v1053 = v999 + int32(12)
	goto L118
L168:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 1, 1))) = uint8(v208)
	v969 = v879
	goto L167
L169:
	;
	goto L170
L170:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v208) {
		v900 = int32(4)
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v902 = v900 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 1, 1))) = uint8(v902)
	v912 = v900
	v915 = v879
	goto L177
L172:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v208) {
		v900 = int32(3)
		goto L171
	} else {
		goto L173
	}
L173:
	;
	if base.Ui32(v208) < base.Ui32(int32(256)) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v899 = int32(1)
	goto L176
L175:
	;
	v899 = int32(2)
	goto L176
L176:
	;
	v900 = v899
	goto L171
L177:
	;
	v948 = int32(255)
	v954 = int32(base.Ui32(v208) >> (uint(v912&v948<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915+(l2+(v451+v206+v842+v722))+int32(6))), 0, 1))) = uint8(v954)
	v956 = int32(1)
	v957 = v915 + v956
	v959 = v912 - v956
	if v959&v948 != 0 {
		v912 = v959
		v915 = v957
		goto L177
	} else {
		goto L179
	}
L178:
	;
	v969 = v957
	goto L167
L179:
	;
	goto L178
L180:
	;
	v1168 = int32(1)
	v1169 = int32(4)
	v1170 = v1053 + v1145
	v1172 = v1170 + v1168
	v1173 = l2 + v1172
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 0, 1))) = uint8(v1169)
	if base.Ui32(v112) <= base.Ui32(int32(127)) {
		goto L194
	} else {
		goto L195
	}
L181:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 1, 1))) = uint8(v203)
	v1145 = int32(1)
	goto L180
L182:
	;
	goto L183
L183:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v203) {
		v1072 = int32(4)
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v1074 = v1072 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 1, 1))) = uint8(v1074)
	v1087 = v1072
	v1091 = int32(1)
	goto L190
L185:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v203) {
		v1072 = int32(3)
		goto L184
	} else {
		goto L186
	}
L186:
	;
	if base.Ui32(v203) < base.Ui32(int32(256)) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v1071 = int32(1)
	goto L189
L188:
	;
	v1071 = int32(2)
	goto L189
L189:
	;
	v1072 = v1071
	goto L184
L190:
	;
	v1115 = int32(1)
	v1117 = int32(255)
	v1123 = int32(base.Ui32(v203) >> (uint(v1087&v1117<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054+v1091+v1115)), 0, 1))) = uint8(v1123)
	v1126 = v1091 + v1115
	v1128 = v1087 - v1115
	if v1128&v1117 != 0 {
		v1087 = v1128
		v1091 = v1126
		goto L190
	} else {
		goto L192
	}
L191:
	;
	v1145 = v1126
	goto L180
L192:
	;
	goto L191
L193:
	;
	v1285 = int32(1)
	v1288 = v1172 + v1258 + v1285
	if v112 != 0 {
		goto L206
	} else {
		goto L207
	}
L194:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 1, 1))) = uint8(v112)
	v1258 = v1168
	goto L193
L195:
	;
	goto L196
L196:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v112) {
		v1189 = v1169
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v1191 = v1189 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 1, 1))) = uint8(v1191)
	v1201 = v1189
	v1204 = v1168
	goto L203
L198:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v112) {
		v1189 = int32(3)
		goto L197
	} else {
		goto L199
	}
L199:
	;
	if base.Ui32(v112) < base.Ui32(int32(256)) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v1188 = int32(1)
	goto L202
L201:
	;
	v1188 = int32(2)
	goto L202
L202:
	;
	v1189 = v1188
	goto L197
L203:
	;
	v1234 = int32(255)
	v1240 = int32(base.Ui32(v112) >> (uint(v1201&v1234<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1204+(l2+v1170)+int32(2))), 0, 1))) = uint8(v1240)
	v1242 = int32(1)
	v1243 = v1204 + v1242
	v1245 = v1201 - v1242
	if v1245&v1234 != 0 {
		v1201 = v1245
		v1204 = v1243
		goto L203
	} else {
		goto L205
	}
L204:
	;
	v1258 = v1243
	goto L193
L205:
	;
	goto L204
L206:
	;
	base.MemoryCopy(m, l2+v1288, v497, v112)
	goto L208
L207:
	;
	goto L208
L208:
	;
	v1291 = v1288 + v112
	v1292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v12 == int32(0) {
		v1306 = v1285
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v1312 = int32(base.Ui32(v12) >> (uint(v1306<<(uint(int32(3))%32)-int32(1)) % 32))
	v1315 = v1306 + base.B2i32(v1312 != int32(0))
	v1317 = v1291 + int32(2)
	if base.Ui32(v1292) < base.Ui32(v1315+v1317) {
		goto L221
	} else {
		goto L222
	}
L210:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v12) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v1306 = int32(4)
	goto L209
L212:
	;
	goto L213
L213:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v12) {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v1306 = int32(3)
	goto L209
L215:
	;
	goto L216
L216:
	;
	if base.Ui32(v12) < base.Ui32(int32(256)) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v1305 = int32(1)
	goto L219
L218:
	;
	v1305 = int32(2)
	goto L219
L219:
	;
	v1306 = v1305
	goto L209
L220:
	;
	v1453 = int32(0)
	if base.B2i32(v116 == v1453)|base.B2i32(l12 <= v1453) == v1453 {
		goto L251
	} else {
		goto L252
	}
L221:
	;
	v1446 = v1291
	v1448 = int32(-132)
	goto L220
L222:
	;
	goto L223
L223:
	;
	v1320 = v1291 + l2
	v1321 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1320)), 0, 1))) = uint8(v1321)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1320+int32(1))), 0, 1))) = uint8(v1315)
	if v1312 != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v1327 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1317)), 0, 1))) = uint8(v1327)
	v1331 = v1291 + int32(3)
	goto L226
L225:
	;
	v1331 = v1317
	goto L226
L226:
	;
	v1335 = int32(1)
	v1332, v1332__h, v1334, v1334__h, v1337, v1337__h, v1339, v1339__h = base.Simd_p_fx57(m, v1306, v1306-v1335, 0xfffffffeffffffff, 0xfffffffcfffffffd, 0x100000000, 0x300000002)
	if base.Simd_p_i32x4_extract_lane(v1339, v1339__h, int32(0))&v1335 != 0 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v1349 = int32(base.Ui32(v12) >> (uint(base.Simd_p_i32x4_extract_lane(v1334, v1334__h, int32(0))<<(uint(int32(3))%32)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1331)), 0, 1))) = uint8(v1349)
	goto L229
L228:
	;
	goto L229
L229:
	;
	v1351 = int32(1)
	if base.Simd_p_i32x4_extract_lane(v1339, v1339__h, v1351)&v1351 != 0 {
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v1356 = int32(1)
	v1362 = int32(base.Ui32(v12) >> (uint(base.Simd_p_i32x4_extract_lane(v1334, v1334__h, v1356)<<(uint(int32(3))%32)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1331+v1356)), 0, 1))) = uint8(v1362)
	goto L232
L231:
	;
	goto L232
L232:
	;
	if base.Simd_p_i32x4_extract_lane(v1339, v1339__h, int32(2))&int32(1) != 0 {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v1369 = int32(2)
	v1375 = int32(base.Ui32(v12) >> (uint(base.Simd_p_i32x4_extract_lane(v1334, v1334__h, v1369)<<(uint(int32(3))%32)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1331+v1369)), 0, 1))) = uint8(v1375)
	goto L235
L234:
	;
	goto L235
L235:
	;
	if base.Simd_p_i32x4_extract_lane(v1339, v1339__h, int32(3))&int32(1) != 0 {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	v1382 = int32(3)
	v1388 = int32(base.Ui32(v12) >> (uint(base.Simd_p_i32x4_extract_lane(v1334, v1334__h, v1382)<<(uint(v1382)%32)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1331+v1382)), 0, 1))) = uint8(v1388)
	goto L238
L237:
	;
	goto L238
L238:
	;
	v1391, v1391__h = base.Simd_p_i32x4_add(v1332, v1332__h, 0xfffffffafffffffb, 0xfffffff9)
	v1393, v1393__h = base.Simd_p_i32x4_ge_u(v1337, v1337__h, 0x500000004, 0x700000006)
	if base.Simd_p_i32x4_extract_lane(v1393, v1393__h, int32(0))&int32(1) != 0 {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	v1405 = int32(base.Ui32(v12) >> (uint(base.Simd_p_i32x4_extract_lane(v1391, v1391__h, int32(0))<<(uint(int32(3))%32)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1331+int32(4))), 0, 1))) = uint8(v1405)
	goto L241
L240:
	;
	goto L241
L241:
	;
	v1407 = int32(1)
	if base.Simd_p_i32x4_extract_lane(v1393, v1393__h, v1407)&v1407 != 0 {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v1418 = int32(base.Ui32(v12) >> (uint(base.Simd_p_i32x4_extract_lane(v1391, v1391__h, int32(1))<<(uint(int32(3))%32)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1331+int32(5))), 0, 1))) = uint8(v1418)
	goto L244
L243:
	;
	goto L244
L244:
	;
	if base.Simd_p_i32x4_extract_lane(v1393, v1393__h, int32(2))&int32(1) != 0 {
		goto L245
	} else {
		goto L246
	}
L245:
	;
	v1431 = int32(base.Ui32(v12) >> (uint(base.Simd_p_i32x4_extract_lane(v1391, v1391__h, int32(2))<<(uint(int32(3))%32)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1331+int32(6))), 0, 1))) = uint8(v1431)
	goto L247
L246:
	;
	goto L247
L247:
	;
	v1433 = v1306 + v1331
	if base.Simd_p_i32x4_extract_lane(v1393, v1393__h, int32(3))&int32(1) != 0 {
		goto L248
	} else {
		goto L249
	}
L248:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1331+int32(7))), 0, 1))) = uint8(v12)
	goto L250
L249:
	;
	goto L250
L250:
	;
	v1442 = v1433 - v1291
	v1446 = v1433
	v1448 = v1442 & (v1442 >> (uint(int32(31)) % 32))
	goto L220
L251:
	;
	v1460 = l2 + v1446
	v1461 = int32(2)
	v1462 = v207 + v1461
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1460)), 1, 1))) = uint8(v1462)
	v1464 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1460)), 0, 1))) = uint8(v1464)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1460+int32(3))), 0, 1))) = uint8(v207)
	v1471 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1460+v1461)), 0, 1))) = uint8(v1471)
	v1474 = v1446 + int32(4)
	if v207 != 0 {
		goto L254
	} else {
		goto L255
	}
L252:
	;
	v1478 = v1446
	goto L253
L253:
	;
	if v1448 != 0 {
		v1640 = v1448
		goto L1
	} else {
		goto L257
	}
L254:
	;
	base.MemoryCopy(m, l2+v1474, v209, v207)
	goto L256
L255:
	;
	goto L256
L256:
	;
	v1478 = v1474 + v207
	goto L253
L257:
	;
	if v116 != 0 {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	v1480 = l2 + v1478
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480)), 1, 1))) = uint8(v211)
	v1482 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480)), 0, 1))) = uint8(v1482)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480+int32(3))), 0, 1))) = uint8(v119)
	v1489 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480+int32(2))), 0, 1))) = uint8(v1489)
	v1492 = v1478 + int32(4)
	if v119 != 0 {
		goto L261
	} else {
		goto L262
	}
L259:
	;
	v1505 = v1478
	goto L260
L260:
	;
	v1508 = int32(4)
	v1509 = l2 + v1505
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1509)), 0, 1))) = uint8(v1508)
	if base.Ui32(v490) <= base.Ui32(int32(127)) {
		goto L268
	} else {
		goto L269
	}
L261:
	;
	base.MemoryCopy(m, l2+v1492, v115, v119)
	goto L263
L262:
	;
	goto L263
L263:
	;
	v1495 = v1492 + v119
	v1496 = l2 + v1495
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1496)), 1, 1))) = uint8(v114)
	v1498 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1496)), 0, 1))) = uint8(v1498)
	v1501 = v1495 + int32(2)
	if v114 != 0 {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	base.MemoryCopy(m, l2+v1501, v40, v114)
	goto L266
L265:
	;
	goto L266
L266:
	;
	v1505 = v1501 + v114
	goto L260
L267:
	;
	v1640 = v490 + v1505 + v1595 + int32(1)
	goto L1
L268:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1509)), 1, 1))) = uint8(v490)
	v1595 = int32(1)
	goto L267
L269:
	;
	goto L270
L270:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v490) {
		v1526 = v1508
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1528 = v1526 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1509)), 1, 1))) = uint8(v1528)
	v1541 = int32(1)
	v1545 = v1526
	goto L277
L272:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v490) {
		v1526 = int32(3)
		goto L271
	} else {
		goto L273
	}
L273:
	;
	if base.Ui32(v490) < base.Ui32(int32(256)) {
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v1525 = int32(1)
	goto L276
L275:
	;
	v1525 = int32(2)
	goto L276
L276:
	;
	v1526 = v1525
	goto L271
L277:
	;
	v1569 = int32(1)
	v1571 = int32(255)
	v1577 = int32(base.Ui32(v490) >> (uint(v1545&v1571<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1509+v1541+v1569)), 0, 1))) = uint8(v1577)
	v1580 = v1541 + v1569
	v1582 = v1545 - v1569
	if v1582&v1571 != 0 {
		v1541 = v1580
		v1545 = v1582
		goto L277
	} else {
		goto L279
	}
L278:
	;
	v1595 = v1580
	goto L267
L279:
	;
	goto L278
}
func F_wc_FreeDecodedCert(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	F_FreeDecodedCert(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F_wc_HashFree(m *base.Module, l0 int32, l1 int32) int32 {
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v176 int32
	_ = v176
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	if l0 == int32(0) {
		v215 = int32(-173)
		return v215
	} else {
		switch l1 - int32(1) {
		case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
			v215 = int32(-232)
			return v215
		case 2:
			return int32(0)
		case 3:
			return int32(0)
		case 4:
			if l0 != 0 {
				v16 = base.AtomicFence(m)
				v18 = l0 & int32(3)
				if v18 == int32(0) {
					base.MemoryFill(m, l0, int32(0), int32(112))
				} else {
					v25 = int32(4) - v18
					if v25 != 0 {
						base.MemoryFill(m, l0, int32(0), v25)
					} else {
					}
					v28 = l0 + v25
					v29 = int32(0)
					base.MemoryFill(m, v28, v29, int32(108))
					if v18 == v29 {
					} else {
						if v18 == int32(0) {
						} else {
							base.MemoryFill(m, v28+int32(108), int32(0), v18)
						}
					}
				}
				v42 = base.AtomicFence(m)
			} else {
			}
			return int32(0)
		case 5:
			if l0 != 0 {
				v50 = base.AtomicFence(m)
				v52 = l0 & int32(3)
				if v52 == int32(0) {
					base.MemoryFill(m, l0, int32(0), int32(112))
				} else {
					v59 = int32(4) - v52
					if v59 != 0 {
						base.MemoryFill(m, l0, int32(0), v59)
					} else {
					}
					v62 = l0 + v59
					v63 = int32(0)
					base.MemoryFill(m, v62, v63, int32(108))
					if v52 == v63 {
					} else {
						if v52 == int32(0) {
						} else {
							base.MemoryFill(m, v62+int32(108), int32(0), v52)
						}
					}
				}
				v76 = base.AtomicFence(m)
			} else {
			}
			return int32(0)
		case 6:
			if l0 != 0 {
				v84 = base.AtomicFence(m)
				v86 = l0 & int32(3)
				if v86 == int32(0) {
					base.MemoryFill(m, l0, int32(0), int32(224))
				} else {
					v93 = int32(4) - v86
					if v93 != 0 {
						base.MemoryFill(m, l0, int32(0), v93)
					} else {
					}
					v96 = l0 + v93
					v97 = int32(0)
					base.MemoryFill(m, v96, v97, int32(220))
					if v86 == v97 {
					} else {
						if v86 == int32(0) {
						} else {
							base.MemoryFill(m, v96+int32(220), int32(0), v86)
						}
					}
				}
				v110 = base.AtomicFence(m)
			} else {
			}
			return int32(0)
		case 7:
			if l0 != 0 {
				v118 = base.AtomicFence(m)
				v120 = l0 & int32(3)
				if v120 == int32(0) {
					base.MemoryFill(m, l0, int32(0), int32(224))
				} else {
					v127 = int32(4) - v120
					if v127 != 0 {
						base.MemoryFill(m, l0, int32(0), v127)
					} else {
					}
					v130 = l0 + v127
					v131 = int32(0)
					base.MemoryFill(m, v130, v131, int32(220))
					if v120 == v131 {
					} else {
						if v120 == int32(0) {
						} else {
							base.MemoryFill(m, v130+int32(220), int32(0), v120)
						}
					}
				}
				v144 = base.AtomicFence(m)
			} else {
			}
			return int32(0)
		case 15:
			if l0 != 0 {
				v152 = base.AtomicFence(m)
				v154 = l0 & int32(3)
				if v154 == int32(0) {
					base.MemoryFill(m, l0, int32(0), int32(224))
				} else {
					v161 = int32(4) - v154
					if v161 != 0 {
						base.MemoryFill(m, l0, int32(0), v161)
					} else {
					}
					v164 = l0 + v161
					v165 = int32(0)
					base.MemoryFill(m, v164, v165, int32(220))
					if v154 == v165 {
					} else {
						base.MemoryFill(m, v164+int32(220), int32(0), v154)
					}
				}
				v176 = base.AtomicFence(m)
			} else {
			}
			return int32(0)
		case 16:
			if l0 != 0 {
				v184 = base.AtomicFence(m)
				v186 = l0 & int32(3)
				if v186 == int32(0) {
					base.MemoryFill(m, l0, int32(0), int32(224))
				} else {
					v193 = int32(4) - v186
					if v193 != 0 {
						base.MemoryFill(m, l0, int32(0), v193)
					} else {
					}
					v196 = l0 + v193
					v197 = int32(0)
					base.MemoryFill(m, v196, v197, int32(220))
					if v186 == v197 {
					} else {
						base.MemoryFill(m, v196+int32(220), int32(0), v186)
					}
				}
				v208 = base.AtomicFence(m)
			} else {
			}
			return int32(0)
		default:
			v215 = int32(-173)
			return v215
		}
	}
}
func F_wc_HashUpdate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v95 int32
	_ = v95
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v99 int32
	_ = v99
	var v100, v100__h uint64
	_, _ = v100, v100__h
	var v103 int32
	_ = v103
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	v6 = int32(-173)
	if l0 == int32(0) {
		v153 = v6
		return v153
	} else {
		if l3 != 0 {
			v10 = l2
		} else {
			v10 = int32(1)
		}
		if v10 == int32(0) {
			v153 = v6
			return v153
		} else {
			switch l1 - int32(1) {
			case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
				v153 = int32(-232)
				return v153
			case 2:
				v21 = m.G0
				v23 = v21 - int32(16)
				m.G0 = v23
				v25 = int32(-173)
				if l0 == int32(0) {
					v133 = v25
				} else {
					if l3 != 0 {
						v29 = l2
					} else {
						v29 = int32(1)
					}
					if v29 == int32(0) {
						v133 = v25
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if base.Ui32(int32(63)) < base.Ui32(v33) {
							v133 = int32(-132)
						} else {
							v36 = int32(0)
							if l2|l3 == v36 {
								v133 = v36
							} else {
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v41 = v40 + l3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v41
								if base.Ui32(v41) < base.Ui32(v40) {
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v44 + int32(1)
								} else {
								}
								v49 = l0 + int32(12)
								if v33 == int32(0) {
									v77 = l2
									v78 = l3
								} else {
									v55 = int32(64) - v33
									if base.Ui32(v55) <= base.Ui32(l3) {
										v57 = int32(-1)
									} else {
										v57 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v57
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
									v65 = v59&v55 | l3&(v61^int32(-1))
									if v65 != 0 {
										base.MemoryCopy(m, v49+v33, l2, v65)
									} else {
									}
									v68 = v65 + v33
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v68
									v70 = l3 - v65
									v71 = l2 + v65
									if v68 != int32(64) {
										v77 = v71
										v78 = v70
									} else {
										F_Transform_1(m, l0, v49)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
										v77 = v71
										v78 = v70
									}
								}
								if base.Ui32(int32(64)) <= base.Ui32(v78) {
									v84 = v77
									v85 = v78
									for {
										v91 = int32(48)
										v95 = int32(32)
										v99 = int32(16)
										v103 = int32(0)
										base.Simd_p_fx23(m, v84, v49)
										F_Transform_1(m, l0, v49)
										mBase = m.M
										v108 = int32(-64)
										v109 = v84 - v108
										v111 = v85 + v108
										if base.Ui32(int32(63)) < base.Ui32(v111) {
											v84 = v109
											v85 = v111
											continue
										} else {
											break
										}
										break
									}
									v115 = v109
									v116 = v111
								} else {
									v115 = v77
									v116 = v78
								}
								if v116 == int32(0) {
									v133 = v36
								} else {
									if v116 != 0 {
										base.MemoryCopy(m, v49, v115, v116)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v116
									v133 = v36
								}
							}
						}
					}
				}
				m.G0 = v23 + int32(16)
				return v133
			case 3:
				v138 = F_wc_ShaUpdate(m, l0, l2, l3)
				mBase = m.M
				return v138
			case 4:
				v140 = F_wc_Sha256Update(m, l0, l2, l3)
				mBase = m.M
				return v140
			case 5:
				v142 = F_wc_Sha256Update(m, l0, l2, l3)
				mBase = m.M
				return v142
			case 6:
				v144 = F_wc_Sha512Update(m, l0, l2, l3)
				mBase = m.M
				return v144
			case 7:
				v146 = F_wc_Sha512Update(m, l0, l2, l3)
				mBase = m.M
				return v146
			case 15:
				v148 = F_wc_Sha512Update(m, l0, l2, l3)
				mBase = m.M
				return v148
			case 16:
				v150 = F_wc_Sha512Update(m, l0, l2, l3)
				mBase = m.M
				return v150
			default:
				v153 = int32(-173)
				return v153
			}
		}
	}
}
func F_wc_InitCert_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v10 = int32(0)
		base.MemoryFill(m, l0+int32(4), v10, int32(4476))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2220, 4))) = int32(10)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2200, 8))) = int64(4294967796)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(2025223207)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
		v21 = int32(12)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1830, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1765, 1))) = uint8(v21)
		v25 = int32(19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1700, 1))) = uint8(v25)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1635, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1570, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1505, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1375, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1310, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1245, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1180, 1))) = uint8(v25)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 746, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 681, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 1))) = uint8(v25)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 551, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 486, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 421, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 291, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 226, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 161, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))) = uint8(v25)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 4))) = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4))) = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1980, 4))) = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 972, 4))) = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2056, 4))) = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 4))) = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2132, 4))) = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4472, 4))) = l1
		return v10
	}
}
func F_wc_InitSha512_2(m *base.Module, l0 int32) int32 {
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
		v11, v11__h = 0x3f9d85a86a1d36c8, 0x1112e6ad91d692a1
		base.Simd_p_v128_store(m, l0, int32(48), v11, v11__h)
		v14, v14__h = 0xf6d2b697bd44da8, 0x77e36f7304c48942
		base.Simd_p_v128_store(m, l0, int32(32), v14, v14__h)
		v17, v17__h = 0x1dfab7ae32ff9c82, 0x679dd514582f9fcf
		base.Simd_p_v128_store(m, l0, int32(16), v17, v17__h)
		v20, v20__h = 0x8c3d37c819544da2, 0x73e1996689dcd4d6
		base.Simd_p_v128_store(m, l0, v8, v20, v20__h)
		v23, v23__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(200), v23, v23__h)
		return v8
	}
}
func F_wc_LockMutex_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995964, 0, 4)))
	if v7 == int32(0) {
		return int32(-192)
	} else {
		m.T0[v7].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	}
}
func F_wc_MakeCRL_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v88 int32
	_ = v88
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v188 int32
	_ = v188
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v278 int32
	_ = v278
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v358 int32
	_ = v358
	var v368 int32
	_ = v368
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v455 int32
	_ = v455
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v526 int32
	_ = v526
	var v536 int32
	_ = v536
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v564 int32
	_ = v564
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v606 int32
	_ = v606
	var v616 int32
	_ = v616
	var v629 int32
	_ = v629
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v648 int32
	_ = v648
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v671 int32
	_ = v671
	var v682 int32
	_ = v682
	var v691 int32
	_ = v691
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v707 int32
	_ = v707
	var v724 int32
	_ = v724
	var v741 int32
	_ = v741
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v791 int32
	_ = v791
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v832 int32
	_ = v832
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v862 int32
	_ = v862
	var v872 int32
	_ = v872
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v900 int32
	_ = v900
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v926 int32
	_ = v926
	var v930 int32
	_ = v930
	var v933 int32
	_ = v933
	var v942 int32
	_ = v942
	var v952 int32
	_ = v952
	var v965 int32
	_ = v965
	var v969 int32
	_ = v969
	var v973 int32
	_ = v973
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v987 int32
	_ = v987
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1021 int32
	_ = v1021
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1039 int32
	_ = v1039
	var v1055 int32
	_ = v1055
	var v1062 int32
	_ = v1062
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1078 int32
	_ = v1078
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1098 int32
	_ = v1098
	var v1108 int32
	_ = v1108
	var v1110 int32
	_ = v1110
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1119 int32
	_ = v1119
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1149 int32
	_ = v1149
	var v1159 int32
	_ = v1159
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1187 int32
	_ = v1187
	var v1192 int32
	_ = v1192
	var v1194 int32
	_ = v1194
	var v1200 int32
	_ = v1200
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1213 int32
	_ = v1213
	var v1217 int32
	_ = v1217
	var v1220 int32
	_ = v1220
	var v1229 int32
	_ = v1229
	var v1239 int32
	_ = v1239
	var v1252 int32
	_ = v1252
	var v1256 int32
	_ = v1256
	var v1260 int32
	_ = v1260
	var v1266 int32
	_ = v1266
	var v1268 int32
	_ = v1268
	var v1273 int32
	_ = v1273
	var v1281 int32
	_ = v1281
	var v1289 int32
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1303 int32
	_ = v1303
	var v1305 int32
	_ = v1305
	var v1352 int32
	_ = v1352
	var v1371 int32
	_ = v1371
	var v1380 int32
	_ = v1380
	var v1387 int32
	_ = v1387
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1403 int32
	_ = v1403
	var v1404 int32
	_ = v1404
	var v1407 int32
	_ = v1407
	var v1417 int32
	_ = v1417
	var v1419 int32
	_ = v1419
	var v1423 int32
	_ = v1423
	var v1424 int32
	_ = v1424
	var v1428 int32
	_ = v1428
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1458 int32
	_ = v1458
	var v1468 int32
	_ = v1468
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1488 int32
	_ = v1488
	var v1489 int32
	_ = v1489
	var v1491 int32
	_ = v1491
	var v1496 int32
	_ = v1496
	var v1501 int32
	_ = v1501
	var v1503 int32
	_ = v1503
	var v1509 int32
	_ = v1509
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1514 int32
	_ = v1514
	var v1522 int32
	_ = v1522
	var v1526 int32
	_ = v1526
	var v1529 int32
	_ = v1529
	var v1538 int32
	_ = v1538
	var v1548 int32
	_ = v1548
	var v1561 int32
	_ = v1561
	var v1563 int32
	_ = v1563
	var v1567 int32
	_ = v1567
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1599 int32
	_ = v1599
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1607 int32
	_ = v1607
	var v1613 int32
	_ = v1613
	var v1615 int32
	_ = v1615
	var v1616 int32
	_ = v1616
	var v1618 int32
	_ = v1618
	var v1623 int32
	_ = v1623
	var v1631 int32
	_ = v1631
	var v1632 int32
	_ = v1632
	var v1633 int32
	_ = v1633
	var v1634 int32
	_ = v1634
	var v1639 int32
	_ = v1639
	var v1642 int32
	_ = v1642
	var v1644 int32
	_ = v1644
	var v1646 int32
	_ = v1646
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1662 int32
	_ = v1662
	var v1663 int32
	_ = v1663
	var v1665 int32
	_ = v1665
	var v1669 int32
	_ = v1669
	var v1670 int32
	_ = v1670
	var v1673 int32
	_ = v1673
	var v1679 int32
	_ = v1679
	var v1681 int32
	_ = v1681
	var v1682 int32
	_ = v1682
	var v1684 int32
	_ = v1684
	var v1691 int32
	_ = v1691
	var v1696 int32
	_ = v1696
	var v1697 int32
	_ = v1697
	var v1698 int32
	_ = v1698
	var v1699 int32
	_ = v1699
	var v1701 int32
	_ = v1701
	var v1709 int32
	_ = v1709
	var v1716 int32
	_ = v1716
	var v1717 int32
	_ = v1717
	var v1725 int32
	_ = v1725
	var v1726 int32
	_ = v1726
	var v1729 int32
	_ = v1729
	var v1739 int32
	_ = v1739
	var v1741 int32
	_ = v1741
	var v1745 int32
	_ = v1745
	var v1746 int32
	_ = v1746
	var v1750 int32
	_ = v1750
	var v1763 int32
	_ = v1763
	var v1764 int32
	_ = v1764
	var v1780 int32
	_ = v1780
	var v1790 int32
	_ = v1790
	var v1796 int32
	_ = v1796
	var v1797 int32
	_ = v1797
	var v1810 int32
	_ = v1810
	var v1811 int32
	_ = v1811
	var v1813 int32
	_ = v1813
	var v1818 int32
	_ = v1818
	var v1823 int32
	_ = v1823
	var v1825 int32
	_ = v1825
	var v1831 int32
	_ = v1831
	var v1833 int32
	_ = v1833
	var v1834 int32
	_ = v1834
	var v1836 int32
	_ = v1836
	var v1844 int32
	_ = v1844
	var v1848 int32
	_ = v1848
	var v1851 int32
	_ = v1851
	var v1860 int32
	_ = v1860
	var v1870 int32
	_ = v1870
	var v1883 int32
	_ = v1883
	var v1889 int32
	_ = v1889
	var v1891 int32
	_ = v1891
	var v1894 int32
	_ = v1894
	var v1897 int32
	_ = v1897
	var v1900 int32
	_ = v1900
	var v1910 int32
	_ = v1910
	var v1928 int32
	_ = v1928
	v4 = l3
	v6 = l5
	v14 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(224)
	m.G0 = v22
	v24 = int32(-173)
	if l0 == v14 {
		v1928 = v24
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v22 + int32(224)
	return v1928
L2:
	;
	if l1 == int32(0) {
		v1928 = v24
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v1928 = v24
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v32 = base.B2i32(int32(2) <= l10)
	if int32(2) <= l10 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v33 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 117, 2))) = uint16(v33)
	v36 = l10 - int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 119, 1))) = uint8(v36)
	v39 = int32(3)
	goto L7
L6:
	;
	v39 = v14
	goto L7
L7:
	;
	v41 = v22 + int32(96)
	v42 = int32(1)
	v43 = int32(0)
	v47, v47__h = 0x0, 0x0
	v48 = m.G0
	v50 = v48 - int32(80)
	m.G0 = v50
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 8))) = int64(0)
	base.Simd_p_v128_store(m, v50, int32(24), v47, v47__h)
	base.Simd_p_v128_store(m, v50, int32(40), v47, v47__h)
	base.Simd_p_v128_store(m, v50, int32(56), v47, v47__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 72, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4))) = v43
	v67 = F_OidFromId(m, l9, v42, v50+int32(12))
	mBase = m.M
	if v67 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if base.Ui32(v137-int32(21)) < base.Ui32(int32(-20)) {
		goto L41
	} else {
		goto L42
	}
L9:
	;
	v70 = F_OidFromId(m, l9, v42, v50+int32(48))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 44, 4))) = v70
	switch v42 {
	case 0:
		goto L12
	case 1:
		goto L15
	default:
		goto L14
	}
L10:
	;
	v137 = v43
	goto L11
L11:
	;
	m.G0 = v50 + int32(80)
	goto L8
L12:
	;
	goto L27
L13:
	;
	v88 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 73, 1))) = uint8(v88)
	goto L12
L14:
	;
	if l9 != int32(2025223203) {
		goto L13
	} else {
		goto L24
	}
L15:
	;
	if l9 <= int32(1280016918) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if l9 == int32(826901015) {
		goto L13
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if l9 == int32(1280016919) {
		goto L13
	} else {
		goto L21
	}
L19:
	;
	if l9 == int32(1246462487) {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	goto L12
L21:
	;
	if l9 == int32(1296794135) {
		goto L13
	} else {
		goto L22
	}
L22:
	;
	if l9 == int32(2140104148) {
		goto L13
	} else {
		goto L23
	}
L23:
	;
	goto L12
L24:
	;
	goto L25
L25:
	;
	goto L13
L27:
	;
	goto L28
L28:
	;
	if l9 == int32(826901010) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v116 = v112<<(uint(int32(2))%32) + int32(15940256)
	v118 = v112 ^ int32(3)
	v121 = F_SizeASN_Items(m, v116, v111, v118, v50+int32(8))
	mBase = m.M
	if v41 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	v111 = v50 + int32(36)
	v112 = int32(1)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v111 = v50 + int32(16)
	v112 = int32(0)
	goto L29
L34:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
	if v121 != 0 {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	if v121 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v124 = F_SetASN_Items(m, v116, v111, v118, v41)
	mBase = m.M
	goto L34
L38:
	;
	v133 = int32(0)
	goto L40
L39:
	;
	v133 = v132
	goto L40
L40:
	;
	v137 = v133
	goto L11
L41:
	;
	v1928 = int32(-133)
	goto L1
L42:
	;
	goto L43
L43:
	;
	switch v4 - int32(23) {
	case 0:
		v151 = int32(13)
		goto L44
	case 1:
		goto L45
	default:
		v1928 = int32(-149)
		goto L1
	}
L44:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 49, 1))) = uint8(v151)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 1))) = uint8(v4)
	if v151 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v151 = int32(15)
	goto L44
L46:
	;
	base.MemoryCopy(m, v22+int32(48)|int32(2), l2, v151)
	goto L48
L47:
	;
	goto L48
L48:
	;
	v159 = int32(0)
	if l4 == v159 {
		v177 = v14
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if l6 != 0 {
		goto L57
	} else {
		goto L58
	}
L50:
	;
	if v6 == int32(0) {
		v177 = v14
		goto L49
	} else {
		goto L51
	}
L51:
	;
	switch v6 - int32(23) {
	case 0:
		v168 = int32(13)
		goto L52
	case 1:
		goto L53
	default:
		v177 = v14
		goto L49
	}
L52:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))) = uint8(v168)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v6)
	if v168 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v168 = int32(15)
	goto L52
L54:
	;
	base.MemoryCopy(m, v22|int32(2), l4, v168)
	goto L56
L55:
	;
	goto L56
L56:
	;
	v177 = v168 + int32(2)
	goto L49
L57:
	;
	v181 = l6
	v188 = int32(0)
	goto L60
L58:
	;
	v418 = v159
	goto L59
L59:
	;
	v435 = v151 + int32(2)
	v436 = int32(0)
	if l7 == v436 {
		v639 = v436
		v640 = v436
		goto L124
	} else {
		goto L125
	}
L60:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 32, 4)))
	v200 = v22 + int32(176)
	v207 = int32(-173)
	if v181 == int32(0) {
		v368 = v207
		goto L66
	} else {
		goto L67
	}
L61:
	;
	if base.Ui32(v395) < base.Ui32(int32(128)) {
		v411 = int32(1)
		goto L117
	} else {
		goto L118
	}
L62:
	;
	v395 = v381 + v188 + v391 + int32(2)
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4)))
	if v396 != 0 {
		v181 = v396
		v188 = v395
		goto L60
	} else {
		goto L116
	}
L63:
	;
	v391 = int32(17)
	goto L62
L64:
	;
	v1928 = int32(-140)
	goto L1
L65:
	;
	if v381 < int32(0) {
		goto L64
	} else {
		goto L115
	}
L66:
	;
	v381 = v368
	goto L65
L67:
	;
	if v198 < int32(0) {
		v368 = v207
		goto L66
	} else {
		goto L68
	}
L68:
	;
	if v198 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v243 = int32(0) - v215
	v244 = int32(128)
	v248 = int32(base.Ui32(v223&v244)>>(uint(int32(7))%32)) - v215
	if base.Ui32(v244) <= base.Ui32(v248) {
		goto L83
	} else {
		goto L84
	}
L70:
	;
	v214 = v181
	v215 = int32(0) - v198
	goto L73
L71:
	;
	goto L72
L72:
	;
	v237 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 2, 1))) = uint8(v237)
	v239 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 2))) = uint16(v239)
	v381 = int32(3)
	goto L65
L73:
	;
	v223 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	if v223 != 0 {
		goto L69
	} else {
		goto L75
	}
L74:
	;
	goto L72
L75:
	;
	v224 = int32(1)
	v227 = v215 + v224
	if v227 != 0 {
		v214 = v214 + v224
		v215 = v227
		goto L73
	} else {
		goto L76
	}
L76:
	;
	goto L74
L77:
	;
	if v243 != 0 {
		goto L112
	} else {
		goto L113
	}
L78:
	;
	v349 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+v342)), 0, 1))) = uint8(v349)
	v358 = v346
	goto L77
L79:
	;
	v295 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))) = uint8(v295)
	if base.Ui32(int32(16777215)) < base.Ui32(v248) {
		v309 = int32(4)
		goto L102
	} else {
		goto L103
	}
L80:
	;
	v294 = v262 + int32(2)
	goto L79
L81:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 1, 1))) = uint8(v248)
	v288 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))) = uint8(v288)
	v342 = v288
	v346 = int32(3)
	goto L78
L82:
	;
	if base.Ui32(v243) <= base.Ui32(int32(34)-v262) {
		v294 = v262 + int32(1)
		goto L79
	} else {
		goto L101
	}
L83:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v248) {
		v262 = int32(5)
		goto L86
	} else {
		goto L87
	}
L84:
	;
	goto L85
L85:
	;
	if v223 < int32(0) {
		goto L94
	} else {
		goto L95
	}
L86:
	;
	if int32(0) <= v223 {
		goto L82
	} else {
		goto L92
	}
L87:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v248) {
		v262 = int32(4)
		goto L86
	} else {
		goto L88
	}
L88:
	;
	if base.Ui32(v248) < base.Ui32(int32(256)) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v261 = int32(2)
	goto L91
L90:
	;
	v261 = int32(3)
	goto L91
L91:
	;
	v262 = v261
	goto L86
L92:
	;
	if base.Ui32(v243) <= base.Ui32(int32(33)-v262) {
		goto L80
	} else {
		goto L93
	}
L93:
	;
	v381 = int32(-132)
	goto L65
L94:
	;
	if base.Ui32(v243) <= base.Ui32(int32(32)) {
		goto L81
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	if base.Ui32(int32(33)) < base.Ui32(v243) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v381 = int32(-132)
	goto L65
L98:
	;
	v381 = int32(-132)
	goto L65
L99:
	;
	goto L100
L100:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 1, 1))) = uint8(v243)
	v278 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))) = uint8(v278)
	v358 = v278
	goto L77
L101:
	;
	v381 = int32(-132)
	goto L65
L102:
	;
	v311 = v309 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 1, 1))) = uint8(v311)
	v316 = v295
	v321 = v309
	goto L108
L103:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v248) {
		v309 = int32(3)
		goto L102
	} else {
		goto L104
	}
L104:
	;
	if base.Ui32(v248) < base.Ui32(int32(256)) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v308 = int32(1)
	goto L107
L106:
	;
	v308 = int32(2)
	goto L107
L107:
	;
	v309 = v308
	goto L102
L108:
	;
	v323 = int32(255)
	v329 = int32(base.Ui32(v248) >> (uint(v321&v323<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+v316)), 0, 1))) = uint8(v329)
	v331 = int32(1)
	v332 = v316 + v331
	v334 = v321 - v331
	if v334&v323 != 0 {
		v316 = v332
		v321 = v334
		goto L108
	} else {
		goto L110
	}
L109:
	;
	if int32(0) <= v223 {
		v358 = v294
		goto L77
	} else {
		goto L111
	}
L110:
	;
	goto L109
L111:
	;
	v342 = v332
	v346 = v294
	goto L78
L112:
	;
	base.MemoryCopy(m, v200+v358, v214, v243)
	goto L114
L113:
	;
	goto L114
L114:
	;
	v368 = v358 - v215
	goto L66
L115:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 72, 1))))
	switch v385 - int32(23) {
	case 0:
		v391 = int32(15)
		goto L62
	case 1:
		goto L63
	default:
		goto L64
	}
L116:
	;
	goto L61
L117:
	;
	v418 = v411 + v395 + int32(1)
	goto L59
L118:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v395) {
		v411 = int32(5)
		goto L117
	} else {
		goto L119
	}
L119:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v395) {
		v411 = int32(4)
		goto L117
	} else {
		goto L120
	}
L120:
	;
	if base.Ui32(int32(255)) < base.Ui32(v395) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v410 = int32(3)
	goto L123
L122:
	;
	v410 = int32(2)
	goto L123
L123:
	;
	v411 = v410
	goto L117
L124:
	;
	v641 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 122, 1))) = uint8(v641)
	v648 = l1 + v39 + v137 + v435 + v177 + v418 + v639
	if base.Ui32(v648) <= base.Ui32(int32(127)) {
		goto L185
	} else {
		goto L186
	}
L125:
	;
	v440 = int32(0)
	if l8 == v440 {
		v639 = v436
		v640 = v440
		goto L124
	} else {
		goto L126
	}
L126:
	;
	if l10 < int32(2) {
		v639 = v436
		v640 = int32(0)
		goto L124
	} else {
		goto L127
	}
L127:
	;
	v446 = int32(0)
	v448 = v22 + int32(176)
	v455 = int32(-173)
	if l7 == v446 {
		v616 = v455
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v633 = base.B2i32(v629 < int32(0))
	if v629 < int32(0) {
		goto L178
	} else {
		goto L179
	}
L129:
	;
	v629 = v616
	goto L128
L130:
	;
	if l8 < int32(0) {
		v616 = v455
		goto L129
	} else {
		goto L131
	}
L131:
	;
	if l8 != 0 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	v491 = int32(0) - v463
	v492 = int32(128)
	v496 = int32(base.Ui32(v471&v492)>>(uint(int32(7))%32)) - v463
	if base.Ui32(v492) <= base.Ui32(v496) {
		goto L146
	} else {
		goto L147
	}
L133:
	;
	v462 = l7
	v463 = int32(0) - l8
	goto L136
L134:
	;
	goto L135
L135:
	;
	v485 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 2, 1))) = uint8(v485)
	v487 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 2))) = uint16(v487)
	v629 = int32(3)
	goto L128
L136:
	;
	v471 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 1))))
	if v471 != 0 {
		goto L132
	} else {
		goto L138
	}
L137:
	;
	goto L135
L138:
	;
	v472 = int32(1)
	v475 = v463 + v472
	if v475 != 0 {
		v462 = v462 + v472
		v463 = v475
		goto L136
	} else {
		goto L139
	}
L139:
	;
	goto L137
L140:
	;
	if v491 != 0 {
		goto L175
	} else {
		goto L176
	}
L141:
	;
	v597 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+v590)), 0, 1))) = uint8(v597)
	v606 = v594
	goto L140
L142:
	;
	v543 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 1))) = uint8(v543)
	if base.Ui32(int32(16777215)) < base.Ui32(v496) {
		v557 = int32(4)
		goto L165
	} else {
		goto L166
	}
L143:
	;
	v542 = v510 + int32(2)
	goto L142
L144:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 1, 1))) = uint8(v496)
	v536 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 1))) = uint8(v536)
	v590 = v536
	v594 = int32(3)
	goto L141
L145:
	;
	if base.Ui32(v491) <= base.Ui32(int32(34)-v510) {
		v542 = v510 + int32(1)
		goto L142
	} else {
		goto L164
	}
L146:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v496) {
		v510 = int32(5)
		goto L149
	} else {
		goto L150
	}
L147:
	;
	goto L148
L148:
	;
	if v471 < int32(0) {
		goto L157
	} else {
		goto L158
	}
L149:
	;
	if int32(0) <= v471 {
		goto L145
	} else {
		goto L155
	}
L150:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v496) {
		v510 = int32(4)
		goto L149
	} else {
		goto L151
	}
L151:
	;
	if base.Ui32(v496) < base.Ui32(int32(256)) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v509 = int32(2)
	goto L154
L153:
	;
	v509 = int32(3)
	goto L154
L154:
	;
	v510 = v509
	goto L149
L155:
	;
	if base.Ui32(v491) <= base.Ui32(int32(33)-v510) {
		goto L143
	} else {
		goto L156
	}
L156:
	;
	v629 = int32(-132)
	goto L128
L157:
	;
	if base.Ui32(v491) <= base.Ui32(int32(32)) {
		goto L144
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	if base.Ui32(int32(33)) < base.Ui32(v491) {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	v629 = int32(-132)
	goto L128
L161:
	;
	v629 = int32(-132)
	goto L128
L162:
	;
	goto L163
L163:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 1, 1))) = uint8(v491)
	v526 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 1))) = uint8(v526)
	v606 = v526
	goto L140
L164:
	;
	v629 = int32(-132)
	goto L128
L165:
	;
	v559 = v557 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 1, 1))) = uint8(v559)
	v564 = v543
	v569 = v557
	goto L171
L166:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v496) {
		v557 = int32(3)
		goto L165
	} else {
		goto L167
	}
L167:
	;
	if base.Ui32(v496) < base.Ui32(int32(256)) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v556 = int32(1)
	goto L170
L169:
	;
	v556 = int32(2)
	goto L170
L170:
	;
	v557 = v556
	goto L165
L171:
	;
	v571 = int32(255)
	v577 = int32(base.Ui32(v496) >> (uint(v569&v571<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+v564)), 0, 1))) = uint8(v577)
	v579 = int32(1)
	v580 = v564 + v579
	v582 = v569 - v579
	if v582&v571 != 0 {
		v564 = v580
		v569 = v582
		goto L171
	} else {
		goto L173
	}
L172:
	;
	if int32(0) <= v471 {
		v606 = v542
		goto L140
	} else {
		goto L174
	}
L173:
	;
	goto L172
L174:
	;
	v590 = v580
	v594 = v542
	goto L141
L175:
	;
	base.MemoryCopy(m, v448+v606, v462, v491)
	goto L177
L176:
	;
	goto L177
L177:
	;
	v616 = v606 - v463
	goto L129
L178:
	;
	v634 = v446
	goto L180
L179:
	;
	v634 = v629 + int32(13)
	goto L180
L180:
	;
	if v629 < int32(0) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v637 = int32(0)
	goto L183
L182:
	;
	v637 = int32(2)
	goto L183
L183:
	;
	v639 = v634
	v640 = v637
	goto L124
L184:
	;
	v724 = v707 + v648
	if l11 == int32(0) {
		goto L197
	} else {
		goto L198
	}
L185:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 123, 1))) = uint8(v648)
	v707 = int32(2)
	goto L184
L186:
	;
	goto L187
L187:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v648) {
		v664 = int32(4)
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v666 = v664 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 123, 1))) = uint8(v666)
	v671 = int32(2)
	v682 = v664
	goto L194
L189:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v648) {
		v664 = int32(3)
		goto L188
	} else {
		goto L190
	}
L190:
	;
	if base.Ui32(v648) < base.Ui32(int32(256)) {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v663 = int32(1)
	goto L193
L192:
	;
	v663 = int32(2)
	goto L193
L193:
	;
	v664 = v663
	goto L188
L194:
	;
	v691 = int32(255)
	v697 = int32(base.Ui32(v648) >> (uint(v682&v691<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(122)+v671)), 0, 1))) = uint8(v697)
	v699 = int32(1)
	v700 = v671 + v699
	v702 = v682 - v699
	if v702&v691 != 0 {
		v671 = v700
		v682 = v702
		goto L194
	} else {
		goto L196
	}
L195:
	;
	v707 = v700
	goto L184
L196:
	;
	goto L195
L197:
	;
	if l11 == int32(0) {
		v1928 = v724
		goto L1
	} else {
		goto L200
	}
L198:
	;
	if base.Ui32(v724) <= base.Ui32(l12) {
		goto L197
	} else {
		goto L199
	}
L199:
	;
	v1928 = int32(-132)
	goto L1
L200:
	;
	if v707 != 0 {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	base.MemoryCopy(m, l11, v22+int32(122), v707)
	goto L203
L202:
	;
	goto L203
L203:
	;
	if int32(2) <= l10 {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	if int32(2) <= l10 {
		goto L207
	} else {
		goto L208
	}
L205:
	;
	v741 = v707
	goto L206
L206:
	;
	if v137 != 0 {
		goto L210
	} else {
		goto L211
	}
L207:
	;
	base.MemoryCopy(m, v707+l11, v22+int32(117), v39)
	goto L209
L208:
	;
	goto L209
L209:
	;
	v741 = v707 + v39
	goto L206
L210:
	;
	base.MemoryCopy(m, v741+l11, v22+int32(96), v137)
	goto L212
L211:
	;
	goto L212
L212:
	;
	v746 = v741 + v137
	if l1 != 0 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	base.MemoryCopy(m, v746+l11, l0, l1)
	goto L215
L214:
	;
	goto L215
L215:
	;
	v749 = l1 + v746
	if v435 != 0 {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	base.MemoryCopy(m, v749+l11, v22+int32(48), v435)
	goto L218
L217:
	;
	goto L218
L218:
	;
	v754 = v749 + v435
	if v177 != 0 {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	if v177 != 0 {
		goto L222
	} else {
		goto L223
	}
L220:
	;
	v758 = v754
	goto L221
L221:
	;
	if v418 == int32(0) {
		v1371 = v758
		goto L225
	} else {
		goto L226
	}
L222:
	;
	base.MemoryCopy(m, l11+v754, v22, v177)
	goto L224
L223:
	;
	goto L224
L224:
	;
	v758 = v754 + v177
	goto L221
L225:
	;
	if v639 == int32(0) {
		v1928 = v1371
		goto L1
	} else {
		goto L393
	}
L226:
	;
	if l6 != 0 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v764 = l6
	v765 = int32(0)
	goto L230
L228:
	;
	goto L229
L229:
	;
	v1293 = int32(0)
	v1294 = l11 + v758
	if v1294 == v1293 {
		goto L376
	} else {
		goto L377
	}
L230:
	;
	v781 = int32(0)
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 32, 4)))
	v784 = v22 + int32(176)
	v791 = int32(-173)
	if v764 == v781 {
		v952 = v791
		goto L234
	} else {
		goto L235
	}
L231:
	;
	v981 = l11 + v758
	v982 = int32(0)
	if v981 == v982 {
		goto L290
	} else {
		goto L291
	}
L232:
	;
	v979 = v765 + v978
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 36, 4)))
	if v980 != 0 {
		v764 = v980
		v765 = v979
		goto L230
	} else {
		goto L286
	}
L233:
	;
	if v965 < int32(0) {
		v978 = v781
		goto L232
	} else {
		goto L283
	}
L234:
	;
	v965 = v952
	goto L233
L235:
	;
	if v782 < int32(0) {
		v952 = v791
		goto L234
	} else {
		goto L236
	}
L236:
	;
	if v782 != 0 {
		goto L238
	} else {
		goto L239
	}
L237:
	;
	v827 = int32(0) - v799
	v828 = int32(128)
	v832 = int32(base.Ui32(v807&v828)>>(uint(int32(7))%32)) - v799
	if base.Ui32(v828) <= base.Ui32(v832) {
		goto L251
	} else {
		goto L252
	}
L238:
	;
	v798 = v764
	v799 = int32(0) - v782
	goto L241
L239:
	;
	goto L240
L240:
	;
	v821 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 2, 1))) = uint8(v821)
	v823 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 0, 2))) = uint16(v823)
	v965 = int32(3)
	goto L233
L241:
	;
	v807 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 1))))
	if v807 != 0 {
		goto L237
	} else {
		goto L243
	}
L242:
	;
	goto L240
L243:
	;
	v808 = int32(1)
	v811 = v799 + v808
	if v811 != 0 {
		v798 = v798 + v808
		v799 = v811
		goto L241
	} else {
		goto L244
	}
L244:
	;
	goto L242
L245:
	;
	if v827 != 0 {
		goto L280
	} else {
		goto L281
	}
L246:
	;
	v933 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784+v926)), 0, 1))) = uint8(v933)
	v942 = v930
	goto L245
L247:
	;
	v879 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 0, 1))) = uint8(v879)
	if base.Ui32(int32(16777215)) < base.Ui32(v832) {
		v893 = int32(4)
		goto L270
	} else {
		goto L271
	}
L248:
	;
	v878 = v846 + int32(2)
	goto L247
L249:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 1, 1))) = uint8(v832)
	v872 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 0, 1))) = uint8(v872)
	v926 = v872
	v930 = int32(3)
	goto L246
L250:
	;
	if base.Ui32(v827) <= base.Ui32(int32(34)-v846) {
		v878 = v846 + int32(1)
		goto L247
	} else {
		goto L269
	}
L251:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v832) {
		v846 = int32(5)
		goto L254
	} else {
		goto L255
	}
L252:
	;
	goto L253
L253:
	;
	if v807 < int32(0) {
		goto L262
	} else {
		goto L263
	}
L254:
	;
	if int32(0) <= v807 {
		goto L250
	} else {
		goto L260
	}
L255:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v832) {
		v846 = int32(4)
		goto L254
	} else {
		goto L256
	}
L256:
	;
	if base.Ui32(v832) < base.Ui32(int32(256)) {
		goto L257
	} else {
		goto L258
	}
L257:
	;
	v845 = int32(2)
	goto L259
L258:
	;
	v845 = int32(3)
	goto L259
L259:
	;
	v846 = v845
	goto L254
L260:
	;
	if base.Ui32(v827) <= base.Ui32(int32(33)-v846) {
		goto L248
	} else {
		goto L261
	}
L261:
	;
	v965 = int32(-132)
	goto L233
L262:
	;
	if base.Ui32(v827) <= base.Ui32(int32(32)) {
		goto L249
	} else {
		goto L265
	}
L263:
	;
	goto L264
L264:
	;
	if base.Ui32(int32(33)) < base.Ui32(v827) {
		goto L266
	} else {
		goto L267
	}
L265:
	;
	v965 = int32(-132)
	goto L233
L266:
	;
	v965 = int32(-132)
	goto L233
L267:
	;
	goto L268
L268:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 1, 1))) = uint8(v827)
	v862 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 0, 1))) = uint8(v862)
	v942 = v862
	goto L245
L269:
	;
	v965 = int32(-132)
	goto L233
L270:
	;
	v895 = v893 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 1, 1))) = uint8(v895)
	v900 = v879
	v905 = v893
	goto L276
L271:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v832) {
		v893 = int32(3)
		goto L270
	} else {
		goto L272
	}
L272:
	;
	if base.Ui32(v832) < base.Ui32(int32(256)) {
		goto L273
	} else {
		goto L274
	}
L273:
	;
	v892 = int32(1)
	goto L275
L274:
	;
	v892 = int32(2)
	goto L275
L275:
	;
	v893 = v892
	goto L270
L276:
	;
	v907 = int32(255)
	v913 = int32(base.Ui32(v832) >> (uint(v905&v907<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784+v900)), 0, 1))) = uint8(v913)
	v915 = int32(1)
	v916 = v900 + v915
	v918 = v905 - v915
	if v918&v907 != 0 {
		v900 = v916
		v905 = v918
		goto L276
	} else {
		goto L278
	}
L277:
	;
	if int32(0) <= v807 {
		v942 = v878
		goto L245
	} else {
		goto L279
	}
L278:
	;
	goto L277
L279:
	;
	v926 = v916
	v930 = v878
	goto L246
L280:
	;
	base.MemoryCopy(m, v784+v942, v798, v827)
	goto L282
L281:
	;
	goto L282
L282:
	;
	v952 = v942 - v799
	goto L234
L283:
	;
	v969 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 72, 1))))
	switch v969 - int32(23) {
	case 0:
		v973 = int32(15)
		goto L284
	case 1:
		goto L285
	default:
		v978 = v781
		goto L232
	}
L284:
	;
	v978 = v973 + v965 + int32(2)
	goto L232
L285:
	;
	v973 = int32(17)
	goto L284
L286:
	;
	goto L231
L287:
	;
	v1055 = l6
	v1062 = v1039 + int32(1) + v758
	goto L307
L288:
	;
	goto L287
L289:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v979) {
		v1011 = int32(4)
		goto L295
	} else {
		goto L296
	}
L290:
	;
	v987 = int32(1)
	if base.Ui32(v979) < base.Ui32(int32(128)) {
		v1039 = v987
		goto L288
	} else {
		goto L293
	}
L291:
	;
	goto L292
L292:
	;
	v990 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v981)), 0, 1))) = uint8(v990)
	v992 = int32(1)
	v994 = v981 + v992
	if base.Ui32(int32(127)) < base.Ui32(v979) {
		v998 = v992
		v999 = v994
		goto L289
	} else {
		goto L294
	}
L293:
	;
	v998 = v987
	v999 = v982
	goto L289
L294:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 0, 1))) = uint8(v979)
	v1039 = v992
	goto L288
L295:
	;
	if v981 != 0 {
		goto L301
	} else {
		goto L302
	}
L296:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v979) {
		v1011 = int32(3)
		goto L295
	} else {
		goto L297
	}
L297:
	;
	if base.Ui32(v979) < base.Ui32(int32(256)) {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v1010 = int32(1)
	goto L300
L299:
	;
	v1010 = int32(2)
	goto L300
L300:
	;
	v1011 = v1010
	goto L295
L301:
	;
	v1013 = v1011 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v999)), 0, 1))) = uint8(v1013)
	v1017 = v998
	v1018 = v1011
	goto L304
L302:
	;
	goto L303
L303:
	;
	v1039 = v1011 + int32(1)
	goto L288
L304:
	;
	v1021 = int32(255)
	v1027 = int32(base.Ui32(v979) >> (uint(v1018&v1021<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017+v999)), 0, 1))) = uint8(v1027)
	v1029 = int32(1)
	v1030 = v1017 + v1029
	v1032 = v1018 - v1029
	if v1032&v1021 != 0 {
		v1017 = v1030
		v1018 = v1032
		goto L304
	} else {
		goto L306
	}
L305:
	;
	v1039 = v1030
	goto L288
L306:
	;
	goto L305
L307:
	;
	v1068 = int32(0)
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1055)), 32, 4)))
	v1071 = v22 + int32(176)
	v1078 = int32(-173)
	if v1055 == v1068 {
		v1239 = v1078
		goto L311
	} else {
		goto L312
	}
L308:
	;
	v1371 = v1291
	goto L225
L309:
	;
	v1291 = v1289 + v1062
	v1292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1055)), 36, 4)))
	if v1292 != 0 {
		v1055 = v1292
		v1062 = v1291
		goto L307
	} else {
		goto L372
	}
L310:
	;
	if v1252 < int32(0) {
		v1289 = v1068
		goto L309
	} else {
		goto L360
	}
L311:
	;
	v1252 = v1239
	goto L310
L312:
	;
	if v1069 < int32(0) {
		v1239 = v1078
		goto L311
	} else {
		goto L313
	}
L313:
	;
	if v1069 != 0 {
		goto L315
	} else {
		goto L316
	}
L314:
	;
	v1114 = int32(0) - v1086
	v1115 = int32(128)
	v1119 = int32(base.Ui32(v1094&v1115)>>(uint(int32(7))%32)) - v1086
	if base.Ui32(v1115) <= base.Ui32(v1119) {
		goto L328
	} else {
		goto L329
	}
L315:
	;
	v1085 = v1055
	v1086 = int32(0) - v1069
	goto L318
L316:
	;
	goto L317
L317:
	;
	v1108 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 2, 1))) = uint8(v1108)
	v1110 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 0, 2))) = uint16(v1110)
	v1252 = int32(3)
	goto L310
L318:
	;
	v1094 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 0, 1))))
	if v1094 != 0 {
		goto L314
	} else {
		goto L320
	}
L319:
	;
	goto L317
L320:
	;
	v1095 = int32(1)
	v1098 = v1086 + v1095
	if v1098 != 0 {
		v1085 = v1085 + v1095
		v1086 = v1098
		goto L318
	} else {
		goto L321
	}
L321:
	;
	goto L319
L322:
	;
	if v1114 != 0 {
		goto L357
	} else {
		goto L358
	}
L323:
	;
	v1220 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071+v1213)), 0, 1))) = uint8(v1220)
	v1229 = v1217
	goto L322
L324:
	;
	v1166 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 0, 1))) = uint8(v1166)
	if base.Ui32(int32(16777215)) < base.Ui32(v1119) {
		v1180 = int32(4)
		goto L347
	} else {
		goto L348
	}
L325:
	;
	v1165 = v1133 + int32(2)
	goto L324
L326:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 1, 1))) = uint8(v1119)
	v1159 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 0, 1))) = uint8(v1159)
	v1213 = v1159
	v1217 = int32(3)
	goto L323
L327:
	;
	if base.Ui32(v1114) <= base.Ui32(int32(34)-v1133) {
		v1165 = v1133 + int32(1)
		goto L324
	} else {
		goto L346
	}
L328:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v1119) {
		v1133 = int32(5)
		goto L331
	} else {
		goto L332
	}
L329:
	;
	goto L330
L330:
	;
	if v1094 < int32(0) {
		goto L339
	} else {
		goto L340
	}
L331:
	;
	if int32(0) <= v1094 {
		goto L327
	} else {
		goto L337
	}
L332:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v1119) {
		v1133 = int32(4)
		goto L331
	} else {
		goto L333
	}
L333:
	;
	if base.Ui32(v1119) < base.Ui32(int32(256)) {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	v1132 = int32(2)
	goto L336
L335:
	;
	v1132 = int32(3)
	goto L336
L336:
	;
	v1133 = v1132
	goto L331
L337:
	;
	if base.Ui32(v1114) <= base.Ui32(int32(33)-v1133) {
		goto L325
	} else {
		goto L338
	}
L338:
	;
	v1252 = int32(-132)
	goto L310
L339:
	;
	if base.Ui32(v1114) <= base.Ui32(int32(32)) {
		goto L326
	} else {
		goto L342
	}
L340:
	;
	goto L341
L341:
	;
	if base.Ui32(int32(33)) < base.Ui32(v1114) {
		goto L343
	} else {
		goto L344
	}
L342:
	;
	v1252 = int32(-132)
	goto L310
L343:
	;
	v1252 = int32(-132)
	goto L310
L344:
	;
	goto L345
L345:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 1, 1))) = uint8(v1114)
	v1149 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 0, 1))) = uint8(v1149)
	v1229 = v1149
	goto L322
L346:
	;
	v1252 = int32(-132)
	goto L310
L347:
	;
	v1182 = v1180 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 1, 1))) = uint8(v1182)
	v1187 = v1166
	v1192 = v1180
	goto L353
L348:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v1119) {
		v1180 = int32(3)
		goto L347
	} else {
		goto L349
	}
L349:
	;
	if base.Ui32(v1119) < base.Ui32(int32(256)) {
		goto L350
	} else {
		goto L351
	}
L350:
	;
	v1179 = int32(1)
	goto L352
L351:
	;
	v1179 = int32(2)
	goto L352
L352:
	;
	v1180 = v1179
	goto L347
L353:
	;
	v1194 = int32(255)
	v1200 = int32(base.Ui32(v1119) >> (uint(v1192&v1194<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071+v1187)), 0, 1))) = uint8(v1200)
	v1202 = int32(1)
	v1203 = v1187 + v1202
	v1205 = v1192 - v1202
	if v1205&v1194 != 0 {
		v1187 = v1203
		v1192 = v1205
		goto L353
	} else {
		goto L355
	}
L354:
	;
	if int32(0) <= v1094 {
		v1229 = v1165
		goto L322
	} else {
		goto L356
	}
L355:
	;
	goto L354
L356:
	;
	v1213 = v1203
	v1217 = v1165
	goto L323
L357:
	;
	base.MemoryCopy(m, v1071+v1229, v1085, v1114)
	goto L359
L358:
	;
	goto L359
L359:
	;
	v1239 = v1229 - v1086
	goto L311
L360:
	;
	v1256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1055)), 72, 1))))
	switch v1256 - int32(23) {
	case 0:
		v1260 = int32(13)
		goto L361
	case 1:
		goto L362
	default:
		v1289 = v1068
		goto L309
	}
L361:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 129, 1))) = uint8(v1260)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 128, 1))) = uint8(v1256)
	if v1260 != 0 {
		goto L363
	} else {
		goto L364
	}
L362:
	;
	v1260 = int32(15)
	goto L361
L363:
	;
	base.MemoryCopy(m, v22+int32(128)|int32(2), v1055+int32(40), v1260)
	goto L365
L364:
	;
	goto L365
L365:
	;
	v1266 = l11 + v1062
	v1268 = v1260 + int32(2)
	v1273 = (v1268+v1252)<<(uint(int32(8))%32) | int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1266)), 0, 2))) = uint16(v1273)
	if v1252 != 0 {
		goto L366
	} else {
		goto L367
	}
L366:
	;
	base.MemoryCopy(m, v1266+int32(2), v22+int32(176), v1252)
	goto L368
L367:
	;
	goto L368
L368:
	;
	v1281 = v1252 + int32(2)
	if v1268 != 0 {
		goto L369
	} else {
		goto L370
	}
L369:
	;
	base.MemoryCopy(m, v1281+v1266, v22+int32(128), v1268)
	goto L371
L370:
	;
	goto L371
L371:
	;
	v1289 = v1281 + v1268
	goto L309
L372:
	;
	goto L308
L373:
	;
	v1371 = v1352 + int32(1) + v758
	goto L225
L374:
	;
	goto L373
L376:
	;
	v1352 = int32(1)
	goto L374
L377:
	;
	goto L378
L378:
	;
	v1303 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294)), 0, 1))) = uint8(v1303)
	v1305 = int32(1)
	goto L380
L380:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294+v1305)), 0, 1))) = uint8(v1293)
	v1352 = v1305
	goto L374
L393:
	;
	v1380 = v22 + int32(176)
	v1387 = int32(-173)
	if l7 == int32(0) {
		v1548 = v1387
		goto L395
	} else {
		goto L396
	}
L394:
	;
	v1563 = int32(160)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l11+v1371)), 0, 1))) = uint8(v1563)
	v1567 = int32(0)
	if v1567 <= v1561 {
		goto L444
	} else {
		goto L445
	}
L395:
	;
	v1561 = v1548
	goto L394
L396:
	;
	if l8 < int32(0) {
		v1548 = v1387
		goto L395
	} else {
		goto L397
	}
L397:
	;
	if l8 != 0 {
		goto L399
	} else {
		goto L400
	}
L398:
	;
	v1423 = int32(0) - v1395
	v1424 = int32(128)
	v1428 = int32(base.Ui32(v1403&v1424)>>(uint(int32(7))%32)) - v1395
	if base.Ui32(v1424) <= base.Ui32(v1428) {
		goto L412
	} else {
		goto L413
	}
L399:
	;
	v1394 = l7
	v1395 = int32(0) - l8
	goto L402
L400:
	;
	goto L401
L401:
	;
	v1417 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380)), 2, 1))) = uint8(v1417)
	v1419 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380)), 0, 2))) = uint16(v1419)
	v1561 = int32(3)
	goto L394
L402:
	;
	v1403 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 0, 1))))
	if v1403 != 0 {
		goto L398
	} else {
		goto L404
	}
L403:
	;
	goto L401
L404:
	;
	v1404 = int32(1)
	v1407 = v1395 + v1404
	if v1407 != 0 {
		v1394 = v1394 + v1404
		v1395 = v1407
		goto L402
	} else {
		goto L405
	}
L405:
	;
	goto L403
L406:
	;
	if v1423 != 0 {
		goto L441
	} else {
		goto L442
	}
L407:
	;
	v1529 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380+v1522)), 0, 1))) = uint8(v1529)
	v1538 = v1526
	goto L406
L408:
	;
	v1475 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380)), 0, 1))) = uint8(v1475)
	if base.Ui32(int32(16777215)) < base.Ui32(v1428) {
		v1489 = int32(4)
		goto L431
	} else {
		goto L432
	}
L409:
	;
	v1474 = v1442 + int32(2)
	goto L408
L410:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380)), 1, 1))) = uint8(v1428)
	v1468 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380)), 0, 1))) = uint8(v1468)
	v1522 = v1468
	v1526 = int32(3)
	goto L407
L411:
	;
	if base.Ui32(v1423) <= base.Ui32(int32(34)-v1442) {
		v1474 = v1442 + int32(1)
		goto L408
	} else {
		goto L430
	}
L412:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v1428) {
		v1442 = int32(5)
		goto L415
	} else {
		goto L416
	}
L413:
	;
	goto L414
L414:
	;
	if v1403 < int32(0) {
		goto L423
	} else {
		goto L424
	}
L415:
	;
	if int32(0) <= v1403 {
		goto L411
	} else {
		goto L421
	}
L416:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v1428) {
		v1442 = int32(4)
		goto L415
	} else {
		goto L417
	}
L417:
	;
	if base.Ui32(v1428) < base.Ui32(int32(256)) {
		goto L418
	} else {
		goto L419
	}
L418:
	;
	v1441 = int32(2)
	goto L420
L419:
	;
	v1441 = int32(3)
	goto L420
L420:
	;
	v1442 = v1441
	goto L415
L421:
	;
	if base.Ui32(v1423) <= base.Ui32(int32(33)-v1442) {
		goto L409
	} else {
		goto L422
	}
L422:
	;
	v1561 = int32(-132)
	goto L394
L423:
	;
	if base.Ui32(v1423) <= base.Ui32(int32(32)) {
		goto L410
	} else {
		goto L426
	}
L424:
	;
	goto L425
L425:
	;
	if base.Ui32(int32(33)) < base.Ui32(v1423) {
		goto L427
	} else {
		goto L428
	}
L426:
	;
	v1561 = int32(-132)
	goto L394
L427:
	;
	v1561 = int32(-132)
	goto L394
L428:
	;
	goto L429
L429:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380)), 1, 1))) = uint8(v1423)
	v1458 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380)), 0, 1))) = uint8(v1458)
	v1538 = v1458
	goto L406
L430:
	;
	v1561 = int32(-132)
	goto L394
L431:
	;
	v1491 = v1489 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380)), 1, 1))) = uint8(v1491)
	v1496 = v1475
	v1501 = v1489
	goto L437
L432:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v1428) {
		v1489 = int32(3)
		goto L431
	} else {
		goto L433
	}
L433:
	;
	if base.Ui32(v1428) < base.Ui32(int32(256)) {
		goto L434
	} else {
		goto L435
	}
L434:
	;
	v1488 = int32(1)
	goto L436
L435:
	;
	v1488 = int32(2)
	goto L436
L436:
	;
	v1489 = v1488
	goto L431
L437:
	;
	v1503 = int32(255)
	v1509 = int32(base.Ui32(v1428) >> (uint(v1501&v1503<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380+v1496)), 0, 1))) = uint8(v1509)
	v1511 = int32(1)
	v1512 = v1496 + v1511
	v1514 = v1501 - v1511
	if v1514&v1503 != 0 {
		v1496 = v1512
		v1501 = v1514
		goto L437
	} else {
		goto L439
	}
L438:
	;
	if int32(0) <= v1403 {
		v1538 = v1474
		goto L406
	} else {
		goto L440
	}
L439:
	;
	goto L438
L440:
	;
	v1522 = v1512
	v1526 = v1474
	goto L407
L441:
	;
	base.MemoryCopy(m, v1380+v1538, v1394, v1423)
	goto L443
L442:
	;
	goto L443
L443:
	;
	v1548 = v1538 - v1395
	goto L395
L444:
	;
	v1570 = v1561 + int32(9)
	goto L446
L445:
	;
	v1570 = v1567
	goto L446
L446:
	;
	v1571 = v1570 + v640
	v1573 = v1371 + int32(1)
	v1574 = l11 + v1573
	if base.Ui32(v1571) <= base.Ui32(int32(127)) {
		goto L450
	} else {
		goto L451
	}
L447:
	;
	v1632 = v1631 + v1573
	v1633 = v1632 + l11
	v1634 = int32(0)
	if v1633 == v1634 {
		goto L467
	} else {
		goto L468
	}
L448:
	;
	v1631 = v1595 + int32(1)
	goto L447
L449:
	;
	v1631 = v1623
	goto L447
L450:
	;
	if v1574 == int32(0) {
		v1623 = int32(1)
		goto L449
	} else {
		goto L453
	}
L451:
	;
	goto L452
L452:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v1571) {
		v1595 = int32(4)
		goto L454
	} else {
		goto L455
	}
L453:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574)), 0, 1))) = uint8(v1571)
	v1631 = int32(1)
	goto L447
L454:
	;
	if v1574 == int32(0) {
		goto L448
	} else {
		goto L460
	}
L455:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v1571) {
		v1595 = int32(3)
		goto L454
	} else {
		goto L456
	}
L456:
	;
	if base.Ui32(v1571) < base.Ui32(int32(256)) {
		goto L457
	} else {
		goto L458
	}
L457:
	;
	v1594 = int32(1)
	goto L459
L458:
	;
	v1594 = int32(2)
	goto L459
L459:
	;
	v1595 = v1594
	goto L454
L460:
	;
	v1599 = v1595 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574)), 0, 1))) = uint8(v1599)
	v1604 = int32(1)
	v1605 = v1595
	goto L461
L461:
	;
	v1607 = int32(255)
	v1613 = int32(base.Ui32(v1571) >> (uint(v1605&v1607<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574+v1604)), 0, 1))) = uint8(v1613)
	v1615 = int32(1)
	v1616 = v1604 + v1615
	v1618 = v1605 - v1615
	if v1618&v1607 != 0 {
		v1604 = v1616
		v1605 = v1618
		goto L461
	} else {
		goto L463
	}
L462:
	;
	v1623 = v1616
	goto L449
L463:
	;
	goto L462
L464:
	;
	v1696 = v1691 + int32(1) + v1632
	v1697 = l11 + v1696
	v1698 = int32(0)
	v1699 = m.G0
	v1701 = v1699 - int32(48)
	m.G0 = v1701
	v1709 = int32(-173)
	if l7 == v1698 {
		v1870 = v1709
		goto L485
	} else {
		goto L486
	}
L465:
	;
	goto L464
L466:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v1570) {
		v1663 = int32(4)
		goto L472
	} else {
		goto L473
	}
L467:
	;
	v1639 = int32(1)
	if base.Ui32(v1570) < base.Ui32(int32(128)) {
		v1691 = v1639
		goto L465
	} else {
		goto L470
	}
L468:
	;
	goto L469
L469:
	;
	v1642 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1633)), 0, 1))) = uint8(v1642)
	v1644 = int32(1)
	v1646 = v1633 + v1644
	if base.Ui32(int32(127)) < base.Ui32(v1570) {
		v1650 = v1644
		v1651 = v1646
		goto L466
	} else {
		goto L471
	}
L470:
	;
	v1650 = v1639
	v1651 = v1634
	goto L466
L471:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1646)), 0, 1))) = uint8(v1570)
	v1691 = v1644
	goto L465
L472:
	;
	if v1633 != 0 {
		goto L478
	} else {
		goto L479
	}
L473:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v1570) {
		v1663 = int32(3)
		goto L472
	} else {
		goto L474
	}
L474:
	;
	if base.Ui32(v1570) < base.Ui32(int32(256)) {
		goto L475
	} else {
		goto L476
	}
L475:
	;
	v1662 = int32(1)
	goto L477
L476:
	;
	v1662 = int32(2)
	goto L477
L477:
	;
	v1663 = v1662
	goto L472
L478:
	;
	v1665 = v1663 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1651)), 0, 1))) = uint8(v1665)
	v1669 = v1650
	v1670 = v1663
	goto L481
L479:
	;
	goto L480
L480:
	;
	v1691 = v1663 + int32(1)
	goto L465
L481:
	;
	v1673 = int32(255)
	v1679 = int32(base.Ui32(v1570) >> (uint(v1670&v1673<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669+v1651)), 0, 1))) = uint8(v1679)
	v1681 = int32(1)
	v1682 = v1669 + v1681
	v1684 = v1670 - v1681
	if v1684&v1673 != 0 {
		v1669 = v1682
		v1670 = v1684
		goto L481
	} else {
		goto L483
	}
L482:
	;
	v1691 = v1682
	goto L465
L483:
	;
	goto L482
L484:
	;
	if int32(0) <= v1883 {
		goto L534
	} else {
		goto L535
	}
L485:
	;
	v1883 = v1870
	goto L484
L486:
	;
	if l8 < int32(0) {
		v1870 = v1709
		goto L485
	} else {
		goto L487
	}
L487:
	;
	if l8 != 0 {
		goto L489
	} else {
		goto L490
	}
L488:
	;
	v1745 = int32(0) - v1717
	v1746 = int32(128)
	v1750 = int32(base.Ui32(v1725&v1746)>>(uint(int32(7))%32)) - v1717
	if base.Ui32(v1746) <= base.Ui32(v1750) {
		goto L502
	} else {
		goto L503
	}
L489:
	;
	v1716 = l7
	v1717 = int32(0) - l8
	goto L492
L490:
	;
	goto L491
L491:
	;
	v1739 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701)), 2, 1))) = uint8(v1739)
	v1741 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701)), 0, 2))) = uint16(v1741)
	v1883 = int32(3)
	goto L484
L492:
	;
	v1725 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1716)), 0, 1))))
	if v1725 != 0 {
		goto L488
	} else {
		goto L494
	}
L493:
	;
	goto L491
L494:
	;
	v1726 = int32(1)
	v1729 = v1717 + v1726
	if v1729 != 0 {
		v1716 = v1716 + v1726
		v1717 = v1729
		goto L492
	} else {
		goto L495
	}
L495:
	;
	goto L493
L496:
	;
	if v1745 != 0 {
		goto L531
	} else {
		goto L532
	}
L497:
	;
	v1851 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701+v1844)), 0, 1))) = uint8(v1851)
	v1860 = v1848
	goto L496
L498:
	;
	v1797 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701)), 0, 1))) = uint8(v1797)
	if base.Ui32(int32(16777215)) < base.Ui32(v1750) {
		v1811 = int32(4)
		goto L521
	} else {
		goto L522
	}
L499:
	;
	v1796 = v1764 + int32(2)
	goto L498
L500:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701)), 1, 1))) = uint8(v1750)
	v1790 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701)), 0, 1))) = uint8(v1790)
	v1844 = v1790
	v1848 = int32(3)
	goto L497
L501:
	;
	if base.Ui32(v1745) <= base.Ui32(int32(34)-v1764) {
		v1796 = v1764 + int32(1)
		goto L498
	} else {
		goto L520
	}
L502:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v1750) {
		v1764 = int32(5)
		goto L505
	} else {
		goto L506
	}
L503:
	;
	goto L504
L504:
	;
	if v1725 < int32(0) {
		goto L513
	} else {
		goto L514
	}
L505:
	;
	if int32(0) <= v1725 {
		goto L501
	} else {
		goto L511
	}
L506:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v1750) {
		v1764 = int32(4)
		goto L505
	} else {
		goto L507
	}
L507:
	;
	if base.Ui32(v1750) < base.Ui32(int32(256)) {
		goto L508
	} else {
		goto L509
	}
L508:
	;
	v1763 = int32(2)
	goto L510
L509:
	;
	v1763 = int32(3)
	goto L510
L510:
	;
	v1764 = v1763
	goto L505
L511:
	;
	if base.Ui32(v1745) <= base.Ui32(int32(33)-v1764) {
		goto L499
	} else {
		goto L512
	}
L512:
	;
	v1883 = int32(-132)
	goto L484
L513:
	;
	if base.Ui32(v1745) <= base.Ui32(int32(32)) {
		goto L500
	} else {
		goto L516
	}
L514:
	;
	goto L515
L515:
	;
	if base.Ui32(int32(33)) < base.Ui32(v1745) {
		goto L517
	} else {
		goto L518
	}
L516:
	;
	v1883 = int32(-132)
	goto L484
L517:
	;
	v1883 = int32(-132)
	goto L484
L518:
	;
	goto L519
L519:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701)), 1, 1))) = uint8(v1745)
	v1780 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701)), 0, 1))) = uint8(v1780)
	v1860 = v1780
	goto L496
L520:
	;
	v1883 = int32(-132)
	goto L484
L521:
	;
	v1813 = v1811 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701)), 1, 1))) = uint8(v1813)
	v1818 = v1797
	v1823 = v1811
	goto L527
L522:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v1750) {
		v1811 = int32(3)
		goto L521
	} else {
		goto L523
	}
L523:
	;
	if base.Ui32(v1750) < base.Ui32(int32(256)) {
		goto L524
	} else {
		goto L525
	}
L524:
	;
	v1810 = int32(1)
	goto L526
L525:
	;
	v1810 = int32(2)
	goto L526
L526:
	;
	v1811 = v1810
	goto L521
L527:
	;
	v1825 = int32(255)
	v1831 = int32(base.Ui32(v1750) >> (uint(v1823&v1825<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701+v1818)), 0, 1))) = uint8(v1831)
	v1833 = int32(1)
	v1834 = v1818 + v1833
	v1836 = v1823 - v1833
	if v1836&v1825 != 0 {
		v1818 = v1834
		v1823 = v1836
		goto L527
	} else {
		goto L529
	}
L528:
	;
	if int32(0) <= v1725 {
		v1860 = v1796
		goto L496
	} else {
		goto L530
	}
L529:
	;
	goto L528
L530:
	;
	v1844 = v1834
	v1848 = v1796
	goto L497
L531:
	;
	base.MemoryCopy(m, v1701+v1860, v1716, v1745)
	goto L533
L532:
	;
	goto L533
L533:
	;
	v1870 = v1860 - v1717
	goto L485
L534:
	;
	if v1697 == int32(0) {
		goto L537
	} else {
		goto L538
	}
L535:
	;
	v1910 = v1698
	goto L536
L536:
	;
	m.G0 = v1701 + int32(48)
	v1928 = v1910 + v1696
	goto L1
L537:
	;
	v1910 = v1883 + int32(9)
	goto L536
L538:
	;
	v1889 = v1883 << (uint(int32(8)) % 32)
	v1891 = v1889 + int32(1840)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1697)), 0, 2))) = uint16(v1891)
	v1894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15940980, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1697)), 2, 4))) = v1894
	v1897 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15940984, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1697)), 6, 1))) = uint8(v1897)
	v1900 = v1889 | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1697)), 7, 2))) = uint16(v1900)
	if v1883 == int32(0) {
		goto L537
	} else {
		goto L539
	}
L539:
	;
	base.MemoryCopy(m, v1697+int32(9), v1701, v1883)
	goto L537
}
func F_wc_MakeCert_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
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
	v7 = int32(0)
	switch l3 - int32(11) {
	case 0:
		v28 = int32(0)
		v29 = l4
		v31 = v28
		v32 = v29
		v33 = int32(0)
		v35 = v31
		v36 = v32
		v37 = v33
		v38 = int32(0)
		v39 = v35
		v40 = v36
		v41 = v37
		v42 = v38
		v43 = F_MakeAnyCert(m, l0, l1, l2, v39, v41, l5, v40, v42, v7)
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			return v43
		}
	case 1:
		v31 = int32(0)
		v32 = v7
		v33 = l4
		v35 = v31
		v36 = v32
		v37 = v33
		v38 = int32(0)
		v39 = v35
		v40 = v36
		v41 = v37
		v42 = v38
		v43 = F_MakeAnyCert(m, l0, l1, l2, v39, v41, l5, v40, v42, v7)
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			return v43
		}
	case 2:
		v39 = l4
		v40 = v7
		v41 = v7
		v42 = v7
		v43 = F_MakeAnyCert(m, l0, l1, l2, v39, v41, l5, v40, v42, v7)
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			return v43
		}
	default:
		v26 = int32(0)
		v28 = v26
		v29 = v26
		v31 = v28
		v32 = v29
		v33 = int32(0)
		v35 = v31
		v36 = v32
		v37 = v33
		v38 = int32(0)
		v39 = v35
		v40 = v36
		v41 = v37
		v42 = v38
		v43 = F_MakeAnyCert(m, l0, l1, l2, v39, v41, l5, v40, v42, v7)
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			return v43
		}
	case 8:
		v35 = int32(0)
		v36 = v7
		v37 = v7
		v38 = l4
		v39 = v35
		v40 = v36
		v41 = v37
		v42 = v38
		v43 = F_MakeAnyCert(m, l0, l1, l2, v39, v41, l5, v40, v42, v7)
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			return v43
		}
	case 9:
		v17 = int32(0)
		v21 = F_MakeAnyCert(m, l0, l1, l2, v17, v17, l5, v17, v17, l4)
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			return v21
		}
	}
}
func F_wc_MakeSelfCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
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
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v17 = F_MakeAnyCert(m, l0, l1, l2, l3, v6, l4, v6, v6, v6)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 < int32(0) {
			v65 = v17
			m.G0 = v11 + int32(32)
			return v65
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2216, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = int64(0)
			v27, v27__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v11, int32(8), v27, v27__h)
			if v24 < int32(0) {
				v65 = v24
				m.G0 = v11 + int32(32)
				return v65
			} else {
				v33 = F_wolfSSL_Malloc(m, int32(1024))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v33
					if v33 == int32(0) {
						v65 = int32(-125)
						m.G0 = v11 + int32(32)
						return v65
					} else {
						v41 = int32(0)
						v43 = F_MakeSignature(m, v11+int32(4), l1, v24, v33, l3, v41, v41, l4, v23)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							if v43 < int32(0) {
								v54 = v43
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
								v56 = v55
								v57 = v54
							} else {
								if l2 < v24+v43+int32(12) {
									v54 = int32(-132)
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
									v56 = v55
									v57 = v54
								} else {
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
									v53 = F_AddSignature(m, l1, v24, v52, v43, v23)
									mBase = m.M
									v56 = v52
									v57 = v53
								}
							}
							if v56 == int32(0) {
								v65 = v57
								m.G0 = v11 + int32(32)
								return v65
							} else {
								F_wolfSSL_Free(m, v56)
								mBase = m.M
								v61 = m.ExcPending
								if v61 != 0 {
									return int32(0)
								} else {
									v65 = v57
									m.G0 = v11 + int32(32)
									return v65
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wc_PRF(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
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
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v799 int32
	_ = v799
	var v802 int32
	_ = v802
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v818 int32
	_ = v818
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v894 int32
	_ = v894
	var v898 int32
	_ = v898
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v911 int32
	_ = v911
	var v922 int32
	_ = v922
	var v927 int32
	_ = v927
	var v934 int32
	_ = v934
	var v938 int32
	_ = v938
	var v949 int32
	_ = v949
	var v954 int32
	_ = v954
	var v955, v955__h uint64
	_, _ = v955, v955__h
	var v964 int32
	_ = v964
	var v968 int32
	_ = v968
	var v979 int32
	_ = v979
	v13, v13__h = 0x0, 0x0
	v16 = m.G0
	v18 = v16 - int32(640)
	m.G0 = v18
	v20 = int32(-232)
	v22 = l6 - int32(1)
	if base.Ui32(int32(5)) < base.Ui32(v22) {
		v979 = v20
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v18 + int32(640)
	return v979
L2:
	;
	if int32(base.Ui32(int32(59))>>(uint(v22)%32))&int32(1) == int32(0) {
		v979 = v20
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(15988344))), 0, 1))))
	v34 = base.I32_div_u_s(l1, v33)
	v36 = l1 - v34*v33
	v37 = int32(0)
	v39 = v34 + base.B2i32(v36 != v37)
	if v39 == v37 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v979 = int32(-173)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(15988352)+v22)), 0, 1))))
	if v18 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v55 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v55 = int32(-173)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v50 = int32(0)
	base.MemoryFill(m, v18, v50, int32(552))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 544, 4))) = l7
	v55 = v50
	goto L7
L11:
	;
	v59 = F_wc_HmacSetKey_ex(m, v18, v46, l2, l3, int32(1))
	mBase = m.M
	goto L15
L12:
	;
	v949 = v55
	goto L13
L13:
	;
	v954 = base.AtomicFence(m)
	v955, v955__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v18, int32(608), v955, v955__h)
	base.Simd_p_v128_store(m, v18, int32(592), v13, v13__h)
	base.Simd_p_v128_store(m, v18, int32(576), v13, v13__h)
	base.Simd_p_v128_store(m, v18, int32(560), v13, v13__h)
	v964 = base.AtomicFence(m)
	base.MemoryFill(m, v18, int32(0), int32(552))
	v968 = base.AtomicFence(m)
	v979 = v949
	goto L1
L14:
	;
	if v18 != 0 {
		goto L375
	} else {
		goto L376
	}
L15:
	;
	if v59 != 0 {
		v922 = v59
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v61 = int32(-173)
	if v18 == int32(0) {
		v91 = v61
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v93 != 0 {
		v922 = v93
		goto L14
	} else {
		goto L35
	}
L18:
	;
	v93 = v91
	goto L17
L19:
	;
	if l5 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v65 = l4
	goto L22
L21:
	;
	v65 = int32(1)
	goto L22
L22:
	;
	if v65 == int32(0) {
		v91 = v61
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v68 = int32(0)
	if l5 == v68 {
		v91 = v68
		goto L18
	} else {
		goto L24
	}
L24:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))))
	if v71 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	v77 = F_HmacKeyHashUpdate(m, v74, v18, v18+int32(224))
	mBase = m.M
	if v77 != 0 {
		v91 = v77
		goto L18
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	switch v82 - int32(3) {
	case 0:
		goto L34
	case 1:
		goto L33
	case 2:
		goto L32
	case 3:
		goto L31
	case 4:
		goto L30
	case 5:
		goto L29
	default:
		v91 = int32(0)
		goto L18
	}
L28:
	;
	v78 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v78)
	goto L27
L29:
	;
	v90 = F_wc_Sha512Update(m, v18, l4, l5)
	mBase = m.M
	v91 = v90
	goto L18
L30:
	;
	v89 = F_wc_Sha512Update(m, v18, l4, l5)
	mBase = m.M
	v93 = v89
	goto L17
L31:
	;
	v88 = F_wc_Sha256Update(m, v18, l4, l5)
	mBase = m.M
	v93 = v88
	goto L17
L32:
	;
	v87 = F_wc_Sha256Update(m, v18, l4, l5)
	mBase = m.M
	v93 = v87
	goto L17
L33:
	;
	v86 = F_wc_ShaUpdate(m, v18, l4, l5)
	mBase = m.M
	v93 = v86
	goto L17
L34:
	;
	v85 = F_wc_Md5Update(m, v18, l4, l5)
	mBase = m.M
	v93 = v85
	goto L17
L35:
	;
	v95 = v18 + int32(560)
	v98 = int32(-173)
	if v18 == int32(0) {
		v183 = v98
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v183 != 0 {
		v922 = v183
		goto L14
	} else {
		goto L70
	}
L37:
	;
	goto L36
L38:
	;
	if v95 == int32(0) {
		v183 = v98
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))))
	if v103 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	v109 = F_HmacKeyHashUpdate(m, v106, v18, v18+int32(224))
	mBase = m.M
	if v109 != 0 {
		v183 = v109
		goto L37
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	switch v114 - int32(3) {
	case 0:
		goto L50
	case 1:
		goto L49
	case 2:
		goto L48
	case 3:
		goto L47
	case 4:
		goto L46
	case 5:
		goto L45
	default:
		v183 = int32(-173)
		goto L37
	}
L43:
	;
	v110 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v110)
	goto L42
L44:
	;
	if v179 != 0 {
		v183 = v179
		goto L37
	} else {
		goto L69
	}
L45:
	;
	v168 = v18 + int32(480)
	v169 = F_wc_Sha512Final(m, v18, v168)
	mBase = m.M
	if v169 != 0 {
		v183 = v169
		goto L37
	} else {
		goto L66
	}
L46:
	;
	v158 = v18 + int32(480)
	v159 = F_wc_Sha384Final(m, v18, v158)
	mBase = m.M
	if v159 != 0 {
		v183 = v159
		goto L37
	} else {
		goto L63
	}
L47:
	;
	v148 = v18 + int32(480)
	v149 = F_wc_Sha256Final(m, v18, v148)
	mBase = m.M
	if v149 != 0 {
		v183 = v149
		goto L37
	} else {
		goto L60
	}
L48:
	;
	v138 = v18 + int32(480)
	v139 = F_wc_Sha224Final(m, v18, v138)
	mBase = m.M
	if v139 != 0 {
		v183 = v139
		goto L37
	} else {
		goto L57
	}
L49:
	;
	v128 = v18 + int32(480)
	v129 = F_wc_ShaFinal(m, v18, v128)
	mBase = m.M
	if v129 != 0 {
		v183 = v129
		goto L37
	} else {
		goto L54
	}
L50:
	;
	v118 = v18 + int32(480)
	v119 = F_wc_Md5Final(m, v18, v118)
	mBase = m.M
	if v119 != 0 {
		v183 = v119
		goto L37
	} else {
		goto L51
	}
L51:
	;
	v123 = F_wc_Md5Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v123 != 0 {
		v183 = v123
		goto L37
	} else {
		goto L52
	}
L52:
	;
	v125 = F_wc_Md5Update(m, v18, v118, int32(16))
	mBase = m.M
	if v125 != 0 {
		v183 = v125
		goto L37
	} else {
		goto L53
	}
L53:
	;
	v126 = F_wc_Md5Final(m, v18, v95)
	mBase = m.M
	v179 = v126
	goto L44
L54:
	;
	v133 = F_wc_ShaUpdate(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v133 != 0 {
		v183 = v133
		goto L37
	} else {
		goto L55
	}
L55:
	;
	v135 = F_wc_ShaUpdate(m, v18, v128, int32(20))
	mBase = m.M
	if v135 != 0 {
		v183 = v135
		goto L37
	} else {
		goto L56
	}
L56:
	;
	v136 = F_wc_ShaFinal(m, v18, v95)
	mBase = m.M
	v179 = v136
	goto L44
L57:
	;
	v143 = F_wc_Sha256Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v143 != 0 {
		v183 = v143
		goto L37
	} else {
		goto L58
	}
L58:
	;
	v145 = F_wc_Sha256Update(m, v18, v138, int32(28))
	mBase = m.M
	if v145 != 0 {
		v183 = v145
		goto L37
	} else {
		goto L59
	}
L59:
	;
	v146 = F_wc_Sha224Final(m, v18, v95)
	mBase = m.M
	v179 = v146
	goto L44
L60:
	;
	v153 = F_wc_Sha256Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v153 != 0 {
		v183 = v153
		goto L37
	} else {
		goto L61
	}
L61:
	;
	v155 = F_wc_Sha256Update(m, v18, v148, int32(32))
	mBase = m.M
	if v155 != 0 {
		v183 = v155
		goto L37
	} else {
		goto L62
	}
L62:
	;
	v156 = F_wc_Sha256Final(m, v18, v95)
	mBase = m.M
	v179 = v156
	goto L44
L63:
	;
	v163 = F_wc_Sha512Update(m, v18, v18+int32(352), int32(128))
	mBase = m.M
	if v163 != 0 {
		v183 = v163
		goto L37
	} else {
		goto L64
	}
L64:
	;
	v165 = F_wc_Sha512Update(m, v18, v158, int32(48))
	mBase = m.M
	if v165 != 0 {
		v183 = v165
		goto L37
	} else {
		goto L65
	}
L65:
	;
	v166 = F_wc_Sha384Final(m, v18, v95)
	mBase = m.M
	v179 = v166
	goto L44
L66:
	;
	v173 = F_wc_Sha512Update(m, v18, v18+int32(352), int32(128))
	mBase = m.M
	if v173 != 0 {
		v183 = v173
		goto L37
	} else {
		goto L67
	}
L67:
	;
	v175 = F_wc_Sha512Update(m, v18, v168, int32(64))
	mBase = m.M
	if v175 != 0 {
		v183 = v175
		goto L37
	} else {
		goto L68
	}
L68:
	;
	v176 = F_wc_Sha512Final(m, v18, v95)
	mBase = m.M
	v179 = v176
	goto L44
L69:
	;
	v180 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v180)
	v183 = v180
	goto L37
L70:
	;
	if v36 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v187 = l0
	v188 = v39
	goto L74
L72:
	;
	goto L73
L73:
	;
	v496 = v39
	v501 = v39 - int32(1)
	v503 = int32(0)
	goto L204
L74:
	;
	v203 = v18 + int32(560)
	v205 = int32(-173)
	if v18 == int32(0) {
		v235 = v205
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v237 != 0 {
		v922 = v237
		goto L14
	} else {
		goto L94
	}
L77:
	;
	v237 = v235
	goto L76
L78:
	;
	if v33 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v209 = v203
	goto L81
L80:
	;
	v209 = int32(1)
	goto L81
L81:
	;
	if v209 == int32(0) {
		v235 = v205
		goto L77
	} else {
		goto L82
	}
L82:
	;
	v212 = int32(0)
	if v33 == v212 {
		v235 = v212
		goto L77
	} else {
		goto L83
	}
L83:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))))
	if v215 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	v221 = F_HmacKeyHashUpdate(m, v218, v18, v18+int32(224))
	mBase = m.M
	if v221 != 0 {
		v235 = v221
		goto L77
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	switch v226 - int32(3) {
	case 0:
		goto L93
	case 1:
		goto L92
	case 2:
		goto L91
	case 3:
		goto L90
	case 4:
		goto L89
	case 5:
		goto L88
	default:
		v235 = int32(0)
		goto L77
	}
L87:
	;
	v222 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v222)
	goto L86
L88:
	;
	v234 = F_wc_Sha512Update(m, v18, v203, v33)
	mBase = m.M
	v235 = v234
	goto L77
L89:
	;
	v233 = F_wc_Sha512Update(m, v18, v203, v33)
	mBase = m.M
	v237 = v233
	goto L76
L90:
	;
	v232 = F_wc_Sha256Update(m, v18, v203, v33)
	mBase = m.M
	v237 = v232
	goto L76
L91:
	;
	v231 = F_wc_Sha256Update(m, v18, v203, v33)
	mBase = m.M
	v237 = v231
	goto L76
L92:
	;
	v230 = F_wc_ShaUpdate(m, v18, v203, v33)
	mBase = m.M
	v237 = v230
	goto L76
L93:
	;
	v229 = F_wc_Md5Update(m, v18, v203, v33)
	mBase = m.M
	v237 = v229
	goto L76
L94:
	;
	v239 = int32(-173)
	if v18 == int32(0) {
		v269 = v239
		goto L96
	} else {
		goto L97
	}
L95:
	;
	if v271 != 0 {
		v922 = v271
		goto L14
	} else {
		goto L113
	}
L96:
	;
	v271 = v269
	goto L95
L97:
	;
	if l5 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v243 = l4
	goto L100
L99:
	;
	v243 = int32(1)
	goto L100
L100:
	;
	if v243 == int32(0) {
		v269 = v239
		goto L96
	} else {
		goto L101
	}
L101:
	;
	v246 = int32(0)
	if l5 == v246 {
		v269 = v246
		goto L96
	} else {
		goto L102
	}
L102:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))))
	if v249 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	v255 = F_HmacKeyHashUpdate(m, v252, v18, v18+int32(224))
	mBase = m.M
	if v255 != 0 {
		v269 = v255
		goto L96
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	switch v260 - int32(3) {
	case 0:
		goto L112
	case 1:
		goto L111
	case 2:
		goto L110
	case 3:
		goto L109
	case 4:
		goto L108
	case 5:
		goto L107
	default:
		v269 = int32(0)
		goto L96
	}
L106:
	;
	v256 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v256)
	goto L105
L107:
	;
	v268 = F_wc_Sha512Update(m, v18, l4, l5)
	mBase = m.M
	v269 = v268
	goto L96
L108:
	;
	v267 = F_wc_Sha512Update(m, v18, l4, l5)
	mBase = m.M
	v271 = v267
	goto L95
L109:
	;
	v266 = F_wc_Sha256Update(m, v18, l4, l5)
	mBase = m.M
	v271 = v266
	goto L95
L110:
	;
	v265 = F_wc_Sha256Update(m, v18, l4, l5)
	mBase = m.M
	v271 = v265
	goto L95
L111:
	;
	v264 = F_wc_ShaUpdate(m, v18, l4, l5)
	mBase = m.M
	v271 = v264
	goto L95
L112:
	;
	v263 = F_wc_Md5Update(m, v18, l4, l5)
	mBase = m.M
	v271 = v263
	goto L95
L113:
	;
	v274 = int32(-173)
	if v18 == int32(0) {
		v359 = v274
		goto L115
	} else {
		goto L116
	}
L114:
	;
	if v359 != 0 {
		v922 = v359
		goto L14
	} else {
		goto L148
	}
L115:
	;
	goto L114
L116:
	;
	if v187 == int32(0) {
		v359 = v274
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))))
	if v279 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	v285 = F_HmacKeyHashUpdate(m, v282, v18, v18+int32(224))
	mBase = m.M
	if v285 != 0 {
		v359 = v285
		goto L115
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	switch v290 - int32(3) {
	case 0:
		goto L128
	case 1:
		goto L127
	case 2:
		goto L126
	case 3:
		goto L125
	case 4:
		goto L124
	case 5:
		goto L123
	default:
		v359 = int32(-173)
		goto L115
	}
L121:
	;
	v286 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v286)
	goto L120
L122:
	;
	if v355 != 0 {
		v359 = v355
		goto L115
	} else {
		goto L147
	}
L123:
	;
	v344 = v18 + int32(480)
	v345 = F_wc_Sha512Final(m, v18, v344)
	mBase = m.M
	if v345 != 0 {
		v359 = v345
		goto L115
	} else {
		goto L144
	}
L124:
	;
	v334 = v18 + int32(480)
	v335 = F_wc_Sha384Final(m, v18, v334)
	mBase = m.M
	if v335 != 0 {
		v359 = v335
		goto L115
	} else {
		goto L141
	}
L125:
	;
	v324 = v18 + int32(480)
	v325 = F_wc_Sha256Final(m, v18, v324)
	mBase = m.M
	if v325 != 0 {
		v359 = v325
		goto L115
	} else {
		goto L138
	}
L126:
	;
	v314 = v18 + int32(480)
	v315 = F_wc_Sha224Final(m, v18, v314)
	mBase = m.M
	if v315 != 0 {
		v359 = v315
		goto L115
	} else {
		goto L135
	}
L127:
	;
	v304 = v18 + int32(480)
	v305 = F_wc_ShaFinal(m, v18, v304)
	mBase = m.M
	if v305 != 0 {
		v359 = v305
		goto L115
	} else {
		goto L132
	}
L128:
	;
	v294 = v18 + int32(480)
	v295 = F_wc_Md5Final(m, v18, v294)
	mBase = m.M
	if v295 != 0 {
		v359 = v295
		goto L115
	} else {
		goto L129
	}
L129:
	;
	v299 = F_wc_Md5Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v299 != 0 {
		v359 = v299
		goto L115
	} else {
		goto L130
	}
L130:
	;
	v301 = F_wc_Md5Update(m, v18, v294, int32(16))
	mBase = m.M
	if v301 != 0 {
		v359 = v301
		goto L115
	} else {
		goto L131
	}
L131:
	;
	v302 = F_wc_Md5Final(m, v18, v187)
	mBase = m.M
	v355 = v302
	goto L122
L132:
	;
	v309 = F_wc_ShaUpdate(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v309 != 0 {
		v359 = v309
		goto L115
	} else {
		goto L133
	}
L133:
	;
	v311 = F_wc_ShaUpdate(m, v18, v304, int32(20))
	mBase = m.M
	if v311 != 0 {
		v359 = v311
		goto L115
	} else {
		goto L134
	}
L134:
	;
	v312 = F_wc_ShaFinal(m, v18, v187)
	mBase = m.M
	v355 = v312
	goto L122
L135:
	;
	v319 = F_wc_Sha256Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v319 != 0 {
		v359 = v319
		goto L115
	} else {
		goto L136
	}
L136:
	;
	v321 = F_wc_Sha256Update(m, v18, v314, int32(28))
	mBase = m.M
	if v321 != 0 {
		v359 = v321
		goto L115
	} else {
		goto L137
	}
L137:
	;
	v322 = F_wc_Sha224Final(m, v18, v187)
	mBase = m.M
	v355 = v322
	goto L122
L138:
	;
	v329 = F_wc_Sha256Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v329 != 0 {
		v359 = v329
		goto L115
	} else {
		goto L139
	}
L139:
	;
	v331 = F_wc_Sha256Update(m, v18, v324, int32(32))
	mBase = m.M
	if v331 != 0 {
		v359 = v331
		goto L115
	} else {
		goto L140
	}
L140:
	;
	v332 = F_wc_Sha256Final(m, v18, v187)
	mBase = m.M
	v355 = v332
	goto L122
L141:
	;
	v339 = F_wc_Sha512Update(m, v18, v18+int32(352), int32(128))
	mBase = m.M
	if v339 != 0 {
		v359 = v339
		goto L115
	} else {
		goto L142
	}
L142:
	;
	v341 = F_wc_Sha512Update(m, v18, v334, int32(48))
	mBase = m.M
	if v341 != 0 {
		v359 = v341
		goto L115
	} else {
		goto L143
	}
L143:
	;
	v342 = F_wc_Sha384Final(m, v18, v187)
	mBase = m.M
	v355 = v342
	goto L122
L144:
	;
	v349 = F_wc_Sha512Update(m, v18, v18+int32(352), int32(128))
	mBase = m.M
	if v349 != 0 {
		v359 = v349
		goto L115
	} else {
		goto L145
	}
L145:
	;
	v351 = F_wc_Sha512Update(m, v18, v344, int32(64))
	mBase = m.M
	if v351 != 0 {
		v359 = v351
		goto L115
	} else {
		goto L146
	}
L146:
	;
	v352 = F_wc_Sha512Final(m, v18, v187)
	mBase = m.M
	v355 = v352
	goto L122
L147:
	;
	v356 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v356)
	v359 = v356
	goto L115
L148:
	;
	v362 = v18 + int32(560)
	v364 = int32(-173)
	if v18 == int32(0) {
		v394 = v364
		goto L150
	} else {
		goto L151
	}
L149:
	;
	if v396 != 0 {
		v922 = v396
		goto L14
	} else {
		goto L167
	}
L150:
	;
	v396 = v394
	goto L149
L151:
	;
	if v33 != 0 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v368 = v362
	goto L154
L153:
	;
	v368 = int32(1)
	goto L154
L154:
	;
	if v368 == int32(0) {
		v394 = v364
		goto L150
	} else {
		goto L155
	}
L155:
	;
	v371 = int32(0)
	if v33 == v371 {
		v394 = v371
		goto L150
	} else {
		goto L156
	}
L156:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))))
	if v374 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	v380 = F_HmacKeyHashUpdate(m, v377, v18, v18+int32(224))
	mBase = m.M
	if v380 != 0 {
		v394 = v380
		goto L150
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	switch v385 - int32(3) {
	case 0:
		goto L166
	case 1:
		goto L165
	case 2:
		goto L164
	case 3:
		goto L163
	case 4:
		goto L162
	case 5:
		goto L161
	default:
		v394 = int32(0)
		goto L150
	}
L160:
	;
	v381 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v381)
	goto L159
L161:
	;
	v393 = F_wc_Sha512Update(m, v18, v362, v33)
	mBase = m.M
	v394 = v393
	goto L150
L162:
	;
	v392 = F_wc_Sha512Update(m, v18, v362, v33)
	mBase = m.M
	v396 = v392
	goto L149
L163:
	;
	v391 = F_wc_Sha256Update(m, v18, v362, v33)
	mBase = m.M
	v396 = v391
	goto L149
L164:
	;
	v390 = F_wc_Sha256Update(m, v18, v362, v33)
	mBase = m.M
	v396 = v390
	goto L149
L165:
	;
	v389 = F_wc_ShaUpdate(m, v18, v362, v33)
	mBase = m.M
	v396 = v389
	goto L149
L166:
	;
	v388 = F_wc_Md5Update(m, v18, v362, v33)
	mBase = m.M
	v396 = v388
	goto L149
L167:
	;
	v398 = v18 + int32(560)
	v401 = int32(-173)
	if v18 == int32(0) {
		v486 = v401
		goto L169
	} else {
		goto L170
	}
L168:
	;
	if v486 != 0 {
		v922 = v486
		goto L14
	} else {
		goto L202
	}
L169:
	;
	goto L168
L170:
	;
	if v398 == int32(0) {
		v486 = v401
		goto L169
	} else {
		goto L171
	}
L171:
	;
	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))))
	if v406 == int32(0) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	v412 = F_HmacKeyHashUpdate(m, v409, v18, v18+int32(224))
	mBase = m.M
	if v412 != 0 {
		v486 = v412
		goto L169
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	switch v417 - int32(3) {
	case 0:
		goto L182
	case 1:
		goto L181
	case 2:
		goto L180
	case 3:
		goto L179
	case 4:
		goto L178
	case 5:
		goto L177
	default:
		v486 = int32(-173)
		goto L169
	}
L175:
	;
	v413 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v413)
	goto L174
L176:
	;
	if v482 != 0 {
		v486 = v482
		goto L169
	} else {
		goto L201
	}
L177:
	;
	v471 = v18 + int32(480)
	v472 = F_wc_Sha512Final(m, v18, v471)
	mBase = m.M
	if v472 != 0 {
		v486 = v472
		goto L169
	} else {
		goto L198
	}
L178:
	;
	v461 = v18 + int32(480)
	v462 = F_wc_Sha384Final(m, v18, v461)
	mBase = m.M
	if v462 != 0 {
		v486 = v462
		goto L169
	} else {
		goto L195
	}
L179:
	;
	v451 = v18 + int32(480)
	v452 = F_wc_Sha256Final(m, v18, v451)
	mBase = m.M
	if v452 != 0 {
		v486 = v452
		goto L169
	} else {
		goto L192
	}
L180:
	;
	v441 = v18 + int32(480)
	v442 = F_wc_Sha224Final(m, v18, v441)
	mBase = m.M
	if v442 != 0 {
		v486 = v442
		goto L169
	} else {
		goto L189
	}
L181:
	;
	v431 = v18 + int32(480)
	v432 = F_wc_ShaFinal(m, v18, v431)
	mBase = m.M
	if v432 != 0 {
		v486 = v432
		goto L169
	} else {
		goto L186
	}
L182:
	;
	v421 = v18 + int32(480)
	v422 = F_wc_Md5Final(m, v18, v421)
	mBase = m.M
	if v422 != 0 {
		v486 = v422
		goto L169
	} else {
		goto L183
	}
L183:
	;
	v426 = F_wc_Md5Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v426 != 0 {
		v486 = v426
		goto L169
	} else {
		goto L184
	}
L184:
	;
	v428 = F_wc_Md5Update(m, v18, v421, int32(16))
	mBase = m.M
	if v428 != 0 {
		v486 = v428
		goto L169
	} else {
		goto L185
	}
L185:
	;
	v429 = F_wc_Md5Final(m, v18, v398)
	mBase = m.M
	v482 = v429
	goto L176
L186:
	;
	v436 = F_wc_ShaUpdate(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v436 != 0 {
		v486 = v436
		goto L169
	} else {
		goto L187
	}
L187:
	;
	v438 = F_wc_ShaUpdate(m, v18, v431, int32(20))
	mBase = m.M
	if v438 != 0 {
		v486 = v438
		goto L169
	} else {
		goto L188
	}
L188:
	;
	v439 = F_wc_ShaFinal(m, v18, v398)
	mBase = m.M
	v482 = v439
	goto L176
L189:
	;
	v446 = F_wc_Sha256Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v446 != 0 {
		v486 = v446
		goto L169
	} else {
		goto L190
	}
L190:
	;
	v448 = F_wc_Sha256Update(m, v18, v441, int32(28))
	mBase = m.M
	if v448 != 0 {
		v486 = v448
		goto L169
	} else {
		goto L191
	}
L191:
	;
	v449 = F_wc_Sha224Final(m, v18, v398)
	mBase = m.M
	v482 = v449
	goto L176
L192:
	;
	v456 = F_wc_Sha256Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v456 != 0 {
		v486 = v456
		goto L169
	} else {
		goto L193
	}
L193:
	;
	v458 = F_wc_Sha256Update(m, v18, v451, int32(32))
	mBase = m.M
	if v458 != 0 {
		v486 = v458
		goto L169
	} else {
		goto L194
	}
L194:
	;
	v459 = F_wc_Sha256Final(m, v18, v398)
	mBase = m.M
	v482 = v459
	goto L176
L195:
	;
	v466 = F_wc_Sha512Update(m, v18, v18+int32(352), int32(128))
	mBase = m.M
	if v466 != 0 {
		v486 = v466
		goto L169
	} else {
		goto L196
	}
L196:
	;
	v468 = F_wc_Sha512Update(m, v18, v461, int32(48))
	mBase = m.M
	if v468 != 0 {
		v486 = v468
		goto L169
	} else {
		goto L197
	}
L197:
	;
	v469 = F_wc_Sha384Final(m, v18, v398)
	mBase = m.M
	v482 = v469
	goto L176
L198:
	;
	v476 = F_wc_Sha512Update(m, v18, v18+int32(352), int32(128))
	mBase = m.M
	if v476 != 0 {
		v486 = v476
		goto L169
	} else {
		goto L199
	}
L199:
	;
	v478 = F_wc_Sha512Update(m, v18, v471, int32(64))
	mBase = m.M
	if v478 != 0 {
		v486 = v478
		goto L169
	} else {
		goto L200
	}
L200:
	;
	v479 = F_wc_Sha512Final(m, v18, v398)
	mBase = m.M
	v482 = v479
	goto L176
L201:
	;
	v483 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v483)
	v486 = v483
	goto L169
L202:
	;
	v491 = v188 - int32(1)
	if v491 != 0 {
		v187 = v187 + v33
		v188 = v491
		goto L74
	} else {
		goto L203
	}
L203:
	;
	v922 = int32(0)
	goto L14
L204:
	;
	v511 = v18 + int32(560)
	v513 = int32(-173)
	if v18 == int32(0) {
		v543 = v513
		goto L207
	} else {
		goto L208
	}
L205:
	;
	v922 = int32(0)
	goto L14
L206:
	;
	if v545 != 0 {
		v922 = v545
		goto L14
	} else {
		goto L224
	}
L207:
	;
	v545 = v543
	goto L206
L208:
	;
	if v33 != 0 {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v517 = v511
	goto L211
L210:
	;
	v517 = int32(1)
	goto L211
L211:
	;
	if v517 == int32(0) {
		v543 = v513
		goto L207
	} else {
		goto L212
	}
L212:
	;
	v520 = int32(0)
	if v33 == v520 {
		v543 = v520
		goto L207
	} else {
		goto L213
	}
L213:
	;
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))))
	if v523 == int32(0) {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	v529 = F_HmacKeyHashUpdate(m, v526, v18, v18+int32(224))
	mBase = m.M
	if v529 != 0 {
		v543 = v529
		goto L207
	} else {
		goto L217
	}
L215:
	;
	goto L216
L216:
	;
	v534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	switch v534 - int32(3) {
	case 0:
		goto L223
	case 1:
		goto L222
	case 2:
		goto L221
	case 3:
		goto L220
	case 4:
		goto L219
	case 5:
		goto L218
	default:
		v543 = int32(0)
		goto L207
	}
L217:
	;
	v530 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v530)
	goto L216
L218:
	;
	v542 = F_wc_Sha512Update(m, v18, v511, v33)
	mBase = m.M
	v543 = v542
	goto L207
L219:
	;
	v541 = F_wc_Sha512Update(m, v18, v511, v33)
	mBase = m.M
	v545 = v541
	goto L206
L220:
	;
	v540 = F_wc_Sha256Update(m, v18, v511, v33)
	mBase = m.M
	v545 = v540
	goto L206
L221:
	;
	v539 = F_wc_Sha256Update(m, v18, v511, v33)
	mBase = m.M
	v545 = v539
	goto L206
L222:
	;
	v538 = F_wc_ShaUpdate(m, v18, v511, v33)
	mBase = m.M
	v545 = v538
	goto L206
L223:
	;
	v537 = F_wc_Md5Update(m, v18, v511, v33)
	mBase = m.M
	v545 = v537
	goto L206
L224:
	;
	v547 = int32(-173)
	if v18 == int32(0) {
		v577 = v547
		goto L226
	} else {
		goto L227
	}
L225:
	;
	if v579 != 0 {
		v922 = v579
		goto L14
	} else {
		goto L243
	}
L226:
	;
	v579 = v577
	goto L225
L227:
	;
	if l5 != 0 {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v551 = l4
	goto L230
L229:
	;
	v551 = int32(1)
	goto L230
L230:
	;
	if v551 == int32(0) {
		v577 = v547
		goto L226
	} else {
		goto L231
	}
L231:
	;
	v554 = int32(0)
	if l5 == v554 {
		v577 = v554
		goto L226
	} else {
		goto L232
	}
L232:
	;
	v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))))
	if v557 == int32(0) {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	v563 = F_HmacKeyHashUpdate(m, v560, v18, v18+int32(224))
	mBase = m.M
	if v563 != 0 {
		v577 = v563
		goto L226
	} else {
		goto L236
	}
L234:
	;
	goto L235
L235:
	;
	v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	switch v568 - int32(3) {
	case 0:
		goto L242
	case 1:
		goto L241
	case 2:
		goto L240
	case 3:
		goto L239
	case 4:
		goto L238
	case 5:
		goto L237
	default:
		v577 = int32(0)
		goto L226
	}
L236:
	;
	v564 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v564)
	goto L235
L237:
	;
	v576 = F_wc_Sha512Update(m, v18, l4, l5)
	mBase = m.M
	v577 = v576
	goto L226
L238:
	;
	v575 = F_wc_Sha512Update(m, v18, l4, l5)
	mBase = m.M
	v579 = v575
	goto L225
L239:
	;
	v574 = F_wc_Sha256Update(m, v18, l4, l5)
	mBase = m.M
	v579 = v574
	goto L225
L240:
	;
	v573 = F_wc_Sha256Update(m, v18, l4, l5)
	mBase = m.M
	v579 = v573
	goto L225
L241:
	;
	v572 = F_wc_ShaUpdate(m, v18, l4, l5)
	mBase = m.M
	v579 = v572
	goto L225
L242:
	;
	v571 = F_wc_Md5Update(m, v18, l4, l5)
	mBase = m.M
	v579 = v571
	goto L225
L243:
	;
	if v501 != 0 {
		goto L245
	} else {
		goto L246
	}
L244:
	;
	v907 = int32(1)
	v911 = v496 - v907
	if v911 != 0 {
		v496 = v911
		v501 = v501 - v907
		v503 = v905
		goto L204
	} else {
		goto L373
	}
L245:
	;
	v580 = l0 + v503
	v583 = int32(-173)
	if v18 == int32(0) {
		v668 = v583
		goto L249
	} else {
		goto L250
	}
L246:
	;
	goto L247
L247:
	;
	v799 = v18 + int32(560)
	v802 = int32(-173)
	if v18 == int32(0) {
		v887 = v802
		goto L338
	} else {
		goto L339
	}
L248:
	;
	if v668 != 0 {
		v922 = v668
		goto L14
	} else {
		goto L282
	}
L249:
	;
	goto L248
L250:
	;
	if v580 == int32(0) {
		v668 = v583
		goto L249
	} else {
		goto L251
	}
L251:
	;
	v588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))))
	if v588 == int32(0) {
		goto L252
	} else {
		goto L253
	}
L252:
	;
	v591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	v594 = F_HmacKeyHashUpdate(m, v591, v18, v18+int32(224))
	mBase = m.M
	if v594 != 0 {
		v668 = v594
		goto L249
	} else {
		goto L255
	}
L253:
	;
	goto L254
L254:
	;
	v599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	switch v599 - int32(3) {
	case 0:
		goto L262
	case 1:
		goto L261
	case 2:
		goto L260
	case 3:
		goto L259
	case 4:
		goto L258
	case 5:
		goto L257
	default:
		v668 = int32(-173)
		goto L249
	}
L255:
	;
	v595 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v595)
	goto L254
L256:
	;
	if v664 != 0 {
		v668 = v664
		goto L249
	} else {
		goto L281
	}
L257:
	;
	v653 = v18 + int32(480)
	v654 = F_wc_Sha512Final(m, v18, v653)
	mBase = m.M
	if v654 != 0 {
		v668 = v654
		goto L249
	} else {
		goto L278
	}
L258:
	;
	v643 = v18 + int32(480)
	v644 = F_wc_Sha384Final(m, v18, v643)
	mBase = m.M
	if v644 != 0 {
		v668 = v644
		goto L249
	} else {
		goto L275
	}
L259:
	;
	v633 = v18 + int32(480)
	v634 = F_wc_Sha256Final(m, v18, v633)
	mBase = m.M
	if v634 != 0 {
		v668 = v634
		goto L249
	} else {
		goto L272
	}
L260:
	;
	v623 = v18 + int32(480)
	v624 = F_wc_Sha224Final(m, v18, v623)
	mBase = m.M
	if v624 != 0 {
		v668 = v624
		goto L249
	} else {
		goto L269
	}
L261:
	;
	v613 = v18 + int32(480)
	v614 = F_wc_ShaFinal(m, v18, v613)
	mBase = m.M
	if v614 != 0 {
		v668 = v614
		goto L249
	} else {
		goto L266
	}
L262:
	;
	v603 = v18 + int32(480)
	v604 = F_wc_Md5Final(m, v18, v603)
	mBase = m.M
	if v604 != 0 {
		v668 = v604
		goto L249
	} else {
		goto L263
	}
L263:
	;
	v608 = F_wc_Md5Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v608 != 0 {
		v668 = v608
		goto L249
	} else {
		goto L264
	}
L264:
	;
	v610 = F_wc_Md5Update(m, v18, v603, int32(16))
	mBase = m.M
	if v610 != 0 {
		v668 = v610
		goto L249
	} else {
		goto L265
	}
L265:
	;
	v611 = F_wc_Md5Final(m, v18, v580)
	mBase = m.M
	v664 = v611
	goto L256
L266:
	;
	v618 = F_wc_ShaUpdate(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v618 != 0 {
		v668 = v618
		goto L249
	} else {
		goto L267
	}
L267:
	;
	v620 = F_wc_ShaUpdate(m, v18, v613, int32(20))
	mBase = m.M
	if v620 != 0 {
		v668 = v620
		goto L249
	} else {
		goto L268
	}
L268:
	;
	v621 = F_wc_ShaFinal(m, v18, v580)
	mBase = m.M
	v664 = v621
	goto L256
L269:
	;
	v628 = F_wc_Sha256Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v628 != 0 {
		v668 = v628
		goto L249
	} else {
		goto L270
	}
L270:
	;
	v630 = F_wc_Sha256Update(m, v18, v623, int32(28))
	mBase = m.M
	if v630 != 0 {
		v668 = v630
		goto L249
	} else {
		goto L271
	}
L271:
	;
	v631 = F_wc_Sha224Final(m, v18, v580)
	mBase = m.M
	v664 = v631
	goto L256
L272:
	;
	v638 = F_wc_Sha256Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v638 != 0 {
		v668 = v638
		goto L249
	} else {
		goto L273
	}
L273:
	;
	v640 = F_wc_Sha256Update(m, v18, v633, int32(32))
	mBase = m.M
	if v640 != 0 {
		v668 = v640
		goto L249
	} else {
		goto L274
	}
L274:
	;
	v641 = F_wc_Sha256Final(m, v18, v580)
	mBase = m.M
	v664 = v641
	goto L256
L275:
	;
	v648 = F_wc_Sha512Update(m, v18, v18+int32(352), int32(128))
	mBase = m.M
	if v648 != 0 {
		v668 = v648
		goto L249
	} else {
		goto L276
	}
L276:
	;
	v650 = F_wc_Sha512Update(m, v18, v643, int32(48))
	mBase = m.M
	if v650 != 0 {
		v668 = v650
		goto L249
	} else {
		goto L277
	}
L277:
	;
	v651 = F_wc_Sha384Final(m, v18, v580)
	mBase = m.M
	v664 = v651
	goto L256
L278:
	;
	v658 = F_wc_Sha512Update(m, v18, v18+int32(352), int32(128))
	mBase = m.M
	if v658 != 0 {
		v668 = v658
		goto L249
	} else {
		goto L279
	}
L279:
	;
	v660 = F_wc_Sha512Update(m, v18, v653, int32(64))
	mBase = m.M
	if v660 != 0 {
		v668 = v660
		goto L249
	} else {
		goto L280
	}
L280:
	;
	v661 = F_wc_Sha512Final(m, v18, v580)
	mBase = m.M
	v664 = v661
	goto L256
L281:
	;
	v665 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v665)
	v668 = v665
	goto L249
L282:
	;
	v671 = v18 + int32(560)
	v673 = int32(-173)
	if v18 == int32(0) {
		v703 = v673
		goto L284
	} else {
		goto L285
	}
L283:
	;
	if v705 != 0 {
		v922 = v705
		goto L14
	} else {
		goto L301
	}
L284:
	;
	v705 = v703
	goto L283
L285:
	;
	if v33 != 0 {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v677 = v671
	goto L288
L287:
	;
	v677 = int32(1)
	goto L288
L288:
	;
	if v677 == int32(0) {
		v703 = v673
		goto L284
	} else {
		goto L289
	}
L289:
	;
	v680 = int32(0)
	if v33 == v680 {
		v703 = v680
		goto L284
	} else {
		goto L290
	}
L290:
	;
	v683 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))))
	if v683 == int32(0) {
		goto L291
	} else {
		goto L292
	}
L291:
	;
	v686 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	v689 = F_HmacKeyHashUpdate(m, v686, v18, v18+int32(224))
	mBase = m.M
	if v689 != 0 {
		v703 = v689
		goto L284
	} else {
		goto L294
	}
L292:
	;
	goto L293
L293:
	;
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	switch v694 - int32(3) {
	case 0:
		goto L300
	case 1:
		goto L299
	case 2:
		goto L298
	case 3:
		goto L297
	case 4:
		goto L296
	case 5:
		goto L295
	default:
		v703 = int32(0)
		goto L284
	}
L294:
	;
	v690 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v690)
	goto L293
L295:
	;
	v702 = F_wc_Sha512Update(m, v18, v671, v33)
	mBase = m.M
	v703 = v702
	goto L284
L296:
	;
	v701 = F_wc_Sha512Update(m, v18, v671, v33)
	mBase = m.M
	v705 = v701
	goto L283
L297:
	;
	v700 = F_wc_Sha256Update(m, v18, v671, v33)
	mBase = m.M
	v705 = v700
	goto L283
L298:
	;
	v699 = F_wc_Sha256Update(m, v18, v671, v33)
	mBase = m.M
	v705 = v699
	goto L283
L299:
	;
	v698 = F_wc_ShaUpdate(m, v18, v671, v33)
	mBase = m.M
	v705 = v698
	goto L283
L300:
	;
	v697 = F_wc_Md5Update(m, v18, v671, v33)
	mBase = m.M
	v705 = v697
	goto L283
L301:
	;
	v707 = v18 + int32(560)
	v710 = int32(-173)
	if v18 == int32(0) {
		v795 = v710
		goto L303
	} else {
		goto L304
	}
L302:
	;
	if v795 != 0 {
		v922 = v795
		goto L14
	} else {
		goto L336
	}
L303:
	;
	goto L302
L304:
	;
	if v707 == int32(0) {
		v795 = v710
		goto L303
	} else {
		goto L305
	}
L305:
	;
	v715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))))
	if v715 == int32(0) {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v718 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	v721 = F_HmacKeyHashUpdate(m, v718, v18, v18+int32(224))
	mBase = m.M
	if v721 != 0 {
		v795 = v721
		goto L303
	} else {
		goto L309
	}
L307:
	;
	goto L308
L308:
	;
	v726 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	switch v726 - int32(3) {
	case 0:
		goto L316
	case 1:
		goto L315
	case 2:
		goto L314
	case 3:
		goto L313
	case 4:
		goto L312
	case 5:
		goto L311
	default:
		v795 = int32(-173)
		goto L303
	}
L309:
	;
	v722 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v722)
	goto L308
L310:
	;
	if v791 != 0 {
		v795 = v791
		goto L303
	} else {
		goto L335
	}
L311:
	;
	v780 = v18 + int32(480)
	v781 = F_wc_Sha512Final(m, v18, v780)
	mBase = m.M
	if v781 != 0 {
		v795 = v781
		goto L303
	} else {
		goto L332
	}
L312:
	;
	v770 = v18 + int32(480)
	v771 = F_wc_Sha384Final(m, v18, v770)
	mBase = m.M
	if v771 != 0 {
		v795 = v771
		goto L303
	} else {
		goto L329
	}
L313:
	;
	v760 = v18 + int32(480)
	v761 = F_wc_Sha256Final(m, v18, v760)
	mBase = m.M
	if v761 != 0 {
		v795 = v761
		goto L303
	} else {
		goto L326
	}
L314:
	;
	v750 = v18 + int32(480)
	v751 = F_wc_Sha224Final(m, v18, v750)
	mBase = m.M
	if v751 != 0 {
		v795 = v751
		goto L303
	} else {
		goto L323
	}
L315:
	;
	v740 = v18 + int32(480)
	v741 = F_wc_ShaFinal(m, v18, v740)
	mBase = m.M
	if v741 != 0 {
		v795 = v741
		goto L303
	} else {
		goto L320
	}
L316:
	;
	v730 = v18 + int32(480)
	v731 = F_wc_Md5Final(m, v18, v730)
	mBase = m.M
	if v731 != 0 {
		v795 = v731
		goto L303
	} else {
		goto L317
	}
L317:
	;
	v735 = F_wc_Md5Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v735 != 0 {
		v795 = v735
		goto L303
	} else {
		goto L318
	}
L318:
	;
	v737 = F_wc_Md5Update(m, v18, v730, int32(16))
	mBase = m.M
	if v737 != 0 {
		v795 = v737
		goto L303
	} else {
		goto L319
	}
L319:
	;
	v738 = F_wc_Md5Final(m, v18, v707)
	mBase = m.M
	v791 = v738
	goto L310
L320:
	;
	v745 = F_wc_ShaUpdate(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v745 != 0 {
		v795 = v745
		goto L303
	} else {
		goto L321
	}
L321:
	;
	v747 = F_wc_ShaUpdate(m, v18, v740, int32(20))
	mBase = m.M
	if v747 != 0 {
		v795 = v747
		goto L303
	} else {
		goto L322
	}
L322:
	;
	v748 = F_wc_ShaFinal(m, v18, v707)
	mBase = m.M
	v791 = v748
	goto L310
L323:
	;
	v755 = F_wc_Sha256Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v755 != 0 {
		v795 = v755
		goto L303
	} else {
		goto L324
	}
L324:
	;
	v757 = F_wc_Sha256Update(m, v18, v750, int32(28))
	mBase = m.M
	if v757 != 0 {
		v795 = v757
		goto L303
	} else {
		goto L325
	}
L325:
	;
	v758 = F_wc_Sha224Final(m, v18, v707)
	mBase = m.M
	v791 = v758
	goto L310
L326:
	;
	v765 = F_wc_Sha256Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v765 != 0 {
		v795 = v765
		goto L303
	} else {
		goto L327
	}
L327:
	;
	v767 = F_wc_Sha256Update(m, v18, v760, int32(32))
	mBase = m.M
	if v767 != 0 {
		v795 = v767
		goto L303
	} else {
		goto L328
	}
L328:
	;
	v768 = F_wc_Sha256Final(m, v18, v707)
	mBase = m.M
	v791 = v768
	goto L310
L329:
	;
	v775 = F_wc_Sha512Update(m, v18, v18+int32(352), int32(128))
	mBase = m.M
	if v775 != 0 {
		v795 = v775
		goto L303
	} else {
		goto L330
	}
L330:
	;
	v777 = F_wc_Sha512Update(m, v18, v770, int32(48))
	mBase = m.M
	if v777 != 0 {
		v795 = v777
		goto L303
	} else {
		goto L331
	}
L331:
	;
	v778 = F_wc_Sha384Final(m, v18, v707)
	mBase = m.M
	v791 = v778
	goto L310
L332:
	;
	v785 = F_wc_Sha512Update(m, v18, v18+int32(352), int32(128))
	mBase = m.M
	if v785 != 0 {
		v795 = v785
		goto L303
	} else {
		goto L333
	}
L333:
	;
	v787 = F_wc_Sha512Update(m, v18, v780, int32(64))
	mBase = m.M
	if v787 != 0 {
		v795 = v787
		goto L303
	} else {
		goto L334
	}
L334:
	;
	v788 = F_wc_Sha512Final(m, v18, v707)
	mBase = m.M
	v791 = v788
	goto L310
L335:
	;
	v792 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v792)
	v795 = v792
	goto L303
L336:
	;
	v905 = v503 + v33
	goto L244
L337:
	;
	if v887 != 0 {
		v922 = v887
		goto L14
	} else {
		goto L371
	}
L338:
	;
	goto L337
L339:
	;
	if v799 == int32(0) {
		v887 = v802
		goto L338
	} else {
		goto L340
	}
L340:
	;
	v807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))))
	if v807 == int32(0) {
		goto L341
	} else {
		goto L342
	}
L341:
	;
	v810 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	v813 = F_HmacKeyHashUpdate(m, v810, v18, v18+int32(224))
	mBase = m.M
	if v813 != 0 {
		v887 = v813
		goto L338
	} else {
		goto L344
	}
L342:
	;
	goto L343
L343:
	;
	v818 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	switch v818 - int32(3) {
	case 0:
		goto L351
	case 1:
		goto L350
	case 2:
		goto L349
	case 3:
		goto L348
	case 4:
		goto L347
	case 5:
		goto L346
	default:
		v887 = int32(-173)
		goto L338
	}
L344:
	;
	v814 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v814)
	goto L343
L345:
	;
	if v883 != 0 {
		v887 = v883
		goto L338
	} else {
		goto L370
	}
L346:
	;
	v872 = v18 + int32(480)
	v873 = F_wc_Sha512Final(m, v18, v872)
	mBase = m.M
	if v873 != 0 {
		v887 = v873
		goto L338
	} else {
		goto L367
	}
L347:
	;
	v862 = v18 + int32(480)
	v863 = F_wc_Sha384Final(m, v18, v862)
	mBase = m.M
	if v863 != 0 {
		v887 = v863
		goto L338
	} else {
		goto L364
	}
L348:
	;
	v852 = v18 + int32(480)
	v853 = F_wc_Sha256Final(m, v18, v852)
	mBase = m.M
	if v853 != 0 {
		v887 = v853
		goto L338
	} else {
		goto L361
	}
L349:
	;
	v842 = v18 + int32(480)
	v843 = F_wc_Sha224Final(m, v18, v842)
	mBase = m.M
	if v843 != 0 {
		v887 = v843
		goto L338
	} else {
		goto L358
	}
L350:
	;
	v832 = v18 + int32(480)
	v833 = F_wc_ShaFinal(m, v18, v832)
	mBase = m.M
	if v833 != 0 {
		v887 = v833
		goto L338
	} else {
		goto L355
	}
L351:
	;
	v822 = v18 + int32(480)
	v823 = F_wc_Md5Final(m, v18, v822)
	mBase = m.M
	if v823 != 0 {
		v887 = v823
		goto L338
	} else {
		goto L352
	}
L352:
	;
	v827 = F_wc_Md5Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v827 != 0 {
		v887 = v827
		goto L338
	} else {
		goto L353
	}
L353:
	;
	v829 = F_wc_Md5Update(m, v18, v822, int32(16))
	mBase = m.M
	if v829 != 0 {
		v887 = v829
		goto L338
	} else {
		goto L354
	}
L354:
	;
	v830 = F_wc_Md5Final(m, v18, v799)
	mBase = m.M
	v883 = v830
	goto L345
L355:
	;
	v837 = F_wc_ShaUpdate(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v837 != 0 {
		v887 = v837
		goto L338
	} else {
		goto L356
	}
L356:
	;
	v839 = F_wc_ShaUpdate(m, v18, v832, int32(20))
	mBase = m.M
	if v839 != 0 {
		v887 = v839
		goto L338
	} else {
		goto L357
	}
L357:
	;
	v840 = F_wc_ShaFinal(m, v18, v799)
	mBase = m.M
	v883 = v840
	goto L345
L358:
	;
	v847 = F_wc_Sha256Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v847 != 0 {
		v887 = v847
		goto L338
	} else {
		goto L359
	}
L359:
	;
	v849 = F_wc_Sha256Update(m, v18, v842, int32(28))
	mBase = m.M
	if v849 != 0 {
		v887 = v849
		goto L338
	} else {
		goto L360
	}
L360:
	;
	v850 = F_wc_Sha224Final(m, v18, v799)
	mBase = m.M
	v883 = v850
	goto L345
L361:
	;
	v857 = F_wc_Sha256Update(m, v18, v18+int32(352), int32(64))
	mBase = m.M
	if v857 != 0 {
		v887 = v857
		goto L338
	} else {
		goto L362
	}
L362:
	;
	v859 = F_wc_Sha256Update(m, v18, v852, int32(32))
	mBase = m.M
	if v859 != 0 {
		v887 = v859
		goto L338
	} else {
		goto L363
	}
L363:
	;
	v860 = F_wc_Sha256Final(m, v18, v799)
	mBase = m.M
	v883 = v860
	goto L345
L364:
	;
	v867 = F_wc_Sha512Update(m, v18, v18+int32(352), int32(128))
	mBase = m.M
	if v867 != 0 {
		v887 = v867
		goto L338
	} else {
		goto L365
	}
L365:
	;
	v869 = F_wc_Sha512Update(m, v18, v862, int32(48))
	mBase = m.M
	if v869 != 0 {
		v887 = v869
		goto L338
	} else {
		goto L366
	}
L366:
	;
	v870 = F_wc_Sha384Final(m, v18, v799)
	mBase = m.M
	v883 = v870
	goto L345
L367:
	;
	v877 = F_wc_Sha512Update(m, v18, v18+int32(352), int32(128))
	mBase = m.M
	if v877 != 0 {
		v887 = v877
		goto L338
	} else {
		goto L368
	}
L368:
	;
	v879 = F_wc_Sha512Update(m, v18, v872, int32(64))
	mBase = m.M
	if v879 != 0 {
		v887 = v879
		goto L338
	} else {
		goto L369
	}
L369:
	;
	v880 = F_wc_Sha512Final(m, v18, v799)
	mBase = m.M
	v883 = v880
	goto L345
L370:
	;
	v884 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 549, 1))) = uint8(v884)
	v887 = v884
	goto L338
L371:
	;
	v889 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 636, 4))) = v889
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 636, 4)))
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 636, 4)))
	v898 = v891&int32(64) | v36&(v894^int32(-1))
	if v898 == v889 {
		v905 = v503
		goto L244
	} else {
		goto L372
	}
L372:
	;
	base.MemoryCopy(m, l0+v503, v18+int32(560), v898)
	v905 = v503
	goto L244
L373:
	;
	goto L205
L374:
	;
	v949 = v922
	goto L13
L375:
	;
	v927 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 1))))
	switch v927 - int32(5) {
	case 0:
		goto L382
	case 1:
		goto L381
	case 2:
		goto L380
	case 3:
		goto L379
	default:
		goto L378
	}
L376:
	;
	goto L377
L377:
	;
	goto L374
L378:
	;
	v934 = base.AtomicFence(m)
	base.MemoryFill(m, v18, int32(0), int32(552))
	v938 = base.AtomicFence(m)
	goto L377
L379:
	;
	F_wc_Sha512Free(m, v18)
	mBase = m.M
	goto L378
L380:
	;
	F_wc_Sha512Free(m, v18)
	mBase = m.M
	goto L378
L381:
	;
	F_wc_Sha224Free(m, v18)
	mBase = m.M
	goto L378
L382:
	;
	F_wc_Sha224Free(m, v18)
	mBase = m.M
	goto L378
}
func F_wc_RsaDirect(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v234 int32
	_ = v234
	v10 = int32(-173)
	if l0 == int32(0) {
		v234 = v10
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v234
L2:
	;
	if l3 == int32(0) {
		v234 = v10
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l4 == int32(0) {
		v234 = v10
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if base.Ui32(int32(3)) < base.Ui32(l5) {
		v234 = v10
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v19 = int32(0)
	if l4 == v19 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v79 < int32(0) {
		v234 = v10
		goto L1
	} else {
		goto L26
	}
L7:
	;
	v79 = int32(0)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if v25 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v79 = (v69 + int32(7)) >> (uint(int32(3)) % 32)
	goto L6
L11:
	;
	v69 = v19
	goto L10
L12:
	;
	goto L13
L13:
	;
	v37 = v25<<(uint(int32(2))%32) + l4 + int32(4)
	v39 = v25 << (uint(int32(5)) % 32)
	v40 = v25 + int32(1)
	goto L15
L14:
	;
	if base.Ui32(v41) <= base.Ui32(int32(65535)) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v41 != 0 {
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v69 = int32(0)
	goto L10
L17:
	;
	v47 = v40 - int32(1)
	if int32(2) <= v47 {
		v37 = v37 - int32(4)
		v39 = v39 - int32(32)
		v40 = v47
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v69 = v39 - base.I32_clz(v41)
	goto L10
L20:
	;
	goto L21
L21:
	;
	if v41 < int32(0) {
		v69 = v39
		goto L10
	} else {
		goto L22
	}
L22:
	;
	v58 = v41
	v59 = v39
	goto L23
L23:
	;
	v61 = int32(1)
	v62 = v59 - v61
	v64 = v58 << (uint(v61) % 32)
	if int32(0) <= v64 {
		v58 = v64
		v59 = v62
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v69 = v62
	goto L10
L25:
	;
	goto L24
L26:
	;
	if l1 != v79 {
		v234 = v10
		goto L1
	} else {
		goto L27
	}
L27:
	;
	if l2 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = l1
	return int32(-202)
L29:
	;
	goto L30
L30:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16492, 4)))
	if base.Ui32(int32(6)) < base.Ui32(v88) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v132 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16492, 4))) = v132
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16484, 4)))
	if v134 == v132 {
		goto L50
	} else {
		goto L51
	}
L32:
	;
	v130 = int32(-192)
	goto L31
L33:
	;
	goto L34
L34:
	;
	if int32(1)<<(uint(v88)%32)&int32(55) != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v127 = int32(-108)
	if v125 == v127 {
		v234 = v127
		goto L1
	} else {
		goto L49
	}
L36:
	;
	v99 = l5 & int32(1)
	if v99 != 0 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L38
L38:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16496, 4)))
	v125 = v124
	goto L35
L39:
	;
	v100 = int32(4)
	goto L41
L40:
	;
	v100 = int32(2)
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16492, 4))) = v100
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16496, 4))) = v102
	v107 = F_wc_RsaFunction_ex(m, l0, l1, l2, l4+int32(16496), l5, l4, l6, int32(1))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	return int32(0)
L43:
	;
	if base.B2i32(v107 < int32(0))&base.B2i32(v107 != int32(-108)) != 0 {
		v125 = v107
		goto L35
	} else {
		goto L44
	}
L44:
	;
	if v99 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v118 = int32(6)
	goto L47
L46:
	;
	v118 = int32(3)
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16492, 4))) = v118
	if v107 < int32(0) {
		v125 = v107
		goto L35
	} else {
		goto L48
	}
L48:
	;
	goto L38
L49:
	;
	v130 = v125
	goto L31
L50:
	;
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16504, 1))))
	if v219 != 0 {
		goto L77
	} else {
		goto L78
	}
L51:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16496, 4)))
	if v137 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16488, 4)))
	if v140&int32(-2) != int32(2) {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	v145 = base.AtomicFence(m)
	if v134&int32(3) == int32(0) {
		v192 = v137
		v195 = v134
		goto L54
	} else {
		goto L55
	}
L54:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v192) {
		goto L68
	} else {
		goto L69
	}
L55:
	;
	v150 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))) = uint8(v150)
	v152 = int32(1)
	v153 = v137 - v152
	v155 = v134 + v152
	if v155&int32(3) == v150 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v192 = v153
	v195 = v155
	goto L54
L57:
	;
	goto L58
L58:
	;
	if v153 == int32(0) {
		goto L50
	} else {
		goto L59
	}
L59:
	;
	v162 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 1, 1))) = uint8(v162)
	v164 = int32(2)
	v165 = v137 - v164
	v167 = v134 + v164
	if v167&int32(3) == v162 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v192 = v165
	v195 = v167
	goto L54
L61:
	;
	goto L62
L62:
	;
	if v165 == int32(0) {
		goto L50
	} else {
		goto L63
	}
L63:
	;
	v174 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 2, 1))) = uint8(v174)
	v176 = int32(3)
	v177 = v137 - v176
	v179 = v134 + v176
	if v179&v176 == v174 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v192 = v177
	v195 = v179
	goto L54
L65:
	;
	goto L66
L66:
	;
	if v177 == int32(0) {
		goto L50
	} else {
		goto L67
	}
L67:
	;
	v186 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 3, 1))) = uint8(v186)
	v188 = int32(4)
	v192 = v137 - v188
	v195 = v134 + v188
	goto L54
L68:
	;
	v199 = v192 & int32(-4)
	if v199 != 0 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	v205 = v192
	v207 = v195
	goto L70
L70:
	;
	if v205 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	base.MemoryFill(m, v195, int32(0), v199)
	goto L73
L72:
	;
	goto L73
L73:
	;
	v205 = v192 & int32(3)
	v207 = v199 + v195
	goto L70
L74:
	;
	v214 = base.AtomicFence(m)
	goto L50
L75:
	;
	if v205 == int32(0) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	base.MemoryFill(m, v207, int32(0), v205)
	goto L74
L77:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16484, 4)))
	if v220 != 0 {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	goto L79
L79:
	;
	v226 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16496, 4))) = v226
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16484, 4))) = v226
	v234 = v130
	goto L1
L80:
	;
	F_wolfSSL_Free(m, v220)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L42
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v223 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16504, 1))) = uint8(v223)
	goto L79
L83:
	;
	goto L82
}
func F_wc_RsaPublicEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v7 = int32(0)
	v15 = F_RsaPublicEncryptEx(m, l0, l1, l2, l3, l4, v7, int32(2), v7, v7, v7, v7, v7, v7, l5)
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		return v15
	}
}
func F_wc_RsaSSL_Verify(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	if l4 == int32(0) {
		return int32(-173)
	} else {
		v10 = int32(0)
		v11 = int32(1)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16500, 4)))
		v20 = F_RsaPrivateDecryptEx(m, l0, l1, l2, l3, v10, l4, v11, v11, v10, v10, v10, v10, v10, int32(-1), v19)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			return v20
		}
	}
}
func F_wc_SetCert_LoadDer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	v6, v6__h = 0x0, 0x0
	v8 = F_wolfSSL_Malloc(m, int32(1420))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4))) = v8
		if v8 == int32(0) {
			return int32(-125)
		} else {
			base.MemoryFill(m, v8, int32(0), int32(1420))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
			if v20 != 0 {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4472, 4)))
				v22 = int32(0)
				base.MemoryFill(m, v20, v22, int32(1420))
				v25, v25__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v20, int32(1272), v25, v25__h)
				v28 = int32(12)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1148, 1))) = uint8(v28)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1136, 1))) = uint8(v28)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1124, 1))) = uint8(v28)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1112, 1))) = uint8(v28)
				v36 = int32(19)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1100, 1))) = uint8(v36)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1088, 1))) = uint8(v28)
				v40 = int32(127)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1006, 2))) = uint16(v40)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 856, 4))) = v21
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 852, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 844, 4))) = l1
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 116, 1))) = uint8(v28)
				base.Simd_p_v128_store(m, v20, int32(1256), v6, v6__h)
				base.Simd_p_v128_store(m, v20, int32(1288), v6, v6__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1304, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1252, 4))) = v21
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1276, 4))) = int32(-2)
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
				v58 = v56
			} else {
				v58 = int32(0)
			}
			v59 = int32(0)
			v62 = F_ParseCertRelative(m, v58, v59, v59, v59, v20)
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				if int32(0) <= v62 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4468, 4))) = l1
					return v62
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4468, 4))) = int32(0)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
					if v70 != 0 {
						F_FreeDecodedCert(m, v70)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return int32(0)
						} else {
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
							if v73 != 0 {
								F_wolfSSL_Free(m, v73)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4))) = int32(0)
									return v62
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4))) = int32(0)
								return v62
							}
						}
					} else {
						return v62
					}
				}
			}
		}
	}
}
func F_wc_Sha224GetHash(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v45 int32
	_ = v45
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v71 int32
	_ = v71
	var v83 int64
	_ = v83
	var v85 int32
	_ = v85
	var v97 int32
	_ = v97
	var v109 int64
	_ = v109
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	v10 = int32(-173)
	if l0 == int32(0) {
		v116 = v10
	} else {
		if l1 == int32(0) {
			v116 = v10
		} else {
			v15 = base.AtomicFence(m)
			base.MemoryCopy(m, v8, l0, int32(112))
			v18 = F_Sha256Final(m, v8)
			mBase = m.M
			if v18 == int32(0) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
				v22 = int32(16)
				v25 = int32(-16711936)
				v27 = int32(8)
				v31 = int32(base.Ui32((v21^base.I32_rotr(v21, v22))&v25)>>(uint(v27)%32)) ^ base.I32_rotr(v21, v27)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v31
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(base.Ui32((v33^base.I32_rotr(v33, v22))&v25)>>(uint(v27)%32)) ^ base.I32_rotr(v33, v27)
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(base.Ui32((v45^base.I32_rotr(v45, v22))&v25)>>(uint(v27)%32)) ^ base.I32_rotr(v45, v27)
				v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v57
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(base.Ui32((v59^base.I32_rotr(v59, v22))&v25)>>(uint(v27)%32)) ^ base.I32_rotr(v59, v27)
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(base.Ui32((v71^base.I32_rotr(v71, v22))&v25)>>(uint(v27)%32)) ^ base.I32_rotr(v71, v27)
				v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v83
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(base.Ui32((v85^base.I32_rotr(v85, v22))&v25)>>(uint(v27)%32)) ^ base.I32_rotr(v85, v27)
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(base.Ui32((v97^base.I32_rotr(v97, v22))&v25)>>(uint(v27)%32)) ^ base.I32_rotr(v97, v27)
				v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v109
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v31
			} else {
			}
			v114 = base.AtomicFence(m)
			v116 = v18
		}
	}
	m.G0 = v8 + int32(112)
	return v116
}
func F_wc_Sha256Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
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
	var v230 int32
	_ = v230
	var v242 int32
	_ = v242
	var v254 int32
	_ = v254
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v272, v272__h uint64
	_, _ = v272, v272__h
	var v276, v276__h uint64
	_, _ = v276, v276__h
	var v279 int32
	_ = v279
	var v280, v280__h uint64
	_, _ = v280, v280__h
	var v283 int32
	_ = v283
	var v284, v284__h uint64
	_, _ = v284, v284__h
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v397 int32
	_ = v397
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v658, v658__h uint64
	_, _ = v658, v658__h
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v666, v666__h uint64
	_, _ = v666, v666__h
	var v669 int32
	_ = v669
	var v670, v670__h uint64
	_, _ = v670, v670__h
	var v678, v678__h uint64
	_, _ = v678, v678__h
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v699 int32
	_ = v699
	var v700, v700__h uint64
	_, _ = v700, v700__h
	var v703 int32
	_ = v703
	var v704, v704__h uint64
	_, _ = v704, v704__h
	var v707 int32
	_ = v707
	var v708, v708__h uint64
	_, _ = v708, v708__h
	var v711 int32
	_ = v711
	var v712, v712__h uint64
	_, _ = v712, v712__h
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v727 int32
	_ = v727
	var v739 int32
	_ = v739
	var v751 int32
	_ = v751
	var v763 int32
	_ = v763
	var v775 int32
	_ = v775
	var v787 int32
	_ = v787
	var v799 int32
	_ = v799
	var v811 int32
	_ = v811
	var v823 int32
	_ = v823
	var v835 int32
	_ = v835
	var v847 int32
	_ = v847
	var v859 int32
	_ = v859
	var v871 int32
	_ = v871
	var v883 int32
	_ = v883
	var v895 int32
	_ = v895
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v925, v925__h uint64
	_, _ = v925, v925__h
	var v929, v929__h uint64
	_, _ = v929, v929__h
	var v933, v933__h uint64
	_, _ = v933, v933__h
	var v937, v937__h uint64
	_, _ = v937, v937__h
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v959 int32
	_ = v959
	var v963 int32
	_ = v963
	var v966 int32
	_ = v966
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v983 int32
	_ = v983
	var v985 int32
	_ = v985
	var v997 int32
	_ = v997
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1027 int32
	_ = v1027
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1039 int32
	_ = v1039
	var v1042 int32
	_ = v1042
	var v1050 int32
	_ = v1050
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1105 int32
	_ = v1105
	var v1108 int32
	_ = v1108
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1138 int32
	_ = v1138
	var v1141 int32
	_ = v1141
	var v1144 int32
	_ = v1144
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1174 int32
	_ = v1174
	var v1177 int32
	_ = v1177
	var v1180 int32
	_ = v1180
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1210 int32
	_ = v1210
	var v1213 int32
	_ = v1213
	var v1216 int32
	_ = v1216
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1246 int32
	_ = v1246
	var v1249 int32
	_ = v1249
	var v1252 int32
	_ = v1252
	var v1265 int32
	_ = v1265
	var v1266 int32
	_ = v1266
	var v1282 int32
	_ = v1282
	var v1285 int32
	_ = v1285
	var v1288 int32
	_ = v1288
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1307 int32
	_ = v1307
	var v1310 int32
	_ = v1310
	var v1311, v1311__h uint64
	_, _ = v1311, v1311__h
	var v1313 int32
	_ = v1313
	var v1315 int32
	_ = v1315
	var v1317 int32
	_ = v1317
	var v1319, v1319__h uint64
	_, _ = v1319, v1319__h
	var v1322 int32
	_ = v1322
	var v1323, v1323__h uint64
	_, _ = v1323, v1323__h
	var v1331, v1331__h uint64
	_, _ = v1331, v1331__h
	var v1337 int32
	_ = v1337
	var v1338 int32
	_ = v1338
	var v1340 int32
	_ = v1340
	var v1344 int32
	_ = v1344
	var v1345 int32
	_ = v1345
	var v1350 int32
	_ = v1350
	var v1358 int32
	_ = v1358
	if l0 == int32(0) {
		return int32(-173)
	} else {
		if l1 == int32(0) {
			if l1|l2 != 0 {
				v17 = int32(-173)
			} else {
				v17 = int32(0)
			}
			return v17
		} else {
			v19 = m.G0
			v21 = v19 - int32(16)
			m.G0 = v21
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
			if base.Ui32(int32(63)) < base.Ui32(v24) {
				v1358 = int32(-132)
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
				v28 = v27 + l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v28
				if base.Ui32(v28) < base.Ui32(v27) {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v31 + int32(1)
				} else {
				}
				v36 = l0 + int32(32)
				if v24 == int32(0) {
					v686 = l1
					v687 = l2
				} else {
					v42 = int32(64) - v24
					if base.Ui32(v42) <= base.Ui32(l2) {
						v44 = int32(-1)
					} else {
						v44 = int32(0)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v44
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
					v52 = v46&v42 | l2&(v48^int32(-1))
					if v52 != 0 {
						base.MemoryCopy(m, v36+v24, l1, v52)
					} else {
					}
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
					v56 = v55 + v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v56
					v58 = l2 - v52
					v59 = l1 + v52
					if v56 != int32(64) {
						v686 = v59
						v687 = v58
					} else {
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v63 = int32(16)
						v66 = int32(-16711936)
						v68 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(base.Ui32((v62^base.I32_rotr(v62, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v62, v68)
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(base.Ui32((v74^base.I32_rotr(v74, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v74, v68)
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(base.Ui32((v86^base.I32_rotr(v86, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v86, v68)
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(base.Ui32((v98^base.I32_rotr(v98, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v98, v68)
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(base.Ui32((v110^base.I32_rotr(v110, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v110, v68)
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(base.Ui32((v122^base.I32_rotr(v122, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v122, v68)
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(base.Ui32((v134^base.I32_rotr(v134, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v134, v68)
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(base.Ui32((v146^base.I32_rotr(v146, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v146, v68)
						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(base.Ui32((v158^base.I32_rotr(v158, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v158, v68)
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(base.Ui32((v170^base.I32_rotr(v170, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v170, v68)
						v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(base.Ui32((v182^base.I32_rotr(v182, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v182, v68)
						v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(base.Ui32((v194^base.I32_rotr(v194, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v194, v68)
						v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(base.Ui32((v206^base.I32_rotr(v206, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v206, v68)
						v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(base.Ui32((v218^base.I32_rotr(v218, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v218, v68)
						v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(base.Ui32((v230^base.I32_rotr(v230, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v230, v68)
						v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(base.Ui32((v242^base.I32_rotr(v242, v63))&v66)>>(uint(v68)%32)) ^ base.I32_rotr(v242, v68)
						v254 = int32(0)
						v267 = m.G0
						v269 = v267 - int32(256)
						m.G0 = v269
						v279 = int32(32)
						v283 = int32(48)
						base.Simd_p_fx637(m, v36, v269)
						v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v306 = v254
						for {
							v310 = v306 + v269
							v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
							v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(36))), 0, 4)))
							v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(56))), 0, 4)))
							v330 = int32(4)
							v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+v330)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310-int32(-64))), 0, 4))) = v313 + (v316 + (base.I32_rotl(v319, int32(15)) ^ base.I32_rotl(v319, int32(13)) ^ int32(base.Ui32(v319)>>(uint(int32(10))%32)))) + (base.I32_rotl(v332, int32(25)) ^ base.I32_rotl(v332, int32(14)) ^ int32(base.Ui32(v332)>>(uint(int32(3))%32)))
							v344 = v306 + v330
							if v344 != int32(192) {
								v306 = v344
								continue
							} else {
								break
							}
							break
						}
						v350 = v294
						v351 = v290
						v352 = v287
						v353 = v288
						v354 = v289
						v355 = v291
						v356 = v292
						v357 = v293
						v362 = int32(0)
						v363 = int32(-8)
						for {
							v364 = v269 + v362
							v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
							v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+int32(15987200))), 0, 4)))
							v369 = int32(26)
							v371 = int32(21)
							v374 = int32(7)
							v383 = v365 + (v368 + (base.I32_rotl(v351, v369) ^ base.I32_rotl(v351, v371) ^ base.I32_rotl(v351, v374) + v352)) + ((v353^v354)&v351 ^ v353)
							v384 = int32(30)
							v386 = int32(19)
							v389 = int32(10)
							v397 = v383 + (base.I32_rotl(v350, v384) ^ base.I32_rotl(v350, v386) ^ base.I32_rotl(v350, v389)) + ((v350|v357)&v356 | v350&v357)
							v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+int32(4))), 0, 4)))
							v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+int32(15987204))), 0, 4)))
							v417 = v355 + v383
							v432 = v413 + (v416 + (v417&(v351^v354) ^ v354 + v353) + (base.I32_rotl(v417, v369) ^ base.I32_rotl(v417, v371) ^ base.I32_rotl(v417, v374)))
							v433 = base.I32_rotl(v397, v384) ^ base.I32_rotl(v397, v386) ^ base.I32_rotl(v397, v389) + ((v350|v397)&v357 | v350&v397) + v432
							v447 = int32(8)
							v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+v447)), 0, 4)))
							v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+int32(15987208))), 0, 4)))
							v455 = v356 + v432
							v468 = v449 + (v452 + v354) + (v455&(v351^v417) ^ v351) + (base.I32_rotl(v455, v369) ^ base.I32_rotl(v455, v371) ^ base.I32_rotl(v455, v374))
							v469 = base.I32_rotl(v433, v384) ^ base.I32_rotl(v433, v386) ^ base.I32_rotl(v433, v389) + ((v397|v433)&v350 | v397&v433) + v468
							v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+int32(12))), 0, 4)))
							v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+int32(15987212))), 0, 4)))
							v491 = v357 + v468
							v504 = v485 + (v488 + v351) + (v491&(v417^v455) ^ v417) + (base.I32_rotl(v491, v369) ^ base.I32_rotl(v491, v371) ^ base.I32_rotl(v491, v374))
							v505 = base.I32_rotl(v469, v384) ^ base.I32_rotl(v469, v386) ^ base.I32_rotl(v469, v389) + ((v433|v469)&v397 | v433&v469) + v504
							v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+int32(16))), 0, 4)))
							v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+int32(15987216))), 0, 4)))
							v527 = v350 + v504
							v540 = v521 + (v524 + v417) + (v527&(v455^v491) ^ v455) + (base.I32_rotl(v527, v369) ^ base.I32_rotl(v527, v371) ^ base.I32_rotl(v527, v374))
							v541 = base.I32_rotl(v505, v384) ^ base.I32_rotl(v505, v386) ^ base.I32_rotl(v505, v389) + ((v505|v469)&v433 | v505&v469) + v540
							v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+int32(20))), 0, 4)))
							v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+int32(15987220))), 0, 4)))
							v563 = v397 + v540
							v576 = v557 + (v560 + v455) + (v563&(v527^v491) ^ v491) + (base.I32_rotl(v563, v369) ^ base.I32_rotl(v563, v371) ^ base.I32_rotl(v563, v374))
							v577 = base.I32_rotl(v541, v384) ^ base.I32_rotl(v541, v386) ^ base.I32_rotl(v541, v389) + ((v505|v541)&v469 | v505&v541) + v576
							v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+int32(24))), 0, 4)))
							v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+int32(15987224))), 0, 4)))
							v599 = v433 + v576
							v612 = v593 + (v596 + v491) + (v599&(v527^v563) ^ v527) + (base.I32_rotl(v599, v369) ^ base.I32_rotl(v599, v371) ^ base.I32_rotl(v599, v374))
							v613 = base.I32_rotl(v577, v384) ^ base.I32_rotl(v577, v386) ^ base.I32_rotl(v577, v389) + ((v541|v577)&v505 | v541&v577) + v612
							v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+int32(28))), 0, 4)))
							v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+int32(15987228))), 0, 4)))
							v635 = v469 + v612
							v648 = v629 + (v632 + v527) + (v635&(v563^v599) ^ v563) + (base.I32_rotl(v635, v369) ^ base.I32_rotl(v635, v371) ^ base.I32_rotl(v635, v374))
							v649 = base.I32_rotl(v613, v384) ^ base.I32_rotl(v613, v386) ^ base.I32_rotl(v613, v389) + ((v577|v613)&v541 | v577&v613) + v648
							v650 = v505 + v648
							v654 = v363 + v447
							if base.Ui32(v654) < base.Ui32(int32(56)) {
								v350 = v649
								v351 = v650
								v352 = v563
								v353 = v599
								v354 = v635
								v355 = v541
								v356 = v577
								v357 = v613
								v362 = v362 + int32(32)
								v363 = v654
								continue
							} else {
								break
							}
							break
						}
						v657 = int32(0)
						v660 = int32(1)
						v662 = int32(2)
						v664 = int32(3)
						v669 = int32(16)
						__sv4, __sv4__h = base.Simd_p_i32x4_splat(v649)
						__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v660, v613)
						__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v662, v577)
						__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v664, v541)
						__sv8, __sv8__h = base.Simd_p_i32x4_splat(v650)
						__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v660, v635)
						__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v662, v599)
						__sv5, __sv5__h = base.Simd_p_i32x4_replace_lane(__sv6, __sv6__h, v664, v563)
						base.Simd_p_fx638(m, l0, __sv1, __sv1__h, __sv5, __sv5__h)
						m.G0 = v269 + int32(256)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(0)
						v686 = v59
						v687 = v58
					}
				}
				if base.Ui32(int32(64)) <= base.Ui32(v687) {
					v693 = v686
					v694 = v687
					for {
						v699 = int32(48)
						v703 = int32(32)
						v707 = int32(16)
						v711 = int32(0)
						base.Simd_p_fx23(m, v693, v36)
						v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v719 = int32(-16711936)
						v721 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(base.Ui32((v715^base.I32_rotr(v715, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v715, v721)
						v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(base.Ui32((v727^base.I32_rotr(v727, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v727, v721)
						v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(base.Ui32((v739^base.I32_rotr(v739, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v739, v721)
						v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(base.Ui32((v751^base.I32_rotr(v751, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v751, v721)
						v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(base.Ui32((v763^base.I32_rotr(v763, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v763, v721)
						v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(base.Ui32((v775^base.I32_rotr(v775, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v775, v721)
						v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(base.Ui32((v787^base.I32_rotr(v787, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v787, v721)
						v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(base.Ui32((v799^base.I32_rotr(v799, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v799, v721)
						v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(base.Ui32((v811^base.I32_rotr(v811, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v811, v721)
						v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(base.Ui32((v823^base.I32_rotr(v823, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v823, v721)
						v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(base.Ui32((v835^base.I32_rotr(v835, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v835, v721)
						v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(base.Ui32((v847^base.I32_rotr(v847, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v847, v721)
						v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(base.Ui32((v859^base.I32_rotr(v859, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v859, v721)
						v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(base.Ui32((v871^base.I32_rotr(v871, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v871, v721)
						v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(base.Ui32((v883^base.I32_rotr(v883, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v883, v721)
						v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(base.Ui32((v895^base.I32_rotr(v895, v707))&v719)>>(uint(v721)%32)) ^ base.I32_rotr(v895, v721)
						v920 = m.G0
						v922 = v920 - int32(256)
						m.G0 = v922
						base.Simd_p_fx637(m, v36, v922)
						v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v959 = v711
						for {
							v963 = v959 + v922
							v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 0, 4)))
							v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963+int32(36))), 0, 4)))
							v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963+int32(56))), 0, 4)))
							v983 = int32(4)
							v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963+v983)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963-int32(-64))), 0, 4))) = v966 + (v969 + (base.I32_rotl(v972, int32(15)) ^ base.I32_rotl(v972, int32(13)) ^ int32(base.Ui32(v972)>>(uint(int32(10))%32)))) + (base.I32_rotl(v985, int32(25)) ^ base.I32_rotl(v985, int32(14)) ^ int32(base.Ui32(v985)>>(uint(int32(3))%32)))
							v997 = v959 + v983
							if v997 != int32(192) {
								v959 = v997
								continue
							} else {
								break
							}
							break
						}
						v1003 = v947
						v1004 = v943
						v1005 = v940
						v1006 = v941
						v1007 = v942
						v1008 = v944
						v1009 = v945
						v1010 = v946
						v1015 = int32(0)
						v1016 = int32(-8)
						for {
							v1017 = v922 + v1015
							v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 4)))
							v1021 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+int32(15987200))), 0, 4)))
							v1022 = int32(26)
							v1024 = int32(21)
							v1027 = int32(7)
							v1036 = v1018 + (v1021 + (base.I32_rotl(v1004, v1022) ^ base.I32_rotl(v1004, v1024) ^ base.I32_rotl(v1004, v1027) + v1005)) + ((v1006^v1007)&v1004 ^ v1006)
							v1037 = int32(30)
							v1039 = int32(19)
							v1042 = int32(10)
							v1050 = v1036 + (base.I32_rotl(v1003, v1037) ^ base.I32_rotl(v1003, v1039) ^ base.I32_rotl(v1003, v1042)) + ((v1003|v1010)&v1009 | v1003&v1010)
							v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017+int32(4))), 0, 4)))
							v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+int32(15987204))), 0, 4)))
							v1070 = v1008 + v1036
							v1085 = v1066 + (v1069 + (v1070&(v1004^v1007) ^ v1007 + v1006) + (base.I32_rotl(v1070, v1022) ^ base.I32_rotl(v1070, v1024) ^ base.I32_rotl(v1070, v1027)))
							v1086 = base.I32_rotl(v1050, v1037) ^ base.I32_rotl(v1050, v1039) ^ base.I32_rotl(v1050, v1042) + ((v1003|v1050)&v1010 | v1003&v1050) + v1085
							v1100 = int32(8)
							v1102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017+v1100)), 0, 4)))
							v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+int32(15987208))), 0, 4)))
							v1108 = v1009 + v1085
							v1121 = v1102 + (v1105 + v1007) + (v1108&(v1004^v1070) ^ v1004) + (base.I32_rotl(v1108, v1022) ^ base.I32_rotl(v1108, v1024) ^ base.I32_rotl(v1108, v1027))
							v1122 = base.I32_rotl(v1086, v1037) ^ base.I32_rotl(v1086, v1039) ^ base.I32_rotl(v1086, v1042) + ((v1050|v1086)&v1003 | v1050&v1086) + v1121
							v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017+int32(12))), 0, 4)))
							v1141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+int32(15987212))), 0, 4)))
							v1144 = v1010 + v1121
							v1157 = v1138 + (v1141 + v1004) + (v1144&(v1070^v1108) ^ v1070) + (base.I32_rotl(v1144, v1022) ^ base.I32_rotl(v1144, v1024) ^ base.I32_rotl(v1144, v1027))
							v1158 = base.I32_rotl(v1122, v1037) ^ base.I32_rotl(v1122, v1039) ^ base.I32_rotl(v1122, v1042) + ((v1086|v1122)&v1050 | v1086&v1122) + v1157
							v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017+int32(16))), 0, 4)))
							v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+int32(15987216))), 0, 4)))
							v1180 = v1003 + v1157
							v1193 = v1174 + (v1177 + v1070) + (v1180&(v1108^v1144) ^ v1108) + (base.I32_rotl(v1180, v1022) ^ base.I32_rotl(v1180, v1024) ^ base.I32_rotl(v1180, v1027))
							v1194 = base.I32_rotl(v1158, v1037) ^ base.I32_rotl(v1158, v1039) ^ base.I32_rotl(v1158, v1042) + ((v1158|v1122)&v1086 | v1158&v1122) + v1193
							v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017+int32(20))), 0, 4)))
							v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+int32(15987220))), 0, 4)))
							v1216 = v1050 + v1193
							v1229 = v1210 + (v1213 + v1108) + (v1216&(v1180^v1144) ^ v1144) + (base.I32_rotl(v1216, v1022) ^ base.I32_rotl(v1216, v1024) ^ base.I32_rotl(v1216, v1027))
							v1230 = base.I32_rotl(v1194, v1037) ^ base.I32_rotl(v1194, v1039) ^ base.I32_rotl(v1194, v1042) + ((v1158|v1194)&v1122 | v1158&v1194) + v1229
							v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017+int32(24))), 0, 4)))
							v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+int32(15987224))), 0, 4)))
							v1252 = v1086 + v1229
							v1265 = v1246 + (v1249 + v1144) + (v1252&(v1180^v1216) ^ v1180) + (base.I32_rotl(v1252, v1022) ^ base.I32_rotl(v1252, v1024) ^ base.I32_rotl(v1252, v1027))
							v1266 = base.I32_rotl(v1230, v1037) ^ base.I32_rotl(v1230, v1039) ^ base.I32_rotl(v1230, v1042) + ((v1194|v1230)&v1158 | v1194&v1230) + v1265
							v1282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017+int32(28))), 0, 4)))
							v1285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+int32(15987228))), 0, 4)))
							v1288 = v1122 + v1265
							v1301 = v1282 + (v1285 + v1180) + (v1288&(v1216^v1252) ^ v1216) + (base.I32_rotl(v1288, v1022) ^ base.I32_rotl(v1288, v1024) ^ base.I32_rotl(v1288, v1027))
							v1302 = base.I32_rotl(v1266, v1037) ^ base.I32_rotl(v1266, v1039) ^ base.I32_rotl(v1266, v1042) + ((v1230|v1266)&v1194 | v1230&v1266) + v1301
							v1303 = v1158 + v1301
							v1307 = v1016 + v1100
							if base.Ui32(v1307) < base.Ui32(int32(56)) {
								v1003 = v1302
								v1004 = v1303
								v1005 = v1216
								v1006 = v1252
								v1007 = v1288
								v1008 = v1194
								v1009 = v1230
								v1010 = v1266
								v1015 = v1015 + int32(32)
								v1016 = v1307
								continue
							} else {
								break
							}
							break
						}
						v1310 = int32(0)
						v1313 = int32(1)
						v1315 = int32(2)
						v1317 = int32(3)
						v1322 = int32(16)
						__sv12, __sv12__h = base.Simd_p_i32x4_splat(v1302)
						__sv11, __sv11__h = base.Simd_p_i32x4_replace_lane(__sv12, __sv12__h, v1313, v1266)
						__sv10, __sv10__h = base.Simd_p_i32x4_replace_lane(__sv11, __sv11__h, v1315, v1230)
						__sv9, __sv9__h = base.Simd_p_i32x4_replace_lane(__sv10, __sv10__h, v1317, v1194)
						__sv16, __sv16__h = base.Simd_p_i32x4_splat(v1303)
						__sv15, __sv15__h = base.Simd_p_i32x4_replace_lane(__sv16, __sv16__h, v1313, v1288)
						__sv14, __sv14__h = base.Simd_p_i32x4_replace_lane(__sv15, __sv15__h, v1315, v1252)
						__sv13, __sv13__h = base.Simd_p_i32x4_replace_lane(__sv14, __sv14__h, v1317, v1216)
						base.Simd_p_fx638(m, l0, __sv9, __sv9__h, __sv13, __sv13__h)
						m.G0 = v922 + int32(256)
						v1337 = int32(-64)
						v1338 = v693 - v1337
						v1340 = v694 + v1337
						if base.Ui32(int32(63)) < base.Ui32(v1340) {
							v693 = v1338
							v694 = v1340
							continue
						} else {
							break
						}
						break
					}
					v1344 = v1338
					v1345 = v1340
				} else {
					v1344 = v686
					v1345 = v687
				}
				v1350 = int32(0)
				if v1345 == v1350 {
					v1358 = v1350
				} else {
					if v1345 != 0 {
						base.MemoryCopy(m, v36, v1344, v1345)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v1345
					v1358 = v1350
				}
			}
			m.G0 = v21 + int32(16)
			return v1358
		}
	}
}
func F_wc_Sha384Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v24 int32
	_ = v24
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v54 int32
	_ = v54
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	v7 = m.G0
	v9 = v7 - int32(224)
	m.G0 = v9
	if v9 == int32(0) {
		v33 = int32(-173)
	} else {
		v14, v14__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
		base.Simd_p_v128_store(m, v9, int32(48), v14, v14__h)
		v17, v17__h = 0x67332667ffc00b31, 0x8eb44a8768581511
		base.Simd_p_v128_store(m, v9, int32(32), v17, v17__h)
		v20, v20__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
		base.Simd_p_v128_store(m, v9, int32(16), v20, v20__h)
		v23, v23__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
		v24 = int32(0)
		base.Simd_p_v128_store(m, v9, v24, v23, v23__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 4))) = v24
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 216, 4))) = l3
		v29, v29__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v9, int32(200), v29, v29__h)
		v33 = v24
	}
	if v33 == int32(0) {
		v36 = F_wc_Sha512Update(m, v9, l0, l1)
		mBase = m.M
		if v36 == int32(0) {
			v40 = int32(-173)
			if v9 == int32(0) {
				v76 = v40
			} else {
				if l2 == int32(0) {
					v76 = v40
				} else {
					v45 = F_Sha512Final(m, v9)
					mBase = m.M
					if v45 != 0 {
						v76 = v45
					} else {
						v46 = int32(32)
						v50 = int32(16)
						v54 = int32(0)
						v58, v58__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
						v61, v61__h = 0x67332667ffc00b31, 0x8eb44a8768581511
						v64, v64__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
						v67, v67__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
						base.Simd_p_fx290(m, v9, l2, v58, v58__h, v61, v61__h, v64, v64__h, v67, v67__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 4))) = v54
						v73, v73__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v9, int32(200), v73, v73__h)
						v76 = v54
					}
				}
			}
			v77 = v76
		} else {
			v77 = v36
		}
		if v9 != 0 {
			v80 = base.AtomicFence(m)
			v82 = v9 & int32(3)
			if v82 == int32(0) {
				base.MemoryFill(m, v9, int32(0), int32(224))
			} else {
				v89 = int32(4) - v82
				if v89 != 0 {
					base.MemoryFill(m, v9, int32(0), v89)
				} else {
				}
				v92 = v9 + v89
				v93 = int32(0)
				base.MemoryFill(m, v92, v93, int32(220))
				if v82 == v93 {
				} else {
					if v82 == int32(0) {
					} else {
						base.MemoryFill(m, v92+int32(220), int32(0), v82)
					}
				}
			}
			v106 = base.AtomicFence(m)
		} else {
		}
		v110 = v77
	} else {
		v110 = v33
	}
	m.G0 = v9 + int32(224)
	return v110
}
func F_wc_Sha512Copy(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	v5 = int32(-173)
	if l0 == int32(0) {
		v37 = v5
	} else {
		if l1 == int32(0) {
			v37 = v5
		} else {
			v10 = base.AtomicFence(m)
			v12 = l1 & int32(3)
			if v12 == int32(0) {
				base.MemoryFill(m, l1, int32(0), int32(224))
			} else {
				v19 = int32(4) - v12
				if v19 != 0 {
					base.MemoryFill(m, l1, int32(0), v19)
				} else {
				}
				v22 = l1 + v19
				v23 = int32(0)
				base.MemoryFill(m, v22, v23, int32(220))
				if v12 == v23 {
				} else {
					base.MemoryFill(m, v22+int32(220), int32(0), v12)
				}
			}
			v33 = base.AtomicFence(m)
			base.MemoryCopy(m, l1, l0, int32(224))
			v37 = int32(0)
		}
	}
	return v37
}
func F_wc_Sha512FinalRaw(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v15 int64
	_ = v15
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v47 int64
	_ = v47
	var v84 int64
	_ = v84
	var v121 int64
	_ = v121
	var v158 int64
	_ = v158
	var v195 int64
	_ = v195
	var v232 int64
	_ = v232
	var v269 int64
	_ = v269
	var v308 int32
	_ = v308
	v5 = int32(-173)
	if l0 == int32(0) {
		v308 = v5
	} else {
		if l1 == int32(0) {
			v308 = v5
		} else {
			v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v11 = int64(56)
			v13 = int64(65280)
			v15 = int64(40)
			v18 = int64(16711680)
			v20 = int64(24)
			v22 = int64(4278190080)
			v24 = int64(8)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v10<<(uint(v11)%64) | v10&v13<<(uint(v15)%64) | (v10&v18<<(uint(v20)%64) | v10&v22<<(uint(v24)%64)) | (int64(base.Ui64(v10)>>(uint(v24)%64))&v22 | int64(base.Ui64(v10)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v10)>>(uint(v15)%64))&v13 | int64(base.Ui64(v10)>>(uint(v11)%64))))
			v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v47<<(uint(v11)%64) | v47&v13<<(uint(v15)%64) | (v47&v18<<(uint(v20)%64) | v47&v22<<(uint(v24)%64)) | (int64(base.Ui64(v47)>>(uint(v24)%64))&v22 | int64(base.Ui64(v47)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v47)>>(uint(v15)%64))&v13 | int64(base.Ui64(v47)>>(uint(v11)%64))))
			v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v84<<(uint(v11)%64) | v84&v13<<(uint(v15)%64) | (v84&v18<<(uint(v20)%64) | v84&v22<<(uint(v24)%64)) | (int64(base.Ui64(v84)>>(uint(v24)%64))&v22 | int64(base.Ui64(v84)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v84)>>(uint(v15)%64))&v13 | int64(base.Ui64(v84)>>(uint(v11)%64))))
			v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v121<<(uint(v11)%64) | v121&v13<<(uint(v15)%64) | (v121&v18<<(uint(v20)%64) | v121&v22<<(uint(v24)%64)) | (int64(base.Ui64(v121)>>(uint(v24)%64))&v22 | int64(base.Ui64(v121)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v121)>>(uint(v15)%64))&v13 | int64(base.Ui64(v121)>>(uint(v11)%64))))
			v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v158<<(uint(v11)%64) | v158&v13<<(uint(v15)%64) | (v158&v18<<(uint(v20)%64) | v158&v22<<(uint(v24)%64)) | (int64(base.Ui64(v158)>>(uint(v24)%64))&v22 | int64(base.Ui64(v158)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v158)>>(uint(v15)%64))&v13 | int64(base.Ui64(v158)>>(uint(v11)%64))))
			v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v195<<(uint(v11)%64) | v195&v13<<(uint(v15)%64) | (v195&v18<<(uint(v20)%64) | v195&v22<<(uint(v24)%64)) | (int64(base.Ui64(v195)>>(uint(v24)%64))&v22 | int64(base.Ui64(v195)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v195)>>(uint(v15)%64))&v13 | int64(base.Ui64(v195)>>(uint(v11)%64))))
			v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v232<<(uint(v11)%64) | v232&v13<<(uint(v15)%64) | (v232&v18<<(uint(v20)%64) | v232&v22<<(uint(v24)%64)) | (int64(base.Ui64(v232)>>(uint(v24)%64))&v22 | int64(base.Ui64(v232)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v232)>>(uint(v15)%64))&v13 | int64(base.Ui64(v232)>>(uint(v11)%64))))
			v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v269<<(uint(v11)%64) | v269&v13<<(uint(v15)%64) | (v269&v18<<(uint(v20)%64) | v269&v22<<(uint(v24)%64)) | (int64(base.Ui64(v269)>>(uint(v24)%64))&v22 | int64(base.Ui64(v269)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v269)>>(uint(v15)%64))&v13 | int64(base.Ui64(v269)>>(uint(v11)%64))))
			v308 = int32(0)
		}
	}
	return v308
}
func F_wc_Sha512Transform(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v52 int64
	_ = v52
	var v89 int64
	_ = v89
	var v126 int64
	_ = v126
	var v163 int64
	_ = v163
	var v200 int64
	_ = v200
	var v237 int64
	_ = v237
	var v274 int64
	_ = v274
	var v311 int64
	_ = v311
	var v348 int64
	_ = v348
	var v385 int64
	_ = v385
	var v422 int64
	_ = v422
	var v459 int64
	_ = v459
	var v496 int64
	_ = v496
	var v533 int64
	_ = v533
	var v570 int64
	_ = v570
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v613 int64
	_ = v613
	var v651 int64
	_ = v651
	var v652 int64
	_ = v652
	var v653 int64
	_ = v653
	var v654 int64
	_ = v654
	var v655 int64
	_ = v655
	var v656 int64
	_ = v656
	var v657 int64
	_ = v657
	var v658 int64
	_ = v658
	var v660 int64
	_ = v660
	var v661 int64
	_ = v661
	var v662 int64
	_ = v662
	var v663 int64
	_ = v663
	var v664 int64
	_ = v664
	var v665 int64
	_ = v665
	var v666 int64
	_ = v666
	var v667 int64
	_ = v667
	var v669 int32
	_ = v669
	var v672 int64
	_ = v672
	var v673 int64
	_ = v673
	var v674 int64
	_ = v674
	var v675 int64
	_ = v675
	var v676 int64
	_ = v676
	var v677 int64
	_ = v677
	var v678 int64
	_ = v678
	var v679 int64
	_ = v679
	var v680 int64
	_ = v680
	var v681 int64
	_ = v681
	var v682 int64
	_ = v682
	var v683 int64
	_ = v683
	var v684 int64
	_ = v684
	var v685 int64
	_ = v685
	var v686 int64
	_ = v686
	var v687 int64
	_ = v687
	var v688 int32
	_ = v688
	var v710 int64
	_ = v710
	var v730 int64
	_ = v730
	var v731 int64
	_ = v731
	var v735 int64
	_ = v735
	var v749 int64
	_ = v749
	var v750 int64
	_ = v750
	var v764 int64
	_ = v764
	var v784 int64
	_ = v784
	var v785 int64
	_ = v785
	var v789 int64
	_ = v789
	var v803 int64
	_ = v803
	var v804 int64
	_ = v804
	var v818 int64
	_ = v818
	var v838 int64
	_ = v838
	var v839 int64
	_ = v839
	var v843 int64
	_ = v843
	var v857 int64
	_ = v857
	var v858 int64
	_ = v858
	var v872 int64
	_ = v872
	var v892 int64
	_ = v892
	var v893 int64
	_ = v893
	var v897 int64
	_ = v897
	var v911 int64
	_ = v911
	var v912 int64
	_ = v912
	var v926 int64
	_ = v926
	var v946 int64
	_ = v946
	var v947 int64
	_ = v947
	var v951 int64
	_ = v951
	var v965 int64
	_ = v965
	var v966 int64
	_ = v966
	var v980 int64
	_ = v980
	var v1000 int64
	_ = v1000
	var v1001 int64
	_ = v1001
	var v1005 int64
	_ = v1005
	var v1019 int64
	_ = v1019
	var v1020 int64
	_ = v1020
	var v1034 int64
	_ = v1034
	var v1054 int64
	_ = v1054
	var v1055 int64
	_ = v1055
	var v1059 int64
	_ = v1059
	var v1073 int64
	_ = v1073
	var v1074 int64
	_ = v1074
	var v1088 int64
	_ = v1088
	var v1108 int64
	_ = v1108
	var v1109 int64
	_ = v1109
	var v1113 int64
	_ = v1113
	var v1127 int64
	_ = v1127
	var v1128 int64
	_ = v1128
	var v1142 int64
	_ = v1142
	var v1162 int64
	_ = v1162
	var v1163 int64
	_ = v1163
	var v1167 int64
	_ = v1167
	var v1181 int64
	_ = v1181
	var v1182 int64
	_ = v1182
	var v1196 int64
	_ = v1196
	var v1216 int64
	_ = v1216
	var v1217 int64
	_ = v1217
	var v1221 int64
	_ = v1221
	var v1235 int64
	_ = v1235
	var v1236 int64
	_ = v1236
	var v1250 int64
	_ = v1250
	var v1270 int64
	_ = v1270
	var v1271 int64
	_ = v1271
	var v1275 int64
	_ = v1275
	var v1289 int64
	_ = v1289
	var v1290 int64
	_ = v1290
	var v1304 int64
	_ = v1304
	var v1324 int64
	_ = v1324
	var v1325 int64
	_ = v1325
	var v1329 int64
	_ = v1329
	var v1343 int64
	_ = v1343
	var v1344 int64
	_ = v1344
	var v1358 int64
	_ = v1358
	var v1378 int64
	_ = v1378
	var v1379 int64
	_ = v1379
	var v1383 int64
	_ = v1383
	var v1397 int64
	_ = v1397
	var v1398 int64
	_ = v1398
	var v1412 int64
	_ = v1412
	var v1432 int64
	_ = v1432
	var v1433 int64
	_ = v1433
	var v1437 int64
	_ = v1437
	var v1451 int64
	_ = v1451
	var v1452 int64
	_ = v1452
	var v1466 int64
	_ = v1466
	var v1486 int64
	_ = v1486
	var v1487 int64
	_ = v1487
	var v1491 int64
	_ = v1491
	var v1505 int64
	_ = v1505
	var v1506 int64
	_ = v1506
	var v1520 int64
	_ = v1520
	var v1540 int64
	_ = v1540
	var v1541 int64
	_ = v1541
	var v1545 int64
	_ = v1545
	var v1559 int64
	_ = v1559
	var v1562 int64
	_ = v1562
	var v1564 int32
	_ = v1564
	var v1583 int32
	_ = v1583
	var v1588 int32
	_ = v1588
	v6 = m.G0
	v8 = v6 - int32(128)
	m.G0 = v8
	v10 = int32(-173)
	if l0 == int32(0) {
		v1588 = v10
	} else {
		if l1 == int32(0) {
			v1588 = v10
		} else {
			v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			v16 = int64(56)
			v18 = int64(65280)
			v20 = int64(40)
			v23 = int64(16711680)
			v25 = int64(24)
			v27 = int64(4278190080)
			v29 = int64(8)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v15<<(uint(v16)%64) | v15&v18<<(uint(v20)%64) | (v15&v23<<(uint(v25)%64) | v15&v27<<(uint(v29)%64)) | (int64(base.Ui64(v15)>>(uint(v29)%64))&v27 | int64(base.Ui64(v15)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v15)>>(uint(v20)%64))&v18 | int64(base.Ui64(v15)>>(uint(v16)%64))))
			v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v52<<(uint(v16)%64) | v52&v18<<(uint(v20)%64) | (v52&v23<<(uint(v25)%64) | v52&v27<<(uint(v29)%64)) | (int64(base.Ui64(v52)>>(uint(v29)%64))&v27 | int64(base.Ui64(v52)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v52)>>(uint(v20)%64))&v18 | int64(base.Ui64(v52)>>(uint(v16)%64))))
			v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v89<<(uint(v16)%64) | v89&v18<<(uint(v20)%64) | (v89&v23<<(uint(v25)%64) | v89&v27<<(uint(v29)%64)) | (int64(base.Ui64(v89)>>(uint(v29)%64))&v27 | int64(base.Ui64(v89)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v89)>>(uint(v20)%64))&v18 | int64(base.Ui64(v89)>>(uint(v16)%64))))
			v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v126<<(uint(v16)%64) | v126&v18<<(uint(v20)%64) | (v126&v23<<(uint(v25)%64) | v126&v27<<(uint(v29)%64)) | (int64(base.Ui64(v126)>>(uint(v29)%64))&v27 | int64(base.Ui64(v126)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v126)>>(uint(v20)%64))&v18 | int64(base.Ui64(v126)>>(uint(v16)%64))))
			v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v163<<(uint(v16)%64) | v163&v18<<(uint(v20)%64) | (v163&v23<<(uint(v25)%64) | v163&v27<<(uint(v29)%64)) | (int64(base.Ui64(v163)>>(uint(v29)%64))&v27 | int64(base.Ui64(v163)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v163)>>(uint(v20)%64))&v18 | int64(base.Ui64(v163)>>(uint(v16)%64))))
			v200 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v200<<(uint(v16)%64) | v200&v18<<(uint(v20)%64) | (v200&v23<<(uint(v25)%64) | v200&v27<<(uint(v29)%64)) | (int64(base.Ui64(v200)>>(uint(v29)%64))&v27 | int64(base.Ui64(v200)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v200)>>(uint(v20)%64))&v18 | int64(base.Ui64(v200)>>(uint(v16)%64))))
			v237 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v237<<(uint(v16)%64) | v237&v18<<(uint(v20)%64) | (v237&v23<<(uint(v25)%64) | v237&v27<<(uint(v29)%64)) | (int64(base.Ui64(v237)>>(uint(v29)%64))&v27 | int64(base.Ui64(v237)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v237)>>(uint(v20)%64))&v18 | int64(base.Ui64(v237)>>(uint(v16)%64))))
			v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v274<<(uint(v16)%64) | v274&v18<<(uint(v20)%64) | (v274&v23<<(uint(v25)%64) | v274&v27<<(uint(v29)%64)) | (int64(base.Ui64(v274)>>(uint(v29)%64))&v27 | int64(base.Ui64(v274)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v274)>>(uint(v20)%64))&v18 | int64(base.Ui64(v274)>>(uint(v16)%64))))
			v311 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v311<<(uint(v16)%64) | v311&v18<<(uint(v20)%64) | (v311&v23<<(uint(v25)%64) | v311&v27<<(uint(v29)%64)) | (int64(base.Ui64(v311)>>(uint(v29)%64))&v27 | int64(base.Ui64(v311)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v311)>>(uint(v20)%64))&v18 | int64(base.Ui64(v311)>>(uint(v16)%64))))
			v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = v348<<(uint(v16)%64) | v348&v18<<(uint(v20)%64) | (v348&v23<<(uint(v25)%64) | v348&v27<<(uint(v29)%64)) | (int64(base.Ui64(v348)>>(uint(v29)%64))&v27 | int64(base.Ui64(v348)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v348)>>(uint(v20)%64))&v18 | int64(base.Ui64(v348)>>(uint(v16)%64))))
			v385 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 8))) = v385<<(uint(v16)%64) | v385&v18<<(uint(v20)%64) | (v385&v23<<(uint(v25)%64) | v385&v27<<(uint(v29)%64)) | (int64(base.Ui64(v385)>>(uint(v29)%64))&v27 | int64(base.Ui64(v385)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v385)>>(uint(v20)%64))&v18 | int64(base.Ui64(v385)>>(uint(v16)%64))))
			v422 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v422<<(uint(v16)%64) | v422&v18<<(uint(v20)%64) | (v422&v23<<(uint(v25)%64) | v422&v27<<(uint(v29)%64)) | (int64(base.Ui64(v422)>>(uint(v29)%64))&v27 | int64(base.Ui64(v422)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v422)>>(uint(v20)%64))&v18 | int64(base.Ui64(v422)>>(uint(v16)%64))))
			v459 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v459<<(uint(v16)%64) | v459&v18<<(uint(v20)%64) | (v459&v23<<(uint(v25)%64) | v459&v27<<(uint(v29)%64)) | (int64(base.Ui64(v459)>>(uint(v29)%64))&v27 | int64(base.Ui64(v459)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v459)>>(uint(v20)%64))&v18 | int64(base.Ui64(v459)>>(uint(v16)%64))))
			v496 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8))) = v496<<(uint(v16)%64) | v496&v18<<(uint(v20)%64) | (v496&v23<<(uint(v25)%64) | v496&v27<<(uint(v29)%64)) | (int64(base.Ui64(v496)>>(uint(v29)%64))&v27 | int64(base.Ui64(v496)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v496)>>(uint(v20)%64))&v18 | int64(base.Ui64(v496)>>(uint(v16)%64))))
			v533 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8))) = v533<<(uint(v16)%64) | v533&v18<<(uint(v20)%64) | (v533&v23<<(uint(v25)%64) | v533&v27<<(uint(v29)%64)) | (int64(base.Ui64(v533)>>(uint(v29)%64))&v27 | int64(base.Ui64(v533)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v533)>>(uint(v20)%64))&v18 | int64(base.Ui64(v533)>>(uint(v16)%64))))
			v570 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 8))) = v570<<(uint(v16)%64) | v570&v18<<(uint(v20)%64) | (v570&v23<<(uint(v25)%64) | v570&v27<<(uint(v29)%64)) | (int64(base.Ui64(v570)>>(uint(v29)%64))&v27 | int64(base.Ui64(v570)>>(uint(v25)%64))&v23 | (int64(base.Ui64(v570)>>(uint(v20)%64))&v18 | int64(base.Ui64(v570)>>(uint(v16)%64))))
			v608 = l0 - int32(-64)
			v609 = int32(128)
			base.MemoryCopy(m, v8, v608, v609)
			base.MemoryCopy(m, v608, l1, v609)
			v613 = int64(0)
			v651 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
			v652 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
			v653 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
			v654 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
			v655 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
			v656 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v657 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			v658 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			v660 = v655
			v661 = v656
			v662 = v657
			v663 = v658
			v664 = v651
			v665 = v652
			v666 = v653
			v667 = v654
			v669 = int32(0)
			v672 = v613
			v673 = v613
			v674 = v613
			v675 = v613
			v676 = v613
			v677 = v613
			v678 = v613
			v679 = v613
			v680 = v613
			v681 = v613
			v682 = v613
			v683 = v613
			v684 = v613
			v685 = v613
			v686 = v613
			v687 = v613
			v688 = int32(-16)
			for {
				v710 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987456))), 0, 8)))
				if v669 != 0 {
					v731 = base.I64_rotl(v674, int64(45)) ^ base.I64_rotl(v674, int64(3)) ^ int64(base.Ui64(v674)>>(uint(int64(6))%64)) + v673 + v672 + (base.I64_rotl(v675, int64(63)) ^ base.I64_rotl(v675, int64(56)) ^ int64(base.Ui64(v675)>>(uint(int64(7))%64)))
				} else {
					v730 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
					v731 = v730
				}
				v735 = v731 + (base.I64_rotl(v664, int64(50)) ^ base.I64_rotl(v664, int64(46)) ^ base.I64_rotl(v664, int64(23)) + v710 + ((v665^v666)&v664 ^ v665)) + v667
				v749 = v735 + (base.I64_rotl(v661, int64(36)) ^ base.I64_rotl(v661, int64(30)) ^ base.I64_rotl(v661, int64(25))) + (v663&(v661|v662) | v661&v662)
				v750 = v660 + v735
				v764 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987464))), 0, 8)))
				if v669 != 0 {
					v785 = base.I64_rotl(v677, int64(45)) ^ base.I64_rotl(v677, int64(3)) ^ int64(base.Ui64(v677)>>(uint(int64(6))%64)) + v676 + v675 + (base.I64_rotl(v678, int64(63)) ^ base.I64_rotl(v678, int64(56)) ^ int64(base.Ui64(v678)>>(uint(int64(7))%64)))
				} else {
					v784 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
					v785 = v784
				}
				v789 = v785 + (v750&(v664^v666) ^ v666 + v665 + (base.I64_rotl(v750, int64(50)) ^ base.I64_rotl(v750, int64(46)) ^ base.I64_rotl(v750, int64(23))) + v764)
				v803 = v789 + ((v661|v749)&v662 | v661&v749 + (base.I64_rotl(v749, int64(36)) ^ base.I64_rotl(v749, int64(30)) ^ base.I64_rotl(v749, int64(25))))
				v804 = v663 + v789
				v818 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987472))), 0, 8)))
				if v669 != 0 {
					v839 = v679 + (base.I64_rotl(v731, int64(45)) ^ base.I64_rotl(v731, int64(3)) ^ int64(base.Ui64(v731)>>(uint(int64(6))%64))) + v678 + (base.I64_rotl(v680, int64(63)) ^ base.I64_rotl(v680, int64(56)) ^ int64(base.Ui64(v680)>>(uint(int64(7))%64)))
				} else {
					v838 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
					v839 = v838
				}
				v843 = v839 + (v666 + v818 + (v804&(v664^v750) ^ v664) + (base.I64_rotl(v804, int64(50)) ^ base.I64_rotl(v804, int64(46)) ^ base.I64_rotl(v804, int64(23))))
				v857 = v843 + ((v803|v749)&v661 | v803&v749 + (base.I64_rotl(v803, int64(36)) ^ base.I64_rotl(v803, int64(30)) ^ base.I64_rotl(v803, int64(25))))
				v858 = v662 + v843
				v872 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987480))), 0, 8)))
				if v669 != 0 {
					v893 = base.I64_rotl(v785, int64(45)) ^ base.I64_rotl(v785, int64(3)) ^ int64(base.Ui64(v785)>>(uint(int64(6))%64)) + v681 + v680 + (base.I64_rotl(v682, int64(63)) ^ base.I64_rotl(v682, int64(56)) ^ int64(base.Ui64(v682)>>(uint(int64(7))%64)))
				} else {
					v892 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
					v893 = v892
				}
				v897 = v893 + (v664 + v872 + (v858&(v804^v750) ^ v750) + (base.I64_rotl(v858, int64(50)) ^ base.I64_rotl(v858, int64(46)) ^ base.I64_rotl(v858, int64(23))))
				v911 = v897 + ((v803|v857)&v749 | v803&v857 + (base.I64_rotl(v857, int64(36)) ^ base.I64_rotl(v857, int64(30)) ^ base.I64_rotl(v857, int64(25))))
				v912 = v661 + v897
				v926 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987488))), 0, 8)))
				if v669 != 0 {
					v947 = base.I64_rotl(v839, int64(45)) ^ base.I64_rotl(v839, int64(3)) ^ int64(base.Ui64(v839)>>(uint(int64(6))%64)) + v683 + v682 + (base.I64_rotl(v684, int64(63)) ^ base.I64_rotl(v684, int64(56)) ^ int64(base.Ui64(v684)>>(uint(int64(7))%64)))
				} else {
					v946 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
					v947 = v946
				}
				v951 = v947 + (v750 + v926 + (v912&(v804^v858) ^ v804) + (base.I64_rotl(v912, int64(50)) ^ base.I64_rotl(v912, int64(46)) ^ base.I64_rotl(v912, int64(23))))
				v965 = v951 + ((v911|v857)&v803 | v911&v857 + (base.I64_rotl(v911, int64(36)) ^ base.I64_rotl(v911, int64(30)) ^ base.I64_rotl(v911, int64(25))))
				v966 = v951 + v749
				v980 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987496))), 0, 8)))
				if v669 != 0 {
					v1001 = base.I64_rotl(v893, int64(45)) ^ base.I64_rotl(v893, int64(3)) ^ int64(base.Ui64(v893)>>(uint(int64(6))%64)) + v674 + v684 + (base.I64_rotl(v685, int64(63)) ^ base.I64_rotl(v685, int64(56)) ^ int64(base.Ui64(v685)>>(uint(int64(7))%64)))
				} else {
					v1000 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
					v1001 = v1000
				}
				v1005 = v1001 + (v804 + v980 + (v966&(v912^v858) ^ v858) + (base.I64_rotl(v966, int64(50)) ^ base.I64_rotl(v966, int64(46)) ^ base.I64_rotl(v966, int64(23))))
				v1019 = v1005 + ((v965|v911)&v857 | v965&v911 + (base.I64_rotl(v965, int64(36)) ^ base.I64_rotl(v965, int64(30)) ^ base.I64_rotl(v965, int64(25))))
				v1020 = v803 + v1005
				v1034 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987504))), 0, 8)))
				if v669 != 0 {
					v1055 = base.I64_rotl(v947, int64(45)) ^ base.I64_rotl(v947, int64(3)) ^ int64(base.Ui64(v947)>>(uint(int64(6))%64)) + v677 + v685 + (base.I64_rotl(v686, int64(63)) ^ base.I64_rotl(v686, int64(56)) ^ int64(base.Ui64(v686)>>(uint(int64(7))%64)))
				} else {
					v1054 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
					v1055 = v1054
				}
				v1059 = v1055 + (v858 + v1034 + (v1020&(v912^v966) ^ v912) + (base.I64_rotl(v1020, int64(50)) ^ base.I64_rotl(v1020, int64(46)) ^ base.I64_rotl(v1020, int64(23))))
				v1073 = v1059 + ((v965|v1019)&v911 | v965&v1019 + (base.I64_rotl(v1019, int64(36)) ^ base.I64_rotl(v1019, int64(30)) ^ base.I64_rotl(v1019, int64(25))))
				v1074 = v857 + v1059
				v1088 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987512))), 0, 8)))
				if v669 != 0 {
					v1109 = v731 + v686 + (base.I64_rotl(v1001, int64(45)) ^ base.I64_rotl(v1001, int64(3)) ^ int64(base.Ui64(v1001)>>(uint(int64(6))%64))) + (base.I64_rotl(v687, int64(63)) ^ base.I64_rotl(v687, int64(56)) ^ int64(base.Ui64(v687)>>(uint(int64(7))%64)))
				} else {
					v1108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
					v1109 = v1108
				}
				v1113 = v1109 + (v912 + v1088 + (v1074&(v1020^v966) ^ v966) + (base.I64_rotl(v1074, int64(50)) ^ base.I64_rotl(v1074, int64(46)) ^ base.I64_rotl(v1074, int64(23))))
				v1127 = v1113 + ((v1073|v1019)&v965 | v1073&v1019 + (base.I64_rotl(v1073, int64(36)) ^ base.I64_rotl(v1073, int64(30)) ^ base.I64_rotl(v1073, int64(25))))
				v1128 = v911 + v1113
				v1142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987520))), 0, 8)))
				if v669 != 0 {
					v1163 = base.I64_rotl(v1055, int64(45)) ^ base.I64_rotl(v1055, int64(3)) ^ int64(base.Ui64(v1055)>>(uint(int64(6))%64)) + v785 + v687 + (base.I64_rotl(v673, int64(63)) ^ base.I64_rotl(v673, int64(56)) ^ int64(base.Ui64(v673)>>(uint(int64(7))%64)))
				} else {
					v1162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
					v1163 = v1162
				}
				v1167 = v1163 + (v966 + v1142 + (v1128&(v1020^v1074) ^ v1020) + (base.I64_rotl(v1128, int64(50)) ^ base.I64_rotl(v1128, int64(46)) ^ base.I64_rotl(v1128, int64(23))))
				v1181 = v1167 + ((v1073|v1127)&v1019 | v1073&v1127 + (base.I64_rotl(v1127, int64(36)) ^ base.I64_rotl(v1127, int64(30)) ^ base.I64_rotl(v1127, int64(25))))
				v1182 = v965 + v1167
				v1196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987528))), 0, 8)))
				if v669 != 0 {
					v1217 = base.I64_rotl(v1109, int64(45)) ^ base.I64_rotl(v1109, int64(3)) ^ int64(base.Ui64(v1109)>>(uint(int64(6))%64)) + v839 + v673 + (base.I64_rotl(v676, int64(63)) ^ base.I64_rotl(v676, int64(56)) ^ int64(base.Ui64(v676)>>(uint(int64(7))%64)))
				} else {
					v1216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8)))
					v1217 = v1216
				}
				v1221 = v1217 + (v1020 + v1196 + (v1182&(v1128^v1074) ^ v1074) + (base.I64_rotl(v1182, int64(50)) ^ base.I64_rotl(v1182, int64(46)) ^ base.I64_rotl(v1182, int64(23))))
				v1235 = v1221 + ((v1181|v1127)&v1073 | v1181&v1127 + (base.I64_rotl(v1181, int64(36)) ^ base.I64_rotl(v1181, int64(30)) ^ base.I64_rotl(v1181, int64(25))))
				v1236 = v1221 + v1019
				v1250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987536))), 0, 8)))
				if v669 != 0 {
					v1271 = base.I64_rotl(v1163, int64(45)) ^ base.I64_rotl(v1163, int64(3)) ^ int64(base.Ui64(v1163)>>(uint(int64(6))%64)) + v893 + v676 + (base.I64_rotl(v679, int64(63)) ^ base.I64_rotl(v679, int64(56)) ^ int64(base.Ui64(v679)>>(uint(int64(7))%64)))
				} else {
					v1270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
					v1271 = v1270
				}
				v1275 = v1271 + (v1074 + v1250 + (v1236&(v1128^v1182) ^ v1128) + (base.I64_rotl(v1236, int64(50)) ^ base.I64_rotl(v1236, int64(46)) ^ base.I64_rotl(v1236, int64(23))))
				v1289 = v1275 + ((v1235|v1181)&v1127 | v1235&v1181 + (base.I64_rotl(v1235, int64(36)) ^ base.I64_rotl(v1235, int64(30)) ^ base.I64_rotl(v1235, int64(25))))
				v1290 = v1073 + v1275
				v1304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987544))), 0, 8)))
				if v669 != 0 {
					v1325 = base.I64_rotl(v1217, int64(45)) ^ base.I64_rotl(v1217, int64(3)) ^ int64(base.Ui64(v1217)>>(uint(int64(6))%64)) + v947 + v679 + (base.I64_rotl(v681, int64(63)) ^ base.I64_rotl(v681, int64(56)) ^ int64(base.Ui64(v681)>>(uint(int64(7))%64)))
				} else {
					v1324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
					v1325 = v1324
				}
				v1329 = v1325 + (v1128 + v1304 + (v1290&(v1236^v1182) ^ v1182) + (base.I64_rotl(v1290, int64(50)) ^ base.I64_rotl(v1290, int64(46)) ^ base.I64_rotl(v1290, int64(23))))
				v1343 = v1329 + ((v1235|v1289)&v1181 | v1235&v1289 + (base.I64_rotl(v1289, int64(36)) ^ base.I64_rotl(v1289, int64(30)) ^ base.I64_rotl(v1289, int64(25))))
				v1344 = v1329 + v1127
				v1358 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987552))), 0, 8)))
				if v669 != 0 {
					v1379 = base.I64_rotl(v1271, int64(45)) ^ base.I64_rotl(v1271, int64(3)) ^ int64(base.Ui64(v1271)>>(uint(int64(6))%64)) + v1001 + v681 + (base.I64_rotl(v683, int64(63)) ^ base.I64_rotl(v683, int64(56)) ^ int64(base.Ui64(v683)>>(uint(int64(7))%64)))
				} else {
					v1378 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
					v1379 = v1378
				}
				v1383 = v1379 + (v1182 + v1358 + (v1344&(v1236^v1290) ^ v1236) + (base.I64_rotl(v1344, int64(50)) ^ base.I64_rotl(v1344, int64(46)) ^ base.I64_rotl(v1344, int64(23))))
				v1397 = v1383 + ((v1343|v1289)&v1235 | v1343&v1289 + (base.I64_rotl(v1343, int64(36)) ^ base.I64_rotl(v1343, int64(30)) ^ base.I64_rotl(v1343, int64(25))))
				v1398 = v1181 + v1383
				v1412 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987560))), 0, 8)))
				if v669 != 0 {
					v1433 = base.I64_rotl(v1325, int64(45)) ^ base.I64_rotl(v1325, int64(3)) ^ int64(base.Ui64(v1325)>>(uint(int64(6))%64)) + v1055 + v683 + (base.I64_rotl(v674, int64(63)) ^ base.I64_rotl(v674, int64(56)) ^ int64(base.Ui64(v674)>>(uint(int64(7))%64)))
				} else {
					v1432 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8)))
					v1433 = v1432
				}
				v1437 = v1433 + (v1236 + v1412 + (v1398&(v1290^v1344) ^ v1290) + (base.I64_rotl(v1398, int64(50)) ^ base.I64_rotl(v1398, int64(46)) ^ base.I64_rotl(v1398, int64(23))))
				v1451 = v1437 + ((v1397|v1343)&v1289 | v1397&v1343 + (base.I64_rotl(v1397, int64(36)) ^ base.I64_rotl(v1397, int64(30)) ^ base.I64_rotl(v1397, int64(25))))
				v1452 = v1235 + v1437
				v1466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987568))), 0, 8)))
				if v669 != 0 {
					v1487 = base.I64_rotl(v1379, int64(45)) ^ base.I64_rotl(v1379, int64(3)) ^ int64(base.Ui64(v1379)>>(uint(int64(6))%64)) + v1109 + v674 + (base.I64_rotl(v677, int64(63)) ^ base.I64_rotl(v677, int64(56)) ^ int64(base.Ui64(v677)>>(uint(int64(7))%64)))
				} else {
					v1486 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
					v1487 = v1486
				}
				v1491 = v1487 + (v1290 + v1466 + (v1452&(v1398^v1344) ^ v1344) + (base.I64_rotl(v1452, int64(50)) ^ base.I64_rotl(v1452, int64(46)) ^ base.I64_rotl(v1452, int64(23))))
				v1505 = v1491 + ((v1397|v1451)&v1343 | v1397&v1451 + (base.I64_rotl(v1451, int64(36)) ^ base.I64_rotl(v1451, int64(30)) ^ base.I64_rotl(v1451, int64(25))))
				v1506 = v1491 + v1289
				v1520 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+int32(15987576))), 0, 8)))
				if v669 != 0 {
					v1541 = base.I64_rotl(v1433, int64(45)) ^ base.I64_rotl(v1433, int64(3)) ^ int64(base.Ui64(v1433)>>(uint(int64(6))%64)) + v1163 + v677 + (base.I64_rotl(v731, int64(63)) ^ base.I64_rotl(v731, int64(56)) ^ int64(base.Ui64(v731)>>(uint(int64(7))%64)))
				} else {
					v1540 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
					v1541 = v1540
				}
				v1545 = v1541 + (v1344 + v1520 + (v1506&(v1452^v1398) ^ v1398) + (base.I64_rotl(v1506, int64(50)) ^ base.I64_rotl(v1506, int64(46)) ^ base.I64_rotl(v1506, int64(23))))
				v1559 = v1545 + ((v1505|v1451)&v1397 | v1505&v1451 + (base.I64_rotl(v1505, int64(36)) ^ base.I64_rotl(v1505, int64(30)) ^ base.I64_rotl(v1505, int64(25))))
				v1562 = v1343 + v1545
				v1564 = v688 + int32(16)
				if base.Ui32(v1564) < base.Ui32(int32(64)) {
					v660 = v1397
					v661 = v1559
					v662 = v1505
					v663 = v1451
					v664 = v1562
					v665 = v1452
					v666 = v1506
					v667 = v1398
					v669 = v669 + int32(128)
					v672 = v731
					v673 = v1217
					v674 = v1487
					v675 = v785
					v676 = v1271
					v677 = v1541
					v678 = v839
					v679 = v1325
					v680 = v893
					v681 = v1379
					v682 = v947
					v683 = v1433
					v684 = v1001
					v685 = v1055
					v686 = v1109
					v687 = v1163
					v688 = v1564
					continue
				} else {
					break
				}
				break
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v1398 + v654
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v1452 + v652
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v1506 + v653
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v1562 + v651
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v1397 + v655
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v1451 + v658
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v1505 + v657
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v1559 + v656
			v1583 = base.AtomicFence(m)
			base.MemoryCopy(m, v608, v8, int32(128))
			v1588 = int32(0)
		}
	}
	m.G0 = v8 + int32(128)
	return v1588
}
func F_wc_Sha512Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v74 int64
	_ = v74
	var v76 int64
	_ = v76
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v108 int64
	_ = v108
	var v145 int64
	_ = v145
	var v182 int64
	_ = v182
	var v219 int64
	_ = v219
	var v256 int64
	_ = v256
	var v293 int64
	_ = v293
	var v330 int64
	_ = v330
	var v367 int64
	_ = v367
	var v404 int64
	_ = v404
	var v441 int64
	_ = v441
	var v478 int64
	_ = v478
	var v515 int64
	_ = v515
	var v552 int64
	_ = v552
	var v589 int64
	_ = v589
	var v626 int64
	_ = v626
	var v663 int64
	_ = v663
	var v701 int64
	_ = v701
	var v702 int64
	_ = v702
	var v703 int64
	_ = v703
	var v704 int64
	_ = v704
	var v705 int64
	_ = v705
	var v706 int64
	_ = v706
	var v707 int64
	_ = v707
	var v708 int64
	_ = v708
	var v710 int64
	_ = v710
	var v711 int64
	_ = v711
	var v712 int64
	_ = v712
	var v713 int64
	_ = v713
	var v714 int64
	_ = v714
	var v715 int64
	_ = v715
	var v716 int64
	_ = v716
	var v717 int64
	_ = v717
	var v719 int32
	_ = v719
	var v722 int64
	_ = v722
	var v723 int64
	_ = v723
	var v724 int64
	_ = v724
	var v725 int64
	_ = v725
	var v726 int64
	_ = v726
	var v727 int64
	_ = v727
	var v728 int64
	_ = v728
	var v729 int64
	_ = v729
	var v730 int64
	_ = v730
	var v731 int64
	_ = v731
	var v732 int64
	_ = v732
	var v733 int64
	_ = v733
	var v734 int64
	_ = v734
	var v735 int64
	_ = v735
	var v736 int64
	_ = v736
	var v737 int64
	_ = v737
	var v738 int32
	_ = v738
	var v760 int64
	_ = v760
	var v780 int64
	_ = v780
	var v781 int64
	_ = v781
	var v785 int64
	_ = v785
	var v799 int64
	_ = v799
	var v800 int64
	_ = v800
	var v814 int64
	_ = v814
	var v834 int64
	_ = v834
	var v835 int64
	_ = v835
	var v839 int64
	_ = v839
	var v853 int64
	_ = v853
	var v854 int64
	_ = v854
	var v868 int64
	_ = v868
	var v888 int64
	_ = v888
	var v889 int64
	_ = v889
	var v893 int64
	_ = v893
	var v907 int64
	_ = v907
	var v908 int64
	_ = v908
	var v922 int64
	_ = v922
	var v942 int64
	_ = v942
	var v943 int64
	_ = v943
	var v947 int64
	_ = v947
	var v961 int64
	_ = v961
	var v962 int64
	_ = v962
	var v976 int64
	_ = v976
	var v996 int64
	_ = v996
	var v997 int64
	_ = v997
	var v1001 int64
	_ = v1001
	var v1015 int64
	_ = v1015
	var v1016 int64
	_ = v1016
	var v1030 int64
	_ = v1030
	var v1050 int64
	_ = v1050
	var v1051 int64
	_ = v1051
	var v1055 int64
	_ = v1055
	var v1069 int64
	_ = v1069
	var v1070 int64
	_ = v1070
	var v1084 int64
	_ = v1084
	var v1104 int64
	_ = v1104
	var v1105 int64
	_ = v1105
	var v1109 int64
	_ = v1109
	var v1123 int64
	_ = v1123
	var v1124 int64
	_ = v1124
	var v1138 int64
	_ = v1138
	var v1158 int64
	_ = v1158
	var v1159 int64
	_ = v1159
	var v1163 int64
	_ = v1163
	var v1177 int64
	_ = v1177
	var v1178 int64
	_ = v1178
	var v1192 int64
	_ = v1192
	var v1212 int64
	_ = v1212
	var v1213 int64
	_ = v1213
	var v1217 int64
	_ = v1217
	var v1231 int64
	_ = v1231
	var v1232 int64
	_ = v1232
	var v1246 int64
	_ = v1246
	var v1266 int64
	_ = v1266
	var v1267 int64
	_ = v1267
	var v1271 int64
	_ = v1271
	var v1285 int64
	_ = v1285
	var v1286 int64
	_ = v1286
	var v1300 int64
	_ = v1300
	var v1320 int64
	_ = v1320
	var v1321 int64
	_ = v1321
	var v1325 int64
	_ = v1325
	var v1339 int64
	_ = v1339
	var v1340 int64
	_ = v1340
	var v1354 int64
	_ = v1354
	var v1374 int64
	_ = v1374
	var v1375 int64
	_ = v1375
	var v1379 int64
	_ = v1379
	var v1393 int64
	_ = v1393
	var v1394 int64
	_ = v1394
	var v1408 int64
	_ = v1408
	var v1428 int64
	_ = v1428
	var v1429 int64
	_ = v1429
	var v1433 int64
	_ = v1433
	var v1447 int64
	_ = v1447
	var v1448 int64
	_ = v1448
	var v1462 int64
	_ = v1462
	var v1482 int64
	_ = v1482
	var v1483 int64
	_ = v1483
	var v1487 int64
	_ = v1487
	var v1501 int64
	_ = v1501
	var v1502 int64
	_ = v1502
	var v1516 int64
	_ = v1516
	var v1536 int64
	_ = v1536
	var v1537 int64
	_ = v1537
	var v1541 int64
	_ = v1541
	var v1555 int64
	_ = v1555
	var v1556 int64
	_ = v1556
	var v1570 int64
	_ = v1570
	var v1590 int64
	_ = v1590
	var v1591 int64
	_ = v1591
	var v1595 int64
	_ = v1595
	var v1609 int64
	_ = v1609
	var v1612 int64
	_ = v1612
	var v1614 int32
	_ = v1614
	var v1633 int32
	_ = v1633
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1655 int64
	_ = v1655
	var v1656 int64
	_ = v1656
	var v1658 int64
	_ = v1658
	var v1660 int64
	_ = v1660
	var v1663 int64
	_ = v1663
	var v1665 int64
	_ = v1665
	var v1667 int64
	_ = v1667
	var v1669 int64
	_ = v1669
	var v1692 int64
	_ = v1692
	var v1729 int64
	_ = v1729
	var v1766 int64
	_ = v1766
	var v1803 int64
	_ = v1803
	var v1840 int64
	_ = v1840
	var v1877 int64
	_ = v1877
	var v1914 int64
	_ = v1914
	var v1951 int64
	_ = v1951
	var v1988 int64
	_ = v1988
	var v2025 int64
	_ = v2025
	var v2062 int64
	_ = v2062
	var v2099 int64
	_ = v2099
	var v2136 int64
	_ = v2136
	var v2173 int64
	_ = v2173
	var v2210 int64
	_ = v2210
	var v2247 int64
	_ = v2247
	var v2285 int64
	_ = v2285
	var v2286 int64
	_ = v2286
	var v2287 int64
	_ = v2287
	var v2288 int64
	_ = v2288
	var v2289 int64
	_ = v2289
	var v2290 int64
	_ = v2290
	var v2291 int64
	_ = v2291
	var v2292 int64
	_ = v2292
	var v2294 int64
	_ = v2294
	var v2295 int64
	_ = v2295
	var v2296 int64
	_ = v2296
	var v2297 int64
	_ = v2297
	var v2298 int64
	_ = v2298
	var v2299 int64
	_ = v2299
	var v2300 int64
	_ = v2300
	var v2301 int64
	_ = v2301
	var v2303 int32
	_ = v2303
	var v2306 int64
	_ = v2306
	var v2307 int64
	_ = v2307
	var v2308 int64
	_ = v2308
	var v2309 int64
	_ = v2309
	var v2310 int64
	_ = v2310
	var v2311 int64
	_ = v2311
	var v2312 int64
	_ = v2312
	var v2313 int64
	_ = v2313
	var v2314 int64
	_ = v2314
	var v2315 int64
	_ = v2315
	var v2316 int64
	_ = v2316
	var v2317 int64
	_ = v2317
	var v2318 int64
	_ = v2318
	var v2319 int64
	_ = v2319
	var v2320 int64
	_ = v2320
	var v2321 int64
	_ = v2321
	var v2322 int32
	_ = v2322
	var v2344 int64
	_ = v2344
	var v2364 int64
	_ = v2364
	var v2365 int64
	_ = v2365
	var v2369 int64
	_ = v2369
	var v2383 int64
	_ = v2383
	var v2384 int64
	_ = v2384
	var v2398 int64
	_ = v2398
	var v2418 int64
	_ = v2418
	var v2419 int64
	_ = v2419
	var v2423 int64
	_ = v2423
	var v2437 int64
	_ = v2437
	var v2438 int64
	_ = v2438
	var v2452 int64
	_ = v2452
	var v2472 int64
	_ = v2472
	var v2473 int64
	_ = v2473
	var v2477 int64
	_ = v2477
	var v2491 int64
	_ = v2491
	var v2492 int64
	_ = v2492
	var v2506 int64
	_ = v2506
	var v2526 int64
	_ = v2526
	var v2527 int64
	_ = v2527
	var v2531 int64
	_ = v2531
	var v2545 int64
	_ = v2545
	var v2546 int64
	_ = v2546
	var v2560 int64
	_ = v2560
	var v2580 int64
	_ = v2580
	var v2581 int64
	_ = v2581
	var v2585 int64
	_ = v2585
	var v2599 int64
	_ = v2599
	var v2600 int64
	_ = v2600
	var v2614 int64
	_ = v2614
	var v2634 int64
	_ = v2634
	var v2635 int64
	_ = v2635
	var v2639 int64
	_ = v2639
	var v2653 int64
	_ = v2653
	var v2654 int64
	_ = v2654
	var v2668 int64
	_ = v2668
	var v2688 int64
	_ = v2688
	var v2689 int64
	_ = v2689
	var v2693 int64
	_ = v2693
	var v2707 int64
	_ = v2707
	var v2708 int64
	_ = v2708
	var v2722 int64
	_ = v2722
	var v2742 int64
	_ = v2742
	var v2743 int64
	_ = v2743
	var v2747 int64
	_ = v2747
	var v2761 int64
	_ = v2761
	var v2762 int64
	_ = v2762
	var v2776 int64
	_ = v2776
	var v2796 int64
	_ = v2796
	var v2797 int64
	_ = v2797
	var v2801 int64
	_ = v2801
	var v2815 int64
	_ = v2815
	var v2816 int64
	_ = v2816
	var v2830 int64
	_ = v2830
	var v2850 int64
	_ = v2850
	var v2851 int64
	_ = v2851
	var v2855 int64
	_ = v2855
	var v2869 int64
	_ = v2869
	var v2870 int64
	_ = v2870
	var v2884 int64
	_ = v2884
	var v2904 int64
	_ = v2904
	var v2905 int64
	_ = v2905
	var v2909 int64
	_ = v2909
	var v2923 int64
	_ = v2923
	var v2924 int64
	_ = v2924
	var v2938 int64
	_ = v2938
	var v2958 int64
	_ = v2958
	var v2959 int64
	_ = v2959
	var v2963 int64
	_ = v2963
	var v2977 int64
	_ = v2977
	var v2978 int64
	_ = v2978
	var v2992 int64
	_ = v2992
	var v3012 int64
	_ = v3012
	var v3013 int64
	_ = v3013
	var v3017 int64
	_ = v3017
	var v3031 int64
	_ = v3031
	var v3032 int64
	_ = v3032
	var v3046 int64
	_ = v3046
	var v3066 int64
	_ = v3066
	var v3067 int64
	_ = v3067
	var v3071 int64
	_ = v3071
	var v3085 int64
	_ = v3085
	var v3086 int64
	_ = v3086
	var v3100 int64
	_ = v3100
	var v3120 int64
	_ = v3120
	var v3121 int64
	_ = v3121
	var v3125 int64
	_ = v3125
	var v3139 int64
	_ = v3139
	var v3140 int64
	_ = v3140
	var v3154 int64
	_ = v3154
	var v3174 int64
	_ = v3174
	var v3175 int64
	_ = v3175
	var v3179 int64
	_ = v3179
	var v3193 int64
	_ = v3193
	var v3196 int64
	_ = v3196
	var v3198 int32
	_ = v3198
	var v3217 int32
	_ = v3217
	var v3218 int32
	_ = v3218
	var v3219 int32
	_ = v3219
	var v3221 int32
	_ = v3221
	var v3225 int32
	_ = v3225
	var v3226 int32
	_ = v3226
	var v3246 int32
	_ = v3246
	if l0 == int32(0) {
		return int32(-173)
	} else {
		if l1 == int32(0) {
			if l1|l2 != 0 {
				v20 = int32(-173)
			} else {
				v20 = int32(0)
			}
			return v20
		} else {
			v22 = m.G0
			v24 = v22 - int32(16)
			m.G0 = v24
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
			if base.Ui32(int32(127)) < base.Ui32(v27) {
				v3246 = int32(-132)
			} else {
				v30 = int32(0)
				if l2 == v30 {
					v3246 = v30
				} else {
					v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
					v35 = v33 + base.I64_extend_i32_u(l2)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = v35
					if base.Ui64(v35) < base.Ui64(v33) {
						v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8))) = v38 + int64(1)
					} else {
					}
					v43 = l0 - int32(-64)
					if v27 == int32(0) {
						v1636 = l1
						v1637 = l2
					} else {
						v49 = int32(128) - v27
						if base.Ui32(v49) <= base.Ui32(l2) {
							v51 = int32(-1)
						} else {
							v51 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v51
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
						v59 = v53&v49 | l2&(v55^int32(-1))
						if v59 == int32(0) {
							v1636 = l1
							v1637 = l2
						} else {
							if v59 != 0 {
								base.MemoryCopy(m, v27+v43, l1, v59)
							} else {
							}
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
							v65 = v64 + v59
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v65
							v67 = l2 - v59
							v68 = l1 + v59
							if v65 != int32(128) {
								v1636 = v68
								v1637 = v67
							} else {
								v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
								v72 = int64(56)
								v74 = int64(65280)
								v76 = int64(40)
								v79 = int64(16711680)
								v81 = int64(24)
								v83 = int64(4278190080)
								v85 = int64(8)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v71<<(uint(v72)%64) | v71&v74<<(uint(v76)%64) | (v71&v79<<(uint(v81)%64) | v71&v83<<(uint(v85)%64)) | (int64(base.Ui64(v71)>>(uint(v85)%64))&v83 | int64(base.Ui64(v71)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v71)>>(uint(v76)%64))&v74 | int64(base.Ui64(v71)>>(uint(v72)%64))))
								v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v108<<(uint(v72)%64) | v108&v74<<(uint(v76)%64) | (v108&v79<<(uint(v81)%64) | v108&v83<<(uint(v85)%64)) | (int64(base.Ui64(v108)>>(uint(v85)%64))&v83 | int64(base.Ui64(v108)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v108)>>(uint(v76)%64))&v74 | int64(base.Ui64(v108)>>(uint(v72)%64))))
								v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = v145<<(uint(v72)%64) | v145&v74<<(uint(v76)%64) | (v145&v79<<(uint(v81)%64) | v145&v83<<(uint(v85)%64)) | (int64(base.Ui64(v145)>>(uint(v85)%64))&v83 | int64(base.Ui64(v145)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v145)>>(uint(v76)%64))&v74 | int64(base.Ui64(v145)>>(uint(v72)%64))))
								v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v182<<(uint(v72)%64) | v182&v74<<(uint(v76)%64) | (v182&v79<<(uint(v81)%64) | v182&v83<<(uint(v85)%64)) | (int64(base.Ui64(v182)>>(uint(v85)%64))&v83 | int64(base.Ui64(v182)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v182)>>(uint(v76)%64))&v74 | int64(base.Ui64(v182)>>(uint(v72)%64))))
								v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v219<<(uint(v72)%64) | v219&v74<<(uint(v76)%64) | (v219&v79<<(uint(v81)%64) | v219&v83<<(uint(v85)%64)) | (int64(base.Ui64(v219)>>(uint(v85)%64))&v83 | int64(base.Ui64(v219)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v219)>>(uint(v76)%64))&v74 | int64(base.Ui64(v219)>>(uint(v72)%64))))
								v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v256<<(uint(v72)%64) | v256&v74<<(uint(v76)%64) | (v256&v79<<(uint(v81)%64) | v256&v83<<(uint(v85)%64)) | (int64(base.Ui64(v256)>>(uint(v85)%64))&v83 | int64(base.Ui64(v256)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v256)>>(uint(v76)%64))&v74 | int64(base.Ui64(v256)>>(uint(v72)%64))))
								v293 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v293<<(uint(v72)%64) | v293&v74<<(uint(v76)%64) | (v293&v79<<(uint(v81)%64) | v293&v83<<(uint(v85)%64)) | (int64(base.Ui64(v293)>>(uint(v85)%64))&v83 | int64(base.Ui64(v293)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v293)>>(uint(v76)%64))&v74 | int64(base.Ui64(v293)>>(uint(v72)%64))))
								v330 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v330<<(uint(v72)%64) | v330&v74<<(uint(v76)%64) | (v330&v79<<(uint(v81)%64) | v330&v83<<(uint(v85)%64)) | (int64(base.Ui64(v330)>>(uint(v85)%64))&v83 | int64(base.Ui64(v330)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v330)>>(uint(v76)%64))&v74 | int64(base.Ui64(v330)>>(uint(v72)%64))))
								v367 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = v367<<(uint(v72)%64) | v367&v74<<(uint(v76)%64) | (v367&v79<<(uint(v81)%64) | v367&v83<<(uint(v85)%64)) | (int64(base.Ui64(v367)>>(uint(v85)%64))&v83 | int64(base.Ui64(v367)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v367)>>(uint(v76)%64))&v74 | int64(base.Ui64(v367)>>(uint(v72)%64))))
								v404 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8))) = v404<<(uint(v72)%64) | v404&v74<<(uint(v76)%64) | (v404&v79<<(uint(v81)%64) | v404&v83<<(uint(v85)%64)) | (int64(base.Ui64(v404)>>(uint(v85)%64))&v83 | int64(base.Ui64(v404)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v404)>>(uint(v76)%64))&v74 | int64(base.Ui64(v404)>>(uint(v72)%64))))
								v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v441<<(uint(v72)%64) | v441&v74<<(uint(v76)%64) | (v441&v79<<(uint(v81)%64) | v441&v83<<(uint(v85)%64)) | (int64(base.Ui64(v441)>>(uint(v85)%64))&v83 | int64(base.Ui64(v441)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v441)>>(uint(v76)%64))&v74 | int64(base.Ui64(v441)>>(uint(v72)%64))))
								v478 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = v478<<(uint(v72)%64) | v478&v74<<(uint(v76)%64) | (v478&v79<<(uint(v81)%64) | v478&v83<<(uint(v85)%64)) | (int64(base.Ui64(v478)>>(uint(v85)%64))&v83 | int64(base.Ui64(v478)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v478)>>(uint(v76)%64))&v74 | int64(base.Ui64(v478)>>(uint(v72)%64))))
								v515 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8))) = v515<<(uint(v72)%64) | v515&v74<<(uint(v76)%64) | (v515&v79<<(uint(v81)%64) | v515&v83<<(uint(v85)%64)) | (int64(base.Ui64(v515)>>(uint(v85)%64))&v83 | int64(base.Ui64(v515)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v515)>>(uint(v76)%64))&v74 | int64(base.Ui64(v515)>>(uint(v72)%64))))
								v552 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8))) = v552<<(uint(v72)%64) | v552&v74<<(uint(v76)%64) | (v552&v79<<(uint(v81)%64) | v552&v83<<(uint(v85)%64)) | (int64(base.Ui64(v552)>>(uint(v85)%64))&v83 | int64(base.Ui64(v552)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v552)>>(uint(v76)%64))&v74 | int64(base.Ui64(v552)>>(uint(v72)%64))))
								v589 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v589<<(uint(v72)%64) | v589&v74<<(uint(v76)%64) | (v589&v79<<(uint(v81)%64) | v589&v83<<(uint(v85)%64)) | (int64(base.Ui64(v589)>>(uint(v85)%64))&v83 | int64(base.Ui64(v589)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v589)>>(uint(v76)%64))&v74 | int64(base.Ui64(v589)>>(uint(v72)%64))))
								v626 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v626<<(uint(v72)%64) | v626&v74<<(uint(v76)%64) | (v626&v79<<(uint(v81)%64) | v626&v83<<(uint(v85)%64)) | (int64(base.Ui64(v626)>>(uint(v85)%64))&v83 | int64(base.Ui64(v626)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v626)>>(uint(v76)%64))&v74 | int64(base.Ui64(v626)>>(uint(v72)%64))))
								v663 = int64(0)
								v701 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
								v702 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
								v703 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
								v704 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
								v705 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
								v706 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
								v707 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
								v708 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
								v710 = v705
								v711 = v706
								v712 = v707
								v713 = v708
								v714 = v701
								v715 = v702
								v716 = v703
								v717 = v704
								v719 = int32(0)
								v722 = v663
								v723 = v663
								v724 = v663
								v725 = v663
								v726 = v663
								v727 = v663
								v728 = v663
								v729 = v663
								v730 = v663
								v731 = v663
								v732 = v663
								v733 = v663
								v734 = v663
								v735 = v663
								v736 = v663
								v737 = v663
								v738 = int32(-16)
								for {
									v760 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987456))), 0, 8)))
									if v719 != 0 {
										v781 = base.I64_rotl(v724, int64(45)) ^ base.I64_rotl(v724, int64(3)) ^ int64(base.Ui64(v724)>>(uint(int64(6))%64)) + v723 + v722 + (base.I64_rotl(v725, int64(63)) ^ base.I64_rotl(v725, int64(56)) ^ int64(base.Ui64(v725)>>(uint(int64(7))%64)))
									} else {
										v780 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
										v781 = v780
									}
									v785 = v781 + (base.I64_rotl(v714, int64(50)) ^ base.I64_rotl(v714, int64(46)) ^ base.I64_rotl(v714, int64(23)) + v760 + ((v715^v716)&v714 ^ v715)) + v717
									v799 = v785 + (base.I64_rotl(v711, int64(36)) ^ base.I64_rotl(v711, int64(30)) ^ base.I64_rotl(v711, int64(25))) + (v713&(v711|v712) | v711&v712)
									v800 = v710 + v785
									v814 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987464))), 0, 8)))
									if v719 != 0 {
										v835 = base.I64_rotl(v727, int64(45)) ^ base.I64_rotl(v727, int64(3)) ^ int64(base.Ui64(v727)>>(uint(int64(6))%64)) + v726 + v725 + (base.I64_rotl(v728, int64(63)) ^ base.I64_rotl(v728, int64(56)) ^ int64(base.Ui64(v728)>>(uint(int64(7))%64)))
									} else {
										v834 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
										v835 = v834
									}
									v839 = v835 + (v800&(v714^v716) ^ v716 + v715 + (base.I64_rotl(v800, int64(50)) ^ base.I64_rotl(v800, int64(46)) ^ base.I64_rotl(v800, int64(23))) + v814)
									v853 = v839 + ((v711|v799)&v712 | v711&v799 + (base.I64_rotl(v799, int64(36)) ^ base.I64_rotl(v799, int64(30)) ^ base.I64_rotl(v799, int64(25))))
									v854 = v713 + v839
									v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987472))), 0, 8)))
									if v719 != 0 {
										v889 = v729 + (base.I64_rotl(v781, int64(45)) ^ base.I64_rotl(v781, int64(3)) ^ int64(base.Ui64(v781)>>(uint(int64(6))%64))) + v728 + (base.I64_rotl(v730, int64(63)) ^ base.I64_rotl(v730, int64(56)) ^ int64(base.Ui64(v730)>>(uint(int64(7))%64)))
									} else {
										v888 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
										v889 = v888
									}
									v893 = v889 + (v716 + v868 + (v854&(v714^v800) ^ v714) + (base.I64_rotl(v854, int64(50)) ^ base.I64_rotl(v854, int64(46)) ^ base.I64_rotl(v854, int64(23))))
									v907 = v893 + ((v853|v799)&v711 | v853&v799 + (base.I64_rotl(v853, int64(36)) ^ base.I64_rotl(v853, int64(30)) ^ base.I64_rotl(v853, int64(25))))
									v908 = v712 + v893
									v922 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987480))), 0, 8)))
									if v719 != 0 {
										v943 = base.I64_rotl(v835, int64(45)) ^ base.I64_rotl(v835, int64(3)) ^ int64(base.Ui64(v835)>>(uint(int64(6))%64)) + v731 + v730 + (base.I64_rotl(v732, int64(63)) ^ base.I64_rotl(v732, int64(56)) ^ int64(base.Ui64(v732)>>(uint(int64(7))%64)))
									} else {
										v942 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
										v943 = v942
									}
									v947 = v943 + (v714 + v922 + (v908&(v854^v800) ^ v800) + (base.I64_rotl(v908, int64(50)) ^ base.I64_rotl(v908, int64(46)) ^ base.I64_rotl(v908, int64(23))))
									v961 = v947 + ((v853|v907)&v799 | v853&v907 + (base.I64_rotl(v907, int64(36)) ^ base.I64_rotl(v907, int64(30)) ^ base.I64_rotl(v907, int64(25))))
									v962 = v711 + v947
									v976 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987488))), 0, 8)))
									if v719 != 0 {
										v997 = base.I64_rotl(v889, int64(45)) ^ base.I64_rotl(v889, int64(3)) ^ int64(base.Ui64(v889)>>(uint(int64(6))%64)) + v733 + v732 + (base.I64_rotl(v734, int64(63)) ^ base.I64_rotl(v734, int64(56)) ^ int64(base.Ui64(v734)>>(uint(int64(7))%64)))
									} else {
										v996 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
										v997 = v996
									}
									v1001 = v997 + (v800 + v976 + (v962&(v854^v908) ^ v854) + (base.I64_rotl(v962, int64(50)) ^ base.I64_rotl(v962, int64(46)) ^ base.I64_rotl(v962, int64(23))))
									v1015 = v1001 + ((v961|v907)&v853 | v961&v907 + (base.I64_rotl(v961, int64(36)) ^ base.I64_rotl(v961, int64(30)) ^ base.I64_rotl(v961, int64(25))))
									v1016 = v1001 + v799
									v1030 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987496))), 0, 8)))
									if v719 != 0 {
										v1051 = base.I64_rotl(v943, int64(45)) ^ base.I64_rotl(v943, int64(3)) ^ int64(base.Ui64(v943)>>(uint(int64(6))%64)) + v724 + v734 + (base.I64_rotl(v735, int64(63)) ^ base.I64_rotl(v735, int64(56)) ^ int64(base.Ui64(v735)>>(uint(int64(7))%64)))
									} else {
										v1050 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
										v1051 = v1050
									}
									v1055 = v1051 + (v854 + v1030 + (v1016&(v962^v908) ^ v908) + (base.I64_rotl(v1016, int64(50)) ^ base.I64_rotl(v1016, int64(46)) ^ base.I64_rotl(v1016, int64(23))))
									v1069 = v1055 + ((v1015|v961)&v907 | v1015&v961 + (base.I64_rotl(v1015, int64(36)) ^ base.I64_rotl(v1015, int64(30)) ^ base.I64_rotl(v1015, int64(25))))
									v1070 = v853 + v1055
									v1084 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987504))), 0, 8)))
									if v719 != 0 {
										v1105 = base.I64_rotl(v997, int64(45)) ^ base.I64_rotl(v997, int64(3)) ^ int64(base.Ui64(v997)>>(uint(int64(6))%64)) + v727 + v735 + (base.I64_rotl(v736, int64(63)) ^ base.I64_rotl(v736, int64(56)) ^ int64(base.Ui64(v736)>>(uint(int64(7))%64)))
									} else {
										v1104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
										v1105 = v1104
									}
									v1109 = v1105 + (v908 + v1084 + (v1070&(v962^v1016) ^ v962) + (base.I64_rotl(v1070, int64(50)) ^ base.I64_rotl(v1070, int64(46)) ^ base.I64_rotl(v1070, int64(23))))
									v1123 = v1109 + ((v1015|v1069)&v961 | v1015&v1069 + (base.I64_rotl(v1069, int64(36)) ^ base.I64_rotl(v1069, int64(30)) ^ base.I64_rotl(v1069, int64(25))))
									v1124 = v907 + v1109
									v1138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987512))), 0, 8)))
									if v719 != 0 {
										v1159 = v781 + v736 + (base.I64_rotl(v1051, int64(45)) ^ base.I64_rotl(v1051, int64(3)) ^ int64(base.Ui64(v1051)>>(uint(int64(6))%64))) + (base.I64_rotl(v737, int64(63)) ^ base.I64_rotl(v737, int64(56)) ^ int64(base.Ui64(v737)>>(uint(int64(7))%64)))
									} else {
										v1158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
										v1159 = v1158
									}
									v1163 = v1159 + (v962 + v1138 + (v1124&(v1070^v1016) ^ v1016) + (base.I64_rotl(v1124, int64(50)) ^ base.I64_rotl(v1124, int64(46)) ^ base.I64_rotl(v1124, int64(23))))
									v1177 = v1163 + ((v1123|v1069)&v1015 | v1123&v1069 + (base.I64_rotl(v1123, int64(36)) ^ base.I64_rotl(v1123, int64(30)) ^ base.I64_rotl(v1123, int64(25))))
									v1178 = v961 + v1163
									v1192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987520))), 0, 8)))
									if v719 != 0 {
										v1213 = base.I64_rotl(v1105, int64(45)) ^ base.I64_rotl(v1105, int64(3)) ^ int64(base.Ui64(v1105)>>(uint(int64(6))%64)) + v835 + v737 + (base.I64_rotl(v723, int64(63)) ^ base.I64_rotl(v723, int64(56)) ^ int64(base.Ui64(v723)>>(uint(int64(7))%64)))
									} else {
										v1212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
										v1213 = v1212
									}
									v1217 = v1213 + (v1016 + v1192 + (v1178&(v1070^v1124) ^ v1070) + (base.I64_rotl(v1178, int64(50)) ^ base.I64_rotl(v1178, int64(46)) ^ base.I64_rotl(v1178, int64(23))))
									v1231 = v1217 + ((v1123|v1177)&v1069 | v1123&v1177 + (base.I64_rotl(v1177, int64(36)) ^ base.I64_rotl(v1177, int64(30)) ^ base.I64_rotl(v1177, int64(25))))
									v1232 = v1015 + v1217
									v1246 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987528))), 0, 8)))
									if v719 != 0 {
										v1267 = base.I64_rotl(v1159, int64(45)) ^ base.I64_rotl(v1159, int64(3)) ^ int64(base.Ui64(v1159)>>(uint(int64(6))%64)) + v889 + v723 + (base.I64_rotl(v726, int64(63)) ^ base.I64_rotl(v726, int64(56)) ^ int64(base.Ui64(v726)>>(uint(int64(7))%64)))
									} else {
										v1266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8)))
										v1267 = v1266
									}
									v1271 = v1267 + (v1070 + v1246 + (v1232&(v1178^v1124) ^ v1124) + (base.I64_rotl(v1232, int64(50)) ^ base.I64_rotl(v1232, int64(46)) ^ base.I64_rotl(v1232, int64(23))))
									v1285 = v1271 + ((v1231|v1177)&v1123 | v1231&v1177 + (base.I64_rotl(v1231, int64(36)) ^ base.I64_rotl(v1231, int64(30)) ^ base.I64_rotl(v1231, int64(25))))
									v1286 = v1271 + v1069
									v1300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987536))), 0, 8)))
									if v719 != 0 {
										v1321 = base.I64_rotl(v1213, int64(45)) ^ base.I64_rotl(v1213, int64(3)) ^ int64(base.Ui64(v1213)>>(uint(int64(6))%64)) + v943 + v726 + (base.I64_rotl(v729, int64(63)) ^ base.I64_rotl(v729, int64(56)) ^ int64(base.Ui64(v729)>>(uint(int64(7))%64)))
									} else {
										v1320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
										v1321 = v1320
									}
									v1325 = v1321 + (v1124 + v1300 + (v1286&(v1178^v1232) ^ v1178) + (base.I64_rotl(v1286, int64(50)) ^ base.I64_rotl(v1286, int64(46)) ^ base.I64_rotl(v1286, int64(23))))
									v1339 = v1325 + ((v1285|v1231)&v1177 | v1285&v1231 + (base.I64_rotl(v1285, int64(36)) ^ base.I64_rotl(v1285, int64(30)) ^ base.I64_rotl(v1285, int64(25))))
									v1340 = v1123 + v1325
									v1354 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987544))), 0, 8)))
									if v719 != 0 {
										v1375 = base.I64_rotl(v1267, int64(45)) ^ base.I64_rotl(v1267, int64(3)) ^ int64(base.Ui64(v1267)>>(uint(int64(6))%64)) + v997 + v729 + (base.I64_rotl(v731, int64(63)) ^ base.I64_rotl(v731, int64(56)) ^ int64(base.Ui64(v731)>>(uint(int64(7))%64)))
									} else {
										v1374 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
										v1375 = v1374
									}
									v1379 = v1375 + (v1178 + v1354 + (v1340&(v1286^v1232) ^ v1232) + (base.I64_rotl(v1340, int64(50)) ^ base.I64_rotl(v1340, int64(46)) ^ base.I64_rotl(v1340, int64(23))))
									v1393 = v1379 + ((v1285|v1339)&v1231 | v1285&v1339 + (base.I64_rotl(v1339, int64(36)) ^ base.I64_rotl(v1339, int64(30)) ^ base.I64_rotl(v1339, int64(25))))
									v1394 = v1379 + v1177
									v1408 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987552))), 0, 8)))
									if v719 != 0 {
										v1429 = base.I64_rotl(v1321, int64(45)) ^ base.I64_rotl(v1321, int64(3)) ^ int64(base.Ui64(v1321)>>(uint(int64(6))%64)) + v1051 + v731 + (base.I64_rotl(v733, int64(63)) ^ base.I64_rotl(v733, int64(56)) ^ int64(base.Ui64(v733)>>(uint(int64(7))%64)))
									} else {
										v1428 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
										v1429 = v1428
									}
									v1433 = v1429 + (v1232 + v1408 + (v1394&(v1286^v1340) ^ v1286) + (base.I64_rotl(v1394, int64(50)) ^ base.I64_rotl(v1394, int64(46)) ^ base.I64_rotl(v1394, int64(23))))
									v1447 = v1433 + ((v1393|v1339)&v1285 | v1393&v1339 + (base.I64_rotl(v1393, int64(36)) ^ base.I64_rotl(v1393, int64(30)) ^ base.I64_rotl(v1393, int64(25))))
									v1448 = v1231 + v1433
									v1462 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987560))), 0, 8)))
									if v719 != 0 {
										v1483 = base.I64_rotl(v1375, int64(45)) ^ base.I64_rotl(v1375, int64(3)) ^ int64(base.Ui64(v1375)>>(uint(int64(6))%64)) + v1105 + v733 + (base.I64_rotl(v724, int64(63)) ^ base.I64_rotl(v724, int64(56)) ^ int64(base.Ui64(v724)>>(uint(int64(7))%64)))
									} else {
										v1482 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8)))
										v1483 = v1482
									}
									v1487 = v1483 + (v1286 + v1462 + (v1448&(v1340^v1394) ^ v1340) + (base.I64_rotl(v1448, int64(50)) ^ base.I64_rotl(v1448, int64(46)) ^ base.I64_rotl(v1448, int64(23))))
									v1501 = v1487 + ((v1447|v1393)&v1339 | v1447&v1393 + (base.I64_rotl(v1447, int64(36)) ^ base.I64_rotl(v1447, int64(30)) ^ base.I64_rotl(v1447, int64(25))))
									v1502 = v1285 + v1487
									v1516 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987568))), 0, 8)))
									if v719 != 0 {
										v1537 = base.I64_rotl(v1429, int64(45)) ^ base.I64_rotl(v1429, int64(3)) ^ int64(base.Ui64(v1429)>>(uint(int64(6))%64)) + v1159 + v724 + (base.I64_rotl(v727, int64(63)) ^ base.I64_rotl(v727, int64(56)) ^ int64(base.Ui64(v727)>>(uint(int64(7))%64)))
									} else {
										v1536 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
										v1537 = v1536
									}
									v1541 = v1537 + (v1340 + v1516 + (v1502&(v1448^v1394) ^ v1394) + (base.I64_rotl(v1502, int64(50)) ^ base.I64_rotl(v1502, int64(46)) ^ base.I64_rotl(v1502, int64(23))))
									v1555 = v1541 + ((v1447|v1501)&v1393 | v1447&v1501 + (base.I64_rotl(v1501, int64(36)) ^ base.I64_rotl(v1501, int64(30)) ^ base.I64_rotl(v1501, int64(25))))
									v1556 = v1541 + v1339
									v1570 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(15987576))), 0, 8)))
									if v719 != 0 {
										v1591 = base.I64_rotl(v1483, int64(45)) ^ base.I64_rotl(v1483, int64(3)) ^ int64(base.Ui64(v1483)>>(uint(int64(6))%64)) + v1213 + v727 + (base.I64_rotl(v781, int64(63)) ^ base.I64_rotl(v781, int64(56)) ^ int64(base.Ui64(v781)>>(uint(int64(7))%64)))
									} else {
										v1590 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
										v1591 = v1590
									}
									v1595 = v1591 + (v1394 + v1570 + (v1556&(v1502^v1448) ^ v1448) + (base.I64_rotl(v1556, int64(50)) ^ base.I64_rotl(v1556, int64(46)) ^ base.I64_rotl(v1556, int64(23))))
									v1609 = v1595 + ((v1555|v1501)&v1447 | v1555&v1501 + (base.I64_rotl(v1555, int64(36)) ^ base.I64_rotl(v1555, int64(30)) ^ base.I64_rotl(v1555, int64(25))))
									v1612 = v1393 + v1595
									v1614 = v738 + int32(16)
									if base.Ui32(v1614) < base.Ui32(int32(64)) {
										v710 = v1447
										v711 = v1609
										v712 = v1555
										v713 = v1501
										v714 = v1612
										v715 = v1502
										v716 = v1556
										v717 = v1448
										v719 = v719 + int32(128)
										v722 = v781
										v723 = v1267
										v724 = v1537
										v725 = v835
										v726 = v1321
										v727 = v1591
										v728 = v889
										v729 = v1375
										v730 = v943
										v731 = v1429
										v732 = v997
										v733 = v1483
										v734 = v1051
										v735 = v1105
										v736 = v1159
										v737 = v1213
										v738 = v1614
										continue
									} else {
										break
									}
									break
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v1448 + v704
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v1502 + v702
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v1556 + v703
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v1612 + v701
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v1447 + v705
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v1501 + v708
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v1555 + v707
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v1609 + v706
								v1633 = base.AtomicFence(m)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = int32(0)
								v1636 = v68
								v1637 = v67
							}
						}
					}
					if base.Ui32(int32(128)) <= base.Ui32(v1637) {
						v1644 = v1636
						v1645 = v1637
						for {
							base.MemoryCopy(m, v43, v1644, int32(128))
							v1655 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
							v1656 = int64(56)
							v1658 = int64(65280)
							v1660 = int64(40)
							v1663 = int64(16711680)
							v1665 = int64(24)
							v1667 = int64(4278190080)
							v1669 = int64(8)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v1655<<(uint(v1656)%64) | v1655&v1658<<(uint(v1660)%64) | (v1655&v1663<<(uint(v1665)%64) | v1655&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v1655)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v1655)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v1655)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v1655)>>(uint(v1656)%64))))
							v1692 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v1692<<(uint(v1656)%64) | v1692&v1658<<(uint(v1660)%64) | (v1692&v1663<<(uint(v1665)%64) | v1692&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v1692)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v1692)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v1692)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v1692)>>(uint(v1656)%64))))
							v1729 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = v1729<<(uint(v1656)%64) | v1729&v1658<<(uint(v1660)%64) | (v1729&v1663<<(uint(v1665)%64) | v1729&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v1729)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v1729)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v1729)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v1729)>>(uint(v1656)%64))))
							v1766 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v1766<<(uint(v1656)%64) | v1766&v1658<<(uint(v1660)%64) | (v1766&v1663<<(uint(v1665)%64) | v1766&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v1766)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v1766)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v1766)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v1766)>>(uint(v1656)%64))))
							v1803 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v1803<<(uint(v1656)%64) | v1803&v1658<<(uint(v1660)%64) | (v1803&v1663<<(uint(v1665)%64) | v1803&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v1803)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v1803)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v1803)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v1803)>>(uint(v1656)%64))))
							v1840 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v1840<<(uint(v1656)%64) | v1840&v1658<<(uint(v1660)%64) | (v1840&v1663<<(uint(v1665)%64) | v1840&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v1840)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v1840)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v1840)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v1840)>>(uint(v1656)%64))))
							v1877 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v1877<<(uint(v1656)%64) | v1877&v1658<<(uint(v1660)%64) | (v1877&v1663<<(uint(v1665)%64) | v1877&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v1877)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v1877)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v1877)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v1877)>>(uint(v1656)%64))))
							v1914 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v1914<<(uint(v1656)%64) | v1914&v1658<<(uint(v1660)%64) | (v1914&v1663<<(uint(v1665)%64) | v1914&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v1914)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v1914)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v1914)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v1914)>>(uint(v1656)%64))))
							v1951 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = v1951<<(uint(v1656)%64) | v1951&v1658<<(uint(v1660)%64) | (v1951&v1663<<(uint(v1665)%64) | v1951&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v1951)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v1951)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v1951)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v1951)>>(uint(v1656)%64))))
							v1988 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8))) = v1988<<(uint(v1656)%64) | v1988&v1658<<(uint(v1660)%64) | (v1988&v1663<<(uint(v1665)%64) | v1988&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v1988)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v1988)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v1988)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v1988)>>(uint(v1656)%64))))
							v2025 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v2025<<(uint(v1656)%64) | v2025&v1658<<(uint(v1660)%64) | (v2025&v1663<<(uint(v1665)%64) | v2025&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v2025)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v2025)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v2025)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v2025)>>(uint(v1656)%64))))
							v2062 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = v2062<<(uint(v1656)%64) | v2062&v1658<<(uint(v1660)%64) | (v2062&v1663<<(uint(v1665)%64) | v2062&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v2062)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v2062)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v2062)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v2062)>>(uint(v1656)%64))))
							v2099 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8))) = v2099<<(uint(v1656)%64) | v2099&v1658<<(uint(v1660)%64) | (v2099&v1663<<(uint(v1665)%64) | v2099&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v2099)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v2099)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v2099)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v2099)>>(uint(v1656)%64))))
							v2136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8))) = v2136<<(uint(v1656)%64) | v2136&v1658<<(uint(v1660)%64) | (v2136&v1663<<(uint(v1665)%64) | v2136&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v2136)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v2136)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v2136)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v2136)>>(uint(v1656)%64))))
							v2173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v2173<<(uint(v1656)%64) | v2173&v1658<<(uint(v1660)%64) | (v2173&v1663<<(uint(v1665)%64) | v2173&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v2173)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v2173)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v2173)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v2173)>>(uint(v1656)%64))))
							v2210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v2210<<(uint(v1656)%64) | v2210&v1658<<(uint(v1660)%64) | (v2210&v1663<<(uint(v1665)%64) | v2210&v1667<<(uint(v1669)%64)) | (int64(base.Ui64(v2210)>>(uint(v1669)%64))&v1667 | int64(base.Ui64(v2210)>>(uint(v1665)%64))&v1663 | (int64(base.Ui64(v2210)>>(uint(v1660)%64))&v1658 | int64(base.Ui64(v2210)>>(uint(v1656)%64))))
							v2247 = int64(0)
							v2285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
							v2286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
							v2287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
							v2288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
							v2289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
							v2290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v2291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
							v2292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
							v2294 = v2289
							v2295 = v2290
							v2296 = v2291
							v2297 = v2292
							v2298 = v2285
							v2299 = v2286
							v2300 = v2287
							v2301 = v2288
							v2303 = int32(0)
							v2306 = v2247
							v2307 = v2247
							v2308 = v2247
							v2309 = v2247
							v2310 = v2247
							v2311 = v2247
							v2312 = v2247
							v2313 = v2247
							v2314 = v2247
							v2315 = v2247
							v2316 = v2247
							v2317 = v2247
							v2318 = v2247
							v2319 = v2247
							v2320 = v2247
							v2321 = v2247
							v2322 = int32(-16)
							for {
								v2344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987456))), 0, 8)))
								if v2303 != 0 {
									v2365 = base.I64_rotl(v2308, int64(45)) ^ base.I64_rotl(v2308, int64(3)) ^ int64(base.Ui64(v2308)>>(uint(int64(6))%64)) + v2307 + v2306 + (base.I64_rotl(v2309, int64(63)) ^ base.I64_rotl(v2309, int64(56)) ^ int64(base.Ui64(v2309)>>(uint(int64(7))%64)))
								} else {
									v2364 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
									v2365 = v2364
								}
								v2369 = v2365 + (base.I64_rotl(v2298, int64(50)) ^ base.I64_rotl(v2298, int64(46)) ^ base.I64_rotl(v2298, int64(23)) + v2344 + ((v2299^v2300)&v2298 ^ v2299)) + v2301
								v2383 = v2369 + (base.I64_rotl(v2295, int64(36)) ^ base.I64_rotl(v2295, int64(30)) ^ base.I64_rotl(v2295, int64(25))) + (v2297&(v2295|v2296) | v2295&v2296)
								v2384 = v2294 + v2369
								v2398 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987464))), 0, 8)))
								if v2303 != 0 {
									v2419 = base.I64_rotl(v2311, int64(45)) ^ base.I64_rotl(v2311, int64(3)) ^ int64(base.Ui64(v2311)>>(uint(int64(6))%64)) + v2310 + v2309 + (base.I64_rotl(v2312, int64(63)) ^ base.I64_rotl(v2312, int64(56)) ^ int64(base.Ui64(v2312)>>(uint(int64(7))%64)))
								} else {
									v2418 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
									v2419 = v2418
								}
								v2423 = v2419 + (v2384&(v2298^v2300) ^ v2300 + v2299 + (base.I64_rotl(v2384, int64(50)) ^ base.I64_rotl(v2384, int64(46)) ^ base.I64_rotl(v2384, int64(23))) + v2398)
								v2437 = v2423 + ((v2295|v2383)&v2296 | v2295&v2383 + (base.I64_rotl(v2383, int64(36)) ^ base.I64_rotl(v2383, int64(30)) ^ base.I64_rotl(v2383, int64(25))))
								v2438 = v2297 + v2423
								v2452 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987472))), 0, 8)))
								if v2303 != 0 {
									v2473 = v2313 + (base.I64_rotl(v2365, int64(45)) ^ base.I64_rotl(v2365, int64(3)) ^ int64(base.Ui64(v2365)>>(uint(int64(6))%64))) + v2312 + (base.I64_rotl(v2314, int64(63)) ^ base.I64_rotl(v2314, int64(56)) ^ int64(base.Ui64(v2314)>>(uint(int64(7))%64)))
								} else {
									v2472 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
									v2473 = v2472
								}
								v2477 = v2473 + (v2300 + v2452 + (v2438&(v2298^v2384) ^ v2298) + (base.I64_rotl(v2438, int64(50)) ^ base.I64_rotl(v2438, int64(46)) ^ base.I64_rotl(v2438, int64(23))))
								v2491 = v2477 + ((v2437|v2383)&v2295 | v2437&v2383 + (base.I64_rotl(v2437, int64(36)) ^ base.I64_rotl(v2437, int64(30)) ^ base.I64_rotl(v2437, int64(25))))
								v2492 = v2296 + v2477
								v2506 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987480))), 0, 8)))
								if v2303 != 0 {
									v2527 = base.I64_rotl(v2419, int64(45)) ^ base.I64_rotl(v2419, int64(3)) ^ int64(base.Ui64(v2419)>>(uint(int64(6))%64)) + v2315 + v2314 + (base.I64_rotl(v2316, int64(63)) ^ base.I64_rotl(v2316, int64(56)) ^ int64(base.Ui64(v2316)>>(uint(int64(7))%64)))
								} else {
									v2526 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
									v2527 = v2526
								}
								v2531 = v2527 + (v2298 + v2506 + (v2492&(v2438^v2384) ^ v2384) + (base.I64_rotl(v2492, int64(50)) ^ base.I64_rotl(v2492, int64(46)) ^ base.I64_rotl(v2492, int64(23))))
								v2545 = v2531 + ((v2437|v2491)&v2383 | v2437&v2491 + (base.I64_rotl(v2491, int64(36)) ^ base.I64_rotl(v2491, int64(30)) ^ base.I64_rotl(v2491, int64(25))))
								v2546 = v2295 + v2531
								v2560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987488))), 0, 8)))
								if v2303 != 0 {
									v2581 = base.I64_rotl(v2473, int64(45)) ^ base.I64_rotl(v2473, int64(3)) ^ int64(base.Ui64(v2473)>>(uint(int64(6))%64)) + v2317 + v2316 + (base.I64_rotl(v2318, int64(63)) ^ base.I64_rotl(v2318, int64(56)) ^ int64(base.Ui64(v2318)>>(uint(int64(7))%64)))
								} else {
									v2580 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
									v2581 = v2580
								}
								v2585 = v2581 + (v2384 + v2560 + (v2546&(v2438^v2492) ^ v2438) + (base.I64_rotl(v2546, int64(50)) ^ base.I64_rotl(v2546, int64(46)) ^ base.I64_rotl(v2546, int64(23))))
								v2599 = v2585 + ((v2545|v2491)&v2437 | v2545&v2491 + (base.I64_rotl(v2545, int64(36)) ^ base.I64_rotl(v2545, int64(30)) ^ base.I64_rotl(v2545, int64(25))))
								v2600 = v2585 + v2383
								v2614 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987496))), 0, 8)))
								if v2303 != 0 {
									v2635 = base.I64_rotl(v2527, int64(45)) ^ base.I64_rotl(v2527, int64(3)) ^ int64(base.Ui64(v2527)>>(uint(int64(6))%64)) + v2308 + v2318 + (base.I64_rotl(v2319, int64(63)) ^ base.I64_rotl(v2319, int64(56)) ^ int64(base.Ui64(v2319)>>(uint(int64(7))%64)))
								} else {
									v2634 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
									v2635 = v2634
								}
								v2639 = v2635 + (v2438 + v2614 + (v2600&(v2546^v2492) ^ v2492) + (base.I64_rotl(v2600, int64(50)) ^ base.I64_rotl(v2600, int64(46)) ^ base.I64_rotl(v2600, int64(23))))
								v2653 = v2639 + ((v2599|v2545)&v2491 | v2599&v2545 + (base.I64_rotl(v2599, int64(36)) ^ base.I64_rotl(v2599, int64(30)) ^ base.I64_rotl(v2599, int64(25))))
								v2654 = v2437 + v2639
								v2668 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987504))), 0, 8)))
								if v2303 != 0 {
									v2689 = base.I64_rotl(v2581, int64(45)) ^ base.I64_rotl(v2581, int64(3)) ^ int64(base.Ui64(v2581)>>(uint(int64(6))%64)) + v2311 + v2319 + (base.I64_rotl(v2320, int64(63)) ^ base.I64_rotl(v2320, int64(56)) ^ int64(base.Ui64(v2320)>>(uint(int64(7))%64)))
								} else {
									v2688 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
									v2689 = v2688
								}
								v2693 = v2689 + (v2492 + v2668 + (v2654&(v2546^v2600) ^ v2546) + (base.I64_rotl(v2654, int64(50)) ^ base.I64_rotl(v2654, int64(46)) ^ base.I64_rotl(v2654, int64(23))))
								v2707 = v2693 + ((v2599|v2653)&v2545 | v2599&v2653 + (base.I64_rotl(v2653, int64(36)) ^ base.I64_rotl(v2653, int64(30)) ^ base.I64_rotl(v2653, int64(25))))
								v2708 = v2491 + v2693
								v2722 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987512))), 0, 8)))
								if v2303 != 0 {
									v2743 = v2365 + v2320 + (base.I64_rotl(v2635, int64(45)) ^ base.I64_rotl(v2635, int64(3)) ^ int64(base.Ui64(v2635)>>(uint(int64(6))%64))) + (base.I64_rotl(v2321, int64(63)) ^ base.I64_rotl(v2321, int64(56)) ^ int64(base.Ui64(v2321)>>(uint(int64(7))%64)))
								} else {
									v2742 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
									v2743 = v2742
								}
								v2747 = v2743 + (v2546 + v2722 + (v2708&(v2654^v2600) ^ v2600) + (base.I64_rotl(v2708, int64(50)) ^ base.I64_rotl(v2708, int64(46)) ^ base.I64_rotl(v2708, int64(23))))
								v2761 = v2747 + ((v2707|v2653)&v2599 | v2707&v2653 + (base.I64_rotl(v2707, int64(36)) ^ base.I64_rotl(v2707, int64(30)) ^ base.I64_rotl(v2707, int64(25))))
								v2762 = v2545 + v2747
								v2776 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987520))), 0, 8)))
								if v2303 != 0 {
									v2797 = base.I64_rotl(v2689, int64(45)) ^ base.I64_rotl(v2689, int64(3)) ^ int64(base.Ui64(v2689)>>(uint(int64(6))%64)) + v2419 + v2321 + (base.I64_rotl(v2307, int64(63)) ^ base.I64_rotl(v2307, int64(56)) ^ int64(base.Ui64(v2307)>>(uint(int64(7))%64)))
								} else {
									v2796 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
									v2797 = v2796
								}
								v2801 = v2797 + (v2600 + v2776 + (v2762&(v2654^v2708) ^ v2654) + (base.I64_rotl(v2762, int64(50)) ^ base.I64_rotl(v2762, int64(46)) ^ base.I64_rotl(v2762, int64(23))))
								v2815 = v2801 + ((v2707|v2761)&v2653 | v2707&v2761 + (base.I64_rotl(v2761, int64(36)) ^ base.I64_rotl(v2761, int64(30)) ^ base.I64_rotl(v2761, int64(25))))
								v2816 = v2599 + v2801
								v2830 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987528))), 0, 8)))
								if v2303 != 0 {
									v2851 = base.I64_rotl(v2743, int64(45)) ^ base.I64_rotl(v2743, int64(3)) ^ int64(base.Ui64(v2743)>>(uint(int64(6))%64)) + v2473 + v2307 + (base.I64_rotl(v2310, int64(63)) ^ base.I64_rotl(v2310, int64(56)) ^ int64(base.Ui64(v2310)>>(uint(int64(7))%64)))
								} else {
									v2850 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8)))
									v2851 = v2850
								}
								v2855 = v2851 + (v2654 + v2830 + (v2816&(v2762^v2708) ^ v2708) + (base.I64_rotl(v2816, int64(50)) ^ base.I64_rotl(v2816, int64(46)) ^ base.I64_rotl(v2816, int64(23))))
								v2869 = v2855 + ((v2815|v2761)&v2707 | v2815&v2761 + (base.I64_rotl(v2815, int64(36)) ^ base.I64_rotl(v2815, int64(30)) ^ base.I64_rotl(v2815, int64(25))))
								v2870 = v2855 + v2653
								v2884 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987536))), 0, 8)))
								if v2303 != 0 {
									v2905 = base.I64_rotl(v2797, int64(45)) ^ base.I64_rotl(v2797, int64(3)) ^ int64(base.Ui64(v2797)>>(uint(int64(6))%64)) + v2527 + v2310 + (base.I64_rotl(v2313, int64(63)) ^ base.I64_rotl(v2313, int64(56)) ^ int64(base.Ui64(v2313)>>(uint(int64(7))%64)))
								} else {
									v2904 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
									v2905 = v2904
								}
								v2909 = v2905 + (v2708 + v2884 + (v2870&(v2762^v2816) ^ v2762) + (base.I64_rotl(v2870, int64(50)) ^ base.I64_rotl(v2870, int64(46)) ^ base.I64_rotl(v2870, int64(23))))
								v2923 = v2909 + ((v2869|v2815)&v2761 | v2869&v2815 + (base.I64_rotl(v2869, int64(36)) ^ base.I64_rotl(v2869, int64(30)) ^ base.I64_rotl(v2869, int64(25))))
								v2924 = v2707 + v2909
								v2938 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987544))), 0, 8)))
								if v2303 != 0 {
									v2959 = base.I64_rotl(v2851, int64(45)) ^ base.I64_rotl(v2851, int64(3)) ^ int64(base.Ui64(v2851)>>(uint(int64(6))%64)) + v2581 + v2313 + (base.I64_rotl(v2315, int64(63)) ^ base.I64_rotl(v2315, int64(56)) ^ int64(base.Ui64(v2315)>>(uint(int64(7))%64)))
								} else {
									v2958 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
									v2959 = v2958
								}
								v2963 = v2959 + (v2762 + v2938 + (v2924&(v2870^v2816) ^ v2816) + (base.I64_rotl(v2924, int64(50)) ^ base.I64_rotl(v2924, int64(46)) ^ base.I64_rotl(v2924, int64(23))))
								v2977 = v2963 + ((v2869|v2923)&v2815 | v2869&v2923 + (base.I64_rotl(v2923, int64(36)) ^ base.I64_rotl(v2923, int64(30)) ^ base.I64_rotl(v2923, int64(25))))
								v2978 = v2963 + v2761
								v2992 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987552))), 0, 8)))
								if v2303 != 0 {
									v3013 = base.I64_rotl(v2905, int64(45)) ^ base.I64_rotl(v2905, int64(3)) ^ int64(base.Ui64(v2905)>>(uint(int64(6))%64)) + v2635 + v2315 + (base.I64_rotl(v2317, int64(63)) ^ base.I64_rotl(v2317, int64(56)) ^ int64(base.Ui64(v2317)>>(uint(int64(7))%64)))
								} else {
									v3012 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
									v3013 = v3012
								}
								v3017 = v3013 + (v2816 + v2992 + (v2978&(v2870^v2924) ^ v2870) + (base.I64_rotl(v2978, int64(50)) ^ base.I64_rotl(v2978, int64(46)) ^ base.I64_rotl(v2978, int64(23))))
								v3031 = v3017 + ((v2977|v2923)&v2869 | v2977&v2923 + (base.I64_rotl(v2977, int64(36)) ^ base.I64_rotl(v2977, int64(30)) ^ base.I64_rotl(v2977, int64(25))))
								v3032 = v2815 + v3017
								v3046 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987560))), 0, 8)))
								if v2303 != 0 {
									v3067 = base.I64_rotl(v2959, int64(45)) ^ base.I64_rotl(v2959, int64(3)) ^ int64(base.Ui64(v2959)>>(uint(int64(6))%64)) + v2689 + v2317 + (base.I64_rotl(v2308, int64(63)) ^ base.I64_rotl(v2308, int64(56)) ^ int64(base.Ui64(v2308)>>(uint(int64(7))%64)))
								} else {
									v3066 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8)))
									v3067 = v3066
								}
								v3071 = v3067 + (v2870 + v3046 + (v3032&(v2924^v2978) ^ v2924) + (base.I64_rotl(v3032, int64(50)) ^ base.I64_rotl(v3032, int64(46)) ^ base.I64_rotl(v3032, int64(23))))
								v3085 = v3071 + ((v3031|v2977)&v2923 | v3031&v2977 + (base.I64_rotl(v3031, int64(36)) ^ base.I64_rotl(v3031, int64(30)) ^ base.I64_rotl(v3031, int64(25))))
								v3086 = v2869 + v3071
								v3100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987568))), 0, 8)))
								if v2303 != 0 {
									v3121 = base.I64_rotl(v3013, int64(45)) ^ base.I64_rotl(v3013, int64(3)) ^ int64(base.Ui64(v3013)>>(uint(int64(6))%64)) + v2743 + v2308 + (base.I64_rotl(v2311, int64(63)) ^ base.I64_rotl(v2311, int64(56)) ^ int64(base.Ui64(v2311)>>(uint(int64(7))%64)))
								} else {
									v3120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
									v3121 = v3120
								}
								v3125 = v3121 + (v2924 + v3100 + (v3086&(v3032^v2978) ^ v2978) + (base.I64_rotl(v3086, int64(50)) ^ base.I64_rotl(v3086, int64(46)) ^ base.I64_rotl(v3086, int64(23))))
								v3139 = v3125 + ((v3031|v3085)&v2977 | v3031&v3085 + (base.I64_rotl(v3085, int64(36)) ^ base.I64_rotl(v3085, int64(30)) ^ base.I64_rotl(v3085, int64(25))))
								v3140 = v3125 + v2923
								v3154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2303+int32(15987576))), 0, 8)))
								if v2303 != 0 {
									v3175 = base.I64_rotl(v3067, int64(45)) ^ base.I64_rotl(v3067, int64(3)) ^ int64(base.Ui64(v3067)>>(uint(int64(6))%64)) + v2797 + v2311 + (base.I64_rotl(v2365, int64(63)) ^ base.I64_rotl(v2365, int64(56)) ^ int64(base.Ui64(v2365)>>(uint(int64(7))%64)))
								} else {
									v3174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
									v3175 = v3174
								}
								v3179 = v3175 + (v2978 + v3154 + (v3140&(v3086^v3032) ^ v3032) + (base.I64_rotl(v3140, int64(50)) ^ base.I64_rotl(v3140, int64(46)) ^ base.I64_rotl(v3140, int64(23))))
								v3193 = v3179 + ((v3139|v3085)&v3031 | v3139&v3085 + (base.I64_rotl(v3139, int64(36)) ^ base.I64_rotl(v3139, int64(30)) ^ base.I64_rotl(v3139, int64(25))))
								v3196 = v2977 + v3179
								v3198 = v2322 + int32(16)
								if base.Ui32(v3198) < base.Ui32(int32(64)) {
									v2294 = v3031
									v2295 = v3193
									v2296 = v3139
									v2297 = v3085
									v2298 = v3196
									v2299 = v3086
									v2300 = v3140
									v2301 = v3032
									v2303 = v2303 + int32(128)
									v2306 = v2365
									v2307 = v2851
									v2308 = v3121
									v2309 = v2419
									v2310 = v2905
									v2311 = v3175
									v2312 = v2473
									v2313 = v2959
									v2314 = v2527
									v2315 = v3013
									v2316 = v2581
									v2317 = v3067
									v2318 = v2635
									v2319 = v2689
									v2320 = v2743
									v2321 = v2797
									v2322 = v3198
									continue
								} else {
									break
								}
								break
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v3032 + v2288
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v3086 + v2286
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v3140 + v2287
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v3196 + v2285
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v3031 + v2289
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v3085 + v2292
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v3139 + v2291
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v3193 + v2290
							v3217 = base.AtomicFence(m)
							v3218 = int32(128)
							v3219 = v1644 + v3218
							v3221 = v1645 - v3218
							if base.Ui32(int32(127)) < base.Ui32(v3221) {
								v1644 = v3219
								v1645 = v3221
								continue
							} else {
								break
							}
							break
						}
						v3225 = v3219
						v3226 = v3221
					} else {
						v3225 = v1636
						v3226 = v1637
					}
					if v3226 == int32(0) {
						v3246 = v30
					} else {
						if v3226 != 0 {
							base.MemoryCopy(m, v43, v3225, v3226)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v3226
						v3246 = v30
					}
				}
			}
			m.G0 = v24 + int32(16)
			return v3246
		}
	}
}
func F_wc_ShaGetHash(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v5 = m.G0
	v7 = v5 - int32(112)
	m.G0 = v7
	v9 = int32(-173)
	if l0 == int32(0) {
		v17 = v9
	} else {
		if l1 == int32(0) {
			v17 = v9
		} else {
			base.MemoryCopy(m, v7, l0, int32(100))
			v16 = F_wc_ShaFinal(m, v7, l1)
			v17 = v16
		}
	}
	m.G0 = v7 + int32(112)
	return v17
}
func F_wc_ValidateDate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F_wc_ValidateDateWithTime(m, l0, l1, l2, int64(0), l3)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
