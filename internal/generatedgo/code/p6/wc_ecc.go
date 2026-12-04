package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ecc_copy_point(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	v4 = int32(-170)
	if l0 == int32(0) {
		v134 = v4
	} else {
		if l1 == int32(0) {
			v134 = v4
		} else {
			v9 = int32(0)
			v18 = base.B2i32(l0 == v9) | base.B2i32(l1 == v9)
			if v18 != 0 {
				v19 = int32(-98)
			} else {
				v19 = v9
			}
			v21 = base.B2i32(l0 == l1)
			if l0 == l1 {
				v22 = v19
			} else {
				v22 = int32(-98)
			}
			if l0 == l1 {
				v46 = v22
			} else {
				if v18 != 0 {
					v46 = v22
				} else {
					v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
					v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
					if base.Ui32(v25) < base.Ui32(v24) {
						v46 = int32(-98)
					} else {
						if v24 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
						} else {
							v32 = v24 << (uint(int32(2)) % 32)
							if v32 == int32(0) {
							} else {
								v35 = int32(8)
								base.MemoryCopy(m, l1+v35, l0+v35, v32)
							}
						}
						v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v41)
						v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v43)
						v46 = int32(0)
					}
				}
			}
			if v46 != 0 {
				v134 = v46
			} else {
				v48 = int32(2060)
				v49 = l0 + v48
				v51 = l1 + v48
				v52 = int32(0)
				v61 = base.B2i32(v49 == v52) | base.B2i32(v51 == v52)
				if v61 != 0 {
					v62 = int32(-98)
				} else {
					v62 = v52
				}
				v64 = base.B2i32(v49 == v51)
				if v49 == v51 {
					v65 = v62
				} else {
					v65 = int32(-98)
				}
				if v49 == v51 {
					v89 = v65
				} else {
					if v61 != 0 {
						v89 = v65
					} else {
						v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 2))))
						v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))))
						if base.Ui32(v68) < base.Ui32(v67) {
							v89 = int32(-98)
						} else {
							if v67 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = int32(0)
							} else {
								v75 = v67 << (uint(int32(2)) % 32)
								if v75 == int32(0) {
								} else {
									v136 = int32(2068)
									base.MemoryCopy(m, l1+v136, l0+v136, v75)
								}
							}
							v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v84)
							v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 1))) = uint8(v86)
							v89 = int32(0)
						}
					}
				}
				if v89 != 0 {
					v134 = v89
				} else {
					v91 = int32(4120)
					v92 = l0 + v91
					v94 = l1 + v91
					v95 = int32(0)
					v104 = base.B2i32(v92 == v95) | base.B2i32(v94 == v95)
					if v104 != 0 {
						v105 = int32(-98)
					} else {
						v105 = v95
					}
					v107 = base.B2i32(v92 == v94)
					if v92 == v94 {
						v108 = v105
					} else {
						v108 = int32(-98)
					}
					if v92 == v94 {
						v132 = v108
					} else {
						if v104 != 0 {
							v132 = v108
						} else {
							v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 2))))
							v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 2, 2))))
							if base.Ui32(v111) < base.Ui32(v110) {
								v132 = int32(-98)
							} else {
								if v110 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4))) = int32(0)
								} else {
									v118 = v110 << (uint(int32(2)) % 32)
									if v118 == int32(0) {
									} else {
										v138 = int32(4128)
										base.MemoryCopy(m, l1+v138, l0+v138, v118)
									}
								}
								v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 2))) = uint16(v127)
								v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 1))) = uint8(v129)
								v132 = int32(0)
							}
						}
					}
					v134 = v132
				}
			}
		}
	}
	return v134
}
func F_wc_ecc_get_curve_id_from_params(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v527 int32
	_ = v527
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v576 int32
	_ = v576
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v605 int32
	_ = v605
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v626 int32
	_ = v626
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v658 int32
	_ = v658
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v679 int32
	_ = v679
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v707 int32
	_ = v707
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v728 int32
	_ = v728
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v756 int32
	_ = v756
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v777 int32
	_ = v777
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v805 int32
	_ = v805
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v826 int32
	_ = v826
	var v834 int32
	_ = v834
	var v836 int32
	_ = v836
	var v854 int32
	_ = v854
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v875 int32
	_ = v875
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v904 int32
	_ = v904
	var v908 int32
	_ = v908
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v925 int32
	_ = v925
	var v937 int32
	_ = v937
	var v939 int32
	_ = v939
	var v957 int32
	_ = v957
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v966 int32
	_ = v966
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v978 int32
	_ = v978
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v1006 int32
	_ = v1006
	var v1010 int32
	_ = v1010
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1027 int32
	_ = v1027
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1055 int32
	_ = v1055
	var v1059 int32
	_ = v1059
	var v1062 int32
	_ = v1062
	var v1064 int32
	_ = v1064
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1076 int32
	_ = v1076
	var v1084 int32
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1104 int32
	_ = v1104
	var v1108 int32
	_ = v1108
	var v1111 int32
	_ = v1111
	var v1113 int32
	_ = v1113
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1125 int32
	_ = v1125
	var v1133 int32
	_ = v1133
	var v1135 int32
	_ = v1135
	var v1153 int32
	_ = v1153
	var v1157 int32
	_ = v1157
	var v1160 int32
	_ = v1160
	var v1162 int32
	_ = v1162
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1174 int32
	_ = v1174
	var v1183 int32
	_ = v1183
	var v1185 int32
	_ = v1185
	var v1203 int32
	_ = v1203
	var v1207 int32
	_ = v1207
	var v1210 int32
	_ = v1210
	var v1212 int32
	_ = v1212
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1219 int32
	_ = v1219
	var v1224 int32
	_ = v1224
	var v1236 int32
	_ = v1236
	var v1238 int32
	_ = v1238
	var v1256 int32
	_ = v1256
	var v1260 int32
	_ = v1260
	var v1263 int32
	_ = v1263
	var v1265 int32
	_ = v1265
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1272 int32
	_ = v1272
	var v1277 int32
	_ = v1277
	var v1285 int32
	_ = v1285
	var v1287 int32
	_ = v1287
	var v1305 int32
	_ = v1305
	var v1309 int32
	_ = v1309
	var v1312 int32
	_ = v1312
	var v1314 int32
	_ = v1314
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1321 int32
	_ = v1321
	var v1326 int32
	_ = v1326
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1354 int32
	_ = v1354
	var v1358 int32
	_ = v1358
	var v1361 int32
	_ = v1361
	var v1363 int32
	_ = v1363
	var v1368 int32
	_ = v1368
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1375 int32
	_ = v1375
	var v1383 int32
	_ = v1383
	var v1385 int32
	_ = v1385
	var v1403 int32
	_ = v1403
	var v1407 int32
	_ = v1407
	var v1410 int32
	_ = v1410
	var v1412 int32
	_ = v1412
	var v1417 int32
	_ = v1417
	var v1418 int32
	_ = v1418
	var v1419 int32
	_ = v1419
	var v1424 int32
	_ = v1424
	var v1432 int32
	_ = v1432
	var v1434 int32
	_ = v1434
	var v1452 int32
	_ = v1452
	var v1456 int32
	_ = v1456
	var v1459 int32
	_ = v1459
	var v1461 int32
	_ = v1461
	var v1466 int32
	_ = v1466
	var v1467 int32
	_ = v1467
	var v1468 int32
	_ = v1468
	var v1473 int32
	_ = v1473
	var v1482 int32
	_ = v1482
	var v1484 int32
	_ = v1484
	var v1502 int32
	_ = v1502
	var v1506 int32
	_ = v1506
	var v1509 int32
	_ = v1509
	var v1511 int32
	_ = v1511
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1523 int32
	_ = v1523
	var v1532 int32
	_ = v1532
	var v1533 int32
	_ = v1533
	var v1535 int32
	_ = v1535
	v16 = int32(-173)
	if l1 == int32(0) {
		v1535 = v16
	} else {
		if l3 == int32(0) {
			v1535 = v16
		} else {
			if l5 == int32(0) {
				v1535 = v16
			} else {
				if l7 == int32(0) {
					v1535 = v16
				} else {
					if l9 == int32(0) {
						v1535 = v16
					} else {
						if l11 == int32(0) {
							v1535 = v16
						} else {
							v29 = int32(-1)
							switch (l0+int32(1))>>(uint(int32(3))%32) - int32(28) {
							case 0:
								v40 = m.G0
								v42 = v40 - int32(4128)
								m.G0 = v42
								if l1 == int32(0) {
									v81 = int32(-173)
								} else {
									v60 = int32(0)
									v64 = F_sp_init_multi(m, v42+int32(2064), v42, v60, v60, v60, v60)
									mBase = m.M
									if v64 != 0 {
										v81 = v64
									} else {
										v67 = F_sp_read_unsigned_bin(m, v42+int32(2064), l1, l2)
										mBase = m.M
										if v67 != 0 {
											v76 = v67
										} else {
											v69 = F_sp_read_radix(m, v42, int32(8819932), int32(16))
											mBase = m.M
											if v69 != 0 {
												v76 = v69
											} else {
												v74 = F_sp_cmp(m, v42+int32(2064), v42)
												mBase = m.M
												if v74 != 0 {
													v75 = int32(-1)
												} else {
													v75 = int32(0)
												}
												v76 = v75
											}
										}
										F_sp_clear(m, v42+int32(2064))
										mBase = m.M
										F_sp_clear(m, v42)
										mBase = m.M
										v81 = v76
									}
								}
								m.G0 = v42 + int32(4128)
								if v81 != 0 {
									v1535 = v29
								} else {
									v89 = m.G0
									v91 = v89 - int32(4128)
									m.G0 = v91
									if l3 == int32(0) {
										v130 = int32(-173)
									} else {
										v109 = int32(0)
										v113 = F_sp_init_multi(m, v91+int32(2064), v91, v109, v109, v109, v109)
										mBase = m.M
										if v113 != 0 {
											v130 = v113
										} else {
											v116 = F_sp_read_unsigned_bin(m, v91+int32(2064), l3, l4)
											mBase = m.M
											if v116 != 0 {
												v125 = v116
											} else {
												v118 = F_sp_read_radix(m, v91, int32(8783777), int32(16))
												mBase = m.M
												if v118 != 0 {
													v125 = v118
												} else {
													v123 = F_sp_cmp(m, v91+int32(2064), v91)
													mBase = m.M
													if v123 != 0 {
														v124 = int32(-1)
													} else {
														v124 = int32(0)
													}
													v125 = v124
												}
											}
											F_sp_clear(m, v91+int32(2064))
											mBase = m.M
											F_sp_clear(m, v91)
											mBase = m.M
											v130 = v125
										}
									}
									m.G0 = v91 + int32(4128)
									if v130 != 0 {
										v1535 = v29
									} else {
										v138 = m.G0
										v140 = v138 - int32(4128)
										m.G0 = v140
										if l5 == int32(0) {
											v179 = int32(-173)
										} else {
											v158 = int32(0)
											v162 = F_sp_init_multi(m, v140+int32(2064), v140, v158, v158, v158, v158)
											mBase = m.M
											if v162 != 0 {
												v179 = v162
											} else {
												v165 = F_sp_read_unsigned_bin(m, v140+int32(2064), l5, l6)
												mBase = m.M
												if v165 != 0 {
													v174 = v165
												} else {
													v167 = F_sp_read_radix(m, v140, int32(8814013), int32(16))
													mBase = m.M
													if v167 != 0 {
														v174 = v167
													} else {
														v172 = F_sp_cmp(m, v140+int32(2064), v140)
														mBase = m.M
														if v172 != 0 {
															v173 = int32(-1)
														} else {
															v173 = int32(0)
														}
														v174 = v173
													}
												}
												F_sp_clear(m, v140+int32(2064))
												mBase = m.M
												F_sp_clear(m, v140)
												mBase = m.M
												v179 = v174
											}
										}
										m.G0 = v140 + int32(4128)
										if v179 != 0 {
											v1535 = v29
										} else {
											v187 = m.G0
											v189 = v187 - int32(4128)
											m.G0 = v189
											if l7 == int32(0) {
												v228 = int32(-173)
											} else {
												v207 = int32(0)
												v211 = F_sp_init_multi(m, v189+int32(2064), v189, v207, v207, v207, v207)
												mBase = m.M
												if v211 != 0 {
													v228 = v211
												} else {
													v214 = F_sp_read_unsigned_bin(m, v189+int32(2064), l7, l8)
													mBase = m.M
													if v214 != 0 {
														v223 = v214
													} else {
														v216 = F_sp_read_radix(m, v189, int32(8795274), int32(16))
														mBase = m.M
														if v216 != 0 {
															v223 = v216
														} else {
															v221 = F_sp_cmp(m, v189+int32(2064), v189)
															mBase = m.M
															if v221 != 0 {
																v222 = int32(-1)
															} else {
																v222 = int32(0)
															}
															v223 = v222
														}
													}
													F_sp_clear(m, v189+int32(2064))
													mBase = m.M
													F_sp_clear(m, v189)
													mBase = m.M
													v228 = v223
												}
											}
											m.G0 = v189 + int32(4128)
											if v228 != 0 {
												v1535 = v29
											} else {
												v236 = m.G0
												v238 = v236 - int32(4128)
												m.G0 = v238
												if l9 == int32(0) {
													v277 = int32(-173)
												} else {
													v256 = int32(0)
													v260 = F_sp_init_multi(m, v238+int32(2064), v238, v256, v256, v256, v256)
													mBase = m.M
													if v260 != 0 {
														v277 = v260
													} else {
														v263 = F_sp_read_unsigned_bin(m, v238+int32(2064), l9, l10)
														mBase = m.M
														if v263 != 0 {
															v272 = v263
														} else {
															v265 = F_sp_read_radix(m, v238, int32(8819715), int32(16))
															mBase = m.M
															if v265 != 0 {
																v272 = v265
															} else {
																v270 = F_sp_cmp(m, v238+int32(2064), v238)
																mBase = m.M
																if v270 != 0 {
																	v271 = int32(-1)
																} else {
																	v271 = int32(0)
																}
																v272 = v271
															}
														}
														F_sp_clear(m, v238+int32(2064))
														mBase = m.M
														F_sp_clear(m, v238)
														mBase = m.M
														v277 = v272
													}
												}
												m.G0 = v238 + int32(4128)
												if v277 != 0 {
													v1535 = v29
												} else {
													v286 = m.G0
													v288 = v286 - int32(4128)
													m.G0 = v288
													if l11 == int32(0) {
														v327 = int32(-173)
													} else {
														v306 = int32(0)
														v310 = F_sp_init_multi(m, v288+int32(2064), v288, v306, v306, v306, v306)
														mBase = m.M
														if v310 != 0 {
															v327 = v310
														} else {
															v313 = F_sp_read_unsigned_bin(m, v288+int32(2064), l11, l12)
															mBase = m.M
															if v313 != 0 {
																v322 = v313
															} else {
																v315 = F_sp_read_radix(m, v288, int32(8814818), int32(16))
																mBase = m.M
																if v315 != 0 {
																	v322 = v315
																} else {
																	v320 = F_sp_cmp(m, v288+int32(2064), v288)
																	mBase = m.M
																	if v320 != 0 {
																		v321 = int32(-1)
																	} else {
																		v321 = int32(0)
																	}
																	v322 = v321
																}
															}
															F_sp_clear(m, v288+int32(2064))
															mBase = m.M
															F_sp_clear(m, v288)
															mBase = m.M
															v327 = v322
														}
													}
													m.G0 = v288 + int32(4128)
													if v327 != 0 {
														v1535 = v29
													} else {
														if l13 != int32(1) {
															v1535 = v29
														} else {
															v1532 = int32(18537440)
															v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1532)), 4, 4)))
															v1535 = v1533
														}
													}
												}
											}
										}
									}
								}
							default:
								v1535 = v29
							case 2:
								v339 = m.G0
								v341 = v339 - int32(4128)
								m.G0 = v341
								if l1 == int32(0) {
									v380 = int32(-173)
								} else {
									v359 = int32(0)
									v363 = F_sp_init_multi(m, v341+int32(2064), v341, v359, v359, v359, v359)
									mBase = m.M
									if v363 != 0 {
										v380 = v363
									} else {
										v366 = F_sp_read_unsigned_bin(m, v341+int32(2064), l1, l2)
										mBase = m.M
										if v366 != 0 {
											v375 = v366
										} else {
											v368 = F_sp_read_radix(m, v341, int32(8769776), int32(16))
											mBase = m.M
											if v368 != 0 {
												v375 = v368
											} else {
												v373 = F_sp_cmp(m, v341+int32(2064), v341)
												mBase = m.M
												if v373 != 0 {
													v374 = int32(-1)
												} else {
													v374 = int32(0)
												}
												v375 = v374
											}
										}
										F_sp_clear(m, v341+int32(2064))
										mBase = m.M
										F_sp_clear(m, v341)
										mBase = m.M
										v380 = v375
									}
								}
								m.G0 = v341 + int32(4128)
								if v380 != 0 {
									v1535 = v29
								} else {
									v388 = m.G0
									v390 = v388 - int32(4128)
									m.G0 = v390
									if l3 == int32(0) {
										v429 = int32(-173)
									} else {
										v408 = int32(0)
										v412 = F_sp_init_multi(m, v390+int32(2064), v390, v408, v408, v408, v408)
										mBase = m.M
										if v412 != 0 {
											v429 = v412
										} else {
											v415 = F_sp_read_unsigned_bin(m, v390+int32(2064), l3, l4)
											mBase = m.M
											if v415 != 0 {
												v424 = v415
											} else {
												v417 = F_sp_read_radix(m, v390, int32(8796146), int32(16))
												mBase = m.M
												if v417 != 0 {
													v424 = v417
												} else {
													v422 = F_sp_cmp(m, v390+int32(2064), v390)
													mBase = m.M
													if v422 != 0 {
														v423 = int32(-1)
													} else {
														v423 = int32(0)
													}
													v424 = v423
												}
											}
											F_sp_clear(m, v390+int32(2064))
											mBase = m.M
											F_sp_clear(m, v390)
											mBase = m.M
											v429 = v424
										}
									}
									m.G0 = v390 + int32(4128)
									if v429 != 0 {
										v1535 = v29
									} else {
										v437 = m.G0
										v439 = v437 - int32(4128)
										m.G0 = v439
										if l5 == int32(0) {
											v478 = int32(-173)
										} else {
											v457 = int32(0)
											v461 = F_sp_init_multi(m, v439+int32(2064), v439, v457, v457, v457, v457)
											mBase = m.M
											if v461 != 0 {
												v478 = v461
											} else {
												v464 = F_sp_read_unsigned_bin(m, v439+int32(2064), l5, l6)
												mBase = m.M
												if v464 != 0 {
													v473 = v464
												} else {
													v466 = F_sp_read_radix(m, v439, int32(8800386), int32(16))
													mBase = m.M
													if v466 != 0 {
														v473 = v466
													} else {
														v471 = F_sp_cmp(m, v439+int32(2064), v439)
														mBase = m.M
														if v471 != 0 {
															v472 = int32(-1)
														} else {
															v472 = int32(0)
														}
														v473 = v472
													}
												}
												F_sp_clear(m, v439+int32(2064))
												mBase = m.M
												F_sp_clear(m, v439)
												mBase = m.M
												v478 = v473
											}
										}
										m.G0 = v439 + int32(4128)
										if v478 != 0 {
											v1535 = v29
										} else {
											v486 = m.G0
											v488 = v486 - int32(4128)
											m.G0 = v488
											if l7 == int32(0) {
												v527 = int32(-173)
											} else {
												v506 = int32(0)
												v510 = F_sp_init_multi(m, v488+int32(2064), v488, v506, v506, v506, v506)
												mBase = m.M
												if v510 != 0 {
													v527 = v510
												} else {
													v513 = F_sp_read_unsigned_bin(m, v488+int32(2064), l7, l8)
													mBase = m.M
													if v513 != 0 {
														v522 = v513
													} else {
														v515 = F_sp_read_radix(m, v488, int32(8798203), int32(16))
														mBase = m.M
														if v515 != 0 {
															v522 = v515
														} else {
															v520 = F_sp_cmp(m, v488+int32(2064), v488)
															mBase = m.M
															if v520 != 0 {
																v521 = int32(-1)
															} else {
																v521 = int32(0)
															}
															v522 = v521
														}
													}
													F_sp_clear(m, v488+int32(2064))
													mBase = m.M
													F_sp_clear(m, v488)
													mBase = m.M
													v527 = v522
												}
											}
											m.G0 = v488 + int32(4128)
											if v527 != 0 {
												v1535 = v29
											} else {
												v535 = m.G0
												v537 = v535 - int32(4128)
												m.G0 = v537
												if l9 == int32(0) {
													v576 = int32(-173)
												} else {
													v555 = int32(0)
													v559 = F_sp_init_multi(m, v537+int32(2064), v537, v555, v555, v555, v555)
													mBase = m.M
													if v559 != 0 {
														v576 = v559
													} else {
														v562 = F_sp_read_unsigned_bin(m, v537+int32(2064), l9, l10)
														mBase = m.M
														if v562 != 0 {
															v571 = v562
														} else {
															v564 = F_sp_read_radix(m, v537, int32(8770278), int32(16))
															mBase = m.M
															if v564 != 0 {
																v571 = v564
															} else {
																v569 = F_sp_cmp(m, v537+int32(2064), v537)
																mBase = m.M
																if v569 != 0 {
																	v570 = int32(-1)
																} else {
																	v570 = int32(0)
																}
																v571 = v570
															}
														}
														F_sp_clear(m, v537+int32(2064))
														mBase = m.M
														F_sp_clear(m, v537)
														mBase = m.M
														v576 = v571
													}
												}
												m.G0 = v537 + int32(4128)
												if v576 != 0 {
													v1535 = v29
												} else {
													v585 = m.G0
													v587 = v585 - int32(4128)
													m.G0 = v587
													if l11 == int32(0) {
														v626 = int32(-173)
													} else {
														v605 = int32(0)
														v609 = F_sp_init_multi(m, v587+int32(2064), v587, v605, v605, v605, v605)
														mBase = m.M
														if v609 != 0 {
															v626 = v609
														} else {
															v612 = F_sp_read_unsigned_bin(m, v587+int32(2064), l11, l12)
															mBase = m.M
															if v612 != 0 {
																v621 = v612
															} else {
																v614 = F_sp_read_radix(m, v587, int32(8785202), int32(16))
																mBase = m.M
																if v614 != 0 {
																	v621 = v614
																} else {
																	v619 = F_sp_cmp(m, v587+int32(2064), v587)
																	mBase = m.M
																	if v619 != 0 {
																		v620 = int32(-1)
																	} else {
																		v620 = int32(0)
																	}
																	v621 = v620
																}
															}
															F_sp_clear(m, v587+int32(2064))
															mBase = m.M
															F_sp_clear(m, v587)
															mBase = m.M
															v626 = v621
														}
													}
													m.G0 = v587 + int32(4128)
													if v626 != 0 {
														v1535 = v29
													} else {
														if l13 != int32(1) {
															v1535 = v29
														} else {
															v1532 = int32(18537492)
															v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1532)), 4, 4)))
															v1535 = v1533
														}
													}
												}
											}
										}
									}
								}
							case 4:
								v638 = m.G0
								v640 = v638 - int32(4128)
								m.G0 = v640
								if l1 == int32(0) {
									v679 = int32(-173)
								} else {
									v658 = int32(0)
									v662 = F_sp_init_multi(m, v640+int32(2064), v640, v658, v658, v658, v658)
									mBase = m.M
									if v662 != 0 {
										v679 = v662
									} else {
										v665 = F_sp_read_unsigned_bin(m, v640+int32(2064), l1, l2)
										mBase = m.M
										if v665 != 0 {
											v674 = v665
										} else {
											v667 = F_sp_read_radix(m, v640, int32(8769711), int32(16))
											mBase = m.M
											if v667 != 0 {
												v674 = v667
											} else {
												v672 = F_sp_cmp(m, v640+int32(2064), v640)
												mBase = m.M
												if v672 != 0 {
													v673 = int32(-1)
												} else {
													v673 = int32(0)
												}
												v674 = v673
											}
										}
										F_sp_clear(m, v640+int32(2064))
										mBase = m.M
										F_sp_clear(m, v640)
										mBase = m.M
										v679 = v674
									}
								}
								m.G0 = v640 + int32(4128)
								if v679 != 0 {
									v1535 = v29
								} else {
									v687 = m.G0
									v689 = v687 - int32(4128)
									m.G0 = v689
									if l3 == int32(0) {
										v728 = int32(-173)
									} else {
										v707 = int32(0)
										v711 = F_sp_init_multi(m, v689+int32(2064), v689, v707, v707, v707, v707)
										mBase = m.M
										if v711 != 0 {
											v728 = v711
										} else {
											v714 = F_sp_read_unsigned_bin(m, v689+int32(2064), l3, l4)
											mBase = m.M
											if v714 != 0 {
												v723 = v714
											} else {
												v716 = F_sp_read_radix(m, v689, int32(8796081), int32(16))
												mBase = m.M
												if v716 != 0 {
													v723 = v716
												} else {
													v721 = F_sp_cmp(m, v689+int32(2064), v689)
													mBase = m.M
													if v721 != 0 {
														v722 = int32(-1)
													} else {
														v722 = int32(0)
													}
													v723 = v722
												}
											}
											F_sp_clear(m, v689+int32(2064))
											mBase = m.M
											F_sp_clear(m, v689)
											mBase = m.M
											v728 = v723
										}
									}
									m.G0 = v689 + int32(4128)
									if v728 != 0 {
										v1535 = v29
									} else {
										v736 = m.G0
										v738 = v736 - int32(4128)
										m.G0 = v738
										if l5 == int32(0) {
											v777 = int32(-173)
										} else {
											v756 = int32(0)
											v760 = F_sp_init_multi(m, v738+int32(2064), v738, v756, v756, v756, v756)
											mBase = m.M
											if v760 != 0 {
												v777 = v760
											} else {
												v763 = F_sp_read_unsigned_bin(m, v738+int32(2064), l5, l6)
												mBase = m.M
												if v763 != 0 {
													v772 = v763
												} else {
													v765 = F_sp_read_radix(m, v738, int32(8798138), int32(16))
													mBase = m.M
													if v765 != 0 {
														v772 = v765
													} else {
														v770 = F_sp_cmp(m, v738+int32(2064), v738)
														mBase = m.M
														if v770 != 0 {
															v771 = int32(-1)
														} else {
															v771 = int32(0)
														}
														v772 = v771
													}
												}
												F_sp_clear(m, v738+int32(2064))
												mBase = m.M
												F_sp_clear(m, v738)
												mBase = m.M
												v777 = v772
											}
										}
										m.G0 = v738 + int32(4128)
										if v777 != 0 {
											v1535 = v29
										} else {
											v785 = m.G0
											v787 = v785 - int32(4128)
											m.G0 = v787
											if l7 == int32(0) {
												v826 = int32(-173)
											} else {
												v805 = int32(0)
												v809 = F_sp_init_multi(m, v787+int32(2064), v787, v805, v805, v805, v805)
												mBase = m.M
												if v809 != 0 {
													v826 = v809
												} else {
													v812 = F_sp_read_unsigned_bin(m, v787+int32(2064), l7, l8)
													mBase = m.M
													if v812 != 0 {
														v821 = v812
													} else {
														v814 = F_sp_read_radix(m, v787, int32(8819561), int32(16))
														mBase = m.M
														if v814 != 0 {
															v821 = v814
														} else {
															v819 = F_sp_cmp(m, v787+int32(2064), v787)
															mBase = m.M
															if v819 != 0 {
																v820 = int32(-1)
															} else {
																v820 = int32(0)
															}
															v821 = v820
														}
													}
													F_sp_clear(m, v787+int32(2064))
													mBase = m.M
													F_sp_clear(m, v787)
													mBase = m.M
													v826 = v821
												}
											}
											m.G0 = v787 + int32(4128)
											if v826 != 0 {
												v1535 = v29
											} else {
												v834 = m.G0
												v836 = v834 - int32(4128)
												m.G0 = v836
												if l9 == int32(0) {
													v875 = int32(-173)
												} else {
													v854 = int32(0)
													v858 = F_sp_init_multi(m, v836+int32(2064), v836, v854, v854, v854, v854)
													mBase = m.M
													if v858 != 0 {
														v875 = v858
													} else {
														v861 = F_sp_read_unsigned_bin(m, v836+int32(2064), l9, l10)
														mBase = m.M
														if v861 != 0 {
															v870 = v861
														} else {
															v863 = F_sp_read_radix(m, v836, int32(8810983), int32(16))
															mBase = m.M
															if v863 != 0 {
																v870 = v863
															} else {
																v868 = F_sp_cmp(m, v836+int32(2064), v836)
																mBase = m.M
																if v868 != 0 {
																	v869 = int32(-1)
																} else {
																	v869 = int32(0)
																}
																v870 = v869
															}
														}
														F_sp_clear(m, v836+int32(2064))
														mBase = m.M
														F_sp_clear(m, v836)
														mBase = m.M
														v875 = v870
													}
												}
												m.G0 = v836 + int32(4128)
												if v875 != 0 {
													v1535 = v29
												} else {
													v884 = m.G0
													v886 = v884 - int32(4128)
													m.G0 = v886
													if l11 == int32(0) {
														v925 = int32(-173)
													} else {
														v904 = int32(0)
														v908 = F_sp_init_multi(m, v886+int32(2064), v886, v904, v904, v904, v904)
														mBase = m.M
														if v908 != 0 {
															v925 = v908
														} else {
															v911 = F_sp_read_unsigned_bin(m, v886+int32(2064), l11, l12)
															mBase = m.M
															if v911 != 0 {
																v920 = v911
															} else {
																v913 = F_sp_read_radix(m, v886, int32(8813265), int32(16))
																mBase = m.M
																if v913 != 0 {
																	v920 = v913
																} else {
																	v918 = F_sp_cmp(m, v886+int32(2064), v886)
																	mBase = m.M
																	if v918 != 0 {
																		v919 = int32(-1)
																	} else {
																		v919 = int32(0)
																	}
																	v920 = v919
																}
															}
															F_sp_clear(m, v886+int32(2064))
															mBase = m.M
															F_sp_clear(m, v886)
															mBase = m.M
															v925 = v920
														}
													}
													m.G0 = v886 + int32(4128)
													if v925 != 0 {
														v1535 = v29
													} else {
														if l13 != int32(1) {
															v1535 = v29
														} else {
															v1532 = int32(18537544)
															v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1532)), 4, 4)))
															v1535 = v1533
														}
													}
												}
											}
										}
									}
								}
							case 20:
								v937 = m.G0
								v939 = v937 - int32(4128)
								m.G0 = v939
								if l1 == int32(0) {
									v978 = int32(-173)
								} else {
									v957 = int32(0)
									v961 = F_sp_init_multi(m, v939+int32(2064), v939, v957, v957, v957, v957)
									mBase = m.M
									if v961 != 0 {
										v978 = v961
									} else {
										v964 = F_sp_read_unsigned_bin(m, v939+int32(2064), l1, l2)
										mBase = m.M
										if v964 != 0 {
											v973 = v964
										} else {
											v966 = F_sp_read_radix(m, v939, int32(8769837), int32(16))
											mBase = m.M
											if v966 != 0 {
												v973 = v966
											} else {
												v971 = F_sp_cmp(m, v939+int32(2064), v939)
												mBase = m.M
												if v971 != 0 {
													v972 = int32(-1)
												} else {
													v972 = int32(0)
												}
												v973 = v972
											}
										}
										F_sp_clear(m, v939+int32(2064))
										mBase = m.M
										F_sp_clear(m, v939)
										mBase = m.M
										v978 = v973
									}
								}
								m.G0 = v939 + int32(4128)
								if v978 != 0 {
									v1535 = v29
								} else {
									v986 = m.G0
									v988 = v986 - int32(4128)
									m.G0 = v988
									if l3 == int32(0) {
										v1027 = int32(-173)
									} else {
										v1006 = int32(0)
										v1010 = F_sp_init_multi(m, v988+int32(2064), v988, v1006, v1006, v1006, v1006)
										mBase = m.M
										if v1010 != 0 {
											v1027 = v1010
										} else {
											v1013 = F_sp_read_unsigned_bin(m, v988+int32(2064), l3, l4)
											mBase = m.M
											if v1013 != 0 {
												v1022 = v1013
											} else {
												v1015 = F_sp_read_radix(m, v988, int32(8796207), int32(16))
												mBase = m.M
												if v1015 != 0 {
													v1022 = v1015
												} else {
													v1020 = F_sp_cmp(m, v988+int32(2064), v988)
													mBase = m.M
													if v1020 != 0 {
														v1021 = int32(-1)
													} else {
														v1021 = int32(0)
													}
													v1022 = v1021
												}
											}
											F_sp_clear(m, v988+int32(2064))
											mBase = m.M
											F_sp_clear(m, v988)
											mBase = m.M
											v1027 = v1022
										}
									}
									m.G0 = v988 + int32(4128)
									if v1027 != 0 {
										v1535 = v29
									} else {
										v1035 = m.G0
										v1037 = v1035 - int32(4128)
										m.G0 = v1037
										if l5 == int32(0) {
											v1076 = int32(-173)
										} else {
											v1055 = int32(0)
											v1059 = F_sp_init_multi(m, v1037+int32(2064), v1037, v1055, v1055, v1055, v1055)
											mBase = m.M
											if v1059 != 0 {
												v1076 = v1059
											} else {
												v1062 = F_sp_read_unsigned_bin(m, v1037+int32(2064), l5, l6)
												mBase = m.M
												if v1062 != 0 {
													v1071 = v1062
												} else {
													v1064 = F_sp_read_radix(m, v1037, int32(8770110), int32(16))
													mBase = m.M
													if v1064 != 0 {
														v1071 = v1064
													} else {
														v1069 = F_sp_cmp(m, v1037+int32(2064), v1037)
														mBase = m.M
														if v1069 != 0 {
															v1070 = int32(-1)
														} else {
															v1070 = int32(0)
														}
														v1071 = v1070
													}
												}
												F_sp_clear(m, v1037+int32(2064))
												mBase = m.M
												F_sp_clear(m, v1037)
												mBase = m.M
												v1076 = v1071
											}
										}
										m.G0 = v1037 + int32(4128)
										if v1076 != 0 {
											v1535 = v29
										} else {
											v1084 = m.G0
											v1086 = v1084 - int32(4128)
											m.G0 = v1086
											if l7 == int32(0) {
												v1125 = int32(-173)
											} else {
												v1104 = int32(0)
												v1108 = F_sp_init_multi(m, v1086+int32(2064), v1086, v1104, v1104, v1104, v1104)
												mBase = m.M
												if v1108 != 0 {
													v1125 = v1108
												} else {
													v1111 = F_sp_read_unsigned_bin(m, v1086+int32(2064), l7, l8)
													mBase = m.M
													if v1111 != 0 {
														v1120 = v1111
													} else {
														v1113 = F_sp_read_radix(m, v1086, int32(8815416), int32(16))
														mBase = m.M
														if v1113 != 0 {
															v1120 = v1113
														} else {
															v1118 = F_sp_cmp(m, v1086+int32(2064), v1086)
															mBase = m.M
															if v1118 != 0 {
																v1119 = int32(-1)
															} else {
																v1119 = int32(0)
															}
															v1120 = v1119
														}
													}
													F_sp_clear(m, v1086+int32(2064))
													mBase = m.M
													F_sp_clear(m, v1086)
													mBase = m.M
													v1125 = v1120
												}
											}
											m.G0 = v1086 + int32(4128)
											if v1125 != 0 {
												v1535 = v29
											} else {
												v1133 = m.G0
												v1135 = v1133 - int32(4128)
												m.G0 = v1135
												if l9 == int32(0) {
													v1174 = int32(-173)
												} else {
													v1153 = int32(0)
													v1157 = F_sp_init_multi(m, v1135+int32(2064), v1135, v1153, v1153, v1153, v1153)
													mBase = m.M
													if v1157 != 0 {
														v1174 = v1157
													} else {
														v1160 = F_sp_read_unsigned_bin(m, v1135+int32(2064), l9, l10)
														mBase = m.M
														if v1160 != 0 {
															v1169 = v1160
														} else {
															v1162 = F_sp_read_radix(m, v1135, int32(8810538), int32(16))
															mBase = m.M
															if v1162 != 0 {
																v1169 = v1162
															} else {
																v1167 = F_sp_cmp(m, v1135+int32(2064), v1135)
																mBase = m.M
																if v1167 != 0 {
																	v1168 = int32(-1)
																} else {
																	v1168 = int32(0)
																}
																v1169 = v1168
															}
														}
														F_sp_clear(m, v1135+int32(2064))
														mBase = m.M
														F_sp_clear(m, v1135)
														mBase = m.M
														v1174 = v1169
													}
												}
												m.G0 = v1135 + int32(4128)
												if v1174 != 0 {
													v1535 = v29
												} else {
													v1183 = m.G0
													v1185 = v1183 - int32(4128)
													m.G0 = v1185
													if l11 == int32(0) {
														v1224 = int32(-173)
													} else {
														v1203 = int32(0)
														v1207 = F_sp_init_multi(m, v1185+int32(2064), v1185, v1203, v1203, v1203, v1203)
														mBase = m.M
														if v1207 != 0 {
															v1224 = v1207
														} else {
															v1210 = F_sp_read_unsigned_bin(m, v1185+int32(2064), l11, l12)
															mBase = m.M
															if v1210 != 0 {
																v1219 = v1210
															} else {
																v1212 = F_sp_read_radix(m, v1185, int32(8770339), int32(16))
																mBase = m.M
																if v1212 != 0 {
																	v1219 = v1212
																} else {
																	v1217 = F_sp_cmp(m, v1185+int32(2064), v1185)
																	mBase = m.M
																	if v1217 != 0 {
																		v1218 = int32(-1)
																	} else {
																		v1218 = int32(0)
																	}
																	v1219 = v1218
																}
															}
															F_sp_clear(m, v1185+int32(2064))
															mBase = m.M
															F_sp_clear(m, v1185)
															mBase = m.M
															v1224 = v1219
														}
													}
													m.G0 = v1185 + int32(4128)
													if v1224 != 0 {
														v1535 = v29
													} else {
														if l13 != int32(1) {
															v1535 = v29
														} else {
															v1532 = int32(18537596)
															v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1532)), 4, 4)))
															v1535 = v1533
														}
													}
												}
											}
										}
									}
								}
							case 38:
								v1236 = m.G0
								v1238 = v1236 - int32(4128)
								m.G0 = v1238
								if l1 == int32(0) {
									v1277 = int32(-173)
								} else {
									v1256 = int32(0)
									v1260 = F_sp_init_multi(m, v1238+int32(2064), v1238, v1256, v1256, v1256, v1256)
									mBase = m.M
									if v1260 != 0 {
										v1277 = v1260
									} else {
										v1263 = F_sp_read_unsigned_bin(m, v1238+int32(2064), l1, l2)
										mBase = m.M
										if v1263 != 0 {
											v1272 = v1263
										} else {
											v1265 = F_sp_read_radix(m, v1238, int32(8769579), int32(16))
											mBase = m.M
											if v1265 != 0 {
												v1272 = v1265
											} else {
												v1270 = F_sp_cmp(m, v1238+int32(2064), v1238)
												mBase = m.M
												if v1270 != 0 {
													v1271 = int32(-1)
												} else {
													v1271 = int32(0)
												}
												v1272 = v1271
											}
										}
										F_sp_clear(m, v1238+int32(2064))
										mBase = m.M
										F_sp_clear(m, v1238)
										mBase = m.M
										v1277 = v1272
									}
								}
								m.G0 = v1238 + int32(4128)
								if v1277 != 0 {
									v1535 = v29
								} else {
									v1285 = m.G0
									v1287 = v1285 - int32(4128)
									m.G0 = v1287
									if l3 == int32(0) {
										v1326 = int32(-173)
									} else {
										v1305 = int32(0)
										v1309 = F_sp_init_multi(m, v1287+int32(2064), v1287, v1305, v1305, v1305, v1305)
										mBase = m.M
										if v1309 != 0 {
											v1326 = v1309
										} else {
											v1312 = F_sp_read_unsigned_bin(m, v1287+int32(2064), l3, l4)
											mBase = m.M
											if v1312 != 0 {
												v1321 = v1312
											} else {
												v1314 = F_sp_read_radix(m, v1287, int32(8795949), int32(16))
												mBase = m.M
												if v1314 != 0 {
													v1321 = v1314
												} else {
													v1319 = F_sp_cmp(m, v1287+int32(2064), v1287)
													mBase = m.M
													if v1319 != 0 {
														v1320 = int32(-1)
													} else {
														v1320 = int32(0)
													}
													v1321 = v1320
												}
											}
											F_sp_clear(m, v1287+int32(2064))
											mBase = m.M
											F_sp_clear(m, v1287)
											mBase = m.M
											v1326 = v1321
										}
									}
									m.G0 = v1287 + int32(4128)
									if v1326 != 0 {
										v1535 = v29
									} else {
										v1334 = m.G0
										v1336 = v1334 - int32(4128)
										m.G0 = v1336
										if l5 == int32(0) {
											v1375 = int32(-173)
										} else {
											v1354 = int32(0)
											v1358 = F_sp_init_multi(m, v1336+int32(2064), v1336, v1354, v1354, v1354, v1354)
											mBase = m.M
											if v1358 != 0 {
												v1375 = v1358
											} else {
												v1361 = F_sp_read_unsigned_bin(m, v1336+int32(2064), l5, l6)
												mBase = m.M
												if v1361 != 0 {
													v1370 = v1361
												} else {
													v1363 = F_sp_read_radix(m, v1336, int32(8822162), int32(16))
													mBase = m.M
													if v1363 != 0 {
														v1370 = v1363
													} else {
														v1368 = F_sp_cmp(m, v1336+int32(2064), v1336)
														mBase = m.M
														if v1368 != 0 {
															v1369 = int32(-1)
														} else {
															v1369 = int32(0)
														}
														v1370 = v1369
													}
												}
												F_sp_clear(m, v1336+int32(2064))
												mBase = m.M
												F_sp_clear(m, v1336)
												mBase = m.M
												v1375 = v1370
											}
										}
										m.G0 = v1336 + int32(4128)
										if v1375 != 0 {
											v1535 = v29
										} else {
											v1383 = m.G0
											v1385 = v1383 - int32(4128)
											m.G0 = v1385
											if l7 == int32(0) {
												v1424 = int32(-173)
											} else {
												v1403 = int32(0)
												v1407 = F_sp_init_multi(m, v1385+int32(2064), v1385, v1403, v1403, v1403, v1403)
												mBase = m.M
												if v1407 != 0 {
													v1424 = v1407
												} else {
													v1410 = F_sp_read_unsigned_bin(m, v1385+int32(2064), l7, l8)
													mBase = m.M
													if v1410 != 0 {
														v1419 = v1410
													} else {
														v1412 = F_sp_read_radix(m, v1385, int32(8809725), int32(16))
														mBase = m.M
														if v1412 != 0 {
															v1419 = v1412
														} else {
															v1417 = F_sp_cmp(m, v1385+int32(2064), v1385)
															mBase = m.M
															if v1417 != 0 {
																v1418 = int32(-1)
															} else {
																v1418 = int32(0)
															}
															v1419 = v1418
														}
													}
													F_sp_clear(m, v1385+int32(2064))
													mBase = m.M
													F_sp_clear(m, v1385)
													mBase = m.M
													v1424 = v1419
												}
											}
											m.G0 = v1385 + int32(4128)
											if v1424 != 0 {
												v1535 = v29
											} else {
												v1432 = m.G0
												v1434 = v1432 - int32(4128)
												m.G0 = v1434
												if l9 == int32(0) {
													v1473 = int32(-173)
												} else {
													v1452 = int32(0)
													v1456 = F_sp_init_multi(m, v1434+int32(2064), v1434, v1452, v1452, v1452, v1452)
													mBase = m.M
													if v1456 != 0 {
														v1473 = v1456
													} else {
														v1459 = F_sp_read_unsigned_bin(m, v1434+int32(2064), l9, l10)
														mBase = m.M
														if v1459 != 0 {
															v1468 = v1459
														} else {
															v1461 = F_sp_read_radix(m, v1434, int32(8811202), int32(16))
															mBase = m.M
															if v1461 != 0 {
																v1468 = v1461
															} else {
																v1466 = F_sp_cmp(m, v1434+int32(2064), v1434)
																mBase = m.M
																if v1466 != 0 {
																	v1467 = int32(-1)
																} else {
																	v1467 = int32(0)
																}
																v1468 = v1467
															}
														}
														F_sp_clear(m, v1434+int32(2064))
														mBase = m.M
														F_sp_clear(m, v1434)
														mBase = m.M
														v1473 = v1468
													}
												}
												m.G0 = v1434 + int32(4128)
												if v1473 != 0 {
													v1535 = v29
												} else {
													v1482 = m.G0
													v1484 = v1482 - int32(4128)
													m.G0 = v1484
													if l11 == int32(0) {
														v1523 = int32(-173)
													} else {
														v1502 = int32(0)
														v1506 = F_sp_init_multi(m, v1484+int32(2064), v1484, v1502, v1502, v1502, v1502)
														mBase = m.M
														if v1506 != 0 {
															v1523 = v1506
														} else {
															v1509 = F_sp_read_unsigned_bin(m, v1484+int32(2064), l11, l12)
															mBase = m.M
															if v1509 != 0 {
																v1518 = v1509
															} else {
																v1511 = F_sp_read_radix(m, v1484, int32(8821822), int32(16))
																mBase = m.M
																if v1511 != 0 {
																	v1518 = v1511
																} else {
																	v1516 = F_sp_cmp(m, v1484+int32(2064), v1484)
																	mBase = m.M
																	if v1516 != 0 {
																		v1517 = int32(-1)
																	} else {
																		v1517 = int32(0)
																	}
																	v1518 = v1517
																}
															}
															F_sp_clear(m, v1484+int32(2064))
															mBase = m.M
															F_sp_clear(m, v1484)
															mBase = m.M
															v1523 = v1518
														}
													}
													m.G0 = v1484 + int32(4128)
													if v1523 != 0 {
														v1535 = v29
													} else {
														if l13 != int32(1) {
															v1535 = v29
														} else {
															v1532 = int32(18537648)
															v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1532)), 4, 4)))
															v1535 = v1533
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
	return v1535
}
func F_wc_ecc_get_sets(m *base.Module) int32 {
	return int32(18537440)
}
func F_wc_ecc_import_raw_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v145 int32
	_ = v145
	v11 = int32(-173)
	if l0 == int32(0) {
		v128 = v11
		v145 = v128
	} else {
		if l1 == int32(0) {
			v128 = v11
			v145 = v128
		} else {
			if l2 == int32(0) {
				v128 = v11
				v145 = v128
			} else {
				v18 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v18
				if l4 < v18 {
					v128 = v11
					v145 = v128
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v22 != int32(-1) {
						v25 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v25
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25
						v29 = int32(-172)
						if base.Ui32(int32(16)) < base.Ui32(l4) {
							v128 = v29
							v145 = v128
						} else {
							if int32(base.Ui32(int32(114833))>>(uint(l4)%32))&int32(1) == int32(0) {
								v128 = v29
								v145 = v128
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4<<(uint(int32(2))%32)+int32(18537804))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v42
								v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(15956576))), 0, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v46
								v50 = l0 + int32(6208)
								v52 = l0 + int32(24)
								v54 = l0 + int32(2084)
								v56 = l0 + int32(4144)
								v57 = int32(0)
								v59 = F_sp_init_multi(m, v50, v52, v54, v56, v57, v57)
								mBase = m.M
								if v59 != 0 {
									v145 = int32(-125)
								} else {
									v61 = int32(-173)
									v66 = F_sp_read_radix(m, v52, l1, int32(16))
									mBase = m.M
									v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
									if v71 == int32(1) {
										v74 = v61
									} else {
										v74 = v66
									}
									v75 = F_sp_unsigned_bin_size(m, v52)
									mBase = m.M
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
									if v77 < v75 {
										v79 = v61
									} else {
										v79 = v74
									}
									if v79 != 0 {
										v132 = v79
										F_sp_clear(m, v52)
										mBase = m.M
										F_sp_clear(m, v54)
										mBase = m.M
										F_sp_clear(m, v56)
										mBase = m.M
										F_sp_forcezero(m, v50)
										mBase = m.M
										v145 = v132
									} else {
										v83 = F_sp_read_radix(m, v54, l2, int32(16))
										mBase = m.M
										v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 1))))
										v87 = F_sp_unsigned_bin_size(m, v54)
										mBase = m.M
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
										if v89 < v87 {
											v132 = int32(-173)
											F_sp_clear(m, v52)
											mBase = m.M
											F_sp_clear(m, v54)
											mBase = m.M
											F_sp_clear(m, v56)
											mBase = m.M
											F_sp_forcezero(m, v50)
											mBase = m.M
											v145 = v132
										} else {
											if v86&int32(255) == int32(1) {
												v97 = int32(-173)
											} else {
												v97 = v83
											}
											if v97 != 0 {
												v132 = v97
												F_sp_clear(m, v52)
												mBase = m.M
												F_sp_clear(m, v54)
												mBase = m.M
												F_sp_clear(m, v56)
												mBase = m.M
												F_sp_forcezero(m, v50)
												mBase = m.M
												v145 = v132
											} else {
												v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))))
												if v98 != 0 {
													v102 = F_sp_set(m, v56, int32(1))
													mBase = m.M
													if v102 != 0 {
														v132 = v102
														F_sp_clear(m, v52)
														mBase = m.M
														F_sp_clear(m, v54)
														mBase = m.M
														F_sp_clear(m, v56)
														mBase = m.M
														F_sp_forcezero(m, v50)
														mBase = m.M
														v145 = v132
													} else {
														if l3 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
															v108 = F_sp_read_radix(m, v50, l3, int32(16))
															mBase = m.M
															v113 = int32(-173)
															v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
															if v114 == int32(0) {
																v132 = v113
																F_sp_clear(m, v52)
																mBase = m.M
																F_sp_clear(m, v54)
																mBase = m.M
																F_sp_clear(m, v56)
																mBase = m.M
																F_sp_forcezero(m, v50)
																mBase = m.M
																v145 = v132
															} else {
																v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6212, 1))))
																if v117 == int32(1) {
																	v132 = v113
																	F_sp_clear(m, v52)
																	mBase = m.M
																	F_sp_clear(m, v54)
																	mBase = m.M
																	F_sp_clear(m, v56)
																	mBase = m.M
																	F_sp_forcezero(m, v50)
																	mBase = m.M
																	v145 = v132
																} else {
																	if v108 != 0 {
																		v132 = v108
																		F_sp_clear(m, v52)
																		mBase = m.M
																		F_sp_clear(m, v54)
																		mBase = m.M
																		F_sp_clear(m, v56)
																		mBase = m.M
																		F_sp_forcezero(m, v50)
																		mBase = m.M
																		v145 = v132
																	} else {
																		v128 = int32(0)
																		v145 = v128
																	}
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
															v128 = int32(0)
															v145 = v128
														}
													}
												} else {
													v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))))
													if v99 != 0 {
														v102 = F_sp_set(m, v56, int32(1))
														mBase = m.M
														if v102 != 0 {
															v132 = v102
															F_sp_clear(m, v52)
															mBase = m.M
															F_sp_clear(m, v54)
															mBase = m.M
															F_sp_clear(m, v56)
															mBase = m.M
															F_sp_forcezero(m, v50)
															mBase = m.M
															v145 = v132
														} else {
															if l3 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
																v108 = F_sp_read_radix(m, v50, l3, int32(16))
																mBase = m.M
																v113 = int32(-173)
																v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
																if v114 == int32(0) {
																	v132 = v113
																	F_sp_clear(m, v52)
																	mBase = m.M
																	F_sp_clear(m, v54)
																	mBase = m.M
																	F_sp_clear(m, v56)
																	mBase = m.M
																	F_sp_forcezero(m, v50)
																	mBase = m.M
																	v145 = v132
																} else {
																	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6212, 1))))
																	if v117 == int32(1) {
																		v132 = v113
																		F_sp_clear(m, v52)
																		mBase = m.M
																		F_sp_clear(m, v54)
																		mBase = m.M
																		F_sp_clear(m, v56)
																		mBase = m.M
																		F_sp_forcezero(m, v50)
																		mBase = m.M
																		v145 = v132
																	} else {
																		if v108 != 0 {
																			v132 = v108
																			F_sp_clear(m, v52)
																			mBase = m.M
																			F_sp_clear(m, v54)
																			mBase = m.M
																			F_sp_clear(m, v56)
																			mBase = m.M
																			F_sp_forcezero(m, v50)
																			mBase = m.M
																			v145 = v132
																		} else {
																			v128 = int32(0)
																			v145 = v128
																		}
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
																v128 = int32(0)
																v145 = v128
															}
														}
													} else {
														v132 = int32(-215)
														F_sp_clear(m, v52)
														mBase = m.M
														F_sp_clear(m, v54)
														mBase = m.M
														F_sp_clear(m, v56)
														mBase = m.M
														F_sp_forcezero(m, v50)
														mBase = m.M
														v145 = v132
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v50 = l0 + int32(6208)
						v52 = l0 + int32(24)
						v54 = l0 + int32(2084)
						v56 = l0 + int32(4144)
						v57 = int32(0)
						v59 = F_sp_init_multi(m, v50, v52, v54, v56, v57, v57)
						mBase = m.M
						if v59 != 0 {
							v145 = int32(-125)
						} else {
							v61 = int32(-173)
							v66 = F_sp_read_radix(m, v52, l1, int32(16))
							mBase = m.M
							v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
							if v71 == int32(1) {
								v74 = v61
							} else {
								v74 = v66
							}
							v75 = F_sp_unsigned_bin_size(m, v52)
							mBase = m.M
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							if v77 < v75 {
								v79 = v61
							} else {
								v79 = v74
							}
							if v79 != 0 {
								v132 = v79
								F_sp_clear(m, v52)
								mBase = m.M
								F_sp_clear(m, v54)
								mBase = m.M
								F_sp_clear(m, v56)
								mBase = m.M
								F_sp_forcezero(m, v50)
								mBase = m.M
								v145 = v132
							} else {
								v83 = F_sp_read_radix(m, v54, l2, int32(16))
								mBase = m.M
								v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 1))))
								v87 = F_sp_unsigned_bin_size(m, v54)
								mBase = m.M
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
								if v89 < v87 {
									v132 = int32(-173)
									F_sp_clear(m, v52)
									mBase = m.M
									F_sp_clear(m, v54)
									mBase = m.M
									F_sp_clear(m, v56)
									mBase = m.M
									F_sp_forcezero(m, v50)
									mBase = m.M
									v145 = v132
								} else {
									if v86&int32(255) == int32(1) {
										v97 = int32(-173)
									} else {
										v97 = v83
									}
									if v97 != 0 {
										v132 = v97
										F_sp_clear(m, v52)
										mBase = m.M
										F_sp_clear(m, v54)
										mBase = m.M
										F_sp_clear(m, v56)
										mBase = m.M
										F_sp_forcezero(m, v50)
										mBase = m.M
										v145 = v132
									} else {
										v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))))
										if v98 != 0 {
											v102 = F_sp_set(m, v56, int32(1))
											mBase = m.M
											if v102 != 0 {
												v132 = v102
												F_sp_clear(m, v52)
												mBase = m.M
												F_sp_clear(m, v54)
												mBase = m.M
												F_sp_clear(m, v56)
												mBase = m.M
												F_sp_forcezero(m, v50)
												mBase = m.M
												v145 = v132
											} else {
												if l3 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
													v108 = F_sp_read_radix(m, v50, l3, int32(16))
													mBase = m.M
													v113 = int32(-173)
													v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
													if v114 == int32(0) {
														v132 = v113
														F_sp_clear(m, v52)
														mBase = m.M
														F_sp_clear(m, v54)
														mBase = m.M
														F_sp_clear(m, v56)
														mBase = m.M
														F_sp_forcezero(m, v50)
														mBase = m.M
														v145 = v132
													} else {
														v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6212, 1))))
														if v117 == int32(1) {
															v132 = v113
															F_sp_clear(m, v52)
															mBase = m.M
															F_sp_clear(m, v54)
															mBase = m.M
															F_sp_clear(m, v56)
															mBase = m.M
															F_sp_forcezero(m, v50)
															mBase = m.M
															v145 = v132
														} else {
															if v108 != 0 {
																v132 = v108
																F_sp_clear(m, v52)
																mBase = m.M
																F_sp_clear(m, v54)
																mBase = m.M
																F_sp_clear(m, v56)
																mBase = m.M
																F_sp_forcezero(m, v50)
																mBase = m.M
																v145 = v132
															} else {
																v128 = int32(0)
																v145 = v128
															}
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
													v128 = int32(0)
													v145 = v128
												}
											}
										} else {
											v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))))
											if v99 != 0 {
												v102 = F_sp_set(m, v56, int32(1))
												mBase = m.M
												if v102 != 0 {
													v132 = v102
													F_sp_clear(m, v52)
													mBase = m.M
													F_sp_clear(m, v54)
													mBase = m.M
													F_sp_clear(m, v56)
													mBase = m.M
													F_sp_forcezero(m, v50)
													mBase = m.M
													v145 = v132
												} else {
													if l3 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
														v108 = F_sp_read_radix(m, v50, l3, int32(16))
														mBase = m.M
														v113 = int32(-173)
														v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
														if v114 == int32(0) {
															v132 = v113
															F_sp_clear(m, v52)
															mBase = m.M
															F_sp_clear(m, v54)
															mBase = m.M
															F_sp_clear(m, v56)
															mBase = m.M
															F_sp_forcezero(m, v50)
															mBase = m.M
															v145 = v132
														} else {
															v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6212, 1))))
															if v117 == int32(1) {
																v132 = v113
																F_sp_clear(m, v52)
																mBase = m.M
																F_sp_clear(m, v54)
																mBase = m.M
																F_sp_clear(m, v56)
																mBase = m.M
																F_sp_forcezero(m, v50)
																mBase = m.M
																v145 = v132
															} else {
																if v108 != 0 {
																	v132 = v108
																	F_sp_clear(m, v52)
																	mBase = m.M
																	F_sp_clear(m, v54)
																	mBase = m.M
																	F_sp_clear(m, v56)
																	mBase = m.M
																	F_sp_forcezero(m, v50)
																	mBase = m.M
																	v145 = v132
																} else {
																	v128 = int32(0)
																	v145 = v128
																}
															}
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
														v128 = int32(0)
														v145 = v128
													}
												}
											} else {
												v132 = int32(-215)
												F_sp_clear(m, v52)
												mBase = m.M
												F_sp_clear(m, v54)
												mBase = m.M
												F_sp_clear(m, v56)
												mBase = m.M
												F_sp_forcezero(m, v50)
												mBase = m.M
												v145 = v132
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
	return v145
}
func F_wc_ecc_import_x963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v6 int32
	_ = v6
	v6 = F_wc_ecc_import_x963_ex2(m, l0, l1, l2, int32(0), int32(1))
	return v6
}
func F_wc_ecc_import_x963_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v294 int64
	_ = v294
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v327 int64
	_ = v327
	var v328 int64
	_ = v328
	var v330 int64
	_ = v330
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int64
	_ = v337
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	var v368 int32
	_ = v368
	var v374 int32
	_ = v374
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v493 int64
	_ = v493
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v509 int32
	_ = v509
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v526 int64
	_ = v526
	var v527 int64
	_ = v527
	var v529 int64
	_ = v529
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int64
	_ = v536
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v560 int32
	_ = v560
	var v567 int32
	_ = v567
	var v577 int32
	_ = v577
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v595, v595__h uint64
	_, _ = v595, v595__h
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v671 int32
	_ = v671
	var v678 int32
	_ = v678
	var v687 int32
	_ = v687
	var v694 int32
	_ = v694
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v708 int32
	_ = v708
	var v716 int32
	_ = v716
	var v724 int32
	_ = v724
	var v728 int32
	_ = v728
	var v736 int32
	_ = v736
	var v744 int32
	_ = v744
	var v748 int32
	_ = v748
	var v756 int32
	_ = v756
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v788 int32
	_ = v788
	var v791 int32
	_ = v791
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v808 int32
	_ = v808
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v819 int32
	_ = v819
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v834 int32
	_ = v834
	var v838 int32
	_ = v838
	v12 = int32(-173)
	if l0 == int32(0) {
		v687 = v12
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if v28 != 0 {
		goto L165
	} else {
		goto L166
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1)
	v701 = v694
	goto L1
L3:
	;
	return v687
L4:
	;
	if l2 == int32(0) {
		v687 = v12
		goto L3
	} else {
		goto L5
	}
L5:
	;
	if l1&int32(1) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(-170)
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
	v26 = l2 + int32(6208)
	v28 = l2 + int32(24)
	v30 = l2 + int32(2084)
	v32 = l2 + int32(4144)
	if v26 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L29
L10:
	;
	v35 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))) = uint16(v35)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v35
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 1))) = uint8(v35)
	v41 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 2))) = uint16(v41)
	goto L12
L11:
	;
	goto L12
L12:
	;
	if v28 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v43 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))) = uint16(v43)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v43
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 1))) = uint8(v43)
	v49 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2, 2))) = uint16(v49)
	goto L15
L14:
	;
	goto L15
L15:
	;
	if v30 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v51 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))) = uint16(v51)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v51
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 1))) = uint8(v51)
	v57 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 2))) = uint16(v57)
	goto L18
L17:
	;
	goto L18
L18:
	;
	if v32 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v59 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))) = uint16(v59)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v59
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 1))) = uint8(v59)
	v65 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2, 2))) = uint16(v65)
	goto L21
L20:
	;
	goto L21
L21:
	;
	goto L23
L23:
	;
	goto L24
L24:
	;
	goto L26
L26:
	;
	goto L27
L27:
	;
	goto L9
L29:
	;
	goto L30
L30:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if base.Ui32((v89-int32(5))&int32(255)) < base.Ui32(int32(253)) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v96 = int32(-140)
	goto L33
L32:
	;
	v96 = int32(0)
	goto L33
L33:
	;
	if v89&int32(254) == int32(2) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v101 = int32(-174)
	goto L36
L35:
	;
	v101 = v96
	goto L36
L36:
	;
	if v101 != 0 {
		v701 = v101
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v103 = l1 - int32(1)
	if v103 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	if base.Ui32(int32(132)) < base.Ui32(v103) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	if int32(0) <= l3 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v694 = int32(-173)
	goto L2
L41:
	;
	v694 = int32(-170)
	goto L2
L42:
	;
	goto L43
L43:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v110 != int32(-1) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v113 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v113
	if v113 < l3 {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	goto L46
L46:
	;
	v170 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v170
	v173 = l0 + v170
	v175 = int32(base.Ui32(v103) >> (uint(v170) % 32))
	v182 = m.G0
	v184 = v182 - int32(16)
	v185 = int32(-98)
	if v28 == int32(0) {
		v368 = v185
		goto L69
	} else {
		goto L70
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v164
	goto L46
L48:
	;
	v120 = int32(-172)
	v122 = l3 - int32(4)
	if base.Ui32(int32(12)) < base.Ui32(v122) {
		v694 = v120
		goto L2
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	if l1 < int32(58) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	if int32(base.Ui32(int32(7177))>>(uint(v122)%32))&int32(1) == int32(0) {
		v694 = v120
		goto L2
	} else {
		goto L52
	}
L52:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122<<(uint(int32(2))%32)+int32(18537752))), 0, 4)))
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+int32(15956560))), 0, 1))))
	v163 = v135
	v164 = v138
	goto L47
L53:
	;
	v163 = int32(18537440)
	v164 = v113
	goto L47
L54:
	;
	goto L55
L55:
	;
	if l1 < int32(62) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v163 = int32(18537492)
	v164 = int32(1)
	goto L47
L57:
	;
	goto L58
L58:
	;
	if l1 < int32(66) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v163 = int32(18537544)
	v164 = int32(2)
	goto L47
L60:
	;
	goto L61
L61:
	;
	v157 = base.B2i32(int32(97) < l1)
	if int32(97) < l1 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v158 = int32(18537648)
	goto L64
L63:
	;
	v158 = int32(18537596)
	goto L64
L64:
	;
	if int32(97) < l1 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v161 = int32(4)
	goto L67
L66:
	;
	v161 = int32(3)
	goto L67
L67:
	;
	v163 = v158
	v164 = v161
	goto L47
L68:
	;
	if v368 != 0 {
		v701 = v368
		goto L1
	} else {
		goto L97
	}
L69:
	;
	goto L68
L70:
	;
	if v175 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v189 = v173
	goto L73
L72:
	;
	v189 = int32(1)
	goto L73
L73:
	;
	if v189 == int32(0) {
		v368 = v185
		goto L69
	} else {
		goto L74
	}
L74:
	;
	v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2, 2))))
	if base.Ui32(v192<<(uint(int32(2))%32)) < base.Ui32(v175) {
		v368 = v185
		goto L69
	} else {
		goto L75
	}
L75:
	;
	v197 = v175 + int32(3)
	v199 = int32(base.Ui32(v197) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))) = uint16(v199)
	v202 = v175 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v175) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v210 = v197
	v214 = l2 + int32(32)
	goto L79
L77:
	;
	v244 = v202
	goto L78
L78:
	;
	v248 = int32(0)
	if v248 <= v244 {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+v210-int32(7))), 0, 4)))
	v225 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = int32(base.Ui32((v219^base.I32_rotr(v219, int32(16)))&int32(-16711936))>>(uint(v225)%32)) ^ base.I32_rotr(v219, v225)
	v231 = int32(4)
	v234 = v210 - v231
	if base.Ui32(int32(6)) < base.Ui32(v234) {
		v210 = v234
		v214 = v214 + v231
		goto L79
	} else {
		goto L81
	}
L80:
	;
	v244 = v234 - int32(4)
	goto L78
L81:
	;
	goto L80
L82:
	;
	v252 = l2 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+v199<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v244 - int32(1) {
	case 0:
		goto L86
	case 1:
		goto L87
	default:
		goto L85
	}
L83:
	;
	v277 = v199
	goto L84
L84:
	;
	v278 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))) = uint16(v278)
	v281 = v277 & v278
	if v281 == int32(0) {
		v361 = v248
		goto L88
	} else {
		goto L89
	}
L85:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+v202)), 0, 1))) = uint8(v273)
	v275 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))))
	v277 = v275
	goto L84
L86:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v252-int32(2))), 0, 1))) = uint8(v270)
	goto L85
L87:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v252-int32(3))), 0, 1))) = uint8(v265)
	goto L86
L88:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))) = uint16(v361)
	v368 = int32(0)
	goto L69
L89:
	;
	if v277&int32(1) != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v286 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))))
	v290 = v281 - int32(1)
	v294 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(32)+v290<<(uint(int32(2))%32))), 0, 4))))
	v300 = v286 & base.I32_wrap_i64(int64(base.Ui64(v294-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))) = uint16(v300)
	v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))))
	v304 = v290
	v305 = v302 + v277
	goto L92
L91:
	;
	v304 = v281
	v305 = v277
	goto L92
L92:
	;
	if v277&int32(65535) == int32(1) {
		v361 = v305
		goto L88
	} else {
		goto L93
	}
L93:
	;
	v310 = int32(2)
	v318 = v28 + v304<<(uint(v310)%32)
	v320 = v304 + v310
	v322 = v305
	goto L94
L94:
	;
	v324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))))
	v327 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318+int32(4))), 0, 4))))
	v328 = int64(1)
	v330 = int64(32)
	v333 = v324 & base.I32_wrap_i64(int64(base.Ui64(v327-v328)>>(uint(v330)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))) = uint16(v333)
	v335 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))))
	v336 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))))
	v337 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4))))
	v343 = v336 & base.I32_wrap_i64(int64(base.Ui64(v337-v328)>>(uint(v330)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))) = uint16(v343)
	v347 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 14, 2))))
	v349 = v347 + (v335 + v322)
	v350 = int32(2)
	v351 = v320 - v350
	if v350 < v351 {
		v318 = v318 - int32(8)
		v320 = v351
		v322 = v349
		goto L94
	} else {
		goto L96
	}
L95:
	;
	v361 = v349
	goto L88
L96:
	;
	goto L95
L97:
	;
	v374 = v175 + v173
	v381 = m.G0
	v383 = v381 - int32(16)
	v384 = int32(-98)
	if v30 == int32(0) {
		v567 = v384
		goto L99
	} else {
		goto L100
	}
L98:
	;
	if v567 != 0 {
		v701 = v567
		goto L1
	} else {
		goto L127
	}
L99:
	;
	goto L98
L100:
	;
	if v175 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v388 = v374
	goto L103
L102:
	;
	v388 = int32(1)
	goto L103
L103:
	;
	if v388 == int32(0) {
		v567 = v384
		goto L99
	} else {
		goto L104
	}
L104:
	;
	v391 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 2))))
	if base.Ui32(v391<<(uint(int32(2))%32)) < base.Ui32(v175) {
		v567 = v384
		goto L99
	} else {
		goto L105
	}
L105:
	;
	v396 = v175 + int32(3)
	v398 = int32(base.Ui32(v396) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))) = uint16(v398)
	v401 = v175 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v175) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v409 = v396
	v413 = l2 + int32(2092)
	goto L109
L107:
	;
	v443 = v401
	goto L108
L108:
	;
	v447 = int32(0)
	if v447 <= v443 {
		goto L112
	} else {
		goto L113
	}
L109:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374+v409-int32(7))), 0, 4)))
	v424 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4))) = int32(base.Ui32((v418^base.I32_rotr(v418, int32(16)))&int32(-16711936))>>(uint(v424)%32)) ^ base.I32_rotr(v418, v424)
	v430 = int32(4)
	v433 = v409 - v430
	if base.Ui32(int32(6)) < base.Ui32(v433) {
		v409 = v433
		v413 = v413 + v430
		goto L109
	} else {
		goto L111
	}
L110:
	;
	v443 = v433 - int32(4)
	goto L108
L111:
	;
	goto L110
L112:
	;
	v451 = l2 + int32(2092)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+v398<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v443 - int32(1) {
	case 0:
		goto L116
	case 1:
		goto L117
	default:
		goto L115
	}
L113:
	;
	v476 = v398
	goto L114
L114:
	;
	v477 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 14, 2))) = uint16(v477)
	v480 = v476 & v477
	if v480 == int32(0) {
		v560 = v447
		goto L118
	} else {
		goto L119
	}
L115:
	;
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+v401)), 0, 1))) = uint8(v472)
	v474 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))))
	v476 = v474
	goto L114
L116:
	;
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v451-int32(2))), 0, 1))) = uint8(v469)
	goto L115
L117:
	;
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v451-int32(3))), 0, 1))) = uint8(v464)
	goto L116
L118:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))) = uint16(v560)
	v567 = int32(0)
	goto L99
L119:
	;
	if v476&int32(1) != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v485 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 14, 2))))
	v489 = v480 - int32(1)
	v493 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(2092)+v489<<(uint(int32(2))%32))), 0, 4))))
	v499 = v485 & base.I32_wrap_i64(int64(base.Ui64(v493-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 14, 2))) = uint16(v499)
	v501 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 14, 2))))
	v503 = v489
	v504 = v501 + v476
	goto L122
L121:
	;
	v503 = v480
	v504 = v476
	goto L122
L122:
	;
	if v476&int32(65535) == int32(1) {
		v560 = v504
		goto L118
	} else {
		goto L123
	}
L123:
	;
	v509 = int32(2)
	v517 = v30 + v503<<(uint(v509)%32)
	v519 = v503 + v509
	v521 = v504
	goto L124
L124:
	;
	v523 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 14, 2))))
	v526 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517+int32(4))), 0, 4))))
	v527 = int64(1)
	v529 = int64(32)
	v532 = v523 & base.I32_wrap_i64(int64(base.Ui64(v526-v527)>>(uint(v529)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 14, 2))) = uint16(v532)
	v534 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 14, 2))))
	v535 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 14, 2))))
	v536 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4))))
	v542 = v535 & base.I32_wrap_i64(int64(base.Ui64(v536-v527)>>(uint(v529)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 14, 2))) = uint16(v542)
	v546 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 14, 2))))
	v548 = v546 + (v534 + v521)
	v549 = int32(2)
	v550 = v519 - v549
	if v549 < v550 {
		v517 = v517 - int32(8)
		v519 = v550
		v521 = v548
		goto L124
	} else {
		goto L126
	}
L125:
	;
	v560 = v548
	goto L118
L126:
	;
	goto L125
L127:
	;
	if v32 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	if l4 == int32(0) {
		v678 = v584
		goto L133
	} else {
		goto L134
	}
L129:
	;
	v584 = int32(-98)
	goto L128
L130:
	;
	goto L131
L131:
	;
	v577 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 1))) = uint8(v577)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))) = uint16(int32(1))
	v584 = v577
	goto L128
L132:
	;
	v687 = int32(0)
	goto L3
L133:
	;
	if v678 != 0 {
		v701 = v678
		goto L1
	} else {
		goto L163
	}
L134:
	;
	if v584 != 0 {
		v678 = v584
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v587 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))))
	if v587 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v590 == int32(-1) {
		goto L132
	} else {
		goto L139
	}
L137:
	;
	v588 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))))
	if v588 != 0 {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v701 = int32(-215)
	goto L1
L139:
	;
	v593 = int32(0)
	v595, v595__h = 0x0, 0x0
	v597 = m.G0
	v599 = v597 - int32(496)
	m.G0 = v599
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v599, int32(16), v595, v595__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 40, 4))) = v593
	base.Simd_p_v128_store(m, v599, v593, v595, v595__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 32, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 28, 4))) = v599 + int32(48)
	if v28 == v593 {
		goto L142
	} else {
		goto L143
	}
L140:
	;
	v678 = v671
	goto L133
L141:
	;
	m.G0 = v599 + int32(496)
	goto L140
L142:
	;
	v671 = int32(-173)
	goto L141
L143:
	;
	goto L144
L144:
	;
	if base.Ui32(v590-int32(5)) < base.Ui32(int32(-6)) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v671 = int32(-170)
	goto L141
L146:
	;
	goto L147
L147:
	;
	if base.Ui32(v590) < base.Ui32(int32(6)) {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	F_wc_ecc_curve_free(m, v599)
	mBase = m.M
	v671 = v667
	goto L141
L149:
	;
	v630 = v590*int32(52) + int32(18537440)
	goto L151
L150:
	;
	v630 = int32(0)
	goto L151
L151:
	;
	v632 = F_wc_ecc_curve_load(m, v630, v599, int32(7))
	mBase = m.M
	if v632 != 0 {
		v667 = v632
		goto L148
	} else {
		goto L152
	}
L152:
	;
	v633 = int32(-173)
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 8, 4)))
	if v634 == int32(0) {
		v667 = v633
		goto L148
	} else {
		goto L153
	}
L153:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 12, 4)))
	if v637 == int32(0) {
		v667 = v633
		goto L148
	} else {
		goto L154
	}
L154:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 4, 4)))
	if v640 == int32(0) {
		v667 = v633
		goto L148
	} else {
		goto L155
	}
L155:
	;
	v643 = int32(-217)
	v644 = F_sp_cmp(m, v28, v640)
	mBase = m.M
	if v644 != int32(-1) {
		v667 = v643
		goto L148
	} else {
		goto L156
	}
L156:
	;
	v647 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 1))))
	if v647 == int32(1) {
		v667 = v643
		goto L148
	} else {
		goto L157
	}
L157:
	;
	v652 = F_sp_cmp(m, l2+int32(2084), v640)
	mBase = m.M
	if v652 != int32(-1) {
		v667 = v643
		goto L148
	} else {
		goto L158
	}
L158:
	;
	v655 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2064, 1))))
	if v655 == int32(1) {
		v667 = v643
		goto L148
	} else {
		goto L159
	}
L159:
	;
	v658 = int32(-170)
	v659 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4120, 2))))
	if v659 != int32(1) {
		v667 = v658
		goto L148
	} else {
		goto L160
	}
L160:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4128, 4)))
	if v662 != int32(1) {
		v667 = v658
		goto L148
	} else {
		goto L161
	}
L161:
	;
	v665 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4124, 1))))
	if v665 != 0 {
		v667 = v658
		goto L148
	} else {
		goto L162
	}
L162:
	;
	v666 = F__ecc_is_point(m, v28, v637, v640)
	mBase = m.M
	v667 = v666
	goto L148
L163:
	;
	goto L132
L164:
	;
	if v30 != 0 {
		goto L172
	} else {
		goto L173
	}
L165:
	;
	v704 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))))
	if v704 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	goto L167
L167:
	;
	goto L164
L168:
	;
	v716 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))) = uint16(v716)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v716
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 1))) = uint8(v716)
	goto L167
L169:
	;
	v708 = v704 << (uint(int32(2)) % 32)
	if v708 == int32(0) {
		goto L168
	} else {
		goto L170
	}
L170:
	;
	base.MemoryFill(m, l2+int32(32), int32(0), v708)
	goto L168
L171:
	;
	if v32 != 0 {
		goto L179
	} else {
		goto L180
	}
L172:
	;
	v724 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))))
	if v724 == int32(0) {
		goto L175
	} else {
		goto L176
	}
L173:
	;
	goto L174
L174:
	;
	goto L171
L175:
	;
	v736 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))) = uint16(v736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v736
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 1))) = uint8(v736)
	goto L174
L176:
	;
	v728 = v724 << (uint(int32(2)) % 32)
	if v728 == int32(0) {
		goto L175
	} else {
		goto L177
	}
L177:
	;
	base.MemoryFill(m, l2+int32(2092), int32(0), v728)
	goto L175
L178:
	;
	if v26 != 0 {
		goto L186
	} else {
		goto L187
	}
L179:
	;
	v744 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))))
	if v744 == int32(0) {
		goto L182
	} else {
		goto L183
	}
L180:
	;
	goto L181
L181:
	;
	goto L178
L182:
	;
	v756 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))) = uint16(v756)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v756
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 1))) = uint8(v756)
	goto L181
L183:
	;
	v748 = v744 << (uint(int32(2)) % 32)
	if v748 == int32(0) {
		goto L182
	} else {
		goto L184
	}
L184:
	;
	base.MemoryFill(m, l2+int32(4152), int32(0), v748)
	goto L182
L185:
	;
	return v701
L186:
	;
	v766 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 2))))
	v768 = v766 << (uint(int32(2)) % 32)
	v769 = base.AtomicFence(m)
	v771 = l2 + int32(6216)
	if v771&int32(3) == int32(0) {
		v814 = v768
		v815 = v771
		goto L190
	} else {
		goto L191
	}
L187:
	;
	goto L188
L188:
	;
	goto L185
L189:
	;
	v838 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))) = uint16(v838)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v838
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 1))) = uint8(v838)
	goto L188
L190:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v814) {
		goto L202
	} else {
		goto L203
	}
L191:
	;
	if v766 == int32(0) {
		goto L189
	} else {
		goto L192
	}
L192:
	;
	v778 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 1))) = uint8(v778)
	v781 = l2 + int32(6217)
	if v781&int32(3) == v778 {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v814 = v768 - int32(1)
	v815 = v781
	goto L190
L194:
	;
	goto L195
L195:
	;
	v788 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 9, 1))) = uint8(v788)
	v791 = l2 + int32(6218)
	if v791&int32(3) == v788 {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v814 = v768 - int32(2)
	v815 = v791
	goto L190
L197:
	;
	goto L198
L198:
	;
	v798 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10, 1))) = uint8(v798)
	v801 = l2 + int32(6219)
	if v801&int32(3) == v798 {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v814 = v768 - int32(3)
	v815 = v801
	goto L190
L200:
	;
	goto L201
L201:
	;
	v808 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 11, 1))) = uint8(v808)
	v814 = v768 - int32(4)
	v815 = l2 + int32(6220)
	goto L190
L202:
	;
	v819 = v814 & int32(-4)
	if v819 != 0 {
		goto L205
	} else {
		goto L206
	}
L203:
	;
	v825 = v814
	v826 = v815
	goto L204
L204:
	;
	if v825 == int32(0) {
		goto L208
	} else {
		goto L209
	}
L205:
	;
	base.MemoryFill(m, v815, int32(0), v819)
	goto L207
L206:
	;
	goto L207
L207:
	;
	v825 = v814 & int32(3)
	v826 = v815 + v819
	goto L204
L208:
	;
	v834 = base.AtomicFence(m)
	goto L189
L209:
	;
	if v825 == int32(0) {
		goto L208
	} else {
		goto L210
	}
L210:
	;
	base.MemoryFill(m, v826, int32(0), v825)
	goto L208
}
func F_wc_ecc_init_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	if l0 == int32(0) {
		return int32(-173)
	} else {
		base.MemoryFill(m, l0, int32(0), int32(8272))
		v12 = l0 + int32(6208)
		v14 = l0 + int32(24)
		v16 = l0 + int32(2084)
		v18 = l0 + int32(4144)
		if v12 != 0 {
			v21 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v21)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v21
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))) = uint8(v21)
			v27 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 2))) = uint16(v27)
		} else {
		}
		if v14 != 0 {
			v29 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))) = uint16(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v29
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))) = uint8(v29)
			v35 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2, 2))) = uint16(v35)
		} else {
		}
		if v16 != 0 {
			v37 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v37)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v37
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))) = uint8(v37)
			v43 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 2))) = uint16(v43)
		} else {
		}
		if v18 != 0 {
			v45 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))) = uint16(v45)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v45
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 1))) = uint8(v45)
			v51 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 2))) = uint16(v51)
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l1
		return int32(0)
	}
}
func F_wc_ecc_make_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F__ecc_make_key_ex(m, l0, l1, l2, l3, int32(0))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wc_ecc_point_is_at_infinity(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
		if v6 != 0 {
			return int32(0)
		} else {
			v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2060, 2))))
			if v7 != 0 {
				return int32(0)
			} else {
				return int32(1)
			}
		}
	}
}
func F_wc_ecc_point_is_on_curve(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v213 int32
	_ = v213
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	v3 = int32(0)
	v5, v5__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(496)
	m.G0 = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v9, int32(16), v5, v5__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v3
	base.Simd_p_v128_store(m, v9, v3, v5, v5__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v9 + int32(48)
	if l0 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(496)
	return v433
L2:
	;
	v433 = int32(-173)
	goto L1
L3:
	;
	goto L4
L4:
	;
	if base.Ui32(l1-int32(5)) < base.Ui32(int32(-6)) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v433 = int32(-170)
	goto L1
L6:
	;
	goto L7
L7:
	;
	if base.Ui32(l1) < base.Ui32(int32(6)) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v9 != 0 {
		goto L106
	} else {
		goto L107
	}
L9:
	;
	v40 = l1*int32(52) + int32(18537440)
	goto L11
L10:
	;
	v40 = int32(0)
	goto L11
L11:
	;
	v42 = F_wc_ecc_curve_load(m, v40, v9, int32(7))
	mBase = m.M
	if v42 != 0 {
		v359 = v42
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v43 = int32(-173)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	if v44 == int32(0) {
		v359 = v43
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	if v47 == int32(0) {
		v359 = v43
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if v50 == int32(0) {
		v359 = v43
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v53 = int32(-217)
	if l0 == v50 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v141 != int32(-1) {
		v359 = v53
		goto L8
	} else {
		goto L42
	}
L17:
	;
	v141 = int32(0)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v61 = int32(-1)
	if l0 == int32(0) {
		v130 = v61
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v141 = v130
	goto L16
L21:
	;
	if v50 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v141 = int32(1)
	goto L16
L23:
	;
	goto L24
L24:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 1))))
	if base.Ui32(v68) < base.Ui32(v67) {
		v130 = v61
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v70 = int32(1)
	if base.Ui32(v67) < base.Ui32(v68) {
		v130 = v70
		goto L20
	} else {
		goto L26
	}
L26:
	;
	v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
	if base.Ui32(v73) < base.Ui32(v72) {
		v118 = v70
		goto L27
	} else {
		goto L28
	}
L27:
	;
	if v67 == int32(1) {
		goto L39
	} else {
		goto L40
	}
L28:
	;
	if base.Ui32(v72) < base.Ui32(v73) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v118 = int32(-1)
	goto L27
L30:
	;
	v76 = int32(0)
	if v72 == v76 {
		v118 = v76
		goto L27
	} else {
		goto L31
	}
L31:
	;
	v84 = v72<<(uint(int32(2))%32) + int32(4)
	v87 = l0 + v84
	v88 = v50 + v84
	v93 = v72 + int32(1)
	goto L32
L32:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	if base.Ui32(v95) < base.Ui32(v94) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v118 = v76
	goto L27
L34:
	;
	v118 = int32(1)
	goto L27
L35:
	;
	goto L36
L36:
	;
	if base.Ui32(v94) < base.Ui32(v95) {
		goto L29
	} else {
		goto L37
	}
L37:
	;
	v99 = int32(4)
	v104 = v93 - int32(1)
	if int32(2) <= v104 {
		v87 = v87 - v99
		v88 = v88 - v99
		v93 = v104
		goto L32
	} else {
		goto L38
	}
L38:
	;
	goto L33
L39:
	;
	v126 = int32(0) - v118
	goto L41
L40:
	;
	v126 = v118
	goto L41
L41:
	;
	v130 = v126
	goto L20
L42:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v144 == int32(1) {
		v359 = v53
		goto L8
	} else {
		goto L43
	}
L43:
	;
	v148 = l0 + int32(2060)
	if v148 == v50 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v236 != int32(-1) {
		v359 = v53
		goto L8
	} else {
		goto L70
	}
L45:
	;
	v236 = int32(0)
	goto L44
L46:
	;
	goto L47
L47:
	;
	v156 = int32(-1)
	if v148 == int32(0) {
		v225 = v156
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v236 = v225
	goto L44
L49:
	;
	if v50 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v236 = int32(1)
	goto L44
L51:
	;
	goto L52
L52:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 1))))
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 1))))
	if base.Ui32(v163) < base.Ui32(v162) {
		v225 = v156
		goto L48
	} else {
		goto L53
	}
L53:
	;
	v165 = int32(1)
	if base.Ui32(v162) < base.Ui32(v163) {
		v225 = v165
		goto L48
	} else {
		goto L54
	}
L54:
	;
	v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 2))))
	v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
	if base.Ui32(v168) < base.Ui32(v167) {
		v213 = v165
		goto L55
	} else {
		goto L56
	}
L55:
	;
	if v162 == int32(1) {
		goto L67
	} else {
		goto L68
	}
L56:
	;
	if base.Ui32(v167) < base.Ui32(v168) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v213 = int32(-1)
	goto L55
L58:
	;
	v171 = int32(0)
	if v167 == v171 {
		v213 = v171
		goto L55
	} else {
		goto L59
	}
L59:
	;
	v179 = v167<<(uint(int32(2))%32) + int32(4)
	v182 = v148 + v179
	v183 = v50 + v179
	v188 = v167 + int32(1)
	goto L60
L60:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	if base.Ui32(v190) < base.Ui32(v189) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v213 = v171
	goto L55
L62:
	;
	v213 = int32(1)
	goto L55
L63:
	;
	goto L64
L64:
	;
	if base.Ui32(v189) < base.Ui32(v190) {
		goto L57
	} else {
		goto L65
	}
L65:
	;
	v194 = int32(4)
	v199 = v188 - int32(1)
	if int32(2) <= v199 {
		v182 = v182 - v194
		v183 = v183 - v194
		v188 = v199
		goto L60
	} else {
		goto L66
	}
L66:
	;
	goto L61
L67:
	;
	v221 = int32(0) - v213
	goto L69
L68:
	;
	v221 = v213
	goto L69
L69:
	;
	v225 = v221
	goto L48
L70:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2064, 1))))
	if v239 == int32(1) {
		v359 = v53
		goto L8
	} else {
		goto L71
	}
L71:
	;
	v242 = int32(-170)
	v243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
	if v243 != int32(1) {
		v359 = v242
		goto L8
	} else {
		goto L72
	}
L72:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4128, 4)))
	if v246 != int32(1) {
		v359 = v242
		goto L8
	} else {
		goto L73
	}
L73:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4124, 1))))
	if v249 != 0 {
		v359 = v242
		goto L8
	} else {
		goto L74
	}
L74:
	;
	v250 = int32(0)
	v252 = m.G0
	v254 = v252 - int32(4128)
	m.G0 = v254
	v262 = F_sp_init_multi(m, v254+int32(2064), v254, v250, v250, v250, v250)
	mBase = m.M
	if v262 == v250 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v359 = v355
	goto L8
L76:
	;
	v269 = F_sp_sqr(m, l0+int32(2060), v254+int32(2064))
	mBase = m.M
	if v269 != 0 {
		v346 = v269
		goto L79
	} else {
		goto L80
	}
L77:
	;
	v355 = v262
	goto L78
L78:
	;
	m.G0 = v254 + int32(4128)
	goto L75
L79:
	;
	F_sp_clear(m, v254+int32(2064))
	mBase = m.M
	F_sp_clear(m, v254)
	mBase = m.M
	v355 = v346
	goto L78
L80:
	;
	v270 = F_sp_sqr(m, l0, v254)
	mBase = m.M
	if v270 != 0 {
		v346 = v270
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v271 = F_sp_mod(m, v254, v50, v254)
	mBase = m.M
	if v271 != 0 {
		v346 = v271
		goto L79
	} else {
		goto L82
	}
L82:
	;
	v272 = F_sp_mul(m, l0, v254, v254)
	mBase = m.M
	if v272 != 0 {
		v346 = v272
		goto L79
	} else {
		goto L83
	}
L83:
	;
	v274 = v254 + int32(2064)
	v277 = F_sp_submod(m, v274, v254, v50, v274)
	mBase = m.M
	if v277 != 0 {
		v346 = v277
		goto L79
	} else {
		goto L84
	}
L84:
	;
	v279 = v254 + int32(2064)
	v282 = F_sp_add(m, v279, l0, v279)
	mBase = m.M
	if v282 != 0 {
		v346 = v282
		goto L79
	} else {
		goto L85
	}
L85:
	;
	v284 = v254 + int32(2064)
	v287 = F_sp_add(m, v284, l0, v284)
	mBase = m.M
	if v287 != 0 {
		v346 = v287
		goto L79
	} else {
		goto L86
	}
L86:
	;
	v289 = v254 + int32(2064)
	v292 = F_sp_add(m, v289, l0, v289)
	mBase = m.M
	if v292 != 0 {
		v346 = v292
		goto L79
	} else {
		goto L87
	}
L87:
	;
	v294 = v254 + int32(2064)
	v297 = F_sp_mod(m, v294, v50, v294)
	mBase = m.M
	if v297 != 0 {
		v318 = v297
		goto L88
	} else {
		goto L89
	}
L88:
	;
	if v318 != 0 {
		v346 = v318
		goto L79
	} else {
		goto L95
	}
L89:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 2068, 1))))
	if v298 != int32(1) {
		v318 = v297
		goto L88
	} else {
		goto L90
	}
L90:
	;
	goto L91
L91:
	;
	v307 = v254 + int32(2064)
	v310 = F_sp_add(m, v307, v50, v307)
	mBase = m.M
	if v310 != 0 {
		v318 = v310
		goto L88
	} else {
		goto L93
	}
L92:
	;
	v318 = v310
	goto L88
L93:
	;
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 2068, 1))))
	if v311 == int32(1) {
		goto L91
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	goto L96
L96:
	;
	v326 = F_sp_cmp(m, v254+int32(2064), v50)
	mBase = m.M
	if v326 != int32(-1) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v340 = F_sp_cmp(m, v254+int32(2064), v47)
	mBase = m.M
	if v340 != 0 {
		goto L102
	} else {
		goto L103
	}
L98:
	;
	v330 = v254 + int32(2064)
	v333 = F_sp_sub(m, v330, v50, v330)
	mBase = m.M
	if v333 == int32(0) {
		goto L96
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	goto L97
L101:
	;
	v346 = v333
	goto L79
L102:
	;
	v341 = int32(-214)
	goto L104
L103:
	;
	v341 = int32(0)
	goto L104
L104:
	;
	v346 = v341
	goto L79
L105:
	;
	v433 = v359
	goto L1
L106:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
	if v364&int32(1) != 0 {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	goto L108
L108:
	;
	goto L105
L109:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if v367 != 0 {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	v374 = v364
	goto L111
L111:
	;
	if v374&int32(2) != 0 {
		goto L115
	} else {
		goto L116
	}
L112:
	;
	F_sp_clear(m, v367)
	mBase = m.M
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
	v370 = v369
	goto L114
L113:
	;
	v370 = v364
	goto L114
L114:
	;
	v372 = v370 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v372)
	v374 = v372
	goto L111
L115:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	if v378 != 0 {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	v385 = v374
	goto L117
L117:
	;
	if v385&int32(4) != 0 {
		goto L121
	} else {
		goto L122
	}
L118:
	;
	F_sp_clear(m, v378)
	mBase = m.M
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
	v381 = v380
	goto L120
L119:
	;
	v381 = v374
	goto L120
L120:
	;
	v383 = v381 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v383)
	v385 = v383
	goto L117
L121:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	if v389 != 0 {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	v396 = v385
	goto L123
L123:
	;
	if v396&int32(8) != 0 {
		goto L127
	} else {
		goto L128
	}
L124:
	;
	F_sp_clear(m, v389)
	mBase = m.M
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
	v392 = v391
	goto L126
L125:
	;
	v392 = v385
	goto L126
L126:
	;
	v394 = v392 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v394)
	v396 = v394
	goto L123
L127:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	if v400 != 0 {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	v407 = v396
	goto L129
L129:
	;
	if v407&int32(16) != 0 {
		goto L133
	} else {
		goto L134
	}
L130:
	;
	F_sp_clear(m, v400)
	mBase = m.M
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
	v403 = v402
	goto L132
L131:
	;
	v403 = v396
	goto L132
L132:
	;
	v405 = v403 & int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v405)
	v407 = v405
	goto L129
L133:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	if v411 != 0 {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	v418 = v407
	goto L135
L135:
	;
	if v418&int32(32) == int32(0) {
		goto L139
	} else {
		goto L140
	}
L136:
	;
	F_sp_clear(m, v411)
	mBase = m.M
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
	v414 = v413
	goto L138
L137:
	;
	v414 = v407
	goto L138
L138:
	;
	v416 = v414 & int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v416)
	v418 = v416
	goto L135
L139:
	;
	v429 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v429)
	goto L108
L140:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	if v424 == int32(0) {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	F_sp_clear(m, v424)
	mBase = m.M
	goto L139
}
func F_wc_ecc_sign_hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v187, v187__h uint64
	_, _ = v187, v187__h
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v203 int32
	_ = v203
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v250 int32
	_ = v250
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v270 int32
	_ = v270
	var v277 int32
	_ = v277
	v12 = m.G0
	if l5 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
		if v13 == int32(0) {
			v62 = v12 - int32(160)
			m.G0 = v62
			v65 = v62
			v66 = v62
			v68 = int32(37)
		} else {
			v16 = int32(3)
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v21 = v17<<(uint(v16)%32) + int32(24)
			v22 = int32(2)
			if base.Ui32(v21) < base.Ui32(int32(32)) {
				v32 = v16
			} else {
				v32 = int32(base.Ui32(int32(base.Ui32(v21)>>(uint(v22)%32))&int32(1073741816)+int32(12)) >> (uint(v22) % 32))
			}
			v39 = v12 - (v32<<(uint(int32(2))%32)+int32(15))&int32(-16)
			m.G0 = v39
			v41 = int32(3)
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v46 = v42<<(uint(v41)%32) + int32(24)
			if base.Ui32(v46) < base.Ui32(int32(32)) {
				v65 = v39
				v66 = v39
				v68 = v41
			} else {
				v49 = int32(2)
				v65 = v39
				v66 = v39
				v68 = int32(base.Ui32(int32(base.Ui32(v46)>>(uint(v49)%32))&int32(1073741816)+int32(12)) >> (uint(v49) % 32))
			}
		}
	} else {
		v62 = v12 - int32(160)
		m.G0 = v62
		v65 = v62
		v66 = v62
		v68 = int32(37)
	}
	v75 = v66 - (v68<<(uint(int32(2))%32)+int32(15))&int32(-16)
	m.G0 = v75
	v77 = int32(-170)
	if l0 == int32(0) {
		v277 = v77
		m.G0 = v12
		return v277
	} else {
		if l2 == int32(0) {
			v277 = v77
			m.G0 = v12
			return v277
		} else {
			if l3 == int32(0) {
				v277 = v77
				m.G0 = v12
				return v277
			} else {
				if l5 == int32(0) {
					v277 = v77
					m.G0 = v12
					return v277
				} else {
					if base.Ui32(l1-int32(65)) < base.Ui32(int32(-49)) {
						v277 = int32(-279)
						m.G0 = v12
						return v277
					} else {
						if l4 == int32(0) {
							v277 = int32(-170)
							m.G0 = v12
							return v277
						} else {
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
							if v94 != 0 {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
								v99 = v95<<(uint(int32(3))%32) + int32(24)
								if base.Ui32(v99) <= base.Ui32(int32(31)) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8))) = int64(0)
									v117 = int32(12)
								} else {
									v112 = int32(base.Ui32(v99)>>(uint(int32(2))%32))&int32(1073741816) + int32(12)
									if v112 == int32(0) {
										v117 = v112
									} else {
										base.MemoryFill(m, v65, int32(0), v112)
										v117 = v112
									}
								}
								if v117 != 0 {
									base.MemoryFill(m, v75, int32(0), v117)
								} else {
								}
								v133 = int32(base.Ui32(v99)>>(uint(int32(4))%32)) | int32(1)
							} else {
								v124 = int32(0)
								v125 = int32(148)
								base.MemoryFill(m, v65, v124, v125)
								base.MemoryFill(m, v75, v124, v125)
								v133 = int32(35)
							}
							v135 = int32(-98)
							if v65 == int32(0) {
								v150 = v135
							} else {
								if base.Ui32(int32(512)) < base.Ui32(v133-int32(1)) {
									v150 = v135
								} else {
									v142 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v142)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = v142
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))) = uint8(v142)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))) = uint16(v133)
									v150 = v142
								}
							}
							if v150 != 0 {
								v277 = v150
								m.G0 = v12
								return v277
							} else {
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
								if v151 != 0 {
									v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
									v162 = int32(base.Ui32(v152<<(uint(int32(3))%32)+int32(24))>>(uint(int32(4))%32)) | int32(1)
								} else {
									v162 = int32(35)
								}
								v164 = int32(-98)
								if v75 == int32(0) {
									v179 = v164
								} else {
									if base.Ui32(int32(512)) < base.Ui32(v162-int32(1)) {
										v179 = v164
									} else {
										v171 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))) = uint16(v171)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4))) = v171
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 1))) = uint8(v171)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 2, 2))) = uint16(v162)
										v179 = v171
									}
								}
								if v179 != 0 {
									v277 = v179
									m.G0 = v12
									return v277
								} else {
									v180 = F_wc_ecc_sign_hash_ex(m, l0, l1, l4, l5, v65, v75)
									mBase = m.M
									v183 = m.ExcPending
									if v183 != 0 {
										return int32(0)
									} else {
										if int32(0) <= v180 {
											v187, v187__h = 0x0, 0x0
											v188 = m.G0
											v190 = v188 - int32(80)
											m.G0 = v190
											base.Simd_p_v128_store(m, v190, int32(40), v187, v187__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 72, 4))) = int32(0)
											base.Simd_p_v128_store(m, v190, int32(56), v187, v187__h)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 16, 8))) = int64(0)
											base.Simd_p_v128_store(m, v190, int32(24), v187, v187__h)
											v203 = int32(8)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 52, 1))) = uint8(v203)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 44, 4))) = v65
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 72, 1))) = uint8(v203)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 64, 4))) = v75
											v215 = F_SizeASN_Items(m, int32(15942152), v190+int32(16), int32(3), v190+int32(12))
											mBase = m.M
											if v215 != 0 {
												v231 = v215
											} else {
												v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
												v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
												if base.Ui32(v217) < base.Ui32(v216) {
													v231 = int32(-132)
												} else {
													v224 = F_SetASN_Items(m, int32(15942152), v190+int32(16), int32(3), l2)
													mBase = m.M
													if v224 < int32(0) {
														v231 = v224
													} else {
														if v224 != v216 {
															v231 = int32(-192)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
															v231 = int32(0)
														}
													}
												}
											}
											m.G0 = v190 + int32(80)
											v236 = v231
										} else {
											v236 = v180
										}
										if v65 != 0 {
											v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))))
											if v238 == int32(0) {
											} else {
												v242 = v238 << (uint(int32(2)) % 32)
												if v242 == int32(0) {
												} else {
													base.MemoryFill(m, v65+int32(8), int32(0), v242)
												}
											}
											v250 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v250)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = v250
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))) = uint8(v250)
										} else {
										}
										if v75 != 0 {
											v258 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
											if v258 == int32(0) {
											} else {
												v262 = v258 << (uint(int32(2)) % 32)
												if v262 == int32(0) {
												} else {
													base.MemoryFill(m, v75+int32(8), int32(0), v262)
												}
											}
											v270 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))) = uint16(v270)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4))) = v270
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 1))) = uint8(v270)
										} else {
										}
										v277 = v236
										m.G0 = v12
										return v277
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
func F_wc_ecc_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v2 = int32(0)
	if l0 == v2 {
		v10 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v5 == int32(0) {
			v10 = v2
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v10 = v8
		}
	}
	return v10
}
