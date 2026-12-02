package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19Table_triggers_list12check_n_loadEP3THDPK25st_mysql_const_lex_stringS4_P5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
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
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v108, v108__h uint64
	_, _ = v108, v108__h
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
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
	var v199 int32
	_ = v199
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int64
	_ = v221
	var v223 int64
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int64
	_ = v235
	var v237 int32
	_ = v237
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int64
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v321, v321__h uint64
	_, _ = v321, v321__h
	var v322 int32
	_ = v322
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
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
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
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v465 int32
	_ = v465
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int64
	_ = v549
	var v551 int32
	_ = v551
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v616 int32
	_ = v616
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v707 int32
	_ = v707
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v816 int32
	_ = v816
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v866 int32
	_ = v866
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
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v886 int32
	_ = v886
	var v920 int32
	_ = v920
	var v927 int32
	_ = v927
	var v1007 int32
	_ = v1007
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1167 int32
	_ = v1167
	var v1171 int32
	_ = v1171
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1191 int32
	_ = v1191
	var v1193 int32
	_ = v1193
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1209 int32
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1214 int32
	_ = v1214
	var v1216 int32
	_ = v1216
	var v1225 int32
	_ = v1225
	var v1226 int32
	_ = v1226
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1243 int32
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1249 int32
	_ = v1249
	var v1253 int32
	_ = v1253
	var v1257 int32
	_ = v1257
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1267 int32
	_ = v1267
	var v1270 int32
	_ = v1270
	var v1273 int32
	_ = v1273
	var v1283, v1283__h uint64
	_, _ = v1283, v1283__h
	var v1300 int64
	_ = v1300
	var v1303 int64
	_ = v1303
	var v1305 int32
	_ = v1305
	var v1306 int64
	_ = v1306
	var v1311 int64
	_ = v1311
	var v1314 int64
	_ = v1314
	var v1317 int32
	_ = v1317
	var v1319 int32
	_ = v1319
	var v1320 int64
	_ = v1320
	var v1322 int32
	_ = v1322
	var v1324 int32
	_ = v1324
	var v1327 int32
	_ = v1327
	var v1328 int64
	_ = v1328
	var v1330 int32
	_ = v1330
	var v1331 int64
	_ = v1331
	var v1333 int32
	_ = v1333
	var v1334 int64
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1348 int32
	_ = v1348
	var v1356 int32
	_ = v1356
	var v1372 int32
	_ = v1372
	var v1399 int32
	_ = v1399
	var v1403 int32
	_ = v1403
	var v1404 int32
	_ = v1404
	var v1407 int64
	_ = v1407
	var v1409 int64
	_ = v1409
	var v1416 int32
	_ = v1416
	var v1417 int64
	_ = v1417
	var v1419 int32
	_ = v1419
	var v1423 int32
	_ = v1423
	var v1424 int32
	_ = v1424
	var v1430 int32
	_ = v1430
	var v1434 int32
	_ = v1434
	var v1436 int32
	_ = v1436
	var v1437 int32
	_ = v1437
	var v1439 int32
	_ = v1439
	var v1443 int32
	_ = v1443
	var v1444 int32
	_ = v1444
	var v1455 int32
	_ = v1455
	var v1490 int32
	_ = v1490
	var v1491 int64
	_ = v1491
	var v1493 int32
	_ = v1493
	var v1498 int32
	_ = v1498
	var v1501 int32
	_ = v1501
	var v1504 int32
	_ = v1504
	var v1510 int32
	_ = v1510
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1514 int32
	_ = v1514
	var v1518 int32
	_ = v1518
	var v1523 int32
	_ = v1523
	var v1529 int32
	_ = v1529
	var v1530 int32
	_ = v1530
	var v1531 int64
	_ = v1531
	var v1533 int64
	_ = v1533
	var v1540 int32
	_ = v1540
	var v1541 int64
	_ = v1541
	var v1591 int32
	_ = v1591
	var v1606 int32
	_ = v1606
	var v1635 int32
	_ = v1635
	var v1637 int32
	_ = v1637
	var v1642 int32
	_ = v1642
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1647 int32
	_ = v1647
	var v1648 int32
	_ = v1648
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1653 int64
	_ = v1653
	var v1655 int32
	_ = v1655
	var v1671 int32
	_ = v1671
	var v1699 int32
	_ = v1699
	var v1700 int32
	_ = v1700
	var v1702 int32
	_ = v1702
	var v1703 int32
	_ = v1703
	var v1704 int32
	_ = v1704
	var v1705 int64
	_ = v1705
	var v1710 int32
	_ = v1710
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
	var v1718 int32
	_ = v1718
	var v1720 int32
	_ = v1720
	var v1721 int32
	_ = v1721
	var v1722 int32
	_ = v1722
	var v1723 int32
	_ = v1723
	var v1724 int32
	_ = v1724
	var v1732 int32
	_ = v1732
	var v1734 int32
	_ = v1734
	var v1735 int32
	_ = v1735
	var v1736 int32
	_ = v1736
	var v1742 int32
	_ = v1742
	var v1748 int64
	_ = v1748
	var v1756 int32
	_ = v1756
	var v1760 int32
	_ = v1760
	var v1764 int64
	_ = v1764
	var v1769 int32
	_ = v1769
	var v1771 int32
	_ = v1771
	var v1772 int32
	_ = v1772
	var v1785 int32
	_ = v1785
	var v1789 int32
	_ = v1789
	var v1791 int64
	_ = v1791
	var v1796 int32
	_ = v1796
	var v1797 int32
	_ = v1797
	var v1803 int32
	_ = v1803
	var v1809 int64
	_ = v1809
	var v1817 int32
	_ = v1817
	var v1821 int32
	_ = v1821
	var v1825 int64
	_ = v1825
	var v1830 int32
	_ = v1830
	var v1832 int32
	_ = v1832
	var v1833 int32
	_ = v1833
	var v1846 int32
	_ = v1846
	var v1850 int32
	_ = v1850
	var v1851 int64
	_ = v1851
	var v1858 int32
	_ = v1858
	var v1859 int32
	_ = v1859
	var v1871 int32
	_ = v1871
	var v1904 int32
	_ = v1904
	var v1913 int32
	_ = v1913
	var v1948 int32
	_ = v1948
	var v1949 int32
	_ = v1949
	var v1950 int32
	_ = v1950
	var v1951 int32
	_ = v1951
	var v1996 int32
	_ = v1996
	var v2011 int32
	_ = v2011
	var v2039 int32
	_ = v2039
	var v2040 int64
	_ = v2040
	var v2044 int32
	_ = v2044
	var v2088 int32
	_ = v2088
	var v2089 int64
	_ = v2089
	var v2093 int32
	_ = v2093
	var v2138 int32
	_ = v2138
	var v2140 int32
	_ = v2140
	var v2183 int32
	_ = v2183
	var v2184 int64
	_ = v2184
	var v2187 int32
	_ = v2187
	var v2188 int32
	_ = v2188
	var v2232 int32
	_ = v2232
	var v2233 int32
	_ = v2233
	var v2236 int32
	_ = v2236
	var v2245 int32
	_ = v2245
	var v2274 int32
	_ = v2274
	v6 = int32(0)
	v43 = m.G0
	v45 = v43 - int32(6288)
	m.G0 = v45
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v54 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v45+int32(5744), int32(511), v50, v51, int32(8766166), v6)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 5740, 4))) = v54
	v60 = v45 + int32(5744)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 5736, 4))) = v60
	v65 = F_access(m, v60, int32(0))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	m.G0 = v45 + int32(6288)
	return v2274
L4:
	;
	if v65 != 0 {
		v2274 = v6
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v67 = int32(1)
	v71 = l3 + int32(560)
	v73 = F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb(m, v45+int32(5736), v71, v67)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v2232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v2233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2232)), 556, 4)))
	if v2233 == int32(5) {
		v2274 = v67
		goto L3
	} else {
		goto L421
	}
L7:
	;
	if v73 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v77 = int32(16840528)
	v79 = v73 + int32(8)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16840528, 4, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if v82 == v83 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v90 == int32(0) {
		goto L6
	} else {
		goto L13
	}
L10:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16840528, 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v87 = F_strncmp(m, v85, v86, v82)
	mBase = m.M
	v90 = base.B2i32(v87 == int32(0))
	goto L12
L11:
	;
	v90 = int32(0)
	goto L12
L12:
	;
	goto L9
L13:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 5736, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 5724, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 5720, 4))) = int32(16840544)
	goto L14
L14:
	;
	v98 = F_alloc_root(m, v71, int32(668))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v98 == int32(0) {
		goto L6
	} else {
		goto L19
	}
L16:
	;
	m.ExcPending = 0
	m.G0 = v45
	F__ZSt9terminatev(m)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L1
	} else {
		goto L18
	}
L17:
	;
	goto L15
L18:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L19:
	;
	v108, v108__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v98, int32(24), v108, v108__h)
	v111 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 580, 4))) = v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 568, 4))) = v111
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 52, 1))) = uint8(v111)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 48, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 592, 4))) = v111
	v120 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 572, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 604, 4))) = v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 584, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 616, 4))) = v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 596, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 628, 4))) = v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 608, 4))) = v120
	v135 = v98 + int32(572)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 576, 4))) = v135
	v138 = v98 + int32(584)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 588, 4))) = v138
	v141 = v98 + int32(596)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 600, 4))) = v141
	v144 = v98 + int32(608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 612, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 640, 4))) = v111
	v149 = v98 + int32(620)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 624, 4))) = v149
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 620, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 652, 4))) = v111
	v156 = v98 + int32(632)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 636, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 632, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 664, 4))) = v111
	v163 = v98 + int32(644)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 648, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 644, 4))) = v120
	v168 = v98 + int32(656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 660, 4))) = v168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 656, 4))) = v120
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 8))) = int64(0)
	base.Simd_p_v128_store(m, v98, v111, v108, v108__h)
	v181 = F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook(m, v73, v98, v71, int32(18629216), int32(8), v45+int32(5720))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	if v181 != 0 {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	if v183 == int32(18584248) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 140, 4))) = v98
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3724, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3724, 4))) = v211 + int32(1)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v218 = F__ZN3LEXC2Ev(m, v45+int32(928))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L1
	} else {
		goto L29
	}
L23:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	if v186 == int32(18584248) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 2412, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 52, 4))) = v199
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 48, 4))) = v198
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1603), v197, v45+int32(48))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L1
	} else {
		goto L28
	}
L25:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	if v189 == int32(18584248) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	if v192 != int32(18584248) {
		goto L22
	} else {
		goto L27
	}
L27:
	;
	goto L24
L28:
	;
	goto L22
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v218
	v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 5728, 8))) = v221
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4)))
	goto L31
L30:
	;
	goto L6
L31:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v226 == v227 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v2183 = int32(m.ExcTag)
	v2184 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v45
	v2187 = F__ZN3LEXD2Ev(m, v218)
	mBase = m.M
	v2188 = m.ExcPending
	if v2188 != 0 {
		goto L1
	} else {
		goto L420
	}
L34:
	;
	v246 = v45 + int32(6280)
	v248 = v45 + int32(856)
	v250 = v45 + int32(848)
	v265 = v6
	v271 = v149
	v274 = v135
	v275 = v156
	v276 = v163
	v280 = v138
	v281 = v141
	v282 = v144
	v283 = v168
	goto L40
L35:
	;
	goto L34
L36:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v229 == v230 {
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v233 = l0 + int32(5216)
	v234 = F___pthread_mutex_lock(m, v233)
	mBase = m.M
	v235 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v235
	v237 = F___pthread_mutex_unlock(m, v233)
	mBase = m.M
	goto L35
L39:
	;
	goto L38
L40:
	;
	goto L43
L42:
	;
	F__ZN20Sql_path_instant_setD2Ev(m, v1200)
	mBase = m.M
	v2138 = m.ExcPending
	if v2138 != 0 {
		goto L33
	} else {
		goto L418
	}
L43:
	;
	goto L46
L44:
	;
	goto L42
L45:
	;
	v2088 = int32(m.ExcTag)
	v2089 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v45
	F__ZN10Yacc_stateD2Ev(m, v250)
	mBase = m.M
	v2093 = m.ExcPending
	if v2093 != 0 {
		goto L33
	} else {
		goto L417
	}
L46:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4)))
	if v294 != 0 {
		goto L56
	} else {
		goto L57
	}
L47:
	;
	goto L44
L48:
	;
	v2039 = int32(m.ExcTag)
	v2040 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v45
	F__ZN20Sql_path_instant_setD2Ev(m, v2011)
	mBase = m.M
	v2044 = m.ExcPending
	if v2044 != 0 {
		goto L45
	} else {
		goto L416
	}
L49:
	;
	F__ZN8Sql_pathaSERKS_(m, v1305+int32(252), l0+int32(2648))
	mBase = m.M
	v1710 = m.ExcPending
	if v1710 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L362
	}
L50:
	;
	v1705 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 44, 8))) = v1705
	goto L42
L51:
	;
	v1702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 4, 4)))
	if v1702 != 0 {
		goto L359
	} else {
		goto L360
	}
L52:
	;
	v1699 = F__ZN3LEXD2Ev(m, v218)
	mBase = m.M
	v1700 = m.ExcPending
	if v1700 != 0 {
		v2011 = v1671
		goto L48
	} else {
		goto L358
	}
L53:
	;
	F__ZN10Yacc_stateD2Ev(m, v250)
	mBase = m.M
	v1635 = m.ExcPending
	if v1635 != 0 {
		v2011 = v1606
		goto L48
	} else {
		goto L344
	}
L54:
	;
	goto L231
L55:
	;
	if v529 == int32(0) {
		goto L224
	} else {
		goto L225
	}
L56:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 4, 4)))
	if v296 != 0 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L58
L58:
	;
	goto L156
L59:
	;
	v298 = v296
	goto L61
L60:
	;
	v298 = int32(27400760)
	goto L61
L61:
	;
	v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 8)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 4, 4)))
	if v301 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	goto L65
L63:
	;
	v311 = v301
	goto L64
L64:
	;
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 920, 8))) = v312
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v299
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 848, 8))) = int64(0)
	goto L69
L65:
	;
	F__ZNK8Sql_path11lex_cstringEP11st_mem_root(m, v45+int32(208), int32(27401528), v71)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v311 = v45 + int32(208)
	goto L64
L67:
	;
	goto L33
L68:
	;
	goto L66
L69:
	;
	v321, v321__h = 0x0, 0x0
	v322 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 48, 4))) = v322
	base.Simd_p_v128_store(m, v248, int32(32), v321, v321__h)
	base.Simd_p_v128_store(m, v248, int32(16), v321, v321__h)
	base.Simd_p_v128_store(m, v248, v322, v321, v321__h)
	goto L72
L70:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 908, 8))) = int64(12884901889)
	goto L73
L72:
	;
	goto L70
L73:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 4, 4)))
	v337 = F__ZN16Lex_input_stream4initEP3THDPcm(m, v45+int32(732), l0, v335, v336)
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if v337 != 0 {
		v1606 = v265
		goto L53
	} else {
		goto L77
	}
L75:
	;
	goto L45
L76:
	;
	goto L74
L77:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	if v339 != int32(18584248) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	goto L81
L79:
	;
	goto L80
L80:
	;
	goto L150
L81:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 4, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 4, 4)))
	v350 = m.G0
	v352 = v350 - int32(80)
	m.G0 = v352
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4)))
	v358 = v354 << (uint(int32(7)) % 32) & int32(1024)
	if v345 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L82:
	;
	v1167 = v496
	v1171 = v344
	v1173 = v346
	v1174 = v348
	goto L54
L83:
	;
	goto L45
L84:
	;
	if v347 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 56, 4))) = v383
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 52, 4))) = v343
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 48, 4))) = v342
	F__Z17sql_print_warningPKcz(m, int32(8859933), v352+int32(48))
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L83
	} else {
		goto L99
	}
L86:
	;
	v361 = int32(8951523)
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v366 = F_resolve_charset(m, v361, v363, v352+int32(76), v358)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L83
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	if v370 != 0 {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	if v366 != 0 {
		v383 = v361
		goto L85
	} else {
		goto L90
	}
L90:
	;
	v396 = int32(0)
	goto L84
L91:
	;
	v372 = v370
	goto L93
L92:
	;
	v372 = int32(8951523)
	goto L93
L93:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v376 = F_resolve_charset(m, v372, v373, v352+int32(76), v358)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L83
	} else {
		goto L94
	}
L94:
	;
	if v376 == int32(0) {
		v396 = int32(0)
		goto L84
	} else {
		goto L95
	}
L95:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	if v380 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v382 = v380
	goto L98
L97:
	;
	v382 = int32(8951523)
	goto L98
L98:
	;
	v383 = v382
	goto L85
L99:
	;
	v396 = int32(1)
	goto L84
L100:
	;
	if v349 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 40, 4))) = v419
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 36, 4))) = v343
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 32, 4))) = v342
	F__Z17sql_print_warningPKcz(m, int32(8860003), v352+int32(32))
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L83
	} else {
		goto L115
	}
L102:
	;
	v399 = int32(8951523)
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 4)))
	v404 = F_resolve_collation(m, v399, v401, v352+int32(72), v358)
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L83
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
	if v406 != 0 {
		goto L107
	} else {
		goto L108
	}
L105:
	;
	if v404 != 0 {
		v419 = v399
		goto L101
	} else {
		goto L106
	}
L106:
	;
	v430 = v396
	goto L100
L107:
	;
	v408 = v406
	goto L109
L108:
	;
	v408 = int32(8951523)
	goto L109
L109:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 4)))
	v412 = F_resolve_collation(m, v408, v409, v352+int32(72), v358)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L83
	} else {
		goto L110
	}
L110:
	;
	if v412 == int32(0) {
		v430 = v396
		goto L100
	} else {
		goto L111
	}
L111:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
	if v416 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v418 = v416
	goto L114
L113:
	;
	v418 = int32(8951523)
	goto L114
L114:
	;
	v419 = v418
	goto L101
L115:
	;
	v430 = int32(1)
	goto L100
L116:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 68, 4)))
	if v485 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L117:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 2416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 4))) = v343
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = v342
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1604), v475, v352)
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L83
	} else {
		goto L135
	}
L118:
	;
	if v430 == int32(0) {
		goto L116
	} else {
		goto L134
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 24, 4))) = v457
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 20, 4))) = v343
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 16, 4))) = v342
	F__Z17sql_print_warningPKcz(m, int32(8860073), v352+int32(16))
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L83
	} else {
		goto L133
	}
L120:
	;
	v435 = int32(8951523)
	v440 = F_resolve_collation(m, v435, int32(0), v352+int32(68), v358)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L83
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
	if v442 != 0 {
		goto L125
	} else {
		goto L126
	}
L123:
	;
	if v440 != 0 {
		v457 = v435
		goto L119
	} else {
		goto L124
	}
L124:
	;
	goto L118
L125:
	;
	v444 = v442
	goto L127
L126:
	;
	v444 = int32(8951523)
	goto L127
L127:
	;
	v448 = F_resolve_collation(m, v444, int32(0), v352+int32(68), v358)
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L83
	} else {
		goto L128
	}
L128:
	;
	if v448 == int32(0) {
		goto L118
	} else {
		goto L129
	}
L129:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
	if v452 != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v454 = v452
	goto L132
L131:
	;
	v454 = int32(8951523)
	goto L132
L132:
	;
	v457 = v454
	goto L119
L133:
	;
	goto L117
L134:
	;
	goto L117
L135:
	;
	goto L116
L136:
	;
	v488 = F__Z24get_default_db_collationP3THDPKc(m, l0, v342)
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L83
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	goto L140
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 68, 4))) = v488
	goto L138
L140:
	;
	v491 = m.G1
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491+int32(372))), 0, 4)))
	goto L143
L141:
	;
	if v496 != 0 {
		goto L146
	} else {
		goto L147
	}
L142:
	;
	m.ExcPending = 0
	m.G0 = v352
	F__ZSt9terminatev(m)
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L83
	} else {
		goto L145
	}
L143:
	;
	v496 = F_thd_alloc(m, v494, int32(16))
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L142
	} else {
		goto L144
	}
L144:
	;
	goto L141
L145:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L146:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 68, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 76, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 8, 4))) = v506
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 4, 4))) = v505
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 4))) = int32(16841940)
	goto L149
L147:
	;
	goto L148
L148:
	;
	m.G0 = v352 + int32(80)
	goto L82
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 4))) = int32(16840692)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 12, 4))) = v504
	goto L148
L150:
	;
	v524 = m.G1
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524+int32(372))), 0, 4)))
	goto L153
L152:
	;
	m.ExcPending = 0
	m.G0 = v45
	F__ZSt9terminatev(m)
	mBase = m.M
	v536 = m.ExcPending
	if v536 != 0 {
		v2011 = v265
		goto L48
	} else {
		goto L155
	}
L153:
	;
	v529 = F_thd_alloc(m, v527, int32(16))
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L152
	} else {
		goto L154
	}
L154:
	;
	goto L55
L155:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L156:
	;
	v538 = v45 + int32(5728)
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 0, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v540 == v541 {
		goto L161
	} else {
		goto L162
	}
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4))) = v224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v215
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v223
	if l4 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L159:
	;
	goto L157
L160:
	;
	goto L159
L161:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 4, 4)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v543 == v544 {
		goto L160
	} else {
		goto L164
	}
L162:
	;
	goto L163
L163:
	;
	v547 = l0 + int32(5216)
	v548 = F___pthread_mutex_lock(m, v547)
	mBase = m.M
	v549 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v549
	v551 = F___pthread_mutex_unlock(m, v547)
	mBase = m.M
	goto L160
L164:
	;
	goto L163
L165:
	;
	goto L168
L166:
	;
	goto L167
L167:
	;
	v1092 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 592, 4))) = v1092
	v1094 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 572, 4))) = v1094
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 580, 4))) = v1092
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 664, 4))) = v1092
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 584, 4))) = v1094
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 656, 4))) = v1094
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 616, 4))) = v1092
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 628, 4))) = v1092
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 608, 4))) = v1094
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 640, 4))) = v1092
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 620, 4))) = v1094
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 652, 4))) = v1092
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 632, 4))) = v1094
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 576, 4))) = v98 + int32(572)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 588, 4))) = v98 + int32(584)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 660, 4))) = v98 + int32(656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 612, 4))) = v98 + int32(608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 624, 4))) = v98 + int32(620)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 636, 4))) = v98 + int32(632)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 648, 4))) = v98 + int32(644)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 644, 4))) = v1094
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 604, 4))) = v1092
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 600, 4))) = v98 + int32(596)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 596, 4))) = v1094
	v1148 = F__ZN3LEXD2Ev(m, v218)
	mBase = m.M
	v1149 = m.ExcPending
	if v1149 != 0 {
		v2011 = v265
		goto L48
	} else {
		goto L223
	}
L168:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if v558|v559 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L169:
	;
	if v1007 != 0 {
		v1671 = v265
		goto L52
	} else {
		goto L222
	}
L170:
	;
	goto L33
L171:
	;
	goto L169
L172:
	;
	v1007 = v927
	goto L171
L173:
	;
	if v752 != 0 {
		goto L206
	} else {
		goto L207
	}
L174:
	;
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 24, 4))) = v749
	v752 = v558
	goto L173
L175:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 592, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 604, 4)))
	if v564 == v565 {
		goto L174
	} else {
		goto L176
	}
L176:
	;
	v567 = int32(1)
	v569 = l3 + int32(560)
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 588, 4)))
	v575 = int32(base.Ui32(v570-v565+int32(7)) >> (uint(int32(3)) % 32))
	v578 = F_alloc_root(m, v569, v575<<(uint(v567)%32))
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L170
	} else {
		goto L177
	}
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 28, 4))) = v578
	if v578 == int32(0) {
		v927 = v567
		goto L172
	} else {
		goto L178
	}
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 32, 4))) = v578 + v575
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 588, 4)))
	v591 = F_alloc_root(m, v569, v586<<(uint(int32(2))%32)+int32(4))
	mBase = m.M
	v592 = m.ExcPending
	if v592 != 0 {
		goto L170
	} else {
		goto L179
	}
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 24, 4))) = v591
	if v591 == int32(0) {
		v927 = v567
		goto L172
	} else {
		goto L180
	}
L180:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 116, 4)))
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 4)))
	if v597 != 0 {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 28, 4)))
	v601 = v597
	v604 = v598
	v608 = v591
	v609 = v596
	v616 = int32(1)
	goto L184
L182:
	;
	v707 = v591
	goto L183
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 0, 4))) = int32(0)
	if v575 != 0 {
		goto L203
	} else {
		goto L204
	}
L184:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 8, 4)))
	if v642 != 0 {
		goto L188
	} else {
		goto L189
	}
L185:
	;
	v707 = v695
	goto L183
L186:
	;
	v694 = int32(4)
	v695 = v608 + v694
	v697 = v609 + v694
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 4)))
	if v698 != 0 {
		v601 = v698
		v604 = v690
		v608 = v695
		v609 = v697
		v616 = v692
		goto L184
	} else {
		goto L202
	}
L187:
	;
	v690 = v671 + v604
	v692 = v672
	goto L186
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 4))) = v601
	v690 = v604
	v692 = v616
	goto L186
L189:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 124, 4)))
	if v643 != 0 {
		goto L188
	} else {
		goto L190
	}
L190:
	;
	v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 99, 1))))
	if v644&int32(24) != 0 {
		goto L188
	} else {
		goto L191
	}
L191:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 12, 4)))
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 4)))
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 376, 4)))
	v651 = m.T0[v650].(func(*base.Module, int32, int32, int32, int32) int32)(m, v601, v569, l3, base.B2i32(l3 == v647))
	mBase = m.M
	v652 = m.ExcPending
	if v652 != 0 {
		goto L170
	} else {
		goto L192
	}
L192:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 4))) = v651
	if v651 == int32(0) {
		v1007 = int32(1)
		goto L171
	} else {
		goto L193
	}
L193:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 4)))
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 96, 4))) = v658
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 4)))
	v661 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 89, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 102, 1))) = uint8(v616)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 8, 4))) = v604
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 89, 1))) = uint8(v661)
	v665 = int32(1)
	v671 = base.B2i32(v616&int32(255) == int32(128))
	if v616&int32(255) == int32(128) {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v672 = v665
	goto L196
L195:
	;
	v672 = v616 << (uint(v665) % 32)
	goto L196
L196:
	;
	if v658&int32(4096) != 0 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	if v604 == int32(0) {
		goto L187
	} else {
		goto L200
	}
L198:
	;
	goto L199
L199:
	;
	if v604 == int32(0) {
		goto L187
	} else {
		goto L201
	}
L200:
	;
	v678 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 1))))
	v679 = v678 | v616
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 1))) = uint8(v679)
	goto L187
L201:
	;
	v683 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 1))))
	v686 = v683 & (v616 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 1))) = uint8(v686)
	goto L187
L202:
	;
	goto L185
L203:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 32, 4)))
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 28, 4)))
	base.MemoryCopy(m, v743, v744, v575)
	goto L205
L204:
	;
	goto L205
L205:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
	v752 = v746
	goto L173
L206:
	;
	v798 = l3 + int32(560)
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799)), 588, 4)))
	v805 = F_alloc_root(m, v798, v800<<(uint(int32(2))%32)+int32(4))
	mBase = m.M
	v806 = m.ExcPending
	if v806 != 0 {
		goto L170
	} else {
		goto L211
	}
L207:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4)))
	if v793 != 0 {
		goto L206
	} else {
		goto L208
	}
L208:
	;
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4)))
	if v794 != 0 {
		goto L206
	} else {
		goto L209
	}
L209:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 20, 4)))
	if v795 != 0 {
		goto L206
	} else {
		goto L210
	}
L210:
	;
	v1007 = int32(0)
	goto L171
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 36, 4))) = v805
	v808 = int32(1)
	if v805 == int32(0) {
		v927 = v808
		goto L172
	} else {
		goto L212
	}
L212:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 116, 4)))
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 4)))
	if v812 != 0 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v816 = v812
	v822 = v811 + int32(4)
	v823 = v805
	goto L216
L214:
	;
	v886 = v805
	goto L215
L215:
	;
	v920 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 0, 4))) = v920
	v927 = v920
	goto L172
L216:
	;
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 12, 4)))
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4)))
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 376, 4)))
	v861 = m.T0[v860].(func(*base.Module, int32, int32, int32, int32) int32)(m, v816, v798, l3, base.B2i32(l3 == v857))
	mBase = m.M
	v862 = m.ExcPending
	if v862 != 0 {
		goto L170
	} else {
		goto L218
	}
L217:
	;
	v886 = v874
	goto L215
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v823)), 0, 4))) = v861
	if v861 == int32(0) {
		v927 = v808
		goto L172
	} else {
		goto L219
	}
L219:
	;
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 0, 4)))
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 384, 4)))
	m.T0[v870].(func(*base.Module, int32, int32))(m, v861, v866-v867)
	mBase = m.M
	v872 = m.ExcPending
	if v872 != 0 {
		goto L170
	} else {
		goto L220
	}
L220:
	;
	v873 = int32(4)
	v874 = v823 + v873
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 0, 4)))
	if v875 != 0 {
		v816 = v875
		v822 = v822 + v873
		v823 = v874
		goto L216
	} else {
		goto L221
	}
L221:
	;
	goto L217
L222:
	;
	goto L167
L223:
	;
	v2274 = int32(0)
	goto L3
L224:
	;
	v1167 = int32(0)
	v1171 = v271
	v1173 = v275
	v1174 = v276
	goto L54
L225:
	;
	goto L226
L226:
	;
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4)))
	goto L227
L227:
	;
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 8, 4))) = v1156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 4, 4))) = v1155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 4))) = int32(16841940)
	goto L230
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 4))) = int32(16840692)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 12, 4))) = v1154
	v1167 = v529
	v1171 = v271
	v1173 = v275
	v1174 = v276
	goto L54
L230:
	;
	goto L228
L231:
	;
	F__Z9lex_startP3THD(m, l0)
	mBase = m.M
	v1177 = m.ExcPending
	if v1177 != 0 {
		goto L233
	} else {
		goto L234
	}
L232:
	;
	v1178 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4492, 1))) = uint8(v1178)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4))) = v1178
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4488, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 728, 4))) = v1178
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 208, 4))) = int32(16840776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 212, 4))) = v1178
	goto L235
L233:
	;
	goto L45
L234:
	;
	goto L232
L235:
	;
	v1191 = v45 + int32(208)
	v1193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v1193 != 0 {
		goto L239
	} else {
		goto L240
	}
L236:
	;
	goto L242
L238:
	;
	goto L236
L239:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 4, 4))) = v1193
	goto L241
L240:
	;
	goto L241
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v1191
	goto L238
L242:
	;
	v1200 = F__ZN20Sql_path_instant_setC2EP3THDRK25st_mysql_const_lex_string(m, v45+int32(72), l0, v45+int32(920))
	mBase = m.M
	v1201 = m.ExcPending
	if v1201 != 0 {
		goto L244
	} else {
		goto L245
	}
L243:
	;
	v1204 = F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m, l0, v45+int32(732), v1167)
	mBase = m.M
	v1205 = m.ExcPending
	if v1205 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L246
	}
L244:
	;
	goto L45
L245:
	;
	goto L243
L246:
	;
	v1206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1206)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v1207
	goto L247
L247:
	;
	if v1204 != 0 {
		goto L248
	} else {
		goto L249
	}
L248:
	;
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4396, 4)))
	F__ZN7sp_head7destroyEPS_(m, v1209)
	mBase = m.M
	v1211 = m.ExcPending
	if v1211 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L251
	}
L249:
	;
	goto L250
L250:
	;
	v1214 = int32(0)
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
	switch v1216 - int32(1) {
	case 0, 4, 5, 29, 39, 40:
		goto L256
	case 1, 2, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 33, 34, 35, 36, 37, 38, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69:
		v1225 = v1214
		goto L253
	case 3, 71:
		goto L255
	case 6, 70:
		goto L254
	case 31:
		goto L258
	default:
		goto L257
	}
L251:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4396, 4))) = int32(0)
	goto L250
L252:
	;
	v1257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4396, 4)))
	if v1257 != 0 {
		goto L277
	} else {
		goto L278
	}
L253:
	;
	v1226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4080, 4)))
	switch v1226 - int32(1) {
	case 0:
		goto L261
	case 1:
		goto L262
	default:
		v1233 = v1225
		goto L260
	}
L254:
	;
	v1225 = int32(4)
	goto L253
L255:
	;
	v1225 = int32(2)
	goto L253
L256:
	;
	v1225 = int32(1)
	goto L253
L257:
	;
	if v1216 != int32(147) {
		v1225 = v1214
		goto L253
	} else {
		goto L259
	}
L258:
	;
	v1225 = int32(7)
	goto L253
L259:
	;
	goto L256
L260:
	;
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4732, 4)))
	if v1234 == int32(0) {
		v1243 = v1233
		goto L263
	} else {
		goto L264
	}
L261:
	;
	v1233 = v1225 | int32(4)
	goto L260
L262:
	;
	v1233 = v1225 | int32(2)
	goto L260
L263:
	;
	v1244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 132, 4)))
	v1245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1244)), 324, 4)))
	if v1245 != 0 {
		goto L268
	} else {
		goto L269
	}
L264:
	;
	switch v1216 - int32(4) {
	case 0, 3:
		goto L265
	case 1, 2:
		v1243 = v1233
		goto L263
	default:
		goto L266
	}
L265:
	;
	v1243 = v1233 | int32(1)
	goto L263
L266:
	;
	if v1216 != int32(40) {
		v1243 = v1233
		goto L263
	} else {
		goto L267
	}
L267:
	;
	goto L265
L268:
	;
	v1246 = v1245
	goto L271
L269:
	;
	goto L270
L270:
	;
	goto L252
L271:
	;
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246)), 556, 4)))
	if int32(7) <= v1249 {
		goto L273
	} else {
		goto L274
	}
L272:
	;
	goto L270
L273:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246)), 732, 1))) = uint8(v1243)
	goto L275
L274:
	;
	goto L275
L275:
	;
	v1253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246)), 0, 4)))
	if v1253 != 0 {
		v1246 = v1253
		goto L271
	} else {
		goto L276
	}
L276:
	;
	goto L272
L277:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1257)), 384, 8))) = v299
	goto L279
L278:
	;
	goto L279
L279:
	;
	goto L280
L280:
	;
	v1260 = F_alloc_root(m, v71, int32(184))
	mBase = m.M
	v1261 = m.ExcPending
	if v1261 != 0 {
		goto L282
	} else {
		goto L283
	}
L281:
	;
	if v1260 == int32(0) {
		goto L285
	} else {
		goto L286
	}
L282:
	;
	m.ExcPending = 0
	m.G0 = v45
	F__ZSt9terminatev(m)
	mBase = m.M
	v1267 = m.ExcPending
	if v1267 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L284
	}
L283:
	;
	goto L281
L284:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L285:
	;
	F__ZN20Sql_path_instant_setD2Ev(m, v1200)
	mBase = m.M
	v1591 = m.ExcPending
	if v1591 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L343
	}
L286:
	;
	v1270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 164, 4))) = int32(2)
	v1273 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 160, 1))) = uint8(v1273)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 144, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 24, 4))) = v1273
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 4, 4))) = v1270
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 0, 4))) = v98
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 80, 8))) = int64(0)
	v1283, v1283__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1260, int32(88), v1283, v1283__h)
	base.Simd_p_v128_store(m, v1260, int32(104), v1283, v1283__h)
	base.Simd_p_v128_store(m, v1260, int32(120), v1283, v1283__h)
	base.Simd_p_v128_store(m, v1260, int32(8), v1283, v1283__h)
	base.Simd_p_v128_store(m, v1260, int32(168), v1283, v1283__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4396, 4))) = v1273
	v1300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 920, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 152, 8))) = v1300
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 136, 8))) = v299
	v1303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 36, 8))) = v1303
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 4, 4)))
	if v317 != 0 {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v1306 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 8)))
	if base.Ui64(v1306) < base.Ui64(int64(429496729400)) {
		goto L290
	} else {
		goto L291
	}
L288:
	;
	v1314 = int64(0)
	goto L289
L289:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 144, 8))) = v1314
	v1317 = v1305 + int32(28)
	if v1305 != 0 {
		goto L293
	} else {
		goto L294
	}
L290:
	;
	v1311 = v1306 * int64(10000)
	goto L292
L291:
	;
	v1311 = v1306
	goto L292
L292:
	;
	v1314 = v1311
	goto L289
L293:
	;
	v1319 = v1317
	goto L295
L294:
	;
	v1319 = int32(16784352)
	goto L295
L295:
	;
	v1320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 20, 8))) = v1320
	v1322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 2528, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 28, 4))) = v1322
	v1324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 2532, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 32, 4))) = v1324 - v1322
	v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 4, 4)))
	v1328 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1327)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 52, 8))) = v1328
	v1330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 8, 4)))
	v1331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1330)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 60, 8))) = v1331
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 12, 4)))
	v1334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 68, 8))) = v1334
	v1336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4504, 4)))
	if v1336 == int32(0) {
		goto L297
	} else {
		goto L298
	}
L296:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 180, 4))) = v1455
	v1490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4492, 1))))
	if v1490 != 0 {
		goto L321
	} else {
		goto L322
	}
L297:
	;
	v1455 = int32(0)
	goto L296
L298:
	;
	goto L299
L299:
	;
	goto L300
L300:
	;
	v1341 = F_alloc_root(m, v71, int32(12))
	mBase = m.M
	v1342 = m.ExcPending
	if v1342 != 0 {
		goto L302
	} else {
		goto L303
	}
L301:
	;
	if v1341 == int32(0) {
		goto L285
	} else {
		goto L305
	}
L302:
	;
	m.ExcPending = 0
	m.G0 = v45
	F__ZSt9terminatev(m)
	mBase = m.M
	v1348 = m.ExcPending
	if v1348 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L304
	}
L303:
	;
	goto L301
L304:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L305:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 0, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 4, 4))) = v1341
	v1356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1336)), 0, 4)))
	v1372 = v1356
	goto L306
L306:
	;
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 4, 4)))
	if v1399 == int32(0) {
		v1455 = v1341
		goto L296
	} else {
		goto L308
	}
L308:
	;
	v1403 = F_alloc_root(m, v71, int32(8))
	mBase = m.M
	v1404 = m.ExcPending
	if v1404 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L309
	}
L309:
	;
	if v1403 == int32(0) {
		goto L285
	} else {
		goto L310
	}
L310:
	;
	v1407 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1399)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 6264, 8))) = v1407
	v1409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 6264, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 8))) = v1409
	F_safe_lexcstrdup_root(m, v45+int32(6272), v71, v45+int32(40))
	mBase = m.M
	v1416 = m.ExcPending
	if v1416 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L311
	}
L311:
	;
	v1417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 6272, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1403)), 0, 8))) = v1417
	v1419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1403)), 0, 4)))
	if v1419 == int32(0) {
		goto L285
	} else {
		goto L312
	}
L312:
	;
	goto L313
L313:
	;
	v1423 = F_alloc_root(m, v71, int32(8))
	mBase = m.M
	v1424 = m.ExcPending
	if v1424 != 0 {
		goto L315
	} else {
		goto L316
	}
L314:
	;
	if v1423 != 0 {
		goto L318
	} else {
		goto L319
	}
L315:
	;
	m.ExcPending = 0
	m.G0 = v45
	F__ZSt9terminatev(m)
	mBase = m.M
	v1430 = m.ExcPending
	if v1430 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L317
	}
L316:
	;
	goto L314
L317:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L318:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 4, 4))) = v1403
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 4))) = int32(18584248)
	v1434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 4))) = v1423
	v1436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 4, 4)))
	v1437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1436)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 4, 4))) = v1437
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 8, 4))) = v1439 + int32(1)
	v1443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 0, 4)))
	v1372 = v1443
	goto L306
L319:
	;
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1444)), 0, 4))) = int32(0)
	goto L285
L321:
	;
	v1491 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4480, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 6272, 8))) = v1491
	v1493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4488, 4)))
	F__ZN19Table_triggers_list11add_triggerEh20trg_action_time_type18trigger_order_typeRK17Lex_ident_triggerP7Trigger(m, v98, v1490, v1493, int32(0), v45+int32(6272), v1260)
	mBase = m.M
	v1498 = m.ExcPending
	if v1498 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L324
	}
L322:
	;
	goto L323
L323:
	;
	if v1204 == int32(0) {
		goto L49
	} else {
		goto L325
	}
L324:
	;
	goto L323
L325:
	;
	v1501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 52, 1))))
	if v1501 == int32(0) {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v1504 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 52, 1))) = uint8(v1504)
	goto L331
L327:
	;
	goto L328
L328:
	;
	F__Z7lex_endP3LEX(m, v218)
	mBase = m.M
	v1529 = m.ExcPending
	if v1529 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L336
	}
L329:
	;
	goto L328
L330:
	;
	goto L329
L331:
	;
	v1510 = v98 + int32(53)
	v1511 = v45 + int32(216)
	v1512 = int32(511)
	goto L332
L332:
	;
	v1514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1511)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1510)), 0, 1))) = uint8(v1514)
	if v1514 == int32(0) {
		goto L330
	} else {
		goto L334
	}
L333:
	;
	goto L330
L334:
	;
	v1518 = int32(1)
	v1523 = v1512 - v1518
	if v1523 != 0 {
		v1510 = v1510 + v1518
		v1511 = v1511 + v1518
		v1512 = v1523
		goto L332
	} else {
		goto L335
	}
L335:
	;
	goto L333
L336:
	;
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 728, 4)))
	if v1530 != 0 {
		goto L337
	} else {
		goto L338
	}
L337:
	;
	v1531 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1530)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 64, 8))) = v1531
	v1533 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 8))) = v1533
	F_safe_lexcstrdup_root(m, v45+int32(6272), v71, v45+int32(24))
	mBase = m.M
	v1540 = m.ExcPending
	if v1540 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L340
	}
L338:
	;
	goto L339
L339:
	;
	if v315 != 0 {
		goto L51
	} else {
		goto L342
	}
L340:
	;
	v1541 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 6272, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 20, 8))) = v1541
	if base.I32_wrap_i64(v1541) == int32(0) {
		goto L285
	} else {
		goto L341
	}
L341:
	;
	goto L339
L342:
	;
	v1704 = int32(16784352)
	goto L50
L343:
	;
	v1606 = v1200
	goto L53
L344:
	;
	goto L345
L345:
	;
	F__Z7lex_endP3LEX(m, v218)
	mBase = m.M
	v1637 = m.ExcPending
	if v1637 != 0 {
		goto L347
	} else {
		goto L348
	}
L346:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4))) = v224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v215
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v223
	goto L349
L347:
	;
	goto L33
L348:
	;
	goto L346
L349:
	;
	v1642 = v45 + int32(5728)
	v1644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1642)), 0, 4)))
	v1645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v1644 == v1645 {
		goto L354
	} else {
		goto L355
	}
L350:
	;
	v1671 = v1606
	goto L52
L352:
	;
	goto L350
L353:
	;
	goto L352
L354:
	;
	v1647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1642)), 4, 4)))
	v1648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v1647 == v1648 {
		goto L353
	} else {
		goto L357
	}
L355:
	;
	goto L356
L356:
	;
	v1651 = l0 + int32(5216)
	v1652 = F___pthread_mutex_lock(m, v1651)
	mBase = m.M
	v1653 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1642)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v1653
	v1655 = F___pthread_mutex_unlock(m, v1651)
	mBase = m.M
	goto L353
L357:
	;
	goto L356
L358:
	;
	goto L30
L359:
	;
	v1703 = v315
	goto L361
L360:
	;
	v1703 = int32(16784352)
	goto L361
L361:
	;
	v1704 = v1703
	goto L50
L362:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 384, 8))) = v299
	v1712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 8, 4)))
	v1713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 0, 4)))
	v1714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1713)), 16, 4)))
	v1715 = m.T0[v1714].(func(*base.Module, int32, int32) int32)(m, v1167, v1712)
	mBase = m.M
	v1716 = m.ExcPending
	if v1716 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L363
	}
L363:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 456, 4))) = v1715
	if v315 != 0 {
		goto L366
	} else {
		goto L367
	}
L364:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 84, 4))) = int32(0)
	if l4 != 0 {
		goto L401
	} else {
		goto L402
	}
L365:
	;
	v1796 = v45 + int32(6272)
	v1797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
	v1803 = F_strrchr(m, v1797, int32(64))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 0, 4))) = v1797
	if v1803 == int32(0) {
		goto L388
	} else {
		goto L389
	}
L366:
	;
	v1718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 4, 4)))
	if v1718 != 0 {
		goto L365
	} else {
		goto L369
	}
L367:
	;
	goto L368
L368:
	;
	v1720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v1721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 0, 4)))
	v1722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1721)), 1816, 4)))
	v1723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 36, 4))) = v1724
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 4))) = v1723
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1454), v1722, v45+int32(32))
	mBase = m.M
	v1732 = m.ExcPending
	if v1732 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L370
	}
L369:
	;
	goto L368
L370:
	;
	v1734 = v45 + int32(6272)
	v1735 = int32(8951523)
	v1736 = int32(0)
	v1742 = F_strrchr(m, v1735, int32(64))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 0, 4))) = v1735
	if v1742 == v1736 {
		goto L373
	} else {
		goto L374
	}
L371:
	;
	v1785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 8, 4)))
	F__ZN6AUTHID4copyEP11st_mem_rootPK25st_mysql_const_lex_stringS4_(m, v1305+int32(436), v1785, v45+int32(6272), v246)
	mBase = m.M
	v1789 = m.ExcPending
	if v1789 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L385
	}
L372:
	;
	if base.Ui32(int32(385)) <= base.Ui32(v1771) {
		goto L379
	} else {
		goto L380
	}
L373:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 4, 4))) = v1736
	v1748 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 8, 8))) = v1748
	v1771 = v1736
	v1772 = base.I32_wrap_i64(int64(base.Ui64(v1748) >> (uint(int64(32)) % 64)))
	goto L372
L374:
	;
	goto L375
L375:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 8, 4))) = v1742 + int32(1)
	v1756 = v1742 - v1735
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 4, 4))) = v1756
	v1760 = v1736 + (v1756 ^ int32(-1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 12, 4))) = v1760
	if v1735 == v1742 {
		v1769 = v1760
		goto L376
	} else {
		goto L377
	}
L376:
	;
	v1771 = v1756
	v1772 = v1769
	goto L372
L377:
	;
	if v1760 != 0 {
		v1769 = v1760
		goto L376
	} else {
		goto L378
	}
L378:
	;
	v1764 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18559344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 8, 8))) = v1764
	v1769 = base.I32_wrap_i64(int64(base.Ui64(v1764) >> (uint(int64(32)) % 64)))
	goto L376
L379:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 4, 4))) = int32(384)
	goto L381
L380:
	;
	goto L381
L381:
	;
	if base.Ui32(int32(256)) <= base.Ui32(v1772) {
		goto L382
	} else {
		goto L383
	}
L382:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 12, 4))) = int32(255)
	goto L384
L383:
	;
	goto L384
L384:
	;
	goto L371
L385:
	;
	v1791 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 44, 8))) = v1791
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 236, 4))) = int32(1)
	goto L364
L386:
	;
	v1846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 8, 4)))
	F__ZN6AUTHID4copyEP11st_mem_rootPK25st_mysql_const_lex_stringS4_(m, v1305+int32(436), v1846, v45+int32(6272), v246)
	mBase = m.M
	v1850 = m.ExcPending
	if v1850 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L400
	}
L387:
	;
	if base.Ui32(int32(385)) <= base.Ui32(v1832) {
		goto L394
	} else {
		goto L395
	}
L388:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 4, 4))) = v1718
	v1809 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 8, 8))) = v1809
	v1832 = v1718
	v1833 = base.I32_wrap_i64(int64(base.Ui64(v1809) >> (uint(int64(32)) % 64)))
	goto L387
L389:
	;
	goto L390
L390:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 8, 4))) = v1803 + int32(1)
	v1817 = v1803 - v1797
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 4, 4))) = v1817
	v1821 = v1718 + (v1817 ^ int32(-1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 12, 4))) = v1821
	if v1797 == v1803 {
		v1830 = v1821
		goto L391
	} else {
		goto L392
	}
L391:
	;
	v1832 = v1817
	v1833 = v1830
	goto L387
L392:
	;
	if v1821 != 0 {
		v1830 = v1821
		goto L391
	} else {
		goto L393
	}
L393:
	;
	v1825 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18559344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 8, 8))) = v1825
	v1830 = base.I32_wrap_i64(int64(base.Ui64(v1825) >> (uint(int64(32)) % 64)))
	goto L391
L394:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 4, 4))) = int32(384)
	goto L396
L395:
	;
	goto L396
L396:
	;
	if base.Ui32(int32(256)) <= base.Ui32(v1833) {
		goto L397
	} else {
		goto L398
	}
L397:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 12, 4))) = int32(255)
	goto L399
L398:
	;
	goto L399
L399:
	;
	goto L386
L400:
	;
	v1851 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 44, 8))) = v1851
	goto L364
L401:
	;
	F__Z7lex_endP3LEX(m, v218)
	mBase = m.M
	v1858 = m.ExcPending
	if v1858 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L404
	}
L402:
	;
	goto L403
L403:
	;
	v1859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 2492, 4)))
	if v1859 != 0 {
		goto L405
	} else {
		goto L406
	}
L404:
	;
	goto L42
L405:
	;
	v1871 = v1859
	goto L408
L406:
	;
	goto L407
L407:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 2500, 4))) = v1260
	F__Z7lex_endP3LEX(m, v218)
	mBase = m.M
	v1996 = m.ExcPending
	if v1996 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L415
	}
L408:
	;
	v1904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1871)), 4, 4)))
	v1913 = v1904
	goto L410
L409:
	;
	goto L407
L410:
	;
	F__ZN18Item_trigger_field11setup_fieldEP3THDP5TABLEP13st_grant_info(m, v1913, l0, l3, v1260+int32(80))
	mBase = m.M
	v1948 = m.ExcPending
	if v1948 != 0 {
		v2011 = v1200
		goto L48
	} else {
		goto L412
	}
L411:
	;
	v1950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1871)), 4, 4)))
	v1951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1950)), 188, 4)))
	if v1951 != 0 {
		v1871 = v1951
		goto L408
	} else {
		goto L414
	}
L412:
	;
	v1949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1913)), 184, 4)))
	if v1949 != 0 {
		v1913 = v1949
		goto L410
	} else {
		goto L413
	}
L413:
	;
	goto L411
L414:
	;
	goto L409
L415:
	;
	goto L47
L416:
	;
	{
		m.ExcTag = uint32(v2039)
		m.ExcVals[0] = uint64(v2040)
		m.ExcPending = 1
	}
	goto L45
L417:
	;
	{
		m.ExcTag = uint32(v2088)
		m.ExcVals[0] = uint64(v2089)
		m.ExcPending = 1
	}
	goto L33
L418:
	;
	F__ZN10Yacc_stateD2Ev(m, v250)
	mBase = m.M
	v2140 = m.ExcPending
	if v2140 != 0 {
		goto L33
	} else {
		goto L419
	}
L419:
	;
	v265 = v1200
	v271 = v1171
	v274 = v293
	v275 = v1173
	v276 = v1174
	v280 = v295
	v281 = v316
	v282 = v314
	v283 = v300
	goto L40
L420:
	;
	{
		m.ExcTag = uint32(v2183)
		m.ExcVals[0] = uint64(v2184)
		m.ExcPending = 1
	}
	goto L1
L421:
	;
	v2236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4))) = int32(8744215)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = int32(8766167)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v2236
	F_my_error(m, int32(1347), int32(0), v45)
	mBase = m.M
	v2245 = m.ExcPending
	if v2245 != 0 {
		goto L1
	} else {
		goto L422
	}
L422:
	;
	v2274 = v67
	goto L3
}
func F__ZN19Table_triggers_list17drop_all_triggersEP3THDPK25st_mysql_const_lex_stringS4_m(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v141 int32
	_ = v141
	var v151 int32
	_ = v151
	var v152 int64
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(1232)
	m.G0 = v12
	base.MemoryFill(m, v12+int32(520), v4, int32(712))
	goto L1
L1:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412584, 0, 4)))
	v22 = v12 + int32(1080)
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v20, v22, int32(8192), int32(0), int32(16))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 704, 1))))
	if v172 == int32(1) {
		goto L50
	} else {
		goto L51
	}
L3:
	;
	v151 = int32(m.ExcTag)
	v152 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 704, 1))))
	if v155 == int32(1) {
		goto L41
	} else {
		goto L42
	}
L4:
	;
	v31 = F__ZN19Table_triggers_list12check_n_loadEP3THDPK25st_mysql_const_lex_stringS4_P5TABLEb(m, l0, l1, l2, v12+int32(520), int32(1))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L6
	}
L5:
	;
	F_free_root(m, v22, int32(0))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L3
	} else {
		goto L40
	}
L6:
	;
	if v31 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v38 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v12, int32(511), v34, v35, int32(8766166), int32(0))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L3
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 660, 4)))
	if v44 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v41 = F_my_delete(m, v12, int32(48))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v130 = int32(1)
	goto L5
L12:
	;
	v130 = int32(0)
	goto L5
L13:
	;
	goto L14
L14:
	;
	v52 = v4
	v53 = v4
	goto L15
L15:
	;
	if base.Ui32(v53) <= base.Ui32(int32(2)) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v84 = v52
	v86 = int32(0)
	goto L25
L18:
	;
	goto L17
L19:
	;
	goto L20
L20:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v67 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v12, int32(511), v63, v64, int32(8766166), int32(0))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v70 = F_my_delete(m, v12, int32(48))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L3
	} else {
		goto L22
	}
L22:
	;
	v72 = int32(0)
	v74 = base.B2i32(v70 != v72) | v52
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 660, 4)))
	if v75 == v72 {
		v130 = v74
		goto L5
	} else {
		goto L23
	}
L23:
	;
	F__ZN19Table_triggers_listD2Ev(m, v75)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v130 = v74
	goto L5
L25:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v86) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v52 = v84
	v53 = v53 + int32(1)
	goto L15
L28:
	;
	goto L29
L29:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 660, 4)))
	v98 = v93 + v53<<(uint(int32(3))%32) + v86<<(uint(int32(2))%32)
	v102 = v84
	goto L30
L30:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if v107 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v84 = v102
	v86 = v86 + int32(1)
	goto L25
L32:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 24, 4)))
	if v108 != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L34
L34:
	;
	goto L31
L35:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 20, 4)))
	v114 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v12, int32(511), v110, v111, int32(8749693), int32(0))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L3
	} else {
		goto L38
	}
L36:
	;
	v122 = v102
	goto L37
L37:
	;
	v98 = v107 + v53<<(uint(int32(2))%32) + int32(8)
	v102 = v122
	goto L30
L38:
	;
	v117 = F_my_delete(m, v12, int32(48))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L3
	} else {
		goto L39
	}
L39:
	;
	v122 = base.B2i32(v117 != int32(0)) | v102
	goto L37
L40:
	;
	goto L2
L41:
	;
	v158 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 704, 1))) = uint8(v158)
	goto L44
L42:
	;
	goto L43
L43:
	;
	{
		m.ExcTag = uint32(v151)
		m.ExcVals[0] = uint64(v152)
		m.ExcPending = 1
	}
	goto L48
L44:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 688, 4)))
	F_my_free(m, v160)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L43
L46:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L45
L48:
	;
	return int32(0)
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L50:
	;
	v175 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 704, 1))) = uint8(v175)
	goto L53
L51:
	;
	goto L52
L52:
	;
	m.G0 = v12 + int32(1232)
	return v130 & int32(1)
L53:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 688, 4)))
	F_my_free(m, v177)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L48
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN19Table_triggers_list17save_trigger_fileEP3THDPK25st_mysql_const_lex_stringS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v72 int64
	_ = v72
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(528)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4))) = l0 + int32(572)
	v16 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 580, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4))) = l0 + int32(584)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4))) = l0 + int32(656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 612, 4))) = l0 + int32(608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4))) = l0 + int32(620)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4))) = l0 + int32(632)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = l0 + int32(644)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 604, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4))) = l0 + int32(596)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(11643)
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v72
	v77 = F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_(m, l0, v8, v8+int32(8))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		return int32(0)
	} else {
		if v77 == int32(0) {
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v90 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v8+int32(16), int32(511), v86, v87, int32(8766166), int32(0))
			mBase = m.M
			v91 = m.ExcPending
			if v91 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v90
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v8 + int32(16)
				v101 = F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option(m, int32(0), v8+int32(8), int32(16840528), l0, int32(18629216))
				mBase = m.M
				v102 = m.ExcPending
				if v102 != 0 {
					return int32(0)
				} else {
					v105 = base.B2i32(v101 != int32(0))
					m.G0 = v8 + int32(528)
					return v105
				}
			}
		} else {
			v105 = int32(1)
			m.G0 = v8 + int32(528)
			return v105
		}
	}
}
