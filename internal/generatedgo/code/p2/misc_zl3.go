package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL30binlog_create_tmp_format_checkP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v6 int64
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	v4 = int64(0)
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	v8 = base.B2i32(v6 == v4)
	if v8 != base.B2i32(v6&int64(2) == v4) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v16 = F__Z20throw_bounds_warningP3THDPKcS2_(m, l1, v14, int32(8788737))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v20 | int64(2)
			return v8
		}
	} else {
		return v8
	}
}
func F__ZL30innobase_rollback_to_savepointP3THDPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	v5 = int32(153)
	v6 = F__ZL16check_trx_existsP3THD(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v11 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v6, int32(112), 4)))))
		if v11 != int32(2) {
			v66 = v5
			return v66
		} else {
			v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1512, 8)))
			if base.Ui64(v15) < base.Ui64(v14) {
				v66 = v5
				return v66
			} else {
				v17 = F__ZN5trx_t8rollbackEPKy(m, v6, l1)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1512, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1520, 8))) = v19
					v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1432, 1))))
					v22 = int32(96)
					if v21&v22 == v22 {
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1752, 4)))
						v28 = v6 + int32(1756)
						if v26 == v28 {
						} else {
							v32 = v26
							for {
								v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 8))) = v34 & int64(9223372036854775807)
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
								if v38 != 0 {
									v39 = v38
									for {
										v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
										if v43 != 0 {
											v39 = v43
											continue
										} else {
											break
										}
										break
									}
									v53 = v39
								} else {
									v46 = v32
									for {
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
										if v46 != v49 {
											v46 = v48
											continue
										} else {
											break
										}
										break
									}
									v53 = v48
								}
								if v28 != v53 {
									v32 = v53
									continue
								} else {
									break
								}
								break
							}
						}
					}
					v60 = int32(0)
					v62 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v17, v60, v60)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int32(0)
					} else {
						v66 = v62
						return v66
					}
				}
			}
		}
	}
}
func F__ZL30innodb_buffer_pool_size_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v131 int64
	_ = v131
	var v133 int64
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v429 int32
	_ = v429
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v503 int32
	_ = v503
	var v541 int32
	_ = v541
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v603 int64
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v635 int64
	_ = v635
	var v638 int32
	_ = v638
	var v639 int64
	_ = v639
	var v641 int64
	_ = v641
	var v650 int32
	_ = v650
	var v656 int32
	_ = v656
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v669 int64
	_ = v669
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v686 int32
	_ = v686
	var v720 int32
	_ = v720
	var v724 int32
	_ = v724
	var v728 int32
	_ = v728
	var v761 int32
	_ = v761
	var v764 int32
	_ = v764
	var v768 int32
	_ = v768
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v840 int32
	_ = v840
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v858 int32
	_ = v858
	var v872 int32
	_ = v872
	var v890 int32
	_ = v890
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v904 int32
	_ = v904
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v929 int32
	_ = v929
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v937 int32
	_ = v937
	var v941 int32
	_ = v941
	var v1018 int32
	_ = v1018
	var v1054 int32
	_ = v1054
	var v1058 int32
	_ = v1058
	var v1066 int32
	_ = v1066
	var v1094 int32
	_ = v1094
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1106 int32
	_ = v1106
	var v1110 int32
	_ = v1110
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1117 int32
	_ = v1117
	var v1124 int32
	_ = v1124
	var v1129 int32
	_ = v1129
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1135 int32
	_ = v1135
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1151 int32
	_ = v1151
	var v1153 int32
	_ = v1153
	var v1157 int32
	_ = v1157
	var v1169 int32
	_ = v1169
	var v1182 int32
	_ = v1182
	var v1193 int32
	_ = v1193
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1203 int32
	_ = v1203
	var v1209 int32
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1213 int32
	_ = v1213
	var v1215 int32
	_ = v1215
	var v1216 int64
	_ = v1216
	var v1225 int32
	_ = v1225
	var v1226 int32
	_ = v1226
	var v1227 int32
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1232 int32
	_ = v1232
	var v1237 int32
	_ = v1237
	var v1239 int32
	_ = v1239
	var v1243 int32
	_ = v1243
	var v1248 int32
	_ = v1248
	var v1250 int32
	_ = v1250
	var v1255 int32
	_ = v1255
	var v1285 int32
	_ = v1285
	var v1288 int32
	_ = v1288
	var v1290 int32
	_ = v1290
	var v1295 int32
	_ = v1295
	var v1301 int32
	_ = v1301
	var v1334 int32
	_ = v1334
	var v1373 int32
	_ = v1373
	var v1376 int32
	_ = v1376
	var v1378 int32
	_ = v1378
	var v1383 int32
	_ = v1383
	var v1420 int32
	_ = v1420
	var v1422 int64
	_ = v1422
	var v1429 int32
	_ = v1429
	var v1431 int32
	_ = v1431
	var v1433 int64
	_ = v1433
	var v1441 int32
	_ = v1441
	var v1443 int32
	_ = v1443
	var v1444 int32
	_ = v1444
	var v1447 int32
	_ = v1447
	var v1453 int32
	_ = v1453
	var v1455 int32
	_ = v1455
	var v1457 int32
	_ = v1457
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1462 int32
	_ = v1462
	var v1465 int32
	_ = v1465
	var v1468 int32
	_ = v1468
	var v1470 int32
	_ = v1470
	var v1473 int32
	_ = v1473
	var v1482 int32
	_ = v1482
	var v1487 int32
	_ = v1487
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1514 int32
	_ = v1514
	var v1526 int32
	_ = v1526
	var v1550 int32
	_ = v1550
	var v1552 int32
	_ = v1552
	var v1554 int32
	_ = v1554
	var v1556 int32
	_ = v1556
	var v1557 int32
	_ = v1557
	var v1559 int32
	_ = v1559
	var v1562 int32
	_ = v1562
	var v1564 int32
	_ = v1564
	var v1571 int32
	_ = v1571
	var v1577 int32
	_ = v1577
	var v1591 int32
	_ = v1591
	var v1602 int32
	_ = v1602
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1608 int32
	_ = v1608
	var v1610 int32
	_ = v1610
	var v1615 int32
	_ = v1615
	var v1616 int32
	_ = v1616
	var v1617 int32
	_ = v1617
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1624 int32
	_ = v1624
	var v1629 int32
	_ = v1629
	var v1630 int32
	_ = v1630
	var v1635 int32
	_ = v1635
	var v1636 int32
	_ = v1636
	var v1683 int32
	_ = v1683
	var v1703 int32
	_ = v1703
	var v1714 int32
	_ = v1714
	var v1720 int32
	_ = v1720
	var v1721 int64
	_ = v1721
	var v1730 int32
	_ = v1730
	var __phi1730 int32
	_ = __phi1730
	var v1735 int32
	_ = v1735
	var __phi1735 int32
	_ = __phi1735
	var v1760 int32
	_ = v1760
	var v1766 int32
	_ = v1766
	var v1769 int32
	_ = v1769
	var v1770 int32
	_ = v1770
	var v1773 int32
	_ = v1773
	var v1776 int32
	_ = v1776
	var v1783 int32
	_ = v1783
	var v1785 int32
	_ = v1785
	var v1786 int32
	_ = v1786
	var v1787 int32
	_ = v1787
	var v1790 int32
	_ = v1790
	var v1793 int32
	_ = v1793
	var v1794 int32
	_ = v1794
	var v1798 int32
	_ = v1798
	var v1802 int32
	_ = v1802
	var v1807 int32
	_ = v1807
	var v1814 int32
	_ = v1814
	var v1854 int32
	_ = v1854
	var v1857 int32
	_ = v1857
	var v1861 int32
	_ = v1861
	var v1863 int32
	_ = v1863
	var v1864 int32
	_ = v1864
	var v1868 int32
	_ = v1868
	var v1869 int32
	_ = v1869
	var v1870 int32
	_ = v1870
	var v1875 int32
	_ = v1875
	var v1906 int32
	_ = v1906
	var v1910 int32
	_ = v1910
	var v1913 int32
	_ = v1913
	var v1914 int32
	_ = v1914
	var v1917 int32
	_ = v1917
	var v1918 int32
	_ = v1918
	var v1919 int32
	_ = v1919
	var v1920 int32
	_ = v1920
	var v1921 int32
	_ = v1921
	var v1926 int32
	_ = v1926
	var v1931 int32
	_ = v1931
	var v1934 int32
	_ = v1934
	var v1937 int32
	_ = v1937
	var v1941 int32
	_ = v1941
	var v1945 int32
	_ = v1945
	var v1949 int32
	_ = v1949
	var v1952 int32
	_ = v1952
	var v1956 int32
	_ = v1956
	var v1960 int32
	_ = v1960
	var v1962 int32
	_ = v1962
	var v1964 int32
	_ = v1964
	var v1970 int32
	_ = v1970
	var v1974 int32
	_ = v1974
	var v1985 int32
	_ = v1985
	var v1988 int32
	_ = v1988
	var v1991 int32
	_ = v1991
	var v1995 int32
	_ = v1995
	var v1999 int32
	_ = v1999
	var v2003 int32
	_ = v2003
	var v2006 int32
	_ = v2006
	var v2010 int32
	_ = v2010
	var v2014 int32
	_ = v2014
	var v2016 int32
	_ = v2016
	var v2018 int32
	_ = v2018
	var v2024 int32
	_ = v2024
	var v2028 int32
	_ = v2028
	var v2038 int32
	_ = v2038
	var v2039 int32
	_ = v2039
	var v2045 int32
	_ = v2045
	var v2050 int32
	_ = v2050
	var v2052 int32
	_ = v2052
	var v2053 int64
	_ = v2053
	var v2056 int32
	_ = v2056
	var v2058 int32
	_ = v2058
	var v2061 int32
	_ = v2061
	var v2064 int32
	_ = v2064
	var v2067 int32
	_ = v2067
	var v2070 int32
	_ = v2070
	var v2077 int32
	_ = v2077
	var v2083 int32
	_ = v2083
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
	var v2098 int32
	_ = v2098
	var v2099 int32
	_ = v2099
	var v2103 int32
	_ = v2103
	var v2105 int32
	_ = v2105
	var v2109 int32
	_ = v2109
	var v2112 int32
	_ = v2112
	var v2113 int32
	_ = v2113
	var v2115 int32
	_ = v2115
	var v2116 int32
	_ = v2116
	var v2118 int32
	_ = v2118
	var v2122 int32
	_ = v2122
	var v2125 int32
	_ = v2125
	var v2129 int32
	_ = v2129
	var v2131 int32
	_ = v2131
	var v2132 int32
	_ = v2132
	var v2135 int32
	_ = v2135
	var v2137 int32
	_ = v2137
	var v2141 int32
	_ = v2141
	var v2145 int32
	_ = v2145
	var v2150 int32
	_ = v2150
	var v2173 int32
	_ = v2173
	var v2190 int32
	_ = v2190
	var v2197 int32
	_ = v2197
	var v2202 int32
	_ = v2202
	var v2205 int32
	_ = v2205
	var v2206 int32
	_ = v2206
	var v2209 int32
	_ = v2209
	var v2210 int32
	_ = v2210
	var v2212 int32
	_ = v2212
	var v2213 int32
	_ = v2213
	var v2215 int32
	_ = v2215
	var v2219 int32
	_ = v2219
	var v2222 int32
	_ = v2222
	var v2226 int32
	_ = v2226
	var v2228 int32
	_ = v2228
	var v2229 int32
	_ = v2229
	var v2232 int32
	_ = v2232
	var v2234 int32
	_ = v2234
	var v2238 int32
	_ = v2238
	var v2242 int32
	_ = v2242
	var v2247 int32
	_ = v2247
	var v2249 int32
	_ = v2249
	var v2253 int32
	_ = v2253
	var v2255 int32
	_ = v2255
	var v2258 int32
	_ = v2258
	var v2259 int32
	_ = v2259
	var v2264 int32
	_ = v2264
	var v2265 int32
	_ = v2265
	var v2269 int32
	_ = v2269
	var v2276 int32
	_ = v2276
	var v2281 int32
	_ = v2281
	var v2283 int32
	_ = v2283
	var v2284 int32
	_ = v2284
	var v2287 int32
	_ = v2287
	var v2289 int32
	_ = v2289
	var v2291 int32
	_ = v2291
	var v2295 int32
	_ = v2295
	var v2296 int32
	_ = v2296
	var v2298 int32
	_ = v2298
	var v2299 int32
	_ = v2299
	var v2301 int32
	_ = v2301
	var v2304 int32
	_ = v2304
	var v2305 int32
	_ = v2305
	var v2309 int32
	_ = v2309
	var v2312 int32
	_ = v2312
	var v2314 int32
	_ = v2314
	var v2318 int32
	_ = v2318
	var v2321 int32
	_ = v2321
	var v2324 int32
	_ = v2324
	var v2328 int32
	_ = v2328
	var v2330 int32
	_ = v2330
	var v2334 int32
	_ = v2334
	var v2337 int32
	_ = v2337
	var v2341 int32
	_ = v2341
	var v2344 int32
	_ = v2344
	var v2348 int32
	_ = v2348
	var v2350 int32
	_ = v2350
	var v2352 int32
	_ = v2352
	var v2354 int32
	_ = v2354
	var v2358 int32
	_ = v2358
	var v2362 int32
	_ = v2362
	var v2394 int32
	_ = v2394
	var v2397 int32
	_ = v2397
	var v2401 int32
	_ = v2401
	var v2433 int32
	_ = v2433
	var v2436 int32
	_ = v2436
	var v2438 int32
	_ = v2438
	var v2439 int32
	_ = v2439
	var v2441 int32
	_ = v2441
	var v2443 int32
	_ = v2443
	var v2534 int64
	_ = v2534
	var v2551 int32
	_ = v2551
	var v2554 int32
	_ = v2554
	var v2555 int64
	_ = v2555
	var v2556 int64
	_ = v2556
	var v2559 int64
	_ = v2559
	var v2561 int64
	_ = v2561
	var v2562 int32
	_ = v2562
	var v2564 int64
	_ = v2564
	var v2566 int64
	_ = v2566
	var v2608 int32
	_ = v2608
	var v2643 int32
	_ = v2643
	var v2646 int32
	_ = v2646
	var v2647 int32
	_ = v2647
	var v2659 int32
	_ = v2659
	var v2690 int32
	_ = v2690
	var v2727 int32
	_ = v2727
	var v2730 int32
	_ = v2730
	var v2731 int32
	_ = v2731
	var v2734 int32
	_ = v2734
	var v2735 int32
	_ = v2735
	var v2738 int32
	_ = v2738
	var v2743 int32
	_ = v2743
	var v2747 int32
	_ = v2747
	var v2754 int32
	_ = v2754
	var v2755 int32
	_ = v2755
	var v2762 int32
	_ = v2762
	var v2768 int32
	_ = v2768
	var v2771 int32
	_ = v2771
	var v2773 int32
	_ = v2773
	var v2783 int32
	_ = v2783
	var v2785 int32
	_ = v2785
	var v2787 int32
	_ = v2787
	var v2788 int32
	_ = v2788
	var v2794 int32
	_ = v2794
	var v2798 int32
	_ = v2798
	var v2800 int32
	_ = v2800
	var v2808 int32
	_ = v2808
	var v2809 int32
	_ = v2809
	var v2817 int32
	_ = v2817
	var v2818 int32
	_ = v2818
	var v2821 int32
	_ = v2821
	var v2824 int32
	_ = v2824
	var v2827 int32
	_ = v2827
	var v2830 int32
	_ = v2830
	var v2838 int32
	_ = v2838
	var v2839 int32
	_ = v2839
	var v2842 int32
	_ = v2842
	var v2844 int32
	_ = v2844
	var v2847 int32
	_ = v2847
	var v2850 int32
	_ = v2850
	var v2858 int32
	_ = v2858
	var v2860 int32
	_ = v2860
	var v2863 int32
	_ = v2863
	var v2867 int32
	_ = v2867
	var v2899 int32
	_ = v2899
	var v2902 int32
	_ = v2902
	var v2903 int32
	_ = v2903
	var v2906 int32
	_ = v2906
	var v2911 int32
	_ = v2911
	var v2913 int32
	_ = v2913
	var v2916 int32
	_ = v2916
	var v2948 int32
	_ = v2948
	var v2951 int32
	_ = v2951
	var v2953 int32
	_ = v2953
	var v2958 int32
	_ = v2958
	var v2963 int32
	_ = v2963
	var v2997 int32
	_ = v2997
	var v3036 int32
	_ = v3036
	var v3039 int32
	_ = v3039
	var v3041 int32
	_ = v3041
	var v3046 int32
	_ = v3046
	var v3085 int32
	_ = v3085
	var v3087 int32
	_ = v3087
	var v3124 int32
	_ = v3124
	var v3126 int32
	_ = v3126
	var v3128 int32
	_ = v3128
	var v3134 int32
	_ = v3134
	var v3170 int32
	_ = v3170
	var v3171 int32
	_ = v3171
	var v3181 int32
	_ = v3181
	var v3184 int32
	_ = v3184
	var v3186 int32
	_ = v3186
	var v3189 int32
	_ = v3189
	var v3193 int32
	_ = v3193
	var v3200 int32
	_ = v3200
	var v3203 int32
	_ = v3203
	var v3206 int32
	_ = v3206
	var v3209 int32
	_ = v3209
	var v3210 int32
	_ = v3210
	var v3211 int64
	_ = v3211
	var v3214 int32
	_ = v3214
	var v3224 int32
	_ = v3224
	var v3225 int32
	_ = v3225
	var v3226 int32
	_ = v3226
	var v3230 int32
	_ = v3230
	var v3233 int32
	_ = v3233
	var v3237 int32
	_ = v3237
	var v3239 int32
	_ = v3239
	var v3241 int32
	_ = v3241
	var v3251 int32
	_ = v3251
	var v3261 int32
	_ = v3261
	var v3262 int32
	_ = v3262
	var v3263 int32
	_ = v3263
	var v3267 int32
	_ = v3267
	var v3270 int32
	_ = v3270
	var v3274 int32
	_ = v3274
	var v3276 int32
	_ = v3276
	var v3278 int32
	_ = v3278
	var v3290 int32
	_ = v3290
	var v3294 int32
	_ = v3294
	var v3300 int32
	_ = v3300
	var v3302 int32
	_ = v3302
	var v3306 int32
	_ = v3306
	var v3310 int32
	_ = v3310
	var v3313 int64
	_ = v3313
	var v3316 int32
	_ = v3316
	var v3319 int32
	_ = v3319
	var v3323 int32
	_ = v3323
	var v3327 int32
	_ = v3327
	var v3330 int64
	_ = v3330
	var v3333 int32
	_ = v3333
	var v3336 int32
	_ = v3336
	var v3340 int32
	_ = v3340
	var v3344 int32
	_ = v3344
	var v3347 int64
	_ = v3347
	var v3350 int32
	_ = v3350
	var v3355 int32
	_ = v3355
	var v3362 int32
	_ = v3362
	var v3364 int32
	_ = v3364
	var v3369 int32
	_ = v3369
	var v3371 float64
	_ = v3371
	var v3379 int32
	_ = v3379
	var v3380 float64
	_ = v3380
	var v3388 int32
	_ = v3388
	var v3394 int32
	_ = v3394
	var v3398 int32
	_ = v3398
	var v3402 int32
	_ = v3402
	var v3406 int32
	_ = v3406
	var v3410 int32
	_ = v3410
	var v3414 int32
	_ = v3414
	var v3418 int32
	_ = v3418
	var v3426 int32
	_ = v3426
	var v3430 int32
	_ = v3430
	var v3431 int32
	_ = v3431
	var v3432 int32
	_ = v3432
	var v3438 int32
	_ = v3438
	var v3439 int32
	_ = v3439
	var v3446 int32
	_ = v3446
	var v3447 int32
	_ = v3447
	var v3450 int32
	_ = v3450
	var v3453 int32
	_ = v3453
	var v3486 int32
	_ = v3486
	var v3487 int32
	_ = v3487
	var v3493 int64
	_ = v3493
	var v3494 int32
	_ = v3494
	var v3498 int32
	_ = v3498
	var v3501 int32
	_ = v3501
	var v3504 int32
	_ = v3504
	var v3507 int32
	_ = v3507
	var v3510 int64
	_ = v3510
	var v3511 int32
	_ = v3511
	var v3513 int64
	_ = v3513
	var v3520 int64
	_ = v3520
	var v3523 int64
	_ = v3523
	var v3524 int32
	_ = v3524
	var v3525 int32
	_ = v3525
	var v3527 int32
	_ = v3527
	var v3528 int32
	_ = v3528
	var v3531 int64
	_ = v3531
	var v3537 int32
	_ = v3537
	var v3540 int64
	_ = v3540
	var v3543 int64
	_ = v3543
	var v3544 int64
	_ = v3544
	var v3548 int32
	_ = v3548
	var v3550 int64
	_ = v3550
	var v3551 int64
	_ = v3551
	var v3553 int64
	_ = v3553
	var v3558 int64
	_ = v3558
	var v3565 int64
	_ = v3565
	var v3566 int64
	_ = v3566
	var v3571 int64
	_ = v3571
	var v3578 int64
	_ = v3578
	var v3579 int64
	_ = v3579
	var v3584 int64
	_ = v3584
	var v3591 int64
	_ = v3591
	var v3592 int64
	_ = v3592
	var v3594 int32
	_ = v3594
	var v3598 int32
	_ = v3598
	var v3599 int64
	_ = v3599
	var v3602 int32
	_ = v3602
	var v3607 int32
	_ = v3607
	var v3609 int32
	_ = v3609
	var v3611 int32
	_ = v3611
	var v3615 int32
	_ = v3615
	var v3618 int32
	_ = v3618
	var v3621 int32
	_ = v3621
	var v3622 int32
	_ = v3622
	var v3623 int32
	_ = v3623
	var v3624 int32
	_ = v3624
	var v3626 int32
	_ = v3626
	var v3628 int32
	_ = v3628
	var v3629 int32
	_ = v3629
	var v3631 int32
	_ = v3631
	var v3633 int32
	_ = v3633
	var v3635 int32
	_ = v3635
	var v3639 int32
	_ = v3639
	var v3641 int32
	_ = v3641
	var v3645 int32
	_ = v3645
	var v3647 int32
	_ = v3647
	var v3652 int32
	_ = v3652
	var v3657 int32
	_ = v3657
	var v3663 int32
	_ = v3663
	var v3669 int32
	_ = v3669
	var v3671 int32
	_ = v3671
	var v3676 int32
	_ = v3676
	var v3681 int32
	_ = v3681
	var v3687 int32
	_ = v3687
	var v3693 int32
	_ = v3693
	var v3695 int32
	_ = v3695
	var v3700 int32
	_ = v3700
	var v3705 int32
	_ = v3705
	var v3711 int32
	_ = v3711
	var v3717 int32
	_ = v3717
	var v3718 int32
	_ = v3718
	var v3719 int32
	_ = v3719
	var v3720 int32
	_ = v3720
	var v3722 int32
	_ = v3722
	var v3728 int32
	_ = v3728
	var v3729 int64
	_ = v3729
	var v3730 int32
	_ = v3730
	var v3736 int32
	_ = v3736
	var v3738 int32
	_ = v3738
	var v3740 int32
	_ = v3740
	var v3744 int32
	_ = v3744
	var v3745 int32
	_ = v3745
	var v3746 int32
	_ = v3746
	var v3747 int32
	_ = v3747
	var v3749 int32
	_ = v3749
	var v3751 int32
	_ = v3751
	var v3752 int32
	_ = v3752
	var v3754 int32
	_ = v3754
	var v3756 int32
	_ = v3756
	var v3758 int32
	_ = v3758
	var v3762 int32
	_ = v3762
	var v3764 int32
	_ = v3764
	var v3768 int32
	_ = v3768
	var v3770 int32
	_ = v3770
	var v3775 int32
	_ = v3775
	var v3780 int32
	_ = v3780
	var v3786 int32
	_ = v3786
	var v3792 int32
	_ = v3792
	var v3793 int32
	_ = v3793
	var v3794 int32
	_ = v3794
	var v3795 int32
	_ = v3795
	var v3797 int32
	_ = v3797
	var v3803 int32
	_ = v3803
	var v3804 int64
	_ = v3804
	var v3810 int32
	_ = v3810
	var v3813 int32
	_ = v3813
	var v3816 int64
	_ = v3816
	var v3817 int32
	_ = v3817
	var v3819 int64
	_ = v3819
	var v3826 int64
	_ = v3826
	var v3829 int64
	_ = v3829
	var v3830 int32
	_ = v3830
	var v3831 int32
	_ = v3831
	var v3833 int32
	_ = v3833
	var v3834 int32
	_ = v3834
	var v3837 int64
	_ = v3837
	var v3843 int32
	_ = v3843
	var v3846 int64
	_ = v3846
	var v3849 int64
	_ = v3849
	var v3850 int64
	_ = v3850
	var v3854 int32
	_ = v3854
	var v3856 int64
	_ = v3856
	var v3857 int64
	_ = v3857
	var v3859 int64
	_ = v3859
	var v3864 int64
	_ = v3864
	var v3871 int64
	_ = v3871
	var v3872 int64
	_ = v3872
	var v3877 int64
	_ = v3877
	var v3884 int64
	_ = v3884
	var v3885 int64
	_ = v3885
	var v3890 int64
	_ = v3890
	var v3897 int64
	_ = v3897
	var v3898 int64
	_ = v3898
	var v3900 int32
	_ = v3900
	var v3905 int64
	_ = v3905
	var v3915 int32
	_ = v3915
	var v3917 int32
	_ = v3917
	var v3920 int32
	_ = v3920
	var v3923 int32
	_ = v3923
	var v3924 int32
	_ = v3924
	var v3926 int32
	_ = v3926
	var v3959 int32
	_ = v3959
	var v3996 int32
	_ = v3996
	var v3999 int32
	_ = v3999
	var v4001 int32
	_ = v4001
	var v4004 int64
	_ = v4004
	var v4012 int32
	_ = v4012
	var v4015 int32
	_ = v4015
	var v4016 int32
	_ = v4016
	var v4018 int32
	_ = v4018
	var v4051 int32
	_ = v4051
	var v4088 int32
	_ = v4088
	var v4090 int32
	_ = v4090
	var v4126 int32
	_ = v4126
	var v4129 int32
	_ = v4129
	var v4161 int32
	_ = v4161
	var v4163 int32
	_ = v4163
	var v4164 int32
	_ = v4164
	var v4170 int64
	_ = v4170
	var v4171 int32
	_ = v4171
	var v4175 int32
	_ = v4175
	var v4178 int32
	_ = v4178
	var v4181 int32
	_ = v4181
	var v4184 int32
	_ = v4184
	var v4187 int64
	_ = v4187
	var v4188 int32
	_ = v4188
	var v4190 int64
	_ = v4190
	var v4197 int64
	_ = v4197
	var v4200 int64
	_ = v4200
	var v4201 int32
	_ = v4201
	var v4202 int32
	_ = v4202
	var v4204 int32
	_ = v4204
	var v4205 int32
	_ = v4205
	var v4208 int64
	_ = v4208
	var v4214 int32
	_ = v4214
	var v4217 int64
	_ = v4217
	var v4220 int64
	_ = v4220
	var v4221 int64
	_ = v4221
	var v4225 int32
	_ = v4225
	var v4227 int64
	_ = v4227
	var v4228 int64
	_ = v4228
	var v4230 int64
	_ = v4230
	var v4235 int64
	_ = v4235
	var v4242 int64
	_ = v4242
	var v4243 int64
	_ = v4243
	var v4248 int64
	_ = v4248
	var v4255 int64
	_ = v4255
	var v4256 int64
	_ = v4256
	var v4261 int64
	_ = v4261
	var v4268 int64
	_ = v4268
	var v4269 int64
	_ = v4269
	var v4271 int32
	_ = v4271
	var v4275 int32
	_ = v4275
	var v4276 int64
	_ = v4276
	var v4279 int32
	_ = v4279
	var v4284 int32
	_ = v4284
	var v4286 int32
	_ = v4286
	var v4288 int32
	_ = v4288
	var v4292 int32
	_ = v4292
	var v4295 int32
	_ = v4295
	var v4298 int32
	_ = v4298
	var v4299 int32
	_ = v4299
	var v4300 int32
	_ = v4300
	var v4301 int32
	_ = v4301
	var v4303 int32
	_ = v4303
	var v4305 int32
	_ = v4305
	var v4306 int32
	_ = v4306
	var v4308 int32
	_ = v4308
	var v4310 int32
	_ = v4310
	var v4312 int32
	_ = v4312
	var v4316 int32
	_ = v4316
	var v4318 int32
	_ = v4318
	var v4322 int32
	_ = v4322
	var v4324 int32
	_ = v4324
	var v4329 int32
	_ = v4329
	var v4334 int32
	_ = v4334
	var v4340 int32
	_ = v4340
	var v4346 int32
	_ = v4346
	var v4348 int32
	_ = v4348
	var v4353 int32
	_ = v4353
	var v4358 int32
	_ = v4358
	var v4364 int32
	_ = v4364
	var v4370 int32
	_ = v4370
	var v4372 int32
	_ = v4372
	var v4377 int32
	_ = v4377
	var v4382 int32
	_ = v4382
	var v4388 int32
	_ = v4388
	var v4394 int32
	_ = v4394
	var v4395 int32
	_ = v4395
	var v4396 int32
	_ = v4396
	var v4397 int32
	_ = v4397
	var v4399 int32
	_ = v4399
	var v4405 int32
	_ = v4405
	var v4406 int64
	_ = v4406
	var v4407 int32
	_ = v4407
	var v4413 int32
	_ = v4413
	var v4415 int32
	_ = v4415
	var v4417 int32
	_ = v4417
	var v4421 int32
	_ = v4421
	var v4422 int32
	_ = v4422
	var v4423 int32
	_ = v4423
	var v4424 int32
	_ = v4424
	var v4426 int32
	_ = v4426
	var v4428 int32
	_ = v4428
	var v4429 int32
	_ = v4429
	var v4431 int32
	_ = v4431
	var v4433 int32
	_ = v4433
	var v4435 int32
	_ = v4435
	var v4439 int32
	_ = v4439
	var v4441 int32
	_ = v4441
	var v4445 int32
	_ = v4445
	var v4447 int32
	_ = v4447
	var v4452 int32
	_ = v4452
	var v4457 int32
	_ = v4457
	var v4463 int32
	_ = v4463
	var v4469 int32
	_ = v4469
	var v4470 int32
	_ = v4470
	var v4471 int32
	_ = v4471
	var v4472 int32
	_ = v4472
	var v4474 int32
	_ = v4474
	var v4480 int32
	_ = v4480
	var v4481 int64
	_ = v4481
	var v4487 int32
	_ = v4487
	var v4490 int32
	_ = v4490
	var v4493 int64
	_ = v4493
	var v4494 int32
	_ = v4494
	var v4496 int64
	_ = v4496
	var v4503 int64
	_ = v4503
	var v4506 int64
	_ = v4506
	var v4507 int32
	_ = v4507
	var v4508 int32
	_ = v4508
	var v4510 int32
	_ = v4510
	var v4511 int32
	_ = v4511
	var v4514 int64
	_ = v4514
	var v4520 int32
	_ = v4520
	var v4523 int64
	_ = v4523
	var v4526 int64
	_ = v4526
	var v4527 int64
	_ = v4527
	var v4531 int32
	_ = v4531
	var v4533 int64
	_ = v4533
	var v4534 int64
	_ = v4534
	var v4536 int64
	_ = v4536
	var v4541 int64
	_ = v4541
	var v4548 int64
	_ = v4548
	var v4549 int64
	_ = v4549
	var v4554 int64
	_ = v4554
	var v4561 int64
	_ = v4561
	var v4562 int64
	_ = v4562
	var v4567 int64
	_ = v4567
	var v4574 int64
	_ = v4574
	var v4575 int64
	_ = v4575
	var v4577 int32
	_ = v4577
	var v4582 int64
	_ = v4582
	var v4595 int32
	_ = v4595
	var v4597 int32
	_ = v4597
	var v4599 int32
	_ = v4599
	var v4602 int32
	_ = v4602
	var v4605 int32
	_ = v4605
	var v4606 int32
	_ = v4606
	var v4608 int32
	_ = v4608
	var v4641 int32
	_ = v4641
	var v4678 int32
	_ = v4678
	var v4680 int32
	_ = v4680
	var v4681 int32
	_ = v4681
	var v4684 int64
	_ = v4684
	var v4692 int32
	_ = v4692
	var v4695 int32
	_ = v4695
	var v4696 int32
	_ = v4696
	var v4698 int32
	_ = v4698
	var v4731 int32
	_ = v4731
	var v4768 int32
	_ = v4768
	var v4770 int32
	_ = v4770
	var v4805 int32
	_ = v4805
	var v4815 int32
	_ = v4815
	var v4816 int32
	_ = v4816
	var v4817 int32
	_ = v4817
	var v4821 int32
	_ = v4821
	var v4824 int32
	_ = v4824
	var v4828 int32
	_ = v4828
	var v4830 int32
	_ = v4830
	var v4832 int32
	_ = v4832
	var v4877 int32
	_ = v4877
	var v4880 int32
	_ = v4880
	var v4890 int32
	_ = v4890
	var v4892 int32
	_ = v4892
	var v4902 int32
	_ = v4902
	var v4932 int32
	_ = v4932
	var v4942 int32
	_ = v4942
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v36 = m.G0
	v38 = v36 - int32(80)
	m.G0 = v38
	goto L2
L1:
	;
	m.G0 = v4942 + int32(80)
	return
L2:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919120, 0, 4)))
	if v41 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v4942 = v2783
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v4902
	F__ZSt9terminatev(m)
	mBase = m.M
	v4932 = m.ExcPending
	if v4932 != 0 {
		goto L796
	} else {
		goto L797
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4))) = int32(8821460)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 68, 4))) = int32(8611081)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 64, 4))) = int32(8797696)
	F_my_error(m, int32(1621), int32(0), v38-int32(-64))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		v4902 = v38
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v57 = v55 - int32(12)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57<<(uint(int32(2))%32))), 16876992, 4)))
	v63 = v60 * int32(base.Ui32(v35)>>(uint(int32(21))%32))
	v66 = int32(base.Ui32(v35&int32(2097151)) >> (uint(v55) % 32))
	if v66 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v4942 = v38
	goto L1
L9:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16877012, 1))))
	v70 = v66 + v63 - v68
	goto L11
L10:
	;
	v70 = v63
	goto L11
L11:
	;
	v72 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	v74 = int32(0)
	v75 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742040), int32(0), 4)))))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742036, 0, 4)))
	if v77 == v74 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v35 == v75 {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742044, 0, 4)))
	if v75 == v81 {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v84 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v87 = int32(0)
	F_my_printf_error(m, int32(1221), int32(8465159), v87, v87)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		v4902 = v38
		goto L4
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	v4942 = v38
	goto L1
L18:
	;
	v93 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v4942 = v38
	goto L1
L19:
	;
	goto L20
L20:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4)))
	v96 = v95 - v70
	if v96 <= int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v2808 = int32(18742028)
	v2809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4))) = v2785
	if base.Ui32(v2785) <= base.Ui32(int32(2047)) {
		goto L496
	} else {
		goto L497
	}
L22:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919120, 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 4)))
	v105 = F_my_virtual_mem_commit(m, v102+v75, v35-v75)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		v4902 = v38
		goto L4
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742044, 0, 4))) = v35
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550<<(uint(int32(2))%32)+int32(16876944))), 0, 4)))
	v556 = base.I32_div_u_s(v70, v555)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742036, 0, 4))) = v548 + (v70-v556*v555)*int32(224) + v556<<(uint(int32(21))%32)
	v567 = F___pthread_mutex_unlock(m, int32(27406416))
	mBase = m.M
	v569 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v571 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	F__ZN10buf_pool_t19page_cleaner_wakeupEb(m, int32(1))
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		v4902 = v38
		goto L4
	} else {
		goto L78
	}
L25:
	;
	if v105 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v110 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v111 = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = int32(base.Ui32(v75) >> (uint(v111) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(base.Ui32(v35) >> (uint(v111) % 32))
	F__Z15sql_print_errorPKcz(m, int32(8570751), v38)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		v4902 = v38
		goto L4
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742044, 0, 4))) = v35
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742040), int32(0), 4))), uint32(v35))
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18742504, 0, 8)))
	v133 = v131 + int64(1)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v141 = v139 - int32(12)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141<<(uint(int32(2))%32))), 16876992, 4)))
	v145 = base.I32_div_u_s(v137, v144)
	v148 = v135 + v145<<(uint(int32(21))%32)
	v150 = v137 - v145*v144
	if v150 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v121 = int32(0)
	F_my_error(m, int32(1041), v121, v121)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		v4902 = v38
		goto L4
	} else {
		goto L30
	}
L30:
	;
	v4942 = v38
	goto L1
L31:
	;
	v152 = v150 * int32(224)
	v153 = v148 + v152
	v154 = base.I32_div_u_s(v70, v144)
	if v145 == v154 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v290 = v135
	v291 = v148
	v295 = v139
	goto L33
L33:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295<<(uint(int32(2))%32)+int32(16876944))), 0, 4)))
	v328 = base.I32_div_u_s(v70, v327)
	v336 = v290 + (v70-v328*v327)*int32(224) + v328<<(uint(int32(21))%32)
	if base.Ui32(v291) < base.Ui32(v336) {
		goto L53
	} else {
		goto L54
	}
L34:
	;
	v158 = v70 - v154*v144
	goto L36
L35:
	;
	v158 = v144
	goto L36
L36:
	;
	v160 = v158 * int32(224)
	v161 = v160 - v152
	if v161 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	base.MemoryFill(m, v153, int32(0), v161)
	goto L39
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(v150) < base.Ui32(v158) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141<<(uint(int32(2))%32))), 16876960, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v176 = base.I32_wrap_i64(int64(base.Ui64(v133) >> (uint(int64(32)) % 64)))
	v179 = v153
	v184 = v148 + v168 + v150<<(uint(v171)%32)
	goto L43
L41:
	;
	goto L42
L42:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 4)))
	v290 = v288
	v291 = v148 + int32(2097152)
	v295 = v286
	goto L33
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 168, 4))) = v184
	F__ZN8sux_lockI14ssux_lock_implILb1EEE4initEv(m, v179+int32(32))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		v4902 = v38
		goto L4
	} else {
		goto L45
	}
L44:
	;
	goto L42
L45:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 28, 2))) = uint16(v176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 24, 4))) = base.I32_wrap_i64(v133)
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742784, 0, 4)))
	v221 = v179 + v220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 4, 4))) = int32(0)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742780, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v225
	if v225 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+v220)), 4, 4))) = v179
	goto L48
L47:
	;
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742780, 0, 4))) = v179
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4)))
	if v232 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4))) = v179
	goto L51
L50:
	;
	goto L51
L51:
	;
	v237 = int32(18742772)
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4))) = v239 + int32(1)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v247 = v179 + int32(224)
	if base.Ui32(v247) < base.Ui32(v148+v160) {
		v179 = v247
		v184 = v184 + v244
		goto L43
	} else {
		goto L52
	}
L52:
	;
	goto L44
L53:
	;
	v340 = base.I32_wrap_i64(int64(base.Ui64(v133) >> (uint(int64(32)) % 64)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141<<(uint(int32(2))%32))), 16876960, 4)))
	v349 = v291
	goto L56
L54:
	;
	goto L55
L55:
	;
	v541 = F___pthread_mutex_unlock(m, int32(27406416))
	mBase = m.M
	v2783 = v38
	v2785 = v70
	v2787 = v35
	v2788 = int32(0)
	v2794 = v75
	v2798 = v96
	v2800 = v95
	goto L21
L56:
	;
	v381 = v349 + v144*int32(224)
	if base.Ui32(v336) < base.Ui32(v381) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L55
L58:
	;
	v383 = v336
	goto L60
L59:
	;
	v383 = v381
	goto L60
L60:
	;
	v384 = v383 - v349
	if v384 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	base.MemoryFill(m, v349, int32(0), v384)
	goto L63
L62:
	;
	goto L63
L63:
	;
	if base.Ui32(v349) < base.Ui32(v383) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v390 = v349
	v395 = v349 + v343
	goto L67
L65:
	;
	goto L66
L66:
	;
	v503 = v349 + int32(2097152)
	if base.Ui32(v503) < base.Ui32(v336) {
		v349 = v503
		goto L56
	} else {
		goto L77
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(168))), 0, 4))) = v395
	F__ZN8sux_lockI14ssux_lock_implILb1EEE4initEv(m, v390+int32(32))
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		v4902 = v38
		goto L4
	} else {
		goto L69
	}
L68:
	;
	goto L66
L69:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(28))), 0, 2))) = uint16(v340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(24))), 0, 4))) = base.I32_wrap_i64(v133)
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742784, 0, 4)))
	v438 = v390 + v437
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438+int32(4))), 0, 4))) = int32(0)
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742780, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4))) = v444
	if v444 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444+v437)), 4, 4))) = v390
	goto L72
L71:
	;
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742780, 0, 4))) = v390
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4)))
	if v451 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4))) = v390
	goto L75
L74:
	;
	goto L75
L75:
	;
	v456 = int32(18742772)
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4))) = v458 + int32(1)
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v466 = v390 + int32(224)
	if base.Ui32(v466) < base.Ui32(v383) {
		v390 = v466
		v395 = v395 + v463
		goto L67
	} else {
		goto L76
	}
L76:
	;
	goto L68
L77:
	;
	goto L57
L78:
	;
	v578 = F___pthread_cond_timedwait(m, int32(18742696), int32(18742528), int32(0))
	mBase = m.M
	goto L79
L79:
	;
	v580 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	v581 = F__ZN7btr_sea7disableEv(m)
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		v4902 = v38
		goto L4
	} else {
		goto L80
	}
L80:
	;
	v584 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	v585 = int32(20)
	v591 = v96
	v592 = l0
	v600 = v38
	v602 = v70
	v603 = int64(0)
	v604 = v35
	v605 = v581
	v607 = int32(base.Ui32(v75) >> (uint(v585) % 32))
	v611 = v75
	v612 = int32(base.Ui32(v35) >> (uint(v585) % 32))
	v613 = v38 + int32(48)
	v615 = v96
	v617 = v95
	goto L81
L81:
	;
	v628 = m.G0
	v630 = v628 - int32(16)
	m.G0 = v630
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 8, 8))) = int64(0)
	v635 = int64(1000000000)
	v638 = F___wasi_clock_time_get(m, int32(0), v635, v630+int32(8))
	mBase = m.M
	v639 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 8, 8)))
	v641 = base.I64_div_u_s(v639, v635)
	goto L87
L82:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 8))) = int64(0)
	v2690 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742040), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742044, 0, 4))) = v2690
	goto L477
L83:
	;
	goto L82
L84:
	;
	v670 = int32(0)
	v672 = m.G0
	goto L95
L85:
	;
	if v641-v603 < int64(16) {
		goto L89
	} else {
		goto L90
	}
L87:
	;
	goto L88
L88:
	;
	m.G0 = v630 + int32(16)
	goto L85
L89:
	;
	v668 = v591
	v669 = v603
	goto L84
L90:
	;
	goto L91
L91:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4)))
	if base.B2i32(v591 == v650)&base.B2i32(v603 != int64(0)) != 0 {
		v2659 = v600
		goto L83
	} else {
		goto L92
	}
L92:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4))) = v650
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 44, 4))) = v656
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 40, 4))) = v607
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 36, 4))) = v602
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 32, 4))) = v612
	F__Z21sql_print_informationPKcz(m, int32(8867067), v600+int32(32))
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		v4902 = v600
		goto L4
	} else {
		goto L93
	}
L93:
	;
	v668 = v650
	v669 = v641
	goto L84
L94:
	;
	if v2643 != 0 {
		goto L471
	} else {
		goto L472
	}
L95:
	;
	v674 = int32(1)
	base.AtomicStore32_8(m, int32(27619334), int32(0), v674)
	goto L98
L97:
	;
	m.ExcPending = 0
	m.G0 = v672
	F__ZSt9terminatev(m)
	mBase = m.M
	v2608 = m.ExcPending
	if v2608 != 0 {
		v4902 = v600
		goto L4
	} else {
		goto L470
	}
L98:
	;
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4)))
	if v678 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742036, 0, 4))) = int32(0)
	v2534 = int64(0)
	goto L458
L100:
	;
	v681 = m.G0
	v686 = v670
	goto L101
L101:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686<<(uint(int32(4))%32)+int32(18742016))), 880, 4)))
	if v720 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4)))
	v1066 = v1058
	goto L153
L103:
	;
	v1054 = v686 + int32(1)
	if v1054 != int32(6) {
		v686 = v1054
		goto L101
	} else {
		goto L151
	}
L104:
	;
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 4)))
	v728 = v720
	goto L105
L105:
	;
	if base.Ui32(v728) < base.Ui32(v724+v604) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	v764 = int32(1024) << (uint(v686) % 32)
	goto L112
L107:
	;
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 244, 4)))
	if v761 != 0 {
		v728 = v761
		goto L105
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	goto L106
L110:
	;
	goto L103
L111:
	;
	goto L103
L112:
	;
	v768 = v728
	goto L115
L114:
	;
	m.ExcPending = 0
	m.G0 = v681
	F__ZSt9terminatev(m)
	mBase = m.M
	v1018 = m.ExcPending
	if v1018 != 0 {
		goto L97
	} else {
		goto L150
	}
L115:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 4)))
	if v768&v764 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v804 = int32(0) - v764
	goto L119
L118:
	;
	v804 = v764
	goto L119
L119:
	;
	v805 = v768 + v804
	v808 = v768
	goto L120
L120:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 244, 4)))
	if base.B2i32(v840 != int32(0))&base.B2i32(base.Ui32(v840) < base.Ui32(v801+v604)) != 0 {
		v808 = v840
		goto L120
	} else {
		goto L122
	}
L121:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805+int32(34))), 0, 4)))
	if v848 != int32(-251658241) {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	if v840 == v805 {
		v808 = v840
		goto L120
	} else {
		goto L123
	}
L123:
	;
	goto L121
L124:
	;
	if v840 != 0 {
		v768 = v840
		goto L115
	} else {
		goto L149
	}
L125:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 0, 4)))
	if v851 != v686 {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	F__ZL26buf_buddy_remove_from_freeP16buf_buddy_free_tm(m, v768, v686)
	mBase = m.M
	v854 = m.ExcPending
	if v854 != 0 {
		goto L114
	} else {
		goto L127
	}
L127:
	;
	v855 = v686
	v858 = v768
	v872 = v805
	goto L128
L128:
	;
	F__ZL26buf_buddy_remove_from_freeP16buf_buddy_free_tm(m, v872, v855)
	mBase = m.M
	v890 = m.ExcPending
	if v890 != 0 {
		goto L114
	} else {
		goto L130
	}
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 4))) = v894
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 34, 4))) = int32(-251658241)
	v922 = v894 << (uint(int32(4)) % 32)
	v924 = v922 + int32(18742016)
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 888, 4)))
	v926 = v897 + v925
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 0, 4))) = int32(0)
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 880, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 4, 4))) = v929
	v932 = v922 + int32(18742892)
	if v929 != 0 {
		goto L143
	} else {
		goto L144
	}
L130:
	;
	v894 = v855 + int32(1)
	v895 = int32(1024) << (uint(v894) % 32)
	v896 = int32(0) - v895
	v897 = v858 & v896
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	if v899-int32(11) == v855 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	F__ZL20buf_buddy_block_freePv(m, v897)
	mBase = m.M
	v904 = m.ExcPending
	if v904 != 0 {
		goto L114
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	if v858&v895 != 0 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	goto L124
L135:
	;
	v906 = v896
	goto L137
L136:
	;
	v906 = v895
	goto L137
L137:
	;
	v907 = v897 + v906
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907+int32(34))), 0, 4)))
	if v910 == int32(-251658241) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907)), 0, 4)))
	if v894 == v913 {
		v855 = v894
		v858 = v897
		v872 = v907
		goto L128
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	goto L129
L141:
	;
	goto L140
L142:
	;
	goto L124
L143:
	;
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929+v933)), 0, 4))) = v897
	goto L145
L144:
	;
	goto L145
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 4, 4))) = v897
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 8, 4)))
	if v937 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 8, 4))) = v897
	goto L148
L147:
	;
	goto L148
L148:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 0, 4))) = v941 + int32(1)
	goto L142
L149:
	;
	goto L111
L150:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L151:
	;
	goto L102
L152:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L153:
	;
	if v1066 != 0 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	v1141 = F__ZN10buf_pool_t8allocateEv(m)
	mBase = m.M
	v1142 = m.ExcPending
	if v1142 != 0 {
		goto L97
	} else {
		goto L172
	}
L155:
	;
	v1094 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1066, int32(180), 4)))))
	if v1094 != 0 {
		goto L158
	} else {
		goto L159
	}
L156:
	;
	goto L157
L157:
	;
	goto L154
L158:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8790907), int32(8704841), int32(1859))
	mBase = m.M
	v1099 = m.ExcPending
	if v1099 != 0 {
		goto L97
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	v1100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 188, 4)))
	v1102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742036, 0, 4)))
	if base.Ui32(v1066) < base.Ui32(v1102) {
		v1066 = v1100
		goto L153
	} else {
		goto L162
	}
L161:
	;
	goto L152
L162:
	;
	F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m, int32(18742772), v1066)
	mBase = m.M
	v1106 = m.ExcPending
	if v1106 != 0 {
		goto L97
	} else {
		goto L163
	}
L163:
	;
	F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, v1066+int32(32))
	mBase = m.M
	v1110 = m.ExcPending
	if v1110 != 0 {
		goto L97
	} else {
		goto L164
	}
L164:
	;
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742768, 0, 4)))
	v1113 = v1066 + v1112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1113)), 4, 4))) = int32(0)
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742764, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1113)), 0, 4))) = v1117
	if v1117 != 0 {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1117+v1112)), 4, 4))) = v1066
	goto L167
L166:
	;
	goto L167
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742764, 0, 4))) = v1066
	v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742760, 0, 4)))
	if v1124 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742760, 0, 4))) = v1066
	goto L170
L169:
	;
	goto L170
L170:
	;
	v1129 = int32(18742756)
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742756, 0, 4)))
	v1132 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742756, 0, 4))) = v1131 + v1132
	v1135 = int32(18742032)
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4)))
	v1139 = v1137 - v1132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4))) = v1139
	if v1139 != 0 {
		v1066 = v1100
		goto L153
	} else {
		goto L171
	}
L171:
	;
	goto L99
L172:
	;
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742848, 0, 4)))
	if v1144 != 0 {
		goto L174
	} else {
		goto L175
	}
L173:
	;
	v1157 = v1141
	v1169 = v1153
	v1182 = v670
	goto L178
L174:
	;
	v1146 = base.AtomicLoad32_16u(m, v1144, int32(178))
	if v1146&int32(32) != 0 {
		v1153 = v1144
		goto L173
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742860, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742848, 0, 4))) = v1151
	v1153 = v1151
	goto L173
L177:
	;
	goto L176
L178:
	;
	if v1157 == int32(0) {
		goto L182
	} else {
		goto L183
	}
L180:
	;
	v2433 = v1182 + int32(1)
	if v2433&int32(31) != 0 {
		v1157 = v2401
		v1169 = v1201
		v1182 = v2433
		goto L178
	} else {
		goto L457
	}
L181:
	;
	if v1444 != 0 {
		goto L454
	} else {
		goto L455
	}
L182:
	;
	if v1157 != 0 {
		goto L438
	} else {
		goto L439
	}
L183:
	;
	if v1169 == int32(0) {
		goto L182
	} else {
		goto L184
	}
L184:
	;
	v1193 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1169, int32(180), 4)))))
	if base.Ui32(v1193) <= base.Ui32(int32(2)) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895198), int32(8704841), int32(1878))
	mBase = m.M
	v1200 = m.ExcPending
	if v1200 != 0 {
		goto L97
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	v1201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 192, 4)))
	v1203 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1169, int32(180), 4)))))
	if v1203&int32(-1610612737) != 0 {
		goto L189
	} else {
		goto L190
	}
L188:
	;
	goto L152
L189:
	;
	v1209 = base.B2i32(v1203 != int32(3))
	goto L191
L190:
	;
	v1209 = int32(0)
	goto L191
L191:
	;
	if v1209 != 0 {
		v2401 = v1157
		goto L180
	} else {
		goto L192
	}
L192:
	;
	v1211 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1169, int32(156), 4)))))
	if v1211 != 0 {
		v2401 = v1157
		goto L180
	} else {
		goto L193
	}
L193:
	;
	v1213 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1169, int32(32), 4)))))
	if v1213 != 0 {
		v2401 = v1157
		goto L180
	} else {
		goto L194
	}
L194:
	;
	v1215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742312, 0, 4)))
	v1216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 0, 8)))
	v1225 = int32(0)
	v1226 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742308), int32(0), 4)))))
	v1227 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v1216)>>(uint(int64(32))%64)))*int32(1048577)+base.I32_wrap_i64(v1216), v1226)
	v1228 = int32(2)
	v1232 = base.I32_div_u_s(v1227, int32(15))
	v1237 = v1215 + v1227<<(uint(v1228)%32) + v1232<<(uint(v1228)%32) + int32(4)
	v1239 = v1237 & int32(-64)
	v1243 = base.AtomicRmwCmpxchg32(m, v1239, v1225, v1225, int32(-2147483648))
	if v1243 == v1225 {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v1420 = int32(0)
	v1422 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v1169, int32(16), 8)))))
	if base.I32_wrap_i64(v1422)-int32(1) != 0 {
		goto L219
	} else {
		goto L220
	}
L196:
	;
	v1248 = base.AtomicRmwOr32(m, v1239, int32(0), int32(1073741824))
	v1250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744948, 0, 4)))
	v1255 = v1250
	goto L197
L197:
	;
	if v1255 != 0 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	goto L209
L199:
	;
	v1285 = int32(1073741824)
	v1288 = base.AtomicRmwCmpxchg32(m, v1239, int32(0), v1285, int32(-2147483648))
	v1290 = base.B2i32(v1288 == v1285)
	if v1288 == v1285 {
		goto L202
	} else {
		goto L203
	}
L200:
	;
	goto L201
L201:
	;
	goto L198
L202:
	;
	if v1288 == v1285 {
		goto L195
	} else {
		goto L205
	}
L203:
	;
	if v1288&int32(1073741824) != 0 {
		goto L202
	} else {
		goto L204
	}
L204:
	;
	v1295 = base.AtomicRmwOr32(m, v1239, int32(0), int32(1073741824))
	goto L202
L205:
	;
	v1301 = int32(-200)
	goto L206
L206:
	;
	v1334 = v1301 + int32(1)
	if v1334 != 0 {
		v1301 = v1334
		goto L206
	} else {
		goto L208
	}
L207:
	;
	v1255 = v1255 - int32(1)
	goto L197
L208:
	;
	goto L207
L209:
	;
	goto L211
L210:
	;
	goto L195
L211:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L212
L212:
	;
	v1373 = int32(1073741824)
	v1376 = base.AtomicRmwCmpxchg32(m, v1239, int32(0), v1373, int32(-2147483648))
	v1378 = base.B2i32(v1376 == v1373)
	if v1376 == v1373 {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	if v1378 == int32(0) {
		goto L209
	} else {
		goto L217
	}
L215:
	;
	if v1376&int32(1073741824) != 0 {
		goto L214
	} else {
		goto L216
	}
L216:
	;
	v1383 = base.AtomicRmwOr32(m, v1239, int32(0), int32(1073741824))
	goto L214
L217:
	;
	goto L210
L218:
	;
	v1447 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1169, int32(180), 4)))))
	if v1447&int32(-1610612737) != 0 {
		goto L230
	} else {
		goto L231
	}
L219:
	;
	v1429 = base.B2i32(base.Ui64(v1422) <= base.Ui64(int64(2)))
	goto L221
L220:
	;
	v1429 = v1420
	goto L221
L221:
	;
	if v1429 != 0 {
		v1444 = v1420
		goto L218
	} else {
		goto L222
	}
L222:
	;
	v1431 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	v1433 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v1169, int32(16), 8)))))
	if base.Ui64(int64(1)) < base.Ui64(v1433) {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v1444 = int32(1)
	goto L218
L224:
	;
	goto L225
L225:
	;
	if base.I32_wrap_i64(v1433) == int32(1) {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m, v1169)
	mBase = m.M
	v1441 = m.ExcPending
	if v1441 != 0 {
		goto L97
	} else {
		goto L229
	}
L227:
	;
	goto L228
L228:
	;
	v1443 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	v1444 = v1420
	goto L218
L229:
	;
	goto L228
L230:
	;
	v1453 = base.B2i32(v1447 != int32(3))
	goto L232
L231:
	;
	v1453 = int32(0)
	goto L232
L232:
	;
	if v1453 != 0 {
		v2362 = v1157
		goto L181
	} else {
		goto L233
	}
L233:
	;
	v1455 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1169, int32(156), 4)))))
	if v1455 != 0 {
		v2362 = v1157
		goto L181
	} else {
		goto L234
	}
L234:
	;
	v1457 = v1169 + int32(32)
	v1459 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1457, int32(0), 4)))))
	if v1459 != 0 {
		v2362 = v1157
		goto L181
	} else {
		goto L235
	}
L235:
	;
	v1460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 172, 4)))
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 4)))
	if base.Ui32(v1460) < base.Ui32(v1462+v604) {
		v1875 = v1157
		goto L236
	} else {
		goto L237
	}
L236:
	;
	v1906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 168, 4)))
	if v1906 == int32(0) {
		v2362 = v1875
		goto L181
	} else {
		goto L306
	}
L237:
	;
	v1465 = int32(0)
	v1468 = base.AtomicLoad32_16u(m, v1169, int32(178))
	v1470 = v1468 & int32(7)
	if v1470 != 0 {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	v1857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4)))
	if v1857 == int32(0) {
		goto L295
	} else {
		goto L296
	}
L239:
	;
	v1473 = int32(512) << (uint(v1470) % 32)
	goto L241
L240:
	;
	v1473 = v1465
	goto L241
L241:
	;
	if base.Ui32(int32(1025)) <= base.Ui32(v1473) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v1482 = int32(1024)
	v1487 = v1465
	goto L245
L243:
	;
	v1526 = v1465
	goto L244
L244:
	;
	v1550 = m.G0
	goto L248
L245:
	;
	v1511 = int32(1)
	v1512 = v1487 + v1511
	v1514 = v1482 << (uint(v1511) % 32)
	if base.Ui32(v1514) < base.Ui32(v1473) {
		v1482 = v1514
		v1487 = v1512
		goto L245
	} else {
		goto L247
	}
L246:
	;
	v1526 = v1512
	goto L244
L247:
	;
	goto L246
L248:
	;
	v1552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v1554 = v1552 - int32(10)
	if base.Ui32(v1526) < base.Ui32(v1554) {
		goto L252
	} else {
		goto L253
	}
L250:
	;
	m.ExcPending = 0
	m.G0 = v1550
	F__ZSt9terminatev(m)
	mBase = m.M
	v1854 = m.ExcPending
	if v1854 != 0 {
		goto L97
	} else {
		goto L294
	}
L251:
	;
	v1714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 172, 4)))
	if v1473 != 0 {
		goto L269
	} else {
		goto L270
	}
L252:
	;
	v1556 = F__ZL19buf_buddy_alloc_zipm(m, v1526)
	mBase = m.M
	v1557 = m.ExcPending
	if v1557 != 0 {
		goto L250
	} else {
		goto L255
	}
L253:
	;
	v1562 = v1554
	goto L254
L254:
	;
	v1564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157)), 168, 4)))
	if base.Ui32(v1526) < base.Ui32(v1562) {
		goto L257
	} else {
		goto L258
	}
L255:
	;
	if v1556 != 0 {
		v1683 = v1157
		v1703 = v1556
		goto L251
	} else {
		goto L256
	}
L256:
	;
	v1559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v1562 = v1559 - int32(10)
	goto L254
L257:
	;
	v1571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1577 = v1562<<(uint(int32(4))%32) + int32(18742016)
	v1591 = v1562
	v1602 = v1571
	goto L260
L258:
	;
	goto L259
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 34, 4))) = int32(-1)
	v1683 = int32(0)
	v1703 = v1564
	goto L251
L260:
	;
	v1606 = int32(1)
	v1607 = int32(base.Ui32(v1602) >> (uint(v1606) % 32))
	v1608 = v1564 + v1607
	v1610 = v1591 - v1606
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1608)), 0, 4))) = v1610
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1608)), 34, 4))) = int32(-251658241)
	v1615 = v1577 + int32(872)
	v1616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1615)), 0, 4)))
	v1617 = v1608 + v1616
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 0, 4))) = int32(0)
	v1621 = v1577 + int32(864)
	v1622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1621)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 4, 4))) = v1622
	if v1622 != 0 {
		goto L262
	} else {
		goto L263
	}
L261:
	;
	goto L259
L262:
	;
	v1624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1615)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622+v1624)), 0, 4))) = v1608
	goto L264
L263:
	;
	goto L264
L264:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1621)), 0, 4))) = v1608
	v1629 = v1577 + int32(868)
	v1630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1629)), 0, 4)))
	if v1630 == int32(0) {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1629)), 0, 4))) = v1608
	goto L267
L266:
	;
	goto L267
L267:
	;
	v1635 = v1577 + int32(860)
	v1636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1635)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1635)), 0, 4))) = v1636 + int32(1)
	if base.Ui32(v1526) < base.Ui32(v1610) {
		v1577 = v1577 - int32(16)
		v1591 = v1610
		v1602 = v1607
		goto L260
	} else {
		goto L268
	}
L268:
	;
	goto L261
L269:
	;
	base.MemoryCopy(m, v1703, v1714, v1473)
	goto L271
L270:
	;
	goto L271
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 172, 4))) = v1703
	v1720 = v1526*int32(24) + int32(18742016)
	v1721 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 320, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 320, 8))) = v1721 + int64(1)
	__phi1730 = v1714
	__phi1735 = v1526
	v1730 = __phi1730
	v1735 = __phi1735
	goto L272
L272:
	;
	v1760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	if base.Ui32(v1735) < base.Ui32(v1760-int32(10)) {
		goto L274
	} else {
		goto L275
	}
L273:
	;
	F__ZL20buf_buddy_block_freePv(m, v1730)
	mBase = m.M
	v1814 = m.ExcPending
	if v1814 != 0 {
		goto L250
	} else {
		goto L293
	}
L274:
	;
	v1766 = int32(1024) << (uint(v1735) % 32)
	if v1730&v1766 != 0 {
		goto L278
	} else {
		goto L279
	}
L275:
	;
	goto L276
L276:
	;
	goto L273
L277:
	;
	F__ZL26buf_buddy_remove_from_freeP16buf_buddy_free_tm(m, v1770, v1735)
	mBase = m.M
	v1807 = m.ExcPending
	if v1807 != 0 {
		goto L250
	} else {
		goto L292
	}
L278:
	;
	v1769 = int32(0) - v1766
	goto L280
L279:
	;
	v1769 = v1766
	goto L280
L280:
	;
	v1770 = v1730 + v1769
	v1773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770+int32(34))), 0, 4)))
	if v1773 == int32(-251658241) {
		goto L281
	} else {
		goto L282
	}
L281:
	;
	v1776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 0, 4)))
	if v1776 == v1735 {
		goto L277
	} else {
		goto L284
	}
L282:
	;
	goto L283
L283:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1730)), 0, 4))) = v1735
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1730)), 34, 4))) = int32(-251658241)
	v1783 = v1735 << (uint(int32(4)) % 32)
	v1785 = v1783 + int32(18742016)
	v1786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1785)), 888, 4)))
	v1787 = v1730 + v1786
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1787)), 0, 4))) = int32(0)
	v1790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1785)), 880, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1787)), 4, 4))) = v1790
	v1793 = v1783 + int32(18742892)
	if v1790 != 0 {
		goto L286
	} else {
		goto L287
	}
L284:
	;
	goto L283
L285:
	;
	goto L238
L286:
	;
	v1794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1793)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1790+v1794)), 0, 4))) = v1730
	goto L288
L287:
	;
	goto L288
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1793)), 4, 4))) = v1730
	v1798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1793)), 8, 4)))
	if v1798 == int32(0) {
		goto L289
	} else {
		goto L290
	}
L289:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1793)), 8, 4))) = v1730
	goto L291
L290:
	;
	goto L291
L291:
	;
	v1802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1793)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1793)), 0, 4))) = v1802 + int32(1)
	goto L285
L292:
	;
	__phi1730 = int32(-2048) << (uint(v1735) % 32) & v1730
	__phi1735 = v1735 + int32(1)
	v1730 = __phi1730
	v1735 = __phi1735
	goto L272
L293:
	;
	goto L238
L294:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L295:
	;
	if v1444 != 0 {
		goto L298
	} else {
		goto L299
	}
L296:
	;
	goto L297
L297:
	;
	if v1683 != 0 {
		v1875 = v1683
		goto L236
	} else {
		goto L303
	}
L298:
	;
	v1861 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	goto L300
L299:
	;
	goto L300
L300:
	;
	v1863 = int32(0)
	v1864 = base.AtomicRmwSub32(m, v1239, v1863, int32(-2147483648))
	if v1683 == v1863 {
		goto L99
	} else {
		goto L301
	}
L301:
	;
	F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, v1683)
	mBase = m.M
	v1868 = m.ExcPending
	if v1868 != 0 {
		goto L97
	} else {
		goto L302
	}
L302:
	;
	goto L99
L303:
	;
	v1869 = F__ZN10buf_pool_t8allocateEv(m)
	mBase = m.M
	v1870 = m.ExcPending
	if v1870 != 0 {
		goto L97
	} else {
		goto L304
	}
L304:
	;
	if v1869 != 0 {
		v1875 = v1869
		goto L236
	} else {
		goto L305
	}
L305:
	;
	v2362 = int32(0)
	goto L181
L306:
	;
	v1910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742036, 0, 4)))
	if base.Ui32(v1169) < base.Ui32(v1910) {
		v2362 = v1875
		goto L181
	} else {
		goto L307
	}
L307:
	;
	v1913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v1913 != 0 {
		goto L308
	} else {
		goto L309
	}
L308:
	;
	v1914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875)), 168, 4)))
	base.MemoryCopy(m, v1914, v1906, v1913)
	goto L310
L309:
	;
	goto L310
L310:
	;
	F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, v1457)
	mBase = m.M
	v1917 = m.ExcPending
	if v1917 != 0 {
		goto L97
	} else {
		goto L311
	}
L311:
	;
	v1918 = m.G0
	v1919 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875)), 28, 2))))
	v1920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875)), 24, 4)))
	v1921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875)), 168, 4)))
	goto L312
L312:
	;
	v1926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875+int32(36))), 0, 4)))
	goto L316
L313:
	;
	goto L333
L315:
	;
	v1931 = v1875 + int32(60)
	v1934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 4)))
	if v1934 == int32(0) {
		goto L320
	} else {
		goto L321
	}
L316:
	;
	goto L318
L318:
	;
	goto L315
L319:
	;
	goto L313
L320:
	;
	goto L319
L321:
	;
	v1937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 12, 4)))
	if v1937 == int32(0) {
		goto L320
	} else {
		goto L322
	}
L322:
	;
	v1941 = v1875 + int32(72)
	goto L323
L323:
	;
	v1945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1941)), 0, 4)))
	v1949 = base.AtomicRmwCmpxchg32(m, v1941, int32(0), v1945, v1945|int32(-2147483648))
	if v1945 != v1949 {
		goto L323
	} else {
		goto L325
	}
L324:
	;
	v1952 = v1875 + int32(68)
	goto L326
L325:
	;
	goto L324
L326:
	;
	v1956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952)), 0, 4)))
	v1960 = base.AtomicRmwCmpxchg32(m, v1952, int32(0), v1956, v1956+int32(1))
	if v1956 != v1960 {
		goto L326
	} else {
		goto L328
	}
L327:
	;
	v1962 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v1952, v1962)
	mBase = m.M
	v1964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1941)), 0, 4)))
	if v1964&v1962 == int32(0) {
		goto L320
	} else {
		goto L329
	}
L328:
	;
	goto L327
L329:
	;
	v1970 = v1964
	goto L330
L330:
	;
	F___wait(m, v1941, int32(0), v1970)
	mBase = m.M
	v1974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1941)), 0, 4)))
	if v1974&int32(2147483647) != 0 {
		v1970 = v1974
		goto L330
	} else {
		goto L332
	}
L331:
	;
	goto L320
L332:
	;
	goto L331
L333:
	;
	v1985 = v1875 + int32(108)
	v1988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1985)), 0, 4)))
	if v1988 == int32(0) {
		goto L337
	} else {
		goto L338
	}
L334:
	;
	goto L350
L336:
	;
	goto L334
L337:
	;
	goto L336
L338:
	;
	v1991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1985)), 12, 4)))
	if v1991 == int32(0) {
		goto L337
	} else {
		goto L339
	}
L339:
	;
	v1995 = v1875 + int32(120)
	goto L340
L340:
	;
	v1999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1995)), 0, 4)))
	v2003 = base.AtomicRmwCmpxchg32(m, v1995, int32(0), v1999, v1999|int32(-2147483648))
	if v1999 != v2003 {
		goto L340
	} else {
		goto L342
	}
L341:
	;
	v2006 = v1875 + int32(116)
	goto L343
L342:
	;
	goto L341
L343:
	;
	v2010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2006)), 0, 4)))
	v2014 = base.AtomicRmwCmpxchg32(m, v2006, int32(0), v2010, v2010+int32(1))
	if v2010 != v2014 {
		goto L343
	} else {
		goto L345
	}
L344:
	;
	v2016 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v2006, v2016)
	mBase = m.M
	v2018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1995)), 0, 4)))
	if v2018&v2016 == int32(0) {
		goto L337
	} else {
		goto L346
	}
L345:
	;
	goto L344
L346:
	;
	v2024 = v2018
	goto L347
L347:
	;
	F___wait(m, v1995, int32(0), v2024)
	mBase = m.M
	v2028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1995)), 0, 4)))
	if v2028&int32(2147483647) != 0 {
		v2024 = v2028
		goto L347
	} else {
		goto L349
	}
L348:
	;
	goto L337
L349:
	;
	goto L348
L350:
	;
	v2038 = F__ZN10buf_page_tC2ERKS_(m, v1875, v1169)
	mBase = m.M
	v2039 = m.ExcPending
	if v2039 != 0 {
		goto L352
	} else {
		goto L353
	}
L351:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875)), 28, 2))) = uint16(v1919)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875)), 24, 4))) = v1920
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875)), 168, 4))) = v1921
	if v1444 != 0 {
		goto L356
	} else {
		goto L357
	}
L352:
	;
	m.ExcPending = 0
	m.G0 = v1918
	F__ZSt9terminatev(m)
	mBase = m.M
	v2045 = m.ExcPending
	if v2045 != 0 {
		goto L97
	} else {
		goto L354
	}
L353:
	;
	goto L351
L354:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L355:
	;
	v2056 = m.G0
	v2058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742840, 0, 4)))
	if v1169 == v2058 {
		goto L362
	} else {
		goto L363
	}
L356:
	;
	F__Z32buf_flush_relocate_on_flush_listP10buf_page_tS0_(m, v1169, v1875)
	mBase = m.M
	v2050 = m.ExcPending
	if v2050 != 0 {
		goto L97
	} else {
		goto L359
	}
L357:
	;
	goto L358
L358:
	;
	v2053 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v1169, int32(16), 8))), uint64(v2053))
	goto L355
L359:
	;
	v2052 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	goto L355
L360:
	;
	v2150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4)))
	if v1169 == v2150 {
		goto L401
	} else {
		goto L402
	}
L361:
	;
	if v2084 != 0 {
		goto L384
	} else {
		goto L385
	}
L362:
	;
	v2061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2058)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742840, 0, 4))) = v2061
	goto L364
L363:
	;
	goto L364
L364:
	;
	v2064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742848, 0, 4)))
	if v2064 == v1169 {
		goto L365
	} else {
		goto L366
	}
L365:
	;
	v2067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2064)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742848, 0, 4))) = v2067
	goto L367
L366:
	;
	goto L367
L367:
	;
	v2070 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	if v2070 == int32(0) {
		goto L369
	} else {
		goto L370
	}
L368:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L369:
	;
	goto L372
L370:
	;
	goto L371
L371:
	;
	v2084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 192, 4)))
	v2086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742864, 0, 4)))
	v2087 = v1169 + v2086
	v2088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 4, 4)))
	if v2088 != 0 {
		goto L378
	} else {
		goto L379
	}
L372:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v2077 = m.ExcPending
	if v2077 != 0 {
		goto L374
	} else {
		goto L375
	}
L374:
	;
	m.ExcPending = 0
	m.G0 = v2056
	F__ZSt9terminatev(m)
	mBase = m.M
	v2083 = m.ExcPending
	if v2083 != 0 {
		goto L97
	} else {
		goto L376
	}
L375:
	;
	goto L368
L376:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L377:
	;
	if v2095 != 0 {
		goto L381
	} else {
		goto L382
	}
L378:
	;
	v2090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2088+v2086)), 0, 4))) = v2090
	v2095 = v2090
	goto L377
L379:
	;
	goto L380
L380:
	;
	v2093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742860, 0, 4))) = v2093
	v2095 = v2093
	goto L377
L381:
	;
	v2098 = v2095 + v2086
	goto L383
L382:
	;
	v2098 = int32(18742852)
	goto L383
L383:
	;
	v2099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2098)), 4, 4))) = v2099
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 0, 8))) = int64(0)
	v2103 = int32(18742852)
	v2105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4))) = v2105 - int32(1)
	goto L361
L384:
	;
	v2109 = int32(18742852)
	v2112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 12, 4)))
	v2113 = v1875 + v2112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2113)), 0, 4))) = v2084
	v2115 = v2084 + v2112
	v2116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2115)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2113)), 4, 4))) = v2116
	if v2116 != 0 {
		goto L388
	} else {
		goto L389
	}
L385:
	;
	goto L386
L386:
	;
	v2129 = int32(18742852)
	v2131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 12, 4)))
	v2132 = v1875 + v2131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2132)), 0, 4))) = int32(0)
	v2135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2132)), 4, 4))) = v2135
	if v2135 != 0 {
		goto L395
	} else {
		goto L396
	}
L387:
	;
	goto L360
L388:
	;
	v2118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2116+v2118)), 0, 4))) = v1875
	goto L390
L389:
	;
	goto L390
L390:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2115)), 4, 4))) = v1875
	v2122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 8, 4)))
	if v2084 == v2122 {
		goto L391
	} else {
		goto L392
	}
L391:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 8, 4))) = v1875
	goto L393
L392:
	;
	goto L393
L393:
	;
	v2125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4))) = v2125 + int32(1)
	goto L387
L394:
	;
	goto L360
L395:
	;
	v2137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2135+v2137)), 0, 4))) = v1875
	goto L397
L396:
	;
	goto L397
L397:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 4, 4))) = v1875
	v2141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 8, 4)))
	if v2141 == int32(0) {
		goto L398
	} else {
		goto L399
	}
L398:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 8, 4))) = v1875
	goto L400
L399:
	;
	goto L400
L400:
	;
	v2145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4))) = v2145 + int32(1)
	goto L394
L401:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4))) = v1875
	goto L403
L402:
	;
	goto L403
L403:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 8, 4))) = int32(0)
	v2173 = v1237
	goto L404
L404:
	;
	v2190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2173)), 0, 4)))
	if v1169 != v2190 {
		v2173 = v2190 + int32(8)
		goto L404
	} else {
		goto L406
	}
L405:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2173)), 0, 4))) = v1875
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 0, 8))) = int64(-1)
	v2197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 172, 4)))
	if v2197 == int32(0) {
		goto L407
	} else {
		goto L408
	}
L406:
	;
	goto L405
L407:
	;
	v2247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875)), 24, 4)))
	v2249 = v2247 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875)), 24, 4))) = v2249
	if v2249 == int32(0) {
		goto L427
	} else {
		goto L428
	}
L408:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 172, 4))) = int32(0)
	v2202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 200, 4)))
	F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m, int32(18742876), v1169)
	mBase = m.M
	v2205 = m.ExcPending
	if v2205 != 0 {
		goto L97
	} else {
		goto L409
	}
L409:
	;
	if v2202 != 0 {
		goto L410
	} else {
		goto L411
	}
L410:
	;
	v2206 = int32(18742876)
	v2209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 12, 4)))
	v2210 = v1875 + v2209
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2210)), 0, 4))) = v2202
	v2212 = v2202 + v2209
	v2213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2212)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2210)), 4, 4))) = v2213
	if v2213 != 0 {
		goto L414
	} else {
		goto L415
	}
L411:
	;
	goto L412
L412:
	;
	v2226 = int32(18742876)
	v2228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 12, 4)))
	v2229 = v1875 + v2228
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2229)), 0, 4))) = int32(0)
	v2232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2229)), 4, 4))) = v2232
	if v2232 != 0 {
		goto L421
	} else {
		goto L422
	}
L413:
	;
	goto L407
L414:
	;
	v2215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213+v2215)), 0, 4))) = v1875
	goto L416
L415:
	;
	goto L416
L416:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2212)), 4, 4))) = v1875
	v2219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 8, 4)))
	if v2202 == v2219 {
		goto L417
	} else {
		goto L418
	}
L417:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 8, 4))) = v1875
	goto L419
L418:
	;
	goto L419
L419:
	;
	v2222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 0, 4))) = v2222 + int32(1)
	goto L413
L420:
	;
	goto L407
L421:
	;
	v2234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2232+v2234)), 0, 4))) = v1875
	goto L423
L422:
	;
	goto L423
L423:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 4, 4))) = v1875
	v2238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 8, 4)))
	if v2238 == int32(0) {
		goto L424
	} else {
		goto L425
	}
L424:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 8, 4))) = v1875
	goto L426
L425:
	;
	goto L426
L426:
	;
	v2242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 0, 4))) = v2242 + int32(1)
	goto L420
L427:
	;
	v2253 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875)), 28, 2))))
	v2255 = v2253 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875)), 28, 2))) = uint16(v2255)
	goto L429
L428:
	;
	goto L429
L429:
	;
	v2258 = int32(0)
	v2259 = base.AtomicRmwSub32(m, v1239, v2258, int32(-2147483648))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1169, int32(180), 4))), uint32(v2258))
	v2264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742768, 0, 4)))
	v2265 = v1169 + v2264
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2265)), 4, 4))) = v2258
	v2269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742764, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2265)), 0, 4))) = v2269
	if v2269 != 0 {
		goto L430
	} else {
		goto L431
	}
L430:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2269+v2264)), 4, 4))) = v1169
	goto L432
L431:
	;
	goto L432
L432:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742764, 0, 4))) = v1169
	v2276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742760, 0, 4)))
	if v2276 == int32(0) {
		goto L433
	} else {
		goto L434
	}
L433:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742760, 0, 4))) = v1169
	goto L435
L434:
	;
	goto L435
L435:
	;
	v2281 = int32(18742756)
	v2283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742756, 0, 4)))
	v2284 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742756, 0, 4))) = v2283 + v2284
	v2287 = int32(18742032)
	v2289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4)))
	v2291 = v2289 - v2284
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4))) = v2291
	if v2291 == int32(0) {
		goto L99
	} else {
		goto L436
	}
L436:
	;
	v2295 = F__ZN10buf_pool_t8allocateEv(m)
	mBase = m.M
	v2296 = m.ExcPending
	if v2296 != 0 {
		goto L97
	} else {
		goto L437
	}
L437:
	;
	v2401 = v2295
	goto L180
L438:
	;
	F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, v1157)
	mBase = m.M
	v2298 = m.ExcPending
	if v2298 != 0 {
		goto L97
	} else {
		goto L441
	}
L439:
	;
	goto L440
L440:
	;
	v2299 = int32(1)
	v2301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	v2304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4)))
	if v2304 != 0 {
		goto L443
	} else {
		goto L444
	}
L441:
	;
	goto L440
L442:
	;
	v2643 = v2358
	goto L94
L443:
	;
	v2305 = v2301
	goto L445
L444:
	;
	v2305 = v2299
	goto L445
L445:
	;
	if v2305 == int32(0) {
		v2358 = v2299
		goto L442
	} else {
		goto L446
	}
L446:
	;
	v2309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
	v2312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4)))
	v2314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742756, 0, 4)))
	v2318 = base.I32_div_u_s(v2312-(v2304+v2314), int32(20))
	if base.Ui32(v2309+v2301) < base.Ui32(v2318) {
		v2358 = v2299
		goto L442
	} else {
		goto L447
	}
L447:
	;
	v2321 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	v2324 = base.AtomicLoad32_8u(m, int32(18742752), int32(0))
	if v2324 != int32(1) {
		goto L448
	} else {
		goto L449
	}
L448:
	;
	v2337 = int32(0)
	base.AtomicStore32_8(m, int32(18742744), v2337, v2337)
	v2341 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	F__ZN10buf_pool_t19page_cleaner_wakeupEb(m, int32(1))
	mBase = m.M
	v2344 = m.ExcPending
	if v2344 != 0 {
		goto L97
	} else {
		goto L451
	}
L449:
	;
	v2328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4)))
	if v2328 != 0 {
		goto L448
	} else {
		goto L450
	}
L450:
	;
	v2330 = int32(0)
	base.AtomicStore32_8(m, int32(18742752), v2330, v2330)
	v2334 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	v2643 = int32(1)
	goto L94
L451:
	;
	v2348 = F___pthread_cond_timedwait(m, int32(18742696), int32(18742528), int32(0))
	mBase = m.M
	goto L452
L452:
	;
	v2350 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	v2352 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	v2354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4)))
	if v2354 == int32(0) {
		goto L99
	} else {
		goto L453
	}
L453:
	;
	v2358 = int32(0)
	goto L442
L454:
	;
	v2394 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	goto L456
L455:
	;
	goto L456
L456:
	;
	v2397 = base.AtomicRmwSub32(m, v1239, int32(0), int32(-2147483648))
	v1157 = v2362
	v1169 = v1201
	goto L178
L457:
	;
	v2436 = int32(18742848)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742848, 0, 4))) = v1201
	v2438 = int32(18742272)
	v2439 = F___pthread_mutex_unlock(m, v2438)
	mBase = m.M
	v2441 = F___pthread_mutex_lock(m, v2438)
	mBase = m.M
	v2443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742848, 0, 4)))
	v1157 = v2401
	v1169 = v2443
	v1182 = v2433
	goto L178
L458:
	;
	v2551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742760, 0, 4)))
	if v2551 != 0 {
		goto L460
	} else {
		goto L461
	}
L459:
	;
	v2562 = int32(18742504)
	v2564 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18742504, 0, 8)))
	if base.Ui64(v2534) < base.Ui64(v2564) {
		goto L467
	} else {
		goto L468
	}
L460:
	;
	F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m, int32(18742756), v2551)
	mBase = m.M
	v2554 = m.ExcPending
	if v2554 != 0 {
		goto L97
	} else {
		goto L463
	}
L461:
	;
	goto L462
L462:
	;
	goto L459
L463:
	;
	v2555 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2551)), 24, 4))))
	v2556 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2551)), 28, 2))))
	v2559 = v2555 | v2556<<(uint(int64(32))%64)
	if base.Ui64(v2559) < base.Ui64(v2534) {
		goto L464
	} else {
		goto L465
	}
L464:
	;
	v2561 = v2534
	goto L466
L465:
	;
	v2561 = v2559
	goto L466
L466:
	;
	v2534 = v2561
	goto L458
L467:
	;
	v2566 = v2564
	goto L469
L468:
	;
	v2566 = v2534
	goto L469
L469:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18742504, 0, 8))) = v2566
	v2643 = int32(-1)
	goto L94
L470:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L471:
	;
	if v2643 == int32(-1) {
		v2783 = v600
		v2785 = v602
		v2787 = v604
		v2788 = v605
		v2794 = v611
		v2798 = v615
		v2800 = v617
		goto L21
	} else {
		goto L474
	}
L472:
	;
	goto L473
L473:
	;
	v2646 = F_thd_kill_level(m, v592)
	mBase = m.M
	v2647 = m.ExcPending
	if v2647 != 0 {
		v4902 = v600
		goto L4
	} else {
		goto L475
	}
L474:
	;
	v2659 = v600
	goto L83
L475:
	;
	if v2646 == int32(0) {
		v591 = v668
		v603 = v669
		goto L81
	} else {
		goto L476
	}
L476:
	;
	v2659 = v600
	goto L83
L477:
	;
	v2727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742760, 0, 4)))
	if v2727 != 0 {
		goto L479
	} else {
		goto L480
	}
L478:
	;
	v2762 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	F_my_printf_error(m, int32(1221), int32(8671014), int32(64), int32(0))
	mBase = m.M
	v2768 = m.ExcPending
	if v2768 != 0 {
		v4902 = v2659
		goto L4
	} else {
		goto L491
	}
L479:
	;
	F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m, int32(18742756), v2727)
	mBase = m.M
	v2730 = m.ExcPending
	if v2730 != 0 {
		v4902 = v2659
		goto L4
	} else {
		goto L482
	}
L480:
	;
	goto L481
L481:
	;
	goto L478
L482:
	;
	v2731 = int32(18742772)
	v2734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 12, 4)))
	v2735 = v2727 + v2734
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2735)), 4, 4))) = int32(0)
	v2738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2735)), 0, 4))) = v2738
	if v2738 != 0 {
		goto L484
	} else {
		goto L485
	}
L483:
	;
	F__ZN8sux_lockI14ssux_lock_implILb1EEE4initEv(m, v2727+int32(32))
	mBase = m.M
	v2754 = m.ExcPending
	if v2754 != 0 {
		v4902 = v2659
		goto L4
	} else {
		goto L490
	}
L484:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2738+v2734)), 4, 4))) = v2727
	goto L486
L485:
	;
	goto L486
L486:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 8, 4))) = v2727
	v2743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 4, 4)))
	if v2743 == int32(0) {
		goto L487
	} else {
		goto L488
	}
L487:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 4, 4))) = v2727
	goto L489
L488:
	;
	goto L489
L489:
	;
	v2747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4))) = v2747 + int32(1)
	goto L483
L490:
	;
	v2755 = int32(0)
	base.AtomicStore32_16(m, v2727, int32(212), v2755)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v2727, int32(216), 4))), uint32(v2755))
	goto L477
L491:
	;
	if v605 != 0 {
		goto L492
	} else {
		goto L493
	}
L492:
	;
	F__ZN7btr_sea6enableEb(m, int32(1))
	mBase = m.M
	v2771 = m.ExcPending
	if v2771 != 0 {
		v4902 = v2659
		goto L4
	} else {
		goto L495
	}
L493:
	;
	goto L494
L494:
	;
	v2773 = F___pthread_mutex_lock(m, int32(27406416))
	mBase = m.M
	v4942 = v2659
	goto L1
L495:
	;
	goto L494
L496:
	;
	v2817 = int32(1)
	v2818 = int32(base.Ui32(v2785)>>(uint(int32(5))%32)) - v2817
	v2821 = int32(base.Ui32(v2818)>>(uint(v2817)%32)) | v2818
	v2824 = int32(base.Ui32(v2821)>>(uint(int32(2))%32)) | v2821
	v2827 = int32(base.Ui32(v2824)>>(uint(int32(4))%32)) | v2824
	v2830 = int32(base.Ui32(v2827)>>(uint(int32(8))%32)) | v2827
	v2838 = int32(base.Ui32(v2830)>>(uint(int32(16))%32)) | v2830 + v2817
	goto L498
L497:
	;
	v2838 = int32(64)
	goto L498
L498:
	;
	v2839 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742144), int32(0), 4))), uint32(v2838))
	v2842 = v2787 - v2794
	v2844 = base.AtomicRmwAdd32(m, v2839, int32(27549892), v2842)
	if v2842 <= v2839 {
		goto L499
	} else {
		goto L500
	}
L499:
	;
	v2847 = int32(0)
	v2850 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742044, 0, 4))) = v2787
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742040), int32(0), 4))), uint32(v2787))
	v2858 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742308), int32(0), 4)))))
	v2860 = base.I32_div_u_s(v2858, int32(15))
	v2863 = v2858 + v2860 + int32(1)
	if v2863 != 0 {
		goto L502
	} else {
		goto L503
	}
L500:
	;
	goto L501
L501:
	;
	v3170 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v3171 = int32(1)
	if base.B2i32(base.Ui32(v2785<<(uint(v3171)%32)) < base.Ui32(v2800))|base.B2i32(base.Ui32(v2800<<(uint(v3171)%32)) < base.Ui32(v2785)) != 0 {
		goto L536
	} else {
		goto L537
	}
L502:
	;
	v2867 = v2847
	goto L505
L503:
	;
	goto L504
L504:
	;
	goto L531
L505:
	;
	v2899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742312, 0, 4)))
	v2902 = v2899 + v2867<<(uint(int32(2))%32)
	v2903 = int32(0)
	v2906 = base.AtomicRmwCmpxchg32(m, v2902, v2903, v2903, int32(-2147483648))
	if v2906 == v2903 {
		goto L507
	} else {
		goto L508
	}
L506:
	;
	goto L504
L507:
	;
	v3085 = base.AtomicRmwSub32(m, v2902, int32(0), int32(-2147483648))
	v3087 = v2867 + int32(16)
	if base.Ui32(v3087) < base.Ui32(v2863) {
		v2867 = v3087
		goto L505
	} else {
		goto L530
	}
L508:
	;
	v2911 = base.AtomicRmwOr32(m, v2902, int32(0), int32(1073741824))
	v2913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744948, 0, 4)))
	v2916 = v2913
	goto L509
L509:
	;
	if v2916 != 0 {
		goto L511
	} else {
		goto L512
	}
L510:
	;
	goto L521
L511:
	;
	v2948 = int32(1073741824)
	v2951 = base.AtomicRmwCmpxchg32(m, v2902, int32(0), v2948, int32(-2147483648))
	v2953 = base.B2i32(v2951 == v2948)
	if v2951 == v2948 {
		goto L514
	} else {
		goto L515
	}
L512:
	;
	goto L513
L513:
	;
	goto L510
L514:
	;
	if v2951 == v2948 {
		goto L507
	} else {
		goto L517
	}
L515:
	;
	if v2951&int32(1073741824) != 0 {
		goto L514
	} else {
		goto L516
	}
L516:
	;
	v2958 = base.AtomicRmwOr32(m, v2902, int32(0), int32(1073741824))
	goto L514
L517:
	;
	v2963 = int32(-200)
	goto L518
L518:
	;
	v2997 = v2963 + int32(10)
	if v2997 != 0 {
		v2963 = v2997
		goto L518
	} else {
		goto L520
	}
L519:
	;
	v2916 = v2916 - int32(1)
	goto L509
L520:
	;
	goto L519
L521:
	;
	goto L523
L522:
	;
	goto L507
L523:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L524
L524:
	;
	v3036 = int32(1073741824)
	v3039 = base.AtomicRmwCmpxchg32(m, v2902, int32(0), v3036, int32(-2147483648))
	v3041 = base.B2i32(v3039 == v3036)
	if v3039 == v3036 {
		goto L526
	} else {
		goto L527
	}
L526:
	;
	if v3041 == int32(0) {
		goto L521
	} else {
		goto L529
	}
L527:
	;
	if v3039&int32(1073741824) != 0 {
		goto L526
	} else {
		goto L528
	}
L528:
	;
	v3046 = base.AtomicRmwOr32(m, v2902, int32(0), int32(1073741824))
	goto L526
L529:
	;
	goto L522
L530:
	;
	goto L506
L531:
	;
	v3124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 4)))
	v3126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919120, 0, 4)))
	F_my_virtual_mem_decommit(m, v2847-v2842)
	mBase = m.M
	v3128 = m.ExcPending
	if v3128 != 0 {
		goto L533
	} else {
		goto L534
	}
L532:
	;
	goto L501
L533:
	;
	m.ExcPending = 0
	m.G0 = v2850
	F__ZSt9terminatev(m)
	mBase = m.M
	v3134 = m.ExcPending
	if v3134 != 0 {
		v4902 = v2783
		goto L4
	} else {
		goto L535
	}
L534:
	;
	goto L532
L535:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L536:
	;
	F__Z21sql_print_informationPKcz(m, int32(8492560), int32(0))
	mBase = m.M
	v3181 = m.ExcPending
	if v3181 != 0 {
		v4902 = v2783
		goto L4
	} else {
		goto L539
	}
L537:
	;
	goto L538
L538:
	;
	if v2788 != 0 {
		goto L788
	} else {
		goto L789
	}
L539:
	;
	v3184 = v2785 * int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18743112, 0, 4))) = v3184
	v3186 = m.G0
	goto L540
L540:
	;
	v3189 = int32(0)
	v3193 = base.AtomicRmwCmpxchg32(m, int32(27587584), v3189, v3189, int32(2147483647))
	goto L544
L541:
	;
	if v3193 != 0 {
		goto L547
	} else {
		goto L548
	}
L543:
	;
	goto L541
L544:
	;
	goto L546
L546:
	;
	goto L543
L547:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(27587584))
	mBase = m.M
	v3200 = m.ExcPending
	if v3200 != 0 {
		v4902 = v2783
		goto L4
	} else {
		goto L550
	}
L548:
	;
	goto L549
L549:
	;
	goto L551
L550:
	;
	goto L549
L551:
	;
	F__ZN10lock_sys_t10hash_table6resizeEm(m, int32(27587688), v3184)
	mBase = m.M
	v3203 = m.ExcPending
	if v3203 != 0 {
		goto L553
	} else {
		goto L554
	}
L552:
	;
	goto L573
L553:
	;
	v3210 = int32(m.ExcTag)
	v3211 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3186
	goto L557
L554:
	;
	F__ZN10lock_sys_t10hash_table6resizeEm(m, int32(27587696), v3184)
	mBase = m.M
	v3206 = m.ExcPending
	if v3206 != 0 {
		goto L553
	} else {
		goto L555
	}
L555:
	;
	F__ZN10lock_sys_t10hash_table6resizeEm(m, int32(27587704), v3184)
	mBase = m.M
	v3209 = m.ExcPending
	if v3209 != 0 {
		goto L553
	} else {
		goto L556
	}
L556:
	;
	goto L552
L557:
	;
	v3214 = int32(27587584)
	goto L561
L558:
	;
	{
		m.ExcTag = uint32(v3210)
		m.ExcVals[0] = uint64(v3211)
		m.ExcPending = 1
	}
	v4902 = v2783
	goto L4
L560:
	;
	goto L558
L561:
	;
	v3224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v3225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v3226 = int32(1)
	v3230 = v3225 & int32(2147483647)
	if v3230 != v3226 {
		goto L563
	} else {
		goto L564
	}
L562:
	;
	if v3237 != 0 {
		goto L570
	} else {
		goto L571
	}
L563:
	;
	v3233 = v3225 - v3226
	goto L565
L564:
	;
	v3233 = int32(0)
	goto L565
L565:
	;
	if v3230 != int32(2147483647) {
		goto L566
	} else {
		goto L567
	}
L566:
	;
	v3237 = v3233
	goto L568
L567:
	;
	v3237 = int32(0)
	goto L568
L568:
	;
	v3239 = base.AtomicRmwCmpxchg32(m, v3214, int32(0), v3225, v3237)
	if v3239 != v3225 {
		goto L561
	} else {
		goto L569
	}
L569:
	;
	goto L562
L570:
	;
	goto L560
L571:
	;
	v3241 = int32(0)
	if base.B2i32(v3224 == v3241)&base.B2i32(v3241 <= v3225) != 0 {
		goto L570
	} else {
		goto L572
	}
L572:
	;
	F___wasilibc_futex_wake_wasix(m, v3214, v3230)
	mBase = m.M
	goto L570
L573:
	;
	v3251 = int32(27587584)
	goto L577
L574:
	;
	goto L589
L576:
	;
	goto L574
L577:
	;
	v3261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v3262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v3263 = int32(1)
	v3267 = v3262 & int32(2147483647)
	if v3267 != v3263 {
		goto L579
	} else {
		goto L580
	}
L578:
	;
	if v3274 != 0 {
		goto L586
	} else {
		goto L587
	}
L579:
	;
	v3270 = v3262 - v3263
	goto L581
L580:
	;
	v3270 = int32(0)
	goto L581
L581:
	;
	if v3267 != int32(2147483647) {
		goto L582
	} else {
		goto L583
	}
L582:
	;
	v3274 = v3270
	goto L584
L583:
	;
	v3274 = int32(0)
	goto L584
L584:
	;
	v3276 = base.AtomicRmwCmpxchg32(m, v3251, int32(0), v3262, v3274)
	if v3276 != v3262 {
		goto L577
	} else {
		goto L585
	}
L585:
	;
	goto L578
L586:
	;
	goto L576
L587:
	;
	v3278 = int32(0)
	if base.B2i32(v3261 == v3278)&base.B2i32(v3278 <= v3262) != 0 {
		goto L586
	} else {
		goto L588
	}
L588:
	;
	F___wasilibc_futex_wake_wasix(m, v3251, v3267)
	mBase = m.M
	goto L586
L589:
	;
	v3290 = int32(0)
	v3294 = base.AtomicRmwCmpxchg32(m, int32(18741824), v3290, v3290, int32(2147483647))
	goto L593
L590:
	;
	if v3294 != 0 {
		goto L596
	} else {
		goto L597
	}
L592:
	;
	goto L590
L593:
	;
	goto L595
L595:
	;
	goto L592
L596:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v3300 = m.ExcPending
	if v3300 != 0 {
		v4902 = v2783
		goto L4
	} else {
		goto L599
	}
L597:
	;
	goto L598
L598:
	;
	v3302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741860, 0, 4)))
	if v3302 == int32(0) {
		goto L601
	} else {
		goto L602
	}
L599:
	;
	goto L598
L600:
	;
	v3316 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741860, 0, 4))) = v3316
	v3319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741868, 0, 4)))
	if v3319 == v3316 {
		goto L605
	} else {
		goto L606
	}
L601:
	;
	F_dlfree(m, v3302)
	mBase = m.M
	goto L600
L602:
	;
	v3306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3306 == int32(0) {
		goto L601
	} else {
		goto L603
	}
L603:
	;
	v3310 = F_malloc_usable_size(m, v3302)
	mBase = m.M
	v3313 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3310))
	goto L601
L604:
	;
	v3333 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741868, 0, 4))) = v3333
	v3336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741948, 0, 4)))
	if v3336 == v3333 {
		goto L609
	} else {
		goto L610
	}
L605:
	;
	F_dlfree(m, v3319)
	mBase = m.M
	goto L604
L606:
	;
	v3323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3323 == int32(0) {
		goto L605
	} else {
		goto L607
	}
L607:
	;
	v3327 = F_malloc_usable_size(m, v3319)
	mBase = m.M
	v3330 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3327))
	goto L605
L608:
	;
	v3350 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741948, 0, 4))) = v3350
	v3355 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742040), int32(0), 4)))))
	v3362 = int32(base.Ui32(v3355)>>(uint(int32(11))%32)) + int32(100)
	v3364 = int32(1)
	goto L613
L609:
	;
	F_dlfree(m, v3336)
	mBase = m.M
	goto L608
L610:
	;
	v3340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3340 == int32(0) {
		goto L609
	} else {
		goto L611
	}
L611:
	;
	v3344 = F_malloc_usable_size(m, v3336)
	mBase = m.M
	v3347 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3344))
	goto L609
L612:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741856, 0, 4))) = v3426
	v3430 = v3426 << (uint(int32(2)) % 32)
	v3431 = F___wrap_calloc(m, int32(1), v3430)
	mBase = m.M
	v3432 = m.ExcPending
	if v3432 != 0 {
		v4902 = v2783
		goto L4
	} else {
		goto L636
	}
L613:
	;
	v3369 = v3364 << (uint(int32(1)) % 32)
	if base.Ui32(v3369) < base.Ui32(v3362) {
		v3364 = v3369
		goto L613
	} else {
		goto L615
	}
L614:
	;
	v3371 = base.F64_convert_i32_u(v3362)
	if base.F64_gt(base.F64_mul(base.F64_convert_i32_u(v3364), float64(1.05)), v3371) != 0 {
		goto L616
	} else {
		goto L617
	}
L615:
	;
	goto L614
L616:
	;
	v3379 = base.I32_trunc_sat_f64_u(base.F64_mul(v3371, float64(1.0412321)))
	goto L618
L617:
	;
	v3379 = v3362
	goto L618
L618:
	;
	v3380 = base.F64_convert_i32_u(v3379)
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(v3369), float64(0.95)), v3380) != 0 {
		goto L619
	} else {
		goto L620
	}
L619:
	;
	v3388 = base.I32_trunc_sat_f64_u(base.F64_mul(v3380, float64(1.1131347)))
	goto L621
L620:
	;
	v3388 = v3379
	goto L621
L621:
	;
	if base.Ui32(v3369-int32(20)) < base.Ui32(v3388) {
		goto L622
	} else {
		goto L623
	}
L622:
	;
	v3394 = v3388 + int32(30)
	goto L624
L623:
	;
	v3394 = v3388
	goto L624
L624:
	;
	v3398 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(v3394), float64(1.0132677)))
	if base.Ui32(v3398) < base.Ui32(int32(4)) {
		goto L625
	} else {
		goto L626
	}
L625:
	;
	v3426 = v3398
	goto L612
L626:
	;
	goto L627
L627:
	;
	v3402 = v3398
	goto L628
L628:
	;
	v3406 = int32(2)
	goto L631
L629:
	;
	v3426 = int32(0)
	goto L612
L630:
	;
	v3418 = v3402 + int32(1)
	if base.Ui32(int32(3)) < base.Ui32(v3418) {
		v3402 = v3418
		goto L628
	} else {
		goto L635
	}
L631:
	;
	v3410 = base.I32_rem_u_s(v3402, v3406)
	if v3410 == int32(0) {
		goto L630
	} else {
		goto L633
	}
L632:
	;
	v3426 = v3402
	goto L612
L633:
	;
	v3414 = v3406 + int32(1)
	if base.Ui32(v3414*v3414) <= base.Ui32(v3402) {
		v3406 = v3414
		goto L631
	} else {
		goto L634
	}
L634:
	;
	goto L632
L635:
	;
	goto L629
L636:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741864, 0, 4))) = v3426
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741860, 0, 4))) = v3431
	v3438 = F___wrap_calloc(m, int32(1), v3430)
	mBase = m.M
	v3439 = m.ExcPending
	if v3439 != 0 {
		v4902 = v2783
		goto L4
	} else {
		goto L637
	}
L637:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741944, 0, 4))) = v3426
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741868, 0, 4))) = v3438
	v3446 = F___wrap_calloc(m, int32(1), v3430)
	mBase = m.M
	v3447 = m.ExcPending
	if v3447 != 0 {
		v4902 = v2783
		goto L4
	} else {
		goto L638
	}
L638:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741948, 0, 4))) = v3446
	v3450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741904, 0, 4)))
	if v3450 != 0 {
		goto L639
	} else {
		goto L640
	}
L639:
	;
	v3453 = v3450
	goto L642
L640:
	;
	goto L641
L641:
	;
	v4126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741920, 0, 4)))
	if v4126 != 0 {
		goto L704
	} else {
		goto L705
	}
L642:
	;
	goto L644
L643:
	;
	goto L641
L644:
	;
	v3486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3453)), 12, 4)))
	v3487 = F_strlen(m, v3486)
	mBase = m.M
	v3493 = base.I64_extend_i32_u(int32(-1))
	v3494 = v3486 + v3487
	v3498 = (v3486 + int32(15)) & int32(-16)
	if base.Ui32(v3494) < base.Ui32(v3498) {
		goto L649
	} else {
		goto L650
	}
L645:
	;
	v3915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741860, 0, 4)))
	v3917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741856, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3453)), 16, 4))) = int32(0)
	v3920 = base.I32_rem_u_s(base.I32_wrap_i64(v3905)^int32(-1), v3917)
	v3923 = v3915 + v3920<<(uint(int32(2))%32)
	v3924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3923)), 0, 4)))
	if v3924 != 0 {
		goto L691
	} else {
		goto L692
	}
L647:
	;
	goto L645
L648:
	;
	v3602 = v3494 - v3598
	if int32(16) <= v3602 {
		goto L666
	} else {
		goto L667
	}
L649:
	;
	v3598 = v3486
	v3599 = v3493
	goto L648
L650:
	;
	goto L651
L651:
	;
	if v3486 == v3498 {
		goto L652
	} else {
		goto L653
	}
L652:
	;
	v3598 = v3486
	v3599 = v3493
	goto L648
L653:
	;
	goto L654
L654:
	;
	v3501 = int32(0)
	v3504 = (v3501 - v3486) & int32(3)
	if v3504 == v3501 {
		goto L656
	} else {
		goto L657
	}
L655:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v3486-v3498) {
		v3598 = v3498
		v3599 = v3531
		goto L648
	} else {
		goto L662
	}
L656:
	;
	v3528 = v3486
	v3531 = v3493
	goto L655
L657:
	;
	goto L658
L658:
	;
	v3507 = v3486
	v3510 = v3493
	v3511 = v3504
	goto L659
L659:
	;
	v3513 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3507)), 0, 1))))
	v3520 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v3513^v3510&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v3523 = v3520 ^ int64(base.Ui64(v3510)>>(uint(int64(8))%64))
	v3524 = int32(1)
	v3525 = v3507 + v3524
	v3527 = v3511 - v3524
	if v3527 != 0 {
		v3507 = v3525
		v3510 = v3523
		v3511 = v3527
		goto L659
	} else {
		goto L661
	}
L660:
	;
	v3528 = v3525
	v3531 = v3523
	goto L655
L661:
	;
	goto L660
L662:
	;
	v3537 = v3528
	v3540 = v3531
	goto L663
L663:
	;
	v3543 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3537)), 0, 1))))
	v3544 = int64(255)
	v3548 = int32(2)
	v3550 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v3543^v3540&v3544)<<(uint(v3548)%32))), 16323072, 4))))
	v3551 = int64(8)
	v3553 = v3550 ^ int64(base.Ui64(v3540)>>(uint(v3551)%64))
	v3558 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3537+int32(1))), 0, 1))))
	v3565 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v3558^v3553&v3544)<<(uint(v3548)%32))), 16323072, 4))))
	v3566 = int64(base.Ui64(v3553)>>(uint(v3551)%64)) ^ v3565
	v3571 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3537+v3548)), 0, 1))))
	v3578 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v3571^v3566&v3544)<<(uint(v3548)%32))), 16323072, 4))))
	v3579 = int64(base.Ui64(v3566)>>(uint(v3551)%64)) ^ v3578
	v3584 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3537+int32(3))), 0, 1))))
	v3591 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v3584^v3579&v3544)<<(uint(v3548)%32))), 16323072, 4))))
	v3592 = int64(base.Ui64(v3579)>>(uint(v3551)%64)) ^ v3591
	v3594 = v3537 + int32(4)
	if v3594 != v3498 {
		v3537 = v3594
		v3540 = v3592
		goto L663
	} else {
		goto L665
	}
L664:
	;
	v3598 = v3498
	v3599 = v3592
	goto L648
L665:
	;
	goto L664
L666:
	;
	v3607 = base.I32_wrap_i64(v3599)
	v3609 = v3598
	v3611 = v3494 - v3598
	goto L669
L667:
	;
	v3728 = v3598
	v3729 = v3599
	v3730 = v3602
	goto L668
L668:
	;
	if int32(8) <= v3730 {
		goto L672
	} else {
		goto L673
	}
L669:
	;
	v3615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3609+int32(12))), 0, 4)))
	v3618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3609+int32(8))), 0, 4)))
	v3621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3609+int32(4))), 0, 4)))
	v3622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3609)), 0, 4)))
	v3623 = v3622 ^ v3607
	v3624 = int32(6)
	v3626 = int32(1020)
	v3628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3623)>>(uint(v3624)%32))&v3626)), 16325120, 4)))
	v3629 = int32(255)
	v3631 = int32(2)
	v3633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3623&v3629<<(uint(v3631)%32))), 16324096, 4)))
	v3635 = int32(14)
	v3639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3623)>>(uint(v3635)%32))&v3626)), 16326144, 4)))
	v3641 = int32(22)
	v3645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3623)>>(uint(v3641)%32))&v3626)), 16323072, 4)))
	v3647 = v3621 ^ (v3628 ^ v3633 ^ v3639 ^ v3645)
	v3652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3647)>>(uint(v3624)%32))&v3626)), 16325120, 4)))
	v3657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3647&v3629<<(uint(v3631)%32))), 16324096, 4)))
	v3663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3647)>>(uint(v3635)%32))&v3626)), 16326144, 4)))
	v3669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3647)>>(uint(v3641)%32))&v3626)), 16323072, 4)))
	v3671 = v3618 ^ (v3652 ^ v3657 ^ v3663 ^ v3669)
	v3676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3671)>>(uint(v3624)%32))&v3626)), 16325120, 4)))
	v3681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3671&v3629<<(uint(v3631)%32))), 16324096, 4)))
	v3687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3671)>>(uint(v3635)%32))&v3626)), 16326144, 4)))
	v3693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3671)>>(uint(v3641)%32))&v3626)), 16323072, 4)))
	v3695 = v3615 ^ (v3676 ^ v3681 ^ v3687 ^ v3693)
	v3700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3695)>>(uint(v3624)%32))&v3626)), 16325120, 4)))
	v3705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3695&v3629<<(uint(v3631)%32))), 16324096, 4)))
	v3711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3695)>>(uint(v3635)%32))&v3626)), 16326144, 4)))
	v3717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3695)>>(uint(v3641)%32))&v3626)), 16323072, 4)))
	v3718 = v3700 ^ v3705 ^ v3711 ^ v3717
	v3719 = int32(16)
	v3720 = v3609 + v3719
	v3722 = v3611 - v3719
	if int32(15) < v3722 {
		v3607 = v3718
		v3609 = v3720
		v3611 = v3722
		goto L669
	} else {
		goto L671
	}
L670:
	;
	v3728 = v3720
	v3729 = base.I64_extend_i32_u(v3718)
	v3730 = v3722
	goto L668
L671:
	;
	goto L670
L672:
	;
	v3736 = base.I32_wrap_i64(v3729)
	v3738 = v3728
	v3740 = v3494 - v3728
	goto L675
L673:
	;
	v3803 = v3728
	v3804 = v3729
	goto L674
L674:
	;
	if v3803 == v3494 {
		v3905 = v3804
		goto L678
	} else {
		goto L679
	}
L675:
	;
	v3744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3738+int32(4))), 0, 4)))
	v3745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3738)), 0, 4)))
	v3746 = v3745 ^ v3736
	v3747 = int32(6)
	v3749 = int32(1020)
	v3751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3746)>>(uint(v3747)%32))&v3749)), 16325120, 4)))
	v3752 = int32(255)
	v3754 = int32(2)
	v3756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3746&v3752<<(uint(v3754)%32))), 16324096, 4)))
	v3758 = int32(14)
	v3762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3746)>>(uint(v3758)%32))&v3749)), 16326144, 4)))
	v3764 = int32(22)
	v3768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3746)>>(uint(v3764)%32))&v3749)), 16323072, 4)))
	v3770 = v3744 ^ (v3751 ^ v3756 ^ v3762 ^ v3768)
	v3775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3770)>>(uint(v3747)%32))&v3749)), 16325120, 4)))
	v3780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3770&v3752<<(uint(v3754)%32))), 16324096, 4)))
	v3786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3770)>>(uint(v3758)%32))&v3749)), 16326144, 4)))
	v3792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v3770)>>(uint(v3764)%32))&v3749)), 16323072, 4)))
	v3793 = v3775 ^ v3780 ^ v3786 ^ v3792
	v3794 = int32(8)
	v3795 = v3738 + v3794
	v3797 = v3740 - v3794
	if int32(7) < v3797 {
		v3736 = v3793
		v3738 = v3795
		v3740 = v3797
		goto L675
	} else {
		goto L677
	}
L676:
	;
	v3803 = v3795
	v3804 = base.I64_extend_i32_u(v3793)
	goto L674
L677:
	;
	goto L676
L678:
	;
	goto L647
L679:
	;
	v3810 = (v3494 - v3803) & int32(3)
	if v3810 == int32(0) {
		goto L681
	} else {
		goto L682
	}
L680:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v3803-v3494) {
		v3905 = v3837
		goto L678
	} else {
		goto L687
	}
L681:
	;
	v3834 = v3803
	v3837 = v3804
	goto L680
L682:
	;
	goto L683
L683:
	;
	v3813 = v3803
	v3816 = v3804
	v3817 = v3810
	goto L684
L684:
	;
	v3819 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3813)), 0, 1))))
	v3826 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v3819^v3816&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v3829 = v3826 ^ int64(base.Ui64(v3816)>>(uint(int64(8))%64))
	v3830 = int32(1)
	v3831 = v3813 + v3830
	v3833 = v3817 - v3830
	if v3833 != 0 {
		v3813 = v3831
		v3816 = v3829
		v3817 = v3833
		goto L684
	} else {
		goto L686
	}
L685:
	;
	v3834 = v3831
	v3837 = v3829
	goto L680
L686:
	;
	goto L685
L687:
	;
	v3843 = v3834
	v3846 = v3837
	goto L688
L688:
	;
	v3849 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3843)), 0, 1))))
	v3850 = int64(255)
	v3854 = int32(2)
	v3856 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v3849^v3846&v3850)<<(uint(v3854)%32))), 16323072, 4))))
	v3857 = int64(8)
	v3859 = v3856 ^ int64(base.Ui64(v3846)>>(uint(v3857)%64))
	v3864 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3843+int32(1))), 0, 1))))
	v3871 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v3864^v3859&v3850)<<(uint(v3854)%32))), 16323072, 4))))
	v3872 = int64(base.Ui64(v3859)>>(uint(v3857)%64)) ^ v3871
	v3877 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3843+v3854)), 0, 1))))
	v3884 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v3877^v3872&v3850)<<(uint(v3854)%32))), 16323072, 4))))
	v3885 = int64(base.Ui64(v3872)>>(uint(v3857)%64)) ^ v3884
	v3890 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3843+int32(3))), 0, 1))))
	v3897 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v3890^v3885&v3850)<<(uint(v3854)%32))), 16323072, 4))))
	v3898 = int64(base.Ui64(v3885)>>(uint(v3857)%64)) ^ v3897
	v3900 = v3843 + int32(4)
	if v3900 != v3494 {
		v3843 = v3900
		v3846 = v3898
		goto L688
	} else {
		goto L690
	}
L689:
	;
	v3905 = v3898
	goto L678
L690:
	;
	goto L689
L691:
	;
	v3926 = v3924
	goto L694
L692:
	;
	v3996 = v3923
	goto L693
L693:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3996)), 0, 4))) = v3453
	v3999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741868, 0, 4)))
	v4001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741864, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3453)), 8, 4))) = int32(0)
	v4004 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3453)), 0, 8)))
	v4012 = base.I32_rem_u_s(base.I32_wrap_i64(v4004)*int32(31)+base.I32_wrap_i64(int64(base.Ui64(v4004)>>(uint(int64(32))%64))), v4001)
	v4015 = v3999 + v4012<<(uint(int32(2))%32)
	v4016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4015)), 0, 4)))
	if v4016 != 0 {
		goto L697
	} else {
		goto L698
	}
L694:
	;
	v3959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3926)), 16, 4)))
	if v3959 != 0 {
		v3926 = v3959
		goto L694
	} else {
		goto L696
	}
L695:
	;
	v3996 = v3926 + int32(16)
	goto L693
L696:
	;
	goto L695
L697:
	;
	v4018 = v4016
	goto L700
L698:
	;
	v4088 = v4015
	goto L699
L699:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4088)), 0, 4))) = v3453
	v4090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3453)), 156, 4)))
	if v4090 != 0 {
		v3453 = v4090
		goto L642
	} else {
		goto L703
	}
L700:
	;
	v4051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4018)), 8, 4)))
	if v4051 != 0 {
		v4018 = v4051
		goto L700
	} else {
		goto L702
	}
L701:
	;
	v4088 = v4018 + int32(8)
	goto L699
L702:
	;
	goto L701
L703:
	;
	goto L643
L704:
	;
	v4129 = v4126
	goto L707
L705:
	;
	goto L706
L706:
	;
	goto L772
L707:
	;
	v4161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4129)), 36, 4)))
	goto L709
L708:
	;
	goto L706
L709:
	;
	v4163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4129)), 12, 4)))
	v4164 = F_strlen(m, v4163)
	mBase = m.M
	v4170 = base.I64_extend_i32_u(int32(-1))
	v4171 = v4163 + v4164
	v4175 = (v4163 + int32(15)) & int32(-16)
	if base.Ui32(v4171) < base.Ui32(v4175) {
		goto L714
	} else {
		goto L715
	}
L710:
	;
	if v4161&int32(16384) != 0 {
		goto L756
	} else {
		goto L757
	}
L712:
	;
	goto L710
L713:
	;
	v4279 = v4171 - v4275
	if int32(16) <= v4279 {
		goto L731
	} else {
		goto L732
	}
L714:
	;
	v4275 = v4163
	v4276 = v4170
	goto L713
L715:
	;
	goto L716
L716:
	;
	if v4163 == v4175 {
		goto L717
	} else {
		goto L718
	}
L717:
	;
	v4275 = v4163
	v4276 = v4170
	goto L713
L718:
	;
	goto L719
L719:
	;
	v4178 = int32(0)
	v4181 = (v4178 - v4163) & int32(3)
	if v4181 == v4178 {
		goto L721
	} else {
		goto L722
	}
L720:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v4163-v4175) {
		v4275 = v4175
		v4276 = v4208
		goto L713
	} else {
		goto L727
	}
L721:
	;
	v4205 = v4163
	v4208 = v4170
	goto L720
L722:
	;
	goto L723
L723:
	;
	v4184 = v4163
	v4187 = v4170
	v4188 = v4181
	goto L724
L724:
	;
	v4190 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4184)), 0, 1))))
	v4197 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v4190^v4187&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v4200 = v4197 ^ int64(base.Ui64(v4187)>>(uint(int64(8))%64))
	v4201 = int32(1)
	v4202 = v4184 + v4201
	v4204 = v4188 - v4201
	if v4204 != 0 {
		v4184 = v4202
		v4187 = v4200
		v4188 = v4204
		goto L724
	} else {
		goto L726
	}
L725:
	;
	v4205 = v4202
	v4208 = v4200
	goto L720
L726:
	;
	goto L725
L727:
	;
	v4214 = v4205
	v4217 = v4208
	goto L728
L728:
	;
	v4220 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4214)), 0, 1))))
	v4221 = int64(255)
	v4225 = int32(2)
	v4227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v4220^v4217&v4221)<<(uint(v4225)%32))), 16323072, 4))))
	v4228 = int64(8)
	v4230 = v4227 ^ int64(base.Ui64(v4217)>>(uint(v4228)%64))
	v4235 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4214+int32(1))), 0, 1))))
	v4242 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v4235^v4230&v4221)<<(uint(v4225)%32))), 16323072, 4))))
	v4243 = int64(base.Ui64(v4230)>>(uint(v4228)%64)) ^ v4242
	v4248 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4214+v4225)), 0, 1))))
	v4255 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v4248^v4243&v4221)<<(uint(v4225)%32))), 16323072, 4))))
	v4256 = int64(base.Ui64(v4243)>>(uint(v4228)%64)) ^ v4255
	v4261 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4214+int32(3))), 0, 1))))
	v4268 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v4261^v4256&v4221)<<(uint(v4225)%32))), 16323072, 4))))
	v4269 = int64(base.Ui64(v4256)>>(uint(v4228)%64)) ^ v4268
	v4271 = v4214 + int32(4)
	if v4271 != v4175 {
		v4214 = v4271
		v4217 = v4269
		goto L728
	} else {
		goto L730
	}
L729:
	;
	v4275 = v4175
	v4276 = v4269
	goto L713
L730:
	;
	goto L729
L731:
	;
	v4284 = base.I32_wrap_i64(v4276)
	v4286 = v4275
	v4288 = v4171 - v4275
	goto L734
L732:
	;
	v4405 = v4275
	v4406 = v4276
	v4407 = v4279
	goto L733
L733:
	;
	if int32(8) <= v4407 {
		goto L737
	} else {
		goto L738
	}
L734:
	;
	v4292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4286+int32(12))), 0, 4)))
	v4295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4286+int32(8))), 0, 4)))
	v4298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4286+int32(4))), 0, 4)))
	v4299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4286)), 0, 4)))
	v4300 = v4299 ^ v4284
	v4301 = int32(6)
	v4303 = int32(1020)
	v4305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4300)>>(uint(v4301)%32))&v4303)), 16325120, 4)))
	v4306 = int32(255)
	v4308 = int32(2)
	v4310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4300&v4306<<(uint(v4308)%32))), 16324096, 4)))
	v4312 = int32(14)
	v4316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4300)>>(uint(v4312)%32))&v4303)), 16326144, 4)))
	v4318 = int32(22)
	v4322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4300)>>(uint(v4318)%32))&v4303)), 16323072, 4)))
	v4324 = v4298 ^ (v4305 ^ v4310 ^ v4316 ^ v4322)
	v4329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4324)>>(uint(v4301)%32))&v4303)), 16325120, 4)))
	v4334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4324&v4306<<(uint(v4308)%32))), 16324096, 4)))
	v4340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4324)>>(uint(v4312)%32))&v4303)), 16326144, 4)))
	v4346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4324)>>(uint(v4318)%32))&v4303)), 16323072, 4)))
	v4348 = v4295 ^ (v4329 ^ v4334 ^ v4340 ^ v4346)
	v4353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4348)>>(uint(v4301)%32))&v4303)), 16325120, 4)))
	v4358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4348&v4306<<(uint(v4308)%32))), 16324096, 4)))
	v4364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4348)>>(uint(v4312)%32))&v4303)), 16326144, 4)))
	v4370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4348)>>(uint(v4318)%32))&v4303)), 16323072, 4)))
	v4372 = v4292 ^ (v4353 ^ v4358 ^ v4364 ^ v4370)
	v4377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4372)>>(uint(v4301)%32))&v4303)), 16325120, 4)))
	v4382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4372&v4306<<(uint(v4308)%32))), 16324096, 4)))
	v4388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4372)>>(uint(v4312)%32))&v4303)), 16326144, 4)))
	v4394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4372)>>(uint(v4318)%32))&v4303)), 16323072, 4)))
	v4395 = v4377 ^ v4382 ^ v4388 ^ v4394
	v4396 = int32(16)
	v4397 = v4286 + v4396
	v4399 = v4288 - v4396
	if int32(15) < v4399 {
		v4284 = v4395
		v4286 = v4397
		v4288 = v4399
		goto L734
	} else {
		goto L736
	}
L735:
	;
	v4405 = v4397
	v4406 = base.I64_extend_i32_u(v4395)
	v4407 = v4399
	goto L733
L736:
	;
	goto L735
L737:
	;
	v4413 = base.I32_wrap_i64(v4406)
	v4415 = v4405
	v4417 = v4171 - v4405
	goto L740
L738:
	;
	v4480 = v4405
	v4481 = v4406
	goto L739
L739:
	;
	if v4480 == v4171 {
		v4582 = v4481
		goto L743
	} else {
		goto L744
	}
L740:
	;
	v4421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4415+int32(4))), 0, 4)))
	v4422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4415)), 0, 4)))
	v4423 = v4422 ^ v4413
	v4424 = int32(6)
	v4426 = int32(1020)
	v4428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4423)>>(uint(v4424)%32))&v4426)), 16325120, 4)))
	v4429 = int32(255)
	v4431 = int32(2)
	v4433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4423&v4429<<(uint(v4431)%32))), 16324096, 4)))
	v4435 = int32(14)
	v4439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4423)>>(uint(v4435)%32))&v4426)), 16326144, 4)))
	v4441 = int32(22)
	v4445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4423)>>(uint(v4441)%32))&v4426)), 16323072, 4)))
	v4447 = v4421 ^ (v4428 ^ v4433 ^ v4439 ^ v4445)
	v4452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4447)>>(uint(v4424)%32))&v4426)), 16325120, 4)))
	v4457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4447&v4429<<(uint(v4431)%32))), 16324096, 4)))
	v4463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4447)>>(uint(v4435)%32))&v4426)), 16326144, 4)))
	v4469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v4447)>>(uint(v4441)%32))&v4426)), 16323072, 4)))
	v4470 = v4452 ^ v4457 ^ v4463 ^ v4469
	v4471 = int32(8)
	v4472 = v4415 + v4471
	v4474 = v4417 - v4471
	if int32(7) < v4474 {
		v4413 = v4470
		v4415 = v4472
		v4417 = v4474
		goto L740
	} else {
		goto L742
	}
L741:
	;
	v4480 = v4472
	v4481 = base.I64_extend_i32_u(v4470)
	goto L739
L742:
	;
	goto L741
L743:
	;
	goto L712
L744:
	;
	v4487 = (v4171 - v4480) & int32(3)
	if v4487 == int32(0) {
		goto L746
	} else {
		goto L747
	}
L745:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v4480-v4171) {
		v4582 = v4514
		goto L743
	} else {
		goto L752
	}
L746:
	;
	v4511 = v4480
	v4514 = v4481
	goto L745
L747:
	;
	goto L748
L748:
	;
	v4490 = v4480
	v4493 = v4481
	v4494 = v4487
	goto L749
L749:
	;
	v4496 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4490)), 0, 1))))
	v4503 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v4496^v4493&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v4506 = v4503 ^ int64(base.Ui64(v4493)>>(uint(int64(8))%64))
	v4507 = int32(1)
	v4508 = v4490 + v4507
	v4510 = v4494 - v4507
	if v4510 != 0 {
		v4490 = v4508
		v4493 = v4506
		v4494 = v4510
		goto L749
	} else {
		goto L751
	}
L750:
	;
	v4511 = v4508
	v4514 = v4506
	goto L745
L751:
	;
	goto L750
L752:
	;
	v4520 = v4511
	v4523 = v4514
	goto L753
L753:
	;
	v4526 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4520)), 0, 1))))
	v4527 = int64(255)
	v4531 = int32(2)
	v4533 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v4526^v4523&v4527)<<(uint(v4531)%32))), 16323072, 4))))
	v4534 = int64(8)
	v4536 = v4533 ^ int64(base.Ui64(v4523)>>(uint(v4534)%64))
	v4541 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4520+int32(1))), 0, 1))))
	v4548 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v4541^v4536&v4527)<<(uint(v4531)%32))), 16323072, 4))))
	v4549 = int64(base.Ui64(v4536)>>(uint(v4534)%64)) ^ v4548
	v4554 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4520+v4531)), 0, 1))))
	v4561 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v4554^v4549&v4527)<<(uint(v4531)%32))), 16323072, 4))))
	v4562 = int64(base.Ui64(v4549)>>(uint(v4534)%64)) ^ v4561
	v4567 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4520+int32(3))), 0, 1))))
	v4574 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v4567^v4562&v4527)<<(uint(v4531)%32))), 16323072, 4))))
	v4575 = int64(base.Ui64(v4562)>>(uint(v4534)%64)) ^ v4574
	v4577 = v4520 + int32(4)
	if v4577 != v4171 {
		v4520 = v4577
		v4523 = v4575
		goto L753
	} else {
		goto L755
	}
L754:
	;
	v4582 = v4575
	goto L743
L755:
	;
	goto L754
L756:
	;
	v4595 = int32(18741944)
	goto L758
L757:
	;
	v4595 = int32(18741864)
	goto L758
L758:
	;
	v4597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741860, 0, 4)))
	v4599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741856, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4129)), 16, 4))) = int32(0)
	v4602 = base.I32_rem_u_s(base.I32_wrap_i64(v4582)^int32(-1), v4599)
	v4605 = v4597 + v4602<<(uint(int32(2))%32)
	v4606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4605)), 0, 4)))
	if v4606 != 0 {
		goto L759
	} else {
		goto L760
	}
L759:
	;
	v4608 = v4606
	goto L762
L760:
	;
	v4678 = v4605
	goto L761
L761:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4678)), 0, 4))) = v4129
	v4680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4595)), 4, 4)))
	v4681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4595)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4129)), 8, 4))) = int32(0)
	v4684 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4129)), 0, 8)))
	v4692 = base.I32_rem_u_s(base.I32_wrap_i64(v4684)*int32(31)+base.I32_wrap_i64(int64(base.Ui64(v4684)>>(uint(int64(32))%64))), v4681)
	v4695 = v4680 + v4692<<(uint(int32(2))%32)
	v4696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4695)), 0, 4)))
	if v4696 != 0 {
		goto L765
	} else {
		goto L766
	}
L762:
	;
	v4641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4608)), 16, 4)))
	if v4641 != 0 {
		v4608 = v4641
		goto L762
	} else {
		goto L764
	}
L763:
	;
	v4678 = v4608 + int32(16)
	goto L761
L764:
	;
	goto L763
L765:
	;
	v4698 = v4696
	goto L768
L766:
	;
	v4768 = v4695
	goto L767
L767:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4768)), 0, 4))) = v4129
	v4770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4129)), 156, 4)))
	if v4770 != 0 {
		v4129 = v4770
		goto L707
	} else {
		goto L771
	}
L768:
	;
	v4731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4698)), 8, 4)))
	if v4731 != 0 {
		v4698 = v4731
		goto L768
	} else {
		goto L770
	}
L769:
	;
	v4768 = v4698 + int32(8)
	goto L767
L770:
	;
	goto L769
L771:
	;
	goto L708
L772:
	;
	v4805 = int32(18741824)
	goto L776
L773:
	;
	goto L538
L775:
	;
	goto L773
L776:
	;
	v4815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v4816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v4817 = int32(1)
	v4821 = v4816 & int32(2147483647)
	if v4821 != v4817 {
		goto L778
	} else {
		goto L779
	}
L777:
	;
	if v4828 != 0 {
		goto L785
	} else {
		goto L786
	}
L778:
	;
	v4824 = v4816 - v4817
	goto L780
L779:
	;
	v4824 = int32(0)
	goto L780
L780:
	;
	if v4821 != int32(2147483647) {
		goto L781
	} else {
		goto L782
	}
L781:
	;
	v4828 = v4824
	goto L783
L782:
	;
	v4828 = int32(0)
	goto L783
L783:
	;
	v4830 = base.AtomicRmwCmpxchg32(m, v4805, int32(0), v4816, v4828)
	if v4830 != v4816 {
		goto L776
	} else {
		goto L784
	}
L784:
	;
	goto L777
L785:
	;
	goto L775
L786:
	;
	v4832 = int32(0)
	if base.B2i32(v4815 == v4832)&base.B2i32(v4832 <= v4816) != 0 {
		goto L785
	} else {
		goto L787
	}
L787:
	;
	F___wasilibc_futex_wake_wasix(m, v4805, v4821)
	mBase = m.M
	goto L785
L788:
	;
	F__ZN7btr_sea6enableEb(m, int32(1))
	mBase = m.M
	v4877 = m.ExcPending
	if v4877 != 0 {
		v4902 = v2783
		goto L4
	} else {
		goto L791
	}
L789:
	;
	goto L790
L790:
	;
	if v2798 != 0 {
		goto L792
	} else {
		goto L793
	}
L791:
	;
	goto L790
L792:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2783)), 28, 4))) = v2809
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2783)), 20, 4))) = v2785
	v4880 = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2783)), 24, 4))) = int32(base.Ui32(v2794) >> (uint(v4880) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2783)), 16, 4))) = int32(base.Ui32(v2787) >> (uint(v4880) % 32))
	F__Z21sql_print_informationPKcz(m, int32(8872967), v2783+int32(16))
	mBase = m.M
	v4890 = m.ExcPending
	if v4890 != 0 {
		v4902 = v2783
		goto L4
	} else {
		goto L795
	}
L793:
	;
	goto L794
L794:
	;
	v4892 = F___pthread_mutex_lock(m, int32(27406416))
	mBase = m.M
	goto L3
L795:
	;
	goto L794
L796:
	;
	return
L797:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL30mysql_derived_merge_for_insertP3THDP3LEXP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 664, 1))))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v9 = F__ZN10TABLE_LIST12init_derivedEP3THDb(m, l2, l0, int32(0))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v9 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(1)
L7:
	;
	goto L8
L8:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 481, 1))))
	if v15&int32(8) != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v18 = F__ZL21mysql_derived_prepareP3THDP3LEXP10TABLE_LIST(m, l0, l1, l2)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L4
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if v15&int32(16) != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	return v18
L13:
	;
	return int32(0)
L14:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if base.Ui32(v24-int32(71)) < base.Ui32(int32(2)) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 576, 1))))
	if v29 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	if v49 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L17:
	;
	v49 = v47
	goto L16
L18:
	;
	v32 = l2
	goto L21
L19:
	;
	goto L20
L20:
	;
	v47 = int32(0)
	goto L17
L21:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 244, 4)))
	if v33 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L20
L23:
	;
	v49 = int32(1)
	goto L16
L24:
	;
	goto L25
L25:
	;
	v37 = int32(1)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 320, 4)))
	if v39 != v37 {
		v47 = v37
		goto L17
	} else {
		goto L26
	}
L26:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 324, 4)))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 576, 1))))
	if v43 != 0 {
		v32 = v42
		goto L21
	} else {
		goto L27
	}
L27:
	;
	goto L22
L28:
	;
	v52 = F__ZN10TABLE_LIST24create_field_translationEP3THD(m, l2, l0)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L4
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 260, 4)))
	if v55 == int32(0) {
		goto L13
	} else {
		goto L32
	}
L31:
	;
	return v52
L32:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 224, 4)))
	v61 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 664, 1))) = uint8(v61)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 224, 4))) = v60
	goto L13
}
func F__ZL30partition_multi_range_key_initPvjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1772, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+v6<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v10
	return l0
}
func F__ZL30partition_multi_range_key_nextPvP18st_key_multi_range(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	if v5 != 0 {
		v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 52, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v6
		base.Simd_p_fx16(m, v5, l1)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v17
	} else {
	}
	return base.B2i32(v5 == int32(0))
}
func F__ZL31create_json_schema_media_stringP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v22 int32
	_ = v22
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(32))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
			base.Simd_p_v128_store(m, v7, int32(0), v3, v3__h)
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16750804)
		} else {
		}
		return v7
	}
}
func F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v256 int32
	_ = v256
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	v9 = m.G0
	goto L1
L1:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = v10 + int32(88)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if v19&int32(15) == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	if v160 != 0 {
		goto L51
	} else {
		goto L52
	}
L4:
	;
	goto L2
L5:
	;
	v25 = int32(10)
	v27 = base.AtomicRmwCmpxchg32(m, v12, int32(4), int32(0), v25)
	v160 = v27 & v25
	goto L4
L6:
	;
	goto L7
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v33 = v31 & int32(1073741823)
	v34 = m.G1
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(4))), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
	if v33 != v38 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v160 = v153
	goto L4
L9:
	;
	v153 = v147
	goto L8
L10:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v123
	v126 = v37 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v126
	v129 = v10 + int32(104)
	if v123 != v126 {
		goto L47
	} else {
		goto L48
	}
L11:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v110 == int32(0) {
		v120 = v107
		goto L10
	} else {
		goto L43
	}
L12:
	;
	v63 = int32(56)
	if v33 == int32(1073741822) {
		v147 = v63
		goto L9
	} else {
		goto L19
	}
L13:
	;
	if v30&int32(8) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if v30&int32(3) != int32(1) {
		goto L12
	} else {
		goto L17
	}
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if int32(0) <= v44 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(0)
	v107 = v31 & int32(1073741824)
	goto L11
L17:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v56) {
		v147 = int32(6)
		goto L9
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v56 + int32(1)
	v153 = int32(0)
	goto L8
L19:
	;
	if v33 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v30&int32(128) != 0 {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	if v31 == int32(0) {
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v153 = int32(10)
	goto L8
L24:
	;
	if v30&int32(4) != 0 {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 76, 4)))
	if v75 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v88 = v38
	goto L28
L28:
	;
	v93 = base.AtomicRmwCmpxchg32(m, v12, int32(4), v31, v88|v31&int32(1073741824))
	if v31 != v93 {
		goto L35
	} else {
		goto L36
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 76, 4))) = int32(-12)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4))) = v10 + int32(104)
	if v80 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v86 = v38 | int32(-2147483648)
	goto L34
L33:
	;
	v86 = v38
	goto L34
L34:
	;
	v88 = v86
	goto L28
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4))) = int32(0)
	v97 = int32(12)
	if v30&v97 == v97 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	if v30&int32(8) == int32(0) {
		v120 = v31
		goto L10
	} else {
		goto L42
	}
L38:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v101 != 0 {
		v147 = v63
		goto L9
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v153 = int32(10)
	goto L8
L41:
	;
	goto L40
L42:
	;
	v107 = v31
	goto L11
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4))) = int32(0)
	if v30&int32(4) != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v119 = int32(56)
	goto L46
L45:
	;
	v119 = int32(10)
	goto L46
L46:
	;
	v153 = v119
	goto L8
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123-int32(4))), 0, 4))) = v129
	goto L49
L48:
	;
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 72, 4))) = v129
	v135 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4))) = v135
	if v120 == v135 {
		v147 = v135
		goto L9
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(0)
	v147 = int32(62)
	goto L9
L51:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v12)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	goto L56
L54:
	;
	return
L55:
	;
	goto L53
L56:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v166&int32(8) == int32(0) {
		goto L60
	} else {
		goto L61
	}
L57:
	;
	goto L129
L58:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L54
	} else {
		goto L128
	}
L59:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 132, 4)))
	if v274 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L60:
	;
	F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb(m, l0, int32(1))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L58
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	if v166 != int32(12) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L59
L64:
	;
	F__ZL18lock_table_dequeueP9ib_lock_tb(m, l0, int32(1))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L58
	} else {
		goto L77
	}
L65:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1564, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1568, 4)))
	v179 = v177 << (uint(int32(2)) % 32)
	v181 = v179 - int32(4)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+v181)), 0, 4)))
	if l0 != v183 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v197 = v179
	goto L71
L67:
	;
	if v181 == int32(0) {
		goto L64
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v189 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1568, 4))) = (v177<<(uint(v189)%32) - int32(4)) >> (uint(v189) % 32)
	goto L64
L70:
	;
	goto L66
L71:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+(v176-int32(8)))), 0, 4)))
	if l0 != v205 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v176-int32(8))), 0, 4))) = int32(0)
	goto L64
L73:
	;
	v207 = int32(4)
	v208 = v197 - v207
	if v208 != v207 {
		v197 = v208
		goto L71
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	goto L72
L76:
	;
	goto L64
L77:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 1300, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 1304, 4)))
	if v228 != v229 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = int32(0)
	goto L59
L79:
	;
	v232 = v228
	goto L82
L80:
	;
	goto L81
L81:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8704429), int32(5114))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L58
	} else {
		goto L86
	}
L82:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	if v239 == l0 {
		goto L78
	} else {
		goto L84
	}
L83:
	;
	goto L81
L84:
	;
	v242 = v232 + int32(4)
	if v242 != v229 {
		v232 = v242
		goto L82
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L87:
	;
	v359 = base.AtomicLoad32_8u(m, v10, int32(192))
	if v359 == int32(1) {
		goto L115
	} else {
		goto L116
	}
L88:
	;
	v349 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v273, int32(128), 4))), uint32(v349))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 132, 4))) = v349
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v354 & int32(-257)
	goto L87
L89:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587780, 0, 4)))
	if v278 == int32(0) {
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v283 = v278
	v284 = int32(27587780)
	goto L91
L91:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 4)))
	v290 = base.B2i32(base.Ui32(v289) < base.Ui32(v274))
	if base.Ui32(v289) < base.Ui32(v274) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	if v291 == int32(27587780) {
		goto L88
	} else {
		goto L100
	}
L93:
	;
	v291 = v284
	goto L95
L94:
	;
	v291 = v283
	goto L95
L95:
	;
	if base.Ui32(v289) < base.Ui32(v274) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v294 = int32(4)
	goto L98
L97:
	;
	v294 = int32(0)
	goto L98
L98:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283+v294)), 0, 4)))
	if v296 != 0 {
		v283 = v296
		v284 = v291
		goto L91
	} else {
		goto L99
	}
L99:
	;
	goto L92
L100:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 16, 4)))
	if base.Ui32(v274) < base.Ui32(v299) {
		goto L88
	} else {
		goto L101
	}
L101:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4)))
	if v301 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587776, 0, 4)))
	if v291 == v330 {
		goto L112
	} else {
		goto L113
	}
L103:
	;
	v305 = v291
	goto L106
L104:
	;
	goto L105
L105:
	;
	v317 = v301
	goto L109
L106:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 8, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	if v305 != v312 {
		v305 = v311
		goto L106
	} else {
		goto L108
	}
L107:
	;
	v323 = v311
	goto L102
L108:
	;
	goto L107
L109:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4)))
	if v321 != 0 {
		v317 = v321
		goto L109
	} else {
		goto L111
	}
L110:
	;
	v323 = v317
	goto L102
L111:
	;
	goto L110
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587776, 0, 4))) = v323
	goto L114
L113:
	;
	goto L114
L114:
	;
	v334 = int32(27587784)
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587784, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587784, 0, 4))) = v336 - int32(1)
	F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_(m, v278, v291)
	mBase = m.M
	F___wrap_free(m, v291)
	mBase = m.M
	goto L88
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1496, 4))) = int32(16)
	goto L117
L116:
	;
	goto L117
L117:
	;
	v364 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 196, 4))) = v364
	v367 = v10 + int32(136)
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 4)))
	if v369 == v364 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	goto L57
L119:
	;
	v373 = F___private_cond_signal(m, v367, int32(1))
	mBase = m.M
	goto L118
L120:
	;
	goto L121
L121:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 12, 4)))
	if v374 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v376 = v10 + int32(144)
	goto L125
L123:
	;
	goto L124
L124:
	;
	goto L118
L125:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4)))
	v383 = base.AtomicRmwCmpxchg32(m, v376, int32(0), v379, v379+int32(1))
	if v379 != v383 {
		goto L125
	} else {
		goto L127
	}
L126:
	;
	F___wasilibc_futex_wake_wasix(m, v376, int32(1))
	mBase = m.M
	goto L124
L127:
	;
	goto L126
L128:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L129:
	;
	v407 = F___pthread_mutex_unlock(m, v12)
	mBase = m.M
	goto L130
L130:
	;
	return
}
func F__ZL31opt_look_for_col_in_cond_beforemmP11func_node_tP10sel_node_tmPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	if l2 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v14 = l2
	goto L7
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8795668), int32(8702402), int32(267))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L13
	} else {
		goto L35
	}
L5:
	;
	return v70
L6:
	;
	v45 = F__ZL37opt_look_for_col_in_comparison_beforemmP11func_node_tP10sel_node_tmPm(m, l0, l1, v14, l3, l4, l5)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L13
	} else {
		goto L19
	}
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v19 != int32(18) {
		goto L4
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	switch v22 - int32(263) {
	case 0:
		goto L10
	case 1:
		goto L12
	case 2:
		goto L11
	default:
		goto L6
	}
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4)))
	v38 = F__ZL31opt_look_for_col_in_cond_beforemmP11func_node_tP10sel_node_tmPm(m, l0, l1, v37, l3, l4, l5)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L13
	} else {
		goto L16
	}
L11:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8756874), int32(8702402), int32(269))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L13
	} else {
		goto L15
	}
L12:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8756941), int32(8702402), int32(268))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	if v38 != 0 {
		v70 = v38
		goto L5
	} else {
		goto L17
	}
L17:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(8))), 0, 4)))
	if v42 != 0 {
		v14 = v42
		goto L7
	} else {
		goto L18
	}
L18:
	;
	goto L8
L19:
	;
	if v45 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	return int32(0)
L21:
	;
	goto L22
L22:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 52, 4)))
	if v52 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v70 = v45
	goto L5
L24:
	;
	if v51 == int32(60) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	if v51 == int32(62) {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	return int32(0)
L28:
	;
	goto L29
L29:
	;
	if v51 != int32(267) {
		goto L23
	} else {
		goto L30
	}
L30:
	;
	v70 = int32(0)
	goto L5
L31:
	;
	return int32(0)
L32:
	;
	goto L33
L33:
	;
	if v51 == int32(266) {
		v70 = int32(0)
		goto L5
	} else {
		goto L34
	}
L34:
	;
	goto L23
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL32binlog_start_consistent_snapshotP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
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
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int64
	_ = v96
	var v99 int32
	_ = v99
	v4 = F__ZN3THD21binlog_setup_trx_dataEv(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v9 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v50 = int32(27471048)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	goto L19
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 232, 4)))
	m.T0[v14].(func(*base.Module, int32, int32))(m, v4+int32(680), v4+int32(1192))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	goto L10
L7:
	;
	goto L3
L8:
	;
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27470224, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1192, 8))) = v47
	goto L3
L9:
	;
	goto L8
L10:
	;
	v22 = v4 + int32(680)
	v23 = int32(27469708)
	v24 = int32(511)
	goto L13
L12:
	;
	v40 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v40)
	goto L9
L13:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v26)
	if v26 == int32(0) {
		goto L9
	} else {
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	v30 = int32(1)
	v31 = v22 + v30
	v35 = v24 - v30
	if v35 != 0 {
		v22 = v31
		v23 = v23 + v30
		v24 = v35
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	return int32(0)
L18:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471048, 0, 4)))
	v73 = l0 + v70<<(uint(int32(5))%32)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(12))), 7560, 4)))
	if v77 != 0 {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	v55 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v54 | v55
	v59 = v53 + int32(4)
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))))
	if v60 != v55 {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v54 | int32(8193)
	goto L18
L23:
	;
	goto L17
L24:
	;
	v79 = v73 + int32(7568)
	v80 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 1))) = uint8(v80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = v50
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v79
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471048, 40, 4)))
	v90 = v86 | base.B2i32(v87 == v80)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v90)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 44, 4)))
	if v93 == int32(-1) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 68, 8))) = v96
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 64, 4))) = v99
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 56, 8))) = int64(7235411361152596301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 52, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 44, 8))) = int64(85899345921)
	goto L27
L26:
	;
	goto L27
L27:
	;
	goto L23
}
func F__ZL32dict_index_remove_from_cache_lowP12dict_table_tP12dict_index_tm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int64
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int64
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int64
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v443 int64
	_ = v443
	var v455 int32
	_ = v455
	var v465 int32
	_ = v465
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v512 int32
	_ = v512
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v544 int64
	_ = v544
	var v546 int32
	_ = v546
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v580 int32
	_ = v580
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v605 int32
	_ = v605
	var v617 int32
	_ = v617
	var v624 int32
	_ = v624
	var v636 int32
	_ = v636
	var v641 int32
	_ = v641
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v654 int32
	_ = v654
	var v658 int32
	_ = v658
	var v662 int32
	_ = v662
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v696 int32
	_ = v696
	var v708 int32
	_ = v708
	var v714 int32
	_ = v714
	var v721 int32
	_ = v721
	var v729 int32
	_ = v729
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v744 int32
	_ = v744
	var v748 int32
	_ = v748
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v773 int32
	_ = v773
	var v777 int32
	_ = v777
	var v788 int32
	_ = v788
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v802 int32
	_ = v802
	var v806 int32
	_ = v806
	var v809 int32
	_ = v809
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v827 int32
	_ = v827
	var v831 int32
	_ = v831
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v856 int32
	_ = v856
	var v860 int32
	_ = v860
	var v864 int32
	_ = v864
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__Z12row_log_freeP9row_log_t(m, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v16 != 0 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	return
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = int32(0)
	goto L3
L6:
	;
	v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v465&int32(32) == int32(0) {
		goto L183
	} else {
		goto L184
	}
L7:
	;
	v455 = F___pthread_mutex_unlock(m, int32(27744980))
	mBase = m.M
	goto L6
L8:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619264, 0, 4)))
	if v63 == v111 {
		goto L42
	} else {
		goto L43
	}
L9:
	;
	v96 = v73
	goto L39
L10:
	;
	v18 = l0 + int32(88)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v20 = l1 + v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if v21 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	goto L12
L12:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L4
	} else {
		goto L38
	}
L13:
	;
	if v27 != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v19)), 0, 4))) = v23
	v27 = v23
	goto L13
L15:
	;
	goto L16
L16:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v25
	v27 = v25
	goto L13
L17:
	;
	v29 = v27 + v19
	goto L19
L18:
	;
	v29 = v18
	goto L19
L19:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v30
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = int64(0)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v34 - int32(1)
	if l2 != 0 {
		goto L6
	} else {
		goto L20
	}
L20:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 1))))
	if v39&int32(30) == int32(0) {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	v45 = F___pthread_mutex_lock(m, int32(27744980))
	mBase = m.M
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619268, 0, 4)))
	if v47 == int32(0) {
		goto L7
	} else {
		goto L22
	}
L22:
	;
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v55 = v47
	v56 = int32(27619268)
	goto L23
L23:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 8)))
	v62 = base.B2i32(base.Ui64(v61) < base.Ui64(v51))
	if base.Ui64(v61) < base.Ui64(v51) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v63 == int32(27619268) {
		goto L7
	} else {
		goto L32
	}
L25:
	;
	v63 = v56
	goto L27
L26:
	;
	v63 = v55
	goto L27
L27:
	;
	if base.Ui64(v61) < base.Ui64(v51) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v66 = int32(4)
	goto L30
L29:
	;
	v66 = int32(0)
	goto L30
L30:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v66)), 0, 4)))
	if v68 != 0 {
		v55 = v68
		v56 = v63
		goto L23
	} else {
		goto L31
	}
L31:
	;
	goto L24
L32:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 8)))
	if base.Ui64(v51) < base.Ui64(v71) {
		goto L7
	} else {
		goto L33
	}
L33:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	if v73 != 0 {
		goto L9
	} else {
		goto L34
	}
L34:
	;
	v77 = v63
	goto L35
L35:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	if v77 != v84 {
		v77 = v83
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v104 = v83
	goto L8
L37:
	;
	goto L36
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	if v100 != 0 {
		v96 = v100
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v104 = v96
	goto L8
L41:
	;
	goto L40
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619264, 0, 4))) = v104
	goto L44
L43:
	;
	goto L44
L44:
	;
	v115 = int32(27619272)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619272, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619272, 0, 4))) = v117 - int32(1)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	if v127 != 0 {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	if v63 == int32(0) {
		goto L180
	} else {
		goto L181
	}
L46:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	if v172 == v165 {
		goto L57
	} else {
		goto L58
	}
L47:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = v160
	v165 = v154
	v166 = v160
	v167 = v156
	v171 = int32(0)
	goto L46
L48:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	if v128 == int32(0) {
		v154 = v63
		v156 = v127
		goto L47
	} else {
		goto L51
	}
L49:
	;
	v142 = v63
	goto L50
L50:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	if v148 != 0 {
		v154 = v142
		v156 = v148
		goto L47
	} else {
		goto L55
	}
L51:
	;
	v134 = v128
	goto L52
L52:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	if v139 != 0 {
		v134 = v139
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v142 = v134
	goto L50
L54:
	;
	goto L53
L55:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 4)))
	v165 = v142
	v166 = v149
	v167 = int32(0)
	v171 = int32(1)
	goto L46
L56:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 1))))
	if v63 != v165 {
		goto L63
	} else {
		goto L64
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v167
	if v47 == v165 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4))) = v167
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v182 = v47
	v183 = v181
	goto L56
L60:
	;
	v182 = v167
	v183 = int32(0)
	goto L56
L61:
	;
	goto L62
L62:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4)))
	v182 = v47
	v183 = v178
	goto L56
L63:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4))) = v186
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	if v188 == v63 {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	v202 = v182
	goto L65
L65:
	;
	if v202 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L66:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))) = v192
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4))) = v165
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 4))) = v195
	if v195 != 0 {
		goto L70
	} else {
		goto L71
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4))) = v165
	goto L66
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4))) = v165
	goto L66
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))) = v165
	goto L72
L71:
	;
	goto L72
L72:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 1))) = uint8(v198)
	if v182 == v63 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v201 = v165
	goto L75
L74:
	;
	v201 = v182
	goto L75
L75:
	;
	v202 = v201
	goto L65
L76:
	;
	goto L45
L77:
	;
	if v184&int32(1) == int32(0) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	if v171 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v210 = v202
	v213 = v183
	goto L82
L80:
	;
	goto L81
L81:
	;
	v423 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 12, 1))) = uint8(v423)
	goto L76
L82:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 1))))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	if v220 != v213 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 8, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4)))
	if v413 == v418 {
		goto L176
	} else {
		goto L177
	}
L85:
	;
	if v218&int32(1) == int32(0) {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	goto L87
L87:
	;
	if v218&int32(1) == int32(0) {
		goto L133
	} else {
		goto L134
	}
L88:
	;
	v226 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 1))) = uint8(v226)
	v228 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 12, 1))) = uint8(v228)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4))) = v232
	if v232 != 0 {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	v247 = v210
	v250 = v213
	goto L90
L90:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	if v252 != 0 {
		goto L105
	} else {
		goto L106
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))) = v230
	goto L93
L92:
	;
	goto L93
L93:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4))) = v235
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	if v237 == v230 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 4))) = v231
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	if v210 == v243 {
		goto L98
	} else {
		goto L99
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4))) = v231
	goto L94
L96:
	;
	goto L97
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4))) = v231
	goto L94
L98:
	;
	v245 = v213
	goto L100
L99:
	;
	v245 = v210
	goto L100
L100:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4)))
	v247 = v245
	v250 = v246
	goto L90
L101:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 8, 4)))
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 12, 1))) = uint8(v295)
	v297 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 12, 1))) = uint8(v297)
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 12, 1))) = uint8(v297)
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 8, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4))) = v304
	if v304 != 0 {
		goto L126
	} else {
		goto L127
	}
L102:
	;
	v275 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 12, 1))) = uint8(v275)
	v277 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 12, 1))) = uint8(v277)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4))) = v280
	if v280 != 0 {
		goto L119
	} else {
		goto L120
	}
L103:
	;
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 12, 1))))
	if v271 == int32(1) {
		goto L102
	} else {
		goto L118
	}
L104:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4)))
	if v267 == int32(0) {
		goto L102
	} else {
		goto L117
	}
L105:
	;
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 12, 1))))
	if v253 != int32(1) {
		goto L104
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4)))
	if v256 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L107
L109:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 12, 1))))
	if v257 != int32(1) {
		v270 = v256
		goto L103
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v260 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 12, 1))) = uint8(v260)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4)))
	if v247 != v262 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	goto L111
L113:
	;
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 12, 1))))
	if v264 != 0 {
		v410 = v247
		v413 = v262
		goto L84
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v265 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 12, 1))) = uint8(v265)
	goto L45
L116:
	;
	goto L115
L117:
	;
	v270 = v267
	goto L103
L118:
	;
	v293 = v250
	goto L101
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 8, 4))) = v250
	goto L121
L120:
	;
	goto L121
L121:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 8, 4))) = v283
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	if v285 == v250 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 4))) = v250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4))) = v279
	v293 = v279
	goto L101
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = v279
	goto L122
L124:
	;
	goto L125
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v279
	goto L122
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 8, 4))) = v302
	goto L128
L127:
	;
	goto L128
L128:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 8, 4))) = v307
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4)))
	if v309 == v302 {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4))) = v302
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 8, 4))) = v303
	goto L45
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = v303
	goto L129
L131:
	;
	goto L132
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 4, 4))) = v303
	goto L129
L133:
	;
	v319 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 1))) = uint8(v319)
	v321 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 12, 1))) = uint8(v321)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = v325
	if v325 != 0 {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	v340 = v210
	v343 = v213
	goto L135
L135:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
	if v345 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 4))) = v323
	goto L138
L137:
	;
	goto L138
L138:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 8, 4))) = v328
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	if v330 == v323 {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 4, 4))) = v323
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 8, 4))) = v324
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 4)))
	if v210 == v336 {
		goto L143
	} else {
		goto L144
	}
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4))) = v324
	goto L139
L141:
	;
	goto L142
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4, 4))) = v324
	goto L139
L143:
	;
	v338 = v213
	goto L145
L144:
	;
	v338 = v210
	goto L145
L145:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	v340 = v338
	v343 = v339
	goto L135
L146:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 8, 4)))
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 12, 1))) = uint8(v390)
	v392 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 12, 1))) = uint8(v392)
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 12, 1))) = uint8(v392)
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 8, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4))) = v399
	if v399 != 0 {
		goto L169
	} else {
		goto L170
	}
L147:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 4, 4)))
	if v351 != 0 {
		goto L151
	} else {
		goto L152
	}
L148:
	;
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 12, 1))))
	if v348 == int32(1) {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v388 = v343
	goto L146
L150:
	;
	if v345 != 0 {
		goto L156
	} else {
		goto L157
	}
L151:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 12, 1))))
	if v352 != int32(1) {
		goto L150
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	v355 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 12, 1))) = uint8(v355)
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 8, 4)))
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 12, 1))))
	if base.B2i32(v358 == int32(1))&base.B2i32(v340 != v357) != 0 {
		v410 = v340
		v413 = v357
		goto L84
	} else {
		goto L155
	}
L154:
	;
	goto L153
L155:
	;
	v363 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 12, 1))) = uint8(v363)
	goto L45
L156:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 12, 1))))
	if v365 != int32(1) {
		goto L159
	} else {
		goto L160
	}
L157:
	;
	v369 = v351
	goto L158
L158:
	;
	v370 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 12, 1))) = uint8(v370)
	v372 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 12, 1))) = uint8(v372)
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 4, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 4, 4))) = v375
	if v375 != 0 {
		goto L162
	} else {
		goto L163
	}
L159:
	;
	v388 = v343
	goto L146
L160:
	;
	goto L161
L161:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 4, 4)))
	v369 = v368
	goto L158
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 8, 4))) = v343
	goto L164
L163:
	;
	goto L164
L164:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 8, 4))) = v378
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4)))
	if v380 == v343 {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4))) = v343
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 8, 4))) = v374
	v388 = v374
	goto L146
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v374
	goto L165
L167:
	;
	goto L168
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 4))) = v374
	goto L165
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 8, 4))) = v397
	goto L171
L170:
	;
	goto L171
L171:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 8, 4))) = v402
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4)))
	if v404 == v397 {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 4, 4))) = v397
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 8, 4))) = v398
	goto L45
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4))) = v398
	goto L172
L174:
	;
	goto L175
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 4, 4))) = v398
	goto L172
L176:
	;
	v420 = int32(4)
	goto L178
L177:
	;
	v420 = int32(0)
	goto L178
L178:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+v420)), 0, 4)))
	v210 = v410
	v213 = v422
	goto L82
L179:
	;
	goto L7
L180:
	;
	F_dlfree(m, v63)
	mBase = m.M
	goto L179
L181:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v436 == int32(0) {
		goto L180
	} else {
		goto L182
	}
L182:
	;
	v440 = F_malloc_usable_size(m, v63)
	mBase = m.M
	v443 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v440))
	goto L180
L183:
	;
	v571 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(76), 4)))))
	if v571 != 0 {
		goto L208
	} else {
		goto L209
	}
L184:
	;
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 37, 1))))
	if v470&int32(1) == int32(0) {
		goto L183
	} else {
		goto L185
	}
L185:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v475&int32(1023) == int32(0) {
		goto L183
	} else {
		goto L186
	}
L186:
	;
	v485 = int32(0)
	v487 = v475
	goto L187
L187:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490+v485*int32(12))), 0, 4)))
	if v494 == int32(0) {
		v553 = v487
		goto L189
	} else {
		goto L190
	}
L188:
	;
	goto L183
L189:
	;
	v557 = v485 + int32(1)
	if base.Ui32(v557) < base.Ui32(v553&int32(1023)) {
		v485 = v557
		v487 = v553
		goto L187
	} else {
		goto L205
	}
L190:
	;
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 1, 1))))
	if v497&int32(32) == int32(0) {
		v553 = v487
		goto L189
	} else {
		goto L191
	}
L191:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 28, 4)))
	if v502 == int32(0) {
		v553 = v487
		goto L189
	} else {
		goto L192
	}
L192:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 4, 4)))
	if l1 == v505 {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4))) = v532
	if v526 == int32(0) {
		goto L202
	} else {
		goto L203
	}
L194:
	;
	v526 = v502
	v528 = v494 + int32(28)
	goto L193
L195:
	;
	goto L196
L196:
	;
	v512 = v502
	goto L197
L197:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4)))
	if v518 == int32(0) {
		v553 = v487
		goto L189
	} else {
		goto L199
	}
L198:
	;
	v526 = v518
	v528 = v512
	goto L193
L199:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 4, 4)))
	if v521 != l1 {
		v512 = v518
		goto L197
	} else {
		goto L200
	}
L200:
	;
	goto L198
L201:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v553 = v546
	goto L189
L202:
	;
	F_dlfree(m, v526)
	mBase = m.M
	goto L201
L203:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v537 == int32(0) {
		goto L202
	} else {
		goto L204
	}
L204:
	;
	v541 = F_malloc_usable_size(m, v526)
	mBase = m.M
	v544 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v541))
	goto L202
L205:
	;
	goto L188
L206:
	;
	return
L207:
	;
	if v721 != 0 {
		goto L300
	} else {
		goto L301
	}
L208:
	;
	goto L211
L209:
	;
	goto L210
L210:
	;
	goto L261
L211:
	;
	v573 = l0 + int32(256)
	v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))))
	if v580&int32(15) == int32(0) {
		goto L215
	} else {
		goto L216
	}
L214:
	;
	goto L207
L215:
	;
	v586 = int32(10)
	v588 = base.AtomicRmwCmpxchg32(m, v573, int32(4), int32(0), v586)
	v721 = v588 & v586
	goto L214
L216:
	;
	goto L217
L217:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 4)))
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 4, 4)))
	v594 = v592 & int32(1073741823)
	v595 = m.G1
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595+int32(4))), 0, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 20, 4)))
	if v594 != v599 {
		goto L222
	} else {
		goto L223
	}
L218:
	;
	v721 = v714
	goto L214
L219:
	;
	v714 = v708
	goto L218
L220:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 16, 4))) = v684
	v687 = v598 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 12, 4))) = v687
	v690 = l0 + int32(272)
	if v684 != v687 {
		goto L257
	} else {
		goto L258
	}
L221:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 8, 4)))
	if v671 == int32(0) {
		v681 = v668
		goto L220
	} else {
		goto L253
	}
L222:
	;
	v624 = int32(56)
	if v594 == int32(1073741822) {
		v708 = v624
		goto L219
	} else {
		goto L229
	}
L223:
	;
	if v591&int32(8) == int32(0) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	if v591&int32(3) != int32(1) {
		goto L222
	} else {
		goto L227
	}
L225:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 20, 4)))
	if int32(0) <= v605 {
		goto L224
	} else {
		goto L226
	}
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 20, 4))) = int32(0)
	v668 = v592 & int32(1073741824)
	goto L221
L227:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v617) {
		v708 = int32(6)
		goto L219
	} else {
		goto L228
	}
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 20, 4))) = v617 + int32(1)
	v714 = int32(0)
	goto L218
L229:
	;
	if v594 == int32(0) {
		goto L231
	} else {
		goto L232
	}
L230:
	;
	if v591&int32(128) != 0 {
		goto L236
	} else {
		goto L237
	}
L231:
	;
	if v592 == int32(0) {
		goto L230
	} else {
		goto L234
	}
L232:
	;
	goto L233
L233:
	;
	v714 = int32(10)
	goto L218
L234:
	;
	if v591&int32(4) != 0 {
		goto L230
	} else {
		goto L235
	}
L235:
	;
	goto L233
L236:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 76, 4)))
	if v636 == int32(0) {
		goto L239
	} else {
		goto L240
	}
L237:
	;
	v649 = v599
	goto L238
L238:
	;
	v654 = base.AtomicRmwCmpxchg32(m, v573, int32(4), v592, v649|v592&int32(1073741824))
	if v592 != v654 {
		goto L245
	} else {
		goto L246
	}
L239:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 76, 4))) = int32(-12)
	goto L241
L240:
	;
	goto L241
L241:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 80, 4))) = l0 + int32(272)
	if v641 != 0 {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v647 = v599 | int32(-2147483648)
	goto L244
L243:
	;
	v647 = v599
	goto L244
L244:
	;
	v649 = v647
	goto L238
L245:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 80, 4))) = int32(0)
	v658 = int32(12)
	if v591&v658 == v658 {
		goto L248
	} else {
		goto L249
	}
L246:
	;
	goto L247
L247:
	;
	if v591&int32(8) == int32(0) {
		v681 = v592
		goto L220
	} else {
		goto L252
	}
L248:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 8, 4)))
	if v662 != 0 {
		v708 = v624
		goto L219
	} else {
		goto L251
	}
L249:
	;
	goto L250
L250:
	;
	v714 = int32(10)
	goto L218
L251:
	;
	goto L250
L252:
	;
	v668 = v592
	goto L221
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 80, 4))) = int32(0)
	if v591&int32(4) != 0 {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	v680 = int32(56)
	goto L256
L255:
	;
	v680 = int32(10)
	goto L256
L256:
	;
	v714 = v680
	goto L218
L257:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684-int32(4))), 0, 4))) = v690
	goto L259
L258:
	;
	goto L259
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 72, 4))) = v690
	v696 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 80, 4))) = v696
	if v681 == v696 {
		v708 = v696
		goto L219
	} else {
		goto L260
	}
L260:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 20, 4))) = int32(0)
	v708 = int32(62)
	goto L219
L261:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(164))), 0, 4)))
	goto L265
L262:
	;
	goto L282
L264:
	;
	v734 = l1 + int32(188)
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 0, 4)))
	if v737 == int32(0) {
		goto L269
	} else {
		goto L270
	}
L265:
	;
	goto L267
L267:
	;
	goto L264
L268:
	;
	goto L262
L269:
	;
	goto L268
L270:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 12, 4)))
	if v740 == int32(0) {
		goto L269
	} else {
		goto L271
	}
L271:
	;
	v744 = l1 + int32(200)
	goto L272
L272:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4)))
	v752 = base.AtomicRmwCmpxchg32(m, v744, int32(0), v748, v748|int32(-2147483648))
	if v748 != v752 {
		goto L272
	} else {
		goto L274
	}
L273:
	;
	v755 = l1 + int32(196)
	goto L275
L274:
	;
	goto L273
L275:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 0, 4)))
	v763 = base.AtomicRmwCmpxchg32(m, v755, int32(0), v759, v759+int32(1))
	if v759 != v763 {
		goto L275
	} else {
		goto L277
	}
L276:
	;
	v765 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v755, v765)
	mBase = m.M
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4)))
	if v767&v765 == int32(0) {
		goto L269
	} else {
		goto L278
	}
L277:
	;
	goto L276
L278:
	;
	v773 = v767
	goto L279
L279:
	;
	F___wait(m, v744, int32(0), v773)
	mBase = m.M
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4)))
	if v777&int32(2147483647) != 0 {
		v773 = v777
		goto L279
	} else {
		goto L281
	}
L280:
	;
	goto L269
L281:
	;
	goto L280
L282:
	;
	v788 = l1 + int32(236)
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 0, 4)))
	if v791 == int32(0) {
		goto L286
	} else {
		goto L287
	}
L283:
	;
	F__Z19dict_mem_index_freeP12dict_index_t(m, l1)
	mBase = m.M
	v842 = m.ExcPending
	if v842 != 0 {
		goto L4
	} else {
		goto L299
	}
L285:
	;
	goto L283
L286:
	;
	goto L285
L287:
	;
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 12, 4)))
	if v794 == int32(0) {
		goto L286
	} else {
		goto L288
	}
L288:
	;
	v798 = l1 + int32(248)
	goto L289
L289:
	;
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 4)))
	v806 = base.AtomicRmwCmpxchg32(m, v798, int32(0), v802, v802|int32(-2147483648))
	if v802 != v806 {
		goto L289
	} else {
		goto L291
	}
L290:
	;
	v809 = l1 + int32(244)
	goto L292
L291:
	;
	goto L290
L292:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 0, 4)))
	v817 = base.AtomicRmwCmpxchg32(m, v809, int32(0), v813, v813+int32(1))
	if v813 != v817 {
		goto L292
	} else {
		goto L294
	}
L293:
	;
	v819 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v809, v819)
	mBase = m.M
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 4)))
	if v821&v819 == int32(0) {
		goto L286
	} else {
		goto L295
	}
L294:
	;
	goto L293
L295:
	;
	v827 = v821
	goto L296
L296:
	;
	F___wait(m, v798, int32(0), v827)
	mBase = m.M
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 4)))
	if v831&int32(2147483647) != 0 {
		v827 = v831
		goto L296
	} else {
		goto L298
	}
L297:
	;
	goto L286
L298:
	;
	goto L297
L299:
	;
	goto L206
L300:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v573)
	mBase = m.M
	v844 = m.ExcPending
	if v844 != 0 {
		goto L4
	} else {
		goto L303
	}
L301:
	;
	goto L302
L302:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(1)
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v848 = l1 + v847
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 4, 4))) = int32(0)
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 0, 4))) = v851
	if v851 != 0 {
		goto L304
	} else {
		goto L305
	}
L303:
	;
	goto L302
L304:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+v847)), 4, 4))) = l1
	goto L306
L305:
	;
	goto L306
L306:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = l1
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v856 == int32(0) {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l1
	goto L309
L308:
	;
	goto L309
L309:
	;
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v860 + int32(1)
	goto L310
L310:
	;
	v864 = F___pthread_mutex_unlock(m, v573)
	mBase = m.M
	goto L311
L311:
	;
	goto L206
}
func F__ZL32dict_stats_report_bad_index_statPK12dict_table_tPK12dict_index_tPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v30 int32
	_ = v30
	v6 = m.G0
	v8 = v6 - int32(448)
	m.G0 = v8
	F__Z12dict_fs2utf8PKcPcmS1_m(m, l0, v8+int32(240), v8+int32(32))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(16))), 0, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v8 + int32(32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v8 + int32(240)
		F__Z21sql_print_informationPKcz(m, int32(8745890), v8)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return
		} else {
			m.G0 = v8 + int32(448)
			return
		}
	}
}
func F__ZL33get_partition_id_linear_key_nosubP14partition_infoPjPx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v8 = F__ZN12ha_partition24calculate_key_hash_valueEPP5Field(m, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v8
		v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 2))))
		v14 = base.I32_wrap_i64(v8)
		v15 = v13 & v14
		v16 = int32(1)
		if base.Ui32(v15) < base.Ui32(v6) {
			v24 = v15
		} else {
			v24 = (int32(base.Ui32(v13+v16)>>(uint(v16)%32)) - v16) & v14
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v24
		return int32(0)
	}
}
func F__ZL33i_s_innodb_buffer_pool_stats_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12604)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18748224)
	return int32(0)
}
func F__ZL33innodb_adaptive_hash_index_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	v5 = m.G0
	v7 = F___pthread_mutex_unlock(m, int32(27406416))
	mBase = m.M
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v8 != 0 {
		F__ZN7btr_sea6enableEb(m, int32(0))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v15 = F___pthread_mutex_lock(m, int32(27406416))
			mBase = m.M
			return
		}
	} else {
		v12 = F__ZN7btr_sea7disableEv(m)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v15 = F___pthread_mutex_lock(m, int32(27406416))
			mBase = m.M
			return
		}
	}
}
func F__ZL33mark_full_partition_used_no_partsP19st_part_prune_paramj(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
	v8 = v3 + int32(base.Ui32(l1)>>(uint(int32(3))%32))&int32(536870904)
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v9 | int64(1)<<(uint(base.I64_extend_i32_u(l1))%64)
	return
}
func F__ZL34get_disallowed_table_deps_for_listP11st_mem_rootP10TABLE_LISTP4ListIS1_ES5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v81 int32
	_ = v81
	v9 = m.G0
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	goto L2
L1:
	;
	return v81
L2:
	;
	v16 = F__Z19check_stack_overrunP3THDlPh(m, v14, int32(16000))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v16 != 0 {
		v81 = int32(-1)
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if v21 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v24 = v21
	v27 = v20
	goto L9
L7:
	;
	goto L8
L8:
	;
	v81 = int32(0)
	goto L1
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 600, 4)))
	if v30 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L8
L11:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	if v67 != 0 {
		v24 = v67
		v27 = v66
		goto L9
	} else {
		goto L26
	}
L12:
	;
	v31 = F__ZL34get_disallowed_table_deps_for_listP11st_mem_rootP10TABLE_LISTP4ListIS1_ES5_(m, l0, l1, v30, l3)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L17
L15:
	;
	if v31 == int32(0) {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v81 = v31
	goto L1
L17:
	;
	v36 = F_alloc_root(m, l0, int32(8))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v36 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L3
	} else {
		goto L21
	}
L20:
	;
	goto L18
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L22:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(0)
	return int32(-1)
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(18586424)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v36
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v57
	v59 = int32(1)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v60 + v59
	if l1 == v24 {
		v81 = v59
		goto L1
	} else {
		goto L25
	}
L25:
	;
	goto L11
L26:
	;
	goto L10
}
func F__ZL38get_part_iter_for_interval_via_mappingP14partition_infobPjPhS2_jjjP17st_partition_iter(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v275 int32
	_ = v275
	v14 = m.G0
	v16 = v14 - int32(80)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 156, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 4, 4))) = int32(0)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	switch v28 - int32(1) {
	case 0, 3:
		goto L5
	default:
		goto L6
	case 2:
		goto L7
	}
L3:
	;
	m.G0 = v16 + int32(80)
	return v275
L4:
	;
	if l7&int32(15) != 0 {
		goto L17
	} else {
		goto L18
	}
L5:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(9632)
	if v49 != 0 {
		goto L13
	} else {
		goto L14
	}
L6:
	;
	F_abort(m)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L1
	} else {
		goto L12
	}
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 32, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(10975)
	if v32 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v38 = int32(10977)
	goto L10
L9:
	;
	v38 = int32(10978)
	goto L10
L10:
	;
	if v31 != 0 {
		v56 = v31
		v57 = v38
		goto L4
	} else {
		goto L11
	}
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 16, 4))) = int32(0)
	v43 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 4, 2))) = uint16(v43)
	v275 = int32(-1)
	goto L3
L12:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L13:
	;
	v54 = int32(10979)
	goto L15
L14:
	;
	v54 = int32(10980)
	goto L15
L15:
	;
	v56 = v48
	v57 = v54
	goto L4
L16:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	if v121 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L17:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v88 != int32(3) {
		v99 = v88
		goto L29
	} else {
		goto L30
	}
L18:
	;
	v60 = int32(0)
	if v22 == v60 {
		v84 = v60
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if v84 != 0 {
		goto L17
	} else {
		goto L28
	}
L20:
	;
	goto L19
L21:
	;
	v65 = l3
	v66 = l4
	v67 = v22
	goto L22
L22:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if v71 == v72 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v84 = v71 - v72
	goto L20
L24:
	;
	v74 = int32(1)
	v79 = v67 - v74
	if v79 != 0 {
		v65 = v65 + v74
		v66 = v66 + v74
		v67 = v79
		goto L22
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	goto L23
L27:
	;
	v84 = v60
	goto L20
L28:
	;
	v118 = int32(0)
	v120 = int32(0)
	goto L16
L29:
	;
	v100 = int32(1)
	if v99 == v100 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
	if v91&int32(1) == int32(0) {
		v99 = v88
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v96 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 6, 2))) = uint16(v96)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v99 = v98
	goto L29
L32:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 120, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32) int32)(m, v108)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L1
	} else {
		goto L36
	}
L33:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 383, 1))))
	if v103 == int32(1) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v118 = int32(0)
	v120 = v100
	goto L16
L35:
	;
	v115 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 4, 2))) = uint16(v115)
	v118 = int32(1)
	v120 = v100
	goto L16
L36:
	;
	switch v111 - int32(2) {
	case 0, 2:
		goto L35
	default:
		v118 = int32(0)
		v120 = v100
		goto L16
	}
L37:
	;
	v275 = int32(1)
	goto L3
L38:
	;
	v256 = int32(0)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v257 != int32(3) {
		v275 = v256
		goto L3
	} else {
		goto L86
	}
L39:
	;
	if l7&int32(2) != 0 {
		goto L71
	} else {
		goto L72
	}
L40:
	;
	v148 = int32(1)
	if l7&v148 != 0 {
		goto L47
	} else {
		goto L48
	}
L41:
	;
	if l7&int32(5) != 0 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 383, 1))))
	if v126&int32(1) == int32(0) {
		goto L40
	} else {
		goto L43
	}
L43:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v131 == int32(0) {
		goto L40
	} else {
		goto L44
	}
L44:
	;
	v134 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 4, 2))) = uint16(v134)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 8))) = int64(0)
	v138 = int32(1)
	if l7&int32(2) != 0 {
		v212 = v138
		goto L39
	} else {
		goto L45
	}
L45:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	if v141 == int32(0) {
		v212 = v138
		goto L39
	} else {
		goto L46
	}
L46:
	;
	v144 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 16, 4))) = v144
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 6, 2))) = uint16(v144)
	goto L37
L47:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 8))) = int64(0)
	v212 = v148
	goto L39
L48:
	;
	goto L49
L49:
	;
	F__Z22store_key_image_to_recP5FieldPhj(m, v19, l3, v22)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L1
	} else {
		goto L50
	}
L50:
	;
	v160 = m.T0[v57].(func(*base.Module, int32, int32, int32) int32)(m, l0, int32(1), base.B2i32(l7&int32(4) == int32(0)))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L1
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4))) = v160
	if v120 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 12, 4))) = v160
	if v118 == int32(0) {
		v208 = v148
		goto L59
	} else {
		goto L60
	}
L53:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 74, 1))))
	if v164 != int32(1) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 16, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 8))) = int64(0)
	v171 = int32(1)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v172 != v171 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 383, 1))))
	if v175 != int32(1) {
		goto L38
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v178 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 4, 2))) = uint16(v178)
	v275 = v171
	goto L3
L58:
	;
	goto L57
L59:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4)))
	if v209 == v56 {
		goto L38
	} else {
		goto L70
	}
L60:
	;
	if l7&int32(2) != 0 {
		v208 = v148
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 74, 1))))
	if v186&int32(1) != 0 {
		v208 = v148
		goto L59
	} else {
		goto L62
	}
L62:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 240, 4)))
	v191 = m.T0[v190].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L1
	} else {
		goto L63
	}
L63:
	;
	if v191 != int32(10) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 240, 4)))
	v197 = m.T0[v196].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L1
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 428, 4)))
	v206 = m.T0[v205].(func(*base.Module, int32, int32, int32) int32)(m, v19, v16+int32(44), int32(0))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L1
	} else {
		goto L69
	}
L67:
	;
	if v197 != int32(12) {
		v208 = v148
		goto L59
	} else {
		goto L68
	}
L68:
	;
	goto L66
L69:
	;
	v208 = v206
	goto L59
L70:
	;
	v212 = v208
	goto L39
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 16, 4))) = v56
	goto L37
L72:
	;
	goto L73
L73:
	;
	F__Z22store_key_image_to_recP5FieldPhj(m, v19, l4, v22)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L1
	} else {
		goto L74
	}
L74:
	;
	v218 = int32(0)
	v223 = m.T0[v57].(func(*base.Module, int32, int32, int32) int32)(m, l0, v218, base.B2i32(l7&int32(8) == v218))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L1
	} else {
		goto L75
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 16, 4))) = v223
	v226 = int32(1)
	if v212|(v118^v226) != 0 {
		v248 = v223
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4)))
	if base.Ui32(v249) < base.Ui32(v248) {
		v275 = v226
		goto L3
	} else {
		goto L84
	}
L77:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 74, 1))))
	if v231 != 0 {
		v248 = v223
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 428, 4)))
	v237 = m.T0[v236].(func(*base.Module, int32, int32, int32) int32)(m, v19, v16+int32(8), int32(0))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L1
	} else {
		goto L80
	}
L79:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 16, 4)))
	v248 = v247
	goto L76
L80:
	;
	if v237 != 0 {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	if v239 != v240 {
		goto L79
	} else {
		goto L82
	}
L82:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v242 != v243 {
		goto L79
	} else {
		goto L83
	}
L83:
	;
	v245 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 4, 2))) = uint16(v245)
	goto L79
L84:
	;
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 4, 1))))
	if v251 != 0 {
		v275 = v226
		goto L3
	} else {
		goto L85
	}
L85:
	;
	goto L38
L86:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
	if v260&int32(1) == int32(0) {
		v275 = v256
		goto L3
	} else {
		goto L87
	}
L87:
	;
	v265 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 6, 2))) = uint16(v265)
	goto L37
}
