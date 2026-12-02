package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL41btr_estimate_number_of_different_key_valsP12dict_index_ty(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v210 float64
	_ = v210
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v222, v222__h uint64
	_, _ = v222, v222__h
	var v223 int32
	_ = v223
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v259 int32
	_ = v259
	var v267 int32
	_ = v267
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v511 int64
	_ = v511
	var v512 int64
	_ = v512
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v541 int32
	_ = v541
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v716 int32
	_ = v716
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v775 int32
	_ = v775
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v805 int32
	_ = v805
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v818 int32
	_ = v818
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v867 int32
	_ = v867
	var v870 int32
	_ = v870
	var v873 int32
	_ = v873
	var v876 int32
	_ = v876
	var v918 int32
	_ = v918
	var v924 int32
	_ = v924
	var v926 int64
	_ = v926
	var v929 int32
	_ = v929
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v982 int32
	_ = v982
	var v985 int32
	_ = v985
	var v998 int32
	_ = v998
	var v1002 int32
	_ = v1002
	var v1005 int64
	_ = v1005
	var v1011 int32
	_ = v1011
	var v1015 int64
	_ = v1015
	var v1020 int64
	_ = v1020
	var v1021 int64
	_ = v1021
	var v1026 int32
	_ = v1026
	var v1062 int32
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1067 int32
	_ = v1067
	var v1102 int32
	_ = v1102
	var v1104 int32
	_ = v1104
	var v1144 int32
	_ = v1144
	var v1148 int32
	_ = v1148
	var v1149 int64
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1153 int64
	_ = v1153
	var v1156 int64
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1161 int64
	_ = v1161
	var v1163 int64
	_ = v1163
	var v1166 int64
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1178 int32
	_ = v1178
	var v1180 int32
	_ = v1180
	var v1184 int32
	_ = v1184
	var v1188 int32
	_ = v1188
	var v1190 int32
	_ = v1190
	var v1192 int32
	_ = v1192
	var v1195 int32
	_ = v1195
	var v1199 int32
	_ = v1199
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1204 int32
	_ = v1204
	var v1209 int32
	_ = v1209
	var v1212 int32
	_ = v1212
	var v1217 int32
	_ = v1217
	var v1225 int32
	_ = v1225
	var v1229 int32
	_ = v1229
	var v1232 int64
	_ = v1232
	var v1234 int32
	_ = v1234
	var v1243 int32
	_ = v1243
	var v1246 int32
	_ = v1246
	var v1247 int32
	_ = v1247
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1257 int32
	_ = v1257
	var v1259 int32
	_ = v1259
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1277 int32
	_ = v1277
	var v1278 int32
	_ = v1278
	var v1289 int32
	_ = v1289
	var v1295 int32
	_ = v1295
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1303 int32
	_ = v1303
	var v1306 int32
	_ = v1306
	var v1309 int32
	_ = v1309
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1316 int32
	_ = v1316
	var v1320 int32
	_ = v1320
	var v1321 int32
	_ = v1321
	var v1331 int32
	_ = v1331
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1366 int32
	_ = v1366
	var v1367, v1367__h uint64
	_, _ = v1367, v1367__h
	var v1369, v1369__h uint64
	_, _ = v1369, v1369__h
	var v1376, v1376__h uint64
	_, _ = v1376, v1376__h
	var v1384 int32
	_ = v1384
	var v1390 int32
	_ = v1390
	var v1425 int32
	_ = v1425
	var v1428 int32
	_ = v1428
	var v1429 int64
	_ = v1429
	var v1433 int32
	_ = v1433
	var v1439 int32
	_ = v1439
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1456 int32
	_ = v1456
	var v1489 int64
	_ = v1489
	var v1490 int32
	_ = v1490
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1499 int32
	_ = v1499
	var v1500 int64
	_ = v1500
	var v1501 int32
	_ = v1501
	var v1512 int32
	_ = v1512
	var v1520 int32
	_ = v1520
	var v1525 int32
	_ = v1525
	var v1550 int32
	_ = v1550
	var v1558 int32
	_ = v1558
	var v1562 int32
	_ = v1562
	var v1570 int32
	_ = v1570
	var v1591 int32
	_ = v1591
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1599 int32
	_ = v1599
	var v1600 int32
	_ = v1600
	var v1606 int32
	_ = v1606
	var v1608 int32
	_ = v1608
	var v1610 int32
	_ = v1610
	var v1612 int32
	_ = v1612
	var v1613 int32
	_ = v1613
	var v1623 int32
	_ = v1623
	var v1624 int32
	_ = v1624
	var v1628 int32
	_ = v1628
	var v1629 int32
	_ = v1629
	var v1637 int32
	_ = v1637
	var v1643 int32
	_ = v1643
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1650 int32
	_ = v1650
	var v1653 int32
	_ = v1653
	var v1656 int32
	_ = v1656
	var v1657 int32
	_ = v1657
	var v1659 int32
	_ = v1659
	var v1667 int32
	_ = v1667
	var v1668 int32
	_ = v1668
	var v1678 int32
	_ = v1678
	var v1679 int32
	_ = v1679
	var v1681 int32
	_ = v1681
	var v1713 int32
	_ = v1713
	var v1722 int32
	_ = v1722
	var v1726 int32
	_ = v1726
	var v1733 int32
	_ = v1733
	var v1735 int32
	_ = v1735
	var v1744 int32
	_ = v1744
	var v1749 int32
	_ = v1749
	var v1755 int32
	_ = v1755
	var v1761 int32
	_ = v1761
	var v1764 int32
	_ = v1764
	var v1768 int32
	_ = v1768
	var v1777 int32
	_ = v1777
	var v1829 int32
	_ = v1829
	var v1848 int32
	_ = v1848
	var v1853 int32
	_ = v1853
	var v1859 int32
	_ = v1859
	var v1860 int32
	_ = v1860
	var v1861 int32
	_ = v1861
	var v1866 int32
	_ = v1866
	var v1867 int32
	_ = v1867
	var v1868 int32
	_ = v1868
	var v1870 int32
	_ = v1870
	var v1877 int32
	_ = v1877
	var v1882 int32
	_ = v1882
	var v1883 int32
	_ = v1883
	var v1917 int32
	_ = v1917
	var v1918, v1918__h uint64
	_, _ = v1918, v1918__h
	var v1920, v1920__h uint64
	_, _ = v1920, v1920__h
	var v1926 int32
	_ = v1926
	var v1933 int32
	_ = v1933
	var v1973 int32
	_ = v1973
	var v1974 int32
	_ = v1974
	var v2008 int64
	_ = v2008
	var v2015 int32
	_ = v2015
	var v2057 int32
	_ = v2057
	var v2058 int32
	_ = v2058
	var v2068 int32
	_ = v2068
	var v2069 int32
	_ = v2069
	var v2070 int32
	_ = v2070
	var v2103 int32
	_ = v2103
	var v2104, v2104__h uint64
	_, _ = v2104, v2104__h
	var v2106, v2106__h uint64
	_, _ = v2106, v2106__h
	var v2113, v2113__h uint64
	_, _ = v2113, v2113__h
	var v2121 int32
	_ = v2121
	var v2127 int32
	_ = v2127
	var v2162 int32
	_ = v2162
	var v2165 int32
	_ = v2165
	var v2166 int64
	_ = v2166
	var v2170 int32
	_ = v2170
	var v2176 int32
	_ = v2176
	var v2191 int32
	_ = v2191
	var v2192 int32
	_ = v2192
	var v2193 int32
	_ = v2193
	var v2226 int64
	_ = v2226
	var v2227 int32
	_ = v2227
	var v2229 int32
	_ = v2229
	var v2230 int32
	_ = v2230
	var v2236 int32
	_ = v2236
	var v2237 int64
	_ = v2237
	var v2238 int32
	_ = v2238
	var v2249 int32
	_ = v2249
	var v2288 int32
	_ = v2288
	var v2289 int32
	_ = v2289
	var v2290 int32
	_ = v2290
	var v2295 int32
	_ = v2295
	var v2296 int32
	_ = v2296
	var v2298 int32
	_ = v2298
	var v2306 int32
	_ = v2306
	var v2309 int32
	_ = v2309
	var v2310 int32
	_ = v2310
	var v2313 int32
	_ = v2313
	var v2325 int32
	_ = v2325
	var v2326 int32
	_ = v2326
	var v2328 int32
	_ = v2328
	var v2360 int32
	_ = v2360
	var v2369 int32
	_ = v2369
	var v2373 int32
	_ = v2373
	var v2380 int32
	_ = v2380
	var v2382 int32
	_ = v2382
	var v2391 int32
	_ = v2391
	var v2396 int32
	_ = v2396
	var v2402 int32
	_ = v2402
	var v2408 int32
	_ = v2408
	var v2411 int32
	_ = v2411
	var v2415 int32
	_ = v2415
	var v2418 int32
	_ = v2418
	var v2425 int32
	_ = v2425
	var v2430 int32
	_ = v2430
	var v2459 int32
	_ = v2459
	var v2460 int32
	_ = v2460
	var v2464 int64
	_ = v2464
	var v2467 int64
	_ = v2467
	var v2472 int32
	_ = v2472
	var v2513 int32
	_ = v2513
	var v2514 int64
	_ = v2514
	var v2517 int32
	_ = v2517
	var v2519 int32
	_ = v2519
	var v2523 int32
	_ = v2523
	var v2527 int32
	_ = v2527
	var v2530 int64
	_ = v2530
	var v2533 int32
	_ = v2533
	v4 = int32(0)
	v39 = m.G0
	v41 = v39 - int32(784)
	m.G0 = v41
	v44 = v41 - int32(-64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 688, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 160, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4))) = v44 + int32(32)
	v60 = v44 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 176, 4))) = v60
	v63 = v44 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 168, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 164, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 172, 4))) = v60
	goto L1
L1:
	;
	v67 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 60, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v67
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 56, 4))) = v67
	goto L3
L2:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L3:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
	v87 = int32(base.Ui32(v85) >> (uint(int32(10)) % 32))
	v89 = v87 & int32(1023)
	v92 = v78<<(uint(int32(2))%32)&int32(4092) + v89<<(uint(int32(4))%32)
	if v92 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v2513 = int32(m.ExcTag)
	v2514 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v2517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v2517 != 0 {
		goto L342
	} else {
		goto L343
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 60, 4))) = v96
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(36))), 0, 4)))
	v116 = v89 << (uint(int32(3)) % 32)
	v117 = v114 + v116
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(24))), 0, 4)))
	if base.Ui32(v120) < base.Ui32(v117) {
		goto L15
	} else {
		goto L16
	}
L7:
	;
	v94 = v92
	goto L9
L8:
	;
	v94 = int32(64)
	goto L9
L9:
	;
	v96 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, int32(0), v94, int32(0))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	if v96 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v110 = v101
	goto L6
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4))) = v96
	v110 = v96
	goto L6
L14:
	;
	v142 = int32(0)
	v143 = base.B2i32(v116 == v142)
	if v143 == v142 {
		goto L20
	} else {
		goto L21
	}
L15:
	;
	v123 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v96, v116)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L5
	} else {
		goto L18
	}
L16:
	;
	v131 = v110
	v132 = v114
	v133 = v117
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(36))), 0, 4))) = v133
	v141 = v131 + v132
	goto L14
L18:
	;
	if v123 == int32(0) {
		v141 = int32(0)
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(36))), 0, 4)))
	v131 = v123
	v132 = v129
	v133 = v129 + v116
	goto L17
L20:
	;
	base.MemoryFill(m, v141, int32(0), v116)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 60, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 8, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(24))), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(36))), 0, 4)))
	v156 = v155 + v116
	if base.Ui32(v152) < base.Ui32(v156) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v143 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	v159 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v148, v116)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L5
	} else {
		goto L27
	}
L25:
	;
	v167 = v149
	v168 = v155
	v169 = v156
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(36))), 0, 4))) = v169
	v177 = v167 + v168
	goto L23
L27:
	;
	if v159 == int32(0) {
		v177 = int32(0)
		goto L23
	} else {
		goto L28
	}
L28:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(36))), 0, 4)))
	v167 = v159
	v168 = v165
	v169 = v165 + v116
	goto L26
L29:
	;
	base.MemoryFill(m, v177, int32(0), v116)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619196, 0, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v183) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702602), int32(842))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L5
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742768, 0, 1))))
	if v192 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L2
L36:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 48, 8))) = int64(0)
	v222, v222__h = 0x0, 0x0
	v223 = int32(32)
	base.Simd_p_v128_store(m, v41, v223, v222, v222__h)
	base.Simd_p_v128_store(m, v41, int32(16), v222, v222__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = l1
	v230 = v85 & int32(1024)
	v232 = v87 & int32(1022)
	v236 = v89<<(uint(int32(1))%32) + int32(6)
	v238 = v89 << (uint(int32(3)) % 32)
	v239 = v177 + v238
	v242 = v238 + v141 - int32(8)
	v244 = l1 + v223
	v259 = int32(0)
	v267 = v4
	v278 = v4
	v285 = v4
	goto L56
L37:
	;
	v193 = int32(1)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	if base.Ui32(v194) <= base.Ui32(v193) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	goto L39
L39:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	if v202 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L40:
	;
	v197 = v193
	goto L42
L41:
	;
	v197 = v194
	goto L42
L42:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742744, 0, 4)))
	if base.Ui32(v194) < base.Ui32(v199) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v201 = v197
	goto L45
L44:
	;
	v201 = v199
	goto L45
L45:
	;
	v218 = v201
	goto L36
L46:
	;
	v218 = int32(1)
	goto L36
L47:
	;
	goto L48
L48:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742744, 0, 4)))
	if base.Ui32(v202) <= base.Ui32(v207) {
		v218 = v202
		goto L36
	} else {
		goto L49
	}
L49:
	;
	goto L50
L50:
	;
	v210 = F_log2(m, base.F64_convert_i32_u(v202))
	mBase = m.M
	goto L51
L51:
	;
	v213 = base.I32_trunc_sat_f64_u(base.F64_mul(v210, base.F64_convert_i32_u(v207)))
	if base.Ui32(v202) < base.Ui32(v213) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v215 = v202
	goto L55
L54:
	;
	v215 = v213
	goto L55
L55:
	;
	v218 = v215
	goto L36
L56:
	;
	if base.Ui32(v278) < base.Ui32(v218) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
	v1246 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1243-int32(2))), 0, 2))))
	v1247 = int32(8)
	v1253 = (v1246<<(uint(v1247)%32) | int32(base.Ui32(v1246)>>(uint(v1247)%32))) & int32(65535)
	v1254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 168, 4)))
	v1257 = int32(0)
	v1259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1261 = (v1257 - v1259) & v1243
	v1262 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1261)), 42, 1))))
	if v1262 < v1257 {
		goto L221
	} else {
		goto L222
	}
L59:
	;
	v287 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 688, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 160, 4))) = v287
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 2))) = uint16(v287)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v287
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 712, 4))) = v287
	v304 = v44 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 176, 4))) = v304
	v307 = v44 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 168, 4))) = v307
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 164, 4))) = v307
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 172, 4))) = v304
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 6, 1))))
	v313 = v311 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 6, 1))) = uint8(v313)
	goto L62
L60:
	;
	goto L61
L61:
	;
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v972 = base.I32_div_s(v968-v969, int32(24))
	if base.Ui32(v89) <= base.Ui32(v972) {
		goto L164
	} else {
		goto L165
	}
L62:
	;
	v316 = v41 + int32(56)
	v320 = m.G0
	v322 = v320 - int32(16)
	m.G0 = v322
	v325 = v41 + int32(12)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	v331 = int32(0)
	goto L63
L63:
	;
	v368 = base.AtomicRmwCmpxchg32(m, v326, int32(284), v331, v331+int32(1))
	v369 = base.B2i32(v368 == v331)
	if v369 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v376 = v326 + int32(160)
	if v369 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L65:
	;
	if int32(0) <= v368 {
		v331 = v368
		goto L63
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	goto L64
L68:
	;
	goto L67
L69:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, v376)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L5
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
	if base.Ui32(v382) <= base.Ui32(v381) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	goto L71
L73:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v44+int32(20), v44+int32(32), int32(8))
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L5
	} else {
		goto L76
	}
L74:
	;
	v392 = v381
	goto L75
L75:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4)))
	v396 = v393 + v392<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 4, 4))) = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = v376
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4))) = v400 + int32(1)
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 20, 4)))
	if v406 == int32(-1) {
		v918 = int32(37)
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	v392 = v391
	goto L75
L77:
	;
	m.G0 = v322 + int32(16)
	if v918 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L78:
	;
	v413 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v405, v406, int32(1), v44, v322+int32(12), int32(0))
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L5
	} else {
		goto L80
	}
L79:
	;
	v873 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 42, 1))))
	if int32(0) <= v873 {
		goto L156
	} else {
		goto L157
	}
L80:
	;
	if v413 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v419 = v413
	v420 = int32(-1)
	goto L84
L82:
	;
	goto L83
L83:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 12, 4)))
	v918 = v867
	goto L77
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 12, 4))) = v419
	switch v420 + int32(1) {
	case 0:
		goto L89
	case 1:
		goto L88
	default:
		v479 = v420
		goto L86
	}
L85:
	;
	goto L83
L86:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 12, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 168, 4)))
	v485 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+int32(54))), 0, 2))))
	if v485 != 0 {
		goto L94
	} else {
		goto L95
	}
L87:
	;
	if v458 == int32(0) {
		v870 = v457
		goto L79
	} else {
		goto L92
	}
L88:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v44, int32(0), v470-int32(1))
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L5
	} else {
		goto L91
	}
L89:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 168, 4)))
	v458 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 64, 2))))
	v459 = int32(8)
	v465 = (v458<<(uint(v459)%32) | int32(base.Ui32(v458)>>(uint(v459)%32))) & int32(65535)
	if base.Ui32(v465) <= base.Ui32(int32(100)) {
		goto L87
	} else {
		goto L90
	}
L90:
	;
	v918 = int32(37)
	goto L77
L91:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 168, 4)))
	v870 = v475
	goto L79
L92:
	;
	v479 = v465
	goto L86
L93:
	;
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4)))
	v793 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v788, v789, v790, int32(0), int32(-1), v41+int32(60))
	mBase = m.M
	v794 = m.ExcPending
	if v794 != 0 {
		goto L5
	} else {
		goto L150
	}
L94:
	;
	v486 = int32(8)
	v492 = (v485<<(uint(v486)%32) | int32(base.Ui32(v485)>>(uint(v486)%32))) & int32(65535)
	if base.Ui32(int32(2)) <= base.Ui32(v492) {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	v775 = v482
	goto L96
L96:
	;
	v779 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 42, 1))))
	if int32(0) <= v779 {
		goto L147
	} else {
		goto L148
	}
L97:
	;
	v495 = int32(27547896)
	v497 = int32(0)
	v498 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v495, int32(0), 4)))))
	if v498 == v497 {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	v541 = int32(1)
	goto L99
L99:
	;
	if v541 != 0 {
		goto L112
	} else {
		goto L113
	}
L100:
	;
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v495, int32(0), 4))), uint32(v532))
	v535 = base.I32_rem_u_s(v532, v492)
	v541 = v535 + int32(1)
	goto L99
L101:
	;
	v501 = int32(1)
	v505 = m.G0
	v506 = int32(16)
	v507 = v505 - v506
	m.G0 = v507
	v510 = F___clock_gettime(m, v501, v507)
	mBase = m.M
	v511 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 8)))
	v512 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 8, 4))))
	m.G0 = v507 + v506
	goto L104
L102:
	;
	goto L103
L103:
	;
	v523 = int32(1)
	v524 = int32(base.Ui32(v498) >> (uint(v523) % 32))
	if v498&v523 != 0 {
		goto L108
	} else {
		goto L109
	}
L104:
	;
	v519 = base.I32_wrap_i64(v512 + v511*int64(1000000000))
	if base.Ui32(v519) <= base.Ui32(int32(1)) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v522 = v501
	goto L107
L106:
	;
	v522 = v519
	goto L107
L107:
	;
	v532 = v522
	goto L100
L108:
	;
	v529 = v524 ^ int32(517762881)
	goto L110
L109:
	;
	v529 = v524
	goto L110
L110:
	;
	v532 = v529
	goto L100
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4))) = v770
	if v770 != 0 {
		goto L93
	} else {
		goto L146
	}
L112:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v556 = v482 + v553 - int32(10)
	v557 = int32(0)
	v558 = v557 - v553
	v559 = v556 & v558
	v560 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 2))))
	v561 = int32(8)
	v571 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 42, 1))))
	if v571 < v557 {
		goto L116
	} else {
		goto L117
	}
L113:
	;
	goto L114
L114:
	;
	v753 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 42, 1))))
	if int32(0) <= v753 {
		goto L143
	} else {
		goto L144
	}
L115:
	;
	v770 = v742
	goto L111
L116:
	;
	v574 = int32(-5)
	goto L118
L117:
	;
	v574 = int32(-6)
	goto L118
L118:
	;
	v576 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559+(v560<<(uint(v561)%32)|int32(base.Ui32(v560)>>(uint(v561)%32)))&int32(65535)+v574)), 0, 1))))
	v578 = v576 & int32(15)
	if base.Ui32(v541) < base.Ui32(v578) {
		v742 = int32(0)
		goto L115
	} else {
		goto L119
	}
L119:
	;
	v582 = v541
	v583 = v482
	v584 = v482
	v586 = int32(0)
	v587 = v578
	goto L120
L120:
	;
	v595 = int32(2)
	v596 = v584 - v595
	v598 = v583 - v595
	v600 = v586 - int32(1)
	v601 = v582 - v587
	v602 = int32(12)
	v604 = (v584 + v553 - v602) & v558
	v607 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583+v553-v602)), 0, 2))))
	v608 = int32(8)
	v618 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 42, 1))))
	if v618 < int32(0) {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	if v600 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L122:
	;
	v621 = int32(-5)
	goto L124
L123:
	;
	v621 = int32(-6)
	goto L124
L124:
	;
	v623 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604+(v607<<(uint(v608)%32)|int32(base.Ui32(v607)>>(uint(v608)%32)))&int32(65535)+v621)), 0, 1))))
	v625 = v623 & int32(15)
	if base.Ui32(v625) <= base.Ui32(v601) {
		v582 = v601
		v583 = v598
		v584 = v596
		v586 = v600
		v587 = v625
		goto L120
	} else {
		goto L125
	}
L125:
	;
	goto L121
L126:
	;
	v770 = int32(0)
	goto L111
L127:
	;
	goto L128
L128:
	;
	v631 = int32(8)
	v637 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598+v553-v631)), 0, 2))))
	v645 = (v596+v553-v631)&v558 + (v637<<(uint(v631)%32)|int32(base.Ui32(v637)>>(uint(v631)%32)))&int32(65535)
	v646 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 42, 1))))
	if int32(0) <= v646 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v657 = v645
	v658 = v582 ^ int32(-1) + v587
	goto L132
L130:
	;
	goto L131
L131:
	;
	v699 = v582 ^ int32(-1) + v587
	v700 = v645
	goto L137
L132:
	;
	v668 = int32(0)
	v669 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657-int32(2))), 0, 2))))
	v670 = int32(8)
	v676 = (v669<<(uint(v670)%32) | int32(base.Ui32(v669)>>(uint(v670)%32))) & int32(65535)
	if base.Ui32(v676) < base.Ui32(int32(116)) {
		v742 = v668
		goto L115
	} else {
		goto L134
	}
L133:
	;
	v742 = v688
	goto L115
L134:
	;
	v679 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+int32(40))), 0, 2))))
	v680 = int32(8)
	if base.Ui32((v679<<(uint(v680)%32)|int32(base.Ui32(v679)>>(uint(v680)%32)))&int32(65535)) < base.Ui32(v676) {
		v742 = v668
		goto L115
	} else {
		goto L135
	}
L135:
	;
	v688 = v482 + v676
	v690 = v658 + int32(1)
	if v690 != 0 {
		v657 = v688
		v658 = v690
		goto L132
	} else {
		goto L136
	}
L136:
	;
	goto L133
L137:
	;
	v710 = int32(0)
	v713 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700-int32(2))), 0, 2))))
	if v713 == v710 {
		v742 = v710
		goto L115
	} else {
		goto L139
	}
L138:
	;
	v742 = v736
	goto L115
L139:
	;
	v716 = int32(8)
	v724 = (v553 - int32(1)) & (v700 + (v713<<(uint(v716)%32)|int32(base.Ui32(v713)>>(uint(v716)%32)))&int32(65535))
	if base.Ui32(v724) < base.Ui32(int32(112)) {
		v742 = v710
		goto L115
	} else {
		goto L140
	}
L140:
	;
	v727 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+int32(40))), 0, 2))))
	v728 = int32(8)
	if base.Ui32((v727<<(uint(v728)%32)|int32(base.Ui32(v727)>>(uint(v728)%32)))&int32(65535)) < base.Ui32(v724) {
		v742 = v710
		goto L115
	} else {
		goto L141
	}
L141:
	;
	v736 = v482 + v724
	v738 = v699 + int32(1)
	if v738 != 0 {
		v699 = v738
		v700 = v736
		goto L137
	} else {
		goto L142
	}
L142:
	;
	goto L138
L143:
	;
	v756 = int32(101)
	goto L145
L144:
	;
	v756 = int32(99)
	goto L145
L145:
	;
	v770 = v482 + v756
	goto L111
L146:
	;
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 12, 4)))
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 168, 4)))
	v775 = v773
	goto L96
L147:
	;
	v782 = int32(101)
	goto L149
L148:
	;
	v782 = int32(99)
	goto L149
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4))) = v775 + v782
	goto L93
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4))) = v793
	v796 = int32(1)
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	v799 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 2, 2))))
	v801 = v799 - v796
	if v801 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v805 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793+v801<<(uint(int32(1))%32))), 4, 2))))
	v809 = v805 & int32(16383)
	goto L153
L152:
	;
	v809 = int32(0)
	goto L153
L153:
	;
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809+v810)), 0, 4)))
	v818 = int32(8)
	v827 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v798, int32(base.Ui32((v812^base.I32_rotr(v812, int32(16)))&int32(-16711936))>>(uint(v818)%32))^base.I32_rotr(v812, v818), int32(1), v44, v322+int32(12), int32(0))
	mBase = m.M
	v828 = m.ExcPending
	if v828 != 0 {
		goto L5
	} else {
		goto L154
	}
L154:
	;
	if v827 != 0 {
		v419 = v827
		v420 = v479 - v796
		goto L84
	} else {
		goto L155
	}
L155:
	;
	goto L85
L156:
	;
	v876 = int32(101)
	goto L158
L157:
	;
	v876 = int32(99)
	goto L158
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4))) = v870 + v876
	v918 = int32(0)
	goto L77
L159:
	;
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v926 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v924, int32(168), 8)))))
	if v926 == l2 {
		goto L58
	} else {
		goto L162
	}
L160:
	;
	goto L161
L161:
	;
	F__ZN5mtr_t6commitEv(m, v44)
	mBase = m.M
	v929 = m.ExcPending
	if v929 != 0 {
		goto L5
	} else {
		goto L163
	}
L162:
	;
	goto L161
L163:
	;
	goto L61
L164:
	;
	v1011 = v218 + v267
	v1015 = base.I64_extend_i32_u(v218)
	v1020 = base.I64_extend_i32_u(v285) + (v1015 + base.I64_extend_i32_u(v267)) - int64(1)
	v1021 = base.I64_extend_i32_u(v1011)
	v1026 = int32(0)
	goto L175
L165:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v977 = F__Znwm(m, v89*int32(24))
	mBase = m.M
	v978 = m.ExcPending
	if v978 != 0 {
		goto L5
	} else {
		goto L166
	}
L166:
	;
	v979 = v974 - v969
	v980 = v977 + v979
	v982 = base.I32_div_s(v979, int32(-24))
	v985 = v980 + v982*int32(24)
	if v979 != 0 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	base.MemoryCopy(m, v985, v969, v979)
	goto L169
L168:
	;
	goto L169
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v977 + v89*int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v980
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v985
	if v969 == int32(0) {
		goto L164
	} else {
		goto L170
	}
L170:
	;
	if v969 == int32(0) {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	goto L164
L172:
	;
	F_dlfree(m, v969)
	mBase = m.M
	goto L171
L173:
	;
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v998 == int32(0) {
		goto L172
	} else {
		goto L174
	}
L174:
	;
	v1002 = F_malloc_usable_size(m, v969)
	mBase = m.M
	v1005 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1002))
	goto L172
L175:
	;
	if base.Ui32(v89) <= base.Ui32(v1026) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v1062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 60, 4)))
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 8, 4)))
	if v1063 != 0 {
		goto L180
	} else {
		goto L181
	}
L178:
	;
	goto L179
L179:
	;
	v1148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	v1149 = base.I64_extend_i32_u(v1148)
	v1151 = v1026 << (uint(int32(3)) % 32)
	v1153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+v1151)), 0, 8)))
	v1156 = base.I64_div_u_s(v1020+v1149*v1153, v1021)
	v1157 = base.I32_div_u_s(v1148, v1011*int32(10))
	if base.Ui32(v1157) < base.Ui32(v218) {
		goto L188
	} else {
		goto L189
	}
L180:
	;
	v1067 = v1063
	goto L183
L181:
	;
	goto L182
L182:
	;
	F__ZN5mtr_tD2Ev(m, v44)
	mBase = m.M
	v1144 = m.ExcPending
	if v1144 != 0 {
		goto L5
	} else {
		goto L187
	}
L183:
	;
	v1102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1062, v1067)
	mBase = m.M
	v1104 = m.ExcPending
	if v1104 != 0 {
		goto L5
	} else {
		goto L185
	}
L184:
	;
	goto L182
L185:
	;
	if v1102 != 0 {
		v1067 = v1102
		goto L183
	} else {
		goto L186
	}
L186:
	;
	goto L184
L187:
	;
	m.G0 = v41 + int32(784)
	return
L188:
	;
	v1159 = v1157
	goto L190
L189:
	;
	v1159 = v218
	goto L190
L190:
	;
	v1161 = v1156 + base.I64_extend_i32_u(v1159)
	v1163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151+v177)), 0, 8)))
	v1166 = base.I64_div_u_s(v1020+v1163*v1149, v1021)
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v1167) < base.Ui32(v1168) {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1234
	v1026 = v1026 + int32(1)
	goto L175
L192:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 16, 8))) = v1166
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 8, 8))) = v1015
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 0, 8))) = v1161
	v1234 = v1167 + int32(24)
	goto L191
L193:
	;
	goto L194
L194:
	;
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1176 = v1167 - v1175
	v1178 = base.I32_div_s(v1176, int32(24))
	v1180 = v1178 + int32(1)
	if base.Ui32(int32(178956971)) <= base.Ui32(v1180) {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v1184 = m.ExcPending
	if v1184 != 0 {
		goto L5
	} else {
		goto L198
	}
L196:
	;
	goto L197
L197:
	;
	v1188 = base.I32_div_s(v1168-v1175, int32(24))
	v1190 = v1188 << (uint(int32(1)) % 32)
	if base.Ui32(v1180) < base.Ui32(v1190) {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	goto L2
L199:
	;
	v1192 = v1190
	goto L201
L200:
	;
	v1192 = v1180
	goto L201
L201:
	;
	if base.Ui32(int32(89478485)) <= base.Ui32(v1188) {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v1195 = int32(178956970)
	goto L204
L203:
	;
	v1195 = v1192
	goto L204
L204:
	;
	if base.Ui32(int32(178956971)) <= base.Ui32(v1195) {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v1199 = m.ExcPending
	if v1199 != 0 {
		goto L5
	} else {
		goto L208
	}
L206:
	;
	goto L207
L207:
	;
	v1201 = v1195 * int32(24)
	v1202 = F__Znwm(m, v1201)
	mBase = m.M
	v1203 = m.ExcPending
	if v1203 != 0 {
		goto L5
	} else {
		goto L209
	}
L208:
	;
	goto L2
L209:
	;
	v1204 = v1202 + v1176
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1204)), 16, 8))) = v1166
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1204)), 8, 8))) = v1015
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1204)), 0, 8))) = v1161
	v1209 = base.I32_div_s(v1176, int32(-24))
	v1212 = v1204 + v1209*int32(24)
	if v1176 != 0 {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	base.MemoryCopy(m, v1212, v1175, v1176)
	goto L212
L211:
	;
	goto L212
L212:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v1202 + v1201
	v1217 = v1204 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1212
	if v1175 == int32(0) {
		v1234 = v1217
		goto L191
	} else {
		goto L213
	}
L213:
	;
	if v1175 == int32(0) {
		goto L215
	} else {
		goto L216
	}
L214:
	;
	v1234 = v1217
	goto L191
L215:
	;
	F_dlfree(m, v1175)
	mBase = m.M
	goto L214
L216:
	;
	v1225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1225 == int32(0) {
		goto L215
	} else {
		goto L217
	}
L217:
	;
	v1229 = F_malloc_usable_size(m, v1175)
	mBase = m.M
	v1232 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1229))
	goto L215
L218:
	;
	v1558 = v1520
	v1562 = v259
	v1570 = v267
	goto L249
L219:
	;
	v1295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4)))
	v1299 = int32(base.Ui32(v1295)>>(uint(int32(20))%32)) & int32(1023)
	v1300 = v1272 + v1261
	v1303 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 42, 1))))
	if int32(0) <= v1303 {
		goto L227
	} else {
		goto L228
	}
L220:
	;
	v1289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4)))
	v1520 = int32(0)
	v1525 = int32(base.Ui32(v1289)>>(uint(int32(20))%32)) & int32(1023)
	v1550 = v285
	goto L218
L221:
	;
	if v1246 == int32(0) {
		goto L220
	} else {
		goto L224
	}
L222:
	;
	v1272 = v1253
	v1273 = int32(116)
	goto L223
L223:
	;
	if base.Ui32(v1272) < base.Ui32(v1273) {
		goto L220
	} else {
		goto L225
	}
L224:
	;
	v1272 = (v1259 - int32(1)) & (v1253 + v1243)
	v1273 = int32(112)
	goto L223
L225:
	;
	v1277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1261+int32(40))), 0, 2))))
	v1278 = int32(8)
	if base.Ui32(v1272) <= base.Ui32((v1277<<(uint(v1278)%32)|int32(base.Ui32(v1277)>>(uint(v1278)%32)))&int32(65535)) {
		goto L219
	} else {
		goto L226
	}
L226:
	;
	goto L220
L227:
	;
	v1306 = int32(116)
	goto L229
L228:
	;
	v1306 = int32(112)
	goto L229
L229:
	;
	if v1300 == v1255+v1306 {
		v1520 = v1300
		v1525 = v1299
		v1550 = v285
		goto L218
	} else {
		goto L230
	}
L230:
	;
	v1309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 56, 4)))
	v1313 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v1300, l1, v1309, v1299, int32(-1), v41+int32(60))
	mBase = m.M
	v1314 = m.ExcPending
	if v1314 != 0 {
		goto L5
	} else {
		goto L231
	}
L231:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 56, 4))) = v1313
	v1316 = int32(1)
	if v89 == int32(0) {
		v1520 = v1300
		v1525 = v1299
		v1550 = v1316
		goto L218
	} else {
		goto L232
	}
L232:
	;
	v1320 = v1313 + int32(6)
	v1321 = int32(0)
	if v89 == int32(1) {
		v1390 = v1321
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v1425 = v1390 | int32(1)
	if v230 != 0 {
		goto L240
	} else {
		goto L241
	}
L234:
	;
	if base.B2i32(base.Ui32(v1320) < base.Ui32(v239))&base.B2i32(base.Ui32(v177) < base.Ui32(v1313+v236)) != 0 {
		v1390 = v1321
		goto L233
	} else {
		goto L235
	}
L235:
	;
	v1331 = v177
	v1332 = v1320
	v1333 = v232
	goto L236
L236:
	;
	v1366 = int32(0)
	base.Simd_p_fx180(m, v1331, v1332, 0xbfffbfffbfffbfff, 0xbfffbfffbfffbfff, 0x1, 0x1)
	v1384 = v1333 - int32(2)
	if v1384 != 0 {
		v1331 = v1331 + int32(16)
		v1332 = v1332 + int32(4)
		v1333 = v1384
		goto L236
	} else {
		goto L238
	}
L237:
	;
	if v232 == v89 {
		v1520 = v1300
		v1525 = v1299
		v1550 = v1316
		goto L218
	} else {
		goto L239
	}
L238:
	;
	goto L237
L239:
	;
	v1390 = v232
	goto L233
L240:
	;
	v1428 = v177 + v1390<<(uint(int32(3))%32)
	v1429 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1428)), 0, 8)))
	v1433 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1320+v1390<<(uint(int32(1))%32))), 0, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1428)), 0, 8))) = v1429 + base.I64_extend_i32_u(base.B2i32(int32(-16385) < v1433))
	v1439 = v1425
	goto L242
L241:
	;
	v1439 = v1390
	goto L242
L242:
	;
	if v1425 == v89 {
		v1520 = v1300
		v1525 = v1299
		v1550 = v1316
		goto L218
	} else {
		goto L243
	}
L243:
	;
	v1454 = v177 + v1439<<(uint(int32(3))%32)
	v1455 = v1313 + v1439<<(uint(int32(1))%32) + int32(8)
	v1456 = v89 - v1439
	goto L244
L244:
	;
	v1489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1454)), 0, 8)))
	v1490 = int32(2)
	v1492 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1455-v1490)), 0, 2))))
	v1493 = int32(-16385)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1454)), 0, 8))) = v1489 + base.I64_extend_i32_u(base.B2i32(v1493 < v1492))
	v1499 = v1454 + int32(8)
	v1500 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1499)), 0, 8)))
	v1501 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1455)), 0, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1499)), 0, 8))) = v1500 + base.I64_extend_i32_u(base.B2i32(v1493 < v1501))
	v1512 = v1456 - v1490
	if v1512 != 0 {
		v1454 = v1454 + int32(16)
		v1455 = v1455 + int32(4)
		v1456 = v1512
		goto L244
	} else {
		goto L246
	}
L245:
	;
	v1520 = v1300
	v1525 = v1299
	v1550 = v1316
	goto L218
L246:
	;
	goto L245
L247:
	;
	F__ZN5mtr_t6commitEv(m, v44)
	mBase = m.M
	v2472 = m.ExcPending
	if v2472 != 0 {
		goto L5
	} else {
		goto L341
	}
L248:
	;
	if (v2460^v87)&int32(1023) != 0 {
		goto L247
	} else {
		goto L339
	}
L249:
	;
	v1591 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 42, 1))))
	if int32(0) <= v1591 {
		goto L253
	} else {
		goto L254
	}
L250:
	;
	v2459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4)))
	v2460 = v2459
	goto L248
L251:
	;
	goto L250
L252:
	;
	v1859 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v1637, l1, v1562, v1525, int32(-1), v41+int32(60))
	mBase = m.M
	v1860 = m.ExcPending
	if v1860 != 0 {
		goto L5
	} else {
		goto L287
	}
L253:
	;
	v1594 = int32(116)
	goto L255
L254:
	;
	v1594 = int32(112)
	goto L255
L255:
	;
	v1595 = v1255 + v1594
	if v1595 != v1558 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	v1599 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558-int32(2))), 0, 2))))
	v1600 = int32(8)
	v1606 = (v1599<<(uint(v1600)%32) | int32(base.Ui32(v1599)>>(uint(v1600)%32))) & int32(65535)
	v1608 = int32(0)
	v1610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1612 = (v1608 - v1610) & v1558
	v1613 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1612)), 42, 1))))
	if v1613 < v1608 {
		goto L260
	} else {
		goto L261
	}
L257:
	;
	v1829 = v1570
	goto L258
L258:
	;
	v1848 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v1848&int32(64) == int32(0) {
		goto L251
	} else {
		goto L286
	}
L259:
	;
	v1643 = int32(0)
	v1644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 56, 4)))
	v1645 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1644)), 5, 1))))
	if v1645&int32(64) == v1643 {
		v1777 = v1643
		goto L267
	} else {
		goto L268
	}
L260:
	;
	if v1599 == int32(0) {
		goto L259
	} else {
		goto L263
	}
L261:
	;
	v1623 = v1606
	v1624 = int32(116)
	goto L262
L262:
	;
	if base.Ui32(v1623) < base.Ui32(v1624) {
		goto L259
	} else {
		goto L264
	}
L263:
	;
	v1623 = (v1610 - int32(1)) & (v1606 + v1558)
	v1624 = int32(112)
	goto L262
L264:
	;
	v1628 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1612+int32(40))), 0, 2))))
	v1629 = int32(8)
	if base.Ui32((v1628<<(uint(v1629)%32)|int32(base.Ui32(v1628)>>(uint(v1629)%32)))&int32(65535)) < base.Ui32(v1623) {
		goto L259
	} else {
		goto L265
	}
L265:
	;
	v1637 = v1623 + v1612
	if v1637 != v1595 {
		goto L252
	} else {
		goto L266
	}
L266:
	;
	goto L259
L267:
	;
	v1829 = v1777 + v1570
	goto L258
L268:
	;
	v1650 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1644)), 2, 2))))
	if v1650 == int32(0) {
		v1777 = v1643
		goto L267
	} else {
		goto L269
	}
L269:
	;
	v1653 = int32(1)
	v1656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1656)), 36, 4)))
	v1659 = v1657 & int32(30)
	if v1659 != 0 {
		goto L270
	} else {
		goto L271
	}
L270:
	;
	v1667 = int32(512)<<(uint(int32(base.Ui32(v1659)>>(uint(v1653)%32)))%32) - int32(38)
	goto L272
L271:
	;
	v1667 = v1610 - int32(54)
	goto L272
L272:
	;
	v1668 = int32(1)
	v1678 = v1644 + v1650<<(uint(v1668)%32) + int32(4)
	v1679 = v1650 - v1653
	v1681 = v1643
	goto L273
L273:
	;
	v1713 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1678)), 0, 2))))
	if v1713&int32(49152) == int32(16384) {
		goto L275
	} else {
		goto L276
	}
L274:
	;
	v1777 = v1764
	goto L267
L275:
	;
	if v1679 != 0 {
		goto L279
	} else {
		goto L280
	}
L276:
	;
	v1764 = v1681
	goto L277
L277:
	;
	v1768 = v1679 - int32(1)
	if v1768 != int32(-1) {
		v1678 = v1678 - int32(2)
		v1679 = v1768
		v1681 = v1764
		goto L273
	} else {
		goto L285
	}
L278:
	;
	v1749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1744+v1726-int32(20)+v1558)), 16, 4)))
	v1755 = int32(8)
	v1761 = base.I32_div_u_s(v1667-v1668+(int32(base.Ui32((v1749^base.I32_rotr(v1749, int32(16)))&int32(-16711936))>>(uint(v1755)%32))^base.I32_rotr(v1749, v1755)), v1667)
	v1764 = v1761 + v1681
	goto L277
L279:
	;
	v1722 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1644+v1679<<(uint(int32(1))%32))), 4, 2))))
	v1726 = v1722 & int32(16383)
	goto L281
L280:
	;
	v1726 = int32(0)
	goto L281
L281:
	;
	v1733 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1644+v1679<<(uint(int32(1))%32)+int32(6))), 0, 2))))
	v1735 = v1733 & int32(49152)
	if v1735 == int32(32768) {
		v1744 = int32(-1)
		goto L282
	} else {
		goto L283
	}
L282:
	;
	goto L278
L283:
	;
	if v1735 == int32(49152) {
		v1744 = int32(-2)
		goto L282
	} else {
		goto L284
	}
L284:
	;
	v1744 = v1733&int32(16383) - v1726
	goto L282
L285:
	;
	goto L274
L286:
	;
	v1853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
	v2460 = int32(base.Ui32(v1853) >> (uint(int32(10)) % 32))
	goto L248
L287:
	;
	v1861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 56, 4)))
	v1866 = F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm(m, v1558, v1637, v1861, v1859, l1, base.B2i32(v183 != int32(0)), v41+int32(8))
	mBase = m.M
	v1867 = m.ExcPending
	if v1867 != 0 {
		goto L5
	} else {
		goto L288
	}
L288:
	;
	v1868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	if base.Ui32(v1868) < base.Ui32(v89) {
		goto L291
	} else {
		goto L292
	}
L289:
	;
	v2288 = int32(0)
	v2289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 56, 4)))
	v2290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2289)), 5, 1))))
	if v2290&int32(64) == v2288 {
		v2425 = v2288
		v2430 = v2289
		goto L319
	} else {
		goto L320
	}
L290:
	;
	v2057 = v1859 + int32(6)
	v2058 = int32(0)
	if base.Ui32(v89) < base.Ui32(int32(2)) {
		v2127 = v2058
		goto L305
	} else {
		goto L306
	}
L291:
	;
	v1870 = v89 - v1868
	if base.Ui32(int32(2)) <= base.Ui32(v1870) {
		goto L294
	} else {
		goto L295
	}
L292:
	;
	goto L293
L293:
	;
	if v89 == int32(0) {
		goto L289
	} else {
		goto L304
	}
L294:
	;
	v1877 = v1870 & int32(1022)
	v1882 = v141 + v1868<<(uint(int32(3))%32)
	v1883 = v1877
	goto L297
L295:
	;
	v1933 = v1868
	goto L296
L296:
	;
	v1973 = v141 + v1933<<(uint(int32(3))%32)
	v1974 = v89 - v1933
	goto L301
L297:
	;
	v1917 = int32(0)
	base.Simd_p_fx101(m, v1882, 0x1, 0x1)
	v1926 = v1883 - int32(2)
	if v1926 != 0 {
		v1882 = v1882 + int32(16)
		v1883 = v1926
		goto L297
	} else {
		goto L299
	}
L298:
	;
	if v1870 == v1877 {
		goto L290
	} else {
		goto L300
	}
L299:
	;
	goto L298
L300:
	;
	v1933 = v1868 + v1877
	goto L296
L301:
	;
	v2008 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1973)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1973)), 0, 8))) = v2008 + int64(1)
	v2015 = v1974 - int32(1)
	if v2015 != 0 {
		v1973 = v1973 + int32(8)
		v1974 = v2015
		goto L301
	} else {
		goto L303
	}
L302:
	;
	goto L290
L303:
	;
	goto L302
L304:
	;
	goto L290
L305:
	;
	v2162 = v2127 | int32(1)
	if v230 != 0 {
		goto L312
	} else {
		goto L313
	}
L306:
	;
	if base.B2i32(base.Ui32(v2057) < base.Ui32(v239))&base.B2i32(base.Ui32(v177) < base.Ui32(v1859+v236)) != 0 {
		v2127 = v2058
		goto L305
	} else {
		goto L307
	}
L307:
	;
	v2068 = v177
	v2069 = v2057
	v2070 = v232
	goto L308
L308:
	;
	v2103 = int32(0)
	base.Simd_p_fx180(m, v2068, v2069, 0xbfffbfffbfffbfff, 0xbfffbfffbfffbfff, 0x1, 0x1)
	v2121 = v2070 - int32(2)
	if v2121 != 0 {
		v2068 = v2068 + int32(16)
		v2069 = v2069 + int32(4)
		v2070 = v2121
		goto L308
	} else {
		goto L310
	}
L309:
	;
	if v232 == v89 {
		goto L289
	} else {
		goto L311
	}
L310:
	;
	goto L309
L311:
	;
	v2127 = v232
	goto L305
L312:
	;
	v2165 = v177 + v2127<<(uint(int32(3))%32)
	v2166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2165)), 0, 8)))
	v2170 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057+v2127<<(uint(int32(1))%32))), 0, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2165)), 0, 8))) = v2166 + base.I64_extend_i32_u(base.B2i32(int32(-16385) < v2170))
	v2176 = v2162
	goto L314
L313:
	;
	v2176 = v2127
	goto L314
L314:
	;
	if v2162 == v89 {
		goto L289
	} else {
		goto L315
	}
L315:
	;
	v2191 = v177 + v2176<<(uint(int32(3))%32)
	v2192 = v1859 + v2176<<(uint(int32(1))%32) + int32(8)
	v2193 = v89 - v2176
	goto L316
L316:
	;
	v2226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2191)), 0, 8)))
	v2227 = int32(2)
	v2229 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2192-v2227)), 0, 2))))
	v2230 = int32(-16385)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2191)), 0, 8))) = v2226 + base.I64_extend_i32_u(base.B2i32(v2230 < v2229))
	v2236 = v2191 + int32(8)
	v2237 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2236)), 0, 8)))
	v2238 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2192)), 0, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2236)), 0, 8))) = v2237 + base.I64_extend_i32_u(base.B2i32(v2230 < v2238))
	v2249 = v2193 - v2227
	if v2249 != 0 {
		v2191 = v2191 + int32(16)
		v2192 = v2192 + int32(4)
		v2193 = v2249
		goto L316
	} else {
		goto L318
	}
L317:
	;
	goto L289
L318:
	;
	goto L317
L319:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 56, 4))) = v1859
	v1558 = v1637
	v1562 = v2430
	v1570 = v2425 + v1570
	goto L249
L320:
	;
	v2295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v2296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2295)), 36, 4)))
	v2298 = v2296 & int32(30)
	if v2298 != 0 {
		goto L322
	} else {
		goto L323
	}
L321:
	;
	v2310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2289)), 2, 2))))
	if v2310 == int32(0) {
		v2425 = v2288
		v2430 = v2289
		goto L319
	} else {
		goto L325
	}
L322:
	;
	v2309 = int32(512)<<(uint(int32(base.Ui32(v2298)>>(uint(int32(1))%32)))%32) - int32(38)
	goto L321
L323:
	;
	goto L324
L324:
	;
	v2306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v2309 = v2306 - int32(54)
	goto L321
L325:
	;
	v2313 = int32(1)
	v2325 = v2289 + v2310<<(uint(v2313)%32) + int32(4)
	v2326 = v2310 - v2313
	v2328 = v2288
	goto L326
L326:
	;
	v2360 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2325)), 0, 2))))
	if v2360&int32(49152) == int32(16384) {
		goto L328
	} else {
		goto L329
	}
L327:
	;
	v2418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 56, 4)))
	v2425 = v2411
	v2430 = v2418
	goto L319
L328:
	;
	if v2326 != 0 {
		goto L332
	} else {
		goto L333
	}
L329:
	;
	v2411 = v2328
	goto L330
L330:
	;
	v2415 = v2326 - int32(1)
	if v2415 != int32(-1) {
		v2325 = v2325 - int32(2)
		v2326 = v2415
		v2328 = v2411
		goto L326
	} else {
		goto L338
	}
L331:
	;
	v2396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2391+v2373-int32(20)+v1558)), 16, 4)))
	v2402 = int32(8)
	v2408 = base.I32_div_u_s(v2309-v2313+(int32(base.Ui32((v2396^base.I32_rotr(v2396, int32(16)))&int32(-16711936))>>(uint(v2402)%32))^base.I32_rotr(v2396, v2402)), v2309)
	v2411 = v2408 + v2328
	goto L330
L332:
	;
	v2369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2289+v2326<<(uint(int32(1))%32))), 4, 2))))
	v2373 = v2369 & int32(16383)
	goto L334
L333:
	;
	v2373 = int32(0)
	goto L334
L334:
	;
	v2380 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2289+v2326<<(uint(int32(1))%32)+int32(6))), 0, 2))))
	v2382 = v2380 & int32(49152)
	if v2382 == int32(32768) {
		v2391 = int32(-1)
		goto L335
	} else {
		goto L336
	}
L335:
	;
	goto L331
L336:
	;
	if v2382 == int32(49152) {
		v2391 = int32(-2)
		goto L335
	} else {
		goto L337
	}
L337:
	;
	v2391 = v2380&int32(16383) - v2373
	goto L335
L338:
	;
	goto L327
L339:
	;
	v2464 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 8, 8)))
	if v2464 == int64(-1) {
		goto L247
	} else {
		goto L340
	}
L340:
	;
	v2467 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 8))) = v2467 + int64(1)
	goto L247
L341:
	;
	v259 = v1562
	v267 = v1829
	v278 = v278 + int32(1)
	v285 = v1550
	goto L56
L342:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v2517
	v2519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v2517 == int32(0) {
		goto L346
	} else {
		goto L347
	}
L343:
	;
	goto L344
L344:
	;
	F__ZN5mtr_tD2Ev(m, v44)
	mBase = m.M
	v2533 = m.ExcPending
	if v2533 != 0 {
		goto L349
	} else {
		goto L350
	}
L345:
	;
	goto L344
L346:
	;
	F_dlfree(m, v2517)
	mBase = m.M
	goto L345
L347:
	;
	v2523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v2523 == int32(0) {
		goto L346
	} else {
		goto L348
	}
L348:
	;
	v2527 = F_malloc_usable_size(m, v2517)
	mBase = m.M
	v2530 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v2527))
	goto L346
L349:
	;
	return
L350:
	;
	{
		m.ExcTag = uint32(v2513)
		m.ExcVals[0] = uint64(v2514)
		m.ExcPending = 1
	}
	goto L349
}
func F__ZL42deprecated_explicit_defaults_for_timestampP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v8 == int32(0) {
		m.G0 = v6 + int32(16)
		return int32(0)
	} else {
		v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
		if v11 != int64(0) {
			m.G0 = v6 + int32(16)
			return int32(0)
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2724, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(8819744)
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1287), v16, v6)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				m.G0 = v6 + int32(16)
				return int32(0)
			}
		}
	}
}
func F__ZL42fts_query_match_phrase_add_word_for_parserP23st_mysql_ftparser_paramPKciP30st_mysql_ftparser_boolean_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = int32(1)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(8))), 0, 4)))
	if v22 == v27 {
		v127 = v20
		m.G0 = v18 + int32(16)
		return v127
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
		v31 = F__Z18fts_get_token_sizePK15charset_info_stPKcm(m, v30, l1, l2)
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return int32(0)
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
			if l2 != 0 {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(8))), 0, 4)))
				if base.Ui32(v38) <= base.Ui32(v35) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8870170), int32(8704731), int32(1754))
					mBase = m.M
					v140 = m.ExcPending
					if v140 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 104, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 112, 4)))
					v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, v42)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(24))), 0, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(36))), 0, 4)))
						v56 = l2 * v45
						v60 = v56&int32(-8) + int32(8)
						v61 = v55 + v60
						if base.Ui32(v52) < base.Ui32(v61) {
							v66 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v29, v56+int32(1))
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								if v66 == int32(0) {
									v84 = int32(0)
								} else {
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(36))), 0, 4)))
									v74 = v66
									v75 = v72 + v60
									v76 = v72
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(36))), 0, 4))) = v75
									v84 = v74 + v76
								}
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 104, 4)))
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 36, 4)))
								v87 = m.T0[v86].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v42, l1, l2, v84, v56)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									v90 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v84)), 0, 1))) = uint8(v90)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v31
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v87
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v84
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
									v98 = F_FT_WORD_cmp_2(m, v95, v40+v35*v41, v18+int32(4))
									mBase = m.M
									v99 = m.ExcPending
									if v99 != 0 {
										return int32(0)
									} else {
										if v98 != 0 {
											v127 = v20
											m.G0 = v18 + int32(16)
											return v127
										} else {
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
											v102 = v100 + int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v102
											v106 = v102
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(8))), 0, 4)))
											if base.Ui32(v114) < base.Ui32(v106) {
												F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8870090), int32(8704731), int32(1771))
												mBase = m.M
												v145 = m.ExcPending
												if v145 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v114 != v106 {
													v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
													v127 = v117
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(1)
													v127 = v20
												}
												m.G0 = v18 + int32(16)
												return v127
											}
										}
									}
								}
							}
						} else {
							v74 = v49
							v75 = v61
							v76 = v55
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(36))), 0, 4))) = v75
							v84 = v74 + v76
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 104, 4)))
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 36, 4)))
							v87 = m.T0[v86].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v42, l1, l2, v84, v56)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								return int32(0)
							} else {
								v90 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v84)), 0, 1))) = uint8(v90)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v31
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v87
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v84
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
								v98 = F_FT_WORD_cmp_2(m, v95, v40+v35*v41, v18+int32(4))
								mBase = m.M
								v99 = m.ExcPending
								if v99 != 0 {
									return int32(0)
								} else {
									if v98 != 0 {
										v127 = v20
										m.G0 = v18 + int32(16)
										return v127
									} else {
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
										v102 = v100 + int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v102
										v106 = v102
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(8))), 0, 4)))
										if base.Ui32(v114) < base.Ui32(v106) {
											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8870090), int32(8704731), int32(1771))
											mBase = m.M
											v145 = m.ExcPending
											if v145 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v114 != v106 {
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
												v127 = v117
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(1)
												v127 = v20
											}
											m.G0 = v18 + int32(16)
											return v127
										}
									}
								}
							}
						}
					}
				}
			} else {
				v106 = v35
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(8))), 0, 4)))
				if base.Ui32(v114) < base.Ui32(v106) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8870090), int32(8704731), int32(1771))
					mBase = m.M
					v145 = m.ExcPending
					if v145 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v114 != v106 {
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
						v127 = v117
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(1)
						v127 = v20
					}
					m.G0 = v18 + int32(16)
					return v127
				}
			}
		}
	}
}
func F__ZL48build_notnull_conds_for_inner_nest_of_outer_joinP4JOINP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if v44 != 0 {
		goto L13
	} else {
		goto L14
	}
L2:
	;
	v14 = v9
	v15 = v8
	v16 = int64(0)
	goto L3
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
	if v18 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v24 == int64(0) {
		goto L1
	} else {
		goto L9
	}
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 148, 4)))
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 440, 8)))
	v24 = v22 | v16
	goto L7
L6:
	;
	v24 = v16
	goto L7
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v26 != 0 {
		v14 = v26
		v15 = v25
		v16 = v24
		goto L3
	} else {
		goto L8
	}
L8:
	;
	goto L4
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v30 = F__ZL35build_notnull_conds_for_range_scansP4JOINP4Itemy(m, l0, v29, v24)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return
L11:
	;
	if v30 == int32(0) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459044, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v35
	goto L1
L13:
	;
	v47 = v44
	v48 = v43
	goto L16
L14:
	;
	goto L15
L15:
	;
	return
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 4)))
	if v51 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L15
L18:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	if v67 != 0 {
		v47 = v67
		v48 = v66
		goto L16
	} else {
		goto L26
	}
L19:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 600, 4)))
	if v54 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	F__ZL48build_notnull_conds_for_inner_nest_of_outer_joinP4JOINP10TABLE_LIST(m, l0, v47)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L10
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 148, 4)))
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 440, 8)))
	v59 = F__ZL35build_notnull_conds_for_range_scansP4JOINP4Itemy(m, l0, v51, v58)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L10
	} else {
		goto L24
	}
L23:
	;
	goto L18
L24:
	;
	if v59 == int32(0) {
		goto L18
	} else {
		goto L25
	}
L25:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459044, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 4))) = v64
	goto L18
L26:
	;
	goto L17
}
