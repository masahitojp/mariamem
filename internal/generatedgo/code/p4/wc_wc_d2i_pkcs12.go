package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_d2i_PKCS12(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v234, v234__h uint64
	_, _ = v234, v234__h
	var v241 int32
	_ = v241
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v548 int32
	_ = v548
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v589 int32
	_ = v589
	var v593 int32
	_ = v593
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v614 int32
	_ = v614
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v667 int32
	_ = v667
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v703 int32
	_ = v703
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v715 int32
	_ = v715
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v754 int32
	_ = v754
	var v764 int32
	_ = v764
	var v768 int32
	_ = v768
	var v774 int32
	_ = v774
	var v778 int32
	_ = v778
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v795 int32
	_ = v795
	var v799 int32
	_ = v799
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v820 int32
	_ = v820
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v838 int32
	_ = v838
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v873 int32
	_ = v873
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v885, v885__h uint64
	_, _ = v885, v885__h
	var v886 int32
	_ = v886
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v905 int32
	_ = v905
	var v908 int32
	_ = v908
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v931 int32
	_ = v931
	var v933 int32
	_ = v933
	var v936 int32
	_ = v936
	var v941 int32
	_ = v941
	var v945 int32
	_ = v945
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v960 int32
	_ = v960
	var v963 int32
	_ = v963
	var v965 int32
	_ = v965
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v973 int32
	_ = v973
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v993 int32
	_ = v993
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1013 int32
	_ = v1013
	var v1022 int32
	_ = v1022
	var v1026 int32
	_ = v1026
	var v1032 int32
	_ = v1032
	var v1036 int32
	_ = v1036
	var v1043 int32
	_ = v1043
	var v1046 int32
	_ = v1046
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1064 int32
	_ = v1064
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1071 int32
	_ = v1071
	var v1076 int32
	_ = v1076
	var v1088 int32
	_ = v1088
	var v1091 int32
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1104 int32
	_ = v1104
	var v1107 int32
	_ = v1107
	var v1126 int32
	_ = v1126
	var v1144 int32
	_ = v1144
	var v1147 int32
	_ = v1147
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1165 int32
	_ = v1165
	var v1167 int32
	_ = v1167
	var v1169 int32
	_ = v1169
	var v1172 int32
	_ = v1172
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1185 int32
	_ = v1185
	var v1190 int32
	_ = v1190
	var v1194 int32
	_ = v1194
	var v1198 int32
	_ = v1198
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1209 int32
	_ = v1209
	var v1212 int32
	_ = v1212
	var v1214 int32
	_ = v1214
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1222 int32
	_ = v1222
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1242 int32
	_ = v1242
	var v1244 int32
	_ = v1244
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1247 int32
	_ = v1247
	var v1254 int32
	_ = v1254
	var v1257 int32
	_ = v1257
	var v1262 int32
	_ = v1262
	var v1271 int32
	_ = v1271
	var v1275 int32
	_ = v1275
	var v1281 int32
	_ = v1281
	var v1285 int32
	_ = v1285
	var v1292 int32
	_ = v1292
	var v1295 int32
	_ = v1295
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1307 int32
	_ = v1307
	var v1313 int32
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1320 int32
	_ = v1320
	var v1325 int32
	_ = v1325
	var v1337 int32
	_ = v1337
	var v1340 int32
	_ = v1340
	var v1343 int32
	_ = v1343
	var v1345 int32
	_ = v1345
	var v1353 int32
	_ = v1353
	var v1356 int32
	_ = v1356
	var v1375 int32
	_ = v1375
	var v1393 int32
	_ = v1393
	var v1396 int32
	_ = v1396
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1412 int32
	_ = v1412
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1417 int32
	_ = v1417
	var v1421 int32
	_ = v1421
	var v1424 int32
	_ = v1424
	var v1426 int32
	_ = v1426
	var v1430, v1430__h uint64
	_, _ = v1430, v1430__h
	var v1437 int32
	_ = v1437
	var v1447 int32
	_ = v1447
	var v1450 int32
	_ = v1450
	var v1452 int32
	_ = v1452
	var v1458 int32
	_ = v1458
	var v1460 int32
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1468 int32
	_ = v1468
	var v1472 int32
	_ = v1472
	var v1476 int32
	_ = v1476
	var v1478 int32
	_ = v1478
	var v1482 int32
	_ = v1482
	var v1486 int32
	_ = v1486
	var v1488 int32
	_ = v1488
	var v1493 int32
	_ = v1493
	var v1495 int32
	_ = v1495
	var v1498 int32
	_ = v1498
	var v1509 int32
	_ = v1509
	var v1512 int32
	_ = v1512
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v4
	v22 = int32(-173)
	if l0 == v4 {
		v1512 = v22
		m.G0 = v14 + int32(16)
		return v1512
	} else {
		if l2 == int32(0) {
			v1512 = v22
			m.G0 = v14 + int32(16)
			return v1512
		} else {
			v28 = v14 + int32(12)
			v31 = int32(0)
			v40 = int32(-140)
			if l0 == v31 {
				v218 = v40
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v45 = v43 + int32(1)
				if base.Ui32(l1) < base.Ui32(v45) {
					v218 = v40
				} else {
					v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v43)), 0, 1))))
					if v48 != int32(48) {
						v218 = v40
					} else {
						v52 = v43 + int32(2)
						if base.Ui32(l1) < base.Ui32(v52) {
							v218 = v40
						} else {
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v45)), 0, 1))))
							v56 = base.I32_extend8_s(v55)
							if int32(0) <= v56 {
								v194 = v55
								v196 = v52
								if base.Ui32(l1) < base.Ui32(v194+v196) {
									v218 = v40
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 4))) = v194
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v196
									v218 = v194
								}
							} else {
								v60 = v55 & int32(127)
								if v56 != int32(-128) {
									if v60 == int32(1) {
										v79 = v43 + int32(3)
										if base.Ui32(l1) < base.Ui32(v79) {
											v218 = v40
										} else {
											v81 = int32(128)
											v82 = v79
											v83 = int32(3)
											v84 = v55 & v83
											if base.Ui32(v83) <= base.Ui32(v60-int32(1)) {
												v91 = v55 & int32(124)
												v94 = v43 + v91 + int32(2)
												v99 = v91
												for {
													v109 = v99 - int32(4)
													if v109 != 0 {
														v99 = v109
														continue
													} else {
														break
													}
													break
												}
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v94-int32(4))), 0, 4)))
												v119 = int32(8)
												v123 = int32(base.Ui32((v113^base.I32_rotr(v113, int32(16)))&int32(-16711936))>>(uint(v119)%32)) ^ base.I32_rotr(v113, v119)
												if v84 == int32(0) {
													v165 = v123
												} else {
													v130 = v123
													v132 = v94
													v140 = l0 + v132
													v144 = v130
													v150 = v84
													for {
														v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
														v156 = v153 | v144<<(uint(int32(8))%32)
														v157 = int32(1)
														v160 = v150 - v157
														if v160 != 0 {
															v140 = v140 + v157
															v144 = v156
															v150 = v160
															continue
														} else {
															break
														}
														break
													}
													v165 = v156
												}
											} else {
												v130 = int32(0)
												v132 = v52
												v140 = l0 + v132
												v144 = v130
												v150 = v84
												for {
													v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
													v156 = v153 | v144<<(uint(int32(8))%32)
													v157 = int32(1)
													v160 = v150 - v157
													if v160 != 0 {
														v140 = v140 + v157
														v144 = v156
														v150 = v160
														continue
													} else {
														break
													}
													break
												}
												v165 = v156
											}
											v178 = v165
											v180 = v82
											v183 = v81
											if v178 < int32(0) {
												v218 = v40
											} else {
												if base.Ui32(v178) < base.Ui32(v183) {
													v218 = v40
												} else {
													v194 = v178
													v196 = v180
													if base.Ui32(l1) < base.Ui32(v194+v196) {
														v218 = v40
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 4))) = v194
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v196
														v218 = v194
													}
												}
											}
										}
									} else {
										if base.Ui32(int32(4)) < base.Ui32(v60) {
											v218 = v40
										} else {
											v73 = int32(1) << (uint(v60<<(uint(int32(3))%32)-int32(8)) % 32)
											v74 = v52 + v60
											if base.Ui32(l1) < base.Ui32(v74) {
												v218 = v40
											} else {
												if v60 != 0 {
													v81 = v73
													v82 = v74
													v83 = int32(3)
													v84 = v55 & v83
													if base.Ui32(v83) <= base.Ui32(v60-int32(1)) {
														v91 = v55 & int32(124)
														v94 = v43 + v91 + int32(2)
														v99 = v91
														for {
															v109 = v99 - int32(4)
															if v109 != 0 {
																v99 = v109
																continue
															} else {
																break
															}
															break
														}
														v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v94-int32(4))), 0, 4)))
														v119 = int32(8)
														v123 = int32(base.Ui32((v113^base.I32_rotr(v113, int32(16)))&int32(-16711936))>>(uint(v119)%32)) ^ base.I32_rotr(v113, v119)
														if v84 == int32(0) {
															v165 = v123
														} else {
															v130 = v123
															v132 = v94
															v140 = l0 + v132
															v144 = v130
															v150 = v84
															for {
																v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
																v156 = v153 | v144<<(uint(int32(8))%32)
																v157 = int32(1)
																v160 = v150 - v157
																if v160 != 0 {
																	v140 = v140 + v157
																	v144 = v156
																	v150 = v160
																	continue
																} else {
																	break
																}
																break
															}
															v165 = v156
														}
													} else {
														v130 = int32(0)
														v132 = v52
														v140 = l0 + v132
														v144 = v130
														v150 = v84
														for {
															v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
															v156 = v153 | v144<<(uint(int32(8))%32)
															v157 = int32(1)
															v160 = v150 - v157
															if v160 != 0 {
																v140 = v140 + v157
																v144 = v156
																v150 = v160
																continue
															} else {
																break
															}
															break
														}
														v165 = v156
													}
													v178 = v165
													v180 = v82
													v183 = v81
												} else {
													v178 = int32(0)
													v180 = v52
													v183 = v73
												}
												if v178 < int32(0) {
													v218 = v40
												} else {
													if base.Ui32(v178) < base.Ui32(v183) {
														v218 = v40
													} else {
														v194 = v178
														v196 = v180
														if base.Ui32(l1) < base.Ui32(v194+v196) {
															v218 = v40
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 4))) = v194
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v196
															v218 = v194
														}
													}
												}
											}
										}
									}
								} else {
									v73 = v31
									v74 = v52 + v60
									if base.Ui32(l1) < base.Ui32(v74) {
										v218 = v40
									} else {
										if v60 != 0 {
											v81 = v73
											v82 = v74
											v83 = int32(3)
											v84 = v55 & v83
											if base.Ui32(v83) <= base.Ui32(v60-int32(1)) {
												v91 = v55 & int32(124)
												v94 = v43 + v91 + int32(2)
												v99 = v91
												for {
													v109 = v99 - int32(4)
													if v109 != 0 {
														v99 = v109
														continue
													} else {
														break
													}
													break
												}
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v94-int32(4))), 0, 4)))
												v119 = int32(8)
												v123 = int32(base.Ui32((v113^base.I32_rotr(v113, int32(16)))&int32(-16711936))>>(uint(v119)%32)) ^ base.I32_rotr(v113, v119)
												if v84 == int32(0) {
													v165 = v123
												} else {
													v130 = v123
													v132 = v94
													v140 = l0 + v132
													v144 = v130
													v150 = v84
													for {
														v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
														v156 = v153 | v144<<(uint(int32(8))%32)
														v157 = int32(1)
														v160 = v150 - v157
														if v160 != 0 {
															v140 = v140 + v157
															v144 = v156
															v150 = v160
															continue
														} else {
															break
														}
														break
													}
													v165 = v156
												}
											} else {
												v130 = int32(0)
												v132 = v52
												v140 = l0 + v132
												v144 = v130
												v150 = v84
												for {
													v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
													v156 = v153 | v144<<(uint(int32(8))%32)
													v157 = int32(1)
													v160 = v150 - v157
													if v160 != 0 {
														v140 = v140 + v157
														v144 = v156
														v150 = v160
														continue
													} else {
														break
													}
													break
												}
												v165 = v156
											}
											v178 = v165
											v180 = v82
											v183 = v81
										} else {
											v178 = int32(0)
											v180 = v52
											v183 = v73
										}
										if v178 < int32(0) {
											v218 = v40
										} else {
											if base.Ui32(v178) < base.Ui32(v183) {
												v218 = v40
											} else {
												v194 = v178
												v196 = v180
												if base.Ui32(l1) < base.Ui32(v194+v196) {
													v218 = v40
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 4))) = v194
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v196
													v218 = v194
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
			if v218 < int32(0) {
				v1512 = int32(-140)
				m.G0 = v14 + int32(16)
				return v1512
			} else {
				v227 = int32(0)
				v228 = m.G0
				v230 = v228 - int32(48)
				m.G0 = v230
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 40, 4))) = v227
				v234, v234__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v230, int32(24), v234, v234__h)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 16, 8))) = int64(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 15, 1))) = uint8(v227)
				v241 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 40, 1))) = uint8(v241)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 24, 4))) = v230 + int32(15)
				v251 = F_GetASN_Items(m, int32(15939928), v230+int32(16), v241, v227, l0, v14+int32(12), l1)
				mBase = m.M
				if v251 == v227 {
					v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 15, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 4))) = v254
					v256 = v254
				} else {
					v256 = v251
				}
				m.G0 = v230 + int32(48)
				if v256 < int32(0) {
					v1512 = v256
					m.G0 = v14 + int32(16)
					return v1512
				} else {
					v262 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 1))) = uint8(v262)
					v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
					if v264 != int32(3) {
						v1512 = int32(-141)
						m.G0 = v14 + int32(16)
						return v1512
					} else {
						v269 = v14 + int32(12)
						v272 = int32(0)
						v281 = int32(-140)
						if l0 == v272 {
							v459 = v281
						} else {
							v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
							v286 = v284 + int32(1)
							if base.Ui32(l1) < base.Ui32(v286) {
								v459 = v281
							} else {
								v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v284)), 0, 1))))
								if v289 != int32(48) {
									v459 = v281
								} else {
									v293 = v284 + int32(2)
									if base.Ui32(l1) < base.Ui32(v293) {
										v459 = v281
									} else {
										v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v286)), 0, 1))))
										v297 = base.I32_extend8_s(v296)
										if int32(0) <= v297 {
											v435 = v296
											v437 = v293
											if base.Ui32(l1) < base.Ui32(v435+v437) {
												v459 = v281
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 4))) = v435
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4))) = v437
												v459 = v435
											}
										} else {
											v301 = v296 & int32(127)
											if v297 != int32(-128) {
												if v301 == int32(1) {
													v320 = v284 + int32(3)
													if base.Ui32(l1) < base.Ui32(v320) {
														v459 = v281
													} else {
														v322 = int32(128)
														v323 = v320
														v324 = int32(3)
														v325 = v296 & v324
														if base.Ui32(v324) <= base.Ui32(v301-int32(1)) {
															v332 = v296 & int32(124)
															v335 = v284 + v332 + int32(2)
															v340 = v332
															for {
																v350 = v340 - int32(4)
																if v350 != 0 {
																	v340 = v350
																	continue
																} else {
																	break
																}
																break
															}
															v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v335-int32(4))), 0, 4)))
															v360 = int32(8)
															v364 = int32(base.Ui32((v354^base.I32_rotr(v354, int32(16)))&int32(-16711936))>>(uint(v360)%32)) ^ base.I32_rotr(v354, v360)
															if v325 == int32(0) {
																v406 = v364
															} else {
																v371 = v364
																v373 = v335
																v381 = l0 + v373
																v385 = v371
																v391 = v325
																for {
																	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))))
																	v397 = v394 | v385<<(uint(int32(8))%32)
																	v398 = int32(1)
																	v401 = v391 - v398
																	if v401 != 0 {
																		v381 = v381 + v398
																		v385 = v397
																		v391 = v401
																		continue
																	} else {
																		break
																	}
																	break
																}
																v406 = v397
															}
														} else {
															v371 = int32(0)
															v373 = v293
															v381 = l0 + v373
															v385 = v371
															v391 = v325
															for {
																v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))))
																v397 = v394 | v385<<(uint(int32(8))%32)
																v398 = int32(1)
																v401 = v391 - v398
																if v401 != 0 {
																	v381 = v381 + v398
																	v385 = v397
																	v391 = v401
																	continue
																} else {
																	break
																}
																break
															}
															v406 = v397
														}
														v419 = v406
														v421 = v323
														v424 = v322
														if v419 < int32(0) {
															v459 = v281
														} else {
															if base.Ui32(v419) < base.Ui32(v424) {
																v459 = v281
															} else {
																v435 = v419
																v437 = v421
																if base.Ui32(l1) < base.Ui32(v435+v437) {
																	v459 = v281
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 4))) = v435
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4))) = v437
																	v459 = v435
																}
															}
														}
													}
												} else {
													if base.Ui32(int32(4)) < base.Ui32(v301) {
														v459 = v281
													} else {
														v314 = int32(1) << (uint(v301<<(uint(int32(3))%32)-int32(8)) % 32)
														v315 = v293 + v301
														if base.Ui32(l1) < base.Ui32(v315) {
															v459 = v281
														} else {
															if v301 != 0 {
																v322 = v314
																v323 = v315
																v324 = int32(3)
																v325 = v296 & v324
																if base.Ui32(v324) <= base.Ui32(v301-int32(1)) {
																	v332 = v296 & int32(124)
																	v335 = v284 + v332 + int32(2)
																	v340 = v332
																	for {
																		v350 = v340 - int32(4)
																		if v350 != 0 {
																			v340 = v350
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v335-int32(4))), 0, 4)))
																	v360 = int32(8)
																	v364 = int32(base.Ui32((v354^base.I32_rotr(v354, int32(16)))&int32(-16711936))>>(uint(v360)%32)) ^ base.I32_rotr(v354, v360)
																	if v325 == int32(0) {
																		v406 = v364
																	} else {
																		v371 = v364
																		v373 = v335
																		v381 = l0 + v373
																		v385 = v371
																		v391 = v325
																		for {
																			v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))))
																			v397 = v394 | v385<<(uint(int32(8))%32)
																			v398 = int32(1)
																			v401 = v391 - v398
																			if v401 != 0 {
																				v381 = v381 + v398
																				v385 = v397
																				v391 = v401
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v406 = v397
																	}
																} else {
																	v371 = int32(0)
																	v373 = v293
																	v381 = l0 + v373
																	v385 = v371
																	v391 = v325
																	for {
																		v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))))
																		v397 = v394 | v385<<(uint(int32(8))%32)
																		v398 = int32(1)
																		v401 = v391 - v398
																		if v401 != 0 {
																			v381 = v381 + v398
																			v385 = v397
																			v391 = v401
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v406 = v397
																}
																v419 = v406
																v421 = v323
																v424 = v322
															} else {
																v419 = int32(0)
																v421 = v293
																v424 = v314
															}
															if v419 < int32(0) {
																v459 = v281
															} else {
																if base.Ui32(v419) < base.Ui32(v424) {
																	v459 = v281
																} else {
																	v435 = v419
																	v437 = v421
																	if base.Ui32(l1) < base.Ui32(v435+v437) {
																		v459 = v281
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 4))) = v435
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4))) = v437
																		v459 = v435
																	}
																}
															}
														}
													}
												}
											} else {
												v314 = v272
												v315 = v293 + v301
												if base.Ui32(l1) < base.Ui32(v315) {
													v459 = v281
												} else {
													if v301 != 0 {
														v322 = v314
														v323 = v315
														v324 = int32(3)
														v325 = v296 & v324
														if base.Ui32(v324) <= base.Ui32(v301-int32(1)) {
															v332 = v296 & int32(124)
															v335 = v284 + v332 + int32(2)
															v340 = v332
															for {
																v350 = v340 - int32(4)
																if v350 != 0 {
																	v340 = v350
																	continue
																} else {
																	break
																}
																break
															}
															v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v335-int32(4))), 0, 4)))
															v360 = int32(8)
															v364 = int32(base.Ui32((v354^base.I32_rotr(v354, int32(16)))&int32(-16711936))>>(uint(v360)%32)) ^ base.I32_rotr(v354, v360)
															if v325 == int32(0) {
																v406 = v364
															} else {
																v371 = v364
																v373 = v335
																v381 = l0 + v373
																v385 = v371
																v391 = v325
																for {
																	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))))
																	v397 = v394 | v385<<(uint(int32(8))%32)
																	v398 = int32(1)
																	v401 = v391 - v398
																	if v401 != 0 {
																		v381 = v381 + v398
																		v385 = v397
																		v391 = v401
																		continue
																	} else {
																		break
																	}
																	break
																}
																v406 = v397
															}
														} else {
															v371 = int32(0)
															v373 = v293
															v381 = l0 + v373
															v385 = v371
															v391 = v325
															for {
																v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))))
																v397 = v394 | v385<<(uint(int32(8))%32)
																v398 = int32(1)
																v401 = v391 - v398
																if v401 != 0 {
																	v381 = v381 + v398
																	v385 = v397
																	v391 = v401
																	continue
																} else {
																	break
																}
																break
															}
															v406 = v397
														}
														v419 = v406
														v421 = v323
														v424 = v322
													} else {
														v419 = int32(0)
														v421 = v293
														v424 = v314
													}
													if v419 < int32(0) {
														v459 = v281
													} else {
														if base.Ui32(v419) < base.Ui32(v424) {
															v459 = v281
														} else {
															v435 = v419
															v437 = v421
															if base.Ui32(l1) < base.Ui32(v435+v437) {
																v459 = v281
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 4))) = v435
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4))) = v437
																v459 = v435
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
						if v459 < int32(0) {
							v1512 = v459
							m.G0 = v14 + int32(16)
							return v1512
						} else {
							v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
							v468 = F_GetSafeContent(m, l2, l0, v14+int32(12), v465+v466)
							mBase = m.M
							v471 = m.ExcPending
							if v471 != 0 {
								return int32(0)
							} else {
								if v468 < int32(0) {
									v1512 = v468
									m.G0 = v14 + int32(16)
									return v1512
								} else {
									v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
									if base.Ui32(l1) <= base.Ui32(v474) {
										v1512 = v468
										m.G0 = v14 + int32(16)
										return v1512
									} else {
										v477 = v14 + int32(12)
										v480 = int32(0)
										v489 = int32(-140)
										if l0 == v480 {
											v667 = v489
										} else {
											v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4)))
											v494 = v492 + int32(1)
											if base.Ui32(l1) < base.Ui32(v494) {
												v667 = v489
											} else {
												v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v492)), 0, 1))))
												if v497 != int32(48) {
													v667 = v489
												} else {
													v501 = v492 + int32(2)
													if base.Ui32(l1) < base.Ui32(v501) {
														v667 = v489
													} else {
														v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v494)), 0, 1))))
														v505 = base.I32_extend8_s(v504)
														if int32(0) <= v505 {
															v643 = v504
															v645 = v501
															if base.Ui32(l1) < base.Ui32(v643+v645) {
																v667 = v489
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 4))) = v643
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = v645
																v667 = v643
															}
														} else {
															v509 = v504 & int32(127)
															if v505 != int32(-128) {
																if v509 == int32(1) {
																	v528 = v492 + int32(3)
																	if base.Ui32(l1) < base.Ui32(v528) {
																		v667 = v489
																	} else {
																		v530 = int32(128)
																		v531 = v528
																		v532 = int32(3)
																		v533 = v504 & v532
																		if base.Ui32(v532) <= base.Ui32(v509-int32(1)) {
																			v540 = v504 & int32(124)
																			v543 = v492 + v540 + int32(2)
																			v548 = v540
																			for {
																				v558 = v548 - int32(4)
																				if v558 != 0 {
																					v548 = v558
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v543-int32(4))), 0, 4)))
																			v568 = int32(8)
																			v572 = int32(base.Ui32((v562^base.I32_rotr(v562, int32(16)))&int32(-16711936))>>(uint(v568)%32)) ^ base.I32_rotr(v562, v568)
																			if v533 == int32(0) {
																				v614 = v572
																			} else {
																				v579 = v572
																				v581 = v543
																				v589 = l0 + v581
																				v593 = v579
																				v599 = v533
																				for {
																					v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))))
																					v605 = v602 | v593<<(uint(int32(8))%32)
																					v606 = int32(1)
																					v609 = v599 - v606
																					if v609 != 0 {
																						v589 = v589 + v606
																						v593 = v605
																						v599 = v609
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v614 = v605
																			}
																		} else {
																			v579 = int32(0)
																			v581 = v501
																			v589 = l0 + v581
																			v593 = v579
																			v599 = v533
																			for {
																				v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))))
																				v605 = v602 | v593<<(uint(int32(8))%32)
																				v606 = int32(1)
																				v609 = v599 - v606
																				if v609 != 0 {
																					v589 = v589 + v606
																					v593 = v605
																					v599 = v609
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v614 = v605
																		}
																		v627 = v614
																		v629 = v531
																		v632 = v530
																		if v627 < int32(0) {
																			v667 = v489
																		} else {
																			if base.Ui32(v627) < base.Ui32(v632) {
																				v667 = v489
																			} else {
																				v643 = v627
																				v645 = v629
																				if base.Ui32(l1) < base.Ui32(v643+v645) {
																					v667 = v489
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 4))) = v643
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = v645
																					v667 = v643
																				}
																			}
																		}
																	}
																} else {
																	if base.Ui32(int32(4)) < base.Ui32(v509) {
																		v667 = v489
																	} else {
																		v522 = int32(1) << (uint(v509<<(uint(int32(3))%32)-int32(8)) % 32)
																		v523 = v501 + v509
																		if base.Ui32(l1) < base.Ui32(v523) {
																			v667 = v489
																		} else {
																			if v509 != 0 {
																				v530 = v522
																				v531 = v523
																				v532 = int32(3)
																				v533 = v504 & v532
																				if base.Ui32(v532) <= base.Ui32(v509-int32(1)) {
																					v540 = v504 & int32(124)
																					v543 = v492 + v540 + int32(2)
																					v548 = v540
																					for {
																						v558 = v548 - int32(4)
																						if v558 != 0 {
																							v548 = v558
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v543-int32(4))), 0, 4)))
																					v568 = int32(8)
																					v572 = int32(base.Ui32((v562^base.I32_rotr(v562, int32(16)))&int32(-16711936))>>(uint(v568)%32)) ^ base.I32_rotr(v562, v568)
																					if v533 == int32(0) {
																						v614 = v572
																					} else {
																						v579 = v572
																						v581 = v543
																						v589 = l0 + v581
																						v593 = v579
																						v599 = v533
																						for {
																							v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))))
																							v605 = v602 | v593<<(uint(int32(8))%32)
																							v606 = int32(1)
																							v609 = v599 - v606
																							if v609 != 0 {
																								v589 = v589 + v606
																								v593 = v605
																								v599 = v609
																								continue
																							} else {
																								break
																							}
																							break
																						}
																						v614 = v605
																					}
																				} else {
																					v579 = int32(0)
																					v581 = v501
																					v589 = l0 + v581
																					v593 = v579
																					v599 = v533
																					for {
																						v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))))
																						v605 = v602 | v593<<(uint(int32(8))%32)
																						v606 = int32(1)
																						v609 = v599 - v606
																						if v609 != 0 {
																							v589 = v589 + v606
																							v593 = v605
																							v599 = v609
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v614 = v605
																				}
																				v627 = v614
																				v629 = v531
																				v632 = v530
																			} else {
																				v627 = int32(0)
																				v629 = v501
																				v632 = v522
																			}
																			if v627 < int32(0) {
																				v667 = v489
																			} else {
																				if base.Ui32(v627) < base.Ui32(v632) {
																					v667 = v489
																				} else {
																					v643 = v627
																					v645 = v629
																					if base.Ui32(l1) < base.Ui32(v643+v645) {
																						v667 = v489
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 4))) = v643
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = v645
																						v667 = v643
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																v522 = v480
																v523 = v501 + v509
																if base.Ui32(l1) < base.Ui32(v523) {
																	v667 = v489
																} else {
																	if v509 != 0 {
																		v530 = v522
																		v531 = v523
																		v532 = int32(3)
																		v533 = v504 & v532
																		if base.Ui32(v532) <= base.Ui32(v509-int32(1)) {
																			v540 = v504 & int32(124)
																			v543 = v492 + v540 + int32(2)
																			v548 = v540
																			for {
																				v558 = v548 - int32(4)
																				if v558 != 0 {
																					v548 = v558
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v543-int32(4))), 0, 4)))
																			v568 = int32(8)
																			v572 = int32(base.Ui32((v562^base.I32_rotr(v562, int32(16)))&int32(-16711936))>>(uint(v568)%32)) ^ base.I32_rotr(v562, v568)
																			if v533 == int32(0) {
																				v614 = v572
																			} else {
																				v579 = v572
																				v581 = v543
																				v589 = l0 + v581
																				v593 = v579
																				v599 = v533
																				for {
																					v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))))
																					v605 = v602 | v593<<(uint(int32(8))%32)
																					v606 = int32(1)
																					v609 = v599 - v606
																					if v609 != 0 {
																						v589 = v589 + v606
																						v593 = v605
																						v599 = v609
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v614 = v605
																			}
																		} else {
																			v579 = int32(0)
																			v581 = v501
																			v589 = l0 + v581
																			v593 = v579
																			v599 = v533
																			for {
																				v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))))
																				v605 = v602 | v593<<(uint(int32(8))%32)
																				v606 = int32(1)
																				v609 = v599 - v606
																				if v609 != 0 {
																					v589 = v589 + v606
																					v593 = v605
																					v599 = v609
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v614 = v605
																		}
																		v627 = v614
																		v629 = v531
																		v632 = v530
																	} else {
																		v627 = int32(0)
																		v629 = v501
																		v632 = v522
																	}
																	if v627 < int32(0) {
																		v667 = v489
																	} else {
																		if base.Ui32(v627) < base.Ui32(v632) {
																			v667 = v489
																		} else {
																			v643 = v627
																			v645 = v629
																			if base.Ui32(l1) < base.Ui32(v643+v645) {
																				v667 = v489
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 4))) = v643
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = v645
																				v667 = v643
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
										if v667 < int32(0) {
											v1512 = v667
											m.G0 = v14 + int32(16)
											return v1512
										} else {
											v671 = m.G0
											v673 = v671 - int32(32)
											m.G0 = v673
											v676 = v14 + int32(12)
											v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 28, 4))) = v677
											v679 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 24, 4))) = v679
											v681 = int32(-140)
											v683 = v673 + int32(28)
											if l0 == v679 {
												v873 = v681
											} else {
												v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4)))
												v700 = v698 + int32(1)
												if base.Ui32(l1) < base.Ui32(v700) {
													v873 = v681
												} else {
													v703 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v698)), 0, 1))))
													if v703 != int32(48) {
														v873 = v681
													} else {
														v707 = v698 + int32(2)
														if base.Ui32(l1) < base.Ui32(v707) {
															v873 = v681
														} else {
															v710 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v700)), 0, 1))))
															v711 = base.I32_extend8_s(v710)
															if int32(0) <= v711 {
																v849 = v710
																v851 = v707
																if base.Ui32(l1) < base.Ui32(v849+v851) {
																	v873 = v681
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673+int32(20))), 0, 4))) = v849
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4))) = v851
																	v873 = v849
																}
															} else {
																v715 = v710 & int32(127)
																if v711 != int32(-128) {
																	if v715 == int32(1) {
																		v734 = v698 + int32(3)
																		if base.Ui32(l1) < base.Ui32(v734) {
																			v873 = v681
																		} else {
																			v736 = int32(128)
																			v737 = v734
																			v738 = int32(3)
																			v739 = v710 & v738
																			if base.Ui32(v738) <= base.Ui32(v715-int32(1)) {
																				v746 = v710 & int32(124)
																				v749 = v698 + v746 + int32(2)
																				v754 = v746
																				for {
																					v764 = v754 - int32(4)
																					if v764 != 0 {
																						v754 = v764
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v749-int32(4))), 0, 4)))
																				v774 = int32(8)
																				v778 = int32(base.Ui32((v768^base.I32_rotr(v768, int32(16)))&int32(-16711936))>>(uint(v774)%32)) ^ base.I32_rotr(v768, v774)
																				if v739 == int32(0) {
																					v820 = v778
																				} else {
																					v785 = v778
																					v787 = v749
																					v795 = l0 + v787
																					v799 = v785
																					v805 = v739
																					for {
																						v808 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 1))))
																						v811 = v808 | v799<<(uint(int32(8))%32)
																						v812 = int32(1)
																						v815 = v805 - v812
																						if v815 != 0 {
																							v795 = v795 + v812
																							v799 = v811
																							v805 = v815
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v820 = v811
																				}
																			} else {
																				v785 = int32(0)
																				v787 = v707
																				v795 = l0 + v787
																				v799 = v785
																				v805 = v739
																				for {
																					v808 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 1))))
																					v811 = v808 | v799<<(uint(int32(8))%32)
																					v812 = int32(1)
																					v815 = v805 - v812
																					if v815 != 0 {
																						v795 = v795 + v812
																						v799 = v811
																						v805 = v815
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v820 = v811
																			}
																			v833 = v820
																			v835 = v737
																			v838 = v736
																			if v833 < int32(0) {
																				v873 = v681
																			} else {
																				if base.Ui32(v833) < base.Ui32(v838) {
																					v873 = v681
																				} else {
																					v849 = v833
																					v851 = v835
																					if base.Ui32(l1) < base.Ui32(v849+v851) {
																						v873 = v681
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673+int32(20))), 0, 4))) = v849
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4))) = v851
																						v873 = v849
																					}
																				}
																			}
																		}
																	} else {
																		if base.Ui32(int32(4)) < base.Ui32(v715) {
																			v873 = v681
																		} else {
																			v728 = int32(1) << (uint(v715<<(uint(int32(3))%32)-int32(8)) % 32)
																			v729 = v707 + v715
																			if base.Ui32(l1) < base.Ui32(v729) {
																				v873 = v681
																			} else {
																				if v715 != 0 {
																					v736 = v728
																					v737 = v729
																					v738 = int32(3)
																					v739 = v710 & v738
																					if base.Ui32(v738) <= base.Ui32(v715-int32(1)) {
																						v746 = v710 & int32(124)
																						v749 = v698 + v746 + int32(2)
																						v754 = v746
																						for {
																							v764 = v754 - int32(4)
																							if v764 != 0 {
																								v754 = v764
																								continue
																							} else {
																								break
																							}
																							break
																						}
																						v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v749-int32(4))), 0, 4)))
																						v774 = int32(8)
																						v778 = int32(base.Ui32((v768^base.I32_rotr(v768, int32(16)))&int32(-16711936))>>(uint(v774)%32)) ^ base.I32_rotr(v768, v774)
																						if v739 == int32(0) {
																							v820 = v778
																						} else {
																							v785 = v778
																							v787 = v749
																							v795 = l0 + v787
																							v799 = v785
																							v805 = v739
																							for {
																								v808 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 1))))
																								v811 = v808 | v799<<(uint(int32(8))%32)
																								v812 = int32(1)
																								v815 = v805 - v812
																								if v815 != 0 {
																									v795 = v795 + v812
																									v799 = v811
																									v805 = v815
																									continue
																								} else {
																									break
																								}
																								break
																							}
																							v820 = v811
																						}
																					} else {
																						v785 = int32(0)
																						v787 = v707
																						v795 = l0 + v787
																						v799 = v785
																						v805 = v739
																						for {
																							v808 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 1))))
																							v811 = v808 | v799<<(uint(int32(8))%32)
																							v812 = int32(1)
																							v815 = v805 - v812
																							if v815 != 0 {
																								v795 = v795 + v812
																								v799 = v811
																								v805 = v815
																								continue
																							} else {
																								break
																							}
																							break
																						}
																						v820 = v811
																					}
																					v833 = v820
																					v835 = v737
																					v838 = v736
																				} else {
																					v833 = int32(0)
																					v835 = v707
																					v838 = v728
																				}
																				if v833 < int32(0) {
																					v873 = v681
																				} else {
																					if base.Ui32(v833) < base.Ui32(v838) {
																						v873 = v681
																					} else {
																						v849 = v833
																						v851 = v835
																						if base.Ui32(l1) < base.Ui32(v849+v851) {
																							v873 = v681
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673+int32(20))), 0, 4))) = v849
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4))) = v851
																							v873 = v849
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v728 = v679
																	v729 = v707 + v715
																	if base.Ui32(l1) < base.Ui32(v729) {
																		v873 = v681
																	} else {
																		if v715 != 0 {
																			v736 = v728
																			v737 = v729
																			v738 = int32(3)
																			v739 = v710 & v738
																			if base.Ui32(v738) <= base.Ui32(v715-int32(1)) {
																				v746 = v710 & int32(124)
																				v749 = v698 + v746 + int32(2)
																				v754 = v746
																				for {
																					v764 = v754 - int32(4)
																					if v764 != 0 {
																						v754 = v764
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v749-int32(4))), 0, 4)))
																				v774 = int32(8)
																				v778 = int32(base.Ui32((v768^base.I32_rotr(v768, int32(16)))&int32(-16711936))>>(uint(v774)%32)) ^ base.I32_rotr(v768, v774)
																				if v739 == int32(0) {
																					v820 = v778
																				} else {
																					v785 = v778
																					v787 = v749
																					v795 = l0 + v787
																					v799 = v785
																					v805 = v739
																					for {
																						v808 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 1))))
																						v811 = v808 | v799<<(uint(int32(8))%32)
																						v812 = int32(1)
																						v815 = v805 - v812
																						if v815 != 0 {
																							v795 = v795 + v812
																							v799 = v811
																							v805 = v815
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v820 = v811
																				}
																			} else {
																				v785 = int32(0)
																				v787 = v707
																				v795 = l0 + v787
																				v799 = v785
																				v805 = v739
																				for {
																					v808 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 1))))
																					v811 = v808 | v799<<(uint(int32(8))%32)
																					v812 = int32(1)
																					v815 = v805 - v812
																					if v815 != 0 {
																						v795 = v795 + v812
																						v799 = v811
																						v805 = v815
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v820 = v811
																			}
																			v833 = v820
																			v835 = v737
																			v838 = v736
																		} else {
																			v833 = int32(0)
																			v835 = v707
																			v838 = v728
																		}
																		if v833 < int32(0) {
																			v873 = v681
																		} else {
																			if base.Ui32(v833) < base.Ui32(v838) {
																				v873 = v681
																			} else {
																				v849 = v833
																				v851 = v835
																				if base.Ui32(l1) < base.Ui32(v849+v851) {
																					v873 = v681
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673+int32(20))), 0, 4))) = v849
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4))) = v851
																					v873 = v849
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
											if v873 <= int32(0) {
												v1498 = v681
												m.G0 = v673 + int32(32)
												if v1498 < int32(0) {
													v1509 = int32(-140)
												} else {
													v1509 = v1498
												}
												v1512 = v1509
												m.G0 = v14 + int32(16)
												return v1512
											} else {
												v878 = F_wolfSSL_Malloc(m, int32(24))
												mBase = m.M
												v879 = m.ExcPending
												if v879 != 0 {
													return int32(0)
												} else {
													if v878 == int32(0) {
														v1498 = int32(-125)
														m.G0 = v673 + int32(32)
														if v1498 < int32(0) {
															v1509 = int32(-140)
														} else {
															v1509 = v1498
														}
														v1512 = v1509
														m.G0 = v14 + int32(16)
														return v1512
													} else {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 16, 8))) = int64(0)
														v885, v885__h = 0x0, 0x0
														v886 = int32(0)
														base.Simd_p_v128_store(m, v878, v886, v885, v885__h)
														v894 = m.G0
														v896 = v894 - int32(96)
														m.G0 = v896
														base.MemoryFill(m, v896, v886, int32(84))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 44, 4))) = int32(21)
														v905 = F_GetASN_Items(m, int32(15942384), v896, int32(3), v886, l0, v673+int32(28), l1)
														mBase = m.M
														if v905 == v886 {
															v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 48, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673+int32(24))), 0, 4))) = v908
														} else {
														}
														m.G0 = v896 + int32(96)
														if v905 < int32(0) {
															v1488 = v905
															F_wolfSSL_Free(m, v878)
															mBase = m.M
															v1493 = m.ExcPending
															if v1493 != 0 {
																return int32(0)
															} else {
																v1498 = v1488
																m.G0 = v673 + int32(32)
																if v1498 < int32(0) {
																	v1509 = int32(-140)
																} else {
																	v1509 = v1498
																}
																v1512 = v1509
																m.G0 = v14 + int32(16)
																return v1512
															}
														} else {
															v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 24, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 8, 4))) = v915
															v918 = v673 + int32(28)
															v920 = v673 + int32(19)
															v923 = int32(-173)
															if l0 == int32(0) {
																v941 = v923
															} else {
																if v918 == int32(0) {
																	v941 = v923
																} else {
																	if v920 == int32(0) {
																		v941 = v923
																	} else {
																		v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 0, 4)))
																		v933 = v931 + int32(1)
																		if base.Ui32(l1) < base.Ui32(v933) {
																			v941 = int32(-132)
																		} else {
																			v936 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v931)), 0, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920)), 0, 1))) = uint8(v936)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 0, 4))) = v933
																			v941 = int32(0)
																		}
																	}
																}
															}
															if v941 < int32(0) {
																F_wolfSSL_Free(m, v878)
																mBase = m.M
																v1495 = m.ExcPending
																if v1495 != 0 {
																	return int32(0)
																} else {
																	v1498 = int32(-140)
																	m.G0 = v673 + int32(32)
																	if v1498 < int32(0) {
																		v1509 = int32(-140)
																	} else {
																		v1509 = v1498
																	}
																	v1512 = v1509
																	m.G0 = v14 + int32(16)
																	return v1512
																}
															} else {
																v945 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 19, 1))))
																if v945 != int32(4) {
																	F_wolfSSL_Free(m, v878)
																	mBase = m.M
																	v1495 = m.ExcPending
																	if v1495 != 0 {
																		return int32(0)
																	} else {
																		v1498 = int32(-140)
																		m.G0 = v673 + int32(32)
																		if v1498 < int32(0) {
																			v1509 = int32(-140)
																		} else {
																			v1509 = v1498
																		}
																		v1512 = v1509
																		m.G0 = v14 + int32(16)
																		return v1512
																	}
																} else {
																	v949 = v673 + int32(28)
																	v951 = v673 + int32(20)
																	v952 = int32(0)
																	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v949)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 0, 4))) = v952
																	v963 = int32(-132)
																	v965 = v960 + int32(1)
																	if base.Ui32(l1) < base.Ui32(v965) {
																		v1126 = v963
																		v1144 = v1126
																	} else {
																		v968 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v960)), 0, 1))))
																		v969 = base.I32_extend8_s(v968)
																		if int32(0) <= v969 {
																			v1104 = v968
																			v1107 = v965
																			if base.Ui32(l1) < base.Ui32(v1104+v1107) {
																				v1126 = int32(-132)
																				v1144 = v1126
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v949)), 0, 4))) = v1107
																				if v1104 == int32(0) {
																					v1144 = int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 0, 4))) = v1104
																					v1126 = v1104
																					v1144 = v1126
																				}
																			}
																		} else {
																			v973 = v968 & int32(127)
																			if v969 != int32(-128) {
																				if v973 == int32(1) {
																					v993 = v960 + int32(2)
																					if base.Ui32(l1) < base.Ui32(v993) {
																						v1126 = v963
																						v1144 = v1126
																					} else {
																						v995 = int32(128)
																						v996 = v993
																						v997 = int32(3)
																						v998 = v968 & v997
																						if base.Ui32(v997) <= base.Ui32(v973-int32(1)) {
																							v1005 = v968 & int32(124)
																							v1008 = v960 + v1005 + int32(1)
																							v1013 = v1005
																							for {
																								v1022 = v1013 - int32(4)
																								if v1022 != 0 {
																									v1013 = v1022
																									continue
																								} else {
																									break
																								}
																								break
																							}
																							v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1008-int32(4))), 0, 4)))
																							v1032 = int32(8)
																							v1036 = int32(base.Ui32((v1026^base.I32_rotr(v1026, int32(16)))&int32(-16711936))>>(uint(v1032)%32)) ^ base.I32_rotr(v1026, v1032)
																							if v998 == int32(0) {
																								v1076 = v1036
																							} else {
																								v1043 = v1036
																								v1046 = v1008
																								v1056 = v1043
																								v1057 = l0 + v1046
																								v1058 = v998
																								for {
																									v1064 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 0, 1))))
																									v1067 = v1064 | v1056<<(uint(int32(8))%32)
																									v1068 = int32(1)
																									v1071 = v1058 - v1068
																									if v1071 != 0 {
																										v1056 = v1067
																										v1057 = v1057 + v1068
																										v1058 = v1071
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v1076 = v1067
																							}
																						} else {
																							v1043 = int32(0)
																							v1046 = v965
																							v1056 = v1043
																							v1057 = l0 + v1046
																							v1058 = v998
																							for {
																								v1064 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 0, 1))))
																								v1067 = v1064 | v1056<<(uint(int32(8))%32)
																								v1068 = int32(1)
																								v1071 = v1058 - v1068
																								if v1071 != 0 {
																									v1056 = v1067
																									v1057 = v1057 + v1068
																									v1058 = v1071
																									continue
																								} else {
																									break
																								}
																								break
																							}
																							v1076 = v1067
																						}
																						v1088 = v1076
																						v1091 = v996
																						v1094 = v995
																						v1096 = int32(-140)
																						if v1088 < int32(0) {
																							v1126 = v1096
																							v1144 = v1126
																						} else {
																							if base.Ui32(v1088) < base.Ui32(v1094) {
																								v1126 = v1096
																								v1144 = v1126
																							} else {
																								v1104 = v1088
																								v1107 = v1091
																								if base.Ui32(l1) < base.Ui32(v1104+v1107) {
																									v1126 = int32(-132)
																									v1144 = v1126
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v949)), 0, 4))) = v1107
																									if v1104 == int32(0) {
																										v1144 = int32(0)
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 0, 4))) = v1104
																										v1126 = v1104
																										v1144 = v1126
																									}
																								}
																							}
																						}
																					}
																				} else {
																					if base.Ui32(int32(4)) < base.Ui32(v973) {
																						v1144 = int32(-140)
																					} else {
																						v987 = int32(1) << (uint(v973<<(uint(int32(3))%32)-int32(8)) % 32)
																						v988 = v965 + v973
																						if base.Ui32(l1) < base.Ui32(v988) {
																							v1126 = v963
																							v1144 = v1126
																						} else {
																							if v973 != 0 {
																								v995 = v987
																								v996 = v988
																								v997 = int32(3)
																								v998 = v968 & v997
																								if base.Ui32(v997) <= base.Ui32(v973-int32(1)) {
																									v1005 = v968 & int32(124)
																									v1008 = v960 + v1005 + int32(1)
																									v1013 = v1005
																									for {
																										v1022 = v1013 - int32(4)
																										if v1022 != 0 {
																											v1013 = v1022
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1008-int32(4))), 0, 4)))
																									v1032 = int32(8)
																									v1036 = int32(base.Ui32((v1026^base.I32_rotr(v1026, int32(16)))&int32(-16711936))>>(uint(v1032)%32)) ^ base.I32_rotr(v1026, v1032)
																									if v998 == int32(0) {
																										v1076 = v1036
																									} else {
																										v1043 = v1036
																										v1046 = v1008
																										v1056 = v1043
																										v1057 = l0 + v1046
																										v1058 = v998
																										for {
																											v1064 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 0, 1))))
																											v1067 = v1064 | v1056<<(uint(int32(8))%32)
																											v1068 = int32(1)
																											v1071 = v1058 - v1068
																											if v1071 != 0 {
																												v1056 = v1067
																												v1057 = v1057 + v1068
																												v1058 = v1071
																												continue
																											} else {
																												break
																											}
																											break
																										}
																										v1076 = v1067
																									}
																								} else {
																									v1043 = int32(0)
																									v1046 = v965
																									v1056 = v1043
																									v1057 = l0 + v1046
																									v1058 = v998
																									for {
																										v1064 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 0, 1))))
																										v1067 = v1064 | v1056<<(uint(int32(8))%32)
																										v1068 = int32(1)
																										v1071 = v1058 - v1068
																										if v1071 != 0 {
																											v1056 = v1067
																											v1057 = v1057 + v1068
																											v1058 = v1071
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v1076 = v1067
																								}
																								v1088 = v1076
																								v1091 = v996
																								v1094 = v995
																							} else {
																								v1088 = int32(0)
																								v1091 = v965
																								v1094 = v987
																							}
																							v1096 = int32(-140)
																							if v1088 < int32(0) {
																								v1126 = v1096
																								v1144 = v1126
																							} else {
																								if base.Ui32(v1088) < base.Ui32(v1094) {
																									v1126 = v1096
																									v1144 = v1126
																								} else {
																									v1104 = v1088
																									v1107 = v1091
																									if base.Ui32(l1) < base.Ui32(v1104+v1107) {
																										v1126 = int32(-132)
																										v1144 = v1126
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v949)), 0, 4))) = v1107
																										if v1104 == int32(0) {
																											v1144 = int32(0)
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 0, 4))) = v1104
																											v1126 = v1104
																											v1144 = v1126
																										}
																									}
																								}
																							}
																						}
																					}
																				}
																			} else {
																				v987 = v952
																				v988 = v965 + v973
																				if base.Ui32(l1) < base.Ui32(v988) {
																					v1126 = v963
																					v1144 = v1126
																				} else {
																					if v973 != 0 {
																						v995 = v987
																						v996 = v988
																						v997 = int32(3)
																						v998 = v968 & v997
																						if base.Ui32(v997) <= base.Ui32(v973-int32(1)) {
																							v1005 = v968 & int32(124)
																							v1008 = v960 + v1005 + int32(1)
																							v1013 = v1005
																							for {
																								v1022 = v1013 - int32(4)
																								if v1022 != 0 {
																									v1013 = v1022
																									continue
																								} else {
																									break
																								}
																								break
																							}
																							v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1008-int32(4))), 0, 4)))
																							v1032 = int32(8)
																							v1036 = int32(base.Ui32((v1026^base.I32_rotr(v1026, int32(16)))&int32(-16711936))>>(uint(v1032)%32)) ^ base.I32_rotr(v1026, v1032)
																							if v998 == int32(0) {
																								v1076 = v1036
																							} else {
																								v1043 = v1036
																								v1046 = v1008
																								v1056 = v1043
																								v1057 = l0 + v1046
																								v1058 = v998
																								for {
																									v1064 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 0, 1))))
																									v1067 = v1064 | v1056<<(uint(int32(8))%32)
																									v1068 = int32(1)
																									v1071 = v1058 - v1068
																									if v1071 != 0 {
																										v1056 = v1067
																										v1057 = v1057 + v1068
																										v1058 = v1071
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v1076 = v1067
																							}
																						} else {
																							v1043 = int32(0)
																							v1046 = v965
																							v1056 = v1043
																							v1057 = l0 + v1046
																							v1058 = v998
																							for {
																								v1064 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 0, 1))))
																								v1067 = v1064 | v1056<<(uint(int32(8))%32)
																								v1068 = int32(1)
																								v1071 = v1058 - v1068
																								if v1071 != 0 {
																									v1056 = v1067
																									v1057 = v1057 + v1068
																									v1058 = v1071
																									continue
																								} else {
																									break
																								}
																								break
																							}
																							v1076 = v1067
																						}
																						v1088 = v1076
																						v1091 = v996
																						v1094 = v995
																					} else {
																						v1088 = int32(0)
																						v1091 = v965
																						v1094 = v987
																					}
																					v1096 = int32(-140)
																					if v1088 < int32(0) {
																						v1126 = v1096
																						v1144 = v1126
																					} else {
																						if base.Ui32(v1088) < base.Ui32(v1094) {
																							v1126 = v1096
																							v1144 = v1126
																						} else {
																							v1104 = v1088
																							v1107 = v1091
																							if base.Ui32(l1) < base.Ui32(v1104+v1107) {
																								v1126 = int32(-132)
																								v1144 = v1126
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v949)), 0, 4))) = v1107
																								if v1104 == int32(0) {
																									v1144 = int32(0)
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 0, 4))) = v1104
																									v1126 = v1104
																									v1144 = v1126
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																	if v1144 <= int32(0) {
																		F_wolfSSL_Free(m, v878)
																		mBase = m.M
																		v1495 = m.ExcPending
																		if v1495 != 0 {
																			return int32(0)
																		} else {
																			v1498 = int32(-140)
																			m.G0 = v673 + int32(32)
																			if v1498 < int32(0) {
																				v1509 = int32(-140)
																			} else {
																				v1509 = v1498
																			}
																			v1512 = v1509
																			m.G0 = v14 + int32(16)
																			return v1512
																		}
																	} else {
																		v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 20, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 12, 4))) = v1147
																		v1149 = F_wolfSSL_Malloc(m, v1147)
																		mBase = m.M
																		v1150 = m.ExcPending
																		if v1150 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 0, 4))) = v1149
																			if v1149 == int32(0) {
																				v1478 = int32(-125)
																				v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4, 4)))
																				if v1482 == int32(0) {
																					v1488 = v1478
																					F_wolfSSL_Free(m, v878)
																					mBase = m.M
																					v1493 = m.ExcPending
																					if v1493 != 0 {
																						return int32(0)
																					} else {
																						v1498 = v1488
																						m.G0 = v673 + int32(32)
																						if v1498 < int32(0) {
																							v1509 = int32(-140)
																						} else {
																							v1509 = v1498
																						}
																						v1512 = v1509
																						m.G0 = v14 + int32(16)
																						return v1512
																					}
																				} else {
																					F_wolfSSL_Free(m, v1482)
																					mBase = m.M
																					v1486 = m.ExcPending
																					if v1486 != 0 {
																						return int32(0)
																					} else {
																						v1488 = v1478
																						F_wolfSSL_Free(m, v878)
																						mBase = m.M
																						v1493 = m.ExcPending
																						if v1493 != 0 {
																							return int32(0)
																						} else {
																							v1498 = v1488
																							m.G0 = v673 + int32(32)
																							if v1498 < int32(0) {
																								v1509 = int32(-140)
																							} else {
																								v1509 = v1498
																							}
																							v1512 = v1509
																							m.G0 = v14 + int32(16)
																							return v1512
																						}
																					}
																				}
																			} else {
																				v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 28, 4)))
																				v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 12, 4)))
																				if base.Ui32(l1) < base.Ui32(v1155+v1156) {
																					v1468 = int32(-125)
																					v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 0, 4)))
																					if v1472 == int32(0) {
																						v1478 = v1468
																						v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4, 4)))
																						if v1482 == int32(0) {
																							v1488 = v1478
																							F_wolfSSL_Free(m, v878)
																							mBase = m.M
																							v1493 = m.ExcPending
																							if v1493 != 0 {
																								return int32(0)
																							} else {
																								v1498 = v1488
																								m.G0 = v673 + int32(32)
																								if v1498 < int32(0) {
																									v1509 = int32(-140)
																								} else {
																									v1509 = v1498
																								}
																								v1512 = v1509
																								m.G0 = v14 + int32(16)
																								return v1512
																							}
																						} else {
																							F_wolfSSL_Free(m, v1482)
																							mBase = m.M
																							v1486 = m.ExcPending
																							if v1486 != 0 {
																								return int32(0)
																							} else {
																								v1488 = v1478
																								F_wolfSSL_Free(m, v878)
																								mBase = m.M
																								v1493 = m.ExcPending
																								if v1493 != 0 {
																									return int32(0)
																								} else {
																									v1498 = v1488
																									m.G0 = v673 + int32(32)
																									if v1498 < int32(0) {
																										v1509 = int32(-140)
																									} else {
																										v1509 = v1498
																									}
																									v1512 = v1509
																									m.G0 = v14 + int32(16)
																									return v1512
																								}
																							}
																						}
																					} else {
																						F_wolfSSL_Free(m, v1472)
																						mBase = m.M
																						v1476 = m.ExcPending
																						if v1476 != 0 {
																							return int32(0)
																						} else {
																							v1478 = v1468
																							v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4, 4)))
																							if v1482 == int32(0) {
																								v1488 = v1478
																								F_wolfSSL_Free(m, v878)
																								mBase = m.M
																								v1493 = m.ExcPending
																								if v1493 != 0 {
																									return int32(0)
																								} else {
																									v1498 = v1488
																									m.G0 = v673 + int32(32)
																									if v1498 < int32(0) {
																										v1509 = int32(-140)
																									} else {
																										v1509 = v1498
																									}
																									v1512 = v1509
																									m.G0 = v14 + int32(16)
																									return v1512
																								}
																							} else {
																								F_wolfSSL_Free(m, v1482)
																								mBase = m.M
																								v1486 = m.ExcPending
																								if v1486 != 0 {
																									return int32(0)
																								} else {
																									v1488 = v1478
																									F_wolfSSL_Free(m, v878)
																									mBase = m.M
																									v1493 = m.ExcPending
																									if v1493 != 0 {
																										return int32(0)
																									} else {
																										v1498 = v1488
																										m.G0 = v673 + int32(32)
																										if v1498 < int32(0) {
																											v1509 = int32(-140)
																										} else {
																											v1509 = v1498
																										}
																										v1512 = v1509
																										m.G0 = v14 + int32(16)
																										return v1512
																									}
																								}
																							}
																						}
																					}
																				} else {
																					if v1156 != 0 {
																						base.MemoryCopy(m, v1149, l0+v1155, v1156)
																					} else {
																					}
																					v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 28, 4)))
																					v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 12, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 28, 4))) = v1161 + v1162
																					v1165 = int32(-140)
																					v1167 = v673 + int32(28)
																					v1169 = v673 + int32(19)
																					v1172 = int32(-173)
																					if l0 == int32(0) {
																						v1190 = v1172
																					} else {
																						if v1167 == int32(0) {
																							v1190 = v1172
																						} else {
																							if v1169 == int32(0) {
																								v1190 = v1172
																							} else {
																								v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 0, 4)))
																								v1182 = v1180 + int32(1)
																								if base.Ui32(l1) < base.Ui32(v1182) {
																									v1190 = int32(-132)
																								} else {
																									v1185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1180)), 0, 1))))
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 0, 1))) = uint8(v1185)
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 0, 4))) = v1182
																									v1190 = int32(0)
																								}
																							}
																						}
																					}
																					if v1190 < int32(0) {
																						v1468 = v1165
																						v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 0, 4)))
																						if v1472 == int32(0) {
																							v1478 = v1468
																							v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4, 4)))
																							if v1482 == int32(0) {
																								v1488 = v1478
																								F_wolfSSL_Free(m, v878)
																								mBase = m.M
																								v1493 = m.ExcPending
																								if v1493 != 0 {
																									return int32(0)
																								} else {
																									v1498 = v1488
																									m.G0 = v673 + int32(32)
																									if v1498 < int32(0) {
																										v1509 = int32(-140)
																									} else {
																										v1509 = v1498
																									}
																									v1512 = v1509
																									m.G0 = v14 + int32(16)
																									return v1512
																								}
																							} else {
																								F_wolfSSL_Free(m, v1482)
																								mBase = m.M
																								v1486 = m.ExcPending
																								if v1486 != 0 {
																									return int32(0)
																								} else {
																									v1488 = v1478
																									F_wolfSSL_Free(m, v878)
																									mBase = m.M
																									v1493 = m.ExcPending
																									if v1493 != 0 {
																										return int32(0)
																									} else {
																										v1498 = v1488
																										m.G0 = v673 + int32(32)
																										if v1498 < int32(0) {
																											v1509 = int32(-140)
																										} else {
																											v1509 = v1498
																										}
																										v1512 = v1509
																										m.G0 = v14 + int32(16)
																										return v1512
																									}
																								}
																							}
																						} else {
																							F_wolfSSL_Free(m, v1472)
																							mBase = m.M
																							v1476 = m.ExcPending
																							if v1476 != 0 {
																								return int32(0)
																							} else {
																								v1478 = v1468
																								v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4, 4)))
																								if v1482 == int32(0) {
																									v1488 = v1478
																									F_wolfSSL_Free(m, v878)
																									mBase = m.M
																									v1493 = m.ExcPending
																									if v1493 != 0 {
																										return int32(0)
																									} else {
																										v1498 = v1488
																										m.G0 = v673 + int32(32)
																										if v1498 < int32(0) {
																											v1509 = int32(-140)
																										} else {
																											v1509 = v1498
																										}
																										v1512 = v1509
																										m.G0 = v14 + int32(16)
																										return v1512
																									}
																								} else {
																									F_wolfSSL_Free(m, v1482)
																									mBase = m.M
																									v1486 = m.ExcPending
																									if v1486 != 0 {
																										return int32(0)
																									} else {
																										v1488 = v1478
																										F_wolfSSL_Free(m, v878)
																										mBase = m.M
																										v1493 = m.ExcPending
																										if v1493 != 0 {
																											return int32(0)
																										} else {
																											v1498 = v1488
																											m.G0 = v673 + int32(32)
																											if v1498 < int32(0) {
																												v1509 = int32(-140)
																											} else {
																												v1509 = v1498
																											}
																											v1512 = v1509
																											m.G0 = v14 + int32(16)
																											return v1512
																										}
																									}
																								}
																							}
																						}
																					} else {
																						v1194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 19, 1))))
																						if v1194 != int32(4) {
																							v1468 = v1165
																							v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 0, 4)))
																							if v1472 == int32(0) {
																								v1478 = v1468
																								v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4, 4)))
																								if v1482 == int32(0) {
																									v1488 = v1478
																									F_wolfSSL_Free(m, v878)
																									mBase = m.M
																									v1493 = m.ExcPending
																									if v1493 != 0 {
																										return int32(0)
																									} else {
																										v1498 = v1488
																										m.G0 = v673 + int32(32)
																										if v1498 < int32(0) {
																											v1509 = int32(-140)
																										} else {
																											v1509 = v1498
																										}
																										v1512 = v1509
																										m.G0 = v14 + int32(16)
																										return v1512
																									}
																								} else {
																									F_wolfSSL_Free(m, v1482)
																									mBase = m.M
																									v1486 = m.ExcPending
																									if v1486 != 0 {
																										return int32(0)
																									} else {
																										v1488 = v1478
																										F_wolfSSL_Free(m, v878)
																										mBase = m.M
																										v1493 = m.ExcPending
																										if v1493 != 0 {
																											return int32(0)
																										} else {
																											v1498 = v1488
																											m.G0 = v673 + int32(32)
																											if v1498 < int32(0) {
																												v1509 = int32(-140)
																											} else {
																												v1509 = v1498
																											}
																											v1512 = v1509
																											m.G0 = v14 + int32(16)
																											return v1512
																										}
																									}
																								}
																							} else {
																								F_wolfSSL_Free(m, v1472)
																								mBase = m.M
																								v1476 = m.ExcPending
																								if v1476 != 0 {
																									return int32(0)
																								} else {
																									v1478 = v1468
																									v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4, 4)))
																									if v1482 == int32(0) {
																										v1488 = v1478
																										F_wolfSSL_Free(m, v878)
																										mBase = m.M
																										v1493 = m.ExcPending
																										if v1493 != 0 {
																											return int32(0)
																										} else {
																											v1498 = v1488
																											m.G0 = v673 + int32(32)
																											if v1498 < int32(0) {
																												v1509 = int32(-140)
																											} else {
																												v1509 = v1498
																											}
																											v1512 = v1509
																											m.G0 = v14 + int32(16)
																											return v1512
																										}
																									} else {
																										F_wolfSSL_Free(m, v1482)
																										mBase = m.M
																										v1486 = m.ExcPending
																										if v1486 != 0 {
																											return int32(0)
																										} else {
																											v1488 = v1478
																											F_wolfSSL_Free(m, v878)
																											mBase = m.M
																											v1493 = m.ExcPending
																											if v1493 != 0 {
																												return int32(0)
																											} else {
																												v1498 = v1488
																												m.G0 = v673 + int32(32)
																												if v1498 < int32(0) {
																													v1509 = int32(-140)
																												} else {
																													v1509 = v1498
																												}
																												v1512 = v1509
																												m.G0 = v14 + int32(16)
																												return v1512
																											}
																										}
																									}
																								}
																							}
																						} else {
																							v1198 = v673 + int32(28)
																							v1200 = v673 + int32(20)
																							v1201 = int32(0)
																							v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 0, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200)), 0, 4))) = v1201
																							v1212 = int32(-132)
																							v1214 = v1209 + int32(1)
																							if base.Ui32(l1) < base.Ui32(v1214) {
																								v1375 = v1212
																								v1393 = v1375
																							} else {
																								v1217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1209)), 0, 1))))
																								v1218 = base.I32_extend8_s(v1217)
																								if int32(0) <= v1218 {
																									v1353 = v1217
																									v1356 = v1214
																									if base.Ui32(l1) < base.Ui32(v1353+v1356) {
																										v1375 = int32(-132)
																										v1393 = v1375
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 0, 4))) = v1356
																										if v1353 == int32(0) {
																											v1393 = int32(0)
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200)), 0, 4))) = v1353
																											v1375 = v1353
																											v1393 = v1375
																										}
																									}
																								} else {
																									v1222 = v1217 & int32(127)
																									if v1218 != int32(-128) {
																										if v1222 == int32(1) {
																											v1242 = v1209 + int32(2)
																											if base.Ui32(l1) < base.Ui32(v1242) {
																												v1375 = v1212
																												v1393 = v1375
																											} else {
																												v1244 = int32(128)
																												v1245 = v1242
																												v1246 = int32(3)
																												v1247 = v1217 & v1246
																												if base.Ui32(v1246) <= base.Ui32(v1222-int32(1)) {
																													v1254 = v1217 & int32(124)
																													v1257 = v1209 + v1254 + int32(1)
																													v1262 = v1254
																													for {
																														v1271 = v1262 - int32(4)
																														if v1271 != 0 {
																															v1262 = v1271
																															continue
																														} else {
																															break
																														}
																														break
																													}
																													v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1257-int32(4))), 0, 4)))
																													v1281 = int32(8)
																													v1285 = int32(base.Ui32((v1275^base.I32_rotr(v1275, int32(16)))&int32(-16711936))>>(uint(v1281)%32)) ^ base.I32_rotr(v1275, v1281)
																													if v1247 == int32(0) {
																														v1325 = v1285
																													} else {
																														v1292 = v1285
																														v1295 = v1257
																														v1305 = v1292
																														v1306 = l0 + v1295
																														v1307 = v1247
																														for {
																															v1313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1306)), 0, 1))))
																															v1316 = v1313 | v1305<<(uint(int32(8))%32)
																															v1317 = int32(1)
																															v1320 = v1307 - v1317
																															if v1320 != 0 {
																																v1305 = v1316
																																v1306 = v1306 + v1317
																																v1307 = v1320
																																continue
																															} else {
																																break
																															}
																															break
																														}
																														v1325 = v1316
																													}
																												} else {
																													v1292 = int32(0)
																													v1295 = v1214
																													v1305 = v1292
																													v1306 = l0 + v1295
																													v1307 = v1247
																													for {
																														v1313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1306)), 0, 1))))
																														v1316 = v1313 | v1305<<(uint(int32(8))%32)
																														v1317 = int32(1)
																														v1320 = v1307 - v1317
																														if v1320 != 0 {
																															v1305 = v1316
																															v1306 = v1306 + v1317
																															v1307 = v1320
																															continue
																														} else {
																															break
																														}
																														break
																													}
																													v1325 = v1316
																												}
																												v1337 = v1325
																												v1340 = v1245
																												v1343 = v1244
																												v1345 = int32(-140)
																												if v1337 < int32(0) {
																													v1375 = v1345
																													v1393 = v1375
																												} else {
																													if base.Ui32(v1337) < base.Ui32(v1343) {
																														v1375 = v1345
																														v1393 = v1375
																													} else {
																														v1353 = v1337
																														v1356 = v1340
																														if base.Ui32(l1) < base.Ui32(v1353+v1356) {
																															v1375 = int32(-132)
																															v1393 = v1375
																														} else {
																															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 0, 4))) = v1356
																															if v1353 == int32(0) {
																																v1393 = int32(0)
																															} else {
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200)), 0, 4))) = v1353
																																v1375 = v1353
																																v1393 = v1375
																															}
																														}
																													}
																												}
																											}
																										} else {
																											if base.Ui32(int32(4)) < base.Ui32(v1222) {
																												v1393 = int32(-140)
																											} else {
																												v1236 = int32(1) << (uint(v1222<<(uint(int32(3))%32)-int32(8)) % 32)
																												v1237 = v1214 + v1222
																												if base.Ui32(l1) < base.Ui32(v1237) {
																													v1375 = v1212
																													v1393 = v1375
																												} else {
																													if v1222 != 0 {
																														v1244 = v1236
																														v1245 = v1237
																														v1246 = int32(3)
																														v1247 = v1217 & v1246
																														if base.Ui32(v1246) <= base.Ui32(v1222-int32(1)) {
																															v1254 = v1217 & int32(124)
																															v1257 = v1209 + v1254 + int32(1)
																															v1262 = v1254
																															for {
																																v1271 = v1262 - int32(4)
																																if v1271 != 0 {
																																	v1262 = v1271
																																	continue
																																} else {
																																	break
																																}
																																break
																															}
																															v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1257-int32(4))), 0, 4)))
																															v1281 = int32(8)
																															v1285 = int32(base.Ui32((v1275^base.I32_rotr(v1275, int32(16)))&int32(-16711936))>>(uint(v1281)%32)) ^ base.I32_rotr(v1275, v1281)
																															if v1247 == int32(0) {
																																v1325 = v1285
																															} else {
																																v1292 = v1285
																																v1295 = v1257
																																v1305 = v1292
																																v1306 = l0 + v1295
																																v1307 = v1247
																																for {
																																	v1313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1306)), 0, 1))))
																																	v1316 = v1313 | v1305<<(uint(int32(8))%32)
																																	v1317 = int32(1)
																																	v1320 = v1307 - v1317
																																	if v1320 != 0 {
																																		v1305 = v1316
																																		v1306 = v1306 + v1317
																																		v1307 = v1320
																																		continue
																																	} else {
																																		break
																																	}
																																	break
																																}
																																v1325 = v1316
																															}
																														} else {
																															v1292 = int32(0)
																															v1295 = v1214
																															v1305 = v1292
																															v1306 = l0 + v1295
																															v1307 = v1247
																															for {
																																v1313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1306)), 0, 1))))
																																v1316 = v1313 | v1305<<(uint(int32(8))%32)
																																v1317 = int32(1)
																																v1320 = v1307 - v1317
																																if v1320 != 0 {
																																	v1305 = v1316
																																	v1306 = v1306 + v1317
																																	v1307 = v1320
																																	continue
																																} else {
																																	break
																																}
																																break
																															}
																															v1325 = v1316
																														}
																														v1337 = v1325
																														v1340 = v1245
																														v1343 = v1244
																													} else {
																														v1337 = int32(0)
																														v1340 = v1214
																														v1343 = v1236
																													}
																													v1345 = int32(-140)
																													if v1337 < int32(0) {
																														v1375 = v1345
																														v1393 = v1375
																													} else {
																														if base.Ui32(v1337) < base.Ui32(v1343) {
																															v1375 = v1345
																															v1393 = v1375
																														} else {
																															v1353 = v1337
																															v1356 = v1340
																															if base.Ui32(l1) < base.Ui32(v1353+v1356) {
																																v1375 = int32(-132)
																																v1393 = v1375
																															} else {
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 0, 4))) = v1356
																																if v1353 == int32(0) {
																																	v1393 = int32(0)
																																} else {
																																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200)), 0, 4))) = v1353
																																	v1375 = v1353
																																	v1393 = v1375
																																}
																															}
																														}
																													}
																												}
																											}
																										}
																									} else {
																										v1236 = v1201
																										v1237 = v1214 + v1222
																										if base.Ui32(l1) < base.Ui32(v1237) {
																											v1375 = v1212
																											v1393 = v1375
																										} else {
																											if v1222 != 0 {
																												v1244 = v1236
																												v1245 = v1237
																												v1246 = int32(3)
																												v1247 = v1217 & v1246
																												if base.Ui32(v1246) <= base.Ui32(v1222-int32(1)) {
																													v1254 = v1217 & int32(124)
																													v1257 = v1209 + v1254 + int32(1)
																													v1262 = v1254
																													for {
																														v1271 = v1262 - int32(4)
																														if v1271 != 0 {
																															v1262 = v1271
																															continue
																														} else {
																															break
																														}
																														break
																													}
																													v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1257-int32(4))), 0, 4)))
																													v1281 = int32(8)
																													v1285 = int32(base.Ui32((v1275^base.I32_rotr(v1275, int32(16)))&int32(-16711936))>>(uint(v1281)%32)) ^ base.I32_rotr(v1275, v1281)
																													if v1247 == int32(0) {
																														v1325 = v1285
																													} else {
																														v1292 = v1285
																														v1295 = v1257
																														v1305 = v1292
																														v1306 = l0 + v1295
																														v1307 = v1247
																														for {
																															v1313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1306)), 0, 1))))
																															v1316 = v1313 | v1305<<(uint(int32(8))%32)
																															v1317 = int32(1)
																															v1320 = v1307 - v1317
																															if v1320 != 0 {
																																v1305 = v1316
																																v1306 = v1306 + v1317
																																v1307 = v1320
																																continue
																															} else {
																																break
																															}
																															break
																														}
																														v1325 = v1316
																													}
																												} else {
																													v1292 = int32(0)
																													v1295 = v1214
																													v1305 = v1292
																													v1306 = l0 + v1295
																													v1307 = v1247
																													for {
																														v1313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1306)), 0, 1))))
																														v1316 = v1313 | v1305<<(uint(int32(8))%32)
																														v1317 = int32(1)
																														v1320 = v1307 - v1317
																														if v1320 != 0 {
																															v1305 = v1316
																															v1306 = v1306 + v1317
																															v1307 = v1320
																															continue
																														} else {
																															break
																														}
																														break
																													}
																													v1325 = v1316
																												}
																												v1337 = v1325
																												v1340 = v1245
																												v1343 = v1244
																											} else {
																												v1337 = int32(0)
																												v1340 = v1214
																												v1343 = v1236
																											}
																											v1345 = int32(-140)
																											if v1337 < int32(0) {
																												v1375 = v1345
																												v1393 = v1375
																											} else {
																												if base.Ui32(v1337) < base.Ui32(v1343) {
																													v1375 = v1345
																													v1393 = v1375
																												} else {
																													v1353 = v1337
																													v1356 = v1340
																													if base.Ui32(l1) < base.Ui32(v1353+v1356) {
																														v1375 = int32(-132)
																														v1393 = v1375
																													} else {
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 0, 4))) = v1356
																														if v1353 == int32(0) {
																															v1393 = int32(0)
																														} else {
																															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200)), 0, 4))) = v1353
																															v1375 = v1353
																															v1393 = v1375
																														}
																													}
																												}
																											}
																										}
																									}
																								}
																							}
																							if v1393 < int32(0) {
																								v1468 = v1393
																								v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 0, 4)))
																								if v1472 == int32(0) {
																									v1478 = v1468
																									v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4, 4)))
																									if v1482 == int32(0) {
																										v1488 = v1478
																										F_wolfSSL_Free(m, v878)
																										mBase = m.M
																										v1493 = m.ExcPending
																										if v1493 != 0 {
																											return int32(0)
																										} else {
																											v1498 = v1488
																											m.G0 = v673 + int32(32)
																											if v1498 < int32(0) {
																												v1509 = int32(-140)
																											} else {
																												v1509 = v1498
																											}
																											v1512 = v1509
																											m.G0 = v14 + int32(16)
																											return v1512
																										}
																									} else {
																										F_wolfSSL_Free(m, v1482)
																										mBase = m.M
																										v1486 = m.ExcPending
																										if v1486 != 0 {
																											return int32(0)
																										} else {
																											v1488 = v1478
																											F_wolfSSL_Free(m, v878)
																											mBase = m.M
																											v1493 = m.ExcPending
																											if v1493 != 0 {
																												return int32(0)
																											} else {
																												v1498 = v1488
																												m.G0 = v673 + int32(32)
																												if v1498 < int32(0) {
																													v1509 = int32(-140)
																												} else {
																													v1509 = v1498
																												}
																												v1512 = v1509
																												m.G0 = v14 + int32(16)
																												return v1512
																											}
																										}
																									}
																								} else {
																									F_wolfSSL_Free(m, v1472)
																									mBase = m.M
																									v1476 = m.ExcPending
																									if v1476 != 0 {
																										return int32(0)
																									} else {
																										v1478 = v1468
																										v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4, 4)))
																										if v1482 == int32(0) {
																											v1488 = v1478
																											F_wolfSSL_Free(m, v878)
																											mBase = m.M
																											v1493 = m.ExcPending
																											if v1493 != 0 {
																												return int32(0)
																											} else {
																												v1498 = v1488
																												m.G0 = v673 + int32(32)
																												if v1498 < int32(0) {
																													v1509 = int32(-140)
																												} else {
																													v1509 = v1498
																												}
																												v1512 = v1509
																												m.G0 = v14 + int32(16)
																												return v1512
																											}
																										} else {
																											F_wolfSSL_Free(m, v1482)
																											mBase = m.M
																											v1486 = m.ExcPending
																											if v1486 != 0 {
																												return int32(0)
																											} else {
																												v1488 = v1478
																												F_wolfSSL_Free(m, v878)
																												mBase = m.M
																												v1493 = m.ExcPending
																												if v1493 != 0 {
																													return int32(0)
																												} else {
																													v1498 = v1488
																													m.G0 = v673 + int32(32)
																													if v1498 < int32(0) {
																														v1509 = int32(-140)
																													} else {
																														v1509 = v1498
																													}
																													v1512 = v1509
																													m.G0 = v14 + int32(16)
																													return v1512
																												}
																											}
																										}
																									}
																								}
																							} else {
																								v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 20, 4)))
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 16, 4))) = v1396
																								v1398 = F_wolfSSL_Malloc(m, v1396)
																								mBase = m.M
																								v1399 = m.ExcPending
																								if v1399 != 0 {
																									return int32(0)
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4, 4))) = v1398
																									if v1398 == int32(0) {
																										v1468 = int32(-125)
																										v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 0, 4)))
																										if v1472 == int32(0) {
																											v1478 = v1468
																											v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4, 4)))
																											if v1482 == int32(0) {
																												v1488 = v1478
																												F_wolfSSL_Free(m, v878)
																												mBase = m.M
																												v1493 = m.ExcPending
																												if v1493 != 0 {
																													return int32(0)
																												} else {
																													v1498 = v1488
																													m.G0 = v673 + int32(32)
																													if v1498 < int32(0) {
																														v1509 = int32(-140)
																													} else {
																														v1509 = v1498
																													}
																													v1512 = v1509
																													m.G0 = v14 + int32(16)
																													return v1512
																												}
																											} else {
																												F_wolfSSL_Free(m, v1482)
																												mBase = m.M
																												v1486 = m.ExcPending
																												if v1486 != 0 {
																													return int32(0)
																												} else {
																													v1488 = v1478
																													F_wolfSSL_Free(m, v878)
																													mBase = m.M
																													v1493 = m.ExcPending
																													if v1493 != 0 {
																														return int32(0)
																													} else {
																														v1498 = v1488
																														m.G0 = v673 + int32(32)
																														if v1498 < int32(0) {
																															v1509 = int32(-140)
																														} else {
																															v1509 = v1498
																														}
																														v1512 = v1509
																														m.G0 = v14 + int32(16)
																														return v1512
																													}
																												}
																											}
																										} else {
																											F_wolfSSL_Free(m, v1472)
																											mBase = m.M
																											v1476 = m.ExcPending
																											if v1476 != 0 {
																												return int32(0)
																											} else {
																												v1478 = v1468
																												v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4, 4)))
																												if v1482 == int32(0) {
																													v1488 = v1478
																													F_wolfSSL_Free(m, v878)
																													mBase = m.M
																													v1493 = m.ExcPending
																													if v1493 != 0 {
																														return int32(0)
																													} else {
																														v1498 = v1488
																														m.G0 = v673 + int32(32)
																														if v1498 < int32(0) {
																															v1509 = int32(-140)
																														} else {
																															v1509 = v1498
																														}
																														v1512 = v1509
																														m.G0 = v14 + int32(16)
																														return v1512
																													}
																												} else {
																													F_wolfSSL_Free(m, v1482)
																													mBase = m.M
																													v1486 = m.ExcPending
																													if v1486 != 0 {
																														return int32(0)
																													} else {
																														v1488 = v1478
																														F_wolfSSL_Free(m, v878)
																														mBase = m.M
																														v1493 = m.ExcPending
																														if v1493 != 0 {
																															return int32(0)
																														} else {
																															v1498 = v1488
																															m.G0 = v673 + int32(32)
																															if v1498 < int32(0) {
																																v1509 = int32(-140)
																															} else {
																																v1509 = v1498
																															}
																															v1512 = v1509
																															m.G0 = v14 + int32(16)
																															return v1512
																														}
																													}
																												}
																											}
																										}
																									} else {
																										v1404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 28, 4)))
																										v1405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 16, 4)))
																										if base.Ui32(l1) < base.Ui32(v1404+v1405) {
																											v1468 = int32(-125)
																											v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 0, 4)))
																											if v1472 == int32(0) {
																												v1478 = v1468
																												v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4, 4)))
																												if v1482 == int32(0) {
																													v1488 = v1478
																													F_wolfSSL_Free(m, v878)
																													mBase = m.M
																													v1493 = m.ExcPending
																													if v1493 != 0 {
																														return int32(0)
																													} else {
																														v1498 = v1488
																														m.G0 = v673 + int32(32)
																														if v1498 < int32(0) {
																															v1509 = int32(-140)
																														} else {
																															v1509 = v1498
																														}
																														v1512 = v1509
																														m.G0 = v14 + int32(16)
																														return v1512
																													}
																												} else {
																													F_wolfSSL_Free(m, v1482)
																													mBase = m.M
																													v1486 = m.ExcPending
																													if v1486 != 0 {
																														return int32(0)
																													} else {
																														v1488 = v1478
																														F_wolfSSL_Free(m, v878)
																														mBase = m.M
																														v1493 = m.ExcPending
																														if v1493 != 0 {
																															return int32(0)
																														} else {
																															v1498 = v1488
																															m.G0 = v673 + int32(32)
																															if v1498 < int32(0) {
																																v1509 = int32(-140)
																															} else {
																																v1509 = v1498
																															}
																															v1512 = v1509
																															m.G0 = v14 + int32(16)
																															return v1512
																														}
																													}
																												}
																											} else {
																												F_wolfSSL_Free(m, v1472)
																												mBase = m.M
																												v1476 = m.ExcPending
																												if v1476 != 0 {
																													return int32(0)
																												} else {
																													v1478 = v1468
																													v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4, 4)))
																													if v1482 == int32(0) {
																														v1488 = v1478
																														F_wolfSSL_Free(m, v878)
																														mBase = m.M
																														v1493 = m.ExcPending
																														if v1493 != 0 {
																															return int32(0)
																														} else {
																															v1498 = v1488
																															m.G0 = v673 + int32(32)
																															if v1498 < int32(0) {
																																v1509 = int32(-140)
																															} else {
																																v1509 = v1498
																															}
																															v1512 = v1509
																															m.G0 = v14 + int32(16)
																															return v1512
																														}
																													} else {
																														F_wolfSSL_Free(m, v1482)
																														mBase = m.M
																														v1486 = m.ExcPending
																														if v1486 != 0 {
																															return int32(0)
																														} else {
																															v1488 = v1478
																															F_wolfSSL_Free(m, v878)
																															mBase = m.M
																															v1493 = m.ExcPending
																															if v1493 != 0 {
																																return int32(0)
																															} else {
																																v1498 = v1488
																																m.G0 = v673 + int32(32)
																																if v1498 < int32(0) {
																																	v1509 = int32(-140)
																																} else {
																																	v1509 = v1498
																																}
																																v1512 = v1509
																																m.G0 = v14 + int32(16)
																																return v1512
																															}
																														}
																													}
																												}
																											}
																										} else {
																											if v1405 != 0 {
																												base.MemoryCopy(m, v1398, l0+v1404, v1405)
																											} else {
																											}
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 20, 4))) = int32(1)
																											v1412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 28, 4)))
																											v1413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 16, 4)))
																											v1414 = v1412 + v1413
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 28, 4))) = v1414
																											if base.Ui32(v1414) < base.Ui32(l1) {
																												v1417 = int32(0)
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 12, 4))) = v1417
																												v1421 = int32(12)
																												v1424 = m.G0
																												v1426 = v1424 - int32(48)
																												m.G0 = v1426
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 40, 4))) = v1417
																												v1430, v1430__h = 0x0, 0x0
																												base.Simd_p_v128_store(m, v1426, int32(24), v1430, v1430__h)
																												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 16, 8))) = int64(0)
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 12, 4))) = v1417
																												v1437 = int32(4)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 40, 1))) = uint8(v1437)
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 24, 4))) = v1426 + v1421
																												v1447 = F_GetASN_Items(m, int32(15939928), v1426+int32(16), int32(1), v1417, l0, v673+int32(28), l1)
																												mBase = m.M
																												if v1447 == v1417 {
																													v1450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 12, 4)))
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673+v1421)), 0, 4))) = v1450
																													v1452 = v1450
																												} else {
																													v1452 = v1447
																												}
																												m.G0 = v1426 + int32(48)
																												if int32(0) <= v1452 {
																													v1458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 12, 4)))
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 20, 4))) = v1458
																												} else {
																												}
																												v1460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 28, 4)))
																												v1461 = v1460
																											} else {
																												v1461 = v1414
																											}
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 4))) = v1461
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v878
																											v1498 = int32(0)
																											m.G0 = v673 + int32(32)
																											if v1498 < int32(0) {
																												v1509 = int32(-140)
																											} else {
																												v1509 = v1498
																											}
																											v1512 = v1509
																											m.G0 = v14 + int32(16)
																											return v1512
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
