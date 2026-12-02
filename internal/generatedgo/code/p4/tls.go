package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_TLS_hmac(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v72 int64
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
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
	var v261 int32
	_ = v261
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v506 int32
	_ = v506
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v532 int32
	_ = v532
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
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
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
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v715 int32
	_ = v715
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v731 int64
	_ = v731
	var v732 int64
	_ = v732
	var v734 int64
	_ = v734
	var v736 int64
	_ = v736
	var v739 int64
	_ = v739
	var v741 int64
	_ = v741
	var v743 int64
	_ = v743
	var v745 int64
	_ = v745
	var v768 int64
	_ = v768
	var v805 int64
	_ = v805
	var v842 int64
	_ = v842
	var v879 int64
	_ = v879
	var v916 int64
	_ = v916
	var v955 int32
	_ = v955
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v965 int64
	_ = v965
	var v966 int64
	_ = v966
	var v968 int64
	_ = v968
	var v970 int64
	_ = v970
	var v973 int64
	_ = v973
	var v975 int64
	_ = v975
	var v977 int64
	_ = v977
	var v979 int64
	_ = v979
	var v1002 int64
	_ = v1002
	var v1039 int64
	_ = v1039
	var v1076 int64
	_ = v1076
	var v1113 int64
	_ = v1113
	var v1150 int64
	_ = v1150
	var v1187 int64
	_ = v1187
	var v1224 int64
	_ = v1224
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1271 int32
	_ = v1271
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1310 int32
	_ = v1310
	var v1311, v1311__h uint64
	_, _ = v1311, v1311__h
	var v1313, v1313__h uint64
	_, _ = v1313, v1313__h
	var v1315, v1315__h uint64
	_, _ = v1315, v1315__h
	var v1318 int32
	_ = v1318
	var v1323 int32
	_ = v1323
	var v1325 int32
	_ = v1325
	var v1369 int32
	_ = v1369
	var v1371 int32
	_ = v1371
	var v1372 int32
	_ = v1372
	var v1408 int32
	_ = v1408
	var v1409 int32
	_ = v1409
	var v1411 int32
	_ = v1411
	var v1413 int32
	_ = v1413
	var v1418 int32
	_ = v1418
	var v1458 int32
	_ = v1458
	var v1461 int32
	_ = v1461
	var v1502 int32
	_ = v1502
	var v1506 int32
	_ = v1506
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1519 int32
	_ = v1519
	var v1526 int32
	_ = v1526
	var v1527 int32
	_ = v1527
	var v1536 int32
	_ = v1536
	var v1538 int32
	_ = v1538
	var v1540 int32
	_ = v1540
	var v1542 int32
	_ = v1542
	var v1546 int32
	_ = v1546
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1555 int32
	_ = v1555
	var v1556 int32
	_ = v1556
	var v1557 int32
	_ = v1557
	var v1558 int32
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1561 int32
	_ = v1561
	var v1563 int32
	_ = v1563
	var v1565 int32
	_ = v1565
	var v1567 int32
	_ = v1567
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
	var v1583 int32
	_ = v1583
	var v1584 int32
	_ = v1584
	var v1586 int32
	_ = v1586
	var v1588 int32
	_ = v1588
	var v1590 int32
	_ = v1590
	var v1592 int32
	_ = v1592
	var v1600 int32
	_ = v1600
	var v1601 int32
	_ = v1601
	var v1602 int32
	_ = v1602
	var v1603 int32
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1609 int32
	_ = v1609
	var v1611 int32
	_ = v1611
	var v1612 int32
	_ = v1612
	var v1614 int32
	_ = v1614
	var v1643 int32
	_ = v1643
	var v1683 int32
	_ = v1683
	var v1685 int32
	_ = v1685
	var v1686 int32
	_ = v1686
	var v1688 int32
	_ = v1688
	var v1698 int32
	_ = v1698
	var v1701 int32
	_ = v1701
	var v1704 int32
	_ = v1704
	var v1705 int32
	_ = v1705
	var v1709 int32
	_ = v1709
	var v1712 int32
	_ = v1712
	var v1713 int32
	_ = v1713
	var v1714 int32
	_ = v1714
	var v1715 int32
	_ = v1715
	var v1716 int32
	_ = v1716
	var v1717 int32
	_ = v1717
	var v1718 int32
	_ = v1718
	var v1720 int32
	_ = v1720
	var v1722 int32
	_ = v1722
	var v1724 int32
	_ = v1724
	var v1728 int32
	_ = v1728
	var v1731 int32
	_ = v1731
	var v1734 int32
	_ = v1734
	var v1737 int32
	_ = v1737
	var v1740 int32
	_ = v1740
	var v1741 int32
	_ = v1741
	var v1745 int32
	_ = v1745
	var v1748 int32
	_ = v1748
	var v1749 int32
	_ = v1749
	var v1750 int32
	_ = v1750
	var v1751 int32
	_ = v1751
	var v1752 int32
	_ = v1752
	var v1753 int32
	_ = v1753
	var v1754 int32
	_ = v1754
	var v1756 int32
	_ = v1756
	var v1758 int32
	_ = v1758
	var v1761 int32
	_ = v1761
	var v1766 int32
	_ = v1766
	var v1769 int32
	_ = v1769
	var v1772 int32
	_ = v1772
	var v1773 int32
	_ = v1773
	var v1777 int32
	_ = v1777
	var v1781 int32
	_ = v1781
	var v1782 int32
	_ = v1782
	var v1786 int32
	_ = v1786
	var v1788 int32
	_ = v1788
	var v1789 int32
	_ = v1789
	var v1791 int32
	_ = v1791
	var v1792 int32
	_ = v1792
	var v1796 int32
	_ = v1796
	var v1798 int32
	_ = v1798
	var v1799 int32
	_ = v1799
	var v1801 int32
	_ = v1801
	var v1802 int32
	_ = v1802
	var v1806 int32
	_ = v1806
	var v1808 int32
	_ = v1808
	var v1809 int32
	_ = v1809
	var v1811 int32
	_ = v1811
	var v1812 int32
	_ = v1812
	var v1816 int32
	_ = v1816
	var v1818 int32
	_ = v1818
	var v1819 int32
	_ = v1819
	var v1821 int32
	_ = v1821
	var v1822 int32
	_ = v1822
	var v1826 int32
	_ = v1826
	var v1828 int32
	_ = v1828
	var v1829 int32
	_ = v1829
	var v1831 int32
	_ = v1831
	var v1832 int32
	_ = v1832
	var v1836 int32
	_ = v1836
	var v1838 int32
	_ = v1838
	var v1839 int32
	_ = v1839
	var v1842 int32
	_ = v1842
	var v1843 int32
	_ = v1843
	var v1846 int32
	_ = v1846
	var v1862 int32
	_ = v1862
	var v1888 int32
	_ = v1888
	var v1889 int32
	_ = v1889
	var v1896 int32
	_ = v1896
	var v1900 int32
	_ = v1900
	var v1915 int32
	_ = v1915
	v4 = l3
	v6 = l5
	v9 = int32(0)
	v40 = m.G0
	v42 = v40 - int32(576)
	m.G0 = v42
	if l0 == v9 {
		v1915 = int32(-173)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v42 + int32(576)
	return v1915
L2:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v48 = int32(0)
	v52 = base.B2i32(l6 != v48) & base.B2i32(v48 <= l4)
	if v52 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v53 = int32(-132)
	if base.Ui32(v4^int32(-1)) < base.Ui32(v47) {
		v1915 = v53
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v68 = v9
	goto L5
L5:
	;
	if v6 == int32(25) {
		v1915 = int32(-173)
		goto L1
	} else {
		goto L9
	}
L6:
	;
	v57 = v4 + v47
	if base.Ui32(v57^int32(-1)) < base.Ui32(l4) {
		v1915 = v53
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v61 = l4 + v57
	if v61 == int32(-1) {
		v1915 = v53
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v68 = v61 + int32(1)
	goto L5
L9:
	;
	v72 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 8))) = v72
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 13, 8))) = v72
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v76&int32(4194304) != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v79 = l7
	goto L12
L11:
	;
	v79 = l6
	goto L12
L12:
	;
	v81 = v42 + int32(8)
	v82 = int32(0)
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v84&int32(64) != 0 {
		v108 = v82
		v109 = v82
		goto L14
	} else {
		goto L15
	}
L13:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v6)
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 17, 2))) = uint16(v133)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 1))) = uint8(v4)
	v137 = int32(base.Ui32(v4) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 19, 1))) = uint8(v137)
	v140 = v42 + int32(24)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	if v140 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L14:
	;
	v110 = int32(16)
	v113 = int32(-16711936)
	v115 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4))) = int32(base.Ui32((v109^base.I32_rotr(v109, v110))&v113)>>(uint(v115)%32)) ^ base.I32_rotr(v109, v115)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(base.Ui32((v108^base.I32_rotr(v108, v110))&v113)>>(uint(v115)%32)) ^ base.I32_rotr(v108, v115)
	goto L13
L15:
	;
	if v79 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v108 = v104
	v109 = int32(-1)
	goto L14
L17:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v89 = v87 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v89
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4)))
	if v89 != 0 {
		v108 = v91
		v109 = v87
		goto L14
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
	v97 = v95 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v97
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
	if v97 != 0 {
		v108 = v99
		v109 = v95
		goto L14
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v91 + int32(1)
	v104 = v91
	goto L16
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v99 + int32(1)
	v104 = v99
	goto L16
L22:
	;
	if v151 != 0 {
		v1915 = v151
		goto L1
	} else {
		goto L26
	}
L23:
	;
	v151 = int32(-173)
	goto L22
L24:
	;
	goto L25
L25:
	;
	v146 = int32(0)
	base.MemoryFill(m, v140, v146, int32(552))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 544, 4))) = v141
	v151 = v146
	goto L22
L26:
	;
	if l0 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	v174 = (v170 - int32(1)) & int32(255)
	if base.Ui32(v174) <= base.Ui32(int32(4)) {
		goto L35
	} else {
		goto L36
	}
L28:
	;
	v167 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if base.B2i32(l6 == int32(0)) == int32(base.Ui32(v157)>>(uint(int32(8))%32))&int32(3) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v167 = l0 + int32(516)
	goto L27
L32:
	;
	goto L33
L33:
	;
	v167 = l0 + int32(580)
	goto L27
L34:
	;
	v1888 = v42 + int32(24)
	if v1888 != 0 {
		goto L282
	} else {
		goto L283
	}
L35:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174<<(uint(int32(2))%32)+int32(15919624))), 0, 4)))
	v183 = v181
	goto L37
L36:
	;
	v183 = int32(-1)
	goto L37
L37:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v186 = F_wc_HmacSetKey_ex(m, v42+int32(24), v183, v167, v184, int32(1))
	mBase = m.M
	goto L38
L38:
	;
	if v186 != 0 {
		v1862 = v186
		goto L34
	} else {
		goto L39
	}
L39:
	;
	if v52 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v188 = v42 + int32(24)
	v190 = v42 + int32(8)
	v191 = m.G0
	v193 = v191 - int32(256)
	m.G0 = v193
	v195 = int32(-173)
	if base.Ui32(v47-int32(65)) < base.Ui32(int32(-64)) {
		v1643 = v195
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	v1683 = v42 + int32(24)
	v1685 = v42 + int32(8)
	v1686 = int32(13)
	v1688 = int32(-173)
	if v1683 == int32(0) {
		v1718 = v1688
		goto L210
	} else {
		goto L211
	}
L43:
	;
	m.G0 = v193 + int32(256)
	v1862 = v1643
	goto L34
L44:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 548, 1))))
	v201 = int32(4)
	v202 = v200 - v201
	v204 = v202 & int32(255)
	if base.Ui32(v201) < base.Ui32(v204) {
		v1643 = v195
		goto L43
	} else {
		goto L45
	}
L45:
	;
	if int32(base.Ui32(int32(29))>>(uint(v204)%32))&int32(1) == int32(0) {
		v1643 = v195
		goto L43
	} else {
		goto L46
	}
L46:
	;
	v215 = v68 - v47 + int32(12)
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+l2-int32(1))), 0, 1))))
	v220 = v215 - v219
	v222 = v202 & int32(255)
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(15919644))), 0, 1))))
	v226 = v220 + v225
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 8, 4))) = int32(base.Ui32(v226)>>(uint(int32(5))%32)) & int32(117440512)
	v233 = v226 << (uint(int32(3)) % 32)
	v239 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 12, 4))) = int32(base.Ui32((v233^base.I32_rotr(v233, int32(16)))&int32(-16711936))>>(uint(v239)%32)) ^ base.I32_rotr(v233, v239)
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(15919660))), 0, 1))))
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(15919652))), 0, 1))))
	v252 = v42 + int32(248)
	switch v200 - int32(4) {
	case 0:
		goto L51
	default:
		v1643 = v195
		goto L43
	case 2:
		goto L50
	case 3:
		goto L49
	case 4:
		goto L48
	}
L47:
	;
	if v259 != 0 {
		v1643 = v259
		goto L43
	} else {
		goto L52
	}
L48:
	;
	v258 = F_wc_Sha512Update(m, v188, v252, v225)
	mBase = m.M
	v259 = v258
	goto L47
L49:
	;
	v257 = F_wc_Sha512Update(m, v188, v252, v225)
	mBase = m.M
	v259 = v257
	goto L47
L50:
	;
	v256 = F_wc_Sha256Update(m, v188, v252, v225)
	mBase = m.M
	v259 = v256
	goto L47
L51:
	;
	v255 = F_wc_ShaUpdate(m, v188, v252, v225)
	mBase = m.M
	v259 = v255
	goto L47
L52:
	;
	v261 = v225 - int32(1)
	v271 = int32(base.Ui32(v261&(v250+v215)+(v250^int32(-1)))>>(uint(int32(31))%32)) + (v261+v215)>>(uint(v247)%32)
	v273 = v42 + int32(504)
	v274 = int32(0)
	v275 = base.B2i32(v47 == v274)
	if v275 == v274 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	base.MemoryFill(m, v273, int32(0), v47)
	goto L55
L54:
	;
	goto L55
L55:
	;
	if int32(7) <= v271 {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	v1502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 548, 1))))
	v1506 = v1502 - int32(1)
	if base.Ui32(v1506) <= base.Ui32(int32(19)) {
		goto L138
	} else {
		goto L139
	}
L57:
	;
	v324 = v261 & v220
	v325 = int32(1)
	v327 = int32(0)
	v332 = v47 & int32(112)
	v343 = (v220 + (v225<<(uint(v325)%32)-(v324+v250))&v261 + v325) >> (uint(v247) % 32)
	v344 = int32(-1)
	v346 = int32(base.Ui32(v220) >> (uint(v247) % 32))
	v351 = int32(16)
	v371 = v225 * v318
	v372 = v318
	goto L78
L58:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 548, 1))))
	switch v283 - int32(4) {
	case 0:
		goto L65
	default:
		v1643 = int32(-173)
		goto L43
	case 2:
		goto L64
	case 3:
		goto L63
	case 4:
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	if v275 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L61:
	;
	if v294 != 0 {
		v1643 = v294
		goto L43
	} else {
		goto L66
	}
L62:
	;
	v293 = F_wc_Sha512Update(m, v188, v190, int32(13))
	mBase = m.M
	v294 = v293
	goto L61
L63:
	;
	v291 = F_wc_Sha512Update(m, v188, v190, int32(13))
	mBase = m.M
	v294 = v291
	goto L61
L64:
	;
	v289 = F_wc_Sha256Update(m, v188, v190, int32(13))
	mBase = m.M
	v294 = v289
	goto L61
L65:
	;
	v287 = F_wc_ShaUpdate(m, v188, v190, int32(13))
	mBase = m.M
	v294 = v287
	goto L61
L66:
	;
	v296 = v271 - int32(6)
	v299 = v296*v225 - int32(13)
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 548, 1))))
	switch v301 - int32(4) {
	case 0:
		goto L71
	default:
		v1643 = int32(-173)
		goto L43
	case 2:
		goto L70
	case 3:
		goto L69
	case 4:
		goto L68
	}
L67:
	;
	if v308 != 0 {
		v1643 = v308
		goto L43
	} else {
		goto L72
	}
L68:
	;
	v307 = F_wc_Sha512Update(m, v188, l2, v299)
	mBase = m.M
	v308 = v307
	goto L67
L69:
	;
	v306 = F_wc_Sha512Update(m, v188, l2, v299)
	mBase = m.M
	v308 = v306
	goto L67
L70:
	;
	v305 = F_wc_Sha256Update(m, v188, l2, v299)
	mBase = m.M
	v308 = v305
	goto L67
L71:
	;
	v304 = F_wc_ShaUpdate(m, v188, l2, v299)
	mBase = m.M
	v308 = v304
	goto L67
L72:
	;
	if v47 == v274 {
		v318 = v296
		goto L57
	} else {
		goto L73
	}
L73:
	;
	base.MemoryFill(m, l1, int32(0), v47)
	v318 = v296
	goto L57
L74:
	;
	base.MemoryFill(m, l1, int32(0), v47)
	goto L76
L75:
	;
	goto L76
L76:
	;
	if v271 <= int32(0) {
		goto L56
	} else {
		goto L77
	}
L77:
	;
	v318 = v9
	goto L57
L78:
	;
	v395 = int32(-1)
	v396 = v372 ^ v395
	v398 = (v372 + (v346 ^ v344)) & (v346 + v396)
	v399 = int32(31)
	v400 = v398 >> (uint(v399) % 32)
	v403 = (v372 + (v343 ^ v344)) & (v396 + v343)
	v405 = v403 >> (uint(v399) % 32)
	v414 = v324 - v325
	v415 = v395
	goto L80
L79:
	;
	goto L56
L80:
	;
	v451 = v415 + (v327 - v324)
	v454 = int32(1)
	v455 = int32(base.Ui32(v451)>>(uint(int32(31))%32)) - v454
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 7, 1))) = uint8(v455)
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 7, 1))))
	v458 = v457 & v400
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 6, 1))) = uint8(v458)
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 6, 1))))
	v467 = v415 + v454
	v468 = v467 + v371
	if base.Ui32(v468) < base.Ui32(int32(13)) {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	v506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 548, 1))))
	switch v506 - int32(4) {
	case 0:
		goto L101
	default:
		v1643 = int32(-173)
		goto L43
	case 2:
		goto L100
	case 3:
		goto L99
	case 4:
		goto L98
	}
L82:
	;
	if v414&v398&v451 < int32(0) {
		goto L87
	} else {
		goto L88
	}
L83:
	;
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+(v371+v190)+int32(1))), 0, 1))))
	v481 = v474
	goto L82
L84:
	;
	goto L85
L85:
	;
	if base.Ui32(v215) <= base.Ui32(v468) {
		v481 = int32(0)
		goto L82
	} else {
		goto L86
	}
L86:
	;
	v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+(v371+(l2-int32(13)))+int32(1))), 0, 1))))
	v481 = v480
	goto L82
L87:
	;
	v484 = int32(-128)
	goto L89
L88:
	;
	v484 = v481
	goto L89
L89:
	;
	v485 = (v462 ^ int32(-1)) & v484
	if base.Ui32(v467) < base.Ui32(v225-int32(8)) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v498 = v485 & (v400 | (v405 ^ v395))
	goto L92
L91:
	;
	v494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+(v193-v225+v351)+int32(1))), 0, 1))))
	if v403 < int32(0) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+v193+int32(17))), 0, 1))) = uint8(v498)
	if v467+(v327-v225) != int32(-1) {
		v414 = v414 - int32(1)
		v415 = v467
		goto L80
	} else {
		goto L96
	}
L93:
	;
	v497 = v494
	goto L95
L94:
	;
	v497 = v485
	goto L95
L95:
	;
	v498 = v497
	goto L92
L96:
	;
	goto L81
L97:
	;
	if v521 != 0 {
		v1643 = v521
		goto L43
	} else {
		goto L102
	}
L98:
	;
	v520 = F_wc_Sha512Update(m, v188, v193+int32(16), v225)
	mBase = m.M
	v521 = v520
	goto L97
L99:
	;
	v517 = F_wc_Sha512Update(m, v188, v193+int32(16), v225)
	mBase = m.M
	v521 = v517
	goto L97
L100:
	;
	v514 = F_wc_Sha256Update(m, v188, v193+int32(16), v225)
	mBase = m.M
	v521 = v514
	goto L97
L101:
	;
	v511 = F_wc_ShaUpdate(m, v188, v193+int32(16), v225)
	mBase = m.M
	v521 = v511
	goto L97
L102:
	;
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 548, 1))))
	switch v523 - int32(4) {
	case 0:
		goto L107
	default:
		v1643 = int32(-173)
		goto L43
	case 2:
		goto L106
	case 3:
		goto L105
	case 4:
		goto L104
	}
L103:
	;
	if v1264 != 0 {
		v1643 = v1264
		goto L43
	} else {
		goto L124
	}
L104:
	;
	v957 = v193 + int32(16)
	v960 = int32(-173)
	if v188 == int32(0) {
		v1263 = v960
		goto L121
	} else {
		goto L122
	}
L105:
	;
	v723 = v193 + int32(16)
	v726 = int32(-173)
	if v188 == int32(0) {
		v955 = v726
		goto L117
	} else {
		goto L118
	}
L106:
	;
	v604 = v193 + int32(16)
	v612 = int32(-173)
	if v188 == int32(0) {
		v715 = v612
		goto L113
	} else {
		goto L114
	}
L107:
	;
	v527 = v193 + int32(16)
	v532 = int32(-173)
	if v188 == int32(0) {
		v599 = v532
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v1264 = v599
	goto L103
L109:
	;
	goto L108
L110:
	;
	if v527 == int32(0) {
		v599 = v532
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 76, 4)))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 80, 4)))
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 84, 4)))
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 88, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 92, 4)))
	v542 = int32(16)
	v545 = int32(-16711936)
	v547 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 16, 4))) = int32(base.Ui32((v541^base.I32_rotr(v541, v542))&v545)>>(uint(v547)%32)) ^ base.I32_rotr(v541, v547)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 12, 4))) = int32(base.Ui32((v540^base.I32_rotr(v540, v542))&v545)>>(uint(v547)%32)) ^ base.I32_rotr(v540, v547)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 8, 4))) = int32(base.Ui32((v539^base.I32_rotr(v539, v542))&v545)>>(uint(v547)%32)) ^ base.I32_rotr(v539, v547)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 4, 4))) = int32(base.Ui32((v538^base.I32_rotr(v538, v542))&v545)>>(uint(v547)%32)) ^ base.I32_rotr(v538, v547)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(base.Ui32((v537^base.I32_rotr(v537, v542))&v545)>>(uint(v547)%32)) ^ base.I32_rotr(v537, v547)
	v599 = int32(0)
	goto L109
L112:
	;
	v1264 = v715
	goto L103
L113:
	;
	goto L112
L114:
	;
	if v604 == int32(0) {
		v715 = v612
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 4)))
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 4)))
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 12, 4)))
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 16, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 20, 4)))
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 24, 4)))
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 28, 4)))
	v625 = int32(16)
	v628 = int32(-16711936)
	v630 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 28, 4))) = int32(base.Ui32((v624^base.I32_rotr(v624, v625))&v628)>>(uint(v630)%32)) ^ base.I32_rotr(v624, v630)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 24, 4))) = int32(base.Ui32((v623^base.I32_rotr(v623, v625))&v628)>>(uint(v630)%32)) ^ base.I32_rotr(v623, v630)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 20, 4))) = int32(base.Ui32((v622^base.I32_rotr(v622, v625))&v628)>>(uint(v630)%32)) ^ base.I32_rotr(v622, v630)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 16, 4))) = int32(base.Ui32((v621^base.I32_rotr(v621, v625))&v628)>>(uint(v630)%32)) ^ base.I32_rotr(v621, v630)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 12, 4))) = int32(base.Ui32((v620^base.I32_rotr(v620, v625))&v628)>>(uint(v630)%32)) ^ base.I32_rotr(v620, v630)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 8, 4))) = int32(base.Ui32((v619^base.I32_rotr(v619, v625))&v628)>>(uint(v630)%32)) ^ base.I32_rotr(v619, v630)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 4, 4))) = int32(base.Ui32((v618^base.I32_rotr(v618, v625))&v628)>>(uint(v630)%32)) ^ base.I32_rotr(v618, v630)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4))) = int32(base.Ui32((v617^base.I32_rotr(v617, v625))&v628)>>(uint(v630)%32)) ^ base.I32_rotr(v617, v630)
	v715 = int32(0)
	goto L113
L116:
	;
	v1264 = v955
	goto L103
L117:
	;
	goto L116
L118:
	;
	if v723 == int32(0) {
		v955 = v726
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v731 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 8)))
	v732 = int64(56)
	v734 = int64(65280)
	v736 = int64(40)
	v739 = int64(16711680)
	v741 = int64(24)
	v743 = int64(4278190080)
	v745 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 8))) = v731<<(uint(v732)%64) | v731&v734<<(uint(v736)%64) | (v731&v739<<(uint(v741)%64) | v731&v743<<(uint(v745)%64)) | (int64(base.Ui64(v731)>>(uint(v745)%64))&v743 | int64(base.Ui64(v731)>>(uint(v741)%64))&v739 | (int64(base.Ui64(v731)>>(uint(v736)%64))&v734 | int64(base.Ui64(v731)>>(uint(v732)%64))))
	v768 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 8, 8))) = v768<<(uint(v732)%64) | v768&v734<<(uint(v736)%64) | (v768&v739<<(uint(v741)%64) | v768&v743<<(uint(v745)%64)) | (int64(base.Ui64(v768)>>(uint(v745)%64))&v743 | int64(base.Ui64(v768)>>(uint(v741)%64))&v739 | (int64(base.Ui64(v768)>>(uint(v736)%64))&v734 | int64(base.Ui64(v768)>>(uint(v732)%64))))
	v805 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 16, 8))) = v805<<(uint(v732)%64) | v805&v734<<(uint(v736)%64) | (v805&v739<<(uint(v741)%64) | v805&v743<<(uint(v745)%64)) | (int64(base.Ui64(v805)>>(uint(v745)%64))&v743 | int64(base.Ui64(v805)>>(uint(v741)%64))&v739 | (int64(base.Ui64(v805)>>(uint(v736)%64))&v734 | int64(base.Ui64(v805)>>(uint(v732)%64))))
	v842 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 24, 8))) = v842<<(uint(v732)%64) | v842&v734<<(uint(v736)%64) | (v842&v739<<(uint(v741)%64) | v842&v743<<(uint(v745)%64)) | (int64(base.Ui64(v842)>>(uint(v745)%64))&v743 | int64(base.Ui64(v842)>>(uint(v741)%64))&v739 | (int64(base.Ui64(v842)>>(uint(v736)%64))&v734 | int64(base.Ui64(v842)>>(uint(v732)%64))))
	v879 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 32, 8))) = v879<<(uint(v732)%64) | v879&v734<<(uint(v736)%64) | (v879&v739<<(uint(v741)%64) | v879&v743<<(uint(v745)%64)) | (int64(base.Ui64(v879)>>(uint(v745)%64))&v743 | int64(base.Ui64(v879)>>(uint(v741)%64))&v739 | (int64(base.Ui64(v879)>>(uint(v736)%64))&v734 | int64(base.Ui64(v879)>>(uint(v732)%64))))
	v916 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 40, 8))) = v916<<(uint(v732)%64) | v916&v734<<(uint(v736)%64) | (v916&v739<<(uint(v741)%64) | v916&v743<<(uint(v745)%64)) | (int64(base.Ui64(v916)>>(uint(v745)%64))&v743 | int64(base.Ui64(v916)>>(uint(v741)%64))&v739 | (int64(base.Ui64(v916)>>(uint(v736)%64))&v734 | int64(base.Ui64(v916)>>(uint(v732)%64))))
	v955 = int32(0)
	goto L117
L120:
	;
	v1264 = v1263
	goto L103
L121:
	;
	goto L120
L122:
	;
	if v957 == int32(0) {
		v1263 = v960
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v965 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 8)))
	v966 = int64(56)
	v968 = int64(65280)
	v970 = int64(40)
	v973 = int64(16711680)
	v975 = int64(24)
	v977 = int64(4278190080)
	v979 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 0, 8))) = v965<<(uint(v966)%64) | v965&v968<<(uint(v970)%64) | (v965&v973<<(uint(v975)%64) | v965&v977<<(uint(v979)%64)) | (int64(base.Ui64(v965)>>(uint(v979)%64))&v977 | int64(base.Ui64(v965)>>(uint(v975)%64))&v973 | (int64(base.Ui64(v965)>>(uint(v970)%64))&v968 | int64(base.Ui64(v965)>>(uint(v966)%64))))
	v1002 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 8, 8))) = v1002<<(uint(v966)%64) | v1002&v968<<(uint(v970)%64) | (v1002&v973<<(uint(v975)%64) | v1002&v977<<(uint(v979)%64)) | (int64(base.Ui64(v1002)>>(uint(v979)%64))&v977 | int64(base.Ui64(v1002)>>(uint(v975)%64))&v973 | (int64(base.Ui64(v1002)>>(uint(v970)%64))&v968 | int64(base.Ui64(v1002)>>(uint(v966)%64))))
	v1039 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 16, 8))) = v1039<<(uint(v966)%64) | v1039&v968<<(uint(v970)%64) | (v1039&v973<<(uint(v975)%64) | v1039&v977<<(uint(v979)%64)) | (int64(base.Ui64(v1039)>>(uint(v979)%64))&v977 | int64(base.Ui64(v1039)>>(uint(v975)%64))&v973 | (int64(base.Ui64(v1039)>>(uint(v970)%64))&v968 | int64(base.Ui64(v1039)>>(uint(v966)%64))))
	v1076 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 24, 8))) = v1076<<(uint(v966)%64) | v1076&v968<<(uint(v970)%64) | (v1076&v973<<(uint(v975)%64) | v1076&v977<<(uint(v979)%64)) | (int64(base.Ui64(v1076)>>(uint(v979)%64))&v977 | int64(base.Ui64(v1076)>>(uint(v975)%64))&v973 | (int64(base.Ui64(v1076)>>(uint(v970)%64))&v968 | int64(base.Ui64(v1076)>>(uint(v966)%64))))
	v1113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 32, 8))) = v1113<<(uint(v966)%64) | v1113&v968<<(uint(v970)%64) | (v1113&v973<<(uint(v975)%64) | v1113&v977<<(uint(v979)%64)) | (int64(base.Ui64(v1113)>>(uint(v979)%64))&v977 | int64(base.Ui64(v1113)>>(uint(v975)%64))&v973 | (int64(base.Ui64(v1113)>>(uint(v970)%64))&v968 | int64(base.Ui64(v1113)>>(uint(v966)%64))))
	v1150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 40, 8))) = v1150<<(uint(v966)%64) | v1150&v968<<(uint(v970)%64) | (v1150&v973<<(uint(v975)%64) | v1150&v977<<(uint(v979)%64)) | (int64(base.Ui64(v1150)>>(uint(v979)%64))&v977 | int64(base.Ui64(v1150)>>(uint(v975)%64))&v973 | (int64(base.Ui64(v1150)>>(uint(v970)%64))&v968 | int64(base.Ui64(v1150)>>(uint(v966)%64))))
	v1187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 48, 8))) = v1187<<(uint(v966)%64) | v1187&v968<<(uint(v970)%64) | (v1187&v973<<(uint(v975)%64) | v1187&v977<<(uint(v979)%64)) | (int64(base.Ui64(v1187)>>(uint(v979)%64))&v977 | int64(base.Ui64(v1187)>>(uint(v975)%64))&v973 | (int64(base.Ui64(v1187)>>(uint(v970)%64))&v968 | int64(base.Ui64(v1187)>>(uint(v966)%64))))
	v1224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 56, 8))) = v1224<<(uint(v966)%64) | v1224&v968<<(uint(v970)%64) | (v1224&v973<<(uint(v975)%64) | v1224&v977<<(uint(v979)%64)) | (int64(base.Ui64(v1224)>>(uint(v979)%64))&v977 | int64(base.Ui64(v1224)>>(uint(v975)%64))&v973 | (int64(base.Ui64(v1224)>>(uint(v970)%64))&v968 | int64(base.Ui64(v1224)>>(uint(v966)%64))))
	v1263 = int32(0)
	goto L121
L124:
	;
	v1265 = int32(0)
	if base.B2i32(base.Ui32(v47) < base.Ui32(v351)) == v1265 {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	v1458 = int32(1)
	v1461 = v372 + v1458
	if v1461 < v271 {
		v371 = v468 + v1458
		v372 = v1461
		goto L78
	} else {
		goto L136
	}
L126:
	;
	v1271 = v193 + int32(16)
	v1273 = v332
	v1274 = v273
	goto L129
L127:
	;
	v1325 = v1265
	goto L128
L128:
	;
	v1369 = v193 + int32(16) + v1325
	v1371 = v47 - v1325
	v1372 = v1325 + (v42 + int32(504))
	goto L133
L129:
	;
	v1310 = int32(0)
	base.Simd_p_fx626(m, v1274, v1271, v405)
	v1318 = int32(16)
	v1323 = v1273 - v1318
	if v1323 != 0 {
		v1271 = v1271 + v1318
		v1273 = v1323
		v1274 = v1274 + v1318
		goto L129
	} else {
		goto L131
	}
L130:
	;
	if v332 == v47 {
		goto L125
	} else {
		goto L132
	}
L131:
	;
	goto L130
L132:
	;
	v1325 = v332
	goto L128
L133:
	;
	v1408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 0, 1))))
	v1409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 0, 1))))
	v1411 = v1408 | v1409&v405
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 0, 1))) = uint8(v1411)
	v1413 = int32(1)
	v1418 = v1371 - v1413
	if v1418 != 0 {
		v1369 = v1369 + v1413
		v1371 = v1418
		v1372 = v1372 + v1413
		goto L133
	} else {
		goto L135
	}
L134:
	;
	goto L125
L135:
	;
	goto L134
L136:
	;
	goto L79
L137:
	;
	v1515 = int32(-173)
	v1519 = v1502 - int32(1)
	if base.Ui32(v1519) <= base.Ui32(int32(19)) {
		goto L142
	} else {
		goto L143
	}
L138:
	;
	v1513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1506<<(uint(int32(2))%32)+int32(15988176))), 0, 4)))
	v1514 = v1513
	goto L140
L139:
	;
	v1514 = int32(-173)
	goto L140
L140:
	;
	goto L137
L141:
	;
	if v1514 < int32(0) {
		v1643 = v1515
		goto L43
	} else {
		goto L145
	}
L142:
	;
	v1526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1519<<(uint(int32(2))%32)+int32(15988256))), 0, 4)))
	v1527 = v1526
	goto L144
L143:
	;
	v1527 = v1515
	goto L144
L144:
	;
	goto L141
L145:
	;
	if v1527 < int32(0) {
		v1643 = v1515
		goto L43
	} else {
		goto L146
	}
L146:
	;
	v1536 = F_wc_HashInit_ex(m, v193+int32(16), v1502, int32(0), int32(-2))
	mBase = m.M
	goto L147
L147:
	;
	if v1536 != 0 {
		v1643 = v1536
		goto L43
	} else {
		goto L148
	}
L148:
	;
	v1538 = v193 + int32(16)
	v1540 = v42 + int32(376)
	v1542 = int32(-173)
	if v1538 == int32(0) {
		v1561 = v1542
		goto L151
	} else {
		goto L152
	}
L149:
	;
	v1614 = v193 + int32(16)
	if v1614 == int32(0) {
		goto L198
	} else {
		goto L199
	}
L150:
	;
	if v1563 != 0 {
		v1612 = v1563
		goto L149
	} else {
		goto L166
	}
L151:
	;
	v1563 = v1561
	goto L150
L152:
	;
	if v1527 != 0 {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v1546 = v1540
	goto L155
L154:
	;
	v1546 = int32(1)
	goto L155
L155:
	;
	if v1546 == int32(0) {
		v1561 = v1542
		goto L151
	} else {
		goto L156
	}
L156:
	;
	switch v1502 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v1561 = int32(-232)
		goto L151
	case 2:
		goto L165
	case 3:
		goto L164
	case 4:
		goto L163
	case 5:
		goto L162
	case 6:
		goto L161
	case 7:
		goto L160
	case 15:
		goto L159
	case 16:
		goto L158
	default:
		goto L157
	}
L157:
	;
	v1561 = int32(-173)
	goto L151
L158:
	;
	v1559 = F_wc_Sha512Update(m, v1538, v1540, v1527)
	mBase = m.M
	v1563 = v1559
	goto L150
L159:
	;
	v1558 = F_wc_Sha512Update(m, v1538, v1540, v1527)
	mBase = m.M
	v1563 = v1558
	goto L150
L160:
	;
	v1557 = F_wc_Sha512Update(m, v1538, v1540, v1527)
	mBase = m.M
	v1563 = v1557
	goto L150
L161:
	;
	v1556 = F_wc_Sha512Update(m, v1538, v1540, v1527)
	mBase = m.M
	v1563 = v1556
	goto L150
L162:
	;
	v1555 = F_wc_Sha256Update(m, v1538, v1540, v1527)
	mBase = m.M
	v1563 = v1555
	goto L150
L163:
	;
	v1554 = F_wc_Sha256Update(m, v1538, v1540, v1527)
	mBase = m.M
	v1563 = v1554
	goto L150
L164:
	;
	v1553 = F_wc_ShaUpdate(m, v1538, v1540, v1527)
	mBase = m.M
	v1563 = v1553
	goto L150
L165:
	;
	v1552 = F_wc_Md5Update(m, v1538, v1540, v1527)
	mBase = m.M
	v1563 = v1552
	goto L150
L166:
	;
	v1565 = v193 + int32(16)
	v1567 = int32(-173)
	if v1565 == int32(0) {
		v1586 = v1567
		goto L168
	} else {
		goto L169
	}
L167:
	;
	if v1588 != 0 {
		v1612 = v1588
		goto L149
	} else {
		goto L183
	}
L168:
	;
	v1588 = v1586
	goto L167
L169:
	;
	if v1514 != 0 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v1571 = v273
	goto L172
L171:
	;
	v1571 = int32(1)
	goto L172
L172:
	;
	if v1571 == int32(0) {
		v1586 = v1567
		goto L168
	} else {
		goto L173
	}
L173:
	;
	switch v1502 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v1586 = int32(-232)
		goto L168
	case 2:
		goto L182
	case 3:
		goto L181
	case 4:
		goto L180
	case 5:
		goto L179
	case 6:
		goto L178
	case 7:
		goto L177
	case 15:
		goto L176
	case 16:
		goto L175
	default:
		goto L174
	}
L174:
	;
	v1586 = int32(-173)
	goto L168
L175:
	;
	v1584 = F_wc_Sha512Update(m, v1565, v273, v1514)
	mBase = m.M
	v1588 = v1584
	goto L167
L176:
	;
	v1583 = F_wc_Sha512Update(m, v1565, v273, v1514)
	mBase = m.M
	v1588 = v1583
	goto L167
L177:
	;
	v1582 = F_wc_Sha512Update(m, v1565, v273, v1514)
	mBase = m.M
	v1588 = v1582
	goto L167
L178:
	;
	v1581 = F_wc_Sha512Update(m, v1565, v273, v1514)
	mBase = m.M
	v1588 = v1581
	goto L167
L179:
	;
	v1580 = F_wc_Sha256Update(m, v1565, v273, v1514)
	mBase = m.M
	v1588 = v1580
	goto L167
L180:
	;
	v1579 = F_wc_Sha256Update(m, v1565, v273, v1514)
	mBase = m.M
	v1588 = v1579
	goto L167
L181:
	;
	v1578 = F_wc_ShaUpdate(m, v1565, v273, v1514)
	mBase = m.M
	v1588 = v1578
	goto L167
L182:
	;
	v1577 = F_wc_Md5Update(m, v1565, v273, v1514)
	mBase = m.M
	v1588 = v1577
	goto L167
L183:
	;
	v1590 = v193 + int32(16)
	v1592 = int32(-173)
	if v1590 == int32(0) {
		v1609 = v1592
		goto L185
	} else {
		goto L186
	}
L184:
	;
	v1612 = v1611
	goto L149
L185:
	;
	v1611 = v1609
	goto L184
L186:
	;
	if l1 == int32(0) {
		v1609 = v1592
		goto L185
	} else {
		goto L187
	}
L187:
	;
	switch v1502 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v1609 = int32(-232)
		goto L185
	case 2:
		goto L196
	case 3:
		goto L195
	case 4:
		goto L194
	case 5:
		goto L193
	case 6:
		goto L192
	case 7:
		goto L191
	case 15:
		goto L190
	case 16:
		goto L189
	default:
		goto L188
	}
L188:
	;
	v1609 = int32(-173)
	goto L185
L189:
	;
	v1607 = F_wc_Sha512_256Final(m, v1590, l1)
	mBase = m.M
	v1611 = v1607
	goto L184
L190:
	;
	v1606 = F_wc_Sha512_224Final(m, v1590, l1)
	mBase = m.M
	v1611 = v1606
	goto L184
L191:
	;
	v1605 = F_wc_Sha512Final(m, v1590, l1)
	mBase = m.M
	v1611 = v1605
	goto L184
L192:
	;
	v1604 = F_wc_Sha384Final(m, v1590, l1)
	mBase = m.M
	v1611 = v1604
	goto L184
L193:
	;
	v1603 = F_wc_Sha256Final(m, v1590, l1)
	mBase = m.M
	v1611 = v1603
	goto L184
L194:
	;
	v1602 = F_wc_Sha224Final(m, v1590, l1)
	mBase = m.M
	v1611 = v1602
	goto L184
L195:
	;
	v1601 = F_wc_ShaFinal(m, v1590, l1)
	mBase = m.M
	v1611 = v1601
	goto L184
L196:
	;
	v1600 = F_wc_Md5Final(m, v1590, l1)
	mBase = m.M
	v1611 = v1600
	goto L184
L197:
	;
	v1643 = v1612
	goto L43
L198:
	;
	goto L197
L199:
	;
	switch v1502 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		goto L198
	case 2:
		goto L208
	case 3:
		goto L207
	case 4:
		goto L206
	case 5:
		goto L205
	case 6:
		goto L204
	case 7:
		goto L203
	case 15:
		goto L202
	case 16:
		goto L201
	default:
		goto L200
	}
L200:
	;
	goto L198
L201:
	;
	F_wc_Sha512_224Free(m, v1614)
	mBase = m.M
	goto L197
L202:
	;
	F_wc_Sha512_224Free(m, v1614)
	mBase = m.M
	goto L197
L203:
	;
	F_wc_Sha512Free(m, v1614)
	mBase = m.M
	goto L197
L204:
	;
	F_wc_Sha512Free(m, v1614)
	mBase = m.M
	goto L197
L205:
	;
	F_wc_Sha224Free(m, v1614)
	mBase = m.M
	goto L197
L206:
	;
	F_wc_Sha224Free(m, v1614)
	mBase = m.M
	goto L197
L207:
	;
	goto L197
L208:
	;
	goto L197
L209:
	;
	if v1720 != 0 {
		v1862 = v1720
		goto L34
	} else {
		goto L227
	}
L210:
	;
	v1720 = v1718
	goto L209
L211:
	;
	goto L212
L212:
	;
	goto L214
L214:
	;
	if v1685 == int32(0) {
		v1718 = v1688
		goto L210
	} else {
		goto L215
	}
L215:
	;
	goto L216
L216:
	;
	v1698 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683)), 549, 1))))
	if v1698 == int32(0) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v1701 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683)), 548, 1))))
	v1704 = F_HmacKeyHashUpdate(m, v1701, v1683, v42+int32(248))
	mBase = m.M
	if v1704 != 0 {
		v1718 = v1704
		goto L210
	} else {
		goto L220
	}
L218:
	;
	goto L219
L219:
	;
	v1709 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683)), 548, 1))))
	switch v1709 - int32(3) {
	case 0:
		goto L226
	case 1:
		goto L225
	case 2:
		goto L224
	case 3:
		goto L223
	case 4:
		goto L222
	case 5:
		goto L221
	default:
		v1718 = int32(0)
		goto L210
	}
L220:
	;
	v1705 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683)), 549, 1))) = uint8(v1705)
	goto L219
L221:
	;
	v1717 = F_wc_Sha512Update(m, v1683, v1685, v1686)
	mBase = m.M
	v1718 = v1717
	goto L210
L222:
	;
	v1716 = F_wc_Sha512Update(m, v1683, v1685, v1686)
	mBase = m.M
	v1720 = v1716
	goto L209
L223:
	;
	v1715 = F_wc_Sha256Update(m, v1683, v1685, v1686)
	mBase = m.M
	v1720 = v1715
	goto L209
L224:
	;
	v1714 = F_wc_Sha256Update(m, v1683, v1685, v1686)
	mBase = m.M
	v1720 = v1714
	goto L209
L225:
	;
	v1713 = F_wc_ShaUpdate(m, v1683, v1685, v1686)
	mBase = m.M
	v1720 = v1713
	goto L209
L226:
	;
	v1712 = F_wc_Md5Update(m, v1683, v1685, v1686)
	mBase = m.M
	v1720 = v1712
	goto L209
L227:
	;
	v1722 = v42 + int32(24)
	v1724 = int32(-173)
	if v1722 == int32(0) {
		v1754 = v1724
		goto L229
	} else {
		goto L230
	}
L228:
	;
	if v1756 != 0 {
		v1862 = v1756
		goto L34
	} else {
		goto L246
	}
L229:
	;
	v1756 = v1754
	goto L228
L230:
	;
	if v4 != 0 {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	v1728 = l2
	goto L233
L232:
	;
	v1728 = int32(1)
	goto L233
L233:
	;
	if v1728 == int32(0) {
		v1754 = v1724
		goto L229
	} else {
		goto L234
	}
L234:
	;
	v1731 = int32(0)
	if v4 == v1731 {
		v1754 = v1731
		goto L229
	} else {
		goto L235
	}
L235:
	;
	v1734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722)), 549, 1))))
	if v1734 == int32(0) {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	v1737 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722)), 548, 1))))
	v1740 = F_HmacKeyHashUpdate(m, v1737, v1722, v42+int32(248))
	mBase = m.M
	if v1740 != 0 {
		v1754 = v1740
		goto L229
	} else {
		goto L239
	}
L237:
	;
	goto L238
L238:
	;
	v1745 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722)), 548, 1))))
	switch v1745 - int32(3) {
	case 0:
		goto L245
	case 1:
		goto L244
	case 2:
		goto L243
	case 3:
		goto L242
	case 4:
		goto L241
	case 5:
		goto L240
	default:
		v1754 = int32(0)
		goto L229
	}
L239:
	;
	v1741 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722)), 549, 1))) = uint8(v1741)
	goto L238
L240:
	;
	v1753 = F_wc_Sha512Update(m, v1722, l2, v4)
	mBase = m.M
	v1754 = v1753
	goto L229
L241:
	;
	v1752 = F_wc_Sha512Update(m, v1722, l2, v4)
	mBase = m.M
	v1756 = v1752
	goto L228
L242:
	;
	v1751 = F_wc_Sha256Update(m, v1722, l2, v4)
	mBase = m.M
	v1756 = v1751
	goto L228
L243:
	;
	v1750 = F_wc_Sha256Update(m, v1722, l2, v4)
	mBase = m.M
	v1756 = v1750
	goto L228
L244:
	;
	v1749 = F_wc_ShaUpdate(m, v1722, l2, v4)
	mBase = m.M
	v1756 = v1749
	goto L228
L245:
	;
	v1748 = F_wc_Md5Update(m, v1722, l2, v4)
	mBase = m.M
	v1756 = v1748
	goto L228
L246:
	;
	v1758 = v42 + int32(24)
	v1761 = int32(-173)
	if v1758 == int32(0) {
		v1846 = v1761
		goto L248
	} else {
		goto L249
	}
L247:
	;
	v1862 = v1846
	goto L34
L248:
	;
	goto L247
L249:
	;
	if l1 == int32(0) {
		v1846 = v1761
		goto L248
	} else {
		goto L250
	}
L250:
	;
	v1766 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 549, 1))))
	if v1766 == int32(0) {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	v1769 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 548, 1))))
	v1772 = F_HmacKeyHashUpdate(m, v1769, v1758, v42+int32(248))
	mBase = m.M
	if v1772 != 0 {
		v1846 = v1772
		goto L248
	} else {
		goto L254
	}
L252:
	;
	goto L253
L253:
	;
	v1777 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 548, 1))))
	switch v1777 - int32(3) {
	case 0:
		goto L261
	case 1:
		goto L260
	case 2:
		goto L259
	case 3:
		goto L258
	case 4:
		goto L257
	case 5:
		goto L256
	default:
		v1846 = int32(-173)
		goto L248
	}
L254:
	;
	v1773 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 549, 1))) = uint8(v1773)
	goto L253
L255:
	;
	if v1842 != 0 {
		v1846 = v1842
		goto L248
	} else {
		goto L280
	}
L256:
	;
	v1831 = v42 + int32(504)
	v1832 = F_wc_Sha512Final(m, v1758, v1831)
	mBase = m.M
	if v1832 != 0 {
		v1846 = v1832
		goto L248
	} else {
		goto L277
	}
L257:
	;
	v1821 = v42 + int32(504)
	v1822 = F_wc_Sha384Final(m, v1758, v1821)
	mBase = m.M
	if v1822 != 0 {
		v1846 = v1822
		goto L248
	} else {
		goto L274
	}
L258:
	;
	v1811 = v42 + int32(504)
	v1812 = F_wc_Sha256Final(m, v1758, v1811)
	mBase = m.M
	if v1812 != 0 {
		v1846 = v1812
		goto L248
	} else {
		goto L271
	}
L259:
	;
	v1801 = v42 + int32(504)
	v1802 = F_wc_Sha224Final(m, v1758, v1801)
	mBase = m.M
	if v1802 != 0 {
		v1846 = v1802
		goto L248
	} else {
		goto L268
	}
L260:
	;
	v1791 = v42 + int32(504)
	v1792 = F_wc_ShaFinal(m, v1758, v1791)
	mBase = m.M
	if v1792 != 0 {
		v1846 = v1792
		goto L248
	} else {
		goto L265
	}
L261:
	;
	v1781 = v42 + int32(504)
	v1782 = F_wc_Md5Final(m, v1758, v1781)
	mBase = m.M
	if v1782 != 0 {
		v1846 = v1782
		goto L248
	} else {
		goto L262
	}
L262:
	;
	v1786 = F_wc_Md5Update(m, v1758, v42+int32(376), int32(64))
	mBase = m.M
	if v1786 != 0 {
		v1846 = v1786
		goto L248
	} else {
		goto L263
	}
L263:
	;
	v1788 = F_wc_Md5Update(m, v1758, v1781, int32(16))
	mBase = m.M
	if v1788 != 0 {
		v1846 = v1788
		goto L248
	} else {
		goto L264
	}
L264:
	;
	v1789 = F_wc_Md5Final(m, v1758, l1)
	mBase = m.M
	v1842 = v1789
	goto L255
L265:
	;
	v1796 = F_wc_ShaUpdate(m, v1758, v42+int32(376), int32(64))
	mBase = m.M
	if v1796 != 0 {
		v1846 = v1796
		goto L248
	} else {
		goto L266
	}
L266:
	;
	v1798 = F_wc_ShaUpdate(m, v1758, v1791, int32(20))
	mBase = m.M
	if v1798 != 0 {
		v1846 = v1798
		goto L248
	} else {
		goto L267
	}
L267:
	;
	v1799 = F_wc_ShaFinal(m, v1758, l1)
	mBase = m.M
	v1842 = v1799
	goto L255
L268:
	;
	v1806 = F_wc_Sha256Update(m, v1758, v42+int32(376), int32(64))
	mBase = m.M
	if v1806 != 0 {
		v1846 = v1806
		goto L248
	} else {
		goto L269
	}
L269:
	;
	v1808 = F_wc_Sha256Update(m, v1758, v1801, int32(28))
	mBase = m.M
	if v1808 != 0 {
		v1846 = v1808
		goto L248
	} else {
		goto L270
	}
L270:
	;
	v1809 = F_wc_Sha224Final(m, v1758, l1)
	mBase = m.M
	v1842 = v1809
	goto L255
L271:
	;
	v1816 = F_wc_Sha256Update(m, v1758, v42+int32(376), int32(64))
	mBase = m.M
	if v1816 != 0 {
		v1846 = v1816
		goto L248
	} else {
		goto L272
	}
L272:
	;
	v1818 = F_wc_Sha256Update(m, v1758, v1811, int32(32))
	mBase = m.M
	if v1818 != 0 {
		v1846 = v1818
		goto L248
	} else {
		goto L273
	}
L273:
	;
	v1819 = F_wc_Sha256Final(m, v1758, l1)
	mBase = m.M
	v1842 = v1819
	goto L255
L274:
	;
	v1826 = F_wc_Sha512Update(m, v1758, v42+int32(376), int32(128))
	mBase = m.M
	if v1826 != 0 {
		v1846 = v1826
		goto L248
	} else {
		goto L275
	}
L275:
	;
	v1828 = F_wc_Sha512Update(m, v1758, v1821, int32(48))
	mBase = m.M
	if v1828 != 0 {
		v1846 = v1828
		goto L248
	} else {
		goto L276
	}
L276:
	;
	v1829 = F_wc_Sha384Final(m, v1758, l1)
	mBase = m.M
	v1842 = v1829
	goto L255
L277:
	;
	v1836 = F_wc_Sha512Update(m, v1758, v42+int32(376), int32(128))
	mBase = m.M
	if v1836 != 0 {
		v1846 = v1836
		goto L248
	} else {
		goto L278
	}
L278:
	;
	v1838 = F_wc_Sha512Update(m, v1758, v1831, int32(64))
	mBase = m.M
	if v1838 != 0 {
		v1846 = v1838
		goto L248
	} else {
		goto L279
	}
L279:
	;
	v1839 = F_wc_Sha512Final(m, v1758, l1)
	mBase = m.M
	v1842 = v1839
	goto L255
L280:
	;
	v1843 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 549, 1))) = uint8(v1843)
	v1846 = v1843
	goto L248
L281:
	;
	v1915 = v1862
	goto L1
L282:
	;
	v1889 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 548, 1))))
	switch v1889 - int32(5) {
	case 0:
		goto L289
	case 1:
		goto L288
	case 2:
		goto L287
	case 3:
		goto L286
	default:
		goto L285
	}
L283:
	;
	goto L284
L284:
	;
	goto L281
L285:
	;
	v1896 = base.AtomicFence(m)
	base.MemoryFill(m, v1888, int32(0), int32(552))
	v1900 = base.AtomicFence(m)
	goto L284
L286:
	;
	F_wc_Sha512Free(m, v1888)
	mBase = m.M
	goto L285
L287:
	;
	F_wc_Sha512Free(m, v1888)
	mBase = m.M
	goto L285
L288:
	;
	F_wc_Sha224Free(m, v1888)
	mBase = m.M
	goto L285
L289:
	;
	F_wc_Sha224Free(m, v1888)
	mBase = m.M
	goto L285
}
func F_TlsSessionCacheGetAndLock(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int64
	_ = v124
	var v125 int64
	_ = v125
	var v129 int64
	_ = v129
	var v130 int64
	_ = v130
	var v133 int64
	_ = v133
	var v134 int64
	_ = v134
	var v138 int64
	_ = v138
	var v139 int64
	_ = v139
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v205 int32
	_ = v205
	v6 = int32(0)
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v6
	v22 = m.G0
	v24 = v22 - int32(96)
	m.G0 = v24
	v28 = F_wc_InitMd5_ex(m, v24, v6, int32(-2))
	mBase = m.M
	if v28 == v6 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v15 - int32(-64)
	return v205
L2:
	;
	if v36 != 0 {
		v205 = v36
		goto L1
	} else {
		goto L9
	}
L3:
	;
	v31 = F_wc_Md5Update(m, v24, l0, int32(32))
	mBase = m.M
	if v31 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v36 = v28
	goto L5
L5:
	;
	m.G0 = v24 + int32(96)
	goto L2
L6:
	;
	v34 = F_wc_Md5Final(m, v24, v15)
	mBase = m.M
	v35 = v34
	goto L8
L7:
	;
	v35 = v31
	goto L8
L8:
	;
	v36 = v35
	goto L5
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v46 = int32(8)
	v52 = base.I32_rem_u_s(int32(base.Ui32((v40^base.I32_rotr(v40, int32(16)))&int32(-16711936))>>(uint(v46)%32))^base.I32_rotr(v40, v46), int32(11))
	if l3 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v63 != 0 {
		v205 = int32(-313)
		goto L1
	} else {
		goto L22
	}
L11:
	;
	v56 = F___pthread_mutex_lock(m, int32(18970800))
	mBase = m.M
	if v56 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	goto L13
L13:
	;
	v61 = F___pthread_mutex_lock(m, int32(18970800))
	mBase = m.M
	if v61 != 0 {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	v63 = v57
	goto L10
L15:
	;
	v57 = int32(-106)
	goto L17
L16:
	;
	v57 = int32(0)
	goto L17
L17:
	;
	goto L14
L18:
	;
	v63 = v62
	goto L10
L19:
	;
	v62 = int32(-106)
	goto L21
L20:
	;
	v62 = int32(0)
	goto L21
L21:
	;
	goto L18
L22:
	;
	v70 = v52 * int32(656)
	v71 = int32(18970832) + v70
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v72) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v75 = int32(-1)
	goto L25
L24:
	;
	v75 = int32(0)
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v75
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v84 = v77&int32(3) | v72&(v80^int32(-1))
	if int32(0) < v84 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v205 = int32(0)
	goto L1
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v52
	goto L26
L28:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	if base.Ui32(v88-int32(4)) < base.Ui32(int32(-3)) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v168 != 0 {
		goto L27
	} else {
		goto L44
	}
L31:
	;
	v95 = int32(2)
	goto L33
L32:
	;
	v95 = v88 - int32(1)
	goto L33
L33:
	;
	v109 = v95
	v111 = v84 + int32(1)
	goto L34
L34:
	;
	v118 = v70 + int32(18970840) + v109*int32(216)
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 100, 1))))
	if v119 != int32(32) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L30
L36:
	;
	if v109 <= int32(0) {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 56, 1))))
	if v122 != l4 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 68, 8)))
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(84))), 0, 8)))
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 8)))
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 76, 8)))
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(92))), 0, 8)))
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 8)))
	if v124^v125|(v129^v130)|(v133^v134|(v138^v139)) != int64(0) {
		goto L36
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v118
	goto L27
L40:
	;
	v151 = int32(2)
	goto L42
L41:
	;
	v151 = v109 - int32(1)
	goto L42
L42:
	;
	v152 = int32(1)
	v153 = v111 - v152
	if v152 < v153 {
		v109 = v151
		v111 = v153
		goto L34
	} else {
		goto L43
	}
L43:
	;
	goto L35
L44:
	;
	v172 = F___pthread_mutex_unlock(m, int32(18970800))
	mBase = m.M
	goto L46
L45:
	;
	goto L26
L46:
	;
	goto L48
L48:
	;
	goto L45
}
