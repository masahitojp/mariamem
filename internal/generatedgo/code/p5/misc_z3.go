package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z30TIME_from_longlong_time_packedP13st_mysql_timex(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v8 int64
	_ = v8
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v35, v35__h uint64
	_, _ = v35, v35__h
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(2)
	v7 = int64(63)
	v8 = int64(base.Ui64(l1) >> (uint(v7) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v8)
	v11 = l1 >> (uint(v7) % 64)
	v13 = l1 ^ v11 - v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = base.I32_wrap_i64(v13) & int32(16777215)
	v20 = base.I32_wrap_i64(int64(base.Ui64(v13) >> (uint(int64(24)) % 64)))
	v21 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v20 & v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32(v20)>>(uint(int32(6))%32)) & v21
	v35, v35__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(3), int32(base.Ui32(v20)>>(uint(int32(12))%32))&int32(1023))
	base.Simd_p_v128_store(m, l0, int32(0), v35, v35__h)
	return
}
func F__Z30fsp_system_tablespace_truncateb(m *base.Module, l0 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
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
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v225 int32
	_ = v225
	var v228 int64
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v285 int32
	_ = v285
	var v314 int32
	_ = v314
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v498 int64
	_ = v498
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v546 int64
	_ = v546
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v574 int32
	_ = v574
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v586 int64
	_ = v586
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v676 int64
	_ = v676
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v702 int32
	_ = v702
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v724 int64
	_ = v724
	var v726 int64
	_ = v726
	var v731 int64
	_ = v731
	var v735 int64
	_ = v735
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v787 int32
	_ = v787
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v795 int32
	_ = v795
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v836, v836__h uint64
	_, _ = v836, v836__h
	var v837, v837__h uint64
	_, _ = v837, v837__h
	var v842 int32
	_ = v842
	var v845, v845__h uint64
	_, _ = v845, v845__h
	var v846 int32
	_ = v846
	var v847, v847__h uint64
	_, _ = v847, v847__h
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v863 int32
	_ = v863
	var v869, v869__h uint64
	_, _ = v869, v869__h
	var v872, v872__h uint64
	_, _ = v872, v872__h
	var v875, v875__h uint64
	_, _ = v875, v875__h
	var v878, v878__h uint64
	_, _ = v878, v878__h
	var v880, v880__h uint64
	_, _ = v880, v880__h
	var v884, v884__h uint64
	_, _ = v884, v884__h
	var v911, v911__h uint64
	_, _ = v911, v911__h
	var v915 int32
	_ = v915
	var v918, v918__h uint64
	_, _ = v918, v918__h
	var v923 int32
	_ = v923
	var v927 int32
	_ = v927
	var v930 int32
	_ = v930
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v966 int32
	_ = v966
	var v998 int32
	_ = v998
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1010 int32
	_ = v1010
	var v1013 int32
	_ = v1013
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1084 int32
	_ = v1084
	var v1115 int32
	_ = v1115
	var v1117 int32
	_ = v1117
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1124 int32
	_ = v1124
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1173 int32
	_ = v1173
	var v1176 int32
	_ = v1176
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1185 int32
	_ = v1185
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1195 int32
	_ = v1195
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1204 int32
	_ = v1204
	var v1210 int32
	_ = v1210
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1216 int32
	_ = v1216
	var v1218 int32
	_ = v1218
	var v1219 int32
	_ = v1219
	var v1222 int32
	_ = v1222
	var v1224 int32
	_ = v1224
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1241 int32
	_ = v1241
	var v1243 int32
	_ = v1243
	var v1246 int32
	_ = v1246
	var v1247 int32
	_ = v1247
	var v1249 int32
	_ = v1249
	var v1255 int32
	_ = v1255
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1259 int32
	_ = v1259
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1267 int32
	_ = v1267
	var v1269 int32
	_ = v1269
	var v1285 int32
	_ = v1285
	var v1290 int32
	_ = v1290
	var v1326 int32
	_ = v1326
	var v1366 int32
	_ = v1366
	var v1393 int32
	_ = v1393
	var v1396 int32
	_ = v1396
	var v1431 int32
	_ = v1431
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1472 int32
	_ = v1472
	var v1479 int32
	_ = v1479
	var v1480 int32
	_ = v1480
	var v1482 int32
	_ = v1482
	var v1484 int32
	_ = v1484
	var v1488 int32
	_ = v1488
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1498 int32
	_ = v1498
	var v1514, v1514__h uint64
	_, _ = v1514, v1514__h
	var v1533 int32
	_ = v1533
	var v1534, v1534__h uint64
	_, _ = v1534, v1534__h
	var v1537, v1537__h uint64
	_, _ = v1537, v1537__h
	var v1540, v1540__h uint64
	_, _ = v1540, v1540__h
	var v1543, v1543__h uint64
	_, _ = v1543, v1543__h
	var v1544, v1544__h uint64
	_, _ = v1544, v1544__h
	var v1548 int32
	_ = v1548
	var v1551, v1551__h uint64
	_, _ = v1551, v1551__h
	var v1556 int32
	_ = v1556
	var v1561 int32
	_ = v1561
	var v1569 int32
	_ = v1569
	var v1596 int32
	_ = v1596
	var v1599 int32
	_ = v1599
	var v1601 int32
	_ = v1601
	var v1628 int32
	_ = v1628
	var v1629 int32
	_ = v1629
	var v1633 int32
	_ = v1633
	var v1637 int32
	_ = v1637
	var v1666 int32
	_ = v1666
	var v1668 int32
	_ = v1668
	var v1670 int32
	_ = v1670
	var v1672 int32
	_ = v1672
	var v1674 int32
	_ = v1674
	var v1676 int32
	_ = v1676
	var v1678 int32
	_ = v1678
	var v1680 int32
	_ = v1680
	var v1683 int32
	_ = v1683
	var v1686 int32
	_ = v1686
	var v1688 int32
	_ = v1688
	var v1689 int32
	_ = v1689
	var v1719 int32
	_ = v1719
	var v1722 int32
	_ = v1722
	var v1723 int32
	_ = v1723
	var v1725 int32
	_ = v1725
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1731 int32
	_ = v1731
	var v1763 int32
	_ = v1763
	var v1767 int32
	_ = v1767
	var v1768 int32
	_ = v1768
	var v1798 int32
	_ = v1798
	var v1801 int32
	_ = v1801
	var v1802 int32
	_ = v1802
	var v1803 int32
	_ = v1803
	var v1805 int32
	_ = v1805
	var v1807 int32
	_ = v1807
	var v1808 int32
	_ = v1808
	var v1811 int32
	_ = v1811
	var v1843 int32
	_ = v1843
	var v1847 int32
	_ = v1847
	var v1848 int32
	_ = v1848
	var v1878 int32
	_ = v1878
	var v1881 int32
	_ = v1881
	var v1882 int32
	_ = v1882
	var v1883 int32
	_ = v1883
	var v1885 int32
	_ = v1885
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1891 int32
	_ = v1891
	var v1923 int32
	_ = v1923
	var v1927 int32
	_ = v1927
	var v1928 int32
	_ = v1928
	var v1958 int32
	_ = v1958
	var v1961 int32
	_ = v1961
	var v1962 int32
	_ = v1962
	var v1963 int32
	_ = v1963
	var v1965 int32
	_ = v1965
	var v1967 int32
	_ = v1967
	var v1968 int32
	_ = v1968
	var v1971 int32
	_ = v1971
	var v2003 int32
	_ = v2003
	var v2007 int32
	_ = v2007
	var v2008 int32
	_ = v2008
	var v2038 int32
	_ = v2038
	var v2041 int32
	_ = v2041
	var v2042 int32
	_ = v2042
	var v2043 int32
	_ = v2043
	var v2045 int32
	_ = v2045
	var v2047 int32
	_ = v2047
	var v2048 int32
	_ = v2048
	var v2051 int32
	_ = v2051
	var v2083 int32
	_ = v2083
	var v2087 int32
	_ = v2087
	var v2088 int32
	_ = v2088
	var v2118 int32
	_ = v2118
	var v2121 int32
	_ = v2121
	var v2122 int32
	_ = v2122
	var v2123 int32
	_ = v2123
	var v2125 int32
	_ = v2125
	var v2127 int32
	_ = v2127
	var v2128 int32
	_ = v2128
	var v2131 int32
	_ = v2131
	var v2163 int32
	_ = v2163
	var v2167 int32
	_ = v2167
	var v2168 int32
	_ = v2168
	var v2198 int32
	_ = v2198
	var v2201 int32
	_ = v2201
	var v2202 int32
	_ = v2202
	var v2203 int32
	_ = v2203
	var v2205 int32
	_ = v2205
	var v2207 int32
	_ = v2207
	var v2208 int32
	_ = v2208
	var v2211 int32
	_ = v2211
	var v2242 int32
	_ = v2242
	var v2245 int32
	_ = v2245
	var v2247 int32
	_ = v2247
	var v2258 int32
	_ = v2258
	var v2280 int32
	_ = v2280
	var v2286 int32
	_ = v2286
	var v2315 int32
	_ = v2315
	var v2317 int32
	_ = v2317
	var v2319 int32
	_ = v2319
	var v2322 int32
	_ = v2322
	var v2323 int32
	_ = v2323
	var v2355 int32
	_ = v2355
	var v2356 int32
	_ = v2356
	var v2364 int32
	_ = v2364
	var v2365 int32
	_ = v2365
	var v2367 int32
	_ = v2367
	var v2368 int32
	_ = v2368
	var v2369 int32
	_ = v2369
	var v2373 int32
	_ = v2373
	var v2376 int32
	_ = v2376
	var v2380 int32
	_ = v2380
	var v2381 int32
	_ = v2381
	var v2382 int32
	_ = v2382
	var v2383 int32
	_ = v2383
	var v2385 int32
	_ = v2385
	var v2388 int32
	_ = v2388
	var v2389 int32
	_ = v2389
	var v2395 int32
	_ = v2395
	var v2397 int32
	_ = v2397
	var v2398 int32
	_ = v2398
	var v2401 int32
	_ = v2401
	var v2402 int32
	_ = v2402
	var v2404 int32
	_ = v2404
	var v2410 int32
	_ = v2410
	var v2412 int32
	_ = v2412
	var v2413 int32
	_ = v2413
	var v2414 int32
	_ = v2414
	var v2416 int32
	_ = v2416
	var v2418 int32
	_ = v2418
	var v2419 int32
	_ = v2419
	var v2422 int32
	_ = v2422
	var v2424 int32
	_ = v2424
	var v2432 int32
	_ = v2432
	var v2433 int32
	_ = v2433
	var v2441 int32
	_ = v2441
	var v2443 int32
	_ = v2443
	var v2446 int32
	_ = v2446
	var v2447 int32
	_ = v2447
	var v2449 int32
	_ = v2449
	var v2455 int32
	_ = v2455
	var v2457 int32
	_ = v2457
	var v2458 int32
	_ = v2458
	var v2459 int32
	_ = v2459
	var v2461 int32
	_ = v2461
	var v2463 int32
	_ = v2463
	var v2464 int32
	_ = v2464
	var v2467 int32
	_ = v2467
	var v2469 int32
	_ = v2469
	var v2485 int32
	_ = v2485
	var v2492 int32
	_ = v2492
	var v2521 int32
	_ = v2521
	var v2528 int32
	_ = v2528
	var v2530 int32
	_ = v2530
	var v2562 int32
	_ = v2562
	var v2564 int32
	_ = v2564
	var v2567 int32
	_ = v2567
	var v2571 int32
	_ = v2571
	var v2600 int32
	_ = v2600
	var v2601 int32
	_ = v2601
	var v2633 int32
	_ = v2633
	var v2634 int32
	_ = v2634
	var v2636 int32
	_ = v2636
	var v2671 int32
	_ = v2671
	var v2675 int32
	_ = v2675
	var v2706 int32
	_ = v2706
	var v2708 int32
	_ = v2708
	var v2710 int32
	_ = v2710
	var v2713 int32
	_ = v2713
	var v2724 int32
	_ = v2724
	var v2746 int32
	_ = v2746
	var v2747 int32
	_ = v2747
	var v2755 int32
	_ = v2755
	var v2756 int32
	_ = v2756
	var v2758 int32
	_ = v2758
	var v2759 int32
	_ = v2759
	var v2760 int32
	_ = v2760
	var v2764 int32
	_ = v2764
	var v2767 int32
	_ = v2767
	var v2771 int32
	_ = v2771
	var v2772 int32
	_ = v2772
	var v2773 int32
	_ = v2773
	var v2774 int32
	_ = v2774
	var v2776 int32
	_ = v2776
	var v2779 int32
	_ = v2779
	var v2780 int32
	_ = v2780
	var v2786 int32
	_ = v2786
	var v2788 int32
	_ = v2788
	var v2789 int32
	_ = v2789
	var v2792 int32
	_ = v2792
	var v2793 int32
	_ = v2793
	var v2795 int32
	_ = v2795
	var v2801 int32
	_ = v2801
	var v2803 int32
	_ = v2803
	var v2804 int32
	_ = v2804
	var v2805 int32
	_ = v2805
	var v2807 int32
	_ = v2807
	var v2809 int32
	_ = v2809
	var v2810 int32
	_ = v2810
	var v2813 int32
	_ = v2813
	var v2815 int32
	_ = v2815
	var v2823 int32
	_ = v2823
	var v2824 int32
	_ = v2824
	var v2832 int32
	_ = v2832
	var v2834 int32
	_ = v2834
	var v2837 int32
	_ = v2837
	var v2838 int32
	_ = v2838
	var v2840 int32
	_ = v2840
	var v2846 int32
	_ = v2846
	var v2848 int32
	_ = v2848
	var v2849 int32
	_ = v2849
	var v2850 int32
	_ = v2850
	var v2852 int32
	_ = v2852
	var v2854 int32
	_ = v2854
	var v2855 int32
	_ = v2855
	var v2858 int32
	_ = v2858
	var v2860 int32
	_ = v2860
	var v2876 int32
	_ = v2876
	var v2881 int32
	_ = v2881
	var v2948 int32
	_ = v2948
	var v2952 int32
	_ = v2952
	var v2953 int32
	_ = v2953
	var v2987 int32
	_ = v2987
	var v2994 int32
	_ = v2994
	var v2995 int32
	_ = v2995
	var v2996 int32
	_ = v2996
	var v2997 int32
	_ = v2997
	var v3000 int32
	_ = v3000
	var v3005 int32
	_ = v3005
	var v3008 int32
	_ = v3008
	var v3009 int32
	_ = v3009
	var v3012 int32
	_ = v3012
	var v3044 int32
	_ = v3044
	var v3045 int32
	_ = v3045
	var v3050 int32
	_ = v3050
	var v3079 int32
	_ = v3079
	var v3080 int32
	_ = v3080
	var v3112 int32
	_ = v3112
	var v3119 int32
	_ = v3119
	var v3120 int32
	_ = v3120
	var v3121 int32
	_ = v3121
	var v3123 int32
	_ = v3123
	var v3125 int32
	_ = v3125
	var v3126 int32
	_ = v3126
	var v3130 int32
	_ = v3130
	var v3157 int32
	_ = v3157
	var v3160 int32
	_ = v3160
	var v3164 int32
	_ = v3164
	var v3193 int32
	_ = v3193
	var v3194 int32
	_ = v3194
	var v3226 int32
	_ = v3226
	var v3227 int32
	_ = v3227
	var v3229 int32
	_ = v3229
	var v3261 int32
	_ = v3261
	var v3262 int32
	_ = v3262
	var v3265 int32
	_ = v3265
	var v3269 int32
	_ = v3269
	var v3302 int32
	_ = v3302
	var v3340 int32
	_ = v3340
	var v3343 int32
	_ = v3343
	var v3375 int32
	_ = v3375
	var v3408 int32
	_ = v3408
	var v3410 int32
	_ = v3410
	var v3412 int32
	_ = v3412
	var v3413 int32
	_ = v3413
	var v3414 int32
	_ = v3414
	var v3416 int32
	_ = v3416
	var v3417 int32
	_ = v3417
	var v3418 int32
	_ = v3418
	var v3420 int32
	_ = v3420
	var v3421 int32
	_ = v3421
	var v3422 int32
	_ = v3422
	var v3424 int32
	_ = v3424
	var v3425 int32
	_ = v3425
	var v3426 int32
	_ = v3426
	var v3428 int32
	_ = v3428
	var v3429 int32
	_ = v3429
	var v3430 int32
	_ = v3430
	var v3432 int32
	_ = v3432
	var v3433 int32
	_ = v3433
	var v3434 int32
	_ = v3434
	var v3436 int32
	_ = v3436
	var v3437 int32
	_ = v3437
	var v3438 int32
	_ = v3438
	var v3443 int32
	_ = v3443
	var v3449 int32
	_ = v3449
	var v3450 int32
	_ = v3450
	var v3454 int32
	_ = v3454
	var v3455 int32
	_ = v3455
	var v3456 int32
	_ = v3456
	var v3458 int32
	_ = v3458
	var v3462 int32
	_ = v3462
	var v3463 int32
	_ = v3463
	var v3464 int32
	_ = v3464
	var v3466 int32
	_ = v3466
	var v3473 int32
	_ = v3473
	var v3478 int32
	_ = v3478
	var v3485 int32
	_ = v3485
	var v3489, v3489__h uint64
	_, _ = v3489, v3489__h
	var v3490 int32
	_ = v3490
	var v3511 int32
	_ = v3511
	var v3540 int32
	_ = v3540
	var v3545 int32
	_ = v3545
	var v3552 int32
	_ = v3552
	var v3557 int32
	_ = v3557
	var v3564 int32
	_ = v3564
	var v3568, v3568__h uint64
	_, _ = v3568, v3568__h
	var v3581 int32
	_ = v3581
	var v3582 int32
	_ = v3582
	var v3597 int32
	_ = v3597
	var v3600 int32
	_ = v3600
	var v3604 int32
	_ = v3604
	var v3621 int32
	_ = v3621
	var v3624 int32
	_ = v3624
	var v3628 int32
	_ = v3628
	var v3630 int32
	_ = v3630
	var v3633 int32
	_ = v3633
	var v3637 int32
	_ = v3637
	var v3638 int32
	_ = v3638
	var v3641 int32
	_ = v3641
	var v3643 int32
	_ = v3643
	var v3649 int32
	_ = v3649
	var v3655 int32
	_ = v3655
	var v3656 int32
	_ = v3656
	var v3657 int32
	_ = v3657
	var v3676, v3676__h uint64
	_, _ = v3676, v3676__h
	var v3694 int32
	_ = v3694
	var v3695, v3695__h uint64
	_, _ = v3695, v3695__h
	var v3698, v3698__h uint64
	_, _ = v3698, v3698__h
	var v3701, v3701__h uint64
	_, _ = v3701, v3701__h
	var v3704, v3704__h uint64
	_, _ = v3704, v3704__h
	var v3705, v3705__h uint64
	_, _ = v3705, v3705__h
	var v3709 int32
	_ = v3709
	var v3712, v3712__h uint64
	_, _ = v3712, v3712__h
	var v3717 int32
	_ = v3717
	var v3720 int32
	_ = v3720
	var v3735 int32
	_ = v3735
	var v3757 int32
	_ = v3757
	var v3758 int32
	_ = v3758
	var v3760 int32
	_ = v3760
	var v3789 int32
	_ = v3789
	var v3790 int32
	_ = v3790
	var v3794 int32
	_ = v3794
	var v3796 int32
	_ = v3796
	var v3827 int32
	_ = v3827
	var v3829 int32
	_ = v3829
	var v3831 int32
	_ = v3831
	var v3836 int64
	_ = v3836
	var v3838 int32
	_ = v3838
	var v3840 int32
	_ = v3840
	var v3841 int32
	_ = v3841
	var v3842 int32
	_ = v3842
	var v3843 int32
	_ = v3843
	var v3844 int32
	_ = v3844
	var v3847 int32
	_ = v3847
	var v3850 int32
	_ = v3850
	var v3854 int32
	_ = v3854
	var v3857 int32
	_ = v3857
	var v3860 int32
	_ = v3860
	var v3877 int32
	_ = v3877
	var v3880 int32
	_ = v3880
	var v3884 int32
	_ = v3884
	var v3886 int32
	_ = v3886
	var v3889 int32
	_ = v3889
	var v3894 int32
	_ = v3894
	var v3900 int32
	_ = v3900
	var v3901 int32
	_ = v3901
	var v3906 int32
	_ = v3906
	var v3907 int32
	_ = v3907
	var v3908 int32
	_ = v3908
	var v3913 int32
	_ = v3913
	var v3914 int32
	_ = v3914
	var v3915 int32
	_ = v3915
	var v3922 int32
	_ = v3922
	var v3923 int64
	_ = v3923
	var v3925 int64
	_ = v3925
	var v3929 int32
	_ = v3929
	var v3930 int32
	_ = v3930
	var v3931 int32
	_ = v3931
	var v3935 int32
	_ = v3935
	var v3938 int32
	_ = v3938
	var v3940 int32
	_ = v3940
	var v3947 int32
	_ = v3947
	var v3948 int64
	_ = v3948
	var v3954 int32
	_ = v3954
	var v3964 int32
	_ = v3964
	var v3973 int32
	_ = v3973
	var v3974 int32
	_ = v3974
	var v3975 int32
	_ = v3975
	var v3978 int32
	_ = v3978
	var v3982 int32
	_ = v3982
	var v3983 int32
	_ = v3983
	var v3985 int32
	_ = v3985
	var v3988 int32
	_ = v3988
	var v3989 int32
	_ = v3989
	var v3991 int32
	_ = v3991
	var v3992 int32
	_ = v3992
	var v3995 int32
	_ = v3995
	var v3996 int32
	_ = v3996
	var v3998 int32
	_ = v3998
	var v3999 int32
	_ = v3999
	var v4000 int32
	_ = v4000
	var v4002 int32
	_ = v4002
	var v4009 int32
	_ = v4009
	var v4011 int32
	_ = v4011
	var v4012 int32
	_ = v4012
	var v4013 int32
	_ = v4013
	var v4015 int32
	_ = v4015
	var v4020 int32
	_ = v4020
	var v4022 int32
	_ = v4022
	var v4026 int32
	_ = v4026
	var v4028 int32
	_ = v4028
	var v4036 int32
	_ = v4036
	var v4047 int32
	_ = v4047
	var v4063 int32
	_ = v4063
	var v4064 int32
	_ = v4064
	var v4065 int32
	_ = v4065
	var v4069 int32
	_ = v4069
	var v4072 int32
	_ = v4072
	var v4073 int32
	_ = v4073
	var v4074 int32
	_ = v4074
	var v4078 int32
	_ = v4078
	var v4080 int32
	_ = v4080
	var v4082 int32
	_ = v4082
	var v4086 int32
	_ = v4086
	var v4110 int32
	_ = v4110
	var v4112 int32
	_ = v4112
	var v4115 int64
	_ = v4115
	var v4122 int32
	_ = v4122
	var v4123 int32
	_ = v4123
	var v4124 int32
	_ = v4124
	var v4128 int32
	_ = v4128
	var v4131 int32
	_ = v4131
	var v4133 int32
	_ = v4133
	var v4140 int32
	_ = v4140
	var v4141 int64
	_ = v4141
	var v4147 int32
	_ = v4147
	var v4157 int32
	_ = v4157
	var v4163 int32
	_ = v4163
	var v4164 int32
	_ = v4164
	var v4165 int32
	_ = v4165
	var v4167 int32
	_ = v4167
	var v4168 int32
	_ = v4168
	var v4170 int32
	_ = v4170
	var v4171 int32
	_ = v4171
	var v4172 int32
	_ = v4172
	var v4173 int32
	_ = v4173
	var v4177 int32
	_ = v4177
	var v4214 int32
	_ = v4214
	var v4216 int32
	_ = v4216
	var v4219 int32
	_ = v4219
	var v4227 int32
	_ = v4227
	var v4260 int32
	_ = v4260
	var v4261 int64
	_ = v4261
	var v4267 int32
	_ = v4267
	var v4273 int32
	_ = v4273
	var v4309 int32
	_ = v4309
	var v4310 int32
	_ = v4310
	var v4313 int32
	_ = v4313
	var v4314 int32
	_ = v4314
	var v4320 int32
	_ = v4320
	var v4327 int32
	_ = v4327
	var v4331 int32
	_ = v4331
	var v4332 int32
	_ = v4332
	var v4337 int32
	_ = v4337
	var v4338 int32
	_ = v4338
	var v4339 int32
	_ = v4339
	var v4342 int32
	_ = v4342
	var v4345 int32
	_ = v4345
	var v4349 int32
	_ = v4349
	var v4352 int32
	_ = v4352
	var v4388 int32
	_ = v4388
	var v4424 int32
	_ = v4424
	var v4426 int32
	_ = v4426
	var v4460 int32
	_ = v4460
	var v4461 int32
	_ = v4461
	var v4462 int32
	_ = v4462
	var v4463 int32
	_ = v4463
	var v4469 int32
	_ = v4469
	var v4502 int32
	_ = v4502
	var v4503 int64
	_ = v4503
	var v4507 int32
	_ = v4507
	var v4510 int32
	_ = v4510
	var v4513 int32
	_ = v4513
	var v4518 int32
	_ = v4518
	v2 = int32(0)
	v15, v15__h = 0x0, 0x0
	v33 = m.G0
	v35 = v33 - int32(832)
	m.G0 = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 796, 4))) = v2
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v41 = F__ZN11fil_space_t15garbage_collectEb(m, v40, l0)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 792, 4))) = v41
	if v41 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v4518 + int32(832)
	return
L4:
	;
	v45 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27550000, 0, 1))) = uint8(v45)
	v4518 = v35
	goto L3
L5:
	;
	goto L6
L6:
	;
	if l0 != 0 {
		v3552 = v35
		v3557 = v40
		v3564 = v2
		v3568, v3568__h = v15, v15__h
		goto L7
	} else {
		goto L8
	}
L7:
	;
	goto L626
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 828, 4))) = int32(16875240)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 824, 4))) = int32(12463)
	v51, v51__h = 0x0, 0x0
	v52 = int32(72)
	base.Simd_p_v128_store(m, v35, v52, v51, v51__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 88, 4))) = int32(1065353216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 816, 4))) = v35 + v52
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741872, 0, 4)))
	v63 = F__ZL31scan_system_tablespace_metadataP12dict_table_tNSt3__28functionIF7dberr_tyN3st_4spanIKcEEEEE(m, v60, v35+int32(816))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 828, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	if v66 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	goto L13
L11:
	;
	goto L12
L12:
	;
	if v63 != 0 {
		v425 = v63
		goto L18
	} else {
		goto L19
	}
L13:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 816, 4)))
	m.T0[v66].(func(*base.Module, int32))(m, v67)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	m.ExcPending = 0
	m.G0 = v35
	F__ZSt9terminatev(m)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L1
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 4)))
	if v454 != 0 {
		goto L108
	} else {
		goto L109
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 812, 4))) = int32(16875300)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 808, 4))) = int32(12464)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 800, 4))) = v35 + int32(72)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741880, 0, 4)))
	v87 = F__ZL31scan_system_tablespace_metadataP12dict_table_tNSt3__28functionIF7dberr_tyN3st_4spanIKcEEEEE(m, v84, v35+int32(800))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 812, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
	if v90 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	goto L24
L22:
	;
	goto L23
L23:
	;
	if v87 != 0 {
		v425 = v87
		goto L18
	} else {
		goto L29
	}
L24:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 800, 4)))
	m.T0[v90].(func(*base.Module, int32))(m, v91)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	m.ExcPending = 0
	m.G0 = v35
	F__ZSt9terminatev(m)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L1
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 4)))
	if v100 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v425 = int32(0)
	goto L18
L31:
	;
	goto L32
L32:
	;
	v105 = v100
	v106 = int32(0)
	goto L33
L33:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 1))))
	v138 = v106 + v137
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	if v139 != 0 {
		v105 = v139
		v106 = v138
		goto L33
	} else {
		goto L35
	}
L34:
	;
	if v138 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L34
L36:
	;
	v425 = int32(0)
	goto L18
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 4))) = v138
	goto L39
L39:
	;
	F__Z21sql_print_informationPKcz(m, int32(8874476), v35-int32(-64))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v153 != 0 {
		v356 = v153
		goto L57
	} else {
		goto L58
	}
L41:
	;
	v156 = int32(m.ExcTag)
	v157 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v35
	v161 = v35 + int32(72)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 8, 4)))
	if v164 != 0 {
		goto L47
	} else {
		goto L48
	}
L42:
	;
	v149 = F__Z10trx_createv(m)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	F__Z21trx_start_for_ddl_lowP5trx_t(m, v149)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v153 = F__Z15lock_sys_tablesP5trx_t(m, v149)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	goto L40
L46:
	;
	{
		m.ExcTag = uint32(v156)
		m.ExcVals[0] = uint64(v157)
		m.ExcPending = 1
	}
	goto L1
L47:
	;
	v166 = v164
	goto L50
L48:
	;
	goto L49
L49:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = int32(0)
	if v173 != 0 {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	F___wrap_free(m, v166)
	mBase = m.M
	if v168 != 0 {
		v166 = v168
		goto L50
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	goto L51
L53:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4)))
	F___wrap_free(m, v173)
	mBase = m.M
	goto L55
L54:
	;
	goto L55
L55:
	;
	goto L46
L56:
	;
	F__ZN5trx_t4freeEv(m, v149)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L1
	} else {
		goto L107
	}
L57:
	;
	v386 = F__ZN5trx_t8rollbackEPKy(m, v149, int32(0))
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L1
	} else {
		goto L106
	}
L58:
	;
	goto L59
L59:
	;
	v181 = int32(0)
	v185 = base.AtomicRmwCmpxchg32(m, int32(18741824), v181, v181, int32(2147483647))
	goto L63
L60:
	;
	if v185 != 0 {
		goto L66
	} else {
		goto L67
	}
L62:
	;
	goto L60
L63:
	;
	goto L65
L65:
	;
	goto L62
L66:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L1
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 4)))
	if v192 != 0 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L68
L70:
	;
	goto L88
L71:
	;
	v193 = v192
	goto L74
L72:
	;
	goto L73
L73:
	;
	v285 = int32(0)
	goto L70
L74:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 16, 1))))
	if v225 == int32(1) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	goto L73
L76:
	;
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 8, 8)))
	v229 = m.G0
	goto L79
L77:
	;
	goto L78
L78:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	if v248 != 0 {
		v193 = v248
		goto L74
	} else {
		goto L87
	}
L79:
	;
	v230 = F__Z16pars_info_createv(m)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	if v236 != 0 {
		v285 = v236
		goto L70
	} else {
		goto L86
	}
L81:
	;
	m.ExcPending = 0
	m.G0 = v229
	F__ZSt9terminatev(m)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L1
	} else {
		goto L85
	}
L82:
	;
	F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v230, int32(8668071), v228)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v236 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v230, int32(8940793), v149)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L81
	} else {
		goto L84
	}
L84:
	;
	goto L80
L85:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L86:
	;
	goto L78
L87:
	;
	goto L75
L88:
	;
	v314 = int32(18741824)
	goto L92
L89:
	;
	if v285 != 0 {
		v356 = v285
		goto L57
	} else {
		goto L104
	}
L91:
	;
	goto L89
L92:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v326 = int32(1)
	v330 = v325 & int32(2147483647)
	if v330 != v326 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if v337 != 0 {
		goto L101
	} else {
		goto L102
	}
L94:
	;
	v333 = v325 - v326
	goto L96
L95:
	;
	v333 = int32(0)
	goto L96
L96:
	;
	if v330 != int32(2147483647) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v337 = v333
	goto L99
L98:
	;
	v337 = int32(0)
	goto L99
L99:
	;
	v339 = base.AtomicRmwCmpxchg32(m, v314, int32(0), v325, v337)
	if v339 != v325 {
		goto L92
	} else {
		goto L100
	}
L100:
	;
	goto L93
L101:
	;
	goto L91
L102:
	;
	v341 = int32(0)
	if base.B2i32(v324 == v341)&base.B2i32(v341 <= v325) != 0 {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	F___wasilibc_futex_wake_wasix(m, v314, v330)
	mBase = m.M
	goto L101
L104:
	;
	F__ZN5trx_t6commitEv(m, v149)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L1
	} else {
		goto L105
	}
L105:
	;
	v391 = int32(9)
	goto L56
L106:
	;
	v391 = v356
	goto L56
L107:
	;
	v425 = v391
	goto L18
L108:
	;
	v455 = v454
	goto L111
L109:
	;
	goto L110
L110:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 72, 4))) = int32(0)
	if v532 != 0 {
		goto L118
	} else {
		goto L119
	}
L111:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4)))
	if v455 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	goto L110
L113:
	;
	if v487 != 0 {
		v455 = v487
		goto L111
	} else {
		goto L117
	}
L114:
	;
	F_dlfree(m, v455)
	mBase = m.M
	goto L113
L115:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v491 == int32(0) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v495 = F_malloc_usable_size(m, v455)
	mBase = m.M
	v498 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v495))
	goto L114
L117:
	;
	goto L112
L118:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 76, 4)))
	if v532 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L119:
	;
	goto L120
L120:
	;
	switch v425 {
	case 0:
		goto L127
	default:
		v3511 = v35
		goto L126
	case 9:
		goto L125
	}
L121:
	;
	goto L120
L122:
	;
	F_dlfree(m, v532)
	mBase = m.M
	goto L121
L123:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v539 == int32(0) {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v543 = F_malloc_usable_size(m, v532)
	mBase = m.M
	v546 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v543))
	goto L122
L125:
	;
	F__Z21sql_print_informationPKcz(m, int32(8843851), int32(0))
	mBase = m.M
	v3545 = m.ExcPending
	if v3545 != 0 {
		goto L1
	} else {
		goto L625
	}
L126:
	;
	v3540 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27550000, 0, 1))) = uint8(v3540)
	v4518 = v3511
	goto L3
L127:
	;
	v548 = int32(0)
	v550 = m.G0
	v552 = v550 - int32(48)
	m.G0 = v552
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 44, 4))) = int32(16875360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 40, 4))) = int32(12462)
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741872, 0, 4)))
	v562 = F__ZL31scan_system_tablespace_metadataP12dict_table_tNSt3__28functionIF7dberr_tyN3st_4spanIKcEEEEE(m, v559, v552+int32(32))
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L1
	} else {
		goto L128
	}
L128:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 44, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 4, 4)))
	if v565 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	goto L132
L130:
	;
	goto L131
L131:
	;
	switch v562 {
	case 0:
		goto L138
	default:
		v3473 = v35
		v3478 = v40
		v3485 = v2
		v3489, v3489__h = v15, v15__h
		v3490 = v562
		goto L137
	case 9:
		goto L139
	}
L132:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 32, 4)))
	m.T0[v565].(func(*base.Module, int32))(m, v566)
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	goto L131
L134:
	;
	m.ExcPending = 0
	m.G0 = v552
	F__ZSt9terminatev(m)
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L1
	} else {
		goto L136
	}
L135:
	;
	goto L133
L136:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L137:
	;
	m.G0 = v552 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3473)), 792, 4))) = v3490
	if v3490 == int32(0) {
		v3552 = v3473
		v3557 = v3478
		v3564 = v3485
		v3568, v3568__h = v3489, v3489__h
		goto L7
	} else {
		goto L624
	}
L138:
	;
	v586 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 20, 8))) = v586
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 8, 8))) = v586
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 4, 4))) = v552 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 16, 4))) = v552 + int32(20)
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v600) {
		goto L145
	} else {
		goto L146
	}
L139:
	;
	goto L140
L140:
	;
	F__Z21sql_print_informationPKcz(m, int32(8852376), int32(0))
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	m.ExcPending = 0
	m.G0 = v552
	F__ZSt9terminatev(m)
	mBase = m.M
	v585 = m.ExcPending
	if v585 != 0 {
		goto L1
	} else {
		goto L144
	}
L143:
	;
	v3473 = v35
	v3478 = v40
	v3485 = v2
	v3489, v3489__h = v15, v15__h
	v3490 = int32(0)
	goto L137
L144:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L145:
	;
	v604 = int32(64)
	goto L147
L146:
	;
	v604 = int32(base.Ui32(int32(1048576)) >> (uint(v600) % 32))
	goto L147
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 28, 4))) = v604
	v607 = v552 + int32(16)
	v608 = m.G0
	v610 = v608 - int32(48)
	m.G0 = v610
	v613 = v552 + int32(4)
	v614 = m.G0
	v616 = v614 - int32(736)
	m.G0 = v616
	goto L148
L148:
	;
	v619 = v616 + int32(16)
	v620 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 688, 4))) = v620
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 160, 4))) = v620
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 12, 4))) = v620
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 20, 4))) = v616 + int32(48)
	v635 = v616 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 176, 4))) = v635
	v638 = v616 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 168, 4))) = v638
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 164, 4))) = v638
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 172, 4))) = v635
	goto L151
L149:
	;
	v1470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 12, 4)))
	F__ZN5mtr_tD2Ev(m, v619)
	mBase = m.M
	v1472 = m.ExcPending
	if v1472 != 0 {
		goto L1
	} else {
		goto L272
	}
L150:
	;
	m.ExcPending = 0
	m.G0 = v616
	F__ZSt9terminatev(m)
	mBase = m.M
	v1469 = m.ExcPending
	if v1469 != 0 {
		goto L1
	} else {
		goto L271
	}
L151:
	;
	v642 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 12, 4))) = v642
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 688, 4))) = v642
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 160, 4))) = v642
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 4, 2))) = uint16(v642)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 0, 4))) = v642
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 16, 4))) = v642
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 712, 4))) = v642
	v663 = v616 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 176, 4))) = v663
	v666 = v616 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 168, 4))) = v666
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 164, 4))) = v666
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 172, 4))) = v663
	v670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 6, 1))))
	v672 = v670 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 6, 1))) = uint8(v672)
	goto L152
L152:
	;
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, v619, v645)
	mBase = m.M
	v675 = m.ExcPending
	if v675 != 0 {
		goto L150
	} else {
		goto L153
	}
L153:
	;
	v676 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 32, 4))))
	v684 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v676<<(uint(int64(32))%64), int32(1), int32(0), int32(16), v619, v616+int32(12))
	mBase = m.M
	v685 = m.ExcPending
	if v685 != 0 {
		goto L150
	} else {
		goto L155
	}
L154:
	;
	F__ZN5mtr_t6commitEv(m, v619)
	mBase = m.M
	v1431 = m.ExcPending
	if v1431 != 0 {
		goto L150
	} else {
		goto L270
	}
L155:
	;
	if v684 == int32(0) {
		goto L154
	} else {
		goto L156
	}
L156:
	;
	v689 = v552 + int32(8)
	v692 = v548
	v702 = v2
	v719 = v684
	goto L157
L157:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 76, 4)))
	if base.Ui32(v722) <= base.Ui32(v702) {
		goto L154
	} else {
		goto L159
	}
L159:
	;
	v724 = base.I64_extend_i32_u(v702)
	v726 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27588872, 0, 8)))
	if base.Ui64(v724) <= base.Ui64(v726-int64(1)) {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 24, 4)))
	v692 = v1366
	v702 = v1396 + v702
	v719 = v1393
	goto L157
L161:
	;
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 32, 4)))
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v742 != 0 {
		goto L166
	} else {
		goto L167
	}
L162:
	;
	v731 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27589016, 0, 4))))
	if base.Ui64(v724) < base.Ui64(v726+v731) {
		v1366 = v692
		v1393 = v719
		goto L160
	} else {
		goto L163
	}
L163:
	;
	v735 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27588880, 0, 8)))
	if base.Ui64(v724) < base.Ui64(v735) {
		goto L161
	} else {
		goto L164
	}
L164:
	;
	if base.Ui64(v724) < base.Ui64(v735+v731) {
		v1366 = v692
		v1393 = v719
		goto L160
	} else {
		goto L165
	}
L165:
	;
	goto L161
L166:
	;
	v745 = v742
	goto L168
L167:
	;
	v745 = v744
	goto L168
L168:
	;
	v747 = v702 & (int32(0) - v745)
	if v692 != v747 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v758 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v742)<<(uint(int64(32))%64)|v724, int32(1), int32(0), int32(16), v619, v616+int32(12))
	mBase = m.M
	v759 = m.ExcPending
	if v759 != 0 {
		goto L150
	} else {
		goto L172
	}
L170:
	;
	v764 = v744
	v765 = v719
	goto L171
L171:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 168, 4)))
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v779 = base.B2i32(base.Ui32(v769) < base.Ui32(int32(14)))
	if base.Ui32(v769) < base.Ui32(int32(14)) {
		goto L174
	} else {
		goto L175
	}
L172:
	;
	if v758 == int32(0) {
		goto L154
	} else {
		goto L173
	}
L173:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v764 = v763
	v765 = v758
	goto L171
L174:
	;
	v780 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v769)%32))+int32(6))>>(uint(int32(3))%32)) + int32(24)
	goto L176
L175:
	;
	v780 = int32(40)
	goto L176
L176:
	;
	if base.Ui32(v769) < base.Ui32(int32(14)) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v787 = int32(20) - v769
	goto L179
L178:
	;
	v787 = int32(6)
	goto L179
L179:
	;
	v790 = v766 + v780*int32(base.Ui32((v764-int32(1))&v702)>>(uint(v787)%32))
	v791 = base.I32_rem_u_s(v702, v764)
	if v791 != 0 {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	v1366 = v747
	v1393 = v765
	goto L160
L181:
	;
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790+int32(170))), 0, 4)))
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 4)))
	if v1080 == int32(0) {
		v1122 = v689
		v1124 = v689
		goto L201
	} else {
		goto L202
	}
L182:
	;
	if base.Ui32(v769) < base.Ui32(int32(14)) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v795 = int32(base.Ui32(int32(1048576)) >> (uint(v769) % 32))
	goto L185
L184:
	;
	v795 = int32(64)
	goto L185
L185:
	;
	if v795 == int32(0) {
		goto L181
	} else {
		goto L186
	}
L186:
	;
	if base.Ui32(v795) < base.Ui32(int32(4)) {
		goto L189
	} else {
		goto L190
	}
L187:
	;
	if v1013 == int32(2) {
		goto L180
	} else {
		goto L199
	}
L188:
	;
	v961 = v930<<(uint(int32(1))%32) - int32(2)
	v963 = v927
	v966 = v930
	goto L196
L189:
	;
	v927 = int32(0)
	v930 = v795
	goto L188
L190:
	;
	goto L191
L191:
	;
	v808 = v795 & int32(2097148)
	v809 = v808
	v836, v836__h = 0x0, 0x0
	v837, v837__h = base.Simd_p_fx182(m, v795, 0xffffffff00000000, 0xfffffffdfffffffe)
	goto L192
L192:
	;
	v842 = int32(1)
	v846 = int32(3)
	v845, v845__h, v847, v847__h = base.Simd_p_fx183(m, v837, v837__h, 0xfffffffefffffffe, 0xfffffffefffffffe)
	v851 = int32(174)
	v853 = int32(2)
	v863 = int32(0)
	v869, v869__h = base.Simd_p_v128_load8_splat(m, v790+base.Simd_p_i32x4_extract_lane(v847, v847__h, v863)+v851, v863)
	v872, v872__h = base.Simd_p_v128_load8_lane(m, v790+base.Simd_p_i32x4_extract_lane(v847, v847__h, v842)+v851, v863, v842, v869, v869__h)
	v875, v875__h = base.Simd_p_v128_load8_lane(m, v790+base.Simd_p_i32x4_extract_lane(v847, v847__h, v853)+v851, v863, v853, v872, v872__h)
	v878, v878__h = base.Simd_p_v128_load8_lane(m, v790+base.Simd_p_i32x4_extract_lane(v847, v847__h, v846)+v851, v863, v846, v875, v875__h)
	v880, v880__h = base.Simd_p_fx184(m, v878, v878__h)
	v884, v884__h = base.Simd_p_v128_and(v845, v845__h, 0x600000006, 0x600000006)
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v880, v880__h, v863)) >> (uint(base.Simd_p_i32x4_extract_lane(v884, v884__h, v863)) % 32)))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v842, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v880, v880__h, v842))>>(uint(base.Simd_p_i32x4_extract_lane(v884, v884__h, v842))%32)))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v853, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v880, v880__h, v853))>>(uint(base.Simd_p_i32x4_extract_lane(v884, v884__h, v853))%32)))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v846, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v880, v880__h, v846))>>(uint(base.Simd_p_i32x4_extract_lane(v884, v884__h, v846))%32)))
	v911, v911__h = base.Simd_p_fx185(m, 0x100000001, 0x100000001, __sv1, __sv1__h, v836, v836__h)
	v915 = v809 - int32(4)
	if v915 != 0 {
		v809 = v915
		v836, v836__h = v911, v911__h
		v837, v837__h = base.Simd_p_i32x4_add(v837, v837__h, 0xfffffffcfffffffc, 0xfffffffcfffffffc)
		goto L192
	} else {
		goto L194
	}
L193:
	;
	v918, v918__h = base.Simd_p_fx104(m, v911, v911__h, v880, v880__h)
	__sv5, __sv5__h = base.Simd_p_fx97(m, v918, v918__h)
	v923 = base.Simd_p_i32x4_extract_lane(__sv5, __sv5__h, int32(0))
	if v795 == v808 {
		v1013 = v923
		goto L187
	} else {
		goto L195
	}
L194:
	;
	goto L193
L195:
	;
	v927 = v923
	v930 = v795 & int32(3)
	goto L188
L196:
	;
	v998 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790+int32(base.Ui32(v961)>>(uint(int32(3))%32))+int32(174))), 0, 1))))
	v1004 = int32(1)
	v1006 = (int32(base.Ui32(v998)>>(uint(v961&int32(6))%32))^int32(-1))&v1004 + v963
	v1010 = v966 - v1004
	if v1010 != 0 {
		v961 = v961 - int32(2)
		v963 = v1006
		v966 = v1010
		goto L196
	} else {
		goto L198
	}
L197:
	;
	v1013 = v1006
	goto L187
L198:
	;
	goto L197
L199:
	;
	goto L181
L200:
	;
	v1326 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1290)), 20, 4))) = int32(base.Ui32((v1079^base.I32_rotr(v1079, int32(16)))&int32(-16711936))>>(uint(v1326)%32)) ^ base.I32_rotr(v1079, v1326)
	goto L180
L201:
	;
	v1155 = F__Znwm(m, int32(24))
	mBase = m.M
	v1156 = m.ExcPending
	if v1156 != 0 {
		goto L150
	} else {
		goto L213
	}
L202:
	;
	v1084 = v1080
	goto L203
L203:
	;
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 16, 4)))
	if base.Ui32(v702) < base.Ui32(v1115) {
		goto L205
	} else {
		goto L206
	}
L204:
	;
	v1122 = v1084
	v1124 = v1084 + int32(4)
	goto L201
L205:
	;
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 0, 4)))
	if v1117 != 0 {
		v1084 = v1117
		goto L203
	} else {
		goto L208
	}
L206:
	;
	goto L207
L207:
	;
	if base.Ui32(v702) <= base.Ui32(v1115) {
		goto L209
	} else {
		goto L210
	}
L208:
	;
	v1122 = v1084
	v1124 = v1084
	goto L201
L209:
	;
	v1290 = v1084
	goto L200
L210:
	;
	goto L211
L211:
	;
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 4, 4)))
	if v1119 != 0 {
		v1084 = v1119
		goto L203
	} else {
		goto L212
	}
L212:
	;
	goto L204
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 16, 4))) = v702
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 8, 4))) = v1122
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 0, 4))) = v1155
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4)))
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1164)), 0, 4)))
	if v1165 != 0 {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4))) = v1165
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 0, 4)))
	v1168 = v1167
	goto L216
L215:
	;
	v1168 = v1155
	goto L216
L216:
	;
	v1169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 4, 4)))
	v1173 = base.B2i32(v1169 == v1168)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1168)), 12, 1))) = uint8(v1173)
	if v1169 == v1168 {
		goto L218
	} else {
		goto L219
	}
L217:
	;
	v1285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 8, 4))) = v1285 + int32(1)
	v1290 = v1155
	goto L200
L218:
	;
	goto L217
L219:
	;
	v1176 = v1168
	goto L220
L220:
	;
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 8, 4)))
	v1181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 12, 1))))
	if v1181 != 0 {
		goto L218
	} else {
		goto L222
	}
L221:
	;
	v1241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 0, 4)))
	if v1241 != v1176 {
		goto L253
	} else {
		goto L254
	}
L222:
	;
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 8, 4)))
	v1183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 0, 4)))
	if v1183 == v1180 {
		goto L225
	} else {
		goto L226
	}
L223:
	;
	goto L221
L224:
	;
	if v1169 != v1182 {
		v1176 = v1182
		goto L220
	} else {
		goto L251
	}
L225:
	;
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 4, 4)))
	if v1185 == int32(0) {
		goto L228
	} else {
		goto L229
	}
L226:
	;
	goto L227
L227:
	;
	if v1183 == int32(0) {
		goto L223
	} else {
		goto L249
	}
L228:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 0, 4)))
	if v1195 == v1176 {
		goto L232
	} else {
		goto L233
	}
L229:
	;
	v1188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1185)), 12, 1))))
	if v1188 != 0 {
		goto L228
	} else {
		goto L230
	}
L230:
	;
	v1189 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 12, 1))) = uint8(v1189)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 12, 1))) = uint8(base.B2i32(v1169 == v1182))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1185)), 12, 1))) = uint8(v1189)
	goto L224
L231:
	;
	v1214 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 12, 1))) = uint8(v1214)
	v1216 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 12, 1))) = uint8(v1216)
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 0, 4)))
	v1219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 0, 4))) = v1219
	if v1219 != 0 {
		goto L242
	} else {
		goto L243
	}
L232:
	;
	v1212 = v1180
	v1213 = v1182
	goto L231
L233:
	;
	goto L234
L234:
	;
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 4, 4)))
	v1198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 4, 4))) = v1198
	if v1198 != 0 {
		goto L235
	} else {
		goto L236
	}
L235:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 8, 4))) = v1180
	v1201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 8, 4)))
	v1202 = v1201
	goto L237
L236:
	;
	v1202 = v1182
	goto L237
L237:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 8, 4))) = v1202
	v1204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 0, 4)))
	if v1204 == v1180 {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 0, 4))) = v1180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 8, 4))) = v1197
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 8, 4)))
	v1212 = v1197
	v1213 = v1210
	goto L231
L239:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 0, 4))) = v1197
	goto L238
L240:
	;
	goto L241
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 4, 4))) = v1197
	goto L238
L242:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1219)), 8, 4))) = v1213
	goto L244
L243:
	;
	goto L244
L244:
	;
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 8, 4))) = v1222
	v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222)), 0, 4)))
	if v1224 == v1213 {
		goto L246
	} else {
		goto L247
	}
L245:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 4, 4))) = v1213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 8, 4))) = v1218
	goto L217
L246:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222)), 0, 4))) = v1218
	goto L245
L247:
	;
	goto L248
L248:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222)), 4, 4))) = v1218
	goto L245
L249:
	;
	v1232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 12, 1))))
	if v1232 != 0 {
		goto L223
	} else {
		goto L250
	}
L250:
	;
	v1233 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 12, 1))) = uint8(v1233)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 12, 1))) = uint8(base.B2i32(v1169 == v1182))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 12, 1))) = uint8(v1233)
	goto L224
L251:
	;
	goto L218
L252:
	;
	v1259 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1257)), 12, 1))) = uint8(v1259)
	v1261 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 12, 1))) = uint8(v1261)
	v1263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 4, 4)))
	v1264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 4, 4))) = v1264
	if v1264 != 0 {
		goto L263
	} else {
		goto L264
	}
L253:
	;
	v1257 = v1180
	v1258 = v1182
	goto L252
L254:
	;
	goto L255
L255:
	;
	v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1241)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 0, 4))) = v1243
	if v1243 != 0 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1243)), 8, 4))) = v1180
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 8, 4)))
	v1247 = v1246
	goto L258
L257:
	;
	v1247 = v1182
	goto L258
L258:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1241)), 8, 4))) = v1247
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1247)), 0, 4)))
	if v1249 == v1180 {
		goto L260
	} else {
		goto L261
	}
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1241)), 4, 4))) = v1180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 8, 4))) = v1241
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1241)), 8, 4)))
	v1257 = v1241
	v1258 = v1255
	goto L252
L260:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1247)), 0, 4))) = v1241
	goto L259
L261:
	;
	goto L262
L262:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1247)), 4, 4))) = v1241
	goto L259
L263:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1264)), 8, 4))) = v1258
	goto L265
L264:
	;
	goto L265
L265:
	;
	v1267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 8, 4))) = v1267
	v1269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1267)), 0, 4)))
	if v1269 == v1258 {
		goto L267
	} else {
		goto L268
	}
L266:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 0, 4))) = v1258
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 8, 4))) = v1263
	goto L218
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1267)), 0, 4))) = v1263
	goto L266
L268:
	;
	goto L269
L269:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1267)), 4, 4))) = v1263
	goto L266
L270:
	;
	goto L149
L271:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L272:
	;
	m.G0 = v616 + int32(736)
	if v1470 == int32(0) {
		goto L273
	} else {
		goto L274
	}
L273:
	;
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v1480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 76, 4)))
	v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549960, 0, 4)))
	v1484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549956, 0, 4)))
	if v1482 == v1484 {
		v1637 = v548
		goto L276
	} else {
		goto L277
	}
L274:
	;
	v3375 = v1470
	goto L275
L275:
	;
	m.G0 = v610 + int32(48)
	switch v3375 {
	case 0:
		goto L595
	default:
		goto L594
	case 9:
		v3454 = int32(0)
		goto L593
	}
L276:
	;
	goto L289
L277:
	;
	v1488 = base.I32_div_s(v1482-v1484, int32(208))
	if base.Ui32(int32(4)) <= base.Ui32(v1488) {
		goto L278
	} else {
		goto L279
	}
L278:
	;
	v1494 = v1488 & int32(-4)
	v1495 = v1484 + int32(648)
	v1498 = v1494
	v1514, v1514__h = v15, v15__h
	goto L281
L279:
	;
	v1561 = v548
	v1569 = v2
	goto L280
L280:
	;
	v1596 = v1569*int32(208) + v1484 + int32(24)
	v1599 = v1561
	v1601 = v1488 - v1569
	goto L285
L281:
	;
	v1533 = int32(0)
	v1544, v1544__h = base.Simd_p_fx176(m, v1495-int32(624), v1495-int32(416), v1495-int32(208), v1495, v1514, v1514__h)
	v1548 = v1498 - int32(4)
	if v1548 != 0 {
		v1495 = v1495 + int32(832)
		v1498 = v1548
		v1514, v1514__h = v1544, v1544__h
		goto L281
	} else {
		goto L283
	}
L282:
	;
	v1551, v1551__h = base.Simd_p_fx96(m, v1544, v1544__h)
	__sv6, __sv6__h = base.Simd_p_fx97(m, v1551, v1551__h)
	v1556 = base.Simd_p_i32x4_extract_lane(__sv6, __sv6__h, int32(0))
	if v1488 == v1494 {
		v1637 = v1556
		goto L276
	} else {
		goto L284
	}
L283:
	;
	goto L282
L284:
	;
	v1561 = v1556
	v1569 = v1494
	goto L280
L285:
	;
	v1628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1596)), 0, 4)))
	v1629 = v1628 + v1599
	v1633 = v1601 - int32(1)
	if v1633 != 0 {
		v1596 = v1596 + int32(208)
		v1599 = v1629
		v1601 = v1633
		goto L285
	} else {
		goto L287
	}
L286:
	;
	v1637 = v1629
	goto L276
L287:
	;
	goto L286
L288:
	;
	v3375 = v3343
	goto L275
L289:
	;
	v1666 = int32(0)
	v1668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741896, 0, 4)))
	v1670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741892, 0, 4)))
	v1672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741888, 0, 4)))
	v1674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741884, 0, 4)))
	v1676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741880, 0, 4)))
	v1678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741876, 0, 4)))
	v1680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741872, 0, 4)))
	if v1680 == v1666 {
		v1731 = v1666
		goto L292
	} else {
		goto L293
	}
L290:
	;
	v3343 = v3120
	goto L288
L291:
	;
	m.ExcPending = 0
	m.G0 = v610
	F__ZSt9terminatev(m)
	mBase = m.M
	v3340 = m.ExcPending
	if v3340 != 0 {
		goto L1
	} else {
		goto L592
	}
L292:
	;
	if v1678 == int32(0) {
		v1811 = v1731
		goto L304
	} else {
		goto L305
	}
L293:
	;
	v1683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1680)), 92, 4)))
	if v1683 == int32(0) {
		v1731 = v1666
		goto L292
	} else {
		goto L294
	}
L294:
	;
	v1686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 24, 4)))
	v1688 = v1683
	v1689 = v1666
	goto L295
L295:
	;
	v1719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688)), 20, 4)))
	if v1719 != int32(-1) {
		goto L297
	} else {
		goto L298
	}
L296:
	;
	v1731 = v1727
	goto L292
L297:
	;
	v1722 = base.I32_rem_u_s(v1719, v1686)
	v1723 = v1719 - v1722
	if base.Ui32(v1723) < base.Ui32(v1689) {
		goto L300
	} else {
		goto L301
	}
L298:
	;
	v1727 = v1689
	goto L299
L299:
	;
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688)), 60, 4)))
	if v1728 != 0 {
		v1688 = v1728
		v1689 = v1727
		goto L295
	} else {
		goto L303
	}
L300:
	;
	v1725 = v1689
	goto L302
L301:
	;
	v1725 = v1723
	goto L302
L302:
	;
	v1727 = v1725
	goto L299
L303:
	;
	goto L296
L304:
	;
	if v1676 == int32(0) {
		v1891 = v1811
		goto L316
	} else {
		goto L317
	}
L305:
	;
	v1763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1678)), 92, 4)))
	if v1763 == int32(0) {
		v1811 = v1731
		goto L304
	} else {
		goto L306
	}
L306:
	;
	v1767 = v1763
	v1768 = v1731
	goto L307
L307:
	;
	v1798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1767)), 20, 4)))
	if v1798 != int32(-1) {
		goto L309
	} else {
		goto L310
	}
L308:
	;
	v1811 = v1807
	goto L304
L309:
	;
	v1801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 24, 4)))
	v1802 = base.I32_rem_u_s(v1798, v1801)
	v1803 = v1798 - v1802
	if base.Ui32(v1803) < base.Ui32(v1768) {
		goto L312
	} else {
		goto L313
	}
L310:
	;
	v1807 = v1768
	goto L311
L311:
	;
	v1808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1767)), 60, 4)))
	if v1808 != 0 {
		v1767 = v1808
		v1768 = v1807
		goto L307
	} else {
		goto L315
	}
L312:
	;
	v1805 = v1768
	goto L314
L313:
	;
	v1805 = v1803
	goto L314
L314:
	;
	v1807 = v1805
	goto L311
L315:
	;
	goto L308
L316:
	;
	if v1674 == int32(0) {
		v1971 = v1891
		goto L328
	} else {
		goto L329
	}
L317:
	;
	v1843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1676)), 92, 4)))
	if v1843 == int32(0) {
		v1891 = v1811
		goto L316
	} else {
		goto L318
	}
L318:
	;
	v1847 = v1843
	v1848 = v1811
	goto L319
L319:
	;
	v1878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1847)), 20, 4)))
	if v1878 != int32(-1) {
		goto L321
	} else {
		goto L322
	}
L320:
	;
	v1891 = v1887
	goto L316
L321:
	;
	v1881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 24, 4)))
	v1882 = base.I32_rem_u_s(v1878, v1881)
	v1883 = v1878 - v1882
	if base.Ui32(v1883) < base.Ui32(v1848) {
		goto L324
	} else {
		goto L325
	}
L322:
	;
	v1887 = v1848
	goto L323
L323:
	;
	v1888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1847)), 60, 4)))
	if v1888 != 0 {
		v1847 = v1888
		v1848 = v1887
		goto L319
	} else {
		goto L327
	}
L324:
	;
	v1885 = v1848
	goto L326
L325:
	;
	v1885 = v1883
	goto L326
L326:
	;
	v1887 = v1885
	goto L323
L327:
	;
	goto L320
L328:
	;
	if v1672 == int32(0) {
		v2051 = v1971
		goto L340
	} else {
		goto L341
	}
L329:
	;
	v1923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1674)), 92, 4)))
	if v1923 == int32(0) {
		v1971 = v1891
		goto L328
	} else {
		goto L330
	}
L330:
	;
	v1927 = v1923
	v1928 = v1891
	goto L331
L331:
	;
	v1958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 20, 4)))
	if v1958 != int32(-1) {
		goto L333
	} else {
		goto L334
	}
L332:
	;
	v1971 = v1967
	goto L328
L333:
	;
	v1961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 24, 4)))
	v1962 = base.I32_rem_u_s(v1958, v1961)
	v1963 = v1958 - v1962
	if base.Ui32(v1963) < base.Ui32(v1928) {
		goto L336
	} else {
		goto L337
	}
L334:
	;
	v1967 = v1928
	goto L335
L335:
	;
	v1968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 60, 4)))
	if v1968 != 0 {
		v1927 = v1968
		v1928 = v1967
		goto L331
	} else {
		goto L339
	}
L336:
	;
	v1965 = v1928
	goto L338
L337:
	;
	v1965 = v1963
	goto L338
L338:
	;
	v1967 = v1965
	goto L335
L339:
	;
	goto L332
L340:
	;
	if v1670 == int32(0) {
		v2131 = v2051
		goto L352
	} else {
		goto L353
	}
L341:
	;
	v2003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1672)), 92, 4)))
	if v2003 == int32(0) {
		v2051 = v1971
		goto L340
	} else {
		goto L342
	}
L342:
	;
	v2007 = v2003
	v2008 = v1971
	goto L343
L343:
	;
	v2038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2007)), 20, 4)))
	if v2038 != int32(-1) {
		goto L345
	} else {
		goto L346
	}
L344:
	;
	v2051 = v2047
	goto L340
L345:
	;
	v2041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 24, 4)))
	v2042 = base.I32_rem_u_s(v2038, v2041)
	v2043 = v2038 - v2042
	if base.Ui32(v2043) < base.Ui32(v2008) {
		goto L348
	} else {
		goto L349
	}
L346:
	;
	v2047 = v2008
	goto L347
L347:
	;
	v2048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2007)), 60, 4)))
	if v2048 != 0 {
		v2007 = v2048
		v2008 = v2047
		goto L343
	} else {
		goto L351
	}
L348:
	;
	v2045 = v2008
	goto L350
L349:
	;
	v2045 = v2043
	goto L350
L350:
	;
	v2047 = v2045
	goto L347
L351:
	;
	goto L344
L352:
	;
	if v1668 == int32(0) {
		v2211 = v2131
		goto L364
	} else {
		goto L365
	}
L353:
	;
	v2083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670)), 92, 4)))
	if v2083 == int32(0) {
		v2131 = v2051
		goto L352
	} else {
		goto L354
	}
L354:
	;
	v2087 = v2083
	v2088 = v2051
	goto L355
L355:
	;
	v2118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 20, 4)))
	if v2118 != int32(-1) {
		goto L357
	} else {
		goto L358
	}
L356:
	;
	v2131 = v2127
	goto L352
L357:
	;
	v2121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 24, 4)))
	v2122 = base.I32_rem_u_s(v2118, v2121)
	v2123 = v2118 - v2122
	if base.Ui32(v2123) < base.Ui32(v2088) {
		goto L360
	} else {
		goto L361
	}
L358:
	;
	v2127 = v2088
	goto L359
L359:
	;
	v2128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 60, 4)))
	if v2128 != 0 {
		v2087 = v2128
		v2088 = v2127
		goto L355
	} else {
		goto L363
	}
L360:
	;
	v2125 = v2088
	goto L362
L361:
	;
	v2125 = v2123
	goto L362
L362:
	;
	v2127 = v2125
	goto L359
L363:
	;
	goto L356
L364:
	;
	if base.Ui32(v2211) < base.Ui32(v1637) {
		goto L377
	} else {
		goto L378
	}
L365:
	;
	v2163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1668)), 92, 4)))
	if v2163 == int32(0) {
		v2211 = v2131
		goto L364
	} else {
		goto L366
	}
L366:
	;
	v2167 = v2163
	v2168 = v2131
	goto L367
L367:
	;
	v2198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2167)), 20, 4)))
	if v2198 != int32(-1) {
		goto L369
	} else {
		goto L370
	}
L368:
	;
	v2211 = v2207
	goto L364
L369:
	;
	v2201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 24, 4)))
	v2202 = base.I32_rem_u_s(v2198, v2201)
	v2203 = v2198 - v2202
	if base.Ui32(v2203) < base.Ui32(v2168) {
		goto L372
	} else {
		goto L373
	}
L370:
	;
	v2207 = v2168
	goto L371
L371:
	;
	v2208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2167)), 60, 4)))
	if v2208 != 0 {
		v2167 = v2208
		v2168 = v2207
		goto L367
	} else {
		goto L375
	}
L372:
	;
	v2205 = v2168
	goto L374
L373:
	;
	v2205 = v2203
	goto L374
L374:
	;
	v2207 = v2205
	goto L371
L375:
	;
	goto L368
L376:
	;
	v2987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 20, 4)))
	if v2987 == int32(0) {
		goto L550
	} else {
		goto L551
	}
L377:
	;
	v2242 = v1637
	goto L379
L378:
	;
	v2242 = v2211
	goto L379
L379:
	;
	if base.Ui32(v1480) <= base.Ui32(v2242) {
		goto L376
	} else {
		goto L380
	}
L380:
	;
	v2245 = v552 + int32(20)
	v2247 = v552 + int32(8)
	v2258 = v1480
	goto L381
L381:
	;
	v2280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2247)), 0, 4)))
	if v2280 == int32(0) {
		v2322 = v2247
		v2323 = v2247
		goto L384
	} else {
		goto L385
	}
L382:
	;
	goto L376
L383:
	;
	v2521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2492)), 20, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v2521-int32(2)) {
		goto L454
	} else {
		goto L455
	}
L384:
	;
	v2355 = F__Znwm(m, int32(24))
	mBase = m.M
	v2356 = m.ExcPending
	if v2356 != 0 {
		goto L291
	} else {
		goto L396
	}
L385:
	;
	v2286 = v2280
	goto L386
L386:
	;
	v2315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2286)), 16, 4)))
	if base.Ui32(v2258) < base.Ui32(v2315) {
		goto L388
	} else {
		goto L389
	}
L387:
	;
	v2322 = v2286
	v2323 = v2286 + int32(4)
	goto L384
L388:
	;
	v2317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2286)), 0, 4)))
	if v2317 != 0 {
		v2286 = v2317
		goto L386
	} else {
		goto L391
	}
L389:
	;
	goto L390
L390:
	;
	if base.Ui32(v2258) <= base.Ui32(v2315) {
		goto L392
	} else {
		goto L393
	}
L391:
	;
	v2322 = v2286
	v2323 = v2286
	goto L384
L392:
	;
	v2492 = v2286
	goto L383
L393:
	;
	goto L394
L394:
	;
	v2319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2286)), 4, 4)))
	if v2319 != 0 {
		v2286 = v2319
		goto L386
	} else {
		goto L395
	}
L395:
	;
	goto L387
L396:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2355)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2355)), 16, 4))) = v2258
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2355)), 8, 4))) = v2322
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2355)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2323)), 0, 4))) = v2355
	v2364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4)))
	v2365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2364)), 0, 4)))
	if v2365 != 0 {
		goto L397
	} else {
		goto L398
	}
L397:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4))) = v2365
	v2367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2323)), 0, 4)))
	v2368 = v2367
	goto L399
L398:
	;
	v2368 = v2355
	goto L399
L399:
	;
	v2369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 4, 4)))
	v2373 = base.B2i32(v2369 == v2368)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2368)), 12, 1))) = uint8(v2373)
	if v2369 == v2368 {
		goto L401
	} else {
		goto L402
	}
L400:
	;
	v2485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 8, 4))) = v2485 + int32(1)
	v2492 = v2355
	goto L383
L401:
	;
	goto L400
L402:
	;
	v2376 = v2368
	goto L403
L403:
	;
	v2380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2376)), 8, 4)))
	v2381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 12, 1))))
	if v2381 != 0 {
		goto L401
	} else {
		goto L405
	}
L404:
	;
	v2441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 0, 4)))
	if v2441 != v2376 {
		goto L436
	} else {
		goto L437
	}
L405:
	;
	v2382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 8, 4)))
	v2383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2382)), 0, 4)))
	if v2383 == v2380 {
		goto L408
	} else {
		goto L409
	}
L406:
	;
	goto L404
L407:
	;
	if v2369 != v2382 {
		v2376 = v2382
		goto L403
	} else {
		goto L434
	}
L408:
	;
	v2385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2382)), 4, 4)))
	if v2385 == int32(0) {
		goto L411
	} else {
		goto L412
	}
L409:
	;
	goto L410
L410:
	;
	if v2383 == int32(0) {
		goto L406
	} else {
		goto L432
	}
L411:
	;
	v2395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 0, 4)))
	if v2395 == v2376 {
		goto L415
	} else {
		goto L416
	}
L412:
	;
	v2388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2385)), 12, 1))))
	if v2388 != 0 {
		goto L411
	} else {
		goto L413
	}
L413:
	;
	v2389 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 12, 1))) = uint8(v2389)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2382)), 12, 1))) = uint8(base.B2i32(v2369 == v2382))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2385)), 12, 1))) = uint8(v2389)
	goto L407
L414:
	;
	v2414 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2412)), 12, 1))) = uint8(v2414)
	v2416 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2413)), 12, 1))) = uint8(v2416)
	v2418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2413)), 0, 4)))
	v2419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2418)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2413)), 0, 4))) = v2419
	if v2419 != 0 {
		goto L425
	} else {
		goto L426
	}
L415:
	;
	v2412 = v2380
	v2413 = v2382
	goto L414
L416:
	;
	goto L417
L417:
	;
	v2397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 4, 4)))
	v2398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2397)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 4, 4))) = v2398
	if v2398 != 0 {
		goto L418
	} else {
		goto L419
	}
L418:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2398)), 8, 4))) = v2380
	v2401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 8, 4)))
	v2402 = v2401
	goto L420
L419:
	;
	v2402 = v2382
	goto L420
L420:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2397)), 8, 4))) = v2402
	v2404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2402)), 0, 4)))
	if v2404 == v2380 {
		goto L422
	} else {
		goto L423
	}
L421:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2397)), 0, 4))) = v2380
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 8, 4))) = v2397
	v2410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2397)), 8, 4)))
	v2412 = v2397
	v2413 = v2410
	goto L414
L422:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2402)), 0, 4))) = v2397
	goto L421
L423:
	;
	goto L424
L424:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2402)), 4, 4))) = v2397
	goto L421
L425:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2419)), 8, 4))) = v2413
	goto L427
L426:
	;
	goto L427
L427:
	;
	v2422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2413)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2418)), 8, 4))) = v2422
	v2424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2422)), 0, 4)))
	if v2424 == v2413 {
		goto L429
	} else {
		goto L430
	}
L428:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2418)), 4, 4))) = v2413
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2413)), 8, 4))) = v2418
	goto L400
L429:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2422)), 0, 4))) = v2418
	goto L428
L430:
	;
	goto L431
L431:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2422)), 4, 4))) = v2418
	goto L428
L432:
	;
	v2432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2383)), 12, 1))))
	if v2432 != 0 {
		goto L406
	} else {
		goto L433
	}
L433:
	;
	v2433 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 12, 1))) = uint8(v2433)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2382)), 12, 1))) = uint8(base.B2i32(v2369 == v2382))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2383)), 12, 1))) = uint8(v2433)
	goto L407
L434:
	;
	goto L401
L435:
	;
	v2459 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2457)), 12, 1))) = uint8(v2459)
	v2461 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 12, 1))) = uint8(v2461)
	v2463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 4, 4)))
	v2464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2463)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 4, 4))) = v2464
	if v2464 != 0 {
		goto L446
	} else {
		goto L447
	}
L436:
	;
	v2457 = v2380
	v2458 = v2382
	goto L435
L437:
	;
	goto L438
L438:
	;
	v2443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2441)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 0, 4))) = v2443
	if v2443 != 0 {
		goto L439
	} else {
		goto L440
	}
L439:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2443)), 8, 4))) = v2380
	v2446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 8, 4)))
	v2447 = v2446
	goto L441
L440:
	;
	v2447 = v2382
	goto L441
L441:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2441)), 8, 4))) = v2447
	v2449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2447)), 0, 4)))
	if v2449 == v2380 {
		goto L443
	} else {
		goto L444
	}
L442:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2441)), 4, 4))) = v2380
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 8, 4))) = v2441
	v2455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2441)), 8, 4)))
	v2457 = v2441
	v2458 = v2455
	goto L435
L443:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2447)), 0, 4))) = v2441
	goto L442
L444:
	;
	goto L445
L445:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2447)), 4, 4))) = v2441
	goto L442
L446:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2464)), 8, 4))) = v2458
	goto L448
L447:
	;
	goto L448
L448:
	;
	v2467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2463)), 8, 4))) = v2467
	v2469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2467)), 0, 4)))
	if v2469 == v2458 {
		goto L450
	} else {
		goto L451
	}
L449:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2463)), 0, 4))) = v2458
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 8, 4))) = v2463
	goto L401
L450:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2467)), 0, 4))) = v2463
	goto L449
L451:
	;
	goto L452
L452:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2467)), 4, 4))) = v2463
	goto L449
L453:
	;
	v2948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v2948) {
		goto L546
	} else {
		goto L547
	}
L454:
	;
	if v2521 != int32(-1) {
		goto L453
	} else {
		goto L457
	}
L455:
	;
	goto L456
L456:
	;
	v2528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4)))
	if v2528 == v2247 {
		goto L376
	} else {
		goto L458
	}
L457:
	;
	goto L376
L458:
	;
	v2530 = v2528
	goto L459
L459:
	;
	v2562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2530)), 16, 4)))
	if base.Ui32(v2258) <= base.Ui32(v2562) {
		goto L376
	} else {
		goto L461
	}
L460:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2530)), 20, 4))) = int32(-1)
	v2671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2245)), 0, 4)))
	if v2671 == int32(0) {
		v2713 = v2245
		v2724 = v2245
		goto L477
	} else {
		goto L478
	}
L461:
	;
	v2564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2530)), 20, 4)))
	if v2564 != int32(1) {
		goto L462
	} else {
		goto L463
	}
L462:
	;
	v2567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2530)), 4, 4)))
	if v2567 != 0 {
		goto L466
	} else {
		goto L467
	}
L463:
	;
	goto L464
L464:
	;
	goto L460
L465:
	;
	if v2636 != v2247 {
		v2530 = v2636
		goto L459
	} else {
		goto L475
	}
L466:
	;
	v2571 = v2567
	goto L469
L467:
	;
	goto L468
L468:
	;
	v2601 = v2530
	goto L472
L469:
	;
	v2600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2571)), 0, 4)))
	if v2600 != 0 {
		v2571 = v2600
		goto L469
	} else {
		goto L471
	}
L471:
	;
	v2636 = v2571
	goto L465
L472:
	;
	v2633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2601)), 8, 4)))
	v2634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2633)), 0, 4)))
	if v2601 != v2634 {
		v2601 = v2633
		goto L472
	} else {
		goto L474
	}
L473:
	;
	v2636 = v2633
	goto L465
L474:
	;
	goto L473
L475:
	;
	goto L376
L476:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2881)), 20, 4))) = v2562
	goto L453
L477:
	;
	v2746 = F__Znwm(m, int32(24))
	mBase = m.M
	v2747 = m.ExcPending
	if v2747 != 0 {
		goto L291
	} else {
		goto L489
	}
L478:
	;
	v2675 = v2671
	goto L479
L479:
	;
	v2706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2675)), 16, 4)))
	if base.Ui32(v2258) < base.Ui32(v2706) {
		goto L481
	} else {
		goto L482
	}
L480:
	;
	v2713 = v2675
	v2724 = v2675 + int32(4)
	goto L477
L481:
	;
	v2708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2675)), 0, 4)))
	if v2708 != 0 {
		v2675 = v2708
		goto L479
	} else {
		goto L484
	}
L482:
	;
	goto L483
L483:
	;
	if base.Ui32(v2258) <= base.Ui32(v2706) {
		goto L485
	} else {
		goto L486
	}
L484:
	;
	v2713 = v2675
	v2724 = v2675
	goto L477
L485:
	;
	v2881 = v2675
	goto L476
L486:
	;
	goto L487
L487:
	;
	v2710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2675)), 4, 4)))
	if v2710 != 0 {
		v2675 = v2710
		goto L479
	} else {
		goto L488
	}
L488:
	;
	goto L480
L489:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2746)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2746)), 16, 4))) = v2258
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2746)), 8, 4))) = v2713
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2746)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2724)), 0, 4))) = v2746
	v2755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 12, 4)))
	v2756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2755)), 0, 4)))
	if v2756 != 0 {
		goto L490
	} else {
		goto L491
	}
L490:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 12, 4))) = v2756
	v2758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2724)), 0, 4)))
	v2759 = v2758
	goto L492
L491:
	;
	v2759 = v2746
	goto L492
L492:
	;
	v2760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 16, 4)))
	v2764 = base.B2i32(v2760 == v2759)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2759)), 12, 1))) = uint8(v2764)
	if v2760 == v2759 {
		goto L494
	} else {
		goto L495
	}
L493:
	;
	v2876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 20, 4))) = v2876 + int32(1)
	v2881 = v2746
	goto L476
L494:
	;
	goto L493
L495:
	;
	v2767 = v2759
	goto L496
L496:
	;
	v2771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2767)), 8, 4)))
	v2772 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 12, 1))))
	if v2772 != 0 {
		goto L494
	} else {
		goto L498
	}
L497:
	;
	v2832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 0, 4)))
	if v2832 != v2767 {
		goto L529
	} else {
		goto L530
	}
L498:
	;
	v2773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 8, 4)))
	v2774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2773)), 0, 4)))
	if v2774 == v2771 {
		goto L501
	} else {
		goto L502
	}
L499:
	;
	goto L497
L500:
	;
	if v2760 != v2773 {
		v2767 = v2773
		goto L496
	} else {
		goto L527
	}
L501:
	;
	v2776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2773)), 4, 4)))
	if v2776 == int32(0) {
		goto L504
	} else {
		goto L505
	}
L502:
	;
	goto L503
L503:
	;
	if v2774 == int32(0) {
		goto L499
	} else {
		goto L525
	}
L504:
	;
	v2786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 0, 4)))
	if v2786 == v2767 {
		goto L508
	} else {
		goto L509
	}
L505:
	;
	v2779 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2776)), 12, 1))))
	if v2779 != 0 {
		goto L504
	} else {
		goto L506
	}
L506:
	;
	v2780 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 12, 1))) = uint8(v2780)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2773)), 12, 1))) = uint8(base.B2i32(v2760 == v2773))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2776)), 12, 1))) = uint8(v2780)
	goto L500
L507:
	;
	v2805 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2803)), 12, 1))) = uint8(v2805)
	v2807 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2804)), 12, 1))) = uint8(v2807)
	v2809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2804)), 0, 4)))
	v2810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2809)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2804)), 0, 4))) = v2810
	if v2810 != 0 {
		goto L518
	} else {
		goto L519
	}
L508:
	;
	v2803 = v2771
	v2804 = v2773
	goto L507
L509:
	;
	goto L510
L510:
	;
	v2788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 4, 4)))
	v2789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2788)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 4, 4))) = v2789
	if v2789 != 0 {
		goto L511
	} else {
		goto L512
	}
L511:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2789)), 8, 4))) = v2771
	v2792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 8, 4)))
	v2793 = v2792
	goto L513
L512:
	;
	v2793 = v2773
	goto L513
L513:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2788)), 8, 4))) = v2793
	v2795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2793)), 0, 4)))
	if v2795 == v2771 {
		goto L515
	} else {
		goto L516
	}
L514:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2788)), 0, 4))) = v2771
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 8, 4))) = v2788
	v2801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2788)), 8, 4)))
	v2803 = v2788
	v2804 = v2801
	goto L507
L515:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2793)), 0, 4))) = v2788
	goto L514
L516:
	;
	goto L517
L517:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2793)), 4, 4))) = v2788
	goto L514
L518:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2810)), 8, 4))) = v2804
	goto L520
L519:
	;
	goto L520
L520:
	;
	v2813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2804)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2809)), 8, 4))) = v2813
	v2815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2813)), 0, 4)))
	if v2815 == v2804 {
		goto L522
	} else {
		goto L523
	}
L521:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2809)), 4, 4))) = v2804
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2804)), 8, 4))) = v2809
	goto L493
L522:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2813)), 0, 4))) = v2809
	goto L521
L523:
	;
	goto L524
L524:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2813)), 4, 4))) = v2809
	goto L521
L525:
	;
	v2823 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2774)), 12, 1))))
	if v2823 != 0 {
		goto L499
	} else {
		goto L526
	}
L526:
	;
	v2824 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 12, 1))) = uint8(v2824)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2773)), 12, 1))) = uint8(base.B2i32(v2760 == v2773))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2774)), 12, 1))) = uint8(v2824)
	goto L500
L527:
	;
	goto L494
L528:
	;
	v2850 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2848)), 12, 1))) = uint8(v2850)
	v2852 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2849)), 12, 1))) = uint8(v2852)
	v2854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2849)), 4, 4)))
	v2855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2854)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2849)), 4, 4))) = v2855
	if v2855 != 0 {
		goto L539
	} else {
		goto L540
	}
L529:
	;
	v2848 = v2771
	v2849 = v2773
	goto L528
L530:
	;
	goto L531
L531:
	;
	v2834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2832)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 0, 4))) = v2834
	if v2834 != 0 {
		goto L532
	} else {
		goto L533
	}
L532:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2834)), 8, 4))) = v2771
	v2837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 8, 4)))
	v2838 = v2837
	goto L534
L533:
	;
	v2838 = v2773
	goto L534
L534:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2832)), 8, 4))) = v2838
	v2840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2838)), 0, 4)))
	if v2840 == v2771 {
		goto L536
	} else {
		goto L537
	}
L535:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2832)), 4, 4))) = v2771
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 8, 4))) = v2832
	v2846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2832)), 8, 4)))
	v2848 = v2832
	v2849 = v2846
	goto L528
L536:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2838)), 0, 4))) = v2832
	goto L535
L537:
	;
	goto L538
L538:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2838)), 4, 4))) = v2832
	goto L535
L539:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2855)), 8, 4))) = v2849
	goto L541
L540:
	;
	goto L541
L541:
	;
	v2858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2849)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2854)), 8, 4))) = v2858
	v2860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2858)), 0, 4)))
	if v2860 == v2849 {
		goto L543
	} else {
		goto L544
	}
L542:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2854)), 0, 4))) = v2849
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2849)), 8, 4))) = v2854
	goto L494
L543:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2858)), 0, 4))) = v2854
	goto L542
L544:
	;
	goto L545
L545:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2858)), 4, 4))) = v2854
	goto L542
L546:
	;
	v2952 = int32(64)
	goto L548
L547:
	;
	v2952 = int32(base.Ui32(int32(1048576)) >> (uint(v2948) % 32))
	goto L548
L548:
	;
	v2953 = v2258 - v2952
	if base.Ui32(v2242) < base.Ui32(v2953) {
		v2258 = v2953
		goto L381
	} else {
		goto L549
	}
L549:
	;
	goto L382
L550:
	;
	v3343 = int32(9)
	goto L288
L551:
	;
	goto L552
L552:
	;
	F__Z21sql_print_informationPKcz(m, int32(8461412), int32(0))
	mBase = m.M
	v2994 = m.ExcPending
	if v2994 != 0 {
		goto L291
	} else {
		goto L553
	}
L553:
	;
	v2995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 12, 4)))
	v2996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2995)), 16, 4)))
	v2997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 20, 4)))
	if v2997 == int32(1) {
		goto L554
	} else {
		goto L555
	}
L554:
	;
	v3000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2995)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 4, 4))) = v3000
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 4))) = v2996
	F__Z21sql_print_informationPKcz(m, int32(8429601), v610)
	mBase = m.M
	v3005 = m.ExcPending
	if v3005 != 0 {
		goto L291
	} else {
		goto L557
	}
L555:
	;
	goto L556
L556:
	;
	v3008 = v552 + int32(20)
	v3009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 16, 4)))
	if v3009 == int32(0) {
		goto L559
	} else {
		goto L560
	}
L557:
	;
	v3343 = int32(0)
	goto L288
L558:
	;
	v3112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3080)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 36, 4))) = v3112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 32, 4))) = v2996
	F__Z21sql_print_informationPKcz(m, int32(8430352), v610+int32(32))
	mBase = m.M
	v3119 = m.ExcPending
	if v3119 != 0 {
		goto L291
	} else {
		goto L568
	}
L559:
	;
	v3012 = v3008
	goto L562
L560:
	;
	goto L561
L561:
	;
	v3050 = v3009
	goto L565
L562:
	;
	v3044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3012)), 8, 4)))
	v3045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3044)), 0, 4)))
	if v3012 == v3045 {
		v3012 = v3044
		goto L562
	} else {
		goto L564
	}
L563:
	;
	v3080 = v3044
	goto L558
L564:
	;
	goto L563
L565:
	;
	v3079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3050)), 4, 4)))
	if v3079 != 0 {
		v3050 = v3079
		goto L565
	} else {
		goto L567
	}
L566:
	;
	v3080 = v3050
	goto L558
L567:
	;
	goto L566
L568:
	;
	v3120 = int32(0)
	v3121 = int32(-1)
	v3123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 12, 4)))
	if v3008 != v3123 {
		goto L569
	} else {
		goto L570
	}
L569:
	;
	v3125 = v3123
	v3126 = v3120
	v3130 = v3121
	goto L572
L570:
	;
	v3265 = v3120
	v3269 = v3121
	goto L571
L571:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 20, 4))) = v3265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 16, 4))) = v3269
	F__Z21sql_print_informationPKcz(m, int32(8430403), v610+int32(16))
	mBase = m.M
	v3302 = m.ExcPending
	if v3302 != 0 {
		goto L291
	} else {
		goto L591
	}
L572:
	;
	v3157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3125)), 20, 4)))
	v3160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3125)), 4, 4)))
	if v3160 != 0 {
		goto L575
	} else {
		goto L576
	}
L573:
	;
	v3265 = v3261
	v3269 = v3262
	goto L571
L574:
	;
	if base.Ui32(v3157) < base.Ui32(v3126) {
		goto L584
	} else {
		goto L585
	}
L575:
	;
	v3164 = v3160
	goto L578
L576:
	;
	goto L577
L577:
	;
	v3194 = v3125
	goto L581
L578:
	;
	v3193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3164)), 0, 4)))
	if v3193 != 0 {
		v3164 = v3193
		goto L578
	} else {
		goto L580
	}
L580:
	;
	v3229 = v3164
	goto L574
L581:
	;
	v3226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3194)), 8, 4)))
	v3227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3226)), 0, 4)))
	if v3194 != v3227 {
		v3194 = v3226
		goto L581
	} else {
		goto L583
	}
L582:
	;
	v3229 = v3226
	goto L574
L583:
	;
	goto L582
L584:
	;
	v3261 = v3126
	goto L586
L585:
	;
	v3261 = v3157
	goto L586
L586:
	;
	if base.Ui32(v3157) < base.Ui32(v3130) {
		goto L587
	} else {
		goto L588
	}
L587:
	;
	v3262 = v3157
	goto L589
L588:
	;
	v3262 = v3130
	goto L589
L589:
	;
	if v3229 != v3008 {
		v3125 = v3229
		v3126 = v3261
		v3130 = v3262
		goto L572
	} else {
		goto L590
	}
L590:
	;
	goto L573
L591:
	;
	goto L290
L592:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L593:
	;
	v3455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 20, 4)))
	if v3455 != 0 {
		goto L617
	} else {
		goto L618
	}
L594:
	;
	v3454 = v3375
	goto L593
L595:
	;
	v3408 = m.G0
	v3410 = v552 + int32(4)
	v3412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741872, 0, 4)))
	v3413 = F__ZN17SpaceDefragmenter16defragment_tableEPK12dict_table_t(m, v3410, v3412)
	mBase = m.M
	v3414 = m.ExcPending
	if v3414 != 0 {
		goto L1
	} else {
		goto L597
	}
L596:
	;
	v3454 = v3450
	goto L593
L597:
	;
	if v3413 != 0 {
		v3450 = v3413
		goto L596
	} else {
		goto L598
	}
L598:
	;
	v3416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741876, 0, 4)))
	v3417 = F__ZN17SpaceDefragmenter16defragment_tableEPK12dict_table_t(m, v3410, v3416)
	mBase = m.M
	v3418 = m.ExcPending
	if v3418 != 0 {
		goto L1
	} else {
		goto L599
	}
L599:
	;
	if v3417 != 0 {
		v3450 = v3417
		goto L596
	} else {
		goto L600
	}
L600:
	;
	v3420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741880, 0, 4)))
	v3421 = F__ZN17SpaceDefragmenter16defragment_tableEPK12dict_table_t(m, v3410, v3420)
	mBase = m.M
	v3422 = m.ExcPending
	if v3422 != 0 {
		goto L1
	} else {
		goto L601
	}
L601:
	;
	if v3421 != 0 {
		v3450 = v3421
		goto L596
	} else {
		goto L602
	}
L602:
	;
	v3424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741884, 0, 4)))
	v3425 = F__ZN17SpaceDefragmenter16defragment_tableEPK12dict_table_t(m, v3410, v3424)
	mBase = m.M
	v3426 = m.ExcPending
	if v3426 != 0 {
		goto L1
	} else {
		goto L603
	}
L603:
	;
	if v3425 != 0 {
		v3450 = v3425
		goto L596
	} else {
		goto L604
	}
L604:
	;
	v3428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741888, 0, 4)))
	v3429 = F__ZN17SpaceDefragmenter16defragment_tableEPK12dict_table_t(m, v3410, v3428)
	mBase = m.M
	v3430 = m.ExcPending
	if v3430 != 0 {
		goto L1
	} else {
		goto L605
	}
L605:
	;
	if v3429 != 0 {
		v3450 = v3429
		goto L596
	} else {
		goto L606
	}
L606:
	;
	v3432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741892, 0, 4)))
	v3433 = F__ZN17SpaceDefragmenter16defragment_tableEPK12dict_table_t(m, v3410, v3432)
	mBase = m.M
	v3434 = m.ExcPending
	if v3434 != 0 {
		goto L1
	} else {
		goto L607
	}
L607:
	;
	if v3433 != 0 {
		v3450 = v3433
		goto L596
	} else {
		goto L608
	}
L608:
	;
	v3436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741896, 0, 4)))
	v3437 = F__ZN17SpaceDefragmenter16defragment_tableEPK12dict_table_t(m, v3410, v3436)
	mBase = m.M
	v3438 = m.ExcPending
	if v3438 != 0 {
		goto L1
	} else {
		goto L609
	}
L609:
	;
	if v3437 != 0 {
		v3450 = v3437
		goto L596
	} else {
		goto L610
	}
L610:
	;
	goto L611
L611:
	;
	F__Z21sql_print_informationPKcz(m, int32(8573420), int32(0))
	mBase = m.M
	v3443 = m.ExcPending
	if v3443 != 0 {
		goto L613
	} else {
		goto L614
	}
L612:
	;
	v3450 = int32(0)
	goto L596
L613:
	;
	m.ExcPending = 0
	m.G0 = v3408
	F__ZSt9terminatev(m)
	mBase = m.M
	v3449 = m.ExcPending
	if v3449 != 0 {
		goto L1
	} else {
		goto L615
	}
L614:
	;
	goto L612
L615:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L616:
	;
	v3462 = v552 + int32(4)
	v3463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 8, 4)))
	if v3463 != 0 {
		goto L621
	} else {
		goto L622
	}
L617:
	;
	v3456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3455)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v607, v3456)
	mBase = m.M
	v3458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3455)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v607, v3458)
	mBase = m.M
	F___wrap_free(m, v3455)
	mBase = m.M
	goto L619
L618:
	;
	goto L619
L619:
	;
	goto L616
L620:
	;
	v3473 = v35
	v3478 = v40
	v3485 = v2
	v3489, v3489__h = v15, v15__h
	v3490 = v3454
	goto L137
L621:
	;
	v3464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3463)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v3462, v3464)
	mBase = m.M
	v3466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3463)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v3462, v3466)
	mBase = m.M
	F___wrap_free(m, v3463)
	mBase = m.M
	goto L623
L622:
	;
	goto L623
L623:
	;
	goto L620
L624:
	;
	v3511 = v3473
	goto L126
L625:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 792, 4))) = int32(0)
	v3552 = v35
	v3557 = v40
	v3564 = v2
	v3568, v3568__h = v15, v15__h
	goto L7
L626:
	;
	goto L629
L627:
	;
	v4510 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27550000, 0, 1))) = uint8(v4510)
	F__ZN5mtr_tD2Ev(m, v3581)
	mBase = m.M
	v4513 = m.ExcPending
	if v4513 != 0 {
		goto L1
	} else {
		goto L758
	}
L628:
	;
	v4502 = int32(m.ExcTag)
	v4503 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3552
	F__ZN5mtr_tD2Ev(m, v3581)
	mBase = m.M
	v4507 = m.ExcPending
	if v4507 != 0 {
		goto L1
	} else {
		goto L757
	}
L629:
	;
	v3581 = v3552 + int32(72)
	v3582 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 688, 4))) = v3582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 160, 4))) = v3582
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 12, 4))) = v3582
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 20, 4))) = v3552 + int32(104)
	v3597 = v3552 + int32(236)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 176, 4))) = v3597
	v3600 = v3552 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 168, 4))) = v3600
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 164, 4))) = v3600
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 172, 4))) = v3597
	goto L632
L630:
	;
	v3604 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 688, 4))) = v3604
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 160, 4))) = v3604
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 4, 2))) = uint16(v3604)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 0, 4))) = v3604
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 16, 4))) = v3604
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 712, 4))) = v3604
	v3621 = v3552 + int32(236)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 176, 4))) = v3621
	v3624 = v3552 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 168, 4))) = v3624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 164, 4))) = v3624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 172, 4))) = v3621
	v3628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 6, 1))))
	v3630 = v3628 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 6, 1))) = uint8(v3630)
	goto L633
L632:
	;
	goto L630
L633:
	;
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, v3581, v3557)
	mBase = m.M
	v3633 = m.ExcPending
	if v3633 != 0 {
		goto L628
	} else {
		goto L634
	}
L634:
	;
	v3637 = F__Z20fsp_traverse_extentsP11fil_space_tPjP5mtr_tP17fsp_xdes_old_page(m, v3557, v3552+int32(796), v3581, int32(0))
	mBase = m.M
	v3638 = m.ExcPending
	if v3638 != 0 {
		goto L628
	} else {
		goto L635
	}
L635:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 792, 4))) = v3637
	if v3637 != 0 {
		goto L636
	} else {
		goto L637
	}
L636:
	;
	F__ZN5mtr_t6commitEv(m, v3581)
	mBase = m.M
	v4460 = m.ExcPending
	if v4460 != 0 {
		goto L628
	} else {
		goto L754
	}
L637:
	;
	v3641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549960, 0, 4)))
	v3643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549956, 0, 4)))
	if v3641 == v3643 {
		goto L639
	} else {
		goto L640
	}
L638:
	;
	v3827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3557)), 68, 4)))
	F__ZN5mtr_t6commitEv(m, v3581)
	mBase = m.M
	v3829 = m.ExcPending
	if v3829 != 0 {
		goto L628
	} else {
		goto L652
	}
L639:
	;
	v3796 = int32(0)
	goto L638
L640:
	;
	goto L641
L641:
	;
	v3649 = base.I32_div_s(v3641-v3643, int32(208))
	if base.Ui32(int32(4)) <= base.Ui32(v3649) {
		goto L642
	} else {
		goto L643
	}
L642:
	;
	v3655 = v3649 & int32(-4)
	v3656 = v3643 + int32(648)
	v3657 = v3655
	v3676, v3676__h = v3568, v3568__h
	goto L645
L643:
	;
	v3720 = int32(0)
	v3735 = v3564
	goto L644
L644:
	;
	v3757 = v3735*int32(208) + v3643 + int32(24)
	v3758 = v3720
	v3760 = v3649 - v3735
	goto L649
L645:
	;
	v3694 = int32(0)
	v3705, v3705__h = base.Simd_p_fx176(m, v3656-int32(624), v3656-int32(416), v3656-int32(208), v3656, v3676, v3676__h)
	v3709 = v3657 - int32(4)
	if v3709 != 0 {
		v3656 = v3656 + int32(832)
		v3657 = v3709
		v3676, v3676__h = v3705, v3705__h
		goto L645
	} else {
		goto L647
	}
L646:
	;
	v3712, v3712__h = base.Simd_p_fx96(m, v3705, v3705__h)
	__sv7, __sv7__h = base.Simd_p_fx97(m, v3712, v3712__h)
	v3717 = base.Simd_p_i32x4_extract_lane(__sv7, __sv7__h, int32(0))
	if v3649 == v3655 {
		v3796 = v3717
		goto L638
	} else {
		goto L648
	}
L647:
	;
	goto L646
L648:
	;
	v3720 = v3717
	v3735 = v3655
	goto L644
L649:
	;
	v3789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3757)), 0, 4)))
	v3790 = v3789 + v3758
	v3794 = v3760 - int32(1)
	if v3794 != 0 {
		v3757 = v3757 + int32(208)
		v3758 = v3790
		v3760 = v3794
		goto L649
	} else {
		goto L651
	}
L650:
	;
	v3796 = v3790
	goto L638
L651:
	;
	goto L650
L652:
	;
	if base.Ui32(v3827) <= base.Ui32(v3796) {
		goto L654
	} else {
		goto L655
	}
L653:
	;
	F__ZN17fsp_xdes_old_pageD2Ev(m, v3552+int32(816))
	mBase = m.M
	v4424 = m.ExcPending
	if v4424 != 0 {
		goto L628
	} else {
		goto L752
	}
L654:
	;
	F__ZN5mtr_tD2Ev(m, v3581)
	mBase = m.M
	v4388 = m.ExcPending
	if v4388 != 0 {
		goto L628
	} else {
		goto L751
	}
L655:
	;
	v3831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 796, 4)))
	if base.Ui32(v3827) <= base.Ui32(v3831) {
		goto L654
	} else {
		goto L656
	}
L656:
	;
	if base.Ui32(v3831) < base.Ui32(v3796) {
		goto L657
	} else {
		goto L658
	}
L657:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 796, 4))) = v3796
	goto L659
L658:
	;
	goto L659
L659:
	;
	v3836 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27588872, 0, 8)))
	v3838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589020, 0, 4)))
	F__Z19log_make_checkpointv(m)
	mBase = m.M
	v3840 = m.ExcPending
	if v3840 != 0 {
		goto L628
	} else {
		goto L660
	}
L660:
	;
	v3841 = int32(0)
	v3842 = int32(27588888)
	v3843 = F___pthread_mutex_lock(m, v3842)
	mBase = m.M
	v3844 = int32(27589020)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589020, 0, 4))) = v3841
	v3847 = F___pthread_mutex_unlock(m, v3842)
	mBase = m.M
	v3850 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18741616, 0, 1))))
	v3854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589020, 0, 4)))
	v3857 = base.B2i32(v3850 == v3841) & base.B2i32(base.Ui32(v3854) < base.Ui32(int32(2)))
	base.AtomicStore32_8(m, int32(18741618), v3841, v3857)
	goto L661
L661:
	;
	v3860 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 688, 4))) = v3860
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 160, 4))) = v3860
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 4, 2))) = uint16(v3860)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 0, 4))) = v3860
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 16, 4))) = v3860
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 712, 4))) = v3860
	v3877 = v3552 + int32(236)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 176, 4))) = v3877
	v3880 = v3552 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 168, 4))) = v3880
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 164, 4))) = v3880
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 172, 4))) = v3877
	v3884 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 6, 1))))
	v3886 = v3884 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 6, 1))) = uint8(v3886)
	goto L662
L662:
	;
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, v3581, v3557)
	mBase = m.M
	v3889 = m.ExcPending
	if v3889 != 0 {
		goto L628
	} else {
		goto L663
	}
L663:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 824, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 816, 8))) = int64(0)
	v3894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3557)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 828, 4))) = v3894
	goto L666
L664:
	;
	F__ZN17fsp_xdes_old_pageD2Ev(m, v3552+int32(816))
	mBase = m.M
	v4309 = m.ExcPending
	if v4309 != 0 {
		goto L628
	} else {
		goto L744
	}
L665:
	;
	F__ZN17fsp_xdes_old_pageD2Ev(m, v3552+int32(816))
	mBase = m.M
	v4273 = m.ExcPending
	if v4273 != 0 {
		goto L628
	} else {
		goto L743
	}
L666:
	;
	v3900 = F__Z20fsp_traverse_extentsP11fil_space_tPjP5mtr_tP17fsp_xdes_old_page(m, v3557, v3552+int32(796), v3581, v3552+int32(816))
	mBase = m.M
	v3901 = m.ExcPending
	if v3901 != 0 {
		goto L668
	} else {
		goto L669
	}
L668:
	;
	v4260 = int32(m.ExcTag)
	v4261 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3552
	F__ZN17fsp_xdes_old_pageD2Ev(m, v3552+int32(816))
	mBase = m.M
	v4267 = m.ExcPending
	if v4267 != 0 {
		goto L628
	} else {
		goto L742
	}
L669:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 792, 4))) = v3900
	if v3900 == int32(13) {
		goto L670
	} else {
		goto L671
	}
L670:
	;
	F__ZN5mtr_t6commitEv(m, v3581)
	mBase = m.M
	v3906 = m.ExcPending
	if v3906 != 0 {
		goto L668
	} else {
		goto L673
	}
L671:
	;
	goto L672
L672:
	;
	v3914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3557)), 64, 4)))
	v3915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 796, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 52, 4))) = v3915
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 48, 4))) = v3914
	F__Z21sql_print_informationPKcz(m, int32(8497506), v3552+int32(48))
	mBase = m.M
	v3922 = m.ExcPending
	if v3922 != 0 {
		goto L668
	} else {
		goto L675
	}
L673:
	;
	v3907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3557)), 64, 4)))
	v3908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 796, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 4, 4))) = v3908
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 0, 4))) = v3907
	F__Z17sql_print_warningPKcz(m, int32(8610840), v3552)
	mBase = m.M
	v3913 = m.ExcPending
	if v3913 != 0 {
		goto L668
	} else {
		goto L674
	}
L674:
	;
	goto L653
L675:
	;
	v3923 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3557)), 32, 4))))
	v3925 = v3923 << (uint(int64(32)) % 64)
	v3929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 24, 4)))
	if v3929 != 0 {
		goto L678
	} else {
		goto L679
	}
L676:
	;
	if v3964 == int32(0) {
		goto L688
	} else {
		goto L689
	}
L677:
	;
	goto L676
L678:
	;
	v3930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 20, 4)))
	v3931 = v3930
	v3935 = v3929
	goto L681
L679:
	;
	goto L680
L680:
	;
	v3964 = int32(0)
	goto L677
L681:
	;
	v3938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3931+int32(4))), 0, 4)))
	v3940 = v3938 & int32(-17)
	if base.B2i32(v3940 != int32(2))&base.B2i32(int32(4) != v3940) == int32(0) {
		goto L683
	} else {
		goto L684
	}
L682:
	;
	goto L680
L683:
	;
	v3947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3931)), 0, 4)))
	v3948 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3947)), 0, 8)))
	if v3948 == v3925 {
		v3964 = v3947
		goto L677
	} else {
		goto L686
	}
L684:
	;
	goto L685
L685:
	;
	v3954 = v3935 - int32(1)
	if v3954 != 0 {
		v3931 = v3931 + int32(8)
		v3935 = v3954
		goto L681
	} else {
		goto L687
	}
L686:
	;
	goto L685
L687:
	;
	goto L682
L688:
	;
	v3973 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v3925, int32(4), int32(0), int32(16), v3581, v3552+int32(792))
	mBase = m.M
	v3974 = m.ExcPending
	if v3974 != 0 {
		goto L668
	} else {
		goto L691
	}
L689:
	;
	v3975 = v3964
	goto L690
L690:
	;
	if v3975 == int32(0) {
		goto L665
	} else {
		goto L692
	}
L691:
	;
	v3975 = v3973
	goto L690
L692:
	;
	v3978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3975)), 168, 4)))
	F__ZN5mtr_t5writeILj4ELNS_10write_typeE2EjEEbRK11buf_block_tPvT1_(m, v3581, v3975, v3978+int32(46), v3915)
	mBase = m.M
	v3982 = m.ExcPending
	if v3982 != 0 {
		goto L668
	} else {
		goto L693
	}
L693:
	;
	v3983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3557)), 76, 4)))
	if base.Ui32(v3915) < base.Ui32(v3983) {
		goto L694
	} else {
		goto L695
	}
L694:
	;
	v3985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3975)), 168, 4)))
	v3988 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v3581, v3975, v3985+int32(50), v3915)
	mBase = m.M
	v3989 = m.ExcPending
	if v3989 != 0 {
		goto L668
	} else {
		goto L697
	}
L695:
	;
	goto L696
L696:
	;
	v3991 = F__ZL15fsp_shrink_listP11buf_block_ttjP5mtr_t(m, v3975, int32(62), v3915, v3581)
	mBase = m.M
	v3992 = m.ExcPending
	if v3992 != 0 {
		goto L668
	} else {
		goto L698
	}
L697:
	;
	goto L696
L698:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 792, 4))) = v3991
	if v3991 != 0 {
		goto L665
	} else {
		goto L699
	}
L699:
	;
	v3995 = F__ZL15fsp_shrink_listP11buf_block_ttjP5mtr_t(m, v3975, int32(78), v3915, v3581)
	mBase = m.M
	v3996 = m.ExcPending
	if v3996 != 0 {
		goto L668
	} else {
		goto L700
	}
L700:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 792, 4))) = v3995
	if v3995 != 0 {
		goto L665
	} else {
		goto L701
	}
L701:
	;
	v3998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3557)), 32, 4)))
	v3999 = F__ZL14fsp_xdes_resetjjP5mtr_t(m, v3998, v3915, v3581)
	mBase = m.M
	v4000 = m.ExcPending
	if v4000 != 0 {
		goto L668
	} else {
		goto L702
	}
L702:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 792, 4))) = v3999
	if v3999 != 0 {
		goto L665
	} else {
		goto L703
	}
L703:
	;
	v4002 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 6, 1))))
	if v4002&int32(1) == int32(0) {
		goto L704
	} else {
		goto L705
	}
L704:
	;
	v4009 = int32(1)
	v4011 = F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm(m, v3581, base.I64_extend_i32_u(v3915), int32(0), v4009, v4009)
	mBase = m.M
	v4012 = m.ExcPending
	if v4012 != 0 {
		goto L668
	} else {
		goto L707
	}
L705:
	;
	goto L706
L706:
	;
	v4026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 164, 4)))
	v4028 = v3552 + int32(236)
	if v4026 == v4028 {
		goto L664
	} else {
		goto L708
	}
L707:
	;
	v4013 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4011)), 0, 1))) = uint8(v4013)
	v4015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4015)), 516, 4))) = v4011 - v4015 - int32(7)
	v4020 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 6, 1))))
	v4022 = v4020 | int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 6, 1))) = uint8(v4022)
	goto L706
L708:
	;
	v4036 = v4026
	v4047 = int32(0)
	goto L709
L709:
	;
	v4063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4036)), 516, 4)))
	v4064 = v4063 + v4047
	v4065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4036)), 0, 4)))
	if v4065 != v4028 {
		v4036 = v4065
		v4047 = v4064
		goto L709
	} else {
		goto L711
	}
L710:
	;
	if base.Ui32(v4064) < base.Ui32(int32(2097140)) {
		goto L664
	} else {
		goto L712
	}
L711:
	;
	goto L710
L712:
	;
	v4069 = int32(0)
	v4072 = v3552 + int32(816)
	v4073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4072)), 4, 4)))
	v4074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4072)), 0, 4)))
	if v4073 != v4074 {
		goto L713
	} else {
		goto L714
	}
L713:
	;
	v4078 = v4074
	v4080 = v4069
	v4082 = v4069
	v4086 = v4073
	goto L716
L714:
	;
	goto L715
L715:
	;
	v4214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 6, 1))))
	v4216 = v4214 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 6, 1))) = uint8(v4216)
	F__ZN5mtr_t6commitEv(m, v3581)
	mBase = m.M
	v4219 = m.ExcPending
	if v4219 != 0 {
		goto L668
	} else {
		goto L740
	}
L716:
	;
	v4110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4078+v4080)), 0, 4)))
	if v4110 != 0 {
		goto L718
	} else {
		goto L719
	}
L717:
	;
	goto L715
L718:
	;
	goto L721
L719:
	;
	v4172 = v4078
	v4173 = v4086
	goto L720
L720:
	;
	v4177 = v4082 + int32(1)
	if base.Ui32(v4177) < base.Ui32((v4173-v4172)>>(uint(int32(2))%32)) {
		v4078 = v4172
		v4080 = v4080 + int32(4)
		v4082 = v4177
		v4086 = v4173
		goto L716
	} else {
		goto L739
	}
L721:
	;
	v4112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v4115 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4072)), 12, 4))))
	v4122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 24, 4)))
	if v4122 != 0 {
		goto L726
	} else {
		goto L727
	}
L722:
	;
	v4163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v4163 != 0 {
		goto L736
	} else {
		goto L737
	}
L724:
	;
	goto L722
L725:
	;
	goto L724
L726:
	;
	v4123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3581)), 20, 4)))
	v4124 = v4123
	v4128 = v4122
	goto L729
L727:
	;
	goto L728
L728:
	;
	v4157 = int32(0)
	goto L725
L729:
	;
	v4131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4124+int32(4))), 0, 4)))
	v4133 = v4131 & int32(-17)
	if base.B2i32(v4133 != int32(2))&base.B2i32(int32(4) != v4133) == int32(0) {
		goto L731
	} else {
		goto L732
	}
L730:
	;
	goto L728
L731:
	;
	v4140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4124)), 0, 4)))
	v4141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4140)), 0, 8)))
	if v4141 == base.I64_extend_i32_u(v4082<<(uint(v4112)%32))|v4115<<(uint(int64(32))%64) {
		v4157 = v4140
		goto L725
	} else {
		goto L734
	}
L732:
	;
	goto L733
L733:
	;
	v4147 = v4128 - int32(1)
	if v4147 != 0 {
		v4124 = v4124 + int32(8)
		v4128 = v4147
		goto L729
	} else {
		goto L735
	}
L734:
	;
	goto L733
L735:
	;
	goto L730
L736:
	;
	v4164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4157)), 168, 4)))
	v4165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4072)), 0, 4)))
	v4167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4165+v4080)), 0, 4)))
	v4168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4167)), 168, 4)))
	base.MemoryCopy(m, v4164, v4168, v4163)
	goto L738
L737:
	;
	goto L738
L738:
	;
	v4170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4072)), 4, 4)))
	v4171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4072)), 0, 4)))
	v4172 = v4171
	v4173 = v4170
	goto L720
L739:
	;
	goto L717
L740:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 32, 4))) = v4064 + int32(13)
	F__Z15sql_print_errorPKcz(m, int32(8796756), v3552+int32(32))
	mBase = m.M
	v4227 = m.ExcPending
	if v4227 != 0 {
		goto L668
	} else {
		goto L741
	}
L741:
	;
	goto L653
L742:
	;
	{
		m.ExcTag = uint32(v4260)
		m.ExcVals[0] = uint64(v4261)
		m.ExcPending = 1
	}
	goto L628
L743:
	;
	goto L636
L744:
	;
	v4310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3557)), 76, 4)))
	if base.Ui32(v3915) < base.Ui32(v4310) {
		goto L745
	} else {
		goto L746
	}
L745:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3557)), 76, 4))) = v3915
	goto L747
L746:
	;
	goto L747
L747:
	;
	v4313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3975)), 168, 4)))
	v4314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4313)), 62, 4)))
	v4320 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3557)), 72, 4))) = int32(base.Ui32((v4314^base.I32_rotr(v4314, int32(16)))&int32(-16711936))>>(uint(v4320)%32)) ^ base.I32_rotr(v4314, v4320)
	F__ZN5mtr_t13commit_shrinkER11fil_space_tj(m, v3581, v3557, v3915)
	mBase = m.M
	v4327 = m.ExcPending
	if v4327 != 0 {
		goto L628
	} else {
		goto L748
	}
L748:
	;
	F__Z21sql_print_informationPKcz(m, int32(8414571), int32(0))
	mBase = m.M
	v4331 = m.ExcPending
	if v4331 != 0 {
		goto L628
	} else {
		goto L749
	}
L749:
	;
	v4332 = int32(0)
	v4337 = int32(27588888)
	v4338 = F___pthread_mutex_lock(m, v4337)
	mBase = m.M
	v4339 = int32(27589020)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589020, 0, 4))) = base.B2i32(v3838 != v4332) & base.B2i32(v3836 != int64(0))
	v4342 = F___pthread_mutex_unlock(m, v4337)
	mBase = m.M
	v4345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18741616, 0, 1))))
	v4349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589020, 0, 4)))
	v4352 = base.B2i32(v4345 == v4332) & base.B2i32(base.Ui32(v4349) < base.Ui32(int32(2)))
	base.AtomicStore32_8(m, int32(18741618), v4332, v4352)
	goto L750
L750:
	;
	goto L654
L751:
	;
	v4518 = v3552
	goto L3
L752:
	;
	F__ZN5mtr_tD2Ev(m, v3581)
	mBase = m.M
	v4426 = m.ExcPending
	if v4426 != 0 {
		goto L628
	} else {
		goto L753
	}
L753:
	;
	v4518 = v3552
	goto L3
L754:
	;
	v4461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 792, 4)))
	v4462 = F__Z9ut_strerr7dberr_t(m, v4461)
	mBase = m.M
	v4463 = m.ExcPending
	if v4463 != 0 {
		goto L628
	} else {
		goto L755
	}
L755:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3552)), 16, 4))) = v4462
	F__Z17sql_print_warningPKcz(m, int32(8509064), v3552+int32(16))
	mBase = m.M
	v4469 = m.ExcPending
	if v4469 != 0 {
		goto L628
	} else {
		goto L756
	}
L756:
	;
	goto L627
L757:
	;
	{
		m.ExcTag = uint32(v4502)
		m.ExcVals[0] = uint64(v4503)
		m.ExcPending = 1
	}
	goto L1
L758:
	;
	v4518 = v3552
	goto L3
}
func F__Z30lock_rec_store_on_page_infimumPK11buf_block_tPKh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int64
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(168))), 0, 4)))
	v18 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(42))), 0, 1))))
	if v3 <= v18 {
		v21 = int32(-5)
	} else {
		v21 = int32(-4)
	}
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v21)), 0, 2))))
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v28 = F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m, v9+int32(12), int32(27587688), v27)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		v44 = v3
		v46 = int32(m.ExcTag)
		v47 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		F__ZN9LockGuardD2Ev(m, v44)
		mBase = m.M
		v51 = m.ExcPending
		if v51 != 0 {
		} else {
			{
				m.ExcTag = uint32(v46)
				m.ExcVals[0] = uint64(v47)
				m.ExcPending = 1
			}
		}
		return
	} else {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
		v33 = int32(8)
		F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm(m, v30, l0, v27, v31, v27, int32(0), int32(base.Ui32((v23<<(uint(v33)%32)|int32(base.Ui32(v23)>>(uint(v33)%32)))&int32(65528))>>(uint(int32(3))%32)))
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			v44 = v28
			v46 = int32(m.ExcTag)
			v47 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			F__ZN9LockGuardD2Ev(m, v44)
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
			} else {
				{
					m.ExcTag = uint32(v46)
					m.ExcVals[0] = uint64(v47)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v54 = F___pthread_mutex_lock(m, int32(27587616))
			mBase = m.M
			v58 = int32(0)
			v59 = base.AtomicRmwSub32(m, v30&int32(-64), v58, int32(-2147483648))
			v60 = int32(27587640)
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 0, 4)))
			if v62 == v58 {
				v66 = F___private_cond_signal(m, v60, int32(1))
				mBase = m.M
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 12, 4)))
				if v67 != 0 {
					v69 = int32(27587648)
					for {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587648, 0, 4)))
						v76 = base.AtomicRmwCmpxchg32(m, v69, int32(0), v72, v72+int32(1))
						if v72 != v76 {
							continue
						} else {
							break
						}
						break
					}
					F___wasilibc_futex_wake_wasix(m, v69, int32(1))
					mBase = m.M
				} else {
				}
			}
			v87 = F___pthread_mutex_unlock(m, int32(27587616))
			mBase = m.M
			v91 = int32(27587584)
			for {
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
				v103 = int32(1)
				v107 = v102 & int32(2147483647)
				if v107 != v103 {
					v110 = v102 - v103
				} else {
					v110 = int32(0)
				}
				if v107 != int32(2147483647) {
					v114 = v110
				} else {
					v114 = int32(0)
				}
				v116 = base.AtomicRmwCmpxchg32(m, v91, int32(0), v102, v114)
				if v116 != v102 {
					continue
				} else {
					break
				}
				break
			}
			if v114 != 0 {
			} else {
				v118 = int32(0)
				if base.B2i32(v101 == v118)&base.B2i32(v118 <= v102) != 0 {
				} else {
					F___wasilibc_futex_wake_wasix(m, v91, v107)
					mBase = m.M
				}
			}
			m.G0 = v9 + int32(16)
			return
		}
	}
}
func F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m *base.Module, l0 int32, l1 int32) {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = m.G0
	v6 = v4 - int32(512)
	m.G0 = v6
	F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj(m, l0, l1, v6)
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		m.G0 = v6 + int32(512)
		return
	}
}
func F__Z31fts_ast_create_node_subexp_listPvP14fts_ast_node_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v28 int32
	_ = v28
	v6 = F___wrap_calloc(m, int32(1), int32(56))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(6)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = l1
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v15 == int32(0) {
			if v14 != 0 {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576593), int32(8702075), int32(67))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v6
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v6
				return v6
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v6
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v6
			return v6
		}
	}
}
func F__Z31mark_or_conds_to_avoid_pushdownP4Item(m *base.Module, l0 int32) {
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 112, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return
L2:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 112, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L3
	} else {
		goto L19
	}
L3:
	;
	return
L4:
	;
	if v5 != int32(11) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 872, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v11 != int32(12) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	if v16 == int32(0) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v19 = v16
	v20 = v15
	goto L9
L9:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L3
	} else {
		goto L12
	}
L10:
	;
	goto L1
L11:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if v44 != 0 {
		v19 = v44
		v20 = v43
		goto L9
	} else {
		goto L18
	}
L12:
	;
	if v23 != int32(11) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 872, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	if v29 != int32(13) {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 248, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	if v35 != 0 {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 2))))
	v41 = v37&int32(64575) | int32(64)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 2))) = uint16(v41)
	goto L11
L18:
	;
	goto L10
L19:
	;
	if v47 != int32(11) {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 872, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	if v53 != int32(13) {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 248, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L3
	} else {
		goto L23
	}
L23:
	;
	if v59 != 0 {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))))
	v65 = v61&int32(64575) | int32(64)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v65)
	goto L1
}
func F__Z31page_copy_rec_list_end_no_locksP11buf_block_tPKhP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v128 int32
	_ = v128
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v196 int32
	_ = v196
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v246 int32
	_ = v246
	v5 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(624)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 604, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 608, 4))) = l2
	v25 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v25)
	v29 = (v5 - v21) & l1
	v30 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 42, 1))))
	v31 = int32(65535)
	v32 = v21 + v31
	switch v32&l1&v31 - int32(99) {
	case 0, 2:
		goto L3
	default:
		v75 = l1
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(624)
	return v246
L2:
	;
	v80 = int32(37)
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 42, 1))))
	v82 = int32(128)
	v83 = v81 & v82
	if v83 != v30&v82 {
		v246 = v80
		goto L1
	} else {
		goto L12
	}
L3:
	;
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(2))), 0, 2))))
	v41 = int32(8)
	v47 = (v40<<(uint(v41)%32) | int32(base.Ui32(v40)>>(uint(v41)%32))) & int32(65535)
	if v30 < int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	if v40 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v59 = v47
	v60 = int32(116)
	goto L6
L6:
	;
	v61 = int32(37)
	if base.Ui32(v59) < base.Ui32(v60) {
		v246 = v61
		goto L1
	} else {
		goto L10
	}
L7:
	;
	v246 = int32(37)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v59 = (v21 - int32(1)) & (l1 + v47)
	v60 = int32(112)
	goto L6
L10:
	;
	v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(40))), 0, 2))))
	v66 = int32(8)
	if base.Ui32((v65<<(uint(v66)%32)|int32(base.Ui32(v65)>>(uint(v66)%32)))&int32(65535)) < base.Ui32(v59) {
		v246 = v61
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v75 = v59 + v29
	goto L2
L12:
	;
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v19-int32(10))), 0, 2))))
	v91 = int32(8)
	if v83 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v100 = int32(99)
	goto L15
L14:
	;
	v100 = int32(101)
	goto L15
L15:
	;
	if (v90<<(uint(v91)%32)|int32(base.Ui32(v90)>>(uint(v91)%32)))&int32(65535) != v100 {
		v246 = v80
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v103 = int32(0)
	v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 64, 2))))
	if v105 == v103 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v113 = int32(base.Ui32(v108)>>(uint(int32(20))%32)) & int32(1023)
	goto L19
L18:
	;
	v113 = v103
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 620, 4))) = l0
	if int32(0) <= base.I32_extend8_s(v81) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v119 = int32(101)
	goto L22
L21:
	;
	v119 = int32(99)
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 612, 4))) = v19 + v119
	if v75&v32&int32(65531) == int32(112) {
		v246 = v103
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v128 = v75
	v139 = v17
	goto L25
L24:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 604, 4)))
	if v212 == int32(0) {
		v246 = v211
		goto L1
	} else {
		goto L38
	}
L25:
	;
	v141 = int32(37)
	v147 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v128, l2, v139, v113, int32(-1), v17+int32(604))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v211 = int32(0)
	goto L24
L27:
	;
	return int32(0)
L28:
	;
	v151 = F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t(m, v17+int32(608), v128, v147, l3)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	if v151 == int32(0) {
		v211 = v141
		goto L24
	} else {
		goto L30
	}
L30:
	;
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128-int32(2))), 0, 2))))
	v158 = int32(8)
	v164 = (v157<<(uint(v158)%32) | int32(base.Ui32(v157)>>(uint(v158)%32))) & int32(65535)
	v166 = int32(0)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v170 = v128 & (v166 - v168)
	v171 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 42, 1))))
	if v171 < v166 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if v157 == int32(0) {
		v211 = v141
		goto L24
	} else {
		goto L34
	}
L32:
	;
	v181 = v164
	v182 = int32(116)
	goto L33
L33:
	;
	if base.Ui32(v181) < base.Ui32(v182) {
		v211 = v141
		goto L24
	} else {
		goto L35
	}
L34:
	;
	v181 = (v168 - int32(1)) & (v128 + v164)
	v182 = int32(112)
	goto L33
L35:
	;
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(40))), 0, 2))))
	v187 = int32(8)
	if base.Ui32((v186<<(uint(v187)%32)|int32(base.Ui32(v186)>>(uint(v187)%32)))&int32(65535)) < base.Ui32(v181) {
		v211 = v141
		goto L24
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 612, 4))) = v151
	v196 = v181 + v170
	if v196&(v168-int32(1))&int32(65531) != int32(112) {
		v128 = v196
		v139 = v147
		goto L25
	} else {
		goto L37
	}
L37:
	;
	goto L26
L38:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4)))
	if v215 == int32(0) {
		v246 = v211
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v222 = v215
	goto L40
L40:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v212, v222)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L27
	} else {
		goto L42
	}
L41:
	;
	v246 = v211
	goto L1
L42:
	;
	if v232 != 0 {
		v222 = v232
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
}
func F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	v2 = int32(0)
	base.AtomicStore32_16(m, l0, int32(212), v2)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v2))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v12 != 0 {
		v13 = int32(178)
		v14 = base.AtomicLoad32_16u(m, l0, v13)
		v15 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v15)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v15
		base.AtomicStore32_16(m, l0, v13, v15)
		v24 = v14 & int32(7)
		if v24 != 0 {
			v27 = int32(512) << (uint(v24) % 32)
		} else {
			v27 = v15
		}
		if base.Ui32(int32(1025)) <= base.Ui32(v27) {
			v32 = v2
			v33 = int32(1024)
			for {
				v36 = int32(1)
				v37 = v32 + v36
				v39 = v33 << (uint(v36) % 32)
				if base.Ui32(v39) < base.Ui32(v27) {
					v32 = v37
					v33 = v39
					continue
				} else {
					break
				}
				break
			}
			v42 = v37
		} else {
			v42 = v2
		}
		F__Z18buf_buddy_free_lowPvm(m, v12, v42)
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return
		} else {
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4)))
			if v54 != 0 {
				v55 = F__ZN10buf_pool_t8withdrawER10buf_page_t(m, l0)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return
				} else {
					if v55 != 0 {
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742784, 0, 4)))
						v59 = l0 + v58
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(0)
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v63
						if v63 != 0 {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742784, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v66)), 0, 4))) = l0
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4))) = l0
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742780, 0, 4)))
						if v72 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742780, 0, 4))) = l0
						} else {
						}
						v77 = int32(18742772)
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
						v80 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4))) = v79 + v80
						v85 = int32(0)
						base.AtomicStore32_8(m, int32(18742744), v85, v80)
						v87 = int32(18742788)
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742788, 0, 4)))
						if v89 == v85 {
							v93 = F___private_cond_signal(m, v87, int32(-1))
							mBase = m.M
						} else {
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742788, 12, 4)))
							if v94 != 0 {
								v96 = int32(18742796)
								for {
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742796, 0, 4)))
									v103 = base.AtomicRmwCmpxchg32(m, v96, int32(0), v99, v99+int32(1))
									if v99 != v103 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v96, int32(2147483647))
								mBase = m.M
							} else {
							}
						}
					}
					return
				}
			} else {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742784, 0, 4)))
				v59 = l0 + v58
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(0)
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v63
				if v63 != 0 {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742784, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v66)), 0, 4))) = l0
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4))) = l0
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742780, 0, 4)))
				if v72 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742780, 0, 4))) = l0
				} else {
				}
				v77 = int32(18742772)
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
				v80 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4))) = v79 + v80
				v85 = int32(0)
				base.AtomicStore32_8(m, int32(18742744), v85, v80)
				v87 = int32(18742788)
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742788, 0, 4)))
				if v89 == v85 {
					v93 = F___private_cond_signal(m, v87, int32(-1))
					mBase = m.M
				} else {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742788, 12, 4)))
					if v94 != 0 {
						v96 = int32(18742796)
						for {
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742796, 0, 4)))
							v103 = base.AtomicRmwCmpxchg32(m, v96, int32(0), v99, v99+int32(1))
							if v99 != v103 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v96, int32(2147483647))
						mBase = m.M
					} else {
					}
				}
				return
			}
		}
	} else {
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4)))
		if v54 != 0 {
			v55 = F__ZN10buf_pool_t8withdrawER10buf_page_t(m, l0)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				return
			} else {
				if v55 != 0 {
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742784, 0, 4)))
					v59 = l0 + v58
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(0)
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v63
					if v63 != 0 {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742784, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v66)), 0, 4))) = l0
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4))) = l0
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742780, 0, 4)))
					if v72 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742780, 0, 4))) = l0
					} else {
					}
					v77 = int32(18742772)
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
					v80 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4))) = v79 + v80
					v85 = int32(0)
					base.AtomicStore32_8(m, int32(18742744), v85, v80)
					v87 = int32(18742788)
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742788, 0, 4)))
					if v89 == v85 {
						v93 = F___private_cond_signal(m, v87, int32(-1))
						mBase = m.M
					} else {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742788, 12, 4)))
						if v94 != 0 {
							v96 = int32(18742796)
							for {
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742796, 0, 4)))
								v103 = base.AtomicRmwCmpxchg32(m, v96, int32(0), v99, v99+int32(1))
								if v99 != v103 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v96, int32(2147483647))
							mBase = m.M
						} else {
						}
					}
				}
				return
			}
		} else {
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742784, 0, 4)))
			v59 = l0 + v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(0)
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v63
			if v63 != 0 {
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742784, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v66)), 0, 4))) = l0
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4))) = l0
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742780, 0, 4)))
			if v72 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742780, 0, 4))) = l0
			} else {
			}
			v77 = int32(18742772)
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
			v80 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4))) = v79 + v80
			v85 = int32(0)
			base.AtomicStore32_8(m, int32(18742744), v85, v80)
			v87 = int32(18742788)
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742788, 0, 4)))
			if v89 == v85 {
				v93 = F___private_cond_signal(m, v87, int32(-1))
				mBase = m.M
			} else {
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742788, 12, 4)))
				if v94 != 0 {
					v96 = int32(18742796)
					for {
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742796, 0, 4)))
						v103 = base.AtomicRmwCmpxchg32(m, v96, int32(0), v99, v99+int32(1))
						if v99 != v103 {
							continue
						} else {
							break
						}
						break
					}
					F___wasilibc_futex_wake_wasix(m, v96, int32(2147483647))
					mBase = m.M
				} else {
				}
			}
			return
		}
	}
}
func F__Z32fil_space_crypt_close_tablespacePK11fil_space_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int64
	_ = v40
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v68 int64
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int64
	_ = v146
	var v150 int64
	_ = v150
	var v154 int64
	_ = v154
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v191 int64
	_ = v191
	var v194 int32
	_ = v194
	var v195 int64
	_ = v195
	var v197 int64
	_ = v197
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v224 int64
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int64
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int64
	_ = v281
	var v282 int32
	_ = v282
	v12 = m.G0
	v14 = v12 - int32(160)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v16 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(160)
	return
L2:
	;
	v20 = int32(0)
	v21 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589032), int32(0), 4)))))
	if v21 == v20 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27589200, 0, 1))))
	if v25&int32(1) == int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v33 = m.G0
	v35 = v33 - int32(16)
	m.G0 = v35
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 8))) = int64(0)
	v40 = int64(1000000000)
	v43 = F___wasi_clock_time_get(m, int32(0), v40, v35+int32(8))
	mBase = m.M
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 8)))
	v46 = base.I64_div_u_s(v44, v40)
	goto L7
L5:
	;
	v52 = v16 + int32(100)
	v53 = F___pthread_mutex_lock(m, v52)
	mBase = m.M
	v57 = v16 + int32(161)
	v59 = v16 + int32(144)
	v68 = v46
	goto L9
L7:
	;
	goto L8
L8:
	;
	m.G0 = v35 + int32(16)
	goto L5
L9:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if v71 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v282 = F___pthread_mutex_lock(m, v52)
	mBase = m.M
	v68 = v281
	goto L9
L12:
	;
	v277 = F__ZN2ib4warnD2Ev(m, v212)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L53
	} else {
		goto L70
	}
L13:
	;
	v276 = F___pthread_mutex_unlock(m, v52)
	mBase = m.M
	goto L1
L14:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v74 != int32(1) {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v77 = F___pthread_mutex_unlock(m, v52)
	mBase = m.M
	v79 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	v80 = int32(27589124)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589124, 0, 4)))
	if v82 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L16
L18:
	;
	v106 = int32(27589076)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589076, 0, 4)))
	if v108 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L19:
	;
	v86 = F___private_cond_signal(m, v80, int32(-1))
	mBase = m.M
	goto L18
L20:
	;
	goto L21
L21:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589124, 12, 4)))
	if v87 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v89 = int32(27589132)
	goto L25
L23:
	;
	goto L24
L24:
	;
	goto L18
L25:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589132, 0, 4)))
	v96 = base.AtomicRmwCmpxchg32(m, v89, int32(0), v92, v92+int32(1))
	if v92 != v96 {
		goto L25
	} else {
		goto L27
	}
L26:
	;
	F___wasilibc_futex_wake_wasix(m, v89, int32(2147483647))
	mBase = m.M
	goto L24
L27:
	;
	goto L26
L28:
	;
	v133 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = int64(20000000)
	v136 = int32(16)
	v142 = m.G0
	v144 = v142 - v136
	m.G0 = v144
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v136)), 0, 8)))
	if v146 <= int64(0) {
		goto L39
	} else {
		goto L40
	}
L29:
	;
	v112 = F___private_cond_signal(m, v106, int32(-1))
	mBase = m.M
	goto L28
L30:
	;
	goto L31
L31:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589076, 12, 4)))
	if v113 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v115 = int32(27589084)
	goto L35
L33:
	;
	goto L34
L34:
	;
	goto L28
L35:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589084, 0, 4)))
	v122 = base.AtomicRmwCmpxchg32(m, v115, int32(0), v118, v118+int32(1))
	if v118 != v122 {
		goto L35
	} else {
		goto L37
	}
L36:
	;
	F___wasilibc_futex_wake_wasix(m, v115, int32(2147483647))
	mBase = m.M
	goto L34
L37:
	;
	goto L36
L38:
	;
	v184 = m.G0
	v186 = v184 - int32(16)
	m.G0 = v186
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 8))) = int64(0)
	v191 = int64(1000000000)
	v194 = F___wasi_clock_time_get(m, int32(0), v191, v186+int32(8))
	mBase = m.M
	v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 8)))
	v197 = base.I64_div_u_s(v195, v191)
	goto L50
L39:
	;
	m.G0 = v144 + int32(16)
	goto L38
L40:
	;
	v150 = base.I64_div_u_s(v146, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8))) = v150
	v154 = v150*int64(3294967296) + v146
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4))) = uint32(v154)
	v156 = m.G1
	goto L41
L41:
	;
	v162 = F_clock_nanosleep(m, v144)
	mBase = m.M
	if v162 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L39
L43:
	;
	v163 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = v162
	v167 = int32(-1)
	goto L45
L44:
	;
	v167 = int32(0)
	goto L45
L45:
	;
	if v167 != int32(-1) {
		goto L39
	} else {
		goto L46
	}
L46:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	if v170 == int32(27) {
		goto L41
	} else {
		goto L47
	}
L47:
	;
	goto L42
L48:
	;
	if v197 < v68+int64(30) {
		v281 = v68
		goto L11
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	m.G0 = v186 + int32(16)
	goto L48
L52:
	;
	v206 = v14 + int32(16)
	base.MemoryFill(m, v206, int32(0), int32(140))
	v212 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v206)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	return
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(8926464)
	goto L55
L55:
	;
	v218 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v212, v14+int32(8))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v269 = int32(m.ExcTag)
	v270 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v273 = F__ZN2ib4warnD2Ev(m, v212)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L53
	} else {
		goto L69
	}
L58:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v197 - v46
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 8)))
	v225 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IxEERS3_T_(m, v218, v224)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8929572)
	v231 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v218, v14+int32(156))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v236 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v231, v233+int32(4))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L57
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8897846)
	v242 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v236, v14+int32(156))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v244 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v242, l0+int32(32))
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L57
	} else {
		goto L63
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8919151)
	v250 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v244, v14+int32(156))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L57
	} else {
		goto L64
	}
L64:
	;
	v252 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v250, v59)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L57
	} else {
		goto L65
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8802022)
	v258 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v252, v14+int32(156))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L57
	} else {
		goto L66
	}
L66:
	;
	v260 = F__ZN2ib6loggerlsIbEERS0_RKT_(m, v258, v57)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L57
	} else {
		goto L67
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8863664)
	v266 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v260, v14+int32(156))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L57
	} else {
		goto L68
	}
L68:
	;
	goto L12
L69:
	;
	{
		m.ExcTag = uint32(v269)
		m.ExcVals[0] = uint64(v270)
		m.ExcPending = 1
	}
	goto L53
L70:
	;
	v281 = v197
	goto L11
}
func F__Z34lock_trx_print_wait_and_mvcc_stateP8_IO_FILEPK5trx_t11my_hrtime_t(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	v6 = m.G0
	v8 = v6 - int32(752)
	m.G0 = v8
	v13 = F_fwrite(m, int32(8864434), int32(3), int32(1), l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1328, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1284, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1280, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(28))), 0, 4)))
		F__Z13trx_print_lowP8_IO_FILEPK5trx_tmmm(m, l0, l1, v15, v16, v20)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			v24 = l1 + int32(1388)
			v25 = F___pthread_mutex_lock(m, v24)
			mBase = m.M
			v30 = base.AtomicLoad32_8u(m, l1, int32(1384))
			if v30 == int32(1) {
				v35 = int32(16)
				base.Simd_p_fx774(m, l1, v8)
				v40 = F_fprintf(m, l0, int32(8931967), v8+v35)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return
				} else {
					v42 = F___pthread_mutex_unlock(m, v24)
					mBase = m.M
					v47 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(128), 4)))))
					if v47 != 0 {
						v49 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(184), 8)))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = l2 - v49
						v53 = F_fprintf(m, l0, int32(8947478), v8)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return
						} else {
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 1))))
							if v55&int32(8) == int32(0) {
								v61 = v8 + int32(32)
								v62 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 688, 4))) = v62
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 160, 4))) = v62
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 8))) = int64(68719476736)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4))) = v62
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 704, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4))) = v8 + int32(64)
								v77 = v8 + int32(196)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 176, 4))) = v77
								v80 = v8 + int32(204)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 168, 4))) = v80
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 164, 4))) = v80
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 172, 4))) = v77
								F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m, l0, v47, v61)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									v86 = int32(m.ExcTag)
									v87 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F__ZN5mtr_tD2Ev(m, v61)
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
									} else {
										{
											m.ExcTag = uint32(v86)
											m.ExcVals[0] = uint64(v87)
											m.ExcPending = 1
										}
									}
									return
								} else {
									F__ZN5mtr_tD2Ev(m, v61)
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return
									} else {
										v101 = F_fwrite(m, int32(8950241), int32(19), int32(1), l0)
										mBase = m.M
										v102 = m.ExcPending
										if v102 != 0 {
											return
										} else {
											m.G0 = v8 + int32(752)
											return
										}
									}
								}
							} else {
								F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m, l0, v47)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									return
								} else {
									v101 = F_fwrite(m, int32(8950241), int32(19), int32(1), l0)
									mBase = m.M
									v102 = m.ExcPending
									if v102 != 0 {
										return
									} else {
										m.G0 = v8 + int32(752)
										return
									}
								}
							}
						}
					} else {
						m.G0 = v8 + int32(752)
						return
					}
				}
			} else {
				v42 = F___pthread_mutex_unlock(m, v24)
				mBase = m.M
				v47 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(128), 4)))))
				if v47 != 0 {
					v49 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(184), 8)))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = l2 - v49
					v53 = F_fprintf(m, l0, int32(8947478), v8)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return
					} else {
						v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 1))))
						if v55&int32(8) == int32(0) {
							v61 = v8 + int32(32)
							v62 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 688, 4))) = v62
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 160, 4))) = v62
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 8))) = int64(68719476736)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4))) = v62
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 704, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4))) = v8 + int32(64)
							v77 = v8 + int32(196)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 176, 4))) = v77
							v80 = v8 + int32(204)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 168, 4))) = v80
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 164, 4))) = v80
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 172, 4))) = v77
							F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m, l0, v47, v61)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								v86 = int32(m.ExcTag)
								v87 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F__ZN5mtr_tD2Ev(m, v61)
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
								} else {
									{
										m.ExcTag = uint32(v86)
										m.ExcVals[0] = uint64(v87)
										m.ExcPending = 1
									}
								}
								return
							} else {
								F__ZN5mtr_tD2Ev(m, v61)
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return
								} else {
									v101 = F_fwrite(m, int32(8950241), int32(19), int32(1), l0)
									mBase = m.M
									v102 = m.ExcPending
									if v102 != 0 {
										return
									} else {
										m.G0 = v8 + int32(752)
										return
									}
								}
							}
						} else {
							F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m, l0, v47)
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return
							} else {
								v101 = F_fwrite(m, int32(8950241), int32(19), int32(1), l0)
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									return
								} else {
									m.G0 = v8 + int32(752)
									return
								}
							}
						}
					}
				} else {
					m.G0 = v8 + int32(752)
					return
				}
			}
		}
	}
}
func F__Z35fill_checksum_table_metadata_fieldsP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v13 = F_alloc_root(m, v11, int32(84))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v13 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(5)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8649084)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
			v33 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v13, l0, v9, v9+int32(8), int32(18485088), int32(6))
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v26 * int32(384)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4))) = int32(16284916)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(16284036)
				v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 2))))
				v46 = v44 | int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 2))) = uint16(v46)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v50 = F_alloc_root(m, v48, int32(8))
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v50 == int32(0) {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4))) = v13
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(18586424)
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v50
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v69
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v71 + int32(1)
					}
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v77 = F_alloc_root(m, v75, int32(96))
					mBase = m.M
					v78 = m.ExcPending
					if v78 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v77 != 0 {
							v85 = F__ZN4ItemC2EP3THD(m, v77, l0)
							mBase = m.M
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4))) = int32(18522012)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 88, 8))) = int64(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 80, 4))) = int32(16267728)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(16266852)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 56, 4))) = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 52, 4))) = int32(8571031)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4))) = int32(21)
						} else {
						}
						v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 68, 2))))
						v105 = v103 | int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 68, 2))) = uint16(v105)
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v109 = F_alloc_root(m, v107, int32(8))
						mBase = m.M
						v110 = m.ExcPending
						if v110 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v109 == int32(0) {
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4))) = v77
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(18586424)
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v109
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v128
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v130 + int32(1)
							}
							m.G0 = v9 + int32(16)
							return
						}
					}
				}
			}
		} else {
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 2))))
			v46 = v44 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 2))) = uint16(v46)
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v50 = F_alloc_root(m, v48, int32(8))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v50 == int32(0) {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4))) = v13
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(18586424)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v50
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v69
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v71 + int32(1)
				}
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v77 = F_alloc_root(m, v75, int32(96))
				mBase = m.M
				v78 = m.ExcPending
				if v78 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v77 != 0 {
						v85 = F__ZN4ItemC2EP3THD(m, v77, l0)
						mBase = m.M
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4))) = int32(18522012)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 88, 8))) = int64(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 80, 4))) = int32(16267728)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(16266852)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 56, 4))) = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 52, 4))) = int32(8571031)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4))) = int32(21)
					} else {
					}
					v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 68, 2))))
					v105 = v103 | int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 68, 2))) = uint16(v105)
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v109 = F_alloc_root(m, v107, int32(8))
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v109 == int32(0) {
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4))) = v77
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(18586424)
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v109
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v128
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v130 + int32(1)
						}
						m.G0 = v9 + int32(16)
						return
					}
				}
			}
		}
	}
}
func F__Z36and_new_conditions_to_optimized_condP3THDP4ItemPP10COND_EQUALR4ListIS1_EPNS1_11cond_resultE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v168 int32
	_ = v168
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int64
	_ = v391
	var v393 int32
	_ = v393
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v423 int64
	_ = v423
	var v428 int64
	_ = v428
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int64
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v454 int64
	_ = v454
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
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
	var v616 int32
	_ = v616
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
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
	var v706 int32
	_ = v706
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v777 int32
	_ = v777
	var v782 int32
	_ = v782
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v831 int64
	_ = v831
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v868 int32
	_ = v868
	v6 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(48)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = l1
	v19 = v15 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 23, 1))) = uint8(v6)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v30 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v15 + int32(48)
	return v868
L2:
	;
	v782 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 68, 1))))
	if v782&int32(4) == int32(0) {
		goto L208
	} else {
		goto L209
	}
L3:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 4, 4)))
	if v668 != 0 {
		goto L178
	} else {
		goto L179
	}
L4:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 4, 4)))
	if v477 != 0 {
		goto L119
	} else {
		goto L120
	}
L5:
	;
	v32 = l3
	v36 = v30
	v39 = v29
	goto L8
L6:
	;
	v100 = l1
	goto L7
L7:
	;
	if v100 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L8:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 112, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, v36)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	v100 = v98
	goto L7
L10:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	if v97 != 0 {
		v32 = v93
		v36 = v97
		v39 = v96
		goto L8
	} else {
		goto L26
	}
L11:
	;
	v93 = v39
	goto L10
L12:
	;
	return int32(0)
L13:
	;
	if v45 != int32(1) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 872, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v36)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	if v53 != int32(1) {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 892, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32) int32)(m, v36)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 888, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, v36)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L12
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(0)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 84, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	v76 = F__Z21check_simple_equalityP3THDRKN12Value_source7ContextEP4ItemS6_P10COND_EQUAL(m, l0, v15+int32(8), v72, v73, v15+int32(24))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	if v76 == int32(0) {
		v93 = v39
		goto L10
	} else {
		goto L20
	}
L20:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v84 = v82 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v84
	if v84 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v81
	v93 = v32
	goto L10
L22:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v86 != v87 {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	v89 = l3
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v89
	goto L21
L25:
	;
	v89 = v32
	goto L24
L26:
	;
	goto L9
L27:
	;
	v390 = F__ZN4ItemC2EP3THD(m, v378, l0)
	mBase = m.M
	v391 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 80, 8))) = v391
	v393 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 70, 2))) = uint16(v393)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4))) = int32(16363304)
	v401 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 68, 2))))
	v403 = v401 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 68, 2))) = uint16(v403)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 120, 8))) = v391
	v407 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 112, 1))) = uint8(v407)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 104, 8))) = v391
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 96, 4))) = v393
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 140, 4))) = v393
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 128, 4))) = int32(16217100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 132, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 136, 4))) = v390 + int32(132)
	v423 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4))) = int32(16216200)
	v428 = v423 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v428)>>(uint(int64(32))%64))) != 0 {
		goto L102
	} else {
		goto L103
	}
L28:
	;
	v386 = int32(0)
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4))) = v386
	v868 = v386
	goto L1
L29:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 4, 4)))
	if v316 != 0 {
		goto L81
	} else {
		goto L82
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v15 + int32(8)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 112, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v100)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L12
	} else {
		goto L34
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v15 + int32(8)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 112, 4)))
	v274 = m.T0[v273].(func(*base.Module, int32) int32)(m, v100)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L12
	} else {
		goto L68
	}
L34:
	;
	if v122 != int32(11) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 872, 4)))
	v128 = m.T0[v127].(func(*base.Module, int32) int32)(m, v100)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L12
	} else {
		goto L36
	}
L36:
	;
	if v128 != int32(12) {
		goto L33
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 140, 4))) = int32(0)
	v135 = v100 + int32(132)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 132, 4)))
	if v136 == int32(18586424) {
		v168 = v135
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v189 = v100 + int32(160)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 4)))
	if v191 != 0 {
		goto L46
	} else {
		goto L47
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 136, 4))) = v168
	goto L38
L40:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 160, 4)))
	if v136 == v139 {
		v168 = v135
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v147 = v136
	v150 = int32(1)
	goto L42
L42:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 140, 4))) = v150
	if v154 == int32(18586424) {
		goto L38
	} else {
		goto L44
	}
L43:
	;
	v168 = v147
	goto L39
L44:
	;
	if v154 != v139 {
		v147 = v154
		v150 = v150 + int32(1)
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v197 = v191
	v200 = v190
	goto L49
L47:
	;
	goto L48
L48:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4)))
	if v225 == int32(0) {
		goto L3
	} else {
		goto L53
	}
L49:
	;
	v204 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 172, 4))) = v204
	F__ZN10Item_equal15merge_into_listEP3THDP4ListIS_Ebb(m, v197, l0, v189, v204, v204)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L12
	} else {
		goto L51
	}
L50:
	;
	goto L48
L51:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
	if v211 != 0 {
		v197 = v211
		v200 = v210
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	v233 = v225
	v235 = v224
	goto L54
L54:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 284, 4)))
	v242 = m.T0[v241].(func(*base.Module, int32) int32)(m, v233)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L12
	} else {
		goto L58
	}
L55:
	;
	goto L3
L56:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4)))
	if v264 != 0 {
		v233 = v264
		v235 = v263
		goto L54
	} else {
		goto L65
	}
L57:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 48, 4)))
	m.T0[v253].(func(*base.Module, int32))(m, v233)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L12
	} else {
		goto L62
	}
L58:
	;
	if v242 == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 172, 4)))
	v248 = m.T0[v247].(func(*base.Module, int32) int32)(m, v233)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L12
	} else {
		goto L60
	}
L60:
	;
	if v248 != 0 {
		goto L57
	} else {
		goto L61
	}
L61:
	;
	v250 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 23, 1))) = uint8(v250)
	goto L56
L62:
	;
	v256 = int32(0)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 44, 4)))
	v260 = m.T0[v259].(func(*base.Module, int32, int32, int32) int32)(m, v233, l0, v256)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L12
	} else {
		goto L63
	}
L63:
	;
	if v260 != 0 {
		v868 = v256
		goto L1
	} else {
		goto L64
	}
L64:
	;
	goto L56
L65:
	;
	goto L55
L66:
	;
	if v286 == int32(0) {
		goto L28
	} else {
		goto L80
	}
L67:
	;
	v294 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 172, 4))) = v294
	F__ZN10Item_equal15merge_into_listEP3THDP4ListIS_Ebb(m, v100, l0, v19, v294, v294)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L12
	} else {
		goto L79
	}
L68:
	;
	if v274 == int32(1) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 872, 4)))
	v280 = m.T0[v279].(func(*base.Module, int32) int32)(m, v100)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L12
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	goto L74
L72:
	;
	if v280 == int32(17) {
		goto L67
	} else {
		goto L73
	}
L73:
	;
	goto L71
L74:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v286 = F_alloc_root(m, v284, int32(8))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L12
	} else {
		goto L78
	}
L77:
	;
	goto L66
L78:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L79:
	;
	goto L29
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = int32(18586424)
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = v286
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v308
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v310 + int32(1)
	goto L29
L81:
	;
	v318 = v315
	v322 = v316
	goto L84
L82:
	;
	goto L83
L83:
	;
	v367 = int32(0)
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	if base.Ui32(v369+(v370+v371)) < base.Ui32(int32(2)) {
		v472 = v367
		v475 = v367
		goto L4
	} else {
		goto L96
	}
L84:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 284, 4)))
	v331 = m.T0[v330].(func(*base.Module, int32) int32)(m, v322)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L12
	} else {
		goto L88
	}
L85:
	;
	goto L83
L86:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 4, 4)))
	if v354 != 0 {
		v318 = v353
		v322 = v354
		goto L84
	} else {
		goto L95
	}
L87:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 48, 4)))
	m.T0[v342].(func(*base.Module, int32))(m, v322)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L12
	} else {
		goto L92
	}
L88:
	;
	if v331 == int32(0) {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 172, 4)))
	v337 = m.T0[v336].(func(*base.Module, int32) int32)(m, v322)
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L12
	} else {
		goto L90
	}
L90:
	;
	if v337 != 0 {
		goto L87
	} else {
		goto L91
	}
L91:
	;
	v339 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 23, 1))) = uint8(v339)
	goto L86
L92:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 44, 4)))
	v348 = m.T0[v347].(func(*base.Module, int32, int32, int32) int32)(m, v322, l0, int32(0))
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L12
	} else {
		goto L93
	}
L93:
	;
	if v348 == int32(0) {
		goto L86
	} else {
		goto L94
	}
L94:
	;
	v868 = int32(0)
	goto L1
L95:
	;
	goto L85
L96:
	;
	goto L97
L97:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v378 = F_alloc_root(m, v376, int32(176))
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L12
	} else {
		goto L101
	}
L100:
	;
	goto L27
L101:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L102:
	;
	v433 = int32(-1)
	goto L104
L103:
	;
	v433 = base.I32_wrap_i64(v428)
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4))) = v433
	goto L105
L105:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16216308, 0, 4)))
	m.T0[v436].(func(*base.Module, int32))(m, v390)
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4))) = int32(16251608)
	v448 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 112, 1))) = uint8(v448)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 128, 4))) = int32(16252508)
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 160, 4))) = v452
	v454 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 152, 8))) = v454
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v459 = base.B2i32(v452 == int32(18586424))
	if v452 == int32(18586424) {
		goto L110
	} else {
		goto L111
	}
L107:
	;
	v439 = int32(m.ExcTag)
	v440 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v443 = F__ZN16Item_basic_valueD2Ev(m, v390)
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L12
	} else {
		goto L109
	}
L108:
	;
	goto L106
L109:
	;
	{
		m.ExcTag = uint32(v439)
		m.ExcVals[0] = uint64(v440)
		m.ExcPending = 1
	}
	goto L12
L110:
	;
	v460 = v448
	goto L112
L111:
	;
	v460 = v457
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 168, 4))) = v460
	v463 = v390 + int32(160)
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	if v457 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v465 = v464
	goto L115
L114:
	;
	v465 = v463
	goto L115
L115:
	;
	if v452 == int32(18586424) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v466 = v463
	goto L118
L117:
	;
	v466 = v465
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 164, 4))) = v466
	v472 = v390
	v475 = v390 + int32(152)
	goto L4
L119:
	;
	v483 = v477
	v486 = v476
	goto L122
L120:
	;
	goto L121
L121:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	if v550 == int32(18586424) {
		goto L140
	} else {
		goto L141
	}
L122:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 112, 4)))
	v492 = m.T0[v491].(func(*base.Module, int32) int32)(m, v483)
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L12
	} else {
		goto L125
	}
L123:
	;
	goto L121
L124:
	;
	goto L130
L125:
	;
	if v492 != int32(11) {
		v508 = v483
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 872, 4)))
	v498 = m.T0[v497].(func(*base.Module, int32) int32)(m, v483)
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L12
	} else {
		goto L127
	}
L127:
	;
	if v498 != int32(13) {
		v508 = v483
		goto L124
	} else {
		goto L128
	}
L128:
	;
	v502 = int32(0)
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 304, 4)))
	v506 = m.T0[v505].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v483, l0, v475, v502, v502)
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L12
	} else {
		goto L129
	}
L129:
	;
	v508 = v506
	goto L124
L130:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v511 = F_alloc_root(m, v509, int32(8))
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	if v511 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L132:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L12
	} else {
		goto L134
	}
L133:
	;
	goto L131
L134:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L135:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 4, 4)))
	if v537 != 0 {
		v483 = v537
		v486 = v536
		goto L122
	} else {
		goto L139
	}
L136:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 4))) = int32(0)
	goto L135
L137:
	;
	goto L138
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 4, 4))) = v508
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4))) = int32(18586424)
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = v511
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v530
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v532 + int32(1)
	goto L135
L139:
	;
	goto L123
L140:
	;
	if v472 != 0 {
		goto L148
	} else {
		goto L149
	}
L141:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	if v553 == int32(18586424) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v556
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v550
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	if v556 != 0 {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	goto L144
L144:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 4))) = v550
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v566
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v568 + v569
	goto L140
L145:
	;
	v562 = v559
	goto L147
L146:
	;
	v562 = v15 + int32(8)
	goto L147
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v562
	goto L140
L148:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	if v573 == int32(18586424) {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	goto L150
L150:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v602
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 4)))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 112, 4)))
	v606 = m.T0[v605].(func(*base.Module, int32) int32)(m, v602)
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L12
	} else {
		goto L160
	}
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v472
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v472 + int32(152)
	v777 = v472
	goto L2
L152:
	;
	v577 = v472 + int32(132)
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 4)))
	if v578 == int32(18586424) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 140, 4))) = v581
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 132, 4))) = v573
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v581 != 0 {
		goto L156
	} else {
		goto L157
	}
L154:
	;
	goto L155
L155:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 4))) = v573
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 136, 4))) = v589
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 140, 4)))
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 140, 4))) = v591 + v592
	goto L151
L156:
	;
	v585 = v584
	goto L158
L157:
	;
	v585 = v577
	goto L158
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 136, 4))) = v585
	goto L151
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v777 = v602
	goto L2
L160:
	;
	if v606 != int32(1) {
		goto L159
	} else {
		goto L161
	}
L161:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 4)))
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 872, 4)))
	v612 = m.T0[v611].(func(*base.Module, int32) int32)(m, v602)
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		goto L12
	} else {
		goto L162
	}
L162:
	;
	if v612 != int32(17) {
		goto L159
	} else {
		goto L163
	}
L163:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v616 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v620 = F__ZN9Sql_allocnwEm(m, int32(20))
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L12
	} else {
		goto L167
	}
L165:
	;
	v632 = v616
	goto L166
L166:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 4))) = v633
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 4, 4))) = v635
	v638 = v632 + int32(8)
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	if v639 == int32(18586424) {
		goto L172
	} else {
		goto L173
	}
L167:
	;
	if v620 != 0 {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 8, 4))) = int32(18586424)
	v624 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 16, 4))) = v624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 4, 4))) = v624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 12, 4))) = v620 + int32(8)
	goto L170
L169:
	;
	goto L170
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v620
	v632 = v620
	goto L166
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 12, 4))) = v649
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 16, 4))) = v650
	v777 = v602
	goto L2
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 0, 4))) = int32(18586424)
	v649 = v638
	v650 = int32(0)
	goto L171
L173:
	;
	goto L174
L174:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 0, 4))) = v639
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	if v645 != 0 {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v648 = v647
	goto L177
L176:
	;
	v648 = v638
	goto L177
L177:
	;
	v649 = v648
	v650 = v645
	goto L171
L178:
	;
	v674 = v668
	v676 = v667
	goto L181
L179:
	;
	goto L180
L180:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	if v744 == int32(18586424) {
		goto L199
	} else {
		goto L200
	}
L181:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 4)))
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 112, 4)))
	v683 = m.T0[v682].(func(*base.Module, int32) int32)(m, v674)
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L12
	} else {
		goto L184
	}
L182:
	;
	goto L180
L183:
	;
	goto L189
L184:
	;
	if v683 != int32(11) {
		v702 = v674
		goto L183
	} else {
		goto L185
	}
L185:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 4)))
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 872, 4)))
	v689 = m.T0[v688].(func(*base.Module, int32) int32)(m, v674)
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L12
	} else {
		goto L186
	}
L186:
	;
	if v689 != int32(13) {
		v702 = v674
		goto L183
	} else {
		goto L187
	}
L187:
	;
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	v696 = int32(0)
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 4)))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 304, 4)))
	v700 = m.T0[v699].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v674, l0, v693+int32(152), v696, v696)
	mBase = m.M
	v701 = m.ExcPending
	if v701 != 0 {
		goto L12
	} else {
		goto L188
	}
L188:
	;
	v702 = v700
	goto L183
L189:
	;
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v705 = F_alloc_root(m, v703, int32(8))
	mBase = m.M
	v706 = m.ExcPending
	if v706 != 0 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	if v705 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L191:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v712 = m.ExcPending
	if v712 != 0 {
		goto L12
	} else {
		goto L193
	}
L192:
	;
	goto L190
L193:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L194:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 4)))
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 4, 4)))
	if v731 != 0 {
		v674 = v731
		v676 = v730
		goto L181
	} else {
		goto L198
	}
L195:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 4))) = int32(0)
	goto L194
L196:
	;
	goto L197
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4, 4))) = v702
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 4))) = int32(18586424)
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 0, 4))) = v705
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 136, 4)))
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 136, 4))) = v724
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 140, 4))) = v726 + int32(1)
	goto L194
L198:
	;
	goto L182
L199:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v765 + int32(152)
	if v765 != 0 {
		v777 = v765
		goto L2
	} else {
		goto L207
	}
L200:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	if v747 == int32(18586424) {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 132, 4))) = v744
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 140, 4))) = v751
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 164, 4)))
	if v751 != 0 {
		goto L204
	} else {
		goto L205
	}
L202:
	;
	goto L203
L203:
	;
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 0, 4))) = v744
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 136, 4))) = v758
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 140, 4)))
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 140, 4))) = v760 + v761
	goto L199
L204:
	;
	v754 = v753
	goto L206
L205:
	;
	v754 = v135
	goto L206
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 136, 4))) = v754
	goto L199
L207:
	;
	v868 = int32(0)
	goto L1
L208:
	;
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 44, 4)))
	v791 = m.T0[v790].(func(*base.Module, int32, int32, int32) int32)(m, v777, l0, v15+int32(44))
	mBase = m.M
	v792 = m.ExcPending
	if v792 != 0 {
		goto L12
	} else {
		goto L211
	}
L209:
	;
	v795 = v777
	goto L210
L210:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v796 != 0 {
		goto L215
	} else {
		goto L216
	}
L211:
	;
	if v791 != 0 {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v868 = int32(0)
	goto L1
L213:
	;
	goto L214
L214:
	;
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	v795 = v794
	goto L210
L215:
	;
	F__Z24propagate_new_equalitiesP3THDP4ItemP4ListI10Item_equalEP10COND_EQUALPb(m, l0, v795, v796+int32(8), int32(0), v15+int32(23))
	mBase = m.M
	v803 = m.ExcPending
	if v803 != 0 {
		goto L12
	} else {
		goto L218
	}
L216:
	;
	v825 = v795
	goto L217
L217:
	;
	v826 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 23, 1))))
	if v825 == int32(0) {
		v847 = v826
		goto L221
	} else {
		goto L222
	}
L218:
	;
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(18769752)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(0)
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 0, 4)))
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 664, 4)))
	v816 = m.T0[v815].(func(*base.Module, int32, int32, int32, int32) int32)(m, v804, l0, v15+int32(8), v813)
	mBase = m.M
	v817 = m.ExcPending
	if v817 != 0 {
		goto L12
	} else {
		goto L219
	}
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v816
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4)))
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 300, 4)))
	m.T0[v820].(func(*base.Module, int32))(m, v816)
	mBase = m.M
	v822 = m.ExcPending
	if v822 != 0 {
		goto L12
	} else {
		goto L220
	}
L220:
	;
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	v825 = v823
	goto L217
L221:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	if v848 == int32(0) {
		v868 = v848
		goto L1
	} else {
		goto L228
	}
L222:
	;
	if v826&int32(1) != 0 {
		v847 = v826
		goto L221
	} else {
		goto L223
	}
L223:
	;
	v831 = int64(4294967908)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v831
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 0, 4)))
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = v831
	v837 = int32(0)
	v839 = m.T0[v834].(func(*base.Module, int32, int32, int32, int32) int32)(m, v825, v15, v837, v837)
	mBase = m.M
	v840 = m.ExcPending
	if v840 != 0 {
		goto L12
	} else {
		goto L224
	}
L224:
	;
	if v839 == int32(0) {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v843 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 23, 1))))
	v847 = v843
	goto L221
L226:
	;
	goto L227
L227:
	;
	v844 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 23, 1))) = uint8(v844)
	v847 = v844
	goto L221
L228:
	;
	if v847&int32(1) == int32(0) {
		v868 = v848
		goto L1
	} else {
		goto L229
	}
L229:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 0, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 308, 4)))
	v858 = m.T0[v857].(func(*base.Module, int32, int32, int32, int32) int32)(m, v848, l0, l4, int32(1))
	mBase = m.M
	v859 = m.ExcPending
	if v859 != 0 {
		goto L12
	} else {
		goto L230
	}
L230:
	;
	v868 = v858
	goto L1
}
func F__Z36lock_clust_rec_modify_check_and_lockPK11buf_block_tPKhP12dict_index_tPKtP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v66 int32
	_ = v66
	var v78 int64
	_ = v78
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	v14 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))))
	if int32(0) <= v14 {
		v17 = int32(-5)
	} else {
		v17 = int32(-4)
	}
	v19 = int32(40)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v19)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v19)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v29 = int32(base.Ui32(v25)>>(uint(int32(14))%32)) & int32(4095)
	if v29 != 0 {
		v48 = v29
	} else {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(28))), 0, 4)))
		v36 = int32(base.Ui32(v32)>>(uint(int32(10))%32)) & int32(1023)
		if v36 == int32(0) {
			v48 = int32(0)
		} else {
			v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(4)+v36<<(uint(int32(1))%32))), 0, 2))))
			v48 = v45 & int32(16383)
		}
	}
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v17)), 0, 2))))
	v50 = int32(0)
	v52 = l1 + v48
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))))
	v54 = int32(8)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(2))), 0, 4)))
	v78 = base.I64_extend_i32_u(v53<<(uint(v54)%32)|int32(base.Ui32(v53)>>(uint(v54)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v66^base.I32_rotr(v66, int32(16)))&int32(-16711936))>>(uint(v54)%32))^base.I32_rotr(v66, v54))
	v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 8)))
	if base.Ui64(v79) < base.Ui64(v78) {
		v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 72, 8)))
		if v78 == v81 {
			v112 = v50
			return v112
		} else {
			v85 = F__ZN13rw_trx_hash_t4findEP5trx_tyb(m, int32(18672960), v24, v78, int32(1))
			mBase = m.M
			v88 = m.ExcPending
			if v88 != 0 {
				return int32(0)
			} else {
				v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
				v91 = F__ZL37lock_rec_convert_impl_to_expl_for_trxP5trx_tRK11buf_block_tPKhP12dict_index_t(m, v85, v89, v90, l1, l2)
				mBase = m.M
				v92 = m.ExcPending
				if v92 != 0 {
					return int32(0)
				} else {
					v93 = v91
					if v93 == v24 {
						v112 = v50
						return v112
					} else {
						v97 = int32(8)
						v106 = F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t(m, int32(1), int32(1027), l0, int32(base.Ui32((v49<<(uint(v97)%32)|int32(base.Ui32(v49)>>(uint(v97)%32)))&int32(65528))>>(uint(int32(3))%32)), l2, l4)
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
							return int32(0)
						} else {
							if v106 != int32(9) {
								v111 = v106
							} else {
								v111 = int32(0)
							}
							v112 = v111
							return v112
						}
					}
				}
			}
		}
	} else {
		v93 = v50
		if v93 == v24 {
			v112 = v50
			return v112
		} else {
			v97 = int32(8)
			v106 = F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t(m, int32(1), int32(1027), l0, int32(base.Ui32((v49<<(uint(v97)%32)|int32(base.Ui32(v49)>>(uint(v97)%32)))&int32(65528))>>(uint(int32(3))%32)), l2, l4)
			mBase = m.M
			v107 = m.ExcPending
			if v107 != 0 {
				return int32(0)
			} else {
				if v106 != int32(9) {
					v111 = v106
				} else {
					v111 = int32(0)
				}
				v112 = v111
				return v112
			}
		}
	}
}
