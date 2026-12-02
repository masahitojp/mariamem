package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_PKCS12_encrypt_content(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v163 int32
	_ = v163
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v476 int32
	_ = v476
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v545 int32
	_ = v545
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v673 int32
	_ = v673
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v687 int64
	_ = v687
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v722 int32
	_ = v722
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v730 int32
	_ = v730
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v746 int32
	_ = v746
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v796 int32
	_ = v796
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v814 int32
	_ = v814
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v854 int32
	_ = v854
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v866 int32
	_ = v866
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v918 int32
	_ = v918
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v982 int32
	_ = v982
	var v987 int32
	_ = v987
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v996 int64
	_ = v996
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1019 int32
	_ = v1019
	var v1068 int32
	_ = v1068
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1080 int32
	_ = v1080
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1087 int32
	_ = v1087
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1106 int32
	_ = v1106
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1114 int32
	_ = v1114
	var v1120 int32
	_ = v1120
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1125 int32
	_ = v1125
	var v1132 int32
	_ = v1132
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1164 int32
	_ = v1164
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1172 int32
	_ = v1172
	var v1178 int32
	_ = v1178
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1183 int32
	_ = v1183
	var v1188 int32
	_ = v1188
	var v1196 int32
	_ = v1196
	var v1200 int32
	_ = v1200
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1210 int32
	_ = v1210
	var v1213 int32
	_ = v1213
	var v1215 int32
	_ = v1215
	var v1217 int32
	_ = v1217
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1236 int32
	_ = v1236
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1244 int32
	_ = v1244
	var v1250 int32
	_ = v1250
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1255 int32
	_ = v1255
	var v1262 int32
	_ = v1262
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1279 int32
	_ = v1279
	var v1282 int32
	_ = v1282
	var v1284 int32
	_ = v1284
	var v1286 int32
	_ = v1286
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1305 int32
	_ = v1305
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1313 int32
	_ = v1313
	var v1319 int32
	_ = v1319
	var v1321 int32
	_ = v1321
	var v1322 int32
	_ = v1322
	var v1324 int32
	_ = v1324
	var v1331 int32
	_ = v1331
	var v1338 int32
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1344 int32
	_ = v1344
	var v1347 int32
	_ = v1347
	var v1349 int32
	_ = v1349
	var v1351 int32
	_ = v1351
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1367 int32
	_ = v1367
	var v1368 int32
	_ = v1368
	var v1370 int32
	_ = v1370
	var v1374 int32
	_ = v1374
	var v1375 int32
	_ = v1375
	var v1378 int32
	_ = v1378
	var v1384 int32
	_ = v1384
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1389 int32
	_ = v1389
	var v1396 int32
	_ = v1396
	var v1400 int32
	_ = v1400
	var v1401 int32
	_ = v1401
	var v1410 int32
	_ = v1410
	var v1412 int32
	_ = v1412
	var v1459 int32
	_ = v1459
	var v1464 int32
	_ = v1464
	var v1466 int32
	_ = v1466
	var v1467 int32
	_ = v1467
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1473 int64
	_ = v1473
	var v1476 int32
	_ = v1476
	var v1477 int32
	_ = v1477
	var v1480 int32
	_ = v1480
	var v1482 int32
	_ = v1482
	var v1502 int32
	_ = v1502
	var v1503 int32
	_ = v1503
	var v1507 int32
	_ = v1507
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1515 int32
	_ = v1515
	var v1521 int32
	_ = v1521
	var v1523 int32
	_ = v1523
	var v1524 int32
	_ = v1524
	var v1526 int32
	_ = v1526
	var v1531 int32
	_ = v1531
	var v1539 int32
	_ = v1539
	var v1540 int32
	_ = v1540
	var v1541 int32
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1547 int32
	_ = v1547
	var v1550 int32
	_ = v1550
	var v1552 int32
	_ = v1552
	var v1554 int32
	_ = v1554
	var v1558 int32
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1573 int32
	_ = v1573
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1581 int32
	_ = v1581
	var v1587 int32
	_ = v1587
	var v1589 int32
	_ = v1589
	var v1590 int32
	_ = v1590
	var v1592 int32
	_ = v1592
	var v1599 int32
	_ = v1599
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1606 int32
	_ = v1606
	var v1613 int32
	_ = v1613
	var v1621 int32
	_ = v1621
	v6 = l5
	v22 = m.G0
	v24 = v22 - int32(16)
	m.G0 = v24
	if l10 == int32(2125886500) {
		v29 = l6 - int32(1)
		if base.Ui32(int32(4)) < base.Ui32(v29) {
			v1621 = int32(-133)
			m.G0 = v24 + int32(16)
			return v1621
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v6
			v34 = int32(0)
			v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(15986488))), 0, 1))))
			v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(15986480)+v29)), 0, 1))))
			v46 = v29 << (uint(int32(2)) % 32)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(15986460))), 0, 4)))
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(15986440)+v46)), 0, 4)))
			v57 = F_EncryptContent(m, v34, v6, v34, v24+int32(12), l7, l8, v40, v44, v50, v34, v34, l9, v56, l1, l0)
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return int32(0)
			} else {
				if base.B2i32(v57 < int32(0))&base.B2i32(v57 != int32(-202)) != 0 {
					v1621 = v57
					m.G0 = v24 + int32(16)
					return v1621
				} else {
					v66 = int32(9)
					v68 = v24 + int32(6)
					if v68 == int32(0) {
						v126 = int32(1)
					} else {
						v77 = int32(6)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v77)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(7))), 0, 1))) = uint8(v66)
						v126 = int32(1)
					}
					v131 = int32(0)
					if v24+int32(6) == v131 {
						v151 = int32(-173)
					} else {
						v143 = v24 + int32(6)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 1))) = uint8(v131)
						v145 = int32(258)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 2))) = uint16(v145)
						v151 = int32(3)
					}
					v152 = int32(9)
					v154 = v24 + int32(6)
					if v154 == int32(0) {
						v212 = int32(1)
					} else {
						v163 = int32(6)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))) = uint8(v163)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(7))), 0, 1))) = uint8(v152)
						v212 = int32(1)
					}
					v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
					v220 = v212 + int32(1) + v217 + int32(9)
					v223 = v24 + int32(6)
					v224 = int32(0)
					if v223 == v224 {
						v229 = int32(1)
						if base.Ui32(v220) < base.Ui32(int32(128)) {
							v281 = v229
						} else {
							v240 = v229
							v241 = v224
							if base.Ui32(int32(16777215)) < base.Ui32(v220) {
								v253 = int32(4)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v220) {
									v253 = int32(3)
								} else {
									if base.Ui32(v220) < base.Ui32(int32(256)) {
										v252 = int32(1)
									} else {
										v252 = int32(2)
									}
									v253 = v252
								}
							}
							if v223 != 0 {
								v255 = v253 | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))) = uint8(v255)
								v259 = v240
								v260 = v253
								for {
									v263 = int32(255)
									v269 = int32(base.Ui32(v220) >> (uint(v260&v263<<(uint(int32(3))%32)-int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+v241)), 0, 1))) = uint8(v269)
									v271 = int32(1)
									v272 = v259 + v271
									v274 = v260 - v271
									if v274&v263 != 0 {
										v259 = v272
										v260 = v274
										continue
									} else {
										break
									}
									break
								}
								v281 = v272
							} else {
								v281 = v253 + int32(1)
							}
						}
					} else {
						v232 = int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))) = uint8(v232)
						v234 = int32(1)
						v236 = v24 + int32(7)
						if base.Ui32(int32(127)) < base.Ui32(v220) {
							v240 = v234
							v241 = v236
							if base.Ui32(int32(16777215)) < base.Ui32(v220) {
								v253 = int32(4)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v220) {
									v253 = int32(3)
								} else {
									if base.Ui32(v220) < base.Ui32(int32(256)) {
										v252 = int32(1)
									} else {
										v252 = int32(2)
									}
									v253 = v252
								}
							}
							if v223 != 0 {
								v255 = v253 | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))) = uint8(v255)
								v259 = v240
								v260 = v253
								for {
									v263 = int32(255)
									v269 = int32(base.Ui32(v220) >> (uint(v260&v263<<(uint(int32(3))%32)-int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+v241)), 0, 1))) = uint8(v269)
									v271 = int32(1)
									v272 = v259 + v271
									v274 = v260 - v271
									if v274&v263 != 0 {
										v259 = v272
										v260 = v274
										continue
									} else {
										break
									}
									break
								}
								v281 = v272
							} else {
								v281 = v253 + int32(1)
							}
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v220)
							v281 = v234
						}
					}
					v286 = v151 + v220 + (v281 + int32(1))
					v288 = v24 + int32(6)
					v289 = int32(0)
					if v288 == v289 {
						v294 = int32(1)
						if base.Ui32(v286) < base.Ui32(int32(128)) {
							v346 = v294
						} else {
							v305 = v294
							v306 = v289
							if base.Ui32(int32(16777215)) < base.Ui32(v286) {
								v318 = int32(4)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v286) {
									v318 = int32(3)
								} else {
									if base.Ui32(v286) < base.Ui32(int32(256)) {
										v317 = int32(1)
									} else {
										v317 = int32(2)
									}
									v318 = v317
								}
							}
							if v288 != 0 {
								v320 = v318 | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))) = uint8(v320)
								v324 = v305
								v325 = v318
								for {
									v328 = int32(255)
									v334 = int32(base.Ui32(v286) >> (uint(v325&v328<<(uint(int32(3))%32)-int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324+v306)), 0, 1))) = uint8(v334)
									v336 = int32(1)
									v337 = v324 + v336
									v339 = v325 - v336
									if v339&v328 != 0 {
										v324 = v337
										v325 = v339
										continue
									} else {
										break
									}
									break
								}
								v346 = v337
							} else {
								v346 = v318 + int32(1)
							}
						}
					} else {
						v297 = int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))) = uint8(v297)
						v299 = int32(1)
						v301 = v24 + int32(7)
						if base.Ui32(int32(127)) < base.Ui32(v286) {
							v305 = v299
							v306 = v301
							if base.Ui32(int32(16777215)) < base.Ui32(v286) {
								v318 = int32(4)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v286) {
									v318 = int32(3)
								} else {
									if base.Ui32(v286) < base.Ui32(int32(256)) {
										v317 = int32(1)
									} else {
										v317 = int32(2)
									}
									v318 = v317
								}
							}
							if v288 != 0 {
								v320 = v318 | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))) = uint8(v320)
								v324 = v305
								v325 = v318
								for {
									v328 = int32(255)
									v334 = int32(base.Ui32(v286) >> (uint(v325&v328<<(uint(int32(3))%32)-int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324+v306)), 0, 1))) = uint8(v334)
									v336 = int32(1)
									v337 = v324 + v336
									v339 = v325 - v336
									if v339&v328 != 0 {
										v324 = v337
										v325 = v339
										continue
									} else {
										break
									}
									break
								}
								v346 = v337
							} else {
								v346 = v318 + int32(1)
							}
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))) = uint8(v286)
							v346 = v299
						}
					}
					v351 = v346 + int32(1) + v286
					v353 = v24 + int32(6)
					if base.Ui32(v351) <= base.Ui32(int32(127)) {
						if v353 == int32(0) {
							v402 = int32(1)
							v410 = v402
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))) = uint8(v351)
							v410 = int32(1)
						}
					} else {
						if base.Ui32(int32(16777215)) < base.Ui32(v351) {
							v374 = int32(4)
						} else {
							if base.Ui32(int32(65535)) < base.Ui32(v351) {
								v374 = int32(3)
							} else {
								if base.Ui32(v351) < base.Ui32(int32(256)) {
									v373 = int32(1)
								} else {
									v373 = int32(2)
								}
								v374 = v373
							}
						}
						if v353 == int32(0) {
							v410 = v374 + int32(1)
						} else {
							v378 = v374 | int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))) = uint8(v378)
							v383 = int32(1)
							v384 = v374
							for {
								v386 = int32(255)
								v392 = int32(base.Ui32(v351) >> (uint(v384&v386<<(uint(int32(3))%32)-int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+v383)), 0, 1))) = uint8(v392)
								v394 = int32(1)
								v395 = v383 + v394
								v397 = v384 - v394
								if v397&v386 != 0 {
									v383 = v395
									v384 = v397
									continue
								} else {
									break
								}
								break
							}
							v402 = v395
							v410 = v402
						}
					}
					v414 = v410 + (v126 + int32(1)) + v351 + int32(10)
					if l2 == int32(0) {
						v418 = v24 + int32(6)
						v419 = int32(0)
						if v418 == v419 {
							v424 = int32(1)
							if base.Ui32(v414) < base.Ui32(int32(128)) {
								v476 = v424
							} else {
								v435 = v424
								v436 = v419
								if base.Ui32(int32(16777215)) < base.Ui32(v414) {
									v448 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v414) {
										v448 = int32(3)
									} else {
										if base.Ui32(v414) < base.Ui32(int32(256)) {
											v447 = int32(1)
										} else {
											v447 = int32(2)
										}
										v448 = v447
									}
								}
								if v418 != 0 {
									v450 = v448 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 1))) = uint8(v450)
									v454 = v435
									v455 = v448
									for {
										v458 = int32(255)
										v464 = int32(base.Ui32(v414) >> (uint(v455&v458<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v436)), 0, 1))) = uint8(v464)
										v466 = int32(1)
										v467 = v454 + v466
										v469 = v455 - v466
										if v469&v458 != 0 {
											v454 = v467
											v455 = v469
											continue
										} else {
											break
										}
										break
									}
									v476 = v467
								} else {
									v476 = v448 + int32(1)
								}
							}
						} else {
							v427 = int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 1))) = uint8(v427)
							v429 = int32(1)
							v431 = v24 + int32(7)
							if base.Ui32(int32(127)) < base.Ui32(v414) {
								v435 = v429
								v436 = v431
								if base.Ui32(int32(16777215)) < base.Ui32(v414) {
									v448 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v414) {
										v448 = int32(3)
									} else {
										if base.Ui32(v414) < base.Ui32(int32(256)) {
											v447 = int32(1)
										} else {
											v447 = int32(2)
										}
										v448 = v447
									}
								}
								if v418 != 0 {
									v450 = v448 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 1))) = uint8(v450)
									v454 = v435
									v455 = v448
									for {
										v458 = int32(255)
										v464 = int32(base.Ui32(v414) >> (uint(v455&v458<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v436)), 0, 1))) = uint8(v464)
										v466 = int32(1)
										v467 = v454 + v466
										v469 = v455 - v466
										if v469&v458 != 0 {
											v454 = v467
											v455 = v469
											continue
										} else {
											break
										}
										break
									}
									v476 = v467
								} else {
									v476 = v448 + int32(1)
								}
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))) = uint8(v414)
								v476 = v429
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v476 + int32(1) + v414
						v1621 = int32(-202)
						m.G0 = v24 + int32(16)
						return v1621
					} else {
						v484 = int32(-132)
						v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v487 = v24 + int32(6)
						v488 = int32(0)
						if v487 == v488 {
							v493 = int32(1)
							if base.Ui32(v414) < base.Ui32(int32(128)) {
								v545 = v493
							} else {
								v504 = v493
								v505 = v488
								if base.Ui32(int32(16777215)) < base.Ui32(v414) {
									v517 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v414) {
										v517 = int32(3)
									} else {
										if base.Ui32(v414) < base.Ui32(int32(256)) {
											v516 = int32(1)
										} else {
											v516 = int32(2)
										}
										v517 = v516
									}
								}
								if v487 != 0 {
									v519 = v517 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 1))) = uint8(v519)
									v523 = v504
									v524 = v517
									for {
										v527 = int32(255)
										v533 = int32(base.Ui32(v414) >> (uint(v524&v527<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523+v505)), 0, 1))) = uint8(v533)
										v535 = int32(1)
										v536 = v523 + v535
										v538 = v524 - v535
										if v538&v527 != 0 {
											v523 = v536
											v524 = v538
											continue
										} else {
											break
										}
										break
									}
									v545 = v536
								} else {
									v545 = v517 + int32(1)
								}
							}
						} else {
							v496 = int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 1))) = uint8(v496)
							v498 = int32(1)
							v500 = v24 + int32(7)
							if base.Ui32(int32(127)) < base.Ui32(v414) {
								v504 = v498
								v505 = v500
								if base.Ui32(int32(16777215)) < base.Ui32(v414) {
									v517 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v414) {
										v517 = int32(3)
									} else {
										if base.Ui32(v414) < base.Ui32(int32(256)) {
											v516 = int32(1)
										} else {
											v516 = int32(2)
										}
										v517 = v516
									}
								}
								if v487 != 0 {
									v519 = v517 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 1))) = uint8(v519)
									v523 = v504
									v524 = v517
									for {
										v527 = int32(255)
										v533 = int32(base.Ui32(v414) >> (uint(v524&v527<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523+v505)), 0, 1))) = uint8(v533)
										v535 = int32(1)
										v536 = v523 + v535
										v538 = v524 - v535
										if v538&v527 != 0 {
											v523 = v536
											v524 = v538
											continue
										} else {
											break
										}
										break
									}
									v545 = v536
								} else {
									v545 = v517 + int32(1)
								}
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 1))) = uint8(v414)
								v545 = v498
							}
						}
						if base.Ui32(v485) < base.Ui32(v545+int32(1)+v414) {
							v1621 = v484
							m.G0 = v24 + int32(16)
							return v1621
						} else {
							v552 = int32(9)
							v553 = int32(0)
							if l2 == v553 {
								v558 = int32(1)
								if base.Ui32(v414) < base.Ui32(int32(128)) {
									v610 = v558
								} else {
									v569 = v558
									v570 = v553
									if base.Ui32(int32(16777215)) < base.Ui32(v414) {
										v582 = int32(4)
									} else {
										if base.Ui32(int32(65535)) < base.Ui32(v414) {
											v582 = int32(3)
										} else {
											if base.Ui32(v414) < base.Ui32(int32(256)) {
												v581 = int32(1)
											} else {
												v581 = int32(2)
											}
											v582 = v581
										}
									}
									if l2 != 0 {
										v584 = v582 | int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 1))) = uint8(v584)
										v588 = v569
										v589 = v582
										for {
											v592 = int32(255)
											v598 = int32(base.Ui32(v414) >> (uint(v589&v592<<(uint(int32(3))%32)-int32(8)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588+v570)), 0, 1))) = uint8(v598)
											v600 = int32(1)
											v601 = v588 + v600
											v603 = v589 - v600
											if v603&v592 != 0 {
												v588 = v601
												v589 = v603
												continue
											} else {
												break
											}
											break
										}
										v610 = v601
									} else {
										v610 = v582 + int32(1)
									}
								}
							} else {
								v561 = int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v561)
								v563 = int32(1)
								v565 = l2 + v563
								if base.Ui32(int32(127)) < base.Ui32(v414) {
									v569 = v563
									v570 = v565
									if base.Ui32(int32(16777215)) < base.Ui32(v414) {
										v582 = int32(4)
									} else {
										if base.Ui32(int32(65535)) < base.Ui32(v414) {
											v582 = int32(3)
										} else {
											if base.Ui32(v414) < base.Ui32(int32(256)) {
												v581 = int32(1)
											} else {
												v581 = int32(2)
											}
											v582 = v581
										}
									}
									if l2 != 0 {
										v584 = v582 | int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 1))) = uint8(v584)
										v588 = v569
										v589 = v582
										for {
											v592 = int32(255)
											v598 = int32(base.Ui32(v414) >> (uint(v589&v592<<(uint(int32(3))%32)-int32(8)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588+v570)), 0, 1))) = uint8(v598)
											v600 = int32(1)
											v601 = v588 + v600
											v603 = v589 - v600
											if v603&v592 != 0 {
												v588 = v601
												v589 = v603
												continue
											} else {
												break
											}
											break
										}
										v610 = v601
									} else {
										v610 = v582 + int32(1)
									}
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 1))) = uint8(v414)
									v610 = v563
								}
							}
							v614 = v610 + int32(1)
							v615 = v614 + l2
							if v615 == int32(0) {
								v673 = int32(1)
							} else {
								v624 = int32(6)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 0, 1))) = uint8(v624)
								v626 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615+v626)), 0, 1))) = uint8(v552)
								v673 = v626
							}
							v678 = v673 + int32(1) + v614
							v680 = v678 + int32(9)
							v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							if base.Ui32(v681) < base.Ui32(v680) {
								v1621 = v484
								m.G0 = v24 + int32(16)
								return v1621
							} else {
								v683 = l2 + v678
								v684 = int32(15986381)
								v685 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15986381, 8, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 8, 1))) = uint8(v685)
								v687 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15986381, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 8))) = v687
								v690 = v678 + int32(10)
								v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								if base.Ui32(v691) < base.Ui32(v690) {
									v1621 = v484
									m.G0 = v24 + int32(16)
									return v1621
								} else {
									v694 = int32(160)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v680)), 0, 1))) = uint8(v694)
									v696 = int32(0)
									v697 = l2 + v690
									if base.Ui32(v351) <= base.Ui32(int32(127)) {
										if v697 == int32(0) {
											v746 = int32(1)
											v754 = v746
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 1))) = uint8(v351)
											v754 = int32(1)
										}
									} else {
										if base.Ui32(int32(16777215)) < base.Ui32(v351) {
											v718 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v351) {
												v718 = int32(3)
											} else {
												if base.Ui32(v351) < base.Ui32(int32(256)) {
													v717 = int32(1)
												} else {
													v717 = int32(2)
												}
												v718 = v717
											}
										}
										if v697 == int32(0) {
											v754 = v718 + int32(1)
										} else {
											v722 = v718 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 1))) = uint8(v722)
											v727 = int32(1)
											v728 = v718
											for {
												v730 = int32(255)
												v736 = int32(base.Ui32(v351) >> (uint(v728&v730<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697+v727)), 0, 1))) = uint8(v736)
												v738 = int32(1)
												v739 = v727 + v738
												v741 = v728 - v738
												if v741&v730 != 0 {
													v727 = v739
													v728 = v741
													continue
												} else {
													break
												}
												break
											}
											v746 = v739
											v754 = v746
										}
									}
									v755 = v754 + v690
									v756 = v755 + l2
									v757 = int32(0)
									if v756 == v757 {
										v762 = int32(1)
										if base.Ui32(v286) < base.Ui32(int32(128)) {
											v814 = v762
										} else {
											v773 = v762
											v774 = v757
											if base.Ui32(int32(16777215)) < base.Ui32(v286) {
												v786 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v286) {
													v786 = int32(3)
												} else {
													if base.Ui32(v286) < base.Ui32(int32(256)) {
														v785 = int32(1)
													} else {
														v785 = int32(2)
													}
													v786 = v785
												}
											}
											if v756 != 0 {
												v788 = v786 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 1))) = uint8(v788)
												v792 = v773
												v793 = v786
												for {
													v796 = int32(255)
													v802 = int32(base.Ui32(v286) >> (uint(v793&v796<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792+v774)), 0, 1))) = uint8(v802)
													v804 = int32(1)
													v805 = v792 + v804
													v807 = v793 - v804
													if v807&v796 != 0 {
														v792 = v805
														v793 = v807
														continue
													} else {
														break
													}
													break
												}
												v814 = v805
											} else {
												v814 = v786 + int32(1)
											}
										}
									} else {
										v765 = int32(48)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 0, 1))) = uint8(v765)
										v767 = int32(1)
										v769 = v756 + v767
										if base.Ui32(int32(127)) < base.Ui32(v286) {
											v773 = v767
											v774 = v769
											if base.Ui32(int32(16777215)) < base.Ui32(v286) {
												v786 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v286) {
													v786 = int32(3)
												} else {
													if base.Ui32(v286) < base.Ui32(int32(256)) {
														v785 = int32(1)
													} else {
														v785 = int32(2)
													}
													v786 = v785
												}
											}
											if v756 != 0 {
												v788 = v786 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 1))) = uint8(v788)
												v792 = v773
												v793 = v786
												for {
													v796 = int32(255)
													v802 = int32(base.Ui32(v286) >> (uint(v793&v796<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792+v774)), 0, 1))) = uint8(v802)
													v804 = int32(1)
													v805 = v792 + v804
													v807 = v793 - v804
													if v807&v796 != 0 {
														v792 = v805
														v793 = v807
														continue
													} else {
														break
													}
													break
												}
												v814 = v805
											} else {
												v814 = v786 + int32(1)
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 1))) = uint8(v286)
											v814 = v767
										}
									}
									v819 = v814 + int32(1) + v755
									v820 = l2 + v819
									if v820 == int32(0) {
										v838 = int32(-173)
									} else {
										v830 = int32(0) + v820
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 2, 1))) = uint8(v696)
										v832 = int32(258)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 0, 2))) = uint16(v832)
										v838 = int32(3)
									}
									v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
									v840 = F_wolfSSL_Malloc(m, v839)
									mBase = m.M
									v841 = m.ExcPending
									if v841 != 0 {
										return int32(0)
									} else {
										if v840 == int32(0) {
											v1621 = int32(-125)
											m.G0 = v24 + int32(16)
											return v1621
										} else {
											v847 = int32(0)
											v849 = F_EncryptContent(m, l4, v6, v840, v24+int32(12), l7, l8, v40, v44, v50, v847, v847, l9, v56, l1, l0)
											mBase = m.M
											v850 = m.ExcPending
											if v850 != 0 {
												return int32(0)
											} else {
												if v849 < int32(0) {
													F_wolfSSL_Free(m, v840)
													mBase = m.M
													v854 = m.ExcPending
													if v854 != 0 {
														return int32(0)
													} else {
														v1621 = v849
														m.G0 = v24 + int32(16)
														return v1621
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v849
													v856 = int32(9)
													v858 = v849 + int32(11)
													v859 = v819 + v838
													v860 = l2 + v859
													v861 = int32(0)
													if v860 == v861 {
														v866 = int32(1)
														if base.Ui32(v858) < base.Ui32(int32(128)) {
															v918 = v866
														} else {
															v877 = v866
															v878 = v861
															if base.Ui32(int32(16777215)) < base.Ui32(v858) {
																v890 = int32(4)
															} else {
																if base.Ui32(int32(65535)) < base.Ui32(v858) {
																	v890 = int32(3)
																} else {
																	if base.Ui32(v858) < base.Ui32(int32(256)) {
																		v889 = int32(1)
																	} else {
																		v889 = int32(2)
																	}
																	v890 = v889
																}
															}
															if v860 != 0 {
																v892 = v890 | int32(128)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 0, 1))) = uint8(v892)
																v896 = v877
																v897 = v890
																for {
																	v900 = int32(255)
																	v906 = int32(base.Ui32(v858) >> (uint(v897&v900<<(uint(int32(3))%32)-int32(8)) % 32))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896+v878)), 0, 1))) = uint8(v906)
																	v908 = int32(1)
																	v909 = v896 + v908
																	v911 = v897 - v908
																	if v911&v900 != 0 {
																		v896 = v909
																		v897 = v911
																		continue
																	} else {
																		break
																	}
																	break
																}
																v918 = v909
															} else {
																v918 = v890 + int32(1)
															}
														}
													} else {
														v869 = int32(48)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860)), 0, 1))) = uint8(v869)
														v871 = int32(1)
														v873 = v860 + v871
														if base.Ui32(int32(127)) < base.Ui32(v858) {
															v877 = v871
															v878 = v873
															if base.Ui32(int32(16777215)) < base.Ui32(v858) {
																v890 = int32(4)
															} else {
																if base.Ui32(int32(65535)) < base.Ui32(v858) {
																	v890 = int32(3)
																} else {
																	if base.Ui32(v858) < base.Ui32(int32(256)) {
																		v889 = int32(1)
																	} else {
																		v889 = int32(2)
																	}
																	v890 = v889
																}
															}
															if v860 != 0 {
																v892 = v890 | int32(128)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 0, 1))) = uint8(v892)
																v896 = v877
																v897 = v890
																for {
																	v900 = int32(255)
																	v906 = int32(base.Ui32(v858) >> (uint(v897&v900<<(uint(int32(3))%32)-int32(8)) % 32))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896+v878)), 0, 1))) = uint8(v906)
																	v908 = int32(1)
																	v909 = v896 + v908
																	v911 = v897 - v908
																	if v911&v900 != 0 {
																		v896 = v909
																		v897 = v911
																		continue
																	} else {
																		break
																	}
																	break
																}
																v918 = v909
															} else {
																v918 = v890 + int32(1)
															}
														} else {
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 0, 1))) = uint8(v858)
															v918 = v871
														}
													}
													v923 = v918 + int32(1) + v859
													v924 = v923 + l2
													if v924 == int32(0) {
														v982 = int32(1)
													} else {
														v933 = int32(6)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 0, 1))) = uint8(v933)
														v935 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924+v935)), 0, 1))) = uint8(v856)
														v982 = v935
													}
													v987 = v982 + int32(1) + v923
													v989 = v987 + int32(9)
													v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
													if base.Ui32(v990) < base.Ui32(v989) {
														F_wolfSSL_Free(m, v840)
														mBase = m.M
														v1613 = m.ExcPending
														if v1613 != 0 {
															return int32(0)
														} else {
															v1621 = int32(-132)
															m.G0 = v24 + int32(16)
															return v1621
														}
													} else {
														v992 = l2 + v987
														v993 = int32(15986350)
														v994 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15986350, 8, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 8, 1))) = uint8(v994)
														v996 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15986350, 0, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 8))) = v996
														v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
														v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
														if base.Ui32(v998) < base.Ui32(v999+v989) {
															F_wolfSSL_Free(m, v840)
															mBase = m.M
															v1613 = m.ExcPending
															if v1613 != 0 {
																return int32(0)
															} else {
																v1621 = int32(-132)
																m.G0 = v24 + int32(16)
																return v1621
															}
														} else {
															if v999 != 0 {
																base.MemoryCopy(m, l2+v989, v840, v999)
															} else {
															}
															F_wolfSSL_Free(m, v840)
															mBase = m.M
															v1005 = m.ExcPending
															if v1005 != 0 {
																return int32(0)
															} else {
																v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
																v1621 = v1006 + v989
																m.G0 = v24 + int32(16)
																return v1621
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v1008 = int32(9)
		v1010 = v24 + int32(6)
		if v1010 == int32(0) {
			v1068 = int32(1)
		} else {
			v1019 = int32(6)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 0, 1))) = uint8(v1019)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(7))), 0, 1))) = uint8(v1008)
			v1068 = int32(1)
		}
		v1074 = v24 + int32(6)
		v1075 = int32(0)
		if v1074 == v1075 {
			v1080 = int32(1)
			if base.Ui32(v6) < base.Ui32(int32(128)) {
				v1132 = v1080
			} else {
				v1091 = v1080
				v1092 = v1075
				if base.Ui32(int32(16777215)) < base.Ui32(v6) {
					v1104 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v6) {
						v1104 = int32(3)
					} else {
						if base.Ui32(v6) < base.Ui32(int32(256)) {
							v1103 = int32(1)
						} else {
							v1103 = int32(2)
						}
						v1104 = v1103
					}
				}
				if v1074 != 0 {
					v1106 = v1104 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 0, 1))) = uint8(v1106)
					v1110 = v1091
					v1111 = v1104
					for {
						v1114 = int32(255)
						v1120 = int32(base.Ui32(v6) >> (uint(v1111&v1114<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110+v1092)), 0, 1))) = uint8(v1120)
						v1122 = int32(1)
						v1123 = v1110 + v1122
						v1125 = v1111 - v1122
						if v1125&v1114 != 0 {
							v1110 = v1123
							v1111 = v1125
							continue
						} else {
							break
						}
						break
					}
					v1132 = v1123
				} else {
					v1132 = v1104 + int32(1)
				}
			}
		} else {
			v1083 = int32(4)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 0, 1))) = uint8(v1083)
			v1085 = int32(1)
			v1087 = v24 + int32(7)
			if base.Ui32(int32(127)) < base.Ui32(v6) {
				v1091 = v1085
				v1092 = v1087
				if base.Ui32(int32(16777215)) < base.Ui32(v6) {
					v1104 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v6) {
						v1104 = int32(3)
					} else {
						if base.Ui32(v6) < base.Ui32(int32(256)) {
							v1103 = int32(1)
						} else {
							v1103 = int32(2)
						}
						v1104 = v1103
					}
				}
				if v1074 != 0 {
					v1106 = v1104 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 0, 1))) = uint8(v1106)
					v1110 = v1091
					v1111 = v1104
					for {
						v1114 = int32(255)
						v1120 = int32(base.Ui32(v6) >> (uint(v1111&v1114<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110+v1092)), 0, 1))) = uint8(v1120)
						v1122 = int32(1)
						v1123 = v1110 + v1122
						v1125 = v1111 - v1122
						if v1125&v1114 != 0 {
							v1110 = v1123
							v1111 = v1125
							continue
						} else {
							break
						}
						break
					}
					v1132 = v1123
				} else {
					v1132 = v1104 + int32(1)
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 0, 1))) = uint8(v6)
				v1132 = v1085
			}
		}
		v1137 = v1132 + int32(1) + v6
		v1139 = v24 + int32(6)
		if base.Ui32(v1137) <= base.Ui32(int32(127)) {
			if v1139 == int32(0) {
				v1188 = int32(1)
				v1196 = v1188
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 1))) = uint8(v1137)
				v1196 = int32(1)
			}
		} else {
			if base.Ui32(int32(16777215)) < base.Ui32(v1137) {
				v1160 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v1137) {
					v1160 = int32(3)
				} else {
					if base.Ui32(v1137) < base.Ui32(int32(256)) {
						v1159 = int32(1)
					} else {
						v1159 = int32(2)
					}
					v1160 = v1159
				}
			}
			if v1139 == int32(0) {
				v1196 = v1160 + int32(1)
			} else {
				v1164 = v1160 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 1))) = uint8(v1164)
				v1169 = int32(1)
				v1170 = v1160
				for {
					v1172 = int32(255)
					v1178 = int32(base.Ui32(v1137) >> (uint(v1170&v1172<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139+v1169)), 0, 1))) = uint8(v1178)
					v1180 = int32(1)
					v1181 = v1169 + v1180
					v1183 = v1170 - v1180
					if v1183&v1172 != 0 {
						v1169 = v1181
						v1170 = v1183
						continue
					} else {
						break
					}
					break
				}
				v1188 = v1181
				v1196 = v1188
			}
		}
		v1200 = v1068 + int32(1) + v1196 + v1137 + int32(10)
		if l2 == int32(0) {
			v1204 = v24 + int32(6)
			v1205 = int32(0)
			if v1204 == v1205 {
				v1210 = int32(1)
				if base.Ui32(v1200) < base.Ui32(int32(128)) {
					v1262 = v1210
				} else {
					v1221 = v1210
					v1222 = v1205
					if base.Ui32(int32(16777215)) < base.Ui32(v1200) {
						v1234 = int32(4)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v1200) {
							v1234 = int32(3)
						} else {
							if base.Ui32(v1200) < base.Ui32(int32(256)) {
								v1233 = int32(1)
							} else {
								v1233 = int32(2)
							}
							v1234 = v1233
						}
					}
					if v1204 != 0 {
						v1236 = v1234 | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222)), 0, 1))) = uint8(v1236)
						v1240 = v1221
						v1241 = v1234
						for {
							v1244 = int32(255)
							v1250 = int32(base.Ui32(v1200) >> (uint(v1241&v1244<<(uint(int32(3))%32)-int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240+v1222)), 0, 1))) = uint8(v1250)
							v1252 = int32(1)
							v1253 = v1240 + v1252
							v1255 = v1241 - v1252
							if v1255&v1244 != 0 {
								v1240 = v1253
								v1241 = v1255
								continue
							} else {
								break
							}
							break
						}
						v1262 = v1253
					} else {
						v1262 = v1234 + int32(1)
					}
				}
			} else {
				v1213 = int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1204)), 0, 1))) = uint8(v1213)
				v1215 = int32(1)
				v1217 = v24 + int32(7)
				if base.Ui32(int32(127)) < base.Ui32(v1200) {
					v1221 = v1215
					v1222 = v1217
					if base.Ui32(int32(16777215)) < base.Ui32(v1200) {
						v1234 = int32(4)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v1200) {
							v1234 = int32(3)
						} else {
							if base.Ui32(v1200) < base.Ui32(int32(256)) {
								v1233 = int32(1)
							} else {
								v1233 = int32(2)
							}
							v1234 = v1233
						}
					}
					if v1204 != 0 {
						v1236 = v1234 | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222)), 0, 1))) = uint8(v1236)
						v1240 = v1221
						v1241 = v1234
						for {
							v1244 = int32(255)
							v1250 = int32(base.Ui32(v1200) >> (uint(v1241&v1244<<(uint(int32(3))%32)-int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240+v1222)), 0, 1))) = uint8(v1250)
							v1252 = int32(1)
							v1253 = v1240 + v1252
							v1255 = v1241 - v1252
							if v1255&v1244 != 0 {
								v1240 = v1253
								v1241 = v1255
								continue
							} else {
								break
							}
							break
						}
						v1262 = v1253
					} else {
						v1262 = v1234 + int32(1)
					}
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1217)), 0, 1))) = uint8(v1200)
					v1262 = v1215
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v1262 + int32(1) + v1200
			v1621 = int32(-202)
		} else {
			v1270 = int32(-132)
			v1271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v1273 = v24 + int32(6)
			v1274 = int32(0)
			if v1273 == v1274 {
				v1279 = int32(1)
				if base.Ui32(v1200) < base.Ui32(int32(128)) {
					v1331 = v1279
				} else {
					v1290 = v1279
					v1291 = v1274
					if base.Ui32(int32(16777215)) < base.Ui32(v1200) {
						v1303 = int32(4)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v1200) {
							v1303 = int32(3)
						} else {
							if base.Ui32(v1200) < base.Ui32(int32(256)) {
								v1302 = int32(1)
							} else {
								v1302 = int32(2)
							}
							v1303 = v1302
						}
					}
					if v1273 != 0 {
						v1305 = v1303 | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291)), 0, 1))) = uint8(v1305)
						v1309 = v1290
						v1310 = v1303
						for {
							v1313 = int32(255)
							v1319 = int32(base.Ui32(v1200) >> (uint(v1310&v1313<<(uint(int32(3))%32)-int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1309+v1291)), 0, 1))) = uint8(v1319)
							v1321 = int32(1)
							v1322 = v1309 + v1321
							v1324 = v1310 - v1321
							if v1324&v1313 != 0 {
								v1309 = v1322
								v1310 = v1324
								continue
							} else {
								break
							}
							break
						}
						v1331 = v1322
					} else {
						v1331 = v1303 + int32(1)
					}
				}
			} else {
				v1282 = int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 0, 1))) = uint8(v1282)
				v1284 = int32(1)
				v1286 = v24 + int32(7)
				if base.Ui32(int32(127)) < base.Ui32(v1200) {
					v1290 = v1284
					v1291 = v1286
					if base.Ui32(int32(16777215)) < base.Ui32(v1200) {
						v1303 = int32(4)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v1200) {
							v1303 = int32(3)
						} else {
							if base.Ui32(v1200) < base.Ui32(int32(256)) {
								v1302 = int32(1)
							} else {
								v1302 = int32(2)
							}
							v1303 = v1302
						}
					}
					if v1273 != 0 {
						v1305 = v1303 | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291)), 0, 1))) = uint8(v1305)
						v1309 = v1290
						v1310 = v1303
						for {
							v1313 = int32(255)
							v1319 = int32(base.Ui32(v1200) >> (uint(v1310&v1313<<(uint(int32(3))%32)-int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1309+v1291)), 0, 1))) = uint8(v1319)
							v1321 = int32(1)
							v1322 = v1309 + v1321
							v1324 = v1310 - v1321
							if v1324&v1313 != 0 {
								v1309 = v1322
								v1310 = v1324
								continue
							} else {
								break
							}
							break
						}
						v1331 = v1322
					} else {
						v1331 = v1303 + int32(1)
					}
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 0, 1))) = uint8(v1200)
					v1331 = v1284
				}
			}
			if base.Ui32(v1271) < base.Ui32(v1331+int32(1)+v1200) {
				v1621 = v1270
			} else {
				v1338 = int32(9)
				v1339 = int32(0)
				if l2 == v1339 {
					v1344 = int32(1)
					if base.Ui32(v1200) < base.Ui32(int32(128)) {
						v1396 = v1344
					} else {
						v1355 = v1344
						v1356 = v1339
						if base.Ui32(int32(16777215)) < base.Ui32(v1200) {
							v1368 = int32(4)
						} else {
							if base.Ui32(int32(65535)) < base.Ui32(v1200) {
								v1368 = int32(3)
							} else {
								if base.Ui32(v1200) < base.Ui32(int32(256)) {
									v1367 = int32(1)
								} else {
									v1367 = int32(2)
								}
								v1368 = v1367
							}
						}
						if l2 != 0 {
							v1370 = v1368 | int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1356)), 0, 1))) = uint8(v1370)
							v1374 = v1355
							v1375 = v1368
							for {
								v1378 = int32(255)
								v1384 = int32(base.Ui32(v1200) >> (uint(v1375&v1378<<(uint(int32(3))%32)-int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374+v1356)), 0, 1))) = uint8(v1384)
								v1386 = int32(1)
								v1387 = v1374 + v1386
								v1389 = v1375 - v1386
								if v1389&v1378 != 0 {
									v1374 = v1387
									v1375 = v1389
									continue
								} else {
									break
								}
								break
							}
							v1396 = v1387
						} else {
							v1396 = v1368 + int32(1)
						}
					}
				} else {
					v1347 = int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v1347)
					v1349 = int32(1)
					v1351 = l2 + v1349
					if base.Ui32(int32(127)) < base.Ui32(v1200) {
						v1355 = v1349
						v1356 = v1351
						if base.Ui32(int32(16777215)) < base.Ui32(v1200) {
							v1368 = int32(4)
						} else {
							if base.Ui32(int32(65535)) < base.Ui32(v1200) {
								v1368 = int32(3)
							} else {
								if base.Ui32(v1200) < base.Ui32(int32(256)) {
									v1367 = int32(1)
								} else {
									v1367 = int32(2)
								}
								v1368 = v1367
							}
						}
						if l2 != 0 {
							v1370 = v1368 | int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1356)), 0, 1))) = uint8(v1370)
							v1374 = v1355
							v1375 = v1368
							for {
								v1378 = int32(255)
								v1384 = int32(base.Ui32(v1200) >> (uint(v1375&v1378<<(uint(int32(3))%32)-int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374+v1356)), 0, 1))) = uint8(v1384)
								v1386 = int32(1)
								v1387 = v1374 + v1386
								v1389 = v1375 - v1386
								if v1389&v1378 != 0 {
									v1374 = v1387
									v1375 = v1389
									continue
								} else {
									break
								}
								break
							}
							v1396 = v1387
						} else {
							v1396 = v1368 + int32(1)
						}
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 0, 1))) = uint8(v1200)
						v1396 = v1349
					}
				}
				v1400 = v1396 + int32(1)
				v1401 = v1400 + l2
				if v1401 == int32(0) {
					v1459 = int32(1)
				} else {
					v1410 = int32(6)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 0, 1))) = uint8(v1410)
					v1412 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401+v1412)), 0, 1))) = uint8(v1338)
					v1459 = v1412
				}
				v1464 = v1459 + int32(1) + v1400
				v1466 = v1464 + int32(9)
				v1467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				if base.Ui32(v1467) < base.Ui32(v1466) {
					v1621 = v1270
				} else {
					v1469 = l2 + v1464
					v1470 = int32(15986350)
					v1471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15986350, 8, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469)), 8, 1))) = uint8(v1471)
					v1473 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15986350, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469)), 0, 8))) = v1473
					v1476 = v1464 + int32(10)
					v1477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					if base.Ui32(v1477) < base.Ui32(v1476) {
						v1621 = v1270
					} else {
						v1480 = int32(160)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1466)), 0, 1))) = uint8(v1480)
						v1482 = l2 + v1476
						if base.Ui32(v1137) <= base.Ui32(int32(127)) {
							if v1482 == int32(0) {
								v1531 = int32(1)
								v1539 = v1531
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 0, 1))) = uint8(v1137)
								v1539 = int32(1)
							}
						} else {
							if base.Ui32(int32(16777215)) < base.Ui32(v1137) {
								v1503 = int32(4)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v1137) {
									v1503 = int32(3)
								} else {
									if base.Ui32(v1137) < base.Ui32(int32(256)) {
										v1502 = int32(1)
									} else {
										v1502 = int32(2)
									}
									v1503 = v1502
								}
							}
							if v1482 == int32(0) {
								v1539 = v1503 + int32(1)
							} else {
								v1507 = v1503 | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 0, 1))) = uint8(v1507)
								v1512 = int32(1)
								v1513 = v1503
								for {
									v1515 = int32(255)
									v1521 = int32(base.Ui32(v1137) >> (uint(v1513&v1515<<(uint(int32(3))%32)-int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482+v1512)), 0, 1))) = uint8(v1521)
									v1523 = int32(1)
									v1524 = v1512 + v1523
									v1526 = v1513 - v1523
									if v1526&v1515 != 0 {
										v1512 = v1524
										v1513 = v1526
										continue
									} else {
										break
									}
									break
								}
								v1531 = v1524
								v1539 = v1531
							}
						}
						v1540 = v1539 + v1476
						v1541 = v1540 + l2
						v1542 = int32(0)
						if v1541 == v1542 {
							v1547 = int32(1)
							if base.Ui32(v6) < base.Ui32(int32(128)) {
								v1599 = v1547
							} else {
								v1558 = v1547
								v1559 = v1542
								if base.Ui32(int32(16777215)) < base.Ui32(v6) {
									v1571 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v6) {
										v1571 = int32(3)
									} else {
										if base.Ui32(v6) < base.Ui32(int32(256)) {
											v1570 = int32(1)
										} else {
											v1570 = int32(2)
										}
										v1571 = v1570
									}
								}
								if v1541 != 0 {
									v1573 = v1571 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1559)), 0, 1))) = uint8(v1573)
									v1577 = v1558
									v1578 = v1571
									for {
										v1581 = int32(255)
										v1587 = int32(base.Ui32(v6) >> (uint(v1578&v1581<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1577+v1559)), 0, 1))) = uint8(v1587)
										v1589 = int32(1)
										v1590 = v1577 + v1589
										v1592 = v1578 - v1589
										if v1592&v1581 != 0 {
											v1577 = v1590
											v1578 = v1592
											continue
										} else {
											break
										}
										break
									}
									v1599 = v1590
								} else {
									v1599 = v1571 + int32(1)
								}
							}
						} else {
							v1550 = int32(4)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1541)), 0, 1))) = uint8(v1550)
							v1552 = int32(1)
							v1554 = v1541 + v1552
							if base.Ui32(int32(127)) < base.Ui32(v6) {
								v1558 = v1552
								v1559 = v1554
								if base.Ui32(int32(16777215)) < base.Ui32(v6) {
									v1571 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v6) {
										v1571 = int32(3)
									} else {
										if base.Ui32(v6) < base.Ui32(int32(256)) {
											v1570 = int32(1)
										} else {
											v1570 = int32(2)
										}
										v1571 = v1570
									}
								}
								if v1541 != 0 {
									v1573 = v1571 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1559)), 0, 1))) = uint8(v1573)
									v1577 = v1558
									v1578 = v1571
									for {
										v1581 = int32(255)
										v1587 = int32(base.Ui32(v6) >> (uint(v1578&v1581<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1577+v1559)), 0, 1))) = uint8(v1587)
										v1589 = int32(1)
										v1590 = v1577 + v1589
										v1592 = v1578 - v1589
										if v1592&v1581 != 0 {
											v1577 = v1590
											v1578 = v1592
											continue
										} else {
											break
										}
										break
									}
									v1599 = v1590
								} else {
									v1599 = v1571 + int32(1)
								}
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1554)), 0, 1))) = uint8(v6)
								v1599 = v1552
							}
						}
						v1604 = v1599 + int32(1) + v1540
						v1605 = v1604 + v6
						v1606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						if base.Ui32(v1606) < base.Ui32(v1605) {
							v1621 = v1270
						} else {
							if v6 != 0 {
								base.MemoryCopy(m, l2+v1604, l4, v6)
							} else {
							}
							v1621 = v1605
						}
					}
				}
			}
		}
		m.G0 = v24 + int32(16)
		return v1621
	}
}
func F_wc_PKCS12_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v5 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
	if int32(0) < v6 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v37 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L7:
	;
	v13 = v6 + int32(1)
	goto L10
L8:
	;
	goto L9
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v28 != 0 {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v16
	F_wolfSSL_Free(m, v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	return
L13:
	;
	v20 = int32(1)
	v21 = v13 - v20
	if base.Ui32(v20) < base.Ui32(v21) {
		v13 = v21
		goto L10
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	F_wolfSSL_Free(m, v28)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L12
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	F_wolfSSL_Free(m, v5)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L12
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	goto L6
L20:
	;
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L12
	} else {
		goto L32
	}
L21:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v40 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	F_wolfSSL_Free(m, v40)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L12
	} else {
		goto L25
	}
L23:
	;
	v44 = v37
	goto L24
L24:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	if v45 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v44 = v43
	goto L24
L26:
	;
	F_wolfSSL_Free(m, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L12
	} else {
		goto L29
	}
L27:
	;
	v51 = v44
	goto L28
L28:
	;
	F_wolfSSL_Free(m, v51)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L12
	} else {
		goto L31
	}
L29:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v48 == int32(0) {
		goto L20
	} else {
		goto L30
	}
L30:
	;
	v51 = v48
	goto L28
L31:
	;
	goto L20
L32:
	;
	goto L3
}
