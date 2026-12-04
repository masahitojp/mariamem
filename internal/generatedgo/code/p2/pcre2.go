package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__pcre2_check_escape_8(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v318 int32
	_ = v318
	var v339 int32
	_ = v339
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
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
	var v378 int32
	_ = v378
	var v397 int32
	_ = v397
	var v407 int32
	_ = v407
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v445 int32
	_ = v445
	var v451 int32
	_ = v451
	var v459 int32
	_ = v459
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v530 int32
	_ = v530
	var v536 int32
	_ = v536
	var v544 int32
	_ = v544
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v600 int32
	_ = v600
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v634 int32
	_ = v634
	var v646 int32
	_ = v646
	var v655 int32
	_ = v655
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v743 int32
	_ = v743
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v771 int32
	_ = v771
	var v777 int32
	_ = v777
	var v785 int32
	_ = v785
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v800 int32
	_ = v800
	var v807 int32
	_ = v807
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v841 int32
	_ = v841
	var v847 int32
	_ = v847
	var v858 int32
	_ = v858
	var v867 int32
	_ = v867
	var v878 int32
	_ = v878
	var v889 int32
	_ = v889
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v907 int32
	_ = v907
	var v915 int32
	_ = v915
	var v919 int32
	_ = v919
	var v922 int32
	_ = v922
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
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v958 int32
	_ = v958
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v986 int32
	_ = v986
	var v992 int32
	_ = v992
	var v1000 int32
	_ = v1000
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1015 int32
	_ = v1015
	var v1022 int32
	_ = v1022
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1056 int32
	_ = v1056
	var v1060 int32
	_ = v1060
	var v1064 int32
	_ = v1064
	var v1067 int32
	_ = v1067
	var v1071 int32
	_ = v1071
	var v1073 int32
	_ = v1073
	var v1078 int32
	_ = v1078
	var v1085 int32
	_ = v1085
	var v1087 int32
	_ = v1087
	var v1101 int32
	_ = v1101
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1144 int32
	_ = v1144
	var v1155 int32
	_ = v1155
	var v1158 int32
	_ = v1158
	var v1161 int32
	_ = v1161
	var v1163 int32
	_ = v1163
	var v1172 int32
	_ = v1172
	var v1178 int32
	_ = v1178
	var v1186 int32
	_ = v1186
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1225 int32
	_ = v1225
	var v1226 int32
	_ = v1226
	var v1227 int32
	_ = v1227
	var v1242 int32
	_ = v1242
	var v1250 int32
	_ = v1250
	var v1255 int32
	_ = v1255
	var v1258 int32
	_ = v1258
	var v1269 int32
	_ = v1269
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1306 int32
	_ = v1306
	var v1307 int32
	_ = v1307
	var v1312 int32
	_ = v1312
	var v1323 int32
	_ = v1323
	var v1326 int32
	_ = v1326
	var v1329 int32
	_ = v1329
	var v1331 int32
	_ = v1331
	var v1340 int32
	_ = v1340
	var v1346 int32
	_ = v1346
	var v1354 int32
	_ = v1354
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1393 int32
	_ = v1393
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1410 int32
	_ = v1410
	var v1414 int32
	_ = v1414
	var v1438 int32
	_ = v1438
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1447 int32
	_ = v1447
	var v1455 int32
	_ = v1455
	var v1460 int32
	_ = v1460
	var v1464 int32
	_ = v1464
	var v1474 int32
	_ = v1474
	var v1479 int32
	_ = v1479
	var v1488 int32
	_ = v1488
	var v1491 int32
	_ = v1491
	var v1492 int32
	_ = v1492
	var v1502 int32
	_ = v1502
	var v1506 int32
	_ = v1506
	var v1514 int32
	_ = v1514
	var v1519 int32
	_ = v1519
	var v1528 int32
	_ = v1528
	var v1534 int32
	_ = v1534
	var v1537 int32
	_ = v1537
	var v1557 int32
	_ = v1557
	var v1565 int32
	_ = v1565
	var v1566 int32
	_ = v1566
	var v1571 int32
	_ = v1571
	var v1583 int32
	_ = v1583
	var v1584 int32
	_ = v1584
	var v1593 int32
	_ = v1593
	var v1608 int32
	_ = v1608
	var v1613 int32
	_ = v1613
	var v1615 int32
	_ = v1615
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1621 int32
	_ = v1621
	var v1626 int32
	_ = v1626
	var v1628 int32
	_ = v1628
	var v1633 int32
	_ = v1633
	var v1640 int32
	_ = v1640
	var v1643 int32
	_ = v1643
	var v1654 int32
	_ = v1654
	var v1655 int32
	_ = v1655
	var v1663 int32
	_ = v1663
	var v1669 int32
	_ = v1669
	var v1672 int32
	_ = v1672
	var v1684 int32
	_ = v1684
	var v1687 int32
	_ = v1687
	var v1706 int32
	_ = v1706
	var v1714 int32
	_ = v1714
	var v1720 int32
	_ = v1720
	var v1732 int32
	_ = v1732
	var v1754 int32
	_ = v1754
	var v1764 int32
	_ = v1764
	var v1765 int32
	_ = v1765
	var v1773 int32
	_ = v1773
	var v1782 int32
	_ = v1782
	var v1794 int32
	_ = v1794
	var v1798 int32
	_ = v1798
	var v1799 int32
	_ = v1799
	var v1802 int32
	_ = v1802
	var v1803 int32
	_ = v1803
	var v1813 int32
	_ = v1813
	var v1817 int32
	_ = v1817
	var v1825 int32
	_ = v1825
	var v1837 int32
	_ = v1837
	var v1844 int32
	_ = v1844
	var v1852 int32
	_ = v1852
	var v1865 int32
	_ = v1865
	var v1874 int32
	_ = v1874
	var v1877 int32
	_ = v1877
	var v1878 int32
	_ = v1878
	var v1926 int32
	_ = v1926
	var v1927 int32
	_ = v1927
	var v1934 int32
	_ = v1934
	var v1935 int32
	_ = v1935
	var v1941 int32
	_ = v1941
	var v1947 int32
	_ = v1947
	var v1958 int32
	_ = v1958
	var v1961 int32
	_ = v1961
	var v1965 int32
	_ = v1965
	var v1974 int32
	_ = v1974
	var v1986 int32
	_ = v1986
	var v1987 int32
	_ = v1987
	var v1991 int32
	_ = v1991
	var v2000 int32
	_ = v2000
	var v2012 int32
	_ = v2012
	var v2020 int32
	_ = v2020
	var v2032 int32
	_ = v2032
	var v2039 int32
	_ = v2039
	var v2042 int32
	_ = v2042
	var v2047 int32
	_ = v2047
	var v2052 int32
	_ = v2052
	var v2054 int32
	_ = v2054
	var v2055 int32
	_ = v2055
	var v2060 int32
	_ = v2060
	var v2062 int32
	_ = v2062
	var v2079 int32
	_ = v2079
	var v2100 int32
	_ = v2100
	var v2113 int32
	_ = v2113
	var v2116 int32
	_ = v2116
	var v2124 int32
	_ = v2124
	var v2127 int32
	_ = v2127
	var v2136 int32
	_ = v2136
	var v2137 int32
	_ = v2137
	var v2147 int32
	_ = v2147
	var v2148 int32
	_ = v2148
	var v2149 int32
	_ = v2149
	var v2156 int32
	_ = v2156
	var v2167 int32
	_ = v2167
	var v2169 int32
	_ = v2169
	var v2172 int32
	_ = v2172
	var v2174 int32
	_ = v2174
	var v2175 int32
	_ = v2175
	var v2177 int32
	_ = v2177
	var v2189 int32
	_ = v2189
	var v2197 int32
	_ = v2197
	var v2204 int32
	_ = v2204
	var v2211 int32
	_ = v2211
	var v2217 int32
	_ = v2217
	var v2239 int32
	_ = v2239
	var v2247 int32
	_ = v2247
	var v2248 int32
	_ = v2248
	var v2252 int32
	_ = v2252
	var v2264 int32
	_ = v2264
	var v2287 int32
	_ = v2287
	var v2301 int32
	_ = v2301
	var v2302 int32
	_ = v2302
	var v2309 int32
	_ = v2309
	var v2312 int32
	_ = v2312
	var v2326 int32
	_ = v2326
	var v2335 int32
	_ = v2335
	var v2339 int32
	_ = v2339
	var v2350 int32
	_ = v2350
	var v2378 int32
	_ = v2378
	var v2395 int32
	_ = v2395
	var v2397 int32
	_ = v2397
	var v2404 int32
	_ = v2404
	var v2416 int32
	_ = v2416
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v23) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v21 + int32(16)
	return v2416
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(101)
	v2416 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v29 = v23 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v29
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	v33 = l4 & int32(524288)
	if v33 == int32(0) {
		v151 = v29
		v152 = v31
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v157 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v157
	if base.Ui32(v152-int32(123)) < base.Ui32(int32(-75)) {
		v2378 = v152
		goto L21
	} else {
		goto L22
	}
L6:
	;
	if base.Ui32(v31) < base.Ui32(int32(192)) {
		v151 = v29
		v152 = v31
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if v31&int32(32) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v43 = v23 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v43
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
	v151 = v43
	v152 = v31<<(uint(int32(6))%32)&int32(1984) | v49&int32(63)
	goto L5
L9:
	;
	goto L10
L10:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	v55 = v53 & int32(63)
	if v31&int32(16) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v61 = v23 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v61
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2, 1))))
	v151 = v61
	v152 = v63&int32(63) | (v31<<(uint(int32(12))%32)&int32(61440) | v55<<(uint(int32(6))%32))
	goto L5
L12:
	;
	goto L13
L13:
	;
	if v31&int32(8) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v79 = v23 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v79
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3, 1))))
	v82 = int32(63)
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2, 1))))
	v151 = v79
	v152 = v81&v82 | (v31<<(uint(int32(18))%32)&int32(1835008) | v55<<(uint(int32(12))%32) | v91&v82<<(uint(int32(6))%32))
	goto L5
L15:
	;
	goto L16
L16:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 1))))
	v99 = int32(63)
	v100 = v98 & v99
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3, 1))))
	v103 = v101 & v99
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2, 1))))
	v106 = v104 & v99
	if v31&int32(4) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v112 = v23 + int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v112
	v151 = v112
	v152 = v31<<(uint(int32(24))%32)&int32(50331648) | v55<<(uint(int32(18))%32) | v106<<(uint(int32(12))%32) | v103<<(uint(int32(6))%32) | v100
	goto L5
L18:
	;
	goto L19
L19:
	;
	v128 = int32(6)
	v129 = v23 + v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v129
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 5, 1))))
	v151 = v129
	v152 = v131&int32(63) | (v31<<(uint(int32(30))%32)&int32(1073741824) | v55<<(uint(int32(24))%32) | v106<<(uint(int32(18))%32) | v103<<(uint(int32(12))%32) | v100<<(uint(v128)%32))
	goto L5
L20:
	;
	v2404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v2404
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v2397
	v2416 = v2395
	goto L1
L21:
	;
	v2395 = int32(0)
	v2397 = v2378
	goto L20
L22:
	;
	v165 = v152 - int32(48)
	v168 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165<<(uint(int32(1))%32))), 16205008, 2))))
	if v168 != 0 {
		goto L32
	} else {
		goto L33
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(178)
	v2378 = v152
	goto L21
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(167)
	v2378 = v2174
	goto L21
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v2217 + int32(1)
	v2378 = v2174
	goto L21
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v2309
	v2312 = v2301 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v2312
	if v33 == int32(0) {
		v2378 = v2302
		goto L21
	} else {
		goto L557
	}
L27:
	;
	if base.Ui32(l1) <= base.Ui32(v2100) {
		goto L23
	} else {
		goto L517
	}
L28:
	;
	if l1-v1941 < int32(2) {
		goto L495
	} else {
		goto L496
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v1934
	v1941 = v1934
	v1947 = v1935
	goto L28
L30:
	;
	switch v152 - int32(48) {
	case 0:
		goto L73
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto L74
	default:
		goto L70
	case 22, 28, 60:
		goto L78
	case 37:
		goto L76
	case 51:
		goto L69
	case 55:
		goto L75
	case 63:
		goto L72
	case 69:
		goto L77
	case 72:
		goto L68
	}
L31:
	;
	v1934 = v210
	v1935 = v210 - int32(1)
	goto L29
L32:
	;
	if int32(0) < v168 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L34
L34:
	;
	v236 = l5 & int32(32)
	if l8 != 0 {
		goto L61
	} else {
		goto L62
	}
L35:
	;
	if v165 != int32(66) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	if l8 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L38:
	;
	v2395 = v157
	v2397 = v168
	goto L20
L39:
	;
	goto L40
L40:
	;
	if l5&int32(16) != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v177 = int32(10)
	goto L43
L42:
	;
	v177 = int32(13)
	goto L43
L43:
	;
	v2378 = v177
	goto L21
L44:
	;
	if v165 != int32(30) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	if base.B2i32(v152&int32(95) != int32(80))&base.B2i32(v165 != int32(40)) != 0 {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 140, 4))) = v187 | int32(1048576)
	goto L44
L47:
	;
	v2395 = int32(0) - v168
	v2397 = v152
	goto L20
L48:
	;
	goto L49
L49:
	;
	v195 = int32(12)
	if base.Ui32(l1) <= base.Ui32(v151) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v2395 = v195
	v2397 = int32(78)
	goto L20
L51:
	;
	goto L52
L52:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v198 != int32(123) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v2395 = v195
	v2397 = int32(78)
	goto L20
L54:
	;
	goto L55
L55:
	;
	v203 = v151 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v203
	if base.Ui32(l1) <= base.Ui32(v203) {
		v1941 = v203
		v1947 = v151
		goto L28
	} else {
		goto L56
	}
L56:
	;
	v210 = v203
	goto L57
L57:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))))
	if base.B2i32(v224 != int32(32))&base.B2i32(v224 != int32(9)) != 0 {
		goto L31
	} else {
		goto L59
	}
L58:
	;
	v1934 = v231
	v1935 = v231 - int32(1)
	goto L29
L59:
	;
	v231 = v210 + int32(1)
	if base.Ui32(v231) < base.Ui32(l1) {
		v210 = v231
		goto L57
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	v258 = base.B2i32(v236|l4&int32(2) == int32(0))
	goto L30
L62:
	;
	goto L63
L63:
	;
	v242 = int32(1)
	if base.Ui32(v152) < base.Ui32(int32(58)) {
		v258 = v242
		goto L30
	} else {
		goto L64
	}
L64:
	;
	v246 = v152 - int32(99)
	if base.B2i32(base.Ui32(v246) <= base.Ui32(int32(21)))&(int32(base.Ui32(int32(2101265))>>(uint(v246)%32))&int32(1)) != 0 {
		v258 = v242
		goto L30
	} else {
		goto L65
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(103)
	v2378 = v152
	goto L21
L66:
	;
	v1926 = int32(0)
	v1927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v1927 <= v1926 {
		goto L490
	} else {
		goto L491
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(178)
	v2378 = int32(111)
	goto L21
L68:
	;
	if v258 == int32(0) {
		goto L468
	} else {
		goto L469
	}
L69:
	;
	if base.Ui32(l1) <= base.Ui32(v151) {
		goto L461
	} else {
		goto L462
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(103)
	v2378 = v152
	goto L21
L71:
	;
	v1764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v1764 != 0 {
		goto L458
	} else {
		goto L459
	}
L72:
	;
	if base.Ui32(l1) <= base.Ui32(v151) {
		goto L403
	} else {
		goto L404
	}
L73:
	;
	v1438 = l1 - v151
	if base.Ui32(v1438) <= base.Ui32(l1) {
		goto L380
	} else {
		goto L381
	}
L74:
	;
	if l7 != 0 {
		goto L282
	} else {
		goto L283
	}
L75:
	;
	v430 = int32(103)
	if l7 != 0 {
		v2395 = v157
		v2397 = v430
		goto L20
	} else {
		goto L123
	}
L76:
	;
	v425 = int32(85)
	if v258 == int32(0) {
		v2395 = v157
		v2397 = v425
		goto L20
	} else {
		goto L122
	}
L77:
	;
	if v258 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(137)
	v2378 = v152
	goto L21
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(137)
	v2378 = int32(117)
	goto L21
L80:
	;
	goto L81
L81:
	;
	v267 = int32(117)
	if base.Ui32(l1) <= base.Ui32(v151) {
		v2395 = v157
		v2397 = v267
		goto L20
	} else {
		goto L82
	}
L82:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v236 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v407
	if v33 != 0 {
		goto L107
	} else {
		goto L108
	}
L84:
	;
	if l1-v151 < int32(4) {
		v2395 = v157
		v2397 = v267
		goto L20
	} else {
		goto L102
	}
L85:
	;
	if v269 != int32(123) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v275 = v151 + int32(1)
	if base.Ui32(v275) < base.Ui32(l1) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	if l7 != 0 {
		v2395 = v157
		v2397 = v267
		goto L20
	} else {
		goto L101
	}
L88:
	;
	v282 = v275
	v286 = int32(0)
	goto L91
L89:
	;
	goto L90
L90:
	;
	v339 = v151
	goto L87
L91:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 1))))
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 16205168, 1))))
	if v297 != int32(255) {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	goto L90
L93:
	;
	v318 = v282 + int32(1)
	if v318 != l1 {
		v282 = v318
		v286 = v286<<(uint(int32(4))%32) | v297
		goto L91
	} else {
		goto L100
	}
L94:
	;
	if base.Ui32(v286) < base.Ui32(int32(268435456)) {
		goto L93
	} else {
		goto L97
	}
L95:
	;
	v305 = v151
	goto L96
L96:
	;
	v307 = v282 - int32(1)
	if v307 == v305 {
		v339 = v307
		goto L87
	} else {
		goto L98
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(177)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v282
	v305 = v282
	goto L96
L98:
	;
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 1))))
	if v309 != int32(125) {
		v339 = v305
		goto L87
	} else {
		goto L99
	}
L99:
	;
	v397 = v286
	v407 = v282 + int32(1)
	goto L83
L100:
	;
	goto L92
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v339 + int32(1)
	v2395 = int32(29)
	v2397 = v267
	goto L20
L102:
	;
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 16205168, 1))))
	if v363 == int32(255) {
		v2395 = v157
		v2397 = v267
		goto L20
	} else {
		goto L103
	}
L103:
	;
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 1, 1))))
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 16205168, 1))))
	if v367 == int32(255) {
		v2395 = v157
		v2397 = v267
		goto L20
	} else {
		goto L104
	}
L104:
	;
	v370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 2, 1))))
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 16205168, 1))))
	if v371 == int32(255) {
		v2395 = v157
		v2397 = v267
		goto L20
	} else {
		goto L105
	}
L105:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 3, 1))))
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16205168, 1))))
	if v375 == int32(255) {
		v2395 = v157
		v2397 = v267
		goto L20
	} else {
		goto L106
	}
L106:
	;
	v378 = int32(4)
	v397 = (v367<<(uint(v378)%32)|v363<<(uint(int32(8))%32)|v371)<<(uint(v378)%32) | v375
	v407 = v151 + v378
	goto L83
L107:
	;
	if base.Ui32(int32(1114112)) <= base.Ui32(v397) {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	goto L109
L109:
	;
	if base.Ui32(v397) < base.Ui32(int32(256)) {
		goto L119
	} else {
		goto L120
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(177)
	v2378 = v397
	goto L21
L111:
	;
	goto L112
L112:
	;
	if l5&int32(1) != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v2395 = v157
	v2397 = v397
	goto L20
L114:
	;
	goto L115
L115:
	;
	if v397&int32(2095104) != int32(55296) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v2395 = v157
	v2397 = v397
	goto L20
L117:
	;
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(173)
	v2378 = v397
	goto L21
L119:
	;
	v2395 = v157
	v2397 = v397
	goto L20
L120:
	;
	goto L121
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(177)
	v2378 = v397
	goto L21
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(137)
	v2378 = v425
	goto L21
L123:
	;
	if base.Ui32(l1) <= base.Ui32(v151) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(157)
	v2378 = v430
	goto L21
L125:
	;
	goto L126
L126:
	;
	if l8 == int32(0) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v436 != int32(60) {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	goto L129
L129:
	;
	v624 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v624 == int32(39) {
		goto L180
	} else {
		goto L181
	}
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(157)
	v2378 = v430
	goto L21
L131:
	;
	goto L132
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v151 + int32(1)
	v445 = v21 + int32(8)
	v451 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v451
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	goto L136
L133:
	;
	if v600 == int32(0) {
		goto L169
	} else {
		goto L170
	}
L134:
	;
	v481 = base.B2i32(base.Ui32(l1) <= base.Ui32(v459))
	if base.Ui32(l1) <= base.Ui32(v459) {
		v600 = v451
		goto L141
	} else {
		goto L142
	}
L135:
	;
	goto L134
L136:
	;
	goto L135
L141:
	;
	goto L133
L142:
	;
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v482-int32(48))&int32(255)) {
		v600 = v451
		goto L141
	} else {
		goto L143
	}
L143:
	;
	if base.Ui32(l1) <= base.Ui32(v459) {
		v553 = v459
		v554 = v451
		goto L145
	} else {
		goto L146
	}
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4))) = v583
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(4))), 0, 4))) = v584
	v600 = v585
	goto L141
L145:
	;
	v583 = v553
	v584 = v554
	v585 = int32(1)
	goto L144
L146:
	;
	v496 = v459
	v497 = v451
	goto L147
L147:
	;
	v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v502-int32(48))&int32(255)) {
		v553 = v496
		v554 = v497
		goto L145
	} else {
		goto L149
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(161)
	v519 = int32(0)
	v521 = v496 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v521) {
		v583 = v521
		v584 = v513
		v585 = v519
		goto L144
	} else {
		goto L154
	}
L149:
	;
	v513 = v497*int32(10) + v502 - int32(48)
	if base.Ui32(v513) <= base.Ui32(int32(65535)) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v516 = v496 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v516) {
		v553 = v516
		v554 = v513
		goto L145
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	goto L148
L153:
	;
	v496 = v516
	v497 = v513
	goto L147
L154:
	;
	v530 = v521
	goto L155
L155:
	;
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v536-int32(48))&int32(255)) {
		v583 = v530
		v584 = v513
		v585 = v519
		goto L144
	} else {
		goto L157
	}
L156:
	;
	v583 = l1
	v584 = v513
	v585 = v519
	goto L144
L157:
	;
	v544 = v530 + int32(1)
	if base.Ui32(v544) < base.Ui32(l1) {
		v530 = v544
		goto L155
	} else {
		goto L158
	}
L158:
	;
	goto L156
L169:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v608 != 0 {
		goto L172
	} else {
		goto L173
	}
L170:
	;
	goto L171
L171:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if base.Ui32(v610) < base.Ui32(l1) {
		goto L176
	} else {
		goto L177
	}
L172:
	;
	v609 = int32(0)
	goto L174
L173:
	;
	v609 = int32(27)
	goto L174
L174:
	;
	v2395 = v609
	v2397 = v430
	goto L20
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v610 + int32(1)
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v2395 = v621 ^ int32(-1)
	v2397 = v430
	goto L20
L176:
	;
	v612 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 1))))
	if v612 == int32(62) {
		goto L175
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(219)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v610
	v2378 = v430
	goto L21
L179:
	;
	goto L178
L180:
	;
	v2395 = int32(27)
	v2397 = v430
	goto L20
L181:
	;
	goto L182
L182:
	;
	if v624 == int32(60) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v2395 = int32(27)
	v2397 = v430
	goto L20
L184:
	;
	goto L185
L185:
	;
	if v624 == int32(123) {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v634 = v151 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v634
	if base.Ui32(v634) < base.Ui32(l1) {
		goto L189
	} else {
		goto L190
	}
L187:
	;
	goto L188
L188:
	;
	v902 = v21 + int32(12)
	v903 = int32(65535)
	v907 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v907
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 4)))
	if l6 < v907 {
		goto L247
	} else {
		goto L248
	}
L189:
	;
	v646 = v634
	goto L192
L190:
	;
	goto L191
L191:
	;
	v687 = v21 + int32(8)
	v688 = int32(65535)
	v692 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v692
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 4)))
	if l6 < v692 {
		goto L201
	} else {
		goto L202
	}
L192:
	;
	v655 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 1))))
	if base.B2i32(v655 != int32(32))&base.B2i32(v655 != int32(9)) == int32(0) {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v666
	goto L191
L194:
	;
	v664 = v646 + int32(1)
	if base.Ui32(v664) < base.Ui32(l1) {
		v646 = v664
		goto L192
	} else {
		goto L197
	}
L195:
	;
	v666 = v646
	goto L196
L196:
	;
	goto L193
L197:
	;
	v666 = v664
	goto L196
L198:
	;
	if v841 == int32(0) {
		goto L71
	} else {
		goto L234
	}
L199:
	;
	v722 = base.B2i32(base.Ui32(l1) <= base.Ui32(v719))
	if base.Ui32(l1) <= base.Ui32(v719) {
		v841 = v692
		goto L206
	} else {
		goto L207
	}
L200:
	;
	v718 = v688
	v719 = v716
	v720 = v717
	v721 = v692
	goto L199
L201:
	;
	v716 = v700
	v717 = int32(0)
	goto L200
L202:
	;
	if base.Ui32(l1) <= base.Ui32(v700) {
		goto L201
	} else {
		goto L203
	}
L203:
	;
	v704 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 1))))
	switch v704 - int32(43) {
	case 0:
		goto L205
	default:
		v718 = v688
		v719 = v700
		v720 = v692
		v721 = v692
		goto L199
	case 2:
		goto L204
	}
L204:
	;
	v712 = int32(1)
	v716 = v700 + v712
	v717 = v712
	goto L200
L205:
	;
	v707 = int32(1)
	v718 = v688 - l6
	v719 = v700 + v707
	v720 = v707
	v721 = v707
	goto L199
L206:
	;
	goto L198
L207:
	;
	v723 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v723-int32(48))&int32(255)) {
		v841 = v692
		goto L206
	} else {
		goto L208
	}
L208:
	;
	if base.Ui32(l1) <= base.Ui32(v719) {
		v794 = v719
		v795 = v692
		goto L210
	} else {
		goto L211
	}
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 4))) = v824
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(4))), 0, 4))) = v825
	v841 = v826
	goto L206
L210:
	;
	v800 = int32(1)
	if v720 == int32(0) {
		v824 = v794
		v825 = v795
		v826 = v800
		goto L209
	} else {
		goto L224
	}
L211:
	;
	v737 = v719
	v738 = v692
	goto L212
L212:
	;
	v743 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v743-int32(48))&int32(255)) {
		v794 = v737
		v795 = v738
		goto L210
	} else {
		goto L214
	}
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(161)
	v760 = int32(0)
	v762 = v737 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v762) {
		v824 = v762
		v825 = v754
		v826 = v760
		goto L209
	} else {
		goto L219
	}
L214:
	;
	v754 = v738*int32(10) + v743 - int32(48)
	if base.Ui32(v754) <= base.Ui32(v718) {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v757 = v737 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v757) {
		v794 = v757
		v795 = v754
		goto L210
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	goto L213
L218:
	;
	v737 = v757
	v738 = v754
	goto L212
L219:
	;
	v771 = v762
	goto L220
L220:
	;
	v777 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v777-int32(48))&int32(255)) {
		v824 = v771
		v825 = v754
		v826 = v760
		goto L209
	} else {
		goto L222
	}
L221:
	;
	v824 = l1
	v825 = v754
	v826 = v760
	goto L209
L222:
	;
	v785 = v771 + int32(1)
	if base.Ui32(v785) < base.Ui32(l1) {
		v771 = v785
		goto L220
	} else {
		goto L223
	}
L223:
	;
	goto L221
L224:
	;
	if v795 == int32(0) {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(126)
	v807 = int32(0)
	v824 = v794
	v825 = v807
	v826 = v807
	goto L209
L226:
	;
	goto L227
L227:
	;
	if v721 != 0 {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v824 = v794
	v825 = l6 + v795
	v826 = v800
	goto L209
L229:
	;
	goto L230
L230:
	;
	if base.Ui32(l6) < base.Ui32(v795) {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(115)
	v824 = v794
	v825 = v795
	v826 = int32(0)
	goto L209
L232:
	;
	goto L233
L233:
	;
	v824 = v794
	v825 = l6 - v795 + int32(1)
	v826 = v800
	goto L209
L234:
	;
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if base.Ui32(l1) <= base.Ui32(v847) {
		v889 = v847
		goto L235
	} else {
		goto L236
	}
L235:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(219)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v889
	v2378 = v430
	goto L21
L236:
	;
	v858 = v847
	goto L237
L237:
	;
	v867 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 0, 1))))
	if v867 == int32(9) {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	v889 = l1
	goto L235
L239:
	;
	v878 = v858 + int32(1)
	if v878 != l1 {
		v858 = v878
		goto L237
	} else {
		goto L243
	}
L240:
	;
	if v867 == int32(32) {
		goto L239
	} else {
		goto L241
	}
L241:
	;
	if v867 != int32(125) {
		v889 = v858
		goto L235
	} else {
		goto L242
	}
L242:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v858 + int32(1)
	goto L66
L243:
	;
	goto L238
L244:
	;
	if v1056 != 0 {
		goto L66
	} else {
		goto L280
	}
L245:
	;
	v937 = base.B2i32(base.Ui32(l1) <= base.Ui32(v934))
	if base.Ui32(l1) <= base.Ui32(v934) {
		v1056 = v907
		goto L252
	} else {
		goto L253
	}
L246:
	;
	v933 = v903
	v934 = v931
	v935 = v932
	v936 = v907
	goto L245
L247:
	;
	v931 = v915
	v932 = int32(0)
	goto L246
L248:
	;
	if base.Ui32(l1) <= base.Ui32(v915) {
		goto L247
	} else {
		goto L249
	}
L249:
	;
	v919 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 0, 1))))
	switch v919 - int32(43) {
	case 0:
		goto L251
	default:
		v933 = v903
		v934 = v915
		v935 = v907
		v936 = v907
		goto L245
	case 2:
		goto L250
	}
L250:
	;
	v927 = int32(1)
	v931 = v915 + v927
	v932 = v927
	goto L246
L251:
	;
	v922 = int32(1)
	v933 = v903 - l6
	v934 = v915 + v922
	v935 = v922
	v936 = v922
	goto L245
L252:
	;
	goto L244
L253:
	;
	v938 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v938-int32(48))&int32(255)) {
		v1056 = v907
		goto L252
	} else {
		goto L254
	}
L254:
	;
	if base.Ui32(l1) <= base.Ui32(v934) {
		v1009 = v934
		v1010 = v907
		goto L256
	} else {
		goto L257
	}
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 4))) = v1039
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(4))), 0, 4))) = v1040
	v1056 = v1041
	goto L252
L256:
	;
	v1015 = int32(1)
	if v935 == int32(0) {
		v1039 = v1009
		v1040 = v1010
		v1041 = v1015
		goto L255
	} else {
		goto L270
	}
L257:
	;
	v952 = v934
	v953 = v907
	goto L258
L258:
	;
	v958 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v958-int32(48))&int32(255)) {
		v1009 = v952
		v1010 = v953
		goto L256
	} else {
		goto L260
	}
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(161)
	v975 = int32(0)
	v977 = v952 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v977) {
		v1039 = v977
		v1040 = v969
		v1041 = v975
		goto L255
	} else {
		goto L265
	}
L260:
	;
	v969 = v953*int32(10) + v958 - int32(48)
	if base.Ui32(v969) <= base.Ui32(v933) {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	v972 = v952 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v972) {
		v1009 = v972
		v1010 = v969
		goto L256
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	goto L259
L264:
	;
	v952 = v972
	v953 = v969
	goto L258
L265:
	;
	v986 = v977
	goto L266
L266:
	;
	v992 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v992-int32(48))&int32(255)) {
		v1039 = v986
		v1040 = v969
		v1041 = v975
		goto L255
	} else {
		goto L268
	}
L267:
	;
	v1039 = l1
	v1040 = v969
	v1041 = v975
	goto L255
L268:
	;
	v1000 = v986 + int32(1)
	if base.Ui32(v1000) < base.Ui32(l1) {
		v986 = v1000
		goto L266
	} else {
		goto L269
	}
L269:
	;
	goto L267
L270:
	;
	if v1010 == int32(0) {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(126)
	v1022 = int32(0)
	v1039 = v1009
	v1040 = v1022
	v1041 = v1022
	goto L255
L272:
	;
	goto L273
L273:
	;
	if v936 != 0 {
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v1039 = v1009
	v1040 = l6 + v1010
	v1041 = v1015
	goto L255
L275:
	;
	goto L276
L276:
	;
	if base.Ui32(l6) < base.Ui32(v1010) {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(115)
	v1039 = v1009
	v1040 = v1010
	v1041 = int32(0)
	goto L255
L278:
	;
	goto L279
L279:
	;
	v1039 = v1009
	v1040 = l6 - v1010 + int32(1)
	v1041 = v1015
	goto L255
L280:
	;
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v1060 != 0 {
		v2395 = v157
		v2397 = v430
		goto L20
	} else {
		goto L281
	}
L281:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(157)
	v2378 = v430
	goto L21
L282:
	;
	if base.Ui32(int32(55)) < base.Ui32(v152) {
		v2395 = int32(0)
		v2397 = v152
		goto L20
	} else {
		goto L378
	}
L283:
	;
	v1064 = v151 - int32(1)
	if l5&int32(8192) != 0 {
		goto L284
	} else {
		goto L285
	}
L284:
	;
	v1067 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 0, 1))))
	if base.Ui32(int32(55)) < base.Ui32(v1067) {
		goto L287
	} else {
		goto L288
	}
L285:
	;
	goto L286
L286:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v1064
	v1255 = v21 + int32(12)
	v1258 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v1258
	v1269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 0, 4)))
	goto L335
L287:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v1064
	v1085 = int32(0)
	v1087 = v21 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v1085
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 0, 4)))
	goto L295
L288:
	;
	v1071 = v151 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v1071) {
		goto L287
	} else {
		goto L289
	}
L289:
	;
	v1073 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v1073&int32(248) != int32(48) {
		goto L287
	} else {
		goto L290
	}
L290:
	;
	v1078 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 0, 1))))
	if v1078&int32(248) == int32(48) {
		goto L282
	} else {
		goto L291
	}
L291:
	;
	goto L287
L292:
	;
	if v1242 == int32(0) {
		goto L328
	} else {
		goto L329
	}
L293:
	;
	v1123 = base.B2i32(base.Ui32(l1) <= base.Ui32(v1101))
	if base.Ui32(l1) <= base.Ui32(v1101) {
		v1242 = v1085
		goto L300
	} else {
		goto L301
	}
L294:
	;
	goto L293
L295:
	;
	goto L294
L300:
	;
	goto L292
L301:
	;
	v1124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1101)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v1124-int32(48))&int32(255)) {
		v1242 = v1085
		goto L300
	} else {
		goto L302
	}
L302:
	;
	if base.Ui32(l1) <= base.Ui32(v1101) {
		v1195 = v1101
		v1196 = v1085
		goto L304
	} else {
		goto L305
	}
L303:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 0, 4))) = v1225
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(4))), 0, 4))) = v1226
	v1242 = v1227
	goto L300
L304:
	;
	v1225 = v1195
	v1226 = v1196
	v1227 = int32(1)
	goto L303
L305:
	;
	v1138 = v1101
	v1139 = v1085
	goto L306
L306:
	;
	v1144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v1144-int32(48))&int32(255)) {
		v1195 = v1138
		v1196 = v1139
		goto L304
	} else {
		goto L308
	}
L307:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v1085
	v1161 = int32(0)
	v1163 = v1138 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v1163) {
		v1225 = v1163
		v1226 = v1155
		v1227 = v1161
		goto L303
	} else {
		goto L313
	}
L308:
	;
	v1155 = v1139*int32(10) + v1144 - int32(48)
	if base.Ui32(v1155) <= base.Ui32(int32(65535)) {
		goto L309
	} else {
		goto L310
	}
L309:
	;
	v1158 = v1138 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v1158) {
		v1195 = v1158
		v1196 = v1155
		goto L304
	} else {
		goto L312
	}
L310:
	;
	goto L311
L311:
	;
	goto L307
L312:
	;
	v1138 = v1158
	v1139 = v1155
	goto L306
L313:
	;
	v1172 = v1163
	goto L314
L314:
	;
	v1178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1172)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v1178-int32(48))&int32(255)) {
		v1225 = v1172
		v1226 = v1155
		v1227 = v1161
		goto L303
	} else {
		goto L316
	}
L315:
	;
	v1225 = l1
	v1226 = v1155
	v1227 = v1161
	goto L303
L316:
	;
	v1186 = v1172 + int32(1)
	if base.Ui32(v1186) < base.Ui32(l1) {
		v1172 = v1186
		goto L314
	} else {
		goto L317
	}
L317:
	;
	goto L315
L328:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(161)
	v2395 = v1085
	v2397 = v152
	goto L20
L329:
	;
	goto L330
L330:
	;
	v1250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v2395 = v1250 ^ int32(-1)
	v2397 = v152
	goto L20
L331:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(161)
	v2378 = v152
	goto L21
L332:
	;
	if v1410 != 0 {
		goto L368
	} else {
		goto L369
	}
L333:
	;
	v1291 = base.B2i32(base.Ui32(l1) <= base.Ui32(v1269))
	if base.Ui32(l1) <= base.Ui32(v1269) {
		v1410 = v1258
		goto L340
	} else {
		goto L341
	}
L334:
	;
	goto L333
L335:
	;
	goto L334
L340:
	;
	goto L332
L341:
	;
	v1292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1269)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v1292-int32(48))&int32(255)) {
		v1410 = v1258
		goto L340
	} else {
		goto L342
	}
L342:
	;
	if base.Ui32(l1) <= base.Ui32(v1269) {
		v1363 = v1269
		v1364 = v1258
		goto L344
	} else {
		goto L345
	}
L343:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 0, 4))) = v1393
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(4))), 0, 4))) = v1394
	v1410 = v1395
	goto L340
L344:
	;
	v1393 = v1363
	v1394 = v1364
	v1395 = int32(1)
	goto L343
L345:
	;
	v1306 = v1269
	v1307 = v1258
	goto L346
L346:
	;
	v1312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1306)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v1312-int32(48))&int32(255)) {
		v1363 = v1306
		v1364 = v1307
		goto L344
	} else {
		goto L348
	}
L347:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v1258
	v1329 = int32(0)
	v1331 = v1306 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v1331) {
		v1393 = v1331
		v1394 = v1323
		v1395 = v1329
		goto L343
	} else {
		goto L353
	}
L348:
	;
	v1323 = v1307*int32(10) + v1312 - int32(48)
	if base.Ui32(v1323) <= base.Ui32(int32(65535)) {
		goto L349
	} else {
		goto L350
	}
L349:
	;
	v1326 = v1306 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v1326) {
		v1363 = v1326
		v1364 = v1323
		goto L344
	} else {
		goto L352
	}
L350:
	;
	goto L351
L351:
	;
	goto L347
L352:
	;
	v1306 = v1326
	v1307 = v1323
	goto L346
L353:
	;
	v1340 = v1331
	goto L354
L354:
	;
	v1346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1340)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v1346-int32(48))&int32(255)) {
		v1393 = v1340
		v1394 = v1323
		v1395 = v1329
		goto L343
	} else {
		goto L356
	}
L355:
	;
	v1393 = l1
	v1394 = v1323
	v1395 = v1329
	goto L343
L356:
	;
	v1354 = v1340 + int32(1)
	if base.Ui32(v1354) < base.Ui32(l1) {
		v1340 = v1354
		goto L354
	} else {
		goto L357
	}
L357:
	;
	goto L355
L368:
	;
	v1414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if base.Ui32(v1414) <= base.Ui32(l6) {
		goto L371
	} else {
		goto L372
	}
L369:
	;
	goto L370
L370:
	;
	if base.Ui32(int32(2147483646)) < base.Ui32(l6) {
		goto L331
	} else {
		goto L376
	}
L371:
	;
	if base.Ui32(int32(65536)) <= base.Ui32(v1414) {
		goto L331
	} else {
		goto L375
	}
L372:
	;
	if base.Ui32(int32(55)) < base.Ui32(v152) {
		goto L371
	} else {
		goto L373
	}
L373:
	;
	if int32(9) < v1414 {
		goto L73
	} else {
		goto L374
	}
L374:
	;
	goto L371
L375:
	;
	v2395 = v1414 ^ int32(-1)
	v2397 = v152
	goto L20
L376:
	;
	if base.Ui32(v152) < base.Ui32(int32(56)) {
		goto L73
	} else {
		goto L377
	}
L377:
	;
	goto L331
L378:
	;
	goto L73
L379:
	;
	v1492 = int32(0)
	if l5&int32(16384) == v1492 {
		v2395 = v1492
		v2397 = v1491
		goto L20
	} else {
		goto L400
	}
L380:
	;
	v1441 = v1438
	goto L382
L381:
	;
	v1441 = int32(0)
	goto L382
L382:
	;
	v1442 = int32(1)
	v1443 = v1441 + v1442
	if v1443 == v1442 {
		goto L383
	} else {
		goto L384
	}
L383:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v151
	v1488 = v1441
	v1491 = v165
	goto L379
L384:
	;
	goto L385
L385:
	;
	v1447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v1447&int32(248) != int32(48) {
		goto L386
	} else {
		goto L387
	}
L386:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v151
	v1488 = int32(0)
	v1491 = v165
	goto L379
L387:
	;
	goto L388
L388:
	;
	v1455 = v151 + int32(1)
	v1460 = v165<<(uint(int32(3))%32) + v1447 - int32(48)
	if v1443 == int32(2) {
		goto L389
	} else {
		goto L390
	}
L389:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v1455
	v1488 = v1441
	v1491 = v1460
	goto L379
L390:
	;
	goto L391
L391:
	;
	v1464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1455)), 0, 1))))
	if v1464&int32(248) != int32(48) {
		goto L392
	} else {
		goto L393
	}
L392:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v1455
	v1488 = int32(1)
	v1491 = v1460
	goto L379
L393:
	;
	goto L394
L394:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v151 + int32(2)
	v1474 = int32(1)
	v1479 = v1460<<(uint(int32(3))%32) + v1464 - int32(48)
	if base.Ui32(v1479) < base.Ui32(int32(256)) {
		v1488 = v1474
		v1491 = v1479
		goto L379
	} else {
		goto L395
	}
L395:
	;
	if l5&int32(8192) != 0 {
		goto L396
	} else {
		goto L397
	}
L396:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(202)
	v1488 = v1474
	v1491 = v1479
	goto L379
L397:
	;
	goto L398
L398:
	;
	if v33 != 0 {
		v1488 = v1474
		v1491 = v1479
		goto L379
	} else {
		goto L399
	}
L399:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(151)
	v1488 = v1474
	v1491 = v1479
	goto L379
L400:
	;
	if v1488|v1491 != 0 {
		v2395 = v1492
		v2397 = v1491
		goto L20
	} else {
		goto L401
	}
L401:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(198)
	v2378 = int32(0)
	goto L21
L402:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v1519
	if v1528 == int32(125) {
		goto L67
	} else {
		goto L413
	}
L403:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(155)
	v2378 = int32(111)
	goto L21
L404:
	;
	v1502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v1502 != int32(123) {
		goto L403
	} else {
		goto L405
	}
L405:
	;
	v1506 = v151 + int32(1)
	if base.Ui32(v1506) < base.Ui32(l1) {
		goto L406
	} else {
		goto L407
	}
L406:
	;
	v1514 = v151 + int32(1)
	v1519 = v1506
	goto L409
L407:
	;
	v1557 = v1506
	goto L408
L408:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v1557
	goto L67
L409:
	;
	v1528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1519)), 0, 1))))
	if base.B2i32(v1528 != int32(32))&base.B2i32(v1528 != int32(9)) != 0 {
		goto L402
	} else {
		goto L411
	}
L410:
	;
	v1557 = l1
	goto L408
L411:
	;
	v1534 = int32(1)
	v1537 = v1519 + v1534
	if v1537 != l1 {
		v1514 = v1514 + v1534
		v1519 = v1537
		goto L409
	} else {
		goto L412
	}
L412:
	;
	goto L410
L413:
	;
	v1565 = int32(1)
	v1566 = int32(0)
	if base.Ui32(l1) <= base.Ui32(v1519) {
		goto L415
	} else {
		goto L416
	}
L414:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v1640
	if base.Ui32(l1) <= base.Ui32(v1640) {
		v1684 = v1640
		v1687 = v1566
		goto L434
	} else {
		goto L435
	}
L415:
	;
	v1626 = v1514
	v1628 = v1565
	v1633 = int32(0)
	v1640 = v1519
	goto L414
L416:
	;
	goto L417
L417:
	;
	if v33 != 0 {
		goto L418
	} else {
		goto L419
	}
L418:
	;
	v1571 = int32(1114111)
	goto L420
L419:
	;
	v1571 = int32(255)
	goto L420
L420:
	;
	v1583 = int32(0)
	v1584 = v1519
	goto L421
L421:
	;
	v1593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1584)), 0, 1))))
	if v1593&int32(248) != int32(48) {
		goto L424
	} else {
		goto L425
	}
L422:
	;
	v1626 = v1617
	v1628 = v1618
	v1633 = v1621
	v1640 = v1617
	goto L414
L423:
	;
	goto L422
L424:
	;
	v1617 = v1584
	v1618 = v1565
	v1621 = v1583
	goto L423
L425:
	;
	goto L426
L426:
	;
	if v1583 == int32(0) {
		goto L428
	} else {
		goto L429
	}
L427:
	;
	v1615 = v1584 + int32(1)
	if v1615 != l1 {
		v1583 = v1613
		v1584 = v1615
		goto L421
	} else {
		goto L433
	}
L428:
	;
	if v1593 == int32(48) {
		v1613 = int32(0)
		goto L427
	} else {
		goto L431
	}
L429:
	;
	goto L430
L430:
	;
	v1608 = v1593 + v1583<<(uint(int32(3))%32) - int32(48)
	if base.Ui32(v1608) <= base.Ui32(v1571) {
		v1613 = v1608
		goto L427
	} else {
		goto L432
	}
L431:
	;
	goto L430
L432:
	;
	v1617 = v1584 + int32(1)
	v1618 = int32(0)
	v1621 = v1608
	goto L423
L433:
	;
	v1617 = v1519 + (l1 - v1514)
	v1618 = v1565
	v1621 = v1613
	goto L423
L434:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v1684
	if v1628 == int32(0) {
		goto L441
	} else {
		goto L442
	}
L435:
	;
	v1643 = l1 - v1626
	v1654 = v1643
	v1655 = v1640
	goto L437
L436:
	;
	v1684 = v1655
	v1687 = int32(1)
	goto L434
L437:
	;
	v1663 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1655)), 0, 1))))
	if base.B2i32(v1663 != int32(32))&base.B2i32(v1663 != int32(9)) != 0 {
		goto L436
	} else {
		goto L439
	}
L438:
	;
	v1684 = v1640 + v1643
	v1687 = v1566
	goto L434
L439:
	;
	v1669 = int32(1)
	v1672 = v1654 - v1669
	if v1672 != 0 {
		v1654 = v1672
		v1655 = v1655 + v1669
		goto L437
	} else {
		goto L440
	}
L440:
	;
	goto L438
L441:
	;
	if base.Ui32(l1) <= base.Ui32(v1684) {
		v1732 = v1684
		goto L444
	} else {
		goto L445
	}
L442:
	;
	goto L443
L443:
	;
	if v33 == int32(0) {
		goto L450
	} else {
		goto L451
	}
L444:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(134)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v1732
	v2378 = v1633
	goto L21
L445:
	;
	v1706 = v1684
	goto L446
L446:
	;
	v1714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1706)), 0, 1))))
	if v1714&int32(248) != int32(48) {
		v1732 = v1706
		goto L444
	} else {
		goto L448
	}
L447:
	;
	v1732 = l1
	goto L444
L448:
	;
	v1720 = v1706 + int32(1)
	if v1720 != l1 {
		v1706 = v1720
		goto L446
	} else {
		goto L449
	}
L449:
	;
	goto L447
L450:
	;
	if v1687 != 0 {
		goto L454
	} else {
		goto L455
	}
L451:
	;
	if l5&int32(1) != 0 {
		goto L450
	} else {
		goto L452
	}
L452:
	;
	if v1633&int32(-2048) != int32(55296) {
		goto L450
	} else {
		goto L453
	}
L453:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(173)
	v2378 = v1633
	goto L21
L454:
	;
	v1754 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1684)), 0, 1))))
	if v1754 != int32(125) {
		v2301 = v1684
		v2302 = v1633
		v2309 = int32(164)
		goto L26
	} else {
		goto L457
	}
L455:
	;
	goto L456
L456:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(164)
	v2378 = v1633
	goto L21
L457:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v1684 + int32(1)
	v2378 = v1633
	goto L21
L458:
	;
	v1765 = int32(0)
	goto L460
L459:
	;
	v1765 = int32(28)
	goto L460
L460:
	;
	v2395 = v1765
	v2397 = v430
	goto L20
L461:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(102)
	v2378 = int32(99)
	goto L21
L462:
	;
	goto L463
L463:
	;
	v1773 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if base.Ui32((v1773-int32(97))&int32(255)) < base.Ui32(int32(26)) {
		goto L464
	} else {
		goto L465
	}
L464:
	;
	v1782 = v1773 - int32(32)
	goto L466
L465:
	;
	v1782 = v1773
	goto L466
L466:
	;
	if base.Ui32(v1782-int32(127)) < base.Ui32(int32(-95)) {
		v2301 = v151
		v2302 = v1782
		v2309 = int32(168)
		goto L26
	} else {
		goto L467
	}
L467:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v151 + int32(1)
	v2378 = v1782 ^ int32(64)
	goto L21
L468:
	;
	v1794 = int32(120)
	if l1-v151 < int32(2) {
		v2378 = v1794
		goto L21
	} else {
		goto L471
	}
L469:
	;
	goto L470
L470:
	;
	if base.Ui32(v151) < base.Ui32(l1) {
		goto L475
	} else {
		goto L476
	}
L471:
	;
	v1798 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	v1799 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1798)), 16205168, 1))))
	if v1799 == int32(255) {
		v2378 = v1794
		goto L21
	} else {
		goto L472
	}
L472:
	;
	v1802 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 1, 1))))
	v1803 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1802)), 16205168, 1))))
	if v1803 == int32(255) {
		v2395 = v157
		v2397 = v1794
		goto L20
	} else {
		goto L473
	}
L473:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v151 + int32(2)
	v2378 = v1799<<(uint(int32(4))%32) | v1803
	goto L21
L474:
	;
	v1874 = v151 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v1874
	if base.Ui32(l1) <= base.Ui32(v1874) {
		v2378 = v1865
		goto L21
	} else {
		goto L488
	}
L475:
	;
	v1813 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v1813 == int32(123) {
		goto L478
	} else {
		goto L479
	}
L476:
	;
	goto L477
L477:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(178)
	v2378 = int32(120)
	goto L21
L478:
	;
	v1817 = v151 + int32(1)
	if base.Ui32(l1) <= base.Ui32(v1817) {
		v1852 = v1817
		goto L481
	} else {
		goto L482
	}
L479:
	;
	goto L480
L480:
	;
	v1865 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1813)), 16205168, 1))))
	if v1865 != int32(255) {
		goto L474
	} else {
		goto L487
	}
L481:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v1852
	v2100 = v1852
	goto L27
L482:
	;
	v1825 = v1817
	goto L483
L483:
	;
	v1837 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1825)), 0, 1))))
	if base.B2i32(v1837 != int32(32))&base.B2i32(v1837 != int32(9)) != 0 {
		v1852 = v1825
		goto L481
	} else {
		goto L485
	}
L484:
	;
	v1852 = l1
	goto L481
L485:
	;
	v1844 = v1825 + int32(1)
	if v1844 != l1 {
		v1825 = v1844
		goto L483
	} else {
		goto L486
	}
L486:
	;
	goto L484
L487:
	;
	goto L477
L488:
	;
	v1877 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1874)), 0, 1))))
	v1878 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877)), 16205168, 1))))
	if v1878 == int32(255) {
		v2378 = v1865
		goto L21
	} else {
		goto L489
	}
L489:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v151 + int32(2)
	v2378 = v1865<<(uint(int32(4))%32) | v1878
	goto L21
L490:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(115)
	v2395 = v1926
	v2397 = v430
	goto L20
L491:
	;
	goto L492
L492:
	;
	v2395 = v1927 ^ int32(-1)
	v2397 = v430
	goto L20
L493:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v2079
	v2395 = v195
	v2397 = v152
	goto L20
L494:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v2062
	v2079 = v2060
	goto L493
L495:
	;
	v2047 = int32(137)
	if l7 != 0 {
		v2060 = v2047
		v2062 = v203
		goto L494
	} else {
		goto L513
	}
L496:
	;
	v1958 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1941)), 0, 1))))
	if v1958 != int32(85) {
		goto L495
	} else {
		goto L497
	}
L497:
	;
	v1961 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1947)), 2, 1))))
	if v1961 != int32(43) {
		goto L495
	} else {
		goto L498
	}
L498:
	;
	v1965 = v1947 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v1965
	if v33 != 0 {
		v2100 = v1965
		goto L27
	} else {
		goto L499
	}
L499:
	;
	if base.Ui32(l1) <= base.Ui32(v1965) {
		v2000 = v1965
		goto L500
	} else {
		goto L501
	}
L500:
	;
	v2012 = int32(193)
	if base.Ui32(l1) <= base.Ui32(v2000) {
		v2060 = v2012
		v2062 = v2000
		goto L494
	} else {
		goto L506
	}
L501:
	;
	v1974 = v1965
	goto L502
L502:
	;
	v1986 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1974)), 0, 1))))
	v1987 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1986)), 16205168, 1))))
	if v1987 == int32(255) {
		v2000 = v1974
		goto L500
	} else {
		goto L504
	}
L503:
	;
	v2000 = l1
	goto L500
L504:
	;
	v1991 = v1974 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v1991
	if l1 != v1991 {
		v1974 = v1991
		goto L502
	} else {
		goto L505
	}
L505:
	;
	goto L503
L506:
	;
	v2020 = v2000
	goto L508
L507:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v2020
	v2042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2020)), 0, 1))))
	if v2042 != int32(125) {
		v2079 = v2012
		goto L493
	} else {
		goto L512
	}
L508:
	;
	v2032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2020)), 0, 1))))
	if base.B2i32(v2032 != int32(32))&base.B2i32(v2032 != int32(9)) != 0 {
		goto L507
	} else {
		goto L510
	}
L509:
	;
	v2060 = v2012
	v2062 = l1
	goto L494
L510:
	;
	v2039 = v2020 + int32(1)
	if v2039 != l1 {
		v2020 = v2039
		goto L508
	} else {
		goto L511
	}
L511:
	;
	goto L509
L512:
	;
	v2060 = v2012
	v2062 = v2020 + int32(1)
	goto L494
L513:
	;
	if l8 == int32(0) {
		v2060 = v2047
		v2062 = v203
		goto L494
	} else {
		goto L514
	}
L514:
	;
	v2052 = int32(0)
	v2054 = F_read_repeat_counts(m, v21+int32(8), l1, v2052, v2052, l3)
	mBase = m.M
	if v2054 != 0 {
		v2395 = v195
		v2397 = v152
		goto L20
	} else {
		goto L515
	}
L515:
	;
	v2055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v2055 != 0 {
		v2395 = v195
		v2397 = v152
		goto L20
	} else {
		goto L516
	}
L516:
	;
	v2060 = v2047
	v2062 = v203
	goto L494
L517:
	;
	v2113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2100)), 0, 1))))
	if v2113 == int32(125) {
		goto L23
	} else {
		goto L518
	}
L518:
	;
	v2116 = int32(1)
	v2124 = v2100
	v2127 = int32(0)
	goto L520
L519:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v2175
	v2177 = int32(0)
	if base.Ui32(l1) <= base.Ui32(v2175) {
		v2211 = v2177
		v2217 = v2175
		goto L535
	} else {
		goto L536
	}
L520:
	;
	v2136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2124)), 0, 1))))
	v2137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2136)), 16205168, 1))))
	if v2137 == int32(255) {
		goto L522
	} else {
		goto L523
	}
L521:
	;
	v2172 = v2116
	v2174 = v2167
	v2175 = l1
	goto L519
L522:
	;
	v2172 = v2116
	v2174 = v2127
	v2175 = v2124
	goto L519
L523:
	;
	goto L524
L524:
	;
	if v2127 == int32(0) {
		goto L526
	} else {
		goto L527
	}
L525:
	;
	v2169 = v2124 + int32(1)
	if v2169 != l1 {
		v2124 = v2169
		v2127 = v2167
		goto L520
	} else {
		goto L534
	}
L526:
	;
	if v2136 == int32(48) {
		v2167 = int32(0)
		goto L525
	} else {
		goto L529
	}
L527:
	;
	goto L528
L528:
	;
	v2147 = v2127 << (uint(int32(4)) % 32)
	v2148 = v2147 | v2137
	v2149 = int32(0)
	if base.B2i32(v33 != v2149)&base.B2i32(base.Ui32(int32(1114111)) < base.Ui32(v2147)) == v2149 {
		goto L530
	} else {
		goto L531
	}
L529:
	;
	goto L528
L530:
	;
	v2156 = int32(0)
	if base.B2i32(v33 == v2156)&base.B2i32(base.Ui32(int32(255)) < base.Ui32(v2147)) == v2156 {
		v2167 = v2148
		goto L525
	} else {
		goto L533
	}
L531:
	;
	goto L532
L532:
	;
	v2172 = int32(0)
	v2174 = v2148
	v2175 = v2124 + int32(1)
	goto L519
L533:
	;
	goto L532
L534:
	;
	goto L521
L535:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v2217
	if v2172 == int32(0) {
		goto L542
	} else {
		goto L543
	}
L536:
	;
	v2189 = v2175
	goto L538
L537:
	;
	v2211 = int32(1)
	v2217 = v2189
	goto L535
L538:
	;
	v2197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2189)), 0, 1))))
	if base.B2i32(v2197 != int32(32))&base.B2i32(v2197 != int32(9)) != 0 {
		goto L537
	} else {
		goto L540
	}
L539:
	;
	v2211 = v2177
	v2217 = l1
	goto L535
L540:
	;
	v2204 = v2189 + int32(1)
	if v2204 != l1 {
		v2189 = v2204
		goto L538
	} else {
		goto L541
	}
L541:
	;
	goto L539
L542:
	;
	if base.Ui32(l1) <= base.Ui32(v2217) {
		v2264 = v2217
		goto L545
	} else {
		goto L546
	}
L543:
	;
	goto L544
L544:
	;
	if l5&int32(1) != 0 {
		goto L551
	} else {
		goto L552
	}
L545:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(134)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v2264
	v2378 = v2174
	goto L21
L546:
	;
	v2239 = v2217
	goto L547
L547:
	;
	v2247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2239)), 0, 1))))
	v2248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2247)), 16205168, 1))))
	if v2248 == int32(255) {
		v2264 = v2239
		goto L545
	} else {
		goto L549
	}
L548:
	;
	v2264 = l1
	goto L545
L549:
	;
	v2252 = v2239 + int32(1)
	if v2252 != l1 {
		v2239 = v2252
		goto L547
	} else {
		goto L550
	}
L550:
	;
	goto L548
L551:
	;
	if v2211 == int32(0) {
		goto L24
	} else {
		goto L555
	}
L552:
	;
	if v33 == int32(0) {
		goto L551
	} else {
		goto L553
	}
L553:
	;
	if v2174&int32(-2048) != int32(55296) {
		goto L551
	} else {
		goto L554
	}
L554:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(173)
	v2378 = v2174
	goto L21
L555:
	;
	v2287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2217)), 0, 1))))
	if v2287 == int32(125) {
		goto L25
	} else {
		goto L556
	}
L556:
	;
	v2301 = v2217
	v2302 = v2174
	v2309 = int32(167)
	goto L26
L557:
	;
	if base.Ui32(l1) <= base.Ui32(v2312) {
		v2350 = v2312
		goto L558
	} else {
		goto L559
	}
L558:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v2350
	v2378 = v2302
	goto L21
L559:
	;
	v2326 = v2312
	goto L560
L560:
	;
	v2335 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2326)), 0, 1))))
	if int32(-65) < v2335 {
		v2350 = v2326
		goto L558
	} else {
		goto L562
	}
L561:
	;
	v2350 = l1
	goto L558
L562:
	;
	v2339 = v2326 + int32(1)
	if v2339 != l1 {
		v2326 = v2339
		goto L560
	} else {
		goto L563
	}
L563:
	;
	goto L561
}
func F__pcre2_compile_find_named_group8(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 120, 2))))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+l1-int32(1))), 0, 1))))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 128, 4)))
	v23 = v17
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(8))), 0, 2))))
	if l1 != v28 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v71 = v23 + int32(12)
	if base.Ui32(v71) < base.Ui32(v17+v6*int32(12)) {
		v23 = v71
		goto L4
	} else {
		goto L23
	}
L7:
	;
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(10))), 0, 2))))
	if v7&int32(127)|v13<<(uint(int32(7))%32) != v32&int32(32767) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if l1 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v68 != 0 {
		goto L6
	} else {
		goto L22
	}
L10:
	;
	v39 = l0
	v40 = v36
	v41 = l1
	goto L13
L11:
	;
	goto L12
L12:
	;
	v68 = int32(0)
	goto L9
L13:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if v44 != v45 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	if base.Ui32(v45) < base.Ui32(v44) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v51 = int32(1)
	v56 = v41 - v51
	if v56 != 0 {
		v39 = v39 + v51
		v40 = v40 + v51
		v41 = v56
		goto L13
	} else {
		goto L21
	}
L18:
	;
	v50 = int32(1)
	goto L20
L19:
	;
	v50 = int32(-1)
	goto L20
L20:
	;
	v68 = v50
	goto L9
L21:
	;
	goto L14
L22:
	;
	return v23
L23:
	;
	goto L5
}
func F__pcre2_eclass_8(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v128 int32
	_ = v128
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v293 int32
	_ = v293
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v525 int32
	_ = v525
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v565 int32
	_ = v565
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
	var v582 int32
	_ = v582
	var v597 int32
	_ = v597
	var v603 int32
	_ = v603
	var v626 int32
	_ = v626
	var v630 int32
	_ = v630
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v653 int32
	_ = v653
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v666 int32
	_ = v666
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v693 int32
	_ = v693
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v731 int32
	_ = v731
	var v747 int32
	_ = v747
	var v753 int32
	_ = v753
	var v758 int32
	_ = v758
	var v763 int32
	_ = v763
	var v766 int32
	_ = v766
	var v770 int32
	_ = v770
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v860 int32
	_ = v860
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v899 int32
	_ = v899
	var v901 int32
	_ = v901
	var v905 int32
	_ = v905
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v914 int32
	_ = v914
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v927 int32
	_ = v927
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v939 int32
	_ = v939
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v959 int32
	_ = v959
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v1000 int32
	_ = v1000
	var v1004 int32
	_ = v1004
	var v1009 int32
	_ = v1009
	var v1013 int32
	_ = v1013
	var v1026 int32
	_ = v1026
	var v1076 int32
	_ = v1076
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1099 int32
	_ = v1099
	v6 = int32(1)
	v7 = l1 + v6
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v8&v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(l0) <= base.Ui32(int32(255)) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v25 = v7
	goto L3
L3:
	;
	if base.Ui32(v25) < base.Ui32(l2) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(base.Ui32(l0)>>(uint(int32(3))%32)))), 0, 1))))
	return int32(base.Ui32(v16)>>(uint(l0&int32(7))%32)) & int32(1)
L5:
	;
	goto L6
L6:
	;
	v25 = l1 + int32(33)
	goto L3
L7:
	;
	v29 = int32(0)
	v32 = v25
	goto L11
L8:
	;
	v1099 = int32(0)
	goto L9
L9:
	;
	return v1099
L10:
	;
	v1099 = int32(0)
	goto L9
L11:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	switch v33 - int32(1) {
	case 0:
		goto L18
	case 1:
		goto L17
	case 2:
		goto L16
	case 3:
		goto L15
	case 4:
		goto L14
	default:
		goto L10
	}
L12:
	;
	return v1086 & int32(1)
L13:
	;
	if base.Ui32(v1087) < base.Ui32(l2) {
		v29 = v1086
		v32 = v1087
		goto L11
	} else {
		goto L207
	}
L14:
	;
	v88 = v32 + int32(4)
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(3))), 0, 1))))
	if v89&int32(2) != 0 {
		goto L20
	} else {
		goto L21
	}
L15:
	;
	v57 = int32(1)
	v1086 = v29 ^ v57
	v1087 = v32 + v57
	goto L13
L16:
	;
	v50 = int32(1)
	v1086 = v29&v50 ^ int32(base.Ui32(v29)>>(uint(v50)%32))
	v1087 = v32 + v50
	goto L13
L17:
	;
	v43 = int32(1)
	v1086 = v29&v43 | int32(base.Ui32(v29)>>(uint(v43)%32))
	v1087 = v32 + v43
	goto L13
L18:
	;
	v38 = int32(1)
	v1086 = (v29 | int32(-2)) & int32(base.Ui32(v29)>>(uint(v38)%32))
	v1087 = v32 + v38
	goto L13
L19:
	;
	v1080 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2, 1))))
	v1081 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))))
	v1086 = v1076 | v29<<(uint(int32(1))%32)
	v1087 = v1080 + (v32 + v1081<<(uint(int32(8))%32))
	goto L13
L20:
	;
	if base.Ui32(l0) <= base.Ui32(int32(255)) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v105 = v88
	goto L22
L22:
	;
	v108 = int32(1)
	v109 = (v89 ^ int32(-1)) & v108
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if base.Ui32((v110-int32(3))&int32(255)) <= base.Ui32(v108) {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(base.Ui32(l0)>>(uint(int32(3))%32)))), 0, 1))))
	v1076 = int32(base.Ui32(v97)>>(uint(l0&int32(7))%32)) & int32(1)
	goto L19
L24:
	;
	goto L25
L25:
	;
	v105 = v32 + int32(36)
	goto L22
L26:
	;
	v1076 = v1026
	goto L19
L27:
	;
	v119 = int32(-6)
	v128 = int32(-10)
	v146 = base.B2i32(base.Ui32(l0-int32(8298)) < base.Ui32(int32(-4)))
	v151 = base.I32_div_s(l0, int32(128))
	v152 = int32(1)
	v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151<<(uint(v152)%32)+int32(16106256))), 0, 2))))
	v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156<<(uint(int32(8))%32)+int32(16123664)+(l0-v151<<(uint(int32(7))%32))<<(uint(v152)%32))), 0, 2))))
	v171 = v167*int32(12) + int32(16087488)
	v177 = l0 - int32(9)
	v205 = v110
	v207 = v105
	goto L30
L28:
	;
	v453 = v110
	v455 = v105
	goto L29
L29:
	;
	if base.Ui32(v453&int32(255)) <= base.Ui32(int32(15)) {
		goto L114
	} else {
		goto L115
	}
L30:
	;
	v234 = base.B2i32(v205&int32(255) == int32(3))
	v235 = int32(0)
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(1))), 0, 1))))
	switch v238 {
	case 0:
		goto L48
	case 1:
		goto L47
	case 2:
		goto L46
	case 3:
		goto L45
	case 4:
		goto L44
	case 5:
		goto L43
	case 6, 7:
		goto L42
	case 8:
		goto L41
	default:
		v1026 = v235
		goto L26
	case 10:
		goto L40
	case 11:
		goto L39
	case 12:
		goto L38
	case 14:
		goto L37
	case 15:
		goto L36
	case 16:
		goto L35
	case 17:
		goto L34
	}
L31:
	;
	v453 = v445
	v455 = v444
	goto L29
L32:
	;
	v443 = int32(3)
	v444 = v207 + v443
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 1))))
	if base.Ui32((v445-v443)&int32(255)) < base.Ui32(int32(2)) {
		v205 = v445
		v207 = v444
		goto L30
	} else {
		goto L113
	}
L33:
	;
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 1, 1))))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432<<(uint(int32(2))%32))), 16075744, 4)))
	if v234^base.B2i32(v435 != int32(6)) == int32(0) {
		goto L32
	} else {
		goto L112
	}
L34:
	;
	if v234^base.B2i32(base.Ui32(l0-int32(65319)) < base.Ui32(v119))&base.B2i32(base.Ui32(l0-int32(65351)) < base.Ui32(v119))&(base.B2i32(base.Ui32(l0-int32(58)) < base.Ui32(v128))&base.B2i32(base.Ui32(l0&int32(-33)-int32(71)) < base.Ui32(v119))&base.B2i32(base.Ui32(l0-int32(65306)) < base.Ui32(v128))) == int32(0) {
		goto L32
	} else {
		goto L111
	}
L35:
	;
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 1, 1))))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416<<(uint(int32(2))%32))), 16075744, 4)))
	if base.B2i32(v419 != int32(4))&(base.B2i32(base.Ui32(int32(127)) < base.Ui32(l0))|base.B2i32(v419 != int32(5)))^v234 == int32(0) {
		goto L32
	} else {
		goto L110
	}
L36:
	;
	v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 1, 1))))
	if base.Ui32(int32(253)) < base.Ui32((v400-int32(29))&int32(255)) {
		v414 = int32(0)
		goto L106
	} else {
		goto L107
	}
L37:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 1, 1))))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384<<(uint(int32(2))%32))), 16075744, 4)))
	switch v387 {
	case 0:
		goto L101
	default:
		goto L100
	case 6:
		v397 = v235
		goto L99
	}
L38:
	;
	v364 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 10, 2))))
	v367 = int32(2)
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+v367)), 0, 1))))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364&int32(4095)<<(uint(v367)%32)+int32(16085952)+int32(base.Ui32(v373)>>(uint(int32(3))%32))&int32(28))), 0, 4)))
	if (v234^int32(base.Ui32(v379)>>(uint(v373)%32)))&int32(1) != 0 {
		goto L32
	} else {
		goto L98
	}
L39:
	;
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(2))), 0, 1))))
	v357 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 2))))
	if v234^base.B2i32(v356 != int32(base.Ui32(v357)>>(uint(int32(11))%32))) == int32(0) {
		goto L32
	} else {
		goto L97
	}
L40:
	;
	if base.B2i32(base.Ui32(int32(159)) < base.Ui32(l0)) == int32(0) {
		goto L88
	} else {
		goto L89
	}
L41:
	;
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 1, 1))))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325<<(uint(int32(2))%32))), 16075744, 4)))
	if v328 == int32(1) {
		goto L82
	} else {
		goto L83
	}
L42:
	;
	if base.B2i32(int32(6157) < l0) == int32(0) {
		goto L67
	} else {
		goto L68
	}
L43:
	;
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 1, 1))))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300<<(uint(int32(2))%32))), 16075744, 4)))
	if v303 != int32(1) {
		goto L61
	} else {
		goto L62
	}
L44:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(2))), 0, 1))))
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
	if v278 != v279 {
		goto L56
	} else {
		goto L57
	}
L45:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(2))), 0, 1))))
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
	if v234^base.B2i32(v270 != v271) == int32(0) {
		goto L32
	} else {
		goto L55
	}
L46:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(2))), 0, 1))))
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 1, 1))))
	if v234^base.B2i32(v262 != v263) == int32(0) {
		goto L32
	} else {
		goto L54
	}
L47:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 1, 1))))
	v250 = int32(2)
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249<<(uint(v250)%32))), 16075744, 4)))
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+v250)), 0, 1))))
	if v234^base.B2i32(v252 != v255) == int32(0) {
		goto L32
	} else {
		goto L53
	}
L48:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 1, 1))))
	switch v239 - int32(5) {
	case 0, 4:
		goto L49
	default:
		goto L50
	}
L49:
	;
	if v234 == int32(0) {
		goto L32
	} else {
		goto L52
	}
L50:
	;
	if v234^base.B2i32(v239 != int32(8)) == int32(0) {
		goto L32
	} else {
		goto L51
	}
L51:
	;
	v1076 = v109
	goto L19
L52:
	;
	v1076 = v109
	goto L19
L53:
	;
	v1076 = v109
	goto L19
L54:
	;
	v1076 = v109
	goto L19
L55:
	;
	v1076 = v109
	goto L19
L56:
	;
	v281 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 2))))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281&int32(1023)<<(uint(int32(2))%32)+int32(16084048)+int32(base.Ui32(v278)>>(uint(int32(3))%32))&int32(28))), 0, 4)))
	if (v234^int32(base.Ui32(v293)>>(uint(v278)%32)))&int32(1) != 0 {
		goto L32
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	if v234 == int32(0) {
		goto L32
	} else {
		goto L60
	}
L59:
	;
	v1076 = v109
	goto L19
L60:
	;
	v1076 = v109
	goto L19
L61:
	;
	if v234^base.B2i32(v303 != int32(3)) == int32(0) {
		goto L32
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	if v234 == int32(0) {
		goto L32
	} else {
		goto L65
	}
L64:
	;
	v1076 = v109
	goto L19
L65:
	;
	v1076 = v109
	goto L19
L66:
	;
	if v234 == int32(0) {
		goto L32
	} else {
		goto L81
	}
L67:
	;
	if base.B2i32(int32(132) < l0) == int32(0) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L69
L69:
	;
	switch l0 + int32(-8192) {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		goto L66
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto L33
	default:
		goto L78
	}
L70:
	;
	if base.Ui32(int32(23)) < base.Ui32(v177) {
		goto L33
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	if l0 == int32(133) {
		goto L66
	} else {
		goto L75
	}
L73:
	;
	if int32(1)<<(uint(v177)%32)&int32(8388639) != 0 {
		goto L66
	} else {
		goto L74
	}
L74:
	;
	goto L33
L75:
	;
	if l0 == int32(160) {
		goto L66
	} else {
		goto L76
	}
L76:
	;
	if base.B2i32(l0 == int32(5760)) == int32(0) {
		goto L33
	} else {
		goto L77
	}
L77:
	;
	goto L66
L78:
	;
	if l0 == int32(12288) {
		goto L66
	} else {
		goto L79
	}
L79:
	;
	if l0 != int32(6158) {
		goto L33
	} else {
		goto L80
	}
L80:
	;
	goto L66
L81:
	;
	v1076 = v109
	goto L19
L82:
	;
	if v234 == int32(0) {
		goto L32
	} else {
		goto L87
	}
L83:
	;
	if v325 == int32(12) {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	if v328 == int32(3) {
		goto L82
	} else {
		goto L85
	}
L85:
	;
	if v234^base.B2i32(v325 != int32(16)) == int32(0) {
		goto L32
	} else {
		goto L86
	}
L86:
	;
	v1076 = v109
	goto L19
L87:
	;
	v1076 = v109
	goto L19
L88:
	;
	if l0 == int32(36) {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	goto L90
L90:
	;
	if v234^base.B2i32(l0&int32(-2048) == int32(55296)) == int32(0) {
		goto L32
	} else {
		goto L96
	}
L91:
	;
	if v234 == int32(0) {
		goto L32
	} else {
		goto L95
	}
L92:
	;
	if l0 == int32(64) {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	if v234^base.B2i32(l0 != int32(96)) == int32(0) {
		goto L32
	} else {
		goto L94
	}
L94:
	;
	v1076 = v109
	goto L19
L95:
	;
	v1076 = v109
	goto L19
L96:
	;
	v1076 = v109
	goto L19
L97:
	;
	v1076 = v109
	goto L19
L98:
	;
	v1076 = v109
	goto L19
L99:
	;
	if v234 != v397 {
		goto L32
	} else {
		goto L105
	}
L100:
	;
	v397 = int32(1)
	goto L99
L101:
	;
	if v384&int32(255) != int32(1) {
		v397 = v235
		goto L99
	} else {
		goto L102
	}
L102:
	;
	if l0 == int32(1564) {
		v397 = v235
		goto L99
	} else {
		goto L103
	}
L103:
	;
	if l0 == int32(6158) {
		v397 = v235
		goto L99
	} else {
		goto L104
	}
L104:
	;
	v397 = v146
	goto L99
L105:
	;
	v1076 = v109
	goto L19
L106:
	;
	if v414 != v234 {
		goto L32
	} else {
		goto L109
	}
L107:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400<<(uint(int32(2))%32))), 16075744, 4)))
	if v410 != 0 {
		v414 = int32(1)
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v414 = base.B2i32(v400 == int32(1)) & (v146 & base.B2i32(l0 != int32(1564)))
	goto L106
L109:
	;
	v1076 = v109
	goto L19
L110:
	;
	v1076 = v109
	goto L19
L111:
	;
	v1076 = v109
	goto L19
L112:
	;
	v1076 = v109
	goto L19
L113:
	;
	goto L31
L114:
	;
	if v453&int32(255) != 0 {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	goto L116
L116:
	;
	v800 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 3, 1))))
	v803 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 2, 1))))
	v807 = l3 - (v800<<(uint(int32(1))%32) | v803<<(uint(int32(9))%32))
	v808 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 1, 1))))
	if base.Ui32(int32(32768)) <= base.Ui32(l0) {
		goto L165
	} else {
		goto L166
	}
L117:
	;
	v486 = v453
	v488 = v455
	goto L120
L118:
	;
	goto L119
L119:
	;
	v1076 = v89 & int32(1)
	goto L19
L120:
	;
	v513 = v488 + int32(2)
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 1, 1))))
	if base.Ui32(v514) < base.Ui32(int32(192)) {
		v626 = v514
		v630 = v513
		goto L122
	} else {
		goto L123
	}
L121:
	;
	goto L119
L122:
	;
	if v486&int32(255) == int32(1) {
		goto L137
	} else {
		goto L138
	}
L123:
	;
	if v514&int32(32) == int32(0) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 2, 1))))
	v626 = v514<<(uint(int32(6))%32)&int32(1984) | v525&int32(63)
	v630 = v488 + int32(3)
	goto L122
L125:
	;
	goto L126
L126:
	;
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))))
	v533 = v531 & int32(63)
	if v514&int32(16) == int32(0) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 3, 1))))
	v626 = v538&int32(63) | (v514<<(uint(int32(12))%32)&int32(61440) | v533<<(uint(int32(6))%32))
	v630 = v488 + int32(4)
	goto L122
L128:
	;
	goto L129
L129:
	;
	if v514&int32(8) == int32(0) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 4, 1))))
	v556 = int32(63)
	v565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 3, 1))))
	v626 = v555&v556 | (v514<<(uint(int32(18))%32)&int32(1835008) | v533<<(uint(int32(12))%32) | v565&v556<<(uint(int32(6))%32))
	v630 = v488 + int32(5)
	goto L122
L131:
	;
	goto L132
L132:
	;
	v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 5, 1))))
	v575 = int32(63)
	v576 = v574 & v575
	v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 4, 1))))
	v579 = v577 & v575
	v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 3, 1))))
	v582 = v580 & v575
	if v514&int32(4) == int32(0) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v597 = int32(6)
	v626 = v514<<(uint(int32(24))%32)&int32(50331648) | v533<<(uint(int32(18))%32) | v582<<(uint(int32(12))%32) | v579<<(uint(v597)%32) | v576
	v630 = v488 + v597
	goto L122
L134:
	;
	goto L135
L135:
	;
	v603 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 6, 1))))
	v626 = v603&int32(63) | (v514<<(uint(int32(30))%32)&int32(1073741824) | v533<<(uint(int32(24))%32) | v582<<(uint(int32(18))%32) | v579<<(uint(int32(12))%32) | v576<<(uint(int32(6))%32))
	v630 = v488 + int32(7)
	goto L122
L136:
	;
	v770 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 0, 1))))
	if v770 != 0 {
		v486 = v770
		v488 = v766
		goto L120
	} else {
		goto L162
	}
L137:
	;
	if base.Ui32(v626) < base.Ui32(l0) {
		v766 = v630
		goto L136
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v641 = v630 + int32(1)
	v642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 1))))
	if base.Ui32(v642) < base.Ui32(int32(192)) {
		v753 = v642
		v758 = v641
		goto L144
	} else {
		goto L145
	}
L140:
	;
	if l0 == v626 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v639 = v109
	goto L143
L142:
	;
	v639 = v89 & int32(1)
	goto L143
L143:
	;
	v1076 = v639
	goto L19
L144:
	;
	if base.Ui32(v753) < base.Ui32(l0) {
		v766 = v758
		goto L136
	} else {
		goto L158
	}
L145:
	;
	if v642&int32(32) == int32(0) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 1, 1))))
	v753 = v642<<(uint(int32(6))%32)&int32(1984) | v653&int32(63)
	v758 = v630 + int32(2)
	goto L144
L147:
	;
	goto L148
L148:
	;
	v659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 1))))
	v661 = v659 & int32(63)
	if v642&int32(16) == int32(0) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v666 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 2, 1))))
	v753 = v666&int32(63) | (v642<<(uint(int32(12))%32)&int32(61440) | v661<<(uint(int32(6))%32))
	v758 = v630 + int32(3)
	goto L144
L150:
	;
	goto L151
L151:
	;
	if v642&int32(8) == int32(0) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v683 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 3, 1))))
	v684 = int32(63)
	v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 2, 1))))
	v753 = v683&v684 | (v642<<(uint(int32(18))%32)&int32(1835008) | v661<<(uint(int32(12))%32) | v693&v684<<(uint(int32(6))%32))
	v758 = v630 + int32(4)
	goto L144
L153:
	;
	goto L154
L154:
	;
	v702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 4, 1))))
	v703 = int32(63)
	v704 = v702 & v703
	v705 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 3, 1))))
	v707 = v705 & v703
	v708 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 2, 1))))
	v710 = v708 & v703
	if v642&int32(4) == int32(0) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v753 = v642<<(uint(int32(24))%32)&int32(50331648) | v661<<(uint(int32(18))%32) | v710<<(uint(int32(12))%32) | v707<<(uint(int32(6))%32) | v704
	v758 = v630 + int32(5)
	goto L144
L156:
	;
	goto L157
L157:
	;
	v731 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 5, 1))))
	v747 = int32(6)
	v753 = v731&int32(63) | (v642<<(uint(int32(30))%32)&int32(1073741824) | v661<<(uint(int32(24))%32) | v710<<(uint(int32(18))%32) | v707<<(uint(int32(12))%32) | v704<<(uint(v747)%32))
	v758 = v630 + v747
	goto L144
L158:
	;
	if base.Ui32(l0) < base.Ui32(v626) {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v763 = v89 & int32(1)
	goto L161
L160:
	;
	v763 = v109
	goto L161
L161:
	;
	v1076 = v763
	goto L19
L162:
	;
	goto L121
L163:
	;
	v923 = int32(3)
	v924 = v821 & v923
	if v924 != v923 {
		goto L187
	} else {
		goto L188
	}
L164:
	;
	if v839 != 0 {
		goto L174
	} else {
		goto L175
	}
L165:
	;
	v811 = int32(3)
	v812 = v808 & v811
	if v812 != v811 {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	v829 = v808
	v830 = v807
	goto L167
L167:
	;
	v832 = int32(3)
	v833 = v829 & v832
	if v833 != v832 {
		v839 = v833
		v840 = v830
		goto L164
	} else {
		goto L172
	}
L168:
	;
	v818 = v812
	v819 = v807
	goto L170
L169:
	;
	v815 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 0, 2))))
	v818 = v815
	v819 = v807 + int32(2)
	goto L170
L170:
	;
	v821 = int32(base.Ui32(v808) >> (uint(int32(3)) % 32))
	v824 = v819 + v818<<(uint(int32(1))%32)
	if base.Ui32(int32(65535)) < base.Ui32(l0) {
		goto L163
	} else {
		goto L171
	}
L171:
	;
	v829 = v821
	v830 = v824
	goto L167
L172:
	;
	v836 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 0, 2))))
	v839 = v836
	v840 = v830 + int32(2)
	goto L164
L173:
	;
	v860 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+v839<<(uint(int32(1))%32)-int32(2))), 0, 2))))
	if base.Ui32(v860) <= base.Ui32(v846) {
		goto L178
	} else {
		goto L179
	}
L174:
	;
	v841 = int32(1)
	v846 = l0<<(uint(v841)%32)&int32(65534) | v841
	v847 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 2))))
	if base.Ui32(v847) <= base.Ui32(v846) {
		goto L173
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	v1076 = base.B2i32(int32(base.Ui32(v829)>>(uint(int32(2))%32))&int32(1) == v109)
	goto L19
L177:
	;
	goto L176
L178:
	;
	v1076 = base.B2i32(v109 == base.B2i32(v860&int32(1) == int32(0))|base.B2i32(v860 == v846))
	goto L19
L179:
	;
	goto L180
L180:
	;
	v877 = int32(0)
	v879 = v839 - int32(2)
	goto L181
L181:
	;
	v899 = v877 + v879
	v901 = int32(base.Ui32(v899) >> (uint(int32(1)) % 32))
	v905 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+v899&int32(-2))), 0, 2))))
	if base.Ui32(v846) < base.Ui32(v905) {
		goto L183
	} else {
		goto L184
	}
L182:
	;
	v1076 = base.B2i32(v109 == base.B2i32(v905&int32(1) == int32(0))|base.B2i32(v905 == v846))
	goto L19
L183:
	;
	v879 = v901 - int32(1)
	goto L181
L184:
	;
	goto L185
L185:
	;
	v909 = int32(1)
	v910 = v901 + v909
	v914 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+v910<<(uint(v909)%32))), 0, 2))))
	if base.Ui32(v914) <= base.Ui32(v846) {
		v877 = v910
		goto L181
	} else {
		goto L186
	}
L186:
	;
	goto L182
L187:
	;
	v930 = v924
	v931 = v824
	goto L189
L188:
	;
	v927 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 0, 2))))
	v930 = v927
	v931 = v824 + int32(2)
	goto L189
L189:
	;
	v934 = v931 + v930<<(uint(int32(1))%32)
	v936 = int32(base.Ui32(v808) >> (uint(int32(6)) % 32))
	if v936 != int32(3) {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v942 = v936
	v943 = v934
	goto L192
L191:
	;
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934)), 0, 4)))
	v942 = v939
	v943 = v934 + int32(4)
	goto L192
L192:
	;
	if v942 != 0 {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943+v942<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	if base.Ui32(v959) <= base.Ui32(v947) {
		goto L198
	} else {
		goto L199
	}
L194:
	;
	v944 = int32(1)
	v947 = l0<<(uint(v944)%32) | v944
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 0, 4)))
	if base.Ui32(v948) <= base.Ui32(v947) {
		goto L193
	} else {
		goto L197
	}
L195:
	;
	goto L196
L196:
	;
	v1076 = base.B2i32(v109 == v453&int32(1))
	goto L19
L197:
	;
	goto L196
L198:
	;
	v1076 = base.B2i32(v109 == base.B2i32(v959&int32(1) == int32(0))|base.B2i32(v947 == v959))
	goto L19
L199:
	;
	goto L200
L200:
	;
	v975 = int32(0)
	v976 = v942 - int32(2)
	goto L201
L201:
	;
	v1000 = int32(base.Ui32(v975+v976) >> (uint(int32(1)) % 32))
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943+v1000<<(uint(int32(2))%32))), 0, 4)))
	if base.Ui32(v947) < base.Ui32(v1004) {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	v1026 = base.B2i32(v109 == base.B2i32(v1004&int32(1) == int32(0))|base.B2i32(v947 == v1004))
	goto L26
L203:
	;
	v976 = v1000 - int32(1)
	goto L201
L204:
	;
	goto L205
L205:
	;
	v1009 = v1000 + int32(1)
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943+v1009<<(uint(int32(2))%32))), 0, 4)))
	if base.Ui32(v1013) <= base.Ui32(v947) {
		v975 = v1009
		goto L201
	} else {
		goto L206
	}
L206:
	;
	goto L202
L207:
	;
	goto L12
}
func F__pcre2_strncmp_8(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = l0
	v7 = l1
	v8 = l2
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
	if v11 != v12 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	if base.Ui32(v12) < base.Ui32(v11) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v19 = int32(1)
	v24 = v8 - v19
	if v24 != 0 {
		v6 = v6 + v19
		v7 = v7 + v19
		v8 = v24
		goto L4
	} else {
		goto L12
	}
L9:
	;
	v17 = int32(1)
	goto L11
L10:
	;
	v17 = int32(-1)
	goto L11
L11:
	;
	return v17
L12:
	;
	goto L5
}
