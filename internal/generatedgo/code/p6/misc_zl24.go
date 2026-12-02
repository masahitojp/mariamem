package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL24check_new_mode_var_valueP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int64
	_ = v28
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	v9 = m.G0
	v11 = v9 - int32(176)
	m.G0 = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18631512, 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	v19 = v15
	v21 = v14
	v22 = int32(4)
	v23 = int32(0)
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v11 + int32(176)
	return int32(0)
L4:
	;
	v28 = int64(1) << (uint(base.I64_extend_i32_u(v23)) % 64)
	if v28&v16 != int64(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
	v39 = int32(16)
	v42 = m.G0
	v44 = v42 - v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v11 + v39
	goto L11
L7:
	;
	v97 = v21
	goto L8
L8:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v22)), 0, 4)))
	if v103 != 0 {
		v19 = v103
		v21 = v97
		v22 = v22 + int32(4)
		v23 = v23 + int32(1)
		goto L4
	} else {
		goto L25
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v11 + int32(32)
	F_my_error(m, int32(4200), int32(2048), v11)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L23
	} else {
		goto L24
	}
L10:
	;
	v79 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v79)
	goto L9
L11:
	;
	v48 = v11 + int32(162)
	v49 = v11 + int32(32)
	v51 = int32(8801636)
	goto L12
L12:
	;
	if v49 == v48 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v74 = v55
	goto L10
L14:
	;
	v74 = v48
	goto L10
L15:
	;
	goto L16
L16:
	;
	v55 = v49
	v57 = v51
	goto L18
L17:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v69 + int32(4)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v73 != 0 {
		v49 = v55
		v51 = v73
		goto L12
	} else {
		goto L22
	}
L18:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v60)
	if v60 == int32(0) {
		goto L17
	} else {
		goto L20
	}
L19:
	;
	v74 = v48
	goto L10
L20:
	;
	v64 = int32(1)
	v67 = v55 + v64
	if v67 != v48 {
		v55 = v67
		v57 = v57 + v64
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	goto L13
L23:
	;
	return int32(0)
L24:
	;
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v90 & (v28 ^ int64(-1))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18631512, 0, 4)))
	v97 = v96
	goto L8
L25:
	;
	goto L5
}
func F__ZL24dict_stats_analyze_indexP5trx_tP12dict_index_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v132 int32
	_ = v132
	var v134 int64
	_ = v134
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int64
	_ = v172
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v202 int64
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int64
	_ = v331
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v486 int32
	_ = v486
	var v520 int32
	_ = v520
	var v521 int64
	_ = v521
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v535 int64
	_ = v535
	var v540 int32
	_ = v540
	var v541 int64
	_ = v541
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v566 int32
	_ = v566
	var v601 int32
	_ = v601
	var v604 int64
	_ = v604
	var v639 int32
	_ = v639
	var v644 int32
	_ = v644
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v687 int32
	_ = v687
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v773 int32
	_ = v773
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v793 int64
	_ = v793
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v807 int64
	_ = v807
	var v826 int32
	_ = v826
	var v860 int64
	_ = v860
	var v862 int32
	_ = v862
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v905 int32
	_ = v905
	var v909 int32
	_ = v909
	var v947 int32
	_ = v947
	var v954 int32
	_ = v954
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1037 int32
	_ = v1037
	var v1070 int32
	_ = v1070
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1123 int32
	_ = v1123
	var v1129 int64
	_ = v1129
	var v1139 int32
	_ = v1139
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1184 int32
	_ = v1184
	var v1186 int64
	_ = v1186
	var v1188 int32
	_ = v1188
	var v1192 int64
	_ = v1192
	var v1194 int32
	_ = v1194
	var v1196 int32
	_ = v1196
	var v1198 int64
	_ = v1198
	var v1200 int32
	_ = v1200
	var v1202, v1202__h uint64
	_, _ = v1202, v1202__h
	var v1220 int32
	_ = v1220
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1238 int32
	_ = v1238
	var v1239 int32
	_ = v1239
	var v1245 int32
	_ = v1245
	var v1249 int32
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1262 int32
	_ = v1262
	var v1263 int32
	_ = v1263
	var v1267 int32
	_ = v1267
	var v1268 int32
	_ = v1268
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1283 int32
	_ = v1283
	var v1285 int32
	_ = v1285
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1305 int32
	_ = v1305
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1325 int32
	_ = v1325
	var v1329 int32
	_ = v1329
	var v1331 int32
	_ = v1331
	var v1332 int32
	_ = v1332
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1349 int32
	_ = v1349
	var v1350 int32
	_ = v1350
	var v1358 int32
	_ = v1358
	var v1361 int32
	_ = v1361
	var v1366 int32
	_ = v1366
	var v1368 int32
	_ = v1368
	var v1373 int32
	_ = v1373
	var v1379 int64
	_ = v1379
	var v1380 int64
	_ = v1380
	var v1381 int64
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1399 int64
	_ = v1399
	var v1410 int64
	_ = v1410
	var v1427 int64
	_ = v1427
	var v1428 int64
	_ = v1428
	var v1430 int64
	_ = v1430
	var v1432 int64
	_ = v1432
	var v1433 int64
	_ = v1433
	var v1439 int32
	_ = v1439
	var v1445 int32
	_ = v1445
	var v1448 int32
	_ = v1448
	var v1451 int32
	_ = v1451
	var v1453 int32
	_ = v1453
	var v1454 int32
	_ = v1454
	var v1457 int32
	_ = v1457
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1466 int32
	_ = v1466
	var v1467 int64
	_ = v1467
	var v1468 int64
	_ = v1468
	var v1475 int32
	_ = v1475
	var v1478 int32
	_ = v1478
	var v1479 int32
	_ = v1479
	var v1480 int32
	_ = v1480
	var v1485 int32
	_ = v1485
	var v1488 int32
	_ = v1488
	var v1491 int32
	_ = v1491
	var v1492 int32
	_ = v1492
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1502 int64
	_ = v1502
	var v1518 int64
	_ = v1518
	var v1544 int32
	_ = v1544
	var v1546 int32
	_ = v1546
	var v1549 int32
	_ = v1549
	var v1567 int32
	_ = v1567
	var v1573 int32
	_ = v1573
	var v1603 int32
	_ = v1603
	var v1609 int32
	_ = v1609
	var v1610 int32
	_ = v1610
	var v1611 int32
	_ = v1611
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1620 int32
	_ = v1620
	var v1623 int32
	_ = v1623
	var v1624 int32
	_ = v1624
	var v1628 int32
	_ = v1628
	var v1629 int32
	_ = v1629
	var v1635 int32
	_ = v1635
	var v1639 int32
	_ = v1639
	var v1640 int32
	_ = v1640
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1655 int32
	_ = v1655
	var v1656 int32
	_ = v1656
	var v1671 int32
	_ = v1671
	var v1673 int32
	_ = v1673
	var v1674 int32
	_ = v1674
	var v1677 int32
	_ = v1677
	var v1680 int32
	_ = v1680
	var v1711 int32
	_ = v1711
	var v1712, v1712__h uint64
	_, _ = v1712, v1712__h
	var v1715 int32
	_ = v1715
	var v1725 int32
	_ = v1725
	var v1729 int32
	_ = v1729
	var v1733 int32
	_ = v1733
	var v1734 int32
	_ = v1734
	var v1744 int32
	_ = v1744
	var v1747 int32
	_ = v1747
	var v1750 int32
	_ = v1750
	var v1752 int32
	_ = v1752
	var v1756 int32
	_ = v1756
	var v1757 int32
	_ = v1757
	var v1760 int32
	_ = v1760
	var v1761 int32
	_ = v1761
	var v1766 int32
	_ = v1766
	var v1768 int32
	_ = v1768
	var v1769 int32
	_ = v1769
	var v1770 int32
	_ = v1770
	var v1778 int32
	_ = v1778
	var v1780 int32
	_ = v1780
	var v1781 int32
	_ = v1781
	var v1784 int32
	_ = v1784
	var v1787 int32
	_ = v1787
	var v1788 int32
	_ = v1788
	var v1791 int32
	_ = v1791
	var v1792 int32
	_ = v1792
	var v1797 int32
	_ = v1797
	var v1799 int32
	_ = v1799
	var v1800 int32
	_ = v1800
	var v1801 int32
	_ = v1801
	var v1809 int32
	_ = v1809
	var v1811 int32
	_ = v1811
	var v1813 int32
	_ = v1813
	var v1815 int32
	_ = v1815
	var v1816 int32
	_ = v1816
	var v1817 int32
	_ = v1817
	var v1820 int32
	_ = v1820
	var v1821 int32
	_ = v1821
	var v1822 int32
	_ = v1822
	var v1823 int32
	_ = v1823
	var v1824 int32
	_ = v1824
	var v1825 int32
	_ = v1825
	var v1826 int32
	_ = v1826
	var v1828 int32
	_ = v1828
	var v1832 int32
	_ = v1832
	var v1836 int32
	_ = v1836
	var v1838 int32
	_ = v1838
	var v1839 int64
	_ = v1839
	var v1841 int32
	_ = v1841
	var v1842 int32
	_ = v1842
	var v1856 int32
	_ = v1856
	var v1859 int32
	_ = v1859
	var v1863 int32
	_ = v1863
	var v1880 int32
	_ = v1880
	var v1883 int32
	_ = v1883
	var v1887 int32
	_ = v1887
	var v1889 int32
	_ = v1889
	var v1896 int32
	_ = v1896
	var v1904 int64
	_ = v1904
	var v1910 int32
	_ = v1910
	var v1911 int32
	_ = v1911
	var v1921 int32
	_ = v1921
	var v1935 int64
	_ = v1935
	var v1955 int32
	_ = v1955
	var v1957 int32
	_ = v1957
	var v1958 int32
	_ = v1958
	var v1959 int32
	_ = v1959
	var v1965 int32
	_ = v1965
	var v1966 int32
	_ = v1966
	var v1973 int32
	_ = v1973
	var v1974 int64
	_ = v1974
	var v1983 int64
	_ = v1983
	var v1989 int32
	_ = v1989
	var v1990 int32
	_ = v1990
	var v1997 int32
	_ = v1997
	var v2002 int32
	_ = v2002
	var v2004 int32
	_ = v2004
	var v2008 int32
	_ = v2008
	var v2009 int32
	_ = v2009
	var v2011 int32
	_ = v2011
	var v2054 int32
	_ = v2054
	var v2101 int32
	_ = v2101
	var v2144 int32
	_ = v2144
	var v2145 int64
	_ = v2145
	var v2148 int64
	_ = v2148
	var v2153 int64
	_ = v2153
	var v2154 int64
	_ = v2154
	var v2157 int32
	_ = v2157
	var v2158 int32
	_ = v2158
	var v2161 int32
	_ = v2161
	var v2162 int32
	_ = v2162
	var v2169 int32
	_ = v2169
	var v2204 int32
	_ = v2204
	var v2206 int32
	_ = v2206
	var v2212 int32
	_ = v2212
	var v2300 int32
	_ = v2300
	var v2303 int32
	_ = v2303
	var v2345 int32
	_ = v2345
	var v2346 int64
	_ = v2346
	var v2354 int32
	_ = v2354
	var v2393 int32
	_ = v2393
	var v2398 int32
	_ = v2398
	var v2401 int32
	_ = v2401
	var v2407 int32
	_ = v2407
	var v2409 int32
	_ = v2409
	var v2417 int32
	_ = v2417
	var v2418 int32
	_ = v2418
	var v2420 int32
	_ = v2420
	var v2424 int32
	_ = v2424
	var v2425 int32
	_ = v2425
	var v2431 int32
	_ = v2431
	var v2433 int32
	_ = v2433
	var v2434 int32
	_ = v2434
	var v2471 int32
	_ = v2471
	var v2477 int64
	_ = v2477
	var v2478 int32
	_ = v2478
	var v2483 int32
	_ = v2483
	var v2486 int64
	_ = v2486
	var v2489 int64
	_ = v2489
	var v2492 int32
	_ = v2492
	var v2493 int32
	_ = v2493
	var v2497 int32
	_ = v2497
	var v2499 int32
	_ = v2499
	var v2501 int32
	_ = v2501
	var v2502 int64
	_ = v2502
	var v2503 int64
	_ = v2503
	var v2506 int64
	_ = v2506
	var v2508 int64
	_ = v2508
	var v2511 int64
	_ = v2511
	var v2513 int32
	_ = v2513
	var v2517 int64
	_ = v2517
	var v2519 int32
	_ = v2519
	var v2520 int32
	_ = v2520
	var v2521 int64
	_ = v2521
	var v2522 int64
	_ = v2522
	var v2524 int32
	_ = v2524
	var v2528 int64
	_ = v2528
	var v2535 int32
	_ = v2535
	var v2623 int32
	_ = v2623
	var v2662 int32
	_ = v2662
	var v2667 int32
	_ = v2667
	var v2670 int32
	_ = v2670
	var v2676 int32
	_ = v2676
	var v2678 int32
	_ = v2678
	var v2720 int32
	_ = v2720
	var v2724 int32
	_ = v2724
	var v2727 int64
	_ = v2727
	var v2728 int32
	_ = v2728
	var v2735 int32
	_ = v2735
	var v2746 int32
	_ = v2746
	var v2748 int32
	_ = v2748
	var v2783 int32
	_ = v2783
	var v2785 int32
	_ = v2785
	var v2787 int64
	_ = v2787
	var v2788 int32
	_ = v2788
	var v2793 int32
	_ = v2793
	var v2795 int32
	_ = v2795
	var v2799 int64
	_ = v2799
	var v2801 int32
	_ = v2801
	var v2803 int64
	_ = v2803
	var v2812 int32
	_ = v2812
	var v2814 int64
	_ = v2814
	var v2819 int32
	_ = v2819
	var v2838 int32
	_ = v2838
	var v2867 int32
	_ = v2867
	var v2868 int32
	_ = v2868
	var v2870 int64
	_ = v2870
	var v2873 int32
	_ = v2873
	var v2876 int32
	_ = v2876
	var v2878 int64
	_ = v2878
	var v2921 int32
	_ = v2921
	var v2922 int32
	_ = v2922
	var v2924 int32
	_ = v2924
	var v2926 int32
	_ = v2926
	var v2936 int32
	_ = v2936
	var v2937 int32
	_ = v2937
	var v2938 int32
	_ = v2938
	var v2942 int32
	_ = v2942
	var v2945 int32
	_ = v2945
	var v2949 int32
	_ = v2949
	var v2951 int32
	_ = v2951
	var v2953 int32
	_ = v2953
	var v2967 int32
	_ = v2967
	var v2968 int32
	_ = v2968
	var v3009 int32
	_ = v3009
	var v3010 int64
	_ = v3010
	var v3013 int32
	_ = v3013
	var v3015 int32
	_ = v3015
	var v3019 int32
	_ = v3019
	var v3023 int32
	_ = v3023
	var v3026 int64
	_ = v3026
	var v3070 int32
	_ = v3070
	var v3071 int64
	_ = v3071
	var v3075 int32
	_ = v3075
	var v3119 int32
	_ = v3119
	v5 = int32(0)
	v42 = m.G0
	v44 = v42 - int32(10352)
	m.G0 = v44
	v47 = v44 + int32(8752)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 688, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 160, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))) = v44 + int32(8784)
	v62 = v44 + int32(8916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 176, 4))) = v62
	v65 = v44 + int32(8924)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 168, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 164, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 172, 4))) = v62
	goto L1
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(4294967296)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	goto L4
L2:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L3:
	;
	F__ZN5mtr_tD2Ev(m, v47)
	mBase = m.M
	v3119 = m.ExcPending
	if v3119 != 0 {
		goto L458
	} else {
		goto L460
	}
L4:
	;
	goto L7
L5:
	;
	goto L3
L6:
	;
	v3070 = int32(m.ExcTag)
	v3071 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v44
	F__ZN5mtr_tD2Ev(m, v47)
	mBase = m.M
	v3075 = m.ExcPending
	if v3075 != 0 {
		goto L458
	} else {
		goto L459
	}
L7:
	;
	goto L13
L8:
	;
	goto L5
L9:
	;
	v3009 = int32(m.ExcTag)
	v3010 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v44
	v3013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2968)), 0, 4)))
	if v3013 != 0 {
		goto L451
	} else {
		goto L452
	}
L10:
	;
	F__ZN5mtr_t6commitEv(m, v47)
	mBase = m.M
	v2967 = m.ExcPending
	if v2967 != 0 {
		v2968 = l0
		goto L9
	} else {
		goto L450
	}
L11:
	;
	if v474 != 0 {
		goto L418
	} else {
		goto L419
	}
L12:
	;
	if v219 != 0 {
		goto L150
	} else {
		goto L151
	}
L13:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v79 = int32(base.Ui32(v75)>>(uint(int32(10))%32)) & int32(1023)
	if v79 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v520 = int32(m.ExcTag)
	v521 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v44
	if v486 != 0 {
		goto L140
	} else {
		goto L141
	}
L16:
	;
	v81 = v79 * int32(24)
	v82 = F__Znwm(m, v81)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		v486 = v5
		goto L15
	} else {
		goto L19
	}
L17:
	;
	v88 = v5
	goto L18
L18:
	;
	v94 = v88
	v97 = v5
	v98 = v5
	goto L20
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v82 + v81
	v88 = v82
	goto L18
L20:
	;
	if base.Ui32(v98) < base.Ui32(v79) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 25, 1))))
	if v213&int32(28) != 0 {
		goto L3
	} else {
		goto L52
	}
L22:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v94) < base.Ui32(v132) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	goto L21
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v204
	v94 = v204
	v97 = v206
	v98 = v98 + int32(1)
	goto L20
L26:
	;
	v134 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 16, 8))) = v134
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 8))) = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 8))) = v134
	v204 = v94 + int32(24)
	v206 = v97
	goto L25
L27:
	;
	goto L28
L28:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v143 = v94 - v142
	v145 = base.I32_div_s(v143, int32(24))
	v147 = v145 + int32(1)
	if base.Ui32(int32(178956971)) <= base.Ui32(v147) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		v486 = v142
		goto L15
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v155 = base.I32_div_s(v132-v142, int32(24))
	v157 = v155 << (uint(int32(1)) % 32)
	if base.Ui32(v147) < base.Ui32(v157) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L2
L33:
	;
	v159 = v157
	goto L35
L34:
	;
	v159 = v147
	goto L35
L35:
	;
	if base.Ui32(int32(89478485)) <= base.Ui32(v155) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v162 = int32(178956970)
	goto L38
L37:
	;
	v162 = v159
	goto L38
L38:
	;
	if base.Ui32(int32(178956971)) <= base.Ui32(v162) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		v486 = v142
		goto L15
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v168 = v162 * int32(24)
	v169 = F__Znwm(m, v168)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		v486 = v142
		goto L15
	} else {
		goto L43
	}
L42:
	;
	goto L2
L43:
	;
	v171 = v169 + v143
	v172 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 8))) = v172
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 8))) = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 8))) = v172
	v179 = base.I32_div_s(v143, int32(-24))
	v182 = v171 + v179*int32(24)
	if v143 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	base.MemoryCopy(m, v182, v142, v143)
	goto L46
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v168 + v169
	v187 = v171 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v182
	if v142 == int32(0) {
		v204 = v187
		v206 = v142
		goto L25
	} else {
		goto L47
	}
L47:
	;
	if v142 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v204 = v187
	v206 = v142
	goto L25
L49:
	;
	F_dlfree(m, v142)
	mBase = m.M
	goto L48
L50:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v195 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v199 = F_malloc_usable_size(m, v142)
	mBase = m.M
	v202 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v199))
	goto L49
L52:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742752, 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 228, 4)))
	goto L53
L53:
	;
	v220 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 688, 4))) = v220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 160, 4))) = v220
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 2))) = uint16(v220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v220
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = v220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 712, 4))) = v220
	v237 = v44 + int32(8916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 176, 4))) = v237
	v240 = v44 + int32(8924)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 168, 4))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 164, 4))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 172, 4))) = v237
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 6, 1))))
	v246 = v244 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 6, 1))) = uint8(v246)
	goto L56
L54:
	;
	v249 = l2 + int32(160)
	v250 = m.G1
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(4))), 0, 4)))
	goto L58
L56:
	;
	goto L54
L57:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4)))
	if base.Ui32(v272) <= base.Ui32(v271) {
		goto L66
	} else {
		goto L67
	}
L58:
	;
	v255 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(292), 4)))))
	if v253 == v255 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 288, 4))) = v257 + int32(65536)
	goto L57
L60:
	;
	goto L61
L61:
	;
	v261 = int32(0)
	v264 = base.AtomicRmwCmpxchg32(m, v249, v261, v261, int32(3))
	if v264 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v249)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		v486 = v97
		goto L15
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 288, 4))) = int32(65536)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(292), 4))), uint32(v253))
	goto L57
L65:
	;
	goto L64
L66:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v44+int32(8772), v44+int32(8784), int32(8))
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		v486 = v97
		goto L15
	} else {
		goto L69
	}
L67:
	;
	v282 = v271
	goto L68
L68:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4)))
	v286 = v283 + v282<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4, 4))) = int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = v249
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v290 + int32(1)
	goto L70
L69:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
	v282 = v281
	goto L68
L70:
	;
	v297 = F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t(m, l2, int32(4), v47, v44+int32(8748))
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	if v297 == int32(0) {
		goto L10
	} else {
		goto L74
	}
L72:
	;
	v2968 = l0
	goto L9
L73:
	;
	goto L71
L74:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 168, 4)))
	v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 64, 2))))
	goto L75
L75:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 28, 4)))
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, v47, v304)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 168, 4)))
	v312 = F__Z21fseg_n_reserved_pagesRK11buf_block_tPKhPjP5mtr_t(m, v297, v307+int32(74), v44+int32(8740), v47)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		v486 = v97
		goto L15
	} else {
		goto L79
	}
L77:
	;
	v2968 = l0
	goto L9
L78:
	;
	goto L76
L79:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 168, 4)))
	v319 = F__Z21fseg_n_reserved_pagesRK11buf_block_tPKhPjP5mtr_t(m, v297, v314+int32(84), v44+int32(8744), v47)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		v486 = v97
		goto L15
	} else {
		goto L80
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v312 + v319
	v323 = int32(1)
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8740, 4)))
	if base.Ui32(v324) <= base.Ui32(v323) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v327 = v323
	goto L83
L82:
	;
	v327 = v324
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v327
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v331 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v329, int32(168), 8)))))
	if v331 == int64(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	goto L92
L85:
	;
	goto L86
L86:
	;
	v335 = int32(0)
	v337 = F__ZN13rw_trx_hash_t4findEP5trx_tyb(m, int32(18670784), v335, v331, v335)
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	if v337 == int32(0) {
		goto L84
	} else {
		goto L90
	}
L88:
	;
	v2968 = l0
	goto L9
L89:
	;
	goto L87
L90:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v343 = v341 - v342
	if v343 == int32(0) {
		goto L10
	} else {
		goto L91
	}
L91:
	;
	base.MemoryFill(m, v342, int32(255), v343)
	goto L10
L92:
	;
	F__ZN5mtr_t6commitEv(m, v47)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L96
L94:
	;
	v2968 = l0
	goto L9
L95:
	;
	goto L93
L96:
	;
	v351 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 688, 4))) = v351
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 160, 4))) = v351
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 2))) = uint16(v351)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v351
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = v351
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 712, 4))) = v351
	v368 = v44 + int32(8916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 176, 4))) = v368
	v371 = v44 + int32(8924)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 168, 4))) = v371
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 164, 4))) = v371
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 172, 4))) = v368
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 6, 1))))
	v377 = v375 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 6, 1))) = uint8(v377)
	goto L99
L97:
	;
	v380 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(292), 4)))))
	if v253 == v380 {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	goto L97
L100:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4)))
	if base.Ui32(v397) <= base.Ui32(v396) {
		goto L108
	} else {
		goto L109
	}
L101:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 288, 4))) = v382 + int32(65536)
	goto L100
L102:
	;
	goto L103
L103:
	;
	v386 = int32(0)
	v389 = base.AtomicRmwCmpxchg32(m, v249, v386, v386, int32(3))
	if v389 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v249)
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		v486 = v97
		goto L15
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 288, 4))) = int32(65536)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(292), 4))), uint32(v253))
	goto L100
L107:
	;
	goto L106
L108:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v44+int32(8772), v44+int32(8784), int32(8))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		v486 = v97
		goto L15
	} else {
		goto L111
	}
L109:
	;
	v407 = v396
	goto L110
L110:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4)))
	v411 = v408 + v407<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4))) = int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4))) = v249
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v415 + int32(1)
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v423 = int32(base.Ui32(v419)>>(uint(int32(10))%32)) & int32(1023)
	if v302 != 0 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
	v407 = v406
	goto L110
L112:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v219 != 0 {
		goto L115
	} else {
		goto L116
	}
L113:
	;
	goto L114
L114:
	;
	v429 = int32(0)
	v431 = v423 << (uint(int32(3)) % 32)
	v433 = base.B2i32(v431 == v429)
	if v433 == v429 {
		goto L119
	} else {
		goto L120
	}
L115:
	;
	v425 = v219
	goto L117
L116:
	;
	v425 = v217
	goto L117
L117:
	;
	if base.Ui32(v423*v425) <= base.Ui32(v424) {
		goto L12
	} else {
		goto L118
	}
L118:
	;
	goto L114
L119:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	base.MemoryFill(m, v436, int32(0), v431)
	goto L121
L120:
	;
	goto L121
L121:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4)))
	if v439 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	if v433 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L123:
	;
	v445 = v429
	goto L124
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 60, 4))) = v47
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 8))) = int64(0)
	v449 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 40, 4))) = v445
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 34, 2))) = uint16(v449)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 1))) = uint8(base.B2i32(l3 != v449))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 56, 4))) = l2
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4))) = v458
	v462 = F__ZN12_GLOBAL__N_115IndexLevelStats13analyze_levelEv(m, v44+int32(32))
	mBase = m.M
	v463 = m.ExcPending
	if v463 != 0 {
		v486 = v439
		goto L15
	} else {
		goto L128
	}
L125:
	;
	base.MemoryFill(m, v439, int32(0), v431)
	goto L127
L126:
	;
	goto L127
L127:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4)))
	v445 = v444
	goto L124
L128:
	;
	goto L129
L129:
	;
	F__ZN5mtr_t6commitEv(m, v47)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	goto L133
L131:
	;
	v2968 = l0
	goto L9
L132:
	;
	goto L130
L133:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v468 = v466 + int32(280)
	v470 = int32(0)
	v474 = base.AtomicRmwCmpxchg32(m, v468, v470, v470, int32(2147483647))
	goto L137
L136:
	;
	goto L11
L137:
	;
	goto L139
L139:
	;
	goto L136
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v486
	if v486 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L141:
	;
	goto L142
L142:
	;
	goto L147
L143:
	;
	goto L142
L144:
	;
	F_dlfree(m, v486)
	mBase = m.M
	goto L143
L145:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v528 == int32(0) {
		goto L144
	} else {
		goto L146
	}
L146:
	;
	v532 = F_malloc_usable_size(m, v486)
	mBase = m.M
	v535 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v532))
	goto L144
L147:
	;
	{
		m.ExcTag = uint32(v520)
		m.ExcVals[0] = uint64(v521)
		m.ExcPending = 1
	}
	goto L149
L149:
	;
	goto L6
L150:
	;
	v540 = v219
	goto L152
L151:
	;
	v540 = v217 * int32(10)
	goto L152
L152:
	;
	v541 = base.I64_extend_i32_u(v540)
	v542 = int32(8)
	v546 = v302<<(uint(v542)%32) | int32(base.Ui32(v302)>>(uint(v542)%32))
	v549 = int32(0)
	base.MemoryFill(m, v44+int32(5664), v549, int32(3072))
	base.MemoryFill(m, v44+int32(5152), v549, int32(512))
	v566 = int32(-5120)
	goto L153
L153:
	;
	v601 = v44 + int32(32) + v566
	v604 = int64(34359738368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601+int32(5364))), 0, 8))) = v604
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601+int32(5360))), 0, 4))) = v601 + int32(5376)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601+int32(5284))), 0, 8))) = v604
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601+int32(5280))), 0, 4))) = v601 + int32(5296)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601+int32(5204))), 0, 8))) = v604
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601+int32(5200))), 0, 4))) = v601 + int32(5216)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601+int32(5124))), 0, 8))) = v604
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601+int32(5120))), 0, 4))) = v601 + int32(5136)
	v639 = v566 + int32(320)
	if v639 != 0 {
		v566 = v639
		goto L153
	} else {
		goto L155
	}
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 8))) = int64(1)
	v644 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = v644
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2, 2))) = uint16(v546)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(base.B2i32(l3 != v644))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v44 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v44 + int32(5152)
	v659 = v44 + int32(9488)
	v661 = v44 + int32(9584)
	v663 = v44 + int32(9568)
	v674 = v546
	v676 = v644
	v687 = v423
	goto L156
L155:
	;
	goto L154
L156:
	;
	goto L159
L158:
	;
	v2720 = int32(1)
	v674 = v1139
	v676 = v2720
	v687 = v687 - v2720
	goto L156
L159:
	;
	v712 = v687 & int32(65535)
	if v712 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L160:
	;
	if v687&int32(65535) == int32(0) {
		goto L394
	} else {
		goto L395
	}
L161:
	;
	v2345 = int32(m.ExcTag)
	v2346 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v44
	v2354 = int32(5120)
	goto L383
L162:
	;
	F__ZN5mtr_t6commitEv(m, v47)
	mBase = m.M
	v2303 = m.ExcPending
	if v2303 != 0 {
		goto L161
	} else {
		goto L382
	}
L163:
	;
	F__ZN5mtr_t6commitEv(m, v47)
	mBase = m.M
	v716 = m.ExcPending
	if v716 != 0 {
		goto L161
	} else {
		goto L164
	}
L164:
	;
	v717 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 688, 4))) = v717
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 160, 4))) = v717
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 2))) = uint16(v717)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v717
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = v717
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 712, 4))) = v717
	v734 = v44 + int32(8916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 176, 4))) = v734
	v737 = v44 + int32(8924)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 168, 4))) = v737
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 164, 4))) = v737
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 172, 4))) = v734
	v741 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 6, 1))))
	v743 = v741 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 6, 1))) = uint8(v743)
	goto L165
L165:
	;
	v746 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(292), 4)))))
	if v253 == v746 {
		goto L167
	} else {
		goto L168
	}
L166:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4)))
	if base.Ui32(v763) <= base.Ui32(v762) {
		goto L174
	} else {
		goto L175
	}
L167:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 288, 4))) = v748 + int32(65536)
	goto L166
L168:
	;
	goto L169
L169:
	;
	v752 = int32(0)
	v755 = base.AtomicRmwCmpxchg32(m, v249, v752, v752, int32(3))
	if v755 != 0 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v249)
	mBase = m.M
	v757 = m.ExcPending
	if v757 != 0 {
		goto L161
	} else {
		goto L173
	}
L171:
	;
	goto L172
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 288, 4))) = int32(65536)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(292), 4))), uint32(v253))
	goto L166
L173:
	;
	goto L172
L174:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v44+int32(8772), v44+int32(8784), int32(8))
	mBase = m.M
	v767 = m.ExcPending
	if v767 != 0 {
		goto L161
	} else {
		goto L177
	}
L175:
	;
	v769 = v762
	goto L176
L176:
	;
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4)))
	v773 = v770 + v769<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 4, 4))) = int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 0, 4))) = v249
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
	v778 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v777 + v778
	v784 = F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t(m, l2, v778, v47, v44+int32(8748))
	mBase = m.M
	v785 = m.ExcPending
	if v785 != 0 {
		goto L161
	} else {
		goto L178
	}
L177:
	;
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
	v769 = v768
	goto L176
L178:
	;
	if v784 == int32(0) {
		goto L162
	} else {
		goto L179
	}
L179:
	;
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 168, 4)))
	v789 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 64, 2))))
	if v302 != v789 {
		goto L162
	} else {
		goto L180
	}
L180:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v793 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v791, int32(168), 8)))))
	if v793 != v331 {
		goto L162
	} else {
		goto L181
	}
L181:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v47, int32(1), v796)
	mBase = m.M
	v798 = m.ExcPending
	if v798 != 0 {
		goto L161
	} else {
		goto L182
	}
L182:
	;
	if v676&int32(1) != 0 {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	v1179 = v712 - int32(1)
	v1182 = v44 + int32(5664) + v1179*int32(48)
	v1184 = v1139 & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 0, 4))) = v1184
	v1186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 8, 8))) = v1186
	v1188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	v1192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1188+v1179<<(uint(int32(3))%32))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 16, 8))) = v1192
	v1194 = base.I32_wrap_i64(v1192)
	if base.Ui32(v425) < base.Ui32(v1194) {
		goto L219
	} else {
		goto L220
	}
L184:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	v807 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801+v712<<(uint(int32(3))%32)-int32(8))), 0, 8)))
	if base.Ui64(v541) <= base.Ui64(v807) {
		v1139 = v674
		goto L183
	} else {
		goto L187
	}
L185:
	;
	goto L186
L186:
	;
	v826 = v674 - v676&base.B2i32(base.Ui32(int32(1)) < base.Ui32(v674&int32(65535)))
	goto L189
L187:
	;
	if v674&int32(65535) == int32(1) {
		v1139 = v674
		goto L183
	} else {
		goto L188
	}
L188:
	;
	goto L186
L189:
	;
	v860 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 8)))
	if base.Ui64(base.I64_extend_i32_u(v425)) < base.Ui64(v860) {
		goto L192
	} else {
		goto L193
	}
L190:
	;
	v1139 = v826 + int32(1)
	goto L183
L191:
	;
	goto L190
L192:
	;
	v862 = int32(65535)
	if v826&v862 != v546&v862 {
		goto L191
	} else {
		goto L195
	}
L193:
	;
	goto L194
L194:
	;
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v47, int32(1), v873)
	mBase = m.M
	v875 = m.ExcPending
	if v875 != 0 {
		goto L161
	} else {
		goto L197
	}
L195:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576957), int32(8702602), int32(2490))
	mBase = m.M
	v871 = m.ExcPending
	if v871 != 0 {
		goto L161
	} else {
		goto L196
	}
L196:
	;
	goto L2
L197:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 8))) = int64(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2, 2))) = uint16(v826)
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v879)), 28, 4)))
	v882 = int32(base.Ui32(v880) >> (uint(int32(10)) % 32))
	v884 = v882 & int32(1023)
	v886 = v884 << (uint(int32(3)) % 32)
	if v886 != 0 {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	base.MemoryFill(m, v887, int32(0), v886)
	goto L200
L199:
	;
	goto L200
L200:
	;
	if v884 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v1112 = F__ZN12_GLOBAL__N_115IndexLevelStats13analyze_levelEv(m, v44)
	mBase = m.M
	v1113 = m.ExcPending
	if v1113 != 0 {
		goto L161
	} else {
		goto L213
	}
L202:
	;
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v894 = v882 & int32(7)
	if v894 != 0 {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v905 = v892 + v884*int32(80) - int32(76)
	v909 = v894
	goto L206
L204:
	;
	v954 = v884
	goto L205
L205:
	;
	if base.Ui32(v884) < base.Ui32(int32(8)) {
		goto L201
	} else {
		goto L209
	}
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 0, 4))) = int32(0)
	v947 = v909 - int32(1)
	if v947 != 0 {
		v905 = v905 - int32(80)
		v909 = v947
		goto L206
	} else {
		goto L208
	}
L207:
	;
	v954 = v884 - v894
	goto L205
L208:
	;
	goto L207
L209:
	;
	v1000 = v892 + v954*int32(80) - int32(636)
	v1002 = v954
	goto L210
L210:
	;
	v1037 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 0, 4))) = v1037
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000+int32(480))), 0, 4))) = v1037
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000+int32(560))), 0, 4))) = v1037
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000+int32(400))), 0, 4))) = v1037
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000+int32(320))), 0, 4))) = v1037
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000+int32(240))), 0, 4))) = v1037
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000+int32(160))), 0, 4))) = v1037
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000+int32(80))), 0, 4))) = v1037
	v1070 = v1002 - int32(8)
	if v1070 != 0 {
		v1000 = v1000 - int32(640)
		v1002 = v1070
		goto L210
	} else {
		goto L212
	}
L211:
	;
	goto L201
L212:
	;
	goto L211
L213:
	;
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v47, int32(1), v1115)
	mBase = m.M
	v1117 = m.ExcPending
	if v1117 != 0 {
		goto L161
	} else {
		goto L214
	}
L214:
	;
	v1118 = int32(1)
	if v826&int32(65535) == v1118 {
		v1139 = v1118
		goto L183
	} else {
		goto L215
	}
L215:
	;
	v1123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	v1129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1123+v712<<(uint(int32(3))%32)-int32(8))), 0, 8)))
	if base.Ui64(v541) <= base.Ui64(v1129) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v1139 = v826
	goto L183
L217:
	;
	v826 = v826 - int32(1)
	goto L189
L219:
	;
	v1196 = v425
	goto L221
L220:
	;
	v1196 = v1194
	goto L221
L221:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 24, 4))) = v1196
	v1198 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 8))) = v1198
	v1200 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 8, 4))) = v1200
	v1202, v1202__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v661, v1200, v1202, v1202__h)
	base.Simd_p_v128_store(m, v661, int32(16), v1202, v1202__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 32, 4))) = v1200
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9552, 8))) = v1198
	base.Simd_p_v128_store(m, v44, int32(9536), v1202, v1202__h)
	base.Simd_p_v128_store(m, v44, int32(9520), v1202, v1202__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9560, 8))) = int64(34359738368)
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v1223 = v1220 + v1179*int32(80)
	v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 4, 4)))
	if v1224 == v1200 {
		goto L158
	} else {
		goto L222
	}
L222:
	;
	goto L223
L223:
	;
	v1229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
	v1230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	v1231 = F__ZL19btr_pcur_open_levelP10btr_pcur_tmP5mtr_tP12dict_index_t(m, v44+int32(9520), v1184, v1229, v1230)
	mBase = m.M
	v1232 = m.ExcPending
	if v1232 != 0 {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	m.ExcPending = 0
	m.G0 = v44
	F__ZSt9terminatev(m)
	mBase = m.M
	v2300 = m.ExcPending
	if v2300 != 0 {
		goto L161
	} else {
		goto L381
	}
L226:
	;
	if v1231 != 0 {
		goto L158
	} else {
		goto L227
	}
L227:
	;
	v1233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9524, 4)))
	v1234 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9568, 4))) = v1234
	v1238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233-int32(2))), 0, 2))))
	v1239 = int32(8)
	v1245 = (v1238<<(uint(v1239)%32) | int32(base.Ui32(v1238)>>(uint(v1239)%32))) & int32(65535)
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1251 = v1233 & (v1234 - v1249)
	v1252 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251)), 42, 1))))
	if v1252 < v1234 {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	if v1238 == int32(0) {
		goto L158
	} else {
		goto L231
	}
L229:
	;
	v1262 = v1245
	v1263 = int32(116)
	goto L230
L230:
	;
	if base.Ui32(v1262) < base.Ui32(v1263) {
		goto L158
	} else {
		goto L232
	}
L231:
	;
	v1262 = (v1249 - int32(1)) & (v1245 + v1233)
	v1263 = int32(112)
	goto L230
L232:
	;
	v1267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251+int32(40))), 0, 2))))
	v1268 = int32(8)
	if base.Ui32((v1267<<(uint(v1268)%32)|int32(base.Ui32(v1267)>>(uint(v1268)%32)))&int32(65535)) < base.Ui32(v1262) {
		goto L158
	} else {
		goto L233
	}
L233:
	;
	v1276 = v1262 + v1251
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9524, 4))) = v1276
	v1278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9532, 4)))
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1278)), 168, 4)))
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1279)), 8, 4)))
	if v1280 != int32(-1) {
		goto L158
	} else {
		goto L234
	}
L234:
	;
	v1283 = int32(65535)
	v1285 = (v1249 + v1283) & v1276
	switch v1285&v1283 - int32(99) {
	case 0, 2:
		goto L158
	default:
		goto L235
	}
L235:
	;
	if v1285&int32(65531) == int32(112) {
		goto L158
	} else {
		goto L236
	}
L236:
	;
	v1294 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1279)), 64, 2))))
	v1295 = int32(8)
	if v1184 != (v1294<<(uint(v1295)%32)|int32(base.Ui32(v1294)>>(uint(v1295)%32)))&int32(65535) {
		goto L158
	} else {
		goto L237
	}
L237:
	;
	v1305 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1279)), 42, 1))))
	v1307 = base.B2i32(int32(0) <= v1305)
	if int32(0) <= v1305 {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	v1308 = int32(101)
	goto L240
L239:
	;
	v1308 = int32(99)
	goto L240
L240:
	;
	v1309 = v1279 + v1308
	v1310 = int32(0)
	v1318 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1309-int32(2))), 0, 2))))
	v1319 = int32(8)
	v1325 = (v1318<<(uint(v1319)%32) | int32(base.Ui32(v1318)>>(uint(v1319)%32))) & int32(65535)
	v1329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1331 = (v1310 - v1329) & v1309
	v1332 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331)), 42, 1))))
	if v1332 < v1310 {
		goto L243
	} else {
		goto L244
	}
L241:
	;
	if v1361 != v1276 {
		goto L158
	} else {
		goto L251
	}
L242:
	;
	goto L241
L243:
	;
	if v1318 == int32(0) {
		v1361 = v1310
		goto L242
	} else {
		goto L246
	}
L244:
	;
	v1342 = v1325
	v1343 = int32(116)
	goto L245
L245:
	;
	if base.Ui32(v1342) < base.Ui32(v1343) {
		v1361 = v1310
		goto L242
	} else {
		goto L247
	}
L246:
	;
	v1342 = (v1329 - int32(1)) & (v1309 + v1325)
	v1343 = int32(112)
	goto L245
L247:
	;
	v1349 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331+int32(40))), 0, 2))))
	v1350 = int32(8)
	if base.Ui32(v1342) <= base.Ui32((v1349<<(uint(v1350)%32)|int32(base.Ui32(v1349)>>(uint(v1350)%32)))&int32(65535)) {
		goto L248
	} else {
		goto L249
	}
L248:
	;
	v1358 = v1342 + v1331
	goto L250
L249:
	;
	v1358 = int32(0)
	goto L250
L250:
	;
	v1361 = v1358
	goto L242
L251:
	;
	if int32(0) <= v1305 {
		goto L252
	} else {
		goto L253
	}
L252:
	;
	v1366 = int32(-6)
	goto L254
L253:
	;
	v1366 = int32(-5)
	goto L254
L254:
	;
	v1368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1276+v1366)), 0, 1))))
	if v1368&int32(16) == int32(0) {
		goto L158
	} else {
		goto L255
	}
L255:
	;
	v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 0, 4)))
	v1379 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1373+v1194<<(uint(int32(3))%32)-int32(8))), 0, 8)))
	v1380 = base.I64_extend_i32_u(v1196)
	v1381 = int64(0)
	v1382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	v1399 = v1381
	v1410 = v1381
	goto L256
L256:
	;
	if base.Ui64(v1380) <= base.Ui64(v1410) {
		goto L158
	} else {
		goto L258
	}
L258:
	;
	v1427 = int64(1)
	v1428 = v1410 + v1427
	v1430 = base.I64_div_u_s(v1192*v1428, v1380)
	v1432 = v1430 - v1427
	v1433 = base.I64_div_u_s(v1410*v1192, v1380)
	if base.Ui64(v1432) < base.Ui64(v1433) {
		goto L259
	} else {
		goto L260
	}
L259:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8452697), int32(8702602), int32(2023))
	mBase = m.M
	v1439 = m.ExcPending
	if v1439 != 0 {
		goto L225
	} else {
		goto L262
	}
L260:
	;
	goto L261
L261:
	;
	if base.Ui64(v1379) < base.Ui64(v1432) {
		goto L263
	} else {
		goto L264
	}
L262:
	;
	goto L2
L263:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8577029), int32(8702602), int32(2024))
	mBase = m.M
	v1445 = m.ExcPending
	if v1445 != 0 {
		goto L225
	} else {
		goto L266
	}
L264:
	;
	goto L265
L265:
	;
	v1448 = base.I32_wrap_i64(v1432 - v1433)
	if base.Ui32(int32(2)) <= base.Ui32(v1448) {
		goto L267
	} else {
		goto L268
	}
L266:
	;
	goto L2
L267:
	;
	v1451 = int32(27547896)
	v1453 = int32(0)
	v1454 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1451, int32(0), 4)))))
	if v1454 == v1453 {
		goto L271
	} else {
		goto L272
	}
L268:
	;
	v1492 = int32(0)
	goto L269
L269:
	;
	v1494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 0, 4)))
	v1495 = int32(3)
	v1502 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1494+v1492<<(uint(v1495)%32)+base.I32_wrap_i64(v1433)<<(uint(v1495)%32))), 0, 8)))
	v1518 = v1399
	goto L281
L270:
	;
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1451, int32(0), 4))), uint32(v1488))
	v1491 = base.I32_rem_u_s(v1488, v1448)
	v1492 = v1491
	goto L269
L271:
	;
	v1457 = int32(1)
	v1461 = m.G0
	v1462 = int32(16)
	v1463 = v1461 - v1462
	m.G0 = v1463
	v1466 = F___clock_gettime(m, v1457, v1463)
	mBase = m.M
	v1467 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1463)), 0, 8)))
	v1468 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1463)), 8, 4))))
	m.G0 = v1463 + v1462
	goto L274
L272:
	;
	goto L273
L273:
	;
	v1479 = int32(1)
	v1480 = int32(base.Ui32(v1454) >> (uint(v1479) % 32))
	if v1454&v1479 != 0 {
		goto L278
	} else {
		goto L279
	}
L274:
	;
	v1475 = base.I32_wrap_i64(v1468 + v1467*int64(1000000000))
	if base.Ui32(v1475) <= base.Ui32(int32(1)) {
		goto L275
	} else {
		goto L276
	}
L275:
	;
	v1478 = v1457
	goto L277
L276:
	;
	v1478 = v1475
	goto L277
L277:
	;
	v1488 = v1478
	goto L270
L278:
	;
	v1485 = v1480 ^ int32(517762881)
	goto L280
L279:
	;
	v1485 = v1480
	goto L280
L280:
	;
	v1488 = v1485
	goto L270
L281:
	;
	v1544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9524, 4)))
	v1546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1549 = v1544 & (v1546 + int32(65535))
	if base.Ui64(v1502) <= base.Ui64(v1518) {
		goto L283
	} else {
		goto L284
	}
L282:
	;
	switch v1549&int32(65535) - int32(99) {
	case 0, 2:
		goto L158
	default:
		goto L307
	}
L283:
	;
	goto L282
L284:
	;
	switch v1549&int32(65535) - int32(99) {
	case 0, 2:
		goto L158
	default:
		goto L285
	}
L285:
	;
	if v1549&int32(65531) == int32(112) {
		goto L158
	} else {
		goto L286
	}
L286:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9568, 4))) = int32(0)
	v1567 = v1544
	v1573 = v1546
	goto L287
L287:
	;
	v1603 = v1573 + int32(65535)
	if v1603&v1567&int32(65531) == int32(112) {
		goto L291
	} else {
		goto L292
	}
L288:
	;
	v1518 = v1518 + int64(1)
	goto L281
L289:
	;
	goto L288
L290:
	;
	v1680 = v1673 & v1674
	switch v1680&int32(65535) - int32(99) {
	case 0, 2:
		v1567 = v1673
		v1573 = v1677
		goto L287
	default:
		goto L305
	}
L291:
	;
	v1609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9532, 4)))
	v1610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 168, 4)))
	v1611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1610)), 12, 4)))
	if v1611 == int32(-1) {
		goto L289
	} else {
		goto L294
	}
L292:
	;
	goto L293
L293:
	;
	v1624 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9568, 4))) = v1624
	v1628 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1567-int32(2))), 0, 2))))
	v1629 = int32(8)
	v1635 = (v1628<<(uint(v1629)%32) | int32(base.Ui32(v1628)>>(uint(v1629)%32))) & int32(65535)
	v1639 = v1567 & (v1624 - v1573)
	v1640 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1639)), 42, 1))))
	if v1640 < v1624 {
		goto L299
	} else {
		goto L300
	}
L294:
	;
	v1617 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, v44+int32(9520), v1229, int32(0))
	mBase = m.M
	v1618 = m.ExcPending
	if v1618 != 0 {
		goto L225
	} else {
		goto L295
	}
L295:
	;
	if v1617 != 0 {
		goto L289
	} else {
		goto L296
	}
L296:
	;
	v1620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9524, 4)))
	v1673 = v1623
	v1674 = v1620 + int32(65535)
	v1677 = v1620
	goto L290
L297:
	;
	v1671 = v1650 + v1639
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9524, 4))) = v1671
	v1673 = v1671
	v1674 = v1603
	v1677 = v1573
	goto L290
L298:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9524, 4))) = int32(0)
	v1518 = v1518 + int64(1)
	goto L281
L299:
	;
	if v1628 == int32(0) {
		goto L298
	} else {
		goto L302
	}
L300:
	;
	v1650 = v1635
	v1651 = int32(116)
	goto L301
L301:
	;
	if base.Ui32(v1650) < base.Ui32(v1651) {
		goto L298
	} else {
		goto L303
	}
L302:
	;
	v1650 = (v1573 - int32(1)) & (v1567 + v1635)
	v1651 = int32(112)
	goto L301
L303:
	;
	v1655 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1639+int32(40))), 0, 2))))
	v1656 = int32(8)
	if base.Ui32(v1650) <= base.Ui32((v1655<<(uint(v1656)%32)|int32(base.Ui32(v1655)>>(uint(v1656)%32)))&int32(65535)) {
		goto L297
	} else {
		goto L304
	}
L304:
	;
	goto L298
L305:
	;
	if v1680&int32(65531) == int32(112) {
		v1567 = v1673
		v1573 = v1677
		goto L287
	} else {
		goto L306
	}
L306:
	;
	goto L289
L307:
	;
	if v1549&int32(65531) == int32(112) {
		goto L158
	} else {
		goto L308
	}
L308:
	;
	if v1518 != v1502 {
		goto L309
	} else {
		goto L310
	}
L309:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8421191), int32(8702602), int32(2063))
	mBase = m.M
	v1711 = m.ExcPending
	if v1711 != 0 {
		goto L225
	} else {
		goto L312
	}
L310:
	;
	goto L311
L311:
	;
	v1712, v1712__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v659, int32(8), v1712, v1712__h)
	v1715 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 24, 4))) = v1715
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9480, 4))) = v1715
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9477, 1))) = uint8(v1382)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9476, 1))) = uint8(v687)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9472, 4))) = v1230
	v1725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1230)), 32, 4)))
	v1729 = v1725&int32(1023) + int32(4)
	v1733 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v1715, v1729<<(uint(int32(2))%32), v1715)
	mBase = m.M
	v1734 = m.ExcPending
	if v1734 != 0 {
		goto L225
	} else {
		goto L313
	}
L312:
	;
	goto L2
L313:
	;
	if v1733 != 0 {
		goto L314
	} else {
		goto L315
	}
L314:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 8, 4))) = v1733
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 4, 4))) = v1733
	goto L316
L315:
	;
	goto L316
L316:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9512, 4))) = v1733
	v1744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1733)), 8, 4)))
	v1747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1744+int32(24))), 0, 4)))
	v1750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1744+int32(36))), 0, 4)))
	v1752 = v1729 << (uint(int32(1)) % 32)
	v1756 = (v1752 + int32(6)) & int32(8184)
	v1757 = v1750 + v1756
	if base.Ui32(v1747) < base.Ui32(v1757) {
		goto L318
	} else {
		goto L319
	}
L317:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9504, 4))) = v1778
	v1780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9512, 4)))
	v1781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1780)), 8, 4)))
	v1784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1781+int32(24))), 0, 4)))
	v1787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1781+int32(36))), 0, 4)))
	v1788 = v1787 + v1756
	if base.Ui32(v1784) < base.Ui32(v1788) {
		goto L324
	} else {
		goto L325
	}
L318:
	;
	v1760 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v1733, v1752)
	mBase = m.M
	v1761 = m.ExcPending
	if v1761 != 0 {
		goto L225
	} else {
		goto L321
	}
L319:
	;
	v1768 = v1744
	v1769 = v1750
	v1770 = v1757
	goto L320
L320:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1768+int32(36))), 0, 4))) = v1770
	v1778 = v1768 + v1769
	goto L317
L321:
	;
	if v1760 == int32(0) {
		v1778 = int32(0)
		goto L317
	} else {
		goto L322
	}
L322:
	;
	v1766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1760+int32(36))), 0, 4)))
	v1768 = v1760
	v1769 = v1766
	v1770 = v1766 + v1756
	goto L320
L323:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9508, 4))) = v1809
	v1811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9504, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1811)), 0, 2))) = uint16(v1729)
	v1813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9508, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1813)), 0, 2))) = uint16(v1729)
	goto L330
L324:
	;
	v1791 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v1780, v1752)
	mBase = m.M
	v1792 = m.ExcPending
	if v1792 != 0 {
		goto L225
	} else {
		goto L327
	}
L325:
	;
	v1799 = v1781
	v1800 = v1787
	v1801 = v1788
	goto L326
L326:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1799+int32(36))), 0, 4))) = v1801
	v1809 = v1799 + v1800
	goto L323
L327:
	;
	if v1791 == int32(0) {
		v1809 = int32(0)
		goto L323
	} else {
		goto L328
	}
L328:
	;
	v1797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1791+int32(36))), 0, 4)))
	v1799 = v1791
	v1800 = v1797
	v1801 = v1797 + v1756
	goto L326
L329:
	;
	F__ZN5mtr_tD2Ev(m, v1841)
	mBase = m.M
	v2144 = m.ExcPending
	if v2144 != 0 {
		goto L225
	} else {
		goto L366
	}
L330:
	;
	v1815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9524, 4)))
	v1816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9472, 4)))
	v1817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9504, 4)))
	v1820 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v1815, v1816, v1817, int32(0), int32(-1), v44+int32(9512))
	mBase = m.M
	v1821 = m.ExcPending
	if v1821 != 0 {
		goto L332
	} else {
		goto L333
	}
L331:
	;
	goto L329
L332:
	;
	m.ExcPending = 0
	m.G0 = v44
	F__ZSt9terminatev(m)
	mBase = m.M
	v2101 = m.ExcPending
	if v2101 != 0 {
		goto L225
	} else {
		goto L365
	}
L333:
	;
	v1822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9472, 4)))
	v1823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 16, 4)))
	v1824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1823)), 28, 4)))
	v1825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1824)), 192, 4)))
	v1826 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1820)), 2, 2))))
	v1828 = v1826 - int32(1)
	if v1828 != 0 {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	v1832 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1820+v1828<<(uint(int32(1))%32))), 4, 2))))
	v1836 = v1832 & int32(16383)
	goto L336
L335:
	;
	v1836 = int32(0)
	goto L336
L336:
	;
	v1838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1836+v1815)), 0, 4)))
	v1839 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1823)), 32, 4))))
	v1841 = v44 + int32(9632)
	v1842 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 688, 4))) = v1842
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 160, 4))) = v1842
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 12, 4))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 20, 4))) = v44 + int32(9664)
	v1856 = v44 + int32(9796)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 176, 4))) = v1856
	v1859 = v44 + int32(9804)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 168, 4))) = v1859
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 164, 4))) = v1859
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 172, 4))) = v1856
	goto L337
L337:
	;
	v1863 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 688, 4))) = v1863
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 160, 4))) = v1863
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 4, 2))) = uint16(v1863)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 0, 4))) = v1863
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 16, 4))) = v1863
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 712, 4))) = v1863
	v1880 = v44 + int32(9796)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 176, 4))) = v1880
	v1883 = v44 + int32(9804)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 168, 4))) = v1883
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 164, 4))) = v1883
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 172, 4))) = v1880
	v1887 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 6, 1))))
	v1889 = v1887 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 6, 1))) = uint8(v1889)
	goto L338
L338:
	;
	v1896 = int32(8)
	v1904 = base.I64_extend_i32_u(int32(base.Ui32((v1838^base.I32_rotr(v1838, int32(16)))&int32(-16711936))>>(uint(v1896)%32))^base.I32_rotr(v1838, v1896)) | v1839<<(uint(int64(32))%64)
	v1910 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v1904, int32(1), int32(0), int32(10), v1841, v44+int32(9628))
	mBase = m.M
	v1911 = m.ExcPending
	if v1911 != 0 {
		goto L332
	} else {
		goto L340
	}
L339:
	;
	F__ZN5mtr_t6commitEv(m, v1841)
	mBase = m.M
	v2054 = m.ExcPending
	if v2054 != 0 {
		goto L332
	} else {
		goto L364
	}
L340:
	;
	if v1910 == int32(0) {
		goto L339
	} else {
		goto L341
	}
L341:
	;
	v1921 = v1910
	v1935 = v1904
	goto L345
L342:
	;
	v2008 = F__ZN12_GLOBAL__N_19PageStats4scanEPKhb(m, v44+int32(9472), v1958, int32(1))
	mBase = m.M
	v2009 = m.ExcPending
	if v2009 != 0 {
		goto L332
	} else {
		goto L362
	}
L343:
	;
	F__ZN5mtr_t6commitEv(m, v1841)
	mBase = m.M
	v2004 = m.ExcPending
	if v2004 != 0 {
		goto L332
	} else {
		goto L361
	}
L344:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8816553), int32(8702602), int32(1927))
	mBase = m.M
	v2002 = m.ExcPending
	if v2002 != 0 {
		goto L332
	} else {
		goto L360
	}
L345:
	;
	v1955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9472, 4)))
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v1921, v1955)
	mBase = m.M
	v1957 = m.ExcPending
	if v1957 != 0 {
		goto L332
	} else {
		goto L347
	}
L346:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822813), int32(8702602), int32(1911))
	mBase = m.M
	v1997 = m.ExcPending
	if v1997 != 0 {
		goto L332
	} else {
		goto L359
	}
L347:
	;
	v1958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1921)), 168, 4)))
	v1959 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1958)), 64, 2))))
	if v1959 == int32(0) {
		goto L342
	} else {
		goto L348
	}
L348:
	;
	v1965 = F__ZN12_GLOBAL__N_19PageStats4scanEPKhb(m, v44+int32(9472), v1958, int32(0))
	mBase = m.M
	v1966 = m.ExcPending
	if v1966 != 0 {
		goto L332
	} else {
		goto L349
	}
L349:
	;
	if v1965 == int32(0) {
		goto L350
	} else {
		goto L351
	}
L350:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824060), int32(8702602), int32(1908))
	mBase = m.M
	v1973 = m.ExcPending
	if v1973 != 0 {
		goto L332
	} else {
		goto L353
	}
L351:
	;
	goto L352
L352:
	;
	v1974 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9488, 8)))
	if base.Ui64(int64(2)) < base.Ui64(v1974) {
		goto L344
	} else {
		goto L354
	}
L353:
	;
	goto L2
L354:
	;
	switch base.I32_wrap_i64(v1974) - int32(1) {
	case 0:
		goto L343
	case 1:
		goto L356
	default:
		goto L355
	}
L355:
	;
	goto L346
L356:
	;
	v1983 = base.I64_extend_i32_u(v1965) | v1935&int64(-4294967296)
	v1989 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v1983, int32(1), int32(0), int32(10), v1841, v44+int32(9628))
	mBase = m.M
	v1990 = m.ExcPending
	if v1990 != 0 {
		goto L332
	} else {
		goto L357
	}
L357:
	;
	if v1989 == int32(0) {
		goto L339
	} else {
		goto L358
	}
L358:
	;
	v1921 = v1989
	v1935 = v1983
	goto L345
L359:
	;
	goto L2
L360:
	;
	goto L2
L361:
	;
	goto L329
L362:
	;
	F__ZN5mtr_t6commitEv(m, v1841)
	mBase = m.M
	v2011 = m.ExcPending
	if v2011 != 0 {
		goto L332
	} else {
		goto L363
	}
L363:
	;
	goto L329
L364:
	;
	goto L331
L365:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L366:
	;
	v2145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9488, 8)))
	if v2145 != int64(0) {
		goto L367
	} else {
		goto L368
	}
L367:
	;
	v2148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 32, 8))) = v2145 + v2148 - int64(1)
	goto L369
L368:
	;
	goto L369
L369:
	;
	v2153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 40, 8)))
	v2154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9496, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 40, 8))) = v2153 + v2154
	v2157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 28, 4)))
	v2158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9480, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 28, 4))) = v2157 + v2158
	v2161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9512, 4)))
	v2162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2161)), 8, 4)))
	if v2162 != 0 {
		goto L370
	} else {
		goto L371
	}
L370:
	;
	v2169 = v2162
	goto L373
L371:
	;
	goto L372
L372:
	;
	v1399 = v1502
	v1410 = v1428
	goto L256
L373:
	;
	v2204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2169)), 16, 4)))
	goto L375
L374:
	;
	goto L372
L375:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v2161, v2169)
	mBase = m.M
	v2206 = m.ExcPending
	if v2206 != 0 {
		goto L377
	} else {
		goto L378
	}
L376:
	;
	if v2204 != 0 {
		v2169 = v2204
		goto L373
	} else {
		goto L380
	}
L377:
	;
	m.ExcPending = 0
	m.G0 = v44
	F__ZSt9terminatev(m)
	mBase = m.M
	v2212 = m.ExcPending
	if v2212 != 0 {
		goto L225
	} else {
		goto L379
	}
L378:
	;
	goto L376
L379:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L380:
	;
	goto L374
L381:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L382:
	;
	goto L160
L383:
	;
	v2393 = v44 + int32(32) + v2354
	v2398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2393-int32(80))), 0, 4)))
	if v2393+int32(-64) != v2398 {
		goto L385
	} else {
		goto L386
	}
L384:
	;
	{
		m.ExcTag = uint32(v2345)
		m.ExcVals[0] = uint64(v2346)
		m.ExcPending = 1
	}
	v2968 = l0
	goto L9
L385:
	;
	goto L388
L386:
	;
	goto L387
L387:
	;
	v2409 = v2354 - int32(80)
	if v2409 != 0 {
		v2354 = v2409
		goto L383
	} else {
		goto L393
	}
L388:
	;
	F_my_free(m, v2398)
	mBase = m.M
	v2401 = m.ExcPending
	if v2401 != 0 {
		goto L390
	} else {
		goto L391
	}
L389:
	;
	goto L387
L390:
	;
	m.ExcPending = 0
	m.G0 = v44
	F__ZSt9terminatev(m)
	mBase = m.M
	v2407 = m.ExcPending
	if v2407 != 0 {
		v2968 = l0
		goto L9
	} else {
		goto L392
	}
L391:
	;
	goto L389
L392:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L393:
	;
	goto L384
L394:
	;
	v2417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v2418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v2417 != v2418 {
		goto L397
	} else {
		goto L398
	}
L395:
	;
	goto L396
L396:
	;
	v2623 = int32(5120)
	goto L407
L397:
	;
	v2420 = v2417 - v2418
	v2424 = base.I32_div_s(v2420, int32(24))
	v2425 = int32(48)
	v2431 = v2424*v2425 + (v44 + int32(5664)) - v2425
	v2433 = v2420 - int32(8)
	v2434 = v2424
	goto L400
L398:
	;
	goto L399
L399:
	;
	goto L396
L400:
	;
	v2471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v2477 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2431+int32(32))), 0, 8)))
	v2478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2431)), 0, 4)))
	if v2478 == int32(1) {
		goto L403
	} else {
		goto L404
	}
L401:
	;
	goto L399
L402:
	;
	v2506 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2431+int32(16))), 0, 8)))
	v2508 = base.I64_div_u_s(v2503*v2506, v2502)
	v2511 = base.I64_div_u_s(v2477*v2508, base.I64_extend_i32_u(v2501))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2471+v2433-int32(16))), 0, 8))) = v2511
	v2513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v2517 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2431+int32(40))), 0, 8)))
	v2519 = int32(24)
	v2520 = v2431 + v2519
	v2521 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2520)), 0, 4))))
	v2522 = base.I64_div_u_s(v2517*v2503, v2521)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513+v2433)), 0, 8))) = v2522
	v2524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v2528 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2520)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2524+v2433-int32(8))), 0, 8))) = v2528
	v2535 = v2434 - int32(1)
	if v2535 != 0 {
		v2431 = v2431 - int32(48)
		v2433 = v2433 - v2519
		v2434 = v2535
		goto L400
	} else {
		goto L406
	}
L403:
	;
	v2483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2431+int32(24))), 0, 4)))
	v2486 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2431+int32(8))), 0, 8)))
	v2501 = v2483
	v2502 = v2486
	v2503 = v2486
	goto L402
L404:
	;
	goto L405
L405:
	;
	v2489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2431+int32(8))), 0, 8)))
	v2492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2431+int32(24))), 0, 4)))
	v2493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v2497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2431+int32(28))), 0, 4)))
	v2499 = base.I32_div_u_s(v2492*v2493, v2497+v2492)
	v2501 = v2492
	v2502 = v2489
	v2503 = base.I64_extend_i32_u(v2499)
	goto L402
L406:
	;
	goto L401
L407:
	;
	v2662 = v44 + int32(32) + v2623
	v2667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2662-int32(80))), 0, 4)))
	if v2662+int32(-64) != v2667 {
		goto L409
	} else {
		goto L410
	}
L408:
	;
	goto L3
L409:
	;
	goto L412
L410:
	;
	goto L411
L411:
	;
	v2678 = v2623 - int32(80)
	if v2678 != 0 {
		v2623 = v2678
		goto L407
	} else {
		goto L417
	}
L412:
	;
	F_my_free(m, v2667)
	mBase = m.M
	v2670 = m.ExcPending
	if v2670 != 0 {
		goto L414
	} else {
		goto L415
	}
L413:
	;
	goto L411
L414:
	;
	m.ExcPending = 0
	m.G0 = v44
	F__ZSt9terminatev(m)
	mBase = m.M
	v2676 = m.ExcPending
	if v2676 != 0 {
		v2968 = v2667
		goto L9
	} else {
		goto L416
	}
L415:
	;
	goto L413
L416:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L417:
	;
	goto L408
L418:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v468)
	mBase = m.M
	v2724 = m.ExcPending
	if v2724 != 0 {
		v2968 = l0
		goto L9
	} else {
		goto L421
	}
L419:
	;
	goto L420
L420:
	;
	if v423 == int32(0) {
		goto L422
	} else {
		goto L423
	}
L421:
	;
	goto L420
L422:
	;
	if v302 != 0 {
		goto L431
	} else {
		goto L432
	}
L423:
	;
	v2727 = base.I64_extend_i32_u(v462)
	v2728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v423 != int32(1) {
		goto L424
	} else {
		goto L425
	}
L424:
	;
	v2735 = int32(base.Ui32(v419)>>(uint(int32(11))%32)) & int32(511)
	v2746 = int32(8)
	v2748 = int32(0)
	goto L427
L425:
	;
	v2838 = int32(0)
	goto L426
L426:
	;
	v2867 = v2838 << (uint(int32(3)) % 32)
	v2868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v2870 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2867+v2868)), 0, 8)))
	v2873 = v2728 + v2838*int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2873)), 8, 8))) = v2727
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2873)), 0, 8))) = v2870
	v2876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4)))
	v2878 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2876+v2867)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2873)), 16, 8))) = v2878
	goto L422
L427:
	;
	v2783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v2785 = int32(8)
	v2787 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2783+v2746-v2785)), 0, 8)))
	v2788 = v2748 + v2728
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2788+v2785)), 0, 8))) = v2727
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2788)), 0, 8))) = v2787
	v2793 = int32(16)
	v2795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4)))
	v2799 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2795+v2746-v2785)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2788+v2793)), 0, 8))) = v2799
	v2801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v2803 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2801+v2746)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2788+int32(32))), 0, 8))) = v2727
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2788+int32(24))), 0, 8))) = v2803
	v2812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4)))
	v2814 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2812+v2746)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2788+int32(40))), 0, 8))) = v2814
	v2819 = v2748 + int32(48)
	if v2735*int32(48) != v2819 {
		v2746 = v2746 + v2793
		v2748 = v2819
		goto L427
	} else {
		goto L429
	}
L428:
	;
	if v419&int32(1024) == int32(0) {
		goto L422
	} else {
		goto L430
	}
L429:
	;
	goto L428
L430:
	;
	v2838 = v2735 << (uint(int32(1)) % 32)
	goto L426
L431:
	;
	v2922 = v462
	goto L433
L432:
	;
	v2921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4)))
	v2922 = v2921
	goto L433
L433:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v2922
	goto L434
L434:
	;
	v2924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v2926 = v2924 + int32(280)
	goto L438
L437:
	;
	goto L3
L438:
	;
	v2936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2926)), 4, 4)))
	v2937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2926)), 0, 4)))
	v2938 = int32(1)
	v2942 = v2937 & int32(2147483647)
	if v2942 != v2938 {
		goto L440
	} else {
		goto L441
	}
L439:
	;
	if v2949 != 0 {
		goto L447
	} else {
		goto L448
	}
L440:
	;
	v2945 = v2937 - v2938
	goto L442
L441:
	;
	v2945 = int32(0)
	goto L442
L442:
	;
	if v2942 != int32(2147483647) {
		goto L443
	} else {
		goto L444
	}
L443:
	;
	v2949 = v2945
	goto L445
L444:
	;
	v2949 = int32(0)
	goto L445
L445:
	;
	v2951 = base.AtomicRmwCmpxchg32(m, v2926, int32(0), v2937, v2949)
	if v2951 != v2937 {
		goto L438
	} else {
		goto L446
	}
L446:
	;
	goto L439
L447:
	;
	goto L437
L448:
	;
	v2953 = int32(0)
	if base.B2i32(v2936 == v2953)&base.B2i32(v2953 <= v2937) != 0 {
		goto L447
	} else {
		goto L449
	}
L449:
	;
	F___wasilibc_futex_wake_wasix(m, v2926, v2942)
	mBase = m.M
	goto L447
L450:
	;
	goto L8
L451:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2968)), 4, 4))) = v3013
	v3015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2968)), 8, 4)))
	if v3013 == int32(0) {
		goto L455
	} else {
		goto L456
	}
L452:
	;
	goto L453
L453:
	;
	{
		m.ExcTag = uint32(v3009)
		m.ExcVals[0] = uint64(v3010)
		m.ExcPending = 1
	}
	goto L6
L454:
	;
	goto L453
L455:
	;
	F_dlfree(m, v3013)
	mBase = m.M
	goto L454
L456:
	;
	v3019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v3019 == int32(0) {
		goto L455
	} else {
		goto L457
	}
L457:
	;
	v3023 = F_malloc_usable_size(m, v3013)
	mBase = m.M
	v3026 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v3023))
	goto L455
L458:
	;
	return
L459:
	;
	{
		m.ExcTag = uint32(v3070)
		m.ExcVals[0] = uint64(v3071)
		m.ExcPending = 1
	}
	goto L458
L460:
	;
	m.G0 = v44 + int32(10352)
	return
}
func F__ZL24do_field_varbinary_pre50PK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	v5 = m.G0
	v7 = v5 - int32(768)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = int64(3289944949502)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v7
	goto L3
L2:
	;
	goto L3
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v17 = l0 + int32(44)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32, int32) int32)(m, v15, v17, v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4)))
	v28 = v23 + v25
	if base.Ui32(v25) < base.Ui32(int32(21)) {
		v72 = v28
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 48, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32, int32, int32, int32) int32)(m, v95, v96, v89-v23, v97)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L4
	} else {
		goto L34
	}
L7:
	;
	if base.Ui32(v72) <= base.Ui32(v23) {
		v89 = v72
		goto L28
	} else {
		goto L29
	}
L8:
	;
	v32 = v28 & int32(-4)
	if base.Ui32(v32) <= base.Ui32(v23) {
		v72 = v28
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if base.Ui32(v28) <= base.Ui32(v32) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v54 = (v23 + int32(3)) & int32(-4)
	if base.Ui32(v32) <= base.Ui32(v54) {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	v48 = v28
	goto L10
L12:
	;
	goto L13
L13:
	;
	v35 = v28
	goto L14
L14:
	;
	v41 = v35 - int32(1)
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if v42 != int32(32) {
		v72 = v35
		goto L7
	} else {
		goto L16
	}
L15:
	;
	v48 = v41
	goto L10
L16:
	;
	if base.Ui32(v32) < base.Ui32(v41) {
		v35 = v41
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v72 = v48
	goto L7
L19:
	;
	goto L20
L20:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48-int32(1))), 0, 1))))
	if v58 != int32(32) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v72 = v48
	goto L7
L22:
	;
	goto L23
L23:
	;
	v63 = v48
	goto L24
L24:
	;
	if base.Ui32(v63) <= base.Ui32(v54) {
		v72 = v63
		goto L7
	} else {
		goto L26
	}
L25:
	;
	v72 = v63
	goto L7
L26:
	;
	v68 = v63 - int32(4)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v69 == int32(538976288) {
		v63 = v68
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	goto L6
L29:
	;
	v78 = v72
	goto L30
L30:
	;
	v84 = v78 - int32(1)
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v85 != int32(32) {
		v89 = v78
		goto L28
	} else {
		goto L32
	}
L31:
	;
	v89 = v84
	goto L28
L32:
	;
	if base.Ui32(v23) < base.Ui32(v84) {
		v78 = v84
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	m.G0 = v7 + int32(768)
	return
}
func F__ZL24foreign_push_index_errorP5trx_tPKcS2_S2_PS2_7fkerr_tmP12dict_index_tP12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v163 int32
	_ = v163
	v11 = m.G0
	v13 = v11 - int32(96)
	m.G0 = v13
	switch l5 - int32(1) {
	case 0:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = l1
		F__Z15ib_foreign_warnP5trx_t7dberr_tPKcS3_z(m, l0, l2, int32(8833212), v13+int32(32))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return
		} else {
			m.G0 = v13 + int32(96)
			return
		}
	case 1:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = l1
		F__Z15ib_foreign_warnP5trx_t7dberr_tPKcS3_z(m, l0, l2, int32(8832898), v13+int32(48))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return
		} else {
			m.G0 = v13 + int32(96)
			return
		}
	case 2:
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+l6<<(uint(int32(2))%32))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4))) = v36
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = l1
		F__Z15ib_foreign_warnP5trx_t7dberr_tPKcS3_z(m, l0, l2, int32(8857146), v13-int32(-64))
		mBase = m.M
		v45 = m.ExcPending
		if v45 != 0 {
			return
		} else {
			m.G0 = v13 + int32(96)
			return
		}
	case 3:
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 40, 4)))
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+l6*int32(12))), 0, 4)))
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
		if v52&int32(8192) == int32(0) {
			v58 = v13 + int32(88)
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 52, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(8))), 0, 4)))
			v67 = v59 + v62&int32(1023)*int32(20)
			v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1, 1))))
			if v72&int32(32) != 0 {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 72, 4)))
				if v75 == int32(0) {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = int64(0)
				} else {
					v80 = F_strlen(m, v75)
					mBase = m.M
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 56, 4)))
					if v81 != v67 {
						v89 = v75
						v90 = v80
						v91 = (v67 - v81) >> (uint(int32(5)) % 32)
						for {
							v94 = int32(1)
							v95 = v89 + v90 + v94
							v96 = F_strlen(m, v95)
							mBase = m.M
							v98 = v91 - v94
							if v98 != 0 {
								v89 = v95
								v90 = v96
								v91 = v98
								continue
							} else {
								break
							}
							break
						}
						v102 = v95
						v103 = v96
					} else {
						v102 = v75
						v103 = v80
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v102
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4))) = v103
				}
			} else {
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 52, 4)))
				v111 = base.I32_div_s(v67-v108, int32(20))
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 68, 4)))
				if v112 == int32(0) {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = int64(0)
				} else {
					v117 = F_strlen(m, v112)
					mBase = m.M
					if v67 != v108 {
						v122 = v112
						v123 = v117
						v124 = v111
						for {
							v127 = int32(1)
							v128 = v122 + v123 + v127
							v129 = F_strlen(m, v128)
							mBase = m.M
							v131 = v124 - v127
							if v131 != 0 {
								v122 = v128
								v123 = v129
								v124 = v131
								continue
							} else {
								break
							}
							break
						}
						v135 = v128
						v136 = v129
					} else {
						v135 = v112
						v136 = v117
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v135
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4))) = v136
				}
			}
			v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 4)))
			v149 = v148
		} else {
			v149 = int32(8875817)
		}
		v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+l6<<(uint(int32(2))%32))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = v149
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v153
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l1
		F__Z15ib_foreign_warnP5trx_t7dberr_tPKcS3_z(m, l0, l2, int32(8861046), v13)
		mBase = m.M
		v163 = m.ExcPending
		if v163 != 0 {
			return
		} else {
			m.G0 = v13 + int32(96)
			return
		}
	default:
		m.G0 = v13 + int32(96)
		return
	}
}
func F__ZL24i_s_fts_index_cache_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int64
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v174 int32
	_ = v174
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
	var v191 int32
	_ = v191
	var v202 int64
	_ = v202
	var v212 int32
	_ = v212
	var v218 int64
	_ = v218
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int64
	_ = v236
	var v241 int64
	_ = v241
	var v244 int32
	_ = v244
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int64
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int64
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int64
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v325 int64
	_ = v325
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v343 int64
	_ = v343
	var v349 int32
	_ = v349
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
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v431 int32
	_ = v431
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v464 int32
	_ = v464
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	v4 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(288)
	m.G0 = v23
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v27 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v523 + int32(288)
	return v522
L2:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v30
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682754), v23)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 280, 4))) = v39
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744424, 0, 8)))
	v47 = F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket(m, v42, v39, v39, l0, v23+int32(280))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return int32(0)
L6:
	;
	v522 = v4
	v523 = v23
	goto L1
L7:
	;
	if v47 == int32(0) {
		v522 = v4
		v523 = v23
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 340, 4)))
	if v51 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 276, 4))) = v23 + int32(16)
	v63 = F___pthread_mutex_lock(m, v52)
	mBase = m.M
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(8))), 0, 4)))
	if v67 == int32(0) {
		v493 = l0
		v495 = v4
		v496 = v23
		v502 = v52
		v503 = v47
		goto L15
	} else {
		goto L16
	}
L10:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
	if v52 != 0 {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 280, 4)))
	v57 = base.AtomicRmwSub32(m, v47, int32(352), int32(1))
	F__Z11mdl_releaseP3THDP10MDL_ticket(m, l0, v54)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L5
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	v522 = v4
	v523 = v23
	goto L1
L15:
	;
	v513 = F___pthread_mutex_unlock(m, v502)
	mBase = m.M
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 280, 4)))
	v517 = base.AtomicRmwSub32(m, v503, int32(352), int32(1))
	F__Z11mdl_releaseP3THDP10MDL_ticket(m, v493, v514)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L5
	} else {
		goto L96
	}
L16:
	;
	v72 = l0
	v75 = v23
	v76 = v64
	v81 = v52
	v82 = v47
	v87 = v4
	v90 = l1 + int32(148)
	goto L17
L17:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 4)))
	v95 = v92 + v93*v87
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 20, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 116, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v106 = int32(0)
	v107 = v104
	goto L20
L18:
	;
	v493 = v72
	v495 = int32(0)
	v496 = v75
	v502 = v81
	v503 = v82
	goto L15
L19:
	;
	if v106 != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	if v110 != v103 {
		v106 = v110
		v107 = v110
		goto L20
	} else {
		goto L22
	}
L21:
	;
	goto L19
L22:
	;
	goto L21
L23:
	;
	v117 = v106
	goto L26
L24:
	;
	goto L25
L25:
	;
	v487 = v87 + int32(1)
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 116, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488+int32(8))), 0, 4)))
	if base.Ui32(v487) < base.Ui32(v491) {
		v76 = v488
		v87 = v487
		goto L17
	} else {
		goto L95
	}
L26:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 104, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 104, 4)))
	if v132 == v135 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L25
L28:
	;
	v155 = v117 + int32(16)
	goto L30
L29:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4)))
	v146 = F_my_convert(m, v75+int32(16), int32(255), v134, v142, v143, v96, v75+int32(284))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L5
	} else {
		goto L31
	}
L30:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 28, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(8))), 0, 4)))
	if v159 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v151 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+(v75+int32(16)))), 0, 1))) = uint8(v151)
	v155 = v75 + int32(276)
	goto L30
L32:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v164 = v156
	v174 = int32(0)
	goto L35
L33:
	;
	goto L34
L34:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	if v117 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L35:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 16, 4)))
	v185 = v182 + v183*v174
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 24, 4)))
	if v186 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L34
L37:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 16, 4)))
	v191 = v187
	v202 = int64(0)
	goto L40
L38:
	;
	v387 = v164
	goto L39
L39:
	;
	v406 = v174 + int32(1)
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387+int32(8))), 0, 4)))
	if base.Ui32(v406) < base.Ui32(v409) {
		v164 = v387
		v174 = v406
		goto L35
	} else {
		goto L76
	}
L40:
	;
	v212 = v191
	v218 = int64(0)
	goto L42
L41:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 28, 4)))
	v387 = v384
	goto L39
L42:
	;
	v231 = v212 + int32(1)
	v232 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))))
	v236 = v218 | base.I64_extend_i32_u(v232&int32(127))
	if int32(0) <= v232 {
		v212 = v231
		v218 = v236 << (uint(int64(7)) % 64)
		goto L42
	} else {
		goto L44
	}
L43:
	;
	v241 = v202 + v236
	v244 = v231
	goto L46
L44:
	;
	goto L43
L45:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 24, 4)))
	v380 = v244 + int32(1)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 16, 4)))
	if base.Ui32(v380-v381) < base.Ui32(v378) {
		v191 = v380
		v202 = v241
		goto L40
	} else {
		goto L75
	}
L46:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))))
	if v262 == int32(0) {
		goto L45
	} else {
		goto L48
	}
L47:
	;
	v493 = v72
	v495 = int32(1)
	v496 = v75
	v502 = v81
	v503 = v82
	goto L15
L48:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 8, 4)))
	if v160 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L47
L50:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	v289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 72, 4)))
	v293 = m.T0[v292].(func(*base.Module, int32, int64, int32) int32)(m, v288, v289, int32(1))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L5
	} else {
		goto L60
	}
L51:
	;
	if v266 == int32(0) {
		goto L50
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	if v266 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 102, 1))))
	v273 = v271 | v272
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))) = uint8(v273)
	goto L50
L55:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 102, 1))))
	v279 = v275 & (v276 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))) = uint8(v279)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v281 = F_strlen(m, v160)
	mBase = m.M
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 48, 4)))
	v286 = m.T0[v285].(func(*base.Module, int32, int32, int32, int32) int32)(m, v265, v160, v281, v283)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L5
	} else {
		goto L58
	}
L58:
	;
	if v286 != 0 {
		goto L49
	} else {
		goto L59
	}
L59:
	;
	goto L50
L60:
	;
	if v293 != 0 {
		goto L49
	} else {
		goto L61
	}
L61:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 8)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 72, 4)))
	v300 = m.T0[v299].(func(*base.Module, int32, int64, int32) int32)(m, v295, v296, int32(1))
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L5
	} else {
		goto L62
	}
L62:
	;
	if v300 != 0 {
		goto L49
	} else {
		goto L63
	}
L63:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4)))
	v303 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 20, 4))))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 72, 4)))
	v307 = m.T0[v306].(func(*base.Module, int32, int64, int32) int32)(m, v302, v303, int32(1))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L5
	} else {
		goto L64
	}
L64:
	;
	if v307 != 0 {
		goto L49
	} else {
		goto L65
	}
L65:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 72, 4)))
	v313 = m.T0[v312].(func(*base.Module, int32, int64, int32) int32)(m, v309, v241, int32(1))
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L5
	} else {
		goto L66
	}
L66:
	;
	if v313 != 0 {
		goto L49
	} else {
		goto L67
	}
L67:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 20, 4)))
	v319 = v244
	v325 = int64(0)
	goto L68
L68:
	;
	v338 = v319 + int32(1)
	v339 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))))
	v343 = v325 | base.I64_extend_i32_u(v339&int32(127))
	if int32(0) <= v339 {
		v319 = v338
		v325 = v343 << (uint(int64(7)) % 64)
		goto L68
	} else {
		goto L70
	}
L69:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 72, 4)))
	v351 = m.T0[v350].(func(*base.Module, int32, int64, int32) int32)(m, v315, v343, int32(1))
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L5
	} else {
		goto L71
	}
L70:
	;
	goto L69
L71:
	;
	if v351 != 0 {
		goto L49
	} else {
		goto L72
	}
L72:
	;
	v353 = F__Z25schema_table_store_recordP3THDP5TABLE(m, v72, v97)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L5
	} else {
		goto L73
	}
L73:
	;
	if v353 == int32(0) {
		v244 = v338
		goto L46
	} else {
		goto L74
	}
L74:
	;
	goto L49
L75:
	;
	goto L41
L76:
	;
	goto L36
L77:
	;
	if v464 != 0 {
		v117 = v464
		goto L26
	} else {
		goto L94
	}
L78:
	;
	v464 = int32(0)
	goto L77
L79:
	;
	goto L80
L80:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 4)))
	if v437 == v438 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v464 = v456
	goto L77
L82:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 4, 4)))
	v442 = v117
	goto L85
L83:
	;
	goto L84
L84:
	;
	v452 = v437
	goto L91
L85:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 12, 4)))
	if v440 == v445 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v456 = v445
	goto L81
L87:
	;
	v464 = int32(0)
	goto L77
L88:
	;
	goto L89
L89:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8, 4)))
	if v442 == v448 {
		v442 = v445
		goto L85
	} else {
		goto L90
	}
L90:
	;
	goto L86
L91:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 4, 4)))
	if v454 != v438 {
		v452 = v454
		goto L91
	} else {
		goto L93
	}
L92:
	;
	v456 = v452
	goto L81
L93:
	;
	goto L92
L94:
	;
	goto L27
L95:
	;
	goto L18
L96:
	;
	v522 = v495
	v523 = v496
	goto L1
}
func F__ZL24innodb_ddl_recovery_doneP10handlerton(m *base.Module, l0 int32) int32 {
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
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v634 int32
	_ = v634
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v680 int64
	_ = v680
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v699 int32
	_ = v699
	var v700 int64
	_ = v700
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v716 int64
	_ = v716
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v747 int32
	_ = v747
	var v751 int32
	_ = v751
	var v754 int64
	_ = v754
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v783 int32
	_ = v783
	var v784 int64
	_ = v784
	var v790 int32
	_ = v790
	var v793 int32
	_ = v793
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v836 int32
	_ = v836
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v853 int32
	_ = v853
	var v858 int32
	_ = v858
	var v859 int64
	_ = v859
	var v864 int32
	_ = v864
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v875 int32
	_ = v875
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v891 int32
	_ = v891
	var v896 int32
	_ = v896
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	v11 = m.G0
	v13 = v11 - int32(864)
	m.G0 = v13
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(864)
	return int32(0)
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742784, 0, 4)))
	if int32(1) < v18 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v22) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742788, 0, 1))))
	if v26 != int32(1) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v804 = m.G0
	v805 = m.G1
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805+int32(372))), 0, 4)))
	goto L225
L6:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619058, 0, 1))))
	if v30&int32(1) != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v33 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 792, 8))) = v33
	v35, v35__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(776), v35, v35__h)
	base.Simd_p_v128_store(m, v13, int32(760), v35, v35__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 808, 8))) = v33
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 800, 8))) = int64(34359738368)
	v45 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 816, 4))) = v45
	base.Simd_p_v128_store(m, v13, int32(824), v35, v35__h)
	base.Simd_p_v128_store(m, v13, int32(840), v35, v35__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 856, 4))) = v45
	goto L8
L8:
	;
	goto L11
L9:
	;
	F__ZN5mtr_tD2Ev(m, v56)
	mBase = m.M
	v793 = m.ExcPending
	if v793 != 0 {
		goto L222
	} else {
		goto L224
	}
L10:
	;
	v783 = int32(m.ExcTag)
	v784 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN5mtr_tD2Ev(m, v773)
	mBase = m.M
	v790 = m.ExcPending
	if v790 != 0 {
		goto L222
	} else {
		goto L223
	}
L11:
	;
	v56 = v13 + int32(40)
	v57 = F__Z10trx_createv(m)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v80 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 688, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 160, 4))) = v80
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 2))) = uint16(v80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v80
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 712, 4))) = v80
	v97 = v13 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 176, 4))) = v97
	v100 = v13 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 168, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 164, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 172, 4))) = v97
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 6, 1))))
	v106 = v104 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 6, 1))) = uint8(v106)
	goto L16
L13:
	;
	v773 = l0
	goto L10
L14:
	;
	v59 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 688, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 160, 4))) = v59
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4))) = v57
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 4))) = v13 + int32(72)
	v73 = v13 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 176, 4))) = v73
	v76 = v13 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 168, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 164, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 172, 4))) = v73
	goto L15
L15:
	;
	goto L12
L16:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 840, 8))) = int64(4294967299)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 804, 8))) = int64(1)
	v114 = int32(1)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739696, 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 92, 4)))
	v119 = F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m, v13+int32(760), v114, v117, v114, v56)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		v773 = v56
		goto L10
	} else {
		goto L17
	}
L17:
	;
	if v119 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	goto L22
L19:
	;
	goto L20
L20:
	;
	F__ZN5mtr_t6commitEv(m, v56)
	mBase = m.M
	v740 = m.ExcPending
	if v740 != 0 {
		v773 = v56
		goto L10
	} else {
		goto L207
	}
L21:
	;
	goto L20
L22:
	;
	goto L25
L24:
	;
	v699 = int32(m.ExcTag)
	v700 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	if v703 != 0 {
		goto L200
	} else {
		goto L201
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 808, 4))) = int32(0)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 764, 4)))
	v140 = v137
	v141 = v136
	goto L28
L27:
	;
	v250 = v243 & v245
	switch v250&int32(65535) - int32(99) {
	case 0, 2:
		goto L21
	default:
		goto L51
	}
L28:
	;
	v149 = v141 + int32(65535)
	if v149&v140&int32(65531) == int32(112) {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	v243 = v234
	v245 = v235 + int32(65535)
	goto L27
L30:
	;
	goto L29
L31:
	;
	v225 = v218 & v220
	switch v225&int32(65535) - int32(99) {
	case 0, 2:
		v140 = v218
		v141 = v219
		goto L28
	default:
		goto L49
	}
L32:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 772, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 168, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 12, 4)))
	if v157 == int32(-1) {
		v234 = v140
		v235 = v141
		goto L30
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v170 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 808, 4))) = v170
	v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140-int32(2))), 0, 2))))
	v175 = int32(8)
	v181 = (v174<<(uint(v175)%32) | int32(base.Ui32(v174)>>(uint(v175)%32))) & int32(65535)
	v185 = v140 & (v170 - v141)
	v186 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 42, 1))))
	if v186 < v170 {
		goto L43
	} else {
		goto L44
	}
L35:
	;
	goto L36
L36:
	;
	v163 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, v13+int32(760), v56, int32(0))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 764, 4)))
	if v163 != 0 {
		v234 = v167
		v235 = v166
		goto L30
	} else {
		goto L40
	}
L38:
	;
	v773 = v56
	goto L10
L39:
	;
	goto L37
L40:
	;
	v218 = v167
	v219 = v166
	v220 = v166 + int32(65535)
	goto L31
L41:
	;
	v216 = v196 + v185
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 764, 4))) = v216
	v218 = v216
	v219 = v141
	v220 = v149
	goto L31
L42:
	;
	v213 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 764, 4))) = v213
	v243 = v213
	v245 = v149
	goto L27
L43:
	;
	if v174 == int32(0) {
		goto L42
	} else {
		goto L46
	}
L44:
	;
	v196 = v181
	v197 = int32(116)
	goto L45
L45:
	;
	if base.Ui32(v196) < base.Ui32(v197) {
		goto L42
	} else {
		goto L47
	}
L46:
	;
	v196 = (v141 - int32(1)) & (v140 + v181)
	v197 = int32(112)
	goto L45
L47:
	;
	v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(40))), 0, 2))))
	v202 = int32(8)
	if base.Ui32(v196) <= base.Ui32((v201<<(uint(v202)%32)|int32(base.Ui32(v201)>>(uint(v202)%32)))&int32(65535)) {
		goto L41
	} else {
		goto L48
	}
L48:
	;
	goto L42
L49:
	;
	if v225&int32(65531) == int32(112) {
		v140 = v218
		v141 = v219
		goto L28
	} else {
		goto L50
	}
L50:
	;
	v234 = v218
	v235 = v219
	goto L30
L51:
	;
	if v250&int32(65531) == int32(112) {
		goto L21
	} else {
		goto L52
	}
L52:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243-int32(6))), 0, 1))))
	if v261&int32(32) != 0 {
		goto L25
	} else {
		goto L53
	}
L53:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243-int32(3))), 0, 1))))
	if v266&int32(1) != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if base.Ui32(v286) < base.Ui32(int32(4)) {
		goto L25
	} else {
		goto L60
	}
L55:
	;
	v271 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243-int32(7))), 0, 1))))
	if v271 < int32(0) {
		goto L25
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v274 = int32(8)
	v276 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243-v274)), 0, 2))))
	v283 = (v276<<(uint(v274)%32) | int32(base.Ui32(v276)>>(uint(v274)%32))) & int32(65535)
	if base.Ui32(int32(16383)) < base.Ui32(v283) {
		goto L25
	} else {
		goto L59
	}
L58:
	;
	v286 = v271
	goto L54
L59:
	;
	v286 = v283
	goto L54
L60:
	;
	v291 = v286 - int32(4)
	v292 = int32(0)
	if v243&int32(3) == v292 {
		goto L65
	} else {
		goto L66
	}
L61:
	;
	if v438 == int32(0) {
		goto L25
	} else {
		goto L95
	}
L62:
	;
	v438 = int32(0)
	goto L61
L63:
	;
	v416 = v408
	v417 = v409
	goto L89
L64:
	;
	if v363 == int32(0) {
		goto L62
	} else {
		goto L80
	}
L65:
	;
	v361 = v243
	v362 = v291
	v363 = base.B2i32(v291 != v292)
	goto L64
L66:
	;
	if v291 == int32(0) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	if v303 == int32(47) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v408 = v243
	v409 = v291
	goto L63
L69:
	;
	goto L70
L70:
	;
	v307 = int32(1)
	v308 = v291 - v307
	v309 = int32(0)
	v310 = base.B2i32(v308 != v309)
	v312 = v243 + v307
	if v312&int32(3) == v309 {
		v361 = v312
		v362 = v308
		v363 = v310
		goto L64
	} else {
		goto L71
	}
L71:
	;
	if v308 == int32(0) {
		v361 = v312
		v362 = v308
		v363 = v310
		goto L64
	} else {
		goto L72
	}
L72:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 1))))
	if v319 == int32(47) {
		v408 = v312
		v409 = v308
		goto L63
	} else {
		goto L73
	}
L73:
	;
	v323 = int32(2)
	v324 = v291 - v323
	v325 = int32(0)
	v326 = base.B2i32(v324 != v325)
	v328 = v243 + v323
	if v328&int32(3) == v325 {
		v361 = v328
		v362 = v324
		v363 = v326
		goto L64
	} else {
		goto L74
	}
L74:
	;
	if v324 == int32(0) {
		v361 = v328
		v362 = v324
		v363 = v326
		goto L64
	} else {
		goto L75
	}
L75:
	;
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))))
	if v335 == int32(47) {
		v408 = v328
		v409 = v324
		goto L63
	} else {
		goto L76
	}
L76:
	;
	v339 = int32(3)
	v340 = v291 - v339
	v341 = int32(0)
	v342 = base.B2i32(v340 != v341)
	v344 = v243 + v339
	if v344&v339 == v341 {
		v361 = v344
		v362 = v340
		v363 = v342
		goto L64
	} else {
		goto L77
	}
L77:
	;
	if v340 == int32(0) {
		v361 = v344
		v362 = v340
		v363 = v342
		goto L64
	} else {
		goto L78
	}
L78:
	;
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	if v351 == int32(47) {
		v408 = v344
		v409 = v340
		goto L63
	} else {
		goto L79
	}
L79:
	;
	v355 = int32(4)
	v358 = v291 - v355
	v361 = v243 + v355
	v362 = v358
	v363 = base.B2i32(v358 != int32(0))
	goto L64
L80:
	;
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 1))))
	if v366 == int32(47) {
		v400 = v361
		v401 = v362
		goto L81
	} else {
		goto L82
	}
L81:
	;
	if v401 == int32(0) {
		goto L62
	} else {
		goto L88
	}
L82:
	;
	if base.Ui32(v362) < base.Ui32(int32(4)) {
		v400 = v361
		v401 = v362
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v379 = v361
	v380 = v362
	goto L84
L84:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 4)))
	v384 = v383 ^ int32(791621423)
	v387 = int32(-2139062144)
	if (int32(16843008)-v384|v384)&v387 != v387 {
		v408 = v379
		v409 = v380
		goto L63
	} else {
		goto L86
	}
L85:
	;
	v400 = v392
	v401 = v394
	goto L81
L86:
	;
	v391 = int32(4)
	v392 = v379 + v391
	v394 = v380 - v391
	if base.Ui32(int32(3)) < base.Ui32(v394) {
		v379 = v392
		v380 = v394
		goto L84
	} else {
		goto L87
	}
L87:
	;
	goto L85
L88:
	;
	v408 = v400
	v409 = v401
	goto L63
L89:
	;
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 1))))
	if int32(47) == v419 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L62
L91:
	;
	v438 = v416
	goto L61
L92:
	;
	goto L93
L93:
	;
	v421 = int32(1)
	v424 = v417 - v421
	if v424 != 0 {
		v416 = v416 + v421
		v417 = v424
		goto L89
	} else {
		goto L94
	}
L94:
	;
	goto L90
L95:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 1, 4)))
	if v441 != int32(1819374371) {
		goto L25
	} else {
		goto L96
	}
L96:
	;
	goto L97
L97:
	;
	F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, v13+int32(760))
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 804, 4))) = int32(8)
	goto L101
L99:
	;
	v773 = v56
	goto L10
L100:
	;
	goto L98
L101:
	;
	F__ZN5mtr_t6commitEv(m, v56)
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 840, 4))) = int32(1)
	goto L105
L103:
	;
	v773 = v56
	goto L10
L104:
	;
	goto L102
L105:
	;
	F__Z21trx_start_for_ddl_lowP5trx_t(m, v57)
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 8))) = int64(0)
	goto L109
L107:
	;
	v773 = v56
	goto L10
L108:
	;
	goto L106
L109:
	;
	v462 = int32(0)
	v466 = base.AtomicRmwCmpxchg32(m, int32(18739648), v462, v462, int32(2147483647))
	goto L113
L110:
	;
	if v466 != 0 {
		goto L116
	} else {
		goto L117
	}
L112:
	;
	goto L110
L113:
	;
	goto L115
L115:
	;
	goto L112
L116:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L24
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v473 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1439, 1))) = uint8(v473)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v286
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v476
	v478 = int32(31)
	v482 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, v13+int32(20), v478)
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L24
	} else {
		goto L122
	}
L119:
	;
	goto L118
L120:
	;
	v583 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1439, 1))) = uint8(v583)
	goto L168
L121:
	;
	v569 = F__ZN5trx_t8rollbackEPKy(m, v57, int32(0))
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L24
	} else {
		goto L165
	}
L122:
	;
	if v482 == int32(0) {
		v566 = v478
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v488 = base.AtomicRmwAdd32(m, v482, int32(352), int32(1))
	v489 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1439, 1))) = uint8(v489)
	goto L124
L124:
	;
	v491 = int32(18739648)
	goto L128
L125:
	;
	v529 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v482, v57, int32(3), int32(0))
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L24
	} else {
		goto L141
	}
L127:
	;
	goto L125
L128:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v503 = int32(1)
	v507 = v502 & int32(2147483647)
	if v507 != v503 {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	if v514 != 0 {
		goto L137
	} else {
		goto L138
	}
L130:
	;
	v510 = v502 - v503
	goto L132
L131:
	;
	v510 = int32(0)
	goto L132
L132:
	;
	if v507 != int32(2147483647) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v514 = v510
	goto L135
L134:
	;
	v514 = int32(0)
	goto L135
L135:
	;
	v516 = base.AtomicRmwCmpxchg32(m, v491, int32(0), v502, v514)
	if v516 != v502 {
		goto L128
	} else {
		goto L136
	}
L136:
	;
	goto L129
L137:
	;
	goto L127
L138:
	;
	v518 = int32(0)
	if base.B2i32(v501 == v518)&base.B2i32(v518 <= v502) != 0 {
		goto L137
	} else {
		goto L139
	}
L139:
	;
	F___wasilibc_futex_wake_wasix(m, v491, v507)
	mBase = m.M
	goto L137
L140:
	;
	goto L150
L141:
	;
	if v529 != 0 {
		v541 = v529
		goto L140
	} else {
		goto L142
	}
L142:
	;
	v531 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 37, 2))))
	if v531&int32(384) != 0 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	F__Z25fts_optimize_remove_tableP12dict_table_t(m, v482)
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L24
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	v539 = F__Z15lock_sys_tablesP5trx_t(m, v57)
	mBase = m.M
	v540 = m.ExcPending
	if v540 != 0 {
		goto L24
	} else {
		goto L149
	}
L146:
	;
	v536 = F__Z15fts_lock_tablesP5trx_tRK12dict_table_t(m, v57, v482)
	mBase = m.M
	v537 = m.ExcPending
	if v537 != 0 {
		goto L24
	} else {
		goto L147
	}
L147:
	;
	if v536 != 0 {
		v541 = v536
		goto L140
	} else {
		goto L148
	}
L148:
	;
	goto L145
L149:
	;
	v541 = v539
	goto L140
L150:
	;
	v544 = int32(0)
	v548 = base.AtomicRmwCmpxchg32(m, int32(18739648), v544, v544, int32(2147483647))
	goto L154
L151:
	;
	if v548 != 0 {
		goto L157
	} else {
		goto L158
	}
L153:
	;
	goto L151
L154:
	;
	goto L156
L156:
	;
	goto L153
L157:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L24
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	v555 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1439, 1))) = uint8(v555)
	v559 = base.AtomicRmwSub32(m, v482, int32(352), v555)
	if v541 != 0 {
		v566 = v541
		goto L121
	} else {
		goto L161
	}
L160:
	;
	goto L159
L161:
	;
	v560 = F__ZN5trx_t10drop_tableERK12dict_table_t(m, v57, v482)
	mBase = m.M
	v561 = m.ExcPending
	if v561 != 0 {
		goto L24
	} else {
		goto L162
	}
L162:
	;
	if v560 != 0 {
		v566 = v560
		goto L121
	} else {
		goto L163
	}
L163:
	;
	F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE(m, v57, v13+int32(28))
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L24
	} else {
		goto L164
	}
L164:
	;
	goto L120
L165:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 808, 4)))
	v572 = F__Z9ut_strerr7dberr_t(m, v566)
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L24
	} else {
		goto L166
	}
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v572
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v571
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v286
	F__Z15sql_print_errorPKcz(m, int32(8513446), v13)
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L24
	} else {
		goto L167
	}
L167:
	;
	goto L120
L168:
	;
	v585 = int32(18739648)
	goto L172
L169:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	v625 = v622
	goto L184
L171:
	;
	goto L169
L172:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v597 = int32(1)
	v601 = v596 & int32(2147483647)
	if v601 != v597 {
		goto L174
	} else {
		goto L175
	}
L173:
	;
	if v608 != 0 {
		goto L181
	} else {
		goto L182
	}
L174:
	;
	v604 = v596 - v597
	goto L176
L175:
	;
	v604 = int32(0)
	goto L176
L176:
	;
	if v601 != int32(2147483647) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v608 = v604
	goto L179
L178:
	;
	v608 = int32(0)
	goto L179
L179:
	;
	v610 = base.AtomicRmwCmpxchg32(m, v585, int32(0), v596, v608)
	if v610 != v596 {
		goto L172
	} else {
		goto L180
	}
L180:
	;
	goto L173
L181:
	;
	goto L171
L182:
	;
	v612 = int32(0)
	if base.B2i32(v595 == v612)&base.B2i32(v612 <= v596) != 0 {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	F___wasilibc_futex_wake_wasix(m, v585, v601)
	mBase = m.M
	goto L181
L184:
	;
	if v625 == v621 {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v634 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 688, 4))) = v634
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 160, 4))) = v634
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 2))) = uint16(v634)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v634
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4))) = v634
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 712, 4))) = v634
	v651 = v13 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 176, 4))) = v651
	v654 = v13 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 168, 4))) = v654
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 164, 4))) = v654
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 172, 4))) = v651
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 6, 1))))
	v660 = v658 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 6, 1))) = uint8(v660)
	goto L189
L187:
	;
	goto L188
L188:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 4)))
	v685 = F__Z18os_file_close_funci(m, v684)
	mBase = m.M
	v686 = m.ExcPending
	if v686 != 0 {
		goto L24
	} else {
		goto L199
	}
L189:
	;
	v665 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v13+int32(760), int32(1), v56)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L24
	} else {
		goto L190
	}
L190:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	if v667 != 0 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v667
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	if v667 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L192:
	;
	goto L193
L193:
	;
	if v665 != int32(3) {
		goto L25
	} else {
		goto L198
	}
L194:
	;
	goto L193
L195:
	;
	F_dlfree(m, v667)
	mBase = m.M
	goto L194
L196:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v673 == int32(0) {
		goto L195
	} else {
		goto L197
	}
L197:
	;
	v677 = F_malloc_usable_size(m, v667)
	mBase = m.M
	v680 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v677))
	goto L195
L198:
	;
	goto L21
L199:
	;
	v625 = v625 + int32(4)
	goto L184
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v703
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	if v703 == int32(0) {
		goto L204
	} else {
		goto L205
	}
L201:
	;
	goto L202
L202:
	;
	{
		m.ExcTag = uint32(v699)
		m.ExcVals[0] = uint64(v700)
		m.ExcPending = 1
	}
	v773 = v56
	goto L10
L203:
	;
	goto L202
L204:
	;
	F_dlfree(m, v703)
	mBase = m.M
	goto L203
L205:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v709 == int32(0) {
		goto L204
	} else {
		goto L206
	}
L206:
	;
	v713 = F_malloc_usable_size(m, v703)
	mBase = m.M
	v716 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v713))
	goto L204
L207:
	;
	F__ZN5trx_t4freeEv(m, v57)
	mBase = m.M
	v742 = m.ExcPending
	if v742 != 0 {
		v773 = v56
		goto L10
	} else {
		goto L208
	}
L208:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 852, 4)))
	if v743 == int32(0) {
		goto L210
	} else {
		goto L211
	}
L209:
	;
	v759 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
	if v759 != 0 {
		goto L214
	} else {
		goto L215
	}
L210:
	;
	F_dlfree(m, v743)
	mBase = m.M
	goto L209
L211:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v747 == int32(0) {
		goto L210
	} else {
		goto L212
	}
L212:
	;
	v751 = F_malloc_usable_size(m, v743)
	mBase = m.M
	v754 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v751))
	goto L210
L213:
	;
	goto L9
L214:
	;
	v761 = F___pthread_mutex_lock(m, int32(27586872))
	mBase = m.M
	v763 = int32(0)
	v764 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
	if v764 == v763 {
		goto L217
	} else {
		goto L218
	}
L215:
	;
	goto L216
L216:
	;
	goto L213
L217:
	;
	v772 = F___pthread_mutex_unlock(m, int32(27586872))
	mBase = m.M
	goto L216
L218:
	;
	goto L220
L220:
	;
	goto L221
L221:
	;
	v770 = F_pthread_cond_signal(m, int32(27586900))
	mBase = m.M
	goto L217
L222:
	;
	return int32(0)
L223:
	;
	{
		m.ExcTag = uint32(v783)
		m.ExcVals[0] = uint64(v784)
		m.ExcPending = 1
	}
	goto L222
L224:
	;
	goto L5
L225:
	;
	F__ZNSt3__25mutex4lockEv(m, int32(27743736))
	mBase = m.M
	v811 = m.ExcPending
	if v811 != 0 {
		goto L222
	} else {
		goto L226
	}
L226:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743768, 0, 4)))
	goto L227
L227:
	;
	v814 = v813
	goto L230
L228:
	;
	F__ZNSt3__25mutex6unlockEv(m, int32(27743736))
	mBase = m.M
	v868 = m.ExcPending
	if v868 != 0 {
		goto L222
	} else {
		goto L239
	}
L229:
	;
	v858 = int32(m.ExcTag)
	v859 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v804
	F__ZNSt3__25mutex6unlockEv(m, int32(27743736))
	mBase = m.M
	v864 = m.ExcPending
	if v864 != 0 {
		goto L222
	} else {
		goto L238
	}
L230:
	;
	if v814 <= int32(31) {
		goto L232
	} else {
		goto L233
	}
L231:
	;
	v853 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853+int32(372))), 0, 4))) = v808
	goto L237
L232:
	;
	v827 = F__Z30innobase_create_background_thdPKc(m, int32(8531722))
	mBase = m.M
	v828 = m.ExcPending
	if v828 != 0 {
		goto L229
	} else {
		goto L235
	}
L233:
	;
	goto L234
L234:
	;
	goto L231
L235:
	;
	v830 = F__Znwm(m, int32(12))
	mBase = m.M
	v831 = m.ExcPending
	if v831 != 0 {
		goto L229
	} else {
		goto L236
	}
L236:
	;
	v832 = int32(27743724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 4, 4))) = v832
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 8, 4))) = v827
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743724, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 0, 4))) = v836
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 4, 4))) = v830
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743724, 0, 4))) = v830
	v841 = int32(27743768)
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743768, 0, 4)))
	v844 = int32(1)
	v845 = v843 + v844
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743768, 0, 4))) = v845
	v847 = int32(27743732)
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743732, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743732, 0, 4))) = v849 + v844
	v814 = v845
	goto L230
L237:
	;
	goto L228
L238:
	;
	{
		m.ExcTag = uint32(v858)
		m.ExcVals[0] = uint64(v859)
		m.ExcPending = 1
	}
	goto L222
L239:
	;
	v869 = int32(27584905)
	v870 = int32(1)
	v871 = int32(0)
	base.AtomicStore32_8(m, v869, v871, v870)
	v875 = base.AtomicLoad32_8u(m, v869, v871)
	if v875 != v870 {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	goto L1
L241:
	;
	v880 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27584908), int32(0), 4)))))
	if v880 != 0 {
		goto L240
	} else {
		goto L242
	}
L242:
	;
	v883 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27743688), int32(0), 4)))))
	if v883 != 0 {
		goto L240
	} else {
		goto L243
	}
L243:
	;
	v885 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619044, 0, 1))))
	if v885 == int32(0) {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	v891 = int32(0)
	goto L248
L245:
	;
	goto L246
L246:
	;
	v912 = base.AtomicRmwAdd32(m, int32(0), int32(27743688), int32(1))
	if v912 != 0 {
		goto L240
	} else {
		goto L255
	}
L247:
	;
	if base.B2i32(v896 != int32(0)) == int32(0) {
		goto L240
	} else {
		goto L254
	}
L248:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891+int32(18654440))), 0, 4)))
	if v896 == int32(0) {
		goto L250
	} else {
		goto L251
	}
L249:
	;
	goto L247
L250:
	;
	if v891 != int32(16256) {
		v891 = v891 + int32(128)
		goto L248
	} else {
		goto L253
	}
L251:
	;
	goto L252
L252:
	;
	goto L249
L253:
	;
	goto L252
L254:
	;
	goto L246
L255:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 0, 4)))
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v916)), 4, 4)))
	m.T0[v917].(func(*base.Module, int32, int32))(m, v914, int32(27743352))
	mBase = m.M
	v919 = m.ExcPending
	if v919 != 0 {
		goto L222
	} else {
		goto L256
	}
L256:
	;
	goto L240
}
func F__ZL24innodb_log_flush_requestPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v91 int64
	_ = v91
	var v94 int64
	_ = v94
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v132 int64
	_ = v132
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v160 int64
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v172 int64
	_ = v172
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v184 int64
	_ = v184
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v216 int32
	_ = v216
	var v218 int64
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int64
	_ = v231
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v243 int64
	_ = v243
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v285 int32
	_ = v285
	var v300 int32
	_ = v300
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	goto L1
L1:
	;
	v14 = int32(27744040)
	v17 = F___pthread_rwlock_trywrlock(m, v14)
	mBase = m.M
	if v17 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v87 = int32(0)
	v88 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8)))))
	v91 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v94 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	goto L29
L4:
	;
	goto L2
L5:
	;
	goto L4
L6:
	;
	v22 = int32(-100)
	goto L7
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v24 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v37 = F___pthread_rwlock_trywrlock(m, v14)
	mBase = m.M
	if v37 != int32(10) {
		goto L5
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v27 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v28 = base.AtomicFence(m)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v29 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v32 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v33 = base.AtomicFence(m)
	v35 = v22 + int32(2)
	if v35 != 0 {
		v22 = v35
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v43 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v77 = F___pthread_rwlock_trywrlock(m, v14)
	mBase = m.M
	if v77 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v53 = base.AtomicRmwCmpxchg32(m, v14, int32(4), v49, v49+int32(1))
	if v49 != v53 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v56 = v43 | int32(-2147483648)
	v58 = base.AtomicRmwCmpxchg32(m, v14, int32(0), v43, v56)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v60 = F___timedwait(m, v14, v56)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v68 = base.AtomicRmwCmpxchg32(m, v14, int32(4), v64, v64-int32(1))
	if v64 != v68 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v60 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v60 != int32(27) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	goto L17
L29:
	;
	goto L33
L30:
	;
	goto L46
L32:
	;
	goto L30
L33:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v106 = int32(1)
	v110 = v105 & int32(2147483647)
	if v110 != v106 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v117 != 0 {
		goto L42
	} else {
		goto L43
	}
L35:
	;
	v113 = v105 - v106
	goto L37
L36:
	;
	v113 = int32(0)
	goto L37
L37:
	;
	if v110 != int32(2147483647) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v117 = v113
	goto L40
L39:
	;
	v117 = int32(0)
	goto L40
L40:
	;
	v119 = base.AtomicRmwCmpxchg32(m, v14, int32(0), v105, v117)
	if v119 != v105 {
		goto L33
	} else {
		goto L41
	}
L41:
	;
	goto L34
L42:
	;
	goto L32
L43:
	;
	v121 = int32(0)
	if base.B2i32(v104 == v121)&base.B2i32(v121 <= v105) != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	F___wasilibc_futex_wake_wasix(m, v14, v110)
	mBase = m.M
	goto L42
L45:
	;
	m.G0 = v12 + int32(16)
	return
L46:
	;
	v132 = v94&int64(8589934591) + v91
	if base.Ui64(v132) <= base.Ui64(v88) {
		v218 = v88
		goto L52
	} else {
		goto L53
	}
L47:
	;
	goto L45
L48:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L97
	} else {
		goto L98
	}
L49:
	;
	F__Z27commit_checkpoint_notify_haPv(m, l0)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L48
	} else {
		goto L96
	}
L50:
	;
	v274 = F___pthread_mutex_unlock(m, int32(27744520))
	mBase = m.M
	goto L49
L51:
	;
	v272 = F___pthread_mutex_unlock(m, int32(27744520))
	mBase = m.M
	goto L45
L52:
	;
	v220 = int32(0)
	v221 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744512), int32(0), 4)))))
	if v221 == v220 {
		goto L49
	} else {
		goto L81
	}
L53:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v135) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	F__Z15log_write_up_toybPK19completion_callback(m, v132, int32(1), int32(0))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L48
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v142 = int32(16)
	v144 = F_my_malloc(m, v142, v142)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L48
	} else {
		goto L58
	}
L57:
	;
	v218 = v132
	goto L52
L58:
	;
	if v144 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 8))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = l0
	v148 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v148
	v151 = F___pthread_mutex_lock(m, int32(27744520))
	mBase = m.M
	v155 = base.AtomicRmwCmpxchg32(m, v148, int32(27744512), v148, v144)
	if v155 == v148 {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16)
	F__Z15sql_print_errorPKcz(m, int32(8853333), v12)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L48
	} else {
		goto L80
	}
L62:
	;
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 8, 8)))
	if base.Ui64(v171) < base.Ui64(v172) {
		goto L51
	} else {
		goto L67
	}
L63:
	;
	v160 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744516, 0, 4))) = v144
	v170 = v144
	v171 = v160
	goto L62
L64:
	;
	goto L65
L65:
	;
	v163 = int32(27744516)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744516, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744516, 0, 4))) = v144
	if v155 == int32(0) {
		goto L51
	} else {
		goto L66
	}
L66:
	;
	v170 = v155
	v171 = v88
	goto L62
L67:
	;
	v175 = v170
	goto L69
L68:
	;
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744512), int32(0), 4))), uint32(v183))
	v193 = F___pthread_mutex_unlock(m, int32(27744520))
	mBase = m.M
	v196 = v170
	goto L75
L69:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	if v183 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744516, 0, 4))) = int32(0)
	goto L68
L71:
	;
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 8, 8)))
	if base.Ui64(v184) <= base.Ui64(v171) {
		v175 = v183
		goto L69
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	goto L70
L74:
	;
	goto L68
L75:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4)))
	F__Z27commit_checkpoint_notify_haPv(m, v204)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L48
	} else {
		goto L77
	}
L76:
	;
	goto L45
L77:
	;
	F_my_free(m, v196)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L48
	} else {
		goto L78
	}
L78:
	;
	if base.B2i32(v196 == v175) == int32(0) {
		v196 = v203
		goto L75
	} else {
		goto L79
	}
L79:
	;
	goto L76
L80:
	;
	v218 = v88
	goto L52
L81:
	;
	v225 = F___pthread_mutex_lock(m, int32(27744520))
	mBase = m.M
	v227 = int32(0)
	v228 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744512), int32(0), 4)))))
	if v228 == v227 {
		goto L50
	} else {
		goto L82
	}
L82:
	;
	v231 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 8, 8)))
	if base.Ui64(v218) < base.Ui64(v231) {
		goto L50
	} else {
		goto L83
	}
L83:
	;
	v234 = v228
	goto L85
L84:
	;
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744512), int32(0), 4))), uint32(v242))
	v252 = F___pthread_mutex_unlock(m, int32(27744520))
	mBase = m.M
	v255 = v228
	goto L91
L85:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	if v242 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744516, 0, 4))) = int32(0)
	goto L84
L87:
	;
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 8, 8)))
	if base.Ui64(v243) <= base.Ui64(v218) {
		v234 = v242
		goto L85
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	goto L86
L90:
	;
	goto L84
L91:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4)))
	F__Z27commit_checkpoint_notify_haPv(m, v263)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L48
	} else {
		goto L93
	}
L92:
	;
	goto L49
L93:
	;
	F_my_free(m, v255)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L48
	} else {
		goto L94
	}
L94:
	;
	if v255 != v234 {
		v255 = v262
		goto L91
	} else {
		goto L95
	}
L95:
	;
	goto L92
L96:
	;
	goto L47
L97:
	;
	return
L98:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL24rec_get_field_start_offsPKhm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	if l1 == int32(0) {
		return int32(0)
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(3))), 0, 1))))
		if v9&int32(1) != 0 {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-l1-int32(6))), 0, 1))))
			return v15 & int32(127)
		} else {
			v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-l1<<(uint(int32(1))%32)-int32(6))), 0, 2))))
			v25 = int32(8)
			return (v24<<(uint(v25)%32) | int32(base.Ui32(v24)>>(uint(v25)%32))) & int32(16383)
		}
	}
}
